//go:build !arm64 && !amd64

package p96

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p95"
	"math"
	"unsafe"
)

func Fn558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, q, ce, aa, aH, aI, aJ, cf, cg, C, k, D, aK, aL, aM, aN int64
	var aO, aP, aQ, ch, ab, E, aR, aS, F, ci, l, G, ac, aT, aU, cj int64
	var h, n, aV, ck, aW, aX, cl, aY, aZ, cm, a0, a1, cn, a2 int64
	var co, b, c, cp, r, a3, cq, s, ad, cr, cs, ct, cu, a4, ae, cv int32
	var t, cw, cx, i, af, ag, ah, ai, cy, u, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, a5, a6, cI, a7, cJ, cK, cL, cM, cN, cO, cP, g, cQ int32
	var f, cR, a8, a9, H, cS, cT, cU, ba, bb, bc, cV, cW, bd, I, cX int32
	var cY, cZ, be, bf, bg, c0, c1, bh, c2, c3, c4, aj, d, ak, c5, c6 int32
	var bi, al, c7, bj, J, c8, bk, bl, am, bm, c9, da, db, bn, an, dc int32
	var dd, bo, bp, de, bq, ao, o, ap, K, L, br, bs, bt, v, N, bu int32
	var bv, bw, df, bx, dg, aq, ar, by, dh, bz, bA, di, dj, bB, as, p int32
	var at, O, P, bC, bD, bE, w, Q, bF, bG, bH, dk, bI, dl, au, av int32
	var bJ, dm, bK, bL, dn, bM, bN, do, bO, aw, x, ax, R, S, bP, bQ int32
	var bR, y, T, bS, bT, bU, dp, bV, dq, ay, az, bW, dr, bX, bY, ds int32
	var dt, bZ, aA, z, aB, U, V, b0, b1, b2, A, W, b3, b4, b5, du int32
	var b6, dv, aC, aD, b7, dw, b8, b9, dx, X, j, ca, aE, B, dy, dz int32
	var cb, aF, dA, dB, dC, aG, dD, dE, dF, dG, Y, cc, cd, dH, dI, dJ int32
	var dK, dL, dM, Z int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cw, cz, cK, c6, c7, c8, dg, di, dl, dn, dq, ds, dv, dx
	e = 0
	co = m.G0
	b = co - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if cp != 0 {
		goto G
	}
	if l0 != 0 {
		goto H
	}
	dK = *(*int32)(unsafe.Add(a, _consts[0]))
	dL = m.T0[dK].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	Z = dL
e:
	m.G0 = b + 48
	return Z
G:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	a3 = 1
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+64)))
	s = cq & 128
	ad = r ^ a3 | int32(uint32(s)>>7)
	if ad&a3 == 0 {
		goto m
	}
	if s != 0 {
		goto m
	}
	C = e
	k = e
	D = e
	i = 0
f:
	if uint32(l3) < 2147483647 {
		goto I
	}
	af = 2147483647
J:
	ag = 0
	aK = C
	aL = e
	ah = base.B2i32(s == ag)
	aM = e
	aN = e
K:
	if i == 0 {
		l = aK
		G = aN
		goto g
	}
	ai = b + 8
	cy = m.G0
	u = cy - 16
	m.G0 = u
	if ai != 0 {
		goto L
	}
M:
	m.G0 = u + 16
	ch = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cB = base.B2i32(ab < k)
	E = ch - D - base.I64_extend_i32_u(cB)
	aR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if E <= aR {
		goto N
	}
O:
	if r&1 == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = Fn8974(m, cC, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto n
	}
	cF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(cF)
n:
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(cG)
	Z = -1
	goto e
m:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	cs = Fn8974(m, cr, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		goto P
	}
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(a4)
	if ad&1 != 0 {
		C = e
		k = e
		D = e
		i = a4
		goto f
	}
Q:
	q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if 0 < q {
		goto o
	}
	if q != 0 {
		aa = q
		goto p
	}
	ce = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if ce != 0 {
		goto o
	}
	aa = q
p:
	C = aa
	k = e
	D = e
	i = 0
	goto f
o:
	ae = b + 24
	cv = m.G0
	t = cv - 16
	m.G0 = t
	if ae != 0 {
		goto R
	}
S:
	m.G0 = t + 16
	cf = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	C = q
	k = cf
	D = cg
	i = 1
	goto f
a:
	return 0
P:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if (ad|cu)&1 == 0 {
		goto Q
	}
	aa = e
	goto p
R:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	cw = Fn27713(m, 0, 1000, t+8)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(t)+8))
	aI = 1000000000
	aJ = base.I64_div_u_s(aH, aI)
	*(*int64)(unsafe.Add(a, uint32(ae))) = aJ
	cx = base.I32_div_u_s(base.I32_wrap_i64(aH-aJ*aI), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = base.I64_extend_i32_u(cx)
	goto S
I:
	af = l3
	goto J
h:
	cc = 0
	if cc < Y {
		goto T
	}
	cd = cc
U:
	Z = cd
	goto e
q:
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	dE = Fn8974(m, dD, 1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE != 0 {
		Y = aG
		goto h
	}
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(dG)
	Y = aG
	goto h
V:
	if 0 < j {
		goto W
	}
	if l0 == 0 {
		goto c
	}
	if s == 0 {
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if dC != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
c:
	if r&1 == 0 {
		Y = j
		goto h
	}
	aG = j
	goto q
g:
	Fn14946(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if l0 != 0 {
		goto X
	}
	cO = Fn13495(m, a5, l2, af)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	g = cO
r:
	if i != 0 {
		goto Y
	}
	h = aL
	n = aM
Z:
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if f != 0 {
		goto aa
	}
	d = base.B2i32(g <= 0)
b:
	if g <= 0 {
		goto ab
	}
	if d == 0 {
		j = g
		goto i
	}
	if r&1 != 0 {
		goto ac
	}
	switch d - 2 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
		X = ah
	}
j:
	if X != 0 {
		aK = l
		aL = h
		ah = 1
		aM = n
		aN = G
		goto K
	}
	j = g
i:
	goto V
L:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	cz = Fn27713(m, 0, 1000, u+8)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(u)+8))
	aP = 1000000000
	aQ = base.I64_div_u_s(aO, aP)
	*(*int64)(unsafe.Add(a, uint32(ai))) = aQ
	cA = base.I32_div_u_s(base.I32_wrap_i64(aO-aQ*aP), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = base.I64_extend_i32_u(cA)
	goto M
N:
	aS = ab - k
	if ab < k {
		goto af
	}
	F = aS
ag:
	if aR != E {
		l = F
		G = E
		goto g
	}
	ci = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if F <= ci {
		l = F
		G = E
		goto g
	}
	goto O
af:
	F = aS + 1000000
	goto ag
X:
	a6 = Fn13492(m, a5, l2, af)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a7 == 0 {
		g = a6
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if cJ == 0 {
		g = a6
		goto r
	}
	cK = Fn9279(m, l1, 3)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+64)))
	cN = cM | 8
	*(*uint16)(unsafe.Add(a, uint32(l1)+64)) = uint16(cN)
	j = 0
	goto i
Y:
	ac = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aT = ac - l
	cQ = base.B2i32(ac < l)
	if ac < l {
		goto ah
	}
	aU = aT
ai:
	cj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	h = cj - G - base.I64_extend_i32_u(cQ)
	n = aU
	goto Z
ah:
	aU = aT + 1000000
	goto ai
aa:
	if 0 < g {
		aj = 0
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if cR != 0 {
		goto aj
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+124))
	switch a8 - 1 {
	case 0:
		aj = a8
		goto k
	case 1:
		goto l
	default:
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if a9 == 3 {
		goto ak
	}
	bd = a9
al:
	if bd == 2 {
		goto am
	}
an:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bh = c1 - 4
	if uint32(bh) < 5 {
		goto ao
	}
s:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+72)))
	if c2&2 == 0 {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+304))
	if c3 != 0 {
		goto l
	}
	d = 6
	goto b
k:
	d = aj
	goto b
aj:
	d = 1
	goto b
ao:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[1]))))
	aj = c4
	goto k
l:
	d = 5
	goto b
ak:
	H = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cS = Fn14235(m, H, 1)
	a = m.M
	if cS != 0 {
		goto ap
	}
	cT = Fn14235(m, H, 2)
	a = m.M
	if cT != 0 {
		goto aq
	}
	cU = Fn14235(m, H, 4)
	a = m.M
	if cU != 0 {
		goto ar
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if cV != 0 {
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bd = cW
	goto al
ap:
	d = 2
	goto b
aq:
	d = 3
	goto b
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if ba == 3 {
		goto as
	}
	bb = 5
at:
	if ba == 2 {
		goto au
	}
	bc = bb
av:
	d = bc
	goto b
as:
	bb = 8
	goto at
au:
	bc = 7
	goto av
am:
	I = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cX = Fn14235(m, I, 2)
	a = m.M
	if cX != 0 {
		goto aw
	}
	cY = Fn14235(m, I, 1)
	a = m.M
	if cY != 0 {
		goto ax
	}
	cZ = Fn14235(m, I, 4)
	a = m.M
	if cZ != 0 {
		goto ay
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c0 != 0 {
		goto s
	}
	goto an
aw:
	d = 3
	goto b
ax:
	d = 2
	goto b
ay:
	be = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if be == 3 {
		goto az
	}
	bf = 5
aA:
	if be == 2 {
		goto aB
	}
	bg = bf
aC:
	d = bg
	goto b
az:
	bf = 8
	goto aA
aB:
	bg = 7
	goto aC
ab:
	ak = Fn565(m, l1, g, 0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = base.B2i32(d == 2)
	if d == 2 {
		goto aD
	}
	bi = ak
aE:
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	c7 = base.B2i32(al == 6)
	if al == 6 {
		goto aF
	}
	bj = ak
aG:
	if l0 != 0 {
		goto aH
	}
	J = ak
aI:
	c8 = base.B2i32(d == 3)
	if d == 3 {
		goto aJ
	}
	bk = J
aK:
	if al == 6 {
		goto aL
	}
	bl = J
aM:
	if l0 != 0 {
		goto aN
	}
	am = bl
aO:
	if l0 != 0 {
		goto aP
	}
aQ:
	if base.B2i32(r == ag)|base.B2i32(s != ag) != 0 {
		j = g
		goto i
	}
	if am == 0 {
		aG = g
		goto q
	}
	bo = i & base.B2i32(uint64(h) < 2147483)
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if l0 != 0 {
		goto aR
	}
	dj = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+46)) = uint16(dj)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bp
	if d == 2 {
		goto aS
	}
	bB = 514
aT:
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bB)
	if bo != 0 {
		goto aU
	}
	as = -1
aV:
	p = 1
	at = b + 40
	O = at
	P = 1
aW:
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 0 <= bC {
		goto aX
	}
	if uint32(P) < uint32(p) {
		goto t
	}
aY:
	dn = Fn12024(m, at, p, as)
	a = m.M
u:
	X = p
	goto j
aD:
	bi = 1
	goto aE
aF:
	bj = bi
	goto aG
aH:
	J = bj
	goto aI
aJ:
	bk = 1
	goto aK
aL:
	bl = bk
	goto aM
aN:
	am = J
	goto aO
aP:
	bm = 0
	if am != 0 {
		an = bm
		goto v
	}
	if 4294967293 < uint32(d-4) {
		an = bm
		goto v
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	da = Fn13478(m, c9)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da != 0 {
		goto aZ
	}
	bn = 8
a0:
	an = bn
v:
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+64)))
	dd = dc&65527 | an
	*(*uint16)(unsafe.Add(a, uint32(l1)+64)) = uint16(dd)
	goto aQ
aZ:
	bn = 0
	goto a0
aR:
	de = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+46)) = uint16(de)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bp
	if d == 3 {
		goto a1
	}
	bq = 513
a2:
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bq)
	if bo != 0 {
		goto a3
	}
	ao = -1
a4:
	o = 1
	ap = b + 40
	K = ap
	L = 1
a5:
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if 0 <= br {
		goto a6
	}
	if uint32(L) < uint32(o) {
		goto w
	}
a7:
	di = Fn12024(m, ap, o, ao)
	a = m.M
x:
	X = o
	goto j
a1:
	bq = 514
	goto a2
a3:
	aV = 1000
	ck = base.I64_div_s(n, aV)
	ao = base.I32_wrap_i64(h*aV + ck)
	goto a4
w:
	K = K + 8
	L = L + 1
	goto a5
y:
	if bs == bt {
		goto a7
	}
	v = Fn27977(m, 8)
	a = m.M
	if v != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 48
	goto x
a6:
	bs = Fn12031(m, br)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(o) <= uint32(L) {
		goto y
	}
	if bs != bt {
		goto y
	}
	goto w
a8:
	N = 0
	bu = o
a9:
	bv = N + v
	aW = *(*int64)(unsafe.Add(a, uint32(ap+N)))
	*(*int64)(unsafe.Add(a, uint32(bv))) = aW
	bw = base.I32_wrap_i64(aW)
	if 0 <= bw {
		goto ba
	}
bb:
	bx = bu - 1
	if bx != 0 {
		N = N + 8
		bu = bx
		goto a9
	}
	dg = Fn12024(m, v, o, ao)
	a = m.M
	aq = v + 6
	ar = b + 46
	by = 1
bc:
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(dh)
	bz = 8
	bA = by - 1
	if bA != 0 {
		aq = aq + bz
		ar = ar + bz
		by = bA
		goto bc
	}
	Fn27978(m, v)
	a = m.M
	goto x
ba:
	df = Fn12031(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv))) = df
	goto bb
aS:
	bB = 513
	goto aT
aU:
	aX = 1000
	cl = base.I64_div_s(n, aX)
	as = base.I32_wrap_i64(h*aX + cl)
	goto aV
t:
	O = O + 8
	P = P + 1
	goto aW
z:
	if bD == bE {
		goto aY
	}
	w = Fn27977(m, 8)
	a = m.M
	if w != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 48
	goto u
aX:
	bD = Fn12031(m, bC)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(p) <= uint32(P) {
		goto z
	}
	if bD != bE {
		goto z
	}
	goto t
bd:
	Q = 0
	bF = p
be:
	bG = Q + w
	aY = *(*int64)(unsafe.Add(a, uint32(at+Q)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = aY
	bH = base.I32_wrap_i64(aY)
	if 0 <= bH {
		goto bf
	}
bg:
	bI = bF - 1
	if bI != 0 {
		Q = Q + 8
		bF = bI
		goto be
	}
	dl = Fn12024(m, w, p, as)
	a = m.M
	au = w + 6
	av = b + 46
	bJ = 1
bh:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(dm)
	bK = 8
	bL = bJ - 1
	if bL != 0 {
		au = au + bK
		av = av + bK
		bJ = bL
		goto bh
	}
	Fn27978(m, w)
	a = m.M
	goto u
bf:
	dk = Fn12031(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG))) = dk
	goto bg
d:
	X = ah
	goto j
ac:
	bM = i & base.B2i32(uint64(h) < 2147483)
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if l0 != 0 {
		goto bi
	}
	dt = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+46)) = uint16(dt)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bN
	if d == 2 {
		goto bj
	}
	bZ = 514
bk:
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bZ)
	aA = b + 40
	z = 1
	if bM != 0 {
		goto bl
	}
	aB = -1
bm:
	U = aA
	V = 1
bn:
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 0 <= b0 {
		goto bo
	}
	if uint32(V) < uint32(z) {
		goto A
	}
bp:
	dx = Fn12024(m, aA, z, aB)
	a = m.M
B:
	goto d
bi:
	do = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+46)) = uint16(do)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bN
	if d == 3 {
		goto bq
	}
	bO = 513
br:
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bO)
	aw = b + 40
	x = 1
	if bM != 0 {
		goto bs
	}
	ax = -1
bt:
	R = aw
	S = 1
bu:
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 0 <= bP {
		goto bv
	}
	if uint32(S) < uint32(x) {
		goto C
	}
bw:
	ds = Fn12024(m, aw, x, ax)
	a = m.M
D:
	goto d
bq:
	bO = 514
	goto br
bs:
	aZ = 1000
	cm = base.I64_div_s(n, aZ)
	ax = base.I32_wrap_i64(h*aZ + cm)
	goto bt
C:
	R = R + 8
	S = S + 1
	goto bu
E:
	if bQ == bR {
		goto bw
	}
	y = Fn27977(m, 8)
	a = m.M
	if y != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 48
	goto D
bv:
	bQ = Fn12031(m, bP)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(x) <= uint32(S) {
		goto E
	}
	if bQ != bR {
		goto E
	}
	goto C
bx:
	T = 0
	bS = x
by:
	bT = T + y
	a0 = *(*int64)(unsafe.Add(a, uint32(aw+T)))
	*(*int64)(unsafe.Add(a, uint32(bT))) = a0
	bU = base.I32_wrap_i64(a0)
	if 0 <= bU {
		goto bz
	}
bA:
	bV = bS - 1
	if bV != 0 {
		T = T + 8
		bS = bV
		goto by
	}
	dq = Fn12024(m, y, x, ax)
	a = m.M
	ay = y + 6
	az = b + 46
	bW = 1
bB:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(dr)
	bX = 8
	bY = bW - 1
	if bY != 0 {
		ay = ay + bX
		az = az + bX
		bW = bY
		goto bB
	}
	Fn27978(m, y)
	a = m.M
	goto D
bz:
	dp = Fn12031(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT))) = dp
	goto bA
bj:
	bZ = 513
	goto bk
bl:
	a1 = 1000
	cn = base.I64_div_s(n, a1)
	aB = base.I32_wrap_i64(h*a1 + cn)
	goto bm
A:
	U = U + 8
	V = V + 1
	goto bn
F:
	if b1 == b2 {
		goto bp
	}
	A = Fn27977(m, 8)
	a = m.M
	if A != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 48
	goto B
bo:
	b1 = Fn12031(m, b0)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(z) <= uint32(V) {
		goto F
	}
	if b1 != b2 {
		goto F
	}
	goto A
bC:
	W = 0
	b3 = z
bD:
	b4 = W + A
	a2 = *(*int64)(unsafe.Add(a, uint32(aA+W)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = a2
	b5 = base.I32_wrap_i64(a2)
	if 0 <= b5 {
		goto bE
	}
bF:
	b6 = b3 - 1
	if b6 != 0 {
		W = W + 8
		b3 = b6
		goto bD
	}
	dv = Fn12024(m, A, z, aB)
	a = m.M
	aC = A + 6
	aD = b + 46
	b7 = 1
bG:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(dw)
	b8 = 8
	b9 = b7 - 1
	if b9 != 0 {
		aC = aC + b8
		aD = aD + b8
		b7 = b9
		goto bG
	}
	Fn27978(m, A)
	a = m.M
	goto B
bE:
	du = Fn12031(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4))) = du
	goto bF
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	goto d
W:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if ca == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	if aE == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(aE)))
	if B == 0 {
		goto c
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	if dy&1 == 0 {
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cb = dz + j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = cb
	aF = 0
	dA = *(*int32)(unsafe.Add(a, uint32(B)+20))
	Fn9234(m, aE, 7, aF, aF, aF, cb, dA)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto c
T:
	cd = Y
	goto U
H:
	dH = *(*int32)(unsafe.Add(a, _consts[3]))
	dI = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	Z = dI
	goto e
}
func Fn1650(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, B, C, ai, D, aj, r, E, ak, F, G, al, H, I, J, K int32
	var am, an, h, e, L, i, c, k, ao, N, ap, f, O, P, aq, ar int32
	var l, Q, as, t, b, at, au, av, aw, ax, ay, az, aA, R, aB, S int32
	var u, aC, v, aD, aE, aF, w, aG, s, d, T, aH, aI, aJ, aK, aL int32
	var U, aM, aN, aO, aP, V, aQ, n, aR, W, aS, aT, aU, aV, o, aW int32
	var X, aX, aY, aZ, Y, a0, a1, p, a2, Z, a3, a4, a5, a6, q, a7 int32
	var aa, a8, a9, ba, bb, bc, ab, ac, bd, be, j, bf, bg, ad, x, bh int32
	var bi, bj, ae, bk, af, y, bl, z, bm, bn, bo, bp, bq, br, bs, bt int32
	var A, bu int32
	var ag, ah int64
	_, _, _ = aI, bb, bn
	g = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(B) {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		h = g
		e = g
		goto b
	}
	r = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto o
	}
	switch E - 1 {
	case 0:
		h = g
		e = g
		goto b
	default:
	case 6:
		goto p
	}
	F = 1
	G = Fn9542(m, r, F)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if G != 0 {
		h = g
		e = G
		goto b
	}
	H = 9
	I = r
	J = F
	K = 27
q:
	Fn9525(m, H, J, 0, K, I)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return
b:
	L = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	k = Fn1629(m, aj-40, L)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if h != 0 {
		goto r
	}
	if e != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 1
c:
	m.G0 = c - -64
	return
o:
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	h = g
	e = an
	goto b
n:
	C = 1
	Fn9524(m, 0, C)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		D = 0
		H = C
		I = D
		J = g
		K = D
		goto q
	}
a:
	return
p:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	h = ak
	e = g
	goto b
f:
	Fn9438(m, A)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto c
r:
	N = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if N != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 2
	goto c
t:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+16))
	f = ap
	O = L
	P = N
v:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aq&4 != 0 {
		goto w
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = ar
	Q = f + 24
x:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if as == 0 {
		goto d
	}
	t = 0
	b = Fn9459(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn9626(m, f, t, t, t, b, i+-40)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if aA == 25637016 {
		goto z
	}
A:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u != 0 {
		goto B
	}
C:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	if l == 0 {
		goto F
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Y == 0 {
		goto k
	}
	a0 = Fn27955(m, l+16)
	a = m.M
	if a0 != Y {
		goto k
	}
	bb = Fn11285(m, k, l, i+-16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
d:
	ab = P - 1
	if ab != 0 {
		f = Q
		O = l
		P = ab
		goto v
	}
	goto u
w:
	l = O
	Q = f + 16
	goto x
y:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	Fn9532(m, 1, 8578875, i+-48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = az
	goto f
z:
	R = Fn9469(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, R, S, int32(156))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	goto A
B:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aC + 1
	goto C
D:
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
	goto E
F:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aE == 6 {
		goto G
	}
	w = Fn11641(m, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	s = w
	d = w
H:
	T = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if T == 0 {
		goto l
	}
	aH = Fn27955(m, s+16)
	a = m.M
	if aH != T {
		goto l
	}
	aI = Fn11285(m, k, s, i+-16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aK&64 != 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aL - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto d
	}
	Fn9438(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	W = aR - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W == 0 {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aT&-1008 != 0 {
		goto g
	}
	Fn11207(m, n)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
g:
	Fn9622(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	X = aW - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X == 0 {
		goto J
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aY&-1008 != 0 {
		goto h
	}
	Fn11207(m, o)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	A = b
	goto f
G:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	s = aF
	d = 0
	goto H
l:
	Fn9533(m, 1, 8546775, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aO&64 != 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	V = aP - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto e
	}
	Fn9438(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto e
I:
	Fn11591(m, n)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto g
J:
	Fn11591(m, o)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto h
k:
	Fn9533(m, 1, 8546775, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z == 0 {
		goto K
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a4&-1008 != 0 {
		goto i
	}
	Fn11207(m, p)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
i:
	Fn9622(m, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	aa = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa == 0 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a9&-1008 != 0 {
		goto j
	}
	Fn11207(m, q)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	A = b
	goto f
K:
	Fn11591(m, p)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto i
L:
	Fn11591(m, q)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto j
s:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ac == 0 {
		goto m
	}
	bd = Fn27955(m, e+16)
	a = m.M
	if bd != ac {
		goto m
	}
	j = Fn9459(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bg&64 != 0 {
		goto M
	}
	ad = 262
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	x = 0
	bh = Fn9626(m, i+-40, x, x, x, j, i+-20)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	Fn9532(m, 1, 8579274, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn9438(m, j)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn9438(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
m:
	Fn9533(m, 1, 8826132, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto c
M:
	ad = 6
	goto N
O:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if bj == 25637016 {
		goto P
	}
Q:
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if y != 0 {
		goto R
	}
S:
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if z != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	bn = Fn11285(m, k, e, i+-16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 2
	goto c
P:
	ae = Fn9469(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryCopy(m, ae, af, int32(156))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	goto Q
R:
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bl + 1
	goto S
T:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bm + 1
	goto U
}
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gp, pn, b, cE, v, j, gq, w, at, cF, cG, po, x, gr, au, pp int32
	var cH, aN, l, cI, gs, aO, pq, cJ, cK, gt, cL, aP, gu, cM, gv, gw int32
	var pr, gx, gy, Q, ps, gz, gA, gB, cN, gC, pt, cO, pu, pv, gD, gE int32
	var gF, gG, pw, gH, gI, px, cP, gJ, gK, cQ, aQ, gL, gM, aR, gN, gO int32
	var gP, R, cR, cS, gQ, aS, cT, py, gR, gS, av, gT, aT, gU, n, cU int32
	var gV, cV, S, k, e, cW, pz, y, gW, aw, pA, cX, aU, o, cY, gX int32
	var aV, pB, cZ, c0, gY, c1, aW, gZ, c2, g0, g1, pC, g2, g3, T, pD int32
	var g4, g5, g6, c3, g7, pE, c4, pF, pG, g8, g9, ha, hb, pH, hc, hd int32
	var pI, c5, he, hf, c6, aX, hg, hh, aY, hi, hj, hk, U, c7, c8, hl int32
	var aZ, c9, pJ, a0, da, hm, hn, a1, a2, V, pK, ho, hp, ax, pL, db int32
	var hq, hr, z, g, hs, c, ht, pM, pN, a3, hu, hv, dc, dd, hw, a4 int32
	var pO, hx, hy, pP, pQ, de, pR, A, hz, ay, pS, df, a5, p, dg, hA int32
	var a6, pT, dh, di, hB, dj, a7, hC, dk, hD, hE, pU, hF, hG, W, pV int32
	var hH, hI, hJ, dl, hK, pW, dm, pX, pY, hL, hM, hN, hO, pZ, hP, hQ int32
	var p0, dn, hR, hS, do, a8, hT, hU, a9, hV, hW, hX, X, dp, dq, hY int32
	var ba, dr, ds, hZ, dt, h0, bb, p1, h1, h2, p2, du, p3, h3, p4, h4 int32
	var Y, dv, h5, h6, h7, f, Z, h8, dw, h9, ia, p5, B, ib, az, p6 int32
	var dx, bc, q, dy, ic, bd, p7, dz, dA, id, dB, be, ie, dC, ig, ih int32
	var p8, ii, ij, aa, p9, ik, il, im, dD, in, qa, dE, qb, qc, io, ip int32
	var iq, ir, qd, is, it, qe, dF, iu, iv, dG, bf, iw, ix, bg, iy, iz int32
	var iA, ab, dH, dI, iB, bh, dJ, qf, qg, bi, dK, iC, iD, bj, bk, ac int32
	var qh, iE, iF, aA, qi, dL, iG, iH, C, h, iI, d, iJ, qj, qk, dM int32
	var dN, iK, dO, dP, iL, iM, ql, D, iN, aB, qm, dQ, bl, r, dR, iO int32
	var bm, qn, dS, dT, iP, dU, bn, iQ, dV, iR, iS, qo, iT, iU, ad, qp int32
	var iV, iW, iX, dW, iY, qq, dX, qr, qs, iZ, i0, i1, i2, qt, i3, i4 int32
	var qu, dY, i5, i6, dZ, bo, i7, i8, bp, i9, ja, jb, ae, d0, d1, jc int32
	var bq, d2, qv, d3, qw, E, jd, aC, qx, d4, br, s, d5, je, bs, qy int32
	var d6, d7, jf, d8, bt, jg, d9, jh, ji, qz, jj, jk, af, qA, jl, jm int32
	var jn, ea, jo, qB, eb, qC, qD, jp, jq, jr, js, qE, jt, ju, qF, ec int32
	var jv, jw, ed, bu, jx, jy, bv, jz, jA, jB, ag, ee, ef, jC, bw, eg int32
	var qG, jD, qH, F, jE, aD, qI, eh, bx, t, ei, jF, by, qJ, ej, ek int32
	var jG, el, bz, jH, em, jI, jJ, qK, jK, jL, ah, qL, jM, jN, jO, en int32
	var jP, qM, eo, qN, qO, jQ, jR, jS, jT, qP, jU, jV, qQ, ep, jW, jX int32
	var eq, bA, jY, jZ, bB, j0, j1, j2, ai, er, es, j3, bC, et, qR, j4 int32
	var qS, eu, qT, G, j5, aE, qU, ev, bD, u, ew, j6, bE, qV, ex, ey int32
	var j7, ez, bF, j8, eA, j9, ka, qW, kb, kc, aj, qX, kd, ke, kf, eB int32
	var kg, qY, eC, qZ, q0, kh, ki, kj, kk, q1, kl, km, q2, eD, kn, ko int32
	var eE, bG, kp, kq, bH, kr, ks, kt, ak, eF, eG, ku, bI, eH, kv, bJ int32
	var kw, q3, i int32
	var bK, kx, bL, aF, ky, kz, kA, kB, kC, kD, bM, kE, eI, eJ, q4, kF int64
	var q5, eK, kG, eL, kH, kI, eM, eN, kJ, al, kK, bN, kL, kM, kN, kO int64
	var kP, bO, eO, kQ, kR, kS, kT, kU, bP, kV, kW, kX, kY, eP, kZ, k0 int64
	var k1, eQ, eR, k2, bQ, k3, eS, eT, k4, eU, k5, k6, k7, bR, k8, bS int64
	var aG, k9, la, lb, lc, ld, le, bT, lf, eV, eW, q6, lg, q7, eX, lh int64
	var eY, li, lj, eZ, e0, lk, am, ll, bU, lm, ln, lo, lp, lq, bV, e1 int64
	var lr, ls, lt, lu, lv, bW, lw, lx, ly, lz, e2, lA, lB, lC, e3, e4 int64
	var lD, bX, lE, e5, e6, lF, e7, lG, lH, lI, bY, lJ, bZ, aH, lK, lL int64
	var lM, lN, lO, lP, b0, lQ, e8, e9, q8, lR, q9, fa, lS, fb, lT, lU int64
	var fc, fd, lV, an, lW, b1, lX, lY, lZ, l4, l5, b2, fe, l6, l7, l8 int64
	var l9, ma, b3, mb, mc, md, me, ff, mf, mg, mh, fg, fh, mi, b4, mj int64
	var fi, fj, mk, fk, ml, mm, mn, b5, mo, b6, aI, mp, mq, mr, ms, mt int64
	var mu, b7, mv, fl, fm, ra, mw, rb, fn, mx, fo, my, mz, fp, fq, mA int64
	var ao, mB, b8, mC, mD, mE, mF, mG, b9, fr, mH, mI, mJ, mK, mL, ca int64
	var mM, mN, mO, mP, fs, mQ, mR, mS, ft, fu, mT, cb, mU, fv, fw, mV int64
	var fx, mW, mX, mY, cc, mZ, cd, aJ, m0, m1, m2, m3, m4, m5, ce, m6 int64
	var fy, fz, rc, m7, rd, fA, m8, fB, m9, na, fC, fD, nb, ap, nc, cf int64
	var nd, ne, nf, ng, nh, cg, fE, ni, nj, nk, nl, nm, ch, nn, no, np int64
	var nq, fF, nr, ns, nt, fG, fH, nu, ci, nv, fI, fJ, nw, fK, nx, ny int64
	var nz, cj, nA, ck, aK, nB, nC, nD, nE, nF, nG, cl, nH, fL, fM, re int64
	var nI, rf, fN, nJ, fO, nK, nL, fP, fQ, nM, aq, nN, cm, nO, nP, nQ int64
	var nR, nS, cn, fR, nT, nU, nV, nW, nX, co, nY, nZ, n0, n1, fS, n2 int64
	var n3, n4, fT, fU, n5, cp, n6, fV, fW, n7, fX, n8, n9, oa, cq, ob int64
	var cr, aL, oc, od, oe, of, og, oh, cs, oi, fY, fZ, rg, oj, rh, f0 int64
	var ok, f1, ol, om, f2, f3, on, ar, oo, ct, op, oq, or, os, ot, cu int64
	var f4, ou, ov, ow, ox, oy, cv, oz, oA, oB, oC, f5, oD, oE, oF, f6 int64
	var f7, oG, cw, oH, f8, f9, oI, ga, oJ, oK, oL, cx, oM, cy, aM, oN int64
	var oO, oP, oQ, oR, oS, cz, oT, gb, gc, ri, oU, rj, gd, oV, ge, oW int64
	var oX, gf, gg, oY, as, oZ, cA, o0, o1, o2, o3, o4, cB, gh, o5, o6 int64
	var o7, o8, o9, cC, pa, pb, pc, pd, gi, pe, pf, pg, gj, gk, ph, cD int64
	var pi, gl, gm, pj, gn, pk, pl, pm int64
	var H, I, J, K, L, N, O, P float64
	gp = 0
	pn = m.G0
	b = pn - 128
	m.G0 = b
	cE = l1 + 32
	v = l2
	j = gp
aq:
	gq = j + b
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 9 < uint32((w-48)&255) {
		goto ar
	}
	if j != 128 {
		goto as
	}
	at = 128
at:
	cF = v + 1
	if uint32(cF) < uint32(l3) {
		v = cF
		j = at
		goto aq
	}
	cG = 0
	bK = 0
	po = m.G0
	x = po - 32
	m.G0 = x
	gr = b + at
	if at == cG {
		aN = b
		l = b
		goto q
	}
	au = b
au:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if pp != 48 {
		aN = au
		l = au
		goto q
	}
	cH = au + 1
	if uint32(cH) < uint32(gr) {
		au = cH
		goto au
	}
	aN = cH
	l = b
q:
	cI = gr - aN
	gs = l + cI - 1
	if cI < 2 {
		cK = gs
		goto r
	}
	aO = gs
av:
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if pq != 48 {
		cK = aO
		goto r
	}
	cJ = aO - 1
	if uint32(l) < uint32(cJ) {
		aO = cJ
		goto av
	}
	cK = cJ
r:
	gt = cK - l
	cL = gt + 1
	if cL == 0 {
		H = float64(0)
		goto d
	}
	aP = cG + cI
	if 309 < aP {
		H = math.Float64frombits(uint64(0x7ff0000000000000))
		goto d
	}
	if aP < -323 {
		H = float64(0)
		goto d
	}
	gu = 2
	kx = bK
	cM = 0
	gv = (at+cG+b)<<(uint(gu)%32) - aN<<(uint(gu)%32) - 4
aw:
	gw = cM + l
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	bL = kx*10 + base.I64_extend_i32_u(pr-48)&255
	gx = gv - 4
	gy = 1
	Q = cM + gy
	if uint32(l+cL) <= uint32(gw+gy) {
		goto ax
	}
	if uint64(bL) < 1844674407370955161 {
		kx = bL
		cM = Q
		gv = gx
		goto aw
	}
ax:
	if Q != cL {
		goto ay
	}
	aF = bL
	ky = bK
az:
	gz = aP - Q
	if aF == 0 {
		goto aA
	}
	if aF < 0 {
		bM = bK
		goto s
	}
	kz = bK
	kA = aF
aB:
	kB = 1
	kC = kz + kB
	kD = kA << (uint(kB) % 64)
	if 0 <= kD {
		kz = kC
		kA = kD
		goto aB
	}
	bM = kC
s:
	if gz < -348 {
		H = float64(0)
		goto d
	}
	kE = bM & 4294967295
	eI = ky << (uint(kE) % 64)
	eJ = aF << (uint(kE) % 64)
	gA = base.I32_wrap_i64(bM)
	gB = 8
	cN = x + gB
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = gC
	pt = base.I32_div_s(gz+348, gB)
	cO = pt << 4
	pu = int32(*(*int16)(unsafe.Add(a, uint32(cO)+uint32(_consts[4]))))
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = pu
	q4 = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(cN))) = q4
	pv = int32(*(*int16)(unsafe.Add(a, uint32(cO)+uint32(_consts[6]))))
	*(*int32)(unsafe.Add(a, uint32(x+28))) = pv
	kF = *(*int64)(unsafe.Add(a, uint32(x)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(x)+28))
	gE = aP - gD
	if Q == gE {
		goto aC
	}
	gF = gE - Q
	if uint32(gF) <= 7 {
		goto aD
	}
	gH = gC
	eK = 0
aE:
	if 18-gt < gF {
		goto aF
	}
	kG = eI
aG:
	eL = 32
	kH = eK * (eJ & 4294967295)
	kI = 2147483648
	eM = eK*int64(uint64(eJ)>>(uint(eL)%64)) + int64(uint64(kH)>>(uint(eL)%64)) + int64(uint64(kH&kI+kI)>>(uint(eL)%64))
	eN = kG
	gI = gH - gA - -64
aH:
	px = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if eN == 0 {
		goto aI
	}
	kJ = 9
aJ:
	al = 32
	kK = int64(uint64(eM) >> (uint(al) % 64))
	bN = 4294967295
	kL = kF & bN
	kM = kK * kL
	kN = int64(uint64(kF) >> (uint(al) % 64))
	kO = eM & bN
	kP = kO * kN
	bO = int64(uint64(kM)>>(uint(al)%64)) + kK*kN + int64(uint64(kP)>>(uint(al)%64)) + int64(uint64(kM&bN+int64(uint64(kO*kL)>>(uint(al)%64))+kP&bN+2147483648)>>(uint(al)%64))
	if bO == 0 {
		goto aK
	}
	eO = 0
	if bO < eO {
		bP = eO
		goto t
	}
	kQ = eO
	kR = bO
aL:
	kS = 1
	kT = kQ + kS
	kU = kR << (uint(kS) % 64)
	if 0 <= kU {
		kQ = kT
		kR = kU
		goto aL
	}
	bP = kT
t:
	kV = bP & 4294967295
	kW = (kJ + eN) << (uint(kV) % 64)
	kX = bO << (uint(kV) % 64)
	cP = gI + px - base.I32_wrap_i64(bP)
	gJ = cP + 1202
	if uint32(gJ) <= uint32(cP+128) {
		goto aM
	}
	gK = 0
aN:
	cQ = cP - -64
	if -1086 < cQ {
		goto aO
	}
	aQ = gK
aP:
	if 3 < uint32(aQ) {
		goto aQ
	}
	gL = 4 - aQ
	kY = base.I64_extend_i32_u(gL)
	gM = gL + cQ
	eP = int64(uint64(kX) >> (uint(kY) % 64))
	kZ = kW>>(uint(kY)%64) + 9
	aR = 60
aR:
	gN = aR + gM
	k0 = base.I64_extend_i32_u(aR)
	k1 = -1
	eQ = int64(uint64(eP)>>(uint(k0)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(aR-1))%64)+kZ) <= uint64(eP&(k1<<(uint(k0)%64)^k1)<<3)))
	if 9007199254740992 <= uint64(eQ) {
		goto aS
	}
	bQ = eQ
	R = gN
aT:
	if 971 < R {
		H = math.Float64frombits(uint64(0x7ff0000000000000))
		goto d
	}
	if R < -1074 {
		H = float64(0)
		goto d
	}
	k3 = bQ & 4503599627370496
	if R == -1074 {
		goto u
	}
	if k3 != 0 {
		goto u
	}
	eS = bQ
	cR = R
aU:
	cS = cR - 1
	eT = eS << 1
	k4 = eS & 2251799813685248
	gQ = base.B2i32(k4 == 0)
	if cR < -1072 {
		aS = cS
		eU = eT
		cT = gQ
		goto v
	}
	if k4 == 0 {
		eS = eT
		cR = cS
		goto aU
	}
	aS = cS
	eU = eT
	cT = gQ
v:
	k5 = base.I64_extend_i32_u(aS+1075) << 52
	if cT&1 != 0 {
		goto aV
	}
	k6 = k5
aW:
	if aS == -1074 {
		goto aX
	}
	k7 = k5
aY:
	H = base.F64_reinterpret_i64(eU&4503599627370495 | k7)
d:
	m.G0 = x + 32
	py = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(py)
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = H
	i = cF
c:
	m.G0 = b + 128
	return i
ar:
	if w&255 != 46 {
		goto aZ
	}
	gR = v + 1
	if uint32(l3) <= uint32(gR) {
		goto w
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	if uint32((gS-58)&255) < 246 {
		goto w
	}
	av = v + 2
	gT = gS
	aT = j
a0:
	gU = 128
	if aT != gU {
		goto a1
	}
	n = gU
a2:
	if uint32(l3) <= uint32(av) {
		goto a3
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	gV = av + 1
	if uint32((cU-48)&255) < 10 {
		av = gV
		gT = cU
		aT = n
		goto a0
	}
	cV = cU
	S = b + n
	k = j - n
	e = gV - 1
a4:
	if cV&223 != 69 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = e
	a3 = e + 1
	if uint32(l3) <= uint32(a3) {
		goto a6
	}
	h3 = 0
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	switch p4 - 43 {
	case 0:
		h4 = h3
		goto x
	default:
		Y = a3
		dv = h3
	case 2:
		goto a7
	}
a8:
	if uint32(l3) <= uint32(Y) {
		goto y
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if uint32((h5-58)&255) < 246 {
		goto y
	}
	h6 = h5 - 48
	h7 = Y + 1
	if uint32(h7) < uint32(l3) {
		goto a9
	}
	dO = h6
ba:
	dP = S - b
	if dv != 0 {
		goto bb
	}
	iL = dO
bc:
	iM = iL + k
	cc = 0
	ql = m.G0
	D = ql - 32
	m.G0 = D
	iN = b + dP
	if dP == 0 {
		bl = b
		r = b
		goto z
	}
	aB = b
bd:
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if qm != 48 {
		bl = aB
		r = aB
		goto z
	}
	dQ = aB + 1
	if uint32(dQ) < uint32(iN) {
		aB = dQ
		goto bd
	}
	bl = dQ
	r = b
z:
	dR = iN - bl
	iO = r + dR - 1
	if dR < 2 {
		dT = iO
		goto A
	}
	bm = iO
be:
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if qn != 48 {
		dT = bm
		goto A
	}
	dS = bm - 1
	if uint32(r) < uint32(dS) {
		bm = dS
		goto be
	}
	dT = dS
A:
	iP = dT - r
	dU = iP + 1
	if dU == 0 {
		L = float64(0)
		goto e
	}
	bn = iM + dR
	if 309 < bn {
		L = math.Float64frombits(uint64(0x7ff0000000000000))
		goto e
	}
	if bn < -323 {
		L = float64(0)
		goto e
	}
	iQ = 2
	mZ = cc
	dV = 0
	iR = (dP+iM+b)<<(uint(iQ)%32) - bl<<(uint(iQ)%32) - 4
bf:
	iS = dV + r
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(iS))))
	cd = mZ*10 + base.I64_extend_i32_u(qo-48)&255
	iT = iR - 4
	iU = 1
	ad = dV + iU
	if uint32(r+dU) <= uint32(iS+iU) {
		goto bg
	}
	if uint64(cd) < 1844674407370955161 {
		mZ = cd
		dV = ad
		iR = iT
		goto bf
	}
bg:
	if ad != dU {
		goto bh
	}
	aJ = cd
	m0 = cc
bi:
	iV = bn - ad
	if aJ == 0 {
		goto bj
	}
	if aJ < 0 {
		ce = cc
		goto B
	}
	m1 = cc
	m2 = aJ
bk:
	m3 = 1
	m4 = m1 + m3
	m5 = m2 << (uint(m3) % 64)
	if 0 <= m5 {
		m1 = m4
		m2 = m5
		goto bk
	}
	ce = m4
B:
	if iV < -348 {
		L = float64(0)
		goto e
	}
	m6 = ce & 4294967295
	fy = m0 << (uint(m6) % 64)
	fz = aJ << (uint(m6) % 64)
	iW = base.I32_wrap_i64(ce)
	iX = 8
	dW = D + iX
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = iY
	qq = base.I32_div_s(iV+348, iX)
	dX = qq << 4
	qr = int32(*(*int16)(unsafe.Add(a, uint32(dX)+uint32(_consts[4]))))
	*(*int32)(unsafe.Add(a, uint32(dW)+8)) = qr
	rc = *(*int64)(unsafe.Add(a, uint32(dX)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(dW))) = rc
	qs = int32(*(*int16)(unsafe.Add(a, uint32(dX)+uint32(_consts[6]))))
	*(*int32)(unsafe.Add(a, uint32(D+28))) = qs
	m7 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(D)+28))
	i0 = bn - iZ
	if ad == i0 {
		goto bl
	}
	i1 = i0 - ad
	if uint32(i1) <= 7 {
		goto bm
	}
	i3 = iY
	fA = 0
bn:
	if 18-iP < i1 {
		goto bo
	}
	m8 = fy
bp:
	fB = 32
	m9 = fA * (fz & 4294967295)
	na = 2147483648
	fC = fA*int64(uint64(fz)>>(uint(fB)%64)) + int64(uint64(m9)>>(uint(fB)%64)) + int64(uint64(m9&na+na)>>(uint(fB)%64))
	fD = m8
	i4 = i3 - iW - -64
bq:
	qu = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if fD == 0 {
		goto br
	}
	nb = 9
bs:
	ap = 32
	nc = int64(uint64(fC) >> (uint(ap) % 64))
	cf = 4294967295
	nd = m7 & cf
	ne = nc * nd
	nf = int64(uint64(m7) >> (uint(ap) % 64))
	ng = fC & cf
	nh = ng * nf
	cg = int64(uint64(ne)>>(uint(ap)%64)) + nc*nf + int64(uint64(nh)>>(uint(ap)%64)) + int64(uint64(ne&cf+int64(uint64(ng*nd)>>(uint(ap)%64))+nh&cf+2147483648)>>(uint(ap)%64))
	if cg == 0 {
		goto bt
	}
	fE = 0
	if cg < fE {
		ch = fE
		goto C
	}
	ni = fE
	nj = cg
bu:
	nk = 1
	nl = ni + nk
	nm = nj << (uint(nk) % 64)
	if 0 <= nm {
		ni = nl
		nj = nm
		goto bu
	}
	ch = nl
C:
	nn = ch & 4294967295
	no = (nb + fD) << (uint(nn) % 64)
	np = cg << (uint(nn) % 64)
	dY = i4 + qu - base.I32_wrap_i64(ch)
	i5 = dY + 1202
	if uint32(i5) <= uint32(dY+128) {
		goto bv
	}
	i6 = 0
bw:
	dZ = dY - -64
	if -1086 < dZ {
		goto bx
	}
	bo = i6
by:
	if 3 < uint32(bo) {
		goto bz
	}
	i7 = 4 - bo
	nq = base.I64_extend_i32_u(i7)
	i8 = i7 + dZ
	fF = int64(uint64(np) >> (uint(nq) % 64))
	nr = no>>(uint(nq)%64) + 9
	bp = 60
bA:
	i9 = bp + i8
	ns = base.I64_extend_i32_u(bp)
	nt = -1
	fG = int64(uint64(fF)>>(uint(ns)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(bp-1))%64)+nr) <= uint64(fF&(nt<<(uint(ns)%64)^nt)<<3)))
	if 9007199254740992 <= uint64(fG) {
		goto bB
	}
	ci = fG
	ae = i9
bC:
	if 971 < ae {
		L = math.Float64frombits(uint64(0x7ff0000000000000))
		goto e
	}
	if ae < -1074 {
		L = float64(0)
		goto e
	}
	nv = ci & 4503599627370496
	if ae == -1074 {
		goto D
	}
	if nv != 0 {
		goto D
	}
	fI = ci
	d0 = ae
bD:
	d1 = d0 - 1
	fJ = fI << 1
	nw = fI & 2251799813685248
	jc = base.B2i32(nw == 0)
	if d0 < -1072 {
		bq = d1
		fK = fJ
		d2 = jc
		goto E
	}
	if nw == 0 {
		fI = fJ
		d0 = d1
		goto bD
	}
	bq = d1
	fK = fJ
	d2 = jc
E:
	nx = base.I64_extend_i32_u(bq+1075) << 52
	if d2&1 != 0 {
		goto bE
	}
	ny = nx
bF:
	if bq == -1074 {
		goto bG
	}
	nz = nx
bH:
	L = base.F64_reinterpret_i64(fK&4503599627370495 | nz)
e:
	m.G0 = D + 32
	qv = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(qv)
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = L
	i = l3
	goto c
as:
	*(*uint8)(unsafe.Add(a, uint32(gq))) = uint8(w)
	at = j + 1
	goto at
ay:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(Q+l))))
	aF = bL + base.I64_extend_i32_u(base.B2i32(52 < uint32(ps)))
	ky = 4
	goto az
aA:
	bM = 64
	goto s
aC:
	eM = eJ
	eN = eI
	gI = 0 - gA
	goto aH
aD:
	gG = gx - gD<<2
	q5 = int64(*(*uint32)(unsafe.Add(a, uint32(gG)+uint32(_consts[7]))))
	pw = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[8])))
	gH = pw
	eK = q5
	goto aE
aF:
	kG = eI + 4
	goto aG
aI:
	kJ = 8
	goto aJ
aK:
	bP = 64
	goto t
aM:
	gK = gJ
	goto aN
aO:
	aQ = 53
	goto aP
aQ:
	gM = cQ
	eP = kX
	kZ = kW
	aR = 64 - aQ
	goto aR
aS:
	eR = eQ
	gO = gN
bI:
	gP = gO + 1
	k2 = int64(uint64(eR) >> 1)
	if 18014398509481983 < uint64(eR) {
		eR = k2
		gO = gP
		goto bI
	}
	bQ = k2
	R = gP
	goto aT
u:
	aS = R
	eU = bQ
	cT = base.B2i32(k3 == 0)
	goto v
aV:
	k6 = 0
	goto aW
aX:
	k7 = k6
	goto aY
y:
	j4 = Y - 1
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	eu = S - b
	cx = 0
	qT = m.G0
	G = qT - 32
	m.G0 = G
	j5 = b + eu
	if eu == 0 {
		bD = b
		u = b
		goto F
	}
	aE = b
bJ:
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if qU != 48 {
		bD = aE
		u = aE
		goto F
	}
	ev = aE + 1
	if uint32(ev) < uint32(j5) {
		aE = ev
		goto bJ
	}
	bD = ev
	u = b
F:
	ew = j5 - bD
	j6 = u + ew - 1
	if ew < 2 {
		ey = j6
		goto G
	}
	bE = j6
bK:
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if qV != 48 {
		ey = bE
		goto G
	}
	ex = bE - 1
	if uint32(u) < uint32(ex) {
		bE = ex
		goto bK
	}
	ey = ex
G:
	j7 = ey - u
	ez = j7 + 1
	if ez == 0 {
		P = float64(0)
		goto f
	}
	bF = k + ew
	if 309 < bF {
		P = math.Float64frombits(uint64(0x7ff0000000000000))
		goto f
	}
	if bF < -323 {
		P = float64(0)
		goto f
	}
	j8 = 2
	oM = cx
	eA = 0
	j9 = (eu+k+b)<<(uint(j8)%32) - bD<<(uint(j8)%32) - 4
bL:
	ka = eA + u
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(ka))))
	cy = oM*10 + base.I64_extend_i32_u(qW-48)&255
	kb = j9 - 4
	kc = 1
	aj = eA + kc
	if uint32(u+ez) <= uint32(ka+kc) {
		goto bM
	}
	if uint64(cy) < 1844674407370955161 {
		oM = cy
		eA = aj
		j9 = kb
		goto bL
	}
bM:
	if aj != ez {
		goto bN
	}
	aM = cy
	oN = cx
bO:
	kd = bF - aj
	if aM == 0 {
		goto bP
	}
	if aM < 0 {
		cz = cx
		goto H
	}
	oO = cx
	oP = aM
bQ:
	oQ = 1
	oR = oO + oQ
	oS = oP << (uint(oQ) % 64)
	if 0 <= oS {
		oO = oR
		oP = oS
		goto bQ
	}
	cz = oR
H:
	if kd < -348 {
		P = float64(0)
		goto f
	}
	oT = cz & 4294967295
	gb = oN << (uint(oT) % 64)
	gc = aM << (uint(oT) % 64)
	ke = base.I32_wrap_i64(cz)
	kf = 8
	eB = G + kf
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(eB)+12)) = kg
	qY = base.I32_div_s(kd+348, kf)
	eC = qY << 4
	qZ = int32(*(*int16)(unsafe.Add(a, uint32(eC)+uint32(_consts[4]))))
	*(*int32)(unsafe.Add(a, uint32(eB)+8)) = qZ
	ri = *(*int64)(unsafe.Add(a, uint32(eC)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(eB))) = ri
	q0 = int32(*(*int16)(unsafe.Add(a, uint32(eC)+uint32(_consts[6]))))
	*(*int32)(unsafe.Add(a, uint32(G+28))) = q0
	oU = *(*int64)(unsafe.Add(a, uint32(G)+8))
	kh = *(*int32)(unsafe.Add(a, uint32(G)+28))
	ki = bF - kh
	if aj == ki {
		goto bR
	}
	kj = ki - aj
	if uint32(kj) <= 7 {
		goto bS
	}
	kl = kg
	gd = 0
bT:
	if 18-j7 < kj {
		goto bU
	}
	oV = gb
bV:
	ge = 32
	oW = gd * (gc & 4294967295)
	oX = 2147483648
	gf = gd*int64(uint64(gc)>>(uint(ge)%64)) + int64(uint64(oW)>>(uint(ge)%64)) + int64(uint64(oW&oX+oX)>>(uint(ge)%64))
	gg = oV
	km = kl - ke - -64
bW:
	q2 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if gg == 0 {
		goto bX
	}
	oY = 9
bY:
	as = 32
	oZ = int64(uint64(gf) >> (uint(as) % 64))
	cA = 4294967295
	o0 = oU & cA
	o1 = oZ * o0
	o2 = int64(uint64(oU) >> (uint(as) % 64))
	o3 = gf & cA
	o4 = o3 * o2
	cB = int64(uint64(o1)>>(uint(as)%64)) + oZ*o2 + int64(uint64(o4)>>(uint(as)%64)) + int64(uint64(o1&cA+int64(uint64(o3*o0)>>(uint(as)%64))+o4&cA+2147483648)>>(uint(as)%64))
	if cB == 0 {
		goto bZ
	}
	gh = 0
	if cB < gh {
		cC = gh
		goto I
	}
	o5 = gh
	o6 = cB
b0:
	o7 = 1
	o8 = o5 + o7
	o9 = o6 << (uint(o7) % 64)
	if 0 <= o9 {
		o5 = o8
		o6 = o9
		goto b0
	}
	cC = o8
I:
	pa = cC & 4294967295
	pb = (oY + gg) << (uint(pa) % 64)
	pc = cB << (uint(pa) % 64)
	eD = km + q2 - base.I32_wrap_i64(cC)
	kn = eD + 1202
	if uint32(kn) <= uint32(eD+128) {
		goto b1
	}
	ko = 0
b2:
	eE = eD - -64
	if -1086 < eE {
		goto b3
	}
	bG = ko
b4:
	if 3 < uint32(bG) {
		goto b5
	}
	kp = 4 - bG
	pd = base.I64_extend_i32_u(kp)
	kq = kp + eE
	gi = int64(uint64(pc) >> (uint(pd) % 64))
	pe = pb>>(uint(pd)%64) + 9
	bH = 60
b6:
	kr = bH + kq
	pf = base.I64_extend_i32_u(bH)
	pg = -1
	gj = int64(uint64(gi)>>(uint(pf)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(bH-1))%64)+pe) <= uint64(gi&(pg<<(uint(pf)%64)^pg)<<3)))
	if 9007199254740992 <= uint64(gj) {
		goto b7
	}
	cD = gj
	ak = kr
b8:
	if 971 < ak {
		P = math.Float64frombits(uint64(0x7ff0000000000000))
		goto f
	}
	if ak < -1074 {
		P = float64(0)
		goto f
	}
	pi = cD & 4503599627370496
	if ak == -1074 {
		goto J
	}
	if pi != 0 {
		goto J
	}
	gl = cD
	eF = ak
b9:
	eG = eF - 1
	gm = gl << 1
	pj = gl & 2251799813685248
	ku = base.B2i32(pj == 0)
	if eF < -1072 {
		bI = eG
		gn = gm
		eH = ku
		goto K
	}
	if pj == 0 {
		gl = gm
		eF = eG
		goto b9
	}
	bI = eG
	gn = gm
	eH = ku
K:
	pk = base.I64_extend_i32_u(bI+1075) << 52
	if eH&1 != 0 {
		goto ca
	}
	pl = pk
cb:
	if bI == -1074 {
		goto cc
	}
	pm = pk
cd:
	P = base.F64_reinterpret_i64(gn&4503599627370495 | pm)
f:
	m.G0 = G + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 11
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = P
	kv = 255
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(base.B2i32(w&kv == 46))
	if qS == cV&kv {
		goto ce
	}
	bJ = Y - 2
cf:
	kw = Fn3083(m, l0, cE, bJ, l3)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = kw - bJ
	i = kw
	goto c
cg:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	i = 0
	goto c
ch:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	i = 0
	goto c
a3:
	jD = j - n
	cq = 0
	qH = m.G0
	F = qH - 32
	m.G0 = F
	jE = b + n
	if n == 0 {
		bx = b
		t = b
		goto L
	}
	aD = b
ci:
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if qI != 48 {
		bx = aD
		t = aD
		goto L
	}
	eh = aD + 1
	if uint32(eh) < uint32(jE) {
		aD = eh
		goto ci
	}
	bx = eh
	t = b
L:
	ei = jE - bx
	jF = t + ei - 1
	if ei < 2 {
		ek = jF
		goto M
	}
	by = jF
cj:
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if qJ != 48 {
		ek = by
		goto M
	}
	ej = by - 1
	if uint32(t) < uint32(ej) {
		by = ej
		goto cj
	}
	ek = ej
M:
	jG = ek - t
	el = jG + 1
	if el == 0 {
		O = float64(0)
		goto g
	}
	bz = jD + ei
	if 309 < bz {
		O = math.Float64frombits(uint64(0x7ff0000000000000))
		goto g
	}
	if bz < -323 {
		O = float64(0)
		goto g
	}
	jH = 2
	ob = cq
	em = 0
	jI = (n+jD+b)<<(uint(jH)%32) - bx<<(uint(jH)%32) - 4
ck:
	jJ = em + t
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(jJ))))
	cr = ob*10 + base.I64_extend_i32_u(qK-48)&255
	jK = jI - 4
	jL = 1
	ah = em + jL
	if uint32(t+el) <= uint32(jJ+jL) {
		goto cl
	}
	if uint64(cr) < 1844674407370955161 {
		ob = cr
		em = ah
		jI = jK
		goto ck
	}
cl:
	if ah != el {
		goto cm
	}
	aL = cr
	oc = cq
cn:
	jM = bz - ah
	if aL == 0 {
		goto co
	}
	if aL < 0 {
		cs = cq
		goto N
	}
	od = cq
	oe = aL
cp:
	of = 1
	og = od + of
	oh = oe << (uint(of) % 64)
	if 0 <= oh {
		od = og
		oe = oh
		goto cp
	}
	cs = og
N:
	if jM < -348 {
		O = float64(0)
		goto g
	}
	oi = cs & 4294967295
	fY = oc << (uint(oi) % 64)
	fZ = aL << (uint(oi) % 64)
	jN = base.I32_wrap_i64(cs)
	jO = 8
	en = F + jO
	jP = 0
	*(*int32)(unsafe.Add(a, uint32(en)+12)) = jP
	qM = base.I32_div_s(jM+348, jO)
	eo = qM << 4
	qN = int32(*(*int16)(unsafe.Add(a, uint32(eo)+uint32(_consts[4]))))
	*(*int32)(unsafe.Add(a, uint32(en)+8)) = qN
	rg = *(*int64)(unsafe.Add(a, uint32(eo)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(en))) = rg
	qO = int32(*(*int16)(unsafe.Add(a, uint32(eo)+uint32(_consts[6]))))
	*(*int32)(unsafe.Add(a, uint32(F+28))) = qO
	oj = *(*int64)(unsafe.Add(a, uint32(F)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(F)+28))
	jR = bz - jQ
	if ah == jR {
		goto cq
	}
	jS = jR - ah
	if uint32(jS) <= 7 {
		goto cr
	}
	jU = jP
	f0 = 0
cs:
	if 18-jG < jS {
		goto ct
	}
	ok = fY
cu:
	f1 = 32
	ol = f0 * (fZ & 4294967295)
	om = 2147483648
	f2 = f0*int64(uint64(fZ)>>(uint(f1)%64)) + int64(uint64(ol)>>(uint(f1)%64)) + int64(uint64(ol&om+om)>>(uint(f1)%64))
	f3 = ok
	jV = jU - jN - -64
cv:
	qQ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if f3 == 0 {
		goto cw
	}
	on = 9
cx:
	ar = 32
	oo = int64(uint64(f2) >> (uint(ar) % 64))
	ct = 4294967295
	op = oj & ct
	oq = oo * op
	or = int64(uint64(oj) >> (uint(ar) % 64))
	os = f2 & ct
	ot = os * or
	cu = int64(uint64(oq)>>(uint(ar)%64)) + oo*or + int64(uint64(ot)>>(uint(ar)%64)) + int64(uint64(oq&ct+int64(uint64(os*op)>>(uint(ar)%64))+ot&ct+2147483648)>>(uint(ar)%64))
	if cu == 0 {
		goto cy
	}
	f4 = 0
	if cu < f4 {
		cv = f4
		goto O
	}
	ou = f4
	ov = cu
cz:
	ow = 1
	ox = ou + ow
	oy = ov << (uint(ow) % 64)
	if 0 <= oy {
		ou = ox
		ov = oy
		goto cz
	}
	cv = ox
O:
	oz = cv & 4294967295
	oA = (on + f3) << (uint(oz) % 64)
	oB = cu << (uint(oz) % 64)
	ep = jV + qQ - base.I32_wrap_i64(cv)
	jW = ep + 1202
	if uint32(jW) <= uint32(ep+128) {
		goto cA
	}
	jX = 0
cB:
	eq = ep - -64
	if -1086 < eq {
		goto cC
	}
	bA = jX
cD:
	if 3 < uint32(bA) {
		goto cE
	}
	jY = 4 - bA
	oC = base.I64_extend_i32_u(jY)
	jZ = jY + eq
	f5 = int64(uint64(oB) >> (uint(oC) % 64))
	oD = oA>>(uint(oC)%64) + 9
	bB = 60
cF:
	j0 = bB + jZ
	oE = base.I64_extend_i32_u(bB)
	oF = -1
	f6 = int64(uint64(f5)>>(uint(oE)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(bB-1))%64)+oD) <= uint64(f5&(oF<<(uint(oE)%64)^oF)<<3)))
	if 9007199254740992 <= uint64(f6) {
		goto cG
	}
	cw = f6
	ai = j0
cH:
	if 971 < ai {
		O = math.Float64frombits(uint64(0x7ff0000000000000))
		goto g
	}
	if ai < -1074 {
		O = float64(0)
		goto g
	}
	oH = cw & 4503599627370496
	if ai == -1074 {
		goto P
	}
	if oH != 0 {
		goto P
	}
	f8 = cw
	er = ai
cI:
	es = er - 1
	f9 = f8 << 1
	oI = f8 & 2251799813685248
	j3 = base.B2i32(oI == 0)
	if er < -1072 {
		bC = es
		ga = f9
		et = j3
		goto Q
	}
	if oI == 0 {
		f8 = f9
		er = es
		goto cI
	}
	bC = es
	ga = f9
	et = j3
Q:
	oJ = base.I64_extend_i32_u(bC+1075) << 52
	if et&1 != 0 {
		goto cJ
	}
	oK = oJ
cK:
	if bC == -1074 {
		goto cL
	}
	oL = oJ
cM:
	O = base.F64_reinterpret_i64(ga&4503599627370495 | oL)
g:
	m.G0 = F + 32
	qR = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(qR)
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = O
	i = av
	goto c
w:
	d3 = 0
	cj = 0
	qw = m.G0
	E = qw - 32
	m.G0 = E
	jd = b + j
	if j == d3 {
		br = b
		s = b
		goto R
	}
	aC = b
cN:
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if qx != 48 {
		br = aC
		s = aC
		goto R
	}
	d4 = aC + 1
	if uint32(d4) < uint32(jd) {
		aC = d4
		goto cN
	}
	br = d4
	s = b
R:
	d5 = jd - br
	je = s + d5 - 1
	if d5 < 2 {
		d7 = je
		goto S
	}
	bs = je
cO:
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if qy != 48 {
		d7 = bs
		goto S
	}
	d6 = bs - 1
	if uint32(s) < uint32(d6) {
		bs = d6
		goto cO
	}
	d7 = d6
S:
	jf = d7 - s
	d8 = jf + 1
	if d8 == 0 {
		N = float64(0)
		goto h
	}
	bt = d3 + d5
	if 309 < bt {
		N = math.Float64frombits(uint64(0x7ff0000000000000))
		goto h
	}
	if bt < -323 {
		N = float64(0)
		goto h
	}
	jg = 2
	nA = cj
	d9 = 0
	jh = (j+d3+b)<<(uint(jg)%32) - br<<(uint(jg)%32) - 4
cP:
	ji = d9 + s
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(ji))))
	ck = nA*10 + base.I64_extend_i32_u(qz-48)&255
	jj = jh - 4
	jk = 1
	af = d9 + jk
	if uint32(s+d8) <= uint32(ji+jk) {
		goto cQ
	}
	if uint64(ck) < 1844674407370955161 {
		nA = ck
		d9 = af
		jh = jj
		goto cP
	}
cQ:
	if af != d8 {
		goto cR
	}
	aK = ck
	nB = cj
cS:
	jl = bt - af
	if aK == 0 {
		goto cT
	}
	if aK < 0 {
		cl = cj
		goto T
	}
	nC = cj
	nD = aK
cU:
	nE = 1
	nF = nC + nE
	nG = nD << (uint(nE) % 64)
	if 0 <= nG {
		nC = nF
		nD = nG
		goto cU
	}
	cl = nF
T:
	if jl < -348 {
		N = float64(0)
		goto h
	}
	nH = cl & 4294967295
	fL = nB << (uint(nH) % 64)
	fM = aK << (uint(nH) % 64)
	jm = base.I32_wrap_i64(cl)
	jn = 8
	ea = E + jn
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(ea)+12)) = jo
	qB = base.I32_div_s(jl+348, jn)
	eb = qB << 4
	qC = int32(*(*int16)(unsafe.Add(a, uint32(eb)+uint32(_consts[4]))))
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = qC
	re = *(*int64)(unsafe.Add(a, uint32(eb)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(ea))) = re
	qD = int32(*(*int16)(unsafe.Add(a, uint32(eb)+uint32(_consts[6]))))
	*(*int32)(unsafe.Add(a, uint32(E+28))) = qD
	nI = *(*int64)(unsafe.Add(a, uint32(E)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(E)+28))
	jq = bt - jp
	if af == jq {
		goto cV
	}
	jr = jq - af
	if uint32(jr) <= 7 {
		goto cW
	}
	jt = jo
	fN = 0
cX:
	if 18-jf < jr {
		goto cY
	}
	nJ = fL
cZ:
	fO = 32
	nK = fN * (fM & 4294967295)
	nL = 2147483648
	fP = fN*int64(uint64(fM)>>(uint(fO)%64)) + int64(uint64(nK)>>(uint(fO)%64)) + int64(uint64(nK&nL+nL)>>(uint(fO)%64))
	fQ = nJ
	ju = jt - jm - -64
c0:
	qF = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if fQ == 0 {
		goto c1
	}
	nM = 9
c2:
	aq = 32
	nN = int64(uint64(fP) >> (uint(aq) % 64))
	cm = 4294967295
	nO = nI & cm
	nP = nN * nO
	nQ = int64(uint64(nI) >> (uint(aq) % 64))
	nR = fP & cm
	nS = nR * nQ
	cn = int64(uint64(nP)>>(uint(aq)%64)) + nN*nQ + int64(uint64(nS)>>(uint(aq)%64)) + int64(uint64(nP&cm+int64(uint64(nR*nO)>>(uint(aq)%64))+nS&cm+2147483648)>>(uint(aq)%64))
	if cn == 0 {
		goto c3
	}
	fR = 0
	if cn < fR {
		co = fR
		goto U
	}
	nT = fR
	nU = cn
c4:
	nV = 1
	nW = nT + nV
	nX = nU << (uint(nV) % 64)
	if 0 <= nX {
		nT = nW
		nU = nX
		goto c4
	}
	co = nW
U:
	nY = co & 4294967295
	nZ = (nM + fQ) << (uint(nY) % 64)
	n0 = cn << (uint(nY) % 64)
	ec = ju + qF - base.I32_wrap_i64(co)
	jv = ec + 1202
	if uint32(jv) <= uint32(ec+128) {
		goto c5
	}
	jw = 0
c6:
	ed = ec - -64
	if -1086 < ed {
		goto c7
	}
	bu = jw
c8:
	if 3 < uint32(bu) {
		goto c9
	}
	jx = 4 - bu
	n1 = base.I64_extend_i32_u(jx)
	jy = jx + ed
	fS = int64(uint64(n0) >> (uint(n1) % 64))
	n2 = nZ>>(uint(n1)%64) + 9
	bv = 60
da:
	jz = bv + jy
	n3 = base.I64_extend_i32_u(bv)
	n4 = -1
	fT = int64(uint64(fS)>>(uint(n3)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(bv-1))%64)+n2) <= uint64(fS&(n4<<(uint(n3)%64)^n4)<<3)))
	if 9007199254740992 <= uint64(fT) {
		goto db
	}
	cp = fT
	ag = jz
dc:
	if 971 < ag {
		N = math.Float64frombits(uint64(0x7ff0000000000000))
		goto h
	}
	if ag < -1074 {
		N = float64(0)
		goto h
	}
	n6 = cp & 4503599627370496
	if ag == -1074 {
		goto V
	}
	if n6 != 0 {
		goto V
	}
	fV = cp
	ee = ag
dd:
	ef = ee - 1
	fW = fV << 1
	n7 = fV & 2251799813685248
	jC = base.B2i32(n7 == 0)
	if ee < -1072 {
		bw = ef
		fX = fW
		eg = jC
		goto W
	}
	if n7 == 0 {
		fV = fW
		ee = ef
		goto dd
	}
	bw = ef
	fX = fW
	eg = jC
W:
	n8 = base.I64_extend_i32_u(bw+1075) << 52
	if eg&1 != 0 {
		goto de
	}
	n9 = n8
df:
	if bw == -1074 {
		goto dg
	}
	oa = n8
dh:
	N = base.F64_reinterpret_i64(fX&4503599627370495 | oa)
h:
	m.G0 = E + 32
	qG = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(qG)
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = N
	i = v
	goto c
aZ:
	cV = w
	S = gq
	k = gp
	e = v
	goto a4
a1:
	*(*uint8)(unsafe.Add(a, uint32(b+aT))) = uint8(gT)
	n = aT + 1
	goto a2
a5:
	cW = S - b
	bR = 0
	pz = m.G0
	y = pz - 32
	m.G0 = y
	gW = b + cW
	if cW == 0 {
		aU = b
		o = b
		goto X
	}
	aw = b
di:
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if pA != 48 {
		aU = aw
		o = aw
		goto X
	}
	cX = aw + 1
	if uint32(cX) < uint32(gW) {
		aw = cX
		goto di
	}
	aU = cX
	o = b
X:
	cY = gW - aU
	gX = o + cY - 1
	if cY < 2 {
		c0 = gX
		goto Y
	}
	aV = gX
dj:
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if pB != 48 {
		c0 = aV
		goto Y
	}
	cZ = aV - 1
	if uint32(o) < uint32(cZ) {
		aV = cZ
		goto dj
	}
	c0 = cZ
Y:
	gY = c0 - o
	c1 = gY + 1
	if c1 == 0 {
		I = float64(0)
		goto i
	}
	aW = k + cY
	if 309 < aW {
		I = math.Float64frombits(uint64(0x7ff0000000000000))
		goto i
	}
	if aW < -323 {
		I = float64(0)
		goto i
	}
	gZ = 2
	k8 = bR
	c2 = 0
	g0 = (cW+k+b)<<(uint(gZ)%32) - aU<<(uint(gZ)%32) - 4
dk:
	g1 = c2 + o
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	bS = k8*10 + base.I64_extend_i32_u(pC-48)&255
	g2 = g0 - 4
	g3 = 1
	T = c2 + g3
	if uint32(o+c1) <= uint32(g1+g3) {
		goto dl
	}
	if uint64(bS) < 1844674407370955161 {
		k8 = bS
		c2 = T
		g0 = g2
		goto dk
	}
dl:
	if T != c1 {
		goto dm
	}
	aG = bS
	k9 = bR
dn:
	g4 = aW - T
	if aG == 0 {
		goto do
	}
	if aG < 0 {
		bT = bR
		goto Z
	}
	la = bR
	lb = aG
dp:
	lc = 1
	ld = la + lc
	le = lb << (uint(lc) % 64)
	if 0 <= le {
		la = ld
		lb = le
		goto dp
	}
	bT = ld
Z:
	if g4 < -348 {
		I = float64(0)
		goto i
	}
	lf = bT & 4294967295
	eV = k9 << (uint(lf) % 64)
	eW = aG << (uint(lf) % 64)
	g5 = base.I32_wrap_i64(bT)
	g6 = 8
	c3 = y + g6
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = g7
	pE = base.I32_div_s(g4+348, g6)
	c4 = pE << 4
	pF = int32(*(*int16)(unsafe.Add(a, uint32(c4)+uint32(_consts[4]))))
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = pF
	q6 = *(*int64)(unsafe.Add(a, uint32(c4)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(c3))) = q6
	pG = int32(*(*int16)(unsafe.Add(a, uint32(c4)+uint32(_consts[6]))))
	*(*int32)(unsafe.Add(a, uint32(y+28))) = pG
	lg = *(*int64)(unsafe.Add(a, uint32(y)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(y)+28))
	g9 = aW - g8
	if T == g9 {
		goto dq
	}
	ha = g9 - T
	if uint32(ha) <= 7 {
		goto dr
	}
	hc = g7
	eX = 0
ds:
	if 18-gY < ha {
		goto dt
	}
	lh = eV
du:
	eY = 32
	li = eX * (eW & 4294967295)
	lj = 2147483648
	eZ = eX*int64(uint64(eW)>>(uint(eY)%64)) + int64(uint64(li)>>(uint(eY)%64)) + int64(uint64(li&lj+lj)>>(uint(eY)%64))
	e0 = lh
	hd = hc - g5 - -64
dv:
	pI = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if e0 == 0 {
		goto dw
	}
	lk = 9
dx:
	am = 32
	ll = int64(uint64(eZ) >> (uint(am) % 64))
	bU = 4294967295
	lm = lg & bU
	ln = ll * lm
	lo = int64(uint64(lg) >> (uint(am) % 64))
	lp = eZ & bU
	lq = lp * lo
	bV = int64(uint64(ln)>>(uint(am)%64)) + ll*lo + int64(uint64(lq)>>(uint(am)%64)) + int64(uint64(ln&bU+int64(uint64(lp*lm)>>(uint(am)%64))+lq&bU+2147483648)>>(uint(am)%64))
	if bV == 0 {
		goto dy
	}
	e1 = 0
	if bV < e1 {
		bW = e1
		goto aa
	}
	lr = e1
	ls = bV
dz:
	lt = 1
	lu = lr + lt
	lv = ls << (uint(lt) % 64)
	if 0 <= lv {
		lr = lu
		ls = lv
		goto dz
	}
	bW = lu
aa:
	lw = bW & 4294967295
	lx = (lk + e0) << (uint(lw) % 64)
	ly = bV << (uint(lw) % 64)
	c5 = hd + pI - base.I32_wrap_i64(bW)
	he = c5 + 1202
	if uint32(he) <= uint32(c5+128) {
		goto dA
	}
	hf = 0
dB:
	c6 = c5 - -64
	if -1086 < c6 {
		goto dC
	}
	aX = hf
dD:
	if 3 < uint32(aX) {
		goto dE
	}
	hg = 4 - aX
	lz = base.I64_extend_i32_u(hg)
	hh = hg + c6
	e2 = int64(uint64(ly) >> (uint(lz) % 64))
	lA = lx>>(uint(lz)%64) + 9
	aY = 60
dF:
	hi = aY + hh
	lB = base.I64_extend_i32_u(aY)
	lC = -1
	e3 = int64(uint64(e2)>>(uint(lB)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(aY-1))%64)+lA) <= uint64(e2&(lC<<(uint(lB)%64)^lC)<<3)))
	if 9007199254740992 <= uint64(e3) {
		goto dG
	}
	bX = e3
	U = hi
dH:
	if 971 < U {
		I = math.Float64frombits(uint64(0x7ff0000000000000))
		goto i
	}
	if U < -1074 {
		I = float64(0)
		goto i
	}
	lE = bX & 4503599627370496
	if U == -1074 {
		goto ab
	}
	if lE != 0 {
		goto ab
	}
	e5 = bX
	c7 = U
dI:
	c8 = c7 - 1
	e6 = e5 << 1
	lF = e5 & 2251799813685248
	hl = base.B2i32(lF == 0)
	if c7 < -1072 {
		aZ = c8
		e7 = e6
		c9 = hl
		goto ac
	}
	if lF == 0 {
		e5 = e6
		c7 = c8
		goto dI
	}
	aZ = c8
	e7 = e6
	c9 = hl
ac:
	lG = base.I64_extend_i32_u(aZ+1075) << 52
	if c9&1 != 0 {
		goto dJ
	}
	lH = lG
dK:
	if aZ == -1074 {
		goto dL
	}
	lI = lG
dM:
	I = base.F64_reinterpret_i64(e7&4503599627370495 | lI)
i:
	m.G0 = y + 32
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(base.B2i32(w&255 == 46))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = I
	pJ = m.G0
	a0 = pJ - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = e
	if uint32(l3) <= uint32(e) {
		goto dN
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	hm = base.I32_extend8_s(da)
	if 0 <= hm {
		goto dO
	}
	z = 1
	g = Fn3078(m, a0+12, l3)
	a = m.M
	if g == 2097151 {
		c = z
		goto a
	}
	if uint32(g) <= 12271 {
		goto dP
	}
	if uint32(g) < 12289 {
		goto j
	}
	if uint32(g) <= 64975 {
		goto dQ
	}
	if uint32(g) < 65008 {
		goto j
	}
	if uint32(g) < 65534 {
		c = z
		goto a
	}
	if uint32(g-65536) < 1048576 {
		c = z
		goto a
	}
j:
	hs = g - 8204
	if 53 <= uint32(hs) {
		goto dR
	}
	c = base.I32_wrap_i64(int64(base.Ui64(int64(6755399441055747)) >> (uint(base.I64_extend_i32_u(hs)) % 64)))
a:
	m.G0 = a0 + 16
	if c&1 != 0 {
		goto dS
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if pN != 37 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 15
	i = e + 1
	goto c
dm:
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(T+o))))
	aG = bS + base.I64_extend_i32_u(base.B2i32(52 < uint32(pD)))
	k9 = 4
	goto dn
do:
	bT = 64
	goto Z
dq:
	eZ = eW
	e0 = eV
	hd = 0 - g5
	goto dv
dr:
	hb = g2 - g8<<2
	q7 = int64(*(*uint32)(unsafe.Add(a, uint32(hb)+uint32(_consts[7]))))
	pH = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[8])))
	hc = pH
	eX = q7
	goto ds
dt:
	lh = eV + 4
	goto du
dw:
	lk = 8
	goto dx
dy:
	bW = 64
	goto aa
dA:
	hf = he
	goto dB
dC:
	aX = 53
	goto dD
dE:
	hh = c6
	e2 = ly
	lA = lx
	aY = 64 - aX
	goto dF
dG:
	e4 = e3
	hj = hi
dU:
	hk = hj + 1
	lD = int64(uint64(e4) >> 1)
	if 18014398509481983 < uint64(e4) {
		e4 = lD
		hj = hk
		goto dU
	}
	bX = lD
	U = hk
	goto dH
ab:
	aZ = U
	e7 = bX
	c9 = base.B2i32(lE == 0)
	goto ac
dJ:
	lH = 0
	goto dK
dL:
	lI = lH
	goto dM
dN:
	c = 0
	goto a
dO:
	if da != 92 {
		goto dV
	}
	db = 1
	hq = e + db
	if uint32(l3) <= uint32(hq) {
		c = db
		goto a
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	if 14 <= uint32(hr) {
		c = db
		goto a
	}
	c = int32(base.Ui32(int32(3071)) >> (uint(hr) % 32))
	goto a
dV:
	if da != 45 {
		ax = hm
		goto o
	}
	hn = e + 1
	if uint32(l3) <= uint32(hn) {
		goto dW
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	a2 = base.I32_extend8_s(a1)
	if a2 < 0 {
		ax = a2
		goto o
	}
	if a2 == 45 {
		goto dX
	}
	V = 1
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[9]))))
	if pK == V {
		c = V
		goto a
	}
	if a1 == 0 {
		c = V
		goto a
	}
	if a1 != 92 {
		ax = a2
		goto o
	}
	ho = e + 2
	if uint32(l3) <= uint32(ho) {
		c = V
		goto a
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho))))
	if 13 < uint32(hp) {
		c = V
		goto a
	}
	if int32(1)<<(uint(hp)%32)&13312 == 0 {
		c = V
		goto a
	}
	ax = 92
o:
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(ax&255)+uint32(_consts[9]))))
	c = base.B2i32(ax == 0) | base.B2i32(pL == 1)
	goto a
dW:
	c = 0
	goto a
dX:
	c = 1
	goto a
dP:
	if uint32(g) <= 8191 {
		goto dY
	}
	if uint32(g) < 8304 {
		goto j
	}
	if 4294964624 <= uint32(g-11264) {
		goto j
	}
	c = z
	goto a
dY:
	if 894 < uint32(g) {
		c = z
		goto a
	}
	if 645 <= uint32(g-248) {
		goto j
	}
	c = z
	goto a
dQ:
	if 4294960896 <= uint32(g-63744) {
		goto j
	}
	c = z
	goto a
dR:
	c = 0
	goto a
dS:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 11
	ht = Fn3083(m, l0, cE, e, l3)
	a = m.M
	pM = m.ExcPending
	if pM == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+32)) = e
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ht - e
		i = ht
		goto c
	}
n:
	return 0
dT:
	i = e
	goto c
a6:
	hu = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(hv-dc) <= uint32(hu) {
		goto dZ
	}
	hy = dc
d0:
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(pP)
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = pQ + 1
	de = S - b
	bY = 0
	pR = m.G0
	A = pR - 32
	m.G0 = A
	hz = b + de
	if de == 0 {
		a5 = b
		p = b
		goto ad
	}
	ay = b
d1:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if pS != 48 {
		a5 = ay
		p = ay
		goto ad
	}
	df = ay + 1
	if uint32(df) < uint32(hz) {
		ay = df
		goto d1
	}
	a5 = df
	p = b
ad:
	dg = hz - a5
	hA = p + dg - 1
	if dg < 2 {
		di = hA
		goto ae
	}
	a6 = hA
d2:
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if pT != 48 {
		di = a6
		goto ae
	}
	dh = a6 - 1
	if uint32(p) < uint32(dh) {
		a6 = dh
		goto d2
	}
	di = dh
ae:
	hB = di - p
	dj = hB + 1
	if dj == 0 {
		J = float64(0)
		goto k
	}
	a7 = k + dg
	if 309 < a7 {
		J = math.Float64frombits(uint64(0x7ff0000000000000))
		goto k
	}
	if a7 < -323 {
		J = float64(0)
		goto k
	}
	hC = 2
	lJ = bY
	dk = 0
	hD = (de+k+b)<<(uint(hC)%32) - a5<<(uint(hC)%32) - 4
d3:
	hE = dk + p
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	bZ = lJ*10 + base.I64_extend_i32_u(pU-48)&255
	hF = hD - 4
	hG = 1
	W = dk + hG
	if uint32(p+dj) <= uint32(hE+hG) {
		goto d4
	}
	if uint64(bZ) < 1844674407370955161 {
		lJ = bZ
		dk = W
		hD = hF
		goto d3
	}
d4:
	if W != dj {
		goto d5
	}
	aH = bZ
	lK = bY
d6:
	hH = a7 - W
	if aH == 0 {
		goto d7
	}
	if aH < 0 {
		b0 = bY
		goto af
	}
	lL = bY
	lM = aH
d8:
	lN = 1
	lO = lL + lN
	lP = lM << (uint(lN) % 64)
	if 0 <= lP {
		lL = lO
		lM = lP
		goto d8
	}
	b0 = lO
af:
	if hH < -348 {
		J = float64(0)
		goto k
	}
	lQ = b0 & 4294967295
	e8 = lK << (uint(lQ) % 64)
	e9 = aH << (uint(lQ) % 64)
	hI = base.I32_wrap_i64(b0)
	hJ = 8
	dl = A + hJ
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = hK
	pW = base.I32_div_s(hH+348, hJ)
	dm = pW << 4
	pX = int32(*(*int16)(unsafe.Add(a, uint32(dm)+uint32(_consts[4]))))
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = pX
	q8 = *(*int64)(unsafe.Add(a, uint32(dm)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(dl))) = q8
	pY = int32(*(*int16)(unsafe.Add(a, uint32(dm)+uint32(_consts[6]))))
	*(*int32)(unsafe.Add(a, uint32(A+28))) = pY
	lR = *(*int64)(unsafe.Add(a, uint32(A)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(A)+28))
	hM = a7 - hL
	if W == hM {
		goto d9
	}
	hN = hM - W
	if uint32(hN) <= 7 {
		goto ea
	}
	hP = hK
	fa = 0
eb:
	if 18-hB < hN {
		goto ec
	}
	lS = e8
ed:
	fb = 32
	lT = fa * (e9 & 4294967295)
	lU = 2147483648
	fc = fa*int64(uint64(e9)>>(uint(fb)%64)) + int64(uint64(lT)>>(uint(fb)%64)) + int64(uint64(lT&lU+lU)>>(uint(fb)%64))
	fd = lS
	hQ = hP - hI - -64
ee:
	p0 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if fd == 0 {
		goto ef
	}
	lV = 9
eg:
	an = 32
	lW = int64(uint64(fc) >> (uint(an) % 64))
	b1 = 4294967295
	lX = lR & b1
	lY = lW * lX
	lZ = int64(uint64(lR) >> (uint(an) % 64))
	l4 = fc & b1
	l5 = l4 * lZ
	b2 = int64(uint64(lY)>>(uint(an)%64)) + lW*lZ + int64(uint64(l5)>>(uint(an)%64)) + int64(uint64(lY&b1+int64(uint64(l4*lX)>>(uint(an)%64))+l5&b1+2147483648)>>(uint(an)%64))
	if b2 == 0 {
		goto eh
	}
	fe = 0
	if b2 < fe {
		b3 = fe
		goto ag
	}
	l6 = fe
	l7 = b2
ei:
	l8 = 1
	l9 = l6 + l8
	ma = l7 << (uint(l8) % 64)
	if 0 <= ma {
		l6 = l9
		l7 = ma
		goto ei
	}
	b3 = l9
ag:
	mb = b3 & 4294967295
	mc = (lV + fd) << (uint(mb) % 64)
	md = b2 << (uint(mb) % 64)
	dn = hQ + p0 - base.I32_wrap_i64(b3)
	hR = dn + 1202
	if uint32(hR) <= uint32(dn+128) {
		goto ej
	}
	hS = 0
ek:
	do = dn - -64
	if -1086 < do {
		goto el
	}
	a8 = hS
em:
	if 3 < uint32(a8) {
		goto en
	}
	hT = 4 - a8
	me = base.I64_extend_i32_u(hT)
	hU = hT + do
	ff = int64(uint64(md) >> (uint(me) % 64))
	mf = mc>>(uint(me)%64) + 9
	a9 = 60
eo:
	hV = a9 + hU
	mg = base.I64_extend_i32_u(a9)
	mh = -1
	fg = int64(uint64(ff)>>(uint(mg)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(a9-1))%64)+mf) <= uint64(ff&(mh<<(uint(mg)%64)^mh)<<3)))
	if 9007199254740992 <= uint64(fg) {
		goto ep
	}
	b4 = fg
	X = hV
eq:
	if 971 < X {
		J = math.Float64frombits(uint64(0x7ff0000000000000))
		goto k
	}
	if X < -1074 {
		J = float64(0)
		goto k
	}
	mj = b4 & 4503599627370496
	if X == -1074 {
		goto ah
	}
	if mj != 0 {
		goto ah
	}
	fi = b4
	dp = X
er:
	dq = dp - 1
	fj = fi << 1
	mk = fi & 2251799813685248
	hY = base.B2i32(mk == 0)
	if dp < -1072 {
		ba = dq
		fk = fj
		dr = hY
		goto ai
	}
	if mk == 0 {
		fi = fj
		dp = dq
		goto er
	}
	ba = dq
	fk = fj
	dr = hY
ai:
	ml = base.I64_extend_i32_u(ba+1075) << 52
	if dr&1 != 0 {
		goto es
	}
	mm = ml
et:
	if ba == -1074 {
		goto eu
	}
	mn = ml
ev:
	J = base.F64_reinterpret_i64(fk&4503599627370495 | mn)
k:
	m.G0 = A + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 11
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = J
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(base.B2i32(w&255 == 46))
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(hZ) <= uint32(ds) {
		goto ew
	}
	h2 = ds
ex:
	p2 = 0
	*(*uint8)(unsafe.Add(a, uint32(h2))) = uint8(p2)
	du = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = du
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = du
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = p3 - du
	i = a3
	goto c
dZ:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	hw = hv - dd + 1025
	a4 = Fn3530(m, dd, hw)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto n
	}
	if a4 == 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = a4 + hw
	hx = a4 + (dc - dd)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = hx
	hy = hx
	goto d0
d5:
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(W+p))))
	aH = bZ + base.I64_extend_i32_u(base.B2i32(52 < uint32(pV)))
	lK = 4
	goto d6
d7:
	b0 = 64
	goto af
d9:
	fc = e9
	fd = e8
	hQ = 0 - hI
	goto ee
ea:
	hO = hF - hL<<2
	q9 = int64(*(*uint32)(unsafe.Add(a, uint32(hO)+uint32(_consts[7]))))
	pZ = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[8])))
	hP = pZ
	fa = q9
	goto eb
ec:
	lS = e8 + 4
	goto ed
ef:
	lV = 8
	goto eg
eh:
	b3 = 64
	goto ag
ej:
	hS = hR
	goto ek
el:
	a8 = 53
	goto em
en:
	hU = do
	ff = md
	mf = mc
	a9 = 64 - a8
	goto eo
ep:
	fh = fg
	hW = hV
ey:
	hX = hW + 1
	mi = int64(uint64(fh) >> 1)
	if 18014398509481983 < uint64(fh) {
		fh = mi
		hW = hX
		goto ey
	}
	b4 = mi
	X = hX
	goto eq
ah:
	ba = X
	fk = b4
	dr = base.B2i32(mj == 0)
	goto ai
es:
	mm = 0
	goto et
eu:
	mn = mm
	goto ev
ew:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h0 = hZ - dt + 1024
	bb = Fn3530(m, dt, h0)
	a = m.M
	p1 = m.ExcPending
	if p1 != 0 {
		goto n
	}
	if bb == 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bb + h0
	h1 = bb + (ds - dt)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h1
	h2 = h1
	goto ex
x:
	Y = e + 2
	dv = h4
	goto a8
a7:
	h4 = 1
	goto x
a9:
	f = h7
	Z = h6
ez:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 10 <= uint32((h8-48)&255) {
		goto eA
	}
	if Z < 214748364 {
		goto eB
	}
	dN = Z
eC:
	iK = f + 1
	if uint32(iK) < uint32(l3) {
		f = iK
		Z = dN
		goto ez
	}
	dO = dN
	goto ba
eA:
	dw = S - b
	if dv != 0 {
		goto eD
	}
	h9 = Z
eE:
	ia = h9 + k
	b5 = 0
	p5 = m.G0
	B = p5 - 32
	m.G0 = B
	ib = b + dw
	if dw == 0 {
		bc = b
		q = b
		goto aj
	}
	az = b
eF:
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if p6 != 48 {
		bc = az
		q = az
		goto aj
	}
	dx = az + 1
	if uint32(dx) < uint32(ib) {
		az = dx
		goto eF
	}
	bc = dx
	q = b
aj:
	dy = ib - bc
	ic = q + dy - 1
	if dy < 2 {
		dA = ic
		goto ak
	}
	bd = ic
eG:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if p7 != 48 {
		dA = bd
		goto ak
	}
	dz = bd - 1
	if uint32(q) < uint32(dz) {
		bd = dz
		goto eG
	}
	dA = dz
ak:
	id = dA - q
	dB = id + 1
	if dB == 0 {
		K = float64(0)
		goto l
	}
	be = ia + dy
	if 309 < be {
		K = math.Float64frombits(uint64(0x7ff0000000000000))
		goto l
	}
	if be < -323 {
		K = float64(0)
		goto l
	}
	ie = 2
	mo = b5
	dC = 0
	ig = (dw+ia+b)<<(uint(ie)%32) - bc<<(uint(ie)%32) - 4
eH:
	ih = dC + q
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	b6 = mo*10 + base.I64_extend_i32_u(p8-48)&255
	ii = ig - 4
	ij = 1
	aa = dC + ij
	if uint32(q+dB) <= uint32(ih+ij) {
		goto eI
	}
	if uint64(b6) < 1844674407370955161 {
		mo = b6
		dC = aa
		ig = ii
		goto eH
	}
eI:
	if aa != dB {
		goto eJ
	}
	aI = b6
	mp = b5
eK:
	ik = be - aa
	if aI == 0 {
		goto eL
	}
	if aI < 0 {
		b7 = b5
		goto al
	}
	mq = b5
	mr = aI
eM:
	ms = 1
	mt = mq + ms
	mu = mr << (uint(ms) % 64)
	if 0 <= mu {
		mq = mt
		mr = mu
		goto eM
	}
	b7 = mt
al:
	if ik < -348 {
		K = float64(0)
		goto l
	}
	mv = b7 & 4294967295
	fl = mp << (uint(mv) % 64)
	fm = aI << (uint(mv) % 64)
	il = base.I32_wrap_i64(b7)
	im = 8
	dD = B + im
	in = 0
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = in
	qa = base.I32_div_s(ik+348, im)
	dE = qa << 4
	qb = int32(*(*int16)(unsafe.Add(a, uint32(dE)+uint32(_consts[4]))))
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = qb
	ra = *(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(dD))) = ra
	qc = int32(*(*int16)(unsafe.Add(a, uint32(dE)+uint32(_consts[6]))))
	*(*int32)(unsafe.Add(a, uint32(B+28))) = qc
	mw = *(*int64)(unsafe.Add(a, uint32(B)+8))
	io = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ip = be - io
	if aa == ip {
		goto eN
	}
	iq = ip - aa
	if uint32(iq) <= 7 {
		goto eO
	}
	is = in
	fn = 0
eP:
	if 18-id < iq {
		goto eQ
	}
	mx = fl
eR:
	fo = 32
	my = fn * (fm & 4294967295)
	mz = 2147483648
	fp = fn*int64(uint64(fm)>>(uint(fo)%64)) + int64(uint64(my)>>(uint(fo)%64)) + int64(uint64(my&mz+mz)>>(uint(fo)%64))
	fq = mx
	it = is - il - -64
eS:
	qe = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if fq == 0 {
		goto eT
	}
	mA = 9
eU:
	ao = 32
	mB = int64(uint64(fp) >> (uint(ao) % 64))
	b8 = 4294967295
	mC = mw & b8
	mD = mB * mC
	mE = int64(uint64(mw) >> (uint(ao) % 64))
	mF = fp & b8
	mG = mF * mE
	b9 = int64(uint64(mD)>>(uint(ao)%64)) + mB*mE + int64(uint64(mG)>>(uint(ao)%64)) + int64(uint64(mD&b8+int64(uint64(mF*mC)>>(uint(ao)%64))+mG&b8+2147483648)>>(uint(ao)%64))
	if b9 == 0 {
		goto eV
	}
	fr = 0
	if b9 < fr {
		ca = fr
		goto am
	}
	mH = fr
	mI = b9
eW:
	mJ = 1
	mK = mH + mJ
	mL = mI << (uint(mJ) % 64)
	if 0 <= mL {
		mH = mK
		mI = mL
		goto eW
	}
	ca = mK
am:
	mM = ca & 4294967295
	mN = (mA + fq) << (uint(mM) % 64)
	mO = b9 << (uint(mM) % 64)
	dF = it + qe - base.I32_wrap_i64(ca)
	iu = dF + 1202
	if uint32(iu) <= uint32(dF+128) {
		goto eX
	}
	iv = 0
eY:
	dG = dF - -64
	if -1086 < dG {
		goto eZ
	}
	bf = iv
e0:
	if 3 < uint32(bf) {
		goto e1
	}
	iw = 4 - bf
	mP = base.I64_extend_i32_u(iw)
	ix = iw + dG
	fs = int64(uint64(mO) >> (uint(mP) % 64))
	mQ = mN>>(uint(mP)%64) + 9
	bg = 60
e2:
	iy = bg + ix
	mR = base.I64_extend_i32_u(bg)
	mS = -1
	ft = int64(uint64(fs)>>(uint(mR)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(bg-1))%64)+mQ) <= uint64(fs&(mS<<(uint(mR)%64)^mS)<<3)))
	if 9007199254740992 <= uint64(ft) {
		goto e3
	}
	cb = ft
	ab = iy
e4:
	if 971 < ab {
		K = math.Float64frombits(uint64(0x7ff0000000000000))
		goto l
	}
	if ab < -1074 {
		K = float64(0)
		goto l
	}
	mU = cb & 4503599627370496
	if ab == -1074 {
		goto an
	}
	if mU != 0 {
		goto an
	}
	fv = cb
	dH = ab
e5:
	dI = dH - 1
	fw = fv << 1
	mV = fv & 2251799813685248
	iB = base.B2i32(mV == 0)
	if dH < -1072 {
		bh = dI
		fx = fw
		dJ = iB
		goto ao
	}
	if mV == 0 {
		fv = fw
		dH = dI
		goto e5
	}
	bh = dI
	fx = fw
	dJ = iB
ao:
	mW = base.I64_extend_i32_u(bh+1075) << 52
	if dJ&1 != 0 {
		goto e6
	}
	mX = mW
e7:
	if bh == -1074 {
		goto e8
	}
	mY = mW
e9:
	K = base.F64_reinterpret_i64(fx&4503599627370495 | mY)
l:
	m.G0 = B + 32
	qf = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(qf)
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 14
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = K
	qg = m.G0
	bi = qg - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = f
	if uint32(l3) <= uint32(f) {
		goto fa
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	iC = base.I32_extend8_s(dK)
	if 0 <= iC {
		goto fb
	}
	C = 1
	h = Fn3078(m, bi+12, l3)
	a = m.M
	if h == 2097151 {
		d = C
		goto b
	}
	if uint32(h) <= 12271 {
		goto fc
	}
	if uint32(h) < 12289 {
		goto m
	}
	if uint32(h) <= 64975 {
		goto fd
	}
	if uint32(h) < 65008 {
		goto m
	}
	if uint32(h) < 65534 {
		d = C
		goto b
	}
	if uint32(h-65536) < 1048576 {
		d = C
		goto b
	}
m:
	iI = h - 8204
	if 53 <= uint32(iI) {
		goto fe
	}
	d = base.I32_wrap_i64(int64(base.Ui64(int64(6755399441055747)) >> (uint(base.I64_extend_i32_u(iI)) % 64)))
b:
	m.G0 = bi + 16
	if d&1 != 0 {
		goto ff
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if qk != 37 {
		dM = f
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 15
	dM = f + 1
ap:
	i = dM
	goto c
eD:
	h9 = 0 - Z
	goto eE
eJ:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+q))))
	aI = b6 + base.I64_extend_i32_u(base.B2i32(52 < uint32(p9)))
	mp = 4
	goto eK
eL:
	b7 = 64
	goto al
eN:
	fp = fm
	fq = fl
	it = 0 - il
	goto eS
eO:
	ir = ii - io<<2
	rb = int64(*(*uint32)(unsafe.Add(a, uint32(ir)+uint32(_consts[7]))))
	qd = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[8])))
	is = qd
	fn = rb
	goto eP
eQ:
	mx = fl + 4
	goto eR
eT:
	mA = 8
	goto eU
eV:
	ca = 64
	goto am
eX:
	iv = iu
	goto eY
eZ:
	bf = 53
	goto e0
e1:
	ix = dG
	fs = mO
	mQ = mN
	bg = 64 - bf
	goto e2
e3:
	fu = ft
	iz = iy
fg:
	iA = iz + 1
	mT = int64(uint64(fu) >> 1)
	if 18014398509481983 < uint64(fu) {
		fu = mT
		iz = iA
		goto fg
	}
	cb = mT
	ab = iA
	goto e4
an:
	bh = ab
	fx = cb
	dJ = base.B2i32(mU == 0)
	goto ao
e6:
	mX = 0
	goto e7
e8:
	mY = mX
	goto e9
fa:
	d = 0
	goto b
fb:
	if dK != 92 {
		goto fh
	}
	dL = 1
	iG = f + dL
	if uint32(l3) <= uint32(iG) {
		d = dL
		goto b
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	if 14 <= uint32(iH) {
		d = dL
		goto b
	}
	d = int32(base.Ui32(int32(3071)) >> (uint(iH) % 32))
	goto b
fh:
	if dK != 45 {
		aA = iC
		goto p
	}
	iD = f + 1
	if uint32(l3) <= uint32(iD) {
		goto fi
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(iD))))
	bk = base.I32_extend8_s(bj)
	if bk < 0 {
		aA = bk
		goto p
	}
	if bk == 45 {
		goto fj
	}
	ac = 1
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[9]))))
	if qh == ac {
		d = ac
		goto b
	}
	if bj == 0 {
		d = ac
		goto b
	}
	if bj != 92 {
		aA = bk
		goto p
	}
	iE = f + 2
	if uint32(l3) <= uint32(iE) {
		d = ac
		goto b
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	if 13 < uint32(iF) {
		d = ac
		goto b
	}
	if int32(1)<<(uint(iF)%32)&13312 == 0 {
		d = ac
		goto b
	}
	aA = 92
p:
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(aA&255)+uint32(_consts[9]))))
	d = base.B2i32(aA == 0) | base.B2i32(qi == 1)
	goto b
fi:
	d = 0
	goto b
fj:
	d = 1
	goto b
fc:
	if uint32(h) <= 8191 {
		goto fk
	}
	if uint32(h) < 8304 {
		goto m
	}
	if 4294964624 <= uint32(h-11264) {
		goto m
	}
	d = C
	goto b
fk:
	if 894 < uint32(h) {
		d = C
		goto b
	}
	if 645 <= uint32(h-248) {
		goto m
	}
	d = C
	goto b
fd:
	if 4294960896 <= uint32(h-63744) {
		goto m
	}
	d = C
	goto b
fe:
	d = 0
	goto b
ff:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 11
	iJ = Fn3083(m, l0, l1+32, f, l3)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = iJ - f
	dM = iJ
	goto ap
eB:
	dN = Z*10 + h8 - 48
	goto eC
bb:
	iL = 0 - dO
	goto bc
bh:
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(ad+r))))
	aJ = cd + base.I64_extend_i32_u(base.B2i32(52 < uint32(qp)))
	m0 = 4
	goto bi
bj:
	ce = 64
	goto B
bl:
	fC = fz
	fD = fy
	i4 = 0 - iW
	goto bq
bm:
	i2 = iT - iZ<<2
	rd = int64(*(*uint32)(unsafe.Add(a, uint32(i2)+uint32(_consts[7]))))
	qt = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[8])))
	i3 = qt
	fA = rd
	goto bn
bo:
	m8 = fy + 4
	goto bp
br:
	nb = 8
	goto bs
bt:
	ch = 64
	goto C
bv:
	i6 = i5
	goto bw
bx:
	bo = 53
	goto by
bz:
	i8 = dZ
	fF = np
	nr = no
	bp = 64 - bo
	goto bA
bB:
	fH = fG
	ja = i9
fl:
	jb = ja + 1
	nu = int64(uint64(fH) >> 1)
	if 18014398509481983 < uint64(fH) {
		fH = nu
		ja = jb
		goto fl
	}
	ci = nu
	ae = jb
	goto bC
D:
	bq = ae
	fK = ci
	d2 = base.B2i32(nv == 0)
	goto E
bE:
	ny = 0
	goto bF
bG:
	nz = ny
	goto bH
cR:
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(af+s))))
	aK = ck + base.I64_extend_i32_u(base.B2i32(52 < uint32(qA)))
	nB = 4
	goto cS
cT:
	cl = 64
	goto T
cV:
	fP = fM
	fQ = fL
	ju = 0 - jm
	goto c0
cW:
	js = jj - jp<<2
	rf = int64(*(*uint32)(unsafe.Add(a, uint32(js)+uint32(_consts[7]))))
	qE = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[8])))
	jt = qE
	fN = rf
	goto cX
cY:
	nJ = fL + 4
	goto cZ
c1:
	nM = 8
	goto c2
c3:
	co = 64
	goto U
c5:
	jw = jv
	goto c6
c7:
	bu = 53
	goto c8
c9:
	jy = ed
	fS = n0
	n2 = nZ
	bv = 64 - bu
	goto da
db:
	fU = fT
	jA = jz
fm:
	jB = jA + 1
	n5 = int64(uint64(fU) >> 1)
	if 18014398509481983 < uint64(fU) {
		fU = n5
		jA = jB
		goto fm
	}
	cp = n5
	ag = jB
	goto dc
V:
	bw = ag
	fX = cp
	eg = base.B2i32(n6 == 0)
	goto W
de:
	n9 = 0
	goto df
dg:
	oa = n9
	goto dh
cm:
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(ah+t))))
	aL = cr + base.I64_extend_i32_u(base.B2i32(52 < uint32(qL)))
	oc = 4
	goto cn
co:
	cs = 64
	goto N
cq:
	f2 = fZ
	f3 = fY
	jV = 0 - jN
	goto cv
cr:
	jT = jK - jQ<<2
	rh = int64(*(*uint32)(unsafe.Add(a, uint32(jT)+uint32(_consts[7]))))
	qP = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[8])))
	jU = qP
	f0 = rh
	goto cs
ct:
	ok = fY + 4
	goto cu
cw:
	on = 8
	goto cx
cy:
	cv = 64
	goto O
cA:
	jX = jW
	goto cB
cC:
	bA = 53
	goto cD
cE:
	jZ = eq
	f5 = oB
	oD = oA
	bB = 64 - bA
	goto cF
cG:
	f7 = f6
	j1 = j0
fn:
	j2 = j1 + 1
	oG = int64(uint64(f7) >> 1)
	if 18014398509481983 < uint64(f7) {
		f7 = oG
		j1 = j2
		goto fn
	}
	cw = oG
	ai = j2
	goto cH
P:
	bC = ai
	ga = cw
	et = base.B2i32(oH == 0)
	goto Q
cJ:
	oK = 0
	goto cK
cL:
	oL = oK
	goto cM
bN:
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(aj+u))))
	aM = cy + base.I64_extend_i32_u(base.B2i32(52 < uint32(qX)))
	oN = 4
	goto bO
bP:
	cz = 64
	goto H
bR:
	gf = gc
	gg = gb
	km = 0 - ke
	goto bW
bS:
	kk = kb - kh<<2
	rj = int64(*(*uint32)(unsafe.Add(a, uint32(kk)+uint32(_consts[7]))))
	q1 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[8])))
	kl = q1
	gd = rj
	goto bT
bU:
	oV = gb + 4
	goto bV
bX:
	oY = 8
	goto bY
bZ:
	cC = 64
	goto I
b1:
	ko = kn
	goto b2
b3:
	bG = 53
	goto b4
b5:
	kq = eE
	gi = pc
	pe = pb
	bH = 64 - bG
	goto b6
b7:
	gk = gj
	ks = kr
fo:
	kt = ks + 1
	ph = int64(uint64(gk) >> 1)
	if 18014398509481983 < uint64(gk) {
		gk = ph
		ks = kt
		goto fo
	}
	cD = ph
	ak = kt
	goto b8
J:
	bI = ak
	gn = cD
	eH = base.B2i32(pi == 0)
	goto K
ca:
	pl = 0
	goto cb
cc:
	pm = pl
	goto cd
ce:
	bJ = j4
	goto cf
}
func Fn3153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, v, al, l, w, am, x, y, z, A, an, ao, ap, aq, B int32
	var C, ar, as, D, E, F, at, G, au, H, av, I, J, K, L, n int32
	var b, c, f, N, O, aw, h, d, o, i, p, q, P, ax, Q, R int32
	var S, ay, az, aA, T, aB, U, r, V, j, W, g, aC, X, Y, s int32
	var Z, aD, aa, aE, ab, aF, ac, aG, ad, ae, af, ag, aH, aI, aJ, t int32
	var ah, ai, aj, ak, aK, aL, aM, aN, u int32
	_ = aC
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k == e {
		goto b
	}
	v = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if al == v {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aq != 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(as) {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(E) < uint32(F) {
		goto k
	}
	return 15
c:
	return u
d:
	n = L
	b = I
	c = J
	f = K
	N = k
e:
	if n == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	W = j + -64
	g = base.I32_extend8_s(j)
	if base.B2i32(62 < uint32(W))&base.B2i32(94 <= uint32((j+95)&255)) == 0 {
		goto m
	}
n:
	if 0 <= g {
		goto o
	}
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(c) < uint32(ae+b) {
		goto r
	}
	ag = ae << 2
	if ag != 0 {
		goto s
	}
t:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aI + aJ
a:
	n = 0
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = E
	J = F
	K = av
	L = 1
	goto d
b:
	I = e
	J = e
	K = e
	L = 0
	goto d
h:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == l {
		u = v
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(am) < uint32(x+y) {
		goto u
	}
	A = x << 2
	if A != 0 {
		goto v
	}
w:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao + ap
	goto b
u:
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	return 15
v:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, an+y<<2, w, A)
	goto w
x:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = at + B<<2
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(G+4))) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = H
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = B + 2
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(C) <= uint32(ar) {
		goto x
	}
	return 15
j:
	D = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = D
	u = D
	goto c
l:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(O) {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = O
	d = aw
z:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(o) <= uint32(d) {
		u = 15
		goto c
	}
	i = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = base.I32_extend8_s(p)
	if 0 <= q {
		goto A
	}
	if uint32((q+1)&255) <= 129 {
		goto B
	}
	if uint32(l2) <= uint32(i) {
		goto C
	}
	n = 1
	b = d
	c = o
	f = i
	N = q
	goto e
y:
	return 0
D:
	return 0
f:
	if uint32(r) < uint32(l2) {
		h = r
		d = V
		goto z
	}
	goto D
A:
	P = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ax+d<<2))) = p
	r = i
	V = P
	goto f
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(o) < uint32(R+d) {
		goto F
	}
	S = R << 2
	if S != 0 {
		goto G
	}
H:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = az + aA
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = aB
	V = T
	goto f
E:
	return 1
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	return 15
G:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ay+d<<2, Q, S)
	goto H
C:
	U = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p
	return U
g:
	t = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	if t == 2097151 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 1
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aN+b<<2))) = t
	goto a
m:
	aC = base.B2i32(uint32(g) < 127)
	if uint32(g) < 127 {
		goto J
	}
	X = -20351
K:
	if uint32(g) < 127 {
		goto L
	}
	Y = j
M:
	s = N&255*157 + X + Y
	switch s - 1133 {
	case 0:
		goto N
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 32:
		goto g
	case 2:
		goto O
	case 31:
		goto P
	case 33:
		goto Q
	default:
	}
	if s != 0 {
		goto g
	}
	goto n
Q:
	ac = b + 2
	if uint32(c) < uint32(ac) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(aG+b<<2))) = 3350074491114
	goto a
P:
	ab = b + 2
	if uint32(c) < uint32(ab) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(aF+b<<2))) = 3315714752746
	goto a
O:
	aa = b + 2
	if uint32(c) < uint32(aa) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(aE+b<<2))) = 3350074491082
	goto a
N:
	Z = b + 2
	if uint32(c) < uint32(Z) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(aD+b<<2))) = 3315714752714
	goto a
J:
	X = -20253
	goto K
L:
	Y = W
	goto M
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 772
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 202
	return 15
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 780
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 202
	return 15
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 772
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 234
	return 15
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 780
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 234
	return 15
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto p
q:
	return 1
r:
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = af
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(af)
	return 15
s:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aH+b<<2, ad, ag)
	goto t
I:
	if 0 <= g {
		goto V
	}
W:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto X
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(c) < uint32(ai+b) {
		goto Y
	}
	ak = ai << 2
	if ak != 0 {
		goto Z
	}
aa:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aL + aM
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto W
X:
	return 1
Y:
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aj
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aj)
	return 15
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aK+b<<2, ah, ak)
	goto aa
}
func Fn3280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, s, t, E, F, G, ai, f, u, H, aj, c, g, i, j, I int32
	var J, v, K, L, k, ak, N, al, O, P, Q, l, am, an, R, S int32
	var T, U, ao, n, ap, aq, V, W, ar, as, X, w, x, o, p, Y int32
	var at, au, y, Z, aa, e, z, q, r, ab, A, ac, B, ad, ae, af int32
	var ag, av, ah, aw, h, C, D, d, ax int32
	b = l3
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch t {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+2) {
		h = f
		goto b
	}
	if b == 8722 {
		goto q
	}
	u = b
r:
	H = u - 65377
	if uint32(H) <= 62 {
		goto s
	}
	c = u
t:
	g = 0
	if 65510 < uint32(c) {
		d = g
		goto a
	}
	if 13262 <= uint32(c) {
		goto u
	}
	if uint32(c-167) < 939 {
		goto v
	}
	if uint32(c) < 8208 {
		d = g
		goto a
	}
	i = 25422064
	j = -16416
d:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(j+(i+c<<1)))))
	if I == 65535 {
		d = g
		goto a
	}
	J = 2
	if t == J {
		A = f
		ac = J
		B = I
		goto g
	}
	v = 3
	if uint32(f+v) <= uint32(l2) {
		goto w
	}
	h = f
b:
	C = h
	D = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(l1))) = C - D
	return -2
a:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax + d
	return -1
g:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + ad
	ae = 94
	af = base.I32_div_u_s(B&65535, ae)
	ag = 33
	av = af + ag
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(av)
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah + ad
	aw = B - af*ae + ag
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(aw)
	return base.I32_extend8_s(ac)
x:
	if uint32(l2) < uint32(X+5) {
		goto y
	}
	if c == 8722 {
		goto z
	}
	y = c
A:
	Z = y - 65377
	if 62 < uint32(Z) {
		e = y
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[11])))
	if uint32(aa) <= 65510 {
		e = aa
		goto i
	}
	d = -3
	goto a
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(p+4) {
		C = p
		D = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	Y = o | 4
	if x == 165 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 2118789147
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = au + 4
	return base.I32_extend8_s(Y)
w:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(ar)
	as = int32(*(*uint16)(unsafe.Add(a, _consts[13])))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = X + 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	if c != 8254 {
		goto x
	}
	x = c
	o = v
	goto e
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(n+4) {
		h = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(ap)
	aq = int32(*(*uint16)(unsafe.Add(a, _consts[15])))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aq)
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = V + W
	*(*uint8)(unsafe.Add(a, uint32(V)+3)) = uint8(b)
	return W
D:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + U
	ao = 92
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ao)
	return U
E:
	if b == 92 {
		goto j
	}
	if b == 126 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = P + Q
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(b)
	return Q
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(k+4) {
		h = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	if b == 165 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 2118789147
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = al + O
	return O
G:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + L
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(b)
	return L
l:
	if uint32(b) < 128 {
		goto G
	}
	if b == 165 {
		goto k
	}
	if b == 8254 {
		goto k
	}
	goto c
m:
	d = s
	goto a
n:
	if 27 < uint32(b) {
		goto l
	}
	if int32(1)<<(uint(b)%32)&134266880 == 0 {
		goto l
	}
	goto m
o:
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto H
	}
	E = 0
I:
	if E != 0 {
		goto m
	}
	if uint32(b) < 128 {
		goto E
	}
	if b == 165 {
		goto D
	}
	if b != 8254 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + G
	ai = 126
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ai)
	return G
p:
	if uint32(b) < 128 {
		goto C
	}
	if b == 165 {
		x = b
		o = s
		goto e
	}
	if b != 8254 {
		goto c
	}
	x = b
	o = s
	goto e
H:
	E = base.B2i32(uint32(b) <= 27)
	goto I
q:
	u = 65293
	goto r
s:
	aj = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[11])))
	c = aj
	goto t
u:
	if uint32(c) < 19968 {
		d = g
		goto a
	}
	if uint32(c) < 40865 {
		goto J
	}
	if uint32(c) < 63785 {
		d = g
		goto a
	}
	if c == 65510 {
		d = g
		goto a
	}
	i = 25473984
	j = -127570
	goto d
J:
	i = 25432176
	j = -39936
	goto d
v:
	i = 25420176
	j = -334
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1548363803
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak + N
	return N
j:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(l+4) {
		h = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	am = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(am)
	an = int32(*(*uint16)(unsafe.Add(a, _consts[15])))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(an)
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + S
	*(*uint8)(unsafe.Add(a, uint32(R)+3)) = uint8(b)
	return S
B:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1548363803
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at + 4
	return base.I32_extend8_s(Y)
y:
	C = w
	D = v
	goto h
i:
	if uint32(e) <= 13261 {
		goto K
	}
	z = -3
	if uint32(e) < 19968 {
		d = z
		goto a
	}
	if uint32(e) < 40865 {
		goto L
	}
	if uint32(e) < 63785 {
		d = z
		goto a
	}
	if e == 65510 {
		d = z
		goto a
	}
	q = 25473984
	r = -127570
f:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(q+e<<1+r))))
	if ab != 65535 {
		A = w
		ac = 5
		B = ab
		goto g
	}
	d = -3
	goto a
z:
	y = 65293
	goto A
K:
	if uint32(e-167) < 939 {
		goto M
	}
	if uint32(e) <= 8207 {
		goto N
	}
	q = 25422064
	r = -16416
	goto f
M:
	q = 25420176
	r = -334
	goto f
N:
	d = -3
	goto a
L:
	q = 25432176
	r = -39936
	goto f
}
func Fn3396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, aA, b, V, W, A, X, Y, i, B, Z, p, aB, aa, aC, ab int32
	var C, aD, q, f, r, j, k, D, ac, s, aE, ad, aF, E, ae, l int32
	var F, af, t, aG, ag, aH, G, ah, ai, u, aj, H, aI, ak, al, am int32
	var I, an, n, J, ao, v, aJ, ap, aK, K, aq, g, aL, d, aM, aN int32
	var ar, aO, aP, aQ, L, aR, aS, aT, as, aU, aV, N, aW, aX, e, aY int32
	var at, O, au, w, aZ, x, a0, a1, a2, a3, y, P, a4, Q, R, av int32
	var S, o, T, aw, z, a5, ax, a6, U, ay, c, a7 int32
	var h int64
	_ = aI
	az = m.G0
	m.G0 = az - 32
	aA = m.G0
	if aA < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	b = l1
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch V {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		y = b
		goto c
	case 13:
		goto i
	default:
	}
	if V != 60 {
		y = b
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	X = b + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = X - Y
	if uint32(W) < uint32(A+i) {
		goto j
	}
	ab = Y
	C = A
k:
	if i != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + C
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2544
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = b
	c = X
a:
	a7 = m.G0
	m.G0 = a7 + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
f:
	Q = l1
	R = l1
t:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = Q - R
	if uint32(av) < uint32(S+o) {
		goto u
	}
	U = S
	ay = R
v:
	if o != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + U
	c = Q
	goto a
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Q = P
	R = a4
	goto t
c:
	P = y + 1
	if P != l2 {
		b = P
		goto g
	}
	goto y
h:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = b - an
	if uint32(am) < uint32(I+n) {
		goto z
	}
	K = I
	aq = an
A:
	if n != 0 {
		goto B
	}
C:
	g = n + K
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aL == 1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(at) < uint32(g+3) {
		goto E
	}
	x = g
F:
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(a0)
	a1 = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = x + 3
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, a2, b, 45)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	y = b
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	j = b + 1
	if uint32(l2) <= uint32(j) {
		goto G
	}
	l = j - r
	if uint32(q) < uint32(f+l) {
		goto H
	}
	G = f
	ah = r
I:
	if l != 0 {
		goto J
	}
K:
	ai = G + l
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ai
	u = 10
	*(*uint8)(unsafe.Add(a, uint32(ai-1))) = uint8(u)
	aj = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aj
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aI = base.B2i32(H == u)
	if H == u {
		goto L
	}
	ak = j
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ak
	if H == u {
		goto N
	}
	al = b
O:
	y = al
	goto c
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Z = i + W - B + 4096
	p = Fn3530(m, B, Z)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = p
	if p == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = p + Z
	aa = p + (A - B)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aa
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ab = aC
	C = aa
	goto k
b:
	return 0
l:
	base.MemoryCopy(m, C, ab, i)
	goto m
G:
	k = b - r
	if uint32(q) < uint32(f+k) {
		goto P
	}
	E = f
	ae = r
Q:
	if k != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2543
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k + E
	c = j
	goto a
P:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ac = k + q - D + 4096
	s = Fn3530(m, D, ac)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + ac
	ad = s + (f - D)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ad
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = ad
	ae = aF
	goto Q
R:
	base.MemoryCopy(m, E, ae, k)
	goto S
H:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	af = l + q - F + 4096
	t = Fn3530(m, F, af)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + af
	ag = t + (f - F)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ag
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	G = ag
	ah = aH
	goto I
J:
	base.MemoryCopy(m, G, ah, l)
	goto K
L:
	ak = aj
	goto M
N:
	al = j
	goto O
z:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ao = n + am - J + 4096
	v = Fn3530(m, J, ao)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ao + v
	ap = v + (I - J)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ap
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	K = ap
	aq = aK
	goto A
B:
	base.MemoryCopy(m, K, aq, n)
	goto C
D:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if aM != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ar
	if g == ar {
		e = d
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aO&16 == 0 {
		goto V
	}
	L = d
W:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(L)+44)))
	if aR&1 != 0 {
		goto X
	}
	as = L
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, l0, as, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = N
	if N != 0 {
		e = N
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aX != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
T:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
	goto U
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aY
	c = l2
	goto a
V:
	Fn3365(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = aQ
	goto W
X:
	Fn3366(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = aT
	goto Y
Z:
	c = l2
	goto a
E:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	au = at - O + 4099
	w = Fn3530(m, O, au)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	if w == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = au + w
	x = w + (g - O)
	goto F
u:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = o + av - T + 4096
	z = Fn3530(m, T, aw)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = z
	if z == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aw + z
	ax = z + (S - T)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ax
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	U = ax
	ay = a6
	goto v
w:
	base.MemoryCopy(m, U, ay, o)
	goto x
}
func Fn3406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, aA, b, V, W, A, X, Y, i, B, Z, p, aB, aa, aC, ab int32
	var C, aD, q, f, r, j, k, D, ac, s, aE, ad, aF, E, ae, l int32
	var F, af, t, aG, ag, aH, G, ah, ai, u, aj, H, aI, ak, al, am int32
	var I, an, n, J, ao, v, aJ, ap, aK, K, aq, g, aL, d, aM, aN int32
	var ar, aO, aP, aQ, L, aR, aS, aT, as, aU, aV, N, aW, aX, e, aY int32
	var at, O, au, w, aZ, x, a0, a1, a2, a3, y, P, a4, Q, R, av int32
	var S, o, T, aw, z, a5, ax, a6, U, ay, c, a7 int32
	var h int64
	_ = aI
	az = m.G0
	m.G0 = az - 32
	aA = m.G0
	if aA < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	b = l1
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch V {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		y = b
		goto c
	case 13:
		goto i
	default:
	}
	if V != 60 {
		y = b
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	X = b + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = X - Y
	if uint32(W) < uint32(A+i) {
		goto j
	}
	ab = Y
	C = A
k:
	if i != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + C
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2555
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = b
	c = X
a:
	a7 = m.G0
	m.G0 = a7 + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
f:
	Q = l1
	R = l1
t:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = Q - R
	if uint32(av) < uint32(S+o) {
		goto u
	}
	U = S
	ay = R
v:
	if o != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + U
	c = Q
	goto a
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Q = P
	R = a4
	goto t
c:
	P = y + 1
	if P != l2 {
		b = P
		goto g
	}
	goto y
h:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = b - an
	if uint32(am) < uint32(I+n) {
		goto z
	}
	K = I
	aq = an
A:
	if n != 0 {
		goto B
	}
C:
	g = n + K
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aL == 1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(at) < uint32(g+3) {
		goto E
	}
	x = g
F:
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(a0)
	a1 = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = x + 3
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, a2, b, 45)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	y = b
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	j = b + 1
	if uint32(l2) <= uint32(j) {
		goto G
	}
	l = j - r
	if uint32(q) < uint32(f+l) {
		goto H
	}
	G = f
	ah = r
I:
	if l != 0 {
		goto J
	}
K:
	ai = G + l
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ai
	u = 10
	*(*uint8)(unsafe.Add(a, uint32(ai-1))) = uint8(u)
	aj = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aj
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aI = base.B2i32(H == u)
	if H == u {
		goto L
	}
	ak = j
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ak
	if H == u {
		goto N
	}
	al = b
O:
	y = al
	goto c
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Z = i + W - B + 4096
	p = Fn3530(m, B, Z)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = p
	if p == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = p + Z
	aa = p + (A - B)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aa
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ab = aC
	C = aa
	goto k
b:
	return 0
l:
	base.MemoryCopy(m, C, ab, i)
	goto m
G:
	k = b - r
	if uint32(q) < uint32(f+k) {
		goto P
	}
	E = f
	ae = r
Q:
	if k != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2554
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k + E
	c = j
	goto a
P:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ac = k + q - D + 4096
	s = Fn3530(m, D, ac)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + ac
	ad = s + (f - D)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ad
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = ad
	ae = aF
	goto Q
R:
	base.MemoryCopy(m, E, ae, k)
	goto S
H:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	af = l + q - F + 4096
	t = Fn3530(m, F, af)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + af
	ag = t + (f - F)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ag
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	G = ag
	ah = aH
	goto I
J:
	base.MemoryCopy(m, G, ah, l)
	goto K
L:
	ak = aj
	goto M
N:
	al = j
	goto O
z:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ao = n + am - J + 4096
	v = Fn3530(m, J, ao)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ao + v
	ap = v + (I - J)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ap
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	K = ap
	aq = aK
	goto A
B:
	base.MemoryCopy(m, K, aq, n)
	goto C
D:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if aM != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ar
	if g == ar {
		e = d
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aO&16 == 0 {
		goto V
	}
	L = d
W:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(L)+44)))
	if aR&1 != 0 {
		goto X
	}
	as = L
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, l0, as, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = N
	if N != 0 {
		e = N
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aX != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
T:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
	goto U
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aY
	c = l2
	goto a
V:
	Fn3365(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = aQ
	goto W
X:
	Fn3366(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = aT
	goto Y
Z:
	c = l2
	goto a
E:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	au = at - O + 4099
	w = Fn3530(m, O, au)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	if w == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = au + w
	x = w + (g - O)
	goto F
u:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = o + av - T + 4096
	z = Fn3530(m, T, aw)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = z
	if z == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aw + z
	ax = z + (S - T)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ax
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	U = ax
	ay = a6
	goto v
w:
	base.MemoryCopy(m, U, ay, o)
	goto x
}
func Fn3726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, a4, u, P, Q, R, S, T, U, v, a5, a6, V, W, w int32
	var X, a7, Y, Z, aa, ab, ac, ad, x, a8, a9, ae, af, y, z, A int32
	var c, d, j, b, ba, bb, bc, bd, be, bf, bg, i, ag, ah, l, bh int32
	var q, r, ai, aj, ak, al, am, an, B, bi, bj, ao, ap, bk, aq, C int32
	var ar, as, at, au, av, aw, D, bl, bm, ax, ay, E, az, bn, bo, F int32
	var aA, aB, G, aC, aD, aE, aF, aG, aH, H, bp, bq, aI, aJ, I, aK int32
	var br, bs, aL, J, aM, aN, aO, aP, aQ, aR, K, bt, bu, aS, aT, s int32
	var L, aU, bv, o, p, aV, k, n, bw, aW, t, aX, aY, aZ, a0, N int32
	var bx, by, a1, a2, O, a3, bz, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l1 != 0 {
		goto g
	}
	k = h
	n = g
h:
	if l3 == 0 {
		e = k
		f = n
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if bw&1 == 0 {
		e = k
		f = n
		goto a
	}
	if k == n {
		goto i
	}
	O = k
	a3 = n
j:
	bz = 15
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bz)
	e = O + 1
	f = a3
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	return
g:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if a4&16 == 0 {
		goto k
	}
	if uint32(l1) <= uint32(g-h) {
		y = h
		z = g
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	Z = 1
	aa = g - Y - 16
	ab = int32(uint32(aa) >> (uint(Z) % 32))
	if uint32(l1) < uint32(ab) {
		goto l
	}
	ac = l1
m:
	ad = ac + aa
	x = Fn9502(m, Y, Z, ad, 17)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if x == 0 {
		e = h
		f = g
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = x
	ae = 16
	af = x + ae
	y = af + (h - a9) - ae
	z = af + ad
e:
	A = l0
	c = y
	d = z
	j = l1 - 1
n:
	b = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(b) <= 1105 {
		goto o
	}
	if uint32(b+-8192) <= 1645 {
		goto p
	}
	if uint32(b-12032) <= 1245 {
		goto q
	}
	if uint32(b-19712) <= 21148 {
		goto r
	}
	if uint32(b-43776) <= 11427 {
		goto s
	}
	if uint32(b-63488) <= 523 {
		goto t
	}
	if 230 < uint32(b-65280) {
		i = 0
		goto c
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[18]))))
	i = bg
c:
	ag = i & 65535
	if uint32(i&255) < 161 {
		goto u
	}
	ah = ag - 32896
v:
	if uint32(ag) < 41216 {
		goto w
	}
	l = ah
x:
	if base.B2i32(uint32(l) <= 32896)&base.B2i32(8352 < uint32(l-128)) == 0 {
		goto y
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aq = bk & 1
	if uint32(l) <= 127 {
		goto z
	}
	aB = d - c
	if aq == 0 {
		goto A
	}
	J = j + 2
	if uint32(J) <= uint32(aB) {
		s = c
		L = d
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aN = 1
	aO = d - aM - 16
	aP = int32(uint32(aO) >> (uint(aN) % 32))
	if uint32(J) < uint32(aP) {
		goto B
	}
	aQ = J
C:
	aR = aQ + aO
	K = Fn9502(m, aM, aN, aR, 17)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if K == 0 {
		e = c
		f = d
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = K
	aS = 16
	aT = K + aS
	s = aT + (c - bu) - aS
	L = aT + aR
f:
	aU = 8
	bv = l<<(uint(aU)%32) | int32(uint32(l&65280)>>(uint(aU)%32))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bv)
	o = s + 2
	p = L
d:
	aV = j - 1
	if aV != -1 {
		A = A + 4
		c = o
		d = p
		j = aV
		goto n
	}
	k = o
	n = p
	goto h
k:
	u = l1 + 4
	if uint32(g-h) < uint32(u) {
		goto D
	}
	w = h
	X = g
E:
	*(*int32)(unsafe.Add(a, uint32(w))) = 1126769691
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = a7 | 16
	y = w + 4
	z = X
	goto e
D:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	Q = 1
	R = g - P - 16
	S = int32(uint32(R) >> (uint(Q) % 32))
	if uint32(u) < uint32(S) {
		goto F
	}
	T = u
G:
	U = T + R
	v = Fn9502(m, P, Q, U, 17)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if v == 0 {
		e = h
		f = g
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	V = 16
	W = v + V
	w = W + (h - a6) - V
	X = W + U
	goto E
F:
	T = S
	goto G
b:
	return
l:
	ac = ab
	goto m
o:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[19]))))
	i = ba
	goto c
p:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[20]))))
	i = bb
	goto c
q:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[21]))))
	i = bc
	goto c
r:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[22]))))
	i = bd
	goto c
s:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[23]))))
	i = be
	goto c
t:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[24]))))
	i = bf
	goto c
u:
	ah = b
	goto v
w:
	l = b
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3932(m, b, 2747, l2)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(j) <= uint32(q-r) {
		o = r
		p = q
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aj = 1
	ak = q - ai - 16
	al = int32(uint32(ak) >> (uint(aj) % 32))
	if uint32(j) < uint32(al) {
		goto H
	}
	am = j
I:
	an = am + ak
	B = Fn9502(m, ai, aj, an, 17)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if B == 0 {
		e = r
		f = q
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = B
	ao = 16
	ap = B + ao
	o = ap + (r - bj) - ao
	p = ap + an
	goto d
H:
	am = al
	goto I
z:
	if aq != 0 {
		goto J
	}
	F = c
	aA = d
K:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(l)
	o = F + 1
	p = aA
	goto d
J:
	C = j + 2
	if uint32(d-c) < uint32(C) {
		goto L
	}
	E = c
	az = d
M:
	bn = 15
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bo & -2
	F = E + 1
	aA = az
	goto K
L:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	as = 1
	at = d - ar - 16
	au = int32(uint32(at) >> (uint(as) % 32))
	if uint32(C) < uint32(au) {
		goto N
	}
	av = C
O:
	aw = av + at
	D = Fn9502(m, ar, as, aw, 17)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if D == 0 {
		e = c
		f = d
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = D
	ax = 16
	ay = D + ax
	E = ay + (c - bm) - ax
	az = ay + aw
	goto M
N:
	av = au
	goto O
A:
	G = j + 3
	if uint32(aB) < uint32(G) {
		goto P
	}
	I = c
	aK = d
Q:
	br = 14
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bs | aL
	s = I + aL
	L = aK
	goto f
P:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aD = 1
	aE = d - aC - 16
	aF = int32(uint32(aE) >> (uint(aD) % 32))
	if uint32(G) < uint32(aF) {
		goto R
	}
	aG = G
S:
	aH = aG + aE
	H = Fn9502(m, aC, aD, aH, 17)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if H == 0 {
		e = c
		f = d
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = H
	aI = 16
	aJ = H + aI
	I = aJ + (c - bq) - aI
	aK = aJ + aH
	goto Q
R:
	aG = aF
	goto S
B:
	aQ = aP
	goto C
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	t = 1
	aX = k - aW - 16
	aY = int32(uint32(aX) >> (uint(t) % 32))
	if uint32(aY) <= uint32(t) {
		goto T
	}
	aZ = aY
U:
	a0 = aZ + aX
	N = Fn9502(m, aW, t, a0, 17)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if N == 0 {
		e = k
		f = n
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = N
	a1 = 16
	a2 = N + a1
	O = a2 + (k - by) - a1
	a3 = a2 + a0
	goto j
T:
	aZ = t
	goto U
}
func Fn3771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var k, l, A, B, C, D, E, F, s, al, am, G, H, I, J, t int32
	var g, f, h, a, an, ao, ap, aq, ar, as, K, p, L, at, u, v int32
	var N, O, P, Q, d, e, au, c, R, S, T, U, V, W, w, av int32
	var aw, X, Y, Z, x, aa, ax, ay, y, q, r, ab, ac, ad, ae, af int32
	var ag, z, az, aA, ah, ai, i, j, aj, ak, n, o int32
	k = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	l = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(k-l) < uint32(l1) {
		goto i
	}
	if l1 == 0 {
		n = k
		o = l
		goto e
	}
	I = k
	J = l
j:
	t = l0
	g = I
	f = J
	h = l1 + 1
k:
	a = *(*int32)(unsafe.Add(b, uint32(t)))
	if uint32(a) <= 1105 {
		goto l
	}
	if uint32(a+-8192) <= 1602 {
		goto m
	}
	if uint32(a-12032) <= 1237 {
		goto n
	}
	if uint32(a-19712) <= 21156 {
		goto o
	}
	if uint32(a-64000) <= 13 {
		goto p
	}
	if uint32(a-65024) <= 485 {
		goto q
	}
	if 6216 < uint32(a-57344) {
		d = 0
		goto d
	}
	if uint32(a) < 58129 {
		p = 0
		goto h
	}
	if uint32(a) < 61112 {
		p = 1
		goto h
	}
	if uint32(a) < 63153 {
		p = 2
		goto h
	}
	if 63246 < uint32(a) {
		goto r
	}
	K = 3
s:
	p = K
h:
	L = p << 3
	at = int32(*(*uint16)(unsafe.Add(b, uint32(L)+uint32(_consts[25]))))
	u = a - at
	v = int32(*(*uint16)(unsafe.Add(b, uint32(L)+uint32(_consts[26]))))
	if v&255 == 64 {
		goto t
	}
	e = u + v
c:
	if e == 0 {
		goto u
	}
	if 128 < uint32(e) {
		c = e
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(e)
	i = g
	j = f + 1
f:
	aj = 1
	ak = h - aj
	if ak != aj {
		t = t + 4
		g = i
		f = j
		h = ak
		goto k
	}
	n = i
	o = j
e:
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(l2))) = o
	return
i:
	A = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	B = 1
	C = k - A - 16
	D = int32(uint32(C) >> (uint(B) % 32))
	if uint32(l1) < uint32(D) {
		goto v
	}
	E = l1
w:
	F = E + C
	s = Fn9502(m, A, B, F, 17)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto g
	}
	if s == 0 {
		n = k
		o = l
		goto e
	}
	am = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = s
	G = 16
	H = s + G
	I = F + H
	J = l - am + H - G
	goto j
v:
	E = D
	goto w
g:
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
	Fn3932(m, a, 2765, l2)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto g
	}
	y = h - 2
	q = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(y) <= uint32(q-r) {
		i = q
		j = r
		goto f
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	ac = 1
	ad = q - ab - 16
	ae = int32(uint32(ad) >> (uint(ac) % 32))
	if uint32(y) < uint32(ae) {
		goto x
	}
	af = y
y:
	ag = af + ad
	z = Fn9502(m, ab, ac, ag, 17)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto g
	}
	if z == 0 {
		n = q
		o = r
		goto e
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = z
	ah = 16
	ai = z + ah
	i = ai + ag
	j = ai + (r - aA) - ah
	goto f
a:
	if uint32(g-f) < uint32(h) {
		goto z
	}
	Z = g
	x = f
A:
	aa = 8
	ax = c<<(uint(aa)%32) | int32(uint32(c&65280)>>(uint(aa)%32))
	*(*uint16)(unsafe.Add(b, uint32(x))) = uint16(ax)
	i = Z
	j = x + 2
	goto f
B:
	c = 41285
	goto a
d:
	if uint32(a-162) < 2 {
		goto b
	}
	if a == 1025 {
		goto b
	}
	if uint32(a-1044) < 9 {
		goto b
	}
	if uint32(a-1059) < 45 {
		goto b
	}
	if a <= 8253 {
		goto C
	}
	if a == 8254 {
		goto b
	}
	if a == 8764 {
		goto b
	}
D:
	if uint32(a-9312) < 30 {
		goto b
	}
	if a == 9737 {
		goto b
	}
	if a == 9793 {
		goto b
	}
	if a == 12293 {
		goto b
	}
	if a == 65380 {
		goto b
	}
	if uint32(a-12330) < 214 {
		goto b
	}
	if a <= 65127 {
		goto E
	}
	if a <= 65373 {
		goto F
	}
	switch a - 65504 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		e = d
		goto c
	case 3:
		goto I
	default:
	}
	if a != 65374 {
		e = d
		goto c
	}
	c = 41443
	goto a
l:
	an = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[27]))))
	d = an
	goto d
m:
	ao = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[28]))))
	d = ao
	goto d
n:
	ap = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[29]))))
	d = ap
	goto d
o:
	aq = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[30]))))
	d = aq
	goto d
p:
	ar = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[31]))))
	d = ar
	goto d
q:
	as = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[32]))))
	d = as
	goto d
r:
	K = 4
	goto s
t:
	N = 157
	O = base.I32_div_s(u, N)
	P = u - O*N
	if 62 < P {
		goto J
	}
	Q = 64
K:
	e = (v+O<<8)&-256 | (Q + P)
	goto c
J:
	Q = 98
	goto K
C:
	if a == 1105 {
		goto b
	}
	if a == 8226 {
		goto b
	}
	goto D
L:
	c = 41470
	goto a
I:
	c = 41411
	goto a
H:
	c = 41543
	goto a
G:
	c = 41542
	goto a
M:
	c = 41538
	goto a
N:
	c = 41306
	goto a
O:
	c = 41459
	goto a
P:
	c = 41458
	goto a
E:
	if a <= 8852 {
		goto Q
	}
	switch a - 8853 {
	case 0:
		goto P
	case 1, 2, 3:
		e = d
		goto c
	case 4:
		goto O
	default:
	}
	if a == 9588 {
		goto N
	}
	if a != 65105 {
		e = d
		goto c
	}
	c = 41294
	goto a
Q:
	if a <= 8230 {
		goto R
	}
	if a == 8231 {
		goto B
	}
	if a != 8725 {
		e = d
		goto c
	}
	c = 41537
	goto a
R:
	if a == 175 {
		c = 41410
		goto a
	}
	if a != 717 {
		e = d
		goto c
	}
	c = 41413
	goto a
F:
	if a == 65128 {
		goto M
	}
	if a == 65295 {
		goto L
	}
	if a != 65340 {
		e = d
		goto c
	}
	c = 41536
	goto a
u:
	if a != 0 {
		goto b
	}
	au = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(au)
	i = g
	j = f + 1
	goto f
z:
	R = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	S = 1
	T = g - R - 16
	U = int32(uint32(T) >> (uint(S) % 32))
	if uint32(h) < uint32(U) {
		goto S
	}
	V = h
T:
	W = V + T
	w = Fn9502(m, R, S, W, 17)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto g
	}
	if w == 0 {
		n = g
		o = f
		goto e
	}
	aw = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = w
	X = 16
	Y = w + X
	Z = Y + W
	x = Y + (f - aw) - X
	goto A
S:
	V = U
	goto T
x:
	af = ae
	goto y
}
func Fn3791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, K, t, L, h, u, l, N, i, v, w, n, j, k, O, P int32
	var x, e, f, Q, R, S, T, y, U, V, g, z, A, B, C, D int32
	var o, W, E, X, Y, Z, aa, p, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, d, ar, as, at, au, av, aw, ax int32
	var ay, az, c, aA, F, aB, aC, aD, aE, q, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, G, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, r, a1, H, a2, a3, a4, a5, s, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, b, I, bm int32
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < 0 {
		goto p
	}
	if uint32(l0) <= 1119 {
		h = l0<<1 + 22085152
		goto g
	}
	if l0 == 8254 {
		goto q
	}
	if uint32(l0+-8192) <= 4351 {
		h = l0<<1 + 22071008
		goto g
	}
	if uint32(l0-19968) <= 20991 {
		h = l0<<1 + 22056160
		goto g
	}
	t = *(*int32)(unsafe.Add(a, _consts[33]))
	if l0 < t {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, _consts[34]))
	if L <= l0 {
		goto k
	}
	h = (l0-t)<<1 + 22138080
g:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if u != 0 {
		i = u
		goto l
	}
r:
	if l0 <= 65339 {
		goto s
	}
	switch l0 - 65504 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	if l0 != 65340 {
		goto h
	}
	c = 8512
d:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	F = aA & 65280
	if F == 1280 {
		goto w
	}
	if F == 512 {
		goto x
	}
y:
	q = -1
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, 27, aF)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH < 0 {
		b = q
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, 36, aJ)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL < 0 {
		b = q
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, 66, aN)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP < 0 {
		b = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
x:
	G = -1
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aT = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, int32(uint32(c)>>8), aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT < 0 {
		b = G
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c&255, aV)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX < 0 {
		b = G
		goto b
	}
e:
	I = 0
z:
	bm = m.G0
	m.G0 = bm + 32
	return I
p:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = b
	goto z
c:
	b = -1
	goto b
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	H = a1 & 65280
	if H == 1280 {
		goto A
	}
	if H == 1024 {
		goto B
	}
C:
	s = -1
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a8 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, 27, a6)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 < 0 {
		b = s
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, 40, ba)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc < 0 {
		b = s
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, 74, be)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg < 0 {
		b = s
		goto b
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1024
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, r&127, bi)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if 0 <= bk {
		goto e
	}
	goto c
D:
	if 65535 < uint32(d) {
		r = d
		goto i
	}
	aZ = Fn3927(m, l0, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if 0 <= aZ {
		goto e
	}
	goto c
m:
	if uint32(d-160) <= 63 {
		goto E
	}
	if 37502 < uint32(d) {
		goto D
	}
	c = d
	goto d
j:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	E = W << 8
	if E != 0 {
		goto F
	}
G:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, o, an)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 <= ap {
		goto e
	}
	goto c
h:
	j = 22138544
	k = 1
H:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if O == l0 {
		goto I
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(j+2))))
	if l0 == P {
		C = k
		goto n
	}
	x = k + 2
	if x != 95 {
		j = j + 4
		k = x
		goto H
	}
	e = 22139072
	f = 3
J:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if Q == l0 {
		goto K
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e+2))))
	if l0 == R {
		goto L
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(e+4))))
	if l0 == S {
		goto M
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(e+6))))
	if l0 == T {
		g = f
		goto f
	}
	y = f + 4
	if y != 379 {
		e = e + 8
		f = y
		goto J
	}
	if l0 == 0 {
		goto N
	}
	U = Fn3927(m, l0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if 0 <= U {
		goto e
	}
	goto c
l:
	v = 0
	if i&128 != 0 {
		goto O
	}
	w = v
P:
	if w != 0 {
		goto h
	}
	n = i & 65535
	if 127 < uint32(n) {
		d = n
		goto m
	}
	o = n
	goto j
k:
	l = l0 - 57344
	if 1879 < uint32(l) {
		goto r
	}
	N = base.I32_div_u_s(l&65535, int32(94))
	i = N*162 + l + 32545
	goto l
q:
	r = 65662
	goto i
O:
	w = base.B2i32(base.I32_extend16_s(i) < v)
	goto P
v:
	c = 8780
	goto d
u:
	c = 8562
	goto d
t:
	c = 8561
	goto d
Q:
	c = 8514
	goto d
s:
	if l0 == 165 {
		goto R
	}
	if l0 == 8741 {
		goto Q
	}
	if l0 != 65293 {
		goto h
	}
	c = 8541
	goto d
R:
	r = 65628
	goto i
o:
	if l0 != 0 {
		d = D
		goto m
	}
	o = 0
	goto j
n:
	D = C + 11553
	goto o
I:
	C = k - 1
	goto n
f:
	z = 65535
	A = 94
	B = base.I32_div_u_s(g&z, A)
	D = (g - B*A + B<<8 + 31009) & z
	goto o
L:
	g = f - 2
	goto f
M:
	g = f - 1
	goto f
K:
	g = f - 3
	goto f
N:
	o = 0
	goto j
a:
	return 0
F:
	if E == 1280 {
		goto S
	}
	p = -1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, 27, ab)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad < 0 {
		b = p
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, 40, af)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah < 0 {
		b = p
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, 66, aj)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al < 0 {
		b = p
		goto b
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto G
S:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, 15, X)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 0 <= Z {
		goto T
	}
	goto c
E:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if ar<<8 != 1280 {
		goto U
	}
V:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d-128, aw)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if 0 <= ay {
		goto e
	}
	goto c
U:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, 14, as)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1280
	goto V
w:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, 15, aB)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto y
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, 15, a2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto C
}
func Fn3893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, q, r, k, I, J, K, L, N, O, P, Q, R, S, s int32
	var t, T, U, u, V, W, b, v, w, X, Y, Z, x, aa, l, n int32
	var e, f, y, ab, ac, ad, ae, af, ag, ah, ai, z, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, o, p, g, h, A, ax int32
	var ay, az, aA, aB, aC, aD, aE, B, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, C, i, j, D, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, E, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, F, bc int32
	var bd, d, c, be int32
	_, _, _, _, _, _, _ = L, ad, ap, az, aL, aU, a6
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if q != 0 {
		goto i
	}
	if l0 == 43 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 127 < uint32(l0) {
		goto k
	}
	X = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, v)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if 0 <= X {
		goto a
	}
	c = -1
c:
	be = m.G0
	m.G0 = be + 32
	return c
h:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = d
	goto c
a:
	d = 0
	goto d
k:
	F = -1
	bc = m.T0[w].(func(*base.Module, int32, int32) int32)(m, F, v)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if bc < 0 {
		d = F
		goto d
	}
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = C & 268369920
	j = C&65535 | b
	D = j & -1024
	if D != 56320 {
		goto m
	}
	if i != 0 {
		goto n
	}
	E = -1
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, E, a0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if a2 < 0 {
		d = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 9
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aR | b<<6
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 8
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = o&65535 | int32(uint32(b)>>4)
	g = o & 268369920
	h = b << 12 & 61440
	A = o & 64512
	if A != 56320 {
		goto q
	}
	if g != 0 {
		goto r
	}
	B = -1
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, B, aF)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if aH < 0 {
		d = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = h
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 7
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aw | b<<2
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 6
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = av | b<<8
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 5
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l&65535 | int32(uint32(b)>>2)
	e = l & 268369920
	f = b << 14 & 49152
	y = l & 64512
	if y != 56320 {
		goto v
	}
	if e != 0 {
		goto w
	}
	z = -1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, z, aj)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al < 0 {
		d = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	goto a
x:
	x = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = x
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aa | b<<(uint(x)%32)
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Z | b<<10
	goto a
i:
	r = 255
	k = l0 & r
	if uint32((l0-65)&r) <= 25 {
		goto z
	}
	if uint32((l0-97)&255) <= 25 {
		goto A
	}
	if uint32((l0-48)&255) <= 9 {
		goto B
	}
	switch l0&255 - 43 {
	case 0:
		b = 62
		goto e
	default:
	case 4:
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if I != 0 {
		goto D
	}
E:
	if l0 == 45 {
		goto F
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0) <= 127 {
		goto G
	}
	u = -1
	V = m.T0[t].(func(*base.Module, int32, int32) int32)(m, u, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V < 0 {
		d = u
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto a
e:
	switch q - 3 {
	case 0:
		goto x
	case 1:
		goto u
	case 2:
		goto t
	case 3:
		goto s
	case 4:
		goto p
	case 5:
		goto o
	case 6:
		goto l
	default:
		goto y
	}
z:
	b = k - 65
	goto e
A:
	b = k - 71
	goto e
B:
	b = k + 4
	goto e
C:
	b = 63
	goto e
D:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, -1, J)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto E
	}
b:
	return 0
F:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if O != 1 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, 43, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if 0 <= R {
		goto f
	}
	c = -1
	goto c
G:
	T = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if 0 <= T {
		goto f
	}
	c = -1
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	goto a
H:
	if e != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, n, ar)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if 0 <= at {
		goto a
	}
	c = -1
	goto c
v:
	if y != 55296 {
		goto H
	}
	if e != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = n<<16&67043328 | f + 4194304
	goto a
K:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, -1, ab)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto L
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	af = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, n&1023|int32(uint32(e)>>6), af)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if 0 <= ah {
		goto a
	}
	c = -1
	goto c
I:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, -1, an)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto J
M:
	if g != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = h
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, p, aN)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if 0 <= aP {
		goto a
	}
	c = -1
	goto c
q:
	if A != 55296 {
		goto M
	}
	if g != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = p<<16&67043328 | h + 4194304
	goto a
P:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, -1, ax)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto Q
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = h
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, p&1023|int32(uint32(g)>>6), aB)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if 0 <= aD {
		goto a
	}
	c = -1
	goto c
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, -1, aJ)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto O
R:
	if i != 0 {
		goto S
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, j, a8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if 0 <= ba {
		goto a
	}
	c = -1
	goto c
m:
	if D != 55296 {
		goto R
	}
	if i != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = j<<16&67043328 + 4194304
	goto a
T:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, -1, aS)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto U
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, j&1023|int32(uint32(i)>>6), aW)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if 0 <= aY {
		goto a
	}
	c = -1
	goto c
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, -1, a4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn4599(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a0, b, a1, a2, I, a3, a4, a5, a6, ah, a7, t, a8, h, d, a9 int32
	var ba, u, bb, ai, bc, J, K, aj, ak, al, v, am, w, an, bd, L int32
	var be, x, ao, ap, bf, bg, bh, bi, bj, bk, i, e, bl, bm, y, bn int32
	var aq, bo, N, O, ar, as, at, z, au, A, av, bp, P, bq, br, bs int32
	var bt, bu, Q, bv, R, bw, bx, by, bz, aw, bA, S, ax, bB, bC, bD int32
	var bE, ay, az, aA, n, B, aB, bF, bG, bH, bI, bJ, bK, bL, j, f int32
	var aC, c, aD, bM, bN, C, aE, aF, T, bO, aG, aH, bP, bQ, aI, aJ int32
	var bR, bS, bT, D, bU, aK, o, p, bV, bW, U, E, aL, bX, V, W int32
	var bY, bZ, aM, b0, g, aN, k, F, q, X, aO, b1, aP, b2, aQ, aR int32
	var aS, G, H, Y, aT, aU, Z, aV, aW, b3, aa, ab, b4, b5, aX, ac int32
	var l, ad, ae, b6, aY, af, b7, ag, b8, b9, ca, cb, cc, cd, r, ce int32
	var s, cf, aZ, cg int32
	var ch, ci, cj, ck int64
	a0 = m.G0
	b = a0 - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch a1 - 2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	Fn9524(m, 2, 3)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
c:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(aC-12)))
	if c == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if (j^1)&base.B2i32(bN != 2) == 0 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aH < 0 {
		goto x
	}
	if c == 0 {
		goto y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = bQ
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aH < aI {
		D = aJ
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	Fn8924(m, 0, 2, 8953259, b+16)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bL
	j = n
	f = i
	goto c
B:
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK
	j = 0
	f = h
	goto c
u:
	i = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[35]))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bl == 8 {
		goto C
	}
	P = e
D:
	if P == 0 {
		goto E
	}
	br = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Fn9525(m, 3, 1, br+16, 0, i)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if a3 != 15 {
		goto e
	}
	ch = *(*int64)(unsafe.Add(a, uint32(I)+16))
	ci = *(*int64)(unsafe.Add(a, uint32(I+23)))
	if ch^7521983781496907632|(ci^8389209344368074600) != 0 {
		goto e
	}
	Fn11863(m, 8192, 8939421, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[36]))
	if a5 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a6 == 2 {
		goto e
	}
	ah = 2
	Fn9524(m, ah, ah)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	t = 0
	Fn9525(m, 1, t, t, t, t)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
e:
	h = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[35]))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a9 == 8 {
		goto F
	}
	L = d
G:
	if L != 0 {
		goto H
	}
	Fn9525(m, 9, 1, 0, 18, h)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		goto b
	}
a:
	return
H:
	bj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Fn9525(m, 3, 1, bj+16, 0, h)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
f:
	x = l0 - -64
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao == 6 {
		goto B
	}
	if ao == 4 {
		goto I
	}
	bg = Fn9555(m, x, b+44, b+36, 2)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		j = 0
		f = h
		goto c
	}
	Fn9525(m, 9, 2, 0, 28, x)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
F:
	if d == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	u = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if u == d {
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bb&1 != 0 {
		goto J
	}
	al = u
K:
	v = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(v == d)
	if v == d {
		w = am
		goto g
	}
	if v != 0 {
		al = v
		goto K
	}
	w = am
g:
	an = w
L:
	if an != 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, _consts[35]))
	L = bd
	goto G
J:
	ai = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if ai == 0 {
		goto M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)+288))
	J = bc
	K = ai - 1
N:
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	ak = base.B2i32(aj == d)
	if aj == d {
		w = ak
		goto g
	}
	if K != 0 {
		J = J + 4
		K = K - 1
		goto N
	}
	w = ak
	goto g
M:
	an = 0
	goto L
I:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf
	j = ap
	f = h
	goto c
h:
	bt = *(*int32)(unsafe.Add(a, _consts[37]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bv != 9 {
		goto m
	}
	cj = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(Q+24))))
	if cj^7815279607919110000|(ck^116) != 0 {
		goto m
	}
	R = l0 - -64
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bw == 4 {
		goto O
	}
	by = Fn9548(m, R, b+40, 2)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		n = 0
		goto i
	}
	aw = 0
	Fn9525(m, 9, 2, aw, aw, R)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
C:
	if e == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	if y == e {
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bn&1 != 0 {
		goto P
	}
	at = y
Q:
	z = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = base.B2i32(z == e)
	if z == e {
		A = au
		goto j
	}
	if z != 0 {
		at = z
		goto Q
	}
	A = au
j:
	av = A
R:
	if av != 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, _consts[35]))
	P = bp
	goto D
P:
	aq = *(*int32)(unsafe.Add(a, uint32(y)+272))
	if aq == 0 {
		goto S
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)+288))
	N = bo
	O = aq - 1
T:
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	as = base.B2i32(ar == e)
	if ar == e {
		A = as
		goto j
	}
	if O != 0 {
		N = N + 4
		O = O - 1
		goto T
	}
	A = as
	goto j
S:
	av = 0
	goto R
E:
	Fn9525(m, 9, 1, 0, 18, i)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
i:
	B = l0 + 80
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aB == 6 {
		goto A
	}
	if aB == 4 {
		goto U
	}
	bG = Fn9555(m, B, b+44, b+36, 3)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		j = n
		f = i
		goto c
	}
	Fn9525(m, 9, 3, 0, 28, B)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	n = aA
	goto i
o:
	az = ay
	aA = 0
	goto n
m:
	S = l0 - -64
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ax != 4 {
		goto V
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	ay = bE
	goto o
O:
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	ay = bx
	goto o
V:
	if ax == 1 {
		goto W
	}
	bB = Fn9548(m, S, b+40, 2)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		n = 0
		goto i
	}
	Fn9525(m, 9, 2, 0, 1, S)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
W:
	az = 0
	aA = 1
	goto n
U:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF
	j = n
	f = i
	goto c
v:
	aD = 0
	Fn11869(m, aD, 8915411, aD)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
l:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aK != 0 {
		goto X
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ae < 0 {
		af = 9211045
		goto p
	}
	if c == 0 {
		goto Y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = b6
Z:
	if ae < aY {
		ag = ae
		goto q
	}
	af = 8481985
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	Fn11873(m, af, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bT + 1
	D = T
	goto l
w:
	C = aC - 8
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if aE < 0 {
		goto ab
	}
	T = aE
ac:
	if c == 0 {
		goto ad
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = bO
ae:
	if T < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
ab:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	T = aF
	goto ac
ad:
	aG = 0
	goto ae
x:
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
y:
	aI = 0
	goto z
q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	b8 = Fn27123(m, c, D, ag)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto af
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cb = Fn27121(m, c, D, ca)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = Fn27122(m, c, D, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	s = Fn9485(m, r&-8+24)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	aZ = s + 16
	if r != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(r+aZ))) = uint8(cg)
	goto b
X:
	o = aK + 16
	p = -1
	if c == 0 {
		l = p
		goto d
	}
	if o == 0 {
		l = p
		goto d
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bV == 0 {
		l = p
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bW == 0 {
		l = p
		goto d
	}
	U = o
ai:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if E == 34 {
		goto k
	}
	if E == 0 {
		goto aj
	}
	b0 = Fn25410(m, E)
	a = m.M
	if b0 == base.I32_extend8_s(E) {
		U = U + 1
		goto ai
	}
k:
	g = Fn27951(m, o)
	a = m.M
	if g == 0 {
		l = p
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aN != 0 {
		goto ak
	}
	aU = g
al:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(Z)
	aV = -1
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aW <= Z {
		ac = aV
		goto r
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = b3
	ab = Z
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b5 = Fn27948(m, g, b4)
	a = m.M
	if b5 == 0 {
		goto an
	}
	aX = ab + 1
	if aW != aX {
		aa = aa + 28
		ab = aX
		goto am
	}
	ac = aV
r:
	Fn27978(m, g)
	a = m.M
	l = ac
d:
	ad = l
ao:
	if 0 <= ad {
		ag = ad
		goto q
	}
	af = 8482057
	goto p
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aL <= 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = bX
	W = 0
ap:
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	bZ = Fn27948(m, o, bY)
	a = m.M
	if bZ == 0 {
		goto aq
	}
	aM = W + 1
	if aL != aM {
		V = V + 28
		W = aM
		goto ap
	}
	goto k
aq:
	ad = W
	goto ao
ak:
	k = g
	F = aN
	q = g
	X = 0
ar:
	if X&1 != 0 {
		goto as
	}
	aP = F & 255
	if aP == 34 {
		goto at
	}
	b2 = Fn25410(m, aP)
	a = m.M
	aQ = b2
au:
	aR = aQ
	aS = k
av:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aR)
	G = aS
	H = q + 1
	Y = X
s:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if aT != 0 {
		k = G + 1
		F = aT
		q = H
		X = Y
		goto ar
	}
	aU = H
	goto al
as:
	if F&255 != 34 {
		aQ = F
		goto au
	}
	aO = 34
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if b1 == aO {
		aR = aO
		aS = k + 1
		goto av
	}
	G = k
	H = q
	Y = 0
	goto s
at:
	G = k
	H = q
	Y = 1
	goto s
an:
	ac = ab
	goto r
Y:
	aY = 0
	goto Z
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
ag:
	base.MemoryCopy(m, aZ, cb, r)
	goto ah
}
func Fn4740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, h, y, z, c, i, A, j, B, C, D, E int32
	var F, k, G, H, l, I, n, J, K, L, N, O, P, Q, o, p int32
	var e, q, R, S, T, r, U, V, W, f, d, X, Y, s, Z, aa int32
	var ab, g, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var t, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ int64
	_, _, _, _, _, _, _, _ = B, G, ai, aq, av, aE, aH, aN
	u = m.G0
	b = u - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 104
	w = Fn9560(m, v, 9030125, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	c = h - z
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if D != 1 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+228)))
	if E&128 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[40]))
	k = 0
	G = Fn10001(m, F, k, 8751717, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 192
	return
a:
	return
g:
	A = *(*int32)(unsafe.Add(a, _consts[38]))
	j = 0
	B = Fn10001(m, A, j, 8490495, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 12288
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	if I&64 != 0 {
		goto h
	}
	n = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	J = *(*int32)(unsafe.Add(a, _consts[41]))
	K = Fn9570(m, b+168, J, 2, b - -64, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[42]))
	O = Fn9570(m, b+152, N, 1, b+168, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn11796(m, b+168)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	o = b + 152
	p = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e == p {
		f = o
		d = p
		goto d
	}
	q = 0
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R == q {
		f = o
		d = q
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if T&64 != 0 {
		goto j
	}
	r = 262
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	U = *(*int32)(unsafe.Add(a, _consts[43]))
	V = Fn9570(m, b+136, U, 2, b - -64, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto l
	}
	f = b + 136
	d = 1
d:
	X = Fn11253(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	g = Fn9183(m, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	if g == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+229)))
	if al&1 == 0 {
		goto e
	}
	am = Fn4880(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != -1 {
		goto e
	}
	Fn11796(m, b+152)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
o:
	aq = Fn9230(m, g, 3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int32)(unsafe.Add(a, _consts[44]))
	av = Fn10001(m, au, 0, 8787063, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
h:
	n = 6
	goto i
l:
	Fn11796(m, b+152)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
j:
	r = 6
	goto k
m:
	Fn11796(m, b+152)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if d != 0 {
		goto p
	}
q:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[44]))
	ai = Fn10001(m, ah, 0, 8831270, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
p:
	Fn11796(m, b+136)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto q
e:
	ax = Fn7041(m, f, 3601, b+112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn11796(m, b+152)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ax == 0 {
		goto r
	}
	if d != 0 {
		goto s
	}
f:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aN = Fn9230(m, aM, 3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
n:
	Fn11796(m, b+136)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto o
r:
	if d != 0 {
		goto t
	}
u:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(aB)+184)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = Fn4818(m, aD, b+188)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	aG = *(*int32)(unsafe.Add(a, _consts[44]))
	aH = Fn10001(m, aG, 0, 8580213, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn9438(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
t:
	Fn11796(m, b+136)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto u
s:
	Fn11796(m, b+136)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5450(m *base.Module, l0 int32) int32 {
	a := m.M
	var aW, X, aX, aY, r, s, aZ, b, a0, a1, t, Y, u, Z, v, a2 int32
	var a3, aa, a4, a5, i, j, ab, ac, ad, a6, ae, w, k, a7, a8, af int32
	var a9, ag, ah, ai, aj, f, ba, bb, bc, bd, ak, be, al, am, x, an int32
	var l, y, ao, ap, bf, z, bg, bh, n, aq, A, ar, as, bi, B, C int32
	var D, bj, bk, bl, at, bm, au, av, E, d, aw, bn, F, bo, G, bp int32
	var H, bq, br, bs, g, ax, bt, ay, az, I, J, bu, bv, bw, aA, bx int32
	var aB, aC, aD, by, K, bz, L, bA, N, bB, bC, bD, h, aE, bE, aF int32
	var O, P, Q, bF, bG, bH, aG, bI, aH, aI, aJ, bJ, bK, bL, bM, bN int32
	var bO, R, bP, bQ, bR, bS, c, bT, aK, bU, bV, S, T, bW, aL, U int32
	var aM, o, p, bX, aN, bY, bZ, aO, V, aP, W, q, aQ, aR, b0, aS int32
	var b1, b2, b3, e, b4, aT, b5, b6, b7, b8, b9, aU, ca, aV, cb int32
	var cc int64
	_, _, _, _, _, _, _, _, _, _, _, _ = a0, a2, a7, bb, bk, bq, bv, bB, bG, bT, bU, b8
	aW = *(*int32)(unsafe.Add(a, _consts[45]))
	X = Fn11250(m, aW, 8641860, 27)
	a = m.M
	if X != 0 {
		goto j
	}
	r = 0
k:
	if r != 0 {
		goto l
	}
	s = 0
m:
	aZ = m.G0
	b = aZ - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	a0 = Fn11736(m, b+8, 128, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = Y + 9
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(u) < uint32(Z) {
		i = t
		j = u
		ab = Y
		ac = Z
		goto o
	}
	v = u
p:
	a2 = Fn11736(m, b+8, v, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = aa
	j = v
	ab = a4
	ac = a5
o:
	ad = i + ab
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	*(*uint8)(unsafe.Add(a, uint32(ad)+24)) = uint8(a6)
	cc = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = cc
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	k = w + j
	if uint32(ac) <= uint32(k) {
		goto q
	}
	ag = i
	ah = j
r:
	if w != 0 {
		goto s
	}
t:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = k
	f = k + 1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ba) <= uint32(f) {
		goto u
	}
	ak = aj
v:
	be = 58
	*(*uint8)(unsafe.Add(a, uint32(ak+f+15))) = uint8(be)
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = f
	am = b + 47
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x < 0 {
		goto w
	}
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(bh)
	n = x
	aq = am
x:
	A = aq - 1
	ar = 10
	as = base.I32_div_u_s(n, ar)
	bi = n - as*ar | 48
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bi)
	if 9 < uint32(n) {
		n = as
		aq = A
		goto x
	}
	B = A
y:
	C = am - B
	D = C + f
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bj) <= uint32(D) {
		goto z
	}
	au = f
	av = al
A:
	if C != 0 {
		goto B
	}
C:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = D
	if s != 0 {
		goto D
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(E+bR)+16)) = uint8(bS)
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 48
	bT = 25636484
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK == 0 {
		goto E
	}
	S = aK
F:
	T = *(*int32)(unsafe.Add(a, _consts[48]))
	bW = *(*int32)(unsafe.Add(a, _consts[49]))
	aL = *(*int32)(unsafe.Add(a, uint32(T+(bW|S)<<2)))
	if aL == -1 {
		goto G
	}
	U = aL + T
	aM = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aM == c {
		W = U
		goto f
	}
	o = U
	p = aM
H:
	bX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bX != S {
		goto d
	}
	if p == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aN != bY {
		goto d
	}
	bZ = Fn27942(m, p+16, c+16, aN)
	a = m.M
	if bZ == 0 {
		W = o
		goto f
	}
d:
	aO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aO == -1 {
		goto I
	}
	V = aO + T
	aP = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if aP != c {
		o = V
		p = aP
		goto H
	}
	W = V
f:
	q = W
g:
	if q != 0 {
		goto J
	}
	e = Fn9514(m, 1, 32)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aT = 0
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b7 = *(*int32)(unsafe.Add(a, _consts[50]))
	b8 = Fn11512(m, c+16, b6, e, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aU&64 != 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = ca - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto h
	}
	if aU&128 != 0 {
		goto K
	}
	Fn9438(m, c)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
h:
	return e
j:
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	r = aY
	goto k
l:
	s = r + 16
	goto m
a:
	return 0
n:
	v = 9
	goto p
q:
	a7 = Fn11736(m, b+8, k, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = af
	ah = a9
	goto r
s:
	ai = 16
	base.MemoryCopy(m, ag+ah+ai, ae+ai, w)
	goto t
u:
	bb = Fn11736(m, b+8, f, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ak = bd
	goto v
w:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(an)
	l = an - x
	y = b + 46
L:
	ao = 10
	ap = base.I32_div_u_s(l, ao)
	bf = l - ap*ao | 48
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bf)
	z = y - 1
	if 9 < uint32(l) {
		l = ap
		y = z
		goto L
	}
	bg = 45
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bg)
	B = z
	goto y
z:
	bk = Fn11736(m, b+8, D, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = bm
	av = at
	goto A
B:
	base.MemoryCopy(m, au+av+16, B, C)
	goto C
D:
	d = s
c:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aw - 97 {
	case 0:
		goto M
	case 1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 12, 13, 14, 16, 17, 18, 19:
		goto b
	case 8:
		goto N
	case 15:
		goto O
	case 20:
		goto P
	default:
	}
	if aw != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R == 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(R+bP)+16)) = uint8(bQ)
	goto e
b:
	d = d + 1
	goto c
M:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn5470(m, b+8, bM, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
O:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn5470(m, b+8, 0, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	d = d + 1
	goto c
P:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K == 0 {
		goto Q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = bz + 1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(L) < uint32(bA) {
		h = L
		aE = K
		goto R
	}
	N = L
S:
	bB = Fn11736(m, b+8, N, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = N
	aE = bD
R:
	bE = 58
	*(*uint8)(unsafe.Add(a, uint32(h+aE+15))) = uint8(bE)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = h
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = P + h
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bF) <= uint32(Q) {
		goto T
	}
	aH = h
	aI = aF
U:
	if P != 0 {
		goto V
	}
W:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = Q
	d = d + 1
	goto c
N:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bn == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F == 0 {
		goto X
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = bo + 1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(G) < uint32(bp) {
		g = G
		ax = F
		goto Y
	}
	H = G
Z:
	bq = Fn11736(m, b+8, H, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = H
	ax = bs
Y:
	bt = 58
	*(*uint8)(unsafe.Add(a, uint32(g+ax+15))) = uint8(bt)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = g
	az = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	I = *(*int32)(unsafe.Add(a, uint32(az)+12))
	J = I + g
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bu) <= uint32(J) {
		goto aa
	}
	aB = g
	aC = ay
ab:
	if I != 0 {
		goto ac
	}
ad:
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = J
	d = d + 1
	goto c
X:
	H = 1
	goto Z
aa:
	bv = Fn11736(m, b+8, J, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = bx
	aC = aA
	goto ab
ac:
	aD = 16
	base.MemoryCopy(m, aB+aC+aD, az+aD, I)
	goto ad
Q:
	N = 1
	goto S
T:
	bG = Fn11736(m, b+8, Q, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = bI
	aI = aG
	goto U
V:
	aJ = 16
	base.MemoryCopy(m, aH+aI+aJ, O+aJ, P)
	goto W
E:
	bU = Fn11765(m, c)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = bV
	goto F
G:
	q = 0
	goto g
I:
	q = 0
	goto g
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aR&64 != 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto i
	}
	if aR&128 != 0 {
		goto ae
	}
	Fn9438(m, c)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
i:
	b3 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	return b3
ae:
	Fn27978(m, c)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	return b1
K:
	Fn27978(m, c)
	a = m.M
	return e
}
func Fn7197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, a4, b, Q, a5, A, B, a6, R, a7, a8, an, a9, ba, bb, bc int32
	var S, ao, ap, bd, aq, be, bf, T, ar, as, at, au, av, bg, r, bh int32
	var aw, U, ax, k, V, C, ay, az, W, D, E, X, Y, aA, bi, F int32
	var c, d, aB, s, bj, aC, aD, aE, G, H, aF, bk, aG, aH, aI, e int32
	var I, aJ, bl, f, i, aK, bm, l, t, aL, Z, bn, aM, bo, n, aa int32
	var bp, bq, br, aN, bs, aO, ab, J, aP, bt, u, ac, bu, K, L, ad int32
	var bv, bw, bx, o, by, bz, p, ae, bA, af, bB, aQ, bC, ag, ah, aR int32
	var aS, aT, aU, N, O, aV, bD, aW, aX, aY, v, aZ, g, P, bE, bF int32
	var ai, a0, bG, bH, bI, bJ, bK, bL, bM, h, bN, q, aj, bO, ak, bP int32
	var a1, bQ, al, am, a2, a3, w, x, y, z, bR int32
	var bS int64
	j = 0
	a4 = m.G0
	b = a4 - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Q-5) <= 4294967292 {
		goto p
	}
	A = l0 + 48
	B = 9
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a6 != 7 {
		goto q
	}
	R = l0 - -64
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a7 == 4 {
		goto r
	}
	an = 2
	a9 = Fn9548(m, R, b+12, an)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto g
	}
	w = R
	x = j
	y = an
	z = B
c:
	Fn9525(m, z, y, 0, x, w)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
p:
	Fn9524(m, 2, 4)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		w = j
		x = j
		y = j
		z = 1
		goto c
	}
a:
	return
q:
	w = A
	x = 6
	y = 1
	z = B
	goto c
g:
	if Q == 2 {
		goto s
	}
	S = l0 + 80
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ao != 4 {
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	T = 0
h:
	if Q != 4 {
		r = 0
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ar == 3 {
		r = 1
		goto d
	}
	as = 2
	if ar != as {
		goto u
	}
	r = 0
d:
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	aw = *(*int32)(unsafe.Add(a, uint32(bh)+24))
	if T == 0 {
		k = aw
		V = r
		goto v
	}
	U = aw
	ax = r
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	k = U
	V = ax
v:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k < C {
		goto x
	}
	if C < 0 {
		goto y
	}
	D = C
z:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E < 0 {
		goto A
	}
	if uint32(D+E) <= uint32(k) {
		Y = E
		goto B
	}
	X = k - D
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	Y = X
B:
	if Y <= 0 {
		goto D
	}
	aA = Fn11256(m, Y)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	F = *(*int32)(unsafe.Add(a, uint32(A)))
	c = *(*int32)(unsafe.Add(a, uint32(F)+16))
	d = *(*int32)(unsafe.Add(a, uint32(F)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(F)+24))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if bj&4 != 0 {
		goto E
	}
	if aB == d {
		goto F
	}
	aT = d * 24
	aU = c + aT
	if d == 0 {
		v = aU
		goto e
	}
	N = c
	O = 0
	aV = aT
G:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(N+8))))
	if bD != 0 {
		goto H
	}
	aW = O
I:
	aX = 24
	aY = aV - aX
	if aY != 0 {
		N = N + aX
		O = aW
		aV = aY
		goto G
	}
	v = aU
e:
	aZ = c + d*24
	if v == aZ {
		goto b
	}
	g = v
	P = 0
J:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if bE != 0 {
		goto K
	}
	a2 = P
L:
	a3 = g + 24
	if a3 != aZ {
		g = a3
		P = a2
		goto J
	}
	goto b
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	goto g
s:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	U = bc
	ax = j
	goto w
M:
	aq = 3
	be = Fn9548(m, S, b+8, aq)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		w = S
		x = ap
		y = aq
		z = B
		goto c
	}
	T = 0
	goto h
t:
	ap = 1
	if ao != ap {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	T = 1
	goto h
u:
	at = 4
	au = l0 + 96
	av = Fn9545(m, au, at)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if av == 2 {
		w = au
		x = as
		y = at
		z = B
		goto c
	}
	r = base.B2i32(av != 0)
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
y:
	ay = k + C
	az = 0
	if az < ay {
		goto N
	}
	W = az
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	D = W
	goto z
N:
	W = ay
	goto O
A:
	X = k - D + E
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
E:
	aC = base.B2i32(aB != d)
	if aC == 0 {
		goto P
	}
	aD = d << 4
	aE = c + aD
	if d == 0 {
		e = aE
		goto f
	}
	G = c
	H = 0
	aF = aD
Q:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if bk != 0 {
		goto R
	}
	aG = H
S:
	aH = 16
	aI = aF - aH
	if aI != 0 {
		G = G + aH
		H = aG
		aF = aI
		goto Q
	}
	e = aE
f:
	I = c + d<<4
	aJ = 0
	if V&(base.B2i32(s != aJ)|aC) == aJ {
		goto T
	}
	if e == I {
		goto b
	}
	K = e
	L = 0
	ad = (e - c) >> 4
U:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(K+8))))
	if bv != 0 {
		goto V
	}
	aR = L
W:
	aS = K + 16
	if aS != I {
		K = aS
		L = aR
		ad = ad + 1
		goto U
	}
	goto b
P:
	e = c + s<<4
	goto f
R:
	if !(s <= H) {
		aG = H + 1
		goto S
	}
	e = G
	goto f
T:
	Fn11262(m, aA)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if e == I {
		u = i
		ac = i
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aK) <= uint32(i) {
		u = i
		ac = i
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = e
	t = bm + i<<4
	aL = aK
	Z = i
X:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	switch bn {
	case 0:
		aO = t
		ab = aL
		J = Z
		goto Y
	default:
		n = l
	case 10:
		goto Z
	}
j:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if bp != 0 {
		goto aa
	}
	aN = aa
ab:
	bS = *(*int64)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = bS
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aO = t + 16
	ab = bs
	J = Z + 1
Y:
	aP = l + 16
	if base.B2i32(I != aP)&base.B2i32(uint32(J) < uint32(ab)) != 0 {
		l = aP
		t = aO
		aL = ab
		Z = J
		goto X
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	u = J
	ac = bt
i:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bu + (u - ac)
	goto b
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bo != 1 {
		n = l
		goto j
	}
	n = aM + 8
	goto j
aa:
	bq = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bq + 1
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = br
	goto ab
V:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bw <= L {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = Fn11299(m, bx, ad, K)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if bz == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bA != 10 {
		goto ac
	}
	if ae != 1 {
		goto ad
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if aQ&65280 == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bC
	ah = af
l:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
k:
	aR = L + 1
	goto W
ac:
	ag = ae
	ah = p
	goto l
ad:
	ag = ae
	ah = p
	goto l
F:
	v = c + s*24
	goto e
H:
	if !(s <= O) {
		aW = O + 1
		goto I
	}
	v = N
	goto e
K:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bF <= P {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if a0 != 0 {
		goto ae
	}
	if V != 0 {
		goto af
	}
	bL = Fn11301(m, ai, g)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	h = bL
m:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if bN == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bO != 10 {
		goto ag
	}
	if aj != 1 {
		goto ah
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if a1&65280 == 0 {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bQ
	am = ak
o:
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
n:
	a2 = P + 1
	goto L
ae:
	bG = Fn11284(m, ai, a0, g)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	h = bG
	goto m
af:
	bI = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bJ = Fn11299(m, ai, bI, g)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	h = bJ
	goto m
ag:
	al = aj
	am = q
	goto o
ah:
	al = aj
	am = q
	goto o
}
func Fn7201(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, av, l, h, aw, z, ax, A, B, i, ay, G, H, az, I, J int32
	var aA, aB, aC, K, c, aD, aE, L, aF, d, N, aG, aH, e, q, aI int32
	var aJ, aK, aL, O, aM, P, aN, t, Q, aO, aP, R, S, aQ, T, aR int32
	var aS, aT, aU, aV, aW, U, aX, f, aY, aZ, u, V, W, a0, a1, n int32
	var C, r, X, a2, Y, a3, o, D, a4, a5, a6, Z, E, aa, ab, ac int32
	var a7, v, ad, ae, a8, b, a9, ba, af, bb, j, ag, ah, ai, bc, k int32
	var g, bd, aj, be, ak, al, bf, s, bg, bh, bi, bj, bk, bl, bm, bn int32
	var am, bo, an, bp, bq, br, bs, bt, bu, ao, ap, p, w, aq, ar, as int32
	var F, bv, bw, bx, at, by int32
	var au, bz, x, bA, bB int64
	_, _ = bt, bw
	y = 0
	av = m.G0
	l = av - 32
	m.G0 = l
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aw&8 != 0 {
		goto j
	}
	if h != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
b:
	m.G0 = l + 32
	return
j:
	z = 0
	Fn9525(m, 10, h, z, z, z)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		goto b
	}
c:
	return
k:
	A = l0 + 48
	B = y
	i = A
	au = 0
l:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if ay != 7 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(aE)+24)))
	x = au + bz
	L = B + 1
	if h != L {
		B = L
		i = i + 16
		au = x
		goto l
	}
	if 33554432 <= uint64(x) {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	if h != 2 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aG == 0 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if aH != 0 {
		goto d
	}
	e = d
	q = A
p:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aI&4 != 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if P != 0 {
		goto r
	}
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	T = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if T&65280 == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aR + 1
	goto b
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if G == 10 {
		goto t
	}
	I = i
	J = G
u:
	switch J&255 - 2 {
	case 0:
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
	case 8, 9, 13, 15:
		goto D
	case 10:
		goto E
	case 11:
		goto F
	case 12:
		goto G
	case 14:
		goto H
	case 16:
		goto I
	case 17:
		goto J
	default:
		K = 8710061
	}
K:
	c = K
a:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	Fn9532(m, B+1, 8677769, l+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	goto b
I:
	K = 8704188
	goto K
w:
	c = 8779819
	goto a
v:
	c = 8799752
	goto a
D:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	c = 8493834
	goto a
H:
	c = 8894789
	goto a
G:
	c = 8890053
	goto a
A:
	c = 8414624
	goto a
F:
	c = 8837936
	goto a
E:
	c = 8838188
	goto a
C:
	c = 8868385
	goto a
z:
	c = 8757634
	goto a
y:
	c = 8493975
	goto a
x:
	c = 8459706
	goto a
B:
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	c = aC + 16
	goto a
t:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	I = H + 8
	J = az
	goto u
n:
	*(*int32)(unsafe.Add(a, uint32(l))) = 33554432
	Fn11869(m, 0, 8431806, l)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	goto b
d:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aS&4 != 0 {
		goto L
	}
	b = Fn11256(m, base.I32_wrap_i64(x))
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	Fn11264(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if af == 0 {
		p = b
		w = y
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = bb
	ag = af * 24
M:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if ah == 0 {
		goto g
	}
	if ah != 10 {
		k = j
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	bc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bc != 1 {
		k = j
		goto h
	}
	k = ai + 8
h:
	g = *(*int32)(unsafe.Add(a, uint32(j+20)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if bd != 0 {
		goto N
	}
O:
	if g != 0 {
		goto P
	}
	bt = Fn11301(m, b, k)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
g:
	ao = 24
	ap = ag - ao
	if ap != 0 {
		j = j + ao
		ag = ap
		goto M
	}
	p = b
	w = y
e:
	if h != 1 {
		goto Q
	}
R:
	if w == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = by + 1
	goto b
o:
	e = N
	q = l0 - -64
	goto p
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aJ != aK {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if O&65280 == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + 1
	goto b
r:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = aN + 20
	Q = P * 24
S:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(t-12))))
	if aO != 0 {
		goto T
	}
U:
	R = 24
	S = Q - R
	if S != 0 {
		t = t + R
		Q = S
		goto S
	}
	goto s
T:
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if aP == 0 {
		goto d
	}
	goto U
L:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aT != aU {
		goto f
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if aV == 0 {
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aW&192 != 0 {
		goto f
	}
	U = 1
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX == U {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		p = d
		w = U
		goto e
	}
f:
	f = Fn11256(m, base.I32_wrap_i64(x))
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Fn11262(m, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+20))
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if V != 0 {
		goto V
	}
	v = u
	ad = u
W:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ae
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a8 + (v - ad)
	p = f
	w = ae
	goto e
V:
	W = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = a0
	C = u
	r = a1 + u<<(uint(W)%32)
	X = V << (uint(W) % 32)
X:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	switch a2 {
	case 0:
		E = C
		aa = r
		goto Y
	default:
	case 10:
		goto Z
	}
	o = n
i:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if a4 != 0 {
		goto aa
	}
	Z = D
ab:
	bA = *(*int64)(unsafe.Add(a, uint32(o)+4))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	E = C + 1
	aa = r + 16
Y:
	ab = 16
	ac = X - ab
	if ac != 0 {
		n = n + ab
		C = E
		r = aa
		X = ac
		goto X
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = E
	ad = a7
	goto W
Z:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a3 != 1 {
		o = n
		goto i
	}
	o = Y + 8
	goto i
aa:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = a6
	goto ab
N:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = be + 1
	goto O
P:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak + 1
	bB = *(*int64)(unsafe.Add(a, uint32(k)))
	al = ak * 24
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = al + bf
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(s))) = bB
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bh&64 != 0 {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi & -17
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bj&64 == 0 {
		goto ad
	}
ae:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bl == 0 {
		bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
		bn = Fn11766(m, g+16, bm)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = bn
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = g
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = am
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = (am | bo) << 2
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(an+bp)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(br+an))) = al
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bs + 1
	goto g
ad:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bk + 1
	goto ae
Q:
	aq = 2
	if uint32(h) <= uint32(aq) {
		goto af
	}
	ar = h
ag:
	as = ar - 1
	F = l0 - -64
ah:
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	bw = Fn7198(m, p, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	at = as - 1
	if at != 0 {
		as = at
		F = F + 16
		goto ah
	}
	goto R
af:
	ar = aq
	goto ag
}
func Fn7524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, ax, b, r, n, c, ay, j, B, C, az, D, E, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, F, s, aK, aL, aM, G, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, H, I, aX, J, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, o, k, t, K, L, N, a9, O, P, Q int32
	var R, S, u, T, U, V, W, ba, X, v, Y, Z, aa, bb, ab, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, ac, w, x, bm, bn, bo, bp int32
	var bq, l, br, p, bs, d, h, e, ad, ae, af, bt, ag, ah, bu, bv int32
	var bw, bx, g, i, f, ai, aj, ak, by, al, am, bz, bA, bB, bC, bD int32
	var bE, bF, bG, q int32
	var an, ao, bH, bI, bJ, bK, bL, ap, aq, ar, bM, bN, bO, bP, bQ, bR int64
	var bS, as, bT, at, au, av, bU, bV, bW, bX, bY, bZ, b0, aw, y, z int64
	var b1, b2 int64
	_, _, _, _ = aL, br, bB, bF
	A = 0
	ax = m.G0
	b = ax - 704
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = A
	r = -1
	if l3 == A {
		q = r
		goto d
	}
	n = 0
	c = Fn7520(m, l0, l1, n, l4, n, b+700, n, n)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+700))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 420
	B = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if B != 0 {
		goto n
	}
	C = 9215187
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	Fn9247(m, c, 9349742, b - -64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(D)
	E = 32768
	aA = Fn9244(m, c, b+176, 511, D)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		s = E
		goto i
	}
p:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if 9 < uint32((aC-48)&255) {
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if 9 < uint32((aD-48)&255) {
		goto e
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+178)))
	if 9 < uint32((aE-48)&255) {
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+179)))
	if aF == 32 {
		goto q
	}
e:
	aG = Fn9244(m, c, b+176, 511, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto p
	}
	s = E
i:
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aK | s
	aL = Fn9240(m, c, 9350478, 8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(G)
	aN = Fn9244(m, c, b+176, 511, G)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto c
	}
r:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if 9 < uint32((aP-48)&255) {
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if 9 < uint32((aQ-48)&255) {
		goto f
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+178)))
	if 9 < uint32((aR-48)&255) {
		goto f
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+179)))
	if aS == 32 {
		goto s
	}
f:
	aT = Fn9244(m, c, b+176, 511, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto r
	}
c:
	if j != 0 {
		goto t
	}
j:
	if c == 0 {
		q = r
		goto d
	}
	bF = Fn9230(m, c, 3)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	q = r
d:
	m.G0 = b + 704
	return q
a:
	return 0
n:
	C = B + 16
	goto o
q:
	aI = Fn27940(m, b+176, 0, 10)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if uint32(aI-300) < 4294967196 {
		goto u
	}
	F = 16457
v:
	s = F
	goto i
u:
	F = 32768
	goto v
s:
	aV = Fn27940(m, b+176, 0, 10)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if uint32(aV-300) < 4294967196 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if H != 0 {
		goto w
	}
	I = 9215187
x:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	Fn9247(m, c, 9349732, b+48)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(J)
	aY = Fn9244(m, c, b+176, 511, J)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto k
	}
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if 9 < uint32((a0-48)&255) {
		goto g
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if 9 < uint32((a1-48)&255) {
		goto g
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+178)))
	if 9 < uint32((a2-48)&255) {
		goto g
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+179)))
	if a3 == 32 {
		goto z
	}
g:
	a4 = Fn9244(m, c, b+176, 511, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto y
	}
k:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	if a8&64 == 0 {
		goto c
	}
	an = 0
A:
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = an
	Z = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if Z != 0 {
		goto B
	}
	aa = 9215187
C:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	Fn9247(m, c, 9349722, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(ab)
	bc = Fn9244(m, c, b+176, 511, ab)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto b
	}
D:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if 9 < uint32((be-48)&255) {
		goto h
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if 9 < uint32((bf-48)&255) {
		goto h
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+178)))
	if 9 < uint32((bg-48)&255) {
		goto h
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+179)))
	if bh == 32 {
		goto E
	}
h:
	bi = Fn9244(m, c, b+176, 511, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto D
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = -1
F:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = y
	*(*int64)(unsafe.Add(a, uint32(l3)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = y
	z = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = z
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = 4096
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+48))
	b2 = base.I64_div_s(b1+4095, int64(4096))
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = base.I64_extend32_s(b2)
	bB = Fn9230(m, c, 3)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn8076(m, j)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	q = 0
	goto d
w:
	I = H + 16
	goto x
G:
	o = b + 176 | 4
l:
	k = o + 1
	t = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	K = t & 255
	if K == 32 {
		o = k
		goto l
	}
	if 4294967290 < uint32(t-14) {
		o = k
		goto l
	}
	L = 1
	switch K - 43 {
	case 0:
		N = L
		goto m
	default:
	case 2:
		goto H
	}
	O = k - 1
	P = t
	Q = L
I:
	R = 0
	S = P - 48
	if uint32(S) <= 9 {
		goto J
	}
	v = R
K:
	if Q != 0 {
		goto L
	}
	Y = v
M:
	an = base.I64_extend_i32_s(Y)
	goto A
z:
	a6 = Fn27940(m, b+176, 0, 10)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if 4294967195 < uint32(a6-300) {
		goto G
	}
	goto k
m:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	O = k
	P = a9
	Q = N
	goto I
H:
	N = 0
	goto m
J:
	u = O + 1
	T = S
	U = R
N:
	V = 10
	W = U*V - T
	ba = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	X = ba - 48
	if uint32(X) < uint32(V) {
		u = u + 1
		T = X
		U = W
		goto N
	}
	v = W
	goto K
L:
	Y = 0 - v
	goto M
B:
	aa = Z + 16
	goto C
E:
	bk = Fn27940(m, b+176, 0, 10)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 213 {
		goto b
	}
	ac = b + 176 | 3
O:
	w = ac + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if x != 0 {
		goto P
	}
Q:
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 148
	bm = Fn27919(m, w, 8949387, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 6 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo - 1900
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bp - 1
	bq = m.G0
	l = bq - 16
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	ao = 1000000000
	br = Fn27713(m, 0, ao, l+8)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(l)+8))
	bI = base.I64_div_u_s(bH, ao)
	m.G0 = l + 16
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	p = b + 80
	bJ = *(*int64)(unsafe.Add(a, uint32(b+72)))
	bs = Fn27782(m, bJ, p)
	a = m.M
	if bs < 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = 24458854
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = 0
	d = p
S:
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = -1
	bK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	h = m.G0
	e = h + -64
	m.G0 = e
	bL = Fn27787(m, d)
	a = m.M
	ad = h + -16
	ae = h + -12
	af = h + -8
	Fn27785(m, ad, ae, h+-52, af)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if ah != bu {
		goto T
	}
	ap = 0
U:
	if 0 <= ah {
		goto V
	}
	aq = 0
W:
	ar = bL - (aq + base.I64_extend_i32_s(ag))
	Fn27785(m, ad, ae, h+-52, af)
	a = m.M
	bM = int64(*(*int32)(unsafe.Add(a, uint32(e)+52)))
	bv = Fn27782(m, ar+bM, h+-48)
	a = m.M
	if 0 <= bv {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 61
	as = -1
Y:
	m.G0 = e - -64
	bw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bx + base.I32_wrap_i64(bK-as)
	g = b + 128
	i = m.G0
	f = i + -64
	m.G0 = f
	bT = Fn27787(m, g)
	a = m.M
	ai = i + -16
	aj = i + -12
	ak = i + -8
	Fn27785(m, ai, aj, i+-52, ak)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(f)+52))
	am = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if am != bz {
		goto Z
	}
	at = 0
aa:
	if 0 <= am {
		goto ab
	}
	au = 0
ac:
	av = bT - (au + base.I64_extend_i32_s(al))
	Fn27785(m, ai, aj, i+-52, ak)
	a = m.M
	bU = int64(*(*int32)(unsafe.Add(a, uint32(f)+52)))
	bA = Fn27782(m, av+bU, i+-48)
	a = m.M
	if 0 <= bA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 61
	aw = -1
ae:
	m.G0 = f - -64
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = aw
	goto F
P:
	if uint32((x-58)&255) < 246 {
		ac = w
		goto O
	}
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[2])) = 61
	d = 0
	goto S
T:
	ap = base.I64_extend_i32_s(bt - ag)
	goto U
V:
	aq = ap
	goto W
X:
	bN = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bS
	as = ar
	goto Y
Z:
	at = base.I64_extend_i32_s(by - al)
	goto aa
ab:
	au = at
	goto ac
ad:
	bV = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = b0
	aw = av
	goto ae
t:
	Fn8076(m, j)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn7777(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, f, L, aw, B, ax, ay, N, O, az, g, y, C, D int32
	var P, Q, R, aA, S, z, E, aB, aC, T, aD, aE, U, V, W, X int32
	var h, i, j, k, aF, l, Y, aG, F, G, Z, aa, ab, ac, aH, H int32
	var ad, n, o, aI, aJ, aK, aL, aM, ae, af, aN, p, aO, aP, q, aQ int32
	var aR, aS, aT, aU, ag, aV, ah, I, r, aW, aX, aY, s, aZ, a0, a1 int32
	var a2, ai, a3, aj, a4, t, a5, a6, u, a7, ak, al, a8, a9, ba, am int32
	var bb, an, bc, v, bd, be, bf, bg, bh, e, w, bi, bj, bk, ao, bl int32
	var ap, bm, bn, aq, bo, x, bp, bq, ar, br, bs, bt, bu int32
	var J, bv, as, K, A float64
	var at, au, av int64
	_ = aR
	c = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-7) <= 4294967289 {
		goto t
	}
	B = l0 + 48
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ax == 6 {
		goto u
	}
	N = 1
	O = Fn9542(m, B, N)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if O != 0 {
		g = O
		goto k
	}
	h = B
	i = 9
	j = 4
	k = N
c:
	Fn9525(m, i, k, 0, j, h)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
e:
	m.G0 = b - -64
	return
l:
	Fn9208(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if H != 0 {
		goto v
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if aM&16 != 0 {
		p = 0
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, _consts[51]))
	if ae != 0 {
		p = ae
		goto f
	}
	af = Fn9266(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = af
	p = af
f:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if aO&1 == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = Fn9227(m, g+16, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 16
	aR = Fn11843(m, d+-20, 0, 8559761, d+-48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aT&64 != 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = aU - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto g
	}
	Fn9438(m, q)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
g:
	ah = 0
	if base.F64_lt(A, float64(0)) != 0 {
		I = ah
		goto m
	}
	if base.F64_ge(A, float64(1.844674407370955e+13)) != 0 {
		I = ah
		goto m
	}
	at = base.I64_trunc_sat_f64_u(base.F64_mul(A, float64(1e+06)))
	au = 1000000
	av = base.I64_div_u_s(at, au)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at - av*au
	I = d + -16
m:
	if n == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aW != 0 {
		goto w
	}
	Fn11797(m, r+8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
n:
	if o == 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aZ != 0 {
		goto x
	}
	Fn11797(m, s+8)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 6
	a2 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a2
o:
	ai = 16
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	t = Fn9276(m, g+ai, a3, 8, int32(uint32(aj)>>1)&2|aj<<3&ai, a4, I, p, d+-32, d+-24)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn9209(m, p)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if t != 0 {
		goto h
	}
	u = Fn7904(m, g)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ak != 0 {
		goto y
	}
	al = 8589576
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	Fn8924(m, 0, 2, 9233157, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if a9&64 != 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	am = ba - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto h
	}
	Fn9438(m, u)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if an != 0 {
		goto A
	}
B:
	if t == 0 {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if x == 0 {
		goto i
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if bp&64 != 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	ar = bq - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto i
	}
	Fn9438(m, x)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
i:
	bs = *(*int32)(unsafe.Add(a, uint32(t)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = bs
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(t)+64)))
	bu = bt | 16
	*(*uint16)(unsafe.Add(a, uint32(t)+64)) = uint16(bu)
	goto e
p:
	aH = *(*int32)(unsafe.Add(a, _consts[53]))
	H = Z
	ad = ac
	A = base.F64_convert_i32_s(aH)
	n = aa
	o = ab
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	Z = c
	aa = F
	ab = G
	ac = l1 + 8
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	Y = l1 + 8
	if S != 0 {
		Z = l
		aa = y
		ab = C
		ac = Y
		goto p
	}
	if uint64(base.I64_reinterpret_f64(K)<<1) < 18437736874454810624 {
		H = l
		ad = Y
		A = K
		n = y
		o = C
		goto l
	}
	Fn9533(m, 4, 8782887, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto e
t:
	L = 1
	Fn9524(m, L, 6)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		h = c
		i = L
		j = c
		k = c
		goto c
	}
a:
	return
k:
	if f == 1 {
		F = c
		G = c
		goto j
	}
	y = l0 - -64
	if uint32(f) < 3 {
		F = y
		G = c
		goto j
	}
	C = l0 + 80
	if f == 3 {
		F = y
		G = C
		goto j
	}
	D = l0 + 96
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if P != 5 {
		goto D
	}
	bv = *(*float64)(unsafe.Add(a, uint32(D)))
	as = bv
E:
	K = as
	S = 0
F:
	z = 0
	if uint32(f) < 5 {
		l = z
		goto d
	}
	E = l0 + 112
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aB == 4 {
		goto G
	}
	T = 5
	aD = Fn9548(m, E, d+-28, T)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto q
	}
	h = E
	i = 9
	j = z
	k = T
	goto c
u:
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	g = ay
	goto k
D:
	Q = 1
	if P == Q {
		K = float64(0)
		S = Q
		goto F
	}
	R = 4
	J = Fn9551(m, D, R)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if base.F64_eq(J, J) != 0 {
		as = J
		goto E
	}
	h = D
	i = 9
	j = 21
	k = R
	goto c
q:
	U = 6
	if f != U {
		l = z
		goto d
	}
	V = l0 + 128
	W = 9
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if X == W {
		goto H
	}
	if X == 1 {
		l = z
		goto d
	}
	h = V
	i = W
	j = 15
	k = U
	goto c
G:
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	goto q
H:
	l = V
	goto d
v:
	aJ = *(*int32)(unsafe.Add(a, _consts[54]))
	aK = Fn11503(m, H, 8435288, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	p = aK
	goto f
w:
	Fn9634(m, r, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto n
x:
	Fn9636(m, s)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto o
y:
	al = ak + 16
	goto z
A:
	Fn9438(m, an)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto B
C:
	if n == 0 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if bd != 0 {
		goto I
	}
	Fn11797(m, v+8)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 4
	bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bh
r:
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if o == 0 {
		goto s
	}
	if e == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if bi != 0 {
		goto J
	}
	Fn11797(m, w+8)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ao
	bl = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bl&64 != 0 {
		goto K
	}
	ap = 262
L:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ap
b:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2
	goto e
I:
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9634(m, v, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto r
s:
	if e == 0 {
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bm&64 != 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = bn - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto b
	}
	Fn9438(m, e)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
J:
	Fn9637(m, w, e)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
K:
	ap = 6
	goto L
}
func Fn8676(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, aA, g, aB, e, x, aC, y, aD, aE, z, aF, c, A, B, j int32
	var C, D, f, aG, aH, Q, aI, R, aJ, p, q, aK, S, k, T, aL int32
	var aM, aN, U, aO, E, aP, F, V, i, h, G, H, aQ, I, W, X int32
	var l, Y, aR, aS, aT, Z, aa, ab, ac, ad, aU, ae, aV, J, r, aW int32
	var af, aX, aY, aZ, a0, a1, s, t, a2, ag, n, ah, ai, a3, u, o int32
	var K, aj, ak, al, a4, am, an, ao, ap, aq, L, ar, as, at, au, a5 int32
	var av, N, aw, a6, v, a7, a8, a9, ba, bb, ax, bc, O, w, bd, ay int32
	var be, b, d, az int32
	P = 0
	aA = m.G0
	g = aA - 1088
	m.G0 = g
	if l1 != 0 {
		goto m
	}
	e = 0
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto e
	}
	if x == 8873310 {
		goto e
	}
	Fn9438(m, x)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
e:
	y = l0 + 52
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aD != 0 {
		goto o
	}
p:
	if e != 0 {
		goto q
	}
r:
	m.G0 = g + 1088
	return
m:
	aB = Fn27955(m, l1)
	a = m.M
	e = aB
	goto n
b:
	return
o:
	Fn11312(m, y)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	z = 0
	Fn11252(m, y, z, z, z)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto p
q:
	c = 0
	A = P
	B = P
s:
	j = l1 + c
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	D = base.I32_extend8_s(C)
	f = 1
	switch C - 58 {
	case 0:
		goto t
	default:
	case 7, 21:
		goto u
	case 10, 42, 45, 54:
		goto v
	case 12:
		goto w
	case 18:
		goto x
	case 20, 22, 25, 56:
		b = c
		d = f
		goto a
	case 26:
		goto y
	case 39, 53:
		Q = C
		goto f
	case 44:
		goto z
	case 47:
		goto A
	case 51:
		goto B
	case 52:
		goto C
	case 58:
		goto D
	case 62:
		goto E
	}
	if A == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	Fn8924(m, 0, 2, 8882623, g+16)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	b = c
	d = f
a:
	az = b + 1
	if uint32(az) < uint32(e) {
		c = az
		A = d
		B = b ^ -1
		goto s
	}
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = D
	Fn8924(m, 0, 2, 8817054, g+48)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	b = c
	d = f
	goto a
h:
	b = e
	d = f
	goto a
v:
	ax = c + 1
	if uint32(e) <= uint32(ax) {
		b = c
		d = f
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ax))))
	if bc != 44 {
		b = c
		d = f
		goto a
	}
	O = c + 2
	if uint32(e) <= uint32(O) {
		b = O
		d = f
		goto a
	}
	w = O
G:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1+w))))
	if bd == 58 {
		b = w
		d = f
		goto a
	}
	ay = w + 1
	if e != ay {
		w = ay
		goto G
	}
	goto h
w:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb | 16
	b = c
	d = f
	goto a
A:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba | 4
	b = c
	d = f
	goto a
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a9 | 8
	b = c
	d = f
	goto a
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a8 | 32
	b = c
	d = f
	goto a
D:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if a1 == 44 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 200
	v = c
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a7 | 2
	b = v
	d = 1
	goto a
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a0 | 1
	b = c
	d = f
	goto a
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ | 256
	b = c
	d = f
	goto a
E:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY | 512
	b = c
	d = f
	goto a
z:
	E = c + 1
	if uint32(e) <= uint32(E) {
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+E))))
	if aP != 44 {
		goto g
	}
	F = c + 2
	if uint32(e) <= uint32(F) {
		goto I
	}
	V = F
	i = E
J:
	h = V
K:
	G = l1 + h
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H != 58 {
		goto L
	}
	if uint32(e) <= uint32(h+1) {
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	if aQ != 58 {
		goto d
	}
	I = h + 2
	if uint32(I) < uint32(e) {
		h = I
		goto K
	}
	b = I
	d = 1
	goto a
t:
	U = 0
	if A == 1 {
		b = c
		d = U
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = c
	Fn8924(m, 0, 2, 8431738, g+32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	b = c
	d = U
	goto a
f:
	if (Q|32)&255 == 97 {
		goto M
	}
N:
	R = c + 1
	if uint32(e) <= uint32(R) {
		goto i
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+R))))
	if aJ != 44 {
		goto i
	}
	p = c + 2
	if uint32(e) <= uint32(p) {
		goto O
	}
	q = p
P:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q))))
	if aK == 58 {
		k = q
		goto Q
	}
	S = q + 1
	if e != S {
		q = S
		goto P
	}
	k = e
Q:
	if uint32(k) <= uint32(p) {
		goto R
	}
	T = 2
	aL = Fn9495(m, j+T, k+B-T)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aL
	b = k
	d = 1
	goto a
u:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aG | 128
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	Q = aH
	goto f
M:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI | 64
	goto N
i:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8873310
	b = c
	d = 1
	goto a
O:
	b = p
	d = 1
	goto a
R:
	b = k
	d = 1
	goto a
S:
	b = c
	d = 1
	goto a
I:
	b = F
	d = f
	goto a
T:
	ad = 1
	b = h + ad
	d = ad
	goto a
U:
	b = h
	d = 1
	goto a
j:
	ac = h + 1
	if uint32(e) <= uint32(ac) {
		goto T
	}
	V = ac
	i = ab
	goto J
d:
	if uint32(i+2) < uint32(h) {
		goto V
	}
	Z = i
	aa = H
W:
	if aa&255 == 58 {
		goto U
	}
	ab = Z
	goto j
L:
	if H != 44 {
		ab = i
		goto j
	}
	goto d
V:
	W = 1023
	X = i ^ -1 + h
	if uint32(W) <= uint32(X) {
		goto X
	}
	l = X
Y:
	if l != 0 {
		goto Z
	}
aa:
	Y = g - -64
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+l))) = uint8(aR)
	Fn11298(m, y, Y, l)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	Z = h
	aa = aT
	goto W
X:
	l = W
	goto Y
Z:
	base.MemoryCopy(m, g - -64, l1+i+1, l)
	goto aa
F:
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	Fn8924(m, 0, 2, 9267390, g)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	ae = c + 1
	if uint32(e) <= uint32(ae) {
		b = c
		d = f
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ae))))
	if aV != 44 {
		b = c
		d = f
		goto a
	}
	J = c + 2
	if uint32(e) <= uint32(J) {
		b = J
		d = f
		goto a
	}
	r = J
ab:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r))))
	if aW == 58 {
		b = r
		d = f
		goto a
	}
	af = r + 1
	if af != e {
		r = af
		goto ab
	}
	goto h
H:
	s = c + 2
	if uint32(e) <= uint32(s) {
		goto ac
	}
	t = s
ad:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t))))
	if a2 == 58 {
		n = t
		goto ae
	}
	ag = t + 1
	if e != ag {
		t = ag
		goto ad
	}
	n = e
ae:
	if uint32(n) <= uint32(s) {
		v = n
		goto c
	}
	ah = 2
	ai = Fn9495(m, j+ah, n+B-ah)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	u = ai
k:
	o = u + 1
	K = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	aj = K & 255
	if aj == 32 {
		u = o
		goto k
	}
	if 4294967290 < uint32(K-14) {
		u = o
		goto k
	}
	ak = 1
	switch aj - 43 {
	case 0:
		al = ak
		goto l
	default:
	case 2:
		goto af
	}
	am = o - 1
	an = K
	ao = ak
ag:
	ap = 0
	aq = an - 48
	if uint32(aq) <= 9 {
		goto ah
	}
	N = ap
ai:
	if ao != 0 {
		goto aj
	}
	aw = N
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aw
	Fn9438(m, ai)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	v = n
	goto c
ac:
	v = s
	goto c
l:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	am = o
	an = a4
	ao = al
	goto ag
af:
	al = 0
	goto l
ah:
	L = am + 1
	ar = aq
	as = ap
al:
	at = 10
	au = as*at - ar
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	av = a5 - 48
	if uint32(av) < uint32(at) {
		L = L + 1
		ar = av
		as = au
		goto al
	}
	N = au
	goto ai
aj:
	aw = 0 - N
	goto ak
}
func Fn9069(m *base.Module, l0 int32) int32 {
	a := m.M
	var aG, b, y, O, P, aH, Q, R, S, aI, T, aJ, U, aK, V, aL int32
	var aM, W, aN, X, aO, aP, d, z, g, h, aQ, Y, Z, aR, i, aS int32
	var aT, aU, aV, aa, aW, A, j, k, aX, ab, ac, aY, l, aZ, a0, a1 int32
	var a2, ad, a3, B, n, o, a4, ae, af, a5, p, a6, a7, a8, a9, ag int32
	var ba, bb, ah, bc, q, bd, be, bf, bg, ai, bh, C, bi, r, bj, bk int32
	var bl, bm, aj, bn, bo, bp, bq, s, D, ak, br, al, E, am, u, v int32
	var bs, an, bt, bu, ao, F, ap, G, e, bv, aq, bw, ar, bx, by, t int32
	var H, as, bz, at, I, au, w, x, bA, av, bB, bC, aw, J, ax, K int32
	var f, bD, ay, bE, L, az, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, aA, bV, aB, bW, bX, aC, bY, bZ, b0, b1 int32
	var b2, b3, aD, b4 int32
	var b5, c, aE, N, aF float64
	_, _, _, _, _ = bp, bx, bJ, bO, b2
	aG = m.G0
	b = aG - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	if y == 0 {
		goto h
	}
	O = 83
	P = Fn27947(m, y, O)
	a = m.M
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aH == O {
		goto r
	}
	Q = 0
s:
	if Q == 0 {
		goto t
	}
u:
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aJ == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, _consts[57]))
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aK - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn11795(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
i:
	W = Fn11253(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 775
	*(*int32)(unsafe.Add(a, _consts[57])) = W
	X = *(*int32)(unsafe.Add(a, _consts[59]))
	if X != 0 {
		goto v
	}
	d = W
w:
	z = *(*int32)(unsafe.Add(a, _consts[60]))
	if z == 0 {
		goto c
	}
	g = Fn27955(m, z)
	a = m.M
	h = Fn9485(m, g&-8+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	Y = h + 16
	if g != 0 {
		goto x
	}
y:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(g+Y))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	aR = *(*int32)(unsafe.Add(a, _consts[61]))
	i = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, 9058902, 13, Z)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn11286(m, d, i, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aU&64 != 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = aV - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto c
	}
	Fn9438(m, i)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, _consts[62]))
	if A == 0 {
		goto d
	}
	j = Fn27955(m, A)
	a = m.M
	k = Fn9485(m, j&-8+24)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ab = k + 16
	if j != 0 {
		goto z
	}
A:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(j+ab))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	aY = *(*int32)(unsafe.Add(a, _consts[61]))
	l = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, 9015179, 11, ac)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn11286(m, d, l, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if a1&64 != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	ad = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto d
	}
	Fn9438(m, l)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
d:
	B = *(*int32)(unsafe.Add(a, _consts[63]))
	if B == 0 {
		goto e
	}
	n = Fn27955(m, B)
	a = m.M
	o = Fn9485(m, n&-8+24)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ae = o + 16
	if n != 0 {
		goto B
	}
C:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(n+ae))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	a5 = *(*int32)(unsafe.Add(a, _consts[61]))
	p = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, 9019754, 15, af)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn11286(m, d, p, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if a8&64 != 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto e
	}
	Fn9438(m, p)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
e:
	b5 = Fn9104(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = b5
	ah = 0
	bc = *(*int32)(unsafe.Add(a, _consts[61]))
	q = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, 9029438, 18, ah)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn11286(m, d, q, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bf&64 != 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	ai = bg - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto j
	}
	Fn9438(m, q)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
j:
	c = *(*float64)(unsafe.Add(a, uint32(b)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		C = ah
		goto k
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto D
	}
	C = base.I32_trunc_sat_f64_s(c)
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	bi = *(*int32)(unsafe.Add(a, _consts[61]))
	r = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, 9109142, 12, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn11286(m, d, r, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bl&64 != 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = bm - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto l
	}
	Fn9438(m, r)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
l:
	bo = *(*int32)(unsafe.Add(a, _consts[64]))
	if bo != 0 {
		goto E
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if bQ != 1 {
		goto b
	}
	Fn11863(m, 8192, 8770427, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn9065(m, bS, 25633688)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
b:
	b0 = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn9073(m, b0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = Fn11285(m, 25636192, l0, 25633688)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[57]))
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = b4 + 1
	m.G0 = b + 16
	return 0
h:
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if bU == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, _consts[57]))
	bV = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bV - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn11795(m, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
m:
	aC = Fn11253(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 775
	*(*int32)(unsafe.Add(a, _consts[57])) = aC
	Fn11264(m, aC)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
r:
	Q = P
	goto s
t:
	R = 115
	S = Fn27947(m, y, R)
	a = m.M
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aI == R {
		goto F
	}
	T = 0
G:
	if T == 0 {
		goto h
	}
	goto u
F:
	T = S
	goto G
a:
	return 0
v:
	m.T0[X].(func(*base.Module, int32))(m, 25633688)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[57]))
	d = aP
	goto w
x:
	base.MemoryCopy(m, Y, z, g)
	goto y
z:
	base.MemoryCopy(m, ab, A, j)
	goto A
B:
	base.MemoryCopy(m, ae, B, n)
	goto C
D:
	aE = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), aE)), c)
	if base.F64_lt(N, float64(0)) != 0 {
		goto H
	}
	aF = N
I:
	C = base.I32_trunc_sat_f64_u(aF)
	goto k
H:
	aF = base.F64_add(base.F64_ceil(N), aE)
	goto I
E:
	bp = 25636192
	bq = *(*int32)(unsafe.Add(a, _consts[67]))
	s = *(*int32)(unsafe.Add(a, uint32(bq)+204))
	D = *(*int32)(unsafe.Add(a, _consts[68]))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+8))
	br = *(*int32)(unsafe.Add(a, _consts[69]))
	al = *(*int32)(unsafe.Add(a, uint32(D+(ak|br)<<2)))
	if al == -1 {
		goto J
	}
	E = al + D
	am = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if am == s {
		G = E
		goto n
	}
	u = E
	v = am
K:
	bs = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bs != ak {
		goto f
	}
	if v == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if an != bt {
		goto f
	}
	bu = Fn27942(m, v+16, s+16, an)
	a = m.M
	if bu == 0 {
		G = u
		goto n
	}
f:
	ao = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ao == -1 {
		goto L
	}
	F = ao + D
	ap = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ap != s {
		u = F
		v = ap
		goto K
	}
	G = F
n:
	e = G
o:
	if e == 0 {
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bv == 12 {
		goto M
	}
	ar = e
N:
	bx = 25636192
	by = *(*int32)(unsafe.Add(a, _consts[67]))
	t = *(*int32)(unsafe.Add(a, uint32(by)+200))
	H = *(*int32)(unsafe.Add(a, _consts[68]))
	as = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bz = *(*int32)(unsafe.Add(a, _consts[69]))
	at = *(*int32)(unsafe.Add(a, uint32(H+(as|bz)<<2)))
	if at == -1 {
		goto O
	}
	I = at + H
	au = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if au == t {
		K = I
		goto p
	}
	w = I
	x = au
P:
	bA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bA != as {
		goto g
	}
	if x == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if av != bB {
		goto g
	}
	bC = Fn27942(m, x+16, t+16, av)
	a = m.M
	if bC == 0 {
		K = w
		goto p
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aw == -1 {
		goto Q
	}
	J = aw + H
	ax = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if ax != t {
		w = J
		x = ax
		goto P
	}
	K = J
p:
	f = K
q:
	if f == 0 {
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bD == 12 {
		goto R
	}
	L = f
S:
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bF + 1
	bG = *(*int32)(unsafe.Add(a, _consts[57]))
	bH = *(*int32)(unsafe.Add(a, _consts[67]))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+200))
	bJ = Fn11285(m, bG, bI, L)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, _consts[57]))
	bM = *(*int32)(unsafe.Add(a, _consts[67]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+204))
	bO = Fn11285(m, bL, bN, ar)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
J:
	e = 0
	goto o
L:
	e = 0
	goto o
M:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if bw == 0 {
		goto b
	}
	ar = aq
	goto N
O:
	f = 0
	goto q
Q:
	f = 0
	goto q
R:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if bE == 0 {
		goto b
	}
	L = ay
	goto S
}
func Fn10546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, T, U, V, b, W, X, Y, h, Z, t, aa, u, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, i, an, ao, ap, aq, j, k int32
	var ar, as, l, v, at, au, av, aw, ax, ay, w, az, aA, aB, x, aC int32
	var y, aD, aE, aF, z, n, aG, o, aH, aI, c, A, aJ, aK, aL, aM int32
	var B, aN, aO, aP, C, aQ, f, aR, D, e, aS, aT, E, F, aU, p int32
	var aV, G, aW, H, aX, aY, aZ, q, a0, a1, a2, a3, a4, d, I, a5 int32
	var J, K, a6, a7, a8, L, a9, ba, bb, bc, bd, be, bf, bg, N, bh int32
	var bi, r, bj, O, bk, P, bl, bm, bn, bo, bp, bq, s, br, Q, bs int32
	var R, bt, bu, bv, g, bw int32
	var bx int64
	_, _, _ = a4, a6, ba
	S = m.G0
	m.G0 = S - 32
	T = m.G0
	if T < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn10544(m, l0+U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[36]))
	if X != 0 {
		goto o
	}
	switch b + 1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if an != 62 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	if ao != 1 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[70]))
	if ap != 7408 {
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + as
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if v&65280 == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = at + 1
g:
	Fn11617(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn11612(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn9483(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + bq
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if br == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = bs - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
h:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = bv + 28
e:
	bw = m.G0
	m.G0 = bw + 32
	return g
n:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = bp
	goto e
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if Z == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	u = aa - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
i:
	if uint32(b-1) <= 4294967293 {
		goto r
	}
s:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af&6 == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ag)+8)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ah
	goto e
r:
	Fn11612(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9483(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto s
q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 2
	goto b
p:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 3
	goto b
c:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ax != 0 {
		goto t
	}
	w = 0
u:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = aB + 3
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = aC & 776
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aE != 1 {
		goto v
	}
	z = x
w:
	n = z << 4
	aG = *(*int32)(unsafe.Add(a, _consts[71]))
	o = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(aG-o) < uint32(n) {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = o + n
	c = o
	A = y | 1114112
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aJ&16 != 0 {
		goto z
	}
	aL = Fn10050(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	B = aL
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aO != 0 {
		goto B
	}
C:
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if C != 0 {
		e = C
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = Fn9485(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		e = f
		goto j
	}
	base.MemoryFill(m, f, int32(0), D)
	e = f
j:
	if e&1 != 0 {
		goto D
	}
	E = e
E:
	*(*int32)(unsafe.Add(a, _consts[37])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	F = *(*int32)(unsafe.Add(a, _consts[70]))
	if F == 7408 {
		goto F
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a1 | 131072
	m.T0[F].(func(*base.Module, int32))(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if a3&4 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = c
d:
	Fn11617(m, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn11612(m, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn9483(m, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[36]))
	if bg == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(N)+24)))
	if bh != 149 {
		goto H
	}
I:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + bi
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if bj == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bk - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11795(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
k:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bn&6 == 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bo)+8)) = 0
	goto f
t:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + ay
	goto u
v:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	z = aF + x
	goto w
x:
	aH = Fn10053(m, n)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = aH
	A = y | 1376256
	goto y
z:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = aK
	goto A
B:
	Fn10051(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto C
D:
	aS = *(*int32)(unsafe.Add(a, _consts[73]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+e)))
	E = aT
	goto E
F:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aV == 0 {
		q = c
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aW - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		q = c
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11795(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[37]))
	q = aZ
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	g = a0 | 1
	goto e
G:
	a4 = 25636336
	d = *(*int32)(unsafe.Add(a, _consts[74]))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[74])) = I
	bx = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, _consts[72])) = bx
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = a5 - d
	if J == 16384 {
		goto J
	}
	L = *(*int32)(unsafe.Add(a, _consts[75]))
	if 31 < uint32(L) {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[76]))
	if J != a9 {
		goto m
	}
	ba = 25637460
	bb = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb
	*(*int32)(unsafe.Add(a, _consts[75])) = L + 1
	*(*int32)(unsafe.Add(a, _consts[77])) = d
	goto d
J:
	K = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(K) <= 31 {
		goto K
	}
	Fn9438(m, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto d
K:
	a6 = 25637468
	a7 = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7
	*(*int32)(unsafe.Add(a, _consts[78])) = K + 1
	*(*int32)(unsafe.Add(a, _consts[79])) = d
	goto d
m:
	Fn9438(m, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
H:
	*(*int32)(unsafe.Add(a, _consts[80])) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25636712
	goto I
}
func Fn10850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aL, h, b, c, aM, v, aN, w, aO, aP, H, x, aQ, aR, n, I int32
	var aS, aT, J, aU, aV, aW, K, L, i, aX, o, p, g, aY, aZ, N int32
	var a0, a1, O, y, P, a2, Q, R, S, T, e, U, V, q, W, X int32
	var Y, Z, z, aa, ab, ac, ad, A, ae, af, ag, j, ah, ai, aj, a3 int32
	var a4, ak, B, al, am, C, a5, a6, an, a7, D, a8, r, a9, ba, ao int32
	var bb, ap, bc, aq, bd, be, bf, bg, k, E, bh, s, bi, bj, ar, bk int32
	var as, bl, at, bm, bn, bo, bp, bq, br, au, bs, bt, bu, av, bv, bw int32
	var t, aw, l, ax, bx, ay, by, az, bz, bA, aA, F, bB, bC, bD, d int32
	var aB, bE, aC, aD, bF, bG, aE, bH, bI, bJ, bK, bL, bM, f, bN, aF int32
	var bO, aG, bP, aH, bQ, aI, aJ, bR, bS, G, bT, aK, u int32
	var bU, bV, bW, bX int64
	_, _, _, _ = bt, bD, bF, bI
	aL = m.G0
	h = aL - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aM
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN != 0 {
		goto n
	}
	w = 536870912
o:
	if v&(w|2048) == 0 {
		goto g
	}
	if v&2048 != 0 {
		goto p
	}
	H = v
q:
	x = *(*int32)(unsafe.Add(a, _consts[36]))
	if H&w == 0 {
		n = x
		goto h
	}
	if x != 0 {
		n = x
		goto h
	}
	Fn10076(m, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[36]))
	n = aR
h:
	if n == 0 {
		goto g
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I&6 != 0 {
		goto r
	}
	J = I
s:
	if J&255 != 0 {
		t = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	t = h
i:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aw != 0 {
		goto t
	}
u:
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F&134479872 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = b
c:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bL != 0 {
		goto b
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if bM == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = bN - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF == 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aG == 26 {
		goto x
	}
	aI = f
	aJ = aG
y:
	if aJ&-1008 != 0 {
		goto b
	}
	Fn11207(m, aI)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
b:
	bS = *(*int32)(unsafe.Add(a, _consts[36]))
	if bS != 0 {
		goto z
	}
	u = l1 + 28
d:
	m.G0 = h + 16
	return u
g:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aU == 2 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bf != 0 {
		goto B
	}
	k = h
C:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	if bh&260 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if s == 0 {
		goto e
	}
	if s&1 != 0 {
		goto D
	}
	ar = s
E:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bk == 1 {
		goto F
	}
	as = 25641160
G:
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	at = ar + bl<<2
	bm = *(*int32)(unsafe.Add(a, uint32(at)))
	if bm == 3 {
		goto e
	}
	Fn11602(m, b, at)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
e:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.T0[bo].(func(*base.Module, int32, int32))(m, b, k)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, _consts[81]))
	if bq == b {
		goto H
	}
I:
	bt = 25491588
	bu = *(*int32)(unsafe.Add(a, _consts[82]))
	av = bu - 1
	*(*int32)(unsafe.Add(a, _consts[82])) = av
	if av == 0 {
		goto J
	}
K:
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if bv == 1 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, _consts[37])) = l0
	t = k
	goto i
n:
	w = 0
	goto o
p:
	Fn10074(m, c)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
		H = aP
		goto q
	}
a:
	return 0
r:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aS)+8)) = 0
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	J = aT
	goto s
A:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aV != 0 {
		goto N
	}
	K = 0
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(aX) < uint32(i) {
		goto P
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if a4&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = L + i*28
j:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(i) < uint32(ak) {
		goto Q
	}
R:
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if C&1 != 0 {
		goto S
	}
	an = C
T:
	*(*int32)(unsafe.Add(a, _consts[37])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(D)+6)))
	if a8&260 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if r == 0 {
		goto f
	}
	if r&1 != 0 {
		goto U
	}
	ao = r
V:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bb == 1 {
		goto W
	}
	ap = 25641160
X:
	bc = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = ao + bc<<2
	bd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bd == 3 {
		goto f
	}
	Fn11602(m, b, aq)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
f:
	u = a7 | 1
	goto d
N:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + aW
	goto O
P:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if aY&1 == 0 {
		goto Y
	}
Z:
	N = o << 4
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+60))
	O = a0 + a1
	if g == O {
		goto aa
	}
	R = b + N
	S = (O - g) << 4
	if g+1 == o {
		goto ab
	}
	T = o - g
	e = R
	U = 0
	V = T & -2
ac:
	q = e + S
	W = 40
	X = e + W
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(q+W))) = Y
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = Z
	z = 32
	bU = *(*int64)(unsafe.Add(a, uint32(e+z)))
	*(*int64)(unsafe.Add(a, uint32(q+z))) = bU
	aa = 24
	ab = e + aa
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(q+aa))) = ac
	ad = 16
	bV = *(*int64)(unsafe.Add(a, uint32(e+ad)))
	*(*int64)(unsafe.Add(a, uint32(q+ad))) = bV
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z
	A = ac | (U | Y)
	ae = e - z
	af = V - 2
	if af != 0 {
		e = ae
		U = A
		V = af
		goto ac
	}
	if T&1 == 0 {
		aj = A
		goto ad
	}
	ag = A
	j = ae + 32
ae:
	ah = S + j
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ai
	bW = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = bW
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	aj = ag | ai
ad:
	if aj&65280 == 0 {
		goto k
	}
af:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3 | 524288
k:
	goto j
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + g*28
	goto Z
aa:
	y = b + N + 41
	P = g - o
ag:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a2 != 0 {
		goto af
	}
	Q = P + 1
	if Q != 0 {
		y = y - 16
		P = Q
		goto ag
	}
	goto k
ab:
	ag = 0
	j = R + 32
	goto ae
Q:
	B = i<<4 + b + 56
	al = i - ak
ah:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	am = al + 1
	if am != 0 {
		B = B + 16
		al = am
		goto ah
	}
	goto R
S:
	a5 = *(*int32)(unsafe.Add(a, _consts[73]))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+C)))
	an = a6
	goto T
U:
	a9 = *(*int32)(unsafe.Add(a, _consts[73]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+r)))
	ao = ba
	goto V
W:
	ap = 25641164
	goto X
B:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + bg
	goto C
D:
	bi = *(*int32)(unsafe.Add(a, _consts[73]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+s)))
	ar = bj
	goto E
F:
	as = 25641164
	goto G
H:
	br = *(*int32)(unsafe.Add(a, _consts[36]))
	if br != 0 {
		goto ai
	}
	au = k
aj:
	Fn11604(m, b, au)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto I
ai:
	au = 0
	goto aj
J:
	*(*int32)(unsafe.Add(a, _consts[82])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto K
L:
	Fn10106(m, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto M
t:
	l = b + 48
	ax = aw
ak:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l+9))))
	if bx == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	by = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = by - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if az != 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
l:
	aA = ax - 1
	if aA != 0 {
		l = l + 16
		ax = aA
		goto ak
	}
	goto u
v:
	if F&134217728 != 0 {
		goto al
	}
am:
	if F&262144 != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = b
	goto c
al:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10114(m, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto am
an:
	bD = 25636336
	d = *(*int32)(unsafe.Add(a, _consts[74]))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[74])) = aB
	bX = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, _consts[72])) = bX
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = bE - d
	if aC == 16384 {
		goto ao
	}
	aE = *(*int32)(unsafe.Add(a, _consts[75]))
	if 31 < uint32(aE) {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, _consts[76]))
	if aC == bH {
		bI = 25637460
		bJ = *(*int32)(unsafe.Add(a, _consts[77]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = bJ
		*(*int32)(unsafe.Add(a, _consts[75])) = aE + 1
		*(*int32)(unsafe.Add(a, _consts[77])) = d
		goto c
	}
m:
	Fn9438(m, d)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto c
ao:
	aD = *(*int32)(unsafe.Add(a, _consts[78]))
	if 31 < uint32(aD) {
		goto m
	}
	bF = 25637468
	bG = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bG
	*(*int32)(unsafe.Add(a, _consts[78])) = aD + 1
	*(*int32)(unsafe.Add(a, _consts[79])) = d
	goto c
w:
	Fn11795(m, f)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
x:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if bP&2 == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = aH
	aJ = bQ
	goto y
z:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(G)+24)))
	if bT == 149 {
		u = G
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = G
	aK = 25636712
	*(*int32)(unsafe.Add(a, uint32(l0))) = aK
	u = aK
	goto d
}
func Fn11312(m *base.Module, l0 int32) {
	a := m.M
	var aC, aD, s, b, aE, l, z, aF, A, o, B, aG, aH, aI, C, D int32
	var E, c, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, F, G int32
	var t, H, aV, aW, I, J, K, d, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, L, bd, N, g, be, u, O, P int32
	var p, Q, bf, bg, bh, R, S, T, e, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, U, V, v, W, bu, bv, X, Y, Z, f, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, aa int32
	var n, ab, bM, bN, bO, i, ac, bP, ad, bQ, ae, af, w, ag, j, ah int32
	var bR, ai, bS, aj, ak, q, bT, bU, k, al, bV, am, bW, an, bX, ao int32
	var x, y, ap, aq, bY, ar, as, r, bZ, at, au, av, aw, h, b0, ax int32
	var b1, ay, b2, az, b3, aA, b4, b5, aB, b6, b7, b8 int32
	aC = m.G0
	m.G0 = aC - 32
	aD = m.G0
	if aD < 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto l
	}
	if s&8 == 0 {
		goto d
	}
h:
	b8 = m.G0
	m.G0 = b8 + 32
	return
k:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = b4 + b5<<2
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if b6&128 != 0 {
		goto m
	}
	Fn9438(m, aB)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto h
i:
	ao = *(*int32)(unsafe.Add(a, _consts[84]))
	if ao == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, _consts[85]))
	y = 12
	ap = ao * y
	aq = ap - y
	bY = base.I32_div_u_s(aq, y)
	ar = (bY + 1) & 3
	if ar != 0 {
		goto n
	}
	aw = x
o:
	if uint32(aq) < 36 {
		goto j
	}
	h = aw
p:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == b0 {
		goto q
	}
r:
	ax = h + 12
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if l0 == b1 {
		goto s
	}
t:
	ay = h + 24
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if l0 == b2 {
		goto u
	}
v:
	az = h + 36
	b3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if l0 == b3 {
		goto w
	}
x:
	aA = h + 48
	if aA != x+ap {
		h = aA
		goto p
	}
j:
	goto d
b:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if bX == 0 {
		goto d
	}
	goto i
y:
	q = g
z:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bT].(func(*base.Module, int32))(m, q)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(q+20)))
	if k == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if al&64 != 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	am = bV - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto e
	}
	if al&128 != 0 {
		goto A
	}
	Fn9438(m, k)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
e:
	an = q + 24
	if an != u {
		q = an
		goto z
	}
	goto b
l:
	if s&4 != 0 {
		goto B
	}
	N = s & 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if be != 0 {
		goto C
	}
	if N != 0 {
		goto b
	}
	w = g + 20
	ag = b * 24
D:
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if j == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ah&64 != 0 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = bR - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto f
	}
	if ah&128 != 0 {
		goto E
	}
	Fn9438(m, j)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
f:
	aj = 24
	ak = ag - aj
	if ak != 0 {
		w = w + aj
		ag = ak
		goto D
	}
	goto b
B:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aE == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = l + b<<4
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aF != b {
		goto F
	}
	G = b & 7
	if G != 0 {
		goto G
	}
	K = l
H:
	if uint32((b-1)&268435455) < 7 {
		goto g
	}
	d = K
I:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aX].(func(*base.Module, int32))(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aZ].(func(*base.Module, int32))(m, d+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[a1].(func(*base.Module, int32))(m, d+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[a3].(func(*base.Module, int32))(m, d+48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[a5].(func(*base.Module, int32))(m, d - -64)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[a7].(func(*base.Module, int32))(m, d+80)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[a9].(func(*base.Module, int32))(m, d+96)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bb].(func(*base.Module, int32))(m, d+112)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	L = d + 128
	if L != z {
		d = L
		goto I
	}
g:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if bd != 0 {
		goto i
	}
	goto d
F:
	A = b & 3
	if A != 0 {
		goto J
	}
	E = l
K:
	if uint32((b-1)&268435455) < 3 {
		goto g
	}
	c = E
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if aJ != 0 {
		goto M
	}
N:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if aM != 0 {
		goto O
	}
P:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	if aP != 0 {
		goto Q
	}
R:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c+56))))
	if aS != 0 {
		goto S
	}
T:
	F = c - -64
	if F != z {
		c = F
		goto L
	}
	goto g
J:
	o = l
	B = A
U:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if aG != 0 {
		goto V
	}
W:
	C = o + 16
	D = B - 1
	if D != 0 {
		o = C
		B = D
		goto U
	}
	E = C
	goto K
V:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aH].(func(*base.Module, int32))(m, o)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		goto W
	}
a:
	return
M:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aK].(func(*base.Module, int32))(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto N
O:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aN].(func(*base.Module, int32))(m, c+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto P
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aQ].(func(*base.Module, int32))(m, c+32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto R
S:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aT].(func(*base.Module, int32))(m, c+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto T
G:
	t = l
	H = G
X:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aV].(func(*base.Module, int32))(m, t)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	I = t + 16
	J = H - 1
	if J != 0 {
		t = I
		H = J
		goto X
	}
	K = I
	goto H
C:
	u = g + b*24
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if N != 0 {
		goto Y
	}
	if b == O {
		goto y
	}
	n = g
	ab = b * 24
Z:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if bM == 0 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bN].(func(*base.Module, int32))(m, n)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(n+20)))
	if i == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ac&64 != 0 {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = bP - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto c
	}
	if ac&128 != 0 {
		goto aa
	}
	Fn9438(m, i)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
c:
	ae = 24
	af = ab - ae
	if af != 0 {
		n = n + ae
		ab = af
		goto Z
	}
	goto b
Y:
	if b != O {
		goto ab
	}
	V = b & 7
	if V != 0 {
		goto ac
	}
	Z = g
ad:
	if uint32((b-1)&536870911) < 7 {
		goto b
	}
	f = Z
ae:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bw].(func(*base.Module, int32))(m, f)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[by].(func(*base.Module, int32))(m, f+24)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bA].(func(*base.Module, int32))(m, f+48)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bC].(func(*base.Module, int32))(m, f+72)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bE].(func(*base.Module, int32))(m, f+96)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bG].(func(*base.Module, int32))(m, f+120)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bI].(func(*base.Module, int32))(m, f+144)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bK].(func(*base.Module, int32))(m, f+168)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aa = f + 192
	if aa != u {
		f = aa
		goto ae
	}
	goto b
ab:
	P = b & 3
	if P != 0 {
		goto af
	}
	T = g
ag:
	if uint32((b-1)&536870911) < 3 {
		goto b
	}
	e = T
ah:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if bi != 0 {
		goto ai
	}
aj:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e+32))))
	if bl != 0 {
		goto ak
	}
al:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e+56))))
	if bo != 0 {
		goto am
	}
an:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e+80))))
	if br != 0 {
		goto ao
	}
ap:
	U = e + 96
	if U != u {
		e = U
		goto ah
	}
	goto b
af:
	p = g
	Q = P
aq:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if bf != 0 {
		goto ar
	}
as:
	R = p + 24
	S = Q - 1
	if S != 0 {
		p = R
		Q = S
		goto aq
	}
	T = R
	goto ag
ar:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bg].(func(*base.Module, int32))(m, p)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto as
ai:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bj].(func(*base.Module, int32))(m, e)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto aj
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bm].(func(*base.Module, int32))(m, e+24)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto al
am:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bp].(func(*base.Module, int32))(m, e+48)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto an
ao:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bs].(func(*base.Module, int32))(m, e+72)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto ap
ac:
	v = g
	W = V
at:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bu].(func(*base.Module, int32))(m, v)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	X = v + 24
	Y = W - 1
	if Y != 0 {
		v = X
		W = Y
		goto at
	}
	Z = X
	goto ad
aa:
	Fn27978(m, i)
	a = m.M
	goto c
E:
	Fn27978(m, j)
	a = m.M
	goto f
A:
	Fn27978(m, k)
	a = m.M
	goto e
n:
	as = ar * 12
	r = x
au:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if l0 == bZ {
		goto av
	}
aw:
	at = 12
	au = r + at
	av = as - at
	if av != 0 {
		as = av
		r = au
		goto au
	}
	aw = au
	goto o
av:
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	goto aw
q:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(ax))) = -1
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(ay))) = -1
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(az))) = -1
	goto x
m:
	Fn27978(m, aB)
	a = m.M
	goto h
}
func Fn12499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, e, i, f, Y, Z, q, l, D, aa, ab, aF, aG, c, y, ac int32
	var aH, aI, ad, aJ, aK, aL, ae, af, ag, aM, aN, E, aO, aP, b, r int32
	var F, ah, ai, G, aj, aQ, H, g, I, J, ak, aR, K, L, al, z int32
	var j, N, O, aS, s, t, aT, aU, am, A, k, P, Q, aV, u, v int32
	var h, R, an, w, n, S, ao, ap, aW, aX, d, T, aq, ar, as, at int32
	var aY, x, aZ, au, a0, a1, av, a2, a3, B, aw, a4, a5, a6, a7, a8 int32
	var U, p, a9, V, ax, ay, W, az, aA, aB, aC, C, aD, X, o int32
	aE = m.G0
	e = aE - 16
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = i
x:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Z = 0
	if l0 == Z {
		goto y
	}
	q = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((l-48)&255) < 10 {
		c = q
		goto b
	}
	if uint32((l&223-65)&255) < 26 {
		c = q
		goto b
	}
	if uint32(l-45) < 2 {
		c = q
		goto b
	}
	if l == 95 {
		c = q
		goto b
	}
	if l == 126 {
		c = q
		goto b
	}
	D = base.I32_extend8_s(l)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aa&1 != 0 {
		goto z
	}
	if aa&4 == 0 {
		goto A
	}
	if D < 33 {
		c = 1
		goto b
	}
	if D == 33 {
		c = 0
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[86]))))
	c = aG
b:
	if c&255 != 0 {
		goto i
	}
	y = Y - 33
	if 31 < uint32(y) {
		b = i
		goto f
	}
	if int32(1)<<(uint(y)%32)&369102825 != 0 {
		goto i
	}
	if y != 4 {
		goto B
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((ae-48)&255) < 10 {
		goto p
	}
	switch ae&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto p
	default:
		b = i
	}
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if r == 91 {
		goto C
	}
	if 9 < uint32((r-48)&255) {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 9 < uint32((G-48)&255) {
		H = G
		g = b + 1
		goto n
	}
	if r == 48 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 9 < uint32((aj-48)&255) {
		goto D
	}
	switch r - 49 {
	case 0:
		goto q
	case 1:
		goto E
	default:
	}
a:
	h = b
	R = r
F:
	an = 0
	if l0 == an {
		goto G
	}
	w = 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((n-48)&255) < 10 {
		d = w
		goto c
	}
	if uint32((n&223-65)&255) < 26 {
		d = w
		goto c
	}
	if uint32(n-45) < 2 {
		d = w
		goto c
	}
	if n == 95 {
		d = w
		goto c
	}
	if n == 126 {
		d = w
		goto c
	}
	S = base.I32_extend8_s(n)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ao&1 != 0 {
		goto H
	}
	if ao&4 == 0 {
		goto I
	}
	if S < 33 {
		d = 1
		goto c
	}
	if S == 33 {
		d = 0
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[86]))))
	d = aX
c:
	if d&255 != 0 {
		goto j
	}
	T = R&255 - 33
	if 28 < uint32(T) {
		x = h
		goto k
	}
	if int32(1)<<(uint(T)%32)&335548393 != 0 {
		goto j
	}
	if T != 4 {
		x = h
		goto k
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if uint32((aq-48)&255) < 10 {
		goto r
	}
	switch aq&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto r
	default:
		x = h
	}
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
J:
	if l0 == 0 {
		goto K
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if au != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if av != 0 {
		goto N
	}
O:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b != B {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	p = B
s:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a9 != 58 {
		X = p
		goto t
	}
	V = 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if 9 < uint32((ax-48)&255) {
		o = V
		goto d
	}
	ay = p + 1
	W = 0
	az = ax
Q:
	if 214748364 < W {
		o = V
		goto d
	}
	aA = W * 10
	aB = (az - 48) & 255
	if aB^2147483647 < aA {
		o = V
		goto d
	}
	aC = aA + aB
	C = ay + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32((aD-48)&255) < 10 {
		ay = C
		W = aC
		az = aD
		goto Q
	}
	if l0 == 0 {
		X = C
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC
	X = C
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	o = 0
d:
	m.G0 = e + 16
	return o
u:
	b = f + 1
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	if E == 0 {
		goto R
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aO == 64 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = aP
	goto f
S:
	aM = Fn12504(m, i, ad)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	E = aM
	goto v
i:
	if Y == 37 {
		goto T
	}
	ag = 1
U:
	f = f + ag
	goto x
y:
	c = Z
	goto b
z:
	ab = (D - 91) & 255
	if 35 <= uint32(ab) {
		c = 0
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[87]))))
	c = aF
	goto b
A:
	c = 0
	goto b
B:
	if y != 31 {
		b = i
		goto f
	}
	if l0 == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac != 0 {
		goto V
	}
W:
	ad = f - i
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if aJ&2 == 0 {
		goto S
	}
	aK = Fn12621(m, i, ad)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto e
	}
	E = aK
	goto v
V:
	aH = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aH].(func(*base.Module, int32))(m, ac)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		goto W
	}
e:
	return 0
p:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((af-48)&255) < 10 {
		goto i
	}
	switch af&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto i
	default:
		b = i
		goto f
	}
T:
	ag = 3
	goto U
R:
	o = -1
	goto d
X:
	o = 1
	goto d
C:
	F = b + 1
Y:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ah == 0 {
		goto X
	}
	ai = F + 1
	if ah != 93 {
		F = ai
		goto Y
	}
	x = ai
	goto k
n:
	if H&255 != 46 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if 9 < uint32((I-48)&255) {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((J-48)&255) {
		K = J
		L = g + 2
		goto o
	}
	if I == 48 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if 9 < uint32((ak-48)&255) {
		goto Z
	}
	switch I - 49 {
	case 0:
		goto w
	case 1:
		goto aa
	default:
		goto a
	}
D:
	H = aj
	g = b + 2
	goto n
q:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	H = aQ
	g = b + 3
	goto n
E:
	if 53 < uint32(G&255) {
		goto a
	}
	goto q
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	if K&255 != 46 {
		goto a
	}
	al = e + 12
	z = 1
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 9 < uint32((N-48)&255) {
		t = z
		goto l
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 9 < uint32((O-48)&255) {
		s = j + 1
		goto g
	}
	if N == 48 {
		t = z
		goto l
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if 9 < uint32((aS-48)&255) {
		s = j + 2
		goto g
	}
	switch N - 49 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
		t = z
	}
l:
	if t != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if aU != 46 {
		goto a
	}
	am = e + 12
	A = 1
	k = *(*int32)(unsafe.Add(a, uint32(am)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 9 < uint32((P-48)&255) {
		v = A
		goto m
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 9 < uint32((Q-48)&255) {
		u = k + 1
		goto h
	}
	if P == 48 {
		v = A
		goto m
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if 9 < uint32((aV-48)&255) {
		u = k + 2
		goto h
	}
	switch P - 49 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
		v = A
	}
m:
	if v == 0 {
		goto J
	}
	goto a
Z:
	K = ak
	L = g + 3
	goto o
w:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	K = aR
	L = g + 4
	goto o
aa:
	if 53 < uint32(J&255) {
		goto a
	}
	goto w
g:
	*(*int32)(unsafe.Add(a, uint32(al))) = s
	t = 0
	goto l
ac:
	if uint32(O) <= 52 {
		s = j + 3
		goto g
	}
	if O != 53 {
		t = z
		goto l
	}
	s = j + 3
	goto g
ab:
	s = j + 3
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	v = 0
	goto m
ae:
	if uint32(Q) <= 52 {
		u = k + 3
		goto h
	}
	if Q != 53 {
		v = A
		goto m
	}
	u = k + 3
	goto h
ad:
	u = k + 3
	goto h
j:
	if R&255 == 37 {
		goto af
	}
	as = 1
ag:
	at = h + as
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	h = at
	R = aY
	goto F
G:
	d = an
	goto c
H:
	ap = (S - 91) & 255
	if 35 <= uint32(ap) {
		d = 0
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[87]))))
	d = aW
	goto c
I:
	d = 0
	goto c
r:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if uint32((ar-48)&255) < 10 {
		goto j
	}
	switch ar&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto j
	default:
		x = h
		goto k
	}
af:
	as = 3
	goto ag
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = aZ
	goto s
L:
	a0 = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[a0].(func(*base.Module, int32))(m, au)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto e
	}
	goto M
N:
	a2 = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[a2].(func(*base.Module, int32))(m, av)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto e
	}
	goto O
P:
	aw = B - b
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if a4&2 != 0 {
		goto ah
	}
	a7 = Fn12504(m, b, aw)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto e
	}
	U = a7
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U
	if U != 0 {
		p = B
		goto s
	}
	o = -1
	goto d
ah:
	a5 = Fn12621(m, b, aw)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto e
	}
	U = a5
	goto ai
}
func Fn12568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, cR, b, ag, cS, R, ah, a7, cT, f, a8, a9, h, cU, ba, x int32
	var ai, y, cV, S, cW, cX, bb, cY, cZ, c0, c1, p, aj, bc, z, ak int32
	var A, c2, T, c3, c4, bd, c5, c6, c7, c8, B, C, c9, da, db, dc int32
	var dd, de, U, D, V, E, F, df, W, dg, dh, be, di, dj, dk, dl int32
	var q, bf, G, al, bg, H, dm, X, dn, do, bh, dp, dq, dr, ds, r int32
	var bi, bj, Y, dt, du, d, bk, bl, dv, dw, dx, bm, dy, s, t, am int32
	var an, bn, bo, Z, dz, ao, aa, dA, bp, dB, u, I, dC, bq, br, ap int32
	var aq, bs, ab, bt, bu, ar, bv, dD, ac, dE, bw, dF, c, J, bx, by int32
	var ad, dG, dH, as, dI, at, au, av, bz, dJ, bA, K, bB, bC, bD, bE int32
	var dK, dL, L, bF, dM, dN, dO, bG, dP, aw, ax, dQ, dR, bH, dS, ae int32
	var bI, bJ, bK, v, k, bL, bM, bN, bO, bP, bQ, ay, bR, bS, az, bT int32
	var bU, aA, bV, bW, bX, bY, aB, aC, aD, aE, bZ, b0, aF, b1, b2, b3 int32
	var i, b4, aG, b5, dT, dU, dV, dW, dX, dY, b6, aH, aI, b7, dZ, l int32
	var b8, w, n, b9, ca, cb, cc, cd, ce, aJ, cf, cg, aK, ch, ci, aL int32
	var cj, ck, cl, cm, aM, aN, aO, aP, cn, co, aQ, cp, cq, cr, j, cs int32
	var aR, ct, d0, d1, d2, d3, d4, d5, cu, aS, aT, cv, d6, o, cw, cx int32
	var cy, d7, d8, aU, aV, aW, aX, aY, cz, d9, cA, N, cB, cC, cD, cE int32
	var ea, eb, O, ec, cF, aZ, a0, a1, a2, cG, ed, cH, P, cI, cJ, cK int32
	var ee, ef, af, eg, a3, a4, a5, cL, eh, cM, Q, cN, cO, cP, cQ, ei int32
	var ej, a6, ek, el, em, en, eo, e int32
	_, _, _, _, _, _, _, _ = dt, dw, dG, dK, d7, ea, ee, ei
	g = 0
	cR = m.G0
	b = cR - 176
	m.G0 = b
	if l1 == g {
		e = g
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ag == 0 {
		goto K
	}
	if l2 == 0 {
		e = g
		goto c
	}
L:
	if l3 == 0 {
		e = g
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		e = g
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah == 0 {
		e = g
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if a7 != 0 {
		goto M
	}
	f = 0
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if a8 == 0 {
		U = ag
		D = ah
		V = R
		goto v
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if a9 == 0 {
		U = ag
		D = ah
		V = R
		goto v
	}
	h = Fn12397(m, R, a9, b+112, 50)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	if h == 0 {
		goto O
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ba == 0 {
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(ba)+44))
	if x == 0 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	y = 0
	cV = m.G0
	S = cV - 16
	m.G0 = S
	if x == y {
		p = y
		goto f
	}
	if ai == 0 {
		p = y
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cW == 0 {
		p = y
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bb = 0
	cY = Fn12224(m, cX, ai, f, h, bb)
	a = m.M
	cZ = Fn12225(m, x, ai, f, h, cY, S+12)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if c0 == bb {
		p = y
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	p = c1
f:
	m.G0 = S + 16
	if p != 0 {
		C = p
		goto o
	}
w:
	aj = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bc == aj {
		C = aj
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(bc)+44))
	if z == 0 {
		C = aj
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	A = 0
	c2 = m.G0
	T = c2 - 16
	m.G0 = T
	if z == A {
		B = A
		goto g
	}
	if ak == 0 {
		B = A
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if c3 == 0 {
		B = A
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bd = 0
	c5 = Fn12224(m, c4, ak, f, h, bd)
	a = m.M
	c6 = Fn12225(m, z, ak, f, h, c5, T+12)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if c7 == bd {
		B = A
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c6)+16))
	B = c8
g:
	m.G0 = T + 16
	C = B
o:
	if h == b+112 {
		goto x
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == c9 {
		goto x
	}
	da = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[da].(func(*base.Module, int32))(m, h)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
x:
	if C != 0 {
		d = C
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	U = de
	D = dc
	V = dd
v:
	if U == 0 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(U)+44))
	if E == 0 {
		goto y
	}
	F = 0
	df = m.G0
	W = df - 16
	m.G0 = W
	if E == F {
		q = F
		goto h
	}
	if D == 0 {
		q = F
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if dg == 0 {
		q = F
		goto h
	}
	dh = *(*int32)(unsafe.Add(a, uint32(E)+16))
	be = 0
	di = Fn12224(m, dh, D, f, V, be)
	a = m.M
	dj = Fn12225(m, E, D, f, V, di, W+12)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if dk == be {
		q = F
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(dj)+16))
	q = dl
h:
	m.G0 = W + 16
	if q != 0 {
		d = q
		goto p
	}
y:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bf == 0 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(bf)+44))
	if G == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = 0
	dm = m.G0
	X = dm - 16
	m.G0 = X
	if G == H {
		r = H
		goto i
	}
	if al == 0 {
		r = H
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if dn == 0 {
		r = H
		goto i
	}
	do = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bh = 0
	dp = Fn12224(m, do, al, f, bg, bh)
	a = m.M
	dq = Fn12225(m, G, al, f, bg, dp, X+12)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if dr == bh {
		r = H
		goto i
	}
	ds = *(*int32)(unsafe.Add(a, uint32(dq)+16))
	r = ds
i:
	m.G0 = X + 16
	if r != 0 {
		d = r
		goto p
	}
z:
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	dt = Fn12533(m, l0, l2, 533, 2, bi, bj, Y, Y, 9309681, b)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	e = Y
c:
	m.G0 = b + 176
	return e
K:
	if l2 == 0 {
		e = g
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cS != 0 {
		goto L
	}
	e = g
	goto c
M:
	cT = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	f = cT
	goto N
O:
	Fn12530(m, l0)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto b
	}
	e = 0
	goto c
p:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	if bk == 0 {
		goto A
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if bl == 0 {
		goto A
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	dw = Fn12238(m, bl, dv, 8823)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto b
	}
A:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = bm
	if l1 != 0 {
		goto P
	}
	s = 0
Q:
	switch bm - 2 {
	case 0, 1, 3, 8:
		goto R
	case 2, 4:
		goto S
	case 5:
		goto T
	case 6, 7:
		goto U
	default:
		c = 1
	}
a:
	J = c
j:
	if J == 0 {
		goto V
	}
	as = 1
W:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if dI != 4 {
		L = as
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l4 == at {
		goto X
	}
	if l4 == 0 {
		goto Y
	}
	if at == 0 {
		goto Z
	}
	au = l4
	av = at
aa:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bz != dJ {
		goto ab
	}
	bA = 1
	if bz != 0 {
		au = au + bA
		av = av + bA
		goto aa
	}
	K = 1
k:
	if K != 0 {
		L = as
		goto B
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	bE = 0
	dK = Fn12533(m, l0, l2, 500, 2, bB, bC, bD, bE, 9347039, b+80)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
	L = bE
B:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bF == 2 {
		goto ac
	}
	aw = bF
	ax = L
ad:
	if uint32(aw-3) <= 1 {
		goto ae
	}
	ae = ax
	bI = aw
af:
	if bI != 10 {
		O = ae
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bK == 0 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(bK)+36))
	if v == 0 {
		goto C
	}
	k = 0
	if v == k {
		l = k
		goto d
	}
	if l4 == 0 {
		l = k
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bL == 0 {
		l = k
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bN = base.I32_rotl(bM, int32(15))
	bO = bM ^ 15104
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if bP != 0 {
		goto ag
	}
	aA = bO
	bV = bN
ah:
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	bX = aA * 81
	bY = 7
	aB = 5
	aC = base.I32_rotl(bX+base.I32_rotl(bV+aA*9, bY)*aB, bY) * aB
	aD = aC ^ bX + base.I32_rotl(aC, int32(14))
	aE = aD ^ aC + base.I32_rotl(aD, int32(26))
	bZ = aE ^ aD + base.I32_rotl(aE, aB)
	b0 = bZ ^ aE + base.I32_rotl(bZ, int32(24))
	aF = bL - 1
	b1 = b0 & aF
	b2 = bW + b1*20
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if b3 == 0 {
		l = k
		goto d
	}
	i = b2
	b4 = b3
	aG = 0
ai:
	if b4 != b0|-2147483648 {
		goto r
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if dT == 0 {
		goto s
	}
	if l4 != b5 {
		goto s
	}
	dU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dU != 0 {
		goto s
	}
	dV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dV == 0 {
		goto D
	}
s:
	dW = Fn27948(m, b5, l4)
	a = m.M
	if dW != 0 {
		goto r
	}
	dX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dX != 0 {
		goto r
	}
	dY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dY == 0 {
		goto D
	}
r:
	b6 = aG + (b1 + 1)
	if b6&aF != 0 {
		goto aj
	}
	aH = bW
ak:
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == 0 {
		l = k
		goto d
	}
	b7 = aG + 1
	if uint32(b7) <= uint32((b6-aI)&aF) {
		i = aH
		b4 = aI
		aG = b7
		goto ai
	}
	l = k
d:
	if l != 0 {
		aU = ae
		goto E
	}
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if b8 == 0 {
		goto F
	}
	w = *(*int32)(unsafe.Add(a, uint32(b8)+36))
	if w == 0 {
		goto F
	}
	n = 0
	if w == n {
		o = n
		goto e
	}
	if l4 == 0 {
		o = n
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if b9 == 0 {
		o = n
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cb = base.I32_rotl(ca, int32(15))
	cc = ca ^ 15104
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if cd != 0 {
		goto al
	}
	aL = cc
	cj = cb
am:
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	cl = aL * 81
	cm = 7
	aM = 5
	aN = base.I32_rotl(cl+base.I32_rotl(cj+aL*9, cm)*aM, cm) * aM
	aO = aN ^ cl + base.I32_rotl(aN, int32(14))
	aP = aO ^ aN + base.I32_rotl(aO, int32(26))
	cn = aP ^ aO + base.I32_rotl(aP, aM)
	co = cn ^ aP + base.I32_rotl(cn, int32(24))
	aQ = b9 - 1
	cp = co & aQ
	cq = ck + cp*20
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if cr == 0 {
		o = n
		goto e
	}
	j = cq
	cs = cr
	aR = 0
an:
	if cs != co|-2147483648 {
		goto t
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if d0 == 0 {
		goto u
	}
	if l4 != ct {
		goto u
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if d1 != 0 {
		goto u
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if d2 == 0 {
		goto G
	}
u:
	d3 = Fn27948(m, ct, l4)
	a = m.M
	if d3 != 0 {
		goto t
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if d4 != 0 {
		goto t
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if d5 == 0 {
		goto G
	}
t:
	cu = aR + (cp + 1)
	if cu&aQ != 0 {
		goto ao
	}
	aS = ck
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == 0 {
		o = n
		goto e
	}
	cv = aR + 1
	if uint32(cv) <= uint32((cu-aT)&aQ) {
		j = aS
		cs = aT
		aR = cv
		goto an
	}
	o = n
e:
	if o != 0 {
		aU = ae
		goto E
	}
F:
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	cy = 0
	d7 = Fn12533(m, l0, l2, 537, 2, l4, cw, cx, cy, 9315176, b - -64)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto b
	}
	aU = cy
E:
	if bJ != 0 {
		goto aq
	}
ar:
	cC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	cE = 0
	ea = Fn12533(m, l0, l2, 527, 2, l4, cC, cD, cE, 9306620, b+48)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	O = cE
q:
	ec = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ec != 9 {
		af = O
		goto H
	}
	cF = d + 52
as:
	aZ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if aZ != 0 {
		goto at
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	cK = 0
	ee = Fn12533(m, l0, l2, 502, 2, l4, cI, cJ, cK, 9305209, b+32)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	af = cK
H:
	eg = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if eg != 4 {
		a6 = af
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if a3 == l4 {
		goto au
	}
	if a3 == 0 {
		goto av
	}
	if l4 == 0 {
		goto aw
	}
	a4 = a3
	a5 = l4
ax:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cL != eh {
		goto ay
	}
	cM = 1
	if cL != 0 {
		a4 = a4 + cM
		a5 = a5 + cM
		goto ax
	}
	Q = 1
l:
	if Q != 0 {
		a6 = af
		goto I
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cN
	cQ = 0
	ei = Fn12533(m, l0, l2, 502, 2, cN, cO, cP, cQ, 9347392, b+16)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto b
	}
	a6 = cQ
I:
	ek = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	el = *(*int32)(unsafe.Add(a, uint32(d)+40))
	em = Fn12569(m, l0, l1, ek, el, l4)
	a = m.M
	en = m.ExcPending
	if en == 0 {
		e = em & a6
		goto c
	}
b:
	return 0
P:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	s = dy & 4
	goto Q
az:
	J = base.B2i32(bs == 0)
	goto j
T:
	ac = 0
	if l4 == ac {
		c = ac
		goto a
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if dE == 0 {
		c = ac
		goto a
	}
	bw = Fn12257(m, l4, -1, s|2)
	a = m.M
	if bw == 0 {
		c = ac
		goto a
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	J = base.B2i32(dF == 0)
	goto j
U:
	u = 0
	if l4 == u {
		c = u
		goto a
	}
	I = l4
aA:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	bq = dC - 9
	if 23 < uint32(bq) {
		goto J
	}
	if int32(1)<<(uint(bq)%32)&8388627 == 0 {
		goto J
	}
	I = I + 1
	goto aA
R:
	aa = 0
	if l4 == aa {
		c = aa
		goto a
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if dA == 0 {
		c = aa
		goto a
	}
	bp = Fn12257(m, l4, -1, s)
	a = m.M
	if bp == 0 {
		c = aa
		goto a
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	J = base.B2i32(dB == 0)
	goto j
S:
	t = 0
	if l4 == t {
		c = t
		goto a
	}
	am = Fn12257(m, l4, -1, s)
	a = m.M
	if am == 0 {
		c = t
		goto a
	}
	if am == l4 {
		c = t
		goto a
	}
	an = am
aB:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bn != 32 {
		J = base.B2i32(bn == 0)
		goto j
	}
	bo = an
aC:
	Z = bo + 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if dz == 32 {
		bo = Z
		goto aC
	}
	ao = Fn12257(m, Z, -1, s)
	a = m.M
	if ao == 0 {
		c = t
		goto a
	}
	if ao != Z {
		an = ao
		goto aB
	}
	c = t
	goto a
aD:
	br = s | 2
	ap = Fn12257(m, I, -1, br)
	a = m.M
	if ap == 0 {
		c = u
		goto a
	}
	if I == ap {
		c = u
		goto a
	}
	aq = ap
aE:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bs != 32 {
		goto az
	}
	ab = aq
	bt = 32
aF:
	bu = bt & 255
	if bu != 32 {
		goto aG
	}
	bv = ab + 1
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	ab = bv
	bt = dD
	goto aF
J:
	goto aD
aG:
	if bu == 0 {
		c = 1
		goto a
	}
	ar = Fn12257(m, ab, -1, br)
	a = m.M
	if ar == 0 {
		c = u
		goto a
	}
	if ab != ar {
		aq = ar
		goto aE
	}
	c = u
	goto a
V:
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	by = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	dG = Fn12533(m, l0, l2, 502, 2, bx, by, ad, ad, 9322547, b+96)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto b
	}
	as = ad
	goto W
X:
	K = 1
	goto k
Y:
	K = 0
	goto k
Z:
	K = 0
	goto k
ab:
	K = 0
	goto k
ac:
	if l0 != 0 {
		goto aH
	}
aI:
	dN = Fn12552(m, l0, l1, l4, l3)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto b
	}
	if dN != 0 {
		goto aJ
	}
	bG = 0
aK:
	dP = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aw = dP
	ax = bG
	goto ad
aH:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if dM&8 != 0 {
		O = L
		goto q
	}
	goto aI
aJ:
	bG = L
	goto aK
ae:
	dQ = Fn12558(m, l0, l1, l4, l3)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto b
	}
	if dQ != 0 {
		goto aL
	}
	bH = 0
aM:
	dS = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ae = bH
	bI = dS
	goto af
aL:
	bH = ax
	goto aM
ag:
	bQ = bP
	ay = l4 + 1
	bR = bO
	bS = bN
aN:
	az = (bR + bQ&255) * 9
	bT = base.I32_rotl(az+bS, int32(7)) * 5
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bU != 0 {
		bQ = bU
		ay = ay + 1
		bR = az
		bS = bT
		goto aN
	}
	aA = az
	bV = bT
	goto ah
aO:
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	l = dZ
	goto d
D:
	goto aO
aj:
	aH = i + 20
	goto ak
al:
	ce = cd
	aJ = l4 + 1
	cf = cc
	cg = cb
aP:
	aK = (cf + ce&255) * 9
	ch = base.I32_rotl(aK+cg, int32(7)) * 5
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if ci != 0 {
		ce = ci
		aJ = aJ + 1
		cf = aK
		cg = ch
		goto aP
	}
	aL = aK
	cj = ch
	goto am
aQ:
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	o = d6
	goto e
G:
	goto aQ
ao:
	aS = j + 20
	goto ap
aq:
	aV = bJ
aR:
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if aW == l4 {
		goto aS
	}
	if aW == 0 {
		goto aT
	}
	if l4 == 0 {
		goto aU
	}
	aX = aW
	aY = l4
aV:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if cz != d9 {
		goto aW
	}
	cA = 1
	if cz != 0 {
		aX = aX + cA
		aY = aY + cA
		goto aV
	}
	N = 1
m:
	if N != 0 {
		O = aU
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cB != 0 {
		aV = cB
		goto aR
	}
	goto ar
aS:
	N = 1
	goto m
aT:
	N = 0
	goto m
aU:
	N = 0
	goto m
aW:
	N = 0
	goto m
at:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 == l4 {
		goto aX
	}
	if a0 == 0 {
		goto aY
	}
	if l4 == 0 {
		goto aZ
	}
	a1 = a0
	a2 = l4
a0:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if cG != ed {
		goto a1
	}
	cH = 1
	if cG != 0 {
		a1 = a1 + cH
		a2 = a2 + cH
		goto a0
	}
	P = 1
n:
	if P == 0 {
		cF = aZ
		goto as
	}
	af = O
	goto H
aX:
	P = 1
	goto n
aY:
	P = 0
	goto n
aZ:
	P = 0
	goto n
a1:
	P = 0
	goto n
au:
	Q = 1
	goto l
av:
	Q = 0
	goto l
aw:
	Q = 0
	goto l
ay:
	Q = 0
	goto l
}
func Fn12919(m *base.Module, l0 int32) {
	a := m.M
	var C, an, d, b, D, ao, e, E, ap, aq, f, F, ar, as, G, at int32
	var au, av, g, H, aw, ax, h, I, ay, az, J, aA, aB, aC, aD, aE int32
	var i, K, aF, aG, j, L, aH, aI, N, aJ, O, aK, aL, aM, k, P int32
	var aN, aO, l, Q, aP, aQ, aR, aS, n, R, aT, aU, o, S, aV, aW int32
	var aX, aY, p, T, aZ, a0, q, U, a1, a2, r, V, a3, a4, a5, a6 int32
	var a7, a8, s, W, a9, ba, t, X, bb, bc, bd, be, u, Y, bf, bg int32
	var v, Z, bh, bi, aa, w, ab, bj, bk, ac, bl, bm, bn, bo, x, ad int32
	var bp, bq, y, ae, br, bs, z, af, bt, bu, ag, bv, bw, ah, c, ai int32
	var aj, bx, by, bz, bA, bB, A, ak, bC, bD, B, al, bE, bF, bG, bH int32
	var bI, bJ, am, bK int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C != 0 {
		goto n
	}
o:
	return
n:
	if 0 < C {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto o
p:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 0
r:
	b = *(*int32)(unsafe.Add(a, uint32(an+d<<2)))
	if b == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	switch D - 2 {
	case 0, 19:
		goto s
	case 1, 7, 8, 9, 10, 11, 17, 18:
		goto b
	case 2, 3:
		goto t
	case 4, 5, 6:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	case 16:
		goto z
	case 20, 21, 22:
		goto A
	case 23:
		goto B
	case 24:
		goto C
	default:
	}
	switch D - 2000 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
b:
	am = d + 1
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if am < bK {
		d = am
		goto r
	}
	goto q
D:
	bI = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bI].(func(*base.Module, int32))(m, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
z:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	bC = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bC].(func(*base.Module, int32))(m, A)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if ak == 0 {
		goto c
	}
	B = ak
F:
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	bE = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bE].(func(*base.Module, int32))(m, B)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if al != 0 {
		B = al
		goto F
	}
c:
	bG = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bG].(func(*base.Module, int32))(m, b)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
A:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	bp = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bp].(func(*base.Module, int32))(m, x)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if ad == 0 {
		goto d
	}
	y = ad
G:
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	br = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[br].(func(*base.Module, int32))(m, y)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if ae != 0 {
		y = ae
		goto G
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z != 0 {
		goto H
	}
I:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah != 0 {
		goto J
	}
K:
	bA = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bA].(func(*base.Module, int32))(m, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
s:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	bf = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bf].(func(*base.Module, int32))(m, u)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if Y == 0 {
		goto e
	}
	v = Y
L:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	bh = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bh].(func(*base.Module, int32))(m, v)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if Z != 0 {
		v = Z
		goto L
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aa != 0 {
		goto M
	}
N:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ac != 0 {
		goto O
	}
P:
	bn = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bn].(func(*base.Module, int32))(m, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
y:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[a9].(func(*base.Module, int32))(m, s)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if W == 0 {
		goto f
	}
	t = W
Q:
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bb].(func(*base.Module, int32))(m, t)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if X != 0 {
		t = X
		goto Q
	}
f:
	bd = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bd].(func(*base.Module, int32))(m, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
x:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	aZ = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aZ].(func(*base.Module, int32))(m, p)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if T == 0 {
		goto g
	}
	q = T
R:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	a1 = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[a1].(func(*base.Module, int32))(m, q)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if U != 0 {
		q = U
		goto R
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r != 0 {
		goto S
	}
T:
	a7 = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[a7].(func(*base.Module, int32))(m, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
u:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aT].(func(*base.Module, int32))(m, n)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if R == 0 {
		goto h
	}
	o = R
U:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aV].(func(*base.Module, int32))(m, o)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if S != 0 {
		o = S
		goto U
	}
h:
	aX = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aX].(func(*base.Module, int32))(m, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
B:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	aN = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aN].(func(*base.Module, int32))(m, k)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if P == 0 {
		goto i
	}
	l = P
V:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aP].(func(*base.Module, int32))(m, l)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if Q != 0 {
		l = Q
		goto V
	}
i:
	aR = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aR].(func(*base.Module, int32))(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
v:
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	aF = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aF].(func(*base.Module, int32))(m, i)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if K == 0 {
		goto j
	}
	j = K
W:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aH].(func(*base.Module, int32))(m, j)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if L != 0 {
		j = L
		goto W
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N != 0 {
		goto X
	}
Y:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O != 0 {
		goto Z
	}
aa:
	aL = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aL].(func(*base.Module, int32))(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
E:
	aD = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aD].(func(*base.Module, int32))(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
C:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aw].(func(*base.Module, int32))(m, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if H == 0 {
		goto k
	}
	h = H
ab:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[ay].(func(*base.Module, int32))(m, h)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if I != 0 {
		h = I
		goto ab
	}
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if J != 0 {
		goto ac
	}
ad:
	aB = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aB].(func(*base.Module, int32))(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
w:
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[ap].(func(*base.Module, int32))(m, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if E == 0 {
		goto l
	}
	f = E
ae:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[ar].(func(*base.Module, int32))(m, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if F != 0 {
		f = F
		goto ae
	}
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G != 0 {
		goto af
	}
ag:
	au = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[au].(func(*base.Module, int32))(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
t:
	Fn12915(m, b)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		goto b
	}
a:
	return
af:
	Fn13094(m, G)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto ag
ac:
	Fn13094(m, J)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto ad
X:
	Fn12801(m, N)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto Y
Z:
	Fn13094(m, O)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto aa
S:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if V != 0 {
		goto ah
	}
ai:
	a5 = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[a5].(func(*base.Module, int32))(m, r)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto T
ah:
	a3 = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[a3].(func(*base.Module, int32))(m, V)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto ai
M:
	w = aa
aj:
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	bj = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bj].(func(*base.Module, int32))(m, w)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if ab != 0 {
		w = ab
		goto aj
	}
	goto N
O:
	bl = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bl].(func(*base.Module, int32))(m, ac)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto P
H:
	af = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if af != 0 {
		goto ak
	}
	ag = z
al:
	bv = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bv].(func(*base.Module, int32))(m, ag)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto I
ak:
	Fn12721(m, af)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ag = bu
	goto al
J:
	c = ah
am:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aj != 0 {
		goto an
	}
m:
	by = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[by].(func(*base.Module, int32))(m, c)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if ai != 0 {
		c = ai
		goto am
	}
	goto K
an:
	Fn12721(m, aj)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn13786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var Q, au, b, g, av, l, aw, ax, R, ay, h, az, z, aA, S, A int32
	var aB, aC, aD, aE, u, v, T, B, aF, aG, c, aH, aI, aJ, aK, aL int32
	var aM, aN, C, aO, D, aP, aQ, U, aR, aS, E, V, aT, aU, aV, W int32
	var aW, aX, aY, aZ, a0, X, a1, a2, a3, a4, Y, Z, n, aa, a5, o int32
	var a6, ab, a7, a8, a9, ba, p, q, w, ac, r, bb, bc, bd, F, G int32
	var H, be, bf, bg, ad, ae, af, ag, bh, bi, i, j, bj, bk, I, bl int32
	var bm, bn, bo, bp, bq, br, J, bs, bt, bu, k, bv, bw, bx, K, by int32
	var x, ah, bz, ai, bA, bB, bC, bD, bE, bF, bG, bH, aj, bI, bJ, bK int32
	var bL, bM, ak, bN, al, am, s, y, an, ao, bO, ap, bP, aq, bQ, bR int32
	var L, N, O, ar, bS, bT, as, at, bU, bV, P, bW, d, e, f, bX int32
	var bY, bZ, b0 int32
	var t int64
	Q = 0
	au = m.G0
	b = au - 304
	m.G0 = b
	g = Fn15111(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	if g <= 0 {
		goto k
	}
	h = -1
	az = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	z = l0 + 1016
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aA != 0 {
		goto l
	}
	S = l6 + 8
m:
	if l8 == 0 {
		goto n
	}
	A = 23326007
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if aB != 2 {
		u = A
		v = 0
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+756))
	if aD != 0 {
		u = A
		v = 0
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l6)+756))
	u = A
	v = aE
e:
	if v != 0 {
		goto o
	}
	T = S
p:
	if l8 != 0 {
		goto q
	}
	B = z
r:
	aF = Fn13676(m, l0, l1, 0, l6+72, az, B)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto s
	}
	c = Fn15015(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	aI = Fn15022(m, c, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI <= 0 {
		goto g
	}
	aK = Fn15025(m, c, b+240, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if 0 < aK {
		goto t
	}
g:
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1849, 8614954)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	C = 0
	Fn13931(m, l0, 80, 786691, C, C)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = C
	e = c
	f = h
b:
	Fn15844(m, b+176, 64)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn15844(m, b+112, 64)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn15598(m, d)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn15016(m, e)
	a = m.M
	b0 = m.ExcPending
	if b0 == 0 {
		m.G0 = b + 304
		return f
	}
a:
	return 0
k:
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1803, 8614954)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = 0
	Fn13931(m, l0, 80, 786691, R, R)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = 0
	e = Q
	f = -1
	goto b
l:
	S = z
	goto m
n:
	u = 23325996
	v = 0
	goto e
o:
	T = z
	goto p
q:
	B = T
	goto r
s:
	d = 0
	e = Q
	f = h
	goto b
t:
	D = 0
	aP = Fn13675(m, l0, l1, B, u, 10, b+240, g, b+176, g)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		d = D
		e = c
		f = h
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	aS = *(*int32)(unsafe.Add(a, uint32(U)+672))
	E = 0
	V = Fn13674(m, aR, aS, l1, b+176, 23324124, 8, E, E, b+112, g, E)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if V == 0 {
		goto u
	}
v:
	if V == 0 {
		d = D
		e = c
		f = h
		goto b
	}
	aX = Fn15022(m, c, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX <= 0 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if a2 != 1 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	if a3 != 1 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	if a4 != 1 {
		goto i
	}
	Y = b + 44
	Z = b + 48
	n = 0
	if l0 == n {
		o = n
		goto d
	}
	if Y == 0 {
		o = n
		goto d
	}
	if Z == 0 {
		o = n
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2312))
	if aa == 0 {
		o = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+2316))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a5
	o = 1
d:
	if o == 1 {
		goto j
	}
	i = 1885
	j = 786691
c:
	Fn14959(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn14960(m, 8977024, i, 8614954)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	I = 0
	Fn13931(m, l0, 80, j, I, I)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d = I
	e = c
	f = h
	goto b
u:
	Fn14959(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn14960(m, 8986401, 117, 8884203)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	W = 0
	Fn13931(m, l0, 80, 786691, W, W)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto v
w:
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1867, 8614954)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	X = 0
	Fn13931(m, l0, 80, 786691, X, X)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = D
	e = c
	f = h
	goto b
h:
	bm = Fn15023(m, c, l2, l3)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if 0 < bm {
		goto x
	}
y:
	Fn14959(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1926, 8614954)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	J = 0
	Fn13931(m, l0, 80, 786691, J, J)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	d = J
	e = c
	f = h
	goto b
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a8 == 0 {
		goto z
	}
	p = 786691
	q = 1912
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if w <= 0 {
		i = q
		j = p
		goto c
	}
	if uint32(w) < 4 {
		i = q
		j = p
		goto c
	}
	ac = w - 4
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	F = bb<<8 | bc<<16 | bd
	if uint32(ac) <= uint32(F) {
		i = q
		j = p
		goto c
	}
	G = ac + (F ^ -1)
	if uint32(G) < 3 {
		i = q
		j = p
		goto c
	}
	H = F + r
	be = int32(*(*uint8)(unsafe.Add(a, uint32(H)+6)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(H)+7)))
	ad = be<<8 | bf<<16 | bg
	if uint32(G-3) < uint32(ad) {
		i = q
		j = p
		goto c
	}
	ae = w - G + ad + 3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	af = ae
	ag = r
A:
	bh = Fn15023(m, c, ag, af)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if 0 < bh {
		goto h
	}
	i = 1919
	j = 786691
	goto c
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	ab = Fn14237(m, a6, 3, 0, b+44)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	if 0 < ab {
		goto j
	}
	i = 1892
	j = 332
	goto c
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	af = a9
	ag = ba
	goto A
B:
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+672))
	k = Fn15600(m, bt, bu, b+112, g)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if k == 0 {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+672))
	if x != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	bA = Fn15109(m, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+672))
	bE = Fn15475(m, c, 0, bA, bC, bD, k, b)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE <= 0 {
		goto f
	}
	bG = Fn15480(m, c, b+240, g)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG <= 0 {
		goto f
	}
	if l7 != 0 {
		goto F
	}
	aj = b + 48
G:
	bI = Fn15482(m, c, aj, b+44)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI <= 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bK == g {
		goto H
	}
f:
	Fn14959(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1951, 8614954)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ak = 0
	Fn13931(m, l0, 80, 786691, ak, ak)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d = k
	e = c
	f = h
	goto b
x:
	bo = Fn15025(m, c, b+240, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if 0 < bo {
		goto B
	}
	goto y
C:
	Fn14959(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1934, 8614954)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	K = 0
	Fn13931(m, l0, 80, 786691, K, K)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	d = K
	e = c
	f = h
	goto b
D:
	ah = 0
	if x == ah {
		ai = ah
		goto I
	}
	bz = Fn27955(m, x)
	a = m.M
	ai = bz
I:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 8549431
	goto E
H:
	al = 1
	if l7 != 0 {
		d = k
		e = c
		f = al
		goto b
	}
	am = b + 48
	s = 0
	if g == s {
		goto J
	}
	if g != 1 {
		goto K
	}
	O = s
	ar = s
L:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l4+O))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(am+O))))
	as = ar | (bS ^ bT)
M:
	at = as
N:
	if at == 0 {
		d = k
		e = c
		f = al
		goto b
	}
	Fn14959(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1961, 8614954)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	P = 0
	Fn13931(m, l0, 51, 253, P, P)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d = k
	e = c
	f = P
	goto b
F:
	aj = l5
	goto G
J:
	at = 0
	goto N
K:
	y = s
	an = s
O:
	ao = l4 + y
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = am + y
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	aq = 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ao+aq))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ap+aq))))
	L = an | (bO ^ bP) | (bQ ^ bR)
	N = y + 2
	if g&-2 != N {
		y = N
		an = L
		goto O
	}
	if g&1 == 0 {
		as = L
		goto M
	}
	O = N
	ar = L
	goto L
}
func Fn13961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, f, as, at, au, av, aw, l, ax, D, ay, az, n, E, F, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, o, aJ, G, aK, H, k, p, q int32
	var I, aL, aM, i, aN, J, aO, aP, aQ, K, r, L, aR, N, O, aS int32
	var aT, P, s, Q, t, R, S, aU, T, U, V, aV, W, h, c, aW int32
	var aX, aY, u, v, aZ, X, a0, w, x, a1, e, a2, a3, a4, y, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, Y, bn, bo, Z, bp, z, bq, aa, br, bs, A, ab, ac, bt, bu int32
	var bv, bw, bx, by, bz, g, bA, bB, bC, bD, d, bE, bF, bG, bH, ad int32
	var bI, bJ, bK, bL, ae, bM, bN, bO, bP, bQ, af, ag, ah, bR, bS, bT int32
	var j, ai, aj, bU, bV, bW, bX, bY, bZ, ak, al, b0, am, an, B, ao int32
	var ap, b int32
	var b1, b2, aq, b3, C int64
	ar = m.G0
	f = ar - 16
	m.G0 = f
	as = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	at = Fn13330(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at == 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+284))
	l = 0
	if l0 == l {
		n = l
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ax != 0 {
		n = l
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if D != 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = az
f:
	E = n
q:
	F = 0
	aA = Fn14237(m, E, 49, F, F)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if uint32(aw) < uint32(256-aA) {
		goto r
	}
	if l1 != 22 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if aC != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+292))
	if aD == aF+12 {
		goto c
	}
	b = -1
a:
	m.G0 = f + 16
	return b
b:
	return 0
o:
	b = -1
	goto a
p:
	ay = Fn14255(m, D)
	a = m.M
	E = ay
	goto q
r:
	b = -1
	goto a
c:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	o = m.T0[aI].(func(*base.Module, int32) int32)(m, aG)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if G != 0 {
		goto s
	}
t:
	b = 0
	goto a
s:
	aK = base.B2i32(l1 != 22)
	H = G
	k = 0
	p = 1
u:
	if l1 != 22 {
		i = k
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if q == 0 {
		i = k
		goto d
	}
	if k != 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+300))
	i = aM
d:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	J = 0
	aO = Fn14237(m, aN, 13, J, J)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	K = *(*int32)(unsafe.Add(a, uint32(aQ)+284))
	r = K - (aO + o)
	if uint32(r) <= uint32(K) {
		goto w
	}
	L = 0
x:
	if uint32(L) <= 12 {
		goto y
	}
	s = r
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(Q) < uint32(s) {
		goto A
	}
	t = s
B:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if R == 0 {
		goto g
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+768)))
	if 3 < uint32((S-1)&255) {
		goto g
	}
	T = int32(256) << (uint(S) % 32)
C:
	if uint32(T) < uint32(t) {
		goto D
	}
	h = t
E:
	if aK == 0 {
		goto F
	}
G:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bk = Fn13693(m, l0, l1, bi+bj, h, f+12)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if l1 != 22 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if bm == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if Y == 0 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	Z = bo + Y
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bp
	b2 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = b2
e:
	if bk <= 0 {
		goto H
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bz != h {
		goto I
	}
	if l1 != 22 {
		j = h
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+372))
	if bA != 0 {
		j = h
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	d = bC + bD
	if i != 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bE == 256 {
		goto i
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+288)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bF)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(g)+294)))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bG)
	bH = *(*int32)(unsafe.Add(a, uint32(g)+292))
	ad = 8
	bI = int32(uint32(bH) >> (uint(ad) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+292))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bJ)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+297)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bK)
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+296)))
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ae)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ae)
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(bL)
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(g)+294)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(g)+292))
	bO = int32(uint32(bN) >> (uint(ad) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(g)+292))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = d
	ah = bQ
J:
	bR = Fn13358(m, l0, ag, ah)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if bR == 0 {
		goto K
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = bT
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if j == ai {
		goto L
	}
	ak = ai - j
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	*(*int32)(unsafe.Add(a, uint32(al)+304)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = b0 + j
	am = j - 12
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = am
	an = am + i
	*(*int32)(unsafe.Add(a, uint32(al)+300)) = an
	B = ak
	ao = an
	ap = p
M:
	if B != 0 {
		H = B
		k = ao
		p = ap
		goto u
	}
	goto t
v:
	if !(uint32(q) < 13) {
		I = 12
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = H + I
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = q - I
		i = k
		goto d
	}
	b = -1
	goto a
w:
	L = r
	goto x
y:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	N = 0
	O = Fn14237(m, aR, 11, N, N)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if O <= 0 {
		goto N
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	P = *(*int32)(unsafe.Add(a, uint32(aT)+284))
	if uint32(P) <= uint32(o+12) {
		goto O
	}
	s = P - o
	goto z
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	b = O
	goto a
O:
	b = -1
	goto a
A:
	t = Q
	goto B
g:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+2044))
	T = aU
	goto C
D:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if U == 0 {
		goto j
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+768)))
	if 3 < uint32((V-1)&255) {
		goto j
	}
	W = int32(256) << (uint(V) % 32)
P:
	h = W
	goto E
j:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+2044))
	W = aV
	goto P
F:
	if uint32(h) < 12 {
		goto Q
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = h - 12
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = i
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if aW == 0 {
		goto R
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if v == 0 {
		goto S
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	X = aZ + v
	b1 = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(f))) = b1
	a0 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a0
	w = v
	x = u
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e = a1 + w
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a2)
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+294)))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+292))
	y = 8
	a5 = int32(uint32(a4) >> (uint(y) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+292))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(a6)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+297)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(a7)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+296)))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(a8)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+302)))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(c)+300))
	bb = int32(uint32(ba) >> (uint(y) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bc)
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+306)))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(c)+304))
	bf = int32(uint32(be) >> (uint(y) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(bg)
	goto G
Q:
	b = -1
	goto a
R:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	w = aX
	x = aY
	goto k
S:
	w = 0
	x = u
	goto k
H:
	if p == 0 {
		goto T
	}
	z = 0
	if l0 == z {
		A = z
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bq != 0 {
		A = z
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aa != 0 {
		goto U
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	A = bs
l:
	ab = A
V:
	ac = 0
	bt = Fn14237(m, ab, 43, ac, ac)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if bt <= 0 {
		goto W
	}
	aq = 0
	if l0 == 0 {
		C = aq
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bv != 0 {
		C = aq
		goto m
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	C = b3
m:
	if C&4096 != 0 {
		goto X
	}
	bw = Fn13330(m, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if bw == 0 {
		goto Y
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	B = by
	ao = i
	ap = 0
	goto M
T:
	b = -1
	goto a
U:
	br = Fn14255(m, aa)
	a = m.M
	ab = br
	goto V
W:
	b = -1
	goto a
X:
	b = -1
	goto a
Y:
	b = -1
	goto a
I:
	b = -1
	goto a
i:
	af = 12
	ag = d + af
	ah = h - af
	goto J
K:
	b = -1
	goto a
L:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if aj != 0 {
		goto Z
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+180)) = 0
	b = 1
	goto a
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+948))
	m.T0[aj].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, 1, bU, l1, bW, bX+j, as, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	goto n
	goto n
}
func Fn14125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, bc, b, S, T, bd, be, U, V, bf, W, bg, X, Y, Z, bh int32
	var aa, g, D, E, ab, ac, ad, ae, s, F, bi, af, h, G, t, i int32
	var ag, ah, ai, aj, bj, ak, al, bk, bl, am, bm, an, H, l, ao, n int32
	var u, ap, aq, ar, as, at, e, o, j, I, au, bn, av, aw, ax, ay int32
	var az, aA, aB, v, w, bo, bp, bq, aC, br, J, aD, aE, aF, aG, aH int32
	var K, bs, aI, aJ, aK, aL, L, f, p, N, aM, aN, aO, aP, O, aQ int32
	var aR, bt, aS, aT, aU, aV, aW, aX, x, aY, y, aZ, a0, bu, a1, a2 int32
	var bv, a3, a4, P, a5, bw, z, Q, A, a6, bx, by, a7, bz, a8, a9 int32
	var B, C, ba, bb, q, bA, bB, bC, bD, R, k, c, d int32
	r = 0
	bc = m.G0
	b = bc - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if S == r {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if T == 0 {
		goto g
	}
	bd = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	c = bd
	d = b
a:
	m.G0 = d + 16
	return c
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if U == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == 0 {
		goto p
	}
	if U == 5 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	X = bg
r:
	if X != -4 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z
	g = Y + 4
	D = Z
i:
	E = -2
	switch D + 1 {
	case 0:
		c = E
		d = b
		goto a
	default:
	case 2:
		goto s
	case 3, 11:
		goto t
	case 4:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if bA != 2048 {
		goto j
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	if bB&16 == 0 {
		goto j
	}
	if l1 == 0 {
		c = E
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = l1
	c = E
	d = b
	goto a
b:
	return 0
q:
	aa = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa
	g = l0
	D = aa
	goto i
h:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = l0
	D = bh
	goto i
o:
	V = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if V == 1 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bf != 0 {
		X = V
		goto r
	}
	c = -1
	d = b
	goto a
p:
	c = -1
	d = b
	goto a
c:
	if l1 == 0 {
		goto d
	}
	if k == 0 {
		goto d
	}
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, l1, R, k)
d:
	c = k
	d = b
	goto a
t:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = 0
	if l1 != 0 {
		goto x
	}
	n = ao
y:
	if n != 0 {
		goto z
	}
	ar = 1
	as = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if as == 0 {
		B = ar
		C = b
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if at == 0 {
		B = ar
		C = b
		goto e
	}
	e = at
	o = as
	j = r
A:
	I = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	au = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if bn&au == 0 {
		goto B
	}
	av = 255
	if 4294967168 < uint32(I) {
		f = av
		p = au
		goto f
	}
	aw = 0
	if I != -128 {
		f = av
		p = aw
		goto f
	}
	if 2 <= uint32(e) {
		goto C
	}
	L = aw
D:
	f = 0 - L
	p = L
f:
	N = e + p
	if j == 0 {
		A = N
		a6 = r
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(f)
	aM = 1
	aN = f & aM
	aO = e + o
	aP = p + j + e
	if e&aM != 0 {
		goto F
	}
	aT = aO
	aU = aN
	aV = aP
	aW = e
G:
	if e == 1 {
		z = N
		Q = j
		goto k
	}
	aX = 2
	x = aV - aX
	aY = aW
	y = aT - aX
	aZ = aU
H:
	a0 = 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(y+a0))))
	a1 = 255
	a2 = aZ + (bu^f)&a1
	*(*uint8)(unsafe.Add(a, uint32(x+a0))) = uint8(a2)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	a3 = 8
	a4 = (bv^f)&a1 + int32(uint32(a2)>>(uint(a3)%32))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(a4)
	P = 2
	a5 = aY - P
	if a5 != 0 {
		x = x - P
		aY = a5
		y = y - P
		aZ = int32(uint32(a4) >> (uint(a3) % 32))
		goto H
	}
	z = N
	Q = j
k:
	A = z
	a6 = z + Q
E:
	if A < 0 {
		goto I
	}
	if n == 0 {
		B = A
		C = b
		goto e
	}
	a8 = A
	a9 = a6
J:
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	B = a8
	C = b
e:
	ba = C
	bb = B
K:
	c = bb
	d = ba
	goto a
u:
	if l1 != 0 {
		goto L
	}
	h = 0
M:
	G = 0
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if t == G {
		H = G
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if i == 2147483647 {
		H = G
		goto l
	}
	if 0 < i {
		goto N
	}
	if h == 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(bm)
	an = am + 1
O:
	*(*int32)(unsafe.Add(a, uint32(h))) = an
m:
	H = i + 1
l:
	c = H
	d = b
	goto a
s:
	s = -1
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == s {
		c = s
		d = b
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if bi == -4 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if F != 0 {
		goto P
	}
	if af == 0 {
		c = s
		d = b
		goto a
	}
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(F)
	R = b + 11
	k = 1
	goto c
w:
	ab = -1
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if ad == 0 {
		c = ab
		d = b
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if ae != 0 {
		R = ad
		k = ae
		goto c
	}
	c = ab
	d = b
	goto a
v:
	c = 0
	d = b
	goto a
P:
	if af <= 0 {
		goto n
	}
	c = s
	d = b
	goto a
L:
	h = b + 12
	goto M
N:
	if h == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ai = ah & (ah << 28 >> 31) & 7
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ai)
	aj = ag + 1
	if i != 0 {
		goto Q
	}
R:
	ak = aj + i
	al = ak - 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bl = bk & (int32(255) << (uint(ai) % 32))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bl)
	an = ak
	goto O
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	base.MemoryCopy(m, aj, bj, i)
	goto R
S:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bw)
	z = 1
	Q = u
	goto k
x:
	n = b + 12
	goto y
z:
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ap != 0 {
		goto T
	}
U:
	if u != 0 {
		goto S
	}
	a8 = 1
	a9 = r
	goto J
T:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if aq != 0 {
		e = aq
		o = ap
		j = u
		goto A
	}
	goto U
B:
	f = ao
	p = base.B2i32(I < 0)
	goto f
C:
	ax = e - 1
	ay = 3
	az = ax & ay
	aA = 0
	if uint32(ay) <= uint32(e-2) {
		goto V
	}
	aE = aA
	aF = 1
W:
	aG = aE
	aH = az
	K = aF + o
X:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aI = aG | bs
	aJ = 1
	aK = aH - aJ
	if aK != 0 {
		aG = aI
		aH = aK
		K = K + aJ
		goto X
	}
	aL = aI
Y:
	L = base.B2i32(aL != 0)
	goto D
V:
	aB = aA
	v = 0
Z:
	w = o + v
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(w+3))))
	aC = 4
	br = int32(*(*uint8)(unsafe.Add(a, uint32(w+aC))))
	J = aB | bo | bp | bq | br
	aD = v + aC
	if ax&-4 != aD {
		aB = J
		v = aD
		goto Z
	}
	if az == 0 {
		aL = J
		goto Y
	}
	aE = J
	aF = v + 5
	goto W
F:
	O = 1
	aQ = aP - O
	aR = aO - O
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aS = aN + (bt ^ f&255)
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(aS)
	aT = aR
	aU = int32(uint32(aS) >> 8)
	aV = aQ
	aW = e - O
	goto G
I:
	Fn14959(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	Fn14960(m, 8975506, 213, 9059899)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	a7 = 0
	Fn14961(m, 13, 223, a7, a7)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	ba = b
	bb = 0
	goto K
j:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	R = bD
	k = bC
	goto c
}
func Fn14329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, d4, d5, d6, bF, d7, d8, d9, ea, eb, ec, bG, ed, ee, ef, eg int32
	var r, F, eh, c, ei, d, ej, ek, el, av, s, aw, bH, bI, ax, bJ int32
	var ay, az, bK, aA, aB, bL, aC, aD, bM, bN, bO, bP, aE, t, bQ, bR int32
	var bS, u, bT, bU, bV, bW, bX, bY, aF, bZ, b0, b1, em, en, eo, b int32
	var G, aG, ep, eq, b2, er, aH, es, b3, b4, g, v, et, eu, b5, ev int32
	var ew, w, ex, ey, b6, b7, b8, b9, aI, f, ca, cb, cc, cd, aJ, x int32
	var ce, H, I, h, cf, cg, i, j, ch, J, ci, cj, ck, cl, cm, K int32
	var aK, aL, aM, L, cn, aN, aO, co, N, cp, O, P, aP, cq, cr, cs int32
	var ct, aQ, e, aR, k, l, n, cu, aS, cv, cw, cx, cy, Q, cz, aT int32
	var cA, aU, cB, aV, cC, aW, cD, aX, cE, aY, aZ, cF, cG, cH, R, S int32
	var T, U, y, V, cI, cJ, cK, a0, cL, cM, cN, a1, cO, W, X, Y int32
	var a2, cP, cQ, cR, cS, a3, cT, cU, cV, cW, cX, a4, cY, a5, a6, Z int32
	var aa, z, cZ, ab, c0, ac, ad, ez, a7, eA, c1, eB, c2, eC, a8, c3 int32
	var c4, a9, c5, ba, eD, c6, c7, c8, o, p, q, c9, A, bb, bc, bd int32
	var da, db, dc, ae, be, bf, bg, bh, B, dd, af, bi, de, df, C, ag int32
	var ah, ai, aj, bj, bk, dg, dh, eE, di, dj, dk, eF, eG, bl, dl, eH int32
	var dm, bm, eI, ak, dn, al, bn, bo, do, dp, eJ, eK, bp, bq, br, dq int32
	var eL, eM, bs, eN, eO, dr, ds, am, eP, an, bt, eQ, dt, bu, du, ao int32
	var eR, ap, bv, eS, dv, bw, dw int32
	var eT, bx, eU, by, dx, dy, dz, dA, aq, dB, eV, dC, eW, ar, dD, eX int64
	var dE, eY, dF, bz, dG, D, dH, eZ, dI, bA, dJ, e0, dK, e1, as, dL int64
	var e2, dM, e3, dN, dO, bB, dP, dQ, e4, e5, dR, e6, e7, at, dS, e8 int64
	var e9, dT, fa, fb, dU, bC, dV, dW, fc, fd, dX, bD, dY, fe, ff, dZ int64
	var fg, fh, au, d0, fi, fj, d1, fk, fl, d2, d3, bE int64
	E = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d4 == E {
		goto m
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	d9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(d8+d9<<2-4)))
	if ea == 0 {
		goto n
	}
	Fn14317(m, l4)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if l0 == 0 {
		goto o
	}
	r = l0
p:
	F = Fn14319(m, l4)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	c = Fn14319(m, l4)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	d = Fn14319(m, l4)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	ek = Fn14344(m, d, l3)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av+s<<2-4)))
	bH = 0
	bI = 16
	ax = int32(uint32(aw) >> (uint(bI) % 32))
	if ax != 0 {
		goto q
	}
	bJ = bH
r:
	if ax != 0 {
		goto s
	}
	ay = aw
t:
	az = int32(uint32(ay) >> 8)
	if az != 0 {
		goto u
	}
	bK = 0
v:
	if az != 0 {
		goto w
	}
	aA = ay
x:
	aB = int32(uint32(aA) >> 4)
	if aB != 0 {
		goto y
	}
	bL = 0
z:
	if aB != 0 {
		goto A
	}
	aC = aA
B:
	aD = int32(uint32(aC) >> 2)
	if aD != 0 {
		goto C
	}
	bM = 0
D:
	if aD != 0 {
		goto E
	}
	bN = aC
F:
	bO = base.B2i32(aw != bH) | bJ | bK | bL | bM + base.B2i32(1 < uint32(bN))
	bP = 32
	aE = base.I32_rem_s(bO, bP)
	t = bP - bO
	if s <= 0 {
		goto d
	}
	if s != 1 {
		goto G
	}
	bZ = 0
	b0 = E
H:
	b1 = av + bZ<<2
	em = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = int32(int64(em<<(uint(t)%32)) | int64(b0))
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	en = Fn14420(m, c, l2, t)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b < G {
		goto I
	}
	aG = b + 1
	ep = Fn14345(m, c, aG)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep == 0 {
		goto b
	}
	b2 = (b-G)<<2 + 4
	if b2 != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aG
	aH = aG
L:
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	b3 = es + b<<2
	if b != 1 {
		goto M
	}
	bx = 0
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(b3-4)))
	v = aH - b
	et = Fn14345(m, r, v)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = v
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b5 ^ ev
	ew = *(*int32)(unsafe.Add(a, uint32(r)))
	w = b + 1
	ex = Fn14345(m, F, w)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex == 0 {
		goto b
	}
	if 0 < v {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b5
	dk = 1
	if l1 == 0 {
		bl = dk
		goto e
	}
	eF = Fn14422(m, l1, c, t)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF != 0 {
		bl = dk
		goto e
	}
b:
	bl = 0
e:
	if l4 != 0 {
		goto Q
	}
f:
	if bl == 0 {
		goto R
	}
	if l0 != 0 {
		goto S
	}
T:
	if l1 != 0 {
		goto U
	}
V:
	return 1
m:
	Fn14959(m)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	Fn14960(m, 8974784, 217, 8426778)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bF = 0
	Fn14961(m, 3, 103, bF, bF)
	a = m.M
	d7 = m.ExcPending
	if d7 == 0 {
		return 0
	}
a:
	return 0
n:
	Fn14959(m)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	Fn14960(m, 8974784, 227, 8426778)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bG = 0
	Fn14961(m, 3, 107, bG, bG)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	return 0
o:
	ef = Fn14319(m, l4)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	r = ef
	goto p
q:
	bJ = bI
	goto r
s:
	ay = ax
	goto t
u:
	bK = 8
	goto v
w:
	aA = az
	goto x
y:
	bL = 4
	goto z
A:
	aC = aB
	goto B
C:
	bM = 2
	goto D
E:
	bN = aD
	goto F
G:
	bQ = 0
	bR = bQ - aE
	bS = int32(uint32(bR)>>8) | bR
	u = av
	bT = bQ
	bU = E
W:
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = int32(int64(bV<<(uint(t)%32)) | int64(bU))
	bW = u + 4
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = int32(int64(int32(uint32(bV)>>(uint(aE)%32))&bS) | int64(bX<<(uint(t)%32)))
	bY = int32(uint32(bX)>>(uint(aE)%32)) & bS
	aF = bT + 2
	if s&2147483646 != aF {
		u = u + 8
		bT = aF
		bU = bY
		goto W
	}
	if s&1 == 0 {
		goto d
	}
	bZ = aF
	b0 = bY
	goto H
I:
	aH = G
	goto L
J:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryFill(m, er+G<<2, int32(0), b2)
	goto K
M:
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(b3-8))))
	bx = eT
	goto N
O:
	b6 = 2
	b7 = 4
	b8 = v << (uint(b6) % 32)
	b9 = b & 3
	aI = b4 + b8
	f = b4 + aH<<(uint(b6)%32) - b7
	ca = E
	cb = ew + b8
X:
	cc = f - 4
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if cd == g {
		h = -1
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if aI == f {
		goto Y
	}
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(f-8))))
	by = eU
Z:
	x = Fn14323(m, cd, aJ, g)
	a = m.M
	dx = bx * base.I64_extend_i32_u(x)
	if uint64(dx) <= uint64(base.I64_extend_i32_u(aJ-x*g)<<32|by) {
		h = x
		goto c
	}
	ce = 1
	H = aJ + g*(ce-x)
	I = x - ce
	dy = dx
aa:
	if uint32(H) < uint32(g) {
		h = I
		goto c
	}
	dz = dy - bx
	if uint64(base.I64_extend_i32_u(H)<<32|by) < uint64(dz) {
		H = H + g
		I = I - 1
		dy = dz
		goto aa
	}
	h = I
c:
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	dA = 0
	if b <= 0 {
		goto ab
	}
	if 4 <= uint32(b) {
		goto ac
	}
	aK = cf
	aL = cg
	aM = b
	dG = dA
ad:
	D = base.I64_extend_i32_u(h)
	L = 0
	dH = dG
	cn = aM
ae:
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(aL+L))))
	dI = eZ*D + dH
	*(*uint32)(unsafe.Add(a, uint32(aK+L))) = uint32(dI)
	aN = L + 4
	bA = int64(uint64(dI) >> 32)
	aO = cn - 1
	if aO != 0 {
		L = aN
		dH = bA
		cn = aO
		goto ae
	}
	if uint32(aM) < 4 {
		bB = bA
		goto g
	}
	co = 0
	N = co
	cp = co
	dJ = bA
af:
	O = N + (aK + aN)
	P = N + (aL + aN)
	e0 = int64(*(*uint32)(unsafe.Add(a, uint32(P))))
	dK = e0*D + dJ
	*(*uint32)(unsafe.Add(a, uint32(O))) = uint32(dK)
	aP = 4
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(P+aP))))
	as = 32
	dL = e1*D + int64(uint64(dK)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(O+aP))) = uint32(dL)
	cq = 8
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(P+cq))))
	dM = e2*D + int64(uint64(dL)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(O+cq))) = uint32(dM)
	cr = 12
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(P+cr))))
	dN = e3*D + int64(uint64(dM)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(O+cr))) = uint32(dN)
	dO = int64(uint64(dN) >> (uint(as) % 64))
	cs = cp + aP
	if aO != cs {
		N = N + 16
		cp = cs
		dJ = dO
		goto af
	}
	bB = dO
g:
	ct = base.I32_wrap_i64(bB)
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(aQ+b<<2))) = ct
	e = aI - 4
	aR = 0
	if w <= aR {
		goto ah
	}
	if 4 <= uint32(w) {
		goto ai
	}
	S = e
	T = e
	U = aQ
	y = w
	V = aR
aj:
	if y&1 != 0 {
		goto ak
	}
	cL = S
	cM = T
	cN = U
	a1 = V
	cO = y
al:
	if y == 1 {
		a5 = a1
		goto h
	}
	W = cL
	X = cM
	Y = cN
	a2 = a1
	cP = cO
am:
	cQ = *(*int32)(unsafe.Add(a, uint32(X)))
	cR = cQ - a2
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cR - cS
	a3 = 4
	cT = *(*int32)(unsafe.Add(a, uint32(X+a3)))
	cU = base.B2i32(uint32(cR) < uint32(cS)) + base.B2i32(uint32(cQ) < uint32(a2))
	cV = cT - cU
	cW = *(*int32)(unsafe.Add(a, uint32(Y+a3)))
	*(*int32)(unsafe.Add(a, uint32(W+a3))) = cV - cW
	cX = base.B2i32(uint32(cV) < uint32(cW)) + base.B2i32(uint32(cT) < uint32(cU))
	a4 = 8
	cY = cP - 2
	if cY != 0 {
		W = W + a4
		X = X + a4
		Y = Y + a4
		a2 = cX
		cP = cY
		goto am
	}
	a5 = cX
h:
	a6 = a5
an:
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if b <= 0 {
		goto i
	}
	aa = 0
	z = aa - a6
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(uint32(b) < uint32(b7)) == aa {
		goto ao
	}
	c3 = aa
ap:
	c4 = c3 << 2
	a9 = cZ + c4
	c5 = b9
	ba = c4 + Z
aq:
	eD = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = eD & z
	c6 = 4
	c7 = c5 - 1
	if c7 != 0 {
		a9 = a9 + c6
		c5 = c7
		ba = ba + c6
		goto aq
	}
i:
	dP = 0
	c8 = 0
	if b <= c8 {
		goto ar
	}
	if 4 <= uint32(b) {
		goto as
	}
	be = e
	bf = e
	bg = Z
	bh = b
	dV = dP
at:
	dW = dV
	B = c8
	dd = bh
au:
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(bg+B))))
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(bf+B))))
	dX = fc + (dW + fd)
	*(*uint32)(unsafe.Add(a, uint32(be+B))) = uint32(dX)
	bD = int64(uint64(dX) >> 32)
	af = B + 4
	bi = dd - 1
	if bi != 0 {
		dW = bD
		B = af
		dd = bi
		goto au
	}
	if uint32(bh) < 4 {
		bE = bD
		goto j
	}
	de = 0
	df = de
	dY = bD
	C = de
av:
	ag = C + (be + af)
	ah = C + (bg + af)
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	ai = C + (bf + af)
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	dZ = fe + (dY + ff)
	*(*uint32)(unsafe.Add(a, uint32(ag))) = uint32(dZ)
	aj = 4
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(ah+aj))))
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(ai+aj))))
	au = 32
	d0 = fg + (fh + int64(uint64(dZ)>>(uint(au)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ag+aj))) = uint32(d0)
	bj = 8
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(ah+bj))))
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(ai+bj))))
	d1 = fi + (fj + int64(uint64(d0)>>(uint(au)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ag+bj))) = uint32(d1)
	bk = 12
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(ah+bk))))
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(ai+bk))))
	d2 = fk + (fl + int64(uint64(d1)>>(uint(au)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ag+bk))) = uint32(d2)
	d3 = int64(uint64(d2) >> (uint(au) % 64))
	dg = df + aj
	if bi != dg {
		df = dg
		dY = d3
		C = C + 16
		goto av
	}
	bE = d3
j:
	dh = base.I32_wrap_i64(bE)
aw:
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dh + eE
	di = cb - 4
	*(*int32)(unsafe.Add(a, uint32(di))) = h - a6
	dj = ca + 1
	if dj != v {
		aI = e
		f = cc
		ca = dj
		cb = di
		goto X
	}
	goto P
Y:
	by = 0
	goto Z
ab:
	ct = 0
	goto ag
ac:
	aq = base.I64_extend_i32_u(h)
	i = cf
	j = cg
	ch = b
	dB = dA
ax:
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	dC = eV*aq + dB
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(dC)
	J = 4
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(j+J))))
	ar = 32
	dD = eW*aq + int64(uint64(dC)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(i+J))) = uint32(dD)
	ci = 8
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(j+ci))))
	dE = eX*aq + int64(uint64(dD)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(i+ci))) = uint32(dE)
	cj = 12
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(j+cj))))
	dF = eY*aq + int64(uint64(dE)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(i+cj))) = uint32(dF)
	bz = int64(uint64(dF) >> (uint(ar) % 64))
	ck = 16
	cl = i + ck
	cm = j + ck
	K = ch - J
	if uint32(J) <= uint32(K) {
		i = cl
		j = cm
		ch = K
		dB = bz
		goto ax
	}
	if K == 0 {
		bB = bz
		goto g
	}
	aK = cl
	aL = cm
	aM = K
	dG = bz
	goto ad
ah:
	a6 = 0
	goto an
ai:
	k = e
	l = e
	n = aQ
	cu = w
	aS = aR
ay:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	cw = cv - aS
	cx = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cw - cx
	if uint32(cv) < uint32(aS) {
		goto az
	}
	cy = 0
aA:
	Q = 4
	cz = *(*int32)(unsafe.Add(a, uint32(l+Q)))
	aT = cy - base.B2i32(uint32(cw) < uint32(cx)) + cz
	cA = *(*int32)(unsafe.Add(a, uint32(n+Q)))
	*(*int32)(unsafe.Add(a, uint32(k+4))) = aT - cA
	aU = 8
	cB = *(*int32)(unsafe.Add(a, uint32(l+aU)))
	aV = cB - base.B2i32(uint32(aT) < uint32(cA)) - base.B2i32(uint32(cz) < uint32(aT))
	cC = *(*int32)(unsafe.Add(a, uint32(n+aU)))
	*(*int32)(unsafe.Add(a, uint32(k+aU))) = aV - cC
	aW = 12
	cD = *(*int32)(unsafe.Add(a, uint32(l+aW)))
	aX = cD - base.B2i32(uint32(aV) < uint32(cC)) - base.B2i32(uint32(cB) < uint32(aV))
	cE = *(*int32)(unsafe.Add(a, uint32(n+aW)))
	*(*int32)(unsafe.Add(a, uint32(k+aW))) = aX - cE
	aY = base.B2i32(uint32(aX) < uint32(cE)) + base.B2i32(uint32(cD) < uint32(aX))
	aZ = 16
	cF = k + aZ
	cG = n + aZ
	cH = l + aZ
	R = cu - Q
	if uint32(Q) <= uint32(R) {
		k = cF
		l = cH
		n = cG
		cu = R
		aS = aY
		goto ay
	}
	if R == 0 {
		a5 = aY
		goto h
	}
	S = cF
	T = cH
	U = cG
	y = R
	V = aY
	goto aj
az:
	cy = -1
	goto aA
ak:
	cI = *(*int32)(unsafe.Add(a, uint32(T)))
	cJ = cI - V
	cK = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(S))) = cJ - cK
	a0 = 4
	cL = S + a0
	cM = T + a0
	cN = U + a0
	a1 = base.B2i32(uint32(cJ) < uint32(cK)) + base.B2i32(uint32(cI) < uint32(V))
	cO = y - 1
	goto al
ao:
	ab = 0
	c0 = aa
aB:
	ac = ab + Z
	ad = ab + cZ
	ez = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ez & z
	a7 = 4
	eA = *(*int32)(unsafe.Add(a, uint32(ad+a7)))
	*(*int32)(unsafe.Add(a, uint32(ac+a7))) = eA & z
	c1 = 8
	eB = *(*int32)(unsafe.Add(a, uint32(ad+c1)))
	*(*int32)(unsafe.Add(a, uint32(ac+c1))) = eB & z
	c2 = 12
	eC = *(*int32)(unsafe.Add(a, uint32(ad+c2)))
	*(*int32)(unsafe.Add(a, uint32(ac+c2))) = eC & z
	a8 = c0 + a7
	if b&2147483644 != a8 {
		ab = ab + 16
		c0 = a8
		goto aB
	}
	if b9 == 0 {
		goto i
	}
	c3 = a8
	goto ap
ar:
	dh = 0
	goto aw
as:
	o = e
	p = e
	q = Z
	c9 = b
	dQ = dP
aC:
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	dR = e4 + (dQ + e5)
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(dR)
	A = 4
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(q+A))))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(p+A))))
	at = 32
	dS = e6 + e7 + int64(uint64(dR)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(o+A))) = uint32(dS)
	bb = 8
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(q+bb))))
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(p+bb))))
	dT = e8 + e9 + int64(uint64(dS)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(o+bb))) = uint32(dT)
	bc = 12
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(q+bc))))
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(p+bc))))
	dU = fa + fb + int64(uint64(dT)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(o+bc))) = uint32(dU)
	bC = int64(uint64(dU) >> (uint(at) % 64))
	bd = 16
	da = o + bd
	db = q + bd
	dc = p + bd
	ae = c9 - A
	if uint32(A) <= uint32(ae) {
		o = da
		p = dc
		q = db
		c9 = ae
		dQ = bC
		goto aC
	}
	if ae == 0 {
		bE = bC
		goto j
	}
	be = da
	bf = dc
	bg = db
	bh = ae
	dV = bC
	goto at
Q:
	dl = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if dl != 0 {
		goto aD
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	dm = eH - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = dm
	bm = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	eI = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(eI+dm<<2)))
	if uint32(bm) <= uint32(ak) {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	al = bm - ak
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = dn - al
	bn = 1
	bo = (dn - bn) & 15
	if al&bn == 0 {
		bp = al
		bq = bo
		goto l
	}
	do = 1
	dp = al - do
	if bo != 0 {
		bp = dp
		bq = bo - do
		goto l
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eK
	bp = dp
	bq = 15
l:
	if bm == ak+bn {
		goto k
	}
	br = bq
	dq = bp
aE:
	if br == 0 {
		goto aF
	}
	bs = br - 1
aG:
	if bs != 0 {
		goto aH
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eO
	dr = 15
aI:
	ds = dq - 2
	if ds != 0 {
		br = dr
		dq = ds
		goto aE
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = ak
	goto f
aD:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = dl - 1
	goto f
aF:
	eL = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eM
	bs = 15
	goto aG
aH:
	dr = bs - 1
	goto aI
R:
	return 0
S:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < am {
		goto aJ
	}
	du = am
aK:
	if du == 0 {
		goto aL
	}
aM:
	goto T
aJ:
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = am
	bt = eP + am<<2 - 4
aN:
	eQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if eQ != 0 {
		bu = an
		goto aO
	}
	dt = 1
	if dt < an {
		an = an - dt
		bt = bt - 4
		goto aN
	}
	bu = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bu
	du = bu
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto aM
U:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < ao {
		goto aP
	}
	dw = ao
aQ:
	if dw == 0 {
		goto aR
	}
aS:
	goto V
aP:
	eR = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = ao
	bv = eR + ao<<2 - 4
aT:
	eS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if eS != 0 {
		bw = ap
		goto aU
	}
	dv = 1
	if dv < ap {
		ap = ap - dv
		bv = bv - 4
		goto aT
	}
	bw = 0
aU:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bw
	dw = bw
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto aS
}
func Fn17427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, ao, ap, D, E, aq, k, q, ar, as, at, au, h, F, G, av int32
	var aw, ax, ay, H, v, az, l, i, aA, aB, aC, aD, I, J, aE, aF int32
	var aG, aH, K, w, aI, aJ, aK, aL, L, N, O, P, Q, aM, aN, aO int32
	var aP, R, r, aQ, S, n, T, aR, aS, aT, aU, U, V, e, x, aV int32
	var aW, aX, aY, W, X, Y, Z, aa, aZ, a0, a1, a2, ab, y, j, b int32
	var c, a3, a4, a5, a6, ac, ad, z, a7, a8, a9, ba, s, A, B, bb int32
	var bc, bd, be, ae, t, af, o, ag, ah, bf, ai, bg, bh, aj, bi, bj int32
	var bk, C, u, bl, bm, bn, bo, bp, bq, br, p, bs, bt, bu, bv, ak int32
	var bw, bx, al, by, bz, f, bA, bB, am, g, bC int32
	var bD, bE, bF, an, bG, bH, bI, bJ, bK int64
	d = 0
	ao = m.G0
	m.G0 = ao - 32
	ap = m.G0
	if ap < d {
		goto h
	}
	if uint32(l5) < 16 {
		g = d
		goto b
	}
	if uint32(l3) < uint32(l5) {
		g = d
		goto b
	}
	if l1 != 0 {
		goto i
	}
	am = l5
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	g = 1
b:
	bC = m.G0
	m.G0 = bC + 32
	return g
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if D&16 != 0 {
		g = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if D&2 != 0 {
		goto k
	}
	switch E {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		g = d
		goto b
	}
c:
	if f == 0 {
		g = d
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	bB = bA | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(bB)
	am = f
	goto j
k:
	switch E {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
	default:
		g = d
		goto b
	}
	aQ = m.G0
	S = 16
	n = aQ - S
	m.G0 = n
	if l5 == S {
		goto q
	}
	V = l5 & 15
	if V != 0 {
		goto r
	}
	e = 16
s:
	x = l5 - e
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, x)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		y = 0
		goto f
	}
	W = 16 - e
	if W != 0 {
		goto t
	}
u:
	X = 0
	Y = base.B2i32(e == X)
	if Y == X {
		goto v
	}
w:
	Z = l1 + x
	aa = Z - 16
	if Y == 0 {
		goto x
	}
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, aa, n, 16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto z
	}
	ab = 0
A:
	y = ab
f:
	m.G0 = n + 16
	f = y
	goto c
p:
	az = m.G0
	l = az - 16
	m.G0 = l
	i = l5 & 15
	if i == 0 {
		goto B
	}
	if l5 == 16 {
		goto C
	}
	w = l5 & -16
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, w)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		r = 0
		goto e
	}
	L = 16 - i
	if L != 0 {
		goto D
	}
E:
	N = 0
	O = base.B2i32(i == N)
	if O == N {
		goto F
	}
G:
	P = l1 + w
	Q = P - 16
	if O == 0 {
		goto H
	}
I:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, Q, l, 16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto J
	}
	R = 0
K:
	r = R
e:
	m.G0 = l + 16
	f = r
	goto c
o:
	aq = m.G0
	k = aq - 16
	m.G0 = k
	q = l5 & -16
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	at = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto L
	}
	h = l5 & 15
	if h == 0 {
		v = q
		goto g
	}
	F = 16 - h
	if F != 0 {
		goto M
	}
N:
	if h != 0 {
		goto O
	}
P:
	G = 16
	av = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1+q+h-G, k, G)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto Q
	}
	H = 0
R:
	v = H
g:
	m.G0 = k + 16
	f = v
	goto c
a:
	return 0
L:
	v = 0
	goto g
M:
	base.MemoryFill(m, h+k, int32(0), F)
	goto N
O:
	base.MemoryCopy(m, k, l4+q, h)
	goto P
Q:
	H = l5
	goto R
B:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto S
	}
	I = 0
T:
	r = I
	goto e
S:
	I = l5
	goto T
C:
	J = 16
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, J)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto U
	}
	K = 0
V:
	r = K
	goto e
U:
	K = J
	goto V
D:
	base.MemoryFill(m, i+l, int32(0), L)
	goto E
F:
	base.MemoryCopy(m, l, l4+w, i)
	goto G
H:
	base.MemoryCopy(m, P, Q, i)
	goto I
J:
	R = l5
	goto K
q:
	T = 16
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, T)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto W
	}
	U = 0
X:
	y = U
	goto f
W:
	U = T
	goto X
r:
	e = V
	goto s
t:
	base.MemoryFill(m, e+n, int32(0), W)
	goto u
v:
	base.MemoryCopy(m, n, l4+x, e)
	goto w
x:
	base.MemoryCopy(m, Z, aa, e)
	goto y
z:
	ab = l5
	goto A
n:
	by = Fn17428(m, l0, l4, l1, l5)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	f = by
	goto c
m:
	if l5&15 == 0 {
		goto Y
	}
	bw = Fn17428(m, l0, l4, l1, l5)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	al = bw
Z:
	f = al
	goto c
l:
	j = m.G0
	b = j + -64
	m.G0 = b
	c = l5 & 15
	if c == 0 {
		goto aa
	}
	ad = c | 16
	if ad != l5 {
		goto ab
	}
	s = l1
	A = l4
ac:
	B = A + c
	bD = *(*int64)(unsafe.Add(a, uint32(B)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(B)))
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = an
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, B, 16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto ad
	}
	if c != 0 {
		goto ae
	}
af:
	ae = 16 - c
	if ae != 0 {
		goto ag
	}
ah:
	t = l0 + 32
	af = 0
	if c != 1 {
		goto ai
	}
	u = af
aj:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b+u))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(j+-32+u))))
	bn = bl ^ bm
	*(*uint8)(unsafe.Add(a, uint32(s+16+u))) = uint8(bn)
ak:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(t))) = bI
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, s, j+-32, 16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		goto al
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = bK
	p = l5
d:
	m.G0 = b - -64
	f = p
	goto c
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto am
	}
	ac = 0
an:
	p = ac
	goto d
am:
	ac = l5
	goto an
ab:
	z = l5 - ad
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, z)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		s = l1 + z
		A = l4 + z
		goto ac
	}
	p = 0
	goto d
ad:
	p = 0
	goto d
ae:
	base.MemoryCopy(m, j+-32, A, c)
	goto af
ag:
	base.MemoryCopy(m, j+-32+c, b+c, ae)
	goto ah
ai:
	o = af
ao:
	ag = s + o
	ah = b + o
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = j + -32 + o
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bh = bf ^ bg
	*(*uint8)(unsafe.Add(a, uint32(ag+16))) = uint8(bh)
	aj = 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ah+aj))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aj))))
	bk = bi ^ bj
	*(*uint8)(unsafe.Add(a, uint32(ag+17))) = uint8(bk)
	C = o + 2
	if l5&14 != C {
		o = C
		goto ao
	}
	if l5&1 == 0 {
		goto ak
	}
	u = C
	goto aj
al:
	p = 0
	goto d
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto ap
	}
	ak = 0
aq:
	al = ak
	goto Z
ap:
	ak = l5
	goto aq
}
func Fn17531(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, ap, W, ah, ai, b, q, d, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, aq, ar, as, at, aj int32
	var au, ak, av, aw, ax, ay, az, aA, aB, V, aC, aD, aE, K, L, N int32
	var O, P, Q, R, S, T, U, e, f, g, h, i, j, k, l, n int32
	var o, al, am, aF, aG, aH, aI, X, aJ, aK, aL, aM, aN, Y, aO, an int32
	var aP, aQ, aR, aS, Z, aT, aU, aV, aW, aX, aa, aY, aZ, a0, a1, a2 int32
	var ab, a3, a4, a5, a6, a7, ac, a8, a9, ba, bb, bc, ad, bd, be, bf int32
	var bg, bh, ae, bi, bj, bk, bl, bm, af, bn, ao, bo, bp, bq, br, ag int32
	var bs, p int32
	c = 0
	ap = m.G0
	W = ap - 16
	m.G0 = W
	ah = 1
	if l0 == c {
		p = ah
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai == 0 {
		p = ah
		goto b
	}
	b = l0
	q = 0
	d = ai
	r = c
	s = c
	t = c
	u = c
	v = c
	w = c
	x = c
	y = c
	z = c
	A = c
	B = c
	C = c
	D = c
	E = c
	F = c
	G = c
	H = c
	I = c
	J = c
o:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aq - 97 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
		K = q
		L = r
		N = s
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		e = A
		f = B
		g = C
		h = D
		i = E
		j = F
		k = G
		l = H
		n = I
		o = J
	case 4:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	case 10:
		goto v
	case 12:
		goto w
	case 19:
		goto x
	}
c:
	al = b + 20
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != 0 {
		b = al
		q = K
		d = am
		r = L
		s = N
		t = O
		u = P
		v = Q
		w = R
		x = S
		y = T
		z = U
		A = e
		B = f
		C = g
		D = h
		E = i
		F = j
		G = k
		H = l
		I = n
		J = o
		goto o
	}
	if n == 0 {
		goto f
	}
	aF = Fn15914(m, n, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn14960(m, 8979176, 50, 8531064)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	X = 0
	Fn14961(m, 57, 104, X, X)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	p = X
b:
	m.G0 = W + 16
	return p
d:
	Fn14959(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn14960(m, 8965235, V, 8614622)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	Fn14961(m, 57, 252, 8908320, W)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	p = 0
	goto b
y:
	if r == 0 {
		K = q
		L = b
		N = s
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		e = A
		f = B
		g = C
		h = D
		i = E
		j = F
		k = G
		l = H
		n = I
		o = b
		goto c
	}
	V = 164
	goto d
e:
	K = q
	L = r
	N = s
	O = t
	P = u
	Q = v
	R = w
	S = x
	T = y
	U = z
	e = A
	f = B
	g = C
	h = D
	i = E
	j = F
	k = G
	l = H
	n = I
	o = J
	goto c
x:
	aB = Fn27948(m, 8726316, d+1)
	a = m.M
	if aB == 0 {
		goto y
	}
	goto e
w:
	aA = Fn27948(m, 8867296, d+1)
	a = m.M
	if aA != 0 {
		goto e
	}
	if s == 0 {
		K = q
		L = r
		N = b
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		e = A
		f = B
		g = C
		h = D
		i = E
		j = F
		k = G
		l = H
		n = b
		o = J
		goto c
	}
	V = 153
	goto d
v:
	az = Fn27948(m, 8685434, d+1)
	a = m.M
	if az != 0 {
		goto e
	}
	if t == 0 {
		K = q
		L = r
		N = s
		O = b
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		e = A
		f = B
		g = C
		h = D
		i = E
		j = F
		k = G
		l = b
		n = I
		o = J
		goto c
	}
	V = 142
	goto d
u:
	ay = Fn27948(m, 8685448, d+1)
	a = m.M
	if ay != 0 {
		goto e
	}
	if u == 0 {
		K = q
		L = r
		N = s
		O = t
		P = b
		Q = v
		R = w
		S = x
		T = y
		U = z
		e = A
		f = B
		g = C
		h = D
		i = E
		j = F
		k = b
		l = H
		n = I
		o = J
		goto c
	}
	V = 131
	goto d
t:
	ax = Fn27948(m, 8406204, d+1)
	a = m.M
	if ax != 0 {
		goto e
	}
	if v == 0 {
		K = q
		L = r
		N = s
		O = t
		P = u
		Q = b
		R = w
		S = x
		T = y
		U = z
		e = A
		f = B
		g = C
		h = D
		i = E
		j = b
		k = G
		l = H
		n = I
		o = J
		goto c
	}
	V = 120
	goto d
s:
	aw = Fn27948(m, 8972128, d+1)
	a = m.M
	if aw != 0 {
		goto e
	}
	if w == 0 {
		K = q
		L = r
		N = s
		O = t
		P = u
		Q = v
		R = b
		S = x
		T = y
		U = z
		e = A
		f = B
		g = C
		h = D
		i = b
		j = F
		k = G
		l = H
		n = I
		o = J
		goto c
	}
	V = 109
	goto d
r:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch at - 116 {
	case 0:
		goto z
	case 1:
		goto A
	default:
		K = q
		L = r
		N = s
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		e = A
		f = B
		g = C
		h = D
		i = E
		j = F
		k = G
		l = H
		n = I
		o = J
		goto c
	}
q:
	as = Fn27948(m, 8772156, d+1)
	a = m.M
	if as != 0 {
		goto e
	}
	if z == 0 {
		K = q
		L = r
		N = s
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = b
		e = A
		f = b
		g = C
		h = D
		i = E
		j = F
		k = G
		l = H
		n = I
		o = J
		goto c
	}
	V = 71
	goto d
p:
	ar = Fn27948(m, 8948363, d+1)
	a = m.M
	if ar != 0 {
		goto e
	}
	if q == 0 {
		K = b
		L = r
		N = s
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		e = b
		f = B
		g = C
		h = D
		i = E
		j = F
		k = G
		l = H
		n = I
		o = J
		goto c
	}
	V = 60
	goto d
A:
	av = Fn27948(m, 8426820, d+2)
	a = m.M
	if av != 0 {
		goto e
	}
	if x == 0 {
		K = q
		L = r
		N = s
		O = t
		P = u
		Q = v
		R = w
		S = b
		T = y
		U = z
		e = A
		f = B
		g = C
		h = b
		i = E
		j = F
		k = G
		l = H
		n = I
		o = J
		goto c
	}
	V = 97
	goto d
z:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aj != 115 {
		goto B
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ak = au
C:
	if ak != 0 {
		goto e
	}
	if y == 0 {
		K = q
		L = r
		N = s
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = b
		U = z
		e = A
		f = B
		g = b
		h = D
		i = E
		j = F
		k = G
		l = H
		n = I
		o = J
		goto c
	}
	V = 86
	goto d
B:
	ak = 115 - aj
	goto C
a:
	return 0
f:
	if e == 0 {
		goto g
	}
	aK = Fn15909(m, e, base.I32_wrap_i64(l2)&1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8979176, 55, 8531064)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Y = 0
	Fn14961(m, 57, 104, Y, Y)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	p = Y
	goto b
g:
	if h == 0 {
		goto h
	}
	an = 1
	aP = Fn15909(m, h, int32(uint32(base.I32_wrap_i64(l2))>>(uint(an)%32))&an)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn14960(m, 8979176, 60, 8531064)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Z = 0
	Fn14961(m, 57, 104, Z, Z)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	p = Z
	goto b
h:
	if g == 0 {
		goto i
	}
	aU = Fn15909(m, g, int32(uint32(base.I32_wrap_i64(l2))>>2)&1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn14960(m, 8979176, 65, 8531064)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aa = 0
	Fn14961(m, 57, 104, aa, aa)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	p = aa
	goto b
i:
	if o == 0 {
		goto j
	}
	aZ = Fn15909(m, o, int32(uint32(base.I32_wrap_i64(l2))>>3)&1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn14960(m, 8979176, 70, 8531064)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ab = 0
	Fn14961(m, 57, 104, ab, ab)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	p = ab
	goto b
j:
	if j == 0 {
		goto k
	}
	a4 = Fn15909(m, j, int32(uint32(base.I32_wrap_i64(l2))>>4)&1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto k
	}
	Fn14959(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn14960(m, 8979176, 75, 8531064)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ac = 0
	Fn14961(m, 57, 104, ac, ac)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	p = ac
	goto b
k:
	if i == 0 {
		goto l
	}
	a9 = Fn15909(m, i, int32(uint32(base.I32_wrap_i64(l2))>>28)&1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto l
	}
	Fn14959(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn14960(m, 8979176, 80, 8531064)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ad = 0
	Fn14961(m, 57, 104, ad, ad)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	p = ad
	goto b
l:
	if l == 0 {
		goto m
	}
	be = Fn15914(m, l, int32(uint32(l3)>>3))
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto m
	}
	Fn14959(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn14960(m, 8979176, 84, 8531064)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ae = 0
	Fn14961(m, 57, 104, ae, ae)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	p = ae
	goto b
m:
	if f == 0 {
		goto n
	}
	bj = Fn15914(m, f, int32(uint32(l4)>>3))
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		goto n
	}
	Fn14959(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn14960(m, 8979176, 88, 8531064)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	af = 0
	Fn14961(m, 57, 104, af, af)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	p = af
	goto b
n:
	ao = 1
	if k == 0 {
		p = ao
		goto b
	}
	bo = Fn15914(m, k, int32(uint32(l5)>>3))
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		p = ao
		goto b
	}
	Fn14959(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn14960(m, 8979176, 92, 8531064)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ag = 0
	Fn14961(m, 57, 104, ag, ag)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	p = ag
	goto b
}
func Fn17555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, al, J, X, Y, d, n, b, o, p, q, r, u, s, t, v int32
	var w, x, y, z, A, am, an, Z, aa, ab, ao, K, ap, aq, ar, ac int32
	var ad, ae, as, L, at, au, I, av, aw, ax, B, C, D, E, F, f int32
	var G, H, g, h, i, j, k, l, af, ag, ay, az, aA, aB, aC, N int32
	var aD, aE, aF, aG, aH, aI, O, aJ, ah, aK, aL, aM, P, aN, aO, aP int32
	var aQ, aR, Q, aS, ai, aT, aU, aV, R, aW, aX, aY, aZ, a0, S, a1 int32
	var a2, a3, a4, a5, a6, T, a7, a8, a9, ba, bb, bc, U, bd, aj, be int32
	var ak, bf, bg, V, bh, bi, bj, bk, W, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, c int32
	e = 0
	al = m.G0
	J = al - 16
	m.G0 = J
	if l0 == e {
		c = e
		goto b
	}
	X = 1
	if l1 == 0 {
		c = X
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Y == 0 {
		c = X
		goto b
	}
	d = l1
	n = 0
	b = Y
	o = e
	p = e
	q = e
	r = e
	u = e
	s = e
	t = e
	v = e
	w = e
	x = e
	y = e
	z = e
	A = e
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch am - 105 {
	case 0:
		goto o
	default:
		B = n
		C = o
		D = p
		E = q
		F = r
		f = u
		G = s
		H = t
		g = v
		h = w
		i = x
		j = y
		k = z
		l = A
	case 2:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	}
c:
	af = d + 20
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag != 0 {
		d = af
		n = B
		b = ag
		o = C
		p = D
		q = E
		r = F
		u = f
		s = G
		t = H
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		goto n
	}
	if i == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = Fn15914(m, i, 15-ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14960(m, 8980499, 163, 8530358)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 57, 104, N, N)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = N
b:
	m.G0 = J + 16
	return c
d:
	B = n
	C = o
	D = p
	E = q
	F = r
	f = u
	G = s
	H = t
	g = v
	h = w
	i = x
	j = y
	k = z
	l = A
	goto c
e:
	Fn14959(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn14960(m, 8965511, I, 8612985)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b
	Fn14961(m, 57, 252, 8908320, J)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = 0
	goto b
r:
	au = Fn27948(m, 8426829, b+1)
	a = m.M
	if au != 0 {
		goto d
	}
	if n == 0 {
		B = d
		C = o
		D = p
		E = q
		F = r
		f = u
		G = s
		H = t
		g = v
		h = d
		i = x
		j = y
		k = z
		l = A
		goto c
	}
	I = 247
	goto e
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch aq - 97 {
	case 0:
		goto s
	default:
		B = n
		C = o
		D = p
		E = q
		F = r
		f = u
		G = s
		H = t
		g = v
		h = w
		i = x
		j = y
		k = z
		l = A
		goto c
	case 11:
		goto t
	}
p:
	ap = Fn27948(m, 8685434, b+1)
	a = m.M
	if ap != 0 {
		goto d
	}
	if q == 0 {
		B = n
		C = o
		D = p
		E = d
		F = r
		f = u
		G = s
		H = t
		g = v
		h = w
		i = x
		j = d
		k = z
		l = A
		goto c
	}
	I = 191
	goto e
o:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if an != 118 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Z != 0 {
		goto u
	}
	if r == 0 {
		B = n
		C = o
		D = p
		E = q
		F = d
		f = u
		G = s
		H = t
		g = d
		h = w
		i = x
		j = y
		k = z
		l = A
		goto c
	}
	I = 179
	goto e
u:
	if Z != 108 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aa != 101 {
		goto v
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ab != 110 {
		goto w
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	K = ao
g:
	if K != 0 {
		goto d
	}
	if t == 0 {
		B = n
		C = o
		D = p
		E = q
		F = r
		f = u
		G = s
		H = d
		g = v
		h = w
		i = d
		j = y
		k = z
		l = A
		goto c
	}
	I = 170
	goto e
v:
	K = 101 - aa
	goto g
w:
	K = 110 - ab
	goto g
t:
	at = Fn27948(m, 8936585, b+2)
	a = m.M
	if at != 0 {
		goto d
	}
	if o == 0 {
		B = n
		C = d
		D = p
		E = q
		F = r
		f = u
		G = s
		H = t
		g = v
		h = w
		i = x
		j = y
		k = z
		l = d
		goto c
	}
	I = 235
	goto e
s:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ar != 103 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ac != 0 {
		goto x
	}
	if p == 0 {
		B = n
		C = o
		D = d
		E = q
		F = r
		f = d
		G = s
		H = t
		g = v
		h = w
		i = x
		j = y
		k = z
		l = A
		goto c
	}
	I = 223
	goto e
x:
	if ac != 108 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ad != 101 {
		goto y
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ae != 110 {
		goto z
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	L = as
h:
	if L != 0 {
		goto d
	}
	if s == 0 {
		B = n
		C = o
		D = p
		E = q
		F = r
		f = u
		G = d
		H = t
		g = v
		h = w
		i = x
		j = y
		k = d
		l = A
		goto c
	}
	I = 214
	goto e
y:
	L = 101 - ad
	goto h
z:
	L = 110 - ae
	goto h
a:
	return 0
f:
	if k == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = Fn15914(m, k, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn14960(m, 8980499, 168, 8530358)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	O = 0
	Fn14961(m, 57, 104, O, O)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = O
	goto b
i:
	if g == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ah) < uint32(15-aK) {
		goto A
	}
	aO = Fn15944(m, g, l0+24, ah)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn14960(m, 8980499, 178, 8530358)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Q = 0
	Fn14961(m, 57, 104, Q, Q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	c = Q
	goto b
j:
	if h == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ai) < uint32(15-aT) {
		goto B
	}
	aX = Fn15944(m, h, l0+24, ai)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto k
	}
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8980499, 189, 8530358)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	S = 0
	Fn14961(m, 57, 104, S, S)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c = S
	goto b
A:
	Fn14959(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn14960(m, 8980499, 174, 8530358)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	P = 0
	Fn14961(m, 57, 109, P, P)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = P
	goto b
k:
	if j == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = Fn15914(m, j, a2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto l
	}
	Fn14959(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn14960(m, 8980499, 195, 8530358)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	T = 0
	Fn14961(m, 57, 104, T, T)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	c = T
	goto b
B:
	Fn14959(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn14960(m, 8980499, 185, 8530358)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	R = 0
	Fn14961(m, 57, 109, R, R)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = R
	goto b
l:
	if l == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a9 = Fn15914(m, l, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto m
	}
	Fn14959(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn14960(m, 8980499, 200, 8530358)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	U = 0
	Fn14961(m, 57, 104, U, U)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	c = U
	goto b
m:
	aj = 1
	if f == 0 {
		c = aj
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ak = 9
	if be&ak != ak {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bi != 5 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, l0, bm, bn)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		goto E
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bt = bs & 227
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bt)
	c = aj
	goto b
C:
	Fn14959(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn14960(m, 8980499, 206, 8530358)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	V = 0
	Fn14961(m, 57, 119, V, V)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c = V
	goto b
D:
	Fn14959(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn14960(m, 8980499, 210, 8530358)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	W = 0
	Fn14961(m, 57, 104, W, W)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	c = W
	goto b
E:
	c = 0
	goto b
}
func Fn18053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var kW, b, eQ, kX, g, kY, eR, kZ, k, U, V, W, k0, eS, k1, X int32
	var E, eT, eU, eV, Y, eW, eX, Z, aa, eY, eZ, ab, ac, e0, ad, ae int32
	var e1, af, ag, e2, e3, e4, e5, e6, e7, e8, e9, k2, ah, fa, fb, ai int32
	var fc, aj, ak, fd, al, am, fe, an, ao, ff, fg, ap, k3, i, k4, k5 int32
	var k6, fh, k7, l, aq, ar, as, k8, fi, k9, at, F, fj, fk, fl, au int32
	var fm, fn, av, aw, fo, fp, ax, ay, fq, az, aA, fr, aB, aC, fs, ft int32
	var fu, fv, fw, fx, fy, fz, la, aD, fA, fB, aE, fC, aF, aG, fD, aH int32
	var aI, fE, aJ, aK, fF, fG, aL, lb, fH, fI, lc, ld, fJ, fK, fL, le int32
	var lf, lg, n, aM, aN, aO, lh, fM, li, aP, G, fN, fO, fP, aQ, fQ int32
	var fR, aR, aS, fS, fT, aT, aU, fU, aV, aW, fV, aX, aY, fW, fX, fY int32
	var fZ, f0, f1, f2, f3, lj, aZ, f4, f5, a0, f6, a1, a2, f7, a3, a4 int32
	var f8, a5, a6, f9, ga, a7, lk, o, p, a8, a9, ba, ll, gb, lm, bb int32
	var H, gc, gd, ge, bc, gf, gg, bd, be, gh, gi, bf, bg, gj, bh, bi int32
	var gk, bj, bk, gl, gm, gn, gp, gq, gr, gs, gt, ln, bl, gu, gv, bm int32
	var gw, bn, bo, gx, bp, bq, gy, br, bs, gz, gA, bt, lo, q, bu, bv int32
	var bw, lp, gB, lq, bx, I, gC, gD, gE, by, gF, gG, bz, bA, gH, gI int32
	var bB, bC, gJ, bD, bE, gK, bF, bG, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var lr, bH, gT, gU, bI, gV, bJ, bK, gW, bL, bM, gX, bN, bO, gY, gZ int32
	var bP, ls, r, bQ, bR, bS, lt, g0, lu, bT, J, g1, g2, g3, bU, g4 int32
	var g5, bV, bW, g6, g7, bX, bY, g8, bZ, b0, g9, b1, b2, ha, hb, hc int32
	var hd, he, hf, hg, hh, lv, b3, hi, hj, b4, hk, b5, b6, hl, b7, b8 int32
	var hm, b9, ca, hn, ho, cb, lw, s, cc, cd, ce, lx, hp, ly, cf, K int32
	var hq, hr, hs, cg, ht, hu, ch, ci, hv, hw, cj, ck, hx, cl, cm, hy int32
	var cn, co, hz, hA, hB, hC, hD, hE, hF, hG, lz, cp, hH, hI, cq, hJ int32
	var cr, cs, hK, ct, cu, hL, cv, cw, hM, hN, cx, lA, lB, lC, hO, lD int32
	var L, lE, lF, cy, lG, t, hP, hQ, lH, lI, u, cz, cA, cB, lJ, hR int32
	var lK, cC, N, hS, hT, hU, cD, hV, hW, cE, cF, hX, hY, cG, cH, hZ int32
	var cI, cJ, h0, cK, cL, h1, h2, h3, h4, h5, h6, h7, h8, lL, cM, h9 int32
	var ia, cN, ib, cO, cP, ic, cQ, cR, id, cS, cT, ie, ig, d, v, cU int32
	var cV, cW, lM, ih, lN, cX, O, ii, ij, ik, cY, il, im, cZ, c0, in int32
	var io, c1, c2, ip, c3, c4, iq, c5, c6, ir, is, it, iu, iv, iw, ix int32
	var iy, lO, c7, iz, iA, c8, iB, c9, da, iC, db, dc, iD, dd, de, iE int32
	var iF, df, w, dg, dh, di, lP, iG, lQ, dj, P, iH, iI, iJ, dk, iK int32
	var iL, dl, dm, iM, iN, dn, do, iO, dp, dq, iP, dr, ds, iQ, iR, iS int32
	var iT, iU, iV, iW, iX, lR, dt, iY, iZ, du, i0, dv, dw, i1, dx, dy int32
	var i2, dz, dA, i3, i4, dB, x, dC, dD, dE, lS, i5, lT, dF, Q, i6 int32
	var i7, i8, dG, i9, ja, dH, dI, jb, jc, dJ, dK, jd, dL, dM, je, dN int32
	var dO, jf, jg, jh, ji, jj, jk, jl, jm, lU, dP, jn, jo, dQ, jp, dR int32
	var dS, jq, dT, dU, jr, dV, dW, js, jt, dX, ju, y, dY, dZ, d0, lV int32
	var jv, lW, d1, R, jw, jx, jy, d2, jz, jA, d3, d4, jB, jC, d5, d6 int32
	var jD, d7, d8, jE, d9, ea, jF, jG, jH, jI, jJ, jK, jL, jM, lX, eb int32
	var jN, jO, ec, jP, ed, ee, jQ, ef, eg, jR, eh, ei, jS, jT, ej, lY int32
	var lZ, jU, l3, jV, jW, jX, jY, jZ, ek, el, em, en, z, A, eo, ep int32
	var l4, h, l5, l6, j0, eq, f, l7, l8, l9, B, ma, mb, j1, j2, j3 int32
	var mc, md, me, mf, j4, mg, mh, j5, j6, mi, j7, j8, mj, mk, j9, ka int32
	var ml, mm, mn, mo, kb, c, kc, mp, mq, kd, ke, mr, ms, kf, kg, mt int32
	var mu, kh, ki, mv, mw, kj, kk, mx, my, kl, mz, er, mA, C, km, kn int32
	var mB, mC, D, es, et, eu, mD, ko, mE, ev, S, kp, kq, kr, ew, ks int32
	var kt, ex, ey, ku, kv, ez, eA, kw, eB, eC, kx, eD, eE, ky, kz, kA int32
	var kB, kC, kD, kE, kF, mF, eF, kG, kH, eG, kI, eH, eI, kJ, eJ, eK int32
	var kK, eL, eM, kL, kM, eN, mG, j, kN, mH, mI, kO, kP, mJ, mK, kQ int32
	var kR, mL, kS, kT, mM, kU, T, kV, mN, eO, mO, e int32
	var eP int64
	_, _, _, _, _, _, _, _, _, _, _, _ = mg, mi, mp, mr, mt, mv, mx, mz, mH, mJ, mL, mN
	kW = m.G0
	b = kW - 32
	m.G0 = b
	eQ = Fn15612(m, l1, 9132780)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if eQ != 0 {
		goto v
	}
	L = -1
	lE = Fn15612(m, l1, 9132865)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	if lE == 0 {
		e = L
		goto b
	}
	cy = Fn15605(m, l1)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	Fn15692(m, cy+8, b+28, b+24, b+20)
	a = m.M
	hP = b + 16
	hQ = b + 12
	if hP != 0 {
		goto w
	}
x:
	if hQ != 0 {
		goto y
	}
z:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cz = 0
	cA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cB = cA - 1
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if lJ&4 != 0 {
		goto A
	}
	if cA == 0 {
		goto B
	}
	lL = *(*int32)(unsafe.Add(a, uint32(u)))
	cM = *(*int32)(unsafe.Add(a, uint32(lL+cB<<2)))
	h9 = 0
	ia = 16
	cN = int32(uint32(cM) >> (uint(ia) % 32))
	if cN != 0 {
		goto C
	}
	ib = h9
D:
	if cN != 0 {
		goto E
	}
	cO = cM
F:
	cP = int32(uint32(cO) >> 8)
	if cP != 0 {
		goto G
	}
	ic = 0
H:
	if cP != 0 {
		goto I
	}
	cQ = cO
J:
	cR = int32(uint32(cQ) >> 4)
	if cR != 0 {
		goto K
	}
	id = 0
L:
	if cR != 0 {
		goto M
	}
	cS = cQ
N:
	cT = int32(uint32(cS) >> 2)
	if cT != 0 {
		goto O
	}
	ie = 0
P:
	if cT != 0 {
		goto Q
	}
	ig = cS
R:
	d = cB<<5 | base.B2i32(cM != h9) | ib | ic | id | ie + base.B2i32(1 < uint32(ig))
f:
	if d&7 != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cU = 0
	cV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cW = cV - 1
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if lM&4 != 0 {
		goto S
	}
	if cV == 0 {
		goto T
	}
	lO = *(*int32)(unsafe.Add(a, uint32(v)))
	c7 = *(*int32)(unsafe.Add(a, uint32(lO+cW<<2)))
	iz = 0
	iA = 16
	c8 = int32(uint32(c7) >> (uint(iA) % 32))
	if c8 != 0 {
		goto U
	}
	iB = iz
V:
	if c8 != 0 {
		goto W
	}
	c9 = c7
X:
	da = int32(uint32(c9) >> 8)
	if da != 0 {
		goto Y
	}
	iC = 0
Z:
	if da != 0 {
		goto aa
	}
	db = c9
ab:
	dc = int32(uint32(db) >> 4)
	if dc != 0 {
		goto ac
	}
	iD = 0
ad:
	if dc != 0 {
		goto ae
	}
	dd = db
af:
	de = int32(uint32(dd) >> 2)
	if de != 0 {
		goto ag
	}
	iE = 0
ah:
	if de != 0 {
		goto ai
	}
	iF = dd
aj:
	df = cW<<5 | base.B2i32(c7 != iz) | iB | iC | iD | iE + base.B2i32(1 < uint32(iF))
g:
	if df != 160 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dg = 0
	dh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	di = dh - 1
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if lP&4 != 0 {
		goto ak
	}
	if dh == 0 {
		goto al
	}
	lR = *(*int32)(unsafe.Add(a, uint32(w)))
	dt = *(*int32)(unsafe.Add(a, uint32(lR+di<<2)))
	iY = 0
	iZ = 16
	du = int32(uint32(dt) >> (uint(iZ) % 32))
	if du != 0 {
		goto am
	}
	i0 = iY
an:
	if du != 0 {
		goto ao
	}
	dv = dt
ap:
	dw = int32(uint32(dv) >> 8)
	if dw != 0 {
		goto aq
	}
	i1 = 0
ar:
	if dw != 0 {
		goto as
	}
	dx = dv
at:
	dy = int32(uint32(dx) >> 4)
	if dy != 0 {
		goto au
	}
	i2 = 0
av:
	if dy != 0 {
		goto aw
	}
	dz = dx
ax:
	dA = int32(uint32(dz) >> 2)
	if dA != 0 {
		goto ay
	}
	i3 = 0
az:
	if dA != 0 {
		goto aA
	}
	i4 = dz
aB:
	dB = di<<5 | base.B2i32(dt != iY) | i0 | i1 | i2 | i3 + base.B2i32(1 < uint32(i4))
h:
	if d < dB {
		goto d
	}
	if l2 != 0 {
		goto aC
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d0 = dZ - 1
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if lV&4 != 0 {
		goto aD
	}
	if dZ == 0 {
		goto aE
	}
	lX = *(*int32)(unsafe.Add(a, uint32(y)))
	eb = *(*int32)(unsafe.Add(a, uint32(lX+d0<<2)))
	jN = 0
	jO = 16
	ec = int32(uint32(eb) >> (uint(jO) % 32))
	if ec != 0 {
		goto aF
	}
	jP = jN
aG:
	if ec != 0 {
		goto aH
	}
	ed = eb
aI:
	ee = int32(uint32(ed) >> 8)
	if ee != 0 {
		goto aJ
	}
	jQ = 0
aK:
	if ee != 0 {
		goto aL
	}
	ef = ed
aM:
	eg = int32(uint32(ef) >> 4)
	if eg != 0 {
		goto aN
	}
	jR = 0
aO:
	if eg != 0 {
		goto aP
	}
	eh = ef
aQ:
	ei = int32(uint32(eh) >> 2)
	if ei != 0 {
		goto aR
	}
	jS = 0
aS:
	if ei != 0 {
		goto aT
	}
	jT = eh
aU:
	ej = d0<<5 | base.B2i32(eb != jN) | jP | jQ | jR | jS + base.B2i32(1 < uint32(jT))
i:
	if ej < 161 {
		goto aV
	}
d:
	Fn14959(m)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	Fn14960(m, 8976176, 723, 9000124)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	jU = 0
	Fn14961(m, 9, 126, jU, jU)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	e = L
b:
	m.G0 = b + 32
	return e
e:
	A = ek + 16
	if l0 == 0 {
		e = A
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eo == 0 {
		goto aW
	}
	h = eo
aX:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = en
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = em
	l5 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(l5)
	l6 = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+1)) = uint16(l6)
	if z != 0 {
		goto aY
	}
	j0 = 6
aZ:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(j0)
	eq = h + 16
	if eQ != 0 {
		goto a0
	}
	er = Fn15605(m, l1)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	Fn15692(m, er+8, b+28, b+24, b+20)
	a = m.M
	km = b + 16
	kn = b + 12
	if km != 0 {
		goto a1
	}
a2:
	if kn != 0 {
		goto a3
	}
a4:
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	es = 0
	et = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eu = et - 1
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if mD&4 != 0 {
		goto a5
	}
	if et == 0 {
		goto a6
	}
	mF = *(*int32)(unsafe.Add(a, uint32(D)))
	eF = *(*int32)(unsafe.Add(a, uint32(mF+eu<<2)))
	kG = 0
	kH = 16
	eG = int32(uint32(eF) >> (uint(kH) % 32))
	if eG != 0 {
		goto a7
	}
	kI = kG
a8:
	if eG != 0 {
		goto a9
	}
	eH = eF
ba:
	eI = int32(uint32(eH) >> 8)
	if eI != 0 {
		goto bb
	}
	kJ = 0
bc:
	if eI != 0 {
		goto bd
	}
	eJ = eH
be:
	eK = int32(uint32(eJ) >> 4)
	if eK != 0 {
		goto bf
	}
	kK = 0
bg:
	if eK != 0 {
		goto bh
	}
	eL = eJ
bi:
	eM = int32(uint32(eL) >> 2)
	if eM != 0 {
		goto bj
	}
	kL = 0
bk:
	if eM != 0 {
		goto bl
	}
	kM = eL
bm:
	eN = eu<<5 | base.B2i32(eF != kG) | kI | kJ | kK | kL + base.B2i32(1 < uint32(kM))
j:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = base.I32_div_s(eN+7, int32(8))
	if j < 0 {
		goto bn
	}
	kN = 1
	mH = Fn14352(m, mG, eq, j, kN, kN)
	a = m.M
bn:
	mI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kO = j + eq
	kP = 1
	mJ = Fn14352(m, mI, kO, 20, kP, kP)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kQ = kO + 20
	if j < 0 {
		goto bo
	}
	kR = 1
	mL = Fn14352(m, mK, kQ, j, kR, kR)
	a = m.M
bo:
	kS = z & 1
	if kS != 0 {
		goto bp
	}
	kT = b + 16
bq:
	mM = *(*int32)(unsafe.Add(a, uint32(kT)))
	kU = j + kQ
	if kS != 0 {
		goto br
	}
	T = j
bs:
	if T < 0 {
		goto k
	}
	kV = 1
	mN = Fn14352(m, mM, kU, T, kV, kV)
	a = m.M
k:
	eO = T + kU
	eP = -1
	*(*int64)(unsafe.Add(a, uint32(eO)+16)) = eP
	*(*int64)(unsafe.Add(a, uint32(eO)+8)) = eP
	*(*int64)(unsafe.Add(a, uint32(eO))) = eP
l:
	if eo == 0 {
		e = A
		goto b
	}
	mO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = mO + A
	e = A
	goto b
m:
	ek = jZ
	el = jW
	em = jX
	en = jY
	z = 1
	goto e
bt:
	jV = 4
	jW = i
	jX = 41984
	jY = 843141970
	jZ = int32(uint32(i+15)>>(uint(jV)%32))*5 + int32(uint32(i+7)>>2)&1073741822 + jV
	goto m
bu:
	ek = int32(uint32(i+7)>>3) + 4
	el = i
	em = 41984
	en = 826364754
	z = 0
	goto e
aV:
	if d == 0 {
		e = L
		goto b
	}
	jW = d
	jX = 8704
	jY = 844321604
	jZ = int32(uint32(d)>>2) - -64
	goto m
bv:
	if i != 0 {
		goto bu
	}
	e = -1
	goto b
bw:
	if i != 0 {
		goto bt
	}
	e = -1
	goto b
a:
	return 0
v:
	g = Fn15519(m, l1)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	eR = b + 28
	if eR != 0 {
		goto bx
	}
by:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = V - 1
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if k0&4 != 0 {
		goto bz
	}
	if V == 0 {
		goto bA
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(k2+W<<2)))
	fa = 0
	fb = 16
	ai = int32(uint32(ah) >> (uint(fb) % 32))
	if ai != 0 {
		goto bB
	}
	fc = fa
bC:
	if ai != 0 {
		goto bD
	}
	aj = ah
bE:
	ak = int32(uint32(aj) >> 8)
	if ak != 0 {
		goto bF
	}
	fd = 0
bG:
	if ak != 0 {
		goto bH
	}
	al = aj
bI:
	am = int32(uint32(al) >> 4)
	if am != 0 {
		goto bJ
	}
	fe = 0
bK:
	if am != 0 {
		goto bL
	}
	an = al
bM:
	ao = int32(uint32(an) >> 2)
	if ao != 0 {
		goto bN
	}
	ff = 0
bO:
	if ao != 0 {
		goto bP
	}
	fg = an
bQ:
	ap = W<<5 | base.B2i32(ah != fa) | fc | fd | fe | ff + base.B2i32(1 < uint32(fg))
n:
	if 32 < ap {
		goto c
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = Fn14336(m, k3)
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	k5 = Fn14336(m, k4)
	a = m.M
	k6 = base.I32_div_s(k5+7, int32(8))
	if l2 != 0 {
		goto bv
	}
	fh = b + 24
	if fh != 0 {
		goto bR
	}
bS:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = ar - 1
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if k8&4 != 0 {
		goto bT
	}
	if ar == 0 {
		goto bU
	}
	la = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = *(*int32)(unsafe.Add(a, uint32(la+as<<2)))
	fA = 0
	fB = 16
	aE = int32(uint32(aD) >> (uint(fB) % 32))
	if aE != 0 {
		goto bV
	}
	fC = fA
bW:
	if aE != 0 {
		goto bX
	}
	aF = aD
bY:
	aG = int32(uint32(aF) >> 8)
	if aG != 0 {
		goto bZ
	}
	fD = 0
b0:
	if aG != 0 {
		goto b1
	}
	aH = aF
b2:
	aI = int32(uint32(aH) >> 4)
	if aI != 0 {
		goto b3
	}
	fE = 0
b4:
	if aI != 0 {
		goto b5
	}
	aJ = aH
b6:
	aK = int32(uint32(aJ) >> 2)
	if aK != 0 {
		goto b7
	}
	fF = 0
b8:
	if aK != 0 {
		goto b9
	}
	fG = aJ
ca:
	aL = as<<5 | base.B2i32(aD != fA) | fC | fD | fE | fF + base.B2i32(1 < uint32(fG))
o:
	lb = base.I32_div_s(aL+7, int32(8))
	if k6 < lb {
		goto c
	}
	fH = b + 20
	fI = b + 16
	if fH != 0 {
		goto cb
	}
cc:
	if fI != 0 {
		goto cd
	}
ce:
	fJ = b + 8
	fK = b + 4
	fL = b + 12
	if fJ != 0 {
		goto cf
	}
cg:
	if fK != 0 {
		goto ch
	}
ci:
	if fL != 0 {
		goto cj
	}
ck:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aO = aN - 1
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if lh&4 != 0 {
		goto cl
	}
	if aN == 0 {
		goto cm
	}
	lj = *(*int32)(unsafe.Add(a, uint32(n)))
	aZ = *(*int32)(unsafe.Add(a, uint32(lj+aO<<2)))
	f4 = 0
	f5 = 16
	a0 = int32(uint32(aZ) >> (uint(f5) % 32))
	if a0 != 0 {
		goto cn
	}
	f6 = f4
co:
	if a0 != 0 {
		goto cp
	}
	a1 = aZ
cq:
	a2 = int32(uint32(a1) >> 8)
	if a2 != 0 {
		goto cr
	}
	f7 = 0
cs:
	if a2 != 0 {
		goto ct
	}
	a3 = a1
cu:
	a4 = int32(uint32(a3) >> 4)
	if a4 != 0 {
		goto cv
	}
	f8 = 0
cw:
	if a4 != 0 {
		goto cx
	}
	a5 = a3
cy:
	a6 = int32(uint32(a5) >> 2)
	if a6 != 0 {
		goto cz
	}
	f9 = 0
cA:
	if a6 != 0 {
		goto cB
	}
	ga = a5
cC:
	a7 = aO<<5 | base.B2i32(aZ != f4) | f6 | f7 | f8 | f9 + base.B2i32(1 < uint32(ga))
p:
	lk = base.I32_div_s(a7+7, int32(8))
	o = (i + 15) >> 4
	if o < lk {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ba = a9 - 1
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ll&4 != 0 {
		goto cD
	}
	if a9 == 0 {
		goto cE
	}
	ln = *(*int32)(unsafe.Add(a, uint32(p)))
	bl = *(*int32)(unsafe.Add(a, uint32(ln+ba<<2)))
	gu = 0
	gv = 16
	bm = int32(uint32(bl) >> (uint(gv) % 32))
	if bm != 0 {
		goto cF
	}
	gw = gu
cG:
	if bm != 0 {
		goto cH
	}
	bn = bl
cI:
	bo = int32(uint32(bn) >> 8)
	if bo != 0 {
		goto cJ
	}
	gx = 0
cK:
	if bo != 0 {
		goto cL
	}
	bp = bn
cM:
	bq = int32(uint32(bp) >> 4)
	if bq != 0 {
		goto cN
	}
	gy = 0
cO:
	if bq != 0 {
		goto cP
	}
	br = bp
cQ:
	bs = int32(uint32(br) >> 2)
	if bs != 0 {
		goto cR
	}
	gz = 0
cS:
	if bs != 0 {
		goto cT
	}
	gA = br
cU:
	bt = ba<<5 | base.B2i32(bl != gu) | gw | gx | gy | gz + base.B2i32(1 < uint32(gA))
q:
	lo = base.I32_div_s(bt+7, int32(8))
	if o < lo {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bu = 0
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = bv - 1
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if lp&4 != 0 {
		goto cV
	}
	if bv == 0 {
		goto cW
	}
	lr = *(*int32)(unsafe.Add(a, uint32(q)))
	bH = *(*int32)(unsafe.Add(a, uint32(lr+bw<<2)))
	gT = 0
	gU = 16
	bI = int32(uint32(bH) >> (uint(gU) % 32))
	if bI != 0 {
		goto cX
	}
	gV = gT
cY:
	if bI != 0 {
		goto cZ
	}
	bJ = bH
c0:
	bK = int32(uint32(bJ) >> 8)
	if bK != 0 {
		goto c1
	}
	gW = 0
c2:
	if bK != 0 {
		goto c3
	}
	bL = bJ
c4:
	bM = int32(uint32(bL) >> 4)
	if bM != 0 {
		goto c5
	}
	gX = 0
c6:
	if bM != 0 {
		goto c7
	}
	bN = bL
c8:
	bO = int32(uint32(bN) >> 2)
	if bO != 0 {
		goto c9
	}
	gY = 0
da:
	if bO != 0 {
		goto db
	}
	gZ = bN
dc:
	bP = bw<<5 | base.B2i32(bH != gT) | gV | gW | gX | gY + base.B2i32(1 < uint32(gZ))
r:
	ls = base.I32_div_s(bP+7, int32(8))
	if o < ls {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bS = bR - 1
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if lt&4 != 0 {
		goto dd
	}
	if bR == 0 {
		goto de
	}
	lv = *(*int32)(unsafe.Add(a, uint32(r)))
	b3 = *(*int32)(unsafe.Add(a, uint32(lv+bS<<2)))
	hi = 0
	hj = 16
	b4 = int32(uint32(b3) >> (uint(hj) % 32))
	if b4 != 0 {
		goto df
	}
	hk = hi
dg:
	if b4 != 0 {
		goto dh
	}
	b5 = b3
di:
	b6 = int32(uint32(b5) >> 8)
	if b6 != 0 {
		goto dj
	}
	hl = 0
dk:
	if b6 != 0 {
		goto dl
	}
	b7 = b5
dm:
	b8 = int32(uint32(b7) >> 4)
	if b8 != 0 {
		goto dn
	}
	hm = 0
do:
	if b8 != 0 {
		goto dp
	}
	b9 = b7
dq:
	ca = int32(uint32(b9) >> 2)
	if ca != 0 {
		goto dr
	}
	hn = 0
ds:
	if ca != 0 {
		goto dt
	}
	ho = b9
du:
	cb = bS<<5 | base.B2i32(b3 != hi) | hk | hl | hm | hn + base.B2i32(1 < uint32(ho))
s:
	lw = base.I32_div_s(cb+7, int32(8))
	if o < lw {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = 0
	cd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ce = cd - 1
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if lx&4 != 0 {
		goto dv
	}
	if cd == 0 {
		goto dw
	}
	lz = *(*int32)(unsafe.Add(a, uint32(s)))
	cp = *(*int32)(unsafe.Add(a, uint32(lz+ce<<2)))
	hH = 0
	hI = 16
	cq = int32(uint32(cp) >> (uint(hI) % 32))
	if cq != 0 {
		goto dx
	}
	hJ = hH
dy:
	if cq != 0 {
		goto dz
	}
	cr = cp
dA:
	cs = int32(uint32(cr) >> 8)
	if cs != 0 {
		goto dB
	}
	hK = 0
dC:
	if cs != 0 {
		goto dD
	}
	ct = cr
dE:
	cu = int32(uint32(ct) >> 4)
	if cu != 0 {
		goto dF
	}
	hL = 0
dG:
	if cu != 0 {
		goto dH
	}
	cv = ct
dI:
	cw = int32(uint32(cv) >> 2)
	if cw != 0 {
		goto dJ
	}
	hM = 0
dK:
	if cw != 0 {
		goto dL
	}
	hN = cv
dM:
	cx = ce<<5 | base.B2i32(cp != hH) | hJ | hK | hL | hM + base.B2i32(1 < uint32(hN))
t:
	lA = base.I32_div_s(cx+7, int32(8))
	if lA <= o {
		goto bw
	}
c:
	Fn14959(m)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	Fn14960(m, 8976176, 672, 8999504)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	hO = 0
	Fn14961(m, 9, 126, hO, hO)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	e = -1
	goto b
bx:
	kZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(eR))) = kZ
	goto by
bz:
	eS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < eS {
		goto dN
	}
	e8 = U
dO:
	if V != 0 {
		goto dP
	}
	e9 = 0
dQ:
	ap = e9
	goto n
dN:
	k1 = *(*int32)(unsafe.Add(a, uint32(k)))
	X = k1
	E = W
	eT = U
	eU = eS
	eV = U
dR:
	if E != 0 {
		goto dS
	}
	Y = -1
dT:
	eW = 0
	eX = 16
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	aa = int32(uint32(Z) >> (uint(eX) % 32))
	if aa != 0 {
		goto dU
	}
	eY = eW
dV:
	eZ = 0
	if aa != 0 {
		goto dW
	}
	ab = Z
dX:
	ac = int32(uint32(ab) >> 8)
	if ac != 0 {
		goto dY
	}
	e0 = eZ
dZ:
	if ac != 0 {
		goto d0
	}
	ad = ab
d1:
	ae = int32(uint32(ad) >> 4)
	if ae != 0 {
		goto d2
	}
	e1 = 0
d3:
	if ae != 0 {
		goto d4
	}
	af = ad
d5:
	ag = int32(uint32(af) >> 2)
	if ag != 0 {
		goto d6
	}
	e2 = 0
d7:
	if ag != 0 {
		goto d8
	}
	e3 = af
d9:
	if E != 0 {
		goto ea
	}
	e4 = eY | base.B2i32(Z != eZ) | e0 | e1 | e2 + base.B2i32(1 < uint32(e3))
eb:
	e5 = (Y^-1)&32 + eT + e4
	e6 = 1
	e7 = eU - e6
	if e7 != 0 {
		X = X + 4
		E = E - e6
		eT = e5
		eU = e7
		eV = Y
		goto dR
	}
	e8 = e5
	goto dO
dS:
	Y = eV
	goto dT
dU:
	eY = eX
	goto dV
dW:
	ab = aa
	goto dX
dY:
	e0 = 8
	goto dZ
d0:
	ad = ac
	goto d1
d2:
	e1 = 4
	goto d3
d4:
	af = ae
	goto d5
d6:
	e2 = 2
	goto d7
d8:
	e3 = ag
	goto d9
ea:
	e4 = eW
	goto eb
dP:
	e9 = e8
	goto dQ
bA:
	ap = 0
	goto n
bB:
	fc = fb
	goto bC
bD:
	aj = ai
	goto bE
bF:
	fd = 8
	goto bG
bH:
	al = ak
	goto bI
bJ:
	fe = 4
	goto bK
bL:
	an = am
	goto bM
bN:
	ff = 2
	goto bO
bP:
	fg = ao
	goto bQ
bR:
	k7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(fh))) = k7
	goto bS
bT:
	fi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < fi {
		goto ec
	}
	fy = aq
ed:
	if ar != 0 {
		goto ee
	}
	fz = 0
ef:
	aL = fz
	goto o
ec:
	k9 = *(*int32)(unsafe.Add(a, uint32(l)))
	at = k9
	F = as
	fj = aq
	fk = fi
	fl = aq
eg:
	if F != 0 {
		goto eh
	}
	au = -1
ei:
	fm = 0
	fn = 16
	av = *(*int32)(unsafe.Add(a, uint32(at)))
	aw = int32(uint32(av) >> (uint(fn) % 32))
	if aw != 0 {
		goto ej
	}
	fo = fm
ek:
	fp = 0
	if aw != 0 {
		goto el
	}
	ax = av
em:
	ay = int32(uint32(ax) >> 8)
	if ay != 0 {
		goto en
	}
	fq = fp
eo:
	if ay != 0 {
		goto ep
	}
	az = ax
eq:
	aA = int32(uint32(az) >> 4)
	if aA != 0 {
		goto er
	}
	fr = 0
es:
	if aA != 0 {
		goto et
	}
	aB = az
eu:
	aC = int32(uint32(aB) >> 2)
	if aC != 0 {
		goto ev
	}
	fs = 0
ew:
	if aC != 0 {
		goto ex
	}
	ft = aB
ey:
	if F != 0 {
		goto ez
	}
	fu = fo | base.B2i32(av != fp) | fq | fr | fs + base.B2i32(1 < uint32(ft))
eA:
	fv = (au^-1)&32 + fj + fu
	fw = 1
	fx = fk - fw
	if fx != 0 {
		at = at + 4
		F = F - fw
		fj = fv
		fk = fx
		fl = au
		goto eg
	}
	fy = fv
	goto ed
eh:
	au = fl
	goto ei
ej:
	fo = fn
	goto ek
el:
	ax = aw
	goto em
en:
	fq = 8
	goto eo
ep:
	az = ay
	goto eq
er:
	fr = 4
	goto es
et:
	aB = aA
	goto eu
ev:
	fs = 2
	goto ew
ex:
	ft = aC
	goto ey
ez:
	fu = fm
	goto eA
ee:
	fz = fy
	goto ef
bU:
	aL = 0
	goto o
bV:
	fC = fB
	goto bW
bX:
	aF = aE
	goto bY
bZ:
	fD = 8
	goto b0
b1:
	aH = aG
	goto b2
b3:
	fE = 4
	goto b4
b5:
	aJ = aI
	goto b6
b7:
	fF = 2
	goto b8
b9:
	fG = aK
	goto ca
cb:
	lc = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(fH))) = lc
	goto cc
cd:
	ld = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(fI))) = ld
	goto ce
cf:
	le = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = le
	goto cg
ch:
	lf = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(fK))) = lf
	goto ci
cj:
	lg = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(fL))) = lg
	goto ck
cl:
	fM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < fM {
		goto eB
	}
	f2 = aM
eC:
	if aN != 0 {
		goto eD
	}
	f3 = 0
eE:
	a7 = f3
	goto p
eB:
	li = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = li
	G = aO
	fN = aM
	fO = fM
	fP = aM
eF:
	if G != 0 {
		goto eG
	}
	aQ = -1
eH:
	fQ = 0
	fR = 16
	aR = *(*int32)(unsafe.Add(a, uint32(aP)))
	aS = int32(uint32(aR) >> (uint(fR) % 32))
	if aS != 0 {
		goto eI
	}
	fS = fQ
eJ:
	fT = 0
	if aS != 0 {
		goto eK
	}
	aT = aR
eL:
	aU = int32(uint32(aT) >> 8)
	if aU != 0 {
		goto eM
	}
	fU = fT
eN:
	if aU != 0 {
		goto eO
	}
	aV = aT
eP:
	aW = int32(uint32(aV) >> 4)
	if aW != 0 {
		goto eQ
	}
	fV = 0
eR:
	if aW != 0 {
		goto eS
	}
	aX = aV
eT:
	aY = int32(uint32(aX) >> 2)
	if aY != 0 {
		goto eU
	}
	fW = 0
eV:
	if aY != 0 {
		goto eW
	}
	fX = aX
eX:
	if G != 0 {
		goto eY
	}
	fY = fS | base.B2i32(aR != fT) | fU | fV | fW + base.B2i32(1 < uint32(fX))
eZ:
	fZ = (aQ^-1)&32 + fN + fY
	f0 = 1
	f1 = fO - f0
	if f1 != 0 {
		aP = aP + 4
		G = G - f0
		fN = fZ
		fO = f1
		fP = aQ
		goto eF
	}
	f2 = fZ
	goto eC
eG:
	aQ = fP
	goto eH
eI:
	fS = fR
	goto eJ
eK:
	aT = aS
	goto eL
eM:
	fU = 8
	goto eN
eO:
	aV = aU
	goto eP
eQ:
	fV = 4
	goto eR
eS:
	aX = aW
	goto eT
eU:
	fW = 2
	goto eV
eW:
	fX = aY
	goto eX
eY:
	fY = fQ
	goto eZ
eD:
	f3 = f2
	goto eE
cm:
	a7 = 0
	goto p
cn:
	f6 = f5
	goto co
cp:
	a1 = a0
	goto cq
cr:
	f7 = 8
	goto cs
ct:
	a3 = a2
	goto cu
cv:
	f8 = 4
	goto cw
cx:
	a5 = a4
	goto cy
cz:
	f9 = 2
	goto cA
cB:
	ga = a6
	goto cC
cD:
	gb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 0 < gb {
		goto e0
	}
	gs = a8
e1:
	if a9 != 0 {
		goto e2
	}
	gt = 0
e3:
	bt = gt
	goto q
e0:
	lm = *(*int32)(unsafe.Add(a, uint32(p)))
	bb = lm
	H = ba
	gc = a8
	gd = gb
	ge = a8
e4:
	if H != 0 {
		goto e5
	}
	bc = -1
e6:
	gf = 0
	gg = 16
	bd = *(*int32)(unsafe.Add(a, uint32(bb)))
	be = int32(uint32(bd) >> (uint(gg) % 32))
	if be != 0 {
		goto e7
	}
	gh = gf
e8:
	gi = 0
	if be != 0 {
		goto e9
	}
	bf = bd
fa:
	bg = int32(uint32(bf) >> 8)
	if bg != 0 {
		goto fb
	}
	gj = gi
fc:
	if bg != 0 {
		goto fd
	}
	bh = bf
fe:
	bi = int32(uint32(bh) >> 4)
	if bi != 0 {
		goto ff
	}
	gk = 0
fg:
	if bi != 0 {
		goto fh
	}
	bj = bh
fi:
	bk = int32(uint32(bj) >> 2)
	if bk != 0 {
		goto fj
	}
	gl = 0
fk:
	if bk != 0 {
		goto fl
	}
	gm = bj
fm:
	if H != 0 {
		goto fn
	}
	gn = gh | base.B2i32(bd != gi) | gj | gk | gl + base.B2i32(1 < uint32(gm))
fo:
	gp = (bc^-1)&32 + gc + gn
	gq = 1
	gr = gd - gq
	if gr != 0 {
		bb = bb + 4
		H = H - gq
		gc = gp
		gd = gr
		ge = bc
		goto e4
	}
	gs = gp
	goto e1
e5:
	bc = ge
	goto e6
e7:
	gh = gg
	goto e8
e9:
	bf = be
	goto fa
fb:
	gj = 8
	goto fc
fd:
	bh = bg
	goto fe
ff:
	gk = 4
	goto fg
fh:
	bj = bi
	goto fi
fj:
	gl = 2
	goto fk
fl:
	gm = bk
	goto fm
fn:
	gn = gf
	goto fo
e2:
	gt = gs
	goto e3
cE:
	bt = 0
	goto q
cF:
	gw = gv
	goto cG
cH:
	bn = bm
	goto cI
cJ:
	gx = 8
	goto cK
cL:
	bp = bo
	goto cM
cN:
	gy = 4
	goto cO
cP:
	br = bq
	goto cQ
cR:
	gz = 2
	goto cS
cT:
	gA = bs
	goto cU
cV:
	gB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 < gB {
		goto fp
	}
	gR = bu
fq:
	if bv != 0 {
		goto fr
	}
	gS = 0
fs:
	bP = gS
	goto r
fp:
	lq = *(*int32)(unsafe.Add(a, uint32(q)))
	bx = lq
	I = bw
	gC = bu
	gD = gB
	gE = bu
ft:
	if I != 0 {
		goto fu
	}
	by = -1
fv:
	gF = 0
	gG = 16
	bz = *(*int32)(unsafe.Add(a, uint32(bx)))
	bA = int32(uint32(bz) >> (uint(gG) % 32))
	if bA != 0 {
		goto fw
	}
	gH = gF
fx:
	gI = 0
	if bA != 0 {
		goto fy
	}
	bB = bz
fz:
	bC = int32(uint32(bB) >> 8)
	if bC != 0 {
		goto fA
	}
	gJ = gI
fB:
	if bC != 0 {
		goto fC
	}
	bD = bB
fD:
	bE = int32(uint32(bD) >> 4)
	if bE != 0 {
		goto fE
	}
	gK = 0
fF:
	if bE != 0 {
		goto fG
	}
	bF = bD
fH:
	bG = int32(uint32(bF) >> 2)
	if bG != 0 {
		goto fI
	}
	gL = 0
fJ:
	if bG != 0 {
		goto fK
	}
	gM = bF
fL:
	if I != 0 {
		goto fM
	}
	gN = gH | base.B2i32(bz != gI) | gJ | gK | gL + base.B2i32(1 < uint32(gM))
fN:
	gO = (by^-1)&32 + gC + gN
	gP = 1
	gQ = gD - gP
	if gQ != 0 {
		bx = bx + 4
		I = I - gP
		gC = gO
		gD = gQ
		gE = by
		goto ft
	}
	gR = gO
	goto fq
fu:
	by = gE
	goto fv
fw:
	gH = gG
	goto fx
fy:
	bB = bA
	goto fz
fA:
	gJ = 8
	goto fB
fC:
	bD = bC
	goto fD
fE:
	gK = 4
	goto fF
fG:
	bF = bE
	goto fH
fI:
	gL = 2
	goto fJ
fK:
	gM = bG
	goto fL
fM:
	gN = gF
	goto fN
fr:
	gS = gR
	goto fs
cW:
	bP = 0
	goto r
cX:
	gV = gU
	goto cY
cZ:
	bJ = bI
	goto c0
c1:
	gW = 8
	goto c2
c3:
	bL = bK
	goto c4
c5:
	gX = 4
	goto c6
c7:
	bN = bM
	goto c8
c9:
	gY = 2
	goto da
db:
	gZ = bO
	goto dc
dd:
	g0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 0 < g0 {
		goto fO
	}
	hg = bQ
fP:
	if bR != 0 {
		goto fQ
	}
	hh = 0
fR:
	cb = hh
	goto s
fO:
	lu = *(*int32)(unsafe.Add(a, uint32(r)))
	bT = lu
	J = bS
	g1 = bQ
	g2 = g0
	g3 = bQ
fS:
	if J != 0 {
		goto fT
	}
	bU = -1
fU:
	g4 = 0
	g5 = 16
	bV = *(*int32)(unsafe.Add(a, uint32(bT)))
	bW = int32(uint32(bV) >> (uint(g5) % 32))
	if bW != 0 {
		goto fV
	}
	g6 = g4
fW:
	g7 = 0
	if bW != 0 {
		goto fX
	}
	bX = bV
fY:
	bY = int32(uint32(bX) >> 8)
	if bY != 0 {
		goto fZ
	}
	g8 = g7
f0:
	if bY != 0 {
		goto f1
	}
	bZ = bX
f2:
	b0 = int32(uint32(bZ) >> 4)
	if b0 != 0 {
		goto f3
	}
	g9 = 0
f4:
	if b0 != 0 {
		goto f5
	}
	b1 = bZ
f6:
	b2 = int32(uint32(b1) >> 2)
	if b2 != 0 {
		goto f7
	}
	ha = 0
f8:
	if b2 != 0 {
		goto f9
	}
	hb = b1
ga:
	if J != 0 {
		goto gb
	}
	hc = g6 | base.B2i32(bV != g7) | g8 | g9 | ha + base.B2i32(1 < uint32(hb))
gc:
	hd = (bU^-1)&32 + g1 + hc
	he = 1
	hf = g2 - he
	if hf != 0 {
		bT = bT + 4
		J = J - he
		g1 = hd
		g2 = hf
		g3 = bU
		goto fS
	}
	hg = hd
	goto fP
fT:
	bU = g3
	goto fU
fV:
	g6 = g5
	goto fW
fX:
	bX = bW
	goto fY
fZ:
	g8 = 8
	goto f0
f1:
	bZ = bY
	goto f2
f3:
	g9 = 4
	goto f4
f5:
	b1 = b0
	goto f6
f7:
	ha = 2
	goto f8
f9:
	hb = b2
	goto ga
gb:
	hc = g4
	goto gc
fQ:
	hh = hg
	goto fR
de:
	cb = 0
	goto s
df:
	hk = hj
	goto dg
dh:
	b5 = b4
	goto di
dj:
	hl = 8
	goto dk
dl:
	b7 = b6
	goto dm
dn:
	hm = 4
	goto do
dp:
	b9 = b8
	goto dq
dr:
	hn = 2
	goto ds
dt:
	ho = ca
	goto du
dv:
	hp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 0 < hp {
		goto gd
	}
	hF = cc
ge:
	if cd != 0 {
		goto gf
	}
	hG = 0
gg:
	cx = hG
	goto t
gd:
	ly = *(*int32)(unsafe.Add(a, uint32(s)))
	cf = ly
	K = ce
	hq = cc
	hr = hp
	hs = cc
gh:
	if K != 0 {
		goto gi
	}
	cg = -1
gj:
	ht = 0
	hu = 16
	ch = *(*int32)(unsafe.Add(a, uint32(cf)))
	ci = int32(uint32(ch) >> (uint(hu) % 32))
	if ci != 0 {
		goto gk
	}
	hv = ht
gl:
	hw = 0
	if ci != 0 {
		goto gm
	}
	cj = ch
gn:
	ck = int32(uint32(cj) >> 8)
	if ck != 0 {
		goto gp
	}
	hx = hw
gq:
	if ck != 0 {
		goto gr
	}
	cl = cj
gs:
	cm = int32(uint32(cl) >> 4)
	if cm != 0 {
		goto gt
	}
	hy = 0
gu:
	if cm != 0 {
		goto gv
	}
	cn = cl
gw:
	co = int32(uint32(cn) >> 2)
	if co != 0 {
		goto gx
	}
	hz = 0
gy:
	if co != 0 {
		goto gz
	}
	hA = cn
gA:
	if K != 0 {
		goto gB
	}
	hB = hv | base.B2i32(ch != hw) | hx | hy | hz + base.B2i32(1 < uint32(hA))
gC:
	hC = (cg^-1)&32 + hq + hB
	hD = 1
	hE = hr - hD
	if hE != 0 {
		cf = cf + 4
		K = K - hD
		hq = hC
		hr = hE
		hs = cg
		goto gh
	}
	hF = hC
	goto ge
gi:
	cg = hs
	goto gj
gk:
	hv = hu
	goto gl
gm:
	cj = ci
	goto gn
gp:
	hx = 8
	goto gq
gr:
	cl = ck
	goto gs
gt:
	hy = 4
	goto gu
gv:
	cn = cm
	goto gw
gx:
	hz = 2
	goto gy
gz:
	hA = co
	goto gA
gB:
	hB = ht
	goto gC
gf:
	hG = hF
	goto gg
dw:
	cx = 0
	goto t
dx:
	hJ = hI
	goto dy
dz:
	cr = cq
	goto dA
dB:
	hK = 8
	goto dC
dD:
	ct = cs
	goto dE
dF:
	hL = 4
	goto dG
dH:
	cv = cu
	goto dI
dJ:
	hM = 2
	goto dK
dL:
	hN = cw
	goto dM
w:
	lH = *(*int32)(unsafe.Add(a, uint32(cy)+64))
	*(*int32)(unsafe.Add(a, uint32(hP))) = lH
	goto x
y:
	lI = *(*int32)(unsafe.Add(a, uint32(cy)+68))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = lI
	goto z
A:
	hR = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 0 < hR {
		goto gD
	}
	h7 = cz
gE:
	if cA != 0 {
		goto gF
	}
	h8 = 0
gG:
	d = h8
	goto f
gD:
	lK = *(*int32)(unsafe.Add(a, uint32(u)))
	cC = lK
	N = cB
	hS = cz
	hT = hR
	hU = cz
gH:
	if N != 0 {
		goto gI
	}
	cD = -1
gJ:
	hV = 0
	hW = 16
	cE = *(*int32)(unsafe.Add(a, uint32(cC)))
	cF = int32(uint32(cE) >> (uint(hW) % 32))
	if cF != 0 {
		goto gK
	}
	hX = hV
gL:
	hY = 0
	if cF != 0 {
		goto gM
	}
	cG = cE
gN:
	cH = int32(uint32(cG) >> 8)
	if cH != 0 {
		goto gO
	}
	hZ = hY
gP:
	if cH != 0 {
		goto gQ
	}
	cI = cG
gR:
	cJ = int32(uint32(cI) >> 4)
	if cJ != 0 {
		goto gS
	}
	h0 = 0
gT:
	if cJ != 0 {
		goto gU
	}
	cK = cI
gV:
	cL = int32(uint32(cK) >> 2)
	if cL != 0 {
		goto gW
	}
	h1 = 0
gX:
	if cL != 0 {
		goto gY
	}
	h2 = cK
gZ:
	if N != 0 {
		goto g0
	}
	h3 = hX | base.B2i32(cE != hY) | hZ | h0 | h1 + base.B2i32(1 < uint32(h2))
g1:
	h4 = (cD^-1)&32 + hS + h3
	h5 = 1
	h6 = hT - h5
	if h6 != 0 {
		cC = cC + 4
		N = N - h5
		hS = h4
		hT = h6
		hU = cD
		goto gH
	}
	h7 = h4
	goto gE
gI:
	cD = hU
	goto gJ
gK:
	hX = hW
	goto gL
gM:
	cG = cF
	goto gN
gO:
	hZ = 8
	goto gP
gQ:
	cI = cH
	goto gR
gS:
	h0 = 4
	goto gT
gU:
	cK = cJ
	goto gV
gW:
	h1 = 2
	goto gX
gY:
	h2 = cL
	goto gZ
g0:
	h3 = hV
	goto g1
gF:
	h8 = h7
	goto gG
B:
	d = 0
	goto f
C:
	ib = ia
	goto D
E:
	cO = cN
	goto F
G:
	ic = 8
	goto H
I:
	cQ = cP
	goto J
K:
	id = 4
	goto L
M:
	cS = cR
	goto N
O:
	ie = 2
	goto P
Q:
	ig = cT
	goto R
S:
	ih = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 0 < ih {
		goto g2
	}
	ix = cU
g3:
	if cV != 0 {
		goto g4
	}
	iy = 0
g5:
	df = iy
	goto g
g2:
	lN = *(*int32)(unsafe.Add(a, uint32(v)))
	cX = lN
	O = cW
	ii = cU
	ij = ih
	ik = cU
g6:
	if O != 0 {
		goto g7
	}
	cY = -1
g8:
	il = 0
	im = 16
	cZ = *(*int32)(unsafe.Add(a, uint32(cX)))
	c0 = int32(uint32(cZ) >> (uint(im) % 32))
	if c0 != 0 {
		goto g9
	}
	in = il
ha:
	io = 0
	if c0 != 0 {
		goto hb
	}
	c1 = cZ
hc:
	c2 = int32(uint32(c1) >> 8)
	if c2 != 0 {
		goto hd
	}
	ip = io
he:
	if c2 != 0 {
		goto hf
	}
	c3 = c1
hg:
	c4 = int32(uint32(c3) >> 4)
	if c4 != 0 {
		goto hh
	}
	iq = 0
hi:
	if c4 != 0 {
		goto hj
	}
	c5 = c3
hk:
	c6 = int32(uint32(c5) >> 2)
	if c6 != 0 {
		goto hl
	}
	ir = 0
hm:
	if c6 != 0 {
		goto hn
	}
	is = c5
ho:
	if O != 0 {
		goto hp
	}
	it = in | base.B2i32(cZ != io) | ip | iq | ir + base.B2i32(1 < uint32(is))
hq:
	iu = (cY^-1)&32 + ii + it
	iv = 1
	iw = ij - iv
	if iw != 0 {
		cX = cX + 4
		O = O - iv
		ii = iu
		ij = iw
		ik = cY
		goto g6
	}
	ix = iu
	goto g3
g7:
	cY = ik
	goto g8
g9:
	in = im
	goto ha
hb:
	c1 = c0
	goto hc
hd:
	ip = 8
	goto he
hf:
	c3 = c2
	goto hg
hh:
	iq = 4
	goto hi
hj:
	c5 = c4
	goto hk
hl:
	ir = 2
	goto hm
hn:
	is = c6
	goto ho
hp:
	it = il
	goto hq
g4:
	iy = ix
	goto g5
T:
	df = 0
	goto g
U:
	iB = iA
	goto V
W:
	c9 = c8
	goto X
Y:
	iC = 8
	goto Z
aa:
	db = da
	goto ab
ac:
	iD = 4
	goto ad
ae:
	dd = dc
	goto af
ag:
	iE = 2
	goto ah
ai:
	iF = de
	goto aj
ak:
	iG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 0 < iG {
		goto hr
	}
	iW = dg
hs:
	if dh != 0 {
		goto ht
	}
	iX = 0
hu:
	dB = iX
	goto h
hr:
	lQ = *(*int32)(unsafe.Add(a, uint32(w)))
	dj = lQ
	P = di
	iH = dg
	iI = iG
	iJ = dg
hv:
	if P != 0 {
		goto hw
	}
	dk = -1
hx:
	iK = 0
	iL = 16
	dl = *(*int32)(unsafe.Add(a, uint32(dj)))
	dm = int32(uint32(dl) >> (uint(iL) % 32))
	if dm != 0 {
		goto hy
	}
	iM = iK
hz:
	iN = 0
	if dm != 0 {
		goto hA
	}
	dn = dl
hB:
	do = int32(uint32(dn) >> 8)
	if do != 0 {
		goto hC
	}
	iO = iN
hD:
	if do != 0 {
		goto hE
	}
	dp = dn
hF:
	dq = int32(uint32(dp) >> 4)
	if dq != 0 {
		goto hG
	}
	iP = 0
hH:
	if dq != 0 {
		goto hI
	}
	dr = dp
hJ:
	ds = int32(uint32(dr) >> 2)
	if ds != 0 {
		goto hK
	}
	iQ = 0
hL:
	if ds != 0 {
		goto hM
	}
	iR = dr
hN:
	if P != 0 {
		goto hO
	}
	iS = iM | base.B2i32(dl != iN) | iO | iP | iQ + base.B2i32(1 < uint32(iR))
hP:
	iT = (dk^-1)&32 + iH + iS
	iU = 1
	iV = iI - iU
	if iV != 0 {
		dj = dj + 4
		P = P - iU
		iH = iT
		iI = iV
		iJ = dk
		goto hv
	}
	iW = iT
	goto hs
hw:
	dk = iJ
	goto hx
hy:
	iM = iL
	goto hz
hA:
	dn = dm
	goto hB
hC:
	iO = 8
	goto hD
hE:
	dp = do
	goto hF
hG:
	iP = 4
	goto hH
hI:
	dr = dq
	goto hJ
hK:
	iQ = 2
	goto hL
hM:
	iR = ds
	goto hN
hO:
	iS = iK
	goto hP
ht:
	iX = iW
	goto hu
al:
	dB = 0
	goto h
am:
	i0 = iZ
	goto an
ao:
	dv = du
	goto ap
aq:
	i1 = 8
	goto ar
as:
	dx = dw
	goto at
au:
	i2 = 4
	goto av
aw:
	dz = dy
	goto ax
ay:
	i3 = 2
	goto az
aA:
	i4 = dA
	goto aB
aC:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dC = 0
	dD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dE = dD - 1
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if lS&4 != 0 {
		goto hQ
	}
	if dD == 0 {
		goto hR
	}
	lU = *(*int32)(unsafe.Add(a, uint32(x)))
	dP = *(*int32)(unsafe.Add(a, uint32(lU+dE<<2)))
	jn = 0
	jo = 16
	dQ = int32(uint32(dP) >> (uint(jo) % 32))
	if dQ != 0 {
		goto hS
	}
	jp = jn
hT:
	if dQ != 0 {
		goto hU
	}
	dR = dP
hV:
	dS = int32(uint32(dR) >> 8)
	if dS != 0 {
		goto hW
	}
	jq = 0
hX:
	if dS != 0 {
		goto hY
	}
	dT = dR
hZ:
	dU = int32(uint32(dT) >> 4)
	if dU != 0 {
		goto h0
	}
	jr = 0
h1:
	if dU != 0 {
		goto h2
	}
	dV = dT
h3:
	dW = int32(uint32(dV) >> 2)
	if dW != 0 {
		goto h4
	}
	js = 0
h5:
	if dW != 0 {
		goto h6
	}
	jt = dV
h7:
	dX = dE<<5 | base.B2i32(dP != jn) | jp | jq | jr | js + base.B2i32(1 < uint32(jt))
u:
	if d < dX {
		goto d
	}
	if d == 0 {
		e = L
		goto b
	}
	ju = 3
	ek = int32(uint32(d)>>(uint(ju)%32))*ju + 44
	el = d
	em = 8704
	en = 827544388
	z = 0
	goto e
hQ:
	i5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 0 < i5 {
		goto h8
	}
	jl = dC
h9:
	if dD != 0 {
		goto ia
	}
	jm = 0
ib:
	dX = jm
	goto u
h8:
	lT = *(*int32)(unsafe.Add(a, uint32(x)))
	dF = lT
	Q = dE
	i6 = dC
	i7 = i5
	i8 = dC
ic:
	if Q != 0 {
		goto id
	}
	dG = -1
ie:
	i9 = 0
	ja = 16
	dH = *(*int32)(unsafe.Add(a, uint32(dF)))
	dI = int32(uint32(dH) >> (uint(ja) % 32))
	if dI != 0 {
		goto ig
	}
	jb = i9
ih:
	jc = 0
	if dI != 0 {
		goto ii
	}
	dJ = dH
ij:
	dK = int32(uint32(dJ) >> 8)
	if dK != 0 {
		goto ik
	}
	jd = jc
il:
	if dK != 0 {
		goto im
	}
	dL = dJ
in:
	dM = int32(uint32(dL) >> 4)
	if dM != 0 {
		goto io
	}
	je = 0
ip:
	if dM != 0 {
		goto iq
	}
	dN = dL
ir:
	dO = int32(uint32(dN) >> 2)
	if dO != 0 {
		goto is
	}
	jf = 0
it:
	if dO != 0 {
		goto iu
	}
	jg = dN
iv:
	if Q != 0 {
		goto iw
	}
	jh = jb | base.B2i32(dH != jc) | jd | je | jf + base.B2i32(1 < uint32(jg))
ix:
	ji = (dG^-1)&32 + i6 + jh
	jj = 1
	jk = i7 - jj
	if jk != 0 {
		dF = dF + 4
		Q = Q - jj
		i6 = ji
		i7 = jk
		i8 = dG
		goto ic
	}
	jl = ji
	goto h9
id:
	dG = i8
	goto ie
ig:
	jb = ja
	goto ih
ii:
	dJ = dI
	goto ij
ik:
	jd = 8
	goto il
im:
	dL = dK
	goto in
io:
	je = 4
	goto ip
iq:
	dN = dM
	goto ir
is:
	jf = 2
	goto it
iu:
	jg = dO
	goto iv
iw:
	jh = i9
	goto ix
ia:
	jm = jl
	goto ib
hR:
	dX = 0
	goto u
hS:
	jp = jo
	goto hT
hU:
	dR = dQ
	goto hV
hW:
	jq = 8
	goto hX
hY:
	dT = dS
	goto hZ
h0:
	jr = 4
	goto h1
h2:
	dV = dU
	goto h3
h4:
	js = 2
	goto h5
h6:
	jt = dW
	goto h7
aD:
	jv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 0 < jv {
		goto iy
	}
	jL = dY
iz:
	if dZ != 0 {
		goto iA
	}
	jM = 0
iB:
	ej = jM
	goto i
iy:
	lW = *(*int32)(unsafe.Add(a, uint32(y)))
	d1 = lW
	R = d0
	jw = dY
	jx = jv
	jy = dY
iC:
	if R != 0 {
		goto iD
	}
	d2 = -1
iE:
	jz = 0
	jA = 16
	d3 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d4 = int32(uint32(d3) >> (uint(jA) % 32))
	if d4 != 0 {
		goto iF
	}
	jB = jz
iG:
	jC = 0
	if d4 != 0 {
		goto iH
	}
	d5 = d3
iI:
	d6 = int32(uint32(d5) >> 8)
	if d6 != 0 {
		goto iJ
	}
	jD = jC
iK:
	if d6 != 0 {
		goto iL
	}
	d7 = d5
iM:
	d8 = int32(uint32(d7) >> 4)
	if d8 != 0 {
		goto iN
	}
	jE = 0
iO:
	if d8 != 0 {
		goto iP
	}
	d9 = d7
iQ:
	ea = int32(uint32(d9) >> 2)
	if ea != 0 {
		goto iR
	}
	jF = 0
iS:
	if ea != 0 {
		goto iT
	}
	jG = d9
iU:
	if R != 0 {
		goto iV
	}
	jH = jB | base.B2i32(d3 != jC) | jD | jE | jF + base.B2i32(1 < uint32(jG))
iW:
	jI = (d2^-1)&32 + jw + jH
	jJ = 1
	jK = jx - jJ
	if jK != 0 {
		d1 = d1 + 4
		R = R - jJ
		jw = jI
		jx = jK
		jy = d2
		goto iC
	}
	jL = jI
	goto iz
iD:
	d2 = jy
	goto iE
iF:
	jB = jA
	goto iG
iH:
	d5 = d4
	goto iI
iJ:
	jD = 8
	goto iK
iL:
	d7 = d6
	goto iM
iN:
	jE = 4
	goto iO
iP:
	d9 = d8
	goto iQ
iR:
	jF = 2
	goto iS
iT:
	jG = ea
	goto iU
iV:
	jH = jz
	goto iW
iA:
	jM = jL
	goto iB
aE:
	ej = 0
	goto i
aF:
	jP = jO
	goto aG
aH:
	ed = ec
	goto aI
aJ:
	jQ = 8
	goto aK
aL:
	ef = ee
	goto aM
aN:
	jR = 4
	goto aO
aP:
	eh = eg
	goto aQ
aR:
	jS = 2
	goto aS
aT:
	jT = ei
	goto aU
aW:
	ep = Fn15838(m, A, 8976176, 592)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	if ep != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = ep
		h = ep
		goto aX
	}
	e = -1
	goto b
aY:
	j0 = 7
	goto aZ
a0:
	f = Fn15519(m, l1)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l9 = Fn14336(m, l8)
	a = m.M
	B = base.I32_div_s(l9+7, int32(8))
	ma = *(*int32)(unsafe.Add(a, uint32(f)+16))
	mb = Fn14336(m, ma)
	a = m.M
	j1 = b + 28
	j2 = b + 20
	j3 = b + 24
	if j1 != 0 {
		goto iX
	}
iY:
	if j2 != 0 {
		goto iZ
	}
i0:
	if j3 != 0 {
		goto i1
	}
i2:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j4 = 1
	mg = Fn14352(m, mf, eq, 4, j4, j4)
	a = m.M
	mh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j5 = h + 20
	if B < 0 {
		goto i3
	}
	j6 = 1
	mi = Fn14352(m, mh, j5, B, j6, j6)
	a = m.M
i3:
	if z == 0 {
		goto l
	}
	j7 = b + 16
	j8 = b + 12
	if j7 != 0 {
		goto i4
	}
i5:
	if j8 != 0 {
		goto i6
	}
i7:
	j9 = b + 4
	ka = b + 8
	if j9 != 0 {
		goto i8
	}
i9:
	if b != 0 {
		goto ja
	}
jb:
	if ka != 0 {
		goto jc
	}
jd:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kb = j5 + B
	c = (mb + 15) >> 4
	if c < 0 {
		goto je
	}
	kc = 1
	mp = Fn14352(m, mo, kb, c, kc, kc)
	a = m.M
je:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kd = c + kb
	if c < 0 {
		goto jf
	}
	ke = 1
	mr = Fn14352(m, mq, kd, c, ke, ke)
	a = m.M
jf:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kf = c + kd
	if c < 0 {
		goto jg
	}
	kg = 1
	mt = Fn14352(m, ms, kf, c, kg, kg)
	a = m.M
jg:
	mu = *(*int32)(unsafe.Add(a, uint32(b)))
	kh = c + kf
	if c < 0 {
		goto jh
	}
	ki = 1
	mv = Fn14352(m, mu, kh, c, ki, ki)
	a = m.M
jh:
	mw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kj = c + kh
	if c < 0 {
		goto ji
	}
	kk = 1
	mx = Fn14352(m, mw, kj, c, kk, kk)
	a = m.M
ji:
	my = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B < 0 {
		goto jj
	}
	kl = 1
	mz = Fn14352(m, my, c+kj, B, kl, kl)
	a = m.M
jj:
	goto l
iX:
	mc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(j1))) = mc
	goto iY
iZ:
	md = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(j2))) = md
	goto i0
i1:
	me = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(j3))) = me
	goto i2
i4:
	mj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(j7))) = mj
	goto i5
i6:
	mk = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(j8))) = mk
	goto i7
i8:
	ml = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(j9))) = ml
	goto i9
ja:
	mm = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(b))) = mm
	goto jb
jc:
	mn = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(ka))) = mn
	goto jd
a1:
	mB = *(*int32)(unsafe.Add(a, uint32(er)+64))
	*(*int32)(unsafe.Add(a, uint32(km))) = mB
	goto a2
a3:
	mC = *(*int32)(unsafe.Add(a, uint32(er)+68))
	*(*int32)(unsafe.Add(a, uint32(kn))) = mC
	goto a4
a5:
	ko = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 0 < ko {
		goto jk
	}
	kE = es
jl:
	if et != 0 {
		goto jm
	}
	kF = 0
jn:
	eN = kF
	goto j
jk:
	mE = *(*int32)(unsafe.Add(a, uint32(D)))
	ev = mE
	S = eu
	kp = es
	kq = ko
	kr = es
jo:
	if S != 0 {
		goto jp
	}
	ew = -1
jq:
	ks = 0
	kt = 16
	ex = *(*int32)(unsafe.Add(a, uint32(ev)))
	ey = int32(uint32(ex) >> (uint(kt) % 32))
	if ey != 0 {
		goto jr
	}
	ku = ks
js:
	kv = 0
	if ey != 0 {
		goto jt
	}
	ez = ex
ju:
	eA = int32(uint32(ez) >> 8)
	if eA != 0 {
		goto jv
	}
	kw = kv
jw:
	if eA != 0 {
		goto jx
	}
	eB = ez
jy:
	eC = int32(uint32(eB) >> 4)
	if eC != 0 {
		goto jz
	}
	kx = 0
jA:
	if eC != 0 {
		goto jB
	}
	eD = eB
jC:
	eE = int32(uint32(eD) >> 2)
	if eE != 0 {
		goto jD
	}
	ky = 0
jE:
	if eE != 0 {
		goto jF
	}
	kz = eD
jG:
	if S != 0 {
		goto jH
	}
	kA = ku | base.B2i32(ex != kv) | kw | kx | ky + base.B2i32(1 < uint32(kz))
jI:
	kB = (ew^-1)&32 + kp + kA
	kC = 1
	kD = kq - kC
	if kD != 0 {
		ev = ev + 4
		S = S - kC
		kp = kB
		kq = kD
		kr = ew
		goto jo
	}
	kE = kB
	goto jl
jp:
	ew = kr
	goto jq
jr:
	ku = kt
	goto js
jt:
	ez = ey
	goto ju
jv:
	kw = 8
	goto jw
jx:
	eB = eA
	goto jy
jz:
	kx = 4
	goto jA
jB:
	eD = eC
	goto jC
jD:
	ky = 2
	goto jE
jF:
	kz = eE
	goto jG
jH:
	kA = ks
	goto jI
jm:
	kF = kE
	goto jn
a6:
	eN = 0
	goto j
a7:
	kI = kH
	goto a8
a9:
	eH = eG
	goto ba
bb:
	kJ = 8
	goto bc
bd:
	eJ = eI
	goto be
bf:
	kK = 4
	goto bg
bh:
	eL = eK
	goto bi
bj:
	kL = 2
	goto bk
bl:
	kM = eM
	goto bm
bp:
	kT = b + 12
	goto bq
br:
	T = 20
	goto bs
	goto k
}
func Fn18662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, al, b, H, g, e, c, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, I, aJ int32
	var J, aK, aL, aM, d, K, L, p, N, aN, h, aO, aP, aQ, q, u int32
	var aR, v, aS, O, P, aT, Q, w, x, aU, aV, y, aW, aX, aY, aZ int32
	var r, R, a0, a1, S, a2, a3, T, a4, U, V, a5, a6, W, a7, a8 int32
	var a9, ba, s, X, bb, bc, bd, z, be, bf, bg, A, B, C, Y, i int32
	var j, D, E, bh, bi, Z, aa, bj, bk, bl, ab, k, l, F, ac, ad int32
	var bm, ae, bn, bo, G, t, af, ag, ah, bp, bq, br, bs, ai, aj, ak int32
	var f int32
	var n int64
	o = 0
	al = m.G0
	b = al - 160
	m.G0 = b
	if l0 == o {
		goto c
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	if l1 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H == 0 {
		goto e
	}
	g = l1
	e = H
	c = o
i:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch am - 100 {
	case 0:
		goto j
	default:
		d = c
	case 12:
		goto k
	case 15:
		goto l
	}
b:
	K = g + 20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		g = K
		e = L
		c = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	p = *(*int32)(unsafe.Add(a, uint32(b)+120))
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	h = aN
n:
	if p == 0 {
		s = d
		goto f
	}
	aO = Fn15941(m, p, b - -64)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	q = aQ
	u = 9201829
o:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	v = Fn15801(m, aR)
	a = m.M
	aS = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	O = Fn15801(m, aS)
	a = m.M
	if v != O {
		Q = O
		goto p
	}
	P = 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aT != 0 {
		q = q + P
		u = u + P
		goto o
	}
	Q = v
p:
	if v-Q == 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15487(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	R = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a0 = Fn17077(m, l0+4, r, r, p, R, 9128487, r, h)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto c
	}
	S = R
r:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	a2 = Fn17074(m, b+96, p, S, h)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if T == 0 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = 1
	V = int32(uint32(a4)>>(uint(U)%32)) & U
t:
	if V != 0 {
		goto u
	}
	Fn17071(m, b+96)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	s = d
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if X != 0 {
		goto v
	}
w:
	if s <= 0 {
		f = 1
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = b - -64
	B = b + 132
	C = b + 96
	Y = s
	i = bg
	j = o
x:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = D
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	E = *(*int32)(unsafe.Add(a, uint32(B)))
	bh = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bh == D {
		k = i
		l = j
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if bi == 0 {
		k = i
		l = j
		goto g
	}
	Z = j << 2
	aa = b - -64 + Z
	bj = Fn15943(m, E, Z+(b+96), aa)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = i + bl
	if uint32(ab) < uint32(i) {
		goto c
	}
	k = ab
	l = j + 1
g:
	F = 4
	ac = Y - 1
	if ac != 0 {
		A = A + F
		B = B + F
		C = C + F
		Y = ac
		i = k
		j = l
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == ad {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = Fn15842(m, bm, ad, k, 8983710, 405)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ae == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae
	if l <= 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = b + 96
	t = b - -64
	af = bo
	ag = l
y:
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if ah != 0 {
		goto z
	}
A:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	ai = br + bs
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai
	aj = 4
	ak = ag - 1
	if ak != 0 {
		G = G + aj
		t = t + aj
		af = ai
		ag = ak
		goto y
	}
h:
	f = 1
d:
	m.G0 = b + 160
	return f
c:
	f = 0
	goto d
e:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ba != 0 {
	}
	s = o
	goto f
l:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aC != 101 {
		d = c
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	switch aD - 99 {
	case 0:
		goto B
	default:
		d = c
		goto b
	case 2:
		goto C
	}
k:
	ax = Fn27948(m, 8549525, e+1)
	a = m.M
	if ax != 0 {
		d = c
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ay != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	d = c
	goto b
j:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if an != 105 {
		d = c
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if ao != 103 {
		d = c
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if ap != 101 {
		d = c
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aq != 115 {
		d = c
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ar != 116 {
		d = c
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if as != 0 {
		d = c
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
		d = c
		goto b
	}
	Fn14959(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn14960(m, 8966334, 102, 8611771)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		f = 0
		goto d
	}
a:
	return 0
D:
	Fn14959(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14960(m, 8966334, 144, 8611771)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	Fn14961(m, 57, 252, 8908320, b+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = 0
	goto d
C:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if I != 100 {
		goto E
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	J = aJ
F:
	if J != 0 {
		d = c
		goto b
	}
	if 6 <= c {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+132+c<<2))) = g
	d = c + 1
	goto b
B:
	aE = Fn27948(m, 8483569, e+3)
	a = m.M
	if aE != 0 {
		d = c
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aF == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
		d = c
		goto b
	}
	Fn14959(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14960(m, 8966334, 163, 8611771)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn14961(m, 57, 252, 8908320, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f = 0
	goto d
E:
	J = 100 - I
	goto F
G:
	Fn14959(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn14960(m, 8966334, 174, 8611771)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Fn14961(m, 57, 126, 8546408, b+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
m:
	h = 0
	goto n
q:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aU = Fn17077(m, l0+4, w, w, w, x, 9128487, 9175069, h)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto c
	}
	y = 0
	aW = Fn17077(m, l0+8, y, y, y, x, 9128487, 9201853, h)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto c
	}
	S = x
	goto r
s:
	V = 0
	goto t
u:
	Fn14959(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn14960(m, 8983710, 348, 8529565)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	W = 0
	Fn14961(m, 57, 183, W, W)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn17071(m, b+96)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	f = 0
	goto d
v:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15843(m, bb, bc, 8983710, 364)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	be = Fn15926(m, X, l0+12, z, l0+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		f = z
		goto d
	}
	goto w
z:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	base.MemoryCopy(m, bp+af, bq, ah)
	goto A
}
func Fn18749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b6, u, at, au, b7, b8, b9, ca, cb, cc, av, cd, v, ce, cf int32
	var c, cg, h, aw, ch, ci, cj, ck, cl, cm, ax, ay, az, aA, cn, g int32
	var co, cp, e, aB, w, cq, aC, cr, cs, ct, cu, aD, cv, cw, cx, aE int32
	var cy, cz, b, cA, cB, x, cC, p, cD, cE, aF, cF, cG, aG, cH, cI int32
	var cJ, aH, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, X, aI, aJ, c5, aK, c6, aL, c7, aM int32
	var c8, aN, c9, aO, da, aP, db, aQ, dc, aR, dd, aS, de, aT, df, aU int32
	var dg, aV, dh, aW, di, aX, dj, aY, dk, aZ, dl, a0, dm, dn, a1, a2 int32
	var Y, a3, do, y, Z, dp, a4, dq, dr, ds, aa, dt, a5, a6, du, a7 int32
	var ab, dv, z, a8, A, ac, ad, a9, ba, dw, dx, ae, af, ag, bb, dy int32
	var dz, ah, dA, dB, bc, bd, dC, B, be, dD, C, bf, bg, dE, dF, dG int32
	var dH, ai, dI, bh, bi, aj, dJ, bj, d, l, dK, dL, dM, dN, bk, dO int32
	var dP, dQ, bl, dR, q, D, j, bm, f, dS, dT, dU, bn, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, ak, al, d4, am, an, d5, n int32
	var bo, o, ao, bp, r, bq, s, br, bs, E, bt, bu, F, bv, bw, G int64
	var bx, by, H, bz, bA, I, bB, bC, J, bD, bE, K, bF, bG, L, bH int64
	var bI, N, bJ, bK, O, bL, bM, P, bN, bO, Q, bP, bQ, R, bR, bS int64
	var S, bT, bU, ap, bV, i, aq, t, bW, bX, bY, T, ar, bZ, b0, b1 int64
	var U, b2, V, b3, b4, W, b5, as, d6 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk
	_, _, _, _ = dl, dm, dn, dL
	k = 0
	b6 = m.G0
	u = b6 - 16
	m.G0 = u
	if l0 == k {
		n = k
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 3
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ce == 0 {
		aj = at
		goto j
	}
k:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn15175(m, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if c == 0 {
		n = k
		goto d
	}
	h = c + 8
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aw != 0 {
		goto u
	}
v:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cl = Fn15694(m, h, cj, ck)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ax != -1 {
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if az == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = az
e:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aA != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	g = Fn14376(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if g != 0 {
		goto z
	}
A:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cp&4 != 0 {
		goto B
	}
	bi = 1
C:
	D = g
	j = h
	bm = bi
	f = c
D:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if dS&3 != 0 {
		goto E
	}
F:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = d1 & -61441
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = d3 | d2
	am = D
	an = f
m:
	Fn14377(m, am)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	n = an
d:
	m.G0 = u + 16
	return n
f:
	Fn15176(m, al)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	am = ak
	an = 0
	goto m
j:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aj - 1126 {
	case 0:
		bj = 23445328
		goto n
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto K
	case 86:
		goto L
	case 87:
		goto M
	case 88:
		goto N
	case 89:
		goto O
	case 90:
		goto P
	case 91:
		goto Q
	default:
	}
	switch aj - 1 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
	}
K:
	d = 0
c:
	if d != 0 {
		goto U
	}
	Fn14959(m)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	Fn14960(m, 8977143, 47, 8420404)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bl = 0
	Fn14961(m, 5, 114, bl, bl)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	q = 0
o:
	if q == 0 {
		n = k
		goto d
	}
	D = 0
	j = q + 8
	bm = 1
	f = q
	goto D
t:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 4 <= uint32(au) {
		goto V
	}
	if au != 3 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cb != 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = base.I32_rotl(cc, int32(22)) - 2
	if uint32(av) <= 6 {
		goto W
	}
	v = 0
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	if v == 0 {
		n = k
		goto d
	}
	aj = v
	goto j
V:
	Fn14959(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn14960(m, 8975895, 772, 8687427)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	Fn14961(m, 57, 786691, 8956753, u)
	a = m.M
	ca = m.ExcPending
	if ca == 0 {
		n = k
		goto d
	}
a:
	return 0
W:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[89]))))
	v = cd
	goto X
l:
	ak = 0
	al = c
	goto f
u:
	ch = Fn15699(m, h, aw)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		goto l
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ay == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ay
	goto e
x:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cn
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = aA
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 13024
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	goto A
B:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aB == 0 {
		goto Y
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dD = m.G0
	C = dD - 16
	m.G0 = C
	bf = c + 8
	bg = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if aB == 1 {
		goto Z
	}
	dG = Fn15707(m, bg, bf, 1, e, be, C+12, g)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ai = dG
aa:
	if 0 < ai {
		goto ab
	}
ac:
	m.G0 = C + 16
	bh = ai
ad:
	if bh <= 0 {
		goto ae
	}
	bi = 0
	goto C
Y:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aC = *(*int32)(unsafe.Add(a, uint32(cq)+32))
	if aC != 0 {
		goto af
	}
	if 10001 <= e {
		goto ag
	}
	if e <= 511 {
		goto ah
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b = Fn14312(m, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	Fn14317(m, b)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	x = Fn14319(m, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	p = Fn14319(m, b)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cE == 0 {
		goto ai
	}
aj:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cG == 0 {
		goto ak
	}
al:
	if w <= 1 {
		goto am
	}
	switch w - 2 {
	case 0:
		goto an
	default:
	case 3:
		goto ao
	}
	cT = Fn14348(m, x, 12)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		goto b
	}
	cV = Fn14348(m, p, 11)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == 0 {
		goto b
	}
p:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cY = Fn15157(m, cX, e, 1, x, p, g, b)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 0 {
		goto b
	}
	c0 = Fn15156(m, g, 3, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == 0 {
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c3 = Fn14348(m, c2, w)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto b
	}
	X = base.I32_rotl(e-2048, int32(23))
	if base.B2i32(uint32(X) <= 26)&(int32(base.Ui32(int32(67115285))>>(uint(X)%32))&1) == 0 {
		goto ap
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[90]))))
	y = do
g:
	Z = 1
	dp = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dp + Z
	a4 = y&65535&65535<<(uint(Z)%32) + 24
	dq = base.I32_rem_u_s(a4, int32(25))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a4 - dq
	a5 = Z
aq:
	if b != 0 {
		goto ar
	}
q:
	Fn14316(m, b)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	B = a5
h:
	bh = B
	goto ad
af:
	cr = m.T0[aC].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, e, w, g)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	B = cr
	goto h
ag:
	Fn14959(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn14960(m, 8979730, 164, 8529040)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aD = 0
	Fn14961(m, 5, 103, aD, aD)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	B = 0
	goto h
ah:
	Fn14959(m)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn14960(m, 8979730, 169, 8529040)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aE = 0
	Fn14961(m, 5, 126, aE, aE)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	B = 0
	goto h
b:
	Fn14959(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	Fn14960(m, 8979730, 231, 8529040)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aa = 0
	Fn14961(m, 5, 524291, aa, aa)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	a5 = aa
	goto aq
ai:
	aF = Fn14340(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	if aF == 0 {
		goto b
	}
	goto aj
ak:
	aG = Fn14340(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aG
	if aG == 0 {
		goto b
	}
	goto al
am:
	Fn14959(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn14960(m, 8979730, 189, 8529040)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aH = 0
	Fn14961(m, 5, 101, aH, aH)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
ao:
	cP = Fn14348(m, x, 60)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		goto b
	}
	cR = Fn14348(m, p, 59)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR != 0 {
		goto p
	}
	goto b
an:
	cL = Fn14348(m, x, 24)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		goto b
	}
	cN = Fn14348(m, p, 23)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		goto b
	}
	goto p
ap:
	if 687736 < e {
		y = 1200
		goto g
	}
	if e < 8 {
		y = 0
		goto g
	}
	bo = base.I64_extend_i32_u(e) * 181704
	o = bo
	aI = 0
as:
	aJ = aI + 262144
	ao = int64(uint64(o) >> 1)
	if 1048575 < uint64(o) {
		o = ao
		aI = aJ
		goto as
	}
	c5 = base.B2i32(741455 < uint64(o))
	if 741455 < uint64(o) {
		goto at
	}
	aK = 0
au:
	if 741455 < uint64(o) {
		goto av
	}
	bp = 18
aw:
	r = int64(uint64(ao*ao) >> (uint(bp) % 64))
	c6 = base.B2i32(370727 < uint64(r))
	if 370727 < uint64(r) {
		goto ax
	}
	aL = 0
ay:
	if 370727 < uint64(r) {
		goto az
	}
	bq = 18
aA:
	s = int64(uint64(r*r) >> (uint(bq) % 64))
	c7 = base.B2i32(370727 < uint64(s))
	if 370727 < uint64(s) {
		goto aB
	}
	aM = 0
aC:
	if 370727 < uint64(s) {
		goto aD
	}
	br = 18
aE:
	bs = int64(uint64(s*s) >> (uint(br) % 64))
	E = bs * bs
	c8 = base.B2i32(137438953471 < uint64(E))
	if 137438953471 < uint64(E) {
		goto aF
	}
	aN = 0
aG:
	if 137438953471 < uint64(E) {
		goto aH
	}
	bt = 18
aI:
	bu = int64(uint64(E) >> (uint(bt) % 64))
	F = bu * bu
	c9 = base.B2i32(137438953471 < uint64(F))
	if 137438953471 < uint64(F) {
		goto aJ
	}
	aO = 0
aK:
	if 137438953471 < uint64(F) {
		goto aL
	}
	bv = 18
aM:
	bw = int64(uint64(F) >> (uint(bv) % 64))
	G = bw * bw
	da = base.B2i32(137438953471 < uint64(G))
	if 137438953471 < uint64(G) {
		goto aN
	}
	aP = 0
aO:
	if 137438953471 < uint64(G) {
		goto aP
	}
	bx = 18
aQ:
	by = int64(uint64(G) >> (uint(bx) % 64))
	H = by * by
	db = base.B2i32(137438953471 < uint64(H))
	if 137438953471 < uint64(H) {
		goto aR
	}
	aQ = 0
aS:
	if 137438953471 < uint64(H) {
		goto aT
	}
	bz = 18
aU:
	bA = int64(uint64(H) >> (uint(bz) % 64))
	I = bA * bA
	dc = base.B2i32(137438953471 < uint64(I))
	if 137438953471 < uint64(I) {
		goto aV
	}
	aR = 0
aW:
	if 137438953471 < uint64(I) {
		goto aX
	}
	bB = 18
aY:
	bC = int64(uint64(I) >> (uint(bB) % 64))
	J = bC * bC
	dd = base.B2i32(137438953471 < uint64(J))
	if 137438953471 < uint64(J) {
		goto aZ
	}
	aS = 0
a0:
	if 137438953471 < uint64(J) {
		goto a1
	}
	bD = 18
a2:
	bE = int64(uint64(J) >> (uint(bD) % 64))
	K = bE * bE
	de = base.B2i32(137438953471 < uint64(K))
	if 137438953471 < uint64(K) {
		goto a3
	}
	aT = 0
a4:
	if 137438953471 < uint64(K) {
		goto a5
	}
	bF = 18
a6:
	bG = int64(uint64(K) >> (uint(bF) % 64))
	L = bG * bG
	df = base.B2i32(137438953471 < uint64(L))
	if 137438953471 < uint64(L) {
		goto a7
	}
	aU = 0
a8:
	if 137438953471 < uint64(L) {
		goto a9
	}
	bH = 18
ba:
	bI = int64(uint64(L) >> (uint(bH) % 64))
	N = bI * bI
	dg = base.B2i32(137438953471 < uint64(N))
	if 137438953471 < uint64(N) {
		goto bb
	}
	aV = 0
bc:
	if 137438953471 < uint64(N) {
		goto bd
	}
	bJ = 18
be:
	bK = int64(uint64(N) >> (uint(bJ) % 64))
	O = bK * bK
	dh = base.B2i32(137438953471 < uint64(O))
	if 137438953471 < uint64(O) {
		goto bf
	}
	aW = 0
bg:
	if 137438953471 < uint64(O) {
		goto bh
	}
	bL = 18
bi:
	bM = int64(uint64(O) >> (uint(bL) % 64))
	P = bM * bM
	di = base.B2i32(137438953471 < uint64(P))
	if 137438953471 < uint64(P) {
		goto bj
	}
	aX = 0
bk:
	if 137438953471 < uint64(P) {
		goto bl
	}
	bN = 18
bm:
	bO = int64(uint64(P) >> (uint(bN) % 64))
	Q = bO * bO
	dj = base.B2i32(137438953471 < uint64(Q))
	if 137438953471 < uint64(Q) {
		goto bn
	}
	aY = 0
bo:
	if 137438953471 < uint64(Q) {
		goto bp
	}
	bP = 18
bq:
	bQ = int64(uint64(Q) >> (uint(bP) % 64))
	R = bQ * bQ
	dk = base.B2i32(137438953471 < uint64(R))
	if 137438953471 < uint64(R) {
		goto br
	}
	aZ = 0
bs:
	if 137438953471 < uint64(R) {
		goto bt
	}
	bR = 18
bu:
	bS = int64(uint64(R) >> (uint(bR) % 64))
	S = bS * bS
	dl = base.B2i32(137438953471 < uint64(S))
	if 137438953471 < uint64(S) {
		goto bv
	}
	a0 = 0
bw:
	if 137438953471 < uint64(S) {
		goto bx
	}
	bT = 18
by:
	bU = int64(uint64(S) >> (uint(bT) % 64))
	ap = 18
	bV = base.I64_div_u_s(base.I64_extend_i32_u(aJ|(aK|aL|aM|aN|aO|aP)+aQ+aR+aS+aT+aU+aV+aW+aX+aY+aZ+a0+base.B2i32(137438953471 < uint64(bU*bU)))<<(uint(ap)%64), int64(378193))
	i = 63
	aq = 0
	t = int64(uint64(int64(uint64(bV*bo)>>(uint(ap)%64))*bV) >> (uint(ap) % 64))
bz:
	bW = 1
	bX = aq << (uint(bW) % 64)
	bY = bX | bW
	T = aq * bY * 6
	dm = base.B2i32(uint64(T) < uint64(int64(uint64(t)>>(uint(i)%64))))
	if uint64(T) < uint64(int64(uint64(t)>>(uint(i)%64))) {
		goto bA
	}
	ar = bX
bB:
	bZ = 1
	b0 = ar << (uint(bZ) % 64)
	b1 = b0 | bZ
	U = ar * b1 * 6
	b2 = -1
	V = i - 3
	b3 = 0
	if uint64(T) < uint64(int64(uint64(t)>>(uint(i)%64))) {
		goto bC
	}
	b4 = b3
bD:
	W = b4 + t
	dn = base.B2i32(uint64(U) < uint64(int64(uint64(W)>>(uint(V)%64))))
	if uint64(U) < uint64(int64(uint64(W)>>(uint(V)%64))) {
		goto bE
	}
	b5 = b3
bF:
	if uint64(U) < uint64(int64(uint64(W)>>(uint(V)%64))) {
		goto bG
	}
	as = b0
bH:
	if 5 < i {
		i = i - 6
		aq = as
		t = b5 + W
		goto bz
	}
	d6 = base.I64_div_u_s(int64(uint64(as*2064801792)>>18)-1229455, int64(181704))
	a1 = (base.I32_wrap_i64(d6) + 4) & 65528
	if uint32(e) < 15361 {
		goto bI
	}
	a2 = 1200
bJ:
	if uint32(e) < 7681 {
		goto bK
	}
	Y = a2
bL:
	if uint32(a1) < uint32(Y) {
		goto bM
	}
	a3 = Y
bN:
	y = a3
	goto g
at:
	aK = 131072
	goto au
av:
	bp = 19
	goto aw
ax:
	aL = 65536
	goto ay
az:
	bq = 19
	goto aA
aB:
	aM = 32768
	goto aC
aD:
	br = 19
	goto aE
aF:
	aN = 16384
	goto aG
aH:
	bt = 19
	goto aI
aJ:
	aO = 8192
	goto aK
aL:
	bv = 19
	goto aM
aN:
	aP = 4096
	goto aO
aP:
	bx = 19
	goto aQ
aR:
	aQ = 2048
	goto aS
aT:
	bz = 19
	goto aU
aV:
	aR = 1024
	goto aW
aX:
	bB = 19
	goto aY
aZ:
	aS = 512
	goto a0
a1:
	bD = 19
	goto a2
a3:
	aT = 256
	goto a4
a5:
	bF = 19
	goto a6
a7:
	aU = 128
	goto a8
a9:
	bH = 19
	goto ba
bb:
	aV = 64
	goto bc
bd:
	bJ = 19
	goto be
bf:
	aW = 32
	goto bg
bh:
	bL = 19
	goto bi
bj:
	aX = 16
	goto bk
bl:
	bN = 19
	goto bm
bn:
	aY = 8
	goto bo
bp:
	bP = 19
	goto bq
br:
	aZ = 4
	goto bs
bt:
	bR = 19
	goto bu
bv:
	a0 = 2
	goto bw
bx:
	bT = 19
	goto by
bA:
	ar = bY
	goto bB
bC:
	b4 = (T ^ b2) << (uint(i) % 64)
	goto bD
bE:
	b5 = (U ^ b2) << (uint(V) % 64)
	goto bF
bG:
	as = b1
	goto bH
bI:
	a2 = 256
	goto bJ
bK:
	Y = 192
	goto bL
bM:
	a3 = a1
	goto bN
ar:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a6 != 0 {
		goto bO
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a7 = du - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a7
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(dv+a7<<2)))
	if uint32(ab) <= uint32(z) {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = ab - z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8 - A
	ac = 1
	ad = (a8 - ac) & 15
	if A&ac == 0 {
		ae = A
		af = ad
		goto s
	}
	a9 = 1
	ba = A - a9
	if ad != 0 {
		ae = ba
		af = ad - a9
		goto s
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dx
	ae = ba
	af = 15
s:
	if ab == z+ac {
		goto r
	}
	ag = af
	bb = ae
bP:
	if ag == 0 {
		goto bQ
	}
	ah = ag - 1
bR:
	if ah != 0 {
		goto bS
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dB
	bc = 15
bT:
	bd = bb - 2
	if bd != 0 {
		ag = bc
		bb = bd
		goto bP
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	goto q
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6 - 1
	goto q
bQ:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dz
	ah = 15
	goto bR
bS:
	bc = ah - 1
	goto bT
Z:
	dE = Fn15708(m, bg, bf, e, be, C+12, g)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ai = dE
	goto aa
ab:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dI + 1
	goto ac
ae:
	ak = g
	al = c
	goto f
n:
	d = bj
	goto c
T:
	bj = 23445692
	goto n
S:
	d = 23445664
	goto c
R:
	d = 23445636
	goto c
Q:
	d = 23445608
	goto c
P:
	d = 23445580
	goto c
O:
	d = 23445552
	goto c
N:
	d = 23445524
	goto c
M:
	d = 23445496
	goto c
L:
	d = 23445468
	goto c
J:
	d = 23445440
	goto c
I:
	d = 23445412
	goto c
H:
	d = 23445384
	goto c
G:
	d = 23445356
	goto c
U:
	l = Fn15175(m, dJ)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if l == 0 {
		q = 0
		goto o
	}
	dL = Fn15684(m, l+8, d)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if d == 0 {
		goto bU
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = dN
bV:
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = bk
	dO = *(*int32)(unsafe.Add(a, uint32(l)+108))
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = dO + 1
	q = l
	goto o
bU:
	bk = 0
	goto bV
i:
	if bm == 0 {
		am = D
		an = f
		goto m
	}
	ak = D
	al = f
	goto f
E:
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	if dT == 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dU == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < bn {
		goto bW
	}
bX:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if dW == 1 {
		goto bY
	}
	dY = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = dY & -5
bZ:
	dZ = Fn15167(m, f)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ <= 0 {
		goto i
	}
	goto F
bW:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bn
	dV = *(*int32)(unsafe.Add(a, uint32(f)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = dV + 1
	goto bX
bY:
	dX = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = dX | 4
	goto bZ
}
func Fn18782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, am, I, Q, R, G, H, g, h, i, j, k, l, n, o, p int32
	var q, r, s, t, u, v, an, ao, ap, S, aq, ar, as, at, T, au int32
	var U, V, av, N, W, aw, X, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, Y, aJ, Z, b, c, d, e, f, w, x, y, z, A int32
	var B, C, D, E, F, aa, ab, ac, aK, ad, aL, aM, ae, af, aN, aO int32
	var aP, aQ, aR, O, aS, aT, aU, aV, aW, aX, aY, aZ, ag, a0, a1, P int32
	var a2, a3, a4, a5, ah, ai, aj, a6, a7, ak, a8, a9, al, ba, bb, K int32
	var bc, bd, be, L int32
	J = 0
	am = m.G0
	I = am - 96
	m.G0 = I
	if l0 == J {
		goto k
	}
	Q = 0
	base.MemoryFill(m, I+4, Q, int32(84))
	if l1 == Q {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R == 0 {
		goto e
	}
	G = l1
	H = R
	g = J
	h = J
	i = J
	j = J
	k = J
	l = J
	n = J
	o = J
	p = J
	q = J
	r = J
	s = J
	t = J
	u = J
	v = J
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	switch an - 98 {
	case 0:
		goto m
	default:
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
	case 2:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 8:
		goto q
	case 11:
		goto r
	case 14:
		goto s
	case 15:
		goto t
	case 17:
		goto u
	}
a:
	aa = G + 20
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != 0 {
		G = aa
		H = ab
		g = b
		h = c
		i = d
		j = e
		k = f
		l = w
		n = x
		o = y
		p = z
		q = A
		r = B
		s = C
		t = D
		u = E
		v = F
		goto l
	}
	if b == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ac == 0 {
		goto v
	}
	aK = Fn14336(m, ac)
	a = m.M
	ad = aK
w:
	aL = Fn15909(m, b, ad)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	if aL != 0 {
		goto f
	}
	L = 0
d:
	m.G0 = I + 96
	return L
k:
	L = 0
	goto d
b:
	Fn14959(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	Fn14960(m, 8964647, K, 8614739)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	Fn14961(m, 57, 252, 8908320, I)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	L = 0
	goto d
e:
	P = 0
	a2 = Fn15701(m, l0+8, 0, I+4)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	if a2 == 0 {
		L = P
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+80))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+84))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(I)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = ah
	ai = I + 88
	aj = I + 92
	if ai != 0 {
		goto x
	}
y:
	if aj != 0 {
		goto z
	}
A:
	ak = *(*int32)(unsafe.Add(a, uint32(I)+92))
	if ak != 0 {
		goto B
	}
C:
	al = *(*int32)(unsafe.Add(a, uint32(I)+88))
	if al != 0 {
		goto D
	}
g:
	L = 1
	goto d
u:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if ay != 101 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	switch az - 99 {
	case 0:
		goto E
	default:
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	case 2:
		goto F
	}
t:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if ax != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	if u != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	b = g
	c = h
	d = i
	e = j
	f = k
	w = l
	x = n
	y = o
	z = p
	A = q
	B = r
	C = s
	D = t
	E = G
	F = v
	goto a
s:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	switch T - 99 {
	case 0:
		goto H
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17:
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	case 15:
		goto I
	case 18:
		goto J
	default:
	}
	if T != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	if q == 0 {
		goto K
	}
	K = 186
	goto b
r:
	at = Fn27948(m, 8772980, H+1)
	a = m.M
	if at != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	if i != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I)+68)) = G
	b = g
	c = h
	d = G
	e = j
	f = k
	w = l
	x = n
	y = o
	z = p
	A = q
	B = r
	C = s
	D = t
	E = u
	F = v
	goto a
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if as != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	if p != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = G
	b = g
	c = h
	d = i
	e = j
	f = k
	w = l
	x = n
	y = o
	z = G
	A = q
	B = r
	C = s
	D = t
	E = u
	F = v
	goto a
p:
	ar = Fn27948(m, 8418649, H+1)
	a = m.M
	if ar != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	if o != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = G
	b = g
	c = h
	d = i
	e = j
	f = k
	w = l
	x = n
	y = G
	z = p
	A = q
	B = r
	C = s
	D = t
	E = u
	F = v
	goto a
o:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if S != 0 {
		goto O
	}
	if n != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = G
	b = g
	c = h
	d = i
	e = j
	f = k
	w = l
	x = G
	y = o
	z = p
	A = q
	B = r
	C = s
	D = t
	E = u
	F = v
	goto a
n:
	ap = Fn27948(m, 8445177, H+1)
	a = m.M
	if ap != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	if h != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = G
	b = g
	c = G
	d = i
	e = j
	f = k
	w = l
	x = n
	y = o
	z = p
	A = q
	B = r
	C = s
	D = t
	E = u
	F = v
	goto a
m:
	ao = Fn27948(m, 8507876, H+1)
	a = m.M
	if ao != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(I)+60)) = G
		b = G
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	K = 70
	goto b
Q:
	K = 81
	goto b
O:
	if S != 105 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	aq = Fn27948(m, 8418950, H+2)
	a = m.M
	if aq != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(I)+20)) = G
		b = g
		c = h
		d = i
		e = j
		f = k
		w = G
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	K = 96
	goto b
P:
	K = 105
	goto b
N:
	K = 116
	goto b
M:
	K = 129
	goto b
L:
	K = 140
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	b = g
	c = h
	d = i
	e = j
	f = k
	w = l
	x = n
	y = o
	z = p
	A = G
	B = r
	C = s
	D = t
	E = u
	F = v
	goto a
J:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if W != 98 {
		goto R
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3)))
	X = aw
S:
	if X != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	if t != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I)+84)) = G
	b = g
	c = h
	d = i
	e = j
	f = k
	w = l
	x = n
	y = o
	z = p
	A = q
	B = r
	C = s
	D = G
	E = u
	F = v
	goto a
I:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if U != 105 {
		goto U
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3)))
	if V != 118 {
		goto V
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	N = av
h:
	if N != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	if s != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I)+80)) = G
	b = g
	c = h
	d = i
	e = j
	f = k
	w = l
	x = n
	y = o
	z = p
	A = q
	B = r
	C = G
	D = t
	E = u
	F = v
	goto a
H:
	au = Fn27948(m, 8598537, H+2)
	a = m.M
	if au != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(I)+24)) = G
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = G
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	K = 155
	goto b
U:
	N = 105 - U
	goto h
V:
	N = 118 - V
	goto h
W:
	K = 166
	goto b
R:
	X = 98 - W
	goto S
T:
	K = 177
	goto b
G:
	K = 199
	goto b
F:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3)))
	if Y != 100 {
		goto X
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	Z = aJ
Y:
	if Z != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	if v != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = G
	b = g
	c = h
	d = i
	e = j
	f = k
	w = l
	x = n
	y = o
	z = p
	A = q
	B = r
	C = s
	D = t
	E = u
	F = G
	goto a
E:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3)))
	if aA != 117 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if aB != 114 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	if aC != 105 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(H)+6)))
	if aD != 116 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(H)+7)))
	if aE != 121 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if aF != 45 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	switch aG - 98 {
	case 0:
		goto aa
	case 1:
	default:
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	aI = Fn27948(m, 8398961, H+10)
	a = m.M
	if aI != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	if k != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(I)+72)) = G
	b = g
	c = h
	d = i
	e = j
	f = G
	w = l
	x = n
	y = o
	z = p
	A = q
	B = r
	C = s
	D = t
	E = u
	F = v
	goto a
aa:
	aH = Fn27948(m, 8507876, H+10)
	a = m.M
	if aH != 0 {
		b = g
		c = h
		d = i
		e = j
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(I)+64)) = G
		b = g
		c = h
		d = i
		e = G
		f = k
		w = l
		x = n
		y = o
		z = p
		A = q
		B = r
		C = s
		D = t
		E = u
		F = v
		goto a
	}
	K = 246
	goto b
ab:
	K = 257
	goto b
X:
	Z = 100 - Y
	goto Y
Z:
	K = 275
	goto b
f:
	if e == 0 {
		goto i
	}
	ae = -1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if af == 0 {
		O = ae
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aN == 0 {
		O = ae
		goto j
	}
	aO = Fn14336(m, af)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aQ = Fn14336(m, aP)
	a = m.M
	aR = Fn14366(m, aO, aQ)
	a = m.M
	O = aR
j:
	aS = Fn15909(m, e, O)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	if aS != 0 {
		goto i
	}
	L = 0
	goto d
v:
	ad = -1
	goto w
c:
	return 0
i:
	if d == 0 {
		goto ac
	}
	aU = Fn15245(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	aW = Fn15909(m, d, aU)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	if aW == 0 {
		L = 0
		goto d
	}
ac:
	if c == 0 {
		goto ad
	}
	aY = Fn15927(m, c, 9171314)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	if aY == 0 {
		L = 0
		goto d
	}
ad:
	if f == 0 {
		goto e
	}
	ag = 0
	a0 = Fn15909(m, f, ag)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	if a0 == 0 {
		L = ag
		goto d
	}
	goto e
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6
	goto y
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a7
	goto A
B:
	a8 = Fn15903(m, 0, a4, 8426733, ak)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	if a8 == 0 {
		L = P
		goto d
	}
	goto C
D:
	ba = Fn15903(m, 0, a5, 8990353, al)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	if ba == 0 {
		L = P
		goto d
	}
	goto g
	goto g
}
func Fn19182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, X, G, O, P, F, E, b, c, d, e, f, g, h, i, j int32
	var k, l, n, o, p, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, Q, aA, aB, aC, R, S, aD, L, aE, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, T, U, aF, aG, aH, aI, V, aJ int32
	var aK, N, W, aL, aM, aN, aO, aP, aQ, aR, K, aS, I, aT, aU, aV int32
	var J int32
	H = 0
	X = m.G0
	G = X - 80
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = H
	if l0 == H {
		J = H
		goto d
	}
	O = 0
	base.MemoryFill(m, G+12, O, int32(68))
	if l1 == O {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P == 0 {
		goto e
	}
	F = l1
	E = P
	b = H
	c = H
	d = H
	e = H
	f = H
	g = H
	h = H
	i = H
	j = H
	k = H
	l = H
	n = H
	o = H
	p = H
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	switch Y - 100 {
	case 0:
		goto j
	default:
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
	case 9:
		goto k
	case 14:
		goto l
	case 15:
		goto m
	}
a:
	T = F + 20
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 0 {
		F = T
		E = U
		b = q
		c = r
		d = s
		e = t
		f = u
		g = v
		h = w
		i = x
		j = y
		k = z
		l = A
		n = B
		o = C
		p = D
		goto i
	}
e:
	aF = Fn19145(m, l0, G+12, l1, G+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	if aF == 0 {
		J = H
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aH != 0 {
		J = 1
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V != 0 {
		goto n
	}
o:
	aK = *(*int32)(unsafe.Add(a, uint32(G)+76))
	if aK != 0 {
		goto p
	}
f:
	aQ = Fn19144(m, l0, G+12)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	K = aQ
g:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aS == 0 {
		J = K
		goto d
	}
	J = K
d:
	m.G0 = G + 80
	return J
b:
	Fn14959(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	Fn14960(m, 8965800, I, 8613110)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	Fn14961(m, 57, 252, 8908320, G)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	J = H
	goto d
m:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if aB != 116 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	switch aC - 97 {
	case 0:
		goto q
	default:
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	case 17:
		goto r
	}
l:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if ao != 101 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if ap != 115 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	if aq != 101 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if ar != 101 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	if as != 100 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(E)+6)))
	if at != 95 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(E)+7)))
	switch au - 99 {
	case 0:
		goto s
	default:
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	case 15:
		goto t
	case 17:
		goto u
	}
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	switch aa - 97 {
	case 0:
		goto v
	default:
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	case 8:
		goto w
	}
j:
	Z = Fn27948(m, 8445567, E+1)
	a = m.M
	if Z != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(G)+76)) = F
		q = F
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	I = 74
	goto b
w:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if aj != 110 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	if ak != 95 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	switch al - 101 {
	case 0:
		goto x
	default:
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	case 9:
		goto y
	}
v:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if ab != 120 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	if ac != 95 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	switch ad - 97 {
	case 0:
		goto z
	default:
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	case 4:
		goto A
	case 13:
		goto B
	case 15:
		goto C
	case 17:
	}
	ai = Fn27948(m, 8444772, E+5)
	a = m.M
	if ai != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if g != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = F
	q = b
	r = c
	s = d
	t = e
	u = f
	v = F
	w = h
	x = i
	y = j
	z = k
	A = l
	B = n
	C = o
	D = p
	goto a
C:
	ah = Fn27948(m, 8685791, E+5)
	a = m.M
	if ah != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if f != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = F
	q = b
	r = c
	s = d
	t = e
	u = F
	v = g
	w = h
	x = i
	y = j
	z = k
	A = l
	B = n
	C = o
	D = p
	goto a
B:
	ag = Fn27948(m, 8685957, E+5)
	a = m.M
	if ag != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if e != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = F
	q = b
	r = c
	s = d
	t = F
	u = f
	v = g
	w = h
	x = i
	y = j
	z = k
	A = l
	B = n
	C = o
	D = p
	goto a
A:
	af = Fn27948(m, 8685423, E+5)
	a = m.M
	if af != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if d != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = F
	q = b
	r = c
	s = F
	t = e
	u = f
	v = g
	w = h
	x = i
	y = j
	z = k
	A = l
	B = n
	C = o
	D = p
	goto a
z:
	ae = Fn27948(m, 8685850, E+5)
	a = m.M
	if ae != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(G)+44)) = F
		q = b
		r = F
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	I = 114
	goto b
G:
	I = 125
	goto b
F:
	I = 136
	goto b
E:
	I = 147
	goto b
D:
	I = 158
	goto b
y:
	an = Fn27948(m, 8685957, E+5)
	a = m.M
	if an != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if i != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = F
	q = b
	r = c
	s = d
	t = e
	u = f
	v = g
	w = h
	x = F
	y = j
	z = k
	A = l
	B = n
	C = o
	D = p
	goto a
x:
	am = Fn27948(m, 8685423, E+5)
	a = m.M
	if am != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(G)+24)) = F
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = F
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	I = 184
	goto b
H:
	I = 195
	goto b
u:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if ax != 105 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if ay != 109 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(E)+10)))
	if az != 101 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(E)+11)))
	if Q != 0 {
		goto I
	}
	if n != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = F
	q = b
	r = c
	s = d
	t = e
	u = f
	v = g
	w = h
	x = i
	y = j
	z = k
	A = l
	B = F
	C = o
	D = p
	goto a
t:
	aw = Fn27948(m, 8501187, E+8)
	a = m.M
	if aw != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if k != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = F
	q = b
	r = c
	s = d
	t = e
	u = f
	v = g
	w = h
	x = i
	y = j
	z = F
	A = l
	B = n
	C = o
	D = p
	goto a
s:
	av = Fn27948(m, 8598537, E+8)
	a = m.M
	if av != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(G)+48)) = F
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = F
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	I = 238
	goto b
K:
	I = 249
	goto b
I:
	if Q != 95 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	aA = Fn27948(m, 8715184, E+12)
	a = m.M
	if aA != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(G)+60)) = F
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = F
		B = n
		C = o
		D = p
		goto a
	}
	I = 276
	goto b
J:
	I = 285
	goto b
r:
	aE = Fn27948(m, 8737316, E+3)
	a = m.M
	if aE != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if p != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = F
	q = b
	r = c
	s = d
	t = e
	u = f
	v = g
	w = h
	x = i
	y = j
	z = k
	A = l
	B = n
	C = o
	D = F
	goto a
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	if R != 116 {
		goto M
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if S != 101 {
		goto N
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	L = aD
h:
	if L != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if o != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = F
	q = b
	r = c
	s = d
	t = e
	u = f
	v = g
	w = h
	x = i
	y = j
	z = k
	A = l
	B = n
	C = F
	D = p
	goto a
M:
	L = 116 - R
	goto h
N:
	L = 101 - S
	goto h
O:
	I = 314
	goto b
L:
	I = 325
	goto b
c:
	return 0
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if base.B2i32(aJ == 1) == 0 {
		J = 0
		goto d
	}
	goto o
p:
	N = 0
	W = *(*int32)(unsafe.Add(a, uint32(aI)))
	if W == N {
		K = N
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(G)+76))
	aM = Fn15109(m, W)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	aO = Fn15927(m, aL, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	if aO == 0 {
		K = N
		goto g
	}
	goto f
	goto f
}
func Fn19203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, X, G, O, P, F, E, b, c, d, e, f, g, h, i, j int32
	var k, l, n, o, p, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, Q, aA, aB, aC, R, S, aD, L, aE, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, T, U, aF, aG, aH, aI, V, aJ int32
	var aK, N, W, aL, aM, aN, aO, aP, aQ, aR, K, aS, I, aT, aU, aV int32
	var J int32
	H = 0
	X = m.G0
	G = X - 80
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = H
	if l0 == H {
		J = H
		goto d
	}
	O = 0
	base.MemoryFill(m, G+12, O, int32(68))
	if l1 == O {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P == 0 {
		goto e
	}
	F = l1
	E = P
	b = H
	c = H
	d = H
	e = H
	f = H
	g = H
	h = H
	i = H
	j = H
	k = H
	l = H
	n = H
	o = H
	p = H
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	switch Y - 100 {
	case 0:
		goto j
	default:
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
	case 9:
		goto k
	case 14:
		goto l
	case 15:
		goto m
	}
a:
	T = F + 20
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 0 {
		F = T
		E = U
		b = q
		c = r
		d = s
		e = t
		f = u
		g = v
		h = w
		i = x
		j = y
		k = z
		l = A
		n = B
		o = C
		p = D
		goto i
	}
e:
	aF = Fn19145(m, l0, G+12, l1, G+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	if aF == 0 {
		J = H
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aH != 0 {
		J = 1
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V != 0 {
		goto n
	}
o:
	aK = *(*int32)(unsafe.Add(a, uint32(G)+76))
	if aK != 0 {
		goto p
	}
f:
	aQ = Fn19144(m, l0, G+12)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	K = aQ
g:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aS == 0 {
		J = K
		goto d
	}
	J = K
d:
	m.G0 = G + 80
	return J
b:
	Fn14959(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	Fn14960(m, 8967135, I, 8613608)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	Fn14961(m, 57, 252, 8908320, G)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	J = H
	goto d
m:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if aB != 116 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	switch aC - 97 {
	case 0:
		goto q
	default:
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	case 17:
		goto r
	}
l:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if ao != 101 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if ap != 115 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	if aq != 101 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if ar != 101 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	if as != 100 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(E)+6)))
	if at != 95 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(E)+7)))
	switch au - 99 {
	case 0:
		goto s
	default:
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	case 15:
		goto t
	case 17:
		goto u
	}
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	switch aa - 97 {
	case 0:
		goto v
	default:
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	case 8:
		goto w
	}
j:
	Z = Fn27948(m, 8445567, E+1)
	a = m.M
	if Z != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(G)+76)) = F
		q = F
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	I = 74
	goto b
w:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if aj != 110 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	if ak != 95 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	switch al - 101 {
	case 0:
		goto x
	default:
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	case 9:
		goto y
	}
v:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if ab != 120 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	if ac != 95 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	switch ad - 97 {
	case 0:
		goto z
	default:
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	case 4:
		goto A
	case 13:
		goto B
	case 15:
		goto C
	case 17:
	}
	ai = Fn27948(m, 8444772, E+5)
	a = m.M
	if ai != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if g != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = F
	q = b
	r = c
	s = d
	t = e
	u = f
	v = F
	w = h
	x = i
	y = j
	z = k
	A = l
	B = n
	C = o
	D = p
	goto a
C:
	ah = Fn27948(m, 8685791, E+5)
	a = m.M
	if ah != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if f != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = F
	q = b
	r = c
	s = d
	t = e
	u = F
	v = g
	w = h
	x = i
	y = j
	z = k
	A = l
	B = n
	C = o
	D = p
	goto a
B:
	ag = Fn27948(m, 8685957, E+5)
	a = m.M
	if ag != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if e != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = F
	q = b
	r = c
	s = d
	t = F
	u = f
	v = g
	w = h
	x = i
	y = j
	z = k
	A = l
	B = n
	C = o
	D = p
	goto a
A:
	af = Fn27948(m, 8685423, E+5)
	a = m.M
	if af != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if d != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = F
	q = b
	r = c
	s = F
	t = e
	u = f
	v = g
	w = h
	x = i
	y = j
	z = k
	A = l
	B = n
	C = o
	D = p
	goto a
z:
	ae = Fn27948(m, 8685850, E+5)
	a = m.M
	if ae != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(G)+44)) = F
		q = b
		r = F
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	I = 114
	goto b
G:
	I = 125
	goto b
F:
	I = 136
	goto b
E:
	I = 147
	goto b
D:
	I = 158
	goto b
y:
	an = Fn27948(m, 8685957, E+5)
	a = m.M
	if an != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if i != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = F
	q = b
	r = c
	s = d
	t = e
	u = f
	v = g
	w = h
	x = F
	y = j
	z = k
	A = l
	B = n
	C = o
	D = p
	goto a
x:
	am = Fn27948(m, 8685423, E+5)
	a = m.M
	if am != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(G)+24)) = F
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = F
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	I = 184
	goto b
H:
	I = 195
	goto b
u:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if ax != 105 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if ay != 109 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(E)+10)))
	if az != 101 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(E)+11)))
	if Q != 0 {
		goto I
	}
	if n != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = F
	q = b
	r = c
	s = d
	t = e
	u = f
	v = g
	w = h
	x = i
	y = j
	z = k
	A = l
	B = F
	C = o
	D = p
	goto a
t:
	aw = Fn27948(m, 8501187, E+8)
	a = m.M
	if aw != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if k != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = F
	q = b
	r = c
	s = d
	t = e
	u = f
	v = g
	w = h
	x = i
	y = j
	z = F
	A = l
	B = n
	C = o
	D = p
	goto a
s:
	av = Fn27948(m, 8598537, E+8)
	a = m.M
	if av != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(G)+48)) = F
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = F
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	I = 238
	goto b
K:
	I = 249
	goto b
I:
	if Q != 95 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	aA = Fn27948(m, 8715184, E+12)
	a = m.M
	if aA != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(G)+60)) = F
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = F
		B = n
		C = o
		D = p
		goto a
	}
	I = 276
	goto b
J:
	I = 285
	goto b
r:
	aE = Fn27948(m, 8737316, E+3)
	a = m.M
	if aE != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if p != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = F
	q = b
	r = c
	s = d
	t = e
	u = f
	v = g
	w = h
	x = i
	y = j
	z = k
	A = l
	B = n
	C = o
	D = F
	goto a
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	if R != 116 {
		goto M
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if S != 101 {
		goto N
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	L = aD
h:
	if L != 0 {
		q = b
		r = c
		s = d
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = l
		B = n
		C = o
		D = p
		goto a
	}
	if o != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = F
	q = b
	r = c
	s = d
	t = e
	u = f
	v = g
	w = h
	x = i
	y = j
	z = k
	A = l
	B = n
	C = F
	D = p
	goto a
M:
	L = 116 - R
	goto h
N:
	L = 101 - S
	goto h
O:
	I = 314
	goto b
L:
	I = 325
	goto b
c:
	return 0
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if base.B2i32(aJ == 1) == 0 {
		J = 0
		goto d
	}
	goto o
p:
	N = 0
	W = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if W == N {
		K = N
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(G)+76))
	aM = Fn15109(m, W)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	aO = Fn15927(m, aL, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	if aO == 0 {
		K = N
		goto g
	}
	goto f
	goto f
}
func Fn19629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c2, bp, j, bq, bI, bb, bc, br, bd, be, G, bs, bJ, bK, bt, bL int32
	var bM, R, bu, bf, b, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, dg, dh, di, S, k, f, dj, l, dk, n, dl, o, p, dm int32
	var dn, do, T, dp, dq, dr, ds, U, dt, du, dv, dw, V, dx, dy, dz int32
	var dA, W, dB, dC, dD, dE, X, dF, dG, dH, dI, Y, dJ, dK, dL, dM int32
	var Z, dN, dO, dP, dQ, aa, dR, dS, dT, dU, ab, dV, dW, dX, dY, ac int32
	var dZ, d0, d1, d2, ad, d3, d4, d5, d6, ae, d7, d8, d9, ea, af, eb int32
	var ec, ed, ee, ag, ef, eg, eh, ei, ah, ej, ek, el, em, en, eo, N int32
	var O, ai, ep, bN, eq, bO, er, es, et, eu, bP, bQ, bR, bS, I, bg int32
	var F, J, bT, bU, bV, K, aj, bW, ev, bX, bY, bZ, ew, b0, b1, b2 int32
	var ex, b3, b4, b5, ey, b6, b7, b8, b9, ez, ca, cb, cc, cd, eA, ce int32
	var cf, cg, eB, ch, ci, bh, c, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, ak, q, g, eS, r, eT, s, eU, t int32
	var u, eV, eW, eX, al, eY, eZ, e0, e1, am, e2, e3, e4, e5, an, e6 int32
	var e7, e8, e9, ao, fa, fb, fc, fd, ap, fe, ff, fg, fh, aq, fi, fj int32
	var fk, fl, ar, fm, fn, fo, fp, as, fq, fr, fs, ft, at, fu, fv, fw int32
	var fx, au, fy, fz, fA, fB, av, fC, fD, fE, fF, aw, fG, fH, fI, fJ int32
	var ax, fK, fL, fM, fN, ay, fO, fP, fQ, fR, az, fS, fT, fU, fV, fW int32
	var fX, aA, aB, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, bi, H, bv, cA, cB, bw, cC, cD, aC, bx, by, bz int32
	var bj, d, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb int32
	var gc, gd, aD, v, h, ge, w, gf, x, gg, y, z, gh, gi, gj, aE int32
	var gk, gl, gm, gn, aF, gp, gq, gr, gs, aG, gt, gu, gv, gw, aH, gx int32
	var gy, gz, gA, aI, gB, gC, gD, gE, aJ, gF, gG, gH, gI, aK, gJ, gK int32
	var gL, gM, aL, gN, gO, gP, gQ, aM, gR, gS, gT, gU, aN, gV, gW, gX int32
	var gY, aO, gZ, g0, g1, g2, aP, g3, g4, g5, g6, aQ, g7, g8, g9, ha int32
	var aR, hb, hc, hd, he, aS, hf, hg, hh, hi, hj, hk, hl, bk, hm, bl int32
	var aT, hn, cE, ho, cF, hp, hq, hr, hs, cG, cH, cI, bA, cJ, bm, bB int32
	var bC, bD, cK, cL, aU, bE, bF, bG, bn, e, ht, hu, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, aV, A, i, hJ, B, hK int32
	var C, hL, D, E, hM, hN, hO, aW, hP, hQ, hR, hS, aX, hT, hU, hV int32
	var hW, aY, hX, hY, hZ, h0, aZ, h1, h2, h3, h4, a0, h5, h6, h7, h8 int32
	var a1, h9, ia, ib, ic, a2, id, ie, ig, ih, a3, ii, ij, ik, il, a4 int32
	var im, in, io, ip, a5, iq, ir, is, it, a6, iu, iv, iw, ix, a7, iy int32
	var iz, iA, iB, a8, iC, iD, iE, iF, a9, iG, iH, iI, iJ, ba, iK, iL int32
	var iM, iN, iO, iP, L, iQ, bH, iR, bo, cM, iS, cN, cO, iT, cP, cQ int32
	var iU, cR, cS, cT, cU, iV, cV, cW, iW, cX, iX, P, Q, cY, iY, cZ int32
	var iZ, c0, i0, i1, i2, i3, c1 int32
	c2 = m.G0
	bp = 16
	j = c2 - bp
	m.G0 = j
	bq = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bI = -16711936
	bb = 8
	bc = int32(uint32((bq^base.I32_rotr(bq, bp))&bI)>>(uint(bb)%32)) ^ base.I32_rotr(bq, bb)
	br = *(*int32)(unsafe.Add(a, uint32(l4)))
	bd = int32(uint32((br^base.I32_rotr(br, bp))&bI)>>(uint(bb)%32)) ^ base.I32_rotr(br, bb)
	if l5 != 0 {
		goto n
	}
	if 8 <= l2 {
		goto o
	}
	bA = l0
	cJ = l1
	bm = l2
	bB = bc
	bC = bd
p:
	if bm == 0 {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	cK = 16
	cL = -16711936
	aU = 8
	bE = int32(uint32((bD^base.I32_rotr(bD, cK))&cL)>>(uint(aU)%32)) ^ base.I32_rotr(bD, aU)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(bA)))
	bG = int32(uint32((bF^base.I32_rotr(bF, cK))&cL)>>(uint(aU)%32)) ^ base.I32_rotr(bF, aU)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bG
	bn = j + aU
	e = l3 + 72
	ht = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	hw = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	hy = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	hz = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	hA = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	hB = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	hC = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	hD = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	hE = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	hF = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	hG = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	hH = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	hI = *(*int32)(unsafe.Add(a, uint32(bn)))
	aV = hH ^ hI
	A = 14
	i = 1020
	hJ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aV)>>(uint(A)%32))&i)+1024))
	B = 22
	hK = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aV)>>(uint(B)%32))&i)))
	C = 6
	hL = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aV)>>(uint(C)%32))&i)+2048))
	D = 255
	E = 2
	hM = *(*int32)(unsafe.Add(a, uint32(e+aV&D<<(uint(E)%32))+3072))
	hN = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	hO = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	aW = hJ + hK ^ hL + hM ^ (hN ^ hO)
	hP = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aW)>>(uint(A)%32))&i)+1024))
	hQ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aW)>>(uint(B)%32))&i)))
	hR = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aW)>>(uint(C)%32))&i)+2048))
	hS = *(*int32)(unsafe.Add(a, uint32(e+aW&D<<(uint(E)%32))+3072))
	aX = hG ^ (hP + hQ ^ hR + hS) ^ aV
	hT = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aX)>>(uint(A)%32))&i)+1024))
	hU = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aX)>>(uint(B)%32))&i)))
	hV = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aX)>>(uint(C)%32))&i)+2048))
	hW = *(*int32)(unsafe.Add(a, uint32(e+aX&D<<(uint(E)%32))+3072))
	aY = hF ^ (hT + hU ^ hV + hW) ^ aW
	hX = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aY)>>(uint(A)%32))&i)+1024))
	hY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aY)>>(uint(B)%32))&i)))
	hZ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aY)>>(uint(C)%32))&i)+2048))
	h0 = *(*int32)(unsafe.Add(a, uint32(e+aY&D<<(uint(E)%32))+3072))
	aZ = hE ^ (hX + hY ^ hZ + h0) ^ aX
	h1 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aZ)>>(uint(A)%32))&i)+1024))
	h2 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aZ)>>(uint(B)%32))&i)))
	h3 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aZ)>>(uint(C)%32))&i)+2048))
	h4 = *(*int32)(unsafe.Add(a, uint32(e+aZ&D<<(uint(E)%32))+3072))
	a0 = hD ^ (h1 + h2 ^ h3 + h4) ^ aY
	h5 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a0)>>(uint(A)%32))&i)+1024))
	h6 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a0)>>(uint(B)%32))&i)))
	h7 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a0)>>(uint(C)%32))&i)+2048))
	h8 = *(*int32)(unsafe.Add(a, uint32(e+a0&D<<(uint(E)%32))+3072))
	a1 = hC ^ (h5 + h6 ^ h7 + h8) ^ aZ
	h9 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a1)>>(uint(A)%32))&i)+1024))
	ia = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a1)>>(uint(B)%32))&i)))
	ib = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a1)>>(uint(C)%32))&i)+2048))
	ic = *(*int32)(unsafe.Add(a, uint32(e+a1&D<<(uint(E)%32))+3072))
	a2 = hB ^ (h9 + ia ^ ib + ic) ^ a0
	id = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a2)>>(uint(A)%32))&i)+1024))
	ie = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a2)>>(uint(B)%32))&i)))
	ig = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a2)>>(uint(C)%32))&i)+2048))
	ih = *(*int32)(unsafe.Add(a, uint32(e+a2&D<<(uint(E)%32))+3072))
	a3 = hA ^ (id + ie ^ ig + ih) ^ a1
	ii = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(A)%32))&i)+1024))
	ij = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(B)%32))&i)))
	ik = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(C)%32))&i)+2048))
	il = *(*int32)(unsafe.Add(a, uint32(e+a3&D<<(uint(E)%32))+3072))
	a4 = hz ^ (ii + ij ^ ik + il) ^ a2
	im = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a4)>>(uint(A)%32))&i)+1024))
	in = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a4)>>(uint(B)%32))&i)))
	io = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a4)>>(uint(C)%32))&i)+2048))
	ip = *(*int32)(unsafe.Add(a, uint32(e+a4&D<<(uint(E)%32))+3072))
	a5 = hy ^ (im + in ^ io + ip) ^ a3
	iq = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(A)%32))&i)+1024))
	ir = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(B)%32))&i)))
	is = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(C)%32))&i)+2048))
	it = *(*int32)(unsafe.Add(a, uint32(e+a5&D<<(uint(E)%32))+3072))
	a6 = hx ^ (iq + ir ^ is + it) ^ a4
	iu = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(A)%32))&i)+1024))
	iv = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(B)%32))&i)))
	iw = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(C)%32))&i)+2048))
	ix = *(*int32)(unsafe.Add(a, uint32(e+a6&D<<(uint(E)%32))+3072))
	a7 = hw ^ (iu + iv ^ iw + ix) ^ a5
	iy = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(A)%32))&i)+1024))
	iz = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(B)%32))&i)))
	iA = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(C)%32))&i)+2048))
	iB = *(*int32)(unsafe.Add(a, uint32(e+a7&D<<(uint(E)%32))+3072))
	a8 = hv ^ (iy + iz ^ iA + iB) ^ a6
	iC = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a8)>>(uint(A)%32))&i)+1024))
	iD = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a8)>>(uint(B)%32))&i)))
	iE = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a8)>>(uint(C)%32))&i)+2048))
	iF = *(*int32)(unsafe.Add(a, uint32(e+a8&D<<(uint(E)%32))+3072))
	a9 = hu ^ (iC + iD ^ iE + iF) ^ a7
	iG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a9)>>(uint(A)%32))&i)+1024))
	iH = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a9)>>(uint(B)%32))&i)))
	iI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a9)>>(uint(C)%32))&i)+2048))
	iJ = *(*int32)(unsafe.Add(a, uint32(e+a9&D<<(uint(E)%32))+3072))
	ba = ht ^ (iG + iH ^ iI + iJ) ^ a8
	iK = *(*int32)(unsafe.Add(a, uint32(e+ba&D<<(uint(E)%32))+3072))
	iL = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ba)>>(uint(C)%32))&i)+2048))
	iM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ba)>>(uint(A)%32))&i)+1024))
	iN = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ba)>>(uint(B)%32))&i)))
	iO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = iP ^ ba
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = iO ^ (iK + (iL ^ (iN + iM))) ^ a9
	L = cJ + bm
	iQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bH = iQ ^ bB
	iR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bo = iR ^ bC
	switch bm - 1 {
	case 0:
		cX = L
		goto a
	case 1:
		cV = L
		goto b
	case 2:
		cT = L
		goto c
	case 3:
		cR = L
		goto d
	case 4:
		cP = L
		goto e
	case 5:
		cN = L
		goto f
	case 6:
		goto r
	default:
		P = bG
		Q = bE
	}
g:
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(P)
	cY = 8
	iY = int32(uint32(Q) >> (uint(cY) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(iY)
	cZ = 16
	iZ = int32(uint32(Q) >> (uint(cZ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(iZ)
	c0 = 24
	i0 = int32(uint32(Q) >> (uint(c0) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(i0)
	i1 = int32(uint32(P) >> (uint(cY) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(i1)
	i2 = int32(uint32(P) >> (uint(cZ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(i2)
	i3 = int32(uint32(P) >> (uint(c0) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(i3)
	c1 = Q
s:
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(c1)
	m.G0 = j + 16
	return
n:
	if 8 <= l2 {
		goto t
	}
	bS = l0
	I = l1
	bg = l2
	F = bc
	J = bd
u:
	if bg == 0 {
		goto v
	}
	K = bS + bg
	aj = 0
	switch bg - 1 {
	case 0:
		ce = K
		cf = aj
		cg = F
		goto h
	case 1:
		ca = K
		cb = aj
		cc = F
		goto i
	case 2:
		b6 = K
		b7 = aj
		b8 = F
		goto j
	case 3:
		b3 = K
		b4 = F
		goto k
	case 4:
		b0 = K
		b1 = aj
		goto l
	case 5:
		bX = K
		bY = aj
		goto m
	case 6:
		goto w
	default:
		ch = F
		ci = J
	}
x:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ci
	bh = j + 8
	c = l3 + 72
	eC = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	eD = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	eE = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	eF = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	eG = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	eH = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	eI = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	eJ = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	eK = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	eL = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	eM = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	eR = *(*int32)(unsafe.Add(a, uint32(bh)))
	ak = eQ ^ eR
	q = 14
	g = 1020
	eS = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ak)>>(uint(q)%32))&g)+1024))
	r = 22
	eT = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ak)>>(uint(r)%32))&g)))
	s = 6
	eU = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ak)>>(uint(s)%32))&g)+2048))
	t = 255
	u = 2
	eV = *(*int32)(unsafe.Add(a, uint32(c+ak&t<<(uint(u)%32))+3072))
	eW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	al = eS + eT ^ eU + eV ^ (eW ^ eX)
	eY = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(al)>>(uint(q)%32))&g)+1024))
	eZ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(al)>>(uint(r)%32))&g)))
	e0 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(al)>>(uint(s)%32))&g)+2048))
	e1 = *(*int32)(unsafe.Add(a, uint32(c+al&t<<(uint(u)%32))+3072))
	am = eP ^ (eY + eZ ^ e0 + e1) ^ ak
	e2 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(am)>>(uint(q)%32))&g)+1024))
	e3 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(am)>>(uint(r)%32))&g)))
	e4 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(am)>>(uint(s)%32))&g)+2048))
	e5 = *(*int32)(unsafe.Add(a, uint32(c+am&t<<(uint(u)%32))+3072))
	an = eO ^ (e2 + e3 ^ e4 + e5) ^ al
	e6 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(an)>>(uint(q)%32))&g)+1024))
	e7 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(an)>>(uint(r)%32))&g)))
	e8 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(an)>>(uint(s)%32))&g)+2048))
	e9 = *(*int32)(unsafe.Add(a, uint32(c+an&t<<(uint(u)%32))+3072))
	ao = eN ^ (e6 + e7 ^ e8 + e9) ^ am
	fa = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ao)>>(uint(q)%32))&g)+1024))
	fb = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ao)>>(uint(r)%32))&g)))
	fc = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ao)>>(uint(s)%32))&g)+2048))
	fd = *(*int32)(unsafe.Add(a, uint32(c+ao&t<<(uint(u)%32))+3072))
	ap = eM ^ (fa + fb ^ fc + fd) ^ an
	fe = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ap)>>(uint(q)%32))&g)+1024))
	ff = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ap)>>(uint(r)%32))&g)))
	fg = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ap)>>(uint(s)%32))&g)+2048))
	fh = *(*int32)(unsafe.Add(a, uint32(c+ap&t<<(uint(u)%32))+3072))
	aq = eL ^ (fe + ff ^ fg + fh) ^ ao
	fi = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aq)>>(uint(q)%32))&g)+1024))
	fj = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aq)>>(uint(r)%32))&g)))
	fk = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aq)>>(uint(s)%32))&g)+2048))
	fl = *(*int32)(unsafe.Add(a, uint32(c+aq&t<<(uint(u)%32))+3072))
	ar = eK ^ (fi + fj ^ fk + fl) ^ ap
	fm = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ar)>>(uint(q)%32))&g)+1024))
	fn = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ar)>>(uint(r)%32))&g)))
	fo = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ar)>>(uint(s)%32))&g)+2048))
	fp = *(*int32)(unsafe.Add(a, uint32(c+ar&t<<(uint(u)%32))+3072))
	as = eJ ^ (fm + fn ^ fo + fp) ^ aq
	fq = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(as)>>(uint(q)%32))&g)+1024))
	fr = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(as)>>(uint(r)%32))&g)))
	fs = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(as)>>(uint(s)%32))&g)+2048))
	ft = *(*int32)(unsafe.Add(a, uint32(c+as&t<<(uint(u)%32))+3072))
	at = eI ^ (fq + fr ^ fs + ft) ^ ar
	fu = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(at)>>(uint(q)%32))&g)+1024))
	fv = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(at)>>(uint(r)%32))&g)))
	fw = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(at)>>(uint(s)%32))&g)+2048))
	fx = *(*int32)(unsafe.Add(a, uint32(c+at&t<<(uint(u)%32))+3072))
	au = eH ^ (fu + fv ^ fw + fx) ^ as
	fy = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(au)>>(uint(q)%32))&g)+1024))
	fz = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(au)>>(uint(r)%32))&g)))
	fA = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(au)>>(uint(s)%32))&g)+2048))
	fB = *(*int32)(unsafe.Add(a, uint32(c+au&t<<(uint(u)%32))+3072))
	av = eG ^ (fy + fz ^ fA + fB) ^ at
	fC = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(av)>>(uint(q)%32))&g)+1024))
	fD = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(av)>>(uint(r)%32))&g)))
	fE = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(av)>>(uint(s)%32))&g)+2048))
	fF = *(*int32)(unsafe.Add(a, uint32(c+av&t<<(uint(u)%32))+3072))
	aw = eF ^ (fC + fD ^ fE + fF) ^ au
	fG = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aw)>>(uint(q)%32))&g)+1024))
	fH = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aw)>>(uint(r)%32))&g)))
	fI = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aw)>>(uint(s)%32))&g)+2048))
	fJ = *(*int32)(unsafe.Add(a, uint32(c+aw&t<<(uint(u)%32))+3072))
	ax = eE ^ (fG + fH ^ fI + fJ) ^ av
	fK = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ax)>>(uint(q)%32))&g)+1024))
	fL = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ax)>>(uint(r)%32))&g)))
	fM = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ax)>>(uint(s)%32))&g)+2048))
	fN = *(*int32)(unsafe.Add(a, uint32(c+ax&t<<(uint(u)%32))+3072))
	ay = eD ^ (fK + fL ^ fM + fN) ^ aw
	fO = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ay)>>(uint(q)%32))&g)+1024))
	fP = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ay)>>(uint(r)%32))&g)))
	fQ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ay)>>(uint(s)%32))&g)+2048))
	fR = *(*int32)(unsafe.Add(a, uint32(c+ay&t<<(uint(u)%32))+3072))
	az = eC ^ (fO + fP ^ fQ + fR) ^ ax
	fS = *(*int32)(unsafe.Add(a, uint32(c+az&t<<(uint(u)%32))+3072))
	fT = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(az)>>(uint(s)%32))&g)+2048))
	fU = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(az)>>(uint(q)%32))&g)+1024))
	fV = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(az)>>(uint(r)%32))&g)))
	fW = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	fX = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	*(*int32)(unsafe.Add(a, uint32(bh))) = fX ^ az
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = fW ^ (fS + (fT ^ (fV + fU))) ^ ay
	aA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(I)+7)) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*uint8)(unsafe.Add(a, uint32(I)+3)) = uint8(aB)
	cj = 8
	ck = int32(uint32(aA) >> (uint(cj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+6)) = uint8(ck)
	cl = 16
	cm = int32(uint32(aA) >> (uint(cl) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+5)) = uint8(cm)
	cn = 24
	co = int32(uint32(aA) >> (uint(cn) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+4)) = uint8(co)
	cp = int32(uint32(aB) >> (uint(cj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(cp)
	cq = int32(uint32(aB) >> (uint(cl) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(cq)
	cr = int32(uint32(aB) >> (uint(cn) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(cr)
	cs = ck
	ct = cr
	cu = cm
	cv = cq
	cw = co
	cx = aA
	cy = aB
	cz = cp
y:
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(cs)
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(cu)
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(cw)
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(cy)
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(cz)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(cv)
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(ct)
	c1 = cx
	goto s
t:
	be = l0
	G = l1
	bs = l2
	bJ = bc
	bK = bd
z:
	bt = *(*int32)(unsafe.Add(a, uint32(be)))
	bL = 16
	bM = -16711936
	R = 8
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = int32(uint32((bt^base.I32_rotr(bt, bL))&bM)>>(uint(R)%32)) ^ base.I32_rotr(bt, R) ^ bK
	bu = *(*int32)(unsafe.Add(a, uint32(be+4)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = int32(uint32((bu^base.I32_rotr(bu, bL))&bM)>>(uint(R)%32)) ^ base.I32_rotr(bu, R) ^ bJ
	bf = j + R
	b = l3 + 72
	c3 = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	c5 = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	c8 = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	c9 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	da = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	db = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	dc = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	de = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	df = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(l3)))
	di = *(*int32)(unsafe.Add(a, uint32(bf)))
	S = dh ^ di
	k = 14
	f = 1020
	dj = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(S)>>(uint(k)%32))&f)+1024))
	l = 22
	dk = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(S)>>(uint(l)%32))&f)))
	n = 6
	dl = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(S)>>(uint(n)%32))&f)+2048))
	o = 255
	p = 2
	dm = *(*int32)(unsafe.Add(a, uint32(b+S&o<<(uint(p)%32))+3072))
	dn = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	do = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	T = dj + dk ^ dl + dm ^ (dn ^ do)
	dp = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(T)>>(uint(k)%32))&f)+1024))
	dq = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(T)>>(uint(l)%32))&f)))
	dr = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(T)>>(uint(n)%32))&f)+2048))
	ds = *(*int32)(unsafe.Add(a, uint32(b+T&o<<(uint(p)%32))+3072))
	U = dg ^ (dp + dq ^ dr + ds) ^ S
	dt = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(U)>>(uint(k)%32))&f)+1024))
	du = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(U)>>(uint(l)%32))&f)))
	dv = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(U)>>(uint(n)%32))&f)+2048))
	dw = *(*int32)(unsafe.Add(a, uint32(b+U&o<<(uint(p)%32))+3072))
	V = df ^ (dt + du ^ dv + dw) ^ T
	dx = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(V)>>(uint(k)%32))&f)+1024))
	dy = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(V)>>(uint(l)%32))&f)))
	dz = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(V)>>(uint(n)%32))&f)+2048))
	dA = *(*int32)(unsafe.Add(a, uint32(b+V&o<<(uint(p)%32))+3072))
	W = de ^ (dx + dy ^ dz + dA) ^ U
	dB = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(W)>>(uint(k)%32))&f)+1024))
	dC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(W)>>(uint(l)%32))&f)))
	dD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(W)>>(uint(n)%32))&f)+2048))
	dE = *(*int32)(unsafe.Add(a, uint32(b+W&o<<(uint(p)%32))+3072))
	X = dd ^ (dB + dC ^ dD + dE) ^ V
	dF = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(X)>>(uint(k)%32))&f)+1024))
	dG = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(X)>>(uint(l)%32))&f)))
	dH = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(X)>>(uint(n)%32))&f)+2048))
	dI = *(*int32)(unsafe.Add(a, uint32(b+X&o<<(uint(p)%32))+3072))
	Y = dc ^ (dF + dG ^ dH + dI) ^ W
	dJ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Y)>>(uint(k)%32))&f)+1024))
	dK = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Y)>>(uint(l)%32))&f)))
	dL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Y)>>(uint(n)%32))&f)+2048))
	dM = *(*int32)(unsafe.Add(a, uint32(b+Y&o<<(uint(p)%32))+3072))
	Z = db ^ (dJ + dK ^ dL + dM) ^ X
	dN = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Z)>>(uint(k)%32))&f)+1024))
	dO = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Z)>>(uint(l)%32))&f)))
	dP = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(Z)>>(uint(n)%32))&f)+2048))
	dQ = *(*int32)(unsafe.Add(a, uint32(b+Z&o<<(uint(p)%32))+3072))
	aa = da ^ (dN + dO ^ dP + dQ) ^ Y
	dR = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aa)>>(uint(k)%32))&f)+1024))
	dS = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aa)>>(uint(l)%32))&f)))
	dT = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aa)>>(uint(n)%32))&f)+2048))
	dU = *(*int32)(unsafe.Add(a, uint32(b+aa&o<<(uint(p)%32))+3072))
	ab = c9 ^ (dR + dS ^ dT + dU) ^ Z
	dV = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ab)>>(uint(k)%32))&f)+1024))
	dW = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ab)>>(uint(l)%32))&f)))
	dX = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ab)>>(uint(n)%32))&f)+2048))
	dY = *(*int32)(unsafe.Add(a, uint32(b+ab&o<<(uint(p)%32))+3072))
	ac = c8 ^ (dV + dW ^ dX + dY) ^ aa
	dZ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ac)>>(uint(k)%32))&f)+1024))
	d0 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ac)>>(uint(l)%32))&f)))
	d1 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ac)>>(uint(n)%32))&f)+2048))
	d2 = *(*int32)(unsafe.Add(a, uint32(b+ac&o<<(uint(p)%32))+3072))
	ad = c7 ^ (dZ + d0 ^ d1 + d2) ^ ab
	d3 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ad)>>(uint(k)%32))&f)+1024))
	d4 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ad)>>(uint(l)%32))&f)))
	d5 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ad)>>(uint(n)%32))&f)+2048))
	d6 = *(*int32)(unsafe.Add(a, uint32(b+ad&o<<(uint(p)%32))+3072))
	ae = c6 ^ (d3 + d4 ^ d5 + d6) ^ ac
	d7 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ae)>>(uint(k)%32))&f)+1024))
	d8 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ae)>>(uint(l)%32))&f)))
	d9 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ae)>>(uint(n)%32))&f)+2048))
	ea = *(*int32)(unsafe.Add(a, uint32(b+ae&o<<(uint(p)%32))+3072))
	af = c5 ^ (d7 + d8 ^ d9 + ea) ^ ad
	eb = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(af)>>(uint(k)%32))&f)+1024))
	ec = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(af)>>(uint(l)%32))&f)))
	ed = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(af)>>(uint(n)%32))&f)+2048))
	ee = *(*int32)(unsafe.Add(a, uint32(b+af&o<<(uint(p)%32))+3072))
	ag = c4 ^ (eb + ec ^ ed + ee) ^ ae
	ef = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ag)>>(uint(k)%32))&f)+1024))
	eg = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ag)>>(uint(l)%32))&f)))
	eh = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ag)>>(uint(n)%32))&f)+2048))
	ei = *(*int32)(unsafe.Add(a, uint32(b+ag&o<<(uint(p)%32))+3072))
	ah = c3 ^ (ef + eg ^ eh + ei) ^ af
	ej = *(*int32)(unsafe.Add(a, uint32(b+ah&o<<(uint(p)%32))+3072))
	ek = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ah)>>(uint(n)%32))&f)+2048))
	el = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ah)>>(uint(k)%32))&f)+1024))
	em = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(ah)>>(uint(l)%32))&f)))
	en = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	eo = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	*(*int32)(unsafe.Add(a, uint32(bf))) = eo ^ ah
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = en ^ (ej + (ek ^ (em + el))) ^ ag
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(G+7))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*uint8)(unsafe.Add(a, uint32(G+3))) = uint8(O)
	ai = 8
	ep = int32(uint32(N) >> (uint(ai) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+6))) = uint8(ep)
	bN = 16
	eq = int32(uint32(N) >> (uint(bN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+5))) = uint8(eq)
	bO = 24
	er = int32(uint32(N) >> (uint(bO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+4))) = uint8(er)
	es = int32(uint32(O) >> (uint(ai) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+2))) = uint8(es)
	et = int32(uint32(O) >> (uint(bN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+1))) = uint8(et)
	eu = int32(uint32(O) >> (uint(bO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(eu)
	bP = be + ai
	bQ = G + ai
	bR = bs - ai
	if 15 < uint32(bs) {
		be = bP
		G = bQ
		bs = bR
		bJ = N
		bK = O
		goto z
	}
	bS = bP
	I = bQ
	bg = bR
	F = N
	J = O
	goto u
v:
	bT = 8
	bU = 16
	bV = 24
	cs = int32(uint32(F) >> (uint(bT) % 32))
	ct = int32(uint32(J) >> (uint(bV) % 32))
	cu = int32(uint32(F) >> (uint(bU) % 32))
	cv = int32(uint32(J) >> (uint(bU) % 32))
	cw = int32(uint32(F) >> (uint(bV) % 32))
	cx = F
	cy = J
	cz = int32(uint32(J) >> (uint(bT) % 32))
	goto y
h:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ce-1))))
	ch = cg
	ci = eB<<24 | cf ^ J
	goto x
i:
	cd = ca - 1
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	ce = cd
	cf = eA<<16 | cb
	cg = cc
	goto h
j:
	b9 = b6 - 1
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	ca = b9
	cb = ez<<8 | b7
	cc = b8
	goto i
k:
	b5 = b3 - 1
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	b6 = b5
	b7 = ey
	b8 = b4
	goto j
l:
	b2 = b0 - 1
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	b3 = b2
	b4 = ex<<24 | b1 ^ F
	goto k
m:
	bZ = bX - 1
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	b0 = bZ
	b1 = ew<<16 | bY
	goto l
w:
	bW = K - 1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	bX = bW
	bY = ev << 8
	goto m
o:
	bi = l0
	H = l1
	bv = l2
	cA = bc
	cB = bd
A:
	bw = *(*int32)(unsafe.Add(a, uint32(bi)))
	cC = 16
	cD = -16711936
	aC = 8
	bx = int32(uint32((bw^base.I32_rotr(bw, cC))&cD)>>(uint(aC)%32)) ^ base.I32_rotr(bw, aC)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	bz = int32(uint32((by^base.I32_rotr(by, cC))&cD)>>(uint(aC)%32)) ^ base.I32_rotr(by, aC)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bz
	bj = j + aC
	d = l3 + 72
	fY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f1 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	f2 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	f3 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	f4 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	f5 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	f6 = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	f7 = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	f8 = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	f9 = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	ga = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	gb = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	gc = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	gd = *(*int32)(unsafe.Add(a, uint32(bj)))
	aD = gc ^ gd
	v = 14
	h = 1020
	ge = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aD)>>(uint(v)%32))&h)+1024))
	w = 22
	gf = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aD)>>(uint(w)%32))&h)))
	x = 6
	gg = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aD)>>(uint(x)%32))&h)+2048))
	y = 255
	z = 2
	gh = *(*int32)(unsafe.Add(a, uint32(d+aD&y<<(uint(z)%32))+3072))
	gi = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	gj = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	aE = ge + gf ^ gg + gh ^ (gi ^ gj)
	gk = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aE)>>(uint(v)%32))&h)+1024))
	gl = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aE)>>(uint(w)%32))&h)))
	gm = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aE)>>(uint(x)%32))&h)+2048))
	gn = *(*int32)(unsafe.Add(a, uint32(d+aE&y<<(uint(z)%32))+3072))
	aF = gb ^ (gk + gl ^ gm + gn) ^ aD
	gp = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aF)>>(uint(v)%32))&h)+1024))
	gq = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aF)>>(uint(w)%32))&h)))
	gr = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aF)>>(uint(x)%32))&h)+2048))
	gs = *(*int32)(unsafe.Add(a, uint32(d+aF&y<<(uint(z)%32))+3072))
	aG = ga ^ (gp + gq ^ gr + gs) ^ aE
	gt = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aG)>>(uint(v)%32))&h)+1024))
	gu = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aG)>>(uint(w)%32))&h)))
	gv = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aG)>>(uint(x)%32))&h)+2048))
	gw = *(*int32)(unsafe.Add(a, uint32(d+aG&y<<(uint(z)%32))+3072))
	aH = f9 ^ (gt + gu ^ gv + gw) ^ aF
	gx = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aH)>>(uint(v)%32))&h)+1024))
	gy = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aH)>>(uint(w)%32))&h)))
	gz = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aH)>>(uint(x)%32))&h)+2048))
	gA = *(*int32)(unsafe.Add(a, uint32(d+aH&y<<(uint(z)%32))+3072))
	aI = f8 ^ (gx + gy ^ gz + gA) ^ aG
	gB = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aI)>>(uint(v)%32))&h)+1024))
	gC = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aI)>>(uint(w)%32))&h)))
	gD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aI)>>(uint(x)%32))&h)+2048))
	gE = *(*int32)(unsafe.Add(a, uint32(d+aI&y<<(uint(z)%32))+3072))
	aJ = f7 ^ (gB + gC ^ gD + gE) ^ aH
	gF = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aJ)>>(uint(v)%32))&h)+1024))
	gG = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aJ)>>(uint(w)%32))&h)))
	gH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aJ)>>(uint(x)%32))&h)+2048))
	gI = *(*int32)(unsafe.Add(a, uint32(d+aJ&y<<(uint(z)%32))+3072))
	aK = f6 ^ (gF + gG ^ gH + gI) ^ aI
	gJ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aK)>>(uint(v)%32))&h)+1024))
	gK = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aK)>>(uint(w)%32))&h)))
	gL = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aK)>>(uint(x)%32))&h)+2048))
	gM = *(*int32)(unsafe.Add(a, uint32(d+aK&y<<(uint(z)%32))+3072))
	aL = f5 ^ (gJ + gK ^ gL + gM) ^ aJ
	gN = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aL)>>(uint(v)%32))&h)+1024))
	gO = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aL)>>(uint(w)%32))&h)))
	gP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aL)>>(uint(x)%32))&h)+2048))
	gQ = *(*int32)(unsafe.Add(a, uint32(d+aL&y<<(uint(z)%32))+3072))
	aM = f4 ^ (gN + gO ^ gP + gQ) ^ aK
	gR = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aM)>>(uint(v)%32))&h)+1024))
	gS = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aM)>>(uint(w)%32))&h)))
	gT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aM)>>(uint(x)%32))&h)+2048))
	gU = *(*int32)(unsafe.Add(a, uint32(d+aM&y<<(uint(z)%32))+3072))
	aN = f3 ^ (gR + gS ^ gT + gU) ^ aL
	gV = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(v)%32))&h)+1024))
	gW = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(w)%32))&h)))
	gX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(x)%32))&h)+2048))
	gY = *(*int32)(unsafe.Add(a, uint32(d+aN&y<<(uint(z)%32))+3072))
	aO = f2 ^ (gV + gW ^ gX + gY) ^ aM
	gZ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(v)%32))&h)+1024))
	g0 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(w)%32))&h)))
	g1 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(x)%32))&h)+2048))
	g2 = *(*int32)(unsafe.Add(a, uint32(d+aO&y<<(uint(z)%32))+3072))
	aP = f1 ^ (gZ + g0 ^ g1 + g2) ^ aN
	g3 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(v)%32))&h)+1024))
	g4 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(w)%32))&h)))
	g5 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(x)%32))&h)+2048))
	g6 = *(*int32)(unsafe.Add(a, uint32(d+aP&y<<(uint(z)%32))+3072))
	aQ = f0 ^ (g3 + g4 ^ g5 + g6) ^ aO
	g7 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(v)%32))&h)+1024))
	g8 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(w)%32))&h)))
	g9 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(x)%32))&h)+2048))
	ha = *(*int32)(unsafe.Add(a, uint32(d+aQ&y<<(uint(z)%32))+3072))
	aR = fZ ^ (g7 + g8 ^ g9 + ha) ^ aP
	hb = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aR)>>(uint(v)%32))&h)+1024))
	hc = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aR)>>(uint(w)%32))&h)))
	hd = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aR)>>(uint(x)%32))&h)+2048))
	he = *(*int32)(unsafe.Add(a, uint32(d+aR&y<<(uint(z)%32))+3072))
	aS = fY ^ (hb + hc ^ hd + he) ^ aQ
	hf = *(*int32)(unsafe.Add(a, uint32(d+aS&y<<(uint(z)%32))+3072))
	hg = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aS)>>(uint(x)%32))&h)+2048))
	hh = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aS)>>(uint(v)%32))&h)+1024))
	hi = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aS)>>(uint(w)%32))&h)))
	hj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = hk ^ aS
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = hj ^ (hf + (hg ^ (hi + hh))) ^ aR
	hl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bk = cA ^ hl
	*(*uint8)(unsafe.Add(a, uint32(H+7))) = uint8(bk)
	hm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bl = cB ^ hm
	*(*uint8)(unsafe.Add(a, uint32(H+3))) = uint8(bl)
	aT = 8
	hn = int32(uint32(bk) >> (uint(aT) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+6))) = uint8(hn)
	cE = 16
	ho = int32(uint32(bk) >> (uint(cE) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+5))) = uint8(ho)
	cF = 24
	hp = int32(uint32(bk) >> (uint(cF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+4))) = uint8(hp)
	hq = int32(uint32(bl) >> (uint(aT) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+2))) = uint8(hq)
	hr = int32(uint32(bl) >> (uint(cE) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+1))) = uint8(hr)
	hs = int32(uint32(bl) >> (uint(cF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(hs)
	cG = bi + aT
	cH = H + aT
	cI = bv - aT
	if 15 < uint32(bv) {
		bi = cG
		H = cH
		bv = cI
		cA = bz
		cB = bx
		goto A
	}
	bA = cG
	cJ = cH
	bm = cI
	bB = bz
	bC = bx
	goto p
q:
	P = bC
	Q = bB
	goto g
a:
	iX = int32(uint32(bo) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(cX-1))) = uint8(iX)
	P = bG
	Q = bE
	goto g
b:
	cW = cV - 1
	iW = int32(uint32(bo) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(iW)
	cX = cW
	goto a
c:
	cU = cT - 1
	iV = int32(uint32(bo) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(iV)
	cV = cU
	goto b
d:
	cS = cR - 1
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(bo)
	cT = cS
	goto c
e:
	cQ = cP - 1
	iU = int32(uint32(bH) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(iU)
	cR = cQ
	goto d
f:
	cO = cN - 1
	iT = int32(uint32(bH) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(iT)
	cP = cO
	goto e
r:
	cM = L - 1
	iS = int32(uint32(bH) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(iS)
	cN = cM
	goto f
}
func Fn19644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ew, bJ, f, bK, ca, Z, aa, bL, ab, ac, G, bM, cb, cc, bN, cd int32
	var ce, R, bO, ad, ex, ey, ez, eA, eB, cf, eC, eD, ae, g, h, eE int32
	var i, b, eF, j, eG, k, eH, cg, eI, eJ, af, eK, eL, eM, eN, ch int32
	var eO, ag, eP, eQ, eR, eS, ci, eT, eU, ah, eV, eW, eX, eY, cj, eZ int32
	var e0, ai, e1, e2, e3, e4, ck, e5, aj, e6, e7, e8, e9, cl, fa, fb int32
	var ak, fc, fd, fe, ff, cm, fg, fh, al, fi, fj, fk, fl, cn, fm, am int32
	var fn, fo, fp, fq, co, fr, fs, an, ft, fu, fv, fw, cp, fx, fy, ao int32
	var fz, fA, fB, fC, bP, fD, ap, fE, fF, fG, fH, bQ, fI, fJ, fK, fL int32
	var aq, ar, as, fM, at, l, fN, au, fO, av, fP, cq, fQ, fR, aw, fS int32
	var fT, fU, fV, cr, fW, ax, fX, fY, fZ, f0, cs, f1, f2, ay, f3, f4 int32
	var f5, f6, ct, cu, N, O, S, f7, cv, f8, cw, f9, ga, gb, gc, cx int32
	var cy, cz, cA, I, az, F, J, cB, cC, cD, K, T, cE, gd, cF, cG int32
	var cH, ge, cI, cJ, cK, gf, cL, cM, cN, gg, cO, cP, cQ, cR, gh, cS int32
	var cT, cU, cV, gi, cW, cX, cY, gj, cZ, c0, aA, gk, gl, gm, gn, gp int32
	var c1, gq, gr, aB, n, o, gs, p, c, gt, q, gu, r, gv, c2, gw int32
	var gx, aC, gy, gz, gA, gB, c3, gC, aD, gD, gE, gF, gG, c4, gH, gI int32
	var aE, gJ, gK, gL, gM, c5, gN, gO, aF, gP, gQ, gR, gS, c6, gT, aG int32
	var gU, gV, gW, gX, c7, gY, gZ, aH, g0, g1, g2, g3, c8, g4, g5, aI int32
	var g6, g7, g8, g9, c9, ha, aJ, hb, hc, hd, he, da, hf, hg, aK, hh int32
	var hi, hj, hk, db, hl, hm, aL, hn, ho, hp, hq, bR, hr, aM, hs, ht int32
	var hu, hv, bS, hw, hx, hy, hz, aN, aO, aP, hA, aQ, s, hB, aR, hC int32
	var aS, hD, dc, hE, hF, aT, hG, hH, hI, hJ, dd, hK, aU, hL, hM, hN int32
	var hO, de, hP, hQ, aV, hR, hS, hT, hU, df, dg, U, V, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, aW, H int32
	var bT, dy, dz, bU, dA, dB, W, bV, bW, bX, aX, bY, dC, hV, hW, hX int32
	var hY, hZ, h0, aY, aZ, a0, h1, a1, t, h2, a2, h3, a3, h4, dD, h5 int32
	var a4, h6, h7, h8, h9, dE, ia, ib, a5, ic, id, ie, ig, dF, ih, ii int32
	var a6, ij, ik, il, im, bZ, dG, in, io, ip, iq, ir, a7, u, v, is int32
	var w, d, it, x, iu, y, iv, dH, iw, ix, a8, iy, iz, iA, iB, dI int32
	var iC, iD, a9, iE, iF, iG, iH, dJ, iI, ba, iJ, iK, iL, iM, dK, iN int32
	var iO, bb, iP, iQ, iR, iS, dL, iT, iU, bc, iV, iW, iX, iY, dM, iZ int32
	var bd, i0, i1, i2, i3, dN, i4, i5, be, i6, i7, i8, i9, dO, ja, jb int32
	var bf, jc, jd, je, jf, dP, jg, bg, jh, ji, jj, jk, dQ, jl, jm, bh int32
	var jn, jo, jp, jq, dR, bi, jr, js, jt, ju, jv, bj, jw, bk, X, jx int32
	var dS, jy, dT, jz, jA, jB, jC, dU, dV, dW, b0, dX, bl, b1, b2, b3 int32
	var dY, dZ, Y, b4, b5, b6, bm, b7, d0, jD, jE, jF, jG, jH, jI, bn int32
	var bo, bp, jJ, bq, z, jK, br, jL, bs, jM, d1, jN, bt, jO, jP, jQ int32
	var jR, d2, jS, jT, bu, jU, jV, jW, jX, d3, jY, jZ, bv, j0, j1, j2 int32
	var j3, b8, d4, j4, j5, j6, j7, j8, bw, A, B, j9, C, e, ka, D int32
	var kb, E, kc, d5, kd, ke, bx, kf, kg, kh, ki, d6, kj, kk, by, kl int32
	var km, kn, ko, d7, kp, bz, kq, kr, ks, kt, d8, ku, kv, bA, kw, kx int32
	var ky, kz, d9, kA, kB, bB, kC, kD, kE, kF, ea, kG, bC, kH, kI, kJ int32
	var kK, eb, kL, kM, bD, kN, kO, kP, kQ, ec, kR, kS, bE, kT, kU, kV int32
	var kW, ed, kX, bF, kY, kZ, k0, k1, ee, k2, k3, bG, k4, k5, k6, k7 int32
	var ef, bH, k8, k9, la, lb, L, lc, b9, ld, bI, eg, le, eh, ei, lf int32
	var ej, ek, lg, el, em, en, eo, lh, ep, eq, li, er, lj, P, Q, es int32
	var lk, et, ll, eu, lm, ln, lo, lp, ev int32
	ew = m.G0
	bJ = 16
	f = ew - bJ
	m.G0 = f
	bK = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ca = -16711936
	Z = 8
	aa = int32(uint32((bK^base.I32_rotr(bK, bJ))&ca)>>(uint(Z)%32)) ^ base.I32_rotr(bK, Z)
	bL = *(*int32)(unsafe.Add(a, uint32(l4)))
	ab = int32(uint32((bL^base.I32_rotr(bL, bJ))&ca)>>(uint(Z)%32)) ^ base.I32_rotr(bL, Z)
	if l5 != 0 {
		goto n
	}
	if 8 <= l2 {
		goto o
	}
	b0 = l0
	dX = l1
	bl = l2
	b1 = aa
	b2 = ab
p:
	if bl == 0 {
		goto q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	dY = 16
	dZ = -16711936
	Y = 8
	b4 = int32(uint32((b3^base.I32_rotr(b3, dY))&dZ)>>(uint(Y)%32)) ^ base.I32_rotr(b3, Y)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b6 = int32(uint32((b5^base.I32_rotr(b5, dY))&dZ)>>(uint(Y)%32)) ^ base.I32_rotr(b5, Y)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b6
	bm = f + Y
	b7 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	jD = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(l3)))
	jF = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if jF == 0 {
		goto r
	}
	b8 = b7
	d4 = d0
s:
	j4 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	j5 = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	j6 = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	j7 = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	j8 = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	bw = base.I32_rotl(j7-b8, j8)
	A = 255
	B = 2
	j9 = *(*int32)(unsafe.Add(a, uint32(bw&A<<(uint(B)%32))+uint32(_consts[91])))
	C = 6
	e = 1020
	ka = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(C)%32))&e)+uint32(_consts[92])))
	D = 22
	kb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(D)%32))&e)+uint32(_consts[93])))
	E = 14
	kc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(E)%32))&e)+uint32(_consts[94])))
	d5 = j9 + ka ^ kb - kc ^ d4
	kd = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	ke = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	bx = base.I32_rotl(d5^kd, ke)
	kf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(E)%32))&e)+uint32(_consts[94])))
	kg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(D)%32))&e)+uint32(_consts[93])))
	kh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(C)%32))&e)+uint32(_consts[92])))
	ki = *(*int32)(unsafe.Add(a, uint32(bx&A<<(uint(B)%32))+uint32(_consts[91])))
	d6 = kf ^ (kg + (kh - ki)) ^ b8
	kj = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	kk = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	by = base.I32_rotl(d6+kj, kk)
	kl = *(*int32)(unsafe.Add(a, uint32(by&A<<(uint(B)%32))+uint32(_consts[91])))
	km = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(C)%32))&e)+uint32(_consts[92])))
	kn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(D)%32))&e)+uint32(_consts[93])))
	ko = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(E)%32))&e)+uint32(_consts[94])))
	d7 = kl ^ km - kn + ko ^ d5
	kp = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	bz = base.I32_rotl(j6-d7, kp)
	kq = *(*int32)(unsafe.Add(a, uint32(bz&A<<(uint(B)%32))+uint32(_consts[91])))
	kr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(C)%32))&e)+uint32(_consts[92])))
	ks = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(D)%32))&e)+uint32(_consts[93])))
	kt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(E)%32))&e)+uint32(_consts[94])))
	d8 = kq + kr ^ ks - kt ^ d6
	ku = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	kv = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	bA = base.I32_rotl(d8^ku, kv)
	kw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(E)%32))&e)+uint32(_consts[94])))
	kx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(D)%32))&e)+uint32(_consts[93])))
	ky = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(C)%32))&e)+uint32(_consts[92])))
	kz = *(*int32)(unsafe.Add(a, uint32(bA&A<<(uint(B)%32))+uint32(_consts[91])))
	d9 = kw ^ (kx + (ky - kz)) ^ d7
	kA = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	kB = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	bB = base.I32_rotl(d9+kA, kB)
	kC = *(*int32)(unsafe.Add(a, uint32(bB&A<<(uint(B)%32))+uint32(_consts[91])))
	kD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(C)%32))&e)+uint32(_consts[92])))
	kE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(D)%32))&e)+uint32(_consts[93])))
	kF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(E)%32))&e)+uint32(_consts[94])))
	ea = kC ^ kD - kE + kF ^ d8
	kG = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	bC = base.I32_rotl(j5-ea, kG)
	kH = *(*int32)(unsafe.Add(a, uint32(bC&A<<(uint(B)%32))+uint32(_consts[91])))
	kI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(C)%32))&e)+uint32(_consts[92])))
	kJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(D)%32))&e)+uint32(_consts[93])))
	kK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(E)%32))&e)+uint32(_consts[94])))
	eb = kH + kI ^ kJ - kK ^ d9
	kL = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	kM = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	bD = base.I32_rotl(eb^kL, kM)
	kN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(E)%32))&e)+uint32(_consts[94])))
	kO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(D)%32))&e)+uint32(_consts[93])))
	kP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(C)%32))&e)+uint32(_consts[92])))
	kQ = *(*int32)(unsafe.Add(a, uint32(bD&A<<(uint(B)%32))+uint32(_consts[91])))
	ec = kN ^ (kO + (kP - kQ)) ^ ea
	kR = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	kS = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bE = base.I32_rotl(ec+kR, kS)
	kT = *(*int32)(unsafe.Add(a, uint32(bE&A<<(uint(B)%32))+uint32(_consts[91])))
	kU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(C)%32))&e)+uint32(_consts[92])))
	kV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(D)%32))&e)+uint32(_consts[93])))
	kW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(E)%32))&e)+uint32(_consts[94])))
	ed = kT ^ kU - kV + kW ^ eb
	kX = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bF = base.I32_rotl(j4-ed, kX)
	kY = *(*int32)(unsafe.Add(a, uint32(bF&A<<(uint(B)%32))+uint32(_consts[91])))
	kZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(C)%32))&e)+uint32(_consts[92])))
	k0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(D)%32))&e)+uint32(_consts[93])))
	k1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(E)%32))&e)+uint32(_consts[94])))
	ee = kY + kZ ^ k0 - k1 ^ ec
	k2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k3 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bG = base.I32_rotl(ee^k2, k3)
	k4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(E)%32))&e)+uint32(_consts[94])))
	k5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(D)%32))&e)+uint32(_consts[93])))
	k6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(C)%32))&e)+uint32(_consts[92])))
	k7 = *(*int32)(unsafe.Add(a, uint32(bG&A<<(uint(B)%32))+uint32(_consts[91])))
	ef = k4 ^ (k5 + (k6 - k7)) ^ ed
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = ef
	bH = base.I32_rotl(ef+jE, jD)
	k8 = *(*int32)(unsafe.Add(a, uint32(bH&A<<(uint(B)%32))+uint32(_consts[91])))
	k9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(C)%32))&e)+uint32(_consts[92])))
	la = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(D)%32))&e)+uint32(_consts[93])))
	lb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(E)%32))&e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(bm))) = k8 ^ k9 - la + lb ^ ee
	L = dX + bl
	lc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = lc ^ b1
	ld = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bI = ld ^ b2
	switch bl - 1 {
	case 0:
		er = L
		goto a
	case 1:
		ep = L
		goto b
	case 2:
		en = L
		goto c
	case 3:
		el = L
		goto d
	case 4:
		ej = L
		goto e
	case 5:
		eh = L
		goto f
	case 6:
		goto t
	default:
		P = b6
		Q = b4
	}
g:
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(P)
	es = 8
	lk = int32(uint32(Q) >> (uint(es) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(lk)
	et = 16
	ll = int32(uint32(Q) >> (uint(et) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(ll)
	eu = 24
	lm = int32(uint32(Q) >> (uint(eu) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(lm)
	ln = int32(uint32(P) >> (uint(es) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(ln)
	lo = int32(uint32(P) >> (uint(et) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(lo)
	lp = int32(uint32(P) >> (uint(eu) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(lp)
	ev = Q
u:
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(ev)
	m.G0 = f + 16
	return
n:
	if 8 <= l2 {
		goto v
	}
	cA = l0
	I = l1
	az = l2
	F = aa
	J = ab
w:
	if az == 0 {
		goto x
	}
	K = cA + az
	T = 0
	switch az - 1 {
	case 0:
		cW = K
		cX = T
		cY = F
		goto h
	case 1:
		cS = K
		cT = T
		cU = F
		goto i
	case 2:
		cO = K
		cP = T
		cQ = F
		goto j
	case 3:
		cL = K
		cM = F
		goto k
	case 4:
		cI = K
		cJ = T
		goto l
	case 5:
		cF = K
		cG = T
		goto m
	case 6:
		goto y
	default:
		cZ = F
		c0 = J
	}
z:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c0
	aA = f + 8
	gk = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	gl = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	gm = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	gn = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	gp = *(*int32)(unsafe.Add(a, uint32(aA)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(l3)))
	gr = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aB = base.I32_rotl(c1+gq, gr)
	n = 255
	o = 2
	gs = *(*int32)(unsafe.Add(a, uint32(aB&n<<(uint(o)%32))+uint32(_consts[91])))
	p = 6
	c = 1020
	gt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(p)%32))&c)+uint32(_consts[92])))
	q = 22
	gu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(q)%32))&c)+uint32(_consts[93])))
	r = 14
	gv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(r)%32))&c)+uint32(_consts[94])))
	c2 = gp ^ (gs ^ gt - gu + gv)
	gw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aC = base.I32_rotl(c2^gw, gx)
	gy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(r)%32))&c)+uint32(_consts[94])))
	gz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(q)%32))&c)+uint32(_consts[93])))
	gA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(p)%32))&c)+uint32(_consts[92])))
	gB = *(*int32)(unsafe.Add(a, uint32(aC&n<<(uint(o)%32))+uint32(_consts[91])))
	c3 = gy ^ (gz + (gA - gB)) ^ c1
	gC = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aD = base.I32_rotl(gn-c3, gC)
	gD = *(*int32)(unsafe.Add(a, uint32(aD&n<<(uint(o)%32))+uint32(_consts[91])))
	gE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(p)%32))&c)+uint32(_consts[92])))
	gF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(q)%32))&c)+uint32(_consts[93])))
	gG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(r)%32))&c)+uint32(_consts[94])))
	c4 = gD + gE ^ gF - gG ^ c2
	gH = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	gI = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aE = base.I32_rotl(c4+gH, gI)
	gJ = *(*int32)(unsafe.Add(a, uint32(aE&n<<(uint(o)%32))+uint32(_consts[91])))
	gK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(p)%32))&c)+uint32(_consts[92])))
	gL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(q)%32))&c)+uint32(_consts[93])))
	gM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(r)%32))&c)+uint32(_consts[94])))
	c5 = gJ ^ gK - gL + gM ^ c3
	gN = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	gO = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	aF = base.I32_rotl(c5^gN, gO)
	gP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(r)%32))&c)+uint32(_consts[94])))
	gQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(q)%32))&c)+uint32(_consts[93])))
	gR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(p)%32))&c)+uint32(_consts[92])))
	gS = *(*int32)(unsafe.Add(a, uint32(aF&n<<(uint(o)%32))+uint32(_consts[91])))
	c6 = gP ^ (gQ + (gR - gS)) ^ c4
	gT = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	aG = base.I32_rotl(gm-c6, gT)
	gU = *(*int32)(unsafe.Add(a, uint32(aG&n<<(uint(o)%32))+uint32(_consts[91])))
	gV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(p)%32))&c)+uint32(_consts[92])))
	gW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(q)%32))&c)+uint32(_consts[93])))
	gX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(r)%32))&c)+uint32(_consts[94])))
	c7 = gU + gV ^ gW - gX ^ c5
	gY = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	gZ = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	aH = base.I32_rotl(c7+gY, gZ)
	g0 = *(*int32)(unsafe.Add(a, uint32(aH&n<<(uint(o)%32))+uint32(_consts[91])))
	g1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(p)%32))&c)+uint32(_consts[92])))
	g2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(q)%32))&c)+uint32(_consts[93])))
	g3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(r)%32))&c)+uint32(_consts[94])))
	c8 = g0 ^ g1 - g2 + g3 ^ c6
	g4 = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	g5 = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	aI = base.I32_rotl(c8^g4, g5)
	g6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(r)%32))&c)+uint32(_consts[94])))
	g7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(q)%32))&c)+uint32(_consts[93])))
	g8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(p)%32))&c)+uint32(_consts[92])))
	g9 = *(*int32)(unsafe.Add(a, uint32(aI&n<<(uint(o)%32))+uint32(_consts[91])))
	c9 = g6 ^ (g7 + (g8 - g9)) ^ c7
	ha = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	aJ = base.I32_rotl(gl-c9, ha)
	hb = *(*int32)(unsafe.Add(a, uint32(aJ&n<<(uint(o)%32))+uint32(_consts[91])))
	hc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(p)%32))&c)+uint32(_consts[92])))
	hd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(q)%32))&c)+uint32(_consts[93])))
	he = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(r)%32))&c)+uint32(_consts[94])))
	da = hb + hc ^ hd - he ^ c8
	hf = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	hg = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	aK = base.I32_rotl(da+hf, hg)
	hh = *(*int32)(unsafe.Add(a, uint32(aK&n<<(uint(o)%32))+uint32(_consts[91])))
	hi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(p)%32))&c)+uint32(_consts[92])))
	hj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(q)%32))&c)+uint32(_consts[93])))
	hk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(r)%32))&c)+uint32(_consts[94])))
	db = hh ^ hi - hj + hk ^ c9
	hl = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	hm = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	aL = base.I32_rotl(db^hl, hm)
	hn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(r)%32))&c)+uint32(_consts[94])))
	ho = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(q)%32))&c)+uint32(_consts[93])))
	hp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(p)%32))&c)+uint32(_consts[92])))
	hq = *(*int32)(unsafe.Add(a, uint32(aL&n<<(uint(o)%32))+uint32(_consts[91])))
	bR = hn ^ (ho + (hp - hq)) ^ da
	hr = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	aM = base.I32_rotl(gk-bR, hr)
	hs = *(*int32)(unsafe.Add(a, uint32(aM&n<<(uint(o)%32))+uint32(_consts[91])))
	ht = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(p)%32))&c)+uint32(_consts[92])))
	hu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(q)%32))&c)+uint32(_consts[93])))
	hv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(r)%32))&c)+uint32(_consts[94])))
	bS = hs + ht ^ hu - hv ^ db
	hw = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if hw != 0 {
		goto A
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	hy = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	hz = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	aN = base.I32_rotl(hy+bS, hz)
	aO = 255
	aP = 2
	hA = *(*int32)(unsafe.Add(a, uint32(aN&aO<<(uint(aP)%32))+uint32(_consts[91])))
	aQ = 6
	s = 1020
	hB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aQ)%32))&s)+uint32(_consts[92])))
	aR = 22
	hC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aR)%32))&s)+uint32(_consts[93])))
	aS = 14
	hD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aS)%32))&s)+uint32(_consts[94])))
	dc = hA ^ hB - hC + hD ^ bR
	hE = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	hF = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	aT = base.I32_rotl(dc^hE, hF)
	hG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aS)%32))&s)+uint32(_consts[94])))
	hH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aR)%32))&s)+uint32(_consts[93])))
	hI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aQ)%32))&s)+uint32(_consts[92])))
	hJ = *(*int32)(unsafe.Add(a, uint32(aT&aO<<(uint(aP)%32))+uint32(_consts[91])))
	dd = hG ^ (hH + (hI - hJ)) ^ bS
	hK = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	aU = base.I32_rotl(hx-dd, hK)
	hL = *(*int32)(unsafe.Add(a, uint32(aU&aO<<(uint(aP)%32))+uint32(_consts[91])))
	hM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aQ)%32))&s)+uint32(_consts[92])))
	hN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aR)%32))&s)+uint32(_consts[93])))
	hO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aS)%32))&s)+uint32(_consts[94])))
	de = hL + hM ^ hN - hO ^ dc
	hP = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	hQ = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	aV = base.I32_rotl(de+hP, hQ)
	hR = *(*int32)(unsafe.Add(a, uint32(aV&aO<<(uint(aP)%32))+uint32(_consts[91])))
	hS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(aQ)%32))&s)+uint32(_consts[92])))
	hT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(aR)%32))&s)+uint32(_consts[93])))
	hU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(aS)%32))&s)+uint32(_consts[94])))
	df = de
	dg = hR ^ hS - hT + hU ^ dd
B:
	*(*int32)(unsafe.Add(a, uint32(aA))) = dg
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = df
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(I)+7)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*uint8)(unsafe.Add(a, uint32(I)+3)) = uint8(V)
	dh = 8
	di = int32(uint32(U) >> (uint(dh) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+6)) = uint8(di)
	dj = 16
	dk = int32(uint32(U) >> (uint(dj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+5)) = uint8(dk)
	dl = 24
	dm = int32(uint32(U) >> (uint(dl) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+4)) = uint8(dm)
	dn = int32(uint32(V) >> (uint(dh) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(dn)
	do = int32(uint32(V) >> (uint(dj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(do)
	dp = int32(uint32(V) >> (uint(dl) % 32))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(dp)
	dq = di
	dr = dp
	ds = dk
	dt = do
	du = dm
	dv = U
	dw = V
	dx = dn
C:
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(dq)
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(du)
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(dw)
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(dx)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(dt)
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(dr)
	ev = dv
	goto u
v:
	ac = l0
	G = l1
	bM = l2
	cb = aa
	cc = ab
D:
	bN = *(*int32)(unsafe.Add(a, uint32(ac)))
	cd = 16
	ce = -16711936
	R = 8
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = int32(uint32((bN^base.I32_rotr(bN, cd))&ce)>>(uint(R)%32)) ^ base.I32_rotr(bN, R) ^ cc
	bO = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = int32(uint32((bO^base.I32_rotr(bO, cd))&ce)>>(uint(R)%32)) ^ base.I32_rotr(bO, R) ^ cb
	ad = f + R
	ex = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	ey = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	ez = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	eA = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(ad)))
	cf = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(l3)))
	eD = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ae = base.I32_rotl(cf+eC, eD)
	g = 255
	h = 2
	eE = *(*int32)(unsafe.Add(a, uint32(ae&g<<(uint(h)%32))+uint32(_consts[91])))
	i = 6
	b = 1020
	eF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(i)%32))&b)+uint32(_consts[92])))
	j = 22
	eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(j)%32))&b)+uint32(_consts[93])))
	k = 14
	eH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(k)%32))&b)+uint32(_consts[94])))
	cg = eB ^ (eE ^ eF - eG + eH)
	eI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	af = base.I32_rotl(cg^eI, eJ)
	eK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(k)%32))&b)+uint32(_consts[94])))
	eL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(j)%32))&b)+uint32(_consts[93])))
	eM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(i)%32))&b)+uint32(_consts[92])))
	eN = *(*int32)(unsafe.Add(a, uint32(af&g<<(uint(h)%32))+uint32(_consts[91])))
	ch = eK ^ (eL + (eM - eN)) ^ cf
	eO = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ag = base.I32_rotl(eA-ch, eO)
	eP = *(*int32)(unsafe.Add(a, uint32(ag&g<<(uint(h)%32))+uint32(_consts[91])))
	eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(i)%32))&b)+uint32(_consts[92])))
	eR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(j)%32))&b)+uint32(_consts[93])))
	eS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(k)%32))&b)+uint32(_consts[94])))
	ci = eP + eQ ^ eR - eS ^ cg
	eT = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	eU = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	ah = base.I32_rotl(ci+eT, eU)
	eV = *(*int32)(unsafe.Add(a, uint32(ah&g<<(uint(h)%32))+uint32(_consts[91])))
	eW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(i)%32))&b)+uint32(_consts[92])))
	eX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(j)%32))&b)+uint32(_consts[93])))
	eY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(k)%32))&b)+uint32(_consts[94])))
	cj = eV ^ eW - eX + eY ^ ch
	eZ = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	e0 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	ai = base.I32_rotl(cj^eZ, e0)
	e1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(k)%32))&b)+uint32(_consts[94])))
	e2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(j)%32))&b)+uint32(_consts[93])))
	e3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(i)%32))&b)+uint32(_consts[92])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ai&g<<(uint(h)%32))+uint32(_consts[91])))
	ck = e1 ^ (e2 + (e3 - e4)) ^ ci
	e5 = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	aj = base.I32_rotl(ez-ck, e5)
	e6 = *(*int32)(unsafe.Add(a, uint32(aj&g<<(uint(h)%32))+uint32(_consts[91])))
	e7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(i)%32))&b)+uint32(_consts[92])))
	e8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(j)%32))&b)+uint32(_consts[93])))
	e9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(k)%32))&b)+uint32(_consts[94])))
	cl = e6 + e7 ^ e8 - e9 ^ cj
	fa = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	fb = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	ak = base.I32_rotl(cl+fa, fb)
	fc = *(*int32)(unsafe.Add(a, uint32(ak&g<<(uint(h)%32))+uint32(_consts[91])))
	fd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(i)%32))&b)+uint32(_consts[92])))
	fe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(j)%32))&b)+uint32(_consts[93])))
	ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(k)%32))&b)+uint32(_consts[94])))
	cm = fc ^ fd - fe + ff ^ ck
	fg = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	fh = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	al = base.I32_rotl(cm^fg, fh)
	fi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(k)%32))&b)+uint32(_consts[94])))
	fj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(j)%32))&b)+uint32(_consts[93])))
	fk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(i)%32))&b)+uint32(_consts[92])))
	fl = *(*int32)(unsafe.Add(a, uint32(al&g<<(uint(h)%32))+uint32(_consts[91])))
	cn = fi ^ (fj + (fk - fl)) ^ cl
	fm = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	am = base.I32_rotl(ey-cn, fm)
	fn = *(*int32)(unsafe.Add(a, uint32(am&g<<(uint(h)%32))+uint32(_consts[91])))
	fo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(i)%32))&b)+uint32(_consts[92])))
	fp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(j)%32))&b)+uint32(_consts[93])))
	fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(k)%32))&b)+uint32(_consts[94])))
	co = fn + fo ^ fp - fq ^ cm
	fr = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	fs = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	an = base.I32_rotl(co+fr, fs)
	ft = *(*int32)(unsafe.Add(a, uint32(an&g<<(uint(h)%32))+uint32(_consts[91])))
	fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(i)%32))&b)+uint32(_consts[92])))
	fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(j)%32))&b)+uint32(_consts[93])))
	fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(k)%32))&b)+uint32(_consts[94])))
	cp = ft ^ fu - fv + fw ^ cn
	fx = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	fy = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	ao = base.I32_rotl(cp^fx, fy)
	fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(k)%32))&b)+uint32(_consts[94])))
	fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(j)%32))&b)+uint32(_consts[93])))
	fB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(i)%32))&b)+uint32(_consts[92])))
	fC = *(*int32)(unsafe.Add(a, uint32(ao&g<<(uint(h)%32))+uint32(_consts[91])))
	bP = fz ^ (fA + (fB - fC)) ^ co
	fD = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	ap = base.I32_rotl(ex-bP, fD)
	fE = *(*int32)(unsafe.Add(a, uint32(ap&g<<(uint(h)%32))+uint32(_consts[91])))
	fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(i)%32))&b)+uint32(_consts[92])))
	fG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(j)%32))&b)+uint32(_consts[93])))
	fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(k)%32))&b)+uint32(_consts[94])))
	bQ = fE + fF ^ fG - fH ^ cp
	fI = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if fI != 0 {
		goto E
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	fK = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	fL = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	aq = base.I32_rotl(fK+bQ, fL)
	ar = 255
	as = 2
	fM = *(*int32)(unsafe.Add(a, uint32(aq&ar<<(uint(as)%32))+uint32(_consts[91])))
	at = 6
	l = 1020
	fN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(at)%32))&l)+uint32(_consts[92])))
	au = 22
	fO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(au)%32))&l)+uint32(_consts[93])))
	av = 14
	fP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(av)%32))&l)+uint32(_consts[94])))
	cq = fM ^ fN - fO + fP ^ bP
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	aw = base.I32_rotl(cq^fQ, fR)
	fS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(av)%32))&l)+uint32(_consts[94])))
	fT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(au)%32))&l)+uint32(_consts[93])))
	fU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(at)%32))&l)+uint32(_consts[92])))
	fV = *(*int32)(unsafe.Add(a, uint32(aw&ar<<(uint(as)%32))+uint32(_consts[91])))
	cr = fS ^ (fT + (fU - fV)) ^ bQ
	fW = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	ax = base.I32_rotl(fJ-cr, fW)
	fX = *(*int32)(unsafe.Add(a, uint32(ax&ar<<(uint(as)%32))+uint32(_consts[91])))
	fY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(at)%32))&l)+uint32(_consts[92])))
	fZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(au)%32))&l)+uint32(_consts[93])))
	f0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(av)%32))&l)+uint32(_consts[94])))
	cs = fX + fY ^ fZ - f0 ^ cq
	f1 = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	f2 = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	ay = base.I32_rotl(cs+f1, f2)
	f3 = *(*int32)(unsafe.Add(a, uint32(ay&ar<<(uint(as)%32))+uint32(_consts[91])))
	f4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(at)%32))&l)+uint32(_consts[92])))
	f5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(au)%32))&l)+uint32(_consts[93])))
	f6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(av)%32))&l)+uint32(_consts[94])))
	ct = cs
	cu = f3 ^ f4 - f5 + f6 ^ cr
F:
	*(*int32)(unsafe.Add(a, uint32(ad))) = cu
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ct
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(G+7))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*uint8)(unsafe.Add(a, uint32(G+3))) = uint8(O)
	S = 8
	f7 = int32(uint32(N) >> (uint(S) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+6))) = uint8(f7)
	cv = 16
	f8 = int32(uint32(N) >> (uint(cv) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+5))) = uint8(f8)
	cw = 24
	f9 = int32(uint32(N) >> (uint(cw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+4))) = uint8(f9)
	ga = int32(uint32(O) >> (uint(S) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+2))) = uint8(ga)
	gb = int32(uint32(O) >> (uint(cv) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G+1))) = uint8(gb)
	gc = int32(uint32(O) >> (uint(cw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(gc)
	cx = ac + S
	cy = G + S
	cz = bM - S
	if 15 < uint32(bM) {
		ac = cx
		G = cy
		bM = cz
		cb = N
		cc = O
		goto D
	}
	cA = cx
	I = cy
	az = cz
	F = N
	J = O
	goto w
E:
	ct = bP
	cu = bQ
	goto F
x:
	cB = 8
	cC = 16
	cD = 24
	dq = int32(uint32(F) >> (uint(cB) % 32))
	dr = int32(uint32(J) >> (uint(cD) % 32))
	ds = int32(uint32(F) >> (uint(cC) % 32))
	dt = int32(uint32(J) >> (uint(cC) % 32))
	du = int32(uint32(F) >> (uint(cD) % 32))
	dv = F
	dw = J
	dx = int32(uint32(J) >> (uint(cB) % 32))
	goto C
h:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(cW-1))))
	cZ = cY
	c0 = gj<<24 | cX ^ J
	goto z
i:
	cV = cS - 1
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	cW = cV
	cX = gi<<16 | cT
	cY = cU
	goto h
j:
	cR = cO - 1
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	cS = cR
	cT = gh<<8 | cP
	cU = cQ
	goto i
k:
	cN = cL - 1
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	cO = cN
	cP = gg
	cQ = cM
	goto j
l:
	cK = cI - 1
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	cL = cK
	cM = gf<<24 | cJ ^ F
	goto k
m:
	cH = cF - 1
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	cI = cH
	cJ = ge<<16 | cG
	goto l
y:
	cE = K - 1
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	cF = cE
	cG = gd << 8
	goto m
A:
	df = bR
	dg = bS
	goto B
o:
	aW = l0
	H = l1
	bT = l2
	dy = aa
	dz = ab
G:
	bU = *(*int32)(unsafe.Add(a, uint32(aW)))
	dA = 16
	dB = -16711936
	W = 8
	bV = int32(uint32((bU^base.I32_rotr(bU, dA))&dB)>>(uint(W)%32)) ^ base.I32_rotr(bU, W)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	bX = int32(uint32((bW^base.I32_rotr(bW, dA))&dB)>>(uint(W)%32)) ^ base.I32_rotr(bW, W)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bX
	aX = f + W
	bY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(aX)))
	hV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(l3)))
	hX = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if hX == 0 {
		goto H
	}
	bZ = bY
	dG = dC
I:
	in = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	io = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	ip = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	iq = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	ir = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	a7 = base.I32_rotl(iq-bZ, ir)
	u = 255
	v = 2
	is = *(*int32)(unsafe.Add(a, uint32(a7&u<<(uint(v)%32))+uint32(_consts[91])))
	w = 6
	d = 1020
	it = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(w)%32))&d)+uint32(_consts[92])))
	x = 22
	iu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(x)%32))&d)+uint32(_consts[93])))
	y = 14
	iv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(y)%32))&d)+uint32(_consts[94])))
	dH = is + it ^ iu - iv ^ dG
	iw = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	ix = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	a8 = base.I32_rotl(dH^iw, ix)
	iy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(y)%32))&d)+uint32(_consts[94])))
	iz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(x)%32))&d)+uint32(_consts[93])))
	iA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(w)%32))&d)+uint32(_consts[92])))
	iB = *(*int32)(unsafe.Add(a, uint32(a8&u<<(uint(v)%32))+uint32(_consts[91])))
	dI = iy ^ (iz + (iA - iB)) ^ bZ
	iC = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	iD = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	a9 = base.I32_rotl(dI+iC, iD)
	iE = *(*int32)(unsafe.Add(a, uint32(a9&u<<(uint(v)%32))+uint32(_consts[91])))
	iF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(w)%32))&d)+uint32(_consts[92])))
	iG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(x)%32))&d)+uint32(_consts[93])))
	iH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(y)%32))&d)+uint32(_consts[94])))
	dJ = iE ^ iF - iG + iH ^ dH
	iI = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	ba = base.I32_rotl(ip-dJ, iI)
	iJ = *(*int32)(unsafe.Add(a, uint32(ba&u<<(uint(v)%32))+uint32(_consts[91])))
	iK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(w)%32))&d)+uint32(_consts[92])))
	iL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(x)%32))&d)+uint32(_consts[93])))
	iM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(y)%32))&d)+uint32(_consts[94])))
	dK = iJ + iK ^ iL - iM ^ dI
	iN = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	iO = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	bb = base.I32_rotl(dK^iN, iO)
	iP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(y)%32))&d)+uint32(_consts[94])))
	iQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(x)%32))&d)+uint32(_consts[93])))
	iR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(w)%32))&d)+uint32(_consts[92])))
	iS = *(*int32)(unsafe.Add(a, uint32(bb&u<<(uint(v)%32))+uint32(_consts[91])))
	dL = iP ^ (iQ + (iR - iS)) ^ dJ
	iT = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	iU = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	bc = base.I32_rotl(dL+iT, iU)
	iV = *(*int32)(unsafe.Add(a, uint32(bc&u<<(uint(v)%32))+uint32(_consts[91])))
	iW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(w)%32))&d)+uint32(_consts[92])))
	iX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(x)%32))&d)+uint32(_consts[93])))
	iY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(y)%32))&d)+uint32(_consts[94])))
	dM = iV ^ iW - iX + iY ^ dK
	iZ = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	bd = base.I32_rotl(io-dM, iZ)
	i0 = *(*int32)(unsafe.Add(a, uint32(bd&u<<(uint(v)%32))+uint32(_consts[91])))
	i1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(w)%32))&d)+uint32(_consts[92])))
	i2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(x)%32))&d)+uint32(_consts[93])))
	i3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(y)%32))&d)+uint32(_consts[94])))
	dN = i0 + i1 ^ i2 - i3 ^ dL
	i4 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	i5 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	be = base.I32_rotl(dN^i4, i5)
	i6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(y)%32))&d)+uint32(_consts[94])))
	i7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(x)%32))&d)+uint32(_consts[93])))
	i8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(w)%32))&d)+uint32(_consts[92])))
	i9 = *(*int32)(unsafe.Add(a, uint32(be&u<<(uint(v)%32))+uint32(_consts[91])))
	dO = i6 ^ (i7 + (i8 - i9)) ^ dM
	ja = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	jb = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bf = base.I32_rotl(dO+ja, jb)
	jc = *(*int32)(unsafe.Add(a, uint32(bf&u<<(uint(v)%32))+uint32(_consts[91])))
	jd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(w)%32))&d)+uint32(_consts[92])))
	je = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(x)%32))&d)+uint32(_consts[93])))
	jf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(y)%32))&d)+uint32(_consts[94])))
	dP = jc ^ jd - je + jf ^ dN
	jg = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bg = base.I32_rotl(in-dP, jg)
	jh = *(*int32)(unsafe.Add(a, uint32(bg&u<<(uint(v)%32))+uint32(_consts[91])))
	ji = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(w)%32))&d)+uint32(_consts[92])))
	jj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(x)%32))&d)+uint32(_consts[93])))
	jk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(y)%32))&d)+uint32(_consts[94])))
	dQ = jh + ji ^ jj - jk ^ dO
	jl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	jm = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bh = base.I32_rotl(dQ^jl, jm)
	jn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(y)%32))&d)+uint32(_consts[94])))
	jo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(x)%32))&d)+uint32(_consts[93])))
	jp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(w)%32))&d)+uint32(_consts[92])))
	jq = *(*int32)(unsafe.Add(a, uint32(bh&u<<(uint(v)%32))+uint32(_consts[91])))
	dR = jn ^ (jo + (jp - jq)) ^ dP
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = dR
	bi = base.I32_rotl(dR+hW, hV)
	jr = *(*int32)(unsafe.Add(a, uint32(bi&u<<(uint(v)%32))+uint32(_consts[91])))
	js = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(w)%32))&d)+uint32(_consts[92])))
	jt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(x)%32))&d)+uint32(_consts[93])))
	ju = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(y)%32))&d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(aX))) = jr ^ js - jt + ju ^ dQ
	jv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bj = dy ^ jv
	*(*uint8)(unsafe.Add(a, uint32(H+7))) = uint8(bj)
	jw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bk = dz ^ jw
	*(*uint8)(unsafe.Add(a, uint32(H+3))) = uint8(bk)
	X = 8
	jx = int32(uint32(bj) >> (uint(X) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+6))) = uint8(jx)
	dS = 16
	jy = int32(uint32(bj) >> (uint(dS) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+5))) = uint8(jy)
	dT = 24
	jz = int32(uint32(bj) >> (uint(dT) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+4))) = uint8(jz)
	jA = int32(uint32(bk) >> (uint(X) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+2))) = uint8(jA)
	jB = int32(uint32(bk) >> (uint(dS) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H+1))) = uint8(jB)
	jC = int32(uint32(bk) >> (uint(dT) % 32))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(jC)
	dU = aW + X
	dV = H + X
	dW = bT - X
	if 15 < uint32(bT) {
		aW = dU
		H = dV
		bT = dW
		dy = bX
		dz = bV
		goto G
	}
	b0 = dU
	dX = dV
	bl = dW
	b1 = bX
	b2 = bV
	goto p
H:
	hY = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	hZ = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	h0 = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	aY = base.I32_rotl(hZ+bY, h0)
	aZ = 255
	a0 = 2
	h1 = *(*int32)(unsafe.Add(a, uint32(aY&aZ<<(uint(a0)%32))+uint32(_consts[91])))
	a1 = 6
	t = 1020
	h2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(a1)%32))&t)+uint32(_consts[92])))
	a2 = 22
	h3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(a2)%32))&t)+uint32(_consts[93])))
	a3 = 14
	h4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(a3)%32))&t)+uint32(_consts[94])))
	dD = h1 ^ h2 - h3 + h4 ^ dC
	h5 = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	a4 = base.I32_rotl(hY-dD, h5)
	h6 = *(*int32)(unsafe.Add(a, uint32(a4&aZ<<(uint(a0)%32))+uint32(_consts[91])))
	h7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a1)%32))&t)+uint32(_consts[92])))
	h8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a2)%32))&t)+uint32(_consts[93])))
	h9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a3)%32))&t)+uint32(_consts[94])))
	dE = h6 + h7 ^ h8 - h9 ^ bY
	ia = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	ib = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	a5 = base.I32_rotl(dE^ia, ib)
	ic = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a3)%32))&t)+uint32(_consts[94])))
	id = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a2)%32))&t)+uint32(_consts[93])))
	ie = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a1)%32))&t)+uint32(_consts[92])))
	ig = *(*int32)(unsafe.Add(a, uint32(a5&aZ<<(uint(a0)%32))+uint32(_consts[91])))
	dF = ic ^ (id + (ie - ig)) ^ dD
	ih = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	ii = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	a6 = base.I32_rotl(dF+ih, ii)
	ij = *(*int32)(unsafe.Add(a, uint32(a6&aZ<<(uint(a0)%32))+uint32(_consts[91])))
	ik = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a1)%32))&t)+uint32(_consts[92])))
	il = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a2)%32))&t)+uint32(_consts[93])))
	im = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a3)%32))&t)+uint32(_consts[94])))
	bZ = ij ^ ik - il + im ^ dE
	dG = dF
	goto I
q:
	P = b2
	Q = b1
	goto g
r:
	jG = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	jH = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	jI = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	bn = base.I32_rotl(jH+b7, jI)
	bo = 255
	bp = 2
	jJ = *(*int32)(unsafe.Add(a, uint32(bn&bo<<(uint(bp)%32))+uint32(_consts[91])))
	bq = 6
	z = 1020
	jK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(bq)%32))&z)+uint32(_consts[92])))
	br = 22
	jL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(br)%32))&z)+uint32(_consts[93])))
	bs = 14
	jM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(bs)%32))&z)+uint32(_consts[94])))
	d1 = jJ ^ jK - jL + jM ^ d0
	jN = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	bt = base.I32_rotl(jG-d1, jN)
	jO = *(*int32)(unsafe.Add(a, uint32(bt&bo<<(uint(bp)%32))+uint32(_consts[91])))
	jP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(bq)%32))&z)+uint32(_consts[92])))
	jQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(br)%32))&z)+uint32(_consts[93])))
	jR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(bs)%32))&z)+uint32(_consts[94])))
	d2 = jO + jP ^ jQ - jR ^ b7
	jS = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	jT = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	bu = base.I32_rotl(d2^jS, jT)
	jU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(bs)%32))&z)+uint32(_consts[94])))
	jV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(br)%32))&z)+uint32(_consts[93])))
	jW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(bq)%32))&z)+uint32(_consts[92])))
	jX = *(*int32)(unsafe.Add(a, uint32(bu&bo<<(uint(bp)%32))+uint32(_consts[91])))
	d3 = jU ^ (jV + (jW - jX)) ^ d1
	jY = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	jZ = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	bv = base.I32_rotl(d3+jY, jZ)
	j0 = *(*int32)(unsafe.Add(a, uint32(bv&bo<<(uint(bp)%32))+uint32(_consts[91])))
	j1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(bq)%32))&z)+uint32(_consts[92])))
	j2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(br)%32))&z)+uint32(_consts[93])))
	j3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(bs)%32))&z)+uint32(_consts[94])))
	b8 = j0 ^ j1 - j2 + j3 ^ d2
	d4 = d3
	goto s
a:
	lj = int32(uint32(bI) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(er-1))) = uint8(lj)
	P = b6
	Q = b4
	goto g
b:
	eq = ep - 1
	li = int32(uint32(bI) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(eq))) = uint8(li)
	er = eq
	goto a
c:
	eo = en - 1
	lh = int32(uint32(bI) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(eo))) = uint8(lh)
	ep = eo
	goto b
d:
	em = el - 1
	*(*uint8)(unsafe.Add(a, uint32(em))) = uint8(bI)
	en = em
	goto c
e:
	ek = ej - 1
	lg = int32(uint32(b9) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(lg)
	el = ek
	goto d
f:
	ei = eh - 1
	lf = int32(uint32(b9) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ei))) = uint8(lf)
	ej = ei
	goto e
t:
	eg = L - 1
	le = int32(uint32(b9) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(eg))) = uint8(le)
	eh = eg
	goto f
}
func Fn22687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aT, n, aU, aV, h, o, b, j, H, aW, w, aX, I, x, J, y int32
	var aY, p, aZ, z, K, a0, L, a1, N, a2, a3, q, O, P, a4, a5 int32
	var A, Q, a6, a7, r, R, a8, a9, k, S, ba, bb, s, T, B, U int32
	var V, c, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, d, i, C, bc, e, D, ap, aq, t, u, ar int32
	var l, E, as, at, au, F, av, G, aw, bd, v, be, ax, ay, az, f int32
	var g, bf, bg, aA, aB, aC, aD, aE, aF, bh, bi, aG, aH, aI, aJ, aK int32
	var aL, bj, bk, aM, aN, bl, bm, aO, aP, bn, bo, aQ, aR, bp, bq, aS int32
	aT = m.G0
	n = aT - 384
	m.G0 = n
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	o = 0
	for {
		b = o + n
		j = o + aV
		H = 192
		aW = *(*int32)(unsafe.Add(a, uint32(j+H)))
		w = 96
		aX = int32(*(*int16)(unsafe.Add(a, uint32(h+w))))
		I = aW * aX
		x = 13
		J = I << (uint(x) % 32)
		y = -64
		aY = *(*int32)(unsafe.Add(a, uint32(j-y)))
		p = 32
		aZ = int32(*(*int16)(unsafe.Add(a, uint32(h+p))))
		z = aY * aZ
		K = J + z*11190
		a0 = int32(*(*int16)(unsafe.Add(a, uint32(h-y))))
		L = 128
		a1 = *(*int32)(unsafe.Add(a, uint32(j+L)))
		N = a0 * a1 * 10033
		a2 = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		a3 = *(*int32)(unsafe.Add(a, uint32(j)))
		q = a2*a3<<(uint(x)%32) | 1024
		O = N + q
		P = K + O
		a4 = *(*int32)(unsafe.Add(a, uint32(j+w)))
		a5 = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		A = a4 * a5
		Q = A * 10703
		a6 = *(*int32)(unsafe.Add(a, uint32(j+p)))
		a7 = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		r = a6 * a7
		R = 224
		a8 = *(*int32)(unsafe.Add(a, uint32(j+R)))
		a9 = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		k = a8 * a9
		S = 160
		ba = *(*int32)(unsafe.Add(a, uint32(j+S)))
		bb = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		s = ba * bb
		T = s + r
		B = (k + T) * 7053
		U = B + T*2139
		V = Q + r*2295 + U
		c = 11
		*(*int32)(unsafe.Add(a, uint32(b+352))) = (P - V) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b))) = (P + V) >> (uint(c) % 32)
		W = (z - I) << (uint(x) % 32)
		X = W + q
		Y = r - k
		Z = A - s
		aa = (Y + Z) * 4433
		ab = aa + Y*6270
		*(*int32)(unsafe.Add(a, uint32(b+320))) = (X - ab) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+p))) = (X + ab) >> (uint(c) % 32)
		ac = A * -4433
		ad = (s + k) * -8565
		ae = ac + s*-12112 + ad + U
		af = z*2998 - J
		ag = q - N
		ah = af + ag
		*(*int32)(unsafe.Add(a, uint32(b-y))) = (ae + ah) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+288))) = (ah - ae) >> (uint(c) % 32)
		ai = k*12998 - Q + B + ad
		aj = ag - af
		*(*int32)(unsafe.Add(a, uint32(b+w))) = (ai + aj) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+256))) = (aj - ai) >> (uint(c) % 32)
		ak = aa + Z*-15137
		al = q - W
		*(*int32)(unsafe.Add(a, uint32(b+L))) = (ak + al) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+R))) = (al - ak) >> (uint(c) % 32)
		am = ac + r*-5540 + k*-16244 + B
		an = O - K
		*(*int32)(unsafe.Add(a, uint32(b+S))) = (am + an) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+H))) = (an - am) >> (uint(c) % 32)
		ao = o + 4
		if ao != p {
			h = h + 2
			o = ao
			continue
		}
		break
		break
	}
	d = aU + 128
	i = n
	C = 0
	for {
		bc = *(*int32)(unsafe.Add(a, uint32(l3+C)))
		e = bc + l4
		D = *(*int32)(unsafe.Add(a, uint32(i+12)))
		ap = D * 10703
		aq = 4
		t = *(*int32)(unsafe.Add(a, uint32(i+aq)))
		u = *(*int32)(unsafe.Add(a, uint32(i+20)))
		ar = u + t
		l = *(*int32)(unsafe.Add(a, uint32(i+28)))
		E = (ar + l) * 7053
		as = E + ar*2139
		at = ap + t*2295 + as
		au = *(*int32)(unsafe.Add(a, uint32(i+24)))
		F = 13
		av = au << (uint(F) % 32)
		G = *(*int32)(unsafe.Add(a, uint32(i+8)))
		aw = av + G*11190
		bd = *(*int32)(unsafe.Add(a, uint32(i)))
		v = bd<<(uint(F)%32) + 131072
		be = *(*int32)(unsafe.Add(a, uint32(i+16)))
		ax = be * 10033
		ay = v + ax
		az = aw + ay
		f = 18
		g = 1023
		bf = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(at+az)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bf)
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(az-at)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(bg)
		aA = t - l
		aB = D - u
		aC = (aA + aB) * 4433
		aD = aC + aA*6270
		aE = (G - au) << (uint(F) % 32)
		aF = aE + v
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aD+aF)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bh)
		bi = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aF-aD)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(bi)
		aG = D * -4433
		aH = (u + l) * -8565
		aI = aG + u*-12112 + aH + as
		aJ = G*2998 - av
		aK = v - ax
		aL = aJ + aK
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aI+aL)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bj)
		bk = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aL-aI)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(bk)
		aM = l*12998 - ap + E + aH
		aN = aK - aJ
		bl = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aM+aN)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(bl)
		bm = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aN-aM)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bm)
		aO = aC + aB*-15137
		aP = v - aE
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aO+aP)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bn)
		bo = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aP-aO)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(bo)
		aQ = aG + t*-5540 + l*-16244 + E
		aR = ay - aw
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aQ+aR)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(bp)
		bq = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aR-aQ)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(bq)
		aS = C + aq
		if aS != 48 {
			i = i + 32
			C = aS
			continue
		}
		break
		break
	}
	m.G0 = n + 384
	return
}
func Fn23141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, aL, b, aM, p, aN, ae, aO, aP, Q, aQ, g, R, D, af, ag int32
	var E, ah, F, ai, G, aj, H, d, ak, al, am, an, ao, i, ap, c int32
	var h, w, q, x, r, aR, aS, aq, S, aT, ar, as, at, au, T, U int32
	var av, aw, V, I, e, ax, ay, aU, az, W, aA, y, aB, aC, J, X int32
	var K, s, t, Y, u, Z, aa, ab, aV, aD, aE, j, l, v, aF, aG int32
	var aW, L, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, f, aH, ac, aI, aJ, z, k, bd, aK, A, N, O, B, o int32
	var be, P, bf, bg, bh, ad, bi, C int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc int64
	n = 0
	aL = m.G0
	b = aL - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	aM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if n < aM {
		C = n
		goto b
	}
	p = Fn25405(m, 140)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	if p != 0 {
		goto p
	}
	ad = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ad < bi {
		C = ad
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	C = ad
b:
	m.G0 = b + 144
	return C
e:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 23894060
	*(*int32)(unsafe.Add(a, uint32(p))) = 23894024
	ae = 0
	base.MemoryFill(m, p+72, ae, int32(65))
	aO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ae < aO {
		goto q
	}
	g = p
r:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if R == 0 {
		P = n
		goto f
	}
	D = 8
	af = R + D
	ag = 120
	E = g + ag
	ah = 104
	F = g + ah
	ai = 88
	G = g + ai
	aj = 72
	H = g + aj
	d = g + D
	ak = 4
	al = R + ak
	am = b + ag
	an = b + ah
	ao = b + ai
	i = b + D
	ap = b + aj
	c = b + ak
	h = n
	w = n
	q = 2147483647
	x = -1
	r = n
s:
	if w != 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(al+h<<2)))
	if aS != 0 {
		goto g
	}
u:
	if h == 51 {
		o = r
		goto h
	}
	aq = h - 51
	S = af + h<<2
v:
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if aT != 0 {
		goto g
	}
	ar = aq + 1
	if ar != 0 {
		aq = ar
		S = S + 4
		goto v
	}
	o = r
h:
	if l5 == 0 {
		P = o
		goto f
	}
	if o == 0 {
		P = o
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l5))) = be
	P = o
f:
	if g != 0 {
		goto w
	}
k:
	C = P
	goto b
q:
	Fn24872(m, p)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	Q = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Q < aQ {
		C = Q
		goto b
	}
	g = Q
	goto r
g:
	if w != 0 {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(al+h<<2)))
	if at != 0 {
		V = h
		I = at
		goto l
	}
y:
	au = h + 1
	if au == 52 {
		goto m
	}
	T = au
	U = af + h<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if av == 0 {
		goto A
	}
	V = T
	I = av
l:
	e = *(*int32)(unsafe.Add(a, uint32(I)+68))
	bj = *(*int64)(unsafe.Add(a, uint32(e)+60))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(e)+44))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(e)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(e)+76))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(e)+68))
	*(*int64)(unsafe.Add(a, uint32(H))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(e)+92))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(e)+84))
	*(*int64)(unsafe.Add(a, uint32(G))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(e)+100))
	*(*int64)(unsafe.Add(a, uint32(F))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(e)+108))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(e)+116))
	*(*int64)(unsafe.Add(a, uint32(E))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(e)+124))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = by
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+132)))
	*(*uint8)(unsafe.Add(a, uint32(g)+136)) = uint8(ax)
	az = ax
	W = V
	aA = I
B:
	bz = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23894060
	*(*int32)(unsafe.Add(a, uint32(b))) = 23894024
	bH = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(an))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(am))) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = bO
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(az)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	if y == 0 {
		goto n
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bQ = *(*int64)(unsafe.Add(a, uint32(y)+72))
	aB = 80
	bR = *(*int64)(unsafe.Add(a, uint32(b+aB)))
	bS = *(*int64)(unsafe.Add(a, uint32(y+aB)))
	if bP^bQ|(bR^bS) != 0 {
		goto n
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bU = *(*int64)(unsafe.Add(a, uint32(y)+88))
	aC = 96
	bV = *(*int64)(unsafe.Add(a, uint32(b+aC)))
	bW = *(*int64)(unsafe.Add(a, uint32(y+aC)))
	if bT^bU|(bV^bW) == 0 {
		N = q
		O = x
		B = r
		goto i
	}
n:
	J = 0
	X = J
	K = i
	s = J
	t = J
	Y = l1 + D
	u = J
C:
	Z = int32(1) << (uint(X) % 32)
	if Z&l2 != 0 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if aV == 0 {
		j = s
		l = t
		v = u
		goto c
	}
E:
	j = s + 65536
	l = t
	v = int32(int64(Z) | int64(u))
c:
	aF = 4
	aG = X + 1
	if aG != 16 {
		X = aG
		K = K + aF
		s = j
		t = l
		Y = Y + aF
		u = v
		goto C
	}
	if q <= j {
		goto F
	}
G:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	L = b + 140
	if L != 0 {
		goto H
	}
I:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+116)))
	if aX != 0 {
		f = 0
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+117)))
	if aY != 0 {
		f = 1
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+118)))
	if aZ != 0 {
		f = 2
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+119)))
	if a0 != 0 {
		f = 3
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if a1 != 0 {
		f = 4
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+121)))
	if a2 != 0 {
		f = 5
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+122)))
	if a3 != 0 {
		f = 6
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+123)))
	if a4 != 0 {
		f = 7
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if a5 != 0 {
		f = 8
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+125)))
	if a6 != 0 {
		f = 9
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+126)))
	if a7 != 0 {
		f = 10
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+127)))
	if a8 != 0 {
		f = 11
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if a9 != 0 {
		f = 12
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+129)))
	if ba != 0 {
		f = 13
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+130)))
	if bb != 0 {
		f = 14
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+131)))
	if bc == 0 {
		goto J
	}
	f = 15
a:
	aH = b + 104
	ac = int32(*(*int8)(unsafe.Add(a, uint32(f+aH))))
	if uint32(ac-65) < 26 {
		goto K
	}
	if 25 < uint32(ac-97) {
		goto L
	}
	aI = -280
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+aW+ac&65535<<2)))
	if aJ != 0 {
		goto N
	}
O:
	A = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = l
	if j == 0 {
		o = A
		goto h
	}
	N = j
	O = l
	B = A
i:
	if W < 52 {
		h = W
		w = aA
		q = N
		x = O
		r = B
		goto s
	}
	o = B
	goto h
t:
	aR = *(*int32)(unsafe.Add(a, uint32(w)+140))
	if aR == 0 {
		goto u
	}
	goto g
m:
	ay = 0
	base.MemoryFill(m, d, ay, int32(128))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+136)))
	az = aU
	W = 52
	aA = ay
	goto B
x:
	as = *(*int32)(unsafe.Add(a, uint32(w)+140))
	if as == 0 {
		goto y
	}
	V = h
	I = as
	goto l
A:
	aw = T + 1
	if aw != 52 {
		T = aw
		U = U + 4
		goto z
	}
	goto m
P:
	aD = aa - ab
	aE = aD >> 31
	j = aD ^ aE - aE + s
	l = t
	v = u
	goto c
D:
	aa = *(*int32)(unsafe.Add(a, uint32(Y)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if aa == ab {
		j = s
		l = t
		v = u
		goto c
	}
	if aa == 0 {
		goto E
	}
	if ab != 0 {
		goto P
	}
	j = s + 4096
	l = int32(int64(Z) | int64(t))
	v = u
	goto c
F:
	if j != q {
		N = q
		O = x
		B = r
		goto i
	}
	if l <= x {
		N = q
		O = x
		B = r
		goto i
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	goto I
J:
	A = 0
	goto j
K:
	aI = -256
	goto M
L:
	A = 0
	goto j
N:
	z = aJ
Q:
	k = *(*int32)(unsafe.Add(a, uint32(z)+68))
	if L != 0 {
		goto R
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(k)+100))
	b6 = *(*int64)(unsafe.Add(a, uint32(aH)))
	b7 = *(*int64)(unsafe.Add(a, uint32(k+108)))
	b8 = *(*int64)(unsafe.Add(a, uint32(b+112)))
	if b5^b6|(b7^b8) != 0 {
		goto d
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(k)+116))
	ca = *(*int64)(unsafe.Add(a, uint32(c)+116))
	cb = *(*int64)(unsafe.Add(a, uint32(k+124)))
	cc = *(*int64)(unsafe.Add(a, uint32(b+128)))
	if b9^ca|(cb^cc) != 0 {
		goto d
	}
o:
	A = z + 72
	goto j
d:
	aK = *(*int32)(unsafe.Add(a, uint32(z)+140))
	if aK != 0 {
		z = aK
		goto Q
	}
	goto O
R:
	bX = *(*int64)(unsafe.Add(a, uint32(k)+68))
	bY = *(*int64)(unsafe.Add(a, uint32(c)+68))
	bZ = *(*int64)(unsafe.Add(a, uint32(k+76)))
	b0 = *(*int64)(unsafe.Add(a, uint32(b+80)))
	if bX^bY|(bZ^b0) != 0 {
		goto d
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(k)+84))
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+84))
	b3 = *(*int64)(unsafe.Add(a, uint32(k+92)))
	b4 = *(*int64)(unsafe.Add(a, uint32(b+96)))
	if b1^b2|(b3^b4) != 0 {
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(z)+136)))
	if bd == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	goto o
w:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m.T0[bg].(func(*base.Module, int32))(m, g)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto e
	}
	goto k
	goto k
}
func Fn24851(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, d, al, am, q, an, ao, ap, c, h, aq, ar, as, at, C, D int32
	var E, F, G, au, H, k, r, av, I, l, s, b, i, aw, ax, ay int32
	var j, J, az, t, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, e, aN, K, aO, L, aP, aQ, aR, u, aS, N, v, O, P, w int32
	var x, y, Q, aT, R, aU, aV, aW, aX, z, A, S, T, U, V, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, W int32
	var X, Y, Z, aa, be, ab, n, B, bf, ac, o, bg, ad, f, bh, bi int32
	var bj, bk, ae, bl, p, bm, af, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, g, bx, by, bz, bA, ag, bB, ah, bC, bD, bE, bF, bG, ai, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, aj, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1 int64
	_, _, _, _, _, _, _ = aQ, a7, a9, bb, bt, bD, bL
	ak = m.G0
	d = ak - 80
	m.G0 = d
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	if al == 0 {
		goto k
	}
l:
	m.G0 = d + 80
	return
k:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+53)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 23940020
	q = Fn26366(m, 15808, 15809, 0, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = q
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao <= 0 {
		goto m
	}
n:
	ap = m.G0
	c = ap - 80
	m.G0 = c
	h = d + 68
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	Fn26790(m, ar, 9355702, h, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < at {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = -1
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = c + 76
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = E + 1
	G = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if G <= F {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	H = 12
	k = au + E*H + H
	r = F
p:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 <= av {
		goto q
	}
	I = r + 1
	if I < G {
		k = k + 12
		r = I
		goto p
	}
	l = 0
e:
	if l == 0 {
		goto c
	}
	s = l
r:
	b = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if b != 23940668 {
		goto s
	}
t:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = c + 76
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = Y + 1
	aa = *(*int32)(unsafe.Add(a, uint32(W)+28))
	if aa <= Z {
		goto u
	}
	be = *(*int32)(unsafe.Add(a, uint32(W)))
	ab = 12
	n = be + Y*ab + ab
	B = Z
v:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 <= bf {
		goto w
	}
	ac = B + 1
	if ac < aa {
		n = n + 12
		B = ac
		goto v
	}
	o = 0
f:
	if o != 0 {
		s = o
		goto r
	}
c:
	m.G0 = c + 80
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bg {
		goto g
	}
	ad = 0
	f = Fn24708(m, 1, ad, ad, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bi <= 0 {
		goto x
	}
	if f == 0 {
		goto g
	}
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	m.T0[bR].(func(*base.Module, int32))(m, f)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 23940020
	bT = *(*int32)(unsafe.Add(a, uint32(d)+76))
	Fn26371(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU == 0 {
		goto l
	}
a:
	return
m:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 16950
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 16991
	goto n
o:
	l = 0
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	l = k
	goto e
s:
	i = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aw = Fn27955(m, i)
	a = m.M
	if uint32(aw) < 5 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if ax^1635018093|(ay^58) != 0 {
		goto h
	}
	j = b + 4
	J = 5
	az = Fn27955(m, i)
	a = m.M
	t = Fn26638(m, c+12, i+J, az-J)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+48))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aD == 23940666 {
		goto y
	}
z:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aE == 23940666 {
		goto A
	}
B:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aF == 23940666 {
		goto C
	}
D:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aG == 23940666 {
		goto E
	}
F:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aH == 23940666 {
		goto G
	}
H:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aI == 23940666 {
		goto I
	}
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aJ == 23940666 {
		goto K
	}
L:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aK <= 0 {
		goto M
	}
N:
	aQ = Fn26647(m, t)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
i:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bd {
		goto c
	}
	goto t
O:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	bb = Fn26647(m, t)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto i
h:
	u = Fn26638(m, c+12, i, -1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if v < 0 {
		goto P
	}
	O = v >> 5
Q:
	if 0 < O {
		goto R
	}
S:
	V = b + 4
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+44))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a0 == 23940666 {
		goto T
	}
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a1 == 23940666 {
		goto V
	}
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a2 == 23940666 {
		goto X
	}
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a3 == 23940666 {
		goto Z
	}
aa:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a4 == 23940666 {
		goto ab
	}
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a5 == 23940666 {
		goto ad
	}
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a6 == 23940666 {
		goto af
	}
ag:
	a7 = Fn24835(m, aZ, V, u, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn26647(m, u)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto L
M:
	aL = Fn25330(m, t)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(j)))
	bW = *(*int64)(unsafe.Add(a, uint32(b+12)))
	bX = *(*int64)(unsafe.Add(a, uint32(b+20)))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(b+28))))
	if bV|bW|(bX|bY) == 0 {
		goto ah
	}
	e = Fn25405(m, 32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if e == 0 {
		goto O
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(K)
	bZ = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b1
	aO = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aO
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(K)
	L = e
ai:
	Fn26378(m, aC, aL, L, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto N
ah:
	L = 23940004
	goto ai
P:
	O = N
	goto Q
R:
	P = 0
	w = P
	x = v
	y = P
	Q = N
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if x&2 != 0 {
		goto ak
	}
	R = aT
al:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(R+w))))
	if aU == 58 {
		goto am
	}
	z = x
	A = Q
an:
	S = y + 1
	T = base.I32_extend16_s(z)
	if T < 0 {
		goto ao
	}
	U = T >> 5
ap:
	if S < U {
		w = w + 2
		x = z
		y = S
		Q = A
		goto aj
	}
	goto S
ak:
	R = c + 18
	goto al
am:
	Fn26682(m, u, y, 47)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	z = aX
	A = aW
	goto an
ao:
	U = A
	goto ap
T:
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto ag
u:
	o = 0
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(X))) = B
	o = n
	goto f
x:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+28))
	ae = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if ae == 0 {
		goto d
	}
	p = ae
aq:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bm {
		goto d
	}
	af = Fn26640(m, d+4, p)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bp = Fn26680(m, af)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = Fn26376(m, bo, bp)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto j
	}
	bt = Fn24833(m, l0, p, l1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+24))
	g = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	if by <= 0 {
		goto ar
	}
	if g == 0 {
		goto j
	}
b:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	m.T0[bJ].(func(*base.Module, int32))(m, g)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
j:
	bL = Fn26647(m, af)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+28))
	aj = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if aj != 0 {
		p = aj
		goto aq
	}
	goto d
ar:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+28))
	ag = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ah = ag
as:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bC {
		goto b
	}
	bD = Fn24834(m, l0, ah, l1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+28))
	ai = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if ai != 0 {
		ah = ai
		goto as
	}
	goto b
	goto b
}
func Fn24967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a4, a5, K, aa, a6, g, a7, ab, a8, L, a9, n, ba, ac, bb, ad int32
	var bc, bd, be, bf, N, bg, bh, bi, O, bj, b, bk, ae, bl, bm, bn int32
	var bo, af, bp, c, bq, P, d, br, bs, ag, o, bt, bu, bv, bw, bx int32
	var by, bz, C, x, bA, Q, bB, p, bC, bD, ah, q, bE, bF, r, bG int32
	var bH, bI, bJ, bK, bL, D, bM, i, ai, aj, bN, bO, bP, bQ, ak, al int32
	var am, an, ao, bR, y, j, ap, E, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var aq, ar, b0, e, b1, f, b2, b3, as, s, b4, b5, b6, b7, b8, b9 int32
	var ca, F, z, cb, R, cc, t, cd, ce, at, u, cf, cg, v, ch, ci int32
	var cj, ck, cl, cm, G, cn, k, au, av, co, cp, cq, cr, aw, ax, ay int32
	var az, aA, cs, A, H, ct, cu, cv, cw, cx, aB, cy, aC, aD, cz, cA int32
	var cB, cC, aE, cD, aF, aG, cE, aH, aI, aJ, aK, cF, cG, aL, S, aM int32
	var aN, cH, cI, cJ, T, cK, cL, aO, aP, cM, cN, cO, I, aQ, aR, cP int32
	var cQ, cR, cS, cT, cU, aS, cV, aT, cW, B, aU, U, J, cX, V, W int32
	var cY, X, aV, h, aW, aX, aY, l, Y, aZ, cZ, a0, c0, Z, c1, c2 int32
	var a1, a2, c3, c4, c5, c6, c7, c8, a3, w, c9 int32
	_, _, _, _, _, _, _, _, _, _, _ = bd, bh, bT, bW, bY, cu, cw, cI, cK, cQ, c6
	a4 = m.G0
	m.G0 = a4 - 32
	a5 = m.G0
	if a5 < 0 {
		goto A
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	switch K - 1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	if K < 3 {
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if aU == 0 {
		goto r
	}
	U = l0 + 400
	J = aU - 1
	cX = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = int32(*(*int16)(unsafe.Add(a, uint32(U)+4)))
	if V < 0 {
		goto D
	}
	W = V >> 5
E:
	if uint32(W) <= uint32(J) {
		l = 65535
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if V&2 != 0 {
		goto F
	}
	X = cY
G:
	aV = X + J<<1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if h&63488 != 55296 {
		l = h
		goto b
	}
	if h&1024 == 0 {
		goto H
	}
	if J <= 0 {
		l = h
		goto b
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aV-2))))
	if aY&64512 != 55296 {
		l = h
		goto b
	}
	l = h + aY<<10 - 56613888
b:
	Y = l
I:
	if uint32(Y) < 65536 {
		goto J
	}
	aZ = -2
K:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = aZ + cZ
	w = Y
c:
	c9 = m.G0
	m.G0 = c9 + 32
	return w
A:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = a3
	goto i
d:
	w = B
	goto c
C:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if cS == cT {
		a3 = 1
		goto s
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	aS = Fn26404(m, cU)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if uint32(aS) < 65536 {
		goto L
	}
	aT = -2
M:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = aT + cW
	B = aS
	goto d
B:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	g = m.T0[a6].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if g < 0 {
		goto N
	}
	if uint32(g) < 768 {
		B = g
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>5))+uint32(_consts[96]))))
	if ab == 0 {
		B = g
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[97])))
	if int32(uint32(a8)>>(uint(g)%32))&1 == 0 {
		B = g
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if g&2096897 != 3841 {
		goto O
	}
	N = L
P:
	bg = *(*int32)(unsafe.Add(a, uint32(N)+44))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	O = 0
	bj = m.G0
	b = bj + -64
	m.G0 = b
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bk <= O {
		goto Q
	}
	aO = O
R:
	m.G0 = b - -64
	if aO != 0 {
		goto i
	}
	w = -1
	goto c
a:
	return 0
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+380)) = 2
	w = -1
	goto c
j:
	if g&2147482624 != 56320 {
		aQ = n
		goto t
	}
	if n < 0 {
		goto S
	}
	I = n
T:
	if I&-1024 != 55296 {
		aQ = I
		goto t
	}
	w = g + I<<10 - 56613888
	goto c
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)+48))
	n = m.T0[a9].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if n < 192 {
		goto j
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>5))+uint32(_consts[98]))))
	if ac == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[99])))
	if int32(uint32(bb)>>(uint(n)%32))&1 == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bc = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	bd = m.T0[bc].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	N = bf
	goto P
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bl = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	bm = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, ae, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = bm
	bo = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	af = O
U:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	c = Fn26404(m, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if c < 0 {
		goto u
	}
	P = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if uint32(c) < uint32(br) {
		E = P
		goto k
	}
	if uint32(c) <= 65535 {
		goto V
	}
W:
	if c&-1024 != 55296 {
		goto X
	}
	Q = 1
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(Q) < uint32(bB) {
		i = Q
		goto g
	}
	p = Q
Y:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+30)))
	if uint32(bC) <= uint32(p) {
		y = 0
		goto e
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	if uint32(bD) <= uint32(p) {
		i = p
		goto g
	}
	ah = p & 6
	if 3 <= uint32(ah) {
		goto Z
	}
	j = int32(uint32(ah) >> 1)
v:
	ap = j & 255
	if ap != 0 {
		goto aa
	}
	E = j
k:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(bS) <= 31 {
		goto ab
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bW = Fn26403(m, bV)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
u:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aL = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aL < 0 {
		goto ac
	}
	S = aL >> 5
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = cF - S
	aM = 1
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cH = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	cI = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, aN, S, aM)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 2
	T = aM
w:
	cK = Fn26647(m, b)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aO = T
	goto R
x:
	aK = int32(uint32(aJ) >> 8)
	if aK != 0 {
		af = aK
		goto U
	}
	goto u
aa:
	bY = Fn26658(m, b, c)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aq = af & 255
	if uint32(aq) < uint32(ap) {
		goto ae
	}
	ar = 0
af:
	if ar == 0 {
		goto ag
	}
	if uint32(j) < 256 {
		goto l
	}
y:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	e = Fn26404(m, b0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if e < 0 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if uint32(e) < uint32(b2) {
		goto m
	}
	if uint32(e) <= 65535 {
		goto ah
	}
ai:
	if e&-1024 != 55296 {
		goto aj
	}
	R = 1
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	if uint32(R) < uint32(cc) {
		k = R
		goto h
	}
	t = R
ak:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	if uint32(cd) <= uint32(t) {
		A = 0
		goto f
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	if uint32(ce) <= uint32(t) {
		k = t
		goto h
	}
	at = t & 6
	if 3 <= uint32(at) {
		goto al
	}
	H = int32(uint32(at) >> 1)
z:
	if H != 0 {
		goto am
	}
m:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cu = Fn26403(m, ct)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
l:
	aB = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aC < aB {
		goto an
	}
	aD = aC >> 5
ao:
	Fn26690(m, b, aD)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	Fn25685(m, cA, b, l0+400, l1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cC {
		T = aB
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 4
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = aE
	cD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aF < 0 {
		goto ap
	}
	aG = aF >> 5
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = aE - aG
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	aH = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if aH < 0 {
		goto ar
	}
	aI = aH >> 5
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = aI
	T = 1
	goto w
V:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(c)>>8)))))
	if ag == 0 {
		E = P
		goto k
	}
	if int32(1)<<(uint(int32(uint32(c)>>5)&7)%32)&ag == 0 {
		E = P
		goto k
	}
	goto W
e:
	j = y
	goto v
g:
	ai = 0
	aj = i & 65535
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if uint32(aj) <= uint32(bN) {
		y = ai
		goto e
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if aj == bO|1 {
		y = ai
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	if uint32(i&65535) < uint32(ak) {
		goto at
	}
	al = bQ + (i - ak)
au:
	am = bP + al&65534
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	ao = int32(uint32(an) >> 8)
	if an&128 == 0 {
		y = ao
		goto e
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(am-1))))
	y = bR<<8 | ao
	goto e
X:
	o = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(c) <= 65535 {
		goto av
	}
	if uint32(c) <= 1114111 {
		goto aw
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	C = bz - 1
n:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(bt+C<<1))))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(x) < uint32(bA) {
		i = x
		goto g
	}
	if uint32(x) < 64512 {
		p = x
		goto Y
	}
	j = int32(uint32(x)>>1) & 255 * 257
	goto v
av:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(bu+int32(uint32(c)>>5)&134217726))))
	C = bv + c&63
	goto n
aw:
	bw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if !(bw <= c) {
		by = Fn26316(m, o, c)
		a = m.M
		C = by
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	C = bx - 2
	goto n
Z:
	q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	r = c + int32(uint32(p)>>3) - bF
	if uint32(r) <= 65535 {
		goto ax
	}
	if uint32(r) <= 1114111 {
		goto ay
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	D = bL - 1
o:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bE+D<<1))))
	i = bM
	goto g
ax:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(bG+int32(uint32(r)>>5)&134217726))))
	D = bH + r&63
	goto o
ay:
	bI = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if !(bI <= r) {
		bK = Fn26316(m, q, r)
		a = m.M
		D = bK
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	D = bJ - 2
	goto o
at:
	al = i
	goto au
ab:
	bT = Fn26658(m, b, c)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aJ = E
	goto x
ae:
	ar = aq
	goto af
ag:
	switch j - 33154 {
	case 0, 2:
		goto y
	default:
		aJ = j
		goto x
	}
az:
	goto l
am:
	cw = Fn26658(m, b, e)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if 255 < uint32(H) {
		goto y
	}
	goto az
ah:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(e)>>8)))))
	if as == 0 {
		goto m
	}
	if int32(1)<<(uint(int32(uint32(e)>>5)&7)%32)&as == 0 {
		goto m
	}
	goto ai
f:
	H = A
	goto z
h:
	au = 0
	av = k & 65535
	co = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if uint32(av) <= uint32(co) {
		A = au
		goto f
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	if av == cp|1 {
		A = au
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	if uint32(k&65535) < uint32(aw) {
		goto aA
	}
	ax = cr + (k - aw)
aB:
	ay = cq + ax&65534
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	aA = int32(uint32(az) >> 8)
	if az&128 == 0 {
		A = aA
		goto f
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ay-1))))
	A = cs<<8 | aA
	goto f
aj:
	s = *(*int32)(unsafe.Add(a, uint32(f)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(e) <= 65535 {
		goto aC
	}
	if uint32(e) <= 1114111 {
		goto aD
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s)+12))
	F = ca - 1
p:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b4+F<<1))))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	if uint32(z) < uint32(cb) {
		k = z
		goto h
	}
	if uint32(z) < 64512 {
		t = z
		goto ak
	}
	H = int32(uint32(z)>>1) & 255 * 257
	goto z
aC:
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(b5+int32(uint32(e)>>5)&134217726))))
	F = b6 + e&63
	goto p
aD:
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if !(b7 <= e) {
		b9 = Fn26316(m, s, e)
		a = m.M
		F = b9
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	F = b8 - 2
	goto p
al:
	u = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	v = e + int32(uint32(t)>>3) - cg
	if uint32(v) <= 65535 {
		goto aE
	}
	if uint32(v) <= 1114111 {
		goto aF
	}
	cm = *(*int32)(unsafe.Add(a, uint32(u)+12))
	G = cm - 1
q:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(cf+G<<1))))
	k = cn
	goto h
aE:
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(ch+int32(uint32(v)>>5)&134217726))))
	G = ci + v&63
	goto q
aF:
	cj = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if !(cj <= v) {
		cl = Fn26316(m, u, v)
		a = m.M
		G = cl
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(u)+12))
	G = ck - 2
	goto q
aA:
	ax = k
	goto aB
an:
	aD = cy
	goto ao
ap:
	aG = cD
	goto aq
ar:
	aI = cE
	goto as
ac:
	S = cG
	goto ad
t:
	if aQ < 0 {
		B = g
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cP = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	cQ = m.T0[cP].(func(*base.Module, int32) int32)(m, aR)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	w = g
	goto c
S:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cM = *(*int32)(unsafe.Add(a, uint32(aP)+48))
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, aP)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	I = cN
	goto T
L:
	aT = -1
	goto M
r:
	switch K {
	case 0:
		goto aG
	default:
	case 3:
		goto aH
	}
aI:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = c8
	a3 = 1
	goto s
D:
	W = cX
	goto E
F:
	X = l0 + 406
	goto G
H:
	aW = J + 1
	if aW == W {
		l = h
		goto b
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(X+aW<<1))))
	if aX&64512 != 56320 {
		l = h
		goto b
	}
	Y = h<<10 + aX - 56613888
	goto I
J:
	aZ = -1
	goto K
aH:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	c5 = *(*int32)(unsafe.Add(a, uint32(a2)+28))
	c6 = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, a2, c3-c4, 1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto aI
aG:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	c0 = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	Z = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, a0, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = Z
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if Z == c2 {
		goto aJ
	}
	a1 = 2
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = a1
	goto i
aJ:
	a1 = 1
	goto aK
}
func Fn24990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aU, h, b, i, c0, aV, g, c1, aW, aX, j, aY, c2, F, G, aZ int32
	var a0, a1, a2, c3, c4, H, I, J, c5, K, a3, a4, L, a5, a6, a7 int32
	var a8, a9, ba, bb, c6, N, d, O, c7, c, k, bc, c8, bd, P, c9 int32
	var be, Q, da, bf, db, dc, R, bg, dd, l, bh, de, bi, S, df, bj int32
	var T, dg, bk, dh, di, U, bl, dj, n, bm, dk, bn, V, dl, bo, W int32
	var dm, bp, dn, do, X, bq, dp, o, br, dq, bs, Y, dr, bt, Z, ds int32
	var bu, dt, du, aa, bv, dv, bw, p, bx, dw, by, ab, dx, bz, ac, dy int32
	var bA, dz, dA, ad, bB, dB, bC, q, bD, dC, bE, ae, dD, bF, af, dE int32
	var bG, dF, dG, ag, bH, dH, r, bI, dI, bJ, ah, dJ, bK, ai, dK, bL int32
	var dL, dM, aj, bM, dN, s, bN, dO, bO, ak, dP, bP, al, dQ, bQ, dR int32
	var dS, am, bR, dT, t, bS, dU, bT, an, dV, bU, ao, dW, bV, dX, dY int32
	var ap, bW, dZ, u, bX, d0, bY, aq, d1, bZ, ar, d2, b0, d3, d4, as int32
	var b1, d5, v, b2, d6, b3, at, d7, b4, au, d8, b5, d9, ea, av, b6 int32
	var eb, w, b7, ec, b8, aw, ed, b9, ax, ee, ca, ef, eg, ay, cb, eh int32
	var x, cc, ei, cd, az, ej, ce, aA, ek, cf, el, em, aB, cg, en, y int32
	var ch, eo, ci, aC, ep, cj, aD, eq, ck, er, es, aE, cl, et, z, cm int32
	var eu, cn, aF, ev, co, aG, ew, cp, ex, ey, aH, cq, ez, A, cr, eA int32
	var cs, aI, eB, ct, aJ, eC, cu, eD, eE, aK, cv, eF, B, cw, eG, cx int32
	var aL, eH, cy, aM, eI, cz, eJ, eK, aN, cA, eL, C, cB, eM, cC, aO int32
	var eN, cD, aP, eO, cE, eP, eQ, aQ, cF, eR, D, cG, eS, cH, aR, eT int32
	var cI, aS, eU, cJ, eV, eW, aT, cK, eX, cL, cM, cN, eY, e, cO, eZ int32
	var cP, e0, cQ, cR, e1, f, cS, e2, cT, e3 int32
	var cU, cV, e4, E, cW, cX int64
	var e5, e6, e7, e8, cY, e9, fa, fb, cZ, fc, fd, fe, ff, fg, fh float64
	aU = 0
	h = m.G0
	b = h + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i <= aU {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = aU
w:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aV+g))))
	if c1 != 94 {
		goto x
	}
	j = h + -40
	aY = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aY < F {
		goto y
	}
	G = F
z:
	*(*int32)(unsafe.Add(a, uint32(j))) = c2 + G
	aZ = F - G
	if g < aZ {
		goto A
	}
	a0 = aZ
B:
	a1 = 0
	if a1 <= g {
		goto C
	}
	a2 = a1
D:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a2
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	H = h + -40
	I = g + 1
	J = *(*int32)(unsafe.Add(a, _consts[100]))
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I < K {
		goto E
	}
	a3 = K
F:
	a4 = 0
	if a4 <= I {
		goto G
	}
	L = a4
H:
	*(*int32)(unsafe.Add(a, uint32(H))) = c5 + L
	a5 = K - L
	if J < a5 {
		goto I
	}
	a6 = a5
J:
	a7 = 0
	if a7 <= J {
		goto K
	}
	a8 = a7
L:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a8
	cU = *(*int64)(unsafe.Add(a, uint32(H)))
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cV
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(a9)
	ba = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = base.I32_wrap_i64(int64(uint64(cU) >> 32))
	e5 = Fn23523(m, h+-40, base.I32_wrap_i64(cU), bb, h+-44)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bb != c6 {
		goto M
	}
N:
	N = c4
	d = base.I32_trunc_sat_f64_s(e5)
	O = c3
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b))) = e4
	c7 = m.G0
	c = c7 - 48
	m.G0 = c
	k = c + 40
	bc = 8701434
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	c8 = Fn27955(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c8
	bd = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if P != c9 {
		R = bd
		goto c
	}
	if P == 0 {
		goto O
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = P - 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(be+Q))))
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bf+Q))))
	if da != db {
		R = bd
		goto c
	}
	dc = Fn27942(m, be, bf, Q)
	a = m.M
	R = base.B2i32(dc == 0)
c:
	bg = R
P:
	if bg != 0 {
		goto Q
	}
	l = c + 40
	bh = 9189254
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	de = Fn27955(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = de
	bi = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if S != df {
		U = bi
		goto d
	}
	if S == 0 {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	T = S - 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bj+T))))
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bk+T))))
	if dg != dh {
		U = bi
		goto d
	}
	di = Fn27942(m, bj, bk, T)
	a = m.M
	U = base.B2i32(di == 0)
d:
	bl = U
S:
	if bl != 0 {
		goto T
	}
	n = c + 40
	bm = 9184132
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	dk = Fn27955(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dk
	bn = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if V != dl {
		X = bn
		goto e
	}
	if V == 0 {
		goto U
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	W = V - 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bo+W))))
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bp+W))))
	if dm != dn {
		X = bn
		goto e
	}
	do = Fn27942(m, bo, bp, W)
	a = m.M
	X = base.B2i32(do == 0)
e:
	bq = X
V:
	if bq != 0 {
		goto W
	}
	o = c + 40
	br = 9184142
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	dq = Fn27955(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = dq
	bs = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if Y != dr {
		aa = bs
		goto f
	}
	if Y == 0 {
		goto X
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = Y - 1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bt+Z))))
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bu+Z))))
	if ds != dt {
		aa = bs
		goto f
	}
	du = Fn27942(m, bt, bu, Z)
	a = m.M
	aa = base.B2i32(du == 0)
f:
	bv = aa
Y:
	if bv != 0 {
		goto Z
	}
	p = c + 40
	bx = 9184122
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	dw = Fn27955(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dw
	by = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ab != dx {
		ad = by
		goto g
	}
	if ab == 0 {
		goto aa
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = ab - 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bz+ac))))
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bA+ac))))
	if dy != dz {
		ad = by
		goto g
	}
	dA = Fn27942(m, bz, bA, ac)
	a = m.M
	ad = base.B2i32(dA == 0)
g:
	bB = ad
ab:
	if bB != 0 {
		goto ac
	}
	q = c + 40
	bD = 9184098
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	dC = Fn27955(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = dC
	bE = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ae != dD {
		ag = bE
		goto h
	}
	if ae == 0 {
		goto ad
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	af = ae - 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bF+af))))
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bG+af))))
	if dE != dF {
		ag = bE
		goto h
	}
	dG = Fn27942(m, bF, bG, af)
	a = m.M
	ag = base.B2i32(dG == 0)
h:
	bH = ag
ae:
	if bH != 0 {
		goto af
	}
	r = c + 40
	bI = 9098754
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	dI = Fn27955(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = dI
	bJ = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ah != dJ {
		aj = bJ
		goto i
	}
	if ah == 0 {
		goto ag
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = ah - 1
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bK+ai))))
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bL+ai))))
	if dK != dL {
		aj = bJ
		goto i
	}
	dM = Fn27942(m, bK, bL, ai)
	a = m.M
	aj = base.B2i32(dM == 0)
i:
	bM = aj
ah:
	if bM != 0 {
		goto ai
	}
	s = c + 40
	bN = 8392259
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	dO = Fn27955(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dO
	bO = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ak != dP {
		am = bO
		goto j
	}
	if ak == 0 {
		goto aj
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	al = ak - 1
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+al))))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+al))))
	if dQ != dR {
		am = bO
		goto j
	}
	dS = Fn27942(m, bP, bQ, al)
	a = m.M
	am = base.B2i32(dS == 0)
j:
	bR = am
ak:
	if bR != 0 {
		goto al
	}
	t = c + 40
	bS = 8765143
	*(*int32)(unsafe.Add(a, uint32(t))) = bS
	dU = Fn27955(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = dU
	bT = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if an != dV {
		ap = bT
		goto k
	}
	if an == 0 {
		goto am
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = an - 1
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bU+ao))))
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bV+ao))))
	if dW != dX {
		ap = bT
		goto k
	}
	dY = Fn27942(m, bU, bV, ao)
	a = m.M
	ap = base.B2i32(dY == 0)
k:
	bW = ap
an:
	if bW != 0 {
		goto ao
	}
	u = c + 40
	bX = 8512445
	*(*int32)(unsafe.Add(a, uint32(u))) = bX
	d0 = Fn27955(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = d0
	bY = 0
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aq != d1 {
		as = bY
		goto l
	}
	if aq == 0 {
		goto ap
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = aq - 1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+ar))))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+ar))))
	if d2 != d3 {
		as = bY
		goto l
	}
	d4 = Fn27942(m, bZ, b0, ar)
	a = m.M
	as = base.B2i32(d4 == 0)
l:
	b1 = as
aq:
	if b1 != 0 {
		goto ar
	}
	v = c + 40
	b2 = 8829130
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	d6 = Fn27955(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = d6
	b3 = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if at != d7 {
		av = b3
		goto m
	}
	if at == 0 {
		goto as
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	au = at - 1
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+au))))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+au))))
	if d8 != d9 {
		av = b3
		goto m
	}
	ea = Fn27942(m, b4, b5, au)
	a = m.M
	av = base.B2i32(ea == 0)
m:
	b6 = av
at:
	if b6 != 0 {
		goto au
	}
	w = c + 40
	b7 = 9017351
	*(*int32)(unsafe.Add(a, uint32(w))) = b7
	ec = Fn27955(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ec
	b8 = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aw != ed {
		ay = b8
		goto n
	}
	if aw == 0 {
		goto av
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = aw - 1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b9+ax))))
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ca+ax))))
	if ee != ef {
		ay = b8
		goto n
	}
	eg = Fn27942(m, b9, ca, ax)
	a = m.M
	ay = base.B2i32(eg == 0)
n:
	cb = ay
aw:
	if cb != 0 {
		goto ax
	}
	x = c + 40
	cc = 9088232
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	ei = Fn27955(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ei
	cd = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if az != ej {
		aB = cd
		goto o
	}
	if az == 0 {
		goto ay
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = az - 1
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ce+aA))))
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(cf+aA))))
	if ek != el {
		aB = cd
		goto o
	}
	em = Fn27942(m, ce, cf, aA)
	a = m.M
	aB = base.B2i32(em == 0)
o:
	cg = aB
az:
	if cg != 0 {
		goto aA
	}
	y = c + 40
	ch = 8621126
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	eo = Fn27955(m, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = eo
	ci = 0
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aC != ep {
		aE = ci
		goto p
	}
	if aC == 0 {
		goto aB
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = aC - 1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(cj+aD))))
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(ck+aD))))
	if eq != er {
		aE = ci
		goto p
	}
	es = Fn27942(m, cj, ck, aD)
	a = m.M
	aE = base.B2i32(es == 0)
p:
	cl = aE
aC:
	if cl != 0 {
		goto aD
	}
	z = c + 40
	cm = 8882974
	*(*int32)(unsafe.Add(a, uint32(z))) = cm
	eu = Fn27955(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = eu
	cn = 0
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aF != ev {
		aH = cn
		goto q
	}
	if aF == 0 {
		goto aE
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = aF - 1
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(co+aG))))
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(cp+aG))))
	if ew != ex {
		aH = cn
		goto q
	}
	ey = Fn27942(m, co, cp, aG)
	a = m.M
	aH = base.B2i32(ey == 0)
q:
	cq = aH
aF:
	if cq != 0 {
		goto aG
	}
	A = c + 40
	cr = 9184112
	*(*int32)(unsafe.Add(a, uint32(A))) = cr
	eA = Fn27955(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = eA
	cs = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aI != eB {
		aK = cs
		goto r
	}
	if aI == 0 {
		goto aH
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = aI - 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ct+aJ))))
	cu = *(*int32)(unsafe.Add(a, uint32(A)))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(cu+aJ))))
	if eC != eD {
		aK = cs
		goto r
	}
	eE = Fn27942(m, ct, cu, aJ)
	a = m.M
	aK = base.B2i32(eE == 0)
r:
	cv = aK
aI:
	if cv != 0 {
		goto aJ
	}
	B = c + 40
	cw = 9189242
	*(*int32)(unsafe.Add(a, uint32(B))) = cw
	eG = Fn27955(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = eG
	cx = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aL != eH {
		aN = cx
		goto s
	}
	if aL == 0 {
		goto aK
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = aL - 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(cy+aM))))
	cz = *(*int32)(unsafe.Add(a, uint32(B)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(cz+aM))))
	if eI != eJ {
		aN = cx
		goto s
	}
	eK = Fn27942(m, cy, cz, aM)
	a = m.M
	aN = base.B2i32(eK == 0)
s:
	cA = aN
aL:
	if cA != 0 {
		goto aM
	}
	C = c + 40
	cB = 8701423
	*(*int32)(unsafe.Add(a, uint32(C))) = cB
	eM = Fn27955(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = eM
	cC = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if aO != eN {
		aQ = cC
		goto t
	}
	if aO == 0 {
		goto aN
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = aO - 1
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(cD+aP))))
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(cE+aP))))
	if eO != eP {
		aQ = cC
		goto t
	}
	eQ = Fn27942(m, cD, cE, aP)
	a = m.M
	aQ = base.B2i32(eQ == 0)
t:
	cF = aQ
aO:
	if cF != 0 {
		goto aP
	}
	D = c + 40
	cG = 9017260
	*(*int32)(unsafe.Add(a, uint32(D))) = cG
	eS = Fn27955(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = eS
	cH = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if aR != eT {
		aT = cH
		goto u
	}
	if aR == 0 {
		goto aQ
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = aR - 1
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(cI+aS))))
	cJ = *(*int32)(unsafe.Add(a, uint32(D)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+aS))))
	if eU != eV {
		aT = cH
		goto u
	}
	eW = Fn27942(m, cI, cJ, aS)
	a = m.M
	aT = base.B2i32(eW == 0)
u:
	cK = aT
aR:
	if cK != 0 {
		goto aS
	}
	cZ = base.F64_convert_i32_s(d)
	E = *(*int64)(unsafe.Add(a, uint32(b)))
	if l2 == -1 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	cQ = c + 16
	cR = 0
	e1 = m.G0
	f = e1 - 48
	m.G0 = f
	cX = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cX
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cR
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cX
	*(*uint16)(unsafe.Add(a, uint32(f)+40)) = uint16(cR)
	cS = 9355702
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cS
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = cS
	e2 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cT = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	ff = Fn23523(m, f+8, e2, cT, f+4)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e3 != cT {
		goto aU
	}
aV:
	m.G0 = f + 48
	fg = *(*float64)(unsafe.Add(a, uint32(l0)))
	fh = Fn27848(m, ff, cZ)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(fg, fh)
a:
	m.G0 = c + 48
	m.G0 = b - -64
	return
v:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = c0
	d = 1
	O = i
	goto b
x:
	aW = 1
	aX = g + aW
	if i != aX {
		g = aX
		goto w
	}
	N = aV
	d = aW
	O = i
	goto b
y:
	G = aY
	goto z
A:
	a0 = g
	goto B
C:
	a2 = a0
	goto D
E:
	a3 = I
	goto F
G:
	L = a3
	goto H
I:
	a6 = J
	goto J
K:
	a8 = a6
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto N
O:
	bg = 1
	goto P
Q:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dd + l2*d
	goto a
R:
	bl = 1
	goto S
T:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dj + l2*d<<1
	goto a
U:
	bq = 1
	goto V
W:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dp + l2*d*3
	goto a
X:
	bv = 1
	goto Y
Z:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bw = l2 * d
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dv + bw*3
	e6 = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	e7 = Fn27848(m, float64(1728), base.F64_convert_i32_s(bw))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_mul(e6, e7)
	goto a
aa:
	bB = 1
	goto ab
ac:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bC = l2 * d
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dB + bC*3
	e8 = *(*float64)(unsafe.Add(a, uint32(l0)))
	cY = base.F64_convert_i32_s(bC)
	e9 = Fn27848(m, float64(231), cY)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(e8, e9)
	fa = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	fb = Fn27848(m, float64(1728), cY)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_mul(fa, fb)
	goto a
ad:
	bH = 1
	goto ae
af:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dH + l2*d
	goto a
ag:
	bM = 1
	goto ah
ai:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dN + l2*d
	goto a
aj:
	bR = 1
	goto ak
al:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dT + l2*d
	goto a
am:
	bW = 1
	goto an
ao:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = dZ + l2*d
	goto a
ap:
	b1 = 1
	goto aq
ar:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d5 + l2*d
	goto a
as:
	b6 = 1
	goto at
au:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = eb + l2*d
	goto a
av:
	cb = 1
	goto aw
ax:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eh + l2*d
	goto a
ay:
	cg = 1
	goto az
aA:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = en + l2*d
	goto a
aB:
	cl = 1
	goto aC
aD:
	et = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = et + l2*d
	goto a
aE:
	cq = 1
	goto aF
aG:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ez + l2*d
	goto a
aH:
	cv = 1
	goto aI
aJ:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eF + l2*d
	goto a
aK:
	cA = 1
	goto aL
aM:
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = eL + l2*d
	goto a
aN:
	cF = 1
	goto aO
aP:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = eR + l2*d
	goto a
aQ:
	cK = 1
	goto aR
aS:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = eX + l2*d
	goto a
aT:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
	cL = 8
	cM = c + cL
	cN = 0
	eY = m.G0
	e = eY - 48
	m.G0 = e
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cW
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cN
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cW
	*(*uint16)(unsafe.Add(a, uint32(e)+40)) = uint16(cN)
	cO = 9355702
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cO
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cO
	eZ = *(*int32)(unsafe.Add(a, uint32(cM)))
	cP = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	fc = Fn23523(m, e+cL, eZ, cP, e+4)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if e0 != cP {
		goto aW
	}
aX:
	m.G0 = e + 48
	fd = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	fe = Fn27848(m, fc, cZ)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_mul(fd, fe)
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto aX
aU:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto aV
}
func Fn25222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, J, K, u, L, N, v, O, P, aw, ax, ay, w, Q, az int32
	var R, aA, aB, aC, aD, j, aE, x, S, aF, y, aG, T, aH, U, V int32
	var aI, aJ, aK, aL, z, aM, aN, aO, aP, aQ, aR, aS, aT, W, X, aU int32
	var aV, aW, A, Y, aX, o, aY, p, aZ, Z, B, aa, C, a0, a1, a2 int32
	var ab, D, ac, a3, E, ad, a4, a5, a6, F, a7, n, a8, ae, a9, af int32
	var ba, ag, G, bb, H, ah, bc, ai, bd, be, aj, bf, ak, bg, al, am int32
	var an, c, bh, bi, bj, bk, e, bl, bm, bn, ao, h, q, bo, bp, bq int32
	var br, bs, k, r, ap, bt, bu, bv, bw, bx, by, bz, bA, bB, d, bC int32
	var f, bD, bE, bF, aq, i, s, bG, bH, bI, bJ, bK, l, t, ar, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, as, bV, bW, bX, bY, g, bZ int32
	var at, b0, b1, au, I, b2, b3, b4, b5 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aA, aC, aI, aK, bu, bw, bM, bO, bR, bT, bV, bX, b0, b2, b4
	av = m.G0
	b = av - 336
	m.G0 = b
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+276)) = uint16(J)
	K = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = K
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = K
	if l3 != 0 {
		goto o
	}
	u = 23944832
p:
	L = 68
	N = l0 + L
	v = 1
q:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+276)))
	if O&1 != 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+280))
	w = base.I32_extend16_s(O)
	if w < 0 {
		goto s
	}
	Q = w >> 5
t:
	if Q == 0 {
		goto e
	}
	az = w & 30
	*(*uint16)(unsafe.Add(a, uint32(b)+276)) = uint16(az)
e:
	R = v & 1
	if R != 0 {
		goto u
	}
	aC = Fn26628(m, b+272, 23944912, 0, -1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23944912
v:
	j = Fn26640(m, b+144, l1+L)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	x = 0
	S = Fn25527(m, b - -64, 9355702, x, x, x)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	y = Fn26705(m, j, S)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	T = 0
	aH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(y)+4)))
	if U < T {
		goto w
	}
	V = U >> 5
x:
	aI = Fn26686(m, b+272, y, T, V)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn25523(m, S)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 73
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(z)
	aN = Fn25403(m, b - -64, b+272, b+140)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aN)))
	Fn25865(m, b+128, aM, aP, b+140)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if aR != 0 {
		goto y
	}
z:
	W = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 0 < W {
		goto b
	}
	if W == -127 {
		goto b
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+148)))
	if X&1 != 0 {
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	A = base.I32_extend16_s(X)
	if A < 0 {
		goto B
	}
	Y = A >> 5
C:
	if Y == 0 {
		goto f
	}
	aX = A & 30
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(aX)
f:
	o = b + 128
	aY = m.G0
	p = aY - 16
	m.G0 = p
	Fn26494(m, 25706380)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if Z != 0 {
		F = Z
		goto g
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = B
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	C = p + 12
	if C == B {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a0 <= 0 {
		goto E
	}
	ab = B
F:
	D = ab
h:
	ac = Fn25405(m, 36)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if ac != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	a5 = Fn25519(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	F = a5
g:
	a7 = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn27779(m, a7)
	a = m.M
	m.G0 = p + 16
	n = Fn25589(m, F, j)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	if ae&1 != 0 {
		goto H
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if af&1 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ag = base.I32_extend16_s(ae)
	if ag < 0 {
		goto I
	}
	G = ag >> 5
J:
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	H = base.I32_extend16_s(af)
	if H < 0 {
		goto K
	}
	ah = H >> 5
L:
	if G != ah {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if H&2 != 0 {
		goto M
	}
	ai = bc
N:
	bd = *(*int32)(unsafe.Add(a, uint32(N)+16))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if be&2 != 0 {
		goto O
	}
	aj = bd
P:
	bf = Fn27942(m, aj, ai, G<<1)
	a = m.M
	if base.B2i32(bf == 0) == 0 {
		goto b
	}
Q:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if al < ak {
		goto R
	}
	am = al >> 5
S:
	if am != 0 {
		goto T
	}
	d = b - -64
	bC = m.G0
	f = bC - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(b+128)+4))
	bE = Fn26782(m, bD, 1, f+12, b+140)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bE
	aq = 8
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	s = *(*int32)(unsafe.Add(a, uint32(f+aq)))
	if s == 0 {
		goto U
	}
	if i < -1 {
		goto c
	}
	if 0&base.B2i32(i == -1) != 0 {
		goto c
	}
	if i == -1 {
		goto V
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(s+i<<1))))
	if bH != 0 {
		goto c
	}
	l = i
	t = 8
i:
	if l <= 1023 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	ar = t | -32
X:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l + 1
j:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bL
	m.G0 = f + 16
	bM = Fn26655(m, b+208, b - -64)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn26647(m, b - -64)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bQ <= 0 {
		goto k
	}
b:
	bR = Fn25863(m, b+128)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn26647(m, j)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	as = 0
	if R != 0 {
		v = as
		goto q
	}
	I = as
l:
	b2 = Fn26647(m, b+208)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn26647(m, b+272)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.G0 = b + 336
	return I
o:
	u = 23944864
	goto p
Y:
	bV = Fn25863(m, b+128)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = Fn26647(m, j)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	g = Fn25405(m, 84)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if g == 0 {
		goto Z
	}
	at = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(at)
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 24307284
	b0 = Fn26653(m, g+4, b+208)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if v&1 != 0 {
		goto aa
	}
	au = l3
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = au
	I = g
	goto l
r:
	P = b + 272
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if aw&1 != 0 {
		goto ac
	}
ad:
	goto e
ac:
	ax = 2
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(ax)
	goto ad
s:
	Q = ay
	goto t
u:
	aA = Fn26628(m, b+272, u, 0, -1)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = u
		goto v
	}
a:
	return 0
w:
	V = aH
	goto x
y:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn25407(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto z
k:
	goto Y
A:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aU&1 != 0 {
		goto ae
	}
af:
	goto f
ae:
	aV = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(aV)
	goto af
B:
	Y = aW
	goto C
D:
	D = 0
	goto h
E:
	if aa != 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
		ab = a2
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	D = 0
	goto h
G:
	E = 0
	ad = Fn25527(m, ac, D, E, E, E)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ad
	F = ad
	goto g
H:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if a9&1 != 0 {
		goto Q
	}
	goto b
I:
	G = ba
	goto J
K:
	ah = bb
	goto L
M:
	ai = n + 6
	goto N
O:
	aj = l0 + 74
	goto P
R:
	am = bg
	goto S
T:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 17
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(an)
	c = b - -64
	bh = Fn25403(m, b+8, l2, b+140)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bh)))
	bk = m.G0
	e = bk - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(b+128)+4))
	bm = Fn26794(m, bl, bj, e+12, b+140)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bm
	ao = 8
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	q = *(*int32)(unsafe.Add(a, uint32(e+ao)))
	if q == 0 {
		goto ag
	}
	if h < -1 {
		goto d
	}
	if 0&base.B2i32(h == -1) != 0 {
		goto d
	}
	if h == -1 {
		goto ah
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(q+h<<1))))
	if bp != 0 {
		goto d
	}
	k = h
	r = 8
m:
	if k <= 1023 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	ap = r | -32
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 1
n:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bt
	m.G0 = e + 16
	bu = Fn26655(m, b+208, b - -64)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn26647(m, b - -64)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if by != 0 {
		goto ak
	}
al:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 0 < bB {
		goto b
	}
	goto k
ag:
	bo = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bo)
	goto n
ah:
	if h != -1 {
		k = h
		r = 8
		goto m
	}
	br = Fn26892(m, q)
	a = m.M
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = br
	r = bs
	goto m
d:
	bq = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bq)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto n
ai:
	ap = r&31 | k<<5
	goto aj
ak:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto al
U:
	bG = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bG)
	goto j
V:
	if i != -1 {
		l = i
		t = 8
		goto i
	}
	bJ = Fn26892(m, s)
	a = m.M
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	l = bJ
	t = bK
	goto i
c:
	bI = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bI)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto j
W:
	ar = t&31 | l<<5
	goto X
Z:
	I = 0
	goto l
aa:
	au = 0
	goto ab
}
func Fn25965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e2, b, e3, e4, e5, e6, i, b2, e7, b3, j, b4, aC, e8, e9, v int32
	var fa, b5, aD, fb, fc, k, w, b6, aE, b7, fd, b8, fe, ff, b9, ca int32
	var cb, fg, fh, fi, fj, fk, fl, l, cc, fm, cd, n, ce, aF, fn, fo int32
	var x, fp, cf, aG, fq, fr, o, y, cg, aH, ch, fs, ci, ft, fu, cj int32
	var ck, cl, fv, cm, fw, fx, fy, fz, fA, cn, co, g, aI, fB, cp, aJ int32
	var cq, cr, fC, cs, fD, fE, ct, fF, fG, fH, fI, c, d, fJ, z, fK int32
	var fL, fM, fN, fO, h, A, cu, fP, fQ, cv, aK, fR, cw, B, fS, cx int32
	var aL, fT, cy, C, aM, cz, fU, aN, cA, cB, cC, aO, cD, D, fV, cE int32
	var cF, E, cG, aP, fW, fX, fY, cH, aQ, fZ, cI, F, f0, cJ, aR, f1 int32
	var cK, G, aS, cL, f2, aT, cM, cN, cO, aU, cP, H, f3, cQ, cR, I int32
	var cS, aV, f4, f5, f6, cT, aW, f7, cU, J, f8, cV, aX, f9, cW, K int32
	var aY, cX, ga, aZ, cY, cZ, c0, a0, c1, L, gb, c2, c3, N, c4, a1 int32
	var gc, gd, ge, c5, a2, gf, c6, O, gg, c7, a3, gh, c8, P, a4, c9 int32
	var gi, a5, da, db, dc, a6, dd, Q, gj, de, df, R, dg, a7, gk, gl int32
	var gm, dh, a8, gn, di, S, gp, dj, a9, gq, dk, T, ba, dl, gr, bb int32
	var dm, dn, do, bc, dp, U, gs, dq, dr, V, ds, bd, gt, gu, gv, dt int32
	var be, gw, du, W, gx, dv, bf, gy, dw, X, bg, dx, gz, bh, dy, dz int32
	var dA, bi, dB, Y, gA, dC, dD, Z, dE, bj, gB, gC, gD, dF, bk, gE int32
	var dG, aa, gF, dH, bl, gG, dI, ab, bm, dJ, gH, bn, dK, dL, dM, bo int32
	var dN, ac, gI, dO, dP, ad, dQ, bp, gJ, gK, gL, dR, bq, gM, dS, ae int32
	var gN, dT, br, gO, dU, af, bs, dV, gP, bt, dW, dX, dY, bu, dZ, ag int32
	var gQ, d0, d1, ah, d2, bv, gR, gS, gT, d3, bw, gU, d4, ai, gV, d5 int32
	var bx, gW, d6, aj, by, d7, gX, bz, d8, d9, ea, bA, eb, ak, gY, ec int32
	var ed, al, ee, bB, gZ, g0, g1, ef, bC, g2, eg, am, g3, eh, bD, g4 int32
	var ei, an, bE, ej, g5, bF, ek, el, em, bG, en, ao, g6, eo, ep, ap int32
	var eq, bH, g7, g8, g9, er, bI, ha, es, aq, hb, et, bJ, hc, eu, ar int32
	var bK, ev, hd, bL, ew, ex, ey, bM, ez, as, he, eA, eB, at, eC, hf int32
	var eD, bN, hg, eE, au, hh, eF, bO, hi, eG, av, bP, eH, hj, bQ, eI int32
	var eJ, eK, bR, eL, aw, hk, eM, eN, ax, eO, hl, hm, hn, ho, eP, hp int32
	var hq, hr, p, e, bS, hs, eQ, q, eR, bT, ht, hu, ay, hv, bU, hw int32
	var hx, r, az, eS, bV, eT, hy, eU, hz, hA, eV, bW, s, f, bX, hB int32
	var eW, t, eX, bY, hC, hD, aA, hE, bZ, hF, hG, u, aB, eY, b0, eZ int32
	var hH, e0, hI, hJ, e1, b1 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = fX, f5, gd, gl, gu, gC, gK, gS, g0, g8, hn, hq
	e2 = m.G0
	b = e2 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l1
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+44))
	m.T0[e4].(func(*base.Module, int32, int32, int32))(m, b+108, l2, l4)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < e6 {
		goto c
	}
	i = b + 108
	b2 = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e7 <= b2 {
		ca = b2
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b3 != 0 {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b5 = 0
	aD = *(*int32)(unsafe.Add(a, uint32(fa+b5)))
	if b5 <= aD {
		goto C
	}
	fc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k = v
	w = fc + aD&2147483647
d:
	*(*int32)(unsafe.Add(a, uint32(b+132))) = w
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b6 != 0 {
		goto D
	}
	fe = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(fe+0)))
	b9 = ff
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = b9
	ca = 1
A:
	if ca == 0 {
		goto c
	}
	cb = 0
F:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fh = Fn27948(m, fg, 8793099)
	a = m.M
	if fh == 0 {
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l2)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
	m.T0[fj].(func(*base.Module, int32, int32, int32))(m, b+84, l2, l4)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fl {
		goto c
	}
	l = b + 84
	cc = 0
	fm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if fm <= cc {
		ck = cc
		goto G
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if cd != 0 {
		goto H
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cf = 0
	aG = *(*int32)(unsafe.Add(a, uint32(fp+cf)))
	if cf <= aG {
		goto I
	}
	fr = *(*int32)(unsafe.Add(a, uint32(x)+12))
	o = x
	y = fr + aG&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b+132))) = y
	cg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cg != 0 {
		goto J
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(ft+0)))
	cj = fu
K:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = cj
	ck = 1
G:
	if ck == 0 {
		goto i
	}
	cl = 0
L:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cm = Fn27948(m, fv, 8469387)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(l2)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+40))
	m.T0[fx].(func(*base.Module, int32, int32, int32))(m, b+68, l2, l4)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fz {
		goto c
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fA <= 0 {
		goto M
	}
	if cm != 0 {
		goto N
	}
	cn = 25706700
O:
	if cm != 0 {
		goto P
	}
	co = 25706704
Q:
	g = 0
R:
	aI = b + 68
	if g < 0 {
		goto j
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if fB <= g {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cp != 0 {
		goto S
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(fD+g<<2)))
	ct = fE
T:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ct
j:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(l2)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+16))
	fH = m.T0[fG].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+140, l4)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fH
	c = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fJ = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fJ)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	z = *(*int32)(unsafe.Add(a, uint32(b+136)))
	if z == 0 {
		goto U
	}
	if d < -1 {
		goto f
	}
	if 0&base.B2i32(d == -1) != 0 {
		goto f
	}
	if d == -1 {
		goto V
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(z+d<<1))))
	if fL != 0 {
		goto f
	}
	h = d
	A = 8
k:
	if h <= 1023 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	cu = A | -32
X:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cu)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 1
l:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fQ {
		goto Y
	}
	cv = 46
	aK = 0
	fR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cw = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if cw < aK {
		goto Z
	}
	B = cw >> 5
aa:
	fS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if cx&2 != 0 {
		goto ab
	}
	aL = fS
ac:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cy = base.I32_extend16_s(cx)
	if cy < 0 {
		goto ad
	}
	C = cy >> 5
ae:
	if aK < C {
		goto af
	}
	aM = C
ag:
	cz = 0
	fU = m.G0
	aN = fU - 16
	m.G0 = aN
	*(*uint16)(unsafe.Add(a, uint32(aN)+14)) = uint16(cv)
	cA = C - aM
	if B < cA {
		goto ah
	}
	cB = cA
ai:
	cC = 0
	if cC <= B {
		goto aj
	}
	aO = cC
ak:
	if aO <= 0 {
		E = cz
		goto m
	}
	cD = aO << 1
	D = aL + aM<<1
al:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if cv == fV {
		goto am
	}
	cE = 2
	cF = cD - cE
	if cF != 0 {
		cD = cF
		D = D + cE
		goto al
	}
	E = cz
m:
	m.G0 = aN + 16
	if E != 0 {
		goto an
	}
	cG = -1
ao:
	if cG != -1 {
		goto ap
	}
	cH = 44
	aQ = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cI = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if cI < aQ {
		goto aq
	}
	F = cI >> 5
ar:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if cJ&2 != 0 {
		goto as
	}
	aR = f0
at:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cK = base.I32_extend16_s(cJ)
	if cK < 0 {
		goto au
	}
	G = cK >> 5
av:
	if aQ < G {
		goto aw
	}
	aS = G
ax:
	cL = 0
	f2 = m.G0
	aT = f2 - 16
	m.G0 = aT
	*(*uint16)(unsafe.Add(a, uint32(aT)+14)) = uint16(cH)
	cM = G - aS
	if F < cM {
		goto ay
	}
	cN = cM
az:
	cO = 0
	if cO <= F {
		goto aA
	}
	aU = cO
aB:
	if aU <= 0 {
		I = cL
		goto n
	}
	cP = aU << 1
	H = aR + aS<<1
aC:
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if cH == f3 {
		goto aD
	}
	cQ = 2
	cR = cP - cQ
	if cR != 0 {
		cP = cR
		H = H + cQ
		goto aC
	}
	I = cL
n:
	m.G0 = aT + 16
	if I != 0 {
		goto aE
	}
	cS = -1
aF:
	if cS != -1 {
		goto aG
	}
	cT = 43
	aW = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cU = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if cU < aW {
		goto aH
	}
	J = cU >> 5
aI:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if cV&2 != 0 {
		goto aJ
	}
	aX = f8
aK:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cW = base.I32_extend16_s(cV)
	if cW < 0 {
		goto aL
	}
	K = cW >> 5
aM:
	if aW < K {
		goto aN
	}
	aY = K
aO:
	cX = 0
	ga = m.G0
	aZ = ga - 16
	m.G0 = aZ
	*(*uint16)(unsafe.Add(a, uint32(aZ)+14)) = uint16(cT)
	cY = K - aY
	if J < cY {
		goto aP
	}
	cZ = cY
aQ:
	c0 = 0
	if c0 <= J {
		goto aR
	}
	a0 = c0
aS:
	if a0 <= 0 {
		N = cX
		goto o
	}
	c1 = a0 << 1
	L = aX + aY<<1
aT:
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if cT == gb {
		goto aU
	}
	c2 = 2
	c3 = c1 - c2
	if c3 != 0 {
		c1 = c3
		L = L + c2
		goto aT
	}
	N = cX
o:
	m.G0 = aZ + 16
	if N != 0 {
		goto aV
	}
	c4 = -1
aW:
	if c4 != -1 {
		goto aX
	}
	c5 = 45
	a2 = 0
	gf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if c6 < a2 {
		goto aY
	}
	O = c6 >> 5
aZ:
	gg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if c7&2 != 0 {
		goto a0
	}
	a3 = gg
a1:
	gh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c8 = base.I32_extend16_s(c7)
	if c8 < 0 {
		goto a2
	}
	P = c8 >> 5
a3:
	if a2 < P {
		goto a4
	}
	a4 = P
a5:
	c9 = 0
	gi = m.G0
	a5 = gi - 16
	m.G0 = a5
	*(*uint16)(unsafe.Add(a, uint32(a5)+14)) = uint16(c5)
	da = P - a4
	if O < da {
		goto a6
	}
	db = da
a7:
	dc = 0
	if dc <= O {
		goto a8
	}
	a6 = dc
a9:
	if a6 <= 0 {
		R = c9
		goto p
	}
	dd = a6 << 1
	Q = a3 + a4<<1
ba:
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if c5 == gj {
		goto bb
	}
	de = 2
	df = dd - de
	if df != 0 {
		dd = df
		Q = Q + de
		goto ba
	}
	R = c9
p:
	m.G0 = a5 + 16
	if R != 0 {
		goto bc
	}
	dg = -1
bd:
	if dg != -1 {
		goto be
	}
	dh = 36
	a8 = 0
	gn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	di = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if di < a8 {
		goto bf
	}
	S = di >> 5
bg:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if dj&2 != 0 {
		goto bh
	}
	a9 = gp
bi:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dk = base.I32_extend16_s(dj)
	if dk < 0 {
		goto bj
	}
	T = dk >> 5
bk:
	if a8 < T {
		goto bl
	}
	ba = T
bm:
	dl = 0
	gr = m.G0
	bb = gr - 16
	m.G0 = bb
	*(*uint16)(unsafe.Add(a, uint32(bb)+14)) = uint16(dh)
	dm = T - ba
	if S < dm {
		goto bn
	}
	dn = dm
bo:
	do = 0
	if do <= S {
		goto bp
	}
	bc = do
bq:
	if bc <= 0 {
		V = dl
		goto q
	}
	dp = bc << 1
	U = a9 + ba<<1
br:
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if dh == gs {
		goto bs
	}
	dq = 2
	dr = dp - dq
	if dr != 0 {
		dp = dr
		U = U + dq
		goto br
	}
	V = dl
q:
	m.G0 = bb + 16
	if V != 0 {
		goto bt
	}
	ds = -1
bu:
	if ds != -1 {
		goto bv
	}
	dt = 163
	be = 0
	gw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	du = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if du < be {
		goto bw
	}
	W = du >> 5
bx:
	gx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if dv&2 != 0 {
		goto by
	}
	bf = gx
bz:
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dw = base.I32_extend16_s(dv)
	if dw < 0 {
		goto bA
	}
	X = dw >> 5
bB:
	if be < X {
		goto bC
	}
	bg = X
bD:
	dx = 0
	gz = m.G0
	bh = gz - 16
	m.G0 = bh
	*(*uint16)(unsafe.Add(a, uint32(bh)+14)) = uint16(dt)
	dy = X - bg
	if W < dy {
		goto bE
	}
	dz = dy
bF:
	dA = 0
	if dA <= W {
		goto bG
	}
	bi = dA
bH:
	if bi <= 0 {
		Z = dx
		goto r
	}
	dB = bi << 1
	Y = bf + bg<<1
bI:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if dt == gA {
		goto bJ
	}
	dC = 2
	dD = dB - dC
	if dD != 0 {
		dB = dD
		Y = Y + dC
		goto bI
	}
	Z = dx
r:
	m.G0 = bh + 16
	if Z != 0 {
		goto bK
	}
	dE = -1
bL:
	if dE != -1 {
		goto bM
	}
	dF = 8377
	bk = 0
	gE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dG = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if dG < bk {
		goto bN
	}
	aa = dG >> 5
bO:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if dH&2 != 0 {
		goto bP
	}
	bl = gF
bQ:
	gG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dI = base.I32_extend16_s(dH)
	if dI < 0 {
		goto bR
	}
	ab = dI >> 5
bS:
	if bk < ab {
		goto bT
	}
	bm = ab
bU:
	dJ = 0
	gH = m.G0
	bn = gH - 16
	m.G0 = bn
	*(*uint16)(unsafe.Add(a, uint32(bn)+14)) = uint16(dF)
	dK = ab - bm
	if aa < dK {
		goto bV
	}
	dL = dK
bW:
	dM = 0
	if dM <= aa {
		goto bX
	}
	bo = dM
bY:
	if bo <= 0 {
		ad = dJ
		goto s
	}
	dN = bo << 1
	ac = bl + bm<<1
bZ:
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if dF == gI {
		goto b0
	}
	dO = 2
	dP = dN - dO
	if dP != 0 {
		dN = dP
		ac = ac + dO
		goto bZ
	}
	ad = dJ
s:
	m.G0 = bn + 16
	if ad != 0 {
		goto b1
	}
	dQ = -1
b2:
	if dQ != -1 {
		goto b3
	}
	dR = 165
	bq = 0
	gM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dS = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if dS < bq {
		goto b4
	}
	ae = dS >> 5
b5:
	gN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if dT&2 != 0 {
		goto b6
	}
	br = gN
b7:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dU = base.I32_extend16_s(dT)
	if dU < 0 {
		goto b8
	}
	af = dU >> 5
b9:
	if bq < af {
		goto ca
	}
	bs = af
cb:
	dV = 0
	gP = m.G0
	bt = gP - 16
	m.G0 = bt
	*(*uint16)(unsafe.Add(a, uint32(bt)+14)) = uint16(dR)
	dW = af - bs
	if ae < dW {
		goto cc
	}
	dX = dW
cd:
	dY = 0
	if dY <= ae {
		goto ce
	}
	bu = dY
cf:
	if bu <= 0 {
		ah = dV
		goto t
	}
	dZ = bu << 1
	ag = br + bs<<1
cg:
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if dR == gQ {
		goto ch
	}
	d0 = 2
	d1 = dZ - d0
	if d1 != 0 {
		dZ = d1
		ag = ag + d0
		goto cg
	}
	ah = dV
t:
	m.G0 = bt + 16
	if ah != 0 {
		goto ci
	}
	d2 = -1
cj:
	if d2 != -1 {
		goto ck
	}
	d3 = 8361
	bw = 0
	gU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d4 = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if d4 < bw {
		goto cl
	}
	ai = d4 >> 5
cm:
	gV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if d5&2 != 0 {
		goto cn
	}
	bx = gV
co:
	gW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d6 = base.I32_extend16_s(d5)
	if d6 < 0 {
		goto cp
	}
	aj = d6 >> 5
cq:
	if bw < aj {
		goto cr
	}
	by = aj
cs:
	d7 = 0
	gX = m.G0
	bz = gX - 16
	m.G0 = bz
	*(*uint16)(unsafe.Add(a, uint32(bz)+14)) = uint16(d3)
	d8 = aj - by
	if ai < d8 {
		goto ct
	}
	d9 = d8
cu:
	ea = 0
	if ea <= ai {
		goto cv
	}
	bA = ea
cw:
	if bA <= 0 {
		al = d7
		goto u
	}
	eb = bA << 1
	ak = bx + by<<1
cx:
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if d3 == gY {
		goto cy
	}
	ec = 2
	ed = eb - ec
	if ed != 0 {
		eb = ed
		ak = ak + ec
		goto cx
	}
	al = d7
u:
	m.G0 = bz + 16
	if al != 0 {
		goto cz
	}
	ee = -1
cA:
	if ee != -1 {
		goto cB
	}
	ef = 37
	bC = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eg = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if eg < bC {
		goto cC
	}
	am = eg >> 5
cD:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if eh&2 != 0 {
		goto cE
	}
	bD = g3
cF:
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ei = base.I32_extend16_s(eh)
	if ei < 0 {
		goto cG
	}
	an = ei >> 5
cH:
	if bC < an {
		goto cI
	}
	bE = an
cJ:
	ej = 0
	g5 = m.G0
	bF = g5 - 16
	m.G0 = bF
	*(*uint16)(unsafe.Add(a, uint32(bF)+14)) = uint16(ef)
	ek = an - bE
	if am < ek {
		goto cK
	}
	el = ek
cL:
	em = 0
	if em <= am {
		goto cM
	}
	bG = em
cN:
	if bG <= 0 {
		ap = ej
		goto v
	}
	en = bG << 1
	ao = bD + bE<<1
cO:
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if ef == g6 {
		goto cP
	}
	eo = 2
	ep = en - eo
	if ep != 0 {
		en = ep
		ao = ao + eo
		goto cO
	}
	ap = ej
v:
	m.G0 = bF + 16
	if ap != 0 {
		goto cQ
	}
	eq = -1
cR:
	if eq != -1 {
		goto cS
	}
	er = 8240
	bI = 0
	ha = *(*int32)(unsafe.Add(a, uint32(b)+12))
	es = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if es < bI {
		goto cT
	}
	aq = es >> 5
cU:
	hb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	et = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if et&2 != 0 {
		goto cV
	}
	bJ = hb
cW:
	hc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eu = base.I32_extend16_s(et)
	if eu < 0 {
		goto cX
	}
	ar = eu >> 5
cY:
	if bI < ar {
		goto cZ
	}
	bK = ar
c0:
	ev = 0
	hd = m.G0
	bL = hd - 16
	m.G0 = bL
	*(*uint16)(unsafe.Add(a, uint32(bL)+14)) = uint16(er)
	ew = ar - bK
	if aq < ew {
		goto c1
	}
	ex = ew
c2:
	ey = 0
	if ey <= aq {
		goto c3
	}
	bM = ey
c4:
	if bM <= 0 {
		at = ev
		goto w
	}
	ez = bM << 1
	as = bJ + bK<<1
c5:
	he = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if er == he {
		goto c6
	}
	eA = 2
	eB = ez - eA
	if eB != 0 {
		ez = eB
		as = as + eA
		goto c5
	}
	at = ev
w:
	m.G0 = bL + 16
	if at != 0 {
		goto c7
	}
	eC = -1
c8:
	if eC != -1 {
		goto c9
	}
	eD = 8217
	bN = 0
	hg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eE = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if eE < bN {
		goto da
	}
	au = eE >> 5
db:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if eF&2 != 0 {
		goto dc
	}
	bO = hh
dd:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eG = base.I32_extend16_s(eF)
	if eG < 0 {
		goto de
	}
	av = eG >> 5
df:
	if bN < av {
		goto dg
	}
	bP = av
dh:
	eH = 0
	hj = m.G0
	bQ = hj - 16
	m.G0 = bQ
	*(*uint16)(unsafe.Add(a, uint32(bQ)+14)) = uint16(eD)
	eI = av - bP
	if au < eI {
		goto di
	}
	eJ = eI
dj:
	eK = 0
	if eK <= au {
		goto dk
	}
	bR = eK
dl:
	if bR <= 0 {
		ax = eH
		goto x
	}
	eL = bR << 1
	aw = bO + bP<<1
dm:
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if eD == hk {
		goto dn
	}
	eM = 2
	eN = eL - eM
	if eN != 0 {
		eL = eN
		aw = aw + eM
		goto dm
	}
	ax = eH
x:
	m.G0 = bQ + 16
	if ax != 0 {
		goto do
	}
	eO = -1
dp:
	if eO == -1 {
		goto b
	}
	Fn25966(m, 7, c, l4)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
b:
	hm = *(*int32)(unsafe.Add(a, uint32(l4)))
	hn = Fn26647(m, c)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if 0 < hm {
		goto c
	}
	eP = g + 1
	hp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if eP < hp {
		g = eP
		goto R
	}
M:
	p = b + 84
	e = cl + 1
	bS = 0
	if e < bS {
		bW = bS
		goto y
	}
	hs = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if hs <= e {
		bW = bS
		goto y
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if eQ != 0 {
		goto dq
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(hv+e<<2)))
	if 0 <= bU {
		goto dr
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	r = ay
	az = hx + bU&2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b+132))) = az
	eS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eS != 0 {
		goto ds
	}
	hz = *(*int32)(unsafe.Add(a, uint32(p)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(hz+e<<2)))
	eV = hA
dt:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = eV
	bW = 1
y:
	if bW != 0 {
		cl = e
		goto L
	}
i:
	s = b + 108
	f = cb + 1
	bX = 0
	if f < bX {
		b1 = bX
		goto z
	}
	hB = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if hB <= f {
		b1 = bX
		goto z
	}
	eW = *(*int32)(unsafe.Add(a, uint32(s)))
	if eW != 0 {
		goto du
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(hE+f<<2)))
	if 0 <= bZ {
		goto dv
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	u = aA
	aB = hG + bZ&2147483647
h:
	*(*int32)(unsafe.Add(a, uint32(b+132))) = aB
	eY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eY != 0 {
		goto dw
	}
	hI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI+f<<2)))
	e1 = hJ
dx:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = e1
	b1 = 1
z:
	if b1 != 0 {
		cb = f
		goto F
	}
c:
	m.G0 = b + 144
	return
a:
	return
B:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(b3+0))))
	if !(aC < b4) {
		e9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
		k = j
		w = e9 + aC - b4
		goto d
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = j
	w = e8 + aC
	goto d
C:
	fb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	k = v
	w = fb + aD
	goto d
D:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(b6+0))))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if b7 <= aE {
		goto dy
	}
	b8 = aE
dz:
	b9 = b8 | 1610612736
	goto E
dy:
	fd = *(*int32)(unsafe.Add(a, uint32(k)+28))
	b8 = fd + (aE - b7)
	goto dz
H:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(cd+0))))
	if !(aF < ce) {
		fo = *(*int32)(unsafe.Add(a, uint32(n)+12))
		o = n
		y = fo + aF - ce
		goto e
	}
	fn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = n
	y = fn + aF
	goto e
I:
	fq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	o = x
	y = fq + aG
	goto e
J:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(cg+0))))
	ch = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if ch <= aH {
		goto dA
	}
	ci = aH
dB:
	cj = ci | 1610612736
	goto K
dA:
	fs = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ci = fs + (aH - ch)
	goto dB
N:
	cn = 25706708
	goto O
P:
	co = 25706712
	goto Q
Y:
	hq = Fn26647(m, c)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto c
S:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(cp+g<<1))))
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+32))
	if cr <= aJ {
		goto dC
	}
	cs = aJ
dD:
	ct = cs | 1610612736
	goto T
dC:
	fC = *(*int32)(unsafe.Add(a, uint32(cq)+28))
	cs = fC + (aJ - cr)
	goto dD
U:
	fK = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fK)
	goto l
V:
	if d != -1 {
		h = d
		A = 8
		goto k
	}
	fN = Fn26892(m, z)
	a = m.M
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = fN
	A = fO
	goto k
f:
	fM = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fM)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto l
W:
	cu = A&31 | h<<5
	goto X
Z:
	B = fR
	goto aa
ab:
	aL = b + 10
	goto ac
ad:
	C = fT
	goto ae
af:
	aM = aK
	goto ag
ah:
	cB = B
	goto ai
aj:
	aO = cB
	goto ak
am:
	E = D
	goto m
an:
	cG = (E - aL) >> 1
	goto ao
ap:
	aP = Fn25405(m, 152)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if aP != 0 {
		goto dE
	}
dF:
	*(*int32)(unsafe.Add(a, uint32(co))) = aP
	goto b
dE:
	fX = Fn26607(m, aP, c, l4)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto dF
aq:
	F = fZ
	goto ar
as:
	aR = b + 10
	goto at
au:
	G = f1
	goto av
aw:
	aS = aQ
	goto ax
ay:
	cN = F
	goto az
aA:
	aU = cN
	goto aB
aD:
	I = H
	goto n
aE:
	cS = (I - aR) >> 1
	goto aF
aG:
	aV = Fn25405(m, 152)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if aV != 0 {
		goto dG
	}
dH:
	*(*int32)(unsafe.Add(a, uint32(cn))) = aV
	goto b
dG:
	f5 = Fn26607(m, aV, c, l4)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto dH
aH:
	J = f7
	goto aI
aJ:
	aX = b + 10
	goto aK
aL:
	K = f9
	goto aM
aN:
	aY = aW
	goto aO
aP:
	cZ = J
	goto aQ
aR:
	a0 = cZ
	goto aS
aU:
	N = L
	goto o
aV:
	c4 = (N - aX) >> 1
	goto aW
aX:
	a1 = Fn25405(m, 152)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if a1 != 0 {
		goto dI
	}
dJ:
	*(*int32)(unsafe.Add(a, _consts[102])) = a1
	goto b
dI:
	gd = Fn26607(m, a1, c, l4)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto dJ
aY:
	O = gf
	goto aZ
a0:
	a3 = b + 10
	goto a1
a2:
	P = gh
	goto a3
a4:
	a4 = a2
	goto a5
a6:
	db = O
	goto a7
a8:
	a6 = db
	goto a9
bb:
	R = Q
	goto p
bc:
	dg = (R - a3) >> 1
	goto bd
be:
	a7 = Fn25405(m, 152)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if a7 != 0 {
		goto dK
	}
dL:
	*(*int32)(unsafe.Add(a, _consts[103])) = a7
	goto b
dK:
	gl = Fn26607(m, a7, c, l4)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto dL
bf:
	S = gn
	goto bg
bh:
	a9 = b + 10
	goto bi
bj:
	T = gq
	goto bk
bl:
	ba = a8
	goto bm
bn:
	dn = S
	goto bo
bp:
	bc = dn
	goto bq
bs:
	V = U
	goto q
bt:
	ds = (V - a9) >> 1
	goto bu
bv:
	bd = Fn25405(m, 152)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if bd != 0 {
		goto dM
	}
dN:
	*(*int32)(unsafe.Add(a, _consts[104])) = bd
	goto b
dM:
	gu = Fn26607(m, bd, c, l4)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto dN
bw:
	W = gw
	goto bx
by:
	bf = b + 10
	goto bz
bA:
	X = gy
	goto bB
bC:
	bg = be
	goto bD
bE:
	dz = W
	goto bF
bG:
	bi = dz
	goto bH
bJ:
	Z = Y
	goto r
bK:
	dE = (Z - bf) >> 1
	goto bL
bM:
	bj = Fn25405(m, 152)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if bj != 0 {
		goto dO
	}
dP:
	*(*int32)(unsafe.Add(a, _consts[105])) = bj
	goto b
dO:
	gC = Fn26607(m, bj, c, l4)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto dP
bN:
	aa = gE
	goto bO
bP:
	bl = b + 10
	goto bQ
bR:
	ab = gG
	goto bS
bT:
	bm = bk
	goto bU
bV:
	dL = aa
	goto bW
bX:
	bo = dL
	goto bY
b0:
	ad = ac
	goto s
b1:
	dQ = (ad - bl) >> 1
	goto b2
b3:
	bp = Fn25405(m, 152)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if bp != 0 {
		goto dQ
	}
dR:
	*(*int32)(unsafe.Add(a, _consts[106])) = bp
	goto b
dQ:
	gK = Fn26607(m, bp, c, l4)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto dR
b4:
	ae = gM
	goto b5
b6:
	br = b + 10
	goto b7
b8:
	af = gO
	goto b9
ca:
	bs = bq
	goto cb
cc:
	dX = ae
	goto cd
ce:
	bu = dX
	goto cf
ch:
	ah = ag
	goto t
ci:
	d2 = (ah - br) >> 1
	goto cj
ck:
	bv = Fn25405(m, 152)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if bv != 0 {
		goto dS
	}
dT:
	*(*int32)(unsafe.Add(a, _consts[107])) = bv
	goto b
dS:
	gS = Fn26607(m, bv, c, l4)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto dT
cl:
	ai = gU
	goto cm
cn:
	bx = b + 10
	goto co
cp:
	aj = gW
	goto cq
cr:
	by = bw
	goto cs
ct:
	d9 = ai
	goto cu
cv:
	bA = d9
	goto cw
cy:
	al = ak
	goto u
cz:
	ee = (al - bx) >> 1
	goto cA
cB:
	bB = Fn25405(m, 152)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if bB != 0 {
		goto dU
	}
dV:
	*(*int32)(unsafe.Add(a, _consts[108])) = bB
	goto b
dU:
	g0 = Fn26607(m, bB, c, l4)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	goto dV
cC:
	am = g2
	goto cD
cE:
	bD = b + 10
	goto cF
cG:
	an = g4
	goto cH
cI:
	bE = bC
	goto cJ
cK:
	el = am
	goto cL
cM:
	bG = el
	goto cN
cP:
	ap = ao
	goto v
cQ:
	eq = (ap - bD) >> 1
	goto cR
cS:
	bH = Fn25405(m, 152)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if bH != 0 {
		goto dW
	}
dX:
	*(*int32)(unsafe.Add(a, _consts[109])) = bH
	goto b
dW:
	g8 = Fn26607(m, bH, c, l4)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	goto dX
cT:
	aq = ha
	goto cU
cV:
	bJ = b + 10
	goto cW
cX:
	ar = hc
	goto cY
cZ:
	bK = bI
	goto c0
c1:
	ex = aq
	goto c2
c3:
	bM = ex
	goto c4
c6:
	at = as
	goto w
c7:
	eC = (at - bJ) >> 1
	goto c8
c9:
	Fn25966(m, 14, c, l4)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto b
da:
	au = hg
	goto db
dc:
	bO = b + 10
	goto dd
de:
	av = hi
	goto df
dg:
	bP = bN
	goto dh
di:
	eJ = au
	goto dj
dk:
	bR = eJ
	goto dl
dn:
	ax = aw
	goto x
do:
	eO = (ax - bO) >> 1
	goto dp
dq:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(eQ+e<<1))))
	if !(bT < eR) {
		hu = *(*int32)(unsafe.Add(a, uint32(q)+12))
		r = q
		az = hu + bT - eR
		goto g
	}
	ht = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = q
	az = ht + bT
	goto g
dr:
	hw = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	r = ay
	az = hw + bU
	goto g
ds:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(eS+e<<1))))
	eT = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if eT <= bV {
		goto dY
	}
	eU = bV
dZ:
	eV = eU | 1610612736
	goto dt
dY:
	hy = *(*int32)(unsafe.Add(a, uint32(r)+28))
	eU = hy + (bV - eT)
	goto dZ
du:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(eW+f<<1))))
	if !(bY < eX) {
		hD = *(*int32)(unsafe.Add(a, uint32(t)+12))
		u = t
		aB = hD + bY - eX
		goto h
	}
	hC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = t
	aB = hC + bY
	goto h
dv:
	hF = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	u = aA
	aB = hF + bZ
	goto h
dw:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(eY+f<<1))))
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if eZ <= b0 {
		goto d0
	}
	e0 = b0
d1:
	e1 = e0 | 1610612736
	goto dx
d0:
	hH = *(*int32)(unsafe.Add(a, uint32(u)+28))
	e0 = hH + (b0 - eZ)
	goto d1
}
func Fn26290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var ap, cE, z, b, cF, f, e, D, bn, bo, cG, cH, cI, cJ, bp, bq int32
	var aq, cK, cL, cM, E, br, bs, bt, cN, cO, ar, A, B, T, U, bu int32
	var bv, V, g, h, W, bw, bx, by, as, at, bz, N, O, bA, v, bB int32
	var w, au, cP, bC, bD, cQ, av, cR, aw, ax, cS, X, Y, bE, r, F int32
	var cT, P, bF, x, s, ay, bG, G, j, H, cU, cV, k, bH, Z, bI int32
	var cW, az, cX, bJ, cY, C, aA, bK, bL, bM, bN, t, i, y, aa, aB int32
	var aC, aD, cZ, aE, aF, ab, aG, aH, aI, aJ, aK, c0, aL, aM, aN, ac int32
	var aO, ad, ae, af, ag, I, Q, l, bO, bP, aP, bQ, aQ, c1, aR, bR int32
	var bS, bT, bU, bV, bW, n, bX, o, c2, bY, c3, bZ, c4, b0, c5, b1 int32
	var c6, b2, c7, b3, c8, b4, c9, ah, b5, aS, b6, b7, b8, J, K, b9 int32
	var da, aT, ca, db, dc, dd, cb, aU, aV, cc, cd, aW, aX, ce, de, cf int32
	var cg, ch, aY, ci, df, R, dg, c, d, dh, ai, di, cj, dj, aZ, ck int32
	var dk, dl, dm, dn, cl, do, dp, aj, ak, L, a0, a1, a2, a3, dq, a4 int32
	var a5, al, a6, a7, a8, a9, ba, dr, bb, bc, bd, am, be, bf, bg, bh int32
	var bi, S, an, u, cm, cn, bj, co, bk, ds, bl, cp, cq, cr, cs, ct int32
	var cu, p, cv, q, dt, cw, du, cx, dv, cy, dw, cz, dx, cA, dy, cB int32
	var dz, cC, dA, ao, cD, bm int32
	_ = cS
	ap = 0
	cE = m.G0
	z = cE - 16
	m.G0 = z
	*(*uint8)(unsafe.Add(a, uint32(l0)+67)) = uint8(ap)
	b = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	if b != 0 {
		goto z
	}
A:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if dg&128 == 0 {
		goto b
	}
	if 65536 <= uint32(l2) {
		goto B
	}
	if 40870 <= uint32(l2) {
		goto C
	}
	if uint32(l2) < 1106 {
		goto b
	}
	if uint32(l2) < 7743 {
		goto D
	}
	if l2 == 7743 {
		goto b
	}
	if 8208 <= uint32(l2) {
		goto m
	}
	c = -7744
	d = 24296688
a:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = dh + (c + l2) - 1687218
	di = base.I32_div_u_s(ai, int32(12600))
	cj = 127
	dj = di - cj
	*(*uint8)(unsafe.Add(a, uint32(z)+12)) = uint8(dj)
	aZ = 10
	ck = base.I32_div_u_s(ai, aZ)
	dk = base.I32_rem_u_s(ck, int32(126))
	dl = dk - cj
	*(*uint8)(unsafe.Add(a, uint32(z)+14)) = uint8(dl)
	dm = base.I32_div_u_s(ai, int32(1260))
	dn = base.I32_rem_u_s(dm, aZ)
	cl = 48
	do = dn | cl
	*(*uint8)(unsafe.Add(a, uint32(z)+13)) = uint8(do)
	dp = ai - ck*aZ | cl
	*(*uint8)(unsafe.Add(a, uint32(z)+15)) = uint8(dp)
	aj = z + 12
	ak = 4
	L = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l7 == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if a0 == 0 {
		goto n
	}
	if uint32(L) < uint32(l6) {
		goto E
	}
	bf = aj
	bg = L
	bh = ak
	bi = a0
o:
	*(*int32)(unsafe.Add(a, uint32(l7))) = bi
	S = bf
	an = bg
	u = bh
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = an
	if 0 < u {
		goto F
	}
G:
	bm = ap
p:
	m.G0 = z + 16
	return bm
z:
	cF = m.G0
	f = cF - 48
	m.G0 = f
	e = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	bn = int32(*(*int8)(unsafe.Add(a, uint32(l0)+35)))
	if b == e {
		G = e
		goto d
	}
	bo = l2 >> 10
	cG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cG <= bo {
		G = e
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bp = b + cJ
	bq = 3
	aq = 1
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(bp+bo<<(uint(aq)%32)))))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(bp+int32(uint32(l2)>>(uint(bq)%32))&126+cK<<(uint(aq)%32)))))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(b+cI+cL<<(uint(bq)%32)+l2&15<<(uint(aq)%32)))))
	E = *(*int32)(unsafe.Add(a, uint32(b+cH+cM<<2)))
	if E == 0 {
		G = e
		goto d
	}
	if uint32(E) <= 2031615 {
		goto H
	}
	if E&536870912 != 0 {
		G = e
		goto d
	}
	if base.B2i32(bn == 0)&(base.B2i32(uint32(E) < 1073741824)&base.B2i32(uint32(l2-63744) < 4294960896))&base.B2i32(uint32(l2-1114112) < 4294836224) != 0 {
		G = e
		goto d
	}
	ay = E
	bG = 2
I:
	if ay == -2147483647 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = ay
	G = bG
d:
	j = G
i:
	if 2 <= j {
		goto K
	}
	if j < 0 {
		goto L
	}
	ci = 0
	if j != 1 {
		R = ci
		goto f
	}
	df = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+67)) = uint8(df)
	R = ci
f:
	m.G0 = f + 48
	if R != 0 {
		bm = ap
		goto p
	}
	goto A
c:
	if s != 0 {
		ay = x
		bG = s
		goto I
	}
	j = 0
	goto i
M:
	if l9 != 0 {
		x = g
		s = h
		goto c
	}
	bF = A + B
	if 19 < bF {
		x = g
		s = h
		goto c
	}
	j = -2 - bF
	goto i
H:
	br = base.B2i32(bn == 0)
	bs = l2 - 63744
	bt = l2 - 1114112
	cN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ar = E
	A = e
	B = e
	T = e
	U = e
N:
	bu = b + cO + ar<<1
	bv = b + cN + ar<<2
	V = *(*int32)(unsafe.Add(a, uint32(bv)))
	if V == 0 {
		g = T
		h = U
		goto j
	}
	if V&536870912 != 0 {
		g = T
		h = U
		goto j
	}
	if base.B2i32(uint32(V) < 1073741824)&(br&(base.B2i32(uint32(bs) < 4294960896)&base.B2i32(uint32(bt) < 4294836224))) != 0 {
		g = T
		h = U
		goto j
	}
	g = V
	h = A + B + 2
j:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if A < e {
		goto O
	}
	if (l4-D)>>1 <= B {
		goto M
	}
	bx = 1
	by = D + B<<(uint(bx)%32)
	as = A
	at = B + bx
P:
	bz = 2
	N = bu + bz
	O = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	bA = 0
	if uint32(W) < uint32(bz) {
		r = bA
		F = W
		goto e
	}
	v = bA
	bB = W
	w = W
Q:
	if uint32(bB) <= 4 {
		goto R
	}
	aw = base.I32_div_s(v+w, int32(2))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(N+aw<<1))))
	cS = base.B2i32(uint32(O&65535) < uint32(ax))
	if uint32(O&65535) < uint32(ax) {
		goto S
	}
	X = w
T:
	if uint32(O&65535) < uint32(ax) {
		goto U
	}
	Y = aw
V:
	bE = X - Y
	if 1 < bE {
		v = Y
		bB = bE
		w = X
		goto Q
	}
	r = Y
	F = X
e:
	if F <= r {
		x = g
		s = h
		goto c
	}
	if r < 0 {
		x = g
		s = h
		goto c
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(N+r<<1))))
	if cT != O&65535 {
		x = g
		s = h
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(bv+4+r<<2)))
	if uint32(P) < 16777216 {
		ar = P
		A = as
		B = at
		T = g
		U = h
		goto N
	}
	if P&536870912 != 0 {
		x = g
		s = h
		goto c
	}
	if base.B2i32(uint32(P) < 1073741824)&base.B2i32(uint32(bs) < 4294960896)&br&base.B2i32(uint32(bt) < 4294836224) != 0 {
		x = g
		s = h
		goto c
	}
	x = P
	s = as + at + 2
	goto c
O:
	bw = 1
	by = e + A<<(uint(bw)%32)
	as = A + bw
	at = B
	goto P
R:
	au = O & 65535
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(N+v<<1))))
	if uint32(au) <= uint32(cP) {
		r = v
		F = w
		goto e
	}
	bC = 1
	bD = v + bC
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(N+bD<<(uint(bC)%32)))))
	if uint32(au) <= uint32(cQ) {
		goto W
	}
	av = v + 2
	if w <= av {
		goto q
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(N+av<<1))))
	if uint32(cR) < uint32(au) {
		goto q
	}
	r = av
	F = w
	goto e
W:
	r = bD
	F = w
	goto e
q:
	r = v + 3
	F = w
	goto e
S:
	X = aw
	goto T
U:
	Y = v
	goto V
J:
	j = 1
	goto i
K:
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if H&520093696 == 16777216 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l3))) = D + j<<1 - 4
	k = int32(uint32(H)>>24) & 31
	if uint32(k) <= 3 {
		goto Z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	C = b + cY + H&16777215
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aA == 0 {
		t = C
		i = k
		goto k
	}
	bK = 1
	if k != bK {
		goto s
	}
	if aA <= 1 {
		goto s
	}
	bL = bK
	bM = 15
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bL
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bM)
	bN = f + 16 | 1
	if C == bN {
		goto t
	}
	if k == 0 {
		goto t
	}
	base.MemoryCopy(m, bN, C, k)
t:
	t = f + 16
	i = k + 1
k:
	y = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l7 == 0 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l7)))
	if aa == 0 {
		goto u
	}
	if i <= 0 {
		goto ab
	}
	if uint32(y) < uint32(l6) {
		goto ac
	}
	ad = t
	ae = y
	af = i
	ag = aa
l:
	*(*int32)(unsafe.Add(a, uint32(l7))) = ag
	I = ad
	Q = ae
	l = af
g:
	*(*int32)(unsafe.Add(a, uint32(l5))) = Q
	if 0 < l {
		goto ad
	}
ae:
	R = 1
	goto f
X:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+200)))
	if cV == 219 {
		R = 0
		goto f
	}
	goto Y
Z:
	bH = 1
	Z = f + 16 | bH
	switch k - bH {
	case 0:
		bJ = Z
	case 1:
		az = Z
		goto v
	case 2:
		goto af
	default:
		C = Z
		goto r
	}
ag:
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(H)
	C = Z
	goto r
v:
	cX = int32(uint32(H) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(cX)
	bJ = az + 1
	goto ag
af:
	bI = 16
	cW = int32(uint32(H) >> (uint(bI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cW)
	az = f + bI | 2
	goto v
s:
	if aA != 1 {
		t = C
		i = k
		goto k
	}
	if uint32(k) < 2 {
		t = C
		i = k
		goto k
	}
	bL = 2
	bM = 14
	goto aa
ac:
	aH = t
	aI = i
	aJ = y
	aK = aa
ah:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(aK))) = l8
	aL = 1
	aM = aI - aL
	aN = aK + 4
	ac = aJ + aL
	aO = aH + aL
	if uint32(aI) < 2 {
		ad = aO
		ae = ac
		af = aM
		ag = aN
		goto l
	}
	if uint32(ac) < uint32(l6) {
		aH = aO
		aI = aM
		aJ = ac
		aK = aN
		goto ah
	}
	ad = aO
	ae = ac
	af = aM
	ag = aN
	goto l
u:
	if i <= 0 {
		goto ai
	}
	if uint32(l6) <= uint32(y) {
		goto aj
	}
	aB = t
	aC = i
	aD = y
ak:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(cZ)
	aE = 1
	aF = aC - aE
	ab = aD + aE
	aG = aB + aE
	if uint32(aC) < 2 {
		I = aG
		Q = ab
		l = aF
		goto g
	}
	if uint32(ab) < uint32(l6) {
		aB = aG
		aC = aF
		aD = ab
		goto ak
	}
	I = aG
	Q = ab
	l = aF
	goto g
ab:
	ad = t
	ae = y
	af = i
	ag = aa
	goto l
ai:
	I = t
	Q = y
	l = i
	goto g
aj:
	I = t
	Q = y
	l = i
	goto g
ad:
	if l0 == 0 {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(l)
	bO = l0 + 76
	bP = l & 7
	if bP == 0 {
		goto al
	}
	aP = I
	bQ = bP
	aQ = bO
am:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(c1)
	aR = 1
	bR = aQ + aR
	bS = aP + aR
	bT = bQ - aR
	if bT != 0 {
		aP = bS
		bQ = bT
		aQ = bR
		goto am
	}
	bU = bS
	bV = bR
	bW = l & -8
an:
	if uint32(l) < 8 {
		goto w
	}
	n = bU
	bX = bW + 8
	o = bV
ao:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(c2)
	bY = 1
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(n+bY))))
	*(*uint8)(unsafe.Add(a, uint32(o+bY))) = uint8(c3)
	bZ = 2
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(n+bZ))))
	*(*uint8)(unsafe.Add(a, uint32(o+bZ))) = uint8(c4)
	b0 = 3
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+b0))))
	*(*uint8)(unsafe.Add(a, uint32(o+b0))) = uint8(c5)
	b1 = 4
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(n+b1))))
	*(*uint8)(unsafe.Add(a, uint32(o+b1))) = uint8(c6)
	b2 = 5
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(n+b2))))
	*(*uint8)(unsafe.Add(a, uint32(o+b2))) = uint8(c7)
	b3 = 6
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+b3))))
	*(*uint8)(unsafe.Add(a, uint32(o+b3))) = uint8(c8)
	b4 = 7
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(n+b4))))
	*(*uint8)(unsafe.Add(a, uint32(o+b4))) = uint8(c9)
	ah = 8
	b5 = bX - ah
	if ah < b5 {
		n = n + ah
		bX = b5
		o = o + ah
		goto ao
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l10))) = 15
	goto ae
al:
	bU = I
	bV = bO
	bW = l
	goto an
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = l2
	aS = -2 - j
	if 4294967293 < uint32(j) {
		aY = D
		goto x
	}
	b6 = aS & 3
	b7 = 0
	if uint32(j) <= 4294967290 {
		goto ap
	}
	cc = b7
	cd = D
aq:
	aW = cc<<1 + l0 + 184
	aX = cd
	ce = b6
ar:
	de = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(de)
	cf = 2
	cg = aX + cf
	ch = ce - 1
	if ch != 0 {
		aW = aW + cf
		aX = cg
		ce = ch
		goto ar
	}
	aY = cg
x:
	*(*uint8)(unsafe.Add(a, uint32(l0)+253)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(l3))) = aY
	R = 1
	goto f
ap:
	b8 = b7
	J = l0 + 190
	K = D
as:
	b9 = 6
	da = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	*(*uint16)(unsafe.Add(a, uint32(J-b9))) = uint16(da)
	aT = 4
	ca = 2
	db = int32(*(*uint16)(unsafe.Add(a, uint32(K+ca))))
	*(*uint16)(unsafe.Add(a, uint32(J-aT))) = uint16(db)
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(K+aT))))
	*(*uint16)(unsafe.Add(a, uint32(J-ca))) = uint16(dc)
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(K+b9))))
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(dd)
	cb = 8
	aU = K + cb
	aV = b8 + aT
	if aS&-4 != aV {
		b8 = aV
		J = J + cb
		K = aU
		goto as
	}
	if b6 == 0 {
		aY = aU
		goto x
	}
	cc = aV
	cd = aU
	goto aq
b:
	*(*int32)(unsafe.Add(a, uint32(l10))) = 10
	bm = l2
	goto p
B:
	if 1114111 < uint32(l2) {
		goto b
	}
	c = -65536
	d = 24296640
	goto a
m:
	if 4294963000 < uint32(l2-63788) {
		goto at
	}
	if uint32(l2) < 9795 {
		goto b
	}
	if uint32(l2) < 11905 {
		goto au
	}
	if 4294966265 < uint32(l2-65072) {
		goto av
	}
	if 4294966410 < uint32(l2-16470) {
		goto aw
	}
	if uint32(l2) < 13851 {
		goto b
	}
	if uint32(l2) < 14616 {
		goto ax
	}
	if 4294966592 < uint32(l2-19575) {
		goto ay
	}
	if uint32(l2) < 16736 {
		goto b
	}
	if uint32(l2) < 17207 {
		goto az
	}
	if 4294966854 < uint32(l2-18759) {
		goto aA
	}
	if uint32(l2) < 17623 {
		goto b
	}
	if uint32(l2) < 17996 {
		goto aB
	}
	if uint32(l2) <= 65509 {
		goto b
	}
	c = -65510
	d = 24296848
	goto a
C:
	if 55295 < uint32(l2) {
		goto m
	}
	c = -40870
	d = 24296656
	goto a
D:
	c = -1106
	d = 24296672
	goto a
at:
	c = -59493
	d = 24296704
	goto a
au:
	c = -9795
	d = 24296720
	goto a
av:
	c = -64042
	d = 24296736
	goto a
aw:
	c = -15585
	d = 24296752
	goto a
ax:
	c = -13851
	d = 24296768
	goto a
ay:
	c = -18872
	d = 24296784
	goto a
az:
	c = -16736
	d = 24296800
	goto a
aA:
	c = -18318
	d = 24296816
	goto a
aB:
	c = -17623
	d = 24296832
	goto a
E:
	a7 = aj
	a8 = ak
	a9 = L
	ba = a0
aC:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(dr)
	*(*int32)(unsafe.Add(a, uint32(ba))) = l8
	bb = 1
	bc = a8 - bb
	bd = ba + 4
	am = a9 + bb
	be = a7 + bb
	if uint32(a8) < 2 {
		bf = be
		bg = am
		bh = bc
		bi = bd
		goto o
	}
	if uint32(am) < uint32(l6) {
		a7 = be
		a8 = bc
		a9 = am
		ba = bd
		goto aC
	}
	bf = be
	bg = am
	bh = bc
	bi = bd
	goto o
n:
	if uint32(l6) <= uint32(L) {
		goto aD
	}
	a1 = aj
	a2 = ak
	a3 = L
aE:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(dq)
	a4 = 1
	a5 = a2 - a4
	al = a3 + a4
	a6 = a1 + a4
	if uint32(a2) < 2 {
		S = a6
		an = al
		u = a5
		goto h
	}
	if uint32(al) < uint32(l6) {
		a1 = a6
		a2 = a5
		a3 = al
		goto aE
	}
	S = a6
	an = al
	u = a5
	goto h
aD:
	S = aj
	an = L
	u = ak
	goto h
F:
	if l0 == 0 {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(u)
	cm = l0 + 76
	cn = u & 7
	if cn == 0 {
		goto aF
	}
	bj = S
	co = cn
	bk = cm
aG:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(ds)
	bl = 1
	cp = bk + bl
	cq = bj + bl
	cr = co - bl
	if cr != 0 {
		bj = cq
		co = cr
		bk = cp
		goto aG
	}
	cs = cq
	ct = cp
	cu = u & -8
aH:
	if uint32(u) < 8 {
		goto y
	}
	p = cs
	cv = cu + 8
	q = ct
aI:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dt)
	cw = 1
	du = int32(*(*uint8)(unsafe.Add(a, uint32(p+cw))))
	*(*uint8)(unsafe.Add(a, uint32(q+cw))) = uint8(du)
	cx = 2
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(p+cx))))
	*(*uint8)(unsafe.Add(a, uint32(q+cx))) = uint8(dv)
	cy = 3
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(p+cy))))
	*(*uint8)(unsafe.Add(a, uint32(q+cy))) = uint8(dw)
	cz = 4
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(p+cz))))
	*(*uint8)(unsafe.Add(a, uint32(q+cz))) = uint8(dx)
	cA = 5
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p+cA))))
	*(*uint8)(unsafe.Add(a, uint32(q+cA))) = uint8(dy)
	cB = 6
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(p+cB))))
	*(*uint8)(unsafe.Add(a, uint32(q+cB))) = uint8(dz)
	cC = 7
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(p+cC))))
	*(*uint8)(unsafe.Add(a, uint32(q+cC))) = uint8(dA)
	ao = 8
	cD = cv - ao
	if ao < cD {
		p = p + ao
		cv = cD
		q = q + ao
		goto aI
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l10))) = 15
	goto G
aF:
	cs = S
	ct = cm
	cu = u
	goto aH
}
func Fn26407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, t, S, an, j, ao, ap, aq, ar, n, a6, T, y, a7, u, as int32
	var a8, F, at, au, av, aw, U, ax, a9, v, o, p, g, ba, ay, V int32
	var G, b, W, H, X, c, q, w, Y, Z, az, bb, aA, z, aB, bc int32
	var aC, I, bd, aD, aE, aF, aG, aH, aI, J, aa, be, aJ, aK, ab, aL int32
	var A, d, k, l, ac, aM, K, L, ad, r, aN, aO, aP, aQ, bf, aR int32
	var ae, B, N, af, ag, aS, ah, aT, aU, x, C, O, P, e, aV, aW int32
	var aX, bg, aY, Q, s, aZ, bh, bi, a0, a1, bj, a2, ai, D, aj, ak int32
	var al, R, a3, bk, h, i, bl, a4, am, E, f int32
	a5 = m.G0
	t = a5 - 16
	m.G0 = t
	switch l2 {
	case 0, 3:
		j = l1
		goto g
	case 1:
		goto n
	case 2, 4:
		goto o
	default:
		f = -1
	}
b:
	m.G0 = t + 16
	return f
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < v {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bf == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	aR = 1
	ae = v + aR
	B = o - 4
	N = p - aR
r:
	if 0 <= ae {
		h = N
		i = B
		goto c
	}
	if B <= 0 {
		h = N
		i = B
		goto c
	}
	af = ae
	ag = N
	aS = B
s:
	ah = 1
	aT = aS - ah
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aT
	aU = int32(*(*int8)(unsafe.Add(a, uint32(aT+g))))
	if 0 <= aU {
		goto t
	}
	x = t + 12
	C = aU & 255
	if C&192 != 128 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if O <= 0 {
		goto a
	}
	P = O - 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g+P))))
	if uint32((e+62)&255) <= 50 {
		goto u
	}
	if P <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(e) {
		goto a
	}
	aY = C & 63
	Q = O - 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g+Q))))
	if uint32((s+32)&255) <= 20 {
		goto v
	}
	if Q <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(s) {
		goto a
	}
	a0 = O - 3
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+a0))))
	if 4 < uint32((a1+16)&255) {
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>4))+uint32(_consts[110]))))
	a2 = a1 & 7
	if int32(uint32(bj)>>(uint(a2)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	ai = s<<12&258048 | a2<<18 | (e<<6&4032 | aY)
k:
	D = ai
h:
	if D < 65536 {
		aj = ah
		ak = -1
		goto l
	}
	if -1 <= af {
		goto w
	}
	aj = 2
	ak = -2
l:
	al = ag + ak
	R = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a3 = af + aj
	if 0 <= a3 {
		h = al
		i = R
		goto c
	}
	if 0 < R {
		af = a3
		ag = al
		aS = R
		goto s
	}
	h = al
	i = R
c:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = bl
	am = h
	E = i
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	if 0 <= a4 {
		goto y
	}
	if 1 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	f = E
	goto b
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = as
	o = a9
	p = u
	goto j
m:
	au = 0
	if F <= au-l1 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 < av-F {
		v = l1
		o = F
		p = at
		goto j
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U
	if U < aw {
		goto C
	}
	ax = U
D:
	f = ax
	goto b
E:
	if l1 == 0 {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = a8
	at = S
	goto m
G:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) <= uint32(j) {
		goto H
	}
	T = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(T <= y)&base.B2i32(uint32(int32(uint32(y)>>1)) <= uint32(j)) == T {
		goto I
	}
	if n < 0 {
		goto J
	}
	if j-y <= n-j {
		u = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a7
	u = n
i:
	as = j - u
	if as != 0 {
		goto A
	}
	f = u
	goto b
K:
	ap = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ap
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	if l1 < aq {
		F = ar
		at = ap
		goto m
	}
	f = -2
	goto b
g:
	ao = 0
	if ao < j {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	f = ao
	goto b
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if an < 0 {
		goto K
	}
	j = l1 + an
	goto g
n:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if S < 0 {
		goto E
	}
	j = l1 + S
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a6
	f = n
	goto b
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	u = T
	goto i
J:
	u = y
	goto i
F:
	f = -2
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	f = au
	goto b
C:
	ax = -2
	goto D
p:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ba != 0 {
		goto L
	}
	V = v
	G = p
M:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V == 0 {
		K = o
		L = G
		goto f
	}
	if b <= o {
		K = o
		L = G
		goto f
	}
	W = V
	H = o
	X = G
N:
	c = H + 1
	q = -1
	w = int32(*(*int8)(unsafe.Add(a, uint32(H+g))))
	if 0 <= w {
		A = c
		goto e
	}
	if b == c {
		A = c
		goto e
	}
	Y = w & 255
	if 4294967264 <= uint32(w) {
		goto O
	}
	if uint32(w) < 4294967234 {
		A = c
		goto e
	}
	J = c
	aa = Y & 31
P:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(J+g))))
	aJ = be ^ -128
	if 63 < uint32(aJ&255) {
		A = J
		goto e
	}
	aK = 1
	ab = J + aK
	if uint32(aa) < 1024 {
		d = ab
		k = aK
		l = q
		goto d
	}
	if 1 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ&255 | aa<<6
	aL = 1
	ad = ab
	r = X + aL
	aN = -1
	aO = aL
R:
	if ad != b {
		goto S
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aP < 0 {
		goto T
	}
	if 0 <= p {
		h = r
		i = b
		goto c
	}
	aQ = aP + aN
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aQ
	a4 = aQ
	am = r
	E = b
	goto x
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	ay = 1
	V = v - ay
	G = p + ay
	goto M
f:
	ad = K
	r = L
	aN = 0
	aO = 0
	goto R
U:
	K = d
	L = ac
	goto f
d:
	ac = X + k
	aM = W + l
	if aM <= 0 {
		K = d
		L = ac
		goto f
	}
	if d < b {
		W = aM
		H = d
		X = ac
		goto N
	}
	goto U
e:
	d = A
	k = 1
	l = q
	goto d
O:
	if uint32(w) <= 4294967279 {
		goto V
	}
	if 4294967284 < uint32(w) {
		A = c
		goto e
	}
	z = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c+g))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aB)>>4))+uint32(_consts[111]))))
	aC = Y - 240
	if int32(uint32(bc)>>(uint(aC)%32))&z == 0 {
		goto W
	}
	I = H + 2
	if b == I {
		goto X
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(I+g))))
	aD = bd ^ -128
	if 63 < uint32(aD&255) {
		goto Y
	}
	aE = aD
	aF = I
	aG = z
	aH = aB&63 | aC<<6
Z:
	aI = aF + 1
	if b == aI {
		goto aa
	}
	J = aI
	aa = aE&255 | aH<<6
	goto P
V:
	Z = 1
	az = Y & 15
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[112]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c+g))))
	if int32(uint32(bb)>>(uint(int32(uint32(aA)>>5))%32))&Z != 0 {
		aE = aA & 63
		aF = c
		aG = Z
		aH = az
		goto Z
	}
	d = c
	k = Z
	l = q
	goto d
W:
	d = c
	k = z
	l = q
	goto d
X:
	d = b
	k = z
	l = q
	goto d
Y:
	d = I
	k = z
	l = q
	goto d
aa:
	d = b
	k = aG
	l = q
	goto d
Q:
	d = ab
	k = 2
	l = -2
	goto d
S:
	h = r
	i = ad
	goto c
T:
	if p < 0 {
		h = r
		i = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO + r
	h = r
	i = b
	goto c
q:
	ae = v
	B = o
	N = p
	goto r
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	bk = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = ag - 1
	i = bk + 4
	goto c
t:
	aj = ah
	ak = -1
	goto l
ab:
	ai = 65533
	goto k
a:
	goto ab
u:
	if uint32(e) <= 223 {
		goto ac
	}
	if uint32(e) <= 239 {
		goto ad
	}
	aW = e & 7
	aX = int32(uint32(C)>>4)&11 + 24328617
ae:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if int32(uint32(bg)>>(uint(aW)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	D = 65533
	goto h
ac:
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	D = C&63 | e<<6 - 12288
	goto h
ad:
	aV = 5
	aW = int32(uint32(C)>>(uint(aV)%32)) & aV
	aX = e&15 + 9209741
	goto ae
v:
	if uint32(s) <= 239 {
		goto af
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4))+uint32(_consts[110]))))
	if int32(uint32(bi)>>(uint(s&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	D = 65533
	goto h
af:
	aZ = s & 15
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[112]))))
	if int32(uint32(bh)>>(uint(int32(uint32(e)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	ai = e<<6&4032 | aZ<<12 | aY
	goto k
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = am
	f = am
	goto b
z:
	f = -2
	goto b
}
func Fn27848(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.M
	var N, O, P, Q, p, q, R, j, r, S, h, T, U, s, f, t int32
	var k, V, W int32
	var b, X, c, Y, u, v, Z, aa, ab, ac, ad, l, n, ae, w, af int64
	var ag, ah, x, aK, y, ai int64
	var z, aj, A, ak, B, al, am, aL, aM, an, ao, ap, C, aq, ar, as float64
	var at, aN, aO, au, av, d, D, E, aw, aP, aQ, F, aR, aS, aT, aU float64
	var aV, aW, ax, G, H, I, ay, aX, aY, aZ, az, aA, aB, a0, a1, i float64
	var J, a2, a3, a4, a5, a6, K, aC, L, aD, g, o, aE, aF, aG, aH float64
	var aI, aJ, e float64
	N = 0
	b = base.I64_reinterpret_f64(l1)
	X = 52
	O = 2047
	P = base.I32_wrap_i64(int64(uint64(b)>>(uint(X)%64))) & O
	Q = P - 1086
	c = base.I64_reinterpret_f64(l0)
	p = base.I32_wrap_i64(int64(uint64(c) >> (uint(X) % 64)))
	if base.B2i32(4294967167 < uint32(Q))&base.B2i32(4294965250 <= uint32(p-O)) != 0 {
		n = c
		f = N
		goto d
	}
	Y = 1
	u = b << (uint(Y) % 64)
	if 18437736874454810623 <= uint64(u-Y) {
		goto f
	}
	Z = 1
	if 18437736874454810623 <= uint64(c<<(uint(Z)%64)-Z) {
		goto g
	}
	if c < 0 {
		goto h
	}
	l = c
	U = p
	s = N
i:
	if uint32(Q) <= 4294967167 {
		goto j
	}
	if U != 0 {
		n = l
		f = s
		goto d
	}
	n = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15)))&9223372036854775807 - 234187180623265792
	f = s
d:
	ae = -134217728
	an = base.F64_reinterpret_i64(b & ae)
	w = n - 4604531861337669632
	af = n - w&-4503599627370496
	ao = base.F64_reinterpret_i64((af + 2147483648) & -4294967296)
	t = base.I32_wrap_i64(int64(uint64(w)>>45)) & 127 << 5
	ap = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[113])))
	C = base.F64_add(base.F64_mul(ao, ap), float64(-1))
	aq = *(*float64)(unsafe.Add(a, _consts[114]))
	ar = base.F64_mul(C, aq)
	as = base.F64_mul(C, ar)
	ag = 52
	at = base.F64_convert_i64_s(w >> (uint(ag) % 64))
	aN = *(*float64)(unsafe.Add(a, _consts[115]))
	aO = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	au = base.F64_add(base.F64_mul(at, aN), aO)
	av = base.F64_mul(ap, base.F64_sub(base.F64_reinterpret_i64(af), ao))
	d = base.F64_add(C, av)
	D = base.F64_add(au, d)
	E = base.F64_add(as, D)
	aw = base.F64_mul(aq, d)
	aP = *(*float64)(unsafe.Add(a, _consts[117]))
	aQ = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[118])))
	F = base.F64_mul(d, aw)
	aR = *(*float64)(unsafe.Add(a, _consts[119]))
	aS = *(*float64)(unsafe.Add(a, _consts[120]))
	aT = *(*float64)(unsafe.Add(a, _consts[121]))
	aU = *(*float64)(unsafe.Add(a, _consts[122]))
	aV = *(*float64)(unsafe.Add(a, _consts[123]))
	aW = *(*float64)(unsafe.Add(a, _consts[124]))
	ax = base.F64_add(base.F64_add(base.F64_add(as, base.F64_sub(D, E)), base.F64_add(base.F64_mul(av, base.F64_add(ar, aw)), base.F64_add(base.F64_add(base.F64_mul(at, aP), aQ), base.F64_add(d, base.F64_sub(au, D))))), base.F64_mul(base.F64_mul(d, F), base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(d, aR), aS)), base.F64_add(base.F64_mul(d, aT), aU))), base.F64_add(base.F64_mul(d, aV), aW))))
	G = base.F64_add(E, ax)
	H = base.F64_reinterpret_i64(base.I64_reinterpret_f64(G) & ae)
	I = base.F64_mul(an, H)
	ah = base.I64_reinterpret_f64(I)
	k = base.I32_wrap_i64(int64(uint64(ah)>>(uint(ag)%64))) & 2047
	if uint32(k-969) < 63 {
		V = k
		goto e
	}
	if uint32(k) <= 968 {
		goto k
	}
	if uint32(k) < 1033 {
		V = 0
		goto e
	}
	if ah < 0 {
		goto l
	}
	aY = Fn27833(m, f, float64(3.105036184601418e+231))
	a = m.M
	return aY
a:
	return e
f:
	z = float64(1)
	if c == 4607182418800017408 {
		e = z
		goto a
	}
	if u == 0 {
		e = z
		goto a
	}
	v = c << 1
	if base.B2i32(uint64(u) < 18437736874454810625)&base.B2i32(uint64(v) <= 18437736874454810624) == 0 {
		goto m
	}
	if v == 9214364837600034816 {
		e = z
		goto a
	}
	if base.B2i32(b < 0)^base.B2i32(uint64(v) < 9214364837600034816) != 0 {
		goto n
	}
	aj = base.F64_mul(l1, l1)
o:
	return aj
m:
	return base.F64_add(l0, l1)
n:
	aj = float64(0)
	goto o
g:
	A = base.F64_mul(l0, l0)
	if c < 0 {
		goto p
	}
	B = A
q:
	if 0 <= b {
		e = B
		goto a
	}
	return base.F64_div(float64(1), B)
p:
	q = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if uint32(q) < 1023 {
		j = 0
		goto b
	}
	if 1075 < uint32(q) {
		j = 2
		goto b
	}
	aa = 1
	ab = aa << (uint(base.I64_extend_i32_u(1075-q)) % 64)
	if (ab-aa)&b != 0 {
		j = 0
		goto b
	}
	if b&ab == 0 {
		goto r
	}
	R = 1
s:
	j = R
b:
	if j == 1 {
		goto t
	}
	ak = A
u:
	B = ak
	goto q
r:
	R = 2
	goto s
t:
	ak = base.F64_neg(A)
	goto u
h:
	r = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if uint32(r) < 1023 {
		h = 0
		goto c
	}
	if 1075 < uint32(r) {
		h = 2
		goto c
	}
	ac = 1
	ad = ac << (uint(base.I64_extend_i32_u(1075-r)) % 64)
	if (ad-ac)&b != 0 {
		h = 0
		goto c
	}
	if b&ad == 0 {
		goto v
	}
	S = 1
w:
	h = S
c:
	if h == 0 {
		goto x
	}
	if h == 1 {
		goto y
	}
	T = 0
z:
	l = base.I64_reinterpret_f64(l0) & 9223372036854775807
	U = p & 2047
	s = T
	goto i
v:
	S = 2
	goto w
x:
	al = base.F64_sub(l0, l0)
	return base.F64_div(al, al)
y:
	T = 262144
	goto z
j:
	am = float64(1)
	if l == 4607182418800017408 {
		e = am
		goto a
	}
	if uint32(P) < 958 {
		e = am
		goto a
	}
	if base.B2i32(b < 0) == base.B2i32(4607182418800017408 < uint64(l)) {
		aM = Fn27833(m, 0, float64(1.2882297539194267e-231))
		a = m.M
		return aM
	}
	aL = Fn27833(m, 0, float64(3.105036184601418e+231))
	a = m.M
	return aL
e:
	aZ = *(*float64)(unsafe.Add(a, _consts[125]))
	az = *(*float64)(unsafe.Add(a, _consts[126]))
	aA = base.F64_add(base.F64_mul(I, aZ), az)
	aB = base.F64_sub(aA, az)
	a0 = *(*float64)(unsafe.Add(a, _consts[127]))
	a1 = *(*float64)(unsafe.Add(a, _consts[128]))
	i = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, an), H), base.F64_mul(l1, base.F64_add(base.F64_add(ax, base.F64_sub(E, G)), base.F64_sub(G, H)))), base.F64_add(base.F64_mul(aB, a0), base.F64_add(base.F64_mul(aB, a1), I)))
	J = base.F64_mul(i, i)
	a2 = *(*float64)(unsafe.Add(a, _consts[129]))
	a3 = *(*float64)(unsafe.Add(a, _consts[130]))
	a4 = *(*float64)(unsafe.Add(a, _consts[131]))
	a5 = *(*float64)(unsafe.Add(a, _consts[132]))
	x = base.I64_reinterpret_f64(aA)
	W = base.I32_wrap_i64(x) << 4 & 2032
	a6 = *(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[133])))
	K = base.F64_add(base.F64_mul(base.F64_mul(J, J), base.F64_add(base.F64_mul(i, a2), a3)), base.F64_add(base.F64_mul(J, base.F64_add(base.F64_mul(i, a4), a5)), base.F64_add(a6, i)))
	aK = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[134])))
	y = aK + (x+base.I64_extend_i32_u(f))<<45
	if V == 0 {
		goto A
	}
	aJ = base.F64_reinterpret_i64(y)
	e = base.F64_add(base.F64_mul(aJ, K), aJ)
	goto a
k:
	if f != 0 {
		goto B
	}
	ay = float64(1)
C:
	return ay
B:
	ay = float64(-1)
	goto C
l:
	aX = Fn27833(m, f, float64(1.2882297539194267e-231))
	a = m.M
	return aX
A:
	if x&2147483648 == 0 {
		goto D
	}
	ai = y + 4602678819172646912
	L = base.F64_reinterpret_i64(ai)
	aD = base.F64_mul(L, K)
	g = base.F64_add(aD, L)
	if base.F64_lt(base.F64_abs(g), float64(1)) != 0 {
		goto E
	}
	aH = g
F:
	aI = base.F64_mul(aH, float64(2.2250738585072014e-308))
G:
	return aI
D:
	aC = base.F64_reinterpret_i64(y - 4544132024016830464)
	aI = base.F64_mul(base.F64_add(base.F64_mul(aC, K), aC), float64(5.486124068793689e+303))
	goto G
E:
	if base.F64_lt(g, float64(0)) != 0 {
		goto H
	}
	o = float64(1)
I:
	aE = base.F64_add(g, o)
	aF = base.F64_sub(base.F64_add(aE, base.F64_add(base.F64_add(aD, base.F64_sub(L, g)), base.F64_add(g, base.F64_sub(o, aE)))), o)
	if base.F64_eq(aF, float64(0)) != 0 {
		goto J
	}
	aG = aF
K:
	aH = aG
	goto F
H:
	o = float64(-1)
	goto I
J:
	aG = base.F64_reinterpret_i64(ai & int64(-9223372036854775807-1))
	goto K
}
