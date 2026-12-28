//go:build !arm64 && !amd64

package p65

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p64"
	"unsafe"
)

func Fn636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Q, ce, n, aZ, cf, cg, ch, a0, aj, a1, a2, ak, a3, e, c, i int32
	var d, al, G, k, p, H, am, R, an, a4, ao, ap, aq, a5, ar, S int32
	var as, ci, j, b, o, cj, ck, a6, cl, cm, a7, cn, at, T, co, cp int32
	var au, cq, cr, cs, a8, av, aw, a9, U, ct, cu, ax, cv, D, cw, cx int32
	var ba, V, cy, cz, ay, bb, bc, bd, cA, cB, cC, cD, W, cE, cF, az int32
	var cG, aA, aB, be, cH, bf, cI, bg, aC, cJ, cK, aD, bh, cL, cM, cN int32
	var cO, bi, bj, bk, bl, bm, cP, bn, cQ, bo, cR, bp, cS, bq, cT, cU int32
	var cV, x, cW, br, bs, bt, cX, cY, bu, I, cZ, c0, c1, bv, c2, c3 int32
	var c4, c5, aE, X, aF, aG, aH, c6, bw, bx, v, by, bz, f, q, c7 int32
	var c8, c9, da, db, dc, dd, y, de, bA, df, bB, bC, dg, bD, dh, aI int32
	var di, dj, J, bE, dk, Y, dl, dm, aJ, dn, bF, aK, do, bG, aL, Z int32
	var aM, aN, bH, bI, aa, ab, ac, dp, bJ, dq, bK, bL, r, dr, bM, ad int32
	var ds, bN, g, s, dt, du, dv, dw, dx, dy, dz, z, dA, bO, dB, bP int32
	var bQ, dC, bR, dD, aO, dE, dF, K, bS, dG, ae, dH, dI, af, dJ, bT int32
	var h, t, dK, dL, dM, dN, dO, dP, dQ, bU, dR, bV, dS, bW, bX, dT int32
	var bY, dU, aP, dV, dW, L, bZ, dX, aQ, dY, b0, aR, E, N, aS, b1 int32
	var b2, b3, w, A, F, B, dZ, b4, b5, b6, d0, d1, d2, d3, b7, C int32
	var d4, d5, b8, ag, d6, d7, aT, d8, aU, d9, b9, ah, ea, ai, ca, eb int32
	var ec, ed, ee, aV, aW, aX, aY, O, P, ef, cb, cc, cd, u, l int32
	_ = ci
	Q = 0
	ce = m.G0
	n = ce - 16
	m.G0 = n
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((aZ+116)&255) < 5 {
		goto G
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = a0 + 1
	if 1000 < a0 {
		goto k
	}
	aj = cf & 2097152
	a1 = l6 + 4
	if uint32((aZ+119)&255) < 2 {
		goto H
	}
	a2 = 3
I:
	ak = -1
	a3 = 0
	c = a3
	d = l1 + a2
	G = a3
	p = Q
	am = ak
	an = Q
	ao = l1 + ch<<8 + cg
	aq = ak
	ar = Q
	as = ak
	e = c
	i = d
	al = G
	k = p
	H = am
	R = an
	a4 = ao
	ap = aq
	a5 = ar
	S = as
a:
	ci = base.B2i32(65534 < e)
	if 65534 < e {
		goto J
	}
	j = e
K:
	if 65534 < e {
		goto L
	}
	b = i
M:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch o {
	case 0, 120, 121, 122, 123, 124:
		goto N
	case 1, 2, 4, 5, 23, 24, 25, 26, 27, 28, 118, 125, 126, 145, 146, 147, 148, 149, 150, 169, 170:
		bc = b
		bd = o
		goto p
	case 3, 155, 157, 159, 161, 163, 166:
		goto O
	case 6, 7, 8, 9, 10, 11, 12, 13, 18, 19, 20, 21, 22:
		bj = b
		goto q
	case 14:
		goto P
	case 15, 16:
		goto Q
	case 17:
		goto R
	case 29, 30, 31, 32, 35, 36, 43, 48, 49, 56, 61, 62, 69, 74, 75, 82:
		goto S
	case 33, 34, 37, 38, 39, 40, 42, 44, 45, 46, 47, 50, 51, 52, 53, 55, 57, 58, 59, 60, 63, 64, 65, 66, 68, 70, 71, 72, 73, 76, 77, 78, 79, 81, 83, 84:
		goto T
	case 41, 54, 67, 80:
		goto U
	case 85, 86, 89, 90, 94, 96:
		goto V
	case 87, 88, 95:
		goto W
	case 91, 92, 97:
		goto X
	case 93:
		goto Y
	default:
		l = -3
	case 110, 111, 112:
		goto Z
	case 113, 114:
		goto aa
	case 115, 116:
		goto ab
	case 117:
		goto ac
	case 119:
		goto ad
	case 127, 128, 129, 130, 131, 132:
		goto ae
	case 133, 134, 136, 140, 141:
		goto i
	case 135:
		goto af
	case 137, 138, 142, 143:
		goto ag
	case 139, 144:
		goto ah
	case 151, 152, 153, 167:
		goto ai
	case 154, 156, 158, 160, 162:
		goto aj
	case 164, 165:
		goto k
	}
b:
	m.G0 = n + 16
	return l
G:
	l = Q
	goto b
k:
	l = -1
	goto b
H:
	a2 = 5
	goto I
J:
	j = 65535
	goto K
c:
	c = j
	d = u
	e = c
	i = d
	goto a
j:
	if 0 < w {
		goto ak
	}
al:
	cb = 65535
	cc = w * P
	if cb-j < cc {
		goto am
	}
	cd = cc + j
an:
	c = cd
	d = O
	p = A
	e = c
	i = d
	k = p
	goto a
l:
	c = aY
	d = b + al + 3
	G = 0
	p = aV
	an = aW
	as = aX
	e = c
	i = d
	al = G
	k = p
	R = an
	S = as
	goto a
r:
	aV = 1
	aW = R
	aX = S
	aY = j
	goto l
ao:
	O = B + 1
	P = 0
	goto j
O:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[0]))))
	u = b + ee
	goto c
aj:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[0]))))
	u = ec + (b + ed)
	goto c
T:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[0]))))
	ai = b + ea
	if l3 == 0 {
		c = j
		d = ai
		e = c
		i = d
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ai-1))))
	if uint32(ca) < 192 {
		c = j
		d = ai
		e = c
		i = d
		goto a
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ca&63)+uint32(_consts[1]))))
	u = ai + eb
	goto c
ac:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	b7 = 8
	C = d2 + (l2 + d3<<(uint(b7)%32))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	b8 = d4 | d5<<(uint(b7)%32)
	if S == b8 {
		aV = k
		aW = R
		aX = S
		aY = j + R
		goto l
	}
	ag = C
ap:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	aT = d6 + (ag + d7<<8)
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if d8 == 120 {
		ag = aT
		goto ap
	}
	if base.B2i32(uint32(b) < uint32(aT))&base.B2i32(uint32(C) < uint32(b)) != 0 {
		goto r
	}
	if l4 != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l4
	ah = Fn636(m, l0, C, l2, l3, n+8, l5, l6)
	a = m.M
	if ah < 0 {
		goto as
	}
	aV = k
	aW = ah
	aX = b8
	aY = j + ah
	goto l
g:
	B = b + F
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	b4 = dZ - 98
	if 11 < uint32(b4) {
		goto at
	}
	b5 = int32(1) << (uint(b4) % 32)
	if b5&1331 != 0 {
		goto ao
	}
	if b5&524 != 0 {
		goto au
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	O = B + 5
	P = d0 | d1<<8
	goto j
aa:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bK = dq << 8
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	r = bK | bL
	dr = *(*int32)(unsafe.Add(a, uint32(l6)))
	if r <= dr {
		goto av
	}
aw:
	ad = 0
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if ds&2 != 0 {
		E = ad
		N = k
		goto h
	}
	bN = 0
	g = l2
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch s - 112 {
	case 0:
		goto ax
	case 1, 2, 3, 4, 5, 6:
		goto ay
	case 7:
		goto az
	default:
	}
	if s == 0 {
		z = bN
		goto s
	}
ay:
	if uint32((s-125)&255) <= 1 {
		goto aA
	}
	switch s - 85 {
	case 0, 1, 2, 3, 4, 5, 9, 10, 11:
		goto aB
	case 6, 7, 8, 12:
		goto aC
	default:
	case 52, 53, 57, 58:
		goto aD
	case 69, 71, 73, 75, 77:
		goto aE
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[0]))))
	K = g + dF
	if l3 == 0 {
		g = K
		goto d
	}
	if 55 < uint32((s-29)&255) {
		g = K
		goto d
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(K-1))))
	if uint32(bS) < 192 {
		g = K
		goto d
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bS&63)+uint32(_consts[1]))))
	g = K + dG
	goto d
ab:
	bu = 0
	I = 5
	if aj != 0 {
		w = bu
		A = k
		F = I
		goto g
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if cZ&2 != 0 {
		w = bu
		A = k
		F = I
		goto g
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	bv = c0 | c1<<8
	if bv == 0 {
		goto aF
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+108)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	c5 = *(*int32)(unsafe.Add(a, uint32(l6)))
	aE = c5
	X = l0 + 112 + c2*(c3|c4<<8)
	aF = k
	aG = 2147483647
	aH = bv
aG:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bw = c6 << 8
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	v = bw | bx
	if aE < v {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(l6+v<<2)))
	if by < 0 {
		goto t
	}
	bI = aE
	aa = by
	ab = aF
aH:
	if aa < aG {
		goto aI
	}
	ac = aG
aJ:
	if aa == 0 {
		goto aK
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+108)))
	bJ = 1
	if bJ < aH {
		aE = bI
		X = X + dp
		aF = ab
		aG = ac
		aH = aH - bJ
		goto aG
	}
	w = ac
	A = ab
	F = I
	goto g
Z:
	if o == 112 {
		goto aL
	}
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	x = b + cV
aM:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	br = cW - 98
	if uint32(br) <= 11 {
		goto aN
	}
	c = j + 1
	d = x
	e = c
	i = d
	goto a
X:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[0]))))
	bp = 2
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32((cS-15)&255) < uint32(bp) {
		goto aO
	}
	bq = 0
aP:
	u = cR + (b + bq)
	goto c
V:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[0]))))
	bn = 2
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((cQ-15)&255) < uint32(bn) {
		goto aQ
	}
	bo = 0
aR:
	u = cP + (b + bo)
	goto c
P:
	if l3 != 0 {
		goto k
	}
	bm = 1
	c = j + bm
	d = b + bm
	e = c
	i = d
	goto a
R:
	bl = 1
	c = j + bl
	d = b + bl
	e = c
	i = d
	goto a
q:
	bk = 1
	c = j + bk
	d = bj + bk
	e = c
	i = d
	goto a
Q:
	bj = b + 2
	goto q
Y:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32((cO-15)&255) < 2 {
		goto aS
	}
	bi = 4
aT:
	c = cM | cN<<8 + j
	d = b + bi
	e = c
	i = d
	goto a
U:
	aC = b + 4
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aD = cJ | cK<<8 + j
	if l3 == 0 {
		c = aD
		d = aC
		e = c
		i = d
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(bh) < 192 {
		c = aD
		d = aC
		e = c
		i = d
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bh&63)+uint32(_consts[1]))))
	c = aD
	d = aC + cL
	e = c
	i = d
	goto a
W:
	bf = 2
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((cI-15)&255) < uint32(bf) {
		goto aU
	}
	bg = bf
aV:
	c = j + 1
	d = b + bg
	e = c
	i = d
	goto a
S:
	aA = b + 2
	aB = j + 1
	if l3 == 0 {
		c = aB
		d = aA
		e = c
		i = d
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(be) < 192 {
		c = aB
		d = aA
		e = c
		i = d
		goto a
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(be&63)+uint32(_consts[1]))))
	c = aB
	d = aA + cH
	e = c
	i = d
	goto a
ai:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[0]))))
	W = b + cD
aW:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	az = cE + (W + cF<<8)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if cG == 120 {
		W = az
		goto aW
	}
	u = az + 3
	goto c
ad:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	u = cB + (b + cC<<8)
	goto c
p:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[0]))))
	u = bc + cA
	goto c
ae:
	V = b
aX:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	ay = cy + (V + cz<<8)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bb == 120 {
		V = ay
		goto aX
	}
	bc = ay
	bd = bb
	goto p
N:
	if 0 <= H {
		goto aY
	}
aZ:
	D = j
u:
	if o != 120 {
		goto a0
	}
	if D == 0 {
		goto a1
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ba = 0
	c = ba
	d = b + 3
	p = ba
	am = D
	ao = cw + (b + cx<<8)
	e = c
	i = d
	k = p
	H = am
	a4 = ao
	goto a
ag:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	a8 = cr | cs<<8
	if aj == 0 {
		goto a2
	}
a3:
	av = Fn636(m, l0, b, l2, l3, l4, l5, l6)
	a = m.M
	if av < 0 {
		l = av
		goto b
	}
	aw = av
	a9 = a8
a4:
	U = b
a5:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	ax = ct + (U + cu<<8)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cv == 120 {
		U = ax
		goto a5
	}
	c = aw + j
	d = ax + 3
	aq = a9
	ar = aw
	e = c
	i = d
	ap = aq
	a5 = ar
	goto a
i:
	at = Fn636(m, l0, b, l2, l3, l4, l5, l6)
	a = m.M
	if at < 0 {
		l = at
		goto b
	}
	T = b
a6:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	au = co + (T + cp<<8)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cq == 120 {
		T = au
		goto a6
	}
	c = at + j
	d = au + 3
	e = c
	i = d
	goto a
af:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if cm != 117 {
		goto i
	}
	a7 = 3
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if cn == 121 {
		c = j
		d = b + a7
		G = a7
		e = c
		i = d
		al = G
		goto a
	}
	goto i
ah:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	a6 = cj + (b + ck<<8)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if cl == 120 {
		goto i
	}
	u = a6 + 3
	goto c
L:
	b = a4
	goto M
a2:
	if a8 == ap {
		aw = a5
		a9 = ap
		goto a4
	}
	goto a3
aY:
	if k != 0 {
		D = H
		goto u
	}
	if H <= j {
		D = H
		goto u
	}
	goto aZ
a0:
	l = D
	goto b
a1:
	l = D
	goto b
aU:
	bg = 4
	goto aV
aS:
	bi = 6
	goto aT
aQ:
	bo = bn
	goto aR
aO:
	bq = bp
	goto aP
aL:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	x = cT + (b + cU<<8)
	goto aM
aN:
	bs = int32(1) << (uint(br) % 32)
	if bs&1331 != 0 {
		goto a7
	}
	if bs&524 == 0 {
		goto a8
	}
	bt = j + 1
a9:
	c = bt
	d = x + 1
	e = c
	i = d
	goto a
a8:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	c = cX | cY<<8 + j
	d = x + 5
	e = c
	i = d
	goto a
a7:
	bt = j
	goto a9
aF:
	w = 2147483647
	A = k
	F = I
	goto g
t:
	bz = 0
	f = l2
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch q - 112 {
	case 0:
		goto ba
	case 1, 2, 3, 4, 5, 6:
		goto bb
	case 7:
		goto bc
	default:
	}
	if q == 0 {
		y = bz
		goto v
	}
bb:
	if uint32((q-125)&255) <= 1 {
		goto bd
	}
	switch q - 85 {
	case 0, 1, 2, 3, 4, 5, 9, 10, 11:
		goto be
	case 6, 7, 8, 12:
		goto bf
	default:
	case 52, 53, 57, 58:
		goto bg
	case 69, 71, 73, 75, 77:
		goto bh
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))))
	J = f + dj
	if l3 == 0 {
		f = J
		goto e
	}
	if 55 < uint32((q-29)&255) {
		f = J
		goto e
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(J-1))))
	if uint32(bE) < 192 {
		f = J
		goto e
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bE&63)+uint32(_consts[1]))))
	f = J + dk
	goto e
bi:
	if y == 0 {
		goto bj
	}
	Y = y
bk:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	aJ = dl + (Y + dm<<8)
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if dn == 120 {
		Y = aJ
		goto bk
	}
	bF = 0
	if uint32(b) <= uint32(y) {
		goto w
	}
	if uint32(aJ) <= uint32(b) {
		goto w
	}
	Z = bF
	aM = 1
x:
	*(*int32)(unsafe.Add(a, uint32(l6+v<<2))) = Z
	aN = *(*int32)(unsafe.Add(a, uint32(l6)))
	if v <= aN+1 {
		goto y
	}
	bH = (bw + bx + (aN ^ -1)) << 2
	if bH == 0 {
		goto y
	}
	base.MemoryFill(m, a1+aN<<2, int32(255), bH)
y:
	*(*int32)(unsafe.Add(a, uint32(l6))) = v
	bI = v
	aa = Z
	ab = aM
	goto aH
m:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))))
	f = di + (f + aI)
	goto e
bh:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aI = dh
	goto m
bf:
	bC = 2
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if uint32((dg-15)&255) < uint32(bC) {
		goto bl
	}
	bD = 0
bm:
	aI = bD
	goto m
be:
	bA = 2
	df = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((df-15)&255) < uint32(bA) {
		goto bn
	}
	bB = 0
bo:
	aI = bB
	goto m
bp:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))))
	f = f + de
	goto e
v:
	goto bi
bc:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	f = c9 + (f + da<<8)
	goto e
ba:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	f = c7 + (f + c8<<8)
	goto e
z:
	y = f
	goto v
bd:
	if v < bz {
		goto z
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))))
	f = f + db
	goto e
bg:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if dc|dd<<8 != v {
		goto bp
	}
	goto z
bn:
	bB = bA
	goto bo
bl:
	bD = bC
	goto bm
bj:
	l = -2
	goto b
w:
	if l4 != 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l4
	aL = Fn636(m, l0, y, l2, l3, n+8, l5, l6)
	a = m.M
	if aL < 0 {
		l = aL
		goto b
	}
	Z = aL
	aM = aF
	goto x
bq:
	aK = l4
bs:
	do = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if y == do {
		goto bt
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bG != 0 {
		aK = bG
		goto bs
	}
	goto br
bt:
	Z = bF
	aM = 1
	goto x
aI:
	ac = aa
	goto aJ
aK:
	w = ac
	A = ab
	F = I
	goto g
A:
	w = b2
	A = b3
	F = 3
	goto g
av:
	bM = *(*int32)(unsafe.Add(a, uint32(l6+r<<2)))
	if 0 <= bM {
		b2 = bM
		b3 = k
		goto A
	}
	goto aw
h:
	*(*int32)(unsafe.Add(a, uint32(l6+r<<2))) = E
	aS = *(*int32)(unsafe.Add(a, uint32(l6)))
	if r <= aS+1 {
		goto B
	}
	b1 = (bK + bL + (aS ^ -1)) << 2
	if b1 == 0 {
		goto B
	}
	base.MemoryFill(m, a1+aS<<2, int32(255), b1)
B:
	*(*int32)(unsafe.Add(a, uint32(l6))) = r
	b2 = E
	b3 = N
	goto A
bu:
	if z == 0 {
		goto bv
	}
	ae = z
bw:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	af = dH + (ae + dI<<8)
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if dJ == 120 {
		ae = af
		goto bw
	}
	if aj != 0 {
		goto bx
	}
by:
	if uint32(b) <= uint32(z) {
		goto C
	}
	if uint32(af) <= uint32(b) {
		goto C
	}
	E = ad
	N = 1
	goto h
n:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[0]))))
	g = dE + (g + aO)
	goto d
aE:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aO = dD
	goto n
aC:
	bQ = 2
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if uint32((dC-15)&255) < uint32(bQ) {
		goto bz
	}
	bR = 0
bA:
	aO = bR
	goto n
aB:
	bO = 2
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((dB-15)&255) < uint32(bO) {
		goto bB
	}
	bP = 0
bC:
	aO = bP
	goto n
bD:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[0]))))
	g = g + dA
	goto d
s:
	goto bu
az:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	g = dv + (g + dw<<8)
	goto d
ax:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	g = dt + (g + du<<8)
	goto d
D:
	z = g
	goto s
aA:
	if r < bN {
		goto D
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[0]))))
	g = g + dx
	goto d
aD:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if dy|dz<<8 != r {
		goto bD
	}
	goto D
bB:
	bP = bO
	goto bC
bz:
	bR = bQ
	goto bA
bv:
	l = -2
	goto b
bx:
	bT = 0
	h = af
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch t - 112 {
	case 0:
		goto bE
	case 1, 2, 3, 4, 5, 6:
		goto bF
	case 7:
		goto bG
	default:
	}
	if t == 0 {
		bU = bT
		goto E
	}
bF:
	if uint32((t-125)&255) <= 1 {
		goto bH
	}
	switch t - 85 {
	case 0, 1, 2, 3, 4, 5, 9, 10, 11:
		goto bI
	case 6, 7, 8, 12:
		goto bJ
	default:
	case 52, 53, 57, 58:
		goto bK
	case 69, 71, 73, 75, 77:
		goto bL
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[0]))))
	L = h + dW
	if l3 == 0 {
		h = L
		goto f
	}
	if 55 < uint32((t-29)&255) {
		h = L
		goto f
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(L-1))))
	if uint32(bZ) < 192 {
		h = L
		goto f
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bZ&63)+uint32(_consts[1]))))
	h = L + dX
	goto f
bM:
	if bU != 0 {
		E = ad
		N = k
		goto h
	}
	goto by
o:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[0]))))
	h = dV + (h + aP)
	goto f
bL:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	aP = dU
	goto o
bJ:
	bX = 2
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if uint32((dT-15)&255) < uint32(bX) {
		goto bN
	}
	bY = 0
bO:
	aP = bY
	goto o
bI:
	bV = 2
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if uint32((dS-15)&255) < uint32(bV) {
		goto bP
	}
	bW = 0
bQ:
	aP = bW
	goto o
bR:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[0]))))
	h = h + dR
	goto f
E:
	goto bM
bG:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	h = dM + (h + dN<<8)
	goto f
bE:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	h = dK + (h + dL<<8)
	goto f
F:
	bU = h
	goto E
bH:
	if r < bT {
		goto F
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[0]))))
	h = h + dO
	goto f
bK:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if dP|dQ<<8 != r {
		goto bR
	}
	goto F
bP:
	bW = bV
	goto bQ
bN:
	bY = bX
	goto bO
C:
	if l4 != 0 {
		goto bS
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l4
	aR = Fn636(m, l0, z, l2, l3, n+8, l5, l6)
	a = m.M
	if aR < 0 {
		l = aR
		goto b
	}
	E = aR
	N = k
	goto h
bS:
	aQ = l4
bU:
	dY = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if z == dY {
		goto bV
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if b0 != 0 {
		aQ = b0
		goto bU
	}
	goto bT
bV:
	E = ad
	N = 1
	goto h
at:
	O = B
	P = 1
	goto j
au:
	b6 = 1
	O = B + b6
	P = b6
	goto j
aq:
	aU = l4
bW:
	d9 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if d9 == C {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if b9 != 0 {
		aU = b9
		goto bW
	}
	goto ar
as:
	l = ah
	goto b
ak:
	ef = base.I32_div_u_s(int32(2147483647), w)
	if uint32(ef) < uint32(P) {
		c = 65535
		d = O
		p = A
		e = c
		i = d
		k = p
		goto a
	}
	goto al
am:
	cd = cb
	goto an
}
func Fn1332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, A, e, dj, dk, J, b, dl, dm, dn, do, dp, a6, ap, dq, dr int32
	var ds, dt, a7, du, a8, K, dv, dw, dx, dy, dz, a9, dA, dB, ba, U int32
	var bb, bc, bd, be, dC, dD, dE, dF, aq, bf, bg, bh, bi, dG, dH, dI int32
	var dJ, bj, ar, dK, bk, dL, dM, as, bl, bm, bn, bo, dN, dO, dP, dQ int32
	var at, bp, bq, br, bs, dR, dS, dT, dU, bt, dV, dW, V, B, dX, L int32
	var bu, dY, dZ, d0, d1, bv, C, bw, d2, d3, d4, d5, d6, d7, bx, by int32
	var d8, bz, au, av, d9, aw, ea, bA, t, N, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en, eo, bB, W, bC, bD, bE, bF, ep, eq int32
	var er, es, X, ax, bG, bH, bI, bJ, et, eu, bK, ev, ew, ex, ey, ez int32
	var eA, eB, eC, D, eD, O, eE, eF, eG, eH, ay, eI, eJ, eK, eL, eM int32
	var eN, bL, u, eO, eP, eQ, bM, az, bN, bO, eR, eS, eT, g, eU, Y int32
	var eV, eW, v, bP, bQ, bR, q, aA, eX, eY, eZ, e0, bS, e1, e2, bT int32
	var bU, Z, bV, bW, e3, e4, bX, bY, aB, e5, e6, e7, e8, aC, aD, e9 int32
	var bZ, b0, b1, aa, b2, b3, b4, b5, w, p, fa, aE, fb, fc, fd, fe int32
	var b6, ff, fg, b7, b8, ab, b9, ca, fh, fi, cb, cc, aF, fj, fk, fl int32
	var fm, aG, aH, fn, cd, ac, ce, fo, cf, fp, aI, cg, fq, fr, fs, ft int32
	var c, x, ad, fu, fv, fw, n, fx, fy, fz, fA, fB, fC, h, fD, fE int32
	var fF, fG, ch, ci, cj, ae, af, ag, fH, r, fI, aJ, fJ, ck, fK, cl int32
	var fL, fM, cm, fN, fO, fP, cn, fQ, f, co, aK, fR, E, aL, aM, cp int32
	var aN, fS, fT, cq, cr, aO, cs, fU, fV, fW, fX, fY, fZ, aP, f0, ct int32
	var ah, ai, f1, f2, f3, cu, f4, cv, f5, f6, cw, f7, f8, cx, cy, f9 int32
	var ga, cz, cA, aj, cB, cC, gb, gc, gd, ge, cD, gf, cE, P, aQ, gg int32
	var gh, gi, y, aR, Q, gj, ak, gk, al, cF, d, j, aS, cG, aT, cH int32
	var aU, gl, cI, gm, gn, gp, F, o, G, s, aV, aW, gq, gr, cJ, cK int32
	var cL, cM, aX, aY, gs, gt, cN, cO, cP, cQ, cR, cS, k, l, aZ, R int32
	var cT, gu, cU, cV, a0, cW, cX, z, cY, cZ, a1, gv, gw, gx, gy, gz int32
	var c0, am, a2, a3, an, gA, gB, i, gC, c1, c2, c3, gD, gE, gF, c4 int32
	var gG, gH, gI, gJ, c5, gK, gL, c6, c7, gM, gN, c8, c9, ao, da, db int32
	var gO, gP, gQ, gR, gS, gT, a4, dc, gU, gV, dd, de, S, gW, df, dg int32
	var gX, gY, gZ, a5, g0, g1, g2, g3, H int32
	var dh, di, g4, I int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dA, dC, dE, dG, dL, dN, dP, dR, dT, eb, ee, eg, ei, el, en, ep
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = er, et, ev, eL, f5, f7, f9, gb, gD, gI, gK, gM, gO, g1
	T = 0
	A = m.G0
	e = A + -64
	m.G0 = e
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if dk == 9 {
		goto M
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+25)))
	g = Fn3340(m)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = eT
	Y = Fn3136(m, g)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(g)+92))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto N
	}
	bP = Fn27955(m, v)
	a = m.M
	bQ = 0
	if bQ < bP {
		goto O
	}
	bR = bQ
P:
	q = bR
Q:
	aA = 0
	if v == aA {
		aC = aA
		goto p
	}
	if q == 0 {
		aC = aA
		goto p
	}
	eX = 21184432
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(v+q-1))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[3]))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[3]))))
	e1 = *(*int32)(unsafe.Add(a, _consts[4]))
	e2 = base.I32_rem_u_s(eZ*(bS*bS)+q, e1)
	bT = e2 << 4
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[5])))
	if bU == 0 {
		goto q
	}
	Z = bT + 21184448
	bV = bU
R:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if q == bW {
		goto S
	}
	if uint32(q) < uint32(bW) {
		goto q
	}
T:
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	bX = e4 << 4
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[6])))
	if bY != 0 {
		Z = eX + bX
		bV = bY
		goto R
	}
q:
	aB = 0
U:
	if aB != 0 {
		goto V
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[7]))
	e7 = Fn2974(m, eW, e6, v, q)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	aC = e7
p:
	aD = aC
W:
	if aD != 0 {
		goto X
	}
	bZ = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bZ
	b0 = 9355702
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b1 == 0 {
		w = b0
		p = T
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if aa == 0 {
		w = b0
		p = T
		goto r
	}
	if aa == 0 {
		goto Z
	}
	b2 = Fn27955(m, aa)
	a = m.M
	b3 = 0
	if b3 < b2 {
		goto aa
	}
	b4 = b3
ab:
	b5 = b4
ac:
	w = aa
	p = b5
r:
	fa = *(*int32)(unsafe.Add(a, uint32(g)+104))
	aE = 0
	if w == aE {
		aG = aE
		goto s
	}
	if p == 0 {
		aG = aE
		goto s
	}
	fb = 21182960
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(w+p-1))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+uint32(_consts[3]))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+uint32(_consts[3]))))
	ff = *(*int32)(unsafe.Add(a, _consts[8]))
	fg = base.I32_rem_u_s(fd*(b6*b6)+p, ff)
	b7 = fg << 4
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[9])))
	if b8 == 0 {
		goto t
	}
	ab = b7 + 21182976
	b9 = b8
ad:
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if p == ca {
		goto ae
	}
	if uint32(p) < uint32(ca) {
		goto t
	}
af:
	fi = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cb = fi << 4
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[10])))
	if cc != 0 {
		ab = fb + cb
		b9 = cc
		goto ad
	}
t:
	aF = 0
ag:
	if aF != 0 {
		goto ah
	}
	fk = *(*int32)(unsafe.Add(a, _consts[7]))
	fl = Fn2974(m, fa, fk, w, p)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	aG = fl
s:
	aH = aG
ai:
	if aH != 0 {
		goto aj
	}
	cd = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cd
	ac = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if ac == 0 {
		goto al
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if fr == 0 {
		c = ac
		goto u
	}
	Fn3348(m, ac)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(g)+108))
	c = ft
u:
	x = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if fu != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 3
	h = Fn3337(m, g)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if h == 0 {
		goto ao
	}
	if g != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = 0
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+42)))
	*(*uint8)(unsafe.Add(a, uint32(h)+122)) = uint8(ch)
	ci = ch
aq:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad != 2 {
		ag = 2511
		goto i
	}
	switch x - 103 {
	case 0, 34, 35, 70, 94:
		goto ar
	default:
	case 36:
		goto as
	case 46:
		ag = 2512
		goto i
	case 58:
		goto at
	case 79, 85:
		ae = x
		af = 2513
		goto j
	}
au:
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(fH)+60)) = 0
	r = Fn3317(m, h, 101, 2)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	if r == 0 {
		goto av
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if aJ != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = r
ax:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = r
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = fJ
	ck = Fn3317(m, h, x, ad)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = ck
	if ck == 0 {
		goto ay
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cm = Fn2951(m, fL, fM)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cm
	if cm != 0 {
		goto k
	}
	if x != 181 {
		goto v
	}
	if ad != 2 {
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+24))
	cn = Fn2946(m, fP)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if cn == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(cn))) = 2509
v:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	co = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(co)+8))
	if aK == 0 {
		goto b
	}
	fR = *(*int32)(unsafe.Add(a, uint32(co)))
	E = aK - 1
	aL = fR + aK<<2 - 4
aA:
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if E == 0 {
		goto aB
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if fT != 2 {
		goto w
	}
	cq = aM
aC:
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	switch cr - 89 {
	case 0:
		goto aD
	case 1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 93, 94, 98, 99:
		goto aE
	case 8:
		goto aF
	case 12:
		goto aG
	case 89:
		goto aH
	case 90, 95, 97:
		goto aI
	case 91, 96:
		goto aJ
	case 92:
		goto aK
	case 100:
		goto aL
	default:
	}
	switch cr - 31 {
	case 0:
		goto aM
	default:
	case 4:
		goto aN
	case 10:
		goto aO
	}
aE:
	if E != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 2608
b:
	if base.B2i32(x == 87)&base.B2i32(ad == 2) == 0 {
		goto aP
	}
	aP = Fn3317(m, h, 87, 2)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aP
	if aP == 0 {
		goto aQ
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = aP
	ah = ct
aR:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = h
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	g4 = *(*int64)(unsafe.Add(a, uint32(h)+92))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = g4
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(ai)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f2
	*(*int32)(unsafe.Add(a, uint32(ai)+48)) = ah
	f3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	cu = Fn3361(m, f3)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cu
	if cu == 0 {
		goto m
	}
k:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cv == 0 {
		goto y
	}
	f5 = Fn3130(m, cv)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4
	cw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cw != 0 {
		goto aS
	}
aT:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if cy != 0 {
		goto aU
	}
	cA = cx
aV:
	aj = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if aj == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if cB == aj {
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cC != 0 {
		goto aW
	}
aX:
	gb = Fn3339(m, aj)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(gd)+4)) = 0
m:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cD = ge
aY:
	cE = cD
aZ:
	if cE != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 0
	I = 0
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 20864392
	P = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if gg&2 != 0 {
		goto a0
	}
	if aQ == 0 {
		goto n
	}
	y = aQ + P
	aR = P
	Q = P
a1:
	gj = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if gj != 0 {
		cF = aR
		goto z
	}
	ak = aR
a2:
	gk = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if gk < 0 {
		cF = ak
		goto z
	}
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	if uint32(al) < uint32(y) {
		ak = al
		goto a2
	}
	a3 = al
	an = Q
a3:
	if a3 == an {
		goto n
	}
	gA = Fn3343(m, g, an, a3-an)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA != 0 {
		goto g
	}
n:
	i = *(*int32)(unsafe.Add(a, uint32(g)+108))
	gC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if gC != 3 {
		goto a4
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+140))
	if c3 != 0 {
		goto a5
	}
a6:
	gF = *(*int32)(unsafe.Add(a, uint32(c1)))
	c4 = Fn3363(m, gF)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c4
	if c4 != 0 {
		goto a7
	}
a8:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if c5 != 0 {
		goto a9
	}
ba:
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	if c7 != 0 {
		goto bb
	}
	c9 = c6
bc:
	ao = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if ao == 0 {
		goto A
	}
	da = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if da == ao {
		goto A
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if db != 0 {
		goto bd
	}
be:
	gO = Fn3339(m, ao)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(gQ)+4)) = 0
A:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 2
	gR = *(*int32)(unsafe.Add(a, uint32(i)))
	gS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(gR)+48)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a4 = gT
bf:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dc
	if a4 == dc {
		goto B
	}
	gU = *(*int32)(unsafe.Add(a, uint32(a4)+36))
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gV)+12))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	S = Fn12432(m, de)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	if S == 0 {
		a5 = 4
		goto C
	}
	df = 1
	dg = Fn1322(m, gU, de, S, df, df, l3, dd)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if dg != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(A+-56))) = S
	a5 = 0
C:
	if a5 == 0 {
		goto bh
	}
B:
	Fn1201(m, 11, 1)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
bh:
	g1 = Fn3339(m, g)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = g3
h:
	m.G0 = e - -64
	return H
M:
	J = 0
	b = Fn12310(m, J, J, J, J, J)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if b == 0 {
		goto bi
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn12153(m, dn)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(dp)+80))
	if a6 != 0 {
		goto bj
	}
	ap = Fn12151(m)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(dr)+80)) = ap
	if ap == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = 100000000
bk:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+80))
	a7 = dt
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a7
	if b == 0 {
		goto D
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if du != 0 {
		goto bm
	}
	a8 = 1
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 10485856
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a8
D:
	dv = Fn12180(m, 9164328)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	Fn12339(m, b, dv)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	a9 = dz + 8
	dA = Fn12306(m, b, 9155420, 1, 0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ba == 0 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if U == 0 {
		goto E
	}
	if U == 0 {
		goto bn
	}
	bb = Fn27955(m, U)
	a = m.M
	bc = 0
	if bc < bb {
		goto bo
	}
	bd = bc
bp:
	be = bd
bq:
	dC = Fn12306(m, b, U, be, 0)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = Fn12306(m, b, 9158226, 1, 0)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
E:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aq == 0 {
		goto br
	}
	bf = Fn27955(m, aq)
	a = m.M
	bg = 0
	if bg < bf {
		goto bs
	}
	bh = bg
bt:
	bi = bh
bu:
	dG = Fn12306(m, b, aq, bi, 0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	Fn1356(m, A+-56, a9, l1, 1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dJ != 0 {
		goto bv
	}
bw:
	Fn1357(m, A+-56)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	V = 0
	B = l1
F:
	dX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	switch dX - 1 {
	case 0:
		goto bx
	default:
	case 8, 12:
		goto by
	case 10, 13:
		t = V
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aw == 0 {
		t = V
		goto e
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ea == 1 {
		B = aw
		goto F
	}
	t = V
e:
	N = t
G:
	if N != 0 {
		goto bz
	}
bA:
	ei = Fn12306(m, b, 9154849, 1, 0)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	el = Fn12306(m, b, l2+16, ek, 0)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = Fn12306(m, b, 9212657, 2, 0)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bB == 0 {
		goto H
	}
	W = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if W == 0 {
		goto H
	}
	if W == 0 {
		goto bB
	}
	bC = Fn27955(m, W)
	a = m.M
	bD = 0
	if bD < bC {
		goto bC
	}
	bE = bD
bD:
	bF = bE
bE:
	ep = Fn12306(m, b, W, bF, 0)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = Fn12306(m, b, 9158226, 1, 0)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
H:
	X = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ax == X {
		goto bF
	}
	bG = Fn27955(m, ax)
	a = m.M
	bH = 0
	if bH < bG {
		goto bG
	}
	bI = bH
bH:
	bJ = bI
bI:
	et = Fn12306(m, b, ax, bJ, 0)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	bK = 1
	ev = Fn12306(m, b, 9154849, bK, bK)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ex != 0 {
		goto bJ
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12417(m, ez)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	Fn12355(m, b)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	Fn1200(m, 12, 8922058, 1)
	a = m.M
	eC = m.ExcPending
	if eC == 0 {
		H = X
		goto h
	}
a:
	return 0
bi:
	Fn1201(m, 11, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	H = T
	goto h
bj:
	a7 = a6
	goto bl
bm:
	Fn12687(m, b, 10485856)
	a = m.M
	goto D
bn:
	be = 0
	goto bq
bo:
	bd = bb
	goto bp
br:
	bi = 0
	goto bu
bs:
	bh = bf
	goto bt
bv:
	bj = T
	ar = 0
bL:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(dK+ar)))
	dL = Fn12306(m, b, 9157049, 7, 0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if as == 0 {
		goto bM
	}
	bl = Fn27955(m, as)
	a = m.M
	bm = 0
	if bm < bl {
		goto bN
	}
	bn = bm
bO:
	bo = bn
bP:
	dN = Fn12306(m, b, as, bo, 0)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = Fn12306(m, b, 9284093, 2, 0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if at == 0 {
		goto bQ
	}
	bp = Fn27955(m, at)
	a = m.M
	bq = 0
	if bq < bp {
		goto bR
	}
	br = bq
bS:
	bs = br
bT:
	dR = Fn12306(m, b, at, bs, 0)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = Fn12306(m, b, 9286291, 1, 0)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bt = bj + 1
	dV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(bt) < uint32(dV) {
		bj = bt
		ar = ar + 4
		goto bL
	}
	goto bw
bM:
	bo = 0
	goto bP
bN:
	bn = bl
	goto bO
bQ:
	bs = 0
	goto bT
bR:
	br = bp
	goto bS
by:
	bA = Fn12466(m, B)
	a = m.M
	if bA != 0 {
		B = bA
		goto F
	}
	t = V
	goto e
bx:
	L = B
bU:
	bu = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if bu == 0 {
		goto I
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	dZ = Fn12625(m, dY, 0)
	a = m.M
	if dZ == 0 {
		goto I
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(L)+36))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	N = d1
	goto G
bV:
	t = au
	goto e
I:
	bv = *(*int32)(unsafe.Add(a, uint32(L)+44))
	if bv != 0 {
		goto bW
	}
bX:
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if av == au {
		t = au
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if d9 == 1 {
		L = av
		goto bU
	}
	goto bV
bW:
	C = bv
bY:
	bw = *(*int32)(unsafe.Add(a, uint32(C)+36))
	if bw == 0 {
		goto l
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[11]))
	d3 = Fn1351(m, bw, d2)
	a = m.M
	if d3 == 0 {
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(C)+36))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	if d5 != 0 {
		goto l
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	d7 = Fn12625(m, d6, 8527451)
	a = m.M
	if d7 == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bx != 0 {
		goto bZ
	}
b0:
	N = 0
	goto G
l:
	bz = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if bz != 0 {
		C = bz
		goto bY
	}
	goto bX
bZ:
	by = *(*int32)(unsafe.Add(a, uint32(bx)+40))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if d8 != 0 {
		t = by
		goto e
	}
	goto b0
bz:
	eb = Fn12306(m, b, 9283804, 8, 0)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = Fn27955(m, N)
	a = m.M
	ee = Fn12306(m, b, N, ed, 0)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = Fn12306(m, b, 9286291, 1, 0)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto bA
bB:
	bF = 0
	goto bE
bC:
	bE = bC
	goto bD
bF:
	bJ = 0
	goto bI
bG:
	bI = bG
	goto bH
b1:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12355(m, b)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if D == 0 {
		H = X
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D)+80)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if O != 0 {
		goto b2
	}
b3:
	Fn12417(m, D)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	Fn1200(m, 12, 8922058, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	H = X
	goto h
bJ:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if ey != 0 {
		goto b1
	}
	goto bK
b4:
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ay = Fn12432(m, eH)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if ay != 0 {
		goto b5
	}
b6:
	Fn12417(m, D)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	H = ay
	goto h
b2:
	eE = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if eE == 0 {
		goto b4
	}
	goto b3
b5:
	eJ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	eL = Fn12438(m, O, eK)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	Fn12446(m, ay, eJ)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bL != 0 {
		goto b7
	}
b8:
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = 0
	goto b6
b7:
	u = bL
J:
	eO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if eO != 1 {
		goto K
	}
	Fn1350(m, a9, u)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if eQ != 1 {
		goto K
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bM != 0 {
		u = bM
		goto J
	}
K:
	az = u
b9:
	bN = *(*int32)(unsafe.Add(a, uint32(az)+24))
	if bN != 0 {
		u = bN
		goto J
	}
	bO = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if bO != 0 {
		az = bO
		goto b9
	}
	goto b8
N:
	q = 0
	goto Q
O:
	bR = bP
	goto P
S:
	e3 = Fn3001(m, bV, v, q)
	a = m.M
	if e3 == 0 {
		goto T
	}
	aB = Z
	goto U
V:
	e5 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aD = e5
	goto W
X:
	e9 = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	bZ = e9
	goto Y
Z:
	b5 = 0
	goto ac
aa:
	b4 = b2
	goto ab
ae:
	fh = Fn3001(m, b9, w, p)
	a = m.M
	if fh == 0 {
		goto af
	}
	aF = ab
	goto ag
ah:
	fj = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aH = fj
	goto ai
aj:
	fn = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	cd = fn
	goto ak
g:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto B
ca:
	Fn3349(m, aI)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	cE = cf
	goto aZ
al:
	ce = Fn3346(m)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = ce
	cf = Fn3347(m, ce)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if cf != 0 {
		goto ca
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aI)))
	fq = *(*int32)(unsafe.Add(a, uint32(cg)+120))
	*(*int32)(unsafe.Add(a, uint32(cg)+120)) = fq | 16
	c = aI
	goto u
am:
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dh
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dh
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn3360(m, fv)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(n)+16))
	Fn2944(m, fx)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Fn2944(m, fy)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(n)+24))
	Fn2944(m, fz)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(n)+28))
	Fn2944(m, fA)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(n)+36))
	Fn2944(m, fB)
	a = m.M
	di = 0
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = di
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = 2605
	fC = 256
	*(*uint16)(unsafe.Add(a, uint32(n)+40)) = uint16(fC)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = di
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4
	fE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cD = fE
	goto aY
ap:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+122)))
	ci = fF
	goto aq
i:
	*(*int32)(unsafe.Add(a, uint32(cj))) = ag
	goto au
j:
	*(*int32)(unsafe.Add(a, uint32(cj)+60)) = ae
	ag = af
	goto i
as:
	if ci&1 == 0 {
		ag = 2511
		goto i
	}
	ae = 139
	af = 2514
	goto j
at:
	ae = x
	af = 2515
	goto j
ar:
	ae = x
	af = 2514
	goto j
av:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	goto y
aw:
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = r
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	goto k
az:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	goto k
w:
	E = E - 1
	aL = aL - 4
	goto aA
aB:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cp != 0 {
		goto cb
	}
	aN = aM
cc:
	fS = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if fS == 2 {
		cq = aN
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 2608
	goto b
cb:
	aN = cp
	goto cc
aG:
	fX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+128))
	if fY == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 2618
	goto b
aD:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 2616
	goto b
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 2608
	goto b
aF:
	if E == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 2615
	goto b
aK:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if cs == 0 {
		goto ce
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aO)))
	fV = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(fU+fV*(cs-1))))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = fW
	goto b
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 2614
	goto b
aO:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 2613
	goto b
aN:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 2612
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 2611
	goto b
aL:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 2610
	goto b
aJ:
	if E == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 2609
	goto b
ce:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 0
	goto b
cd:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 2617
	goto b
aP:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = fZ
	goto aR
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	goto k
aS:
	f7 = Fn3130(m, cw)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto aT
aU:
	f9 = Fn3319(m, cy)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = 0
	cA = cz
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(cC)+28)) = cB
	goto aX
a0:
	gh = Fn3343(m, g, P, aQ)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if gh == 0 {
		goto n
	}
	goto g
z:
	d = A + -56
	j = A + -60
	aS = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aS != 0 {
		goto cf
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	o = F + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	G = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	s = G & 255
	if 0 <= G {
		cY = s
		goto cg
	}
	if uint32(G) <= 4294967263 {
		goto ch
	}
	if uint32(G) <= 4294967279 {
		goto ci
	}
	if 4294967284 < uint32(G) {
		goto o
	}
	aX = s & 7
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aX
	if y == o {
		goto cj
	}
	switch s - 240 {
	case 0:
		goto ck
	default:
		k = o
		l = 3
	case 4:
		goto cl
	}
c:
	if uint32(k) < uint32(y) {
		goto cm
	}
	cW = k
	cX = l
cn:
	*(*int32)(unsafe.Add(a, uint32(j))) = cW
	z = cX
f:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = z
	cY = 3145727
cg:
	a1 = cY
L:
	if uint32(a1) <= 1114111 {
		goto co
	}
	gw = Fn3343(m, g, Q, cF-Q)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw != 0 {
		goto g
	}
	gy = Fn3343(m, g, 8388673, 3)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if gy != 0 {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = c0
	a2 = c0
cp:
	if uint32(am) < uint32(y) {
		aR = am
		Q = a2
		goto a1
	}
	a3 = am
	an = a2
	goto a3
o:
	a1 = 2097151
	goto L
d:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cZ
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(cZ)
	goto o
cf:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cG
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if cH == cG {
		k = aT
		l = aS
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if uint32(aU) < uint32(cH) {
		goto d
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+45)))
	if uint32(gl) < uint32(aU) {
		goto d
	}
	cI = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT + cI
	gm = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(gm)
	gn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aU&63 | gn<<6
	gp = *(*int32)(unsafe.Add(a, uint32(j)))
	k = gp
	l = aS - cI
	goto c
ch:
	if uint32(G) < 4294967234 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s & 31
	k = o
	l = 1
	goto c
ci:
	aV = s & 15
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aV
	if y == o {
		goto cq
	}
	switch s - 224 {
	case 0:
		goto cr
	default:
		k = o
		l = 2
		goto c
	case 13:
		goto cs
	}
cq:
	aW = 2
	switch s - 224 {
	case 0:
		goto ct
	default:
		z = aW
		goto f
	case 13:
	}
	gr = 40832
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(gr)
	z = aW
	goto f
ct:
	gq = 49056
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(gq)
	z = aW
	goto f
cs:
	cL = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if -97 < cL {
		goto d
	}
	cM = F + 2
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cL&31 | aV<<6
	k = cM
	l = 1
	goto c
cr:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((cJ - -64)&255) < 224 {
		goto d
	}
	cK = F + 2
	*(*int32)(unsafe.Add(a, uint32(j))) = cK
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cJ&63 | aV<<6
	k = cK
	l = 1
	goto c
cj:
	aY = 3
	switch s - 240 {
	case 0:
		goto cu
	default:
		z = aY
		goto f
	case 4:
	}
	gt = 36736
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(gt)
	z = aY
	goto f
cu:
	gs = 49040
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(gs)
	z = aY
	goto f
cl:
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if -113 < cQ {
		goto d
	}
	cR = 2
	cS = F + cR
	*(*int32)(unsafe.Add(a, uint32(j))) = cS
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cQ&15 | aX<<6
	k = cS
	l = cR
	goto c
ck:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((cN - -64)&255) < 208 {
		goto d
	}
	cO = 2
	cP = F + cO
	*(*int32)(unsafe.Add(a, uint32(j))) = cP
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cN&63 | aX<<6
	k = cP
	l = cO
	goto c
cm:
	aZ = l - 1
	R = k
cv:
	cT = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if -64 <= cT {
		goto cw
	}
	gu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cU = cT&63 | gu<<6
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cU
	if aZ == 0 {
		goto cx
	}
	cV = 1
	a0 = R + cV
	if a0 != y {
		aZ = aZ - cV
		R = a0
		goto cv
	}
	cW = a0
	cX = k + l - y
	goto cn
cw:
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	goto d
cx:
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
	a1 = cU
	goto L
co:
	gv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = gv
	a2 = Q
	goto cp
a4:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 10
	a4 = 0
	goto bf
a5:
	gD = m.T0[c3].(func(*base.Module, int32) int32)(m, c2)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto a6
a7:
	gH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gI = Fn3130(m, gH)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	goto a8
a9:
	gK = Fn3130(m, c5)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	goto ba
bb:
	gM = Fn3319(m, c7)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = 0
	c9 = c8
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(db)+28)) = da
	goto be
bg:
	Fn1570(m, dd, S)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	Fn12410(m, S)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	a5 = dg
	goto C
}
func Fn2538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var v, by, c, bz, al, bA, am, bB, an, bC, ao, ap, L, aq, bD, ar int32
	var d, bE, as, bF, at, bG, bH, bI, au, bJ, N, av, bK, aw, bL, O int32
	var ax, bM, bN, bO, bP, bQ, ay, P, x, az, e, bR, p, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, Q, aA, b2, y, R, aB, b3, S, T int32
	var f, b4, U, b5, aC, aD, b6, b7, b8, b9, ca, cb, cc, r, cd, V int32
	var ce, cf, aE, aF, cg, ch, aG, ci, cj, aH, ck, cl, cm, cn, co, o int32
	var cp, cq, cr, b, aI, cs, ct, aJ, cu, aK, cv, s, cw, aL, cx, aM int32
	var aN, aO, W, cy, X, cz, aP, Y, cA, aQ, cB, cC, cD, aR, cE, aS int32
	var cF, aT, cG, cH, cI, cJ, aU, cK, cL, cM, Z, cN, z, cO, cP, aV int32
	var aW, cQ, aX, cR, aY, cS, cT, cU, aa, cV, aZ, l, j, cW, F, a0 int32
	var a1, cX, cY, cZ, a2, a3, c0, c1, A, c2, k, c3, c4, c5, a4, c6 int32
	var c7, ab, c8, c9, da, a5, ac, B, db, dc, a6, ad, dd, de, df, a7 int32
	var dg, dh, a8, di, dj, t, dk, C, ae, dl, dm, dn, a9, do, dp, ba int32
	var D, bb, dq, dr, bc, G, ds, dt, du, dv, dw, dx, dy, dz, q, H int32
	var af, bd, E, be, dA, dB, bf, ag, dC, dD, n, bg, bh, ah, dE, dF int32
	var dG, bi, dH, I, u, bj, J, bk, bl, bm, bn, dI, bo, ai, bp, K int32
	var aj, bq, dJ, dK, br, bs, bt, bu, w, bv, dL, g, h, i, bw, dM int32
	var bx, dN, dO, dP, ak int32
	v = 0
	by = m.G0
	c = by - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if l5 != 0 {
		goto x
	}
y:
	if l1 == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn2363(m, c+28, c+20, l0, l1, c+12)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < al {
		goto B
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am
	Fn2363(m, c+24, c+16, l2, l3, c+12)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < an {
		goto C
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
	if ap == ao {
		goto D
	}
	ar = ap
E:
	d = Fn24971(m, ar, c+12)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < as {
		goto F
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
	bG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn26020(m, d, bG, bH, c+12)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < au {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if N == 0 {
		goto H
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = c + 12
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if ay < bR {
		goto l
	}
	if l8 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
l:
	b = 0
m:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < aI {
		goto J
	}
	if l6 != 0 {
		goto K
	}
L:
	if l4 != 0 {
		goto M
	}
	aY = 0
	if l7 == aY {
		goto n
	}
	aZ = aY
N:
	l = -1
	j = c + 12
	if b == 0 {
		H = l
		goto h
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < cW {
		H = l
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+28)) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if a1 < a0 {
		goto O
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+3120))
	Fn25006(m, cY, a1, j)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(a2)+29)) = uint8(a3)
	*(*int64)(unsafe.Add(a, uint32(a2)+20)) = 4294967295
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a3 < c0 {
		H = l
		goto h
	}
	c1 = m.G0
	A = c1 - 16
	m.G0 = A
	if b == 0 {
		q = l
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < c2 {
		q = l
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+29)))
	if c3 != 0 {
		goto P
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+3120))
	ab = Fn24197(m, c7)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da < ab {
		goto Q
	}
	a5 = ab | ab>>31
R:
	ac = a5
S:
	B = *(*int32)(unsafe.Add(a, uint32(k)+20))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if db != 0 {
		goto T
	}
	if B != 0 {
		goto U
	}
	a6 = 0
V:
	if a6 != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(ad)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(b)+3120))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+28)))
	if de != 0 {
		goto W
	}
	a7 = 0
X:
	Fn25006(m, dd, a7, A+12)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < dh {
		q = l
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if a8 <= 0 {
		q = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	q = l
c:
	m.G0 = A + 16
	H = q
h:
	af = H
Y:
	if af < aZ {
		goto Z
	}
	bd = af
aa:
	n = bd
f:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bg <= 0 {
		goto ab
	}
	bv = bg
ac:
	*(*int32)(unsafe.Add(a, _consts[13])) = bv
	Fn2372(m, 0, 8755438)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	g = b
	h = -1
	i = d
b:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bw != 0 {
		goto ad
	}
ae:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bx != 0 {
		goto af
	}
ag:
	if i != 0 {
		goto ah
	}
p:
	if g == 0 {
		ak = h
		goto q
	}
	Fn25008(m, g)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	ak = h
q:
	m.G0 = c + 32
	return ak
x:
	*(*int32)(unsafe.Add(a, uint32(l5))) = -1
	goto y
z:
	if l3 != 0 {
		ak = -1
		goto q
	}
	goto A
a:
	return 0
B:
	*(*int32)(unsafe.Add(a, _consts[13])) = al
	Fn2372(m, 0, 9173030)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	g = 0
	h = -1
	i = v
	goto b
C:
	*(*int32)(unsafe.Add(a, _consts[13])) = an
	Fn2372(m, 0, 9173105)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	g = am
	h = -1
	i = v
	goto b
D:
	L = 0
	aq = Fn26019(m, L, L, L, c+12)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = aq
	ar = aq
	goto E
F:
	*(*int32)(unsafe.Add(a, _consts[13])) = as
	Fn2372(m, 0, 8585035)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	g = 0
	h = -1
	i = d
	goto b
G:
	*(*int32)(unsafe.Add(a, _consts[13])) = au
	Fn2372(m, 0, 8585058)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	g = at
	h = -1
	i = d
	goto b
H:
	av = Fn2539(m, d, l4)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if av == -1 {
		goto ai
	}
	O = 0
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l4 < O {
		goto r
	}
	if l7 == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bN = Fn2540(m, d, ax, bM)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	g = O
	h = bN
	i = d
	goto b
ai:
	aw = 0
	Fn9533(m, 3, 9235878, aw)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	g = aw
	h = -1
	i = d
	goto b
r:
	bP = Fn2540(m, d, ax, av)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	g = O
	h = bP
	i = d
	goto b
I:
	p = Fn24939(m, l8, e)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bT {
		goto g
	}
	if P == 0 {
		goto s
	}
	if x == 0 {
		goto s
	}
	if p != 0 {
		goto aj
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	o = 0
d:
	if o != 0 {
		goto ak
	}
al:
	if p == 0 {
		goto l
	}
	Fn23931(m, p)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	b = 0
	goto m
am:
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+3132)) = uint8(cr)
	b = o
	goto m
t:
	Fn25407(m, f)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	o = 0
	goto d
g:
	o = 0
	goto d
aj:
	bU = Fn24928(m, p, 7, e)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 17 {
		goto an
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bW {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, _consts[14]))
	if bX == 0 {
		goto ao
	}
ap:
	if az == -1 {
		goto aq
	}
	y = az
ar:
	if N == -1 {
		goto as
	}
	S = N
at:
	T = 0
	if base.B2i32(T < y)&base.B2i32(T < S) == T {
		goto au
	}
	f = Fn25405(m, 3152)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if f == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(f)+3112)) = p
	U = Fn24929(m, p)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+3136)) = U
	if U == 1 {
		goto aw
	}
	aC = -1
ax:
	if U != 0 {
		goto ay
	}
	aD = -65536
az:
	*(*int32)(unsafe.Add(a, uint32(f)+3140)) = aD
	b6 = Fn24928(m, p, 1, e)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+3148)) = uint8(base.B2i32(b6 == 20))
	b8 = Fn24926(m, p, e)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+3144)) = b8
	ca = Fn25623(m, e)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+3116)) = ca
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < cc {
		goto t
	}
	r = Fn25405(m, 32)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(r))) = x
	V = 0
	*(*int32)(unsafe.Add(a, uint32(f)+1052)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = V
	if d != 0 {
		goto aB
	}
	aE = r
aC:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+3132)) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(aE)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(f)+3128)) = aF
	cg = Fn25000(m, p, x, y, e)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(f)+3124)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+3120)) = cg
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if aG < ci {
		goto aD
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	ck = 257
	*(*uint16)(unsafe.Add(a, uint32(aH)+28)) = uint16(ck)
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 0
	Fn25009(m, f, e)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if cm <= 0 {
		o = f
		goto d
	}
	Fn25008(m, f)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto g
an:
	*(*int32)(unsafe.Add(a, uint32(e))) = 16
	o = 0
	goto d
ao:
	bY = Fn25625(m, e)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bY
	Fn24923(m, 27, 17128)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < b1 {
		goto g
	}
	goto ap
aq:
	Q = 0
aE:
	aA = Q + 2
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(x+Q))))
	if b2 != 0 {
		Q = aA
		goto aE
	}
	y = (aA - 2) >> 1
	goto ar
as:
	R = 0
aF:
	aB = R + 2
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(P+R))))
	if b3 != 0 {
		R = aB
		goto aF
	}
	S = (aB - 2) >> 1
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	o = 0
	goto d
av:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	o = 0
	goto d
aw:
	aC = -256
	goto ax
ay:
	aD = aC
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto t
aB:
	Fn26020(m, d, x, y, e)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = cf
	goto aC
aD:
	Fn25008(m, f)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	o = 0
	goto d
ak:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if cp <= 0 {
		goto am
	}
	goto al
J:
	*(*int32)(unsafe.Add(a, _consts[13])) = aI
	Fn2372(m, 0, 8491458)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	g = b
	h = -1
	i = d
	goto b
ab:
	ah = -1
	if n == ah {
		g = b
		h = ah
		i = d
		goto b
	}
	dE = Fn26027(m, d, n)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE == 0 {
		g = b
		h = ah
		i = d
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bi = Fn2540(m, d, dG, n)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if l5 == 0 {
		g = b
		h = bi
		i = d
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = 0
	if I == u {
		w = u
		goto e
	}
	if n < -1 {
		w = u
		goto e
	}
	if n < 0 {
		goto aG
	}
	if n == 0 {
		w = u
		goto e
	}
	K = I
	aj = n
	bq = u
aH:
	if aj == 1 {
		goto i
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if dJ&-1024 != 55296 {
		goto i
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(K)+2)))
	if dK&64512 != 56320 {
		goto i
	}
	br = 4
	bs = -2
aI:
	bt = bq + 1
	bu = aj + bs
	if bu != 0 {
		K = K + br
		aj = bu
		bq = bt
		goto aH
	}
	w = bt
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = w
	g = b
	h = bi
	i = d
	goto b
u:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < bh {
		bv = bh
		goto ac
	}
	g = b
	h = -1
	i = d
	goto b
aJ:
	E = aa
aK:
	be = Fn26026(m, d, E)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if be == -1 {
		n = E
		goto f
	}
	Fn25010(m, b, be, c+12)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bf <= 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = bf
	Fn2372(m, 0, 8480469)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	g = b
	h = -1
	i = d
	goto b
aM:
	if 0 <= l4 {
		aZ = z
		goto N
	}
	aa = Fn25011(m, b, c+12)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if aa == -1 {
		goto u
	}
	if z < aa {
		goto u
	}
	goto aJ
aN:
	*(*int32)(unsafe.Add(a, _consts[13])) = aK
	Fn2372(m, 0, 8734700)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	g = b
	h = -1
	i = d
	goto b
K:
	if b != 0 {
		goto aO
	}
	aJ = 0
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn24927(m, aJ, 5, 1, c+12)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < aK {
		goto aN
	}
	cv = m.G0
	s = cv - 16
	m.G0 = s
	if b != 0 {
		goto aQ
	}
aR:
	m.G0 = s + 16
	goto L
aO:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	aJ = ct
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	aL = Fn24929(m, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+3136))
	aN = 2
	if base.B2i32(aM <= aN)&base.B2i32(aN < aL) == 0 {
		goto aS
	}
aT:
	W = 0
v:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	X = Fn24929(m, cy)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3136)) = X
	if X == 1 {
		goto aU
	}
	aP = -1
aV:
	if X != 0 {
		goto aW
	}
	Y = -65536
aX:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+3140))
	if Y != cA {
		goto aY
	}
	aQ = W
aZ:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	cC = Fn24928(m, cB, 1, s+12)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aR = base.B2i32(cC == 20)
	cE = int32(*(*int8)(unsafe.Add(a, uint32(b)+3148)))
	if aR != cE {
		goto a0
	}
	aS = aQ
a1:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	aT = Fn24926(m, cF, s+12)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if aT != cH {
		goto a2
	}
	if aS != 0 {
		goto a3
	}
a4:
	Fn25009(m, b, s+12)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
a3:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+3120))
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	cK = *(*int32)(unsafe.Add(a, uint32(aU)))
	cL = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	Fn25005(m, cJ, cK, cL, s+12)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(Z)+20)) = 4294967295
	cN = 257
	*(*uint16)(unsafe.Add(a, uint32(Z)+28)) = uint16(cN)
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	goto aR
aS:
	aO = 1
	if aM < 3 {
		W = aO
		goto v
	}
	if 2 < aL {
		W = aO
		goto v
	}
	goto aT
aU:
	aP = -256
	goto aV
aW:
	Y = aP
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+3140)) = Y
	aQ = 0
	goto aZ
a0:
	*(*uint8)(unsafe.Add(a, uint32(b)+3148)) = uint8(aR)
	aS = 0
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+3144)) = aT
	goto a4
n:
	cS = Fn25011(m, b, c+12)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	n = cS
	goto f
a5:
	if l7 != 0 {
		goto aM
	}
	goto n
M:
	z = Fn2539(m, d, l4)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if z == -1 {
		goto a6
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aV
	if l7 != 0 {
		goto a7
	}
	aW = z
a8:
	Fn25010(m, b, aW, c+12)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aX <= 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = aX
	Fn2372(m, 0, 8480469)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	g = b
	h = -1
	i = d
	goto b
a6:
	Fn9533(m, 3, 9235878, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	g = b
	h = -1
	i = d
	goto b
a7:
	aW = aV
	goto a8
O:
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+29)) = uint8(cX)
	*(*int64)(unsafe.Add(a, uint32(F)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(j))) = 8
	af = -1
	goto Y
P:
	c4 = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(c4)
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+3120))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn25006(m, c5, a4, j)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	ac = a4
	goto S
Q:
	a5 = -1
	goto R
o:
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < di {
		q = l
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dj == 0 {
		goto a9
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du)+9)))
	if dv != 0 {
		goto ba
	}
	Fn25013(m, b, j)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
j:
	dy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < dy {
		q = l
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(k)+20))
	q = dz
	goto c
T:
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(dc)
	if B == -1 {
		goto o
	}
	q = B
	goto c
U:
	a6 = ac
	goto V
W:
	df = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	a7 = df
	goto X
a9:
	if B == -1 {
		goto bb
	}
	t = B
bc:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	if t == 0 {
		goto bd
	}
	D = t - 1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = D
	if t < 2 {
		G = D
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(bb+D<<1))))
	if dq&-1024 != 56320 {
		G = D
		goto k
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(bb+t<<1-4))))
	if dr&64512 != 55296 {
		G = D
		goto k
	}
	bc = t - 2
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bc
	G = bc
k:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+3120))
	Fn25006(m, ds, G, j)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	goto j
bb:
	t = ac
	goto bc
bd:
	dk = m.G0
	C = dk - 16
	m.G0 = C
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(ae)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(b)+3120))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+28)))
	if dm != 0 {
		goto be
	}
	a9 = 0
bf:
	Fn25006(m, dl, a9, C+12)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < dp {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if ba <= 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
w:
	m.G0 = C + 16
	goto j
be:
	dn = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	a9 = dn
	goto bf
ba:
	Fn25013(m, b, j)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto j
Z:
	bd = l
	goto aa
aL:
	ag = Fn25011(m, b, c+12)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if ag == -1 {
		n = E
		goto f
	}
	if z < ag {
		n = E
		goto f
	}
	E = ag
	goto aK
aG:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if bj == 0 {
		w = u
		goto e
	}
	J = I
	bk = bj
	bl = u
bg:
	bm = J + 2
	bn = bl + 1
	if bk&64512 != 55296 {
		goto bh
	}
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	if dI&64512 == 56320 {
		goto bi
	}
	bo = bm
bj:
	ai = bo
bk:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if bp != 0 {
		J = ai
		bk = bp
		bl = bn
		goto bg
	}
	w = bn
	goto e
bh:
	ai = bm
	goto bk
bi:
	bo = J + 4
	goto bj
i:
	br = 2
	bs = -1
	goto aI
ad:
	Fn9438(m, bw)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto ae
af:
	Fn9438(m, bx)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto ag
ah:
	Fn23931(m, i)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn3540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aN, bW, c, j, i, f, k, g, aO, t, bX, aP, aQ, bY, bZ, b0 int32
	var aR, b1, b2, b3, ak, P, b, b4, b5, b6, aS, b7, b8, aT, l, aU int32
	var b9, aV, ca, cb, cc, aW, cd, ce, aX, n, cf, aY, aZ, a0, cg, al int32
	var am, an, Q, ch, R, a1, ci, ao, D, a2, cj, ap, S, ck, T, a3 int32
	var cl, aq, E, a4, cm, U, ar, as, a5, a6, a7, cn, V, a8, F, a9 int32
	var ba, bb, w, bc, x, co, at, cp, bd, cq, be, cr, bf, au, av, bg int32
	var bh, bi, aw, ax, cs, bj, bk, bl, ay, W, X, az, ct, Y, h, aA int32
	var aB, d, cu, cv, cw, bm, cx, cy, bn, o, bo, cz, bp, cA, bq, cB int32
	var cC, br, bs, cD, bt, cE, Z, bu, aa, cF, e, cG, bv, G, aC, ab int32
	var bw, cH, cI, aD, cJ, aE, p, y, cK, ac, q, bx, s, ad, cL, cM int32
	var by, aF, aG, cN, cO, r, cP, cQ, bz, bA, bB, bC, aH, H, I, bD int32
	var bE, J, bF, bG, cR, bH, bI, cS, cT, z, aI, cU, cV, ae, K, af int32
	var aJ, bJ, cW, cX, cY, L, bK, cZ, A, bL, aK, ag, bM, bN, bO, bP int32
	var c0, B, bQ, c1, c2, ah, bR, bS, bT, ai, c3, aL, bU, N, aM, c4 int32
	var bV, c5, aj, O, c6, c7, c8, u, v, c9, da, C int32
	var db, dc int64
	_, _ = bX, c9
	aN = 0
	bW = m.G0
	c = bW - 16416
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = l1
	if l2 == aN {
		goto F
	}
	j = l1 + l2
	i = c
	f = c
	k = c + 16384
G:
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	t = aO & 255
	if 0 <= aO {
		goto H
	}
	if t&224 == 192 {
		goto I
	}
	if t&240 == 224 {
		goto J
	}
	if t&248 == 240 {
		goto K
	}
	P = g + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = P
	b = 2097151
j:
	if 1114111 < uint32(b) {
		goto L
	}
	if 1114110 < uint32(b) {
		l = 21196560
		goto b
	}
	if uint32(b) <= 210041 {
		goto M
	}
	if uint32(b) < 917505 {
		goto e
	}
	if uint32(b) <= 983040 {
		goto N
	}
	if uint32(b) < 1048573 {
		goto e
	}
	aT = 21196784
	if uint32(b) < 1048577 {
		l = aT
		goto b
	}
	if uint32(b) < 1114109 {
		goto e
	}
	if b != 1114110 {
		l = aT
		goto b
	}
e:
	l = 21196560
b:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if aU != 0 {
		goto O
	}
	aV = 2
P:
	switch aV&255 - 3 {
	case 0:
		W = i
		X = f
		az = k
		goto q
	case 1:
		goto Q
	default:
	}
	if uint32(i) < uint32(k) {
		U = i
		ar = f
		as = k
		goto r
	}
	ap = (k - f + 1) << 2
	if f == c {
		goto R
	}
	a3 = Fn3530(m, f, ap)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if a3 == 0 {
		goto S
	}
	aq = i - f
	E = a3
s:
	U = aq + E
	ar = E
	as = ap + E
r:
	*(*int32)(unsafe.Add(a, uint32(U))) = b
	W = U + 4
	X = ar
	az = as
q:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if uint32(ct) < uint32(j) {
		i = W
		f = X
		k = az
		goto G
	}
	Y = W
	h = X
T:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = l3
	aA = (Y - h) >> 2
	if aA != 0 {
		goto U
	}
V:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bs)
	bt = bs
W:
	if bt != 0 {
		goto X
	}
	bU = 0
	if Y == h {
		u = h
		v = bU
		goto h
	}
	N = h
	aM = h
Y:
	c4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if c4 == 46 {
		goto Z
	}
	aj = aM
aa:
	O = N + 4
	if uint32(O) < uint32(Y) {
		N = O
		aM = aj
		goto Y
	}
	if uint32(O) <= uint32(aj) {
		goto ab
	}
t:
	c7 = Fn3542(m, aj, O, c+16396)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	u = h
	v = c7
h:
	if u == c {
		C = v
		goto i
	}
	c9 = Fn3532(m, u)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	C = v
i:
	m.G0 = c + 16416
	return C
F:
	Y = c
	h = c
	goto T
H:
	bX = base.B2i32(j-g <= 0)
	if j-g <= 0 {
		goto ac
	}
	aP = g + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = aP
	if j-g <= 0 {
		goto ae
	}
	aQ = t
af:
	b = aQ
	goto j
ac:
	aP = j
	goto ad
ae:
	aQ = 2097151
	goto af
I:
	if j-g < 2 {
		P = j
		goto l
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = g + 2
	b = t<<6&1984 | bY&127
	goto j
J:
	if j-g < 3 {
		P = j
		goto l
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = g + 3
	aR = 127
	b = b0&aR | (t<<12&61440 | bZ&aR<<6)
	goto j
K:
	if j-g < 4 {
		P = j
		goto l
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = g + 4
	ak = 127
	b = b3&ak | (t<<18&1835008 | b1&ak<<12 | b2&ak<<6)
	goto j
L:
	u = f
	v = 12
	goto h
u:
	if F == 0 {
		ay = V
		goto v
	}
	ba = F & 3
	bb = 0
	if 4 <= uint32(F) {
		goto ag
	}
	bg = V
	bh = bb
ah:
	bi = ba
	aw = bg
	ax = al + bh<<2
ai:
	cs = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = cs
	bj = 4
	bk = aw + bj
	bl = bi - 1
	if bl != 0 {
		bi = bl
		aw = bk
		ax = ax + bj
		goto ai
	}
	ay = bk
v:
	W = ay
	X = a8
	az = a9
	goto q
w:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	V = a5
	a8 = a6
	F = cn
	a9 = a7
	goto u
Q:
	if 1114110 < uint32(b) {
		n = 21196560
		goto c
	}
	if uint32(b) <= 210041 {
		goto aj
	}
	if uint32(b) < 917505 {
		goto f
	}
	if uint32(b) <= 983040 {
		goto ak
	}
	if uint32(b) < 1048573 {
		goto f
	}
	aX = 21196784
	if uint32(b) < 1048577 {
		n = aX
		goto c
	}
	if uint32(b) < 1114109 {
		goto f
	}
	if b != 1114110 {
		n = aX
		goto c
	}
f:
	n = 21196560
c:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	aY = cf << 2
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[20]))))
	if aZ == 0 {
		goto al
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aY)+uint32(_consts[21]))))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = aZ
	al = cg<<2 + 21881984
am:
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if uint32(i+am<<2) <= uint32(k) {
		goto an
	}
	an = (am + (k - f)) << 2
	if f == c {
		goto ao
	}
	a1 = Fn3530(m, f, an)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if a1 == 0 {
		goto ap
	}
	ao = i - f
	D = a1
x:
	a5 = ao + D
	a6 = D
	a7 = an + D
	goto w
M:
	if uint32(b) <= 83526 {
		goto aq
	}
	if uint32(b) < 90368 {
		goto e
	}
	if uint32(b) <= 101874 {
		goto ar
	}
	if uint32(b) < 110576 {
		goto e
	}
	aS = 2
	b7 = *(*int32)(unsafe.Add(a, uint32(b<<(uint(aS)%32))+uint32(_consts[22])))
	l = b7<<(uint(aS)%32) + 21196560
	goto b
aq:
	if uint32(b) <= 57344 {
		goto as
	}
	if uint32(b) < 63743 {
		goto e
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[23]))))
	l = b5<<2 + 21196560
	goto b
as:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[24]))))
	l = b4<<2 + 21196560
	goto b
ar:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[25]))))
	l = b6<<2 + 21196560
	goto b
N:
	if uint32(b) <= 917999 {
		goto at
	}
	if b != 983040 {
		goto e
	}
	l = 21196784
	goto b
at:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[26]))))
	l = b8<<2 + 21196560
	goto b
O:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aU<<2)+uint32(_consts[27]))))
	aV = b9
	goto P
aj:
	if uint32(b) <= 83526 {
		goto au
	}
	if uint32(b) < 90368 {
		goto f
	}
	if uint32(b) <= 101874 {
		goto av
	}
	if uint32(b) < 110576 {
		goto f
	}
	aW = 2
	cd = *(*int32)(unsafe.Add(a, uint32(b<<(uint(aW)%32))+uint32(_consts[22])))
	n = cd<<(uint(aW)%32) + 21196560
	goto c
au:
	if uint32(b) <= 57344 {
		goto aw
	}
	if uint32(b) < 63743 {
		goto f
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[23]))))
	n = cb<<2 + 21196560
	goto c
aw:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[24]))))
	n = ca<<2 + 21196560
	goto c
av:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[25]))))
	n = cc<<2 + 21196560
	goto c
ak:
	if uint32(b) <= 917999 {
		goto ax
	}
	if b != 983040 {
		goto f
	}
	n = 21196784
	goto c
ax:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[26]))))
	n = ce<<2 + 21196560
	goto c
al:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = a0
	al = a0
	goto am
an:
	V = i
	a8 = f
	F = am
	a9 = k
	goto u
ap:
	a2 = Fn3532(m, f)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if a2 != 0 {
		a5 = i
		a6 = a2
		a7 = k
		goto w
	}
	C = 2
	goto i
ao:
	Q = Fn3529(m, an)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if Q == 0 {
		goto ay
	}
	R = i - f
	if R == 0 {
		ao = R
		D = Q
		goto x
	}
	base.MemoryCopy(m, Q, f, R)
	ao = R
	D = Q
	goto x
a:
	return 0
ay:
	C = 2
	goto i
S:
	a4 = Fn3532(m, f)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if a4 != 0 {
		U = i
		ar = a4
		as = k
		goto r
	}
	C = 2
	goto i
R:
	S = Fn3529(m, ap)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if S == 0 {
		goto az
	}
	T = i - f
	if T == 0 {
		aq = T
		E = S
		goto s
	}
	base.MemoryCopy(m, S, f, T)
	aq = T
	E = S
	goto s
az:
	C = 2
	goto i
ag:
	w = V
	bc = bb
	x = al
aA:
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = co
	at = 4
	cp = *(*int32)(unsafe.Add(a, uint32(x+at)))
	*(*int32)(unsafe.Add(a, uint32(w+at))) = cp
	bd = 8
	cq = *(*int32)(unsafe.Add(a, uint32(x+bd)))
	*(*int32)(unsafe.Add(a, uint32(w+bd))) = cq
	be = 12
	cr = *(*int32)(unsafe.Add(a, uint32(x+be)))
	*(*int32)(unsafe.Add(a, uint32(w+be))) = cr
	bf = 16
	au = w + bf
	av = bc + at
	if F&-4 != av {
		w = au
		bc = av
		x = x + bf
		goto aA
	}
	if ba == 0 {
		ay = au
		goto v
	}
	bg = au
	bh = av
	goto ah
m:
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(cD)
	bt = 1
	goto W
U:
	aB = h
aB:
	d = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1114110 < uint32(d) {
		o = 21196560
		goto d
	}
	if uint32(d) <= 210041 {
		goto aC
	}
	if uint32(d) < 917505 {
		goto g
	}
	if uint32(d) <= 983040 {
		goto aD
	}
	if uint32(d) < 1048573 {
		goto g
	}
	bn = 21196784
	if uint32(d) < 1048577 {
		o = bn
		goto d
	}
	if uint32(d) < 1114109 {
		goto g
	}
	if d != 1114110 {
		o = bn
		goto d
	}
g:
	o = 21196560
d:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if bo != 0 {
		goto aE
	}
	if 11171 < uint32(d-44032) {
		goto y
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	if cC&36 != 0 {
		goto m
	}
y:
	br = aB + 4
	if uint32(br) < uint32(h+aA<<2) {
		aB = br
		goto aB
	}
	goto V
aC:
	if uint32(d) <= 83526 {
		goto aF
	}
	if uint32(d) < 90368 {
		goto g
	}
	if uint32(d) <= 101874 {
		goto aG
	}
	if uint32(d) < 110576 {
		goto g
	}
	bm = 2
	cx = *(*int32)(unsafe.Add(a, uint32(d<<(uint(bm)%32))+uint32(_consts[22])))
	o = cx<<(uint(bm)%32) + 21196560
	goto d
aF:
	if uint32(d) <= 57344 {
		goto aH
	}
	if uint32(d) < 63743 {
		goto g
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[23]))))
	o = cv<<2 + 21196560
	goto d
aH:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[24]))))
	o = cu<<2 + 21196560
	goto d
aG:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[25]))))
	o = cw<<2 + 21196560
	goto d
aD:
	if uint32(d) <= 917999 {
		goto aI
	}
	if d != 983040 {
		goto g
	}
	o = 21196784
	goto d
aI:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[26]))))
	o = cy<<2 + 21196560
	goto d
aE:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	bp = bo << 3
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[28]))))
	if cz&cA != 0 {
		goto m
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[29]))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if uint32(bq) < uint32(cB) {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bq)
	goto y
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = -1
	cE = m.G0
	Z = cE - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 2634
	bu = Z + 12
	aa = c + 16396
	cF = m.G0
	e = cF - 16400
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bv
	G = bv
	aC = 0
	ab = h
	bw = aN
z:
	if aC == 0 {
		goto aJ
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = m.T0[cI].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, bw, e+4, e)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if aD == 0 {
		goto aK
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(aD) <= uint32(aE) {
		ai = aE
		goto A
	}
	p = aE
	y = aD
B:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if cK != 0 {
		goto aL
	}
	ac = p - 8
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bx == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[cN].(func(*base.Module, int32, int32, int32))(m, bx, ac, p+8)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	if cP == 2097151 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32((r-q)>>3) < uint32(cQ) {
		goto aO
	}
	bz = *(*int32)(unsafe.Add(a, uint32(bu)))
	bA = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) <= uint32(bB) {
		z = bA
		goto k
	}
	bC = e + 16
	aH = bC
	H = bA
	I = bB
C:
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if bD != 2097151 {
		goto aP
	}
	J = H
aQ:
	bF = I + 8
	if uint32(bF) < uint32(r) {
		aH = e + 16 + J
		H = J
		I = bF
		goto C
	}
	if J != 0 {
		goto aR
	}
	z = 0
k:
	if z != 0 {
		aL = z
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(cV)
	ae = q
	K = q + (y - aI)
o:
	af = ae + 8
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	if uint32(af) < uint32(K) {
		p = af
		y = K
		goto B
	}
	ai = af
A:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = ai
	aC = 0
	ab = c3
	goto z
aS:
	m.G0 = e + 16400
	m.G0 = Z + 16
	u = h
	v = aL
	goto h
n:
	goto aS
aK:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bS
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bT
	aL = 2
	goto n
aT:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aJ == 0 {
		L = G
		goto D
	}
	bJ = G - 8
	if aJ == bJ {
		L = G
		goto D
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[cW].(func(*base.Module, int32, int32, int32))(m, aJ, bJ, G)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = cY
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L
	bK = *(*int32)(unsafe.Add(a, uint32(bu)))
	cZ = m.G0
	A = cZ - 16384
	m.G0 = A
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(L) <= uint32(bL) {
		ah = 0
		goto p
	}
	aK = bL
	ag = 0
	bM = A
aU:
	bN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bN == 2097151 {
		B = ag
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	bO = ag + 4
	if ag < 16380 {
		goto aV
	}
	bP = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, A, int32(uint32(bO)>>2), aa)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if bP != 0 {
		ah = bP
		goto p
	}
	B = 0
E:
	bQ = aK + 8
	if uint32(bQ) < uint32(L) {
		aK = bQ
		ag = B
		bM = B + A
		goto aU
	}
	if B == 0 {
		goto aW
	}
	c1 = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, A, B>>2, aa)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	ah = c1
p:
	m.G0 = A + 16384
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bR
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bR
	aL = ah
	goto n
aJ:
	if uint32(h+aA<<2) <= uint32(ab) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab + 4
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	aC = 1
	bw = cH
	goto z
aL:
	ae = p
	K = y
	goto o
aM:
	if uint32(q) < uint32(ac) {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	aG = p + 8
	if uint32(y) <= uint32(aG) {
		ai = aG
		goto A
	}
	p = aG
	goto B
aX:
	s = ac
aZ:
	ad = s - 8
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(s-4))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if uint32(cL) <= uint32(cM) {
		goto a0
	}
	db = *(*int64)(unsafe.Add(a, uint32(s)))
	dc = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(s))) = dc
	*(*int64)(unsafe.Add(a, uint32(ad))) = db
	if uint32(s) < uint32(ac) {
		goto a1
	}
	by = ad
a2:
	aF = by
a3:
	if uint32(q) < uint32(aF) {
		s = aF
		goto aZ
	}
	goto aY
a0:
	aF = ad
	goto a3
a1:
	by = s + 8
	goto a2
aN:
	ae = r
	K = y
	goto o
aO:
	ae = r
	K = y
	goto o
aR:
	cS = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, e+16, J>>2, aa)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	z = cS
	goto k
a4:
	bG = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, e+16, int32(uint32(bE)>>2), aa)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if bG != 0 {
		z = bG
		goto k
	}
	bH = 0
	bI = I + 8
	if uint32(bI) < uint32(r) {
		aH = bC
		H = bH
		I = bI
		goto C
	}
	z = bH
	goto k
aP:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bD
	bE = H + 4
	if 16380 <= H {
		goto a4
	}
	J = bE
	goto aQ
aV:
	B = bO
	goto E
aW:
	ah = 0
	goto p
Z:
	bV = Fn3542(m, aM, N, c+16396)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if bV == 0 {
		aj = N + 4
		goto aa
	}
	u = h
	v = bV
	goto h
ab:
	c6 = *(*int32)(unsafe.Add(a, uint32(O-4)))
	if c6 != 46 {
		u = h
		v = bU
		goto h
	}
	goto t
	goto t
}
func Fn3633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, bQ, e, N, bR, O, bS, bT, at, au, bU, P, bV, Q, bW, bX int32
	var av, bY, bZ, R, aw, ax, b0, ay, b1, b2, t, az, S, aA, aB, aC int32
	var b3, w, x, y, z, b4, b5, A, B, C, b6, i, n, T, aD, aE int32
	var U, h, V, aF, aG, W, f, aH, b7, aI, aJ, b8, b9, aK, ca, aL int32
	var aM, X, aN, Y, aO, o, D, cb, aP, cc, cd, ce, cf, H, cg, aQ int32
	var Z, aR, aa, ch, aS, ab, ac, aT, aU, aV, aW, p, aX, ad, ci, aY int32
	var I, aZ, a0, ae, u, E, cj, a1, ck, cl, cm, cn, J, co, a2, a3 int32
	var cp, b, q, a4, a5, d, cq, cr, c, cs, ct, K, a6, a7, af, cu int32
	var cv, a8, L, ag, ah, cw, cx, cy, cz, ai, cA, r, a9, cB, j, cC int32
	var cD, ba, aj, bb, k, ak, cE, cF, cG, cH, al, cI, bc, bd, cJ, cK int32
	var be, cL, bf, cM, cN, cO, bg, am, cP, cQ, cR, cS, cT, cU, cV, bh int32
	var cW, bi, cX, cY, cZ, bj, c0, bk, c1, c2, c3, bl, bm, c4, bn, c5 int32
	var c6, c7, bo, c8, bp, c9, da, db, bq, F, an, ao, dc, dd, de, df int32
	var dg, dh, br, di, dj, dk, dl, dm, dn, do, dp, bs, dq, bt, dr, ds int32
	var bu, dt, bv, du, bw, dv, dw, bx, by, dx, bz, dy, dz, dA, bA, bB int32
	var dB, bC, dC, bD, dD, bE, dE, dF, dG, ap, bF, dH, bG, bH, dI, dJ int32
	var dK, dL, dM, dN, bI, dO, bJ, dP, g, aq, ar, dQ, bK, dR, as, dS int32
	var dT, bL, bM, dU, dV, dW, dX, s, dY, G, v, dZ, d0, bN, d1, bO int32
	var bP, d2, d3 int32
	var d4 int64
	_, _, _ = cT, dn, dM
	l = 0
	bQ = m.G0
	e = bQ - 32
	m.G0 = e
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(N-5) <= 4294967292 {
		goto p
	}
	O = l0 + 48
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bS == 6 {
		goto q
	}
	at = 1
	au = Fn9542(m, O, at)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if au != 0 {
		P = au
		goto j
	}
	w = O
	x = 4
	y = at
	z = 9
d:
	Fn9525(m, z, y, 0, x, w)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
b:
	m.G0 = e + 32
	return
c:
	C = Fn3616(m, A, 4)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	i = P + 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	n = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if B != 0 {
		goto r
	}
s:
	T = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if T < 0 {
		goto t
	}
	h = T
u:
	V = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if V < 0 {
		goto v
	}
	f = V
w:
	if f != 0 {
		goto x
	}
	aH = 0
y:
	if aH == 0 {
		goto z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)+44))
	if aI != 0 {
		goto A
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)+20))
	aL = ca & 7
	if aL != 0 {
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if Z != 0 {
		goto C
	}
	a3 = 0
	cp = m.G0
	b = cp - 272
	m.G0 = b
	q = e + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 22736532
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	d = Fn3924(m, 22736608, a5, 2949, b+256)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if d == 0 {
		s = a3
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	c = Fn3924(m, cr, 22736608, 2950, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if c == 0 {
		goto D
	}
	K = b + 256
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(a6) < uint32(f) {
		goto E
	}
	a7 = f
F:
	af = a7 + 8
	if af != 0 {
		goto G
	}
	a8 = l
H:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(K))) = a8
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 64
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(h) < uint32(a4) {
		goto I
	}
	ag = a4
J:
	if ag != 0 {
		goto K
	}
	r = L
	a9 = L
L:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	d4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d4
	cB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	j = b + 60
	Fn3926(m, d, j)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn3926(m, c, b)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	aj = a9 + cB
	bb = aj - r
	if uint32(f) < uint32(bb) {
		goto M
	}
	k = bb
N:
	if 20 <= uint32(k) {
		goto O
	}
	bq = 128
	base.MemoryCopy(m, b+bq, b, bq)
	F = r
h:
	if uint32(aj) <= uint32(F) {
		goto i
	}
	an = b + 188
	ao = F
P:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	de = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, dc, c)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if 0 <= de {
		goto Q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bB != 0 {
		goto R
	}
S:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bC == 0 {
		goto e
	}
	m.T0[bC].(func(*base.Module, int32))(m, b+128)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
e:
	Fn3925(m, c)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	Fn3925(m, d)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ap = b + 256
	bF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bF != 0 {
		goto T
	}
U:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bG
	*(*int64)(unsafe.Add(a, uint32(ap))) = 0
	s = bG
g:
	m.G0 = b + 272
	if s == 0 {
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	G = *(*int32)(unsafe.Add(a, uint32(s)+8))
	v = Fn9499(m, G, 1, 24)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if v == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	bN = v + 16
	if G != 0 {
		goto W
	}
X:
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(bN+G))) = uint8(d1)
	bO = v
	bP = 262
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(l1))) = bO
	d2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Fn9438(m, d2)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto b
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	A = b5
	B = t
	goto c
p:
	Fn9524(m, 2, 4)
	a = m.M
	bR = m.ExcPending
	if bR == 0 {
		w = l
		x = l
		y = l
		z = 1
		goto d
	}
a:
	return
j:
	bV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bV
	Q = l0 - -64
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bW == 4 {
		goto aa
	}
	av = 2
	bY = Fn9548(m, Q, e+28, av)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		goto k
	}
	w = Q
	x = l
	y = av
	z = 9
	goto d
q:
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bT
	goto j
k:
	if N == 2 {
		goto ab
	}
	R = l0 + 80
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aw != 4 {
		goto ac
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b0
	t = 0
l:
	az = 0
	if N != 4 {
		A = az
		B = t
		goto c
	}
	S = l0 + 96
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aA == 6 {
		goto Z
	}
	if aA == 1 {
		A = az
		B = t
		goto c
	}
	aB = 4
	aC = Fn9542(m, S, aB)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if aC != 0 {
		A = aC
		B = t
		goto c
	}
	w = S
	x = 5
	y = aB
	z = 9
	goto d
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bX
	goto k
ab:
	A = l
	B = 1
	goto c
ad:
	ay = 3
	b1 = Fn9548(m, R, e+24, ay)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		w = R
		x = ax
		y = ay
		z = 9
		goto d
	}
	t = 0
	goto l
ac:
	ax = 1
	if aw != ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	t = 1
	goto l
r:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	goto s
t:
	aD = n + T
	aE = 0
	if aE < aD {
		goto ae
	}
	U = aE
af:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = U
	h = U
	goto u
ae:
	U = aD
	goto af
v:
	aF = n + V - h
	aG = 0
	if aG < aF {
		goto ag
	}
	W = aG
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	f = W
	goto w
ag:
	W = aF
	goto ah
x:
	aH = base.B2i32(uint32(h) <= uint32(n))
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	b7 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b7
	goto b
A:
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, h, f, n+i)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aJ
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if b9&64 != 0 {
		goto ai
	}
	aK = 262
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aK
	goto b
ai:
	aK = 6
	goto aj
B:
	aM = 0 - aL
	X = h & aM
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = X
	aN = X + i
	Y = n - X
	if uint32(Y) < uint32(f) {
		goto ak
	}
	aO = f
al:
	o = aO & aM
	if 2 <= uint32(o) {
		goto am
	}
	if o == 0 {
		goto an
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cf = *(*int32)(unsafe.Add(a, uint32(ce<<2)+uint32(_consts[31])))
	H = cf
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	cg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if cg&64 != 0 {
		goto ao
	}
	aQ = 262
ap:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aQ
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Y
	aO = Y
	goto al
am:
	D = Fn9488(m, o, 1, 24)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	aP = D + 16
	if o != 0 {
		goto aq
	}
ar:
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(o+aP))) = uint8(cc)
	H = D
	goto m
aq:
	base.MemoryCopy(m, aP, aN, o)
	goto ar
an:
	cd = *(*int32)(unsafe.Add(a, _consts[30]))
	H = cd
	goto m
ao:
	aQ = 6
	goto ap
C:
	aR = h + i
	if h != 0 {
		goto as
	}
	ac = i
	aT = l
at:
	aU = n + i
	aV = 0
	if uint32(aR) < uint32(ac) {
		goto au
	}
	aW = aV
av:
	p = ac + aW
	if uint32(f) < uint32(aU-p) {
		goto aw
	}
	ae = aU
ax:
	u = ae - p
	if 2 <= uint32(u) {
		goto ay
	}
	if ae == p {
		goto az
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	cn = *(*int32)(unsafe.Add(a, uint32(cm<<2)+uint32(_consts[31])))
	J = cn
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	co = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if co&64 != 0 {
		goto aA
	}
	a2 = 262
aB:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a2
	goto b
as:
	aa = i
aC:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Z+ch))))
	ab = aa + aS
	if uint32(ab) < uint32(aR) {
		aa = ab
		goto aC
	}
	ac = ab
	aT = aS
	goto at
au:
	aW = aV - aT
	goto av
aw:
	aX = f + p
	ad = p
aD:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(Z+ci))))
	I = ad + aY
	if uint32(I) < uint32(aX) {
		ad = I
		goto aD
	}
	aZ = 0
	if uint32(aX) < uint32(I) {
		goto aE
	}
	a0 = aZ
aF:
	ae = I + a0
	goto ax
aE:
	a0 = aZ - aY
	goto aF
ay:
	E = Fn9488(m, u, 1, 24)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	a1 = E + 16
	if u != 0 {
		goto aG
	}
aH:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(u+a1))) = uint8(ck)
	J = E
	goto n
aG:
	base.MemoryCopy(m, a1, p, u)
	goto aH
az:
	cl = *(*int32)(unsafe.Add(a, _consts[30]))
	J = cl
	goto n
aA:
	a2 = 6
	goto aB
D:
	Fn3925(m, d)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	s = a3
	goto g
E:
	a7 = a6
	goto F
G:
	cu = Fn9485(m, af)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a8 = cu
	goto H
i:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dM = m.T0[dL].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bI != 0 {
		goto aI
	}
aJ:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bJ != 0 {
		goto aK
	}
aL:
	g = b + 256
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(aq) < uint32(ar) {
		goto aM
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(bK^-1) < uint32(ar) {
		goto o
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	as = Fn9502(m, dR, 1, ar+bK, 0)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if as == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	dT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bL = as
	bM = dT
aN:
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(bL+bM))) = uint8(dU)
o:
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	Fn3925(m, c)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	Fn3925(m, d)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	s = e
	goto g
f:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH != 0 {
		goto aO
	}
aP:
	Fn3926(m, an, d)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	Fn3926(m, b+128, c)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto i
I:
	ag = h
	goto J
K:
	ah = L
aQ:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cy = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, cw, c)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy < 0 {
		goto e
	}
	ai = ah + 1
	if uint32(ai) < uint32(L+ag) {
		ah = ai
		goto aQ
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = ai
	a9 = cA
	goto L
aR:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bD != 0 {
		goto aS
	}
aT:
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	if bE == 0 {
		goto e
	}
	m.T0[bE].(func(*base.Module, int32))(m, b)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto e
M:
	k = f
	goto N
O:
	if 21 <= k {
		goto aU
	}
	bc = r
	bd = ba
aV:
	if uint32(k) < uint32(bd) {
		goto aW
	}
	am = b + 188
	Fn3926(m, d, am)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn3926(m, c, b+128)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bc
	cR = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if uint32(k) < uint32(cV) {
		goto aX
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm != 0 {
		goto aY
	}
aZ:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if bn != 0 {
		goto a0
	}
a1:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if bo != 0 {
		goto a2
	}
a3:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp != 0 {
		goto a4
	}
a5:
	Fn3926(m, am, d)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn3926(m, b+128, c)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	F = c7
	goto h
aU:
	ak = r
a6:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, cE, c)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG < 0 {
		goto aR
	}
	al = ak + 1
	if uint32(al) < uint32(r+k-20) {
		ak = al
		goto a6
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+264))
	bc = al
	bd = cI
	goto aV
aW:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if be != 0 {
		goto a7
	}
a8:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf != 0 {
		goto a9
	}
ba:
	Fn3926(m, j, d)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn3926(m, b, c)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bg = 128
	base.MemoryCopy(m, b+bg, b, bg)
	F = cK
	goto h
a7:
	m.T0[be].(func(*base.Module, int32))(m, d)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto a8
a9:
	m.T0[bf].(func(*base.Module, int32))(m, c)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto ba
aX:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bh != 0 {
		goto bb
	}
bc:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bi != 0 {
		goto bd
	}
be:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if bj != 0 {
		goto bf
	}
bg:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk != 0 {
		goto bh
	}
bi:
	Fn3926(m, j, d)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn3926(m, b, c)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bl = 128
	base.MemoryCopy(m, b+bl, b, bl)
	F = cZ
	goto h
bb:
	m.T0[bh].(func(*base.Module, int32))(m, am)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto bc
bd:
	m.T0[bi].(func(*base.Module, int32))(m, b+128)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto be
bf:
	m.T0[bj].(func(*base.Module, int32))(m, d)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto bg
bh:
	m.T0[bk].(func(*base.Module, int32))(m, c)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto bi
aY:
	m.T0[bm].(func(*base.Module, int32))(m, j)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto aZ
a0:
	m.T0[bn].(func(*base.Module, int32))(m, b)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto a1
a2:
	m.T0[bo].(func(*base.Module, int32))(m, d)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto a3
a4:
	m.T0[bp].(func(*base.Module, int32))(m, c)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto a5
Q:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if uint32(k) < uint32(dg) {
		goto bj
	}
	Fn3926(m, d, j)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Fn3926(m, c, b)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao + 1
	dl = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dn = m.T0[dm].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if uint32(k) < uint32(dp) {
		goto bk
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bv != 0 {
		goto bl
	}
bm:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bw != 0 {
		goto bn
	}
bo:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dw
	bx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if by != 0 {
		goto bp
	}
bq:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz != 0 {
		goto br
	}
bs:
	Fn3926(m, j, d)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	Fn3926(m, b, c)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bA = 128
	base.MemoryCopy(m, b+bA, b, bA)
	if uint32(bx) < uint32(aj) {
		ao = bx
		goto P
	}
	goto i
bj:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dh
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br == 0 {
		goto f
	}
	m.T0[br].(func(*base.Module, int32))(m, d)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto f
bk:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bs != 0 {
		goto bt
	}
bu:
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	if bt != 0 {
		goto bv
	}
bw:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ds
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu == 0 {
		goto f
	}
	m.T0[bu].(func(*base.Module, int32))(m, d)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto f
bt:
	m.T0[bs].(func(*base.Module, int32))(m, j)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto bu
bv:
	m.T0[bt].(func(*base.Module, int32))(m, b)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto bw
bl:
	m.T0[bv].(func(*base.Module, int32))(m, an)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto bm
bn:
	m.T0[bw].(func(*base.Module, int32))(m, b+128)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto bo
bp:
	m.T0[by].(func(*base.Module, int32))(m, d)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto bq
br:
	m.T0[bz].(func(*base.Module, int32))(m, c)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto bs
R:
	m.T0[bB].(func(*base.Module, int32))(m, an)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto S
aS:
	m.T0[bD].(func(*base.Module, int32))(m, j)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto aT
T:
	Fn9438(m, bF)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto U
aO:
	m.T0[bH].(func(*base.Module, int32))(m, c)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto aP
aI:
	m.T0[bI].(func(*base.Module, int32))(m, b+188)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto aJ
aK:
	m.T0[bJ].(func(*base.Module, int32))(m, b+128)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto aL
aM:
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = dQ
	bM = aq
	goto aN
V:
	d0 = *(*int32)(unsafe.Add(a, _consts[30]))
	bO = d0
	bP = 6
	goto Y
W:
	base.MemoryCopy(m, bN, dY, G)
	goto X
}
func Fn4328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, de, b, L, a6, df, aq, dg, dh, a7, a8, di, a9, ar, ba, bb int32
	var bc, dj, bd, be, q, bf, as, bg, bh, bi, dk, bj, bk, A, bl, bm int32
	var bn, bo, bp, h, c, f, at, bq, br, dl, au, dm, dn, bs, bt, do int32
	var bu, dp, bv, dq, dr, bw, bx, by, ds, av, dt, du, dv, B, bz, bA int32
	var bB, aw, r, ax, C, bC, ay, bD, bE, N, O, bF, bG, dw, dx, dy int32
	var bH, az, dz, aA, dA, dB, dC, dD, dE, bI, bJ, dF, aB, dG, dH, D int32
	var P, bK, dI, l, dJ, bL, dK, dL, dM, dN, bM, dO, g, bN, bO, dP int32
	var Q, E, bP, dQ, s, dR, bQ, dS, aC, aD, bR, bS, bT, R, bU, S int32
	var bV, bW, T, bX, bY, bZ, dT, b0, dU, aE, aF, b1, b2, b3, U, b4 int32
	var V, b5, dV, dW, dX, W, b6, dY, dZ, d0, d1, aG, d2, d3, d4, X int32
	var b7, d5, d6, d7, Y, b8, d8, d9, ea, b9, ca, eb, ec, ed, Z, aa int32
	var F, G, aH, cb, ee, ef, eg, cc, eh, cd, ei, ce, cf, ab, ej, ek int32
	var cg, aI, t, ch, ci, el, u, aJ, ac, em, en, H, eo, ep, eq, aK int32
	var er, cj, ck, es, et, eu, cl, ev, ew, ex, cm, cn, co, cp, cq, ey int32
	var cr, ez, d, eA, cs, eB, eC, aL, aM, eD, ct, aN, cu, ad, ae, eE int32
	var cv, eF, eG, cw, aO, cx, aP, af, eH, aQ, eI, cy, v, eJ, cz, eK int32
	var eL, cA, eM, eN, eO, p, eP, eQ, aR, eR, eS, cB, eT, eU, cC, eV int32
	var eW, w, aS, eX, eY, cD, eZ, cE, i, x, aT, ag, e0, e1, cF, e2 int32
	var aU, e3, cG, j, e4, e5, aV, e6, e7, e8, e9, fa, fb, aW, fc, fd int32
	var aX, fe, ff, fg, aY, fh, cH, n, ah, ai, I, J, fi, fj, fk, cI int32
	var fl, cJ, fm, cK, cL, aj, fn, fo, cM, aZ, y, fp, fq, fr, fs, cN int32
	var ft, cO, fu, fv, fw, K, a0, cP, fx, fy, fz, cQ, fA, cR, fB, cS int32
	var cT, ak, fC, fD, cU, a1, z, fE, fF, fG, fH, a2, cV, fI, fJ, cW int32
	var cX, e, cY, a3, fK, fL, fM, cZ, fN, fO, c0, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, c1, fX, a4, c2, fY, c3, c4, o, al, c5, fZ, f0, f1 int32
	var c6, c7, a5, c8, c9, f2, da, f3, f4, db, f5, f6, f7, f8, f9, dc int32
	var dd, am, an, ao, ap, ga int32
	var gb, gc, gd int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = dm, du, dB, dK, dZ, d3, d9, eb, eA, eB, eN, f3, f8
	k = 0
	de = m.G0
	b = de - 656
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(L-5) <= 4294967291 {
		goto Z
	}
	aq = l0 + 48
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if dg == 6 {
		goto aa
	}
	a7 = 1
	a8 = Fn9542(m, aq, a7)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if a8 != 0 {
		a9 = a8
		goto r
	}
	am = 9
	an = 4
	ao = aq
	ap = a7
c:
	Fn9525(m, am, ap, 0, an, ao)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
b:
	m.G0 = b + 656
	return
Z:
	a6 = 1
	Fn9524(m, a6, 4)
	a = m.M
	df = m.ExcPending
	if df == 0 {
		am = a6
		an = 0
		ao = k
		ap = k
		goto c
	}
a:
	return
r:
	if L != 1 {
		goto ab
	}
	bf = k
ac:
	h = 0
	c = k
	f = bf
d:
	at = a9 + 16
	bq = 58
	br = Fn27947(m, at, bq)
	a = m.M
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if dl == bq {
		goto ad
	}
	au = 0
ae:
	if au != 0 {
		B = at
		bz = au
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	dm = Fn9111(m, b+144, 512, 8562335, b+128)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bs = b + 136
	bt = b + 144
	do = Fn27955(m, bt)
	a = m.M
	bu = Fn11250(m, 25634036, bt, do)
	a = m.M
	if bu == 0 {
		goto af
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = dp + 16
	bv = 0
ag:
	if bv == -1 {
		goto ah
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bx = 58
	by = Fn27947(m, bw, bx)
	a = m.M
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if ds == bx {
		goto ai
	}
	av = 0
aj:
	if av != 0 {
		B = bw
		bz = av
		goto s
	}
	dt = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 144
	du = Fn10001(m, dt, 0, 9233997, b)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto b
aa:
	dh = *(*int32)(unsafe.Add(a, uint32(aq)))
	a9 = dh
	goto r
t:
	am = 9
	an = 5
	ao = dc
	ap = dd
	goto c
ak:
	as = l0 + 80
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bg != 6 {
		goto al
	}
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if bj == 0 {
		A = k
		goto u
	}
	bk = bj
am:
	A = bk + 16
u:
	bl = 4
	bm = 0
	if L != bl {
		h = bm
		c = A
		f = q
		goto d
	}
	bn = l0 + 96
	bo = 7
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bp == bo {
		goto an
	}
	if bp == 1 {
		h = bm
		c = A
		f = q
		goto d
	}
	am = 9
	an = bo
	ao = bn
	ap = bl
	goto c
ab:
	ar = l0 - -64
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ba != 6 {
		goto ao
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bd == 0 {
		q = k
		goto v
	}
	be = bd
ap:
	q = be + 16
v:
	if 3 <= uint32(L) {
		goto ak
	}
	bf = q
	goto ac
ao:
	if ba == 1 {
		q = k
		goto v
	}
	bb = 2
	bc = Fn9542(m, ar, bb)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if bc != 0 {
		be = bc
		goto ap
	}
	dc = ar
	dd = bb
	goto t
al:
	if bg == 1 {
		A = k
		goto u
	}
	bh = 3
	bi = Fn9542(m, as, bh)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if bi == 0 {
		dc = as
		dd = bh
		goto t
	}
	bk = bi
	goto am
an:
	h = bn
	c = A
	f = q
	goto d
s:
	bA = 9157465
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bB == 0 {
		goto aq
	}
	aw = B + 1
	r = bA
	ax = 3
	C = bB
ar:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if C != bC {
		N = r
		O = C
		goto e
	}
	if bC == 0 {
		N = r
		O = C
		goto e
	}
	if ax == 0 {
		N = r
		O = C
		goto e
	}
	ay = 1
	bD = r + ay
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bE != 0 {
		aw = aw + ay
		r = bD
		ax = ax - ay
		C = bE
		goto ar
	}
	N = bD
	O = 0
e:
	bF = N
	bG = O
as:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if bG-dw != 0 {
		D = B
		P = bz
		goto w
	}
	Fn11863(m, 8192, 8556853, 0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, _consts[33]))
	if dy != 0 {
		goto b
	}
	bH = 0
	az = Fn9264(m, B+4, 8990680, 8, bH, bH)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if az != 0 {
		goto at
	}
au:
	dD = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn9536(m, dD, 1, 9087783, 0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto b
ad:
	au = br
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bv = -1
	goto ag
ah:
	dq = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn9536(m, dq, 1, 8826362, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto b
ai:
	av = by
	goto aj
w:
	bK = Fn11250(m, 25544168, D, P-D)
	a = m.M
	if bK != 0 {
		goto av
	}
	l = 0
aw:
	if l == 0 {
		goto ax
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l)))
	dN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bM = Fn11250(m, 25544212, dM, dN)
	a = m.M
	if bM != 0 {
		goto ay
	}
	g = k
az:
	bN = *(*int32)(unsafe.Add(a, _consts[34]))
	bO = *(*int32)(unsafe.Add(a, _consts[35]))
	if bO == 0 {
		X = bN
		goto x
	}
	dP = *(*int32)(unsafe.Add(a, _consts[36]))
	Q = dP
	E = bN
	bP = bO * 24
aA:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q+8))))
	if dQ == 0 {
		T = E
		goto y
	}
	if l2 == E {
		T = E
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(Q)))
	if l2 == s {
		bZ = E
		goto z
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if dR&1 != 0 {
		goto aB
	}
	bT = l2
aC:
	R = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	bU = base.B2i32(R == s)
	if R == s {
		S = bU
		goto f
	}
	if R != 0 {
		bT = R
		goto aC
	}
	S = bU
f:
	bV = S
aD:
	bW = *(*int32)(unsafe.Add(a, _consts[34]))
	if bV != 0 {
		bZ = bW
		goto z
	}
	T = bW
y:
	bX = 24
	bY = bP - bX
	if bY != 0 {
		Q = Q + bX
		E = T
		bP = bY
		goto aA
	}
	X = T
x:
	b7 = 1
	if l3 != 0 {
		goto A
	}
	if l2 == X {
		goto A
	}
	Z = b7
	aa = l1
g:
	F = *(*int32)(unsafe.Add(a, uint32(aa-8)))
	if h == 0 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = 12
	cb = 0
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if ee&4 != 0 {
		goto aE
	}
	cd = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+(ei|aH)<<2)))
	if ce == -1 {
		aI = cb
		goto h
	}
	cf = ce
aF:
	ab = cf + cd
	ej = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if ej != aH {
		goto C
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if ek != 0 {
		goto C
	}
	t = ab
D:
	if t == 0 {
		goto B
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ch == 10 {
		goto aG
	}
	u = t
	aJ = ch
aH:
	if aJ&255 == 6 {
		goto aI
	}
	cl = aJ
aJ:
	if cl&255 == 4 {
		goto aK
	}
	ew = Fn11633(m, u, 0)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	cm = ew
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	if c != 0 {
		goto aM
	}
	cn = 9355702
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cn
	if f != 0 {
		goto aO
	}
	co = 9355702
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = co
	cp = 0
	cq = Fn11845(m, cp, 8560861, b+16)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if cm != 0 {
		d = cq
		goto E
	}
	i = F
	x = cq
	aT = cp
	ag = 0
aQ:
	if x == 0 {
		goto i
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if e0&64 != 0 {
		goto i
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(x)))
	cF = e1 - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto i
	}
	Fn9438(m, x)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if aT == 0 {
		goto F
	}
	n = i
	ah = ag
	ai = 1
j:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = 0
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if fi&4 != 0 {
		goto aR
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+(fm|J)<<2)))
	if cK == -1 {
		aZ = J
		goto k
	}
	cL = cK
aS:
	aj = cL + cJ
	fn = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if fn != J {
		goto G
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if fo != 0 {
		goto G
	}
	y = aj
H:
	if y != 0 {
		goto aT
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	fw = fv | 2
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(fw)
aU:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	a0 = 3
	cP = 0
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if fx&4 != 0 {
		goto aV
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+(fB|a0)<<2)))
	if cS == -1 {
		a1 = cP
		goto l
	}
	cT = cS
aW:
	ak = cT + cR
	fC = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if fC != a0 {
		goto I
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if fD != 0 {
		goto I
	}
	z = ak
J:
	if z == 0 {
		a2 = 2
		goto K
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if fE == 4 {
		goto aX
	}
	fG = Fn11633(m, z, 0)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	a2 = fG
K:
	cX = ai
	e = n
	cY = a2
	a3 = ah
aY:
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(cY)
	fK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if fK == 0 {
		goto L
	}
	if f != 0 {
		goto aZ
	}
a0:
	if c == 0 {
		goto M
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fM != 0 {
		goto M
	}
L:
	cZ = 0
	Fn8924(m, cZ, 1, 8397355, cZ)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
M:
	fO = *(*int32)(unsafe.Add(a, _consts[32]))
	c0 = b + 136
	if c0 != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, _consts[37])) = fO
	*(*int32)(unsafe.Add(a, _consts[38])) = 1
	if cX == 0 {
		goto a3
	}
a4:
	if h == 0 {
		goto N
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	c2 = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	if c2 == 0 {
		goto N
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	c3 = 0
	c4 = c2
	o = fY
	al = c3
	c5 = c3
a5:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+8)))
	if fZ&4 != 0 {
		goto a6
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c6 = f1
	c7 = al
	a5 = f0
	c8 = o + 24
a7:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if c9 == 0 {
		goto O
	}
	if a5 != 0 {
		goto O
	}
	if c9 == 10 {
		goto a8
	}
	da = o
a9:
	f3 = Fn4329(m, e, c6, da, 4)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
O:
	db = c4 - 1
	if db != 0 {
		c4 = db
		o = c8
		al = c7
		c5 = a5
		goto a5
	}
N:
	gc = *(*int64)(unsafe.Add(a, uint32(b+136)))
	*(*int64)(unsafe.Add(a, _consts[37])) = base.I64_rotl(gc, int64(32))
	goto b
aq:
	bF = bA
	bG = 0
	goto as
ba:
	bI = 58
	bJ = Fn27947(m, aA, bI)
	a = m.M
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if dF == bI {
		goto bb
	}
	aB = 0
bc:
	if aB != 0 {
		D = aA
		P = aB
		goto w
	}
	dG = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn9536(m, dG, 1, 9245991, 0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto b
at:
	aA = Fn9244(m, az, b+144, 512, 0)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = Fn9230(m, az, 3)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if aA != 0 {
		goto ba
	}
	goto au
bb:
	aB = bJ
	goto bc
av:
	dI = *(*int32)(unsafe.Add(a, uint32(bK)))
	l = dI
	goto aw
ax:
	dJ = *(*int32)(unsafe.Add(a, _consts[32]))
	bL = 0
	dK = Fn10001(m, dJ, bL, 8596560, bL)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
ay:
	dO = *(*int32)(unsafe.Add(a, uint32(bM)))
	g = dO
	goto az
P:
	eb = Fn9569(m, l3, ca)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = 0
	aa = ed
	goto g
bd:
	if l2 == 0 {
		X = bZ
		goto x
	}
	if g != 0 {
		goto be
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l3 != 0 {
		goto bf
	}
	aG = 8487828
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d1 + 16
	d2 = *(*int32)(unsafe.Add(a, _consts[32]))
	d3 = Fn10001(m, d2, 0, 8945409, b+80)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto b
z:
	goto bd
aB:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+272))
	if bQ == 0 {
		goto bh
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l2)+288))
	aC = dS
	aD = bQ - 1
bi:
	bR = *(*int32)(unsafe.Add(a, uint32(aC)))
	bS = base.B2i32(bR == s)
	if bR == s {
		S = bS
		goto f
	}
	if aD != 0 {
		aC = aC + 4
		aD = aD - 1
		goto bi
	}
	S = bS
	goto f
bh:
	bV = 0
	goto aD
be:
	if l2 == g {
		goto Q
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if dT&1 != 0 {
		goto bj
	}
	b3 = l2
bk:
	U = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	b4 = base.B2i32(U == g)
	if U == g {
		V = b4
		goto m
	}
	if U != 0 {
		b3 = U
		goto bk
	}
	V = b4
m:
	b5 = V
bl:
	if b5 != 0 {
		goto Q
	}
	dV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(l)))
	if l3 != 0 {
		goto bm
	}
	W = 8487828
bn:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = W
	*(*int32)(unsafe.Add(a, uint32(b+116))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dX
	b6 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dW + b6
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dV + b6
	dY = *(*int32)(unsafe.Add(a, _consts[32]))
	dZ = Fn10001(m, dY, 0, 8945308, b+96)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto b
Q:
	if l3 != 0 {
		ca = l2
		goto P
	}
	Z = 1
	aa = l1
	goto g
bj:
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+272))
	if b0 == 0 {
		goto bo
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+288))
	aE = dU
	aF = b0 - 1
bp:
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	b2 = base.B2i32(b1 == g)
	if b1 == g {
		V = b2
		goto m
	}
	if aF != 0 {
		aE = aE + 4
		aF = aF - 1
		goto bp
	}
	V = b2
	goto m
bo:
	b5 = 0
	goto bl
bm:
	W = 8489451
	goto bn
bf:
	aG = 8489451
	goto bg
A:
	if g != 0 {
		goto bq
	}
	b9 = l2
br:
	if l3 == 0 {
		Z = b7
		aa = l1
		goto g
	}
	ca = b9
	goto P
bq:
	if l2 == X {
		b9 = g
		goto br
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if l3 != 0 {
		goto bs
	}
	Y = 8487828
bt:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = Y
	*(*int32)(unsafe.Add(a, uint32(b+68))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d7
	b8 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d6 + b8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d5 + b8
	d8 = *(*int32)(unsafe.Add(a, _consts[32]))
	d9 = Fn10001(m, d8, 0, 8945308, b+48)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto b
bs:
	Y = 8489451
	goto bt
bu:
	cV = 2
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	fJ = fI | cV
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(fJ)
	cW = 0
	cX = cW
	e = j
	cY = cV
	a3 = cW
	goto aY
n:
	fh = 4
	*(*uint16)(unsafe.Add(a, uint32(j)+38)) = uint16(fh)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY
	if h == 0 {
		goto bu
	}
	cH = 0
	n = j
	ah = cH
	ai = cH
	goto j
R:
	ff = Fn9494(m, c)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	aY = ff
	goto n
o:
	fe = 4
	*(*uint16)(unsafe.Add(a, uint32(i)+38)) = uint16(fe)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aX
	n = i
	ah = 1
	ai = 0
	goto j
S:
	fc = Fn9515(m, c)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	aX = fc
	goto o
bv:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aW
	if c == aW {
		aX = aW
		goto o
	}
	goto S
bw:
	fa = Fn9494(m, f)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = fa
	if c != 0 {
		goto R
	}
	aY = 0
	goto n
bx:
	e6 = Fn9515(m, aU)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e6
	if f == 0 {
		goto bv
	}
	e8 = Fn9515(m, f)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e8
	if c != 0 {
		goto S
	}
	aX = 0
	goto o
T:
	e4 = Fn9494(m, cG)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = e4
	if f != 0 {
		goto bw
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aV
	if c == aV {
		aY = aV
		goto n
	}
	goto R
E:
	eA = 25636484
	cs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cs == 0 {
		goto by
	}
	aL = cs
bz:
	aM = *(*int32)(unsafe.Add(a, _consts[39]))
	eD = *(*int32)(unsafe.Add(a, _consts[40]))
	ct = *(*int32)(unsafe.Add(a, uint32(aM+(eD|aL)<<2)))
	if ct == -1 {
		goto bA
	}
	aN = ct + aM
	cu = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if cu == d {
		aP = aN
		goto U
	}
	ad = aN
	ae = cu
bB:
	eE = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if eE != aL {
		goto p
	}
	if ae == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cv != eF {
		goto p
	}
	eG = Fn27942(m, ae+16, d+16, cv)
	a = m.M
	if eG == 0 {
		aP = ad
		goto U
	}
p:
	cw = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if cw == -1 {
		goto bC
	}
	aO = cw + aM
	cx = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if cx != d {
		ad = aO
		ae = cx
		goto bB
	}
	aP = aO
U:
	af = aP
V:
	if af == 0 {
		goto q
	}
	eH = *(*int32)(unsafe.Add(a, _consts[41]))
	aQ = *(*int32)(unsafe.Add(a, uint32(af)))
	eI = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if eH != eI {
		goto q
	}
	cy = 1
	v = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(v)))
	cz = *(*int32)(unsafe.Add(a, uint32(eJ)+44))
	if cz == 0 {
		w = v
		aS = cy
		goto W
	}
	eK = m.T0[cz].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if eK != -1 {
		w = v
		aS = cy
		goto W
	}
	cA = *(*int32)(unsafe.Add(a, uint32(v)+48))
	if 2 <= uint32(cA) {
		goto bD
	}
	eN = Fn11308(m, 25636484, d)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
q:
	p = Fn9514(m, 1, 96)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	aR = 1
	eR = eQ | aR
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(eR)
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aR
	eS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cB = Fn9436(m, eS+aR)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = cB
	eU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cC = eU + 1
	if cC != 0 {
		goto bE
	}
bF:
	eV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(F)+64))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = eW
	w = p
	aS = 0
W:
	Fn9438(m, F)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if Z != 0 {
		goto bG
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l3)))
	cD = eY
bH:
	*(*int32)(unsafe.Add(a, uint32(cD-8))) = w
	eZ = *(*int32)(unsafe.Add(a, uint32(w)+48))
	cE = 1
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = eZ + cE
	i = w
	x = d
	aT = aS
	ag = cE
	goto aQ
B:
	cr = P + 1
	ez = Fn27955(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = ez
	cG = cr
	j = F
	goto T
h:
	t = aI
	goto D
aE:
	ef = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if uint32(aH) < uint32(ef) {
		goto bI
	}
bJ:
	t = 0
	goto D
bI:
	eg = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cc = eg + 192
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+8)))
	if eh != 0 {
		aI = cc
		goto h
	}
	goto bJ
bK:
	aI = cb
	goto h
C:
	cg = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if cg != -1 {
		cf = cg
		goto aF
	}
	goto bK
aG:
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+16)))
	u = ci + 8
	aJ = el
	goto aH
aI:
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	em = int32(*(*int8)(unsafe.Add(a, uint32(ac)+16)))
	if em <= 57 {
		goto bL
	}
	aK = ac
bM:
	er = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if er == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 16
	if c != 0 {
		goto bN
	}
	cj = 9355702
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	if f != 0 {
		goto bP
	}
	ck = 9355702
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck
	es = Fn11845(m, 0, 8560902, b+32)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	d = es
	goto E
X:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	cl = eu
	goto aJ
bL:
	en = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	H = 0
	eo = Fn11629(m, ac+16, en, H, H, H, H, H)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo != 0 {
		goto X
	}
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	aK = eq
	goto bM
bN:
	cj = c
	goto bO
bP:
	ck = f
	goto bQ
aK:
	ev = *(*int32)(unsafe.Add(a, uint32(u)))
	cm = ev
	goto aL
aM:
	cn = c
	goto aN
aO:
	co = f
	goto aP
by:
	eB = Fn11765(m, d)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = eC
	goto bz
bA:
	af = 0
	goto V
bC:
	af = 0
	goto V
bD:
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = cA - 1
	Fn11499(m, aQ)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto q
bE:
	base.MemoryCopy(m, cB, d+16, cC)
	goto bF
bG:
	cD = l1
	goto bH
F:
	aU = P + 1
	e3 = Fn27955(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = e3
	if ag != 0 {
		goto bx
	}
	cG = aU
	j = i
	goto T
i:
	if aT == 0 {
		goto F
	}
	n = i
	ah = ag
	ai = 1
	goto j
k:
	y = aZ
	goto H
aR:
	fj = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if uint32(J) < uint32(fj) {
		goto bR
	}
bS:
	y = 0
	goto H
bR:
	fk = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cI = fk + 0
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+8)))
	if fl != 0 {
		aZ = cI
		goto k
	}
	goto bS
bT:
	aZ = J
	goto k
G:
	cM = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if cM != -1 {
		cL = cM
		goto aS
	}
	goto bT
aT:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if fp == 4 {
		goto bU
	}
	fr = Fn11633(m, y, 0)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cN = fr
bV:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if cN != 0 {
		goto bW
	}
	cO = 0
bX:
	fu = ft&253 | cO
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(fu)
	goto aU
bU:
	fq = *(*int32)(unsafe.Add(a, uint32(y)))
	cN = fq
	goto bV
bW:
	cO = 2
	goto bX
l:
	z = a1
	goto J
aV:
	fy = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if uint32(a0) < uint32(fy) {
		goto bY
	}
bZ:
	z = 0
	goto J
bY:
	fz = *(*int32)(unsafe.Add(a, uint32(K)+16))
	cQ = fz + 48
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+8)))
	if fA != 0 {
		a1 = cQ
		goto l
	}
	goto bZ
b0:
	a1 = cP
	goto l
I:
	cU = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if cU != -1 {
		cT = cU
		goto aW
	}
	goto b0
aX:
	fF = *(*int32)(unsafe.Add(a, uint32(z)))
	a2 = fF
	goto K
aZ:
	fL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fL == 0 {
		goto L
	}
	goto a0
a1:
	gb = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(c0))) = base.I64_rotl(gb, int64(32))
	goto a2
b1:
	if a3 != 0 {
		goto b2
	}
b3:
	gd = *(*int64)(unsafe.Add(a, uint32(b+136)))
	*(*int64)(unsafe.Add(a, _consts[37])) = base.I64_rotl(gd, int64(32))
	f6 = *(*int32)(unsafe.Add(a, _consts[33]))
	if f6 != 0 {
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[32]))
	f8 = Fn9980(m, f7, 8923501, 0)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	goto b
a3:
	fP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fQ = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ == 0 {
		goto b1
	}
	if a3 == 0 {
		goto Y
	}
	fS = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fT = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fU = *(*int32)(unsafe.Add(a, _consts[41]))
	fV = Fn11512(m, fS, fT, e, fU)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if fV != 0 {
		goto Y
	}
	c1 = 0
	Fn8924(m, c1, 1, 8395018, c1)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l
	goto a4
a6:
	c6 = al
	c7 = al + 1
	a5 = c5
	c8 = o + 16
	goto a7
a8:
	f2 = *(*int32)(unsafe.Add(a, uint32(o)))
	da = f2 + 8
	goto a9
b2:
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = f5 - 1
	goto b3
}
func Fn4413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, eR, b, cG, R, eS, eT, eU, cH, S, cI, eV, ab, j, k, f int32
	var p, B, C, ac, aG, cJ, cK, cL, cM, eW, eX, bl, cN, cO, bm, T int32
	var bn, ad, cP, bo, cQ, cR, aH, aI, cS, cT, eY, cU, cV, cW, eZ, cX int32
	var e0, bp, cY, cZ, e1, c0, c1, c2, e2, c3, bq, br, bs, l, e3, c4 int32
	var e4, e5, c5, c6, c7, c8, bt, aJ, aK, aL, aM, bu, c9, e6, e7, da int32
	var ae, af, db, e8, aN, ag, aO, ah, e9, fa, bv, D, dc, c, g, ai int32
	var dd, aP, fb, fc, fd, de, fe, ff, fg, fh, df, aQ, U, bw, h, aR int32
	var aj, dg, fi, fj, fk, dh, fl, di, fm, dj, dk, aS, fn, fo, dl, bx int32
	var aT, fp, fq, dm, fr, fs, dn, E, do, ft, fu, fv, fw, q, dp, dq int32
	var fx, fy, dr, fz, ds, fA, dt, fB, F, fC, fD, fE, aU, fF, fG, fH int32
	var du, fI, fJ, ak, al, am, an, by, dv, bz, dw, bA, dx, bB, dy, bC int32
	var dz, bD, bE, bF, dA, r, s, G, ao, fK, bG, aV, aW, bH, dB, bI int32
	var dC, dD, bJ, aX, aY, bK, dE, dF, dG, bL, aZ, bM, dH, bN, dI, dJ int32
	var bO, t, H, fL, fM, bP, bQ, fN, fO, dK, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, fX, fY, ap, fZ, f0, f1, f2, u, f3, aq, ar, as, bR, dL int32
	var bS, dM, bT, dN, bU, dO, bV, dP, bW, bX, bY, dQ, v, w, I, at int32
	var f4, bZ, a0, a1, b0, dR, b1, dS, dT, b2, a2, a3, b3, dU, dV, dW int32
	var b4, a4, b5, dX, b6, dY, dZ, b7, x, J, d0, f5, f6, au, f7, av int32
	var aw, ax, b8, d1, b9, d2, ca, d3, cb, d4, cc, d5, cd, ce, cf, d6 int32
	var y, z, K, ay, f8, cg, a5, a6, ch, d7, ci, d8, d9, cj, a7, a8 int32
	var ck, ea, eb, ec, cl, a9, cm, ed, cn, ee, ef, co, A, L, f9, ga int32
	var eg, gb, gc, gd, eh, az, ge, gf, N, V, gg, ba, ei, gh, gi, O int32
	var ej, ek, gj, el, gk, gl, em, n, cp, aA, gm, gn, W, d, gp, cq int32
	var gq, gr, en, eo, gs, gt, cr, cs, gu, ep, ct, eq, bb, bc, gv, er int32
	var gw, gx, es, cu, et, cv, bd, X, gy, gz, gA, P, gB, eu, ev, gC int32
	var gD, gE, gF, gG, gH, gI, Y, cw, Z, gJ, gK, gL, gM, be, gN, gO int32
	var ew, gP, ex, gQ, aa, aB, ey, ez, gR, eA, gS, gT, Q, eB, gU, aC int32
	var aD, gV, eC, gW, gX, gY, gZ, g0, g1, g2, eD, eE, o, aE, g3, bf int32
	var i, bg, eF, cx, bh, cy, eG, g4, eH, g5, eI, g6, g7, bi, g8, bj int32
	var eJ, g9, eK, cz, cA, ha, eL, cB, cC, cD, eM, eN, eO, bk, eP, aF int32
	var hb, hc, eQ, hd, he, cE, cF int32
	_, _, _, _ = gs, gG, gN, gZ
	e = 0
	eR = m.G0
	b = eR - 48
	m.G0 = b
	cG = 16
	R = l1 + cG
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R + eS + 1
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	cH = *(*int32)(unsafe.Add(a, uint32(eU)+64))
	if cH != 0 {
		goto Y
	}
	S = 3309
Z:
	cI = m.T0[S].(func(*base.Module, int32) int32)(m, b+cG)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if cI == 6 {
		bv = e
		D = e
		dc = e
		c = e
		goto A
	}
	ab = cI
	j = e
	k = e
	f = e
	p = e
	B = e
	C = e
	ac = e
B:
	if j == 0 {
		goto aa
	}
	switch ab - 4 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
		ae = j
		af = B
	}
i:
	db = m.T0[S].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if db != 6 {
		ab = db
		j = ae
		B = af
		goto B
	}
	aN = k
	ag = f
	aO = p
	ah = C
o:
	if ag != 3 {
		bv = aN
		D = ag
		dc = aO
		c = ah
		goto A
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4326(m, e9, l0, 9186218, 8516848)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	O = ah
c:
	cB = b
	cC = O
	cD = -1
ad:
	if cC == 0 {
		cE = cD
		cF = cB
		goto C
	}
	eM = cD
	eN = cB
	eO = cC
ae:
	bk = eO
af:
	eP = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if aF == 0 {
		goto p
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if hb&64 != 0 {
		goto p
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aF)))
	eQ = hc - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eQ
	if eQ != 0 {
		goto p
	}
	Fn9438(m, aF)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
p:
	Fn9438(m, bk)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if eP != 0 {
		bk = eP
		goto af
	}
	cE = eM
	cF = eN
C:
	m.G0 = cF + 48
	return cE
b:
	aE = Fn9485(m, o&-8+24)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aE))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2))) = aE
	bf = R
	i = c
	bg = aE + 16
ag:
	eF = *(*int32)(unsafe.Add(a, uint32(i)))
	if bf != eF {
		goto ah
	}
	bh = bg
ai:
	cy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cy != 0 {
		goto aj
	}
	eH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if eH != 0 {
		goto ak
	}
al:
	eI = i + 4
am:
	g6 = *(*int32)(unsafe.Add(a, uint32(i)))
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bi = g6 + g7
	g8 = *(*int32)(unsafe.Add(a, uint32(eI)))
	bj = bh + g8
	eJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if eJ != 0 {
		bf = bi
		i = eJ
		bg = bj
		goto ag
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eK = R + g9
	if bi != eK {
		goto an
	}
	cA = bj
ao:
	ha = 0
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(ha)
	eL = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(eL)+12)) = cA - eL - 16
	cB = b
	cC = c
	cD = 1
	goto ad
ap:
	if U == 2 {
		goto aq
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if gR == 0 {
		goto ar
	}
as:
	if c == 0 {
		o = ez
		goto b
	}
	Q = c
	eB = ez
at:
	gU = *(*int32)(unsafe.Add(a, uint32(Q)))
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aD = Fn9485(m, aC&-8+24)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aD))) = 94489280513
	eC = aD + 16
	if aC != 0 {
		goto au
	}
av:
	gW = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+eC))) = uint8(gW)
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gY = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	gZ = Fn11302(m, gX, gY, b+32)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eD = eB - g2 + 1
	eE = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if eE != 0 {
		Q = eE
		eB = eD
		goto at
	}
	o = eD
	goto b
A:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if ai&12 != 0 {
		goto q
	}
	if g == 0 {
		goto q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if bv == dd {
		goto q
	}
	if D == 2 {
		goto r
	}
	if uint32(bv) <= uint32(dd) {
		goto r
	}
	if c == 0 {
		aQ = ai
		U = D
		goto s
	}
	aP = c
aw:
	fb = *(*int32)(unsafe.Add(a, uint32(aP)))
	fc = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	fd = Fn11250(m, g, fb, fc)
	a = m.M
	if fd == 0 {
		goto r
	}
	de = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if de != 0 {
		aP = de
		goto aw
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	aQ = fe
	U = D
s:
	if aQ&12 != 0 {
		goto ap
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		o = bw
		goto b
	}
	if g == 0 {
		o = bw
		goto b
	}
	h = c
	aR = bw
ax:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aj == -1 {
		ba = aR
		goto t
	}
	if U == 0 {
		ba = aR
		goto t
	}
	if base.B2i32(U != 2) == 0 {
		goto ay
	}
	fp = *(*int32)(unsafe.Add(a, uint32(h)))
	fq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dm = Fn11250(m, g, fp, fq)
	a = m.M
	if dm != 0 {
		dn = dm
		goto D
	}
az:
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4326(m, fr, l0, 9186218, 8920922)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	O = c
	goto c
Y:
	S = cH
	goto Z
a:
	return 0
E:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	da = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = da
	af = e7 - da
	goto i
u:
	c9 = m.T0[S].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if c9 != 6 {
		ab = c9
		j = bt
		k = aJ
		f = aK
		p = aL
		C = aM
		ac = bu
		goto B
	}
	aN = aJ
	ag = aK
	aO = aL
	ah = aM
	goto o
v:
	l = Fn9459(m)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l))) = c4
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e4 - c4
	if bs != 0 {
		goto aA
	}
	c5 = k + 1
	c6 = p
	c7 = k
aB:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c7
	if ac == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = l
	c8 = C
aD:
	bt = bq
	aJ = c5
	aK = br
	aL = c6
	aM = c8
	bu = l
	goto u
F:
	bq = aG
	br = f
	bs = 1
	goto v
G:
	bq = aG
	br = c3
	bs = 0
	goto v
j:
	c3 = f | 1
	goto G
H:
	c3 = f | 2
	goto G
I:
	cX = m.T0[S].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if cX == 6 {
		aN = k
		ag = f
		aO = p
		ah = C
		goto o
	}
	bp = cX
aE:
	if bp == 5 {
		goto E
	}
	cY = 2
	cZ = bp - cY
	if uint32(cY) < uint32(cZ) {
		bt = aG
		aJ = k
		aK = f
		aL = p
		aM = C
		bu = ac
		goto u
	}
	switch cZ - 1 {
	case 0:
		goto H
	case 1:
		goto aF
	default:
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(c0) <= uint32(R) {
		goto j
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0-1))))
	if base.B2i32(uint32(c1-48) < 10)|base.B2i32(uint32(c1|32-97) < 26) == 0 {
		goto j
	}
aG:
	c2 = m.T0[S].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if c2 != 6 {
		bp = c2
		goto aE
	}
	aN = k
	ag = f
	aO = p
	ah = C
	goto o
aa:
	if ab == 5 {
		goto E
	}
	aG = 0
	cJ = 2
	cK = ab - cJ
	if uint32(cJ) < uint32(cK) {
		bt = aG
		aJ = k
		aK = f
		aL = p
		aM = C
		bu = ac
		goto u
	}
	switch cK - 1 {
	case 0:
		goto H
	case 1:
		goto aH
	default:
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(cL) <= uint32(R) {
		goto j
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL-1))))
	if base.B2i32(uint32(cM-48) < 10)|base.B2i32(uint32(cM|32-97) < 26) == 0 {
		goto j
	}
	goto I
aH:
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if eW&12 == 8 {
		goto I
	}
	goto F
ab:
	cW = 0
	Fn8924(m, cW, 8192, 8912059, cW)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	bq = j
	br = f
	bs = 1
	goto v
ac:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B != eX-bl {
		ae = j
		af = B
		goto i
	}
	if B == 0 {
		goto aI
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if cN == 0 {
		goto aJ
	}
	cO = 1
	bm = bl + cO
	T = j
	bn = B - cO
	ad = cN
aK:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ad != cP {
		aH = T
		aI = ad
		goto w
	}
	if cP == 0 {
		aH = T
		aI = ad
		goto w
	}
	if bn == 0 {
		aH = T
		aI = ad
		goto w
	}
	bo = 1
	cQ = T + bo
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if cR != 0 {
		bm = bm + bo
		T = cQ
		bn = bn - bo
		ad = cR
		goto aK
	}
	aH = cQ
	aI = 0
w:
	cS = aH
	cT = aI
aL:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	cU = cT - eY
aM:
	if cU != 0 {
		ae = j
		af = B
		goto i
	}
	cV = 0
	ae = cV
	af = cV
	goto i
aI:
	cU = 0
	goto aM
aJ:
	cS = j
	cT = 0
	goto aL
aF:
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if e1&12 != 8 {
		goto F
	}
	goto aG
aA:
	e5 = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e5
	c5 = k
	c6 = p + 1
	c7 = -1
	goto aB
aC:
	c8 = l
	goto aD
r:
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4326(m, gh, l0, 9186218, 8527555)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	O = c
	goto c
q:
	if c == 0 {
		goto aN
	}
	if D != int32(uint32(ai)>>2)&3 {
		goto J
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ff != 0 {
		goto J
	}
	if dc == 0 {
		goto aO
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = fg
	goto b
aN:
	cE = 0
	cF = b
	goto C
J:
	if D != 1 {
		aQ = ai
		U = D
		goto s
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if fh != 0 {
		goto aP
	}
	df = 1
aQ:
	aQ = ai
	U = df
	goto s
aO:
	eM = 0
	eN = b
	eO = c
	goto ae
aP:
	df = 2
	goto aQ
aR:
	o = ba
	goto b
t:
	ei = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ei != 0 {
		h = ei
		aR = ba
		goto ax
	}
	goto aR
D:
	E = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	if fv != 0 {
		goto aS
	}
	if do&255 == 10 {
		goto aT
	}
	eh = E
aU:
	az = *(*int32)(unsafe.Add(a, uint32(eh)))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if ge&64 != 0 {
		N = az
		goto g
	}
	gf = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = gf + 1
	N = az
g:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	V = N
h:
	gg = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ba = gg + aR
	goto t
ay:
	dg = 0
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if fi&4 != 0 {
		goto aV
	}
	di = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(di+(fm|aj)<<2)))
	if dj == -1 {
		bx = dg
		goto x
	}
	dk = dj
aW:
	aS = dk + di
	fn = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if fn != aj {
		goto K
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if fo != 0 {
		goto K
	}
	aT = aS
L:
	if aT == 0 {
		goto az
	}
	dn = aT
	goto D
x:
	aT = bx
	goto L
aV:
	fj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(aj) < uint32(fj) {
		goto aX
	}
aY:
	aT = 0
	goto L
aX:
	fk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dh = fk + aj<<4
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+8)))
	if fl != 0 {
		bx = dh
		goto x
	}
	goto aY
aZ:
	bx = dg
	goto x
K:
	dl = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if dl != -1 {
		dk = dl
		goto aW
	}
	goto aZ
aS:
	if do&255 == 10 {
		goto a0
	}
	q = E
a1:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	dq = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if dq != 3 {
		goto M
	}
	if dp&255 != 9 {
		goto M
	}
	fx = *(*int32)(unsafe.Add(a, _consts[43]))
	fy = *(*int32)(unsafe.Add(a, _consts[44]))
	dr = Fn11504(m, q, 8701267, fx, fy)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if dr != 0 {
		goto a2
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4326(m, fL, l0, 9176515, 8868247)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	O = c
	goto c
a0:
	fw = *(*int32)(unsafe.Add(a, uint32(E)))
	q = fw + 8
	goto a1
M:
	bP = dp & 255
	if bP != 1 {
		goto a3
	}
	bQ = 0
a4:
	switch bQ {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	case 5:
		goto a7
	}
	if bP == 6 {
		goto a8
	}
	f1 = Fn11641(m, q)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	u = f1
N:
	f3 = *(*int32)(unsafe.Add(a, _consts[33]))
	if f3 != 0 {
		goto a9
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f5 = *(*int32)(unsafe.Add(a, uint32(d0)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	au = m.T0[f6].(func(*base.Module, int32, int32, int32) int32)(m, d0, u, bQ)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = au
	if au == 0 {
		goto ba
	}
	if u == 0 {
		V = au
		goto h
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if f9&64 != 0 {
		V = au
		goto h
	}
	ga = *(*int32)(unsafe.Add(a, uint32(u)))
	eg = ga - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = eg
	if eg != 0 {
		V = au
		goto h
	}
	Fn9438(m, u)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = gc
	goto h
a2:
	ds = Fn9252(m, dr, -1)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fB = *(*int32)(unsafe.Add(a, _consts[30]))
	if ds != 0 {
		goto bb
	}
	F = fB
bc:
	fC = *(*int32)(unsafe.Add(a, uint32(E)+52))
	fD = *(*int32)(unsafe.Add(a, uint32(dt)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	aU = m.T0[fE].(func(*base.Module, int32, int32, int32) int32)(m, dt, F, fC)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aU
	if F == 0 {
		ak = aU
		goto y
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if fG&64 != 0 {
		ak = aU
		goto y
	}
	fH = *(*int32)(unsafe.Add(a, uint32(F)))
	du = fH - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = du
	if du != 0 {
		ak = aU
		goto y
	}
	Fn9438(m, F)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = fJ
y:
	if ak != 0 {
		V = ak
		goto h
	}
	al = l0 + 8
	am = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = am + 32
	by = 6
	if (al^an)&3 != 0 {
		goto bd
	}
	if an&3 == 0 {
		goto be
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(dv)
	if dv == 0 {
		goto bf
	}
	bz = l0 + 9
	dw = 5
	bA = am + 33
	if bA&3 == 0 {
		goto bg
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(dx)
	if dx == 0 {
		t = dw
		H = bz
		goto d
	}
	bB = l0 + 10
	dy = 4
	bC = am + 34
	if bC&3 == 0 {
		goto bh
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(dz)
	if dz == 0 {
		t = dy
		H = bB
		goto d
	}
	bD = 3
	bE = l0 + 11
	bF = am + 35
	if bF&bD == 0 {
		goto bi
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(dA)
	if dA == 0 {
		t = bD
		H = bE
		goto d
	}
	r = 2
	s = l0 + 12
	G = am + 36
	ao = 1
k:
	if ao == 0 {
		bO = s
		goto O
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if fK == 0 {
		goto bj
	}
	if uint32(r) < 4 {
		aX = r
		aY = s
		bK = G
		goto P
	}
	bG = r
	aV = s
	aW = G
bk:
	bH = *(*int32)(unsafe.Add(a, uint32(aW)))
	dB = -2139062144
	if (16843008-bH|bH)&dB != dB {
		dE = bG
		dF = aV
		dG = aW
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bH
	bI = 4
	dC = aV + bI
	dD = aW + bI
	bJ = bG - bI
	if 3 < uint32(bJ) {
		bG = bJ
		aV = dC
		aW = dD
		goto bk
	}
	aX = bJ
	aY = dC
	bK = dD
P:
	if aX == 0 {
		bO = aY
		goto O
	}
	dE = aX
	dF = aY
	dG = bK
bl:
	bL = dE
	aZ = dF
	bM = dG
bm:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(dH)
	if dH == 0 {
		goto bn
	}
	bN = 1
	dI = aZ + bN
	dJ = bL - bN
	if dJ != 0 {
		bL = dJ
		aZ = dI
		bM = bM + bN
		goto bm
	}
	bO = dI
O:
	t = 0
	H = bO
d:
	if t != 0 {
		goto bo
	}
bp:
	O = c
	goto c
bb:
	F = ds
	goto bc
bd:
	aX = by
	aY = al
	bK = an
	goto P
be:
	r = by
	s = al
	G = an
	ao = 1
	goto k
bf:
	t = by
	H = al
	goto d
bg:
	r = dw
	s = bz
	G = bA
	ao = 1
	goto k
bh:
	r = dy
	s = bB
	G = bC
	ao = 1
	goto k
bi:
	r = bD
	s = bE
	G = bF
	ao = 1
	goto k
bj:
	t = r
	H = s
	goto d
bn:
	t = bL
	H = aZ
	goto d
bo:
	base.MemoryFill(m, H, int32(0), t)
	goto bp
a5:
	fX = *(*int32)(unsafe.Add(a, _consts[45]))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+168))
	N = fY
	goto g
a6:
	if bP == 4 {
		goto bq
	}
	fT = Fn11633(m, q, 0)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	fV = Fn11639(m, fT)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	N = fV
	goto g
a7:
	fN = Fn11659(m, q)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if fN&1 != 0 {
		goto br
	}
	dK = 192
bs:
	fP = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[31])))
	N = fP
	goto g
a3:
	bQ = dq
	goto a4
br:
	dK = 196
	goto bs
bq:
	fQ = *(*int32)(unsafe.Add(a, uint32(q)))
	fR = Fn11639(m, fQ)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	N = fR
	goto g
a8:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if fZ&64 != 0 {
		u = ap
		goto N
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = f0 + 1
	u = ap
	goto N
a9:
	aq = l0 + 8
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	as = ar + 32
	bR = 6
	if (aq^as)&3 != 0 {
		goto bt
	}
	if as&3 == 0 {
		goto bu
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(dL)
	if dL == 0 {
		goto bv
	}
	bS = l0 + 9
	dM = 5
	bT = ar + 33
	if bT&3 == 0 {
		goto bw
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(dN)
	if dN == 0 {
		x = dM
		J = bS
		goto e
	}
	bU = l0 + 10
	dO = 4
	bV = ar + 34
	if bV&3 == 0 {
		goto bx
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(dP)
	if dP == 0 {
		x = dO
		J = bU
		goto e
	}
	bW = 3
	bX = l0 + 11
	bY = ar + 35
	if bY&bW == 0 {
		goto by
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(dQ)
	if dQ == 0 {
		x = bW
		J = bX
		goto e
	}
	v = 2
	w = l0 + 12
	I = ar + 36
	at = 1
l:
	if at == 0 {
		b7 = w
		goto Q
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if f4 == 0 {
		goto bz
	}
	if uint32(v) < 4 {
		a2 = v
		a3 = w
		b3 = I
		goto R
	}
	bZ = v
	a0 = w
	a1 = I
bA:
	b0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	dR = -2139062144
	if (16843008-b0|b0)&dR != dR {
		dU = bZ
		dV = a0
		dW = a1
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = b0
	b1 = 4
	dS = a0 + b1
	dT = a1 + b1
	b2 = bZ - b1
	if 3 < uint32(b2) {
		bZ = b2
		a0 = dS
		a1 = dT
		goto bA
	}
	a2 = b2
	a3 = dS
	b3 = dT
R:
	if a2 == 0 {
		b7 = a3
		goto Q
	}
	dU = a2
	dV = a3
	dW = b3
bB:
	b4 = dU
	a4 = dV
	b5 = dW
bC:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(dX)
	if dX == 0 {
		goto bD
	}
	b6 = 1
	dY = a4 + b6
	dZ = b4 - b6
	if dZ != 0 {
		b4 = dZ
		a4 = dY
		b5 = b5 + b6
		goto bC
	}
	b7 = dY
Q:
	x = 0
	J = b7
e:
	if x != 0 {
		goto bE
	}
bF:
	O = c
	goto c
bt:
	a2 = bR
	a3 = aq
	b3 = as
	goto R
bu:
	v = bR
	w = aq
	I = as
	at = 1
	goto l
bv:
	x = bR
	J = aq
	goto e
bw:
	v = dM
	w = bS
	I = bT
	at = 1
	goto l
bx:
	v = dO
	w = bU
	I = bV
	at = 1
	goto l
by:
	v = bW
	w = bX
	I = bY
	at = 1
	goto l
bz:
	x = v
	J = w
	goto e
bD:
	x = b4
	J = a4
	goto e
bE:
	base.MemoryFill(m, J, int32(0), x)
	goto bF
ba:
	av = l0 + 8
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ax = aw + 32
	b8 = 6
	if (av^ax)&3 != 0 {
		goto bG
	}
	if ax&3 == 0 {
		goto bH
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(d1)
	if d1 == 0 {
		goto bI
	}
	b9 = l0 + 9
	d2 = 5
	ca = aw + 33
	if ca&3 == 0 {
		goto bJ
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(d3)
	if d3 == 0 {
		A = d2
		L = b9
		goto f
	}
	cb = l0 + 10
	d4 = 4
	cc = aw + 34
	if cc&3 == 0 {
		goto bK
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(d5)
	if d5 == 0 {
		A = d4
		L = cb
		goto f
	}
	cd = 3
	ce = l0 + 11
	cf = aw + 35
	if cf&cd == 0 {
		goto bL
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(d6)
	if d6 == 0 {
		A = cd
		L = ce
		goto f
	}
	y = 2
	z = l0 + 12
	K = aw + 36
	ay = 1
m:
	if ay == 0 {
		co = z
		goto S
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if f8 == 0 {
		goto bM
	}
	if uint32(y) < 4 {
		a7 = y
		a8 = z
		ck = K
		goto T
	}
	cg = y
	a5 = z
	a6 = K
bN:
	ch = *(*int32)(unsafe.Add(a, uint32(a6)))
	d7 = -2139062144
	if (16843008-ch|ch)&d7 != d7 {
		ea = cg
		eb = a5
		ec = a6
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ch
	ci = 4
	d8 = a5 + ci
	d9 = a6 + ci
	cj = cg - ci
	if 3 < uint32(cj) {
		cg = cj
		a5 = d8
		a6 = d9
		goto bN
	}
	a7 = cj
	a8 = d8
	ck = d9
T:
	if a7 == 0 {
		co = a8
		goto S
	}
	ea = a7
	eb = a8
	ec = ck
bO:
	cl = ea
	a9 = eb
	cm = ec
bP:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ed)
	if ed == 0 {
		goto bQ
	}
	cn = 1
	ee = a9 + cn
	ef = cl - cn
	if ef != 0 {
		cl = ef
		a9 = ee
		cm = cm + cn
		goto bP
	}
	co = ee
S:
	A = 0
	L = co
f:
	if A != 0 {
		goto bR
	}
bS:
	O = c
	goto c
bG:
	a7 = b8
	a8 = av
	ck = ax
	goto T
bH:
	y = b8
	z = av
	K = ax
	ay = 1
	goto m
bI:
	A = b8
	L = av
	goto f
bJ:
	y = d2
	z = b9
	K = ca
	ay = 1
	goto m
bK:
	y = d4
	z = cb
	K = cc
	ay = 1
	goto m
bL:
	y = cd
	z = ce
	K = cf
	ay = 1
	goto m
bM:
	A = y
	L = z
	goto f
bQ:
	A = cl
	L = a9
	goto f
bR:
	base.MemoryFill(m, L, int32(0), A)
	goto bS
aT:
	gd = *(*int32)(unsafe.Add(a, uint32(E)))
	eh = gd + 8
	goto aU
aq:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if gj == 0 {
		goto bT
	}
bU:
	if c == 0 {
		o = ek
		goto b
	}
	if ej != 0 {
		goto bV
	}
	em = 8949516
bW:
	n = c
	cp = ek
	aA = 1
bX:
	gm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if gm == -1 {
		aa = cp
		aB = aA
		goto n
	}
	gn = *(*int32)(unsafe.Add(a, uint32(n)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = Fn9485(m, W&-8+24)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	cq = d + 16
	if W != 0 {
		goto bY
	}
bZ:
	gq = 0
	*(*uint8)(unsafe.Add(a, uint32(W+cq))) = uint8(gq)
	if W == 1 {
		goto b0
	}
b1:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eo == 0 {
		goto b2
	}
	cr = eo
b3:
	cs = *(*int32)(unsafe.Add(a, uint32(en)+16))
	gu = *(*int32)(unsafe.Add(a, uint32(en)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(cs+(gu|cr)<<2)))
	if ep == -1 {
		goto b4
	}
	ct = ep + cs
	eq = *(*int32)(unsafe.Add(a, uint32(ct)+20))
	if eq == d {
		cv = ct
		goto U
	}
	bb = ct
	bc = eq
b5:
	gv = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if gv != cr {
		goto z
	}
	if bc == 0 {
		goto z
	}
	er = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if er != gw {
		goto z
	}
	gx = Fn27942(m, bc+16, d+16, er)
	a = m.M
	if gx == 0 {
		cv = bb
		goto U
	}
z:
	es = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if es == -1 {
		goto b6
	}
	cu = es + cs
	et = *(*int32)(unsafe.Add(a, uint32(cu)+20))
	if et != d {
		bb = cu
		bc = et
		goto b5
	}
	cv = cu
U:
	bd = cv
V:
	if bd == 0 {
		goto W
	}
	X = *(*int32)(unsafe.Add(a, uint32(bd)))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if gy&64 == 0 {
		goto b7
	}
b8:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = X
	gA = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = X
	cw = gA
	Z = aA
X:
	gJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if gL&64 == 0 {
		goto b9
	}
ca:
	be = cw + cp
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	gN = Fn11302(m, gK, gJ, b+32)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ew&64 != 0 {
		aa = be
		aB = Z
		goto n
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d)))
	ex = gP - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ex
	if ex != 0 {
		aa = be
		aB = Z
		goto n
	}
	if ew&128 != 0 {
		goto cb
	}
	Fn9438(m, d)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	aa = be
	aB = Z
n:
	ey = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ey != 0 {
		n = ey
		cp = aa
		aA = aB
		goto bX
	}
	o = aa
	goto b
bT:
	el = Fn9462(m)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = el
	Fn11252(m, el, 13, 3310, 0)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto bU
bV:
	em = ej
	goto bW
bY:
	base.MemoryCopy(m, cq, gn, W)
	goto bZ
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	P = Fn11845(m, 0, em, b)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = P
	eu = aA + 1
	ev = *(*int32)(unsafe.Add(a, uint32(P)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if gC == 0 {
		Y = P
		cw = ev
		Z = eu
		goto X
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if gE&64 == 0 {
		goto cc
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	gG = Fn11285(m, gD, d, b+32)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Y = gI
	cw = ev
	Z = eu
	goto X
b0:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if gr == 63 {
		goto W
	}
	goto b1
b2:
	gs = Fn11765(m, d)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cr = gt
	goto b3
b4:
	bd = 0
	goto V
b6:
	bd = 0
	goto V
b7:
	gz = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = gz + 1
	goto b8
cc:
	gF = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = gF + 1
	goto cd
b9:
	gM = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = gM + 1
	goto ca
cb:
	Fn27978(m, d)
	a = m.M
	aa = be
	aB = Z
	goto n
ar:
	eA = Fn9462(m)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eA
	Fn11252(m, eA, 13, 3310, 0)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto as
au:
	base.MemoryCopy(m, eC, gU, aC)
	goto av
ah:
	cx = eF - bf
	if cx != 0 {
		goto ce
	}
cf:
	bh = cx + bg
	goto ai
ce:
	base.MemoryCopy(m, bg, bf, cx)
	goto cf
aj:
	eG = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	if eG != 0 {
		goto cg
	}
ch:
	g4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eI = g4 + 12
	goto am
cg:
	base.MemoryCopy(m, bh, cy+16, eG)
	goto ch
ak:
	g5 = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, bh, g5, eH)
	goto al
an:
	cz = eK - bi
	if cz != 0 {
		goto ci
	}
cj:
	cA = cz + bj
	goto ao
ci:
	base.MemoryCopy(m, bj, bi, cz)
	goto cj
}
func Fn4858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var dO, iX, b, dP, f, iY, iZ, dQ, i0, bH, dR, i1, i2, i3, i4, dS int32
	var i5, g, i6, i7, i8, dT, i9, bI, dU, ja, jb, jc, jd, je, dV, jf int32
	var bf, bg, bJ, jg, dW, bK, bL, bM, dX, dY, dZ, bN, d0, bO, jh, ji int32
	var jj, bP, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, d1, d2, bQ, bR int32
	var d3, ju, d4, jv, d5, bS, d6, bT, jw, jx, jy, d7, jz, d8, d9, bU int32
	var bV, ea, jA, eb, jB, ec, bW, ed, bX, jC, jD, jE, bh, ee, jF, bi int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, ef, eg, jR, bY, t int32
	var eh, jS, jT, jU, bZ, b0, b1, jV, ei, b2, b3, b4, ej, ek, el, b5 int32
	var em, b6, jW, au, en, eo, jX, jY, jZ, j0, j1, j2, b7, j3, j4, av int32
	var ep, j5, aw, ax, j6, eq, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg int32
	var kh, ki, kj, kk, er, kl, km, kn, ko, kp, es, kq, et, kr, ks, eu int32
	var b8, kt, ku, h, b9, ev, kv, L, ew, N, kw, ay, kx, ex, O, ey int32
	var ez, ky, ca, cb, cc, eA, eB, eC, cd, eD, ce, eE, kz, kA, u, kB int32
	var kC, kD, az, eF, kE, eG, kF, kG, kH, kI, kJ, eH, kK, eI, kL, eJ int32
	var eK, K, eL, eM, kM, eN, eO, c, cf, kN, kO, eP, kP, eQ, eR, kQ int32
	var eS, kR, eT, cg, ch, eU, eV, kS, eW, bj, eX, kT, eY, eZ, e0, e1 int32
	var n, kU, kV, kW, kX, e2, kY, e3, e4, kZ, aA, aB, k0, e5, bk, e6 int32
	var e7, k1, k2, e8, k3, k4, k5, e9, k6, k7, bl, fa, ci, k8, k9, fb int32
	var la, lb, lc, cj, ck, fc, ld, j, o, aC, le, fd, P, fe, cl, Q int32
	var E, ff, fg, lf, lg, fh, lh, li, lj, fi, lk, cm, cn, fj, fk, fl int32
	var aD, co, fm, fn, ll, lm, cp, fo, fp, fq, fr, cq, R, aE, ln, cr int32
	var fs, ft, aF, lo, cs, fu, fv, ct, fw, cu, fx, F, fy, aG, aH, v int32
	var S, fz, fA, lp, lq, fB, lr, ls, lt, fC, lu, w, bm, aI, cv, fD int32
	var fE, cw, lv, fF, aJ, lw, lx, ly, bn, T, lz, fG, lA, lB, fH, lC int32
	var fI, x, cx, lD, cy, fJ, fK, cz, bo, aK, U, lE, cA, fL, fM, aL int32
	var lF, cB, fN, fO, cC, fP, fQ, bp, V, fR, fS, fT, cD, fU, cE, fV int32
	var aM, bq, lG, fW, W, cF, fX, fY, lH, lI, lJ, fZ, X, lK, f0, lL int32
	var lM, f1, lN, f2, cG, f3, lO, Y, f4, lP, Z, cH, cI, lQ, cJ, cK int32
	var cL, f5, f6, f7, cM, f8, cN, lR, lS, aN, lT, lU, lV, f9, lW, ga int32
	var lX, gb, gc, gd, ge, lY, gf, d, cO, lZ, l5, gg, l6, gh, gi, l7 int32
	var gj, l8, gk, cP, cQ, gl, gm, l9, gn, br, gp, ma, gq, gr, gs, gt int32
	var p, mb, mc, md, me, gu, mf, gv, gw, mg, aO, aP, mh, gx, bs, gy int32
	var gz, mi, mj, gA, mk, ml, mm, gB, mn, mo, bt, gC, cR, mp, mq, gD int32
	var mr, ms, mt, cS, cT, gE, mu, k, q, aQ, mv, gF, aa, gG, cU, ab int32
	var G, gH, gI, mw, mx, gJ, my, mz, mA, gK, mB, cV, cW, gL, gM, gN int32
	var aR, cX, gO, gP, mC, mD, cY, gQ, gR, gS, gT, cZ, ac, aS, mE, c0 int32
	var gU, gV, aT, mF, c1, gW, gX, c2, gY, c3, gZ, H, g0, aU, aV, y int32
	var ad, g1, g2, mG, mH, g3, mI, mJ, mK, g4, mL, z, bu, aW, c4, g5 int32
	var g6, c5, mM, g7, aX, mN, mO, mP, bv, ae, mQ, g8, mR, mS, g9, mT int32
	var ha, A, c6, mU, c7, hb, hc, c8, bw, aY, af, mV, c9, hd, he, aZ int32
	var mW, da, hf, hg, db, hh, hi, bx, ag, hj, hk, hl, dc, hm, dd, hn int32
	var a0, by, mX, ho, ah, de, hp, hq, mY, mZ, m0, hr, ai, m1, hs, m2 int32
	var m3, ht, m4, hu, df, hv, m5, aj, hw, m6, ak, dg, dh, m7, di, dj int32
	var dk, hx, hy, hz, dl, hA, dm, m8, m9, a1, na, nb, nc, hB, nd, hC int32
	var ne, hD, hE, hF, hG, nf, hH, e, dn, ng, nh, hI, ni, hJ, hK, nj int32
	var hL, nk, hM, do, dp, hN, hO, nl, hP, bz, hQ, nm, hR, hS, hT, hU int32
	var r, nn, no, np, nq, hV, nr, hW, hX, ns, a2, a3, nt, hY, bA, hZ int32
	var h0, nu, nv, h1, nw, nx, ny, h2, nz, nA, bB, h3, dq, nB, nC, h4 int32
	var nD, nE, nF, dr, ds, h5, nG, l, s, a4, nH, h6, al, h7, dt, am int32
	var I, h8, h9, nI, nJ, ia, nK, nL, nM, ib, nN, du, dv, ic, id, ie int32
	var a5, dw, ig, ih, nO, nP, dx, ii, ij, ik, il, dy, an, a6, nQ, dz int32
	var im, in, a7, nR, dA, io, ip, dB, iq, dC, ir, J, is, a8, a9, B int32
	var ao, it, iu, nS, nT, iv, nU, nV, nW, iw, nX, C, bC, ba, dD, ix int32
	var iy, dE, nY, iz, bb, nZ, n0, n1, bD, ap, n2, iA, n3, n4, iB, n5 int32
	var iC, D, dF, n6, dG, iD, iE, dH, bE, bc, aq, n7, dI, iF, iG, bd int32
	var n8, dJ, iH, iI, dK, iJ, iK, bF, ar, iL, iM, iN, dL, iO, dM, iP int32
	var be, bG, n9, iQ, as, dN, iR, iS, oa, ob, oc, iT, at, od, iU, oe int32
	var of, iV, og, iW, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os int32
	var ot, ou, ov, i int32
	var ow, ox, oy, oz, oA, oB int64
	_, _ = ki, oi
	dO = 0
	iX = m.G0
	b = iX - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dO
	dP = l3 | 2
	f = Fn4853(m, l0, l4, l1, 8989422, dP)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if f == 0 {
		goto ao
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	bH = 0
	dR = Fn4877(m, dQ+16, i0, bH, bH, bH)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if i2 != 1 {
		goto t
	}
	if dR != 0 {
		goto ap
	}
aq:
	Fn7980(m, f)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	dS = 0
	Fn9215(m, l0, l4, l3, 2, 1, 37, 8401604, dS)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	i = dS
b:
	m.G0 = b + 336
	return i
a:
	return 0
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9215(m, l0, l4, l3, 2, 1, 61, 9278656, b)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	i = dO
	goto b
t:
	g = Fn4853(m, l0, l4, l2, 8989422, dP)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	if g == 0 {
		goto ar
	}
	dT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bI = 0
	dU = Fn4877(m, dT+16, i9, bI, bI, bI)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	jb = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if jb != 1 {
		goto u
	}
	if dU != 0 {
		goto as
	}
at:
	Fn7980(m, f)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	Fn7980(m, g)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	dV = 0
	Fn9215(m, l0, l4, l3, 2, 1, 37, 8401604, dV)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	i = dV
	goto b
ap:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+228)))
	if i3&128 != 0 {
		goto t
	}
	goto aq
ar:
	Fn7980(m, f)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn9215(m, l0, l4, l3, 2, 1, 61, 9278656, b+16)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	i = 0
	goto b
u:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bf == bg {
		goto v
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if bJ == jg {
		goto au
	}
av:
	Fn7980(m, f)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	Fn7980(m, g)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l1
	Fn9215(m, l0, l4, l3, 2, 1, 25, 8778853, b+192)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	i = 0
	goto b
as:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+228)))
	if jc&128 != 0 {
		goto u
	}
	goto at
v:
	if bf == 0 {
		goto w
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if bP == 0 {
		goto w
	}
	jk = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if jk != 0 {
		goto aw
	}
w:
	Fn7980(m, f)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	Fn7980(m, g)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn9215(m, l0, l4, l3, 2, 1, 61, 9278758, b+32)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	i = 0
	goto b
au:
	dW = 16
	bK = 0
	if bJ == bK {
		bO = bK
		goto x
	}
	bL = bf + dW
	bM = bg + dW
	dX = bJ
ax:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if dY == dZ {
		goto ay
	}
	bO = dY - dZ
x:
	if bO == 0 {
		goto v
	}
	goto av
ay:
	bN = 1
	d0 = dX - bN
	if d0 != 0 {
		bL = bL + bN
		bM = bM + bN
		dX = d0
		goto ax
	}
	bO = bK
	goto x
aw:
	if bg == 0 {
		goto y
	}
	jo = *(*int32)(unsafe.Add(a, uint32(g)))
	if jo == 0 {
		goto y
	}
	jp = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if jp != 0 {
		goto az
	}
y:
	Fn7980(m, f)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	Fn7980(m, g)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	Fn9215(m, l0, l4, l3, 2, 1, 61, 9278758, b+48)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	i = 0
	goto b
az:
	jt = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if jt == 4 {
		goto aA
	}
aB:
	Fn7980(m, f)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	Fn7980(m, g)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l1
	Fn9215(m, l0, l4, l3, 2, 1, 44, 9278589, b+176)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	i = 0
	goto b
aC:
	d7 = *(*int32)(unsafe.Add(a, uint32(g)))
	jz = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	if jz == 4 {
		goto aD
	}
aE:
	Fn7980(m, f)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	Fn7980(m, g)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l1
	Fn9215(m, l0, l4, l3, 2, 1, 44, 9278589, b+160)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	i = 0
	goto b
aA:
	d1 = bP + 16
	d2 = 8620901
	if d1 == d2 {
		goto aF
	}
	bQ = d1
	bR = d2
	d3 = 4
aG:
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+uint32(_consts[47]))))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+uint32(_consts[47]))))
	if d4 == d5 {
		goto aH
	}
	bT = d4 - d5
z:
	if bT == 0 {
		goto aC
	}
	goto aB
aF:
	bT = 0
	goto z
aI:
	bT = 0
	goto z
aH:
	bS = 1
	d6 = d3 - bS
	if d6 != 0 {
		bQ = bQ + bS
		bR = bR + bS
		d3 = d6
		goto aG
	}
	goto aI
aJ:
	bh = 0
	ee = *(*int32)(unsafe.Add(a, uint32(f)+12))
	jF = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	bi = Fn4877(m, ee+16, jF, bh, bh, b+316)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bi
	if bi == 0 {
		goto aK
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+229)))
	if jN&1 != 0 {
		goto aL
	}
	ef = bi
aM:
	eg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	jR = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	bY = Fn11250(m, ef+36, eg+17, jR-1)
	a = m.M
	if bY != 0 {
		goto aN
	}
	kk = *(*int32)(unsafe.Add(a, uint32(b)+312))
	er = *(*int32)(unsafe.Add(a, uint32(f)+20))
	kl = *(*int32)(unsafe.Add(a, uint32(er)+12))
	km = Fn11250(m, kk+80, er+17, kl-1)
	a = m.M
	if km != 0 {
		goto A
	}
	Fn7980(m, f)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	Fn7980(m, g)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l1
	Fn9215(m, l0, l4, l3, 2, 1, 16, 8439963, b+128)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	i = 0
	goto b
aD:
	d8 = d7 + 16
	d9 = 8620901
	if d8 == d9 {
		goto aO
	}
	bU = d8
	bV = d9
	ea = 4
aP:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+uint32(_consts[47]))))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+uint32(_consts[47]))))
	if eb == ec {
		goto aQ
	}
	bX = eb - ec
B:
	if bX == 0 {
		goto aJ
	}
	goto aE
aO:
	bX = 0
	goto B
aR:
	bX = 0
	goto B
aQ:
	bW = 1
	ed = ea - bW
	if ed != 0 {
		bU = bU + bW
		bV = bV + bW
		ea = ed
		goto aP
	}
	goto aR
aK:
	Fn7980(m, f)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	Fn7980(m, g)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jJ
	Fn9215(m, l0, l4, l3, 2, 1, 25, 8578129, b - -64)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn9438(m, jL)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	i = bh
	goto b
aS:
	Fn7980(m, f)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	Fn7980(m, g)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
	Fn9215(m, l0, l4, l3, 2, 1, 25, 8840206, b+144)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	i = bh
	goto b
g:
	Fn7980(m, f)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	Fn7980(m, g)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	i = 1
	goto b
C:
	oh = *(*int32)(unsafe.Add(a, uint32(b)+312))
	oi = Fn4818(m, oh, b+316)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ok == 0 {
		goto g
	}
	Fn7980(m, f)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	Fn7980(m, g)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l2
	on = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = on
	Fn9215(m, l0, l4, l3, 2, 1, 25, 8578129, b+96)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	op = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn9438(m, op)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	i = 0
	goto b
A:
	et = base.B2i32(bY != 0)
	kr = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+12))
	eu = 1
	b8 = ks - eu
	kt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+12))
	h = ku - eu
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	ev = *(*int32)(unsafe.Add(a, uint32(b9)+56))
	if ev != 0 {
		goto aT
	}
	eN = et
	eO = b9
aU:
	c = eO + 36
	cf = 0
	kN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if kN == cf {
		goto aV
	}
	kY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e3 = kY << 2
	e4 = 0 - e3
	if e4 != 0 {
		goto aW
	}
aX:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aB == k0 {
		goto aY
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if k7 == 0 {
		goto aZ
	}
	bl = 0
	fa = cf
a0:
	ci = bl + aA
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k9 = *(*int32)(unsafe.Add(a, uint32(ci+16)))
	fb = (k8 | k9) << 2
	la = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lb = *(*int32)(unsafe.Add(a, uint32(fb+la)))
	*(*int32)(unsafe.Add(a, uint32(ci+12))) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(lc+fb))) = bl
	cj = fa + 1
	ck = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ck) <= uint32(cj) {
		goto a1
	}
	fc = bl + 24
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(ci+32))))
	if ld != 0 {
		bl = fc
		fa = cj
		goto a0
	}
	j = ck
	o = cj
	aC = fc + aA
a2:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if le == 0 {
		goto a3
	}
	fl = *(*int32)(unsafe.Add(a, _consts[48]))
	if fl == 0 {
		cu = j
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, _consts[49]))
	co = 12
	fm = fl * co
	fn = fm - co
	ll = base.I32_div_u_s(fn, co)
	if ll&1 == 0 {
		goto a4
	}
	fr = aD
	cq = j
a5:
	if uint32(fn) < 12 {
		cu = cq
		goto D
	}
	R = fr
	aE = cq
a6:
	ln = *(*int32)(unsafe.Add(a, uint32(R)))
	if c == ln {
		goto a7
	}
	aF = aE
a8:
	lo = *(*int32)(unsafe.Add(a, uint32(R+12)))
	if c == lo {
		goto a9
	}
	ct = aF
ba:
	fw = R + 24
	if fw != aD+fm {
		R = fw
		aE = ct
		goto a6
	}
	cu = ct
D:
	fx = o + 1
	if uint32(j) <= uint32(fx) {
		aM = o
		goto j
	}
	F = aC
	fy = j
	aG = fx
	aH = cu
	v = o
	S = aC
bb:
	fz = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if fz != 0 {
		goto bc
	}
	fT = F
	cD = fy
	fU = aH
	cE = v
bd:
	fV = aG + 1
	if uint32(fV) < uint32(cD) {
		F = fT
		fy = cD
		aG = fV
		aH = fU
		v = cE
		S = S + 24
		goto bb
	}
	aM = cE
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	bq = aM
be:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if lG == 0 {
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, _consts[48]))
	if fW == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[49]))
	cF = 12
	fX = fW * cF
	fY = fX - cF
	lH = base.I32_div_u_s(fY, cF)
	if lH&1 == 0 {
		goto bf
	}
	fZ = W
bg:
	if uint32(fY) < 12 {
		goto c
	}
	X = fZ
bh:
	lK = *(*int32)(unsafe.Add(a, uint32(X)))
	if lK != c {
		goto E
	}
	f0 = X + 4
	lL = *(*int32)(unsafe.Add(a, uint32(f0)))
	if lL != aB {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = bq
E:
	lM = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if lM != c {
		goto F
	}
	f1 = X + 16
	lN = *(*int32)(unsafe.Add(a, uint32(f1)))
	if lN != aB {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = bq
F:
	f2 = X + 24
	if f2 != fX+W {
		X = f2
		goto bh
	}
c:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+312))
	f3 = *(*int32)(unsafe.Add(a, uint32(cG)+100))
	if f3 != 0 {
		goto bi
	}
	gf = cG
bj:
	d = gf + 80
	cO = 0
	lZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if lZ == cO {
		goto bk
	}
	mf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gv = mf << 2
	gw = 0 - gv
	if gw != 0 {
		goto bl
	}
bm:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	mh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aP == mh {
		goto bn
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if mo == 0 {
		goto bo
	}
	bt = 0
	gC = cO
bp:
	cR = bt + aO
	mp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mq = *(*int32)(unsafe.Add(a, uint32(cR+16)))
	gD = (mp | mq) << 2
	mr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ms = *(*int32)(unsafe.Add(a, uint32(gD+mr)))
	*(*int32)(unsafe.Add(a, uint32(cR+12))) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(mt+gD))) = bt
	cS = gC + 1
	cT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(cT) <= uint32(cS) {
		goto bq
	}
	gE = bt + 24
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(cR+32))))
	if mu != 0 {
		bt = gE
		gC = cS
		goto bp
	}
	k = cT
	q = cS
	aQ = gE + aO
br:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if mv == 0 {
		goto bs
	}
	gN = *(*int32)(unsafe.Add(a, _consts[48]))
	if gN == 0 {
		c3 = k
		goto G
	}
	aR = *(*int32)(unsafe.Add(a, _consts[49]))
	cX = 12
	gO = gN * cX
	gP = gO - cX
	mC = base.I32_div_u_s(gP, cX)
	if mC&1 == 0 {
		goto bt
	}
	gT = aR
	cZ = k
bu:
	if uint32(gP) < 12 {
		c3 = cZ
		goto G
	}
	ac = gT
	aS = cZ
bv:
	mE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if d == mE {
		goto bw
	}
	aT = aS
bx:
	mF = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if d == mF {
		goto by
	}
	c2 = aT
bz:
	gY = ac + 24
	if gY != aR+gO {
		ac = gY
		aS = c2
		goto bv
	}
	c3 = c2
G:
	gZ = q + 1
	if uint32(k) <= uint32(gZ) {
		a0 = q
		goto k
	}
	H = aQ
	g0 = k
	aU = gZ
	aV = c3
	y = q
	ad = aQ
bA:
	g1 = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	if g1 != 0 {
		goto bB
	}
	hl = H
	dc = g0
	hm = aV
	dd = y
bC:
	hn = aU + 1
	if uint32(hn) < uint32(dc) {
		H = hl
		g0 = dc
		aU = hn
		aV = hm
		y = dd
		ad = ad + 24
		goto bA
	}
	a0 = dd
k:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a0
	by = a0
bD:
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if mX == 0 {
		goto d
	}
	ho = *(*int32)(unsafe.Add(a, _consts[48]))
	if ho == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[49]))
	de = 12
	hp = ho * de
	hq = hp - de
	mY = base.I32_div_u_s(hq, de)
	if mY&1 == 0 {
		goto bE
	}
	hr = ah
bF:
	if uint32(hq) < 12 {
		goto d
	}
	ai = hr
bG:
	m1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if m1 != d {
		goto H
	}
	hs = ai + 4
	m2 = *(*int32)(unsafe.Add(a, uint32(hs)))
	if m2 != aP {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(hs))) = by
H:
	m3 = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	if m3 != d {
		goto I
	}
	ht = ai + 16
	m4 = *(*int32)(unsafe.Add(a, uint32(ht)))
	if m4 != aP {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ht))) = by
I:
	hu = ai + 24
	if hu != hp+ah {
		ai = hu
		goto bG
	}
d:
	df = *(*int32)(unsafe.Add(a, uint32(b)+312))
	hv = *(*int32)(unsafe.Add(a, uint32(df)+144))
	if hv != 0 {
		goto bH
	}
	hH = df
bI:
	e = hH + 124
	dn = 0
	ng = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ng == dn {
		goto bJ
	}
	nr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hW = nr << 2
	hX = 0 - hW
	if hX != 0 {
		goto bK
	}
bL:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	nt = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a3 == nt {
		goto bM
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+8)))
	if nA == 0 {
		goto bN
	}
	bB = 0
	h3 = dn
bO:
	dq = bB + a2
	nB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	nC = *(*int32)(unsafe.Add(a, uint32(dq+16)))
	h4 = (nB | nC) << 2
	nD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	nE = *(*int32)(unsafe.Add(a, uint32(h4+nD)))
	*(*int32)(unsafe.Add(a, uint32(dq+12))) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(nF+h4))) = bB
	dr = h3 + 1
	ds = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ds) <= uint32(dr) {
		goto bP
	}
	h5 = bB + 24
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(dq+32))))
	if nG != 0 {
		bB = h5
		h3 = dr
		goto bO
	}
	l = ds
	s = dr
	a4 = h5 + a2
bQ:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if nH == 0 {
		goto bR
	}
	ie = *(*int32)(unsafe.Add(a, _consts[48]))
	if ie == 0 {
		dC = l
		goto J
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[49]))
	dw = 12
	ig = ie * dw
	ih = ig - dw
	nO = base.I32_div_u_s(ih, dw)
	if nO&1 == 0 {
		goto bS
	}
	il = a5
	dy = l
bT:
	if uint32(ih) < 12 {
		dC = dy
		goto J
	}
	an = il
	a6 = dy
bU:
	nQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if e == nQ {
		goto bV
	}
	a7 = a6
bW:
	nR = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if e == nR {
		goto bX
	}
	dB = a7
bY:
	iq = an + 24
	if iq != a5+ig {
		an = iq
		a6 = dB
		goto bU
	}
	dC = dB
J:
	ir = s + 1
	if uint32(l) <= uint32(ir) {
		be = s
		goto l
	}
	J = a4
	is = l
	a8 = ir
	a9 = dC
	B = s
	ao = a4
bZ:
	it = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	if it != 0 {
		goto b0
	}
	iN = J
	dL = is
	iO = a9
	dM = B
b1:
	iP = a8 + 1
	if uint32(iP) < uint32(dL) {
		J = iN
		is = dL
		a8 = iP
		a9 = iO
		B = dM
		ao = ao + 24
		goto bZ
	}
	be = dM
l:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = be
	bG = be
b2:
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if n9 == 0 {
		goto e
	}
	iQ = *(*int32)(unsafe.Add(a, _consts[48]))
	if iQ == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, _consts[49]))
	dN = 12
	iR = iQ * dN
	iS = iR - dN
	oa = base.I32_div_u_s(iS, dN)
	if oa&1 == 0 {
		goto b3
	}
	iT = as
b4:
	if uint32(iS) < 12 {
		goto e
	}
	at = iT
b5:
	od = *(*int32)(unsafe.Add(a, uint32(at)))
	if od != e {
		goto K
	}
	iU = at + 4
	oe = *(*int32)(unsafe.Add(a, uint32(iU)))
	if oe != a3 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = bG
K:
	of = *(*int32)(unsafe.Add(a, uint32(at+12)))
	if of != e {
		goto L
	}
	iV = at + 16
	og = *(*int32)(unsafe.Add(a, uint32(iV)))
	if og != a3 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(iV))) = bG
L:
	iW = at + 24
	if iW != iR+as {
		at = iW
		goto b5
	}
e:
	if eN&1 == 0 {
		goto g
	}
	goto C
b6:
	es = int32(*(*uint16)(unsafe.Add(a, uint32(av)+106)))
	kq = es | 2
	*(*uint16)(unsafe.Add(a, uint32(av)+106)) = uint16(kq)
	if es&8 == 0 {
		goto C
	}
	goto A
aL:
	jO = Fn4880(m, b+312)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	if jO == -1 {
		goto aS
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	ef = jQ
	goto aM
aN:
	t = *(*int32)(unsafe.Add(a, uint32(bY)))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(t)+106)))
	if eh&4 != 0 {
		goto b7
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bZ == b0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	jV = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	if b1 == jV {
		goto b8
	}
b9:
	base.MemoryCopy(m, b+200, t, int32(112))
	jW = eh | 4
	*(*uint16)(unsafe.Add(a, uint32(t)+106)) = uint16(jW)
	au = 0
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = au
	*(*int32)(unsafe.Add(a, uint32(t)+92)) = au
	*(*int32)(unsafe.Add(a, uint32(t)+84)) = au
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = au
	en = *(*int32)(unsafe.Add(a, uint32(b)+312))
	eo = *(*int32)(unsafe.Add(a, uint32(g)+20))
	jX = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(en)+40)))
	if jY&128 != 0 {
		goto ca
	}
	j1 = Fn9467(m)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	b7 = j1
cb:
	base.MemoryCopy(m, b7, b+200, int32(112))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b7
	j3 = Fn11292(m, en+36, eo+17, jX-1, b+320)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(j3)))
	ep = *(*int32)(unsafe.Add(a, uint32(g)+20))
	j5 = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	aw = j5 - 1
	ax = Fn9485(m, aw&-8+24)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ax))) = 94489280513
	eq = ax + 16
	if aw != 0 {
		goto cc
	}
cd:
	j7 = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+eq))) = uint8(j7)
	*(*int32)(unsafe.Add(a, uint32(av)+48)) = ax
	j8 = Fn4888(m, t, av, b+316)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	if j8 != -1 {
		goto b6
	}
	Fn7980(m, f)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	Fn7980(m, g)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l2
	kc = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kc
	Fn9215(m, l0, l4, l3, 2, 1, 25, 8578129, b+80)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	ke = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn9438(m, ke)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)+312))
	kh = *(*int32)(unsafe.Add(a, uint32(av)+48))
	ki = Fn11308(m, kg+36, kh)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	i = 0
	goto b
b7:
	Fn7980(m, f)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	Fn7980(m, g)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l1
	Fn9215(m, l0, l4, l3, 2, 1, 16, 8904798, b+112)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	i = 0
	goto b
b8:
	ei = 16
	b2 = 0
	if b1 == b2 {
		b6 = b2
		goto M
	}
	b3 = bZ + ei
	b4 = b0 + ei
	ej = b1
ce:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if ek == el {
		goto cf
	}
	b6 = ek - el
M:
	if b6 == 0 {
		goto g
	}
	goto b9
cf:
	b5 = 1
	em = ej - b5
	if em != 0 {
		b3 = b3 + b5
		b4 = b4 + b5
		ej = em
		goto ce
	}
	b6 = b2
	goto M
ca:
	jZ = Fn9436(m, 112)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	b7 = jZ
	goto cb
cc:
	base.MemoryCopy(m, eq, ep+17, aw)
	goto cd
aT:
	kv = *(*int32)(unsafe.Add(a, uint32(b9)+52))
	L = kv
	ew = ev * 24
	N = et
cg:
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(L+8))))
	if kw == 0 {
		K = N
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+106)))
	if kx&4 != 0 {
		K = N
		goto f
	}
	ex = L + 20
	O = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if uint32(ey) <= uint32(h) {
		K = N
		goto f
	}
	ez = O + 16
	ky = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ca = 0
	if h == ca {
		ce = ca
		goto N
	}
	cb = ez
	cc = ky + 17
	eA = h
ch:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if eB == eC {
		goto ci
	}
	ce = eB - eC
N:
	if ce != 0 {
		K = N
		goto f
	}
	eE = h + ez
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	if kz != 47 {
		K = N
		goto f
	}
	kA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	u = Fn11778(m, kA+17, b8, eE, ey-h)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	kC = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+106)))
	kD = kC | 2
	*(*uint16)(unsafe.Add(a, uint32(ay)+106)) = uint16(kD)
	az = *(*int32)(unsafe.Add(a, uint32(ay)+48))
	eF = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if eF&64 != 0 {
		goto m
	}
	kE = *(*int32)(unsafe.Add(a, uint32(az)))
	eG = kE - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = eG
	if eG != 0 {
		goto m
	}
	if eF&128 != 0 {
		goto cj
	}
	Fn9438(m, az)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
m:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if kG&64 == 0 {
		goto ck
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(ay)+48)) = u
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if kI&64 != 0 {
		goto O
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(O)))
	eH = kJ - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = eH
	if eH != 0 {
		goto O
	}
	Fn9438(m, O)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
O:
	eI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if eI == 0 {
		goto cm
	}
	eK = eI
cn:
	*(*int32)(unsafe.Add(a, uint32(ex))) = u
	*(*int32)(unsafe.Add(a, uint32(L+16))) = eK
	K = 1
f:
	eL = 24
	eM = ew - eL
	if eM != 0 {
		L = L + eL
		ew = eM
		N = K
		goto cg
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b)+312))
	eN = K
	eO = kM
	goto aU
ci:
	cd = 1
	eD = eA - cd
	if eD != 0 {
		cb = cb + cd
		cc = cc + cd
		eA = eD
		goto ch
	}
	ce = ca
	goto N
cj:
	Fn27978(m, az)
	a = m.M
	goto m
ck:
	kH = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = kH + 1
	goto cl
cm:
	kL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eJ = Fn11766(m, u+16, kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = eJ
	eK = eJ
	goto cn
aV:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if kO&8 != 0 {
		goto c
	}
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eP
	kP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eQ = kP << 2
	eR = eP - eQ
	if eR != 0 {
		goto co
	}
cp:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eS
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if kR == eS {
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, _consts[48]))
	if eT == 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, _consts[49]))
	ch = 12
	eU = eT * ch
	eV = eU - ch
	kS = base.I32_div_u_s(eV, ch)
	eW = (kS + 1) & 3
	if eW != 0 {
		goto cq
	}
	e1 = cg
cr:
	if uint32(eV) < 36 {
		goto c
	}
	n = e1
cs:
	kU = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == kU {
		goto ct
	}
cu:
	kV = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if c == kV {
		goto cv
	}
cw:
	kW = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if c == kW {
		goto cx
	}
cy:
	kX = *(*int32)(unsafe.Add(a, uint32(n+36)))
	if c == kX {
		goto cz
	}
cA:
	e2 = n + 48
	if e2 != eU+cg {
		n = e2
		goto cs
	}
	goto c
co:
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryFill(m, kQ+eQ, int32(255), eR)
	goto cp
cq:
	bj = cg
	eX = eW * 12
cB:
	kT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if c == kT {
		goto cC
	}
cD:
	eY = 12
	eZ = bj + eY
	e0 = eX - eY
	if e0 != 0 {
		bj = eZ
		eX = e0
		goto cB
	}
	e1 = eZ
	goto cr
cC:
	*(*int32)(unsafe.Add(a, uint32(bj+4))) = 0
	goto cD
ct:
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 0
	goto cu
cv:
	*(*int32)(unsafe.Add(a, uint32(n+16))) = 0
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(n+28))) = 0
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(n+40))) = 0
	goto cA
aW:
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryFill(m, kZ+e3, int32(255), e4)
	goto aX
aY:
	e5 = 0
	bk = e5
	e6 = e5
cE:
	e7 = bk + aA
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k2 = *(*int32)(unsafe.Add(a, uint32(e7+16)))
	e8 = (k1 | k2) << 2
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k4 = *(*int32)(unsafe.Add(a, uint32(e8+k3)))
	*(*int32)(unsafe.Add(a, uint32(e7+12))) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(k5+e8))) = bk
	e9 = e6 + 1
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(e9) < uint32(k6) {
		bk = bk + 24
		e6 = e9
		goto cE
	}
	goto c
a1:
	bq = ck
	goto be
aZ:
	j = aB
	o = cf
	aC = aA
	goto a2
a3:
	fd = o + 1
	if uint32(j) <= uint32(fd) {
		aM = o
		goto j
	}
	P = aC + 24
	fe = j
	cl = fd
	Q = o
	E = aC
cF:
	ff = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if ff != 0 {
		goto cG
	}
	cm = fe
	cn = Q
	fj = E
cH:
	fk = cl + 1
	if uint32(fk) < uint32(cm) {
		P = P + 24
		fe = cm
		cl = fk
		Q = cn
		E = fj
		goto cF
	}
	aM = cn
	goto j
cG:
	ow = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ff
	*(*int64)(unsafe.Add(a, uint32(E))) = ow
	fg = *(*int32)(unsafe.Add(a, uint32(P+16)))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = fg
	lf = *(*int32)(unsafe.Add(a, uint32(P+20)))
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fh = (fg | lg) << 2
	lh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	li = *(*int32)(unsafe.Add(a, uint32(fh+lh)))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(lj+fh))) = Q * 24
	fi = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(fi) <= uint32(Q) {
		goto P
	}
	if uint32(cl) < uint32(fi) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q
P:
	lk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cm = lk
	cn = Q + 1
	fj = E + 24
	goto cH
a4:
	lm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if c == lm {
		goto cI
	}
	fq = j
cJ:
	fr = aD + 12
	cq = fq
	goto a5
cI:
	cp = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if uint32(cp) < uint32(j) {
		goto cK
	}
	fo = j
cL:
	if uint32(o) < uint32(cp) {
		goto cM
	}
	fp = j
cN:
	fq = fp
	goto cJ
cK:
	fo = cp
	goto cL
cM:
	fp = fo
	goto cN
a7:
	cr = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if uint32(cr) < uint32(aE) {
		goto cO
	}
	fs = aE
cP:
	if uint32(o) < uint32(cr) {
		goto cQ
	}
	ft = aE
cR:
	aF = ft
	goto a8
cO:
	fs = cr
	goto cP
cQ:
	ft = fs
	goto cR
a9:
	cs = *(*int32)(unsafe.Add(a, uint32(R+16)))
	if uint32(cs) < uint32(aF) {
		goto cS
	}
	fu = aF
cT:
	if uint32(o) < uint32(cs) {
		goto cU
	}
	fv = aF
cV:
	ct = fv
	goto ba
cS:
	fu = cs
	goto cT
cU:
	fv = fu
	goto cV
bc:
	ox = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = fz
	*(*int64)(unsafe.Add(a, uint32(F))) = ox
	fA = *(*int32)(unsafe.Add(a, uint32(S)+40))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = fA
	lp = *(*int32)(unsafe.Add(a, uint32(S)+44))
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fB = (fA | lq) << 2
	lr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ls = *(*int32)(unsafe.Add(a, uint32(fB+lr)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(lt+fB))) = v * 24
	fC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(fC) <= uint32(v) {
		goto Q
	}
	if uint32(aG) < uint32(fC) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
Q:
	if uint32(aG) < uint32(aH) {
		goto cW
	}
	w = *(*int32)(unsafe.Add(a, _consts[49]))
	bm = 12
	aI = w + bm
	cv = *(*int32)(unsafe.Add(a, _consts[48]))
	fD = cv * bm
	fE = w + fD
	cw = fD - bm
	lv = base.I32_div_u_s(cw, bm)
	fF = lv & 1
	aJ = aH
cX:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if lw == 0 {
		goto R
	}
	if cv == 0 {
		goto cY
	}
	if fF != 0 {
		bn = w
		goto n
	}
	lx = *(*int32)(unsafe.Add(a, uint32(w)))
	if lx != c {
		bn = aI
		goto n
	}
	ly = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ly != aJ {
		bn = aI
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v
	bn = aI
n:
	if uint32(cw) < 12 {
		goto R
	}
	T = bn
cZ:
	lz = *(*int32)(unsafe.Add(a, uint32(T)))
	if lz != c {
		goto S
	}
	fG = T + 4
	lA = *(*int32)(unsafe.Add(a, uint32(fG)))
	if lA != aJ {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = v
S:
	lB = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if lB != c {
		goto T
	}
	fH = T + 16
	lC = *(*int32)(unsafe.Add(a, uint32(fH)))
	if lC != aJ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = v
T:
	fI = T + 24
	if fI != fE {
		T = fI
		goto cZ
	}
R:
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cv == 0 {
		goto c0
	}
	cx = aJ + 1
	if fF != 0 {
		cz = w
		bo = x
		goto U
	}
	lD = *(*int32)(unsafe.Add(a, uint32(w)))
	if lD != c {
		cz = aI
		bo = x
		goto U
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(cy) < uint32(x) {
		goto c1
	}
	fJ = x
c2:
	if uint32(cy) < uint32(cx) {
		goto c3
	}
	fK = fJ
c4:
	cz = aI
	bo = fK
U:
	if uint32(cw) < 12 {
		bp = x
		V = bo
		goto o
	}
	aK = bo
	U = cz
c5:
	lE = *(*int32)(unsafe.Add(a, uint32(U)))
	if c == lE {
		goto c6
	}
	aL = aK
c7:
	lF = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if c == lF {
		goto c8
	}
	cC = aL
c9:
	fP = U + 24
	if fP != fE {
		aK = cC
		U = fP
		goto c5
	}
	bp = x
	V = cC
o:
	if uint32(V) <= uint32(aG) {
		aJ = V
		goto cX
	}
	fR = bp
	fS = V
da:
	fT = F + 24
	cD = fR
	fU = fS
	cE = v + 1
	goto bd
cW:
	lu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fR = lu
	fS = aH
	goto da
cY:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bp = fQ
	V = fQ
	goto o
c0:
	bp = x
	V = x
	goto o
c1:
	fJ = cy
	goto c2
c3:
	fK = x
	goto c4
c6:
	cA = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if uint32(cA) < uint32(aK) {
		goto db
	}
	fL = aK
dc:
	if uint32(cA) < uint32(cx) {
		goto dd
	}
	fM = fL
de:
	aL = fM
	goto c7
db:
	fL = cA
	goto dc
dd:
	fM = aK
	goto de
c8:
	cB = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if uint32(cB) < uint32(aL) {
		goto df
	}
	fN = aL
dg:
	if uint32(cB) < uint32(cx) {
		goto dh
	}
	fO = fN
di:
	cC = fO
	goto c9
df:
	fN = cB
	goto dg
dh:
	fO = aL
	goto di
bf:
	lI = *(*int32)(unsafe.Add(a, uint32(W)))
	if lI != c {
		goto V
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if lJ != aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bq
V:
	fZ = W + 12
	goto bg
bi:
	lO = *(*int32)(unsafe.Add(a, uint32(cG)+96))
	Y = lO + 20
	f4 = f3 * 24
dj:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(Y-12))))
	if lP == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	cH = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if uint32(cH) < uint32(h) {
		goto h
	}
	cI = Z + 16
	lQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cJ = 0
	if h == cJ {
		cN = cJ
		goto W
	}
	cK = cI
	cL = lQ + 17
	f5 = h
dk:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if f6 == f7 {
		goto dl
	}
	cN = f6 - f7
W:
	if cN != 0 {
		goto h
	}
	if h != cH {
		goto dm
	}
dn:
	lS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aN = Fn11778(m, lS+17, b8, h+cI, cH-h)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if lU&64 != 0 {
		goto X
	}
	lV = *(*int32)(unsafe.Add(a, uint32(Z)))
	f9 = lV - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f9
	if f9 != 0 {
		goto X
	}
	Fn9438(m, Z)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
X:
	ga = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if ga == 0 {
		goto do
	}
	gc = ga
dp:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN
	*(*int32)(unsafe.Add(a, uint32(Y-4))) = gc
h:
	gd = 24
	ge = f4 - gd
	if ge != 0 {
		Y = Y + gd
		f4 = ge
		goto dj
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b)+312))
	gf = lY
	goto bj
dl:
	cM = 1
	f8 = f5 - cM
	if f8 != 0 {
		cK = cK + cM
		cL = cL + cM
		f5 = f8
		goto dk
	}
	cN = cJ
	goto W
dm:
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(h+cI))))
	if lR != 47 {
		goto h
	}
	goto dn
do:
	lX = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	gb = Fn11766(m, aN+16, lX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = gb
	gc = gb
	goto dp
bk:
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l5&8 != 0 {
		goto d
	}
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gg
	l6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gh = l6 << 2
	gi = gg - gh
	if gi != 0 {
		goto dq
	}
dr:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = gj
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if l8 == gj {
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, _consts[48]))
	if gk == 0 {
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, _consts[49]))
	cQ = 12
	gl = gk * cQ
	gm = gl - cQ
	l9 = base.I32_div_u_s(gm, cQ)
	gn = (l9 + 1) & 3
	if gn != 0 {
		goto ds
	}
	gt = cP
dt:
	if uint32(gm) < 36 {
		goto d
	}
	p = gt
du:
	mb = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == mb {
		goto dv
	}
dw:
	mc = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if d == mc {
		goto dx
	}
dy:
	md = *(*int32)(unsafe.Add(a, uint32(p+24)))
	if d == md {
		goto dz
	}
dA:
	me = *(*int32)(unsafe.Add(a, uint32(p+36)))
	if d == me {
		goto dB
	}
dC:
	gu = p + 48
	if gu != gl+cP {
		p = gu
		goto du
	}
	goto d
dq:
	l7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryFill(m, l7+gh, int32(255), gi)
	goto dr
ds:
	br = cP
	gp = gn * 12
dD:
	ma = *(*int32)(unsafe.Add(a, uint32(br)))
	if d == ma {
		goto dE
	}
dF:
	gq = 12
	gr = br + gq
	gs = gp - gq
	if gs != 0 {
		br = gr
		gp = gs
		goto dD
	}
	gt = gr
	goto dt
dE:
	*(*int32)(unsafe.Add(a, uint32(br+4))) = 0
	goto dF
dv:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 0
	goto dw
dx:
	*(*int32)(unsafe.Add(a, uint32(p+16))) = 0
	goto dy
dz:
	*(*int32)(unsafe.Add(a, uint32(p+28))) = 0
	goto dA
dB:
	*(*int32)(unsafe.Add(a, uint32(p+40))) = 0
	goto dC
bl:
	mg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryFill(m, mg+gv, int32(255), gw)
	goto bm
bn:
	gx = 0
	bs = gx
	gy = gx
dG:
	gz = bs + aO
	mi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mj = *(*int32)(unsafe.Add(a, uint32(gz+16)))
	gA = (mi | mj) << 2
	mk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ml = *(*int32)(unsafe.Add(a, uint32(gA+mk)))
	*(*int32)(unsafe.Add(a, uint32(gz+12))) = ml
	mm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(mm+gA))) = bs
	gB = gy + 1
	mn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(gB) < uint32(mn) {
		bs = bs + 24
		gy = gB
		goto dG
	}
	goto d
bq:
	by = cT
	goto bD
bo:
	k = aP
	q = cO
	aQ = aO
	goto br
bs:
	gF = q + 1
	if uint32(k) <= uint32(gF) {
		a0 = q
		goto k
	}
	aa = aQ + 24
	gG = k
	cU = gF
	ab = q
	G = aQ
dH:
	gH = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if gH != 0 {
		goto dI
	}
	cV = gG
	cW = ab
	gL = G
dJ:
	gM = cU + 1
	if uint32(gM) < uint32(cV) {
		aa = aa + 24
		gG = cV
		cU = gM
		ab = cW
		G = gL
		goto dH
	}
	a0 = cW
	goto k
dI:
	oy = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = gH
	*(*int64)(unsafe.Add(a, uint32(G))) = oy
	gI = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = gI
	mw = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gJ = (gI | mx) << 2
	my = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mz = *(*int32)(unsafe.Add(a, uint32(gJ+my)))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(mA+gJ))) = ab * 24
	gK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(gK) <= uint32(ab) {
		goto Y
	}
	if uint32(cU) < uint32(gK) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ab
Y:
	mB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cV = mB
	cW = ab + 1
	gL = G + 24
	goto dJ
bt:
	mD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d == mD {
		goto dK
	}
	gS = k
dL:
	gT = aR + 12
	cZ = gS
	goto bu
dK:
	cY = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if uint32(cY) < uint32(k) {
		goto dM
	}
	gQ = k
dN:
	if uint32(q) < uint32(cY) {
		goto dO
	}
	gR = k
dP:
	gS = gR
	goto dL
dM:
	gQ = cY
	goto dN
dO:
	gR = gQ
	goto dP
bw:
	c0 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if uint32(c0) < uint32(aS) {
		goto dQ
	}
	gU = aS
dR:
	if uint32(q) < uint32(c0) {
		goto dS
	}
	gV = aS
dT:
	aT = gV
	goto bx
dQ:
	gU = c0
	goto dR
dS:
	gV = gU
	goto dT
by:
	c1 = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	if uint32(c1) < uint32(aT) {
		goto dU
	}
	gW = aT
dV:
	if uint32(q) < uint32(c1) {
		goto dW
	}
	gX = aT
dX:
	c2 = gX
	goto bz
dU:
	gW = c1
	goto dV
dW:
	gX = gW
	goto dX
bB:
	oz = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g1
	*(*int64)(unsafe.Add(a, uint32(H))) = oz
	g2 = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = g2
	mG = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g3 = (g2 | mH) << 2
	mI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mJ = *(*int32)(unsafe.Add(a, uint32(g3+mI)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(mK+g3))) = y * 24
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(g4) <= uint32(y) {
		goto Z
	}
	if uint32(aU) < uint32(g4) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
Z:
	if uint32(aU) < uint32(aV) {
		goto dY
	}
	z = *(*int32)(unsafe.Add(a, _consts[49]))
	bu = 12
	aW = z + bu
	c4 = *(*int32)(unsafe.Add(a, _consts[48]))
	g5 = c4 * bu
	g6 = z + g5
	c5 = g5 - bu
	mM = base.I32_div_u_s(c5, bu)
	g7 = mM & 1
	aX = aV
dZ:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if mN == 0 {
		goto aa
	}
	if c4 == 0 {
		goto d0
	}
	if g7 != 0 {
		bv = z
		goto p
	}
	mO = *(*int32)(unsafe.Add(a, uint32(z)))
	if mO != d {
		bv = aW
		goto p
	}
	mP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if mP != aX {
		bv = aW
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y
	bv = aW
p:
	if uint32(c5) < 12 {
		goto aa
	}
	ae = bv
d1:
	mQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if mQ != d {
		goto ab
	}
	g8 = ae + 4
	mR = *(*int32)(unsafe.Add(a, uint32(g8)))
	if mR != aX {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = y
ab:
	mS = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if mS != d {
		goto ac
	}
	g9 = ae + 16
	mT = *(*int32)(unsafe.Add(a, uint32(g9)))
	if mT != aX {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = y
ac:
	ha = ae + 24
	if ha != g6 {
		ae = ha
		goto d1
	}
aa:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if c4 == 0 {
		goto d2
	}
	c6 = aX + 1
	if g7 != 0 {
		c8 = z
		bw = A
		goto ad
	}
	mU = *(*int32)(unsafe.Add(a, uint32(z)))
	if mU != d {
		c8 = aW
		bw = A
		goto ad
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(c7) < uint32(A) {
		goto d3
	}
	hb = A
d4:
	if uint32(c7) < uint32(c6) {
		goto d5
	}
	hc = hb
d6:
	c8 = aW
	bw = hc
ad:
	if uint32(c5) < 12 {
		bx = A
		ag = bw
		goto q
	}
	aY = bw
	af = c8
d7:
	mV = *(*int32)(unsafe.Add(a, uint32(af)))
	if d == mV {
		goto d8
	}
	aZ = aY
d9:
	mW = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if d == mW {
		goto ea
	}
	db = aZ
eb:
	hh = af + 24
	if hh != g6 {
		aY = db
		af = hh
		goto d7
	}
	bx = A
	ag = db
q:
	if uint32(ag) <= uint32(aU) {
		aX = ag
		goto dZ
	}
	hj = bx
	hk = ag
ec:
	hl = H + 24
	dc = hj
	hm = hk
	dd = y + 1
	goto bC
dY:
	mL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hj = mL
	hk = aV
	goto ec
d0:
	hi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bx = hi
	ag = hi
	goto q
d2:
	bx = A
	ag = A
	goto q
d3:
	hb = c7
	goto d4
d5:
	hc = A
	goto d6
d8:
	c9 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if uint32(c9) < uint32(aY) {
		goto ed
	}
	hd = aY
ee:
	if uint32(c9) < uint32(c6) {
		goto ef
	}
	he = hd
eg:
	aZ = he
	goto d9
ed:
	hd = c9
	goto ee
ef:
	he = aY
	goto eg
ea:
	da = *(*int32)(unsafe.Add(a, uint32(af+16)))
	if uint32(da) < uint32(aZ) {
		goto eh
	}
	hf = aZ
ei:
	if uint32(da) < uint32(c6) {
		goto ej
	}
	hg = hf
ek:
	db = hg
	goto eb
eh:
	hf = da
	goto ei
ej:
	hg = aZ
	goto ek
bE:
	mZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if mZ != d {
		goto ae
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if m0 != aP {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = by
ae:
	hr = ah + 12
	goto bF
bH:
	m5 = *(*int32)(unsafe.Add(a, uint32(df)+140))
	aj = m5 + 20
	hw = hv * 24
el:
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(aj-12))))
	if m6 == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if uint32(dg) < uint32(h) {
		goto i
	}
	dh = ak + 16
	m7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	di = 0
	if h == di {
		dm = di
		goto af
	}
	dj = dh
	dk = m7 + 17
	hx = h
em:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if hy == hz {
		goto en
	}
	dm = hy - hz
af:
	if dm != 0 {
		goto i
	}
	if h != dg {
		goto eo
	}
ep:
	m9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = Fn11778(m, m9+17, b8, h+dh, dg-h)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if nb&64 != 0 {
		goto ag
	}
	nc = *(*int32)(unsafe.Add(a, uint32(ak)))
	hB = nc - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hB
	if hB != 0 {
		goto ag
	}
	Fn9438(m, ak)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
ag:
	hC = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if hC == 0 {
		goto eq
	}
	hE = hC
er:
	*(*int32)(unsafe.Add(a, uint32(aj))) = a1
	*(*int32)(unsafe.Add(a, uint32(aj-4))) = hE
i:
	hF = 24
	hG = hw - hF
	if hG != 0 {
		aj = aj + hF
		hw = hG
		goto el
	}
	nf = *(*int32)(unsafe.Add(a, uint32(b)+312))
	hH = nf
	goto bI
en:
	dl = 1
	hA = hx - dl
	if hA != 0 {
		dj = dj + dl
		dk = dk + dl
		hx = hA
		goto em
	}
	dm = di
	goto af
eo:
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+dh))))
	if m8 != 47 {
		goto i
	}
	goto ep
eq:
	ne = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	hD = Fn11766(m, a1+16, ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = hD
	hE = hD
	goto er
bJ:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if nh&8 != 0 {
		goto e
	}
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = hI
	ni = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hJ = ni << 2
	hK = hI - hJ
	if hK != 0 {
		goto es
	}
et:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = hL
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if nk == hL {
		goto e
	}
	hM = *(*int32)(unsafe.Add(a, _consts[48]))
	if hM == 0 {
		goto e
	}
	do = *(*int32)(unsafe.Add(a, _consts[49]))
	dp = 12
	hN = hM * dp
	hO = hN - dp
	nl = base.I32_div_u_s(hO, dp)
	hP = (nl + 1) & 3
	if hP != 0 {
		goto eu
	}
	hU = do
ev:
	if uint32(hO) < 36 {
		goto e
	}
	r = hU
ew:
	nn = *(*int32)(unsafe.Add(a, uint32(r)))
	if e == nn {
		goto ex
	}
ey:
	no = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if e == no {
		goto ez
	}
eA:
	np = *(*int32)(unsafe.Add(a, uint32(r+24)))
	if e == np {
		goto eB
	}
eC:
	nq = *(*int32)(unsafe.Add(a, uint32(r+36)))
	if e == nq {
		goto eD
	}
eE:
	hV = r + 48
	if hV != hN+do {
		r = hV
		goto ew
	}
	goto e
es:
	nj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryFill(m, nj+hJ, int32(255), hK)
	goto et
eu:
	bz = do
	hQ = hP * 12
eF:
	nm = *(*int32)(unsafe.Add(a, uint32(bz)))
	if e == nm {
		goto eG
	}
eH:
	hR = 12
	hS = bz + hR
	hT = hQ - hR
	if hT != 0 {
		bz = hS
		hQ = hT
		goto eF
	}
	hU = hS
	goto ev
eG:
	*(*int32)(unsafe.Add(a, uint32(bz+4))) = 0
	goto eH
ex:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 0
	goto ey
ez:
	*(*int32)(unsafe.Add(a, uint32(r+16))) = 0
	goto eA
eB:
	*(*int32)(unsafe.Add(a, uint32(r+28))) = 0
	goto eC
eD:
	*(*int32)(unsafe.Add(a, uint32(r+40))) = 0
	goto eE
bK:
	ns = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryFill(m, ns+hW, int32(255), hX)
	goto bL
bM:
	hY = 0
	bA = hY
	hZ = hY
eI:
	h0 = bA + a2
	nu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	nv = *(*int32)(unsafe.Add(a, uint32(h0+16)))
	h1 = (nu | nv) << 2
	nw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	nx = *(*int32)(unsafe.Add(a, uint32(h1+nw)))
	*(*int32)(unsafe.Add(a, uint32(h0+12))) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(ny+h1))) = bA
	h2 = hZ + 1
	nz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(h2) < uint32(nz) {
		bA = bA + 24
		hZ = h2
		goto eI
	}
	goto e
bP:
	bG = ds
	goto b2
bN:
	l = a3
	s = dn
	a4 = a2
	goto bQ
bR:
	h6 = s + 1
	if uint32(l) <= uint32(h6) {
		be = s
		goto l
	}
	al = a4 + 24
	h7 = l
	dt = h6
	am = s
	I = a4
eJ:
	h8 = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if h8 != 0 {
		goto eK
	}
	du = h7
	dv = am
	ic = I
eL:
	id = dt + 1
	if uint32(id) < uint32(du) {
		al = al + 24
		h7 = du
		dt = id
		am = dv
		I = ic
		goto eJ
	}
	be = dv
	goto l
eK:
	oA = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h8
	*(*int64)(unsafe.Add(a, uint32(I))) = oA
	h9 = *(*int32)(unsafe.Add(a, uint32(al+16)))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = h9
	nI = *(*int32)(unsafe.Add(a, uint32(al+20)))
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ia = (h9 | nJ) << 2
	nK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	nL = *(*int32)(unsafe.Add(a, uint32(ia+nK)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(nM+ia))) = am * 24
	ib = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(ib) <= uint32(am) {
		goto ah
	}
	if uint32(dt) < uint32(ib) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = am
ah:
	nN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	du = nN
	dv = am + 1
	ic = I + 24
	goto eL
bS:
	nP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if e == nP {
		goto eM
	}
	ik = l
eN:
	il = a5 + 12
	dy = ik
	goto bT
eM:
	dx = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if uint32(dx) < uint32(l) {
		goto eO
	}
	ii = l
eP:
	if uint32(s) < uint32(dx) {
		goto eQ
	}
	ij = l
eR:
	ik = ij
	goto eN
eO:
	ii = dx
	goto eP
eQ:
	ij = ii
	goto eR
bV:
	dz = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if uint32(dz) < uint32(a6) {
		goto eS
	}
	im = a6
eT:
	if uint32(s) < uint32(dz) {
		goto eU
	}
	in = a6
eV:
	a7 = in
	goto bW
eS:
	im = dz
	goto eT
eU:
	in = im
	goto eV
bX:
	dA = *(*int32)(unsafe.Add(a, uint32(an+16)))
	if uint32(dA) < uint32(a7) {
		goto eW
	}
	io = a7
eX:
	if uint32(s) < uint32(dA) {
		goto eY
	}
	ip = a7
eZ:
	dB = ip
	goto bY
eW:
	io = dA
	goto eX
eY:
	ip = io
	goto eZ
b0:
	oB = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = it
	*(*int64)(unsafe.Add(a, uint32(J))) = oB
	iu = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = iu
	nS = *(*int32)(unsafe.Add(a, uint32(ao)+44))
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	iv = (iu | nT) << 2
	nU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	nV = *(*int32)(unsafe.Add(a, uint32(iv+nU)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(nW+iv))) = B * 24
	iw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if uint32(iw) <= uint32(B) {
		goto ai
	}
	if uint32(a8) < uint32(iw) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
ai:
	if uint32(a8) < uint32(a9) {
		goto e0
	}
	C = *(*int32)(unsafe.Add(a, _consts[49]))
	bC = 12
	ba = C + bC
	dD = *(*int32)(unsafe.Add(a, _consts[48]))
	ix = dD * bC
	iy = C + ix
	dE = ix - bC
	nY = base.I32_div_u_s(dE, bC)
	iz = nY & 1
	bb = a9
e1:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if nZ == 0 {
		goto aj
	}
	if dD == 0 {
		goto e2
	}
	if iz != 0 {
		bD = C
		goto r
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if n0 != e {
		bD = ba
		goto r
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if n1 != bb {
		bD = ba
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B
	bD = ba
r:
	if uint32(dE) < 12 {
		goto aj
	}
	ap = bD
e3:
	n2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if n2 != e {
		goto ak
	}
	iA = ap + 4
	n3 = *(*int32)(unsafe.Add(a, uint32(iA)))
	if n3 != bb {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = B
ak:
	n4 = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	if n4 != e {
		goto al
	}
	iB = ap + 16
	n5 = *(*int32)(unsafe.Add(a, uint32(iB)))
	if n5 != bb {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = B
al:
	iC = ap + 24
	if iC != iy {
		ap = iC
		goto e3
	}
aj:
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if dD == 0 {
		goto e4
	}
	dF = bb + 1
	if iz != 0 {
		dH = C
		bE = D
		goto am
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if n6 != e {
		dH = ba
		bE = D
		goto am
	}
	dG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(dG) < uint32(D) {
		goto e5
	}
	iD = D
e6:
	if uint32(dG) < uint32(dF) {
		goto e7
	}
	iE = iD
e8:
	dH = ba
	bE = iE
am:
	if uint32(dE) < 12 {
		bF = D
		ar = bE
		goto s
	}
	bc = bE
	aq = dH
e9:
	n7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if e == n7 {
		goto fa
	}
	bd = bc
fb:
	n8 = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	if e == n8 {
		goto fc
	}
	dK = bd
fd:
	iJ = aq + 24
	if iJ != iy {
		bc = dK
		aq = iJ
		goto e9
	}
	bF = D
	ar = dK
s:
	if uint32(ar) <= uint32(a8) {
		bb = ar
		goto e1
	}
	iL = bF
	iM = ar
fe:
	iN = J + 24
	dL = iL
	iO = iM
	dM = B + 1
	goto b1
e0:
	nX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	iL = nX
	iM = a9
	goto fe
e2:
	iK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bF = iK
	ar = iK
	goto s
e4:
	bF = D
	ar = D
	goto s
e5:
	iD = dG
	goto e6
e7:
	iE = D
	goto e8
fa:
	dI = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if uint32(dI) < uint32(bc) {
		goto ff
	}
	iF = bc
fg:
	if uint32(dI) < uint32(dF) {
		goto fh
	}
	iG = iF
fi:
	bd = iG
	goto fb
ff:
	iF = dI
	goto fg
fh:
	iG = bc
	goto fi
fc:
	dJ = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	if uint32(dJ) < uint32(bd) {
		goto fj
	}
	iH = bd
fk:
	if uint32(dJ) < uint32(dF) {
		goto fl
	}
	iI = iH
fm:
	dK = iI
	goto fd
fj:
	iH = dJ
	goto fk
fl:
	iI = bd
	goto fm
b3:
	ob = *(*int32)(unsafe.Add(a, uint32(as)))
	if ob != e {
		goto an
	}
	oc = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if oc != a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bG
an:
	iT = as + 12
	goto b4
}
func Fn7229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, bL, b, bM, aC, bN, bO, al, aD, aE, aF, aG, S, T, O, U int32
	var V, bP, bQ, bR, d, P, aH, n, aI, bS, bT, bU, o, am, bV, g int32
	var bW, bX, c, bY, u, W, bZ, b0, v, b1, Q, b2, aJ, aK, b3, aL int32
	var aM, b4, b5, b6, aN, e, b7, h, b8, aO, aP, b9, ca, cb, cc, cd int32
	var w, aQ, aR, X, ce, cf, x, Y, aS, an, aT, cg, ch, ci, ao, ap int32
	var aU, cj, I, J, aV, aW, ck, cl, aq, ar, aX, Z, aY, cm, cn, aZ int32
	var co, a0, aa, cp, cq, a1, cr, cs, ct, a2, p, a3, cu, ab, cv, a4 int32
	var q, ac, cw, cx, ad, y, as, a5, cy, a6, at, cz, a7, a8, cA, K int32
	var a9, cB, ba, au, cC, bb, bc, cD, av, aw, cE, cF, bd, cG, be, bf int32
	var i, bg, bh, cH, cI, cJ, bi, cK, bj, bk, bl, cL, ae, ax, L, bm int32
	var bn, cM, cN, cO, cP, cQ, af, cR, cS, cT, cU, bo, cV, bp, ag, cW int32
	var cX, bq, ah, br, cY, R, ai, cZ, ay, c0, N, bs, bt, c1, c2, c3 int32
	var c4, c5, c6, z, r, A, B, C, D, c7, bu, f, bv, bw, bx, az int32
	var by, bz, aA, aB, bA, bB, c8, c9, da, db, bC, dc, dd, de, bD, df int32
	var aj int32
	var ak, j, bE, k, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, dt, bF, s, t, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, E, F, G, H, bG, bH, bI, bJ, dW, dX, dY, dZ, d0, d1, bK int64
	_, _, _, _, _, _, _ = bS, bT, bU, cN, cP, c2, c4
	l = 0
	ak = 0
	bL = m.G0
	b = bL - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	if l2 == 1 {
		goto t
	}
	aD = 5648
	if l3|l4 == 0 {
		goto u
	}
	aE = 8772081
	aF = 5647
	if l3 == 0 {
		goto j
	}
	if l4 != 0 {
		goto j
	}
	S = aE
	T = aF
	O = aD
	U = l
	V = 0
g:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 252
	bQ = Fn9560(m, bP, S, b+32)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == -1 {
		aj = b
		goto e
	}
	d = V
	P = T
	aH = O
	n = U
	aI = O
v:
	bS = 25552272
	j = *(*int64)(unsafe.Add(a, _consts[50]))
	bE = 0
	*(*int64)(unsafe.Add(a, _consts[50])) = bE
	bT = 25552280
	k = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, _consts[51])) = bE
	bU = 25552288
	o = *(*int32)(unsafe.Add(a, _consts[52]))
	am = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = am
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(am)
	dg = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	dh = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dh
	di = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = di
	dj = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	dk = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	dl = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	bV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	g = Fn9488(m, bV, 4, am)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	c = Fn9488(m, bX, 4, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if l2 != 1 {
		goto k
	}
	if l3 == 0 {
		goto k
	}
	u = b + 200
	W = b + 128
w:
	dm = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, _consts[54])) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, _consts[55])) = dn
	do = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, _consts[56])) = do
	dp = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, _consts[57])) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, _consts[58])) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, _consts[59])) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, _consts[50])) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, _consts[51])) = dt
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+16))
	*(*int32)(unsafe.Add(a, _consts[52])) = bZ
l:
	bF = 32
	s = int64(uint64(k) >> (uint(bF) % 64))
	t = int64(uint64(j) >> (uint(bF) % 64))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if b0 != 0 {
		goto x
	}
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	aa = *(*int32)(unsafe.Add(a, uint32(a0)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+9)))
	if cp == 0 {
		goto m
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if cq&192 != 0 {
		goto m
	}
	a1 = 1
	cr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cr == a1 {
		a2 = aa
		p = a1
		goto z
	}
m:
	cs = Fn11278(m, aa)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	a2 = cs
	p = 0
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if cu == 0 {
		z = l1
		r = b
		A = c
		B = p
		C = g
		E = j
		F = k
		D = o
		G = s
		H = t
		goto c
	}
	ab = 1
	cv = base.B2i32(uint32(ab) < uint32(l2))
	a4 = 0
	q = a3
	ac = a4
A:
	if cv&base.B2i32(l4 != a4) != 0 {
		goto B
	}
C:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if 2 <= uint32(cx) {
		goto D
	}
	if ac == 0 {
		goto n
	}
	ae = ac
	ax = 1
o:
	L = q + 32
E:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(L-12)))
	if bn == 0 {
		goto F
	}
	cP = Fn11308(m, bm, bn)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
G:
	af = L - 8
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cR == 0 {
		z = l1
		r = b
		A = c
		B = p
		C = g
		E = j
		F = k
		D = o
		G = s
		H = t
		goto c
	}
	if l2 == 1 {
		goto H
	}
	if uint32(ab) < uint32(l2) {
		R = af
		ai = ae
		goto f
	}
I:
	L = L + 24
	goto E
e:
	m.G0 = aj + 256
	return
t:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 252
	if l3 != 0 {
		goto J
	}
	aC = 9225998
K:
	bN = Fn9560(m, bM, aC, b+16)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == -1 {
		aj = b
		goto e
	}
	if l3 != 0 {
		goto L
	}
	al = 5639
M:
	d = l
	P = al
	aH = al
	n = l
	aI = 5630
	goto v
J:
	aC = 8772081
	goto K
a:
	return
L:
	al = 5647
	goto M
u:
	S = 9225998
	T = 5639
	O = aD
	U = l
	V = 0
	goto g
j:
	aG = 5649
	if l3 != 0 {
		goto N
	}
	if l4 != 0 {
		S = aE
		T = 5639
		O = aG
		U = b + 128
		V = b + 200
		goto g
	}
N:
	S = 8770722
	T = aF
	O = aG
	U = b + 104
	V = b + 152
	goto g
k:
	if uint32(l2) < 2 {
		goto l
	}
	if l4 == 0 {
		goto l
	}
	u = d
	W = n
	goto w
p:
	if bw != 0 {
		goto O
	}
P:
	dW = *(*int64)(unsafe.Add(a, uint32(f)+96))
	*(*int64)(unsafe.Add(a, _consts[54])) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(f)+88))
	*(*int64)(unsafe.Add(a, _consts[55])) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(f)+80))
	*(*int64)(unsafe.Add(a, _consts[56])) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, _consts[57])) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, _consts[58])) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, _consts[59])) = d1
	*(*int32)(unsafe.Add(a, _consts[52])) = by
	bK = 32
	*(*int64)(unsafe.Add(a, _consts[50])) = base.I64_extend_i32_u(base.I32_wrap_i64(bG)) | base.I64_extend_i32_u(base.I32_wrap_i64(bJ))<<(uint(bK)%64)
	*(*int64)(unsafe.Add(a, _consts[51])) = base.I64_extend_i32_u(base.I32_wrap_i64(bH)) | base.I64_extend_i32_u(base.I32_wrap_i64(bI))<<(uint(bK)%64)
	Fn9438(m, bv)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	Fn9438(m, az)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if bx == 0 {
		aj = f
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bu)))
	df = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = df + 1
	aj = f
	goto e
x:
	v = l
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Q = b1 + v<<4
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if b2 != 7 {
		goto R
	}
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aO = 24
	aP = b8*aO + aO
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if b9&128 != 0 {
		goto S
	}
	cc = Fn9485(m, aP)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	w = cc
T:
	aQ = v << 2
	*(*int32)(unsafe.Add(a, uint32(c+aQ))) = w
	aR = aQ + g
	*(*int32)(unsafe.Add(a, uint32(aR))) = w
	X = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ce&4 != 0 {
		goto U
	}
	if X == 0 {
		Z = w
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	I = w
	J = cj
	aV = X
	aW = 0
V:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(J+8))))
	if ck != 0 {
		goto W
	}
	aq = I
	ar = aV
X:
	aX = aW + 1
	if uint32(aX) < uint32(ar) {
		I = aq
		J = J + 24
		aV = ar
		aW = aX
		goto V
	}
	Z = aq
h:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if 2 <= uint32(aY) {
		goto Y
	}
Z:
	aZ = v + 1
	co = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if uint32(aZ) < uint32(co) {
		v = aZ
		goto Q
	}
	goto y
R:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if aJ == 10 {
		goto aa
	}
	aL = Q
	aM = aJ
ab:
	switch aM&255 - 2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	case 6:
		goto ai
	case 7:
		goto aj
	case 8, 9, 13, 15:
		goto ak
	case 10:
		goto al
	case 11:
		goto am
	case 12:
		goto an
	case 14:
		goto ao
	case 16:
		goto ap
	case 17:
		goto aq
	default:
		aN = 8710061
	}
ar:
	e = aN
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn9532(m, v+1, 8677769, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = v
	bu = l1
	f = b
	bv = c
	bw = v
	bx = 0
	az = g
	bG = j
	bH = k
	by = o
	bI = s
	bJ = t
	goto p
ap:
	aN = 8704188
	goto ar
ad:
	e = 8779819
	goto b
ac:
	e = 8799752
	goto b
ak:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	e = 8493834
	goto b
ao:
	e = 8894789
	goto b
an:
	e = 8890053
	goto b
ah:
	e = 8414624
	goto b
am:
	e = 8837936
	goto b
al:
	e = 8838188
	goto b
aj:
	e = 8868385
	goto b
ag:
	e = 8757634
	goto b
af:
	e = 8493975
	goto b
ae:
	e = 8459706
	goto b
ai:
	b4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	e = b6 + 16
	goto b
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+16)))
	aL = aK + 8
	aM = b3
	goto ab
S:
	ca = Fn9436(m, aP)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	w = ca
	goto T
U:
	if X == 0 {
		Z = w
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	x = w
	Y = cf
	aS = X
	an = 0
as:
	aT = Y + 8
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if cg != 0 {
		goto at
	}
	ao = x
	ap = aS
au:
	aU = an + 1
	if uint32(aU) < uint32(ap) {
		x = ao
		Y = Y + 16
		aS = ap
		an = aU
		goto as
	}
	Z = ao
	goto h
at:
	du = *(*int64)(unsafe.Add(a, uint32(Y)))
	ch = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ch
	*(*int64)(unsafe.Add(a, uint32(x))) = du
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = an
	ci = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ao = x + 24
	ap = ci
	goto au
W:
	dv = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(I))) = dx
	cl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aq = I + 24
	ar = cl
	goto X
Y:
	cm = *(*int32)(unsafe.Add(a, uint32(aR)))
	Fn11744(m, cm, aY, 24, aH, 5650)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto Z
c:
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+248))
	bu = z
	f = r
	bv = A
	bw = c7
	bx = B
	az = C
	bG = E
	bH = F
	by = D
	bI = G
	bJ = H
	goto p
av:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 24
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if c0 == 0 {
		z = l1
		r = b
		A = c
		B = p
		C = g
		E = j
		F = k
		D = o
		G = s
		H = t
		goto c
	}
	N = ay + 48
aw:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(N-28)))
	if bt == 0 {
		goto ax
	}
	c4 = Fn11308(m, bs, bt)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(N-16))))
	if c6 != 0 {
		N = N + 24
		goto aw
	}
	z = l1
	r = b
	A = c
	B = p
	C = g
	E = j
	F = k
	D = o
	G = s
	H = t
	goto c
B:
	dy = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, _consts[54])) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, _consts[55])) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, _consts[56])) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, _consts[57])) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[58])) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[59])) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, _consts[50])) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, _consts[51])) = dF
	cw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, _consts[52])) = cw
	goto C
i:
	goto av
f:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if cZ != 0 {
		q = R
		ac = ai
		goto A
	}
	z = l1
	r = b
	A = c
	B = p
	C = g
	E = j
	F = k
	D = o
	G = s
	H = t
	goto c
n:
	bo = q + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+32)))
	if cV == 0 {
		z = l1
		r = b
		A = c
		B = p
		C = g
		E = j
		F = k
		D = o
		G = s
		H = t
		goto c
	}
	bp = q
	ag = bo
az:
	if l2 == 1 {
		goto aA
	}
	if uint32(ab) < uint32(l2) {
		goto aB
	}
	ah = ag
aC:
	br = ah + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+32)))
	if cY != 0 {
		bp = ah
		ag = br
		goto az
	}
	z = l1
	r = b
	A = c
	B = p
	C = g
	E = j
	F = k
	D = o
	G = s
	H = t
	goto c
D:
	ad = ac
	y = 1
aD:
	if l2&ab != 0 {
		goto aE
	}
	if uint32(l2) < 2 {
		i = ad
		goto d
	}
	K = c + y<<2
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+8)))
	if cB == 0 {
		av = ad
		goto q
	}
	ba = a9
aF:
	au = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, q, ba)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if au <= 0 {
		av = au
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	bc = bb + 24
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+32)))
	if cD != 0 {
		ba = bc
		goto aF
	}
	i = au
d:
	bg = c + y<<2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	if cH != 0 {
		goto aG
	}
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk + 24
	bl = y + 1
	cL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if uint32(bl) < uint32(cL) {
		ad = 0
		y = bl
		goto aD
	}
	goto n
s:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+8)))
	if cK == 0 {
		goto i
	}
	bj = K
	bk = bi
	goto r
aG:
	if i == 0 {
		bj = bg
		bk = bh
		goto r
	}
	ae = i
	ax = y
	goto o
aH:
	dO = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, _consts[54])) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, _consts[55])) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, _consts[56])) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, _consts[57])) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[58])) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[59])) = dT
	cI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, _consts[52])) = cI
	dU = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, _consts[51])) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, _consts[50])) = dV
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if cJ == 0 {
		goto i
	}
	ae = 1
	ax = y
	goto o
aE:
	as = c + y<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(as)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+8)))
	if cy == 0 {
		i = ad
		goto d
	}
	a6 = a5
aI:
	at = m.T0[P].(func(*base.Module, int32, int32) int32)(m, q, a6)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if at <= 0 {
		i = at
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(as)))
	a8 = a7 + 24
	*(*int32)(unsafe.Add(a, uint32(as))) = a8
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+32)))
	if cA != 0 {
		a6 = a8
		goto aI
	}
	i = at
	goto d
q:
	if av != 0 {
		i = av
		goto d
	}
	if l2 != 6 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if cE == 0 {
		goto s
	}
	if l3 != 0 {
		goto aJ
	}
aK:
	bd = m.T0[P].(func(*base.Module, int32, int32) int32)(m, q, aw)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	be = 0
	bf = base.B2i32(bd != be)
	if l4 == be {
		i = bf
		goto d
	}
	if bd != 0 {
		goto aH
	}
	i = bf
	goto d
aJ:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, _consts[54])) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[55])) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[56])) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, _consts[57])) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, _consts[58])) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, _consts[59])) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, _consts[50])) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, _consts[51])) = dN
	cF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, _consts[52])) = cF
	goto aK
F:
	cM = *(*int32)(unsafe.Add(a, uint32(L-16)))
	cN = Fn11311(m, bm, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto G
H:
	cS = *(*int32)(unsafe.Add(a, uint32(c+ax<<2)))
	cT = m.T0[P].(func(*base.Module, int32, int32) int32)(m, af, cS)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if 0 <= cT {
		R = af
		ai = ae
		goto f
	}
	goto I
aB:
	R = ag
	ai = 0
	goto f
aA:
	cW = m.T0[P].(func(*base.Module, int32, int32) int32)(m, bp, ag)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if cW == 0 {
		ah = bq
		goto aC
	}
	R = bq
	ai = 0
	goto f
ax:
	c1 = *(*int32)(unsafe.Add(a, uint32(N-32)))
	c2 = Fn11311(m, bs, c1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto ay
O:
	bz = 0
	aA = bz
	aB = az
	bA = bz
aL:
	bB = *(*int32)(unsafe.Add(a, uint32(aB)))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+252))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+aA)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+4)))
	if da&128 != 0 {
		goto aM
	}
	Fn9438(m, bB)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
aN:
	bC = bA + 1
	dc = *(*int32)(unsafe.Add(a, uint32(f)+248))
	if uint32(bC) < uint32(dc) {
		aA = aA + 16
		aB = aB + 4
		bA = bC
		goto aL
	}
	goto P
aM:
	Fn27978(m, bB)
	a = m.M
	goto aN
}
func Fn7240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, bg, b, bh, au, bi, bj, ab, av, aw, ax, ay, P, Q, R, B int32
	var S, bk, bl, bm, d, C, az, j, aA, bn, bo, bp, u, ac, bq, n int32
	var br, bs, c, bt, o, T, bu, bv, p, bw, D, bx, aB, aC, by, aD int32
	var aE, bz, bA, bB, aF, e, bC, g, bD, aG, aH, bE, bF, bG, bH, bI int32
	var q, aI, aJ, U, bJ, bK, r, V, ad, aK, aL, bL, bM, bN, ae, af int32
	var aM, bO, v, w, aN, aO, bP, bQ, ag, ah, aP, W, aQ, bR, bS, aR int32
	var bT, bU, bV, bW, bX, bY, bZ, aS, b0, b1, aT, X, ai, aj, h, ak int32
	var b2, b3, E, al, b4, aU, b5, b6, b7, F, aV, b8, b9, Y, G, am int32
	var an, ca, aW, cb, cc, cd, aX, ce, cf, k, aY, cg, ch, l, aZ, a0 int32
	var ci, cj, ck, cl, cm, Z, cn, co, cp, ao, cq, x, a1, cr, cs, ct int32
	var cu, ap, cv, y, H, I, J, cw, f, a2, a3, aq, a4, a5, ar, as int32
	var a6, a7, cx, cy, cz, cA, a8, cB, cC, cD, at int32
	var aa, s, a9, t, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, cR, ba, z, A, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var dj, K, L, N, O, bb, bc, bd, be, dk, dl, dm, dn, do, dp, bf int64
	_, _, _, _, _ = bn, bo, bp, cj, cl
	i = 0
	aa = 0
	bg = m.G0
	b = bg - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	if l2 == 1 {
		goto r
	}
	av = 5648
	if l3|l4 == 0 {
		goto s
	}
	aw = 8772081
	ax = 5647
	if l3 == 0 {
		goto i
	}
	if l4 != 0 {
		goto i
	}
	P = aw
	Q = i
	R = ax
	B = av
	S = 0
g:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 252
	bl = Fn9560(m, bk, P, b+32)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == -1 {
		at = b
		goto j
	}
	d = Q
	C = R
	az = B
	j = S
	aA = B
t:
	bn = 25552272
	s = *(*int64)(unsafe.Add(a, _consts[50]))
	a9 = 0
	*(*int64)(unsafe.Add(a, _consts[50])) = a9
	bo = 25552280
	t = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, _consts[51])) = a9
	bp = 25552288
	u = *(*int32)(unsafe.Add(a, _consts[52]))
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = ac
	*(*uint8)(unsafe.Add(a, _consts[53])) = uint8(ac)
	cE = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cE
	cF = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cF
	cG = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	cI = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	cJ = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	bq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	n = Fn9488(m, bq, 4, ac)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	c = Fn9488(m, bs, 4, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if l2 != 1 {
		goto k
	}
	if l3 == 0 {
		goto k
	}
	o = b + 200
	T = b + 128
u:
	cK = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, _consts[54])) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, _consts[55])) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, _consts[56])) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, _consts[57])) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, _consts[58])) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, _consts[59])) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, _consts[50])) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, _consts[51])) = cR
	bu = *(*int32)(unsafe.Add(a, uint32(T)+16))
	*(*int32)(unsafe.Add(a, _consts[52])) = bu
l:
	ba = 32
	z = int64(uint64(t) >> (uint(ba) % 64))
	A = int64(uint64(s) >> (uint(ba) % 64))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bv != 0 {
		goto v
	}
w:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = Fn11278(m, bV)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bW
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+8)))
	if bZ == 0 {
		y = b
		H = c
		I = n
		K = s
		L = t
		J = u
		N = z
		O = A
		goto d
	}
	aS = base.B2i32(1 < uint32(l2))
x:
	if aS&base.B2i32(l4 != 0) != 0 {
		goto y
	}
z:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if uint32(b1) < 2 {
		goto m
	}
	aT = 1
	X = aT
	ai = aT
A:
	aj = c + ai<<2
	h = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = base.B2i32(l2 != 1)
	if ak == 0 {
		goto B
	}
	if uint32(l2) < 2 {
		goto C
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if b6 == 0 {
		Y = h
		G = X
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	F = h
D:
	aV = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, b7, F)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if aV == 0 {
		goto E
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(F+32))))
	if b9 != 0 {
		F = F + 24
		goto D
	}
	k = aV
c:
	aY = ai + 1
	cg = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if uint32(aY) < uint32(cg) {
		X = k
		ai = aY
		goto A
	}
	if k != 0 {
		goto m
	}
f:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	l = ch
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l+20)))
	if a0 == 0 {
		goto F
	}
	cl = Fn11308(m, aZ, a0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
G:
	Z = l + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l+32))))
	if cn == 0 {
		y = b
		H = c
		I = n
		K = s
		L = t
		J = u
		N = z
		O = A
		goto d
	}
	if ak == 0 {
		goto H
	}
	if aS == 0 {
		l = Z
		goto n
	}
I:
	ap = l + 24
o:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if cv != 0 {
		goto x
	}
	y = b
	H = c
	I = n
	K = s
	L = t
	J = u
	N = z
	O = A
d:
	cw = *(*int32)(unsafe.Add(a, uint32(y)+248))
	f = y
	a2 = cw
	a3 = H
	aq = I
	bb = K
	bc = L
	a4 = J
	bd = N
	be = O
J:
	if a2 != 0 {
		goto K
	}
L:
	dk = *(*int64)(unsafe.Add(a, uint32(f)+96))
	*(*int64)(unsafe.Add(a, _consts[54])) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(f)+88))
	*(*int64)(unsafe.Add(a, _consts[55])) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(f)+80))
	*(*int64)(unsafe.Add(a, _consts[56])) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, _consts[57])) = dn
	do = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, _consts[58])) = do
	dp = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, _consts[59])) = dp
	*(*int32)(unsafe.Add(a, _consts[52])) = a4
	bf = 32
	*(*int64)(unsafe.Add(a, _consts[50])) = base.I64_extend_i32_u(base.I32_wrap_i64(bb)) | base.I64_extend_i32_u(base.I32_wrap_i64(be))<<(uint(bf)%64)
	*(*int64)(unsafe.Add(a, _consts[51])) = base.I64_extend_i32_u(base.I32_wrap_i64(bc)) | base.I64_extend_i32_u(base.I32_wrap_i64(bd))<<(uint(bf)%64)
	Fn9438(m, a3)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn9438(m, aq)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	at = f
j:
	m.G0 = at + 256
	return
r:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 252
	if l3 != 0 {
		goto M
	}
	au = 9225998
N:
	bi = Fn9560(m, bh, au, b+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == -1 {
		at = b
		goto j
	}
	if l3 != 0 {
		goto O
	}
	ab = 5639
P:
	d = i
	C = ab
	az = ab
	j = i
	aA = 5648
	goto t
M:
	au = 8772081
	goto N
a:
	return
O:
	ab = 5647
	goto P
s:
	P = 9225998
	Q = i
	R = 5639
	B = av
	S = 0
	goto g
i:
	ay = 5649
	if l3 != 0 {
		goto Q
	}
	if l4 != 0 {
		P = aw
		Q = b + 200
		R = 5639
		B = ay
		S = b + 128
		goto g
	}
Q:
	P = 8770722
	Q = b + 152
	R = ax
	B = ay
	S = b + 104
	goto g
k:
	if uint32(l2) < 2 {
		goto l
	}
	if l4 == 0 {
		goto l
	}
	o = d
	T = j
	goto u
v:
	p = i
R:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+252))
	D = bw + p<<4
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if bx != 7 {
		goto S
	}
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aG = 24
	aH = bD*aG + aG
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bE&128 != 0 {
		goto T
	}
	bH = Fn9485(m, aH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	q = bH
U:
	aI = p << 2
	*(*int32)(unsafe.Add(a, uint32(c+aI))) = q
	aJ = aI + n
	*(*int32)(unsafe.Add(a, uint32(aJ))) = q
	U = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bJ&4 != 0 {
		goto V
	}
	if U == 0 {
		W = q
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = q
	w = bO
	aN = 0
	aO = U
W:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if bP != 0 {
		goto X
	}
	ag = v
	ah = aO
Y:
	aP = aN + 1
	if uint32(aP) < uint32(ah) {
		v = ag
		w = w + 24
		aN = aP
		aO = ah
		goto W
	}
	W = ag
h:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if 2 <= uint32(aQ) {
		goto Z
	}
aa:
	aR = p + 1
	bT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if uint32(aR) < uint32(bT) {
		p = aR
		goto R
	}
	goto w
S:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aB == 10 {
		goto ab
	}
	aD = D
	aE = aB
ac:
	switch aE&255 - 2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	case 6:
		goto aj
	case 7:
		goto ak
	case 8, 9, 13, 15:
		goto al
	case 10:
		goto am
	case 11:
		goto an
	case 12:
		goto ao
	case 14:
		goto ap
	case 16:
		goto aq
	case 17:
		goto ar
	default:
		aF = 8710061
	}
as:
	e = aF
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn9532(m, p+1, 8677769, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = p
	f = b
	a2 = p
	a3 = c
	aq = n
	bb = s
	bc = t
	a4 = u
	bd = z
	be = A
	goto J
aq:
	aF = 8704188
	goto as
ae:
	e = 8779819
	goto b
ad:
	e = 8799752
	goto b
al:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	e = 8493834
	goto b
ap:
	e = 8894789
	goto b
ao:
	e = 8890053
	goto b
ai:
	e = 8414624
	goto b
an:
	e = 8837936
	goto b
am:
	e = 8838188
	goto b
ak:
	e = 8868385
	goto b
ah:
	e = 8757634
	goto b
ag:
	e = 8493975
	goto b
af:
	e = 8459706
	goto b
aj:
	bz = *(*int32)(unsafe.Add(a, uint32(aD)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	e = bB + 16
	goto b
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	aD = aC + 8
	aE = by
	goto ac
T:
	bF = Fn9436(m, aH)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	q = bF
	goto U
V:
	if U == 0 {
		W = q
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = q
	V = bK
	ad = 0
	aK = U
at:
	aL = V + 8
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bL != 0 {
		goto au
	}
	ae = r
	af = aK
av:
	aM = ad + 1
	if uint32(aM) < uint32(af) {
		r = ae
		V = V + 16
		ad = aM
		aK = af
		goto at
	}
	W = ae
	goto h
au:
	cS = *(*int64)(unsafe.Add(a, uint32(V)))
	bM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(r))) = cS
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ad
	bN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ae = r + 24
	af = bN
	goto av
X:
	cT = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(v))) = cV
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ag = v + 24
	ah = bQ
	goto Y
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Fn11744(m, bR, aQ, 24, az, 5650)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto aa
y:
	cW = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, _consts[54])) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, _consts[55])) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, _consts[56])) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, _consts[57])) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[58])) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[59])) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, _consts[50])) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, _consts[51])) = c3
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, _consts[52])) = b0
	goto z
m:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 24
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+32)))
	if cq == 0 {
		y = b
		H = c
		I = n
		K = s
		L = t
		J = u
		N = z
		O = A
		goto d
	}
	x = ao
aw:
	a1 = x + 24
	if l2 == 1 {
		goto ax
	}
	if 1 < uint32(l2) {
		ap = a1
		goto o
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 48
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(x+56))))
	if cu != 0 {
		x = x + 24
		goto aw
	}
	y = b
	H = c
	I = n
	K = s
	L = t
	J = u
	N = z
	O = A
	goto d
p:
	if ak == 0 {
		goto az
	}
	aW = 0
	switch l2 - 2 {
	case 0:
		goto f
	default:
		k = aW
		goto c
	case 4:
		goto aA
	}
e:
	if G != 0 {
		k = G
		goto c
	}
	am = Y
	an = h
	goto p
B:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if b2 == 0 {
		Y = h
		G = X
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	E = h
aB:
	al = m.T0[C].(func(*base.Module, int32, int32) int32)(m, b3, E)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if al <= 0 {
		Y = E
		G = al
		goto e
	}
	aU = E + 24
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(E+32))))
	if b5 != 0 {
		E = aU
		goto aB
	}
	k = al
	goto c
C:
	Y = h
	G = X
	goto e
E:
	am = h
	an = F
	goto p
az:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if ca == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = am + 24
	goto f
aA:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if cb == 0 {
		k = aW
		goto c
	}
	if l3 != 0 {
		goto aC
	}
aD:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = m.T0[C].(func(*base.Module, int32, int32) int32)(m, cd, an)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if l4 == 0 {
		goto q
	}
	if aX == 0 {
		goto q
	}
	dc = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, _consts[54])) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, _consts[55])) = dd
	de = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, _consts[56])) = de
	df = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, _consts[57])) = df
	dg = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[58])) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[59])) = dh
	di = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, _consts[50])) = di
	dj = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, _consts[51])) = dj
	cf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, _consts[52])) = cf
	k = -1
	goto c
aC:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, _consts[54])) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[55])) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[56])) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, _consts[57])) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, _consts[58])) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, _consts[59])) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, _consts[50])) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, _consts[51])) = db
	cc = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, _consts[52])) = cc
	goto aD
q:
	if aX == 0 {
		goto f
	}
	k = -1
	goto c
F:
	ci = *(*int32)(unsafe.Add(a, uint32(l+16)))
	cj = Fn11311(m, aZ, ci)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto G
H:
	co = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l, Z)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 0 {
		l = Z
		goto n
	}
	goto I
ax:
	cr = m.T0[C].(func(*base.Module, int32, int32) int32)(m, x, a1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto ay
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = ct
	goto o
K:
	a5 = 0
	ar = a5
	as = aq
	a6 = a5
aE:
	a7 = *(*int32)(unsafe.Add(a, uint32(as)))
	cx = *(*int32)(unsafe.Add(a, uint32(f)+252))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+ar)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+4)))
	if cz&128 != 0 {
		goto aF
	}
	Fn9438(m, a7)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
aG:
	a8 = a6 + 1
	cB = *(*int32)(unsafe.Add(a, uint32(f)+248))
	if uint32(a8) < uint32(cB) {
		ar = ar + 16
		as = as + 4
		a6 = a8
		goto aE
	}
	goto L
aF:
	Fn27978(m, a7)
	a = m.M
	goto aG
}
func Fn8743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, cw, cx, g, ba, f, cy, cz, cA, cB, cC, cD, ar, cE, as, cF int32
	var c, cG, N, bb, cH, O, cI, cJ, at, q, U, au, bc, av, V, y int32
	var bd, be, C, cK, W, bf, bg, cL, z, bh, bi, bj, cM, bk, cN, X int32
	var cO, bl, aw, ax, cP, t, ay, bm, az, bn, bo, D, bp, cQ, aA, cR int32
	var cS, cT, u, v, bq, br, A, aB, bs, Y, aC, bt, P, bu, cU, Z int32
	var cV, cW, cX, cY, bv, aD, aE, aF, bw, aG, aa, aH, bx, cZ, aI, by int32
	var c0, c1, aJ, Q, bz, bA, bB, bC, ab, bD, c2, bE, bF, bG, aK, ac int32
	var ad, bH, bI, ae, r, i, aL, w, bJ, bK, af, bL, c3, c4, e, c5 int32
	var c6, j, ag, bM, c7, c8, c9, da, bN, db, ah, aM, dc, aN, bO, dd int32
	var bP, d, de, bQ, bR, ai, df, dg, dh, di, bS, dj, aj, aO, dk, aP int32
	var bT, dl, bU, bV, dm, bW, aQ, dn, do, dp, dq, bX, dr, ds, bY, dt int32
	var ak, aR, du, al, aS, dv, dw, aT, E, aU, dx, dy, aV, aW, dz, dA int32
	var k, l, n, aX, bZ, b0, b1, aY, b2, am, R, B, b3, S, dB, an int32
	var dC, b4, b5, b6, b7, dD, dE, dF, dG, dH, dI, dJ, b8, aZ, a0, b9 int32
	var ca, ao, ap, b, F, cb, a1, dK, dL, a2, dM, h, dN, dO, cc, dP int32
	var dQ, cd, ce, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, cf, cg int32
	var d2, aq, d3, d4, d5, T, d6, ch, d7, d8, o, ci, d9, cj, a3, a4 int32
	var a5, a6, ck, cl, cm, cn, co, a7, cp, cq, ea, a8, cr, eb, cs, ec int32
	var ed, ee, ct, ef, eg, eh, ei, cu, ej, ek, el, em, cv, en, eo, ep int32
	var eq, G, H, I, J, K, x, L, er, es int32
	var et, eu, ev, p, ew, ex, ey int64
	var ez, eA, a9 float64
	s = 0
	cw = m.G0
	m.G0 = cw - 32
	cx = m.G0
	if cx < s {
		goto u
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+696))
	f = *(*int32)(unsafe.Add(a, uint32(g)+692))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cA = int32(uint32(cz) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cA)
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(cC)
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ar)
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(cD)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ar)
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(cE)
	as = f + 9
	cF = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if cF == ar {
		goto v
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = int32(uint32(cG+7) >> 3)
	if uint32(N+5) <= uint32(ba-9) {
		goto w
	}
	bb = N + 14
	cH = *(*int32)(unsafe.Add(a, _consts[60]))
	O = m.T0[cH].(func(*base.Module, int32) int32)(m, bb)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if O == 0 {
		goto x
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(cJ)
	et = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(O))) = et
	at = O + 9
	q = O
	U = bb
y:
	if N != 0 {
		goto z
	}
A:
	au = N + at
	bc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bc == 0 {
		goto B
	}
	av = 0
	V = s
	y = s
	bd = s
	be = bc
	C = s
C:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	W = cK + av
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(W+8))))
	if bf == 10 {
		goto D
	}
	z = W
	bh = bf
E:
	bi = bh & 255
	if bi == 1 {
		u = y
		v = C
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(W+16))))
	if 8 < uint32(bj) {
		u = y
		v = C
		goto d
	}
	if int32(1)<<(uint(bj)%32)&266 == 0 {
		u = y
		v = C
		goto d
	}
	if bi == 4 {
		t = y
		goto l
	}
	if y == 0 {
		goto F
	}
	X = y
G:
	cO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aw = V + X
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = bl
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = cO
	if bl&65280 == 0 {
		t = X
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = cP + 1
	t = X
l:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if ay == 4 {
		u = t
		v = C
		goto d
	}
	if t != 0 {
		goto H
	}
	D = z
	bp = ay
I:
	if bp == 5 {
		goto J
	}
	eA = Fn11645(m, D)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	a9 = eA
K:
	if base.F64_ge(a9, float64(2.147483647e+09))|base.F64_lt(a9, float64(-2.147483648e+09)) != 0 {
		goto L
	}
	Fn11632(m, D)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	u = t
	v = C
d:
	bq = bd + 1
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bq) < uint32(br) {
		av = av + 24
		V = V + 16
		y = u
		bd = bq
		be = br
		C = v
		goto C
	}
	A = u
	aB = v
M:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bs)
	Y = au + 1
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bs != 0 {
		goto N
	}
	aK = aC
	ac = Y
	ad = q
	bH = U
O:
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(aB)
	if aK == 0 {
		goto P
	}
	bI = 0
	ae = aK
	r = A
	i = bI
	aL = 24
	w = bI
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bK = i * 24
	af = bJ + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	c3 = base.B2i32(bL != 10)
	if c3 == 0 {
		goto R
	}
	e = af
S:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	if c5 == 251 {
		goto m
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if c6 != 1 {
		goto m
	}
	k = r
	l = i + 1
	n = w
b:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(l) < uint32(aX) {
		ae = aX
		r = k
		i = l
		aL = aL + 24
		w = n
		goto Q
	}
	bZ = aX
	b0 = k
	b1 = n + 5
T:
	aY = b1
	b2 = bZ
	am = ac
	R = b0
	B = ad
	b3 = bH
U:
	S = am - B
	if uint32(aY) <= uint32(b3-S) {
		goto V
	}
	dB = *(*int32)(unsafe.Add(a, _consts[60]))
	an = m.T0[dB].(func(*base.Module, int32) int32)(m, aY+S)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if an != 0 {
		goto W
	}
	b4 = am
	b5 = R
	b6 = B
X:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dD = *(*int32)(unsafe.Add(a, _consts[61]))
	dE = *(*int32)(unsafe.Add(a, uint32(b7)+556))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	m.T0[dF].(func(*base.Module, int32, int32, int32, int32))(m, b7, 2008, 9209277, dD)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	a3 = b4
	a4 = b5
	a5 = b6
	a6 = 1
Y:
	if a4 == 0 {
		G = l1
		H = l2
		I = l3
		J = a6
		K = a3
		x = a5
		L = g
		goto e
	}
	ck = l1
	cl = l2
	cm = l3
	cn = a6
	co = a3
	a7 = a4
	cp = a5
	cq = g
Z:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ea != 0 {
		goto aa
	}
n:
	ed = *(*int32)(unsafe.Add(a, _consts[62]))
	m.T0[ed].(func(*base.Module, int32))(m, a7)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	G = ck
	H = cl
	I = cm
	J = cn
	K = co
	x = cp
	L = cq
e:
	*(*int32)(unsafe.Add(a, uint32(H))) = K - x
	er = *(*int32)(unsafe.Add(a, uint32(L)+692))
	*(*int32)(unsafe.Add(a, uint32(G))) = x
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(base.B2i32(er != x))
	es = m.G0
	m.G0 = es + 32
	return J
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	G = l1
	H = l2
	I = l3
	J = s
	K = as
	x = f
	L = g
	goto e
h:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+80))
	en = *(*int32)(unsafe.Add(a, _consts[61]))
	eo = *(*int32)(unsafe.Add(a, uint32(cv)+556))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	m.T0[ep].(func(*base.Module, int32, int32, int32, int32))(m, cv, 2008, 9209277, en)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	G = l1
	H = l2
	I = l3
	J = 1
	K = ac
	x = ad
	L = g
	goto e
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ej = *(*int32)(unsafe.Add(a, _consts[61]))
	ek = *(*int32)(unsafe.Add(a, uint32(cu)+556))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	m.T0[el].(func(*base.Module, int32, int32, int32, int32))(m, cu, 2008, 9209277, ej)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	G = l1
	H = l2
	I = l3
	J = 1
	K = au
	x = q
	L = g
	goto e
x:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ef = *(*int32)(unsafe.Add(a, _consts[61]))
	eg = *(*int32)(unsafe.Add(a, uint32(ct)+556))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	m.T0[eh].(func(*base.Module, int32, int32, int32, int32))(m, ct, 2008, 9209277, ef)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	G = l1
	H = l2
	I = l3
	J = 1
	K = as
	x = f
	L = g
	goto e
w:
	at = as
	q = f
	U = ba
	goto y
a:
	return 0
z:
	base.MemoryFill(m, at, int32(0), N)
	goto A
B:
	A = s
	aB = s
	goto M
D:
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	z = bg + 8
	bh = cL
	goto E
F:
	cM = *(*int32)(unsafe.Add(a, _consts[63]))
	bk = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, be, 16)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if bk == 0 {
		goto ab
	}
	X = bk
	goto G
H:
	bm = V + t
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bm+8))))
	if az != 0 {
		goto ac
	}
	bn = z
ad:
	if az != 0 {
		goto ae
	}
	bo = ay
af:
	D = bn
	bp = bo
	goto I
ac:
	bn = bm
	goto ad
ae:
	bo = az
	goto af
J:
	ez = *(*float64)(unsafe.Add(a, uint32(D)))
	a9 = ez
	goto K
L:
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(aA)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if cR == 6 {
		u = t
		v = aA
		goto d
	}
	Fn11638(m, D)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	u = t
	v = aA
	goto d
o:
	if b8 != 0 {
		goto ag
	}
	cj = aZ
ah:
	a3 = cj
	a4 = R
	a5 = a0
	a6 = 0
	goto Y
W:
	if S != 0 {
		goto ai
	}
aj:
	if B != f {
		goto ak
	}
al:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b8 = dJ
	aZ = S + an
	a0 = an
	goto o
N:
	bt = aC<<1 + 5
	P = Y - q
	if uint32(bt) <= uint32(U-P) {
		goto am
	}
	bu = P + bt
	cU = *(*int32)(unsafe.Add(a, _consts[60]))
	Z = m.T0[cU].(func(*base.Module, int32) int32)(m, bu)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if Z == 0 {
		b4 = Y
		b5 = A
		b6 = q
		goto X
	}
	if P != 0 {
		goto an
	}
ao:
	if q != f {
		goto ap
	}
aq:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = cY
	aD = P + Z
	aE = Z
	aF = bu
ar:
	if bv == 0 {
		goto as
	}
	bw = 0
	aG = bw
	aa = aD
	aH = A + 8
	bx = bw
at:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aI = cZ + aG
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aI+8))))
	if by == 10 {
		goto au
	}
	aJ = by
av:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(aI+16))))
	bz = aJ & 255
	if bz == 1 {
		ab = Q
		goto i
	}
	switch Q - 3 {
	case 0, 5:
		goto aw
	default:
		ab = Q
	}
i:
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
	bD = 1
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+bD))) = uint8(c2)
	bE = aa + 2
	bF = bx + bD
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bF) < uint32(bG) {
		aG = aG + 24
		aa = bE
		aH = aH + 16
		bx = bF
		goto at
	}
	aK = bG
	ac = bE
	ad = aE
	bH = aF
	goto O
am:
	bv = aC
	aD = Y
	aE = q
	aF = U
	goto ar
an:
	base.MemoryCopy(m, Z, q, P)
	goto ao
ap:
	cW = *(*int32)(unsafe.Add(a, _consts[62]))
	m.T0[cW].(func(*base.Module, int32))(m, q)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto aq
as:
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(aB)
	aY = 5
	b2 = 0
	am = aD
	R = A
	B = aE
	b3 = aF
	goto U
au:
	c0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+16)))
	aJ = c1
	goto av
aw:
	if bz == 4 {
		ab = Q
		goto i
	}
	if A != 0 {
		goto ax
	}
ay:
	bB = aJ
az:
	if bB&255 == 6 {
		goto aA
	}
	bC = Q
aB:
	ab = bC
	goto i
ax:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bA != 0 {
		bB = bA
		goto az
	}
	goto ay
aA:
	bC = -3
	goto aB
P:
	bZ = 0
	b0 = A
	b1 = 5
	goto T
R:
	c4 = *(*int32)(unsafe.Add(a, uint32(af)))
	e = c4 + 8
	goto S
m:
	j = i + 1
	if uint32(ae) <= uint32(j) {
		d = r
		goto f
	}
	if bL != 10 {
		d = r
		goto f
	}
	ag = aL + bJ
	bM = j
aC:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+8))))
	if c7 != 10 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if c8+8 != e {
		goto p
	}
	if r != 0 {
		goto aD
	}
	da = *(*int32)(unsafe.Add(a, _consts[63]))
	bN = m.T0[da].(func(*base.Module, int32, int32) int32)(m, ae, 16)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if bN == 0 {
		goto h
	}
	ah = bN
aE:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = ah + i<<4
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM
	if bO&65280 == 0 {
		d = ah
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = dd + 1
	d = ah
f:
	de = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bQ = de + bK
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+16)))
	switch bR - 3 {
	case 0:
		bU = 4
		goto q
	case 1, 3, 4:
		k = d
		l = j
		n = w
		goto b
	case 2:
		goto aF
	case 5:
		goto aG
	default:
	}
	switch bR - 251 {
	case 0:
		goto aH
	default:
		k = d
		l = j
		n = w
		goto b
	case 2:
		goto r
	}
aI:
	d = r
	goto f
p:
	bP = bM + 1
	if ae != bP {
		ag = ag + 24
		bM = bP
		goto aC
	}
	goto aI
aD:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(r+i<<4)+8)))
	if c9 == 0 {
		ah = r
		goto aE
	}
	d = r
	goto f
r:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if dq == 6 {
		aV = e
		aW = d
		goto j
	}
	if d != 0 {
		goto aJ
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ds = *(*int32)(unsafe.Add(a, _consts[63]))
	bY = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, dr, 16)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if bY == 0 {
		goto h
	}
	ak = bY
aK:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	du = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = ak + i<<4
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(al))) = aR
	if aS&65280 == 0 {
		aT = aS
		E = ak
		goto s
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = dv + 1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	aT = dw
	E = ak
s:
	aU = E + i<<4
	if aT&255 == 6 {
		aV = aU
		aW = E
		goto j
	}
	dx = Fn11640(m, aU)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx != 0 {
		aV = aU
		aW = E
		goto j
	}
	ck = l1
	cl = l2
	cm = l3
	cn = 1
	co = ac
	a7 = E
	cp = ad
	cq = g
	goto Z
aH:
	dp = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	k = d
	l = j
	n = (dp^-1)&1 + w
	goto b
q:
	if d != 0 {
		goto aL
	}
	aQ = e
aM:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	if dn == 6 {
		goto r
	}
	Fn11632(m, aQ)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	k = d
	l = j
	n = bU + w
	goto b
aG:
	bU = 8
	goto q
aF:
	ai = w + 8
	df = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if df == 5 {
		k = d
		l = j
		n = ai
		goto b
	}
	if d != 0 {
		goto aN
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	di = *(*int32)(unsafe.Add(a, _consts[63]))
	bS = m.T0[di].(func(*base.Module, int32, int32) int32)(m, dh, 16)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if bS == 0 {
		goto h
	}
	aj = bS
aO:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = aj + i<<4
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	if bT&65280 == 0 {
		k = aj
		l = j
		n = ai
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = dl + 1
	k = aj
	l = j
	n = ai
	goto b
aN:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d+i<<4)+8)))
	if dg == 0 {
		aj = d
		goto aO
	}
	k = d
	l = j
	n = ai
	goto b
aL:
	bV = d + i<<4
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+8)))
	if dm != 0 {
		goto aP
	}
	bW = e
aQ:
	aQ = bW
	goto aM
aP:
	bW = bV
	goto aQ
j:
	dz = *(*int32)(unsafe.Add(a, uint32(aV)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	k = aW
	l = j
	n = dA + (w + 8)
	goto b
aJ:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d+i<<4)+8)))
	if bX == 0 {
		ak = d
		goto aK
	}
	aT = bX
	E = d
	goto s
V:
	b8 = b2
	aZ = am
	a0 = B
	goto o
ai:
	base.MemoryCopy(m, an, B, S)
	goto aj
ak:
	dH = *(*int32)(unsafe.Add(a, _consts[62]))
	m.T0[dH].(func(*base.Module, int32))(m, B)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto al
ag:
	b9 = a0 + 9
	ca = 0
	ao = ca
	ap = R
	b = aZ
	F = ca
aR:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a1 = cb + ao
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(a1+8))))
	if dK == 10 {
		goto aS
	}
	a2 = a1
aT:
	if R != 0 {
		goto aU
	}
aV:
	h = a2
aW:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+8)))
	if dN == 0 {
		goto t
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dO != 1 {
		goto t
	}
	cc = b9 + int32(uint32(F)>>3)
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	dQ = int32(int64(dP) | int64(int32(1)<<(uint(F&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(dQ)
	o = b
c:
	ci = F + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(ci) < uint32(d9) {
		ao = ao + 24
		ap = ap + 16
		b = o
		F = ci
		goto aR
	}
	cj = o
	goto ah
aS:
	dL = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = dL + 8
	goto aT
aU:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(ap+8))))
	if dM != 0 {
		h = ap
		goto aW
	}
	goto aV
t:
	cd = ao + cb
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd+16))))
	switch ce - 1 {
	case 0:
		goto aX
	case 1, 3, 5, 6:
		goto aY
	case 2:
		goto aZ
	case 4:
		goto a0
	case 7:
		goto a1
	default:
	}
	switch ce - 251 {
	case 0:
		goto a2
	default:
	case 2:
		goto g
	}
aY:
	ch = b9 + int32(uint32(F)>>3)
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	d8 = int32(int64(d7) | int64(int32(1)<<(uint(F&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(d8)
	o = b
	goto c
g:
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	p = base.I64_extend_i32_u(aq)
	if uint64(p) <= 250 {
		goto a3
	}
	if uint64(p) <= 65535 {
		goto a4
	}
	if uint64(p) <= 16777215 {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1)) = p
	d5 = 254
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d5)
	T = b + 9
k:
	if aq != 0 {
		goto a6
	}
a7:
	o = T + aq
	goto c
a2:
	cf = cd + 20
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg&1 != 0 {
		goto a8
	}
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ev)
	o = b + 1
	goto c
aX:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if d0 == 6 {
		goto g
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d1)
	o = b + 1
	goto c
aZ:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dU == 6 {
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dV)
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	dX = int32(uint32(dW) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(dX)
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(dY)
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(dZ)
	o = b + 4
	goto c
a1:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dS == 6 {
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	o = b + 8
	goto c
a0:
	Fn11634(m, h)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eu
	o = b + 8
	goto c
a8:
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg & -2
	o = b
	goto c
a3:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	T = b + 1
	goto k
a4:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(p)
	d3 = 252
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d3)
	ew = int64(uint64(p) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ew)
	T = b + 3
	goto k
a5:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(p)
	d4 = 253
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d4)
	ex = int64(uint64(p) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(ex)
	ey = int64(uint64(p) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ey)
	T = b + 4
	goto k
a6:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, T, d6+16, aq)
	goto a7
aa:
	a8 = a7
	cr = 0
a9:
	Fn11796(m, a8)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	cs = cr + 1
	ec = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(cs) < uint32(ec) {
		a8 = a8 + 16
		cr = cs
		goto a9
	}
	goto n
	goto n
}
func Fn12159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, ee, b, bN, bO, bP, bQ, T, au, av, bR, aw, bS, bT, o, ax int32
	var B, ay, az, bU, bV, bW, bX, bY, bZ, b0, b1, aA, b2, b3, aB, b4 int32
	var b5, b6, b7, U, aC, b8, b9, aD, ca, cb, cc, cd, aE, ce, cf, p int32
	var cg, V, aF, aG, aH, ch, W, ci, cj, h, ef, X, aI, eg, aJ, ck int32
	var aK, cl, aL, cm, C, i, cn, co, aM, q, aN, D, cp, aO, cq, cr int32
	var Y, Z, cs, ct, eh, cu, ei, E, aP, aQ, cv, ej, aR, ek, cw, F int32
	var aS, cx, el, cy, cz, em, aa, cA, en, cB, r, s, cC, eo, ab, aT int32
	var cD, ep, ac, aU, cE, eq, cF, aV, j, t, er, ad, cG, cH, aW, ae int32
	var aX, aY, cI, aZ, cJ, cK, a0, G, a1, a2, a3, cL, cM, cN, a4, cO int32
	var a5, cP, cQ, cR, cS, a6, cT, cU, cV, cW, cX, a7, cY, cZ, c0, a8 int32
	var c1, c2, c3, a9, c4, c5, c6, c7, af, ba, bb, c8, bc, ag, es, et int32
	var bd, c9, be, da, bf, H, db, k, dc, dd, bg, u, bh, I, de, bi int32
	var df, dg, ah, ai, dh, di, eu, dj, ev, J, bj, bk, dk, ew, bl, ex int32
	var dl, K, bm, dm, ey, dn, do, ez, aj, dp, eA, dq, v, w, dr, eB int32
	var ak, bn, ds, al, eC, am, dt, bo, eD, x, eE, bp, du, L, dv, eF int32
	var dw, dx, an, eG, dy, ao, dz, dA, bq, eH, dB, dC, ap, eI, dD, dE int32
	var eJ, dF, dG, eK, eL, eM, br, dH, eN, bs, bt, bu, dI, aq, dJ, bv int32
	var dK, ar, dL, c, n, bw, dM, dN, y, bx, eO, dO, by, N, dP, dQ int32
	var dR, dS, bz, as, eP, e, eQ, bA, eR, bB, O, eS, dT, dU, eT, eU int32
	var dV, bC, P, Q, bD, dW, dX, bE, z, eV, dY, bF, R, dZ, d0, d1 int32
	var d2, bG, bH, at, eW, f, eX, bI, eY, l, bJ, eZ, d3, e0, e1, e2 int32
	var d4, d5, e3, e4, d6, bK, bL, e5, S, e6, d7, d8, d9, A, e7, ea int32
	var e8, eb, ec, ed, e9, bM, d int32
	var fa, fb int64
	g = 0
	ee = m.G0
	b = ee - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if l0 == g {
		d = g
		goto a
	}
	if l2 == 0 {
		d = g
		goto a
	}
	if l1 == 0 {
		goto F
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bW = base.I32_rotl(bV, int32(15))
	bX = bV ^ 15104
	bY = 0
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bZ != 0 {
		goto G
	}
	b6 = bX
	b7 = bW
	U = g
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aC = b6*9 + 522
	b8 = base.I32_rotl(aC+b7, int32(7)) * 5
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if b9 != 0 {
		goto I
	}
	p = bY
	cg = aC
	V = b8
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	aF = 0
	if 1073741823 < uint32(p) {
		d = aF
		goto a
	}
	if uint32(p^1073741823) <= uint32(U) {
		d = aF
		goto a
	}
	aG = cg ^ V + base.I32_rotl(V, int32(14))
	aH = aG ^ V + base.I32_rotl(aG, int32(26))
	ch = aH ^ aG + base.I32_rotl(aH, int32(5))
	W = p
	ci = ch ^ aH + base.I32_rotl(ch, int32(24))
	cj = aF
	h = p + U + 1
K:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ef-1) < uint32(h) {
		d = cj
		goto a
	}
	X = ci | -2147483648
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aI == 0 {
		goto L
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = aI - 1
	ck = aJ & X
	aK = eg + ck<<3
	cl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cl != 0 {
		goto M
	}
	ac = aI
	aU = aK
N:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(eq+1) <= uint32(int32(uint32(ac)>>3)*7) {
		aV = aU
		j = cE
		goto m
	}
	cF = 0
	if ac < cF {
		d = cF
		goto a
	}
	aV = aU
	j = ac << 1
m:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t == 0 {
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if er == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if l1 == 0 {
		goto O
	}
	cM = base.I32_rotl(ad, int32(15))
	cN = ad ^ 15104
	a4 = 0
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cO == a4 {
		goto P
	}
	a5 = 0
	cP = cO
	cQ = cN
	cR = cM
Q:
	cS = a5 + 1
	a6 = (cQ + cP&255) * 9
	cT = base.I32_rotl(a6+cR, int32(7)) * 5
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(a5+(l1+1)))))
	if cU != 0 {
		a5 = cS
		cP = cU
		cQ = a6
		cR = cT
		goto Q
	}
	cV = cS
	cW = a6
	cX = cT
R:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = cV
	a7 = cW*9 + 522
	cY = base.I32_rotl(a7+cX, int32(7)) * 5
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if cZ != 0 {
		goto S
	}
	c6 = a4
	c7 = a7
	af = cY
T:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c6
	ba = c7 ^ af + base.I32_rotl(af, int32(14))
	bb = ba ^ af + base.I32_rotl(ba, int32(26))
	c8 = bb ^ ba + base.I32_rotl(bb, int32(5))
	bc = c8 ^ bb + base.I32_rotl(c8, int32(24)) | -2147483648
U:
	ag = b + 4
	es = *(*int32)(unsafe.Add(a, uint32(t)+4))
	et = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bd = et - 1
	c9 = bd & bc
	be = es + c9<<3
	da = *(*int32)(unsafe.Add(a, uint32(be)))
	if da == 0 {
		goto V
	}
	bf = 0
	H = be
	db = da
W:
	if bc != db {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if l1 == 0 {
		goto X
	}
	J = 0
	if l1 == J {
		goto Y
	}
	if l2 == 0 {
		v = J
		goto b
	}
	if k == 0 {
		v = J
		goto b
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dl = ex
	K = k
	bm = l1 + 1
Z:
	dm = dl & 255
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if dm != ey {
		v = J
		goto b
	}
	if dm != 0 {
		goto aa
	}
ab:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	if ez != 58 {
		v = J
		goto b
	}
	aj = 0
ac:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aj))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aj+K+2))))
	if dp != eA {
		goto ad
	}
	dq = 1
	if dp != 0 {
		aj = aj + dq
		goto ac
	}
	v = dq
b:
	w = v
c:
	if w == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	al = H
h:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eC != 0 {
		d = al
		goto a
	}
n:
	am = 0
	if l4 == am {
		d = am
		goto a
	}
	if j == 0 {
		c = aV
		goto i
	}
	dt = -1
	if 536870911 < uint32(j) {
		br = dt
		goto o
	}
	bo = j << 3
	eD = *(*int32)(unsafe.Add(a, _consts[64]))
	x = m.T0[eD].(func(*base.Module, int32) int32)(m, bo)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto g
	}
	if x == 0 {
		br = dt
		goto o
	}
	if bo != 0 {
		goto ae
	}
af:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bp != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	br = 0
o:
	if br != 0 {
		d = am
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bs = eN - 1
	bt = bs & X
	bu = dH + bt<<3
	dI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if dI == 0 {
		c = bu
		goto i
	}
	aq = 0
	dJ = dI
	bv = bu
ai:
	if uint32((aq+bt-dJ)&bs) < uint32(aq) {
		c = bv
		goto i
	}
	dK = aq + 1
	if (dK+bt)&bs != 0 {
		goto aj
	}
	ar = dH
ak:
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dL != 0 {
		aq = dK
		dJ = dL
		bv = ar
		goto ai
	}
	c = ar
i:
	if l1 == 0 {
		goto al
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bD = 0
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dW == bD {
		goto p
	}
	dX = bD
	bE = bD
	z = dW
am:
	eV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(P+Q+1) < uint32(eV-dY) {
		l = z
		bJ = dY
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if uint32(bE) < uint32(bF) {
		goto an
	}
	R = bE
ao:
	dZ = dX + bF
	d0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if d0 != 0 {
		dX = dZ
		bE = R
		z = d0
		goto am
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d1 == 0 {
		goto r
	}
	if uint32(dZ) <= uint32(d1) {
		goto r
	}
	bK = 0
s:
	bL = bK
ap:
	if bL == 0 {
		d = am
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if e5 == 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d7 = S + e6<<3
	d8 = c
aq:
	d9 = d8 + 8
	if uint32(d9) < uint32(d7) {
		goto ar
	}
	A = S
as:
	e7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if e7 != 0 {
		d8 = A
		goto aq
	}
	if uint32(A) < uint32(c) {
		goto at
	}
	ec = A
au:
	ed = ec - c
	if ed == 0 {
		goto t
	}
	base.MemoryCopy(m, c+8, c, ed)
t:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e9 + 1
	bM = c
u:
	d = bM
a:
	m.G0 = b + 16
	return d
F:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bO = base.I32_rotl(bN, int32(15))
	bP = bN ^ 15104
	if l3 == 0 {
		goto av
	}
	bQ = l3 | l3>>31
	T = 0
	au = bP
	av = bO
aw:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l2+T))))
	if bR == 0 {
		o = T
		ax = au
		B = av
		goto v
	}
	aw = (bR + au) * 9
	bS = base.I32_rotl(aw+av, int32(7)) * 5
	bT = T + 1
	if bQ != bT {
		T = bT
		au = aw
		av = bS
		goto aw
	}
	o = bQ
	ax = aw
	B = bS
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if 1073741823 < uint32(o) {
		d = g
		goto a
	}
	ay = ax ^ B + base.I32_rotl(B, int32(14))
	az = ay ^ B + base.I32_rotl(ay, int32(26))
	bU = az ^ ay + base.I32_rotl(az, int32(5))
	W = o
	ci = bU ^ az + base.I32_rotl(bU, int32(24))
	cj = g
	h = o
	goto K
av:
	o = 0
	ax = bP
	B = bO
	goto v
G:
	b0 = bX
	b1 = bW
	aA = g
	b2 = bZ
ax:
	b3 = aA + 1
	aB = (b0 + b2&255) * 9
	b4 = base.I32_rotl(aB+b1, int32(7)) * 5
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+(l1+1)))))
	if b5 != 0 {
		b0 = aB
		b1 = b4
		aA = b3
		b2 = b5
		goto ax
	}
	b6 = aB
	b7 = b4
	U = b3
	goto H
I:
	aD = bY
	ca = aC
	cb = b8
	cc = b9
ay:
	cd = aD + 1
	aE = (ca + cc&255) * 9
	ce = base.I32_rotl(aE+cb, int32(7)) * 5
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aD+(l2+1)))))
	if cf != 0 {
		aD = cd
		ca = aE
		cb = ce
		cc = cf
		goto ay
	}
	p = cd
	cg = aE
	V = ce
	goto J
L:
	aV = 0
	j = 8
	goto m
M:
	aL = 0
	cm = cl
	C = aK
az:
	if cm != X {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if l1 == 0 {
		goto aA
	}
	E = 0
	if l1 == E {
		goto aB
	}
	if l2 == 0 {
		r = E
		goto d
	}
	if i == 0 {
		r = E
		goto d
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cw = ek
	F = i
	aS = l1 + 1
aC:
	cx = cw & 255
	el = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cx != el {
		r = E
		goto d
	}
	if cx != 0 {
		goto aD
	}
aE:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(F+1))))
	if em != 58 {
		r = E
		goto d
	}
	aa = 0
aF:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aa))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aa+F+2))))
	if cA != en {
		goto aG
	}
	cB = 1
	if cA != 0 {
		aa = aa + cB
		goto aF
	}
	r = cB
d:
	s = r
e:
	if s != 0 {
		bM = C
		goto u
	}
j:
	cC = aL + (ck + 1)
	if cC&aJ != 0 {
		goto aH
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = eo
aI:
	aT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aT != 0 {
		goto aJ
	}
aK:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = ep
	aU = ab
	goto N
aA:
	if h == 0 {
		goto aL
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cn == 0 {
		goto aM
	}
	co = 1
	aM = i + co
	q = l2
	aN = h - co
	D = cn
aN:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if D != cp {
		Y = q
		Z = D
		goto k
	}
	if cp == 0 {
		Y = q
		Z = D
		goto k
	}
	if aN == 0 {
		Y = q
		Z = D
		goto k
	}
	aO = 1
	cq = q + aO
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if cr != 0 {
		aM = aM + aO
		q = cq
		aN = aN - aO
		D = cr
		goto aN
	}
	Y = cq
	Z = 0
k:
	cs = Y
	ct = Z
aO:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	cu = ct - eh
aP:
	if cu != 0 {
		goto j
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(i+h))))
	if ei != 0 {
		goto j
	}
	bM = C
	goto u
aL:
	cu = 0
	goto aP
aM:
	cs = l2
	ct = 0
	goto aO
aB:
	if l2 == i {
		goto aQ
	}
	if l2 == 0 {
		goto aR
	}
	if i == 0 {
		goto aS
	}
	aP = l2
	aQ = i
aT:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if cv == ej {
		goto aU
	}
	s = 0
	goto e
aQ:
	s = 1
	goto e
aR:
	s = 0
	goto e
aS:
	s = 0
	goto e
aU:
	aR = 1
	if cv != 0 {
		aP = aP + aR
		aQ = aQ + aR
		goto aT
	}
	r = aR
	goto d
aD:
	cy = 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if cz != 0 {
		cw = cz
		F = F + cy
		aS = aS + cy
		goto aC
	}
	goto aE
aG:
	s = 0
	goto e
aH:
	ab = C + 8
	goto aI
aJ:
	cD = aL + 1
	if uint32(cD) <= uint32((cC-aT)&aJ) {
		aL = cD
		cm = aT
		C = ab
		goto az
	}
	goto aK
O:
	cG = base.I32_rotl(ad, int32(15))
	cH = ad ^ 15104
	aW = 0
	if W == aW {
		a0 = aW
		G = cG
		a1 = cH
		goto w
	}
	ae = aW
	aX = cG
	aY = cH
aV:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ae))))
	if cI == 0 {
		a0 = ae
		G = aX
		a1 = aY
		goto w
	}
	aZ = (cI + aY) * 9
	cJ = base.I32_rotl(aZ+aX, int32(7)) * 5
	cK = ae + 1
	if W != cK {
		ae = cK
		aX = cJ
		aY = aZ
		goto aV
	}
	a0 = W
	G = cJ
	a1 = aZ
w:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = a0
	a2 = G ^ a1 + base.I32_rotl(G, int32(14))
	a3 = a2 ^ G + base.I32_rotl(a2, int32(26))
	cL = a3 ^ a2 + base.I32_rotl(a3, int32(5))
	bc = cL ^ a3 + base.I32_rotl(cL, int32(24)) | -2147483648
	goto U
P:
	cV = 0
	cW = cN
	cX = cM
	goto R
S:
	c0 = cZ
	a8 = a4
	c1 = a7
	c2 = cY
aW:
	c3 = a8 + 1
	a9 = (c1 + c0&255) * 9
	c4 = base.I32_rotl(a9+c2, int32(7)) * 5
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+(l2+1)))))
	if c5 != 0 {
		c0 = c5
		a8 = c3
		c1 = a9
		c2 = c4
		goto aW
	}
	c6 = c3
	c7 = a9
	af = c4
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	al = be
	goto h
aX:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	al = ak
	goto h
f:
	dr = c9 + 1 + bf
	if dr&bd != 0 {
		goto aY
	}
	eB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ak = eB
aZ:
	bn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bn != 0 {
		goto a0
	}
a1:
	goto aX
X:
	if h == 0 {
		goto a2
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if dc == 0 {
		goto a3
	}
	dd = 1
	bg = k + dd
	u = l2
	bh = h - dd
	I = dc
a4:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if I != de {
		ah = u
		ai = I
		goto l
	}
	if de == 0 {
		ah = u
		ai = I
		goto l
	}
	if bh == 0 {
		ah = u
		ai = I
		goto l
	}
	bi = 1
	df = u + bi
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if dg != 0 {
		bg = bg + bi
		u = df
		bh = bh - bi
		I = dg
		goto a4
	}
	ah = df
	ai = 0
l:
	dh = ah
	di = ai
a5:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	dj = di - eu
a6:
	if dj != 0 {
		goto f
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(h+k))))
	if ev != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	al = H
	goto h
a2:
	dj = 0
	goto a6
a3:
	dh = l2
	di = 0
	goto a5
Y:
	if l2 == k {
		goto a7
	}
	if l2 == 0 {
		goto a8
	}
	if k == 0 {
		goto a9
	}
	bj = l2
	bk = k
ba:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if dk == ew {
		goto bb
	}
	w = 0
	goto c
a7:
	w = 1
	goto c
a8:
	w = 0
	goto c
a9:
	w = 0
	goto c
bb:
	bl = 1
	if dk != 0 {
		bj = bj + bl
		bk = bk + bl
		goto ba
	}
	v = bl
	goto b
aa:
	dn = 1
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if do != 0 {
		dl = do
		K = K + dn
		bm = bm + dn
		goto Z
	}
	goto ab
ad:
	w = 0
	goto c
aY:
	ak = H + 8
	goto aZ
a0:
	ds = bf + 1
	if uint32(ds) <= uint32((dr-bn)&bd) {
		bf = ds
		H = ak
		db = bn
		goto W
	}
	goto a1
g:
	return 0
ae:
	base.MemoryFill(m, x, int32(0), bo)
	goto af
ag:
	du = 3
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dv = L + bp<<(uint(du)%32)
	eF = *(*int32)(unsafe.Add(a, uint32(L)))
	if eF == 0 {
		goto bc
	}
	dw = L
bd:
	dx = dw + 8
	if uint32(dx) < uint32(dv) {
		goto be
	}
	an = L
bf:
	eG = *(*int32)(unsafe.Add(a, uint32(an)))
	if eG != 0 {
		dw = an
		goto bd
	}
	dy = an
bg:
	ao = dy
	dz = 0
bh:
	dA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dA != 0 {
		goto bi
	}
bj:
	dE = ao + 8
	if uint32(dv) <= uint32(dE) {
		goto bk
	}
	dF = dE
bl:
	dG = dz + 1
	if dG != bp {
		ao = dF
		dz = dG
		goto bh
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eL = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[eL].(func(*base.Module, int32))(m, eK)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto g
	}
	goto ah
bc:
	dy = L
	goto bg
be:
	an = dx
	goto bf
bi:
	bq = x + (j-1)&dA<<3
	eH = *(*int32)(unsafe.Add(a, uint32(bq)))
	if eH != 0 {
		goto bm
	}
	dD = bq
bn:
	fa = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(dD))) = fa
	goto bj
bm:
	dB = bq
bo:
	dC = dB + 8
	if uint32(dC) < uint32(j<<(uint(du)%32)+x) {
		goto bp
	}
	ap = x
bq:
	eI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if eI != 0 {
		dB = ap
		goto bo
	}
	dD = ap
	goto bn
bp:
	ap = dC
	goto bq
bk:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dF = eJ
	goto bl
aj:
	ar = bv + 8
	goto ak
al:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bw = 0
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dM == bw {
		goto x
	}
	dN = bw
	y = dM
	bx = bw
br:
	eO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(n) < uint32(eO-dO) {
		bB = dO
		O = y
		goto y
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if uint32(bx) < uint32(by) {
		goto bs
	}
	N = bx
bt:
	dP = dN + by
	dQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if dQ != 0 {
		dN = dP
		y = dQ
		bx = N
		goto br
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dR == 0 {
		goto z
	}
	if uint32(dP) <= uint32(dR) {
		goto z
	}
	bC = 0
A:
	bL = bC
	goto ap
B:
	bC = dV
	goto A
y:
	if n != 0 {
		goto bu
	}
bv:
	eS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dT = eS + n
	dU = 1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = dT + dU
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(dT))) = uint8(eT)
	eU = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = eU + dU
	dV = bB
	goto B
C:
	if uint32(int32(uint32(bz)>>2)) < uint32(n) {
		goto bw
	}
	as = bz
bx:
	eP = *(*int32)(unsafe.Add(a, _consts[64]))
	e = m.T0[eP].(func(*base.Module, int32) int32)(m, as+24)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto g
	}
	if e == 0 {
		dV = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	bA = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bA
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = eR
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bA + as
	bB = bA
	O = e
	goto y
x:
	bz = 1000
	goto C
bs:
	N = by
	goto bt
z:
	if N == 0 {
		goto x
	}
	if 1073741817 <= uint32(N) {
		goto by
	}
	dS = N << 2
bz:
	bz = dS
	goto C
by:
	dS = -25
	goto bz
bw:
	if 1073741816 < uint32(n) {
		bC = 0
		goto A
	}
	as = n << 2
	goto bx
bu:
	base.MemoryCopy(m, bB, l2, n)
	goto bv
D:
	bK = d6
	goto s
q:
	if P != 0 {
		goto bA
	}
bB:
	eZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d3 = eZ + P
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d3 + 1
	e0 = 58
	*(*uint8)(unsafe.Add(a, uint32(d3))) = uint8(e0)
	if Q != 0 {
		goto bC
	}
bD:
	e2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d4 = e2 + Q
	d5 = 1
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d4 + d5
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(d4))) = uint8(e3)
	e4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = e4 + d5
	d6 = bJ
	goto D
E:
	bH = P + Q + 1
	if uint32(int32(uint32(bG)>>2)) < uint32(bH) {
		goto bE
	}
	at = bG
bF:
	eW = *(*int32)(unsafe.Add(a, _consts[64]))
	f = m.T0[eW].(func(*base.Module, int32) int32)(m, at+24)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto g
	}
	if f == 0 {
		d6 = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	bI = f + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bI
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = eY
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = at + bI
	l = f
	bJ = bI
	goto q
p:
	bG = 1000
	goto E
an:
	R = bF
	goto ao
r:
	if R == 0 {
		goto p
	}
	if 1073741817 <= uint32(R) {
		goto bG
	}
	d2 = R << 2
bH:
	bG = d2
	goto E
bG:
	d2 = -25
	goto bH
bE:
	if 1073741816 < uint32(bH) {
		bK = 0
		goto s
	}
	at = bH << 2
	goto bF
bA:
	base.MemoryCopy(m, bJ, l1, P)
	goto bB
bC:
	e1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	base.MemoryCopy(m, e1, l2, Q)
	goto bD
ar:
	A = d9
	goto as
at:
	ea = A - S
	if ea != 0 {
		goto bI
	}
bJ:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eb = d7 - 8
	fb = *(*int64)(unsafe.Add(a, uint32(eb)))
	*(*int64)(unsafe.Add(a, uint32(e8))) = fb
	ec = eb
	goto au
bI:
	base.MemoryCopy(m, S+8, S, ea)
	goto bJ
}
func Fn13707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var B, bm, q, bn, b, ai, bo, bp, aj, h, bq, br, ak, bs, bt, C int32
	var r, p, al, bu, bv, am, D, E, an, ao, s, bw, ap, bx, F, by int32
	var bz, G, bA, bB, H, bC, I, bD, bE, aq, ar, J, as, bF, at, K int32
	var bG, i, bH, bI, bJ, bK, au, bL, bM, bN, bO, bP, bQ, bR, av, bS int32
	var L, c, N, aw, ax, bT, bU, ay, bV, bW, az, bX, aA, t, O, bY int32
	var aB, bZ, b0, u, v, j, aC, aD, w, aE, P, b1, b2, Q, b3, b4 int32
	var b5, b6, b7, aF, b8, b9, ca, cb, cc, aG, cd, ce, cf, cg, ch, ci int32
	var R, e, S, aH, aI, aJ, g, cj, ck, cl, cm, cn, co, cp, aK, x int32
	var aL, aM, aN, aO, cq, aP, aQ, cr, cs, aR, ct, cu, cv, cw, cx, cy int32
	var aS, cz, T, cA, cB, aT, cC, cD, cE, U, k, f, aU, cF, cG, cH int32
	var aV, cI, aW, V, W, cJ, X, cK, aX, aY, cL, cM, cN, aZ, cO, cP int32
	var a0, cQ, a1, cR, cS, cT, a2, cU, cV, cW, a3, cX, a4, cY, cZ, a5 int32
	var a6, c0, c1, c2, Y, c3, c4, l, c5, c6, c7, c8, c9, da, a7, a8 int32
	var db, Z, aa, a9, n, dc, dd, de, df, dg, dh, ab, di, ac, ba, dj int32
	var dk, bb, dl, dm, dn, bc, bd, do, dp, be, dq, dr, ds, dt, ad, du int32
	var ae, dv, dw, dx, dy, dz, dA, af, dB, dC, o, dD, dE, dF, dG, bf int32
	var dH, y, dI, dJ, dK, ag, dL, z, bg, ah, dM, dN, dO, dP, A, bh int32
	var dQ, dR, dS, dT, dU, dV, dW, bi, dX, dY, dZ, bj, d0, bk, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, bl, ea, d int32
	_, _ = b3, d6
	B = 0
	bm = m.G0
	q = bm - 16
	m.G0 = q
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bn != 0 {
		goto C
	}
	b = l0
D:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(ai)+116))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+40)))
	if bp&8 == 0 {
		goto E
	}
	h = B
F:
	if 23 < uint32(l1) {
		goto j
	}
	if int32(1)<<(uint(l1)%32)&12582913 == 0 {
		goto j
	}
	if l1 == 23 {
		goto k
	}
	if l5 == 0 {
		goto k
	}
j:
	Fn14959(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn14960(m, 8988359, 644, 8539619)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ak = 0
	Fn13931(m, l0, 80, 786691, ak, ak)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
b:
	d = -1
c:
	m.G0 = q + 16
	return d
C:
	b = B
	goto D
E:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	h = base.B2i32(771 < aj) & base.B2i32(aj != 65536)
	goto F
k:
	if l1 != 22 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+2756))
	if bt == 0 {
		goto l
	}
	C = 0
	r = b + 2752
	if l4 != 0 {
		goto G
	}
	an = C
	ao = r
H:
	s = C
I:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ao+s))))
	*(*uint8)(unsafe.Add(a, uint32(r+s))) = uint8(bw)
	ap = s + 1
	bx = *(*int32)(unsafe.Add(a, uint32(b)+2756))
	if uint32(ap) < uint32(bx) {
		s = ap
		goto I
	}
	F = an
m:
	if l2 != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l6))) = F
	d = 1
	goto c
a:
	return 0
l:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if bz != 0 {
		goto n
	}
	G = 0
	if l0 == G {
		H = G
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bA != 0 {
		H = G
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	H = bB
o:
	if H == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = m.T0[bC].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if I < 0 {
		d = I
		goto c
	}
	if I == 0 {
		goto b
	}
n:
	bE = base.B2i32(l1 != 22)
	aq = b + 2804
	ar = l3
	J = B
d:
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = 1
	as = *(*int32)(unsafe.Add(a, uint32(b)+2800))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+2796))
	if uint32(bF) <= uint32(as) {
		goto L
	}
	L = as
M:
	c = aq + L*40
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+2756))
	if aw == 0 {
		goto e
	}
	if N&255 == 22 {
		goto N
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(ax)+116))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+40)))
	if bU&8 != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay < 772 {
		goto e
	}
	if ay == 65536 {
		goto e
	}
	Fn14959(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn14960(m, 8988359, 724, 8539619)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	az = 0
	Fn13931(m, l0, 10, 293, az, az)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
G:
	p = C
	al = 1
O:
	if al == 0 {
		F = p
		goto m
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(p+r))))
	*(*uint8)(unsafe.Add(a, uint32(p+l3))) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(b)+2756))
	am = 1
	D = bv - am
	*(*int32)(unsafe.Add(a, uint32(b)+2756)) = D
	E = p + am
	if l4 != E {
		p = E
		al = D
		goto O
	}
	if D != 0 {
		an = l4
		ao = E + r
		goto H
	}
	F = l4
	goto m
J:
	by = 22
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(by)
	goto K
p:
	Fn14959(m)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	Fn14960(m, 8988359, 741, 8539619)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bl = 0
	Fn13931(m, l0, 10, 145, bl, bl)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = f
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = 1
	Fn14959(m)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn14960(m, 8988359, 923, 8539619)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	bj = -1
	Fn13931(m, l0, bj, f+1000, 8955020, q)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bk = b + 72
	d1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = d1 | 2
	d2 = Fn13697(m, l0, c, 0)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 == 0 {
		d = bj
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	d6 = Fn13597(m, d4, d5)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d = 0
	goto c
P:
	Fn14959(m)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	Fn14960(m, 8988359, 1124, 8539619)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bi = 0
	Fn13931(m, l0, 10, 245, bi, bi)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2796)) = 0
	at = 0
Q:
	K = 0
	bG = *(*int32)(unsafe.Add(a, uint32(b)+2728))
	i = aq + at*40
	bH = *(*int32)(unsafe.Add(a, uint32(b)+2720))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+32))
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, bG, i, i+4, i+8, i+12, i+20, K, K)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	au = Fn13698(m, l0, K, bJ, 8988359, 708)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if au <= 0 {
		d = au
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(b)+2796))
	*(*int32)(unsafe.Add(a, uint32(b)+2796)) = bM + 1
	bN = *(*int32)(unsafe.Add(a, uint32(b)+2728))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+2720))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bQ = m.T0[bP].(func(*base.Module, int32) int32)(m, bN)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 0 {
		goto R
	}
S:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+2800))
	L = bS
	goto M
R:
	av = *(*int32)(unsafe.Add(a, uint32(b)+2796))
	if uint32(av) < 32 {
		at = av
		goto Q
	}
	goto S
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aC&2 != 0 {
		goto T
	}
	w = u & 255
	if base.B2i32(w != 20)|(bE|(h|base.B2i32(l2 == 0))) != 0 {
		goto U
	}
	aE = 0
V:
	if aE == 0 {
		goto W
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aQ == 2 {
		goto X
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if cv == 65536 {
		goto Y
	}
	if v == 0 {
		goto Z
	}
aa:
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if T <= 0 {
		goto r
	}
	if T == 1 {
		goto r
	}
	if T == 2 {
		goto ab
	}
r:
	Fn14959(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn14960(m, 8988359, 878, 8539619)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aT = 0
	Fn13931(m, l0, 10, 205, aT, aT)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
ac:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if b0 != 0 {
		goto p
	}
	u = 21
	v = 1
	j = aA
	goto g
s:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bY != 0 {
		goto ad
	}
ae:
	aB = 0
	if t&255 == 22 {
		u = t
		v = aB
		j = O
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if bZ == 0 {
		u = t
		v = aB
		j = O
		goto g
	}
	goto p
e:
	aA = c + 8
	if N&255 == 21 {
		goto ac
	}
	t = N
	O = aA
	goto s
N:
	t = 22
	O = c + 8
	goto s
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+2772)) = 0
	goto ae
T:
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+2800)) = L + aD
	d = 0
	goto c
U:
	aE = base.B2i32(w != l1)
	goto V
W:
	P = 0
	if l0 == P {
		Q = P
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b1 != 0 {
		Q = P
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Q = b2
t:
	b3 = base.B2i32(l1 != 23)
	if l1 != 23 {
		goto u
	}
	if Q == 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if b4 != 0 {
		goto af
	}
ag:
	Fn14959(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn14960(m, 8988359, 770, 8539619)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aF = 0
	Fn13931(m, l0, 10, 100, aF, aF)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
f:
	if l2 != 0 {
		goto ah
	}
ai:
	if l4 == 0 {
		goto aj
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+2800))
	R = ar
	e = c
	S = 0
	aH = ci
ak:
	aI = l4 - S
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aI) < uint32(aJ) {
		goto al
	}
	g = aJ
am:
	if g != 0 {
		goto an
	}
ao:
	if l5 != 0 {
		goto ap
	}
	co = Fn13697(m, l0, e, g)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 0 {
		goto b
	}
v:
	aK = R + g
	x = g + S
	if l1 != 23 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = 0
	aN = base.B2i32(aL == aM) | base.B2i32(g == aL)&base.B2i32(l5 != aM)
	aO = aH + aN
	cq = *(*int32)(unsafe.Add(a, uint32(b)+2796))
	if uint32(cq) <= uint32(aO) {
		goto w
	}
	if aN != 0 {
		goto aq
	}
	aP = 0
ar:
	if uint32(x) < uint32(l4) {
		R = aK
		e = e + aP
		S = x
		aH = aO
		goto ak
	}
w:
	if x == 0 {
		ar = aK
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = x
	d = 1
	goto c
u:
	if l1 != 22 {
		goto f
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b9 != 20 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+2756))
	if ca == 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn14960(m, 8988359, 777, 8539619)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aG = 0
	Fn13931(m, l0, 10, 133, aG, aG)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto b
af:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if b5 != 0 {
		goto f
	}
	goto ag
ah:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ce)
	goto ai
aj:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cf == 0 {
		goto as
	}
at:
	d = 0
	goto c
as:
	cg = Fn13697(m, l0, c, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto b
	}
	goto at
al:
	g = aI
	goto am
an:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+24))
	base.MemoryCopy(m, R, cj+ck, g)
	goto ao
ap:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cl != 0 {
		goto v
	}
	cm = Fn13697(m, l0, e, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto v
	}
	goto b
aq:
	aP = 40
	goto ar
X:
	Fn14959(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn14960(m, 8988359, 847, 8539619)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aR = 0
	Fn13931(m, l0, 80, 786691, aR, aR)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
Z:
	if aC&1 != 0 {
		goto au
	}
	if w != 22 {
		ac = u
		ba = aw
		goto av
	}
aw:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+2756))
	a9 = 4 - aa
	if uint32(Z) < uint32(a9) {
		goto ax
	}
	n = a9
ay:
	if n != 0 {
		goto az
	}
	if Z != 0 {
		ab = aa
		goto aA
	}
aB:
	df = Fn13697(m, l0, c, n)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == 0 {
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+2756))
	ab = dh
aA:
	if uint32(ab) < 4 {
		goto d
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ac = di
	ba = ab
av:
	if ac&255 == 20 {
		goto aC
	}
	if 4 <= uint32(ba) {
		goto aD
	}
	bc = ac
aE:
	bd = bc & 255
	if bd == 23 {
		goto aF
	}
	if uint32(bd-20) < 3 {
		goto aG
	}
	Fn14959(m)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	Fn14960(m, 8988359, 1082, 8539619)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	be = 0
	Fn13931(m, l0, 10, 245, be, be)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto b
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if v&base.B2i32(cw == 0) != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aQ
	Fn14959(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn14960(m, 8988359, 860, 8539619)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aS = 0
	Fn13931(m, l0, 10, 244, aS, aS)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
ab:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	U = cD + cE
	k = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if aU != 0 {
		goto aH
	}
aI:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+1960))
	if aV != 0 {
		W = aV
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cI)+176))
	if aW != 0 {
		goto aJ
	}
	V = J
aK:
	if V != 0 {
		W = V
		goto x
	}
	X = 0
aL:
	cK = base.B2i32(k == 1)
	if h != 0 {
		goto aM
	}
	aX = cK
aN:
	if aX != 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = f
	aY = -1
	cL = Fn13697(m, l0, c, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		d = aY
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+2772))
	aZ = cN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = aZ
	if aZ != 5 {
		goto y
	}
	Fn14959(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn14960(m, 8988359, 905, 8539619)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	a0 = 0
	Fn13931(m, l0, 10, 409, a0, a0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	d = aY
	goto c
aH:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+948))
	m.T0[aU].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, 0, cF, 21, U, 2, l0, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto aI
x:
	m.T0[W].(func(*base.Module, int32, int32, int32))(m, l0, 16388, k<<8|f)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	X = W
	goto aL
aJ:
	V = aW
	goto aK
y:
	if h&base.B2i32(f&255 == 90) != 0 {
		J = X
		goto d
	}
	if f == 0 {
		goto aO
	}
	if h|base.B2i32(k == 2) != 0 {
		goto q
	}
	if f == 100 {
		goto aP
	}
	if k == 1 {
		J = X
		goto d
	}
aQ:
	Fn14959(m)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn14960(m, 8988359, 947, 8539619)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a3 = 0
	Fn13931(m, l0, 47, 246, a3, a3)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
aM:
	aX = base.B2i32(f == 90)
	goto aN
aO:
	if base.B2i32(k&255 == 1)|h != 0 {
		goto aR
	}
	if k != 2 {
		goto aQ
	}
	goto q
aR:
	a1 = b + 72
	cR = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = cR | 2
	d = 0
	goto c
aP:
	Fn14959(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn14960(m, 8988359, 940, 8539619)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a2 = 0
	Fn13931(m, l0, 40, 339, a2, a2)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto b
au:
	if w == 22 {
		goto aS
	}
	c7 = Fn13697(m, l0, c, 0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 == 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn14960(m, 8988359, 986, 8539619)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	a7 = -1
	a8 = 0
	Fn13931(m, l0, a7, 291, a8, a8)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	d = a7
	goto c
aS:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(a4)+116))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+40)))
	if cZ&8 != 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 < 772 {
		goto z
	}
	if a5 != 65536 {
		goto aw
	}
z:
	a6 = -1
	c0 = Fn13697(m, l0, c, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == 0 {
		d = a6
		goto c
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2016)))
	if c2&4 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = 3
	Y = 0
	if l0 == Y {
		l = Y
		goto A
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c3 != 0 {
		l = Y
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = c4
A:
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = c5 & -16
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = c6 | 9
	d = a6
	goto c
ax:
	n = Z
	goto ay
az:
	if n != 0 {
		goto aT
	}
aU:
	de = *(*int32)(unsafe.Add(a, uint32(b)+2756))
	*(*int32)(unsafe.Add(a, uint32(b)+2756)) = de + n
	goto aB
aT:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	base.MemoryCopy(m, aa+(l0+2752), dc+dd, n)
	goto aU
aC:
	Fn14959(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Fn14960(m, 8988359, 1023, 8539619)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bb = 0
	Fn13931(m, l0, 10, 133, bb, bb)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto b
aF:
	y = 0
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if dI == y {
		z = y
		goto h
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if dJ == 0 {
		z = y
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if dK == 0 {
		z = y
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if dL != 0 {
		goto aV
	}
	z = base.B2i32(ag == 13)
h:
	bg = z
aW:
	if bg != 0 {
		goto aX
	}
	ah = 0
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+2232))
	if dM != 1 {
		A = ah
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if dN == 0 {
		A = ah
		goto i
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if dO != 50 {
		A = ah
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	A = base.B2i32(dP != 2)
i:
	if A != 0 {
		goto aY
	}
	goto P
aG:
	Fn14959(m)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	Fn14960(m, 8988359, 1092, 8539619)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bf = 0
	Fn13931(m, l0, 10, 786691, bf, bf)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto b
aZ:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	Fn13928(m, l0, 1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ad = m.T0[dt].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if ad < 0 {
		goto a0
	}
	ae = -1
	if ad == 0 {
		d = ae
		goto c
	}
	if dr == 11 {
		d = ae
		goto c
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2016)))
	if dv&4 != 0 {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	dz = m.T0[dy].(func(*base.Module, int32) int32)(m, dw)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = 3
	af = 0
	if l0 == af {
		o = af
		goto B
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dB != 0 {
		o = af
		goto B
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = dC
B:
	dD = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = dD & -16
	dE = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = dE | 9
	d = ae
	goto c
aD:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if dm == 0 {
		goto aZ
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bc = dn
	goto aE
a0:
	d = ad
	goto c
aV:
	bg = base.B2i32(ag == 0) | base.B2i32(ag == 22)
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = 2
	goto b
aY:
	bh = -1
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dR = Fn13706(m, l0, dQ, 104, 0)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR == 0 {
		d = bh
		goto c
	}
	dT = Fn13697(m, l0, c, 0)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		goto d
	}
	d = bh
	goto c
}
func Fn16721(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, bM, b, bN, bO, bP, bQ, H, bR, bS, bT, bU, bV, bW, bX, X int32
	var bY, bZ, s, I, b0, b1, J, aE, Y, b2, b3, b4, aF, b5, b6, b7 int32
	var Z, aa, b8, aG, b9, aH, aI, o, ab, ca, cb, cc, cd, ce, aJ, aK int32
	var cf, cg, aL, ch, ci, aM, aN, t, u, cj, aO, ck, aP, aQ, cl, ac int32
	var cm, cn, aR, co, cp, ad, cq, ae, v, af, i, cr, aS, cs, aT, e int32
	var ag, K, ct, cu, cv, L, ah, cw, f, cx, aU, cy, aV, aW, cz, cA int32
	var aX, N, aY, O, cB, cC, cD, cE, aZ, cF, cG, a0, a1, P, j, cH int32
	var cI, l, cJ, a2, a3, ai, cK, a4, Q, cL, cM, cN, cO, aj, R, ak int32
	var cP, a5, cQ, cR, a6, cS, cT, al, cU, cV, cW, cX, cY, cZ, a7, p int32
	var q, S, c0, c1, T, c2, c3, g, c4, c5, a8, am, a9, an, ba, c6 int32
	var bb, ao, U, c7, c8, c9, h, da, bc, db, bd, ap, be, dc, bf, aq int32
	var dd, ar, de, df, bg, dg, dh, bh, di, bi, w, V, dj, dk, W, dl int32
	var dm, bj, as, bk, at, bl, bm, bn, bo, bp, au, dn, do, r, dp, bq int32
	var dq, dr, x, ds, br, dt, bs, bt, du, dv, dw, dx, bu, bv, bw, bx int32
	var by, bz, k, dy, n, dz, bA, dA, dB, dC, dD, dE, dF, av, dG, dH int32
	var bB, dI, y, bC, dJ, bD, dK, dL, bE, dM, dN, dO, bF, dP, dQ, dR int32
	var bG, dS, dT, dU, bH, dV, bI, dW, bJ, bK, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, bL, d, ek, el, aw, em, ax, ay, az, aA, aB, aC, aD, z, A int32
	var B, C, D, E, F, G, en, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex int64
	_, _ = bU, dZ
	c = 0
	bM = m.G0
	b = bM - 48
	m.G0 = b
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if bN != 0 {
		goto x
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if base.B2i32(bQ == 1) == 0 {
		z = c
		A = c
		B = c
		C = c
		D = c
		E = c
		F = c
		G = c
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H&256 != 0 {
		goto y
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bU = Fn14963(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn16961(m, l0, 23438188, b+16, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto z
	}
	X = H | 1048576
A:
	bY = Fn16877(m, l0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		goto B
	}
	s = X | 64
C:
	I = Fn16848(m, l0, 87, b+44)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if I != 0 {
		goto D
	}
	aG = -1
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b9 == aG {
		goto E
	}
	aH = s | 128
F:
	aI = aG
	o = aH
G:
	ab = Fn16848(m, l0, 663, b+44)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if ab != 0 {
		goto H
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ci == -1 {
		goto I
	}
	aM = o | 128
J:
	aN = bT
	t = aM
K:
	u = Fn16848(m, l0, 83, b+44)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if u != 0 {
		goto L
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cn == -1 {
		goto M
	}
	aR = t | 128
N:
	ae = bS
	v = aR
m:
	af = 0
	i = Fn16848(m, l0, 126, b+44)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if i != 0 {
		goto O
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cA == -1 {
		goto P
	}
	aX = v | 128
Q:
	N = aX
	aY = af
R:
	O = Fn16848(m, l0, 71, b+44)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if O != 0 {
		goto S
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cG == -1 {
		goto T
	}
	a0 = N | 128
U:
	a1 = bR
	P = a0
V:
	j = Fn16848(m, l0, 82, b+44)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = Fn16848(m, l0, 90, b+44)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	a2 = P | 128
	if cI != -1 {
		goto W
	}
	a3 = P
X:
	if j != 0 {
		goto Y
	}
	ai = a3
Z:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cK != -1 {
		goto aa
	}
	a4 = ai
ab:
	if l != 0 {
		goto ac
	}
	Q = a4
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cN = Fn16823(m, cL, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != 0 {
		p = Q
		goto f
	}
	aj = Q | 32
	if l == 0 {
		goto d
	}
	if j == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if R == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = ak - cP
	if a5 != 0 {
		al = a5
		goto n
	}
	if ak != 0 {
		goto ae
	}
af:
	cS = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	al = cS - cT
n:
	if al == 0 {
		goto d
	}
	p = aj
f:
	q = p | 128
	S = Fn16848(m, l0, 85, b+44)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	T = Fn16848(m, l0, 666, b+44)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = Fn16848(m, l0, 103, b)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if g == 0 {
		goto ag
	}
ah:
	if c1 != -1 {
		goto ai
	}
	a8 = p
aj:
	if S != 0 {
		goto ak
	}
	am = a8
al:
	if c3 != -1 {
		goto am
	}
	a9 = am
an:
	if T != 0 {
		goto ao
	}
	an = a9
ap:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	if g == ba {
		goto aq
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = c6
ar:
	if bb <= 0 {
		w = an
		goto g
	}
as:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	U = 0
	if g == U {
		h = U
		goto h
	}
	if ao < 0 {
		h = U
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c7 <= ao {
		h = U
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+ao<<2)))
	h = c9
h:
	da = *(*int32)(unsafe.Add(a, uint32(h)))
	if da == 0 {
		goto at
	}
au:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ap == 0 {
		goto av
	}
	be = *(*int32)(unsafe.Add(a, uint32(ap)))
	if be <= 0 {
		goto aw
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aq
	if be == 1 {
		ar = aq
		goto o
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+1)))
	ar = dd<<8 | aq
o:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ar & 32895
ax:
	dh = *(*int32)(unsafe.Add(a, uint32(b)))
	bh = dh + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	if g == 0 {
		goto ay
	}
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	bi = di
az:
	if bh < bi {
		goto as
	}
	w = an
g:
	V = Fn16848(m, l0, 290, b+44)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = Fn16848(m, l0, 291, b+44)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if dk != -1 {
		goto aA
	}
	bj = w
aB:
	if V != 0 {
		goto aC
	}
	as = bj
aD:
	if dm != -1 {
		goto aE
	}
	bk = as
aF:
	if W != 0 {
		goto aG
	}
	at = bk
aH:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bl != 0 {
		goto aI
	}
	bp = 0
aJ:
	if bp <= 0 {
		k = at
		goto i
	}
	au = at
aK:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	do = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = Fn16883(m, do, dn)
	a = m.M
	if r == 0 {
		goto aL
	}
	dp = *(*int32)(unsafe.Add(a, uint32(r)))
	bq = dp
aM:
	dq = Fn16077(m, bq)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == 857 {
		goto aN
	}
	x = au
aO:
	if r == 0 {
		goto aP
	}
	ds = *(*int32)(unsafe.Add(a, uint32(r)+4))
	br = base.B2i32(0 < ds)
aQ:
	if br != 0 {
		goto aR
	}
aS:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bu = dx + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bv != 0 {
		goto aT
	}
	bz = 0
aU:
	if bu < bz {
		au = x
		goto aK
	}
	k = x
i:
	dy = m.G0
	n = dy - 16
	m.G0 = n
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bA = Fn17005(m, dz)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	dC = Fn16077(m, dB)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = Fn16086(m, dC, n+8, n+12)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE != 0 {
		goto aV
	}
aW:
	Fn14959(m)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	Fn14960(m, 8976426, 226, 8474080)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bB = 0
	Fn14961(m, 11, 144, bB, bB)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
e:
	m.G0 = n + 16
	dZ = Fn14964(m)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if base.B2i32(d2 == 1) == 0 {
		z = g
		A = l
		B = V
		C = j
		D = W
		E = c
		F = S
		G = T
		goto c
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+133)))
	if d3&1 != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = k | 256
	if k&1048576 == 0 {
		goto aY
	}
aZ:
	if k&2 != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = aY
	if k&8 != 0 {
		goto a2
	}
a3:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	Fn14084(m, d6)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = j
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	Fn16572(m, d8)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = l
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	Fn16460(m, ea, 301)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = S
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	Fn16696(m, ec)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = T
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Fn16460(m, ee, 10473)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = g
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	Fn16460(m, eg, 10504)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = V
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	Fn16626(m, ei)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = W
	bL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = bL
	ew = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = ex
	d = 0
	if k&128 == d {
		z = d
		A = d
		B = d
		C = d
		D = d
		E = bL
		F = d
		G = d
		goto c
	}
	Fn14959(m)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Fn14960(m, 8978616, 742, 8526635)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	aw = 0
	Fn14961(m, 34, 158, aw, aw)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	ax = d
	ay = d
	az = d
	aA = d
	aB = aw
	aC = d
	aD = d
p:
	z = 0
	A = ax
	B = ay
	C = az
	D = aA
	E = aB
	F = aC
	G = aD
c:
	Fn14084(m, C)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	Fn16572(m, A)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	Fn16460(m, F, 301)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	Fn16696(m, G)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	Fn16460(m, z, 10473)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	Fn16460(m, B, 10504)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	Fn16626(m, D)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	m.G0 = b + 48
	return E
x:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	ax = c
	ay = c
	az = c
	aA = c
	aB = int32(uint32(bO^-1)>>7) & 1
	aC = c
	aD = c
	goto p
y:
	ax = c
	ay = c
	az = c
	aA = c
	aB = int32(uint32(H^-1)>>7) & 1
	aC = c
	aD = c
	goto p
a:
	return 0
z:
	X = H
	goto A
B:
	s = X
	goto C
D:
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if b1 != 0 {
		goto a4
	}
	J = s
a5:
	aE = -1
	Y = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if Y == 0 {
		Z = J
		aa = aE
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if b2 == 258 {
		goto a6
	}
	b6 = Fn14033(m, Y)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Z = J
	aa = b6
q:
	Fn14126(m, I, 23552104)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aI = aa
	o = Z | 1
	goto G
a4:
	J = s | 16
	goto a5
a6:
	Fn14959(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn14960(m, 8978616, 498, 8526635)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aF = 0
	Fn14961(m, 34, 168, aF, aF)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Z = J | 128
	aa = aE
	goto q
E:
	aH = s
	goto F
H:
	if o&16 != 0 {
		goto r
	}
	cb = Fn16846(m, l0, 85, -1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if 0 <= cb {
		goto r
	}
	cd = Fn16846(m, l0, 86, -1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd < 0 {
		aJ = o
		goto a7
	}
r:
	aJ = o | 128
a7:
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aK != 0 {
		goto a8
	}
	aL = -1
a9:
	Fn16707(m, ab)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aN = aL
	t = aJ | 1024
	goto K
a8:
	cf = Fn14033(m, aK)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aL = cf
	goto a9
I:
	aM = o
	goto J
s:
	Fn14959(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn14960(m, 8978616, 539, 8526635)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ad = 0
	Fn14961(m, 34, 169, ad, ad)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ae = ad
	v = t | 130
	goto m
L:
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if aO <= 0 {
		goto ba
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if aO != 1 {
		goto bb
	}
	ac = aQ
bc:
	Fn14084(m, u)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if ac == 0 {
		goto s
	}
	ae = ac
	v = t | 2
	goto m
ba:
	Fn14084(m, u)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto s
bb:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	ac = cl<<8 | aQ
	goto bc
M:
	aR = t
	goto N
O:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	if i == aS {
		goto bd
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	aT = cs
be:
	if 0 < aT {
		goto bf
	}
	aW = af
bg:
	Fn16460(m, i, 10492)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	N = v | 4
	aY = aW
	goto R
bd:
	aT = -1
	goto be
bf:
	e = af
bh:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	K = 0
	if i == K {
		L = K
		goto j
	}
	if ag < 0 {
		L = K
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if ct <= ag {
		L = K
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+ag<<2)))
	L = cv
j:
	ah = Fn16077(m, L)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	switch ah - 129 {
	case 0:
		goto bi
	case 1:
		goto bj
	case 2:
		goto bk
	case 3:
		goto bl
	case 4:
		goto bm
	case 5, 6, 7, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50:
		f = e
		goto b
	case 8, 10:
		goto bn
	case 51:
		goto bo
	default:
	}
	if ah == 297 {
		goto bp
	}
	if ah != 910 {
		f = e
		goto b
	}
	f = e | 256
b:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aU = cx + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	if i == 0 {
		goto bq
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	aV = cy
br:
	if aU < aV {
		e = f
		goto bh
	}
	aW = f
	goto bg
bp:
	f = e | 128
	goto b
bm:
	f = e | 64
	goto b
bo:
	f = e | 32
	goto b
bn:
	f = e | 16
	goto b
bk:
	f = e | 8
	goto b
bl:
	f = e | 4
	goto b
bj:
	f = e | 2
	goto b
bi:
	f = e | 1
	goto b
bq:
	aV = -1
	goto br
P:
	aX = v
	goto Q
S:
	cC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 0 < cC {
		goto bs
	}
	aZ = c
bt:
	Fn14084(m, O)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a1 = aZ
	P = N | 8
	goto V
bs:
	cD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	aZ = cE
	goto bt
T:
	a0 = N
	goto U
W:
	a3 = a2
	goto X
Y:
	ai = P
	goto Z
aa:
	a4 = a2
	goto ab
ac:
	Q = ai
	goto ad
d:
	cU = Fn16722(m, l0, l)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU != 0 {
		goto bu
	}
	cW = Fn16834(m, l0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = Fn16723(m, cW, l0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		goto bv
	}
	a7 = Q | 8224
bw:
	p = a7
	goto f
ae:
	cQ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = Fn27942(m, cQ, cR, ak)
	a = m.M
	if a6 != 0 {
		al = a6
		goto n
	}
	goto af
bu:
	p = aj
	goto f
bv:
	a7 = aj
	goto bw
ag:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if c5 != -1 {
		w = q
		goto g
	}
	goto ah
ai:
	a8 = q
	goto aj
ak:
	am = p
	goto al
am:
	a9 = q
	goto an
ao:
	an = am
	goto ap
aq:
	bb = -1
	goto ar
av:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 32895
	goto ax
bx:
	Fn14959(m)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Fn14960(m, 8978616, 360, 8629888)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bg = 0
	Fn14961(m, 11, 143, bg, bg)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	w = q
	goto g
at:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bc == 0 {
		goto by
	}
	db = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = db
bz:
	if bd <= 0 {
		goto bx
	}
	goto au
by:
	bd = -1
	goto bz
aw:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = dc
	goto o
ay:
	bi = -1
	goto az
aA:
	bj = q
	goto aB
aC:
	as = w
	goto aD
aE:
	bk = q
	goto aF
aG:
	at = as
	goto aH
aI:
	bm = Fn16461(m, bl)
	a = m.M
	bn = 0
	if bn < bm {
		goto bA
	}
	bo = bn
bB:
	bp = bo
	goto aJ
bA:
	bo = bm
	goto bB
bC:
	k = x | 512
	goto i
aL:
	bq = 0
	goto aM
aN:
	x = au | 4096
	goto aO
aP:
	br = 0
	goto aQ
aR:
	if r == 0 {
		goto bD
	}
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	bs = dt
bE:
	bt = Fn16077(m, bs)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	if bt == 0 {
		goto bF
	}
	dv = Fn16079(m, b, 23559408, 15, 4, 10617)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv == 0 {
		goto bC
	}
	goto aS
bD:
	bs = 0
	goto bE
bF:
	k = x | 512
	goto i
aT:
	bw = Fn16461(m, bv)
	a = m.M
	bx = 0
	if bx < bw {
		goto bG
	}
	by = bx
bH:
	bz = by
	goto aU
bG:
	by = bw
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	switch y {
	case 0:
		goto bJ
	case 1, 2, 3:
		goto t
	case 4:
		goto bK
	default:
	}
	if y == 64 {
		goto bL
	}
	if y != 809 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 105
k:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dY | 1
	goto e
aV:
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if av != 0 {
		goto bI
	}
	goto aW
l:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dX | 2
	goto k
u:
	bK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bK-672) < 3 {
		goto l
	}
	if bK != 64 {
		goto k
	}
	goto l
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bJ
	goto u
t:
	dQ = Fn16069(m, y)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bG = Fn15505(m, dQ)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if bG == 0 {
		goto bM
	}
	bI = Fn15111(m, bG)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if bI <= 0 {
		goto e
	}
	bJ = bI << 2
	goto v
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 39
	goto k
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 63
	goto l
bJ:
	bC = Fn15412(m, av)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if bC == 0 {
		goto w
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+112))
	if bD == 0 {
		goto w
	}
	dK = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, b, l0+72, l0+80)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK != 0 {
		goto u
	}
w:
	if bA != 0 {
		goto bN
	}
bO:
	Fn14959(m)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	Fn14960(m, 8976426, 248, 8474080)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bF = 0
	Fn14961(m, 11, 142, bF, bF)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto e
bN:
	bE = Fn15586(m, bA)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if bE != 0 {
		bJ = bE
		goto v
	}
	goto bO
bM:
	Fn14959(m)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn14960(m, 8976426, 280, 8474080)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bH = 0
	Fn14961(m, 11, 141, bH, bH)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto e
aX:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	z = g
	A = l
	B = V
	C = j
	D = W
	E = int32(uint32(d4^-1)>>7) & 1
	F = S
	G = T
	goto c
aY:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = d5
	eu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+188)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+180)) = ev
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = ae
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = a1
	goto a3
}
func Fn19646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, bO, c, an, ao, J, ap, k, K, D, bP, aq, bQ, bR, bS, L int32
	var N, O, P, ar, bT, as, at, au, av, aw, E, ax, F, ay, G, az int32
	var aA, aB, aC, bU, bV, bW, bX, bY, bZ, b0, b1, Q, b2, b3, b4, f int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, d, b5, b6, b7 int32
	var b8, n, g, b, R, b9, h, S, ca, e, T, cb, i, aP, aQ, o int32
	var aR, aS, aT, aU, cc, U, cd, aV, aW, p, aX, ce, aY, aZ, a0, a1 int32
	var cf, a2, cg, ch, ci, cj, ck, q, cl, cm, a3, cn, V, a4, co, cp int32
	var cq, cr, cs, ct, cu, cv, r, a5, cw, a6, cx, W, cy, a7, s, a8 int32
	var cz, a9, cA, cB, cC, cD, cE, ba, cF, bb, t, X, cG, Y, cH, cI int32
	var bc, Z, cJ, cK, aa, bd, cL, cM, cN, cO, cP, cQ, cR, u, be, cS int32
	var bf, cT, ab, cU, ac, cV, cW, cX, bg, cY, cZ, c0, c1, c2, v, ad int32
	var c3, bh, c4, ae, c5, af, bi, w, bj, c6, ag, c7, bk, c8, bl, c9 int32
	var bm, x, bn, da, ah, db, dc, bo, bp, bq, dd, de, br, df, dg, dh int32
	var di, dj, dk, dl, y, dm, dn, bs, do, bt, dp, dq, dr, ds, dt, du int32
	var dv, dw, z, bu, dx, bv, dy, ai, dz, bw, A, aj, dA, bx, dB, by int32
	var bz, B, bA, bB, dC, bC, bD, dD, dE, ak, dF, dG, bE, bF, dH, dI int32
	var dJ, C, bG, dK, dL, bH, bI, dM, bJ, bK, dN, dO, dP, bL, dQ, l int32
	var al, H, dR, dS, dT, bM, am, dU, bN int32
	var j int64
	I = 0
	bO = m.G0
	c = bO - 192
	m.G0 = c
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = j
	an = l0 + 128
	if I < l2 {
		goto a
	}
	au = 1
b:
	*(*int32)(unsafe.Add(a, uint32(an)+128)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+188))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+180))
	E = 16
	ax = *(*int32)(unsafe.Add(a, uint32(c)+176))
	F = 24
	ay = *(*int32)(unsafe.Add(a, uint32(c)+184))
	G = 8
	az = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+164))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+160))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+168))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+152))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	Q = 2
	b2 = *(*int32)(unsafe.Add(a, uint32(az<<(uint(Q)%32))+uint32(_consts[66])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aB<<(uint(Q)%32))+uint32(_consts[67])))
	b4 = *(*int32)(unsafe.Add(a, uint32(av<<(uint(Q)%32))+uint32(_consts[66])))
	f = c
	aD = b3
	aE = av | (aw<<(uint(E)%32) | ax<<(uint(F)%32) | ay<<(uint(G)%32))
	aF = az | (aA<<(uint(E)%32) | aB<<(uint(F)%32) | aC<<(uint(G)%32))
	aG = bU | (bV<<(uint(E)%32) | bW<<(uint(F)%32) | bX<<(uint(G)%32))
	aH = bY | (bZ<<(uint(E)%32) | b0<<(uint(F)%32) | b1<<(uint(G)%32))
	aI = aw
	aJ = ax
	aK = ay
	aL = aA
	aM = aC
	aN = b4
	aO = b2
c:
	d = 2
	b5 = *(*int32)(unsafe.Add(a, uint32(aM<<(uint(d)%32))+uint32(_consts[68])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aK<<(uint(d)%32))+uint32(_consts[68])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aJ<<(uint(d)%32))+uint32(_consts[67])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aI<<(uint(d)%32))+uint32(_consts[69])))
	n = b6 ^ (b7 ^ (b8 ^ aH ^ aN)) ^ aD
	g = 22
	b = 1020
	R = int32(uint32(n)>>(uint(g)%32)) & b
	b9 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[69])))
	h = 6
	S = int32(uint32(n)>>(uint(h)%32)) & b
	ca = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[66])))
	e = 255
	T = n & e << (uint(d) % 32)
	cb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[68])))
	i = 14
	aP = int32(uint32(n)>>(uint(i)%32)) & b
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[67])))
	o = b5 ^ (b9 ^ aF ^ ca ^ cb) ^ aQ
	aR = int32(uint32(o)>>(uint(h)%32)) & b
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[66])))
	aT = int32(uint32(o)>>(uint(g)%32)) & b
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[68])))
	cc = *(*int32)(unsafe.Add(a, uint32(aL<<(uint(d)%32))+uint32(_consts[69])))
	U = o & e << (uint(d) % 32)
	cd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[69])))
	aV = int32(uint32(o)>>(uint(i)%32)) & b
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[67])))
	p = aU ^ (aS ^ (cc ^ (aE ^ cd)) ^ aW)
	aX = p & e << (uint(d) % 32)
	ce = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[66])))
	aY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(h)%32))&b)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = aS ^ ce ^ aW ^ aU ^ aY
	aZ = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[68])))
	a0 = int32(uint32(p)>>(uint(i)%32)) & b
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[66])))
	cf = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[69])))
	a2 = int32(uint32(p)>>(uint(g)%32)) & b
	cg = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[69])))
	ch = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ ^ (a1 ^ (cf ^ (cg ^ ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[68])))
	cj = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[68])))
	ck = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[67])))
	q = a1 ^ (aY ^ (cj ^ (aG ^ ck) ^ aO))
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(h)%32))&b)+uint32(_consts[69])))
	cm = *(*int32)(unsafe.Add(a, uint32(q&e<<(uint(d)%32))+uint32(_consts[66])))
	a3 = int32(uint32(q)>>(uint(g)%32)) & b
	cn = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aQ ^ (ci ^ (cl ^ cm) ^ cn)
	V = 8
	a4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[68])))
	co = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[67])))
	cp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[67])))
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(i)%32))&b)+uint32(_consts[66])))
	cr = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(f+V))) = a4 ^ (co ^ (cp ^ (cq ^ cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[67])))
	ct = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[67])))
	cu = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[69])))
	cv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[66])))
	r = aZ ^ (cs ^ (ct ^ (cu ^ cv)) ^ p)
	a5 = int32(uint32(r)>>(uint(g)%32)) & b
	cw = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[69])))
	a6 = int32(uint32(r)>>(uint(i)%32)) & b
	cx = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[67])))
	W = r & e << (uint(d) % 32)
	cy = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[68])))
	a7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(h)%32))&b)+uint32(_consts[66])))
	s = a4 ^ (cw ^ cx ^ cy ^ n) ^ a7
	a8 = int32(uint32(s)>>(uint(g)%32)) & b
	cz = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[66])))
	a9 = int32(uint32(s)>>(uint(i)%32)) & b
	cA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[69])))
	cB = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[69])))
	cC = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[67])))
	cD = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[68])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(h)%32))&b)+uint32(_consts[66])))
	ba = s & e << (uint(d) % 32)
	cF = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[69])))
	bb = cE ^ cF
	t = cB ^ (cC ^ cD) ^ o ^ bb
	X = int32(uint32(t)>>(uint(h)%32)) & b
	cG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[67])))
	Y = t & e << (uint(d) % 32)
	cH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[68])))
	cI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(f+28))) = cz ^ cA ^ cG ^ cH ^ cI
	bc = 24
	Z = int32(uint32(t)>>(uint(i)%32)) & b
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[68])))
	cK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[67])))
	aa = int32(uint32(t)>>(uint(g)%32)) & b
	bd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(f+bc))) = cJ ^ cK ^ bb ^ bd
	cL = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[66])))
	cM = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[69])))
	cN = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[66])))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[68])))
	cP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[67])))
	cQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[69])))
	cR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[66])))
	u = cN ^ (cO ^ (cP ^ (cQ ^ cR))) ^ q
	be = int32(uint32(u)>>(uint(h)%32)) & b
	cS = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[67])))
	bf = u & e << (uint(d) % 32)
	cT = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[68])))
	ab = int32(uint32(u)>>(uint(i)%32)) & b
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = cL ^ cM ^ cS ^ cT ^ cU
	ac = 16
	cV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[69])))
	cW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[69])))
	cX = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[68])))
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(f+ac))) = a7 ^ (cV ^ (cW ^ cX)) ^ bg
	cY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[69])))
	cZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[68])))
	c0 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[68])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[69])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[66])))
	v = bd ^ (bg ^ (c0 ^ (c1 ^ c2) ^ r))
	ad = int32(uint32(v)>>(uint(g)%32)) & b
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[69])))
	bh = int32(uint32(v)>>(uint(i)%32)) & b
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[67])))
	ae = v & e << (uint(d) % 32)
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[68])))
	af = int32(uint32(v)>>(uint(h)%32)) & b
	bi = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[66])))
	w = cZ ^ (c3 ^ c4 ^ c5) ^ t ^ bi
	bj = int32(uint32(w)>>(uint(i)%32)) & b
	c6 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[67])))
	ag = int32(uint32(w)>>(uint(g)%32)) & b
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[68])))
	bk = int32(uint32(w)>>(uint(h)%32)) & b
	c8 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[66])))
	bl = w & e << (uint(d) % 32)
	c9 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[69])))
	bm = c8 ^ c9
	x = cY ^ (c6 ^ c7) ^ u ^ bm
	bn = int32(uint32(x)>>(uint(g)%32)) & b
	da = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[67])))
	ah = int32(uint32(x)>>(uint(i)%32)) & b
	db = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[68])))
	dc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(f+40))) = da ^ db ^ dc ^ bm
	bo = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[68])))
	bp = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[69])))
	bq = x & e << (uint(d) % 32)
	dd = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[68])))
	de = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[66])))
	br = int32(uint32(x)>>(uint(h)%32)) & b
	df = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(f+44))) = bo ^ (bp ^ (dd ^ (de ^ df)))
	dg = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[66])))
	dh = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[66])))
	di = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[68])))
	dj = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[67])))
	dk = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[69])))
	dl = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[66])))
	y = dh ^ (di ^ (dj ^ (dk ^ dl))) ^ s
	dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(h)%32))&b)+uint32(_consts[67])))
	dn = *(*int32)(unsafe.Add(a, uint32(y&e<<(uint(d)%32))+uint32(_consts[68])))
	bs = int32(uint32(y)>>(uint(g)%32)) & b
	do = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[66])))
	bt = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(f+36))) = dg ^ dm ^ dn ^ do ^ bt
	dp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[69])))
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(i)%32))&b)+uint32(_consts[68])))
	dr = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[69])))
	ds = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(f+32))) = bi ^ (dp ^ (dq ^ (dr ^ ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[68])))
	du = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[67])))
	dv = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[66])))
	dw = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[67])))
	z = bo ^ (bp ^ (du ^ (dv ^ dw))) ^ x
	bu = int32(uint32(z)>>(uint(g)%32)) & b
	dx = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[69])))
	bv = int32(uint32(z)>>(uint(h)%32)) & b
	dy = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[66])))
	ai = z & e << (uint(d) % 32)
	dz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[68])))
	bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(i)%32))&b)+uint32(_consts[67])))
	A = dt ^ (dx ^ dy ^ dz) ^ v ^ bw
	aj = A & e << (uint(d) % 32)
	dA = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[69])))
	bx = int32(uint32(A)>>(uint(h)%32)) & b
	dB = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[66])))
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(i)%32))&b)+uint32(_consts[67])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(g)%32))&b)+uint32(_consts[68])))
	B = bt ^ (dA ^ dB ^ by ^ bz ^ w)
	bA = B & e << (uint(d) % 32)
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[66])))
	dC = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[66])))
	bC = int32(uint32(B)>>(uint(V)%32)) & e
	bD = *(*int32)(unsafe.Add(a, uint32(bC<<(uint(d)%32))+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(f+52))) = bB ^ dC ^ by ^ bz ^ bD
	dD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[69])))
	dE = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[68])))
	ak = int32(uint32(B)>>(uint(g)%32)) & b
	dF = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[69])))
	dG = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[67])))
	bE = int32(uint32(B)>>(uint(ac)%32)) & e
	bF = *(*int32)(unsafe.Add(a, uint32(bE<<(uint(d)%32))+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = dD ^ (dE ^ (dF ^ dG)) ^ bF
	dH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[66])))
	dI = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[67])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[68])))
	C = bF ^ (bD ^ (dH ^ (dI ^ dJ) ^ y))
	bG = int32(uint32(C)>>(uint(V)%32)) & e
	dK = *(*int32)(unsafe.Add(a, uint32(bG<<(uint(d)%32))+uint32(_consts[69])))
	dL = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[68])))
	bH = int32(uint32(C)>>(uint(ac)%32)) & e
	bI = bH << (uint(d) % 32)
	dM = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[68])))
	bJ = *(*int32)(unsafe.Add(a, uint32(C&e<<(uint(d)%32))+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(f+60))) = bw ^ (dK ^ dL ^ dM ^ bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[67])))
	dN = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[68])))
	dO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[67])))
	dP = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[66])))
	bL = int32(uint32(C) >> (uint(bc) % 32))
	dQ = *(*int32)(unsafe.Add(a, uint32(bL<<(uint(d)%32))+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(f+56))) = bK ^ (dN ^ (dO ^ (dP ^ dQ)))
	if f == c {
		f = f - -64
		aD = bK
		aE = C
		aF = B
		aG = A
		aH = z
		aI = bH
		aJ = bL
		aK = bG
		aL = bE
		aM = bC
		aN = bJ
		aO = bB
		goto c
	}
	l = c
	al = -128
d:
	H = al + an
	dR = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(H+128))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(H+136))) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(l - -64)))
	bM = 31
	am = 16
	*(*int32)(unsafe.Add(a, uint32(H+132))) = dT&bM ^ am
	dU = *(*int32)(unsafe.Add(a, uint32(l+68)))
	*(*int32)(unsafe.Add(a, uint32(H+140))) = dU&bM ^ am
	bN = al + am
	if bN != 0 {
		l = l + 8
		al = bN
		goto d
	}
	m.G0 = c + 192
	return 1
a:
	ao = 16
	if ao <= l2 {
		goto e
	}
	J = l2
f:
	ap = J & 3
	if 4 <= l2 {
		goto g
	}
	N = I
h:
	O = N + l1
	P = c + 128 + N<<2
	ar = ap
i:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	as = 1
	at = ar - as
	if at != 0 {
		O = O + as
		P = P + 4
		ar = at
		goto i
	}
j:
	au = base.B2i32(uint32(l2) < 11)
	goto b
e:
	J = ao
	goto f
g:
	k = c + 128
	K = I
k:
	D = K + l1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	aq = 4
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	*(*int32)(unsafe.Add(a, uint32(k+aq))) = bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(D+3))))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bS
	L = K + aq
	if J&28 != L {
		k = k + 16
		K = L
		goto k
	}
	if ap == 0 {
		goto j
	}
	N = L
	goto h
}
func Fn20057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, aX, d, aY, aZ, S, z, a0, T, a1, a2, a3, i, A, a4, B int32
	var a5, a6, a7, a8, c, a9, ba, U, bb, bc, bd, u, be, bf, bg, bh int32
	var bi, C, bj, bk, bl, D, bm, bn, V, bo, bp, bq, br, bs, W, bt int32
	var X, bu, Y, Z, o, bv, aa, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, b, ab, bN, ac, ad, E, ae, af int32
	var bO, ag, bP, bQ, bR, bS, bT, ah, p, bU, bV, bW, ai, bX, bY, bZ int32
	var b0, b1, b2, aj, b3, ak, b4, al, am, q, b5, an, ao, b6, b7, b8 int32
	var b9, F, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, G, H, ap int32
	var cB, cC, cD, cE, cF, cG, cH, cI, aq, cJ, I, J, ar, K, as, L int32
	var cK, at, cL, cM, au, av, e, cN, r, cO, cP, aw, cQ, cR, cS, cT int32
	var j, k, cU, cV, ax, ay, az, v, N, s, h, cW, cX, aA, cY, cZ int32
	var c0, aB, c1, l, n, c2, c3, c4, aC, aD, aE, aF, c5, aG, t, aH int32
	var O, w, x, aI, c6, aJ, aK, c7, c8, c9, aL, aM, aN, da, db, dc int32
	var aO, P, aP, aQ, Q, f, dd, de, df, dg, dh, di, dj, aR, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, g int32
	var aS, aT, aU, aV, aW, R int64
	_, _, _, _, _, _, _, _, _ = bk, bH, bJ, ce, cg, cv, cx, do, dq
	y = 0
	aX = m.G0
	d = aX - 80
	m.G0 = d
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = y
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if S == y {
		goto k
	}
	z = S
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if l1 != a0 {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a1
	a2 = Fn20047(m, l0, 8569520, d+48)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = a2
	g = 6
b:
	m.G0 = d + 80
	return g
k:
	i = 7
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A == 0 {
		g = i
		goto b
	}
	a4 = Fn27955(m, A)
	a = m.M
	B = a4 + 1
	aS = base.I64_extend_i32_u(B)
	if l0 != 0 {
		goto x
	}
	a7 = Fn19863(m, aS)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	c = a7
y:
	if c == 0 {
		g = i
		goto b
	}
	if B != 0 {
		goto z
	}
A:
	a9 = *(*int32)(unsafe.Add(a, _consts[70]))
	if a9 != 0 {
		goto B
	}
	bn = *(*int32)(unsafe.Add(a, _consts[71]))
	V = m.T0[bn].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if V != 0 {
		b = V
		goto h
	}
l:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if bp != 0 {
		goto g
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bq != 0 {
		goto g
	}
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < bs {
		goto C
	}
D:
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(W)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = bt + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if X == W {
		goto g
	}
	Fn19917(m, X, 8397341, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 7
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+168))
	if Z == 0 {
		goto g
	}
	o = Z
E:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 7
	bv = *(*int32)(unsafe.Add(a, uint32(o)+40))
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = bv + 1
	aa = *(*int32)(unsafe.Add(a, uint32(o)+168))
	if aa != 0 {
		o = aa
		goto E
	}
g:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(bw) <= uint32(c) {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(bx) <= uint32(c) {
		goto F
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(bz) {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	g = i
	goto b
w:
	T = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if T != 0 {
		z = T
		goto v
	}
	goto k
a:
	return 0
x:
	a5 = Fn19876(m, l0, aS)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	c = a5
	goto y
z:
	base.MemoryCopy(m, c, A, B)
	goto A
h:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if ad == ab {
		goto G
	}
	E = ac + 12
	ae = -1
H:
	af = ae + 1
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if ad != bO {
		E = E + 16
		ae = af
		goto H
	}
	ag = af
I:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = bP + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bR = *(*int32)(unsafe.Add(a, uint32(ac+ag<<4)))
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	*(*int32)(unsafe.Add(a, uint32(l0)+404)) = d - -64
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bS
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ah = b + 8
	p = m.T0[l3].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, bT, aY, aZ, ah, d+60)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if bV == 0 {
		goto J
	}
K:
	Fn19853(m, l0, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
L:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+404)) = bY
	switch p {
	case 0:
		goto M
	default:
	case 7:
		goto N
	}
d:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ao == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ao
	b8 = Fn20047(m, l0, 8580213, d+16)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = b8
	F = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if F == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, _consts[70]))
	if ca != 0 {
		goto P
	}
Q:
	ci = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[ci].(func(*base.Module, int32))(m, F)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
n:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ck) <= uint32(b) {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(cl) <= uint32(b) {
		goto R
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(cn) {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
	f = p
c:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(dd) <= uint32(c) {
		goto p
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(de) <= uint32(c) {
		goto S
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(dg) {
		goto p
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	g = f
	goto b
B:
	ba = *(*int32)(unsafe.Add(a, _consts[73]))
	U = m.T0[ba].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(bc) <= 27 {
		goto T
	}
U:
	aT = *(*int64)(unsafe.Add(a, _consts[75]))
	if aT <= 0 {
		goto i
	}
	aU = base.I64_extend_i32_s(U)
	aV = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	if aT-aU <= aV {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
i:
	bd = *(*int32)(unsafe.Add(a, _consts[71]))
	u = m.T0[bd].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if u == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, _consts[78]))
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[76]))
	C = bg + bi
	*(*int32)(unsafe.Add(a, _consts[76])) = C
	bj = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(bj) < uint32(C) {
		goto W
	}
X:
	bk = 25702052
	bl = *(*int32)(unsafe.Add(a, _consts[80]))
	D = bl + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = D
	bm = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(D) <= uint32(bm) {
		b = u
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = D
	b = u
	goto h
T:
	*(*int32)(unsafe.Add(a, _consts[74])) = 28
	goto U
V:
	*(*int32)(unsafe.Add(a, _consts[77])) = 1
	aW = *(*int64)(unsafe.Add(a, _consts[82]))
	if aW == 0 {
		goto i
	}
	if aV < aW-aU {
		goto i
	}
	goto l
W:
	*(*int32)(unsafe.Add(a, _consts[79])) = C
	goto X
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto D
m:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if bB != 0 {
		goto Y
	}
	bD = *(*int32)(unsafe.Add(a, _consts[70]))
	if bD != 0 {
		goto Z
	}
aa:
	bL = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[bL].(func(*base.Module, int32))(m, c)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	g = i
	goto b
F:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	g = i
	goto b
Y:
	Fn19856(m, l0, c)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	g = i
	goto b
Z:
	bE = *(*int32)(unsafe.Add(a, _consts[78]))
	bF = m.T0[bE].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = 25702016
	bI = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = bI - bF
	bJ = 25702052
	bK = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = bK - 1
	goto aa
G:
	ag = -32768
	goto I
J:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ai = bW - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ai
	if ai != 0 {
		goto L
	}
	goto K
q:
	dk = *(*int32)(unsafe.Add(a, _consts[70]))
	if dk != 0 {
		goto ab
	}
ac:
	ds = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[ds].(func(*base.Module, int32))(m, c)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	g = aR
	goto b
M:
	G = *(*int32)(unsafe.Add(a, uint32(ah)))
	if G == 0 {
		goto ad
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	cB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cD + ap
	cE = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if cE == H {
		goto ae
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cI
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b
	aq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if aq <= 0 {
		f = H
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 0
	J = cJ
	ar = aq
	K = y
af:
	as = I * 12
	L = J + as
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(L)+10)))
	if cK&4 != 0 {
		goto ag
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	au = int32(uint32(cM) >> 4)
	if au == 0 {
		goto ah
	}
	av = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[83])))
	if av == 0 {
		goto j
	}
	e = av
r:
	cN = Fn27955(m, e)
	a = m.M
	r = cN & 1073741823
	if r == 0 {
		goto j
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cO&223 != 72 {
		goto ai
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cP&223 != 73 {
		goto aj
	}
	aw = 100
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cQ&223 != 68 {
		j = aw
		k = e + 2
		goto e
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if cR&223 != 68 {
		j = aw
		k = e + 3
		goto e
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cS&223 != 69 {
		goto ak
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if cT&223 == 78 {
		goto al
	}
	j = 110
	k = e + 5
e:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[84]))))
	if cV != j {
		goto am
	}
al:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	ay = 32
	if ax|ay == ay {
		t = 0
		aH = ax
		O = e
		goto s
	}
am:
	if r == 1 {
		goto j
	}
	az = 1
	v = 0
	N = az
an:
	s = e + N
	h = e + v
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if cW&223 != 72 {
		goto ao
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if cX&223 != 73 {
		goto ap
	}
	aA = 100
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	if cY&223 != 68 {
		goto aq
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if cZ&223 != 68 {
		goto ar
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	if c0&223 != 69 {
		goto as
	}
	aB = h + 6
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if c1&223 == 78 {
		goto at
	}
	l = 110
	n = aB
f:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[84]))))
	if l != c3 {
		goto t
	}
at:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if c4 != 32 {
		goto t
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	aD = 32
	if aC|aD == aD {
		goto au
	}
t:
	aE = 1
	aF = v + aE
	if r-az != aF {
		v = aF
		N = N + aE
		goto an
	}
j:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c5 | K
	aO = J
	P = ar
	aP = K
av:
	aQ = I + 1
	if aQ < base.I32_extend16_s(P) {
		I = aQ
		J = aO
		ar = P
		K = aP
		goto af
	}
	Q = 0
	if l0 == Q {
		aR = Q
		goto q
	}
	f = Q
	goto c
N:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if bZ != 0 {
		goto d
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if b0 != 0 {
		goto d
	}
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(b1)
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < b2 {
		goto aw
	}
ax:
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(aj)
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = b3 + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if ak == aj {
		goto d
	}
	Fn19917(m, ak, 8397341, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 7
	am = *(*int32)(unsafe.Add(a, uint32(al)+168))
	if am == 0 {
		goto d
	}
	q = am
ay:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 7
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+40))
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = b5 + 1
	an = *(*int32)(unsafe.Add(a, uint32(q)+168))
	if an != 0 {
		q = an
		goto ay
	}
	goto d
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto ax
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	b6 = Fn20047(m, l0, 8575788, d)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = b6
	goto n
P:
	cb = *(*int32)(unsafe.Add(a, _consts[78]))
	cc = m.T0[cb].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = 25702016
	cf = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = cf - cc
	cg = 25702052
	ch = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = ch - 1
	goto Q
o:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if cp != 0 {
		goto az
	}
	cr = *(*int32)(unsafe.Add(a, _consts[70]))
	if cr != 0 {
		goto aA
	}
aB:
	cz = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[cz].(func(*base.Module, int32))(m, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	f = p
	goto c
R:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	f = p
	goto c
az:
	Fn19856(m, l0, b)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	f = p
	goto c
aA:
	cs = *(*int32)(unsafe.Add(a, _consts[78]))
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = 25702016
	cw = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = cw - ct
	cx = 25702052
	cy = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = cy - 1
	goto aB
ad:
	f = 0
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	cF = Fn20047(m, l0, 8577219, d+32)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = cF
	Fn19954(m, b)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	f = 1
	goto c
s:
	if aH != 0 {
		goto aC
	}
	w = 6
aD:
	if uint32(t+w) <= uint32(r) {
		goto aE
	}
aF:
	if t == 0 {
		goto u
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if c7 != 0 {
		goto u
	}
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(O-1))) = uint8(c8)
u:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aL = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c9 | aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = aM + as
	da = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+10)))
	db = da | aL
	*(*uint16)(unsafe.Add(a, uint32(aN)+10)) = uint16(db)
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+34)))
	aO = aM
	P = dc
	aP = 1024
	goto av
au:
	aG = v + 1
	t = aG
	aH = aC
	O = aG + e
	goto s
ag:
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	cL = Fn27955(m, at)
	a = m.M
	e = cL + at + 1
	goto r
ah:
	e = 9355702
	goto r
ai:
	j = 104
	k = e
	goto e
aj:
	j = 105
	k = e + 1
	goto e
ak:
	j = 101
	k = e + 4
	goto e
ao:
	l = 104
	n = s
	goto f
ap:
	l = 105
	n = s + 1
	goto f
aq:
	l = aA
	n = s + 2
	goto f
ar:
	l = aA
	n = s + 3
	goto f
as:
	l = 101
	n = s + 4
	goto f
aC:
	w = 7
	goto aD
aE:
	x = e + t
	aI = r - t + 1
aG:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(x+w))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(c6)
	aJ = 1
	aK = aI - aJ
	if w != aK {
		x = x + aJ
		aI = aK
		goto aG
	}
	goto aF
p:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if di == 0 {
		aR = f
		goto q
	}
	Fn19856(m, l0, c)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	g = f
	goto b
S:
	df = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	g = f
	goto b
ab:
	dl = *(*int32)(unsafe.Add(a, _consts[78]))
	dm = m.T0[dl].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = 25702016
	dp = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = dp - dm
	dq = 25702052
	dr = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = dr - 1
	goto ac
}
func Fn20077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dX, b, bz, am, bA, z, d, an, D, A, bB, bC, bD, bE, bF, bG int32
	var ao, bH, E, F, aJ, aK, bI, aL, aM, j, G, e, q, aN, H, bJ int32
	var bK, bL, bM, bN, bO, ap, bP, bQ, I, aO, bR, bS, bT, r, s, bU int32
	var aq, aP, bV, bW, bX, bY, bZ, b0, aQ, b1, J, K, b2, b3, dY, b4 int32
	var aR, aS, b5, aT, b6, dZ, L, b7, b8, d0, b9, d1, N, aU, ca, cb int32
	var cc, aV, cd, ar, ce, cf, d2, cg, aW, ch, aX, ci, t, d3, as, O int32
	var P, cj, ck, cl, cm, cn, co, aY, cp, Q, R, aZ, a0, cq, u, S int32
	var cr, d4, d5, T, a1, cs, ct, cu, cv, cw, cx, at, cy, k, U, a2 int32
	var a3, a4, l, n, o, au, a5, av, a6, cz, cA, cB, cC, cD, cE, a7 int32
	var cF, V, W, a8, a9, cG, aw, v, X, ba, cH, cI, cJ, cK, cL, cM int32
	var ax, cN, Y, Z, bb, bc, ay, bd, az, B, aa, be, cO, cP, cQ, cR int32
	var cS, cT, aA, cU, ab, ac, bf, cV, cW, cX, cY, cZ, c0, bg, c1, c2 int32
	var ad, bh, c3, c4, c5, aB, ae, c6, d6, d7, bi, aC, af, ag, ah, c7 int32
	var bj, c8, c9, da, db, dc, dd, aD, de, df, ai, bk, dg, dh, di, f int32
	var g, h, i, w, x, aE, C, aj, dj, aF, dk, dl, dm, dn, do, dp int32
	var bl, dq, dr, ak, bm, ds, dt, du, dv, dw, dx, dy, dz, bn, bo, bp int32
	var aG, bq, dA, dB, dC, dD, dE, dF, br, dG, dH, al, bs, dI, dJ, dK int32
	var d8, d9, ea, dL, dM, eb, y, dN, ec, p, bt, ed, ee, bu, bv, dO int32
	var ef, dP, dQ, dR, bw, bx, eg, by, dS, aH, dT, eh, dU, dV, dW, c int32
	var aI int64
	dX = m.G0
	b = dX - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	z = l0
	d = l1
	an = 0
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	A = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	if base.I32_extend8_s(D) < 0 {
		goto q
	}
	aK = D
	bI = A
r:
	if aK == 0 {
		goto s
	}
	aL = aK
	aM = bI
t:
	if aL == bz {
		goto u
	}
	j = aM
	G = aL
i:
	if l3 == G {
		goto v
	}
	l = j
	n = G
	o = an
f:
	au = d + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 192 <= uint32(a5) {
		goto w
	}
	aB = au
	ae = a5
x:
	if ae == n {
		z = l
		d = aB
		an = o
		goto e
	}
	if bA == 0 {
		goto m
	}
	if 127 < uint32(ae|n) {
		goto m
	}
	c6 = 255
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(n&c6)+uint32(_consts[84]))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae&c6)+uint32(_consts[84]))))
	if d6 == d7 {
		z = l
		d = aB
		an = o
		goto e
	}
m:
	bi = 1
	if n != am {
		c = bi
		goto a
	}
	if ae == 0 {
		c = bi
		goto a
	}
	if l != o {
		z = l
		d = aB
		an = o
		goto e
	}
	c = bi
a:
	m.G0 = b + 16
	return c
y:
	if bA != 0 {
		goto z
	}
	dL = 0
	dM = t
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(dL)
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(dM)
	eb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = e
B:
	dN = b + 9
	ec = m.G0
	p = ec - 32
	m.G0 = p
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if bt != 0 {
		goto C
	}
D:
	ee = Fn27947(m, y, base.I32_extend8_s(bt))
	a = m.M
	aH = ee
j:
	m.G0 = p + 32
	dT = aH - y + y
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if eh == 0 {
		goto E
	}
	dU = 1
	dV = dT + dU
	dW = Fn20077(m, eb, dV, l2, l3)
	a = m.M
	if dW == dU {
		y = dV
		goto B
	}
	c = dW
	goto a
F:
	c = 1
	goto a
g:
	goto F
b:
	w = f
	x = g
	aE = 0
	C = h
n:
	if x != 45 {
		goto G
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aj == 93 {
		goto h
	}
	if aE == 0 {
		goto h
	}
	if aj == 0 {
		goto h
	}
	dj = 1
	aF = w + dj
	if 192 <= uint32(aj) {
		goto H
	}
	dv = aF
	dw = aj
I:
	if uint32(v) <= uint32(dw) {
		goto J
	}
	dx = C
K:
	if uint32(v) < uint32(aE) {
		goto L
	}
	dy = dx
M:
	bn = dv
	bo = 0
	bp = dy
N:
	aG = bn + 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if uint32(bq) < 192 {
		w = aG
		x = bq
		aE = bo
		C = bp
		goto n
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[85]))))
	dB = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	if dB <= -65 {
		goto O
	}
	dH = aG
	al = dA
P:
	bs = 65533
	if al&-2048 == 55296 {
		goto Q
	}
	dI = al
R:
	if uint32(al) < 128 {
		goto S
	}
	dJ = dI
T:
	if al&-2 == 65534 {
		goto U
	}
	dK = dJ
V:
	w = dH
	x = dK
	aE = bo
	C = bp
	goto n
k:
	if aC != 93 {
		goto W
	}
	ah = af + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	c7 = base.B2i32(v == 93)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if uint32(bj) < 192 {
		f = ah
		g = bj
		h = c7
		i = ag
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[85]))))
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if c9 <= -65 {
		goto X
	}
	df = ah
	ai = c8
Y:
	bk = 65533
	if ai&-2048 == 55296 {
		goto Z
	}
	dg = ai
aa:
	if uint32(ai) < 128 {
		goto ab
	}
	dh = dg
ac:
	if ai&-2 == 65534 {
		goto ad
	}
	di = dh
ae:
	f = df
	g = di
	h = c7
	i = ag
	goto b
w:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[85]))))
	cW = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if -65 < cW {
		goto af
	}
	cX = au
	cY = cV
	cZ = cW
ag:
	c0 = cZ&63 | cY<<6
	bg = cX + 1
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	if c1 < -64 {
		cX = bg
		cY = c0
		cZ = c1
		goto ag
	}
	c2 = bg
	ad = c0
ah:
	bh = 65533
	if ad&-2048 == 55296 {
		goto ai
	}
	c3 = ad
aj:
	if uint32(ad) < 128 {
		goto ak
	}
	c4 = c3
al:
	if ad&-2 == 65534 {
		goto am
	}
	c5 = c4
an:
	aB = c2
	ae = c5
	goto x
ao:
	av = d + 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(a6) < 192 {
		goto ap
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[85]))))
	cA = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	if -65 < cA {
		goto aq
	}
	cB = cz
	cC = av
	cD = cA
ar:
	cE = cD&63 | cB<<6
	a7 = cC + 1
	cF = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	if cF < -64 {
		cB = cE
		cC = a7
		cD = cF
		goto ar
	}
	V = cE
	W = a7
as:
	a8 = 65533
	if V&-2 == 65534 {
		aw = W
		v = a8
		goto l
	}
	if uint32(V) < 128 {
		aw = W
		v = a8
		goto l
	}
	if V&-2048 == 55296 {
		aw = W
		v = a8
		goto l
	}
	a9 = V
	cG = W
at:
	if a9 == 0 {
		goto g
	}
	aw = cG
	v = a9
l:
	X = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 192 <= uint32(ba) {
		goto au
	}
	ay = X
	bd = ba
av:
	az = 0
	if bd != 94 {
		goto aw
	}
	B = 1
	aa = ay + B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if uint32(be) < 192 {
		aC = be
		af = aa
		ag = B
		goto k
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[85]))))
	cP = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if cP <= -65 {
		goto ax
	}
	ab = cO
	ac = aa
ay:
	bf = 65533
	if ab&-2 == 65534 {
		goto az
	}
	if uint32(ab) < 128 {
		goto aA
	}
	if ab&-2048 != 55296 {
		aC = ab
		af = ac
		ag = B
		goto k
	}
	f = ac
	g = bf
	h = az
	i = B
	goto b
v:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if d5 != 0 {
		goto ao
	}
	T = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 192 <= uint32(a1) {
		goto aB
	}
	a3 = T
	a4 = a1
aC:
	if a4 == 0 {
		goto g
	}
	l = a3
	n = a4
	o = a3
	goto f
s:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c = base.B2i32(d4 != 0)
	goto a
u:
	e = d
	q = aM
c:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	H = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	if uint32(aN) < 192 {
		goto aD
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[85]))))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if bK <= -65 {
		goto aE
	}
	bQ = H
	I = bJ
aF:
	aO = 65533
	if I&-2048 == 55296 {
		goto aG
	}
	bR = I
aH:
	if uint32(I) < 128 {
		goto aI
	}
	bS = bR
aJ:
	if I&-2 == 65534 {
		goto aK
	}
	bT = bS
aL:
	r = bT
	s = bQ
aM:
	bU = 0
	if base.B2i32(base.B2i32(am != 0)&base.B2i32(r == am) == bU)&base.B2i32(r != bz) == bU {
		goto aN
	}
	if r == 0 {
		goto aO
	}
	if l3 != r {
		t = r
		goto o
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if dY != 0 {
		goto aP
	}
	aR = b + 12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	b5 = aS + 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = b5
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if 192 <= uint32(aT) {
		goto aQ
	}
	aV = aT
aR:
	if aV != 0 {
		t = aV
		goto o
	}
	c = 2
	goto a
q:
	if uint32(D) < 192 {
		aL = D
		aM = A
		goto t
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[85]))))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if bC <= -65 {
		goto aS
	}
	E = bB
	F = A
aT:
	aJ = 65533
	if E&-2 == 65534 {
		j = F
		G = aJ
		goto i
	}
	if uint32(E) < 128 {
		j = F
		G = aJ
		goto i
	}
	if E&-2048 == 55296 {
		j = F
		G = aJ
		goto i
	}
	aK = E
	bI = F
	goto r
aS:
	bD = bC
	bE = bB
	bF = A
aU:
	bG = bD&63 | bE<<6
	ao = bF + 1
	bH = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	if bH < -64 {
		bD = bH
		bE = bG
		bF = ao
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	E = bG
	F = ao
	goto aT
aD:
	r = aN
	s = H
	goto aM
aE:
	bL = H
	bM = bJ
	bN = bK
aV:
	bO = bN&63 | bM<<6
	ap = bL + 1
	bP = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if bP < -64 {
		bL = ap
		bM = bO
		bN = bP
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	bQ = ap
	I = bO
	goto aF
aG:
	bR = aO
	goto aH
aI:
	bS = aO
	goto aJ
aK:
	bT = aO
	goto aL
aN:
	if r != am {
		q = s
		goto c
	}
	aq = e + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(aP) < 192 {
		goto aW
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[85]))))
	bW = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if -65 < bW {
		goto aX
	}
	bX = bV
	bY = aq
	bZ = bW
aY:
	b0 = bZ&63 | bX<<6
	aQ = bY + 1
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	if b1 < -64 {
		bX = b0
		bY = aQ
		bZ = b1
		goto aY
	}
	J = b0
	K = aQ
aZ:
	if J&-2 == 65534 {
		e = K
		q = s
		goto c
	}
	if uint32(J) < 128 {
		e = K
		q = s
		goto c
	}
	if J&-2048 == 55296 {
		e = K
		q = s
		goto c
	}
	b2 = J
	b3 = K
a0:
	if b2 != 0 {
		e = b3
		q = s
		goto c
	}
	c = 2
	goto a
aW:
	b2 = aP
	b3 = aq
	goto a0
aX:
	J = bV
	K = aq
	goto aZ
aO:
	c = 0
	goto a
o:
	if uint32(t) < 128 {
		goto y
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = e
p:
	O = as + 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if 0 <= base.I32_extend8_s(P) {
		goto a1
	}
	if uint32(P) < 192 {
		goto a2
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[85]))))
	ck = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if -65 < ck {
		goto a3
	}
	cl = cj
	cm = O
	cn = ck
a4:
	co = cn&63 | cl<<6
	aY = cm + 1
	cp = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if cp < -64 {
		cl = co
		cm = aY
		cn = cp
		goto a4
	}
	Q = co
	R = aY
a5:
	aZ = 65533
	if Q&-2 == 65534 {
		u = R
		S = aZ
		goto d
	}
	if uint32(Q) < 128 {
		u = R
		S = aZ
		goto d
	}
	if Q&-2048 == 55296 {
		u = R
		S = aZ
		goto d
	}
	a0 = Q
	cq = R
a6:
	if a0 != 0 {
		u = cq
		S = a0
		goto d
	}
	c = 2
	goto a
a7:
	cd = b4
	ar = e
a8:
	ce = Fn20077(m, s-1, ar, l2, l3)
	a = m.M
	if ce != 1 {
		c = ce
		goto a
	}
	if uint32(cd&255) < 192 {
		goto a9
	}
	cg = ar
ba:
	aW = cg + 1
	ch = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	if ch < -64 {
		cg = aW
		goto ba
	}
	aX = ch
	ci = aW
bb:
	if aX&255 != 0 {
		cd = aX
		ar = ci
		goto a8
	}
	c = 2
	goto a
aP:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if b4 != 0 {
		goto a7
	}
	c = 2
	goto a
aQ:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[85]))))
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(b5))))
	if dZ <= -65 {
		goto bc
	}
	N = b6
bd:
	aU = 65533
	if N&-2048 == 55296 {
		goto be
	}
	ca = N
bf:
	if uint32(N) < 128 {
		goto bg
	}
	cb = ca
bh:
	if N&-2 == 65534 {
		goto bi
	}
	cc = cb
bj:
	aV = cc
	goto aR
bc:
	L = aS + 2
	b7 = b6
bk:
	*(*int32)(unsafe.Add(a, uint32(aR))) = L
	b8 = 1
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(L-b8))))
	b9 = d0&63 | b7<<6
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if d1 < -64 {
		L = L + b8
		b7 = b9
		goto bk
	}
	N = b9
	goto bd
be:
	ca = aU
	goto bf
bg:
	cb = aU
	goto bh
bi:
	cc = aU
	goto bj
a9:
	cf = ar + 1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	aX = d2
	ci = cf
	goto bb
bl:
	c = cr
	goto a
d:
	if t != S {
		as = u
		goto p
	}
	cr = Fn20077(m, d3, u, l2, l3)
	a = m.M
	if cr == 1 {
		as = u
		goto p
	}
	goto bl
a1:
	a0 = P
	cq = O
	goto a6
a2:
	u = O
	S = P
	goto d
a3:
	Q = cj
	R = O
	goto a5
aB:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[85]))))
	ct = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if ct <= -65 {
		goto bm
	}
	k = T
	U = cs
bn:
	a2 = 65533
	if U&-2 == 65534 {
		goto bo
	}
	if uint32(U) < 128 {
		goto bp
	}
	if U&-2048 == 55296 {
		l = k
		n = a2
		o = k
		goto f
	}
	a3 = k
	a4 = U
	goto aC
bm:
	cu = T
	cv = cs
	cw = ct
bq:
	cx = cw&63 | cv<<6
	at = cu + 1
	cy = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	if cy < -64 {
		cu = at
		cv = cx
		cw = cy
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at
	k = at
	U = cx
	goto bn
bo:
	l = k
	n = a2
	o = k
	goto f
bp:
	l = k
	n = a2
	o = k
	goto f
ap:
	a9 = a6
	cG = av
	goto at
aq:
	V = cz
	W = av
	goto as
au:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[85]))))
	cI = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if cI <= -65 {
		goto br
	}
	Y = X
	Z = cH
bs:
	bb = 0
	bc = 65533
	if Z&-2 == 65534 {
		goto bt
	}
	if uint32(Z) < 128 {
		goto bu
	}
	if Z&-2048 == 55296 {
		f = Y
		g = bc
		h = 0
		i = bb
		goto b
	}
	ay = Y
	bd = Z
	goto av
br:
	cJ = X
	cK = cI
	cL = cH
bv:
	cM = cK&63 | cL<<6
	ax = cJ + 1
	cN = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	if cN < -64 {
		cJ = ax
		cK = cN
		cL = cM
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	Y = ax
	Z = cM
	goto bs
bt:
	f = Y
	g = bc
	h = 0
	i = bb
	goto b
bu:
	f = Y
	g = bc
	h = 0
	i = bb
	goto b
aw:
	aC = bd
	af = ay
	ag = 0
	goto k
ax:
	cQ = cP
	cR = cO
	cS = aa
bw:
	cT = cQ&63 | cR<<6
	aA = cS + 1
	cU = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	if cU < -64 {
		cQ = cU
		cR = cT
		cS = aA
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	ab = cT
	ac = aA
	goto ay
az:
	f = ac
	g = bf
	h = az
	i = B
	goto b
aA:
	f = ac
	g = bf
	h = az
	i = B
	goto b
af:
	c2 = au
	ad = cV
	goto ah
ai:
	c3 = bh
	goto aj
ak:
	c4 = bh
	goto al
am:
	c5 = bh
	goto an
W:
	f = af
	g = aC
	h = az
	i = ag
	goto b
X:
	da = ah
	db = c8
	dc = c9
bx:
	dd = dc&63 | db<<6
	aD = da + 1
	de = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	if de < -64 {
		da = aD
		db = dd
		dc = de
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	df = aD
	ai = dd
	goto Y
Z:
	dg = bk
	goto aa
ab:
	dh = bk
	goto ac
ad:
	di = bk
	goto ae
h:
	if x == v {
		goto by
	}
	dz = C
bz:
	bn = w
	bo = x
	bp = dz
	goto N
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	if C != i {
		z = w
		d = aw
		goto e
	}
	goto g
G:
	if x == 0 {
		goto g
	}
	if x == 93 {
		goto bA
	}
	goto h
H:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[85]))))
	dl = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	if dl <= -65 {
		goto bB
	}
	dr = aF
	ak = dk
bC:
	bm = 65533
	if ak&-2048 == 55296 {
		goto bD
	}
	ds = ak
bE:
	if uint32(ak) < 128 {
		goto bF
	}
	dt = ds
bG:
	if ak&-2 == 65534 {
		goto bH
	}
	du = dt
bI:
	dv = dr
	dw = du
	goto I
bB:
	dm = aF
	dn = dk
	do = dl
bJ:
	dp = do&63 | dn<<6
	bl = dm + 1
	dq = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	if dq < -64 {
		dm = bl
		dn = dp
		do = dq
		goto bJ
	}
	dr = bl
	ak = dp
	goto bC
bD:
	ds = bm
	goto bE
bF:
	dt = bm
	goto bG
bH:
	du = bm
	goto bI
J:
	dx = dj
	goto K
L:
	dy = C
	goto M
by:
	dz = 1
	goto bz
O:
	dC = aG
	dD = dA
	dE = dB
bK:
	dF = dE&63 | dD<<6
	br = dC + 1
	dG = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	if dG < -64 {
		dC = br
		dD = dF
		dE = dG
		goto bK
	}
	dH = br
	al = dF
	goto P
Q:
	dI = bs
	goto R
S:
	dJ = bs
	goto T
U:
	dK = bs
	goto V
z:
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(d8)
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[84]))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[86]))))
	dL = d9
	dM = (ea ^ -1 | -33) & t
	goto A
bL:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(p))) = aI
	bu = b + 10
	bv = bt
bM:
	dO = p + int32(uint32(bv)>>3)&28
	ef = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(dO))) = int32(int64(ef) | int64(dP<<(uint(bv)%32)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if dQ != 0 {
		bu = bu + dP
		bv = dQ
		goto bM
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if dR == 0 {
		aH = y
		goto j
	}
	bw = y
	bx = dR
bN:
	eg = *(*int32)(unsafe.Add(a, uint32(p+int32(uint32(bx)>>3)&28)))
	if int32(uint32(eg)>>(uint(bx)%32))&1 != 0 {
		aH = bw
		goto j
	}
	by = bw + 1
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if dS != 0 {
		bw = by
		bx = dS
		goto bN
	}
	aH = by
	goto j
C:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+1)))
	if ed != 0 {
		goto bL
	}
	goto D
E:
	c = 2
	goto a
}
func Fn20191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, cD, b, cE, cF, aE, u, cG, cH, aF, cI, aG, cJ, cK, cL, cM int32
	var cN, aH, cO, cP, aI, cQ, cR, aJ, cS, cT, cU, cV, aK, cW, aL, cX int32
	var cY, aM, cZ, c0, c1, c2, aN, aO, aP, c3, c4, c5, aQ, aR, aS, c6 int32
	var aT, c7, c8, aU, c9, aV, da, db, aW, dc, aX, aY, dd, de, aZ, df int32
	var a0, dg, dh, di, dj, a1, dk, dl, a2, dm, l, a3, a4, P, a5, Q int32
	var a6, a7, a8, a9, v, ba, R, S, bb, bc, q, T, U, bd, be, w int32
	var bf, V, dn, W, do, bg, bh, bi, bj, dp, X, bk, dq, Y, bl, Z int32
	var bm, bn, dr, bo, ds, dt, c, du, dv, bp, bq, br, bs, aa, ab, x int32
	var y, g, bt, dw, dx, bu, dy, dz, ac, ad, bv, dA, ae, bw, z, bx int32
	var by, af, ag, A, bz, dB, dC, bA, dD, r, ah, bB, bC, bD, bE, bF int32
	var dE, bG, ai, bH, bI, B, aj, dF, dG, bJ, bK, bL, dH, ak, bM, dI int32
	var al, bN, am, bO, o, dJ, bP, dK, bQ, dL, dM, an, ao, ap, s, C int32
	var t, aq, dN, D, bR, ar, E, as, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, F, G, dY, bS, bT, dZ, bU, d0, d1, bV, bW, d2, bX, bY int32
	var d3, bZ, b0, d4, d5, e, f, d6, b1, d7, d8, d9, ea, n, b2, eb int32
	var ec, b3, ed, ee, b4, ef, b5, b6, eg, b7, eh, ei, ej, ek, el, b8 int32
	var em, en, b9, eo, ep, ca, eq, er, es, et, eu, cb, ev, ew, cc, ex int32
	var ey, cd, ez, eA, eB, eC, eD, ce, eE, eF, at, eG, cf, eH, cg, eI int32
	var eJ, eK, eL, H, eM, eN, eO, eP, d, eQ, ch, eR, eS, eT, eU, au int32
	var av, I, eV, eW, ci, eX, eY, eZ, e0, cj, e1, h, i, j, e2, aw int32
	var e3, e4, k, ax, ck, cl, cm, e5, cn, J, ay, co, cp, az, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, aA, aB, cq, fi, cr, fj int32
	var fk, fl, fm, fn, cs, ct, cu, cv, fo, K, L int32
	var p, fp, fq, fr, aC, cw, cx, N, cy, cz, cA, aD, cB, fs, ft, cC int64
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int64
	_, _, _, _, _, _, _, _, _, _, _, _ = cU, dS, dU, ej, es, eB, eK, eT, eZ, fa, fc, fl
	O = 0
	cD = m.G0
	b = cD - 112
	m.G0 = b
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O < cE {
		goto x
	}
y:
	u = Fn20188(m, l0, 0, b+48)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if u != 0 {
		goto z
	}
A:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cI == 0 {
		goto B
	}
	aG = u
C:
	cJ = Fn20193(m, l0, l1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		cj = aG
		goto l
	}
B:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if cL != 0 {
		goto m
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+46)))
	if cM&2 == 0 {
		goto m
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if cN != 0 {
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aH)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+56))
	aI = m.T0[cP].(func(*base.Module, int32, int32, int32, int32) int32)(m, aH, 0, 1, 6)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if aI != 0 {
		h = l0
		i = aI
		j = b
		goto c
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if cR != 0 {
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+56))
	cU = m.T0[cT].(func(*base.Module, int32, int32, int32, int32) int32)(m, aJ, 0, 1, 5)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	h = l0
	i = 264
	j = b
c:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+50)))
	if e2 == 0 {
		K = i
		L = j
		goto f
	}
	if i == 0 {
		goto F
	}
	k = h
	ax = i
	ck = j
	cl = h + 50
G:
	cm = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if 0 < cm {
		goto H
	}
I:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	if fi != 2 {
		goto J
	}
K:
	fn = 0
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(fn)
	if ax == 522 {
		goto L
	}
	cs = ax
M:
	ct = k
	cu = ck
	cv = cs
N:
	fo = 0
	*(*uint8)(unsafe.Add(a, uint32(ct)+43)) = uint8(fo)
	K = cv
	L = cu
f:
	m.G0 = L + 112
	return K
F:
	ct = h
	cu = j
	cv = 0
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 70265
	*(*int32)(unsafe.Add(a, uint32(b))) = 8831612
	aw = 14
	Fn19851(m, aw, 9005116, b)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if e4 == 0 {
		K = aw
		L = b
		goto f
	}
	k = l0
	ax = aw
	ck = b
	cl = l0 + 50
	goto G
l:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e1 != 3007000 {
		goto O
	}
	h = l0
	i = cj
	j = b
	goto c
x:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	if aE != 0 {
		aG = O
		goto C
	}
	goto y
a:
	return 0
z:
	if u != 1288 {
		K = u
		L = b
		goto f
	}
	cH = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+43)) = uint8(cH)
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+50)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l1))) = aF
	goto A
m:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if aK == 0 {
		goto P
	}
Q:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 0 < c1 {
		goto R
	}
S:
	aO = 0
	aP = Fn20188(m, l0, aO, b+48)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if aP != 0 {
		av = aO
		I = aP
		goto n
	}
T:
	c4 = Fn20193(m, l0, l1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 0 {
		goto U
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	aR = 2 - aQ
	aS = aQ + 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if c6 == 0 {
		goto V
	}
W:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = p
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	da = *(*int32)(unsafe.Add(a, uint32(aV)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+24))
	aW = m.T0[db].(func(*base.Module, int32, int32) int32)(m, aV, b+104)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if aW != 0 {
		d = aW
		goto b
	}
	aX = 0
	fp = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if fp < 33 {
		F = aX
		G = O
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aY)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	aZ = m.T0[de].(func(*base.Module, int32, int32, int32, int64) int32)(m, aY, b - -64, 32, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if aZ != 0 {
		d = aZ
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if a0&254|(dg<<16|dh<<24|di<<8) != 931071618 {
		goto d
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	a1 = dj << 8
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	a2 = dk<<16 | dl<<24
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	l = a1 | (a2 | dm)
	if l&(l-1) != 0 {
		goto d
	}
	if uint32(l-65537) < 4294902271 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l
	fq = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = fq
	a3 = 1
	a4 = a0 & a3
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(a4)
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a5 = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = int32(uint32((P^base.I32_rotr(P, int32(16)))&-16711936)>>(uint(a5)%32)) ^ base.I32_rotr(P, a5)
	Q = b - -64
	a6 = 0
	a7 = l0 + 76
	a8 = 0
	a9 = Q + 24
	if a4^a3 == 0 {
		goto X
	}
	w = Q
	bf = a8
	V = a6
Y:
	dn = *(*int32)(unsafe.Add(a, uint32(w)))
	W = dn + (bf + V)
	do = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bg = W + (do + V)
	bh = w + 8
	if uint32(bh) < uint32(a9) {
		w = bh
		bf = W
		V = bg
		goto Y
	}
	bi = W
	bj = bg
Z:
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(a7))) = bi
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = 8
	if dp != int32(uint32((X^base.I32_rotr(X, int32(16)))&-16711936)>>(uint(bk)%32))^base.I32_rotr(X, bk) {
		goto d
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bl = 8
	if dq != int32(uint32((Y^base.I32_rotr(Y, int32(16)))&-16711936)>>(uint(bl)%32))^base.I32_rotr(Y, bl) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bm = 8
	if int32(uint32((Z^base.I32_rotr(Z, int32(16)))&-16711936)>>(uint(bm)%32))^base.I32_rotr(Z, bm) != 3007000 {
		goto aa
	}
	bo = 7
	ds = Fn19861(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds != 0 {
		d = bo
		goto b
	}
	c = Fn19863(m, base.I64_extend_i32_u(l+32792))
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if c == 0 {
		d = bo
		goto b
	}
	dv = int32(uint32(a2)>>16) | a1
	bp = 24
	bq = c + bp
	br = bq + l
	fr = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bs = l + bp
	aC = base.I64_extend_i32_u(bs)
	cw = base.I64_div_s(fr-32, aC)
	cx = cw & 4294967295
	aa = base.I32_wrap_i64(cw)
	ab = 0
	x = ab
	y = ab
	g = ab
	N = 4062
ab:
	bt = b + 60
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g < dw {
		goto ac
	}
ad:
	dy = Fn20188(m, l0, g, bt)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ac = dy
ae:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		ar = x
		E = ac
		as = y
		goto p
	}
	bv = g << 2
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(bv+dA))) = br
	ae = 1
	bw = g << 12
	if g != 0 {
		goto af
	}
	z = ae
ag:
	bx = bw | 4062
	if uint32(bx) < uint32(aa) {
		goto ah
	}
	by = aa
ai:
	if uint32(by) < uint32(z) {
		s = x
		C = ac
		t = y
		aq = ae
		goto q
	}
	if uint64(N) < uint64(cx) {
		goto aj
	}
	cy = cx
ak:
	cz = base.I64_extend_i32_u(z)
	cA = 1
	af = x
	ag = y
	A = z
	aD = aC*(cz-cA) + 32
	cB = cy - cz + cA
al:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(bz)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	bA = m.T0[dC].(func(*base.Module, int32, int32, int32, int64) int32)(m, bz, c, bs, aD)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if bA != 0 {
		ap = bA
		goto g
	}
	r = 0
	fs = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	ft = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if fs != ft {
		o = r
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = 8
	bC = int32(uint32((ah^base.I32_rotr(ah, int32(16)))&-16711936)>>(uint(bB)%32)) ^ base.I32_rotr(ah, bB)
	if bC == 0 {
		o = r
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bD == 0 {
		o = r
		goto e
	}
	bE = l0 + 76
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if bG != 0 {
		goto am
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = dF
	bK = dG
an:
	bL = bJ + (bF + dE)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bK + bF + bL
	Fn20194(m, base.B2i32(bG == 0), bq, bD, bE, bE)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bM = 8
	if dH != int32(uint32((ak^base.I32_rotr(ak, int32(16)))&-16711936)>>(uint(bM)%32))^base.I32_rotr(ak, bM) {
		o = r
		goto e
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bN = 8
	if dI != int32(uint32((al^base.I32_rotr(al, int32(16)))&-16711936)>>(uint(bN)%32))^base.I32_rotr(al, bN) {
		o = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+56))) = bC
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = 8
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32((am^base.I32_rotr(am, int32(16)))&-16711936)>>(uint(bO)%32)) ^ base.I32_rotr(am, bO)
	o = 1
e:
	if o == 0 {
		goto ao
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bP = Fn20195(m, l0, A, dJ)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if bP != 0 {
		ap = bP
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bQ != 0 {
		goto ap
	}
	an = af
	ao = ag
aq:
	cC = cB - 1
	if cC != 0 {
		af = an
		ag = ao
		A = A + 1
		aD = aD + aC
		cB = cC
		goto al
	}
	s = an
	C = 0
	t = ao
	aq = ae
q:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(dN+bv))) = ad
	if g != 0 {
		goto ar
	}
	D = 136
as:
	bR = 32768 - D
	if bR != 0 {
		goto at
	}
au:
	if aq == 0 {
		ar = s
		E = C
		as = t
		goto p
	}
	if g != int32(uint32(aa+33)>>12) {
		x = s
		y = t
		g = g + 1
		N = N + 4096
		goto ab
	}
	ar = s
	E = C
	as = t
p:
	dO = *(*int32)(unsafe.Add(a, _consts[70]))
	if dO != 0 {
		goto av
	}
aw:
	dW = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[dW].(func(*base.Module, int32))(m, c)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if E != 0 {
		d = E
		goto b
	}
	F = ar
	G = as
o:
	dY = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dY)
	bS = 3007000
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = F
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bU = bT + dZ + 6014000
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bV = bT + d1 + bU + bS
	bW = bU + d0 + bV
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bX = d2 + bV + bW
	bY = bW + F + bX
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bZ = bX + G + bY
	b0 = bY + d3 + bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = b0
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bZ + d4 + b0
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, uint32(d5)))
	f = l0 + 52
	fu = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = fz
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if d6 != 2 {
		goto ax
	}
ay:
	fA = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = fF
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(ea)))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+96)) = b2
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = eb
	*(*int32)(unsafe.Add(a, uint32(n)+100)) = b2
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if ec != 0 {
		goto r
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(b3)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+56))
	b4 = m.T0[ee].(func(*base.Module, int32, int32, int32, int32) int32)(m, b3, 4, 1, 10)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	switch b4 {
	case 0:
		goto r
	default:
		d = b4
	case 5:
		goto s
	}
b:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if eQ != 0 {
		au = d
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ch)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+56))
	eT = m.T0[eS].(func(*base.Module, int32, int32, int32, int32) int32)(m, ch, aS, aR, 9)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	au = d
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	av = 0
	I = au
n:
	if aK != 0 {
		goto u
	}
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(eV)
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if eW != 0 {
		goto u
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(ci)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+56))
	eZ = m.T0[eY].(func(*base.Module, int32, int32, int32, int32) int32)(m, ci, 0, 1, 9)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
u:
	if av == 0 {
		h = l0
		i = I
		j = b
		goto c
	}
	cj = I
	goto l
D:
	h = l0
	i = 264
	j = b
	goto c
E:
	h = l0
	i = 264
	j = b
	goto c
P:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if cW == 0 {
		goto az
	}
aA:
	c0 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(c0)
	goto Q
az:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(aL)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+56))
	aM = m.T0[cY].(func(*base.Module, int32, int32, int32, int32) int32)(m, aL, 0, 1, 10)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if aM != 0 {
		h = l0
		i = aM
		j = b
		goto c
	}
	goto aA
R:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	if aN != 0 {
		goto T
	}
	goto S
U:
	av = 1
	I = 0
	goto n
V:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+56))
	aU = m.T0[c8].(func(*base.Module, int32, int32, int32, int32) int32)(m, aT, aS, aR, 10)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if aU != 0 {
		au = aU
		goto t
	}
	goto W
d:
	F = aX
	G = 0
	goto o
X:
	v = Q
	ba = a8
	R = a6
aB:
	S = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bb = 16
	bc = -16711936
	q = 8
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = ba + R + (int32(uint32((T^base.I32_rotr(T, bb))&bc)>>(uint(q)%32)) ^ base.I32_rotr(T, q))
	bd = int32(uint32((S^base.I32_rotr(S, bb))&bc)>>(uint(q)%32)) ^ base.I32_rotr(S, q) + R + U
	be = v + q
	if uint32(be) < uint32(a9) {
		v = be
		ba = U
		R = bd
		goto aB
	}
	bi = U
	bj = bd
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 68991
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8831612
	bn = 14
	Fn19851(m, bn, 9005116, b+32)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	d = bn
	goto b
ac:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(dx+g<<2)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	if bu != 0 {
		ac = 0
		goto ae
	}
	goto ad
af:
	z = bw - 33
	goto ag
ah:
	by = bx
	goto ai
aj:
	cy = N
	goto ak
g:
	s = af
	C = ap
	t = ag
	aq = 0
	goto q
am:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = 16
	bI = -16711936
	B = 8
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = int32(uint32((ai^base.I32_rotr(ai, bH))&bI)>>(uint(B)%32)) ^ base.I32_rotr(ai, B)
	bK = int32(uint32((aj^base.I32_rotr(aj, bH))&bI)>>(uint(B)%32)) ^ base.I32_rotr(aj, B)
	goto an
ao:
	ap = 0
	goto g
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A
	*(*uint16)(unsafe.Add(a, uint32(l0)+66)) = uint16(dv)
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	an = dM
	ao = dL
	goto aq
ar:
	D = 0
	goto as
at:
	base.MemoryCopy(m, D+ad, D+br, bR)
	goto au
av:
	dP = *(*int32)(unsafe.Add(a, _consts[78]))
	dQ = m.T0[dP].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = 25702016
	dT = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = dT - dQ
	dU = 25702052
	dV = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = dV - 1
	goto aw
ax:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(b1)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+60))
	m.T0[d8].(func(*base.Module, int32))(m, b1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto ay
h:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if eM == 0 {
		d = H
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eN
	Fn19851(m, 283, 8568141, b+16)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	d = H
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(n)+116)) = -1
	cf = 0
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if eH != 0 {
		H = cf
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(cg)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+56))
	eK = m.T0[eJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, cg, 7, 1, 9)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	H = cf
	goto h
v:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if eD != 0 {
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(ce)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+56))
	at = m.T0[eF].(func(*base.Module, int32, int32, int32, int32) int32)(m, ce, 7, 1, 10)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	switch at {
	case 0:
		goto i
	default:
		d = at
		goto b
	case 5:
		H = at
		goto h
	}
j:
	*(*int32)(unsafe.Add(a, uint32(n)+112)) = -1
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if ey != 0 {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(cd)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+56))
	eB = m.T0[eA].(func(*base.Module, int32, int32, int32, int32) int32)(m, cd, 6, 1, 9)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto v
w:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if eu != 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(cb)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+56))
	cc = m.T0[ew].(func(*base.Module, int32, int32, int32, int32) int32)(m, cb, 6, 1, 10)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	switch cc {
	case 0:
		goto j
	default:
		d = cc
		goto b
	case 5:
		goto v
	}
k:
	*(*int32)(unsafe.Add(a, uint32(n)+108)) = -1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if ep != 0 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ca)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+56))
	es = m.T0[er].(func(*base.Module, int32, int32, int32, int32) int32)(m, ca, 5, 1, 9)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto w
s:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if el != 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	em = *(*int32)(unsafe.Add(a, uint32(b8)))
	en = *(*int32)(unsafe.Add(a, uint32(em)+56))
	b9 = m.T0[en].(func(*base.Module, int32, int32, int32, int32) int32)(m, b8, 5, 1, 10)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	switch b9 {
	case 0:
		goto k
	default:
		d = b9
		goto b
	case 5:
		goto w
	}
r:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if b5 != 0 {
		goto aC
	}
	b6 = -1
aD:
	*(*int32)(unsafe.Add(a, uint32(n)+104)) = b6
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if eg != 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(b7)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+56))
	ej = m.T0[ei].(func(*base.Module, int32, int32, int32, int32) int32)(m, b7, 4, 1, 9)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto s
aC:
	b6 = b5
	goto aD
H:
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+32))
	cn = 0
	J = cn
	ay = e5
	co = cm
	cp = cn
aE:
	az = *(*int32)(unsafe.Add(a, uint32(J+ay)))
	if az != 0 {
		goto aF
	}
	aA = ay
	aB = co
aG:
	*(*int32)(unsafe.Add(a, uint32(J+aA))) = 0
	cq = cp + 1
	if cq < aB {
		J = J + 4
		ay = aA
		co = aB
		cp = cq
		goto aE
	}
	goto I
aF:
	e6 = *(*int32)(unsafe.Add(a, _consts[70]))
	if e6 != 0 {
		goto aH
	}
aI:
	fe = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[fe].(func(*base.Module, int32))(m, az)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(k)+24))
	fh = *(*int32)(unsafe.Add(a, uint32(k)+32))
	aA = fh
	aB = fg
	goto aG
aH:
	e7 = *(*int32)(unsafe.Add(a, _consts[78]))
	e8 = m.T0[e7].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = 25702016
	fb = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = fb - e8
	fc = 25702052
	fd = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = fd - 1
	goto aI
J:
	cr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(cr)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+64))
	fl = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, cr, 0)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto K
L:
	cs = -1
	goto M
}
func Fn20265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dT, b, a9, Z, dU, ba, bb, bc, r, s, aq, bd, ar, be, bf, P int32
	var bg, aa, bh, as, bi, bj, at, ab, bk, bl, bm, bn, bo, bp, dV, bq int32
	var o, Q, au, br, bs, bt, av, bu, bv, bw, t, aw, bx, ax, by, bz int32
	var R, bA, ac, bB, ay, bC, bD, az, ad, bE, bF, bG, bH, bI, bJ, dW int32
	var bK, u, bL, aA, aB, bM, aC, bN, dX, bO, bP, bQ, bR, bS, bT, dY int32
	var bU, aD, bV, bW, bX, bY, bZ, aE, ae, j, g, J, S, T, v, b0 int32
	var U, y, b1, b2, b3, G, i, dZ, d0, d1, d2, d3, aF, b4, d4, d5 int32
	var h, b5, K, z, b6, b7, af, e, f, b8, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, aG, eg, b9, eh, ei, ej, ca, cb, cc, cd, ek, aH int32
	var el, k, ag, ce, cf, cg, w, aI, ch, aJ, ci, cj, V, ck, ah, cl int32
	var aK, cm, cn, aL, ai, co, cp, cq, cr, cs, em, ct, cu, p, cv, cw int32
	var L, aj, en, eo, ep, W, eq, cx, er, cy, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, aM, aN, aO, aP, aQ, cz, cA, cB, aR, cC, ak, l int32
	var X, aS, cD, cE, cF, x, aT, cG, aU, cH, cI, Y, cJ, al, cK, aV int32
	var cL, cM, aW, am, cN, cO, cP, cQ, cR, eC, cS, cT, q, cU, cV, N int32
	var eD, eE, aX, cW, eF, cX, cY, eG, eH, aY, aZ, a0, a1, a2, cZ, c0 int32
	var c1, a3, c2, an, c3, c4, A, B, C, c5, c6, c7, n, c8, eI, eJ int32
	var eK, c9, da, db, ao, dc, eL, eM, eN, eO, eP, eQ, c, d, O, ap int32
	var eR, eS, a4, dd, eT, de, D int32
	var df, dg, eU, dh, eV, di, eW, eX, dj, eY, eZ, dk, e0, e1, a5, dl int64
	var a6, dm, dn, e2, e3, e4, e5, e6, E, do, dp, dq, dr, ds, dt, du int64
	var F, e7, dv, e8, dw, e9, fa, dx, fb, fc, dy, fd, fe, a7, dz, ff int64
	var fg, fh, fi, fj, fk, fl, dA, fm, dB, fn, fo, dC, fp, fq, dD, fr int64
	var dE, dF, a8, dG, dH, dI, fs, dJ, ft, dK, fu, fv, dL, fw, fx, dM int64
	var fy, fz, dN, dO int64
	var H, dP, dQ, dR, I, dS float64
	_ = eJ
	dT = m.G0
	b = dT - 112
	m.G0 = b
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l3 != 0 {
		goto y
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	av = base.I32_extend8_s(bt)
	if 0 <= av {
		goto z
	}
	bu = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	bv = bu & 255
	if 0 <= bu {
		goto A
	}
	bw = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	if 0 <= bw {
		goto B
	}
	t = b - -64
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bx = base.I32_extend8_s(aw)
	if 0 <= bx {
		goto C
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if 0 <= ax {
		goto D
	}
	by = ax & 255
	bz = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	R = (bz&127 | aw<<14) & 2080895
	if 0 <= bz {
		goto E
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	ac = (bA&127 | by<<14) & 2080895
	if 0 <= bA {
		goto F
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ay = bB | R<<14
	bC = base.I32_extend8_s(bB)
	if 0 <= bC {
		goto G
	}
	bD = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
	az = bD&255 | ac<<14
	ad = ac | R<<7
	if 0 <= bD {
		goto H
	}
	bE = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
	bF = bE&255 | ay<<14
	if 0 <= bE {
		goto I
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
	bI = bH&255 | az<<14
	bJ = bF & 2080895
	if 0 <= bH {
		goto J
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	bK = 15
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(bI<<8&532709120|(dW|bJ<<(uint(bK)%32))) | base.I64_extend_i32_u(int32(uint32(bC)>>3)&bK|ad<<4)<<32
	u = 9
c:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if 4294967296 <= uint64(dg) {
		goto K
	}
	bL = base.I32_wrap_i64(dg)
L:
	aA = u
	aB = bL
p:
	bM = aA
	aC = aB
	bN = 0
M:
	bW = a9
	bX = bM
	bY = aC
	bZ = bN
	aE = aC
N:
	if uint32(aE) <= uint32(l0) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 92646
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	Fn19851(m, 11, 9005116, b)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto i
	}
	eQ = 11
	*(*uint8)(unsafe.Add(a, uint32(l2)+23)) = uint8(eQ)
	D = 0
g:
	m.G0 = b + 112
	return D
l:
	eR = *(*int32)(unsafe.Add(a, uint32(l2)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+16))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(eS+S))))
	if a4 == 0 {
		D = O
		goto g
	}
	if a4&2 != 0 {
		goto P
	}
Q:
	D = 0 - O
	goto g
a:
	O = d
	ap = base.B2i32(c == 0)
	goto l
q:
	bW = a9 + 40
	bX = bU
	bY = aD
	bZ = 1
	aE = bV + aD
	goto N
r:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[87]))))
	bU = bS
	aD = bT
	bV = dY
	goto q
s:
	bU = bP
	aD = bQ
	bV = int32(uint32(bO-12) >> 1)
	goto q
R:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bO = -1
	bP = o + 1
	bQ = dX
	goto s
y:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if 0 <= Z {
		goto S
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	bb = ba & 255
	if 0 <= ba {
		goto T
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	if 0 <= bc {
		goto U
	}
	r = l1 + 1
	s = b - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bd = base.I32_extend8_s(aq)
	if 0 <= bd {
		goto V
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(r)+1)))
	if 0 <= ar {
		goto W
	}
	be = ar & 255
	bf = int32(*(*int8)(unsafe.Add(a, uint32(r)+2)))
	P = (bf&127 | aq<<14) & 2080895
	if 0 <= bf {
		goto X
	}
	bg = int32(*(*int8)(unsafe.Add(a, uint32(r)+3)))
	aa = (bg&127 | be<<14) & 2080895
	if 0 <= bg {
		goto Y
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	as = bh | P<<14
	bi = base.I32_extend8_s(bh)
	if 0 <= bi {
		goto Z
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(r)+5)))
	at = bj&255 | aa<<14
	ab = aa | P<<7
	if 0 <= bj {
		goto aa
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(r)+6)))
	bl = bk&255 | as<<14
	if 0 <= bk {
		goto ab
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(r)+7)))
	bo = bn&255 | at<<14
	bp = bl & 2080895
	if 0 <= bn {
		goto ac
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	bq = 15
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(bo<<8&532709120|(dV|bp<<(uint(bq)%32))) | base.I64_extend_i32_u(int32(uint32(bi)>>3)&bq|ab<<4)<<32
	o = 9
d:
	df = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if 4294967296 <= uint64(df) {
		goto R
	}
	Q = base.I32_wrap_i64(df)
	au = o
t:
	br = au + 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(Q) < 128 {
		bR = Q
		bS = br
		bT = bs
		goto r
	}
	bO = Q
	bP = br
	bQ = bs
	goto s
S:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bR = Z
	bS = 2
	bT = dU
	goto r
T:
	Q = Z&127<<7 | bb
	au = 2
	goto t
U:
	Q = bb<<7&16256 | Z&127<<14 | bc
	au = 3
	goto t
V:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(aq)
	o = 1
	goto d
W:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(ar)&255 | base.I64_extend_i32_u(bd)&127<<7
	o = 2
	goto d
X:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(P | be<<7&16256)
	o = 3
	goto d
Y:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(aa | P<<7)
	o = 4
	goto d
Z:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(as|aa<<7) | base.I64_extend_i32_u(int32(uint32(P)>>18))<<32
	o = 5
	goto d
aa:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(at|as<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ab)>>18))<<32
	o = 6
	goto d
ab:
	bm = 7
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(bl&-266354561|at<<(uint(bm)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ab)>>11))<<32
	o = bm
	goto d
ac:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(bo&-266354561|bp<<7) | base.I64_extend_i32_u(int32(uint32(ab)>>4))<<32
	o = 8
	goto d
z:
	bM = 1
	aC = bt
	bN = 0
	goto M
A:
	aA = 2
	aB = av&127<<7 | bv
	goto p
B:
	aA = 3
	aB = bv<<7&16256 | av&127<<14 | bw
	goto p
C:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(aw)
	u = 1
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(ax)&255 | base.I64_extend_i32_u(bx)&127<<7
	u = 2
	goto c
E:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(R | by<<7&16256)
	u = 3
	goto c
F:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(ac | R<<7)
	u = 4
	goto c
G:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(ay|ac<<7) | base.I64_extend_i32_u(int32(uint32(R)>>18))<<32
	u = 5
	goto c
H:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(az|ay<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ad)>>18))<<32
	u = 6
	goto c
I:
	bG = 7
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(bF&-266354561|az<<(uint(bG)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ad)>>11))<<32
	u = bG
	goto c
J:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(bI&-266354561|bJ<<7) | base.I64_extend_i32_u(int32(uint32(ad)>>4))<<32
	u = 8
	goto c
K:
	bL = -1
	goto L
O:
	ae = l2 + 23
	j = aE
	g = bW
	J = bX
	S = bZ
ad:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if T&36 != 0 {
		goto ae
	}
	if T&8 != 0 {
		goto af
	}
	if T&2 != 0 {
		goto ag
	}
	l = l1 + J
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if T&16 != 0 {
		goto ah
	}
	c3 = 1
	switch X {
	case 0, 10:
		n = X
		goto k
	default:
		c = X
		d = c3
		goto a
	case 7:
		goto ai
	}
u:
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+26)) = uint8(eN)
	eO = int32(*(*int8)(unsafe.Add(a, uint32(l2)+22)))
	D = eO
	goto g
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92808
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	Fn19851(m, 11, 9005116, b+16)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto i
	}
	eM = 11
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(eM)
	D = 0
	goto g
k:
	c8 = S + 1
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	if c8 == eI {
		goto u
	}
	eJ = base.B2i32(uint32(n) < 128)
	if uint32(n) < 128 {
		goto ak
	}
	c9 = int32(uint32(n-12) >> 1)
al:
	da = c9 + j
	if uint32(l0) < uint32(da) {
		goto u
	}
	if uint32(n) < 128 {
		ao = 1
		goto m
	}
	if uint32(n) < 16384 {
		ao = 2
		goto m
	}
	if uint32(n) < 2097152 {
		ao = 3
		goto m
	}
	if uint32(n) < 268435456 {
		goto am
	}
	db = 5
an:
	ao = db
m:
	dc = ao + J
	if uint32(dc) < uint32(bY) {
		j = da
		g = g + 40
		J = dc
		S = c8
		goto ad
	}
	goto aj
ai:
	C = l1 + j
	fs = int64(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	dJ = 16
	ft = int64(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	dK = 24
	fu = int64(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(C))))
	dL = fu<<(uint(dJ)%64) | fv<<(uint(dK)%64)
	fw = int64(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	dM = 8
	fy = int64(*(*uint8)(unsafe.Add(a, uint32(C)+7)))
	fz = int64(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	dN = fs<<(uint(dJ)%64) | ft<<(uint(dK)%64) | (dL|(fw|fx<<(uint(dM)%64)))<<32 | fy | fz<<(uint(dM)%64)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dN
	dO = 2146435072
	c5 = base.B2i32(dN&4503599627370495 == 0) | base.B2i32(dL&dO != dO)
	if c5 != 0 {
		goto ao
	}
	c6 = 1
ap:
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(c6)
	c7 = 7
	if c5 != 0 {
		c = c7
		d = c3
		goto a
	}
	n = c7
	goto k
h:
	if B == 0 {
		n = A
		goto k
	}
	c = A
	d = B
	goto a
aq:
	if base.F64_lt(H, dP) != 0 {
		goto ar
	}
	c4 = 0
as:
	A = G
	B = c4
	goto h
ae:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+J))))
	if 10 <= uint32(v) {
		goto at
	}
	U = -1
	switch v {
	case 0:
		c = v
		d = U
		goto a
	default:
	case 7:
		goto au
	}
	i = l1 + j
	dn = *(*int64)(unsafe.Add(a, uint32(g)))
	switch v - 1 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
		goto ay
	case 4:
		goto az
	case 5:
		goto aA
	default:
	}
	F = base.I64_extend_i32_u(v - 8)
j:
	if F < dn {
		c = v
		d = U
		goto a
	}
	if F <= dn {
		n = v
		goto k
	}
	c = v
	d = 1
	goto a
at:
	if v == 10 {
		goto aB
	}
	b0 = 1
aC:
	O = b0
	ap = 0
	goto l
aB:
	b0 = -1
	goto aC
au:
	y = l1 + j
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	dh = 16
	eV = int64(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	di = 24
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(y))))
	dj = eW<<(uint(dh)%64) | eX<<(uint(di)%64)
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	eZ = int64(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	dk = 8
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(y)+7)))
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	a5 = eU<<(uint(dh)%64) | eV<<(uint(di)%64) | (dj|(eY|eZ<<(uint(dk)%64)))<<32 | e0 | e1<<(uint(dk)%64)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	b1 = 8
	if a5&4503599627370495 != 0 {
		goto aD
	}
	b2 = b1
aE:
	dl = 2146435072
	if dj&dl != dl {
		goto aF
	}
	b3 = b2
aG:
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(b3)
	G = 7
	H = base.F64_reinterpret_i64(a5)
	if base.F64_ne(H, H) != 0 {
		c = G
		d = U
		goto a
	}
	if base.F64_lt(H, float64(-9.223372036854776e+18)) != 0 {
		c = G
		d = U
		goto a
	}
	if base.F64_ge(H, float64(9.223372036854776e+18)) != 0 {
		goto aH
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(g)))
	dm = base.I64_trunc_sat_f64_s(H)
	if a6 < dm {
		goto aI
	}
	if dm < a6 {
		c = G
		d = U
		goto a
	}
	dP = base.F64_convert_i64_s(a6)
	if base.F64_gt(H, dP) == 0 {
		goto aq
	}
	c = G
	d = 1
	goto a
aD:
	b2 = 1
	goto aE
aF:
	b3 = b1
	goto aG
aH:
	c = G
	d = 1
	goto a
aI:
	c = G
	d = 1
	goto a
aA:
	E = *(*int64)(unsafe.Add(a, uint32(i)))
	do = 56
	dp = 65280
	dq = 40
	dr = 16711680
	ds = 24
	dt = 4278190080
	du = 8
	F = E<<(uint(do)%64) | E&dp<<(uint(dq)%64) | (E&dr<<(uint(ds)%64) | E&dt<<(uint(du)%64)) | (int64(uint64(E)>>(uint(du)%64))&dt | int64(uint64(E)>>(uint(ds)%64))&dr | (int64(uint64(E)>>(uint(dq)%64))&dp | int64(uint64(E)>>(uint(do)%64))))
	goto j
az:
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	e4 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	e5 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	e6 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	F = e3 | (e4<<16 | e5<<24 | e6<<8) | base.I64_extend_i32_u(d4|d5<<8)<<32
	goto j
ay:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	b4 = 8
	F = base.I64_extend_i32_s(int32(uint32((aF^base.I32_rotr(aF, int32(16)))&-16711936)>>(uint(b4)%32)) ^ base.I32_rotr(aF, b4))
	goto j
ax:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	F = base.I64_extend_i32_s(d1 | (d2<<8 | d3<<16))
	goto j
aw:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	F = base.I64_extend_i32_s(dZ | d0<<8)
	goto j
av:
	e2 = int64(*(*int8)(unsafe.Add(a, uint32(i))))
	F = e2
	goto j
af:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+J))))
	if 10 <= uint32(h) {
		goto aJ
	}
	K = -1
	switch h {
	case 0:
		c = h
		d = K
		goto a
	default:
	case 7:
		goto aK
	}
	e = l1 + j
	f = b - -64
	switch h {
	case 0, 11:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	case 4:
		goto aP
	case 5:
		goto aQ
	case 6, 7:
		goto aR
	case 8, 9:
		goto aS
	case 10:
		goto aT
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = int32(uint32(h-12) >> (uint(aH) % 32))
	el = int32(*(*uint16)(unsafe.Add(a, uint32(h&aH<<(uint(aH)%32))+uint32(_consts[88]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(el)
b:
	I = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_ne(I, I) != 0 {
		goto aU
	}
	if base.F64_lt(I, float64(-9.223372036854776e+18)) != 0 {
		goto aV
	}
	if base.F64_ge(I, float64(9.223372036854776e+18)) != 0 {
		c = h
		d = K
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	dG = base.I64_trunc_sat_f64_s(I)
	if a8 < dG {
		c = h
		d = K
		goto a
	}
	if dG < a8 {
		goto aW
	}
	dS = base.F64_convert_i64_s(a8)
	if base.F64_gt(I, dS) != 0 {
		c = h
		d = K
		goto a
	}
	A = h
	B = base.F64_lt(I, dS)
	goto h
aJ:
	if h == 10 {
		goto aX
	}
	b5 = 1
aY:
	O = b5
	ap = 0
	goto l
aX:
	b5 = -1
	goto aY
aK:
	z = l1 + j
	e7 = int64(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	dv = 16
	e8 = int64(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	dw = 24
	e9 = int64(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	fa = int64(*(*uint8)(unsafe.Add(a, uint32(z))))
	dx = e9<<(uint(dv)%64) | fa<<(uint(dw)%64)
	fb = int64(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	fc = int64(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	dy = 8
	fd = int64(*(*uint8)(unsafe.Add(a, uint32(z)+7)))
	fe = int64(*(*uint8)(unsafe.Add(a, uint32(z)+6)))
	a7 = e7<<(uint(dv)%64) | e8<<(uint(dw)%64) | (dx|(fb|fc<<(uint(dy)%64)))<<32 | fd | fe<<(uint(dy)%64)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	dz = 2146435072
	b6 = base.B2i32(a7&4503599627370495 == 0) | base.B2i32(dx&dz != dz)
	if b6 != 0 {
		goto aZ
	}
	b7 = 1
a0:
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(b7)
	af = 7
	if b6 == 0 {
		c = af
		d = K
		goto a
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(g)))
	dR = base.F64_reinterpret_i64(a7)
	if base.F64_gt(dQ, dR) != 0 {
		c = af
		d = K
		goto a
	}
	if base.F64_lt(dQ, dR) == 0 {
		n = af
		goto k
	}
	c = af
	d = 1
	goto a
aZ:
	b7 = 8
	goto a0
aS:
	ek = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ek)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(h - 8)
	goto b
aR:
	fk = int64(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	fl = int64(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	dA = 16
	fm = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	dB = 24
	fn = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	fo = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	dC = fn<<(uint(dA)%64) | fo<<(uint(dB)%64)
	fp = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	fq = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	dD = 8
	fr = int64(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	dE = fk | (fl<<(uint(dA)%64) | fm<<(uint(dB)%64) | (dC|(fp|fq<<(uint(dD)%64)))<<32) | fr<<(uint(dD)%64)
	if h != 6 {
		goto a1
	}
	cd = 4
a2:
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cd)
	*(*int64)(unsafe.Add(a, uint32(f))) = dE
	goto b
aQ:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ei = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	fg = int64(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	fh = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	fi = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	fj = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ej = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ej)
	*(*int64)(unsafe.Add(a, uint32(f))) = fg | (fi<<16 | fj<<24 | fh<<8) | base.I64_extend_i32_u(eh|ei<<8)<<32
	goto b
aP:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	eg = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(eg)
	b9 = 8
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(int32(uint32((aG^base.I32_rotr(aG, int32(16)))&-16711936)>>(uint(b9)%32)) ^ base.I32_rotr(aG, b9))
	goto b
aO:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ee = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ef = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ef)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(ec | (ed<<8 | ee<<16))
	goto b
aN:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ea = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	eb = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(eb)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(d9 | ea<<8)
	goto b
aM:
	ff = int64(*(*int8)(unsafe.Add(a, uint32(e))))
	d8 = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(d8)
	*(*int64)(unsafe.Add(a, uint32(f))) = ff
	goto b
aL:
	d7 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(d7)
	goto b
aT:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b8
	d6 = 1025
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(d6)
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	goto b
a1:
	ca = 8
	if dE&4503599627370495 != 0 {
		goto a3
	}
	cb = ca
a4:
	dF = 2146435072
	if dC&dF != dF {
		goto a5
	}
	cc = cb
a6:
	cd = cc
	goto a2
a3:
	cb = 1
	goto a4
a5:
	cc = ca
	goto a6
aU:
	c = h
	d = 1
	goto a
aV:
	c = h
	d = 1
	goto a
aW:
	c = h
	d = 1
	goto a
ag:
	k = l1 + J
	ag = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= ag {
		p = ag
		goto n
	}
	ce = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	cf = ce & 255
	if 0 <= ce {
		goto a7
	}
	cg = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	if 0 <= cg {
		goto a8
	}
	w = b + 104
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ch = base.I32_extend8_s(aI)
	if 0 <= ch {
		goto a9
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if 0 <= aJ {
		goto ba
	}
	ci = aJ & 255
	cj = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	V = (cj&127 | aI<<14) & 2080895
	if 0 <= cj {
		goto bb
	}
	ck = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	ah = (ck&127 | ci<<14) & 2080895
	if 0 <= ck {
		goto bc
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	aK = cl | V<<14
	cm = base.I32_extend8_s(cl)
	if 0 <= cm {
		goto bd
	}
	cn = int32(*(*int8)(unsafe.Add(a, uint32(k)+5)))
	aL = cn&255 | ah<<14
	ai = ah | V<<7
	if 0 <= cn {
		goto be
	}
	co = int32(*(*int8)(unsafe.Add(a, uint32(k)+6)))
	cp = co&255 | aK<<14
	if 0 <= co {
		goto bf
	}
	cq = int32(*(*int8)(unsafe.Add(a, uint32(k)+7)))
	cr = cq&255 | aL<<14
	cs = cp & 2080895
	if 0 <= cq {
		goto bg
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	ct = 15
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(cr<<8&532709120|(em|cs<<(uint(ct)%32))) | base.I64_extend_i32_u(int32(uint32(cm)>>3)&ct|ai<<4)<<32
e:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 4294967296 <= uint64(dH) {
		goto bh
	}
	cu = base.I32_wrap_i64(dH)
bi:
	p = cu
n:
	if uint32(p) < 12 {
		goto bj
	}
	cv = 1
	cw = 7
	if p&cv == 0 {
		c = cw
		d = cv
		goto a
	}
	L = int32(uint32(p-12) >> 1)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	if uint32(j+L) <= uint32(l0) {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 92727
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8645452
	Fn19851(m, 11, 9005116, b+48)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto i
	}
	ep = 11
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(ep)
	D = 0
	goto g
a7:
	p = ag&127<<7 | cf
	goto n
a8:
	p = cf<<7&16256 | ag&127<<14 | cg
	goto n
a9:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(aI)
	goto e
ba:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(aJ)&255 | base.I64_extend_i32_u(ch)&127<<7
	goto e
bb:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(V | ci<<7&16256)
	goto e
bc:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(ah | V<<7)
	goto e
bd:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(aK|ah<<7) | base.I64_extend_i32_u(int32(uint32(V)>>18))<<32
	goto e
be:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(aL|aK<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ai)>>18))<<32
	goto e
bf:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(cp&-266354561|aL<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ai)>>11))<<32
	goto e
bg:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(cr&-266354561|cs<<7) | base.I64_extend_i32_u(int32(uint32(ai)>>4))<<32
	goto e
bh:
	cu = -1
	goto bi
bj:
	c = p
	d = -1
	goto a
bm:
	W = *(*int32)(unsafe.Add(a, uint32(aj+S<<2)+20))
	if W != 0 {
		goto bn
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L < aM {
		goto bo
	}
	aN = aM
bp:
	aO = 0
	if aN == aO {
		ak = aO
		goto v
	}
	aP = l1 + j
	aQ = eB
	cz = aN
bq:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if cA == cB {
		goto br
	}
	ak = cA - cB
v:
	if ak != 0 {
		c = cw
		d = ak
		goto a
	}
	A = p
	B = L - aM
	goto h
bk:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	en = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+8)))
	if uint32(S) < uint32(en) {
		goto bm
	}
	goto bl
i:
	return 0
bn:
	eq = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(eq)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+82)) = uint8(cx)
	er = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = er
	cy = l1 + j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cy
	es = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if es == cx {
		goto bs
	}
	ez = Fn20306(m, b - -64, g, W, ae)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto i
	}
	A = p
	B = ez
	goto h
bs:
	et = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ex = m.T0[ew].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, et, L, cy, eu, ev)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto i
	}
	A = p
	B = ex
	goto h
bo:
	aN = L
	goto bp
br:
	aR = 1
	cC = cz - aR
	if cC != 0 {
		aP = aP + aR
		aQ = aQ + aR
		cz = cC
		goto bq
	}
	ak = aO
	goto v
ah:
	aS = base.I32_extend8_s(X)
	if 0 <= aS {
		q = X
		goto o
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	cE = cD & 255
	if 0 <= cD {
		goto bt
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	if 0 <= cF {
		goto bu
	}
	x = b + 104
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	cG = base.I32_extend8_s(aT)
	if 0 <= cG {
		goto bv
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	if 0 <= aU {
		goto bw
	}
	cH = aU & 255
	cI = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	Y = (cI&127 | aT<<14) & 2080895
	if 0 <= cI {
		goto bx
	}
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(l)+3)))
	al = (cJ&127 | cH<<14) & 2080895
	if 0 <= cJ {
		goto by
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	aV = cK | Y<<14
	cL = base.I32_extend8_s(cK)
	if 0 <= cL {
		goto bz
	}
	cM = int32(*(*int8)(unsafe.Add(a, uint32(l)+5)))
	aW = cM&255 | al<<14
	am = al | Y<<7
	if 0 <= cM {
		goto bA
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(l)+6)))
	cO = cN&255 | aV<<14
	if 0 <= cN {
		goto bB
	}
	cP = int32(*(*int8)(unsafe.Add(a, uint32(l)+7)))
	cQ = cP&255 | aW<<14
	cR = cO & 2080895
	if 0 <= cP {
		goto bC
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	cS = 15
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(cQ<<8&532709120|(eC|cR<<(uint(cS)%32))) | base.I64_extend_i32_u(int32(uint32(cL)>>3)&cS|am<<4)<<32
f:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 4294967296 <= uint64(dI) {
		goto bD
	}
	cT = base.I32_wrap_i64(dI)
bE:
	q = cT
o:
	cU = -1
	if uint32(q) < 12 {
		c = q
		d = cU
		goto a
	}
	if q&1 != 0 {
		c = q
		d = cU
		goto a
	}
	cV = q - 12
	N = int32(uint32(cV) >> 1)
	if uint32(l0) < uint32(N+j) {
		goto bF
	}
	if T&1024 != 0 {
		goto bG
	}
	eH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if N < aY {
		goto bH
	}
	aZ = aY
bI:
	a0 = 0
	if aZ == a0 {
		an = a0
		goto w
	}
	a1 = l1 + j
	a2 = eH
	cZ = aZ
bJ:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if c0 == c1 {
		goto bK
	}
	an = c0 - c1
w:
	if an != 0 {
		goto bL
	}
	A = q
	B = N - aY
	goto h
bt:
	q = aS&127<<7 | cE
	goto o
bu:
	q = cE<<7&16256 | aS&127<<14 | cF
	goto o
bv:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(aT)
	goto f
bw:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(aU)&255 | base.I64_extend_i32_u(cG)&127<<7
	goto f
bx:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(Y | cH<<7&16256)
	goto f
by:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(al | Y<<7)
	goto f
bz:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(aV|al<<7) | base.I64_extend_i32_u(int32(uint32(Y)>>18))<<32
	goto f
bA:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(aW|aV<<7&266354560) | base.I64_extend_i32_u(int32(uint32(am)>>18))<<32
	goto f
bB:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(cO&-266354561|aW<<7&266354560) | base.I64_extend_i32_u(int32(uint32(am)>>11))<<32
	goto f
bC:
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(cQ&-266354561|cR<<7) | base.I64_extend_i32_u(int32(uint32(am)>>4))<<32
	goto f
bD:
	cT = -1
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 92757
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8645452
	Fn19851(m, 11, 9005116, b+32)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto i
	}
	eE = 11
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(eE)
	D = 0
	goto g
bG:
	if cV == 0 {
		goto x
	}
	aX = l1 + j
	cW = N
bM:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if eF == 0 {
		goto bN
	}
	O = 1
	ap = 0
	goto l
x:
	eG = *(*int32)(unsafe.Add(a, uint32(g)))
	A = q
	B = N - eG
	goto h
bN:
	cX = 1
	cY = cW - cX
	if cY != 0 {
		aX = aX + cX
		cW = cY
		goto bM
	}
	goto x
bH:
	aZ = N
	goto bI
bK:
	a3 = 1
	c2 = cZ - a3
	if c2 != 0 {
		a1 = a1 + a3
		a2 = a2 + a3
		cZ = c2
		goto bJ
	}
	an = a0
	goto w
bL:
	c = 7
	d = an
	goto a
ar:
	c4 = -1
	goto as
ao:
	c6 = 8
	goto ap
ak:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[87]))))
	c9 = eK
	goto al
am:
	db = 4
	goto an
P:
	dd = 1
	if ap != 0 {
		goto bO
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	de = eT & 1
bP:
	if de == a4&dd {
		D = O
		goto g
	}
	goto Q
bO:
	de = dd
	goto bP
}
func Fn20657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Q, bG, e, ax, bH, bI, bJ, bK, bL, bM, bN, b, g, bO, bP, ay int32
	var C, o, az, s, R, bQ, aA, aB, bR, S, T, aC, bS, bT, aD, p int32
	var aE, t, bU, bV, q, bW, bX, bY, bZ, U, b0, b1, j, b2, V, W int32
	var d, X, aF, b3, b4, aG, aH, b5, b6, Y, aI, aJ, b7, k, aK, D int32
	var aL, aM, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, E, cj, Z int32
	var ck, cl, cm, F, cn, aN, co, cp, cq, cr, cs, ct, cu, aO, G, aa int32
	var l, ab, cv, aP, aQ, cw, aR, cx, cy, cz, cA, aS, cB, cC, ac, aT int32
	var cD, ad, cE, cF, cG, w, c, cH, H, cI, aU, ae, aV, af, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, aW, cZ int32
	var ag, c0, c1, u, aX, aY, aZ, a0, a1, a2, a3, a4, f, ah, c2, c3 int32
	var c4, x, n, ai, c5, a5, a6, c6, a7, c7, c8, c9, da, a8, db, dc int32
	var y, z, dd, de, a9, df, aj, dg, dh, ak, di, dj, r, dk, dl, dm int32
	var dn, al, am, an, ba, do, dp, bb, bc, bd, I, dq, ao, dr, ds, dt int32
	var J, du, be, dv, dw, bf, ap, dx, dy, dz, dA, A, dB, dC, dD, dE int32
	var bg, aq, dF, dG, dH, dI, dJ, bh, bi, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, bj, dT, bk, dU, ar, K, bl, bm, dV, dW, dX, bn, as, dY int32
	var dZ, L, B, N, bo, d0, bp, bq, d1, br, d2, bs, O, bt, bu, h int32
	var i, bv, bw, at, au, av, aw, bx, by, bz int32
	var bA, bB, v, bC, bD, P, bE, bF int64
	_, _, _ = b8, dy, dN
	Q = 0
	bG = m.G0
	e = bG - 48
	m.G0 = e
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ax == Q {
		goto D
	}
	b = ax
E:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g + 1
	if l3 == 0 {
		goto F
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if bO&16 == 0 {
		t = l3
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(bP)+20))
	C = *(*int32)(unsafe.Add(a, uint32(ay)))
	if C <= 0 {
		p = Q
		goto c
	}
	o = Q
G:
	az = ay + 8 + o<<4
H:
	s = *(*int32)(unsafe.Add(a, uint32(az)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 2 <= uint32(R-173) {
		goto I
	}
	az = s + 12
	goto H
D:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if bH != 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+80)))
	if bJ&8 != 0 {
		goto n
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	bL = bK | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(bL)
n:
	bM = Fn20048(m, l0)
	a = m.M
	bN = m.ExcPending
	if bN == 0 {
		b = bM
		goto E
	}
a:
	return 0
j:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bU != 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bV&4160 != 4096 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if bW != 0 {
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bX&9 != 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if bY != 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if bZ != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if b0 != 1 {
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+21)))
	if b1&4 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(U)+16))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if b2 == 1 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+20))
	W = V + 8
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	if 0 < d {
		goto J
	}
K:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if aH == 0 {
		goto L
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	Y = b6 + 12
	aI = -1
M:
	aJ = aI + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b7 != aH {
		Y = Y + 16
		aI = aJ
		goto M
	}
	k = aJ
N:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aK != 0 {
		goto O
	}
	D = l0
P:
	aL = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aM = int32(1) << (uint(k) % 32)
	if aL&aM == 0 {
		goto Q
	}
	if k == 1 {
		goto k
	}
R:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+k<<4)+4))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+9)))
	if cd == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn20637(m, l0, k, ce, 0, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
k:
	if d == 1 {
		goto S
	}
	if d <= 0 {
		goto T
	}
U:
	G = 8
	aa = 1
V:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ab == 176 {
		goto W
	}
	aP = ab
X:
	aQ = aP & 255
	if aQ != 177 {
		goto Y
	}
	aR = l
Z:
	cx = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if cy < 2 {
		ac = l
		goto o
	}
	if ab != 139 {
		goto aa
	}
ab:
	cA = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aS = cA
ac:
	cB = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+G)))
	ac = cC
o:
	aT = 68
	cD = *(*int32)(unsafe.Add(a, uint32(G+V)))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(cD)+32)))
	if ad < 0 {
		w = aT
		goto p
	}
	cE = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	if cE <= ad {
		w = aT
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+ad*12)+5)))
	w = cG
p:
	c = ac
f:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	H = cH
ad:
	switch H - 139 {
	case 0:
		goto ae
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto l
	case 29:
		goto af
	case 31:
		goto ag
	case 33:
		goto ah
	case 38:
		goto q
	case 39:
		goto ai
	default:
	}
	if H == 36 {
		goto aj
	}
l:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	if cX&1056 != 0 {
		goto ak
	}
	if H == 176 {
		goto al
	}
am:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ag = cZ
r:
	u = base.I32_extend8_s(ag)
s:
	aX = base.I32_extend8_s(w)
	if aX < 65 {
		goto t
	}
	if u < 65 {
		goto t
	}
	aY = 67
	if 66 < uint32(u) {
		goto an
	}
	aZ = 65
ao:
	if 66 < uint32(w&255) {
		goto ap
	}
	a0 = aZ
aq:
	a2 = a0
ar:
	a3 = base.B2i32(uint32((a2-65)&255) < 2) | base.B2i32(66 < aX)
	if aa < d {
		goto as
	}
at:
	if a3 == 0 {
		goto b
	}
T:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a4 == 0 {
		goto b
	}
	bB = int64(-1) << (uint(base.I64_extend_i32_u(d)) % 64)
	f = a4
au:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(f)+52)))
	if ah < d {
		goto d
	}
	if 62 < uint32(ah) {
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if c2 != 0 {
		goto d
	}
	if uint32(l2) < 4 {
		goto u
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	if d < c3 {
		goto d
	}
	if uint32(ah) <= uint32(d) {
		goto u
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	if c4 == 0 {
		goto d
	}
u:
	if d <= 0 {
		goto av
	}
	v = 0
	x = 0
aw:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ai == 176 {
		goto ax
	}
	a5 = ai
ay:
	a6 = a5 & 255
	if a6 != 177 {
		goto az
	}
	a7 = n
aA:
	c7 = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if c8 < 2 {
		y = n
		goto v
	}
	if ai != 139 {
		goto aB
	}
aC:
	da = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a8 = da
aD:
	db = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(db+x<<4)+8))
	y = dc
v:
	z = *(*int32)(unsafe.Add(a, uint32(W+x<<4)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	if dd&2 != 0 {
		goto aE
	}
	if z != 0 {
		goto aF
	}
aG:
	a9 = Fn20086(m, l0, y)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if a9 != 0 {
		ak = a9
		goto aH
	}
	aj = z
w:
	dg = Fn20086(m, l0, aj)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ak = dg
aH:
	di = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(z)+32)))
	r = 0
aI:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(di+r<<1))))
	if dk != dj {
		goto x
	}
	if ak == 0 {
		goto y
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+r<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = dm
	am = dn
aJ:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if an == ba {
		goto aK
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[84]))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[84]))))
	if do != dp {
		goto x
	}
aL:
	bb = 1
	al = al + bb
	am = am + bb
	goto aJ
F:
	t = 0
	goto j
c:
	if p != C {
		goto aM
	}
	aE = 0
aN:
	t = aE
	goto j
aO:
	p = C
	goto c
I:
	if R == 176 {
		goto aP
	}
	aA = R
aQ:
	aB = aA & 255
	switch aB - 154 {
	case 0, 1, 2:
		goto e
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		p = o
		goto c
	case 14:
		goto aR
	default:
	}
	if aB != 118 {
		p = o
		goto c
	}
e:
	aD = o + 1
	if aD != C {
		o = aD
		goto G
	}
	goto aO
aR:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if bR&32 != 0 {
		p = o
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)+44))
	if S == 0 {
		p = o
		goto c
	}
	T = int32(*(*int16)(unsafe.Add(a, uint32(s)+32)))
	if T < 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aC == 0 {
		goto e
	}
	bS = int32(*(*int16)(unsafe.Add(a, uint32(S)+34)))
	if bS <= T {
		goto e
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aC+T*12)+4)))
	if bT&15 == 0 {
		p = o
		goto c
	}
	goto e
aP:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	aA = bQ
	goto aQ
aM:
	aE = l3
	goto aN
g:
	if l4 == 0 {
		goto h
	}
	if 4294967293 < uint32(B-5) {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bo == 176 {
		goto aS
	}
	bp = bo
aT:
	bq = bp & 255
	if bq != 177 {
		goto aU
	}
	br = N
aV:
	d2 = *(*int32)(unsafe.Add(a, uint32(br)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(d2)))
	if bs <= 0 {
		goto h
	}
	O = bs
aW:
	bt = O & 7
	bu = 0
	if 8 <= uint32(O) {
		goto aX
	}
	au = bu
aY:
	av = au
	aw = l4 + au<<2
	bx = bt
aZ:
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	by = 1
	bz = bx - by
	if bz != 0 {
		av = av + by
		aw = aw + 4
		bx = bz
		goto aZ
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = L
	m.G0 = e + 48
	return B
b:
	if l2&1 == 0 {
		goto m
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if dK&16 != 0 {
		goto m
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 14044
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 14045
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	dM = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+40)) = uint16(dM)
	dN = Fn20461(m, e+20, l1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+40)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dL
	if dP != 0 {
		goto a0
	}
a1:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dS - 1
	L = -1
	B = 5
	goto g
J:
	X = W
	aF = d
a2:
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if b4 != 168 {
		goto b
	}
	aG = aF - 1
	if aG != 0 {
		X = X + 16
		aF = aG
		goto a2
	}
	if q == 0 {
		goto b
	}
	goto K
L:
	k = -32768
	goto N
O:
	D = aK
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(D)+92)) = int32(int64(aL) | int64(aM))
	if k != 1 {
		goto R
	}
	b8 = Fn19935(m, D)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto k
S:
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	ci = int32(*(*int16)(unsafe.Add(a, uint32(ch)+32)))
	if 0 <= ci {
		goto U
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cj <= E {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E + 1
	cm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = cm + E*20
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(F)+1)) = bA
	cn = 15
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(cn)
	*(*int64)(unsafe.Add(a, uint32(F)+9)) = bA
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	aN = E
a4:
	Fn20478(m, l0, g, k, j, 114)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cp
	Fn20536(m, l0, 0, 9053913, e)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cs = *(*int32)(unsafe.Add(a, uint32(b)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+87)))
	if ct != 0 {
		goto a5
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aO = cu + aN*20
a6:
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = cr
	L = g
	B = 1
	goto g
a3:
	Z = 0
	ck = Fn20060(m, b, 15, Z, Z, Z)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aN = ck
	goto a4
a5:
	aO = 25702520
	goto a6
W:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	aP = cv
	goto X
Y:
	if aQ != 139 {
		ac = l
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aR = cw
	goto Z
aa:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if cz != 139 {
		aS = l
		goto ac
	}
	goto ab
aj:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c1 = Fn20414(m, c0, 0)
	a = m.M
	u = base.I32_extend8_s(c1)
	goto s
q:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+8)))
	c = cW
	goto f
ah:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cU != 88 {
		goto l
	}
	goto q
ai:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+20))
	cS = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	cT = *(*int32)(unsafe.Add(a, uint32(cR+cS<<4+8)))
	c = cT
	goto f
ae:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+8)))
	c = cO
	goto f
z:
	aV = 68
	af = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if af < 0 {
		ag = aV
		goto r
	}
	cJ = int32(*(*int16)(unsafe.Add(a, uint32(ae)+34)))
	if cJ <= af {
		ag = aV
		goto r
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+af*12)+5)))
	u = base.I32_extend8_s(cL)
	goto s
ag:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aU == 0 {
		goto l
	}
	ae = aU
	goto z
af:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ae = cI
	goto z
ak:
	cY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c = cY
	goto f
al:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aW != 176 {
		H = aW
		goto ad
	}
	goto am
t:
	if u < 65 {
		goto a7
	}
	a1 = u
a8:
	a2 = a1 | 64
	goto ar
an:
	aZ = aY
	goto ao
ap:
	a0 = aY
	goto aq
a7:
	a1 = w
	goto a8
as:
	if a3 != 0 {
		G = G + 16
		aa = aa + 1
		goto V
	}
	goto at
d:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bi != 0 {
		f = bi
		goto au
	}
	goto b
av:
	bE = bB
a9:
	if bE != -1 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dq <= I {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I + 1
	dt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = dt + I*20
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(J)+1)) = bF
	du = 15
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(du)
	*(*int64)(unsafe.Add(a, uint32(J)+9)) = bF
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	be = I
bb:
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dv
	Fn20536(m, l0, 0, 9053882, e+16)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+44))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dx <= ap {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap + 1
	dA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = dA + ap*20
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A))) = 114
bd:
	Fn20577(m, l0, f)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if t == 0 {
		goto A
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bg = 1
	aq = dE + bg
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aq
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if d != bg {
		goto A
	}
	Fn20666(m, b, g, aq)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
A:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dH = *(*int32)(unsafe.Add(a, uint32(b)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+87)))
	if dI != 0 {
		goto be
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bh = dJ + be*20
bf:
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = dG
	L = g
	B = dD + 3
	goto g
bg:
	bE = P ^ bB
	goto a9
ax:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	a5 = c5
	goto ay
az:
	if a6 != 139 {
		y = n
		goto v
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a7 = c6
	goto aA
aB:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if c9 != 139 {
		a8 = n
		goto aD
	}
	goto aC
aE:
	aj = y
	goto w
aF:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	if de&2 != 0 {
		aj = z
		goto w
	}
	goto aG
i:
	goto bg
bh:
	if r == d {
		P = v
		goto i
	}
	bC = int64(1) << (uint(base.I64_extend_i32_u(r)) % 64)
	if bC&v != 0 {
		P = v
		goto i
	}
	if l4 != 0 {
		goto bi
	}
bj:
	bD = v | bC
	bd = x + 1
	if bd != d {
		v = bD
		x = bd
		goto aw
	}
	P = bD
	goto i
y:
	goto bh
x:
	bc = r + 1
	if bc != d {
		r = bc
		goto aI
	}
	P = v
	goto i
aK:
	if an != 0 {
		goto aL
	}
	goto y
bi:
	*(*int32)(unsafe.Add(a, uint32(l4+x<<2))) = r
	goto bj
ba:
	ao = 0
	dr = Fn20060(m, b, 15, ao, ao, ao)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	be = dr
	goto bb
bc:
	dy = Fn20060(m, b, 114, g, bf, k)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto bd
be:
	bh = 25702520
	goto bf
m:
	bj = l2 & 2
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if 4 <= uint32(l2) {
		goto bk
	}
	if t == 0 {
		goto bl
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ar = dU + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ar
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	K = ar
B:
	bl = int32(uint32(bj) >> 1)
	if bj != 0 {
		as = bl
		goto C
	}
	bm = 0
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if dV&16 == bm {
		as = bm
		goto C
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+4)))
	if dX&32 != 0 {
		goto bm
	}
	bn = bl
bn:
	as = bn
C:
	Fn20667(m, l0, l1, g, as)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if K != 0 {
		goto bo
	}
bp:
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(dT)
	L = g
	B = 2
	goto g
a0:
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 2 < dR {
		goto m
	}
	goto a1
bk:
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(bk)
	K = bk
	goto B
bl:
	K = 0
	goto B
bm:
	bn = 1
	goto bn
bo:
	Fn20666(m, b, g, K)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto bp
aS:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	bp = d0
	goto aT
aU:
	if bq != 139 {
		O = 1
		goto aW
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	br = d1
	goto aV
aX:
	h = bu
	i = l4
bq:
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i+28))) = h + 7
	*(*int32)(unsafe.Add(a, uint32(i+24))) = h + 6
	*(*int32)(unsafe.Add(a, uint32(i+20))) = h + 5
	bv = 4
	*(*int32)(unsafe.Add(a, uint32(i+16))) = h + bv
	*(*int32)(unsafe.Add(a, uint32(i+12))) = h + 3
	bw = 8
	*(*int32)(unsafe.Add(a, uint32(i+bw))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(i+bv))) = h + 1
	at = h + bw
	if at != O&2147483640 {
		h = at
		i = i + 32
		goto bq
	}
	if bt == 0 {
		goto h
	}
	au = at
	goto aY
}
func Fn21524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cg, fh, e, fi, ch, g, ci, d, l, fj, cj, R, S, T, U, ck int32
	var fk, fl, fm, cl, V, W, D, cm, X, Y, Z, fn, fo, fp, E, cn int32
	var fq, fr, fs, co, ft, fu, n, fv, cp, fw, fx, u, fy, cq, c, fz int32
	var aa, cr, ab, ac, ad, ae, cs, fA, fB, fC, ct, af, ag, F, cu, ah int32
	var ai, aj, fD, fE, fF, G, cv, fG, cw, fH, ak, cx, cy, fI, fJ, b int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, cz, h, al, am, o, i, cA, H int32
	var cB, an, cC, ao, cD, ap, f8, cE, j, I, f9, ga, v, cF, aq, cG int32
	var cH, ar, as, at, au, k, cI, cJ, cK, av, aw, w, p, q, ax, cL int32
	var cM, cN, cO, cP, cQ, cR, ay, az, cS, aA, aB, cT, gb, gc, gd, cU int32
	var cV, cW, cX, ge, aC, gf, gg, gh, gi, cY, gj, aD, aE, cZ, aF, aG int32
	var c0, gk, gl, gm, c1, c2, c3, c4, gn, aH, aI, aJ, c5, aK, aL, c6 int32
	var gp, gq, gr, c7, c8, c9, da, gs, aM, db, gt, gu, aN, aO, dc, aP int32
	var aQ, dd, gv, gw, gx, de, df, dg, dh, gy, aR, gz, gA, gB, gC, di int32
	var gD, aS, aT, dj, aU, aV, dk, gE, gF, gG, dl, dm, dn, do, gH, aW int32
	var gI, gJ, gK, gL, dp, gM, aX, aY, dq, aZ, a0, dr, gN, gO, gP, ds int32
	var dt, du, dv, gQ, a1, dw, J, dx, a2, a3, gR, x, dy, dz, dA, dB int32
	var gS, dC, dD, dE, a4, dF, dG, dH, dI, gT, gU, gV, dJ, dK, dL, dM int32
	var gW, gX, gY, dN, a5, a6, dO, dP, gZ, dQ, g0, a7, dR, dS, a8, a9 int32
	var g1, y, dT, dU, dV, dW, g2, dX, dY, g3, g4, g5, g6, dZ, g7, g8 int32
	var g9, ha, hb, d0, hc, hd, d1, he, hf, hg, ba, bb, d2, bc, bd, d3 int32
	var hh, hi, hj, d4, d5, d6, d7, hk, be, hl, hm, hn, ho, d8, hp, bf int32
	var bg, d9, bh, bi, ea, hq, hr, hs, eb, ec, ed, ee, ht, bj, hu, bk int32
	var bl, ef, bm, bn, eg, hv, hw, hx, eh, ei, ej, ek, hy, bo, hz, bp int32
	var bq, el, br, bs, em, hA, hB, hC, en, eo, ep, eq, hD, bt, hE, bu int32
	var bv, er, bw, bx, es, hF, hG, hH, et, eu, ev, ew, hI, by, hJ, bz int32
	var bA, ex, bB, bC, ey, hK, hL, hM, ez, eA, eB, eC, hN, bD, hO, bE int32
	var bF, eD, bG, bH, eE, hP, hQ, hR, eF, eG, eH, eI, hS, bI, hT, bJ int32
	var bK, eJ, bL, bM, eK, hU, hV, hW, eL, eM, eN, eO, hX, bN, bO, bP int32
	var eP, bQ, bR, eQ, hY, hZ, h0, eR, eS, eT, eU, h1, bS, h2, h3, r int32
	var eV, f, h4, K, h5, eW, h6, h7, h8, z, A, h9, B, eX, bT, bU int32
	var bV, bW, eY, ia, ib, ic, eZ, bX, bY, L, e0, bZ, b0, b1, id, ie int32
	var ig, N, e1, ih, b2, ii, ij, e2, ik, e3, il, im, in, s, t, io int32
	var C, e4, b3, b4, b5, b6, e5, ip, iq, ir, e6, b7, b8, O, e7, b9 int32
	var ca, cb, is, it, iu, P, e8, iv, cc, iw, ix, e9, iy, fa, iz, iA int32
	var iB, cd, iC, fb, fc, iD, ce, fd, iE, cf, fe, ff, fg, iF, Q int32
	cg = 0
	fh = m.G0
	e = fh - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if fi == cg {
		Q = cg
		goto k
	}
	if l1 != 0 {
		goto W
	}
	ch = 2264
X:
	g = l0 + ch
	if l1 != 0 {
		goto Y
	}
	ci = 1672
Z:
	d = l0 + ci
	l = l2
aa:
	fj = 8445566
	cj = 6
	if l == 0 {
		goto ab
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if R == 0 {
		goto ac
	}
	S = 8445567
	T = l
	U = cj
	ck = R
ad:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[90]))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+uint32(_consts[90]))))
	if fk != fm {
		goto ae
	}
	cl = 1
	V = T + cl
	W = U - cl
	D = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if D == 0 {
		X = V
		Y = D
		Z = W
		goto r
	}
	cm = 1
	if U != cm {
		S = S + cm
		T = V
		U = W
		ck = D
		goto ad
	}
	X = V
	Y = D
	Z = W
r:
	if Z == 0 {
		goto af
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[90]))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(fo)+uint32(_consts[90]))))
	E = base.B2i32(fn == fp)
l:
	if E == 0 {
		goto d
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if 245 < uint32((cn-58)&255) {
		goto d
	}
	if 229 < uint32((cn&-33-91)&255) {
		goto d
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if fq&2 != 0 {
		goto ag
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(g)))
	cp = 2
	*(*int32)(unsafe.Add(a, uint32(g))) = fv | cp
	fw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fw | cp
	fx = m.G0
	u = fx - 16
	m.G0 = u
	if l1 != 0 {
		goto ah
	}
	cq = l0 + 1540
	c = l0 + 1592
ai:
	fz = *(*int32)(unsafe.Add(a, uint32(cq)))
	aa = 8445566
	cr = 6
	if n == 0 {
		goto aj
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ab == 0 {
		goto ak
	}
	ac = n + 1
	ad = aa
	ae = cr
	cs = ab
al:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[90]))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[90]))))
	if fA != fC {
		goto am
	}
	ct = 1
	af = ad + ct
	ag = ae - ct
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if F == 0 {
		ah = af
		ai = F
		aj = ag
		goto s
	}
	cu = 1
	if ae != cu {
		ac = ac + cu
		ad = af
		ae = ag
		cs = F
		goto al
	}
	ah = af
	ai = F
	aj = ag
s:
	if aj == 0 {
		goto an
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[90]))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+uint32(_consts[90]))))
	G = base.B2i32(fD == fF)
m:
	if G != 0 {
		goto ao
	}
ap:
	Fn21971(m, c)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	K = 94
aq:
	m.G0 = u + 16
	if K == 0 {
		goto d
	}
	if K == 27 {
		s = 0
		t = K
		goto e
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if h5&8 == 0 {
		goto t
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eW != 0 {
		goto ar
	}
as:
	Fn21450(m, l0, 9219975, 0)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
t:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = h8 | 64
d:
	z = 0
	A = 1
	h9 = 8968357
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eX = 5
	if B == 0 {
		goto at
	}
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if bT == 0 {
		goto au
	}
	bU = 8968358
	bV = B
	bW = eX
	eY = bT
av:
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[90]))))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib)+uint32(_consts[90]))))
	if ia != ic {
		goto aw
	}
	eZ = 1
	bX = bV + eZ
	bY = bW - eZ
	L = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if L == 0 {
		bZ = bX
		b0 = L
		b1 = bY
		goto u
	}
	e0 = 1
	if bW != e0 {
		bU = bU + e0
		bV = bX
		bW = bY
		eY = L
		goto av
	}
	bZ = bX
	b0 = L
	b1 = bY
u:
	if b1 == 0 {
		goto ax
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[90]))))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie)+uint32(_consts[90]))))
	N = base.B2i32(id == ig)
n:
	if N == 0 {
		s = A
		t = z
		goto e
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if 245 < uint32((e1-58)&255) {
		s = A
		t = z
		goto e
	}
	if 229 < uint32((e1&-33-91)&255) {
		s = A
		t = z
		goto e
	}
	ih = *(*int32)(unsafe.Add(a, uint32(g)))
	b2 = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ih | b2
	ii = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ii | b2
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ij != b2 {
		s = A
		t = z
		goto e
	}
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e2
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ik&8 == e2 {
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if e3 != 0 {
		goto ay
	}
az:
	Fn21450(m, l0, 9220057, 0)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
v:
	in = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = in | 64
	s = A
	t = z
e:
	io = 8602387
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	e4 = 6
	if C == 0 {
		goto aA
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if b3 == 0 {
		goto aB
	}
	b4 = 8602388
	b5 = C
	b6 = e4
	e5 = b3
aC:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[90]))))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(iq)+uint32(_consts[90]))))
	if ip != ir {
		goto aD
	}
	e6 = 1
	b7 = b5 + e6
	b8 = b6 - e6
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if O == 0 {
		b9 = b7
		ca = O
		cb = b8
		goto w
	}
	e7 = 1
	if b6 != e7 {
		b4 = b4 + e7
		b5 = b7
		b6 = b8
		e5 = O
		goto aC
	}
	b9 = b7
	ca = O
	cb = b8
w:
	if cb == 0 {
		goto aE
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[90]))))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(it)+uint32(_consts[90]))))
	P = base.B2i32(is == iu)
o:
	if P == 0 {
		goto p
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	if 245 < uint32((e8-58)&255) {
		goto p
	}
	if 229 < uint32((e8&-33-91)&255) {
		goto p
	}
	iv = *(*int32)(unsafe.Add(a, uint32(g)))
	cc = 64
	*(*int32)(unsafe.Add(a, uint32(g))) = iv | cc
	iw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iw | cc
	ix = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ix != cc {
		goto x
	}
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e9
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if iy&8 == e9 {
		goto y
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fa != 0 {
		goto aF
	}
aG:
	Fn21450(m, l0, 9220016, 0)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
y:
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = iB | 64
x:
	cd = 0
	iC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fb = 44
	fc = Fn27947(m, iC, fb)
	a = m.M
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if iD == fb {
		goto aH
	}
	ce = cd
aI:
	if ce == 0 {
		Q = cd
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ce + 1
	fd = e + 12
	iE = *(*int32)(unsafe.Add(a, uint32(fd)))
	cf = iE
aJ:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if base.B2i32(fe != 32)&base.B2i32(fe != 9) == 0 {
		goto aK
	}
	fg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	if iF != 0 {
		l = fg
		goto aa
	}
	Q = cd
k:
	m.G0 = e + 16
	return Q
W:
	ch = 2260
	goto X
Y:
	ci = 1688
	goto Z
ab:
	E = base.B2i32(fj|l == 0) & 1
	goto l
ac:
	X = l
	Y = R
	Z = cj
	goto r
ae:
	E = 0
	goto l
af:
	E = 1
	goto l
ag:
	fr = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = fr | 2
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if fs&8 == 0 {
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if co != 0 {
		goto aL
	}
aM:
	Fn21450(m, l0, 9217428, 0)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto d
aL:
	ft = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if ft <= 0 {
		goto d
	}
	goto aM
a:
	return 0
ah:
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cq = fy + 180
	c = l0 + 1632
	goto ai
z:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n + 6
	cw = u + 12
	fH = *(*int32)(unsafe.Add(a, uint32(cw)))
	ak = fH
aN:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if base.B2i32(cx != 32)&base.B2i32(cx != 9) == 0 {
		goto aO
	}
	fI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fJ = m.G0
	b = fJ - 1296
	m.G0 = b
	fK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn21687(m, c+4)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	Fn21558(m, c)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fO = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[fO].(func(*base.Module, int32))(m, fN)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fR = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[fR].(func(*base.Module, int32))(m, fQ)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fU = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[fU].(func(*base.Module, int32))(m, fT)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	fW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fX = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[fX].(func(*base.Module, int32))(m, fW)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f0 = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[f0].(func(*base.Module, int32))(m, fZ)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f3 = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[f3].(func(*base.Module, int32))(m, f2)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(f5)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	f7 = f6 & 252
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(f7)
	cz = c + 28
	h = fI
f:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if al == 9 {
		goto A
	}
	if al == 32 {
		goto A
	}
	am = al
	o = -252
aP:
	i = b + 1040 + o
	cA = am & 255
	if cA == 0 {
		goto B
	}
	if cA == 61 {
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(i+252))) = uint8(am)
	H = h + o
	cB = H + 253
	an = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if an == 0 {
		goto C
	}
	if an == 61 {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(i+253))) = uint8(an)
	cC = H + 254
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if ao == 0 {
		goto D
	}
	if ao == 61 {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(i+254))) = uint8(ao)
	cD = H + 255
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if ap == 0 {
		goto q
	}
	if ap == 61 {
		goto q
	}
	if o == 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(i+255))) = uint8(ap)
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(H+256))))
	am = f8
	o = o + 4
	goto aP
aj:
	G = base.B2i32(n|aa == 0) & 1
	goto m
ak:
	ah = aa
	ai = ab
	aj = cr
	goto s
am:
	G = 0
	goto m
an:
	G = 1
	goto m
ao:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	if cv == 9 {
		goto z
	}
	if cv == 32 {
		goto z
	}
	goto ap
aO:
	cy = ak + 1
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy
	ak = cy
	goto aN
aQ:
	m.G0 = b + 1296
	Fn21688(m, c+4, fz)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	K = f
	goto aq
c:
	goto aQ
b:
	r = cP
aR:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch eV - 32 {
	case 0:
		goto aS
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		h = r
		goto f
	case 12:
		goto aT
	default:
	}
	if eV != 9 {
		h = r
		goto f
	}
aS:
	r = r + 1
	goto aR
aU:
	ba = b + 1040
	bb = 8697147
	if ba == 0 {
		goto aV
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if d2 != 0 {
		goto aW
	}
	d7 = bb
aX:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	be = base.B2i32(hk == 0)
E:
	if be != 0 {
		goto aY
	}
	bJ = b + 1040
	bK = 8739638
	if bJ == 0 {
		goto aZ
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if eJ != 0 {
		goto a0
	}
	eO = bK
a1:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	bN = base.B2i32(hX == 0)
F:
	if bN == 0 {
		goto b
	}
	bO = b + 16
	bP = 8779819
	if bO == 0 {
		goto a2
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if eP != 0 {
		goto a3
	}
	eU = bP
a4:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	bS = base.B2i32(h1 == 0)
G:
	if bS == 0 {
		goto b
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	h3 = h2 | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(h3)
	goto b
g:
	if fK != 0 {
		goto a5
	}
a6:
	d1 = 61
	he = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if he == 0 {
		f = d1
		goto c
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hf == 0 {
		goto a7
	}
a8:
	f = 0
	goto c
A:
	h = h + 1
	goto f
h:
	f9 = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(f9)
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ga != 61 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	cF = base.B2i32(v == 34)
	if v == 34 {
		goto a9
	}
	aq = j + 1
ba:
	if v == 34 {
		goto bb
	}
	cG = 1
bc:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(j+cG))))
	if cH == 0 {
		goto bd
	}
	ar = 1023
	as = aq
	at = 0
	au = cH
	k = b + 16
be:
	if ar != 0 {
		goto bf
	}
	cM = as
	cN = at
	cO = k
bg:
	if cN&1 != 0 {
		goto g
	}
	cP = cM
	cQ = cO
bh:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(cR)
	ay = b + 1040
	az = 8868879
	if ay == cR {
		goto bi
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if cS != 0 {
		goto bj
	}
	cX = az
bk:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	aC = base.B2i32(ge == 0)
H:
	if aC != 0 {
		goto bl
	}
	aD = b + 1040
	aE = 8840759
	if aD == 0 {
		goto bm
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if cZ != 0 {
		goto bn
	}
	c4 = aE
bo:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	aH = base.B2i32(gn == 0)
I:
	if aH != 0 {
		goto bp
	}
	aN = b + 1040
	aO = 8694943
	if aN == 0 {
		goto bq
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if dc != 0 {
		goto br
	}
	dh = aO
bs:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	aR = base.B2i32(gy == 0)
J:
	if aR != 0 {
		goto bt
	}
	aS = b + 1040
	aT = 8779907
	if aS == 0 {
		goto bu
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if dj != 0 {
		goto bv
	}
	do = aT
bw:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	aW = base.B2i32(gH == 0)
K:
	if aW != 0 {
		goto bx
	}
	aX = b + 1040
	aY = 8626196
	if aX == 0 {
		goto by
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if dq != 0 {
		goto bz
	}
	dv = aY
bA:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	a1 = base.B2i32(gQ == 0)
L:
	if a1 == 0 {
		goto aU
	}
	dw = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dw
	J = dw
bB:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dx == 9 {
		goto M
	}
	if dx == 32 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	a2 = b + 12
	a3 = b + 4
	gR = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = 0
	x = 0
bC:
	dy = x + gR
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if dz == 0 {
		goto N
	}
	if dz == 44 {
		goto N
	}
	dA = 1
	dB = x + dA
	if uint32(dB) <= 32 {
		x = dB
		goto bC
	}
	dC = dA
bD:
	dD = dC
bE:
	if dD != 0 {
		goto b
	}
	dE = 0
	a4 = dE
	dF = dE
bF:
	dG = b + 4
	dH = 8733714
	dI = Fn27955(m, dH)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if dI == gT {
		goto bG
	}
	dJ = 0
bH:
	if dJ != 0 {
		goto bI
	}
	dK = b + 4
	dL = 8459350
	dM = Fn27955(m, dL)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	if dM == gW {
		goto bJ
	}
	dN = 0
bK:
	a5 = base.B2i32(dN != 0) | a4
	a6 = dF
bL:
	dO = b + 12
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if gZ == 44 {
		goto bM
	}
	dQ = 5
bN:
	if dQ == 0 {
		goto bO
	}
bP:
	if a6&1 != 0 {
		goto bQ
	}
	if a5&1 == 0 {
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g9 = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[g9].(func(*base.Module, int32))(m, g8)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, _consts[94]))
	d0 = m.T0[hb].(func(*base.Module, int32) int32)(m, 8459350)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d0
	if d0 != 0 {
		goto b
	}
bR:
	f = 27
	goto c
B:
	cE = 252
	j = h + o + cE
	I = i + cE
	goto h
C:
	j = cB
	I = i + 253
	goto h
D:
	j = cC
	I = i + 254
	goto h
bS:
	j = cD
	I = i + 255
	goto h
q:
	goto bS
a9:
	aq = j + 2
	goto ba
bb:
	cG = 2
	goto bc
bd:
	cP = aq
	cQ = b + 16
	goto bh
bf:
	cI = 1
	cJ = ar - cI
	if at&cI != 0 {
		goto i
	}
	cK = au & 255
	switch cK - 10 {
	case 0, 3:
		goto bT
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 29, 30, 31, 32, 33:
		goto i
	case 24:
		goto bU
	case 34:
		goto bV
	default:
	}
	if cK != 92 {
		goto i
	}
	if v == 34 {
		w = cJ
		p = 1
		q = k
		goto j
	}
i:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(au)
	w = cJ
	p = 0
	q = k + 1
j:
	ax = as + 1
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cL != 0 {
		ar = w
		as = ax
		at = p
		au = cL
		k = q
		goto be
	}
	cM = ax
	cN = p
	cO = q
	goto bg
bT:
	aw = 0
	if cF == aw {
		w = aw
		p = aw
		q = k
		goto j
	}
	goto g
bU:
	av = 0
	if cF == av {
		goto g
	}
	w = av
	p = av
	q = k
	goto j
bV:
	if v == 34 {
		goto i
	}
	w = 0
	p = 0
	q = k
	goto j
bi:
	aC = base.B2i32(ay|az == 0)
	goto H
bj:
	aA = b + 1041
	aB = az
	cT = cS
bW:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[90]))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+uint32(_consts[90]))))
	if gb != gd {
		goto bX
	}
	cU = 1
	cV = aB + cU
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if cW != 0 {
		aA = aA + cU
		aB = cV
		cT = cW
		goto bW
	}
	cX = cV
	goto bk
bX:
	aC = 0
	goto H
bl:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gg = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[gg].(func(*base.Module, int32))(m, gf)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, _consts[94]))
	cY = m.T0[gi].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cY
	if cY != 0 {
		goto b
	}
	f = 27
	goto c
bm:
	aH = base.B2i32(aD|aE == 0)
	goto I
bn:
	aF = b + 1041
	aG = aE
	c0 = cZ
bY:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[90]))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+uint32(_consts[90]))))
	if gk != gm {
		goto bZ
	}
	c1 = 1
	c2 = aG + c1
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if c3 != 0 {
		aF = aF + c1
		aG = c2
		c0 = c3
		goto bY
	}
	c4 = c2
	goto bo
bZ:
	aH = 0
	goto I
bp:
	aI = b + 16
	aJ = 8779819
	if aI == 0 {
		goto b0
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if c5 != 0 {
		goto b1
	}
	da = aJ
b2:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	aM = base.B2i32(gs == 0)
O:
	if aM == 0 {
		goto b
	}
	db = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = db
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	gu = gt | db
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(gu)
	goto b
b0:
	aM = base.B2i32(aI|aJ == 0)
	goto O
b1:
	aK = b + 17
	aL = aJ
	c6 = c5
b3:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[90]))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+uint32(_consts[90]))))
	if gp != gr {
		goto b4
	}
	c7 = 1
	c8 = aL + c7
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if c9 != 0 {
		aK = aK + c7
		aL = c8
		c6 = c9
		goto b3
	}
	da = c8
	goto b2
b4:
	aM = 0
	goto O
bq:
	aR = base.B2i32(aN|aO == 0)
	goto J
br:
	aP = b + 1041
	aQ = aO
	dd = dc
b5:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[90]))))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+uint32(_consts[90]))))
	if gv != gx {
		goto b6
	}
	de = 1
	df = aQ + de
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if dg != 0 {
		aP = aP + de
		aQ = df
		dd = dg
		goto b5
	}
	dh = df
	goto bs
b6:
	aR = 0
	goto J
bt:
	gz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gA = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[gA].(func(*base.Module, int32))(m, gz)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, _consts[94]))
	di = m.T0[gC].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = di
	if di != 0 {
		goto b
	}
	f = 27
	goto c
bu:
	aW = base.B2i32(aS|aT == 0)
	goto K
bv:
	aU = b + 1041
	aV = aT
	dk = dj
b7:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[90]))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF)+uint32(_consts[90]))))
	if gE != gG {
		goto b8
	}
	dl = 1
	dm = aV + dl
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if dn != 0 {
		aU = aU + dl
		aV = dm
		dk = dn
		goto b7
	}
	do = dm
	goto bw
b8:
	aW = 0
	goto K
bx:
	gI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gJ = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[gJ].(func(*base.Module, int32))(m, gI)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, _consts[94]))
	dp = m.T0[gL].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dp
	if dp != 0 {
		goto b
	}
	f = 27
	goto c
by:
	a1 = base.B2i32(aX|aY == 0)
	goto L
bz:
	aZ = b + 1041
	a0 = aY
	dr = dq
b9:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[90]))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+uint32(_consts[90]))))
	if gN != gP {
		goto ca
	}
	ds = 1
	dt = a0 + ds
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if du != 0 {
		aZ = aZ + ds
		a0 = dt
		dr = du
		goto b9
	}
	dv = dt
	goto bA
ca:
	a1 = 0
	goto L
M:
	J = J + 1
	goto bB
cb:
	if x == 0 {
		goto cc
	}
	gS = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = gS
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(a2))) = dy
	dC = 0
	goto bD
N:
	goto cb
cc:
	dD = 2
	goto bE
bG:
	gU = *(*int32)(unsafe.Add(a, uint32(dG)))
	gV = Fn21887(m, gU, dH, dI)
	a = m.M
	dJ = base.B2i32(gV != 0)
	goto bH
bI:
	a5 = a4
	a6 = 1
	goto bL
bJ:
	gX = *(*int32)(unsafe.Add(a, uint32(dK)))
	gY = Fn21887(m, gX, dL, dM)
	a = m.M
	dN = base.B2i32(gY != 0)
	goto bK
bM:
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP + 1
	dQ = 0
	goto bN
bO:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a7 = g0
cd:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if base.B2i32(dR != 32)&base.B2i32(dR != 9) == 0 {
		goto ce
	}
	a8 = b + 12
	a9 = b + 4
	g1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = 0
	y = 0
cf:
	dT = y + g1
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if dU == 0 {
		goto P
	}
	if dU == 44 {
		goto P
	}
	dV = 1
	dW = y + dV
	if uint32(dW) <= 32 {
		y = dW
		goto cf
	}
	dX = dV
cg:
	dY = dX
ch:
	if dY == 0 {
		a4 = a5
		dF = a6
		goto bF
	}
	goto bP
ce:
	dS = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dS
	a7 = dS
	goto cd
ci:
	if y == 0 {
		goto cj
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = g2
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(a8))) = dT
	dX = 0
	goto cg
P:
	goto ci
cj:
	dY = 2
	goto ch
bQ:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g4 = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[g4].(func(*base.Module, int32))(m, g3)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, _consts[94]))
	dZ = m.T0[g6].(func(*base.Module, int32) int32)(m, 8733714)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dZ
	if dZ == 0 {
		goto bR
	}
	goto b
a5:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	if hd&1 == 0 {
		f = 61
		goto c
	}
	goto a6
a7:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if hg&1 != 0 {
		f = d1
		goto c
	}
	goto a8
aV:
	be = base.B2i32(ba|bb == 0)
	goto E
aW:
	bc = b + 1041
	bd = bb
	d3 = d2
ck:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+uint32(_consts[90]))))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+uint32(_consts[90]))))
	if hh != hj {
		goto cl
	}
	d4 = 1
	d5 = bd + d4
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if d6 != 0 {
		bc = bc + d4
		bd = d5
		d3 = d6
		goto ck
	}
	d7 = d5
	goto aX
cl:
	be = 0
	goto E
aY:
	hl = *(*int32)(unsafe.Add(a, uint32(cz)))
	hm = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[hm].(func(*base.Module, int32))(m, hl)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, _consts[94]))
	d8 = m.T0[ho].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = d8
	if d8 == 0 {
		goto cm
	}
	bf = b + 16
	bg = 8509598
	if bf == 0 {
		goto cn
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if d9 != 0 {
		goto co
	}
	ee = bg
cp:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	bj = base.B2i32(ht == 0)
Q:
	if bj != 0 {
		goto cq
	}
	bk = b + 16
	bl = 9175069
	if bk == 0 {
		goto cr
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if ef != 0 {
		goto cs
	}
	ek = bl
ct:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	bo = base.B2i32(hy == 0)
R:
	if bo != 0 {
		goto cu
	}
	bp = b + 16
	bq = 9171529
	if bp == 0 {
		goto cv
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if el != 0 {
		goto cw
	}
	eq = bq
cx:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	bt = base.B2i32(hD == 0)
S:
	if bt != 0 {
		goto cy
	}
	bu = b + 16
	bv = 9038766
	if bu == 0 {
		goto cz
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if er != 0 {
		goto cA
	}
	ew = bv
cB:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	by = base.B2i32(hI == 0)
T:
	if by != 0 {
		goto cC
	}
	bz = b + 16
	bA = 9171722
	if bz == 0 {
		goto cD
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if ex != 0 {
		goto cE
	}
	eC = bA
cF:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	bD = base.B2i32(hN == 0)
U:
	if bD != 0 {
		goto cG
	}
	bE = b + 16
	bF = 9038779
	if bE == 0 {
		goto cH
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if eD != 0 {
		goto cI
	}
	eI = bF
cJ:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	bI = base.B2i32(hS == 0)
V:
	if bI == 0 {
		goto cK
	}
	hT = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(hT)
	goto b
cm:
	f = 27
	goto c
cn:
	bj = base.B2i32(bf|bg == 0)
	goto Q
co:
	bh = b + 17
	bi = bg
	ea = d9
cL:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+uint32(_consts[90]))))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+uint32(_consts[90]))))
	if hq != hs {
		goto cM
	}
	eb = 1
	ec = bi + eb
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if ed != 0 {
		bh = bh + eb
		bi = ec
		ea = ed
		goto cL
	}
	ee = ec
	goto cp
cM:
	bj = 0
	goto Q
cq:
	hu = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(hu)
	goto b
cr:
	bo = base.B2i32(bk|bl == 0)
	goto R
cs:
	bm = b + 17
	bn = bl
	eg = ef
cN:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[90]))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+uint32(_consts[90]))))
	if hv != hx {
		goto cO
	}
	eh = 1
	ei = bn + eh
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if ej != 0 {
		bm = bm + eh
		bn = ei
		eg = ej
		goto cN
	}
	ek = ei
	goto ct
cO:
	bo = 0
	goto R
cu:
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(hz)
	goto b
cv:
	bt = base.B2i32(bp|bq == 0)
	goto S
cw:
	br = b + 17
	bs = bq
	em = el
cP:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[90]))))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+uint32(_consts[90]))))
	if hA != hC {
		goto cQ
	}
	en = 1
	eo = bs + en
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if ep != 0 {
		br = br + en
		bs = eo
		em = ep
		goto cP
	}
	eq = eo
	goto cx
cQ:
	bt = 0
	goto S
cy:
	hE = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(hE)
	goto b
cz:
	by = base.B2i32(bu|bv == 0)
	goto T
cA:
	bw = b + 17
	bx = bv
	es = er
cR:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(es)+uint32(_consts[90]))))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+uint32(_consts[90]))))
	if hF != hH {
		goto cS
	}
	et = 1
	eu = bx + et
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if ev != 0 {
		bw = bw + et
		bx = eu
		es = ev
		goto cR
	}
	ew = eu
	goto cB
cS:
	by = 0
	goto T
cC:
	hJ = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(hJ)
	goto b
cD:
	bD = base.B2i32(bz|bA == 0)
	goto U
cE:
	bB = b + 17
	bC = bA
	ey = ex
cT:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+uint32(_consts[90]))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[90]))))
	if hK != hM {
		goto cU
	}
	ez = 1
	eA = bC + ez
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if eB != 0 {
		bB = bB + ez
		bC = eA
		ey = eB
		goto cT
	}
	eC = eA
	goto cF
cU:
	bD = 0
	goto U
cG:
	hO = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(hO)
	goto b
cH:
	bI = base.B2i32(bE|bF == 0)
	goto V
cI:
	bG = b + 17
	bH = bF
	eE = eD
cV:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[90]))))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(hQ)+uint32(_consts[90]))))
	if hP != hR {
		goto cW
	}
	eF = 1
	eG = bH + eF
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if eH != 0 {
		bG = bG + eF
		bH = eG
		eE = eH
		goto cV
	}
	eI = eG
	goto cJ
cW:
	bI = 0
	goto V
cK:
	f = 61
	goto c
aZ:
	bN = base.B2i32(bJ|bK == 0)
	goto F
a0:
	bL = b + 1041
	bM = bK
	eK = eJ
cX:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+uint32(_consts[90]))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(hV)+uint32(_consts[90]))))
	if hU != hW {
		goto cY
	}
	eL = 1
	eM = bM + eL
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if eN != 0 {
		bL = bL + eL
		bM = eM
		eK = eN
		goto cX
	}
	eO = eM
	goto a1
cY:
	bN = 0
	goto F
a2:
	bS = base.B2i32(bO|bP == 0)
	goto G
a3:
	bQ = b + 17
	bR = bP
	eQ = eP
cZ:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+uint32(_consts[90]))))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+uint32(_consts[90]))))
	if hY != h0 {
		goto c0
	}
	eR = 1
	eS = bR + eR
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if eT != 0 {
		bQ = bQ + eR
		bR = eS
		eQ = eT
		goto cZ
	}
	eU = eS
	goto a4
c0:
	bS = 0
	goto G
aT:
	h = r + 1
	goto f
ar:
	h6 = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	if h6 <= 0 {
		goto t
	}
	goto as
at:
	N = base.B2i32(h9|B == 0) & 1
	goto n
au:
	bZ = B
	b0 = bT
	b1 = eX
	goto u
aw:
	N = 0
	goto n
ax:
	N = 1
	goto n
ay:
	il = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	if il <= 0 {
		goto v
	}
	goto az
p:
	if s == 0 {
		Q = t
		goto k
	}
	goto x
aA:
	P = base.B2i32(io|C == 0) & 1
	goto o
aB:
	b9 = C
	ca = b3
	cb = e4
	goto w
aD:
	P = 0
	goto o
aE:
	P = 1
	goto o
aF:
	iz = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	if iz <= 0 {
		goto y
	}
	goto aG
aH:
	ce = fc
	goto aI
aK:
	ff = cf + 1
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff
	cf = ff
	goto aJ
}
func Fn23719(m *base.Module, l0 int32, l1 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Z, l, bm, n, E, bn, aa, F, ab, ac, bo, bp, bq, br, bs, d int32
	var bt, bu, c, bv, bw, ad, ae, bx, G, af, ag, by, bz, ah, ai, bA int32
	var aj, H, ak, al, bB, bC, o, bD, am, I, an, ao, bE, ap, bF, bG int32
	var J, aq, bH, bI, bJ, bK, bL, ar, as, K, at, au, bM, av, bN, bO int32
	var L, aw, bP, bQ, bR, bS, f, bT, g, bU, r, bV, bW, e, bX, b int32
	var s, bY, h, bZ, b0, b1, t, b2, b3, b4, b5, b6, b7, ax, b8, ay int32
	var az, b9, u, ca, i, cb, cc, cd, v, ce, cf, cg, ch, ci, cj, aA int32
	var ck, aB, aC, cl, p, cm, cn, co, cp, cq, N, cr, cs, ct, q, cu int32
	var cv, cw, cx, cy, O, cz, cA, cB, P, aD, cC, Q, aE, cD, cE, cF int32
	var aF, cG, cH, aG, cI, cJ, aH, cK, cL, aI, cM, cN, aJ, cO, cP, aK int32
	var cQ, cR, aL, cS, cT, aM, cU, cV, aN, cW, cX, aO, cY, cZ, aP, c0 int32
	var c1, aQ, c2, c3, aR, c4, c5, aS, c6, c7, aT, c8, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, aU, w, R, x, aV, aW, dC int32
	var dD, dE, dF, aX, dG, dH, dI, dJ, dK, aY, dL, dM, aZ, y, S, z int32
	var a0, a1, a2, dN, T int32
	var dO, dP, dQ, U, a3, dR, dS, dT, dU, dV, j, a4, k, a5 int64
	var dW, a6, dX, a7, dY, a8, a9, ba, bb, bc, bd, be, bf, dZ, A, B float64
	var d0, bg, bh, bi, V, W, d1, d2, C, D, d3, bj, bk, bl, X, Y float64
	_, _ = b9, cl
	Z = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == bm {
		goto r
	}
s:
	d = Fn25405(m, 192)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if d != 0 {
		goto t
	}
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a2 + 1
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(dN+a2<<2))) = d
	T = d
i:
	return T
r:
	if l == 8 {
		goto v
	}
	n = l << 1
w:
	if n <= 0 {
		T = Z
		goto i
	}
	E = Fn25405(m, n<<2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if E == 0 {
		T = Z
		goto i
	}
	if l <= 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l < aa {
		goto x
	}
	F = aa
y:
	if F < n {
		goto z
	}
	ab = n
A:
	ac = ab << 2
	if ac == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, E, bo, ac)
j:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bp != 0 {
		goto B
	}
C:
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	goto s
v:
	n = 32
	goto w
a:
	return 0
x:
	F = l
	goto y
z:
	ab = F
	goto A
B:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25407(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto C
t:
	bu = m.G0
	c = bu - 128
	m.G0 = c
	Fn23428(m, c - -64, l1, l4)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn23428(m, c, l2, l4)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dO
	ad = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ae
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(bx)
	G = c + 84
	if G == ad {
		goto D
	}
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = G
k:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bz
	dP = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = dQ
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = ai
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(bA)
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aj
	H = c + 20
	if H == ah {
		goto E
	}
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
l:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = bC
	U = 0
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = U
	a3 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = a3
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = a3
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = U
	dR = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = dR
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = U
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	Fn24872(m, o)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < am {
		goto F
	}
G:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bH != 0 {
		goto H
	}
I:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+116))
	Fn24872(m, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if 0 < ar {
		goto J
	}
K:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if bP != 0 {
		goto L
	}
M:
	bS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bS {
		goto d
	}
	f = d + 16
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if bT != 2 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65804
d:
	m.G0 = c + 128
	goto u
D:
	af = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = af
	ag = ae << 2
	if ag == 0 {
		goto k
	}
	base.MemoryCopy(m, af, G, ag)
	goto k
E:
	ak = d + 100
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ak
	al = ai << 2
	if al == 0 {
		goto l
	}
	base.MemoryCopy(m, ak, H, al)
	goto l
F:
	I = o
	an = 0
	ao = am
P:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(bE+I)))
	if ap != 0 {
		goto Q
	}
	J = ao
R:
	aq = an + 1
	if aq < J {
		I = I + 4
		an = aq
		ao = J
		goto P
	}
	goto G
Q:
	Fn24872(m, ap)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = bG
	goto R
H:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn25407(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto I
J:
	as = 0
	K = as
	at = as
	au = ar
S:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+72))
	av = *(*int32)(unsafe.Add(a, uint32(bM+K)))
	if av != 0 {
		goto T
	}
	L = au
U:
	aw = at + 1
	if aw < L {
		K = K + 4
		at = aw
		au = L
		goto S
	}
	goto K
T:
	Fn24872(m, av)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+68))
	L = bO
	goto U
L:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	Fn25407(m, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto M
V:
	r = Fn24985(m, f, g, l3, l4)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bW {
		goto d
	}
	if r == 2 {
		goto W
	}
	e = d + 8
	bX = m.G0
	b = bX - 288
	m.G0 = b
	s = b + 280
	bY = m.G0
	h = bY - 32
	m.G0 = h
	bZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bZ {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b0 != 0 {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b2 == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if b3 != 1 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if b4 == 30 {
		goto m
	}
e:
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
f:
	m.G0 = h + 32
	u = b + 272
	ca = m.G0
	i = ca - 32
	m.G0 = i
	cb = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cb {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if cc != 0 {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	v = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ce == 0 {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if cf != 1 {
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cg == 30 {
		goto n
	}
g:
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
h:
	m.G0 = i + 32
	p = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if p == 0 {
		goto X
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+280))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+136))
	Fn24872(m, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	N = Fn25405(m, p+1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = N
	if N == 0 {
		goto o
	}
	if p != 0 {
		goto Y
	}
Z:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+136))
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(cs+p))) = uint8(ct)
o:
	q = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if q == 0 {
		goto aa
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+272))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+140))
	Fn24872(m, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	O = Fn25405(m, q+1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = O
	if O == 0 {
		goto p
	}
	if q != 0 {
		goto ab
	}
ac:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+140))
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(cA+q))) = uint8(cB)
p:
	P = *(*int32)(unsafe.Add(a, uint32(e)+136))
	aD = 0
	cC = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if base.B2i32(P == aD) != base.B2i32(cC != aD) {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
c:
	m.G0 = b + 288
	goto d
N:
	g = d + 80
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if bU != 2 {
		goto V
	}
	goto O
W:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65804
	goto d
m:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b5
	dS = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dS
	b6 = Fn23607(m, h+16)
	a = m.M
	b7 = Fn25967(m, h+8, b6)
	a = m.M
	dT = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*int64)(unsafe.Add(a, uint32(h))) = dT
	ax = Fn24973(m, l3, h, l4)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < b8 {
		goto af
	}
	if ax == 0 {
		goto ag
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if ay != 0 {
		goto ah
	}
	az = 9355702
ai:
	b9 = Fn25967(m, s, az)
	a = m.M
	goto f
af:
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto f
ag:
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto f
ah:
	az = ay
	goto ai
n:
	ch = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ch
	dU = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dU
	ci = Fn23607(m, i+16)
	a = m.M
	cj = Fn25967(m, i+8, ci)
	a = m.M
	dV = *(*int64)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(i))) = dV
	aA = Fn24973(m, l3, i, l4)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ck {
		goto aj
	}
	if aA == 0 {
		goto ak
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if aB != 0 {
		goto al
	}
	aC = 9355702
am:
	cl = Fn25967(m, u, aC)
	a = m.M
	goto h
aj:
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	goto h
ak:
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto h
al:
	aC = aB
	goto am
X:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+136))
	Fn24872(m, cm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = 0
	goto o
Y:
	base.MemoryCopy(m, N, co, p)
	goto Z
aa:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+140))
	Fn24872(m, cu)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = 0
	goto p
ab:
	base.MemoryCopy(m, O, cw, q)
	goto ac
an:
	if P == 0 {
		goto ao
	}
	if Q != 0 {
		goto c
	}
ap:
	if r != 1 {
		goto aq
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = k
	a5 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	if P != 0 {
		goto ar
	}
	aZ = f
as:
	Fn24988(m, b+184, aZ, l3, l4)
	a = m.M
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+192))
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+184))
	y = b + 212
	S = -120
	C = d2
	D = d1
at:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		goto au
	}
	X = C
	Y = D
av:
	a1 = S + 8
	if a1 != 0 {
		y = y + 4
		S = a1
		C = X
		D = Y
		goto at
	}
	*(*float64)(unsafe.Add(a, uint32(e)+152)) = Y
	*(*float64)(unsafe.Add(a, uint32(e)+144)) = X
	goto c
ad:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+140))
	aE = 0
	cD = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if base.B2i32(Q == aE)^base.B2i32(cD != aE) != 0 {
		goto an
	}
	goto ae
ao:
	if Q != 0 {
		goto ap
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = j
	a4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	Fn24988(m, b+96, f, l3, l4)
	a = m.M
	Fn24988(m, b+8, g, l3, l4)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(b)+268))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aF = cE + cF
	cG = *(*int32)(unsafe.Add(a, uint32(b)+264))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aG = cG + cH
	cI = *(*int32)(unsafe.Add(a, uint32(b)+260))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aH = cI + cJ
	cK = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aI = cK + cL
	cM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aJ = cM + cN
	cO = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aK = cO + cP
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aL = cQ + cR
	cS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aM = cS + cT
	cU = *(*int32)(unsafe.Add(a, uint32(b)+236))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aN = cU + cV
	cW = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aO = cW + cX
	cY = *(*int32)(unsafe.Add(a, uint32(b)+228))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aP = cY + cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aQ = c0 + c1
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aR = c2 + c3
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aS = c4 + c5
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aT = c6 + c7
	dW = *(*float64)(unsafe.Add(a, uint32(b)+192))
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+104))
	dX = *(*float64)(unsafe.Add(a, uint32(b)+184))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dY = *(*float64)(unsafe.Add(a, uint32(b)+112))
	switch r {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65804
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aU
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+24))
	w = b + 212
	R = -120
	A = base.F64_mul(base.F64_mul(a7, dX), be)
	B = base.F64_mul(base.F64_mul(a6, dW), bf)
ay:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		goto az
	}
	V = A
	W = B
aA:
	aW = R + 8
	if aW != 0 {
		w = w + 4
		R = aW
		A = V
		B = W
		goto ay
	}
	*(*float64)(unsafe.Add(a, uint32(e)+152)) = W
	*(*float64)(unsafe.Add(a, uint32(e)+144)) = V
	dC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dC {
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	if dD != 0 {
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dE != 0 {
		goto aB
	}
aC:
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	if dI != 0 {
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dJ != 0 {
		goto aD
	}
aE:
	*(*float64)(unsafe.Add(a, uint32(e)+168)) = base.F64_div(base.F64_mul(dZ, bc), bd)
	*(*float64)(unsafe.Add(a, uint32(e)+160)) = base.F64_div(base.F64_mul(a6, dY), a7)
b:
	*(*uint8)(unsafe.Add(a, uint32(e)+176)) = uint8(base.B2i32(r == 0))
	goto c
ax:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aT - dn
	do = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aS - do
	dp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aR - dp
	dq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aQ - dq
	dr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aP - dr
	ds = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aO - ds
	dt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aN - dt
	du = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aM - du
	ba = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bb = *(*float64)(unsafe.Add(a, uint32(b)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aL - dv
	dw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aK - dw
	dx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aJ - dx
	dy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aI - dy
	dz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aH - dz
	dA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aG - dA
	dB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aU = aF - dB
	bc = bb
	bd = ba
	be = bb
	bf = ba
	goto q
aw:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c8 + aT
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c9 + aS
	da = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = da + aR
	db = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = db + aQ
	dc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dc + aP
	dd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dd + aO
	de = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = de + aN
	df = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = df + aM
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+16))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dg + aL
	dh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dh + aK
	di = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = di + aJ
	dj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dj + aI
	dk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dk + aH
	dl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dl + aG
	dm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aU = dm + aF
	bc = a8
	bd = a9
	be = a9
	bf = a8
	goto q
az:
	d0 = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[95])))
	aV = x >> 31
	bg = Fn27848(m, d0, base.F64_convert_i32_u(x^aV-aV))
	a = m.M
	if x < 0 {
		goto aF
	}
	bh = base.F64_mul(A, bg)
	bi = B
aG:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	V = bh
	W = bi
	goto aA
aF:
	bh = A
	bi = base.F64_mul(B, bg)
	goto aG
aB:
	dF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if dG != 1 {
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if dH != 30 {
		goto b
	}
	goto aC
aD:
	dK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if dL != 1 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if dM != 30 {
		goto b
	}
	goto aE
aq:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65804
	goto c
ar:
	aZ = g
	goto as
au:
	d3 = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[95])))
	a0 = z >> 31
	bj = Fn27848(m, d3, base.F64_convert_i32_u(z^a0-a0))
	a = m.M
	if z < 0 {
		goto aH
	}
	bk = base.F64_mul(C, bj)
	bl = D
aI:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	X = bk
	Y = bl
	goto av
aH:
	bk = C
	bl = base.F64_mul(D, bj)
	goto aI
}
func Fn25012(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c6, d, c7, al, c8, c9, da, aX, db, dc, aY, dd, am, de, aZ int32
	var a0, a1, df, e, dg, dh, di, dj, dk, dl, dm, dn, do, b, dp, dq int32
	var a2, j, W, an, t, a3, a4, a5, ao, a6, dr, ds, a7, dt, a8, du int32
	var a9, ba, ap, aq, ar, bb, bc, f, X, g, Y, bd, be, dv, as, dw int32
	var bf, dx, dy, bg, bh, dz, bi, at, dA, D, bj, bk, bl, bm, bn, bo int32
	var au, av, bp, bq, br, bs, r, k, bt, bu, bv, Z, bw, bx, l, by int32
	var bz, aw, dB, dC, dD, bA, bB, dE, bC, bD, aa, E, n, s, dF, dG int32
	var bE, F, ab, ax, bF, bG, ay, dH, bH, dI, dJ, bI, bJ, dK, bK, bL int32
	var o, bM, u, G, dL, ac, bN, dM, bO, bP, az, dN, bQ, dO, dP, bR int32
	var bS, dQ, dR, bT, w, aA, dS, p, h, c, dT, bU, bV, bW, H, aB int32
	var dU, dV, dW, dX, dY, ad, dZ, bX, d0, bY, aC, bZ, b0, b1, b2, d1 int32
	var d2, b3, d3, d4, d5, aD, d6, d7, aE, d8, d9, x, I, ea, eb, ec int32
	var ed, ee, b4, b5, b6, J, b7, b8, K, ef, eg, eh, ei, b9, ej, ek int32
	var ca, cb, L, cc, ae, cd, el, em, en, eo, q, y, aF, ep, ce, cf int32
	var cg, N, aG, eq, er, es, et, eu, af, ev, ch, ew, ci, aH, cj, ck int32
	var cl, cm, ex, ey, cn, ez, eA, eB, aI, eC, eD, co, aJ, cp, cq, cr int32
	var O, aK, eE, eF, eG, eH, eI, ag, eJ, cs, eK, ct, aL, cu, cv, cw int32
	var cx, eL, eM, cy, eN, eO, cz, aM, eP, eQ, eR, aN, z, cA, cB, eS int32
	var cC, aO, i, aP, cD, cE, cF, P, aQ, eT, eU, eV, eW, eX, ah, eY int32
	var cG, eZ, cH, aR, cI, cJ, cK, cL, e0, e1, cM, e2, e3, e4, aS, e5 int32
	var e6, aT, e7, cN, e8, e9, cO, cP, cQ, cR, A, B, Q, R, S, cS int32
	var fa, cT, cU, cV, T, cW, cX, ai, cY, fb, aj, cZ, c0, fc, aU, fd int32
	var fe, ff, c1, fg, fh, c2 int32
	var fi, ak, fj, c3, U, c4, V, fk, aV, fl, c5, v, aW, fm, fn, fo int64
	C = 0
	c6 = m.G0
	d = c6 - 16
	m.G0 = d
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C < c7 {
		goto K
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	am = Fn24197(m, dd)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aZ = -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aZ
	a0 = d + 8
	a1 = d + 4
	df = m.G0
	e = df - 1568
	m.G0 = e
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dg {
		aj = C
		goto k
	}
	if am < 0 {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dh == 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if dj < am {
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dk != 0 {
		goto L
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	aj = C
k:
	m.G0 = e + 1568
	if aj != 0 {
		goto M
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(aU)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+28)))
	if fe != 0 {
		goto N
	}
	c1 = 0
O:
	Fn25006(m, fd, c1, d+12)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fh {
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c2 <= 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c2
f:
	m.G0 = d + 16
	return
K:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(al)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+28)))
	if c9 != 0 {
		goto P
	}
	aX = 0
Q:
	Fn25006(m, c8, aX, d+12)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dc {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aY <= 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aY
	goto f
P:
	da = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aX = da
	goto Q
a:
	return
L:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	if dl == 0 {
		goto R
	}
S:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	Fn25006(m, dn, am, l1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	b = Fn25015(m, e, l0, l1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dq {
		ai = C
		goto m
	}
	a2 = -1
	j = C
	W = a2
	an = 1
	t = a2
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+1540))
	a4 = base.I32_rem_s(j, a3)
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if base.B2i32(j < a5)&base.B2i32(ao <= j) == 0 {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	if ap == 0 {
		goto w
	}
	aq = ap
	ar = ap + a4<<4
V:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	if 0 < bb {
		goto W
	}
	bv = bb
	Z = aq
	bw = 0
	V = 0
X:
	bx = bv + bw
	l = bx + j
	by = *(*int32)(unsafe.Add(a, uint32(b)+1540))
	bz = base.I32_rem_s(l-1, by)
	aw = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if l <= aw {
		goto x
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	if dB < l {
		goto x
	}
	aa = Z
	E = Z + bz<<4
Y:
	n = *(*int32)(unsafe.Add(a, uint32(E)+8))
	s = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(l0)))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(dF)+10)))
	if dG != 0 {
		goto Z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+1540))
	bP = base.I32_rem_s(l, bO)
	az = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if l < az {
		goto y
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	if dN <= l {
		goto y
	}
	w = aa + bP<<4
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aA != dS {
		p = w
		h = 1
		c = aA
		goto b
	}
	fn = *(*int64)(unsafe.Add(a, uint32(w)))
	p = w
	h = base.B2i32(fn == 9223372036854775807)
	c = aA
b:
	dT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dT {
		Q = h
		R = s
		S = t
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	if bV != 0 {
		aD = bV
		goto z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	if bW != 0 {
		aD = bW
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	aB = 0
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dU <= aB {
		goto ab
	}
	b0 = 0
ac:
	b1 = b0
ad:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(b2)))
	d2 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = Fn26019(m, b1, d1, d2, l1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = b3
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < d5 {
		Q = h
		R = s
		S = t
		goto h
	}
	aD = b3
z:
	d6 = Fn26027(m, aD, s)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6&255 != 0 {
		goto ae
	}
	aE = 0
af:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < d8 {
		Q = aE
		R = s
		S = t
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	x = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	ea = *(*int32)(unsafe.Add(a, uint32(I)))
	if ea == 0 {
		q = x
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if eb <= c {
		q = x
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if ec != 0 {
		q = x
		goto c
	}
	fo = *(*int64)(unsafe.Add(a, uint32(p)))
	if uint64(fo) < 281474976710656 {
		q = x
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if c < ed {
		q = x
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ee <= c {
		q = x
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+3116))
	b5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if b5 <= c {
		K = -1
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b6+c<<1))))
	if J&64512 != 55296 {
		K = J
		goto j
	}
	b7 = c + 1
	if b7 == b5 {
		K = J
		goto j
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b6+b7<<1))))
	if b8&64512 != 56320 {
		K = J
		goto j
	}
	K = J<<10 + b8 - 56613888
j:
	ef = *(*int32)(unsafe.Add(a, uint32(b4)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+60))
	eh = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, b4, K)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh != 0 {
		q = 0
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+3116))
	ej = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c <= 0 {
		goto ag
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	ca = 1
	cb = ek + c<<(uint(ca)%32)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(cb-2))))
	if c == ca {
		ae = L
		goto n
	}
	if L&64512 != 56320 {
		ae = L
		goto n
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb-4))))
	if cc&64512 != 55296 {
		ae = L
		goto n
	}
	ae = L + cc<<10 - 56613888
n:
	cd = ae
ah:
	el = *(*int32)(unsafe.Add(a, uint32(b9)))
	em = *(*int32)(unsafe.Add(a, uint32(el)+64))
	en = m.T0[em].(func(*base.Module, int32, int32) int32)(m, b9, cd)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	q = base.B2i32(en == 0)
c:
	if s == d9 {
		goto ai
	}
	y = aE
aj:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c <= n {
		goto ak
	}
	ep = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ep == n {
		goto al
	}
	aJ = aF
am:
	if 0 < aJ {
		aN = aJ
		z = n
		goto A
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	if cq != 0 {
		aM = cq
		goto B
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if cr != 0 {
		aM = cr
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	aK = 0
	eE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eE <= aK {
		goto an
	}
	cv = 0
ao:
	cw = cv
ap:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	eL = *(*int32)(unsafe.Add(a, uint32(cx)))
	eM = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	cy = Fn26019(m, cw, eL, eM, l1)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cz {
		aN = cz
		z = n
		goto A
	}
	aM = cy
B:
	eP = Fn26026(m, aM, n)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = eR
	z = eP
A:
	if z < c {
		goto aq
	}
	cA = c
ar:
	if q&1 != 0 {
		goto as
	}
	cB = cA
at:
	eS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if eS <= z {
		goto au
	}
	cC = c
av:
	aO = aN
	i = cC
C:
	if 0 < aO {
		A = y
		B = i
		goto g
	}
	if q != 0 {
		goto aw
	}
	cN = y
ax:
	e8 = Fn25018(m, l0, s, i)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if cN != 0 {
		goto ay
	}
	cO = 0
az:
	if cO != 0 {
		goto aA
	}
	cP = s
	cQ = i
aB:
	cR = 1
	j = j + cR
	W = cP
	an = an + cR
	t = cQ
	goto T
R:
	Fn25014(m, l0, l1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto S
m:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	if cY == b {
		aj = ai
		goto k
	}
	Fn25407(m, cY)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	aj = ai
	goto k
D:
	if a0 != 0 {
		goto aC
	}
aD:
	if a1 == 0 {
		ai = T
		goto m
	}
	if T != 0 {
		goto aE
	}
	cX = -1
aF:
	*(*int32)(unsafe.Add(a, uint32(a1))) = cX
	ai = T
	goto m
h:
	cS = 0
	fa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fa <= cS {
		goto aG
	}
	cT = cS
aH:
	cU = R
	cV = S
	T = cT
	goto D
g:
	Q = A
	R = s
	S = B
	goto h
aA:
	A = 1
	B = i
	goto g
W:
	bc = 0
	f = bc
	X = aq
	g = bc
aI:
	Y = g + j + f
	bd = *(*int32)(unsafe.Add(a, uint32(b)+1540))
	be = base.I32_rem_s(Y, bd)
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	ak = *(*int64)(unsafe.Add(a, uint32(dv+f<<3)))
	as = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if Y < as {
		goto E
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	if dw <= Y {
		goto E
	}
	fj = *(*int64)(unsafe.Add(a, uint32(X+be<<4)))
	at = X
	U = fj
aJ:
	if U == ak {
		r = f
		k = g
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(dA)+10)))
	if D == 0 {
		goto i
	}
	c4 = 32
	bj = base.I32_wrap_i64(int64(uint64(U) >> (uint(c4) % 64)))
	bk = -65536
	bl = bj & bk
	bm = base.I32_wrap_i64(int64(uint64(ak) >> (uint(c4) % 64)))
	bn = bm & bk
	if bl != bn {
		goto aK
	}
	bo = 65535
	au = bj & bo
	av = bm & bo
	if au != av {
		goto aL
	}
	bp = -65536
	bq = base.I32_wrap_i64(U) & bp
	br = base.I32_wrap_i64(ak) & bp
	if bq == br {
		r = f
		k = g
		goto d
	}
	if br == 327680 {
		r = f
		k = g
		goto d
	}
	if base.B2i32(D == 4)&base.B2i32(bq == 327680) == 0 {
		goto i
	}
	r = f
	k = g
d:
	bt = r + 1
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	if bt < bu {
		f = bt
		X = at
		g = k
		goto aI
	}
	bv = bu
	Z = at
	bw = k
	V = ak
	goto X
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	cU = W
	cV = t
	T = 0
	goto D
U:
	if a5 != j {
		goto w
	}
	a6 = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = a6
	if a3 <= a6-ao {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(e)+1564)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(b)+1556))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+3124))
	a7 = a4 << 4
	dt = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	a8 = a7 + dt
	fi = Fn25003(m, ds, a8+8, a8+12, e+1564)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	ba = a9 + a7
	*(*int64)(unsafe.Add(a, uint32(ba))) = fi
	aq = a9
	ar = ba
	goto V
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = ao + 1
	goto aN
E:
	bf = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = bf
	if bd <= bf-as {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(e)+1564)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(b)+1556))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+3124))
	bg = be << 4
	bh = X + bg
	c3 = Fn25003(m, dy, bh+8, bh+12, e+1564)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(bi+bg))) = c3
	at = bi
	U = c3
	goto aJ
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = as + 1
	goto aP
F:
	r = f
	k = g - 1
	goto d
i:
	if U != 9223372036854775807 {
		cP = W
		cQ = t
		goto aB
	}
	Q = 0
	R = W
	S = t
	goto h
G:
	bs = 1
	r = f - bs
	k = g + bs
	goto d
aK:
	if bl == 0 {
		goto G
	}
	if bn != 0 {
		goto i
	}
	if D != 4 {
		goto i
	}
	goto F
aL:
	if au == 0 {
		goto G
	}
	if base.B2i32(av == 0)&base.B2i32(D == 4) != 0 {
		goto F
	}
	if av == 5 {
		r = f
		k = g
		goto d
	}
	if base.B2i32(D == 4)&base.B2i32(au == 5) != 0 {
		r = f
		k = g
		goto d
	}
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = l
	if by <= l-aw {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(e)+1564)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(b)+1556))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+3124))
	bA = bz << 4
	bB = Z + bA
	fk = Fn25003(m, dD, bB+8, bB+12, e+1564)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	bD = bC + bA
	*(*int64)(unsafe.Add(a, uint32(bD))) = fk
	aa = bC
	E = bD
	goto Y
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = aw + 1
	goto aR
Z:
	aV = int64(uint64(V) >> 32)
	bE = base.I32_wrap_i64(V) & -65536
	F = bx + an
	ab = aa
aS:
	ax = F - 1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+1540))
	bG = base.I32_rem_s(ax, bF)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if ax < ay {
		goto H
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+1548))
	if dH <= ax {
		goto H
	}
	bH = ab + bG<<4
	fl = *(*int64)(unsafe.Add(a, uint32(bH)))
	o = bH
	bM = ab
	v = fl
aT:
	u = *(*int32)(unsafe.Add(a, uint32(o)+8))
	G = base.B2i32(v == 9223372036854775807)
	if v == 9223372036854775807 {
		p = o
		h = G
		c = u
		goto b
	}
	if uint64(v) <= 281474976710655 {
		goto aU
	}
	dM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = o
	h = base.B2i32(u != dM)
	c = u
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = F
	if bF <= F-ay {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(e)+1564)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(b)+1556))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+3124))
	bI = bG << 4
	bJ = ab + bI
	c5 = Fn25003(m, dJ, bJ+8, bJ+12, e+1564)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	bL = bK + bI
	*(*int64)(unsafe.Add(a, uint32(bL))) = c5
	o = bL
	bM = bK
	v = c5
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = ay + 1
	goto aW
aU:
	if v == V {
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(dL)+10)))
	if ac == 0 {
		p = o
		h = G
		c = u
		goto b
	}
	if 281474976710655 < uint64(V) {
		goto e
	}
	aW = int64(uint64(v) >> 32)
	if aV != aW {
		goto aX
	}
	bN = base.I32_wrap_i64(v) & -65536
	if bN == bE {
		goto e
	}
	if bE == 327680 {
		goto e
	}
	if base.B2i32(bN == 327680)&base.B2i32(ac == 4) == 0 {
		p = o
		h = G
		c = u
		goto b
	}
e:
	F = F + 1
	ab = bM
	goto aS
aX:
	if aW == 0 {
		goto e
	}
	if base.B2i32(aV == 0)&base.B2i32(ac == 4) != 0 {
		p = o
		h = G
		c = u
		goto b
	}
	if aV == 5 {
		goto e
	}
	if base.B2i32(ac == 4)&base.B2i32(aW == 5) != 0 {
		goto e
	}
	p = o
	h = G
	c = u
	goto b
y:
	bQ = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = bQ
	if bO <= bQ-az {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(e)+1564)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(b)+1556))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+3124))
	bR = bP << 4
	bS = aa + bR
	fm = Fn25003(m, dP, bS+8, bS+12, e+1564)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+1536))
	bT = dR + bR
	*(*int64)(unsafe.Add(a, uint32(bT))) = fm
	w = bT
	goto aa
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = az + 1
	goto aZ
ab:
	dV = *(*int32)(unsafe.Add(a, uint32(H)))
	if dV != 23934216 {
		goto a0
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dW {
		aC = aB
		goto o
	}
	switch int32(1) {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	bZ = 0
a3:
	b0 = bZ
	goto ac
a0:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	b1 = 0
	goto ad
o:
	bZ = aC
	goto a3
p:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if dZ == 0 {
		aC = aB
		goto o
	}
	bX = Fn25517(m, ad)
	a = m.M
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if d0 != 0 {
		goto a4
	}
	bY = 8454269
a5:
	aC = bY
	goto o
a6:
	dY = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ad = dY + 88
	goto p
a2:
	ad = H + 20
	goto p
a1:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(H)+60)))
	if dX == 0 {
		goto a6
	}
	ad = H + 20
	goto p
a4:
	bY = bX
	goto a5
ae:
	aE = h
	goto af
ag:
	cd = -1
	goto ah
ai:
	y = 0
	goto aj
ak:
	aO = aF
	i = c
	goto C
al:
	if 0 < aF {
		A = y
		B = n
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	if cf != 0 {
		aI = cf
		goto I
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if cg != 0 {
		aI = cg
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	aG = 0
	eq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eq <= aG {
		goto a7
	}
	ck = 0
a8:
	cl = ck
a9:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	ex = *(*int32)(unsafe.Add(a, uint32(cm)))
	ey = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	cn = Fn26019(m, cl, ex, ey, l1)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eA)+12)) = cn
	eB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eB {
		A = y
		B = n
		goto g
	}
	aI = cn
I:
	eC = Fn26027(m, aI, n)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eC != 0 {
		aO = co
		i = n
		goto C
	}
	aJ = co
	goto am
a7:
	er = *(*int32)(unsafe.Add(a, uint32(N)))
	if er != 23934216 {
		goto ba
	}
	es = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < es {
		aH = aG
		goto q
	}
	switch int32(1) {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	cj = 0
bd:
	ck = cj
	goto a8
ba:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	cl = 0
	goto a9
q:
	cj = aH
	goto bd
r:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if ev == 0 {
		aH = aG
		goto q
	}
	ch = Fn25517(m, af)
	a = m.M
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if ew != 0 {
		goto be
	}
	ci = 8454269
bf:
	aH = ci
	goto q
bg:
	eu = *(*int32)(unsafe.Add(a, uint32(N)+12))
	af = eu + 88
	goto r
bc:
	af = N + 20
	goto r
bb:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(N)+60)))
	if et == 0 {
		goto bg
	}
	af = N + 20
	goto r
be:
	ci = ch
	goto bf
an:
	eF = *(*int32)(unsafe.Add(a, uint32(O)))
	if eF != 23934216 {
		goto bh
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eG {
		aL = aK
		goto s
	}
	switch int32(1) {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	cu = 0
bk:
	cv = cu
	goto ao
bh:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	cw = 0
	goto ap
s:
	cu = aL
	goto bk
t:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if eJ == 0 {
		aL = aK
		goto s
	}
	cs = Fn25517(m, ag)
	a = m.M
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if eK != 0 {
		goto bl
	}
	ct = 8454269
bm:
	aL = ct
	goto s
bn:
	eI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ag = eI + 88
	goto t
bj:
	ag = O + 20
	goto t
bi:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(O)+60)))
	if eH == 0 {
		goto bn
	}
	ag = O + 20
	goto t
bl:
	ct = cs
	goto bm
aq:
	cA = z
	goto ar
as:
	cB = z
	goto at
au:
	cC = cB
	goto av
aw:
	if i <= c {
		goto bo
	}
	aP = 0
bp:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	if cE != 0 {
		aS = cE
		goto J
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	if cF != 0 {
		aS = cF
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	aQ = 0
	eT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eT <= aQ {
		goto bq
	}
	cJ = 0
br:
	cK = cJ
bs:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)))
	e0 = *(*int32)(unsafe.Add(a, uint32(cL)))
	e1 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cM = Fn26019(m, cK, e0, e1, l1)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e3)+12)) = cM
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < e4 {
		A = aP
		B = i
		goto g
	}
	aS = cM
J:
	e5 = Fn26027(m, aS, i)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5&255 != 0 {
		goto bt
	}
	aT = 0
bu:
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < e7 {
		A = aT
		B = i
		goto g
	}
	cN = aT
	goto ax
bo:
	aP = y
	goto bp
bq:
	eU = *(*int32)(unsafe.Add(a, uint32(P)))
	if eU != 23934216 {
		goto bv
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eV {
		aR = aQ
		goto u
	}
	switch int32(1) {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	cI = 0
by:
	cJ = cI
	goto br
bv:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	cK = 0
	goto bs
u:
	cI = aR
	goto by
v:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if eY == 0 {
		aR = aQ
		goto u
	}
	cG = Fn25517(m, ah)
	a = m.M
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if eZ != 0 {
		goto bz
	}
	cH = 8454269
bA:
	aR = cH
	goto u
bB:
	eX = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ah = eX + 88
	goto v
bx:
	ah = P + 20
	goto v
bw:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(P)+60)))
	if eW == 0 {
		goto bB
	}
	ah = P + 20
	goto v
bz:
	cH = cG
	goto bA
bt:
	aT = aP
	goto bu
ay:
	cO = e8
	goto az
aG:
	cT = Q
	goto aH
aC:
	if T != 0 {
		goto bC
	}
	cW = -1
bD:
	*(*int32)(unsafe.Add(a, uint32(a0))) = cW
	goto aD
bC:
	cW = cU
	goto bD
aE:
	cX = cV
	goto aF
M:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(cZ)+20)) = c0
	fc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cZ)+24)) = fc - c0
	goto f
N:
	ff = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	c1 = ff
	goto O
}
func Fn26247(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, d, aM, dD, f, dE, w, dF, bC, r, h, aN, s, av, t, S int32
	var o, p, T, bD, bE, bF, aO, i, U, aP, aQ, V, j, W, aw, bG int32
	var dG, aR, aS, bH, aT, bI, aU, bJ, bK, dH, dI, bL, aV, aW, bM, bN int32
	var bO, bP, bQ, q, bR, bS, aX, aY, aZ, a0, a1, a2, a3, b, E, k int32
	var aj, x, ak, c, al, am, a4, e, F, G, a5, y, a6, ax, H, an int32
	var I, u, a7, bT, bU, dJ, bV, bW, bX, bY, dK, bZ, b0, b1, b2, b3 int32
	var b4, dL, b5, dM, b6, dN, b7, b8, b9, ca, dO, cb, cc, cd, ce, dP int32
	var cf, cg, ch, ci, cj, ck, dQ, cl, dR, cm, cn, co, cp, cq, dS, cr int32
	var cs, ct, dT, cu, dU, ao, cv, dV, cw, cx, cy, cz, dW, cA, cB, cC int32
	var cD, dX, cE, cF, cG, cH, cI, cJ, dY, cK, dZ, cL, cM, cN, cO, d0 int32
	var cP, cQ, cR, d1, cS, d2, J, z, K, cT, ay, cU, cV, L, A, N int32
	var az, a8, cW, X, O, Y, aA, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, a9, ba, bb, bc, bd, aB, be, d3, aC, ap, aD, P, aE int32
	var aF, bf, c9, aG, bg, da, aH, bh, bi, bj, bk, db, aI, bl, aq, bm int32
	var aJ, bn, bo, bp, d4, dc, dd, de, df, dg, dh, di, d5, d6, d7, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, dj, dk, dl, dm, dn, do, dp, aK int32
	var ar, as, aL, bz, bA, Z, aa, ab, ac, ad, ae, af, ag, l, g, Q int32
	var B, C, D, v, R, d8, dq, d9, dr, bB, ds, ea, dt, du, eb, ah int32
	var ai, dv, ec, ed, dw, ee, dx, dy, dz, ef, eg, at, au, eh, dA, dB int32
	var dC int32
	n = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aM&16777216 != 0 {
		goto v
	}
	bC = 1
w:
	r = dD
	h = dE
	aN = bC
	s = n
	av = n
	t = dF
	S = n
	o = int32(uint32(aM) >> 16)
	p = aM
	T = n
k:
	if aN == 0 {
		goto x
	}
	if uint32(w) <= uint32(t) {
		goto y
	}
	q = t
z:
	if uint32(f) <= uint32(h) {
		goto A
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if uint32((bR-32)&65535) < 95 {
		goto B
	}
	switch o & 255 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	aX = q + 2
	if uint32(aX) < uint32(w) {
		q = aX
		goto z
	}
	c2 = r
	c3 = aX
	c4 = h
	c5 = 1
	c6 = s
	c7 = o
	c8 = p
F:
	l = c2
	g = c4
	Q = c5
	B = c3
	C = c6
	D = c7
	v = c8
	R = n
a:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if d8 == 0 {
		goto l
	}
	if uint32(B) < uint32(w) {
		goto l
	}
	if Q == 0 {
		goto G
	}
	if D&255 == 0 {
		ah = l
		ai = g
		goto m
	}
	if uint32(g) < uint32(f) {
		goto H
	}
	ds = v & 255
	if uint32(ds) <= 62 {
		goto I
	}
	dt = 44
J:
	du = int32(*(*int8)(unsafe.Add(a, uint32(d)+63)))
	eb = du + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(eb)
	*(*uint8)(unsafe.Add(a, uint32(du+d+76))) = uint8(dt)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	ah = l
	ai = g
m:
	if uint32(ai) < uint32(f) {
		goto K
	}
	dx = ah
	dy = ai
L:
	dz = int32(*(*int8)(unsafe.Add(a, uint32(d)+63)))
	ef = dz + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(ef)
	eg = 45
	*(*uint8)(unsafe.Add(a, uint32(dz+d+76))) = uint8(eg)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	at = dx
	au = dy
c:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dA = at
	dB = au
	dC = eh&-268435456 | 16777216
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dA
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dB
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dC
	return
v:
	bC = 0
	goto w
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	l = Z
	g = aa
	Q = ab
	B = ac
	C = ad
	D = ae
	v = af
	R = ag
	goto a
n:
	bz = 16777216
	bA = 0
	if uint32(w) <= uint32(as) {
		l = aK
		g = ar
		Q = bA
		B = as
		C = aL
		D = o
		v = p
		R = bz
		goto a
	}
	if uint32(ar) < uint32(f) {
		l = aK
		g = ar
		Q = bA
		B = as
		C = aL
		D = o
		v = p
		R = bz
		goto a
	}
	Z = aK
	aa = ar
	ab = bA
	ac = as
	ad = aL
	ae = o
	af = p
	ag = bz
	goto b
o:
	aK = dm
	ar = dn
	as = do
	aL = dp
	goto n
N:
	dm = dj
	dn = dk
	do = V + 2
	dp = dl
	goto o
p:
	goto N
x:
	bD = w - t
	bE = bD >> 1
	bF = f - h
	if bE < bF {
		goto O
	}
	aO = bF
P:
	if aO <= 0 {
		dm = r
		dn = h
		do = t
		dp = S
		goto o
	}
	i = r
	U = h
	aP = aO
	aQ = bD - 2
	V = t
	j = S
Q:
	W = U + 1
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if aw == 38 {
		goto q
	}
	if 94 < uint32((aw-32)&65535) {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aw)
	if i != 0 {
		goto R
	}
	aV = j
	aW = 0
S:
	if aP < 2 {
		goto T
	}
	bM = aW
	bN = W
	bO = aP - 1
	bP = aV
U:
	bQ = 2
	i = bM
	U = bN
	aP = bO
	aQ = aQ - bQ
	V = V + bQ
	j = bP
	goto Q
O:
	aO = bE
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	aV = j + 1
	aW = i + 4
	goto S
q:
	bG = 38
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bG)
	if aw == bG {
		goto V
	}
	if i != 0 {
		goto W
	}
	bL = 0
X:
	r = bL
	h = W
	aN = 1
	s = j
	av = W
	t = V
	S = j
	o = 0
	goto k
V:
	if uint32(W) < uint32(f) {
		goto Y
	}
	if i != 0 {
		goto Z
	}
	bJ = j
	bK = 0
aa:
	dH = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(dH)
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(dI)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	aK = bK
	ar = W
	as = V + 2
	aL = bJ
	goto n
Y:
	dG = 45
	*(*uint8)(unsafe.Add(a, uint32(U)+1)) = uint8(dG)
	if i != 0 {
		goto ab
	}
	aR = j
	aS = 0
ac:
	bH = aQ >> 1
	aT = U + 2
	bI = f - aT
	if bH < bI {
		goto ad
	}
	aU = bI
ae:
	if 0 < aU {
		bM = aS
		bN = aT
		bO = aU
		bP = aR
		goto U
	}
	dj = aS
	dk = aT
	dl = aR
	goto p
ab:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	aR = j + 1
	aS = i + 8
	goto ac
ad:
	aU = bH
	goto ae
Z:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	bJ = j + 1
	bK = i + 4
	goto aa
W:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	bL = i + 4
	goto X
T:
	dj = aW
	dk = W
	dl = aV
	goto p
y:
	l = r
	g = h
	Q = 1
	B = t
	C = s
	D = o
	v = p
	R = n
	goto a
e:
	r = by
	h = bq
	aN = 0
	s = br
	av = bs
	t = bt
	S = bu
	o = bv
	p = bw
	T = bx
	goto k
af:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ - 1
	bq = dc
	br = bl
	bs = aq
	bt = bm
	bu = aJ
	bv = bn
	bw = bo
	bx = bp
	by = aI + 4
	goto e
ag:
	d7 = 45
	*(*uint8)(unsafe.Add(a, uint32(ap)+1)) = uint8(d7)
	bq = ap + 2
	br = P
	bs = aG
	bt = aD
	bu = P
	bv = aE
	bw = aF
	bx = bf
	by = 0
	goto e
r:
	d5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(d5)
	d6 = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(d6)
	Z = dd
	aa = de
	ab = 0
	ac = df
	ad = dg
	ae = dh
	af = di
	ag = 16777216
	goto b
ah:
	if uint32(aG) < uint32(f) {
		goto ag
	}
	dd = 0
	de = aG
	df = aD
	dg = P
	dh = aE
	di = aF
	goto r
s:
	d4 = 45
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(d4)
	dc = aq + 1
	if aI != 0 {
		goto af
	}
	bq = dc
	br = bl
	bs = aq
	bt = bm
	bu = aJ
	bv = bn
	bw = bo
	bx = bp
	by = 0
	goto e
t:
	if uint32(f) <= uint32(aH) {
		dd = bg
		de = aH
		df = bh
		dg = bi
		dh = bj
		di = bk
		goto r
	}
	aI = bg
	bl = da
	aq = aH
	bm = bh
	aJ = bi
	bn = bj
	bo = bk
	bp = db
	goto s
u:
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(c9)
	aG = ap + 1
	if aC == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = P - 1
	bg = aC + 4
	da = P
	aH = aG
	bh = aD
	bi = P
	bj = aE
	bk = aF
	db = bf
	goto t
f:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aB&255)+uint32(_consts[96]))))
	aC = a9
	ap = ba
	aD = bb
	P = bc
	aE = bd
	aF = aB
	bf = be
	c9 = d3
	goto u
B:
	if o&255 == 0 {
		goto ai
	}
	if 62 < uint32(p&255) {
		aC = r
		ap = h
		aD = q
		P = s
		aE = o
		aF = p
		bf = T
		c9 = 44
		goto u
	}
	a9 = r
	ba = h
	bb = q
	bc = s
	bd = o
	aB = p
	be = T
	goto f
g:
	E = r
	aj = h
	ak = aY
	al = s
	a4 = aZ
	F = bR
	a5 = a0
	a6 = a1
	H = a2
	I = p
	a7 = a3
	b = E
	k = aj
	x = ak
	c = al
	am = a4
	e = F
	G = a5
	y = a6
	ax = H
	an = I
	u = a7
h:
	switch ax {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	ao = 44
	cv = (an | int32(uint32(e&61440)>>12)) & 255
	if uint32(cv) <= 62 {
		goto al
	}
	cw = ao
am:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cw)
	cx = k + 1
	if uint32(cx) < uint32(f) {
		goto an
	}
	if b == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	cL = b + 4
	cM = c + 1
ap:
	cN = 63
	cO = int32(uint32(e)>>6) & cN
	if cO != cN {
		goto aq
	}
	cP = 44
ar:
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(cP)
	cQ = 63
	cR = e & cQ
	if cR != cQ {
		goto as
	}
	cS = ao
at:
	*(*uint8)(unsafe.Add(a, uint32(d)+77)) = uint8(cS)
	d2 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(d2)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	J = cL
	z = cx
	K = cM
i:
	if uint32(G) < uint32(w) {
		goto au
	}
	cV = 0
	l = J
	g = z
	Q = 1
	B = G
	C = K
	D = cV
	v = cV
	R = n
	goto a
A:
	Z = r
	aa = h
	ab = 1
	ac = q
	ad = s
	ae = o
	af = p
	ag = n
	goto b
E:
	bS = 2
	aY = q
	aZ = av
	a0 = q + bS
	a1 = S
	a2 = bS
	a3 = T
	goto g
D:
	aY = q
	aZ = av
	a0 = t
	a1 = S
	a2 = 1
	a3 = q + 2
	goto g
C:
	aY = q + 2
	aZ = h
	a0 = t
	a1 = s
	a2 = 0
	a3 = T
	goto g
av:
	E = L
	aj = A
	ak = u
	al = N
	F = cW
	a5 = u + a8
	H = a8
	I = az
	b = E
	k = aj
	x = ak
	c = al
	e = F
	G = a5
	ax = H
	an = I
	goto h
aw:
	E = X
	aj = O
	al = Y
	F = c0
	H = cZ
	I = aA
	a7 = cY
	b = E
	k = aj
	c = al
	e = F
	ax = H
	an = I
	u = a7
	goto h
ax:
	E = J
	ak = G + 2
	a4 = z
	F = cU
	a6 = K
	H = ay
	I = ay
	b = E
	x = ak
	am = a4
	e = F
	y = a6
	ax = H
	an = I
	goto h
j:
	aA = e << 2 & 60
	if uint32(x) < uint32(w) {
		goto ay
	}
	c1 = 1
	c2 = X
	c3 = x
	c4 = O
	c5 = c1
	c6 = Y
	c7 = c1
	c8 = aA
	goto F
az:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	X = b + 8
	O = b0
	Y = y + 1
	goto j
d:
	az = e << 4 & 48
	if uint32(u) < uint32(w) {
		goto aA
	}
	l = L
	g = A
	Q = 1
	B = u
	C = N
	D = 2
	v = az
	R = n
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	L = b + 12
	A = cg
	N = c + 1
	goto d
ak:
	b6 = (an | int32(uint32(e&49152)>>14)) & 255
	if uint32(b6) <= 62 {
		goto aC
	}
	b7 = 44
aD:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(b7)
	b8 = k + 1
	if uint32(b8) < uint32(f) {
		goto aE
	}
	if b != 0 {
		goto aF
	}
	cm = c
	cn = 0
aG:
	co = 44
	cp = 63
	cq = int32(uint32(e)>>8) & cp
	if cq != cp {
		goto aH
	}
	cr = co
aI:
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(cr)
	cs = 63
	ct = int32(uint32(e)>>2) & cs
	if ct != cs {
		goto aJ
	}
	cu = co
aK:
	*(*uint8)(unsafe.Add(a, uint32(d)+77)) = uint8(cu)
	dU = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(dU)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	L = cn
	A = b8
	N = cm
	goto d
aj:
	bT = 63
	bU = int32(uint32(e)>>10) & bT
	if bU != bT {
		goto aL
	}
	bV = 44
aM:
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(bV)
	bW = am + 1
	if uint32(bW) < uint32(f) {
		goto aN
	}
	if b == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	b1 = b + 4
	b2 = y + 1
aP:
	b3 = 63
	b4 = int32(uint32(e)>>4) & b3
	if b4 != b3 {
		goto aQ
	}
	b5 = 44
aR:
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(b5)
	dM = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	X = b1
	O = bW
	Y = b2
	goto j
aL:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[96]))))
	bV = dJ
	goto aM
aN:
	bX = 63
	bY = int32(uint32(e)>>4) & bX
	if bY != bX {
		goto aS
	}
	bZ = 44
aT:
	*(*uint8)(unsafe.Add(a, uint32(am)+1)) = uint8(bZ)
	b0 = am + 2
	if b != 0 {
		goto az
	}
	X = 0
	O = b0
	Y = y
	goto j
aS:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[96]))))
	bZ = dK
	goto aT
aO:
	b1 = 0
	b2 = y
	goto aP
aQ:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[96]))))
	b5 = dL
	goto aR
aC:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[96]))))
	b7 = dN
	goto aD
aE:
	b9 = 63
	ca = int32(uint32(e)>>8) & b9
	if ca != b9 {
		goto aU
	}
	cb = 44
aV:
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(cb)
	cc = k + 2
	if uint32(cc) < uint32(f) {
		goto aW
	}
	if b != 0 {
		goto aX
	}
	ch = c
	ci = 0
aY:
	cj = 63
	ck = int32(uint32(e)>>2) & cj
	if ck != cj {
		goto aZ
	}
	cl = 44
a0:
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(cl)
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	L = ci
	A = cc
	N = ch
	goto d
aU:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[96]))))
	cb = dO
	goto aV
aW:
	cd = 63
	ce = int32(uint32(e)>>2) & cd
	if ce != cd {
		goto a1
	}
	cf = 44
a2:
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(cf)
	cg = k + 3
	if b != 0 {
		goto aB
	}
	L = 0
	A = cg
	N = c
	goto d
a1:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[96]))))
	cf = dP
	goto a2
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	ch = c + 1
	ci = b + 8
	goto aY
aZ:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[96]))))
	cl = dQ
	goto a0
aF:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	cm = c + 1
	cn = b + 4
	goto aG
aH:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[96]))))
	cr = dS
	goto aI
aJ:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[96]))))
	cu = dT
	goto aK
al:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[96]))))
	cw = dV
	goto am
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	J = b + 12
	z = cF
	K = c + 1
	goto i
an:
	cy = 63
	cz = int32(uint32(e)>>6) & cy
	if cz != cy {
		goto a4
	}
	cA = ao
a5:
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(cA)
	cB = k + 2
	if uint32(cB) < uint32(f) {
		goto a6
	}
	if b == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	cG = b + 8
	cH = c + 1
a8:
	cI = 63
	cJ = e & cI
	if cJ != cI {
		goto a9
	}
	cK = ao
ba:
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(cK)
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(dZ)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	J = cG
	z = cB
	K = cH
	goto i
a4:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[96]))))
	cA = dW
	goto a5
a6:
	cC = 63
	cD = e & cC
	if cD != cC {
		goto bb
	}
	cE = ao
bc:
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(cE)
	cF = k + 3
	if b != 0 {
		goto a3
	}
	J = 0
	z = cF
	K = c
	goto i
bb:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[96]))))
	cE = dX
	goto bc
a7:
	cG = 0
	cH = c
	goto a8
a9:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[96]))))
	cK = dY
	goto ba
ao:
	cL = 0
	cM = c
	goto ap
aq:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[96]))))
	cP = d0
	goto ar
as:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[96]))))
	cS = d1
	goto at
au:
	if uint32(f) <= uint32(z) {
		goto bd
	}
	ay = 0
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if uint32((cU-32)&65535) < 95 {
		bg = J
		da = c
		aH = z
		bh = G
		bi = K
		bj = ay
		bk = ay
		db = u
		goto t
	}
	goto ax
bd:
	cT = 0
	Z = J
	aa = z
	ab = 1
	ac = G
	ad = K
	ae = cT
	af = cT
	ag = n
	goto b
aA:
	if uint32(f) <= uint32(A) {
		goto be
	}
	a8 = 2
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if uint32((cW-32)&65535) < 95 {
		a9 = L
		ba = A
		bb = u
		bc = N
		bd = a8
		aB = az
		be = u
		goto f
	}
	goto av
be:
	Z = L
	aa = A
	ab = 1
	ac = u
	ad = N
	ae = 2
	af = az
	ag = n
	goto b
ay:
	if uint32(f) <= uint32(O) {
		goto bf
	}
	cY = x + 2
	cZ = 1
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if uint32((c0-32)&65535) < 95 {
		a9 = X
		ba = O
		bb = x
		bc = Y
		bd = cZ
		aB = aA
		be = cY
		goto f
	}
	goto aw
bf:
	cX = 1
	Z = X
	aa = O
	ab = cX
	ac = x
	ad = Y
	ae = cX
	af = aA
	ag = n
	goto b
ai:
	aI = r
	bl = s
	aq = h
	bm = q
	aJ = s
	bn = 0
	bo = p
	bp = T
	goto s
l:
	ee = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dA = l
	dB = g
	dC = ee&-268435456 | (R | v&255 | base.I32_extend8_s(D)<<16)
	goto M
G:
	at = l
	au = g
	goto c
K:
	ed = 45
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(ed)
	dw = ai + 1
	if ah == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = C - 1
	at = ah + 4
	au = dw
	goto c
bh:
	dv = 0
	if uint32(f) <= uint32(bB) {
		dx = dv
		dy = bB
		goto L
	}
	ec = 45
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ec)
	at = dv
	au = g + 2
	goto c
H:
	dq = v & 255
	if uint32(dq) <= 62 {
		goto bi
	}
	dr = 44
bj:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dr)
	bB = g + 1
	if l == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = C - 1
	ah = l + 4
	ai = bB
	goto m
bi:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[96]))))
	dr = d9
	goto bj
I:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+uint32(_consts[96]))))
	dt = ea
	goto J
bg:
	at = 0
	au = dw
	goto c
}
