//go:build !arm64 && !amd64

package p58

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p57"
	"unsafe"
)

func Fn596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d9, e, h, at, j, q, cg, ea, eb, au, ch, ec, ci, ed, cj, ee int32
	var ef, a7, ck, eg, cl, eh, cm, cn, co, cp, ei, d, g, f, G, av int32
	var ej, Q, ek, aw, af, cq, ax, cr, cs, ct, cu, ay, H, cv, cw, I int32
	var az, el, cx, a8, cy, em, cz, a9, cA, en, cB, eo, cC, ep, cD, ba int32
	var l, cE, cF, n, bb, bc, aA, cG, bd, cH, cI, ag, r, cJ, R, eq int32
	var be, cK, cL, cM, v, bf, bg, bh, er, es, ah, bi, cN, aB, bj, J int32
	var w, bk, cO, S, T, U, bl, cP, aC, bm, cQ, cR, ai, s, cS, V int32
	var et, bn, cT, cU, cV, x, bo, bp, bq, eu, ev, aj, br, cW, aD, bs int32
	var K, y, bt, cX, W, X, Y, bu, ew, Z, ex, cY, cZ, bv, aE, c0 int32
	var bw, bx, aa, by, ey, aF, ez, c1, z, aG, bz, c2, c3, c4, c5, c6 int32
	var ak, aH, bA, bB, bC, c7, aI, bD, bE, ab, c8, A, bF, c9, B, da int32
	var db, dc, dd, de, eA, al, eB, df, bG, aJ, bH, eC, dg, eD, dh, di int32
	var bI, aK, dj, dk, aL, bJ, eE, dl, aM, dm, aN, aO, eF, dn, bK, do int32
	var aP, dp, dq, dr, ds, dt, bL, bM, du, am, C, dv, dw, bN, dx, bO int32
	var bP, eG, eH, dy, i, aQ, t, bQ, dz, dA, aR, bR, bS, aS, eI, bT int32
	var o, L, N, ac, aT, bU, dB, dC, an, bV, dD, bW, aU, eJ, bX, ao int32
	var bY, bZ, dE, eK, dF, ap, aV, dG, b0, b1, b2, D, dH, dI, eL, aq int32
	var dJ, dK, dL, b3, aW, b4, dM, aX, b5, eM, b6, dN, dO, b7, b8, E int32
	var dP, dQ, eN, dR, ar, b9, dS, ca, cb, O, ad, aY, p, aZ, dT, dU int32
	var cc, dV, dW, k, eO, P, eP, dX, as, a0, dY, dZ, cd, d0, d1, d2 int32
	var ce, d3, ae, a1, u, F, d4, d5, d6, eQ, a2, a3, d7, a4, a5, eR int32
	var eS, d8, cf, b, c, eT, a6 int32
	_, _, _ = er, eu, ex
	d9 = m.G0
	e = d9 - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l1) <= uint32(h) {
		goto ah
	}
	at = h + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = l4 & 524288
	if q == 0 {
		d = at
		g = j
		goto d
	}
	if uint32(j) < 192 {
		d = at
		g = j
		goto d
	}
	if j&32 == 0 {
		goto ai
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = eb & 63
	if j&16 == 0 {
		goto aj
	}
	if j&8 == 0 {
		goto ak
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	a7 = 63
	ck = ef & a7
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	cl = eg & a7
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	cm = eh & a7
	if j&4 == 0 {
		goto al
	}
	co = 6
	cp = h + co
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cp
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	d = cp
	g = ei&63 | (j<<30&1073741824 | au<<24 | cm<<18 | cl<<12 | ck<<(uint(co)%32))
d:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if uint32(g-123) < 4294967221 {
		b = f
		c = g
		goto a
	}
	G = g - 48
	av = int32(*(*int16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[0]))))
	if av != 0 {
		goto am
	}
	cr = l5 & 32
	if l7 != 0 {
		goto an
	}
	cs = g - 99
	if uint32(cs) <= 21 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 103
	a6 = f
l:
	m.G0 = e + 16
	return a6
ah:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 101
	a6 = 0
	goto l
ai:
	cg = h + 2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cg
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	d = cg
	g = j<<6&1984 | ea&63
	goto d
aj:
	ch = h + 3
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ch
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	d = ch
	g = ec&63 | (j<<12&61440 | au<<6)
	goto d
ak:
	ci = h + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ci
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	cj = 63
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	d = ci
	g = ed&cj | (j<<18&1835008 | au<<12 | ee&cj<<6)
	goto d
al:
	cn = h + 5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cn
	d = cn
	g = j<<24&50331648 | au<<18 | cm<<12 | cl<<6 | ck
	goto d
a:
	eT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = eT
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	a6 = b
	goto l
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	if uint32(l1) <= uint32(P) {
		goto t
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if eP == 125 {
		goto t
	}
	dX = 1
	as = P
	a0 = 0
aq:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+uint32(_consts[1]))))
	if dZ == 255 {
		goto ar
	}
	if a0 == 0 {
		goto as
	}
at:
	cd = a0 << 4
	d0 = cd | dZ
	d1 = 0
	if base.B2i32(q != d1)&base.B2i32(1114111 < uint32(cd)) == d1 {
		goto au
	}
av:
	ae = as + 1
	a1 = 0
	u = d0
u:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ae
	if uint32(l1) <= uint32(ae) {
		goto aw
	}
	F = ae
ax:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if base.B2i32(d4 != 32)&base.B2i32(d4 != 9) != 0 {
		goto ay
	}
	d5 = F + 1
	if d5 != l1 {
		F = d5
		goto ax
	}
	a3 = l1
az:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a3
	if a1 == 0 {
		a4 = a3
		goto v
	}
	d7 = a3
aA:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 167
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d7 - 1
	b = 0
	c = u
	goto a
w:
	if l1-bO < 2 {
		goto m
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if eG != 85 {
		goto m
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+2)))
	if eH != 43 {
		goto m
	}
	if q != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 193
	b = Q
	c = g
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bN
	bO = bN
	bP = dx
	goto w
y:
	switch g - 48 {
	case 0:
		aP = f
		goto z
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aC
	default:
	case 22, 28, 60:
		goto aD
	case 37:
		goto aE
	case 51:
		goto aF
	case 55:
		goto aG
	case 63:
		goto aH
	case 69:
		goto aI
	case 72:
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 103
	*(*int32)(unsafe.Add(a, uint32(l0))) = d - 1
	a6 = f
	goto l
aK:
	bN = af
	dx = af - 1
	goto x
aL:
	if l5&16 != 0 {
		goto aM
	}
	cu = 13
aN:
	b = f
	c = cu
	goto a
am:
	if 0 < av {
		goto aO
	}
	if l7 == 0 {
		goto A
	}
	if base.B2i32(g&95 != 80)&base.B2i32(G != 40) != 0 {
		goto A
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l7)+108))
	*(*int32)(unsafe.Add(a, uint32(l7)+108)) = ej | 1048576
A:
	if G != 30 {
		goto aP
	}
	Q = 12
	if uint32(l1) <= uint32(d) {
		goto aQ
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ek != 123 {
		goto aR
	}
	aw = d + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	if uint32(l1) <= uint32(aw) {
		bO = aw
		bP = d
		goto w
	}
	af = aw
aS:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if base.B2i32(cq != 32)&base.B2i32(cq != 9) != 0 {
		goto aK
	}
	ax = af + 1
	if uint32(ax) < uint32(l1) {
		af = ax
		goto aS
	}
	bN = ax
	dx = ax - 1
	goto x
aO:
	if G == 66 {
		goto aL
	}
	b = f
	c = av
	goto a
aP:
	b = 0 - av
	c = g
	goto a
aQ:
	b = Q
	c = 78
	goto a
aR:
	b = Q
	c = 78
	goto a
an:
	ay = base.B2i32(cr|l4&2 == 0)
	goto y
ao:
	ct = 1
	if ct<<(uint(cs)%32)&2101249 != 0 {
		ay = ct
		goto y
	}
	goto ap
aM:
	cu = 10
	goto aN
B:
	dv = 0
	dw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dw <= dv {
		goto aT
	}
	b = 0 - dw
	c = n
	goto a
z:
	dp = l1 - d
	if uint32(dp) <= uint32(l1) {
		goto aU
	}
	dq = 0
aV:
	dr = 1
	ds = dq + dr
	if ds == dr {
		goto aW
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dt&248 != 48 {
		goto aX
	}
	bL = d + 1
	bM = G<<3 + dt - 48
	if ds == 2 {
		goto aY
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if du&248 != 48 {
		goto aZ
	}
	am = d + 2
	C = bM<<3 + du - 48
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	if q != 0 {
		b = aP
		c = C
		goto a
	}
	if uint32(C) < 256 {
		b = aP
		c = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 151
	b = aP
	c = C
	goto a
C:
	do = 0
	if 55 < uint32(g) {
		b = do
		c = g
		goto a
	}
	aP = do
	goto z
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	goto C
D:
	b = 0
	c = 111
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 178
	goto D
F:
	if uint32(l1) <= uint32(aN) {
		bK = aN
		goto G
	}
	aO = aN
a0:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if eF&248 != 48 {
		bK = aO
		goto G
	}
	dn = aO + 1
	if dn != l1 {
		aO = dn
		goto a0
	}
	bK = l1
G:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 134
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bK
	b = 0
	c = A
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 164
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dm - 1
	b = 0
	c = A
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aM
	if bF == 0 {
		aN = aM
		goto F
	}
	dm = aM
	goto H
aJ:
	if ay == 0 {
		goto a1
	}
	if uint32(l1) <= uint32(d) {
		goto a2
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if di == 123 {
		goto a3
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[1]))))
	if aL == 255 {
		goto a4
	}
	bJ = d + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bJ
	if uint32(l1) <= uint32(bJ) {
		b = f
		c = aL
		goto a
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[1]))))
	if dl == 255 {
		b = f
		c = aL
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d + 2
	b = f
	c = aL<<4 | dl
	goto a
aF:
	if uint32(l1) <= uint32(d) {
		goto a5
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((bG-97)&255) < 26 {
		goto a6
	}
	aJ = bG
a7:
	if uint32(aJ-127) <= 4294967200 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d + 1
	b = f
	c = aJ ^ 64
	goto a
a9:
	eB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if eB != 0 {
		goto ba
	}
	df = 28
bb:
	b = df
	c = n
	goto a
aH:
	if uint32(d) < uint32(l1) {
		goto bc
	}
	c1 = d
bd:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 155
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c1 - 1
	goto D
aC:
	if l6 != 0 {
		goto C
	}
	Z = d - 1
	ex = base.B2i32(uint32(l1) <= uint32(Z))
	if uint32(l1) <= uint32(Z) {
		goto k
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if 9 < uint32((cY-48)&255) {
		goto k
	}
	cZ = 0
	if uint32(l1) <= uint32(Z) {
		aa = cZ
		by = Z
		goto J
	}
	bv = cZ
	aE = Z
be:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if 9 < uint32((c0-48)&255) {
		aa = bv
		by = aE
		goto J
	}
	bw = bv*10 + c0 - 48
	if 214748363 < uint32(bw) {
		goto k
	}
	bx = aE + 1
	if uint32(bx) < uint32(l1) {
		bv = bw
		aE = bx
		goto be
	}
	aa = bw
	by = bx
J:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = by
	if uint32(aa) < 10 {
		goto K
	}
	if uint32(cY&255) <= 55 {
		goto bf
	}
bg:
	if uint32(aa) < 65536 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 161
	b = 0
	c = g
	goto a
aG:
	n = 103
	if l6 != 0 {
		b = f
		c = n
		goto a
	}
	if uint32(l1) <= uint32(d) {
		goto bh
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bb == 39 {
		goto bi
	}
	if bb == 60 {
		goto bj
	}
	if bb == 123 {
		goto bk
	}
	cR = e + 12
	ai = *(*int32)(unsafe.Add(a, uint32(l7)+112))
	s = 0
	cS = 65535
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	V = *(*int32)(unsafe.Add(a, uint32(cR)))
	if ai < s {
		goto L
	}
	if uint32(l1) <= uint32(V) {
		goto L
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	switch et - 43 {
	case 0:
		goto bl
	default:
		x = V
		bo = cS
		bp = s
		bq = s
	case 2:
		goto bm
	}
M:
	eu = base.B2i32(uint32(l1) <= uint32(x))
	if uint32(l1) <= uint32(x) {
		bu = s
		goto N
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 9 < uint32((ev-48)&255) {
		bu = s
		goto N
	}
	if uint32(l1) <= uint32(x) {
		K = x
		y = s
		goto n
	}
	aj = x
	br = s
bn:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if 9 < uint32((cW-48)&255) {
		K = aj
		y = br
		goto n
	}
	aD = br*10 + cW - 48
	if uint32(aD) <= uint32(bo) {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 161
	W = aj + 1
	X = aD
	Y = 0
e:
	*(*int32)(unsafe.Add(a, uint32(cR))) = W
	*(*int32)(unsafe.Add(a, uint32(e+4))) = X
	bu = Y
N:
	if bu != 0 {
		goto B
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ew != 0 {
		b = f
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 157
	b = f
	c = n
	goto a
aE:
	cF = 85
	if ay == 0 {
		b = f
		c = cF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 137
	b = f
	c = cF
	goto a
aI:
	if ay != 0 {
		goto bp
	}
	H = 117
	if uint32(l1) <= uint32(d) {
		b = f
		c = H
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cr == 0 {
		goto O
	}
	if cv != 123 {
		goto O
	}
	cw = d + 1
	if uint32(cw) < uint32(l1) {
		goto bq
	}
br:
	a9 = d
P:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a9 + 1
	b = 29
	c = H
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 137
	b = f
	c = g
	goto a
bp:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 137
	b = f
	c = 117
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cE
	if q != 0 {
		goto bs
	}
	if uint32(l) < 256 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 177
	b = f
	c = l
	goto a
O:
	if l1-d < 4 {
		b = f
		c = H
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[1]))))
	if cA == 255 {
		b = f
		c = H
		goto a
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(en)+uint32(_consts[1]))))
	if cB == 255 {
		b = f
		c = H
		goto a
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[1]))))
	if cC == 255 {
		b = f
		c = H
		goto a
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+uint32(_consts[1]))))
	if cD == 255 {
		b = f
		c = H
		goto a
	}
	ba = 4
	l = (cB<<(uint(ba)%32)|cA<<8|cC)<<(uint(ba)%32) | cD
	cE = d + ba
	goto Q
bq:
	I = cw
	az = 0
bu:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(el)+uint32(_consts[1]))))
	if cx != 255 {
		goto bv
	}
	a8 = d
bw:
	cy = I - 1
	if cy == a8 {
		a9 = cy
		goto P
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if em != 125 {
		a9 = a8
		goto P
	}
	l = az
	cE = I + 1
	goto Q
bx:
	cz = I + 1
	if cz != l1 {
		I = cz
		az = az<<4 | cx
		goto bu
	}
	goto br
bv:
	if uint32(az) < 268435456 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 177
	a8 = I
	goto bw
bs:
	if 1114112 <= uint32(l) {
		goto by
	}
	if l5&1 != 0 {
		goto bz
	}
	if l&2095104 != 55296 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 173
	b = f
	c = l
	goto a
by:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 177
	b = f
	c = l
	goto a
bz:
	b = f
	c = l
	goto a
bA:
	b = f
	c = l
	goto a
bt:
	b = f
	c = l
	goto a
bh:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 157
	b = f
	c = n
	goto a
bi:
	b = 27
	c = n
	goto a
bj:
	b = 27
	c = n
	goto a
bk:
	bc = d + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bc
	if uint32(bc) < uint32(l1) {
		goto bB
	}
bC:
	cI = e + 8
	ag = *(*int32)(unsafe.Add(a, uint32(l7)+112))
	r = 0
	cJ = 65535
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	R = *(*int32)(unsafe.Add(a, uint32(cI)))
	if ag < r {
		goto R
	}
	if uint32(l1) <= uint32(R) {
		goto R
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch eq - 43 {
	case 0:
		goto bD
	default:
		v = R
		bf = cJ
		bg = r
		bh = r
	case 2:
		goto bE
	}
S:
	er = base.B2i32(uint32(l1) <= uint32(v))
	if uint32(l1) <= uint32(v) {
		bl = r
		goto T
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 9 < uint32((es-48)&255) {
		bl = r
		goto T
	}
	if uint32(l1) <= uint32(v) {
		J = v
		w = r
		goto o
	}
	ah = v
	bi = r
bF:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if 9 < uint32((cN-48)&255) {
		J = ah
		w = bi
		goto o
	}
	aB = bi*10 + cN - 48
	if uint32(aB) <= uint32(bf) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 161
	S = ah + 1
	T = aB
	U = 0
f:
	*(*int32)(unsafe.Add(a, uint32(cI))) = S
	*(*int32)(unsafe.Add(a, uint32(e+4))) = T
	bl = U
T:
	if bl == 0 {
		goto a9
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(l1) <= uint32(cP) {
		goto p
	}
	aC = cP
bH:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bm == 9 {
		goto U
	}
	if bm == 32 {
		goto U
	}
	if bm != 125 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aC + 1
	goto B
bB:
	aA = bc
bI:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if base.B2i32(cG != 32)&base.B2i32(cG != 9) == 0 {
		goto bJ
	}
	cH = aA
bK:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cH
	goto bC
bJ:
	bd = aA + 1
	if uint32(bd) < uint32(l1) {
		aA = bd
		goto bI
	}
	cH = bd
	goto bK
V:
	v = cL
	bf = cJ
	bg = cM
	bh = r
	goto S
R:
	cL = R
	cM = 0
	goto V
bE:
	cK = 1
	cL = R + cK
	cM = cK
	goto V
bD:
	be = 1
	v = R + be
	bf = 65535 - ag
	bg = be
	bh = be
	goto S
o:
	bk = 1
	if bg == 0 {
		S = J
		T = w
		U = bk
		goto f
	}
	if w == 0 {
		goto bL
	}
	if bh != 0 {
		goto bM
	}
	if ag < w {
		goto bN
	}
	S = J
	T = ag - w + 1
	U = bk
	goto f
bG:
	bj = ah + 1
	if uint32(l1) <= uint32(bj) {
		J = bj
		w = aB
		goto o
	}
	ah = bj
	bi = aB
	goto bF
bL:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 126
	cO = 0
	S = J
	T = cO
	U = cO
	goto f
bM:
	S = J
	T = ag + w
	U = bk
	goto f
bN:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 115
	S = J
	T = w
	U = 0
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 157
	b = 0
	c = n
	goto a
U:
	cQ = aC + 1
	if cQ != l1 {
		aC = cQ
		goto bH
	}
	goto p
W:
	x = cU
	bo = cS
	bp = cV
	bq = s
	goto M
L:
	cU = V
	cV = 0
	goto W
bm:
	cT = 1
	cU = V + cT
	cV = cT
	goto W
bl:
	bn = 1
	x = V + bn
	bo = 65535 - ai
	bp = bn
	bq = bn
	goto M
n:
	bt = 1
	if bp == 0 {
		W = K
		X = y
		Y = bt
		goto e
	}
	if y == 0 {
		goto bO
	}
	if bq != 0 {
		goto bP
	}
	if ai < y {
		goto bQ
	}
	W = K
	X = ai - y + 1
	Y = bt
	goto e
bo:
	bs = aj + 1
	if uint32(l1) <= uint32(bs) {
		K = bs
		y = aD
		goto n
	}
	aj = bs
	br = aD
	goto bn
bO:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 126
	cX = 0
	W = K
	X = cX
	Y = cX
	goto e
bP:
	W = K
	X = ai + y
	Y = bt
	goto e
bQ:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 115
	W = K
	X = y
	Y = 0
	goto e
K:
	b = 0 - aa
	c = g
	goto a
bf:
	ey = *(*int32)(unsafe.Add(a, uint32(l7)+112))
	if ey < aa {
		goto k
	}
	goto bg
bR:
	if uint32(aF) < uint32(l1) {
		goto bS
	}
	c4 = aF
bT:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c4
	goto E
bc:
	aF = d + 1
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ez == 123 {
		goto bR
	}
	c1 = aF
	goto bd
bU:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	if bz == 125 {
		goto E
	}
	if uint32(l1) <= uint32(z) {
		goto bV
	}
	if q != 0 {
		goto bW
	}
	c5 = 255
bX:
	c6 = 1
	ak = z
	aH = 0
bY:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bA&248 != 48 {
		goto bZ
	}
	if aH == 0 {
		goto b0
	}
b1:
	bB = bA + aH<<3 - 48
	if uint32(bB) <= uint32(c5) {
		bC = bB
		goto X
	}
	aI = ak + 1
	bD = bB
	bE = 0
Y:
	ab = aI
	c8 = aI
	A = bD
	bF = bE
b2:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	if uint32(l1) <= uint32(ab) {
		goto b3
	}
	c9 = l1 - c8
	B = ab
	da = c9
b4:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(db != 32)&base.B2i32(db != 9) == 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	if bF == 0 {
		goto b6
	}
	de = B + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = de
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if eA != 125 {
		dm = de
		goto H
	}
	al = 0
	if q == al {
		b = al
		c = A
		goto a
	}
	if l5&1 != 0 {
		b = al
		c = A
		goto a
	}
	if A&-2048 != 55296 {
		b = al
		c = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 173
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	b = al
	c = A
	goto a
bS:
	z = aF
	aG = d + 1
b7:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(bz != 32)&base.B2i32(bz != 9) != 0 {
		goto bU
	}
	c2 = 1
	c3 = z + c2
	if c3 != l1 {
		z = c3
		aG = aG + c2
		goto b7
	}
	c4 = l1
	goto bT
bV:
	ab = z
	c8 = aG
	A = 0
	bF = 1
	goto b2
bW:
	c5 = 1114111
	goto bX
bZ:
	aI = ak
	bD = aH
	bE = c6
	goto Y
X:
	c7 = ak + 1
	if c7 != l1 {
		ak = c7
		aH = bC
		goto bY
	}
	aI = z + (l1 - aG)
	bD = bC
	bE = c6
	goto Y
b0:
	if bA == 48 {
		bC = 0
		goto X
	}
	goto b1
b3:
	aM = ab
	goto I
b5:
	dc = 1
	dd = da - dc
	if dd != 0 {
		B = B + dc
		da = dd
		goto b4
	}
	aM = ab + c9
	goto I
b6:
	aN = B
	goto F
ba:
	df = 0
	goto bb
a5:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 102
	b = f
	c = 99
	goto a
a6:
	aJ = bG - 32
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 168
	b = f
	c = aJ
	goto a
a1:
	bH = 120
	if l1-d < 2 {
		b = f
		c = bH
		goto a
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+uint32(_consts[1]))))
	if dg == 255 {
		b = f
		c = bH
		goto a
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[1]))))
	if dh == 255 {
		b = f
		c = bH
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d + 2
	b = f
	c = dg<<4 | dh
	goto a
a2:
	b = f
	c = 0
	goto a
a3:
	bI = d + 1
	if uint32(l1) <= uint32(bI) {
		P = bI
		goto i
	}
	aK = bI
b8:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if base.B2i32(dj != 32)&base.B2i32(dj != 9) != 0 {
		P = aK
		goto i
	}
	dk = aK + 1
	if dk != l1 {
		aK = dk
		goto b8
	}
	P = l1
	goto i
a4:
	b = f
	c = 0
	goto a
aU:
	dq = dp
	goto aV
aW:
	am = d
	C = G
	goto j
aX:
	am = d
	C = G
	goto j
aY:
	am = bL
	C = bM
	goto j
aZ:
	am = bL
	C = bM
	goto j
aT:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 115
	b = dv
	c = n
	goto a
aB:
	P = bP + 3
	goto i
m:
	dy = e + 8
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if uint32(l1) <= uint32(aQ) {
		goto b9
	}
	t = aQ
ca:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(bQ != 32)&base.B2i32(bQ != 9) != 0 {
		goto cb
	}
	dz = 1
	dA = t + dz
	if dA != l1 {
		t = dA
		goto ca
	}
	o = l1
	L = l1
	N = dz
	ac = i
g:
	if uint32(l1) <= uint32(L) {
		k = i
		goto b
	}
	aT = L
cc:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	switch bU - 32 {
	case 0:
		goto Z
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		k = i
		goto b
	case 12:
		goto cd
	default:
	}
	if bU == 9 {
		goto Z
	}
	if bU != 125 {
		k = i
		goto b
	}
	if N == 0 {
		goto aa
	}
	k = i
b:
	if k != 0 {
		b = Q
		c = g
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if eO != 0 {
		b = Q
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 137
	b = Q
	c = g
	goto a
b9:
	o = aQ
	L = aQ
	N = 1
	ac = i
	goto g
cb:
	aR = 1
	if 9 < uint32((bQ-48)&255) {
		goto ce
	}
	bR = 0
	bS = t + 1
	if uint32(l1) <= uint32(bS) {
		o = t
		L = bS
		N = bR
		ac = aR
		goto g
	}
	aS = bS
cf:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if 10 <= uint32((eI-48)&255) {
		o = t
		L = aS
		N = bR
		ac = aR
		goto g
	}
	bT = aS + 1
	if uint32(bT) < uint32(l1) {
		aS = bT
		goto cf
	}
	o = t
	L = bT
	N = bR
	ac = aR
	goto g
ce:
	o = t
	L = t
	N = 1
	ac = aR
	goto g
aa:
	if ac == 0 {
		goto ab
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 9 < uint32((eK-48)&255) {
		goto ab
	}
	dF = 0
	if uint32(l1) <= uint32(o) {
		aX = o
		b5 = dF
		goto q
	}
	ap = o
	aV = dF
cg:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if 9 < uint32((dG-48)&255) {
		goto ch
	}
	b0 = aV*10 + dG - 48
	if uint32(b0) < 65536 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 105
	aY = ap + 1
r:
	dV = aY
	dW = i
cj:
	*(*int32)(unsafe.Add(a, uint32(dy))) = dV
	k = dW
	goto b
cd:
	dC = aT + 1
	if uint32(l1) <= uint32(dC) {
		k = i
		goto b
	}
	an = dC
ck:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if base.B2i32(bV != 32)&base.B2i32(bV != 9) == 0 {
		goto cl
	}
	if uint32((bV-48)&255) <= 9 {
		goto cm
	}
	if N != 0 {
		k = i
		goto b
	}
	ao = an
s:
	if uint32(l1) <= uint32(ao) {
		k = i
		goto b
	}
	bY = ao
cn:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if bZ == 9 {
		goto ac
	}
	if bZ == 32 {
		goto ac
	}
	if bZ != 125 {
		k = i
		goto b
	}
	goto aa
Z:
	dB = aT + 1
	if dB != l1 {
		aT = dB
		goto cc
	}
	k = i
	goto b
cl:
	dD = an + 1
	if uint32(dD) < uint32(l1) {
		an = dD
		goto ck
	}
	k = i
	goto b
cm:
	bW = an + 1
	if uint32(l1) <= uint32(bW) {
		ao = bW
		goto s
	}
	aU = bW
co:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if 10 <= uint32((eJ-48)&255) {
		ao = aU
		goto s
	}
	bX = aU + 1
	if uint32(bX) < uint32(l1) {
		aU = bX
		goto co
	}
	ao = bX
	goto s
cp:
	k = i
	goto b
ac:
	dE = bY + 1
	if dE != l1 {
		bY = dE
		goto cn
	}
	goto cp
c:
	if uint32(l1) <= uint32(p) {
		cc = p
		goto ad
	}
	aZ = p
cq:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if base.B2i32(dT != 32)&base.B2i32(dT != 9) != 0 {
		cc = aZ
		goto ad
	}
	dU = aZ + 1
	if dU != l1 {
		aZ = dU
		goto cq
	}
	cc = l1
ad:
	dV = cc + 1
	dW = 1
	goto cj
ae:
	if dN&255 == 125 {
		goto cr
	}
	b7 = 65536
	b8 = b6 + 1
	if uint32(l1) <= uint32(b8) {
		O = b8
		ad = b7
		goto h
	}
	E = b8
cs:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if base.B2i32(dP != 32)&base.B2i32(dP != 9) != 0 {
		goto ct
	}
	dQ = E + 1
	if dQ != l1 {
		E = dQ
		goto cs
	}
	O = l1
	ad = b7
h:
	if dO <= ad {
		p = O
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 104
	aY = O
	goto r
q:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	b6 = aX
	dN = eM
	dO = b5
	goto ae
ch:
	aW = ap
cu:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if base.B2i32(b4 != 32)&base.B2i32(b4 != 9) != 0 {
		b6 = aW
		dN = b4
		dO = aV
		goto ae
	}
	dM = aW + 1
	if uint32(dM) < uint32(l1) {
		aW = dM
		goto cu
	}
	aX = l1
	b5 = aV
	goto q
ab:
	b2 = o + 1
	if uint32(l1) <= uint32(b2) {
		p = b2
		goto c
	}
	D = b2
cv:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if base.B2i32(dH != 32)&base.B2i32(dH != 9) != 0 {
		goto cw
	}
	dI = D + 1
	if dI != l1 {
		D = dI
		goto cv
	}
	p = l1
	goto c
ci:
	b1 = ap + 1
	if uint32(l1) <= uint32(b1) {
		aX = b1
		b5 = b0
		goto q
	}
	ap = b1
	aV = b0
	goto cg
cw:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if 9 < uint32((eL-48)&255) {
		p = D
		goto c
	}
	if uint32(l1) <= uint32(D) {
		goto cx
	}
	aq = D
	dJ = 0
cy:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if 9 < uint32((dK-48)&255) {
		p = aq
		goto c
	}
	dL = dJ*10 + dK - 48
	if uint32(dL) < 65536 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 105
	aY = aq + 1
	goto r
cx:
	p = D
	goto c
cz:
	b3 = aq + 1
	if uint32(l1) <= uint32(b3) {
		p = b3
		goto c
	}
	aq = b3
	dJ = dL
	goto cy
cr:
	p = b6
	goto c
ct:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if 9 < uint32((eN-48)&255) {
		O = E
		ad = b7
		goto h
	}
	dR = 0
	if uint32(l1) <= uint32(E) {
		O = E
		ad = dR
		goto h
	}
	ar = E
	b9 = dR
cA:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if 9 < uint32((dS-48)&255) {
		O = ar
		ad = b9
		goto h
	}
	ca = b9*10 + dS - 48
	if !(uint32(ca) < 65536) {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 105
		aY = ar + 1
		goto r
	}
	cb = ar + 1
	if uint32(l1) <= uint32(cb) {
		O = cb
		ad = ca
		goto h
	}
	ar = cb
	b9 = ca
	goto cA
v:
	if uint32(l1) <= uint32(a4) {
		cf = a4
		goto af
	}
	a5 = a4
cB:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+uint32(_consts[1]))))
	if eS == 255 {
		cf = a5
		goto af
	}
	d8 = a5 + 1
	if d8 != l1 {
		a5 = d8
		goto cB
	}
	cf = l1
af:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 134
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cf
	b = 0
	c = u
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 178
	b = 0
	c = g
	goto a
cC:
	ae = l1
	a1 = dX
	u = ce
	goto u
ar:
	ae = as
	a1 = dX
	u = a0
	goto u
ag:
	d3 = as + 1
	if d3 != l1 {
		as = d3
		a0 = ce
		goto aq
	}
	goto cC
as:
	if dY == 48 {
		ce = 0
		goto ag
	}
	goto at
au:
	d2 = 0
	if base.B2i32(q == d2)&base.B2i32(255 < uint32(cd)) == d2 {
		ce = d0
		goto ag
	}
	goto av
aw:
	a3 = ae
	goto az
ay:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	if a1 == 0 {
		goto cD
	}
	d6 = F + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d6
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if eQ != 125 {
		d7 = d6
		goto aA
	}
	a2 = 0
	if l5&1 != 0 {
		b = a2
		c = u
		goto a
	}
	if q == 0 {
		b = a2
		c = u
		goto a
	}
	if u&-2048 != 55296 {
		b = a2
		c = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 173
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	b = a2
	c = u
	goto a
cD:
	a4 = F
	goto v
}
func Fn3104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[2]))))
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
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[2]))))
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
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[2]))))
	if br == 255 {
		goto C
	}
	aC = aA<<4 | br
	K = l2 + 5
	if uint32(l3) <= uint32(K) {
		goto D
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[2]))))
	if bt == 255 {
		goto E
	}
	aD = aC<<4 | bt
	L = l2 + 6
	if uint32(l3) <= uint32(L) {
		goto F
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[2]))))
	if bw == 255 {
		goto G
	}
	aE = aD<<4 | bw
	N = l2 + 7
	if uint32(l3) <= uint32(N) {
		goto H
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[2]))))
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
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[2]))))
	if eB == 255 {
		goto K
	}
	do = b + 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+uint32(_consts[2]))))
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
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[2]))))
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
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[2]))))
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
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+uint32(_consts[2]))))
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
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+uint32(_consts[2]))))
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
	du = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[2]))))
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
	E = Fn3088(m, l0, l1, l2, l3)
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
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[3]))))
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+uint32(_consts[3]))))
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
	aG = 20860529
N:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[3]))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[3]))))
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
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint8)(unsafe.Add(a, uint32(aK)+2)) = uint8(dJ)
	dK = int32(*(*uint16)(unsafe.Add(a, _consts[6])))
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
	Fn3119(m, eo, al, 3)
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
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[2]))))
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
	ak = Fn3086(m, l0, r, l3)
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
	Fn3119(m, eh, f, 5)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = Fn3109(m, l0, l1, f, l3)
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
	dZ = Fn3109(m, l0, l1, G, l3)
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
	Fn3119(m, dS, r, 6)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = Fn3109(m, l0, l1, r, l3)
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
	R = Fn3535(m, aI, bL)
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
	T = Fn3535(m, aJ, bQ)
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
	U = Fn3535(m, aM, bT)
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
	V = Fn3535(m, aO, bX)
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
	Fn3119(m, dQ, r, 6)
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
	W = Fn3535(m, aQ, b2)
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
	Fn3119(m, d1, aS, 3)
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
	ec = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint8)(unsafe.Add(a, uint32(a5)+2)) = uint8(ec)
	ed = int32(*(*uint16)(unsafe.Add(a, _consts[6])))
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
	d6 = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint8)(unsafe.Add(a, uint32(a0)+2)) = uint8(d6)
	d7 = int32(*(*uint16)(unsafe.Add(a, _consts[6])))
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
	aa = Fn3535(m, aY, cl)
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
	ac = Fn3535(m, aZ, cq)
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
	ag = Fn3535(m, a3, ct)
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
	ai = Fn3535(m, a4, cy)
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
	aj = Fn3535(m, a7, cD)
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
	am = Fn3535(m, ba, cH)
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
	ao = Fn3535(m, bc, cL)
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
func Fn3156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, E, i, a4, F, G, a5, H, I, a6, J, a7, a8, a9, q, K int32
	var l, r, L, N, u, ba, v, O, P, bb, Q, bc, bd, be, R, S int32
	var bf, bg, T, U, V, W, X, Y, Z, aa, w, x, n, j, ab, bh int32
	var b, c, d, e, k, f, ac, bi, ad, ae, af, bj, bk, bl, ag, ah int32
	var ai, aj, ak, al, y, am, an, ao, ap, bm, bn, bo, aq, ar, z, as int32
	var at, au, av, bp, bq, br, aw, ax, ay, az, aA, A, aB, aC, aD, aE int32
	var bs, bt, bu, aF, aG, B, aH, aI, aJ, aK, bv, bw, bx, aL, aM, aN int32
	var aO, aP, by, bz, bA, aQ, aR, o, p, g, aS, s, h, aT, aU, aV int32
	var aW, aX, bB, aY, bC, bD, bE, bF, aZ, a0, a1, C, bG, a2, a3, D int32
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	E = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if a4 == E {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q != 0 {
		goto m
	}
	R = t
	S = t
n:
	W = q
	X = R
	Y = i
	Z = S
	aa = 0
o:
	w = aa
	x = W
	n = X
	j = Y
	ab = Z
e:
	if w == 0 {
		goto p
	}
	s = x
	h = j
q:
	if uint32(l2) <= uint32(h) {
		goto r
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -64 <= aU {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aZ = aU&63 | bF<<6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aZ
	a0 = 1
	a1 = h + a0
	C = s - a0
	if C != 0 {
		s = C
		h = a1
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 1
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bG+n<<2))) = aZ
	a2 = C
	a3 = a1
t:
	w = 0
	x = a2
	j = a3
	goto e
c:
	return D
k:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == F {
		D = E
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(a5) < uint32(H+I) {
		goto u
	}
	J = H << 2
	if J != 0 {
		goto v
	}
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a8 + a9
	goto l
u:
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(a6)
	return 15
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a7+I<<2, G, J)
	goto w
f:
	W = U
	X = l
	Y = V
	Z = r
	aa = 1
	goto o
x:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u&63 | bg<<6
	T = 1
	U = q - T
	V = i + T
	goto f
m:
	if uint32(l2) <= uint32(i) {
		goto y
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) <= uint32(l) {
		D = 15
		goto c
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if N == L {
		U = q
		V = i
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(N) <= uint32(u) {
		goto z
	}
A:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(v)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == v {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(r) < uint32(P+l) {
		goto C
	}
	Q = P << 2
	if Q != 0 {
		goto D
	}
E:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd + be
	R = l
	S = r
	goto n
y:
	K = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = K
	D = K
	goto c
z:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if uint32(u) <= uint32(ba) {
		goto x
	}
	goto A
B:
	return 1
C:
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	return 15
D:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bc+l<<2, O, Q)
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 15
d:
	goto F
p:
	if uint32(j) < uint32(l2) {
		goto G
	}
	aS = j
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aS
	return 0
G:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = bh
	c = j
I:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(d) <= uint32(b) {
		goto d
	}
	e = c + 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f = k & 255
	if 0 <= k {
		goto J
	}
	if uint32(k) <= 4294967263 {
		goto K
	}
	if uint32(k) <= 4294967279 {
		goto L
	}
	if uint32(k) <= 4294967284 {
		goto M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN == 0 {
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) < uint32(aO+b) {
		goto d
	}
	aP = aO << 2
	if aP != 0 {
		goto O
	}
P:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aQ = bz + bA
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aQ
	g = aQ
a:
	if l2 != e {
		b = g
		c = e
		goto I
	}
	aS = l2
	goto H
J:
	ac = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bi+b<<2))) = f
	g = ac
	goto a
b:
	w = 1
	x = o
	n = b
	j = p
	ab = d
	goto e
K:
	if !(uint32(k) <= 4294967233) {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 31
		ah = 1
		o = ah
		p = c + ah
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) < uint32(ae+b) {
		goto d
	}
	af = ae << 2
	if af != 0 {
		goto R
	}
S:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = bk + bl
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag
	g = ag
	goto a
Q:
	return 1
R:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bj+b<<2, ad, af)
	goto S
g:
	o = aR
	p = c + 1
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 15
	if l2 == e {
		goto T
	}
	switch f - 224 {
	case 0:
		goto U
	default:
		aR = 2
		goto g
	case 13:
		goto V
	}
T:
	switch f - 224 {
	case 0:
		ai = 160
		aj = 191
		goto h
	default:
	case 13:
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	ak = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	return ak
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ai)
	goto X
W:
	ai = 128
	aj = 159
	goto h
V:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -96 <= ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ar&31 | 832
	o = 1
	p = c + 2
	goto b
U:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if !(uint32((al - -64)&255) <= 223) {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = al & 63
		o = 1
		p = c + 2
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(y)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == y {
		goto Z
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) < uint32(an+b) {
		goto aa
	}
	ap = an << 2
	if ap != 0 {
		goto ab
	}
ac:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = bn + bo
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq
	g = aq
	goto a
Z:
	return 1
aa:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + ao
	return 15
ab:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bm+b<<2, am, ap)
	goto ac
Y:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(z)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == z {
		goto ad
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) < uint32(at+b) {
		goto ae
	}
	av = at << 2
	if av != 0 {
		goto af
	}
ag:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = bq + br
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw
	g = aw
	goto a
ad:
	return 1
ae:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + au
	return 15
af:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bp+b<<2, as, av)
	goto ag
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 7
	if l2 == e {
		goto ah
	}
	switch f - 240 {
	case 0:
		goto ai
	default:
		aR = 3
		goto g
	case 4:
		goto aj
	}
ah:
	switch f - 240 {
	case 0:
		ax = 144
		ay = 191
		goto i
	default:
	case 4:
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	az = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 3
	return az
i:
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ax)
	goto al
ak:
	ax = 128
	ay = 143
	goto i
j:
	aM = 2
	o = aM
	p = c + aM
	goto b
aj:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -112 <= aG {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aG&15 | 256
	goto j
ai:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if !(uint32((aA - -64)&255) <= 207) {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aA & 63
		goto j
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = A
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(A)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB == A {
		goto an
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) < uint32(aC+b) {
		goto ao
	}
	aE = aC << 2
	if aE != 0 {
		goto ap
	}
aq:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = bt + bu
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aF
	g = aF
	goto a
an:
	return 1
ao:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + aD
	return 15
ap:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bs+b<<2, aB, aE)
	goto aq
am:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = B
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(B)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aH == B {
		goto ar
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) < uint32(aI+b) {
		goto as
	}
	aK = aI << 2
	if aK != 0 {
		goto at
	}
au:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aL = bw + bx
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aL
	g = aL
	goto a
ar:
	return 1
as:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + aJ
	return 15
at:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bv+b<<2, aH, aK)
	goto au
N:
	return 1
O:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, by+b<<2, aN, aP)
	goto P
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aT = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s
	return aT
s:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aW == aV {
		goto av
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ab) < uint32(aX+n) {
		goto aw
	}
	aY = aX << 2
	if aY != 0 {
		goto ax
	}
ay:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bD + bE
	a2 = s
	a3 = h
	goto t
av:
	return 1
aw:
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	return 15
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bC+n<<2, aW, aY)
	goto ay
}
func Fn6013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dc, b, dd, de, q, J, aY, K, df, L, dg, dh, aZ, di, r, a0 int32
	var a1, a2, a3, N, s, dj, dk, dl, a4, dm, a5, a6, a7, a8, O, dn int32
	var do, t, P, a9, Q, dp, R, dq, dr, ba, ds, u, bb, bc, bd, be int32
	var S, v, dt, du, dv, bf, dw, bg, bh, bi, bj, T, dx, U, dy, dz int32
	var dA, w, V, dB, bk, dC, W, bl, x, X, bm, Y, dD, Z, bn, dE int32
	var dF, bo, dG, y, aa, bp, bq, br, dH, dI, bs, ab, ac, k, dJ, dK int32
	var dL, bt, dM, bu, bv, bw, ad, dN, z, l, dO, dP, dQ, bx, dR, by int32
	var bz, bA, bB, dS, ae, dT, dU, dV, bC, dW, bD, bE, bF, dX, dY, dZ int32
	var bG, d0, d1, A, bH, d2, af, d3, bI, d4, d5, bJ, bK, d6, d7, bL int32
	var bM, d8, d9, e, ea, bN, ag, eb, ah, ec, ed, bO, ee, bP, ai, bQ int32
	var bR, ef, eg, bS, eh, bT, aj, ak, ei, al, ej, ek, bU, el, bV, bW int32
	var n, em, am, bX, B, en, eo, ep, bY, eq, bZ, b0, b1, er, b2, es int32
	var an, ao, ap, aq, et, eu, ev, b3, ew, b4, b5, b6, ex, ey, b7, ez int32
	var C, b8, b9, ar, eA, eB, eC, ca, eD, cb, cc, cd, eE, eF, ce, c int32
	var eG, D, d, eH, as, eI, eJ, cf, eK, cg, ch, ci, eL, eM, at, eN int32
	var eO, cj, eP, ck, cl, au, eQ, eR, cm, eS, cn, co, cp, eT, av, eU int32
	var eV, cq, eW, cr, cs, aw, eX, f, ct, ax, eY, eZ, e0, cu, e1, cv int32
	var cw, cx, e2, e3, cy, ay, e4, e5, e6, cz, e7, cA, cB, cC, e8, E int32
	var az, e9, o, fa, fb, fc, fd, cD, fe, cE, cF, aA, cG, aB, p, ff int32
	var fg, fh, cH, fi, cI, cJ, cK, cL, aC, fj, fk, fl, cM, fm, cN, cO int32
	var cP, fn, fo, fp, fq, fr, fs, ft, aD, fu, fv, fw, g, fx, fy, fz int32
	var aE, fA, fB, F, cQ, aF, aG, fC, aH, fD, aI, fE, fF, fG, aJ, cR int32
	var fH, fI, fJ, cS, fK, G, H, cT, fL, fM, fN, cU, cV, cW, fO, fP int32
	var h, cX, aK, cY, fQ, fR, aL, fS, aM, fT, aN, fU, aO, fV, fW, fX int32
	var aP, cZ, fY, fZ, f0, I, aQ, f1, f2, aR, f3, aS, f4, aT, f5, f6 int32
	var f7, aU, c0, f8, f9, c1, ga, gb, i, gc, gd, c2, ge, gf, gg, gh int32
	var c3, gi, c4, gj, j, gk, gl, c5, gm, c6, gn, aV, c7, aW, gp, aX int32
	var gq, gr, c8, gs, c9, da, db, gt, gu, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dg, dk, dq, du, dy, dE, dK, dN, dP, dU, ec, ej, eo, eu, eB, eI
	_, _, _, _, _, _, _, _, _, _, _, _ = eN, eQ, eU, eZ, e5, fb, fg, fk, fE, fV, f5, gq
	dc = m.G0
	b = dc - 224
	m.G0 = b
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch dd - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
g:
	W = Fn28022(m, l3)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl == 0 {
		Z = W
		bn = W
		goto n
	}
	x = W
	X = bl
o:
	bm = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = bm + x
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Y) < uint32(dD) {
		y = Y
		aa = x
		bp = X
		bq = bm
		goto p
	}
	Z = Y
	bn = x
n:
	dE = Fn11745(m, l0, Z, 0)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	dG = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	y = Z
	aa = bn
	bp = bo
	bq = dG
p:
	if aa != 0 {
		goto q
	}
r:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = y
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if dH&64 == 0 {
		goto s
	}
	ab = 9295207
t:
	ac = Fn28022(m, ab)
	a = m.M
	k = ac + y
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dJ) <= uint32(k) {
		goto u
	}
	bu = y
	bv = br
v:
	if ac != 0 {
		goto w
	}
x:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = k
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dN = base.B2i32(ad == 2)
	if ad == 2 {
		goto y
	}
	z = 9
z:
	l = z + k
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dO) <= uint32(l) {
		goto A
	}
	by = k
	bz = bw
B:
	if z != 0 {
		goto C
	}
D:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = l
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if dS&8 != 0 {
		goto E
	}
F:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dZ != 1 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if bG == 0 {
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d0
	Fn11749(m, l0, 8562024, b+208)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
h:
	if l2 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if A == 0 {
		goto b
	}
	if l2 != A {
		goto G
	}
	bH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bH == 0 {
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = Fn11259(m, bH+44, d2)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(af)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bI == d4 {
		goto b
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if d5&4 != 0 {
		goto b
	}
	bJ = bI
	bK = 9034794
H:
	d6 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d6
	Fn11749(m, l0, bK, b+192)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
b:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bL == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	if bM == 0 {
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d8
	Fn11749(m, l0, 9036345, b+176)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if ea&32 != 0 {
		goto I
	}
	if e == 0 {
		goto J
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bT = e
	aj = eh
K:
	ak = aj + 2
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ak) < uint32(ei) {
		bV = bT
		bW = aj
		n = ak
		goto L
	}
	al = ak
M:
	ej = Fn11745(m, l0, al, 0)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	el = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bV = bU
	bW = el
	n = al
L:
	em = 8254
	*(*uint16)(unsafe.Add(a, uint32(bV+bW)+16)) = uint16(em)
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = n
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bX&64 == 0 {
		goto N
	}
	B = n + 9
	en = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(en) <= uint32(B) {
		goto O
	}
	bZ = am
	b0 = n
P:
	b1 = bZ + b0
	er = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(b1)+24)) = uint8(er)
	gx = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b1)+16)) = gx
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = B
	es = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = b2
	ao = es
	ap = B
Q:
	if ao&32 != 0 {
		goto R
	}
	C = an
	b8 = ao
S:
	if b8&16 != 0 {
		goto T
	}
	c = C
U:
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if eG != 0 {
		goto V
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = cy + 9
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e4) <= uint32(ay) {
		goto W
	}
	cA = c
	cB = cy
X:
	cC = cA + cB
	e8 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*uint8)(unsafe.Add(a, uint32(cC)+24)) = uint8(e8)
	gB = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(cC)+16)) = gB
	E = ay
Y:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = E
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if e9&16 != 0 {
		goto Z
	}
	cF = az
	aA = E
aa:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	p = aA + aB
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ff) <= uint32(p) {
		goto ab
	}
	cI = cF
	cJ = aA
ac:
	if aB != 0 {
		goto ad
	}
ae:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = p
	aC = p + 5
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(fj) <= uint32(aC) {
		goto af
	}
	cN = cL
	cO = p
ag:
	cP = cN + cO
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(cP)+20)) = uint8(fn)
	fo = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(cP)+16)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fp)+12)) = aC
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if fq == 2 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 0
	Fn11749(m, b+216, 9299925, b+144)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aD != 0 {
		goto aj
	}
	g = 0
ak:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if fx&64 == 0 {
		h = g
		goto c
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if fy != 2 {
		h = g
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if fz == 0 {
		h = g
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if aE&1 != 0 {
		goto al
	}
	F = aE
am:
	cQ = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if cQ == 0 {
		h = g
		goto c
	}
	aF = g + 16
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aG == 0 {
		goto an
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = fC + 1
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aH) < uint32(fD) {
		aJ = aH
		cR = aG
		goto ao
	}
	aI = aH
ap:
	fE = Fn11745(m, l0, aI, 0)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = aI
	cR = fG
ao:
	fH = 10
	*(*uint8)(unsafe.Add(a, uint32(aJ+cR+15))) = uint8(fH)
	fI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fI)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	Fn11749(m, l0, 9301856, b+128)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if cS != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	Fn11749(m, l0, 9300174, b+96)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+216))
	h = fP
c:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if cX != 0 {
		goto as
	}
	i = h
at:
	if i != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if gf&32 != 0 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn11749(m, l0, 9300174, b)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	m.G0 = b + 224
	return
e:
	dB = 10
	*(*uint8)(unsafe.Add(a, uint32(w+V+15))) = uint8(dB)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = w
	dC = Fn28022(m, l3)
	a = m.M
	x = dC
	X = bk
	goto o
j:
	dy = Fn11745(m, l0, U, 0)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = U
	V = dA
	goto e
l:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if do == 0 {
		goto g
	}
	t = Fn28022(m, l3)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P != 0 {
		goto ay
	}
	R = t
az:
	dq = Fn11745(m, l0, R, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	ds = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	u = R
	bb = ba
	bc = ds
aA:
	if t != 0 {
		goto aB
	}
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = u
	be = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	S = *(*int32)(unsafe.Add(a, uint32(be)+12))
	v = S + u
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dt) <= uint32(v) {
		goto aD
	}
	bg = u
	bh = bd
aE:
	if S != 0 {
		goto aF
	}
aG:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = v
	T = v + 1
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(T) < uint32(dx) {
		w = T
		V = bj
		goto e
	}
	U = T
	goto j
m:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if de == 0 {
		goto g
	}
	q = Fn28022(m, l3)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 0 {
		goto aH
	}
	L = q
aI:
	dg = Fn11745(m, l0, L, 0)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	di = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	r = L
	a0 = aZ
	a1 = di
aJ:
	if q != 0 {
		goto aK
	}
aL:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = r
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	N = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	s = N + r
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dj) <= uint32(s) {
		goto aM
	}
	a5 = r
	a6 = a2
aN:
	if N != 0 {
		goto aO
	}
aP:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = s
	O = s + 1
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dn) <= uint32(O) {
		U = O
		goto j
	}
	w = O
	V = a8
	goto e
aH:
	aY = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = aY + q
	df = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(K) < uint32(df) {
		r = K
		a0 = J
		a1 = aY
		goto aJ
	}
	L = K
	goto aI
a:
	return
aK:
	base.MemoryCopy(m, a0+a1+16, l3, q)
	goto aL
aM:
	dk = Fn11745(m, l0, s, 0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dm = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = dm
	a6 = a4
	goto aN
aO:
	a7 = 16
	base.MemoryCopy(m, a5+a6+a7, a3+a7, N)
	goto aP
ay:
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = a9 + t
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) < uint32(dp) {
		u = Q
		bb = P
		bc = a9
		goto aA
	}
	R = Q
	goto az
aB:
	base.MemoryCopy(m, bb+bc+16, l3, t)
	goto aC
aD:
	du = Fn11745(m, l0, v, 0)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	dw = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = dw
	bh = bf
	goto aE
aF:
	bi = 16
	base.MemoryCopy(m, bg+bh+bi, be+bi, S)
	goto aG
q:
	base.MemoryCopy(m, bp+bq+16, l3, aa)
	goto r
s:
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dI != 0 {
		goto aQ
	}
	bs = 9295169
aR:
	ab = bs
	goto t
aQ:
	bs = 9295218
	goto aR
u:
	dK = Fn11745(m, l0, k, 0)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	dM = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = dM
	bv = bt
	goto v
w:
	base.MemoryCopy(m, bu+bv+16, ab, ac)
	goto x
y:
	z = 5
	goto z
A:
	dP = Fn11745(m, l0, l, 0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	dR = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	by = dR
	bz = bx
	goto B
C:
	if ad == 2 {
		goto aS
	}
	bA = 8717664
aT:
	base.MemoryCopy(m, by+bz+16, bA, z)
	goto D
aS:
	bA = 8602678
	goto aT
E:
	ae = l + 12
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dT) <= uint32(ae) {
		goto aU
	}
	bD = bB
	bE = l
aV:
	bF = bE + bD
	dX = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(bF)+24)) = dX
	gw = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(bF)+16)) = gw
	dY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = ae
	goto F
aU:
	dU = Fn11745(m, l0, ae, 0)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	dW = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bD = bC
	bE = dW
	goto aV
G:
	bJ = A
	bK = 9034179
	goto H
I:
	if e == 0 {
		goto aW
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = bN + 6
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(eb) {
		bP = e
		ai = ag
		bQ = bN
		goto aX
	}
	ah = ag
aY:
	ec = Fn11745(m, l0, ah, 0)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	ee = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bP = bO
	ai = ah
	bQ = ee
aX:
	bR = bP + bQ
	ef = int32(*(*uint16)(unsafe.Add(a, _consts[15])))
	*(*uint16)(unsafe.Add(a, uint32(bR)+20)) = uint16(ef)
	eg = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = eg
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = ai
	bT = bS
	aj = ai
	goto K
aW:
	ah = 6
	goto aY
J:
	al = 2
	goto M
N:
	an = am
	ao = bX
	ap = n
	goto Q
O:
	eo = Fn11745(m, l0, B, 0)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	eq = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	bZ = bY
	b0 = eq
	goto P
R:
	aq = ap + 6
	et = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(et) <= uint32(aq) {
		goto aZ
	}
	b4 = an
	b5 = ap
a0:
	b6 = b4 + b5
	ex = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(b6)+20)) = uint16(ex)
	ey = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = ey
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = aq
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = b7
	b8 = ez
	goto S
aZ:
	eu = Fn11745(m, l0, aq, 0)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ew = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b4 = b3
	b5 = ew
	goto a0
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ar = b9 + 7
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(eA) <= uint32(ar) {
		goto a1
	}
	cb = C
	cc = b9
a2:
	cd = cc + cb
	eE = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(cd)+19)) = eE
	eF = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = eF
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = ar
	c = ce
	goto U
a1:
	eB = Fn11745(m, l0, ar, 0)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	eD = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	cb = ca
	cc = eD
	goto a2
V:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch eH&7 - 1 {
	case 0:
		goto a3
	case 1:
		goto a4
	default:
	case 3:
		goto a5
	}
	av = d + 19
	if uint32(D) <= uint32(av) {
		goto a6
	}
	cr = c
	cs = d
a7:
	aw = cs + cr
	eX = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(aw)+31)) = eX
	gz = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = gz
	gA = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = gA
	f = av
f:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = f
	ax = f + 7
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(eY) <= uint32(ax) {
		goto a8
	}
	cv = ct
	cw = f
a9:
	cx = cv + cw
	e2 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(cx)+19)) = e2
	e3 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(cx)+16)) = e3
	E = ax
	goto Y
a4:
	au = d + 10
	if uint32(D) <= uint32(au) {
		goto ba
	}
	cn = c
	co = d
bb:
	cp = co + cn
	eT = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(cp)+24)) = uint16(eT)
	gy = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(cp)+16)) = gy
	f = au
	goto f
a5:
	at = d + 8
	if uint32(D) <= uint32(at) {
		goto bc
	}
	ck = c
	cl = d
bd:
	*(*int64)(unsafe.Add(a, uint32(cl+ck)+16)) = 2334399943808742000
	f = at
	goto f
a3:
	as = d + 7
	if uint32(D) <= uint32(as) {
		goto be
	}
	cg = c
	ch = d
bf:
	ci = ch + cg
	eL = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(ci)+19)) = eL
	eM = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(ci)+16)) = eM
	f = as
	goto f
be:
	eI = Fn11745(m, l0, as, 0)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	eK = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	cg = cf
	ch = eK
	goto bf
bc:
	eN = Fn11745(m, l0, at, 0)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	eP = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ck = cj
	cl = eP
	goto bd
ba:
	eQ = Fn11745(m, l0, au, 0)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	eS = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = cm
	co = eS
	goto bb
a6:
	eU = Fn11745(m, l0, av, 0)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)))
	eW = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	cr = cq
	cs = eW
	goto a7
a8:
	eZ = Fn11745(m, l0, ax, 0)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cv = cu
	cw = e1
	goto a9
W:
	e5 = Fn11745(m, l0, ay, 0)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	e7 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = cz
	cB = e7
	goto X
Z:
	o = E + 1
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(fa) <= uint32(o) {
		goto bg
	}
	cD = az
bh:
	fe = 38
	*(*uint8)(unsafe.Add(a, uint32(cD+o+15))) = uint8(fe)
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = o
	cF = cE
	aA = o
	goto aa
bg:
	fb = Fn11745(m, l0, o, 0)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = fd
	goto bh
ab:
	fg = Fn11745(m, l0, p, 0)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	fi = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cI = cH
	cJ = fi
	goto ac
ad:
	cK = 16
	base.MemoryCopy(m, cI+cJ+cK, cG+cK, aB)
	goto ae
af:
	fk = Fn11745(m, l0, aC, 0)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	fm = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	cN = cM
	cO = fm
	goto ag
ah:
	gC = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l3
	Fn11749(m, l0, 9304575, b+160)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto ai
aj:
	fu = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+fu)+16)) = uint8(fv)
	fw = *(*int32)(unsafe.Add(a, uint32(b)+216))
	g = fw
	goto ak
al:
	fA = *(*int32)(unsafe.Add(a, _consts[30]))
	fB = *(*int32)(unsafe.Add(a, uint32(fA+aE)))
	F = fB
	goto am
an:
	aI = 1
	goto ap
aq:
	fK = *(*int32)(unsafe.Add(a, uint32(F)+16))
	G = fK + 20
	H = 0
	cT = cS * 24
bi:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(G-12))))
	if fL != 0 {
		goto bj
	}
	cU = H
bk:
	cV = 24
	cW = cT - cV
	if cW != 0 {
		G = G + cV
		H = cU
		cT = cW
		goto bi
	}
	goto ar
bj:
	fM = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	Fn11749(m, l0, 9328131, b+112)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cU = H + 1
	goto bk
as:
	aK = h + 16
	cY = 1
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = fQ + int32(uint32(fR)>>14)&cY
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM != 0 {
		goto bl
	}
	aO = cY
bm:
	fV = Fn11745(m, l0, aO, 0)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = aO
	cZ = fX
bn:
	fY = 10
	*(*uint8)(unsafe.Add(a, uint32(aP+cZ+15))) = uint8(fY)
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fZ)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	Fn11749(m, l0, 9301808, b+80)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if aL != 0 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	Fn11749(m, l0, 9300174, b+48)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+216))
	i = gb
	goto at
bl:
	fT = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = fT + 1
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aN) < uint32(fU) {
		aP = aN
		cZ = aM
		goto bn
	}
	aO = aN
	goto bm
bo:
	I = 0
	aQ = cX
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	Fn11749(m, l0, 9299925, b - -64)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	Fn6014(m, l0, l1, aQ, I, base.B2i32(uint32(I) < uint32(fS)))
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aR != 0 {
		goto br
	}
	aT = 1
bs:
	f5 = Fn11745(m, l0, aT, 0)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = aT
	c0 = f7
bt:
	f8 = 10
	*(*uint8)(unsafe.Add(a, uint32(aU+c0+15))) = uint8(f8)
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f9)+12)) = aU
	c1 = I + 1
	if aL != c1 {
		I = c1
		aQ = aQ + 20
		goto bq
	}
	goto bp
br:
	f3 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = f3 + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aS) < uint32(f4) {
		aU = aS
		c0 = aR
		goto bt
	}
	aT = aS
	goto bs
au:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if gc&64 != 0 {
		goto k
	}
	gd = *(*int32)(unsafe.Add(a, uint32(i)))
	c2 = gd - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto k
	}
	Fn9443(m, i)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	goto av
aw:
	gg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gh = *(*int32)(unsafe.Add(a, uint32(gg-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	if gh&536870912 != 0 {
		goto bu
	}
	c3 = 8642361
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c3
	Fn11749(m, l0, 9295157, b+32)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gj = *(*int32)(unsafe.Add(a, uint32(c4-12)))
	if gj&33554431 == 0 {
		goto d
	}
	gD = *(*int64)(unsafe.Add(a, uint32(c4-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gD
	j = Fn9856(m, b+24)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn11749(m, l0, 9295389, b+16)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if c5&64 != 0 {
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(j)))
	c6 = gm - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		goto d
	}
	if c5&128 != 0 {
		goto bw
	}
	Fn9443(m, j)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
d:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aV == 0 {
		goto bx
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = c7 + 2
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aW) < uint32(gp) {
		c9 = aV
		da = aW
		db = c7
		goto by
	}
	aX = aW
bz:
	gq = Fn11745(m, l0, aX, 0)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gs = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	c9 = c8
	da = aX
	db = gs
by:
	gt = 2653
	*(*uint16)(unsafe.Add(a, uint32(c9+db)+16)) = uint16(gt)
	gu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gu)+12)) = da
	goto ax
bu:
	c3 = 8642277
	goto bv
bw:
	Fn28045(m, j)
	a = m.M
	goto d
bx:
	aX = 2
	goto bz
}
func Fn6551(m *base.Module, l0 int32, l1 int32) {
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
	dJ = Fn9565(m, dI, 8580701, B)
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
	d = Fn9468(m)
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
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[32]))))
	bN = bG | (P ^ dS)
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[33]))))
	bO = bM | (P ^ dT)
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[34]))))
	bP = bL | (P ^ dU)
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[35]))))
	bQ = bK | (P ^ dV)
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[36]))))
	bR = bJ | (P ^ dW)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(n+24425984 - -64))))
	bS = bI | (P ^ dX)
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[37]))))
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
	d0 = Fn27486(m, c+96, a6)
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
	Fn27488(m, bW, R)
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
	Fn27491(m, e, i)
	a = m.M
	L = b + 160
	f = b + 600
	Fn27483(m, L, e, f)
	a = m.M
	g = b + 520
	h = b + 560
	Fn27483(m, b+dd, g, h)
	a = m.M
	Fn27483(m, b+240, h, f)
	a = m.M
	Fn27483(m, b+280, e, g)
	a = m.M
	Fn27484(m, e, L, bW)
	a = m.M
	Fn27483(m, i, e, f)
	a = m.M
	C = b + 360
	Fn27483(m, C, g, h)
	a = m.M
	D = b + 400
	Fn27483(m, D, h, f)
	a = m.M
	E = b + 440
	Fn27483(m, E, e, g)
	a = m.M
	bX = b + 800
	Fn27488(m, bX, i)
	a = m.M
	Fn27484(m, e, L, bX)
	a = m.M
	Fn27483(m, i, e, f)
	a = m.M
	Fn27483(m, C, g, h)
	a = m.M
	Fn27483(m, D, h, f)
	a = m.M
	Fn27483(m, E, e, g)
	a = m.M
	bY = b + 960
	Fn27488(m, bY, i)
	a = m.M
	Fn27484(m, e, L, bY)
	a = m.M
	Fn27483(m, i, e, f)
	a = m.M
	Fn27483(m, C, g, h)
	a = m.M
	Fn27483(m, D, h, f)
	a = m.M
	Fn27483(m, E, e, g)
	a = m.M
	bZ = b + 1120
	Fn27488(m, bZ, i)
	a = m.M
	Fn27484(m, e, L, bZ)
	a = m.M
	Fn27483(m, i, e, f)
	a = m.M
	Fn27483(m, C, g, h)
	a = m.M
	Fn27483(m, D, h, f)
	a = m.M
	Fn27483(m, E, e, g)
	a = m.M
	b0 = b + 1280
	Fn27488(m, b0, i)
	a = m.M
	Fn27484(m, e, L, b0)
	a = m.M
	Fn27483(m, i, e, f)
	a = m.M
	Fn27483(m, C, g, h)
	a = m.M
	Fn27483(m, D, h, f)
	a = m.M
	Fn27483(m, E, e, g)
	a = m.M
	b1 = b + 1440
	Fn27488(m, b1, i)
	a = m.M
	Fn27484(m, e, L, b1)
	a = m.M
	Fn27483(m, i, e, f)
	a = m.M
	Fn27483(m, C, g, h)
	a = m.M
	Fn27483(m, D, h, f)
	a = m.M
	Fn27483(m, E, e, g)
	a = m.M
	b2 = b + 1600
	Fn27488(m, b2, i)
	a = m.M
	Fn27484(m, e, L, b2)
	a = m.M
	Fn27483(m, i, e, f)
	a = m.M
	Fn27483(m, C, g, h)
	a = m.M
	Fn27483(m, D, h, f)
	a = m.M
	Fn27483(m, E, e, g)
	a = m.M
	Fn27488(m, b+1760, i)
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
	aU = int32(*(*int8)(unsafe.Add(a, uint32(a9)+uint32(_consts[38]))))
	Fn27491(m, b+480, b+1928)
	a = m.M
	if 0 < aU {
		goto i
	}
	if 0 <= aU {
		goto d
	}
	b4 = b + 320
	bb = b + 480
	Fn27483(m, b4, bb, f)
	a = m.M
	Fn27483(m, C, g, h)
	a = m.M
	Fn27483(m, D, h, f)
	a = m.M
	Fn27483(m, E, bb, g)
	a = m.M
	Fn27490(m, bb, b4, b+640+int32(uint32((0-aU)&254)>>1)*160)
	a = m.M
d:
	b5 = b + 480
	Fn27483(m, b, b5, f)
	a = m.M
	Fn27483(m, X, g, h)
	a = m.M
	Fn27483(m, W, h, f)
	a = m.M
	Fn27483(m, b+120, b5, g)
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
	Fn27481(m, c, c)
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
	dL = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn6481(m, dL)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto c
f:
	dO = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn9541(m, dO, 1, 8748634, 0)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto c
i:
	b3 = b + 320
	ba = b + 480
	Fn27483(m, b3, ba, f)
	a = m.M
	Fn27483(m, C, g, h)
	a = m.M
	Fn27483(m, D, h, f)
	a = m.M
	Fn27483(m, E, ba, g)
	a = m.M
	Fn27484(m, ba, b3, b+640+int32(uint32(aU&254)>>1)*160)
	a = m.M
	goto d
l:
	Fn9443(m, d)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, _consts[39]))
	gi = Fn9987(m, gh, 8926274, 0)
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
func Fn7464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, bl, b, bm, av, bn, bo, bp, bq, n, J, Q, K, aw, br, bs int32
	var bt, bu, bv, ax, C, R, e, ay, bw, S, T, az, L, U, bx, aA int32
	var V, W, X, aB, aC, aD, Y, aE, Z, N, aa, by, aF, ab, ac, ad int32
	var aG, aH, aI, ae, aJ, af, ag, bz, bA, bB, bC, o, bD, aK, bE, bF int32
	var bG, aL, bH, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, p int32
	var aY, bI, aZ, bJ, bK, bL, a0, bM, q, a1, bN, a2, bO, bP, bQ, a3 int32
	var r, g, c, f, h, i, j, k, l, s, t, u, v, w, D, bR int32
	var bS, bT, bU, ah, ai, aj, ak, al, bV, a4, bW, am, a5, bX, a6, an int32
	var ao, ap, bY, E, F, O, bZ, a7, aq, b0, b1, b2, a8, ar, as, at int32
	var b3, b4, b5, b6, au, G, b7, b8, H, b9, ca, I, cb, cc, x, cd int32
	var ce, cf, cg, y, ch, ci, cj, ck, cl, a9, cm, ba, z, cn, co, cp int32
	var cq, cr, A, cs, ct, cu, cv, cw, bb, cx, bc, cy, bd, cz, be, cA int32
	var bf, cB, bg, bh, cC, cD, d, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, P, dl, bi, dm, dn, do, bj, bk, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = cJ, cM, cP, cS, cV, cY, c1, c4, c7, da, dd, dg, dj
	B = 0
	bl = m.G0
	b = bl - 4496
	m.G0 = b
	base.MemoryFill(m, b+4352, B, int32(144))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = B
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bm == B {
		goto s
	}
	if 15 < uint32(l1) {
		e = B
		goto e
	}
	if int32(1)<<(uint(l1)%32)&36352 == 0 {
		e = B
		goto e
	}
	av = Fn9264(m, l0+16, b+4348, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if av != 25493460 {
		e = av
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	bp = Fn8912(m, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	J = 0
u:
	Q = J + n
	K = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if uint32((K-48)&255) < 10 {
		goto k
	}
	if uint32((K&223-65)&255) < 26 {
		goto k
	}
	aw = K - 43
	if 3 < uint32(aw) {
		goto l
	}
	if aw == 1 {
		goto l
	}
k:
	J = J + 1
	goto u
b:
	m.G0 = b + 4496
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
i:
	switch l1 {
	case 0, 18:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 9:
		goto E
	case 10:
		goto F
	case 11:
		goto G
	case 12:
		goto H
	case 13:
		goto I
	case 14:
		goto J
	case 15:
		goto K
	case 16, 17:
		goto L
	default:
	}
	bk = 0
	Fn8929(m, bk, 2, 8712693, bk)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
M:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[41]))))
	b1 = Fn12075(m, C, b0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto N
	}
	a8 = 3
O:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = a8
	goto b
e:
	ay = l1 - 8
	if uint32(ay) <= 10 {
		goto P
	}
	S = 0
Q:
	if base.B2i32(l1 != 18)&base.B2i32(7 <= uint32(l1-9)) != 0 {
		goto R
	}
	T = S | 2
S:
	az = T & 1
	if az != 0 {
		goto T
	}
	N = *(*int32)(unsafe.Add(a, _consts[42]))
	if N == l0 {
		goto U
	}
	if N == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	by = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if aa != by {
		goto c
	}
	aF = 16
	ab = 0
	if aa == ab {
		af = ab
		goto m
	}
	ac = l0 + aF
	ad = N + aF
	aG = aa
V:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aH == aI {
		goto W
	}
	af = aH - aI
m:
	if af != 0 {
		goto c
	}
	r = e
	g = 25554420
	c = 25554416
	f = 25554424
	h = 25554496
	i = 25554480
	j = 25554464
	k = 25554440
	l = 25554400
	s = 25554456
	t = 25554448
	u = 25554432
	v = 25554408
	w = 25554392
d:
	D = 2
	if uint32(D) < uint32(l1-9) {
		goto X
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	bS = Fn12060(m)
	a = m.M
	if bR == bS {
		goto Y
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	bU = Fn12061(m)
	a = m.M
	if bT == bU {
		goto Z
	}
	ah = 1
	ai = 0
	aj = Fn12062(m, ai, ai)
	a = m.M
	if aj <= ai {
		goto aa
	}
	ak = 4
	al = Fn9493(m, aj, ak, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a4 = Fn12062(m, aj, al)
	a = m.M
	if a4 <= 0 {
		an = D
		ao = ak
		ap = ah
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	am = al
	a5 = a4
ab:
	bX = *(*int32)(unsafe.Add(a, uint32(am)))
	if bX != bW {
		goto ac
	}
	an = 16
	ao = 32
	ap = 8
n:
	Fn9443(m, al)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	E = an
	F = ao
	O = ap
j:
	bZ = Fn12060(m)
	a = m.M
	a7 = base.B2i32(r != 25493460) | base.B2i32(bZ != 0)
	if a7 != 0 {
		goto ad
	}
	aq = 73
ae:
	if l1 == 11 {
		ar = E
		as = aq
		at = F
		goto i
	}
	if a7 != 0 {
		ar = E
		as = aq
		at = F
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 3
	goto b
a:
	return
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
af:
	if J == 0 {
		C = n
		goto f
	}
	if K != 58 {
		C = n
		goto f
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	if br != 47 {
		C = n
		goto f
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	if bs != 47 {
		C = n
		goto f
	}
	bt = Fn8910(m, n, b+240)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if bt != 0 {
		goto ag
	}
	ax = bv
ah:
	C = ax
f:
	R = l1 - 9
	if base.B2i32(uint32(R) <= 6)&(int32(base.Ui32(int32(71))>>(uint(R)%32))&1) != 0 {
		goto M
	}
	e = 25493460
	goto e
l:
	goto af
ag:
	ax = b + 240
	goto ah
P:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[43]))))
	S = bw
	goto Q
c:
	if e != 0 {
		o = e
		goto o
	}
	ag = Fn9264(m, l0+16, b+4348, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if ag == 25493460 {
		goto ai
	}
	if ag == 0 {
		goto p
	}
	o = ag
o:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	aK = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if aK == 0 {
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	bF = m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, o, bE, T|4, b+4352, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto aj
	}
p:
	if uint32(l1-9) < 7 {
		goto q
	}
	switch l1 - 8 {
	case 0, 8:
		aL = 9086215
		goto ak
	default:
	case 10:
		goto q
	}
	aL = 9357320
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	Fn8929(m, 0, 2, 9035001, b+16)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
R:
	T = S
	goto S
T:
	L = *(*int32)(unsafe.Add(a, _consts[44]))
	if L == l0 {
		goto al
	}
	if L == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if U != bx {
		goto c
	}
	aA = 16
	V = 0
	if U == V {
		Z = V
		goto r
	}
	W = l0 + aA
	X = L + aA
	aB = U
am:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aC == aD {
		goto an
	}
	Z = aC - aD
r:
	if Z != 0 {
		goto c
	}
	r = e
	g = 25554564
	c = 25554560
	f = 25554568
	h = 25554640
	i = 25554624
	j = 25554608
	k = 25554584
	l = 25554544
	s = 25554600
	t = 25554592
	u = 25554576
	v = 25554552
	w = 25554536
	goto d
al:
	r = e
	g = 25554564
	c = 25554560
	f = 25554568
	h = 25554640
	i = 25554624
	j = 25554608
	k = 25554584
	l = 25554544
	s = 25554600
	t = 25554592
	u = 25554576
	v = 25554552
	w = 25554536
	goto d
an:
	Y = 1
	aE = aB - Y
	if aE != 0 {
		W = W + Y
		X = X + Y
		aB = aE
		goto am
	}
	Z = V
	goto r
U:
	r = e
	g = 25554420
	c = 25554416
	f = 25554424
	h = 25554496
	i = 25554480
	j = 25554464
	k = 25554440
	l = 25554400
	s = 25554456
	t = 25554448
	u = 25554432
	v = 25554408
	w = 25554392
	goto d
W:
	ae = 1
	aJ = aG - ae
	if aJ != 0 {
		ac = ac + ae
		ad = ad + ae
		aG = aJ
		goto V
	}
	af = ab
	goto m
aj:
	aM = b + 4416
	aN = b + 4408
	aO = b + 4456
	aP = b + 4440
	aQ = b + 4424
	aR = b + 4400
	aS = b + 4392
	aT = b + 4368
	aU = b + 4376
	aV = b + 4360
	aW = b + 4384
	aX = b + 4380
	if az != 0 {
		goto ao
	}
ap:
	q = *(*int32)(unsafe.Add(a, _consts[42]))
	if q == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a1&64 != 0 {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	a2 = bN - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto g
	}
	if a1&128 != 0 {
		goto aq
	}
	Fn9443(m, q)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
g:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bP&64 == 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, _consts[42])) = l0
	a3 = b + 4352
	base.MemoryCopy(m, int32(25554392), a3, int32(144))
	r = o
	g = aX
	c = aU
	f = aW
	h = aO
	i = aP
	j = aQ
	k = aR
	l = aV
	s = aM
	t = aN
	u = aS
	v = aT
	w = a3
	goto d
ai:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	bB = Fn8912(m, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		o = 25493460
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
ao:
	p = *(*int32)(unsafe.Add(a, _consts[44]))
	if p == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aY&64 != 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	aZ = bI - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		goto h
	}
	if aY&128 != 0 {
		goto at
	}
	Fn9443(m, p)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
h:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bK&64 == 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, _consts[44])) = l0
	a0 = b + 4352
	base.MemoryCopy(m, int32(25554536), a0, int32(144))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	if bM&61440 == 40960 {
		r = o
		g = aX
		c = aU
		f = aW
		h = aO
		i = aP
		j = aQ
		k = aR
		l = aV
		s = aM
		t = aN
		u = aS
		v = aT
		w = a0
		goto d
	}
	goto ap
at:
	Fn28045(m, p)
	a = m.M
	goto h
au:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bL + 1
	goto av
aq:
	Fn28045(m, q)
	a = m.M
	goto g
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bQ + 1
	goto as
X:
	ar = D
	as = 1
	at = 4
	goto i
Y:
	E = 128
	F = 256
	O = 64
	goto j
Z:
	E = 16
	F = 32
	O = 8
	goto j
aa:
	E = D
	F = 4
	O = ah
	goto j
ac:
	a6 = a5 - 1
	if a6 != 0 {
		am = am + 4
		a5 = a6
		goto ab
	}
	an = D
	ao = ak
	ap = ah
	goto n
ad:
	aq = O
	goto ae
N:
	a8 = 2
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 224
	bh = Fn11264(m, 26)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = bh
	Fn11272(m, bh)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	d = 4
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	dv = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*uint32)(unsafe.Add(a, uint32(b)+224)) = uint32(dv)
	dw = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*uint32)(unsafe.Add(a, uint32(b)+208)) = uint32(dw)
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cE
	dx = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*uint32)(unsafe.Add(a, uint32(b)+176)) = uint32(dx)
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cG
	dy = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*uint32)(unsafe.Add(a, uint32(b)+128)) = uint32(dy)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	dz = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(dz)
	dA = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(dA)
	dB = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(dB)
	dC = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*uint32)(unsafe.Add(a, uint32(b)+64)) = uint32(dC)
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cH
	dD = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(dD)
	cI = *(*int32)(unsafe.Add(a, uint32(l2)))
	cJ = Fn11309(m, cI, b+224)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l2)))
	cM = Fn11309(m, cL, b+208)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l2)))
	cP = Fn11309(m, cO, b+192)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l2)))
	cS = Fn11309(m, cR, b+176)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l2)))
	cV = Fn11309(m, cU, b+160)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l2)))
	cY = Fn11309(m, cX, b+144)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c1 = Fn11309(m, c0, b+128)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c4 = Fn11309(m, c3, b+112)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c7 = Fn11309(m, c6, b+96)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	da = Fn11309(m, c9, b+80)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l2)))
	dd = Fn11309(m, dc, b - -64)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(l2)))
	dg = Fn11309(m, df, b+48)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l2)))
	dj = Fn11309(m, di, b+32)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	P = 0
aw:
	dl = *(*int32)(unsafe.Add(a, uint32(l2)))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[46])))
	dm = Fn28022(m, bi)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b+240+P)))
	Fn11299(m, dl, bi, dm, dn)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bj = P + 4
	if bj != 52 {
		P = bj
		goto aw
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 3
	goto b
J:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if cB&61440 == 40960 {
		goto ax
	}
	bg = 2
ay:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bg
	goto b
I:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if cA&61440 == 16384 {
		goto az
	}
	bf = 2
aA:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bf
	goto b
H:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if cz&61440 == 32768 {
		goto aB
	}
	be = 2
aC:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = be
	goto b
G:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if cy&as != 0 {
		goto aD
	}
	bd = 2
aE:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bd
	goto b
F:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if cx&at != 0 {
		goto aF
	}
	bc = 2
aG:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bc
	goto b
E:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if cw&ar != 0 {
		goto aH
	}
	bb = 2
aI:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bb
	goto b
D:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	au = b6 & 61440
	if au == 40960 {
		goto aJ
	}
	switch int32(uint32(au)>>12) - 1 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	case 3:
		goto aM
	case 5:
		goto aN
	case 7:
		goto aO
	case 11:
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	Fn8929(m, 0, 8, 9243773, b)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	A = Fn9464(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+23)) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	cu = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = cu
	cv = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(A)+19)) = cv
	goto b
C:
	du = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(du)
	goto b
B:
	dt = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(dt)
	goto b
A:
	ds = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(ds)
	goto b
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = b5
	goto b
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = b4
	goto b
x:
	dr = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(dr)
	goto b
w:
	dq = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(dq)
	goto b
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = b3
	goto b
aJ:
	G = Fn9464(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+20)) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 1802398060
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(G))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	goto b
aP:
	z = Fn9464(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+22)) = uint8(co)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	cp = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = cp
	cq = int32(*(*uint16)(unsafe.Add(a, _consts[50])))
	*(*uint16)(unsafe.Add(a, uint32(z)+20)) = uint16(cq)
	goto b
aO:
	cl = *(*int32)(unsafe.Add(a, _consts[51]))
	a9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a9
	cm = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if cm&64 != 0 {
		goto aQ
	}
	ba = 262
aR:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ba
	goto b
aN:
	y = Fn9464(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+21)) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	cj = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = cj
	ck = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	*(*uint8)(unsafe.Add(a, uint32(y)+20)) = uint8(ck)
	goto b
aM:
	x = Fn9464(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+19)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	cf = int32(*(*uint16)(unsafe.Add(a, _consts[54])))
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(cf)
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(x)+18)) = uint8(cg)
	goto b
aL:
	I = Fn9464(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+20)) = uint8(cc)
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 1918986339
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(I))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	goto b
aK:
	H = Fn9464(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+20)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 1868982630
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(H))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	goto b
aQ:
	ba = 6
	goto aR
aH:
	bb = 3
	goto aI
aF:
	bc = 3
	goto aG
aD:
	bd = 3
	goto aE
aB:
	be = 3
	goto aC
az:
	bf = 3
	goto aA
ax:
	bg = 3
	goto ay
}
func Fn7978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bL, e, g, k, eD, eE, bM, eF, bN, bO, eG, eH, bP, bQ, bR, eI int32
	var eJ, eK, eL, bS, l, eM, eN, bT, eO, bU, eP, eQ, bV, eR, eS, bW int32
	var eT, C, bX, bY, bZ, aa, n, o, ab, eU, eV, b0, b1, b2, D, E int32
	var eW, eX, eY, ac, ad, eZ, ae, e0, af, e1, e2, e3, ag, b3, e4, b int32
	var ah, b4, e5, e6, F, b5, e7, e8, b6, e9, c, fa, ai, p, aj, b7 int32
	var ak, fb, al, fc, fd, b8, fe, b9, ca, cb, cc, ff, fg, am, fh, q int32
	var an, cd, ao, fi, ap, fj, fk, ce, fl, cf, cg, ch, ci, fm, G, cj int32
	var ck, cl, aq, ar, cm, fn, cn, fo, co, as, cp, at, cq, fp, cr, cs int32
	var ct, cu, au, av, cv, fq, cw, fr, cx, aw, cy, ax, ay, r, az, cz int32
	var aA, fs, aB, ft, fu, cA, fv, cB, cC, cD, cE, fw, cF, aC, d, fx int32
	var cG, fy, fz, aD, aE, fA, cH, aF, cI, H, I, fB, cJ, fC, fD, cK int32
	var aG, cL, aH, aI, fE, cM, fF, cN, fG, aJ, s, aK, cO, aL, fH, aM int32
	var fI, fJ, cP, fK, cQ, cR, cS, cT, fL, fM, cU, fN, fO, fP, fQ, aN int32
	var t, aO, cV, aP, fR, aQ, fS, fT, cW, fU, aR, cX, cY, cZ, c0, aS int32
	var fV, c1, c2, aT, fW, aU, fX, fY, fZ, J, c3, f0, c4, i, f1, f2 int32
	var f3, f4, c5, f5, c6, aV, K, aW, f6, f7, f8, c7, f9, c8, c9, da int32
	var ga, aX, L, aY, db, aZ, gb, a0, gc, gd, dc, ge, N, dd, de, df int32
	var dg, a1, gf, gg, gh, dh, gi, di, dj, dk, gj, gk, dl, gl, gm, a2 int32
	var dm, a3, gn, a4, gp, gq, dn, gr, do, dp, dq, gs, dr, gt, a5, O int32
	var a6, ds, a7, gu, a8, gv, gw, dt, gx, u, du, dv, dw, a9, ba, bb int32
	var P, gy, gz, gA, dx, gB, dy, dz, dA, dB, v, gC, gD, gE, gF, dC int32
	var gG, dD, dE, dF, Q, gH, gI, gJ, gK, dG, gL, gM, bc, R, bd, dH int32
	var be, gN, bf, gO, gP, dI, gQ, dJ, dK, dL, dM, gR, gS, bg, gT, bh int32
	var gU, bi, gV, gW, gX, bj, dN, gY, bk, gZ, dO, S, dP, bl, dQ, dR int32
	var g0, dS, dT, T, dU, bm, g1, g2, g3, dV, g4, dW, dX, g5, bn, U int32
	var bo, dY, bp, g6, bq, g7, g8, dZ, g9, br, d0, d1, d2, d3, bs, ha int32
	var d4, d5, bt, hb, bu, hc, hd, he, f, d6, hf, w, bv, bw, x, hg int32
	var hh, hi, d7, hj, d8, d9, ea, eb, bx, h, hk, hl, hm, ec, hn, ed int32
	var ee, ef, V, by, W, X, ho, hp, hq, eg, hr, eh, ei, ej, bz, Y int32
	var Z, hs, ht, hu, ek, hv, el, em, en, y, eo, z, A, hw, j, hx int32
	var hy, hz, hA, ep, hB, eq, er, bA, bB, hC, hD, hE, es, hF, et, eu int32
	var ev, hG, hH, bC, B, bD, ew, bE, hI, bF, hJ, hK, ex, hL, ey, ez int32
	var eA, eB, hM, bG, bH, hN, bI, hO, bJ, hP, hQ, hR, bK, eC, hS int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eG, eP, e1, fc, fj, ft, fy, fI, fS, fX, f2, f7, gc, gg, gp, gv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gz, gD, gI, gO, gV, g2, g7, hc, hh, hl, hp, ht, hy, hD, hJ, hP
	bL = l4
	e = l0 + 16
	g = l2 - (l3<<1 + l1)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto x
	}
y:
	bN = l1 + l3
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bO
	eG = Fn11745(m, e, g, bO)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	bP = 0
	bQ = base.B2i32(g == bP)
	if bQ == bP {
		goto z
	}
A:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(eJ)+12)) = g
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if eK != 1 {
		goto l
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if eL != 1 {
		goto l
	}
	bS = l0 + 72
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l != 0 {
		goto B
	}
C:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = bU
	eP = Fn11745(m, bS, g, bU)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if bQ == 0 {
		goto D
	}
E:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = g
l:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(bW+eT)+16)) = uint8(C)
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bX+16))))
	if bZ == C {
		D = bY
		E = C
		goto d
	}
	aa = bX + 17
	n = bY
	o = bZ
F:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ab == 0 {
		goto G
	}
	if o == ab {
		goto m
	}
	eU = Fn27873(m, o)
	a = m.M
	eV = Fn27873(m, ab)
	a = m.M
	if eU == eV {
		goto m
	}
	D = n
	E = o
d:
	eW = Fn27873(m, E)
	a = m.M
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	eY = Fn27873(m, eX)
	a = m.M
	if l3 != 0 {
		goto H
	}
I:
	b = l0 + 32
	if eW-eY == 0 {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if bC == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if B == 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	if bD != 0 {
		goto K
	}
	bF = B
L:
	hJ = Fn11745(m, b, bF, 0)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)))
	hL = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	ey = ex
	ez = bF
	eA = hL
M:
	if B != 0 {
		goto N
	}
O:
	hM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(hM)+12)) = ez
e:
	if l3 != 0 {
		goto P
	}
Q:
	return
x:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if eD&64 != 0 {
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(k)))
	bM = eE - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto n
	}
	Fn9443(m, k)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto y
a:
	return
z:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	base.MemoryCopy(m, bR+eI+16, bN, g)
	goto A
B:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if eM&64 != 0 {
		goto o
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l)))
	bT = eN - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto o
	}
	Fn9443(m, l)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	goto C
D:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	eR = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	base.MemoryCopy(m, bV+eR+16, bN, g)
	goto E
R:
	D = b1
	E = C
	goto d
G:
	D = n
	E = o
	goto d
m:
	b0 = 1
	b1 = n + b0
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if b2 != 0 {
		aa = aa + b0
		n = b1
		o = b2
		goto F
	}
	goto R
H:
	ac = l0 + 32
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ad == 0 {
		goto S
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = eZ + 1
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(ae) < uint32(e0) {
		ag = ae
		b3 = ad
		goto T
	}
	af = ae
U:
	e1 = Fn11745(m, ac, af, 0)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ag = af
	b3 = e3
T:
	*(*uint8)(unsafe.Add(a, uint32(ag+b3+15))) = uint8(bL)
	e4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = ag
	goto I
S:
	af = 1
	goto U
J:
	ah = l0 + 48
	b4 = *(*int32)(unsafe.Add(a, _consts[56]))
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	e6 = m.G0
	F = e6 - 32
	m.G0 = F
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	e7 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b5+e7)+16)) = uint8(e8)
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	e9 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	c = Fn7987(m, b6+16, e9)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if c == 0 {
		goto V
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fg == 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	if fh != 35 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if q == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an != 0 {
		goto W
	}
	ap = q
X:
	fj = Fn11745(m, b, ap, 0)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)))
	fl = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cf = ap
	cg = ce
	ch = fl
Y:
	if q != 0 {
		goto Z
	}
aa:
	fm = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(fm)+12)) = cf
b:
	Fn7985(m, c)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
f:
	m.G0 = F + 32
	goto e
V:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if p == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != 0 {
		goto ab
	}
	al = p
ac:
	fc = Fn11745(m, b, al, 0)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	fe = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	b9 = al
	ca = b8
	cb = fe
ad:
	if p != 0 {
		goto ae
	}
af:
	ff = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(ff)+12)) = b9
	goto f
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = b7 + p
	fb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ak) < uint32(fb) {
		b9 = ak
		ca = aj
		cb = b7
		goto ad
	}
	al = ak
	goto ac
ae:
	cc = 16
	base.MemoryCopy(m, ca+cb+cc, ai+cc, p)
	goto af
p:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G == 0 {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if cj == 4 {
		goto ag
	}
	cr = G
	cs = cj
ah:
	if cs == 5 {
		goto ai
	}
aj:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if ay == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if r == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az != 0 {
		goto ak
	}
	aB = r
al:
	ft = Fn11745(m, b, aB, 0)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)))
	fv = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	cB = aB
	cC = cA
	cD = fv
am:
	if r != 0 {
		goto an
	}
ao:
	fw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(fw)+12)) = cB
	goto b
W:
	cd = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = cd + q
	fi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ao) < uint32(fi) {
		cf = ao
		cg = an
		ch = cd
		goto Y
	}
	ap = ao
	goto X
Z:
	ci = 16
	base.MemoryCopy(m, cg+ch+ci, am+ci, q)
	goto aa
g:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cF == 0 {
		goto h
	}
	if e5 != 0 {
		goto ap
	}
	aC = 25554932
aq:
	d = Fn11712(m, cF, 0)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cG == 0 {
		goto ar
	}
	aD = cG
as:
	aE = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(aE+(fA|aD)<<2)))
	if cH == -1 {
		goto at
	}
	aF = cH + aE
	cI = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if cI == d {
		aH = aF
		goto q
	}
	H = aF
	I = cI
au:
	fB = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if fB != aD {
		goto i
	}
	if I == 0 {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cJ != fC {
		goto i
	}
	fD = Fn28009(m, I+16, d+16, cJ)
	a = m.M
	if fD == 0 {
		aH = H
		goto q
	}
i:
	cK = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if cK == -1 {
		goto av
	}
	aG = cK + aE
	cL = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if cL != d {
		H = aG
		I = cL
		goto au
	}
	aH = aG
q:
	aI = aH
r:
	fE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cM = fE & 64
	if aI == 0 {
		goto aw
	}
	if cM != 0 {
		goto h
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)))
	cU = fM - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		goto h
	}
	Fn9443(m, d)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
h:
	fO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if fO != 0 {
		goto j
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if fP != 0 {
		goto j
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fQ != 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN == 0 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if t == 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if aO != 0 {
		goto ax
	}
	aQ = t
ay:
	fS = Fn11745(m, b, aQ, 0)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	fU = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	aR = aQ
	cX = cW
	cY = fU
az:
	if t != 0 {
		goto aA
	}
aB:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = aR
	c1 = aR
	c2 = c0
aC:
	aT = c1 + 1
	fW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aT) < uint32(fW) {
		J = aT
		c3 = c2
		goto aD
	}
	aU = aT
aE:
	fX = Fn11745(m, b, aU, 0)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)))
	J = aU
	c3 = fZ
aD:
	f0 = 47
	*(*uint8)(unsafe.Add(a, uint32(J+c3+15))) = uint8(f0)
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = J
	i = J + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(f1) <= uint32(i) {
		goto aF
	}
	c5 = c4
aG:
	f5 = 63
	*(*uint8)(unsafe.Add(a, uint32(i+c5+15))) = uint8(f5)
	c6 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = i
	aV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aV == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if K == 0 {
		goto b
	}
	aW = i + K
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(f6) <= uint32(aW) {
		goto aH
	}
	c8 = i
	c9 = c6
aI:
	if K != 0 {
		goto aJ
	}
aK:
	ga = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = aW
	goto b
ag:
	ck = G + 16
	cl = 8625734
	if ck == cl {
		goto aL
	}
	aq = ck
	ar = cl
	cm = 4
aM:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+uint32(_consts[57]))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(fo)+uint32(_consts[57]))))
	if cn == co {
		goto aN
	}
	at = cn - co
t:
	if at == 0 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	fp = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	cr = cq
	cs = fp
	goto ah
aL:
	at = 0
	goto t
aO:
	at = 0
	goto t
aN:
	as = 1
	cp = cm - as
	if cp != 0 {
		aq = aq + as
		ar = ar + as
		cm = cp
		goto aM
	}
	goto aO
ai:
	ct = cr + 16
	cu = 8522850
	if ct == cu {
		goto aP
	}
	au = ct
	av = cu
	cv = 5
aQ:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+uint32(_consts[57]))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+uint32(_consts[57]))))
	if cw == cx {
		goto aR
	}
	ax = cw - cx
u:
	if ax == 0 {
		goto g
	}
	goto aj
aP:
	ax = 0
	goto u
aS:
	ax = 0
	goto u
aR:
	aw = 1
	cy = cv - aw
	if cy != 0 {
		au = au + aw
		av = av + aw
		cv = cy
		goto aQ
	}
	goto aS
ak:
	cz = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = cz + r
	fs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aA) < uint32(fs) {
		cB = aA
		cC = az
		cD = cz
		goto am
	}
	aB = aA
	goto al
an:
	cE = 16
	base.MemoryCopy(m, cC+cD+cE, ay+cE, r)
	goto ao
ap:
	aC = 25554796
	goto aq
ar:
	fy = Fn11774(m, d)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = fz
	goto as
at:
	aI = 0
	goto r
av:
	aI = 0
	goto r
aw:
	if cM != 0 {
		goto v
	}
	fF = *(*int32)(unsafe.Add(a, uint32(d)))
	cN = fF - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto v
	}
	Fn9443(m, d)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if s == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if aK != 0 {
		goto aT
	}
	aM = s
aU:
	fI = Fn11745(m, b, aM, 0)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)))
	fK = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cQ = aM
	cR = cP
	cS = fK
aV:
	if s != 0 {
		goto aW
	}
aX:
	fL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(fL)+12)) = cQ
	goto b
aT:
	cO = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = cO + s
	fH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aL) < uint32(fH) {
		cQ = aL
		cR = aK
		cS = cO
		goto aV
	}
	aM = aL
	goto aU
aW:
	cT = 16
	base.MemoryCopy(m, cR+cS+cT, aJ+cT, s)
	goto aX
j:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX != 0 {
		goto aY
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+16)))
	if gl != 47 {
		goto w
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+17)))
	if gm != 47 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a2 == 0 {
		goto aZ
	}
	dm = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a3 = dm + 2
	gn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(a3) < uint32(gn) {
		do = a2
		dp = dm
		dq = a3
		goto a0
	}
	a4 = a3
a1:
	gp = Fn11745(m, b, a4, 0)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)))
	gr = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	do = dn
	dp = gr
	dq = a4
a0:
	gs = 12079
	*(*uint16)(unsafe.Add(a, uint32(do+dp)+16)) = uint16(gs)
	dr = dq
a2:
	gt = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(gt)+12)) = dr
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a5 != 0 {
		goto a3
	}
a4:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bc != 0 {
		goto a5
	}
a6:
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if gS != 0 {
		goto a7
	}
a8:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bn != 0 {
		goto a9
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	if bs == 0 {
		goto ba
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	d4 = ha
	d5 = bs
bb:
	bt = d4 + 1
	hb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(bt) < uint32(hb) {
		f = bt
		d6 = d5
		goto bc
	}
	bu = bt
bd:
	hc = Fn11745(m, b, bu, 0)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)))
	f = bu
	d6 = he
bc:
	hf = 63
	*(*uint8)(unsafe.Add(a, uint32(f+d6+15))) = uint8(hf)
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = f
	bv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bv != 0 {
		goto be
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bz == 0 {
		goto bf
	}
	Y = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	if Y == 0 {
		goto bg
	}
	Z = f + Y
	hs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(hs) <= uint32(Z) {
		goto bh
	}
	el = f
	em = w
bi:
	if Y == 0 {
		y = Z
		goto k
	}
	en = 16
	base.MemoryCopy(m, el+em+en, bz+en, Y)
	y = Z
k:
	eo = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(eo)+12)) = y
	z = y
	A = eo
c:
	hw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if hw == 0 {
		goto b
	}
	j = z + 1
	hx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(hx) <= uint32(j) {
		goto bj
	}
	ep = A
bk:
	hB = 35
	*(*uint8)(unsafe.Add(a, uint32(j+ep+15))) = uint8(hB)
	eq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(eq)+12)) = j
	er = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(er)+12))
	bB = bA + j
	hC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(hC) <= uint32(bB) {
		goto bl
	}
	et = j
	eu = eq
bm:
	if bA != 0 {
		goto bn
	}
bo:
	hG = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(hG)+12)) = bB
	goto b
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if aS == 0 {
		goto bp
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	c1 = fV
	c2 = aS
	goto aC
ax:
	cV = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = cV + t
	fR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aP) < uint32(fR) {
		aR = aP
		cX = aO
		cY = cV
		goto az
	}
	aQ = aP
	goto ay
aA:
	cZ = 16
	base.MemoryCopy(m, cX+cY+cZ, aN+cZ, t)
	goto aB
bp:
	aU = 1
	goto aE
aF:
	f2 = Fn11745(m, b, i, 0)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)))
	c5 = f4
	goto aG
aH:
	f7 = Fn11745(m, b, aW, 0)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)))
	f9 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	c8 = f9
	c9 = c7
	goto aI
aJ:
	da = 16
	base.MemoryCopy(m, c8+c9+da, aV+da, K)
	goto aK
aY:
	L = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if aY != 0 {
		goto bq
	}
	a0 = L
br:
	gc = Fn11745(m, b, a0, 0)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)))
	ge = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	N = a0
	dd = dc
	de = ge
bs:
	if L != 0 {
		goto bt
	}
bu:
	dg = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = N
	a1 = N + 3
	gf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(gf) <= uint32(a1) {
		goto bv
	}
	di = dg
	dj = N
bw:
	dk = dj + di
	gj = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	*(*uint8)(unsafe.Add(a, uint32(dk)+18)) = uint8(gj)
	gk = int32(*(*uint16)(unsafe.Add(a, _consts[59])))
	*(*uint16)(unsafe.Add(a, uint32(dk)+16)) = uint16(gk)
	dr = a1
	goto a2
bq:
	db = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = db + L
	gb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aZ) < uint32(gb) {
		N = aZ
		dd = aY
		de = db
		goto bs
	}
	a0 = aZ
	goto br
bt:
	df = 16
	base.MemoryCopy(m, dd+de+df, aX+df, L)
	goto bu
bv:
	gg = Fn11745(m, b, a1, 0)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)))
	gi = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	di = dh
	dj = gi
	goto bw
aZ:
	a4 = 2
	goto a1
a3:
	O = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a6 != 0 {
		goto bx
	}
	a8 = O
by:
	gv = Fn11745(m, b, a8, 0)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)))
	gx = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	u = a8
	du = dt
	dv = gx
bz:
	if O != 0 {
		goto bA
	}
bB:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = u
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba != 0 {
		goto bC
	}
	dE = u
	dF = a9
bD:
	Q = dE + 1
	gH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(gH) <= uint32(Q) {
		goto bE
	}
	dG = dF
bF:
	gL = 64
	*(*uint8)(unsafe.Add(a, uint32(Q+dG+15))) = uint8(gL)
	gM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(gM)+12)) = Q
	goto a4
bx:
	ds = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = ds + O
	gu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(a7) < uint32(gu) {
		u = a7
		du = a6
		dv = ds
		goto bz
	}
	a8 = a7
	goto by
bA:
	dw = 16
	base.MemoryCopy(m, du+dv+dw, a5+dw, O)
	goto bB
bC:
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	P = bb + u
	gy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(gy) <= uint32(P) {
		goto bG
	}
	dy = u
	dz = a9
bH:
	if bb != 0 {
		goto bI
	}
bJ:
	dB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = P
	v = P + 1
	gC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(gC) <= uint32(v) {
		goto bK
	}
	dC = dB
bL:
	gG = 58
	*(*uint8)(unsafe.Add(a, uint32(v+dC+15))) = uint8(gG)
	dD = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = v
	dE = v
	dF = dD
	goto bD
bG:
	gz = Fn11745(m, b, P, 0)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)))
	gB = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	dy = gB
	dz = dx
	goto bH
bI:
	dA = 16
	base.MemoryCopy(m, dy+dz+dA, ba+dA, bb)
	goto bJ
bK:
	gD = Fn11745(m, b, v, 0)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)))
	dC = gF
	goto bL
bE:
	gI = Fn11745(m, b, Q, 0)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)))
	dG = gK
	goto bF
a5:
	R = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd != 0 {
		goto bM
	}
	bf = R
bN:
	gO = Fn11745(m, b, bf, 0)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)))
	gQ = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	dJ = bf
	dK = dI
	dL = gQ
bO:
	if R != 0 {
		goto bP
	}
bQ:
	gR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(gR)+12)) = dJ
	goto a6
bM:
	dH = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	be = dH + R
	gN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(be) < uint32(gN) {
		dJ = be
		dK = bd
		dL = dH
		goto bO
	}
	bf = be
	goto bN
bP:
	dM = 16
	base.MemoryCopy(m, dK+dL+dM, bc+dM, R)
	goto bQ
a7:
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if bg == 0 {
		goto bR
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = gT + 1
	gU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(bh) < uint32(gU) {
		bj = bh
		dN = bg
		goto bS
	}
	bi = bh
bT:
	gV = Fn11745(m, b, bi, 0)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)))
	bj = bi
	dN = gX
bS:
	gY = 58
	*(*uint8)(unsafe.Add(a, uint32(bj+dN+15))) = uint8(gY)
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = bj
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+31)) = uint8(dO)
	S = gZ
	dP = dO
	bl = F
bU:
	dQ = 10
	dR = base.I32_div_u_s(S, dQ)
	g0 = S - dR*dQ | 48
	*(*uint8)(unsafe.Add(a, uint32(bl+30))) = uint8(g0)
	dS = 1
	dT = bl - dS
	T = dP + dS
	if 9 < uint32(S) {
		S = dR
		dP = T
		bl = dT
		goto bU
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bm = dU + T
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(g1) <= uint32(bm) {
		goto bV
	}
	dW = dU
	dX = bk
bW:
	if T != 0 {
		goto bX
	}
bY:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g5)+12)) = bm
	goto a8
bR:
	bi = 1
	goto bT
bV:
	g2 = Fn11745(m, b, bm, 0)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)))
	g4 = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	dW = g4
	dX = dV
	goto bW
bX:
	base.MemoryCopy(m, dW+dX+16, dT+31, T)
	goto bY
a9:
	U = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	if bo != 0 {
		goto bZ
	}
	bq = U
b0:
	g7 = Fn11745(m, b, bq, 0)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)))
	g9 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	br = bq
	d0 = dZ
	d1 = g9
b1:
	if U != 0 {
		goto b2
	}
b3:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = br
	d4 = br
	d5 = d3
	goto bb
bZ:
	dY = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = dY + U
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(bp) < uint32(g6) {
		br = bp
		d0 = bo
		d1 = dY
		goto b1
	}
	bq = bp
	goto b0
b2:
	d2 = 16
	base.MemoryCopy(m, d0+d1+d2, bn+d2, U)
	goto b3
ba:
	bu = 1
	goto bd
be:
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	x = bw + f
	hg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(hg) <= uint32(x) {
		goto b4
	}
	d8 = f
	d9 = w
b5:
	if bw != 0 {
		goto b6
	}
b7:
	eb = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(eb)+12)) = x
	bx = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	h = bx + x
	hk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(hk) <= uint32(h) {
		goto b8
	}
	ed = x
	ee = eb
b9:
	if bx != 0 {
		goto ca
	}
cb:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = h
	by = *(*int32)(unsafe.Add(a, uint32(ah)))
	if by == 0 {
		goto cc
	}
	W = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if W == 0 {
		goto cd
	}
	X = h + W
	ho = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ho) <= uint32(X) {
		goto ce
	}
	eh = h
	ei = V
cf:
	if W == 0 {
		y = X
		goto k
	}
	ej = 16
	base.MemoryCopy(m, eh+ei+ej, by+ej, W)
	y = X
	goto k
b4:
	hh = Fn11745(m, b, x, 0)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)))
	hj = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	d8 = hj
	d9 = d7
	goto b5
b6:
	ea = 16
	base.MemoryCopy(m, d8+d9+ea, bv+ea, bw)
	goto b7
b8:
	hl = Fn11745(m, b, h, 0)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)))
	hn = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	ed = hn
	ee = ec
	goto b9
ca:
	ef = 16
	base.MemoryCopy(m, ed+ee+ef, b4+ef, bx)
	goto cb
cc:
	z = h
	A = V
	goto c
cd:
	z = h
	A = V
	goto c
ce:
	hp = Fn11745(m, b, X, 0)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)))
	hr = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	eh = hr
	ei = eg
	goto cf
bf:
	z = f
	A = w
	goto c
bg:
	z = f
	A = w
	goto c
bh:
	ht = Fn11745(m, b, Z, 0)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)))
	hv = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	el = hv
	em = ek
	goto bi
bj:
	hy = Fn11745(m, b, j, 0)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)))
	ep = hA
	goto bk
bl:
	hD = Fn11745(m, b, bB, 0)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)))
	hF = *(*int32)(unsafe.Add(a, uint32(es)+12))
	et = hF
	eu = es
	goto bm
bn:
	ev = 16
	base.MemoryCopy(m, et+eu+ev, er+ev, bA)
	goto bo
K:
	ew = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = ew + B
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(bE) < uint32(hI) {
		ey = bD
		ez = bE
		eA = ew
		goto M
	}
	bF = bE
	goto L
N:
	eB = 16
	base.MemoryCopy(m, ey+eA+eB, bC+eB, B)
	goto O
P:
	bG = l0 + 32
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bH == 0 {
		goto cg
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = hN + 1
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(bI) < uint32(hO) {
		bK = bI
		eC = bH
		goto ch
	}
	bJ = bI
ci:
	hP = Fn11745(m, bG, bJ, 0)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bG)))
	bK = bJ
	eC = hR
ch:
	*(*uint8)(unsafe.Add(a, uint32(bK+eC+15))) = uint8(bL)
	hS = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(hS)+12)) = bK
	goto Q
cg:
	bJ = 1
	goto ci
}
func Fn9562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, cx, n, aP, x, y, t, I, aQ, ak, al, am, an, ao, aR, ap int32
	var aS, aT, cy, aU, aV, cz, cA, aW, J, C, cB, aX, S, D, cC, aY int32
	var aZ, aq, a0, cD, a1, cE, a2, cF, cG, cH, T, U, ar, K, a3, cI int32
	var as, cJ, V, W, a4, a5, a6, at, e, cK, X, a7, s, cL, cM, b int32
	var a8, k, c, a9, E, z, F, L, cN, au, ba, Y, bb, N, O, Z int32
	var cO, P, cP, cQ, cR, cS, cT, g, l, p, d, bc, cU, bd, cV, cW int32
	var cX, be, cY, bf, cZ, bg, c0, c1, bh, bi, bj, bk, c2, bl, c3, bm int32
	var c4, bn, bo, c5, bp, aa, bq, c6, br, c7, bs, bt, bu, bv, bw, bx int32
	var av, c8, aw, ax, c9, da, by, bz, db, bA, bB, dc, bC, ay, dd, bD int32
	var de, df, bE, dg, bF, bG, bH, bI, bJ, az, bK, aA, bL, aB, dh, ab int32
	var Q, bM, di, dj, dk, dl, dm, dn, do, bN, bO, bP, bQ, bR, bS, bT int32
	var u, dp, dq, ac, dr, bU, ds, aC, aD, bV, bW, bX, ad, bY, ae, bZ int32
	var dt, af, du, b0, aE, v, dv, dw, dx, b1, b2, dy, b3, b4, dz, dA int32
	var dB, b5, q, b6, dC, dD, b7, dE, A, dF, dG, b8, dH, aF, aG, b9 int32
	var ca, cb, ag, cc, ah, cd, dI, ce, cf, G, dJ, aH, aI, cg, ai, ch int32
	var dK, ci, aJ, cj, dL, dM, dN, dO, H, dP, R, dQ, dR, ck, dS, dT int32
	var aj, dU, cl, dV, aK, dW, dX, cm, cn, dY, co, dZ, d0, d1, d2, d3 int32
	var cp, cq, d4, d5, cr, cs, o, d6, w, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, aL, ek, aM, ct, cu, aN, el, cv, em, f int32
	var h, i, j, en, r int32
	var aO, eo float64
	var ep, cw int64
	_, _ = dC, d4
	B = 0
	cx = m.G0
	n = cx - 80
	m.G0 = n
	aP = *(*int32)(unsafe.Add(a, _consts[60]))
	y = l1
	I = B
	ak = B
	am = B
	ao = B
	ap = B
	x = y
	t = I
	aQ = ak
	al = am
	an = ao
	aR = ap
h:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch aS {
	case 0:
		goto G
	default:
	case 33, 47:
		aW = t
		goto n
	case 42, 43:
		goto H
	case 65, 67, 70, 72, 76, 79, 80, 83, 90, 97, 98, 100, 102, 104, 108, 110, 111, 112, 114, 115, 122:
		goto I
	case 124:
		goto J
	}
	Fn9563(m, 8517094)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = n + 80
	return r
K:
	Fn9563(m, 8899236)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	J = -1
	if aR&1 != 0 {
		goto M
	}
	C = t
N:
	cB = base.B2i32(uint32(l0) < uint32(C))
	aX = al & 1
	if aX != 0 {
		goto O
	}
	S = t
P:
	if base.B2i32(cB == 0)&base.B2i32(uint32(l0) <= uint32(S)) == 0 {
		goto Q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	if uint32(l0) <= uint32(cG) {
		goto R
	}
	Fn9563(m, 8754467)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	goto L
n:
	y = x + 1
	I = aW
	x = y
	t = I
	goto h
I:
	aW = t + 1
	goto n
H:
	if al&1 != 0 {
		goto K
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+27)))
	if cy&8 == 0 {
		goto S
	}
	Fn9536(m)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	r = -1
	goto e
J:
	aT = 1
	y = x + aT
	ak = t
	ap = aT
	x = y
	aQ = ak
	aR = ap
	goto h
S:
	aU = 1
	aV = t + base.B2i32(aS == 43)
	y = x + aU
	I = aV
	am = aU
	ao = aV
	x = y
	t = I
	al = am
	an = ao
	goto h
b:
	return 0
M:
	C = aQ
	goto N
O:
	S = -1
	goto P
Q:
	if l3&2 != 0 {
		r = J
		goto e
	}
	D = Fn10026(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n+16))) = l0
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	if uint32(l0) < uint32(C) {
		goto T
	}
	aY = 8438641
U:
	if C == S {
		goto V
	}
	aZ = aY
W:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aZ
	if uint32(l0) < uint32(C) {
		goto X
	}
	aq = S
Y:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aq
	if aq == 1 {
		goto Z
	}
	a0 = 8580701
aa:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a0
	Fn11881(m, 8682930, n)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if a1&64 != 0 {
		r = J
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(D)))
	a2 = cE - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		r = J
		goto e
	}
	if a1&128 != 0 {
		goto ab
	}
	Fn9443(m, D)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	r = J
	goto e
T:
	aY = 8446306
	goto U
V:
	aZ = 8401197
	goto W
X:
	aq = C
	goto Y
Z:
	a0 = 9357320
	goto aa
ab:
	Fn28045(m, D)
	a = m.M
	r = J
	goto e
ac:
	if aX != 0 {
		goto ad
	}
	T = an
ae:
	U = l0
	ar = l1
	K = 0
	a3 = B
af:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	as = ar + base.B2i32(cI == 124)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cJ&254 == 42 {
		goto ag
	}
	at = as
	e = a3
ah:
	cK = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	a7 = cK + K<<4
	s = a7 + 48
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(a7+56))))
	if cL == 10 {
		goto ai
	}
	b = s
aj:
	a8 = 1
	k = U - a8
	c = K + a8
	a9 = 0
	E = at
	z = s
	F = a9
	L = a9
g:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	au = E + 1
	switch cN - 33 {
	case 0:
		goto ak
	default:
		g = au
		l = F
	case 14:
		N = au
		O = F
		goto o
	}
al:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 4
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	switch X - 66 {
	case 0, 2, 3, 5, 7, 8, 9, 10, 11, 12, 15, 16, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 33, 35, 37, 39, 40, 41, 43, 47, 50, 51, 52, 53, 54, 55:
		goto p
	case 1:
		goto am
	case 4, 36:
		goto an
	case 6, 38:
		goto ao
	case 13:
		goto ap
	case 14:
		goto aq
	case 17:
		goto ar
	default:
	case 32:
		goto as
	case 34:
		goto at
	case 42:
		goto au
	case 44:
		goto av
	case 45:
		goto aw
	case 46:
		goto ax
	case 48:
		goto ay
	case 49:
		goto az
	case 56:
		goto aA
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if az == 7 {
		aA = b
		goto q
	}
	if base.B2i32(X == 65)&base.B2i32(az == 8) != 0 {
		aA = b
		goto q
	}
	bK = 1
	if (l^-1|base.B2i32(az != bK))&bK != 0 {
		goto aB
	}
	aA = 0
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	f = k
	h = g
	i = c
	j = e
a:
	if f != 0 {
		U = f
		ar = h
		K = i
		a3 = j
		goto af
	}
	r = 0
	goto e
R:
	if l0 != 0 {
		goto ac
	}
	r = 0
	goto e
ad:
	T = t - an
	goto ae
aC:
	cv = U - T
	*(*int32)(unsafe.Add(a, uint32(a5))) = cv
	em = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(W))) = em + K<<4 + 48
	f = T
	h = a4
	i = cv + K
	j = W
	goto a
ag:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = V + 4
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = V + 8
	a4 = as + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if U != T {
		goto aC
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	*(*int32)(unsafe.Add(a, uint32(W))) = a6
	at = a4
	e = W
	goto ah
ai:
	cM = *(*int32)(unsafe.Add(a, uint32(s)))
	b = cM + 8
	goto aj
aD:
	g = Y
	l = 1
	goto al
o:
	Z = 1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cO != 7 {
		E = N
		z = b
		F = O
		L = Z
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	cP = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(cP) < 2 {
		E = N
		z = b
		F = O
		L = Z
		goto g
	}
	cQ = Fn11286(m, P)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = cQ
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if cS&64 != 0 {
		E = N
		z = b
		F = O
		L = Z
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = cT - 1
	E = N
	z = b
	F = O
	L = Z
	goto g
ak:
	ba = au
aE:
	Y = ba + 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bb == 33 {
		ba = Y
		goto aE
	}
	if bb != 47 {
		goto aD
	}
	N = Y
	O = 1
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 16
	el = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(bj))) = el
	f = k
	h = g
	i = c
	j = e
	goto a
s:
	ct = 0
	if l&base.B2i32(aM == ct) == ct {
		aN = aM
		goto r
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	*(*int32)(unsafe.Add(a, uint32(bj))) = cu
	f = k
	h = g
	i = c
	j = e
	goto a
f:
	aL = -1
	if e == 0 {
		r = aL
		goto e
	}
	ek = *(*int32)(unsafe.Add(a, uint32(e)))
	if ek == 0 {
		r = aL
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	r = aL
	goto e
aF:
	if 4294967293 < uint32(o-20) {
		goto f
	}
	if w == 0 {
		goto f
	}
	Fn9443(m, w)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto b
	}
	goto f
t:
	Fn9535(m, c, o, s)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto b
	}
	goto f
aG:
	Fn9533(m, c, w, s)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto b
	}
	goto t
p:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d6 = *(*int32)(unsafe.Add(a, _consts[31]))
	if d6 != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if l3&2 != 0 {
		goto aF
	}
	if w == 0 {
		goto t
	}
	switch o - 13 {
	case 0:
		goto aH
	case 1, 2, 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto p
	case 5:
		goto aG
	case 6:
		goto aI
	case 17, 18:
		goto aJ
	default:
	}
	Fn9531(m, c, w)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	Fn9535(m, c, o, s)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto b
	}
	goto f
u:
	if l&1 != 0 {
		goto aK
	}
	cs = 16
aL:
	o = cs
	goto c
v:
	d2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = d3
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = d2
	cp = l & 1
	if cp != 0 {
		goto aM
	}
	cq = 9357320
aN:
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = cq
	d4 = Fn11852(m, n+76, 0, 8684639, n - -64)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if cp != 0 {
		goto aO
	}
	cr = 30
aP:
	o = cr
	goto c
aQ:
	d1 = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(d1)
	f = k
	h = g
	i = c
	j = e
	goto a
w:
	dZ = Fn9553(m, b, d, c)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto b
	}
	if dZ != 0 {
		f = k
		h = g
		i = c
		j = e
		goto a
	}
	o = l & 1
	goto c
aR:
	cn = Fn9547(m, b, c)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		f = k
		h = g
		i = c
		j = e
		goto a
	}
	if l&1 != 0 {
		goto aS
	}
	co = 4
aT:
	o = co
	goto c
aU:
	dW = Fn9557(m, b, d, c)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto b
	}
	if dW != 0 {
		f = k
		h = g
		i = c
		j = e
		goto a
	}
	if l&1 != 0 {
		goto aV
	}
	cm = 22
aW:
	o = cm
	goto c
aA:
	if l&1 == 0 {
		aK = z
		goto x
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if dV != 1 {
		aK = z
		goto x
	}
	aK = 0
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	f = k
	h = g
	i = c
	j = e
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 8
	G = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if l&1 == 0 {
		goto y
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dJ != 1 {
		goto y
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = aH
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	*(*int32)(unsafe.Add(a, uint32(n+76))) = aH
	f = k
	h = g
	i = c
	j = e
	goto a
am:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if base.B2i32(aE == 1)&l != 0 {
		goto aX
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE == 6 {
		goto z
	}
	if aE == 8 {
		goto aY
	}
aZ:
	dx = *(*int32)(unsafe.Add(a, _consts[31]))
	if dx == 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if l&1 != 0 {
		goto a2
	}
	b7 = 30
a3:
	o = b7
	goto c
ap:
	bT = 8
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + bT
	u = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dp == bT {
		goto a4
	}
a5:
	if l&1 == 0 {
		goto A
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dt != 1 {
		goto A
	}
	af = 0
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	f = k
	h = g
	i = c
	j = e
	goto a
aw:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bP != 8 {
		goto a6
	}
	bR = b
a7:
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	f = k
	h = g
	i = c
	j = e
	goto a
ao:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aB == 7 {
		goto a8
	}
	if X != 72 {
		goto B
	}
	if aB != 8 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if L&1 == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if Q == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(bM) < 2 {
		goto j
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if di&64 == 0 {
		goto a9
	}
ba:
	dj = Fn11286(m, Q)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = dj
j:
	dl = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+56))
	dn = m.T0[dm].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dn
	f = k
	h = g
	i = c
	j = e
	goto a
ay:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bG != 9 {
		goto bb
	}
	bI = b
bc:
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	f = k
	h = g
	i = c
	j = e
	goto a
as:
	if l&1 != 0 {
		goto bd
	}
	bC = 0
be:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ay == 3 {
		goto aQ
	}
	if ay == 2 {
		goto bf
	}
	bD = 1
	if (l^-1|base.B2i32(ay != bD))&bD == 0 {
		goto bg
	}
	bE = Fn9550(m, b, c)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto b
	}
	if bE != 2 {
		goto bh
	}
	if l&1 != 0 {
		goto bi
	}
	bF = 2
bj:
	o = bF
	goto c
ar:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bz == 6 {
		goto bk
	}
	bA = 1
	if (l^-1|base.B2i32(bz != bA))&bA != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	f = k
	h = g
	i = c
	j = e
	goto a
aq:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bw != 6 {
		goto bl
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw == 0 {
		f = k
		h = g
		i = c
		j = e
		goto a
	}
	ax = aw
bm:
	c9 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	da = Fn28022(m, ax+16)
	a = m.M
	if c9 == da {
		f = k
		h = g
		i = c
		j = e
		goto a
	}
bn:
	if l&1 != 0 {
		goto bo
	}
	by = 16
bp:
	o = by
	goto c
ax:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 8
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bn != 6 {
		goto bq
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if bp == 0 {
		goto C
	}
	aa = bp
br:
	bq = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	c6 = Fn28022(m, aa+16)
	a = m.M
	if bq != c6 {
		goto u
	}
	bs = aa
	bt = bq
bs:
	bu = bt
	bv = bs + 16
bt:
	*(*int32)(unsafe.Add(a, uint32(c4))) = bu
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	f = k
	h = g
	i = c
	j = e
	goto a
az:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 8
	bj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bk == 6 {
		goto bu
	}
	if l&base.B2i32(bk == 1) != 0 {
		aM = 0
		goto s
	}
	bl = Fn9547(m, b, c)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	if bl != 0 {
		aN = bl
		goto r
	}
	if l&1 != 0 {
		goto bv
	}
	bm = 4
bw:
	o = bm
	goto c
av:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bh&254 == 4 {
		goto bx
	}
	bi = 1
	if (l^-1|base.B2i32(bh != bi))&bi != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	f = k
	h = g
	i = c
	j = e
	goto a
at:
	if l&1 != 0 {
		goto by
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cZ == 5 {
		goto D
	}
	bg = 20
bz:
	aO = Fn9556(m, b, c)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(d))) = aO
	if base.F64_eq(aO, aO) != 0 {
		f = k
		h = g
		i = c
		j = e
		goto a
	}
	o = bg
	goto c
au:
	if l&1 != 0 {
		goto bA
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cW != 4 {
		goto w
	}
bB:
	cX = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cX
	f = k
	h = g
	i = c
	j = e
	goto a
bA:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 8
	bc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(cU)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bd == 4 {
		goto bB
	}
	if bd != 1 {
		goto w
	}
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(cV)
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	f = k
	h = g
	i = c
	j = e
	goto a
bC:
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(c1)
	*(*float64)(unsafe.Add(a, uint32(d))) = float64(0)
	f = k
	h = g
	i = c
	j = e
	goto a
D:
	eo = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d))) = eo
	f = k
	h = g
	i = c
	j = e
	goto a
by:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 8
	be = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(cY)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bf == 5 {
		goto D
	}
	if bf == 1 {
		goto bC
	}
	bg = 21
	goto bz
bx:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	f = k
	h = g
	i = c
	j = e
	goto a
bu:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = c2
	goto s
bv:
	bm = 5
	goto bw
C:
	br = 0
	if l&1 != 0 {
		bu = br
		bv = br
		goto bt
	}
	c7 = *(*int32)(unsafe.Add(a, 12))
	bs = 0
	bt = c7
	goto bs
bq:
	if l&base.B2i32(bn == 1) != 0 {
		goto C
	}
	bo = Fn9547(m, b, c)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	if bo != 0 {
		aa = bo
		goto br
	}
	goto u
bl:
	bx = 1
	if (l^-1|base.B2i32(bw != bx))&bx == 0 {
		goto bD
	}
	av = Fn9547(m, b, c)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		ax = av
		goto bm
	}
	goto bn
bD:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	f = k
	h = g
	i = c
	j = e
	goto a
bo:
	by = 17
	goto bp
bk:
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	f = k
	h = g
	i = c
	j = e
	goto a
bd:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 8
	bB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(dc)
	bC = bB
	goto be
bf:
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dd)
	f = k
	h = g
	i = c
	j = e
	goto a
bg:
	de = 1
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(de)
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(df)
	f = k
	h = g
	i = c
	j = e
	goto a
bh:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(base.B2i32(bE != 0))
	f = k
	h = g
	i = c
	j = e
	goto a
bi:
	bF = 3
	goto bj
bE:
	if l&1 != 0 {
		goto bF
	}
	bJ = 14
bG:
	o = bJ
	goto c
bb:
	bH = 1
	if (l^-1|base.B2i32(bG != bH))&bH != 0 {
		goto bE
	}
	bI = 0
	goto bc
bF:
	bJ = 15
	goto bG
aB:
	if l&1 != 0 {
		goto bH
	}
	bL = 6
bI:
	o = bL
	goto c
bH:
	bL = 7
	goto bI
a8:
	dh = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	f = k
	h = g
	i = c
	j = e
	goto a
B:
	bN = 1
	if (l^-1|base.B2i32(aB != bN))&bN == 0 {
		goto bJ
	}
	if l&1 != 0 {
		goto bK
	}
	bO = 6
bL:
	o = bO
	goto c
a9:
	*(*int32)(unsafe.Add(a, uint32(Q))) = bM - 1
	goto ba
bJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	f = k
	h = g
	i = c
	j = e
	goto a
bK:
	bO = 7
	goto bL
bM:
	if l&1 != 0 {
		goto bN
	}
	bS = 18
bO:
	o = bS
	goto c
a6:
	bQ = 1
	if (l^-1|base.B2i32(bP != bQ))&bQ != 0 {
		goto bM
	}
	bR = 0
	goto a7
bN:
	bS = 19
	goto bO
A:
	if u != 0 {
		goto bP
	}
bQ:
	if l&1 != 0 {
		goto bR
	}
	b0 = 18
bS:
	o = b0
	goto c
a4:
	if u == 0 {
		af = b
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(dq)+16))
	if ac == u {
		af = b
		goto i
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if dr&1 != 0 {
		goto bT
	}
	bX = ac
bU:
	ad = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	bY = base.B2i32(ad == u)
	if ad == u {
		ae = bY
		goto k
	}
	if ad != 0 {
		bX = ad
		goto bU
	}
	ae = bY
k:
	bZ = ae
bV:
	if bZ != 0 {
		af = b
		goto i
	}
	goto a5
bT:
	bU = *(*int32)(unsafe.Add(a, uint32(ac)+272))
	if bU == 0 {
		goto bW
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ac)+288))
	aC = ds
	aD = bU - 1
bX:
	bV = *(*int32)(unsafe.Add(a, uint32(aC)))
	bW = base.B2i32(bV == u)
	if bV == u {
		ae = bW
		goto k
	}
	if aD != 0 {
		aC = aC + 4
		aD = aD - 1
		goto bX
	}
	ae = bW
	goto k
bW:
	bZ = 0
	goto bV
bP:
	du = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = du + 16
	goto bQ
bR:
	b0 = 19
	goto bS
aX:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	f = k
	h = g
	i = c
	j = e
	goto a
z:
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	A = Fn10044(m, dE)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if v != 0 {
		goto bY
	}
	ce = A
bZ:
	if ce != 0 {
		f = k
		h = g
		i = c
		j = e
		goto a
	}
	if l&1 != 0 {
		goto b0
	}
	cf = 30
b1:
	o = cf
	goto c
aY:
	dv = Fn9547(m, b, c)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	if dv != 0 {
		goto z
	}
	goto aZ
a0:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if b1 == 10 {
		goto b2
	}
	b3 = b
	b4 = b1
b3:
	switch b4&255 - 2 {
	case 0:
		goto b4
	case 1:
		goto b5
	case 2:
		goto b6
	case 3:
		goto b7
	case 4:
		goto b8
	case 5:
		goto b9
	case 6:
		goto ca
	case 7:
		goto cb
	case 8, 9, 13, 15:
		goto cc
	case 10:
		goto cd
	case 11:
		goto ce
	case 12:
		goto cf
	case 14:
		goto cg
	case 16:
		goto ch
	case 17:
		goto ci
	default:
		b5 = 8710982
	}
cj:
	q = b5
d:
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = q
	if l&1 != 0 {
		goto ck
	}
	b6 = 9357320
cl:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = b6
	dC = Fn11852(m, n+76, 0, 8680206, n+48)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto b
	}
	goto a1
ch:
	b5 = 8705109
	goto cj
b5:
	q = 8780740
	goto d
b4:
	q = 8800673
	goto d
cc:
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	q = 8493992
	goto d
cg:
	q = 8896023
	goto d
cf:
	q = 8891287
	goto d
b9:
	q = 8414685
	goto d
ce:
	q = 8839066
	goto d
cd:
	q = 8839331
	goto d
cb:
	q = 8869551
	goto d
b8:
	q = 8758555
	goto d
b7:
	q = 8494133
	goto d
b6:
	q = 8459864
	goto d
ca:
	dz = *(*int32)(unsafe.Add(a, uint32(b3)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	q = dB + 16
	goto d
b2:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+16)))
	b3 = b2 + 8
	b4 = dy
	goto b3
ck:
	b6 = 8710869
	goto cl
a2:
	b7 = 31
	goto a3
bY:
	if A == 0 {
		goto v
	}
	if A == v {
		f = k
		h = g
		i = c
		j = e
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if dG&1 != 0 {
		goto cm
	}
	cb = A
cn:
	ag = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	cc = base.B2i32(ag == v)
	if ag == v {
		ah = cc
		goto l
	}
	if ag != 0 {
		cb = ag
		goto cn
	}
	ah = cc
l:
	cd = ah
co:
	if cd == 0 {
		goto v
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	ce = dI
	goto bZ
cm:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+272))
	if b8 == 0 {
		goto cp
	}
	dH = *(*int32)(unsafe.Add(a, uint32(A)+288))
	aF = dH
	aG = b8 - 1
cq:
	b9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	ca = base.B2i32(b9 == v)
	if b9 == v {
		ah = ca
		goto l
	}
	if aG != 0 {
		aF = aF + 4
		aG = aG - 1
		goto cq
	}
	ah = ca
	goto l
cp:
	cd = 0
	goto co
b0:
	cf = 31
	goto b1
y:
	aI = 0
	cg = *(*int32)(unsafe.Add(a, _consts[60]))
	if cg == aI {
		aJ = aI
		goto E
	}
	ai = cg
cr:
	ch = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if ch == 0 {
		goto F
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if dK == 1 {
		goto F
	}
	aJ = ai
E:
	cj = 0
	dL = Fn9564(m, b, cj, aJ, cj, G, n+76)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
	if dL != 0 {
		goto cs
	}
	if l&1 != 0 {
		goto ct
	}
	cl = 12
cu:
	o = cl
	goto c
cv:
	aJ = aI
	goto E
F:
	ci = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	if ci != 0 {
		ai = ci
		goto cr
	}
	goto cv
cs:
	*(*int32)(unsafe.Add(a, uint32(d))) = 48
	dN = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dN
	ep = *(*int64)(unsafe.Add(a, uint32(b)))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dO
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ep
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cw
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cw
	if X != 102 {
		f = k
		h = g
		i = c
		j = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		f = k
		h = g
		i = c
		j = e
		goto a
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(H)+6)))
	if dP&4 == 0 {
		f = k
		h = g
		i = c
		j = e
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if R == 0 {
		aj = H
		goto m
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if dQ&64 != 0 {
		aj = H
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(R)))
	ck = dR - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = ck
	if ck != 0 {
		aj = H
		goto m
	}
	Fn9443(m, R)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(G)))
	aj = dT
m:
	Fn11577(m, aj)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	f = k
	h = g
	i = c
	j = e
	goto a
ct:
	cl = 13
	goto cu
aV:
	cm = 23
	goto aW
aS:
	co = 5
	goto aT
aM:
	cq = 8710869
	goto aN
aO:
	cr = 31
	goto aP
aK:
	cs = 17
	goto aL
aJ:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = w
	Fn9537(m, c, 8580673, n+32)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n)+76))
	Fn9443(m, ee)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	Fn9535(m, c, o, s)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto b
	}
	goto f
aH:
	Fn9532(m, c, w)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	Fn9535(m, c, o, s)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto b
	}
	goto f
aI:
	Fn9534(m, c, w, s)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto b
	}
	Fn9535(m, c, o, s)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn12642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, dn, b, do, dp, as, bd, v, dq, dr, g, ds, i, dt, du, be int32
	var R, dv, dw, dx, bf, S, dy, dz, bg, dA, at, bh, dB, bi, w, au int32
	var bj, dC, dD, dE, dF, dG, bk, bl, bm, T, bn, bo, bp, dH, bq, br int32
	var bs, av, q, bt, dI, dJ, aw, bu, U, dK, dL, bv, x, y, dM, n int32
	var bw, bx, j, dN, by, bz, C, dO, ax, ay, az, bA, dP, bB, D, V int32
	var dQ, aA, aB, aC, bC, dR, bD, E, dS, r, dT, dU, bE, F, dV, dW int32
	var dX, bF, G, dY, aD, aE, aF, bG, dZ, bH, H, W, d0, aG, aH, aI int32
	var bI, d1, bJ, I, d2, z, d3, d4, bK, bL, X, d5, d6, s, bM, d7 int32
	var d8, d9, bN, Y, ea, bO, aJ, eb, bP, Z, ec, ed, bQ, J, bR, aa int32
	var ee, c, K, aK, ef, bS, eg, eh, bT, bU, bV, ei, ej, aL, ek, A int32
	var el, e, L, bW, bX, em, en, eo, ep, bY, bZ, eq, b0, aM, er, b1 int32
	var b2, b3, b4, es, N, et, eu, ev, ew, b5, ex, ey, ez, aN, eA, eB int32
	var eC, eD, eE, eF, eG, o, eH, eI, eJ, b6, eK, eL, eM, b7, b8, ab int32
	var b9, ca, cb, eN, cc, cd, ce, cf, ac, eO, eP, eQ, eR, cg, eS, eT int32
	var eU, eV, eW, ch, aO, ad, aP, eX, eY, eZ, e0, f, B, aQ, e1, e2 int32
	var e3, e4, ci, cj, ck, cl, ae, cm, aR, cn, co, cp, cq, aS, e5, cr int32
	var e6, cs, e7, e8, ct, cu, af, e9, fa, fb, fc, cv, cw, fd, fe, ff int32
	var cx, fg, cy, aT, fh, cz, cA, cB, fi, cC, fj, fk, fl, fm, cD, cE int32
	var fn, cF, cG, fo, cH, cI, cJ, fp, fq, ag, cK, cL, fr, fs, ah, cM int32
	var ft, fu, fv, fw, fx, cN, fy, fz, fA, t, cO, k, cP, cQ, d, p int32
	var fB, cR, aU, cS, aV, aW, cT, fC, cU, ai, fD, aj, cV, aX, aY, cW int32
	var fE, cX, ak, cY, aZ, a0, a1, a2, a3, cZ, fF, c0, O, c1, a4, fG int32
	var c2, al, am, a5, a6, a7, a8, c3, fH, c4, P, an, c5, c6, c7, a9 int32
	var ba, bb, c8, fI, c9, Q, ao, da, ap, aq, bc, ar, fJ, fK, db, fL int32
	var fM, dc, dd, de, df, fN, fO, dg, dh, di, dj, dk, fP, fQ, dl, l int32
	var dm, h int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dq, dv, dy, dK, dT, d3, d5, ec, fa, fe, fp, fr, fJ, fL
	u = 0
	dn = m.G0
	b = dn - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = u
	if l1 == u {
		h = u
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if do == 0 {
		goto T
	}
	if l2 == 0 {
		h = u
		goto b
	}
U:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(as) <= 20 {
		goto V
	}
W:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	dq = Fn12600(m, l0, l2, 1, 2, v, v, v, v, 9321663, b)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	h = v
b:
	m.G0 = b + 256
	return h
T:
	if l2 == 0 {
		h = u
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if dp != 0 {
		goto U
	}
	h = u
	goto b
X:
	g = Fn12639(m, l0, l1, l2, b+252)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if g == 0 {
		h = 0
		goto b
	}
	i = 1
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if dt != 0 {
		k = i
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+36))
	switch du {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		k = i
	case 3:
		goto aa
	case 4:
		goto ab
	}
d:
	cP = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if cP == 0 {
		h = k
		goto b
	}
	cQ = l2 + 48
	d = cP
	p = k
ac:
	fB = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if fB != 2 {
		l = p
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if cR != 0 {
		goto ad
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cS = 8527647
	if aU == cS {
		goto ae
	}
	if aU == 0 {
		goto af
	}
	aV = aU
	aW = cS
ag:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if cT != fC {
		goto ah
	}
	cU = 1
	if cT != 0 {
		aV = aV + cU
		aW = aW + cU
		goto ag
	}
	ai = 1
v:
	if ai != 0 {
		goto ai
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aj = fD
aj:
	cV = 8527647
	if aj == cV {
		goto ak
	}
	if aj == 0 {
		goto al
	}
	aX = aj
	aY = cV
am:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if cW != fE {
		goto an
	}
	cX = 1
	if cW != 0 {
		aX = aX + cX
		aY = aY + cX
		goto am
	}
	ak = 1
w:
	if ak == 0 {
		goto ao
	}
	cY = cQ
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if aZ == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if a0 == a1 {
		goto aq
	}
	if a0 == 0 {
		goto ar
	}
	if a1 == 0 {
		goto as
	}
	a2 = a0
	a3 = a1
at:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if cZ != fF {
		goto au
	}
	c0 = 1
	if cZ != 0 {
		a2 = a2 + c0
		a3 = a3 + c0
		goto at
	}
	O = 1
m:
	if O == 0 {
		cY = aZ
		goto ap
	}
	l = p
e:
	dm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if dm != 0 {
		d = dm
		p = l
		goto ac
	}
	h = l
	goto b
V:
	bd = 1
	if bd<<(uint(as)%32)&1573304 != 0 {
		h = bd
		goto b
	}
	if as == 1 {
		goto X
	}
	goto W
a:
	return 0
ab:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if d8 != 1 {
		J = i
		goto n
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if d9 != 1 {
		J = i
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bN == 0 {
		J = i
		goto n
	}
	Y = bN
av:
	ea = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if ea != 3 {
		goto C
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	if bO == 0 {
		goto C
	}
	aJ = bO
aw:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	switch eb {
	case 0:
		goto ax
	default:
	case 9, 10, 13, 32:
		goto ay
	}
C:
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if bQ != 0 {
		Y = bQ
		goto av
	}
	J = i
n:
	bR = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ee = m.G0
	c = ee - 10048
	m.G0 = c
	K = -1
	if l0 == bR {
		t = K
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if bS == 0 {
		goto az
	}
	bU = bS
	bV = 1
aA:
	ei = Fn12858(m, bU)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei == 0 {
		t = K
		goto g
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	ek = *(*int32)(unsafe.Add(a, uint32(g)+52))
	A = Fn12841(m, ek, aL, aL)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if A != 0 {
		goto aB
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if fv&2 != 0 {
		goto aC
	}
	cN = 0
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, cN, fy, fz, 23, cN)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	t = K
g:
	m.G0 = c + 10048
	if 0 < t {
		goto aD
	}
	cO = bR
aE:
	k = cO
	goto d
aa:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if bg == 0 {
		goto D
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dA != 1 {
		goto D
	}
	at = 0
	if l0 == at {
		aw = at
		goto E
	}
	bh = 1
	dB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dB != bh {
		aw = at
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bi == 0 {
		q = bh
		goto h
	}
	w = bi
aF:
	au = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if 8 < uint32(au) {
		goto aG
	}
	if int32(1)<<(uint(au)%32)&408 != 0 {
		goto x
	}
	if au != 5 {
		goto aH
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bj == 0 {
		goto x
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if dC == 0 {
		goto x
	}
	dD = Fn12643(m, l0, w)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD < 0 {
		q = 0
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	av = dG
aI:
	if av != 0 {
		w = av
		goto aF
	}
	q = 1
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bt != 0 {
		goto aJ
	}
aK:
	aw = q
E:
	if aw != 0 {
		k = i
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
	U = 0
	dK = Fn12600(m, l0, l2, 529, 2, bu, U, U, U, 9309014, b+176)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	k = U
	goto d
Z:
	dx = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if dx == 0 {
		k = i
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	S = 0
	dy = Fn12600(m, l0, l2, 528, 2, bf, S, S, S, 9305196, b+96)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	k = S
	goto d
Y:
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	R = 0
	dv = Fn12600(m, l0, l2, 534, 2, be, R, R, R, 9311002, b+80)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	h = R
	goto b
D:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bv == 0 {
		k = i
		goto d
	}
	x = bv
	y = i
aL:
	dM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if dM != 1 {
		s = y
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if bw == 0 {
		goto F
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if bx == 0 {
		goto F
	}
	j = Fn12464(m, n, bx, b+192, 50)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if j == 0 {
		goto aM
	}
	by = 1
	bz = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if bz == 0 {
		F = by
		goto o
	}
	C = bz
aN:
	dO = *(*int32)(unsafe.Add(a, uint32(C)))
	switch dO - 2 {
	case 0:
		goto aO
	default:
	case 2:
		goto aP
	}
G:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = r
	dT = Fn12600(m, l0, r, 519, 2, r, r, r, r, 9324543, b+160)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	F = r
o:
	if j == b+192 {
		goto H
	}
	dV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if j == dV {
		goto H
	}
	dW = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[dW].(func(*base.Module, int32))(m, j)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
H:
	if F == 0 {
		s = y
		goto j
	}
F:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if bF != 0 {
		goto aQ
	}
aR:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n
	d5 = Fn12600(m, l0, l2, 515, 2, n, bL, X, X, 9317792, b+128)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	s = X
j:
	bM = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if bM != 0 {
		x = bM
		y = s
		goto aL
	}
	k = s
	goto d
aG:
	q = 0
	goto h
x:
	bk = w
aS:
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+24))
	if bl != 0 {
		av = bl
		goto aI
	}
	bm = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T <= 0 {
		q = bm
		goto h
	}
	bn = 1
	bo = T - bn
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if T != bn {
		goto aT
	}
	bq = 0
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bq
	br = bp + bo<<2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	if bs != 0 {
		bk = bs
		goto aS
	}
	q = bm
	goto h
aH:
	q = 0
	goto h
aT:
	dH = *(*int32)(unsafe.Add(a, uint32(bp+T<<2-8)))
	bq = dH
	goto aU
aJ:
	dI = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[dI].(func(*base.Module, int32))(m, bt)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto aK
aM:
	Fn12597(m, l0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	h = 0
	goto b
aV:
	F = by
	goto o
y:
	bE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bE != 0 {
		C = bE
		goto aN
	}
	goto aV
aP:
	V = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if V == 0 {
		goto G
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if dQ == 2 {
		goto aW
	}
	dS = *(*int32)(unsafe.Add(a, uint32(V)))
	if dS == 1 {
		goto y
	}
	goto G
aO:
	ax = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ax == j {
		goto aX
	}
	if ax == 0 {
		goto aY
	}
	if j == 0 {
		goto aZ
	}
	ay = ax
	az = j
a0:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bA != dP {
		goto a1
	}
	bB = 1
	if bA != 0 {
		ay = ay + bB
		az = az + bB
		goto a0
	}
	D = 1
p:
	if D == 0 {
		goto y
	}
	F = 0
	goto o
aX:
	D = 1
	goto p
aY:
	D = 0
	goto p
aZ:
	D = 0
	goto p
a1:
	D = 0
	goto p
aW:
	aA = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if aA == j {
		goto a2
	}
	if aA == 0 {
		goto a3
	}
	if j == 0 {
		goto a4
	}
	aB = aA
	aC = j
a5:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bC != dR {
		goto a6
	}
	bD = 1
	if bC != 0 {
		aB = aB + bD
		aC = aC + bD
		goto a5
	}
	E = 1
q:
	if E == 0 {
		goto y
	}
	F = 0
	goto o
a2:
	E = 1
	goto q
a3:
	E = 0
	goto q
a4:
	E = 0
	goto q
a6:
	E = 0
	goto q
aQ:
	G = bF
a7:
	dY = *(*int32)(unsafe.Add(a, uint32(G)))
	switch dY - 2 {
	case 0:
		goto a8
	default:
	case 2:
		goto a9
	}
I:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = z
	d3 = Fn12600(m, l0, z, 519, 2, z, z, z, z, 9324543, b+144)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	s = y
	goto j
z:
	bK = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bK != 0 {
		G = bK
		goto a7
	}
	goto aR
a9:
	W = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if W == 0 {
		goto I
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if d0 == 2 {
		goto ba
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if d2 == 1 {
		goto z
	}
	goto I
a8:
	aD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aD == n {
		goto bb
	}
	if aD == 0 {
		goto bc
	}
	if n == 0 {
		goto bd
	}
	aE = aD
	aF = n
be:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bG != dZ {
		goto bf
	}
	bH = 1
	if bG != 0 {
		aE = aE + bH
		aF = aF + bH
		goto be
	}
	H = 1
r:
	if H == 0 {
		goto z
	}
	s = y
	goto j
bb:
	H = 1
	goto r
bc:
	H = 0
	goto r
bd:
	H = 0
	goto r
bf:
	H = 0
	goto r
ba:
	aG = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if aG == n {
		goto bg
	}
	if aG == 0 {
		goto bh
	}
	if n == 0 {
		goto bi
	}
	aH = aG
	aI = n
bj:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bI != d1 {
		goto bk
	}
	bJ = 1
	if bI != 0 {
		aH = aH + bJ
		aI = aI + bJ
		goto bj
	}
	I = 1
s:
	if I != 0 {
		s = y
		goto j
	}
	goto z
bg:
	I = 1
	goto s
bh:
	I = 0
	goto s
bi:
	I = 0
	goto s
bk:
	I = 0
	goto s
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bP
	Z = 0
	ec = Fn12600(m, l0, l2, 532, 2, bP, Z, Z, Z, 9309128, b+112)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	J = Z
	goto n
ay:
	aJ = aJ + 1
	goto aw
az:
	eg = Fn12596(m, l0, g)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if bT == 0 {
		t = K
		goto g
	}
	bU = bT
	bV = eg
	goto aA
aB:
	if aa == 0 {
		goto A
	}
	e = aa
	L = bV
J:
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bW != 5 {
		goto bl
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bX == 0 {
		o = L
		goto f
	}
	em = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if em == 0 {
		o = L
		goto f
	}
	en = Fn12643(m, l0, e)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en < 0 {
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	if bY != 0 {
		e = bY
		goto J
	}
A:
	cf = 0
	ac = Fn12843(m, A, cf, cf)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if ac != -5 {
		goto bm
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if eP&2 != 0 {
		goto bn
	}
	cg = 0
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, cg, eS, eT, 23, cg)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
i:
	Fn12842(m, A)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
bo:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = uint8(aO)
	Fn12599(m, c+5040, 5000, ef, 1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aO)
	if aa == aO {
		goto c
	}
	ad = Fn28022(m, c+32)
	a = m.M
	if 4951 <= ad {
		goto bp
	}
	e0 = 40
	*(*uint16)(unsafe.Add(a, uint32(c+32+ad))) = uint16(e0)
	f = aa
bq:
	B = Fn28022(m, c+32)
	a = m.M
	if 4951 <= B {
		goto br
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch e4 - 1 {
	case 0:
		goto bs
	case 1, 8, 9, 10, 11, 12, 17:
		goto bt
	case 2:
		goto bu
	case 3, 4:
		goto K
	default:
	}
k:
	cF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if cF != 0 {
		f = cF
		goto bq
	}
	cG = Fn28022(m, c+32)
	a = m.M
	if 4998 < cG {
		goto c
	}
	fo = 41
	*(*uint16)(unsafe.Add(a, uint32(c+32+cG))) = uint16(fo)
c:
	if aK != 0 {
		goto bv
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	cK = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cK
	cL = c + 5040
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	fr = Fn12600(m, l0, l2, 504, 2, cL, cK, ag, ag, 9310796, c)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ah = ag
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cM == 0 {
		t = ah
		goto g
	}
	ft = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[ft].(func(*base.Module, int32))(m, cM)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	t = ah
	goto g
bm:
	Fn12842(m, A)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	switch ac + 3 {
	case 0, 4:
		goto bw
	default:
		goto bo
	}
bx:
	goto A
f:
	if o != -5 {
		goto M
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if eH&2 != 0 {
		goto by
	}
	b6 = 0
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, b6, eK, eL, 23, b6)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
M:
	b7 = e
bz:
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+24))
	if b8 != 0 {
		e = b8
		L = o
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab <= 0 {
		goto A
	}
	b9 = 1
	ca = ab - b9
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab != b9 {
		goto bA
	}
	cc = 0
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cc
	cd = cb + ca<<2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	if ce != 0 {
		b7 = ce
		goto bz
	}
	goto bx
bC:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if b3 == 0 {
		goto N
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	if b4 == 0 {
		goto N
	}
	es = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = Fn12464(m, es, b4, c+5040, 50)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if N == 0 {
		goto bD
	}
	aN = Fn12843(m, A, N, 0)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if N == c+5040 {
		o = aN
		goto f
	}
	eB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if N == eB {
		o = aN
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[eC].(func(*base.Module, int32))(m, N)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	o = aN
	goto f
bE:
	if e == 0 {
		goto O
	}
	bZ = 1
	eq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(bZ) < uint32(eq-3) {
		goto O
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if b0 == 0 {
		b1 = bZ
		goto bF
	}
	aM = b0
bG:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	switch er {
	case 0:
		goto bH
	default:
	case 9, 10, 13, 32:
		goto bI
	}
O:
	b1 = 0
bF:
	b2 = b1
bJ:
	if b2 != 0 {
		o = L
		goto f
	}
	goto i
bl:
	switch bW - 1 {
	case 0:
		goto bC
	default:
		o = L
		goto f
	case 2:
		goto bE
	case 3:
		goto i
	}
bH:
	b2 = 1
	goto bJ
bI:
	aM = aM + 1
	goto bG
N:
	eE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eF = Fn12843(m, A, eE, 0)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	o = eF
	goto f
bD:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if eu&2 != 0 {
		goto bK
	}
	b5 = 0
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, b5, ex, ey, 23, b5)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto i
bK:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12391(m, ev)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto i
by:
	eI = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12391(m, eI)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto M
bA:
	eN = *(*int32)(unsafe.Add(a, uint32(cb+ab<<2-8)))
	cc = eN
	goto bB
bn:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12391(m, eQ)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto i
bw:
	if ac == -3 {
		goto bL
	}
	ch = ac
bM:
	ah = ch
	goto L
bL:
	ch = 1
	goto bM
bp:
	if 4995 < uint32(ad) {
		goto c
	}
	aP = c + 32 + ad
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aP-1))))
	if eX == 46 {
		goto c
	}
	eY = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(aP)+4)) = uint8(eY)
	eZ = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(aP))) = eZ
	goto c
br:
	if 4995 < uint32(B) {
		goto c
	}
	aQ = c + 32 + B
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ-1))))
	if e1 == 46 {
		goto c
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+4)) = uint8(e2)
	e3 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e3
	goto c
B:
	cD = 32
	cE = c + cD
	fn = Fn28022(m, cE)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(fn+cE))) = uint16(cD)
	goto k
bt:
	*(*int32)(unsafe.Add(a, uint32(c+32+B))) = 4144959
	fm = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if fm == 0 {
		goto k
	}
	goto B
K:
	cB = c + 32
	fi = Fn28022(m, cB)
	a = m.M
	cC = fi + cB
	fj = int32(*(*uint16)(unsafe.Add(a, _consts[65])))
	*(*uint16)(unsafe.Add(a, uint32(cC)+4)) = uint16(fj)
	fk = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(cC))) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if fl != 0 {
		goto B
	}
	goto k
bu:
	if f == 0 {
		goto P
	}
	cx = 1
	fg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(cx) < uint32(fg-3) {
		goto P
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if cy == 0 {
		cz = cx
		goto bN
	}
	aT = cy
bO:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	switch fh {
	case 0:
		goto bP
	default:
	case 9, 10, 13, 32:
		goto bQ
	}
P:
	cz = 0
bN:
	cA = cz
bR:
	if cA != 0 {
		goto k
	}
	goto K
bs:
	ci = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ci == 0 {
		goto bS
	}
	cj = Fn28022(m, ci)
	a = m.M
	ck = 0
	if ck < cj {
		goto bT
	}
	cl = ck
bU:
	ae = cl
bV:
	cm = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if cm == 0 {
		aS = ae
		goto Q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	if aR == 0 {
		aS = ae
		goto Q
	}
	if aR == 0 {
		goto bW
	}
	cn = Fn28022(m, aR)
	a = m.M
	co = 0
	if co < cn {
		goto bX
	}
	cp = co
bY:
	cq = cp
bZ:
	aS = cq + ae + 1
Q:
	if 5000-B < aS+10 {
		goto b0
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if ct == 0 {
		goto R
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	if cu == 0 {
		goto R
	}
	af = c + 32
	e9 = Fn28022(m, af)
	a = m.M
	fa = Fn28016(m, e9+af, cu)
	a = m.M
	fb = Fn28022(m, af)
	a = m.M
	fc = 58
	*(*uint16)(unsafe.Add(a, uint32(fb+af))) = uint16(fc)
R:
	cv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cv != 0 {
		goto b1
	}
b2:
	ff = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ff != 0 {
		goto B
	}
	goto k
bS:
	ae = 0
	goto bV
bT:
	cl = cj
	goto bU
bW:
	cq = 0
	goto bZ
bX:
	cp = cn
	goto bY
b0:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(B+c+31))))
	if e5 == 46 {
		goto c
	}
	cr = c + 32
	e6 = Fn28022(m, cr)
	a = m.M
	cs = e6 + cr
	e7 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(cs)+4)) = uint8(e7)
	e8 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(cs))) = e8
	goto c
b1:
	cw = c + 32
	fd = Fn28022(m, cw)
	a = m.M
	fe = Fn28016(m, fd+cw, cv)
	a = m.M
	goto b2
bP:
	cA = 1
	goto bR
bQ:
	aT = aT + 1
	goto bO
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	cH = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cH
	cI = c + 5040
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cI
	cJ = 0
	fp = Fn12600(m, l0, l2, 504, 2, aK, cI, cH, cJ, 9310859, c+16)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	ah = cJ
	goto L
aC:
	fw = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12391(m, fw)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	t = K
	goto g
aD:
	cO = J
	goto aE
b3:
	dh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	di = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dh
	dk = 0
	fP = Fn12600(m, l0, l2, 506, 1, dh, di, dj, dk, 9303741, b+48)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if 0 <= fP {
		goto b4
	}
	dl = dk
b5:
	l = dl
	goto e
b6:
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+56))
	de = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dc
	df = 0
	fN = Fn12600(m, l0, l2, 524, 1, dc, dd, de, df, 9303799, b - -64)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if 0 <= fN {
		goto b7
	}
	dg = df
b8:
	l = dg
	goto e
l:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if bc == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	db = 0
	fL = Fn12600(m, l0, l2, 518, 2, aq, bc, ap, db, 9310053, b+32)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	l = db
	goto e
ao:
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if c2 == 0 {
		goto l
	}
	al = c2
	am = -1
ca:
	a5 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a5 == a6 {
		goto cb
	}
	if a5 == 0 {
		goto cc
	}
	if a6 == 0 {
		goto cd
	}
	a7 = a5
	a8 = a6
ce:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if c3 != fH {
		goto cf
	}
	c4 = 1
	if c3 != 0 {
		a7 = a7 + c4
		a8 = a8 + c4
		goto ce
	}
	P = 1
t:
	if P == 0 {
		ao = am
		goto S
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if an == 0 {
		l = p
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(al)+36))
	if c5 == 0 {
		goto cg
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	if a9 == an {
		goto ch
	}
	if a9 == 0 {
		goto ci
	}
	if an == 0 {
		goto cj
	}
	ba = a9
	bb = an
ck:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if c8 != fI {
		goto cl
	}
	c9 = 1
	if c8 != 0 {
		ba = ba + c9
		bb = bb + c9
		goto ck
	}
	Q = 1
u:
	if Q != 0 {
		l = p
		goto e
	}
	ao = 1
S:
	da = *(*int32)(unsafe.Add(a, uint32(al)+24))
	if da != 0 {
		al = da
		am = ao
		goto ca
	}
	switch ao + 1 {
	case 0:
		goto l
	case 1:
		goto b6
	default:
		goto b3
	}
ai:
	c1 = cQ
cm:
	a4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if a4 == 0 {
		goto l
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if fG != 0 {
		c1 = a4
		goto cm
	}
	l = p
	goto e
ad:
	aj = cR
	goto aj
ae:
	ai = 1
	goto v
af:
	ai = 0
	goto v
ah:
	ai = 0
	goto v
ak:
	ak = 1
	goto w
al:
	ak = 0
	goto w
an:
	ak = 0
	goto w
aq:
	O = 1
	goto m
ar:
	O = 0
	goto m
as:
	O = 0
	goto m
au:
	O = 0
	goto m
cb:
	P = 1
	goto t
cc:
	P = 0
	goto t
cd:
	P = 0
	goto t
cf:
	P = 0
	goto t
cg:
	c6 = 0
	if c6 < am {
		goto cn
	}
	c7 = c6
co:
	ao = c7
	goto S
cn:
	c7 = am
	goto co
ch:
	Q = 1
	goto u
ci:
	Q = 0
	goto u
cj:
	Q = 0
	goto u
cl:
	Q = 0
	goto u
b9:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	fJ = Fn12600(m, l0, l2, 518, 2, aq, ap, ar, ar, 9312701, b+16)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	l = ar
	goto e
b7:
	dg = p
	goto b8
b4:
	dl = p
	goto b5
}
func Fn13147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bo, dr, ap, bp, ds, dt, b, I, d, c, j, o, bq, p, aq, du int32
	var br, bs, ar, dv, Z, as, dw, at, bt, bu, dx, bv, dy, dz, bw, dA int32
	var dB, dC, dD, bx, dE, by, dF, dG, bz, dH, dI, dJ, dK, bA, dL, bB int32
	var dM, dN, dO, bC, dP, dQ, J, dR, dS, dT, dU, dV, dW, bD, dX, l int32
	var dY, y, au, dZ, bE, aa, d0, bF, d1, K, d2, d3, d4, d5, d6, d7 int32
	var bG, bH, ab, bI, av, d8, bJ, d9, bK, ea, eb, ec, ed, bL, ee, bM int32
	var ef, eg, eh, ei, ej, ek, el, ac, em, ad, en, eo, ep, eq, bN, er int32
	var aw, es, z, et, ae, eu, ev, ew, ex, bO, ey, L, bP, ez, bQ, ax int32
	var eA, eB, ay, eC, eD, az, bR, aA, eE, eF, eG, eH, eI, bS, eJ, eK int32
	var eL, i, eM, n, bT, eN, bU, eO, eP, e, bV, A, aB, eQ, eR, aC int32
	var bW, eS, bX, eT, af, bY, eU, eV, aD, eW, bZ, eX, eY, ag, eZ, e0 int32
	var e1, e2, e3, b0, e4, N, e5, ah, e6, b1, e7, e8, e9, fa, fb, b2 int32
	var k, fc, fd, fe, ff, fg, fh, O, B, C, b3, b4, b5, b6, b7, b8 int32
	var aE, b9, ca, aF, cb, cc, aG, cd, ce, cf, cg, aH, aI, aJ, aK, ch int32
	var ci, aL, cj, ck, cl, t, cm, aM, cn, fi, fj, fk, fl, fm, fn, co int32
	var aN, aO, cp, fo, u, fp, fq, aP, fr, fs, ft, fu, ai, cq, fv, fw int32
	var fx, fy, fz, cr, fA, cs, aQ, fB, fC, fD, fE, fF, ct, fG, cu, fH int32
	var fI, cv, fJ, fK, cw, fL, f, fM, aj, fN, fO, fP, fQ, fR, P, cx int32
	var fS, cy, aR, fT, fU, aS, fV, fW, fX, fY, fZ, f0, f1, aT, cz, f2 int32
	var f3, f4, f5, f6, aU, f7, f8, f9, ga, gb, cA, gc, cB, gd, aV, ge int32
	var gf, cC, gg, aW, q, Q, gh, aX, ak, gi, gj, cD, R, gk, cE, aY int32
	var gl, gm, aZ, gn, gp, cF, a0, v, S, cG, gq, cH, a1, gr, gs, a2 int32
	var gt, gu, a3, cI, al, gv, gw, cJ, cK, gx, gy, gz, gA, gB, am, gC int32
	var gD, gE, gF, gG, gH, T, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, U int32
	var cL, gR, cM, a4, gS, gT, a5, gU, gV, a6, cN, an, gW, cO, cP, cQ int32
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, D, g9, ha, hb int32
	var hc, V, r, E, cR, cS, cT, cU, cV, cW, a7, cX, cY, a8, cZ, c0 int32
	var a9, c1, c2, c3, c4, ba, bb, bc, bd, c5, c6, be, c7, c8, c9, w int32
	var da, bf, db, hd, he, hf, hg, hh, hi, dc, bg, bh, dd, hj, s, hk int32
	var hl, hm, hn, ho, hp, hq, W, hr, hs, F, de, ht, hu, G, hv, X int32
	var Y, x, ao, H, bi, bj, bk, hw, hx, hy, df, hz, dg, dh, di, dj int32
	var dk, dl, hA, dm, dn, bl, do, dp, bm, bn, g, h int32
	var dq int64
	_, _ = fg, g6
	bo = 0
	dr = m.G0
	ap = dr - 16
	m.G0 = ap
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if bp == bo {
		bn = ap
		goto t
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+28))
	b = l0
	I = l1
	d = bp
	c = ap
	j = bo
	o = dt
u:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bq == 0 {
		goto K
	}
	p = bq
L:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	du = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if aq == du {
		goto M
	}
N:
	if aq == 0 {
		goto O
	}
	br = aq - 1
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = br
	bs = br
P:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ar <= 0 {
		goto v
	}
	dv = *(*int32)(unsafe.Add(a, uint32(p)+20))
	Z = ar - 1
	as = dv + ar<<3 - 4
Q:
	dw = *(*int32)(unsafe.Add(a, uint32(as)))
	if dw <= bs {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Z
	at = 1
	if uint32(at) < uint32(Z+at) {
		Z = Z - at
		as = as - 8
		goto Q
	}
v:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if bt != 0 {
		p = bt
		goto L
	}
	bu = 0
R:
	if bu == -1 {
		goto S
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bv != 0 {
		goto T
	}
	x = b
	ao = I
	H = d
	bi = c
	bj = j
	bk = o
U:
	hw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if hw != ao {
		dg = x
		dh = ao
		di = H
		dj = bi
		dk = bj
		dl = bk
		goto w
	}
	hx = *(*int32)(unsafe.Add(a, uint32(x)+116))
	if H != hx {
		goto V
	}
x:
	df = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+116)) = df
	hz = *(*int32)(unsafe.Add(a, uint32(x)+120))
	*(*int32)(unsafe.Add(a, uint32(x)+120)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = hz
	dm = x
	dn = ao
	bl = bi
	do = bj
	dp = bk
	bm = df
W:
	if bm != 0 {
		b = dm
		I = dn
		d = bm
		c = bl
		j = do
		o = dp
		goto u
	}
	bn = bl
t:
	g = 0
	h = bn
b:
	m.G0 = h + 16
	return g
K:
	bu = -1
	goto R
M:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = -1
	goto N
O:
	bs = 0
	goto P
S:
	Fn12994(m, b, 8395421, 9255444)
	a = m.M
	dx = m.ExcPending
	if dx == 0 {
		g = -1
		h = c
		goto b
	}
a:
	return 0
w:
	hA = *(*int32)(unsafe.Add(a, uint32(di)+4))
	dm = dg
	dn = dh
	bl = dj
	do = dk
	dp = dl
	bm = hA
	goto W
T:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+bv<<2-4)))
	if I != dz {
		goto X
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	switch dA - 1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		G = j
	}
c:
	hv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = G
	Y = hv - 1
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Y
	if Y != 0 {
		dg = b
		dh = I
		di = d
		dj = c
		dk = X
		dl = o
		goto w
	}
	x = b
	ao = I
	H = d
	bi = c
	bj = X
	bk = o
	goto U
X:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bw != 0 {
		d = bw
		goto u
	}
	bn = c
	goto t
d:
	de = *(*int32)(unsafe.Add(a, uint32(F)))
	if de == 0 {
		G = j
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[ht].(func(*base.Module, int32))(m, de)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = j
	goto c
y:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if b0 != 0 {
		k = b0
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[67]))
	N = m.T0[e4].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if N != 0 {
		goto aa
	}
	ah = 0
	Fn12269(m, ah, ah, ah, 16, ah)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e7 + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12269(m, e8, e9, fa, 17, b1)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if b2 != 0 {
		k = b2
		goto i
	}
	g = -1
	h = c
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eZ + 1
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12269(m, e0, e1, e2, 17, 0)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	g = -1
	h = c
	goto b
Y:
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	n = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bT != 0 {
		goto ac
	}
ad:
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	if eP == 23 {
		af = 0
		goto j
	}
	G = j
	goto c
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(o)))
	if dB != 5 {
		goto ae
	}
af:
	dD = *(*int32)(unsafe.Add(a, uint32(o)+52))
	switch dD - 4 {
	case 0, 2:
		goto ag
	default:
	}
	by = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = by
	dF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	dJ = Fn13038(m, c+12, bz)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bA = 0
	Fn12996(m, b, 1877, by, bz, 8813740, dI, dJ, bA, bA)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bB != 0 {
		goto ah
	}
ai:
	dO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = j
	Y = dO - 1
	goto h
z:
	if j != 0 {
		goto A
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+24))
	if dQ != 0 {
		goto A
	}
	J = 0
	dR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	Fn12996(m, b, 1877, J, dT, 8922910, J, J, J, J)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = J
	Y = dV - 1
	goto h
ae:
	dC = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if dC != 45 {
		bC = o
		goto z
	}
	goto af
ag:
	bx = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if bx != 0 {
		bC = bx
		goto z
	}
	Fn12994(m, b, 8395421, 8651397)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	g = -1
	h = c
	goto b
ah:
	dM = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[dM].(func(*base.Module, int32))(m, bB)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto ai
A:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	y = dX - dY
	au = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if y < au {
		goto aj
	}
	if y <= 0 {
		goto ak
	}
	if 536870911 < uint32(y) {
		goto ab
	}
	bE = 1
	aa = int32(uint32(y+bE)>>(uint(bE)%32)) + y
al:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bF = aa << 2
	d1 = *(*int32)(unsafe.Add(a, _consts[68]))
	K = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, d0, bF)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if K == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = K
	if aa <= au {
		ab = K
		goto k
	}
	bG = au << 2
	bH = bF - bG
	if bH == 0 {
		ab = K
		goto k
	}
	base.MemoryFill(m, K+bG, int32(0), bH)
	ab = K
k:
	bI = y << 2
	av = *(*int32)(unsafe.Add(a, uint32(ab+bI)))
	if av != 0 {
		goto an
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+32))
	el = *(*int32)(unsafe.Add(a, _consts[67]))
	ac = m.T0[el].(func(*base.Module, int32) int32)(m, ek<<2)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if ac == 0 {
		goto ao
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+32))
	bN = eq << 2
	if bN != 0 {
		goto ap
	}
aq:
	er = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(er+bI))) = ac
	aw = ac
ar:
	if j == 0 {
		goto as
	}
	aA = j
at:
	*(*int32)(unsafe.Add(a, uint32(aw+bD<<2))) = aA
	G = aA
	goto c
aj:
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ab = dZ
	goto k
ak:
	aa = 10
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d3 + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12269(m, d4, d5, d6, 17, 0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	g = -1
	h = c
	goto b
an:
	d8 = *(*int32)(unsafe.Add(a, uint32(av+bD<<2)))
	if d8 == 0 {
		aw = av
		goto ar
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ
	d9 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	ec = Fn13038(m, c+12, bK)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bL = 0
	Fn12996(m, b, 1877, bJ, bK, 8619338, eb, ec, bL, bL)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bM != 0 {
		goto au
	}
av:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = j
	Y = eh - 1
	goto h
au:
	ef = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[ef].(func(*base.Module, int32))(m, bM)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto av
ao:
	ad = 0
	Fn12269(m, ad, ad, ad, 17, ad)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	g = -1
	h = c
	goto b
ap:
	base.MemoryFill(m, ac, int32(0), bN)
	goto aq
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	eE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eE + 1
	eF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12269(m, eF, eG, eH, 17, 0)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bS != 0 {
		goto aw
	}
ax:
	eK = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[eK].(func(*base.Module, int32))(m, z)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	g = -1
	h = c
	goto b
as:
	es = *(*int32)(unsafe.Add(a, _consts[67]))
	z = m.T0[es].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if z == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	bO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ey = *(*int32)(unsafe.Add(a, uint32(bO)+24))
	*(*int32)(unsafe.Add(a, uint32(bO)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ey
	L = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bP < L {
		goto az
	}
	if L <= 0 {
		goto aA
	}
	if 536870911 < uint32(L) {
		goto B
	}
	bQ = 1
	ax = int32(uint32(L+bQ)>>(uint(bQ)%32)) + L
aB:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eB = *(*int32)(unsafe.Add(a, _consts[68]))
	ay = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, eA, ax<<2)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if ay == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ay
	eD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	az = eD
	bR = ay
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = az + 1
	*(*int32)(unsafe.Add(a, uint32(bR+az<<2))) = z
	aA = z
	goto at
ay:
	ae = 0
	Fn12269(m, ae, ae, ae, 17, ae)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[ev].(func(*base.Module, int32))(m, aw)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(ex+y<<2))) = 0
	g = -1
	h = c
	goto b
az:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+140))
	az = bP
	bR = ez
	goto aC
aA:
	ax = 20
	goto aB
aw:
	Fn13161(m, bS)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto ax
l:
	if ag != 0 {
		F = ag
		goto d
	}
	G = j
	goto c
j:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bY
	eU = Fn13038(m, c+12, n)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	aD = 0
	Fn12996(m, b, 1877, bY, n, 8852419, eU, aD, aD, aD)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bZ == 0 {
		ag = af
		goto l
	}
	eX = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[eX].(func(*base.Module, int32))(m, bZ)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ag = af
	goto l
aD:
	e = bT + bU<<2
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if bV != 0 {
		goto aE
	}
	eR = *(*int32)(unsafe.Add(a, uint32(n)))
	if eR == 23 {
		af = e
		goto j
	}
	G = j
	goto c
ac:
	eN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bU = I - eN
	eO = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if bU < eO {
		goto aD
	}
	goto ad
aF:
	aC = bV
	bW = A
aG:
	eS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if eS != 0 {
		goto aH
	}
	eT = *(*int32)(unsafe.Add(a, uint32(n)))
	if eT != 23 {
		ag = e
		goto l
	}
	af = e
	goto j
aE:
	A = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aB = 0
	eQ = base.B2i32(A <= aB)
	if eQ == aB {
		goto aF
	}
	goto y
aH:
	bX = bW - 1
	if bX != 0 {
		aC = aC + 4
		bW = bX
		goto aG
	}
	goto y
i:
	fc = *(*int32)(unsafe.Add(a, uint32(n)))
	if fc == 24 {
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if fd == 0 {
		goto g
	}
	fe = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if fe == 0 {
		goto g
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e)))
	fg = Fn13148(m, b, c+12, ff, A, 1)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+36))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = 0
	if O == C {
		u = C
		goto e
	}
	if B == 0 {
		u = C
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if b3 == 0 {
		u = C
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	b5 = base.I32_rotl(b4, int32(15))
	b6 = b4 ^ 15104
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if b7 != 0 {
		goto aI
	}
	aG = b6
	cd = b5
aJ:
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	cf = aG * 81
	cg = 7
	aH = 5
	aI = base.I32_rotl(cf+base.I32_rotl(cd+aG*9, cg)*aH, cg) * aH
	aJ = aI ^ cf + base.I32_rotl(aI, int32(14))
	aK = aJ ^ aI + base.I32_rotl(aJ, int32(26))
	ch = aK ^ aJ + base.I32_rotl(aK, aH)
	ci = ch ^ aK + base.I32_rotl(ch, int32(24))
	aL = b3 - 1
	cj = ci & aL
	ck = ce + cj*20
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if cl == 0 {
		u = C
		goto e
	}
	t = ck
	cm = cl
	aM = 0
aK:
	if cm != ci|-2147483648 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if fi == 0 {
		goto n
	}
	if B != cn {
		goto n
	}
	fj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if fj != 0 {
		goto n
	}
	fk = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if fk == 0 {
		goto C
	}
n:
	fl = Fn28015(m, cn, B)
	a = m.M
	if fl != 0 {
		goto m
	}
	fm = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if fm != 0 {
		goto m
	}
	fn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if fn == 0 {
		goto C
	}
m:
	co = aM + (cj + 1)
	if co&aL != 0 {
		goto aL
	}
	aN = ce
aM:
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == 0 {
		u = C
		goto e
	}
	cp = aM + 1
	if uint32(cp) <= uint32((co-aO)&aL) {
		t = aN
		cm = aO
		aM = cp
		goto aK
	}
	u = C
e:
	if B != 0 {
		goto aN
	}
aO:
	if u == 0 {
		goto g
	}
	aP = u
aP:
	if A <= aB {
		goto D
	}
	fr = *(*int32)(unsafe.Add(a, uint32(k)))
	fs = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(fr+fs<<2)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	ai = 0
	cq = A
aQ:
	fv = *(*int32)(unsafe.Add(a, uint32(e)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv+ai)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(ai+fu)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	cr = Fn13126(m, fx, fz)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	switch cr + 1 {
	case 0:
		g = cr
		h = c
		goto b
	case 1:
		goto D
	default:
	}
	cs = cq - 1
	if cs != 0 {
		ai = ai + 4
		cq = cs
		goto aQ
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	fB = *(*int32)(unsafe.Add(a, uint32(e)))
	fC = Fn13148(m, b, c+12, fB, A, aQ)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = Fn13038(m, c+8, n)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	ct = 0
	Fn12996(m, b, 1877, aQ, n, 8566741, fC, fE, ct, ct)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cu != 0 {
		goto aR
	}
aS:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cv == 0 {
		F = e
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[fJ].(func(*base.Module, int32))(m, cv)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	F = e
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(N))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = N
	k = N
	goto i
g:
	fL = *(*int32)(unsafe.Add(a, _consts[67]))
	f = m.T0[fL].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	if f == 0 {
		goto aT
	}
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dq
	*(*int64)(unsafe.Add(a, uint32(f))) = dq
	fR = *(*int32)(unsafe.Add(a, uint32(n)))
	if fR != 24 {
		goto aU
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gc = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aV = Fn12225(m, gd, gc, -1)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if aV == 0 {
		goto o
	}
	if cB != 0 {
		goto aV
	}
	aW = 0
aW:
	q = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 0 < Q {
		goto aX
	}
aY:
	R = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if Q < R {
		goto aZ
	}
	if R <= 0 {
		goto a0
	}
	if 536870911 < uint32(R) {
		goto E
	}
	cE = 1
	aY = int32(uint32(R+cE)>>(uint(cE)%32)) + R
a1:
	gl = *(*int32)(unsafe.Add(a, uint32(q)))
	gm = *(*int32)(unsafe.Add(a, _consts[68]))
	aZ = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, gl, aY<<2)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if aZ == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	gp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cF = aZ
	a0 = gp
a2:
	*(*int32)(unsafe.Add(a, uint32(a0<<2+cF))) = aV
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a0 + 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+180))
	S = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cG < S {
		goto a3
	}
	if S <= 0 {
		goto a4
	}
	if 536870911 < uint32(S) {
		goto F
	}
	cH = 1
	a1 = int32(uint32(S+cH)>>(uint(cH)%32)) + S
a5:
	gr = *(*int32)(unsafe.Add(a, uint32(v)))
	gs = *(*int32)(unsafe.Add(a, _consts[68]))
	a2 = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, gr, a1<<2)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if a2 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	gu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a3 = gu
	cI = a2
a6:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(cI+a3<<2))) = aW
	T = Q
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	if T != -1 {
		goto G
	}
	gI = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[gI].(func(*base.Module, int32))(m, f)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(e)))
	gL = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[gL].(func(*base.Module, int32))(m, gK)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	g = -1
	h = c
	goto b
aI:
	b8 = b7
	aE = B + 1
	b9 = b6
	ca = b5
a7:
	aF = (b9 + b8&255) * 9
	cb = base.I32_rotl(aF+ca, int32(7)) * 5
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if cc != 0 {
		b8 = cc
		aE = aE + 1
		b9 = aF
		ca = cb
		goto a7
	}
	aG = aF
	cd = cb
	goto aJ
a8:
	fo = *(*int32)(unsafe.Add(a, uint32(t)+16))
	u = fo
	goto e
C:
	goto a8
aL:
	aN = t + 20
	goto aM
aN:
	fp = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[fp].(func(*base.Module, int32))(m, B)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto aO
D:
	cw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if cw != 0 {
		aP = cw
		goto aP
	}
	goto g
aR:
	fH = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[fH].(func(*base.Module, int32))(m, cu)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto aS
aT:
	aj = 0
	Fn12269(m, aj, aj, aj, 17, aj)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(e)))
	fP = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[fP].(func(*base.Module, int32))(m, fO)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	g = -1
	h = c
	goto b
G:
	gN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(f))) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gQ
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cL < U {
		goto a9
	}
	if U <= 0 {
		goto ba
	}
	if 536870911 < uint32(U) {
		goto H
	}
	cM = 1
	a4 = int32(uint32(U+cM)>>(uint(cM)%32)) + U
bb:
	gS = *(*int32)(unsafe.Add(a, uint32(k)))
	gT = *(*int32)(unsafe.Add(a, _consts[68]))
	a5 = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, gS, a4<<2)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	if a5 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	gV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a6 = gV
	cN = a5
bc:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(cN+a6<<2))) = f
	cO = 0
bd:
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if cO == -1 {
		goto be
	}
	if cP == 24 {
		F = e
		goto d
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if g2 == 0 {
		goto bf
	}
bg:
	g5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g6 = Fn13148(m, b, c+12, g5, A, 1)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, _consts[67]))
	D = m.T0[g8].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if D == 0 {
		goto bh
	}
	hc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = hc - 1
	V = *(*int32)(unsafe.Add(a, uint32(i)+36))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = 0
	if V == E {
		s = E
		goto f
	}
	if r == 0 {
		s = E
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if cR == 0 {
		s = E
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(V)+16))
	cT = base.I32_rotl(cS, int32(15))
	cU = cS ^ 15104
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cV != 0 {
		goto bi
	}
	a9 = cU
	c1 = cT
bj:
	c2 = *(*int32)(unsafe.Add(a, uint32(V)))
	c3 = a9 * 81
	c4 = 7
	ba = 5
	bb = base.I32_rotl(c3+base.I32_rotl(c1+a9*9, c4)*ba, c4) * ba
	bc = bb ^ c3 + base.I32_rotl(bb, int32(14))
	bd = bc ^ bb + base.I32_rotl(bc, int32(26))
	c5 = bd ^ bc + base.I32_rotl(bd, ba)
	c6 = c5 ^ bd + base.I32_rotl(c5, int32(24))
	be = cR - 1
	c7 = c6 & be
	c8 = c2 + c7*20
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if c9 == 0 {
		s = E
		goto f
	}
	w = c8
	da = c9
	bf = 0
bk:
	if da != c6|-2147483648 {
		goto q
	}
	db = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if hd == 0 {
		goto r
	}
	if r != db {
		goto r
	}
	he = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if he != 0 {
		goto r
	}
	hf = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if hf == 0 {
		goto I
	}
r:
	hg = Fn28015(m, db, r)
	a = m.M
	if hg != 0 {
		goto q
	}
	hh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if hh != 0 {
		goto q
	}
	hi = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if hi == 0 {
		goto I
	}
q:
	dc = bf + (c7 + 1)
	if dc&be != 0 {
		goto bl
	}
	bg = c2
bm:
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh == 0 {
		s = E
		goto f
	}
	dd = bf + 1
	if uint32(dd) <= uint32((dc-bh)&be) {
		w = bg
		da = bh
		bf = dd
		goto bk
	}
	s = E
f:
	if s != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	hl = *(*int32)(unsafe.Add(a, uint32(i)+36))
	hm = Fn12294(m, hl, r, D)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	if 0 <= hm {
		W = r
		goto s
	}
	Fn13056(m, b)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[hp].(func(*base.Module, int32))(m, D)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	W = r
s:
	if W == 0 {
		F = e
		goto d
	}
	hr = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[hr].(func(*base.Module, int32))(m, W)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	F = e
	goto d
bo:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1
	goto G
aU:
	P = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cx < P {
		goto bp
	}
	if P <= 0 {
		goto bq
	}
	if 536870911 < uint32(P) {
		goto br
	}
	cy = 1
	aR = int32(uint32(P+cy)>>(uint(cy)%32)) + P
bs:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fU = *(*int32)(unsafe.Add(a, _consts[68]))
	aS = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, fT, aR<<2)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if aS == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aT = f1
	cz = aS
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(cz+aT<<2))) = f
	aU = 0
J:
	if aU != -1 {
		goto bo
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[f7].(func(*base.Module, int32))(m, f)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ga = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[ga].(func(*base.Module, int32))(m, f9)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	g = -1
	h = c
	goto b
br:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f2 + 1
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12269(m, f3, f4, f5, 17, 0)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	aU = -1
	goto J
bp:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aT = cx
	cz = fS
	goto bu
bq:
	aR = 20
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	fW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fW + 1
	fX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12269(m, fX, fY, fZ, 17, 0)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	aU = -1
	goto J
E:
	am = 0
	Fn12269(m, am, am, am, 16, am)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	gD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gD + 1
	gE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12269(m, gE, gF, gG, 17, 0)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	T = -1
	goto p
o:
	T = -1
	goto p
aV:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cC = Fn12225(m, gf, cB, -1)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if cC == 0 {
		goto o
	}
	aW = cC
	goto aW
aX:
	gh = *(*int32)(unsafe.Add(a, uint32(q)))
	aX = 0
	ak = gh
bv:
	gi = *(*int32)(unsafe.Add(a, uint32(ak)))
	if gi != aV {
		goto bw
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if gj == aW {
		T = aX
		goto p
	}
bw:
	cD = aX + 2
	if cD < Q {
		aX = cD
		ak = ak + 8
		goto bv
	}
	goto aY
aZ:
	gk = *(*int32)(unsafe.Add(a, uint32(q)))
	cF = gk
	a0 = Q
	goto a2
a0:
	aY = 20
	goto a1
F:
	al = 0
	Fn12269(m, al, al, al, 16, al)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	gw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gw + cJ
	cK = *(*int32)(unsafe.Add(a, uint32(b)+180))
	gx = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = gx - cJ
	gy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12269(m, gy, gz, gA, 17, 0)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto o
a3:
	gq = *(*int32)(unsafe.Add(a, uint32(v)))
	a3 = cG
	cI = gq
	goto a6
a4:
	a1 = 20
	goto a5
H:
	an = 0
	Fn12269(m, an, an, an, 16, an)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	cO = -1
	goto bd
a9:
	gR = *(*int32)(unsafe.Add(a, uint32(k)))
	a6 = cL
	cN = gR
	goto bc
ba:
	a4 = 20
	goto bb
be:
	cQ = -1
	if cP != 24 {
		g = cQ
		h = c
		goto b
	}
	gX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gY = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[gY].(func(*base.Module, int32))(m, gX)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[g0].(func(*base.Module, int32))(m, f)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g = cQ
	h = c
	goto b
bf:
	g3 = Fn12285(m, 4)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = g3
	goto bg
bh:
	Fn13056(m, b)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = hb
	goto s
bi:
	cW = cV
	a7 = r + 1
	cX = cU
	cY = cT
bx:
	a8 = (cX + cW&255) * 9
	cZ = base.I32_rotl(a8+cY, int32(7)) * 5
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if c0 != 0 {
		cW = c0
		a7 = a7 + 1
		cX = a8
		cY = cZ
		goto bx
	}
	a9 = a8
	c1 = cZ
	goto bj
by:
	hj = *(*int32)(unsafe.Add(a, uint32(w)+16))
	s = hj
	goto f
I:
	goto by
bl:
	bg = w + 20
	goto bm
bn:
	hk = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(D))) = hk
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	W = r
	goto s
V:
	Fn12994(m, x, 8395421, 8443139)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn14398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, c0, t, c1, c2, c3, bc, c4, c5, bd, c6, c7, c8, c9, da, db int32
	var dc, y, dd, z, ab, de, be, ac, bf, ad, ae, af, df, bg, dg, ag int32
	var A, bh, bi, bj, ah, bk, bl, ai, aj, bm, bn, ak, al, bo, am, an int32
	var bp, ao, ap, bq, br, bs, bt, bu, bv, bw, bx, dh, aq, by, bz, ar int32
	var bA, as, at, bB, au, av, bC, aw, ax, bD, bE, h, B, di, dj, dk int32
	var bF, bG, dl, dm, dn, bH, do, d, dp, j, dq, C, dr, ds, dt, b int32
	var du, ay, dv, c, bI, bJ, D, E, dw, dx, n, o, g, az, bK, aA int32
	var bL, u, v, bM, bN, aB, bO, bP, aC, bQ, bR, bS, bT, bU, F, dy int32
	var bV, aD, bW, aE, bX, aF, bY, bZ, b0, b1, b2, G, b3, dz, H, b4 int32
	var b5, aG, aH, I, b6, b7, dA, J, b8, b9, dB, K, ca, cb, cc, cd int32
	var w, ce, dC, L, cf, aI, aJ, N, cg, ch, dD, O, ci, cj, dE, P int32
	var ck, cl, cm, k, cn, dF, dG, co, p, dH, dI, x, dJ, dK, aK, aL int32
	var cp, aM, dL, dM, dN, dO, aN, dP, q, dQ, dR, dS, aO, aP, dT, cq int32
	var cr, cs, ct, Q, aQ, R, aR, S, dU, T, cu, dV, cv, dW, aS, dX int32
	var cw, cx, cy, aT, aU, cz, dY, cA, cB, dZ, d0, aV, cC, cD, cE, l int32
	var aW, aX, cF, d1, d2, d3, aY, U, cG, V, r, W, X, aZ, cH, d4 int32
	var d5, d6, Y, a0, a1, cI, cJ, cK, cL, cM, a2, d7, d8, cN, cO, d9 int32
	var ea, cP, eb, ec, ed, cQ, ee, ef, e, f, a3, a4, eg, cR, cS, eh int32
	var cT, a5, ei, Z, cU, aa, a6, a7, cV, cW, ej, ek, a8, a9, ba, cX int32
	var el, em, bb, en, eo, cY, cZ, s int32
	i = 0
	c0 = m.G0
	t = c0 - 128
	m.G0 = t
	c1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if c1 <= i {
		goto u
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	bc = c3 & 1
v:
	if bc == 0 {
		goto w
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 2097151 < c7 {
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if c8&4 != 0 {
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c9&4 != 0 {
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if da&4 == 0 {
		goto f
	}
g:
	db = Fn14399(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db == 0 {
		s = i
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < y {
		goto x
	}
	bf = y
y:
	if bf == 0 {
		goto z
	}
A:
	s = 1
d:
	m.G0 = t + 128
	return s
u:
	bc = 0
	goto v
w:
	Fn15026(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn15027(m, 8979988, 327, 8456805)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bd = 0
	Fn15028(m, 3, 102, bd, bd)
	a = m.M
	c6 = m.ExcPending
	if c6 == 0 {
		s = i
		goto d
	}
a:
	return 0
f:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = ae - 1
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if df&4 != 0 {
		goto B
	}
	if ae == 0 {
		goto C
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(dh+af<<2)))
	by = 0
	bz = 16
	ar = int32(uint32(aq) >> (uint(bz) % 32))
	if ar != 0 {
		goto D
	}
	bA = by
E:
	if ar != 0 {
		goto F
	}
	as = aq
G:
	at = int32(uint32(as) >> 8)
	if at != 0 {
		goto H
	}
	bB = 0
I:
	if at != 0 {
		goto J
	}
	au = as
K:
	av = int32(uint32(au) >> 4)
	if av != 0 {
		goto L
	}
	bC = 0
M:
	if av != 0 {
		goto N
	}
	aw = au
O:
	ax = int32(uint32(aw) >> 2)
	if ax != 0 {
		goto P
	}
	bD = 0
Q:
	if ax != 0 {
		goto R
	}
	bE = aw
S:
	h = af<<5 | base.B2i32(aq != by) | bA | bB | bC | bD + base.B2i32(1 < uint32(bE))
h:
	if h == 0 {
		goto T
	}
	Fn14384(m, l4)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bH = Fn14386(m, l4)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	d = Fn14386(m, l4)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	j = Fn14386(m, l4)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	if j == 0 {
		e = i
		f = i
		goto b
	}
	if l5 == 0 {
		goto U
	}
	b = l5
V:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if du == 0 {
		goto W
	}
X:
	dF = Fn14451(m, j, l1, l3, l4)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF != 0 {
		co = j
		goto i
	}
	e = 0
	f = b
b:
	if l5 != 0 {
		cR = e
		goto Y
	}
	a3 = e
	a4 = f
j:
	Fn14472(m, a4)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	cR = a3
Y:
	if l4 != 0 {
		goto Z
	}
k:
	s = cR
	goto d
x:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y
	ab = dd + y<<2 - 4
aa:
	de = *(*int32)(unsafe.Add(a, uint32(ab)))
	if de != 0 {
		ac = z
		goto ab
	}
	be = 1
	if be < z {
		z = z - be
		ab = ab - 4
		goto aa
	}
	ac = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	bf = ac
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto A
B:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < bg {
		goto ac
	}
	bw = ad
ad:
	if ae != 0 {
		goto ae
	}
	bx = 0
af:
	h = bx
	goto h
ac:
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = dg
	A = af
	bh = ad
	bi = bg
	bj = ad
ag:
	if A != 0 {
		goto ah
	}
	ah = -1
ai:
	bk = 0
	bl = 16
	ai = *(*int32)(unsafe.Add(a, uint32(ag)))
	aj = int32(uint32(ai) >> (uint(bl) % 32))
	if aj != 0 {
		goto aj
	}
	bm = bk
ak:
	bn = 0
	if aj != 0 {
		goto al
	}
	ak = ai
am:
	al = int32(uint32(ak) >> 8)
	if al != 0 {
		goto an
	}
	bo = bn
ao:
	if al != 0 {
		goto ap
	}
	am = ak
aq:
	an = int32(uint32(am) >> 4)
	if an != 0 {
		goto ar
	}
	bp = 0
as:
	if an != 0 {
		goto at
	}
	ao = am
au:
	ap = int32(uint32(ao) >> 2)
	if ap != 0 {
		goto av
	}
	bq = 0
aw:
	if ap != 0 {
		goto ax
	}
	br = ao
ay:
	if A != 0 {
		goto az
	}
	bs = bm | base.B2i32(ai != bn) | bo | bp | bq + base.B2i32(1 < uint32(br))
aA:
	bt = (ah^-1)&32 + bh + bs
	bu = 1
	bv = bi - bu
	if bv != 0 {
		ag = ag + 4
		A = A - bu
		bh = bt
		bi = bv
		bj = ah
		goto ag
	}
	bw = bt
	goto ad
ah:
	ah = bj
	goto ai
aj:
	bm = bl
	goto ak
al:
	ak = aj
	goto am
an:
	bo = 8
	goto ao
ap:
	am = al
	goto aq
ar:
	bp = 4
	goto as
at:
	ao = an
	goto au
av:
	bq = 2
	goto aw
ax:
	br = ap
	goto ay
az:
	bs = bk
	goto aA
ae:
	bx = bw
	goto af
C:
	h = 0
	goto h
D:
	bA = bz
	goto E
F:
	as = ar
	goto G
H:
	bB = 8
	goto I
J:
	au = at
	goto K
L:
	bC = 4
	goto M
N:
	aw = av
	goto O
P:
	bD = 2
	goto Q
R:
	bE = ax
	goto S
T:
	B = 1
	di = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if di == B {
		goto aB
	}
aC:
	bF = 0
aD:
	if bF != 0 {
		goto aE
	}
	dl = Fn14415(m, l0, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	s = dl
	goto d
aB:
	dj = *(*int32)(unsafe.Add(a, uint32(l3)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if dk == B {
		bF = B
		goto aD
	}
	goto aC
aE:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bG
	s = B
	goto d
U:
	C = Fn14471(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if C == 0 {
		goto aF
	}
	ds = Fn14473(m, C, l3, l4)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds == 0 {
		a3 = i
		a4 = C
		goto j
	}
	b = C
	goto V
aF:
	a3 = i
	a4 = 0
	goto j
i:
	p = 0
	dH = Fn14470(m, j, co, b, l4)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH == 0 {
		e = p
		f = b
		goto b
	}
	if 671 < h {
		x = 6
		goto e
	}
	if 239 < h {
		x = 5
		goto e
	}
	if 79 < h {
		x = 4
		goto e
	}
	if h < 24 {
		aN = 1
		goto aG
	}
	x = 3
e:
	dJ = Fn14466(m, bH, j, j, b, l4)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ == 0 {
		e = p
		f = b
		goto b
	}
	aK = t
	aL = 2
aH:
	cp = aK + 4
	aM = Fn14386(m, l4)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = aM
	if aM == 0 {
		e = p
		f = b
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aK)))
	dN = Fn14466(m, aM, dM, bH, b, l4)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN == 0 {
		e = p
		f = b
		goto b
	}
	if int32(uint32(aL)>>(uint(x-1)%32)) == 0 {
		aK = cp
		aL = aL + 1
		goto aH
	}
	aN = x
aG:
	dP = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+q<<2-4)))
	if dQ < 0 {
		goto aI
	}
	dZ = Fn14470(m, d, 23346280, b, l4)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ == 0 {
		e = p
		f = b
		goto b
	}
aJ:
	aV = h - 1
	cC = 0
aK:
	cD = 1
	cE = cC & cD
	l = aV
	aW = aV - cD
aL:
	aX = 0
	if l < aX {
		aY = aX
		goto l
	}
	cF = int32(uint32(l) >> 5)
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d1 <= cF {
		aY = aX
		goto l
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+cF<<2)))
	aY = int32(uint32(d3)>>(uint(l)%32)) & 1
l:
	if aY != 0 {
		goto aM
	}
	if cE == 0 {
		goto m
	}
	d7 = Fn14466(m, d, d, d, b, l4)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 != 0 {
		goto m
	}
	e = 0
	f = b
	goto b
W:
	ay = 0
	dv = m.G0
	c = dv - 16
	if l3 != 0 {
		goto aN
	}
	bI = ay
aO:
	if bI == 0 {
		goto aP
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if dw&4 == 0 {
		goto aQ
	}
aR:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if n < o {
		goto aS
	}
	g = o
aT:
	if g <= 0 {
		G = ay
		goto aU
	}
	az = E
	bK = ay
	aA = D
	bL = g
aV:
	u = *(*int32)(unsafe.Add(a, uint32(az)))
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	bM = u ^ v
	bN = 31
	aB = (u - v ^ v | bM ^ u) >> (uint(bN) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	bO = -1
	bP = aB ^ bO
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bP
	aC = (v ^ (u ^ (v - u) | bM)) >> (uint(bN) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC
	bQ = aC ^ bO
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bQ
	bR = 1
	bS = bQ&(aB|bK&bP) | aC&bR
	bT = 4
	bU = bL - bR
	if bU != 0 {
		az = az + bT
		bK = bS
		aA = aA + bT
		bL = bU
		goto aV
	}
	G = bS
aU:
	if n <= o {
		w = G
		goto n
	}
	b3 = n - g
	if b3&1 != 0 {
		goto aW
	}
	aG = G
	aH = g
aX:
	if b3 == 1 {
		w = aG
		goto n
	}
	I = E + aH<<2
	b6 = n - aH
	b7 = aG
aY:
	dA = *(*int32)(unsafe.Add(a, uint32(I)))
	if dA != 0 {
		goto aZ
	}
	J = -1
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	b8 = -1
	b9 = J ^ b8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b9
	dB = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if dB != 0 {
		goto a1
	}
	K = b8
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	ca = K ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ca
	cb = 1
	cc = ca&cb | K&(b9&cb|b7&J)
	cd = b6 - 2
	if cd != 0 {
		I = I + 8
		b6 = cd
		b7 = cc
		goto aY
	}
	w = cc
n:
	if o <= n {
		k = w
		goto c
	}
	ce = o - g
	if ce&1 != 0 {
		goto a3
	}
	aI = w
	aJ = g
a4:
	if ce == 1 {
		k = aI
		goto c
	}
	N = D + aJ<<2
	cg = o - aJ
	ch = aI
a5:
	dD = *(*int32)(unsafe.Add(a, uint32(N)))
	if dD != 0 {
		goto a6
	}
	O = -1
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	ci = -1
	cj = O ^ ci
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cj
	dE = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if dE != 0 {
		goto a8
	}
	P = ci
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	ck = P ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ck
	cl = ck | P&(cj|ch&O)
	cm = cg - 2
	if cm != 0 {
		N = N + 8
		cg = cm
		ch = cl
		goto a5
	}
	k = cl
c:
	cn = k
ba:
	if cn < 0 {
		co = l1
		goto i
	}
	goto X
aN:
	bI = l1
	goto aO
aP:
	bJ = 0
	cn = base.B2i32(l3 == bJ) - base.B2i32(l1 == bJ)
	goto ba
bb:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bV = F - dy
	if bV != 0 {
		k = bV
		goto c
	}
	aD = 0
	if F <= aD {
		k = aD
		goto c
	}
	bW = F<<2 - 4
	aE = bW + D
	bX = F + 1
	aF = E + bW
bc:
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bY == bZ {
		goto bd
	}
	if uint32(bZ) < uint32(bY) {
		goto be
	}
	b2 = -1
bf:
	k = b2
	goto c
aQ:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if dx&4 == 0 {
		goto bb
	}
	goto aR
aS:
	g = n
	goto aT
bd:
	b0 = 4
	b1 = bX - 1
	if 2 <= b1 {
		aE = aE - b0
		bX = b1
		aF = aF - b0
		goto bc
	}
	k = aD
	goto c
be:
	b2 = 1
	goto bf
aW:
	dz = *(*int32)(unsafe.Add(a, uint32(E+g<<2)))
	if dz != 0 {
		goto bg
	}
	H = -1
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	b4 = H ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b4
	b5 = 1
	aG = b4&b5 | H&G
	aH = g + b5
	goto aX
bg:
	H = 0
	goto bh
aZ:
	J = 0
	goto a0
a1:
	K = 0
	goto a2
a3:
	dC = *(*int32)(unsafe.Add(a, uint32(D+g<<2)))
	if dC != 0 {
		goto bi
	}
	L = -1
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	cf = L ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cf
	aI = cf | L&w
	aJ = g + 1
	goto a4
bi:
	L = 0
	goto bj
a6:
	O = 0
	goto a7
a8:
	P = 0
	goto a9
aI:
	dR = Fn14412(m, d, q)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR == 0 {
		e = p
		f = b
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(l3)))
	dT = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0 - dT
	if q < 2 {
		goto o
	}
	cq = q - 1
	cr = 3
	cs = cq & cr
	if uint32(cr) <= uint32(q-2) {
		goto bk
	}
	cx = 1
bl:
	cy = cx << 2
	aT = aP + cy
	aU = cy + aO
	cz = cs
bm:
	dY = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = dY ^ -1
	cA = 4
	cB = cz - 1
	if cB != 0 {
		aT = aT + cA
		aU = aU + cA
		cz = cB
		goto bm
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	goto aJ
bk:
	ct = 0
	Q = ct
	aQ = ct
bn:
	R = Q + aO
	aR = 4
	S = Q + aP
	dU = *(*int32)(unsafe.Add(a, uint32(S+aR)))
	T = -1
	*(*int32)(unsafe.Add(a, uint32(R+aR))) = dU ^ T
	cu = 8
	dV = *(*int32)(unsafe.Add(a, uint32(S+cu)))
	*(*int32)(unsafe.Add(a, uint32(R+cu))) = dV ^ T
	cv = 12
	dW = *(*int32)(unsafe.Add(a, uint32(S+cv)))
	*(*int32)(unsafe.Add(a, uint32(R+cv))) = dW ^ T
	aS = 16
	dX = *(*int32)(unsafe.Add(a, uint32(S+aS)))
	*(*int32)(unsafe.Add(a, uint32(R+aS))) = dX ^ T
	cw = aQ + aR
	if cq&-4 != cw {
		Q = Q + aS
		aQ = cw
		goto bn
	}
	if cs == 0 {
		goto o
	}
	cx = aQ + 5
	goto bl
bo:
	ee = Fn14468(m, l0, d, b, l4)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	e = base.B2i32(ee != 0)
	f = b
	goto b
p:
	goto bo
q:
	eb = *(*int32)(unsafe.Add(a, uint32(t+cM<<2)))
	ec = Fn14466(m, d, d, eb, b, l4)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec == 0 {
		goto bp
	}
	cQ = l + (a2 ^ -1)
	if 0 <= cQ {
		aV = cQ
		cC = 1
		goto aK
	}
	goto p
bq:
	cO = a2 + 1
br:
	d9 = Fn14466(m, d, d, d, b, l4)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 != 0 {
		goto bs
	}
	e = 0
	f = b
	goto b
aM:
	U = 0
	if base.B2i32(uint32(aN) < 2) == U {
		goto bt
	}
	cM = U
	a2 = U
bu:
	if cE == 0 {
		goto q
	}
	goto bq
bt:
	cG = 1
	V = cG
	r = aW
	W = U
	X = cG
bv:
	if 0 <= r {
		goto bw
	}
	cK = W
	cL = X
bx:
	cM = cL >> 1
	a2 = cK
	goto bu
bw:
	aZ = 0
	if r < aZ {
		Y = aZ
		goto r
	}
	cH = int32(uint32(r) >> 5)
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d4 <= cH {
		Y = aZ
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+cH<<2)))
	Y = int32(uint32(d6)>>(uint(r)%32)) & 1
r:
	if Y != 0 {
		goto by
	}
	a0 = X
bz:
	if Y != 0 {
		goto bA
	}
	a1 = W
bB:
	cI = 1
	cJ = V + cI
	if aN != cJ {
		V = cJ
		r = r - cI
		W = a1
		X = a0
		goto bv
	}
	cK = a1
	cL = a0
	goto bx
by:
	a0 = int32(int64(X<<(uint(V-W)%32)) | int64(int32(1)))
	goto bz
bA:
	a1 = V
	goto bB
m:
	cN = 1
	if l != 0 {
		l = l - cN
		aW = aW - cN
		goto aL
	}
	goto p
bs:
	cP = cO - 1
	if cP != 0 {
		cO = cP
		goto br
	}
	goto q
bp:
	e = 0
	f = b
	goto b
Z:
	cS = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if cS != 0 {
		goto bC
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	cT = eh - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = cT
	a5 = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	ei = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(ei+cT<<2)))
	if uint32(a5) <= uint32(Z) {
		goto s
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	aa = a5 - Z
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = cU - aa
	a6 = 1
	a7 = (cU - a6) & 15
	if aa&a6 == 0 {
		a8 = aa
		a9 = a7
		goto t
	}
	cV = 1
	cW = aa - cV
	if a7 != 0 {
		a8 = cW
		a9 = a7 - cV
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ek
	a8 = cW
	a9 = 15
t:
	if a5 == Z+a6 {
		goto s
	}
	ba = a9
	cX = a8
bD:
	if ba == 0 {
		goto bE
	}
	bb = ba - 1
bF:
	if bb != 0 {
		goto bG
	}
	en = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eo
	cY = 15
bH:
	cZ = cX - 2
	if cZ != 0 {
		ba = cY
		cX = cZ
		goto bD
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = Z
	goto k
bC:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = cS - 1
	goto k
bE:
	el = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	em = *(*int32)(unsafe.Add(a, uint32(el)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = em
	bb = 15
	goto bF
bG:
	cY = bb - 1
	goto bH
}
func Fn14399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, dO, c, dP, dQ, dR, bo, dS, dT, bp, dU, e, dV, dW, v, R int32
	var dX, dY, dZ, bq, br, d0, d1, d2, S, d3, d4, d5, s, d6, ar, d7 int32
	var f, bs, bt, T, U, d8, d9, w, x, p, as, bu, at, bv, H, I int32
	var bw, bx, au, by, bz, av, bA, bB, bC, bD, bE, V, ea, bF, aw, bG int32
	var ax, bH, ay, bI, bJ, bK, bL, bM, W, bN, eb, X, bO, bP, az, aA int32
	var Y, bQ, bR, ec, Z, bS, bT, ed, aa, bU, bV, bW, bX, J, bY, ee int32
	var ab, bZ, aB, aC, ac, b0, b1, ef, ad, b2, b3, eg, ae, b4, b5, b6 int32
	var t, b7, aD, eh, ei, ej, b8, b9, o, ca, cb, b, cc, g, cd, ce int32
	var aE, ek, h, q, r, cf, i, aF, aG, aH, aI, af, el, em, cg, ch int32
	var ci, ag, aJ, ah, ai, cj, en, aj, eo, ep, ck, eq, cl, cm, cn, aK int32
	var aL, co, er, cp, cq, es, et, u, eu, ev, cr, y, cs, ct, cu, aM int32
	var aN, z, A, cv, ew, cw, ex, ey, ez, aO, cx, cy, aP, aQ, aR, cz int32
	var eA, cA, cB, K, cC, cD, aS, B, C, cE, cF, eB, cG, eC, eD, eE int32
	var cH, aT, cI, cJ, aU, aV, aW, cK, eF, cL, cM, eG, eH, cN, L, cO int32
	var cP, cQ, cR, aX, D, E, cS, cT, eI, cU, eJ, eK, eL, cV, aY, cW int32
	var cX, aZ, a0, a1, cY, eM, cZ, c0, c1, c2, a2, c3, ak, a3, c4, eN int32
	var eO, c5, N, c6, c7, c8, F, G, c9, da, eP, db, eQ, eR, eS, dc int32
	var a4, dd, de, df, a5, a6, dg, eT, dh, di, dj, dk, eU, dl, al, dm int32
	var am, dn, do, dp, a7, dq, dr, eV, O, ds, eW, eX, a8, eY, eZ, dt int32
	var a9, e0, e1, du, an, dv, ao, dw, dx, dy, ba, dz, dA, e2, P, e3 int32
	var e4, dB, e5, e6, j, k, l, n, bb, bc, bd, be, bf, e7, dC, bg int32
	var dD, dE, e8, e9, dF, fa, dG, bh, fb, ap, dH, aq, bi, bj, dI, dJ int32
	var fc, fd, bk, bl, bm, dK, fe, ff, bn, fg, fh, dL, dM, Q int32
	var dN int64
	d = 0
	dO = m.G0
	c = dO - 48
	m.G0 = c
	dP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dP <= d {
		goto v
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bo = dR & 1
w:
	if bo == 0 {
		goto x
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 2097152 <= e {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if v == 0 {
		goto z
	}
	Fn14384(m, l4)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if l5 != 0 {
		s = l5
		goto h
	}
	S = Fn14471(m)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if S == 0 {
		goto A
	}
	d4 = Fn14473(m, S, l3, l4)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if d4 != 0 {
		s = S
		goto h
	}
	bb = S
	bc = d
	bd = d
	be = d
	bf = d
i:
	Fn14472(m, bb)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	dC = bc
	bg = bd
	dD = be
	dE = bf
B:
	if bg != 0 {
		goto C
	}
D:
	if l4 != 0 {
		goto E
	}
j:
	Q = dC
d:
	m.G0 = c + 48
	return Q
v:
	bo = 0
	goto w
x:
	Fn15026(m)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	Fn15027(m, 8979988, 622, 8626618)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bp = 0
	Fn15028(m, 3, 102, bp, bp)
	a = m.M
	dU = m.ExcPending
	if dU == 0 {
		Q = d
		goto d
	}
a:
	return 0
y:
	dV = Fn14398(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	Q = dV
	goto d
z:
	R = 1
	dX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dX == R {
		goto F
	}
G:
	bq = 0
H:
	if bq != 0 {
		goto I
	}
	d0 = Fn14415(m, l0, 1)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	Q = d0
	goto d
F:
	dY = *(*int32)(unsafe.Add(a, uint32(l3)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if dZ == R {
		bq = R
		goto H
	}
	goto G
I:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = br
	Q = R
	goto d
h:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d6 != 0 {
		goto k
	}
	ar = 0
	d7 = m.G0
	f = d7 - 16
	if l3 != 0 {
		goto J
	}
	bs = ar
K:
	if bs == 0 {
		goto L
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if d8&4 == 0 {
		goto M
	}
N:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if w < x {
		goto O
	}
	p = x
P:
	if p <= 0 {
		W = ar
		goto Q
	}
	as = U
	bu = ar
	at = T
	bv = p
R:
	H = *(*int32)(unsafe.Add(a, uint32(as)))
	I = *(*int32)(unsafe.Add(a, uint32(at)))
	bw = H ^ I
	bx = 31
	au = (H - I ^ I | bw ^ H) >> (uint(bx) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	by = -1
	bz = au ^ by
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bz
	av = (I ^ (H ^ (I - H) | bw)) >> (uint(bx) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = av
	bA = av ^ by
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bA
	bB = 1
	bC = bA&(au|bu&bz) | av&bB
	bD = 4
	bE = bv - bB
	if bE != 0 {
		as = as + bD
		bu = bC
		at = at + bD
		bv = bE
		goto R
	}
	W = bC
Q:
	if w <= x {
		J = W
		goto l
	}
	bN = w - p
	if bN&1 != 0 {
		goto S
	}
	az = W
	aA = p
T:
	if bN == 1 {
		J = az
		goto l
	}
	Y = U + aA<<2
	bQ = w - aA
	bR = az
U:
	ec = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ec != 0 {
		goto V
	}
	Z = -1
W:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	bS = -1
	bT = Z ^ bS
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bT
	ed = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if ed != 0 {
		goto X
	}
	aa = bS
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	bU = aa ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bU
	bV = 1
	bW = bU&bV | aa&(bT&bV|bR&Z)
	bX = bQ - 2
	if bX != 0 {
		Y = Y + 8
		bQ = bX
		bR = bW
		goto U
	}
	J = bW
l:
	if x <= w {
		t = J
		goto c
	}
	bY = x - p
	if bY&1 != 0 {
		goto Z
	}
	aB = J
	aC = p
aa:
	if bY == 1 {
		t = aB
		goto c
	}
	ac = T + aC<<2
	b0 = x - aC
	b1 = aB
ab:
	ef = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ef != 0 {
		goto ac
	}
	ad = -1
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ad
	b2 = -1
	b3 = ad ^ b2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b3
	eg = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if eg != 0 {
		goto ae
	}
	ae = b2
af:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae
	b4 = ae ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b4
	b5 = b4 | ae&(b3|b1&ad)
	b6 = b0 - 2
	if b6 != 0 {
		ac = ac + 8
		b0 = b6
		b1 = b5
		goto ab
	}
	t = b5
c:
	b7 = t
ag:
	if 0 <= b7 {
		goto k
	}
	b8 = l1
ah:
	if 29 < v {
		o = 6
		goto g
	}
	if 9 < v {
		o = 5
		goto g
	}
	if 2 < v {
		o = 4
		goto g
	}
	if v <= 0 {
		goto ai
	}
	b9 = 3
aj:
	o = b9
g:
	ca = 1
	cb = e << (uint(ca) % 32)
	b = ca << (uint(o) % 32)
	if b < cb {
		goto ak
	}
	cc = b
al:
	g = int32(int64(e<<(uint(o)%32))+int64(cc)) << 2
	cd = g - -64
	if g <= 3071 {
		goto am
	}
	aE = Fn15905(m, cd, 8979988, 730)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if aE != 0 {
		h = aE
		q = aE
		goto m
	}
	j = d
	k = d
	l = g
	n = 0
b:
	if l5 != 0 {
		dC = j
		bg = k
		dD = l
		dE = n
		goto B
	}
	bb = s
	bc = j
	bd = k
	be = l
	bf = n
	goto i
A:
	bb = 0
	bc = d
	bd = d
	be = d
	bf = d
	goto i
k:
	aD = Fn14386(m, l4)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if aD == 0 {
		j = d
		k = d
		l = d
		n = d
		goto b
	}
	ei = Fn14451(m, aD, l1, l3, l4)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei == 0 {
		j = d
		k = d
		l = d
		n = d
		goto b
	}
	b8 = aD
	goto ah
J:
	bs = l1
	goto K
L:
	bt = 0
	b7 = base.B2i32(l3 == bt) - base.B2i32(l1 == bt)
	goto ag
an:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bF = V - ea
	if bF != 0 {
		t = bF
		goto c
	}
	aw = 0
	if V <= aw {
		t = aw
		goto c
	}
	bG = V<<2 - 4
	ax = bG + T
	bH = V + 1
	ay = U + bG
ao:
	bI = *(*int32)(unsafe.Add(a, uint32(ay)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bI == bJ {
		goto ap
	}
	if uint32(bJ) < uint32(bI) {
		goto aq
	}
	bM = -1
ar:
	t = bM
	goto c
M:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if d9&4 == 0 {
		goto an
	}
	goto N
O:
	p = w
	goto P
ap:
	bK = 4
	bL = bH - 1
	if 2 <= bL {
		ax = ax - bK
		bH = bL
		ay = ay - bK
		goto ao
	}
	t = aw
	goto c
aq:
	bM = 1
	goto ar
S:
	eb = *(*int32)(unsafe.Add(a, uint32(U+p<<2)))
	if eb != 0 {
		goto as
	}
	X = -1
at:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	bO = X ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bO
	bP = 1
	az = bO&bP | X&W
	aA = p + bP
	goto T
as:
	X = 0
	goto at
V:
	Z = 0
	goto W
X:
	aa = 0
	goto Y
Z:
	ee = *(*int32)(unsafe.Add(a, uint32(T+p<<2)))
	if ee != 0 {
		goto au
	}
	ab = -1
av:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ab
	bZ = ab ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bZ
	aB = bZ | ab&J
	aC = p + 1
	goto aa
au:
	ab = 0
	goto av
ac:
	ad = 0
	goto ad
ae:
	ae = 0
	goto af
ai:
	b9 = 1
	goto aj
ak:
	cc = cb
	goto al
m:
	r = h & 63
	cf = 64 - r
	i = h + cf
	if g != 0 {
		goto aw
	}
ax:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	dN = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = dN
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dN
	aG = e << 2
	aH = aG << (uint(o) % 32)
	aI = int32(int64(i) + int64(aH))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG + aI
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	el = *(*int32)(unsafe.Add(a, uint32(af+aG-4)))
	if el < aF {
		goto ay
	}
	es = Fn14470(m, c+28, 23346280, s, l4)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es != 0 {
		goto n
	}
	j = 0
	k = i
	l = g
	n = q
	goto b
am:
	ce = c - (cd+15)&-16
	m.G0 = ce
	h = ce
	q = d
	goto m
aw:
	base.MemoryFill(m, i, int32(0), g)
	goto ax
n:
	u = 0
	eu = Fn14470(m, c+8, b8, s, l4)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu == 0 {
		j = u
		k = i
		l = g
		n = q
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if e < cr {
		goto az
	}
	y = cr
aA:
	if y <= 0 {
		goto o
	}
	cs = y & 3
	ct = 0
	cu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 4 <= uint32(y) {
		goto aB
	}
	cx = ct
	cy = d
aC:
	aP = 2
	aQ = cu + cx<<(uint(aP)%32)
	aR = cy<<(uint(aP)%32) - r + h - -64
	cz = cs
aD:
	eA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = eA
	cA = cz - 1
	if cA != 0 {
		aQ = aQ + 4
		aR = aR + b<<(uint(aP)%32)
		cz = cA
		goto aD
	}
o:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e < cB {
		goto aE
	}
	K = cB
aF:
	if K <= 0 {
		goto p
	}
	cC = K & 3
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(K) < 4 {
		goto aG
	}
	aS = 68
	B = h - r
	C = cD
	cE = 0
	cF = 1
aH:
	eB = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B+68))) = eB
	cG = 4
	eC = *(*int32)(unsafe.Add(a, uint32(C+cG)))
	*(*int32)(unsafe.Add(a, uint32(B+(b<<2+aS)))) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(C+8)))
	*(*int32)(unsafe.Add(a, uint32(B+(b<<3+aS)))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*int32)(unsafe.Add(a, uint32(B+(b*12+aS)))) = eE
	cH = int32(int64(int32(int64(int32(int64(int32(int64(b)+int64(cF)))+int64(b)))+int64(b))) + int64(b))
	aT = cE + cG
	if K&2147483644 != aT {
		B = B + b<<4
		C = C + 16
		cE = aT
		cF = cH
		goto aH
	}
	if cC == 0 {
		goto p
	}
	cI = aT
	cJ = cH
aI:
	aU = 2
	aV = cD + cI<<(uint(aU)%32)
	aW = cJ<<(uint(aU)%32) - r + h - -64
	cK = cC
aJ:
	eF = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = eF
	cL = cK - 1
	if cL != 0 {
		aV = aV + 4
		aW = aW + b<<(uint(aU)%32)
		cK = cL
		goto aJ
	}
p:
	if 2 <= uint32(o) {
		goto aK
	}
aL:
	dj = v << 5
	dk = 1
	eU = base.I32_rem_s(dj-dk, o)
	dl = eU + dk
	al = dj - dl
	dm = 0
	am = base.I32_div_s(al, int32(32))
	if al < -31 {
		O = dm
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dn <= am {
		O = dm
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(l2)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+am<<2)))
	a7 = al - am<<5
	if a7 == 0 {
		O = dp
		goto e
	}
	dq = int32(uint32(dp) >> (uint(a7) % 32))
	dr = am + 1
	if dn <= dr {
		O = dq
		goto e
	}
	eV = *(*int32)(unsafe.Add(a, uint32(do+dr<<2)))
	O = int32(int64(eV<<(uint(32-a7)%32)) | int64(dq))
e:
	ds = -1
	eW = Fn14401(m, c+28, e, i, O&int32(int64(ds<<(uint(dl)%32))^int64(ds)), o)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if eW == 0 {
		j = u
		k = i
		l = g
		n = q
		goto b
	}
	a8 = al
aM:
	if a8 <= 0 {
		goto aN
	}
	dt = o
aO:
	a9 = c + 28
	e0 = Fn14466(m, a9, a9, a9, s, l4)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 == 0 {
		j = u
		k = i
		l = g
		n = q
		goto b
	}
	du = dt - 1
	if du != 0 {
		dt = du
		goto aO
	}
	an = a8 - o
	dv = 0
	ao = base.I32_div_s(an, int32(32))
	if an < -31 {
		P = dv
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dw <= ao {
		P = dv
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l2)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+ao<<2)))
	ba = an - ao<<5
	if ba == 0 {
		P = dy
		goto f
	}
	dz = int32(uint32(dy) >> (uint(ba) % 32))
	dA = ao + 1
	if dw <= dA {
		P = dz
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(dx+dA<<2)))
	P = int32(int64(e2<<(uint(32-ba)%32)) | int64(dz))
f:
	e3 = Fn14401(m, c+8, e, i, P&(b-1), o)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 == 0 {
		j = u
		k = i
		l = g
		n = q
		goto b
	}
	dB = c + 28
	e5 = Fn14466(m, dB, dB, c+8, s, l4)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 != 0 {
		a8 = an
		goto aM
	}
	j = u
	k = i
	l = g
	n = q
	goto b
ay:
	em = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0 - em
	if e < 2 {
		goto q
	}
	cg = e - 1
	ch = 3
	ci = cg & ch
	if uint32(ch) <= uint32(e-2) {
		goto aP
	}
	cm = 1
aQ:
	cn = cm << 2
	aK = af + cn
	aL = int32(int64(cn)+int64(aH)) - r + h - -64
	co = ci
aR:
	er = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = er ^ -1
	cp = 4
	cq = co - 1
	if cq != 0 {
		aK = aK + cp
		aL = aL + cp
		co = cq
		goto aR
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	goto n
aP:
	ag = 0
	aJ = d
aS:
	ah = ag + (h + (aH - r))
	ai = ag + af
	cj = 4
	en = *(*int32)(unsafe.Add(a, uint32(ai+cj)))
	aj = -1
	*(*int32)(unsafe.Add(a, uint32(ah+68))) = en ^ aj
	eo = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	*(*int32)(unsafe.Add(a, uint32(ah+72))) = eo ^ aj
	ep = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	*(*int32)(unsafe.Add(a, uint32(ah+76))) = ep ^ aj
	ck = 16
	eq = *(*int32)(unsafe.Add(a, uint32(ai+ck)))
	*(*int32)(unsafe.Add(a, uint32(ah+80))) = eq ^ aj
	cl = aJ + cj
	if cg&-4 != cl {
		ag = ag + ck
		aJ = cl
		goto aS
	}
	if ci == 0 {
		goto q
	}
	cm = aJ + 5
	goto aQ
az:
	y = e
	goto aA
aB:
	aM = 2
	aN = -64
	z = h - r
	A = cu
	cv = ct
aT:
	ew = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z - -64))) = ew
	cw = 4
	ex = *(*int32)(unsafe.Add(a, uint32(A+cw)))
	*(*int32)(unsafe.Add(a, uint32(z+(b<<(uint(aM)%32)-aN)))) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(A+8)))
	*(*int32)(unsafe.Add(a, uint32(z+(b<<3-aN)))) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(z+(b*12-aN)))) = ez
	aO = cv + cw
	if y&2147483644 != aO {
		z = z + b<<4
		A = A + 16
		cv = aO
		goto aT
	}
	if cs == 0 {
		goto o
	}
	cx = aO
	cy = b * (int32(uint32(y)>>(uint(aM)%32)) & 536870911) << (uint(aM) % 32)
	goto aC
aE:
	K = e
	goto aF
aG:
	cI = 0
	cJ = 1
	goto aI
aK:
	cM = c + 8
	eG = Fn14466(m, c+28, cM, cM, s, l4)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		j = u
		k = i
		l = g
		n = q
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if e < cN {
		goto aU
	}
	L = cN
aV:
	if L <= 0 {
		goto r
	}
	cO = L & 3
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cR = 2
	if 4 <= uint32(L) {
		goto aW
	}
	cW = cP
	cX = cR
aX:
	aZ = 2
	a0 = cQ + cW<<(uint(aZ)%32)
	a1 = cX<<(uint(aZ)%32) - r + h - -64
	cY = cO
aY:
	eM = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = eM
	cZ = cY - 1
	if cZ != 0 {
		a0 = a0 + 4
		a1 = a1 + b<<(uint(aZ)%32)
		cY = cZ
		goto aY
	}
r:
	c0 = 4
	if uint32(b) <= uint32(c0) {
		goto aZ
	}
	c1 = b
a0:
	c2 = b << 2
	a2 = 76
	c3 = 3
	ak = c3
	a3 = h - r
a1:
	c4 = c + 28
	eN = Fn14466(m, c4, c+8, c4, s, l4)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN == 0 {
		j = u
		k = i
		l = g
		n = q
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if e < c5 {
		goto a2
	}
	N = c5
a3:
	if N <= 0 {
		goto s
	}
	c6 = N & 3
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 4 <= uint32(N) {
		goto a4
	}
	dd = c7
	de = ak
a5:
	df = 2
	a5 = h + cf + de<<(uint(df)%32)
	a6 = c8 + dd<<(uint(df)%32)
	dg = c6
a6:
	eT = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = eT
	dh = dg - 1
	if dh != 0 {
		a5 = a5 + c2
		a6 = a6 + 4
		dg = dh
		goto a6
	}
s:
	di = ak + 1
	if di != c1 {
		ak = di
		a3 = a3 + 4
		goto a1
	}
	goto aL
aU:
	L = e
	goto aV
aW:
	aX = 72
	D = h - r
	E = cQ
	cS = cP
	cT = cR
a7:
	eI = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D+72))) = eI
	cU = 4
	eJ = *(*int32)(unsafe.Add(a, uint32(E+cU)))
	*(*int32)(unsafe.Add(a, uint32(D+(b<<2+aX)))) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(E+8)))
	*(*int32)(unsafe.Add(a, uint32(D+(b<<3+aX)))) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(D+(b*12+aX)))) = eL
	cV = int32(int64(int32(int64(int32(int64(int32(int64(b)+int64(cT)))+int64(b)))+int64(b))) + int64(b))
	aY = cS + cU
	if L&2147483644 != aY {
		D = D + b<<4
		E = E + 16
		cS = aY
		cT = cV
		goto a7
	}
	if cO == 0 {
		goto r
	}
	cW = aY
	cX = cV
	goto aX
aZ:
	c1 = c0
	goto a0
a2:
	N = e
	goto a3
a4:
	F = a3
	G = c8
	c9 = c7
	da = ak
a8:
	eP = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F+76))) = eP
	db = 4
	eQ = *(*int32)(unsafe.Add(a, uint32(G+db)))
	*(*int32)(unsafe.Add(a, uint32(F+(c2+a2)))) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(G+8)))
	*(*int32)(unsafe.Add(a, uint32(F+(b<<(uint(c3)%32)+a2)))) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*int32)(unsafe.Add(a, uint32(F+(b*12+a2)))) = eS
	dc = int32(int64(int32(int64(int32(int64(int32(int64(b)+int64(da)))+int64(b)))+int64(b))) + int64(b))
	a4 = c9 + db
	if N&2147483644 != a4 {
		F = F + b<<4
		G = G + 16
		c9 = a4
		da = dc
		goto a8
	}
	if c6 == 0 {
		goto s
	}
	dd = a4
	de = dc
	goto a5
aN:
	eY = Fn14469(m, l0, c+28, s, l4)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	j = base.B2i32(eY != 0)
	k = i
	l = g
	n = q
	goto b
C:
	Fn15911(m, bg, dD)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	Fn15908(m, dE, 8979988, 1141)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto D
E:
	dF = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if dF != 0 {
		goto a9
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	dG = fa - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = dG
	bh = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(fb+dG<<2)))
	if uint32(bh) <= uint32(ap) {
		goto t
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	aq = bh - ap
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = dH - aq
	bi = 1
	bj = (dH - bi) & 15
	if aq&bi == 0 {
		bk = aq
		bl = bj
		goto u
	}
	dI = 1
	dJ = aq - dI
	if bj != 0 {
		bk = dJ
		bl = bj - dI
		goto u
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fd
	bk = dJ
	bl = 15
u:
	if bh == ap+bi {
		goto t
	}
	bm = bl
	dK = bk
ba:
	if bm == 0 {
		goto bb
	}
	bn = bm - 1
bc:
	if bn != 0 {
		goto bd
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fh
	dL = 15
be:
	dM = dK - 2
	if dM != 0 {
		bm = dL
		dK = dM
		goto ba
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = ap
	goto j
a9:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = dF - 1
	goto j
bb:
	fe = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ff
	bn = 15
	goto bc
bd:
	dL = bn - 1
	goto be
}
func Fn17782(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cp, b, cq, cr, cs, ct, cu, cv, cw, cx, d, bh, r, u, as, av int32
	var aB, aC, aL, aM, g, aN, p, c, bi, cy, cz, cA, aO, cB, bj, cC int32
	var cD, cE, cF, bk, cG, cH, cI, cJ, bl, aP, bm, aQ, bn, aR, bo, aS int32
	var bp, aT, bq, aU, br, aV, bs, aW, bt, aX, bu, aY, bv, aZ, bw, a0 int32
	var bx, i, j, k, by, l, n, o, z, V, bz, A, W, bA, B, X int32
	var bB, C, Y, bC, D, Z, bD, E, aa, bE, F, ab, bF, G, ac, bG int32
	var H, ad, bH, I, ae, bI, J, af, bJ, K, ag, bK, L, ah, bL, at int32
	var aw, bM, aD, aE, bN, v, aG, bO, aH, ax, N, w, aF, bP, f, a1 int32
	var h, cK, bQ, bR, aI, e, cL, a2, bS, q, a3, ai, s, O, x, aJ int32
	var t, bT, bU, cM, a4, cN, cO, aK, ay, a5, bV, bW, cP, a6, cQ, a7 int32
	var a8, bX, bY, cR, cS, a9, ba, bZ, b0, cT, bb, bc, b1, b2, cU, bd int32
	var be, b3, P, b4, cV, bf, bg, b5, cW, aj, ak, b6, al, am, Q, cX int32
	var an, b7, R, cY, ao, b8, S, cZ, ap, b9, T, c0, aq, ca, y, c1 int32
	var U, cb, ar, c2, au, cc, az, c3, aA, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co int32
	cp = m.G0
	b = cp + -64
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = l1
	bh = l2
	r = cx
	u = ct
	as = cw
	av = cs
	aB = cr
	aC = cv
	aL = cq
	aM = cu
	for {
		g = 16
		aN = *(*int32)(unsafe.Add(a, uint32(d)))
		p = -16711936
		c = 8
		bi = int32(uint32((aN^base.I32_rotr(aN, g))&p)>>(uint(c)%32)) ^ base.I32_rotr(aN, c)
		*(*int32)(unsafe.Add(a, uint32(b))) = bi
		cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
		cz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
		cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
		aO = 24
		cB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
		bj = cy | (cz<<(uint(g)%32) | cA<<(uint(aO)%32) | cB<<(uint(c)%32))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
		cC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
		cD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
		cE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
		cF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
		bk = cC | (cD<<(uint(g)%32) | cE<<(uint(aO)%32) | cF<<(uint(c)%32))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
		cG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
		cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
		cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
		cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
		bl = cG | (cH<<(uint(g)%32) | cI<<(uint(aO)%32) | cJ<<(uint(c)%32))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
		aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
		bm = int32(uint32((aP^base.I32_rotr(aP, g))&p)>>(uint(c)%32)) ^ base.I32_rotr(aP, c)
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = bm
		aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
		bn = int32(uint32((aQ^base.I32_rotr(aQ, g))&p)>>(uint(c)%32)) ^ base.I32_rotr(aQ, c)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
		aR = *(*int32)(unsafe.Add(a, uint32(d)+24))
		bo = int32(uint32((aR^base.I32_rotr(aR, g))&p)>>(uint(c)%32)) ^ base.I32_rotr(aR, c)
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo
		aS = *(*int32)(unsafe.Add(a, uint32(d)+28))
		bp = int32(uint32((aS^base.I32_rotr(aS, g))&p)>>(uint(c)%32)) ^ base.I32_rotr(aS, c)
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
		aT = *(*int32)(unsafe.Add(a, uint32(d)+32))
		bq = int32(uint32((aT^base.I32_rotr(aT, g))&p)>>(uint(c)%32)) ^ base.I32_rotr(aT, c)
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
		aU = *(*int32)(unsafe.Add(a, uint32(d)+36))
		br = int32(uint32((aU^base.I32_rotr(aU, g))&p)>>(uint(c)%32)) ^ base.I32_rotr(aU, c)
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
		aV = *(*int32)(unsafe.Add(a, uint32(d)+40))
		bs = int32(uint32((aV^base.I32_rotr(aV, g))&p)>>(uint(c)%32)) ^ base.I32_rotr(aV, c)
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = bs
		aW = *(*int32)(unsafe.Add(a, uint32(d)+44))
		bt = int32(uint32((aW^base.I32_rotr(aW, g))&p)>>(uint(c)%32)) ^ base.I32_rotr(aW, c)
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt
		aX = *(*int32)(unsafe.Add(a, uint32(d)+48))
		bu = int32(uint32((aX^base.I32_rotr(aX, g))&p)>>(uint(c)%32)) ^ base.I32_rotr(aX, c)
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu
		aY = *(*int32)(unsafe.Add(a, uint32(d)+52))
		bv = int32(uint32((aY^base.I32_rotr(aY, g))&p)>>(uint(c)%32)) ^ base.I32_rotr(aY, c)
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
		aZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
		bw = int32(uint32((aZ^base.I32_rotr(aZ, g))&p)>>(uint(c)%32)) ^ base.I32_rotr(aZ, c)
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bw
		a0 = *(*int32)(unsafe.Add(a, uint32(d)+60))
		bx = int32(uint32((a0^base.I32_rotr(a0, g))&p)>>(uint(c)%32)) ^ base.I32_rotr(a0, c)
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
		i = 26
		j = 21
		k = 7
		by = base.I32_rotl(u, i) ^ base.I32_rotl(u, j) ^ base.I32_rotl(u, k) + aL + ((av^aB)&u ^ aB) + bi + 1116352408
		l = 30
		n = 19
		o = 10
		z = by + ((as^aC)&r ^ as&aC + (base.I32_rotl(r, l) ^ base.I32_rotl(r, n) ^ base.I32_rotl(r, o)))
		V = by + aM
		bz = aB + (V&(u^av) ^ av) + (base.I32_rotl(V, i) ^ base.I32_rotl(V, j) ^ base.I32_rotl(V, k)) + bj + 1899447441
		A = base.I32_rotl(z, l) ^ base.I32_rotl(z, n) ^ base.I32_rotl(z, o) + (z&(r^as) ^ r&as) + bz
		W = bz + aC
		bA = bk + av + (W&(V^u) ^ u) + (base.I32_rotl(W, i) ^ base.I32_rotl(W, j) ^ base.I32_rotl(W, k)) - 1245643825
		B = base.I32_rotl(A, l) ^ base.I32_rotl(A, n) ^ base.I32_rotl(A, o) + (A&(z^r) ^ z&r) + bA
		X = bA + as
		bB = bl + u + (X&(V^W) ^ V) + (base.I32_rotl(X, i) ^ base.I32_rotl(X, j) ^ base.I32_rotl(X, k)) - 373957723
		C = base.I32_rotl(B, l) ^ base.I32_rotl(B, n) ^ base.I32_rotl(B, o) + (B&(z^A) ^ z&A) + bB
		Y = r + bB
		bC = V + bm + (Y&(W^X) ^ W) + (base.I32_rotl(Y, i) ^ base.I32_rotl(Y, j) ^ base.I32_rotl(Y, k)) + 961987163
		D = base.I32_rotl(C, l) ^ base.I32_rotl(C, n) ^ base.I32_rotl(C, o) + (C&(A^B) ^ A&B) + bC
		Z = z + bC
		bD = W + bn + (Z&(Y^X) ^ X) + (base.I32_rotl(Z, i) ^ base.I32_rotl(Z, j) ^ base.I32_rotl(Z, k)) + 1508970993
		E = base.I32_rotl(D, l) ^ base.I32_rotl(D, n) ^ base.I32_rotl(D, o) + (D&(C^B) ^ C&B) + bD
		aa = A + bD
		bE = X + bo + (aa&(Y^Z) ^ Y) + (base.I32_rotl(aa, i) ^ base.I32_rotl(aa, j) ^ base.I32_rotl(aa, k)) - 1841331548
		F = base.I32_rotl(E, l) ^ base.I32_rotl(E, n) ^ base.I32_rotl(E, o) + (E&(D^C) ^ D&C) + bE
		ab = B + bE
		bF = Y + bp + (ab&(Z^aa) ^ Z) + (base.I32_rotl(ab, i) ^ base.I32_rotl(ab, j) ^ base.I32_rotl(ab, k)) - 1424204075
		G = base.I32_rotl(F, l) ^ base.I32_rotl(F, n) ^ base.I32_rotl(F, o) + (F&(E^D) ^ E&D) + bF
		ac = C + bF
		bG = Z + bq + (ac&(ab^aa) ^ aa) + (base.I32_rotl(ac, i) ^ base.I32_rotl(ac, j) ^ base.I32_rotl(ac, k)) - 670586216
		H = base.I32_rotl(G, l) ^ base.I32_rotl(G, n) ^ base.I32_rotl(G, o) + (G&(E^F) ^ E&F) + bG
		ad = D + bG
		bH = aa + br + (ad&(ac^ab) ^ ab) + (base.I32_rotl(ad, i) ^ base.I32_rotl(ad, j) ^ base.I32_rotl(ad, k)) + 310598401
		I = base.I32_rotl(H, l) ^ base.I32_rotl(H, n) ^ base.I32_rotl(H, o) + (H&(F^G) ^ F&G) + bH
		ae = E + bH
		bI = ab + bs + (ae&(ad^ac) ^ ac) + (base.I32_rotl(ae, i) ^ base.I32_rotl(ae, j) ^ base.I32_rotl(ae, k)) + 607225278
		J = base.I32_rotl(I, l) ^ base.I32_rotl(I, n) ^ base.I32_rotl(I, o) + (I&(H^G) ^ H&G) + bI
		af = F + bI
		bJ = ac + bt + (af&(ad^ae) ^ ad) + (base.I32_rotl(af, i) ^ base.I32_rotl(af, j) ^ base.I32_rotl(af, k)) + 1426881987
		K = base.I32_rotl(J, l) ^ base.I32_rotl(J, n) ^ base.I32_rotl(J, o) + (J&(H^I) ^ H&I) + bJ
		ag = bJ + G
		bK = ad + bu + (ag&(af^ae) ^ ae) + (base.I32_rotl(ag, i) ^ base.I32_rotl(ag, j) ^ base.I32_rotl(ag, k)) + 1925078388
		L = base.I32_rotl(K, l) ^ base.I32_rotl(K, n) ^ base.I32_rotl(K, o) + (K&(J^I) ^ J&I) + bK
		ah = bK + H
		bL = ae + bv + (ah&(af^ag) ^ af) + (base.I32_rotl(ah, i) ^ base.I32_rotl(ah, j) ^ base.I32_rotl(ah, k)) - 2132889090
		at = base.I32_rotl(L, l) ^ base.I32_rotl(L, n) ^ base.I32_rotl(L, o) + (L&(J^K) ^ J&K) + bL
		aw = bL + I
		bM = af + bw + (aw&(ag^ah) ^ ag) + (base.I32_rotl(aw, i) ^ base.I32_rotl(aw, j) ^ base.I32_rotl(aw, k)) - 1680079193
		aD = base.I32_rotl(at, l) ^ base.I32_rotl(at, n) ^ base.I32_rotl(at, o) + (at&(L^K) ^ L&K) + bM
		aE = J + bM
		bN = ag + bx + (aE&(aw^ah) ^ ah) + (base.I32_rotl(aE, i) ^ base.I32_rotl(aE, j) ^ base.I32_rotl(aE, k)) - 1046744716
		v = base.I32_rotl(aD, l) ^ base.I32_rotl(aD, n) ^ base.I32_rotl(aD, o) + (aD&(at^L) ^ at&L) + bN
		aG = at
		bO = L
		aH = aw
		ax = aD
		N = bN + K
		w = 23644816
		aF = aE
		bP = ah
		f = g
		for {
			a1 = 9
			h = 2
			cK = *(*int32)(unsafe.Add(a, uint32(b+(f+a1)&a1<<(uint(h)%32))))
			bQ = 1
			bR = b + (f+bQ)&a1<<(uint(h)%32)
			aI = *(*int32)(unsafe.Add(a, uint32(bR)))
			e = 10
			cL = *(*int32)(unsafe.Add(a, uint32(b+(f+e)&e<<(uint(h)%32))))
			a2 = 8
			bS = f & a2
			q = b + bS<<(uint(h)%32)
			a3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
			ai = 25
			s = 14
			O = 3
			x = 15
			aJ = *(*int32)(unsafe.Add(a, uint32(b+(f-bQ)&x<<(uint(h)%32))))
			t = 13
			bT = aI + cL + (base.I32_rotl(a3, ai) ^ base.I32_rotl(a3, s) ^ int32(uint32(a3)>>(uint(O)%32))) + (base.I32_rotl(aJ, x) ^ base.I32_rotl(aJ, t) ^ int32(uint32(aJ)>>(uint(e)%32)))
			*(*int32)(unsafe.Add(a, uint32(bR))) = bT
			bU = b + (f+h)&e<<(uint(h)%32)
			cM = *(*int32)(unsafe.Add(a, uint32(bU)))
			a4 = 11
			cN = *(*int32)(unsafe.Add(a, uint32(b+(f+a4)&a4<<(uint(h)%32))))
			cO = *(*int32)(unsafe.Add(a, uint32(q)))
			aK = *(*int32)(unsafe.Add(a, uint32(b+(f+s)&s<<(uint(h)%32))))
			ay = cO + (cK + (base.I32_rotl(aI, ai) ^ base.I32_rotl(aI, s) ^ int32(uint32(aI)>>(uint(O)%32)))) + (base.I32_rotl(aK, x) ^ base.I32_rotl(aK, t) ^ int32(uint32(aK)>>(uint(e)%32)))
			a5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
			bV = cM + (cN + (base.I32_rotl(ay, x) ^ base.I32_rotl(ay, t) ^ int32(uint32(ay)>>(uint(e)%32)))) + (base.I32_rotl(a5, ai) ^ base.I32_rotl(a5, s) ^ int32(uint32(a5)>>(uint(O)%32)))
			*(*int32)(unsafe.Add(a, uint32(bU))) = bV
			bW = b + (f+O)&a4<<(uint(h)%32)
			cP = *(*int32)(unsafe.Add(a, uint32(bW)))
			a6 = 12
			cQ = *(*int32)(unsafe.Add(a, uint32(b+(f+a6)&a6<<(uint(h)%32))))
			a7 = *(*int32)(unsafe.Add(a, uint32(q)+16))
			a8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
			bX = cP + (cQ + (base.I32_rotl(a7, ai) ^ base.I32_rotl(a7, s) ^ int32(uint32(a7)>>(uint(O)%32)))) + (base.I32_rotl(a8, x) ^ base.I32_rotl(a8, t) ^ int32(uint32(a8)>>(uint(e)%32)))
			*(*int32)(unsafe.Add(a, uint32(bW))) = bX
			*(*int32)(unsafe.Add(a, uint32(q))) = ay
			bY = b + (f+4)&a6<<(uint(h)%32)
			cR = *(*int32)(unsafe.Add(a, uint32(bY)))
			cS = *(*int32)(unsafe.Add(a, uint32(b+(f+t)&t<<(uint(h)%32))))
			a9 = *(*int32)(unsafe.Add(a, uint32(q)+20))
			ba = *(*int32)(unsafe.Add(a, uint32(q)+8))
			bZ = cR + (cS + (base.I32_rotl(a9, ai) ^ base.I32_rotl(a9, s) ^ int32(uint32(a9)>>(uint(O)%32)))) + (base.I32_rotl(ba, x) ^ base.I32_rotl(ba, t) ^ int32(uint32(ba)>>(uint(e)%32)))
			*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
			b0 = b + (f+5)&t<<(uint(h)%32)
			cT = *(*int32)(unsafe.Add(a, uint32(b0)))
			bb = *(*int32)(unsafe.Add(a, uint32(q)+24))
			bc = *(*int32)(unsafe.Add(a, uint32(q)+12))
			b1 = aK + cT + (base.I32_rotl(bb, ai) ^ base.I32_rotl(bb, s) ^ int32(uint32(bb)>>(uint(O)%32))) + (base.I32_rotl(bc, x) ^ base.I32_rotl(bc, t) ^ int32(uint32(bc)>>(uint(e)%32)))
			*(*int32)(unsafe.Add(a, uint32(b0))) = b1
			b2 = b + (f+6)&s<<(uint(h)%32)
			cU = *(*int32)(unsafe.Add(a, uint32(b2)))
			bd = *(*int32)(unsafe.Add(a, uint32(q)+28))
			be = *(*int32)(unsafe.Add(a, uint32(q)+16))
			b3 = aJ + cU + (base.I32_rotl(bd, ai) ^ base.I32_rotl(bd, s) ^ int32(uint32(bd)>>(uint(O)%32))) + (base.I32_rotl(be, x) ^ base.I32_rotl(be, t) ^ int32(uint32(be)>>(uint(e)%32)))
			*(*int32)(unsafe.Add(a, uint32(b2))) = b3
			P = 7
			b4 = b + (f+P)&x<<(uint(h)%32)
			cV = *(*int32)(unsafe.Add(a, uint32(b4)))
			bf = *(*int32)(unsafe.Add(a, uint32(b+(bS^a2)<<(uint(h)%32))))
			bg = *(*int32)(unsafe.Add(a, uint32(q)+20))
			b5 = cV + ay + (base.I32_rotl(bf, ai) ^ base.I32_rotl(bf, s) ^ int32(uint32(bf)>>(uint(O)%32))) + (base.I32_rotl(bg, x) ^ base.I32_rotl(bg, t) ^ int32(uint32(bg)>>(uint(e)%32)))
			*(*int32)(unsafe.Add(a, uint32(b4))) = b5
			cW = *(*int32)(unsafe.Add(a, uint32(w - -64)))
			aj = 26
			ak = 21
			b6 = cW + (bP + (base.I32_rotl(N, aj) ^ base.I32_rotl(N, ak) ^ base.I32_rotl(N, P)) + ((aH^aF)&N ^ aH)) + ay
			al = 30
			am = 19
			Q = b6 + (base.I32_rotl(v, al) ^ base.I32_rotl(v, am) ^ base.I32_rotl(v, e) + (v&(aG^ax) ^ aG&ax))
			cX = *(*int32)(unsafe.Add(a, uint32(w+68)))
			an = bO + b6
			b7 = cX + aH + (an&(N^aF) ^ aF) + (base.I32_rotl(an, aj) ^ base.I32_rotl(an, ak) ^ base.I32_rotl(an, P)) + bT
			R = base.I32_rotl(Q, al) ^ base.I32_rotl(Q, am) ^ base.I32_rotl(Q, e) + (Q&(v^ax) ^ v&ax) + b7
			cY = *(*int32)(unsafe.Add(a, uint32(w+72)))
			ao = aG + b7
			b8 = cY + aF + bV + (ao&(an^N) ^ N) + (base.I32_rotl(ao, aj) ^ base.I32_rotl(ao, ak) ^ base.I32_rotl(ao, P))
			S = base.I32_rotl(R, al) ^ base.I32_rotl(R, am) ^ base.I32_rotl(R, e) + (R&(Q^v) ^ Q&v) + b8
			cZ = *(*int32)(unsafe.Add(a, uint32(w+76)))
			ap = ax + b8
			b9 = cZ + N + bX + (ap&(ao^an) ^ an) + (base.I32_rotl(ap, aj) ^ base.I32_rotl(ap, ak) ^ base.I32_rotl(ap, P))
			T = base.I32_rotl(S, al) ^ base.I32_rotl(S, am) ^ base.I32_rotl(S, e) + (S&(Q^R) ^ Q&R) + b9
			c0 = *(*int32)(unsafe.Add(a, uint32(w+80)))
			aq = v + b9
			ca = c0 + an + bZ + (aq&(ao^ap) ^ ao) + (base.I32_rotl(aq, aj) ^ base.I32_rotl(aq, ak) ^ base.I32_rotl(aq, P))
			y = base.I32_rotl(T, al) ^ base.I32_rotl(T, am) ^ base.I32_rotl(T, e) + (T&(R^S) ^ R&S) + ca
			c1 = *(*int32)(unsafe.Add(a, uint32(w+84)))
			U = Q + ca
			cb = c1 + ao + b1 + (U&(aq^ap) ^ ap) + (base.I32_rotl(U, aj) ^ base.I32_rotl(U, ak) ^ base.I32_rotl(U, P))
			ar = base.I32_rotl(y, al) ^ base.I32_rotl(y, am) ^ base.I32_rotl(y, e) + (y&(T^S) ^ T&S) + cb
			c2 = *(*int32)(unsafe.Add(a, uint32(w+88)))
			au = cb + R
			cc = c2 + ap + b3 + (au&(aq^U) ^ aq) + (base.I32_rotl(au, aj) ^ base.I32_rotl(au, ak) ^ base.I32_rotl(au, P))
			az = base.I32_rotl(ar, al) ^ base.I32_rotl(ar, am) ^ base.I32_rotl(ar, e) + (ar&(y^T) ^ y&T) + cc
			c3 = *(*int32)(unsafe.Add(a, uint32(w+92)))
			aA = cc + S
			cd = c3 + aq + b5 + (aA&(au^U) ^ U) + (base.I32_rotl(aA, aj) ^ base.I32_rotl(aA, ak) ^ base.I32_rotl(aA, P))
			ce = base.I32_rotl(az, al) ^ base.I32_rotl(az, am) ^ base.I32_rotl(az, e) + (az&(ar^y) ^ ar&y) + cd
			cf = cd + T
			if uint32(f) < 56 {
				v = ce
				aG = ar
				bO = y
				aH = au
				ax = az
				N = cf
				w = w + 32
				aF = aA
				bP = U
				f = f + a2
				continue
			}
			break
			break
		}
		cg = U + aL
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cg
		ch = au + aB
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ch
		ci = aA + av
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ci
		cj = cf + u
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cj
		ck = y + aM
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ck
		cl = ar + aC
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cl
		cm = az + as
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cm
		cn = ce + r
		*(*int32)(unsafe.Add(a, uint32(l0))) = cn
		co = bh - 1
		if co != 0 {
			d = d - -64
			bh = co
			r = cn
			u = cj
			as = cm
			av = ci
			aB = ch
			aC = cl
			aL = cg
			aM = ck
			continue
		}
		break
		break
	}
	return
}
func Fn20468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, at, bW, au, bX, bY, av, bZ, b0, aw, b1, b2, ax, ay, b3, v int64
	var P, az, aA, Q, b4, R, b5, b6, aB, b7, aC, b8, S, b9, ca, aD int64
	var aE, cb, cc, aF, cd, ce, cf, aG, cg, T, ch, ci, aH, cj, ck, aI int64
	var cl, cm, aJ, cn, U, co, V, cp, aK, W, cq, cr, aL, aM, w, cs int64
	var X, ct, aN, Y, cu, cv, aO, aP, x, cw int64
	var aQ, cx, h, j, k, aR, y, i, aS, aT, aU, aV, cy, aW, aX, cz int32
	var cA, aY, aZ, cB, cC, cD, cE, a0, a1, cF, a2, cG, a3, cH, a4, cI int32
	var a5, cJ, cK, cL, cM, q, r, cN, a6, a7, c, cO, cP, cQ, a8, s int32
	var cR, cS, cT, cU, cV, cW, cX, a9, cY, cZ, ba, l, bb, c0, c1, bc int32
	var C, c2, c3, D, Z, aa, bd, ab, c4, c5, c6, ac, be, bf, bg, bh int32
	var bi, c7, bj, t, ad, bk, c8, bl, c9, ae, bm, da, E, af, bn, db int32
	var dc, dd, de, df, dg, dh, bo, n, bp, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, F, ds, dt, du, o, u, z, bq, dv, br, bs, p, dw int32
	var dx, b, d, ag, dy, dz, dA, dB, dC, dD, bt, G, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, bu, dP, dQ, dR, dS, bv, dT, bw, bx int32
	var dU, dV, dW, dX, dY, ah, dZ, d0, d1, d2, d3, by, d4, d5, bz, d6 int32
	var d7, d8, bA, bB, d9, ea, eb, bC, ec, ed, bD, ee, bE, ef, eg, eh int32
	var ei, ej, bF, ek, el, bG, e, f, bH, bI, bJ, bK, em, en, eo, ep int32
	var A, eq, er, es, et, eu, ev, bL, H, I, ai, bM, bN, ew, ex, ey int32
	var ez, eA, eB, eC, J, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var bO, K, aj, eO, ak, al, eP, eQ, eR, bP, am, an, eS, bQ, eT, bR int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, bS, L, N, ao, bT, bU int32
	var e4, e5, e6, e7, e8, e9, fa, O, fb, fc, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, ap, fm, aq, fn, fo, fp, fq, ar, fr, fs, ft, fu, fv int32
	var fw, fx, fy, bV, fz, g, B int32
	_, _, _, _, _, _ = ez, eH, eJ, e7, ff, fh
	as = 0
	aQ = 0
	cx = m.G0
	h = cx - 16
	m.G0 = h
	j = h + 12
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) <= uint32(l1) {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = y + l1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aT = int32(uint32(aS) >> 4)
	if uint32(aS) <= 191 {
		q = aT
		r = 1
		goto f
	}
	switch aT - 12 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	a0 = l1 + 8
	if uint32(k) <= uint32(a0) {
		goto y
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if cF != 0 {
		goto z
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if cG != 0 {
		goto A
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if cH != 0 {
		goto B
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if cI != 0 {
		goto C
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(a0+y))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	q = cJ | (cK<<16 | cL<<24 | cM<<8)
	r = 9
f:
	at = base.I64_extend_i32_u(r) + (base.I64_extend_i32_u(q) + base.I64_extend_i32_u(l1))
	if uint64(base.I64_extend_i32_u(k)) < uint64(at) {
		goto D
	}
E:
	a6 = q
	a7 = r
F:
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	c = a7
d:
	if c == 0 {
		goto G
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = a8 + l1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch cR & 15 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3, 5:
		goto K
	case 4:
		goto L
	case 6:
		goto M
	case 7, 8:
		goto N
	case 9:
		goto O
	case 10:
		goto P
	case 11:
		goto Q
	case 12:
		goto R
	default:
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	A = ep
g:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	er = eq | 2
	*(*uint8)(unsafe.Add(a, uint32(l2)+25)) = uint8(er)
	g = A
b:
	B = l1 + c + g
h:
	m.G0 = h + 16
	return B
u:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	c = aR
	goto d
x:
	aY = l1 + 4
	if uint32(k) <= uint32(aY) {
		goto S
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aY+y))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	q = cB | (cC<<16 | cD<<24 | cE<<8)
	r = 5
	goto f
w:
	aW = l1 + 2
	if uint32(k) <= uint32(aW) {
		goto T
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aW+y))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	q = cz | cA<<8
	r = 3
	goto f
v:
	aU = l1 + 1
	if !(uint32(k) <= uint32(aU)) {
		cy = int32(*(*uint8)(unsafe.Add(a, uint32(aU+y))))
		q = cy
		r = 2
		goto f
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	c = aV
	goto d
T:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	c = aX
	goto d
S:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	c = aZ
	goto d
y:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	c = a1
	goto d
z:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	c = a2
	goto d
A:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	c = a3
	goto d
B:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	c = a4
	goto d
C:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	c = a5
	goto d
D:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(k-cN)) < uint64(at) {
		a6 = aQ
		a7 = 0
		goto F
	}
	goto E
G:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	cP = cO | 2
	*(*uint8)(unsafe.Add(a, uint32(l2)+25)) = uint8(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = cQ + 1
	goto h
P:
	bV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn20473(m, l2, s+c, bV)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	g = bV
	goto b
Q:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if uint64(ct) <= uint64(X) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = X + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e2 = 91
	*(*uint8)(unsafe.Add(a, uint32(e1+base.I32_wrap_i64(X)))) = uint8(e2)
V:
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	bS = e3 + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(bS)
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = l1 + c
	ao = L + N
	if 1001 <= uint32(bS&65535) {
		goto W
	}
X:
	if uint32(ao) <= uint32(N) {
		ar = N
		goto k
	}
	ap = N
Y:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if fm != 0 {
		ar = ap
		goto k
	}
	aq = Fn20468(m, l0, ap, l2)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if uint64(cu) <= uint64(Y) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = Y + 1
	fp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fq = 44
	*(*uint8)(unsafe.Add(a, uint32(fp+base.I32_wrap_i64(Y)))) = uint8(fq)
aa:
	if uint32(aq) < uint32(ao) {
		ap = aq
		goto Y
	}
	ar = aq
k:
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	fs = fr - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(fs)
	if uint32(ao) < uint32(ar) {
		goto ab
	}
ac:
	if L == 0 {
		goto ad
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if fv != 0 {
		x = aO
		goto l
	}
	aP = aO - 1
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aP
	x = aP
l:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if uint64(cw) <= uint64(x) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = x + 1
	fx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fy = 93
	*(*uint8)(unsafe.Add(a, uint32(fx+base.I32_wrap_i64(x)))) = uint8(fy)
	g = L
	goto b
R:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if uint64(cp) <= uint64(V) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = V + 1
	et = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eu = 123
	*(*uint8)(unsafe.Add(a, uint32(et+base.I32_wrap_i64(V)))) = uint8(eu)
ag:
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	bL = ev + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(bL)
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = l1 + c
	ai = H + I
	if 1001 <= uint32(bL&65535) {
		goto ah
	}
ai:
	bO = 0
	if uint32(ai) <= uint32(I) {
		am = bO
		an = I
		goto m
	}
	K = bO
	aj = I
aj:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if eO != 0 {
		am = K
		an = aj
		goto m
	}
	if K&1 != 0 {
		goto ak
	}
	ak = 58
al:
	al = Fn20468(m, l0, aj, l2)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if uint64(cq) <= uint64(W) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = W + 1
	eR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(eR+base.I32_wrap_i64(W)))) = uint8(ak)
an:
	bP = K + 1
	if uint32(al) < uint32(ai) {
		K = bP
		aj = al
		goto aj
	}
	am = bP
	an = al
m:
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	bQ = 1
	eT = eS - bQ
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(eT)
	bR = 0
	if base.B2i32(am&bQ == bR)&base.B2i32(uint32(an) <= uint32(ai)) == bR {
		goto ao
	}
ap:
	if H == 0 {
		goto aq
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if eW != 0 {
		w = aL
		goto n
	}
	aM = aL - 1
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aM
	w = aM
n:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if uint64(cs) <= uint64(w) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = w + 1
	eY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eZ = 125
	*(*uint8)(unsafe.Add(a, uint32(eY+base.I32_wrap_i64(w)))) = uint8(eZ)
	g = H
	goto b
O:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if uint64(b9) <= uint64(S) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = S + 1
	dt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	du = 34
	*(*uint8)(unsafe.Add(a, uint32(dt+base.I32_wrap_i64(S)))) = uint8(du)
at:
	if F == 0 {
		goto e
	}
	o = s + c
	u = F
o:
	z = 0
au:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(z+o))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[69]))))
	br = base.B2i32(bq != 39) & base.B2i32(dv == 0)
	if br != 0 {
		goto av
	}
	bs = z + 1
	if u != bs {
		z = bs
		goto au
	}
	p = u
aw:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	aE = base.I64_extend_i32_u(p)
	if uint64(ca) <= uint64(aD+aE) {
		goto ax
	}
	if p != 0 {
		goto ay
	}
az:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = cb + aE
aA:
	if br == 0 {
		goto e
	}
	b = p + o
	d = u - p
aB:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if ag == 34 {
		goto aC
	}
	if ag <= 31 {
		goto aD
	}
	if uint32(d) <= 1 {
		goto aE
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch ah - 10 {
	case 0:
		e = b
		f = d
		goto c
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37:
		goto p
	case 3:
		goto aF
	case 29:
		goto aG
	case 38:
		goto aH
	default:
	}
	switch ah - 118 {
	case 0:
		goto aI
	case 1:
		goto p
	case 2:
		goto aJ
	default:
	}
	if ah == 226 {
		goto aK
	}
p:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if uint64(cm) <= uint64(aJ+2) {
		goto aL
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(eg+base.I32_wrap_i64(aJ)))) = uint16(eh)
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = cn + 2
	e = b
	f = d
c:
	bH = 2
	bI = f - bH
	if bI != 0 {
		o = e + bH
		u = bI
		goto o
	}
e:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if uint64(co) <= uint64(U) {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = U + 1
	en = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eo = 34
	*(*uint8)(unsafe.Add(a, uint32(en+base.I32_wrap_i64(U)))) = uint8(eo)
	g = F
	goto b
N:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bp = n + 2
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if uint64(b6) < uint64(aB+base.I64_extend_i32_u(n)+2) {
		goto aN
	}
	aC = aB
aO:
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dl = 34
	*(*uint8)(unsafe.Add(a, uint32(dk+base.I32_wrap_i64(aC)))) = uint8(dl)
	if n != 0 {
		goto aP
	}
aQ:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dr = 34
	*(*uint8)(unsafe.Add(a, uint32(dp+(dq+n)+1))) = uint8(dr)
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = b8 + base.I64_extend_i32_u(bp)
	g = n
	goto b
M:
	bj = 0
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if t == bj {
		A = bj
		goto g
	}
	ad = s + c
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bk == 45 {
		goto aR
	}
	ae = 0
	bm = bk
aS:
	if bm&255 == 46 {
		goto aT
	}
aU:
	if uint32(t) <= uint32(ae) {
		g = 1
		goto b
	}
	E = ae
aV:
	af = E + ad
	bn = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if uint64(b4) <= uint64(Q) {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = Q + 1
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(dc+base.I32_wrap_i64(Q)))) = uint8(bn)
aX:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if dd != 46 {
		goto i
	}
	if E != t-1 {
		goto aY
	}
aZ:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if uint64(b5) <= uint64(R) {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = R + 1
	dg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dh = 48
	*(*uint8)(unsafe.Add(a, uint32(dg+base.I32_wrap_i64(R)))) = uint8(dh)
i:
	bo = E + 1
	if t != bo {
		E = bo
		goto aV
	}
	g = t
	goto b
L:
	bc = 0
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C == bc {
		A = bc
		goto g
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(s+c))))
	switch c2 - 43 {
	case 0:
		goto q
	default:
		D = 2
	case 2:
		goto a1
	}
a2:
	if uint32(C) <= uint32(D) {
		goto a3
	}
	Z = a8 + (D + c + l1)
	v = as
	aa = aQ
	bd = C - D
a4:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[70]))))
	if c4&8 == 0 {
		goto a5
	}
	if 1152921504606846975 < uint64(v) {
		goto a6
	}
	P = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(ab<<1))>>7)&9+ab)&15) | v<<4
	ac = aa
a7:
	be = 1
	bf = bd - be
	if bf != 0 {
		Z = Z + be
		v = P
		aa = ac
		bd = bf
		goto a4
	}
	az = P
	bg = ac
a8:
	if bg != 0 {
		goto a9
	}
	bh = 8429447
ba:
	aA = az
	bi = bh
bb:
	*(*int64)(unsafe.Add(a, uint32(h))) = aA
	Fn20467(m, 100, l2, bi, h)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	g = C
	goto b
K:
	ba = 0
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l == ba {
		A = ba
		goto g
	}
	bb = s + c
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	ay = base.I64_extend_i32_u(l)
	if uint64(b2) <= uint64(ax+ay) {
		goto bc
	}
	if l != 0 {
		goto bd
	}
be:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = b3 + ay
	g = l
	goto b
J:
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if uint64(b0) <= uint64(aw+5) {
		goto bf
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a9 = cX + base.I32_wrap_i64(aw)
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint8)(unsafe.Add(a, uint32(a9)+4)) = uint8(cY)
	cZ = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cZ
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = b1 + 5
bg:
	B = l1 + 1
	goto h
I:
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if uint64(bY) <= uint64(av+4) {
		goto bh
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(cV+base.I32_wrap_i64(av)))) = 1702195828
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bZ + 4
bi:
	B = l1 + 1
	goto h
H:
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if uint64(bW) <= uint64(au+4) {
		goto bj
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(cT+base.I32_wrap_i64(au)))) = 1819047278
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bX + 4
bk:
	B = l1 + 1
	goto h
bj:
	Fn20444(m, l2, 8710982, 4)
	a = m.M
	cS = m.ExcPending
	if cS == 0 {
		goto bk
	}
a:
	return 0
bh:
	Fn20444(m, l2, 8780740, 4)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto bi
bf:
	Fn20444(m, l2, 8800673, 5)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto bg
bc:
	Fn20444(m, l2, bb, l)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	g = l
	goto b
bd:
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, c1+base.I32_wrap_i64(ax), bb, l)
	goto be
q:
	D = 3
	goto a2
a1:
	Fn20470(m, l2, 45)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto q
a3:
	aA = as
	bi = 8429447
	goto bb
a5:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	c6 = c5 | 2
	*(*uint8)(unsafe.Add(a, uint32(l2)+25)) = uint8(c6)
	az = v
	bg = aa
	goto a8
a6:
	P = v
	ac = 1
	goto a7
a9:
	bh = 9159986
	goto ba
aR:
	Fn20470(m, l2, 45)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bl = 1
	if t == bl {
		A = bl
		goto g
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	ae = 1
	bm = c9
	goto aS
aT:
	Fn20470(m, l2, 48)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto aU
aW:
	Fn20471(m, l2, bn)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto aX
aY:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(af+1))))
	if 245 < uint32((de-58)&255) {
		goto i
	}
	goto aZ
a0:
	Fn20471(m, l2, 48)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto i
aN:
	di = Fn20466(m, l2, bp)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di != 0 {
		g = n
		goto b
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	aC = b7
	goto aO
aP:
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	do = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, dm+dn+1, do+l1+c, n)
	goto aQ
as:
	Fn20471(m, l2, 34)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto at
av:
	if z == 0 {
		b = o
		d = u
		goto aB
	}
	p = z
	goto aw
ax:
	Fn20444(m, l2, o, p)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto aA
ay:
	dx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, dx+base.I32_wrap_i64(aD), o, p)
	goto az
j:
	bJ = 1
	bK = d - bJ
	if bK != 0 {
		o = b + bJ
		u = bK
		goto o
	}
	goto e
aC:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if !(uint64(cc) <= uint64(aF+2)) {
		dz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		dA = 8796
		*(*uint16)(unsafe.Add(a, uint32(dz+base.I32_wrap_i64(aF)))) = uint16(dA)
		cd = *(*int64)(unsafe.Add(a, uint32(l2)+16))
		*(*int64)(unsafe.Add(a, uint32(l2)+16)) = cd + 2
		goto j
	}
	Fn20444(m, l2, 9284449, 2)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto j
aD:
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if uint64(ce) < uint64(cf+7) {
		goto bl
	}
	bt = ag
bm:
	G = bt & 255
	if int32(1)<<(uint(G)%32)&-14081 == 0 {
		goto bn
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dJ = 92
	*(*uint8)(unsafe.Add(a, uint32(dH+dI))) = uint8(dJ)
	dK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dM = 117
	*(*uint8)(unsafe.Add(a, uint32(dK+dL+1))) = uint8(dM)
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bu = 48
	*(*uint8)(unsafe.Add(a, uint32(dN+dO+2))) = uint8(bu)
	dP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*uint8)(unsafe.Add(a, uint32(dP+dQ+3))) = uint8(bu)
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bv = 4
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(bv)%32)))+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(a, uint32(dR+dS+bv))) = uint8(dT)
	aG = 6
	bw = 5
	bx = G&15 + 8771809
bo:
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	*(*uint8)(unsafe.Add(a, uint32(dU+dV+bw))) = uint8(dW)
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = cg + aG
	goto j
bl:
	dB = Fn20466(m, l2, 7)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB != 0 {
		goto e
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bt = dD
	goto bm
bn:
	dE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dG = 92
	*(*uint8)(unsafe.Add(a, uint32(dE+dF))) = uint8(dG)
	aG = 2
	bw = 1
	bx = G + 23771280
	goto bo
aE:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	dY = dX | 2
	*(*uint8)(unsafe.Add(a, uint32(l2)+25)) = uint8(dY)
	goto e
aK:
	if uint32(d) < 4 {
		goto r
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ei != 128 {
		goto r
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ej&254 == 168 {
		goto bp
	}
r:
	bF = 2
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	el = ek | bF
	*(*uint8)(unsafe.Add(a, uint32(l2)+25)) = uint8(el)
	e = b
	f = bF
	goto c
aF:
	if d == 2 {
		goto bq
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ee = base.B2i32(bD == 10)
	if bD == 10 {
		goto br
	}
	bE = b
bs:
	e = bE
	f = d - ee
	goto c
aH:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if uint64(ck) <= uint64(aI+6) {
		goto bt
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bC = eb + base.I32_wrap_i64(aI)
	ec = int32(*(*uint16)(unsafe.Add(a, _consts[74])))
	*(*uint16)(unsafe.Add(a, uint32(bC)+4)) = uint16(ec)
	ed = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ed
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = cl + 6
	e = b
	f = d
	goto c
aJ:
	if uint32(d) <= 3 {
		goto bu
	}
	Fn20472(m, l2, 9210441, 4)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bA = 2
	bB = b + bA
	Fn20472(m, l2, bB, bA)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	e = bB
	f = d - 2
	goto c
aI:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if uint64(ci) <= uint64(aH+6) {
		goto bv
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	by = d3 + base.I32_wrap_i64(aH)
	d4 = int32(*(*uint16)(unsafe.Add(a, _consts[76])))
	*(*uint16)(unsafe.Add(a, uint32(by)+4)) = uint16(d4)
	d5 = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(by))) = d5
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = cj + 6
	e = b
	f = d
	goto c
aG:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if !(uint64(ch) <= uint64(T)) {
		*(*int64)(unsafe.Add(a, uint32(l2)+16)) = T + 1
		d0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		d1 = 39
		*(*uint8)(unsafe.Add(a, uint32(d0+base.I32_wrap_i64(T)))) = uint8(d1)
		e = b
		f = d
		goto c
	}
	Fn20471(m, l2, 39)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	e = b
	f = d
	goto c
bv:
	Fn20444(m, l2, 8994845, 6)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	e = b
	f = d
	goto c
bu:
	bz = 2
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	d7 = d6 | bz
	*(*uint8)(unsafe.Add(a, uint32(l2)+25)) = uint8(d7)
	e = b
	f = bz
	goto c
bt:
	Fn20444(m, l2, 9211078, 6)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	e = b
	f = d
	goto c
bq:
	e = b
	f = 2
	goto c
br:
	bE = b + 1
	goto bs
aL:
	Fn20444(m, l2, b, 2)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	e = b
	f = d
	goto c
bp:
	bG = 2
	e = b + bG
	f = d - bG
	goto c
aM:
	Fn20471(m, l2, 34)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	g = F
	goto b
af:
	Fn20471(m, l2, 123)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto ag
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(bM)+20)) = bN
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	ex = ew | 4
	*(*uint8)(unsafe.Add(a, uint32(l2)+25)) = uint8(ex)
	ey = *(*int32)(unsafe.Add(a, uint32(bM)))
	ez = Fn19988(m, ey, 8630351, -1, bN, -1)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if eB != 0 {
		goto s
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	J = eC - 8
	aK = *(*int64)(unsafe.Add(a, uint32(J)))
	if 2 <= uint64(aK) {
		goto bw
	}
	eD = *(*int32)(unsafe.Add(a, _consts[78]))
	if eD != 0 {
		goto bx
	}
by:
	eL = *(*int32)(unsafe.Add(a, _consts[79]))
	m.T0[eL].(func(*base.Module, int32))(m, J)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
s:
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(eN)
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l2 + 26
	goto ai
bw:
	*(*int64)(unsafe.Add(a, uint32(J))) = aK - 1
	goto s
bx:
	eE = *(*int32)(unsafe.Add(a, _consts[80]))
	eF = m.T0[eE].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = 25704416
	eI = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = eI - eF
	eJ = 25704452
	eK = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = eK - 1
	goto by
ak:
	ak = 44
	goto al
am:
	Fn20471(m, l2, ak)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto an
ao:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	eV = eU | 2
	*(*uint8)(unsafe.Add(a, uint32(l2)+25)) = uint8(eV)
	goto ap
aq:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	w = cr
	goto n
ar:
	Fn20471(m, l2, 125)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	g = H
	goto b
U:
	Fn20471(m, l2, 91)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto V
W:
	bT = *(*int32)(unsafe.Add(a, uint32(l2)))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = bU
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	e5 = e4 | 4
	*(*uint8)(unsafe.Add(a, uint32(l2)+25)) = uint8(e5)
	e6 = *(*int32)(unsafe.Add(a, uint32(bT)))
	e7 = Fn19988(m, e6, 8630351, -1, bU, -1)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if e9 != 0 {
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = fa - 8
	aN = *(*int64)(unsafe.Add(a, uint32(O)))
	if 2 <= uint64(aN) {
		goto bz
	}
	fb = *(*int32)(unsafe.Add(a, _consts[78]))
	if fb != 0 {
		goto bA
	}
bB:
	fj = *(*int32)(unsafe.Add(a, _consts[79]))
	m.T0[fj].(func(*base.Module, int32))(m, O)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
t:
	fl = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(fl)
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l2 + 26
	goto X
bz:
	*(*int64)(unsafe.Add(a, uint32(O))) = aN - 1
	goto t
bA:
	fc = *(*int32)(unsafe.Add(a, _consts[80]))
	fd = m.T0[fc].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = 25704416
	fg = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = fg - fd
	fh = 25704452
	fi = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = fi - 1
	goto bB
Z:
	Fn20471(m, l2, 44)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto aa
ab:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	fu = ft | 2
	*(*uint8)(unsafe.Add(a, uint32(l2)+25)) = uint8(fu)
	goto ac
ad:
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	x = cv
	goto l
ae:
	Fn20471(m, l2, 93)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	g = L
	goto b
}
func Fn20671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cd, b, aP, h, k, ce, cf, aQ, K, aR, aS, aT, aU, g, c, ad int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, ae, cq, af, aV, aW, L int32
	var ag, cr, cs, aX, ct, cu, aY, cv, aZ, cw, cx, a0, cy, cz, cA, cB int32
	var cC, a1, cD, a2, ah, cE, a3, a4, cF, cG, cH, E, N, cI, O, ai int32
	var cJ, w, cK, cL, F, cM, cN, a5, a6, a7, cO, a8, cP, cQ, cR, aj int32
	var cS, cT, cU, a9, cV, cW, ba, cX, cY, cZ, c0, bb, bc, ak, bd, al int32
	var be, bf, c1, c2, c3, c4, bg, c5, bh, am, bi, c6, bj, P, c7, c8 int32
	var c9, da, db, dc, bk, dd, de, df, dg, bl, dh, bm, bn, di, dj, dk int32
	var dl, dm, dn, do, bo, an, bp, dp, dq, dr, bq, ao, ds, dt, du, dv int32
	var dw, dx, br, bs, bt, dy, dz, dA, ap, dB, dC, x, aq, bu, dD, ar int32
	var dE, dF, as, bv, Q, at, bw, dG, dH, dI, y, bx, dJ, dK, by, R int32
	var dL, G, z, A, bz, dM, bA, r, bB, dN, S, dO, bC, dP, dQ, bD int32
	var dR, dS, bE, dT, dU, au, bF, T, bG, dV, dW, bH, U, av, s, H int32
	var d, bI, l, dX, B, bJ, I, J, aw, bK, bL, p, ax, dY, bM, i int32
	var bN, dZ, d0, bO, bP, d1, d2, ay, bQ, d3, d4, V, bR, bS, bT, d5 int32
	var bU, az, W, bV, d6, bW, aA, aB, aC, bX, d7, d8, bY, bZ, aD, X int32
	var d9, ea, Y, aE, eb, ec, ed, ee, ef, eg, aF, n, eh, ei, ej, ek int32
	var b0, el, Z, C, aG, em, en, eo, ep, b1, b2, eq, er, es, aH, et int32
	var eu, ev, ew, ex, ey, ez, aI, b3, eA, eB, eC, b4, eD, o, eE, aa int32
	var eF, j, eG, eH, eI, b5, aJ, b6, eJ, eK, eL, eM, aK, b7, ab, b8 int32
	var aL, aM, eN, b9, eO, ca, eP, t, q, u, v, cb, e, f int32
	var aN, cc, aO, ac, D int64
	_, _, _, _ = cy, cQ, dy, er
	cd = m.G0
	b = cd - 96
	m.G0 = b
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aP&4 != 0 {
		e = b
		f = 1
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aP&64 == 0 {
		goto v
	}
	K = b + 20
	aR = b + 56
	aS = b + 80
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	g = 2
	c = l1
	ad = 0
w:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cg | 4
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 0
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = aN
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(K))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	ch = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ci = Fn20556(m, b+16, ch)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		e = b
		f = g
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ck&1 != 0 {
		goto x
	}
y:
	if k != 0 {
		goto z
	}
A:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 0 < cq {
		goto B
	}
	a3 = ae
C:
	if k == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if a4 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = a4 - 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 16385
	cF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cG = Fn20555(m, b+16, cF)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 0 {
		e = b
		f = g
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if E|N&16 != 0 {
		goto D
	}
	O = N & -16402
E:
	ai = O | 128
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cJ
	w = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if w != 0 {
		goto F
	}
	ba = ai
G:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba | 1048576
	cX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cY = Fn20556(m, b+16, cX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		e = b
		f = g
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c0 & -1048577
	bb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 0 < bc {
		goto H
	}
I:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+220)))
	if uint32(c6) < 2 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bj == 0 {
		goto n
	}
	P = bj
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	c8 = Fn20555(m, b+16, c7)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 != 0 {
		e = b
		f = g
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(P)+8))
	db = Fn20555(m, b+16, da)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		e = b
		f = g
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if bk != 0 {
		P = bk
		goto J
	}
n:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dd | 16385
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if de&1 != 0 {
		goto K
	}
L:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bm == 0 {
		goto o
	}
	bn = 0
	if base.B2i32(ad == bn)&base.B2i32(aT != bn) != 0 {
		goto o
	}
	di = Fn20753(m, b+16, c, bm, 9061960)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di != 0 {
		e = b
		f = g
		goto b
	}
o:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+87)))
	if dk != 0 {
		e = b
		f = g
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dl & -16385
	if E == 0 {
		goto p
	}
	dm = Fn20753(m, b+16, c, E, 9064899)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != 0 {
		e = b
		f = g
		goto b
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+87)))
	if do != 0 {
		e = b
		f = g
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if bo <= 0 {
		goto p
	}
	an = E + 8
	bp = bo
M:
	dp = *(*int32)(unsafe.Add(a, uint32(an)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+4)))
	if dq&16 != 0 {
		goto N
	}
	bq = bp - 1
	if bq != 0 {
		an = an + 16
		bp = bq
		goto M
	}
p:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ao == 0 {
		goto q
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if dt == dv {
		goto q
	}
	Fn20639(m, h, ao)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	e = b
	f = g
b:
	m.G0 = e + 96
	return f
v:
	Fn20583(m, h, l1, k)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if cf != 0 {
		goto O
	}
	aQ = 1
P:
	e = b
	f = aQ
	goto b
a:
	return 0
O:
	aQ = 2
	goto P
Q:
	if aT != 0 {
		goto R
	}
	cb = b
S:
	e = cb
	f = 1
	goto b
x:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+52))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(cn)+40)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto y
z:
	cp = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = cp + 1
	goto A
B:
	af = 52
	aV = ae
	aW = 0
T:
	L = af + aV
	ag = L - 31
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cr&4 == 0 {
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(L)))
	aX = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	if ct&4 != 0 {
		goto h
	}
	if k != 0 {
		goto U
	}
	aY = 0
V:
	cv = *(*int32)(unsafe.Add(a, uint32(h)+260))
	aZ = *(*int32)(unsafe.Add(a, uint32(L-44)))
	if aZ != 0 {
		goto W
	}
	a0 = aX
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 14130
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14131
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	cy = Fn20571(m, b+68, a0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+260)) = cv
	cA = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if cA != 0 {
		e = b
		f = g
		goto b
	}
	if k == 0 {
		goto h
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aY < cC {
		goto Y
	}
	a1 = 0
Z:
	cD = cB&65519 | a1
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(cD)
h:
	a2 = aW + 1
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if a2 < cE {
		af = af + 48
		aV = ah
		aW = a2
		goto T
	}
	a3 = ah
	goto C
U:
	cu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aY = cu
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(h)+260)) = aZ
	cw = *(*int32)(unsafe.Add(a, uint32(L)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	a0 = cx
	goto X
Y:
	a1 = 16
	goto Z
D:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cI | N&134221824 | 8
	O = N & -16385
	goto E
F:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cK&8 == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b + 16
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(F)+228))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+24))
	a5 = cM + cN
	*(*int32)(unsafe.Add(a, uint32(F)+228)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14131
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai & -134270993
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	if O&524288 != 0 {
		goto ab
	}
	a7 = 14130
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	cO = *(*int32)(unsafe.Add(a, uint32(F)))
	a8 = *(*int32)(unsafe.Add(a, uint32(cO)+132))
	if a8 < a5 {
		goto ad
	}
	cQ = Fn20528(m, b+68, w)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cS = *(*int32)(unsafe.Add(a, uint32(aj)+228))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(aj)+228)) = cS - cT
	cU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cU | a9&32784
	cV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 0 < cV {
		e = b
		f = g
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	if 0 < cW {
		e = b
		f = g
		goto b
	}
	ba = a9 | O&134254608
	goto G
aa:
	Fn19984(m, h, 8399367, 0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	e = b
	f = g
	goto b
ab:
	a7 = a6
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	Fn19984(m, F, 9244169, b)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	e = b
	f = g
	goto b
H:
	ak = 40
	bd = 0
	al = bb
	be = bc
ae:
	bf = ak + al
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bf-19))))
	if c1&8 != 0 {
		goto af
	}
	bh = al
	am = be
ag:
	bi = bd + 1
	if bi < am {
		ak = ak + 48
		bd = bi
		al = bh
		be = am
		goto ae
	}
	goto I
af:
	c2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	c3 = Fn20555(m, b+16, c2)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 != 0 {
		e = b
		f = g
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = bg
	am = c5
	goto ag
K:
	df = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+52))
	bl = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(bl)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dh
	*(*int32)(unsafe.Add(a, uint32(bl)+40)) = 0
	goto L
N:
	Fn19984(m, h, 8797160, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	e = b
	f = g
	goto b
q:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if dx&64 != 0 {
		goto ah
	}
ai:
	by = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if by != 0 {
		c = by
		ad = ad + 1
		goto w
	}
	goto Q
ah:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = br
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(aS))) = cc
	*(*int64)(unsafe.Add(a, uint32(aR))) = cc
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 14149
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14150
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b + 52
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bt != 0 {
		goto aj
	}
	ap = bs
ak:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dB & -1073741825
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	dC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 0 < dC {
		goto al
	}
am:
	dK = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if dK != 0 {
		e = b
		f = g
		goto b
	}
	goto ai
aj:
	dy = Fn20528(m, b+68, bt)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = dA
	goto ak
al:
	x = ap
	aq = 0
an:
	bu = x + aq*48
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+21)))
	if dD&8 == 0 {
		y = x
		goto e
	}
	ar = bu + 8
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+12)))
	if dE&32 == 0 {
		y = x
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dF
	as = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	if as == 0 {
		y = x
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	if bv <= 0 {
		y = x
		goto e
	}
	Q = bv
	at = as + 8
ao:
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	if bw != 0 {
		goto ap
	}
	if Q < 2 {
		goto i
	}
aq:
	Q = Q - 1
	at = at + 16
	goto ao
e:
	bx = aq + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if bx < dJ {
		x = y
		aq = bx
		goto an
	}
	goto am
ar:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = dI
	goto e
i:
	goto ar
ap:
	dG = Fn20528(m, b+68, bw)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG != 0 {
		goto i
	}
	if 1 < Q {
		goto aq
	}
	goto i
R:
	R = 0
	dL = m.G0
	G = dL - 112
	m.G0 = G
	z = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if z == R {
		t = R
		q = b
		u = G
		v = g
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	dM = *(*int32)(unsafe.Add(a, uint32(bz)+128))
	if A <= dM {
		goto as
	}
	Fn19984(m, h, 8797126, 0)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	t = 1
	q = b
	u = G
	v = g
d:
	m.G0 = u + 112
	if t != 0 {
		e = q
		f = v
		goto b
	}
	cb = q
	goto S
as:
	if A <= 0 {
		goto r
	}
	bA = A & 3
	if 4 <= uint32(A) {
		goto at
	}
	bF = R
au:
	T = bF<<4 + z + 17
	bG = bA
av:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	dW = dV & 65531
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(dW)
	bH = bG - 1
	if bH != 0 {
		T = T + 16
		bG = bH
		goto av
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 0
	U = l1
aw:
	av = *(*int32)(unsafe.Add(a, uint32(U)+44))
	if av != 0 {
		goto ax
	}
	s = U
	H = b
	d = G
	bI = A
	l = h
	dX = z + 8
	B = G + 60
	bJ = z
	I = bz
	J = g
ay:
	if bI <= 0 {
		goto az
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bK = 0
	bL = bK
	p = dX
	ax = bK
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = -1
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if dY&4 != 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(p)))
	if bM == 0 {
		goto j
	}
	i = bM
aB:
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bN&532480 == 0 {
		goto s
	}
	if bN&524288 != 0 {
		goto aC
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d0 != 114 {
		goto s
	}
	bO = i + 12
aD:
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bP != 0 {
		i = bP
		goto aB
	}
j:
	aK = bL
aE:
	b7 = ax + 1
	ab = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if b7 < ab {
		bL = aK
		p = p + 16
		ax = b7
		goto aA
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+48))
	if b8 == 0 {
		goto aF
	}
	if aK != 0 {
		s = b8
		bI = ab
		goto ay
	}
aF:
	if ab <= 0 {
		goto aG
	}
	aL = bJ + 17
	aM = 0
aH:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if eN&4 == 0 {
		goto aI
	}
	ca = aM + 1
	if ab != ca {
		aL = aL + 16
		aM = ca
		goto aH
	}
	t = 0
	q = H
	u = d
	v = J
	goto d
at:
	r = z + 65
	bB = R
aJ:
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	S = 65531
	dO = dN & S
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(dO)
	bC = r - 48
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	dQ = dP & S
	*(*uint16)(unsafe.Add(a, uint32(bC))) = uint16(dQ)
	bD = r - 32
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	dS = dR & S
	*(*uint16)(unsafe.Add(a, uint32(bD))) = uint16(dS)
	bE = r - 16
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	dU = dT & S
	*(*uint16)(unsafe.Add(a, uint32(bE))) = uint16(dU)
	au = bB + 4
	if A&2147483644 != au {
		r = r - -64
		bB = au
		goto aJ
	}
	if bA == 0 {
		goto r
	}
	bF = au
	goto au
ax:
	*(*int32)(unsafe.Add(a, uint32(av)+48)) = U
	U = av
	goto aw
aK:
	t = 1
	q = H
	u = d
	v = J
	goto d
az:
	t = 0
	q = H
	u = d
	v = J
	goto d
f:
	goto aK
aL:
	d1 = Fn20636(m, i, d+44, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 != 0 {
		goto aM
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d5 != 60 {
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bU <= 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = 0
aN:
	bV = aw + 8 + W<<4
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+9)))
	if d6&3 != 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if bW == 0 {
		goto aO
	}
	if az == 0 {
		goto g
	}
	aA = bW
	aB = az
aP:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC == bX {
		goto aQ
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[83]))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[83]))))
	if d7 != d8 {
		goto g
	}
aR:
	bY = 1
	aA = aA + bY
	aB = aB + bY
	goto aP
s:
	goto aL
aC:
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bO = dZ + 8
	goto aD
l:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+220)))
	if uint32(eF) <= 1 {
		goto aS
	}
aT:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(p)+9)))
	eM = eL | 4
	*(*uint16)(unsafe.Add(a, uint32(p)+9)) = uint16(eM)
	goto j
aM:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if base.B2i32(0 < ay)&base.B2i32(ay <= bQ) != 0 {
		aa = ay
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bQ
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 9061960
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ax + 1
	Fn19984(m, l, 8959430, d+32)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l)))
	V = i
aU:
	bR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if bR&3 == 0 {
		goto aV
	}
aW:
	bT = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bT != 0 {
		V = bT
		goto aU
	}
	goto f
aX:
	if bR&1073741824 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d4)+68)) = bS
	goto f
aV:
	bS = *(*int32)(unsafe.Add(a, uint32(V)+36))
	if 0 < bS {
		goto aX
	}
	goto aW
k:
	aD = 0
	X = Fn20565(m, I, i, aD, aD)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if ea != 0 {
		o = aD
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = aO
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(B))) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+91)))
	ec = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+91)) = uint8(ec)
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 524417
	ed = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ed
	ee = Fn20556(m, d+48, X)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(aE)+91)) = uint8(eb)
	if ee != 0 {
		goto t
	}
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if eg <= 0 {
		goto t
	}
	aF = Y + 8
	n = 1
aY:
	eh = *(*int32)(unsafe.Add(a, uint32(aF)))
	ei = Fn20718(m, 0, eh, X, -1)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if uint32(ei) < 2 {
		goto aZ
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Y)))
	if n < ek {
		aF = aF + 16
		n = n + 1
		goto aY
	}
t:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = b0
	o = b0
c:
	if X != 0 {
		goto a0
	}
a1:
	if o <= 0 {
		aK = 1
		goto aE
	}
	aa = o
	goto l
g:
	bZ = W + 1
	if bZ != bU {
		W = bZ
		goto aN
	}
	goto k
u:
	aa = W + 1
	goto l
aO:
	if az == 0 {
		goto u
	}
	goto g
aQ:
	if aC != 0 {
		goto aR
	}
	goto u
aZ:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l)+220)))
	if uint32(el) < 2 {
		o = n
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(B))) = ac
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(C)+91)))
	em = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+91)) = uint8(em)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Z
	en = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = en
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = d + 48
	eo = *(*int32)(unsafe.Add(a, uint32(l)+228))
	ep = *(*int32)(unsafe.Add(a, uint32(i)+24))
	b1 = eo + ep
	*(*int32)(unsafe.Add(a, uint32(l)+228)) = b1
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 524417
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 14131
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = l
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+132))
	if b2 < b1 {
		goto a2
	}
	er = Fn20528(m, d+84, i)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+84))
	et = *(*int32)(unsafe.Add(a, uint32(aH)+228))
	eu = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(aH)+228)) = et - eu
	ev = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ev | ew&32784
	ex = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if 0 < ex {
		goto a3
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aH)+40))
	*(*uint8)(unsafe.Add(a, uint32(C)+91)) = uint8(aG)
	if 0 < ey {
		o = n
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ez <= 0 {
		o = n
		goto c
	}
	aI = Z + 8
	b3 = 0
a4:
	eA = *(*int32)(unsafe.Add(a, uint32(aI)))
	eB = Fn20718(m, 0, eA, i, -1)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if uint32(eB) < 2 {
		o = n
		goto c
	}
	b4 = b3 + 1
	eD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b4 < eD {
		aI = aI + 16
		b3 = b4
		goto a4
	}
	o = n
	goto c
a2:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b2
	Fn19984(m, l, 9244169, d+16)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(C)+91)) = uint8(aG)
	o = n
	goto c
a3:
	*(*uint8)(unsafe.Add(a, uint32(C)+91)) = uint8(aG)
	o = n
	goto c
a0:
	Fn19924(m, I, X)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto a1
aS:
	j = Fn19943(m, I, 52)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(j))) = D
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	eH = 65535
	*(*uint16)(unsafe.Add(a, uint32(j)+34)) = uint16(eH)
	eI = 156
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(eI)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 276826112
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if i == b5 {
		goto a5
	}
	aJ = b5
a6:
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if eJ == 114 {
		aJ = b6
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = j
a7:
	Fn19924(m, I, i)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(p)+12)) = uint16(aa)
	goto aT
a5:
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	goto a7
aG:
	t = 0
	q = H
	u = d
	v = J
	goto d
aI:
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM + b9
	Fn19984(m, l, 8482301, d)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	t = b9
	q = H
	u = d
	v = J
	goto d
}
func Fn20798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aJ, k, b, l, b6, aK, b7, b8, b9, L, aL, X, ca, cb, cc, cd int32
	var ce, N, Y, cf, cg, ch, ci, n, O, cj, ck, cl, aM, cm, aN, aO int32
	var cn, co, cp, cq, o, Z, cr, cs, ct, cu, P, aP, cv, cw, aa, ab int32
	var cx, cy, cz, aQ, cA, p, cB, ac, cC, aR, aS, aT, aU, aV, cD, aW int32
	var aX, aY, cE, d, g, aZ, a0, q, ad, cF, cG, cH, cI, r, cJ, a1 int32
	var a2, a3, ae, cK, cL, cM, cN, s, af, cO, cP, cQ, cR, t, a4, ag int32
	var cS, cT, cU, cV, u, a5, cW, cX, ah, cY, ai, cZ, a6, aj, c0, c1 int32
	var c2, c3, Q, a7, a8, c4, a9, ba, c5, h, c6, bb, c7, c8, c9, bc int32
	var bd, be, ak, da, db, dc, dd, v, bf, de, df, dg, dh, bg, di, al int32
	var dj, bh, bi, bj, w, dk, am, dl, dm, dn, x, i, bk, bl, do, bm int32
	var bn, dp, bo, bp, bq, y, br, an, ao, bs, z, dq, ap, dr, ds, dt int32
	var A, bt, aq, du, bu, dv, dw, dx, R, B, bv, C, ar, bw, bx, by int32
	var bz, as, bA, bB, bC, dy, bD, dz, bE, at, bF, j, bG, bH, bI, bJ int32
	var bK, bL, bM, au, dA, dB, dC, dD, D, bN, bO, dE, av, bP, c, e int32
	var f, aw, ax, S, bQ, bR, ay, dF, dG, dH, dI, E, dJ, bS, az, dK int32
	var dL, dM, dN, F, bT, aA, T, bU, dO, dP, bV, aB, dQ, dR, dS, dT int32
	var G, bW, bX, bY, aC, dU, dV, dW, dX, H, bZ, aD, dY, dZ, d0, d1 int32
	var I, aE, d2, d3, d4, d5, J, aF, d6, aG, d7, d8, aH, aI, d9, ea int32
	var eb, ec, K, b0, b1, b2, U, ed, ee, ef, eg, eh, b3, V, ei, b4 int32
	var ej, ek, el, W, b5 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cg, co, cs, cy, cG, cL, cP, cT, c1, c8, db, dg, dl, dr, dv, dB
	_, _, _, _, _, _, _, _ = dG, dL, dR, dV, dZ, d3, ea, ej
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = k
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l5 == 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b6 <= l {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = b9 + l*20
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(L))) = 17
	aL = l
o:
	X = l5 + 1
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l6 != 0 {
		goto p
	}
q:
	cd = Fn20544(m, b, 92, cb, X, ca, l6, -9)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	N = cd + 2
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cf <= Y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y + 1
	ci = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = ci + Y*20
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(n))) = 14
s:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cj = *(*int32)(unsafe.Add(a, uint32(b)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+87)))
	if ck != 0 {
		goto t
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aM = cl + aL*20
u:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = O
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aN = cm - 1
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cn <= O {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O + 1
	cq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = cq + O*20
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(o))) = 82
w:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cr <= Z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z + 1
	cu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = cu + Z*20
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = l5
	*(*int64)(unsafe.Add(a, uint32(P))) = 4294967369
e:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+87)))
	if cw != 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aa <= 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cx <= ab {
		goto z
	}
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + aQ
	cA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p = cA + ab*20
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(p))) = 61
f:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	switch cB - 1 {
	case 0:
		goto A
	case 1:
		goto b
	case 2, 5, 9, 11:
		goto B
	case 3, 4:
		goto C
	default:
	case 7:
		goto D
	case 8:
		goto E
	case 10:
		goto F
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dA <= au {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au + 1
	dD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	D = dD + au*20
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(D))) = 86
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aH == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d9 <= aI {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI + 1
	ec = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = ec + aI*20
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = b0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = l7
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(K))) = 63
g:
	b1 = 0
	b2 = b1 - aJ
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(U)+64))
	ee = *(*int32)(unsafe.Add(a, uint32(U)+68))
	if ed+ee < b1 {
		goto I
	}
	eh = *(*int32)(unsafe.Add(a, uint32(U)+72))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(eh+b2<<2))) = b3
	V = b3
J:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ei <= V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V + 1
	el = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = el + V*20
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(W))) = 69
h:
	b5 = l
L:
	return b5
n:
	aK = 0
	b7 = Fn20127(m, b, 17, l5, aK, aK)
	a = m.M
	b8 = m.ExcPending
	if b8 == 0 {
		aL = b7
		goto o
	}
a:
	return 0
p:
	cc = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = cc + 1
	goto q
r:
	cg = Fn20127(m, b, 14, N, k, N)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto s
t:
	aM = 25704920
	goto u
v:
	co = Fn20127(m, b, 82, aO, X, aN)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto w
x:
	cs = Fn20127(m, b, 73, 1, l5, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto e
y:
	b5 = 0
	goto L
z:
	cy = Fn20127(m, b, 61, aa, k, 1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto f
c:
	ax = c + C
	S = ax + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dF <= ay {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay + 1
	dI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	E = dI + ay*20
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(E))) = 99
N:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if dJ != 4 {
		goto i
	}
	bS = B + 1
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dK <= az {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az + 1
	dN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = dN + az*20
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(F))) = 140
i:
	if 0 < C {
		goto P
	}
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dU <= aC {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC + 1
	dX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = dX + aC*20
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bZ
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(H))) = 128
S:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dY <= aD {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = d1 + aD*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(I))) = 99
U:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d2 <= aE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = d5 + aE*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(J))) = 64908
W:
	if f == 0 {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(aF) {
		goto j
	}
	d6 = aF + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(d6)
	*(*int32)(unsafe.Add(a, uint32(l0+aF<<2)+136)) = f
j:
	if aw != 0 {
		goto X
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e <= d8 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	goto b
k:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	av = 1
	bP = dE + av
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bP
	c = bP
	e = av
	f = bO
	aw = av
	goto c
C:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	C = *(*int32)(unsafe.Add(a, uint32(bv)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if ar != 0 {
		goto Y
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bE = 1
	at = dz + bE
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = at
	bF = C + 2
	if bF == bE {
		bO = at
		goto k
	}
	j = bF
	bG = at
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j <= bH {
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bJ + j
	bK = bJ + 1
ab:
	c = bK
	e = j
	f = bG
	aw = 0
	goto c
F:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if bk == 0 {
		goto ac
	}
	an = i
	ao = bk
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(z)+112))
	ap = *(*int32)(unsafe.Add(a, uint32(z)+108))
	if dq <= ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z)+108)) = ap + 1
	dt = *(*int32)(unsafe.Add(a, uint32(z)+104))
	A = dt + ap*20
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(A))) = 81
af:
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	du = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if du <= aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq + 1
	dx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = dx + aq*20
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(R))) = 12
	goto b
D:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(w)+112))
	am = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if dk <= am {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w)+108)) = am + 1
	dn = *(*int32)(unsafe.Add(a, uint32(w)+104))
	x = dn + am*20
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(x))) = 81
	goto b
E:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if a8 == 0 {
		goto ai
	}
	ba = a8 - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ba)
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+ba&255<<2)+136))
	h = c5
aj:
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	c8 = Fn20544(m, b, 99, c6, bb, h, c7, bb)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	da = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if da <= ak {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak + 1
	dd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = dd + ak*20
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(v))) = 64908
al:
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 0 < bf {
		goto am
	}
an:
	if h == 0 {
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(al) {
		goto b
	}
	dj = al + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(dj)
	*(*int32)(unsafe.Add(a, uint32(l0+al<<2)+136)) = h
	goto b
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c0 <= aj {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = c3 + aj*20
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(Q))) = 4294967369
	goto b
B:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if ac == 0 {
		goto ap
	}
	aS = ac - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aS)
	aT = aS & 255
	aU = *(*int32)(unsafe.Add(a, uint32(l0+aT<<2)+136))
	if aT != 0 {
		goto aq
	}
	aV = aU
ar:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aW = cD + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aW
	d = aV
	g = aW
as:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cF <= ad {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 1
	cI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = cI + ad*20
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(r))) = 99
au:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if cJ != 3 {
		goto l
	}
	a1 = q + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cK <= ae {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae + 1
	cN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = cN + ae*20
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(s))) = 64908
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cO <= af {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af + 1
	cR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = cR + af*20
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t))) = 129
ax:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cS <= ag {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag + 1
	cV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = cV + ag*20
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u))) = 130
az:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < a5 {
		goto aA
	}
aB:
	if g == 0 {
		goto m
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(ah) {
		goto m
	}
	cY = ah + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(cY)
	*(*int32)(unsafe.Add(a, uint32(l0+ah<<2)+136)) = g
m:
	if d == 0 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(ai) {
		goto b
	}
	cZ = ai + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(cZ)
	*(*int32)(unsafe.Add(a, uint32(l0+ai<<2)+136)) = d
	goto b
aq:
	aX = 2
	aY = ac - aX
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aY)
	cE = *(*int32)(unsafe.Add(a, uint32(l0+aY&255<<(uint(aX)%32))+136))
	d = aU
	g = cE
	goto as
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aR = cC + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aR
	aV = aR
	goto ar
at:
	cG = Fn20127(m, b, 99, a0, aZ, d)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto au
av:
	cL = Fn20116(m, b, 140, a1, d, a3, a2)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto l
aw:
	cP = Fn20127(m, b, 129, q, g, 0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto ax
ay:
	cT = Fn20127(m, b, 130, q, d, g)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto az
aA:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cX = 8
	*(*uint16)(unsafe.Add(a, uint32(cW+a5*20-18))) = uint16(cX)
	goto aB
ao:
	c1 = Fn20127(m, b, 73, 1, a6, 0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
ai:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a9 = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = a9
	h = a9
	goto aj
ak:
	db = Fn20116(m, b, 140, be, h, bd, bc)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto al
am:
	de = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	df = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dg = Fn20128(m, b, 185, bf, 0, de, df)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bg = 0
	Fn20603(m, l0, bg, 9060137, bg)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto an
ah:
	dl = Fn20127(m, w, 81, bj, bi, bh)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto b
ac:
	if i == 1 {
		goto aC
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i <= bo {
		goto aD
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bq + i
	y = bq + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = y
	br = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = br
	an = br
	ao = y
	goto ad
aC:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if bl != 0 {
		bn = bl - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bn)
		dp = *(*int32)(unsafe.Add(a, uint32(l0+bn&255<<2)+136))
		y = dp
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bm = do + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bm
	y = bm
	goto d
aD:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bo - i
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bp + i
	y = bp
	goto d
ae:
	dr = Fn20127(m, z, 81, bs, ao, an)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto af
ag:
	bu = 0
	dv = Fn20127(m, b, 12, bt, bu, bu)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
Y:
	bw = 1
	bx = ar - bw
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bx)
	by = bx & 255
	bz = 2
	as = *(*int32)(unsafe.Add(a, uint32(l0+by<<(uint(bz)%32))+136))
	bA = C + bz
	if bA != bw {
		j = bA
		bG = as
		goto Z
	}
	if by == 0 {
		bO = as
		goto k
	}
	bB = 2
	bC = ar - bB
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bC)
	dy = *(*int32)(unsafe.Add(a, uint32(l0+bC&255<<(uint(bB)%32))+136))
	bD = 1
	c = dy
	e = bD
	f = as
	aw = bD
	goto c
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bH - j
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bI + j
	bK = bI
	goto ab
G:
	dB = Fn20127(m, b, 86, bM, bL, 0)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
M:
	dG = Fn20127(m, b, 99, bR, bQ, S)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto N
O:
	dL = Fn20127(m, b, 140, bS, S, 0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto i
P:
	aA = bv + 20
	T = c
	bU = C
aE:
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	bV = dO + dP - 1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dQ <= aB {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB + 1
	dT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = dT + aB*20
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bW
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(G))) = 83
aG:
	bX = 1
	bY = bU - bX
	if bY != 0 {
		aA = aA + 16
		T = T + bX
		bU = bY
		goto aE
	}
	goto Q
aF:
	dR = Fn20127(m, b, 83, bV, T, 0)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto aG
R:
	dV = Fn20127(m, b, 128, B, ax, 0)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto S
T:
	dZ = Fn20127(m, b, 99, c, e, f)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto U
V:
	d3 = Fn20116(m, b, 140, B, f, c, e)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto W
X:
	if c == 0 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(aG) {
		goto b
	}
	d7 = aG + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(d7)
	*(*int32)(unsafe.Add(a, uint32(l0+aG<<2)+136)) = c
	goto b
H:
	ea = Fn20127(m, b, 63, aH, l7, 0)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto g
I:
	Fn20684(m, U, b, b2)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	V = eg
	goto J
K:
	b4 = 0
	ej = Fn20127(m, b, 69, l4, b4, b4)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn22462(m *base.Module, l0 int32) {
	a := m.M
	var d, cq, b, ad, cr, cs, P, ae, af, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, ag, cE, c, Q, cF, cG, H, ah, ai, cH, aj, I int32
	var cI, ak, cJ, cK, R, al, am, cL, an, cM, ao, f, ap, cN, cO, aq int32
	var J, K, cP, cQ, ar, cR, cS, cT, cU, S, as, T, at, cV, cW, au int32
	var av, aw, g, ax, cX, cY, L, cZ, c0, ay, c1, c2, c3, c4, U, az int32
	var V, aA, c5, c6, aB, aC, aD, h, aE, c7, c8, N, c9, da, aF, db int32
	var dc, dd, de, W, aG, X, aH, df, dg, aI, aJ, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, aK, i, aL, aM, dN int32
	var dO, aN, dP, dQ, dR, aO, dS, dT, j, aP, aQ, dU, dV, aR, dW, dX int32
	var dY, aS, dZ, d0, k, aT, Y, aU, d1, d2, aV, d3, d4, d5, aW, d6 int32
	var d7, l, aX, aY, d8, aZ, d9, ea, eb, a0, ec, ed, e, ee, n, a1 int32
	var a2, ef, a3, eg, eh, ei, a4, ej, ek, a5, el, em, o, a6, a7, en int32
	var eo, a8, ep, eq, er, a9, es, et, eu, p, ba, bb, ev, ew, bc, ex int32
	var ey, ez, bd, eA, eB, eC, q, be, bf, eD, bg, eE, eF, eG, bh, eH int32
	var eI, bi, eJ, eK, r, bj, bk, eL, eM, bl, eN, eO, eP, bm, eQ, eR int32
	var s, bn, bo, eS, eT, bp, eU, eV, eW, bq, eX, eY, t, br, bs, eZ int32
	var e0, bt, e1, e2, e3, bu, e4, e5, u, bv, bw, e6, e7, bx, e8, e9 int32
	var fa, by, fb, fc, v, bz, bA, bB, fd, fe, bC, ff, fg, fh, bD, fi int32
	var fj, w, bE, bF, fk, bG, fl, fm, fn, bH, fo, fp, fq, x, bI, bJ int32
	var fr, fs, bK, ft, fu, fv, bL, fw, fx, y, bM, bN, fy, fz, bO, fA int32
	var fB, fC, bP, fD, fE, z, bQ, Z, fF, bR, fG, fH, bS, fI, fJ, fK int32
	var bT, fL, fM, A, bU, bV, fN, bW, fO, fP, fQ, bX, fR, fS, B, bY int32
	var bZ, fT, fU, b0, fV, fW, fX, b1, fY, fZ, f0, aa, b2, ab, C, b3 int32
	var b4, f1, f2, b5, f3, f4, f5, b6, f6, f7, b7, f8, f9, ga, ac, gb int32
	var gc, b8, D, b9, ca, gd, ge, cb, gf, gg, gh, cc, gi, gj, cd, gk int32
	var E, ce, cf, gl, gm, cg, gn, gp, gq, ch, gr, gs, F, ci, cj, gt int32
	var gu, ck, gv, gw, gx, cl, gy, gz, G, cm, cn, gA, gB, gC, gD, co int32
	var gE, gF, gG, cp, gH, gI int32
	var O int64
	d = 0
	cq = m.G0
	b = cq - 32
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if cr == d {
		goto D
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	c = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if c <= 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if cF == 0 {
		goto E
	}
	if Q == 0 {
		goto b
	}
	aD = c & 3
	if 4 <= uint32(c) {
		goto F
	}
	aG = d
G:
	X = aG<<2 + l0 + 248
	aH = aD
H:
	df = *(*int32)(unsafe.Add(a, uint32(X)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+24))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(b+dg))) = uint8(aI)
	aJ = aH - aI
	if aJ != 0 {
		X = X + 4
		aH = aJ
		goto H
	}
b:
	dh = int32(*(*int8)(unsafe.Add(a, uint32(b)+15)))
	di = int32(*(*int8)(unsafe.Add(a, uint32(b)+31)))
	dj = int32(*(*int8)(unsafe.Add(a, uint32(b)+14)))
	dk = int32(*(*int8)(unsafe.Add(a, uint32(b)+30)))
	dl = int32(*(*int8)(unsafe.Add(a, uint32(b)+13)))
	dm = int32(*(*int8)(unsafe.Add(a, uint32(b)+29)))
	dn = int32(*(*int8)(unsafe.Add(a, uint32(b)+12)))
	do = int32(*(*int8)(unsafe.Add(a, uint32(b)+28)))
	dp = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	dq = int32(*(*int8)(unsafe.Add(a, uint32(b)+27)))
	dr = int32(*(*int8)(unsafe.Add(a, uint32(b)+10)))
	ds = int32(*(*int8)(unsafe.Add(a, uint32(b)+26)))
	dt = int32(*(*int8)(unsafe.Add(a, uint32(b)+9)))
	du = int32(*(*int8)(unsafe.Add(a, uint32(b)+25)))
	dv = int32(*(*int8)(unsafe.Add(a, uint32(b)+8)))
	dw = int32(*(*int8)(unsafe.Add(a, uint32(b)+24)))
	dx = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	dy = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	dz = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	dA = int32(*(*int8)(unsafe.Add(a, uint32(b)+22)))
	dB = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	dC = int32(*(*int8)(unsafe.Add(a, uint32(b)+21)))
	dD = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	dE = int32(*(*int8)(unsafe.Add(a, uint32(b)+20)))
	dF = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	dG = int32(*(*int8)(unsafe.Add(a, uint32(b)+19)))
	dH = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	dI = int32(*(*int8)(unsafe.Add(a, uint32(b)+18)))
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	dK = int32(*(*int8)(unsafe.Add(a, uint32(b)+17)))
	dL = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	dM = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	aK = dh + (di + (dj + (dk + (dl + (dm + (dn + (do + (dp + (dq + (dr + (ds + (dt + (du + (dv + (dw + (dx + (dy + (dz + (dA + (dB + (dC + (dD + (dE + (dF + (dG + (dH + (dI + (dJ + (dK + (dL + dM))))))))))))))))))))))))))))))
	if aK == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + aM
	dN = 255
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(dN)
	dO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aN = dO - aM
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aN
	if aN != 0 {
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dQ = m.T0[dP].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = 24
	dS = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.T0[dS].(func(*base.Module, int32))(m, l0)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP + aQ
	dU = 204
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(dU)
	dV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = dV - aQ
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aR
	if aR != 0 {
		goto g
	}
	dW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dX = m.T0[dW].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX != 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = 24
	dZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.T0[dZ].(func(*base.Module, int32))(m, l0)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT + Y
	aU = aK<<(uint(Y)%32) + 2
	d1 = int32(uint32(aU) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(d1)
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aV = d2 - Y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aV
	if aV != 0 {
		goto h
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d4 = m.T0[d3].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if d4 != 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = 24
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.T0[d6].(func(*base.Module, int32))(m, l0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX + aY
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(aU)
	d8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aZ = d8 - aY
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aZ
	if aZ != 0 {
		goto i
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ea = m.T0[d9].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a0)+20)) = 24
	ec = *(*int32)(unsafe.Add(a, uint32(a0)))
	m.T0[ec].(func(*base.Module, int32))(m, l0)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
i:
	e = 0
I:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+e))))
	if ee == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1 + a2
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(e)
	ef = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a3 = ef - a2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a3
	if a3 != 0 {
		goto j
	}
	eg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eh = m.T0[eg].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh != 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = 24
	ej = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.T0[ej].(func(*base.Module, int32))(m, l0)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
j:
	a5 = l0 + e
	el = int32(*(*uint8)(unsafe.Add(a, uint32(a5+120))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(a5+136))))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6 + a7
	en = el + em<<4
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(en)
	eo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a8 = eo - a7
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a8
	if a8 != 0 {
		goto d
	}
	ep = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eq = m.T0[ep].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq != 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = 24
	es = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.T0[es].(func(*base.Module, int32))(m, l0)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
d:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(e+b))))
	if eu == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba + bb
	ev = e | 16
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(ev)
	ew = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bc = ew - bb
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bc
	if bc != 0 {
		goto k
	}
	ex = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ey = m.T0[ex].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey != 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bd)+20)) = 24
	eA = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.T0[eA].(func(*base.Module, int32))(m, l0)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
k:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e+152))))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = be + bf
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(eC)
	eD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bg = eD - bf
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bg
	if bg != 0 {
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eF = m.T0[eE].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF != 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = 24
	eH = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.T0[eH].(func(*base.Module, int32))(m, l0)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
e:
	bi = e + 1
	if bi != 16 {
		e = bi
		goto I
	}
c:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	eK = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	if eJ != eK {
		goto J
	}
K:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	bJ = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI + bJ
	fr = 255
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(fr)
	fs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bK = fs - bJ
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bK
	if bK != 0 {
		goto l
	}
	ft = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fu = m.T0[ft].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if fu != 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bL)+20)) = 24
	fw = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.T0[fw].(func(*base.Module, int32))(m, l0)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bM + bN
	fy = 218
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(fy)
	fz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bO = fz - bN
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bO
	if bO != 0 {
		goto m
	}
	fA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fB = m.T0[fA].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fB != 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bP)+20)) = 24
	fD = *(*int32)(unsafe.Add(a, uint32(bP)))
	m.T0[fD].(func(*base.Module, int32))(m, l0)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = bQ + Z
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	bR = fF<<(uint(Z)%32) + 6
	fG = int32(uint32(bR) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(fG)
	fH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bS = fH - Z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bS
	if bS != 0 {
		goto n
	}
	fI = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fJ = m.T0[fI].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if fJ != 0 {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = 24
	fL = *(*int32)(unsafe.Add(a, uint32(bT)))
	m.T0[fL].(func(*base.Module, int32))(m, l0)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
n:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(A)))
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bU + bV
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(bR)
	fN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bW = fN - bV
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bW
	if bW != 0 {
		goto o
	}
	fO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fP = m.T0[fO].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if fP != 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bX)+20)) = 24
	fR = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.T0[fR].(func(*base.Module, int32))(m, l0)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
o:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = bY + bZ
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(fT)
	fU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b0 = fU - bZ
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b0
	if b0 != 0 {
		goto p
	}
	fV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fW = m.T0[fV].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if fW != 0 {
		goto p
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b1)+20)) = 24
	fY = *(*int32)(unsafe.Add(a, uint32(b1)))
	m.T0[fY].(func(*base.Module, int32))(m, l0)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
p:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if 0 < f0 {
		goto L
	}
M:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(E)))
	cf = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce + cf
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(gl)
	gm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cg = gm - cf
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cg
	if cg != 0 {
		goto q
	}
	gn = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gp = m.T0[gn].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if gp != 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ch)+20)) = 24
	gr = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.T0[gr].(func(*base.Module, int32))(m, l0)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
q:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ci + cj
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(gt)
	gu = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ck = gu - cj
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ck
	if ck != 0 {
		goto r
	}
	gv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gw = m.T0[gv].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw != 0 {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cl)+20)) = 24
	gy = *(*int32)(unsafe.Add(a, uint32(cl)))
	m.T0[gy].(func(*base.Module, int32))(m, l0)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(G)))
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = cm + cn
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	gC = gA + gB<<4
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(gC)
	gD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	co = gD - cn
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = co
	if co != 0 {
		goto s
	}
	gE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gF = m.T0[gE].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	if gF != 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cp)+20)) = 24
	gH = *(*int32)(unsafe.Add(a, uint32(cp)))
	m.T0[gH].(func(*base.Module, int32))(m, l0)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
s:
	m.G0 = b + 32
	return
D:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if cs <= 0 {
		goto c
	}
	P = l0 + 248
	ae = d
N:
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if ct == 0 {
		goto O
	}
P:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	if cw == 0 {
		goto Q
	}
R:
	cx = *(*int32)(unsafe.Add(a, uint32(af)+20))
	Fn22467(m, l0, cx, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
Q:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if cz == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+20))
	if cB != 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)+24))
	Fn22467(m, l0, cC, 1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
t:
	ag = ae + 1
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if ag < cE {
		P = P + 4
		ae = ag
		goto N
	}
	goto c
O:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if cu == 0 {
		goto R
	}
	goto P
a:
	return
E:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if cG == 0 {
		goto S
	}
	if Q == 0 {
		goto b
	}
	aw = c & 3
	if 4 <= uint32(c) {
		goto T
	}
	az = d
U:
	V = az<<2 + l0 + 248
	aA = aw
V:
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+24))
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(b+c6))) = uint8(aB)
	aC = aA - aB
	if aC != 0 {
		V = V + 4
		aA = aC
		goto V
	}
	goto b
S:
	if Q != 0 {
		goto W
	}
	ao = c & 3
	if 4 <= uint32(c) {
		goto X
	}
	as = d
Y:
	T = as<<2 + l0 + 248
	at = ao
Z:
	cV = *(*int32)(unsafe.Add(a, uint32(T)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+20))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(cW+(b+16)))) = uint8(au)
	av = at - au
	if av != 0 {
		T = T + 4
		at = av
		goto Z
	}
	goto b
W:
	if c != 1 {
		goto aa
	}
	al = d
ab:
	am = *(*int32)(unsafe.Add(a, uint32(l0+248+al<<2)))
	cL = *(*int32)(unsafe.Add(a, uint32(am)+20))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(cL+(b+16)))) = uint8(an)
	cM = *(*int32)(unsafe.Add(a, uint32(am)+24))
	*(*uint8)(unsafe.Add(a, uint32(b+cM))) = uint8(an)
	goto b
aa:
	H = l0 + 252
	ah = d
ac:
	ai = *(*int32)(unsafe.Add(a, uint32(H-4)))
	cH = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	aj = b + 16
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(cH+aj))) = uint8(I)
	cI = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	*(*uint8)(unsafe.Add(a, uint32(b+cI))) = uint8(I)
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	*(*uint8)(unsafe.Add(a, uint32(cJ+aj))) = uint8(I)
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	*(*uint8)(unsafe.Add(a, uint32(b+cK))) = uint8(I)
	R = ah + 2
	if c&2147483646 != R {
		H = H + 8
		ah = R
		goto ac
	}
	if c&1 == 0 {
		goto b
	}
	al = R
	goto ab
X:
	f = l0 + 260
	ap = d
ad:
	cN = *(*int32)(unsafe.Add(a, uint32(f-12)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	aq = 16
	J = b + aq
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(cO+J))) = uint8(K)
	cP = *(*int32)(unsafe.Add(a, uint32(f-8)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+20))
	*(*uint8)(unsafe.Add(a, uint32(cQ+J))) = uint8(K)
	ar = 4
	cR = *(*int32)(unsafe.Add(a, uint32(f-ar)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+20))
	*(*uint8)(unsafe.Add(a, uint32(cS+J))) = uint8(K)
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	*(*uint8)(unsafe.Add(a, uint32(cU+J))) = uint8(K)
	S = ap + ar
	if c&2147483644 != S {
		f = f + aq
		ap = S
		goto ad
	}
	if ao == 0 {
		goto b
	}
	as = S
	goto Y
T:
	g = l0 + 260
	ax = d
ae:
	cX = *(*int32)(unsafe.Add(a, uint32(g-12)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+24))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(b+cY))) = uint8(L)
	cZ = *(*int32)(unsafe.Add(a, uint32(g-8)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+24))
	*(*uint8)(unsafe.Add(a, uint32(b+c0))) = uint8(L)
	ay = 4
	c1 = *(*int32)(unsafe.Add(a, uint32(g-ay)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+24))
	*(*uint8)(unsafe.Add(a, uint32(b+c2))) = uint8(L)
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+24))
	*(*uint8)(unsafe.Add(a, uint32(b+c4))) = uint8(L)
	U = ax + ay
	if c&2147483644 != U {
		g = g + 16
		ax = U
		goto ae
	}
	if aw == 0 {
		goto b
	}
	az = U
	goto U
F:
	h = l0 + 260
	aE = d
af:
	c7 = *(*int32)(unsafe.Add(a, uint32(h-12)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+24))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b+c8))) = uint8(N)
	c9 = *(*int32)(unsafe.Add(a, uint32(h-8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+24))
	*(*uint8)(unsafe.Add(a, uint32(b+da))) = uint8(N)
	aF = 4
	db = *(*int32)(unsafe.Add(a, uint32(h-aF)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+24))
	*(*uint8)(unsafe.Add(a, uint32(b+dc))) = uint8(N)
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+24))
	*(*uint8)(unsafe.Add(a, uint32(b+de))) = uint8(N)
	W = aE + aF
	if c&2147483644 != W {
		h = h + 16
		aE = W
		goto af
	}
	if aD == 0 {
		goto b
	}
	aG = W
	goto G
J:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj + bk
	eL = 255
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(eL)
	eM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bl = eM - bk
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bl
	if bl != 0 {
		goto u
	}
	eN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	eO = m.T0[eN].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if eO != 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bm)+20)) = 24
	eQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.T0[eQ].(func(*base.Module, int32))(m, l0)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
u:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn + bo
	eS = 221
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(eS)
	eT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bp = eT - bo
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bp
	if bp != 0 {
		goto v
	}
	eU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eV = m.T0[eU].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV != 0 {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bq)+20)) = 24
	eX = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.T0[eX].(func(*base.Module, int32))(m, l0)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
v:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = br + bs
	eZ = 0
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(eZ)
	e0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bt = e0 - bs
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bt
	if bt != 0 {
		goto w
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	e2 = m.T0[e1].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 != 0 {
		goto w
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bu)+20)) = 24
	e4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.T0[e4].(func(*base.Module, int32))(m, l0)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
w:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv + bw
	e6 = 4
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(e6)
	e7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bx = e7 - bw
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bx
	if bx != 0 {
		goto x
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e9 = m.T0[e8].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if e9 != 0 {
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = 24
	fb = *(*int32)(unsafe.Add(a, uint32(by)))
	m.T0[fb].(func(*base.Module, int32))(m, l0)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
x:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz + bA
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	fd = int32(uint32(bB) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(fd)
	fe = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bC = fe - bA
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bC
	if bC != 0 {
		goto y
	}
	ff = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fg = m.T0[ff].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if fg != 0 {
		goto y
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bD)+20)) = 24
	fi = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.T0[fi].(func(*base.Module, int32))(m, l0)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
y:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + bF
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(bB)
	fk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bG = fk - bF
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bG
	if bG != 0 {
		goto z
	}
	fl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fm = m.T0[fl].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm != 0 {
		goto z
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bH)+20)) = 24
	fo = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.T0[fo].(func(*base.Module, int32))(m, l0)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
z:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = fq
	goto K
L:
	aa = l0 + 248
	b2 = 0
ag:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	b4 = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = b3 + b4
	f1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(f1)
	f2 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b5 = f2 - b4
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = b5
	if b5 != 0 {
		goto A
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	f4 = m.T0[f3].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 != 0 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b6)+20)) = 24
	f6 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.T0[f6].(func(*base.Module, int32))(m, l0)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
A:
	b7 = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if f8 != 0 {
		ac = b7
		goto B
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if f9 != 0 {
		ac = 0
		goto B
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	ac = ga << 4
B:
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if gb != 0 {
		goto ah
	}
	b8 = b7
ai:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	ca = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = b9 + ca
	gd = b8 + ac
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(gd)
	ge = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cb = ge - ca
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cb
	if cb != 0 {
		goto C
	}
	gf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gg = m.T0[gf].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if gg != 0 {
		goto C
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cc)+20)) = 24
	gi = *(*int32)(unsafe.Add(a, uint32(cc)))
	m.T0[gi].(func(*base.Module, int32))(m, l0)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
C:
	cd = b2 + 1
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if cd < gk {
		aa = aa + 4
		b2 = cd
		goto ag
	}
	goto M
ah:
	gc = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	b8 = gc
	goto ai
}
func Fn24845(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn25472(m, 8)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if l == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = 23941480
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dg {
		goto c
	}
	Fn26561(m, 25707412)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
		aX = 9357320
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
	hP = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn27846(m, hP)
	a = m.M
	goto c
J:
	aU = Fn26433(m, 15831, 15832, 0, l1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = aU
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dk {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = 16973
	dl = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(dl)+20)) = 16979
	dm = 1
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(dm)
	Fn24990(m, 17, 16980)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto K
q:
	dr = *(*int32)(unsafe.Add(a, _consts[86]))
	x = Fn26443(m, dr, h)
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
	hB = Fn27771(m, B)
	a = m.M
	hZ = *(*int64)(unsafe.Add(a, uint32(B)))
	h0 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	m.G0 = B + cQ
	da = 1000
	h1 = base.I64_div_s(h0, da)
	*(*float64)(unsafe.Add(a, uint32(x)+8)) = base.F64_convert_i64_s(hZ*da + h1)
	k = x
g:
	hC = 25707376
	cR = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cR + 1
	if 99 <= cR {
		goto O
	}
	hO = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn27846(m, hO)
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
	aW = 9357320
Q:
	h = aW
	goto q
P:
	aW = aV
	goto Q
N:
	e = Fn25472(m, 240)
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
	Fn25474(m, A)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 23941384
	du = Fn25595(m, e+4, l0)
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
	*(*int32)(unsafe.Add(a, uint32(aa))) = 24309316
	ab = e + 124
	dx = 0
	*(*uint16)(unsafe.Add(a, uint32(ab)+6)) = uint16(dx)
	dy = 34
	*(*uint16)(unsafe.Add(a, uint32(ab)+4)) = uint16(dy)
	*(*int32)(unsafe.Add(a, uint32(ab))) = 24309316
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
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = 16974
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(p))) = 23941868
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
	dF = Fn24869(m, l0, l1)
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
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 23941392
	f = c + 272
	dI = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(dI)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309316
	ae = *(*int32)(unsafe.Add(a, uint32(c+268)))
	if ae == 0 {
		goto X
	}
	F = Fn26959(m, ae)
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
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 23941408
	g = c + 204
	dL = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(dL)
	*(*int32)(unsafe.Add(a, uint32(g))) = 24309316
	af = *(*int32)(unsafe.Add(a, uint32(c+200)))
	if af == 0 {
		goto ab
	}
	G = Fn26959(m, af)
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
		a8 = 9357320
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
	ac = Fn25472(m, 4008)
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
	a0 = 16976
	dB = Fn26433(m, 16975, a0, a0, l1)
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
	hk = Fn28022(m, h)
	a = m.M
	i = Fn25472(m, hk+1)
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
	o = Fn25472(m, 16)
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
	hq = Fn27771(m, y)
	a = m.M
	hW = *(*int64)(unsafe.Add(a, uint32(y)))
	hX = *(*int64)(unsafe.Add(a, uint32(y)+8))
	m.G0 = y + cO
	c9 = 1000
	hY = base.I64_div_s(hX, c9)
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = base.F64_convert_i64_s(hW*c9 + hY)
	hr = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn26445(m, hr, i, o, l1)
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
	ba = Fn26851(m, 8817783, a9, c+196)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ag = Fn26853(m, ba, 23941428, ba, c+196)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if 0 < dS {
		goto k
	}
	bb = Fn26852(m, ag, 23941440, 0, c+196)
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
	dZ = Fn26711(m, f, bd, bf, bb, 0, -1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
w:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = bg
	bh = Fn26852(m, ag, 23941453, bg, c+196)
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
	d7 = Fn26711(m, g, bj, bl, bh, 0, -1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
k:
	Fn26834(m, ag)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bm = 1
	Fn26021(m, e+52, f, bm, bm, l1)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bn = 2
	Fn26021(m, e+120, g, bn, bn, l1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ec {
		goto az
	}
	d = Fn25472(m, 608)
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
	gl = Fn26433(m, 16975, 16976, 0, l1)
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
	ci = Fn26433(m, 16977, 16978, 0, l1)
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
	Fn24835(m, e)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
e:
	hf = Fn26714(m, g)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = Fn26714(m, f)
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
	a7 = 9357320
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
	Fn26438(m, ej)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(e)+48))
	Fn26438(m, el)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 23952064
	eo = Fn25592(m, d+4)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 8765516
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	eq = Fn25595(m, d+48, l0)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 8673510
	es = Fn25595(m, d+88, l0)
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
	*(*int32)(unsafe.Add(a, uint32(al))) = 24309316
	am = d + 196
	ew = 0
	*(*uint16)(unsafe.Add(a, uint32(am)+6)) = uint16(ew)
	ex = 34
	*(*uint16)(unsafe.Add(a, uint32(am)+4)) = uint16(ex)
	*(*int32)(unsafe.Add(a, uint32(am))) = 24309316
	an = d + 264
	ey = 0
	*(*uint16)(unsafe.Add(a, uint32(an)+6)) = uint16(ey)
	ez = 34
	*(*uint16)(unsafe.Add(a, uint32(an)+4)) = uint16(ez)
	*(*int32)(unsafe.Add(a, uint32(an))) = 24309316
	*(*int64)(unsafe.Add(a, uint32(d)+592)) = 3298534883840
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+532)) = uint16(H)
	I = 24309316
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
	ap = Fn25608(m)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bo = 9357320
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
	Fn25597(m, J, bt)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(eI)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 24309316
	as = d + 44
	Fn25562(m, as, 8642838, 0, 8588032, b+208)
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
	Fn26021(m, d+124, b+208, bv, bv, b+140)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(eR)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 24309316
	Fn25562(m, as, 8642838, 0, 8642830, b+144)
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
	Fn26021(m, d+192, b+144, bx, bx, b+140)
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
	fx = Fn26711(m, r, bW, bY, b+76, 0, 1)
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
	fD = Fn26711(m, q, bZ, b1, b+76, 0, 1)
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
	fJ = Fn26711(m, aB, b2, b4, b+76, 0, 1)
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
	fP = Fn26711(m, aC, b5, b7, b+76, 0, 1)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
bs:
	fR = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(fR)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 24309316
	Fn25561(m, as, 8642838, 0, 8642908, b+76)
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
	Fn26021(m, d+260, b+76, b9, b9, b+140)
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
	P = Fn25406(m, J, b+140)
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
	gf = Fn26714(m, b+76)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = Fn26714(m, b+144)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = Fn26714(m, b+208)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	m.G0 = b + 272
	goto aB
m:
	eG = Fn28015(m, aq, ar)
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
	bq = 9357320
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
	bs = 9357320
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
	bu = Fn26705(m, b+144, 8389009, -1)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = Fn26722(m, b+208, bu)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = Fn26714(m, bu)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto aS
aT:
	bw = Fn26705(m, b+76, 9227883, -1)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = Fn26722(m, b+144, bw)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = Fn26714(m, bw)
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
	e9 = Fn26711(m, r, bK, bM, b+76, 0, 1)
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
	ff = Fn26711(m, q, bN, bP, b+76, 0, 1)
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
	fl = Fn26711(m, az, bQ, bS, b+76, 0, 1)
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
	fr = Fn26711(m, aA, bT, bV, b+76, 0, 1)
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
	b8 = Fn26705(m, b+12, 8389001, -1)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	fV = Fn26722(m, b+76, b8)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	fX = Fn26714(m, b8)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto bu
y:
	Fn26834(m, s)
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
		ce = 9357320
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
	s = Fn26851(m, 0, cf, b+140)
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23952224
	Fn26857(m, s, 8528219, b+12, b+140)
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
	cd = 9357320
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
	Fn26834(m, s)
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
	Fn26438(m, gv)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(e)+48))
	Fn26438(m, gx)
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
	aH = Fn24769(m)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	cq = Fn25391(m, aH)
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
	*(*int32)(unsafe.Add(a, uint32(ci)+16)) = 16973
	aF = e + 4
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	switch gB {
	case 0:
		cj = 9357320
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
	ck = Fn28022(m, aG)
	a = m.M
	if ck == 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aG
	hV = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = hV
	Fn24834(m, e+236, c+32)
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
		cn = 9357320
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
	Fn25636(m, c+52, co, l1)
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
	Fn26501(m, c+24, t, t, c+140, t, t, l1)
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
	Fn24835(m, e)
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
	Fn25474(m, gT)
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
	cm = 9357320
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
	Fn25474(m, gZ)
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
	Fn24834(m, e+236, c+16)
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
	Fn25474(m, gQ)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto ck
co:
	gW = *(*int32)(unsafe.Add(a, uint32(c)+140))
	Fn25474(m, gW)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 24309316
	aI = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aI == 0 {
		goto cq
	}
	Q = Fn26959(m, aI)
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
	Fn24836(m, e, j)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	g9 = Fn26714(m, j)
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
	Fn25474(m, z)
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
	hE = Fn27771(m, C)
	a = m.M
	h2 = *(*int64)(unsafe.Add(a, uint32(C)))
	h3 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	m.G0 = C + cS
	db = 1000
	h4 = base.I64_div_s(h3, db)
	cT = *(*int32)(unsafe.Add(a, _consts[86]))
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
	*(*int32)(unsafe.Add(a, _consts[87])) = 0
	hN = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn27846(m, hN)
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
	hI = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn26454(m, hI, aS)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
G:
	c1 = *(*int32)(unsafe.Add(a, _consts[86]))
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
	*(*int32)(unsafe.Add(a, _consts[87])) = 0
	hM = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn27846(m, hM)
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
func Fn25765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var fo, d, fp, as, bk, cd, e, c, h, r, ce, fq, cf, at, fr, cg int32
	var fs, ft, fu, ch, fv, ci, au, fw, cj, av, fx, bl, ck, D, fy, fz int32
	var cl, bm, fA, fB, aw, fC, cm, fD, cn, co, bn, cp, cq, fE, bo, cr int32
	var cs, fF, ct, fG, cu, cv, fH, cw, fI, fJ, fK, l, fL, fM, b, E int32
	var fN, fO, g, fP, bp, fQ, fR, cx, F, ax, ay, cy, fS, cz, cA, fT int32
	var cB, fU, fV, fW, cC, fX, cD, cE, fY, cF, cG, fZ, cH, cI, bq, f0 int32
	var f1, cJ, f2, f3, cK, f4, f5, f6, f7, f8, G, f9, ga, cL, gb, cM int32
	var gc, gd, br, ge, gf, gg, bs, bt, gh, gi, bu, gj, cN, cO, cP, az int32
	var bv, gk, cQ, gl, gm, bw, gn, gp, gq, bx, s, gr, gs, cR, cS, cT int32
	var gt, by, gu, ad, gv, gw, gx, gy, gz, gA, gB, cU, H, aA, aB, cV int32
	var gC, cW, cX, gD, cY, gE, gF, gG, cZ, gH, c0, c1, gI, c2, c3, gJ int32
	var c4, c5, bz, gK, gL, c6, gM, gN, c7, gO, gP, gQ, gR, gS, I, gT int32
	var gU, c8, gV, c9, gW, gX, bA, gY, gZ, g0, da, g1, g2, g3, g4, db int32
	var J, aC, aD, dc, g5, dd, de, g6, df, g7, g8, g9, dg, ha, dh, di int32
	var hb, dj, dk, hc, dl, dm, bB, hd, he, dn, hf, hg, do, hh, hi, hj int32
	var hk, hl, K, hm, hn, dp, ho, dq, hp, hq, bC, bD, dr, ds, L, hr int32
	var ae, aE, hs, bE, dt, t, ht, hu, hv, hw, hx, aF, hy, du, hz, dv int32
	var dw, bF, dx, dy, hA, bG, dz, dA, hB, dB, hC, dC, hD, aG, dD, hE int32
	var hF, dE, N, hG, hH, hI, hJ, hK, hL, hM, af, bH, hN, bI, hO, dF int32
	var x, dG, dH, hP, hQ, dI, dJ, bJ, dK, O, aH, aI, dL, hR, dM, dN int32
	var hS, dO, hT, hU, hV, dP, hW, dQ, dR, hX, dS, dT, hY, dU, dV, bK int32
	var hZ, h0, dW, h1, h2, dX, h3, h4, h5, h6, h7, P, h8, h9, dY, ia int32
	var dZ, ib, ic, bL, aJ, d0, id, bM, ie, ig, ih, d1, ii, ij, d2, d3 int32
	var bN, bO, ik, il, im, d4, d5, d6, Q, R, aK, aL, p, d7, d8, d9 int32
	var in, ea, aM, z, eb, io, ip, ec, ed, iq, ee, bP, aN, j, ir, is int32
	var ef, S, it, iu, iv, iw, ix, iy, iz, aO, ag, iA, bQ, iB, T, iC int32
	var iD, eg, U, iE, iF, V, iG, iH, iI, iJ, iK, iL, aP, iM, A, eh int32
	var ei, iN, iO, iP, iQ, ej, ek, el, em, en, iR, ah, bR, eo, k, ep int32
	var eq, iS, iT, q, W, aQ, er, iU, es, aR, iV, et, iW, iX, iY, eu int32
	var iZ, ev, aS, i0, ew, aT, i1, bS, ex, X, i2, i3, ey, bT, i4, i5 int32
	var aU, i6, ez, i7, eA, eB, bU, eC, eD, i8, bV, eE, eF, i9, eG, ja int32
	var eH, eI, jb, eJ, jc, jd, je, n, jf, jg, B, Y, jh, ji, Z, eK int32
	var eL, jj, jk, jl, i, jm, jn, jo, ai, eM, eN, C, jp, aj, aV, jq int32
	var bW, eO, u, jr, js, jt, ju, jv, aW, jw, eP, jx, eQ, eR, bX, eS int32
	var eT, jy, bY, eU, eV, jz, eW, jA, eX, jB, aX, eY, jC, aY, eZ, e0 int32
	var jD, e1, aZ, bZ, jE, jF, jG, jH, o, jI, jJ, jK, jL, ak, jM, jN int32
	var b0, e2, a0, jO, jP, b1, b2, e3, al, y, e4, e5, b3, jQ, e6, e7 int32
	var a1, a2, a3, a4, jR, jS, e8, jT, jU, b4, jV, jW, a5, a6, e9, jX int32
	var jY, fa, jZ, j0, j1, b5, fb, aa, j2, a7, a8, j3, fc, am, j4, an int32
	var a9, j5, b6, b7, fd, ba, fe, j6, ff, fg, j7, fh, v, w, ab, j8 int32
	var bb, bc, j9, fi, ao, ka, ap, bd, kb, b8, b9, fj, be, fk, kc, ac int32
	var kd, bf, bg, ke, fl, aq, kf, ar, bh, kg, ca, cb, fm, bi, fn, kh int32
	var bj, cc, ki, kj, f, kk, kl int32
	_, _, _, _, _, _ = hs, iS, jq, jK, ki, kk
	fo = m.G0
	d = fo - 112
	m.G0 = d
	fp = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+52)) = uint16(fp)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 24309316
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if uint32(as) <= 127 {
		goto ak
	}
	if 2047 < uint32(as) {
		bk = 224
		goto M
	}
	bk = int32(uint32(as)>>6) | -64
M:
	if l3 == l4 {
		goto al
	}
	cd = l3
	e = l3
am:
	c = cd
an:
	h = c + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(r) < uint32(bk&255) {
		goto ao
	}
	if 0 <= base.I32_extend8_s(r) {
		b = h
		E = r
		goto o
	}
	if l4 == h {
		l = h
		goto d
	}
	if 224 <= uint32(r) {
		goto ap
	}
	if uint32(r) < 194 {
		l = h
		goto d
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cw = (fH ^ -128) & 255
	if 63 < uint32(cw) {
		l = h
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(fJ+r&31<<1))))
	b = c + 2
	E = fK + cw
o:
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(fO+E<<1))))
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(fP) <= uint32(g) {
		goto aq
	}
	bp = b
ar:
	if l4 != bp {
		c = bp
		goto an
	}
	bj = e
N:
	cc = 1
	if l5 == 0 {
		f = cc
		goto a
	}
	if l4 == bj {
		f = cc
		goto a
	}
	ki = Fn25416(m, bj, l4, l5, l1, l6, l7)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto b
	}
	f = cc
a:
	kk = Fn26714(m, d+48)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto b
	}
	m.G0 = d + 112
	return f
ak:
	bk = as
	goto M
al:
	bj = l3
	goto N
as:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bf = (kd - ff) >> 1
	if bf < -1 {
		goto O
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+4)))
	if bg&16 == 0 {
		goto O
	}
	ke = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	fl = bg & 2
	if fl != 0 {
		goto at
	}
	aq = ke
au:
	if bf == -1 {
		goto av
	}
	if bf < aq {
		goto aw
	}
	fm = aq
ax:
	bi = fm
ay:
	if bi <= 1023 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bi
	fn = bg | -32
aA:
	kh = fn & 65519
	*(*uint16)(unsafe.Add(a, uint32(ac)+4)) = uint16(kh)
O:
	f = 0
	goto a
aB:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bb = (j8 - fg) >> 1
	if bb < -1 {
		goto P
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+4)))
	if bc&16 == 0 {
		goto P
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	fi = bc & 2
	if fi != 0 {
		goto aC
	}
	ao = j9
aD:
	if bb == -1 {
		goto aE
	}
	if bb < ao {
		goto aF
	}
	fj = ao
aG:
	be = fj
aH:
	if be <= 1023 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = be
	fk = bc | -32
aJ:
	kc = fk & 65519
	*(*uint16)(unsafe.Add(a, uint32(ab)+4)) = uint16(kc)
P:
	f = 1
	goto a
aq:
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(g) < uint32(fQ) {
		goto aK
	}
	if g == 65024 {
		goto aL
	}
	if uint32(g) < 65025 {
		i = b
		goto c
	}
	d4 = int32(uint32(g) >> 1)
	if l2 == 0 {
		goto m
	}
	if c == e {
		goto m
	}
	d5 = c + (e ^ -1)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d5
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(d5+e))))
	Q = d6 & 255
	if d6 < 0 {
		goto aM
	}
	j = Q
aN:
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if j < ir {
		goto m
	}
	if uint32(j) <= 65535 {
		goto aO
	}
aP:
	if j&-1024 != 55296 {
		goto aQ
	}
	bQ = 1
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(bQ) < uint32(iB) {
		A = bQ
		goto x
	}
	T = bQ
aR:
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(iC) <= uint32(T) {
		ah = 0
		goto p
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(iD) <= uint32(T) {
		A = T
		goto x
	}
	eg = T & 6
	if 3 <= uint32(eg) {
		goto aS
	}
	bR = int32(uint32(eg) >> 1)
Q:
	eo = 255
	if uint32(bR&eo) <= uint32(d4&eo) {
		goto m
	}
	if l5 != 0 {
		i = b
		goto c
	}
	f = 0
	goto a
ao:
	bp = h
	goto ar
d:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	b = l
	E = fM - 1
	goto o
ap:
	if uint32(r) <= 239 {
		goto aT
	}
	if 244 < uint32(r) {
		l = h
		goto d
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	fv = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ch)>>4))+uint32(_consts[88]))))
	ci = r - 240
	if int32(uint32(fv)>>(uint(ci)%32))&1 == 0 {
		l = h
		goto d
	}
	au = c + 2
	if au == l4 {
		l = au
		goto d
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	cj = (fw ^ -128) & 255
	if 63 < uint32(cj) {
		l = au
		goto d
	}
	av = c + 3
	if av == l4 {
		l = av
		goto d
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bl = (fx ^ -128) & 255
	if 63 < uint32(bl) {
		l = av
		goto d
	}
	ck = ch&63 | ci<<6
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(D)+20)))
	if uint32(fy) <= uint32(ck) {
		goto aU
	}
	cl = ck << 12
	bm = cj<<6 | bl | cl
	fA = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if fA <= bm {
		goto aV
	}
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(D)+22)))
	if fC != 0 {
		goto aW
	}
	cm = 2040
aX:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(aw+cl>>14<<1+cm))))
	cn = int32(*(*int16)(unsafe.Add(a, uint32(aw+int32(uint32(bm)>>8)&62+fD<<1))))
	co = cn & 65535
	bn = int32(uint32(bm) >> 4)
	cp = bn & 31
	if 0 <= cn {
		goto aY
	}
	bo = 1
	cr = 2
	cs = aw + co&32767<<(uint(bo)%32) + bn&24<<(uint(bo)%32) + int32(uint32(cp)>>(uint(cr)%32))&6
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(cs))))
	ct = bn & 7 << (uint(bo) % 32)
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(cs+ct)+2)))
	cu = fF<<(uint(ct+cr)%32)&196608 | fG
aZ:
	cv = cu + bl&15
a0:
	b = c + 4
	E = cv
	goto o
aT:
	ce = r & 15
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[89]))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if int32(uint32(fq)>>(uint(int32(uint32(cf)>>5))%32))&1 == 0 {
		l = h
		goto d
	}
	at = c + 2
	if at == l4 {
		l = at
		goto d
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cg = (fr ^ -128) & 255
	if 63 < uint32(cg) {
		l = at
		goto d
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(ft+ce<<7+cf&63<<1))))
	b = c + 3
	E = fu + cg
	goto o
aU:
	fz = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b = c + 4
	E = fz - 2
	goto o
aV:
	fB = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cv = fB - 2
	goto a0
aW:
	cm = 128
	goto aX
aY:
	cq = 1
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(aw+cp<<(uint(cq)%32)+co<<(uint(cq)%32)))))
	cu = fE
	goto aZ
k:
	if v == l4 {
		bj = w
		goto N
	}
	cd = v
	e = w
	goto am
R:
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(Z) < uint32(j7) {
		goto a1
	}
	fh = k
a2:
	v = fh
	w = e
	goto k
c:
	if c == e {
		goto l
	}
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(g) < uint32(jm) {
		goto l
	}
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(jn) <= uint32(g) {
		goto a3
	}
a4:
	ai = c - 1
	eM = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	eN = eM & 255
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if eM < 0 {
		goto a5
	}
	aY = ai
	eZ = eN
	e0 = C
a6:
	jD = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	e1 = 1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(jD+eZ<<(uint(e1)%32)))))
	if aZ&e1 == 0 {
		o = aY
		goto B
	}
	if l2 == 0 {
		goto l
	}
	bZ = aZ & 65535
	if bZ == 1 {
		goto l
	}
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(jE) <= uint32(bZ) {
		goto a7
	}
a8:
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(jG+aZ&65534))))
	if uint32(jH) < 512 {
		goto l
	}
	o = aY
B:
	Fn25736(m, d+12, l0, d+48, l7)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto b
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < jJ {
		goto y
	}
	jK = Fn25758(m, l0, o, i, 0, l2, d+12, l7)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto b
	}
	ak = Fn25758(m, l0, i, l4, 2, l2, d+12, l7)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto b
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < jN {
		goto y
	}
	b0 = d + 12
	e2 = 0
	Fn25761(m, l0, b0, e2, l2)
	a = m.M
	a0 = ak - o
	jO = base.I32_div_s(a0, int32(3))
	jP = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	b2 = (jP - b1) >> 1
	if a0 < b2 {
		goto C
	}
	if b2 < jO {
		goto C
	}
	e3 = 0
	al = e3
	y = e3
a9:
	if b2 <= al {
		goto ba
	}
	if a0 <= y {
		goto C
	}
	e4 = 1
	e5 = al + e4
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b1+al<<(uint(e4)%32)))))
	if b3&64512 != 55296 {
		goto bb
	}
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(b1+e5<<1))))
	e6 = jQ + b3<<10 - 56613888
	e7 = al + 2
bc:
	a1 = y + 1
	a2 = o + y
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	a4 = a3 & 255
	if 0 <= a3 {
		a5 = a4
		a6 = a1
		goto D
	}
	if uint32(a3) <= 4294967263 {
		goto bd
	}
	if uint32(a3) <= 4294967279 {
		goto be
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(a2+3))))
	b4 = 63
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(o+a1))))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(a2+2))))
	a5 = jU&b4 | (a4<<18&1835008 | jV&b4<<12 | jW&b4<<6)
	a6 = y + 4
D:
	if a5 == e6 {
		al = e7
		y = a6
		goto a9
	}
C:
	e9 = e2
bf:
	if e9 != 0 {
		goto bg
	}
	if l5 == 0 {
		goto bh
	}
	if o != e {
		goto bi
	}
bj:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	jZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	j0 = Fn25414(m, o, ak, fa, (jZ-fa)>>1, l5, l6, l7)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto b
	}
	if j0 == 0 {
		goto y
	}
	b5 = ak
bk:
	fb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if fb == 0 {
		v = ak
		w = b5
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a7 = (j2 - fb) >> 1
	if a7 < -1 {
		goto S
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	if a8&16 == 0 {
		goto S
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fc = a8 & 2
	if fc != 0 {
		goto bl
	}
	am = j3
bm:
	if a7 == -1 {
		goto bn
	}
	if a7 < am {
		goto bo
	}
	fd = am
bp:
	ba = fd
bq:
	if ba <= 1023 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = ba
	fe = a8 | -32
bs:
	j6 = fe & 65519
	*(*uint16)(unsafe.Add(a, uint32(aa)+4)) = uint16(j6)
S:
	v = ak
	w = b5
	goto k
aK:
	if l5 == 0 {
		goto bt
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(fR) <= uint32(g) {
		goto bu
	}
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if uint32(g) < uint32(gz) {
		goto bv
	}
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if uint32(g) < uint32(g4) {
		i = b
		goto c
	}
	db = 1
	if b == l4 {
		bC = db
		goto T
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	aC = J & 255
	if 0 <= J {
		K = aC
		goto q
	}
	aD = b + 1
	if aD == l4 {
		goto e
	}
	if 4294967264 <= uint32(J) {
		goto bw
	}
	if uint32(J) < 4294967234 {
		goto e
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	do = (hg ^ -128) & 255
	if 63 < uint32(do) {
		goto e
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(hi+aC&31<<1))))
	K = hj + do
q:
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+4))
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(hn+K<<1))))
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(dp) < uint32(ho) {
		bC = db
		goto T
	}
	dq = dp & 65535
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	bC = base.B2i32(uint32(hp) <= uint32(dq)) & base.B2i32(uint32(dq) < uint32(hq))
T:
	if bC != 0 {
		goto n
	}
	if c == e {
		goto n
	}
	bD = c - 1
	dr = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	ds = dr & 255
	if dr < 0 {
		goto bx
	}
	dD = ds
by:
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+4))
	dE = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(hF+dD<<(uint(dE)%32)))))
	if N&dE == 0 {
		i = b
		goto c
	}
	if l2 == 0 {
		goto n
	}
	if N == 1 {
		goto n
	}
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(N) < uint32(hG) {
		goto U
	}
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(hH) <= uint32(N) {
		goto U
	}
	if uint32(N&6) < 3 {
		goto n
	}
	i = b
	goto c
bt:
	f = 0
	goto a
bu:
	if g&1 != 0 {
		goto bz
	}
bA:
	cx = 1
	if b == l4 {
		br = cx
		goto V
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	ax = F & 255
	if 0 <= F {
		G = ax
		goto r
	}
	ay = b + 1
	if ay == l4 {
		goto f
	}
	if 4294967264 <= uint32(F) {
		goto bB
	}
	if uint32(F) < 4294967234 {
		goto f
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cK = (f3 ^ -128) & 255
	if 63 < uint32(cK) {
		goto f
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(f5+ax&31<<1))))
	G = f6 + cK
r:
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(ga+G<<1))))
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(cL) < uint32(gb) {
		br = cx
		goto V
	}
	cM = cL & 65535
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	br = base.B2i32(uint32(gc) <= uint32(cM)) & base.B2i32(uint32(cM) < uint32(gd))
V:
	if br == 0 {
		i = b
		goto c
	}
E:
	if c == e {
		goto W
	}
	ge = Fn25416(m, e, c, l5, l1, l6, l7)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto b
	}
	if ge != 0 {
		goto W
	}
	f = 1
	goto a
bz:
	if l2 == 0 {
		goto E
	}
	if g == 1 {
		goto E
	}
	if uint32(g&6) < 3 {
		goto E
	}
	goto bA
f:
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	G = f8 - 1
	goto r
bB:
	if uint32(F) <= 4294967279 {
		goto bC
	}
	if 4294967284 < uint32(F) {
		goto f
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	fX = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(cC)>>4))+uint32(_consts[88]))))
	cD = ax - 240
	if int32(uint32(fX)>>(uint(cD)%32))&1 == 0 {
		goto f
	}
	cE = b + 2
	if cE == l4 {
		goto f
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	cF = fY ^ -128
	if 63 < uint32(cF&255) {
		goto f
	}
	cG = b + 3
	if cG == l4 {
		goto f
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	cH = fZ ^ -128
	if 63 < uint32(cH&255) {
		goto f
	}
	cI = cC&63 | cD<<6
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(bq)+20)))
	if uint32(f0) <= uint32(cI) {
		goto bD
	}
	cJ = 255
	f2 = Fn26384(m, bq, cI, cF&cJ, cH&cJ)
	a = m.M
	G = f2
	goto r
bC:
	cy = ax & 15
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+uint32(_consts[89]))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if int32(uint32(fS)>>(uint(int32(uint32(cz)>>5))%32))&1 == 0 {
		goto f
	}
	cA = b + 2
	if cA == l4 {
		goto f
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	cB = (fT ^ -128) & 255
	if 63 < uint32(cB) {
		goto f
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(fV+cy<<7+cz&63<<1))))
	G = fW + cB
	goto r
bD:
	f1 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	G = f1 - 2
	goto r
W:
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	bs = int32(uint32(g)>>3) - gg
	bt = b - c
	if bt == 1 {
		goto bE
	}
	bu = b - 1
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	cN = bs + gj
	if cN&-64 == 128 {
		goto bF
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch bt - 2 {
	case 0:
		goto bG
	case 1:
		goto bH
	case 2:
		goto bI
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
z:
	if l6 != 0 {
		goto bJ
	}
bK:
	gw = *(*int32)(unsafe.Add(a, uint32(l5)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+8))
	m.T0[gx].(func(*base.Module, int32, int32, int32))(m, l5, d+12, ad)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto b
	}
	v = b
	w = b
	goto k
bE:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	gi = gh + bs
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(gi)
	ad = 1
	goto z
bF:
	cO = c + 1
	if uint32(cO) < uint32(bu) {
		goto bL
	}
	cP = cO
bM:
	az = cP - c
	if az != 0 {
		goto bN
	}
bO:
	*(*uint8)(unsafe.Add(a, uint32(d+12+az))) = uint8(cN)
	ad = az + 1
	goto z
bL:
	cP = bu
	goto bM
bN:
	base.MemoryCopy(m, d+12, c, az)
	goto bO
F:
	s = bx + bs
	if uint32(s) <= 127 {
		goto bP
	}
	if uint32(s) <= 2047 {
		goto bQ
	}
	if uint32(s) <= 65535 {
		goto bR
	}
	gs = int32(uint32(s)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(gs)
	cR = d + 14
	cS = int32(uint32(s)>>18) | -16
	cT = 3
bS:
	gt = int32(uint32(s)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(gt)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(cS)
	by = cT
bT:
	gu = s&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d+12+by))) = uint8(gu)
	ad = by + 1
	goto z
bG:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bx = gq&63 | bv&31<<6
	goto F
bI:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bw = 63
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bx = gm&bw | (gn&bw<<12 | bv&7<<18 | gp&bw<<6)
	goto F
bH:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cQ = 63
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bx = gk&cQ | (bv<<12&61440 | gl&cQ<<6)
	goto F
bP:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(s)
	ad = 1
	goto z
bQ:
	gr = int32(uint32(s)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(gr)
	by = 1
	goto bT
bR:
	cR = d + 13
	cS = int32(uint32(s)>>12) | -32
	cT = 2
	goto bS
bJ:
	Fn25487(m, l6, bt, ad)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto b
	}
	goto bK
bv:
	if g&1 != 0 {
		goto bU
	}
bV:
	cU = 1
	if b == l4 {
		bA = cU
		goto X
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	aA = H & 255
	if 0 <= H {
		I = aA
		goto s
	}
	aB = b + 1
	if aB == l4 {
		goto g
	}
	if 4294967264 <= uint32(H) {
		goto bW
	}
	if uint32(H) < 4294967234 {
		goto g
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	c7 = (gN ^ -128) & 255
	if 63 < uint32(c7) {
		goto g
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(gP+aA&31<<1))))
	I = gQ + c7
s:
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(gU+I<<1))))
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(c8) < uint32(gV) {
		bA = cU
		goto X
	}
	c9 = c8 & 65535
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	bA = base.B2i32(uint32(gW) <= uint32(c9)) & base.B2i32(uint32(c9) < uint32(gX))
X:
	if bA == 0 {
		i = b
		goto c
	}
G:
	if c == e {
		goto Y
	}
	gY = Fn25416(m, e, c, l5, l1, l6, l7)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto b
	}
	if gY != 0 {
		goto Y
	}
	f = 1
	goto a
bU:
	if l2 == 0 {
		goto G
	}
	if g == 1 {
		goto G
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(gA+g&65534))))
	if uint32(gB) < 512 {
		goto G
	}
	goto bV
g:
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+12))
	I = gS - 1
	goto s
bW:
	if uint32(H) <= 4294967279 {
		goto bX
	}
	if 4294967284 < uint32(H) {
		goto g
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	gH = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(cZ)>>4))+uint32(_consts[88]))))
	c0 = aA - 240
	if int32(uint32(gH)>>(uint(c0)%32))&1 == 0 {
		goto g
	}
	c1 = b + 2
	if c1 == l4 {
		goto g
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	c2 = gI ^ -128
	if 63 < uint32(c2&255) {
		goto g
	}
	c3 = b + 3
	if c3 == l4 {
		goto g
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	c4 = gJ ^ -128
	if 63 < uint32(c4&255) {
		goto g
	}
	c5 = cZ&63 | c0<<6
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(bz)+20)))
	if uint32(gK) <= uint32(c5) {
		goto bY
	}
	c6 = 255
	gM = Fn26384(m, bz, c5, c2&c6, c4&c6)
	a = m.M
	I = gM
	goto s
bX:
	cV = aA & 15
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[89]))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if int32(uint32(gC)>>(uint(int32(uint32(cW)>>5))%32))&1 == 0 {
		goto g
	}
	cX = b + 2
	if cX == l4 {
		goto g
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	cY = (gD ^ -128) & 255
	if 63 < uint32(cY) {
		goto g
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(gF+cV<<7+cW&63<<1))))
	I = gG + cY
	goto s
bY:
	gL = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	I = gL - 2
	goto s
Y:
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	da = g0 + g&65534
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	g2 = Fn25414(m, c, b, da+2, g1&31, l5, l6, l7)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto b
	}
	if g2 != 0 {
		v = b
		w = b
		goto k
	}
	f = 1
	goto a
n:
	if c == e {
		goto Z
	}
	hK = Fn25416(m, e, c, l5, l1, l6, l7)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto b
	}
	if hK != 0 {
		goto Z
	}
	f = 1
	goto a
e:
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+12))
	K = hl - 1
	goto q
bw:
	if uint32(J) <= 4294967279 {
		goto bZ
	}
	if 4294967284 < uint32(J) {
		goto e
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	ha = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(dg)>>4))+uint32(_consts[88]))))
	dh = aC - 240
	if int32(uint32(ha)>>(uint(dh)%32))&1 == 0 {
		goto e
	}
	di = b + 2
	if di == l4 {
		goto e
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	dj = hb ^ -128
	if 63 < uint32(dj&255) {
		goto e
	}
	dk = b + 3
	if dk == l4 {
		goto e
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	dl = hc ^ -128
	if 63 < uint32(dl&255) {
		goto e
	}
	dm = dg&63 | dh<<6
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(bB)+20)))
	if uint32(hd) <= uint32(dm) {
		goto b0
	}
	dn = 255
	hf = Fn26384(m, bB, dm, dj&dn, dl&dn)
	a = m.M
	K = hf
	goto q
bZ:
	dc = aC & 15
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[89]))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if int32(uint32(g5)>>(uint(int32(uint32(dd)>>5))%32))&1 == 0 {
		goto e
	}
	de = b + 2
	if de == l4 {
		goto e
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	df = (g6 ^ -128) & 255
	if 63 < uint32(df) {
		goto e
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(g8+dc<<7+dd&63<<1))))
	K = g9 + df
	goto q
b0:
	he = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	K = he - 2
	goto q
bx:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	hr = m.G0
	ae = hr - 16
	m.G0 = ae
	aE = bD - e
	hs = base.B2i32(aE < 8)
	if aE < 8 {
		goto b1
	}
	bE = 7
b2:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bE
	if aE < 8 {
		goto b3
	}
	dt = bD - 7
b4:
	t = Fn27024(m, dt, ae+12, ds, -1)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if uint32(t) <= 65535 {
		goto b5
	}
	if uint32(t) <= 1114111 {
		goto b6
	}
	hD = *(*int32)(unsafe.Add(a, uint32(L)+12))
	aG = hD - 1
H:
	m.G0 = ae + 16
	dD = (bE - ht | aG<<3) >> 3
	goto by
b1:
	bE = aE
	goto b2
b3:
	dt = e
	goto b4
b5:
	hu = *(*int32)(unsafe.Add(a, uint32(L)))
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(hu+int32(uint32(t)>>5)&134217726))))
	aG = hv + t&63
	goto H
b6:
	hw = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if hw <= t {
		goto b7
	}
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(L)+22)))
	if hy != 0 {
		goto b8
	}
	du = 2040
b9:
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(aF+int32(uint32(t)>>13)&524286+du))))
	dv = int32(*(*int16)(unsafe.Add(a, uint32(aF+int32(uint32(t)>>8)&62+hz<<1))))
	dw = dv & 65535
	bF = int32(uint32(t) >> 4)
	dx = bF & 31
	if 0 <= dv {
		goto ca
	}
	bG = 1
	dz = 2
	dA = aF + dw&32767<<(uint(bG)%32) + bF&24<<(uint(bG)%32) + int32(uint32(dx)>>(uint(dz)%32))&6
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(dA))))
	dB = bF & 7 << (uint(bG) % 32)
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(dA+dB)+2)))
	dC = hB<<(uint(dB+dz)%32)&196608 | hC
cb:
	aG = dC + t&15
	goto H
b7:
	hx = *(*int32)(unsafe.Add(a, uint32(L)+12))
	aG = hx - 2
	goto H
b8:
	du = 128
	goto b9
ca:
	dy = 1
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(aF+dx<<(uint(dy)%32)+dw<<(uint(dy)%32)))))
	dC = hA
	goto cb
U:
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(hI+N&65534))))
	if 511 < uint32(hJ) {
		i = b
		goto c
	}
	goto n
Z:
	if l6 != 0 {
		goto cc
	}
cd:
	v = b
	w = b
	goto k
cc:
	Fn25487(m, l6, b-c, 0)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto b
	}
	goto cd
aL:
	af = -1
	if c-e < 3 {
		x = af
		goto t
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c-3))))
	if 12 < uint32((bH+31)&255) {
		x = af
		goto t
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(c-2))))
	bI = hN ^ 128
	if 63 < uint32(bI) {
		x = af
		goto t
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	dF = hO ^ 128
	if 63 < uint32(dF) {
		x = af
		goto t
	}
	if base.B2i32(31 < uint32(bI))&base.B2i32(237 <= uint32(bH&255)) != 0 {
		x = af
		goto t
	}
	x = bI<<6 | bH&15<<12 | dF
t:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dG == 133 {
		goto ce
	}
	d1 = x - 44032
	ii = base.I32_rem_u_s(d1&65535, int32(28))
	if 11171 < uint32(d1) {
		i = b
		goto c
	}
	if ii != 0 {
		i = b
		goto c
	}
	if l5 == 0 {
		goto cf
	}
	if b-c < 3 {
		goto A
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ij != 225 {
		goto A
	}
	switch dG - 134 {
	case 0:
		goto cg
	case 1:
		goto ch
	default:
	}
A:
	bN = -1
aa:
	bO = c - 3
	if e == bO {
		goto ab
	}
	ik = Fn25416(m, e, bO, l5, l1, l6, l7)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto b
	}
	if ik != 0 {
		goto ab
	}
	f = 1
	goto a
ce:
	dH = x - 4352
	if 18 < uint32(dH) {
		i = b
		goto c
	}
	if l5 == 0 {
		goto ci
	}
	if l4-b < 3 {
		goto u
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hP != 225 {
		goto u
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch hQ - 134 {
	case 0:
		goto cj
	case 1:
		goto ck
	default:
	}
u:
	dK = 1
	if b == l4 {
		bL = dK
		goto ac
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	aH = O & 255
	if 0 <= O {
		P = aH
		goto v
	}
	aI = b + 1
	if aI == l4 {
		goto h
	}
	if 4294967264 <= uint32(O) {
		goto cl
	}
	if uint32(O) < 4294967234 {
		goto h
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	dX = (h2 ^ -128) & 255
	if 63 < uint32(dX) {
		goto h
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(h4+aH&31<<1))))
	P = h5 + dX
v:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(h9+P<<1))))
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(dY) < uint32(ia) {
		bL = dK
		goto ac
	}
	dZ = dY & 65535
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	bL = base.B2i32(uint32(ib) <= uint32(dZ)) & base.B2i32(uint32(dZ) < uint32(ic))
ac:
	if bL == 0 {
		i = b
		goto c
	}
	aJ = b
	d0 = 44032
cm:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bM = c - 3
	if e == bM {
		goto ad
	}
	ie = Fn25416(m, e, bM, l5, l1, l6, l7)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto b
	}
	if ie != 0 {
		goto ad
	}
	f = 1
	goto a
ci:
	f = 0
	goto a
ae:
	if bJ < 0 {
		goto u
	}
	aJ = b + 3
	d0 = bJ + 44032
	goto cm
ck:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if -126 < base.I32_extend8_s(dJ) {
		goto u
	}
	bJ = dJ - 103
	goto ae
cj:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32((dI - -64)&255) < 232 {
		goto u
	}
	bJ = dI - 167
	goto ae
h:
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+12))
	P = h7 - 1
	goto v
cl:
	if uint32(O) <= 4294967279 {
		goto cn
	}
	if 4294967284 < uint32(O) {
		goto h
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	hW = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(dP)>>4))+uint32(_consts[88]))))
	dQ = aH - 240
	if int32(uint32(hW)>>(uint(dQ)%32))&1 == 0 {
		goto h
	}
	dR = b + 2
	if dR == l4 {
		goto h
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	dS = hX ^ -128
	if 63 < uint32(dS&255) {
		goto h
	}
	dT = b + 3
	if dT == l4 {
		goto h
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	dU = hY ^ -128
	if 63 < uint32(dU&255) {
		goto h
	}
	dV = dP&63 | dQ<<6
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+20)))
	if uint32(hZ) <= uint32(dV) {
		goto co
	}
	dW = 255
	h1 = Fn26384(m, bK, dV, dS&dW, dU&dW)
	a = m.M
	P = h1
	goto v
cn:
	dL = aH & 15
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+uint32(_consts[89]))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if int32(uint32(hR)>>(uint(int32(uint32(dM)>>5))%32))&1 == 0 {
		goto h
	}
	dN = b + 2
	if dN == l4 {
		goto h
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	dO = (hS ^ -128) & 255
	if 63 < uint32(dO) {
		goto h
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(hU+dL<<7+dM&63<<1))))
	P = hV + dO
	goto v
co:
	h0 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	P = h0 - 2
	goto v
ad:
	Fn25415(m, aJ-bM, (dH*21+id)*28+d0-4508, l5, l6)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto b
	}
	v = aJ
	w = aJ
	goto k
cf:
	f = 0
	goto a
ch:
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -125 <= d3 {
		goto A
	}
	bN = d3&255 - 103
	goto aa
cg:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((d2 - -64)&255) < 232 {
		goto A
	}
	bN = d2 - 167
	goto aa
ab:
	Fn25415(m, b-bO, bN+x, l5, l6)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto b
	}
	v = b
	w = b
	goto k
m:
	k = b
	ep = d4
cp:
	if l4 == k {
		goto cq
	}
	q = k + 1
	W = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	aQ = W & 255
	if 0 <= W {
		B = q
		Y = aQ
		goto w
	}
	if l4 == q {
		n = q
		goto i
	}
	if 4294967264 <= uint32(W) {
		goto cr
	}
	if uint32(W) < 4294967234 {
		n = q
		goto i
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	eJ = (jb ^ -128) & 255
	if 63 < uint32(eJ) {
		n = q
		goto i
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = int32(*(*uint16)(unsafe.Add(a, uint32(jd+aQ&31<<1))))
	B = k + 2
	Y = je + eJ
w:
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(ji+Y<<1))))
	if uint32(Z) < 65026 {
		goto af
	}
	eK = 255
	eL = int32(uint32(Z) >> 1)
	if uint32(ep&eK) <= uint32(eL&eK) {
		k = B
		ep = eL
		goto cp
	}
	if l5 != 0 {
		goto af
	}
	f = 0
	goto a
aM:
	R = d + 12
	if Q&192 != 128 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	if aK <= 0 {
		goto j
	}
	aL = aK - 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e+aL))))
	if uint32((p+62)&255) <= 50 {
		goto cs
	}
	if aL <= 0 {
		goto j
	}
	if -65 < base.I32_extend8_s(p) {
		goto j
	}
	ea = Q & 63
	aM = aK - 2
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+aM))))
	if uint32((z+32)&255) <= 20 {
		goto ct
	}
	if aM <= 0 {
		goto j
	}
	if -65 < base.I32_extend8_s(z) {
		goto j
	}
	ec = aK - 3
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e+ec))))
	if 4 < uint32((ed+16)&255) {
		goto j
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>4))+uint32(_consts[90]))))
	ee = ed & 7
	if int32(uint32(iq)>>(uint(ee)%32))&1 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ec
	bP = z<<12&258048 | ee<<18 | (p<<6&4032 | ea)
ag:
	aN = bP
I:
	j = aN
	goto aN
cu:
	bP = -1
	goto ag
j:
	goto cu
cs:
	if uint32(p) <= 223 {
		goto cv
	}
	if uint32(p) <= 239 {
		goto cw
	}
	d8 = p & 7
	d9 = int32(uint32(Q)>>4)&11 + 24330649
cx:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if int32(uint32(in)>>(uint(d8)%32))&1 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aL
	aN = -1
	goto I
cv:
	*(*int32)(unsafe.Add(a, uint32(R))) = aL
	aN = Q&63 | p<<6 - 12288
	goto I
cw:
	d7 = 5
	d8 = int32(uint32(Q)>>(uint(d7)%32)) & d7
	d9 = p&15 + 9211293
	goto cx
ct:
	if uint32(z) <= 239 {
		goto cy
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>4))+uint32(_consts[90]))))
	if int32(uint32(ip)>>(uint(z&7)%32))&1 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aM
	aN = -1
	goto I
cy:
	eb = z & 15
	io = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+uint32(_consts[89]))))
	if int32(uint32(io)>>(uint(int32(uint32(p)>>5))%32))&1 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aM
	bP = p<<6&4032 | eb<<12 | ea
	goto ag
aO:
	is = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(is+int32(uint32(j)>>8)))))
	if ef == 0 {
		goto m
	}
	if int32(1)<<(uint(int32(uint32(j)>>5)&7)%32)&ef == 0 {
		goto m
	}
	goto aP
p:
	bR = ah
	goto Q
x:
	eh = 0
	ei = A & 65535
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(ei) <= uint32(iN) {
		ah = eh
		goto p
	}
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if ei == iO|1 {
		ah = eh
		goto p
	}
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(A&65535) < uint32(ej) {
		goto cz
	}
	ek = iQ + (A - ej)
cA:
	el = iP + ek&65534
	em = int32(*(*uint16)(unsafe.Add(a, uint32(el))))
	en = int32(uint32(em) >> 8)
	if em&128 == 0 {
		ah = en
		goto p
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(el-1))))
	ah = iR<<8 | en
	goto p
aQ:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	it = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(j) <= 65535 {
		goto cB
	}
	if uint32(j) <= 1114111 {
		goto cC
	}
	iz = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aO = iz - 1
J:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(it+aO<<1))))
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(ag) < uint32(iA) {
		A = ag
		goto x
	}
	if uint32(ag) < 64512 {
		T = ag
		goto aR
	}
	bR = int32(uint32(ag)>>1) & 255 * 257
	goto Q
cB:
	iu = *(*int32)(unsafe.Add(a, uint32(S)))
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(iu+int32(uint32(j)>>5)&134217726))))
	aO = iv + j&63
	goto J
cC:
	iw = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if !(iw <= j) {
		iy = Fn26383(m, S, j)
		a = m.M
		aO = iy
		goto J
	}
	ix = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aO = ix - 2
	goto J
aS:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	iE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	V = j + int32(uint32(T)>>3) - iF
	if uint32(V) <= 65535 {
		goto cD
	}
	if uint32(V) <= 1114111 {
		goto cE
	}
	iL = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aP = iL - 1
K:
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(iE+aP<<1))))
	A = iM
	goto x
cD:
	iG = *(*int32)(unsafe.Add(a, uint32(U)))
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(iG+int32(uint32(V)>>5)&134217726))))
	aP = iH + V&63
	goto K
cE:
	iI = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if !(iI <= V) {
		iK = Fn26383(m, U, V)
		a = m.M
		aP = iK
		goto K
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aP = iJ - 2
	goto K
cz:
	ek = A
	goto cA
af:
	jj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(Z) < uint32(jj) {
		goto R
	}
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(jk) <= uint32(Z) {
		goto cF
	}
cG:
	i = k
	goto c
cq:
	eq = 1
	if l5 == 0 {
		f = eq
		goto a
	}
	iS = Fn25416(m, e, l4, l5, l1, l6, l7)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto b
	}
	f = eq
	goto a
i:
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+12))
	B = n
	Y = jg - 1
	goto w
cr:
	if uint32(W) <= 4294967279 {
		goto cH
	}
	if 4294967284 < uint32(W) {
		n = q
		goto i
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	iZ = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(eu)>>4))+uint32(_consts[88]))))
	ev = aQ - 240
	if int32(uint32(iZ)>>(uint(ev)%32))&1 == 0 {
		n = q
		goto i
	}
	aS = k + 2
	if aS == l4 {
		n = aS
		goto i
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	ew = (i0 ^ -128) & 255
	if 63 < uint32(ew) {
		n = aS
		goto i
	}
	aT = k + 3
	if aT == l4 {
		n = aT
		goto i
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	bS = (i1 ^ -128) & 255
	if 63 < uint32(bS) {
		n = aT
		goto i
	}
	ex = eu&63 | ev<<6
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(X)+20)))
	if uint32(i2) <= uint32(ex) {
		goto cI
	}
	ey = ex << 12
	bT = ew<<6 | bS | ey
	i4 = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if i4 <= bT {
		goto cJ
	}
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+22)))
	if i6 != 0 {
		goto cK
	}
	ez = 2040
cL:
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(aU+ey>>14<<1+ez))))
	eA = int32(*(*int16)(unsafe.Add(a, uint32(aU+int32(uint32(bT)>>8)&62+i7<<1))))
	eB = eA & 65535
	bU = int32(uint32(bT) >> 4)
	eC = bU & 31
	if 0 <= eA {
		goto cM
	}
	bV = 1
	eE = 2
	eF = aU + eB&32767<<(uint(bV)%32) + bU&24<<(uint(bV)%32) + int32(uint32(eC)>>(uint(eE)%32))&6
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(eF))))
	eG = bU & 7 << (uint(bV) % 32)
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(eF+eG)+2)))
	eH = i9<<(uint(eG+eE)%32)&196608 | ja
cN:
	eI = eH + bS&15
cO:
	B = k + 4
	Y = eI
	goto w
cH:
	er = aQ & 15
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(er)+uint32(_consts[89]))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if int32(uint32(iU)>>(uint(int32(uint32(es)>>5))%32))&1 == 0 {
		n = q
		goto i
	}
	aR = k + 2
	if aR == l4 {
		n = aR
		goto i
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	et = (iV ^ -128) & 255
	if 63 < uint32(et) {
		n = aR
		goto i
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(iX+er<<7+es&63<<1))))
	B = k + 3
	Y = iY + et
	goto w
cI:
	i3 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	B = k + 4
	Y = i3 - 2
	goto w
cJ:
	i5 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	eI = i5 - 2
	goto cO
cK:
	ez = 128
	goto cL
cM:
	eD = 1
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(aU+eC<<(uint(eD)%32)+eB<<(uint(eD)%32)))))
	eH = i8
	goto cN
cF:
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(Z) < uint32(jl) {
		goto R
	}
	goto cG
l:
	o = c
	goto B
a3:
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(g) < uint32(jo) {
		goto l
	}
	goto a4
a5:
	jp = m.G0
	aj = jp - 16
	m.G0 = aj
	aV = ai - e
	jq = base.B2i32(aV < 8)
	if aV < 8 {
		goto cP
	}
	bW = 7
cQ:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bW
	if aV < 8 {
		goto cR
	}
	eO = ai - 7
cS:
	u = Fn27024(m, eO, aj+12, eN, -1)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if uint32(u) <= 65535 {
		goto cT
	}
	if uint32(u) <= 1114111 {
		goto cU
	}
	jB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aX = jB - 1
L:
	m.G0 = aj + 16
	eY = bW - jr | aX<<3
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aY = ai - eY&7
	eZ = eY >> 3
	e0 = jC
	goto a6
cP:
	bW = aV
	goto cQ
cR:
	eO = e
	goto cS
cT:
	js = *(*int32)(unsafe.Add(a, uint32(C)))
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(js+int32(uint32(u)>>5)&134217726))))
	aX = jt + u&63
	goto L
cU:
	ju = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if ju <= u {
		goto cV
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(C)+22)))
	if jw != 0 {
		goto cW
	}
	eP = 2040
cX:
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(aW+int32(uint32(u)>>13)&524286+eP))))
	eQ = int32(*(*int16)(unsafe.Add(a, uint32(aW+int32(uint32(u)>>8)&62+jx<<1))))
	eR = eQ & 65535
	bX = int32(uint32(u) >> 4)
	eS = bX & 31
	if 0 <= eQ {
		goto cY
	}
	bY = 1
	eU = 2
	eV = aW + eR&32767<<(uint(bY)%32) + bX&24<<(uint(bY)%32) + int32(uint32(eS)>>(uint(eU)%32))&6
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(eV))))
	eW = bX & 7 << (uint(bY) % 32)
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(eV+eW)+2)))
	eX = jz<<(uint(eW+eU)%32)&196608 | jA
cZ:
	aX = eX + u&15
	goto L
cV:
	jv = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aX = jv - 2
	goto L
cW:
	eP = 128
	goto cX
cY:
	eT = 1
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(aW+eS<<(uint(eT)%32)+eR<<(uint(eT)%32)))))
	eX = jy
	goto cZ
c0:
	if 2 < uint32(aZ&6) {
		o = aY
		goto B
	}
	goto l
a7:
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(bZ) < uint32(jF) {
		goto c0
	}
	goto a8
y:
	fg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if fg != 0 {
		goto aB
	}
	f = 1
	goto a
bh:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ff != 0 {
		goto as
	}
	f = 0
	goto a
ba:
	e9 = base.B2i32(a0 <= y)
	goto bf
bb:
	e6 = b3
	e7 = e5
	goto bc
bd:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(o+a1))))
	a5 = a4<<6&1984 | jR&63
	a6 = y + 2
	goto D
be:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(a2+2))))
	e8 = 63
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(o+a1))))
	a5 = jS&e8 | (a4<<12&61440 | jT&e8<<6)
	a6 = y + 3
	goto D
bg:
	b5 = e
	goto bk
bi:
	jX = Fn25416(m, e, o, l5, l1, l6, l7)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto b
	}
	if jX == 0 {
		goto y
	}
	goto bj
bl:
	am = 29
	goto bm
bn:
	j4 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if fc != 0 {
		goto c1
	}
	an = j4
c2:
	if am <= 0 {
		b7 = an
		goto ah
	}
	a9 = an
c3:
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if j5 == 0 {
		b7 = a9
		goto ah
	}
	b6 = a9 + 2
	if uint32(b6) < uint32(an+am<<1) {
		a9 = b6
		goto c3
	}
	b7 = b6
ah:
	ba = (b7 - an) >> 1
	goto bq
c1:
	an = aa + 6
	goto c2
bo:
	fd = a7
	goto bp
br:
	fe = a8&31 | ba<<5
	goto bs
a1:
	fh = B
	goto a2
aC:
	ao = 29
	goto aD
aE:
	ka = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if fi != 0 {
		goto c4
	}
	ap = ka
c5:
	if ao <= 0 {
		b9 = ap
		goto ai
	}
	bd = ap
c6:
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if kb == 0 {
		b9 = bd
		goto ai
	}
	b8 = bd + 2
	if uint32(b8) < uint32(ap+ao<<1) {
		bd = b8
		goto c6
	}
	b9 = b8
ai:
	be = (b9 - ap) >> 1
	goto aH
c4:
	ap = ab + 6
	goto c5
aF:
	fj = bb
	goto aG
aI:
	fk = bc&31 | be<<5
	goto aJ
at:
	aq = 29
	goto au
av:
	kf = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if fl != 0 {
		goto c7
	}
	ar = kf
c8:
	if aq <= 0 {
		cb = ar
		goto aj
	}
	bh = ar
c9:
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	if kg == 0 {
		cb = bh
		goto aj
	}
	ca = bh + 2
	if uint32(ca) < uint32(ar+aq<<1) {
		bh = ca
		goto c9
	}
	cb = ca
aj:
	bi = (cb - ar) >> 1
	goto ay
c7:
	ar = ac + 6
	goto c8
aw:
	fm = bf
	goto ax
az:
	fn = bg&31 | bi<<5
	goto aA
}
func Fn26282(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aL, b, bD, al, i, P, bE, c, aM, aN, x, d, aO, bF, aP, aQ int32
	var aR, Q, aS, aT, e, R, aU, bG, aV, aW, aX, S, am, aY, aZ, a0 int32
	var bH, an, a1, a2, bI, ao, a3, bJ, ap, bK, bL, a4, bM, a5, a6, a7 int32
	var a8, a9, ba, T, U, V, y, W, X, Y, Z, z, A, B, w, C int32
	var D, o, bb, aa, ab, aq, ac, p, f, g, E, j, F, bc, bd, q int32
	var be, bf, bN, bg, bO, ar, bh, bi, as, at, au, bj, r, h, G, H int32
	var bk, bl, s, bm, bn, bP, bQ, bo, bp, av, aw, bq, ad, I, J, K int32
	var L, ae, ax, af, ay, az, aA, aB, t, u, k, v, l, N, aC, aD int32
	var br, bR, bs, bS, bT, bt, bu, aE, bU, bV, aF, aG, aH, aI, aJ, aK int32
	var bv, bw, bx, by, bz, bA, bB, ag, ah, n, ai, O, aj, bW, bX, bC int32
	var bY, ak int32
	aL = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bD <= 7 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = al - i
	if P == 0 {
		goto l
	}
m:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aM) <= uint32(c) {
		goto n
	}
	aN = 1
	x = (aM - c) >> (uint(aN) % 32)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aO != 0 {
		goto o
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if aP != 0 {
		aQ = aP
		goto h
	}
	Z = 0
	z = c
	A = d
	B = i
	w = P
	C = aL
	D = x
	o = aL
p:
	if Z&65535 != 0 {
		goto q
	}
	bb = D << 1
	if uint32(w) < uint32(bb) {
		goto r
	}
	aa = bb
s:
	if aa == 0 {
		goto t
	}
	ab = w - aa
	aq = int32(uint32(aa) >> 1)
	ac = D - aq
	if A != 0 {
		goto u
	}
	r = aq
	h = z
	G = B
v:
	H = G + 2
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	bl = 8
	s = bk<<(uint(bl)%32) | int32(uint32(bk)>>(uint(bl)%32))
	if s&63488 != 55296 {
		goto w
	}
	bm = 0
	if s&1024 != 0 {
		ad = s
		I = r
		J = h
		K = bm
		L = H
		ae = o
		goto a
	}
	if uint32(r) < 2 {
		ad = s
		I = r
		J = h
		K = bm
		L = H
		ae = o
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bn&252 != 220 {
		goto x
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(s)
	bQ = bP | bn<<8
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(bQ)
	bo = 4
	bp = r - 1
	av = h + bo
	aw = G + bo
y:
	bq = bp - 1
	if bq != 0 {
		r = bq
		h = av
		G = aw
		goto v
	}
	ag = 0
	ah = av
	n = aw
	ai = ab
	O = C
	aj = ac
b:
	if ai == 0 {
		ak = n
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bW {
		ak = n
		goto c
	}
	if aj == 0 {
		goto z
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bC = 1
	bY = O + bC
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bY)
	*(*uint8)(unsafe.Add(a, uint32(b+base.I32_extend8_s(O)+37))) = uint8(bX)
	ak = n + bC
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
A:
	return
k:
	Fn26283(m, l0, l1)
	a = m.M
	return
l:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bE == 0 {
		goto A
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	return
h:
	aR = 4
	Q = base.I32_extend8_s(aQ)
	aS = aR - Q
	aT = al + Q - i - aR
	e = 0
	R = i ^ -1 + al
B:
	aU = e + i
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(Q+b+37+e))) = uint8(bG)
	aV = e + Q
	switch aV - 1 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	}
E:
	a5 = 1
	a6 = e + a5
	if P != a6 {
		e = a6
		R = R - a5
		goto B
	}
	a7 = 0
	a8 = a7
	a9 = a7
	ba = P
F:
	T = a8
	U = c
	V = a9
	y = aV + 1
	W = x
	X = ba
	Y = d
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(y)
	Z = T
	z = U
	A = Y
	B = e + i + 1
	w = V
	C = y
	D = W
	o = X
	goto p
o:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bF)
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(aO)
	aQ = aN
	goto h
G:
	a8 = S
	a9 = R
	ba = e + 1
	goto F
H:
	if S&1024 != 0 {
		goto G
	}
	goto E
D:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	if a0&252 == 220 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 <= bK-i+(e^-1) {
		goto J
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bL | 256
	a4 = aU
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
	bM = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bM)
	return
C:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+37)))
	aX = 8
	S = aW<<(uint(aX)%32) | int32(uint32(aW)>>(uint(aX)%32))
	if S&63488 == 55296 {
		goto H
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(S)
	am = 0
	aY = 1
	if d != 0 {
		goto L
	}
	aZ = am
M:
	T = am
	U = c + 2
	V = R
	y = am
	W = x - aY
	X = e + aY
	Y = aZ
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	aZ = d + 4
	goto M
I:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	an = 8
	a1 = bH | a0<<(uint(an)%32)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+37)))
	bI = a2<<(uint(an)%32) | int32(uint32(a2)>>(uint(an)%32))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bI)
	if !(2 <= uint32(x)) {
		bJ = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(bJ)
		*(*uint16)(unsafe.Add(a, uint32(b)+116)) = uint16(a1)
		*(*int32)(unsafe.Add(a, uint32(l1))) = 15
		ap = 0
		T = ap
		U = c + 2
		V = aT
		y = ap
		W = ap
		X = aS
		Y = d
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(a1)
	ao = 0
	if d != 0 {
		goto N
	}
	a3 = ao
O:
	T = ao
	U = c + 4
	V = aT
	y = ao
	W = x - 2
	X = aS
	Y = a3
	goto d
N:
	*(*int64)(unsafe.Add(a, uint32(d))) = -1
	a3 = d + 8
	goto O
J:
	a4 = e + i - 1
	goto K
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bA
	ag = bw
	ah = bx
	n = bB
	ai = by
	O = bz
	aj = N
	goto b
j:
	bw = k
	bx = u
	by = bv
	bz = aD
	bA = 12
	bB = l
	goto i
e:
	ag = aG
	ah = aF
	n = aI
	ai = aH
	O = aJ
	aj = aK
	goto b
f:
	if t&65535 == 0 {
		aF = u
		aG = k
		aH = v
		aI = l
		aJ = C
		aK = N
		goto e
	}
	aD = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(aD)
	br = 8
	bR = t<<(uint(br)%32) | int32(uint32(t&65280)>>(uint(br)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+37)) = uint16(bR)
	if t&1024 != 0 {
		bv = v
		goto j
	}
	if uint32(v) < 2 {
		aF = u
		aG = k
		aH = v
		aI = l
		aJ = aD
		aK = N
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bs&252 != 220 {
		goto P
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	bT = bS | bs<<8
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(t)
	bt = 0
	if k != 0 {
		goto Q
	}
	bu = bt
R:
	aE = 2
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(bU)
	*(*uint16)(unsafe.Add(a, uint32(b)+116)) = uint16(bT)
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bV)
	bw = bu
	bx = u + aE
	by = v - aE
	bz = bt
	bA = 15
	bB = l + aE
	goto i
q:
	t = Z
	u = z
	k = A
	v = w
	l = B
	N = D
	aC = o
	goto f
r:
	aa = w & -2
	goto s
t:
	t = Z
	u = z
	k = A
	v = w
	l = B
	N = D
	aC = o
	goto f
g:
	t = ax
	u = ay
	k = az
	v = ab + af<<1 - 2
	l = aA
	N = af + ac
	aC = aB
	goto f
a:
	if I == 0 {
		aF = J
		aG = K
		aH = ab
		aI = L
		aJ = C
		aK = ac
		goto e
	}
	ax = ad
	af = I
	ay = J
	az = K
	aA = L
	aB = ae
	goto g
u:
	p = aq
	f = z
	g = A
	E = B
	j = o
S:
	F = E + 2
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	bd = 8
	q = bc<<(uint(bd)%32) | int32(uint32(bc)>>(uint(bd)%32))
	if q&63488 != 55296 {
		goto T
	}
	if q&1024 != 0 {
		ad = q
		I = p
		J = f
		K = g
		L = F
		ae = j
		goto a
	}
	if uint32(p) < 2 {
		ad = q
		I = p
		J = f
		K = g
		L = F
		ae = j
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bf&252 != 220 {
		ax = q
		af = p
		ay = f
		az = g
		aA = F
		aB = j
		goto g
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	bg = 8
	bO = bN | bf<<(uint(bg)%32)
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(bO)
	ar = 4
	bh = ar
	bi = p - 1
	as = f + ar
	at = E + ar
	au = g + bg
U:
	bj = bi - 1
	if bj != 0 {
		p = bj
		f = as
		g = au
		E = at
		j = bh + j
		goto S
	}
	ag = au
	ah = as
	n = at
	ai = ab
	O = C
	aj = ac
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(q)
	be = 2
	bh = be
	bi = p
	as = f + be
	at = F
	au = g + 4
	goto U
w:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(s)
	bp = r
	av = h + 2
	aw = H
	goto y
x:
	ax = s
	af = r
	ay = h
	az = 0
	aA = H
	aB = o
	goto g
P:
	bv = 1
	goto j
Q:
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	bu = k + 4
	goto R
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	ak = n
	goto c
}
func Fn26283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, L, N, b, A, s, k, t, i, c, l, O, P, u, v, B int32
	var C, Q, n, D, R, E, S, F, T, G, U, H, I, o, p, w int32
	var V, W, j, e, f, g, q, J, r, X, K, d, h, Y, x, y int32
	var Z, aa int32
	z = 0
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < z {
		goto j
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(k) <= uint32(s) {
		d = A
		h = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = A
	c = s
	l = z
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < O {
		f = i
		g = c
		q = l
		goto f
	}
	switch i {
	case 0:
		goto k
	case 1:
		goto l
	default:
		j = i
		e = c
	case 8:
		goto m
	case 9:
		goto n
	}
b:
	if uint32(e) < uint32(k) {
		i = j
		c = e
		goto e
	}
	f = j
	g = e
	q = l
f:
	if t == 0 {
		d = f
		h = g
		goto a
	}
	if q == 0 {
		d = f
		h = g
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(J) <= uint32(t) {
		d = f
		h = g
		goto a
	}
	r = t
o:
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = X + q
	K = r + 4
	if uint32(K) < uint32(J) {
		r = K
		goto o
	}
	d = f
	h = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	if h != k {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if Y == 0 {
		goto c
	}
	switch d - 8 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
g:
	aa = m.G0
	m.G0 = aa + 32
	return
j:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(x)
	Z = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	goto g
r:
	x = 254
	y = 8
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	Fn26287(m, l0, l1)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = 9
	e = W
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	Fn26282(m, l0, l1)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = 8
	e = V
	goto b
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	if B != 254 {
		goto h
	}
	C = 255
	if v&C != C {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q == 24290508 {
		goto s
	}
	E = 8
t:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(S)
	F = c + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = E
	p = F
	w = F - T
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	if uint32(p) < uint32(k) {
		i = o
		c = p
		l = w
		goto e
	}
	f = o
	g = p
	q = w
	goto f
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(P)
	j = u
	e = c + u
	goto b
s:
	x = 255
	y = 9
	goto d
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G != c {
		goto v
	}
	H = c
w:
	if n == 24290508 {
		goto x
	}
	I = 8
y:
	o = I
	p = H
	w = l
	goto u
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = 255
	if base.B2i32(B == D)&base.B2i32(v&D == 254) == 0 {
		goto z
	}
	if n == 24290108 {
		goto r
	}
	E = 9
	goto t
z:
	if base.B2i32(n != 24290908)&base.B2i32(n != 24291308) != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if R&15 != 1 {
		goto i
	}
	x = v
	y = 8
	goto d
v:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(U)
	H = G
	goto w
x:
	I = 9
	goto y
q:
	Fn26287(m, l0, l1)
	a = m.M
	goto c
p:
	Fn26282(m, l0, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	goto g
}
func Fn26287(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aK, b, bu, al, i, N, bv, c, aL, aM, z, d, aN, bw, aO, aP int32
	var aQ, O, aR, aS, e, P, aT, bx, aU, Q, am, aV, aW, aX, by, aY int32
	var bz, an, aZ, bA, ao, bB, bC, a0, bD, a1, a2, a3, a4, a5, a6, R int32
	var S, T, A, U, V, W, X, B, C, D, v, E, F, o, a7, Y int32
	var Z, ap, aa, p, w, f, g, j, ab, q, a8, a9, bE, ba, bF, aq int32
	var bb, bc, ar, as, at, bd, r, x, h, ac, s, be, bf, bG, bH, bg int32
	var bh, au, av, bi, G, ad, H, I, J, ae, af, aw, ax, ay, az, aA int32
	var y, t, k, u, l, K, aB, aC, bj, bI, bJ, bk, bl, aD, bK, bL int32
	var aE, aF, aG, aH, aI, aJ, bm, bn, bo, bp, bq, br, bs, ag, n, ah int32
	var ai, L, aj, bM, bN, bt, bO, ak int32
	aK = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bu <= 7 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = al - i
	if N == 0 {
		goto l
	}
m:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aL) <= uint32(c) {
		goto n
	}
	aM = 1
	z = (aL - c) >> (uint(aM) % 32)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aN != 0 {
		goto o
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if aO != 0 {
		aP = aO
		goto h
	}
	X = 0
	B = i
	C = c
	D = d
	v = N
	E = aK
	F = z
	o = aK
p:
	if X != 0 {
		goto q
	}
	a7 = F << 1
	if uint32(v) < uint32(a7) {
		goto r
	}
	Y = a7
s:
	if Y == 0 {
		goto t
	}
	Z = v - Y
	ap = int32(uint32(Y) >> 1)
	aa = F - ap
	if D != 0 {
		goto u
	}
	r = ap
	x = B
	h = C
v:
	ac = x + 2
	s = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if s&63488 != 55296 {
		goto w
	}
	be = 0
	if s&1024 != 0 {
		G = r
		ad = s
		H = h
		I = be
		J = ac
		ae = o
		goto a
	}
	if uint32(r) < 2 {
		G = r
		ad = s
		H = h
		I = be
		J = ac
		ae = o
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	if bf&252 != 220 {
		goto x
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(s)
	bH = bG | bf<<8
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(bH)
	bg = 4
	bh = r - 1
	au = h + bg
	av = x + bg
y:
	bi = bh - 1
	if bi != 0 {
		r = bi
		x = av
		h = au
		goto v
	}
	ag = 0
	n = av
	ah = au
	ai = Z
	L = E
	aj = aa
b:
	if ai == 0 {
		ak = n
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bM {
		ak = n
		goto c
	}
	if aj == 0 {
		goto z
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bt = 1
	bO = L + bt
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bO)
	*(*uint8)(unsafe.Add(a, uint32(b+base.I32_extend8_s(L)+37))) = uint8(bN)
	ak = n + bt
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
A:
	return
k:
	Fn26283(m, l0, l1)
	a = m.M
	return
l:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bv == 0 {
		goto A
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	return
h:
	aQ = 4
	O = base.I32_extend8_s(aP)
	aR = aQ - O
	aS = al + O - i - aQ
	e = 0
	P = i ^ -1 + al
B:
	aT = e + i
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	*(*uint8)(unsafe.Add(a, uint32(O+b+37+e))) = uint8(bx)
	aU = e + O
	switch aU - 1 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	}
E:
	a1 = 1
	a2 = e + a1
	if N != a2 {
		e = a2
		P = P - a1
		goto B
	}
	a3 = 0
	a4 = a3
	a5 = a3
	a6 = N
F:
	R = a4
	S = c
	T = a5
	A = aU + 1
	U = z
	V = a6
	W = d
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(A)
	X = R
	B = e + i + 1
	C = S
	D = W
	v = T
	E = A
	F = U
	o = V
	goto p
o:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(aN)
	aP = aM
	goto h
G:
	a4 = Q
	a5 = P
	a6 = e + 1
	goto F
H:
	if Q&1024 != 0 {
		goto G
	}
	goto E
D:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aX&252 == 220 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 <= bB-i+(e^-1) {
		goto J
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bC | 256
	a0 = aT
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0
	bD = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bD)
	return
C:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+37)))
	if Q&63488 == 55296 {
		goto H
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Q)
	am = 0
	aV = 1
	if d != 0 {
		goto L
	}
	aW = am
M:
	R = am
	S = c + 2
	T = P
	A = am
	U = z - aV
	V = e + aV
	W = aW
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	aW = d + 4
	goto M
I:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	aY = by | aX<<8
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+37)))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bz)
	if !(2 <= uint32(z)) {
		bA = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(bA)
		*(*uint16)(unsafe.Add(a, uint32(b)+116)) = uint16(aY)
		*(*int32)(unsafe.Add(a, uint32(l1))) = 15
		ao = 0
		R = ao
		S = c + 2
		T = aS
		A = ao
		U = ao
		V = aR
		W = d
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(aY)
	an = 0
	if d != 0 {
		goto N
	}
	aZ = an
O:
	R = an
	S = c + 4
	T = aS
	A = an
	U = z - 2
	V = aR
	W = aZ
	goto d
N:
	*(*int64)(unsafe.Add(a, uint32(d))) = -1
	aZ = d + 8
	goto O
J:
	a0 = e + i - 1
	goto K
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = br
	ag = bn
	n = bs
	ah = bo
	ai = bp
	L = bq
	aj = K
	goto b
j:
	bn = k
	bo = t
	bp = bm
	bq = aC
	br = 12
	bs = l
	goto i
e:
	ag = aF
	n = aH
	ah = aE
	ai = aG
	L = aI
	aj = aJ
	goto b
f:
	if y == 0 {
		aE = t
		aF = k
		aG = u
		aH = l
		aI = E
		aJ = K
		goto e
	}
	aC = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(aC)
	*(*uint16)(unsafe.Add(a, uint32(b)+37)) = uint16(y)
	if y&1024 != 0 {
		bm = u
		goto j
	}
	if uint32(u) < 2 {
		aE = t
		aF = k
		aG = u
		aH = l
		aI = aC
		aJ = K
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bj&252 != 220 {
		goto P
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bJ = bI | bj<<8
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(y)
	bk = 0
	if k != 0 {
		goto Q
	}
	bl = bk
R:
	aD = 2
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(bK)
	*(*uint16)(unsafe.Add(a, uint32(b)+116)) = uint16(bJ)
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bL)
	bn = bl
	bo = t + aD
	bp = u - aD
	bq = bk
	br = 15
	bs = l + aD
	goto i
q:
	y = X
	t = C
	k = D
	u = v
	l = B
	K = F
	aB = o
	goto f
r:
	Y = v & -2
	goto s
t:
	y = X
	t = C
	k = D
	u = v
	l = B
	K = F
	aB = o
	goto f
g:
	y = aw
	t = ax
	k = ay
	u = Z + af<<1 - 2
	l = az
	K = af + aa
	aB = aA
	goto f
a:
	if G == 0 {
		aE = H
		aF = I
		aG = Z
		aH = J
		aI = E
		aJ = aa
		goto e
	}
	af = G
	aw = ad
	ax = H
	ay = I
	az = J
	aA = ae
	goto g
u:
	p = ap
	w = B
	f = C
	g = D
	j = o
S:
	ab = w + 2
	q = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if q&63488 != 55296 {
		goto T
	}
	if q&1024 != 0 {
		G = p
		ad = q
		H = f
		I = g
		J = ab
		ae = j
		goto a
	}
	if uint32(p) < 2 {
		G = p
		ad = q
		H = f
		I = g
		J = ab
		ae = j
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	if a9&252 != 220 {
		af = p
		aw = q
		ax = f
		ay = g
		az = ab
		aA = j
		goto g
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	ba = 8
	bF = bE | a9<<(uint(ba)%32)
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(bF)
	aq = 4
	bb = p - 1
	bc = aq
	ar = w + aq
	as = f + aq
	at = g + ba
U:
	bd = bb - 1
	if bd != 0 {
		p = bd
		w = ar
		f = as
		g = at
		j = bc + j
		goto S
	}
	ag = at
	n = ar
	ah = as
	ai = Z
	L = E
	aj = aa
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(q)
	a8 = 2
	bb = p
	bc = a8
	ar = ab
	as = f + a8
	at = g + 4
	goto U
w:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(s)
	bh = r
	au = h + 2
	av = ac
	goto y
x:
	af = r
	aw = s
	ax = h
	ay = 0
	az = ac
	aA = o
	goto g
P:
	bm = 1
	goto j
Q:
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	bl = k + 4
	goto R
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	ak = n
	goto c
}
