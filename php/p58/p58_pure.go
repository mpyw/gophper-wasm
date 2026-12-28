//go:build !arm64 && !amd64

package p58

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p57"
	"unsafe"
)

func Fn591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
func Fn6008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	W = Fn27955(m, l3)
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
	dE = Fn11736(m, l0, Z, 0)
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
	ab = 9293589
t:
	ac = Fn27955(m, ab)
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
	Fn11740(m, l0, 8561827, b+208)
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
	af = Fn11251(m, bH+44, d2)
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
	bK = 9033242
H:
	d6 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d6
	Fn11740(m, l0, bK, b+192)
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
	Fn11740(m, l0, 9034793, b+176)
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
	ej = Fn11736(m, l0, al, 0)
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
	er = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	*(*uint8)(unsafe.Add(a, uint32(b1)+24)) = uint8(er)
	gx = *(*int64)(unsafe.Add(a, _consts[3]))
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
	e8 = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	*(*uint8)(unsafe.Add(a, uint32(cC)+24)) = uint8(e8)
	gB = *(*int64)(unsafe.Add(a, _consts[5]))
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
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(cP)+20)) = uint8(fn)
	fo = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn11740(m, b+216, 9298307, b+144)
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
	fE = Fn11736(m, l0, aI, 0)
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
	Fn11740(m, l0, 9300238, b+128)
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
	Fn11740(m, l0, 9298556, b+96)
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
	Fn11740(m, l0, 9298556, b)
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
	dC = Fn27955(m, l3)
	a = m.M
	x = dC
	X = bk
	goto o
j:
	dy = Fn11736(m, l0, U, 0)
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
	t = Fn27955(m, l3)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P != 0 {
		goto ay
	}
	R = t
az:
	dq = Fn11736(m, l0, R, 0)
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
	q = Fn27955(m, l3)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 0 {
		goto aH
	}
	L = q
aI:
	dg = Fn11736(m, l0, L, 0)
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
	dk = Fn11736(m, l0, s, 0)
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
	du = Fn11736(m, l0, v, 0)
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
	bs = 9293551
aR:
	ab = bs
	goto t
aQ:
	bs = 9293600
	goto aR
u:
	dK = Fn11736(m, l0, k, 0)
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
	dP = Fn11736(m, l0, l, 0)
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
	bA = 8716743
aT:
	base.MemoryCopy(m, by+bz+16, bA, z)
	goto D
aS:
	bA = 8602091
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
	dX = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(bF)+24)) = dX
	gw = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(bF)+16)) = gw
	dY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = ae
	goto F
aU:
	dU = Fn11736(m, l0, ae, 0)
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
	bK = 9032627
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
	ec = Fn11736(m, l0, ah, 0)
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
	ef = int32(*(*uint16)(unsafe.Add(a, _consts[10])))
	*(*uint16)(unsafe.Add(a, uint32(bR)+20)) = uint16(ef)
	eg = *(*int32)(unsafe.Add(a, _consts[11]))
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
	eo = Fn11736(m, l0, B, 0)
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
	ex = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(b6)+20)) = uint16(ex)
	ey = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = ey
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = aq
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = b7
	b8 = ez
	goto S
aZ:
	eu = Fn11736(m, l0, aq, 0)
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
	eE = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(cd)+19)) = eE
	eF = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = eF
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = ar
	c = ce
	goto U
a1:
	eB = Fn11736(m, l0, ar, 0)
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
	eX = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aw)+31)) = eX
	gz = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = gz
	gA = *(*int64)(unsafe.Add(a, _consts[18]))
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
	e2 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(cx)+19)) = e2
	e3 = *(*int32)(unsafe.Add(a, _consts[20]))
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
	eT = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(cp)+24)) = uint16(eT)
	gy = *(*int64)(unsafe.Add(a, _consts[22]))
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
	eL = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(ci)+19)) = eL
	eM = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(ci)+16)) = eM
	f = as
	goto f
be:
	eI = Fn11736(m, l0, as, 0)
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
	eN = Fn11736(m, l0, at, 0)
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
	eQ = Fn11736(m, l0, au, 0)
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
	eU = Fn11736(m, l0, av, 0)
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
	eZ = Fn11736(m, l0, ax, 0)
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
	e5 = Fn11736(m, l0, ay, 0)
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
	fb = Fn11736(m, l0, o, 0)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = fd
	goto bh
ab:
	fg = Fn11736(m, l0, p, 0)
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
	fk = Fn11736(m, l0, aC, 0)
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
	Fn11740(m, l0, 9302957, b+160)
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
	fA = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn11740(m, l0, 9326513, b+112)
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
	fV = Fn11736(m, l0, aO, 0)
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
	Fn11740(m, l0, 9300190, b+80)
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
	Fn11740(m, l0, 9298556, b+48)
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
	Fn11740(m, l0, 9298307, b - -64)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	Fn6009(m, l0, l1, aQ, I, base.B2i32(uint32(I) < uint32(fS)))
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
	f5 = Fn11736(m, l0, aT, 0)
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
	Fn9438(m, i)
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
	c3 = 8641656
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c3
	Fn11740(m, l0, 9293539, b+32)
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
	j = Fn9850(m, b+24)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn11740(m, l0, 9293771, b+16)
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
	Fn9438(m, j)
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
	gq = Fn11736(m, l0, aX, 0)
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
	c3 = 8641572
	goto bv
bw:
	Fn27978(m, j)
	a = m.M
	goto d
bx:
	aX = 2
	goto bz
}
func Fn7361(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, e, h, i, d, j, k, l, n, o, p, q, r, s int32
	var t, f, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by int32
	_, _, _ = j, l, bx
	g = m.G0
	b = g - 1536
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[26]))
	e = l0 & 32
	if e == 0 {
		d = c
		goto b
	}
	if c != 0 {
		d = c
		goto b
	}
	Fn7601(m, 9251725)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[26]))
	d = i
b:
	if d == 0 {
		goto e
	}
	l = Fn8985(m, 9305922, 12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
f:
	if l0&1 != 0 {
		goto g
	}
h:
	if l0&2 != 0 {
		goto i
	}
j:
	if l0&4 != 0 {
		goto k
	}
l:
	if l0&8 != 0 {
		goto m
	}
n:
	if l0&16 != 0 {
		goto o
	}
p:
	if l0&64 != 0 {
		goto q
	}
r:
	if l0&128 != 0 {
		goto s
	}
c:
	if e == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, _consts[26]))
	if bw != 0 {
		goto d
	}
	bx = Fn8985(m, 9329428, 21)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
d:
	m.G0 = b + 1536
	return
a:
	return
e:
	j = Fn8985(m, 9336134, 21)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto f
g:
	Fn7596(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn7610(m, 1, 8624464)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = 8728906
	Fn7598(m, 1, b+1520)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
i:
	Fn7596(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[26]))
	if t != 0 {
		goto t
	}
	f = 8453807
u:
	Fn7610(m, 1, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = 8607767
	Fn7598(m, 1, b+1504)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn7596(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn7610(m, 2, 8515797)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1492)) = 8515801
	*(*int32)(unsafe.Add(a, uint32(b)+1488)) = 8644800
	Fn7597(m, 2, b+1488)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1476)) = 8426024
	*(*int32)(unsafe.Add(a, uint32(b)+1472)) = 8818532
	Fn7598(m, 2, b+1472)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = 8728862
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = 9088197
	Fn7598(m, 2, b+1456)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = 8454822
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = 8655702
	Fn7598(m, 2, b+1440)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = 8684231
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = 8447205
	Fn7598(m, 2, b+1424)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = 8729196
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = 8595704
	Fn7598(m, 2, b+1408)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = 8644215
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = 8595678
	Fn7598(m, 2, b+1392)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = 8403923
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = 8595655
	Fn7598(m, 2, b+1376)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = 8602916
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = 8604376
	Fn7598(m, 2, b+1360)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = 8729136
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = 8446583
	Fn7598(m, 2, b+1344)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto j
t:
	f = 8453837
	goto u
k:
	Fn7596(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn7610(m, 2, 8547247)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = 8515801
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = 8644800
	Fn7597(m, 2, b+1328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = 9238113
	*(*int32)(unsafe.Add(a, uint32(b)+1312)) = 8604391
	Fn7598(m, 2, b+1312)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1300)) = 8426188
	*(*int32)(unsafe.Add(a, uint32(b)+1296)) = 9088764
	Fn7598(m, 2, b+1296)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1284)) = 8726136
	*(*int32)(unsafe.Add(a, uint32(b)+1280)) = 9088398
	Fn7598(m, 2, b+1280)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = 8968304
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = 8935906
	Fn7598(m, 2, b+1264)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = 8479186
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = 8608625
	Fn7598(m, 2, b+1248)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = 8764637
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = 8933151
	Fn7598(m, 2, b+1232)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1220)) = 8884253
	*(*int32)(unsafe.Add(a, uint32(b)+1216)) = 8766484
	Fn7598(m, 2, b+1216)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto l
m:
	Fn7596(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn7610(m, 2, 8515782)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1204)) = 8515801
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = 8828743
	Fn7597(m, 2, b+1200)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1188)) = 8527739
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = 8738744
	Fn7598(m, 2, b+1184)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = 8551025
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = 9189129
	Fn7598(m, 2, b+1168)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1156)) = 8745978
	*(*int32)(unsafe.Add(a, uint32(b)+1152)) = 8622015
	Fn7598(m, 2, b+1152)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = 8746029
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = 8487582
	Fn7598(m, 2, b+1136)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = 8849742
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = 8807561
	Fn7598(m, 2, b+1120)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = 8551025
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = 9078639
	Fn7598(m, 2, b+1104)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = 8527760
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = 8447359
	Fn7598(m, 2, b+1088)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 8389546
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 9237143
	Fn7598(m, 2, b+1072)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = 8607735
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = 9136015
	Fn7598(m, 2, b+1056)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = 8842420
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = 9076390
	Fn7598(m, 2, b+1040)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = 8403887
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = 8470635
	Fn7598(m, 2, b+1024)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 8607826
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = 9099434
	Fn7598(m, 2, b+1008)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = 8426232
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = 9088784
	Fn7598(m, 2, b+992)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = 8729053
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = 8635473
	Fn7598(m, 2, b+976)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = 8713245
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = 9067584
	Fn7598(m, 2, b+960)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = 8729167
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = 9063545
	Fn7598(m, 2, b+944)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 8711524
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = 8761329
	Fn7598(m, 2, b+928)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = 8723173
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = 8436278
	Fn7598(m, 2, b+912)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = 8426996
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = 8446925
	Fn7598(m, 2, b+896)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = 8728584
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = 8426296
	Fn7598(m, 2, b+880)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = 8403855
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = 8599514
	Fn7598(m, 2, b+864)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = 8620322
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = 8655925
	Fn7598(m, 2, b+848)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = 8622105
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = 9068804
	Fn7598(m, 2, b+832)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = 8556509
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = 9066052
	Fn7598(m, 2, b+816)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = 8639610
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = 9080205
	Fn7598(m, 2, b+800)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = 8993581
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = 8525119
	Fn7598(m, 2, b+784)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = 8599894
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = 9067608
	Fn7598(m, 2, b+768)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = 8714477
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = 8733089
	Fn7598(m, 2, b+752)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = 8597133
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = 8884751
	Fn7598(m, 2, b+736)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = 8746029
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = 9067655
	Fn7598(m, 2, b+720)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = 8403718
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = 9127697
	Fn7598(m, 2, b+704)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = 8726061
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = 8842528
	Fn7598(m, 2, b+688)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = 8621452
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 9078291
	Fn7598(m, 2, b+672)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 8967679
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 8702197
	Fn7598(m, 2, b+656)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 8729037
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = 8521698
	Fn7598(m, 2, b+640)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = 8607704
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 8779393
	Fn7598(m, 2, b+624)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = 8403923
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 8508906
	Fn7598(m, 2, b+608)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = 8622029
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 8740159
	Fn7598(m, 2, b+592)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 8625781
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 8416923
	Fn7598(m, 2, b+576)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = 8404007
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 9067629
	Fn7598(m, 2, b+560)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = 8817865
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 9079340
	Fn7598(m, 2, b+544)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = 8514698
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 8694496
	Fn7598(m, 2, b+528)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 8676978
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 8818138
	Fn7598(m, 2, b+512)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 8599965
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 8654541
	Fn7598(m, 2, b+496)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 8728829
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 8526343
	Fn7598(m, 2, b+480)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 8403788
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 8525919
	Fn7598(m, 2, b+464)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = 8553064
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 9080177
	Fn7598(m, 2, b+448)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 8673826
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 9064223
	Fn7598(m, 2, b+432)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 8426142
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 9065987
	Fn7598(m, 2, b+416)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = 8818875
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 8508320
	Fn7598(m, 2, b+400)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 8534460
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 8692900
	Fn7598(m, 2, b+384)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 8509507
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 9079357
	Fn7598(m, 2, b+368)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 8746029
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 9067558
	Fn7598(m, 2, b+352)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 8619714
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 9185676
	Fn7598(m, 2, b+336)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 8746029
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 9126083
	Fn7598(m, 2, b+320)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8415268
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 8544485
	Fn7598(m, 2, b+304)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 8497656
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 8397603
	Fn7598(m, 2, b+288)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 8403821
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 8412000
	Fn7598(m, 2, b+272)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 8600015
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 8595194
	Fn7598(m, 2, b+256)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 8555894
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 8726661
	Fn7598(m, 2, b+240)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 8550994
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 9080250
	Fn7598(m, 2, b+224)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 8553097
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 8616870
	Fn7598(m, 2, b+208)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 8774518
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 8599675
	Fn7598(m, 2, b+192)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 8553032
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 9078287
	Fn7598(m, 2, b+176)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 8483723
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 8629231
	Fn7598(m, 2, b+160)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 8602980
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8991613
	Fn7598(m, 2, b+144)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto n
o:
	Fn7596(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn7610(m, 2, 8657308)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 8405049
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8515801
	Fn7598(m, 2, b+128)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8641663
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8583083
	Fn7598(m, 2, b+112)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 9003795
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8518732
	Fn7598(m, 2, b+96)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9218614
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8514604
	Fn7598(m, 2, b+80)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto p
q:
	Fn7596(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn7610(m, 1, 8701322)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8554751
	Fn7598(m, 1, b - -64)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto r
s:
	Fn7596(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn7610(m, 2, 8699921)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8643456
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8701304
	Fn7598(m, 2, b+48)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8640357
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8518714
	Fn7598(m, 2, b+32)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8640371
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8802020
	Fn7598(m, 2, b+16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8604842
	*(*int32)(unsafe.Add(a, uint32(b))) = 8801997
	Fn7598(m, 2, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7459(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = B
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
	av = Fn9259(m, l0+16, b+4348, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if av != 25491428 {
		e = av
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	bp = Fn8907(m, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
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
	Fn8924(m, bk, 2, 8711772, bk)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
M:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[28]))))
	b1 = Fn12066(m, C, b0)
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
	N = *(*int32)(unsafe.Add(a, _consts[29]))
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
	g = 25552388
	c = 25552384
	f = 25552392
	h = 25552464
	i = 25552448
	j = 25552432
	k = 25552408
	l = 25552368
	s = 25552424
	t = 25552416
	u = 25552400
	v = 25552376
	w = 25552360
d:
	D = 2
	if uint32(D) < uint32(l1-9) {
		goto X
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	bS = Fn12051(m)
	a = m.M
	if bR == bS {
		goto Y
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	bU = Fn12052(m)
	a = m.M
	if bT == bU {
		goto Z
	}
	ah = 1
	ai = 0
	aj = Fn12053(m, ai, ai)
	a = m.M
	if aj <= ai {
		goto aa
	}
	ak = 4
	al = Fn9488(m, aj, ak, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a4 = Fn12053(m, aj, al)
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
	Fn9438(m, al)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	E = an
	F = ao
	O = ap
j:
	bZ = Fn12051(m)
	a = m.M
	a7 = base.B2i32(r != 25491428) | base.B2i32(bZ != 0)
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
	bt = Fn8905(m, n, b+240)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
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
	e = 25491428
	goto e
l:
	goto af
ag:
	ax = b + 240
	goto ah
P:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[30]))))
	S = bw
	goto Q
c:
	if e != 0 {
		o = e
		goto o
	}
	ag = Fn9259(m, l0+16, b+4348, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if ag == 25491428 {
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
	bE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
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
		aL = 9084663
		goto ak
	default:
	case 10:
		goto q
	}
	aL = 9355702
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	Fn8924(m, 0, 2, 9033449, b+16)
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
	L = *(*int32)(unsafe.Add(a, _consts[31]))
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
	g = 25552532
	c = 25552528
	f = 25552536
	h = 25552608
	i = 25552592
	j = 25552576
	k = 25552552
	l = 25552512
	s = 25552568
	t = 25552560
	u = 25552544
	v = 25552520
	w = 25552504
	goto d
al:
	r = e
	g = 25552532
	c = 25552528
	f = 25552536
	h = 25552608
	i = 25552592
	j = 25552576
	k = 25552552
	l = 25552512
	s = 25552568
	t = 25552560
	u = 25552544
	v = 25552520
	w = 25552504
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
	g = 25552388
	c = 25552384
	f = 25552392
	h = 25552464
	i = 25552448
	j = 25552432
	k = 25552408
	l = 25552368
	s = 25552424
	t = 25552416
	u = 25552400
	v = 25552376
	w = 25552360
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
	q = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn9438(m, q)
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
	*(*int32)(unsafe.Add(a, _consts[29])) = l0
	a3 = b + 4352
	base.MemoryCopy(m, int32(25552360), a3, int32(144))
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
	bA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	bB = Fn8907(m, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		o = 25491428
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
ao:
	p = *(*int32)(unsafe.Add(a, _consts[31]))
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
	Fn9438(m, p)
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
	*(*int32)(unsafe.Add(a, _consts[31])) = l0
	a0 = b + 4352
	base.MemoryCopy(m, int32(25552504), a0, int32(144))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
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
	Fn27978(m, p)
	a = m.M
	goto h
au:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bL + 1
	goto av
aq:
	Fn27978(m, q)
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
	bh = Fn11256(m, 26)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = bh
	Fn11264(m, bh)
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
	cJ = Fn11301(m, cI, b+224)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l2)))
	cM = Fn11301(m, cL, b+208)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l2)))
	cP = Fn11301(m, cO, b+192)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l2)))
	cS = Fn11301(m, cR, b+176)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l2)))
	cV = Fn11301(m, cU, b+160)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l2)))
	cY = Fn11301(m, cX, b+144)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c1 = Fn11301(m, c0, b+128)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c4 = Fn11301(m, c3, b+112)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c7 = Fn11301(m, c6, b+96)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	da = Fn11301(m, c9, b+80)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l2)))
	dd = Fn11301(m, dc, b - -64)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(l2)))
	dg = Fn11301(m, df, b+48)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l2)))
	dj = Fn11301(m, di, b+32)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	P = 0
aw:
	dl = *(*int32)(unsafe.Add(a, uint32(l2)))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
	dm = Fn27955(m, bi)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b+240+P)))
	Fn11291(m, dl, bi, dm, dn)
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
	Fn8924(m, 0, 8, 9242221, b)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	A = Fn9459(m)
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
	cu = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = cu
	cv = *(*int32)(unsafe.Add(a, _consts[35]))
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
	G = Fn9459(m)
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
	z = Fn9459(m)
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
	cp = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = cp
	cq = int32(*(*uint16)(unsafe.Add(a, _consts[37])))
	*(*uint16)(unsafe.Add(a, uint32(z)+20)) = uint16(cq)
	goto b
aO:
	cl = *(*int32)(unsafe.Add(a, _consts[38]))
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
	y = Fn9459(m)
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
	cj = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = cj
	ck = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(y)+20)) = uint8(ck)
	goto b
aM:
	x = Fn9459(m)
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
	cf = int32(*(*uint16)(unsafe.Add(a, _consts[41])))
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(cf)
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(x)+18)) = uint8(cg)
	goto b
aL:
	I = Fn9459(m)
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
	H = Fn9459(m)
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
func Fn7973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	eG = Fn11736(m, e, g, bO)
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
	eP = Fn11736(m, bS, g, bU)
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
	eU = Fn27806(m, o)
	a = m.M
	eV = Fn27806(m, ab)
	a = m.M
	if eU == eV {
		goto m
	}
	D = n
	E = o
d:
	eW = Fn27806(m, E)
	a = m.M
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	eY = Fn27806(m, eX)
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
	hJ = Fn11736(m, b, bF, 0)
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
	Fn9438(m, k)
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
	Fn9438(m, l)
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
	e1 = Fn11736(m, ac, af, 0)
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
	b4 = *(*int32)(unsafe.Add(a, _consts[43]))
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
	c = Fn7982(m, b6+16, e9)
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
	fj = Fn11736(m, b, ap, 0)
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
	Fn7980(m, c)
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
	fc = Fn11736(m, b, al, 0)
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
	ft = Fn11736(m, b, aB, 0)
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
	aC = 25552900
aq:
	d = Fn11703(m, cF, 0)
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
	fD = Fn27942(m, I+16, d+16, cJ)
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
	Fn9438(m, d)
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
	fS = Fn11736(m, b, aQ, 0)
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
	fX = Fn11736(m, b, aU, 0)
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
	cl = 8625147
	if ck == cl {
		goto aL
	}
	aq = ck
	ar = cl
	cm = 4
aM:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+uint32(_consts[44]))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(fo)+uint32(_consts[44]))))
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
	cu = 8522692
	if ct == cu {
		goto aP
	}
	au = ct
	av = cu
	cv = 5
aQ:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+uint32(_consts[44]))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+uint32(_consts[44]))))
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
	aC = 25552764
	goto aq
ar:
	fy = Fn11765(m, d)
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
	Fn9438(m, d)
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
	fI = Fn11736(m, b, aM, 0)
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
	gp = Fn11736(m, b, a4, 0)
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
	hc = Fn11736(m, b, bu, 0)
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
	f2 = Fn11736(m, b, i, 0)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)))
	c5 = f4
	goto aG
aH:
	f7 = Fn11736(m, b, aW, 0)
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
	gc = Fn11736(m, b, a0, 0)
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
	gj = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	*(*uint8)(unsafe.Add(a, uint32(dk)+18)) = uint8(gj)
	gk = int32(*(*uint16)(unsafe.Add(a, _consts[46])))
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
	gg = Fn11736(m, b, a1, 0)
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
	gv = Fn11736(m, b, a8, 0)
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
	gz = Fn11736(m, b, P, 0)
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
	gD = Fn11736(m, b, v, 0)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)))
	dC = gF
	goto bL
bE:
	gI = Fn11736(m, b, Q, 0)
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
	gO = Fn11736(m, b, bf, 0)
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
	gV = Fn11736(m, b, bi, 0)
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
	g2 = Fn11736(m, b, bm, 0)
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
	g7 = Fn11736(m, b, bq, 0)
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
	hh = Fn11736(m, b, x, 0)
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
	hl = Fn11736(m, b, h, 0)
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
	hp = Fn11736(m, b, X, 0)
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
	ht = Fn11736(m, b, Z, 0)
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
	hy = Fn11736(m, b, j, 0)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)))
	ep = hA
	goto bk
bl:
	hD = Fn11736(m, b, bB, 0)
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
	hP = Fn11736(m, bG, bJ, 0)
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
func Fn9557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aP = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn9558(m, 8516936)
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
	Fn9558(m, 8898002)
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
	Fn9558(m, 8753546)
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
	Fn9531(m)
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
	D = Fn10019(m)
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
	aY = 8438533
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
	a0 = 8580241
aa:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a0
	Fn11872(m, 8682149, n)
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
	Fn9438(m, D)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	r = J
	goto e
T:
	aY = 8446148
	goto U
V:
	aZ = 8401187
	goto W
X:
	aq = C
	goto Y
Z:
	a0 = 9355702
	goto aa
ab:
	Fn27978(m, D)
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
	cK = *(*int32)(unsafe.Add(a, _consts[47]))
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
	em = *(*int32)(unsafe.Add(a, _consts[47]))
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
	cQ = Fn11278(m, P)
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
	Fn9438(m, w)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto b
	}
	goto f
t:
	Fn9530(m, c, o, s)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto b
	}
	goto f
aG:
	Fn9528(m, c, w, s)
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
	d6 = *(*int32)(unsafe.Add(a, _consts[48]))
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
	Fn9526(m, c, w)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	Fn9530(m, c, o, s)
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
	cq = 9355702
aN:
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = cq
	d4 = Fn11843(m, n+76, 0, 8683858, n - -64)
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
	dZ = Fn9548(m, b, d, c)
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
	cn = Fn9542(m, b, c)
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
	dW = Fn9552(m, b, d, c)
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
	dx = *(*int32)(unsafe.Add(a, _consts[48]))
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
	dj = Fn11278(m, Q)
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
	bE = Fn9545(m, b, c)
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
	da = Fn27955(m, ax+16)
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
	c6 = Fn27955(m, aa+16)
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
	bl = Fn9542(m, b, c)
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
	aO = Fn9551(m, b, c)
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
	bo = Fn9542(m, b, c)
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
	av = Fn9542(m, b, c)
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
	A = Fn10037(m, dE)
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
	dv = Fn9542(m, b, c)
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
		b5 = 8710061
	}
cj:
	q = b5
d:
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = q
	if l&1 != 0 {
		goto ck
	}
	b6 = 9355702
cl:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = b6
	dC = Fn11843(m, n+76, 0, 8679425, n+48)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto b
	}
	goto a1
ch:
	b5 = 8704188
	goto cj
b5:
	q = 8779819
	goto d
b4:
	q = 8799752
	goto d
cc:
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	q = 8493834
	goto d
cg:
	q = 8894789
	goto d
cf:
	q = 8890053
	goto d
b9:
	q = 8414624
	goto d
ce:
	q = 8837936
	goto d
cd:
	q = 8838188
	goto d
cb:
	q = 8868385
	goto d
b8:
	q = 8757634
	goto d
b7:
	q = 8493975
	goto d
b6:
	q = 8459706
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
	b6 = 8709948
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
	cg = *(*int32)(unsafe.Add(a, _consts[47]))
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
	dL = Fn9559(m, b, cj, aJ, cj, G, n+76)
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
	Fn9438(m, R)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(G)))
	aj = dT
m:
	Fn11569(m, aj)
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
	cq = 8709948
	goto aN
aO:
	cr = 31
	goto aP
aK:
	cs = 17
	goto aL
aJ:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = w
	Fn9532(m, c, 8580213, n+32)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n)+76))
	Fn9438(m, ee)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	Fn9530(m, c, o, s)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto b
	}
	goto f
aH:
	Fn9527(m, c, w)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	Fn9530(m, c, o, s)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto b
	}
	goto f
aI:
	Fn9529(m, c, w, s)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto b
	}
	Fn9530(m, c, o, s)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn9606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aw, b, ax, ay, c, d, A, B, az, aA, aB, aC, e, aD, aE, aF int32
	var C, aG, aH, aI, aJ, D, aK, aL, aM, aN, f, aO, aP, aQ, aR, E int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, F, a3, a4, G, a5 int32
	var a6, a7, a8, H, a9, ba, bb, bc, bd, be, bf, I, bg, bh, bi, bj int32
	var J, bk, bl, bm, bn, bo, bp, bq, br, K, bs, bt, bu, bv, L, bw int32
	var bx, by, bz, bA, bB, bC, bD, N, bE, bF, bG, bH, O, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, P, bQ, bR, bS, bT, Q, bU, bV, bW, bX, bY int32
	var bZ, R, b0, b1, b2, b3, S, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var T, cd, ce, cf, cg, U, ch, ci, cj, ck, cl, cm, cn, co, V, cp int32
	var cq, cr, cs, W, ct, cu, cv, cw, cx, cy, cz, cA, cB, X, cC, cD int32
	var cE, cF, Y, cG, cH, cI, cJ, Z, cK, cL, cM, cN, cO, aa, cP, cQ int32
	var cR, cS, ab, cT, cU, cV, cW, cX, cY, ac, cZ, c0, c1, c2, ad, c3 int32
	var c4, c5, c6, c7, g, h, c8, i, j, k, ae, af, ag, l, ah, n int32
	var ai, c9, da, db, dc, aj, dd, de, df, o, dg, p, q, r, ak, al int32
	var am, s, an, t, dh, di, dj, dk, ao, dl, dm, dn, do, ap, dp, dq int32
	var dr, ds, u, dt, v, w, x, aq, ar, as, y, at, z, du, dv, dw int32
	var dx, au, dy, dz, dA, dB, av, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int64
	aw = m.G0
	b = aw - 688
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if ax != 95 {
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if ay != 95 {
		goto b
	}
	c = l2 + 16
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	switch d - 5 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	}
c:
	g = *(*int32)(unsafe.Add(a, _consts[38]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if h != l2 {
		goto q
	}
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ai&16 != 0 {
		goto s
	}
	aj = ai
t:
	if aj&1 != 0 {
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(b))) = dd
	Fn11863(m, 2, 8394209, b)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
b:
	m.G0 = b + 688
	return
u:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dJ
	Fn11865(m, l3, 8811078, b+336)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dG
	Fn11865(m, l3, 8811078, b+144)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	d0 = *(*int64)(unsafe.Add(a, uint32(c)))
	d1 = *(*int64)(unsafe.Add(a, uint32(X)))
	if d0^8391155484244270943|(d1^7310575247908893797) != 0 {
		goto c
	}
	Fn9610(m, 1, l0, l1, l3)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ac&16 != 0 {
		goto x
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cZ
	Fn11863(m, l3, 8968216, b+304)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = c2
y:
	if ad&1 == 0 {
		goto z
	}
A:
	Fn9611(m, 0, l0, l1, l3, 128)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn9609(m, l0, l1, l3, 256)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto b
p:
	dY = *(*int64)(unsafe.Add(a, uint32(c)))
	dZ = *(*int64)(unsafe.Add(a, uint32(l2+21)))
	if dY^7598247067776278367|(dZ^7312272859201106533) != 0 {
		goto c
	}
	Fn9610(m, 1, l0, l1, l3)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aa&16 != 0 {
		goto B
	}
	ab = aa
C:
	if ab&1 == 0 {
		goto D
	}
E:
	Fn9611(m, 0, l0, l1, l3, 128)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn9609(m, l0, l1, l3, 16384)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
F:
	dU = *(*int64)(unsafe.Add(a, uint32(c)))
	dV = *(*int64)(unsafe.Add(a, uint32(A)))
	if dU^7595168362051952479|(dV^8027224784820855397) == 0 {
		goto G
	}
	dW = *(*int64)(unsafe.Add(a, uint32(c)))
	X = l2 + 19
	dX = *(*int64)(unsafe.Add(a, uint32(X)))
	if dW^7809639168886398815|(dX^7312272859201106533) != 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if cC != 0 {
		goto H
	}
I:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Y&16 != 0 {
		goto J
	}
	Z = Y
K:
	if Z&1 == 0 {
		goto L
	}
M:
	Fn9609(m, l0, l1, l3, 128)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
N:
	dS = *(*int64)(unsafe.Add(a, uint32(c)))
	dT = int64(*(*uint16)(unsafe.Add(a, uint32(C))))
	if dS^7598263560467406687|(dT^26478) != 0 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if b9 != 0 {
		goto O
	}
P:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if T&16 != 0 {
		goto Q
	}
	U = T
R:
	if U&1 == 0 {
		goto S
	}
T:
	Fn9609(m, l0, l1, l3, 64)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
o:
	dQ = *(*int64)(unsafe.Add(a, uint32(c)))
	dR = int64(*(*uint32)(unsafe.Add(a, uint32(l2+24))))
	if dQ^8391169743467536223|(dR^1667855457) != 0 {
		goto c
	}
	Fn9610(m, 2, l0, l1, l3)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if R&16 != 0 {
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = b0
	Fn11863(m, l3, 8968216, b+640)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = b3
V:
	if S&1 == 0 {
		goto W
	}
X:
	Fn9611(m, 0, l0, l1, l3, 64)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn9611(m, 1, l0, l1, l3, 128)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
k:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(l2+20))))
	if bN^1633902431|(bO^27756) != 0 {
		goto c
	}
	Fn9610(m, 2, l0, l1, l3)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if P&16 != 0 {
		goto Y
	}
	Q = P
Z:
	if Q&1 == 0 {
		goto aa
	}
ab:
	Fn9611(m, 0, l0, l1, l3, 64)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn9611(m, 1, l0, l1, l3, 128)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
ac:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	if bp^1853185887|(bq^1952805742) == 0 {
		goto ad
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = *(*int32)(unsafe.Add(a, uint32(l2+19)))
	if bB^1936285535|(bC^1952805747) != 0 {
		goto c
	}
	Fn9610(m, 1, l0, l1, l3)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if N&16 != 0 {
		goto ae
	}
	O = N
af:
	if O&1 == 0 {
		goto ag
	}
ah:
	Fn9611(m, 0, l0, l1, l3, 64)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn9609(m, l0, l1, l3, 12)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	F = l2 + 20
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a2^1701273439|(a3^116) == 0 {
		goto ai
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bd^1702059871|(be^116) != 0 {
		goto c
	}
	Fn9610(m, 2, l0, l1, l3)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I&16 != 0 {
		goto aj
	}
	J = I
ak:
	if J&1 == 0 {
		goto al
	}
am:
	Fn9611(m, 0, l0, l1, l3, 64)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn9609(m, l0, l1, l3, 16384)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
l:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	E = l2 + 19
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if aR^1818451807|(aS^1701736300) != 0 {
		goto ac
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aT != 0 {
		goto an
	}
ao:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aX&16 != 0 {
		goto ap
	}
aq:
	Fn9609(m, l0, l1, l3, 16384)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
m:
	dO = *(*int64)(unsafe.Add(a, uint32(c)))
	C = l2 + 24
	dP = int64(*(*uint16)(unsafe.Add(a, uint32(C))))
	if dO^8462954688753721183|(dP^29795) != 0 {
		goto N
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aG != 0 {
		goto ar
	}
as:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D&16 != 0 {
		goto at
	}
	f = D
au:
	if f&8192 != 0 {
		goto u
	}
	if f&536870912 == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aO
	Fn11865(m, l3, 9005730, b+320)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dM = *(*int64)(unsafe.Add(a, uint32(c)))
	A = l2 + 19
	dN = *(*int64)(unsafe.Add(a, uint32(A)))
	if dM^8247343735774601055|(dN^8386676065534439023) != 0 {
		goto F
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B&16 != 0 {
		goto av
	}
	e = B
aw:
	if e&8192 != 0 {
		goto v
	}
	if e&536870912 == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	Fn11865(m, l3, 9005730, b+128)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = az
	Fn11863(m, l3, 8968249, b+160)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		e = aC
		goto aw
	}
a:
	return
ar:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aH
	Fn11863(m, l3, 8503819, b+368)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto as
at:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aK
	Fn11863(m, l3, 8968249, b+352)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = aN
	goto au
an:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = aU
	Fn11863(m, l3, 8503819, b+448)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto ao
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = aY
	Fn11863(m, l3, 8968249, b+432)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto aq
ai:
	Fn9610(m, 1, l0, l1, l3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if G&16 != 0 {
		goto ax
	}
	H = G
ay:
	if H&1 == 0 {
		goto az
	}
aA:
	Fn9611(m, 0, l0, l1, l3, 64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = a5
	Fn11863(m, l3, 8968249, b+544)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = a8
	goto ay
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = a9
	Fn11863(m, 2, 8394209, b+528)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto aA
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = bg
	Fn11863(m, l3, 8968249, b+576)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = bj
	goto ak
al:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bk
	Fn11863(m, 2, 8394209, b+560)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto am
ad:
	Fn9610(m, 1, l0, l1, l3)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if K&16 != 0 {
		goto aB
	}
	L = K
aC:
	if L&1 == 0 {
		goto aD
	}
aE:
	Fn9611(m, 0, l0, l1, l3, 64)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn9609(m, l0, l1, l3, 16384)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bs
	Fn11863(m, l3, 8968249, b+480)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = bv
	goto aC
aD:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bw
	Fn11863(m, 2, 8394209, b+464)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto aE
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = bE
	Fn11863(m, l3, 8968249, b+512)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = bH
	goto af
ag:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bI
	Fn11863(m, 2, 8394209, b+496)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto ah
Y:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = bQ
	Fn11863(m, l3, 8968249, b+608)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = bT
	goto Z
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = bU
	Fn11863(m, 2, 8394209, b+592)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto ab
U:
	S = R
	goto V
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = b4
	Fn11863(m, 2, 8394209, b+624)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto X
O:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ca
	Fn11863(m, l3, 8503819, b+416)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto P
Q:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cd
	Fn11863(m, l3, 8968249, b+400)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = cg
	goto R
S:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ch
	Fn11863(m, 2, 8394209, b+384)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto T
G:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if cl != 0 {
		goto aF
	}
aG:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V&16 != 0 {
		goto aH
	}
	W = V
aI:
	if W&1 == 0 {
		goto aJ
	}
aK:
	Fn9609(m, l0, l1, l3, 130)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if cx&32 == 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy-12))))
	if cz&2 == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cA
	Fn11863(m, 8192, 8937482, b+176)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
aF:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cm
	Fn11863(m, l3, 8503819, b+224)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto aG
aH:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cp
	Fn11863(m, l3, 8968249, b+208)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = cs
	goto aI
aJ:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ct
	Fn11863(m, 2, 8394209, b+192)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto aK
H:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cD
	Fn11863(m, l3, 8503819, b+272)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto I
J:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cG
	Fn11863(m, l3, 8968249, b+256)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = cJ
	goto K
L:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cK
	Fn11863(m, 2, 8394209, b+240)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto M
B:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cP
	Fn11863(m, l3, 8968249, b+672)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = cS
	goto C
D:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cT
	Fn11863(m, 2, 8394209, b+656)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto E
x:
	ad = ac
	goto y
z:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c3
	Fn11863(m, 2, 8394209, b+288)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto A
d:
	o = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if o != l2 {
		goto aL
	}
aM:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if dh != 0 {
		goto aN
	}
aO:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ao&16 != 0 {
		goto aP
	}
	ap = ao
aQ:
	if ap&1 == 0 {
		goto aR
	}
aS:
	Fn9609(m, l0, l1, l3, 128)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
q:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d != c8 {
		goto d
	}
	i = 0
	if d == i {
		n = i
		goto e
	}
	j = c
	k = h + 16
	ae = d
aT:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if af == ag {
		goto aU
	}
	n = af - ag
e:
	if n != 0 {
		goto d
	}
	goto r
aU:
	l = 1
	ah = ae - l
	if ah != 0 {
		j = j + l
		k = k + l
		ae = ah
		goto aT
	}
	n = i
	goto e
s:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	da = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c9
	Fn11863(m, l3, 8968249, b+16)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = dc
	goto t
f:
	u = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if u != l2 {
		goto aV
	}
aW:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if du != 0 {
		goto aX
	}
aY:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if au&16 != 0 {
		goto aZ
	}
	av = au
a0:
	if av&1 == 0 {
		goto a1
	}
g:
	Fn9609(m, l0, l1, l3, 16384)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto b
aL:
	dg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if d != dg {
		goto f
	}
	p = 0
	if d == p {
		t = p
		goto h
	}
	q = c
	r = o + 16
	ak = d
a2:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if al == am {
		goto a3
	}
	t = al - am
h:
	if t != 0 {
		goto f
	}
	goto aM
a3:
	s = 1
	an = ak - s
	if an != 0 {
		q = q + s
		r = r + s
		ak = an
		goto a2
	}
	t = p
	goto h
aN:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = di
	Fn11863(m, l3, 8503819, b - -64)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto aO
aP:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dl
	Fn11863(m, l3, 8968249, b+48)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = do
	goto aQ
aR:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dp
	Fn11863(m, 2, 8394209, b+32)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aS
aV:
	dt = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if d != dt {
		goto b
	}
	v = 0
	if d == v {
		z = v
		goto i
	}
	w = c
	x = u + 16
	aq = d
a4:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ar == as {
		goto a5
	}
	z = ar - as
i:
	if z != 0 {
		goto b
	}
	goto aW
a5:
	y = 1
	at = aq - y
	if at != 0 {
		w = w + y
		x = x + y
		aq = at
		goto a4
	}
	z = v
	goto i
aX:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dv
	Fn11863(m, l3, 8503819, b+112)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto aY
aZ:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dy
	Fn11863(m, l3, 8968249, b+96)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = dB
	goto a0
a1:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	Fn11863(m, 2, 8394209, b+80)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn11847(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bs, e, b, ag, w, ah, x, bt, y, bu, bv, ai, bw, aj, j, ak int32
	var al, bx, by, am, z, A, B, bz, bA, bB, an, bC, ao, ap, aq, bD int32
	var bE, bF, ar, bG, as, at, c, au, bH, bI, d, bJ, bK, bL, h, bM int32
	var av, k, C, aw, D, bN, E, bO, bP, ax, bQ, ay, az, aA, bR, bS int32
	var bT, aB, bU, f, bV, bW, aC, F, bX, G, bY, bZ, aD, b0, aE, aF int32
	var aG, aH, H, b1, I, b2, b3, aI, b4, aJ, l, aK, aL, b5, b6, J int32
	var b7, b8, n, b9, ca, cb, cc, aM, cd, ce, cf, cg, aN, o, K, aO int32
	var L, ch, N, ci, cj, aP, ck, O, aQ, aR, aS, aT, aU, p, cl, cm int32
	var cn, co, aV, cp, q, aW, cq, P, cr, cs, Q, ct, cu, cv, aX, cw int32
	var aY, aZ, a0, cx, cy, cz, cA, cB, R, cC, cD, cE, cF, i, cG, cH int32
	var a1, cI, a2, S, a3, r, T, a4, a5, cJ, U, cK, cL, s, a6, V int32
	var a7, a8, cM, W, t, X, a9, Y, cN, Z, cO, cP, ba, cQ, bb, bc int32
	var bd, cR, cS, cT, cU, be, u, aa, bf, ab, cV, ac, cW, cX, bg, cY int32
	var bh, bi, bj, bk, cZ, g, c0, v, ad, bl, ae, c1, af, c2, c3, bm int32
	var c4, bn, bo, bp, bq, c5, c6, c7, br, c8, c9 int32
	var da, db int64
	var dc float64
	_, _, _, _, _, _, _, _, _, _, _, _ = bu, bA, bO, bY, b2, ca, ci, cm, cu, cO, cW, c2
	bs = m.G0
	e = bs - 32
	m.G0 = e
	b = l1
f:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ag != 10 {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	b = cU + 8
	goto f
b:
	m.G0 = e + 32
	return
c:
	Fn11848(m, l0, 23159960, l2, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto b
h:
	g = Fn11646(m, b)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad != 0 {
		goto i
	}
	af = v
j:
	c2 = Fn11736(m, l0, af, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bn = af
	bo = bm
	bp = c4
k:
	if v != 0 {
		goto l
	}
m:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = bn
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if c6&64 != 0 {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	br = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto b
	}
	Fn9438(m, g)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto b
n:
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(be)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa != 0 {
		goto o
	}
	ac = u
p:
	cW = Fn11736(m, l0, ac, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = bg
	bi = ac
	bj = cY
q:
	if u != 0 {
		goto r
	}
s:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = bi
	goto b
g:
	switch ag - 4 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
	case 3:
		goto v
	case 4:
		goto w
	default:
		goto h
	}
	goto n
u:
	dc = *(*float64)(unsafe.Add(a, uint32(b)))
	cS = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn11739(m, l0, dc, cS, 0)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
t:
	a2 = e + 31
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S < 0 {
		goto x
	}
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(cL)
	s = S
	a6 = a2
y:
	V = a6 - 1
	a7 = 10
	a8 = base.I32_div_u_s(s, a7)
	cM = s - a8*a7 | 48
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(cM)
	if 9 < uint32(s) {
		s = a8
		a6 = V
		goto y
	}
	W = V
z:
	t = a2 - W
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X != 0 {
		goto A
	}
	Z = t
B:
	cO = Fn11736(m, l0, Z, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = Z
	bc = ba
	bd = cQ
C:
	if t != 0 {
		goto D
	}
E:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = bb
	goto b
w:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(au)+19)))
	if bH&64 != 0 {
		goto F
	}
	d = 0
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+68))
	h = m.T0[bL].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	av = h + 16
	k = Fn27955(m, av)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto H
	}
	E = k
I:
	bO = Fn11736(m, l0, E, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = E
	az = ax
	aA = bQ
J:
	if k != 0 {
		goto K
	}
L:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = ay
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bS&64 != 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = bT - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+19)))
	if bW&16 == 0 {
		goto M
	}
	if f == 0 {
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = aH + 5
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(H) < uint32(b1) {
		aJ = f
		l = H
		aK = aH
		goto O
	}
	I = H
P:
	b2 = Fn11736(m, l0, I, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = aI
	l = I
	aK = b4
O:
	aL = aJ + aK
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	*(*uint8)(unsafe.Add(a, uint32(aL)+20)) = uint8(b5)
	b6 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = b6
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = l
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+308))
	if b8 != 0 {
		goto Q
	}
	aT = J
	aU = l
R:
	p = aU + 1
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cl) <= uint32(p) {
		goto S
	}
	aV = aT
T:
	cp = 10
	*(*uint8)(unsafe.Add(a, uint32(aV+p+15))) = uint8(cp)
	q = p
U:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = q
	if d != 0 {
		goto V
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cs&32 == 0 {
		goto W
	}
X:
	Q = q + 12
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ct) <= uint32(Q) {
		goto Y
	}
	aY = aW
	aZ = q
Z:
	a0 = aY + aZ
	cx = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(a0)+24)) = cx
	db = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(a0)+16)) = db
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = Q
	goto b
v:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto aa
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = ah + 6
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(bt) {
		aj = w
		j = x
		ak = ah
		goto ab
	}
	y = x
ac:
	bu = Fn11736(m, l0, y, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = ai
	j = y
	ak = bw
ab:
	al = aj + ak
	bx = int32(*(*uint16)(unsafe.Add(a, _consts[54])))
	*(*uint16)(unsafe.Add(a, uint32(al)+20)) = uint16(bx)
	by = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = by
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = j
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A&64 != 0 {
		goto ad
	}
	if A&32 != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = A | 32
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = bF
af:
	Fn11848(m, l0, ar, l2, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at&64 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = at & -97
	goto b
aa:
	y = 6
	goto ac
a:
	return
ad:
	ar = z
	goto af
ae:
	B = j + 12
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bz) <= uint32(B) {
		goto ag
	}
	ao = am
	ap = j
ah:
	aq = ap + ao
	bD = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = bD
	da = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = da
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = B
	goto b
ag:
	bA = Fn11736(m, l0, B, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = an
	ap = bC
	goto ah
F:
	bI = *(*int32)(unsafe.Add(a, uint32(au)+24))
	d = c + bI<<4 + 44
	goto G
H:
	aw = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = aw + k
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(bN) {
		ay = D
		az = C
		aA = aw
		goto J
	}
	E = D
	goto I
K:
	base.MemoryCopy(m, az+aA+16, av, k)
	goto L
M:
	if f == 0 {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = aC + 8
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(bX) {
		aE = f
		aF = F
		aG = aC
		goto aj
	}
	G = F
ak:
	bY = Fn11736(m, l0, G, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = aD
	aF = G
	aG = b0
aj:
	*(*int64)(unsafe.Add(a, uint32(aE+aG)+16)) = 753336324905389856
	q = aF
	goto U
ai:
	G = 8
	goto ak
N:
	I = 5
	goto P
Q:
	n = l + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b9) <= uint32(n) {
		goto al
	}
	aM = J
am:
	cd = 58
	*(*uint8)(unsafe.Add(a, uint32(aM+n+15))) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = n
	cf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+308))
	aN = *(*int32)(unsafe.Add(a, uint32(cg<<2)+uint32(_consts[56])))
	o = Fn27955(m, aN)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K != 0 {
		goto an
	}
	N = o
ao:
	ci = Fn11736(m, l0, N, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	O = N
	aQ = aP
	aR = ck
ap:
	if o != 0 {
		goto aq
	}
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = O
	aT = aS
	aU = O
	goto R
al:
	ca = Fn11736(m, l0, n, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = cc
	goto am
an:
	aO = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = aO + o
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(L) < uint32(ch) {
		O = L
		aQ = K
		aR = aO
		goto ap
	}
	N = L
	goto ao
aq:
	base.MemoryCopy(m, aQ+aR+16, aN, o)
	goto ar
S:
	cm = Fn11736(m, l0, p, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = co
	goto T
e:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cG&64 != 0 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = cH - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto b
	}
	Fn11314(m, i)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
W:
	R = Fn11588(m, b, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if R == 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cD | 32
	Fn11848(m, l0, R, l2, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cF & -33
	i = R
	goto e
as:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cz | 32
	Fn11848(m, l0, P, l2, 1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cB & -33
	i = P
	goto e
V:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cq&32 != 0 {
		goto X
	}
	P = Fn11588(m, b, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if P != 0 {
		goto as
	}
	goto c
Y:
	cu = Fn11736(m, l0, Q, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = aX
	aZ = cw
	goto Z
x:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(a3)
	r = a3 - S
	T = e + 30
at:
	a4 = 10
	a5 = base.I32_div_u_s(r, a4)
	cJ = r - a5*a4 | 48
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(cJ)
	U = T - 1
	if 9 < uint32(r) {
		r = a5
		T = U
		goto at
	}
	cK = 45
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(cK)
	W = U
	goto z
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = a9 + t
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Y) < uint32(cN) {
		bb = Y
		bc = X
		bd = a9
		goto C
	}
	Z = Y
	goto B
D:
	base.MemoryCopy(m, bc+bd+16, W, t)
	goto E
o:
	bf = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = bf + u
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ab) < uint32(cV) {
		bh = aa
		bi = ab
		bj = bf
		goto q
	}
	ac = ab
	goto p
r:
	bk = 16
	base.MemoryCopy(m, bh+bj+bk, be+bk, u)
	goto s
i:
	bl = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = bl + v
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(c1) {
		bn = ae
		bo = ad
		bp = bl
		goto k
	}
	af = ae
	goto j
l:
	bq = 16
	base.MemoryCopy(m, bo+bp+bq, g+bq, v)
	goto m
}
func Fn11848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ao, bJ, b, w, l, ap, bK, x, bL, y, bM, bN, bO, z, aq, bP int32
	var A, ar, B, as, C, bQ, D, bR, bS, at, bT, au, av, aw, bU, E int32
	var ax, ay, az, aA, aB, bV, g, n, c, aC, aD, bW, bX, bY, bZ, b0 int32
	var aE, o, F, d, aF, aG, b1, p, aH, b2, G, b3, H, b4, b5, b6 int32
	var I, aI, b7, J, aJ, K, b8, L, b9, N, ca, cb, cc, h, aK, cd int32
	var q, ce, cf, cg, r, O, aL, P, ch, Q, ci, cj, aM, ck, e, aN int32
	var aO, i, aP, aQ, cl, R, cm, cn, aR, co, aS, aT, aU, cp, j, cq int32
	var cr, aV, cs, aW, aX, ct, aY, aZ, S, k, cu, cv, cw, a0, cx, a1 int32
	var a2, a3, T, cy, cz, cA, a4, cB, a5, a6, a7, a8, U, V, cC, cD int32
	var cE, a9, cF, ba, bb, bc, bd, be, s, W, bf, bg, cG, X, cH, cI int32
	var bh, t, Y, bi, bj, cJ, Z, aa, bk, ab, cK, cL, cM, bl, cN, bm int32
	var bn, bo, f, bp, ac, cO, cP, cQ, bq, cR, br, bs, bt, cS, cT, cU int32
	var cV, ad, bu, ae, cW, af, cX, cY, bv, cZ, bw, bx, by, c0, bz, ag int32
	var bA, u, bB, v, c1, ah, c2, ai, c3, c4, c5, aj, bC, c6, ak, bD int32
	var al, bE, am, c7, an, c8, c9, bF, da, bG, bH, bI, db, dc int32
	var dd int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bM, bR, b4, ca, ci, cm, cq, cv, cz, cD, cL, cP, cX, c3, c8
	ao = 0
	bJ = m.G0
	b = bJ - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao < l2 {
		goto f
	}
	if w != 0 {
		B = w
		goto c
	}
	D = 2
g:
	bR = Fn11736(m, l0, D, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = D
	av = at
	aw = bT
h:
	bU = 2600
	*(*uint16)(unsafe.Add(a, uint32(av+aw)+16)) = uint16(bU)
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = au
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ax != 0 {
		goto i
	}
	u = E
j:
	if 0 < l2 {
		goto k
	}
	if u != 0 {
		al = u
		goto d
	}
	an = 2
l:
	c8 = Fn11736(m, l0, an, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	da = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bG = an
	bH = bF
	bI = da
m:
	db = 2601
	*(*uint16)(unsafe.Add(a, uint32(bH+bI)+16)) = uint16(db)
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = bG
	m.G0 = b + 48
	return
c:
	as = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = as + 2
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) < uint32(bQ) {
		au = C
		av = B
		aw = as
		goto h
	}
	D = C
	goto g
f:
	l = w
	ap = l2
n:
	if l == 0 {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	x = bK + 1
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(bL) {
		z = x
		aq = l
		goto p
	}
	y = x
q:
	bM = Fn11736(m, l0, y, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y
	aq = bO
p:
	bP = 32
	*(*uint8)(unsafe.Add(a, uint32(z+aq+15))) = uint8(bP)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = z
	ar = ap - 1
	if ar != 0 {
		l = A
		ap = ar
		goto n
	}
	B = A
	goto c
o:
	y = 1
	goto q
a:
	return
i:
	ay = l2 + 3
	az = 0
	if az < ay {
		goto r
	}
	aA = az
s:
	aB = b + 47
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = E
	n = 0
	c = bV
	aC = ao
	aD = ax
t:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bW&4 != 0 {
		goto u
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bZ == 12 {
		goto v
	}
	aE = c
w:
	o = bY
	F = aE
	d = bX
	aF = n
	aG = c + 24
x:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if b1 != 0 {
		goto y
	}
	ag = g
z:
	bA = aD - 1
	if bA != 0 {
		g = ag
		n = aF
		c = aG
		aC = d
		aD = bA
		goto t
	}
	u = ag
	goto j
r:
	aA = ay
	goto s
u:
	o = n
	F = c
	d = aC
	aF = n + 1
	aG = c + 16
	goto x
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = b0
	goto w
y:
	if base.B2i32(l2 < -3) == 0 {
		goto A
	}
	if g != 0 {
		K = g
		goto e
	}
	N = 1
B:
	ca = Fn11736(m, l0, N, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = N
	aK = cc
C:
	cd = 91
	*(*uint8)(unsafe.Add(a, uint32(h+aK+15))) = uint8(cd)
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	if d != 0 {
		goto D
	}
	if o < 0 {
		goto E
	}
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(cI)
	bh = aB
	t = o
F:
	Y = bh - 1
	bi = 10
	bj = base.I32_div_u_s(t, bi)
	cJ = t - bj*bi | 48
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(cJ)
	if 9 < uint32(t) {
		bh = Y
		t = bj
		goto F
	}
	Z = Y
G:
	aa = aB - Z
	bk = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ab = aa + bk
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cK) <= uint32(ab) {
		goto H
	}
	bm = bk
	bn = q
I:
	if aa != 0 {
		goto J
	}
K:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = ab
	f = bo
b:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = bp + 5
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cO) <= uint32(ac) {
		goto L
	}
	br = bp
	bs = f
M:
	bt = br + bs
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(bt)+20)) = uint8(cS)
	cT = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = ac
	Fn11847(m, l0, F, l2+8)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
		goto N
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = bu + 1
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(cW) {
		bw = ae
		bx = ad
		by = bu
		goto O
	}
	af = ae
P:
	cX = Fn11736(m, l0, af, 0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = af
	bx = bv
	by = cZ
O:
	c0 = 10
	*(*uint8)(unsafe.Add(a, uint32(bx+by)+16)) = uint8(c0)
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = bw
	ag = bz
	goto z
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = b8 + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(L) < uint32(b9) {
		h = L
		aK = K
		goto C
	}
	N = L
	goto B
A:
	p = g
	aH = aA + 1
Q:
	if p == 0 {
		goto R
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	G = b2 + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(G) < uint32(b3) {
		I = G
		aI = p
		goto S
	}
	H = G
T:
	b4 = Fn11736(m, l0, H, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = H
	aI = b6
S:
	b7 = 32
	*(*uint8)(unsafe.Add(a, uint32(I+aI+15))) = uint8(b7)
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = I
	aJ = aH - 1
	if aJ != 0 {
		p = J
		aH = aJ
		goto Q
	}
	K = J
	goto e
R:
	H = 1
	goto T
D:
	if l3 != 0 {
		goto U
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = U + h
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cC) <= uint32(V) {
		goto V
	}
	ba = h
	bb = q
W:
	if U != 0 {
		goto X
	}
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = V
	f = bd
	goto b
U:
	ce = Fn9852(m, d, b+12, b+16, b+8)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != 0 {
		goto Z
	}
	Q = r
aa:
	ci = Fn11736(m, l0, Q, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	e = Q
	aN = aM
	aO = ck
ab:
	if r != 0 {
		goto ac
	}
ad:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aP == 0 {
		f = i
		goto b
	}
	if ce != 0 {
		f = i
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if cl == 42 {
		goto ae
	}
	j = e + 1
	if uint32(aQ) <= uint32(j) {
		goto af
	}
	aW = e
	aX = i
ag:
	ct = 58
	*(*uint8)(unsafe.Add(a, uint32(aW+aX)+16)) = uint8(ct)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = Fn27955(m, aZ)
	a = m.M
	k = S + j
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cu) <= uint32(k) {
		goto ah
	}
	a1 = j
	a2 = aY
ai:
	if S != 0 {
		goto aj
	}
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = k
	T = k + 8
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cy) <= uint32(T) {
		goto al
	}
	a5 = a3
	a6 = k
am:
	*(*int64)(unsafe.Add(a, uint32(a6+a5)+16)) = 7310575256332300346
	a7 = T
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = a7
	f = a8
	goto b
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = aL + r
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(P) < uint32(ch) {
		e = P
		aN = O
		aO = aL
		goto ab
	}
	Q = P
	goto aa
ac:
	base.MemoryCopy(m, aN+aO+16, cg, r)
	goto ad
ae:
	R = e + 10
	if uint32(aQ) <= uint32(R) {
		goto ao
	}
	aS = e
	aT = i
ap:
	aU = aS + aT
	cp = int32(*(*uint16)(unsafe.Add(a, _consts[59])))
	*(*uint16)(unsafe.Add(a, uint32(aU)+24)) = uint16(cp)
	dd = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = dd
	a7 = R
	goto an
ao:
	cm = Fn11736(m, l0, R, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = co
	aT = aR
	goto ap
af:
	cq = Fn11736(m, l0, j, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	cs = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = cs
	aX = aV
	goto ag
ah:
	cv = Fn11736(m, l0, k, 0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cx = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = cx
	a2 = a0
	goto ai
aj:
	base.MemoryCopy(m, a1+a2+16, aZ, S)
	goto ak
al:
	cz = Fn11736(m, l0, T, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = a4
	a6 = cB
	goto am
V:
	cD = Fn11736(m, l0, V, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cF = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = cF
	bb = a9
	goto W
X:
	bc = 16
	base.MemoryCopy(m, ba+bb+bc, d+bc, U)
	goto Y
E:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(be)
	s = be - o
	W = b + 46
aq:
	bf = 10
	bg = base.I32_div_u_s(s, bf)
	cG = s - bg*bf | 48
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(cG)
	X = W - 1
	if 9 < uint32(s) {
		s = bg
		W = X
		goto aq
	}
	cH = 45
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cH)
	Z = X
	goto G
H:
	cL = Fn11736(m, l0, ab, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	cN = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = cN
	bn = bl
	goto I
J:
	base.MemoryCopy(m, bm+bn+16, Z, aa)
	goto K
L:
	cP = Fn11736(m, l0, ac, 0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = cR
	bs = bq
	goto M
N:
	af = 1
	goto P
d:
	bE = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = bE + 2
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(am) < uint32(c7) {
		bG = am
		bH = al
		bI = bE
		goto m
	}
	an = am
	goto l
k:
	bB = l2
	v = u
ar:
	if v == 0 {
		goto as
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ah = c1 + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ah) < uint32(c2) {
		aj = ah
		bC = v
		goto at
	}
	ai = ah
au:
	c3 = Fn11736(m, l0, ai, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = ai
	bC = c5
at:
	c6 = 32
	*(*uint8)(unsafe.Add(a, uint32(aj+bC+15))) = uint8(c6)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aj
	bD = bB - 1
	if bD != 0 {
		bB = bD
		v = ak
		goto ar
	}
	al = ak
	goto d
as:
	ai = 1
	goto au
}
func Fn12575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dq = Fn12533(m, l0, l2, 1, 2, v, v, v, v, 9320045, b)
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
	g = Fn12572(m, l0, l1, l2, b+252)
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
	cS = 8527451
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
	cV = 8527451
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
	ei = Fn12791(m, bU)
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
	A = Fn12774(m, ek, aL, aL)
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
	Fn12202(m, cN, fy, fz, 23, cN)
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
	dD = Fn12576(m, l0, w)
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
	dK = Fn12533(m, l0, l2, 529, 2, bu, U, U, U, 9307396, b+176)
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
	dy = Fn12533(m, l0, l2, 528, 2, bf, S, S, S, 9303578, b+96)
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
	dv = Fn12533(m, l0, l2, 534, 2, be, R, R, R, 9309384, b+80)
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
	j = Fn12397(m, n, bx, b+192, 50)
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
	dT = Fn12533(m, l0, r, 519, 2, r, r, r, r, 9322925, b+160)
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
	d5 = Fn12533(m, l0, l2, 515, 2, n, bL, X, X, 9316174, b+128)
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
	Fn12530(m, l0)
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
	d3 = Fn12533(m, l0, z, 519, 2, z, z, z, z, 9322925, b+144)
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
	ec = Fn12533(m, l0, l2, 532, 2, bP, Z, Z, Z, 9307510, b+112)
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
	eg = Fn12529(m, l0, g)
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
	en = Fn12576(m, l0, e)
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
	ac = Fn12776(m, A, cf, cf)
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
	Fn12202(m, cg, eS, eT, 23, cg)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
i:
	Fn12775(m, A)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
bo:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = uint8(aO)
	Fn12532(m, c+5040, 5000, ef, 1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aO)
	if aa == aO {
		goto c
	}
	ad = Fn27955(m, c+32)
	a = m.M
	if 4951 <= ad {
		goto bp
	}
	e0 = 40
	*(*uint16)(unsafe.Add(a, uint32(c+32+ad))) = uint16(e0)
	f = aa
bq:
	B = Fn27955(m, c+32)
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
	cG = Fn27955(m, c+32)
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
	fr = Fn12533(m, l0, l2, 504, 2, cL, cK, ag, ag, 9309178, c)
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
	Fn12775(m, A)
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
	Fn12202(m, b6, eK, eL, 23, b6)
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
	N = Fn12397(m, es, b4, c+5040, 50)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if N == 0 {
		goto bD
	}
	aN = Fn12776(m, A, N, 0)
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
	eF = Fn12776(m, A, eE, 0)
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
	Fn12202(m, b5, ex, ey, 23, b5)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto i
bK:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12324(m, ev)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto i
by:
	eI = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12324(m, eI)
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
	Fn12324(m, eQ)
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
	fn = Fn27955(m, cE)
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
	fi = Fn27955(m, cB)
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
	cj = Fn27955(m, ci)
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
	cn = Fn27955(m, aR)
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
	e9 = Fn27955(m, af)
	a = m.M
	fa = Fn27949(m, e9+af, cu)
	a = m.M
	fb = Fn27955(m, af)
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
	e6 = Fn27955(m, cr)
	a = m.M
	cs = e6 + cr
	e7 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(cs)+4)) = uint8(e7)
	e8 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(cs))) = e8
	goto c
b1:
	cw = c + 32
	fd = Fn27955(m, cw)
	a = m.M
	fe = Fn27949(m, fd+cw, cv)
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
	fp = Fn12533(m, l0, l2, 504, 2, aK, cI, cH, cJ, 9309241, c+16)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	ah = cJ
	goto L
aC:
	fw = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12324(m, fw)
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
	fP = Fn12533(m, l0, l2, 506, 1, dh, di, dj, dk, 9302123, b+48)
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
	fN = Fn12533(m, l0, l2, 524, 1, dc, dd, de, df, 9302181, b - -64)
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
	fL = Fn12533(m, l0, l2, 518, 2, aq, bc, ap, db, 9308435, b+32)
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
	fJ = Fn12533(m, l0, l2, 518, 2, aq, ap, ar, ar, 9311083, b+16)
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
func Fn12902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, bt, bu, b, bv, bw, A, am, B, an, bx, by, i, C, D, E int32
	var ao, bz, ap, j, p, F, aq, bA, bB, bC, bD, bE, bF, ar, bG, bH int32
	var G, as, bI, bJ, g, bK, h, bL, H, I, at, bM, au, k, J, av int32
	var bN, bO, aw, bP, bQ, l, K, L, bR, ax, q, bS, ay, az, aA, bT int32
	var bU, aB, bV, n, N, O, bW, aC, r, bX, aD, aE, s, aF, bY, bZ int32
	var P, Q, b0, b1, aG, b2, aH, R, aI, aJ, b3, t, aK, b4, aL, aM int32
	var b5, b6, aN, b7, b8, aO, b9, S, aP, aQ, aR, ca, aS, aT, cb, aU int32
	var cc, u, f, cd, T, ce, v, cf, aV, aW, w, aX, cg, aY, U, V int32
	var ch, ci, aZ, cj, a0, a1, a2, ck, W, a3, cl, x, cm, cn, a4, a5 int32
	var X, a6, co, a7, cp, Y, cq, a8, cr, cs, ct, cu, cv, cw, a9, Z int32
	var cx, cy, ba, bb, aa, cz, cA, bc, bd, ab, cB, ac, cC, cD, y, be int32
	var ad, cE, bf, o, ae, af, ag, bg, ah, cF, bh, ai, cG, cH, bi, cI int32
	var cJ, aj, bj, bk, ak, bl, bm, cK, z, bn, cL, bo, bp, cM, cN, bq int32
	var cO, cP, br, cQ, al, bs, c, e, cR int32
	d = 0
	bt = m.G0
	m.G0 = bt - 32
	bu = m.G0
	if bu < d {
		goto t
	}
	b = l1
u:
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bv {
	case 0:
		goto v
	default:
	case 2:
		goto w
	case 3:
		goto d
	case 5:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 10, 18:
		goto A
	case 11, 13:
		goto B
	case 14:
		goto C
	case 15:
		goto g
	case 16:
		goto D
	case 17:
		goto E
	}
l:
	e = -1
c:
	cR = m.G0
	m.G0 = cR + 32
	return e
t:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = c
	goto c
d:
	c = 0
	goto b
g:
	y = 0
	be = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if ad == y {
		c = y
		goto b
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cE == 0 {
		c = y
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bf | 1
	ae = ad
	ag = be
	ah = y
	o = ae
	af = ag
	bg = ah
F:
	if bg == o {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if o == cF {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bh != 0 {
		goto G
	}
	aj = af
H:
	bj = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if bj != 0 {
		ae = bj
		ag = aj
		ah = o
		o = ae
		af = ag
		bg = ah
		goto F
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bf
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bk <= 0 {
		goto d
	}
	ak = 20
	bl = bk
	bm = 0
I:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	z = cK + ak
	bn = z - 16
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if cL&1 != 0 {
		goto J
	}
	al = bl
K:
	bs = bm + 1
	if bs < al {
		ak = ak + 24
		bl = al
		bm = bs
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto d
m:
	Fn12881(m, l0, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	e = 0
	goto c
L:
	ac = 0
	Fn12864(m, l0, 6, ac, ac, ac)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	e = -1
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = 0
	goto d
o:
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = 0
	goto d
M:
	ab = 0
	Fn12864(m, l0, 7, ab, ab, ab)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto l
B:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bd != 0 {
		b = bd
		goto u
	}
	goto M
A:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bb == 0 {
		c = d
		goto b
	}
	aa = bb
N:
	cz = Fn12902(m, l0, aa)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto O
	}
	e = -1
	goto c
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a9 == 0 {
		c = d
		goto b
	}
	Z = a9
P:
	cx = Fn12902(m, l0, Z)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx != 0 {
		goto Q
	}
	e = -1
	goto c
C:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Y = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	if Y == 0 {
		c = d
		goto b
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cq == 0 {
		c = d
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a8 | 1
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cs = Fn12902(m, l0, cr)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a8
	if cs != 0 {
		goto R
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if 0 < cw {
		goto m
	}
	c = d
	goto b
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a5 == 0 {
		goto g
	}
	X = a5
S:
	a6 = Fn12902(m, l0, X)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if a6 != 0 {
		c = a6
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(X)+32))
	if a7 != 0 {
		X = a7
		goto S
	}
	goto g
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ca = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	aT = Fn12622(m, aS)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aT == 0 {
		goto T
	}
	u = aT
U:
	f = u
i:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch cd {
	case 0:
		goto V
	default:
	case 9, 10, 13, 32:
		goto W
	}
	f = f + 1
	goto i
E:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s | 1
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aF == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	P = aF
X:
	Q = Fn12902(m, l0, P)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if Q == 0 {
		goto p
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b1)+20)) = bZ
	aG = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if aG != 0 {
		P = aG
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	if s&1 != 0 {
		c = Q
		goto b
	}
	Fn12867(m, l0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = Q
	goto c
x:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bT = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = Fn12903(m, l0, bT, b, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if aB != 0 {
		c = aB
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	N = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if N == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if O == 0 {
		goto n
	}
	bW = Fn27955(m, N)
	a = m.M
	aC = bW + N
	if O != aC {
		goto Y
	}
Z:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aE
	e = aE
	goto c
y:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	i = *(*int32)(unsafe.Add(a, uint32(by)+20))
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i == C {
		goto aa
	}
	if i == 0 {
		goto ab
	}
	if C == 0 {
		goto ac
	}
	D = i
	E = C
ad:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ao != bz {
		goto ae
	}
	ap = 1
	if ao != 0 {
		D = D + ap
		E = E + ap
		goto ad
	}
	j = 1
e:
	if j != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto af
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = Fn12839(m, l0, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	h = Fn12839(m, l0, i)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if g == 0 {
		goto q
	}
	if h == 0 {
		goto q
	}
	if g == h {
		goto ag
	}
	if g == 0 {
		goto ah
	}
	if h == 0 {
		goto ai
	}
	H = g
	I = h
aj:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if at != bM {
		goto ak
	}
	au = 1
	if at != 0 {
		H = H + au
		I = I + au
		goto aj
	}
	k = 1
f:
	av = base.B2i32(k != 0)
al:
	bN = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[bN].(func(*base.Module, int32))(m, g)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aw = av
am:
	if h != 0 {
		goto an
	}
ao:
	if aw != 0 {
		goto j
	}
	e = -1
	goto c
v:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	A = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	if A == 0 {
		c = d
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if am == 0 {
		c = d
		goto b
	}
	B = A + 1
	an = am
ap:
	switch an & 255 {
	case 0:
		c = d
		goto b
	default:
		goto l
	case 9, 10, 13, 32:
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	B = B + 1
	an = bx
	goto ap
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	K = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if K == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if L == 0 {
		goto o
	}
	bR = Fn27955(m, K)
	a = m.M
	ax = bR + K
	if L != ax {
		goto aq
	}
ar:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = az
	e = az
	goto c
aa:
	j = 1
	goto e
ab:
	j = 0
	goto e
ac:
	j = 0
	goto e
ae:
	j = 0
	goto e
as:
	if ar != 1 {
		c = -1
		goto b
	}
	goto j
af:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F == 0 {
		G = p
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if aq == 0 {
		G = p
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, bA, p, bB, bC, bD, i, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if 0 <= ar {
		goto as
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = bH
r:
	as = 0
	Fn12864(m, l0, 5, G, as, as)
	a = m.M
	bI = m.ExcPending
	if bI == 0 {
		e = -1
		goto c
	}
a:
	return 0
q:
	J = 0
	if g == J {
		aw = J
		goto am
	}
	av = J
	goto al
ag:
	k = 1
	goto f
ah:
	k = 0
	goto f
ai:
	k = 0
	goto f
ak:
	k = 0
	goto f
an:
	bP = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[bP].(func(*base.Module, int32))(m, h)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ao
at:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = q
	goto d
aq:
	q = ax
au:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bS != 0 {
		goto at
	}
	ay = q + 1
	if ay != L {
		q = ay
		goto au
	}
	goto ar
av:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = r
	goto d
Y:
	r = aC
aw:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bX != 0 {
		goto av
	}
	aD = r + 1
	if aD != O {
		r = aD
		goto aw
	}
	goto Z
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aH <= 0 {
		goto d
	}
	R = 20
	aI = aH
	aJ = 0
ax:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = b3 + R
	aK = t - 16
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if b4&1 != 0 {
		goto ay
	}
	S = aI
az:
	aP = aJ + 1
	if aP < S {
		R = R + 24
		aI = S
		aJ = aP
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto d
ay:
	aL = t - 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if aN != 0 {
		goto aC
	}
aD:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = aO
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	S = b9
	goto az
aA:
	b5 = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[b5].(func(*base.Module, int32))(m, aM)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto aB
aC:
	b7 = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[b7].(func(*base.Module, int32))(m, aN)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto aD
T:
	aU = Fn12622(m, 9355702)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if aU == 0 {
		goto L
	}
	u = aU
	goto U
V:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(aW)+24)) = f
	w = u
aE:
	aX = w + 1
	if f == w {
		goto aF
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if cg&255 == 0 {
		w = aX
		goto aE
	}
aF:
	aY = aX - 1
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = aY
	if aQ != 0 {
		goto aG
	}
	W = aY
	a3 = f
aH:
	if a3 == W {
		goto aI
	}
	Fn12864(m, l0, 8, W, 0, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	x = -1
k:
	cm = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[cm].(func(*base.Module, int32))(m, u)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(a4)+24)) = ca
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = aS
	e = x
	goto c
W:
	T = f
aJ:
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ce)
	v = T + 1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aV = cf - 9
	if 23 < uint32(aV) {
		f = v
		goto i
	}
	if int32(1)<<(uint(aV)%32)&8388627 != 0 {
		T = v
		goto aJ
	}
	f = v
	goto i
aG:
	U = aQ
aK:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ch = *(*int32)(unsafe.Add(a, uint32(V)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if ch == ci {
		goto aL
	}
aM:
	aZ = Fn12902(m, l0, U)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if aZ != 0 {
		x = aZ
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if a0 != 0 {
		U = a0
		goto aK
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if a2 == 0 {
		goto aN
	}
	ck = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	W = a2
	a3 = ck
	goto aH
aL:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = 0
	goto aM
aN:
	x = 0
	goto k
aI:
	x = 0
	goto k
R:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(cu)+20)) = Y
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cv <= 0 {
		c = d
		goto b
	}
	goto m
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if ba != 0 {
		Z = ba
		goto P
	}
	c = d
	goto b
O:
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if bc != 0 {
		aa = bc
		goto N
	}
	c = d
	goto b
G:
	ai = bh
aO:
	cG = Fn12902(m, l0, ai)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto aP
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(cI)+20)) = o
	goto h
aQ:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aj = cJ
	goto H
aP:
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	if bi != 0 {
		ai = bi
		goto aO
	}
	goto aQ
J:
	bo = z - 4
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp != 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if bq != 0 {
		goto aT
	}
s:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = br
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	al = cQ
	goto K
aR:
	cM = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[cM].(func(*base.Module, int32))(m, bp)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto aS
aT:
	cO = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[cO].(func(*base.Module, int32))(m, bq)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn12903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, y, d, f, b, i, n, z, A, B, C, D, E, F, G, H int32
	var j, I, o, J, p, q, K, L, N, O, P, r, g, Q, s, R int32
	var S, T, U, V, W, X, t, h, u, v, k, Y, Z, aa, e, w int32
	var x, ab, ac, c int32
	var ad int64
	l = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	f = -1
	if l2 == l {
		c = f
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if b == 0 {
		c = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = 0
	Fn12864(m, l0, 2, I, o, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		c = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q == 0 {
		c = f
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[q].(func(*base.Module, int32, int32))(m, K, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = f
b:
	m.G0 = d + 16
	return c
h:
	switch j - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn12864(m, l0, 3, O, l1, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = f
c:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		c = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x == 0 {
		c = e
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[x].(func(*base.Module, int32, int32))(m, ab, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = e
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if n == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z != 6 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, A, B, l1, d+12, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = C
k:
	if 0 <= j {
		goto h
	}
	goto g
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	G = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, E, F, l1, 0, l3)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		j = G
		goto k
	}
a:
	return 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if r == 0 {
		goto e
	}
	g = r
l:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q != 6 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if s != 0 {
		goto m
	}
	h = 0
n:
	if h == 0 {
		goto o
	}
p:
	if h != 0 {
		e = h
		goto c
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if v == 0 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ad = *(*int64)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = l1
	Y = Fn12902(m, l0, v)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int64)(unsafe.Add(a, uint32(aa)+20)) = ad
	e = Y
	goto c
j:
	Fn12864(m, l0, 4, l1, 0, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = 2
	goto c
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, R, S, T, U, l1, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto r
	}
	t = 0
s:
	h = t
	goto n
r:
	t = -1
	goto s
o:
	u = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if u != 0 {
		g = u
		goto l
	}
	goto p
q:
	e = 0
	goto c
}
func Fn13080(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn12927(m, b, 8395411, 9253826)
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
	Fn12202(m, ah, ah, ah, 16, ah)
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
	Fn12202(m, e8, e9, fa, 17, b1)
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
	Fn12202(m, e0, e1, e2, 17, 0)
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
	dJ = Fn12971(m, c+12, bz)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bA = 0
	Fn12929(m, b, 1877, by, bz, 8812819, dI, dJ, bA, bA)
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
	Fn12929(m, b, 1877, J, dT, 8921511, J, J, J, J)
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
	Fn12927(m, b, 8395411, 8650692)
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
	Fn12202(m, d4, d5, d6, 17, 0)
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
	ec = Fn12971(m, c+12, bK)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bL = 0
	Fn12929(m, b, 1877, bJ, bK, 8618751, eb, ec, bL, bL)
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
	Fn12202(m, ad, ad, ad, 17, ad)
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
	Fn12202(m, eF, eG, eH, 17, 0)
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
	Fn12202(m, ae, ae, ae, 17, ae)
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
	Fn13094(m, bS)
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
	eU = Fn12971(m, c+12, n)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	aD = 0
	Fn12929(m, b, 1877, bY, n, 8851253, eU, aD, aD, aD)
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
	fg = Fn13081(m, b, c+12, ff, A, 1)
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
	fl = Fn27948(m, cn, B)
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
	cr = Fn13059(m, fx, fz)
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
	fC = Fn13081(m, b, c+12, fB, A, aQ)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = Fn12971(m, c+8, n)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	ct = 0
	Fn12929(m, b, 1877, aQ, n, 8566470, fC, fE, ct, ct)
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
	aV = Fn12158(m, gd, gc, -1)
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
	Fn12202(m, aj, aj, aj, 17, aj)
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
	g6 = Fn13081(m, b, c+12, g5, A, 1)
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
	hg = Fn27948(m, db, r)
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
	hm = Fn12227(m, hl, r, D)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	if 0 <= hm {
		W = r
		goto s
	}
	Fn12989(m, b)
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
	Fn12202(m, f3, f4, f5, 17, 0)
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
	Fn12202(m, fX, fY, fZ, 17, 0)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	aU = -1
	goto J
E:
	am = 0
	Fn12202(m, am, am, am, 16, am)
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
	Fn12202(m, gE, gF, gG, 17, 0)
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
	cC = Fn12158(m, gf, cB, -1)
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
	Fn12202(m, al, al, al, 16, al)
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
	Fn12202(m, gy, gz, gA, 17, 0)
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
	Fn12202(m, an, an, an, 16, an)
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
	g3 = Fn12218(m, 4)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = g3
	goto bg
bh:
	Fn12989(m, b)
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
	Fn12927(m, x, 8395411, 8443031)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn16415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, ep, t, eq, h, er, d, es, et, p, eu, K, ev, ew, ex, bO int32
	var ey, L, aG, aH, aI, ez, bP, eA, aJ, V, bQ, bR, bS, aK, bT, bU int32
	var aL, aM, bV, bW, aN, aO, bX, aP, aQ, bY, aR, aS, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, eB, aT, b7, b8, aU, b9, aV, aW, ca, aX, aY, cb int32
	var aZ, a0, cc, cd, a1, b, c, eC, eD, eE, ce, eF, eG, eH, cf, eI int32
	var eJ, eK, D, a2, eL, j, cg, ch, W, X, eM, eN, E, F, n, a3 int32
	var ci, a4, cj, N, O, ck, cl, a5, cm, cn, a6, co, cp, cq, cr, cs int32
	var Y, eO, ct, a7, cu, a8, cv, a9, cw, cx, cy, cz, cA, Z, cB, eP int32
	var aa, cC, cD, ba, bb, ab, cE, cF, eQ, ac, cG, cH, eR, ad, cI, cJ int32
	var cK, cL, P, cM, eS, ae, cN, bc, bd, af, cO, cP, eT, ag, cQ, cR int32
	var eU, ah, cS, cT, cU, A, cV, eV, eW, cW, eX, cX, eY, eZ, e0, e1 int32
	var e2, be, bf, e3, e4, e5, cY, e6, e7, e8, e9, bg, cZ, fa, fb, fc int32
	var fd, fe, ff, fg, fh, fi, fj, u, fk, fl, fm, c0, fn, ai, fo, fp int32
	var c1, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, c2, bh int32
	var fD, o, v, fE, fF, fG, c3, fH, aj, fI, fJ, bi, fK, fL, fM, fN int32
	var c4, fO, fP, bj, fQ, c5, fR, fS, bk, fT, q, fU, fV, fW, c6, fX int32
	var fY, fZ, f0, f1, c7, f2, r, f3, f4, f5, bl, f6, f7, f8, f9, ga int32
	var c8, gb, bm, gc, gd, ge, gf, bn, gg, gh, gi, gj, gk, c9, gl, gm int32
	var gn, gp, gq, bo, gr, bp, da, w, x, y, gs, gt, gu, k, db, gv int32
	var l, gw, gx, dc, gy, ak, gz, gA, gB, dd, gC, gD, gE, gF, gG, bq int32
	var de, df, dg, dh, al, di, dj, gH, gI, dk, am, dl, dm, dn, an, gJ int32
	var gK, ao, br, do, dp, ap, dq, dr, ds, dt, du, aq, dv, dw, dx, bs int32
	var Q, dy, ar, bt, dz, G, gL, gM, gN, as, gO, gP, dA, gQ, at, gR int32
	var bu, au, gS, gT, gU, gV, dB, gW, gX, i, av, gY, gZ, dC, g0, s int32
	var g1, dD, dE, aw, dF, bv, dG, dH, dI, g2, dJ, bw, dK, bx, dL, dM int32
	var by, g3, dN, bz, dO, g4, dP, dQ, g5, dR, g6, ax, bA, dS, dT, ay int32
	var dU, dV, dW, R, dX, dY, az, dZ, bB, d0, S, g7, d1, B, z, H int32
	var bC, T, d2, d3, d4, g8, d5, g9, ha, d6, d7, hb, hc, hd, d8, d9 int32
	var bD, he, hf, hg, ea, I, bE, aA, bF, eb, hh, hi, bG, ec, hj, aB int32
	var ed, hk, hl, hm, ee, hn, ho, ef, U, J, hp, hq, eg, hr, hs, e int32
	var f, g, eh, ht, ei, bH, hu, aC, ej, aD, bI, bJ, ek, el, hv, hw int32
	var bK, bL, bM, em, hx, hy, bN, hz, hA, en, eo, hB, hC int32
	var aE, hD, hE, aF, hF, hG int64
	C = 0
	ep = m.G0
	t = ep - 32
	m.G0 = t
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(t))) = aE
	eq = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	h = -1
	er = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d = Fn14312(m, er)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if d == 0 {
		e = C
		f = h
		g = C
		goto b
	}
	Fn14317(m, d)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	p = Fn14319(m, d)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	K = Fn14319(m, d)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if K == 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aI = aH - 1
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if ez&4 != 0 {
		goto w
	}
	if aH == 0 {
		goto x
	}
	eB = *(*int32)(unsafe.Add(a, uint32(L)))
	aT = *(*int32)(unsafe.Add(a, uint32(eB+aI<<2)))
	b7 = 0
	b8 = 16
	aU = int32(uint32(aT) >> (uint(b8) % 32))
	if aU != 0 {
		goto y
	}
	b9 = b7
z:
	if aU != 0 {
		goto A
	}
	aV = aT
B:
	aW = int32(uint32(aV) >> 8)
	if aW != 0 {
		goto C
	}
	ca = 0
D:
	if aW != 0 {
		goto E
	}
	aX = aV
F:
	aY = int32(uint32(aX) >> 4)
	if aY != 0 {
		goto G
	}
	cb = 0
H:
	if aY != 0 {
		goto I
	}
	aZ = aX
J:
	a0 = int32(uint32(aZ) >> 2)
	if a0 != 0 {
		goto K
	}
	cc = 0
L:
	if a0 != 0 {
		goto M
	}
	cd = aZ
N:
	a1 = aI<<5 | base.B2i32(aT != b7) | b9 | ca | cb | cc + base.B2i32(1 < uint32(cd))
i:
	b = base.I32_div_s(a1+7, int32(8))
	c = Fn15838(m, b, 8980819, 553)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if c == 0 {
		goto O
	}
	if b < l0 {
		goto P
	}
	if l0 <= 0 {
		goto Q
	}
	eJ = Fn14349(m, l1, l0, p)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ == 0 {
		e = b
		f = h
		g = c
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	a2 = 0
	eL = m.G0
	j = eL - 16
	if D != 0 {
		goto R
	}
	cg = a2
S:
	if cg == 0 {
		goto T
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if eM&4 == 0 {
		goto U
	}
V:
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E < F {
		goto W
	}
	n = F
X:
	if n <= 0 {
		Z = a2
		goto Y
	}
	a3 = X
	ci = a2
	a4 = W
	cj = n
Z:
	N = *(*int32)(unsafe.Add(a, uint32(a3)))
	O = *(*int32)(unsafe.Add(a, uint32(a4)))
	ck = N ^ O
	cl = 31
	a5 = (N - O ^ O | ck ^ N) >> (uint(cl) % 32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a5
	cm = -1
	cn = a5 ^ cm
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cn
	a6 = (O ^ (N ^ (O - N) | ck)) >> (uint(cl) % 32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a6
	co = a6 ^ cm
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = co
	cp = 1
	cq = co&(a5|ci&cn) | a6&cp
	cr = 4
	cs = cj - cp
	if cs != 0 {
		a3 = a3 + cr
		ci = cq
		a4 = a4 + cr
		cj = cs
		goto Z
	}
	Z = cq
Y:
	if E <= F {
		P = Z
		goto j
	}
	cB = E - n
	if cB&1 != 0 {
		goto aa
	}
	ba = Z
	bb = n
ab:
	if cB == 1 {
		P = ba
		goto j
	}
	ab = X + bb<<2
	cE = E - bb
	cF = ba
ac:
	eQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eQ != 0 {
		goto ad
	}
	ac = -1
ae:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ac
	cG = -1
	cH = ac ^ cG
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cH
	eR = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if eR != 0 {
		goto af
	}
	ad = cG
ag:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	cI = ad ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cI
	cJ = 1
	cK = cI&cJ | ad&(cH&cJ|cF&ac)
	cL = cE - 2
	if cL != 0 {
		ab = ab + 8
		cE = cL
		cF = cK
		goto ac
	}
	P = cK
j:
	if F <= E {
		A = P
		goto d
	}
	cM = F - n
	if cM&1 != 0 {
		goto ah
	}
	bc = P
	bd = n
ai:
	if cM == 1 {
		A = bc
		goto d
	}
	af = W + bd<<2
	cO = F - bd
	cP = bc
aj:
	eT = *(*int32)(unsafe.Add(a, uint32(af)))
	if eT != 0 {
		goto ak
	}
	ag = -1
al:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ag
	cQ = -1
	cR = ag ^ cQ
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cR
	eU = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if eU != 0 {
		goto am
	}
	ah = cQ
an:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ah
	cS = ah ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cS
	cT = cS | ah&(cR|cP&ag)
	cU = cO - 2
	if cU != 0 {
		af = af + 8
		cO = cU
		cP = cT
		goto aj
	}
	A = cT
d:
	cV = A
ao:
	if 0 <= cV {
		goto ap
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if cX&2 != 0 {
		goto aq
	}
	be = cX
ar:
	if be&128 != 0 {
		goto as
	}
	bf = Fn16413(m, l3, d)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if bf == 0 {
		goto at
	}
	e7 = Fn16368(m, p, bf, d)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 == 0 {
		e = b
		f = h
		g = c
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	bg = bf
	cZ = e9
au:
	if cZ&32 != 0 {
		goto k
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fa == 1 {
		goto k
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if fb == 0 {
		goto e
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if fc == 0 {
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if fd == 0 {
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if fe == 0 {
		goto e
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if ff == 0 {
		goto e
	}
k:
	fg = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+20))
	fi = m.T0[fh].(func(*base.Module, int32, int32, int32, int32) int32)(m, K, p, l3, d)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi != 0 {
		goto l
	}
	e = b
	f = h
	g = c
b:
	if d != 0 {
		goto av
	}
m:
	Fn14316(m, d)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	Fn15843(m, g, e, 8980819, 698)
	a = m.M
	hC = m.ExcPending
	if hC == 0 {
		m.G0 = t + 32
		return f
	}
a:
	return 0
v:
	Fn14959(m)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	Fn14960(m, 8980819, 549, 8452296)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bO = 0
	Fn14961(m, 4, 524291, bO, bO)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	e = C
	f = h
	g = C
	goto b
w:
	bP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if 0 < bP {
		goto aw
	}
	b5 = aG
ax:
	if aH != 0 {
		goto ay
	}
	b6 = 0
az:
	a1 = b6
	goto i
aw:
	eA = *(*int32)(unsafe.Add(a, uint32(L)))
	aJ = eA
	V = aI
	bQ = aG
	bR = bP
	bS = aG
aA:
	if V != 0 {
		goto aB
	}
	aK = -1
aC:
	bT = 0
	bU = 16
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aM = int32(uint32(aL) >> (uint(bU) % 32))
	if aM != 0 {
		goto aD
	}
	bV = bT
aE:
	bW = 0
	if aM != 0 {
		goto aF
	}
	aN = aL
aG:
	aO = int32(uint32(aN) >> 8)
	if aO != 0 {
		goto aH
	}
	bX = bW
aI:
	if aO != 0 {
		goto aJ
	}
	aP = aN
aK:
	aQ = int32(uint32(aP) >> 4)
	if aQ != 0 {
		goto aL
	}
	bY = 0
aM:
	if aQ != 0 {
		goto aN
	}
	aR = aP
aO:
	aS = int32(uint32(aR) >> 2)
	if aS != 0 {
		goto aP
	}
	bZ = 0
aQ:
	if aS != 0 {
		goto aR
	}
	b0 = aR
aS:
	if V != 0 {
		goto aT
	}
	b1 = bV | base.B2i32(aL != bW) | bX | bY | bZ + base.B2i32(1 < uint32(b0))
aU:
	b2 = (aK^-1)&32 + bQ + b1
	b3 = 1
	b4 = bR - b3
	if b4 != 0 {
		aJ = aJ + 4
		V = V - b3
		bQ = b2
		bR = b4
		bS = aK
		goto aA
	}
	b5 = b2
	goto ax
aB:
	aK = bS
	goto aC
aD:
	bV = bU
	goto aE
aF:
	aN = aM
	goto aG
aH:
	bX = 8
	goto aI
aJ:
	aP = aO
	goto aK
aL:
	bY = 4
	goto aM
aN:
	aR = aQ
	goto aO
aP:
	bZ = 2
	goto aQ
aR:
	b0 = aS
	goto aS
aT:
	b1 = bT
	goto aU
ay:
	b6 = b5
	goto az
x:
	a1 = 0
	goto i
y:
	b9 = b8
	goto z
A:
	aV = aU
	goto B
C:
	ca = 8
	goto D
E:
	aX = aW
	goto F
G:
	cb = 4
	goto H
I:
	aZ = aY
	goto J
K:
	cc = 2
	goto L
M:
	cd = a0
	goto N
O:
	e = b
	f = h
	g = 0
	goto b
P:
	Fn14959(m)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	Fn14960(m, 8980819, 562, 8452296)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	ce = 0
	Fn14961(m, 4, 108, ce, ce)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	e = b
	f = h
	g = c
	goto b
Q:
	Fn14959(m)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn14960(m, 8980819, 567, 8452296)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	cf = 0
	Fn14961(m, 4, 111, cf, cf)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	e = b
	f = h
	g = c
	goto b
R:
	cg = p
	goto S
T:
	ch = 0
	cV = base.B2i32(D == ch) - base.B2i32(p == ch)
	goto ao
aV:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ct = Y - eO
	if ct != 0 {
		A = ct
		goto d
	}
	a7 = 0
	if Y <= a7 {
		A = a7
		goto d
	}
	cu = Y<<2 - 4
	a8 = cu + W
	cv = Y + 1
	a9 = X + cu
aW:
	cw = *(*int32)(unsafe.Add(a, uint32(a9)))
	cx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cw == cx {
		goto aX
	}
	if uint32(cx) < uint32(cw) {
		goto aY
	}
	cA = -1
aZ:
	A = cA
	goto d
U:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if eN&4 == 0 {
		goto aV
	}
	goto V
W:
	n = E
	goto X
aX:
	cy = 4
	cz = cv - 1
	if 2 <= cz {
		a8 = a8 - cy
		cv = cz
		a9 = a9 - cy
		goto aW
	}
	A = a7
	goto d
aY:
	cA = 1
	goto aZ
aa:
	eP = *(*int32)(unsafe.Add(a, uint32(X+n<<2)))
	if eP != 0 {
		goto a0
	}
	aa = -1
a1:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aa
	cC = aa ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cC
	cD = 1
	ba = cC&cD | aa&Z
	bb = n + cD
	goto ab
a0:
	aa = 0
	goto a1
ad:
	ac = 0
	goto ae
af:
	ad = 0
	goto ag
ah:
	eS = *(*int32)(unsafe.Add(a, uint32(W+n<<2)))
	if eS != 0 {
		goto a2
	}
	ae = -1
a3:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ae
	cN = ae ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cN
	bc = cN | ae&P
	bd = n + 1
	goto ai
a2:
	ae = 0
	goto a3
ak:
	ag = 0
	goto al
am:
	ah = 0
	goto an
ap:
	Fn14959(m)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	Fn14960(m, 8980819, 606, 8452296)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cW = 0
	Fn14961(m, 4, 132, cW, cW)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	e = b
	f = h
	g = c
	goto b
aq:
	eY = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	eZ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	e0 = Fn14408(m, l3+92, eY, eZ, d)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 == 0 {
		e = b
		f = h
		g = c
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	be = e2
	goto ar
l:
	if bg != 0 {
		goto a4
	}
a5:
	if int32(uint32(eq&32)>>5) != 0 {
		goto a6
	}
	c2 = l4
a7:
	if l4 == 1 {
		goto a8
	}
	bh = l4
a9:
	if bh == 1 {
		goto ba
	}
bb:
	if b < 0 {
		goto bc
	}
	gu = Fn14352(m, K, c, b, 0, 1)
	a = m.M
	k = gu
bd:
	if k < 0 {
		e = b
		f = h
		g = c
		goto b
	}
	switch bh - 1 {
	case 0:
		goto be
	default:
	case 2:
		goto bf
	case 3:
		goto bg
	case 7:
		goto bh
	}
	Fn14959(m)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	Fn14960(m, 8980819, 682, 8452296)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	dB = 0
	Fn14961(m, 4, 118, dB, dB)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	e = b
	f = h
	g = c
	goto b
e:
	u = Fn14340(m)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if u == 0 {
		goto bi
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if ai == 0 {
		goto bj
	}
	hD = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(u))) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = hE
	fs = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = fs&-4 | (ft&1 | 4) | 2
	fu = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	fw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+24))
	fy = m.T0[fx].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, K, p, u, fu, d, fv)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	Fn14339(m, u)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if fy == 0 {
		e = b
		f = h
		g = c
		goto b
	}
	goto l
as:
	bg = C
	cZ = be
	goto au
at:
	Fn14959(m)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	Fn14960(m, 8980819, 618, 8452296)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cY = 0
	Fn14961(m, 4, 786691, cY, cY)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e = b
	f = h
	g = c
	goto b
bi:
	Fn14959(m)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	Fn14960(m, 8980819, 633, 8452296)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	c0 = 0
	Fn14961(m, 4, 524291, c0, c0)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	e = b
	f = h
	g = c
	goto b
bj:
	Fn14959(m)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	Fn14960(m, 8980819, 637, 8452296)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	c1 = 0
	Fn14961(m, 4, 179, c1, c1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	Fn14339(m, u)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	e = b
	f = h
	g = c
	goto b
a4:
	fB = Fn16414(m, bg, K, d)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fB == 0 {
		e = b
		f = h
		g = c
		goto b
	}
	goto a5
a6:
	c2 = 8
	goto a7
a8:
	bh = c2
	goto a9
ba:
	fD = m.G0
	o = fD - 48
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 32
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aF
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(o))) = aF
	v = Fn14340(m)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if v == 0 {
		goto bk
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if aj == 0 {
		goto bl
	}
	hF = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(v))) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = hG
	fL = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = fL&-4 | (fM&1 | 4) | 2
	if b < 0 {
		goto bm
	}
	fN = Fn14352(m, v, c, b, 0, 1)
	a = m.M
	c4 = fN
bn:
	if 0 <= c4 {
		goto bo
	}
	Fn14959(m)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	Fn14960(m, 8980819, 467, 8722611)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	bj = 0
	Fn14961(m, 4, 786691, bj, bj)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	c5 = bj
bp:
	Fn14339(m, v)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	bp = c5
n:
	da = 0
	w = bp
	x = da
	y = da
c:
	Fn15716(m, w)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	Fn15012(m, x)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	m.G0 = o + 48
	if y == 0 {
		e = b
		f = h
		g = c
		goto b
	}
	goto bb
bk:
	Fn14959(m)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	Fn14960(m, 8980819, 457, 8722611)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	c3 = 0
	Fn14961(m, 4, 524303, c3, c3)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	bp = 0
	goto n
bo:
	Fn14339(m, v)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	bk = 0
	fT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	q = Fn15034(m, fT, 9167585, bk)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	if q == 0 {
		goto bq
	}
	fY = Fn15032(m, c, b, o, 0, q)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if fY <= 0 {
		goto br
	}
	r = Fn15715(m)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if r == 0 {
		goto bs
	}
	f7 = Fn15711(m, r, o, 32, q)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if f7 <= 0 {
		goto bt
	}
	if b <= l0 {
		goto o
	}
	bm = b - l0
	if bm != 0 {
		goto bu
	}
bv:
	gc = Fn15712(m, r, c, bm)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if 0 < gc {
		goto o
	}
	Fn14959(m)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	Fn14960(m, 8980819, 505, 8722611)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	bn = 0
	Fn14961(m, 4, 786691, bn, bn)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	w = r
	x = q
	y = bn
	goto c
bl:
	Fn14959(m)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	Fn14960(m, 8980819, 461, 8722611)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	bi = 0
	Fn14961(m, 4, 179, bi, bi)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	c5 = bi
	goto bp
bm:
	c4 = -1
	goto bn
bq:
	Fn14959(m)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	Fn14960(m, 8980819, 482, 8722611)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	c6 = 0
	Fn14961(m, 4, 524557, c6, c6)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	bp = bk
	goto n
br:
	Fn14959(m)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	Fn14960(m, 8980819, 487, 8722611)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	c7 = 0
	Fn14961(m, 4, 786691, c7, c7)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	w = bk
	x = q
	y = 0
	goto c
bs:
	Fn14959(m)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	Fn14960(m, 8980819, 493, 8722611)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bl = 0
	Fn14961(m, 4, 524303, bl, bl)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	w = bl
	x = q
	y = 0
	goto c
bt:
	Fn14959(m)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	Fn14960(m, 8980819, 498, 8722611)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	c8 = 0
	Fn14961(m, 4, 786691, c8, c8)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	w = r
	x = q
	y = 0
	goto c
o:
	gh = Fn15712(m, r, l1, l0)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if gh <= 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 32
	gm = Fn15713(m, r, t, o+44)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if 0 < gm {
		w = r
		x = q
		y = 1
		goto c
	}
	Fn14959(m)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	Fn14960(m, 8980819, 516, 8722611)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	bo = 0
	Fn14961(m, 4, 786691, bo, bo)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	w = r
	x = q
	y = bo
	goto c
bu:
	base.MemoryFill(m, c, int32(0), bm)
	goto bv
bw:
	Fn14959(m)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	Fn14960(m, 8980819, 510, 8722611)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	c9 = 0
	Fn14961(m, 4, 786691, c9, c9)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	w = r
	x = q
	y = 0
	goto c
bc:
	k = -1
	goto bd
f:
	Fn14959(m)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	Fn14960(m, 8980819, 691, 8452296)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	eg = 0
	Fn14961(m, 4, 114, eg, eg)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	Fn14958(m, int32(uint32(J^-1)>>31))
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	e = b
	f = J
	g = c
	goto b
bh:
	gX = m.G0
	i = gX - 16
	m.G0 = i
	av = -1
	if b <= 0 {
		U = av
		goto g
	}
	if k <= 0 {
		U = av
		goto g
	}
	if base.B2i32(k <= b)&base.B2i32(10 < b) == 0 {
		goto bx
	}
	s = Fn15838(m, b, 8988772, 193)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if s == 0 {
		U = av
		goto g
	}
	dD = b + s
	dE = 0
	aw = k
	dF = k + c
	bv = dE
by:
	dG = 0
	dH = base.B2i32(aw != dG)
	dI = dF - dH
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if aw != 0 {
		goto bz
	}
	dJ = dG
bA:
	*(*uint8)(unsafe.Add(a, uint32(bv+dD-1))) = uint8(dJ)
	bw = bv - 2
	dK = bw + dD
	bx = aw - dH
	dL = 0
	dM = base.B2i32(bx != dL)
	by = dI - dM
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if bx != 0 {
		goto bB
	}
	dN = dL
bC:
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(dN)
	bz = bx - dM
	if bw != dE-b&2147483646 {
		aw = bz
		dF = by
		bv = bw
		goto by
	}
	if b&1 != 0 {
		goto bD
	}
bE:
	dQ = 2
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dR = 0
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	ax = dQ
	bA = dR
	dS = C
bF:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ax+s))))
	if dT != 0 {
		goto bG
	}
	ay = bA ^ -1
bH:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ay
	dU = -1
	dV = ay ^ dU
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dV
	dW = dV & dS
	R = dW | ax&ay
	if dT != 0 {
		goto bI
	}
	dX = dU
bJ:
	dY = ax + 1
	if b != dY {
		ax = dY
		bA = dX
		dS = R
		goto bF
	}
	az = b - 11
	dZ = 31
	bB = (az - b) & (10 - b) >> (uint(dZ) % 32)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bB ^ -1
	if (base.B2i32(g5 != dR)|base.B2i32(g6 != dQ))&1 != 0 {
		goto bK
	}
	d0 = (9 - R | dW) >> (uint(dZ) % 32)
bL:
	S = b + (R ^ -1)
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d1 = g7&b | az&bB
	if 13 <= uint32(b) {
		goto bM
	}
bN:
	if b-S^S|(S^b)^b < 0 {
		goto bO
	}
	I = d0
bP:
	if 0 < d1 {
		goto bQ
	}
bR:
	Fn15843(m, s, b, 8988772, 263)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	Fn14960(m, 8988772, 270, 9189601)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	ee = 0
	Fn14961(m, 4, 159, ee, ee)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	Fn14958(m, I&1)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	ef = I ^ -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ef
	U = ef | I&S
g:
	m.G0 = i + 16
	J = U
	goto f
bf:
	if k == 0 {
		J = k
		goto f
	}
	base.MemoryCopy(m, l2, c, k)
	J = k
	goto f
bg:
	au = 0
	gS = Fn16407(m, l2, b, c, k, b, au, au, au, au)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	J = gS
	goto f
be:
	db = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gv = m.G0
	l = gv - 272
	m.G0 = l
	if k <= 0 {
		goto p
	}
	if b <= 0 {
		goto p
	}
	if k == b {
		goto bS
	}
p:
	Fn14959(m)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	Fn14960(m, 8988772, 419, 9189565)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	dc = 0
	Fn14961(m, 4, 786691, dc, dc)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	bu = -1
q:
	m.G0 = l + 272
	J = bu
	goto f
bS:
	ak = Fn15838(m, b, 8988772, 424)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if ak == 0 {
		goto bT
	}
	gD = Fn16419(m, db, ak, b, 8848424, 7, t, b<<3&65528)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	if gD < 0 {
		goto r
	}
	gF = Fn16419(m, db, l, 256, 8737098, 6, t, 2048)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	if gF < 0 {
		goto r
	}
	bq = (b + 65526) & 65535
	de = int32(uint32(bq)>>1) | bq
	df = int32(uint32(de)>>2) | de
	dg = int32(uint32(df)>>4) | df
	dh = 0
	al = dh
	di = dh
bU:
	dj = al + l
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(dj+1))))
	dk = (gH<<8 | gI) & (int32(uint32(dg)>>8) | dg)
	if uint32(dk) < uint32(bq) {
		goto bV
	}
	am = 0
bW:
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = am
	dl = am ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = dl
	dm = dl&di | dk&am
	if uint32(al) < 254 {
		al = al + 2
		di = dm
		goto bU
	}
	dn = 2
	an = 0
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 3 <= b {
		goto bX
	}
	aq = an
bY:
	if (base.B2i32(gJ != an)|base.B2i32(gK != dn))&1 != 0 {
		goto bZ
	}
	dv = (9 - aq | aq) >> 31
b0:
	dw = 0
	dx = aq + 1
	bs = b - dx
	if dw <= b-bs^bs|(bs^b)^b {
		goto b1
	}
	Q = dw
b2:
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = Q
	dy = Q ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = dy
	ar = dy&(b-dm) | dx&Q
	if b <= ar {
		at = an
		goto h
	}
	bt = Q & 255
	dz = bt ^ -1
	G = 0
b3:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(G+(ar+ak)))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(G+(c+ar)))))
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = bt
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = dz
	gN = gL&dz | gM&bt
	*(*uint8)(unsafe.Add(a, uint32(G+l2))) = uint8(gN)
	as = G + 1
	if b <= G+(ar+1) {
		at = as
		goto h
	}
	if as < b {
		G = as
		goto b3
	}
	at = as
h:
	Fn15841(m, ak, 8988772, 521)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	bu = at
	goto q
bT:
	Fn14959(m)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	Fn14960(m, 8988772, 426, 9189565)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	dd = 0
	Fn14961(m, 4, 786688, dd, dd)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	bu = -1
	goto q
r:
	Fn14959(m)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	Fn14960(m, 8988772, 520, 9189565)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	dA = 0
	Fn14961(m, 4, 786691, dA, dA)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	at = -1
	goto h
bV:
	am = -1
	goto bW
bX:
	ao = dn
	br = 0
	do = an
b4:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(ao+c))))
	if dp != 0 {
		goto b5
	}
	ap = br ^ -1
b6:
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = ap
	dq = -1
	dr = ap ^ dq
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = dr
	ds = dr&do | ao&ap
	if dp != 0 {
		goto b7
	}
	dt = dq
b8:
	du = ao + 1
	if b != du {
		ao = du
		br = dt
		do = ds
		goto b4
	}
	aq = ds
	goto bY
b5:
	ap = 0
	goto b6
b7:
	dt = br
	goto b8
bZ:
	dv = 0
	goto b0
b1:
	Q = dv
	goto b2
bx:
	Fn14959(m)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	Fn14960(m, 8988772, 189, 9189601)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	dC = 0
	Fn14961(m, 4, 159, dC, dC)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	U = av
	goto g
bz:
	dJ = g2
	goto bA
bB:
	dN = g3
	goto bC
bD:
	dO = 0
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(by-base.B2i32(bz != dO)))))
	if bz != 0 {
		goto b9
	}
	dP = dO
ca:
	*(*uint8)(unsafe.Add(a, uint32(dK-1))) = uint8(dP)
	goto bE
b9:
	dP = g4
	goto ca
bG:
	ay = 0
	goto bH
bI:
	dX = bA
	goto bJ
bK:
	d0 = 0
	goto bL
bM:
	B = 1
cb:
	if b-B < 12 {
		goto s
	}
	if (R-10)&B != 0 {
		goto cc
	}
	z = 0
cd:
	H = z ^ -1
	bC = az - B
	if bC != 1 {
		goto ce
	}
	d9 = 11
cf:
	bD = d9 + s
	he = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(bD+B))))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	hg = he&H | z&hf
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(hg)
s:
	ea = B << 1
	if ea < az {
		B = ea
		goto cb
	}
	goto bN
cc:
	z = 255
	goto cd
ce:
	T = 0
cg:
	d2 = T + s
	d3 = 11
	d4 = d2 + d3
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	d5 = T + (s + B)
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+d3))))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	ha = g8&H | z&g9
	*(*uint8)(unsafe.Add(a, uint32(d4))) = uint8(ha)
	d6 = 12
	d7 = d2 + d6
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(d5+d6))))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	hd = hb&H | hc&z
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(hd)
	d8 = T + 2
	if bC&-2 != d8 {
		T = d8
		goto cg
	}
	if bC&1 == 0 {
		goto s
	}
	d9 = T + 13
	goto cf
bO:
	I = 0
	goto bP
bQ:
	bE = s + 11
	aA = l2
	bF = R - b + 1
	eb = d1
ch:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	bG = (S | bF) >> 31 & (I & 255)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bG
	ec = bG ^ -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ec
	hj = hh&ec | hi&bG
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(hj)
	aB = 1
	ed = eb - aB
	if ed != 0 {
		bE = bE + aB
		aA = aA + aB
		bF = bF + aB
		eb = ed
		goto ch
	}
	goto bR
av:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if eh != 0 {
		goto ci
	}
	ht = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ei = ht - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ei
	bH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	hu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(hu+ei<<2)))
	if uint32(bH) <= uint32(aC) {
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = bH - aC
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ej - aD
	bI = 1
	bJ = (ej - bI) & 15
	if aD&bI == 0 {
		bK = aD
		bL = bJ
		goto u
	}
	ek = 1
	el = aD - ek
	if bJ != 0 {
		bK = el
		bL = bJ - ek
		goto u
	}
	hv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hw
	bK = el
	bL = 15
u:
	if bH == aC+bI {
		goto t
	}
	bM = bL
	em = bK
cj:
	if bM == 0 {
		goto ck
	}
	bN = bM - 1
cl:
	if bN != 0 {
		goto cm
	}
	hz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hA
	en = 15
cn:
	eo = em - 2
	if eo != 0 {
		bM = en
		em = eo
		goto cj
	}
t:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aC
	goto m
ci:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = eh - 1
	goto m
ck:
	hx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hy
	bN = 15
	goto cl
cm:
	en = bN - 1
	goto cn
}
func Fn17715(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		w = 23642784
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
func Fn18982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, iv, iw, dK, dL, ix, iy, dM, dN, iz, c, iA, q, iB, p, o int32
	var r, iC, dO, N, iD, ai, dP, dQ, iE, iF, dR, iG, iH, bJ, bK, bL int32
	var iI, dS, iJ, bM, aB, dT, dU, dV, bN, dW, dX, bO, bP, dY, dZ, bQ int32
	var bR, d0, bS, bT, d1, bU, bV, d2, d3, d4, d5, d6, d7, d8, d9, iK int32
	var bW, ea, eb, bX, ec, bY, bZ, ed, b0, b1, ee, b2, b3, ef, eg, b4 int32
	var eh, ei, ej, iL, ek, iM, el, iN, em, iO, en, iP, eo, iQ, ep, iR int32
	var eq, iS, er, iT, es, iU, et, iV, eu, iW, ev, iX, ew, iY, ex, iZ int32
	var ey, i0, ez, i1, eA, i2, i3, eB, eC, i4, i5, i6, eD, i7, b, i8 int32
	var aC, i9, ja, jb, G, x, jc, jd, eE, je, jf, jg, eF, jh, ji, eG int32
	var jj, jk, aD, jl, R, jm, O, jn, jo, jp, eH, eI, jq, b5, jr, eJ int32
	var js, eK, b6, jt, eL, ju, jv, jw, jx, jy, jz, jA, eM, jB, jC, jD int32
	var eN, jE, eO, jF, jG, jH, jI, v, jJ, jK, jL, jM, jN, jO, jP, eP int32
	var jQ, eQ, b7, jR, aE, eR, aF, b8, b9, eS, eT, jS, jT, ca, cb, cc int32
	var eU, jU, jV, cd, jW, jX, eV, eW, ce, aj, ak, eX, eY, cf, aG, jY int32
	var al, eZ, e0, e1, jZ, j0, cg, ch, e2, e3, e4, e5, e6, aH, aI, e7 int32
	var j1, j2, H, j3, z, j4, e8, j5, e9, ci, j6, aJ, fa, aK, cj, ck int32
	var fb, fc, j7, j8, cl, cm, cn, fd, j9, ka, co, kb, kc, fe, ff, kd int32
	var ke, kf, kg, kh, ki, kj, kk, kl, km, kn, fg, fh, cp, aL, ko, am int32
	var fi, fj, fk, kp, kq, cq, cr, fl, fm, fn, fo, fp, aM, aN, fq, kr int32
	var fr, cs, ks, aO, fs, aP, ct, cu, ft, fu, kt, ku, cv, cw, cx, fv int32
	var kv, kw, cy, kx, ky, fw, fx, kz, kA, fy, kB, fz, kC, fA, cz, kD int32
	var aQ, fB, aR, cA, cB, fC, fD, kE, kF, cC, cD, cE, fE, kG, kH, cF int32
	var kI, kJ, fF, fG, cG, aS, cH, cI, kK, fH, kL, cJ, kM, kN, cK, kO int32
	var kP, kQ, cL, kR, kS, kT, fI, kU, kV, fJ, fK, cM, kW, kX, cN, kY int32
	var t, kZ, y, cO, l, k0, d, k1, k2, g, k3, k4, S, k5, P, k6 int32
	var A, k7, fL, T, an, fM, U, V, fN, cP, cQ, cR, cS, fO, fP, fQ int32
	var n, k8, k9, fR, la, fS, cT, lb, cU, lc, ld, fT, le, I, fU, cV int32
	var lf, cW, lg, J, fV, cX, lh, cY, li, fW, K, lj, aT, lk, fX, B int32
	var ll, cZ, lm, fY, ln, fZ, lo, f0, lp, lq, lr, ls, lt, lu, lv, lw int32
	var lx, aU, ly, lz, f1, w, f2, lA, lB, lC, f3, C, s, c0, f4, c1 int32
	var aV, lD, lE, lF, ao, c2, aW, u, lG, c3, c4, c5, c6, c7, f5, f6 int32
	var c8, lH, lI, W, ap, aX, f7, aq, c9, aY, lJ, lK, lL, aZ, da, ar int32
	var f8, f9, db, a0, lM, as, ga, gb, gc, lN, lO, dc, dd, gd, ge, gf int32
	var gg, gh, a1, a2, gi, a3, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY int32
	var lZ, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, gj int32
	var mh, gk, mi, gl, mj, mk, ml, mm, gm, mn, mo, a4, mp, mq, gn, mr int32
	var gp, a5, ms, a6, gq, de, mt, mu, mv, mw, mx, my, mz, mA, mB, mC int32
	var mD, gr, mE, mF, gs, mG, mH, df, dg, e, dh, gt, D, at, au, gu int32
	var gv, di, a7, mI, av, gw, gx, gy, mJ, mK, dj, dk, gz, gA, gB, gC int32
	var gD, a8, a9, mL, mM, X, ba, gE, gF, mN, gG, gH, gI, gJ, mO, dl int32
	var mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, gK, gL, aw, bb, mZ, m0 int32
	var m1, Y, m2, m3, m4, m5, m6, m7, m8, gM, m9, na, nb, nc, nd, ne int32
	var nf, Q, bc, gN, gO, ng, gP, gQ, gR, gS, nh, dm, ni, Z, bd, gT int32
	var gU, nj, gV, gW, gX, gY, nk, dn, nl, aa, be, gZ, g0, nm, g1, g2 int32
	var g3, g4, nn, do, ab, bf, g5, g6, no, g7, g8, g9, ha, np, dp, ac int32
	var bg, hb, hc, nq, hd, he, hf, hg, nr, dq, hh, hi, ax, bh, ns, nt int32
	var nu, ad, ae, bi, hj, hk, nv, hl, hm, hn, ho, nw, bj, nx, ny, nz int32
	var nA, af, bk, hp, hq, nB, hr, hs, ht, hu, nC, bl, nD, nE, nF, nG int32
	var hv, ag, bm, hw, hx, nH, hy, hz, hA, hB, nI, bn, nJ, nK, nL, nM int32
	var hC, h, f, i, j, k, nN, nO, nP, nQ, nR, dr, nS, hD, hE, nT int32
	var hF, ds, nU, bo, hG, bp, dt, du, hH, hI, nV, nW, dv, dw, dx, hJ int32
	var nX, nY, dy, nZ, n0, hK, hL, n1, n2, n3, dz, n4, E, dA, dB, n5 int32
	var n6, n7, n8, dC, dD, dE, n9, oa, bq, ob int32
	var oc, od, oe, of, hM, ah, dF, hN, ay, hO, az, hP, hQ, br, hR, hS int64
	var bs, hT, hU, bt, hV, hW, bu, hX, hY, bv, hZ, h0, bw, h1, h2, bx int64
	var h3, h4, by, h5, h6, bz, h7, h8, bA, h9, ia, bB, ib, ic, bC, id int64
	var ie, bD, ig, ih, bE, ii, ij, dG, ik, L, dH, aA, il, im, in, bF int64
	var dI, io, ip, iq, bG, ir, bH, is, it, bI, iu, dJ, og, oh, oi, oj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0
	_, _, _, _, _, _, _, _ = i1, i2, i3, ly, lT, l4, ny, og
	F = 0
	iv = m.G0
	m.G0 = iv - 32
	iw = m.G0
	if iw < F {
		goto ay
	}
	if l0 == 0 {
		bq = F
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dK == 4096 {
		goto y
	}
	if dK != 0 {
		bq = F
		goto k
	}
	dL = l0 + 24
	if dL == 0 {
		goto az
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	iy = *(*int32)(unsafe.Add(a, _consts[69]))
	oc = *(*int64)(unsafe.Add(a, uint32(dL)))
	od = *(*int64)(unsafe.Add(a, _consts[70]))
	oe = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	of = *(*int64)(unsafe.Add(a, _consts[71]))
	dM = base.B2i32(base.I64_extend_i32_u(ix^iy)|(oc^od|(oe^of)) == 0)
aA:
	if dM != 0 {
		goto y
	}
	dN = 0
	dC = dN
	dD = F
	dE = dN
z:
	Fn14377(m, dC)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	Fn16378(m, dE)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	bq = dD
k:
	ob = m.G0
	m.G0 = ob + 32
	return bq
ay:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	iz = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn16377(m, iz)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if c == 0 {
		bq = F
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	q = Fn14376(m)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	if q != 0 {
		goto aB
	}
aC:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	N = 0
	iD = m.G0
	ai = iD - 32
	m.G0 = ai
	dP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+56))
	if dQ != 0 {
		goto aD
	}
	dR = *(*int32)(unsafe.Add(a, uint32(dP)+52))
	if dR != 0 {
		goto aE
	}
	if p < 2048 {
		goto A
	}
	if o != 2 {
		goto A
	}
	if r != 0 {
		goto aF
	}
aG:
	eh = base.I32_rotl(p-2048, int32(23))
	if base.B2i32(uint32(eh) <= 26)&(int32(base.Ui32(int32(67115285))>>(uint(eh)%32))&1) == 0 {
		goto aH
	}
l:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = Fn15762(m, eB, 5)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if eC != 0 {
		goto aI
	}
	eD = 0
aJ:
	if eD == 0 {
		cJ = N
		goto B
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = Fn14312(m, i7)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	if b == 0 {
		cJ = N
		goto B
	}
	if r != 0 {
		G = r
		goto m
	}
	aC = Fn14340(m)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if aC == 0 {
		goto aK
	}
	ja = Fn14348(m, aC, 65537)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if ja != 0 {
		G = aC
		goto m
	}
	cH = N
	cI = aC
C:
	Fn14339(m, cI)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	fH = cH
aL:
	Fn14316(m, b)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	cJ = fH
B:
	E = cJ
e:
	m.G0 = ai + 32
	if E == 0 {
		dC = q
		dD = F
		dE = c
		goto z
	}
	dA = c + 48
	dB = l0 + 24
	n5 = *(*int32)(unsafe.Add(a, uint32(dB)+16))
	*(*int32)(unsafe.Add(a, uint32(dA)+16)) = n5
	oi = *(*int64)(unsafe.Add(a, uint32(dB)+8))
	*(*int64)(unsafe.Add(a, uint32(dA)+8)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(dB)))
	*(*int64)(unsafe.Add(a, uint32(dA))) = oj
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = n6 & -61441
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = n8 | n7
	dC = q
	dD = c
	dE = 0
	goto z
az:
	dM = 1
	goto aA
a:
	return 0
aB:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 13252
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	goto aC
aD:
	iE = m.T0[dQ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, p, o, r, q)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	E = iE
	goto e
aE:
	if o != 2 {
		E = 0
		goto e
	}
	iG = m.T0[dR].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, p, r, q)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	E = iG
	goto e
D:
	Fn14959(m)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	Fn14960(m, 8979780, 299, 8687054)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	dz = 0
	Fn14961(m, 4, 178, dz, dz)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	E = dz
	goto e
aM:
	t = Fn16444(m)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	if t != 0 {
		goto aN
	}
aO:
	if t == 0 {
		goto aP
	}
	y = -1
	cO = 1
	l = Fn16444(m)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if l != 0 {
		goto aQ
	}
aR:
	if l == 0 {
		goto E
	}
	d = Fn16444(m)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	if d != 0 {
		goto aS
	}
aT:
	if d == 0 {
		goto E
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = Fn14312(m, k2)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	if g == 0 {
		goto aU
	}
	Fn14317(m, g)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	S = Fn14319(m, g)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	P = Fn14319(m, g)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	A = Fn14319(m, g)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if A == 0 {
		h = y
		f = g
		i = t
		j = cO
		k = d
		goto b
	}
	fL = o & 3
	T = base.I32_div_u_s(p, o)
	an = p - T*o
	fM = 0
	if 4 <= uint32(o) {
		goto aV
	}
	cQ = fM
aW:
	cR = cQ
	cS = ai + cQ<<2
	fO = fL
aX:
	*(*int32)(unsafe.Add(a, uint32(cS))) = T + base.B2i32(cR < an)
	fP = 1
	fQ = fO - fP
	if fQ != 0 {
		cR = cR + fP
		cS = cS + 4
		fO = fQ
		goto aX
	}
aY:
	n = 1
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = k8 + n
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k9 == 0 {
		goto aZ
	}
a0:
	fS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if fS != 0 {
		cU = fS
		goto F
	}
	cT = Fn14341(m)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cT
	if cT != 0 {
		cU = cT
		goto F
	}
	h = y
	f = g
	i = t
	j = n
	k = d
b:
	Fn16448(m, i)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	Fn16448(m, l)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	Fn16448(m, k)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	if j != 0 {
		goto a1
	}
	hD = h
a2:
	if f != 0 {
		goto a3
	}
G:
	Fn14316(m, f)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	E = hD
	goto e
H:
	Fn14959(m)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	Fn14960(m, 8979780, 304, 8687054)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	cN = 0
	Fn14961(m, 4, 165, cN, cN)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	E = cN
	goto e
I:
	if p < 1024 {
		goto a4
	}
	if uint32(p) < 4096 {
		goto a5
	}
	if uint32(p) < 8192 {
		goto a6
	}
	fK = 5
a7:
	cM = fK
J:
	if o <= cM {
		goto aM
	}
	goto H
a8:
	kU = Fn14372(m, r)
	a = m.M
	if kU == 0 {
		goto a9
	}
	kV = Fn14358(m, r, 23344248)
	a = m.M
	fJ = base.B2i32(0 < kV)
ba:
	if fJ == 0 {
		goto D
	}
	if o < 2 {
		goto H
	}
	goto I
bb:
	kS = Fn14372(m, r)
	a = m.M
	if kS == 0 {
		goto bc
	}
	kT = Fn14358(m, r, 23344248)
	a = m.M
	fI = base.B2i32(0 < kT)
bd:
	if fI != 0 {
		goto I
	}
	goto D
A:
	if p <= 511 {
		goto be
	}
	if r != 0 {
		goto a8
	}
	Fn14959(m)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	Fn14960(m, 8979780, 294, 8687054)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	cL = 0
	Fn14961(m, 4, 101, cL, cL)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	E = cL
	goto e
aF:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bL = bK - 1
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if iI&4 != 0 {
		goto bf
	}
	if bK == 0 {
		goto bg
	}
	iK = *(*int32)(unsafe.Add(a, uint32(r)))
	bW = *(*int32)(unsafe.Add(a, uint32(iK+bL<<2)))
	ea = 0
	eb = 16
	bX = int32(uint32(bW) >> (uint(eb) % 32))
	if bX != 0 {
		goto bh
	}
	ec = ea
bi:
	if bX != 0 {
		goto bj
	}
	bY = bW
bk:
	bZ = int32(uint32(bY) >> 8)
	if bZ != 0 {
		goto bl
	}
	ed = 0
bm:
	if bZ != 0 {
		goto bn
	}
	b0 = bY
bo:
	b1 = int32(uint32(b0) >> 4)
	if b1 != 0 {
		goto bp
	}
	ee = 0
bq:
	if b1 != 0 {
		goto br
	}
	b2 = b0
bs:
	b3 = int32(uint32(b2) >> 2)
	if b3 != 0 {
		goto bt
	}
	ef = 0
bu:
	if b3 != 0 {
		goto bv
	}
	eg = b2
bw:
	b4 = bL<<5 | base.B2i32(bW != ea) | ec | ed | ee | ef + base.B2i32(1 < uint32(eg))
K:
	if b4 < 17 {
		goto bb
	}
	goto aG
bf:
	dS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 0 < dS {
		goto bx
	}
	d8 = bJ
by:
	if bK != 0 {
		goto bz
	}
	d9 = 0
bA:
	b4 = d9
	goto K
bx:
	iJ = *(*int32)(unsafe.Add(a, uint32(r)))
	bM = iJ
	aB = bL
	dT = bJ
	dU = dS
	dV = bJ
bB:
	if aB != 0 {
		goto bC
	}
	bN = -1
bD:
	dW = 0
	dX = 16
	bO = *(*int32)(unsafe.Add(a, uint32(bM)))
	bP = int32(uint32(bO) >> (uint(dX) % 32))
	if bP != 0 {
		goto bE
	}
	dY = dW
bF:
	dZ = 0
	if bP != 0 {
		goto bG
	}
	bQ = bO
bH:
	bR = int32(uint32(bQ) >> 8)
	if bR != 0 {
		goto bI
	}
	d0 = dZ
bJ:
	if bR != 0 {
		goto bK
	}
	bS = bQ
bL:
	bT = int32(uint32(bS) >> 4)
	if bT != 0 {
		goto bM
	}
	d1 = 0
bN:
	if bT != 0 {
		goto bO
	}
	bU = bS
bP:
	bV = int32(uint32(bU) >> 2)
	if bV != 0 {
		goto bQ
	}
	d2 = 0
bR:
	if bV != 0 {
		goto bS
	}
	d3 = bU
bT:
	if aB != 0 {
		goto bU
	}
	d4 = dY | base.B2i32(bO != dZ) | d0 | d1 | d2 + base.B2i32(1 < uint32(d3))
bV:
	d5 = (bN^-1)&32 + dT + d4
	d6 = 1
	d7 = dU - d6
	if d7 != 0 {
		bM = bM + 4
		aB = aB - d6
		dT = d5
		dU = d7
		dV = bN
		goto bB
	}
	d8 = d5
	goto by
bC:
	bN = dV
	goto bD
bE:
	dY = dX
	goto bF
bG:
	bQ = bP
	goto bH
bI:
	d0 = 8
	goto bJ
bK:
	bS = bR
	goto bL
bM:
	d1 = 4
	goto bN
bO:
	bU = bT
	goto bP
bQ:
	d2 = 2
	goto bR
bS:
	d3 = bV
	goto bT
bU:
	d4 = dW
	goto bV
bz:
	d9 = d8
	goto bA
bg:
	b4 = 0
	goto K
bh:
	ec = eb
	goto bi
bj:
	bY = bX
	goto bk
bl:
	ed = 8
	goto bm
bn:
	b0 = bZ
	goto bo
bp:
	ee = 4
	goto bq
br:
	b2 = b1
	goto bs
bt:
	ef = 2
	goto bu
bv:
	eg = b3
	goto bw
aH:
	if 687736 < p {
		goto l
	}
	if p < 8 {
		goto l
	}
	hM = base.I64_extend_i32_u(p) * 181704
	ah = hM
	ei = 0
bW:
	ej = ei + 262144
	dF = int64(uint64(ah) >> 1)
	if 1048575 < uint64(ah) {
		ah = dF
		ei = ej
		goto bW
	}
	iL = base.B2i32(741455 < uint64(ah))
	if 741455 < uint64(ah) {
		goto bX
	}
	ek = 0
bY:
	if 741455 < uint64(ah) {
		goto bZ
	}
	hN = 18
b0:
	ay = int64(uint64(dF*dF) >> (uint(hN) % 64))
	iM = base.B2i32(370727 < uint64(ay))
	if 370727 < uint64(ay) {
		goto b1
	}
	el = 0
b2:
	if 370727 < uint64(ay) {
		goto b3
	}
	hO = 18
b4:
	az = int64(uint64(ay*ay) >> (uint(hO) % 64))
	iN = base.B2i32(370727 < uint64(az))
	if 370727 < uint64(az) {
		goto b5
	}
	em = 0
b6:
	if 370727 < uint64(az) {
		goto b7
	}
	hP = 18
b8:
	hQ = int64(uint64(az*az) >> (uint(hP) % 64))
	br = hQ * hQ
	iO = base.B2i32(137438953471 < uint64(br))
	if 137438953471 < uint64(br) {
		goto b9
	}
	en = 0
ca:
	if 137438953471 < uint64(br) {
		goto cb
	}
	hR = 18
cc:
	hS = int64(uint64(br) >> (uint(hR) % 64))
	bs = hS * hS
	iP = base.B2i32(137438953471 < uint64(bs))
	if 137438953471 < uint64(bs) {
		goto cd
	}
	eo = 0
ce:
	if 137438953471 < uint64(bs) {
		goto cf
	}
	hT = 18
cg:
	hU = int64(uint64(bs) >> (uint(hT) % 64))
	bt = hU * hU
	iQ = base.B2i32(137438953471 < uint64(bt))
	if 137438953471 < uint64(bt) {
		goto ch
	}
	ep = 0
ci:
	if 137438953471 < uint64(bt) {
		goto cj
	}
	hV = 18
ck:
	hW = int64(uint64(bt) >> (uint(hV) % 64))
	bu = hW * hW
	iR = base.B2i32(137438953471 < uint64(bu))
	if 137438953471 < uint64(bu) {
		goto cl
	}
	eq = 0
cm:
	if 137438953471 < uint64(bu) {
		goto cn
	}
	hX = 18
co:
	hY = int64(uint64(bu) >> (uint(hX) % 64))
	bv = hY * hY
	iS = base.B2i32(137438953471 < uint64(bv))
	if 137438953471 < uint64(bv) {
		goto cp
	}
	er = 0
cq:
	if 137438953471 < uint64(bv) {
		goto cr
	}
	hZ = 18
cs:
	h0 = int64(uint64(bv) >> (uint(hZ) % 64))
	bw = h0 * h0
	iT = base.B2i32(137438953471 < uint64(bw))
	if 137438953471 < uint64(bw) {
		goto ct
	}
	es = 0
cu:
	if 137438953471 < uint64(bw) {
		goto cv
	}
	h1 = 18
cw:
	h2 = int64(uint64(bw) >> (uint(h1) % 64))
	bx = h2 * h2
	iU = base.B2i32(137438953471 < uint64(bx))
	if 137438953471 < uint64(bx) {
		goto cx
	}
	et = 0
cy:
	if 137438953471 < uint64(bx) {
		goto cz
	}
	h3 = 18
cA:
	h4 = int64(uint64(bx) >> (uint(h3) % 64))
	by = h4 * h4
	iV = base.B2i32(137438953471 < uint64(by))
	if 137438953471 < uint64(by) {
		goto cB
	}
	eu = 0
cC:
	if 137438953471 < uint64(by) {
		goto cD
	}
	h5 = 18
cE:
	h6 = int64(uint64(by) >> (uint(h5) % 64))
	bz = h6 * h6
	iW = base.B2i32(137438953471 < uint64(bz))
	if 137438953471 < uint64(bz) {
		goto cF
	}
	ev = 0
cG:
	if 137438953471 < uint64(bz) {
		goto cH
	}
	h7 = 18
cI:
	h8 = int64(uint64(bz) >> (uint(h7) % 64))
	bA = h8 * h8
	iX = base.B2i32(137438953471 < uint64(bA))
	if 137438953471 < uint64(bA) {
		goto cJ
	}
	ew = 0
cK:
	if 137438953471 < uint64(bA) {
		goto cL
	}
	h9 = 18
cM:
	ia = int64(uint64(bA) >> (uint(h9) % 64))
	bB = ia * ia
	iY = base.B2i32(137438953471 < uint64(bB))
	if 137438953471 < uint64(bB) {
		goto cN
	}
	ex = 0
cO:
	if 137438953471 < uint64(bB) {
		goto cP
	}
	ib = 18
cQ:
	ic = int64(uint64(bB) >> (uint(ib) % 64))
	bC = ic * ic
	iZ = base.B2i32(137438953471 < uint64(bC))
	if 137438953471 < uint64(bC) {
		goto cR
	}
	ey = 0
cS:
	if 137438953471 < uint64(bC) {
		goto cT
	}
	id = 18
cU:
	ie = int64(uint64(bC) >> (uint(id) % 64))
	bD = ie * ie
	i0 = base.B2i32(137438953471 < uint64(bD))
	if 137438953471 < uint64(bD) {
		goto cV
	}
	ez = 0
cW:
	if 137438953471 < uint64(bD) {
		goto cX
	}
	ig = 18
cY:
	ih = int64(uint64(bD) >> (uint(ig) % 64))
	bE = ih * ih
	i1 = base.B2i32(137438953471 < uint64(bE))
	if 137438953471 < uint64(bE) {
		goto cZ
	}
	eA = 0
c0:
	if 137438953471 < uint64(bE) {
		goto c1
	}
	ii = 18
c2:
	ij = int64(uint64(bE) >> (uint(ii) % 64))
	dG = 18
	ik = base.I64_div_u_s(base.I64_extend_i32_u(ej|(ek|el|em|en|eo|ep)+eq+er+es+et+eu+ev+ew+ex+ey+ez+eA+base.B2i32(137438953471 < uint64(ij*ij)))<<(uint(dG)%64), int64(378193))
	L = 63
	dH = 0
	aA = int64(uint64(int64(uint64(ik*hM)>>(uint(dG)%64))*ik) >> (uint(dG) % 64))
c3:
	il = 1
	im = dH << (uint(il) % 64)
	in = im | il
	bF = dH * in * 6
	i2 = base.B2i32(uint64(bF) < uint64(int64(uint64(aA)>>(uint(L)%64))))
	if uint64(bF) < uint64(int64(uint64(aA)>>(uint(L)%64))) {
		goto c4
	}
	dI = im
c5:
	io = 1
	ip = dI << (uint(io) % 64)
	iq = ip | io
	bG = dI * iq * 6
	ir = -1
	bH = L - 3
	is = 0
	if uint64(bF) < uint64(int64(uint64(aA)>>(uint(L)%64))) {
		goto c6
	}
	it = is
c7:
	bI = it + aA
	i3 = base.B2i32(uint64(bG) < uint64(int64(uint64(bI)>>(uint(bH)%64))))
	if uint64(bG) < uint64(int64(uint64(bI)>>(uint(bH)%64))) {
		goto c8
	}
	iu = is
c9:
	if uint64(bG) < uint64(int64(uint64(bI)>>(uint(bH)%64))) {
		goto da
	}
	dJ = ip
db:
	if 5 < L {
		L = L - 6
		dH = dJ
		aA = iu + bI
		goto c3
	}
	og = base.I64_div_u_s(int64(uint64(dJ*2064801792)>>18)-1229455, int64(181704))
	goto l
bX:
	ek = 131072
	goto bY
bZ:
	hN = 19
	goto b0
b1:
	el = 65536
	goto b2
b3:
	hO = 19
	goto b4
b5:
	em = 32768
	goto b6
b7:
	hP = 19
	goto b8
b9:
	en = 16384
	goto ca
cb:
	hR = 19
	goto cc
cd:
	eo = 8192
	goto ce
cf:
	hT = 19
	goto cg
ch:
	ep = 4096
	goto ci
cj:
	hV = 19
	goto ck
cl:
	eq = 2048
	goto cm
cn:
	hX = 19
	goto co
cp:
	er = 1024
	goto cq
cr:
	hZ = 19
	goto cs
ct:
	es = 512
	goto cu
cv:
	h1 = 19
	goto cw
cx:
	et = 256
	goto cy
cz:
	h3 = 19
	goto cA
cB:
	eu = 128
	goto cC
cD:
	h5 = 19
	goto cE
cF:
	ev = 64
	goto cG
cH:
	h7 = 19
	goto cI
cJ:
	ew = 32
	goto cK
cL:
	h9 = 19
	goto cM
cN:
	ex = 16
	goto cO
cP:
	ib = 19
	goto cQ
cR:
	ey = 8
	goto cS
cT:
	id = 19
	goto cU
cV:
	ez = 4
	goto cW
cX:
	ig = 19
	goto cY
cZ:
	eA = 2
	goto c0
c1:
	ii = 19
	goto c2
c4:
	dI = in
	goto c5
c6:
	it = (bF ^ ir) << (uint(L) % 64)
	goto c7
c8:
	iu = (bG ^ ir) << (uint(bH) % 64)
	goto c9
da:
	dJ = iq
	goto db
aI:
	i5 = Fn16290(m, eB, eC)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	eD = i5
	goto aJ
m:
	x = 0
	if p <= 2047 {
		goto dc
	}
	jf = Fn14372(m, G)
	a = m.M
	if jf == 0 {
		goto dd
	}
	jg = Fn14358(m, G, 23344248)
	a = m.M
	eF = base.B2i32(0 < jg)
de:
	if eF == 0 {
		goto df
	}
	Fn14317(m, b)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	aD = Fn14319(m, b)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	R = Fn14319(m, b)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	O = Fn14319(m, b)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	if aD == 0 {
		v = x
		goto d
	}
	if R == 0 {
		v = x
		goto d
	}
	if O == 0 {
		v = x
		goto d
	}
	jo = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = jo | 4
	jp = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = jp | 4
	eH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if eH == 0 {
		goto dg
	}
	b5 = eH
dh:
	jr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if jr == 0 {
		goto di
	}
	if b5 != 0 {
		b6 = b5
		goto L
	}
	v = x
d:
	Fn14346(m, R)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	Fn14346(m, O)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	Fn14346(m, aD)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	if v == 0 {
		goto dj
	}
dk:
	if b != 0 {
		goto dl
	}
M:
	ce = v
N:
	if ce == 0 {
		aS = N
		goto O
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ak != 0 {
		goto dm
	}
	eX = 0
dn:
	if eX == 0 {
		goto do
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if cf != 0 {
		goto dp
	}
	aG = 1
dq:
	jY = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if cf != jY {
		aH = aG
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if eZ < al {
		aH = aG
		goto f
	}
	if cf != 0 {
		goto dr
	}
	e0 = -1
ds:
	if al < eZ {
		goto P
	}
	if al <= 0 {
		goto dt
	}
	e1 = al<<2 - 4
	jZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	j0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	cg = e1 + jZ
	ch = j0 + e1
	e2 = al + 1
du:
	e3 = *(*int32)(unsafe.Add(a, uint32(cg)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if uint32(e4) < uint32(e3) {
		aH = aG
		goto f
	}
	if uint32(e3) < uint32(e4) {
		goto P
	}
	e5 = 4
	e6 = e2 - 1
	if 2 <= e6 {
		cg = cg - e5
		ch = ch - e5
		e2 = e6
		goto du
	}
	aI = 0
n:
	if aI < 0 {
		goto dv
	}
dw:
	e7 = Fn16437(m, c, p, G, b)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	if e7 < 0 {
		aS = N
		goto O
	}
	if e7 == 0 {
		goto m
	}
	Fn14317(m, b)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	H = Fn14319(m, b)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	z = Fn14319(m, b)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	if z == 0 {
		goto dx
	}
	kd = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = kd | 4
	ke = Fn14348(m, z, 2)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	if ke == 0 {
		goto g
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ki = Fn14330(m, H, z, kg, kh, b)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if ki == 0 {
		goto g
	}
	kk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	km = Fn14330(m, H, H, kk, kl, b)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if km == 0 {
		goto g
	}
	if H != 0 {
		goto dy
	}
	fg = 0
dz:
	if fg == 0 {
		goto dA
	}
	cp = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if cp != 0 {
		goto dB
	}
	aL = 1
dC:
	ko = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if cp != ko {
		aM = aL
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if fi < am {
		aM = aL
		goto h
	}
	if cp != 0 {
		goto dD
	}
	fj = -1
dE:
	if am < fi {
		goto Q
	}
	if am <= 0 {
		goto dF
	}
	fk = am<<2 - 4
	kp = *(*int32)(unsafe.Add(a, uint32(z)))
	kq = *(*int32)(unsafe.Add(a, uint32(H)))
	cq = fk + kp
	cr = kq + fk
	fl = am + 1
dG:
	fm = *(*int32)(unsafe.Add(a, uint32(cq)))
	fn = *(*int32)(unsafe.Add(a, uint32(cr)))
	if uint32(fn) < uint32(fm) {
		aM = aL
		goto h
	}
	if uint32(fm) < uint32(fn) {
		goto Q
	}
	fo = 4
	fp = fl - 1
	if 2 <= fp {
		cq = cq - fo
		cr = cr - fo
		fl = fp
		goto dG
	}
	aN = 0
o:
	if aN != 0 {
		goto g
	}
	if b != 0 {
		goto dH
	}
R:
	cG = 1
S:
	aS = cG
O:
	if r != 0 {
		fH = aS
		goto aL
	}
	cH = aS
	cI = G
	goto C
aK:
	cH = N
	cI = 0
	goto C
dc:
	Fn14959(m)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	Fn14960(m, 8979749, 97, 8546453)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	eE = 0
	Fn14961(m, 4, 120, eE, eE)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	ce = 0
	goto N
dd:
	eF = 0
	goto de
df:
	Fn14959(m)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	Fn14960(m, 8979749, 103, 8546453)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	eG = 0
	Fn14961(m, 4, 178, eG, eG)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	ce = 0
	goto N
dg:
	eI = Fn14341(m)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eI
	b5 = eI
	goto dh
L:
	jt = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = jt | 4
	eL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ju = *(*int32)(unsafe.Add(a, uint32(eL)+16))
	*(*int32)(unsafe.Add(a, uint32(eL)+16)) = ju | 4
	jv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jw = Fn16433(m, jv, R, p, G, b, q, iC)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if jw == 0 {
		v = x
		goto d
	}
	jy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jz = Fn16433(m, jy, O, p, G, b, q, dO)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	if jz == 0 {
		v = x
		goto d
	}
dI:
	eM = Fn16436(m, aD, R, O, p)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	if eM < 0 {
		v = x
		goto d
	}
	if eM == 0 {
		goto T
	}
	jC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eN = Fn16436(m, aD, jC, jD, p)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	if eN < 0 {
		v = x
		goto d
	}
	if eN == 0 {
		goto T
	}
	eO = 1
	jF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = jF + eO
	v = eO
	goto d
di:
	eJ = Fn14341(m)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if eK == 0 {
		v = x
		goto d
	}
	if eJ == 0 {
		v = x
		goto d
	}
	b6 = eK
	goto L
dJ:
	v = x
	goto d
T:
	jG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jH = Fn16433(m, jG, O, p, G, b, q, dO)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	if jH != 0 {
		goto dI
	}
	goto dJ
dj:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn14337(m, jM)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	jO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn14337(m, jO)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto dk
dl:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if eP != 0 {
		goto dK
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eQ = jQ - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eQ
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(jR+eQ<<2)))
	if uint32(b7) <= uint32(aE) {
		goto U
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = b7 - aE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eR - aF
	b8 = 1
	b9 = (eR - b8) & 15
	if aF&b8 == 0 {
		ca = aF
		cb = b9
		goto V
	}
	eS = 1
	eT = aF - eS
	if b9 != 0 {
		ca = eT
		cb = b9 - eS
		goto V
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jT
	ca = eT
	cb = 15
V:
	if b7 == aE+b8 {
		goto U
	}
	cc = cb
	eU = ca
dL:
	if cc == 0 {
		goto dM
	}
	cd = cc - 1
dN:
	if cd != 0 {
		goto dO
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jX
	eV = 15
dP:
	eW = eU - 2
	if eW != 0 {
		cc = eV
		eU = eW
		goto dL
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE
	goto M
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eP - 1
	goto M
dM:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jV
	cd = 15
	goto dN
dO:
	eV = cd - 1
	goto dP
dm:
	eX = aj
	goto dn
do:
	if aj != 0 {
		goto dQ
	}
	eY = base.B2i32(ak != 0)
dR:
	aI = eY
	goto n
dQ:
	eY = -1
	goto dR
dp:
	aG = -1
	goto dq
f:
	aI = aH
	goto n
dr:
	e0 = 1
	goto ds
P:
	aH = e0
	goto f
dt:
	aI = 0
	goto n
dv:
	oh = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = base.I64_rotl(oh, int64(32))
	goto dw
dx:
	if b != 0 {
		goto dS
	}
W:
	cG = 0
	goto S
dS:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if e8 != 0 {
		goto dT
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e9 = j5 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e9
	ci = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(j6+e9<<2)))
	if uint32(ci) <= uint32(aJ) {
		goto X
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aK = ci - aJ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fa - aK
	cj = 1
	ck = (fa - cj) & 15
	if aK&cj == 0 {
		cl = aK
		cm = ck
		goto Y
	}
	fb = 1
	fc = aK - fb
	if ck != 0 {
		cl = fc
		cm = ck - fb
		goto Y
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j8
	cl = fc
	cm = 15
Y:
	if ci == aJ+cj {
		goto X
	}
	cn = cm
	fd = cl
dU:
	if cn == 0 {
		goto dV
	}
	co = cn - 1
dW:
	if co != 0 {
		goto dX
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kc
	fe = 15
dY:
	ff = fd - 2
	if ff != 0 {
		cn = fe
		fd = ff
		goto dU
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	goto W
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e8 - 1
	goto W
dV:
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ka
	co = 15
	goto dW
dX:
	fe = co - 1
	goto dY
g:
	Fn14959(m)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	Fn14960(m, 8979749, 470, 8444834)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	fy = 0
	Fn14961(m, 4, 177, fy, fy)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	if b != 0 {
		goto dZ
	}
Z:
	cG = 0
	goto S
dy:
	fg = z
	goto dz
dA:
	if z != 0 {
		goto d0
	}
	fh = base.B2i32(H != 0)
d1:
	aN = fh
	goto o
d0:
	fh = -1
	goto d1
dB:
	aL = -1
	goto dC
h:
	aN = aM
	goto o
dD:
	fj = 1
	goto dE
Q:
	aM = fj
	goto h
dF:
	aN = 0
	goto o
dH:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if fq != 0 {
		goto d2
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fr = kr - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ks = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(ks+fr<<2)))
	if uint32(cs) <= uint32(aO) {
		goto aa
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = cs - aO
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fs - aP
	ct = 1
	cu = (fs - ct) & 15
	if aP&ct == 0 {
		cv = aP
		cw = cu
		goto ab
	}
	ft = 1
	fu = aP - ft
	if cu != 0 {
		cv = fu
		cw = cu - ft
		goto ab
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ku
	cv = fu
	cw = 15
ab:
	if cs == aO+ct {
		goto aa
	}
	cx = cw
	fv = cv
d3:
	if cx == 0 {
		goto d4
	}
	cy = cx - 1
d5:
	if cy != 0 {
		goto d6
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ky
	fw = 15
d7:
	fx = fv - 2
	if fx != 0 {
		cx = fw
		fv = fx
		goto d3
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	goto R
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fq - 1
	goto R
d4:
	kv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kw
	cy = 15
	goto d5
d6:
	fw = cy - 1
	goto d7
dZ:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if fz != 0 {
		goto d8
	}
	kC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fA = kC - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fA
	cz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(kD+fA<<2)))
	if uint32(cz) <= uint32(aQ) {
		goto ac
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aR = cz - aQ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fB - aR
	cA = 1
	cB = (fB - cA) & 15
	if aR&cA == 0 {
		cC = aR
		cD = cB
		goto ad
	}
	fC = 1
	fD = aR - fC
	if cB != 0 {
		cC = fD
		cD = cB - fC
		goto ad
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kF
	cC = fD
	cD = 15
ad:
	if cz == aQ+cA {
		goto ac
	}
	cE = cD
	fE = cC
d9:
	if cE == 0 {
		goto ea
	}
	cF = cE - 1
eb:
	if cF != 0 {
		goto ec
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kJ
	fF = 15
ed:
	fG = fE - 2
	if fG != 0 {
		cE = fF
		fE = fG
		goto d9
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	goto Z
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fz - 1
	goto Z
ea:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kH
	cF = 15
	goto eb
ec:
	fF = cF - 1
	goto ed
be:
	Fn14959(m)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	Fn14960(m, 8979780, 290, 8687054)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	cK = 0
	Fn14961(m, 4, 120, cK, cK)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	E = cK
	goto e
bc:
	fI = 0
	goto bd
a9:
	fJ = 0
	goto ba
a4:
	cM = 2
	goto J
a5:
	cM = 3
	goto J
a6:
	fK = 4
	goto a7
aN:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 10363
	goto aO
aP:
	E = 0
	goto e
E:
	h = y
	f = F
	i = t
	j = cO
	k = 0
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 10363
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10363
	goto aT
aU:
	h = y
	f = 0
	i = t
	j = cO
	k = d
	goto b
aV:
	U = fM
	V = ai
ee:
	*(*int32)(unsafe.Add(a, uint32(V))) = T + base.B2i32(U < an)
	*(*int32)(unsafe.Add(a, uint32(V+12))) = T + base.B2i32(U+3 < an)
	*(*int32)(unsafe.Add(a, uint32(V+8))) = T + base.B2i32(U+2 < an)
	fN = 4
	*(*int32)(unsafe.Add(a, uint32(V+fN))) = T + base.B2i32(U+1 < an)
	cP = U + fN
	if cP != o&-4 {
		U = cP
		V = V + 16
		goto ee
	}
	if fL == 0 {
		goto aY
	}
	cQ = cP
	goto aW
aZ:
	fR = Fn14340(m)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fR
	if fR == 0 {
		h = y
		f = g
		i = t
		j = n
		k = d
		goto b
	}
	goto a0
F:
	lc = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = lc | 4
	ld = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ld != 0 {
		goto ef
	}
	fT = Fn14340(m)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fT
	if fT == 0 {
		h = y
		f = g
		i = t
		j = n
		k = d
		goto b
	}
ef:
	I = c + 28
	fU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fU != 0 {
		cW = fU
		goto ae
	}
	cV = Fn14341(m)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cV
	if cV != 0 {
		cW = cV
		goto ae
	}
	h = y
	f = g
	i = t
	j = n
	k = d
	goto b
ae:
	lg = *(*int32)(unsafe.Add(a, uint32(cW)+16))
	*(*int32)(unsafe.Add(a, uint32(cW)+16)) = lg | 4
	J = c + 32
	fV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if fV != 0 {
		cY = fV
		goto af
	}
	cX = Fn14341(m)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cX
	if cX != 0 {
		cY = cX
		goto af
	}
	h = y
	f = g
	i = t
	j = n
	k = d
	goto b
af:
	li = *(*int32)(unsafe.Add(a, uint32(cY)+16))
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = li | 4
	fW = 0
	if o != 2 {
		goto eg
	}
	w = fW
	f2 = fW
eh:
	lA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lB = Fn14344(m, lA, r)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	if lB == 0 {
		h = y
		f = g
		i = t
		j = n
		k = d
		goto b
	}
	f3 = N
	C = 0
	s = t
	c0 = f2
	f4 = F
ei:
	switch C {
	case 0:
		c2 = I
		aW = c0
		goto ag
	case 1:
		goto ej
	default:
	}
	c1 = C - 2
	aV = 0
	if w == aV {
		ao = aV
		goto p
	}
	if c1 < 0 {
		ao = aV
		goto p
	}
	lD = *(*int32)(unsafe.Add(a, uint32(w)))
	if lD <= c1 {
		ao = aV
		goto p
	}
	lE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(lE+c1<<2)))
	ao = lF
p:
	c2 = ao
	aW = ao
ag:
	u = *(*int32)(unsafe.Add(a, uint32(c2)))
	lG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = lG | 4
	c3 = *(*int32)(unsafe.Add(a, uint32(ai+C<<2)))
	c4 = c3 + f4
	c5 = 0
	c6 = f3
	c7 = c5
	f5 = c5
ek:
	f6 = c7 + c3
	c8 = 0
	lH = Fn15157(m, u, f6, c8, c8, c8, q, g)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	if lH == 0 {
		goto c
	}
	W = c6
	ap = c7
	aX = f5
	f7 = f6
el:
	if C <= c5 {
		goto ah
	}
	aq = 0
ai:
	switch aq {
	case 0:
		da = I
		goto aj
	case 1:
		goto em
	default:
	}
	c9 = aq - 2
	aY = 0
	if w == aY {
		aZ = aY
		goto q
	}
	if c9 < 0 {
		aZ = aY
		goto q
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if lJ <= c9 {
		aZ = aY
		goto q
	}
	lK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(lK+c9<<2)))
	aZ = lL
q:
	da = aZ
aj:
	ar = *(*int32)(unsafe.Add(a, uint32(da)))
	if ar != 0 {
		goto en
	}
	f8 = 0
eo:
	if f8 == 0 {
		goto ep
	}
	db = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if db != 0 {
		goto eq
	}
	a0 = 1
er:
	lM = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if db != lM {
		a1 = a0
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if ga < as {
		a1 = a0
		goto i
	}
	if db != 0 {
		goto es
	}
	gb = -1
et:
	if as < ga {
		goto ak
	}
	if as <= 0 {
		goto eu
	}
	gc = as<<2 - 4
	lN = *(*int32)(unsafe.Add(a, uint32(u)))
	lO = *(*int32)(unsafe.Add(a, uint32(ar)))
	dc = gc + lN
	dd = lO + gc
	gd = as + 1
ev:
	ge = *(*int32)(unsafe.Add(a, uint32(dc)))
	gf = *(*int32)(unsafe.Add(a, uint32(dd)))
	if uint32(gf) < uint32(ge) {
		a1 = a0
		goto i
	}
	if uint32(ge) < uint32(gf) {
		goto ak
	}
	gg = 4
	gh = gd - 1
	if 2 <= gh {
		dc = dc - gg
		dd = dd - gg
		gd = gh
		goto ev
	}
	a2 = 0
r:
	if a2 != 0 {
		goto ew
	}
	a3 = 0
	lP = Fn15157(m, u, f7, a3, a3, a3, q, g)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	if lP != 0 {
		aq = a3
		goto ai
	}
c:
	h = -1
	f = g
	i = s
	j = n
	k = d
	goto b
eg:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	K = Fn16445(m, o-2)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	if K != 0 {
		goto ex
	}
ey:
	if K != 0 {
		goto ez
	}
eA:
	if K == 0 {
		h = y
		f = g
		i = t
		j = n
		k = d
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aT != 0 {
		goto eB
	}
eC:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = K
	fX = o - 2
eD:
	B = Fn15839(m, 20, 8978675, 36)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	if B != 0 {
		goto eE
	}
eF:
	aU = 0
eG:
	if aU == 0 {
		h = y
		f = g
		i = t
		j = n
		k = d
		goto b
	}
	ly = Fn16457(m, K, aU)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	f1 = fX - 1
	if f1 != 0 {
		fX = f1
		goto eD
	}
	w = K
	f2 = aU
	goto eh
ex:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 10366
	goto ey
ez:
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 10364
	goto eA
eB:
	if aT != 0 {
		goto eH
	}
eI:
	Fn16460(m, aT, 10365)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	goto eC
eH:
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = 10364
	goto eI
eE:
	cZ = Fn14341(m)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cZ
	if cZ == 0 {
		goto s
	}
	fY = Fn14341(m)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = fY
	if fY == 0 {
		goto s
	}
	fZ = Fn14341(m)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = fZ
	if fZ == 0 {
		goto s
	}
	f0 = Fn14341(m)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f0
	if f0 != 0 {
		aU = B
		goto eG
	}
s:
	Fn14339(m, cZ)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	lr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn14339(m, lr)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	lt = *(*int32)(unsafe.Add(a, uint32(B)+8))
	Fn14339(m, lt)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	lv = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn14339(m, lv)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	Fn15841(m, B, 8978675, 54)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	goto eF
eJ:
	D = -1
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if au != 0 {
		goto eK
	}
	gu = 0
eL:
	if gu == 0 {
		goto eM
	}
	di = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if di != 0 {
		goto eN
	}
	a7 = 1
eO:
	mI = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if di != mI {
		a8 = a7
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if gw < av {
		a8 = a7
		goto j
	}
	if di != 0 {
		goto eP
	}
	gx = -1
eQ:
	if av < gw {
		goto al
	}
	if av <= 0 {
		goto eR
	}
	gy = av<<2 - 4
	mJ = *(*int32)(unsafe.Add(a, uint32(at)))
	mK = *(*int32)(unsafe.Add(a, uint32(au)))
	dj = gy + mJ
	dk = mK + gy
	gz = av + 1
eS:
	gA = *(*int32)(unsafe.Add(a, uint32(dj)))
	gB = *(*int32)(unsafe.Add(a, uint32(dk)))
	if uint32(gB) < uint32(gA) {
		a8 = a7
		goto j
	}
	if uint32(gA) < uint32(gB) {
		goto al
	}
	gC = 4
	gD = gz - 1
	if 2 <= gD {
		dj = dj - gC
		dk = dk - gC
		gz = gD
		goto eS
	}
	a9 = 0
t:
	if a9 < 0 {
		goto eT
	}
eU:
	mR = *(*int32)(unsafe.Add(a, uint32(I)))
	mS = Fn14383(m, P, mR, 23344248)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	if mS == 0 {
		h = D
		f = g
		i = e
		j = n
		k = d
		goto b
	}
	mU = *(*int32)(unsafe.Add(a, uint32(J)))
	mV = Fn14383(m, A, mU, 23344248)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	if mV == 0 {
		h = D
		f = g
		i = e
		j = n
		k = d
		goto b
	}
	mX = Fn14413(m, S, P, A, g)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	if mX == 0 {
		h = D
		f = g
		i = e
		j = n
		k = d
		goto b
	}
	if o != 2 {
		goto eV
	}
eW:
	m9 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = m9 | 4
	na = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nc = Fn14396(m, na, nb, S, g)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	if nc == 0 {
		h = D
		f = g
		i = e
		j = n
		k = d
		goto b
	}
	ne = Fn16376(m, c, e, l, d)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if ne == 0 {
		h = D
		f = g
		i = e
		j = n
		k = d
		goto b
	}
	Q = 0
	if e == Q {
		dm = Q
		goto am
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if bc <= Q {
		dm = Q
		goto am
	}
	gN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gO = gN + 0
	ng = *(*int32)(unsafe.Add(a, uint32(gO)))
	if bc-1 != Q {
		goto eX
	}
	gR = bc
	gS = Q
eY:
	*(*int32)(unsafe.Add(a, uint32(e))) = gS
	nh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.B2i32(nh != 0) | base.B2i32(gR < 3)
	dm = ng
am:
	Fn14337(m, dm)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	Z = 0
	if e == Z {
		dn = Z
		goto an
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if bd <= Z {
		dn = Z
		goto an
	}
	gT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gU = gT + 0
	nj = *(*int32)(unsafe.Add(a, uint32(gU)))
	if bd-1 != Z {
		goto eZ
	}
	gX = bd
	gY = Z
e0:
	*(*int32)(unsafe.Add(a, uint32(e))) = gY
	nk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.B2i32(nk != 0) | base.B2i32(gX < 3)
	dn = nj
an:
	Fn14337(m, dn)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	aa = 0
	if l == aa {
		do = aa
		goto ao
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if be <= aa {
		do = aa
		goto ao
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g0 = gZ + 0
	nm = *(*int32)(unsafe.Add(a, uint32(g0)))
	if be-1 != aa {
		goto e1
	}
	g3 = be
	g4 = aa
e2:
	*(*int32)(unsafe.Add(a, uint32(l))) = g4
	nn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = base.B2i32(nn != 0) | base.B2i32(g3 < 3)
	do = nm
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = do
	ab = 0
	if l == ab {
		dp = ab
		goto ap
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if bf <= ab {
		dp = ab
		goto ap
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g6 = g5 + 0
	no = *(*int32)(unsafe.Add(a, uint32(g6)))
	if bf-1 != ab {
		goto e3
	}
	g9 = bf
	ha = ab
e4:
	*(*int32)(unsafe.Add(a, uint32(l))) = ha
	np = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = base.B2i32(np != 0) | base.B2i32(g9 < 3)
	dp = no
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dp
	ac = 0
	if d == ac {
		dq = ac
		goto aq
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if bg <= ac {
		dq = ac
		goto aq
	}
	hb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hc = hb + 0
	nq = *(*int32)(unsafe.Add(a, uint32(hc)))
	if bg-1 != ac {
		goto e5
	}
	hf = bg
	hg = ac
e6:
	*(*int32)(unsafe.Add(a, uint32(d))) = hg
	nr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(nr != 0) | base.B2i32(hf < 3)
	dq = nq
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dq
	if o == 2 {
		goto e7
	}
	hh = 3
	if o <= hh {
		goto e8
	}
	hi = o
e9:
	ax = 0
fa:
	bh = 0
	if w == bh {
		ad = bh
		goto u
	}
	if ax < 0 {
		ad = bh
		goto u
	}
	ns = *(*int32)(unsafe.Add(a, uint32(w)))
	if ns <= ax {
		ad = bh
		goto u
	}
	nt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(nt+ax<<2)))
	ad = nu
u:
	ae = 0
	if e == ae {
		bj = ae
		goto ar
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if bi <= ae {
		bj = ae
		goto ar
	}
	hj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hk = hj + 0
	nv = *(*int32)(unsafe.Add(a, uint32(hk)))
	if bi-1 != ae {
		goto fb
	}
	hn = bi
	ho = ae
fc:
	*(*int32)(unsafe.Add(a, uint32(e))) = ho
	nw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.B2i32(nw != 0) | base.B2i32(hn < 3)
	bj = nv
ar:
	nx = *(*int32)(unsafe.Add(a, uint32(ad)))
	ny = Fn14344(m, nx, bj)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	Fn14337(m, bj)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	af = 0
	if l == af {
		bl = af
		goto as
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if bk <= af {
		bl = af
		goto as
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hq = hp + 0
	nB = *(*int32)(unsafe.Add(a, uint32(hq)))
	if bk-1 != af {
		goto fd
	}
	ht = bk
	hu = af
fe:
	*(*int32)(unsafe.Add(a, uint32(l))) = hu
	nC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = base.B2i32(nC != 0) | base.B2i32(ht < 3)
	bl = nB
as:
	nD = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	nE = Fn14344(m, nD, bl)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	Fn14337(m, bl)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	hv = 1
	if nE == 0 {
		h = D
		f = g
		i = e
		j = hv
		k = d
		goto b
	}
	ag = 0
	if d == ag {
		bn = ag
		goto at
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if bm <= ag {
		bn = ag
		goto at
	}
	hw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hx = hw + 0
	nH = *(*int32)(unsafe.Add(a, uint32(hx)))
	if bm-1 != ag {
		goto ff
	}
	hA = bm
	hB = ag
fg:
	*(*int32)(unsafe.Add(a, uint32(d))) = hB
	nI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(nI != 0) | base.B2i32(hA < 3)
	bn = nH
at:
	nJ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	nK = Fn14344(m, nJ, bn)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	Fn14337(m, bn)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	if nK == 0 {
		h = D
		f = g
		i = e
		j = hv
		k = d
		goto b
	}
	hC = ax + 1
	if hi-2 != hC {
		ax = hC
		goto fa
	}
	h = 1
	f = g
	i = e
	j = 0
	k = d
	goto b
ej:
	c2 = J
	aW = c0
	goto ag
v:
	gt = dg + 1
	if gt < o {
		f3 = df
		C = gt
		s = e
		c0 = aW
		f4 = dh
		goto ei
	}
	goto eJ
fh:
	if 2 <= C {
		goto fi
	}
fj:
	mz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mA = Fn14344(m, mz, P)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if mA == 0 {
		goto c
	}
	mC = Fn15156(m, q, 3, C)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	if mC == 0 {
		goto c
	}
	gr = Fn14343(m, u)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	if gr == 0 {
		goto c
	}
	if s == 0 {
		goto fk
	}
	mF = *(*int32)(unsafe.Add(a, uint32(s)))
	gs = mF
fl:
	mG = Fn16452(m, s, gr, gs)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	if mG == 0 {
		goto c
	}
	df = W
	dg = C
	e = s
	dh = c4
	goto v
fm:
	h = -1
	f = g
	i = s
	j = n
	k = d
	goto b
ah:
	lR = Fn14383(m, A, u, 23344248)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	if lR == 0 {
		goto c
	}
	lT = Fn14963(m)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	lV = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = lV | 4
	lW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lX = Fn14396(m, P, A, lW, g)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if lX == 0 {
		goto fn
	}
	switch C {
	case 0:
		goto fo
	case 1:
		goto fp
	default:
	}
	mc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	md = Fn14413(m, P, mc, u, g)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	if md == 0 {
		goto c
	}
fq:
	ml = Fn14421(m, A, P, c4-4)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if ml == 0 {
		goto c
	}
	gm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if 1 < gm {
		goto fr
	}
	if gm != 1 {
		goto fs
	}
	mn = *(*int32)(unsafe.Add(a, uint32(A)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	a4 = mo
au:
	if 4294967288 < uint32(a4-16) {
		goto fh
	}
	mp = Fn15156(m, q, 2, W)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	if mp == 0 {
		goto ft
	}
	gn = W + 1
	if base.B2i32(o < 5) == 0 {
		goto fu
	}
	if aX != 4 {
		a6 = ap
		goto w
	}
	if s != 0 {
		goto fv
	}
fw:
	Fn16460(m, s, 10359)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	gp = -1
	a5 = Fn16444(m)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	if a5 != 0 {
		goto fx
	}
fy:
	if a5 != 0 {
		goto fz
	}
	h = gp
	f = g
	i = 0
	j = n
	k = d
	goto b
em:
	da = J
	goto aj
en:
	f8 = u
	goto eo
ep:
	if u != 0 {
		goto fA
	}
	f9 = base.B2i32(ar != 0)
fB:
	a2 = f9
	goto r
fA:
	f9 = -1
	goto fB
eq:
	a0 = -1
	goto er
i:
	a2 = a1
	goto r
es:
	gb = 1
	goto et
ak:
	a1 = gb
	goto i
eu:
	a2 = 0
	goto r
ew:
	gi = aq + 1
	if gi == C {
		goto ah
	}
	aq = gi
	goto ai
fn:
	lZ = Fn14952(m)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	if lZ != 25165932 {
		goto c
	}
	l4 = Fn14964(m)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	l6 = Fn15156(m, q, 2, W)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	if l6 != 0 {
		c6 = W + 1
		c7 = ap
		f5 = aX
		goto ek
	}
	h = -1
	f = g
	i = s
	j = n
	k = d
	goto b
fo:
	mf = Fn15156(m, q, 3, 0)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	if mf == 0 {
		goto c
	}
	gj = Fn14343(m, u)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	if gj == 0 {
		goto c
	}
	gk = 0
	if s == gk {
		goto fC
	}
	mi = *(*int32)(unsafe.Add(a, uint32(s)))
	gl = mi
fD:
	mj = Fn16452(m, s, gj, gl)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	if mj == 0 {
		goto c
	}
	df = c6
	dg = gk
	e = s
	dh = c4
	goto v
fp:
	l8 = *(*int32)(unsafe.Add(a, uint32(I)))
	l9 = *(*int32)(unsafe.Add(a, uint32(J)))
	ma = Fn14413(m, P, l8, l9, g)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if ma == 0 {
		goto c
	}
	goto fq
fC:
	gl = -1
	goto fD
fr:
	a4 = -1
	goto au
fs:
	a4 = 0
	goto au
ft:
	h = -1
	f = g
	i = s
	j = n
	k = d
	goto b
w:
	gq = a6 + c3
	de = 0
	mt = Fn15157(m, u, gq, de, de, de, q, g)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	if mt != 0 {
		W = gn
		ap = a6
		aX = aX + 1
		f7 = gq
		goto el
	}
	goto fm
fE:
	a6 = ap - 1
	goto w
fu:
	if 8 < uint32(a4) {
		goto fE
	}
	a6 = ap + 1
	goto w
fv:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 10363
	goto fw
fx:
	*(*int32)(unsafe.Add(a, uint32(a5)+24)) = 10363
	goto fy
fz:
	df = gn
	dg = gp
	e = a5
	dh = 0
	goto v
fi:
	mv = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	mw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mx = Fn14344(m, mv, mw)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	if mx == 0 {
		goto c
	}
	goto fj
fk:
	gs = -1
	goto fl
eK:
	gu = at
	goto eL
eM:
	if at != 0 {
		goto fF
	}
	gv = base.B2i32(au != 0)
fG:
	a9 = gv
	goto t
fF:
	gv = -1
	goto fG
eN:
	a7 = -1
	goto eO
j:
	a9 = a8
	goto t
eP:
	gx = 1
	goto eQ
al:
	a8 = gx
	goto j
eR:
	a9 = 0
	goto t
eT:
	mL = *(*int32)(unsafe.Add(a, uint32(I)))
	mM = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = mM
	*(*int32)(unsafe.Add(a, uint32(J))) = mL
	X = 0
	if e == X {
		dl = X
		goto av
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if ba <= X {
		dl = X
		goto av
	}
	gE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gF = gE + 0
	mN = *(*int32)(unsafe.Add(a, uint32(gF)))
	if ba-1 != X {
		goto fH
	}
	gI = ba
	gJ = X
fI:
	*(*int32)(unsafe.Add(a, uint32(e))) = gJ
	mO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.B2i32(mO != 0) | base.B2i32(gI < 3)
	dl = mN
av:
	mP = Fn16452(m, e, dl, 1)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	if mP == 0 {
		h = D
		f = g
		i = e
		j = n
		k = d
		goto b
	}
	goto eU
fH:
	gG = (ba + -1) << 2
	if gG != 0 {
		goto fJ
	}
fK:
	gH = *(*int32)(unsafe.Add(a, uint32(e)))
	gI = gH
	gJ = gH - 1
	goto fI
fJ:
	base.MemoryCopy(m, gF, gE+4, gG)
	goto fK
eV:
	gK = 3
	if o <= gK {
		goto fL
	}
	gL = o
fM:
	aw = 0
fN:
	bb = 0
	if w == bb {
		Y = bb
		goto x
	}
	if aw < 0 {
		Y = bb
		goto x
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if mZ <= aw {
		Y = bb
		goto x
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0+aw<<2)))
	Y = m1
x:
	m2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	m4 = Fn14383(m, m2, m3, 23344248)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	if m4 == 0 {
		h = D
		f = g
		i = e
		j = n
		k = d
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m7 = Fn14413(m, S, S, m6, g)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	if m7 == 0 {
		h = D
		f = g
		i = e
		j = n
		k = d
		goto b
	}
	gM = aw + 1
	if gL-2 != gM {
		aw = gM
		goto fN
	}
	goto eW
fL:
	gL = gK
	goto fM
eX:
	gP = (bc + -1) << 2
	if gP != 0 {
		goto fO
	}
fP:
	gQ = *(*int32)(unsafe.Add(a, uint32(e)))
	gR = gQ
	gS = gQ - 1
	goto eY
fO:
	base.MemoryCopy(m, gO, gN+4, gP)
	goto fP
eZ:
	gV = (bd + -1) << 2
	if gV != 0 {
		goto fQ
	}
fR:
	gW = *(*int32)(unsafe.Add(a, uint32(e)))
	gX = gW
	gY = gW - 1
	goto e0
fQ:
	base.MemoryCopy(m, gU, gT+4, gV)
	goto fR
e1:
	g1 = (be + -1) << 2
	if g1 != 0 {
		goto fS
	}
fT:
	g2 = *(*int32)(unsafe.Add(a, uint32(l)))
	g3 = g2
	g4 = g2 - 1
	goto e2
fS:
	base.MemoryCopy(m, g0, gZ+4, g1)
	goto fT
e3:
	g7 = (bf + -1) << 2
	if g7 != 0 {
		goto fU
	}
fV:
	g8 = *(*int32)(unsafe.Add(a, uint32(l)))
	g9 = g8
	ha = g8 - 1
	goto e4
fU:
	base.MemoryCopy(m, g6, g5+4, g7)
	goto fV
e5:
	hd = (bg + -1) << 2
	if hd != 0 {
		goto fW
	}
fX:
	he = *(*int32)(unsafe.Add(a, uint32(d)))
	hf = he
	hg = he - 1
	goto e6
fW:
	base.MemoryCopy(m, hc, hb+4, hd)
	goto fX
e7:
	h = 1
	f = g
	i = e
	j = Q
	k = d
	goto b
e8:
	hi = hh
	goto e9
fb:
	hl = (bi + -1) << 2
	if hl != 0 {
		goto fY
	}
fZ:
	hm = *(*int32)(unsafe.Add(a, uint32(e)))
	hn = hm
	ho = hm - 1
	goto fc
fY:
	base.MemoryCopy(m, hk, hj+4, hl)
	goto fZ
fd:
	hr = (bk + -1) << 2
	if hr != 0 {
		goto f0
	}
f1:
	hs = *(*int32)(unsafe.Add(a, uint32(l)))
	ht = hs
	hu = hs - 1
	goto fe
f0:
	base.MemoryCopy(m, hq, hp+4, hr)
	goto f1
ff:
	hy = (bm + -1) << 2
	if hy != 0 {
		goto f2
	}
f3:
	hz = *(*int32)(unsafe.Add(a, uint32(d)))
	hA = hz
	hB = hz - 1
	goto fg
f2:
	base.MemoryCopy(m, hx, hw+4, hy)
	goto f3
a1:
	Fn14959(m)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	Fn14960(m, 8979780, 610, 8687054)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	dr = 0
	Fn14961(m, 4, 524291, dr, dr)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	hD = dr
	goto a2
a3:
	hE = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if hE != 0 {
		goto f4
	}
	nT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	hF = nT - 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = hF
	ds = *(*int32)(unsafe.Add(a, uint32(f)+32))
	nU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(nU+hF<<2)))
	if uint32(ds) <= uint32(bo) {
		goto aw
	}
	hG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bp = ds - bo
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = hG - bp
	dt = 1
	du = (hG - dt) & 15
	if bp&dt == 0 {
		dv = bp
		dw = du
		goto ax
	}
	hH = 1
	hI = bp - hH
	if du != 0 {
		dv = hI
		dw = du - hH
		goto ax
	}
	nV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+320))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = nW
	dv = hI
	dw = 15
ax:
	if ds == bo+dt {
		goto aw
	}
	dx = dw
	hJ = dv
f5:
	if dx == 0 {
		goto f6
	}
	dy = dx - 1
f7:
	if dy != 0 {
		goto f8
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+320))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n0
	hK = 15
f9:
	hL = hJ - 2
	if hL != 0 {
		dx = hK
		hJ = hL
		goto f5
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bo
	goto G
f4:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = hE - 1
	goto G
f6:
	nX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+320))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = nY
	dy = 15
	goto f7
f8:
	hK = dy - 1
	goto f9
}
func Fn20401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn20406(m, l2, s+c, bV)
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
	aq = Fn20401(m, l0, ap, l2)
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
	al = Fn20401(m, l0, aj, l2)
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
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[72]))))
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
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[73]))))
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
	bh = 8429339
ba:
	aA = az
	bi = bh
bb:
	*(*int64)(unsafe.Add(a, uint32(h))) = aA
	Fn20400(m, 100, l2, bi, h)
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
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	*(*uint8)(unsafe.Add(a, uint32(a9)+4)) = uint8(cY)
	cZ = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Fn20377(m, l2, 8710061, 4)
	a = m.M
	cS = m.ExcPending
	if cS == 0 {
		goto bk
	}
a:
	return 0
bh:
	Fn20377(m, l2, 8779819, 4)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto bi
bf:
	Fn20377(m, l2, 8799752, 5)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto bg
bc:
	Fn20377(m, l2, bb, l)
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
	Fn20403(m, l2, 45)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto q
a3:
	aA = as
	bi = 8429339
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
	bh = 9158434
	goto ba
aR:
	Fn20403(m, l2, 45)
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
	Fn20403(m, l2, 48)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto aU
aW:
	Fn20404(m, l2, bn)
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
	Fn20404(m, l2, 48)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto i
aN:
	di = Fn20399(m, l2, bp)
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
	Fn20404(m, l2, 34)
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
	Fn20377(m, l2, o, p)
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
	Fn20377(m, l2, 9282831, 2)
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
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(bv)%32)))+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(dR+dS+bv))) = uint8(dT)
	aG = 6
	bw = 5
	bx = G&15 + 8770888
bo:
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	*(*uint8)(unsafe.Add(a, uint32(dU+dV+bw))) = uint8(dW)
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = cg + aG
	goto j
bl:
	dB = Fn20399(m, l2, 7)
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
	bx = G + 23769248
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
	ec = int32(*(*uint16)(unsafe.Add(a, _consts[77])))
	*(*uint16)(unsafe.Add(a, uint32(bC)+4)) = uint16(ec)
	ed = *(*int32)(unsafe.Add(a, _consts[78]))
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
	Fn20405(m, l2, 9208889, 4)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bA = 2
	bB = b + bA
	Fn20405(m, l2, bB, bA)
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
	d4 = int32(*(*uint16)(unsafe.Add(a, _consts[79])))
	*(*uint16)(unsafe.Add(a, uint32(by)+4)) = uint16(d4)
	d5 = *(*int32)(unsafe.Add(a, _consts[80]))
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
	Fn20404(m, l2, 39)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	e = b
	f = d
	goto c
bv:
	Fn20377(m, l2, 8993293, 6)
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
	Fn20377(m, l2, 9209526, 6)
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
	Fn20377(m, l2, b, 2)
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
	Fn20404(m, l2, 34)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	g = F
	goto b
af:
	Fn20404(m, l2, 123)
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
	ez = Fn19921(m, ey, 8629764, -1, bN, -1)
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
	eD = *(*int32)(unsafe.Add(a, _consts[81]))
	if eD != 0 {
		goto bx
	}
by:
	eL = *(*int32)(unsafe.Add(a, _consts[82]))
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
	eE = *(*int32)(unsafe.Add(a, _consts[83]))
	eF = m.T0[eE].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = 25702016
	eI = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = eI - eF
	eJ = 25702052
	eK = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = eK - 1
	goto by
ak:
	ak = 44
	goto al
am:
	Fn20404(m, l2, ak)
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
	Fn20404(m, l2, 125)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	g = H
	goto b
U:
	Fn20404(m, l2, 91)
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
	e7 = Fn19921(m, e6, 8629764, -1, bU, -1)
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
	fb = *(*int32)(unsafe.Add(a, _consts[81]))
	if fb != 0 {
		goto bA
	}
bB:
	fj = *(*int32)(unsafe.Add(a, _consts[82]))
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
	fc = *(*int32)(unsafe.Add(a, _consts[83]))
	fd = m.T0[fc].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = 25702016
	fg = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = fg - fd
	fh = 25702052
	fi = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = fi - 1
	goto bB
Z:
	Fn20404(m, l2, 44)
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
	Fn20404(m, l2, 93)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	g = L
	goto b
}
func Fn20604(m *base.Module, l0 int32, l1 int32) int32 {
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
	ci = Fn20489(m, b+16, ch)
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
	cG = Fn20488(m, b+16, cF)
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
	cY = Fn20489(m, b+16, cX)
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
	c8 = Fn20488(m, b+16, c7)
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
	db = Fn20488(m, b+16, da)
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
	di = Fn20686(m, b+16, c, bm, 9060408)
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
	dm = Fn20686(m, b+16, c, E, 9063347)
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
	Fn20572(m, h, ao)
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
	Fn20516(m, h, l1, k)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 14107
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14108
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	cy = Fn20504(m, b+68, a0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14108
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai & -134270993
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	if O&524288 != 0 {
		goto ab
	}
	a7 = 14107
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	cO = *(*int32)(unsafe.Add(a, uint32(F)))
	a8 = *(*int32)(unsafe.Add(a, uint32(cO)+132))
	if a8 < a5 {
		goto ad
	}
	cQ = Fn20461(m, b+68, w)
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
	Fn19917(m, h, 8399357, 0)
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
	Fn19917(m, F, 9242617, b)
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
	c3 = Fn20488(m, b+16, c2)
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
	Fn19917(m, h, 8796239, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 14126
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14127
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
	dy = Fn20461(m, b+68, bt)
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
	dG = Fn20461(m, b+68, bw)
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
	Fn19917(m, h, 8796205, 0)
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
	d1 = Fn20569(m, i, d+44, 0)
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
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[86]))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[86]))))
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
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 9060408
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ax + 1
	Fn19917(m, l, 8957904, d+32)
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
	X = Fn20498(m, I, i, aD, aD)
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
	ee = Fn20489(m, d+48, X)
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
	ei = Fn20651(m, 0, eh, X, -1)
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
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 14108
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = l
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+132))
	if b2 < b1 {
		goto a2
	}
	er = Fn20461(m, d+84, i)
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
	eB = Fn20651(m, 0, eA, i, -1)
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
	Fn19917(m, l, 9242617, d+16)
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
	Fn19857(m, I, X)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto a1
aS:
	j = Fn19876(m, I, 52)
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
	Fn19857(m, I, i)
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
	Fn19917(m, l, 8482143, d)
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
func Fn20731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	cd = Fn20477(m, b, 92, cb, X, ca, l6, -9)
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
	b7 = Fn20060(m, b, 17, l5, aK, aK)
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
	cg = Fn20060(m, b, 14, N, k, N)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto s
t:
	aM = 25702520
	goto u
v:
	co = Fn20060(m, b, 82, aO, X, aN)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto w
x:
	cs = Fn20060(m, b, 73, 1, l5, 0)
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
	cy = Fn20060(m, b, 61, aa, k, 1)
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
	c8 = Fn20477(m, b, 99, c6, bb, h, c7, bb)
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
	cG = Fn20060(m, b, 99, a0, aZ, d)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto au
av:
	cL = Fn20049(m, b, 140, a1, d, a3, a2)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto l
aw:
	cP = Fn20060(m, b, 129, q, g, 0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto ax
ay:
	cT = Fn20060(m, b, 130, q, d, g)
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
	c1 = Fn20060(m, b, 73, 1, a6, 0)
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
	db = Fn20049(m, b, 140, be, h, bd, bc)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto al
am:
	de = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	df = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dg = Fn20061(m, b, 185, bf, 0, de, df)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bg = 0
	Fn20536(m, l0, bg, 9058585, bg)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto an
ah:
	dl = Fn20060(m, w, 81, bj, bi, bh)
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
	dr = Fn20060(m, z, 81, bs, ao, an)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto af
ag:
	bu = 0
	dv = Fn20060(m, b, 12, bt, bu, bu)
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
	dB = Fn20060(m, b, 86, bM, bL, 0)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
M:
	dG = Fn20060(m, b, 99, bR, bQ, S)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto N
O:
	dL = Fn20060(m, b, 140, bS, S, 0)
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
	dR = Fn20060(m, b, 83, bV, T, 0)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto aG
R:
	dV = Fn20060(m, b, 128, B, ax, 0)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto S
T:
	dZ = Fn20060(m, b, 99, c, e, f)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto U
V:
	d3 = Fn20049(m, b, 140, B, f, c, e)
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
	ea = Fn20060(m, b, 63, aH, l7, 0)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto g
I:
	Fn20617(m, U, b, b2)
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
	ej = Fn20060(m, b, 69, l4, b4, b4)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn22395(m *base.Module, l0 int32) {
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
	Fn22400(m, l0, cx, 0)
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
	Fn22400(m, l0, cC, 1)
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
func Fn25698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 24307284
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
	ki = Fn25349(m, bj, l4, l5, l1, l6, l7)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto b
	}
	f = cc
a:
	kk = Fn26647(m, d+48)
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
	fv = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ch)>>4))+uint32(_consts[87]))))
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
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[88]))))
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
	Fn25669(m, d+12, l0, d+48, l7)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto b
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < jJ {
		goto y
	}
	jK = Fn25691(m, l0, o, i, 0, l2, d+12, l7)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto b
	}
	ak = Fn25691(m, l0, i, l4, 2, l2, d+12, l7)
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
	Fn25694(m, l0, b0, e2, l2)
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
	j0 = Fn25347(m, o, ak, fa, (jZ-fa)>>1, l5, l6, l7)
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
	ge = Fn25349(m, e, c, l5, l1, l6, l7)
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
	fX = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(cC)>>4))+uint32(_consts[87]))))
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
	f2 = Fn26317(m, bq, cI, cF&cJ, cH&cJ)
	a = m.M
	G = f2
	goto r
bC:
	cy = ax & 15
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+uint32(_consts[88]))))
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
	Fn25420(m, l6, bt, ad)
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
	gY = Fn25349(m, e, c, l5, l1, l6, l7)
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
	gH = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(cZ)>>4))+uint32(_consts[87]))))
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
	gM = Fn26317(m, bz, c5, c2&c6, c4&c6)
	a = m.M
	I = gM
	goto s
bX:
	cV = aA & 15
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[88]))))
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
	g2 = Fn25347(m, c, b, da+2, g1&31, l5, l6, l7)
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
	hK = Fn25349(m, e, c, l5, l1, l6, l7)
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
	ha = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(dg)>>4))+uint32(_consts[87]))))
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
	hf = Fn26317(m, bB, dm, dj&dn, dl&dn)
	a = m.M
	K = hf
	goto q
bZ:
	dc = aC & 15
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[88]))))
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
	t = Fn26957(m, dt, ae+12, ds, -1)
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
	Fn25420(m, l6, b-c, 0)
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
	ik = Fn25349(m, e, bO, l5, l1, l6, l7)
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
	ie = Fn25349(m, e, bM, l5, l1, l6, l7)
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
	hW = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(dP)>>4))+uint32(_consts[87]))))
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
	h1 = Fn26317(m, bK, dV, dS&dW, dU&dW)
	a = m.M
	P = h1
	goto v
cn:
	dL = aH & 15
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+uint32(_consts[88]))))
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
	Fn25348(m, aJ-bM, (dH*21+id)*28+d0-4508, l5, l6)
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
	Fn25348(m, b-bO, bN+x, l5, l6)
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
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>4))+uint32(_consts[89]))))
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
	d9 = int32(uint32(Q)>>4)&11 + 24328617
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
	d9 = p&15 + 9209741
	goto cx
ct:
	if uint32(z) <= 239 {
		goto cy
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>4))+uint32(_consts[89]))))
	if int32(uint32(ip)>>(uint(z&7)%32))&1 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aM
	aN = -1
	goto I
cy:
	eb = z & 15
	io = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+uint32(_consts[88]))))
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
		iy = Fn26316(m, S, j)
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
		iK = Fn26316(m, U, V)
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
	iS = Fn25349(m, e, l4, l5, l1, l6, l7)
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
	iZ = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(eu)>>4))+uint32(_consts[87]))))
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
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(er)+uint32(_consts[88]))))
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
	u = Fn26957(m, eO, aj+12, eN, -1)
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
	jX = Fn25349(m, e, o, l5, l1, l6, l7)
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
func Fn27720(m *base.Module, l0 int32) {
	m.Wasi_snapshot_preview1.Proc_exit(m, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
