//go:build !arm64 && !amd64

package p84

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p83"
	"unsafe"
)

func Fn993(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, bM, bN, h, bO, bP, i, bQ, an, I, bR, ao, t, J, bS, ap int32
	var bT, bU, aq, u, ar, bV, k, l, as, bW, K, at, au, bX, av, bY int32
	var aw, ax, ay, v, az, w, aA, aB, aC, aD, aE, aF, e, f, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, d, bZ, x, b0, b1, b2, b, b3, b4 int32
	var n, aP, y, z, A, B, b5, b6, aQ, L, aR, b7, aS, N, c, b8 int32
	var O, b9, C, aT, aU, ca, cb, cc, D, aV, cd, ce, g, cf, cg, P int32
	var ch, E, Q, ci, cj, ck, R, cl, cm, cn, aW, co, cp, cq, S, T int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, U, cP, cQ, cR, cS, cT, F, cU int32
	var cV, o, cW, cX, cY, cZ, c0, c1, c2, c3, c4, aX, c5, c6, aY, c7 int32
	var c8, aZ, c9, da, a0, a1, db, a2, dc, dd, de, df, dg, dh, di, a3 int32
	var dj, dk, dl, dm, dn, do, dp, a4, a5, a6, dq, a7, a8, a9, dr, ds int32
	var V, ba, bb, dt, W, X, bc, du, bd, Y, Z, dv, dw, dx, be, dy int32
	var bf, bg, bh, dz, bi, bj, bk, dA, dB, aa, bl, bm, dC, ab, ac, bn int32
	var dD, bo, ad, ae, dE, dF, dG, dH, bp, dI, bq, br, bs, dJ, bt, bu int32
	var bv, dK, dL, af, bw, bx, dM, ag, ah, by, dN, bz, ai, aj, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, s, dX, bA, ak, al, bB, dY, dZ, bC int32
	var d0, bD, bE, d1, d2, d3, d4, d5, d6, d7, d8, d9, p, bF, am, G int32
	var ea, eb, ec, ed, ee, ef, eg, eh, bG, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, eu, bH, q, H, r, bI, bJ int64
	var bK, ev, ew, bL int64
	_, _, _, _, _ = dF, dP, dS, dX, ei
	j = 0
	bM = m.G0
	m.G0 = bM - 32
	bN = m.G0
	if bN < j {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = Fn9490(m, (bO-int32(uint32(bP^-1)>>30)&1)<<4+552)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	an = 504
	base.MemoryFill(m, i, int32(0), an)
	I = i + an
	Fn11602(m, I, h)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = ao
	t = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if t == ao {
		goto e
	}
	J = i + 536
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	if bS&2 == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+176))
	if ap == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+ap)))
	aq = bU
p:
	u = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = u + t<<4
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bV != 1 {
		goto q
	}
	ay = t & 3
	if ay != 0 {
		goto r
	}
	aE = J
	aF = u
s:
	if uint32((t-1)&268435455) < 3 {
		goto e
	}
	e = aE
	f = aF
t:
	en = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = eo
	aG = 24
	ep = *(*int64)(unsafe.Add(a, uint32(f+aG)))
	*(*int64)(unsafe.Add(a, uint32(e+aG))) = ep
	aH = 16
	eq = *(*int64)(unsafe.Add(a, uint32(f+aH)))
	*(*int64)(unsafe.Add(a, uint32(e+aH))) = eq
	aI = 40
	er = *(*int64)(unsafe.Add(a, uint32(f+aI)))
	*(*int64)(unsafe.Add(a, uint32(e+aI))) = er
	aJ = 32
	es = *(*int64)(unsafe.Add(a, uint32(f+aJ)))
	*(*int64)(unsafe.Add(a, uint32(e+aJ))) = es
	aK = 48
	et = *(*int64)(unsafe.Add(a, uint32(f+aK)))
	*(*int64)(unsafe.Add(a, uint32(e+aK))) = et
	aL = 56
	eu = *(*int64)(unsafe.Add(a, uint32(f+aL)))
	*(*int64)(unsafe.Add(a, uint32(e+aL))) = eu
	aM = -64
	aN = f - aM
	if aN != ar {
		e = e - aM
		f = aN
		goto t
	}
e:
	aO = l0 - 504
	d = *(*int32)(unsafe.Add(a, uint32(aO)))
	bZ = m.G0
	x = bZ - 16
	m.G0 = x
	b0 = Fn21399(m, x+8, d, 1, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if d == 0 {
		p = j
		goto c
	}
	if b0 == 0 {
		p = j
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[2]))
	b = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, 1, 2296)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b == 0 {
		p = j
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+736))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = b4
	n = b + 96
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 14640
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 14624
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 14623
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 23
	y = b + 1560
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 102400
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	z = b + 1920
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	A = b + 1932
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	B = b + 2028
	Fn22166(m, B, 131072)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+20)))
	b6 = b5 & 254
	*(*uint8)(unsafe.Add(a, uint32(B)+20)) = uint8(b6)
	bH = -1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bH
	aQ = -1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	L = b + 1956
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aR
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	Fn21546(m, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aS = 280
	base.MemoryCopy(m, b+aS, d+aS, int32(760))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = N
	c = b + 780
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = N
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = q
	b8 = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+62)) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 832
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b + 824
	*(*int32)(unsafe.Add(a, uint32(c))) = b + 792
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+868)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+860)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+852)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+844)) = H
	O = d + 780
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	C = j
	aT = -1
	aU = b9
u:
	ca = *(*int32)(unsafe.Add(a, uint32(C+aU)))
	cb = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[cb].(func(*base.Module, int32))(m, ca)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(D+C))) = 0
	aV = aT + 1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[4]))))
	if uint32(aV) < uint32(ce) {
		C = C + 4
		aT = aV
		aU = D
		goto u
	}
	g = b + 792
	if g != D {
		goto v
	}
w:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = P
	r = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	ch = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+62)) = uint8(ch)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 832
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b + 824
	E = P
	Q = P
x:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(O)+62)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[4]))))
	if uint32(cj) < uint32(E) {
		T = 0
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(O)))
	R = *(*int32)(unsafe.Add(a, uint32(ck+Q)))
	if R != 0 {
		goto y
	}
	S = 0
z:
	if S == 0 {
		E = E + 1
		Q = Q + 4
		goto x
	}
	T = S
g:
	if T != 0 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+844))
	cs = Fn21925(m, b+844, cr)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+848))
	cv = Fn21925(m, b+848, cu)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+852))
	cy = Fn21925(m, b+852, cx)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+856))
	cB = Fn21925(m, b+856, cA)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+860))
	cE = Fn21925(m, b+860, cD)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+864))
	cH = Fn21925(m, b+864, cG)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH != 0 {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+868))
	cK = Fn21925(m, b+868, cJ)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK != 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+872))
	cN = Fn21925(m, b+872, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+316))
	if U != 0 {
		goto A
	}
B:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+496))
	if cU != 0 {
		goto C
	}
D:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+500))
	if c1 != 0 {
		goto E
	}
F:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1524)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1524)))
	aX = c3&-2 | c4&1
	*(*uint8)(unsafe.Add(a, uint32(b)+1524)) = uint8(aX)
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1524)))
	c6 = aX&239 | c5&16
	*(*uint8)(unsafe.Add(a, uint32(b)+1524)) = uint8(c6)
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2020)) = aY
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+1040))
	if c7 == aY {
		goto h
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2077)))
	if c8&16 == 0 {
		goto h
	}
	aZ = Fn21486(m)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = aZ
	if aZ == 0 {
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+2076))
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = da | 4096
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+2020))
	if a0 != 0 {
		goto G
	}
H:
	a2 = d + 1920
	dc = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if dc != 0 {
		goto I
	}
J:
	a3 = d + 1932
	dj = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if dj != 0 {
		goto K
	}
L:
	a4 = 44
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[4]))))
	a8 = a7 & a4
	a9 = *(*int32)(unsafe.Add(a, uint32(a6+a8<<2)))
	if a9 == a5 {
		goto M
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = a8
	ba = a9
	bb = a5
N:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(V+dr))))
	if dt == a4 {
		Y = ba
		goto i
	}
	W = 0
	X = (V + 1) & a7
	bc = *(*int32)(unsafe.Add(a, uint32(a6+X<<2)))
	if bc == W {
		Y = W
		goto i
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(X+ds))))
	bd = bb + 1
	if uint32(bd&255) <= uint32(du) {
		V = X
		ba = bc
		bb = bd
		goto N
	}
	Y = W
i:
	Z = Y
O:
	if Z != 0 {
		goto P
	}
Q:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+1048))
	if dx == 0 {
		goto j
	}
	be = Fn21532(m)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = be
	if be == 0 {
		goto b
	}
	bf = 55
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[4]))))
	bj = bi & bf
	bk = *(*int32)(unsafe.Add(a, uint32(bh+bj<<2)))
	if bk == bg {
		goto R
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = bj
	bl = bk
	bm = bg
S:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aa+dA))))
	if dC == bf {
		ad = bl
		goto k
	}
	ab = 0
	ac = (aa + 1) & bi
	bn = *(*int32)(unsafe.Add(a, uint32(bh+ac<<2)))
	if bn == ab {
		ad = ab
		goto k
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ac+dB))))
	bo = bm + 1
	if uint32(bo&255) <= uint32(dD) {
		aa = ac
		bl = bn
		bm = bo
		goto S
	}
	ad = ab
k:
	ae = ad
T:
	if ae == 0 {
		goto j
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	dF = Fn21533(m, dE, ae)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
j:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+1044))
	if dH != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1059136595
	p = b
c:
	bF = x + 8
	am = int32(*(*uint16)(unsafe.Add(a, uint32(bF)+4)))
	if am == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(bF)))
	if G == 0 {
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(G)))
	if ea != -1059136595 {
		goto d
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(G)+24)))
	if uint32(eb) < uint32(am) {
		goto d
	}
	ec = am - 1
	*(*uint16)(unsafe.Add(a, uint32(G)+24)) = uint16(ec)
d:
	m.G0 = x + 16
	if p != 0 {
		goto W
	}
l:
	bG = 0
	ei = Fn9987(m, bG, 8835850, bG)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
m:
	ek = m.G0
	m.G0 = ek + 32
	return I
o:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	aq = h + 32
	goto p
q:
	k = J
	l = u
X:
	as = 4
	bW = *(*int32)(unsafe.Add(a, uint32(l+as)))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	at = 8
	au = *(*int32)(unsafe.Add(a, uint32(l+at)))
	*(*int32)(unsafe.Add(a, uint32(k+at))) = au
	*(*int32)(unsafe.Add(a, uint32(k+as))) = bW
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if au&65280 != 0 {
		goto Y
	}
Z:
	av = 12
	bY = *(*int32)(unsafe.Add(a, uint32(l+av)))
	*(*int32)(unsafe.Add(a, uint32(k+av))) = bY
	aw = 16
	ax = l + aw
	if ax != ar {
		k = k + aw
		l = ax
		goto X
	}
	goto e
Y:
	bX = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bX + 1
	goto Z
r:
	v = J
	az = ay
	w = u
aa:
	el = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(v))) = em
	aA = 16
	aB = v + aA
	aC = w + aA
	aD = az - 1
	if aD != 0 {
		v = aB
		az = aD
		w = aC
		goto aa
	}
	aE = aB
	aF = aC
	goto s
b:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+1040))
	d2 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[d2].(func(*base.Module, int32))(m, d1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	Fn21972(m, y)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn21534(m, b+1048)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	Fn21559(m, b+1044)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	Fn21996(m, b)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[d8].(func(*base.Module, int32))(m, b)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	p = j
	goto c
v:
	cf = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[cf].(func(*base.Module, int32))(m, D)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto w
y:
	cl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl+E))))
	cn = Fn28022(m, R)
	a = m.M
	aW = Fn22180(m, R, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aW == 0 {
		T = 27
		goto g
	}
	cp = Fn21981(m, c, cm, aW)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	S = cp
	goto z
A:
	bI = *(*int64)(unsafe.Add(a, uint32(d)+328))
	if bI == -1 {
		goto ab
	}
	cS = Fn22179(m, U, base.I32_wrap_i64(bI))
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	F = cS
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = F
	if F == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = F
	goto B
ab:
	cP = *(*int32)(unsafe.Add(a, _consts[5]))
	cQ = m.T0[cP].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	F = cQ
	goto ac
C:
	cV = *(*int32)(unsafe.Add(a, _consts[6]))
	o = m.T0[cV].(func(*base.Module, int32) int32)(m, 368)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = o
	if o == 0 {
		goto b
	}
	base.MemoryFill(m, o, int32(0), int32(368))
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(o)+72)) = bJ
	*(*int32)(unsafe.Add(a, uint32(o)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+80)) = bJ
	cX = *(*int32)(unsafe.Add(a, uint32(b)+496))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+496))
	cZ = Fn21642(m, b, cX, cY)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ != 0 {
		goto b
	}
	goto D
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+1944)) = c2
	goto F
G:
	a1 = Fn21935(m, a0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2020)) = a1
	if a1 == 0 {
		goto b
	}
	goto H
I:
	dd = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	de = *(*int32)(unsafe.Add(a, _consts[5]))
	df = m.T0[de].(func(*base.Module, int32) int32)(m, dd)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn21530(m, z, df, 14641)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if di == 0 {
		goto b
	}
	goto J
K:
	dk = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	dl = *(*int32)(unsafe.Add(a, _consts[5]))
	dm = m.T0[dl].(func(*base.Module, int32) int32)(m, dk)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	Fn21530(m, A, dm, 14641)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if dp == 0 {
		goto b
	}
	goto L
M:
	Z = 0
	goto O
P:
	dv = Fn22113(m, b, Z)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv != 0 {
		goto b
	}
	goto Q
R:
	ae = 0
	goto T
U:
	bp = Fn21558(m)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = bp
	if bp == 0 {
		goto b
	}
	bq = 56
	br = 0
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[4]))))
	bu = bt & bq
	bv = *(*int32)(unsafe.Add(a, uint32(bs+bu<<2)))
	if bv == br {
		goto ad
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = bu
	bw = bv
	bx = br
ae:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(af+dK))))
	if dM == bq {
		ai = bw
		goto n
	}
	ag = 0
	ah = (af + 1) & bt
	by = *(*int32)(unsafe.Add(a, uint32(bs+ah<<2)))
	if by == ag {
		ai = ag
		goto n
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ah+dL))))
	bz = bx + 1
	if uint32(bz&255) <= uint32(dN) {
		af = ah
		bw = by
		bx = bz
		goto ae
	}
	ai = ag
n:
	aj = ai
af:
	if aj != 0 {
		goto ag
	}
ah:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+1044))
	dS = Fn21564(m, b, dR)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+1044))
	dV = *(*int32)(unsafe.Add(a, uint32(d)+1044))
	dW = m.G0
	s = dW - 16
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	bK = 1000000000
	dX = Fn27780(m, 0, bK, s+8)
	a = m.M
	ev = *(*int64)(unsafe.Add(a, uint32(s)+8))
	ew = base.I64_div_u_s(ev, bK)
	m.G0 = s + 16
	bA = *(*int32)(unsafe.Add(a, uint32(dV)))
	if bA != 0 {
		goto ai
	}
aj:
	bE = 0
ak:
	if bE != 0 {
		goto b
	}
	goto V
ad:
	aj = 0
	goto af
ag:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+1044))
	dP = Fn21562(m, dO, aj)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto ah
ai:
	ak = bA
al:
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bL = *(*int64)(unsafe.Add(a, uint32(al)+16))
	if ew < bL {
		goto am
	}
an:
	bD = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if bD != 0 {
		ak = bD
		goto al
	}
	goto aj
am:
	bB = al + 25
	dY = Fn28022(m, bB)
	a = m.M
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(al)+24)))
	bC = Fn21560(m, dU, bB, dY, dZ&1, bL)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if bC != 0 {
		bE = bC
		goto ak
	}
	goto an
W:
	Fn998(m, i)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	Fn999(m, i, aO)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l0-32))))
	if ef == 0 {
		goto m
	}
	eg = Fn1000(m, i, l0-40)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg != -1 {
		goto m
	}
	goto l
	goto l
}
func Fn1803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, z, b, A, B, C, i, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, j, aw, k, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, l, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, n, d, bB, o, p, q, bC int32
	var r, bD, c, bE, g, s, bF, bG, bH, e, bI, h, t, bJ, u, bK int32
	var bL, bM, v, bN, bO, bP, bQ, bR, bS, bT, w, x, bU, bV, bW, bX int32
	var y, bY, bZ int32
	var b0, b1, b2, b3 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = B, D, F, H, J, L, O, Q, S, U, W, Y, aa, ac, ae, ag
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ai, ak, am, ao, aq, as, au, ay, aA, aC, aE, aG, aI, aK, aM, aO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aS, aU, aW, aY, a0, a2, a4, a6, a8, ba, bc, be, bg, bi, bk
	_, _, _, _, _, _ = bm, bo, bq, bs, bu, bw
	f = 0
	z = m.G0
	b = z - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[7])) = 516
	*(*int32)(unsafe.Add(a, _consts[8])) = f
	*(*int32)(unsafe.Add(a, _consts[9])) = f
	*(*int32)(unsafe.Add(a, _consts[10])) = f
	*(*int32)(unsafe.Add(a, _consts[11])) = f
	*(*int32)(unsafe.Add(a, _consts[12])) = f
	Fn11412(m, 20737840, l1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9955(m, 9020443, 10, 0, 1, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = 1
	D = Fn9955(m, 9029695, 9, i, i, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9955(m, 9115001, 12, 2, 1, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9955(m, 9018343, 9, 4, 1, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9955(m, 9059158, 12, 5, 1, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9955(m, 9110218, 16, 0, 1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9955(m, 9063516, 21, 33554432, 1, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9955(m, 9013464, 20, 16777216, 1, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn9955(m, 9013485, 18, 67108864, 1, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9955(m, 9108095, 22, 134217728, 1, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9955(m, 9108071, 23, 268435456, 1, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9955(m, 9024281, 19, 257, 1, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn9955(m, 9076764, 23, 258, 1, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9955(m, 9081067, 20, 258, 1, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9955(m, 9030950, 21, 259, 1, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9955(m, 9064636, 22, 272, 1, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9955(m, 9074756, 22, 277, 1, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9955(m, 9080336, 19, 273, 1, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn9955(m, 9083799, 21, 274, 1, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn9955(m, 9066149, 18, 275, 1, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn9955(m, 9129919, 19, 276, 1, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn9955(m, 9026958, 14, 516, 1, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn9955(m, 9017836, 17, 516, 1, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	j = Fn9955(m, 9097044, 22, 513, 5, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = Fn9955(m, 9124833, 24, 513, 5, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn9955(m, 9125723, 23, 514, 1, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn9955(m, 9042264, 29, 515, 1, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn9955(m, 9042229, 34, 522, 1, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn9955(m, 9083777, 21, 517, 1, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn9955(m, 9080293, 19, 518, 1, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn9955(m, 9024244, 26, 519, 1, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn9955(m, 9030921, 28, 520, 1, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn9955(m, 9051624, 27, 523, 1, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn9955(m, 9088211, 15, 1024, 1, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	l = 1
	aQ = Fn9955(m, 9084750, 23, l, l, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn9955(m, 9014923, 21, 2, 1, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn9955(m, 9016980, 21, 4, 1, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn9955(m, 9092915, 22, 8, 1, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn9955(m, 9087809, 26, 512, 1, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn9955(m, 9017002, 22, 16, 1, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn9955(m, 9092956, 23, 32, 1, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn9955(m, 9065906, 22, 64, 1, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn9955(m, 9050717, 28, 128, 1, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn9955(m, 9082136, 29, 256, 1, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn9955(m, 9071809, 26, 4096, 1, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn9955(m, 9121082, 26, 8192, 1, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn9955(m, 9128793, 28, 16384, 1, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn9955(m, 9124590, 25, 262144, 1, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn9955(m, 9124508, 26, 524288, 1, l1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn9955(m, 9179078, 16, 1048576, 1, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn9955(m, 9168039, 16, 2097152, 1, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn9955(m, 9115587, 24, 4194304, 1, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn9955(m, 9115547, 25, 8388608, 1, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn9955(m, 9115612, 24, 536870912, 1, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn9955(m, 9112582, 20, 1048576, 1, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn9955(m, 9117380, 25, 1048576, 1, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[13]))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+336))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = 0
	d = Fn9728(m, j+24, bz, 2, base.B2i32(bA&-256 != 2147483392), n, n)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = p
	q = 6
	bC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bC&64 != 0 {
		goto c
	}
	r = 262
d:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = r
	bD = *(*int32)(unsafe.Add(a, uint32(o)+340))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bD
	c = Fn9441(m, 48)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 128849018880
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+46)) = uint8(g)
	b0 = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(c)+38)) = b3
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 262
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(s)+336))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e = Fn9728(m, k+24, bG, 2, base.B2i32(bH&-256 != 2147483392), g, g)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, uint32(h)+360))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = t
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bJ&64 != 0 {
		goto e
	}
	u = 262
f:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = u
	bK = *(*int32)(unsafe.Add(a, uint32(h)+340))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bK
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = c
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bL&64 != 0 {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
	v = 262
h:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = v
	bN = *(*int32)(unsafe.Add(a, uint32(h)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = bN
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if bO == 1 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, _consts[19])) = 1163
	*(*int32)(unsafe.Add(a, _consts[20])) = 1162
j:
	bQ = *(*int32)(unsafe.Add(a, _consts[21]))
	base.MemoryFill(m, b+4, int32(0), int32(332))
	bR = *(*int32)(unsafe.Add(a, _consts[22]))
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, 8647864, 22, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bS
	x = Fn9623(m, b+4, bQ, w)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = x
	base.MemoryFill(m, b+4, int32(0), int32(332))
	bV = *(*int32)(unsafe.Add(a, _consts[22]))
	bW = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, 8648698, 28, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	bY = Fn9623(m, b+4, x, y)
	a = m.M
	bZ = m.ExcPending
	if bZ == 0 {
		*(*int32)(unsafe.Add(a, _consts[24])) = bY
		m.G0 = b + 336
		return 0
	}
a:
	return 0
c:
	r = q
	goto d
e:
	u = 6
	goto f
g:
	v = q
	goto h
i:
	bP = *(*int32)(unsafe.Add(a, _consts[25]))
	if bP != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn1835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, by, c, U, V, i, B, aw, bz, ax, ay, W, j, az, bA, aA int32
	var aB, aC, X, bB, bC, bD, aD, aE, bE, C, aF, aG, bF, aH, aI, aJ int32
	var bG, Y, Z, aa, aK, aL, bH, bI, bJ, aM, bK, ab, aN, aO, aP, aQ int32
	var bL, ac, aR, bM, ad, bN, bO, bP, bQ, k, aS, bR, D, aT, aU, bS int32
	var aV, aW, aX, bT, l, bU, n, bV, ae, af, ag, aY, aZ, bW, bX, bY int32
	var a0, bZ, ah, a1, a2, a3, a4, b0, ai, a5, b1, aj, b2, b3, b4, b5 int32
	var a6, ak, b6, E, b7, b8, o, p, F, q, d, b9, a7, al, am, e int32
	var G, r, an, a8, s, a9, ba, bb, H, bc, h, f, t, I, u, bd int32
	var ca, be, bf, ao, J, K, ap, bg, bh, aq, bi, ar, cb, g, v, L int32
	var bj, bk, N, bl, bm, w, O, P, Q, bn, bo, bp, as, R, x, cc int32
	var cd, bq, at, ce, cf, br, cg, bs, ch, ci, cj, ck, cl, bt, cm, bu int32
	var bv, bw, cn, co, cp, au, cq, cr, cs, b int32
	var S, ct, cu, y, cv, cw, z, A, T, cx, bx float64
	av = 0
	S = float64(0)
	by = m.G0
	c = by - 48
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if V != 0 {
		goto u
	}
v:
	X = 0
	bB = *(*int32)(unsafe.Add(a, _consts[26]))
	if bB != 0 {
		b = X
		goto b
	}
	if l1&268435456 != 0 {
		goto w
	}
	Fn11805(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if l1&134217728 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = X
b:
	m.G0 = c + 48
	return b
f:
	if l2 == 0 {
		goto y
	}
	aE = 46
	bE = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = Fn11258(m, bE, 8718945, 7)
	a = m.M
	if C == 0 {
		k = aE
		goto g
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aF == 10 {
		goto z
	}
	aH = C
	aI = aF
A:
	if aI&255 != 6 {
		k = aE
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	bG = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if bG != 1 {
		goto B
	}
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(aJ)+16)))
	k = bQ
g:
	aS = 9226465
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = Fn11258(m, bR, 8885287, 8)
	a = m.M
	if D == 0 {
		l = aS
		goto h
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aT == 10 {
		goto C
	}
	aV = D
	aW = aT
D:
	if aW&255 != 6 {
		l = aS
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aV)))
	bT = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if bT == 0 {
		goto E
	}
	l = aX + 16
h:
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = Fn11258(m, bU, 8845284, 9)
	a = m.M
	if n == 0 {
		y = S
		goto i
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bV != 5 {
		goto F
	}
	ct = *(*float64)(unsafe.Add(a, uint32(n)))
	y = ct
i:
	a6 = 0
	ak = base.B2i32(n == a6)
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = Fn11258(m, b6, 8845274, 9)
	a = m.M
	if E == a6 {
		goto G
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if b7 == 5 {
		goto H
	}
	cw = Fn11654(m, E)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	z = y
	A = cw
	o = av
	p = k
	F = l
	q = ak
d:
	d = Fn9490(m, j-B+1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if j == B {
		al = W
		am = d
		goto j
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	switch a7 - 43 {
	case 0, 2:
		goto I
	default:
	}
	al = W
	am = d
j:
	e = az + 16
	G = am
	r = al
	an = 1
J:
	a8 = 0
	if uint32(e) <= uint32(r) {
		goto K
	}
	s = a8
L:
	a9 = G + s
	ba = s + r
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if 9 < uint32((bb-48)&255) {
		goto M
	}
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(bb)
	H = s + 1
	bc = r + H
	if uint32(bc) < uint32(e) {
		s = H
		goto L
	}
	h = G + H
	f = bc
	t = H
k:
	if f == e {
		goto N
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if p == I {
		u = f
		goto l
	}
	if I&255|32 != 101 {
		goto O
	}
	u = f
l:
	if (an|base.B2i32(t == 3))&1 == 0 {
		goto c
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if p != bd {
		g = h
		v = u
		L = bd
		goto m
	}
	ca = 46
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ca)
	be = 1
	bf = h + be
	ao = u + be
	if uint32(ao) < uint32(e) {
		goto P
	}
	bi = bf
	ar = ao
Q:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	g = bi
	v = ar
	L = cb
m:
	if (L|32)&255 != 101 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(L)
	bj = 1
	bk = g + bj
	N = v + bj
	if uint32(e) <= uint32(N) {
		w = N
		O = bk
		goto n
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	switch bl - 43 {
	case 0, 2:
		goto S
	default:
		w = N
		O = bk
	}
n:
	if uint32(e) <= uint32(w) {
		R = w
		x = O
		goto e
	}
	P = w
	Q = O
T:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if 9 < uint32((bn-48)&255) {
		R = P
		x = Q
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bn)
	bo = 1
	bp = Q + bo
	as = P + bo
	if uint32(as) < uint32(e) {
		P = as
		Q = bp
		goto T
	}
	R = as
	x = bp
e:
	if R != e {
		goto c
	}
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(cc)
	cd = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 57 < cd {
		goto c
	}
	bq = x - d
	at = 0
	ce = Fn11638(m, d, bq, c+44, c+32, at, at, at)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	switch ce - 4 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
c:
	Fn9443(m, d)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	au = 0
	cq = *(*int32)(unsafe.Add(a, _consts[26]))
	if cq != 0 {
		b = au
		goto b
	}
	if l1&268435456 != 0 {
		goto W
	}
	Fn11805(m, l0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if l1&134217728 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = au
	goto b
u:
	i = U + 17
	B = 0 - V
Y:
	aw = 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(i-aw))))
	ax = bz - 9
	if aw<<(uint(ax)%32)&8388631 != 0 {
		goto Z
	}
	ay = 0
aa:
	if ay == 0 {
		goto ab
	}
	aB = 1
	aC = B + aB
	if aC != 0 {
		i = i + aB
		B = aC
		goto Y
	}
	goto v
Z:
	ay = base.B2i32(uint32(ax) <= 23)
	goto aa
ab:
	W = i - 1
	j = 0
ac:
	az = j + (U + V)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(az+15))))
	aA = bA - 9
	if 23 < uint32(aA) {
		goto f
	}
	if int32(1)<<(uint(aA)%32)&8388631 == 0 {
		goto f
	}
	j = j - 1
	goto ac
w:
	Fn11805(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
		b = -1
		goto b
	}
a:
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = X
	goto b
y:
	aD = 1
	z = S
	A = S
	o = aD
	p = 46
	F = 9226465
	q = aD
	goto d
z:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	aH = aG + 8
	aI = bF
	goto A
B:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[25]))
	if Z == Y {
		ac = Y
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aK == 1 {
		aQ = aa
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+24)))
	if bH&252 == 204 {
		goto ad
	}
	ab = aa
	aN = aK
ae:
	switch aN - 1 {
	case 0:
		aQ = ab
		goto p
	case 1:
		goto af
	default:
		ac = Y
	}
o:
	aR = ac
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	Fn11882(m, 8750623, c+16)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ad = 0
	bN = *(*int32)(unsafe.Add(a, _consts[26]))
	if bN != 0 {
		b = ad
		goto b
	}
	if l1&268435456 != 0 {
		goto ah
	}
	Fn11805(m, l0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if l1&134217728 != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = ad
	goto b
p:
	bL = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	ac = bL + 16
	goto o
af:
	aO = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if aO != 0 {
		goto aj
	}
	aP = 8676233
ak:
	aR = aP
	goto ag
ad:
	bI = *(*int32)(unsafe.Add(a, _consts[27]))
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(bI+bJ<<2)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	ab = aM
	aN = bK
	goto ae
aj:
	aP = aO + 16
	goto ak
ah:
	Fn11805(m, l0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = ad
	goto b
F:
	cu = Fn11654(m, n)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	y = cu
	goto i
E:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[25]))
	if af == ae {
		ai = ae
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aY == 1 {
		a4 = ag
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+24)))
	if bW&252 == 204 {
		goto al
	}
	ah = ag
	a1 = aY
am:
	switch a1 - 1 {
	case 0:
		a4 = ah
		goto r
	case 1:
		goto an
	default:
		ai = ae
	}
q:
	a5 = ai
ao:
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	Fn11882(m, 8391799, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aj = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[26]))
	if b2 != 0 {
		b = aj
		goto b
	}
	if l1&268435456 != 0 {
		goto ap
	}
	Fn11805(m, l0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if l1&134217728 != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = aj
	goto b
C:
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+16)))
	aV = aU + 8
	aW = bS
	goto D
r:
	b0 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	ai = b0 + 16
	goto q
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if a2 != 0 {
		goto ar
	}
	a3 = 8676233
as:
	a5 = a3
	goto ao
al:
	bX = *(*int32)(unsafe.Add(a, _consts[27]))
	bY = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(bX+bY<<2)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	ah = a0
	a1 = bZ
	goto am
ar:
	a3 = a2 + 16
	goto as
ap:
	Fn11805(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto b
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = aj
	goto b
G:
	z = y
	A = S
	o = 1
	p = k
	F = l
	q = ak
	goto d
H:
	cv = *(*float64)(unsafe.Add(a, uint32(E)))
	z = y
	A = cv
	o = av
	p = k
	F = l
	q = ak
	goto d
I:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a7)
	al = i
	am = d + 1
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = bx
	Fn9443(m, d)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	b = 0
	goto b
V:
	T = *(*float64)(unsafe.Add(a, uint32(c)+32))
	if bq < 2 {
		goto t
	}
	if base.F64_ne(T, float64(0)) != 0 {
		goto t
	}
	cl = Fn28017(m, d, 9160112)
	a = m.M
	bt = cl + d
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if cm != 0 {
		goto at
	}
	bu = 0
au:
	if bu != 0 {
		goto c
	}
av:
	bv = 0
	if q|base.B2i32(base.F64_gt(z, T) == bv) == bv {
		goto c
	}
	bw = 0
	if o|base.B2i32(base.F64_lt(A, T) == bw) == bw {
		goto c
	}
	Fn11805(m, l0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	cx = *(*float64)(unsafe.Add(a, uint32(c)+32))
	bx = cx
	goto s
U:
	if q == 0 {
		goto aw
	}
ax:
	if o == 0 {
		goto ay
	}
az:
	Fn11805(m, l0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bx = base.F64_convert_i32_s(ck)
	goto s
K:
	h = G
	f = r
	t = a8
	goto k
M:
	h = a9
	f = ba
	t = s
	goto k
O:
	if l1&8192 == 0 {
		goto c
	}
	br = Fn28014(m, F, I)
	a = m.M
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if cg == I&255 {
		goto aA
	}
	bs = 0
aB:
	if bs == 0 {
		goto c
	}
	if an&1 != 0 {
		goto aC
	}
	if t != 3 {
		goto c
	}
aD:
	G = h
	r = f + 1
	an = 0
	goto J
N:
	u = e
	goto l
P:
	J = bf
	K = ao
aE:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if 9 < uint32((ap-48)&255) {
		g = J
		v = K
		L = ap
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ap)
	bg = 1
	bh = J + bg
	aq = K + bg
	if uint32(aq) < uint32(e) {
		J = bh
		K = aq
		goto aE
	}
	bi = bh
	ar = aq
	goto Q
R:
	R = v
	x = g
	goto e
S:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(bl)
	bm = 2
	w = v + bm
	O = g + bm
	goto n
aA:
	bs = br
	goto aB
aC:
	if 4294967293 <= uint32(t-4) {
		goto aD
	}
	goto c
aw:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if base.F64_gt(z, base.F64_convert_i32_s(ch)) != 0 {
		goto c
	}
	goto ax
ay:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if base.F64_lt(A, base.F64_convert_i32_s(ci)) != 0 {
		goto c
	}
	goto az
t:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(T)<<1) {
		goto c
	}
	goto av
at:
	bu = bt
	goto au
W:
	Fn11805(m, l0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = au
	goto b
}
func Fn2777(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, aY, b, aZ, n, J, a0, u, a1, o, ac, v, K, i, w, a2 int32
	var ad, a3, L, N, ae, af, ag, x, ah, y, ai, a4, a5, aj, a6, ak int32
	var a7, al, a8, a9, ba, bb, bc, bd, am, p, q, O, be, bf, an, bg int32
	var bh, P, bi, Q, bj, bk, bl, bm, ao, bn, R, bo, bp, bq, br, ap int32
	var bs, aq, ar, bt, bu, bv, bw, z, bx, by, as, bz, bA, S, T, U int32
	var at, bB, au, av, bC, bD, aw, ax, bE, V, f, bF, ay, bG, az, bH int32
	var bI, bJ, e, bK, bL, bM, bN, A, bO, aA, aB, bP, bQ, aC, bR, bS int32
	var bT, aD, bU, bV, aE, B, c, aF, aG, aH, aI, bW, W, C, g, bX int32
	var X, bY, h, bZ, aJ, Y, aK, b0, s, d, aL, b1, b2, aM, D, aN int32
	var b3, aO, aP, Z, E, aQ, b4, b5, b6, b7, b8, aR, b9, F, j, ca int32
	var r, cb, aa, cc, G, cd, aS, aT, ce, cf, cg, H, ch, aU, ci, cj int32
	var ck, cl, cm, cn, aV, co, cp, cq, cr, cs, ab, aW, ct, k, I, l int32
	var aX, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	_, _, _ = bD, bP, cf
	t = 0
	aY = m.G0
	b = aY - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = -1
	Fn2376(m, t)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if n != 8 {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 108
	bc = Fn9565(m, bb, 8709946, b+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == -1 {
		goto b
	}
	T = l0 + 16
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U <= -2 {
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au < 0 {
		goto A
	}
	if U == -1 {
		goto l
	}
	if au <= U {
		goto l
	}
	bD = base.B2i32(n == 8)
	if n == 8 {
		goto B
	}
	aw = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if n == 8 {
		goto D
	}
	ax = 3
E:
	Fn9538(m, ax, 9239984, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
c:
	Fn11805(m, b - -64)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
a:
	return
d:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX != 0 {
		goto F
	}
G:
	if I == 0 {
		goto H
	}
	if k != 0 {
		goto I
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	O = l0 - -64
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if be == 6 {
		goto J
	}
	an = Fn9547(m, O, 2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if an != 0 {
		P = an
		goto n
	}
	Fn9530(m, 9, 2, 0, 4, O)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
o:
	p = am
	q = 0
	goto e
y:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(J-5) <= 4294967292 {
		goto K
	}
	o = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac == 8 {
		goto L
	}
	aj = ac
M:
	if aj&255 == 6 {
		goto N
	}
	ak = Fn9547(m, o, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if ak != 0 {
		am = ak
		goto o
	}
	al = *(*int32)(unsafe.Add(a, _consts[28]))
	if al == 0 {
		goto O
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	Fn9530(m, 5, 1, a9+16, 0, o)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
K:
	Fn9529(m, 2, 4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	u = 0
	Fn9530(m, 1, u, u, u, u)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
L:
	v = 0
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	i = *(*int32)(unsafe.Add(a, _consts[28]))
	if i == v {
		p = v
		q = K
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if w == i {
		p = v
		q = K
		goto e
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if a2&1 != 0 {
		goto P
	}
	ag = w
Q:
	x = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = base.B2i32(x == i)
	if x == i {
		y = ah
		goto h
	}
	if x != 0 {
		ag = x
		goto Q
	}
	y = ah
h:
	ai = y
R:
	if ai != 0 {
		goto S
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	aj = a5
	goto M
P:
	ad = *(*int32)(unsafe.Add(a, uint32(w)+272))
	if ad == 0 {
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+288))
	L = a3
	N = ad - 1
U:
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	af = base.B2i32(ae == i)
	if ae == i {
		y = af
		goto h
	}
	if N != 0 {
		L = L + 4
		N = N - 1
		goto U
	}
	y = af
	goto h
T:
	ai = 0
	goto R
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	p = v
	q = a4
	goto e
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	am = a6
	goto o
O:
	Fn9530(m, 9, 1, 0, 34, o)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P + 16
	bi = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bi
	if J == 2 {
		goto f
	}
	Q = l0 + 80
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bj == 4 {
		goto V
	}
	bl = Fn9553(m, Q, b+88, 3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto p
	}
	ao = 0
	Fn9530(m, 9, 3, ao, ao, Q)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
J:
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bf
	goto n
f:
	if p != 0 {
		goto W
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bz + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	T = b - -64
	goto k
p:
	if J != 4 {
		goto f
	}
	R = l0 + 96
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bo == 4 {
		goto X
	}
	bq = Fn9553(m, R, b+84, 4)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto f
	}
	ap = 0
	Fn9530(m, 9, 4, ap, ap, R)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
V:
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	goto p
X:
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	goto f
g:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	k = S
	I = 1
	l = S
	goto d
Y:
	Fn9443(m, z)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto g
W:
	aq = b - -64
	ar = p + 16
	bt = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bu = Fn2773(m, ar, bt, 0, aq)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != -1 {
		T = aq
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, _consts[26]))
	if bw != 0 {
		goto g
	}
	z = Fn2378(m, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 16
	Fn8929(m, 0, 2, 9234884, b+48)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if as&64 != 0 {
		goto g
	}
	if as&128 == 0 {
		goto Y
	}
	Fn28045(m, z)
	a = m.M
	goto g
z:
	if n == 8 {
		goto Z
	}
	at = 4
aa:
	Fn9538(m, at, 9207023, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto c
Z:
	at = 3
	goto aa
A:
	if n == 8 {
		goto ab
	}
	av = 3
ac:
	Fn9538(m, av, 9212670, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto c
ab:
	av = 2
	goto ac
l:
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	f = V - 16
	Fn2376(m, f)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ay = V - 8
	bG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bG == 0 {
		goto ad
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = V - 12
	Fn2368(m, b+104, b+96, bI, bJ, e)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[29])) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bM {
		goto ae
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bO <= A {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	aB = 0
	bP = Fn11852(m, b+92, aB, 9244527, b+16)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aC != 0 {
		goto ah
	}
ai:
	k = aB
	I = 1
	l = f
	goto d
B:
	aw = 3
	goto C
D:
	ax = 2
	goto E
ad:
	az = 0
	Fn11878(m, az, 8585377, az)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
ae:
	Fn2384(m, f, 8928100)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
q:
	aD = 2
	bU = Fn9493(m, A, aD, aD)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	B = aE
	c = bU
	aF = aE
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aG == -1 {
		goto ak
	}
	aH = aG
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	aI = B << 1
	if aI != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	W = *(*int32)(unsafe.Add(a, uint32(ay)))
	C = b + 92
	g = aF + 1
	bX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	X = b + 60
	bY = m.G0
	h = bY - 80
	m.G0 = h
	if e == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bZ {
		goto i
	}
	if W == 0 {
		goto r
	}
	if c == 0 {
		goto r
	}
	if X != 0 {
		goto ao
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
i:
	m.G0 = h + 80
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H != 15 {
		goto ap
	}
	Fn9443(m, c)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aV = 2
	co = Fn9493(m, cn, aV, aV)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2376(m, f)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+96))
	B = cs
	c = co
	aF = cq
	goto aj
af:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aA == -1 {
		goto q
	}
	if aA <= A {
		goto q
	}
	goto ag
ah:
	Fn2382(m, f, 1, aC)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9443(m, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto ai
aq:
	aW = 0
	ct = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*uint16)(unsafe.Add(a, uint32(ab+ct<<1))) = uint16(aW)
	k = ab
	I = aW
	l = f
	goto d
ak:
	aH = B
	goto al
am:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	base.MemoryCopy(m, c, bW, aI)
	goto an
ao:
	if C != 0 {
		goto ar
	}
as:
	Y = 0
at:
	aK = Y + 2
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y))))
	if b0 != 0 {
		Y = aK
		goto at
	}
	s = (aK - 2) >> 1
au:
	d = h + 16
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	if c == aL {
		goto av
	}
	if g < s {
		goto s
	}
	if s < -1 {
		goto s
	}
	if 0 <= g {
		goto aw
	}
s:
	b2 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(b2)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32, int32) int32)(m, W, d, bX, b4)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	aR = h + 12
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if F < 0 {
		goto ax
	}
	j = F >> 5
ay:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if ca <= 0 {
		goto az
	}
	aS = j
aA:
	aT = aS
aB:
	ce = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ce
	if C != 0 {
		goto aC
	}
aD:
	cf = Fn26714(m, d)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto i
ar:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 <= aJ {
		s = aJ
		goto au
	}
	goto as
av:
	b1 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(b1)
	goto t
aw:
	if s == -1 {
		goto aE
	}
	E = s
aF:
	if E <= 1023 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	aQ = 65504
aH:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	goto t
aE:
	if g == 0 {
		Z = c
		goto u
	}
	aM = g << 1
	D = c
	aN = aM
aI:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if b3 == 0 {
		Z = D
		goto u
	}
	aO = 2
	aP = aN - aO
	if aP != 0 {
		D = D + aO
		aN = aP
		goto aI
	}
	Z = c + aM
u:
	E = (Z - c) >> 1
	goto aF
aG:
	aQ = E << 5
	goto aH
ax:
	j = b9
	goto ay
az:
	if g < 0 {
		goto v
	}
	if F&1 != 0 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(aR)))
	if g == 0 {
		goto w
	}
	if r != 0 {
		goto w
	}
v:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	aT = j
	goto aB
w:
	if j <= 0 {
		G = r
		goto j
	}
	if g < j {
		G = r
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F&2 != 0 {
		goto aJ
	}
	aa = cb
aK:
	if aa == r {
		G = r
		goto j
	}
	Fn26969(m, r, aa, j)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(aR)))
	G = cc
j:
	cd = Fn26973(m, G, g, j, e)
	a = m.M
	aS = cd
	goto aA
aJ:
	aa = h + 22
	goto aK
aC:
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	goto aD
x:
	goto aq
ap:
	if H == -124 {
		goto aL
	}
	if H <= 0 {
		ab = c
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = H
	Fn2384(m, f, 8925659)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	k = c
	I = 1
	l = f
	goto d
aL:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aU = 2
	ci = Fn9495(m, c, ch, aU, aU)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn2376(m, f)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ab = ci
	goto x
F:
	Fn9443(m, aX)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto G
H:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cw = Fn2370(m, k, cv, l+4)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn9443(m, k)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, _consts[29])) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cA <= 0 {
		goto aM
	}
	Fn2384(m, l, 9165533)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
aM:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = cw
	goto c
I:
	Fn9443(m, k)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn3088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, e, g, c, ak, K, bd, k, al, L, N, am, r, be, an, ao int32
	var bf, O, ap, P, bg, s, l, aq, Q, ar, t, bh, as, at, bi, au int32
	var u, av, R, aw, v, bj, ax, S, bk, bl, bm, ay, az, i, h, T int32
	var aA, aB, w, aC, U, aD, aE, j, aF, x, aG, aH, aI, aJ, V, W int32
	var X, b, y, aK, n, aL, Y, aM, z, bn, aN, aO, bo, aP, A, aQ int32
	var Z, aR, B, bp, aS, aa, bq, br, bs, aT, C, aU, ab, D, aV, ac int32
	var aW, E, bt, aX, aY, bu, aZ, F, a0, ad, a1, G, bv, a2, ae, bw int32
	var bx, by, bz, d, af, o, p, q, bA, a3, ag, ah, a4, H, bB, a5 int32
	var a6, bC, a7, I, a8, ai, a9, J, bD, ba, bb, bE, aj, bF, f int32
	bc = m.G0
	e = bc - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	if uint32(l3) <= uint32(l2) {
		goto j
	}
	g = l2
	c = l2
k:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= ak {
		goto l
	}
	az = e + 12
	i = *(*int32)(unsafe.Add(a, uint32(az)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(h) <= 223 {
		goto m
	}
	if uint32(h) <= 239 {
		goto n
	}
	j = 2097151
	if 244 < uint32(h) {
		b = j
		goto a
	}
	aF = i + 3
	if uint32(l3) <= uint32(aF) {
		b = j
		goto a
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	switch h - 240 {
	case 0:
		goto o
	default:
	case 4:
		goto p
	}
	if -65 < x {
		b = j
		goto a
	}
g:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	if -65 < aG {
		b = j
		goto a
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	if -65 < aH {
		b = j
		goto a
	}
	aI = 6
	aJ = 63
	V = aH
	W = 4
	X = (h<<(uint(aI)%32)&448|x&aJ)<<12 | aG&aJ<<(uint(aI)%32)
h:
	*(*int32)(unsafe.Add(a, uint32(az))) = W + i
	b = X | V&63
a:
	if b == 2097151 {
		goto q
	}
	if b&2095104 == 55296 {
		goto r
	}
	if uint32(b) <= 12271 {
		goto s
	}
	if uint32(b) < 12289 {
		goto e
	}
	if uint32(b) <= 64975 {
		goto t
	}
	if uint32(b) < 65008 {
		goto e
	}
	if uint32(b) < 65534 {
		d = c
		goto b
	}
	if uint32(b-65536) < 1048576 {
		d = c
		goto b
	}
e:
	if uint32(b-8204) < 2 {
		d = c
		goto b
	}
	if uint32(b-8255) < 2 {
		d = c
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = bz
	p = c
f:
	q = o - p
	if q <= 0 {
		goto u
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(a3-ag) <= uint32(q) {
		goto v
	}
	a6 = ag
w:
	if q != 0 {
		goto x
	}
y:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a7 = bC + q
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a7
	I = a7
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(a8) <= uint32(I) {
		goto A
	}
	bb = I
B:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(bE)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aj
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bF - aj
	f = o
c:
	m.G0 = e + 16
	return f
j:
	o = l2
	p = l2
	goto f
C:
	o = af
	p = d
	goto f
b:
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(af) < uint32(l3) {
		g = af
		c = d
		goto k
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto c
l:
	K = ak & 255
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[30]))))
	if bd == 0 {
		goto J
	}
	ay = c
K:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g + 1
	d = ay
	goto b
J:
	if K != 0 {
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = g - c
	if 0 < l {
		goto M
	}
	u = s
N:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(av-u) <= 3 {
		goto O
	}
	S = u
P:
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	*(*uint8)(unsafe.Add(a, uint32(S)+2)) = uint8(bk)
	bl = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bm + 3
	ay = g + 1
	goto K
L:
	if K != 92 {
		o = g
		p = c
		goto f
	}
	k = g - c
	if 0 < k {
		goto Q
	}
R:
	O = g + 1
	if uint32(l3) <= uint32(O) {
		goto i
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if 13 < uint32(ap) {
		goto i
	}
	if int32(1)<<(uint(ap)%32)&13312 != 0 {
		o = g
		p = g
		goto f
	}
i:
	P = Fn3086(m, l0, O, l3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	if P != 0 {
		d = P
		goto b
	}
	f = 0
	goto c
Q:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(al-L) <= uint32(k) {
		goto S
	}
	ao = L
T:
	if k != 0 {
		goto U
	}
V:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bf + k
	goto R
S:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	am = k + (al - N) + 1024
	r = Fn3535(m, N, am)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto d
	}
	if r == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r + am
	an = r + (L - N)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = an
	ao = an
	goto T
d:
	return 0
U:
	base.MemoryCopy(m, ao, c, k)
	goto V
M:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(aq-s) <= uint32(l) {
		goto W
	}
	at = s
X:
	if l != 0 {
		goto Y
	}
Z:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	au = bi + l
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = au
	u = au
	goto N
W:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ar = l + (aq - Q) + 1024
	t = Fn3535(m, Q, ar)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto d
	}
	if t == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t + ar
	as = t + (s - Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = as
	at = as
	goto X
Y:
	base.MemoryCopy(m, at, c, l)
	goto Z
O:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aw = av - R + 1027
	v = Fn3535(m, R, aw)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto d
	}
	if v == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v + aw
	ax = v + (u - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ax
	S = ax
	goto P
m:
	T = 2097151
	if uint32(h) < 194 {
		b = T
		goto a
	}
	aA = i + 1
	if uint32(l3) <= uint32(aA) {
		b = T
		goto a
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	if -65 < aB {
		b = T
		goto a
	}
	V = aB
	W = 2
	X = h << 6 & 1984
	goto h
n:
	w = 2097151
	aC = i + 2
	if uint32(l3) <= uint32(aC) {
		b = w
		goto a
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if h == 224 {
		goto aa
	}
	if -65 < U {
		b = w
		goto a
	}
ab:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	if -65 < aD {
		b = w
		goto a
	}
	aE = 6
	V = aD
	W = 3
	X = (h<<(uint(aE)%32)&960 | U&63) << (uint(aE) % 32)
	goto h
aa:
	if 224 <= uint32((U - -64)&255) {
		goto ab
	}
	b = w
	goto a
p:
	if x <= -113 {
		goto g
	}
	b = j
	goto a
o:
	if 208 <= uint32((x - -64)&255) {
		goto g
	}
	b = j
	goto a
q:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = aK - c
	if 0 < n {
		goto ac
	}
	A = y
ad:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(aQ-A) <= 3 {
		goto ae
	}
	aa = A
af:
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	*(*uint8)(unsafe.Add(a, uint32(aa)+2)) = uint8(bq)
	br = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(br)
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bs + 3
	aT = aK + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	d = aT
	goto b
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(aL-y) <= uint32(n) {
		goto ag
	}
	aO = y
ah:
	if n != 0 {
		goto ai
	}
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aP = bo + n
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aP
	A = aP
	goto ad
ag:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aM = n + (aL - Y) + 1024
	z = Fn3535(m, Y, aM)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto d
	}
	if z == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z + aM
	aN = z + (y - Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aN
	aO = aN
	goto ah
ai:
	base.MemoryCopy(m, aO, c, n)
	goto aj
ae:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aR = aQ - Z + 1027
	B = Fn3535(m, Z, aR)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto d
	}
	if B == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = B + aR
	aS = B + (A - Z)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aS
	aa = aS
	goto af
r:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = aU - c
	if 4 <= ab {
		goto ak
	}
	F = C
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(a0-F) <= 3 {
		goto am
	}
	ae = F
an:
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	*(*uint8)(unsafe.Add(a, uint32(ae)+2)) = uint8(bw)
	bx = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(bx)
	by = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = by + 3
	d = aU
	goto b
ak:
	D = ab - 3
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(aV-C) <= uint32(D) {
		goto ao
	}
	aY = C
ap:
	if D != 0 {
		goto aq
	}
ar:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aZ = bu + D
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aZ
	F = aZ
	goto al
ao:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aW = ab + (aV - ac) + 1021
	E = Fn3535(m, ac, aW)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto d
	}
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = E + aW
	aX = E + (C - ac)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aX
	aY = aX
	goto ap
aq:
	base.MemoryCopy(m, aY, c, D)
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto c
am:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a1 = a0 - ad + 1027
	G = Fn3535(m, ad, a1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto d
	}
	if G == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G + a1
	a2 = G + (F - ad)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a2
	ae = a2
	goto an
s:
	if uint32(b) <= 8191 {
		goto at
	}
	if uint32(b) < 8304 {
		goto e
	}
	if uint32(b-11264) < 4294964624 {
		d = c
		goto b
	}
	goto e
at:
	if 894 < uint32(b) {
		d = c
		goto b
	}
	if uint32(b-248) < 645 {
		d = c
		goto b
	}
	goto e
t:
	if uint32(b-63744) < 4294960896 {
		d = c
		goto b
	}
	goto e
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto c
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto c
u:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	I = bA
	goto z
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a4 = q + (a3 - ah) + 1024
	H = Fn3535(m, ah, a4)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto d
	}
	if H == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = H + a4
	a5 = H + (ag - ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a5
	a6 = a5
	goto w
x:
	base.MemoryCopy(m, a6, p, q)
	goto y
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a9 = a8 - ai + 1024
	J = Fn3535(m, ai, a9)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto d
	}
	if J == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = J + a9
	ba = J + (I - ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ba
	bb = ba
	goto B
}
func Fn3659(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, a6, e, G, af, a7, H, a8, a9, ag, ah, ba, I, J, bb, bc int32
	var ai, aj, bd, K, ak, L, al, am, an, be, bf, q, ao, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, N, ap int32
	var h, i, O, aq, ar, j, P, Q, R, as, at, au, S, T, U, av int32
	var aw, ax, ay, bx, az, by, bz, bA, bB, bC, bD, aA, aB, V, W, X int32
	var Y, bE, d, y, z, bF, A, Z, bG, aa, n, bH, bI, bJ, aC, v int32
	var B, w, aD, aE, aF, b, ab, r, x, aG, s, bK, aH, C, bL, bM int32
	var bN, bO, bP, bQ, aI, ac, bR, bS, bT, bU, bV, bW, bX, bY, aJ, aK int32
	var aL, aM, bZ, aN, aO, b0, aP, o, f, aQ, D, b1, ad, t, b2, c int32
	var aR, u, b3, aS, b4, aT, b5, b6, b7, b8, aU, aV, aW, aX, b9, aY int32
	var aZ, ca, a0, p, g, a1, cb, E, F, a2, cc, cd, ce, a3, cf, cg int32
	var ch, k, ae, a4, ci, cj, ck, a5 int32
	var cl int64
	_, _, _, _ = bK, bW, b3, b6
	l = 0
	a6 = m.G0
	e = a6 - 848
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(G-4) <= 4294967292 {
		goto Q
	}
	H = l0 + 48
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a8 == 6 {
		goto R
	}
	ag = 1
	ah = Fn9547(m, H, ag)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto d
	}
	if ah == 0 {
		aA = H
		aB = ag
		goto B
	}
	I = ah
S:
	if G == 1 {
		goto T
	}
	J = l0 - -64
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bb == 6 {
		goto U
	}
	ai = 2
	aj = Fn9547(m, J, ai)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto d
	}
	if aj == 0 {
		aA = J
		aB = ai
		goto B
	}
	K = aj
V:
	ak = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if G != 3 {
		q = l
		goto q
	}
	L = l0 + 80
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if al != 6 {
		goto W
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	q = bf
q:
	if ak != 0 {
		goto X
	}
	j = l
Y:
	P = j & int32(uint32(j)>>8) & 255
	if P != 0 {
		goto Z
	}
	az = 48
	if j&az == az {
		goto aa
	}
	if j&8192 != 0 {
		goto ab
	}
	if j&4096 == 0 {
		d = j
		y = q
		goto l
	}
	if j&128 != 0 {
		goto ac
	}
	if j&32768 == 0 {
		d = j
		y = q
		goto l
	}
	Fn9538(m, 2, 8537353, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto d
	}
e:
	m.G0 = e + 848
	return
l:
	z = Fn3621(m, y, 3)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto d
	}
	if z == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = I + 16
	A = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	cl = *(*int64)(unsafe.Add(a, _consts[33]))
	Z = Fn9490(m, A+17)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = base.I64_rotl(cl, int64(32))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = Z
	aa = Z + 16
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aa + A
	if A != 0 {
		goto ad
	}
	k = Z
	ae = aa
ae:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ae - k - 16
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(a4)
	if z != 22731904 {
		goto C
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if ci == 4 {
		goto C
	}
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cj | 512
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ck = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ck&64 != 0 {
		goto af
	}
	a5 = 262
ag:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a5
	goto e
r:
	Fn9530(m, V, X, 0, Y, W)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto d
	}
	goto e
Q:
	af = 1
	Fn9529(m, af, 3)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		V = af
		W = l
		X = l
		Y = 0
		goto r
	}
d:
	return
B:
	V = 9
	W = aA
	X = aB
	Y = 4
	goto r
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	I = a9
	goto S
T:
	d = 65552
	y = l
	goto l
U:
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	K = bc
	goto V
W:
	if al == 1 {
		q = l
		goto q
	}
	am = 3
	an = Fn9547(m, L, am)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto d
	}
	if an != 0 {
		q = an
		goto q
	}
	V = 9
	W = L
	X = am
	Y = 5
	goto r
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_extend8_s(h)
	Fn9538(m, 2, 9269194, e+16)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto d
	}
	goto e
X:
	ao = K + 16
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	br = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	N = ao
	ap = l
ai:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if h == 65 {
		O = 7
		goto D
	}
	if h != 97 {
		goto aj
	}
	O = 1792
D:
	aq = O | ap
	ar = N + 1
	if uint32(ar) < uint32(ao+ak) {
		N = ar
		ap = aq
		goto ai
	}
	j = aq
	goto Y
c:
	O = int32(1) << (uint(i) % 32)
	goto D
ak:
	if h == bh {
		i = 1
		goto c
	}
	if h == bi {
		i = 2
		goto c
	}
	if h == bj {
		i = 3
		goto c
	}
	if h == bk {
		i = 4
		goto c
	}
	if h == bl {
		i = 5
		goto c
	}
	if h == bm {
		i = 6
		goto c
	}
	if h == bn {
		i = 7
		goto c
	}
	if h == bo {
		i = 8
		goto c
	}
	if h == bp {
		i = 9
		goto c
	}
	if h == bq {
		i = 10
		goto c
	}
	if h == br {
		i = 11
		goto c
	}
	if h == bs {
		i = 12
		goto c
	}
	if h == bt {
		i = 13
		goto c
	}
	if h == bu {
		i = 14
		goto c
	}
	if h == bv {
		i = 15
		goto c
	}
	if h != bw {
		goto ah
	}
	i = 16
	goto c
aj:
	if h != bg {
		goto ak
	}
	i = 0
	goto c
Z:
	Q = 0
	if P&1 == Q {
		goto al
	}
	S = Q
am:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[42]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[34]))))
	switch U - 78 {
	case 0, 4:
		goto an
	default:
		aw = U
	}
ao:
	switch T - 110 {
	case 0, 4:
		goto ap
	default:
		ay = T
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = base.I32_extend8_s(ay)
	*(*int32)(unsafe.Add(a, uint32(e))) = base.I32_extend8_s(aw)
	Fn9538(m, 2, 8537423, e)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto d
	}
	goto e
al:
	R = P
	as = Q
ar:
	at = 1
	au = as + at
	if R&2 == 0 {
		R = int32(uint32(R) >> (uint(at) % 32))
		as = au
		goto ar
	}
	S = au
	goto am
an:
	if j&1 != 0 {
		goto as
	}
	av = U
at:
	aw = av
	goto ao
as:
	av = 65
	goto at
ap:
	if j&256 != 0 {
		goto au
	}
	ax = T
av:
	ay = ax
	goto aq
au:
	ax = 97
	goto av
aa:
	Fn9538(m, 2, 8537460, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto d
	}
	goto e
ab:
	if j&128 != 0 {
		goto aw
	}
	if j&32768 == 0 {
		d = j
		y = q
		goto l
	}
	Fn9538(m, 2, 8537388, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto d
	}
	goto e
aw:
	Fn9538(m, 2, 8537530, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto d
	}
	goto e
ac:
	Fn9538(m, 2, 8537495, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto d
	}
	goto e
ad:
	n = 0
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(z)+32))
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e+72, e+68, e+592+n<<2, 64-n, e+76)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto d
	}
	aC = bI + n
	if aC != 0 {
		goto ay
	}
	a3 = n
az:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if cf != 0 {
		n = a3
		goto ax
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+64))
	k = ch
	ae = cg
	goto ae
ay:
	v = aC - 1
	if v == 0 {
		goto aA
	}
	B = 0
	w = e + 80
aB:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aD
	*(*uint8)(unsafe.Add(a, uint32(e)+35)) = uint8(aD)
	aE = e + 592
	aF = 2
	b = *(*int32)(unsafe.Add(a, uint32(aE+B<<(uint(aF)%32))))
	ab = B + 1
	r = *(*int32)(unsafe.Add(a, uint32(aE+ab<<(uint(aF)%32))))
	x = e + 35
	aG = e + 36
	if b == 92 {
		goto h
	}
	if b == 39 {
		goto h
	}
	if b == 34 {
		goto h
	}
	if 92 < uint32(b-33) {
		goto h
	}
	if d&1 == 0 {
		goto h
	}
	f = b + 65248
a:
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aQ != 0 {
		goto aC
	}
	D = w + 4
aD:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	if b1 != 1 {
		goto aE
	}
	if ab == v {
		goto aF
	}
	ad = B + 2
aG:
	if uint32(ad) < uint32(v) {
		B = ad
		w = D
		goto aB
	}
	t = D
aH:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if b2 == 0 {
		goto aI
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e+592+v<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+592)) = cb
	E = t
	F = 1
s:
	a2 = e + 80
	cc = *(*int32)(unsafe.Add(a, uint32(e)+68))
	cd = *(*int32)(unsafe.Add(a, uint32(z)+36))
	m.T0[cd].(func(*base.Module, int32, int32, int32, int32))(m, a2, (E-a2)>>2, e+40, base.B2i32(cc == 0))
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto d
	}
	a3 = F
	goto az
aF:
	E = D
	F = 0
	goto s
aA:
	t = e + 80
	goto aH
h:
	if d&2 == 0 {
		goto aJ
	}
	if !(25 < uint32(b&-33-65)) {
		f = b + 65248
		goto a
	}
aJ:
	if 9 < uint32(b-48) {
		goto aK
	}
	if d&4 != 0 {
		f = b + 65248
		goto a
	}
aK:
	if b != 32 {
		goto aL
	}
	if d&8 != 0 {
		f = 12288
		goto a
	}
aL:
	if d&48 == 0 {
		goto t
	}
	s = b - 65377
	bK = base.B2i32(62 < uint32(s))
	if 62 < uint32(s) {
		goto E
	}
	aH = 65552
	if d&aH != aH {
		goto E
	}
	C = b - 65376
	if 62 < uint32(r-65377) {
		goto m
	}
	if r == 65438 {
		goto aM
	}
	if r != 65439 {
		goto m
	}
	if 4 < uint32(b-65418) {
		goto m
	}
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bO)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[51]))))
	f = bP + 12290
	goto a
t:
	if d&64 == 0 {
		goto n
	}
	aJ = 65509
	if b <= 125 {
		goto aN
	}
	if b != 126 {
		goto aO
	}
aP:
	f = 65507
	goto a
E:
	if 62 < uint32(s) {
		goto F
	}
	aI = 65568
	if d&aI != aI {
		goto F
	}
	ac = b - 65376
	if 62 < uint32(r-65377) {
		goto o
	}
	if r == 65438 {
		goto aQ
	}
	if r != 65439 {
		goto o
	}
	if 4 < uint32(b-65418) {
		goto o
	}
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bT)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[52]))))
	f = bU + 12290
	goto a
m:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[51]))))
	f = bQ | 12288
	goto a
aM:
	if base.B2i32(4 < uint32(b-65418))&base.B2i32(15 <= uint32(b-65398)) == 0 {
		goto aR
	}
	if C != 19 {
		goto m
	}
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bN)
	f = 12532
	goto a
aR:
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[51]))))
	f = bM + 12289
	goto a
F:
	bW = base.B2i32(62 < uint32(s))
	if 62 < uint32(s) {
		goto G
	}
	if d&16 == 0 {
		goto G
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))))
	f = bX | 12288
	goto a
o:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[52]))))
	f = bV | 12288
	goto a
aQ:
	if base.B2i32(4 < uint32(b-65418))&base.B2i32(15 <= uint32(b-65398)) != 0 {
		goto o
	}
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[52]))))
	f = bS + 12289
	goto a
G:
	if 62 < uint32(s) {
		goto t
	}
	if d&32 == 0 {
		goto t
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))))
	f = bY | 12288
	goto a
f:
	f = o
	goto a
n:
	if d&3840 == 0 {
		goto u
	}
	aK = d & 256
	if b == 65340 {
		goto i
	}
	if b == 65287 {
		goto i
	}
	if b == 65282 {
		goto i
	}
	if 92 < uint32(b-65281) {
		goto i
	}
	if aK == 0 {
		goto i
	}
	f = b - 65248
	goto a
aS:
	if b == 92 {
		o = aJ
		goto f
	}
	goto n
aT:
	f = 8221
	goto a
aU:
	f = 8217
	goto a
aN:
	switch b - 34 {
	case 0:
		goto aT
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto aU
	default:
		goto aS
	}
aO:
	if b == 165 {
		o = aJ
		goto f
	}
	if b != 8254 {
		goto n
	}
	goto aP
u:
	if d&12288 == 0 {
		goto v
	}
	if 83 < uint32(b-12449) {
		goto H
	}
	if d&4096 == 0 {
		goto H
	}
	aL = b << 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[55]))))
	if aM != 0 {
		goto aV
	}
aW:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[56]))))
	f = bZ | 65280
	goto a
i:
	if d&512 == 0 {
		goto aX
	}
	if base.B2i32(25 < uint32(b-65345))&base.B2i32(26 <= uint32(b-65313)) == 0 {
		f = b - 65248
		goto a
	}
aX:
	if 9 < uint32(b-65296) {
		goto aY
	}
	if d&1024 != 0 {
		f = b - 65248
		goto a
	}
aY:
	if b != 12288 {
		goto aZ
	}
	if d&2048 != 0 {
		f = 32
		goto a
	}
aZ:
	if b != 8722 {
		goto u
	}
	if aK == 0 {
		goto u
	}
	f = 45
	goto a
v:
	if d&32896 == 0 {
		goto w
	}
	if d&128 == 0 {
		goto I
	}
	if base.B2i32(1 < uint32(b-12445))&base.B2i32(83 <= uint32(b-12353)) != 0 {
		goto I
	}
	f = b + 96
	goto a
H:
	if 82 < uint32(b-12353) {
		goto J
	}
	if d&8192 == 0 {
		goto J
	}
	aN = b << 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[57]))))
	if aO != 0 {
		goto a0
	}
a1:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[58]))))
	f = b0 | 65280
	goto a
aV:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aM | 65280
	goto aW
J:
	switch b - 12289 {
	case 0:
		o = 65380
		goto f
	case 1:
		goto a2
	case 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto v
	case 11:
		goto a3
	case 12:
		goto a4
	default:
	}
	switch b - 12443 {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
	switch b - 12539 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
		goto v
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aO | 65280
	goto a1
a7:
	f = 65381
	goto a
a8:
	f = 65392
	goto a
a6:
	f = 65439
	goto a
a5:
	f = 65438
	goto a
a4:
	f = 65379
	goto a
a3:
	f = 65378
	goto a
a2:
	f = 65377
	goto a
w:
	if d&16384 == 0 {
		goto a9
	}
	aP = 92
	switch b - 65507 {
	case 0:
		goto K
	case 1:
		goto ba
	case 2:
		o = aP
		goto f
	default:
	}
	if b == 8254 {
		goto K
	}
	if b == 65340 {
		o = aP
		goto f
	}
ba:
	switch b&-2 - 8216 {
	case 0:
		o = 39
		goto f
	default:
	case 4:
		goto bb
	}
	f = b
	goto a
I:
	if d&32768 == 0 {
		goto w
	}
	if base.B2i32(1 < uint32(b-12541))&base.B2i32(83 <= uint32(b-12449)) != 0 {
		goto w
	}
	f = b - 96
	goto a
a9:
	f = b
	goto a
bb:
	o = 34
	goto f
K:
	f = 126
	goto a
aC:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aQ
	D = w + 8
	goto aD
aE:
	ad = ab
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(e+592+v<<2)))
	aR = e + 36
	if c == 92 {
		goto j
	}
	if c == 39 {
		goto j
	}
	if c == 34 {
		goto j
	}
	if 92 < uint32(c-33) {
		goto j
	}
	if d&1 == 0 {
		goto j
	}
	g = c + 65248
b:
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if a1 == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = a1
	E = t + 8
	F = n
	goto s
j:
	if d&2 == 0 {
		goto bd
	}
	if !(25 < uint32(c&-33-65)) {
		g = c + 65248
		goto b
	}
bd:
	if 9 < uint32(c-48) {
		goto be
	}
	if d&4 != 0 {
		g = c + 65248
		goto b
	}
be:
	if c != 32 {
		goto bf
	}
	if d&8 != 0 {
		g = 12288
		goto b
	}
bf:
	if d&48 == 0 {
		goto x
	}
	u = c - 65377
	b3 = base.B2i32(62 < uint32(u))
	if 62 < uint32(u) {
		goto L
	}
	aS = 65552
	if d&aS != aS {
		goto L
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c-65376)+uint32(_consts[51]))))
	g = b4 | 12288
	goto b
x:
	if d&64 == 0 {
		goto p
	}
	aU = 65509
	if c <= 125 {
		goto bg
	}
	if c != 126 {
		goto bh
	}
bi:
	g = 65507
	goto b
L:
	if 62 < uint32(u) {
		goto bj
	}
	aT = 65568
	if d&aT == aT {
		b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c-65376)+uint32(_consts[52]))))
		g = b5 | 12288
		goto b
	}
bj:
	b6 = base.B2i32(62 < uint32(u))
	if 62 < uint32(u) {
		goto bk
	}
	if d&16 != 0 {
		b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
		g = b7 | 12288
		goto b
	}
bk:
	if 62 < uint32(u) {
		goto x
	}
	if d&32 == 0 {
		goto x
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))))
	g = b8 | 12288
	goto b
g:
	g = p
	goto b
p:
	if d&3840 == 0 {
		goto y
	}
	aV = d & 256
	if c == 65340 {
		goto k
	}
	if c == 65287 {
		goto k
	}
	if c == 65282 {
		goto k
	}
	if 92 < uint32(c-65281) {
		goto k
	}
	if aV == 0 {
		goto k
	}
	g = c - 65248
	goto b
bl:
	if c == 92 {
		p = aU
		goto g
	}
	goto p
bm:
	g = 8221
	goto b
bn:
	g = 8217
	goto b
bg:
	switch c - 34 {
	case 0:
		goto bm
	case 1, 2, 3, 4:
		goto p
	case 5:
		goto bn
	default:
		goto bl
	}
bh:
	if c == 165 {
		p = aU
		goto g
	}
	if c != 8254 {
		goto p
	}
	goto bi
y:
	if d&12288 == 0 {
		goto z
	}
	if 83 < uint32(c-12449) {
		goto M
	}
	if d&4096 == 0 {
		goto M
	}
	aW = c << 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[55]))))
	if aX != 0 {
		goto bo
	}
bp:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[56]))))
	g = b9 | 65280
	goto b
k:
	if d&512 == 0 {
		goto bq
	}
	if base.B2i32(25 < uint32(c-65345))&base.B2i32(26 <= uint32(c-65313)) == 0 {
		g = c - 65248
		goto b
	}
bq:
	if 9 < uint32(c-65296) {
		goto br
	}
	if d&1024 != 0 {
		g = c - 65248
		goto b
	}
br:
	if c != 12288 {
		goto bs
	}
	if d&2048 != 0 {
		g = 32
		goto b
	}
bs:
	if c != 8722 {
		goto y
	}
	if aV == 0 {
		goto y
	}
	g = 45
	goto b
z:
	if d&32896 == 0 {
		goto A
	}
	if d&128 == 0 {
		goto N
	}
	if base.B2i32(1 < uint32(c-12445))&base.B2i32(83 <= uint32(c-12353)) != 0 {
		goto N
	}
	g = c + 96
	goto b
M:
	if 82 < uint32(c-12353) {
		goto O
	}
	if d&8192 == 0 {
		goto O
	}
	aY = c << 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[57]))))
	if aZ != 0 {
		goto bt
	}
bu:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[58]))))
	g = ca | 65280
	goto b
bo:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aX | 65280
	goto bp
O:
	switch c - 12289 {
	case 0:
		p = 65380
		goto g
	case 1:
		goto bv
	case 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto z
	case 11:
		goto bw
	case 12:
		goto bx
	default:
	}
	switch c - 12443 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	}
	switch c - 12539 {
	case 0:
		goto bA
	case 1:
		goto bB
	default:
		goto z
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aZ | 65280
	goto bu
bA:
	g = 65381
	goto b
bB:
	g = 65392
	goto b
bz:
	g = 65439
	goto b
by:
	g = 65438
	goto b
bx:
	g = 65379
	goto b
bw:
	g = 65378
	goto b
bv:
	g = 65377
	goto b
A:
	if d&16384 == 0 {
		goto bC
	}
	a0 = 92
	switch c - 65507 {
	case 0:
		goto P
	case 1:
		goto bD
	case 2:
		p = a0
		goto g
	default:
	}
	if c == 8254 {
		goto P
	}
	if c == 65340 {
		p = a0
		goto g
	}
bD:
	switch c&-2 - 8216 {
	case 0:
		p = 39
		goto g
	default:
	case 4:
		goto bE
	}
	g = c
	goto b
N:
	if d&32768 == 0 {
		goto A
	}
	if base.B2i32(1 < uint32(c-12541))&base.B2i32(83 <= uint32(c-12449)) != 0 {
		goto A
	}
	g = c - 96
	goto b
bC:
	g = c
	goto b
bE:
	p = 34
	goto g
P:
	g = 126
	goto b
bc:
	E = t + 4
	F = n
	goto s
af:
	a5 = 6
	goto ag
}
func Fn3904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, q, at, au, av, aw, ax, ay, S, cf, cg, az, aA, T, aB, u int32
	var aC, aD, aE, aF, aG, aH, aI, v, r, k, l, b, c, aJ, g, aK int32
	var h, d, U, aL, aM, aN, aO, aP, aQ, V, ch, ci, aR, aS, w, aT int32
	var aU, cj, W, ck, X, aV, aW, cl, x, y, aX, aY, aZ, a0, a1, a2 int32
	var Y, cm, cn, a3, a4, a5, a6, Z, a7, a8, a9, ba, bb, bc, bd, be int32
	var aa, co, cp, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, ab, cq int32
	var cr, bq, br, bs, bt, bu, z, bv, bw, bx, A, by, bz, cs, bA, bB int32
	var bC, ac, ad, ct, bD, bE, bF, ae, af, s, n, B, C, cu, cv, cw int32
	var cx, bG, ag, ah, ai, bH, bI, bJ, bK, bL, bM, aj, cy, cz, bN, bO int32
	var ak, bP, cA, cB, D, E, bQ, bR, bS, bT, bU, bV, al, cC, cD, bW int32
	var bX, bY, bZ, am, cE, b0, b1, b2, F, G, H, I, J, an, K, L int32
	var N, O, P, Q, ao, t, i, ap, aq, b3, b4, cF, o, b5, R, b6 int32
	var b7, b8, b9, ar, cG, cH, ca, cb, as, cc, cI, cd, ce, e, f int32
	var j int64
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(p-q) < uint32(l1) {
		goto g
	}
	aB = l2 + 8
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aC = int32(uint32(u) >> 4)
	aD = int32(uint32(u)>>1) & 7
	if l1 == 0 {
		ao = aD
		t = q
		i = p
		ap = u
		aq = aC
		b3 = aB
		goto h
	}
	aE = aD
	aF = q
	aG = p
	aH = u
	aI = aC
	v = aB
i:
	r = l0
	k = l1
	l = aE
	b = aF
	c = aG
	aJ = aH
	g = aI
j:
	aK = 1
	h = k - aK
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if aJ&aK != 0 {
		goto k
	}
	if d == 38 {
		goto l
	}
	if uint32(d-32) <= 94 {
		goto m
	}
	if 1114112 <= uint32(d) {
		goto n
	}
	cE = 38
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cE)
	b0 = 1
	an = r
	K = k
	L = l
	N = b + b0
	O = c
	P = b0
	Q = g
d:
	if K != 0 {
		r = an
		k = K
		l = L
		b = N
		c = O
		aJ = P
		g = Q
		goto j
	}
	ao = L
	t = N
	i = O
	ap = P
	aq = Q
	b3 = v
h:
	if l3 != 0 {
		goto o
	}
	cd = 1
	ce = 255
	*(*int32)(unsafe.Add(a, uint32(b3))) = ap&cd | ao&ce<<(uint(cd)%32) | aq&ce<<4
	e = t
	f = i
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	return
g:
	at = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	au = 1
	av = p - at - 16
	aw = int32(uint32(av) >> (uint(au) % 32))
	if uint32(l1) < uint32(aw) {
		goto p
	}
	ax = l1
q:
	ay = ax + av
	S = Fn9507(m, at, au, ay, 17)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	if S == 0 {
		e = q
		f = p
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = S
	az = 16
	aA = S + az
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aE = int32(uint32(T)>>1) & 7
	aF = aA + (q - cg) - az
	aG = aA + ay
	aH = T
	aI = int32(uint32(T) >> 4)
	v = l2 + 8
	goto i
p:
	ax = aw
	goto q
b:
	return
c:
	an = r + 4
	K = h
	L = F
	N = G
	O = H
	P = I
	Q = J
	goto d
k:
	if uint32(d-32) <= 94 {
		goto r
	}
	if 1114112 <= uint32(d) {
		goto s
	}
	a7 = c - b
	if 65536 <= uint32(d) {
		goto t
	}
	if uint32(a7) <= 3 {
		goto u
	}
	bs = b
	bt = c
v:
	bu = 16
	z = bs
	bv = bt
	j = base.I64_extend_i32_u(d | g&255<<(uint(bu)%32))
	bw = bu
w:
	bx = bw + l
	A = bx & 255
	if uint32(A) < 6 {
		goto x
	}
	by = 6
	bz = A - by
	cs = base.I32_div_u_s(bz, by)
	bA = (cs + 1) & 3
	if bA != 0 {
		goto y
	}
	ae = A
	af = z
z:
	if uint32(bz) < 18 {
		ag = ae
		ah = af
		goto e
	}
	s = ae
	n = af
A:
	B = s - 24
	C = 63
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(j)>>(uint(base.I64_extend_i32_u(B))%64)))&C)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(cu)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(j)>>(uint(base.I64_extend_i32_u(s-18))%64)))&C)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(j)>>(uint(base.I64_extend_i32_u(s-12))%64)))&C)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(cw)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(j)>>(uint(base.I64_extend_i32_u(s-6))%64)))&C)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(cx)
	bG = n + 4
	if 5 < uint32(B) {
		s = B
		n = bG
		goto A
	}
	ag = B
	ah = bG
e:
	F = ag
	G = ah
	H = bv
	I = 1
	J = base.I32_wrap_i64(j)
	goto c
r:
	U = k + 2
	if uint32(c-b) < uint32(U) {
		goto B
	}
	w = b
	aT = c
C:
	aU = l & 255
	if aU != 0 {
		goto D
	}
	W = w
E:
	ck = 45
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(ck)
	X = 0
	an = r
	K = k
	L = X
	N = W + 1
	O = aT
	P = X
	Q = X
	goto d
B:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aM = 1
	aN = c - aL - 16
	aO = int32(uint32(aN) >> (uint(aM) % 32))
	if uint32(U) < uint32(aO) {
		goto F
	}
	aP = U
G:
	aQ = aP + aN
	V = Fn9507(m, aL, aM, aQ, 17)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if V == 0 {
		e = b
		f = c
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = V
	aR = 16
	aS = V + aR
	w = aS + (b - ci) - aR
	aT = aS + aQ
	goto C
F:
	aP = aO
	goto G
D:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(g<<(uint(6-aU)%32)&63)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cj)
	W = w + 1
	goto E
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	aV = 255
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l&aV<<(uint(aW)%32) | g&aV<<4 | aW
	Fn3937(m, d, 2925, l2)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(x-y) < uint32(h) {
		goto H
	}
	a5 = y
	a6 = x
I:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	F = int32(uint32(Z)>>1) & 7
	G = a5
	H = a6
	I = Z
	J = int32(uint32(Z) >> 4)
	goto c
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aY = 1
	aZ = x - aX - 16
	a0 = int32(uint32(aZ) >> (uint(aY) % 32))
	if uint32(h) < uint32(a0) {
		goto J
	}
	a1 = h
K:
	a2 = a1 + aZ
	Y = Fn9507(m, aX, aY, a2, 17)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	if Y == 0 {
		e = y
		f = x
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = Y
	a3 = 16
	a4 = Y + a3
	a5 = a4 + (y - cn) - a3
	a6 = a2 + a4
	goto I
J:
	a1 = a0
	goto K
t:
	if uint32(a7) <= 6 {
		goto L
	}
	bh = b
	bi = c
M:
	z = bh
	bv = bi
	j = base.I64_extend_i32_u(d&1023) | (base.I64_extend_i32_u((d<<6+62914560)&67043328) | base.I64_extend_i32_u(g)&255<<32) | 3623934976
	bw = 32
	goto w
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a9 = 1
	ba = 7
	bb = c - a8 - 16
	bc = int32(uint32(bb) >> (uint(a9) % 32))
	if uint32(bc) <= uint32(ba) {
		goto N
	}
	bd = bc
O:
	be = bd + bb
	aa = Fn9507(m, a8, a9, be, 17)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	if aa == 0 {
		e = b
		f = c
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aa
	bf = 16
	bg = aa + bf
	bh = bg + (b - cp) - bf
	bi = be + bg
	goto M
N:
	bd = ba
	goto O
u:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bk = 1
	bl = 4
	bm = c - bj - 16
	bn = int32(uint32(bm) >> (uint(bk) % 32))
	if uint32(bn) <= uint32(bl) {
		goto P
	}
	bo = bn
Q:
	bp = bo + bm
	ab = Fn9507(m, bj, bk, bp, 17)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	if ab == 0 {
		e = b
		f = c
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ab
	bq = 16
	br = ab + bq
	bs = br + (b - cr) - bq
	bt = bp + br
	goto v
P:
	bo = bl
	goto Q
x:
	ag = bx
	ah = z
	goto e
y:
	bB = bA
	bC = A
	ac = z
R:
	ad = bC - 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(j)>>(uint(base.I64_extend_i32_u(ad))%64)))&63)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(ct)
	bD = 1
	bE = ac + bD
	bF = bB - bD
	if bF != 0 {
		bB = bF
		bC = ad
		ac = bE
		goto R
	}
	ae = ad
	af = bE
	goto z
f:
	F = l
	G = b1
	H = b2
	I = 0
	J = g
	goto c
l:
	ai = k + 1
	if uint32(c-b) < uint32(ai) {
		goto S
	}
	ak = b
	bP = c
T:
	cA = 11558
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(cA)
	b1 = ak + 2
	b2 = bP
	goto f
S:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bI = 1
	bJ = c - bH - 16
	bK = int32(uint32(bJ) >> (uint(bI) % 32))
	if uint32(ai) < uint32(bK) {
		goto U
	}
	bL = ai
V:
	bM = bL + bJ
	aj = Fn9507(m, bH, bI, bM, 17)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	if aj == 0 {
		e = b
		f = c
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aj
	bN = 16
	bO = aj + bN
	ak = bO + (b - cz) - bN
	bP = bO + bM
	goto T
U:
	bL = bK
	goto V
m:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	b1 = b + 1
	b2 = c
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	Fn3937(m, d, 2925, l2)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(D-E) < uint32(h) {
		goto W
	}
	bY = E
	bZ = D
X:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	F = int32(uint32(am)>>1) & 7
	G = bY
	H = bZ
	I = am
	J = int32(uint32(am) >> 4)
	goto c
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bR = 1
	bS = D - bQ - 16
	bT = int32(uint32(bS) >> (uint(bR) % 32))
	if uint32(h) < uint32(bT) {
		goto Y
	}
	bU = h
Z:
	bV = bU + bS
	al = Fn9507(m, bQ, bR, bV, 17)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	if al == 0 {
		e = E
		f = D
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = al
	bW = 16
	bX = al + bW
	bY = bX + (E - cD) - bW
	bZ = bV + bX
	goto X
Y:
	bU = bT
	goto Z
o:
	b4 = ao & 255
	if b4 != 0 {
		goto aa
	}
	o = t
ab:
	if ap&1 == 0 {
		e = o
		f = i
		goto a
	}
	if o == i {
		goto ac
	}
	as = o
	cc = i
ad:
	cI = 45
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(cI)
	e = as + 1
	f = cc
	goto a
aa:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aq<<(uint(6-b4)%32)&63)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cF)
	o = t + 1
	goto ab
ac:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	R = 1
	b6 = i - b5 - 16
	b7 = int32(uint32(b6) >> (uint(R) % 32))
	if uint32(b7) <= uint32(R) {
		goto ae
	}
	b8 = b7
af:
	b9 = b8 + b6
	ar = Fn9507(m, b5, R, b9, 17)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	if ar == 0 {
		e = o
		f = i
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ar
	ca = 16
	cb = ar + ca
	as = cb + (o - cH) - ca
	cc = b9 + cb
	goto ad
ae:
	b8 = R
	goto af
}
func Fn4275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, aW, b, aX, aY, aZ, a0, a1, a2, O, P, Q, R, S, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, T, U, u, V, W, X, Y, bb, bc, bd int32
	var be, bf, v, w, Z, bg, aa, d, bh, bi, bj, ab, x, y, ac, bk int32
	var bl, ad, ae, af, bm, z, j, ag, ah, ai, bn, aj, bo, ak, bp, A int32
	var al, bq, B, br, bs, bt, bu, bv, am, bw, bx, by, an, bz, bA, bB int32
	var C, bC, D, ao, ap, k, aq, ar, bD, as, bE, bF, bG, at, bH, bI int32
	var au, bJ, bK, bL, E, bM, av, aw, l, bN, ax, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, c, bX, bY, h, g, ay, az, aA, n, aB, o, p int32
	var bZ, aC, b0, b1, b2, F, aD, aE, G, H, aF, b3, aG, aH, I, aI int32
	var aJ, q, aK, aL, aM, e, r, aN, b4, aO, b5, b6, s, b7, aP, b8 int32
	var b9, J, aQ, aR, t, aS, ca, aT, cb, cc, K, cd, ce, aU, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, L, N, co, aV, cp, cq, cr, cs, f int32
	_, _ = bc, bW
	i = 0
	aW = m.G0
	b = aW - 368
	m.G0 = b
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if aX != 1 {
		f = i
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, _consts[61]))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+89)))
	if aZ == 1 {
		goto i
	}
j:
	if l3 == 0 {
		goto c
	}
	if l4 == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	if T == 0-U {
		goto c
	}
	u = l3
	V = i
	W = T
	X = U
k:
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	if Y != 0 {
		goto l
	}
	v = W
	w = X
m:
	Z = V + 1
	if uint32(Z) < uint32(v+w) {
		u = u + 4
		V = Z
		W = v
		X = w
		goto k
	}
c:
	Fn4234(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if aa != 0 {
		goto n
	}
o:
	Fn4235(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.MemoryFill(m, b+48, int32(0), int32(320))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	an = (bx+by)<<2&-8 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = an
	if l4 != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[62])) = b + 48
	Fn4204(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, _consts[63]))
	C = *(*int32)(unsafe.Add(a, _consts[62]))
	bC = *(*int32)(unsafe.Add(a, uint32(C)+288))
	D = *(*int32)(unsafe.Add(a, _consts[64]))
	ao = bC + (D<<2+4)&-8
	*(*int32)(unsafe.Add(a, uint32(C)+288)) = ao
	if D != 0 {
		goto r
	}
s:
	l = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Fn11323(m, 25545976)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ax = Fn4227(m, l)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = ax
	if ax == 0 {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, _consts[61]))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+44))
	Fn11887(m, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn4212(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if l != 0 {
		goto u
	}
v:
	bW = 25546036
	c = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	h = bX + bY
	g = c + h<<2&-8 + 32
	*(*int32)(unsafe.Add(a, _consts[65])) = g
	if h == 0 {
		goto f
	}
	ay = 3
	az = h & ay
	aA = 0
	if uint32(ay) <= uint32(h-1) {
		goto w
	}
	aD = aA
x:
	aE = aD << 2
	G = l3 + aE
	H = aE + c + 28
	aF = az
y:
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = b3
	aG = 4
	aH = aF - 1
	if aH != 0 {
		G = G + aG
		H = H + aG
		aF = aH
		goto y
	}
f:
	if l4 == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if I == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	aI = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if aI == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	q = 24
	aK = aI*q - q
	aL = base.I32_div_u_s(aK, q)
	aM = 0
	if uint32(q) <= uint32(aK) {
		goto z
	}
	t = aJ
	aS = aM
A:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ca == 0 {
		goto d
	}
	aT = g + aS<<3
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cc
d:
	*(*int32)(unsafe.Add(a, _consts[65])) = g + I<<3
g:
	K = Fn4216(m, l0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	Fn4224(m, K)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aU
	cf = *(*int32)(unsafe.Add(a, _consts[63]))
	cg = Fn4225(m, aU, cf)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cg
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	cj = *(*int32)(unsafe.Add(a, _consts[61]))
	ck = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(cj)+44)) = ck
	Fn4214(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn11320(m, 25545976)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn4233(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	L = c + l
	N = *(*int32)(unsafe.Add(a, _consts[65]))
	if L != N {
		goto B
	}
C:
	cq = *(*int32)(unsafe.Add(a, _consts[61]))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+44))
	Fn11887(m, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	f = K
b:
	m.G0 = b + 368
	return f
i:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	a0 = *(*int32)(unsafe.Add(a, _consts[67]))
	a1 = Fn12031(m, a0, 7, b+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == -1 {
		goto D
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if a8 != 2 {
		f = i
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[61]))
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(a9)+89)) = uint8(ba)
	goto j
a:
	return 0
D:
	O = *(*int32)(unsafe.Add(a, _consts[68]))
	P = *(*int32)(unsafe.Add(a, _consts[69]))
	if P == 0 {
		goto E
	}
	R = P
F:
	if uint32(O) <= 76 {
		goto G
	}
	S = 0
H:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[70]))))
	a4 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	a5 = Fn27883(m, a3+24459168, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	Fn4144(m, 4, 9243349, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	f = i
	goto b
E:
	Q = 25711880
	*(*int32)(unsafe.Add(a, _consts[69])) = Q
	R = Q
	goto F
G:
	S = O
	goto H
l:
	bb = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bc = Fn11316(m, l4, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	v = bf
	w = be
	goto m
n:
	d = aa
I:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bh != l2 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	ab = bi + bj
	if ab != 0 {
		goto J
	}
K:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af == 0 {
		goto L
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bm == 0 {
		goto M
	}
	z = 0
	j = z
	ag = af
	ah = z
	ai = z
N:
	bn = *(*int32)(unsafe.Add(a, uint32(j+ag)))
	aj = Fn10043(m, bn, 0, 128)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(ak+j+4)))
	if aj != bp {
		goto O
	}
	A = ai
P:
	al = ah + 1
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(al) < uint32(bq) {
		j = j + 8
		ag = ak
		ah = al
		ai = A
		goto N
	}
	B = A
h:
	Fn4233(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if B&1 != 0 {
		f = 0
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, _consts[61]))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+44))
	Fn11887(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = bv
	goto b
e:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am != 0 {
		d = am
		goto I
	}
	goto o
J:
	x = d + 28
	y = l3
	ac = ab
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if bk != bl {
		goto e
	}
	ad = 4
	ae = ac - 1
	if ae != 0 {
		x = x + ad
		y = y + ad
		ac = ae
		goto Q
	}
	goto K
L:
	B = 0
	goto h
M:
	B = 0
	goto h
O:
	if aj != 0 {
		goto e
	}
	A = 1
	goto P
p:
	bz = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bz<<3 + an
	goto q
r:
	ap = C
	k = bB
	aq = ao
	ar = D
R:
	*(*int32)(unsafe.Add(a, uint32(ap)+288)) = aq + 16
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	as = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(as)+12))
	bF = Fn4228(m, as, bE+17)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[62]))
	bH = *(*int32)(unsafe.Add(a, uint32(at)+288))
	*(*int32)(unsafe.Add(a, uint32(at)+288)) = bF + bH
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bK = Fn4228(m, au, bJ+17)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[62]))
	bM = *(*int32)(unsafe.Add(a, uint32(E)+288))
	av = bK + bM
	*(*int32)(unsafe.Add(a, uint32(E)+288)) = av
	aw = ar - 1
	if aw != 0 {
		ap = E
		k = k + 4
		aq = av
		ar = aw
		goto R
	}
	goto s
t:
	Fn11320(m, 25545976)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn4233(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	f = 0
	goto b
u:
	bV = *(*int32)(unsafe.Add(a, _consts[65]))
	base.MemoryFill(m, bV, int32(0), l)
	goto v
w:
	n = 0
	aB = aA
S:
	o = n + c
	p = l3 + n
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o+28))) = bZ
	aC = 4
	b0 = *(*int32)(unsafe.Add(a, uint32(p+aC)))
	*(*int32)(unsafe.Add(a, uint32(o+32))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	*(*int32)(unsafe.Add(a, uint32(o+36))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(o+40))) = b2
	F = aB + aC
	if h&-4 != F {
		n = n + 16
		aB = F
		goto S
	}
	if az == 0 {
		goto f
	}
	aD = F
	goto x
z:
	e = aJ
	r = aM
	aN = (aL + 1) & 536870910
T:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if b4 != 0 {
		goto U
	}
	s = r
V:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+32))))
	if b7 != 0 {
		goto W
	}
	J = s
X:
	aQ = e + 48
	aR = aN - 2
	if aR != 0 {
		e = aQ
		r = J
		aN = aR
		goto T
	}
	if aL&1 != 0 {
		goto d
	}
	t = aQ
	aS = J
	goto A
U:
	aO = g + r<<3
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = b6
	s = r + 1
	goto V
W:
	aP = g + s<<3
	b8 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e+44)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = b9
	J = s + 1
	goto X
B:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	if uint32(L) < uint32(N) {
		goto Y
	}
	aV = 2
Z:
	Fn4144(m, aV, 9303547, b+16)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto C
Y:
	aV = 1
	goto Z
}
func Fn4670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, b, f, bM, aj, s, ak, C, bN, h, bO, al, bP, D, bQ, bR int32
	var g, bS, bT, am, bU, E, bV, bW, F, bX, an, bY, bZ, G, b0, ao int32
	var b1, ap, t, b2, b3, i, b4, b5, b6, b7, b8, u, j, b9, ca, aq int32
	var cb, H, ar, I, cc, J, cd, ce, as, cf, at, au, av, cg, ch, K int32
	var aw, L, ci, N, cj, ck, ax, cl, O, ay, az, P, cm, aA, v, cn int32
	var k, co, cp, cq, cr, cs, w, l, ct, cu, aB, cv, Q, aC, R, cw int32
	var S, cx, cy, aD, cz, aE, aF, aG, cA, cB, T, aH, U, cC, V, cD int32
	var cE, aI, cF, W, X, aJ, aK, Y, cG, cH, cI, cJ, c, cK, cL, aL int32
	var cM, x, cN, n, cO, cP, aM, cQ, cR, o, cS, cT, aN, cU, Z, d int32
	var cV, cW, cX, cY, y, p, aa, aO, aP, aQ, cZ, aR, aS, aT, aU, aV int32
	var ab, aW, aX, aY, aZ, c0, a0, ac, a1, c1, c2, c3, c4, a2, c5, c6 int32
	var z, q, ad, a3, a4, a5, c7, a6, a7, a8, a9, ba, ae, bb, bc, bd int32
	var be, c8, bf, af, bg, c9, A, bh, da, db, dc, bi, dd, bj, de, df int32
	var dg, bk, dh, di, dj, B, r, ag, bl, bm, bn, dk, bo, bp, bq, br int32
	var bs, ah, bt, bu, bv, bw, dl, bx, ai, by, dm, bz, bA, dn, do, dp int32
	var bB, dq, bC, bD, dr, ds, dt, bE, du, bF, dv, dw, dx, bG, dy, bH int32
	var dz, dA, dB, bI, dC, dD, dE, dF, bJ, dG, dH, dI, bK, dJ, e int32
	var dK, dL, dM, dN int64
	_, _, _, _, _, _ = bV, bY, cd, cj, cx, cD
	bL = m.G0
	b = bL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	f = Fn9499(m, l1+16)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aj = 9226930
	s = b + 92
	if f != 0 {
		C = f
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if ak != 0 {
		C = ak
		goto d
	}
	g = 0
c:
	if g == 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	E = 8970458
p:
	if l3 != 0 {
		goto q
	}
	bY = Fn11745(m, b+80, 287, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ao = 287
	base.MemoryCopy(m, G+b0+16, int32(9273026), ao)
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ao
r:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ap = Fn28022(m, b1)
	a = m.M
	t = Fn9493(m, ap, 2, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i = Fn27194(m, l0, t, b3, ap, b+76)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b5 != 0 {
		goto s
	}
	if i != 0 {
		goto t
	}
u:
	Fn9443(m, t)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = aw + 19
	ci = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(L) < uint32(ci) {
		O = K
		ay = L
		az = aw
		goto w
	}
	N = L
x:
	cj = Fn11745(m, b+80, N, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cl = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	O = ax
	ay = N
	az = cl
w:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ay
	P = O + az
	cm = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(P)+31)) = cm
	dK = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = dK
	dL = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = dL
	aA = Fn28022(m, E)
	a = m.M
	v = Fn9493(m, aA, 2, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	k = Fn27194(m, l0, v, E, aA, b+76)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cp != 0 {
		goto y
	}
	if k != 0 {
		goto z
	}
A:
	Fn9443(m, v)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = aH + 20
	cC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(U) < uint32(cC) {
		W = U
		X = T
		aJ = aH
		goto C
	}
	V = U
D:
	cD = Fn11745(m, b+80, V, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cF = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	W = V
	X = aI
	aJ = cF
C:
	aK = X + 16
	Y = aK + aJ
	cG = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = cG
	dM = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = dM
	dN = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(Y))) = dN
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = W
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(W+aK))) = uint8(cH)
	Fn9443(m, f)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = Fn27164(m, l0, cJ+16)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if c == 0 {
		goto E
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aL = cL
F:
	if aL == 2 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn8929(m, 0, 2, 8500865, b+16)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	Fn27143(m, c)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	e = -1
b:
	m.G0 = b + 96
	return e
a:
	return 0
d:
	bN = Fn28029(m, C, aj)
	a = m.M
	h = bN + C
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bO == 0 {
		goto K
	}
	bP = Fn28017(m, h, aj)
	a = m.M
	D = bP + h
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bQ != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	g = h
	goto c
K:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	g = al
	goto c
L:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
	g = h
	goto c
m:
	Fn9443(m, f)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9538(m, 2, 9245583, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	e = -1
	goto b
n:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bU != 0 {
		E = g
		goto p
	}
	goto o
q:
	bV = Fn11745(m, b+80, 399, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bX = *(*int32)(unsafe.Add(a, uint32(F)+12))
	an = 399
	base.MemoryCopy(m, F+bX+16, int32(9273314), an)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = an
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	Fn8929(m, 0, 2, 8928366, b+48)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn9443(m, t)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	u = -1
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j == 0 {
		e = u
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if b9&64 != 0 {
		e = u
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = ca - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		e = u
		goto b
	}
	Fn9443(m, j)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	e = u
	goto b
t:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H != 0 {
		goto M
	}
	J = i
N:
	cd = Fn11745(m, b+80, J, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cf = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = J
	au = as
	av = cf
O:
	if i != 0 {
		goto P
	}
Q:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = at
	goto u
M:
	ar = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = ar + i
	cc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(I) < uint32(cc) {
		at = I
		au = H
		av = ar
		goto O
	}
	J = I
	goto N
P:
	base.MemoryCopy(m, au+av+16, t, i)
	goto Q
v:
	N = 19
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn8929(m, 0, 2, 8928399, b+32)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn9443(m, v)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	w = -1
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		e = w
		goto b
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ct&64 != 0 {
		e = w
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = cu - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		e = w
		goto b
	}
	Fn9443(m, l)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	e = w
	goto b
z:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q != 0 {
		goto R
	}
	S = k
S:
	cx = Fn11745(m, b+80, S, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cz = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = S
	aF = aD
	aG = cz
T:
	if k != 0 {
		goto U
	}
V:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = aE
	goto A
R:
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = aC + k
	cw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(R) < uint32(cw) {
		aE = R
		aF = Q
		aG = aC
		goto T
	}
	S = R
	goto S
U:
	base.MemoryCopy(m, aF+aG+16, v, k)
	goto V
B:
	V = 20
	goto D
W:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o != 0 {
		goto X
	}
Y:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	if Z < x {
		goto Z
	}
aa:
	Fn27143(m, c)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	e = Z
	goto b
E:
	aL = 7
	goto F
G:
	if c == 0 {
		goto ab
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	x = cM
ac:
	if x != 0 {
		goto W
	}
	goto H
ab:
	x = 0
	goto ac
I:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cO&64 != 0 {
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = cP - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		goto e
	}
	Fn9443(m, n)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto J
X:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if cS&64 != 0 {
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = cT - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto f
	}
	Fn9443(m, o)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto Y
Z:
	d = 0
ad:
	cV = Fn11261(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	cX = Fn27188(m, c, d, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	y = cX
g:
	p = y + 1
	aa = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	aO = aa & 255
	if aO == 32 {
		y = p
		goto g
	}
	if 4294967290 < uint32(aa-14) {
		y = p
		goto g
	}
	aP = 1
	switch aO - 43 {
	case 0:
		aQ = aP
		goto h
	default:
	case 2:
		goto ae
	}
	aR = p - 1
	aS = aa
	aT = aP
af:
	aU = 0
	aV = aS - 48
	if uint32(aV) <= 9 {
		goto ag
	}
	ac = aU
ah:
	if aT != 0 {
		goto ai
	}
	a1 = ac
aj:
	Fn9577(m, b+56, 8693427, 3, a1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = Fn27188(m, c, d, 2)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	Fn9582(m, b+56, 8815075, 4, c2)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	a2 = 3
	c5 = Fn27188(m, c, d, a2)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	z = c5
i:
	q = z + 1
	ad = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	a3 = ad & 255
	if a3 == 32 {
		z = q
		goto i
	}
	if 4294967290 < uint32(ad-14) {
		z = q
		goto i
	}
	a4 = 1
	switch a3 - 43 {
	case 0:
		a5 = a4
		goto j
	default:
	case 2:
		goto ak
	}
	a6 = q - 1
	a7 = ad
	a8 = a4
al:
	a9 = 0
	ba = a7 - 48
	if uint32(ba) <= 9 {
		goto am
	}
	af = a9
an:
	if a8 != 0 {
		goto ao
	}
	bg = af
ap:
	Fn9577(m, b+56, 8687011, a2, bg)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	A = 0
	bh = Fn27188(m, c, d, 4)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if db == 116 {
		goto aq
	}
	bi = A
ar:
	Fn9579(m, b+56, 8710547, 8, bi)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bj = Fn27188(m, c, d, 5)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if df == 116 {
		goto as
	}
	bk = 0
at:
	Fn9579(m, b+56, 8472596, 11, bk)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = Fn27188(m, c, d, 6)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	B = di
k:
	r = B + 1
	ag = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	bl = ag & 255
	if bl == 32 {
		B = r
		goto k
	}
	if 4294967290 < uint32(ag-14) {
		B = r
		goto k
	}
	bm = 1
	switch bl - 43 {
	case 0:
		bn = bm
		goto l
	default:
	case 2:
		goto au
	}
	bo = r - 1
	bp = ag
	bq = bm
av:
	br = 0
	bs = bp - 48
	if uint32(bs) <= 9 {
		goto aw
	}
	ai = br
ax:
	if bq != 0 {
		goto ay
	}
	by = ai
az:
	Fn9577(m, b+56, 8528486, 10, by)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bz = 7
	bA = Fn27188(m, c, d, bz)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if do == 101 {
		goto aA
	}
	bB = A
aB:
	Fn9579(m, b+56, 8691291, bz, bB)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if l3 != 0 {
		goto aC
	}
aD:
	bJ = Fn27188(m, c, d, 0)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = Fn28022(m, bJ)
	a = m.M
	Fn9584(m, l2, bJ, dH, b+56)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bK = d + 1
	if x != bK {
		d = bK
		goto ad
	}
	goto aa
h:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	aR = p
	aS = cZ
	aT = aQ
	goto af
ae:
	aQ = 0
	goto h
ag:
	ab = aR + 1
	aW = aV
	aX = aU
aE:
	aY = 10
	aZ = aX*aY - aW
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	a0 = c0 - 48
	if uint32(a0) < uint32(aY) {
		ab = ab + 1
		aW = a0
		aX = aZ
		goto aE
	}
	ac = aZ
	goto ah
ai:
	a1 = 0 - ac
	goto aj
j:
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	a6 = q
	a7 = c7
	a8 = a5
	goto al
ak:
	a5 = 0
	goto j
am:
	ae = a6 + 1
	bb = ba
	bc = a9
aF:
	bd = 10
	be = bc*bd - bb
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	bf = c8 - 48
	if uint32(bf) < uint32(bd) {
		ae = ae + 1
		bb = bf
		bc = be
		goto aF
	}
	af = be
	goto an
ao:
	bg = 0 - af
	goto ap
aq:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	bi = base.B2i32(dc == 0)
	goto ar
as:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	bk = base.B2i32(dg == 0)
	goto at
l:
	dk = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	bo = r
	bp = dk
	bq = bn
	goto av
au:
	bn = 0
	goto l
aw:
	ah = bo + 1
	bt = bs
	bu = br
aG:
	bv = 10
	bw = bu*bv - bt
	dl = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	bx = dl - 48
	if uint32(bx) < uint32(bv) {
		ah = ah + 1
		bt = bx
		bu = bw
		goto aG
	}
	ai = bw
	goto ax
ay:
	by = 0 - ai
	goto az
aA:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+1)))
	bB = base.B2i32(dp == 0)
	goto aB
aC:
	bC = 7
	bD = Fn27188(m, c, d, bC)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if ds == 98 {
		goto aH
	}
	bE = 0
aI:
	Fn9579(m, b+56, 8802476, bC, bE)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bF = Fn27188(m, c, d, 7)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if dw == 99 {
		goto aJ
	}
	bG = A
aK:
	Fn9579(m, b+56, 8787737, 12, bG)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bH = Fn27188(m, c, d, 7)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if dA == 112 {
		goto aL
	}
	bI = A
aM:
	Fn9579(m, b+56, 8640435, 9, bI)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = Fn27188(m, c, d, 8)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	Fn9582(m, b+56, 8647156, 11, dD)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto aD
aH:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+1)))
	bE = base.B2i32(dt == 0)
	goto aI
aJ:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+1)))
	bG = base.B2i32(dx == 0)
	goto aK
aL:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+1)))
	bI = base.B2i32(dB == 0)
	goto aM
}
func Fn6334(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, J, b, K, L, N, O, P, Q, R, S, t, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, u, ak, al int32
	var am, d, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, v int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, w, aO int32
	var f, aP, aQ, x, aR, k, aS, aT, y, aU, z, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, e, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, n, bh, bi, bj, bk, o, bl, bm, g, bn, bo, A, bp, bq int32
	var l, br, bs, p, bt, B, bu, bv, bw, h, bx, by, C, bz, bA, bB int32
	var bC, q, bD, D, bE, bF, bG, i, bH, bI, E, bJ, bK, bL, bM, r int32
	var bN, bO, s, bP, bQ, bR, bS, bT, bU, bV, bW, c, F, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, j, cb, cc, G, cd int32
	var ce, cf, cg, ch, H int32
	_, _, _, _, _, _, _, _, _ = aa, aq, aD, aL, bq, bA, bK, bQ, b4
	I = 0
	J = m.G0
	b = J - 112
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(I)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 111
	L = Fn9565(m, K, 8990918, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[77]))
	if O != 2 {
		goto n
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if Q == 1 {
		goto o
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	if S == 1 {
		goto p
	}
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if ah == 10 {
		goto q
	}
r:
	u = 0
	Fn8929(m, u, 2, 8665938, u)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
s:
	ao = *(*int32)(unsafe.Add(a, _consts[80]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 112
	return
a:
	return
n:
	Fn6322(m, 2, 8666187)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	Fn6320(m, 8462020)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	aJ = *(*int32)(unsafe.Add(a, _consts[80]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, _consts[77]))
	if aN != 2 {
		goto t
	}
	f = *(*int32)(unsafe.Add(a, _consts[81]))
	if f != 0 {
		goto u
	}
v:
	k = *(*int32)(unsafe.Add(a, _consts[82]))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aS&64 != 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	y = aT - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto f
	}
	Fn9443(m, k)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	z = 25551652
	aV = *(*int32)(unsafe.Add(a, _consts[83]))
	aW = *(*int32)(unsafe.Add(a, _consts[84]))
	aX = *(*int32)(unsafe.Add(a, _consts[80]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, z, aV, aW)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[80]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	e = m.T0[a7].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = e
	if e == 0 {
		goto x
	}
	be = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if be != 1 {
		c = e
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bf == 0 {
		goto y
	}
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if bi == 0 {
		c = e
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, _consts[80]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+32))
	o = bk
g:
	bl = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 25551652, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	if bl != 0 {
		c = g
		goto c
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bn&64 != 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	A = bo - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto h
	}
	Fn9443(m, g)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
h:
	bq = 25551608
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	l = 25551652
	br = *(*int32)(unsafe.Add(a, _consts[80]))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+28))
	p = m.T0[bs].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = p
	B = *(*int32)(unsafe.Add(a, _consts[80]))
	if p == 0 {
		s = B
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)+32))
	bv = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, l, p)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[82]))
	if bv != 0 {
		c = h
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bx&64 != 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	C = by - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto j
	}
	Fn9443(m, h)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
j:
	bA = 25551608
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	bB = *(*int32)(unsafe.Add(a, _consts[80]))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	q = m.T0[bC].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = q
	D = *(*int32)(unsafe.Add(a, _consts[80]))
	if q == 0 {
		s = D
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(D)+32))
	bF = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, l, q)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[82]))
	if bF != 0 {
		c = i
		goto c
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bH&64 != 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	E = bI - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto k
	}
	Fn9443(m, i)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
k:
	bK = 25551608
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	bL = *(*int32)(unsafe.Add(a, _consts[80]))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+28))
	r = m.T0[bM].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = r
	if r != 0 {
		c = r
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, _consts[80]))
	s = bO
i:
	bP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bQ = m.T0[bP].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 1
	bS = *(*int32)(unsafe.Add(a, _consts[26]))
	if bS != 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, _consts[80]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	Fn11878(m, 0, 9245970, b - -64)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
p:
	t = 25551652
	T = *(*int32)(unsafe.Add(a, _consts[82]))
	U = *(*int32)(unsafe.Add(a, _consts[80]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, t, T)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != -1 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, _consts[80]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 1
	ac = *(*int32)(unsafe.Add(a, _consts[26]))
	if ac == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	ad = *(*int32)(unsafe.Add(a, _consts[80]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	Fn8929(m, 0, 2, 9246265, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto A
B:
	as = *(*int32)(unsafe.Add(a, _consts[82]))
	at = *(*int32)(unsafe.Add(a, _consts[88]))
	au = *(*int32)(unsafe.Add(a, _consts[80]))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, 25551652, as, d, at)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ay&64 != 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	v = az - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto l
	}
	Fn9443(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
l:
	if aw != -1 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, _consts[80]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 1
	aF = *(*int32)(unsafe.Add(a, _consts[80]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	Fn8929(m, 0, 2, 9246319, b+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	al = *(*int32)(unsafe.Add(a, _consts[89]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	d = m.T0[am].(func(*base.Module) int32)(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if d != 0 {
		goto B
	}
	goto s
q:
	ai = *(*int32)(unsafe.Add(a, _consts[90]))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if aj == 7 {
		goto C
	}
	goto r
t:
	w = 0
	Fn8929(m, w, 2, 8666345, w)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aP&64 != 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	x = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto m
	}
	Fn9443(m, f)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[77])) = 1
	a1 = *(*int32)(unsafe.Add(a, _consts[26]))
	if a1 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[80]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a4
	Fn11878(m, 0, 9245931, b+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, _consts[77])) = 1
	a9 = *(*int32)(unsafe.Add(a, _consts[26]))
	if a9 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, _consts[80]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc
	Fn11878(m, 0, 9246123, b+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	F = 25551652
	bX = *(*int32)(unsafe.Add(a, _consts[88]))
	bY = *(*int32)(unsafe.Add(a, _consts[80]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, c, b+104, bX)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == -1 {
		goto D
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j == 0 {
		goto d
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cb&64 != 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	G = cc - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto d
	}
	Fn9443(m, j)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
d:
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if ce == 1 {
		goto E
	}
F:
	cg = Fn6319(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg != 0 {
		goto G
	}
	H = 3
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	goto b
y:
	bg = *(*int32)(unsafe.Add(a, _consts[80]))
	n = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	if n != 0 {
		o = n
		goto g
	}
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if bh != 0 {
		o = n
		goto g
	}
	c = e
	goto c
D:
	b2 = *(*int32)(unsafe.Add(a, _consts[80]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	b4 = m.T0[b3].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 1
	b6 = *(*int32)(unsafe.Add(a, _consts[26]))
	if b6 != 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[80]))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b8
	b9 = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b9
	Fn11878(m, 0, 9246215, b+48)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
E:
	cf = 1
	*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(cf)
	goto F
G:
	H = 2
	goto H
}
func Fn6950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aB, b, aC, D, aD, aE, u, n, g, o, aF, aG, aH, aI, E, aJ int32
	var aK, aL, aM, aN, F, G, aO, h, v, H, I, c, aP, aQ, aR, aS int32
	var aT, aU, aV, J, aW, aX, aY, aZ, a0, K, L, N, O, P, a1, a2 int32
	var p, a3, a4, Q, a5, a6, a7, w, a8, a9, R, x, ba, bb, S, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, T, U, bn, bo, bp, bq int32
	var br, bs, bt, V, bu, bv, i, bw, bx, by, W, X, bz, bA, bB, bC int32
	var bD, Y, Z, aa, bE, bF, j, bG, bH, ab, bI, bJ, bK, bL, ac, bM int32
	var bN, q, bO, bP, bQ, y, bR, bS, ad, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, e, f, b3, ae, b4, z, A, af, ag, ah, r, ai, s int32
	var aj, b5, b6, b7, b8, ak, al, am, an, b9, ao, ca, cb, cc, B, cd int32
	var ce, cf, ap, aq, cg, ch, ar, d, ci, cj, ck, as, at, cl, au, cm int32
	var av, cn, co, k, cp, aw, cq, cr, cs, ct, cu, cv, C, ax, ay, cw int32
	var cx, l, cy, az, cz, cA, cB, cC, cD, aA, cE, t, cF, cG, cH, cI int32
	var cJ, cK int32
	var cL, cM int64
	_, _, _ = ba, bR, b7
	aB = m.G0
	b = aB - 48
	m.G0 = b
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aC == 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, _consts[26]))
	if aE != 0 {
		goto b
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u + n*40
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+28))
	switch aF {
	case 0:
		goto s
	case 1:
		N = n
		O = u
		goto f
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		h = o
		v = n
		H = u
		goto g
	default:
		C = o
		ax = n
	}
v:
	if ax <= 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ay == 0 {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = 0
	Fn10039(m, ay, cw, cx, l, l, l, l, l)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[26]))
	if az == 0 {
		goto h
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if cz&16 == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if cA == 25640040 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, _consts[26]))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	if cC == 25640372 {
		goto b
	}
	Fn9985(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
h:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aA <= 0 {
		goto i
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = cE + aA*40
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if cF != C {
		goto i
	}
	cM = *(*int64)(unsafe.Add(a, uint32(t)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(b))) = cM
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	Fn11805(m, b)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn11467(m, C)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cJ - 1
i:
	cK = *(*int32)(unsafe.Add(a, _consts[26]))
	if cK == 0 {
		goto c
	}
b:
	m.G0 = b + 48
	return
r:
	D = 0
	Fn11878(m, D, 8923822, D)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		goto b
	}
a:
	return
w:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = h
	ax = cv
	goto v
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ac != 0 {
		goto x
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	y = 0
	bR = Fn11440(m, bP, bQ, g+36, 8685120, 11, b+16, y, y, y)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
y:
	ad = *(*int32)(unsafe.Add(a, _consts[26]))
	if ad != 0 {
		goto z
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if b1 != 8 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	if e == 0 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, _consts[93]))
	if e == f {
		goto k
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if b3&1 != 0 {
		goto A
	}
	ah = e
B:
	r = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = base.B2i32(r == f)
	if r == f {
		s = ai
		goto d
	}
	if r != 0 {
		ah = r
		goto B
	}
	s = ai
d:
	aj = s
C:
	if aj != 0 {
		goto k
	}
j:
	Fn11805(m, b+16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[94]))
	b7 = Fn9987(m, b6, 8586680, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if Z != 0 {
		goto D
	}
	ab = Y
E:
	if ab != 1 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bI+bJ*40)+28)) = 3
	goto b
m:
	S = *(*int32)(unsafe.Add(a, _consts[26]))
	if S != 0 {
		goto F
	}
G:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bj == 0 {
		goto e
	}
	bk = Fn11668(m, b+32)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn11805(m, b+32)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bk == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T != -1 {
		goto H
	}
I:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch bn {
	case 0, 2:
		goto J
	case 1:
		goto K
	default:
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if V != 0 {
		goto L
	}
M:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(bx+by*40)+28)) = W
	X = *(*int32)(unsafe.Add(a, _consts[26]))
	if X == W {
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bz&16 == 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if bA == 25640040 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, _consts[26]))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if bC == 25640372 {
		goto b
	}
	Fn9985(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
N:
	w = O + N*40
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	R = 32
	x = 0
	ba = Fn11440(m, a8, a9, w+R, 8685136, 11, b+R, x, x, x)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto m
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q == 0 {
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a6&-1008 != 0 {
		goto b
	}
	Fn11215(m, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if P == 0 {
		goto N
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = 0
	Fn10039(m, P, a1, a2, b+32, p, p, p, p)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto m
g:
	I = v * 40
	c = *(*int32)(unsafe.Add(a, uint32(H+I)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aU != v {
		goto O
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	J = aV - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+I)))
	if J == 0 {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aZ&-1008 != 0 {
		goto n
	}
	Fn11215(m, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
n:
	if h != aX {
		goto b
	}
	if aS == -1 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(K+L*40)+28)) = 1
	N = L
	O = K
	goto f
s:
	aG = *(*int32)(unsafe.Add(a, uint32(o)+64))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	m.T0[aH].(func(*base.Module, int32))(m, o)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[26]))
	if E != 0 {
		goto R
	}
S:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(F+G*40)))
	h = aO
	v = G
	H = F
	goto g
R:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aJ&16 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if aK == 25640040 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, _consts[26]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if aM == 25640372 {
		goto b
	}
	Fn9985(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto S
Q:
	Fn11600(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto n
P:
	Fn11600(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
F:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bc&16 == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if bd == 25640040 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, _consts[26]))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if base.B2i32(bf == 25640372) == 0 {
		goto T
	}
o:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bg+bh*40)+28)) = 0
	goto b
T:
	Fn9985(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto G
U:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bs != 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bt+U*40)+28)) = 0
	goto c
H:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T <= U {
		goto U
	}
	goto I
K:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bq+br*40)+28)) = 2
	goto c
J:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bo+bp*40)+28)) = 3
	goto c
L:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = 0
	Fn10039(m, V, bu, bv, i, i, i, i, i)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto M
l:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bK+bL*40)+28)) = 0
	goto b
D:
	aa = 1
	if uint32(aa) < uint32(Y-aa) {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = 0
	Fn10039(m, Z, bE, bF, j, j, j, j, j)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = bH
	goto E
x:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	q = 0
	Fn10039(m, ac, bM, bN, b+16, q, q, q, q)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto y
z:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bT&16 == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if bU == 25640040 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, _consts[26]))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if bW == 25640372 {
		goto b
	}
	Fn9985(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bZ+b0*40)+28)) = 0
	goto c
k:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak + 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = ak * 40
	an = 2
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b9 == an {
		goto V
	}
	ao = 0
W:
	*(*int32)(unsafe.Add(a, uint32(al+am)+28)) = ao
	ca = Fn9491(m, al, am+80)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ca
	cc = *(*int32)(unsafe.Add(a, uint32(e)+256))
	B = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, e, b+16, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = 40
	aq = ce + cf*ap
	cg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = cg
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = cL
	ch = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = ch + ar*ap
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if ar <= 0 {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if ci != 0 {
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d-8)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(d-4)))
	at = ck
X:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = at
	cl = *(*int32)(unsafe.Add(a, uint32(B)+64))
	au = *(*int32)(unsafe.Add(a, uint32(cl)+20))
	if au != 0 {
		goto Y
	}
q:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if av == 0 {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = 0
	Fn10039(m, av, cn, co, k, k, k, k, k)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[26]))
	if aw == 0 {
		goto c
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if cq&16 == 0 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if cr == 25640040 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, _consts[26]))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	if ct == 25640372 {
		goto b
	}
	Fn9985(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto c
A:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if ae == 0 {
		goto Z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+288))
	z = b4
	A = ae - 1
aa:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	ag = base.B2i32(af == f)
	if af == f {
		s = ag
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A - 1
		goto aa
	}
	s = ag
	goto d
Z:
	aj = 0
	goto C
V:
	ao = an
	goto W
p:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = as
	at = as
	goto X
Y:
	m.T0[au].(func(*base.Module, int32))(m, B)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn7246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, bM, b, h, ao, bN, bO, ap, O, bP, l, bQ, aq, ar, bR, as int32
	var at, bS, bT, bU, au, c, bV, o, bW, t, P, bX, av, aw, bY, ax int32
	var ay, bZ, b0, b1, az, d, b2, aA, aB, b3, b4, y, aC, aD, aE, aF int32
	var aG, u, Q, b5, aH, aI, b6, aJ, aK, b7, b8, b9, aL, e, ca, aM int32
	var cb, aN, cc, i, E, aO, aP, aQ, F, aR, z, cd, ce, cf, aS, cg int32
	var aT, aU, ch, aV, aW, ci, cj, ck, aX, f, cl, aY, R, S, aZ, cm int32
	var cn, A, a0, a1, a2, co, cp, j, G, T, cq, U, V, W, a3, a4 int32
	var a5, X, a6, Y, H, B, cr, cs, a7, ct, cu, cv, a8, cw, a9, p int32
	var q, ba, bb, cx, cy, bc, cz, Z, cA, bd, cB, r, aa, cC, be, bf int32
	var cD, bg, bh, cE, cF, cG, bi, g, cH, cI, bj, cJ, bk, cK, cL, bl int32
	var cM, ab, ac, bm, cN, cO, C, bn, bo, v, cP, cQ, cR, cS, cT, bp int32
	var cU, cV, cW, cX, bq, br, cY, cZ, c0, c1, ad, bs, c2, bt, k, I int32
	var bu, c3, c4, c5, bv, J, bw, bx, by, bz, bA, c6, c7, w, n, bB int32
	var c8, c9, ae, af, da, bC, ag, bD, K, L, db, bE, dc, dd, bF, ah int32
	var bG, ai, aj, bH, de, df, dg, dh, s, di, x, ak, dj, al, dk, bI int32
	var dl, am, an, dm, dn, bJ, do, bK, dp int32
	var bL, dq, N int64
	_, _, _ = cQ, cW, c8
	D = 0
	bM = m.G0
	b = bM - 160
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == D {
		goto v
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if bO&8 == 0 {
		goto w
	}
	ap = 10
x:
	O = 0
	Fn9530(m, ap, h, O, O, O)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
b:
	m.G0 = b + 160
	return
w:
	l = l0 + 48
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bQ != 7 {
		goto y
	}
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	bW = *(*int32)(unsafe.Add(a, uint32(o)+24))
	switch bW {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if h != 1 {
		goto B
	}
C:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if bk&65280 == 0 {
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = cK + 1
	goto b
v:
	ao = 1
	Fn9529(m, ao, -1)
	a = m.M
	bN = m.ExcPending
	if bN == 0 {
		ap = ao
		goto x
	}
a:
	return
y:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aq == 10 {
		goto D
	}
	as = l
	at = aq
E:
	switch at&255 - 2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto M
	case 8, 9, 13, 15:
		goto N
	case 10:
		goto O
	case 11:
		goto P
	case 12:
		goto Q
	case 14:
		goto R
	case 16:
		goto S
	case 17:
		goto T
	default:
		au = 8710982
	}
U:
	c = au
c:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Fn9537(m, 1, 8678550, b+80)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
S:
	au = 8705109
	goto U
G:
	c = 8780740
	goto c
F:
	c = 8800673
	goto c
N:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	c = 8493992
	goto c
R:
	c = 8896023
	goto c
Q:
	c = 8891287
	goto c
K:
	c = 8414685
	goto c
P:
	c = 8839066
	goto c
O:
	c = 8839331
	goto c
M:
	c = 8869551
	goto c
J:
	c = 8758555
	goto c
I:
	c = 8494133
	goto c
H:
	c = 8459864
	goto c
L:
	bS = *(*int32)(unsafe.Add(a, uint32(as)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	c = bU + 16
	goto c
D:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	as = ar + 8
	at = bR
	goto E
A:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aB != 0 {
		goto V
	}
W:
	if h != 1 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto b
z:
	if h != 1 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto b
Z:
	t = l0 - -64
	P = 1
ab:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if bX != 7 {
		goto ac
	}
	aA = P + 1
	if h != aA {
		t = t + 16
		P = aA
		goto ab
	}
	goto aa
ac:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if av == 10 {
		goto ad
	}
	ax = t
	ay = av
ae:
	switch ay&255 - 2 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	case 5:
		goto ak
	case 6:
		goto al
	case 7:
		goto am
	case 8, 9, 13, 15:
		goto an
	case 10:
		goto ao
	case 11:
		goto ap
	case 12:
		goto aq
	case 14:
		goto ar
	case 16:
		goto as
	case 17:
		goto at
	default:
		az = 8710982
	}
au:
	d = az
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn9537(m, P+1, 8678550, b+32)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
as:
	az = 8705109
	goto au
ag:
	d = 8780740
	goto d
af:
	d = 8800673
	goto d
an:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	d = 8493992
	goto d
ar:
	d = 8896023
	goto d
aq:
	d = 8891287
	goto d
ak:
	d = 8414685
	goto d
ap:
	d = 8839066
	goto d
ao:
	d = 8839331
	goto d
am:
	d = 8869551
	goto d
aj:
	d = 8758555
	goto d
ai:
	d = 8494133
	goto d
ah:
	d = 8459864
	goto d
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	d = b1 + 16
	goto d
ad:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	ax = aw + 8
	ay = bY
	goto ae
o:
	aO = 1
	if h != aO {
		goto av
	}
	bb = aO
aw:
	if i == 0 {
		goto l
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cx&64 != 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	bc = cy - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto l
	}
	Fn9443(m, i)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
l:
	if bb == 0 {
		goto ax
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	if bd&65280 == 0 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cB + 1
	goto b
ay:
	aN = Fn11655(m, y)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	i = aN
	E = aN
	goto o
az:
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	i = D
	E = cb
	goto o
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	y = b4
	aC = aB
aA:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(y+8))))
	if aD == 6 {
		goto az
	}
	if aD != 0 {
		goto ay
	}
	aE = aC - 1
	if aE != 0 {
		y = y + (b3<<1&8 ^ 24)
		aC = aE
		goto aA
	}
	goto W
X:
	aF = 2
	if uint32(h) <= uint32(aF) {
		goto aB
	}
	aG = h
aC:
	u = l0 - -64
	Q = 1
aD:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	if b5 != 7 {
		goto aE
	}
	aM = Q + 1
	if aG != aM {
		u = u + 16
		Q = aM
		goto aD
	}
	goto Y
aB:
	aG = aF
	goto aC
aE:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if aH == 10 {
		goto aF
	}
	aJ = u
	aK = aH
aG:
	switch aK&255 - 2 {
	case 0:
		goto aH
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	case 4:
		goto aL
	case 5:
		goto aM
	case 6:
		goto aN
	case 7:
		goto aO
	case 8, 9, 13, 15:
		goto aP
	case 10:
		goto aQ
	case 11:
		goto aR
	case 12:
		goto aS
	case 14:
		goto aT
	case 16:
		goto aU
	case 17:
		goto aV
	default:
		aL = 8710982
	}
aW:
	e = aL
e:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	Fn9537(m, Q+1, 8678550, b+48)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
aU:
	aL = 8705109
	goto aW
aI:
	e = 8780740
	goto e
aH:
	e = 8800673
	goto e
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	e = 8493992
	goto e
aT:
	e = 8896023
	goto e
aS:
	e = 8891287
	goto e
aM:
	e = 8414685
	goto e
aR:
	e = 8839066
	goto e
aQ:
	e = 8839331
	goto e
aO:
	e = 8869551
	goto e
aL:
	e = 8758555
	goto e
aK:
	e = 8494133
	goto e
aJ:
	e = 8459864
	goto e
aN:
	b7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	e = b9 + 16
	goto e
aF:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+16)))
	aJ = aI + 8
	aK = b6
	goto aG
av:
	aP = 2
	if uint32(h) <= uint32(aP) {
		goto aX
	}
	aQ = h
aY:
	F = 1
	aR = D
aZ:
	z = l + F<<4
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if cd != 7 {
		goto a0
	}
	if aR != 0 {
		goto a1
	}
	aY = 1
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aZ == R {
		p = aY
		q = R
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(S)+16))
	A = cn
	a0 = aZ
a2:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(A+8))))
	if a1 != 6 {
		goto a3
	}
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	j = 0
	G = cp
a4:
	if E != G {
		goto a5
	}
a6:
	H = 1
	B = 0
	if j == B {
		p = B
		q = H
		goto h
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cr&64 != 0 {
		p = B
		q = H
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = cs - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		p = B
		q = H
		goto h
	}
	Fn9443(m, j)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	p = B
	q = H
h:
	ba = F + 1
	if ba != aQ {
		F = ba
		aR = q
		goto aZ
	}
	bb = p
	goto aw
aX:
	aQ = aP
	goto aY
a0:
	if i == 0 {
		goto m
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ce&64 != 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = cf - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto m
	}
	Fn9443(m, i)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
m:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aT == 10 {
		goto a7
	}
	aV = z
	aW = aT
a8:
	switch aW&255 - 2 {
	case 0:
		goto a9
	case 1:
		goto ba
	case 2:
		goto bb
	case 3:
		goto bc
	case 4:
		goto bd
	case 5:
		goto be
	case 6:
		goto bf
	case 7:
		goto bg
	case 8, 9, 13, 15:
		goto bh
	case 10:
		goto bi
	case 11:
		goto bj
	case 12:
		goto bk
	case 14:
		goto bl
	case 16:
		goto bm
	case 17:
		goto bn
	default:
		aX = 8710982
	}
bo:
	f = aX
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	Fn9537(m, F+1, 8678550, b - -64)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
bm:
	aX = 8705109
	goto bo
ba:
	f = 8780740
	goto f
a9:
	f = 8800673
	goto f
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	f = 8493992
	goto f
bl:
	f = 8896023
	goto f
bk:
	f = 8891287
	goto f
be:
	f = 8414685
	goto f
bj:
	f = 8839066
	goto f
bi:
	f = 8839331
	goto f
bg:
	f = 8869551
	goto f
bd:
	f = 8758555
	goto f
bc:
	f = 8494133
	goto f
bb:
	f = 8459864
	goto f
bf:
	ci = *(*int32)(unsafe.Add(a, uint32(aV)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	f = ck + 16
	goto f
a7:
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+16)))
	aV = aU + 8
	aW = ch
	goto a8
a1:
	p = 0
	q = 1
	goto h
bp:
	p = aY
	q = R
	goto h
i:
	a9 = a0 - 1
	if a9 != 0 {
		A = A + (cm<<1&8 ^ 24)
		a0 = a9
		goto a2
	}
	goto bp
p:
	if j == 0 {
		goto i
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cu&64 != 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = cv - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto i
	}
	Fn9443(m, j)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto i
a3:
	if a1 == 0 {
		goto i
	}
	a2 = Fn11655(m, A)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	j = a2
	G = a2
	goto a4
a5:
	T = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if T != cq {
		goto p
	}
	U = 0
	if T == U {
		Y = U
		goto q
	}
	V = E + 16
	W = G + 16
	a3 = T
bq:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if a4 == a5 {
		goto br
	}
	Y = a4 - a5
q:
	if Y != 0 {
		goto p
	}
	goto a6
br:
	X = 1
	a6 = a3 - X
	if a6 != 0 {
		V = V + X
		W = W + X
		a3 = a6
		goto bq
	}
	Y = U
	goto q
ax:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto b
bs:
	if 33554432 <= uint64(N) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bl = 0
	Fn11260(m, b+116, base.I32_wrap_i64(N), bl, bl)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ab = 1
bu:
	ac = *(*int32)(unsafe.Add(a, uint32(l+ab<<4)))
	bm = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if bm != 0 {
		goto bv
	}
bw:
	br = ab + 1
	if br != h {
		ab = br
		goto bu
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+24))
	c0 = Fn11264(m, cZ)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c0
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	bs = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if bs != 0 {
		goto bx
	}
by:
	Fn11320(m, b+116)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto b
B:
	r = l0 - -64
	aa = 1
	bL = 0
bz:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if cC != 7 {
		goto bA
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(cI)+24)))
	N = bL + dq
	bj = aa + 1
	if h != bj {
		r = r + 16
		aa = bj
		bL = N
		goto bz
	}
	if N != 0 {
		goto bs
	}
	goto C
bA:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if be == 10 {
		goto bB
	}
	bg = r
	bh = be
bC:
	switch bh&255 - 2 {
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
	case 7:
		goto bK
	case 8, 9, 13, 15:
		goto bL
	case 10:
		goto bM
	case 11:
		goto bN
	case 12:
		goto bO
	case 14:
		goto bP
	case 16:
		goto bQ
	case 17:
		goto bR
	default:
		bi = 8710982
	}
bS:
	g = bi
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn9537(m, aa+1, 8678550, b+16)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
bQ:
	bi = 8705109
	goto bS
bE:
	g = 8780740
	goto g
bD:
	g = 8800673
	goto g
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	g = 8493992
	goto g
bP:
	g = 8896023
	goto g
bO:
	g = 8891287
	goto g
bI:
	g = 8414685
	goto g
bN:
	g = 8839066
	goto g
bM:
	g = 8839331
	goto g
bK:
	g = 8869551
	goto g
bH:
	g = 8758555
	goto g
bG:
	g = 8494133
	goto g
bF:
	g = 8459864
	goto g
bJ:
	cE = *(*int32)(unsafe.Add(a, uint32(bg)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	g = cG + 16
	goto g
bB:
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+16)))
	bg = bf + 8
	bh = cD
	goto bC
bt:
	*(*int32)(unsafe.Add(a, uint32(b))) = 33554432
	Fn11878(m, 0, 8431914, b)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
bv:
	cN = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	C = cO
	bn = bm
bT:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(C+8))))
	if bo != 6 {
		goto bU
	}
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	cW = Fn11291(m, b+116, cV, b+96)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
j:
	bq = bn - 1
	if bq != 0 {
		C = C + (cN<<1&8 ^ 24)
		bn = bq
		goto bT
	}
	goto bw
bU:
	if bo == 0 {
		goto j
	}
	v = Fn11655(m, C)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = Fn11291(m, b+116, v, b+96)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cS&64 != 0 {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	bp = cT - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto j
	}
	Fn9443(m, v)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto j
bx:
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	bt = bs
	k = c2
	I = 0
	bu = D
bV:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if c3&4 != 0 {
		goto bW
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bv = I
	J = c4
	bw = c5
	bx = k + 24
bX:
	by = b + 116
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bz != 6 {
		goto bY
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(k)))
	w = 0
	n = c7
bZ:
	bB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bB == 0 {
		goto b0
	}
	ae = bB
b1:
	af = *(*int32)(unsafe.Add(a, uint32(by)+16))
	da = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(af+(da|ae)<<2)))
	if bC == -1 {
		goto b2
	}
	ag = bC + af
	bD = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if bD == n {
		ai = ag
		goto r
	}
	K = ag
	L = bD
b3:
	db = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if db != ae {
		goto n
	}
	if L == 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bE != dc {
		goto n
	}
	dd = Fn28009(m, L+16, n+16, bE)
	a = m.M
	if dd == 0 {
		ai = K
		goto r
	}
n:
	bF = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bF == -1 {
		goto b4
	}
	ah = bF + af
	bG = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if bG != n {
		K = ah
		L = bG
		goto b3
	}
	ai = ah
r:
	aj = ai
s:
	if aj == 0 {
		goto b5
	}
b6:
	if w == 0 {
		goto k
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if dm&64 != 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(w)))
	bJ = dn - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = bJ
	if bJ != 0 {
		goto k
	}
	Fn9443(m, w)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
k:
	bK = bt - 1
	if bK != 0 {
		bt = bK
		k = bx
		I = bv
		bu = J
		goto bV
	}
	goto by
bW:
	bv = I + 1
	J = bu
	bw = I
	bx = k + 16
	goto bX
bY:
	if bz == 0 {
		goto k
	}
	bA = Fn11655(m, k)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	w = bA
	n = bA
	goto bZ
b0:
	c8 = Fn11774(m, n)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ae = c9
	goto b1
b2:
	aj = 0
	goto s
b4:
	aj = 0
	goto s
b5:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J != 0 {
		goto b7
	}
	dg = Fn11307(m, bH, bw, k)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	s = dg
b8:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if di == 0 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if dj != 10 {
		goto b9
	}
	if ak != 1 {
		goto ca
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if bI&65280 == 0 {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(al)))
	am = dl
	an = al
u:
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
t:
	goto b6
b7:
	de = Fn11292(m, bH, J, k)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	s = de
	goto b8
b9:
	am = ak
	an = x
	goto u
ca:
	am = ak
	an = x
	goto u
}
func Fn8273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, E, q, au, av, aw, ax, ay, r, f, F, s, az, aA, aB int32
	var aC, aD, t, c, G, K, aE, aF, H, d, aG, L, N, aH, O, aI int32
	var P, I, aJ, aK, aL, aM, aN, Q, aO, aP, R, aQ, S, aR, h, aS int32
	var T, aT, i, aU, aV, j, aW, B, aX, U, V, x, aY, aZ, C, a0 int32
	var y, k, a1, a2, l, a3, a4, W, X, z, a5, a6, a7, a8, a9, ba int32
	var Y, g, bb, Z, bc, bd, D, be, n, bf, aa, bg, ab, ac, u, bh int32
	var bi, ad, ae, bj, bk, af, bl, ag, bm, bn, ah, bo, ai, bp, aj, bq int32
	var ak, br, al, bs, A, bt, o, bu, am, bv, an, ao, v, bw, bx, ap int32
	var by, aq, bz, bA, bB, e, bC, bD, ar, as, p, J, bE, w int32
	_, _, _, _ = aX, a4, bg, bv
	at = m.G0
	b = at - 16
	m.G0 = b
	E = 2
	if l0 == 0 {
		w = E
		goto f
	}
	if l1 == 0 {
		w = E
		goto f
	}
	if l2 == 0 {
		w = E
		goto f
	}
	if l3 == 0 {
		goto n
	}
	q = 0
	if l3 == q {
		r = q
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)))
	if au == 0 {
		r = q
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if av == 0 {
		r = q
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw == 0 {
		r = q
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if ax == 0 {
		r = q
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	r = base.B2i32(ay != 0)
g:
	if r == 1 {
		f = l3
		goto j
	}
	w = 10
f:
	m.G0 = b + 16
	return w
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	F = 2
	if b == 0 {
		p = F
		goto e
	}
	if l1 == 0 {
		p = F
		goto e
	}
	if l2 == 0 {
		p = F
		goto e
	}
	if f == 0 {
		goto o
	}
	s = 0
	if f == s {
		t = s
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az == 0 {
		t = s
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aA == 0 {
		t = s
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aB == 0 {
		t = s
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aC == 0 {
		t = s
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = base.B2i32(aD != 0)
h:
	if t != 1 {
		p = 10
		goto e
	}
	c = f
p:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K != 0 {
		goto q
	}
r:
	if uint32(l2) <= uint32(l1) {
		p = G
		goto e
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch aE - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 31, 62, 93:
		goto s
	default:
	case 4:
		goto t
	case 14:
		goto u
	case 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89:
		goto v
	}
	ak = Fn8270(m, b, l1, l2, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
	e = ak
c:
	if e == l2 {
		p = G
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn8272(m, bC, c)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	if uint32(e) < uint32(l2) {
		goto w
	}
	as = l2
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	p = ar
e:
	J = p
y:
	if J == 0 {
		goto z
	}
	Fn8272(m, l0, f)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	w = J
	goto f
n:
	f = 25491344
	goto j
o:
	c = 25491344
	goto p
q:
	base.MemoryFill(m, K, int32(0), int32(84))
	goto r
b:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(l2) < uint32(bA) {
		goto A
	}
B:
	bB = *(*int32)(unsafe.Add(a, uint32(b+4)))
	J = bB
	goto y
k:
	Fn8272(m, aq, c)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 3
	goto b
i:
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = by
	goto k
l:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, 16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if o == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, _consts[95]))
	bv = base.B2i32(A == l1)
	if A == l1 {
		goto C
	}
	an = A
D:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = an
	if A == l1 {
		goto E
	}
	ao = l1
F:
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+48))
	if bw == 0 {
		goto G
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v)+52))
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = o
H:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	if l2 == ap {
		goto b
	}
	e = l2
	goto c
I:
	al = Fn8266(m, b, d+1, l2, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	e = al
	goto c
u:
	ai = Fn8271(m, b, l1+1, l2, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	aj = Fn8270(m, b, ai, l2, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if aj == 0 {
		goto b
	}
	e = aj
	goto c
t:
	ag = Fn8265(m, b, l1, l2, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = l1
	ah = Fn8266(m, b, ag, l2, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
	e = ah
	goto c
s:
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = l1
	af = Fn8266(m, b, l1+1, l2, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	e = af
	goto c
v:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = l1
	H = l1 + 1
	if uint32(l2) <= uint32(H) {
		A = H
		goto l
	}
	d = H
J:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aG - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 11, 26, 28, 31, 62, 93:
		goto I
	default:
	case 4:
		goto K
	case 10, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89:
		goto L
	case 14:
		goto M
	case 25:
		goto N
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, 16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if n == 0 {
		ad = 0
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, _consts[95]))
	bg = base.B2i32(d == D)
	if d == D {
		goto P
	}
	ab = d
Q:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ab
	if d == D {
		goto R
	}
	ac = D
S:
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if bh == 0 {
		goto T
	}
	bi = *(*int32)(unsafe.Add(a, uint32(u)+52))
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = n
U:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	ad = 1
O:
	if ad == 0 {
		goto i
	}
	ae = Fn8270(m, b, d, l2, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	e = ae
	goto c
N:
	h = d + 1
	if uint32(l2) <= uint32(h) {
		g = l2
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch aS - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto V
	default:
		Y = h
	case 14:
		goto W
	}
X:
	g = Y
d:
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = d
	if g == 0 {
		goto b
	}
	Z = Fn8270(m, b, g, l2, c)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
	e = Z
	goto c
M:
	P = d + 1
	I = Fn8267(m, b, P, l2, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = Fn8268(m, b, aL, d, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if aM == 0 {
		aq = Q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	aO = Fn8268(m, b, P, I, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto i
	}
	R = Fn8269(m, b, I, l2, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	S = Fn8270(m, b, R, l2, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	e = S
	goto c
K:
	N = Fn8265(m, b, d, l2, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	O = Fn8266(m, b, N, l2, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	e = O
	goto c
Y:
	A = l2
	goto l
L:
	L = d + 1
	if L != l2 {
		d = L
		goto J
	}
	goto Y
a:
	return 0
W:
	a9 = Fn8271(m, b, d+2, l2, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Y = a9
	goto X
V:
	T = Fn8277(m, b, h, l2, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if T == 0 {
		g = 0
		goto d
	}
	i = Fn8267(m, b, T, l2, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if i == 0 {
		g = 0
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, 16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if j == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, _consts[95]))
	aX = base.B2i32(h == i)
	if h == i {
		goto Z
	}
	U = i
aa:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = U
	if h == i {
		goto ab
	}
	V = h
ac:
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = *(*int32)(unsafe.Add(a, uint32(x)+48))
	if aY == 0 {
		goto ad
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+52))
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = j
ae:
	if uint32(l2) <= uint32(i) {
		g = l2
		goto d
	}
	C = i
af:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if a0 != 47 {
		g = C
		goto d
	}
	y = C + 1
	k = Fn8267(m, b, y, l2, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if k == 0 {
		g = 0
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, 16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if l == 0 {
		goto m
	}
	a4 = base.B2i32(y == k)
	if y == k {
		goto ag
	}
	W = k
ah:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = W
	if y == k {
		goto ai
	}
	X = y
aj:
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if a5 == 0 {
		goto ak
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+52))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = l
al:
	if uint32(k) < uint32(l2) {
		C = k
		goto af
	}
	g = l2
	goto d
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn8272(m, a7, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 3
	g = 0
	goto d
Z:
	U = B
	goto aa
ab:
	V = B
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = j
	goto ae
ag:
	W = B
	goto ah
ai:
	X = B
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = l
	goto al
P:
	ab = aa
	goto Q
R:
	ac = aa
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = n
	goto U
C:
	an = am
	goto D
E:
	ao = am
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = o
	goto H
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	goto B
w:
	as = e
	goto x
z:
	w = 0
	goto f
}
func Fn11867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, ad, b, x, d, h, ae, l, n, o, af, y, z, A, ag, e int32
	var ah, ai, aj, ak, al, B, C, D, f, p, E, am, an, F, q, i int32
	var j, ao, ap, G, r, aq, H, g, I, ar, J, as, at, K, au, av int32
	var aw, ax, ay, az, L, aA, aB, aC, aD, aE, aF, aG, aH, aI, N, aJ int32
	var aK, aL, aM, O, aN, aO, s, aP, aQ, P, aR, aS, Q, aT, R, S int32
	var aU, T, aV, t, u, U, V, W, aW, aX, v, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var w, X, bj, Y, bk, bl int32
	var k, bm, bn, Z, bo, aa, ab, ac, bp, bq, br int64
	_, _, _, _, _, _, _, _ = af, au, aw, aP, aR, aW, aY, aZ
	c = 0
	k = 0
	ad = m.G0
	b = ad - 112
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, _consts[96]))
	if x != 0 {
		goto n
	}
	d = l0 & 30719
	h = l0 & 4437
	if h == 0 {
		goto o
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	n = *(*int32)(unsafe.Add(a, _consts[64]))
	if n != 0 {
		goto p
	}
	if l&1 == 0 {
		i = c
		j = c
		goto e
	}
j:
	e = Fn9463(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ai&64 == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if ak&64 == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	B = *(*int32)(unsafe.Add(a, _consts[63]))
	C = *(*int32)(unsafe.Add(a, _consts[64]))
	D = C + 1
	f = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(f) < uint32(D) {
		goto u
	}
	F = B
	q = C
v:
	*(*int32)(unsafe.Add(a, _consts[64])) = D
	*(*int32)(unsafe.Add(a, uint32(F+q<<2))) = e
	if h == 0 {
		goto c
	}
	i = q
	j = f
e:
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if ao == 1 {
		goto w
	}
x:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = G
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	if r == G {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, _consts[101]))
	if aq == 2 {
		goto k
	}
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[25]))
	if H == 0 {
		goto f
	}
	g = H
y:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I != 0 {
		goto z
	}
A:
	J = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if J != 0 {
		g = J
		goto y
	}
f:
	au = Fn9983(m, r, 2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
b:
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if aC == 1 {
		goto B
	}
C:
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if aE == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, _consts[104]))
	if aF&d == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, _consts[105]))
	if aG == 0 {
		goto D
	}
l:
	aH = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[aH].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
g:
	if d != 4 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[25]))
	if w == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if X == 0 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bj == 1 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if bk != 73 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if bl == 1 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[107])) = 255
c:
	m.G0 = b + 112
	return
n:
	*(*int32)(unsafe.Add(a, _consts[96])) = x + 1
	goto c
o:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if ae != 0 {
		goto j
	}
	i = c
	j = c
	goto e
p:
	o = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = o
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(o)
	af = 25638560
	y = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = o
	z = *(*int32)(unsafe.Add(a, _consts[98]))
	A = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn11868(m, n, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = A
	*(*int32)(unsafe.Add(a, _consts[98])) = z
	*(*int32)(unsafe.Add(a, _consts[64])) = n
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(l)
	*(*int32)(unsafe.Add(a, _consts[104])) = y
	if l&1 != 0 {
		goto j
	}
	i = y
	j = z
	goto e
a:
	return
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj + 1
	goto r
s:
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = al + 1
	goto t
u:
	if f != 0 {
		goto E
	}
	p = 2
F:
	E = Fn9491(m, B, p<<2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = p
	*(*int32)(unsafe.Add(a, _consts[63])) = E
	an = *(*int32)(unsafe.Add(a, _consts[64]))
	F = E
	q = an
	goto v
E:
	p = int32(uint32(f)>>1) + f
	goto F
w:
	Fn11805(m, 25638328)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto x
k:
	if h == 0 {
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if ay&1 == 0 {
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if az&1 == 0 {
		goto b
	}
	L = 0
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	Fn9806(m, 25638328, L, aA<<1&2, L)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
G:
	aw = Fn9983(m, r, 2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	goto b
H:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+24)))
	if at != 149 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[110]))
	if K != 0 {
		goto G
	}
	goto f
z:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ar != 1 {
		goto H
	}
	goto A
B:
	Fn11617(m, d, l1, l2, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto C
D:
	if base.I32_popcnt(d) != 1 {
		goto h
	}
	N = base.I32_ctz(d)
	if 7 < uint32(N) {
		goto h
	}
	if int32(1)<<(uint(N)%32)&245 == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[aJ].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if aL&64 == 0 {
		goto I
	}
	O = 6
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	if l1 == 0 {
		s = 1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aN&64 != 0 {
		s = 6
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aO + 1
	s = 262
m:
	aP = 25638576
	aQ = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	bm = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	P = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if P != 1 {
		goto K
	}
	aR = 25637632
	aS = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = 0
	Q = *(*int32)(unsafe.Add(a, _consts[114]))
	if Q != 0 {
		goto L
	}
	R = c
	Z = k
M:
	S = *(*int32)(unsafe.Add(a, _consts[115]))
	if S != 0 {
		goto N
	}
	T = c
	aa = k
O:
	aV = 0
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(aV)
	t = S
	u = Q
	U = aS
	V = R
	W = T
	ab = Z
	ac = aa
P:
	aW = 25639308
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	v = 0
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(v)
	aY = 25639312
	bp = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	aZ = 25639320
	a0 = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = v
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	a1 = Fn10036(m, v, b+16, b+32, 4, b+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(aX)
	bq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, _consts[64])) = bq
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[63])) = a3
	if a1 == 0 {
		goto Q
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[26]))
	if a8 != 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[a9].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
i:
	if P != 0 {
		goto R
	}
S:
	Fn11805(m, b+80)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn11805(m, b - -64)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if bg == 0 {
		goto T
	}
	Fn11805(m, b+16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto g
I:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aM + 1
	O = 262
	goto J
K:
	t = i
	u = j
	U = 0
	V = c
	W = c
	ab = k
	ac = k
	goto P
L:
	bn = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[117])) = 0
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	aT = *(*int32)(unsafe.Add(a, _consts[118]))
	R = aT
	Z = bn
	goto M
N:
	bo = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[120])) = 0
	*(*int64)(unsafe.Add(a, _consts[115])) = 0
	aU = *(*int32)(unsafe.Add(a, _consts[121]))
	T = aU
	aa = bo
	goto O
Q:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	switch a4 {
	case 0:
		goto i
	default:
	case 2:
		goto U
	}
V:
	Fn11805(m, b+32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto i
U:
	a5 = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[a5].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto V
R:
	*(*int32)(unsafe.Add(a, _consts[113])) = U
	if u != 0 {
		goto W
	}
X:
	if t != 0 {
		goto Y
	}
Z:
	bd = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(bd)
	goto S
W:
	Fn11759(m, 25637616)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[116])) = ab
	*(*int32)(unsafe.Add(a, _consts[114])) = u
	*(*int32)(unsafe.Add(a, _consts[118])) = V
	goto X
Y:
	Fn11759(m, 25637908)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[119])) = ac
	*(*int32)(unsafe.Add(a, _consts[115])) = t
	*(*int32)(unsafe.Add(a, _consts[121])) = W
	goto Z
T:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, _consts[103])) = bh
	br = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[111])) = br
	goto g
}
func Fn12485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, bm, k, bn, R, d, bo, A, j, h, e, b, aL, aM, aN, aO int32
	var bp, bq, br, bs, I, J, S, s, aP, T, aj, aQ, aR, bt, bu, K int32
	var ak, U, al, aS, aT, am, aU, aV, aW, an, B, ao, aX, aY, n, bv int32
	var aZ, a0, a1, bw, a2, a3, a4, bx, g, by, bz, bA, bB, bC, a5, bD int32
	var bE, ap, q, bF, bG, bH, L, N, a6, a7, bI, bJ, bK, a8, bL, c int32
	var bM, a9, bN, bO, ba, bb, bP, bQ, bR, aq, V, W, X, bS, bT, bc int32
	var bd, be, C, D, O, o, l, E, bU, ar, as, at, P, bV, bW, bX int32
	var bY, Y, Z, bf, bZ, b0, b1, aa, Q, ab, ac, au, av, aw, ax, ay int32
	var t, F, G, u, b2, b3, v, r, bg, b4, b5, az, bh, b6, b7, aA int32
	var aB, ad, b8, f, b9, bi, ca, cb, cc, cd, ce, cf, bj, cg, i, ch int32
	var bk, ci, cj, ck, cl, cm, aC, aD, aE, aF, aG, cn, H, aH, aI, aJ int32
	var bl, co, cp, cq, w, cr, aK, cs, ct, cu, ae, af, ag, cv, ah, ai int32
	var x, y, z int64
	_, _ = bt, bU
	p = 0
	bm = m.G0
	k = bm - 16
	m.G0 = k
	if l2 == p {
		H = l1
		aH = p
		aI = p
		aJ = k
		goto o
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bn == 0 {
		H = l1
		aH = p
		aI = p
		aJ = k
		goto o
	}
	R = -1
	d = Fn12199(m, 50)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if d == 0 {
		ah = k
		ai = R
		goto g
	}
	if l3 != 0 {
		goto H
	}
	bh = -1
	if d == 0 {
		aA = bh
		goto p
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if b6&3 != 0 {
		aA = bh
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = base.B2i32(b7 == 0)
p:
	if aA != 0 {
		goto q
	}
	aB = p
	ad = 0
I:
	b8 = *(*int32)(unsafe.Add(a, _consts[122]))
	f = m.T0[b8].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if f == 0 {
		w = aB
		goto b
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(f))) = y
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bi
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 23249744
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 3
	ca = *(*int32)(unsafe.Add(a, _consts[123]))
	if ca == bi {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, _consts[124]))
	if cb == 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, _consts[124]))
	m.T0[cc].(func(*base.Module, int32))(m, f)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = l0
	ce = Fn12201(m, d)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ce
	if ad == 0 {
		aC = f
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = f
	aD = l1
	aE = f
	aF = aB
	aG = k
t:
	Fn12202(m, d)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	H = aD
	aH = aE
	aI = aF
	aJ = aG
o:
	if H != 0 {
		goto J
	}
K:
	ah = aJ
	ai = 0
g:
	m.G0 = ah + 16
	return ai
h:
	if ae == 0 {
		ah = af
		ai = ag
		goto g
	}
	Fn12482(m, ae)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ah = af
	ai = ag
	goto g
i:
	Fn12202(m, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[ct].(func(*base.Module, int32))(m, n)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ae = aK
	af = k
	ag = R
	goto h
b:
	Fn12202(m, d)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ae = w
	af = k
	ag = R
	goto h
L:
	Fn12477(m, i)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn12202(m, d)
	a = m.M
	cq = m.ExcPending
	if cq == 0 {
		ae = bj
		af = k
		ag = R
		goto h
	}
a:
	return 0
s:
	aD = l1
	aE = aC
	aF = aC
	aG = k
	goto t
q:
	bj = 0
	cg = *(*int32)(unsafe.Add(a, _consts[122]))
	i = m.T0[cg].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if i == 0 {
		w = bj
		goto b
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(i))) = z
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 23249744
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 3
	bk = Fn12689(m, 9357320)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = bk
	if bk == 0 {
		goto L
	}
	cj = *(*int32)(unsafe.Add(a, _consts[123]))
	if cj == 0 {
		goto u
	}
	ck = *(*int32)(unsafe.Add(a, _consts[124]))
	if ck == 0 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, _consts[124]))
	m.T0[cl].(func(*base.Module, int32))(m, i)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = l0
	aC = i
	goto s
M:
	if r != 0 {
		aD = l1
		aE = v
		aF = r
		aG = k
		goto t
	}
	goto q
H:
	A = l2
	j = l3
	h = l2
	e = p
	b = p
v:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aL != 38 {
		goto N
	}
	if A != h {
		goto O
	}
P:
	if 3 <= uint32(j) {
		goto Q
	}
	bt = base.B2i32(j == 1)
	if j == 1 {
		v = e
		r = b
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bu != 35 {
		goto R
	}
	if j == 2 {
		v = e
		r = b
		goto c
	}
S:
	K = h + 2
	ak = 0
	U = j - 3
T:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if al == 59 {
		goto U
	}
	if 9 < uint32((al-48)&255) {
		goto V
	}
	aS = 1114112
	aT = ak*10 + al - 48
	if aS <= aT {
		goto W
	}
	am = aT
X:
	aU = 1
	aV = U - aU
	if aV != -1 {
		K = K + aU
		ak = am
		U = aV
		goto T
	}
	C = j + h
	D = am
	O = 0
j:
	if D == 0 {
		aa = O
		Q = C
		ab = e
		ac = b
		goto e
	}
	o = k + 6
	if 1114111 < D {
		goto Y
	}
	l = D
Z:
	E = 0
	if o == E {
		Y = E
		goto k
	}
	if l < 0 {
		Y = E
		goto k
	}
	if 128 <= uint32(l) {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(l)
	Y = 1
k:
	Z = Y
l:
	bf = k + 6
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+bf))) = uint8(bZ)
	b0 = Fn12213(m, d, bf)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		au = C
		av = O
		aw = C
		ax = e
		ay = b
		goto w
	}
	w = b
	goto b
c:
	bg = -1
	if d == 0 {
		az = bg
		goto x
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if b4&3 != 0 {
		az = bg
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = base.B2i32(b5 == 0)
x:
	if az != 0 {
		goto M
	}
	aB = r
	ad = v
	goto I
d:
	if t == F {
		v = G
		r = u
		goto c
	}
	b2 = Fn12212(m, d, t, F-t)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		w = u
		goto b
	}
	v = G
	r = u
	goto c
ab:
	t = an
	F = ao + 1
	G = e
	u = b
	goto d
N:
	if aL == 0 {
		t = A
		F = h
		G = e
		u = b
		goto d
	}
	aM = 1
	aN = h + aM
	aO = j - aM
	if aO != 0 {
		j = aO
		h = aN
		goto v
	}
	t = A
	F = aN
	G = e
	u = b
	goto d
O:
	bp = Fn12212(m, d, A, h-A)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		w = b
		goto b
	}
	goto P
w:
	if av != 0 {
		A = au
		j = av
		h = aw
		e = ax
		b = ay
		goto v
	}
	t = au
	F = aw
	G = ax
	u = ay
	goto d
e:
	au = Q
	av = aa
	aw = Q
	ax = ab
	ay = ac
	goto w
V:
	aa = U + 1
	Q = K
	ab = e
	ac = b
	goto e
ac:
	aa = S + 1
	Q = I
	ab = e
	ac = b
	goto e
ad:
	C = I + 1
	D = J
	O = S
	goto j
y:
	aW = 1
	an = h + aW
	B = 0
ae:
	ao = h + B
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ao+1))))
	if aX == 0 {
		goto ab
	}
	if aX == 59 {
		goto af
	}
	aY = B + 1
	if j-aW != aY {
		B = aY
		goto ae
	}
	t = an
	F = j + h
	G = e
	u = b
	goto d
R:
	if j == 1 {
		v = e
		r = b
		goto c
	}
	goto y
Q:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if br != 35 {
		goto y
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if bs != 120 {
		goto S
	}
	if j == 3 {
		v = e
		r = b
		goto c
	}
	I = h + 3
	J = 0
	S = j - 4
ag:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if s == 59 {
		goto ad
	}
	aP = 48
	if uint32((s-aP)&255) <= 9 {
		T = s + J<<4 - aP
		goto z
	}
	if uint32((s-97)&255) <= 5 {
		T = J<<4 + s - 87
		goto z
	}
	if 5 < uint32((s-65)&255) {
		goto ac
	}
	T = J<<4 + s - 55
z:
	if 1114112 <= T {
		goto ah
	}
	aj = T
ai:
	aQ = 1
	aR = S - aQ
	if aR != -1 {
		I = I + aQ
		J = aj
		S = aR
		goto ag
	}
	C = j + h
	D = aj
	O = 0
	goto j
ah:
	aj = 1114112
	goto ai
U:
	C = K + 1
	D = ak
	O = U
	goto j
W:
	am = aS
	goto X
af:
	if B != 0 {
		goto aj
	}
	bc = e
	bd = b
ak:
	be = 2
	aa = j - B - be
	Q = ao + be
	ab = bc
	ac = bd
	goto e
aj:
	n = Fn12688(m, an, B)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if n == 0 {
		w = b
		goto b
	}
	if l0 == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aZ == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+48))
	if a0 == 0 {
		goto A
	}
	a1 = Fn12297(m, a0, n)
	a = m.M
	if a1 != 0 {
		g = a1
		goto B
	}
A:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bw == 1 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if a2 == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+48))
	if a3 == 0 {
		goto f
	}
	a4 = Fn12297(m, a3, n)
	a = m.M
	if a4 != 0 {
		g = a4
		goto B
	}
f:
	bx = Fn12234(m, n)
	a = m.M
	g = bx
B:
	if g != 0 {
		goto al
	}
am:
	a5 = -1
	if d == 0 {
		ap = a5
		goto C
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if bD&3 != 0 {
		ap = a5
		goto C
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = base.B2i32(bE == 0)
C:
	if ap != 0 {
		goto an
	}
	q = Fn12486(m, l0, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if q == 0 {
		aK = b
		goto i
	}
	bG = Fn12201(m, d)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = bG
	if e == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	L = q
	N = b
D:
	if g == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if a6&1 != 0 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if a7 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = a6 | 8
	bI = Fn12485(m, l0, g, a7, -1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)+72))
	a8 = bK & -9
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = a8
	if bI < 0 {
		aK = N
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = a8 | 1
m:
	bL = *(*int32)(unsafe.Add(a, _consts[122]))
	c = m.T0[bL].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if c != 0 {
		goto ap
	}
	ba = n
	bb = 25498400
aq:
	bP = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.T0[bP].(func(*base.Module, int32))(m, ba)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
E:
	if c == 0 {
		w = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	if g != 0 {
		goto ar
	}
as:
	aq = 0
	if L == aq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = c
	V = aq
	W = c
	X = N
n:
	bS = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[bS].(func(*base.Module, int32))(m, V)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bc = W
	bd = X
	goto ak
al:
	by = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if by == 6 {
		goto au
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+72)))
	if bC&8 != 0 {
		V = n
		W = e
		X = b
		goto n
	}
	goto am
au:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bA = Fn12213(m, d, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		V = n
		W = e
		X = b
		goto n
	}
	aK = b
	goto i
an:
	L = e
	N = b
	goto D
ao:
	L = q
	N = q
	goto D
ap:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	bN = *(*int32)(unsafe.Add(a, _consts[123]))
	if bN == a9 {
		goto E
	}
	bO = *(*int32)(unsafe.Add(a, _consts[124]))
	if bO == 0 {
		goto E
	}
	ba = c
	bb = 25697604
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	bR = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bR
	goto as
at:
	V = aq
	W = c
	X = c
	goto n
Y:
	l = 65533
	goto Z
aa:
	bU = base.B2i32(uint32(l) < 2048)
	if uint32(l) < 2048 {
		goto av
	}
	if uint32(l) < 65536 {
		goto aw
	}
	if 1114111 < uint32(l) {
		Y = E
		goto k
	}
	ar = 1
	as = 240
	at = 18
	P = 12
F:
	bV = as | int32(uint32(l)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bV)
	bW = int32(uint32(l)>>(uint(P)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(bW)
	if uint32(l) < 2048 {
		goto ax
	}
	bX = int32(uint32(l)>>(uint(P-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(bX)
	if ar == 0 {
		goto ay
	}
	bY = int32(uint32(l)>>(uint(P-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(bY)
	Z = k + 10 - o
	goto l
av:
	ar = E
	as = 192
	at = 6
	P = 0
	goto F
aw:
	ar = E
	as = 224
	at = 12
	P = 6
	goto F
ax:
	Z = k + 8 - o
	goto l
ay:
	Z = k + 9 - o
	goto l
J:
	bl = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bl != 0 {
		goto az
	}
G:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aI
	goto K
az:
	Fn12482(m, bl)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto G
	goto G
}
func Fn12851(m *base.Module, l0 int32) {
	a := m.M
	var aw, bw, W, r, c, bx, d, by, ax, B, bz, C, bA, bB, ay, az int32
	var X, bC, bD, aA, bE, D, aB, Y, aC, aD, bF, E, aE, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, Z, aF, bO, aa, aG, bP, bQ, aH, bR, bS, b int32
	var aI, bT, aJ, F, aK, ab, G, s, bU, aL, bV, bW, aM, bX, bY, bZ int32
	var b0, aN, b1, g, ac, aO, ad, i, b2, H, e, ae, b3, af, aP, t int32
	var u, b4, I, b5, ag, J, b6, aQ, b7, b8, aR, b9, ca, cb, j, cc int32
	var aS, aT, ah, ai, aU, cd, aV, aW, ce, cf, K, aX, cg, ch, k, l int32
	var aY, n, v, L, ci, aj, aZ, ak, al, N, a0, a1, f, a2, cj, ck int32
	var a3, cl, cm, cn, a4, co, am, a5, O, cp, cq, cr, a6, h, w, a7 int32
	var a8, a9, o, ba, bb, bc, bd, be, an, bf, ao, bg, bh, bi, x, p int32
	var ap, aq, bj, P, ar, bk, cs, y, bl, z, bm, ct, cu, Q, cv, q int32
	var bn, R, as, bo, at, cw, bp, S, bq, T, br, au, U, A, cx, bs int32
	var cy, cz, bt, cA, cB, cC, cD, bu, cE, V, av, bv int32
	aw = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bw == aw {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if W <= 0 {
		L = W
		goto g
	}
	r = aw
	c = W
t:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(bx+r<<2)))
	if d == 0 {
		b = c
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if by != 1 {
		b = c
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	switch ax - 2 {
	case 0, 3:
		b = c
		goto a
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if bz != 0 {
		b = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C < 0 {
		b = c
		goto a
	}
	if r == C {
		b = c
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 0 <= bA {
		b = c
		goto a
	}
	if ax == 1 {
		b = c
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if 0 <= bB {
		b = c
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ay <= 0 {
		goto m
	}
	az = ay
	X = 0
u:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aA = 2
	bE = *(*int32)(unsafe.Add(a, uint32(bD+X<<(uint(aA)%32))))
	D = *(*int32)(unsafe.Add(a, uint32(bC+bE<<(uint(aA)%32))))
	aB = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if 0 < aB {
		goto v
	}
	aa = az
w:
	aG = X + 1
	if aG < aa {
		az = aa
		X = aG
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if bP != 2 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = 2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+C<<(uint(aH)%32))))
	*(*int32)(unsafe.Add(a, uint32(bR))) = aH
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b = bS
a:
	aI = r + 1
	if aI < b {
		r = aI
		c = b
		goto t
	}
	if b <= 0 {
		L = b
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = 0
	F = aJ
	aK = aJ
	ab = b
	G = bT
x:
	s = *(*int32)(unsafe.Add(a, uint32(F+G)))
	if s == 0 {
		g = ab
		ac = G
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if bU != 5 {
		g = ab
		ac = G
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if aL != 0 {
		goto y
	}
z:
	aM = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if aM != 0 {
		goto A
	}
B:
	bZ = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[bZ].(func(*base.Module, int32))(m, s)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(aN+F))) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = b1
	ac = aN
n:
	aO = aK + 1
	if aO < g {
		F = F + 4
		aK = aO
		ab = g
		G = ac
		goto x
	}
	if g <= 0 {
		L = g
		goto g
	}
	ad = g
	i = 0
C:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = ad - 1
	e = *(*int32)(unsafe.Add(a, uint32(b2+H<<2)))
	if e == 0 {
		n = i
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ae == 0 {
		goto D
	}
	if ae <= 0 {
		n = i
		goto d
	}
	af = 8
	aP = 0
	t = ae
	u = i
E:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	I = b4 + af
	b5 = *(*int32)(unsafe.Add(a, uint32(I-8)))
	if b5 != 0 {
		k = t
		l = u
		goto e
	}
	ag = I - 4
	J = *(*int32)(unsafe.Add(a, uint32(ag)))
	if J < 0 {
		k = t
		l = u
		goto e
	}
	if H == J {
		goto F
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if 0 <= b6 {
		k = t
		l = u
		goto e
	}
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ag))) = -2
	b7 = *(*int32)(unsafe.Add(a, uint32(I)))
	Fn12856(m, l0, H, J, b7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	aR = 0
	b9 = m.G0
	m.G0 = b9 - 32
	ca = m.G0
	if ca < aR {
		goto G
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	j = *(*int32)(unsafe.Add(a, uint32(cb+J<<2)))
	if j == 0 {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(cc) < 2 {
		goto h
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aT <= aS {
		goto h
	}
	ah = 4
	ai = aT
	aU = aR
H:
	cd = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aV = cd + ah
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW < 0 {
		K = ai
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aV-4)))
	if ce != 0 {
		K = ai
		goto o
	}
	Fn12857(m, l0, aW)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(j)+24))
	K = cf
o:
	aX = aU + 1
	if aX < K {
		ah = ah + 20
		ai = K
		aU = aX
		goto H
	}
h:
	cg = m.G0
	m.G0 = cg + 32
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(e)+24))
	k = ch
	l = aQ
e:
	aY = aP + 1
	if aY < k {
		af = af + 20
		aP = aY
		t = k
		u = l
		goto E
	}
	n = l
d:
	if 1 < ad {
		ad = H
		i = n
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n != 0 {
		goto I
	}
	L = v
g:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = L
	w = ci
J:
	a7 = 0
	if h <= a7 {
		x = h
		p = w
		ap = a7
		goto p
	}
	a8 = h & 3
	a9 = 0
	if 4 <= uint32(h) {
		goto K
	}
	bf = a9
L:
	ao = w + bf<<2
	bg = a8
M:
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bh != 0 {
		goto N
	}
O:
	bi = bg - 1
	if bi != 0 {
		ao = ao + 4
		bg = bi
		goto M
	}
P:
	x = h
	p = w
	ap = 1
p:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if aq == 0 {
		goto q
	}
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bj
	P = aq
Q:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 2
	ar = 0
	bk = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if ar < bk {
		goto R
	}
	R = ar
S:
	if R != 0 {
		goto T
	}
	if x < 2 {
		S = R
		goto i
	}
	as = p + 4
	bo = x - bj
U:
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at != 0 {
		goto V
	}
W:
	bp = bo - 1
	if bp != 0 {
		as = as + 4
		bo = bp
		goto U
	}
q:
	if ap == 0 {
		goto l
	}
	bq = 0
	T = bq
	br = bq
	au = x
	U = p
X:
	A = *(*int32)(unsafe.Add(a, uint32(T+U)))
	if A == 0 {
		V = au
		av = U
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if cx != 0 {
		V = au
		av = U
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if bs != 0 {
		goto Y
	}
Z:
	bt = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if bt != 0 {
		goto aa
	}
s:
	cC = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[cC].(func(*base.Module, int32))(m, A)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(bu+T))) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	V = cE
	av = bu
r:
	bv = br + 1
	if bv < V {
		T = T + 4
		br = bv
		au = V
		U = av
		goto X
	}
l:
	return
I:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aZ = 0
	if v <= aZ {
		x = v
		p = aj
		ap = aZ
		goto p
	}
	ak = 0
ab:
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak<<2)))
	if al == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(al)+24))
	if N <= 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(al)+28))
	a1 = 0
	if N != 1 {
		goto ac
	}
	a5 = a1
ad:
	O = a0 + a5*20
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	if cp != 0 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if 0 <= cq {
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if cr < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = -1
c:
	a6 = ak + 1
	if a6 != v {
		ak = a6
		goto ab
	}
	h = v
	w = aj
	goto J
v:
	Y = 12
	aC = 0
	aD = aB
ae:
	bF = *(*int32)(unsafe.Add(a, uint32(D)+28))
	E = bF + Y
	aE = E - 8
	bG = *(*int32)(unsafe.Add(a, uint32(aE)))
	if r == bG {
		goto af
	}
	Z = aD
ag:
	aF = aC + 1
	if aF < Z {
		Y = Y + 20
		aC = aF
		aD = Z
		goto ae
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aa = bO
	goto w
af:
	*(*int32)(unsafe.Add(a, uint32(aE))) = -1
	bH = *(*int32)(unsafe.Add(a, uint32(E-12)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+C<<2)))
	bK = *(*int32)(unsafe.Add(a, uint32(E-4)))
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	Fn12855(m, l0, D, bH, bJ, bK, bL)
	a = m.M
	bM = m.ExcPending
	if bM == 0 {
		bN = *(*int32)(unsafe.Add(a, uint32(D)+24))
		Z = bN
		goto ag
	}
b:
	return
y:
	bV = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[bV].(func(*base.Module, int32))(m, aL)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	goto z
A:
	bX = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[bX].(func(*base.Module, int32))(m, aM)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	goto B
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b3 == 2 {
		n = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	n = i
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(ag))) = -1
	k = t
	l = u
	goto e
G:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	f = a0
	a2 = a1
ah:
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if cj != 0 {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if 0 <= ck {
		goto j
	}
	a3 = f + 4
	cl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cl < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = -1
j:
	cm = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if cm != 0 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if 0 <= cn {
		goto k
	}
	a4 = f + 24
	co = *(*int32)(unsafe.Add(a, uint32(a4)))
	if co < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = -1
k:
	am = a2 + 2
	if N&2147483646 != am {
		f = f + 40
		a2 = am
		goto ah
	}
	if N&1 == 0 {
		goto c
	}
	a5 = am
	goto ad
K:
	o = w
	ba = a9
ai:
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if bb != 0 {
		goto aj
	}
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bc != 0 {
		goto al
	}
am:
	bd = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bd != 0 {
		goto an
	}
ao:
	be = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if be != 0 {
		goto ap
	}
aq:
	an = ba + 4
	if h&2147483644 != an {
		o = o + 16
		ba = an
		goto ai
	}
	if a8 == 0 {
		goto P
	}
	bf = an
	goto L
aj:
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = 0
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = 0
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = 0
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = 0
	goto aq
N:
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = 0
	goto O
R:
	cs = *(*int32)(unsafe.Add(a, uint32(P)+28))
	y = cs
	bl = bk
	z = ar
ar:
	bm = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if bm < 0 {
		q = z
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y)))
	if ct == 0 {
		goto as
	}
at:
	Q = *(*int32)(unsafe.Add(a, uint32(p+bm<<2)))
	if Q == 0 {
		q = z
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if cv != 0 {
		q = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 1
	q = Q
f:
	bn = bl - 1
	if bn != 0 {
		y = y + 20
		bl = bn
		z = q
		goto ar
	}
	R = q
	goto S
as:
	cu = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cu < 0 {
		q = z
		goto f
	}
	goto at
i:
	if S != 0 {
		P = S
		goto Q
	}
	goto q
T:
	S = R
	goto i
V:
	cw = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if cw == 1 {
		S = at
		goto i
	}
	goto W
Y:
	cy = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[cy].(func(*base.Module, int32))(m, bs)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	goto Z
aa:
	cA = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[cA].(func(*base.Module, int32))(m, bt)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	goto s
	goto s
}
func Fn12864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, D, E, aW, q, t, g, r, e, af, s, u, ag, N, ah, ai int32
	var aj, ak, al, am, O, an, ao, ap, aq, F, aX, x, y, z, aY, aZ int32
	var P, ar, G, a0, Q, as, at, au, av, a1, aw, R, ax, ay, az, a2 int32
	var A, aA, i, a3, aB, aC, S, T, a4, U, V, aD, a5, B, a6, a7 int32
	var a8, a9, ba, W, aE, H, aF, bb, X, bc, aG, bd, Y, v, be, w int32
	var aH, aI, bf, aJ, Z, I, aa, l, bg, ab, C, bh, ac, J, aK, bi int32
	var k, K, n, o, f, bj, bk, bl, bm, p, aL, bn, h, bo, aM, bp int32
	var aN, aO, aP, bq, L, br, bs, bt, bu, ad, aQ, bv, bw, j, aR, bx int32
	var ae, aS, aT, d, aU, by, bz, aV, b int32
	_, _, _ = aW, aZ, bi
	c = 0
	if l0 == l1 {
		goto i
	}
	if l0 == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D == 6 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E == 6 {
		goto i
	}
	aW = base.B2i32(uint32(E) < uint32(D))
	if uint32(E) < uint32(D) {
		goto r
	}
	q = l0
s:
	t = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(E) < uint32(D) {
		goto t
	}
	g = l1
u:
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t == r {
		goto c
	}
	if uint32(t-1) < 6 {
		goto c
	}
	if uint32(r-1) < 6 {
		goto c
	}
	if uint32(r) < uint32(t) {
		goto v
	}
	e = r
w:
	if uint32(t) < uint32(r) {
		goto x
	}
	af = r
y:
	switch af - 7 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	case 4:
		goto B
	case 6:
		goto C
	case 8:
		goto D
	case 93:
		goto E
	case 94, 95, 96, 97, 98, 100, 101, 102, 104, 105, 106, 108, 109, 110, 111, 112, 113, 114, 116, 117, 118, 120, 121, 122, 123, 125, 126, 127, 128:
		b = c
		goto a
	case 99:
		goto F
	case 103:
		goto G
	case 107:
		goto H
	case 115:
		goto I
	case 119:
		goto J
	case 124:
		goto K
	}
c:
	switch t - 2 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	case 3:
		goto N
	}
i:
	b = 1
a:
	return b
r:
	q = l1
	goto s
t:
	g = l0
	goto u
v:
	e = t
	goto w
I:
	if 125 < uint32(e) {
		b = c
		goto a
	}
	goto c
K:
	if uint32(e) < 136 {
		goto c
	}
	b = c
	goto a
J:
	if uint32(e) < 131 {
		goto c
	}
	b = c
	goto a
H:
	if uint32(e) < 122 {
		goto c
	}
	b = c
	goto a
G:
	if uint32(e) < 114 {
		goto c
	}
	b = c
	goto a
F:
	if uint32(e) < 110 {
		goto c
	}
	b = c
	goto a
E:
	if uint32(e) < 106 {
		goto c
	}
	b = c
	goto a
D:
	if uint32(e-114) < 22 {
		b = c
		goto a
	}
	if uint32(e-106) < 4 {
		b = c
		goto a
	}
	if e != 14 {
		goto c
	}
	b = c
	goto a
C:
	switch e - 14 {
	case 0, 1, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121:
		b = c
		goto a
	default:
		goto c
	}
B:
	if uint32(e-114) < 22 {
		b = c
		goto a
	}
	if uint32(e-106) < 4 {
		b = c
		goto a
	}
	if e != 12 {
		goto c
	}
	b = c
	goto a
A:
	if uint32(e-106) < 30 {
		b = c
		goto a
	}
	if e != 10 {
		goto c
	}
	b = c
	goto a
z:
	if uint32(e-100) < 22 {
		b = c
		goto a
	}
	if uint32(e-126) < 5 {
		b = c
		goto a
	}
	if e != 8 {
		goto c
	}
	b = c
	goto a
x:
	af = t
	goto y
b:
	aU = 0
	by = *(*int32)(unsafe.Add(a, uint32(q)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if by == bz {
		goto O
	}
	aV = base.B2i32(d == aU)
P:
	if aV == 0 {
		b = aU
		goto a
	}
	goto i
M:
	if r != 3 {
		goto Q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if aI <= 0 {
		d = c
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+52))
	aJ = aI
	Z = 0
	I = bf
R:
	if 0 < I {
		goto S
	}
	ae = aJ
	aS = I
T:
	aT = Z + 1
	if aT < ae {
		aJ = ae
		Z = aT
		I = aS
		goto R
	}
	d = 0
	goto b
L:
	i = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if r == 2 {
		goto U
	}
	aB = 0
	if i <= 255 {
		goto V
	}
	if uint32(i) < 55296 {
		goto h
	}
	if uint32(i-57344) < 8190 {
		goto h
	}
	if uint32(i-65536) <= 1048575 {
		goto h
	}
	w = -1
j:
	if w < 0 {
		goto W
	}
	aH = w
X:
	d = aH
	goto b
N:
	s = *(*int32)(unsafe.Add(a, uint32(g)+20))
	u = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if l2 == 0 {
		goto Y
	}
	if u == 0 {
		goto m
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ag == 0 {
		goto m
	}
	N = u
	ah = ag
Z:
	if 124 == ah {
		goto aa
	}
	ai = N + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aj != 0 {
		N = ai
		ah = aj
		goto Z
	}
m:
	ak = 0
ab:
	al = 0
	if s == al {
		goto n
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if am == 0 {
		goto n
	}
	O = s
	an = am
ac:
	if 124 == an {
		goto ad
	}
	ao = O + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ap != 0 {
		O = ao
		an = ap
		goto ac
	}
n:
	aq = 0
ae:
	if base.B2i32(ak != al) == base.B2i32(aq == 0) {
		b = c
		goto a
	}
	F = 0
	if s == u {
		aA = 1
		goto af
	}
	if u == 0 {
		A = F
		goto k
	}
	if s == 0 {
		A = F
		goto k
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	x = s
	y = u
	z = aX
ag:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aY != z {
		goto ah
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	aw = y
	R = a1
	ax = x + 1
ai:
	ay = aw + 1
	if R != 0 {
		x = ax
		y = ay
		z = R
		goto ag
	}
	az = ay
aj:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	A = base.B2i32(a2 == 0)
k:
	aA = A
af:
	d = aA
	goto b
Y:
	d = base.B2i32(s != u)
	goto b
aa:
	ak = N
	goto ab
ad:
	aq = O
	goto ae
ah:
	aZ = base.B2i32(z == 42)
	if z == 42 {
		goto ak
	}
	P = x
al:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ar == 0 {
		A = F
		goto k
	}
	if z == 42 {
		goto am
	}
	G = y
an:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a0 != 42 {
		A = F
		goto k
	}
	Q = P
	as = ar
ao:
	at = 124
	if as == at {
		aw = G
		R = at
		ax = Q
		goto ai
	}
	au = Q + 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if av != 0 {
		Q = au
		as = av
		goto ao
	}
	az = G + 1
	goto aj
ak:
	P = y
	goto al
am:
	G = x
	goto an
U:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	d = base.B2i32(i == a3)
	goto b
ap:
	be = *(*int32)(unsafe.Add(a, uint32(g)+32))
	w = base.B2i32(i == be)
	goto j
g:
	w = v
	goto j
h:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(S-100) < 37 {
		goto o
	}
	switch S - 1 {
	case 0, 3, 4:
		v = -1
		goto g
	case 1:
		goto ap
	case 2:
		goto aq
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto o
	default:
		Y = aB
	}
p:
	v = Y
	goto g
V:
	if 31 < i {
		goto h
	}
	aC = -1
	if 13 < uint32(i) {
		v = aC
		goto g
	}
	if int32(1)<<(uint(i)%32)&9728 == 0 {
		v = aC
		goto g
	}
	goto h
o:
	X = 0
	bc = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aG = Fn12892(m, S, i, X, X, bc)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bd == X {
		Y = aG
		goto p
	}
	Y = base.B2i32(aG == 0)
	goto p
aq:
	T = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if a4 <= T {
		v = T
		goto g
	}
	U = T
	V = 0
	aD = aB
ar:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	B = *(*int32)(unsafe.Add(a, uint32(a5+V)))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+16))
	W = Fn12892(m, a7, i, a8, a9, ba)
	a = m.M
	switch a6 {
	case 0:
		goto as
	default:
	case 2:
		goto at
	}
	if W == 0 {
		H = 1
		goto l
	}
	w = 0
	goto j
au:
	v = H
	goto g
l:
	aF = aD + 1
	bb = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if aF < bb {
		U = H
		V = V + 4
		aD = aF
		goto ar
	}
	goto au
as:
	if W != 0 {
		goto av
	}
	aE = U
aw:
	H = aE
	goto l
at:
	if W == 0 {
		H = U
		goto l
	}
	w = 0
	goto j
av:
	aE = 1
	goto aw
W:
	aH = 1
	goto X
Q:
	d = 1
	goto b
S:
	aa = 0
	l = I
ax:
	bg = *(*int32)(unsafe.Add(a, uint32(q)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(bg+Z<<2)))
	C = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if C == 3 {
		j = l
		goto e
	}
	if C&-2 == 4 {
		j = l
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(bh+aa<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aK = 3
	if uint32(J-aK) < uint32(aK) {
		j = l
		goto e
	}
	bi = base.B2i32(uint32(J) < uint32(C))
	if uint32(J) < uint32(C) {
		goto ay
	}
	k = ac
az:
	K = 1
	if uint32(J) < uint32(C) {
		goto aA
	}
	n = ab
aB:
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 6 {
		h = K
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if f == 6 {
		h = K
		goto d
	}
	if o == 1 {
		j = l
		goto e
	}
	if f == 1 {
		j = l
		goto e
	}
	if o == f {
		goto aC
	}
	if o != 2 {
		goto aD
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if bn == 0 {
		goto aE
	}
	if aL != 0 {
		goto q
	}
aF:
	aN = K
	aO = 0
aG:
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bq < aP {
		j = l
		goto e
	}
	L = aP
aH:
	br = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ad = Fn12892(m, br, L, bs, bt, bu)
	a = m.M
	if 0 <= ad {
		goto aI
	}
aJ:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+52))
	j = bw
e:
	aR = aa + 1
	if aR < j {
		aa = aR
		l = j
		goto ax
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)+52))
	ae = bx
	aS = j
	goto T
ay:
	k = ab
	goto az
q:
	aN = 0
	aO = 1
	goto aG
d:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = 0
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.B2i32(bo == aM) != base.B2i32(bp == aM) {
		goto aK
	}
	if h == 0 {
		j = l
		goto e
	}
	d = 1
	goto b
aA:
	n = ac
	goto aB
f:
	h = 0
	goto d
aC:
	if o != 2 {
		h = K
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bj < bk {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	h = base.B2i32(bm <= bl)
	goto d
aL:
	switch o - 100 {
	case 0:
		goto aM
	default:
	case 6:
		goto aN
	case 10:
		goto aO
	case 14:
		goto aP
	case 22:
		goto aQ
	case 26:
		goto aR
	case 31:
		goto aS
	}
	if 135 < uint32(f) {
		d = p
		goto b
	}
	goto f
aT:
	if f == 16 {
		goto f
	}
	d = p
	goto b
aU:
	if f == 14 {
		goto f
	}
	d = p
	goto b
aV:
	if f == 12 {
		goto f
	}
	d = p
	goto b
aW:
	if f == 10 {
		goto f
	}
	d = p
	goto b
aX:
	if f == 8 {
		goto f
	}
	d = p
	goto b
aD:
	p = 1
	if o == 136 {
		d = p
		goto b
	}
	if f == 136 {
		d = p
		goto b
	}
	if base.B2i32(99 < uint32(f))&base.B2i32(100 <= uint32(o)) != 0 {
		goto aL
	}
	switch o - 7 {
	case 0:
		goto aX
	default:
		d = p
		goto b
	case 2:
		goto aW
	case 4:
		goto aV
	case 6:
		goto aU
	case 8:
		goto aT
	}
aE:
	if aL != 0 {
		goto aF
	}
	goto q
aS:
	h = base.B2i32(uint32(f-132) < 3)
	goto d
aR:
	h = base.B2i32(uint32(f-127) < 4)
	goto d
aQ:
	h = base.B2i32(uint32(f-123) < 3)
	goto d
aP:
	h = base.B2i32(uint32(f-115) < 7)
	goto d
aO:
	h = base.B2i32(uint32(f-111) < 3)
	goto d
aN:
	h = base.B2i32(uint32(f-107) < 3)
	goto d
aM:
	h = base.B2i32(uint32(f-101) < 5)
	goto d
aK:
	if h != 0 {
		j = l
		goto e
	}
	d = 1
	goto b
aI:
	aQ = 1
	if aN&base.B2i32(ad == 0) != 0 {
		d = aQ
		goto b
	}
	if aO&base.B2i32(ad == 1) != 0 {
		d = aQ
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if base.B2i32(bv <= L) == 0 {
		L = L + 1
		goto aH
	}
	goto aJ
O:
	aV = d
	goto P
}
func Fn12886(m *base.Module, l0 int32) {
	a := m.M
	var af, e, f, I, C, ag, c, ah, u, ai, aj, ak, D, al, am, an int32
	var J, K, L, l, ao, ap, v, aq, h, N, ar, O, P, Q, n, as int32
	var at, w, au, av, E, aw, R, S, T, o, ax, ay, x, az, U, aA int32
	var V, W, X, p, aB, aC, y, aD, aE, Y, F, aF, Z, aa, ab, q int32
	var aG, aH, z, aI, r, aJ, b, aK, A, aL, ac, ad, aM, aN, aO, ae int32
	var aP, aQ, t, s, aR, aS, aT, aU, g, G, aV, d, aW, B, aX, aY int32
	var aZ, H, a0, a1, a2 int32
	var i, j, k int64
	_, _, _ = al, aS, a0
	af = m.G0
	e = af - 80
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if I != 92 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if h != 80 {
		goto j
	}
	U = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if aA != 123 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 3
	Fn12889(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Y != 0 {
		goto l
	}
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aF != 125 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F + 1
b:
	m.G0 = e + 80
	return
i:
	if I == 46 {
		goto o
	}
	J = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = 9007749
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	l = 0
	ao = Fn12280(m, l, l, l, l, l, 14, J, 3, l, L, K, l, f-K, 9314194, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if 0 <= ao {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	v = 0
	Fn12269(m, v, v, v, 14, v)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
o:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if C == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if aj != 3 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = 0
	al = Fn12888(m, l0, C, ak, 6, D, D, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an + 1
	goto b
p:
	ag = *(*int32)(unsafe.Add(a, _consts[122]))
	c = m.T0[ag].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if c == 0 {
		goto q
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	goto f
a:
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	u = 0
	Fn12269(m, u, u, u, 14, u)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	goto f
r:
	if h&252 == 40 {
		goto g
	}
	switch h - 33 {
	case 0, 1, 2, 3, 4, 11, 12, 13, 14, 25, 26, 28, 29, 30, 31, 58, 59, 60, 61, 63, 77, 81, 83, 84, 90, 91, 92, 93:
		goto g
	default:
	case 34:
		goto s
	case 35:
		goto t
	case 40:
		goto u
	case 50:
		goto v
	case 54:
		goto w
	case 66:
		goto x
	case 67:
		goto y
	case 72:
		goto z
	case 82:
		g = 7
		goto c
	case 86:
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1450
	Fn12854(m, l0, 9269244)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
j:
	if h != 112 {
		goto r
	}
	N = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if ar != 123 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 3
	Fn12889(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aw != 125 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E + 1
	goto b
B:
	O = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = 9260418
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Q
	n = 0
	as = Fn12280(m, n, n, n, n, n, 14, O, 3, n, Q, P, n, N-P, 9314194, e+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if 0 <= as {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	w = 0
	Fn12269(m, w, w, w, 14, w)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
C:
	R = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = 9260400
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = T
	o = 0
	ax = Fn12280(m, o, o, o, o, o, 14, R, 3, o, T, S, o, E-S, 9314194, e+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 0 <= ax {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	x = 0
	Fn12269(m, x, x, x, 14, x)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
k:
	V = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = 9260418
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = X
	p = 0
	aB = Fn12280(m, p, p, p, p, p, 14, V, 3, p, X, W, p, U-W, 9314194, e - -64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 <= aB {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	y = 0
	Fn12269(m, y, y, y, 14, y)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = 1
	goto m
n:
	Z = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = 9260400
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ab
	q = 0
	aG = Fn12280(m, q, q, q, q, q, 14, Z, 3, q, ab, aa, q, F-aa, 9314194, e+48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if 0 <= aG {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	z = 0
	Fn12269(m, z, z, z, 14, z)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 2
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if G == 0 {
		goto D
	}
	aY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aY != 3 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = 0
	a0 = Fn12888(m, l0, G, aZ, g, H, H, H)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
w:
	g = 16
	goto c
A:
	g = 15
	goto c
t:
	g = 14
	goto c
y:
	g = 13
	goto c
s:
	g = 12
	goto c
x:
	g = 11
	goto c
u:
	g = 10
	goto c
z:
	g = 9
	goto c
v:
	g = 8
	goto c
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r == 0 {
		goto E
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aO != 3 {
		goto d
	}
	switch h - 110 {
	case 0:
		goto F
	default:
		t = r
		s = h
	case 4:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	}
e:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aS = Fn12888(m, l0, t, aR, 2, s, s, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
d:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aU + 1
	goto b
E:
	aJ = *(*int32)(unsafe.Add(a, _consts[122]))
	b = m.T0[aJ].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if b == 0 {
		goto J
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	ac = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	switch h - 110 {
	case 0:
		goto K
	default:
	case 4:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	A = 0
	Fn12269(m, A, A, A, 14, A)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto d
N:
	ad = Fn12890(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ad < 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aN)+32)) = ad
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 13
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 10
	goto d
I:
	ae = Fn12890(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if ae < 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = aQ
	s = ae
	goto e
H:
	t = r
	s = 9
	goto e
G:
	t = r
	s = 13
	goto e
F:
	t = r
	s = 10
	goto e
D:
	aV = *(*int32)(unsafe.Add(a, _consts[122]))
	d = m.T0[aV].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if d == 0 {
		goto O
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	B = 0
	Fn12269(m, B, B, B, 14, B)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn12892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, aQ, ij, f, Z, aJ, jD, k, aR, jE, aS, aT, aU, ik, jF, jG int32
	var aV, aW, aX, jH, aY, aZ, a0, il, jI, jJ, a1, a2, aa, a3, d, l int32
	var n, jK, o, a4, jL, a5, a6, a7, im, jM, jN, a8, a9, ba, jO, bb int32
	var bc, bd, in, jP, jQ, be, bf, ab, bg, jR, p, bh, jS, bi, bj, bk int32
	var io, jT, jU, bl, bm, bn, jV, bo, bp, bq, ip, jW, jX, br, bs, ac int32
	var bt, aK, iq, ir, jY, q, bu, jZ, bv, bw, bx, is, j0, j1, by, bz int32
	var bA, j2, bB, bC, bD, it, j3, j4, bE, bF, ad, bG, aL, j5, r, bH int32
	var j6, bI, bJ, bK, iu, j7, j8, bL, bM, bN, j9, bO, bP, bQ, iv, ka int32
	var kb, bR, bS, ae, aM, kc, s, bT, kd, bU, bV, bW, iw, ke, kf, bX int32
	var bY, bZ, kg, b0, b1, b2, ix, kh, ki, b3, b4, af, aN, kj, t, b5 int32
	var kk, b6, b7, b8, iy, kl, km, b9, ca, cb, kn, cc, cd, ce, iz, ko int32
	var kp, cf, cg, ag, ch, kq, u, ci, kr, cj, ck, cl, iA, ks, kt, cm int32
	var cn, co, ku, cp, cq, cr, iB, kv, kw, cs, ct, ah, cu, kx, v, cv int32
	var ky, cw, cx, cy, iC, kz, kA, cz, cA, cB, kB, cC, cD, cE, iD, kC int32
	var kD, cF, cG, ai, cH, kE, w, cI, kF, cJ, cK, cL, iE, kG, kH, cM int32
	var cN, cO, kI, cP, cQ, cR, iF, kJ, kK, cS, cT, aj, cU, kL, x, cV int32
	var kM, cW, cX, cY, iG, kN, kO, cZ, c0, c1, kP, c2, c3, c4, iH, kQ int32
	var kR, c5, c6, ak, c7, kS, y, c8, kT, c9, da, db, iI, kU, kV, dc int32
	var dd, de, kW, df, dg, dh, iJ, kX, kY, di, dj, al, dk, kZ, z, dl int32
	var k0, dm, dn, do, iK, k1, k2, dp, dq, dr, k3, ds, dt, du, iL, k4 int32
	var k5, dv, dw, am, dx, k6, A, dy, k7, dz, dA, dB, iM, k8, k9, dC int32
	var dD, dE, la, dF, dG, dH, iN, lb, lc, dI, dJ, an, dK, ld, B, dL int32
	var le, dM, dN, dO, iO, lf, lg, dP, dQ, dR, lh, dS, dT, dU, iP, li int32
	var lj, dV, dW, ao, dX, lk, C, dY, ll, dZ, d0, d1, iQ, lm, ln, d2 int32
	var d3, d4, lo, d5, d6, d7, iR, lp, lq, d8, d9, ap, ea, eb, lr, D int32
	var ec, ls, ed, ee, ef, iS, lt, lu, eg, eh, ei, lv, ej, ek, el, iT int32
	var lw, lx, em, en, aq, eo, ly, E, ep, lz, eq, er, es, iU, lA, lB int32
	var et, eu, ev, lC, ew, ex, ey, iV, lD, lE, ez, eA, ar, eB, as, F int32
	var lF, G, eC, lG, eD, eE, eF, iW, lH, lI, eG, eH, eI, lJ, eJ, eK int32
	var eL, iX, lK, lL, eM, eN, at, eO, lM, H, eP, lN, eQ, eR, eS, iY int32
	var lO, lP, eT, eU, eV, lQ, eW, eX, eY, iZ, lR, lS, eZ, e0, au, e1 int32
	var i0, i1, i2, lT, I, e2, lU, e3, e4, e5, i3, lV, lW, e6, e7, e8 int32
	var lX, e9, fa, fb, i4, lY, lZ, fc, fd, av, fe, l5, J, ff, l6, fg int32
	var fh, fi, i5, l7, l8, fj, fk, fl, l9, fm, fn, fo, i6, ma, mb, fp int32
	var fq, aw, fr, mc, K, fs, md, ft, fu, fv, i7, me, mf, fw, fx, fy int32
	var mg, fz, fA, fB, i8, mh, mi, fC, fD, ax, fE, i9, ja, jb, mj, L int32
	var fF, mk, fG, fH, fI, jc, ml, mm, fJ, fK, fL, mn, fM, fN, fO, jd int32
	var mo, mp, fP, fQ, ay, fR, mq, N, fS, mr, fT, fU, fV, je, ms, mt int32
	var fW, fX, fY, mu, fZ, f0, f1, jf, mv, mw, f2, f3, az, f4, i, g int32
	var mx, O, f5, my, f6, f7, f8, jg, mz, mA, f9, ga, gb, mB, gc, gd int32
	var ge, jh, mC, mD, gf, gg, aA, gh, mE, P, gi, mF, gj, gk, gl, ji int32
	var mG, mH, gm, gn, gp, mI, gq, gr, gs, jj, mJ, mK, gt, gu, aB, gv int32
	var mL, Q, gw, mM, gx, gy, gz, jk, mN, mO, gA, gB, gC, mP, gD, gE int32
	var gF, jl, mQ, mR, gG, gH, aC, gI, mS, R, gJ, mT, gK, gL, gM, jm int32
	var mU, mV, gN, gO, gP, mW, gQ, gR, gS, jn, mX, mY, gT, gU, aD, gV int32
	var mZ, S, gW, m0, gX, gY, gZ, jo, m1, m2, g0, g1, g2, m3, g3, g4 int32
	var g5, jp, m4, m5, g6, g7, aE, g8, m6, T, g9, m7, ha, hb, hc, jq int32
	var m8, m9, hd, he, hf, na, hg, hh, hi, jr, nb, nc, hj, hk, aF, hl int32
	var nd, U, hm, ne, hn, ho, hp, js, nf, ng, hq, hr, hs, nh, ht, hu int32
	var hv, jt, ni, nj, hw, hx, aG, hy, aO, ju, hz, hA, hB, V, nk, aP int32
	var nl, hC, hD, h, hE, nm, hF, hG, hH, jv, nn, no, hI, hJ, hK, np int32
	var hL, hM, hN, jw, nq, nr, hO, hP, W, hQ, jx, jy, e, ns, X, hR int32
	var nt, hS, hT, hU, jz, nu, nv, hV, hW, hX, nw, hY, hZ, h0, jA, nx int32
	var ny, h1, h2, aH, h3, nz, Y, h4, nA, h5, h6, h7, jB, nB, nC, h8 int32
	var h9, ia, nD, ib, ic, id, jC, nE, nF, ie, ig, aI, ih, b, c, ii int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jD, jK, jR, jY, j5, kc, kj, kq, kx, kE, kL, kS, kZ, k6, ld, lk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lr, ly, lF, lM, lT, l5, mc, mj, mq, mx, mE, mL, mS, mZ, m6, nd
	_, _, _ = nl, ns, nz
	j = 0
	switch l0 - 1 {
	case 0, 2, 3, 4:
		ii = -1
		goto O
	case 1:
		goto aG
	case 5:
		goto aH
	case 6:
		aQ = j
		goto P
	case 7:
		goto aI
	case 8:
		f = j
		goto Q
	case 9:
		goto aJ
	case 10:
		d = j
		goto R
	case 11:
		goto aK
	case 12:
		ir = j
		goto S
	case 13:
		goto aL
	case 14:
		goto aM
	case 15:
		aL = j
		goto T
	default:
		e = j
	case 99:
		goto aN
	case 100:
		goto aO
	case 101:
		goto aP
	case 102:
		goto aQ
	case 103:
		goto aR
	case 104:
		goto aS
	case 105:
		goto aT
	case 106:
		goto aU
	case 107:
		goto aV
	case 108:
		goto aW
	case 109:
		goto aX
	case 110:
		goto aY
	case 111:
		goto aZ
	case 112:
		goto a0
	case 113:
		goto a1
	case 114:
		goto a2
	case 115:
		goto a3
	case 116:
		goto a4
	case 117:
		goto a5
	case 118:
		goto a6
	case 119:
		goto a7
	case 120:
		goto a8
	case 121:
		goto a9
	case 122:
		goto ba
	case 123:
		goto bb
	case 124:
		goto bc
	case 125:
		goto bd
	case 126:
		goto be
	case 127:
		goto bf
	case 128:
		goto bg
	case 129:
		goto bh
	case 130:
		goto bi
	case 131:
		goto bj
	case 132:
		goto bk
	case 133:
		goto bl
	case 135:
		goto bm
	}
b:
	return e
O:
	return ii
a:
	if c == 0 {
		ii = b
		goto O
	}
	ii = base.B2i32(b == 0)
	goto O
U:
	if l1 == 95 {
		b = aK
		c = d
		goto a
	}
	if 256 <= l1 {
		goto bn
	}
	b = base.B2i32(l1 == 183)
	c = d
	goto a
V:
	if l1 == 171 {
		e = i9
		goto b
	}
	return base.B2i32(l1 == 8249)
W:
	return base.B2i32(l1 == 1114109)
bo:
	if int32(1)<<(uint(iq)%32)&8195 == 0 {
		goto U
	}
	b = aK
	c = d
	goto a
bp:
	switch l1 - 1048573 {
	case 0, 3:
		e = aO
		goto b
	default:
		goto W
	}
bm:
	ju = 0
	if l4 == ju {
		jy = -1
		goto bq
	}
	hz = 127
	hA = ju
br:
	hB = base.I32_div_s(hz+hA, int32(2))
	V = hB * 20
	nk = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[126])))
	aP = Fn28015(m, l4, nk)
	a = m.M
	if aP != 0 {
		goto bs
	}
	h = 0
	if V+23297172 == h {
		W = h
		goto e
	}
	if uint32(l1) <= 65535 {
		goto bt
	}
	hK = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[127])))
	if hK == 0 {
		W = h
		goto e
	}
	if hK <= 0 {
		W = h
		goto e
	}
	np = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[128])))
	hL = hK - 1
	hM = h
bu:
	hN = int32(uint32(hL+hM) >> 1)
	jw = np + hN<<3
	nq = *(*int32)(unsafe.Add(a, uint32(jw)))
	if uint32(l1) < uint32(nq) {
		goto bv
	}
	nr = *(*int32)(unsafe.Add(a, uint32(jw)+4))
	if uint32(l1) <= uint32(nr) {
		goto bw
	}
	hO = hL
	hP = hN + 1
bx:
	if hP <= hO {
		hL = hO
		hM = hP
		goto bu
	}
by:
	W = 0
e:
	hQ = W
X:
	jx = hQ
bz:
	jy = jx
bq:
	e = jy
	goto b
bl:
	aO = 1
	if 1048572 < l1 {
		goto bp
	}
	if l1 == 57344 {
		e = aO
		goto b
	}
	if l1 == 63743 {
		e = aO
		goto b
	}
	if l1 == 983040 {
		e = aO
		goto b
	}
	goto W
bk:
	nd = 23297072
	U = 0
	if uint32(l1) <= 65535 {
		goto bA
	}
	hs = *(*int32)(unsafe.Add(a, _consts[129]))
	if hs == 0 {
		aG = U
		goto g
	}
	if hs <= 0 {
		aG = U
		goto g
	}
	nh = *(*int32)(unsafe.Add(a, _consts[130]))
	ht = hs - 1
	hu = U
bB:
	hv = int32(uint32(ht+hu) >> 1)
	jt = nh + hv<<3
	ni = *(*int32)(unsafe.Add(a, uint32(jt)))
	if uint32(l1) < uint32(ni) {
		goto bC
	}
	nj = *(*int32)(unsafe.Add(a, uint32(jt)+4))
	if uint32(l1) <= uint32(nj) {
		goto bD
	}
	hw = ht
	hx = hv + 1
bE:
	if hx <= hw {
		ht = hw
		hu = hx
		goto bB
	}
bF:
	aG = 0
g:
	hy = aG
Y:
	return hy
bj:
	return base.B2i32(uint32(l1) < 32) | base.B2i32(uint32(l1-127) < 33)
bi:
	m6 = 23286228
	T = 0
	if uint32(l1) <= 65535 {
		goto bG
	}
	hf = *(*int32)(unsafe.Add(a, _consts[131]))
	if hf == 0 {
		aF = T
		goto h
	}
	if hf <= 0 {
		aF = T
		goto h
	}
	na = *(*int32)(unsafe.Add(a, _consts[132]))
	hg = hf - 1
	hh = T
bH:
	hi = int32(uint32(hg+hh) >> 1)
	jr = na + hi<<3
	nb = *(*int32)(unsafe.Add(a, uint32(jr)))
	if uint32(l1) < uint32(nb) {
		goto bI
	}
	nc = *(*int32)(unsafe.Add(a, uint32(jr)+4))
	if uint32(l1) <= uint32(nc) {
		goto bJ
	}
	hj = hg
	hk = hi + 1
bK:
	if hk <= hj {
		hg = hj
		hh = hk
		goto bH
	}
bL:
	aF = 0
h:
	hl = aF
Z:
	return hl
bh:
	mZ = 23296552
	S = 0
	if uint32(l1) <= 65535 {
		goto bM
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[133]))
	if g2 == 0 {
		aE = S
		goto i
	}
	if g2 <= 0 {
		aE = S
		goto i
	}
	m3 = *(*int32)(unsafe.Add(a, _consts[134]))
	g3 = g2 - 1
	g4 = S
bN:
	g5 = int32(uint32(g3+g4) >> 1)
	jp = m3 + g5<<3
	m4 = *(*int32)(unsafe.Add(a, uint32(jp)))
	if uint32(l1) < uint32(m4) {
		goto bO
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(jp)+4))
	if uint32(l1) <= uint32(m5) {
		goto bP
	}
	g6 = g3
	g7 = g5 + 1
bQ:
	if g7 <= g6 {
		g3 = g6
		g4 = g7
		goto bN
	}
bR:
	aE = 0
i:
	g8 = aE
aa:
	return g8
bg:
	mS = 23296436
	R = 0
	if uint32(l1) <= 65535 {
		goto bS
	}
	gP = *(*int32)(unsafe.Add(a, _consts[135]))
	if gP == 0 {
		aD = R
		goto j
	}
	if gP <= 0 {
		aD = R
		goto j
	}
	mW = *(*int32)(unsafe.Add(a, _consts[136]))
	gQ = gP - 1
	gR = R
bT:
	gS = int32(uint32(gQ+gR) >> 1)
	jn = mW + gS<<3
	mX = *(*int32)(unsafe.Add(a, uint32(jn)))
	if uint32(l1) < uint32(mX) {
		goto bU
	}
	mY = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	if uint32(l1) <= uint32(mY) {
		goto bV
	}
	gT = gQ
	gU = gS + 1
bW:
	if gU <= gT {
		gQ = gT
		gR = gU
		goto bT
	}
bX:
	aD = 0
j:
	gV = aD
ab:
	return gV
bf:
	mL = 23296368
	Q = 0
	if uint32(l1) <= 65535 {
		goto bY
	}
	gC = *(*int32)(unsafe.Add(a, _consts[137]))
	if gC == 0 {
		aC = Q
		goto k
	}
	if gC <= 0 {
		aC = Q
		goto k
	}
	mP = *(*int32)(unsafe.Add(a, _consts[138]))
	gD = gC - 1
	gE = Q
bZ:
	gF = int32(uint32(gD+gE) >> 1)
	jl = mP + gF<<3
	mQ = *(*int32)(unsafe.Add(a, uint32(jl)))
	if uint32(l1) < uint32(mQ) {
		goto b0
	}
	mR = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	if uint32(l1) <= uint32(mR) {
		goto b1
	}
	gG = gD
	gH = gF + 1
b2:
	if gH <= gG {
		gD = gG
		gE = gH
		goto bZ
	}
b3:
	aC = 0
k:
	gI = aC
ac:
	return gI
be:
	mE = 23296080
	P = 0
	if uint32(l1) <= 65535 {
		goto b4
	}
	gp = *(*int32)(unsafe.Add(a, _consts[139]))
	if gp == 0 {
		aB = P
		goto l
	}
	if gp <= 0 {
		aB = P
		goto l
	}
	mI = *(*int32)(unsafe.Add(a, _consts[140]))
	gq = gp - 1
	gr = P
b5:
	gs = int32(uint32(gq+gr) >> 1)
	jj = mI + gs<<3
	mJ = *(*int32)(unsafe.Add(a, uint32(jj)))
	if uint32(l1) < uint32(mJ) {
		goto b6
	}
	mK = *(*int32)(unsafe.Add(a, uint32(jj)+4))
	if uint32(l1) <= uint32(mK) {
		goto b7
	}
	gt = gq
	gu = gs + 1
b8:
	if gu <= gt {
		gq = gt
		gr = gu
		goto b5
	}
b9:
	aB = 0
l:
	gv = aB
ad:
	return gv
bd:
	mx = 23295360
	O = 0
	if uint32(l1) <= 65535 {
		goto ca
	}
	gb = *(*int32)(unsafe.Add(a, _consts[141]))
	if gb == 0 {
		aA = O
		goto m
	}
	if gb <= 0 {
		aA = O
		goto m
	}
	mB = *(*int32)(unsafe.Add(a, _consts[142]))
	gc = gb - 1
	gd = O
cb:
	ge = int32(uint32(gc+gd) >> 1)
	jh = mB + ge<<3
	mC = *(*int32)(unsafe.Add(a, uint32(jh)))
	if uint32(l1) < uint32(mC) {
		goto cc
	}
	mD = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	if uint32(l1) <= uint32(mD) {
		goto cd
	}
	gf = gc
	gg = ge + 1
ce:
	if gg <= gf {
		gc = gf
		gd = gg
		goto cb
	}
cf:
	aA = 0
m:
	gh = aA
ae:
	return gh
bc:
	return base.B2i32(l1 == 8233)
bb:
	return base.B2i32(l1 == 8232)
ba:
	i = 1
	if l1 <= 5759 {
		goto cg
	}
	if l1 == 5760 {
		g = i
		goto c
	}
	if l1 == 6158 {
		g = i
		goto c
	}
ch:
	if uint32(l1+-8192) < 11 {
		g = i
		goto c
	}
	if l1 == 8239 {
		g = i
		goto c
	}
	if l1 == 8287 {
		g = i
		goto c
	}
	g = base.B2i32(l1 == 12288)
c:
	return g
a9:
	mq = 23286176
	N = 0
	if uint32(l1) <= 65535 {
		goto ci
	}
	fY = *(*int32)(unsafe.Add(a, _consts[143]))
	if fY == 0 {
		az = N
		goto n
	}
	if fY <= 0 {
		az = N
		goto n
	}
	mu = *(*int32)(unsafe.Add(a, _consts[144]))
	fZ = fY - 1
	f0 = N
cj:
	f1 = int32(uint32(fZ+f0) >> 1)
	jf = mu + f1<<3
	mv = *(*int32)(unsafe.Add(a, uint32(jf)))
	if uint32(l1) < uint32(mv) {
		goto ck
	}
	mw = *(*int32)(unsafe.Add(a, uint32(jf)+4))
	if uint32(l1) <= uint32(mw) {
		goto cl
	}
	f2 = fZ
	f3 = f1 + 1
cm:
	if f3 <= f2 {
		fZ = f2
		f0 = f3
		goto cj
	}
cn:
	az = 0
n:
	f4 = az
af:
	return f4
a8:
	mj = 23295036
	L = 0
	if uint32(l1) <= 65535 {
		goto co
	}
	fL = *(*int32)(unsafe.Add(a, _consts[145]))
	if fL == 0 {
		ay = L
		goto o
	}
	if fL <= 0 {
		ay = L
		goto o
	}
	mn = *(*int32)(unsafe.Add(a, _consts[146]))
	fM = fL - 1
	fN = L
cp:
	fO = int32(uint32(fM+fN) >> 1)
	jd = mn + fO<<3
	mo = *(*int32)(unsafe.Add(a, uint32(jd)))
	if uint32(l1) < uint32(mo) {
		goto cq
	}
	mp = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	if uint32(l1) <= uint32(mp) {
		goto cr
	}
	fP = fM
	fQ = fO + 1
cs:
	if fQ <= fP {
		fM = fP
		fN = fQ
		goto cp
	}
ct:
	ay = 0
o:
	fR = ay
ag:
	return fR
a7:
	jb = 1
	switch l1 - 8217 {
	case 0, 4:
		e = jb
		goto b
	case 1, 2, 3:
		goto cu
	default:
	}
	if l1 == 187 {
		e = jb
		goto b
	}
cu:
	return base.B2i32(l1 == 8250)
a6:
	i9 = 1
	ja = l1 - 8216
	if 7 < uint32(ja) {
		goto V
	}
	if int32(1)<<(uint(ja)%32)&153 == 0 {
		goto V
	}
	e = i9
	goto b
a5:
	mc = 23294756
	K = 0
	if uint32(l1) <= 65535 {
		goto cv
	}
	fy = *(*int32)(unsafe.Add(a, _consts[147]))
	if fy == 0 {
		ax = K
		goto p
	}
	if fy <= 0 {
		ax = K
		goto p
	}
	mg = *(*int32)(unsafe.Add(a, _consts[148]))
	fz = fy - 1
	fA = K
cw:
	fB = int32(uint32(fz+fA) >> 1)
	i8 = mg + fB<<3
	mh = *(*int32)(unsafe.Add(a, uint32(i8)))
	if uint32(l1) < uint32(mh) {
		goto cx
	}
	mi = *(*int32)(unsafe.Add(a, uint32(i8)+4))
	if uint32(l1) <= uint32(mi) {
		goto cy
	}
	fC = fz
	fD = fB + 1
cz:
	if fD <= fC {
		fz = fC
		fA = fD
		goto cw
	}
cA:
	ax = 0
p:
	fE = ax
ah:
	return fE
a4:
	l5 = 23294476
	J = 0
	if uint32(l1) <= 65535 {
		goto cB
	}
	fl = *(*int32)(unsafe.Add(a, _consts[149]))
	if fl == 0 {
		aw = J
		goto q
	}
	if fl <= 0 {
		aw = J
		goto q
	}
	l9 = *(*int32)(unsafe.Add(a, _consts[150]))
	fm = fl - 1
	fn = J
cC:
	fo = int32(uint32(fm+fn) >> 1)
	i6 = l9 + fo<<3
	ma = *(*int32)(unsafe.Add(a, uint32(i6)))
	if uint32(l1) < uint32(ma) {
		goto cD
	}
	mb = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	if uint32(l1) <= uint32(mb) {
		goto cE
	}
	fp = fm
	fq = fo + 1
cF:
	if fq <= fp {
		fm = fp
		fn = fq
		goto cC
	}
cG:
	aw = 0
q:
	fr = aw
ai:
	return fr
a3:
	lT = 23294416
	I = 0
	if uint32(l1) <= 65535 {
		goto cH
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[151]))
	if e8 == 0 {
		av = I
		goto r
	}
	if e8 <= 0 {
		av = I
		goto r
	}
	lX = *(*int32)(unsafe.Add(a, _consts[152]))
	e9 = e8 - 1
	fa = I
cI:
	fb = int32(uint32(e9+fa) >> 1)
	i4 = lX + fb<<3
	lY = *(*int32)(unsafe.Add(a, uint32(i4)))
	if uint32(l1) < uint32(lY) {
		goto cJ
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(i4)+4))
	if uint32(l1) <= uint32(lZ) {
		goto cK
	}
	fc = e9
	fd = fb + 1
cL:
	if fd <= fc {
		e9 = fc
		fa = fd
		goto cI
	}
cM:
	av = 0
r:
	fe = av
aj:
	return fe
a2:
	i0 = l1 - 8255
	if int32(1)<<(uint(i0)%32)&2097155 != 0 {
		goto cN
	}
	i1 = 0
cO:
	if i1 != 0 {
		goto d
	}
	if l1 == 95 {
		goto d
	}
	if l1 == 12539 {
		goto d
	}
	if uint32(l1-65075) < 2 {
		goto d
	}
	if uint32(l1-65101) < 3 {
		goto d
	}
	if l1 == 65343 {
		goto d
	}
	i2 = base.B2i32(l1 == 65381)
cP:
	return i2
a1:
	lM = 23285808
	H = 0
	if uint32(l1) <= 65535 {
		goto cQ
	}
	eV = *(*int32)(unsafe.Add(a, _consts[153]))
	if eV == 0 {
		au = H
		goto s
	}
	if eV <= 0 {
		au = H
		goto s
	}
	lQ = *(*int32)(unsafe.Add(a, _consts[154]))
	eW = eV - 1
	eX = H
cR:
	eY = int32(uint32(eW+eX) >> 1)
	iZ = lQ + eY<<3
	lR = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if uint32(l1) < uint32(lR) {
		goto cS
	}
	lS = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	if uint32(l1) <= uint32(lS) {
		goto cT
	}
	eZ = eW
	e0 = eY + 1
cU:
	if e0 <= eZ {
		eW = eZ
		eX = e0
		goto cR
	}
cV:
	au = 0
s:
	e1 = au
ak:
	return e1
a0:
	lF = 23294296
	G = 0
	if uint32(l1) <= 65535 {
		goto cW
	}
	eI = *(*int32)(unsafe.Add(a, _consts[155]))
	if eI == 0 {
		at = G
		goto t
	}
	if eI <= 0 {
		at = G
		goto t
	}
	lJ = *(*int32)(unsafe.Add(a, _consts[156]))
	eJ = eI - 1
	eK = G
cX:
	eL = int32(uint32(eJ+eK) >> 1)
	iX = lJ + eL<<3
	lK = *(*int32)(unsafe.Add(a, uint32(iX)))
	if uint32(l1) < uint32(lK) {
		goto cY
	}
	lL = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	if uint32(l1) <= uint32(lL) {
		goto cZ
	}
	eM = eJ
	eN = eL + 1
c0:
	if eN <= eM {
		eJ = eM
		eK = eN
		goto cX
	}
c1:
	at = 0
t:
	eO = at
al:
	return eO
aZ:
	as = 1
	if uint32(l1-5870) < 3 {
		F = as
		goto f
	}
	if uint32(l1-12344) < 3 {
		F = as
		goto f
	}
	if uint32(l1-12321) < 9 {
		F = as
		goto f
	}
	if l1 == 12295 {
		F = as
		goto f
	}
	if uint32(l1-8544) < 36 {
		F = as
		goto f
	}
	F = base.B2i32(l1 == 66378)
f:
	return F
aY:
	ly = 23285668
	E = 0
	if uint32(l1) <= 65535 {
		goto c2
	}
	ev = *(*int32)(unsafe.Add(a, _consts[157]))
	if ev == 0 {
		ar = E
		goto u
	}
	if ev <= 0 {
		ar = E
		goto u
	}
	lC = *(*int32)(unsafe.Add(a, _consts[158]))
	ew = ev - 1
	ex = E
c3:
	ey = int32(uint32(ew+ex) >> 1)
	iV = lC + ey<<3
	lD = *(*int32)(unsafe.Add(a, uint32(iV)))
	if uint32(l1) < uint32(lD) {
		goto c4
	}
	lE = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	if uint32(l1) <= uint32(lE) {
		goto c5
	}
	ez = ew
	eA = ey + 1
c6:
	if eA <= ez {
		ew = ez
		ex = eA
		goto c3
	}
c7:
	ar = 0
u:
	eB = ar
am:
	return eB
aX:
	lr = 23294064
	D = 0
	if uint32(l1) <= 65535 {
		goto c8
	}
	ei = *(*int32)(unsafe.Add(a, _consts[159]))
	if ei == 0 {
		aq = D
		goto v
	}
	if ei <= 0 {
		aq = D
		goto v
	}
	lv = *(*int32)(unsafe.Add(a, _consts[160]))
	ej = ei - 1
	ek = D
c9:
	el = int32(uint32(ej+ek) >> 1)
	iT = lv + el<<3
	lw = *(*int32)(unsafe.Add(a, uint32(iT)))
	if uint32(l1) < uint32(lw) {
		goto da
	}
	lx = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	if uint32(l1) <= uint32(lx) {
		goto db
	}
	em = ej
	en = el + 1
dc:
	if en <= em {
		ej = em
		ek = en
		goto c9
	}
dd:
	aq = 0
v:
	eo = aq
an:
	return eo
aW:
	eb = 1
	if uint32(l1-1160) < 2 {
		e = eb
		goto b
	}
	if l1 == 1758 {
		e = eb
		goto b
	}
	if uint32(l1-8413) < 4 {
		e = eb
		goto b
	}
	return base.B2i32(uint32(l1-8418) < 3)
aV:
	lk = 23293800
	C = 0
	if uint32(l1) <= 65535 {
		goto de
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[161]))
	if d4 == 0 {
		ap = C
		goto w
	}
	if d4 <= 0 {
		ap = C
		goto w
	}
	lo = *(*int32)(unsafe.Add(a, _consts[162]))
	d5 = d4 - 1
	d6 = C
df:
	d7 = int32(uint32(d5+d6) >> 1)
	iR = lo + d7<<3
	lp = *(*int32)(unsafe.Add(a, uint32(iR)))
	if uint32(l1) < uint32(lp) {
		goto dg
	}
	lq = *(*int32)(unsafe.Add(a, uint32(iR)+4))
	if uint32(l1) <= uint32(lq) {
		goto dh
	}
	d8 = d5
	d9 = d7 + 1
di:
	if d9 <= d8 {
		d5 = d8
		d6 = d9
		goto df
	}
dj:
	ap = 0
w:
	ea = ap
ao:
	return ea
aU:
	ld = 23293312
	B = 0
	if uint32(l1) <= 65535 {
		goto dk
	}
	dR = *(*int32)(unsafe.Add(a, _consts[163]))
	if dR == 0 {
		ao = B
		goto x
	}
	if dR <= 0 {
		ao = B
		goto x
	}
	lh = *(*int32)(unsafe.Add(a, _consts[164]))
	dS = dR - 1
	dT = B
dl:
	dU = int32(uint32(dS+dT) >> 1)
	iP = lh + dU<<3
	li = *(*int32)(unsafe.Add(a, uint32(iP)))
	if uint32(l1) < uint32(li) {
		goto dm
	}
	lj = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	if uint32(l1) <= uint32(lj) {
		goto dn
	}
	dV = dS
	dW = dU + 1
do:
	if dW <= dV {
		dS = dV
		dT = dW
		goto dl
	}
dp:
	ao = 0
x:
	dX = ao
ap:
	return dX
aT:
	k6 = 23292784
	A = 0
	if uint32(l1) <= 65535 {
		goto dq
	}
	dE = *(*int32)(unsafe.Add(a, _consts[165]))
	if dE == 0 {
		an = A
		goto y
	}
	if dE <= 0 {
		an = A
		goto y
	}
	la = *(*int32)(unsafe.Add(a, _consts[166]))
	dF = dE - 1
	dG = A
dr:
	dH = int32(uint32(dF+dG) >> 1)
	iN = la + dH<<3
	lb = *(*int32)(unsafe.Add(a, uint32(iN)))
	if uint32(l1) < uint32(lb) {
		goto ds
	}
	lc = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	if uint32(l1) <= uint32(lc) {
		goto dt
	}
	dI = dF
	dJ = dH + 1
du:
	if dJ <= dI {
		dF = dI
		dG = dJ
		goto dr
	}
dv:
	an = 0
y:
	dK = an
aq:
	return dK
aS:
	kZ = 23291760
	z = 0
	if uint32(l1) <= 65535 {
		goto dw
	}
	dr = *(*int32)(unsafe.Add(a, _consts[167]))
	if dr == 0 {
		am = z
		goto z
	}
	if dr <= 0 {
		am = z
		goto z
	}
	k3 = *(*int32)(unsafe.Add(a, _consts[168]))
	ds = dr - 1
	dt = z
dx:
	du = int32(uint32(ds+dt) >> 1)
	iL = k3 + du<<3
	k4 = *(*int32)(unsafe.Add(a, uint32(iL)))
	if uint32(l1) < uint32(k4) {
		goto dy
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	if uint32(l1) <= uint32(k5) {
		goto dz
	}
	dv = ds
	dw = du + 1
dA:
	if dw <= dv {
		ds = dv
		dt = dw
		goto dx
	}
dB:
	am = 0
z:
	dx = am
ar:
	return dx
aR:
	kS = 23291656
	y = 0
	if uint32(l1) <= 65535 {
		goto dC
	}
	de = *(*int32)(unsafe.Add(a, _consts[169]))
	if de == 0 {
		al = y
		goto A
	}
	if de <= 0 {
		al = y
		goto A
	}
	kW = *(*int32)(unsafe.Add(a, _consts[170]))
	df = de - 1
	dg = y
dD:
	dh = int32(uint32(df+dg) >> 1)
	iJ = kW + dh<<3
	kX = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if uint32(l1) < uint32(kX) {
		goto dE
	}
	kY = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	if uint32(l1) <= uint32(kY) {
		goto dF
	}
	di = df
	dj = dh + 1
dG:
	if dj <= di {
		df = di
		dg = dj
		goto dD
	}
dH:
	al = 0
A:
	dk = al
as:
	return dk
aQ:
	kL = 23291600
	x = 0
	if uint32(l1) <= 65535 {
		goto dI
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[171]))
	if c1 == 0 {
		ak = x
		goto B
	}
	if c1 <= 0 {
		ak = x
		goto B
	}
	kP = *(*int32)(unsafe.Add(a, _consts[172]))
	c2 = c1 - 1
	c3 = x
dJ:
	c4 = int32(uint32(c2+c3) >> 1)
	iH = kP + c4<<3
	kQ = *(*int32)(unsafe.Add(a, uint32(iH)))
	if uint32(l1) < uint32(kQ) {
		goto dK
	}
	kR = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	if uint32(l1) <= uint32(kR) {
		goto dL
	}
	c5 = c2
	c6 = c4 + 1
dM:
	if c6 <= c5 {
		c2 = c5
		c3 = c6
		goto dJ
	}
dN:
	ak = 0
B:
	c7 = ak
at:
	return c7
aP:
	kE = 23289768
	w = 0
	if uint32(l1) <= 65535 {
		goto dO
	}
	cO = *(*int32)(unsafe.Add(a, _consts[173]))
	if cO == 0 {
		aj = w
		goto C
	}
	if cO <= 0 {
		aj = w
		goto C
	}
	kI = *(*int32)(unsafe.Add(a, _consts[174]))
	cP = cO - 1
	cQ = w
dP:
	cR = int32(uint32(cP+cQ) >> 1)
	iF = kI + cR<<3
	kJ = *(*int32)(unsafe.Add(a, uint32(iF)))
	if uint32(l1) < uint32(kJ) {
		goto dQ
	}
	kK = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	if uint32(l1) <= uint32(kK) {
		goto dR
	}
	cS = cP
	cT = cR + 1
dS:
	if cT <= cS {
		cP = cS
		cQ = cT
		goto dP
	}
dT:
	aj = 0
C:
	cU = aj
au:
	return cU
aO:
	kx = 23287936
	v = 0
	if uint32(l1) <= 65535 {
		goto dU
	}
	cB = *(*int32)(unsafe.Add(a, _consts[175]))
	if cB == 0 {
		ai = v
		goto D
	}
	if cB <= 0 {
		ai = v
		goto D
	}
	kB = *(*int32)(unsafe.Add(a, _consts[176]))
	cC = cB - 1
	cD = v
dV:
	cE = int32(uint32(cC+cD) >> 1)
	iD = kB + cE<<3
	kC = *(*int32)(unsafe.Add(a, uint32(iD)))
	if uint32(l1) < uint32(kC) {
		goto dW
	}
	kD = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	if uint32(l1) <= uint32(kD) {
		goto dX
	}
	cF = cC
	cG = cE + 1
dY:
	if cG <= cF {
		cC = cF
		cD = cG
		goto dV
	}
dZ:
	ai = 0
D:
	cH = ai
av:
	return cH
aN:
	kq = 23286392
	u = 0
	if uint32(l1) <= 65535 {
		goto d0
	}
	co = *(*int32)(unsafe.Add(a, _consts[177]))
	if co == 0 {
		ah = u
		goto E
	}
	if co <= 0 {
		ah = u
		goto E
	}
	ku = *(*int32)(unsafe.Add(a, _consts[178]))
	cp = co - 1
	cq = u
d1:
	cr = int32(uint32(cp+cq) >> 1)
	iB = ku + cr<<3
	kv = *(*int32)(unsafe.Add(a, uint32(iB)))
	if uint32(l1) < uint32(kv) {
		goto d2
	}
	kw = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	if uint32(l1) <= uint32(kw) {
		goto d3
	}
	cs = cp
	ct = cr + 1
d4:
	if ct <= cs {
		cp = cs
		cq = ct
		goto d1
	}
d5:
	ah = 0
E:
	cu = ah
aw:
	return cu
T:
	j5 = 23285808
	r = 0
	if uint32(l1) <= 65535 {
		goto d6
	}
	bN = *(*int32)(unsafe.Add(a, _consts[153]))
	if bN == 0 {
		ae = r
		goto F
	}
	if bN <= 0 {
		ae = r
		goto F
	}
	j9 = *(*int32)(unsafe.Add(a, _consts[154]))
	bO = bN - 1
	bP = r
d7:
	bQ = int32(uint32(bO+bP) >> 1)
	iv = j9 + bQ<<3
	ka = *(*int32)(unsafe.Add(a, uint32(iv)))
	if uint32(l1) < uint32(ka) {
		goto d8
	}
	kb = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	if uint32(l1) <= uint32(kb) {
		goto d9
	}
	bR = bO
	bS = bQ + 1
ea:
	if bS <= bR {
		bO = bR
		bP = bS
		goto d7
	}
eb:
	ae = 0
F:
	aM = ae
ax:
	if aM != 0 {
		b = aM
		c = aL
		goto a
	}
	kc = 23286176
	s = 0
	if uint32(l1) <= 65535 {
		goto ec
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[143]))
	if bZ == 0 {
		af = s
		goto G
	}
	if bZ <= 0 {
		af = s
		goto G
	}
	kg = *(*int32)(unsafe.Add(a, _consts[144]))
	b0 = bZ - 1
	b1 = s
ed:
	b2 = int32(uint32(b0+b1) >> 1)
	ix = kg + b2<<3
	kh = *(*int32)(unsafe.Add(a, uint32(ix)))
	if uint32(l1) < uint32(kh) {
		goto ee
	}
	ki = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	if uint32(l1) <= uint32(ki) {
		goto ef
	}
	b3 = b0
	b4 = b2 + 1
eg:
	if b4 <= b3 {
		b0 = b3
		b1 = b4
		goto ed
	}
eh:
	af = 0
G:
	aN = af
ay:
	if aN != 0 {
		b = aN
		c = aL
		goto a
	}
	kj = 23286228
	t = 0
	if uint32(l1) <= 65535 {
		goto ei
	}
	cb = *(*int32)(unsafe.Add(a, _consts[131]))
	if cb == 0 {
		ag = t
		goto H
	}
	if cb <= 0 {
		ag = t
		goto H
	}
	kn = *(*int32)(unsafe.Add(a, _consts[132]))
	cc = cb - 1
	cd = t
ej:
	ce = int32(uint32(cc+cd) >> 1)
	iz = kn + ce<<3
	ko = *(*int32)(unsafe.Add(a, uint32(iz)))
	if uint32(l1) < uint32(ko) {
		goto ek
	}
	kp = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	if uint32(l1) <= uint32(kp) {
		goto el
	}
	cf = cc
	cg = ce + 1
em:
	if cg <= cf {
		cc = cf
		cd = cg
		goto ej
	}
en:
	ag = 0
H:
	ch = ag
az:
	b = ch
	c = aL
	goto a
aM:
	aL = 1
	goto T
S:
	jY = 23285668
	q = 0
	if uint32(l1) <= 65535 {
		goto eo
	}
	bA = *(*int32)(unsafe.Add(a, _consts[157]))
	if bA == 0 {
		ad = q
		goto I
	}
	if bA <= 0 {
		ad = q
		goto I
	}
	j2 = *(*int32)(unsafe.Add(a, _consts[158]))
	bB = bA - 1
	bC = q
ep:
	bD = int32(uint32(bB+bC) >> 1)
	it = j2 + bD<<3
	j3 = *(*int32)(unsafe.Add(a, uint32(it)))
	if uint32(l1) < uint32(j3) {
		goto eq
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(it)+4))
	if uint32(l1) <= uint32(j4) {
		goto er
	}
	bE = bB
	bF = bD + 1
es:
	if bF <= bE {
		bB = bE
		bC = bF
		goto ep
	}
et:
	ad = 0
I:
	bG = ad
aA:
	b = bG
	c = ir
	goto a
aL:
	ir = 1
	goto S
R:
	if l1 <= 255 {
		goto eu
	}
	n = 1
	jK = 23248868
	o = 0
	if uint32(l1) <= 65535 {
		goto ev
	}
	ba = *(*int32)(unsafe.Add(a, _consts[179]))
	if ba == 0 {
		ab = o
		goto J
	}
	if ba <= 0 {
		ab = o
		goto J
	}
	jO = *(*int32)(unsafe.Add(a, _consts[180]))
	bb = ba - 1
	bc = o
ew:
	bd = int32(uint32(bb+bc) >> 1)
	in = jO + bd<<3
	jP = *(*int32)(unsafe.Add(a, uint32(in)))
	if uint32(l1) < uint32(jP) {
		goto ex
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(in)+4))
	if uint32(l1) <= uint32(jQ) {
		goto ey
	}
	be = bb
	bf = bd + 1
ez:
	if bf <= be {
		bb = be
		bc = bf
		goto ew
	}
eA:
	ab = 0
J:
	bg = ab
aB:
	if bg != 0 {
		b = n
		c = d
		goto a
	}
	if l1 == 12295 {
		b = n
		c = d
		goto a
	}
	if uint32(l1-19968) < 20902 {
		b = n
		c = d
		goto a
	}
	if uint32(l1-12321) < 9 {
		b = n
		c = d
		goto a
	}
	jR = 23249352
	p = 0
	if uint32(l1) <= 65535 {
		goto eB
	}
	bn = *(*int32)(unsafe.Add(a, _consts[181]))
	if bn == 0 {
		ac = p
		goto K
	}
	if bn <= 0 {
		ac = p
		goto K
	}
	jV = *(*int32)(unsafe.Add(a, _consts[182]))
	bo = bn - 1
	bp = p
eC:
	bq = int32(uint32(bo+bp) >> 1)
	ip = jV + bq<<3
	jW = *(*int32)(unsafe.Add(a, uint32(ip)))
	if uint32(l1) < uint32(jW) {
		goto eD
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	if uint32(l1) <= uint32(jX) {
		goto eE
	}
	br = bo
	bs = bq + 1
eF:
	if bs <= br {
		bo = br
		bp = bs
		goto eC
	}
eG:
	ac = 0
K:
	bt = ac
aC:
	if bt != 0 {
		b = n
		c = d
		goto a
	}
	aK = n
eH:
	iq = l1 - 45
	if uint32(iq) <= 13 {
		goto bo
	}
	goto U
aK:
	d = 1
	goto R
Q:
	if l1 <= 255 {
		goto eI
	}
	aJ = 1
	jD = 23248868
	k = 0
	if uint32(l1) <= 65535 {
		goto eJ
	}
	aX = *(*int32)(unsafe.Add(a, _consts[179]))
	if aX == 0 {
		aa = k
		goto L
	}
	if aX <= 0 {
		aa = k
		goto L
	}
	jH = *(*int32)(unsafe.Add(a, _consts[180]))
	aY = aX - 1
	aZ = k
eK:
	a0 = int32(uint32(aY+aZ) >> 1)
	il = jH + a0<<3
	jI = *(*int32)(unsafe.Add(a, uint32(il)))
	if uint32(l1) < uint32(jI) {
		goto eL
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(il)+4))
	if uint32(l1) <= uint32(jJ) {
		goto eM
	}
	a1 = aY
	a2 = a0 + 1
eN:
	if a2 <= a1 {
		aY = a1
		aZ = a2
		goto eK
	}
eO:
	aa = 0
L:
	a3 = aa
aD:
	if a3 != 0 {
		b = aJ
		c = f
		goto a
	}
	if l1 == 12295 {
		b = aJ
		c = f
		goto a
	}
	if uint32(l1-19968) < 20902 {
		b = aJ
		c = f
		goto a
	}
	if uint32(l1-12321) < 9 {
		b = aJ
		c = f
		goto a
	}
eP:
	b = base.B2i32(l1 == 58)
	c = f
	goto a
aJ:
	f = 1
	goto Q
P:
	if uint32(l1) <= 13 {
		goto eQ
	}
eR:
	b = base.B2i32(l1 == 32)
	c = aQ
	goto a
aI:
	aQ = 1
	goto P
aG:
	return base.B2i32(l1 <= l3) & base.B2i32(l2 <= l1)
aH:
	return base.B2i32(l1 != 10) & base.B2i32(l1 != 13)
eQ:
	ij = 1
	if ij<<(uint(l1)%32)&9728 != 0 {
		b = ij
		c = aQ
		goto a
	}
	goto eR
eI:
	Z = 1
	if uint32(l1-192) < 23 {
		b = Z
		c = f
		goto a
	}
	if uint32(l1&-33-65) < 26 {
		b = Z
		c = f
		goto a
	}
	if l1 == 95 {
		b = Z
		c = f
		goto a
	}
	if 247 < l1 {
		b = Z
		c = f
		goto a
	}
	if 31 <= uint32(l1-216) {
		goto eP
	}
	b = Z
	c = f
	goto a
eJ:
	aR = *(*int32)(unsafe.Add(a, _consts[183]))
	if aR == 0 {
		aa = k
		goto L
	}
	if aR <= 0 {
		aa = k
		goto L
	}
	jE = *(*int32)(unsafe.Add(a, _consts[184]))
	aS = aR - 1
	aT = k
eS:
	aU = int32(uint32(aS+aT) >> 1)
	ik = jE + aU<<2
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(ik))))
	if l1 < jF {
		goto eT
	}
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(ik)+2)))
	if uint32(l1&65535) <= uint32(jG) {
		goto eU
	}
	aV = aS
	aW = aU + 1
eV:
	if aW <= aV {
		aS = aV
		aT = aW
		goto eS
	}
	goto eO
eT:
	aV = aU - 1
	aW = aT
	goto eV
eU:
	a3 = 1
	goto aD
eL:
	a1 = a0 - 1
	a2 = aZ
	goto eN
eM:
	a3 = 1
	goto aD
eu:
	l = 1
	if uint32(l1-192) < 23 {
		b = l
		c = d
		goto a
	}
	if uint32(l1&-33-65) < 26 {
		b = l
		c = d
		goto a
	}
	if uint32(l1-48) < 10 {
		b = l
		c = d
		goto a
	}
	if 247 < l1 {
		b = l
		c = d
		goto a
	}
	if 31 <= uint32(l1-216) {
		aK = l
		goto eH
	}
	b = l
	c = d
	goto a
ev:
	a4 = *(*int32)(unsafe.Add(a, _consts[183]))
	if a4 == 0 {
		ab = o
		goto J
	}
	if a4 <= 0 {
		ab = o
		goto J
	}
	jL = *(*int32)(unsafe.Add(a, _consts[184]))
	a5 = a4 - 1
	a6 = o
eW:
	a7 = int32(uint32(a5+a6) >> 1)
	im = jL + a7<<2
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(im))))
	if l1 < jM {
		goto eX
	}
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(im)+2)))
	if uint32(l1&65535) <= uint32(jN) {
		goto eY
	}
	a8 = a5
	a9 = a7 + 1
eZ:
	if a9 <= a8 {
		a5 = a8
		a6 = a9
		goto eW
	}
	goto eA
eX:
	a8 = a7 - 1
	a9 = a6
	goto eZ
eY:
	bg = 1
	goto aB
ex:
	be = bd - 1
	bf = bc
	goto ez
ey:
	bg = 1
	goto aB
eB:
	bh = *(*int32)(unsafe.Add(a, _consts[185]))
	if bh == 0 {
		ac = p
		goto K
	}
	if bh <= 0 {
		ac = p
		goto K
	}
	jS = *(*int32)(unsafe.Add(a, _consts[186]))
	bi = bh - 1
	bj = p
e0:
	bk = int32(uint32(bi+bj) >> 1)
	io = jS + bk<<2
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(io))))
	if l1 < jT {
		goto e1
	}
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(io)+2)))
	if uint32(l1&65535) <= uint32(jU) {
		goto e2
	}
	bl = bi
	bm = bk + 1
e3:
	if bm <= bl {
		bi = bl
		bj = bm
		goto e0
	}
	goto eG
e1:
	bl = bk - 1
	bm = bj
	goto e3
e2:
	bt = 1
	goto aC
eD:
	br = bq - 1
	bs = bp
	goto eF
eE:
	bt = 1
	goto aC
eo:
	bu = *(*int32)(unsafe.Add(a, _consts[187]))
	if bu == 0 {
		ad = q
		goto I
	}
	if bu <= 0 {
		ad = q
		goto I
	}
	jZ = *(*int32)(unsafe.Add(a, _consts[188]))
	bv = bu - 1
	bw = q
e4:
	bx = int32(uint32(bv+bw) >> 1)
	is = jZ + bx<<2
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(is))))
	if l1 < j0 {
		goto e5
	}
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(is)+2)))
	if uint32(l1&65535) <= uint32(j1) {
		goto e6
	}
	by = bv
	bz = bx + 1
e7:
	if bz <= by {
		bv = by
		bw = bz
		goto e4
	}
	goto et
e5:
	by = bx - 1
	bz = bw
	goto e7
e6:
	bG = 1
	goto aA
eq:
	bE = bD - 1
	bF = bC
	goto es
er:
	bG = 1
	goto aA
d6:
	bH = *(*int32)(unsafe.Add(a, _consts[189]))
	if bH == 0 {
		ae = r
		goto F
	}
	if bH <= 0 {
		ae = r
		goto F
	}
	j6 = *(*int32)(unsafe.Add(a, _consts[190]))
	bI = bH - 1
	bJ = r
e8:
	bK = int32(uint32(bI+bJ) >> 1)
	iu = j6 + bK<<2
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(iu))))
	if l1 < j7 {
		goto e9
	}
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(iu)+2)))
	if uint32(l1&65535) <= uint32(j8) {
		goto fa
	}
	bL = bI
	bM = bK + 1
fb:
	if bM <= bL {
		bI = bL
		bJ = bM
		goto e8
	}
	goto eb
e9:
	bL = bK - 1
	bM = bJ
	goto fb
fa:
	aM = 1
	goto ax
d8:
	bR = bQ - 1
	bS = bP
	goto ea
d9:
	aM = 1
	goto ax
ec:
	bT = *(*int32)(unsafe.Add(a, _consts[191]))
	if bT == 0 {
		af = s
		goto G
	}
	if bT <= 0 {
		af = s
		goto G
	}
	kd = *(*int32)(unsafe.Add(a, _consts[192]))
	bU = bT - 1
	bV = s
fc:
	bW = int32(uint32(bU+bV) >> 1)
	iw = kd + bW<<2
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(iw))))
	if l1 < ke {
		goto fd
	}
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(iw)+2)))
	if uint32(l1&65535) <= uint32(kf) {
		goto fe
	}
	bX = bU
	bY = bW + 1
ff:
	if bY <= bX {
		bU = bX
		bV = bY
		goto fc
	}
	goto eh
fd:
	bX = bW - 1
	bY = bV
	goto ff
fe:
	aN = 1
	goto ay
ee:
	b3 = b2 - 1
	b4 = b1
	goto eg
ef:
	aN = 1
	goto ay
ei:
	b5 = *(*int32)(unsafe.Add(a, _consts[193]))
	if b5 == 0 {
		ag = t
		goto H
	}
	if b5 <= 0 {
		ag = t
		goto H
	}
	kk = *(*int32)(unsafe.Add(a, _consts[194]))
	b6 = b5 - 1
	b7 = t
fg:
	b8 = int32(uint32(b6+b7) >> 1)
	iy = kk + b8<<2
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(iy))))
	if l1 < kl {
		goto fh
	}
	km = int32(*(*uint16)(unsafe.Add(a, uint32(iy)+2)))
	if uint32(l1&65535) <= uint32(km) {
		goto fi
	}
	b9 = b6
	ca = b8 + 1
fj:
	if ca <= b9 {
		b6 = b9
		b7 = ca
		goto fg
	}
	goto en
fh:
	b9 = b8 - 1
	ca = b7
	goto fj
fi:
	ch = 1
	goto az
ek:
	cf = ce - 1
	cg = cd
	goto em
el:
	ch = 1
	goto az
d0:
	ci = *(*int32)(unsafe.Add(a, _consts[195]))
	if ci == 0 {
		ah = u
		goto E
	}
	if ci <= 0 {
		ah = u
		goto E
	}
	kr = *(*int32)(unsafe.Add(a, _consts[196]))
	cj = ci - 1
	ck = u
fk:
	cl = int32(uint32(cj+ck) >> 1)
	iA = kr + cl<<2
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(iA))))
	if l1 < ks {
		goto fl
	}
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(iA)+2)))
	if uint32(l1&65535) <= uint32(kt) {
		goto fm
	}
	cm = cj
	cn = cl + 1
fn:
	if cn <= cm {
		cj = cm
		ck = cn
		goto fk
	}
	goto d5
fl:
	cm = cl - 1
	cn = ck
	goto fn
fm:
	cu = 1
	goto aw
d2:
	cs = cr - 1
	ct = cq
	goto d4
d3:
	cu = 1
	goto aw
dU:
	cv = *(*int32)(unsafe.Add(a, _consts[197]))
	if cv == 0 {
		ai = v
		goto D
	}
	if cv <= 0 {
		ai = v
		goto D
	}
	ky = *(*int32)(unsafe.Add(a, _consts[198]))
	cw = cv - 1
	cx = v
fo:
	cy = int32(uint32(cw+cx) >> 1)
	iC = ky + cy<<2
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(iC))))
	if l1 < kz {
		goto fp
	}
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(iC)+2)))
	if uint32(l1&65535) <= uint32(kA) {
		goto fq
	}
	cz = cw
	cA = cy + 1
fr:
	if cA <= cz {
		cw = cz
		cx = cA
		goto fo
	}
	goto dZ
fp:
	cz = cy - 1
	cA = cx
	goto fr
fq:
	cH = 1
	goto av
dW:
	cF = cE - 1
	cG = cD
	goto dY
dX:
	cH = 1
	goto av
dO:
	cI = *(*int32)(unsafe.Add(a, _consts[199]))
	if cI == 0 {
		aj = w
		goto C
	}
	if cI <= 0 {
		aj = w
		goto C
	}
	kF = *(*int32)(unsafe.Add(a, _consts[200]))
	cJ = cI - 1
	cK = w
fs:
	cL = int32(uint32(cJ+cK) >> 1)
	iE = kF + cL<<2
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(iE))))
	if l1 < kG {
		goto ft
	}
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(iE)+2)))
	if uint32(l1&65535) <= uint32(kH) {
		goto fu
	}
	cM = cJ
	cN = cL + 1
fv:
	if cN <= cM {
		cJ = cM
		cK = cN
		goto fs
	}
	goto dT
ft:
	cM = cL - 1
	cN = cK
	goto fv
fu:
	cU = 1
	goto au
dQ:
	cS = cR - 1
	cT = cQ
	goto dS
dR:
	cU = 1
	goto au
dI:
	cV = *(*int32)(unsafe.Add(a, _consts[201]))
	if cV == 0 {
		ak = x
		goto B
	}
	if cV <= 0 {
		ak = x
		goto B
	}
	kM = *(*int32)(unsafe.Add(a, _consts[202]))
	cW = cV - 1
	cX = x
fw:
	cY = int32(uint32(cW+cX) >> 1)
	iG = kM + cY<<2
	kN = int32(*(*uint16)(unsafe.Add(a, uint32(iG))))
	if l1 < kN {
		goto fx
	}
	kO = int32(*(*uint16)(unsafe.Add(a, uint32(iG)+2)))
	if uint32(l1&65535) <= uint32(kO) {
		goto fy
	}
	cZ = cW
	c0 = cY + 1
fz:
	if c0 <= cZ {
		cW = cZ
		cX = c0
		goto fw
	}
	goto dN
fx:
	cZ = cY - 1
	c0 = cX
	goto fz
fy:
	c7 = 1
	goto at
dK:
	c5 = c4 - 1
	c6 = c3
	goto dM
dL:
	c7 = 1
	goto at
dC:
	c8 = *(*int32)(unsafe.Add(a, _consts[203]))
	if c8 == 0 {
		al = y
		goto A
	}
	if c8 <= 0 {
		al = y
		goto A
	}
	kT = *(*int32)(unsafe.Add(a, _consts[204]))
	c9 = c8 - 1
	da = y
fA:
	db = int32(uint32(c9+da) >> 1)
	iI = kT + db<<2
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(iI))))
	if l1 < kU {
		goto fB
	}
	kV = int32(*(*uint16)(unsafe.Add(a, uint32(iI)+2)))
	if uint32(l1&65535) <= uint32(kV) {
		goto fC
	}
	dc = c9
	dd = db + 1
fD:
	if dd <= dc {
		c9 = dc
		da = dd
		goto fA
	}
	goto dH
fB:
	dc = db - 1
	dd = da
	goto fD
fC:
	dk = 1
	goto as
dE:
	di = dh - 1
	dj = dg
	goto dG
dF:
	dk = 1
	goto as
dw:
	dl = *(*int32)(unsafe.Add(a, _consts[205]))
	if dl == 0 {
		am = z
		goto z
	}
	if dl <= 0 {
		am = z
		goto z
	}
	k0 = *(*int32)(unsafe.Add(a, _consts[206]))
	dm = dl - 1
	dn = z
fE:
	do = int32(uint32(dm+dn) >> 1)
	iK = k0 + do<<2
	k1 = int32(*(*uint16)(unsafe.Add(a, uint32(iK))))
	if l1 < k1 {
		goto fF
	}
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(iK)+2)))
	if uint32(l1&65535) <= uint32(k2) {
		goto fG
	}
	dp = dm
	dq = do + 1
fH:
	if dq <= dp {
		dm = dp
		dn = dq
		goto fE
	}
	goto dB
fF:
	dp = do - 1
	dq = dn
	goto fH
fG:
	dx = 1
	goto ar
dy:
	dv = du - 1
	dw = dt
	goto dA
dz:
	dx = 1
	goto ar
dq:
	dy = *(*int32)(unsafe.Add(a, _consts[207]))
	if dy == 0 {
		an = A
		goto y
	}
	if dy <= 0 {
		an = A
		goto y
	}
	k7 = *(*int32)(unsafe.Add(a, _consts[208]))
	dz = dy - 1
	dA = A
fI:
	dB = int32(uint32(dz+dA) >> 1)
	iM = k7 + dB<<2
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(iM))))
	if l1 < k8 {
		goto fJ
	}
	k9 = int32(*(*uint16)(unsafe.Add(a, uint32(iM)+2)))
	if uint32(l1&65535) <= uint32(k9) {
		goto fK
	}
	dC = dz
	dD = dB + 1
fL:
	if dD <= dC {
		dz = dC
		dA = dD
		goto fI
	}
	goto dv
fJ:
	dC = dB - 1
	dD = dA
	goto fL
fK:
	dK = 1
	goto aq
ds:
	dI = dH - 1
	dJ = dG
	goto du
dt:
	dK = 1
	goto aq
dk:
	dL = *(*int32)(unsafe.Add(a, _consts[209]))
	if dL == 0 {
		ao = B
		goto x
	}
	if dL <= 0 {
		ao = B
		goto x
	}
	le = *(*int32)(unsafe.Add(a, _consts[210]))
	dM = dL - 1
	dN = B
fM:
	dO = int32(uint32(dM+dN) >> 1)
	iO = le + dO<<2
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(iO))))
	if l1 < lf {
		goto fN
	}
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(iO)+2)))
	if uint32(l1&65535) <= uint32(lg) {
		goto fO
	}
	dP = dM
	dQ = dO + 1
fP:
	if dQ <= dP {
		dM = dP
		dN = dQ
		goto fM
	}
	goto dp
fN:
	dP = dO - 1
	dQ = dN
	goto fP
fO:
	dX = 1
	goto ap
dm:
	dV = dU - 1
	dW = dT
	goto do
dn:
	dX = 1
	goto ap
de:
	dY = *(*int32)(unsafe.Add(a, _consts[211]))
	if dY == 0 {
		ap = C
		goto w
	}
	if dY <= 0 {
		ap = C
		goto w
	}
	ll = *(*int32)(unsafe.Add(a, _consts[212]))
	dZ = dY - 1
	d0 = C
fQ:
	d1 = int32(uint32(dZ+d0) >> 1)
	iQ = ll + d1<<2
	lm = int32(*(*uint16)(unsafe.Add(a, uint32(iQ))))
	if l1 < lm {
		goto fR
	}
	ln = int32(*(*uint16)(unsafe.Add(a, uint32(iQ)+2)))
	if uint32(l1&65535) <= uint32(ln) {
		goto fS
	}
	d2 = dZ
	d3 = d1 + 1
fT:
	if d3 <= d2 {
		dZ = d2
		d0 = d3
		goto fQ
	}
	goto dj
fR:
	d2 = d1 - 1
	d3 = d0
	goto fT
fS:
	ea = 1
	goto ao
dg:
	d8 = d7 - 1
	d9 = d6
	goto di
dh:
	ea = 1
	goto ao
c8:
	ec = *(*int32)(unsafe.Add(a, _consts[213]))
	if ec == 0 {
		aq = D
		goto v
	}
	if ec <= 0 {
		aq = D
		goto v
	}
	ls = *(*int32)(unsafe.Add(a, _consts[214]))
	ed = ec - 1
	ee = D
fU:
	ef = int32(uint32(ed+ee) >> 1)
	iS = ls + ef<<2
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(iS))))
	if l1 < lt {
		goto fV
	}
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(iS)+2)))
	if uint32(l1&65535) <= uint32(lu) {
		goto fW
	}
	eg = ed
	eh = ef + 1
fX:
	if eh <= eg {
		ed = eg
		ee = eh
		goto fU
	}
	goto dd
fV:
	eg = ef - 1
	eh = ee
	goto fX
fW:
	eo = 1
	goto an
da:
	em = el - 1
	en = ek
	goto dc
db:
	eo = 1
	goto an
c2:
	ep = *(*int32)(unsafe.Add(a, _consts[187]))
	if ep == 0 {
		ar = E
		goto u
	}
	if ep <= 0 {
		ar = E
		goto u
	}
	lz = *(*int32)(unsafe.Add(a, _consts[188]))
	eq = ep - 1
	er = E
fY:
	es = int32(uint32(eq+er) >> 1)
	iU = lz + es<<2
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(iU))))
	if l1 < lA {
		goto fZ
	}
	lB = int32(*(*uint16)(unsafe.Add(a, uint32(iU)+2)))
	if uint32(l1&65535) <= uint32(lB) {
		goto f0
	}
	et = eq
	eu = es + 1
f1:
	if eu <= et {
		eq = et
		er = eu
		goto fY
	}
	goto c7
fZ:
	et = es - 1
	eu = er
	goto f1
f0:
	eB = 1
	goto am
c4:
	ez = ey - 1
	eA = ex
	goto c6
c5:
	eB = 1
	goto am
cW:
	eC = *(*int32)(unsafe.Add(a, _consts[215]))
	if eC == 0 {
		at = G
		goto t
	}
	if eC <= 0 {
		at = G
		goto t
	}
	lG = *(*int32)(unsafe.Add(a, _consts[216]))
	eD = eC - 1
	eE = G
f2:
	eF = int32(uint32(eD+eE) >> 1)
	iW = lG + eF<<2
	lH = int32(*(*uint16)(unsafe.Add(a, uint32(iW))))
	if l1 < lH {
		goto f3
	}
	lI = int32(*(*uint16)(unsafe.Add(a, uint32(iW)+2)))
	if uint32(l1&65535) <= uint32(lI) {
		goto f4
	}
	eG = eD
	eH = eF + 1
f5:
	if eH <= eG {
		eD = eG
		eE = eH
		goto f2
	}
	goto c1
f3:
	eG = eF - 1
	eH = eE
	goto f5
f4:
	eO = 1
	goto al
cY:
	eM = eL - 1
	eN = eK
	goto c0
cZ:
	eO = 1
	goto al
cQ:
	eP = *(*int32)(unsafe.Add(a, _consts[189]))
	if eP == 0 {
		au = H
		goto s
	}
	if eP <= 0 {
		au = H
		goto s
	}
	lN = *(*int32)(unsafe.Add(a, _consts[190]))
	eQ = eP - 1
	eR = H
f6:
	eS = int32(uint32(eQ+eR) >> 1)
	iY = lN + eS<<2
	lO = int32(*(*uint16)(unsafe.Add(a, uint32(iY))))
	if l1 < lO {
		goto f7
	}
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(iY)+2)))
	if uint32(l1&65535) <= uint32(lP) {
		goto f8
	}
	eT = eQ
	eU = eS + 1
f9:
	if eU <= eT {
		eQ = eT
		eR = eU
		goto f6
	}
	goto cV
f7:
	eT = eS - 1
	eU = eR
	goto f9
f8:
	e1 = 1
	goto ak
cS:
	eZ = eY - 1
	e0 = eX
	goto cU
cT:
	e1 = 1
	goto ak
d:
	i2 = 1
	goto cP
cN:
	i1 = base.B2i32(uint32(i0) <= 21)
	goto cO
cH:
	e2 = *(*int32)(unsafe.Add(a, _consts[217]))
	if e2 == 0 {
		av = I
		goto r
	}
	if e2 <= 0 {
		av = I
		goto r
	}
	lU = *(*int32)(unsafe.Add(a, _consts[218]))
	e3 = e2 - 1
	e4 = I
ga:
	e5 = int32(uint32(e3+e4) >> 1)
	i3 = lU + e5<<2
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(i3))))
	if l1 < lV {
		goto gb
	}
	lW = int32(*(*uint16)(unsafe.Add(a, uint32(i3)+2)))
	if uint32(l1&65535) <= uint32(lW) {
		goto gc
	}
	e6 = e3
	e7 = e5 + 1
gd:
	if e7 <= e6 {
		e3 = e6
		e4 = e7
		goto ga
	}
	goto cM
gb:
	e6 = e5 - 1
	e7 = e4
	goto gd
gc:
	fe = 1
	goto aj
cJ:
	fc = fb - 1
	fd = fa
	goto cL
cK:
	fe = 1
	goto aj
cB:
	ff = *(*int32)(unsafe.Add(a, _consts[219]))
	if ff == 0 {
		aw = J
		goto q
	}
	if ff <= 0 {
		aw = J
		goto q
	}
	l6 = *(*int32)(unsafe.Add(a, _consts[220]))
	fg = ff - 1
	fh = J
ge:
	fi = int32(uint32(fg+fh) >> 1)
	i5 = l6 + fi<<2
	l7 = int32(*(*uint16)(unsafe.Add(a, uint32(i5))))
	if l1 < l7 {
		goto gf
	}
	l8 = int32(*(*uint16)(unsafe.Add(a, uint32(i5)+2)))
	if uint32(l1&65535) <= uint32(l8) {
		goto gg
	}
	fj = fg
	fk = fi + 1
gh:
	if fk <= fj {
		fg = fj
		fh = fk
		goto ge
	}
	goto cG
gf:
	fj = fi - 1
	fk = fh
	goto gh
gg:
	fr = 1
	goto ai
cD:
	fp = fo - 1
	fq = fn
	goto cF
cE:
	fr = 1
	goto ai
cv:
	fs = *(*int32)(unsafe.Add(a, _consts[221]))
	if fs == 0 {
		ax = K
		goto p
	}
	if fs <= 0 {
		ax = K
		goto p
	}
	md = *(*int32)(unsafe.Add(a, _consts[222]))
	ft = fs - 1
	fu = K
gi:
	fv = int32(uint32(ft+fu) >> 1)
	i7 = md + fv<<2
	me = int32(*(*uint16)(unsafe.Add(a, uint32(i7))))
	if l1 < me {
		goto gj
	}
	mf = int32(*(*uint16)(unsafe.Add(a, uint32(i7)+2)))
	if uint32(l1&65535) <= uint32(mf) {
		goto gk
	}
	fw = ft
	fx = fv + 1
gl:
	if fx <= fw {
		ft = fw
		fu = fx
		goto gi
	}
	goto cA
gj:
	fw = fv - 1
	fx = fu
	goto gl
gk:
	fE = 1
	goto ah
cx:
	fC = fB - 1
	fD = fA
	goto cz
cy:
	fE = 1
	goto ah
co:
	fF = *(*int32)(unsafe.Add(a, _consts[223]))
	if fF == 0 {
		ay = L
		goto o
	}
	if fF <= 0 {
		ay = L
		goto o
	}
	mk = *(*int32)(unsafe.Add(a, _consts[224]))
	fG = fF - 1
	fH = L
gm:
	fI = int32(uint32(fG+fH) >> 1)
	jc = mk + fI<<2
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(jc))))
	if l1 < ml {
		goto gn
	}
	mm = int32(*(*uint16)(unsafe.Add(a, uint32(jc)+2)))
	if uint32(l1&65535) <= uint32(mm) {
		goto gp
	}
	fJ = fG
	fK = fI + 1
gq:
	if fK <= fJ {
		fG = fJ
		fH = fK
		goto gm
	}
	goto ct
gn:
	fJ = fI - 1
	fK = fH
	goto gq
gp:
	fR = 1
	goto ag
cq:
	fP = fO - 1
	fQ = fN
	goto cs
cr:
	fR = 1
	goto ag
ci:
	fS = *(*int32)(unsafe.Add(a, _consts[191]))
	if fS == 0 {
		az = N
		goto n
	}
	if fS <= 0 {
		az = N
		goto n
	}
	mr = *(*int32)(unsafe.Add(a, _consts[192]))
	fT = fS - 1
	fU = N
gr:
	fV = int32(uint32(fT+fU) >> 1)
	je = mr + fV<<2
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(je))))
	if l1 < ms {
		goto gs
	}
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(je)+2)))
	if uint32(l1&65535) <= uint32(mt) {
		goto gt
	}
	fW = fT
	fX = fV + 1
gu:
	if fX <= fW {
		fT = fW
		fU = fX
		goto gr
	}
	goto cn
gs:
	fW = fV - 1
	fX = fU
	goto gu
gt:
	f4 = 1
	goto af
ck:
	f2 = f1 - 1
	f3 = f0
	goto cm
cl:
	f4 = 1
	goto af
cg:
	if l1 == 32 {
		g = i
		goto c
	}
	if l1 != 160 {
		goto ch
	}
	g = i
	goto c
ca:
	f5 = *(*int32)(unsafe.Add(a, _consts[225]))
	if f5 == 0 {
		aA = O
		goto m
	}
	if f5 <= 0 {
		aA = O
		goto m
	}
	my = *(*int32)(unsafe.Add(a, _consts[226]))
	f6 = f5 - 1
	f7 = O
gv:
	f8 = int32(uint32(f6+f7) >> 1)
	jg = my + f8<<2
	mz = int32(*(*uint16)(unsafe.Add(a, uint32(jg))))
	if l1 < mz {
		goto gw
	}
	mA = int32(*(*uint16)(unsafe.Add(a, uint32(jg)+2)))
	if uint32(l1&65535) <= uint32(mA) {
		goto gx
	}
	f9 = f6
	ga = f8 + 1
gy:
	if ga <= f9 {
		f6 = f9
		f7 = ga
		goto gv
	}
	goto cf
gw:
	f9 = f8 - 1
	ga = f7
	goto gy
gx:
	gh = 1
	goto ae
cc:
	gf = ge - 1
	gg = gd
	goto ce
cd:
	gh = 1
	goto ae
b4:
	gi = *(*int32)(unsafe.Add(a, _consts[227]))
	if gi == 0 {
		aB = P
		goto l
	}
	if gi <= 0 {
		aB = P
		goto l
	}
	mF = *(*int32)(unsafe.Add(a, _consts[228]))
	gj = gi - 1
	gk = P
gz:
	gl = int32(uint32(gj+gk) >> 1)
	ji = mF + gl<<2
	mG = int32(*(*uint16)(unsafe.Add(a, uint32(ji))))
	if l1 < mG {
		goto gA
	}
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(ji)+2)))
	if uint32(l1&65535) <= uint32(mH) {
		goto gB
	}
	gm = gj
	gn = gl + 1
gC:
	if gn <= gm {
		gj = gm
		gk = gn
		goto gz
	}
	goto b9
gA:
	gm = gl - 1
	gn = gk
	goto gC
gB:
	gv = 1
	goto ad
b6:
	gt = gs - 1
	gu = gr
	goto b8
b7:
	gv = 1
	goto ad
bY:
	gw = *(*int32)(unsafe.Add(a, _consts[229]))
	if gw == 0 {
		aC = Q
		goto k
	}
	if gw <= 0 {
		aC = Q
		goto k
	}
	mM = *(*int32)(unsafe.Add(a, _consts[230]))
	gx = gw - 1
	gy = Q
gD:
	gz = int32(uint32(gx+gy) >> 1)
	jk = mM + gz<<2
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(jk))))
	if l1 < mN {
		goto gE
	}
	mO = int32(*(*uint16)(unsafe.Add(a, uint32(jk)+2)))
	if uint32(l1&65535) <= uint32(mO) {
		goto gF
	}
	gA = gx
	gB = gz + 1
gG:
	if gB <= gA {
		gx = gA
		gy = gB
		goto gD
	}
	goto b3
gE:
	gA = gz - 1
	gB = gy
	goto gG
gF:
	gI = 1
	goto ac
b0:
	gG = gF - 1
	gH = gE
	goto b2
b1:
	gI = 1
	goto ac
bS:
	gJ = *(*int32)(unsafe.Add(a, _consts[231]))
	if gJ == 0 {
		aD = R
		goto j
	}
	if gJ <= 0 {
		aD = R
		goto j
	}
	mT = *(*int32)(unsafe.Add(a, _consts[232]))
	gK = gJ - 1
	gL = R
gH:
	gM = int32(uint32(gK+gL) >> 1)
	jm = mT + gM<<2
	mU = int32(*(*uint16)(unsafe.Add(a, uint32(jm))))
	if l1 < mU {
		goto gI
	}
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(jm)+2)))
	if uint32(l1&65535) <= uint32(mV) {
		goto gJ
	}
	gN = gK
	gO = gM + 1
gK:
	if gO <= gN {
		gK = gN
		gL = gO
		goto gH
	}
	goto bX
gI:
	gN = gM - 1
	gO = gL
	goto gK
gJ:
	gV = 1
	goto ab
bU:
	gT = gS - 1
	gU = gR
	goto bW
bV:
	gV = 1
	goto ab
bM:
	gW = *(*int32)(unsafe.Add(a, _consts[233]))
	if gW == 0 {
		aE = S
		goto i
	}
	if gW <= 0 {
		aE = S
		goto i
	}
	m0 = *(*int32)(unsafe.Add(a, _consts[234]))
	gX = gW - 1
	gY = S
gL:
	gZ = int32(uint32(gX+gY) >> 1)
	jo = m0 + gZ<<2
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(jo))))
	if l1 < m1 {
		goto gM
	}
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(jo)+2)))
	if uint32(l1&65535) <= uint32(m2) {
		goto gN
	}
	g0 = gX
	g1 = gZ + 1
gO:
	if g1 <= g0 {
		gX = g0
		gY = g1
		goto gL
	}
	goto bR
gM:
	g0 = gZ - 1
	g1 = gY
	goto gO
gN:
	g8 = 1
	goto aa
bO:
	g6 = g5 - 1
	g7 = g4
	goto bQ
bP:
	g8 = 1
	goto aa
bG:
	g9 = *(*int32)(unsafe.Add(a, _consts[193]))
	if g9 == 0 {
		aF = T
		goto h
	}
	if g9 <= 0 {
		aF = T
		goto h
	}
	m7 = *(*int32)(unsafe.Add(a, _consts[194]))
	ha = g9 - 1
	hb = T
gP:
	hc = int32(uint32(ha+hb) >> 1)
	jq = m7 + hc<<2
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(jq))))
	if l1 < m8 {
		goto gQ
	}
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(jq)+2)))
	if uint32(l1&65535) <= uint32(m9) {
		goto gR
	}
	hd = ha
	he = hc + 1
gS:
	if he <= hd {
		ha = hd
		hb = he
		goto gP
	}
	goto bL
gQ:
	hd = hc - 1
	he = hb
	goto gS
gR:
	hl = 1
	goto Z
bI:
	hj = hi - 1
	hk = hh
	goto bK
bJ:
	hl = 1
	goto Z
bA:
	hm = *(*int32)(unsafe.Add(a, _consts[235]))
	if hm == 0 {
		aG = U
		goto g
	}
	if hm <= 0 {
		aG = U
		goto g
	}
	ne = *(*int32)(unsafe.Add(a, _consts[236]))
	hn = hm - 1
	ho = U
gT:
	hp = int32(uint32(hn+ho) >> 1)
	js = ne + hp<<2
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(js))))
	if l1 < nf {
		goto gU
	}
	ng = int32(*(*uint16)(unsafe.Add(a, uint32(js)+2)))
	if uint32(l1&65535) <= uint32(ng) {
		goto gV
	}
	hq = hn
	hr = hp + 1
gW:
	if hr <= hq {
		hn = hq
		ho = hr
		goto gT
	}
	goto bF
gU:
	hq = hp - 1
	hr = ho
	goto gW
gV:
	hy = 1
	goto Y
bC:
	hw = hv - 1
	hx = hu
	goto bE
bD:
	hy = 1
	goto Y
bs:
	nl = base.B2i32(aP < 0)
	if aP < 0 {
		goto gX
	}
	hC = hB + 1
gY:
	if aP < 0 {
		goto gZ
	}
	hD = hz
g0:
	if hC <= hD {
		hz = hD
		hA = hC
		goto br
	}
	jx = -1
	goto bz
gX:
	hC = hA
	goto gY
gZ:
	hD = hB - 1
	goto g0
bt:
	hE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[237])))
	if hE == 0 {
		W = h
		goto e
	}
	if hE <= 0 {
		W = h
		goto e
	}
	nm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[238])))
	hF = hE - 1
	hG = h
g1:
	hH = int32(uint32(hF+hG) >> 1)
	jv = nm + hH<<2
	nn = int32(*(*uint16)(unsafe.Add(a, uint32(jv))))
	if l1 < nn {
		goto g2
	}
	no = int32(*(*uint16)(unsafe.Add(a, uint32(jv)+2)))
	if uint32(l1&65535) <= uint32(no) {
		goto g3
	}
	hI = hF
	hJ = hH + 1
g4:
	if hJ <= hI {
		hF = hI
		hG = hJ
		goto g1
	}
	goto by
g2:
	hI = hH - 1
	hJ = hG
	goto g4
g3:
	hQ = 1
	goto X
bv:
	hO = hN - 1
	hP = hM
	goto bx
bw:
	hQ = 1
	goto X
bn:
	ns = 23249276
	X = 0
	if uint32(l1) <= 65535 {
		goto g5
	}
	hX = *(*int32)(unsafe.Add(a, _consts[239]))
	if hX == 0 {
		aH = X
		goto M
	}
	if hX <= 0 {
		aH = X
		goto M
	}
	nw = *(*int32)(unsafe.Add(a, _consts[240]))
	hY = hX - 1
	hZ = X
g6:
	h0 = int32(uint32(hY+hZ) >> 1)
	jA = nw + h0<<3
	nx = *(*int32)(unsafe.Add(a, uint32(jA)))
	if uint32(l1) < uint32(nx) {
		goto g7
	}
	ny = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	if uint32(l1) <= uint32(ny) {
		goto g8
	}
	h1 = hY
	h2 = h0 + 1
g9:
	if h2 <= h1 {
		hY = h1
		hZ = h2
		goto g6
	}
ha:
	aH = 0
M:
	h3 = aH
aE:
	if h3 != 0 {
		b = aK
		c = d
		goto a
	}
	nz = 23249416
	Y = 0
	if uint32(l1) <= 65535 {
		goto hb
	}
	ia = *(*int32)(unsafe.Add(a, _consts[241]))
	if ia == 0 {
		aI = Y
		goto N
	}
	if ia <= 0 {
		aI = Y
		goto N
	}
	nD = *(*int32)(unsafe.Add(a, _consts[242]))
	ib = ia - 1
	ic = Y
hc:
	id = int32(uint32(ib+ic) >> 1)
	jC = nD + id<<3
	nE = *(*int32)(unsafe.Add(a, uint32(jC)))
	if uint32(l1) < uint32(nE) {
		goto hd
	}
	nF = *(*int32)(unsafe.Add(a, uint32(jC)+4))
	if uint32(l1) <= uint32(nF) {
		goto he
	}
	ie = ib
	ig = id + 1
hf:
	if ig <= ie {
		ib = ie
		ic = ig
		goto hc
	}
hg:
	aI = 0
N:
	ih = aI
aF:
	b = base.B2i32(ih != 0)
	c = d
	goto a
g5:
	hR = *(*int32)(unsafe.Add(a, _consts[243]))
	if hR == 0 {
		aH = X
		goto M
	}
	if hR <= 0 {
		aH = X
		goto M
	}
	nt = *(*int32)(unsafe.Add(a, _consts[244]))
	hS = hR - 1
	hT = X
hh:
	hU = int32(uint32(hS+hT) >> 1)
	jz = nt + hU<<2
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(jz))))
	if l1 < nu {
		goto hi
	}
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(jz)+2)))
	if uint32(l1&65535) <= uint32(nv) {
		goto hj
	}
	hV = hS
	hW = hU + 1
hk:
	if hW <= hV {
		hS = hV
		hT = hW
		goto hh
	}
	goto ha
hi:
	hV = hU - 1
	hW = hT
	goto hk
hj:
	h3 = 1
	goto aE
g7:
	h1 = h0 - 1
	h2 = hZ
	goto g9
g8:
	h3 = 1
	goto aE
hb:
	h4 = *(*int32)(unsafe.Add(a, _consts[245]))
	if h4 == 0 {
		aI = Y
		goto N
	}
	if h4 <= 0 {
		aI = Y
		goto N
	}
	nA = *(*int32)(unsafe.Add(a, _consts[246]))
	h5 = h4 - 1
	h6 = Y
hl:
	h7 = int32(uint32(h5+h6) >> 1)
	jB = nA + h7<<2
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(jB))))
	if l1 < nB {
		goto hm
	}
	nC = int32(*(*uint16)(unsafe.Add(a, uint32(jB)+2)))
	if uint32(l1&65535) <= uint32(nC) {
		goto hn
	}
	h8 = h5
	h9 = h7 + 1
ho:
	if h9 <= h8 {
		h5 = h8
		h6 = h9
		goto hl
	}
	goto hg
hm:
	h8 = h7 - 1
	h9 = h6
	goto ho
hn:
	ih = 1
	goto aF
hd:
	ie = id - 1
	ig = ic
	goto hf
he:
	ih = 1
	goto aF
}
func Fn13849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, ax, l, I, s, ay, az, aA, n, aB, t, J, K, i, L, N int32
	var aC, u, O, aD, P, aE, Q, aF, R, S, T, v, U, aG, V, aH int32
	var W, j, aI, aJ, aK, B, aL, e, g, w, X, aM, aN, o, aO, aP int32
	var Y, aQ, aR, aS, h, C, p, d, b, c, D, aT, aU, aV, Z, aW int32
	var aX, x, aa, ab, aY, k, E, aZ, ac, ad, ae, F, G, a0, a1, a2 int32
	var a3, f, a4, af, a5, a6, a7, ag, a8, a9, ba, ah, bb, ai, aj, ak int32
	var bc, bd, be, bf, H, al, y, am, q, an, bg, bh, ao, ap, aq, r int32
	var ar, as, at, bi, au, bj, bk, bl, av, aw, bm, z int32
	A = 0
	ax = m.G0
	l = ax - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	I = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	s = I + 68
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l2 & 128
	if n == A {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	if aB != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t == 0 {
		goto g
	}
	J = t & 3
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 4 <= uint32(t) {
		goto s
	}
	T = K
t:
	v = T + 12
	U = J
u:
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aG & -4
	V = U - 1
	if V != 0 {
		v = v + 36
		U = V
		goto u
	}
g:
	aH = *(*int32)(unsafe.Add(a, uint32(I)+72))
	W = aH + 31
	j = Fn15811(m, W, 28, 8978550, 819)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if j != 0 {
		goto v
	}
	Fn15026(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	Fn15027(m, 8978550, 821, 8526777)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	B = 0
	Fn13998(m, l0, 80, 524303, B, B)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	z = B
h:
	m.G0 = l + 16
	return z
s:
	i = K
	L = t & -4
w:
	N = i + 12
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	u = -4
	*(*int32)(unsafe.Add(a, uint32(N))) = aC & u
	O = i + 48
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aD & u
	P = i + 84
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aE & u
	Q = i + 120
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF & u
	R = i + 144
	S = L - 4
	if S != 0 {
		i = R
		L = S
		goto w
	}
	if J == 0 {
		goto g
	}
	T = R
	goto t
v:
	e = aA
	g = ay
	w = A
f:
	switch g {
	case 0:
		goto x
	case 1:
		goto k
	default:
	}
	if g&-2 == 2 {
		goto k
	}
	X = g - 4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	o = aM | aN<<8
	if uint32(o) <= uint32(X) {
		goto y
	}
k:
	Fn15026(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	Fn15027(m, 8978550, 832, 8526777)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	Y = 0
	Fn13998(m, l0, 50, 110, Y, Y)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
i:
	Fn15908(m, j, 8978550, 916)
	a = m.M
	bm = m.ExcPending
	if bm == 0 {
		z = 0
		goto h
	}
b:
	return 0
x:
	if l5 != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	aw = 1
	if l4 == 0 {
		z = aw
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = W
	z = aw
	goto h
y:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	h = X - o
	C = e + 4
	p = C + o
	d = aS | aR<<8
	if d <= 13171 {
		goto B
	}
	if d <= 64999 {
		goto C
	}
	if d == 65000 {
		goto D
	}
	if d == 65037 {
		goto E
	}
	if d != 65281 {
		goto j
	}
	b = 0
	c = 23326912
a:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D&l2 == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+116))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+40)))
	if aV&8 != 0 {
		goto F
	}
	if D&2 != 0 {
		goto c
	}
G:
	f = j + b*28
H:
	if f == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a4 == 1 {
		goto c
	}
	if n == 0 {
		goto m
	}
	if d != 41 {
		goto m
	}
	if h != 0 {
		goto c
	}
m:
	af = base.I32_div_s(f-j, int32(28))
	if l2&24704 != 0 {
		goto d
	}
	if 30 < uint32(af) {
		goto d
	}
	if d == 18 {
		goto d
	}
	if d == 44 {
		goto d
	}
	if d == 65281 {
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(af+(l0+2052)))))
	if a5&2 != 0 {
		goto d
	}
	if base.B2i32(l2&256 != 0)&base.B2i32(d == 65000) != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	Fn15027(m, 8978550, 880, 8526777)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	ag = 0
	Fn13998(m, l0, 110, 217, ag, ag)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	aj = w + ai
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+2084))
	if ak == 0 {
		e = p
		g = h
		w = aj
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+2088))
	m.T0[ak].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, bc, base.B2i32(bd == 0), d, C, o, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	e = p
	g = h
	w = aj
	goto f
c:
	Fn15026(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	Fn15027(m, 8978550, 845, 8526777)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	ah = 0
	Fn13998(m, l0, 47, 110, ah, ah)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	goto i
l:
	if n == 0 {
		e = p
		g = h
		goto f
	}
	if d != 41 {
		e = p
		g = h
		goto f
	}
	if h == 0 {
		e = p
		g = h
		goto f
	}
	goto c
j:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Z
	if n == Z {
		x = int32(uint32(l2^-1)>>7) & 2
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	if aW == 1 {
		goto I
	}
J:
	x = 1
n:
	aa = l + 12
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ab != 0 {
		goto K
	}
L:
	ae = 0
M:
	F = ae
N:
	if F == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if G&l2 == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+116))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+40)))
	if a2&8 != 0 {
		goto O
	}
	if G&2 != 0 {
		goto c
	}
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	f = j + a3*28 + 868
	goto H
Q:
	b = 30
	c = 23327992
	goto a
R:
	b = 29
	c = 23327956
	goto a
E:
	b = 27
	c = 23327884
	goto a
S:
	b = 26
	c = 23327848
	goto a
T:
	b = 25
	c = 23327812
	goto a
U:
	b = 24
	c = 23327776
	goto a
D:
	b = 23
	c = 23327740
	goto a
V:
	b = 22
	c = 23327704
	goto a
W:
	b = 21
	c = 23327668
	goto a
X:
	b = 20
	c = 23327632
	goto a
Y:
	b = 19
	c = 23327596
	goto a
Z:
	b = 18
	c = 23327560
	goto a
aa:
	b = 17
	c = 23327524
	goto a
ab:
	b = 16
	c = 23327488
	goto a
ac:
	b = 15
	c = 23327452
	goto a
ad:
	b = 14
	c = 23327416
	goto a
ae:
	b = 13
	c = 23327380
	goto a
af:
	b = 12
	c = 23327344
	goto a
ag:
	b = 11
	c = 23327308
	goto a
ah:
	b = 10
	c = 23327272
	goto a
ai:
	b = 9
	c = 23327236
	goto a
aj:
	b = 8
	c = 23327200
	goto a
ak:
	b = 7
	c = 23327164
	goto a
al:
	b = 6
	c = 23327128
	goto a
am:
	b = 5
	c = 23327092
	goto a
an:
	b = 4
	c = 23327056
	goto a
ao:
	b = 3
	c = 23327020
	goto a
ap:
	b = 2
	c = 23326984
	goto a
aq:
	b = 1
	c = 23326948
	goto a
B:
	switch d {
	case 0:
		goto aq
	case 1:
		goto ap
	default:
		goto j
	case 5:
		goto ak
	case 10:
		goto am
	case 11:
		goto an
	case 12:
		goto ao
	case 13:
		goto Z
	case 14:
		goto ah
	case 16:
		goto ai
	case 18:
		goto af
	case 19:
		goto ab
	case 20:
		goto aa
	case 21:
		goto R
	case 22:
		goto ag
	case 23:
		goto ae
	case 27:
		goto U
	case 35:
		goto al
	case 41:
		goto Q
	case 42:
		goto T
	case 43:
		goto Y
	case 44:
		goto V
	case 45:
		goto X
	case 47:
		goto S
	case 49:
		goto ac
	case 50:
		goto ad
	case 51:
		goto W
	}
C:
	if d == 13172 {
		goto aj
	}
	if d != 64768 {
		goto j
	}
	b = 28
	c = 23327920
	goto a
F:
	if D&1 == 0 {
		goto G
	}
	goto c
I:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	if aX == 1 {
		x = 0
		goto n
	}
	goto J
K:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	k = aY
	E = 0
ar:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if d != aZ {
		goto o
	}
	if x == 2 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if x == ac {
		goto p
	}
	if ac != 2 {
		goto o
	}
p:
	if aa == 0 {
		ae = k
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = E
	F = k
	goto N
o:
	ad = E + 1
	if ab != ad {
		k = k + 36
		E = ad
		goto ar
	}
	goto L
O:
	if G&1 == 0 {
		goto P
	}
	goto c
z:
	H = l2 & 2048
	al = int32(uint32(H) >> 11)
	y = -1116
as:
	am = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[247])))
	if am == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[248])))
	if q&l2 == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(an)+116))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+40))
	ao = bh & 8
	if H|ao == 0 {
		goto at
	}
	if q&4 == 0 {
		r = al
		goto q
	}
	aq = 0
	if base.B2i32(H != 0)&base.B2i32(ao == aq) == aq {
		goto e
	}
	r = al
q:
	if r != 0 {
		goto au
	}
	ar = 0
av:
	if ar != 0 {
		goto e
	}
	as = q & 32
	at = 0
	if base.B2i32(as == at)|base.B2i32(n != at)|r != 1 {
		goto e
	}
	if as != 0 {
		goto aw
	}
ax:
	if q&64 != 0 {
		goto ay
	}
r:
	bk = m.T0[am].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk == 0 {
		goto i
	}
e:
	av = y + 36
	if av != 0 {
		y = av
		goto as
	}
	goto A
at:
	ap = *(*int32)(unsafe.Add(a, uint32(an)))
	r = base.B2i32(771 < ap) & base.B2i32(ap != 65536)
	goto q
au:
	ar = q & 16
	goto av
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	au = 0
	if r|base.B2i32(bi == au) == au {
		goto e
	}
	goto ax
ay:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if bj != 0 {
		goto e
	}
	goto r
	goto r
}
func Fn14615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, c, aA, f, aB, N, o, aC, B, aD, C, aE, O, aF, P int32
	var Q, aG, aH, R, aI, S, aJ, T, aK, g, aL, aM, aN, D, aO, aP int32
	var U, aQ, aR, V, aS, aT, aU, aV, aW, E, aX, aY, aZ, a0, a1, a2 int32
	var W, a3, a4, a5, a6, a7, F, a8, X, a9, ba, bb, bc, G, H, bd int32
	var be, bf, bg, bh, bi, Y, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, Z, bw, bx, aa, p, by, ab, bz, ac, ad, bA, bB, ae int32
	var bC, af, q, h, bD, bE, bF, ag, bG, bH, bI, bJ, bK, ah, ai, I int32
	var bL, bM, bN, aj, bO, bP, bQ, bR, bS, J, bT, K, bU, ak, bV, al int32
	var i, bW, bX, bY, am, bZ, b0, b1, u, j, b2, an, k, b3, b4, b5 int32
	var L, b6, b7, b8, b9, ao, ca, cb, cc, cd, ce, cf, cg, ch, ci, ap int32
	var cj, ck, cl, cm, e, aq, cn, co, cp, ar, cq, cr, l, cs, ct, cu int32
	var cv, cw, as, cx, cy, cz, cA, at, au, av, cB, cC, cD, n, cE, cF int32
	var cG, cH, cI, aw, cJ, cK, cL, cM, v, cN, cO, cP, cQ, cR, cS, r int32
	var s, cT, cU, w, cV, cW, ax, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var ay, az, x, y, z, A, c6, c7, c8, d int32
	_, _, _, _, _ = aT, aV, a4, a9, cs
	b = 0
	t = m.G0
	c = t + -64
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aA {
	case 0:
		goto m
	default:
	case 2:
		goto n
	case 3:
		goto o
	case 5:
		goto p
	}
	Fn15026(m)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn15027(m, 8976183, 1046, 8452176)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ax = 0
	Fn15028(m, 46, 155, ax, ax)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	d = b
b:
	m.G0 = c - -64
	return d
c:
	Fn15124(m, x)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn15910(m, z, A, 8976183, 1024)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Fn15126(m, y)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	d = 0
	goto b
j:
	az = 0
	x = az
	y = az
	z = ay
	A = b
	goto c
q:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	Fn15910(m, c0, c1, 8976183, 1015)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = j
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = c3
	Fn15124(m, i)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn15126(m, k)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	d = 1
	goto b
p:
	cm = m.G0
	e = cm - 16
	m.G0 = e
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cn != 5 {
		goto r
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	cs = Fn14610(m, l0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if cu == 0 {
		goto s
	}
	cy = Fn14609(m, l1, 1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l)+36))
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	av = *(*int32)(unsafe.Add(a, uint32(at)))
	cB = Fn15512(m, cA, 0, e+12, au, av)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB <= 0 {
		w = b
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = Fn15905(m, cD, 8983432, 405)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if n == 0 {
		goto u
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l)+36))
	cG = Fn15512(m, cF, n, e+12, au, av)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG <= 0 {
		r = n
		s = b
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+32))
	cJ = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	cL = Fn14601(m, e+8, e+4, n, cI, cJ, cK, l, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		r = n
		s = b
		goto d
	}
	v = Fn14610(m, l0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(v)+20))
	Fn15910(m, cO, cP, 8983432, 418)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = cS
	r = n
	s = 1
d:
	cT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn15910(m, r, cT, 8983432, 424)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	w = s
g:
	m.G0 = e + 16
	d = w
	goto b
o:
	ck = Fn14642(m, l0, l1, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d = ck
	goto b
n:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aa
	if l0 != 0 {
		goto v
	}
	p = aa
w:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = Fn16144(m, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if ab == 1059 {
		goto x
	}
	ac = 0
y:
	if ab == 23 {
		goto z
	}
	ad = ac
A:
	switch ad - 1 {
	case 0, 1:
		goto B
	default:
	}
	Fn15026(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn15027(m, 8976183, 57, 8809455)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ae = 0
	Fn15028(m, 46, 107, ae, ae)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d = b
	goto b
m:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = N
	if l0 != 0 {
		goto C
	}
	o = N
D:
	if o == 0 {
		goto E
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	B = aC
F:
	if o == 0 {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	C = aD
H:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = Fn16144(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if O == 1059 {
		goto I
	}
	P = 0
J:
	if O == 23 {
		goto K
	}
	Q = P
L:
	switch Q - 1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	Fn15026(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15027(m, 8976183, 57, 8809455)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	R = 0
	Fn15028(m, 46, 107, R, R)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	g = b
e:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aL == 0 {
		goto O
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(U)+36))
	if aQ == 0 {
		G = b
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if aR != 0 {
		G = b
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	aT = Fn16143(m, c, 50, aS, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn15030(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	E = Fn15145(m, B, c, C)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if E != 0 {
		X = E
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	aZ = Fn16144(m, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn16136(m, aZ)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	W = Fn15569(m, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if W != 0 {
		X = W
		goto k
	}
	a4 = Fn15033(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15027(m, 8976183, 628, 8452255)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 46, 148, F, F)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = F
	goto b
C:
	o = l0 + 8
	goto D
E:
	B = 0
	goto F
G:
	C = 0
	goto H
N:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T == 0 {
		g = b
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(T)+12))
	g = aK
	goto e
M:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S == 0 {
		g = b
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	g = aJ
	goto e
a:
	return 0
I:
	P = 2
	goto J
K:
	Q = 1
	goto L
O:
	Fn15026(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn15027(m, 8976183, 608, 8452255)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 46, 133, D, D)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = D
	goto b
h:
	H = Fn15713(m, B, aB, C)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = H
	if H == 0 {
		goto f
	}
	be = Fn15052(m, H)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be <= 0 {
		goto f
	}
	bg = Fn14609(m, l1, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(Y)))
	bl = Fn15054(m, bi, t+-4, t+-8, G, bj, bk)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl <= 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Fn15910(m, bn, bo, 8976183, 655)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Fn15712(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	d = 1
	goto b
k:
	a9 = Fn15031(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Fn15124(m, E)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	G = bb
	goto h
f:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Fn15712(m, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Z
	bw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Fn15908(m, bw, 8976183, 663)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = Z
	goto b
v:
	p = l0 + 8
	goto w
B:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if af == 0 {
		d = b
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if q == 0 {
		d = b
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bD == 0 {
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = Fn16144(m, bI)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ah = bJ - 788
	ai = 3
	if uint32(ah) < uint32(ai) {
		goto Q
	}
	I = 0
R:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if I != bL {
		goto S
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bQ <= 15 {
		goto T
	}
	switch I - 16 {
	case 0:
		K = 9067482
		goto i
	default:
	case 8:
		goto U
	case 16:
		goto V
	}
W:
	Fn15026(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn15027(m, 8976183, 990, 8452323)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	am = 0
	Fn15028(m, 46, 118, am, am)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ay = 0
	goto j
x:
	ac = 2
	goto y
z:
	ad = 1
	goto A
P:
	Fn15026(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn15027(m, 8976183, 971, 8452323)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ag = 0
	Fn15028(m, 46, 130, ag, ag)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d = b
	goto b
Q:
	I = ah<<(uint(ai)%32) + 16
	goto R
S:
	Fn15026(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn15027(m, 8976183, 977, 8452323)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aj = 0
	Fn15028(m, 46, 118, aj, aj)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d = b
	goto b
T:
	Fn15026(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn15027(m, 8976183, 984, 8452323)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 46, 117, J, J)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ay = J
	goto j
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	u = b1 - 8
	j = Fn15905(m, u, 8976183, 995)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if j == 0 {
		goto Y
	}
	k = Fn15125(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if k == 0 {
		goto Z
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b8 = Fn15138(m, k, i, b7, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ao)))
	cc = Fn15133(m, k, j, c, ca, cb)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	cf = Fn15136(m, k, j+ce, t+-4)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		goto q
	}
l:
	Fn15026(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn15027(m, 8976183, 1010, 8452323)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ap = 0
	Fn15028(m, 46, 157, ap, ap)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	x = i
	y = k
	z = j
	A = u
	goto c
i:
	if p == 0 {
		goto aa
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	ak = bU
ab:
	if p == 0 {
		goto ac
	}
	bV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	al = bV
ad:
	i = Fn15145(m, ak, K, al)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if i != 0 {
		goto X
	}
	goto W
V:
	K = 9067495
	goto i
U:
	K = 9067518
	goto i
aa:
	ak = 0
	goto ab
ac:
	al = 0
	goto ad
Y:
	an = 0
	x = i
	y = an
	z = an
	A = u
	goto c
Z:
	Fn15026(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn15027(m, 8976183, 1001, 8452323)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	L = 0
	Fn15028(m, 46, 524294, L, L)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	x = i
	y = L
	z = j
	A = u
	goto c
r:
	Fn15026(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn15027(m, 8983432, 383, 8452286)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ar = 0
	Fn15028(m, 46, 197, ar, ar)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	w = b
	goto g
s:
	Fn15026(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn15027(m, 8983432, 392, 8452286)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	as = 0
	Fn15028(m, 46, 133, as, as)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	w = b
	goto g
t:
	r = 0
	s = b
	goto d
u:
	r = 0
	s = b
	goto d
}
func Fn15141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aB, b, L, aC, aD, N, aE, aF, aG, aH, O, aI, p, P, aJ int32
	var q, Q, aK, r, s, d, e, R, S, T, f, U, V, t, W, u int32
	var X, g, h, aL, aM, Y, aN, v, aO, aP, aQ, Z, aR, aa, ab, ac int32
	var ad, w, x, aS, aT, aU, aV, y, aW, F, aX, aY, aZ, a0, a1, ae int32
	var af, ag, ah, ai, i, a2, a3, aj, z, ak, a4, a5, a6, al, a7, A int32
	var a8, B, G, a9, H, ba, bb, bc, bd, be, am, an, ao, ap, aq, j int32
	var bf, bg, k, bh, bi, bj, ar, C, bk, bl, bm, as, bn, D, bo, I int32
	var J, bp, bq, br, bs, bt, at, au, av, aw, ax, l, bu, bv, bw, bx int32
	var n, by, bz, bA, bB, o, bC, bD, K, bE, c int32
	var bF, bG, bH, bI, ay, bJ, bK, bL, bM, bN, bO, bP, bQ, az, bR, bS int64
	var bT, bU, bV, bW, bX, bY, aA, bZ, b0 int64
	E = 0
	aB = m.G0
	b = aB - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2
	base.MemoryFill(m, b+32, E, int32(80))
	if l0 != 0 {
		goto i
	}
j:
	Fn15026(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	Fn15027(m, 8987827, 935, 8703747)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	N = 0
	Fn15028(m, 6, 131, N, N)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	c = E
a:
	m.G0 = b + 128
	return c
k:
	aF = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if aF == 0 {
		goto l
	}
	p = 1
	switch l1 {
	case 0:
		c = p
		goto a
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		ad = p
		goto f
	case 4:
		goto o
	case 5:
		U = p
		goto g
	case 6:
		goto p
	default:
	case 9:
		goto q
	case 16:
		goto r
	case 17:
		X = p
		goto h
	case 18:
		goto s
	case 19:
		goto t
	case 20:
		goto u
	case 22:
		goto v
	case 23:
		goto w
	case 24:
		goto x
	case 25:
		goto y
	case 26:
		goto z
	case 28:
		goto A
	case 39:
		goto B
	}
C:
	Fn15026(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	Fn15027(m, 8987827, 1123, 8703747)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	K = 0
	Fn15028(m, 6, 133, K, K)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	c = K
	goto a
i:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		goto k
	}
	goto j
b:
	return 0
l:
	Fn15026(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	Fn15027(m, 8987827, 940, 8703747)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	O = 0
	Fn15028(m, 6, 132, O, O)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	c = E
	goto a
e:
	if o != -1 {
		c = o
		goto a
	}
	goto C
d:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bA = Fn15489(m, by, bz, b+32)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	o = bA
	goto e
p:
	n = b + 32
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(n))) = 8406217
	goto d
c:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bw = Fn15490(m, bu, bv, b+32)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	o = bw
	goto e
w:
	if l2 < 0 {
		goto D
	}
	l = b + 32
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(l))) = 8406636
	goto c
z:
	j = b + 32
	bf = *(*int32)(unsafe.Add(a, uint32(l3)))
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(j))) = 8969146
	k = b + 12
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(k))) = 8675177
	bj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bT = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bU
	ar = 12
	C = b + ar
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l3 + ar
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(C))) = 8780577
	bk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	bV = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bW
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	as = Fn15490(m, bl, bm, b+32)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if as <= 0 {
		c = as
		goto a
	}
	D = b + 12
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(D))) = 8686746
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	bX = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	I = b + 12
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(I))) = aA
	J = b + 52
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bp
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(J))) = b0
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bs = Fn15489(m, bq, br, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+124))
	au = 0
	if au < at {
		goto E
	}
	av = au
F:
	aw = 0
	if aw < bs {
		goto G
	}
	ax = aw
H:
	c = ax
	goto a
y:
	if l2 < 16 {
		goto I
	}
	i = b + 32
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(i))) = 8949971
	aj = 12
	z = b + aj
	ak = l3 + aj
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(z))) = 8780577
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	bL = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bM
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	al = Fn15490(m, a5, a6, b+32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if al <= 0 {
		c = al
		goto a
	}
	A = b + 12
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(A))) = 8686651
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a8
	bN = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	B = b + 12
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(B))) = 8780577
	G = b + 52
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = a9
	bP = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(G))) = bQ
	H = b + 12
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	az = 0
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(H))) = az
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bR = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bd = Fn15489(m, bb, bc, b+32)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+124))
	an = 0
	if an < am {
		goto J
	}
	ao = an
K:
	ap = 0
	if ap < bd {
		goto L
	}
	aq = ap
M:
	c = aq
	goto a
A:
	x = b + 32
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(x))) = 8767722
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aU = Fn15490(m, aS, aT, b+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU <= 0 {
		goto N
	}
	y = b + 12
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(y))) = 8389608
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	bH = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	F = b + 12
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(F))) = ay
	aX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bK
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	a0 = Fn15489(m, aY, aZ, b+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	af = 0
	if af < ae {
		goto O
	}
	ag = af
P:
	ah = 0
	if ah < a0 {
		goto Q
	}
	ai = ah
R:
	c = ai
	goto a
f:
	w = b + 32
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(w))) = 8507675
	if ad != 0 {
		goto c
	}
	goto d
n:
	ad = 0
	goto f
v:
	h = b + 32
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(h))) = 8949934
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Y = Fn15490(m, aL, aM, b+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if Y <= 0 {
		o = Y
		goto e
	}
	v = b + 12
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(v))) = 8938068
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	bF = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Z = Fn15489(m, aP, aQ, b+32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if Z <= 0 {
		o = Z
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ab = 0
	if ab < aa {
		goto S
	}
	ac = ab
T:
	c = ac
	goto a
h:
	g = b + 32
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 8767714
	if X != 0 {
		goto c
	}
	goto d
r:
	X = 0
	goto h
B:
	W = 0
	if l2 < W {
		c = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	u = b + 32
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(u))) = 8934652
	goto c
g:
	V = 0
	if l2 < V {
		c = V
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	t = b + 32
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(t))) = 8553673
	if U != 0 {
		goto c
	}
	goto d
o:
	U = 0
	goto g
x:
	T = 0
	if l2 < T {
		c = T
		goto a
	}
	f = b + 32
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = 8426419
	goto c
t:
	e = b + 32
	if l2 < 0 {
		goto U
	}
	S = l2
V:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8688123
	goto d
s:
	d = b + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8896029
	goto c
u:
	if uint32(l2-9) < 4294967289 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2 ^ 15
	s = b + 32
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(s))) = 8686228
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = -1
	goto c
q:
	Q = 0
	if l2 < Q {
		c = Q
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aK == l2 {
		c = 1
		goto a
	}
	r = b + 32
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(r))) = 8686228
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = -1
	goto c
m:
	P = 0
	if l2 < P {
		c = P
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aJ == l2 {
		c = 1
		goto a
	}
	q = b + 32
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(q))) = 8686214
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = -1
	goto c
W:
	c = 0
	goto a
U:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	S = R
	goto V
S:
	ac = aa
	goto T
N:
	c = 0
	goto a
O:
	ag = ae
	goto P
Q:
	ai = ag
	goto R
I:
	c = 0
	goto a
J:
	ao = am
	goto K
L:
	aq = ao
	goto M
E:
	av = at
	goto F
G:
	ax = av
	goto H
D:
	c = -1
	goto a
}
func Fn16317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, a0, b, d, l, g, n, W, X, h, Y, Z, x, y, o, p int32
	var aa, a1, ab, ac, a2, a3, a4, a5, i, ad, z, j, q, a6, A, a7 int32
	var ae, B, af, ag, a8, a9, ba, ah, bb, ai, aj, ak, bc, al, am, bd int32
	var be, bf, an, C, ao, bg, ap, bh, aq, bi, bj, bk, r, D, bl, bm int32
	var bn, E, bo, bp, bq, ar, br, s, bs, as, at, bt, bu, bv, au, F int32
	var av, bw, aw, ax, bx, ay, G, H, I, az, by, aA, f, e, t, aB int32
	var bz, aC, u, aD, J, K, L, aE, bA, aF, N, O, P, k, aG, aH int32
	var aI, bB, aJ, aK, bC, bD, bE, Q, bF, bG, bH, bI, aL, bJ, aM, aN int32
	var R, aO, bK, aP, bL, bM, bN, bO, bP, bQ, bR, bS, aQ, aR, aS, S int32
	var aT, bT, aU, bU, bV, bW, v, bX, T, c int32
	var aV, bY, U, aW, aX, V, aY, aZ int64
	w = 0
	aV = 0
	a0 = m.G0
	b = a0 - 1168
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	l = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	switch l&255 - 34 {
	case 0, 5:
		goto m
	default:
		aq = l
	case 9:
		goto n
	case 11:
		goto o
	case 14:
		goto p
	}
q:
	if base.B2i32(uint32(base.I32_extend8_s(aq)-48) < 10) == 0 {
		goto r
	}
	bi = Fn16320(m, l1, l2)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = bi
b:
	m.G0 = b + 1168
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	c = 1
	goto b
c:
	if v == 0 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	T = bX
	goto d
h:
	Fn15026(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn15027(m, 8986130, 209, 8755476)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	Fn15028(m, 55, 106, 8559885, b+32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	v = 0
	goto c
i:
	aS = aR
t:
	S = aS + 1
	aT = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if uint32(aT) <= 127 {
		goto u
	}
	aU = 0
v:
	if aU != 0 {
		aS = S
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = S
	v = aQ
	goto c
w:
	Fn15026(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn15027(m, 8986130, 138, 8418252)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	Fn15028(m, 55, 102, 8580673, b - -64)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	c = 0
	goto b
x:
	Fn15026(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn15027(m, 8986130, 215, 8755476)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	Fn15028(m, 55, 109, 8560041, b+48)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aQ = ab
	aR = o
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d + 1
	bL = Fn16320(m, b+156, l2)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	v = bL
	goto c
r:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if uint32(ax) <= 127 {
		goto y
	}
	ay = 0
z:
	if ay == 0 {
		goto A
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if I == G {
		c = G
		goto b
	}
	if I == 44 {
		c = G
		goto b
	}
	az = base.I32_extend8_s(I)
	if uint32(az) <= 127 {
		goto B
	}
	aA = 0
C:
	if aA == 0 {
		goto D
	}
	f = H
	e = 0
	t = w
E:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if uint32(aB) <= 127 {
		goto F
	}
	aC = 0
G:
	if aC != 0 {
		N = f
		O = e
		P = t
		goto j
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if u == 44 {
		N = f
		O = e
		P = t
		goto j
	}
	if 998 < uint32(e) {
		goto H
	}
	if uint32(u-65) < 26 {
		goto I
	}
	aD = u
J:
	*(*uint8)(unsafe.Add(a, uint32(b+160+e))) = uint8(aD)
	J = e + 1
	K = t
K:
	L = f + 1
	aE = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if uint32(aE) <= 127 {
		goto L
	}
	aF = 0
M:
	if aF != 0 {
		f = L
		e = J
		t = K
		goto E
	}
	N = L
	O = J
	P = K
j:
	k = N
	aG = O
	aH = base.B2i32(P == 0)
N:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if uint32(aI) <= 127 {
		goto O
	}
	aJ = 0
P:
	if aJ != 0 {
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aK == 0 {
		goto e
	}
	if aK == 44 {
		goto e
	}
	Fn15026(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn15027(m, 8986130, 242, 8904689)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn15028(m, 55, 101, 8560041, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c = 0
	goto b
Q:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = d
	D = bk
	V = aV
R:
	if D&254 != 56 {
		goto S
	}
T:
	Fn15026(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn15027(m, 8986130, 170, 8488129)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	Fn15028(m, 55, 104, 8560041, b+112)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c = 0
	goto b
p:
	i = d + 1
	ad = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if ad == 120 {
		goto U
	}
	if uint32(ad-48) < 10 {
		goto Q
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aq = bh
	goto q
o:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d + 1
	a4 = Fn16320(m, b+156, l2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = 0 - bY
	v = a4
	goto c
m:
	g = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if n == 0 {
		goto k
	}
	W = l & 255
	if n == W {
		goto k
	}
	X = n
	h = w
	Y = g
	Z = w
V:
	if 998 < uint32(h) {
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(b+160+h))) = uint8(X)
	x = h + 1
	y = Z
X:
	o = Y + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if p != W {
		goto Y
	}
	aa = 0
Z:
	if aa != 0 {
		X = p
		h = x
		Y = o
		Z = y
		goto V
	}
	if p != 0 {
		goto aa
	}
	goto h
l:
	a2 = Fn16335(m, l0, b+160, l3)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = a2
	aQ = 1
	aR = ac
	goto i
aa:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b+160+x))) = uint8(ab)
	if y != 0 {
		goto x
	}
	ac = o
	goto l
k:
	if n == 0 {
		goto h
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(a1)
	ac = g
	goto l
W:
	x = h
	y = 1
	goto X
Y:
	aa = p
	goto Z
a:
	return 0
U:
	z = d + 2
	j = i
	U = aV
ab:
	q = j + 1
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	A = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if uint32(a6-48) < 10 {
		goto ac
	}
	if uint32(A) <= 127 {
		goto ad
	}
	ae = 0
ae:
	if ae == 0 {
		goto w
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(j+1))))
	if uint32(B-65) < 26 {
		goto af
	}
	af = B
ag:
	ag = af - 87
ah:
	aW = base.I64_extend_i32_s(ag)
	if int64(uint64(aW^9223372036854775792)>>4) < U {
		goto ai
	}
	aX = U<<4 + aW
	ah = int32(*(*int8)(unsafe.Add(a, uint32(j+2))))
	if uint32(ah) <= 127 {
		goto aj
	}
	ai = 0
ak:
	if ai != 0 {
		j = q
		U = aX
		goto ab
	}
	aj = j + 2
	ak = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if uint32(ak) <= 127 {
		goto al
	}
	al = 0
am:
	if al != 0 {
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if am == 0 {
		goto f
	}
	if am == 44 {
		goto f
	}
	Fn15026(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn15027(m, 8986130, 153, 8418252)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	Fn15028(m, 55, 102, 8560041, b+96)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	c = 0
	goto b
ac:
	ag = A - 48
	goto ah
ad:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[249]))))
	ae = base.B2i32(16&a7 != 0)
	goto ae
af:
	af = B ^ 32
	goto ag
ai:
	Fn15026(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15027(m, 8986130, 144, 8418252)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	Fn15028(m, 55, 108, 8497699, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	c = 0
	goto b
aj:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[249]))))
	ai = base.B2i32(16&bb != 0)
	goto ak
f:
	an = q
an:
	C = an + 1
	ao = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if uint32(ao) <= 127 {
		goto ao
	}
	ap = 0
ap:
	if ap != 0 {
		an = C
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 1
	T = C
	goto d
al:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[249]))))
	al = base.B2i32(8&bc != 0)
	goto am
ao:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[249]))))
	ap = base.B2i32(8&bg != 0)
	goto ap
aq:
	if uint32(s) <= 127 {
		goto ar
	}
	as = 0
as:
	if as != 0 {
		goto g
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if at == 0 {
		goto g
	}
	if at == 44 {
		goto g
	}
	Fn15026(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn15027(m, 8986130, 183, 8488129)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	Fn15028(m, 55, 104, 8560041, b+144)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c = 0
	goto b
at:
	E = r + 1
	aY = int64(*(*int8)(unsafe.Add(a, uint32(E))))
	if int64(uint64(-9223372036854775761-aY)>>3) < V {
		goto au
	}
	aZ = V<<3 + aY - 48
	ar = r + 2
	br = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	s = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	if uint32(br-48) < 10 {
		goto av
	}
aw:
	goto aq
S:
	if uint32(base.I32_extend8_s(D)-48) < 10 {
		goto at
	}
	goto T
au:
	Fn15026(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn15027(m, 8986130, 175, 8488129)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	Fn15028(m, 55, 108, 8497699, b+128)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c = 0
	goto b
av:
	if s&-2 != 56 {
		r = E
		D = s
		V = aZ
		goto R
	}
	goto aw
g:
	au = E
ax:
	F = au + 1
	av = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if uint32(av) <= 127 {
		goto ay
	}
	aw = 0
az:
	if aw != 0 {
		au = F
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 1
	T = F
	goto d
ar:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[249]))))
	as = base.B2i32(8&bs != 0)
	goto as
ay:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[249]))))
	aw = base.B2i32(8&bw != 0)
	goto az
y:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[249]))))
	ay = base.B2i32(3&bx != 0)
	goto z
A:
	c = 0
	goto b
B:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[249]))))
	aA = base.B2i32(256&by != 0)
	goto C
D:
	k = H
	aG = 0
	aH = 1
	goto N
F:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[249]))))
	aC = base.B2i32(8&bz != 0)
	goto G
H:
	J = e
	K = 1
	goto K
I:
	aD = u ^ 32
	goto J
L:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[249]))))
	aF = base.B2i32(256&bA != 0)
	goto M
e:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+160+aG))) = uint8(Q)
	if aH == Q {
		goto aA
	}
	aL = Fn16335(m, l0, b+160, l3)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aL
	aM = base.B2i32(aL != 0)
aB:
	aN = k - 1
aC:
	R = aN + 1
	aO = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if uint32(aO) <= 127 {
		goto aD
	}
	aP = 0
aE:
	if aP != 0 {
		aN = R
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	c = aM
	goto b
O:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[249]))))
	aJ = base.B2i32(8&bB != 0)
	goto P
aA:
	Fn15026(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn15027(m, 8986130, 248, 8904689)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bH
	Fn15028(m, 55, 109, 8560041, b+16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aM = Q
	goto aB
aD:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[249]))))
	aP = base.B2i32(8&bK != 0)
	goto aE
u:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[249]))))
	aU = base.B2i32(8&bT != 0)
	goto v
s:
	c = 0
	goto b
}
func Fn16483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, cu, C, cv, c, cw, D, cx, f, cy, g, cz, E, cA, bh, cB int32
	var W, l, cC, d, cD, X, cE, cF, cG, cH, cI, Y, cJ, cK, cL, cM int32
	var cN, cO, v, Z, F, cP, cQ, cR, w, aa, cS, cT, cU, cV, cW, bi int32
	var cX, cY, cZ, c0, x, ab, ac, ad, c1, bj, c2, ae, G, bk, bl, bm int32
	var af, bn, bo, ag, ah, bp, bq, ai, aj, br, ak, al, bs, am, an, bt int32
	var bu, bv, bw, bx, by, bz, bA, c3, ao, bB, bC, ap, bD, aq, ar, bE int32
	var as, at, bF, au, av, bG, bH, aw, y, ax, ay, az, c4, bI, c5, aA int32
	var H, bJ, bK, bL, aB, bM, bN, aC, aD, bO, bP, aE, aF, bQ, aG, aH int32
	var bR, aI, aJ, bS, bT, bU, bV, bW, bX, bY, bZ, c6, aK, b0, b1, aL int32
	var b2, aM, aN, b3, aO, aP, b4, aQ, aR, b5, b6, aS, I, c7, c8, c9 int32
	var da, db, i, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, J, dw, K, aT, dx, b7, aU, b8, b9 int32
	var dy, dz, L, dA, N, aV, dB, ca, aW, cb, cc, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, h, dS, dT, dU, cd int32
	var dV, dW, dX, dY, n, dZ, d0, aX, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, eb, e, ec, ed, ee, ef, q, eg, aY, eh, ei, ej, ek, el int32
	var em, en, eo, ep, j, eq, k, er, es, et, aZ, z, a0, eu, a1, O int32
	var ev, ew, ex, r, ey, ez, a2, eA, eB, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, eK, ce, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var s, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd, o, fe, a3, A, a4, P, ff, fg, fh, t, fi, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, cf int32
	var fC, fD, cg, ch, fE, fF, fG, fH, fI, Q, fJ, R, a5, fK, ci, a6 int32
	var cj, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, B, fV, fW, fX, fY int32
	var fZ, f0, f1, f2, u, f3, a7, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var S, gd, T, a8, ge, ck, a9, cl, b, cm, gf, cn, ba, gg, U, co int32
	var V, bb, bc, cp, cq, gh, gi, bd, be, bf, cr, gj, gk, bg, gl, gm int32
	var cs, ct int32
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int64
	var gE, gF, gG, gH, gI, gJ int64
	p = 0
	cu = m.G0
	C = cu - 16
	m.G0 = C
	Fn14384(m, l3)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	c = Fn14386(m, l3)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	D = Fn14386(m, l3)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	f = Fn14386(m, l3)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	g = Fn14386(m, l3)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if g == 0 {
		b = p
		goto b
	}
	E = 1
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cA != E {
		l = p
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if bh == 0 {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bh)))
	W = cB
v:
	if 4294967293 <= uint32(W-4) {
		l = W
		goto j
	}
	b = p
b:
	if l3 != 0 {
		goto w
	}
k:
	m.G0 = C + 16
	return b
a:
	return 0
j:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+88)))
	if cC&4 == 0 {
		I = E
		goto e
	}
	d = Fn14407(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if d == 0 {
		b = p
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	gn = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(d))) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gp
	cE = *(*int32)(unsafe.Add(a, uint32(X)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cE&-4 | (cF&1 | 4) | 2
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	cH = Fn14475(m, l2+96, cG, d, l3)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH == 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	gq = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(d))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gr
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cJ&-4 | (cK&1 | 4) | 2
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	cM = Fn14475(m, l2+100, cL, d, l3)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		goto l
	}
	if l == 0 {
		goto x
	}
	v = p
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	F = 0
	if Z == F {
		w = F
		goto f
	}
	if v < 0 {
		w = F
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cP <= v {
		w = F
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+v<<2)))
	w = cR
f:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	gs = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(d))) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gt
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cS&-4 | (cT&1 | 4) | 2
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	cV = Fn14475(m, w+16, cU, d, l3)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == 0 {
		goto z
	}
	bi = v + 1
	if bi != l {
		v = bi
		goto y
	}
x:
	Fn14406(m, d)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if l != 0 {
		I = E
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+24))
	if c0 != 10396 {
		I = E
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ad = ac - 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if c1&4 != 0 {
		goto A
	}
	if ac == 0 {
		goto B
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	ao = *(*int32)(unsafe.Add(a, uint32(c3+ad<<2)))
	bB = 0
	bC = 16
	ap = int32(uint32(ao) >> (uint(bC) % 32))
	if ap != 0 {
		goto C
	}
	bD = bB
D:
	if ap != 0 {
		goto E
	}
	aq = ao
F:
	ar = int32(uint32(aq) >> 8)
	if ar != 0 {
		goto G
	}
	bE = 0
H:
	if ar != 0 {
		goto I
	}
	as = aq
J:
	at = int32(uint32(as) >> 4)
	if at != 0 {
		goto K
	}
	bF = 0
L:
	if at != 0 {
		goto M
	}
	au = as
N:
	av = int32(uint32(au) >> 2)
	if av != 0 {
		goto O
	}
	bG = 0
P:
	if av != 0 {
		goto Q
	}
	bH = au
R:
	aw = ad<<5 | base.B2i32(ao != bB) | bD | bE | bF | bG + base.B2i32(1 < uint32(bH))
m:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(y)+4))
	az = ay - 1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if c4&4 != 0 {
		goto S
	}
	if ay == 0 {
		goto T
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(y)))
	aK = *(*int32)(unsafe.Add(a, uint32(c6+az<<2)))
	b0 = 0
	b1 = 16
	aL = int32(uint32(aK) >> (uint(b1) % 32))
	if aL != 0 {
		goto U
	}
	b2 = b0
V:
	if aL != 0 {
		goto W
	}
	aM = aK
X:
	aN = int32(uint32(aM) >> 8)
	if aN != 0 {
		goto Y
	}
	b3 = 0
Z:
	if aN != 0 {
		goto aa
	}
	aO = aM
ab:
	aP = int32(uint32(aO) >> 4)
	if aP != 0 {
		goto ac
	}
	b4 = 0
ad:
	if aP != 0 {
		goto ae
	}
	aQ = aO
af:
	aR = int32(uint32(aQ) >> 2)
	if aR != 0 {
		goto ag
	}
	b5 = 0
ah:
	if aR != 0 {
		goto ai
	}
	b6 = aQ
aj:
	aS = az<<5 | base.B2i32(aK != b0) | b2 | b3 | b4 | b5 + base.B2i32(1 < uint32(b6))
n:
	I = base.B2i32(aw != aS)
e:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+88)))
	if c7&2 == 0 {
		goto o
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	da = Fn14475(m, l2+92, c8, c9, l3)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da != 0 {
		goto o
	}
	b = 0
	goto b
u:
	W = -1
	goto v
l:
	Fn14406(m, d)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	b = p
	goto b
z:
	Fn14406(m, d)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	b = 0
	goto b
A:
	bj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 0 < bj {
		goto ak
	}
	bz = ab
al:
	if ac != 0 {
		goto am
	}
	bA = 0
an:
	aw = bA
	goto m
ak:
	c2 = *(*int32)(unsafe.Add(a, uint32(x)))
	ae = c2
	G = ad
	bk = ab
	bl = bj
	bm = ab
ao:
	if G != 0 {
		goto ap
	}
	af = -1
aq:
	bn = 0
	bo = 16
	ag = *(*int32)(unsafe.Add(a, uint32(ae)))
	ah = int32(uint32(ag) >> (uint(bo) % 32))
	if ah != 0 {
		goto ar
	}
	bp = bn
as:
	bq = 0
	if ah != 0 {
		goto at
	}
	ai = ag
au:
	aj = int32(uint32(ai) >> 8)
	if aj != 0 {
		goto av
	}
	br = bq
aw:
	if aj != 0 {
		goto ax
	}
	ak = ai
ay:
	al = int32(uint32(ak) >> 4)
	if al != 0 {
		goto az
	}
	bs = 0
aA:
	if al != 0 {
		goto aB
	}
	am = ak
aC:
	an = int32(uint32(am) >> 2)
	if an != 0 {
		goto aD
	}
	bt = 0
aE:
	if an != 0 {
		goto aF
	}
	bu = am
aG:
	if G != 0 {
		goto aH
	}
	bv = bp | base.B2i32(ag != bq) | br | bs | bt + base.B2i32(1 < uint32(bu))
aI:
	bw = (af^-1)&32 + bk + bv
	bx = 1
	by = bl - bx
	if by != 0 {
		ae = ae + 4
		G = G - bx
		bk = bw
		bl = by
		bm = af
		goto ao
	}
	bz = bw
	goto al
ap:
	af = bm
	goto aq
ar:
	bp = bo
	goto as
at:
	ai = ah
	goto au
av:
	br = 8
	goto aw
ax:
	ak = aj
	goto ay
az:
	bs = 4
	goto aA
aB:
	am = al
	goto aC
aD:
	bt = 2
	goto aE
aF:
	bu = an
	goto aG
aH:
	bv = bn
	goto aI
am:
	bA = bz
	goto an
B:
	aw = 0
	goto m
C:
	bD = bC
	goto D
E:
	aq = ap
	goto F
G:
	bE = 8
	goto H
I:
	as = ar
	goto J
K:
	bF = 4
	goto L
M:
	au = at
	goto N
O:
	bG = 2
	goto P
Q:
	bH = av
	goto R
S:
	bI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 0 < bI {
		goto aJ
	}
	bY = ax
aK:
	if ay != 0 {
		goto aL
	}
	bZ = 0
aM:
	aS = bZ
	goto n
aJ:
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	aA = c5
	H = az
	bJ = ax
	bK = bI
	bL = ax
aN:
	if H != 0 {
		goto aO
	}
	aB = -1
aP:
	bM = 0
	bN = 16
	aC = *(*int32)(unsafe.Add(a, uint32(aA)))
	aD = int32(uint32(aC) >> (uint(bN) % 32))
	if aD != 0 {
		goto aQ
	}
	bO = bM
aR:
	bP = 0
	if aD != 0 {
		goto aS
	}
	aE = aC
aT:
	aF = int32(uint32(aE) >> 8)
	if aF != 0 {
		goto aU
	}
	bQ = bP
aV:
	if aF != 0 {
		goto aW
	}
	aG = aE
aX:
	aH = int32(uint32(aG) >> 4)
	if aH != 0 {
		goto aY
	}
	bR = 0
aZ:
	if aH != 0 {
		goto a0
	}
	aI = aG
a1:
	aJ = int32(uint32(aI) >> 2)
	if aJ != 0 {
		goto a2
	}
	bS = 0
a3:
	if aJ != 0 {
		goto a4
	}
	bT = aI
a5:
	if H != 0 {
		goto a6
	}
	bU = bO | base.B2i32(aC != bP) | bQ | bR | bS + base.B2i32(1 < uint32(bT))
a7:
	bV = (aB^-1)&32 + bJ + bU
	bW = 1
	bX = bK - bW
	if bX != 0 {
		aA = aA + 4
		H = H - bW
		bJ = bV
		bK = bX
		bL = aB
		goto aN
	}
	bY = bV
	goto aK
aO:
	aB = bL
	goto aP
aQ:
	bO = bN
	goto aR
aS:
	aE = aD
	goto aT
aU:
	bQ = 8
	goto aV
aW:
	aG = aF
	goto aX
aY:
	bR = 4
	goto aZ
a0:
	aI = aH
	goto a1
a2:
	bS = 2
	goto a3
a4:
	bT = aJ
	goto a5
a6:
	bU = bM
	goto a7
aL:
	bZ = bY
	goto aM
T:
	aS = 0
	goto n
U:
	b2 = b1
	goto V
W:
	aM = aL
	goto X
Y:
	b3 = 8
	goto Z
aa:
	aO = aN
	goto ab
ac:
	b4 = 4
	goto ad
ae:
	aQ = aP
	goto af
ag:
	b5 = 2
	goto ah
ai:
	b6 = aR
	goto aj
o:
	if I == 0 {
		goto a8
	}
	h = Fn14407(m)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if h == 0 {
		goto a9
	}
	gu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h))) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = gv
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dT&-4 | (dU&1 | 4) | 2
	cd = 0
	dV = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	dW = Fn14396(m, cd, c, h, dV, l3)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 0 {
		goto ba
	}
	n = Fn14407(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if n == 0 {
		goto bb
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	gw = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(n))) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = gx
	d1 = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d1&-4 | (d2&1 | 4) | 2
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+24))
	d7 = m.T0[d6].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, c, n, d3, l3, d4)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 == 0 {
		goto bc
	}
	Fn14406(m, n)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	e = 0
	ec = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ed = Fn14396(m, e, c, h, ec, l3)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	Fn14406(m, h)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ed == 0 {
		b = e
		goto b
	}
	q = Fn14407(m)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if q == 0 {
		b = e
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	gy = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(q))) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gz
	eh = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = eh&-4 | (ei&1 | 4) | 2
	ej = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ek = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	el = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	em = *(*int32)(unsafe.Add(a, uint32(el)+24))
	en = m.T0[em].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, c, q, ej, l3, ek)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	Fn14406(m, q)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if en == 0 {
		b = e
		goto b
	}
	if 0 < l {
		goto bd
	}
be:
	eP = Fn14450(m, l0, l0, f)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if eP == 0 {
		b = e
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if eR != 0 {
		goto bf
	}
bg:
	eV = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	eW = Fn14480(m, c, l0, eV, l3)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if eW == 0 {
		b = e
		goto b
	}
	s = Fn14407(m)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if s == 0 {
		b = e
		goto b
	}
	gE = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(s))) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = gF
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = eZ&-4 | (e0&1 | 4) | 2
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	e2 = Fn14396(m, 0, l0, s, e1, l3)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	Fn14406(m, s)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e2 == 0 {
		b = e
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e5 != 0 {
		goto bh
	}
bi:
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fa = Fn14480(m, c, l0, e9, l3)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == 0 {
		b = e
		goto b
	}
	fc = Fn14447(m, l0, c, f)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc == 0 {
		b = e
		goto b
	}
	if l <= 0 {
		goto p
	}
	o = Fn14407(m)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if o == 0 {
		b = e
		goto b
	}
	a3 = C + 4
	A = 0
bj:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	P = 0
	if a4 == P {
		t = P
		goto g
	}
	if A < 0 {
		t = P
		goto g
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ff <= A {
		t = P
		goto g
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(fg+A<<2)))
	t = fh
g:
	fi = *(*int32)(unsafe.Add(a, uint32(a3)))
	fj = Fn14450(m, c, fi, l0)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if fj == 0 {
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fm = Fn14480(m, D, c, fl, l3)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm == 0 {
		goto c
	}
	gG = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(o))) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = gH
	fo = *(*int32)(unsafe.Add(a, uint32(D)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = fo&-4 | (fp&1 | 4) | 2
	fq = *(*int32)(unsafe.Add(a, uint32(t)))
	fr = Fn14396(m, 0, c, o, fq, l3)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if fr == 0 {
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ft != 0 {
		goto bk
	}
bl:
	fx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fy = Fn14480(m, c, c, fx, l3)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy == 0 {
		goto c
	}
	fA = Fn14447(m, l0, l0, c)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if fA == 0 {
		goto c
	}
	cf = A + 1
	if cf != l {
		a3 = a3 + 4
		A = cf
		goto bj
	}
	Fn14406(m, o)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
p:
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if cg == 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ch == 0 {
		goto d
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+24))
	if fF == 10396 {
		goto bm
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < Q {
		goto bn
	}
	cj = Q
bo:
	if cj == 0 {
		goto bp
	}
bq:
	fL = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	fM = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	fO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+24))
	fQ = m.T0[fP].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, g, l0, fL, fM, l3, fN)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ != 0 {
		goto q
	}
	b = 0
	goto b
a8:
	i = 0
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	dd = Fn14469(m, f, l1, dc, l3)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd == 0 {
		b = i
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	dg = Fn14470(m, f, f, df, l3)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		b = i
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	dj = Fn14469(m, c, l1, di, l3)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 0 {
		b = i
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	dm = Fn14470(m, c, c, dl, l3)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm == 0 {
		b = i
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	dr = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	ds = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	du = Fn14399(m, f, f, dr, ds, l3, dt)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto br
	}
	b9 = 0
bs:
	dy = Fn14399(m, c, c, do, dp, l3, dq)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy != 0 {
		goto bt
	}
	cc = 0
bu:
	if cc == 0 {
		b = i
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dD = Fn14456(m, c, c, f, dC)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		b = i
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	dG = Fn14470(m, c, c, dF, l3)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG == 0 {
		b = i
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	dK = Fn14466(m, c, c, dI, dJ, l3)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK == 0 {
		b = i
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	dN = Fn14481(m, l0, c, dM, l3)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN == 0 {
		b = i
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dQ = Fn14453(m, l0, l0, f, dP)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != 0 {
		goto p
	}
	b = i
	goto b
br:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 0 < J {
		goto bv
	}
	b8 = J
bw:
	if b8 == 0 {
		goto bx
	}
by:
	b9 = 1
	goto bs
bv:
	dw = *(*int32)(unsafe.Add(a, uint32(f)))
	K = J
	aT = dw + J<<2 - 4
bz:
	dx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if dx != 0 {
		aU = K
		goto bA
	}
	b7 = 1
	if b7 < K {
		K = K - b7
		aT = aT - 4
		goto bz
	}
	aU = 0
bA:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aU
	b8 = aU
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	goto by
bt:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < L {
		goto bB
	}
	cb = L
bC:
	if cb == 0 {
		goto bD
	}
bE:
	cc = b9
	goto bu
bB:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	N = L
	aV = dA + L<<2 - 4
bF:
	dB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if dB != 0 {
		aW = N
		goto bG
	}
	ca = 1
	if ca < N {
		N = N - ca
		aV = aV - 4
		goto bF
	}
	aW = 0
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW
	cb = aW
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto bE
a9:
	b = 0
	goto b
ba:
	Fn14406(m, h)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	b = cd
	goto b
bb:
	Fn14406(m, h)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	b = 0
	goto b
bc:
	Fn14406(m, h)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Fn14406(m, n)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	b = 0
	goto b
bd:
	j = Fn14407(m)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	k = Fn14407(m)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if k == 0 {
		goto r
	}
	if j == 0 {
		goto r
	}
	aZ = C + 4
	z = p
bH:
	a0 = Fn14386(m, l3)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	if a0 == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	O = 0
	if a1 == O {
		r = O
		goto i
	}
	if z < 0 {
		r = O
		goto i
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a1)))
	if ev <= z {
		r = O
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+z<<2)))
	r = ex
i:
	gA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(k))) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gB
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ey&-4 | (ez&1 | 4) | 2
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gC = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(j))) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = gD
	eA = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = eA&-4 | (eB&1 | 4) | 2
	eC = *(*int32)(unsafe.Add(a, uint32(r)))
	eD = Fn14396(m, 0, c, k, eC, l3)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto h
	}
	eF = *(*int32)(unsafe.Add(a, uint32(r)))
	eG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	eH = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+24))
	eJ = m.T0[eI].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, a0, c, j, eF, l3, eG)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ == 0 {
		goto h
	}
	ce = z + 1
	if ce != l {
		aZ = aZ + 4
		z = ce
		goto bH
	}
	Fn14406(m, k)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	Fn14406(m, j)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto be
r:
	Fn14406(m, k)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	Fn14406(m, j)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	b = e
	goto b
bI:
	Fn14406(m, k)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn14406(m, j)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	b = e
	goto b
h:
	goto bI
bf:
	eS = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	eT = Fn14447(m, l0, l0, eS)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT == 0 {
		b = e
		goto b
	}
	goto bg
bh:
	e6 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	e7 = Fn14447(m, l0, l0, e6)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 == 0 {
		b = e
		goto b
	}
	goto bi
bJ:
	Fn14406(m, o)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	b = 0
	goto b
c:
	goto bJ
bk:
	fu = *(*int32)(unsafe.Add(a, uint32(t)))
	fv = Fn14447(m, c, c, fu)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv == 0 {
		goto c
	}
	goto bl
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < S {
		goto bK
	}
	cl = S
bL:
	if cl == 0 {
		goto bM
	}
bN:
	b = 1
	goto b
q:
	fS = Fn14450(m, g, g, l1)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS == 0 {
		goto bO
	}
	fU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if fU == 0 {
		goto d
	}
	B = 0
	fV = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	fW = Fn14396(m, B, g, g, fV, l3)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if fW == 0 {
		b = B
		goto b
	}
	fY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fY != 0 {
		goto bP
	}
bQ:
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if f2 == 0 {
		goto d
	}
	u = Fn14407(m)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if u == 0 {
		b = B
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	gI = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(u))) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = gJ
	f4 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	f5 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = f4&-4 | (f5&1 | 4) | 2
	f6 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	f8 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+24))
	ga = m.T0[f9].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, u, f6, l3, f7)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	Fn14406(m, u)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if ga == 0 {
		b = B
		goto b
	}
	goto d
bm:
	fG = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	fH = Fn14398(m, g, l0, cg, ch, l3, fG)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if fH != 0 {
		goto q
	}
	b = 0
	goto b
bn:
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = Q
	a5 = fJ + Q<<2 - 4
bR:
	fK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if fK != 0 {
		a6 = R
		goto bS
	}
	ci = 1
	if ci < R {
		R = R - ci
		a5 = a5 - 4
		goto bR
	}
	a6 = 0
bS:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a6
	cj = a6
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto bq
bO:
	b = 0
	goto b
bP:
	fZ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	f0 = Fn14447(m, g, g, fZ)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 == 0 {
		b = B
		goto b
	}
	goto bQ
bK:
	gd = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = S
	a8 = gd + S<<2 - 4
bT:
	ge = *(*int32)(unsafe.Add(a, uint32(a8)))
	if ge != 0 {
		a9 = T
		goto bU
	}
	ck = 1
	if ck < T {
		T = T - ck
		a8 = a8 - 4
		goto bT
	}
	a9 = 0
bU:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a9
	cl = a9
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto bN
w:
	cm = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if cm != 0 {
		goto bV
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	cn = gf - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = cn
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	gg = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	U = *(*int32)(unsafe.Add(a, uint32(gg+cn<<2)))
	if uint32(ba) <= uint32(U) {
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	V = ba - U
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = co - V
	bb = 1
	bc = (co - bb) & 15
	if V&bb == 0 {
		bd = V
		be = bc
		goto t
	}
	cp = 1
	cq = V - cp
	if bc != 0 {
		bd = cq
		be = bc - cp
		goto t
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gi
	bd = cq
	be = 15
t:
	if ba == U+bb {
		goto s
	}
	bf = be
	cr = bd
bW:
	if bf == 0 {
		goto bX
	}
	bg = bf - 1
bY:
	if bg != 0 {
		goto bZ
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gm
	cs = 15
b0:
	ct = cr - 2
	if ct != 0 {
		bf = cs
		cr = ct
		goto bW
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = U
	goto k
bV:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = cm - 1
	goto k
bX:
	gj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gk
	bg = 15
	goto bY
bZ:
	cs = bg - 1
	goto b0
}
func Fn19830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var p, ax, ay, N, O, P, Q, az, bL, bM, aA, y, R, S, T, z int32
	var d, e, k, b, U, V, aB, A, bN, aC, bO, bP, aD, B, aE, aF int32
	var bQ, aG, bR, bS, aH, W, aI, bT, bU, aJ, X, aK, bV, bW, aL, Y int32
	var aM, bX, bY, aN, C, aO, aP, aQ, Z, q, r, aR, bZ, b0, b1, aS int32
	var b2, aT, b3, aU, b4, aV, b5, aW, b6, aX, b7, aY, aa, aZ, a0, ab int32
	var D, E, l, i, b8, a1, b9, ca, a2, a3, s, a4, w, ac, cb, a5 int32
	var cc, a6, a7, ad, a8, cd, ce, a9, ae, af, ag, ah, ai, ba, bb, cf int32
	var cg, F, aj, ak, al, G, f, g, n, c, am, an, bc, H, ch, bd int32
	var be, ci, cj, I, bf, bg, ck, bh, bi, cl, ao, bj, cm, bk, ap, bl int32
	var cn, bm, aq, bn, co, bo, J, bp, bq, br, ar, t, u, bs, cp, bt int32
	var cq, bu, bv, cr, bw, bx, cs, by, bz, ct, as, bA, bB, at, K, L int32
	var o, j, cu, bC, bD, cv, cw, bE, v, bF, x, bG, bH, bI, au, cx int32
	var cy, av, bJ, bK, cz, cA, aw, h int32
	p = *(*int32)(unsafe.Add(a, uint32(l5)))
	if p < 0 {
		goto i
	}
	ax = 0
	ay = base.B2i32(p != ax) & base.B2i32(l2 != ax)
	if l6 != 0 {
		goto j
	}
	if ay != 0 {
		goto k
	}
	f = l0
	g = l1
	n = l2
	c = p
f:
	if (g|l4|f)&3 != 0 {
		goto l
	}
	if uint32(n) < 16 {
		K = f
		L = g
		o = n
		j = c
		goto g
	}
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if 15 < uint32(c) {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f+c)))
	bi = l4 + c
	cl = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(g+c))) = bh ^ cl
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh
	if 11 < uint32(c) {
		goto c
	}
	ao = c + 4
	bj = ao + l4
	cm = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(f+ao)))
	*(*int32)(unsafe.Add(a, uint32(g+ao))) = cm ^ bk
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	if 7 < uint32(c) {
		goto c
	}
	ap = c | 8
	bl = ap + l4
	cn = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(f+ap)))
	*(*int32)(unsafe.Add(a, uint32(g+ap))) = cn ^ bm
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	if 3 < uint32(c) {
		goto c
	}
	aq = c + 12
	bn = l4 + aq
	co = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(f+aq)))
	*(*int32)(unsafe.Add(a, uint32(g+aq))) = co ^ bo
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
c:
	J = 16
	bp = f + J
	bq = g + J
	br = 0
	ar = n - J
	if uint32(ar) < uint32(J) {
		K = bp
		L = bq
		o = ar
		j = br
		goto g
	}
	t = bp
	u = bq
	bs = ar
m:
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	cq = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bt ^ cq
	*(*int32)(unsafe.Add(a, uint32(l4))) = bt
	bu = 4
	bv = *(*int32)(unsafe.Add(a, uint32(t+bu)))
	cr = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(u+bu))) = bv ^ cr
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = bv
	bw = 8
	bx = *(*int32)(unsafe.Add(a, uint32(t+bw)))
	cs = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(u+bw))) = bx ^ cs
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bx
	by = 12
	bz = *(*int32)(unsafe.Add(a, uint32(t+by)))
	ct = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(u+by))) = bz ^ ct
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = bz
	as = 16
	bA = t + as
	bB = u + as
	at = bs - as
	if 15 < uint32(at) {
		t = bA
		u = bB
		bs = at
		goto m
	}
	K = bA
	L = bB
	o = at
	j = br
g:
	if o == 0 {
		h = j
		goto a
	}
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	if o&1 != 0 {
		goto n
	}
	v = j
	bF = o
o:
	if o == 1 {
		h = v
		goto a
	}
	x = 0
p:
	bG = x + (L + v)
	bH = x + (K + v)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	au = x + (l4 + v)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	cy = bI ^ cx
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(cy)
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bI)
	av = 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bH+av))))
	bK = au + av
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	cA = bJ ^ cz
	*(*uint8)(unsafe.Add(a, uint32(bG+av))) = uint8(cA)
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(bJ)
	aw = x + 2
	if bF != aw {
		x = aw
		goto p
	}
	h = aw + v
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = h
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l5))) = -1
	return
k:
	af = l0
	ag = l1
	ah = l2
	ai = p
q:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bb = l4 + ai
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	cg = ba ^ cf
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(cg)
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(ba)
	F = 1
	aj = ah - F
	ak = ag + F
	al = af + F
	G = (ai + F) & 15
	if G == 0 {
		f = al
		g = ak
		n = aj
		c = G
		goto f
	}
	if ah != 1 {
		af = al
		ag = ak
		ah = aj
		ai = G
		goto q
	}
	f = al
	g = ak
	n = aj
	c = G
	goto f
e:
	if (e|l4|d)&3 != 0 {
		goto r
	}
	if uint32(k) < 16 {
		D = d
		E = e
		l = k
		i = b
		goto h
	}
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if 15 < uint32(b) {
		goto d
	}
	aG = l4 + b
	bR = *(*int32)(unsafe.Add(a, uint32(aG)))
	bS = *(*int32)(unsafe.Add(a, uint32(d+b)))
	aH = bR ^ bS
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	*(*int32)(unsafe.Add(a, uint32(e+b))) = aH
	if 11 < uint32(b) {
		goto d
	}
	W = b + 4
	aI = l4 + W
	bT = *(*int32)(unsafe.Add(a, uint32(aI)))
	bU = *(*int32)(unsafe.Add(a, uint32(d+W)))
	aJ = bT ^ bU
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	*(*int32)(unsafe.Add(a, uint32(e+W))) = aJ
	if 7 < uint32(b) {
		goto d
	}
	X = b | 8
	aK = l4 + X
	bV = *(*int32)(unsafe.Add(a, uint32(aK)))
	bW = *(*int32)(unsafe.Add(a, uint32(d+X)))
	aL = bV ^ bW
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	*(*int32)(unsafe.Add(a, uint32(e+X))) = aL
	if 3 < uint32(b) {
		goto d
	}
	Y = b + 12
	aM = l4 + Y
	bX = *(*int32)(unsafe.Add(a, uint32(aM)))
	bY = *(*int32)(unsafe.Add(a, uint32(d+Y)))
	aN = bX ^ bY
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	*(*int32)(unsafe.Add(a, uint32(e+Y))) = aN
d:
	C = 16
	aO = d + C
	aP = e + C
	aQ = 0
	Z = k - C
	if uint32(Z) < uint32(C) {
		D = aO
		E = aP
		l = Z
		i = aQ
		goto h
	}
	q = aO
	r = aP
	aR = Z
s:
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	aS = b0 ^ b1
	*(*int32)(unsafe.Add(a, uint32(l4))) = aS
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	b2 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aT = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(q+aT)))
	aU = b2 ^ b3
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(r+aT))) = aU
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aV = 8
	b5 = *(*int32)(unsafe.Add(a, uint32(q+aV)))
	aW = b4 ^ b5
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(r+aV))) = aW
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	aX = 12
	b7 = *(*int32)(unsafe.Add(a, uint32(q+aX)))
	aY = b6 ^ b7
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(r+aX))) = aY
	aa = 16
	aZ = q + aa
	a0 = r + aa
	ab = aR - aa
	if 15 < uint32(ab) {
		q = aZ
		r = a0
		aR = ab
		goto s
	}
	D = aZ
	E = a0
	l = ab
	i = aQ
h:
	if l == 0 {
		h = i
		goto a
	}
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	if l&1 != 0 {
		goto t
	}
	s = i
	a4 = l
u:
	if l == 1 {
		h = s
		goto a
	}
	w = 0
v:
	ac = w + (l4 + s)
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	a5 = w + (D + s)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = cb ^ cc
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(a6)
	a7 = w + (E + s)
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(a6)
	ad = 1
	a8 = ac + ad
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(a5+ad))))
	a9 = cd ^ ce
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(a7+ad))) = uint8(a9)
	ae = w + 2
	if a4 != ae {
		w = ae
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ae + s
	return
w:
	N = l0
	O = l1
	P = l2
	Q = p
x:
	az = l4 + Q
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aA = bL ^ bM
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aA)
	y = 1
	R = P - y
	S = O + y
	T = N + y
	z = (Q + y) & 15
	if z == 0 {
		d = T
		e = S
		k = R
		b = z
		goto e
	}
	if P != 1 {
		N = T
		O = S
		P = R
		Q = z
		goto x
	}
	d = T
	e = S
	k = R
	b = z
	goto e
j:
	if ay != 0 {
		goto w
	}
	d = l0
	e = l1
	k = l2
	b = p
	goto e
r:
	if k == 0 {
		h = b
		goto a
	}
	U = d
	V = e
	aB = k
	A = b
y:
	if A == 0 {
		goto z
	}
A:
	aC = l4 + A
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aD = bO ^ bP
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aD)
	B = 1
	aE = (A + B) & 15
	aF = aB - B
	if aF != 0 {
		U = U + B
		V = V + B
		aB = aF
		A = aE
		goto y
	}
	h = aE
	goto a
z:
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	bN = m.ExcPending
	if bN == 0 {
		goto A
	}
b:
	return
t:
	a1 = l4 + i
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(D+i))))
	a2 = b9 ^ ca
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(E+i))) = uint8(a2)
	a3 = 1
	s = i + a3
	a4 = l - a3
	goto u
l:
	if n == 0 {
		h = c
		goto a
	}
	am = f
	an = g
	bc = n
	H = c
B:
	if H == 0 {
		goto C
	}
D:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	be = l4 + H
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	cj = bd ^ ci
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(cj)
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(bd)
	I = 1
	bf = (H + I) & 15
	bg = bc - I
	if bg != 0 {
		am = am + I
		an = an + I
		bc = bg
		H = bf
		goto B
	}
	h = bf
	goto a
C:
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	goto D
n:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(K+j))))
	bD = l4 + j
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	cw = bC ^ cv
	*(*uint8)(unsafe.Add(a, uint32(L+j))) = uint8(cw)
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(bC)
	bE = 1
	v = j + bE
	bF = o - bE
	goto o
}
func Fn20167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, ay, az, J, K, w, L, N, O, n, o, aA, aB, P, Q, R int32
	var S, T, U, V, p, aC, aD, x, y, z, W, aE, aF, X, Y, d int32
	var q, h, A, aG, aH, aI, r, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, Z, aa, B, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, ab, s, ac, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var ad, bi, bj, bk, t, bl, bm, bn, bo, bp, C, bq, br, bs, D, bt int32
	var bu, ae, bv, b, bw, i, af, E, ag, bx, j, by, ah, bz, F, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, ai, bL, aj, ak, al, am int32
	var c, k, an, bM, bN, f, ao, l, G, ap, aq, bO, bP, bQ, g, ar int32
	var u, H, as, I, at, e, bR int32
	var au, av, aw, ax int64
	_, _, _, _, _, _, _, _, _ = aP, aR, a0, a2, ba, bc, br, bE, bG
	v = 0
	ay = m.G0
	m.G0 = ay - 32
	az = m.G0
	if az < v {
		goto j
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if J == 0 {
		goto k
	}
	K = J
	w = l1 + 1
	L = v
l:
	N = (L + K&223) * -1640531535
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if O != 0 {
		K = O
		w = w + 1
		L = N
		goto l
	}
	n = N
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto n
	}
	Q = l0 + 4
	R = l0 + 8
o:
	S = 25704900
	T = *(*int32)(unsafe.Add(a, uint32(Q)))
	if T == 0 {
		d = S
		goto d
	}
	U = R
	V = T
p:
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if n != aC {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	x = aD
	y = l1
q:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z == W {
		goto r
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[250]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[250]))))
	if aE != aF {
		goto h
	}
s:
	X = 1
	x = x + X
	y = y + X
	goto q
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bR = m.G0
	m.G0 = bR + 32
	return e
k:
	n = v
	goto m
n:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = base.I32_rem_u_s(n, aA)
	P = o + aB<<3
	Q = P
	R = P + 4
	goto o
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q != 0 {
		goto t
	}
	if l2 != 0 {
		goto u
	}
v:
	as = 0
w:
	e = as
	goto b
x:
	d = S
	goto d
h:
	Y = V - 1
	if Y != 0 {
		U = p
		V = Y
		goto p
	}
	goto x
r:
	if z != 0 {
		goto s
	}
	d = p
	goto d
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	e = at
	goto b
t:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
		e = q
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
B:
	if h != 0 {
		goto C
	}
D:
	if o != 0 {
		goto E
	}
F:
	aL = *(*int32)(unsafe.Add(a, _consts[251]))
	if aL != 0 {
		goto G
	}
H:
	aT = *(*int32)(unsafe.Add(a, _consts[252]))
	m.T0[aT].(func(*base.Module, int32))(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = aV - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	if Z != 0 {
		as = q
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B != 0 {
		goto I
	}
J:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab
	if aa != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = q
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	goto D
E:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = base.I32_rem_u_s(aG, aH)
	r = o + aI<<3
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if d == aJ {
		goto M
	}
N:
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aK - 1
	goto F
M:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	goto N
G:
	aM = *(*int32)(unsafe.Add(a, _consts[253]))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		aP = 25704416
		aQ = *(*int32)(unsafe.Add(a, _consts[254]))
		*(*int32)(unsafe.Add(a, _consts[254])) = aQ - aN
		aR = 25704452
		aS = *(*int32)(unsafe.Add(a, _consts[255]))
		*(*int32)(unsafe.Add(a, _consts[255])) = aS - 1
		goto H
	}
a:
	return 0
I:
	aW = *(*int32)(unsafe.Add(a, _consts[251]))
	if aW != 0 {
		goto O
	}
P:
	a4 = *(*int32)(unsafe.Add(a, _consts[252]))
	m.T0[a4].(func(*base.Module, int32))(m, B)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto J
O:
	aX = *(*int32)(unsafe.Add(a, _consts[253]))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = 25704416
	a1 = *(*int32)(unsafe.Add(a, _consts[254]))
	*(*int32)(unsafe.Add(a, _consts[254])) = a1 - aY
	a2 = 25704452
	a3 = *(*int32)(unsafe.Add(a, _consts[255]))
	*(*int32)(unsafe.Add(a, _consts[255])) = a3 - 1
	goto P
K:
	s = aa
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	a6 = *(*int32)(unsafe.Add(a, _consts[251]))
	if a6 != 0 {
		goto R
	}
S:
	be = *(*int32)(unsafe.Add(a, _consts[252]))
	m.T0[be].(func(*base.Module, int32))(m, s)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if ac != 0 {
		s = ac
		goto Q
	}
	goto L
R:
	a7 = *(*int32)(unsafe.Add(a, _consts[253]))
	a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = 25704416
	bb = *(*int32)(unsafe.Add(a, _consts[254]))
	*(*int32)(unsafe.Add(a, _consts[254])) = bb - a8
	bc = 25704452
	bd = *(*int32)(unsafe.Add(a, _consts[255]))
	*(*int32)(unsafe.Add(a, _consts[255])) = bd - 1
	goto S
u:
	bg = *(*int32)(unsafe.Add(a, _consts[251]))
	if bg != 0 {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, _consts[256]))
	ae = m.T0[bu].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if ae != 0 {
		b = ae
		goto f
	}
	e = l2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = bw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	if uint32(i) < 5 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(i) <= uint32(af<<1) {
		goto c
	}
	if 1024 < uint32(i*24) {
		goto U
	}
	E = i * 3
V:
	if E == af {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[257]))
	if ag != 0 {
		goto W
	}
X:
	j = Fn19930(m, base.I64_extend_i32_u(E<<3))
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[258]))
	if ah != 0 {
		goto Y
	}
Z:
	if j == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	bK = *(*int32)(unsafe.Add(a, _consts[253]))
	ai = m.T0[bK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aj = int32(uint32(ai) >> 3)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	ak = ai & -8
	if ak != 0 {
		goto ac
	}
ad:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	if al == am {
		goto c
	}
	c = al
	k = 0
ae:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = base.I32_rem_u_s(bM, aj)
	f = j + bN<<3
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if ao == 0 {
		goto af
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
	if l == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	if G != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
ah:
	ap = c
ai:
	if an != 0 {
		c = an
		k = ap
		goto ae
	}
c:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aq == 0 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = base.I32_rem_u_s(bO, bP)
	g = aq + bQ<<3
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if ar == 0 {
		goto aj
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	H = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	if H != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
al:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b
	goto v
T:
	bh = *(*int32)(unsafe.Add(a, _consts[259]))
	ad = m.T0[bh].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, _consts[260]))
	if uint32(bj) <= 19 {
		goto am
	}
an:
	au = *(*int64)(unsafe.Add(a, _consts[261]))
	if au <= 0 {
		goto g
	}
	av = base.I64_extend_i32_s(ad)
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[254])))
	if au-av <= aw {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[262])) = 0
g:
	bk = *(*int32)(unsafe.Add(a, _consts[256]))
	t = m.T0[bk].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if t == 0 {
		goto ap
	}
	bm = *(*int32)(unsafe.Add(a, _consts[253]))
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, _consts[254]))
	C = bn + bp
	*(*int32)(unsafe.Add(a, _consts[254])) = C
	bq = *(*int32)(unsafe.Add(a, _consts[263]))
	if uint32(bq) < uint32(C) {
		goto aq
	}
ar:
	br = 25704452
	bs = *(*int32)(unsafe.Add(a, _consts[255]))
	D = bs + 1
	*(*int32)(unsafe.Add(a, _consts[255])) = D
	bt = *(*int32)(unsafe.Add(a, _consts[264]))
	if uint32(D) <= uint32(bt) {
		b = t
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[264])) = D
	b = t
	goto f
am:
	*(*int32)(unsafe.Add(a, _consts[260])) = 20
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[262])) = 1
	ax = *(*int64)(unsafe.Add(a, _consts[265]))
	if ax == 0 {
		goto g
	}
	if aw < ax-av {
		goto g
	}
	e = l2
	goto b
ap:
	e = l2
	goto b
aq:
	*(*int32)(unsafe.Add(a, _consts[263])) = C
	goto ar
U:
	E = 128
	goto V
W:
	m.T0[ag].(func(*base.Module))(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto X
Y:
	m.T0[ah].(func(*base.Module))(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto Z
aa:
	bA = *(*int32)(unsafe.Add(a, _consts[251]))
	if bA != 0 {
		goto as
	}
at:
	bI = *(*int32)(unsafe.Add(a, _consts[252]))
	m.T0[bI].(func(*base.Module, int32))(m, F)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto ab
as:
	bB = *(*int32)(unsafe.Add(a, _consts[253]))
	bC = m.T0[bB].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = 25704416
	bF = *(*int32)(unsafe.Add(a, _consts[254]))
	*(*int32)(unsafe.Add(a, _consts[254])) = bF - bC
	bG = 25704452
	bH = *(*int32)(unsafe.Add(a, _consts[255]))
	*(*int32)(unsafe.Add(a, _consts[255])) = bH - 1
	goto at
ac:
	base.MemoryFill(m, j, int32(0), ak)
	goto ad
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto ah
af:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto i
ag:
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	ap = k
	goto ai
au:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	goto av
aj:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(H))) = b
	goto al
y:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b
	goto z
}
func Fn20452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, bE, n, q, w, an, L, g, ao, ap, aq, ar, bF, as, at, bG int32
	var bH, au, av, bI, bJ, bK, bL, aw, ax, bM, ay, bN, az, bO, aA, bP int32
	var aB, bQ, bR, bS, bT, E, F, bU, aC, aD, h, u, c, d, bV, v int32
	var aE, e, r, x, aF, N, i, aG, aH, aI, aJ, bW, aK, aL, bX, bY int32
	var aM, aN, bZ, b0, b1, b2, aO, aP, b3, aQ, b4, aR, b5, aS, b6, aT int32
	var b7, b8, b9, ca, G, H, cb, aU, aV, o, cc, O, aW, ae, cd, aX int32
	var ce, j, af, P, cf, s, aY, cg, T, U, ch, ci, cj, ck, cl, cm int32
	var cn, co, V, cp, cq, y, aZ, a0, a1, cr, ag, z, ah, cs, Q, I int32
	var ai, A, B, W, X, f, a2, Y, a3, ct, a4, a5, aj, cu, a6, R int32
	var Z, a7, a8, a9, ba, bb, cv, ak, bc, al, cw, aa, cx, cy, bd, cz int32
	var am, ab, cA, be, bf, bg, ac, bh, cB, bi, k, t, C, bj, S, l int32
	var bk, bl, bm, bn, cC, bo, bp, cD, cE, bq, br, cF, cG, cH, cI, bs int32
	var bt, cJ, bu, cK, bv, cL, bw, cM, bx, cN, cO, cP, cQ, J, K, cR int32
	var by, bz, p, cS, ad, bA, b int32
	var bB, bC, bD int64
	_ = ce
	D = 0
	bE = m.G0
	n = bE - 16
	m.G0 = n
	if 1001 <= uint32(l3) {
		goto p
	}
	q = n + 12
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(w) <= uint32(l1) {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = L + l1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ap = int32(uint32(ao) >> 4)
	if uint32(ao) <= 191 {
		E = ap
		F = 1
		goto g
	}
	switch ap - 12 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	aw = l1 + 8
	if uint32(w) <= uint32(aw) {
		goto u
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if bM != 0 {
		goto v
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if bN != 0 {
		goto w
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if bO != 0 {
		goto x
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if bP != 0 {
		goto y
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aw+L))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	E = bQ | (bR<<16 | bS<<24 | bT<<8)
	F = 9
g:
	bB = base.I64_extend_i32_u(F) + (base.I64_extend_i32_u(E) + base.I64_extend_i32_u(l1))
	if uint64(base.I64_extend_i32_u(w)) < uint64(bB) {
		goto z
	}
A:
	aC = E
	aD = F
B:
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	h = aD
b:
	if h == 0 {
		goto C
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = l1 + h
	if l2 != u+c {
		goto D
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d+l1))))
	v = bV & 15
	switch v {
	case 0, 1, 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5, 6:
		goto H
	case 7:
		goto I
	case 8, 9:
		goto J
	case 10:
		b = D
		goto a
	case 11:
		goto K
	case 12:
		goto L
	default:
	}
	b = l1 + 1
a:
	m.G0 = n + 16
	return b
p:
	b = l1 + 1
	goto a
q:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	h = an
	goto b
t:
	au = l1 + 4
	if uint32(w) <= uint32(au) {
		goto M
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(au+L))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	E = bI | (bJ<<16 | bK<<24 | bL<<8)
	F = 5
	goto g
s:
	as = l1 + 2
	if uint32(w) <= uint32(as) {
		goto N
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(as+L))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	E = bG | bH<<8
	F = 3
	goto g
r:
	aq = l1 + 1
	if !(uint32(w) <= uint32(aq)) {
		bF = int32(*(*uint8)(unsafe.Add(a, uint32(aq+L))))
		E = bF
		F = 2
		goto g
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	h = ar
	goto b
N:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	h = at
	goto b
M:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	h = av
	goto b
u:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	h = ax
	goto b
v:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	h = ay
	goto b
w:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	h = az
	goto b
x:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	h = aA
	goto b
y:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	h = aB
	goto b
z:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(w-bU)) < uint64(bB) {
		aC = 0
		aD = 0
		goto B
	}
	goto A
C:
	b = l1 + 1
	goto a
D:
	b = l1 + 1
	goto a
K:
	if uint32(l2) <= uint32(c) {
		b = D
		goto a
	}
	k = c
O:
	t = n + 12
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) <= uint32(k) {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = S + k
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bl = int32(uint32(bk) >> 4)
	if uint32(bk) <= 191 {
		J = bl
		K = 1
		goto h
	}
	switch bl - 12 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	default:
	}
	bs = k + 8
	if uint32(C) <= uint32(bs) {
		goto T
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if cJ != 0 {
		goto U
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if cK != 0 {
		goto V
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	if cL != 0 {
		goto W
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	if cM != 0 {
		goto X
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bs+S))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	J = cN | (cO<<16 | cP<<24 | cQ<<8)
	K = 9
h:
	bD = base.I64_extend_i32_u(K) + (base.I64_extend_i32_u(J) + base.I64_extend_i32_u(k))
	if uint64(base.I64_extend_i32_u(C)) < uint64(bD) {
		goto Y
	}
Z:
	by = J
	bz = K
aa:
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	p = bz
c:
	if p == 0 {
		goto ab
	}
	cS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ad = cS + (p + k)
	if uint32(l2) < uint32(ad) {
		goto ac
	}
	bA = Fn20452(m, l0, k, ad, l3+1)
	a = m.M
	if bA != 0 {
		b = bA
		goto a
	}
	if uint32(ad) < uint32(l2) {
		k = ad
		goto O
	}
	b = 0
	goto a
I:
	if uint32(l2) <= uint32(c) {
		b = D
		goto a
	}
	ac = c
ad:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ac+d))))
	if bh != 39 {
		goto ae
	}
af:
	bi = ac + 1
	if l2 != bi {
		ac = bi
		goto ad
	}
	b = 0
	goto a
E:
	bf = 1
	if h+u != bf {
		goto ag
	}
	bg = 0
ah:
	b = bg
	goto a
F:
	if u == 0 {
		goto ai
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c+d))))
	if cz == 45 {
		goto aj
	}
	am = c
ak:
	if uint32(l2) <= uint32(am) {
		b = D
		goto a
	}
	ab = am
al:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ab+d))))
	if uint32((cA-58)&255) < 246 {
		goto am
	}
	be = ab + 1
	if uint32(be) < uint32(l2) {
		ab = be
		goto al
	}
	b = D
	goto a
G:
	if uint32(u) <= 2 {
		goto an
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c+d))))
	if ba == 45 {
		goto ao
	}
	ak = c
	bc = ba
ap:
	if bc&255 != 48 {
		goto aq
	}
	al = ak + 2
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ak+d+1))))
	if cw|32 != 120 {
		b = al
		goto a
	}
	if uint32(l2) <= uint32(al) {
		goto ar
	}
	aa = al
as:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aa+d))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[266]))))
	if cy&8 == 0 {
		goto at
	}
	bd = aa + 1
	if uint32(bd) < uint32(l2) {
		aa = bd
		goto as
	}
	b = 0
	goto a
H:
	if uint32(u) <= 1 {
		goto au
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+d))))
	if a0 == 45 {
		goto av
	}
	ag = a0
	z = c
aw:
	if ag&255 == 46 {
		goto ax
	}
	Q = 0
	if v != 5 {
		goto ay
	}
	if ag&255 != 48 {
		goto az
	}
	I = z + 1
	if uint32(l2) < uint32(z+3) {
		b = I
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(I+d))))
	if ai == 46 {
		A = Q
		B = I
		goto f
	}
	if ai == 101 {
		A = Q
		B = I
		goto f
	}
	if ai != 69 {
		b = I
		goto a
	}
	A = Q
	B = I
f:
	if uint32(B) < uint32(l2) {
		goto aA
	}
	a8 = A
aB:
	if a8&255 != 0 {
		goto aC
	}
	a9 = l1 + 1
aD:
	b = a9
	goto a
J:
	if uint32(l2) <= uint32(c) {
		b = D
		goto a
	}
	ce = base.B2i32(v != 8)
	j = c
aE:
	af = j + d
	P = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if P == 39 {
		goto aF
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[267]))))
	if cf != 0 {
		goto aG
	}
	if P == 34 {
		goto aH
	}
	if uint32(P) <= 31 {
		goto aI
	}
	s = j + 1
	if P != 92 {
		b = s
		goto a
	}
	if uint32(l2) <= uint32(s) {
		b = s
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(s+d))))
	cg = Fn28008(m, 8448910, aY, 9)
	a = m.M
	if cg != 0 {
		y = s
		goto e
	}
	if aY == 117 {
		goto aJ
	}
	if v != 9 {
		b = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	cp = Fn20461(m, af, l2-j, n+8)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cq == 629145 {
		b = s
		goto a
	}
	y = cp + j - 1
e:
	aZ = y + 1
	if uint32(aZ) < uint32(l2) {
		j = aZ
		goto aE
	}
	b = 0
	goto a
L:
	if uint32(l2) <= uint32(c) {
		goto l
	}
	aE = -1
	e = c
aK:
	r = n + 12
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) <= uint32(e) {
		goto aL
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = N + e
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aH = int32(uint32(aG) >> 4)
	if uint32(aG) <= 191 {
		G = aH
		H = 1
		goto i
	}
	switch aH - 12 {
	case 0:
		goto aM
	case 1:
		goto aN
	case 2:
		goto aO
	default:
	}
	aO = e + 8
	if uint32(x) <= uint32(aO) {
		goto aP
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if b3 != 0 {
		goto aQ
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if b4 != 0 {
		goto aR
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if b5 != 0 {
		goto aS
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if b6 != 0 {
		goto aT
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aO+N))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	G = b7 | (b8<<16 | b9<<24 | ca<<8)
	H = 9
i:
	bC = base.I64_extend_i32_u(H) + (base.I64_extend_i32_u(G) + base.I64_extend_i32_u(e))
	if uint64(base.I64_extend_i32_u(x)) < uint64(bC) {
		goto aU
	}
aV:
	aU = G
	aV = H
aW:
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	o = aV
d:
	if o == 0 {
		goto aX
	}
	cc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = cc + (o + e)
	if uint32(l2) < uint32(O) {
		goto aY
	}
	aW = 1
	ae = aE + aW
	if ae&aW != 0 {
		goto m
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	if 4294967291 < uint32(cd&15-11) {
		goto m
	}
	b = e + 1
	goto a
l:
	b = 0
	goto a
aZ:
	if ae&1 != 0 {
		goto l
	}
	b = O + 1
	goto a
aL:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	o = aF
	goto d
aO:
	aM = e + 4
	if uint32(x) <= uint32(aM) {
		goto a0
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aM+N))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	G = bZ | (b0<<16 | b1<<24 | b2<<8)
	H = 5
	goto i
aN:
	aK = e + 2
	if uint32(x) <= uint32(aK) {
		goto a1
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aK+N))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	G = bX | bY<<8
	H = 3
	goto i
aM:
	aI = e + 1
	if !(uint32(x) <= uint32(aI)) {
		bW = int32(*(*uint8)(unsafe.Add(a, uint32(aI+N))))
		G = bW
		H = 2
		goto i
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	o = aJ
	goto d
a1:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	o = aL
	goto d
a0:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	o = aN
	goto d
aP:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	o = aP
	goto d
aQ:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	o = aQ
	goto d
aR:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	o = aR
	goto d
aS:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	o = aS
	goto d
aT:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	o = aT
	goto d
aU:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(x-cb)) < uint64(bC) {
		aU = 0
		aV = 0
		goto aW
	}
	goto aV
aX:
	b = e + 1
	goto a
aY:
	b = e + 1
	goto a
m:
	aX = Fn20452(m, l0, e, O, l3+1)
	a = m.M
	if aX != 0 {
		b = aX
		goto a
	}
	if uint32(O) < uint32(l2) {
		aE = ae
		e = O
		goto aK
	}
	goto aZ
aF:
	y = j
	goto e
aG:
	y = j
	goto e
aH:
	if v == 8 {
		b = j + 1
		goto a
	}
	y = j
	goto e
aI:
	if v == 8 {
		b = j + 1
		goto a
	}
	y = j
	goto e
aJ:
	if uint32(l2) <= uint32(j+5) {
		b = s
		goto a
	}
	T = 0
	U = af + 2
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[266]))))
	if ci&8 == T {
		V = T
		goto k
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[266]))))
	if ck&8 == 0 {
		V = T
		goto k
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[266]))))
	if cm&8 == 0 {
		V = T
		goto k
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(U)+3)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[266]))))
	V = int32(uint32(co)>>3) & 1
k:
	if V != 0 {
		y = s
		goto e
	}
	b = s
	goto a
au:
	b = l1 + 1
	goto a
a2:
	b = l1 + 1
	goto a
av:
	if u == 2 {
		goto a2
	}
	a1 = c + 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d+a1))))
	ag = cr
	z = a1
	goto aw
ax:
	ah = z + 1
	if v == 5 {
		b = ah
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ah+d))))
	if uint32((cs-58)&255) < 246 {
		b = ah
		goto a
	}
	A = 1
	B = z + 2
	goto f
ay:
	A = Q
	B = z
	goto f
az:
	A = Q
	B = z
	goto f
aA:
	W = l2 - 1
	X = A
	f = B
a3:
	a2 = f + d
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if 245 < uint32((Y-58)&255) {
		a6 = X
		goto n
	}
	if Y == 101 {
		goto o
	}
	if Y == 69 {
		goto o
	}
	if Y != 46 {
		goto a4
	}
	if X&255 != 0 {
		goto a5
	}
	a3 = 1
	if v != 5 {
		a6 = a3
		goto n
	}
	if f == W {
		goto a6
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(a2+1))))
	if 245 < uint32((ct-58)&255) {
		R = a3
		Z = f
		goto j
	}
	a4 = f
a7:
	b = a4 + 1
	goto a
a8:
	a8 = R
	goto aB
j:
	a7 = Z + 1
	if uint32(a7) < uint32(l2) {
		X = R
		f = a7
		goto a3
	}
	goto a8
n:
	R = a6
	Z = f
	goto j
a4:
	b = f + 1
	goto a
o:
	if X&255 == 2 {
		goto a9
	}
	if f == W {
		goto ba
	}
	a5 = 2
	aj = f + 1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d+aj))))
	switch cu - 43 {
	case 0, 2:
		goto bb
	default:
		R = a5
		Z = f
		goto j
	}
a5:
	b = f + 1
	goto a
a6:
	a4 = W
	goto a7
a9:
	b = f + 1
	goto a
ba:
	b = l2
	goto a
bb:
	if W != aj {
		R = a5
		Z = aj
		goto j
	}
	b = f + 2
	goto a
aC:
	a9 = 0
	goto aD
an:
	b = l1 + 1
	goto a
ao:
	if u != 3 {
		bb = c + 1
		cv = int32(*(*uint8)(unsafe.Add(a, uint32(d+bb))))
		ak = bb
		bc = cv
		goto ap
	}
	b = l1 + 1
	goto a
aq:
	b = l1 + 1
	goto a
ar:
	b = 0
	goto a
at:
	b = aa + 1
	goto a
ai:
	b = l1 + 1
	goto a
bc:
	b = l1 + 1
	goto a
aj:
	if u == 1 {
		goto bc
	}
	am = c + 1
	goto ak
am:
	b = ab + 1
	goto a
ag:
	bg = l1 + bf
	goto ah
bd:
	b = ac + 1
	goto a
ae:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[267]))))
	if cB == 0 {
		goto bd
	}
	goto af
P:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	p = bj
	goto c
S:
	bq = k + 4
	if uint32(C) <= uint32(bq) {
		goto be
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bq+S))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	J = cF | (cG<<16 | cH<<24 | cI<<8)
	K = 5
	goto h
R:
	bo = k + 2
	if uint32(C) <= uint32(bo) {
		goto bf
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bo+S))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	J = cD | cE<<8
	K = 3
	goto h
Q:
	bm = k + 1
	if !(uint32(C) <= uint32(bm)) {
		cC = int32(*(*uint8)(unsafe.Add(a, uint32(bm+S))))
		J = cC
		K = 2
		goto h
	}
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	p = bn
	goto c
bf:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	p = bp
	goto c
be:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	p = br
	goto c
T:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	p = bt
	goto c
U:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	p = bu
	goto c
V:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	p = bv
	goto c
W:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	p = bw
	goto c
X:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	p = bx
	goto c
Y:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(C-cR)) < uint64(bD) {
		by = 0
		bz = 0
		goto aa
	}
	goto Z
ab:
	b = k + 1
	goto a
ac:
	b = k + 1
	goto a
}
func Fn20685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, az, c, b, e, aA, aB, r, aC, s, aD, t, J, K, L, N int32
	var u, v, aE, aF, O, aG, aH, aI, aJ, P, Q, R, S, aK, w, aL int32
	var aM, aN, aO, aP, aQ, aR, T, x, U, V, f, aS, aT, W, y, X int32
	var z, aU, A, Y, aV, aW, Z, aX, aY, aa, g, ab, h, ac, aZ, ad int32
	var ae, a0, af, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, k int32
	var ag, ah, bd, be, bf, bg, bh, bi, bj, ai, bk, bl, bm, bn, aj, bo int32
	var B, bp, bq, br, bs, bt, bu, ak, i, bv, bw, bx, by, C, bz, bA int32
	var bB, bC, d, l, bD, al, D, am, bE, E, bF, an, bG, bH, bI, n int32
	var ao, ap, aq, o, bJ, bK, bL, bM, bN, ar, as, F, bO, at, bP, bQ int32
	var bR, p, au, av, aw, bS, G, bT, bU, bV, bW, j, ax, H, bX, ay int32
	var I, bY int32
	_, _, _, _ = bA, bG, bP, bU
	q = 0
	az = m.G0
	c = az - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	if l1 == q {
		goto c
	}
	if b == 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch e - 19 {
	case 0:
		goto k
	default:
		ar = l3
	case 24, 25:
		goto l
	case 26, 27:
		goto m
	case 30:
		goto n
	case 31:
		goto o
	case 32, 33:
		goto p
	case 34, 35, 36, 37, 38, 39:
		g = l3
		ab = e
		goto f
	case 156:
		goto q
	}
r:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if as&268435457 == 268435456 {
		goto s
	}
	if as&536870913 == 536870912 {
		goto b
	}
	av = base.B2i32(ar != 0)
	aw = Fn20710(m, l0, l1, c+12)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bT <= G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G + 1
	bW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = bW + G*20
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(j))) = 16
b:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax == 0 {
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(H) {
		goto g
	}
	bX = H + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(l0+H<<2)+136)) = ax
g:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay == 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(I) {
		goto c
	}
	bY = I + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(l0+I<<2)+136)) = ay
c:
	m.G0 = c + 16
	return
o:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	D = al - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = D
	if l3 != 0 {
		goto u
	}
	am = D
v:
	Fn20715(m, l0, l1, D, am)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bF <= E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E + 1
	bI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = bI + E*20
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(n))) = 9
x:
	ap = 0
	aq = ap - al
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+64))
	bK = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if bJ+bK < ap {
		goto y
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)+72))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(bM+aq<<2))) = bN
	goto b
n:
	Fn20716(m, l0, l1, l2, 14154, l3)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
p:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = Fn20710(m, l0, bo, c+12)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bq == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+87)))
	if bs == 0 {
		goto z
	}
	i = 25704920
A:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bv != B {
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bw != 96 {
		goto d
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	by = bx | 128
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(by)
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bz <= C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C + 1
	bC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = bC + C*20
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(l)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(l)
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 176 {
		goto C
	}
	ad = ac
D:
	ae = ad & 255
	if ae != 177 {
		goto E
	}
	af = h
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(af)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1 < a2 {
		ar = g
		goto r
	}
G:
	if g == 128 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a3&4194304 == 0 {
		goto h
	}
	a4 = Fn20712(m, l0, l1, c+4, c, c+12, c+8)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	k = a4
	ag = a6
	ah = a7
H:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn20711(m, l0, bd, be, ab, ag, ah, l2, g, int32(uint32(bf)>>10)&1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	if g != 0 {
		goto I
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+87)))
	if bm != 0 {
		goto J
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aj = bn + k*20
K:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bk
	goto b
m:
	if e == 45 {
		goto L
	}
	aa = 53
M:
	g = 128
	ab = aa
	goto f
q:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if U&532480 == 0 {
		z = x
		goto i
	}
	V = U
	f = x
N:
	if V&524288 != 0 {
		goto O
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aT != 114 {
		z = f
		goto i
	}
	W = f + 12
P:
	y = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if X&532480 != 0 {
		V = X
		f = y
		goto N
	}
	z = y
i:
	aU = base.B2i32(T&255 == 46)
	if T&255 == 46 {
		goto Q
	}
	A = 0
R:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+4)))
	Z = 0
	if aU^base.B2i32(aW != Z) == Z {
		goto S
	}
	Fn20621(m, l0, Y, l2, A)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn20621(m, l0, aQ, l2, l3)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
l:
	aA = m.G0
	m.G0 = aA - 32
	aB = m.G0
	if aB < 0 {
		goto T
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 1 < uint32((r-43)&255) {
		u = l1
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = Fn20720(m, aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = Fn20720(m, aD)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if J&268435457 != 268435456 {
		goto U
	}
V:
	if r == 44 {
		goto W
	}
	L = t
X:
	v = L
Y:
	aE = m.G0
	m.G0 = aE + 32
	if l1 != v {
		goto Z
	}
	O = l1 + 12
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+6)))
	if aH&64 == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+6)))
	if aJ&64 != 0 {
		goto j
	}
	P = l1 + 16
	Q = O
aa:
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(P)))
	if e == 44 {
		goto ab
	}
	Fn20685(m, l0, S, l2, l3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn20685(m, l0, R, l2, l3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
T:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = u
	goto Y
ac:
	if base.B2i32(J&536870913 != 536870912)&base.B2i32(K&268435457 != 268435456) != 0 {
		u = l1
		goto e
	}
	if r == 44 {
		goto ad
	}
	N = s
ae:
	u = N
	goto e
U:
	K = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if K&536870913 != 536870912 {
		goto ac
	}
	goto V
W:
	L = s
	goto X
ad:
	N = t
	goto ae
Z:
	Fn20685(m, l0, v, l2, l3)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		goto b
	}
a:
	return
j:
	P = O
	Q = l1 + 16
	goto aa
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = aK - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	Fn20621(m, l0, S, w, l3^16)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn20685(m, l0, R, l2, l3)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn20608(m, b, w)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
O:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	W = aS + 8
	goto P
Q:
	A = 16
	goto R
S:
	Fn20685(m, l0, Y, l2, A)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
L:
	aa = 54
	goto M
C:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	ad = aZ
	goto D
E:
	if ae != 139 {
		goto G
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	af = a0
	goto F
h:
	a8 = Fn20710(m, l0, h, c+12)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bb = Fn20710(m, l0, ba, c+8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	k = 0
	ag = a8
	ah = bb
	goto H
I:
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+87)))
	if bi != 0 {
		goto af
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ai = bj + k*20
ag:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = l2
	goto b
af:
	ai = 25704920
	goto ag
J:
	aj = 25704920
	goto K
z:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ak = 20
	i = bt + bu*ak - ak
	goto A
B:
	bA = Fn20127(m, b, e, B, l2, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
u:
	am = l2
	goto v
w:
	an = 0
	bG = Fn20127(m, b, 9, an, l2, an)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto x
y:
	Fn20684(m, o, b, aq)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
s:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(bO <= F) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = F + 1
		bR = *(*int32)(unsafe.Add(a, uint32(b)+104))
		p = bR + F*20
		au = 0
		*(*int32)(unsafe.Add(a, uint32(p)+16)) = au
		*(*int32)(unsafe.Add(a, uint32(p)+12)) = au
		*(*int32)(unsafe.Add(a, uint32(p)+8)) = l2
		*(*int64)(unsafe.Add(a, uint32(p))) = 9
		goto b
	}
	at = 0
	bP = Fn20127(m, b, 9, at, l2, at)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
t:
	bU = Fn20127(m, b, 16, aw, l2, av)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, ai, l, p, c, H, aj, ak, q, r, s, I, al, am, J, an int32
	var t, ao, b, K, e, ap, aq, ar, as, L, N, h, i, O, at, P int32
	var au, av, aw, u, v, w, x, Q, ax, R, ay, g, S, az, y, T int32
	var z, U, V, W, aA, X, A, Y, Z, aB, aC, B, C, D, aa, aD int32
	var o, ab, aE, E, F, G, ac, aF, ad, aG, aH, ae, af, aI, aJ, ag int32
	var n, ah, j, aK, aL, aM, aN, aO, d, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, f int32
	_, _ = a0, a2
	k = 0
	ai = m.G0
	l = ai - 16
	m.G0 = l
	p = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if c == 1 {
		goto i
	}
	if l4 == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = Fn19943(m, an, base.I64_extend_i32_u(c<<2))
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	if t == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	b = t
f:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K != 0 {
		goto l
	}
m:
	j = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aK&j == 0 {
		goto n
	}
o:
	if b == 0 {
		f = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(aP) <= uint32(b) {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(aQ) <= uint32(b) {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(b) < uint32(aS) {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = b
	f = j
a:
	m.G0 = l + 16
	return f
i:
	H = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if H < 0 {
		b = k
		goto f
	}
	if p == 0 {
		f = k
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+H*12)))
	q = ak
	r = p
q:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if s == I {
		goto r
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[250]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[250]))))
	if al != am {
		b = k
		goto f
	}
s:
	J = 1
	q = q + J
	r = r + J
	goto q
r:
	if s == 0 {
		f = k
		goto a
	}
	goto s
j:
	b = k
	goto f
c:
	return 0
k:
	f = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	f = 0
	goto a
l:
	e = K
t:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	if c != ap {
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	if aq == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ar != 0 {
		goto d
	}
	if p != 0 {
		goto u
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(e)+55)))
	if as&3 != 2 {
		goto d
	}
	if b == 0 {
		goto b
	}
	if c <= 0 {
		goto b
	}
	L = c & 3
	N = 0
	if 4 <= uint32(c) {
		goto v
	}
	v = N
w:
	w = b + v<<2
	x = v<<3 + l2 + 36
	Q = L
x:
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	R = Q - 1
	if R != 0 {
		w = w + 4
		x = x + 8
		Q = R
		goto x
	}
	goto b
d:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ah != 0 {
		e = ah
		goto t
	}
	goto m
e:
	if c == n {
		goto b
	}
	goto d
y:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = 0
z:
	S = int32(*(*int16)(unsafe.Add(a, uint32(ay+g<<1))))
	if S < 0 {
		n = g
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = az + S*12
	T = int32(*(*uint16)(unsafe.Add(a, uint32(y)+10)))
	if T&512 != 0 {
		goto A
	}
	A = 0
B:
	if A != 0 {
		goto C
	}
	Y = 23767616
D:
	Z = g << 2
	aB = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(Z+aB)))
	B = Y
	C = aC
E:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if D == aa {
		goto F
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[250]))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[250]))))
	if aI != aJ {
		n = g
		goto e
	}
G:
	ag = 1
	B = B + ag
	C = C + ag
	goto E
u:
	if base.B2i32(c <= 0) == 0 {
		goto y
	}
	n = 0
	goto e
v:
	h = b
	i = l2
	O = N
H:
	at = *(*int32)(unsafe.Add(a, uint32(i+36)))
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	P = 4
	au = *(*int32)(unsafe.Add(a, uint32(i+44)))
	*(*int32)(unsafe.Add(a, uint32(h+P))) = au
	av = *(*int32)(unsafe.Add(a, uint32(i+52)))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(i+60)))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = aw
	u = O + P
	if c&2147483644 != u {
		h = h + 16
		i = i + 32
		O = u
		goto H
	}
	if L == 0 {
		goto b
	}
	v = u
	goto w
A:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	U = Fn28022(m, z)
	a = m.M
	V = U + z
	if T&4 != 0 {
		goto I
	}
	X = V
J:
	A = X + 1
	goto B
I:
	W = 1
	aA = Fn28022(m, V+W)
	a = m.M
	X = aA + z + U + W
	goto J
C:
	Y = A
	goto D
F:
	if D != 0 {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	o = 0
K:
	ab = l2 + 36 + o<<3
	aE = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	E = aE
	F = aD
L:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if G == ac {
		goto M
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[250]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[250]))))
	if aG != aH {
		goto N
	}
O:
	ae = 1
	E = E + ae
	F = F + ae
	goto L
P:
	n = g
	goto e
N:
	af = o + 1
	if af != c {
		o = af
		goto K
	}
	goto P
M:
	if G != 0 {
		goto O
	}
	if b != 0 {
		goto Q
	}
R:
	if c == o {
		n = g
		goto e
	}
	ad = g + 1
	if ad != c {
		g = ad
		goto z
	}
	goto b
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(b+Z))) = aF
	goto R
n:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	Fn19984(m, l0, 9274139, l)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	goto o
g:
	aW = *(*int32)(unsafe.Add(a, _consts[251]))
	if aW != 0 {
		goto S
	}
T:
	a4 = *(*int32)(unsafe.Add(a, _consts[252]))
	m.T0[a4].(func(*base.Module, int32))(m, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	f = j
	goto a
h:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if aU == 0 {
		goto g
	}
	Fn19923(m, d, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	f = j
	goto a
p:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = b
	f = j
	goto a
S:
	aX = *(*int32)(unsafe.Add(a, _consts[253]))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	a0 = 25704416
	a1 = *(*int32)(unsafe.Add(a, _consts[254]))
	*(*int32)(unsafe.Add(a, _consts[254])) = a1 - aY
	a2 = 25704452
	a3 = *(*int32)(unsafe.Add(a, _consts[255]))
	*(*int32)(unsafe.Add(a, _consts[255])) = a3 - 1
	goto T
}
func Fn20709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, d, av, b, h, Q, aw, ax, R, S, D, ay, az, aA, aB, aC int32
	var o, T, aD, aE, t, E, aF, U, aG, aH, V, aI, u, W, X, aJ int32
	var v, aK, F, aL, aM, aN, w, aO, p, aP, Y, aQ, aR, Z, aS, aT int32
	var x, aa, y, i, aU, aV, ab, aW, ac, G, H, aX, aY, aZ, a0, z int32
	var a1, I, a2, ad, a3, a4, a5, A, ae, af, B, a6, a7, ag, f, a8 int32
	var J, a9, ba, bb, bc, bd, be, ah, bf, bg, bh, bi, c, bj, bk, g int32
	var bl, bm, bn, K, bo, bp, bq, e, br, ai, bs, bt, bu, aj, L, N int32
	var O, ak, bv, al, bw, bx, by, P, am, bz, bA, bB, bC, an, C, bD int32
	var bE, bF, ao, ap, aq, bG, bH, bI, ar, bJ, q, as, r int32
	var at, au, j, k, l, n int64
	_, _, _, _, _ = az, aY, a3, bf, bH
	s = m.G0
	d = s + -64
	m.G0 = d
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if av != 0 {
		r = 0
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Q&33554432 != 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	t = aE + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q | 33554432
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF <= E {
		goto k
	}
	V = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = aI + E*20
	W = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(u))) = 76
	X = V
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = X
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aJ&64 != 0 {
		p = 0
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK <= v {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v + 1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = aN + v*20
	at = 0
	*(*int64)(unsafe.Add(a, uint32(w)+1)) = at
	aO = 15
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aO)
	*(*int64)(unsafe.Add(a, uint32(w)+9)) = at
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	p = v
e:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aP
	if p != 0 {
		goto n
	}
	Y = 9296559
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Y
	Fn20603(m, l0, 1, 8960153, s+-48)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	Z = base.B2i32(aR != 139)
	if Z == 0 {
		goto p
	}
	x = 1
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = aa + x
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = y
	au = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = au
	i = aa + 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = i
	if Z == 0 {
		goto r
	}
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(a1)
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a2 <= I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = a5 + I*20
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(A))) = 73
c:
	af = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if af != 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn19943(m, bi, 52)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if c == 0 {
		goto u
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	K = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	bo = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(bo)
	bp = 156
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 276826112
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn19943(m, bq, 52)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if e == 0 {
		goto v
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1
	bs = 65535
	*(*uint16)(unsafe.Add(a, uint32(e)+34)) = uint16(bs)
	bt = 149
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bu & 4194824
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aj <= ai {
		O = e
		ak = K
		goto w
	}
	L = e
	N = aj + 1
x:
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = N
	O = L
	ak = N
w:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(bv)+132))
	if ak <= al {
		P = O
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	Fn19984(m, l0, 9244169, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	P = O
f:
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = P
g:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = am
	bz = Fn20496(m, l0, h, s+-28)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = an
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p != 0 {
		goto z
	}
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bG <= C {
		goto B
	}
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C + ar
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = bJ + C*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(q))) = 69
h:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = as
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(as)
	r = an
b:
	m.G0 = d - -64
	return r
j:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aw
	Fn20603(m, l0, 0, 8960174, s+-32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay <= D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = aC + D*20
	T = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(o))) = 10
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	r = aD
	goto b
a:
	return 0
C:
	az = Fn20127(m, b, 10, S, R, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	r = aB
	goto b
k:
	U = 0
	aG = Fn20127(m, b, 76, U, t, U)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	X = aG + 1
	goto l
m:
	F = 0
	aL = Fn20127(m, b, 15, F, F, F)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	p = aL
	goto e
n:
	Y = 9357320
	goto o
p:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	x = aT
	goto q
r:
	aU = 8
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aV&1 == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if ab == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if aW == 0 {
		goto d
	}
	ac = x + y
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = y + 1
	G = ac
D:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = x
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aX <= H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = a0 + H*20
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(z))) = 77
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = i
	G = y
	goto D
E:
	aY = Fn20127(m, b, 77, 0, i, G)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
s:
	ad = 0
	a3 = Fn20127(m, b, 73, ad, i, ad)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto c
t:
	B = *(*int32)(unsafe.Add(a, uint32(af)+12))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if a6&8 != 0 {
		goto F
	}
G:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn19943(m, ag, 52)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if f != 0 {
		goto H
	}
	ah = 0
I:
	bf = Fn20582(m, l0, 14129, B)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = ah
	goto g
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(a7) < 2 {
		goto g
	}
	goto G
H:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	J = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	a9 = 65535
	*(*uint16)(unsafe.Add(a, uint32(f)+34)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 545261568
	ba = 17308
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ba)
	bb = Fn20565(m, ag, B, J, J)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn20487(m, l0, 53, bb, f)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ah = bd
	goto I
i:
	P = 0
	goto f
v:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19924(m, bx, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto i
u:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Fn19943(m, bk, 52)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(g))) = k
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = k
	bm = 65535
	*(*uint16)(unsafe.Add(a, uint32(g)+34)) = uint16(bm)
	bn = 149
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bn)
	L = g
	N = 1
	goto x
y:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(bB)
	bC = 182
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bC)
	r = am
	goto b
z:
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+87)))
	if bE != 0 {
		goto J
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ao = bF + p*20
K:
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = C
	goto A
J:
	ao = 25704920
	goto K
B:
	bH = Fn20127(m, b, 69, aq, ap, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn20779(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var ag, ct, c, cu, cv, aS, cw, aT, cx, aU, bJ, bK, bL, cy, n, f int32
	var ah, y, E, F, q, G, H, I, J, K, L, N, O, cz, aV, bM int32
	var bN, P, b, aW, bO, Q, bP, d, z, R, r, aX, S, s, t, T int32
	var A, B, U, ai, cA, cB, cC, bQ, cD, cE, bR, cF, cG, cH, cI, cJ int32
	var cK, cL, aY, cM, cN, aj, V, bS, aZ, bT, a0, bU, a1, a2, k, a3 int32
	var g, a4, h, cO, cP, u, i, j, cQ, cR, o, W, C, bV, a5, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, l, b5, a6, a7, a8, ak, a9, al int32
	var b6, ba, X, am, bb, b7, b8, bc, cS, an, b9, ca, cb, cc, bd, ao int32
	var cd, ce, ap, aq, cf, cT, be, cg, ch, ci, cj, ck, cU, D, ar, cV int32
	var v, cl, cm, bf, as, at, bg, au, av, aw, ax, ay, az, bh, aA, aB int32
	var aC, aD, aE, aF, aG, aH, cn, aI, bi, Y, e, Z, bj, aJ, bk, aa int32
	var bl, bm, bn, bo, bp, aK, cW, cX, co, cp, ab, bq, cY, cZ, c0, br int32
	var c1, aL, bs, ac, bt, ad, bu, bv, bw, bx, by, bz, bA, bB, aM, bC int32
	var bD, bE, cq, aN, aO int32
	var w, ae, af, c2, c3, c4, c5, c6, p, x, c7, c8, aP, c9, cr, aQ int64
	var aR, bF, bG, cs, da, bH, bI int64
	ag = 0
	w = 0
	ct = m.G0
	c = ct - 608
	m.G0 = c
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = w
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+16)))
	aT = cv + cw*48
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+20)))
	if cx&16 != 0 {
		aN = c
		aO = ag
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if bJ <= 0 {
		aN = c
		aO = ag
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	bL = 8
	cy = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	n = l0
	ae = l1
	af = l2
	f = c
	ah = ag
	y = aS
	E = ag
	F = c + 120
	q = bK
	G = aU
	H = aS + 24
	I = c + bL
	J = c - -64
	K = bK + bJ*48
	L = aT + bL
	N = cy
	O = c + 130
l:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(q)+13)))
	if cz&2 == 0 {
		goto m
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+24))
	c3 = *(*int64)(unsafe.Add(a, uint32(aV)+416))
	if c2&c3 == 0 {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	c4 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+176)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f)+168)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+184)) = c6
	bN = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = f + 56
	if bM <= 0 {
		goto o
	}
	P = n
	p = ae
	x = af
	b = f
	aW = ah
	bO = 0
	Q = y
	bP = E
	d = F
	z = bN
	R = q
	r = G
	aX = 1
	S = H
	s = I
	t = J
	T = K
	A = L
	B = N
	U = O
	ai = bN + bM*48
p:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(z)+13)))
	if cA&4 != 0 {
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if cC != B {
		as = P
		aQ = p
		aR = x
		at = b
		bg = aW
		au = bO
		av = Q
		aw = bP
		ax = d
		ay = R
		az = r
		bh = aX
		aA = S
		aB = s
		aC = t
		aD = T
		aE = A
		aF = B
		aG = U
		aH = ai
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = z
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bQ
	cD = 44
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(cD)
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = r
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cE
	bR = b + 192
r:
	cF = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(cF)
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bR
	cG = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+43)))
	if cH == 1 {
		goto s
	}
	cK = Fn20778(m, b+168, p)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto d
	}
	aY = cK
t:
	if aY == 0 {
		goto u
	}
	aj = aY
v:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	if V == 0 {
		goto w
	}
	if aX != 0 {
		goto x
	}
	aZ = aW & 65535
	bT = aZ << 4
	if bT != 0 {
		goto y
	}
z:
	a0 = 0
	if aZ != 0 {
		goto A
	}
	bf = a0
B:
	as = P
	aQ = p
	aR = x
	at = b
	bg = bf
	au = aj
	av = Q
	aw = bf
	ax = d
	ay = R
	az = r
	bh = a0
	aA = S
	aB = s
	aC = t
	aD = T
	aE = A
	aF = B
	aG = U
	aH = ai
g:
	cn = z + 48
	if uint32(cn) < uint32(aH) {
		P = as
		p = aQ
		x = aR
		b = at
		aW = bg
		bO = au
		Q = av
		bP = aw
		d = ax
		z = cn
		R = ay
		r = az
		aX = bh
		S = aA
		s = aB
		t = aC
		T = aD
		A = aE
		B = aF
		U = aG
		ai = aH
		goto p
	}
	aI = as
	bF = aQ
	bG = aR
	bi = at
	Y = au
	e = av
	Z = aw
	bj = ax
	aJ = ay
	bk = az
	aa = aA
	bl = aB
	bm = aC
	bn = aD
	bo = aE
	bp = aF
	aK = aG
h:
	cW = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(cW))) = aJ
	cX = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(cX)
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 8192
	co = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(co)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(co)
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(aa))) = cs
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = cs
	if Y != 0 {
		aL = Y
		goto e
	}
	cp = Z & 65535
	if cp == 0 {
		aL = Y
		goto e
	}
	ab = aK
	bq = 1
C:
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(cY)
	da = *(*int64)(unsafe.Add(a, uint32(ab-10)))
	*(*int64)(unsafe.Add(a, uint32(e))) = da
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(ab-2))))
	c0 = cZ + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(c0)
	br = Fn20823(m, aI, e)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto d
	}
	if br != 0 {
		aL = br
		goto e
	}
	if uint32(bq) < uint32(cp) {
		ab = ab + 16
		bq = bq + 1
		goto C
	}
	aL = br
e:
	bs = aI
	bH = bF
	bI = bG
	ac = bi
	bt = Z
	ad = aL
	bu = e
	bv = Z
	bw = bj
	bx = aJ
	by = bk
	bz = aa
	bA = bl
	bB = bm
	aM = bn
	bC = bo
	bD = bp
	bE = aK
i:
	if ad != 0 {
		aN = ac
		aO = ad
		goto c
	}
	cq = bx + 48
	if uint32(cq) < uint32(aM) {
		n = bs
		ae = bH
		af = bI
		f = ac
		ah = bt
		y = bu
		E = bv
		F = bw
		q = cq
		G = by
		H = bz
		I = bA
		J = bB
		K = aM
		L = bC
		N = bD
		O = bE
		goto l
	}
	aN = ac
	aO = ad
c:
	m.G0 = aN + 608
	return aO
m:
	bs = n
	bH = ae
	bI = af
	ac = f
	bt = ah
	ad = 0
	bu = y
	bv = E
	bw = F
	bx = q
	by = G
	bz = H
	bA = I
	bB = J
	aM = K
	bC = L
	bD = N
	bE = O
	goto i
n:
	bs = n
	bH = ae
	bI = af
	ac = f
	bt = ah
	ad = 0
	bu = y
	bv = E
	bw = F
	bx = q
	by = G
	bz = H
	bA = I
	bB = J
	aM = K
	bC = L
	bD = N
	bE = O
	goto i
o:
	aI = n
	bF = ae
	bG = af
	bi = f
	Y = 0
	e = y
	Z = E
	bj = F
	aJ = q
	bk = G
	aa = H
	bl = I
	bm = J
	bn = K
	bo = L
	bp = N
	aK = O
	goto h
q:
	cB = *(*int32)(unsafe.Add(a, uint32(z)+24))
	bR = cB
	goto r
s:
	cI = Fn20777(m, b+168, p, x)
	a = m.M
	cJ = m.ExcPending
	if cJ == 0 {
		aY = cI
		goto t
	}
d:
	return 0
u:
	cM = Fn20779(m, b+168, p, x)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto d
	}
	aj = cM
	goto v
w:
	aI = P
	bF = p
	bG = x
	bi = b
	Y = aj
	e = Q
	Z = 0
	bj = d
	aJ = R
	bk = r
	aa = S
	bl = s
	bm = t
	bn = T
	bo = A
	bp = B
	aK = U
	goto h
x:
	bS = V << 4
	if bS != 0 {
		goto D
	}
E:
	as = P
	aQ = p
	aR = x
	at = b
	bg = V
	au = aj
	av = Q
	aw = V
	ax = d
	ay = R
	az = r
	bh = 0
	aA = S
	aB = s
	aC = t
	aD = T
	aE = A
	aF = B
	aG = U
	aH = ai
	goto g
D:
	base.MemoryCopy(m, d, t, bS)
	goto E
y:
	base.MemoryCopy(m, s, d, bT)
	goto z
A:
	bU = a0
	a1 = 0
F:
	a2 = s + a1<<4
	k = bU
	a3 = 0
G:
	g = int32(*(*int16)(unsafe.Add(a, uint32(a2)+8)))
	a4 = t + a3<<4
	h = int32(*(*int16)(unsafe.Add(a, uint32(a4)+8)))
	if h <= g {
		goto H
	}
	if g+49 < h {
		u = h
		goto a
	}
	if g+31 < h {
		u = h + 1
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(h-g)+uint32(_consts[268]))))
	u = h + cP
a:
	c7 = *(*int64)(unsafe.Add(a, uint32(a4)))
	i = int32(*(*int16)(unsafe.Add(a, uint32(a2)+10)))
	j = int32(*(*int16)(unsafe.Add(a, uint32(a4)+10)))
	if j <= i {
		goto I
	}
	if i+49 < j {
		o = j
		goto b
	}
	if i+31 < j {
		o = j + 1
		goto b
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(j-i)+uint32(_consts[268]))))
	o = j + cR
b:
	c8 = *(*int64)(unsafe.Add(a, uint32(a2)))
	aP = c7 | c8
	W = k & 65535
	if W == 0 {
		goto j
	}
	C = d
	bV = k
J:
	a5 = base.I32_extend16_s(u)
	bW = int32(*(*int16)(unsafe.Add(a, uint32(C+8))))
	if a5 <= bW {
		goto K
	}
L:
	if bW <= a5 {
		goto M
	}
N:
	bX = bV - 1
	if bX&65535 != 0 {
		C = C + 16
		bV = bX
		goto J
	}
	if uint32(W) < 3 {
		goto j
	}
	bY = 1
	bZ = W - bY
	b0 = 3
	b1 = bZ & b0
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+128)))
	if uint32(b0) <= uint32((k-2)&65535) {
		goto O
	}
	ca = d
	cb = bY
	cc = b2
P:
	bd = ca
	ao = d + cb<<4
	cd = cc
	ce = b1
Q:
	ap = base.I32_extend16_s(cd)
	aq = int32(*(*int16)(unsafe.Add(a, uint32(ao+8))))
	if ap < aq {
		goto R
	}
	cf = aq
S:
	cT = base.B2i32(aq < ap)
	if aq < ap {
		goto T
	}
	be = bd
U:
	cg = ce - 1
	if cg != 0 {
		bd = be
		ao = ao + 16
		cd = cf
		ce = cg
		goto Q
	}
	ch = be
	ci = cT
	cj = bd
V:
	if ci != 0 {
		goto W
	}
	ck = cj + 8
X:
	cU = int32(*(*int16)(unsafe.Add(a, uint32(ck))))
	if cU <= a5 {
		v = k
		goto f
	}
	D = ch
	ar = k
k:
	*(*uint16)(unsafe.Add(a, uint32(D)+8)) = uint16(u)
	*(*int64)(unsafe.Add(a, uint32(D))) = aP
	cV = int32(*(*int16)(unsafe.Add(a, uint32(D)+10)))
	if cV <= base.I32_extend16_s(o) {
		v = ar
		goto f
	}
	*(*uint16)(unsafe.Add(a, uint32(D)+10)) = uint16(o)
	v = ar
f:
	cl = a3 + 1
	if cl != V {
		k = v
		a3 = cl
		goto G
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(v)
	cm = a1 + 1
	if cm != aZ {
		bU = v
		a1 = cm
		goto F
	}
	bf = v
	goto B
H:
	if h+49 < g {
		u = g
		goto a
	}
	if h+31 < g {
		u = g + 1
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(g-h)+uint32(_consts[268]))))
	u = g + cO
	goto a
I:
	if j+49 < i {
		o = i
		goto b
	}
	if j+31 < i {
		o = i + 1
		goto b
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(i-j)+uint32(_consts[268]))))
	o = i + cQ
	goto b
O:
	b4 = d
	l = b + 112
	b5 = b2
	a6 = 0
Y:
	a7 = base.I32_extend16_s(b5)
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(l+32))))
	if a7 < a8 {
		goto Z
	}
	ak = a8
aa:
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(l+48))))
	if ak < a9 {
		goto ab
	}
	al = a9
ac:
	b6 = l - -64
	ba = int32(*(*int16)(unsafe.Add(a, uint32(b6))))
	if al < ba {
		goto ad
	}
	X = ba
ae:
	am = int32(*(*int16)(unsafe.Add(a, uint32(l+80))))
	if X < am {
		goto af
	}
	bb = am
ag:
	if a8 < a7 {
		goto ah
	}
	b7 = b4
ai:
	if a9 < ak {
		goto aj
	}
	b8 = b7
ak:
	if ba < al {
		goto al
	}
	bc = b8
am:
	cS = base.B2i32(am < X)
	if am < X {
		goto an
	}
	an = bc
ao:
	b9 = a6 + 4
	if bZ&-4 != b9 {
		b4 = an
		l = b6
		b5 = bb
		a6 = b9
		goto Y
	}
	if b1 == 0 {
		ch = an
		ci = cS
		cj = bc
		goto V
	}
	ca = an
	cb = a6 + 5
	cc = bb
	goto P
j:
	b3 = d + W<<4
	*(*uint16)(unsafe.Add(a, uint32(b3)+10)) = uint16(o)
	D = b3
	ar = k + 1
	goto k
K:
	c9 = *(*int64)(unsafe.Add(a, uint32(C)))
	if c9&aP == aP {
		D = C
		ar = k
		goto k
	}
	goto L
M:
	cr = *(*int64)(unsafe.Add(a, uint32(C)))
	if cr&aP == cr {
		v = k
		goto f
	}
	goto N
Z:
	ak = a7
	goto aa
ab:
	al = ak
	goto ac
ad:
	X = al
	goto ae
af:
	bb = X
	goto ag
ah:
	b7 = l + 24
	goto ai
aj:
	b8 = l + 40
	goto ak
al:
	bc = l + 56
	goto am
an:
	an = l + 72
	goto ao
R:
	cf = ap
	goto S
T:
	be = ao
	goto U
W:
	ck = b + 112 + W<<4
	goto X
}
func Fn20923(m *base.Module, l0 int32) int32 {
	a := m.M
	var aU, b, i, o, W, aV, X, F, Y, Z, aW, aa, aX, p, aY, ab int32
	var aZ, a0, a1, a2, ac, j, a3, a4, ad, ae, a5, af, a6, a7, a8, G int32
	var a9, ba, bb, bc, bd, be, k, ag, c, ah, bf, bg, ai, aj, H, bh int32
	var bi, l, q, bj, ak, s, t, al, am, d, an, bk, u, v, bl, ao int32
	var bm, bn, ap, bo, bp, aq, bq, br, I, ar, w, as, bs, at, bt, au int32
	var bu, x, bv, y, av, aw, e, ax, bw, z, bx, ay, by, bz, az, bA int32
	var bB, aA, bC, bD, J, aB, A, aC, bE, bF, aD, bG, aE, aF, bH, bI int32
	var aG, K, bJ, L, B, N, aH, O, aI, aJ, P, aK, bK, bL, bM, bN int32
	var aL, bO, Q, aM, aN, bP, R, n, r, bQ, bR, aO, S, aP, aQ, bS int32
	var aR, bT, bU, bV, T, bW, bX, bY, aS, bZ, b0, b1, U, b2, f, V int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, C, g, cf, D int32
	var aT, h int32
	var E int64
	_, _ = a7, bU
	aU = m.G0
	b = aU - 96
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	W = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if X == 0 {
		goto k
	}
	F = W + 12
	Y = -1
l:
	Z = Y + 1
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if aW != X {
		F = F + 16
		Y = Z
		goto l
	}
	aa = Z
m:
	aX = *(*int32)(unsafe.Add(a, uint32(W+aa<<4)))
	p = Fn20122(m, i, aV, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = p
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aY)
	if p == 0 {
		goto h
	}
	ab = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+43)))
	if aZ != ab {
		goto n
	}
o:
	a1 = Fn20577(m, l0, p)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		h = ab
		goto b
	}
h:
	ac = 0
	j = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if j == ac {
		k = ac
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b + 32
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ad = a3 + a4
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = ad
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 14130
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14131
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+132))
	if af < ad {
		goto p
	}
	a7 = Fn20528(m, b+68, j)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+228))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(G)+228)) = a9 - ba
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bb | bc&32784
	bd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < bd {
		k = 1
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)+40))
	k = base.B2i32(0 < be)
d:
	if k != 0 {
		h = k
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if ag == 0 {
		h = k
		goto b
	}
	c = ag
q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah == 0 {
		goto i
	}
	Fn20583(m, l0, ah, b+32)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bg == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ai != 0 {
		h = ai
		goto b
	}
i:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj == 0 {
		goto r
	}
	H = Fn20689(m, i, aj, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if H == 0 {
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = 0
	q = Fn20500(m, l0, bi, H, l, l, l, l, l, l)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if q == 0 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t <= 0 {
		goto e
	}
	al = t & 3
	am = 0
	if 4 <= uint32(t) {
		goto u
	}
	ar = am
v:
	w = s + ar<<4 + 17
	as = al
w:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	at = 1
	bt = bs&65532 | at
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bt)
	au = as - at
	if au != 0 {
		w = w + 16
		as = au
		goto w
	}
e:
	Fn20583(m, l0, q, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if x == 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 < y {
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aG = base.B2i32(bI != 0)
z:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 0
	K = aG
j:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 0
	Fn20387(m, i, q, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	L = K
	B = H
A:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	if aH <= 0 {
		goto f
	}
	if L != 0 {
		goto f
	}
	O = 52
	aI = 0
	aJ = aH
	P = N
B:
	aK = O + P
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aK-31))))
	if bK&4 != 0 {
		goto C
	}
	Q = aJ
	aM = P
D:
	aN = aI + 1
	if aN < Q {
		O = O + 48
		aI = aN
		aJ = Q
		P = aM
		goto B
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if bP != 0 {
		goto E
	}
	R = L
F:
	if R != 0 {
		g = R
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n != 0 {
		goto G
	}
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	U = Fn20555(m, b+32, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if f == 0 {
		g = U
		goto c
	}
	if U != 0 {
		g = U
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 512
	V = 1
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	b4 = Fn20555(m, b+32, b3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		C = V
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b7 = Fn20555(m, b+32, b6)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		C = V
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ca = Fn20556(m, b+32, b9)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		C = V
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cd = Fn20556(m, b+32, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	C = cd
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	g = C
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Fn20386(m, i, B)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	D = g
I:
	if D != 0 {
		h = D
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aT != 0 {
		c = aT
		goto q
	}
	h = D
b:
	m.G0 = b + 96
	return h
k:
	aa = -32768
	goto m
n:
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(p)+34)))
	if 0 < a0 {
		goto h
	}
	goto o
a:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	Fn19984(m, l0, 9244169, b+16)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	k = 1
	goto d
r:
	D = 0
	goto I
s:
	h = 7
	goto b
t:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak
	L = 7
	B = ak
	goto A
u:
	d = s + 65
	an = am
J:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	u = 65532
	v = 1
	bl = bk&u | v
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bl)
	ao = d - 48
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	bn = bm&u | v
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(bn)
	ap = d - 32
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	bp = bo&u | v
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(bp)
	aq = d - 16
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	br = bq&u | v
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(br)
	I = an + 4
	if t&2147483644 != I {
		d = d - -64
		an = I
		goto J
	}
	if al == 0 {
		goto e
	}
	ar = I
	goto v
x:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	K = base.B2i32(bv != 0)
	goto j
y:
	av = y & 3
	aw = 0
	if 4 <= uint32(y) {
		goto K
	}
	aB = aw
L:
	A = x + aB<<4 + 17
	aC = av
M:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	bF = bE & 65532
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(bF)
	aD = aC - 1
	if aD != 0 {
		A = A + 16
		aC = aD
		goto M
	}
N:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aE = 0
	aF = base.B2i32(bG != aE)
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bH == aE {
		K = aF
		goto j
	}
	aG = aF
	goto z
K:
	e = x + 65
	ax = aw
O:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	z = 65532
	bx = bw & z
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bx)
	ay = e - 48
	by = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	bz = by & z
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(bz)
	az = e - 32
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	bB = bA & z
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(bB)
	aA = e - 16
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	bD = bC & z
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(bD)
	J = ax + 4
	if y&2147483644 != J {
		e = e - -64
		ax = J
		goto O
	}
	if av == 0 {
		goto N
	}
	aB = J
	goto L
C:
	bL = *(*int32)(unsafe.Add(a, uint32(aK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	Fn20583(m, l0, bM, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aL)))
	Q = bO
	aM = aL
	goto D
E:
	R = 7
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b + 32
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+228))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+24))
	aO = bQ + bR
	*(*int32)(unsafe.Add(a, uint32(r)+228)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14131
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S & -134254609
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	if S&524288 != 0 {
		goto P
	}
	aQ = 14130
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = *(*int32)(unsafe.Add(a, uint32(bS)+132))
	if aR < aO {
		goto R
	}
	bU = Fn20528(m, b+68, n)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bW = *(*int32)(unsafe.Add(a, uint32(T)+228))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(T)+228)) = bW - bX
	bY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bY | aS&32784
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS | S&134254608
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < bZ {
		goto S
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if 0 < b0 {
		g = 1
		goto c
	}
	goto H
P:
	aQ = aP
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	Fn19984(m, r, 9244169, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	g = 1
	goto c
S:
	g = 1
	goto c
}
func Fn21045(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, bt, G, H, bu, bv, bw, N, as, bx, by, V, bz, bA, f, c int32
	var b, x, e, k, n, at, W, o, I, au, bB, bC, bD, av, aw, y int32
	var O, z, X, J, bE, bF, ax, ay, az, ac, Y, ad, ae, af, aA, aB int32
	var bG, bH, bI, bJ, aC, aD, ag, bK, Z, bL, aE, aF, A, K, P, bM int32
	var bN, aG, bO, aH, bP, bQ, bR, aI, aJ, aK, bS, aL, aM, aN, B, g int32
	var h, p, i, q, C, aO, aP, ah, aQ, aR, aS, aT, ai, aU, aV, aj int32
	var ak, al, l, aW, r, s, t, bT, am, bU, bV, an, aX, aY, aZ, a0 int32
	var a1, bW, a2, a3, u, v, w, D, a4, bX, E, Q, F, R, j, S int32
	var bY, bZ, ao, a5, b0, b1, b2, a6, b3, b4, a7, T, b5, a8, a9, ba int32
	var bb, bc, bd, be, bf, U int32
	var b6, ap, bg, aq, bh, bi, bj, bk, L, bl, bm int64
	var bn, aa, bo, ab, ar, bp, bq, br, bs float64
	d = 0
	bt = m.G0
	G = bt - 32
	m.G0 = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(H)+108))
	if bu != 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(H)+16))
	b6 = int64(*(*int32)(unsafe.Add(a, uint32(l1))))
	as = 7
	bx = Fn19928(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	if bx != 0 {
		U = as
		goto d
	}
	V = Fn19930(m, b6<<3|1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	if V == 0 {
		U = as
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = V
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bA <= 0 {
		goto r
	}
	f = 0
	c = d
	b = V
	x = d
	e = d
	k = d
	n = d
s:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = at + f*12
	o = *(*int32)(unsafe.Add(a, uint32(W)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if I == 64 {
		A = f
		K = o
		P = x
		goto e
	}
	au = base.B2i32(I != 2)
	if base.B2i32(au == 0)&base.B2i32(N <= o) != 0 {
		A = f
		K = o
		P = x
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(W)+5)))
	if bB == 0 {
		B = f
		g = c
		h = b
		p = x
		i = e
		q = k
		C = n
		goto a
	}
	bC = base.B2i32(o < 0)
	if o < 0 {
		goto f
	}
	if N <= o {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)+96))
	switch bD - 65 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
f:
	if x != 0 {
		goto v
	}
	if bC&base.B2i32(au == 0) != 0 {
		ag = f
		goto l
	}
	av = f + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if av < aw {
		goto w
	}
	az = aw
x:
	ac = 0
	if ac < az {
		aS = c
		aT = ac
		ai = b
		aU = e
		aV = k
		goto m
	}
	E = 0
	Q = c
	F = ac
	R = b
	j = e
	S = 1
g:
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+R))) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bZ != 1 {
		T = d
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if base.B2i32(a5 == b0+1)&base.B2i32(0 < j) != 0 {
		goto y
	}
	if a5 != -1 {
		T = d
		goto h
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if b1 != 0 {
		goto z
	}
	a6 = 64
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 1
	T = a6
h:
	if S == 0 {
		goto B
	}
	a8 = E & F
	if j != 0 {
		goto C
	}
	if a8 != 0 {
		goto D
	}
	if (E|F)&1 != 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4703696862291427328
	L = 750000
i:
	bl = 1
	if L <= bl {
		goto F
	}
	bm = L
G:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = bm
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = T
	U = 0
d:
	m.G0 = G + 32
	return U
q:
	bv = Fn19948(m, 8837870, 0)
	a = m.M
	bw = m.ExcPending
	if bw == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bv
		U = 1
		goto d
	}
c:
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if b4 != 0 {
		goto I
	}
	a7 = 32
J:
	T = a7
	goto h
n:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c+b))) = uint8(b3)
	U = 19
	goto d
r:
	E = d
	Q = d
	F = d
	R = V
	j = d
	S = 1
	goto g
m:
	aj = 0
	ak = 4
	al = aj
	l = aS
	aW = aT
	r = aj
	s = aj
	t = aV
K:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = bT + ak
	bU = *(*int32)(unsafe.Add(a, uint32(am-4)))
	if 0 <= bU {
		u = l
		v = r
		w = s
		D = t
		goto b
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(am+1))))
	if bV == 0 {
		u = l
		v = r
		w = s
		D = t
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	aX = an - 1
	aY = 255
	if uint32((an^aX)&aY) <= uint32(aX&aY) {
		u = l
		v = r
		w = s
		D = t
		goto b
	}
	switch base.I32_ctz(an) - 2 {
	case 0, 3:
		goto L
	case 1, 2:
		goto M
	default:
		u = l
		v = r
		w = s
		D = t
	}
b:
	a4 = aW + 1
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a4 < bX {
		ak = ak + 12
		al = al + 8
		l = u
		aW = a4
		r = v
		s = w
		t = D
		goto K
	}
	E = base.B2i32(w != 0)
	Q = u
	F = v
	R = ai
	j = aU
	S = 1
	goto g
N:
	ah = 0
	if p != 0 {
		goto O
	}
	aR = 0
	if aP <= aR {
		E = aR
		Q = g
		F = ah
		R = h
		j = i
		S = 1
		goto g
	}
	aS = g
	aT = ah
	ai = h
	aU = i
	aV = q
	goto m
a:
	aO = B + 1
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aO < aP {
		f = aO
		c = g
		b = h
		x = p
		e = i
		k = q
		n = C
		goto s
	}
	goto N
e:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(at+A*12)+5)))
	if bM == 0 {
		goto n
	}
	if K < 0 {
		goto n
	}
	if K == N+1 {
		goto P
	}
	bO = 77
	*(*uint8)(unsafe.Add(a, uint32(c+b))) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = K
	aH = c + 1
	bP = Fn19949(m, 6, b+aH, 8963206, G+16)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	bR = Fn28022(m, bP)
	a = m.M
	aI = bR + aH
	aJ = e + 1
	aK = n
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = bS + A<<3
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(aL)+4)) = uint8(aM)
	aN = k + aM
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN
	B = A
	g = aI
	h = b
	p = P
	i = aJ
	q = aN
	C = aK
	goto a
l:
	bK = 61
	*(*uint8)(unsafe.Add(a, uint32(c+b))) = uint8(bK)
	Z = 1
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = bL + ag<<3
	*(*uint8)(unsafe.Add(a, uint32(aE)+4)) = uint8(Z)
	aF = k + Z
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	B = ag
	g = c + Z
	h = b
	p = Z
	i = e
	q = aF
	C = n
	goto a
k:
	if ae == 65 {
		goto R
	}
	aA = 71
S:
	*(*uint8)(unsafe.Add(a, uint32(c+b))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(G))) = ad
	aB = c + 1
	bG = Fn19949(m, 6, b+aB, 8963206, G)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	bI = Fn28022(m, bG)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aC = 1
	aD = k + aC
	*(*int32)(unsafe.Add(a, uint32(bJ+Y<<3))) = aD
	B = Y
	g = aB
	h = bI + b
	p = af
	i = e + aC
	q = aD
	C = n
	goto a
u:
	if I == 66 {
		Y = f
		ad = o
		ae = I
		af = x
		goto k
	}
	goto f
t:
	if 2 <= uint32((I-65)&255) {
		goto f
	}
	Y = f
	ad = o
	ae = I
	af = x
	goto k
v:
	B = f
	g = c
	h = b
	p = 1
	i = e
	q = k
	C = n
	goto a
w:
	y = av
	O = W + 17
T:
	z = *(*int32)(unsafe.Add(a, uint32(O-5)))
	X = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(O-1))))
	if J != 2 {
		goto U
	}
	if N <= z {
		A = y
		K = z
		P = X
		goto e
	}
V:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bE == 0 {
		goto W
	}
	if z < 0 {
		goto j
	}
	if N <= z {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)+96))
	switch bF - 65 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
j:
	if base.B2i32(J == 2)&base.B2i32(z < 0) != 0 {
		ag = y
		goto l
	}
	ax = y + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax < ay {
		y = ax
		O = O + 12
		goto T
	}
	az = ay
	goto x
U:
	if J == 64 {
		A = y
		K = z
		P = X
		goto e
	}
	goto V
W:
	B = y
	g = c
	h = b
	p = X
	i = e
	q = k
	C = n
	goto a
o:
	Y = y
	ad = z
	ae = J
	af = X
	goto k
X:
	if 1 < uint32((J-65)&255) {
		goto j
	}
	goto o
Y:
	if J == 66 {
		goto o
	}
	goto j
R:
	aA = 76
	goto S
P:
	if n == 0 {
		bN = 114
		*(*uint8)(unsafe.Add(a, uint32(c+b))) = uint8(bN)
		aG = 1
		aI = c + aG
		aJ = e
		aK = aG
		goto Q
	}
	B = A
	g = c
	h = b
	p = P
	i = e
	q = k
	C = 1
	goto a
O:
	aQ = 0
	E = aQ
	Q = g
	F = ah
	R = h
	j = i
	S = aQ
	goto g
p:
	*(*uint8)(unsafe.Add(a, uint32(l+ai))) = uint8(a1)
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a2 = 1
	a3 = t + a2
	*(*int32)(unsafe.Add(a, uint32(bW+al))) = a3
	u = l + a2
	v = aZ
	w = a0
	D = a3
	goto b
L:
	if r != 0 {
		goto Z
	}
	aZ = 1
	a0 = s
	a1 = 62
	goto p
M:
	if s == 0 {
		aZ = r
		a0 = 1
		a1 = 60
		goto p
	}
	u = l
	v = r
	w = 1
	D = t
	goto b
Z:
	u = l
	v = 1
	w = s
	D = t
	goto b
z:
	b2 = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if b2 != 0 {
		T = d
		goto h
	}
	a6 = 192
	goto A
I:
	a7 = 160
	goto J
B:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = 1
	if j != 0 {
		goto aa
	}
	bn = float64(25)
ab:
	*(*float64)(unsafe.Add(a, uint32(l1)+40)) = bn
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b5 | 1
	goto H
aa:
	bn = float64(25000)
	goto ab
C:
	if a8 != 0 {
		goto ac
	}
	if (E|F)&1 != 0 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4677104761256804352
ae:
	aa = float64(50000)
af:
	ap = base.I64_trunc_sat_f64_s(base.F64_div(aa, float64(40)))
	if j < 2 {
		L = ap
		goto i
	}
	a9 = j - 1
	ba = 3
	bb = a9 & ba
	if uint32(ba) <= uint32(j-2) {
		goto ag
	}
	bh = ap
	bp = aa
ah:
	be = bb
	bi = bh
	bq = bp
ai:
	bj = base.I64_div_s(bi, int64(2))
	br = base.F64_mul(bq, float64(2.5))
	bf = be - 1
	if bf != 0 {
		be = bf
		bi = bj
		bq = br
		goto ai
	}
	bk = bj
	bs = br
aj:
	*(*float64)(unsafe.Add(a, uint32(l1)+40)) = bs
	L = bk
	goto i
ac:
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4677104761256804352
	goto ae
ad:
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4675386774338404352
	aa = float64(37500)
	goto af
ag:
	bc = a9 & -4
	bg = ap
	bo = aa
ak:
	aq = base.I64_div_s(bg, int64(16))
	ab = float64(2.5)
	ar = base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(bo, ab), ab), ab), ab)
	bd = bc - 4
	if bd != 0 {
		bc = bd
		bg = aq
		bo = ar
		goto ak
	}
	if bb == 0 {
		bk = aq
		bs = ar
		goto aj
	}
	bh = aq
	bp = ar
	goto ah
D:
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4694689663036686336
	L = 187500
	goto i
E:
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4702086249555427328
	L = 562500
	goto i
F:
	bm = bl
	goto G
}
func Fn21995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, h, d, cl, z, an, f, cm, A, cn, co, cp, cq, ao, cr, cs int32
	var ap, ct, b, j, B, t, aq, ar, cu, cv, cw, cx, cy, as, at, cz int32
	var cA, au, cB, cC, av, cD, cE, i, o, cF, cG, cH, p, u, q, aw int32
	var cI, cJ, ax, ay, az, aA, aB, aC, aD, aE, v, aF, aG, C, aH, cK int32
	var cL, cM, aI, cN, cO, cP, k, cQ, cR, aJ, D, E, aK, cS, cT, cU int32
	var aL, aM, aN, aO, cV, F, cW, cX, w, aP, cY, aQ, cZ, c0, c1, aR int32
	var c2, c3, c4, G, c5, c6, c7, c8, e, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, H, dl, dm, aS, dn, aT, aU, do, aV, aW, dp int32
	var aX, aY, dq, aZ, a0, a1, r, x, a2, a3, dr, a4, a5, a6, ds, dt int32
	var I, a7, a8, du, J, K, a9, dv, ba, L, bb, bc, dw, c, bd, be int32
	var bf, dx, bg, bh, bi, dy, dz, N, bj, bk, dA, O, P, bl, dB, bm int32
	var Q, bn, bo, bp, bq, dC, br, bs, bt, dD, dE, R, bu, bv, dF, S int32
	var T, bw, dG, bx, U, by, bz, bA, bB, dH, bC, bD, bE, dI, dJ, V int32
	var bF, bG, dK, W, X, bH, dL, bI, Y, bJ, bK, bL, bM, dM, bN, bO int32
	var bP, dN, dO, Z, bQ, bR, dP, aa, ab, bS, dQ, bT, ac, bU, bV, bW int32
	var bX, dR, bY, bZ, b0, dS, dT, ad, b1, b2, dU, ae, af, b3, dV, b4 int32
	var ag, b5, y, b6, b7, dW, b8, b9, ca, dX, dY, ah, cb, cc, dZ, ai int32
	var aj, cd, d0, ce, ak, cf, d1, d2, d3, al, d4, d5, cg, d6, g, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var l, ch, ci, am, cj, eh, ck, ei, ej, n int64
	s = 0
	h = m.G0
	d = h + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = s
	if l2 == s {
		goto w
	}
	z = 4
x:
	*(*uint8)(unsafe.Add(a, uint32(d)+51)) = uint8(z)
	an = 27
	f = Fn22014(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if f == 0 {
		g = an
		goto b
	}
	A = Fn22019(m, f, 0, l1, 520)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if A == 0 {
		goto y
	}
	if uint32(A) <= 32 {
		goto z
	}
	cg = 8641268
A:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cg
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	Fn21514(m, l0, 8578480, h+-32)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	g = 5
b:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	d8 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[d8].(func(*base.Module, int32))(m, d7)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+60))
	eb = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[eb].(func(*base.Module, int32))(m, ea)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ee = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[ee].(func(*base.Module, int32))(m, ed)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	Fn22015(m, f)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.G0 = d - -64
	return g
w:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+718)))
	z = cl
	goto x
a:
	return 0
y:
	co = Fn22017(m, f, 1, h+-12, 32768)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	switch co {
	case 0:
		goto B
	default:
		g = an
		goto b
	case 10:
		ap = z
	}
C:
	ct = m.G0
	b = ct - 112
	m.G0 = b
	j = ap & 255
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(j)
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t == B {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aq != 0 {
		goto D
	}
E:
	cu = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[cu].(func(*base.Module, int32))(m, t)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
h:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	cw = 1080
	*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(cw)
	cx = Fn22017(m, f, 1, b+52, 32776)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	switch cx {
	case 0:
		goto F
	default:
	case 7:
		e = 27
		goto c
	}
	switch j {
	case 0, 1:
		goto G
	case 2, 3, 8:
		goto H
	case 4:
		p = 23807328
		goto d
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn21514(m, l0, 9263788, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	e = 5
c:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	da = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[da].(func(*base.Module, int32))(m, c9)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dd = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[dd].(func(*base.Module, int32))(m, dc)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dg = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[dg].(func(*base.Module, int32))(m, df)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	di = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dj = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[dj].(func(*base.Module, int32))(m, di)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	m.G0 = b + 112
	if e != 0 {
		g = e
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+51)))
	if uint32(H) <= 8 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	Fn21514(m, l0, 9263788, d)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	g = 5
	goto b
B:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ao = Fn21759(m, l0, cq, h+-13, l1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if ao != 0 {
		g = ao
		goto b
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+51)))
	ap = cs
	goto C
D:
	ar = aq - 1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ar
	if ar != 0 {
		goto h
	}
	goto E
e:
	ch = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if ch == 1 {
		goto M
	}
	if ch != 8589934592 {
		goto N
	}
	aw = 1
O:
	cI = Fn22017(m, f, 6, b+48, 2)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI == 7 {
		goto P
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ax != 0 {
		goto Q
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+716)))
	if aI != 0 {
		goto R
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(q)+28)))
	*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(cN)
i:
	cO = Fn22017(m, f, 5, b+84, 64)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		goto S
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	cQ = Fn28022(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cQ
	if aw == 0 {
		goto f
	}
	cR = 8438768
	if k == 0 {
		goto T
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[269])))
	if aJ != 0 {
		goto U
	}
	aO = k
V:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	F = base.B2i32(cV == 0)
j:
	if F == 0 {
		goto f
	}
	cW = Fn22017(m, f, 7, b+88, 64)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW != 0 {
		goto W
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aP != 47 {
		goto X
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	aQ = cY
Y:
	if aQ != 0 {
		goto Z
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ej
f:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c1 == 0 {
		goto aa
	}
ab:
	c3 = Fn22017(m, f, 10, b+92, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 7 {
		e = 27
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if G != 0 {
		goto ac
	}
ad:
	*(*uint8)(unsafe.Add(a, uint32(h+-13))) = uint8(u)
	c6 = Fn21753(m, b+56, l3)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	e = c6
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	u = j
	q = p
	goto e
J:
	p = 23807360
	goto d
g:
	if 8 < uint32(i) {
		u = i
		q = o
		goto e
	}
	if int32(1)<<(uint(i)%32)&268 == 0 {
		u = i
		q = o
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, _consts[270]))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if cG&16 != 0 {
		u = i
		q = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn21514(m, l0, 9217500, b+32)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e = 4
	goto c
F:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	au = Fn21833(m, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	cC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	av = Fn21759(m, l0, cC, b+111, l1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if av != 0 {
		e = av
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	i = cE
	o = au
	goto g
K:
	p = 23807424
	goto d
I:
	p = 23807392
	goto d
H:
	at = 23806784
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	i = j
	o = at
	goto g
G:
	as = 23806752
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	i = j
	o = as
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn21514(m, l0, 9263823, b+16)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	e = 7
	goto c
M:
	aw = 0
	goto O
P:
	e = 27
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	ay = b + 36
	az = b + 40
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(az))) = ci
	aA = 8
	aB = *(*int32)(unsafe.Add(a, uint32(ay)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if uint32((aC-58)&255) < 246 {
		C = aA
		goto k
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[271]))))
	if aD == 0 {
		C = aA
		goto k
	}
	aE = aD
	v = aB + 1
	am = ci
ae:
	cj = base.I64_extend_i32_u(aE) & 15
	eh = base.I64_div_s(65535-cj, int64(10))
	if eh < am {
		goto af
	}
	ck = am*10 + cj
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if uint32((aF-58)&255) < 246 {
		goto ag
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[271]))))
	if aG != 0 {
		aE = aG
		v = v + 1
		am = ck
		goto ae
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(ay))) = v
	*(*int64)(unsafe.Add(a, uint32(az))) = ck
	C = 0
k:
	aH = C
ah:
	if aH == 0 {
		goto ai
	}
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cL = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[cL].(func(*base.Module, int32))(m, cK)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto i
af:
	aH = 7
	goto ah
ai:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(ei)
	goto aj
R:
	*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(aI)
	goto i
S:
	e = 27
	goto c
T:
	F = base.B2i32(cR|k == 0)
	goto j
U:
	D = 8438769
	E = k
	aK = aJ
ak:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[272]))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[272]))))
	if cS != cU {
		goto al
	}
	aL = 1
	aM = E + aL
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aN != 0 {
		D = D + aL
		E = aM
		aK = aN
		goto ak
	}
	aO = aM
	goto V
al:
	F = 0
	goto j
W:
	e = 27
	goto c
X:
	aQ = 47 - aP
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	cZ = Fn28022(m, w)
	a = m.M
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+103)) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	goto f
aa:
	aR = Fn21752(m, l0, b+56, 0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if aR != 0 {
		e = aR
		goto c
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	c5 = Fn28022(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5
	goto ad
l:
	aS = Fn22017(m, f, 2, h+-4, 64)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	switch aS {
	case 0, 11:
		goto am
	default:
	}
	aT = 3
	aU = aS - 5
	if uint32(aU) <= uint32(aT) {
		goto an
	}
	aV = aT
ao:
	g = aV
	goto b
L:
	if int32(1)<<(uint(H)%32)&271 == 0 {
		goto l
	}
	if l2 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	Fn21514(m, l0, 9263859, h+-48)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	g = 5
	goto b
am:
	aW = Fn22017(m, f, 3, h+-8, 64)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	switch aW {
	case 0, 12:
		goto ap
	default:
	}
	aX = 3
	aY = aW - 5
	if uint32(aY) <= uint32(aX) {
		goto aq
	}
	aZ = aX
ar:
	g = aZ
	goto b
an:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[273]))))
	aV = do
	goto ao
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if a0|a1 != 0 {
		goto as
	}
	if l2 != 0 {
		goto m
	}
	c = l0 + 780
	bd = 48
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+uint32(_consts[4]))))
	bh = bg & bd
	bi = *(*int32)(unsafe.Add(a, uint32(bf+bh<<2)))
	if bi == be {
		goto at
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = bh
	bj = bi
	bk = be
au:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(N+dy))))
	if dA == bd {
		Q = bj
		goto n
	}
	O = 0
	P = (N + 1) & bg
	bl = *(*int32)(unsafe.Add(a, uint32(bf+P<<2)))
	if bl == O {
		Q = O
		goto n
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(P+dz))))
	bm = bk + 1
	if uint32(bm&255) <= uint32(dB) {
		N = P
		bj = bl
		bk = bm
		goto au
	}
	Q = O
n:
	bn = Q
av:
	if bn != 0 {
		goto o
	}
	bo = 49
	bp = 0
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[4]))))
	bs = br & bo
	bt = *(*int32)(unsafe.Add(a, uint32(bq+bs<<2)))
	if bt == bp {
		goto aw
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = bs
	bu = bt
	bv = bp
ax:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(R+dD))))
	if dF == bo {
		U = bu
		goto p
	}
	S = 0
	T = (R + 1) & br
	bw = *(*int32)(unsafe.Add(a, uint32(bq+T<<2)))
	if bw == S {
		U = S
		goto p
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(T+dE))))
	bx = bv + 1
	if uint32(bx&255) <= uint32(dG) {
		R = T
		bu = bw
		bv = bx
		goto ax
	}
	U = S
p:
	by = U
ay:
	if by != 0 {
		goto o
	}
	bz = 25
	bA = 0
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[4]))))
	bD = bC & bz
	bE = *(*int32)(unsafe.Add(a, uint32(bB+bD<<2)))
	if bE == bA {
		goto az
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = bD
	bF = bE
	bG = bA
aA:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(V+dI))))
	if dK == bz {
		Y = bF
		goto q
	}
	W = 0
	X = (V + 1) & bC
	bH = *(*int32)(unsafe.Add(a, uint32(bB+X<<2)))
	if bH == W {
		Y = W
		goto q
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(X+dJ))))
	bI = bG + 1
	if uint32(bI&255) <= uint32(dL) {
		V = X
		bF = bH
		bG = bI
		goto aA
	}
	Y = W
q:
	bJ = Y
aB:
	if bJ == 0 {
		goto m
	}
o:
	bK = 48
	bL = 0
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+uint32(_consts[4]))))
	bO = bN & bK
	bP = *(*int32)(unsafe.Add(a, uint32(bM+bO<<2)))
	if bP == bL {
		goto aC
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = bO
	bQ = bP
	bR = bL
aD:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(Z+dN))))
	if dP == bK {
		ac = bQ
		goto r
	}
	aa = 0
	ab = (Z + 1) & bN
	bS = *(*int32)(unsafe.Add(a, uint32(bM+ab<<2)))
	if bS == aa {
		ac = aa
		goto r
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab+dO))))
	bT = bR + 1
	if uint32(bT&255) <= uint32(dQ) {
		Z = ab
		bQ = bS
		bR = bT
		goto aD
	}
	ac = aa
r:
	bU = ac
aE:
	bV = 49
	bW = 0
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+uint32(_consts[4]))))
	bZ = bY & bV
	b0 = *(*int32)(unsafe.Add(a, uint32(bX+bZ<<2)))
	if b0 == bW {
		goto aF
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = bZ
	b1 = b0
	b2 = bW
aG:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(ad+dS))))
	if dU == bV {
		ag = b1
		goto s
	}
	ae = 0
	af = (ad + 1) & bY
	b3 = *(*int32)(unsafe.Add(a, uint32(bX+af<<2)))
	if b3 == ae {
		ag = ae
		goto s
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(af+dT))))
	b4 = b2 + 1
	if uint32(b4&255) <= uint32(dV) {
		ad = af
		b1 = b3
		b2 = b4
		goto aG
	}
	ag = ae
s:
	b5 = ag
aH:
	y = 0
	b6 = 25
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[4]))))
	b9 = b8 & b6
	ca = *(*int32)(unsafe.Add(a, uint32(b7+b9<<2)))
	if ca == y {
		goto aI
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = b9
	cb = ca
	cc = y
aJ:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah+dX))))
	if dZ == b6 {
		ak = cb
		goto t
	}
	ai = 0
	aj = (ah + 1) & b8
	cd = *(*int32)(unsafe.Add(a, uint32(b7+aj<<2)))
	if cd == ai {
		ak = ai
		goto t
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+dY))))
	ce = cc + 1
	if uint32(ce&255) <= uint32(d0) {
		ah = aj
		cb = cd
		cc = ce
		goto aJ
	}
	ak = ai
t:
	cf = ak
aK:
	d1 = Fn21624(m, bU, b5, y, y, cf, 2, l3+4)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	al = d1
u:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+51)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+8)) = uint8(d4)
	g = al
	goto b
aq:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[273]))))
	aZ = dq
	goto ar
as:
	r = 0
	x = l0 + 780
	a2 = 25
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(x)+62)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[4]))))
	a5 = a4 & a2
	a6 = *(*int32)(unsafe.Add(a, uint32(a3+a5<<2)))
	if a6 == r {
		goto aL
	}
	ds = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(x)+8))
	I = a5
	a7 = a6
	a8 = r
aM:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(I+ds))))
	if du == a2 {
		L = a7
		goto v
	}
	J = 0
	K = (I + 1) & a4
	a9 = *(*int32)(unsafe.Add(a, uint32(a3+K<<2)))
	if a9 == J {
		L = J
		goto v
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(K+dt))))
	ba = a8 + 1
	if uint32(ba&255) <= uint32(dv) {
		I = K
		a7 = a9
		a8 = ba
		goto aM
	}
	L = J
v:
	bb = L
aN:
	bc = Fn21624(m, a0, a1, r, r, bb, 1, l3+4)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if bc == 0 {
		al = r
		goto u
	}
	g = bc
	goto b
aL:
	bb = 0
	goto aN
m:
	Fn21625(m, l3+4)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	al = 0
	goto u
at:
	bn = 0
	goto av
aw:
	by = 0
	goto ay
az:
	bJ = 0
	goto aB
aC:
	bU = 0
	goto aE
aF:
	b5 = 0
	goto aH
aI:
	cf = 0
	goto aK
z:
	d5 = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[274])))
	cg = d5
	goto A
}
func Fn22040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var k, ax, b, O, ay, az, P, q, r, y, aA, aB, Q, aC, R, aD int32
	var aE, aF, S, T, s, aG, aH, U, aI, aJ, aK, aL, V, W, t, aM int32
	var aN, X, aO, aP, aQ, aR, aS, u, aT, aU, Y, aV, aW, aX, aY, c int32
	var aZ, n, a0, o, z, Z, A, B, aa, a1, a2, a3, ab, ac, ad, ae int32
	var a4, C, af, a5, a6, a7, a8, ag, a9, ba, bb, v, D, bc, ah, bd int32
	var be, bf, bg, ai, aj, bh, bi, bj, bk, bl, bm, p, bn, ak, bo, bp int32
	var bq, br, bs, al, i, bt, am, bu, E, bv, an, bw, bx, j, by, l int32
	var bz, ao, bA, bB, bC, bD, bE, bF, bG, F, ap, G, bH, aq, bI, bJ int32
	var bK, ar, as, bL, bM, at, bN, au, bO, bP, H, I, J, av, w, K int32
	var L, N, aw, e, d, f, g, h, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY int32
	var x, bZ int64
	k = 0
	ax = m.G0
	b = ax - 592
	m.G0 = b
	if l1 == k {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = ay
	q = az
n:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int32)(unsafe.Add(a, uint32(l5))) = r
	y = b + 216
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 4096
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = x
	aA = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if aA == 0 {
		goto o
	}
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if aB == 0 {
		goto q
	}
r:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+37)))
	if aF&2 != 0 {
		goto s
	}
t:
	V = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q
	if V != 0 {
		goto u
	}
	W = 9357320
v:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = W
	t = Fn21687(m, 8561134, b+192)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	aN = Fn28022(m, t)
	a = m.M
	X = m.T0[l8].(func(*base.Module, int32, int32, int32) int32)(m, b+560, t, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[aP].(func(*base.Module, int32))(m, t)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if X != 0 {
		w = X
		goto c
	}
	m.T0[l7].(func(*base.Module, int32, int32))(m, b+560, b+400)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+36)))
	if aS&1 != 0 {
		goto w
	}
x:
	c = Fn22037(m, l3)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l2
	n = Fn21687(m, 8561137, b+160)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if n != 0 {
		goto y
	}
z:
	I = c
	J = 0
g:
	av = 0
	e = I
	d = 27
	f = av
	g = J
	h = av
b:
	bQ = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[bQ].(func(*base.Module, int32))(m, g)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[bS].(func(*base.Module, int32))(m, f)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[bU].(func(*base.Module, int32))(m, e)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[bW].(func(*base.Module, int32))(m, h)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if d != 0 {
		goto A
	}
h:
	m.G0 = b + 592
	return d
m:
	O = 9357320
	P = O
	q = O
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = 1
	goto p
e:
	aw = 0
	e = K
	d = L
	f = aw
	g = N
	h = aw
	goto b
c:
	K = 0
	L = w
	N = k
	goto e
q:
	Q = Fn21834(m, l0, b+480, 12)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if Q != 0 {
		w = Q
		goto c
	}
	R = Fn22165(m, b+480, 12, b+236, b+232)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if R != 0 {
		w = R
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = aE
	goto r
a:
	return 0
s:
	S = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = q
	if S != 0 {
		goto B
	}
	T = 9357320
C:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = T
	s = Fn21687(m, 8561137, b+208)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if s == 0 {
		goto D
	}
	aH = Fn28022(m, s)
	a = m.M
	U = m.T0[l8].(func(*base.Module, int32, int32, int32) int32)(m, b+560, s, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[aJ].(func(*base.Module, int32))(m, s)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if U != 0 {
		e = 0
		d = U
		f = k
		g = k
		h = k
		goto b
	}
	m.T0[l7].(func(*base.Module, int32, int32))(m, b+560, b+240)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto t
B:
	T = S
	goto C
D:
	w = 27
	goto c
u:
	W = V
	goto v
d:
	I = 0
	J = k
	goto g
w:
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 400
	u = Fn21687(m, 8561134, b+176)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	aU = Fn28022(m, u)
	a = m.M
	Y = m.T0[l8].(func(*base.Module, int32, int32, int32) int32)(m, b+560, u, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[aW].(func(*base.Module, int32))(m, u)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if Y != 0 {
		e = 0
		d = Y
		f = k
		g = k
		h = k
		goto b
	}
	m.T0[l7].(func(*base.Module, int32, int32))(m, b+560, b+400)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto x
f:
	K = c
	L = H
	N = 0
	goto e
E:
	am = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if am == 0 {
		goto F
	}
	an = Fn22037(m, am)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if an != 0 {
		j = an
		goto i
	}
G:
	e = c
	d = 27
	f = 0
	g = D
	h = i
	goto b
y:
	o = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if o == 0 {
		goto j
	}
	z = 8459508
	if o == 0 {
		goto H
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Z != 0 {
		goto I
	}
	ae = z
J:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	C = base.B2i32(a4 == 0)
k:
	if C == 0 {
		goto j
	}
	af = m.T0[l8].(func(*base.Module, int32, int32, int32) int32)(m, b+560, 9357320, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if af != 0 {
		goto K
	}
	m.T0[l7].(func(*base.Module, int32, int32))(m, b+560, b+480)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 480
	ag = Fn21687(m, 8561137, b+144)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[ba].(func(*base.Module, int32))(m, n)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ag != 0 {
		v = ag
		goto l
	}
	H = 27
	goto f
l:
	D = 0
	bc = Fn28022(m, v)
	a = m.M
	ah = m.T0[l8].(func(*base.Module, int32, int32, int32) int32)(m, b+560, v, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[be].(func(*base.Module, int32))(m, v)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if ah != 0 {
		K = c
		L = ah
		N = D
		goto e
	}
	m.T0[l7].(func(*base.Module, int32, int32))(m, b+560, b+320)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if aj != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 320
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 400
	bl = Fn21687(m, 8561134, b+96)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	p = bl
M:
	if p == 0 {
		I = c
		J = D
		goto g
	}
	bn = Fn28022(m, p)
	a = m.M
	ak = m.T0[l8].(func(*base.Module, int32, int32, int32) int32)(m, b+560, p, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[bp].(func(*base.Module, int32))(m, p)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if ak != 0 {
		H = ak
		goto f
	}
	m.T0[l7].(func(*base.Module, int32, int32))(m, b+560, b+480)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+37)))
	if bs&2 != 0 {
		goto N
	}
	al = q
O:
	i = Fn22037(m, al)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if i != 0 {
		goto E
	}
	goto z
j:
	v = n
	goto l
H:
	C = base.B2i32(o|z == 0)
	goto k
I:
	A = o + 1
	B = z
	aa = Z
P:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[272]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[272]))))
	if a1 != a3 {
		goto Q
	}
	ab = 1
	ac = B + ab
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ad != 0 {
		A = A + ab
		B = ac
		aa = ad
		goto P
	}
	ae = ac
	goto J
Q:
	C = 0
	goto k
K:
	a6 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[a6].(func(*base.Module, int32))(m, n)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	H = af
	goto f
L:
	bh = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(b+128))) = aj
	*(*int32)(unsafe.Add(a, uint32(b+132))) = b + 320
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 400
	bj = Fn21687(m, 8561078, b+112)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	p = bj
	goto M
N:
	al = b + 240
	goto O
i:
	by = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	l = Fn22037(m, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if l == 0 {
		goto R
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if ao != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 480
	bF = Fn22171(m, b+216, 9275266, b+32)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	F = bF
T:
	if F != 0 {
		e = c
		d = F
		f = j
		g = l
		h = i
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if ap != 0 {
		goto U
	}
V:
	ar = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if ar != 0 {
		goto W
	}
X:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+37)))
	if bM&2 != 0 {
		goto Y
	}
Z:
	au = b + 216
	bO = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bP
	e = c
	d = 0
	f = j
	g = l
	h = i
	goto b
aa:
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bx)
	j = E
	goto i
F:
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	E = m.T0[bu].(func(*base.Module, int32) int32)(m, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if E != 0 {
		goto aa
	}
	goto G
R:
	e = c
	d = 27
	f = j
	g = 0
	h = i
	goto b
S:
	bA = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+84))) = bB
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bA
	*(*int32)(unsafe.Add(a, uint32(b+92))) = b + 480
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bC = Fn22171(m, b+216, 9275173, b - -64)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = bE + 1
	F = bC
	goto T
U:
	G = Fn22037(m, ap)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if G == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	aq = Fn22171(m, b+216, 9275159, b+16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[bJ].(func(*base.Module, int32))(m, G)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if aq != 0 {
		e = c
		d = aq
		f = j
		g = l
		h = i
		goto b
	}
	goto V
ab:
	e = c
	d = 27
	f = j
	g = l
	h = i
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = Fn22171(m, b+216, 8560299, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if as != 0 {
		e = c
		d = as
		f = j
		g = l
		h = i
		goto b
	}
	goto X
Y:
	at = Fn22170(m, b+216, 8780669)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if at != 0 {
		e = c
		d = at
		f = j
		g = l
		h = i
		goto b
	}
	goto Z
A:
	Fn21972(m, b+216)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn22401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aX, b, aq, aY, aZ, a0, ar, c, as, a1, a2, a3, at, a4, a5, au int32
	var a6, v, d, e, w, O, av, a7, a8, f, x, P, aw, a9, ba, g int32
	var y, Q, ax, bb, bc, h, z, R, ay, bd, be, i, A, S, az, bf int32
	var bg, j, B, T, aA, bh, bi, k, C, U, aB, bj, bk, l, D, V int32
	var aC, bl, bm, n, E, W, aD, bn, bo, o, F, X, aE, bp, bq, p int32
	var G, Y, aF, br, bs, q, H, Z, aG, bt, bu, r, I, aa, aH, bv int32
	var bw, s, J, ab, aI, bx, by, t, K, ac, aJ, bz, bA, ad, bB, ae int32
	var af, L, ag, u, ah, ai, aj, aK, aL, aM, aN, ak, aO, al, aP, bC int32
	var bD, aQ, bE, bF, aR, aS, aT, am, an, ao, aU, N, bG, aV, bH, bI int32
	var bJ, bK, ap, aW int32
	aX = m.G0
	b = aX - 1312
	m.G0 = b
	if 4 <= uint32(l2) {
		goto r
	}
s:
	if l1 != 0 {
		goto t
	}
	ar = 104
u:
	c = *(*int32)(unsafe.Add(a, uint32(l0+ar+l2<<2)))
	if c == 0 {
		goto v
	}
w:
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	if at == 0 {
		goto x
	}
	v = at
y:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if d == 0 {
		goto z
	}
	if d == 0 {
		e = d
		goto b
	}
	base.MemoryFill(m, b+1040, int32(1), d)
	e = d
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	O = e + w
	if 257 <= uint32(O) {
		goto A
	}
B:
	if w == 0 {
		goto C
	}
	if w == 0 {
		f = O
		goto c
	}
	base.MemoryFill(m, b+1040+e, int32(2), w)
	f = O
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	P = f + x
	if 257 <= P {
		goto D
	}
E:
	if x == 0 {
		goto F
	}
	if x == 0 {
		g = P
		goto d
	}
	base.MemoryFill(m, b+1040+f, int32(3), x)
	g = P
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	Q = g + y
	if 257 <= Q {
		goto G
	}
H:
	if y == 0 {
		goto I
	}
	if y == 0 {
		h = Q
		goto e
	}
	base.MemoryFill(m, b+1040+g, int32(4), y)
	h = Q
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	R = h + z
	if 257 <= R {
		goto J
	}
K:
	if z == 0 {
		goto L
	}
	if z == 0 {
		i = R
		goto f
	}
	base.MemoryFill(m, b+1040+h, int32(5), z)
	i = R
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	S = i + A
	if 257 <= S {
		goto M
	}
N:
	if A == 0 {
		goto O
	}
	if A == 0 {
		j = S
		goto g
	}
	base.MemoryFill(m, b+1040+i, int32(6), A)
	j = S
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	T = j + B
	if 257 <= T {
		goto P
	}
Q:
	if B == 0 {
		goto R
	}
	if B == 0 {
		k = T
		goto h
	}
	base.MemoryFill(m, b+1040+j, int32(7), B)
	k = T
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	U = k + C
	if 257 <= U {
		goto S
	}
T:
	if C == 0 {
		goto U
	}
	if C == 0 {
		l = U
		goto i
	}
	base.MemoryFill(m, b+1040+k, int32(8), C)
	l = U
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	V = l + D
	if 257 <= V {
		goto V
	}
W:
	if D == 0 {
		goto X
	}
	if D == 0 {
		n = V
		goto j
	}
	base.MemoryFill(m, b+1040+l, int32(9), D)
	n = V
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	W = n + E
	if 257 <= W {
		goto Y
	}
Z:
	if E == 0 {
		goto aa
	}
	if E == 0 {
		o = W
		goto k
	}
	base.MemoryFill(m, b+1040+n, int32(10), E)
	o = W
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	X = o + F
	if 257 <= X {
		goto ab
	}
ac:
	if F == 0 {
		goto ad
	}
	if F == 0 {
		p = X
		goto l
	}
	base.MemoryFill(m, b+1040+o, int32(11), F)
	p = X
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	Y = p + G
	if 257 <= Y {
		goto ae
	}
af:
	if G == 0 {
		goto ag
	}
	if G == 0 {
		q = Y
		goto m
	}
	base.MemoryFill(m, b+1040+p, int32(12), G)
	q = Y
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	Z = q + H
	if 257 <= Z {
		goto ah
	}
ai:
	if H == 0 {
		goto aj
	}
	if H == 0 {
		r = Z
		goto n
	}
	base.MemoryFill(m, b+1040+q, int32(13), H)
	r = Z
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	aa = r + I
	if 257 <= aa {
		goto ak
	}
al:
	if I == 0 {
		goto am
	}
	if I == 0 {
		s = aa
		goto o
	}
	base.MemoryFill(m, b+1040+r, int32(14), I)
	s = aa
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	ab = s + J
	if 257 <= ab {
		goto an
	}
ao:
	if J == 0 {
		goto ap
	}
	if J == 0 {
		t = ab
		goto p
	}
	base.MemoryFill(m, b+1040+s, int32(15), J)
	t = ab
p:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ac = t + K
	if 257 <= ac {
		goto aq
	}
ar:
	if K != 0 {
		goto as
	}
	ad = t
at:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(b+1040+ad))) = uint8(bB)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1040)))
	if ae != 0 {
		goto au
	}
av:
	base.MemoryFill(m, v, int32(0), int32(1280))
	if l1 != 0 {
		goto aw
	}
	aS = 255
ax:
	if 0 < ad {
		goto ay
	}
az:
	m.G0 = b + 1312
	return
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = 50
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.T0[aZ].(func(*base.Module, int32))(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		goto s
	}
a:
	return
t:
	ar = 88
	goto u
v:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = 50
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.T0[a2].(func(*base.Module, int32))(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto w
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	au = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1280)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = au
	v = au
	goto y
z:
	e = 0
	goto b
A:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(av)))
	m.T0[a7].(func(*base.Module, int32))(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto B
C:
	f = e
	goto c
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = 8
	a9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.T0[a9].(func(*base.Module, int32))(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto E
F:
	g = f
	goto d
G:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = 8
	bb = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.T0[bb].(func(*base.Module, int32))(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto H
I:
	h = g
	goto e
J:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = 8
	bd = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.T0[bd].(func(*base.Module, int32))(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto K
L:
	i = h
	goto f
M:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = 8
	bf = *(*int32)(unsafe.Add(a, uint32(az)))
	m.T0[bf].(func(*base.Module, int32))(m, l0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto N
O:
	j = i
	goto g
P:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = 8
	bh = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.T0[bh].(func(*base.Module, int32))(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto Q
R:
	k = j
	goto h
S:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = 8
	bj = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.T0[bj].(func(*base.Module, int32))(m, l0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto T
U:
	l = k
	goto i
V:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = 8
	bl = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.T0[bl].(func(*base.Module, int32))(m, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto W
X:
	n = l
	goto j
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = 8
	bn = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.T0[bn].(func(*base.Module, int32))(m, l0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto Z
aa:
	o = n
	goto k
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = 8
	bp = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.T0[bp].(func(*base.Module, int32))(m, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto ac
ad:
	p = o
	goto l
ae:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = 8
	br = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.T0[br].(func(*base.Module, int32))(m, l0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto af
ag:
	q = p
	goto m
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = 8
	bt = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.T0[bt].(func(*base.Module, int32))(m, l0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto ai
aj:
	r = q
	goto n
ak:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = 8
	bv = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.T0[bv].(func(*base.Module, int32))(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto al
am:
	s = r
	goto o
an:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = 8
	bx = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.T0[bx].(func(*base.Module, int32))(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto ao
ap:
	t = s
	goto p
aq:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = 8
	bz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.T0[bz].(func(*base.Module, int32))(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto ar
as:
	if K != 0 {
		goto aA
	}
aB:
	ad = ac
	goto at
aA:
	base.MemoryFill(m, b+1040+t, int32(16), K)
	goto aB
au:
	af = 0
	L = 0
	ag = ae
	u = base.I32_extend8_s(ae)
aC:
	if base.I32_extend8_s(ag) == u {
		goto aD
	}
	ak = af
	aO = L
	al = ag
aE:
	if int32(1)<<(uint(u)%32) <= ak {
		goto aF
	}
aG:
	aQ = 1
	if al&255 != 0 {
		af = ak << (uint(aQ) % 32)
		L = aO
		ag = al
		u = u + aQ
		goto aC
	}
	goto av
aD:
	ah = af
	ai = b + L<<2
	aj = L
aH:
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	aK = 1
	aL = ah + aK
	aM = aj + aK
	aN = int32(*(*int8)(unsafe.Add(a, uint32(aj+(b+1040|1)))))
	if u == aN {
		ah = aL
		ai = ai + 4
		aj = aM
		goto aH
	}
	ak = aL
	aO = aM
	al = aN
	goto aE
aF:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = 8
	bC = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.T0[bC].(func(*base.Module, int32))(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto aG
aw:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	if bF != 0 {
		goto aI
	}
	aR = 15
aJ:
	aS = aR
	goto ax
aI:
	aR = 16
	goto aJ
ay:
	aT = v + 1024
	am = c + 17
	an = b
	ao = b + 1040
	aU = ac
aK:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if uint32(N) <= uint32(aS) {
		goto aL
	}
q:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = 8
	bH = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.T0[bH].(func(*base.Module, int32))(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
aM:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint8)(unsafe.Add(a, uint32(N+aT))) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(v+N<<2))) = bK
	ap = 1
	aW = aU - ap
	if aW != 0 {
		am = am + ap
		an = an + 4
		ao = ao + ap
		aU = aW
		goto aK
	}
	goto az
aL:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(N+aT))))
	if bG == 0 {
		goto aM
	}
	goto q
	goto q
}
func Fn25512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, bJ, x, h, bK, q, bL, bM, aK, bN, bO, e, bP, bQ, aL, g int32
	var y, aM, aN, X, bR, z, aO, J, aP, bS, aQ, aR, aS, b, i, j int32
	var aT, f, Y, Z, bT, bU, n, bV, aU, A, aa, ab, ac, bW, bX, bY int32
	var K, bZ, b0, aV, b1, aW, B, r, c, aX, ad, b2, aY, L, b3, aZ int32
	var ae, b4, a0, N, af, a1, b5, ag, a2, a3, a4, ah, a5, O, b6, a6 int32
	var a7, P, ai, o, b7, a8, a9, s, Q, R, C, ba, b8, bb, b9, aj int32
	var ak, ca, S, bc, bd, al, be, cb, am, T, an, bf, bg, bh, t, cc int32
	var bi, ao, cd, D, ce, ap, aq, bj, bk, ar, bl, as, bm, bn, bo, bp int32
	var bq, E, br, bs, bt, bu, F, bv, at, cf, bw, cg, ch, bx, by, ci int32
	var cj, au, ck, cl, U, bz, p, av, aw, bA, ax, cm, cn, bB, bC, co int32
	var cp, cq, ay, az, bD, aA, bE, cr, cs, V, bF, ct, cu, u, v, d int32
	var cv, cw, k, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, w, cL, bG, cM, cN, cO, cP, cQ, cR, cS, aB, aC, cT, cU, cV int32
	var W, aD, cW, cX, cY, G, H, cZ, bH, bI, aE, c0, c1, c2, aF, aG int32
	var c3, c4, c5, I, aH, c6, c7, c8, c9, da, db int32
	var aI, aJ int64
	_, _, _, _, _, _, _ = bZ, ck, cz, cB, cF, cH, cJ
	l = 0
	bJ = m.G0
	x = bJ + -64
	m.G0 = x
	h = Fn25472(m, 96)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if h != 0 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bM {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
f:
	aK = Fn25472(m, 96)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if aK == 0 {
		goto t
	}
	e = Fn26039(m, aK)
	a = m.M
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = aJ
	bP = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(e))) = 24279424
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = aJ
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = aJ
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bQ {
		aF = l1
		aG = l
		goto g
	}
	aL = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) <= uint32(aL) {
		goto u
	}
	y = g
v:
	aM = y << 6
	if 67108863 < uint32(g) {
		goto w
	}
	aN = aM | 4
x:
	X = Fn25472(m, aN)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if X == 0 {
		f = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = y
	z = X + 4
	aO = y & 7
	if aO != 0 {
		goto y
	}
	aS = z
z:
	if uint32((y-1)&67108863) < 7 {
		f = z
		goto h
	}
	b = aS
A:
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(b+452))) = uint16(i)
	j = 24309316
	*(*int32)(unsafe.Add(a, uint32(b+448))) = j
	*(*uint16)(unsafe.Add(a, uint32(b+388))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b+384))) = j
	*(*uint16)(unsafe.Add(a, uint32(b+324))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b+320))) = j
	*(*uint16)(unsafe.Add(a, uint32(b+260))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b+256))) = j
	*(*uint16)(unsafe.Add(a, uint32(b+196))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b+192))) = j
	*(*uint16)(unsafe.Add(a, uint32(b+132))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b+128))) = j
	*(*uint16)(unsafe.Add(a, uint32(b+68))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = j
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	aT = b + 512
	if aT != aM+z {
		b = aT
		goto A
	}
	f = z
h:
	if g <= 0 {
		n = l
		goto i
	}
	Y = g << 2
	Z = Fn25472(m, Y)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if Z == 0 {
		n = l
		goto i
	}
	if Y != 0 {
		goto B
	}
C:
	Fn25474(m, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	n = Z
i:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < bV {
		goto D
	}
E:
	if 0 < g {
		goto F
	}
	aW = 0
	u = aW
	v = aW
j:
	d = Fn25472(m, 124)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if d == 0 {
		aB = u
		aC = v
		goto k
	}
	cw = m.G0
	k = cw - 80
	m.G0 = k
	Fn25410(m, k+44, l1, 1, l2)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn25410(m, k+8, l1, 0, l2)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 23950180
	cz = Fn25595(m, d+4, k+8)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = Fn25595(m, d+40, k+44)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = Fn25608(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = Fn25595(m, d+76, cD)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn25590(m, k+8)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = Fn25590(m, k+44)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 23951156
	w = Fn25472(m, 16)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if w != 0 {
		goto G
	}
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = bG
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bG
	if v != 0 {
		goto H
	}
I:
	if u != 0 {
		goto J
	}
K:
	cS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cS {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
l:
	m.G0 = k + 80
	G = 0
	H = d
c:
	Fn25474(m, n)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if f == 0 {
		aF = G
		aG = H
		goto g
	}
	bH = f - 4
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bI != 0 {
		goto L
	}
M:
	Fn24939(m, bH)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aF = G
	aG = H
g:
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	m.T0[c4].(func(*base.Module, int32))(m, e)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	I = aF
	aH = aG
m:
	if h != 0 {
		goto N
	}
O:
	if I != 0 {
		goto P
	}
n:
	m.G0 = x - -64
	return aH
a:
	return 0
s:
	q = Fn26039(m, h)
	a = m.M
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(q)+72)) = aI
	bL = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+12)) = uint16(bL)
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(q))) = 24279424
	*(*int64)(unsafe.Add(a, uint32(q)+80)) = aI
	*(*int64)(unsafe.Add(a, uint32(q)+88)) = aI
	goto f
t:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bO {
		I = l1
		aH = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	I = l1
	aH = l
	goto m
u:
	y = aL
	goto v
w:
	aN = -1
	goto x
y:
	J = z
	aP = aO
Q:
	bS = 2
	*(*uint16)(unsafe.Add(a, uint32(J+4))) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(J))) = 24309316
	aQ = J - -64
	aR = aP - 1
	if aR != 0 {
		J = aQ
		aP = aR
		goto Q
	}
	aS = aQ
	goto z
B:
	base.MemoryFill(m, Z, int32(0), Y)
	goto C
d:
	aD = 0
	if W == aD {
		G = l1
		H = aD
		goto c
	}
	cW = Fn23438(m, W)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn24939(m, cW)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	G = l1
	H = aD
	goto c
k:
	if aC == 0 {
		W = aB
		goto d
	}
	cT = Fn23438(m, aC)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn24939(m, cT)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	W = aB
	goto d
F:
	B = 0
	r = l
R:
	c = f + B<<6
	aX = 46
	ad = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aY < ad {
		goto S
	}
	L = aY >> 5
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aZ&2 != 0 {
		goto U
	}
	ae = b3
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = base.I32_extend16_s(aZ)
	if a0 < 0 {
		goto W
	}
	N = a0 >> 5
X:
	if ad < N {
		goto Y
	}
	af = N
Z:
	a1 = 0
	b5 = m.G0
	ag = b5 - 16
	m.G0 = ag
	*(*uint16)(unsafe.Add(a, uint32(ag)+14)) = uint16(aX)
	a2 = N - af
	if L < a2 {
		goto aa
	}
	a3 = a2
ab:
	a4 = 0
	if a4 <= L {
		goto ac
	}
	ah = a4
ad:
	if ah <= 0 {
		P = a1
		goto o
	}
	a5 = ah << 1
	O = ae + af<<1
ae:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if aX == b6 {
		goto af
	}
	a6 = 2
	a7 = a5 - a6
	if a7 != 0 {
		a5 = a7
		O = O + a6
		goto ae
	}
	P = a1
o:
	m.G0 = ag + 16
	if P != 0 {
		goto ag
	}
	ai = -1
ah:
	if ai < 0 {
		U = r
		goto p
	}
	o = ai + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if a8 < 0 {
		goto ai
	}
	a9 = a8 >> 5
aj:
	if o == a9 {
		U = r
		goto p
	}
	s = f + 16
	Q = 0
	R = n
	C = -1
ak:
	if Q == B {
		F = C
		goto e
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(s-12))))
	if ba&1 != 0 {
		goto al
	}
	bb = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = base.I32_extend16_s(ba)
	if aj&2 != 0 {
		goto am
	}
	ak = b9
an:
	ca = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if aj < 0 {
		goto ao
	}
	S = aj >> 5
ap:
	bc = S & (S >> 31)
	bd = S - bc
	if o < bd {
		goto aq
	}
	al = bd
ar:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if be&1 != 0 {
		E = 255
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = base.I32_extend16_s(be)
	if am < 0 {
		goto as
	}
	T = am >> 5
at:
	if bb < T {
		goto au
	}
	an = T
av:
	bf = T - an
	if o < bf {
		goto aw
	}
	bg = bf
ax:
	bh = 0
	if bh <= o {
		goto ay
	}
	t = bh
az:
	if ak == 0 {
		goto aA
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = bc << 1
	ao = ak + bi
	if al < 0 {
		goto aB
	}
	D = al
aC:
	ce = base.B2i32(t < D)
	ap = base.B2i32(D < t) - ce
	if t < D {
		goto aD
	}
	aq = D
aE:
	if aq <= 0 {
		E = ap
		goto b
	}
	if am&2 != 0 {
		goto aF
	}
	bj = cc
aG:
	bk = an<<1 + bj
	if bk == ao {
		E = ap
		goto b
	}
	ar = bk
	bl = aq + 1
	as = ao
aH:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if bm == bn {
		goto aI
	}
	E = int32(uint32(bm-bn)>>15) | 1
b:
	br = base.I32_extend8_s(E)
aJ:
	bs = br
aK:
	if bs != 0 {
		F = C
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(R)))
	if bt == 0 {
		goto aL
	}
	if bt&1 != 0 {
		goto aM
	}
	bu = C
aN:
	F = bu
e:
	bv = Q + 1
	if g != bv {
		s = s - -64
		Q = bv
		R = R + 4
		C = F
		goto ak
	}
	at = Fn26712(m, x, c, 0, o)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if F != -1 {
		au = r
		goto q
	}
	bw = n + B<<2
	cg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if cg != 0 {
		au = r
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bx = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	if bx < 0 {
		goto aO
	}
	by = bx >> 5
aP:
	Fn26757(m, at, by)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn26137(m, h, at, 1, l2)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = 3
	au = r + 1
q:
	ck = Fn26714(m, at)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	U = au
p:
	bz = B + 1
	if bz != g {
		B = bz
		r = U
		goto R
	}
	p = f
	av = n
	aw = 0
	bA = g
	ax = U
aQ:
	cm = *(*int32)(unsafe.Add(a, uint32(av)))
	if cm == 0 {
		goto aR
	}
	Fn26137(m, e, p, 2, l2)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ay = aw + 1
	az = ax
aS:
	bD = bA - 1
	if bD != 0 {
		p = p - -64
		av = av + 4
		aw = ay
		bA = bD
		ax = az
		goto aQ
	}
	aA = 0
	if aA < az {
		goto aT
	}
	V = aA
aU:
	if ay <= 0 {
		u = V
		v = aA
		goto j
	}
	bF = Fn26138(m, e, l2)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cu {
		aB = V
		aC = bF
		goto k
	}
	u = V
	v = bF
	goto j
aV:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	G = l1
	H = 0
	goto c
D:
	aU = l0 + 4
	A = 0
	aa = f
	ab = n
aW:
	ac = 0
	if A < ac {
		K = ac
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if bW <= A {
		K = ac
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+A<<2)))
	K = bY
r:
	if K == 0 {
		goto aV
	}
	bZ = Fn26720(m, aa, K)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	aV = A + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aV < b1 {
		A = aV
		aa = aa - -64
		ab = ab + 4
		goto aW
	}
	goto E
S:
	L = b2
	goto T
U:
	ae = c + 6
	goto V
W:
	N = b4
	goto X
Y:
	af = ad
	goto Z
aa:
	a3 = L
	goto ab
ac:
	ah = a3
	goto ad
af:
	P = O
	goto o
ag:
	ai = (P - ae) >> 1
	goto ah
ai:
	a9 = b7
	goto aj
al:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bs = (b8 ^ -1) & 1
	goto aK
am:
	ak = s - 10
	goto an
ao:
	S = ca
	goto ap
aq:
	al = o
	goto ar
as:
	T = cb
	goto at
au:
	an = bb
	goto av
aw:
	bg = o
	goto ax
ay:
	t = bg
	goto az
aA:
	br = base.I32_extend8_s(base.B2i32(t != 0))
	goto aJ
aB:
	cd = Fn26959(m, ao+bi)
	a = m.M
	D = cd
	goto aC
aD:
	aq = t
	goto aE
aF:
	bj = c + 6
	goto aG
aI:
	bo = 2
	bp = 1
	bq = bl - bp
	if bp < bq {
		ar = ar + bo
		bl = bq
		as = as + bo
		goto aH
	}
	E = ap
	goto b
aL:
	*(*int32)(unsafe.Add(a, uint32(R))) = 3
	F = C
	goto e
aM:
	bu = Q
	goto aN
aO:
	by = ch
	goto aP
aR:
	cn = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bB = int32(*(*int16)(unsafe.Add(a, uint32(p+4))))
	if bB < 0 {
		goto aX
	}
	bC = bB >> 5
aY:
	Fn26757(m, p, bC)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn26137(m, h, p, 2, l2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ay = aw
	az = ax + 1
	goto aS
aX:
	bC = cn
	goto aY
aT:
	bE = Fn26138(m, h, l2)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cs {
		W = bE
		goto d
	}
	V = bE
	goto aU
G:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = 23951140
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = w
	goto l
H:
	cM = Fn23438(m, v)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn24939(m, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto I
J:
	cP = Fn23438(m, u)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn24939(m, cP)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto K
L:
	aE = bI<<6 + f + -64
aZ:
	c0 = Fn26714(m, aE)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 != f {
		aE = aE + -64
		goto aZ
	}
	goto M
N:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	m.T0[c7].(func(*base.Module, int32))(m, h)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto O
P:
	c9 = *(*int32)(unsafe.Add(a, uint32(I)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	m.T0[da].(func(*base.Module, int32))(m, I)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn27393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var b7, ch, b, x, b8, y, q, r, s, t, u, z, A, ci, cj, ck int32
	var cl, B, C, D, cm, E, F, c, cn, G, H, co, I, J, cp, K int32
	var L, N, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, O, P, Q, cG, R, S, d, cH, T, U, cI, V, W, cJ int32
	var X, Y, Z, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, aa, ab, ac, c0, ad, ae, e, c1, af, ag, c2, ah, ai int32
	var c3, aj, ak, al, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, am, an, ao, dk, ap, aq, f, dl, ar, as, dm, at int32
	var au, dn, av, aw, ax, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, ay, az, aA, dE, aB, aC, g, dF, aD, aE, dG int32
	var aF, aG, dH, aH, aI, aJ, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, aK, aL, aM, dY, aN, aO, h, dZ, aP, aQ int32
	var d0, aR, aS, d1, aT, aU, aV, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, b9, ca, v, cb, em int32
	var en, eo, ep, aW, aX, aY, eq, aZ, a0, i, er, a1, a2, es, a3, a4 int32
	var et, a5, a6, a7, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, a8, a9, ba, eK, bb, bc, j, eL, bd, be, eM, bf int32
	var bg, eN, bh, bi, bj, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, bk, bl, bm, e4, bn, bo, k, e5, bp, bq, e6 int32
	var br, bs, e7, bt, bu, bv, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, bw, bx, by, fo, bz, bA, l, fp, bB, bC int32
	var fq, bD, bE, fr, bF, bG, bH, fs, ft, fu, fv, fw, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, fG, fH, bI, bJ, bK, fI, bL, bM, n, fJ, bN int32
	var bO, fK, bP, bQ, fL, bR, bS, bT, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, bU, bV, f2, bW, bX, o, f3, bY int32
	var bZ, f4, b0, b1, f5, b2, b3, b4, f6, f7, f8, f9, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, cc, w, cd, b5 int32
	var p, ce, b6, gr int32
	var gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int64
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int64
	var gY, gZ, g0, g1, cf, cg, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb int64
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int64
	var hs, ht, hu, hv, hw, hx int64
	b7 = 0
	ch = m.G0
	b = ch - 528
	m.G0 = b
	Fn27394(m, l8, l7, b+400)
	a = m.M
	if 32 <= uint32(l6) {
		x = b7
		for {
			Fn27395(m, l5+x, b+400)
			a = m.M
			b8 = x + 32
			if uint32(x - -64) <= uint32(l6) {
				x = b8
				continue
			}
			break
			break
		}
		y = b8
	} else {
		y = b7
	}
	if uint32(y|16) <= uint32(l6) {
		q = b + 416
		r = b + 432
		s = b + 448
		t = b + 464
		u = b + 480
		z = y
		for {
			A = l5 + z
			ci = *(*int32)(unsafe.Add(a, uint32(A)))
			cj = *(*int32)(unsafe.Add(a, uint32(A+4)))
			ck = *(*int32)(unsafe.Add(a, uint32(A+8)))
			cl = *(*int32)(unsafe.Add(a, uint32(A+12)))
			gs = *(*int64)(unsafe.Add(a, uint32(u)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+520)) = gs
			gt = *(*int64)(unsafe.Add(a, uint32(u)))
			*(*int64)(unsafe.Add(a, uint32(b)+512)) = gt
			gu = *(*int64)(unsafe.Add(a, uint32(t)))
			*(*int64)(unsafe.Add(a, uint32(b)+368)) = gu
			gv = *(*int64)(unsafe.Add(a, uint32(t)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+376)) = gv
			gw = *(*int64)(unsafe.Add(a, uint32(u)))
			*(*int64)(unsafe.Add(a, uint32(b)+352)) = gw
			gx = *(*int64)(unsafe.Add(a, uint32(u)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+360)) = gx
			B = b + 496
			C = b + 368
			D = b + 352
			cm = *(*int32)(unsafe.Add(a, uint32(D)))
			E = *(*int32)(unsafe.Add(a, uint32(C)+12))
			F = 22
			c = 1020
			cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(F)%32))&c)+uint32(_consts[275])))
			G = *(*int32)(unsafe.Add(a, uint32(C)+8))
			H = 14
			co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(H)%32))&c)+uint32(_consts[276])))
			I = *(*int32)(unsafe.Add(a, uint32(C)+4))
			J = 6
			cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(J)%32))&c)+uint32(_consts[277])))
			K = *(*int32)(unsafe.Add(a, uint32(C)))
			L = 255
			N = 2
			cq = *(*int32)(unsafe.Add(a, uint32(K&L<<(uint(N)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(B))) = cm ^ (cn ^ (co ^ (cp ^ cq)))
			cr = *(*int32)(unsafe.Add(a, uint32(D)+4))
			cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(F)%32))&c)+uint32(_consts[275])))
			ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(H)%32))&c)+uint32(_consts[276])))
			cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(J)%32))&c)+uint32(_consts[277])))
			cv = *(*int32)(unsafe.Add(a, uint32(I&L<<(uint(N)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(B)+4)) = cr ^ (cs ^ (ct ^ (cu ^ cv)))
			cw = *(*int32)(unsafe.Add(a, uint32(D)+8))
			cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(F)%32))&c)+uint32(_consts[275])))
			cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(H)%32))&c)+uint32(_consts[276])))
			cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(J)%32))&c)+uint32(_consts[277])))
			cA = *(*int32)(unsafe.Add(a, uint32(G&L<<(uint(N)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(B)+8)) = cw ^ (cx ^ (cy ^ (cz ^ cA)))
			cB = *(*int32)(unsafe.Add(a, uint32(D)+12))
			cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(F)%32))&c)+uint32(_consts[275])))
			cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(H)%32))&c)+uint32(_consts[276])))
			cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(J)%32))&c)+uint32(_consts[277])))
			cF = *(*int32)(unsafe.Add(a, uint32(E&L<<(uint(N)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(B)+12)) = cB ^ (cC ^ (cD ^ (cE ^ cF)))
			gy = *(*int64)(unsafe.Add(a, uint32(b)+504))
			*(*int64)(unsafe.Add(a, uint32(u)+8)) = gy
			gz = *(*int64)(unsafe.Add(a, uint32(b)+496))
			*(*int64)(unsafe.Add(a, uint32(u))) = gz
			gA = *(*int64)(unsafe.Add(a, uint32(s)))
			*(*int64)(unsafe.Add(a, uint32(b)+336)) = gA
			gB = *(*int64)(unsafe.Add(a, uint32(s)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+344)) = gB
			gC = *(*int64)(unsafe.Add(a, uint32(t)))
			*(*int64)(unsafe.Add(a, uint32(b)+320)) = gC
			gD = *(*int64)(unsafe.Add(a, uint32(t)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+328)) = gD
			O = b + 496
			P = b + 336
			Q = b + 320
			cG = *(*int32)(unsafe.Add(a, uint32(Q)))
			R = *(*int32)(unsafe.Add(a, uint32(P)+12))
			S = 22
			d = 1020
			cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(S)%32))&d)+uint32(_consts[275])))
			T = *(*int32)(unsafe.Add(a, uint32(P)+8))
			U = 14
			cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(U)%32))&d)+uint32(_consts[276])))
			V = *(*int32)(unsafe.Add(a, uint32(P)+4))
			W = 6
			cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(W)%32))&d)+uint32(_consts[277])))
			X = *(*int32)(unsafe.Add(a, uint32(P)))
			Y = 255
			Z = 2
			cK = *(*int32)(unsafe.Add(a, uint32(X&Y<<(uint(Z)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(O))) = cG ^ (cH ^ (cI ^ (cJ ^ cK)))
			cL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
			cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(S)%32))&d)+uint32(_consts[275])))
			cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(U)%32))&d)+uint32(_consts[276])))
			cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(W)%32))&d)+uint32(_consts[277])))
			cP = *(*int32)(unsafe.Add(a, uint32(V&Y<<(uint(Z)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(O)+4)) = cL ^ (cM ^ (cN ^ (cO ^ cP)))
			cQ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
			cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(S)%32))&d)+uint32(_consts[275])))
			cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(U)%32))&d)+uint32(_consts[276])))
			cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(W)%32))&d)+uint32(_consts[277])))
			cU = *(*int32)(unsafe.Add(a, uint32(T&Y<<(uint(Z)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(O)+8)) = cQ ^ (cR ^ (cS ^ (cT ^ cU)))
			cV = *(*int32)(unsafe.Add(a, uint32(Q)+12))
			cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(S)%32))&d)+uint32(_consts[275])))
			cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(U)%32))&d)+uint32(_consts[276])))
			cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(W)%32))&d)+uint32(_consts[277])))
			cZ = *(*int32)(unsafe.Add(a, uint32(R&Y<<(uint(Z)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(O)+12)) = cV ^ (cW ^ (cX ^ (cY ^ cZ)))
			gE = *(*int64)(unsafe.Add(a, uint32(b)+504))
			*(*int64)(unsafe.Add(a, uint32(t)+8)) = gE
			gF = *(*int64)(unsafe.Add(a, uint32(b)+496))
			*(*int64)(unsafe.Add(a, uint32(t))) = gF
			gG = *(*int64)(unsafe.Add(a, uint32(r)))
			*(*int64)(unsafe.Add(a, uint32(b)+304)) = gG
			gH = *(*int64)(unsafe.Add(a, uint32(r)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+312)) = gH
			gI = *(*int64)(unsafe.Add(a, uint32(s)))
			*(*int64)(unsafe.Add(a, uint32(b)+288)) = gI
			gJ = *(*int64)(unsafe.Add(a, uint32(s)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+296)) = gJ
			aa = b + 496
			ab = b + 304
			ac = b + 288
			c0 = *(*int32)(unsafe.Add(a, uint32(ac)))
			ad = *(*int32)(unsafe.Add(a, uint32(ab)+12))
			ae = 22
			e = 1020
			c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ae)%32))&e)+uint32(_consts[275])))
			af = *(*int32)(unsafe.Add(a, uint32(ab)+8))
			ag = 14
			c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ag)%32))&e)+uint32(_consts[276])))
			ah = *(*int32)(unsafe.Add(a, uint32(ab)+4))
			ai = 6
			c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ai)%32))&e)+uint32(_consts[277])))
			aj = *(*int32)(unsafe.Add(a, uint32(ab)))
			ak = 255
			al = 2
			c4 = *(*int32)(unsafe.Add(a, uint32(aj&ak<<(uint(al)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(aa))) = c0 ^ (c1 ^ (c2 ^ (c3 ^ c4)))
			c5 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
			c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(ae)%32))&e)+uint32(_consts[275])))
			c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ag)%32))&e)+uint32(_consts[276])))
			c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ai)%32))&e)+uint32(_consts[277])))
			c9 = *(*int32)(unsafe.Add(a, uint32(ah&ak<<(uint(al)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c5 ^ (c6 ^ (c7 ^ (c8 ^ c9)))
			da = *(*int32)(unsafe.Add(a, uint32(ac)+8))
			db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ae)%32))&e)+uint32(_consts[275])))
			dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(ag)%32))&e)+uint32(_consts[276])))
			dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ai)%32))&e)+uint32(_consts[277])))
			de = *(*int32)(unsafe.Add(a, uint32(af&ak<<(uint(al)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(aa)+8)) = da ^ (db ^ (dc ^ (dd ^ de)))
			df = *(*int32)(unsafe.Add(a, uint32(ac)+12))
			dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ae)%32))&e)+uint32(_consts[275])))
			dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ag)%32))&e)+uint32(_consts[276])))
			di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(ai)%32))&e)+uint32(_consts[277])))
			dj = *(*int32)(unsafe.Add(a, uint32(ad&ak<<(uint(al)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(aa)+12)) = df ^ (dg ^ (dh ^ (di ^ dj)))
			gK = *(*int64)(unsafe.Add(a, uint32(b)+504))
			*(*int64)(unsafe.Add(a, uint32(s)+8)) = gK
			gL = *(*int64)(unsafe.Add(a, uint32(b)+496))
			*(*int64)(unsafe.Add(a, uint32(s))) = gL
			gM = *(*int64)(unsafe.Add(a, uint32(q)))
			*(*int64)(unsafe.Add(a, uint32(b)+272)) = gM
			gN = *(*int64)(unsafe.Add(a, uint32(q)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+280)) = gN
			gO = *(*int64)(unsafe.Add(a, uint32(r)))
			*(*int64)(unsafe.Add(a, uint32(b)+256)) = gO
			gP = *(*int64)(unsafe.Add(a, uint32(r)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+264)) = gP
			am = b + 496
			an = b + 272
			ao = b + 256
			dk = *(*int32)(unsafe.Add(a, uint32(ao)))
			ap = *(*int32)(unsafe.Add(a, uint32(an)+12))
			aq = 22
			f = 1020
			dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(aq)%32))&f)+uint32(_consts[275])))
			ar = *(*int32)(unsafe.Add(a, uint32(an)+8))
			as = 14
			dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(as)%32))&f)+uint32(_consts[276])))
			at = *(*int32)(unsafe.Add(a, uint32(an)+4))
			au = 6
			dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(au)%32))&f)+uint32(_consts[277])))
			av = *(*int32)(unsafe.Add(a, uint32(an)))
			aw = 255
			ax = 2
			do = *(*int32)(unsafe.Add(a, uint32(av&aw<<(uint(ax)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(am))) = dk ^ (dl ^ (dm ^ (dn ^ do)))
			dp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
			dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(aq)%32))&f)+uint32(_consts[275])))
			dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(as)%32))&f)+uint32(_consts[276])))
			ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(au)%32))&f)+uint32(_consts[277])))
			dt = *(*int32)(unsafe.Add(a, uint32(at&aw<<(uint(ax)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(am)+4)) = dp ^ (dq ^ (dr ^ (ds ^ dt)))
			du = *(*int32)(unsafe.Add(a, uint32(ao)+8))
			dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(aq)%32))&f)+uint32(_consts[275])))
			dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(as)%32))&f)+uint32(_consts[276])))
			dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(au)%32))&f)+uint32(_consts[277])))
			dy = *(*int32)(unsafe.Add(a, uint32(ar&aw<<(uint(ax)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(am)+8)) = du ^ (dv ^ (dw ^ (dx ^ dy)))
			dz = *(*int32)(unsafe.Add(a, uint32(ao)+12))
			dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(aq)%32))&f)+uint32(_consts[275])))
			dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(as)%32))&f)+uint32(_consts[276])))
			dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(au)%32))&f)+uint32(_consts[277])))
			dD = *(*int32)(unsafe.Add(a, uint32(ap&aw<<(uint(ax)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(am)+12)) = dz ^ (dA ^ (dB ^ (dC ^ dD)))
			gQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
			*(*int64)(unsafe.Add(a, uint32(r))) = gQ
			gR = *(*int64)(unsafe.Add(a, uint32(b)+504))
			*(*int64)(unsafe.Add(a, uint32(r)+8)) = gR
			gS = *(*int64)(unsafe.Add(a, uint32(b)+400))
			*(*int64)(unsafe.Add(a, uint32(b)+240)) = gS
			gT = *(*int64)(unsafe.Add(a, uint32(b)+408))
			*(*int64)(unsafe.Add(a, uint32(b)+248)) = gT
			gU = *(*int64)(unsafe.Add(a, uint32(q)))
			*(*int64)(unsafe.Add(a, uint32(b)+224)) = gU
			gV = *(*int64)(unsafe.Add(a, uint32(q)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+232)) = gV
			ay = b + 496
			az = b + 240
			aA = b + 224
			dE = *(*int32)(unsafe.Add(a, uint32(aA)))
			aB = *(*int32)(unsafe.Add(a, uint32(az)+12))
			aC = 22
			g = 1020
			dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aC)%32))&g)+uint32(_consts[275])))
			aD = *(*int32)(unsafe.Add(a, uint32(az)+8))
			aE = 14
			dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aE)%32))&g)+uint32(_consts[276])))
			aF = *(*int32)(unsafe.Add(a, uint32(az)+4))
			aG = 6
			dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aG)%32))&g)+uint32(_consts[277])))
			aH = *(*int32)(unsafe.Add(a, uint32(az)))
			aI = 255
			aJ = 2
			dI = *(*int32)(unsafe.Add(a, uint32(aH&aI<<(uint(aJ)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(ay))) = dE ^ (dF ^ (dG ^ (dH ^ dI)))
			dJ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
			dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(aC)%32))&g)+uint32(_consts[275])))
			dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aE)%32))&g)+uint32(_consts[276])))
			dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aG)%32))&g)+uint32(_consts[277])))
			dN = *(*int32)(unsafe.Add(a, uint32(aF&aI<<(uint(aJ)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(ay)+4)) = dJ ^ (dK ^ (dL ^ (dM ^ dN)))
			dO = *(*int32)(unsafe.Add(a, uint32(aA)+8))
			dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aC)%32))&g)+uint32(_consts[275])))
			dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(aE)%32))&g)+uint32(_consts[276])))
			dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aG)%32))&g)+uint32(_consts[277])))
			dS = *(*int32)(unsafe.Add(a, uint32(aD&aI<<(uint(aJ)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(ay)+8)) = dO ^ (dP ^ (dQ ^ (dR ^ dS)))
			dT = *(*int32)(unsafe.Add(a, uint32(aA)+12))
			dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aC)%32))&g)+uint32(_consts[275])))
			dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aE)%32))&g)+uint32(_consts[276])))
			dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(aG)%32))&g)+uint32(_consts[277])))
			dX = *(*int32)(unsafe.Add(a, uint32(aB&aI<<(uint(aJ)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(ay)+12)) = dT ^ (dU ^ (dV ^ (dW ^ dX)))
			gW = *(*int64)(unsafe.Add(a, uint32(b)+504))
			*(*int64)(unsafe.Add(a, uint32(q)+8)) = gW
			gX = *(*int64)(unsafe.Add(a, uint32(b)+496))
			*(*int64)(unsafe.Add(a, uint32(q))) = gX
			gY = *(*int64)(unsafe.Add(a, uint32(b)+512))
			*(*int64)(unsafe.Add(a, uint32(b)+208)) = gY
			gZ = *(*int64)(unsafe.Add(a, uint32(b)+520))
			*(*int64)(unsafe.Add(a, uint32(b)+216)) = gZ
			g0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
			*(*int64)(unsafe.Add(a, uint32(b)+192)) = g0
			g1 = *(*int64)(unsafe.Add(a, uint32(b)+408))
			*(*int64)(unsafe.Add(a, uint32(b)+200)) = g1
			aK = b + 496
			aL = b + 208
			aM = b + 192
			dY = *(*int32)(unsafe.Add(a, uint32(aM)))
			aN = *(*int32)(unsafe.Add(a, uint32(aL)+12))
			aO = 22
			h = 1020
			dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aO)%32))&h)+uint32(_consts[275])))
			aP = *(*int32)(unsafe.Add(a, uint32(aL)+8))
			aQ = 14
			d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aQ)%32))&h)+uint32(_consts[276])))
			aR = *(*int32)(unsafe.Add(a, uint32(aL)+4))
			aS = 6
			d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aS)%32))&h)+uint32(_consts[277])))
			aT = *(*int32)(unsafe.Add(a, uint32(aL)))
			aU = 255
			aV = 2
			d2 = *(*int32)(unsafe.Add(a, uint32(aT&aU<<(uint(aV)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(aK))) = dY ^ (dZ ^ (d0 ^ (d1 ^ d2)))
			d3 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
			d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aO)%32))&h)+uint32(_consts[275])))
			d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aQ)%32))&h)+uint32(_consts[276])))
			d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aS)%32))&h)+uint32(_consts[277])))
			d7 = *(*int32)(unsafe.Add(a, uint32(aR&aU<<(uint(aV)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(aK)+4)) = d3 ^ (d4 ^ (d5 ^ (d6 ^ d7)))
			d8 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
			d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aO)%32))&h)+uint32(_consts[275])))
			ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aQ)%32))&h)+uint32(_consts[276])))
			eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aS)%32))&h)+uint32(_consts[277])))
			ec = *(*int32)(unsafe.Add(a, uint32(aP&aU<<(uint(aV)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(aK)+8)) = d8 ^ (d9 ^ (ea ^ (eb ^ ec)))
			ed = *(*int32)(unsafe.Add(a, uint32(aM)+12))
			ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aO)%32))&h)+uint32(_consts[275])))
			ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aQ)%32))&h)+uint32(_consts[276])))
			eg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aS)%32))&h)+uint32(_consts[277])))
			eh = *(*int32)(unsafe.Add(a, uint32(aN&aU<<(uint(aV)%32))+uint32(_consts[278])))
			*(*int32)(unsafe.Add(a, uint32(aK)+12)) = ed ^ (ee ^ (ef ^ (eg ^ eh)))
			ei = *(*int32)(unsafe.Add(a, uint32(b)+508))
			*(*int32)(unsafe.Add(a, uint32(b)+412)) = cl ^ ei
			ej = *(*int32)(unsafe.Add(a, uint32(b)+504))
			*(*int32)(unsafe.Add(a, uint32(b)+408)) = ck ^ ej
			ek = *(*int32)(unsafe.Add(a, uint32(b)+500))
			*(*int32)(unsafe.Add(a, uint32(b)+404)) = cj ^ ek
			el = *(*int32)(unsafe.Add(a, uint32(b)+496))
			*(*int32)(unsafe.Add(a, uint32(b)+400)) = ci ^ el
			b9 = z + 16
			if uint32(z+32) <= uint32(l6) {
				z = b9
				continue
			}
			break
			break
		}
		ca = b9
	} else {
		ca = y
	}
	v = l6 & 15
	if v != 0 {
		cb = 16 - v
		if cb != 0 {
			base.MemoryFill(m, b+384|v, int32(0), cb)
		} else {
		}
		if v != 0 {
			base.MemoryCopy(m, b+384, l5+ca, v)
		} else {
		}
		em = *(*int32)(unsafe.Add(a, uint32(b)+384))
		en = *(*int32)(unsafe.Add(a, uint32(b)+388))
		eo = *(*int32)(unsafe.Add(a, uint32(b)+392))
		ep = *(*int32)(unsafe.Add(a, uint32(b)+396))
		cf = *(*int64)(unsafe.Add(a, uint32(b)+488))
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(b)+480))
		*(*int64)(unsafe.Add(a, uint32(b)+512)) = cg
		g2 = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = g2
		g3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = g3
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = cg
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = cf
		aW = b + 496
		aX = b + 176
		aY = b + 160
		eq = *(*int32)(unsafe.Add(a, uint32(aY)))
		aZ = *(*int32)(unsafe.Add(a, uint32(aX)+12))
		a0 = 22
		i = 1020
		er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a0)%32))&i)+uint32(_consts[275])))
		a1 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
		a2 = 14
		es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a2)%32))&i)+uint32(_consts[276])))
		a3 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
		a4 = 6
		et = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a4)%32))&i)+uint32(_consts[277])))
		a5 = *(*int32)(unsafe.Add(a, uint32(aX)))
		a6 = 255
		a7 = 2
		eu = *(*int32)(unsafe.Add(a, uint32(a5&a6<<(uint(a7)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(aW))) = eq ^ (er ^ (es ^ (et ^ eu)))
		ev = *(*int32)(unsafe.Add(a, uint32(aY)+4))
		ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a0)%32))&i)+uint32(_consts[275])))
		ex = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a2)%32))&i)+uint32(_consts[276])))
		ey = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a4)%32))&i)+uint32(_consts[277])))
		ez = *(*int32)(unsafe.Add(a, uint32(a3&a6<<(uint(a7)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ev ^ (ew ^ (ex ^ (ey ^ ez)))
		eA = *(*int32)(unsafe.Add(a, uint32(aY)+8))
		eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a0)%32))&i)+uint32(_consts[275])))
		eC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a2)%32))&i)+uint32(_consts[276])))
		eD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a4)%32))&i)+uint32(_consts[277])))
		eE = *(*int32)(unsafe.Add(a, uint32(a1&a6<<(uint(a7)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(aW)+8)) = eA ^ (eB ^ (eC ^ (eD ^ eE)))
		eF = *(*int32)(unsafe.Add(a, uint32(aY)+12))
		eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a0)%32))&i)+uint32(_consts[275])))
		eH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a2)%32))&i)+uint32(_consts[276])))
		eI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a4)%32))&i)+uint32(_consts[277])))
		eJ = *(*int32)(unsafe.Add(a, uint32(aZ&a6<<(uint(a7)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(aW)+12)) = eF ^ (eG ^ (eH ^ (eI ^ eJ)))
		g4 = *(*int64)(unsafe.Add(a, uint32(b)+504))
		*(*int64)(unsafe.Add(a, uint32(b)+488)) = g4
		g5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
		*(*int64)(unsafe.Add(a, uint32(b)+480)) = g5
		g6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = g6
		g7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = g7
		g8 = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = g8
		g9 = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = g9
		a8 = b + 496
		a9 = b + 144
		ba = b + 128
		eK = *(*int32)(unsafe.Add(a, uint32(ba)))
		bb = *(*int32)(unsafe.Add(a, uint32(a9)+12))
		bc = 22
		j = 1020
		eL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(bc)%32))&j)+uint32(_consts[275])))
		bd = *(*int32)(unsafe.Add(a, uint32(a9)+8))
		be = 14
		eM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(be)%32))&j)+uint32(_consts[276])))
		bf = *(*int32)(unsafe.Add(a, uint32(a9)+4))
		bg = 6
		eN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(bg)%32))&j)+uint32(_consts[277])))
		bh = *(*int32)(unsafe.Add(a, uint32(a9)))
		bi = 255
		bj = 2
		eO = *(*int32)(unsafe.Add(a, uint32(bh&bi<<(uint(bj)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(a8))) = eK ^ (eL ^ (eM ^ (eN ^ eO)))
		eP = *(*int32)(unsafe.Add(a, uint32(ba)+4))
		eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(bc)%32))&j)+uint32(_consts[275])))
		eR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(be)%32))&j)+uint32(_consts[276])))
		eS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(bg)%32))&j)+uint32(_consts[277])))
		eT = *(*int32)(unsafe.Add(a, uint32(bf&bi<<(uint(bj)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(a8)+4)) = eP ^ (eQ ^ (eR ^ (eS ^ eT)))
		eU = *(*int32)(unsafe.Add(a, uint32(ba)+8))
		eV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(bc)%32))&j)+uint32(_consts[275])))
		eW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(be)%32))&j)+uint32(_consts[276])))
		eX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(bg)%32))&j)+uint32(_consts[277])))
		eY = *(*int32)(unsafe.Add(a, uint32(bd&bi<<(uint(bj)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(a8)+8)) = eU ^ (eV ^ (eW ^ (eX ^ eY)))
		eZ = *(*int32)(unsafe.Add(a, uint32(ba)+12))
		e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(bc)%32))&j)+uint32(_consts[275])))
		e1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(be)%32))&j)+uint32(_consts[276])))
		e2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(bg)%32))&j)+uint32(_consts[277])))
		e3 = *(*int32)(unsafe.Add(a, uint32(bb&bi<<(uint(bj)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(a8)+12)) = eZ ^ (e0 ^ (e1 ^ (e2 ^ e3)))
		ha = *(*int64)(unsafe.Add(a, uint32(b)+504))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = ha
		hb = *(*int64)(unsafe.Add(a, uint32(b)+496))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = hb
		hc = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = hc
		hd = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = hd
		he = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = he
		hf = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = hf
		bk = b + 496
		bl = b + 112
		bm = b + 96
		e4 = *(*int32)(unsafe.Add(a, uint32(bm)))
		bn = *(*int32)(unsafe.Add(a, uint32(bl)+12))
		bo = 22
		k = 1020
		e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(bo)%32))&k)+uint32(_consts[275])))
		bp = *(*int32)(unsafe.Add(a, uint32(bl)+8))
		bq = 14
		e6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(bq)%32))&k)+uint32(_consts[276])))
		br = *(*int32)(unsafe.Add(a, uint32(bl)+4))
		bs = 6
		e7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(bs)%32))&k)+uint32(_consts[277])))
		bt = *(*int32)(unsafe.Add(a, uint32(bl)))
		bu = 255
		bv = 2
		e8 = *(*int32)(unsafe.Add(a, uint32(bt&bu<<(uint(bv)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(bk))) = e4 ^ (e5 ^ (e6 ^ (e7 ^ e8)))
		e9 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
		fa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(bo)%32))&k)+uint32(_consts[275])))
		fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(bq)%32))&k)+uint32(_consts[276])))
		fc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(bs)%32))&k)+uint32(_consts[277])))
		fd = *(*int32)(unsafe.Add(a, uint32(br&bu<<(uint(bv)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(bk)+4)) = e9 ^ (fa ^ (fb ^ (fc ^ fd)))
		fe = *(*int32)(unsafe.Add(a, uint32(bm)+8))
		ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(bo)%32))&k)+uint32(_consts[275])))
		fg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(bq)%32))&k)+uint32(_consts[276])))
		fh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(bs)%32))&k)+uint32(_consts[277])))
		fi = *(*int32)(unsafe.Add(a, uint32(bp&bu<<(uint(bv)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(bk)+8)) = fe ^ (ff ^ (fg ^ (fh ^ fi)))
		fj = *(*int32)(unsafe.Add(a, uint32(bm)+12))
		fk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(bo)%32))&k)+uint32(_consts[275])))
		fl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(bq)%32))&k)+uint32(_consts[276])))
		fm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(bs)%32))&k)+uint32(_consts[277])))
		fn = *(*int32)(unsafe.Add(a, uint32(bn&bu<<(uint(bv)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(bk)+12)) = fj ^ (fk ^ (fl ^ (fm ^ fn)))
		hg = *(*int64)(unsafe.Add(a, uint32(b)+504))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = hg
		hh = *(*int64)(unsafe.Add(a, uint32(b)+496))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = hh
		hi = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = hi
		hj = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = hj
		hk = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = hk
		hl = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = hl
		bw = b + 496
		bx = b + 80
		by = b - -64
		fo = *(*int32)(unsafe.Add(a, uint32(by)))
		bz = *(*int32)(unsafe.Add(a, uint32(bx)+12))
		bA = 22
		l = 1020
		fp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(bA)%32))&l)+uint32(_consts[275])))
		bB = *(*int32)(unsafe.Add(a, uint32(bx)+8))
		bC = 14
		fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(bC)%32))&l)+uint32(_consts[276])))
		bD = *(*int32)(unsafe.Add(a, uint32(bx)+4))
		bE = 6
		fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(bE)%32))&l)+uint32(_consts[277])))
		bF = *(*int32)(unsafe.Add(a, uint32(bx)))
		bG = 255
		bH = 2
		fs = *(*int32)(unsafe.Add(a, uint32(bF&bG<<(uint(bH)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(bw))) = fo ^ (fp ^ (fq ^ (fr ^ fs)))
		ft = *(*int32)(unsafe.Add(a, uint32(by)+4))
		fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(bA)%32))&l)+uint32(_consts[275])))
		fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(bC)%32))&l)+uint32(_consts[276])))
		fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(bE)%32))&l)+uint32(_consts[277])))
		fx = *(*int32)(unsafe.Add(a, uint32(bD&bG<<(uint(bH)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(bw)+4)) = ft ^ (fu ^ (fv ^ (fw ^ fx)))
		fy = *(*int32)(unsafe.Add(a, uint32(by)+8))
		fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(bA)%32))&l)+uint32(_consts[275])))
		fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(bC)%32))&l)+uint32(_consts[276])))
		fB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(bE)%32))&l)+uint32(_consts[277])))
		fC = *(*int32)(unsafe.Add(a, uint32(bB&bG<<(uint(bH)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(bw)+8)) = fy ^ (fz ^ (fA ^ (fB ^ fC)))
		fD = *(*int32)(unsafe.Add(a, uint32(by)+12))
		fE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(bA)%32))&l)+uint32(_consts[275])))
		fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(bC)%32))&l)+uint32(_consts[276])))
		fG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(bE)%32))&l)+uint32(_consts[277])))
		fH = *(*int32)(unsafe.Add(a, uint32(bz&bG<<(uint(bH)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(bw)+12)) = fD ^ (fE ^ (fF ^ (fG ^ fH)))
		hm = *(*int64)(unsafe.Add(a, uint32(b)+504))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = hm
		hn = *(*int64)(unsafe.Add(a, uint32(b)+496))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = hn
		ho = *(*int64)(unsafe.Add(a, uint32(b)+400))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = ho
		hp = *(*int64)(unsafe.Add(a, uint32(b)+408))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = hp
		hq = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = hq
		hr = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = hr
		bI = b + 496
		bJ = b + 48
		bK = b + 32
		fI = *(*int32)(unsafe.Add(a, uint32(bK)))
		bL = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
		bM = 22
		n = 1020
		fJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(bM)%32))&n)+uint32(_consts[275])))
		bN = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
		bO = 14
		fK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(bO)%32))&n)+uint32(_consts[276])))
		bP = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
		bQ = 6
		fL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(bQ)%32))&n)+uint32(_consts[277])))
		bR = *(*int32)(unsafe.Add(a, uint32(bJ)))
		bS = 255
		bT = 2
		fM = *(*int32)(unsafe.Add(a, uint32(bR&bS<<(uint(bT)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(bI))) = fI ^ (fJ ^ (fK ^ (fL ^ fM)))
		fN = *(*int32)(unsafe.Add(a, uint32(bK)+4))
		fO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(bM)%32))&n)+uint32(_consts[275])))
		fP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(bO)%32))&n)+uint32(_consts[276])))
		fQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(bQ)%32))&n)+uint32(_consts[277])))
		fR = *(*int32)(unsafe.Add(a, uint32(bP&bS<<(uint(bT)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(bI)+4)) = fN ^ (fO ^ (fP ^ (fQ ^ fR)))
		fS = *(*int32)(unsafe.Add(a, uint32(bK)+8))
		fT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(bM)%32))&n)+uint32(_consts[275])))
		fU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(bO)%32))&n)+uint32(_consts[276])))
		fV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(bQ)%32))&n)+uint32(_consts[277])))
		fW = *(*int32)(unsafe.Add(a, uint32(bN&bS<<(uint(bT)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(bI)+8)) = fS ^ (fT ^ (fU ^ (fV ^ fW)))
		fX = *(*int32)(unsafe.Add(a, uint32(bK)+12))
		fY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(bM)%32))&n)+uint32(_consts[275])))
		fZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(bO)%32))&n)+uint32(_consts[276])))
		f0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(bQ)%32))&n)+uint32(_consts[277])))
		f1 = *(*int32)(unsafe.Add(a, uint32(bL&bS<<(uint(bT)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(bI)+12)) = fX ^ (fY ^ (fZ ^ (f0 ^ f1)))
		hs = *(*int64)(unsafe.Add(a, uint32(b)+504))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = hs
		ht = *(*int64)(unsafe.Add(a, uint32(b)+496))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = ht
		hu = *(*int64)(unsafe.Add(a, uint32(b)+512))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = hu
		hv = *(*int64)(unsafe.Add(a, uint32(b)+520))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = hv
		hw = *(*int64)(unsafe.Add(a, uint32(b)+400))
		*(*int64)(unsafe.Add(a, uint32(b))) = hw
		hx = *(*int64)(unsafe.Add(a, uint32(b)+408))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = hx
		bU = b + 496
		bV = b + 16
		f2 = *(*int32)(unsafe.Add(a, uint32(b)))
		bW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
		bX = 22
		o = 1020
		f3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(bX)%32))&o)+uint32(_consts[275])))
		bY = *(*int32)(unsafe.Add(a, uint32(bV)+8))
		bZ = 14
		f4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(bZ)%32))&o)+uint32(_consts[276])))
		b0 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
		b1 = 6
		f5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(b1)%32))&o)+uint32(_consts[277])))
		b2 = *(*int32)(unsafe.Add(a, uint32(bV)))
		b3 = 255
		b4 = 2
		f6 = *(*int32)(unsafe.Add(a, uint32(b2&b3<<(uint(b4)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(bU))) = f2 ^ (f3 ^ (f4 ^ (f5 ^ f6)))
		f7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(bX)%32))&o)+uint32(_consts[275])))
		f9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(bZ)%32))&o)+uint32(_consts[276])))
		ga = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(b1)%32))&o)+uint32(_consts[277])))
		gb = *(*int32)(unsafe.Add(a, uint32(b0&b3<<(uint(b4)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(bU)+4)) = f7 ^ (f8 ^ (f9 ^ (ga ^ gb)))
		gc = *(*int32)(unsafe.Add(a, uint32(b)+8))
		gd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(bX)%32))&o)+uint32(_consts[275])))
		ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(bZ)%32))&o)+uint32(_consts[276])))
		gf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(b1)%32))&o)+uint32(_consts[277])))
		gg = *(*int32)(unsafe.Add(a, uint32(bY&b3<<(uint(b4)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(bU)+8)) = gc ^ (gd ^ (ge ^ (gf ^ gg)))
		gh = *(*int32)(unsafe.Add(a, uint32(b)+12))
		gi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(bX)%32))&o)+uint32(_consts[275])))
		gj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(bZ)%32))&o)+uint32(_consts[276])))
		gk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(b1)%32))&o)+uint32(_consts[277])))
		gl = *(*int32)(unsafe.Add(a, uint32(bW&b3<<(uint(b4)%32))+uint32(_consts[278])))
		*(*int32)(unsafe.Add(a, uint32(bU)+12)) = gh ^ (gi ^ (gj ^ (gk ^ gl)))
		gm = *(*int32)(unsafe.Add(a, uint32(b)+508))
		*(*int32)(unsafe.Add(a, uint32(b)+412)) = ep ^ gm
		gn = *(*int32)(unsafe.Add(a, uint32(b)+504))
		*(*int32)(unsafe.Add(a, uint32(b)+408)) = eo ^ gn
		gp = *(*int32)(unsafe.Add(a, uint32(b)+500))
		*(*int32)(unsafe.Add(a, uint32(b)+404)) = en ^ gp
		gq = *(*int32)(unsafe.Add(a, uint32(b)+496))
		*(*int32)(unsafe.Add(a, uint32(b)+400)) = em ^ gq
	} else {
	}
	cc = 0
	if 16 <= uint32(l4) {
		w = cc
		for {
			Fn27396(m, l0+w, l3+w, b+400)
			a = m.M
			cd = w + 16
			if uint32(w+32) <= uint32(l4) {
				w = cd
				continue
			}
			break
			break
		}
		b5 = cd
	} else {
		b5 = cc
	}
	p = l4 & 15
	if p == 0 {
	} else {
		ce = 16 - p
		if ce != 0 {
			base.MemoryFill(m, b+384|p, int32(0), ce)
		} else {
		}
		b6 = 0
		gr = base.B2i32(p == b6)
		if gr == b6 {
			base.MemoryCopy(m, b+384, l3+b5, p)
		} else {
		}
		Fn27396(m, b+512, b+384, b+400)
		a = m.M
		if p == b6 {
		} else {
			base.MemoryCopy(m, l0+b5, b+512, p)
		}
	}
	Fn27397(m, l1, l2, base.I64_extend_i32_u(l6), base.I64_extend_i32_u(l4), b+400)
	a = m.M
	m.G0 = b + 528
	return 0
}
func Fn27492(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, r, bs, s, t, bt, u, v, bu, w, x, bv, y, z, bw, A int32
	var B, bx, C, D, by, E, F, bz, G, H, bA, I, J, bB, K, L int32
	var bC, N, O, bD, P, Q, bE, R, S, bF, T, U, bG, V, W, bH int32
	var X, Y, bI, bJ, Z, aa, ab, bK, ac, ad, bL, ae, af, ag, ah, ai int32
	var aj, ak, al, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, e, b4, b5, f, g, h, i, j, k, l, n int32
	var c, o, p, am, q, b6, an, b7, ao, b8, ap, b9, aq, ca, ar, cb int32
	var as, cc, at, cd, au, ce, av, cf, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, b, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br int32
	d = 40
	r = l1 + d
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	s = 4
	t = l1 + s
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 44
	v = l1 + u
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	w = 8
	x = l1 + w
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 48
	z = l1 + y
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 12
	B = l1 + A
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 52
	D = l1 + C
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	E = 16
	F = l1 + E
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 56
	H = l1 + G
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 20
	J = l1 + I
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	K = 60
	L = l1 + K
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 24
	O = l1 + N
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	P = -64
	Q = l1 - P
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = 28
	S = l1 + R
	bF = *(*int32)(unsafe.Add(a, uint32(S)))
	T = 68
	U = l1 + T
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	V = 32
	W = l1 + V
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	X = 72
	Y = l1 + X
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = 36
	aa = l0 + Z
	ab = l1 + Z
	bK = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 76
	ad = l1 + ac
	bL = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bK + bL
	ae = l0 + V
	*(*int32)(unsafe.Add(a, uint32(ae))) = bH + bI
	af = l0 + R
	*(*int32)(unsafe.Add(a, uint32(af))) = bF + bG
	ag = l0 + N
	*(*int32)(unsafe.Add(a, uint32(ag))) = bD + bE
	ah = l0 + I
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB + bC
	ai = l0 + E
	*(*int32)(unsafe.Add(a, uint32(ai))) = bz + bA
	aj = l0 + A
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + bx
	ak = l0 + w
	*(*int32)(unsafe.Add(a, uint32(ak))) = bv + bw
	al = l0 + s
	*(*int32)(unsafe.Add(a, uint32(al))) = bt + bu
	*(*int32)(unsafe.Add(a, uint32(l0))) = bs + bJ
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = l0 + ac
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b4 - b5
	f = l0 + X
	*(*int32)(unsafe.Add(a, uint32(f))) = b2 - b1
	g = l0 + T
	*(*int32)(unsafe.Add(a, uint32(g))) = b0 - bZ
	h = l0 - P
	*(*int32)(unsafe.Add(a, uint32(h))) = bY - bX
	i = l0 + K
	*(*int32)(unsafe.Add(a, uint32(i))) = bW - bV
	j = l0 + G
	*(*int32)(unsafe.Add(a, uint32(j))) = bU - bT
	k = l0 + C
	*(*int32)(unsafe.Add(a, uint32(k))) = bS - bR
	l = l0 + y
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ - bP
	n = l0 + u
	*(*int32)(unsafe.Add(a, uint32(n))) = bO - bN
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c))) = bM - b3
	o = 80
	p = l0 + o
	Fn27483(m, p, l0, l2)
	a = m.M
	Fn27483(m, c, c, l2+d)
	a = m.M
	am = 120
	q = l0 + am
	Fn27483(m, q, l2+o, l1+am)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	an = 84
	b7 = *(*int32)(unsafe.Add(a, uint32(l1+an)))
	ao = 88
	b8 = *(*int32)(unsafe.Add(a, uint32(l1+ao)))
	ap = 92
	b9 = *(*int32)(unsafe.Add(a, uint32(l1+ap)))
	aq = 96
	ca = *(*int32)(unsafe.Add(a, uint32(l1+aq)))
	ar = 100
	cb = *(*int32)(unsafe.Add(a, uint32(l1+ar)))
	as = 104
	cc = *(*int32)(unsafe.Add(a, uint32(l1+as)))
	at = 108
	cd = *(*int32)(unsafe.Add(a, uint32(l1+at)))
	au = 112
	ce = *(*int32)(unsafe.Add(a, uint32(l1+au)))
	av = 116
	cf = *(*int32)(unsafe.Add(a, uint32(l1+av)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	az = l0 + an
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	aC = l0 + ao
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	aF = l0 + ap
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = l0 + aq
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = l0 + ar
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = l0 + as
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = l0 + at
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = l0 + au
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = l0 + av
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aW + aY
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + aV
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ + aS
	*(*int32)(unsafe.Add(a, uint32(h))) = aN + aP
	*(*int32)(unsafe.Add(a, uint32(i))) = aK + aM
	*(*int32)(unsafe.Add(a, uint32(j))) = aH + aJ
	*(*int32)(unsafe.Add(a, uint32(k))) = aE + aG
	*(*int32)(unsafe.Add(a, uint32(l))) = aB + aD
	*(*int32)(unsafe.Add(a, uint32(n))) = ay + aA
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + ax
	*(*int32)(unsafe.Add(a, uint32(aa))) = aY - aW
	*(*int32)(unsafe.Add(a, uint32(ae))) = aV - aT
	*(*int32)(unsafe.Add(a, uint32(af))) = aS - aQ
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP - aN
	*(*int32)(unsafe.Add(a, uint32(ah))) = aM - aK
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ - aH
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG - aE
	*(*int32)(unsafe.Add(a, uint32(ak))) = aD - aB
	*(*int32)(unsafe.Add(a, uint32(al))) = aA - ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax - aw
	aZ = l0 + 156
	b = 1
	a0 = cf << (uint(b) % 32)
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0 - a1
	a2 = l0 + 152
	a3 = ce << (uint(b) % 32)
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3 - a4
	a5 = l0 + 148
	a6 = cd << (uint(b) % 32)
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6 - a7
	a8 = l0 + 144
	a9 = cc << (uint(b) % 32)
	ba = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9 - ba
	bb = l0 + 140
	bc = cb << (uint(b) % 32)
	bd = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc - bd
	be = l0 + 136
	bf = ca << (uint(b) % 32)
	bg = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf - bg
	bh = l0 + 132
	bi = b9 << (uint(b) % 32)
	bj = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi - bj
	bk = l0 + 128
	bl = b8 << (uint(b) % 32)
	bm = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl - bm
	bn = l0 + 124
	bo = b7 << (uint(b) % 32)
	bp = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo - bp
	bq = b6 << (uint(b) % 32)
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bq - br
	*(*int32)(unsafe.Add(a, uint32(aU))) = a4 + a3
	*(*int32)(unsafe.Add(a, uint32(aR))) = a7 + a6
	*(*int32)(unsafe.Add(a, uint32(aO))) = ba + a9
	*(*int32)(unsafe.Add(a, uint32(aL))) = bd + bc
	*(*int32)(unsafe.Add(a, uint32(aI))) = bg + bf
	*(*int32)(unsafe.Add(a, uint32(aF))) = bj + bi
	*(*int32)(unsafe.Add(a, uint32(aC))) = bm + bl
	*(*int32)(unsafe.Add(a, uint32(az))) = bp + bo
	*(*int32)(unsafe.Add(a, uint32(p))) = bq + br
	*(*int32)(unsafe.Add(a, uint32(aX))) = a1 + a0
	return
}
