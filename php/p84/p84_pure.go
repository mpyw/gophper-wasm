//go:build !arm64 && !amd64

package p84

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p83"
	"unsafe"
)

func Fn988(m *base.Module, l0 int32) int32 {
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
	i = Fn9485(m, (bO-int32(uint32(bP^-1)>>30)&1)<<4+552)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	an = 504
	base.MemoryFill(m, i, int32(0), an)
	I = i + an
	Fn11593(m, I, h)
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
	b0 = Fn21332(m, x+8, d, 1, 0)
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
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 14617
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 14601
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 14600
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
	Fn22099(m, B, 131072)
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
	Fn21479(m, b)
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
	cs = Fn21858(m, b+844, cr)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+848))
	cv = Fn21858(m, b+848, cu)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+852))
	cy = Fn21858(m, b+852, cx)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+856))
	cB = Fn21858(m, b+856, cA)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+860))
	cE = Fn21858(m, b+860, cD)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+864))
	cH = Fn21858(m, b+864, cG)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH != 0 {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+868))
	cK = Fn21858(m, b+868, cJ)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK != 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+872))
	cN = Fn21858(m, b+872, cM)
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
	aZ = Fn21419(m)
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
	be = Fn21465(m)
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
	dF = Fn21466(m, dE, ae)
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
	ei = Fn9980(m, bG, 8834720, bG)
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
	Fn21905(m, y)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn21467(m, b+1048)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	Fn21492(m, b+1044)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	Fn21929(m, b)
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
	cn = Fn27955(m, R)
	a = m.M
	aW = Fn22113(m, R, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aW == 0 {
		T = 27
		goto g
	}
	cp = Fn21914(m, c, cm, aW)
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
	cS = Fn22112(m, U, base.I32_wrap_i64(bI))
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
	cZ = Fn21575(m, b, cX, cY)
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
	a1 = Fn21868(m, a0)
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
	Fn21463(m, z, df, 14618)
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
	Fn21463(m, A, dm, 14618)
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
	dv = Fn22046(m, b, Z)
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
	bp = Fn21491(m)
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
	dS = Fn21497(m, b, dR)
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
	dX = Fn27713(m, 0, bK, s+8)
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
	dP = Fn21495(m, dO, aj)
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
	dY = Fn27955(m, bB)
	a = m.M
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(al)+24)))
	bC = Fn21493(m, dU, bB, dY, dZ&1, bL)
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
	Fn993(m, i)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	Fn994(m, i, aO)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l0-32))))
	if ef == 0 {
		goto m
	}
	eg = Fn995(m, i, l0-40)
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
func Fn1700(m *base.Module, l0 int32) {
	a := m.M
	var z, aU, aV, N, aW, aX, n, q, O, l, P, Q, aY, R, aZ, a0 int32
	var S, T, a1, a2, a3, U, V, A, B, W, X, Y, a4, a5, a6, Z int32
	var aa, f, a7, k, a8, ab, a9, ba, C, ac, ad, ae, af, ag, bb, bc int32
	var bd, be, c, g, D, bf, d, bg, bh, o, ah, ai, aj, ak, al, am int32
	var an, bi, bj, bk, E, ao, ap, aq, ar, r, bl, as, s, i, at, bm int32
	var bn, bo, p, au, j, bp, av, aw, F, bq, br, bs, ax, ay, b, az int32
	var G, aA, bt, e, bu, H, aB, aC, aD, t, aE, I, aF, aG, aH, u int32
	var aI, v, aJ, aK, w, J, bv, x, aL, aM, y, K, bw, bx, h, aN int32
	var by, bz, bA, aO, bB, aP, bC, L, aQ, aR, bD, aS int32
	var aT, bE int64
	z = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if aU == z {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if aV == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if N == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[7]))
	if aW != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if 1 < uint32(aX-7) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	q = n*12 + 14
	if n <= 0 {
		f = q
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if n != 1 {
		goto i
	}
	W = z
	X = q
j:
	Y = O + W*24
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5<<2)+uint32(_consts[8])))
	Z = a4 * a6
	if 4 < Z {
		goto k
	}
	aa = 0
l:
	f = aa + X
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	k = Fn9490(m, a7, 1, N, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = k
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if ab != 0 {
		goto m
	}
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = a9 + f
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ba != 0 {
		goto o
	}
	aT = 34362509641
p:
	*(*int64)(unsafe.Add(a, uint32(k))) = aT
	C = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	ac = int32(uint32(C) >> 8)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ad != 0 {
		goto q
	}
	ae = C
r:
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(ae)
	if ad != 0 {
		goto s
	}
	af = ac
t:
	*(*uint8)(unsafe.Add(a, uint32(k)+9)) = uint8(af)
	ag = k + 10
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if 0 < bb {
		goto u
	}
	aS = ag
v:
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
b:
	return
i:
	l = O + 28
	P = z
	Q = q
w:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	R = 2
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l-R))))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ<<(uint(R)%32))+uint32(_consts[8])))
	S = aY * a0
	if 4 < S {
		goto x
	}
	T = 0
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(l-24)))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l-26))))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2<<2)+uint32(_consts[8])))
	U = a1 * a3
	if 4 < U {
		goto z
	}
	V = 0
A:
	A = T + (V + Q)
	B = P + 2
	if n&2147483646 != B {
		l = l + 48
		P = B
		Q = A
		goto w
	}
	if n&1 == 0 {
		f = A
		goto f
	}
	W = B
	X = A
	goto j
x:
	T = S
	goto y
z:
	V = U
	goto A
k:
	aa = Z
	goto l
e:
	return
m:
	base.MemoryCopy(m, k+f, k, ab)
	goto n
o:
	aT = 576460753008086349
	goto p
q:
	ae = ac
	goto r
s:
	af = C
	goto t
u:
	bc = int32(uint32(f) >> 8)
	bd = int32(uint32(f) >> 16)
	be = int32(uint32(f) >> 24)
	c = ag
	g = q
	D = 0
B:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	d = bf + D*24
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ah = int32(uint32(o) >> 8)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ai != 0 {
		goto C
	}
	aj = o
D:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aj)
	if ai != 0 {
		goto E
	}
	ak = ah
F:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ak)
	if base.B2i32(o != 513)&base.B2i32(o != 273) == 0 {
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bh<<2)+uint32(_consts[8])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	ao = int32(uint32(E) >> 8)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ap != 0 {
		goto H
	}
	aq = E
I:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aq)
	if ap != 0 {
		goto J
	}
	ar = ao
K:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ar)
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bl != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
M:
	s = bg * bk
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	at = 4
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn<<2)+uint32(_consts[8])))
	p = bm * bo
	if uint32(p) <= uint32(at) {
		goto N
	}
	au = p
O:
	j = Fn9488(m, au, 1, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto e
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aw == av {
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	switch F - 2 {
	case 0, 5:
		goto g
	default:
	}
	if uint32(p) < 2 {
		goto P
	}
	switch F - 1 {
	case 0, 5:
		goto g
	default:
	}
Q:
	ax = d + 16
	ay = 0
	b = j
	az = base.B2i32(aw == 1)
	G = ay
	aA = ay
R:
	if az&1 == 0 {
		goto S
	}
	e = ax
T:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	switch bu - 3 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	default:
		h = b
	case 5:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	case 8:
		goto aa
	case 9:
		goto ab
	}
a:
	aN = aA + 1
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(aN) < uint32(by) {
		b = h
		az = 0
		G = G + 8
		aA = aN
		goto R
	}
c:
	if s <= 4 {
		goto ac
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bA != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
ae:
	if s != 0 {
		goto af
	}
ag:
	aP = s + g
ah:
	Fn9438(m, j)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto e
	}
	L = aP
h:
	aQ = c + 12
	aR = D + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if aR < bD {
		c = aQ
		g = L
		D = aR
		goto B
	}
	aS = aQ
	goto v
C:
	aj = ah
	goto D
E:
	ak = o
	goto F
G:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if al != 0 {
		goto ai
	}
	am = 4
aj:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(am)
	if al != 0 {
		goto ak
	}
	an = 0
al:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(an)
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bi != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
an:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bj != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	L = g
	goto h
ai:
	am = 0
	goto aj
ak:
	an = 4
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16777216
	goto an
ao:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(be)
	L = g
	goto h
H:
	aq = ao
	goto I
J:
	ar = E
	goto K
L:
	as = 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32((r^base.I32_rotr(r, int32(16)))&-16711936)>>(uint(as)%32)) ^ base.I32_rotr(r, as)
	goto M
N:
	au = at
	goto O
P:
	switch F - 1 {
	case 0:
		goto ap
	default:
		goto Q
	case 5:
		goto aq
	}
g:
	if p == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, j, bq, p)
	goto c
aq:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bs)
	goto c
ap:
	br = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(br)
	goto c
S:
	bt = *(*int32)(unsafe.Add(a, uint32(ax)))
	e = bt + G
	goto T
d:
	h = b + 8
	goto a
ab:
	bE = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	goto d
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	h = b + 4
	goto a
Z:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	goto d
W:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	goto d
Y:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	h = b + 4
	goto a
X:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = int32(uint32(I) >> 8)
	if i != 0 {
		goto au
	}
	aG = I
av:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aG)
	if i != 0 {
		goto aw
	}
	aH = aF
ax:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aH)
	h = b + 2
	goto a
V:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	h = b + 4
	goto a
U:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = int32(uint32(H) >> 8)
	if i != 0 {
		goto az
	}
	aC = H
aA:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aC)
	if i != 0 {
		goto aB
	}
	aD = aB
aC:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aD)
	h = b + 2
	goto a
az:
	aC = aB
	goto aA
aB:
	aD = H
	goto aC
ay:
	aE = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32((t^base.I32_rotr(t, int32(16)))&-16711936)>>(uint(aE)%32)) ^ base.I32_rotr(t, aE)
	h = b + 4
	goto a
au:
	aG = aF
	goto av
aw:
	aH = I
	goto ax
at:
	aI = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32((u^base.I32_rotr(u, int32(16)))&-16711936)>>(uint(aI)%32)) ^ base.I32_rotr(u, aI)
	h = b + 4
	goto a
as:
	aJ = 16
	aK = -16711936
	w = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32((v^base.I32_rotr(v, aJ))&aK)>>(uint(w)%32)) ^ base.I32_rotr(v, w)
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32((J^base.I32_rotr(J, aJ))&aK)>>(uint(w)%32)) ^ base.I32_rotr(J, w)
	goto d
ar:
	aL = 16
	aM = -16711936
	y = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32((x^base.I32_rotr(x, aL))&aM)>>(uint(y)%32)) ^ base.I32_rotr(x, y)
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32((K^base.I32_rotr(K, aL))&aM)>>(uint(y)%32)) ^ base.I32_rotr(K, y)
	goto d
ac:
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bz
	aP = g
	goto ah
ad:
	aO = 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(aO)%32)) ^ base.I32_rotr(g, aO)
	goto ae
af:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	base.MemoryCopy(m, bB+g, j, s)
	goto ag
}
func Fn1798(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[9])) = 516
	*(*int32)(unsafe.Add(a, _consts[10])) = f
	*(*int32)(unsafe.Add(a, _consts[11])) = f
	*(*int32)(unsafe.Add(a, _consts[12])) = f
	*(*int32)(unsafe.Add(a, _consts[13])) = f
	*(*int32)(unsafe.Add(a, _consts[14])) = f
	Fn11404(m, 20736224, l1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9949(m, 9018891, 10, 0, 1, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = 1
	D = Fn9949(m, 9028143, 9, i, i, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9949(m, 9113449, 12, 2, 1, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9949(m, 9016791, 9, 4, 1, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9949(m, 9057606, 12, 5, 1, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9949(m, 9108666, 16, 0, 1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9949(m, 9061964, 21, 33554432, 1, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9949(m, 9011912, 20, 16777216, 1, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn9949(m, 9011933, 18, 67108864, 1, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9949(m, 9106543, 22, 134217728, 1, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9949(m, 9106519, 23, 268435456, 1, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9949(m, 9022729, 19, 257, 1, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn9949(m, 9075212, 23, 258, 1, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9949(m, 9079515, 20, 258, 1, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9949(m, 9029398, 21, 259, 1, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9949(m, 9063084, 22, 272, 1, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9949(m, 9073204, 22, 277, 1, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9949(m, 9078784, 19, 273, 1, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn9949(m, 9082247, 21, 274, 1, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn9949(m, 9064597, 18, 275, 1, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn9949(m, 9128367, 19, 276, 1, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn9949(m, 9025406, 14, 516, 1, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn9949(m, 9016284, 17, 516, 1, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	j = Fn9949(m, 9095492, 22, 513, 5, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = Fn9949(m, 9123281, 24, 513, 5, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn9949(m, 9124171, 23, 514, 1, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn9949(m, 9040712, 29, 515, 1, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn9949(m, 9040677, 34, 522, 1, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn9949(m, 9082225, 21, 517, 1, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn9949(m, 9078741, 19, 518, 1, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn9949(m, 9022692, 26, 519, 1, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn9949(m, 9029369, 28, 520, 1, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn9949(m, 9050072, 27, 523, 1, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn9949(m, 9086659, 15, 1024, 1, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	l = 1
	aQ = Fn9949(m, 9083198, 23, l, l, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn9949(m, 9013371, 21, 2, 1, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn9949(m, 9015428, 21, 4, 1, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn9949(m, 9091363, 22, 8, 1, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn9949(m, 9086257, 26, 512, 1, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn9949(m, 9015450, 22, 16, 1, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn9949(m, 9091404, 23, 32, 1, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn9949(m, 9064354, 22, 64, 1, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn9949(m, 9049165, 28, 128, 1, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn9949(m, 9080584, 29, 256, 1, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn9949(m, 9070257, 26, 4096, 1, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn9949(m, 9119530, 26, 8192, 1, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn9949(m, 9127241, 28, 16384, 1, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn9949(m, 9123038, 25, 262144, 1, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn9949(m, 9122956, 26, 524288, 1, l1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn9949(m, 9177526, 16, 1048576, 1, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn9949(m, 9166487, 16, 2097152, 1, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn9949(m, 9114035, 24, 4194304, 1, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn9949(m, 9113995, 25, 8388608, 1, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn9949(m, 9114060, 24, 536870912, 1, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn9949(m, 9111030, 20, 1048576, 1, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn9949(m, 9115828, 25, 1048576, 1, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[15]))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+336))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = 0
	d = Fn9722(m, j+24, bz, 2, base.B2i32(bA&-256 != 2147483392), n, n)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[15]))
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
	c = Fn9436(m, 48)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 128849018880
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+46)) = uint8(g)
	b0 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(c)+38)) = b3
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 262
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(s)+336))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e = Fn9722(m, k+24, bG, 2, base.B2i32(bH&-256 != 2147483392), g, g)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[15]))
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
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if bO == 1 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, _consts[21])) = 1163
	*(*int32)(unsafe.Add(a, _consts[22])) = 1162
j:
	bQ = *(*int32)(unsafe.Add(a, _consts[23]))
	base.MemoryFill(m, b+4, int32(0), int32(332))
	bR = *(*int32)(unsafe.Add(a, _consts[24]))
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, 8647159, 22, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bS
	x = Fn9617(m, b+4, bQ, w)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = x
	base.MemoryFill(m, b+4, int32(0), int32(332))
	bV = *(*int32)(unsafe.Add(a, _consts[24]))
	bW = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, 8647993, 28, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	bY = Fn9617(m, b+4, x, y)
	a = m.M
	bZ = m.ExcPending
	if bZ == 0 {
		*(*int32)(unsafe.Add(a, _consts[26])) = bY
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
	bP = *(*int32)(unsafe.Add(a, _consts[27]))
	if bP != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn1830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bB = *(*int32)(unsafe.Add(a, _consts[28]))
	if bB != 0 {
		b = X
		goto b
	}
	if l1&268435456 != 0 {
		goto w
	}
	Fn11796(m, l0)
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
	C = Fn11250(m, bE, 8718024, 7)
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
	aS = 9224913
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = Fn11250(m, bR, 8884059, 8)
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
	n = Fn11250(m, bU, 8844118, 9)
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
	E = Fn11250(m, b6, 8844108, 9)
	a = m.M
	if E == a6 {
		goto G
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if b7 == 5 {
		goto H
	}
	cw = Fn11645(m, E)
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
	d = Fn9485(m, j-B+1)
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
	ce = Fn11629(m, d, bq, c+44, c+32, at, at, at)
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
	Fn9438(m, d)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	au = 0
	cq = *(*int32)(unsafe.Add(a, _consts[28]))
	if cq != 0 {
		b = au
		goto b
	}
	if l1&268435456 != 0 {
		goto W
	}
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
	F = 9224913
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
	Z = *(*int32)(unsafe.Add(a, _consts[27]))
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
	Fn11873(m, 8749702, c+16)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ad = 0
	bN = *(*int32)(unsafe.Add(a, _consts[28]))
	if bN != 0 {
		b = ad
		goto b
	}
	if l1&268435456 != 0 {
		goto ah
	}
	Fn11796(m, l0)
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
	aP = 8675452
ak:
	aR = aP
	goto ag
ad:
	bI = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn11796(m, l0)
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
	cu = Fn11645(m, n)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	y = cu
	goto i
E:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[27]))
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
	Fn11873(m, 8391789, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aj = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b2 != 0 {
		b = aj
		goto b
	}
	if l1&268435456 != 0 {
		goto ap
	}
	Fn11796(m, l0)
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
	a3 = 8675452
as:
	a5 = a3
	goto ao
al:
	bX = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn11796(m, l0)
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
	Fn9438(m, d)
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
	cl = Fn27950(m, d, 9158560)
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
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
	br = Fn27947(m, F, I)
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
	Fn11796(m, l0)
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
func Fn3083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = Fn3081(m, l0, O, l3)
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
	r = Fn3530(m, N, am)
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
	t = Fn3530(m, Q, ar)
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
	v = Fn3530(m, R, aw)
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
	z = Fn3530(m, Y, aM)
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
	B = Fn3530(m, Z, aR)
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
	E = Fn3530(m, ac, aW)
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
	G = Fn3530(m, ad, a1)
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
	H = Fn3530(m, ah, a4)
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
	J = Fn3530(m, ai, a9)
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
func Fn3661(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, aQ, b, ad, aR, H, aS, aT, ae, af, aU, I, ag, ah, aV, aW int32
	var J, ai, aj, ak, aX, z, A, B, C, aY, aZ, D, q, a0, r, a1 int32
	var K, E, L, a2, N, al, s, a3, a4, a5, am, an, t, O, n, a6 int32
	var a7, a8, a9, ao, ap, F, d, j, k, ba, aq, e, u, l, ar, as int32
	var P, Q, R, at, S, au, av, aw, v, bb, T, bc, bd, ax, ay, be int32
	var az, aA, aB, U, aC, aD, bf, c, G, h, aE, V, W, bg, aF, aG int32
	var aH, w, bh, X, bi, bj, aI, aJ, bk, aK, g, f, Y, aL, x, bl int32
	var Z, aM, aa, ab, o, p, bm, bn, aN, bo, bp, bq, i, ac, aO, br int32
	var bs, bt, aP, bu int32
	var bv int64
	y = 0
	aQ = m.G0
	b = aQ - 1072
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ad&-2 != 2 {
		goto o
	}
	H = l0 + 48
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aS == 6 {
		goto p
	}
	ae = 1
	af = Fn9542(m, H, ae)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if af != 0 {
		I = af
		goto h
	}
	z = H
	A = 9
	B = ae
	C = 4
e:
	Fn9525(m, A, B, 0, C, z)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
f:
	m.G0 = b + 1072
	return
d:
	q = Fn3616(m, D, 3)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if q == 0 {
		goto f
	}
	r = Fn3660(m, aW, b+4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if r == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I + 16
	E = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	bv = *(*int64)(unsafe.Add(a, _consts[33]))
	L = Fn9485(m, E+17)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(bv, int64(32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = L + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + E
	if E != 0 {
		goto q
	}
	i = L
	ac = N
r:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac - i - 16
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(aO)
	if q != 22730240 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if br == 4 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bs | 512
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	bt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bt&64 != 0 {
		goto s
	}
	aP = 262
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aP
	Fn9438(m, r)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	goto f
u:
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	D = aZ
	goto d
o:
	Fn9524(m, 2, 3)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		z = y
		A = 1
		B = y
		C = 0
		goto e
	}
b:
	return
h:
	ag = l0 - -64
	ah = 9
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aV != 7 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ad == 2 {
		D = y
		goto d
	}
	J = l0 + 80
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ai == 6 {
		goto u
	}
	if ai == 1 {
		D = y
		goto d
	}
	aj = 3
	ak = Fn9542(m, J, aj)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if ak != 0 {
		D = ak
		goto d
	}
	z = J
	A = ah
	B = aj
	C = 5
	goto e
p:
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aT
	goto h
v:
	z = ag
	A = ah
	B = 2
	C = 6
	goto e
q:
	al = r + K<<2
	s = 0
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+40, b+36, b+560+s<<2, 127-s, b+44)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	am = a4 + s
	an = am << 2
	t = an + (b + 560)
	*(*int32)(unsafe.Add(a, uint32(t))) = 38
	if s != 0 {
		goto x
	}
	O = -4
y:
	n = O + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(O+b+564)))
	if a6 != 38 {
		O = n
		goto y
	}
	if an == n {
		goto z
	}
	if n != 0 {
		goto A
	}
B:
	ao = n
	ap = b + 560 + n
C:
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = ap
	j = ao
D:
	k = b + 48 + j
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ba == 35 {
		goto E
	}
	ay = d + 4
	if ay != t {
		goto j
	}
	if F == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 38
	o = 1
	p = j
c:
	bm = *(*int32)(unsafe.Add(a, uint32(q)+36))
	m.T0[bm].(func(*base.Module, int32, int32, int32, int32))(m, b+48, p>>2, b+8, base.B2i32(F == 0))
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	aN = o
F:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bo != 0 {
		s = aN
		goto w
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = bq
	ac = bp
	goto r
x:
	ao = 0
	ap = b + 560
	goto C
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+36))
	m.T0[a8].(func(*base.Module, int32, int32, int32, int32))(m, b+560, am, b+8, base.B2i32(a7 == 0))
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	aN = 0
	goto F
A:
	base.MemoryCopy(m, b+48, b+560, n)
	goto B
G:
	o = 0
	p = ab
	goto c
a:
	Y = -4
H:
	aL = 4
	x = Y + aL
	bl = *(*int32)(unsafe.Add(a, uint32(Y+f+aL)))
	if bl != 38 {
		Y = x
		goto H
	}
	Z = g + j
	aM = f + x
	if uint32(aM) <= uint32(f) {
		goto I
	}
	if x != 0 {
		goto J
	}
K:
	aa = aM
	ab = Z + x
L:
	if uint32(aa) < uint32(t) {
		d = aa
		j = ab
		goto D
	}
	goto G
M:
	aB = 8
	if uint32(aq-48) <= 9 {
		goto N
	}
	c = aB
O:
	G = c >> 2
	h = c + d
	if h != t {
		goto g
	}
	if F == 0 {
		goto g
	}
	if 13 <= G {
		goto g
	}
	if c == 0 {
		o = G
		p = j
		goto c
	}
	base.MemoryCopy(m, b+560, d, c)
	o = G
	p = j
	goto c
P:
	if e == 0 {
		g = e
		f = l
		goto a
	}
	base.MemoryCopy(m, k, d, e)
	g = e
	f = l
	goto a
k:
	g = 4
	f = aA
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if be == 59 {
		goto R
	}
	az = 0
S:
	aA = d + az + e
	goto k
E:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aq != 120 {
		goto M
	}
	e = 12
	u = 3
T:
	l = e + d
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(ar-48) < 10 {
		goto l
	}
	switch ar - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto l
	default:
	}
	if l != t {
		goto m
	}
	if F == 0 {
		goto m
	}
	if uint32(e) < 48 {
		goto U
	}
m:
	if uint32(u-12) < 4294967288 {
		goto P
	}
	as = 0
	if 13 <= uint32(e) {
		goto V
	}
	aw = as
W:
	if K != 0 {
		goto X
	}
Y:
	if e == 0 {
		g = e
		f = l
		goto a
	}
	base.MemoryCopy(m, k, d, e)
	g = e
	f = l
	goto a
l:
	e = e + 4
	u = u + 1
	goto T
U:
	if e == 0 {
		o = u
		p = j
		goto c
	}
	base.MemoryCopy(m, b+560, d, e)
	o = u
	p = j
	goto c
V:
	P = d + 12
	Q = as
Z:
	R = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(R) <= 57 {
		S = Q<<4 - 48
		goto n
	}
	at = Q << 4
	if 97 <= uint32(R) {
		S = at - 87
		goto n
	}
	S = at - 55
n:
	au = S + R
	av = P + 4
	if uint32(av) < uint32(l) {
		P = av
		Q = au
		goto Z
	}
	aw = au
	goto W
X:
	v = r
aa:
	bb = *(*int32)(unsafe.Add(a, uint32(v+8)))
	T = aw - bb
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bc) <= uint32(T) {
		goto ab
	}
ac:
	ax = v + 16
	if uint32(ax) < uint32(al) {
		v = ax
		goto aa
	}
	goto Y
ab:
	bd = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if uint32(T) <= uint32(bd) {
		goto Q
	}
	goto ac
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = 38
	aA = ay
	goto k
R:
	az = 4
	goto S
N:
	U = aB
ad:
	aC = 4
	aD = U + aC
	bf = *(*int32)(unsafe.Add(a, uint32(U+d+aC)))
	if uint32(bf-48) < 10 {
		U = aD
		goto ad
	}
	c = aD
	goto O
g:
	if 4294967286 <= uint32(G-13) {
		goto ae
	}
	if c == 0 {
		g = c
		f = h
		goto a
	}
	base.MemoryCopy(m, k, d, c)
	g = c
	f = h
	goto a
ae:
	aE = 0
	if 9 <= c {
		goto af
	}
	aH = aE
ag:
	if K != 0 {
		goto ah
	}
ai:
	if c == 0 {
		g = c
		f = h
		goto a
	}
	base.MemoryCopy(m, k, d, c)
	g = c
	f = h
	goto a
af:
	V = d + 8
	W = aE
aj:
	if 429496730 <= uint32(W) {
		goto ak
	}
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	aF = bg + W*10 - 48
	aG = V + 4
	if uint32(aG) < uint32(h) {
		V = aG
		W = aF
		goto aj
	}
	aH = aF
	goto ag
ak:
	if c == 0 {
		g = c
		f = h
		goto a
	}
	base.MemoryCopy(m, k, d, c)
	g = c
	f = h
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	aJ = 4
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if bk == 59 {
		goto am
	}
	aK = 0
an:
	g = aJ
	f = h + aK
	goto a
ah:
	w = r
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(w+8)))
	X = aH - bh
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bi) <= uint32(X) {
		goto ap
	}
aq:
	aI = w + 16
	if uint32(aI) < uint32(al) {
		w = aI
		goto ao
	}
	goto ai
ap:
	bj = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if uint32(X) <= uint32(bj) {
		goto al
	}
	goto aq
am:
	aK = aJ
	goto an
I:
	aa = f
	ab = Z
	goto L
J:
	base.MemoryCopy(m, b+48+Z, f, x)
	goto K
s:
	aP = 6
	goto t
}
func Fn4270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if aX != 1 {
		f = i
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, _consts[35]))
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
	Fn4229(m)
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
	Fn4230(m)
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
	*(*int32)(unsafe.Add(a, _consts[36])) = b + 48
	Fn4199(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, _consts[37]))
	C = *(*int32)(unsafe.Add(a, _consts[36]))
	bC = *(*int32)(unsafe.Add(a, uint32(C)+288))
	D = *(*int32)(unsafe.Add(a, _consts[38]))
	ao = bC + (D<<2+4)&-8
	*(*int32)(unsafe.Add(a, uint32(C)+288)) = ao
	if D != 0 {
		goto r
	}
s:
	l = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Fn11315(m, 25543944)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ax = Fn4222(m, l)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = ax
	if ax == 0 {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, _consts[35]))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+44))
	Fn11878(m, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn4207(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if l != 0 {
		goto u
	}
v:
	bW = 25544004
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	h = bX + bY
	g = c + h<<2&-8 + 32
	*(*int32)(unsafe.Add(a, _consts[39])) = g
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
	*(*int32)(unsafe.Add(a, _consts[39])) = g + I<<3
g:
	K = Fn4211(m, l0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	Fn4219(m, K)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aU
	cf = *(*int32)(unsafe.Add(a, _consts[37]))
	cg = Fn4220(m, aU, cf)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cg
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	cj = *(*int32)(unsafe.Add(a, _consts[35]))
	ck = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(cj)+44)) = ck
	Fn4209(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn11312(m, 25543944)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn4228(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	L = c + l
	N = *(*int32)(unsafe.Add(a, _consts[39]))
	if L != N {
		goto B
	}
C:
	cq = *(*int32)(unsafe.Add(a, _consts[35]))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+44))
	Fn11878(m, cr)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[41]))
	a1 = Fn12022(m, a0, 7, b+32)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[35]))
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(a9)+89)) = uint8(ba)
	goto j
a:
	return 0
D:
	O = *(*int32)(unsafe.Add(a, _consts[42]))
	P = *(*int32)(unsafe.Add(a, _consts[43]))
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
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[44]))))
	a4 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	a5 = Fn27816(m, a3+24457136, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	Fn4139(m, 4, 9241797, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	f = i
	goto b
E:
	Q = 25709480
	*(*int32)(unsafe.Add(a, _consts[43])) = Q
	R = Q
	goto F
G:
	S = O
	goto H
l:
	bb = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bc = Fn11308(m, l4, bb)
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
	aj = Fn10036(m, bn, 0, 128)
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
	Fn4228(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if B&1 != 0 {
		f = 0
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, _consts[35]))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+44))
	Fn11878(m, bt)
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
	bF = Fn4223(m, as, bE+17)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[36]))
	bH = *(*int32)(unsafe.Add(a, uint32(at)+288))
	*(*int32)(unsafe.Add(a, uint32(at)+288)) = bF + bH
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bK = Fn4223(m, au, bJ+17)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[36]))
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
	Fn11312(m, 25543944)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn4228(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	f = 0
	goto b
u:
	bV = *(*int32)(unsafe.Add(a, _consts[39]))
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
	Fn4139(m, aV, 9301929, b+16)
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
func Fn5057(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, cG, e, cH, cI, c, cJ, cK, cL, cM, cN, cO, cP, f, aV, u int32
	var aW, cQ, v, cR, cS, aX, aY, cT, b, g, cU, aZ, E, F, G, H int32
	var cV, a0, a1, a2, a3, I, J, a4, cW, a5, cX, a6, K, a7, L, cY int32
	var N, a8, a9, O, P, ba, cZ, bb, c0, bc, Q, bd, R, c1, S, be int32
	var bf, T, U, bg, c2, bh, c3, bi, V, bj, W, c4, X, bk, bl, bm int32
	var Y, Z, bn, c5, bo, c6, bp, aa, bq, ab, br, bs, bt, ac, ad, bu int32
	var c7, bv, c8, bw, ae, bx, af, c9, w, by, bz, ag, ah, bA, da, bB int32
	var db, bC, ai, bD, aj, dc, ak, bE, bF, al, am, bG, dd, bH, de, bI int32
	var an, bJ, ao, df, ap, bK, bL, aq, ar, bM, dg, bN, dh, bO, as, bP int32
	var at, bQ, di, bR, x, bS, au, av, bT, dj, bU, dk, bV, aw, bW, ax int32
	var bX, dl, bY, bZ, ay, az, b0, dm, b1, dn, b2, aA, b3, aB, b4, do int32
	var dp, q, b5, b6, aC, aD, b7, dq, b8, dr, b9, aE, ca, aF, cb, ds int32
	var dt, cc, cd, ce, aG, aH, cf, du, cg, dv, ch, aI, ci, aJ, dw, aK int32
	var dx, cj, ck, aL, k, aM, l, aN, dy, dz, aO, cl, cm, cn, y, z int32
	var dA, dB, dC, dD, d, dE, dF, co, r, cp, dG, s, dH, dI, dJ, dK int32
	var i, dL, cq, dM, cr, dN, cs, dO, dP, j, n, A, dQ, ct, dR, cu int32
	var dS, dT, dU, aP, cv, dV, dW, dX, dY, cw, dZ, d0, d1, B, d2, cx int32
	var cy, aQ, o, aR, t, cz, aS, cA, cB, C, D, cC, cD, d3, d4, d5 int32
	var aT, d6, d7, p, d8, d9, cE, ea, aU, eb, cF, ec int32
	_, _ = cK, d0
	h = 0
	cG = m.G0
	e = cG - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if cH == 8 {
		goto C
	}
D:
	cJ = *(*int32)(unsafe.Add(a, _consts[45]))
	cK = Fn9980(m, cJ, 8413189, 0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = e + 16
	return
F:
	cP = m.G0
	f = cP - 32
	m.G0 = f
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == aV {
		goto G
	}
	v = l0 + 48
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cR == 6 {
		goto H
	}
	aX = 1
	aY = Fn9542(m, v, aX)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if aY != 0 {
		b = aY
		goto j
	}
	E = 9
	F = v
	G = 4
	H = aX
k:
	Fn9525(m, E, H, 0, G, F)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	j = -1
d:
	m.G0 = f + 32
	if j == -1 {
		goto I
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if dQ&2 != 0 {
		goto J
	}
	dV = Fn5446(m, c, A, n)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if 0 <= dV {
		goto l
	}
	Fn9438(m, A)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
K:
	cM = Fn5545(m, c)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if 0 <= cM {
		goto F
	}
	Fn5012(m, c)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto E
C:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(cI-8)))
	if c != 0 {
		goto K
	}
	goto D
a:
	return
L:
	a0 = l0 - -64
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a1 == 3 {
		goto M
	}
	N = a1
N:
	if N == 4 {
		goto O
	}
	S = N
P:
	if S == 5 {
		goto Q
	}
	X = S
R:
	if X != 4 {
		w = X
		goto m
	}
	bk = -559038242
	bl = b + 16
	bm = 9124977
	if bl == bm {
		goto S
	}
	Y = bl
	Z = bm
	bn = 4
T:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[46]))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[46]))))
	if bo == bp {
		goto U
	}
	ab = bo - bp
n:
	if ab == 0 {
		d = bk
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if br != 4 {
		w = br
		goto m
	}
	bs = b + 16
	bt = 9102762
	if bs == bt {
		goto V
	}
	ac = bs
	ad = bt
	bu = 4
W:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[46]))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[46]))))
	if bv == bw {
		goto X
	}
	af = bv - bw
o:
	if af == 0 {
		d = bk
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = c9
m:
	if w == 7 {
		goto Y
	}
	ak = w
Z:
	if ak == 6 {
		goto aa
	}
	ap = ak
ab:
	if ap != 7 {
		q = ap
		goto f
	}
	bK = b + 16
	bL = 9058969
	if bK == bL {
		goto ac
	}
	aq = bK
	ar = bL
	bM = 7
ad:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[46]))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[46]))))
	if bN == bO {
		goto ae
	}
	at = bN - bO
p:
	if at == 0 {
		goto af
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bR != 7 {
		q = bR
		goto f
	}
	x = b + 16
	bS = 9058985
	if x == bS {
		goto ag
	}
	au = x
	av = bS
	bT = 7
ah:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[46]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[46]))))
	if bU == bV {
		goto ai
	}
	ax = bU - bV
q:
	if ax == 0 {
		goto aj
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bY != 7 {
		q = bY
		goto f
	}
	bZ = 9058977
	if x == bZ {
		goto ak
	}
	ay = x
	az = bZ
	b0 = 7
al:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[46]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[46]))))
	if b1 == b2 {
		goto am
	}
	aB = b1 - b2
r:
	if aB == 0 {
		goto an
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = dp
f:
	if q == 6 {
		goto ao
	}
	cc = q
ap:
	if cc != 3 {
		goto s
	}
	cd = b + 16
	ce = 9093789
	if cd == ce {
		goto aq
	}
	aG = cd
	aH = ce
	cf = 3
ar:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(du)+uint32(_consts[46]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+uint32(_consts[46]))))
	if cg == ch {
		goto as
	}
	aJ = cg - ch
t:
	if aJ != 0 {
		goto s
	}
	if g <= 0 {
		goto e
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if dw != 6 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(a0)))
	dx = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if dx != 5 {
		goto e
	}
	cj = 9027671
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aK+16))))
	if ck != 0 {
		goto at
	}
	cn = cj
au:
	y = cn
	z = 0
g:
	dA = Fn27806(m, z)
	a = m.M
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	dC = Fn27806(m, dB)
	a = m.M
	if dA-dC != 0 {
		goto e
	}
	d = -559038242
b:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d
	Fn5440(m, f+16, u, 9082690, 3)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	Fn5479(m, f+16, b)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if 0 < g {
		goto av
	}
aw:
	dO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = dP
	j = 0
	goto d
G:
	aW = 1
	Fn9524(m, aW, -1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	E = aW
	F = h
	G = h
	H = h
	goto k
j:
	g = u - 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if cU&8 == 0 {
		goto L
	}
	if g != 0 {
		goto ax
	}
	aZ = 1
ay:
	E = 10
	F = v
	G = h
	H = aZ
	goto k
H:
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	b = cS
	goto j
ax:
	aZ = u
	goto ay
M:
	a2 = b + 16
	a3 = 9029788
	if a2 == a3 {
		goto az
	}
	I = a2
	J = a3
	a4 = 3
aA:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[46]))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+uint32(_consts[46]))))
	if a5 == a6 {
		goto aB
	}
	L = a5 - a6
u:
	if L == 0 {
		d = h
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = cY
	goto N
az:
	L = 0
	goto u
aC:
	L = 0
	goto u
aB:
	K = 1
	a7 = a4 - K
	if a7 != 0 {
		I = I + K
		J = J + K
		a4 = a7
		goto aA
	}
	goto aC
O:
	a8 = b + 16
	a9 = 9019544
	if a8 == a9 {
		goto aD
	}
	O = a8
	P = a9
	ba = 4
aE:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[46]))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[46]))))
	if bb == bc {
		goto aF
	}
	R = bb - bc
v:
	if R == 0 {
		d = h
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = c1
	goto P
aD:
	R = 0
	goto v
aG:
	R = 0
	goto v
aF:
	Q = 1
	bd = ba - Q
	if bd != 0 {
		O = O + Q
		P = P + Q
		ba = bd
		goto aE
	}
	goto aG
Q:
	be = b + 16
	bf = 9040270
	if be == bf {
		goto aH
	}
	T = be
	U = bf
	bg = 5
aI:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[46]))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[46]))))
	if bh == bi {
		goto aJ
	}
	W = bh - bi
w:
	if W == 0 {
		d = h
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = c4
	goto R
aH:
	W = 0
	goto w
aK:
	W = 0
	goto w
aJ:
	V = 1
	bj = bg - V
	if bj != 0 {
		T = T + V
		U = U + V
		bg = bj
		goto aI
	}
	goto aK
S:
	ab = 0
	goto n
aL:
	ab = 0
	goto n
U:
	aa = 1
	bq = bn - aa
	if bq != 0 {
		Y = Y + aa
		Z = Z + aa
		bn = bq
		goto T
	}
	goto aL
V:
	af = 0
	goto o
aM:
	af = 0
	goto o
X:
	ae = 1
	bx = bu - ae
	if bx != 0 {
		ac = ac + ae
		ad = ad + ae
		bu = bx
		goto W
	}
	goto aM
Y:
	by = b + 16
	bz = 9039131
	if by == bz {
		goto aN
	}
	ag = by
	ah = bz
	bA = 7
aO:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[46]))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[46]))))
	if bB == bC {
		goto aP
	}
	aj = bB - bC
x:
	if aj == 0 {
		goto aQ
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = dc
	goto Z
aN:
	aj = 0
	goto x
aR:
	aj = 0
	goto x
aP:
	ai = 1
	bD = bA - ai
	if bD != 0 {
		ag = ag + ai
		ah = ah + ai
		bA = bD
		goto aO
	}
	goto aR
aQ:
	d = -559038241
	goto b
aa:
	bE = b + 16
	bF = 9088316
	if bE == bF {
		goto aS
	}
	al = bE
	am = bF
	bG = 6
aT:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[46]))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(de)+uint32(_consts[46]))))
	if bH == bI {
		goto aU
	}
	ao = bH - bI
y:
	if ao == 0 {
		goto aV
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = df
	goto ab
aS:
	ao = 0
	goto y
aW:
	ao = 0
	goto y
aU:
	an = 1
	bJ = bG - an
	if bJ != 0 {
		al = al + an
		am = am + an
		bG = bJ
		goto aT
	}
	goto aW
aV:
	d = -559038241
	goto b
ac:
	at = 0
	goto p
aX:
	at = 0
	goto p
ae:
	as = 1
	bP = bM - as
	if bP != 0 {
		aq = aq + as
		ar = ar + as
		bM = bP
		goto ad
	}
	goto aX
af:
	if 0 < g {
		goto aY
	}
	bQ = 0
	Fn8924(m, bQ, 2, 8464038, bQ)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	j = -1
	goto d
aY:
	d = -559038242
	goto b
ag:
	ax = 0
	goto q
aZ:
	ax = 0
	goto q
ai:
	aw = 1
	bW = bT - aw
	if bW != 0 {
		au = au + aw
		av = av + aw
		bT = bW
		goto ah
	}
	goto aZ
aj:
	if 0 < g {
		goto a0
	}
	bX = 0
	Fn8924(m, bX, 2, 8464124, bX)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	j = -1
	goto d
a0:
	d = -559038240
	goto b
ak:
	aB = 0
	goto r
a1:
	aB = 0
	goto r
am:
	aA = 1
	b3 = b0 - aA
	if b3 != 0 {
		ay = ay + aA
		az = az + aA
		b0 = b3
		goto al
	}
	goto a1
an:
	if 0 < g {
		goto a2
	}
	b4 = 0
	Fn8924(m, b4, 2, 8464081, b4)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	j = -1
	goto d
a2:
	d = -559038239
	goto b
e:
	d = -559038238
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 16
	Fn8924(m, 0, 2, 9262914, f)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	j = -1
	goto d
ao:
	b5 = b + 16
	b6 = 9068133
	if b5 == b6 {
		goto a3
	}
	aC = b5
	aD = b6
	b7 = 6
a4:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[46]))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[46]))))
	if b8 == b9 {
		goto a5
	}
	aF = b8 - b9
z:
	if aF == 0 {
		goto a6
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cc = dt
	goto ap
a3:
	aF = 0
	goto z
a7:
	aF = 0
	goto z
a5:
	aE = 1
	ca = b7 - aE
	if ca != 0 {
		aC = aC + aE
		aD = aD + aE
		b7 = ca
		goto a4
	}
	goto a7
a6:
	if 1 < g {
		goto a8
	}
	cb = 0
	Fn8924(m, cb, 2, 8503591, cb)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	j = -1
	goto d
a8:
	d = -559038242
	goto b
aq:
	aJ = 0
	goto t
a9:
	aJ = 0
	goto t
as:
	aI = 1
	ci = cf - aI
	if ci != 0 {
		aG = aG + aI
		aH = aH + aI
		cf = ci
		goto ar
	}
	goto a9
at:
	aL = aK + 17
	k = cj
	aM = 4
	l = ck
ba:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aN == 0 {
		y = k
		z = l
		goto g
	}
	if aM == 0 {
		y = k
		z = l
		goto g
	}
	if l != aN {
		goto bb
	}
bc:
	aO = 1
	cl = k + aO
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if cm != 0 {
		aL = aL + aO
		k = cl
		aM = aM - aO
		l = cm
		goto ba
	}
	cn = cl
	goto au
bb:
	dy = Fn27806(m, l)
	a = m.M
	dz = Fn27806(m, aN)
	a = m.M
	if dy != dz {
		y = k
		z = l
		goto g
	}
	goto bc
av:
	if g != 0 {
		goto bd
	}
	co = 0
be:
	r = co
	cp = g
bf:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if dG == 6 {
		goto bg
	}
	dJ = Fn11646(m, r)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	i = dJ
A:
	Fn5479(m, f+16, i)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cq&64 != 0 {
		goto h
	}
	dM = *(*int32)(unsafe.Add(a, uint32(i)))
	cr = dM - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto h
	}
	if cq&128 != 0 {
		goto bh
	}
	Fn9438(m, i)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
h:
	cs = cp - 1
	if cs != 0 {
		r = r + 16
		cp = cs
		goto bf
	}
	goto aw
bd:
	co = a0
	goto be
bg:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if dH&64 != 0 {
		i = s
		goto A
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = dI + 1
	i = s
	goto A
bh:
	Fn27978(m, i)
	a = m.M
	goto h
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
l:
	Fn9438(m, A)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if cw == 0 {
		goto bi
	}
	if cw&2 != 0 {
		goto B
	}
	B = Fn5458(m, c, e+12)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if B != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
J:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if ct != 0 {
		goto bl
	}
bm:
	Fn11741(m, c+136, n)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+136))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+140))
	aP = dU
	cv = dT
bn:
	if n != 0 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = n + aP
	goto l
bl:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+144))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(n) < uint32(dR-cu) {
		aP = cu
		cv = ct
		goto bn
	}
	goto bm
bo:
	base.MemoryCopy(m, aP+cv, A, n)
	goto bp
bi:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d0 = Fn5535(m, l0, l1, c, 0, dZ)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto c
B:
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = Fn5549(m, c)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(aT))) = 3836
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	*(*uint8)(unsafe.Add(a, uint32(aT)+4)) = uint8(d7)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if d8 != 10 {
		goto bq
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(l1))) = aU
	if cF&65280 == 0 {
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ec + 1
	goto c
bj:
	cx = 9121617
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cy == 0 {
		goto br
	}
	aQ = B + 1
	o = cx
	aR = 6
	t = cy
bs:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if t != cz {
		C = o
		D = t
		goto i
	}
	if cz == 0 {
		C = o
		D = t
		goto i
	}
	if aR == 0 {
		C = o
		D = t
		goto i
	}
	aS = 1
	cA = o + aS
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if cB != 0 {
		aQ = aQ + aS
		o = cA
		aR = aR - aS
		t = cB
		goto bs
	}
	C = cA
	D = 0
i:
	cC = C
	cD = D
bt:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	Fn9438(m, B)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if cD-d3 == 0 {
		goto B
	}
	goto bk
br:
	cC = cx
	cD = 0
	goto bt
bq:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	if cE&65280 == 0 {
		goto c
	}
	ea = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ea + 1
	goto c
}
func Fn5261(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, V, b, W, p, x, y, X, Y, Z, aa, z, ab, ac, c, ad int32
	var ae, af, ag, ah, ai, aj, A, ak, al, am, B, an, ao, ap, aq, q int32
	var ar, as, at, C, D, au, av, E, aw, F, ax, ay, az, aA, r, s int32
	var t, k, aB, u, G, H, I, J, K, L, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, g, l, aN, N, aO, O, aP, aQ, aR, v, P int32
	var aS, aT, aU, aV, aW, d, aX, aY, Q, aZ, n, a0, a1, h, i, R int32
	var a2, S, a3, j, a4, T, a5, o, a6, a7, a8, a9, w, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, U, bj, bk, e, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA int64
	_ = ae
	f = 0
	V = m.G0
	b = V - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if W == 8 {
		goto k
	}
	p = f
l:
	x = *(*int32)(unsafe.Add(a, _consts[47]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 108
	Z = Fn9561(m, y, p, 9289573, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = b + 128
	return
k:
	p = l0 + 16
	goto l
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if ab == 8 {
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, _consts[45]))
	ae = Fn9980(m, ad, 8413189, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b+60))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+56))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 108
	X = Fn9561(m, y, p, 8719077, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
a:
	return
q:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if aj != 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bw = Fn5565(m, al, b+79)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	B = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	if an == B {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ao != 0 {
		goto t
	}
	q = B
u:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if ar&2 != 0 {
		goto v
	}
	C = 1
w:
	D = c + 136
x:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if au == 7 {
		goto y
	}
z:
	az = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if uint32(l2) <= 2 {
		goto A
	}
	u = 9075369
B:
	G = 0
	if G < s {
		goto C
	}
	H = G
D:
	if t <= 0 {
		goto E
	}
	I = 2
F:
	J = 0
	if J < r {
		goto G
	}
	K = J
H:
	if k != 0 {
		goto I
	}
	L = 0
J:
	aC = Fn27955(m, u)
	a = m.M
	Fn5440(m, b+112, H+I+K+L, u, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if t != 0 {
		goto K
	}
L:
	Fn5477(m, b+112, bx)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if r != 0 {
		goto M
	}
N:
	if s != 0 {
		goto O
	}
P:
	if k != 0 {
		goto Q
	}
R:
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if aN&2 != 0 {
		goto S
	}
	aS = Fn5446(m, c, l, g)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if 0 <= aS {
		goto f
	}
	Fn9438(m, l)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
T:
	ag = Fn5545(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 <= ag {
		goto q
	}
	Fn5012(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto p
n:
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	c = *(*int32)(unsafe.Add(a, uint32(ac-8)))
	if c != 0 {
		goto T
	}
	goto o
r:
	A = 0
	Fn8924(m, A, 1, 9288324, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
t:
	ap = Fn5473(m, c, b+96, b+92)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = base.B2i32(ap == 0)
	goto u
v:
	as = Fn5473(m, c, b+100, b+88)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	C = base.B2i32(as == 0)
	goto w
U:
	if C == 0 {
		goto V
	}
W:
	if q == 0 {
		goto X
	}
g:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	Fn5564(m, bu, bA)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto c
y:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if av == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aw - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto z
A:
	aB = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[48])))
	u = aB
	goto B
C:
	H = 2
	goto D
E:
	I = 1
	goto F
G:
	K = 2
	goto H
I:
	L = 2
	goto J
K:
	Fn5441(m, b+112, aA, t)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto L
M:
	Fn5441(m, b+112, 9022587, 5)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn5476(m, b+112, r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto N
O:
	Fn5441(m, b+112, 9092845, 5)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn5441(m, b+112, az, s)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto P
Q:
	Fn5441(m, b+112, 9107955, 4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn5441(m, b+112, k+16, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto R
f:
	Fn9438(m, l)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = m.G0
	d = aW - 4128
	m.G0 = d
	aX = Fn5451(m, c, d+4124, d+4120)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if aX < 0 {
		goto i
	}
	if Q != 42 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if aZ == 2 {
		goto Y
	}
i:
	n = -1
	if Q != 45 {
		e = n
		goto b
	}
	a0 = Fn5444(m, c, d+16, 4096, d+12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		e = n
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if i != 0 {
		goto Z
	}
aa:
	if h <= 0 {
		e = n
		goto b
	}
	j = Fn9485(m, h&2147483640+24)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	T = j + 16
	if h != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = j
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(T+h))) = uint8(a5)
	e = n
b:
	m.G0 = d + 4128
	if e < 0 {
		goto ad
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if bn&1 == 0 {
		goto j
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if bz == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+24))
	if bp == 0 {
		goto x
	}
j:
	goto U
S:
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if N != 0 {
		goto ae
	}
af:
	Fn11741(m, D, g)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+140))
	v = aR
	P = aQ
ag:
	if g != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = v + g
	goto f
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+144))
	O = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(g) < uint32(aO-O) {
		v = O
		P = N
		goto ag
	}
	goto af
ah:
	base.MemoryCopy(m, v+P, l, g)
	goto ai
Y:
	o = -1
	a6 = Fn5451(m, c, d+4124, d+4120)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 < 0 {
		e = o
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if a8 != 36 {
		e = o
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	w = Fn5452(m, c, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if w == 0 {
		e = o
		goto b
	}
	by = Fn27937(m, w, 0, 10)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = by
	Fn9438(m, w)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	default:
		e = o
		goto b
	}
Z:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if R&64 != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	S = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto d
	}
	if R&128 != 0 {
		goto an
	}
	Fn9438(m, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 0
	goto aa
an:
	Fn27978(m, i)
	a = m.M
	goto d
ab:
	base.MemoryCopy(m, T, d+16, h)
	goto ac
al:
	U = 0
	bj = Fn5455(m, l1, c, U, 2, U)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	e = bj
	goto b
am:
	bh = Fn5455(m, l1, c, 0, 1, 2)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	e = bh
	goto b
ak:
	bf = Fn5454(m, d, l1, c, 0, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	e = bf
	goto b
aj:
	bd = Fn5453(m, d, l1, c, 0, d)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	e = bd
	goto b
ad:
	if q == 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9438(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto ap
V:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9438(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto W
X:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9438(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6329(m *base.Module, l0 int32, l1 int32) {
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
	L = Fn9560(m, K, 8989366, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[51]))
	if O != 2 {
		goto n
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if Q == 1 {
		goto o
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	if S == 1 {
		goto p
	}
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if ah == 10 {
		goto q
	}
r:
	u = 0
	Fn8924(m, u, 2, 8665183, u)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
s:
	ao = *(*int32)(unsafe.Add(a, _consts[54]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 112
	return
a:
	return
n:
	Fn6317(m, 2, 8665432)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	Fn6315(m, 8461862)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	aJ = *(*int32)(unsafe.Add(a, _consts[54]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, _consts[51]))
	if aN != 2 {
		goto t
	}
	f = *(*int32)(unsafe.Add(a, _consts[55]))
	if f != 0 {
		goto u
	}
v:
	k = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Fn9438(m, k)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[56])) = 0
	z = 25549620
	aV = *(*int32)(unsafe.Add(a, _consts[57]))
	aW = *(*int32)(unsafe.Add(a, _consts[58]))
	aX = *(*int32)(unsafe.Add(a, _consts[54]))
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
	a6 = *(*int32)(unsafe.Add(a, _consts[54]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	e = m.T0[a7].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = e
	if e == 0 {
		goto x
	}
	be = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if be != 1 {
		c = e
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if bf == 0 {
		goto y
	}
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if bi == 0 {
		c = e
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, _consts[54]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+32))
	o = bk
g:
	bl = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 25549620, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Fn9438(m, g)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
h:
	bq = 25549576
	*(*int32)(unsafe.Add(a, _consts[56])) = 0
	l = 25549620
	br = *(*int32)(unsafe.Add(a, _consts[54]))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+28))
	p = m.T0[bs].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = p
	B = *(*int32)(unsafe.Add(a, _consts[54]))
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
	h = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Fn9438(m, h)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
j:
	bA = 25549576
	*(*int32)(unsafe.Add(a, _consts[56])) = 0
	bB = *(*int32)(unsafe.Add(a, _consts[54]))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	q = m.T0[bC].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = q
	D = *(*int32)(unsafe.Add(a, _consts[54]))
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
	i = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Fn9438(m, i)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
k:
	bK = 25549576
	*(*int32)(unsafe.Add(a, _consts[56])) = 0
	bL = *(*int32)(unsafe.Add(a, _consts[54]))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+28))
	r = m.T0[bM].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = r
	if r != 0 {
		c = r
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, _consts[54]))
	s = bO
i:
	bP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bQ = m.T0[bP].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 1
	bS = *(*int32)(unsafe.Add(a, _consts[28]))
	if bS != 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, _consts[54]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	Fn11869(m, 0, 9244418, b - -64)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
p:
	t = 25549620
	T = *(*int32)(unsafe.Add(a, _consts[56]))
	U = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[54]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 1
	ac = *(*int32)(unsafe.Add(a, _consts[28]))
	if ac == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	ad = *(*int32)(unsafe.Add(a, _consts[54]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	Fn8924(m, 0, 2, 9244713, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto A
B:
	as = *(*int32)(unsafe.Add(a, _consts[56]))
	at = *(*int32)(unsafe.Add(a, _consts[62]))
	au = *(*int32)(unsafe.Add(a, _consts[54]))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, 25549620, as, d, at)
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
	Fn9438(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
l:
	if aw != -1 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, _consts[54]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 1
	aF = *(*int32)(unsafe.Add(a, _consts[54]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	Fn8924(m, 0, 2, 9244767, b+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	al = *(*int32)(unsafe.Add(a, _consts[63]))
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
	ai = *(*int32)(unsafe.Add(a, _consts[64]))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if aj == 7 {
		goto C
	}
	goto r
t:
	w = 0
	Fn8924(m, w, 2, 8665590, w)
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
	Fn9438(m, f)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[51])) = 1
	a1 = *(*int32)(unsafe.Add(a, _consts[28]))
	if a1 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[54]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a4
	Fn11869(m, 0, 9244379, b+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, _consts[51])) = 1
	a9 = *(*int32)(unsafe.Add(a, _consts[28]))
	if a9 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, _consts[54]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc
	Fn11869(m, 0, 9244571, b+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	F = 25549620
	bX = *(*int32)(unsafe.Add(a, _consts[62]))
	bY = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn9438(m, j)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
d:
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if ce == 1 {
		goto E
	}
F:
	cg = Fn6314(m)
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
	bg = *(*int32)(unsafe.Add(a, _consts[54]))
	n = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	if n != 0 {
		o = n
		goto g
	}
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if bh != 0 {
		o = n
		goto g
	}
	c = e
	goto c
D:
	b2 = *(*int32)(unsafe.Add(a, _consts[54]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	b4 = m.T0[b3].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 1
	b6 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b6 != 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[54]))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b8
	b9 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b9
	Fn11869(m, 0, 9244663, b+48)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
E:
	cf = 1
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(cf)
	goto F
G:
	H = 2
	goto H
}
func Fn6945(m *base.Module, l0 int32, l1 int32) {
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
	aE = *(*int32)(unsafe.Add(a, _consts[28]))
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
	Fn10032(m, ay, cw, cx, l, l, l, l, l)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[28]))
	if az == 0 {
		goto h
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if cz&16 == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if cA == 25638008 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, _consts[28]))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	if cC == 25638340 {
		goto b
	}
	Fn9978(m)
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
	Fn11796(m, b)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn11459(m, C)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cJ - 1
i:
	cK = *(*int32)(unsafe.Add(a, _consts[28]))
	if cK == 0 {
		goto c
	}
b:
	m.G0 = b + 48
	return
r:
	D = 0
	Fn11869(m, D, 8922423, D)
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
	bR = Fn11432(m, bP, bQ, g+36, 8684339, 11, b+16, y, y, y)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
y:
	ad = *(*int32)(unsafe.Add(a, _consts[28]))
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
	f = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn11796(m, b+16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[68]))
	b7 = Fn9980(m, b6, 8586110, 0)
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
	S = *(*int32)(unsafe.Add(a, _consts[28]))
	if S != 0 {
		goto F
	}
G:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bj == 0 {
		goto e
	}
	bk = Fn11659(m, b+32)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn11796(m, b+32)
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
	X = *(*int32)(unsafe.Add(a, _consts[28]))
	if X == W {
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bz&16 == 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if bA == 25638008 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, _consts[28]))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if bC == 25638340 {
		goto b
	}
	Fn9978(m)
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
	ba = Fn11432(m, a8, a9, w+R, 8684355, 11, b+R, x, x, x)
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
	Fn11207(m, c)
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
	Fn10032(m, P, a1, a2, b+32, p, p, p, p)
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
	Fn11207(m, c)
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
	E = *(*int32)(unsafe.Add(a, _consts[28]))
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
	if aK == 25638008 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, _consts[28]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if aM == 25638340 {
		goto b
	}
	Fn9978(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto S
Q:
	Fn11591(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto n
P:
	Fn11591(m, c)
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
	if bd == 25638008 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, _consts[28]))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if base.B2i32(bf == 25638340) == 0 {
		goto T
	}
o:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bg+bh*40)+28)) = 0
	goto b
T:
	Fn9978(m)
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
	Fn10032(m, V, bu, bv, i, i, i, i, i)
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
	Fn10032(m, Z, bE, bF, j, j, j, j, j)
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
	Fn10032(m, ac, bM, bN, b+16, q, q, q, q)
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
	if bU == 25638008 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, _consts[28]))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if bW == 25638340 {
		goto b
	}
	Fn9978(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn11796(m, b+16)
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
	ca = Fn9486(m, al, am+80)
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
	Fn10032(m, av, cn, co, k, k, k, k, k)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[28]))
	if aw == 0 {
		goto c
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if cq&16 == 0 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if cr == 25638008 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, _consts[28]))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	if ct == 25638340 {
		goto b
	}
	Fn9978(m)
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
func Fn7179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, S, T, a3, U, V, a4, b, W, X, Y, Z, a5, p, a6, aa int32
	var a7, a8, ab, d, ac, ad, w, a9, ba, i, ae, af, ag, ah, ai, bb int32
	var aj, ak, bc, bd, be, bf, al, am, bg, an, x, ao, e, bh, bi, bj int32
	var ap, aq, j, ar, as, at, bk, au, av, aw, bl, bm, bn, bo, bp, ax int32
	var k, q, bq, br, f, ay, az, y, bs, bt, bu, l, aA, aB, aC, aD int32
	var bv, bw, bx, by, aE, bz, z, aF, g, aG, bA, bB, bC, aH, aI, n int32
	var aJ, aK, bD, bE, s, t, bF, bG, B, bH, aL, C, D, E, aM, aN int32
	var aO, F, aP, G, bI, bJ, bK, bL, aQ, bM, aR, c, A, aS, bN, bO int32
	var bP, aT, aU, o, aV, r, aW, bQ, u, v, bR, bS, H, bT, aX, I int32
	var J, K, aY, aZ, a0, L, a1, N, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, a2, b3, b4, O, P, Q, R, b5 int32
	var b6, b7, b8, b9 float64
	h = 0
	S = 2
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T&-2 != S {
		goto p
	}
	V = 9
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a4 != 7 {
		goto q
	}
	b = l0 + 48
	if T == 2 {
		goto g
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W == 3 {
		goto r
	}
	if W == 2 {
		goto g
	}
	X = 3
	Y = l0 + 80
	Z = Fn9545(m, Y, X)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	switch Z {
	case 0:
		goto g
	default:
	case 2:
		O = Y
		P = X
		Q = Z
		R = V
		goto h
	}
r:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a6 == 4 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if am == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)+16))
	an = am
	x = 0
	ao = h
	e = bg
t:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bh&4 != 0 {
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = bj
	aq = x
	j = bi
	ar = e + 24
v:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch as {
	case 0:
		goto i
	default:
		au = e
		av = as
	case 10:
		goto w
	}
x:
	aw = av & 255
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aw != bl {
		goto i
	}
	if 4 <= uint32(aw) {
		goto y
	}
z:
	if l2 == 0 {
		goto A
	}
	if j != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	return
h:
	Fn9525(m, R, P, 0, Q, O)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto c
	}
	return
p:
	Fn9524(m, 2, 3)
	a = m.M
	a3 = m.ExcPending
	if a3 == 0 {
		U = 0
		O = U
		P = U
		Q = h
		R = 1
		goto h
	}
c:
	return
q:
	O = l0 - -64
	P = S
	Q = 6
	R = V
	goto h
l:
	if l2 == 0 {
		goto C
	}
	if l != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bq - 4 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	}
	if q == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aR = q
	c = bM
	A = h
	aS = h
G:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bN&4 != 0 {
		goto H
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = bP
	aU = A
	o = bO
	aV = c + 24
I:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 0 {
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aW != 4 {
		goto J
	}
	if r == 4 {
		goto K
	}
	if r == 5 {
		goto L
	}
j:
	bZ = Fn11676(m, b, c)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	if bZ != 0 {
		goto b
	}
d:
	if l2 == 0 {
		goto M
	}
	if o != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT
	return
s:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aa == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ab = 0
	d = a8
	ac = ab
	ad = aa
	w = ab
O:
	if a7&4 != 0 {
		goto P
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = a9
	ae = ba
	af = w
	ag = d + 24
Q:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch ah {
	case 0:
		goto k
	default:
		aj = d
		ak = ah
	case 10:
		goto R
	}
S:
	if ak&255 != 4 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aj)))
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bc != bd {
		goto k
	}
	if l2 == 0 {
		goto T
	}
	if i != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	return
P:
	i = ac
	ae = w
	af = w + 1
	ag = d + 16
	goto Q
k:
	al = ad - 1
	if al != 0 {
		d = ag
		ac = i
		ad = al
		w = af
		goto O
	}
	goto a
R:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	aj = ai + 8
	ak = bb
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
U:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	be = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if be&64 == 0 {
		bf = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = bf + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
u:
	ap = x
	aq = x + 1
	j = ao
	ar = e + 16
	goto v
i:
	ax = an - 1
	if ax != 0 {
		an = ax
		x = aq
		ao = j
		e = ar
		goto t
	}
	goto a
w:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	au = at + 8
	av = bk
	goto x
y:
	bm = Fn11682(m, b, au)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	if bm == 0 {
		goto i
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bo&64 == 0 {
		bp = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
F:
	if q == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	z = h
	aF = q
	g = bz
	aG = h
V:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bA&4 != 0 {
		goto W
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aH = bC
	aI = z
	n = bB
	aJ = g + 24
X:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aK != 6 {
		goto Y
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == t {
		goto e
	}
	bF = int32(*(*int8)(unsafe.Add(a, uint32(s)+16)))
	if bF <= 57 {
		goto Z
	}
aa:
	B = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if B != bH {
		goto f
	}
	aL = 16
	C = 0
	if B == C {
		G = C
		goto m
	}
	D = s + aL
	E = t + aL
	aM = B
ab:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aN == aO {
		goto ac
	}
	G = aN - aO
m:
	if G == 0 {
		goto e
	}
f:
	aQ = aF - 1
	if aQ != 0 {
		z = aI
		aF = aQ
		g = aJ
		aG = n
		goto V
	}
	goto a
E:
	if q == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f = br
	ay = h
	az = q
	y = 0
ad:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bs&4 != 0 {
		goto ae
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = bt
	aA = bu
	aB = y
	aC = f + 24
af:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aD != 4 {
		goto ag
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if bx == by {
		goto l
	}
n:
	aE = az - 1
	if aE != 0 {
		f = aC
		ay = l
		az = aE
		y = aB
		goto ad
	}
	goto a
ae:
	l = ay
	aA = y
	aB = y + 1
	aC = f + 16
	goto af
ag:
	if aD == 0 {
		goto n
	}
	bv = Fn11676(m, b, f)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	if bv != 0 {
		goto n
	}
	goto l
W:
	aH = z
	aI = z + 1
	n = aG
	aJ = g + 16
	goto X
e:
	if l2 == 0 {
		goto ah
	}
	if n != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aH
	return
Y:
	if aK == 0 {
		goto f
	}
	bD = Fn11676(m, b, g)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	if bD != 0 {
		goto f
	}
	goto e
aj:
	bI = Fn11707(m, s, t)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	if bI == 0 {
		goto f
	}
	goto e
Z:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(t)+16)))
	if bG < 58 {
		goto aj
	}
	goto aa
ac:
	F = 1
	aP = aM - F
	if aP != 0 {
		D = D + F
		E = E + F
		aM = aP
		goto ab
	}
	G = C
	goto m
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
ai:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bK&64 == 0 {
		bL = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = bL + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
H:
	aT = A
	aU = A + 1
	o = aS
	aV = c + 16
	goto I
b:
	a2 = aR - 1
	if a2 != 0 {
		aR = a2
		c = aV
		A = aU
		aS = o
		goto G
	}
	goto a
ak:
	b8 = *(*float64)(unsafe.Add(a, uint32(b)))
	b9 = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(b8, b9) != 0 {
		goto d
	}
	goto b
K:
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if bX == bY {
		goto d
	}
	goto b
L:
	b7 = *(*float64)(unsafe.Add(a, uint32(c)))
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(b7, base.F64_convert_i32_s(bW)) != 0 {
		goto b
	}
	goto d
al:
	if r != 6 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == v {
		goto d
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(u)+16)))
	if bR <= 57 {
		goto am
	}
an:
	H = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if H != bT {
		goto b
	}
	aX = 16
	I = 0
	if H == I {
		N = I
		goto o
	}
	J = u + aX
	K = v + aX
	aY = H
ao:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aZ == a0 {
		goto ap
	}
	N = aZ - a0
o:
	if N == 0 {
		goto d
	}
	goto b
aq:
	if r == 5 {
		goto ak
	}
	if r != 4 {
		goto j
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(b6, base.F64_convert_i32_s(bQ)) != 0 {
		goto d
	}
	goto b
J:
	switch aW - 5 {
	case 0:
		goto aq
	case 1:
		goto al
	default:
		goto j
	}
ar:
	bU = Fn11707(m, u, v)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	if bU != 0 {
		goto d
	}
	goto b
am:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(v)+16)))
	if bS < 58 {
		goto ar
	}
	goto an
ap:
	L = 1
	a1 = aY - L
	if a1 != 0 {
		J = J + L
		K = K + L
		aY = a1
		goto ao
	}
	N = I
	goto o
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if b1&64 == 0 {
		b2 = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = b2 + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if b3&64 == 0 {
		b4 = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = b4 + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn7520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, a2, b, ae, a3, a4, af, a5, t, a6, a7, i, a8, u, v, w int32
	var x, ag, ah, a9, ba, bb, ai, bc, y, aj, ak, al, am, bd, z, an int32
	var be, bf, e, bg, bh, A, bi, ao, ap, B, C, aq, bj, ar, bk, as int32
	var D, at, E, k, au, av, aw, bl, bm, bn, bo, l, c, bp, bq, br int32
	var bs, bt, j, bu, n, bv, bw, bx, by, bz, bA, bB, bC, ax, bD, F int32
	var bE, ay, bF, az, bG, bH, aA, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, aB, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, G int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var aC, aD, H, o, aE, I, p, g, aF, aG, J, cl, K, cm, aH, aI int32
	var cn, aJ, L, aK, aL, N, co, O, P, Q, R, aM, aN, cp, cq, cr int32
	var cs, aO, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, aP, cD, q, cE int32
	var S, r, aQ, T, s, h, aR, aS, U, cF, V, cG, aT, aU, cH, aV int32
	var W, aW, aX, X, cI, Y, Z, aa, ab, aY, aZ, cJ, cK, a0, cL, cM int32
	var cN, ac, cO, cP, a1, cQ, cR, ad, cS, cT, cU, cV, f int32
	_, _, _, _, _, _, _, _, _ = bG, bS, ca, cd, cf, ch, cr, cM, cU
	d = 0
	a2 = m.G0
	b = a2 - 624
	m.G0 = b
	ae = 8625294
	if l3 == d {
		i = d
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a4 = Fn27955(m, ae)
	a = m.M
	af = Fn11250(m, a3, ae, a4)
	a = m.M
	if af == 0 {
		i = d
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	t = Fn11250(m, a5, 8512771, 16)
	a = m.M
	if t == 0 {
		i = d
		goto d
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	switch a6 - 1 {
	case 0:
		i = d
		goto d
	default:
		u = d
	case 5:
		goto z
	}
A:
	if u == 0 {
		goto B
	}
	bf = Fn27955(m, l1)
	a = m.M
	e = Fn8075(m, u, l1, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bh == 0 {
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A == 0 {
		k = d
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bi != 4 {
		k = d
		goto l
	}
	ao = A + 16
	ap = 8522704
	if ao == ap {
		goto D
	}
	B = ao
	C = ap
	aq = 4
E:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[46]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[46]))))
	if ar == as {
		goto F
	}
	E = ar - as
m:
	k = base.B2i32(E == 0)
l:
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if au == 0 {
		goto G
	}
	aw = au
H:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = Fn11843(m, b+108, 0, 8952268, b+96)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	l = 0
	c = Fn9276(m, bo, bm, 8, 2, l, l, l3, l, l)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9438(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if c != 0 {
		goto I
	}
J:
	Fn8076(m, e)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	f = d
c:
	m.G0 = b + 624
	return f
d:
	a8 = Fn8074(m, i)
	a = m.M
	u = a8
	goto A
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	i = a7
	goto d
B:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[27]))
	if w == v {
		z = v
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ag == 1 {
		am = x
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+24)))
	if a9&252 == 204 {
		goto K
	}
	y = x
	aj = ag
L:
	switch aj - 1 {
	case 0:
		am = y
		goto o
	case 1:
		goto M
	default:
		z = v
	}
n:
	an = z
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	Fn11873(m, 8646170, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	f = d
	goto c
o:
	bd = *(*int32)(unsafe.Add(a, uint32(am)+8))
	z = bd + 16
	goto n
M:
	ak = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ak != 0 {
		goto O
	}
	al = 8675452
P:
	an = al
	goto N
K:
	ba = *(*int32)(unsafe.Add(a, _consts[29]))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ba+bb<<2)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	y = ai
	aj = bc
	goto L
O:
	al = ak + 16
	goto P
a:
	return 0
C:
	if l5 == 0 {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	f = d
	goto c
D:
	E = 0
	goto m
Q:
	E = 0
	goto m
F:
	D = 1
	at = aq - D
	if at != 0 {
		B = B + D
		C = C + D
		aq = at
		goto E
	}
	goto Q
G:
	av = 21
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = av
	aw = av
	goto H
b:
	Fn8076(m, e)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn9230(m, c, 3)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	f = 0
	goto c
p:
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if H != 0 {
		goto R
	}
	cr = Fn9240(m, c, 9349561, 16)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
S:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(aO)
	ct = Fn9244(m, c, b+112, 511, aO)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		goto b
	}
T:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if 9 < uint32((cv-48)&255) {
		goto g
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if 9 < uint32((cw-48)&255) {
		goto g
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	if 9 < uint32((cx-48)&255) {
		goto g
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if cy == 32 {
		goto U
	}
g:
	cz = Fn9244(m, c, b+112, 511, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto T
	}
	goto b
V:
	cd = Fn9240(m, c, 9350676, 8)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = Fn7522(m, c, b+112)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn9240(m, c, 9350426, 8)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn7522(m, c, b+112)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aC = G
	aD = base.B2i32(G != 0) | base.B2i32(uint32(cj-200) < 100)
	goto p
I:
	Fn9265(m, c, l3)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if l3 == 0 {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bt == 0 {
		goto q
	}
	j = 0
	Fn9234(m, l3, 2, j, j, j, j, j)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
q:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(n)
	bv = Fn9244(m, c, b+112, 511, n)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		F = n
		goto r
	}
W:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if 9 < uint32((bx-48)&255) {
		goto h
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if 9 < uint32((by-48)&255) {
		goto h
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	if 9 < uint32((bz-48)&255) {
		goto h
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if bA == 32 {
		goto X
	}
h:
	bB = Fn9244(m, c, b+112, 511, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto W
	}
	F = n
r:
	if l3 == 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bE == 0 {
		goto b
	}
	ay = 0
	Fn9234(m, l3, 9, 2, b+112, F, ay, ay)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
Y:
	az = 0
	if k == az {
		aC = d
		aD = az
		goto p
	}
	bG = Fn9240(m, c, 9350415, 10)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(aA)
	bI = Fn9244(m, c, b+112, 511, aA)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto s
	}
Z:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if 9 < uint32((bK-48)&255) {
		goto i
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if 9 < uint32((bL-48)&255) {
		goto i
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	if 9 < uint32((bM-48)&255) {
		goto i
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if bN == 32 {
		goto aa
	}
i:
	bO = Fn9244(m, c, b+112, 511, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto Z
	}
s:
	bS = Fn9240(m, c, 9350451, 10)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(aB)
	bU = Fn9244(m, c, b+112, 511, aB)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto t
	}
ab:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if 9 < uint32((bW-48)&255) {
		goto j
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if 9 < uint32((bX-48)&255) {
		goto j
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	if 9 < uint32((bY-48)&255) {
		goto j
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if bZ == 32 {
		goto ac
	}
j:
	b0 = Fn9244(m, c, b+112, 511, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		goto ab
	}
t:
	Fn9217(m, l0, l3, l2, 56, 9224109, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
X:
	ax = Fn27940(m, b+112, 0, 10)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if 4294967195 < uint32(ax-300) {
		goto Y
	}
	F = ax
	goto r
u:
	b5 = Fn9277(m, c, 57, 0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if 0 <= b5 {
		goto ad
	}
ae:
	Fn9217(m, l0, l3, l2, 56, 8853939, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn9230(m, c, 3)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto J
aa:
	bQ = Fn27940(m, b+112, 0, 10)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 234 {
		G = d
		goto u
	}
	goto s
ac:
	b2 = Fn27940(m, b+112, 0, 10)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 334 {
		G = c
		goto u
	}
	goto t
ad:
	b7 = Fn9278(m, c, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if 0 <= b7 {
		goto V
	}
	goto ae
R:
	o = H + 16
	aE = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aE != 0 {
		goto af
	}
	N = o
ag:
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(co)
	O = N - o
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = O
	if O == 0 {
		goto v
	}
	Q = P + 16
	R = Q
ah:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if base.B2i32(aM == 127)|base.B2i32(uint32(aM) < 32) == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn9217(m, l0, l3, l2, 66, 8566430, b+80)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
af:
	I = aE
	p = o
	g = o
aj:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aG = I - 1
	if uint32(aG) < 2 {
		goto e
	}
	if aF != 37 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cl = Fn27805(m, J)
	a = m.M
	if cl == 0 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	cm = Fn27805(m, K)
	a = m.M
	if cm == 0 {
		goto e
	}
	aH = 6
	aI = 9
	cn = int32(uint32(K)>>(uint(aH)%32))*aI + (K&15 | (int32(uint32(J)>>(uint(aH)%32))*aI+J)<<4)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cn)
	aJ = g + 2
	L = I - 3
ak:
	aK = 1
	aL = p + aK
	if L != 0 {
		I = L
		p = aL
		g = aJ + aK
		goto aj
	}
	N = aL
	goto ag
e:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aF)
	aJ = g
	L = aG
	goto ak
v:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9247(m, c, 9350322, b - -64)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto S
ai:
	aN = R + 1
	if uint32(aN) < uint32(Q+O) {
		R = aN
		goto ah
	}
	goto v
U:
	cB = Fn27940(m, b+112, 0, 10)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aP = cB - 300
	if uint32(aP) <= 99 {
		goto al
	}
	if uint32(aP) < 4294967196 {
		goto b
	}
k:
	if l6 != 0 {
		goto am
	}
an:
	if l7 != 0 {
		goto ao
	}
ap:
	if l4 != 0 {
		goto aq
	}
ar:
	if l5 != 0 {
		goto as
	}
at:
	f = c
	goto c
al:
	if l3 == 0 {
		goto w
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cD == 0 {
		goto w
	}
	q = 0
	Fn9234(m, l3, 3, q, b+112, q, q, q)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
w:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S != 0 {
		goto au
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[69]))
	if a0 != 0 {
		goto av
	}
	cM = Fn9240(m, c, 9349544, 16)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
x:
	ac = Fn7522(m, c, b+112)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if uint32(ac-300) <= 4294967195 {
		goto aw
	}
	if l3 == 0 {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cR == 0 {
		goto k
	}
	ad = 0
	Fn9234(m, l3, 10, ad, b+112, ac, ad, ad)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto k
au:
	r = S + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if aQ != 0 {
		goto ax
	}
	X = r
ay:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cI)
	Y = X - r
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = Y
	if Y == 0 {
		goto y
	}
	aa = Z + 16
	ab = aa
az:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if base.B2i32(aY == 127)|base.B2i32(uint32(aY) < 32) == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9217(m, l0, l3, l2, 66, 8568313, b+48)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
ax:
	T = aQ
	s = r
	h = r
aB:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aS = T - 1
	if uint32(aS) < 2 {
		goto f
	}
	if aR != 37 {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	cF = Fn27805(m, U)
	a = m.M
	if cF == 0 {
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	cG = Fn27805(m, V)
	a = m.M
	if cG == 0 {
		goto f
	}
	aT = 6
	aU = 9
	cH = int32(uint32(V)>>(uint(aT)%32))*aU + (V&15 | (int32(uint32(U)>>(uint(aT)%32))*aU+U)<<4)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(cH)
	aV = h + 2
	W = T - 3
aC:
	aW = 1
	aX = s + aW
	if W != 0 {
		T = W
		s = aX
		h = aV + aW
		goto aB
	}
	X = aX
	goto ay
f:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aR)
	aV = h
	W = aS
	goto aC
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	Fn9247(m, c, 9350300, b+32)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto x
aA:
	aZ = ab + 1
	if uint32(aZ) < uint32(aa+Y) {
		ab = aZ
		goto az
	}
	goto y
av:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	Fn9247(m, c, 9350300, b+16)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto x
aw:
	if l3 == 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cP == 0 {
		goto b
	}
	a1 = 0
	Fn9234(m, l3, 10, 2, b+112, ac, a1, a1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(l6))) = k
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(l7))) = aD
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aC
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	goto at
}
func Fn8268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ak = Fn8265(m, b, l1, l2, c)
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
	Fn8267(m, bC, c)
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
	Fn8267(m, l0, f)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	w = J
	goto f
n:
	f = 25489312
	goto j
o:
	c = 25489312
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
	Fn8267(m, aq, c)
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
	am = *(*int32)(unsafe.Add(a, _consts[70]))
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
	al = Fn8261(m, b, d+1, l2, c)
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
	ai = Fn8266(m, b, l1+1, l2, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	aj = Fn8265(m, b, ai, l2, c)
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
	ag = Fn8260(m, b, l1, l2, c)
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
	ah = Fn8261(m, b, ag, l2, c)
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
	af = Fn8261(m, b, l1+1, l2, c)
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
	aa = *(*int32)(unsafe.Add(a, _consts[70]))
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
	ae = Fn8265(m, b, d, l2, c)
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
	Z = Fn8265(m, b, g, l2, c)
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
	I = Fn8262(m, b, P, l2, c)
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
	aM = Fn8263(m, b, aL, d, c)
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
	aO = Fn8263(m, b, P, I, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto i
	}
	R = Fn8264(m, b, I, l2, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	S = Fn8265(m, b, R, l2, c)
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
	N = Fn8260(m, b, d, l2, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	O = Fn8261(m, b, N, l2, c)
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
	a9 = Fn8266(m, b, d+2, l2, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Y = a9
	goto X
V:
	T = Fn8272(m, b, h, l2, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if T == 0 {
		g = 0
		goto d
	}
	i = Fn8262(m, b, T, l2, c)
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
	B = *(*int32)(unsafe.Add(a, _consts[70]))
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
	k = Fn8262(m, b, y, l2, c)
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
	Fn8267(m, a7, c)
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
func Fn10982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aY, e, aZ, a0, Q, R, a1, a2, r, a3, a4, S, a5, a6, s, a7 int32
	var T, a8, U, a9, ba, bb, bc, bd, c, h, V, t, be, bf, u, bg int32
	var bh, bi, g, W, bj, bk, X, bl, bm, v, bn, Y, bo, Z, bp, bq int32
	var br, d, bs, aa, ab, w, x, ac, bt, ad, bu, ae, y, af, z, bv int32
	var ag, i, bw, bx, ah, by, bz, A, bA, ai, bB, aj, bC, bD, bE, ak int32
	var bF, al, am, bG, bH, j, an, bI, bJ, B, C, bK, ao, D, ap, k int32
	var l, bL, aq, bM, bN, ar, E, as, F, n, b, bO, at, au, av, bP int32
	var bQ, bR, aw, ax, ay, az, aA, bS, bT, bU, aB, bV, bW, G, bX, aC int32
	var bY, aD, bZ, b0, b1, H, b2, b3, b4, aE, b5, b6, I, b7, aF, b8 int32
	var aG, b9, ca, cb, J, cc, cd, ce, cf, cg, ch, ci, cj, o, ck, cl int32
	var cm, cn, co, aH, cp, cq, K, cr, aI, cs, aJ, ct, cu, cv, cw, aK int32
	var cx, cy, L, cz, aL, cA, aM, cB, cC, cD, cE, cF, cG, cH, cI, aN int32
	var cJ, cK, N, cL, aO, cM, aP, cN, cO, cP, cQ, cR, cS, aQ, cT, cU int32
	var O, cV, aR, cW, aS, cX, cY, cZ, p, c0, c1, q, aT, aU, aV, c2 int32
	var c3, c4, c5, P, c6, aW, c7, aX, c8, c9, f int32
	_ = bI
	aY = m.G0
	e = aY - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(aZ+a0)))
	if Q == 0 {
		goto y
	}
	c = Q
z:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if V&6 != 0 {
		goto A
	}
	u = l0 + h
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	switch bg {
	case 0:
		goto B
	default:
		g = u
	case 10:
		goto C
	}
c:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if W != 6 {
		goto D
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bs != 5 {
		goto p
	}
	aa = d + 16
	ab = 8513853
	if aa == ab {
		goto E
	}
	w = aa
	x = ab
	ac = 5
F:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[46]))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[46]))))
	if ad == ae {
		goto G
	}
	z = ad - ae
q:
	if z != 0 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = l0 + bv
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ag))) = i
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bw&64 != 0 {
		goto H
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bx + 1
	ah = 262
I:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ah
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if by&6 == 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + bz
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bA == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bB - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn11795(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
e:
	f = l1 + 28
b:
	m.G0 = e + 48
	return f
y:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(R)))
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	r = Fn10048(m, a1, a2, 512)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if r == 0 {
		goto J
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(bc+bd))) = r
	c = r
	goto z
a:
	return 0
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l0+a4)+8)) = S
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a5&6 == S {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if a7 == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
f:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bb
	goto b
A:
	if V == 2 {
		goto K
	}
	t = l0 + h
	be = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if be != 10 {
		g = t
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	g = bf + 8
	goto c
K:
	g = l0 + h
	goto c
C:
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	g = bi + 8
	goto c
B:
	Fn10097(m, h, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	g = 25636024
	goto c
D:
	Fn10063(m, W)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bk)+8)) = X
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bl&6 == X {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + bm
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if bn == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	bo = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bo - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn11795(m, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
g:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = br
	goto b
p:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if bE&1 == 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if ak == 0 {
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*int32)(unsafe.Add(a, uint32(bF+ak)))
	if al != 0 {
		goto L
	}
M:
	bG = Fn9563(m, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	j = bG
s:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if an == 0 {
		goto N
	}
	B = an
O:
	C = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(C+(bK|B)<<2)))
	if ao == -1 {
		goto P
	}
	D = ao + C
	ap = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ap == d {
		F = D
		goto t
	}
	k = D
	l = ap
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bL != B {
		goto h
	}
	if l == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aq != bM {
		goto h
	}
	bN = Fn27942(m, l+16, d+16, aq)
	a = m.M
	if bN == 0 {
		F = k
		goto t
	}
h:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ar == -1 {
		goto R
	}
	E = ar + C
	as = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if as != d {
		k = E
		l = as
		goto Q
	}
	F = E
t:
	n = F
u:
	if n != 0 {
		goto S
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ
	Fn11869(m, 0, 9030561, e)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cS)+8)) = aQ
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cT&6 == aQ {
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = l0 + cU
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if cV == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(O)))
	cW = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cW - 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	if aS != 0 {
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	Fn11795(m, cX)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cZ
	goto b
E:
	z = 0
	goto q
T:
	z = 0
	goto q
G:
	y = 1
	af = ac - y
	if af != 0 {
		w = w + y
		x = x + y
		ac = af
		goto F
	}
	goto T
H:
	ah = 6
	goto I
r:
	j = c + 132
	goto s
L:
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if am != 0 {
		j = am
		goto s
	}
	goto M
v:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + c1
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if aT&65280 == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aU&15 != 8 {
		goto U
	}
	aV = 0
V:
	if aV == 0 {
		goto W
	}
	Fn11800(m, q)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
w:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if c4&6 == 0 {
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = l0 + c5
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if c6 == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	if aX != 0 {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn11795(m, c8)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
j:
	f = l1 + 28
	goto b
N:
	bI = Fn11765(m, d)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = bJ
	goto O
P:
	n = 0
	goto u
R:
	n = 0
	goto u
S:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	au = 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if av&au != 0 {
		goto X
	}
	if av&4 != 0 {
		goto Y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bR = Fn11567(m, bQ, at)
	a = m.M
	aw = bR
Z:
	ax = aw
aa:
	if ax == 0 {
		goto ab
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if H&2 != 0 {
		goto ac
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J&2048 == 0 {
		o = H
		goto x
	}
	if J&16 != 0 {
		o = H
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if cd == 2 {
		goto ad
	}
ae:
	Fn10077(m, b, d)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if cg == 2 {
		goto af
	}
ag:
	ci = *(*int32)(unsafe.Add(a, _consts[28]))
	if ci != 0 {
		goto ah
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = cj
x:
	if o&268435456 == 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if ck == 0 {
		goto d
	}
	if o&4096 != 0 {
		goto d
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cl != 2 {
		goto d
	}
	cm = Fn9565(m, c)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != -1 {
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(l0+co)+8)) = aH
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cp&6 == aH {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + cq
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if cr == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	cs = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cs - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn11795(m, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
k:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cv
	goto b
X:
	aw = au
	goto Z
Y:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = base.B2i32(bP == at)
	goto aa
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ay&4 != 0 {
		goto ai
	}
	az = 8905830
aj:
	if ay&1 != 0 {
		goto ak
	}
	aA = az
al:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bS
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aA
	Fn11869(m, 0, 9030427, e+32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bU)+8)) = aB
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bV&6 == aB {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if bX == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	bY = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bY - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn11795(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
l:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = b1
	goto b
ai:
	az = 8788201
	goto aj
ak:
	aA = 8968932
	goto al
ac:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b2
	Fn11869(m, 0, 8401112, e+16)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0+b4)+8)) = aE
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if b5&6 == aE {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if b7 == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	Fn11795(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
m:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cb
	goto b
d:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cE != 11 {
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cG = Fn9564(m, b, d, cF)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cI)+8)) = aN
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cJ&6 == aN {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cK
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cL == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	cM = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cM - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn11795(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
n:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cP
	goto b
ah:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cw)+8)) = aK
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cx&6 == aK {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + cy
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if cz == 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	cA = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cA - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn11795(m, cB)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
o:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cD
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J | 16
	goto ae
af:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ch & -17
	goto ag
U:
	aV = aU & 128
	goto V
W:
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c2 + 1
	goto w
}
func Fn11858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	x = *(*int32)(unsafe.Add(a, _consts[71]))
	if x != 0 {
		goto n
	}
	d = l0 & 30719
	h = l0 & 4437
	if h == 0 {
		goto o
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	n = *(*int32)(unsafe.Add(a, _consts[38]))
	if n != 0 {
		goto p
	}
	if l&1 == 0 {
		i = c
		j = c
		goto e
	}
j:
	e = Fn9458(m)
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
	B = *(*int32)(unsafe.Add(a, _consts[37]))
	C = *(*int32)(unsafe.Add(a, _consts[38]))
	D = C + 1
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(f) < uint32(D) {
		goto u
	}
	F = B
	q = C
v:
	*(*int32)(unsafe.Add(a, _consts[38])) = D
	*(*int32)(unsafe.Add(a, uint32(F+q<<2))) = e
	if h == 0 {
		goto c
	}
	i = q
	j = f
e:
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if ao == 1 {
		goto w
	}
x:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = G
	r = *(*int32)(unsafe.Add(a, _consts[28]))
	if r == G {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	if aq == 2 {
		goto k
	}
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[27]))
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
	au = Fn9976(m, r, 2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = 0
b:
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if aC == 1 {
		goto B
	}
C:
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if aE == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, _consts[78]))
	if aF&d == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, _consts[79]))
	if aG == 0 {
		goto D
	}
l:
	aH = *(*int32)(unsafe.Add(a, _consts[80]))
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
	w = *(*int32)(unsafe.Add(a, _consts[27]))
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
	*(*int32)(unsafe.Add(a, _consts[81])) = 255
c:
	m.G0 = b + 112
	return
n:
	*(*int32)(unsafe.Add(a, _consts[71])) = x + 1
	goto c
o:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if ae != 0 {
		goto j
	}
	i = c
	j = c
	goto e
p:
	o = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = o
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(o)
	af = 25636528
	y = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = o
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	A = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn11859(m, n, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = A
	*(*int32)(unsafe.Add(a, _consts[73])) = z
	*(*int32)(unsafe.Add(a, _consts[38])) = n
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(l)
	*(*int32)(unsafe.Add(a, _consts[78])) = y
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
	E = Fn9486(m, B, p<<2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = p
	*(*int32)(unsafe.Add(a, _consts[37])) = E
	an = *(*int32)(unsafe.Add(a, _consts[38]))
	F = E
	q = an
	goto v
E:
	p = int32(uint32(f)>>1) + f
	goto F
w:
	Fn11796(m, 25636296)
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
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if ay&1 == 0 {
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if az&1 == 0 {
		goto b
	}
	L = 0
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	Fn9800(m, 25636296, L, aA<<1&2, L)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
G:
	aw = Fn9976(m, r, 2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	*(*int32)(unsafe.Add(a, _consts[28])) = 0
	goto b
H:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+24)))
	if at != 149 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[84]))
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
	Fn11608(m, d, l1, l2, l3)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[80]))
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
	aP = 25636544
	aQ = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	bm = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	P = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if P != 1 {
		goto K
	}
	aR = 25635600
	aS = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = 0
	Q = *(*int32)(unsafe.Add(a, _consts[88]))
	if Q != 0 {
		goto L
	}
	R = c
	Z = k
M:
	S = *(*int32)(unsafe.Add(a, _consts[89]))
	if S != 0 {
		goto N
	}
	T = c
	aa = k
O:
	aV = 0
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(aV)
	t = S
	u = Q
	U = aS
	V = R
	W = T
	ab = Z
	ac = aa
P:
	aW = 25637276
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	v = 0
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(v)
	aY = 25637280
	bp = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, _consts[38])) = 0
	aZ = 25637288
	a0 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = v
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	a1 = Fn10029(m, v, b+16, b+32, 4, b+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(aX)
	bq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, _consts[38])) = bq
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[37])) = a3
	if a1 == 0 {
		goto Q
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[28]))
	if a8 != 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[80]))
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
	Fn11796(m, b+80)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn11796(m, b - -64)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if bg == 0 {
		goto T
	}
	Fn11796(m, b+16)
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
	bn = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[91])) = 0
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	aT = *(*int32)(unsafe.Add(a, _consts[92]))
	R = aT
	Z = bn
	goto M
N:
	bo = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[94])) = 0
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	aU = *(*int32)(unsafe.Add(a, _consts[95]))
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
	Fn11796(m, b+32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto i
U:
	a5 = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[a5].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto V
R:
	*(*int32)(unsafe.Add(a, _consts[87])) = U
	if u != 0 {
		goto W
	}
X:
	if t != 0 {
		goto Y
	}
Z:
	bd = 1
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(bd)
	goto S
W:
	Fn11750(m, 25635584)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = ab
	*(*int32)(unsafe.Add(a, _consts[88])) = u
	*(*int32)(unsafe.Add(a, _consts[92])) = V
	goto X
Y:
	Fn11750(m, 25635876)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[93])) = ac
	*(*int32)(unsafe.Add(a, _consts[89])) = t
	*(*int32)(unsafe.Add(a, _consts[95])) = W
	goto Z
T:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, _consts[77])) = bh
	br = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[85])) = br
	goto g
}
func Fn12096(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	if l1 == 0 {
		goto a
	}
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0))) = l2
		return
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12784(m *base.Module, l0 int32) {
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
	bZ = *(*int32)(unsafe.Add(a, _consts[96]))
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
	Fn12789(m, l0, H, J, b7)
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
	Fn12790(m, l0, aW)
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
	cC = *(*int32)(unsafe.Add(a, _consts[96]))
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
	Fn12788(m, l0, D, bH, bJ, bK, bL)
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
	bV = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[bV].(func(*base.Module, int32))(m, aL)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	goto z
A:
	bX = *(*int32)(unsafe.Add(a, _consts[96]))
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
	cy = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[cy].(func(*base.Module, int32))(m, bs)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	goto Z
aa:
	cA = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[cA].(func(*base.Module, int32))(m, bt)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	goto s
	goto s
}
func Fn12819(m *base.Module, l0 int32) {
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
	Fn12822(m, l0)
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
	L = 9006197
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	l = 0
	ao = Fn12213(m, l, l, l, l, l, 14, J, 3, l, L, K, l, f-K, 9312576, e)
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
	Fn12202(m, v, v, v, 14, v)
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
	al = Fn12821(m, l0, C, ak, 6, D, D, D)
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
	ag = *(*int32)(unsafe.Add(a, _consts[97]))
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
	Fn12202(m, u, u, u, 14, u)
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
	Fn12787(m, l0, 9267626)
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
	Fn12822(m, l0)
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
	Q = 9258800
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Q
	n = 0
	as = Fn12213(m, n, n, n, n, n, 14, O, 3, n, Q, P, n, N-P, 9312576, e+32)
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
	Fn12202(m, w, w, w, 14, w)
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
	T = 9258782
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = T
	o = 0
	ax = Fn12213(m, o, o, o, o, o, 14, R, 3, o, T, S, o, E-S, 9312576, e+16)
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
	Fn12202(m, x, x, x, 14, x)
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
	X = 9258800
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = X
	p = 0
	aB = Fn12213(m, p, p, p, p, p, 14, V, 3, p, X, W, p, U-W, 9312576, e - -64)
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
	Fn12202(m, y, y, y, 14, y)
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
	ab = 9258782
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ab
	q = 0
	aG = Fn12213(m, q, q, q, q, q, 14, Z, 3, q, ab, aa, q, F-aa, 9312576, e+48)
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
	Fn12202(m, z, z, z, 14, z)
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
	a0 = Fn12821(m, l0, G, aZ, g, H, H, H)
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
	aS = Fn12821(m, l0, t, aR, 2, s, s, 0)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[97]))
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
	Fn12202(m, A, A, A, 14, A)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto d
N:
	ad = Fn12823(m, l0)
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
	ae = Fn12823(m, l0)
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
	aV = *(*int32)(unsafe.Add(a, _consts[97]))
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
	Fn12202(m, B, B, B, 14, B)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn13782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	j = Fn15744(m, W, 28, 8977024, 819)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if j != 0 {
		goto v
	}
	Fn14959(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	Fn14960(m, 8977024, 821, 8526581)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	B = 0
	Fn13931(m, l0, 80, 524303, B, B)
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
	Fn14959(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	Fn14960(m, 8977024, 832, 8526581)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	Y = 0
	Fn13931(m, l0, 50, 110, Y, Y)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
i:
	Fn15841(m, j, 8977024, 916)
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
	c = 23324880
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
	Fn14959(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	Fn14960(m, 8977024, 880, 8526581)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	ag = 0
	Fn13931(m, l0, 110, 217, ag, ag)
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
	Fn14959(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	Fn14960(m, 8977024, 845, 8526581)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	ah = 0
	Fn13931(m, l0, 47, 110, ah, ah)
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
	c = 23325960
	goto a
R:
	b = 29
	c = 23325924
	goto a
E:
	b = 27
	c = 23325852
	goto a
S:
	b = 26
	c = 23325816
	goto a
T:
	b = 25
	c = 23325780
	goto a
U:
	b = 24
	c = 23325744
	goto a
D:
	b = 23
	c = 23325708
	goto a
V:
	b = 22
	c = 23325672
	goto a
W:
	b = 21
	c = 23325636
	goto a
X:
	b = 20
	c = 23325600
	goto a
Y:
	b = 19
	c = 23325564
	goto a
Z:
	b = 18
	c = 23325528
	goto a
aa:
	b = 17
	c = 23325492
	goto a
ab:
	b = 16
	c = 23325456
	goto a
ac:
	b = 15
	c = 23325420
	goto a
ad:
	b = 14
	c = 23325384
	goto a
ae:
	b = 13
	c = 23325348
	goto a
af:
	b = 12
	c = 23325312
	goto a
ag:
	b = 11
	c = 23325276
	goto a
ah:
	b = 10
	c = 23325240
	goto a
ai:
	b = 9
	c = 23325204
	goto a
aj:
	b = 8
	c = 23325168
	goto a
ak:
	b = 7
	c = 23325132
	goto a
al:
	b = 6
	c = 23325096
	goto a
am:
	b = 5
	c = 23325060
	goto a
an:
	b = 4
	c = 23325024
	goto a
ao:
	b = 3
	c = 23324988
	goto a
ap:
	b = 2
	c = 23324952
	goto a
aq:
	b = 1
	c = 23324916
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
	c = 23325888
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
	am = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[98])))
	if am == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[99])))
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
func Fn14729(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, cR, cS, bi, cT, cU, cV, cW, cX, ai, cY, cZ, c0, bj, c1, aj int32
	var e, ak, c2, c3, H, al, am, bk, bl, c4, bm, c5, b, c6, c7, bn int32
	var c8, c9, c, da, bo, an, o, db, dc, dd, de, df, B, bp, d, dg int32
	var dh, di, dj, bq, br, bs, ao, dk, bt, T, dl, dm, dn, do, dp, dq int32
	var w, U, V, bu, bv, bw, bx, C, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, by, dE, dF, dG, bz, g, dH, bA, dI, dJ, ap int32
	var aq, ar, dK, bB, dL, as, W, bC, bD, bE, at, bF, bG, au, av, bH int32
	var bI, aw, ax, bJ, ay, az, bK, aA, aB, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, dM, aC, bT, bU, aD, bV, aE, aF, bW, aG, aH, bX, aI, aJ, bY int32
	var bZ, X, dN, dO, b0, p, b1, f, Y, dP, b2, dQ, dR, dS, dT, dU int32
	var dV, aK, dW, b3, b4, b5, dX, dY, dZ, Z, d0, aL, d1, d2, q, d3 int32
	var d4, d5, d6, b6, d7, d8, d9, ea, eb, ec, ed, ee, ef, aM, aN, aO int32
	var eg, b7, eh, aP, aa, b8, b9, ca, aQ, cb, cc, aR, aS, cd, ce, aT int32
	var aU, cf, aV, aW, cg, aX, aY, ch, ci, cj, ck, cl, cm, cn, co, ei int32
	var aZ, cp, cq, a0, cr, a1, a2, cs, a3, a4, ct, a5, a6, cu, cv, a7 int32
	var cw, ej, ek, el, s, em, en, x, eo, a8, t, ep, cx, eq, er, es int32
	var et, cy, eu, D, ev, ab, ew, ex, ey, cz, ez, eA, y, z, A, I int32
	var u, cA, cB, cC, cD, E, F, a9, ba, v, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, h, i, j, k, l, n, cN, J, K, L, N, O, P int32
	var Q, R, S, eB, eC, cO, eD, bb, bc, bd, be, bf, bg, bh, eE, G int32
	var ac, ad, ae, af, ag, ah, eF, eG, eH, eI, eJ, eK, eL, eM, cP, eN int32
	var eO, eP, cQ, eQ int32
	r = 0
	if l0 == r {
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch cU {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	Fn14959(m)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	Fn14960(m, 8988728, 864, 8516269)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cQ = 0
	Fn14961(m, 16, 115, cQ, cQ)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
z:
	return 0
w:
	Fn14959(m)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn14960(m, 8988728, 840, 8516269)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bi = 0
	Fn14961(m, 16, 124, bi, bi)
	a = m.M
	cT = m.ExcPending
	if cT == 0 {
		return 0
	}
a:
	return 0
y:
	aj = 523
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ak == 0 {
		v = aj
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if c2 == 0 {
		v = aj
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if c3 == 0 {
		v = aj
		goto c
	}
	H = 536
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if al == 0 {
		v = H
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		v = H
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if bk == 0 {
		v = H
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if bl == 0 {
		v = H
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if c4 == 0 {
		v = H
		goto c
	}
	bm = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(am)))
	b = Fn14349(m, bk, c5, bm)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if b == 0 {
		goto A
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	c = Fn14349(m, c8, c9, 0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c == 0 {
		goto B
	}
	an = 103
	o = 0
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = Fn16077(m, dc)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	switch dd - 406 {
	case 0:
		goto C
	case 1:
		goto D
	default:
		J = o
		K = 666
		L = o
		N = an
		O = r
		P = r
		Q = b
		R = c
		S = r
	}
h:
	Fn14959(m)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	Fn14960(m, 8988728, K, 8516328)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cO = 0
	Fn14961(m, 16, N, cO, cO)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	bb = J
	bc = L
	bd = O
	be = P
	bf = Q
	bg = R
	bh = S
l:
	Fn14786(m, bb)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	G = 0
	ac = bc
	ad = bd
	ae = be
	af = bf
	ag = bg
	ah = bh
i:
	Fn14786(m, ah)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	Fn14339(m, ac)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn14339(m, af)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	Fn14339(m, ag)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	Fn14787(m, ad)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	Fn14316(m, ae)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if G == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = 0
	return G
x:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cW = Fn16077(m, cV)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ai = Fn14667(m, cW)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if ai != 0 {
		*(*int32)(unsafe.Add(a, uint32(ai)+20)) = 1
		return ai
	}
	Fn14959(m)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn14960(m, 8988728, 848, 8516269)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bj = 0
	Fn14961(m, 16, 119, bj, bj)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	return 0
b:
	cN = 0
	J = h
	K = i
	L = j
	N = k
	O = cN
	P = cN
	Q = l
	R = n
	S = r
	goto h
m:
	h = cI
	i = cJ
	j = cM
	k = cK
	l = cL
	n = 0
	goto b
n:
	cH = 0
	cI = cE
	cJ = cF
	cK = cG
	cL = cH
	cM = cH
	goto m
c:
	cE = 0
	cF = v
	cG = 115
	goto n
A:
	cE = bm
	cF = 541
	cG = 524291
	goto n
B:
	bo = 0
	cI = bo
	cJ = 546
	cK = 524291
	cL = b
	cM = bo
	goto m
j:
	h = o
	i = a9
	j = 0
	k = ba
	l = b
	n = c
	goto b
f:
	h = 0
	i = E
	j = d
	k = F
	l = b
	n = c
	goto b
o:
	cD = 0
	bb = cA
	bc = cB
	bd = cD
	be = cD
	bf = b
	bg = c
	bh = cC
	goto l
d:
	cA = u
	cB = d
	cC = 0
	goto o
p:
	cA = f
	cB = p
	cC = 0
	goto o
g:
	h = f
	i = I
	j = p
	k = 115
	l = b
	n = c
	goto b
e:
	J = f
	K = y
	L = p
	N = z
	O = q
	P = 0
	Q = b
	R = A
	S = r
	goto h
q:
	y = 722
	z = 122
	A = c
	goto e
r:
	em = Fn14793(m, f, q, b, s)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em == 0 {
		goto F
	}
	x = Fn14313(m)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if x == 0 {
		goto G
	}
	a8 = 763
	t = Fn14792(m, f)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if t == 0 {
		ab = a8
		goto k
	}
	cx = 0
	eq = Fn14798(m, t, cx, cx)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq != 1 {
		ab = a8
		goto k
	}
	es = Fn14793(m, t, q, b, 0)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es == 0 {
		ab = a8
		goto k
	}
	cy = Fn14669(m, t, x)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if cy == 0 {
		goto H
	}
	D = Fn14667(m, cy)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if D != 0 {
		goto I
	}
	ab = 788
k:
	J = f
	K = ab
	L = p
	N = Y
	O = q
	P = x
	Q = b
	R = s
	S = t
	goto h
J:
	h = o
	i = 631
	j = d
	k = 115
	l = b
	n = c
	goto b
s:
	Y = 524304
	if f == 0 {
		goto K
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	if b2 != 0 {
		goto L
	}
M:
	Z = 699
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if d0 == 0 {
		I = Z
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aL == 0 {
		I = Z
		goto g
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if d1 == 0 {
		I = Z
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if d2 == 0 {
		I = Z
		goto g
	}
	q = Fn14790(m, f)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if q == 0 {
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d6 & 254
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	d9 = Fn14825(m, f, q, d7, d8, 0)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 == 0 {
		goto N
	}
	eb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ec = Fn14035(m, eb, b)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec == 0 {
		goto O
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ee != 0 {
		goto q
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ef == 0 {
		goto q
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = aN - 1
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if eg&4 != 0 {
		goto P
	}
	if aN == 0 {
		goto Q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ei+aO<<2)))
	cp = 0
	cq = 16
	a0 = int32(uint32(aZ) >> (uint(cq) % 32))
	if a0 != 0 {
		goto R
	}
	cr = cp
S:
	if a0 != 0 {
		goto T
	}
	a1 = aZ
U:
	a2 = int32(uint32(a1) >> 8)
	if a2 != 0 {
		goto V
	}
	cs = 0
W:
	if a2 != 0 {
		goto X
	}
	a3 = a1
Y:
	a4 = int32(uint32(a3) >> 4)
	if a4 != 0 {
		goto Z
	}
	ct = 0
aa:
	if a4 != 0 {
		goto ab
	}
	a5 = a3
ac:
	a6 = int32(uint32(a5) >> 2)
	if a6 != 0 {
		goto ad
	}
	cu = 0
ae:
	if a6 != 0 {
		goto af
	}
	cv = a5
ag:
	a7 = aO<<5 | base.B2i32(aZ != cp) | cr | cs | ct | cu + base.B2i32(1 < uint32(cv))
t:
	if b1+1 < a7 {
		goto ah
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cw == 0 {
		goto ai
	}
	ek = Fn14035(m, cw, c)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek != 0 {
		s = c
		goto r
	}
	y = 735
	z = 524301
	A = c
	goto e
C:
	dG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if bz == 0 {
		goto aj
	}
	g = Fn14035(m, bz, 0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if g == 0 {
		goto ak
	}
	bA = 653
	dI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dI != 0 {
		h = o
		i = bA
		j = g
		k = an
		l = b
		n = c
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dJ == 0 {
		h = o
		i = bA
		j = g
		k = an
		l = b
		n = c
		goto b
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = aq - 1
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if dK&4 != 0 {
		goto al
	}
	if aq == 0 {
		goto am
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(dM+ar<<2)))
	bT = 0
	bU = 16
	aD = int32(uint32(aC) >> (uint(bU) % 32))
	if aD != 0 {
		goto an
	}
	bV = bT
ao:
	if aD != 0 {
		goto ap
	}
	aE = aC
aq:
	aF = int32(uint32(aE) >> 8)
	if aF != 0 {
		goto ar
	}
	bW = 0
as:
	if aF != 0 {
		goto at
	}
	aG = aE
au:
	aH = int32(uint32(aG) >> 4)
	if aH != 0 {
		goto av
	}
	bX = 0
aw:
	if aH != 0 {
		goto ax
	}
	aI = aG
ay:
	aJ = int32(uint32(aI) >> 2)
	if aJ != 0 {
		goto az
	}
	bY = 0
aA:
	if aJ != 0 {
		goto aB
	}
	bZ = aI
aC:
	X = ar<<5 | base.B2i32(aC != bT) | bV | bW | bX | bY + base.B2i32(1 < uint32(bZ))
u:
	if 661 < X {
		goto aD
	}
	dN = Fn14722(m, g, b, c, 0)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	b0 = o
	p = g
	b1 = X
	f = dN
	goto s
D:
	df = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(df)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 661 < bp {
		goto aE
	}
	d = Fn14340(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if d == 0 {
		goto aF
	}
	dh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	di = Fn16077(m, dh)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	switch di - 681 {
	case 0:
		J = o
		K = 627
		L = d
		N = 126
		O = r
		P = r
		Q = b
		R = c
		S = r
		goto h
	case 1:
		goto aG
	case 2:
		goto aH
	default:
		goto J
	}
aE:
	a9 = 566
	ba = 143
	goto j
aF:
	a9 = 571
	ba = 524291
	goto j
v:
	dE = Fn14723(m, d, b, c, 0)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	b0 = by
	p = d
	b1 = bp
	f = dE
	goto s
aH:
	w = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if w == 0 {
		goto aI
	}
	U = 132
	V = 611
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	bv = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bu <= bv {
		E = V
		F = U
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bv <= bw {
		E = V
		F = U
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if bw <= bx {
		E = V
		F = U
		goto f
	}
	if bx <= 0 {
		E = V
		F = U
		goto f
	}
	C = 0
	dr = Fn14359(m, d, bu)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		u = C
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	du = Fn14359(m, d, dt)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du == 0 {
		u = C
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dx = Fn14359(m, d, dw)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		u = C
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dA = Fn14359(m, d, dz)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA == 0 {
		u = C
		goto d
	}
	dC = Fn14359(m, d, 0)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC == 0 {
		u = C
		goto d
	}
	by = C
	goto v
aG:
	bq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if bq == 0 {
		goto aJ
	}
	br = 137
	bs = 589
	ao = Fn14033(m, bq)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if ao <= 0 {
		E = bs
		F = br
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if bt <= ao {
		E = bs
		F = br
		goto f
	}
	T = 0
	dl = Fn14359(m, d, bt)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		u = T
		goto d
	}
	dn = Fn14359(m, d, ao)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn == 0 {
		u = T
		goto d
	}
	dp = Fn14359(m, d, 0)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 0 {
		u = T
		goto d
	}
	by = T
	goto v
aJ:
	h = 0
	i = 582
	j = d
	k = 115
	l = b
	n = c
	goto b
aI:
	h = o
	i = 605
	j = d
	k = 115
	l = b
	n = c
	goto b
aj:
	a9 = 643
	ba = 115
	goto j
ak:
	h = o
	i = 648
	j = 0
	k = 524301
	l = b
	n = c
	goto b
al:
	bB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < bB {
		goto aK
	}
	bR = ap
aL:
	if aq != 0 {
		goto aM
	}
	bS = 0
aN:
	X = bS
	goto u
aK:
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	as = dL
	W = ar
	bC = ap
	bD = bB
	bE = ap
aO:
	if W != 0 {
		goto aP
	}
	at = -1
aQ:
	bF = 0
	bG = 16
	au = *(*int32)(unsafe.Add(a, uint32(as)))
	av = int32(uint32(au) >> (uint(bG) % 32))
	if av != 0 {
		goto aR
	}
	bH = bF
aS:
	bI = 0
	if av != 0 {
		goto aT
	}
	aw = au
aU:
	ax = int32(uint32(aw) >> 8)
	if ax != 0 {
		goto aV
	}
	bJ = bI
aW:
	if ax != 0 {
		goto aX
	}
	ay = aw
aY:
	az = int32(uint32(ay) >> 4)
	if az != 0 {
		goto aZ
	}
	bK = 0
a0:
	if az != 0 {
		goto a1
	}
	aA = ay
a2:
	aB = int32(uint32(aA) >> 2)
	if aB != 0 {
		goto a3
	}
	bL = 0
a4:
	if aB != 0 {
		goto a5
	}
	bM = aA
a6:
	if W != 0 {
		goto a7
	}
	bN = bH | base.B2i32(au != bI) | bJ | bK | bL + base.B2i32(1 < uint32(bM))
a8:
	bO = (at^-1)&32 + bC + bN
	bP = 1
	bQ = bD - bP
	if bQ != 0 {
		as = as + 4
		W = W - bP
		bC = bO
		bD = bQ
		bE = at
		goto aO
	}
	bR = bO
	goto aL
aP:
	at = bE
	goto aQ
aR:
	bH = bG
	goto aS
aT:
	aw = av
	goto aU
aV:
	bJ = 8
	goto aW
aX:
	ay = ax
	goto aY
aZ:
	bK = 4
	goto a0
a1:
	aA = az
	goto a2
a3:
	bL = 2
	goto a4
a5:
	bM = aB
	goto a6
a7:
	bN = bF
	goto a8
aM:
	bS = bR
	goto aN
am:
	X = 0
	goto u
an:
	bV = bU
	goto ao
ap:
	aE = aD
	goto aq
ar:
	bW = 8
	goto as
at:
	aG = aF
	goto au
av:
	bX = 4
	goto aw
ax:
	aI = aH
	goto ay
az:
	bY = 2
	goto aA
aB:
	bZ = aJ
	goto aC
aD:
	h = o
	i = 659
	j = g
	k = 143
	l = b
	n = c
	goto b
K:
	h = b0
	i = 671
	j = p
	k = Y
	l = b
	n = c
	goto b
L:
	dQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dQ == 0 {
		goto a9
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	Fn15841(m, dR, 8988728, 687)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	aK = Fn15838(m, dV, 8988728, 688)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aK
	if aK == 0 {
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 != 0 {
		goto ba
	}
bb:
	dY = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = dZ
	goto M
a9:
	I = 684
	goto g
ba:
	dX = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	base.MemoryCopy(m, aK, dX, b5)
	goto bb
N:
	y = 712
	z = Y
	A = c
	goto e
O:
	y = 718
	z = 524301
	A = c
	goto e
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < b7 {
		goto bc
	}
	cn = aM
bd:
	if aN != 0 {
		goto be
	}
	co = 0
bf:
	a7 = co
	goto t
bc:
	eh = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = eh
	aa = aO
	b8 = aM
	b9 = b7
	ca = aM
bg:
	if aa != 0 {
		goto bh
	}
	aQ = -1
bi:
	cb = 0
	cc = 16
	aR = *(*int32)(unsafe.Add(a, uint32(aP)))
	aS = int32(uint32(aR) >> (uint(cc) % 32))
	if aS != 0 {
		goto bj
	}
	cd = cb
bk:
	ce = 0
	if aS != 0 {
		goto bl
	}
	aT = aR
bm:
	aU = int32(uint32(aT) >> 8)
	if aU != 0 {
		goto bn
	}
	cf = ce
bo:
	if aU != 0 {
		goto bp
	}
	aV = aT
bq:
	aW = int32(uint32(aV) >> 4)
	if aW != 0 {
		goto br
	}
	cg = 0
bs:
	if aW != 0 {
		goto bt
	}
	aX = aV
bu:
	aY = int32(uint32(aX) >> 2)
	if aY != 0 {
		goto bv
	}
	ch = 0
bw:
	if aY != 0 {
		goto bx
	}
	ci = aX
by:
	if aa != 0 {
		goto bz
	}
	cj = cd | base.B2i32(aR != ce) | cf | cg | ch + base.B2i32(1 < uint32(ci))
bA:
	ck = (aQ^-1)&32 + b8 + cj
	cl = 1
	cm = b9 - cl
	if cm != 0 {
		aP = aP + 4
		aa = aa - cl
		b8 = ck
		b9 = cm
		ca = aQ
		goto bg
	}
	cn = ck
	goto bd
bh:
	aQ = ca
	goto bi
bj:
	cd = cc
	goto bk
bl:
	aT = aS
	goto bm
bn:
	cf = 8
	goto bo
bp:
	aV = aU
	goto bq
br:
	cg = 4
	goto bs
bt:
	aX = aW
	goto bu
bv:
	ch = 2
	goto bw
bx:
	ci = aY
	goto by
bz:
	cj = cb
	goto bA
be:
	co = cn
	goto bf
Q:
	a7 = 0
	goto t
R:
	cr = cq
	goto S
T:
	a1 = a0
	goto U
V:
	cs = 8
	goto W
X:
	a3 = a2
	goto Y
Z:
	ct = 4
	goto aa
ab:
	a5 = a4
	goto ac
ad:
	cu = 2
	goto ae
af:
	cv = a6
	goto ag
ah:
	y = 726
	z = 122
	A = c
	goto e
ai:
	Fn14339(m, c)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	s = 0
	goto r
F:
	y = 740
	z = Y
	A = s
	goto e
G:
	y = 757
	z = 524291
	A = s
	goto e
I:
	Fn14786(m, f)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	if ey != 0 {
		G = D
		ac = p
		ad = q
		ae = x
		af = b
		ag = s
		ah = t
		goto i
	}
	cz = 0
	ez = Fn14798(m, D, cz, cz)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez == 1 {
		G = D
		ac = p
		ad = q
		ae = x
		af = b
		ag = s
		ah = t
		goto i
	}
	bb = D
	bc = p
	bd = q
	be = x
	bf = b
	bg = s
	bh = t
	goto l
H:
	G = f
	ac = p
	ad = q
	ae = x
	af = b
	ag = s
	ah = t
	goto i
E:
	Fn14959(m)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn14960(m, 8988728, 856, 8516269)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	cP = 0
	Fn14961(m, 16, 524304, cP, cP)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	return 0
}
func Fn15074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn14959(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	Fn14960(m, 8986275, 935, 8702826)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	N = 0
	Fn14961(m, 6, 131, N, N)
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
	Fn14959(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	Fn14960(m, 8986275, 1123, 8702826)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	K = 0
	Fn14961(m, 6, 133, K, K)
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
	Fn14959(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	Fn14960(m, 8986275, 940, 8702826)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	O = 0
	Fn14961(m, 6, 132, O, O)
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
	bA = Fn15422(m, by, bz, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(n))) = 8406207
	goto d
c:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bw = Fn15423(m, bu, bv, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 8406626
	goto c
z:
	j = b + 32
	bf = *(*int32)(unsafe.Add(a, uint32(l3)))
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(j))) = 8967620
	k = b + 12
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(k))) = 8674396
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
	*(*int32)(unsafe.Add(a, uint32(C))) = 8779656
	bk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	bV = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bW
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	as = Fn15423(m, bl, bm, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(D))) = 8685965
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
	bs = Fn15422(m, bq, br, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 8948445
	aj = 12
	z = b + aj
	ak = l3 + aj
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(z))) = 8779656
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	bL = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bM
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	al = Fn15423(m, a5, a6, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(A))) = 8685870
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
	*(*int32)(unsafe.Add(a, uint32(B))) = 8779656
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
	bd = Fn15422(m, bb, bc, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(x))) = 8766801
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aU = Fn15423(m, aS, aT, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(y))) = 8389598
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
	a0 = Fn15422(m, aY, aZ, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(w))) = 8507517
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 8948408
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Y = Fn15423(m, aL, aM, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(v))) = 8936583
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	bF = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Z = Fn15422(m, aP, aQ, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 8766793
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
	*(*int32)(unsafe.Add(a, uint32(u))) = 8933167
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
	*(*int32)(unsafe.Add(a, uint32(t))) = 8553477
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 8426311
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 8687342
	goto d
s:
	d = b + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8894795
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
	*(*int32)(unsafe.Add(a, uint32(s))) = 8685447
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
	*(*int32)(unsafe.Add(a, uint32(r))) = 8685447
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
	*(*int32)(unsafe.Add(a, uint32(q))) = 8685433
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
func Fn16250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bi = Fn16253(m, l1, l2)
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
	Fn14959(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn14960(m, 8984578, 209, 8754555)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	Fn14961(m, 55, 106, 8559689, b+32)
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
	Fn14959(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn14960(m, 8984578, 138, 8418191)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	Fn14961(m, 55, 102, 8580213, b - -64)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	c = 0
	goto b
x:
	Fn14959(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn14960(m, 8984578, 215, 8754555)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	Fn14961(m, 55, 109, 8559845, b+48)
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
	bL = Fn16253(m, b+156, l2)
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
	Fn14959(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn14960(m, 8984578, 242, 8903455)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn14961(m, 55, 101, 8559845, b)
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
	Fn14959(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn14960(m, 8984578, 170, 8487971)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	Fn14961(m, 55, 104, 8559845, b+112)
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
	a4 = Fn16253(m, b+156, l2)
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
	a2 = Fn16268(m, l0, b+160, l3)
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
	Fn14959(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn14960(m, 8984578, 153, 8418191)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	Fn14961(m, 55, 102, 8559845, b+96)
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
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[100]))))
	ae = base.B2i32(16&a7 != 0)
	goto ae
af:
	af = B ^ 32
	goto ag
ai:
	Fn14959(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn14960(m, 8984578, 144, 8418191)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	Fn14961(m, 55, 108, 8497541, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	c = 0
	goto b
aj:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[100]))))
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
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[100]))))
	al = base.B2i32(8&bc != 0)
	goto am
ao:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[100]))))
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
	Fn14959(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn14960(m, 8984578, 183, 8487971)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	Fn14961(m, 55, 104, 8559845, b+144)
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
	Fn14959(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn14960(m, 8984578, 175, 8487971)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	Fn14961(m, 55, 108, 8497541, b+128)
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
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[100]))))
	as = base.B2i32(8&bs != 0)
	goto as
ay:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[100]))))
	aw = base.B2i32(8&bw != 0)
	goto az
y:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[100]))))
	ay = base.B2i32(3&bx != 0)
	goto z
A:
	c = 0
	goto b
B:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[100]))))
	aA = base.B2i32(256&by != 0)
	goto C
D:
	k = H
	aG = 0
	aH = 1
	goto N
F:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[100]))))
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
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[100]))))
	aF = base.B2i32(256&bA != 0)
	goto M
e:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+160+aG))) = uint8(Q)
	if aH == Q {
		goto aA
	}
	aL = Fn16268(m, l0, b+160, l3)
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
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[100]))))
	aJ = base.B2i32(8&bB != 0)
	goto P
aA:
	Fn14959(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn14960(m, 8984578, 248, 8903455)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bH
	Fn14961(m, 55, 109, 8559845, b+16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aM = Q
	goto aB
aD:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[100]))))
	aP = base.B2i32(8&bK != 0)
	goto aE
u:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[100]))))
	aU = base.B2i32(8&bT != 0)
	goto v
s:
	c = 0
	goto b
}
func Fn16416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn14317(m, l3)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	c = Fn14319(m, l3)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	D = Fn14319(m, l3)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	f = Fn14319(m, l3)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	g = Fn14319(m, l3)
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
	d = Fn14340(m)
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
	cH = Fn14408(m, l2+96, cG, d, l3)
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
	cM = Fn14408(m, l2+100, cL, d, l3)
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
	cV = Fn14408(m, w+16, cU, d, l3)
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
	Fn14339(m, d)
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
	if c0 != 10373 {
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
	da = Fn14408(m, l2+92, c8, c9, l3)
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
	Fn14339(m, d)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	b = p
	goto b
z:
	Fn14339(m, d)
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
	h = Fn14340(m)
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
	dW = Fn14329(m, cd, c, h, dV, l3)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 0 {
		goto ba
	}
	n = Fn14340(m)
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
	Fn14339(m, n)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	e = 0
	ec = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ed = Fn14329(m, e, c, h, ec, l3)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	Fn14339(m, h)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ed == 0 {
		b = e
		goto b
	}
	q = Fn14340(m)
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
	Fn14339(m, q)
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
	eP = Fn14383(m, l0, l0, f)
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
	eW = Fn14413(m, c, l0, eV, l3)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if eW == 0 {
		b = e
		goto b
	}
	s = Fn14340(m)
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
	e2 = Fn14329(m, 0, l0, s, e1, l3)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	Fn14339(m, s)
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
	fa = Fn14413(m, c, l0, e9, l3)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == 0 {
		b = e
		goto b
	}
	fc = Fn14380(m, l0, c, f)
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
	o = Fn14340(m)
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
	fj = Fn14383(m, c, fi, l0)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if fj == 0 {
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fm = Fn14413(m, D, c, fl, l3)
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
	fr = Fn14329(m, 0, c, o, fq, l3)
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
	fy = Fn14413(m, c, c, fx, l3)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy == 0 {
		goto c
	}
	fA = Fn14380(m, l0, l0, c)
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
	Fn14339(m, o)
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
	if fF == 10373 {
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
	dd = Fn14402(m, f, l1, dc, l3)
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
	dg = Fn14403(m, f, f, df, l3)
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
	dj = Fn14402(m, c, l1, di, l3)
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
	dm = Fn14403(m, c, c, dl, l3)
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
	du = Fn14332(m, f, f, dr, ds, l3, dt)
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
	dy = Fn14332(m, c, c, do, dp, l3, dq)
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
	dD = Fn14389(m, c, c, f, dC)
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
	dG = Fn14403(m, c, c, dF, l3)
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
	dK = Fn14399(m, c, c, dI, dJ, l3)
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
	dN = Fn14414(m, l0, c, dM, l3)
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
	dQ = Fn14386(m, l0, l0, f, dP)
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
	Fn14339(m, h)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	b = cd
	goto b
bb:
	Fn14339(m, h)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	b = 0
	goto b
bc:
	Fn14339(m, h)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Fn14339(m, n)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	b = 0
	goto b
bd:
	j = Fn14340(m)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	k = Fn14340(m)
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
	a0 = Fn14319(m, l3)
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
	eD = Fn14329(m, 0, c, k, eC, l3)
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
	Fn14339(m, k)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	Fn14339(m, j)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto be
r:
	Fn14339(m, k)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	Fn14339(m, j)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	b = e
	goto b
bI:
	Fn14339(m, k)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn14339(m, j)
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
	eT = Fn14380(m, l0, l0, eS)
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
	e7 = Fn14380(m, l0, l0, e6)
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
	Fn14339(m, o)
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
	fv = Fn14380(m, c, c, fu)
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
	fS = Fn14383(m, g, g, l1)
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
	fW = Fn14329(m, B, g, g, fV, l3)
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
	u = Fn14340(m)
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
	Fn14339(m, u)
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
	fH = Fn14331(m, g, l0, cg, ch, l3, fG)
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
	f0 = Fn14380(m, g, g, fZ)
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
func Fn17509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var c3, b, c, v, w, V, W, f, R, o, X, Y, Z, aa, x, S int32
	var g, ab, ac, y, ad, ae, af, ag, ah, z, ai, aj, A, ak, al, am int32
	var an, B, ao, ap, aq, ar, r, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, j, d, aK, c4, aL, aM, aN int32
	var c5, aO, aP, aQ, c6, aR, aS, aT, c7, aU, aV, aW, c8, aX, aY, aZ int32
	var a0, c9, a1, a2, a3, a4, da, a5, a6, a7, a8, db, a9, ba, bb, k int32
	var dc, s, dd, q, bc, de, bd, be, df, bf, bg, dg, bh, bi, bj, bk int32
	var dh, bl, bm, di, bn, bo, dj, bp, bq, br, dk, bs, dl, bt, bu, dm int32
	var dn, bv, do, bw, dp, bx, dq, by, dr, ds, dt, du, dv, C, D, bz int32
	var bA, bB, h, T, p, bC, bD, bE, bF, E, U, i, bG, bH, F, bI int32
	var bJ, bK, bL, bM, G, bN, bO, H, bP, bQ, bR, bS, I, bT, bU, bV int32
	var bW, t, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, l, e, cf, dw, cg, ch, ci, dx, cj, ck, cl, dy int32
	var cm, cn, co, dz, cp, cq, cr, dA, cs, ct, cu, cv, dB, cw, cx, cy int32
	var cz, dC, cA, cB, cC, cD, dD, u, cE, J, dE, cF, dF, cG, cH, dG int32
	var dH, cI, dI, cJ, dJ, cK, dK, cL, dL, dM, dN, dO, dP, K, L, n int32
	var dQ, N, dR, O, cM, dS, cN, cO, dT, cP, cQ, dU, cR, cS, cT, cU int32
	var dV, cV, cW, dW, cX, cY, dX, cZ, c0, c1, c2, P, Q int32
	c3 = m.G0
	b = c3 - 32
	m.G0 = b
	if l2 <= 64 {
		goto F
	}
G:
	m.G0 = b + 32
	return
F:
	c = int32(uint32(l2+7) >> 3)
	v = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l7)))
	if l8 != 0 {
		goto H
	}
	if uint32(l3) < uint32(c) {
		P = v
		Q = w
		goto a
	}
	bA = 8
	bB = base.I32_div_s(l2, bA)
	h = l2 - bB<<3
	if h != 0 {
		goto I
	}
	T = bA
J:
	p = 8 - h
	bC = c - 1
	bD = l0
	bE = l1
	bF = l3
	E = v
	U = w
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	i = b + 24
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = 4
	bI = 252645135
	bJ = (bG ^ int32(uint32(bH)>>(uint(F)%32))) & bI
	bK = bJ<<(uint(F)%32) ^ bH
	bL = 65535
	bM = bG ^ bJ
	G = 16
	bN = bK&bL ^ int32(uint32(bM)>>(uint(G)%32))
	bO = bN ^ bK
	H = 2
	bP = bN<<(uint(G)%32) ^ bM
	bQ = 858993459
	bR = (int32(uint32(bO)>>(uint(H)%32)) ^ bP) & bQ
	bS = bR ^ bP
	I = 8
	bT = bR<<(uint(H)%32) ^ bO
	bU = 16711935
	bV = (int32(uint32(bS)>>(uint(I)%32)) ^ bT) & bU
	bW = bV ^ bT
	t = 1
	bX = bV<<(uint(I)%32) ^ bS
	bY = 1431655765
	bZ = (int32(uint32(bW)>>(uint(t)%32)) ^ bX) & bY
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ ^ bX
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bZ<<(uint(t)%32) ^ bW
	Fn17502(m, i, l4, t)
	a = m.M
	Fn17502(m, i, l5, 0)
	a = m.M
	Fn17502(m, i, l6, t)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b2 = (b0 ^ int32(uint32(b1)>>(uint(t)%32))) & bY
	b3 = b2 ^ b0
	b4 = b2<<(uint(t)%32) ^ b1
	b5 = (int32(uint32(b3)>>(uint(I)%32)) ^ b4) & bU
	b6 = b5 ^ b4
	b7 = b5<<(uint(I)%32) ^ b3
	b8 = (int32(uint32(b6)>>(uint(H)%32)) ^ b7) & bQ
	b9 = b8<<(uint(H)%32) ^ b6
	ca = b7 ^ b8
	cb = b9&bL ^ int32(uint32(ca)>>(uint(G)%32))
	cc = cb ^ b9
	cd = cb<<(uint(G)%32) ^ ca
	ce = (int32(uint32(cc)>>(uint(F)%32)) ^ cd) & bI
	*(*int32)(unsafe.Add(a, uint32(i))) = ce ^ cd
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ce<<(uint(F)%32) ^ cc
	l = bD + c
	e = 0
	switch bC {
	case 0:
		cA = e
		cB = l
		cC = e
		goto b
	case 1:
		cw = e
		cx = l
		cy = e
		goto c
	case 2:
		cs = e
		ct = l
		cu = e
		goto d
	case 3:
		cp = e
		cq = l
		goto e
	case 4:
		cm = e
		cn = l
		goto f
	case 5:
		cj = e
		ck = l
		goto g
	case 6:
		cg = e
		ch = l
		goto h
	case 7:
		goto L
	default:
		u = e
		cE = l
		J = e
	}
M:
	if l2 == 32 {
		goto N
	}
	if base.B2i32(l2 != 64) == 0 {
		K = u
		L = J
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if T != 0 {
		goto O
	}
P:
	if h != 0 {
		goto Q
	}
R:
	dO = *(*int32)(unsafe.Add(a, uint32(b)))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = dO
	L = dP
i:
	n = bE + c
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = dQ ^ J
	dR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = dR ^ u
	switch bC {
	case 0:
		cZ = n
		goto j
	case 1:
		cX = n
		goto k
	case 2:
		cV = n
		goto l
	case 3:
		cT = n
		goto m
	case 4:
		cR = n
		goto n
	case 5:
		cP = n
		goto o
	case 6:
		cN = n
		goto p
	case 7:
		goto S
	default:
		c1 = n
	}
T:
	c2 = bF - c
	if uint32(c) <= uint32(c2) {
		bD = cE + c
		bE = c1 + c
		bF = c2
		E = L
		U = K
		goto K
	}
	P = L
	Q = K
a:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l7))) = Q
	goto G
H:
	if uint32(l3) < uint32(c) {
		P = v
		Q = w
		goto a
	}
	V = 8
	W = base.I32_div_s(l2, V)
	f = l2 - W<<3
	if f != 0 {
		goto U
	}
	R = V
V:
	o = 8 - f
	X = c - 1
	Y = l0
	Z = l1
	aa = l3
	x = v
	S = w
W:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	g = b + 24
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = 4
	ad = 252645135
	ae = (ab ^ int32(uint32(ac)>>(uint(y)%32))) & ad
	af = ae<<(uint(y)%32) ^ ac
	ag = 65535
	ah = ab ^ ae
	z = 16
	ai = af&ag ^ int32(uint32(ah)>>(uint(z)%32))
	aj = ai ^ af
	A = 2
	ak = ai<<(uint(z)%32) ^ ah
	al = 858993459
	am = (int32(uint32(aj)>>(uint(A)%32)) ^ ak) & al
	an = am ^ ak
	B = 8
	ao = am<<(uint(A)%32) ^ aj
	ap = 16711935
	aq = (int32(uint32(an)>>(uint(B)%32)) ^ ao) & ap
	ar = aq ^ ao
	r = 1
	as = aq<<(uint(B)%32) ^ an
	at = 1431655765
	au = (int32(uint32(ar)>>(uint(r)%32)) ^ as) & at
	*(*int32)(unsafe.Add(a, uint32(g))) = au ^ as
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = au<<(uint(r)%32) ^ ar
	Fn17502(m, g, l4, r)
	a = m.M
	Fn17502(m, g, l5, 0)
	a = m.M
	Fn17502(m, g, l6, r)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = (av ^ int32(uint32(aw)>>(uint(r)%32))) & at
	ay = ax ^ av
	az = ax<<(uint(r)%32) ^ aw
	aA = (int32(uint32(ay)>>(uint(B)%32)) ^ az) & ap
	aB = aA ^ az
	aC = aA<<(uint(B)%32) ^ ay
	aD = (int32(uint32(aB)>>(uint(A)%32)) ^ aC) & al
	aE = aD<<(uint(A)%32) ^ aB
	aF = aC ^ aD
	aG = aE&ag ^ int32(uint32(aF)>>(uint(z)%32))
	aH = aG ^ aE
	aI = aG<<(uint(z)%32) ^ aF
	aJ = (int32(uint32(aH)>>(uint(y)%32)) ^ aI) & ad
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ ^ aI
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aJ<<(uint(y)%32) ^ aH
	j = Y + c
	d = 0
	switch X {
	case 0:
		a5 = j
		a6 = d
		a7 = d
		goto q
	case 1:
		a1 = j
		a2 = d
		a3 = d
		goto r
	case 2:
		aX = j
		aY = d
		aZ = d
		goto s
	case 3:
		aU = j
		aV = d
		goto t
	case 4:
		aR = j
		aS = d
		goto u
	case 5:
		aO = j
		aP = d
		goto v
	case 6:
		aL = j
		aM = d
		goto w
	case 7:
		goto X
	default:
		a9 = j
		ba = d
		bb = d
	}
Y:
	k = Z + c
	dc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = dc ^ bb
	dd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = dd ^ ba
	switch X {
	case 0:
		bp = k
		goto x
	case 1:
		bn = k
		goto y
	case 2:
		bl = k
		goto z
	case 3:
		bj = k
		goto A
	case 4:
		bh = k
		goto B
	case 5:
		bf = k
		goto C
	case 6:
		bd = k
		goto D
	case 7:
		goto Z
	default:
		br = k
	}
aa:
	if l2 == 32 {
		goto ab
	}
	if base.B2i32(l2 != 64) == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if R != 0 {
		goto ad
	}
ae:
	if f != 0 {
		goto af
	}
ag:
	du = *(*int32)(unsafe.Add(a, uint32(b)))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = du
	D = dv
E:
	bz = aa - c
	if uint32(c) <= uint32(bz) {
		Y = a9 + c
		Z = br + c
		aa = bz
		x = D
		S = C
		goto W
	}
	P = D
	Q = C
	goto a
U:
	R = 9
	goto V
q:
	a8 = a5 - 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	a9 = a8
	ba = a7 | db
	bb = a6
	goto Y
r:
	a4 = a1 - 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = a4
	a6 = a3
	a7 = da<<8 | a2
	goto q
s:
	a0 = aX - 1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	a1 = a0
	a2 = c9<<16 | aY
	a3 = aZ
	goto r
t:
	aW = aU - 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = aW
	aY = c8 << 24
	aZ = aV
	goto s
u:
	aT = aR - 1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aU = aT
	aV = aS | c7
	goto t
v:
	aQ = aO - 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aR = aQ
	aS = c6<<8 | aP
	goto u
w:
	aN = aL - 1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	aO = aN
	aP = c5<<16 | aM
	goto v
X:
	aK = j - 1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aL = aK
	aM = c4 << 24
	goto w
x:
	bq = bp - 1
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(q)
	br = bq
	goto aa
y:
	bo = bn - 1
	dj = int32(uint32(q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(dj)
	bp = bo
	goto x
z:
	bm = bl - 1
	di = int32(uint32(q) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(di)
	bn = bm
	goto y
A:
	bk = bj - 1
	dh = int32(uint32(q) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(dh)
	bl = bk
	goto z
B:
	bi = bh - 1
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(s)
	bj = bi
	goto A
C:
	bg = bf - 1
	dg = int32(uint32(s) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(dg)
	bh = bg
	goto B
D:
	be = bd - 1
	df = int32(uint32(s) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(df)
	bf = be
	goto C
Z:
	bc = k - 1
	de = int32(uint32(s) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(de)
	bd = bc
	goto D
ab:
	C = x
	D = q
	goto E
ac:
	C = q
	D = s
	goto E
ad:
	base.MemoryCopy(m, b, W+b, R)
	goto ae
af:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	dl = int32(int64(dk<<(uint(f)%32)) | int64(int32(uint32(bs)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dl)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	dm = int32(int64(bt<<(uint(f)%32)) | int64(int32(uint32(bu)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(dm)
	dn = int32(int64(bs<<(uint(f)%32)) | int64(int32(uint32(bt)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(dn)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	do = int32(int64(bu<<(uint(f)%32)) | int64(int32(uint32(bv)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(do)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	dp = int32(int64(bv<<(uint(f)%32)) | int64(int32(uint32(bw)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dp)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	dq = int32(int64(bw<<(uint(f)%32)) | int64(int32(uint32(bx)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(dq)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	dr = int32(int64(bx<<(uint(f)%32)) | int64(int32(uint32(by)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	dt = int32(int64(by<<(uint(f)%32)) | int64(int32(uint32(ds)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(dt)
	goto ag
I:
	T = 9
	goto J
b:
	cD = cB - 1
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	u = cA | dD
	cE = cD
	J = cC
	goto M
c:
	cz = cx - 1
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	cA = dC<<8 | cw
	cB = cz
	cC = cy
	goto b
d:
	cv = ct - 1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	cw = dB<<16 | cs
	cx = cv
	cy = cu
	goto c
e:
	cr = cq - 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	cs = dA << 24
	ct = cr
	cu = cp
	goto d
f:
	co = cn - 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	cp = cm | dz
	cq = co
	goto e
g:
	cl = ck - 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	cm = dy<<8 | cj
	cn = cl
	goto f
h:
	ci = ch - 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	cj = dx<<16 | cg
	ck = ci
	goto g
L:
	cf = l - 1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	cg = dw << 24
	ch = cf
	goto h
N:
	K = E
	L = u
	goto i
O:
	base.MemoryCopy(m, b, bB+b, T)
	goto P
Q:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	dF = int32(int64(dE<<(uint(h)%32)) | int64(int32(uint32(cF)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	dG = int32(int64(cG<<(uint(h)%32)) | int64(int32(uint32(cH)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(dG)
	dH = int32(int64(cF<<(uint(h)%32)) | int64(int32(uint32(cG)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(dH)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	dI = int32(int64(cH<<(uint(h)%32)) | int64(int32(uint32(cI)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(dI)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	dJ = int32(int64(cI<<(uint(h)%32)) | int64(int32(uint32(cJ)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	dK = int32(int64(cJ<<(uint(h)%32)) | int64(int32(uint32(cK)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(dK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	dL = int32(int64(cK<<(uint(h)%32)) | int64(int32(uint32(cL)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(dL)
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	dN = int32(int64(cL<<(uint(h)%32)) | int64(int32(uint32(dM)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(dN)
	goto R
j:
	c0 = cZ - 1
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(O)
	c1 = c0
	goto T
k:
	cY = cX - 1
	dX = int32(uint32(O) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(dX)
	cZ = cY
	goto j
l:
	cW = cV - 1
	dW = int32(uint32(O) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(dW)
	cX = cW
	goto k
m:
	cU = cT - 1
	dV = int32(uint32(O) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(dV)
	cV = cU
	goto l
n:
	cS = cR - 1
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(N)
	cT = cS
	goto m
o:
	cQ = cP - 1
	dU = int32(uint32(N) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(dU)
	cR = cQ
	goto n
p:
	cO = cN - 1
	dT = int32(uint32(N) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(dT)
	cP = cO
	goto o
S:
	cM = n - 1
	dS = int32(uint32(N) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(dS)
	cN = cM
	goto p
}
func Fn19601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ao, bE, b, bF, ap, bG, aq, ar, J, bH, bI, bJ, as, bK, bL, bM int32
	var bN, bO, bP, at, bQ, bR, au, bS, bT, bU, bV, bW, av, bX, aw, bY int32
	var bZ, b0, b1, b2, ax, b3, ay, b4, b5, b6, b7, b8, az, b9, aA, ca int32
	var cb, cc, cd, ce, aB, cf, i, cg, K, aC, j, ch, ci, cj, ck, e int32
	var cl, cm, L, cn, co, v, cp, cq, N, cr, aD, cs, ct, cu, cv, cw int32
	var cx, cy, f, cz, cA, w, aE, x, O, cB, P, cC, aF, aG, cD, aH int32
	var cE, y, Q, cF, R, cG, aI, aJ, cH, aK, z, S, cI, T, cJ, aL int32
	var aM, cK, aN, cL, A, U, cM, V, cN, aO, aP, cO, aQ, cP, cQ, cR int32
	var cS, cT, cU, aR, cV, cW, aS, cX, cY, cZ, c0, c1, c2, c3, aT, c4 int32
	var c5, c6, c7, c8, c9, da, db, aU, dc, dd, de, df, aV, dg, dh, di int32
	var dj, dk, dl, dm, aW, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var W, l, dy, p, aX, dz, dA, dB, dC, aY, dD, g, dE, X, dF, aZ int32
	var a0, B, a1, dG, dH, dI, dJ, a2, Y, dK, a3, Z, a4, aa, dL, a5 int32
	var dM, dN, dO, ab, dP, ac, a6, dQ, n, a7, C, dR, dS, dT, ad, dU int32
	var dV, c, k, dW, u, a8, q, a9, dX, ba, bb, D, bc, bd, be, E int32
	var ae, af, dY, ag, dZ, r, bf, s, bg, d0, bh, bi, F, bj, bk, bl int32
	var G, ah, ai, d1, aj, d2, bm, t, bn, d3, bo, bp, H, bq, br, bs int32
	var I, ak, al, d4, am, d5, d, bt, bu, bv, d6, bw, an, bx, d7, d8 int32
	var by, bz, bA, d9, bB, ea, eb, o, bC, ec, ed, ee, ef, h int32
	var bD, eg, eh, ei, ej, ek, el, em int64
	_, _, _, _, _, _, _, _ = dj, dt, dv, dZ, d2, d5, d7, ea
	ao = 0
	bE = m.G0
	b = bE + -64
	m.G0 = b
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch bF {
	case 0:
		goto w
	case 1:
		goto x
	default:
		h = ao
	}
d:
	m.G0 = b - -64
	return h
x:
	dx = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dx
	eg = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eg
	eh = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eh
	ei = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ej
	ek = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ek
	el = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = el
	em = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b))) = em
	W = l0 + 20
	l = l0 + 12
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = dy
y:
	if p == 0 {
		goto z
	}
	g = 0
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if dE == 46 {
		d = g
		goto c
	}
	X = Fn27955(m, W)
	a = m.M
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dF != 0 {
		goto A
	}
	n = p
B:
	a7 = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if dR != 0 {
		goto C
	}
	ad = a7
D:
	dU = Fn27955(m, C)
	a = m.M
	dV = Fn27955(m, n)
	a = m.M
	c = dU - ad + dV + 2
	k = Fn15839(m, c, 8984697, 602)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if k == 0 {
		h = a7
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a8 = 0
	if c == a8 {
		goto E
	}
	q = a8
F:
	a9 = k + q
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if dX == 0 {
		goto G
	}
	ba = q + 1
	if c != ba {
		q = ba
		goto F
	}
	ag = u
j:
	dZ = Fn27955(m, ag)
	a = m.M
	if ad != 0 {
		goto H
	}
	r = 9215187
I:
	bf = 0
	if c == bf {
		goto J
	}
	s = bf
K:
	bg = k + s
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if d0 == 0 {
		goto L
	}
	bh = s + 1
	if c != bh {
		s = bh
		goto K
	}
	aj = r
k:
	d2 = Fn27955(m, aj)
	a = m.M
	bm = 0
	if c == bm {
		goto M
	}
	t = bm
N:
	bn = k + t
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if d3 == 0 {
		goto O
	}
	bo = t + 1
	if c != bo {
		t = bo
		goto N
	}
	am = n
l:
	d5 = Fn27955(m, am)
	a = m.M
	d = k
c:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bt != 0 {
		goto P
	}
	bu = 0
Q:
	if bu == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if bv != 0 {
		goto S
	}
	bw = Fn27979(m, 1, 4104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw == 0 {
		goto T
	}
	an = Fn27747(m, bt)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = an
	if an != 0 {
		bz = an
		goto m
	}
	d7 = 25709124
	d8 = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn27978(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[42])) = d8
	by = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	o = by
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o
	bC = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bC
	if o != 0 {
		goto n
	}
	if bC != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
n:
	if d == 0 {
		p = o
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	ec = Fn27955(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ec
	ed = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, b, l2)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	Fn15841(m, d, 8984697, 724)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	h = ed
	goto d
w:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ap == 0 {
		goto U
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = bG
V:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ar == 0 {
		goto W
	}
	aU = ar
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	dc = Fn14908(m, aU, b)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 0 {
		goto Y
	}
	h = 0
	goto d
U:
	aq = 0
	goto V
Y:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn14930(m, dh, l3, l4)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = Fn14963(m)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = Fn14894(m, dl, dm)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dp = Fn14248(m, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 0 {
		goto o
	}
	dr = Fn14952(m)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr != 503841036 {
		goto o
	}
	dt = Fn14964(m)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	h = aW
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 1
	h = 0
	goto d
p:
	Fn14959(m)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Fn14960(m, 8984697, 541, 8520390)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aV = 0
	Fn14961(m, 57, 524348, aV, aV)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto b
W:
	J = Fn14921(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	if J == 0 {
		goto Z
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bM = Fn14898(m, J, bL)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto aa
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	switch bR - 3 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	default:
		i = ao
	}
f:
	cg = *(*int32)(unsafe.Add(a, _consts[109]))
	if cg != 0 {
		goto af
	}
ag:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c0 = Fn14904(m, cY, aq, cZ)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == 0 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c6 = Fn14907(m, c5, 13814)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c9 = Fn14909(m, c8, 13815)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 == 0 {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = db
	goto X
a:
	return 0
Z:
	Fn14959(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn14960(m, 8984697, 410, 8520390)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	as = 0
	Fn14961(m, 57, 524348, as, as)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
aa:
	Fn14959(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn14960(m, 8984697, 417, 8520390)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	at = 0
	Fn14961(m, 57, 524348, at, at)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
ae:
	aA = 8443491
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cb = Fn14899(m, ca, aA)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		i = aA
		goto f
	}
	Fn14959(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn14960(m, 8984697, 465, 8520390)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aB = 0
	Fn14961(m, 57, 524348, aB, aB)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto b
ad:
	ay = 8795815
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b5 = Fn14899(m, b4, ay)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		i = ay
		goto f
	}
	Fn14959(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn14960(m, 8984697, 457, 8520390)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	az = 0
	Fn14961(m, 57, 524348, az, az)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
ac:
	aw = 8636901
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bZ = Fn14899(m, bY, aw)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		i = aw
		goto f
	}
	Fn14959(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn14960(m, 8984697, 449, 8520390)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ax = 0
	Fn14961(m, 57, 524348, ax, ax)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
ab:
	au = 8638432
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = Fn14899(m, bS, au)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		i = au
		goto f
	}
	Fn14959(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn14960(m, 8984697, 432, 8520390)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	av = 0
	Fn14961(m, 57, 524348, av, av)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
af:
	K = 23720080
ai:
	aC = 0
	j = Fn14914(m, aC, K, aC)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if j == 0 {
		goto aj
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = m.G0
	e = ck - 48
	m.G0 = e
	if j == 0 {
		goto ak
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)+24))
	v = m.T0[co].(func(*base.Module, int32) int32)(m, cj)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if v == 0 {
		goto al
	}
	if i == 0 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if cq == 0 {
		goto g
	}
	N = 0
	if i == N {
		aD = N
		goto am
	}
	cr = Fn27955(m, i)
	a = m.M
	aD = cr
am:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8802118
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = bD
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = bD
	cs = *(*int32)(unsafe.Add(a, uint32(j)+40))
	ct = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, v, e)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 0 {
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.T0[cv].(func(*base.Module, int32))(m, v)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	f = N
h:
	m.G0 = e + 48
	Fn14913(m, j)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	if f == 0 {
		goto an
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = cA
ao:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aE == 0 {
		goto q
	}
	x = w
	O = aE
ap:
	cB = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	P = Fn15801(m, cB)
	a = m.M
	cC = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aF = Fn15801(m, cC)
	a = m.M
	if P != aF {
		aH = aF
		goto aq
	}
	aG = 1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cD != 0 {
		x = x + aG
		O = O + aG
		goto ap
	}
	aH = P
aq:
	if P-aH == 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = cE
	Q = 9076920
ar:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	R = Fn15801(m, cF)
	a = m.M
	cG = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aI = Fn15801(m, cG)
	a = m.M
	if R != aI {
		aK = aI
		goto as
	}
	aJ = 1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cH != 0 {
		y = y + aJ
		Q = Q + aJ
		goto ar
	}
	aK = R
as:
	if R-aK != 0 {
		goto i
	}
	z = w
	S = 8617067
at:
	cI = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	T = Fn15801(m, cI)
	a = m.M
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	aL = Fn15801(m, cJ)
	a = m.M
	if T != aL {
		aN = aL
		goto au
	}
	aM = 1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cK != 0 {
		z = z + aM
		S = S + aM
		goto at
	}
	aN = T
au:
	if T-aN != 0 {
		goto i
	}
q:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cL != 7 {
		goto av
	}
aw:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cQ = Fn14903(m, cP, f)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != 0 {
		goto r
	}
	Fn14901(m, f)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Fn14960(m, 8984697, 522, 8520390)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aR = 0
	Fn14961(m, 57, 524348, aR, aR)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
aj:
	Fn14913(m, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto b
ak:
	Fn14959(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn14960(m, 8986853, 237, 8425977)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	L = 0
	Fn14961(m, 60, 786690, L, L)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	f = L
	goto h
al:
	f = 0
	goto h
g:
	cx = Fn14900(m, j, v)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	f = cx
	goto h
an:
	w = 0
	goto ao
r:
	aS = K + 16
	cX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cX != 0 {
		K = aS
		goto ai
	}
	goto ag
i:
	Fn14901(m, f)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto r
av:
	A = w
	U = 8425646
ax:
	cM = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	V = Fn15801(m, cM)
	a = m.M
	cN = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	aO = Fn15801(m, cN)
	a = m.M
	if V != aO {
		aQ = aO
		goto ay
	}
	aP = 1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if cO != 0 {
		A = A + aP
		U = U + aP
		goto ax
	}
	aQ = V
ay:
	if V-aQ == 0 {
		goto i
	}
	goto aw
ah:
	Fn14959(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn14960(m, 8984697, 529, 8520390)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aT = 0
	Fn14961(m, 57, 524348, aT, aT)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto b
o:
	dv = Fn14966(m)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	h = aW
	goto d
z:
	aX = 0
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dz != 0 {
		h = aX
		goto d
	}
	Fn14959(m)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	Fn14960(m, 8984697, 694, 8394946)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aY = 0
	Fn14961(m, 2, dC, aY, aY)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	h = aX
	goto d
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 6 < uint32(aZ) {
		d = g
		goto c
	}
	if int32(1)<<(uint(aZ)%32)&97 == 0 {
		d = g
		goto c
	}
	a0 = 0
	if X == a0 {
		goto az
	}
	B = a0
aA:
	a1 = p + B
	dG = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	dH = Fn15801(m, dG)
	a = m.M
	dI = int32(*(*int8)(unsafe.Add(a, uint32(W+B))))
	dJ = Fn15801(m, dI)
	a = m.M
	a2 = dH - dJ
	if a2 != 0 {
		Z = a2
		goto s
	}
	Y = 0
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if dK == Y {
		Z = Y
		goto s
	}
	a3 = B + 1
	if uint32(a3) < uint32(X) {
		B = a3
		goto aA
	}
	Z = Y
s:
	a4 = Z
aB:
	if a4 != 0 {
		d = g
		goto c
	}
	aa = p + X
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dL != 46 {
		d = g
		goto c
	}
	a5 = aa + 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if dM == 114 {
		goto aC
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if dO == 6 {
		d = g
		goto c
	}
	ab = a5
aD:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 9 < uint32((dP-48)&255) {
		d = g
		goto c
	}
	ac = ab + 1
aE:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if uint32((a6-48)&255) < 10 {
		ac = ac + 1
		goto aE
	}
	if a6&255 != 0 {
		d = g
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = dQ
	goto B
az:
	a4 = 0
	goto aB
aC:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	switch dN {
	case 0, 6:
		ab = aa + 2
		goto aD
	default:
		d = g
		goto c
	}
C:
	dS = Fn27955(m, C)
	a = m.M
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+C-1))))
	ad = base.B2i32(dT == 47)
	goto D
E:
	ag = u
	goto j
G:
	if q == c-1 {
		goto aF
	}
	bb = k + q
	D = 0
aG:
	bc = D + bb
	bd = u + D
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if be == 0 {
		goto aH
	}
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(be)
	E = D + 1
	if q^-1+c != E {
		D = E
		goto aG
	}
	ae = u + E
	af = E + bb
t:
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(dY)
	ag = ae
	goto j
aF:
	ae = u
	af = a9
	goto t
aH:
	ae = bd
	af = bc
	goto t
H:
	r = 9355702
	goto I
J:
	aj = r
	goto k
L:
	if s == c-1 {
		goto aI
	}
	bi = k + s
	F = 0
aJ:
	bj = F + bi
	bk = r + F
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if bl == 0 {
		goto aK
	}
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(bl)
	G = F + 1
	if s^-1+c != G {
		F = G
		goto aJ
	}
	ah = r + G
	ai = G + bi
u:
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(d1)
	aj = ah
	goto k
aI:
	ah = r
	ai = bg
	goto u
aK:
	ah = bk
	ai = bj
	goto u
M:
	am = n
	goto l
O:
	if t == c-1 {
		goto aL
	}
	bp = k + t
	H = 0
aM:
	bq = H + bp
	br = n + H
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if bs == 0 {
		goto aN
	}
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(bs)
	I = H + 1
	if t^-1+c != I {
		H = I
		goto aM
	}
	ak = n + I
	al = I + bp
v:
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(d4)
	am = ak
	goto l
aL:
	ak = n
	al = bn
	goto v
aN:
	ak = br
	al = bq
	goto v
P:
	bu = l
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[42])) = 28
	o = 0
	goto e
m:
	bA = Fn27698(m, bz)
	a = m.M
	if bA == 0 {
		goto aO
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = 4
	ea = Fn15856(m, d9+bB, bA+9, 4097)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	o = eb + bB
	goto e
S:
	d6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	bz = d6
	goto m
T:
	*(*int32)(unsafe.Add(a, _consts[42])) = 48
	o = 0
	goto e
aO:
	o = 0
	goto e
}
func Fn19763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
func Fn20385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bA = Fn20385(m, l0, k, ad, l3+1)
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
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[110]))))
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
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[111]))))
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
	cg = Fn27941(m, 8448752, aY, 9)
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
	cp = Fn20394(m, af, l2-j, n+8)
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
	aX = Fn20385(m, l0, e, O, l3+1)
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
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[110]))))
	if ci&8 == T {
		V = T
		goto k
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[110]))))
	if ck&8 == 0 {
		V = T
		goto k
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[110]))))
	if cm&8 == 0 {
		V = T
		goto k
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(U)+3)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[110]))))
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
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[111]))))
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
func Fn20618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aw = Fn20643(m, l0, l1, c+12)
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
	Fn20648(m, l0, l1, D, am)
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
	Fn20649(m, l0, l1, l2, 14131, l3)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
p:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = Fn20643(m, l0, bo, c+12)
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
	i = 25702520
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
	a4 = Fn20645(m, l0, l1, c+4, c, c+12, c+8)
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
	Fn20644(m, l0, bd, be, ab, ag, ah, l2, g, int32(uint32(bf)>>10)&1)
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
	Fn20554(m, l0, Y, l2, A)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn20554(m, l0, aQ, l2, l3)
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
	s = Fn20653(m, aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = Fn20653(m, aD)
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
	Fn20618(m, l0, S, l2, l3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn20618(m, l0, R, l2, l3)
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
	Fn20618(m, l0, v, l2, l3)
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
	Fn20554(m, l0, S, w, l3^16)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn20618(m, l0, R, l2, l3)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn20541(m, b, w)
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
	Fn20618(m, l0, Y, l2, A)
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
	a8 = Fn20643(m, l0, h, c+12)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bb = Fn20643(m, l0, ba, c+8)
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
	ai = 25702520
	goto ag
J:
	aj = 25702520
	goto K
z:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ak = 20
	i = bt + bu*ak - ak
	goto A
B:
	bA = Fn20060(m, b, e, B, l2, 0)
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
	bG = Fn20060(m, b, 9, an, l2, an)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto x
y:
	Fn20617(m, o, b, aq)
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
	bP = Fn20060(m, b, 9, at, l2, at)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
t:
	bU = Fn20060(m, b, 16, aw, l2, av)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20642(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = 9294941
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Y
	Fn20536(m, l0, 1, 8958627, s+-48)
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
	c = Fn19876(m, bi, 52)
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
	e = Fn19876(m, bq, 52)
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
	Fn19917(m, l0, 9242617, d)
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
	bz = Fn20429(m, l0, h, s+-28)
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
	Fn20536(m, l0, 0, 8958648, s+-32)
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
	az = Fn20060(m, b, 10, S, R, 0)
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
	aG = Fn20060(m, b, 76, U, t, U)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	X = aG + 1
	goto l
m:
	F = 0
	aL = Fn20060(m, b, 15, F, F, F)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	p = aL
	goto e
n:
	Y = 9355702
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
	aY = Fn20060(m, b, 77, 0, i, G)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
s:
	ad = 0
	a3 = Fn20060(m, b, 73, ad, i, ad)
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
	f = Fn19876(m, ag, 52)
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
	bf = Fn20515(m, l0, 14106, B)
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
	bb = Fn20498(m, ag, B, J, J)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn20420(m, l0, 53, bb, f)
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
	Fn19857(m, bx, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto i
u:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Fn19876(m, bk, 52)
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
	ao = 25702520
	goto K
B:
	bH = Fn20060(m, b, 69, aq, ap, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn20723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, O, az, aA, aB, aC, aD, aE, aF, b, aG, P, y, aH, Q, R int32
	var S, T, U, aI, V, W, X, aJ, aK, d, Y, e, Z, p, aa, j int32
	var aL, aM, ab, ac, ad, ae, f, q, aN, af, aO, aP, aQ, r, ag, z int32
	var aR, ah, aS, aT, aU, s, ai, A, aV, aW, aX, aY, k, aj, B, aZ int32
	var a0, a1, a2, l, ak, C, a3, al, a4, a5, a6, t, am, u, a7, a8 int32
	var a9, an, ao, D, ba, bb, bc, bd, n, ap, aq, be, bf, v, bg, bh int32
	var bi, bj, o, ar, as, E, bk, bl, bm, bn, g, F, G, H, bo, bp int32
	var bq, br, h, I, w, bs, bt, bu, at, bv, bw, bx, by, i, J, bz int32
	var au, bA, bB, bC, av, bD, bE, bF, bG, aw, bH, K, bI, bJ, ax, ay int32
	var x, bK, bL, bM, bN, L, bO, N, bP int32
	_, _, _, _, _, _, _, _, _ = aS, aW, a0, a4, bb, be, bl, bp, bw
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		goto i
	}
	b = O
j:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if y == 0 {
		goto k
	}
	R = y - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(R)
	S = R & 255
	T = *(*int32)(unsafe.Add(a, uint32(c+S<<2)+136))
	if S != 0 {
		goto l
	}
	U = T
m:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	V = aI + 1
	d = U
	Y = V
	e = V
n:
	Z = 1
	p = Y + Z
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	aa = *(*int32)(unsafe.Add(a, uint32(c)+64))
	j = aa - Z
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	Fn20766(m, l0, l2, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn20766(m, l0, l4, e)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if l1 == 55 {
		goto o
	}
	ab = 58
p:
	if l1 == 58 {
		goto q
	}
	ac = ab
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	ae = ad & 1
	if ae != 0 {
		goto s
	}
	f = l1
t:
	if ad&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN <= q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = aQ + q*20
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r))) = 52
	ag = q
v:
	switch f - 55 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	case 3:
		goto y
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a3 <= C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = a6 + C*20
	am = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(t))) = 9
A:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+87)))
	if a8 != 0 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = a9 + ag*20
C:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = u
	if f == 58 {
		goto D
	}
	ao = l5
E:
	if f == 55 {
		goto F
	}
	D = ao
G:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ba <= u {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = bd + u*20
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(n))) = 51
c:
	aq = 0
	be = Fn20477(m, b, 118, aq, p, aq, 9355702, -1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bg <= v {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v + 1
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = bj + v*20
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(o))) = 58
	as = v
J:
	if l1 != 58 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bk <= E {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E + 1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = bn + E*20
	F = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(F)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(F)
d:
	if ae != 0 {
		goto L
	}
	G = 107
M:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bo <= H {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H + 1
	br = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = br + H*20
	I = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(I)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(I)
O:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+87)))
	if bt != 0 {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	at = bu + as*20
Q:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = w
	bv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bv <= w {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w + 1
	by = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = by + w*20
	J = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(J)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(J)
S:
	bz = *(*int32)(unsafe.Add(a, uint32(P)+8))
	au = Fn20086(m, c, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if au == 0 {
		goto T
	}
	av = au
U:
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+87)))
	if bE == 0 {
		goto V
	}
W:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < K {
		goto X
	}
Y:
	ax = 0
	ay = ax - aa
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+64))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if bK+bL < ax {
		goto Z
	}
	bN = *(*int32)(unsafe.Add(a, uint32(x)+72))
	*(*int32)(unsafe.Add(a, uint32(bN+ay<<2))) = K
e:
	if d == 0 {
		goto f
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(L) {
		goto f
	}
	bO = L + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(c+L<<2)+136)) = d
f:
	if e == 0 {
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(N) {
		goto g
	}
	bP = N + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(c+N<<2)+136)) = e
g:
	return
i:
	az = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if az != 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+80)))
	if aB&8 != 0 {
		goto h
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	aD = aC | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(aD)
h:
	aE = Fn20048(m, c)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		b = aE
		goto j
	}
a:
	return
l:
	W = 2
	X = y - W
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(X)
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aK = *(*int32)(unsafe.Add(a, uint32(c+X&255<<(uint(W)%32))+136))
	d = T
	Y = aJ
	e = aK
	goto n
k:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Q = aH + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	U = Q
	goto m
o:
	ab = 57
	goto p
q:
	ac = 56
	goto r
s:
	f = ac
	goto t
u:
	af = 0
	aO = Fn20060(m, b, 52, d, af, af)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ag = aO
	goto v
x:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ <= B {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = a2 + B*20
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l))) = 51
	goto b
w:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV <= A {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A + 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = aY + A*20
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k))) = 52
	goto b
y:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(aR <= z) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = z + 1
		aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
		s = aU + z*20
		ai = 0
		*(*int32)(unsafe.Add(a, uint32(s)+16)) = ai
		*(*int32)(unsafe.Add(a, uint32(s)+12)) = ai
		*(*int32)(unsafe.Add(a, uint32(s)+8)) = l5
		*(*int64)(unsafe.Add(a, uint32(s))) = 9
		goto b
	}
	ah = 0
	aS = Fn20060(m, b, 9, ah, l5, ah)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
ab:
	aW = Fn20060(m, b, 52, e, l5, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
aa:
	a0 = Fn20060(m, b, 51, e, l5, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
z:
	al = 0
	a4 = Fn20060(m, b, 9, al, j, al)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto A
B:
	an = 25702520
	goto C
D:
	ao = j
	goto E
F:
	D = j
	goto G
H:
	bb = Fn20060(m, b, 51, e, D, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto c
I:
	bh = Fn20060(m, b, 58, p, 0, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	as = bh
	goto J
K:
	bl = Fn20060(m, b, f, e, l5, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto d
L:
	G = 108
	goto M
N:
	bp = Fn20060(m, b, G, l3, d, d)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto O
P:
	at = 25702520
	goto Q
R:
	bw = Fn20060(m, b, f, e, l5, d)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto S
T:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	av = bC
	goto U
V:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aw = bF + bG*20
	*(*int32)(unsafe.Add(a, uint32(aw-4))) = av
	bH = 254
	*(*uint8)(unsafe.Add(a, uint32(aw-19))) = uint8(bH)
	goto W
X:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bJ = 128
	*(*uint16)(unsafe.Add(a, uint32(bI+K*20-18))) = uint16(bJ)
	goto Y
Z:
	Fn20617(m, x, b, ay)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn20856(m *base.Module, l0 int32) int32 {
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
	p = Fn20055(m, i, aV, aX)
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
	a1 = Fn20510(m, l0, p)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 14107
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14108
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+132))
	if af < ad {
		goto p
	}
	a7 = Fn20461(m, b+68, j)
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
	Fn20516(m, l0, ah, b+32)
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
	H = Fn20622(m, i, aj, 0)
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
	q = Fn20433(m, l0, bi, H, l, l, l, l, l, l)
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
	Fn20516(m, l0, q, 0)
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
	Fn20320(m, i, q, 1)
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
	U = Fn20488(m, b+32, b1)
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
	b4 = Fn20488(m, b+32, b3)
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
	b7 = Fn20488(m, b+32, b6)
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
	ca = Fn20489(m, b+32, b9)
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
	cd = Fn20489(m, b+32, cc)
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
	Fn20319(m, i, B)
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
	Fn19917(m, l0, 9242617, b+16)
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
	Fn20516(m, l0, bM, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14108
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S & -134254609
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	if S&524288 != 0 {
		goto P
	}
	aQ = 14107
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = *(*int32)(unsafe.Add(a, uint32(bS)+132))
	if aR < aO {
		goto R
	}
	bU = Fn20461(m, b+68, n)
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
	Fn19917(m, r, 9242617, b)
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
func Fn20978(m *base.Module, l0 int32, l1 int32) int32 {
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
	bx = Fn19861(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	if bx != 0 {
		U = as
		goto d
	}
	V = Fn19863(m, b6<<3|1)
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
	bv = Fn19881(m, 8836740, 0)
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
	bP = Fn19882(m, 6, b+aH, 8961680, G+16)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	bR = Fn27955(m, bP)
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
	bG = Fn19882(m, 6, b+aB, 8961680, G)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	bI = Fn27955(m, bG)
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
func Fn21928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn21947(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if f == 0 {
		g = an
		goto b
	}
	A = Fn21952(m, f, 0, l1, 520)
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
	cg = 8640563
A:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cg
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	Fn21447(m, l0, 8578020, h+-32)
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
	Fn21948(m, f)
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
	co = Fn21950(m, f, 1, h+-12, 32768)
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
	cx = Fn21950(m, f, 1, b+52, 32776)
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
		p = 23805296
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
	Fn21447(m, l0, 9262170, b)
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
	Fn21447(m, l0, 9262170, d)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	g = 5
	goto b
B:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ao = Fn21692(m, l0, cq, h+-13, l1)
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
	cI = Fn21950(m, f, 6, b+48, 2)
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
	cO = Fn21950(m, f, 5, b+84, 64)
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
	cQ = Fn27955(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cQ
	if aw == 0 {
		goto f
	}
	cR = 8438660
	if k == 0 {
		goto T
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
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
	cW = Fn21950(m, f, 7, b+88, 64)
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
	c3 = Fn21950(m, f, 10, b+92, 0)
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
	c6 = Fn21686(m, b+56, l3)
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
	p = 23805328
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
	cF = *(*int32)(unsafe.Add(a, _consts[113]))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if cG&16 != 0 {
		u = i
		q = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn21447(m, l0, 9215948, b+32)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e = 4
	goto c
F:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	au = Fn21766(m, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	cC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	av = Fn21692(m, l0, cC, b+111, l1)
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
	p = 23805392
	goto d
I:
	p = 23805360
	goto d
H:
	at = 23804752
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	i = j
	o = at
	goto g
G:
	as = 23804720
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	i = j
	o = as
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn21447(m, l0, 9262205, b+16)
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
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[114]))))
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
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[114]))))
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
	D = 8438661
	E = k
	aK = aJ
ak:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[115]))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[115]))))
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
	cZ = Fn27955(m, w)
	a = m.M
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+103)) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	goto f
aa:
	aR = Fn21685(m, l0, b+56, 0)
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
	c5 = Fn27955(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5
	goto ad
l:
	aS = Fn21950(m, f, 2, h+-4, 64)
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
	Fn21447(m, l0, 9262241, h+-48)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	g = 5
	goto b
am:
	aW = Fn21950(m, f, 3, h+-8, 64)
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
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[116]))))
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
	d1 = Fn21557(m, bU, b5, y, y, cf, 2, l3+4)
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
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[116]))))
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
	bc = Fn21557(m, a0, a1, r, r, bb, 1, l3+4)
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
	Fn21558(m, l3+4)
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
	d5 = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[117])))
	cg = d5
	goto A
}
func Fn21973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	W = 9355702
v:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = W
	t = Fn21620(m, 8560938, b+192)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	aN = Fn27955(m, t)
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
	c = Fn21970(m, l3)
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
	n = Fn21620(m, 8560941, b+160)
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
	O = 9355702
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
	Q = Fn21767(m, l0, b+480, 12)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if Q != 0 {
		w = Q
		goto c
	}
	R = Fn22098(m, b+480, 12, b+236, b+232)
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
	T = 9355702
C:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = T
	s = Fn21620(m, 8560941, b+208)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if s == 0 {
		goto D
	}
	aH = Fn27955(m, s)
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
	u = Fn21620(m, 8560938, b+176)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	aU = Fn27955(m, u)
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
	an = Fn21970(m, am)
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
	z = 8459350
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
	af = m.T0[l8].(func(*base.Module, int32, int32, int32) int32)(m, b+560, 9355702, 0)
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
	ag = Fn21620(m, 8560941, b+144)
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
	bc = Fn27955(m, v)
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
	bl = Fn21620(m, 8560938, b+96)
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
	bn = Fn27955(m, p)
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
	i = Fn21970(m, al)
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
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[115]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[115]))))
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
	bj = Fn21620(m, 8560882, b+112)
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
	l = Fn21970(m, by)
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
	bF = Fn22104(m, b+216, 9273648, b+32)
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
	bC = Fn22104(m, b+216, 9273555, b - -64)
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
	G = Fn21970(m, ap)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if G == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	aq = Fn22104(m, b+216, 9273541, b+16)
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
	as = Fn22104(m, b+216, 8560103, b)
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
	at = Fn22103(m, b+216, 8779748)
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
	Fn21905(m, b+216)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn23644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aA, b, I, aB, aC, aD, J, K, L, N, e, aE, aF, O, l, P int32
	var aG, aH, aI, aJ, aK, f, Q, aL, n, aM, aN, aO, aP, aQ, o, R int32
	var aR, aS, aT, aU, aV, y, aW, aX, c, S, p, T, aY, aZ, a0, a1 int32
	var a2, g, z, U, V, W, X, Y, a3, A, a4, h, a5, a6, a7, a8 int32
	var a9, q, Z, ba, bb, bc, bd, be, bf, bg, bh, B, bi, bj, aa, bk int32
	var bl, bm, ab, ac, r, bn, bo, bp, bq, br, bs, bt, bu, bv, i, C int32
	var ad, ae, af, ag, ah, bw, D, bx, j, by, bz, bA, bB, bC, E, s int32
	var ai, bD, aj, ak, bE, bF, bG, bH, al, t, am, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, u, an, bR, bS, bT, bU, bV, d, bW, bX, bY, bZ int32
	var ao, F, b0, b1, b2, ap, aq, v, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, ar, w, as, cg, ch, ci, cj, ck, cl, G, at int32
	var cm, H, au, cn, av, aw, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var ax, cy, cz, cA, cB, x, ay, cC, cD, cE, cF, cG, k, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, az, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aJ, aP, aU, a1, a8, bd, bg, bs, bu, bB, bE, bL, bP, bU, bX, b8
	_, _, _, _, _, _, _ = ca, cj, cq, cu, cA, cF, cK
	aA = m.G0
	b = aA - 672
	m.G0 = b
	I = Fn23648(m, b+656, l4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch aC {
	case 0:
		L = 9355702
		goto c
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	e = Fn26784(m, 8473429, N, l5)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < aF {
		goto e
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+608)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = b + 609
	l = b + 592
	P = 9215187
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	aG = Fn27955(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aJ = Fn25397(m, b+600, aH, aI, l5)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	f = b + 584
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if Q == -1 {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[118])))
	n = aL
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n == 0 {
		goto t
	}
	aM = Fn27955(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aM
u:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = Fn25397(m, b+600, aN, aO, l5)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	o = b + 576
	R = 9215187
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	aR = Fn27955(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aU = Fn25397(m, b+600, aS, aT, l5)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	y = Fn26784(m, 9132303, 8994915, l5)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = aX
	c = b + 460
	base.MemoryFill(m, c, int32(0), int32(112))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = b + 413
	*(*uint16)(unsafe.Add(a, uint32(b)+412)) = uint16(S)
	p = b + 396
	T = 9212294
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	aY = Fn27955(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a1 = Fn25397(m, b+404, aZ, a0, b+572)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	g = b + 388
	z = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if z == -1 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if U != 0 {
		goto w
	}
	X = -1
	if z < 0 {
		A = X
		goto f
	}
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l1)+8)))
	if Y < 0 {
		A = X
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[119])))
	A = a3 + Y
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[120])))
	h = a4
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h == 0 {
		goto x
	}
	a5 = Fn27955(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a5
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = Fn25397(m, b+404, a6, a7, b+572)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	q = b + 380
	Z = 8469219
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	ba = Fn27955(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bd = Fn25397(m, b+404, bb, bc, b+572)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+404))
	bg = Fn26786(m, y, bf, c, b+572)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b + 333
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(B)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if bi <= B {
		goto z
	}
	i = b + 316
	C = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if C == -1 {
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ad != 0 {
		goto B
	}
	ag = -1
	if C < 0 {
		D = ag
		goto h
	}
	ah = int32(*(*int16)(unsafe.Add(a, uint32(l1)+8)))
	if ah < 0 {
		D = ag
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[119])))
	D = bw + ah
h:
	bx = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[120])))
	j = bx
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j == 0 {
		goto C
	}
	by = Fn27955(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = by
D:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bB = Fn25397(m, b+324, bz, bA, l5)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
E:
	E = *(*int32)(unsafe.Add(a, uint32(b)+324))
	s = Fn27955(m, E)
	a = m.M
	if 8 <= s {
		goto F
	}
	ak = s
G:
	bE = Fn25397(m, b+600, E, ak, l5)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bG == 2 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bH
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b + 265
	*(*uint16)(unsafe.Add(a, uint32(b)+264)) = uint16(al)
	t = b + 248
	am = 8507061
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	bI = Fn27955(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bL = Fn25397(m, b+256, bJ, bK, b+312)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+600))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+652))
	bP = Fn25397(m, b+256, bN, bO, b+312)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	u = b + 240
	an = 8615050
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	bR = Fn27955(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bU = Fn25397(m, b+256, bS, bT, b+312)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d = b + 128
	base.MemoryFill(m, d, int32(0), int32(112))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+256))
	bX = Fn26786(m, e, bW, d, b+312)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(bZ)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 24307284
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = ao
	F = b + 312
	if F != 0 {
		goto H
	}
I:
	v = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if b3 <= 0 {
		goto J
	}
	Fn26629(m, b - -64)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
K:
	b8 = Fn26655(m, l4+640, b - -64)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn26647(m, b - -64)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn26767(m, d)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	if cd == 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn25407(m, ce)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
j:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 137
	w = b + 56
	as = 8507061
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	cg = Fn27955(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cj = Fn25397(m, b+128, ch, ci, l5)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch cl {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
N:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+600))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+652))
	cu = Fn25397(m, b+128, cs, ct, l5)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cw != 2 {
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if cx == 0 {
		goto b
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 73
	cy = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cA = Fn25397(m, b - -64, cy, cz, l5)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	x = b + 32
	ay = 9212522
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	cC = Fn27955(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	cE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cF = Fn25397(m, b - -64, cD, cE, l5)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	k = b + 24
	*(*int32)(unsafe.Add(a, uint32(k))) = l3
	if l3 == 0 {
		goto O
	}
	cH = Fn27955(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cH
P:
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cK = Fn25397(m, b - -64, cI, cJ, l5)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn26788(m, e, cM, I, b+256)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if cO == 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn25407(m, cP)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn26788(m, e, cR, I, b - -64)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cT != 1 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az <= 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = az
l:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if cU != 0 {
		goto Q
	}
R:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+332)))
	if cX != 0 {
		goto S
	}
T:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+412)))
	if c0 != 0 {
		goto U
	}
V:
	Fn26767(m, c)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if y != 0 {
		goto W
	}
X:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+608)))
	if c5 == 0 {
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	Fn25407(m, c6)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
e:
	if e != 0 {
		goto Y
	}
m:
	m.G0 = b + 672
	return
c:
	N = L
	goto d
p:
	L = l0 + 19
	goto c
q:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if J != 0 {
		goto Z
	}
	K = 9355702
aa:
	N = K
	goto d
Z:
	K = J
	goto aa
r:
	n = 9355702
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto u
v:
	h = 9355702
	goto g
w:
	V = *(*int32)(unsafe.Add(a, uint32(U)+52))
	if V != 0 {
		goto ab
	}
	W = 9355702
ac:
	h = W
	goto g
ab:
	W = V
	goto ac
x:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto y
z:
	bj = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+132)) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 24307284
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	if l5 != 0 {
		goto ad
	}
ae:
	r = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	bn = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bn <= 0 {
		goto af
	}
	Fn26629(m, b+128)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
ag:
	bs = Fn25403(m, b+324, b+128, l5)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn26647(m, b+128)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto E
ad:
	bk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bk {
		r = aa
		goto n
	}
	if c != 0 {
		goto ah
	}
	ac = 1
ai:
	*(*int32)(unsafe.Add(a, uint32(l5))) = ac
	goto ae
ah:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ab = Fn26820(m, bl+20, bm, b - -64)
	a = m.M
	if ab != 0 {
		r = ab
		goto n
	}
	ac = 17
	goto ai
af:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = r
	bo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn26639(m, b+128, 1, b+256, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bq
	goto ag
A:
	j = 9355702
	goto i
B:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if ae != 0 {
		goto aj
	}
	af = 9355702
ak:
	j = af
	goto i
aj:
	af = ae
	goto ak
C:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	goto D
F:
	ai = s - 7
	bD = Fn27948(m, E+ai, 8643035)
	a = m.M
	if bD != 0 {
		goto al
	}
	aj = ai
am:
	ak = aj
	goto G
al:
	aj = s
	goto am
H:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 0 < b0 {
		v = ao
		goto k
	}
	if d != 0 {
		goto an
	}
	aq = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(F))) = aq
	goto I
an:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ap = Fn26820(m, b1+20, b2, b+668)
	a = m.M
	if ap != 0 {
		v = ap
		goto k
	}
	aq = 17
	goto ao
J:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = v
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+668))
	Fn26639(m, b - -64, 1, b+664, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b6
	goto K
o:
	co = *(*int32)(unsafe.Add(a, uint32(aw)))
	cp = *(*int32)(unsafe.Add(a, uint32(av)))
	cq = Fn25397(m, b+128, co, cp, l5)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto N
M:
	H = b + 40
	au = 8448655
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	cn = Fn27955(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = cn
	av = b + 44
	aw = H
	goto o
L:
	G = b + 48
	at = 8423026
	*(*int32)(unsafe.Add(a, uint32(G))) = at
	cm = Fn27955(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cm
	av = b + 52
	aw = G
	goto o
O:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	goto P
Q:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn25407(m, cV)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto R
S:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn25407(m, cY)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto T
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	Fn25407(m, c1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto V
W:
	Fn26767(m, y)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto X
Y:
	Fn26767(m, e)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn24192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, b, I, f, c, af, n, ag, ah, o, ai, aj, p, J, ak, al int32
	var am, an, q, ao, ap, aq, r, s, ar, t, K, u, g, L, N, as int32
	var at, au, av, v, aw, ax, ay, az, w, aA, aB, aC, aD, aE, x, aF int32
	var aG, aH, aI, aJ, d, aK, aL, y, aM, aN, aO, aP, z, h, aQ, aR int32
	var aS, aT, O, aU, aV, aW, P, Q, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, R, S, a6, a7, e, a8, a9, A, ba, bb, bc, B, i, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, j, bt int32
	var T, C, D, U, k, V, W, X, bu, bv, bw, Y, bx, by, bz, bA int32
	var Z, bB, bC, bD, E, bE, bF, bG, bH, bI, aa, F, ab, bJ, bK, bL int32
	var l, G, bM, bN int32
	var ac, H, ad int64
	_, _, _, _, _, _, _ = ap, ax, aG, aU, bB, bF, bK
	ae = m.G0
	b = ae - 400
	m.G0 = b
	I = 192
	if l3&I != I {
		l = l3
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = l3
g:
	switch c&15 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2, 6, 12:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	default:
	}
b:
	m.G0 = b + 400
	return
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	m.T0[bN].(func(*base.Module, int32, int64))(m, G, base.I64_extend_i32_u(l<<8&65280)|(base.I64_extend_i32_u(l<<16&-16777216)|base.I64_extend_i32_u(l&-65536)<<32))
	a = m.M
	goto b
s:
	bK = Fn24171(m, b+8)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
t:
	Fn24193(m, l0, l1, l2, q)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
d:
	F = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = 192
	if F&ab == ab {
		c = F
		goto g
	}
	l = F
	goto c
p:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = bI + int32(uint32(c)>>11)&2097148
	goto d
r:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bs != 0 {
		goto u
	}
v:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if 31 < uint32(bD) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if bE == 0 {
		goto w
	}
	Fn24193(m, l0, l1, l2, E)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
q:
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = br
	goto d
o:
	a7 = m.G0
	e = a7 - 112
	m.G0 = e
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	A = a9 + int32(uint32(c)>>12)&1048574
	if c&256 == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A + 4
	B = l0 + 640
	i = Fn26092(m, e+12, e+8, B)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = be
	bf = Fn26094(m, i, B)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto e
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 0
	Fn26093(m, i)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.G0 = e + 112
	goto b
n:
	aJ = m.G0
	d = aJ - 112
	m.G0 = d
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	y = aL + int32(uint32(c)>>12)&1048574
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	Fn24192(m, l0, l1, l2, aM<<16|aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aP != 0 {
		goto A
	}
B:
	m.G0 = d + 112
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w != 0 {
		goto C
	}
D:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if 31 < uint32(aE) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if aF == 0 {
		goto E
	}
	Fn24193(m, l0, l1, l2, x)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		goto F
	}
G:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if 31 < uint32(av) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if aw == 0 {
		goto H
	}
	Fn24193(m, l0, l1, l2, v)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != 0 {
		goto I
	}
J:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if 31 < uint32(an) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if ao != 0 {
		goto t
	}
	if q == 0 {
		goto b
	}
	ap = Fn26530(m, q, l1, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	m.T0[aj].(func(*base.Module, int32, int64))(m, o, base.I64_extend_i32_u(c&-256))
	a = m.M
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	m.T0[ah].(func(*base.Module, int32, int64))(m, n, base.I64_extend_i32_u(c&-256)<<32|83887360)
	a = m.M
	goto b
j:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if 0 < af {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 5
	goto b
I:
	J = -16777216
	*(*int64)(unsafe.Add(a, uint32(l0)+400)) = base.I64_extend_i32_u(c<<16&J | 1280)
	*(*int64)(unsafe.Add(a, uint32(l0)+392)) = base.I64_extend_i32_u(int32(uint32(c)>>8)&65280) | base.I64_extend_i32_u(c&J)<<32 | 83886080
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	m.T0[al].(func(*base.Module, int32, int32, int32))(m, p, l0+392, 2)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		goto J
	}
a:
	return
F:
	s = int32(uint32(c)>>8) & 31
	if s != 0 {
		goto K
	}
L:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m.T0[at].(func(*base.Module, int32, int32, int32))(m, r, l0+392, s)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto G
K:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = ar + int32(uint32(c)>>11)&2097148
	K = s
	u = l0 + 392
M:
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	L = g & 255
	if uint32(L) <= 191 {
		goto N
	}
	ac = base.I64_extend_i32_u(g & -256)
	if g&15 != 1 {
		H = ac
		goto f
	}
	H = ac<<32 | 83887360
f:
	*(*int64)(unsafe.Add(a, uint32(u))) = H
	N = K - 1
	if N != 0 {
		t = t + 4
		K = N
		u = u + 8
		goto M
	}
	goto L
N:
	H = base.I64_extend_i32_u(L<<8) | (base.I64_extend_i32_u(g<<16&-16777216) | base.I64_extend_i32_u(g&-65536)<<32)
	goto f
H:
	if v == 0 {
		goto b
	}
	ax = Fn26530(m, v, l1, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
C:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	m.T0[aC].(func(*base.Module, int32, int32, int32))(m, w, aA+int32(uint32(c)>>10)&4194296, int32(uint32(c)>>8)&31)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto D
E:
	if x == 0 {
		goto b
	}
	aG = Fn26530(m, x, l1, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y + 4
	z = l0 + 640
	h = Fn26092(m, d+12, d+8, z)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR
	aS = Fn26094(m, h, z)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto O
	}
P:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if R&1 != 0 {
		goto Q
	}
	S = R & 30
R:
	*(*uint16)(unsafe.Add(a, uint32(l0)+328)) = uint16(S)
	Fn26093(m, h)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto B
O:
	O = l0 + 324
S:
	aU = Fn26653(m, O, h+24)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	P = int32(*(*int16)(unsafe.Add(a, uint32(l0)+328)))
	if P < 0 {
		goto T
	}
	Q = P >> 5
U:
	Fn26690(m, O, Q)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24193(m, l0, l1, l2, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn24193(m, l0, l1, l2, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	Fn24192(m, l0, l1, l2, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn26094(m, h, z)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto S
	}
	goto P
T:
	Q = aW
	goto U
Q:
	S = 2
	goto R
x:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(A)+2)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	Fn24192(m, l0, l1, l2, ba|bb<<16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto y
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = i + 24
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24193(m, l0, l1, l2, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if 32 <= uint32(bj) {
		goto V
	}
W:
	bm = *(*int32)(unsafe.Add(a, uint32(i)+92))
	Fn24192(m, l0, l1, l2, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn26094(m, i, B)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto e
	}
	goto z
V:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn24193(m, l0, l1, l2, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto W
u:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = -1
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23942760
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	if l1 <= l2 {
		goto X
	}
Y:
	bB = Fn24171(m, b+8)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto v
X:
	T = l0 + 640
	C = l1
Z:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(C)
	D = b + 8
	U = 0
	*(*int32)(unsafe.Add(a, uint32(D)+360)) = U
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = U
	k = *(*int32)(unsafe.Add(a, uint32(D)+364))
	if k != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b + 8
	X = b + 6
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = X
	bu = Fn24174(m, b+8, T)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 0 < bw {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+12))
	m.T0[bz].(func(*base.Module, int32, int32, int32))(m, Y, bx, bu-1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Z = C + 1
	if l2+1 != Z {
		C = Z
		goto Z
	}
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(k)+132)) = 0
	V = int32(*(*uint16)(unsafe.Add(a, uint32(k)+8)))
	if V&1 != 0 {
		goto ac
	}
	W = V & 30
ad:
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(W)
	goto ab
ac:
	W = 2
	goto ad
w:
	if E == 0 {
		goto b
	}
	bF = Fn26530(m, E, l1, l2)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24446(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, b, aP, aQ, x, aR, V, W, X, Y, Z, n, g, aS, aT, c int32
	var D, E, aa, ab, aU, ac, o, p, ad, aV, ae, F, aW, aX, aY, f int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, af, a9, ag, ba, ah, G int32
	var bb, H, ai, aj, bc, ak, bd, be, al, bf, bg, bh, bi, bj, d, am int32
	var I, an, bk, ao, ap, J, aq, bl, bm, bn, K, bo, bp, bq, br, ar int32
	var as, bs, bt, bu, y, bv, bw, bx, by, q, at, bz, bA, bB, L, bC int32
	var bD, bE, bF, au, bG, bH, bI, z, bJ, bK, bL, bM, s, N, bN, av int32
	var bO, bP, O, bQ, bR, bS, bT, bU, h, bV, aw, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, P, ax int32
	var ay, r, cf, az, cg, ch, Q, ci, cj, ck, cl, cm, cn, R, aA, co int32
	var cp, cq, t, aB, cr, cs, ct, u, cu, cv, cw, cx, cy, cz, aC, cA int32
	var cB, cC, cD, cE, cF, aD, i, cG, cH, j, cI, aE, A, v, B, aF int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, S int32
	var cY, cZ, c0, aG int32
	var w, k, aH, e, aI, l, aJ, C, T, aK, U, aL, aM, aN, c1 float64
	_, _, _, _, _, _, _ = bX, bZ, b1, b3, ca, cc, cN
	aO = m.G0
	b = aO - 144
	m.G0 = b
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aP {
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if aQ != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if x != 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if V == 0 {
		goto g
	}
	X = V
	Y = l0 + 72
s:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if n <= 0 {
		goto t
	}
	g = Fn25405(m, n)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if g == 0 {
		goto u
	}
	if n != 0 {
		goto v
	}
w:
	c = Z
	w = float64(-1.84303902528e+17)
x:
	D = *(*int32)(unsafe.Add(a, uint32(c)+68))
	E = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(aa)
	ab = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn24878(m, c, b+72)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ac = 0
	o = ac
	k = float64(1.838821689216e+17)
	p = ac
y:
	ad = o + g
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aV != 0 {
		e = k
		d = p
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(Y)))
	F = 0
	if o < F {
		f = F
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aW <= o {
		f = F
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+o<<2)))
	f = aY
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+36))
	a1 = m.T0[a0].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, f, w, D, E, 0, b+136)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto z
	}
	Fn24878(m, f, b+8)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		e = k
		d = p
		goto c
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if af&1 != 0 {
		goto A
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b)+76)))
	if ag&1 != 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = base.I32_extend16_s(af)
	if ah < 0 {
		goto B
	}
	G = ah >> 5
C:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	H = base.I32_extend16_s(ag)
	if H < 0 {
		goto D
	}
	ai = H >> 5
E:
	if G != ai {
		goto d
	}
	aj = b + 8
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H&2 != 0 {
		goto F
	}
	ak = bc
G:
	bd = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	if be&2 != 0 {
		goto H
	}
	al = bd
I:
	bf = Fn27942(m, al, ak, G<<1)
	a = m.M
	if base.B2i32(bf == 0) == 0 {
		goto d
	}
J:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+68))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bg != bh {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+72))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bi == bj {
		e = k
		d = p
		goto c
	}
d:
	aH = *(*float64)(unsafe.Add(a, uint32(b)+136))
	if base.F64_lt(aH, k) == 0 {
		e = k
		d = p
		goto c
	}
	e = aH
	d = f
c:
	am = o + 1
	if n != am {
		o = am
		k = e
		p = d
		goto y
	}
	if d != 0 {
		goto k
	}
	I = g
	an = n
K:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bk == 0 {
		goto k
	}
	ao = 1
	ap = an - ao
	if ap != 0 {
		I = I + ao
		an = ap
		goto K
	}
L:
	b1 = Fn26647(m, b+8)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = Fn26647(m, b+72)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn25407(m, g)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	P = b6
	ax = c
	aK = w
M:
	if P == 0 {
		goto g
	}
	ay = P
	r = ax
	U = aK
N:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if cf != 0 {
		goto O
	}
	az = Fn25405(m, 24)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if az == 0 {
		goto P
	}
	Q = Fn26999(m, az, 16737, 0, l1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = Q
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = cn
R:
	aA = 0
	co = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if co <= aA {
		t = aA
		goto S
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+0)))
	t = cq
S:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	cr = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if cr <= 1 {
		u = 0
		goto T
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	u = ct
T:
	cu = *(*int32)(unsafe.Add(a, uint32(r)+68))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+72))
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+36))
	cy = m.T0[cx].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, t, U, cu, cv, 0, b+72)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aC = 0
	cA = *(*int32)(unsafe.Add(a, uint32(r)+68))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+72))
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+36))
	cE = m.T0[cD].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, u, U, cA, cB, aC, b+8)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto U
	}
	aD = aC
V:
	if aD == 0 {
		goto W
	}
	i = Fn25405(m, 16)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cH {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
l:
	j = Fn25405(m, 16)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 0 {
		goto m
	}
	if 0 < aE {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
n:
	if i == 0 {
		goto b
	}
	Fn24872(m, i)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if S != 0 {
		goto X
	}
o:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aG
f:
	m.G0 = b + 144
	return
p:
	Fn25407(m, g)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
Y:
	if j == 0 {
		goto n
	}
	Fn24872(m, j)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto n
g:
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(cU)
	goto f
Z:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ay = x
	r = ce
	U = float64(-1.84303902528e+17)
	goto N
aa:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if W == 0 {
		goto Z
	}
	X = W
	Y = l0 + 72
	goto s
r:
	aR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aR == 2 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 27
	goto f
t:
	P = x
	ax = Z
	aK = float64(-1.84303902528e+17)
	goto M
a:
	return
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	Fn25407(m, g)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
v:
	base.MemoryFill(m, g, int32(0), n)
	goto w
z:
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(a3)
	e = k
	d = p
	goto c
A:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+76)))
	if a9&1 != 0 {
		goto J
	}
	goto d
B:
	G = ba
	goto C
D:
	ai = bb
	goto E
F:
	ak = b + 78
	goto G
H:
	al = b + 14
	goto I
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(h))) = T
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn27005(m, b7, h, l1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = Fn26647(m, b+8)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = Fn26647(m, b+72)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if b9 <= 0 {
		c = N
		w = T
		goto x
	}
	goto p
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if J == 0 {
		C = e
		s = d
		goto h
	}
	aq = 0
	bl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bl <= aq {
		K = aq
		goto ac
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+0)))
	K = bn
ac:
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	bq = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, K, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		l = e
		q = d
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	as = 0
	bs = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bs <= as {
		y = as
		goto ad
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+0)))
	y = bu
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+36))
	bx = m.T0[bw].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, y, w, D, E, 0, b+136)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		l = e
		q = d
		goto i
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+136))
	if base.F64_lt(aI, e) == 0 {
		l = e
		q = d
		goto i
	}
	l = aI
	q = y
i:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bz = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bz <= 1 {
		L = 0
		goto ae
	}
	bA = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	L = bB
ae:
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	bE = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, L, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		C = l
		s = q
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bG = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bG <= 1 {
		z = 0
		goto af
	}
	bH = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	z = bI
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(z)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+36))
	bL = m.T0[bK].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, z, w, D, E, 0, b+136)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		C = l
		s = q
		goto h
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+136))
	if base.F64_lt(aJ, l) != 0 {
		N = z
		T = aJ
		goto ag
	}
	C = l
	s = q
h:
	if s == 0 {
		goto L
	}
	N = s
	T = C
ag:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bN == 0 {
		goto ah
	}
ai:
	h = Fn25405(m, 16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != 0 {
		goto q
	}
	if 0 < aw {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
e:
	bX = Fn26647(m, b+8)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn26647(m, b+72)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto p
ah:
	av = Fn25405(m, 24)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if av == 0 {
		goto aj
	}
	O = Fn26999(m, av, 16737, 0, l1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bR {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = O
	goto ai
aj:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bP {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto e
ak:
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	m.T0[bT].(func(*base.Module, int32))(m, O)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto e
q:
	if aw <= 0 {
		goto ab
	}
	if h == 0 {
		goto e
	}
	Fn24872(m, h)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto e
O:
	R = ay
	goto R
P:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ch {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	m.T0[cl].(func(*base.Module, int32))(m, Q)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
U:
	aD = cy
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 27
	goto b
m:
	if 0 < aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	aL = *(*float64)(unsafe.Add(a, uint32(b)+72))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+8))
	A = base.F64_lt(aL, aM)
	if A != 0 {
		goto al
	}
	v = u
am:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	if A != 0 {
		goto an
	}
	aN = aM
ao:
	*(*float64)(unsafe.Add(a, uint32(i))) = aN
	if A != 0 {
		goto ap
	}
	B = t
aq:
	if A != 0 {
		goto ar
	}
	aF = b + 8
as:
	c1 = *(*float64)(unsafe.Add(a, uint32(aF)))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+68))
	cK = *(*int32)(unsafe.Add(a, uint32(v)+72))
	cL = *(*int32)(unsafe.Add(a, uint32(B)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+36))
	cN = m.T0[cM].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, B, c1, cJ, cK, 0, j)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn27005(m, cP, i, l1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn27005(m, cR, j, l1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cT {
		goto b
	}
	goto g
al:
	v = t
	goto am
an:
	aN = aL
	goto ao
ap:
	B = u
	goto aq
ar:
	aF = b + 72
	goto as
X:
	cY = *(*int32)(unsafe.Add(a, uint32(S)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	m.T0[cZ].(func(*base.Module, int32))(m, S)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn27326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	Fn27327(m, l8, l7, b+400)
	a = m.M
	if 32 <= uint32(l6) {
		x = b7
		for {
			Fn27328(m, l5+x, b+400)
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
			cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(F)%32))&c)+uint32(_consts[121])))
			G = *(*int32)(unsafe.Add(a, uint32(C)+8))
			H = 14
			co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(H)%32))&c)+uint32(_consts[122])))
			I = *(*int32)(unsafe.Add(a, uint32(C)+4))
			J = 6
			cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(J)%32))&c)+uint32(_consts[123])))
			K = *(*int32)(unsafe.Add(a, uint32(C)))
			L = 255
			N = 2
			cq = *(*int32)(unsafe.Add(a, uint32(K&L<<(uint(N)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(B))) = cm ^ (cn ^ (co ^ (cp ^ cq)))
			cr = *(*int32)(unsafe.Add(a, uint32(D)+4))
			cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(F)%32))&c)+uint32(_consts[121])))
			ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(H)%32))&c)+uint32(_consts[122])))
			cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(J)%32))&c)+uint32(_consts[123])))
			cv = *(*int32)(unsafe.Add(a, uint32(I&L<<(uint(N)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(B)+4)) = cr ^ (cs ^ (ct ^ (cu ^ cv)))
			cw = *(*int32)(unsafe.Add(a, uint32(D)+8))
			cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(F)%32))&c)+uint32(_consts[121])))
			cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(H)%32))&c)+uint32(_consts[122])))
			cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(J)%32))&c)+uint32(_consts[123])))
			cA = *(*int32)(unsafe.Add(a, uint32(G&L<<(uint(N)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(B)+8)) = cw ^ (cx ^ (cy ^ (cz ^ cA)))
			cB = *(*int32)(unsafe.Add(a, uint32(D)+12))
			cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(F)%32))&c)+uint32(_consts[121])))
			cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(H)%32))&c)+uint32(_consts[122])))
			cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(J)%32))&c)+uint32(_consts[123])))
			cF = *(*int32)(unsafe.Add(a, uint32(E&L<<(uint(N)%32))+uint32(_consts[124])))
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
			cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(S)%32))&d)+uint32(_consts[121])))
			T = *(*int32)(unsafe.Add(a, uint32(P)+8))
			U = 14
			cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(U)%32))&d)+uint32(_consts[122])))
			V = *(*int32)(unsafe.Add(a, uint32(P)+4))
			W = 6
			cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(W)%32))&d)+uint32(_consts[123])))
			X = *(*int32)(unsafe.Add(a, uint32(P)))
			Y = 255
			Z = 2
			cK = *(*int32)(unsafe.Add(a, uint32(X&Y<<(uint(Z)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(O))) = cG ^ (cH ^ (cI ^ (cJ ^ cK)))
			cL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
			cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(S)%32))&d)+uint32(_consts[121])))
			cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(U)%32))&d)+uint32(_consts[122])))
			cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(W)%32))&d)+uint32(_consts[123])))
			cP = *(*int32)(unsafe.Add(a, uint32(V&Y<<(uint(Z)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(O)+4)) = cL ^ (cM ^ (cN ^ (cO ^ cP)))
			cQ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
			cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(S)%32))&d)+uint32(_consts[121])))
			cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(U)%32))&d)+uint32(_consts[122])))
			cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(W)%32))&d)+uint32(_consts[123])))
			cU = *(*int32)(unsafe.Add(a, uint32(T&Y<<(uint(Z)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(O)+8)) = cQ ^ (cR ^ (cS ^ (cT ^ cU)))
			cV = *(*int32)(unsafe.Add(a, uint32(Q)+12))
			cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(S)%32))&d)+uint32(_consts[121])))
			cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(U)%32))&d)+uint32(_consts[122])))
			cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(W)%32))&d)+uint32(_consts[123])))
			cZ = *(*int32)(unsafe.Add(a, uint32(R&Y<<(uint(Z)%32))+uint32(_consts[124])))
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
			c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ae)%32))&e)+uint32(_consts[121])))
			af = *(*int32)(unsafe.Add(a, uint32(ab)+8))
			ag = 14
			c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ag)%32))&e)+uint32(_consts[122])))
			ah = *(*int32)(unsafe.Add(a, uint32(ab)+4))
			ai = 6
			c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ai)%32))&e)+uint32(_consts[123])))
			aj = *(*int32)(unsafe.Add(a, uint32(ab)))
			ak = 255
			al = 2
			c4 = *(*int32)(unsafe.Add(a, uint32(aj&ak<<(uint(al)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(aa))) = c0 ^ (c1 ^ (c2 ^ (c3 ^ c4)))
			c5 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
			c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(ae)%32))&e)+uint32(_consts[121])))
			c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ag)%32))&e)+uint32(_consts[122])))
			c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ai)%32))&e)+uint32(_consts[123])))
			c9 = *(*int32)(unsafe.Add(a, uint32(ah&ak<<(uint(al)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c5 ^ (c6 ^ (c7 ^ (c8 ^ c9)))
			da = *(*int32)(unsafe.Add(a, uint32(ac)+8))
			db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ae)%32))&e)+uint32(_consts[121])))
			dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(ag)%32))&e)+uint32(_consts[122])))
			dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ai)%32))&e)+uint32(_consts[123])))
			de = *(*int32)(unsafe.Add(a, uint32(af&ak<<(uint(al)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(aa)+8)) = da ^ (db ^ (dc ^ (dd ^ de)))
			df = *(*int32)(unsafe.Add(a, uint32(ac)+12))
			dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ae)%32))&e)+uint32(_consts[121])))
			dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ag)%32))&e)+uint32(_consts[122])))
			di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(ai)%32))&e)+uint32(_consts[123])))
			dj = *(*int32)(unsafe.Add(a, uint32(ad&ak<<(uint(al)%32))+uint32(_consts[124])))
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
			dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(aq)%32))&f)+uint32(_consts[121])))
			ar = *(*int32)(unsafe.Add(a, uint32(an)+8))
			as = 14
			dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(as)%32))&f)+uint32(_consts[122])))
			at = *(*int32)(unsafe.Add(a, uint32(an)+4))
			au = 6
			dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(au)%32))&f)+uint32(_consts[123])))
			av = *(*int32)(unsafe.Add(a, uint32(an)))
			aw = 255
			ax = 2
			do = *(*int32)(unsafe.Add(a, uint32(av&aw<<(uint(ax)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(am))) = dk ^ (dl ^ (dm ^ (dn ^ do)))
			dp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
			dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(aq)%32))&f)+uint32(_consts[121])))
			dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(as)%32))&f)+uint32(_consts[122])))
			ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(au)%32))&f)+uint32(_consts[123])))
			dt = *(*int32)(unsafe.Add(a, uint32(at&aw<<(uint(ax)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(am)+4)) = dp ^ (dq ^ (dr ^ (ds ^ dt)))
			du = *(*int32)(unsafe.Add(a, uint32(ao)+8))
			dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(aq)%32))&f)+uint32(_consts[121])))
			dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(as)%32))&f)+uint32(_consts[122])))
			dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(au)%32))&f)+uint32(_consts[123])))
			dy = *(*int32)(unsafe.Add(a, uint32(ar&aw<<(uint(ax)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(am)+8)) = du ^ (dv ^ (dw ^ (dx ^ dy)))
			dz = *(*int32)(unsafe.Add(a, uint32(ao)+12))
			dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(aq)%32))&f)+uint32(_consts[121])))
			dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(as)%32))&f)+uint32(_consts[122])))
			dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(au)%32))&f)+uint32(_consts[123])))
			dD = *(*int32)(unsafe.Add(a, uint32(ap&aw<<(uint(ax)%32))+uint32(_consts[124])))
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
			dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aC)%32))&g)+uint32(_consts[121])))
			aD = *(*int32)(unsafe.Add(a, uint32(az)+8))
			aE = 14
			dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aE)%32))&g)+uint32(_consts[122])))
			aF = *(*int32)(unsafe.Add(a, uint32(az)+4))
			aG = 6
			dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aG)%32))&g)+uint32(_consts[123])))
			aH = *(*int32)(unsafe.Add(a, uint32(az)))
			aI = 255
			aJ = 2
			dI = *(*int32)(unsafe.Add(a, uint32(aH&aI<<(uint(aJ)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(ay))) = dE ^ (dF ^ (dG ^ (dH ^ dI)))
			dJ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
			dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(aC)%32))&g)+uint32(_consts[121])))
			dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aE)%32))&g)+uint32(_consts[122])))
			dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aG)%32))&g)+uint32(_consts[123])))
			dN = *(*int32)(unsafe.Add(a, uint32(aF&aI<<(uint(aJ)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(ay)+4)) = dJ ^ (dK ^ (dL ^ (dM ^ dN)))
			dO = *(*int32)(unsafe.Add(a, uint32(aA)+8))
			dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aC)%32))&g)+uint32(_consts[121])))
			dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(aE)%32))&g)+uint32(_consts[122])))
			dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aG)%32))&g)+uint32(_consts[123])))
			dS = *(*int32)(unsafe.Add(a, uint32(aD&aI<<(uint(aJ)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(ay)+8)) = dO ^ (dP ^ (dQ ^ (dR ^ dS)))
			dT = *(*int32)(unsafe.Add(a, uint32(aA)+12))
			dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aC)%32))&g)+uint32(_consts[121])))
			dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aE)%32))&g)+uint32(_consts[122])))
			dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(aG)%32))&g)+uint32(_consts[123])))
			dX = *(*int32)(unsafe.Add(a, uint32(aB&aI<<(uint(aJ)%32))+uint32(_consts[124])))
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
			dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aO)%32))&h)+uint32(_consts[121])))
			aP = *(*int32)(unsafe.Add(a, uint32(aL)+8))
			aQ = 14
			d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aQ)%32))&h)+uint32(_consts[122])))
			aR = *(*int32)(unsafe.Add(a, uint32(aL)+4))
			aS = 6
			d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aS)%32))&h)+uint32(_consts[123])))
			aT = *(*int32)(unsafe.Add(a, uint32(aL)))
			aU = 255
			aV = 2
			d2 = *(*int32)(unsafe.Add(a, uint32(aT&aU<<(uint(aV)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(aK))) = dY ^ (dZ ^ (d0 ^ (d1 ^ d2)))
			d3 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
			d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aO)%32))&h)+uint32(_consts[121])))
			d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aQ)%32))&h)+uint32(_consts[122])))
			d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aS)%32))&h)+uint32(_consts[123])))
			d7 = *(*int32)(unsafe.Add(a, uint32(aR&aU<<(uint(aV)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(aK)+4)) = d3 ^ (d4 ^ (d5 ^ (d6 ^ d7)))
			d8 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
			d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aO)%32))&h)+uint32(_consts[121])))
			ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aQ)%32))&h)+uint32(_consts[122])))
			eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aS)%32))&h)+uint32(_consts[123])))
			ec = *(*int32)(unsafe.Add(a, uint32(aP&aU<<(uint(aV)%32))+uint32(_consts[124])))
			*(*int32)(unsafe.Add(a, uint32(aK)+8)) = d8 ^ (d9 ^ (ea ^ (eb ^ ec)))
			ed = *(*int32)(unsafe.Add(a, uint32(aM)+12))
			ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aO)%32))&h)+uint32(_consts[121])))
			ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aQ)%32))&h)+uint32(_consts[122])))
			eg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(aS)%32))&h)+uint32(_consts[123])))
			eh = *(*int32)(unsafe.Add(a, uint32(aN&aU<<(uint(aV)%32))+uint32(_consts[124])))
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
		er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a0)%32))&i)+uint32(_consts[121])))
		a1 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
		a2 = 14
		es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a2)%32))&i)+uint32(_consts[122])))
		a3 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
		a4 = 6
		et = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a4)%32))&i)+uint32(_consts[123])))
		a5 = *(*int32)(unsafe.Add(a, uint32(aX)))
		a6 = 255
		a7 = 2
		eu = *(*int32)(unsafe.Add(a, uint32(a5&a6<<(uint(a7)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(aW))) = eq ^ (er ^ (es ^ (et ^ eu)))
		ev = *(*int32)(unsafe.Add(a, uint32(aY)+4))
		ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a0)%32))&i)+uint32(_consts[121])))
		ex = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a2)%32))&i)+uint32(_consts[122])))
		ey = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a4)%32))&i)+uint32(_consts[123])))
		ez = *(*int32)(unsafe.Add(a, uint32(a3&a6<<(uint(a7)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ev ^ (ew ^ (ex ^ (ey ^ ez)))
		eA = *(*int32)(unsafe.Add(a, uint32(aY)+8))
		eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a0)%32))&i)+uint32(_consts[121])))
		eC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a2)%32))&i)+uint32(_consts[122])))
		eD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a4)%32))&i)+uint32(_consts[123])))
		eE = *(*int32)(unsafe.Add(a, uint32(a1&a6<<(uint(a7)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(aW)+8)) = eA ^ (eB ^ (eC ^ (eD ^ eE)))
		eF = *(*int32)(unsafe.Add(a, uint32(aY)+12))
		eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a0)%32))&i)+uint32(_consts[121])))
		eH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a2)%32))&i)+uint32(_consts[122])))
		eI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a4)%32))&i)+uint32(_consts[123])))
		eJ = *(*int32)(unsafe.Add(a, uint32(aZ&a6<<(uint(a7)%32))+uint32(_consts[124])))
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
		eL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(bc)%32))&j)+uint32(_consts[121])))
		bd = *(*int32)(unsafe.Add(a, uint32(a9)+8))
		be = 14
		eM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(be)%32))&j)+uint32(_consts[122])))
		bf = *(*int32)(unsafe.Add(a, uint32(a9)+4))
		bg = 6
		eN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(bg)%32))&j)+uint32(_consts[123])))
		bh = *(*int32)(unsafe.Add(a, uint32(a9)))
		bi = 255
		bj = 2
		eO = *(*int32)(unsafe.Add(a, uint32(bh&bi<<(uint(bj)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(a8))) = eK ^ (eL ^ (eM ^ (eN ^ eO)))
		eP = *(*int32)(unsafe.Add(a, uint32(ba)+4))
		eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(bc)%32))&j)+uint32(_consts[121])))
		eR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(be)%32))&j)+uint32(_consts[122])))
		eS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(bg)%32))&j)+uint32(_consts[123])))
		eT = *(*int32)(unsafe.Add(a, uint32(bf&bi<<(uint(bj)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(a8)+4)) = eP ^ (eQ ^ (eR ^ (eS ^ eT)))
		eU = *(*int32)(unsafe.Add(a, uint32(ba)+8))
		eV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(bc)%32))&j)+uint32(_consts[121])))
		eW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(be)%32))&j)+uint32(_consts[122])))
		eX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(bg)%32))&j)+uint32(_consts[123])))
		eY = *(*int32)(unsafe.Add(a, uint32(bd&bi<<(uint(bj)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(a8)+8)) = eU ^ (eV ^ (eW ^ (eX ^ eY)))
		eZ = *(*int32)(unsafe.Add(a, uint32(ba)+12))
		e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(bc)%32))&j)+uint32(_consts[121])))
		e1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(be)%32))&j)+uint32(_consts[122])))
		e2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(bg)%32))&j)+uint32(_consts[123])))
		e3 = *(*int32)(unsafe.Add(a, uint32(bb&bi<<(uint(bj)%32))+uint32(_consts[124])))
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
		e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(bo)%32))&k)+uint32(_consts[121])))
		bp = *(*int32)(unsafe.Add(a, uint32(bl)+8))
		bq = 14
		e6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(bq)%32))&k)+uint32(_consts[122])))
		br = *(*int32)(unsafe.Add(a, uint32(bl)+4))
		bs = 6
		e7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(bs)%32))&k)+uint32(_consts[123])))
		bt = *(*int32)(unsafe.Add(a, uint32(bl)))
		bu = 255
		bv = 2
		e8 = *(*int32)(unsafe.Add(a, uint32(bt&bu<<(uint(bv)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(bk))) = e4 ^ (e5 ^ (e6 ^ (e7 ^ e8)))
		e9 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
		fa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(bo)%32))&k)+uint32(_consts[121])))
		fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(bq)%32))&k)+uint32(_consts[122])))
		fc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(bs)%32))&k)+uint32(_consts[123])))
		fd = *(*int32)(unsafe.Add(a, uint32(br&bu<<(uint(bv)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(bk)+4)) = e9 ^ (fa ^ (fb ^ (fc ^ fd)))
		fe = *(*int32)(unsafe.Add(a, uint32(bm)+8))
		ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(bo)%32))&k)+uint32(_consts[121])))
		fg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(bq)%32))&k)+uint32(_consts[122])))
		fh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(bs)%32))&k)+uint32(_consts[123])))
		fi = *(*int32)(unsafe.Add(a, uint32(bp&bu<<(uint(bv)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(bk)+8)) = fe ^ (ff ^ (fg ^ (fh ^ fi)))
		fj = *(*int32)(unsafe.Add(a, uint32(bm)+12))
		fk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(bo)%32))&k)+uint32(_consts[121])))
		fl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(bq)%32))&k)+uint32(_consts[122])))
		fm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(bs)%32))&k)+uint32(_consts[123])))
		fn = *(*int32)(unsafe.Add(a, uint32(bn&bu<<(uint(bv)%32))+uint32(_consts[124])))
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
		fp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(bA)%32))&l)+uint32(_consts[121])))
		bB = *(*int32)(unsafe.Add(a, uint32(bx)+8))
		bC = 14
		fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(bC)%32))&l)+uint32(_consts[122])))
		bD = *(*int32)(unsafe.Add(a, uint32(bx)+4))
		bE = 6
		fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(bE)%32))&l)+uint32(_consts[123])))
		bF = *(*int32)(unsafe.Add(a, uint32(bx)))
		bG = 255
		bH = 2
		fs = *(*int32)(unsafe.Add(a, uint32(bF&bG<<(uint(bH)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(bw))) = fo ^ (fp ^ (fq ^ (fr ^ fs)))
		ft = *(*int32)(unsafe.Add(a, uint32(by)+4))
		fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(bA)%32))&l)+uint32(_consts[121])))
		fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(bC)%32))&l)+uint32(_consts[122])))
		fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(bE)%32))&l)+uint32(_consts[123])))
		fx = *(*int32)(unsafe.Add(a, uint32(bD&bG<<(uint(bH)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(bw)+4)) = ft ^ (fu ^ (fv ^ (fw ^ fx)))
		fy = *(*int32)(unsafe.Add(a, uint32(by)+8))
		fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(bA)%32))&l)+uint32(_consts[121])))
		fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(bC)%32))&l)+uint32(_consts[122])))
		fB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(bE)%32))&l)+uint32(_consts[123])))
		fC = *(*int32)(unsafe.Add(a, uint32(bB&bG<<(uint(bH)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(bw)+8)) = fy ^ (fz ^ (fA ^ (fB ^ fC)))
		fD = *(*int32)(unsafe.Add(a, uint32(by)+12))
		fE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(bA)%32))&l)+uint32(_consts[121])))
		fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(bC)%32))&l)+uint32(_consts[122])))
		fG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(bE)%32))&l)+uint32(_consts[123])))
		fH = *(*int32)(unsafe.Add(a, uint32(bz&bG<<(uint(bH)%32))+uint32(_consts[124])))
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
		fJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(bM)%32))&n)+uint32(_consts[121])))
		bN = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
		bO = 14
		fK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(bO)%32))&n)+uint32(_consts[122])))
		bP = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
		bQ = 6
		fL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(bQ)%32))&n)+uint32(_consts[123])))
		bR = *(*int32)(unsafe.Add(a, uint32(bJ)))
		bS = 255
		bT = 2
		fM = *(*int32)(unsafe.Add(a, uint32(bR&bS<<(uint(bT)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(bI))) = fI ^ (fJ ^ (fK ^ (fL ^ fM)))
		fN = *(*int32)(unsafe.Add(a, uint32(bK)+4))
		fO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(bM)%32))&n)+uint32(_consts[121])))
		fP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(bO)%32))&n)+uint32(_consts[122])))
		fQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(bQ)%32))&n)+uint32(_consts[123])))
		fR = *(*int32)(unsafe.Add(a, uint32(bP&bS<<(uint(bT)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(bI)+4)) = fN ^ (fO ^ (fP ^ (fQ ^ fR)))
		fS = *(*int32)(unsafe.Add(a, uint32(bK)+8))
		fT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(bM)%32))&n)+uint32(_consts[121])))
		fU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(bO)%32))&n)+uint32(_consts[122])))
		fV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(bQ)%32))&n)+uint32(_consts[123])))
		fW = *(*int32)(unsafe.Add(a, uint32(bN&bS<<(uint(bT)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(bI)+8)) = fS ^ (fT ^ (fU ^ (fV ^ fW)))
		fX = *(*int32)(unsafe.Add(a, uint32(bK)+12))
		fY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(bM)%32))&n)+uint32(_consts[121])))
		fZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(bO)%32))&n)+uint32(_consts[122])))
		f0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(bQ)%32))&n)+uint32(_consts[123])))
		f1 = *(*int32)(unsafe.Add(a, uint32(bL&bS<<(uint(bT)%32))+uint32(_consts[124])))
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
		f3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(bX)%32))&o)+uint32(_consts[121])))
		bY = *(*int32)(unsafe.Add(a, uint32(bV)+8))
		bZ = 14
		f4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(bZ)%32))&o)+uint32(_consts[122])))
		b0 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
		b1 = 6
		f5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(b1)%32))&o)+uint32(_consts[123])))
		b2 = *(*int32)(unsafe.Add(a, uint32(bV)))
		b3 = 255
		b4 = 2
		f6 = *(*int32)(unsafe.Add(a, uint32(b2&b3<<(uint(b4)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(bU))) = f2 ^ (f3 ^ (f4 ^ (f5 ^ f6)))
		f7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(bX)%32))&o)+uint32(_consts[121])))
		f9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(bZ)%32))&o)+uint32(_consts[122])))
		ga = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(b1)%32))&o)+uint32(_consts[123])))
		gb = *(*int32)(unsafe.Add(a, uint32(b0&b3<<(uint(b4)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(bU)+4)) = f7 ^ (f8 ^ (f9 ^ (ga ^ gb)))
		gc = *(*int32)(unsafe.Add(a, uint32(b)+8))
		gd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(bX)%32))&o)+uint32(_consts[121])))
		ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(bZ)%32))&o)+uint32(_consts[122])))
		gf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(b1)%32))&o)+uint32(_consts[123])))
		gg = *(*int32)(unsafe.Add(a, uint32(bY&b3<<(uint(b4)%32))+uint32(_consts[124])))
		*(*int32)(unsafe.Add(a, uint32(bU)+8)) = gc ^ (gd ^ (ge ^ (gf ^ gg)))
		gh = *(*int32)(unsafe.Add(a, uint32(b)+12))
		gi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(bX)%32))&o)+uint32(_consts[121])))
		gj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(bZ)%32))&o)+uint32(_consts[122])))
		gk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(b1)%32))&o)+uint32(_consts[123])))
		gl = *(*int32)(unsafe.Add(a, uint32(bW&b3<<(uint(b4)%32))+uint32(_consts[124])))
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
			Fn27329(m, l0+w, l3+w, b+400)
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
		Fn27329(m, b+512, b+384, b+400)
		a = m.M
		if p == b6 {
		} else {
			base.MemoryCopy(m, l0+b5, b+512, p)
		}
	}
	Fn27330(m, l1, l2, base.I64_extend_i32_u(l6), base.I64_extend_i32_u(l4), b+400)
	a = m.M
	m.G0 = b + 528
	return 0
}
func Fn27425(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn27416(m, p, l0, l2)
	a = m.M
	Fn27416(m, c, c, l2+d)
	a = m.M
	am = 120
	q = l0 + am
	Fn27416(m, q, l2+o, l1+am)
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
