//go:build !arm64 && !amd64

package p120

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p119"
	"unsafe"
)

func Fn229(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, cc, d, ae, cd, G, af, ce, cf, a1, cg, ch, ag, a2, a3, a4 int32
	var ci, a5, ah, cj, E, g, ck, cl, a6, F, cm, cn, a7, co, cp, cq int32
	var e, a8, c, cr, cs, ct, a9, cu, cv, cw, cx, cy, b, ba, bb, ai int32
	var h, aj, i, ak, cz, cA, al, bc, bd, be, H, I, cB, cC, cD, bf int32
	var bg, am, j, an, k, ao, cE, cF, ap, bh, bi, bj, J, K, cG, cH int32
	var cI, bk, bl, aq, l, ar, n, as, cJ, cK, at, bm, bn, bo, L, N int32
	var cL, cM, cN, bp, bq, au, o, av, p, aw, cO, cP, ax, br, bs, bt int32
	var O, P, cQ, cR, cS, bu, bv, ay, q, az, r, aA, cT, cU, aB, bw int32
	var bx, by, Q, R, cV, cW, cX, bz, bA, aC, s, aD, t, aE, cY, cZ int32
	var aF, bB, bC, bD, S, T, c0, c1, c2, bE, bF, aG, u, aH, v, aI int32
	var c3, c4, aJ, bG, bH, bI, U, V, c5, c6, c7, bJ, bK, aK, w, aL int32
	var x, aM, c8, c9, aN, bL, bM, bN, W, X, da, db, dc, bO, bP, aO int32
	var y, aP, z, aQ, dd, de, aR, bQ, bR, bS, Y, Z, df, dg, dh, bT int32
	var bU, aS, A, aT, B, aU, di, dj, aV, bV, bW, bX, aa, ab, dk, dl int32
	var dm, bY, bZ, aW, C, aX, D, aY, dn, do, aZ, b0, b1, b2, ac, ad int32
	var dp, dq, dr, ds, b3, dt, du, a0, dv, b4, dw, b5, b6, b7, b8, b9 int32
	var ca, cb, dx int32
	f = 0
	cc = m.G0
	d = cc - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2047
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(ae) {
		goto u
	}
	G = 1
	if ae == 0 {
		E = G
		g = f
		goto c
	}
	af = l0 + 48
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ce == 4 {
		goto v
	}
	a1 = 1
	cg = Fn9548(m, af, d+8, a1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if cg != 0 {
		goto q
	}
	b5 = 9
	b6 = af
	b7 = a1
w:
	b8 = b5
	b9 = b6
	ca = b7
	cb = 0
x:
	Fn9525(m, b8, ca, 0, cb, b9)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto b
	}
e:
	m.G0 = d + 16
	return
u:
	Fn9524(m, 0, 2)
	a = m.M
	cd = m.ExcPending
	if cd == 0 {
		b5 = 1
		b6 = f
		b7 = f
		goto w
	}
b:
	return
c:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ck != 4096 {
		goto r
	}
	if E == 0 {
		goto r
	}
	Fn9533(m, 2, 9007369, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	goto e
q:
	if ae != 2 {
		E = G
		g = f
		goto c
	}
	ag = l0 - -64
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a2 != 6 {
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a5 == 0 {
		E = G
		g = f
		goto c
	}
	ah = a5
z:
	cj = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	E = base.B2i32(cj != 2)
	g = ah + 16
	goto c
v:
	cf = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cf
	goto q
y:
	if a2 == 1 {
		E = G
		g = f
		goto c
	}
	a3 = 2
	a4 = Fn9542(m, ag, a3)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	if a4 != 0 {
		ah = a4
		goto z
	}
	b8 = 9
	b9 = ag
	ca = a3
	cb = 5
	goto x
r:
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if a6 == 0 {
		goto A
	}
	F = a6
B:
	cm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a7 = Fn11253(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	Fn11262(m, a7)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cq <= 0 {
		goto e
	}
	e = cn
	a8 = 0
C:
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch c - 4095 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if c&1 != 0 {
		goto F
	}
G:
	if c&2 != 0 {
		goto H
	}
I:
	if c&4 != 0 {
		goto J
	}
K:
	if c&8 != 0 {
		goto L
	}
M:
	if c&16 != 0 {
		goto N
	}
O:
	if c&32 != 0 {
		goto P
	}
Q:
	if c&64 != 0 {
		goto R
	}
S:
	if c&128 != 0 {
		goto T
	}
U:
	if c&256 != 0 {
		goto V
	}
W:
	if c&512 != 0 {
		goto X
	}
Y:
	if c&1024 == 0 {
		goto d
	}
	bY = 9125756
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bZ != 0 {
		goto Z
	}
	b2 = bY
aa:
	ac = b2
	ad = 0
f:
	dp = Fn27806(m, ad)
	a = m.M
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	dr = Fn27806(m, dq)
	a = m.M
	if dp-dr != 0 {
		goto d
	}
a:
	ds = *(*int32)(unsafe.Add(a, uint32(F)+12))
	b3 = 4
	dt = *(*int32)(unsafe.Add(a, uint32(e+b3)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ds+dt+b3))))
	if du != 1 {
		goto d
	}
	a0 = b
s:
	Fn9592(m, l1, a0)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto b
	}
d:
	b4 = a8 + 1
	dw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b4 < dw {
		e = e + 8
		a8 = b4
		goto C
	}
	goto e
A:
	F = 9748244
	goto B
E:
	cs = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(e+4)))
	a9 = cs + ct
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a9+5))))
	cv = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if cu != cv {
		goto d
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a9+6))))
	cx = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if cw != cx {
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = cy
	goto s
D:
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = cr
	goto s
F:
	ba = 9212618
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bb != 0 {
		goto ab
	}
	be = ba
ac:
	H = be
	I = 0
g:
	cB = Fn27806(m, I)
	a = m.M
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	cD = Fn27806(m, cC)
	a = m.M
	if cB-cD == 0 {
		goto a
	}
	goto G
ab:
	ai = b + 1
	h = ba
	aj = 6
	i = bb
ad:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ak == 0 {
		H = h
		I = i
		goto g
	}
	if aj == 0 {
		H = h
		I = i
		goto g
	}
	if i != ak {
		goto ae
	}
af:
	al = 1
	bc = h + al
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bd != 0 {
		ai = ai + al
		h = bc
		aj = aj - al
		i = bd
		goto ad
	}
	be = bc
	goto ac
ae:
	cz = Fn27806(m, i)
	a = m.M
	cA = Fn27806(m, ak)
	a = m.M
	if cz != cA {
		H = h
		I = i
		goto g
	}
	goto af
H:
	bf = 9212626
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bg != 0 {
		goto ag
	}
	bj = bf
ah:
	J = bj
	K = 0
h:
	cG = Fn27806(m, K)
	a = m.M
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	cI = Fn27806(m, cH)
	a = m.M
	if cG-cI == 0 {
		goto a
	}
	goto I
ag:
	am = b + 1
	j = bf
	an = 7
	k = bg
ai:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ao == 0 {
		J = j
		K = k
		goto h
	}
	if an == 0 {
		J = j
		K = k
		goto h
	}
	if k != ao {
		goto aj
	}
ak:
	ap = 1
	bh = j + ap
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bi != 0 {
		am = am + ap
		j = bh
		an = an - ap
		k = bi
		goto ai
	}
	bj = bh
	goto ah
aj:
	cE = Fn27806(m, k)
	a = m.M
	cF = Fn27806(m, ao)
	a = m.M
	if cE != cF {
		J = j
		K = k
		goto h
	}
	goto ak
J:
	bk = 9212606
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bl != 0 {
		goto al
	}
	bo = bk
am:
	L = bo
	N = 0
i:
	cL = Fn27806(m, N)
	a = m.M
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	cN = Fn27806(m, cM)
	a = m.M
	if cL-cN == 0 {
		goto a
	}
	goto K
al:
	aq = b + 1
	l = bk
	ar = 10
	n = bl
an:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if as == 0 {
		L = l
		N = n
		goto i
	}
	if ar == 0 {
		L = l
		N = n
		goto i
	}
	if n != as {
		goto ao
	}
ap:
	at = 1
	bm = l + at
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bn != 0 {
		aq = aq + at
		l = bm
		ar = ar - at
		n = bn
		goto an
	}
	bo = bm
	goto am
ao:
	cJ = Fn27806(m, n)
	a = m.M
	cK = Fn27806(m, as)
	a = m.M
	if cJ != cK {
		L = l
		N = n
		goto i
	}
	goto ap
L:
	bp = 9212572
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bq != 0 {
		goto aq
	}
	bt = bp
ar:
	O = bt
	P = 0
j:
	cQ = Fn27806(m, P)
	a = m.M
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	cS = Fn27806(m, cR)
	a = m.M
	if cQ-cS == 0 {
		goto a
	}
	goto M
aq:
	au = b + 1
	o = bp
	av = 6
	p = bq
as:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aw == 0 {
		O = o
		P = p
		goto j
	}
	if av == 0 {
		O = o
		P = p
		goto j
	}
	if p != aw {
		goto at
	}
au:
	ax = 1
	br = o + ax
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bs != 0 {
		au = au + ax
		o = br
		av = av - ax
		p = bs
		goto as
	}
	bt = br
	goto ar
at:
	cO = Fn27806(m, p)
	a = m.M
	cP = Fn27806(m, aw)
	a = m.M
	if cO != cP {
		O = o
		P = p
		goto j
	}
	goto au
N:
	bu = 9212589
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bv != 0 {
		goto av
	}
	by = bu
aw:
	Q = by
	R = 0
k:
	cV = Fn27806(m, R)
	a = m.M
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	cX = Fn27806(m, cW)
	a = m.M
	if cV-cX == 0 {
		goto a
	}
	goto O
av:
	ay = b + 1
	q = bu
	az = 4
	r = bv
ax:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aA == 0 {
		Q = q
		R = r
		goto k
	}
	if az == 0 {
		Q = q
		R = r
		goto k
	}
	if r != aA {
		goto ay
	}
az:
	aB = 1
	bw = q + aB
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bx != 0 {
		ay = ay + aB
		q = bw
		az = az - aB
		r = bx
		goto ax
	}
	by = bw
	goto aw
ay:
	cT = Fn27806(m, r)
	a = m.M
	cU = Fn27806(m, aA)
	a = m.M
	if cT != cU {
		Q = q
		R = r
		goto k
	}
	goto az
P:
	bz = 9212562
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bA != 0 {
		goto aA
	}
	bD = bz
aB:
	S = bD
	T = 0
l:
	c0 = Fn27806(m, T)
	a = m.M
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	c2 = Fn27806(m, c1)
	a = m.M
	if c0-c2 == 0 {
		goto a
	}
	goto Q
aA:
	aC = b + 1
	s = bz
	aD = 8
	t = bA
aC:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aE == 0 {
		S = s
		T = t
		goto l
	}
	if aD == 0 {
		S = s
		T = t
		goto l
	}
	if t != aE {
		goto aD
	}
aE:
	aF = 1
	bB = s + aF
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bC != 0 {
		aC = aC + aF
		s = bB
		aD = aD - aF
		t = bC
		goto aC
	}
	bD = bB
	goto aB
aD:
	cY = Fn27806(m, t)
	a = m.M
	cZ = Fn27806(m, aE)
	a = m.M
	if cY != cZ {
		S = s
		T = t
		goto l
	}
	goto aE
R:
	bE = 9212595
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bF != 0 {
		goto aF
	}
	bI = bE
aG:
	U = bI
	V = 0
m:
	c5 = Fn27806(m, V)
	a = m.M
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	c7 = Fn27806(m, c6)
	a = m.M
	if c5-c7 == 0 {
		goto a
	}
	goto S
aF:
	aG = b + 1
	u = bE
	aH = 9
	v = bF
aH:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aI == 0 {
		U = u
		V = v
		goto m
	}
	if aH == 0 {
		U = u
		V = v
		goto m
	}
	if v != aI {
		goto aI
	}
aJ:
	aJ = 1
	bG = u + aJ
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bH != 0 {
		aG = aG + aJ
		u = bG
		aH = aH - aJ
		v = bH
		goto aH
	}
	bI = bG
	goto aG
aI:
	c3 = Fn27806(m, v)
	a = m.M
	c4 = Fn27806(m, aI)
	a = m.M
	if c3 != c4 {
		U = u
		V = v
		goto m
	}
	goto aJ
T:
	bJ = 9212529
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bK != 0 {
		goto aK
	}
	bN = bJ
aL:
	W = bN
	X = 0
n:
	da = Fn27806(m, X)
	a = m.M
	db = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	dc = Fn27806(m, db)
	a = m.M
	if da-dc == 0 {
		goto a
	}
	goto U
aK:
	aK = b + 1
	w = bJ
	aL = 6
	x = bK
aM:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aM == 0 {
		W = w
		X = x
		goto n
	}
	if aL == 0 {
		W = w
		X = x
		goto n
	}
	if x != aM {
		goto aN
	}
aO:
	aN = 1
	bL = w + aN
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if bM != 0 {
		aK = aK + aN
		w = bL
		aL = aL - aN
		x = bM
		goto aM
	}
	bN = bL
	goto aL
aN:
	c8 = Fn27806(m, x)
	a = m.M
	c9 = Fn27806(m, aM)
	a = m.M
	if c8 != c9 {
		W = w
		X = x
		goto n
	}
	goto aO
V:
	bO = 9212492
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bP != 0 {
		goto aP
	}
	bS = bO
aQ:
	Y = bS
	Z = 0
o:
	df = Fn27806(m, Z)
	a = m.M
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	dh = Fn27806(m, dg)
	a = m.M
	if df-dh == 0 {
		goto a
	}
	goto W
aP:
	aO = b + 1
	y = bO
	aP = 6
	z = bP
aR:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aQ == 0 {
		Y = y
		Z = z
		goto o
	}
	if aP == 0 {
		Y = y
		Z = z
		goto o
	}
	if z != aQ {
		goto aS
	}
aT:
	aR = 1
	bQ = y + aR
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bR != 0 {
		aO = aO + aR
		y = bQ
		aP = aP - aR
		z = bR
		goto aR
	}
	bS = bQ
	goto aQ
aS:
	dd = Fn27806(m, z)
	a = m.M
	de = Fn27806(m, aQ)
	a = m.M
	if dd != de {
		Y = y
		Z = z
		goto o
	}
	goto aT
X:
	bT = 9212580
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bU != 0 {
		goto aU
	}
	bX = bT
aV:
	aa = bX
	ab = 0
p:
	dk = Fn27806(m, ab)
	a = m.M
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	dm = Fn27806(m, dl)
	a = m.M
	if dk-dm == 0 {
		goto a
	}
	goto Y
aU:
	aS = b + 1
	A = bT
	aT = 7
	B = bU
aW:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aU == 0 {
		aa = A
		ab = B
		goto p
	}
	if aT == 0 {
		aa = A
		ab = B
		goto p
	}
	if B != aU {
		goto aX
	}
aY:
	aV = 1
	bV = A + aV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if bW != 0 {
		aS = aS + aV
		A = bV
		aT = aT - aV
		B = bW
		goto aW
	}
	bX = bV
	goto aV
aX:
	di = Fn27806(m, B)
	a = m.M
	dj = Fn27806(m, aU)
	a = m.M
	if di != dj {
		aa = A
		ab = B
		goto p
	}
	goto aY
Z:
	aW = b + 1
	C = bY
	aX = 2
	D = bZ
aZ:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aY == 0 {
		ac = C
		ad = D
		goto f
	}
	if aX == 0 {
		ac = C
		ad = D
		goto f
	}
	if D != aY {
		goto a0
	}
t:
	aZ = 1
	b0 = C + aZ
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if b1 != 0 {
		aW = aW + aZ
		C = b0
		aX = aX - aZ
		D = b1
		goto aZ
	}
	b2 = b0
	goto aa
a0:
	dn = Fn27806(m, D)
	a = m.M
	do = Fn27806(m, aY)
	a = m.M
	if dn != do {
		ac = C
		ad = D
		goto f
	}
	goto t
	goto t
}
func Fn657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var n, D, b, E, F, G, f, H, I, J, K, L, N, O, c, P int32
	var Q, p, R, S, q, T, U, o, V, r, W, s, d, k, t, X int32
	var Y, Z, u, l, v, w, x, aa, ab, y, ac, g, i, ad, ae, h int32
	var af, ag, ah, ai, aj, ak, al, e, am, an, z, ao, ap, aq, ar, as int32
	var at, A, au, av, aw, B, ax, C, j, ay, az, aA, aB, aC int32
	_, _ = ao, aq
	n = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if l1 != 0 {
		goto g
	}
	if l3 == 0 {
		goto g
	}
	Fn9532(m, 1, 8681533, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
g:
	if l6 != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	o = Fn11256(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	r = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	if r == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	s = r
	d = W
	k = n
	t = n
j:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if X&4 != 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = k
	l = Y
	v = Z
	w = d + 24
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if x == 6 {
		goto m
	}
	y = Fn11646(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = y
	i = y
n:
	if l2 != 0 {
		goto o
	}
	ak = Fn659(m, l1, l4, l3, i, l7, b+28)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = ak
p:
	if e == 0 {
		goto b
	}
	if l9 != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if an&64 != 0 {
		goto s
	}
	z = 262
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	if l != 0 {
		goto u
	}
	aq = Fn11299(m, o, v, b+8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	if g == 0 {
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if av&64 != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	B = aw - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto e
	}
	Fn9438(m, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
	C = s - 1
	if C != 0 {
		s = C
		d = w
		k = u
		t = l
		goto j
	}
d:
	if l8 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l8)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ay != 0 {
		goto v
	}
	Fn11797(m, j+8)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = 4
		aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = aC
		goto c
	}
a:
	return
i:
	if l2 != 0 {
		goto w
	}
	N = Fn659(m, l1, l4, l3, l6, l7, b+28)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
x:
	if c == 0 {
		goto f
	}
	if l9 != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q&64 != 0 {
		goto A
	}
	p = 262
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto d
w:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if F != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	f = Fn640(m, l2, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I + 1
	J = Fn654(m, f, l6, l6+16, G, l4, l7, b+28)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L - 1
	c = J
	goto x
C:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	q = S - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto h
	}
	Fn9438(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto d
y:
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if P == 0 {
		goto C
	}
	goto z
A:
	p = 6
	goto B
k:
	u = k + 1
	l = t
	v = k
	w = d + 16
	goto l
m:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 0
	i = ab
	goto n
o:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	h = Fn640(m, l2, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ag + 1
	ah = Fn654(m, h, i, i+16, ae, l4, l7, b+28)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aj - 1
	e = ah
	goto p
D:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if as&64 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	A = at - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto b
	}
	Fn9438(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(am) <= uint32(aa) {
		goto D
	}
	goto r
s:
	z = 6
	goto t
u:
	ao = Fn11284(m, o, l, b+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
v:
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9634(m, j, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, n, I, J, o, K, L, N, O, g, P, d, Q, R int32
	var S, T, U, V, W, X, Y, c, e, Z, h, aa, ab, w, ac, ad int32
	var x, p, ae, i, q, y, af, ag, ah, ai, aj, ak, al, r, s, z int32
	var j, am, an, A, ao, k, ap, f, B, C, D, l, aq, ar, E, as int32
	var t, at int32
	var au, F, u, av, aw, v, ax, ay int64
	_, _, _, _, _ = N, S, X, af, ai
	G = m.G0
	b = G - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 6
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 92
	I = Fn9560(m, H, 8531924, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto b
	}
	o = n - 72
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K == 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	switch P {
	case 0:
		c = g
		goto c
	default:
	case 8:
		goto i
	}
j:
	d = Fn8905(m, g, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	U = Fn8907(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = Fn10001(m, W, 0, 8567167, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = d
f:
	Fn9438(m, t)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
h:
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = Fn9980(m, L, 8492476, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
c:
	e = n - 68
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = Fn20104(m, c, e, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if h != 0 {
		goto l
	}
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(al)
	r = n - 56
	F = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = F
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(s)+368)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+364)) = 363
	z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if z != 0 {
		goto m
	}
n:
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	if ao != 0 {
		goto o
	}
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c == as {
		goto b
	}
	t = c
	goto f
i:
	au = *(*int64)(unsafe.Add(a, uint32(g)))
	if au == 4213524749284109626 {
		c = g
		goto c
	}
	goto j
k:
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = Fn9980(m, R, 8737709, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
l:
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w != 0 {
		goto q
	}
	switch h - 100 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	if h == 516 {
		i = 9086583
		goto d
	}
	x = 8589549
	p = h & 255
	if 28 < uint32(p) {
		i = x
		goto d
	}
	if int32(1)<<(uint(p)%32)&21037060 != 0 {
		i = x
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[4])))
	i = ae
d:
	q = i
g:
	y = q
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	af = Fn10001(m, ab, 0, 8573765, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = Fn20089(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c != ak {
		t = c
		goto f
	}
	goto b
q:
	ac = Fn19928(m, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = ac
	goto t
s:
	q = 8838729
	goto g
r:
	q = 8838418
	goto g
m:
	j = z
u:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(j)+152)))
	an = am&65532 | 2
	*(*uint16)(unsafe.Add(a, uint32(j)+152)) = uint16(an)
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if A != 0 {
		j = A
		goto u
	}
	goto n
o:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	ap = m.G0
	f = ap - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b + 4
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b + 8
	u = *(*int64)(unsafe.Add(a, uint32(k)+32))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < B {
		goto v
	}
	if B != 0 {
		goto e
	}
	aw = *(*int64)(unsafe.Add(a, _consts[5]))
	v = u & (aw ^ -1)
w:
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = v
	if u == v {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if D == 0 {
		goto e
	}
	l = D
x:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l)+152)))
	ar = aq&65532 | 1
	*(*uint16)(unsafe.Add(a, uint32(l)+152)) = uint16(ar)
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if E != 0 {
		l = E
		goto x
	}
e:
	if C != 0 {
		goto y
	}
z:
	m.G0 = f + 16
	goto p
v:
	av = *(*int64)(unsafe.Add(a, _consts[5]))
	v = av | u
	goto w
y:
	ax = *(*int64)(unsafe.Add(a, _consts[5]))
	ay = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(C))) = base.B2i32(ax&ay != 0)
	goto z
}
func Fn1300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var bt, c, b, bu, ar, bv, f, e, O, as, P, at, Q, bw, au, bx int32
	var by, bz, t, l, u, o, R, S, bA, bB, av, aw, ax, ay, T, U int32
	var bC, bD, az, aA, aB, aC, aD, aE, g, j, V, x, aF, bE, aG, aH int32
	var W, aI, aJ, q, aK, aL, d, aM, X, bF, aN, Y, aO, bG, aP, aQ int32
	var bH, aR, Z, aa, bI, aS, ab, aT, bJ, aU, bK, G, H, aV, y, bL int32
	var bM, bN, aW, aX, aY, bO, bP, bQ, bR, aZ, z, A, r, bS, B, bT int32
	var ac, C, I, a0, bU, a1, ad, a2, ae, h, af, a3, ag, a4, ah, bV int32
	var a5, bW, bX, bY, v, n, w, p, ai, aj, bZ, b0, a6, a7, a8, a9 int32
	var ak, al, b1, b2, ba, bb, bc, bd, be, bf, i, k, am, D, bg, b3 int32
	var bh, bi, an, bj, bk, s, bl, bm, J, bn, b4, b5, b6, b7, b8, b9 int32
	var ao, K, ap, E, F, bo, ca, cb, bp, aq, cc, bq, cd, ce, cf, cg int32
	var br, ch, ci, cj, ck, cl, bs, cm, cn, L, N int32
	bt = m.G0
	c = bt - 16
	m.G0 = c
	b = l5 + 32
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if bu == 1 {
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cc
	bq = l5 + 4192
t:
	cd = *(*int32)(unsafe.Add(a, uint32(l5)+92))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	cf = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, b, c+12, l4)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
u:
	ch = *(*int32)(unsafe.Add(a, uint32(l5)+88))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	cj = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, l5+4, c+8, bq+br<<2)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	bs = Fn1303(m, l0, l1, l2, cl, l5+96, br, l6, l7)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto c
	}
	if bs == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 0
	if cj == 15 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+44)) = 0
	if cf == 15 {
		goto t
	}
v:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cn
	N = bs
j:
	m.G0 = c + 16
	return N
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	N = 0
	goto j
s:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	bv = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	if bv == 14 {
		goto w
	}
	z = ar
x:
	if l4 == z {
		aq = z
		goto o
	}
	A = z
	r = z
y:
	bS = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if bS != 0 {
		ae = A
		goto k
	}
	if uint32(A+4) <= uint32(l4) {
		goto z
	}
	C = A
A:
	if uint32(l4) <= uint32(C) {
		E = C
		F = r
		goto p
	}
	I = C
	a0 = l4 - C
B:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if bU < 0 {
		ae = I
		goto k
	}
	a1 = 1
	ad = I + a1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	a2 = a0 - a1
	if a2 != 0 {
		I = ad
		a0 = a2
		goto B
	}
	E = ad
	F = r
p:
	if E == F {
		aq = E
		goto o
	}
	bo = E - F
	ca = Fn1303(m, l0, l1, l2, bo, F, bo, l6, l7)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ca == 0 {
		L = bp
		goto h
	}
	aq = bp
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aq
	N = 1
	goto j
w:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	f = c + 4
	e = c + 12
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O != 0 {
		goto C
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	l = t + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	u = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	o = u & 255
	if 0 <= u {
		aK = o
		goto D
	}
	if uint32(u) <= 4294967263 {
		goto E
	}
	if uint32(u) <= 4294967279 {
		goto F
	}
	if 4294967284 < uint32(u) {
		goto l
	}
	T = o & 7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	if l4 == l {
		goto G
	}
	switch o - 240 {
	case 0:
		goto H
	default:
		g = l
		j = 3
	case 4:
		goto I
	}
a:
	if uint32(g) < uint32(l4) {
		goto J
	}
	aI = g
	aJ = j
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	q = aJ
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	aK = 3145727
D:
	d = aK
q:
	if uint32(d) <= 127 {
		goto L
	}
	if uint32(d) <= 2047 {
		goto M
	}
	if uint32(d) <= 65535 {
		goto N
	}
	if 1114111 < uint32(d) {
		goto O
	}
	aR = 4
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(e) < uint32(Z+aR) {
		goto P
	}
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + aa
	bI = int32(uint32(d)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(bI)
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aS + aa
	ab = 63
	aT = 128
	bJ = int32(uint32(d)>>12)&ab | aT
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(bJ)
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aU + aa
	bK = int32(uint32(d)>>6)&ab | aT
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(bK)
	G = d&ab | -128
	H = aR
m:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aV + 1
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(G)
	y = base.I32_extend8_s(H)
i:
	if uint32(y) <= 4 {
		goto Q
	}
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(bM)
	bN = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(bN)
	aW = c + 11
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW
	aX = aW
R:
	*(*int32)(unsafe.Add(a, uint32(l5)+68)) = 0
	aY = c + 8
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(l3)))
	bQ = Fn1303(m, l0, l1, l2, aX-aY, aY, bO-bP, l6, l7)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bQ == 0 {
		L = aZ
		goto h
	}
	z = aZ
	goto x
l:
	d = 2097151
	goto q
d:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aL
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aL)
	goto l
C:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if at == as {
		g = P
		j = O
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32(Q) < uint32(at) {
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if uint32(bw) < uint32(Q) {
		goto d
	}
	au = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = P + au
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bx)
	by = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q&63 | by<<6
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	g = bz
	j = O - au
	goto a
E:
	if uint32(u) < 4294967234 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o & 31
	g = l
	j = 1
	goto a
F:
	R = o & 15
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	if l4 == l {
		goto S
	}
	switch o - 224 {
	case 0:
		goto T
	default:
		g = l
		j = 2
		goto a
	case 13:
		goto U
	}
S:
	S = 2
	switch o - 224 {
	case 0:
		goto V
	default:
		q = S
		goto f
	case 13:
	}
	bB = 40832
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bB)
	q = S
	goto f
V:
	bA = 49056
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bA)
	q = S
	goto f
U:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if -97 < ax {
		goto d
	}
	ay = t + 2
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax&31 | R<<6
	g = ay
	j = 1
	goto a
T:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((av - -64)&255) < 224 {
		goto d
	}
	aw = t + 2
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av&63 | R<<6
	g = aw
	j = 1
	goto a
G:
	U = 3
	switch o - 240 {
	case 0:
		goto W
	default:
		q = U
		goto f
	case 4:
	}
	bD = 36736
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bD)
	q = U
	goto f
W:
	bC = 49040
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bC)
	q = U
	goto f
I:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if -113 < aC {
		goto d
	}
	aD = 2
	aE = t + aD
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC&15 | T<<6
	g = aE
	j = aD
	goto a
H:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((az - -64)&255) < 208 {
		goto d
	}
	aA = 2
	aB = t + aA
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az&63 | T<<6
	g = aB
	j = aA
	goto a
J:
	V = j - 1
	x = g
X:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if -64 <= aF {
		goto Y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aG = aF&63 | bE<<6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	if V == 0 {
		goto Z
	}
	aH = 1
	W = x + aH
	if W != l4 {
		V = V - aH
		x = W
		goto X
	}
	aI = W
	aJ = g + j - l4
	goto K
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	d = aG
	goto q
L:
	G = d
	H = 1
	goto m
M:
	aM = 2
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(uint32(e) < uint32(X+aM)) {
		*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
		bF = int32(uint32(d)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bF)
		G = d&63 | -128
		H = aM
		goto m
	}
	y = -2
	goto i
N:
	aN = 3
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(uint32(e) < uint32(Y+aN)) {
		aO = 1
		*(*int32)(unsafe.Add(a, uint32(f))) = Y + aO
		bG = int32(uint32(d)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bG)
		aP = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = aP + aO
		aQ = 63
		bH = int32(uint32(d)>>6)&aQ | 128
		*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(bH)
		G = d&aQ | -128
		H = aN
		goto m
	}
	y = -2
	goto i
O:
	y = -1
	goto i
P:
	y = -2
	goto i
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = bL
	goto R
c:
	return 0
k:
	h = c + 12
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if af != 0 {
		goto aa
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	n = v + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	w = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	p = w & 255
	if 0 <= w {
		bl = p
		goto ab
	}
	if uint32(w) <= 4294967263 {
		goto ac
	}
	if uint32(w) <= 4294967279 {
		goto ad
	}
	if 4294967284 < uint32(w) {
		goto n
	}
	ak = p & 7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	if l4 == n {
		goto ae
	}
	switch p - 240 {
	case 0:
		goto af
	default:
		i = n
		k = 3
	case 4:
		goto ag
	}
b:
	if uint32(i) < uint32(l4) {
		goto ah
	}
	bj = i
	bk = k
ai:
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	s = bk
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	bl = 3145727
ab:
	J = bl
r:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(J) < 1114112 {
		goto aj
	}
	b4 = Fn1303(m, l0, l1, l2, ae-r, r, bn-r, l6, l7)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto c
	}
	if b4 == 0 {
		goto ak
	}
	if J == 3145727 {
		goto al
	}
	b8 = Fn1303(m, l0, l1, l2, 3, 8388673, 0, l6, l7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b8 == 0 {
		L = ao
		goto h
	}
	K = ao
	ap = ao
am:
	if l4 != K {
		A = K
		r = ap
		goto y
	}
	E = K
	F = ap
	goto p
z:
	B = A
an:
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	if bT&-2139062144 != 0 {
		ae = B
		goto k
	}
	ac = B + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	if uint32(B+8) <= uint32(l4) {
		B = ac
		goto an
	}
	C = ac
	goto A
n:
	J = 2097151
	goto r
e:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bm)
	goto n
aa:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if a4 == a3 {
		i = ag
		k = af
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if uint32(ah) < uint32(a4) {
		goto e
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if uint32(bV) < uint32(ah) {
		goto e
	}
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag + a5
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah&63 | bX<<6
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	i = bY
	k = af - a5
	goto b
ac:
	if uint32(w) < 4294967234 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p & 31
	i = n
	k = 1
	goto b
ad:
	ai = p & 15
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	if l4 == n {
		goto ao
	}
	switch p - 224 {
	case 0:
		goto ap
	default:
		i = n
		k = 2
		goto b
	case 13:
		goto aq
	}
ao:
	aj = 2
	switch p - 224 {
	case 0:
		goto ar
	default:
		s = aj
		goto g
	case 13:
	}
	b0 = 40832
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(b0)
	s = aj
	goto g
ar:
	bZ = 49056
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bZ)
	s = aj
	goto g
aq:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if -97 < a8 {
		goto e
	}
	a9 = v + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8&31 | ai<<6
	i = a9
	k = 1
	goto b
ap:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32((a6 - -64)&255) < 224 {
		goto e
	}
	a7 = v + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6&63 | ai<<6
	i = a7
	k = 1
	goto b
ae:
	al = 3
	switch p - 240 {
	case 0:
		goto as
	default:
		s = al
		goto g
	case 4:
	}
	b2 = 36736
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(b2)
	s = al
	goto g
as:
	b1 = 49040
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(b1)
	s = al
	goto g
ag:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if -113 < bd {
		goto e
	}
	be = 2
	bf = v + be
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd&15 | ak<<6
	i = bf
	k = be
	goto b
af:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32((ba - -64)&255) < 208 {
		goto e
	}
	bb = 2
	bc = v + bb
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ba&63 | ak<<6
	i = bc
	k = bb
	goto b
ah:
	am = k - 1
	D = i
at:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if -64 <= bg {
		goto au
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bh = bg&63 | b3<<6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	if am == 0 {
		goto av
	}
	bi = 1
	an = D + bi
	if an != l4 {
		am = am - bi
		D = an
		goto at
	}
	bj = an
	bk = i + k - l4
	goto ai
au:
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	J = bh
	goto r
aj:
	K = bn
	ap = r
	goto am
ak:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = b6
	goto h
al:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = b7
	*(*int32)(unsafe.Add(a, uint32(l5)+68)) = 14
	N = 1
	goto j
}
func Fn1303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, i, aA, aB, aC, s, aD, O, j, aE, aF, aG, t, aH, k, P int32
	var l, Q, R, S, aI, aJ, T, aK, aL, aM, u, v, w, x, aN, n int32
	var U, V, o, W, X, aO, aP, p, aQ, Y, aR, aS, aT, aU, y, z int32
	var A, Z, d, c, e, f, B, aa, ab, ac, ad, aV, ae, C, D, E int32
	var q, af, ag, ah, ai, aj, aW, ak, al, aX, F, am, an, ao, ap, aq int32
	var G, aY, ar, H, I, J, r, as, at, au, av, K, aZ, aw, L, a0 int32
	var N, ax, ay, az, g, h, a1 int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	i = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aA != 1 {
		j = 10
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	s = Fn3362(m, aC, l4, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = s
	O = 0
	if s == O {
		j = O
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 4
	j = s
c:
	if j == 0 {
		goto f
	}
g:
	return base.B2i32(j == 0)
b:
	return 0
f:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE == 0 {
		goto h
	}
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l6)))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(aH)+44))
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(P) <= uint32(t) {
		w = t
		goto d
	}
	l = t
	Q = P
j:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if R == 0 {
		w = l
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S != 0 {
		goto k
	}
	u = Q
l:
	v = l + 1
	if uint32(v) < uint32(u) {
		l = v
		Q = u
		goto j
	}
	w = v
d:
	*(*int32)(unsafe.Add(a, uint32(l6))) = w
	x = *(*int32)(unsafe.Add(a, uint32(l7)))
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(aN)+36))
	U = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(U) <= uint32(x) {
		A = x
		goto e
	}
	V = U
	o = x
m:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if W == 0 {
		A = o
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if X != 0 {
		goto n
	}
	y = V
o:
	z = o + 1
	if uint32(z) < uint32(y) {
		V = y
		o = z
		goto m
	}
	A = z
e:
	*(*int32)(unsafe.Add(a, uint32(l7))) = A
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(l5) < uint32(Z) {
		goto p
	}
	d = Z
q:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B != 0 {
		goto r
	}
	if uint32(d) <= uint32(c) {
		g = f
		h = e
		goto a
	}
	ao = 1
	ap = c + ao
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if (d-c)&ao != 0 {
		goto s
	}
	H = c
	I = f
	J = e
t:
	if d == ap {
		g = I
		h = J
		goto a
	}
	r = H + aq
	as = d - H
	at = I
	au = J
u:
	av = 1
	K = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	aZ = base.B2i32(K&255 == 10)
	if K&255 == 10 {
		goto v
	}
	aw = at + base.B2i32(-65 < K)
w:
	L = int32(*(*int8)(unsafe.Add(a, uint32(r+1))))
	a0 = base.B2i32(L&255 == 10)
	if L&255 == 10 {
		goto x
	}
	N = aw + base.B2i32(-65 < L)
y:
	ax = au + aZ + a0
	ay = 2
	az = as - ay
	if az != 0 {
		r = r + ay
		as = az
		at = N
		au = ax
		goto u
	}
	g = N
	h = ax
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
z:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1 + l5
	goto g
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aF == 0 {
		goto z
	}
	goto i
k:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	T = R + aJ*l
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	m.T0[S].(func(*base.Module, int32, int32, int32))(m, aI, T, aG-l4+aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	u = aM
	goto l
n:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = W + aP*o
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Y = 1
	aR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32))(m, aO, p, aQ+Y, aR+Y, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	y = aU
	goto o
p:
	d = l5
	goto q
r:
	if uint32(d) <= uint32(c) {
		g = f
		h = e
		goto a
	}
	aa = 1
	ab = c + aa
	if (d-c)&aa != 0 {
		goto A
	}
	C = c
	D = f
	E = e
B:
	if d == ab {
		g = D
		h = E
		goto a
	}
	q = B + C<<2
	af = d - C
	ag = D
	ah = E
C:
	ai = 2
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	aW = base.B2i32(aj == 10)
	if aj == 10 {
		goto D
	}
	ak = ag + ai
E:
	al = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aX = base.B2i32(al == 10)
	if al == 10 {
		goto F
	}
	F = ak
G:
	am = ah + aW + aX
	an = af - 2
	if an != 0 {
		q = q + 8
		af = an
		ag = F
		ah = am
		goto C
	}
	g = F
	h = am
	goto a
A:
	ac = 1
	ad = *(*int32)(unsafe.Add(a, uint32(B+c<<2)))
	aV = base.B2i32(ad == 10)
	if ad == 10 {
		goto H
	}
	ae = f + ac
I:
	C = ab
	D = ae
	E = aV + e
	goto B
H:
	ae = ac
	goto I
D:
	ak = ai
	goto E
F:
	F = 1
	goto G
s:
	G = int32(*(*int8)(unsafe.Add(a, uint32(c+aq))))
	aY = base.B2i32(G&255 == 10)
	if G&255 == 10 {
		goto J
	}
	ar = f + base.B2i32(-65 < G)
K:
	H = ap
	I = ar
	J = aY + e
	goto t
J:
	ar = 1
	goto K
v:
	aw = av
	goto w
x:
	N = av
	goto y
}
func Fn1609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, b, Y, Z, aa, o, ab, ac, ad, ae, af, w, ag, x, y int32
	var ah, ai, aj, z, ak, A, B, C, al, c, am, an, ao, ap, D, aq int32
	var ar, as, E, F, at, au, h, i, p, j, G, av, aw, H, I, q int32
	var f, r, g, J, s, K, L, k, l, N, O, ax, t, ay, az, P int32
	var aA, Q, aB, aC, aD, aE, R, aF, S, aG, aH, u, aI, T, U, e int32
	var aJ, aK, aL, V, v, W, X, aM int32
	_ = aq
	n = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -8
	Z = Fn9560(m, Y, 9287492, d+-48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		goto k
	}
	if o < 0 {
		goto l
	}
	if l2 == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ae = Fn27963(m, ad, 9209737)
	a = m.M
	if ae == 0 {
		goto f
	}
	Fn9533(m, 1, 8541743, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
k:
	Fn9538(m, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	Fn9533(m, 1, 8750366, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w&-13199872 != 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x != 0 {
		goto n
	}
	A = o
	B = w
	C = n
o:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = Fn1155(m, 0, l2, al, A, B, C)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 4294967294 <= uint32(c-1) {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if as == 0 {
		goto q
	}
r:
	if l2 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if h == 0 {
		goto c
	}
	i = 0
s:
	p = i + h
	j = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32((j-48)&255) < 10 {
		goto g
	}
	if uint32((j&223-65)&255) < 26 {
		goto g
	}
	G = j - 43
	if 3 < uint32(G) {
		goto h
	}
	if G == 1 {
		goto h
	}
g:
	i = i + 1
	goto s
m:
	Fn9533(m, 2, 9244959, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
n:
	y = Fn12180(m, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if y != 0 {
		aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
		z = aj | 2097152
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
		ak = *(*int32)(unsafe.Add(a, uint32(b)+52))
		A = ak
		B = z
		C = y
		goto o
	}
	Fn9533(m, 3, 8762013, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
t:
	Fn1201(m, 11, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
p:
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if an != 0 {
		goto b
	}
	if c == -1 {
		goto u
	}
	if l2 == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	D = 0
	aq = Fn10001(m, D, D, 9264199, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
u:
	Fn1200(m, 12, 8922058, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E != 0 {
		goto v
	}
	F = 9164328
w:
	at = Fn12622(m, F)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = at
	goto r
v:
	F = E
	goto w
c:
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	R = Fn1540(m, l1, aE, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aG = 2
	*(*uint8)(unsafe.Add(a, uint32(S)+24)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 9927344
	aH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	u = Fn1566(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if u != 0 {
		goto x
	}
	T = 0
y:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = u
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U == 0 {
		goto b
	}
	e = U
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aJ != 1 {
		goto j
	}
	Fn1350(m, T, e)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aL != 1 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if V != 0 {
		e = V
		goto i
	}
j:
	v = e
z:
	W = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if W != 0 {
		e = W
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if X != 0 {
		v = X
		goto z
	}
	goto b
A:
	if i == 0 {
		goto d
	}
	if j != 58 {
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if av != 47 {
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if aw == 47 {
		goto c
	}
d:
	H = 9212660
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if I == 0 {
		goto B
	}
	q = h + 1
	f = H
	r = 5
	g = I
C:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if g != J {
		k = f
		l = g
		goto e
	}
	if J == 0 {
		k = f
		l = g
		goto e
	}
	if r == 0 {
		k = f
		l = g
		goto e
	}
	s = 1
	K = f + s
	L = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if L != 0 {
		q = q + s
		f = K
		r = r - s
		g = L
		goto C
	}
	k = K
	l = 0
e:
	N = k
	O = l
D:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if O-ax == 0 {
		goto c
	}
	t = Fn12622(m, 9214072)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+72))
	P = Fn12636(m, t, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	if P != 0 {
		goto E
	}
	m.T0[Q].(func(*base.Module, int32))(m, t)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
h:
	goto A
B:
	N = H
	O = 0
	goto D
E:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.T0[Q].(func(*base.Module, int32))(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = P
	goto c
x:
	T = u + 8
	goto y
}
func Fn1851(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, u, N, v, O, f, P, w, x, Q, R, n, y, S, z, T int32
	var o, p, q, r, U, A, c, V, b, W, g, B, X, C, Y, Z int32
	var aa, D, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, E, at, au, av, aw, e, h, i, j, s, t, d int32
	var F, G, ax, ay, az, aA, aB, aC, aD, H, aE, aF, aG, aH, aI, aJ int32
	var aK, I, aL, aM, aN, aO, aP, aQ, k, aR, J, aS, K, aT, aU, aV int32
	var aW, aX, L, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	_, _, _, _, _, _, _, _, _ = ac, af, ai, av, aG, aN, aZ, a1, a4
	l = 0
	u = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != u {
		goto d
	}
	f = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P != 6 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	n = R
f:
	y = 16
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	z = n + y
	T = Fn27955(m, z)
	a = m.M
	if S == T {
		goto g
	}
	o = f
	p = y
	q = 9
	r = 1
b:
	Fn9525(m, q, r, 0, p, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
g:
	A = 0
	c = Fn9264(m, z, 8990680, 8, A, A)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	b = Fn9459(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
i:
	B = Fn9235(m, c, g+b, 16-g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 < B {
		goto j
	}
	Fn9438(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn9237(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto k
	}
	D = 8616323
l:
	Fn8924(m, 0, 2, D, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9230(m, c, 3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	v = 1
	Fn9524(m, v, v)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		o = l
		p = l
		q = u
		r = l
		goto b
	}
a:
	return
e:
	w = 1
	x = Fn9542(m, f, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if x != 0 {
		n = x
		goto f
	}
	o = f
	p = 16
	q = 9
	r = w
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
m:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+104))
	af = Fn9248(m, c, 0, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ai = Fn9248(m, c, ae, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = Fn2084(m, ak, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto n
	}
o:
	E = 0
	Fn8924(m, E, 2, 8616160, E)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn9230(m, c, 3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
j:
	C = g + B
	if C <= 15 {
		g = C
		goto i
	}
	goto m
k:
	D = 8616350
	goto l
p:
	e = ah - 16
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == h*(i*j) {
		goto c
	}
	s = 16
	t = -16711936
	d = 8
	F = int32(uint32((i^base.I32_rotr(i, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(i, d)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32((j^base.I32_rotr(j, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(j, d)
	G = int32(uint32((h^base.I32_rotr(h, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(h, d)
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	ax = Fn2084(m, G, F)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto q
	}
r:
	H = 0
	Fn8924(m, H, 2, 8616160, H)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn9230(m, c, 3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = Fn2084(m, ao*ap, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto p
	}
	goto o
c:
	aP = Fn9485(m, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	k = 0
s:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = Fn9235(m, c, aR+k, e-k)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if 0 < J {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn9237(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto u
	}
	L = 8411789
v:
	Fn8924(m, 0, 2, L, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn9230(m, c, 3)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
w:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aI*(aJ*aK) == e {
		goto c
	}
	I = 0
	Fn8924(m, I, 2, 8456703, I)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn9230(m, c, 3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = Fn2084(m, az*aA, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto w
	}
	goto r
x:
	a1 = Fn9230(m, c, 3)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[10]))
	a4 = Fn9569(m, l1, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(a6-8))) = b
	return
t:
	K = k + J
	if K < e {
		k = K
		goto s
	}
	goto x
u:
	L = 8411814
	goto v
}
func Fn1874(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, P, j, B, Q, C, R, s, S, T, D, E, U, F, G, H int32
	var I, V, c, J, W, X, f, b, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, t, ao, ap, k, aq, ar, as, at int32
	var au, av, l, aw, u, ax, n, ay, v, az, o, aA, w, aB, p, aC int32
	var x, aD, q, aE, y, aF, r, aG, z, aH, K, aI, L, aJ, g, h int32
	var i, aK, d, e, aL, aM, N, aN, aO, aP, aQ, aR, O, aS int32
	var aT, aU int64
	_, _ = as, aP
	A = 0
	P = m.G0
	j = P - 16
	m.G0 = j
	B = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q != B {
		goto i
	}
	s = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 6 {
		goto j
	}
	D = 1
	E = Fn9542(m, s, D)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if E != 0 {
		c = E
		goto f
	}
	F = s
	G = 9
	H = D
	I = 4
k:
	Fn9525(m, G, H, 0, I, F)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	m.G0 = j + 16
	return
f:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J < 0 {
		goto l
	}
	f = J
m:
	if uint32(f) < 12 {
		goto g
	}
	b = c + 16
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	if Y^25703|(Z^50) != 0 {
		goto n
	}
	q = Fn2027(m, f, b, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	y = Fn1987(m, q)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if y != 0 {
		d = q
		e = y
		goto c
	}
	g = q
	h = y
	i = 9190213
e:
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	Fn8924(m, 0, 2, 8495074, j)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = g
	e = h
c:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.T0[aL].(func(*base.Module, int32))(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if e != 0 {
		goto o
	}
b:
	N = 0
	Fn8924(m, N, 2, 8999448, N)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
i:
	C = 1
	Fn9524(m, C, C)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		F = A
		G = B
		H = A
		I = 0
		goto k
	}
a:
	return
j:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	c = T
	goto f
l:
	Fn9533(m, 1, 8750366, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = X
	goto m
g:
	O = 0
	Fn8924(m, O, 2, 8495018, O)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
o:
	aO = *(*int32)(unsafe.Add(a, _consts[11]))
	aP = Fn9569(m, l1, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aR-8))) = e
	goto d
p:
	L = 0
	Fn8924(m, L, 2, 8886147, L)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
q:
	K = 0
	Fn8924(m, K, 2, 8886113, K)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
r:
	r = Fn2027(m, f, b, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	z = Fn1975(m, r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if z != 0 {
		d = r
		e = z
		goto c
	}
	g = r
	h = z
	i = 9064337
	goto e
n:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	ab = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if aa^ab|(ac^ad) != 0 {
		goto s
	}
	n = Fn2027(m, f, b, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	v = Fn2067(m, n)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if v != 0 {
		d = n
		e = v
		goto c
	}
	g = n
	h = v
	i = 9098070
	goto e
t:
	p = Fn2027(m, f, b, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	x = Fn1994(m, p)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if x != 0 {
		d = p
		e = x
		goto c
	}
	g = p
	h = x
	i = 9099481
	goto e
u:
	o = Fn2027(m, f, b, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	w = Fn2076(m, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if w != 0 {
		d = o
		e = w
		goto c
	}
	g = o
	h = w
	i = 9094009
	goto e
s:
	aT = *(*int64)(unsafe.Add(a, uint32(b)))
	aU = *(*int64)(unsafe.Add(a, _consts[14]))
	if aT == aU {
		goto u
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	af = int32(*(*uint16)(unsafe.Add(a, _consts[15])))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if ae^af|(ag^ah) == 0 {
		goto t
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aj = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	if ai == aj {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	if ak == al {
		goto v
	}
w:
	t = Fn9170(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if t != 0 {
		goto x
	}
h:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if au != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = Fn2027(m, av, b, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	u = Fn2098(m, l)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if u != 0 {
		d = l
		e = u
		goto c
	}
	g = l
	h = u
	i = 9064336
	goto e
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = *(*int32)(unsafe.Add(a, _consts[19]))
	if am == an {
		goto q
	}
	goto w
x:
	ap = m.G0
	k = ap - 80
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	aq = Fn7659(m, k+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.G0 = k + 80
	as = Fn9230(m, t, 3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if aq == 0 {
		goto p
	}
	goto h
	goto h
}
func Fn2292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	a := m.M
	var U, bK, bL, n, bM, bN, o, c, V, W, p, X, Y, Z, aa, ab int64
	var bO, bP, q, ac, bQ, bR, r, d, ad, ae, s, af, ag, ah, ai, aj int64
	var bS, bT, t, ak, bU, bV, u, e, al, am, v, an, ao, ap, aq, ar int64
	var bW, bX, w, as, bY, bZ, x, f, at, au, y, av, aw, ax, ay, az int64
	var b0, b1, z, aA, b2, b3, A, g, aB, aC, B, aD, aE, aF, aG, aH int64
	var b4, b5, C, aI, b6, b7, D, h, aJ, aK, E, aL, aM, aN, aO, aP int64
	var b8, b9, F, aQ, ca, cb, G, i, aR, aS, H, aT, aU, aV, aW, aX int64
	var cc, cd, I, aY, ce, cf, J, j, aZ, a0, K, a1, a2, a3, a4, a5 int64
	var cg, ch, L, a6, ci, cj, N, k, a7, a8, O, a9, ba, bb, bc, bd int64
	var ck, cl, cm, cn, co, cp, cq, cr, be, bf, cs, bg, bh, ct, cu, P int64
	var bi, cv, cw, Q, l, bj, bk, R, bl, bm, bn, bo, bp, cx, bq, br int64
	var bs, bt int64
	var cy, b, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, S, bG int32
	var T, bH, bI, bJ int32
	U = 0
	cy = m.G0
	b = cy - 160
	m.G0 = b
	bu = b + 144
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	n = bK ^ (bL - l3)
	bM = *(*int64)(unsafe.Add(a, uint32(l0)))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	o = bM ^ (bN + l3)
	c = 32
	V = int64(uint64(o) >> (uint(c) % 64))
	W = int64(uint64(n) >> (uint(c) % 64))
	p = 4294967295
	X = o & p
	Y = n & p
	Z = X * Y
	aa = int64(uint64(Z)>>(uint(c)%64)) + X*W
	ab = Y*V + aa&p
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = n*U + U*o + V*W + int64(uint64(aa)>>(uint(c)%64)) + int64(uint64(ab)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(bu))) = Z&p | ab<<(uint(c)%64)
	bv = b + 128
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	q = bO ^ (bP - l3)
	ac = 0
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	r = bQ ^ (bR + l3)
	d = 32
	ad = int64(uint64(r) >> (uint(d) % 64))
	ae = int64(uint64(q) >> (uint(d) % 64))
	s = 4294967295
	af = r & s
	ag = q & s
	ah = af * ag
	ai = int64(uint64(ah)>>(uint(d)%64)) + af*ae
	aj = ag*ad + ai&s
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = q*ac + ac*r + ad*ae + int64(uint64(ai)>>(uint(d)%64)) + int64(uint64(aj)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(bv))) = ah&s | aj<<(uint(d)%64)
	bw = b + 112
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	t = bS ^ (bT - l3)
	ak = 0
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	u = bU ^ (bV + l3)
	e = 32
	al = int64(uint64(u) >> (uint(e) % 64))
	am = int64(uint64(t) >> (uint(e) % 64))
	v = 4294967295
	an = u & v
	ao = t & v
	ap = an * ao
	aq = int64(uint64(ap)>>(uint(e)%64)) + an*am
	ar = ao*al + aq&v
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = t*ak + ak*u + al*am + int64(uint64(aq)>>(uint(e)%64)) + int64(uint64(ar)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(bw))) = ap&v | ar<<(uint(e)%64)
	bx = b + 96
	bW = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	w = bW ^ (bX - l3)
	as = 0
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	x = bY ^ (bZ + l3)
	f = 32
	at = int64(uint64(x) >> (uint(f) % 64))
	au = int64(uint64(w) >> (uint(f) % 64))
	y = 4294967295
	av = x & y
	aw = w & y
	ax = av * aw
	ay = int64(uint64(ax)>>(uint(f)%64)) + av*au
	az = aw*at + ay&y
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = w*as + as*x + at*au + int64(uint64(ay)>>(uint(f)%64)) + int64(uint64(az)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(bx))) = ax&y | az<<(uint(f)%64)
	by = b + 80
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	z = b0 ^ (b1 - l3)
	aA = 0
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	A = b2 ^ (b3 + l3)
	g = 32
	aB = int64(uint64(A) >> (uint(g) % 64))
	aC = int64(uint64(z) >> (uint(g) % 64))
	B = 4294967295
	aD = A & B
	aE = z & B
	aF = aD * aE
	aG = int64(uint64(aF)>>(uint(g)%64)) + aD*aC
	aH = aE*aB + aG&B
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = z*aA + aA*A + aB*aC + int64(uint64(aG)>>(uint(g)%64)) + int64(uint64(aH)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(by))) = aF&B | aH<<(uint(g)%64)
	bz = b - -64
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+88))
	C = b4 ^ (b5 - l3)
	aI = 0
	b6 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	D = b6 ^ (b7 + l3)
	h = 32
	aJ = int64(uint64(D) >> (uint(h) % 64))
	aK = int64(uint64(C) >> (uint(h) % 64))
	E = 4294967295
	aL = D & E
	aM = C & E
	aN = aL * aM
	aO = int64(uint64(aN)>>(uint(h)%64)) + aL*aK
	aP = aM*aJ + aO&E
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = C*aI + aI*D + aJ*aK + int64(uint64(aO)>>(uint(h)%64)) + int64(uint64(aP)>>(uint(h)%64))
	*(*int64)(unsafe.Add(a, uint32(bz))) = aN&E | aP<<(uint(h)%64)
	bA = b + 48
	b8 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+104))
	F = b8 ^ (b9 - l3)
	aQ = 0
	ca = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+96))
	G = ca ^ (cb + l3)
	i = 32
	aR = int64(uint64(G) >> (uint(i) % 64))
	aS = int64(uint64(F) >> (uint(i) % 64))
	H = 4294967295
	aT = G & H
	aU = F & H
	aV = aT * aU
	aW = int64(uint64(aV)>>(uint(i)%64)) + aT*aS
	aX = aU*aR + aW&H
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = F*aQ + aQ*G + aR*aS + int64(uint64(aW)>>(uint(i)%64)) + int64(uint64(aX)>>(uint(i)%64))
	*(*int64)(unsafe.Add(a, uint32(bA))) = aV&H | aX<<(uint(i)%64)
	bB = b + 32
	cc = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+120))
	I = cc ^ (cd - l3)
	aY = 0
	ce = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+112))
	J = ce ^ (cf + l3)
	j = 32
	aZ = int64(uint64(J) >> (uint(j) % 64))
	a0 = int64(uint64(I) >> (uint(j) % 64))
	K = 4294967295
	a1 = J & K
	a2 = I & K
	a3 = a1 * a2
	a4 = int64(uint64(a3)>>(uint(j)%64)) + a1*a0
	a5 = a2*aZ + a4&K
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = I*aY + aY*J + aZ*a0 + int64(uint64(a4)>>(uint(j)%64)) + int64(uint64(a5)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(bB))) = a3&K | a5<<(uint(j)%64)
	bC = 16
	bD = b + bC
	bE = l0 + l1
	cg = *(*int64)(unsafe.Add(a, uint32(bE-8)))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+127))
	L = cg ^ (ch - l3)
	a6 = 0
	ci = *(*int64)(unsafe.Add(a, uint32(bE-bC)))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+119))
	N = ci ^ (cj + l3)
	k = 32
	a7 = int64(uint64(N) >> (uint(k) % 64))
	a8 = int64(uint64(L) >> (uint(k) % 64))
	O = 4294967295
	a9 = N & O
	ba = L & O
	bb = a9 * ba
	bc = int64(uint64(bb)>>(uint(k)%64)) + a9*a8
	bd = ba*a7 + bc&O
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = L*a6 + a6*N + a7*a8 + int64(uint64(bc)>>(uint(k)%64)) + int64(uint64(bd)>>(uint(k)%64))
	*(*int64)(unsafe.Add(a, uint32(bD))) = bb&O | bd<<(uint(k)%64)
	ck = *(*int64)(unsafe.Add(a, uint32(b)+152))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+120))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	co = *(*int64)(unsafe.Add(a, uint32(b)+88))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+72))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+40))
	be = base.I64_extend_i32_u(l1)*-7046029288634856825 + (ck ^ n*o) + (cl ^ q*r) + (cm ^ t*u) + (cn ^ w*x) + (co ^ z*A) + (cp ^ C*D) + (cq ^ F*G) + (cr ^ I*J)
	bf = (int64(uint64(be)>>37) ^ be) * 1609587791953885689
	cs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bg = cs ^ L*N
	bF = int32(uint32(l1) >> 4)
	if bF != 8 {
		S = l0 + 128
		bG = bF - 8
		T = l2 + 11
		bh = bg
		for {
			bH = 8
			ct = *(*int64)(unsafe.Add(a, uint32(S+bH)))
			cu = *(*int64)(unsafe.Add(a, uint32(T)))
			P = ct ^ (cu - l3)
			bi = 0
			cv = *(*int64)(unsafe.Add(a, uint32(S)))
			cw = *(*int64)(unsafe.Add(a, uint32(T-bH)))
			Q = cv ^ (cw + l3)
			l = 32
			bj = int64(uint64(Q) >> (uint(l) % 64))
			bk = int64(uint64(P) >> (uint(l) % 64))
			R = 4294967295
			bl = Q & R
			bm = P & R
			bn = bl * bm
			bo = int64(uint64(bn)>>(uint(l)%64)) + bl*bk
			bp = bm*bj + bo&R
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = P*bi + bi*Q + bj*bk + int64(uint64(bo)>>(uint(l)%64)) + int64(uint64(bp)>>(uint(l)%64))
			*(*int64)(unsafe.Add(a, uint32(b))) = bn&R | bp<<(uint(l)%64)
			cx = *(*int64)(unsafe.Add(a, uint32(b)+8))
			bq = cx ^ P*Q + bh
			bI = 16
			bJ = bG - 1
			if bJ != 0 {
				S = S + bI
				bG = bJ
				T = T + bI
				bh = bq
				continue
			}
			break
			break
		}
		br = bq
	} else {
		br = bg
	}
	m.G0 = b + 160
	bs = int64(uint64(bf)>>32) ^ bf + br
	bt = (int64(uint64(bs)>>37) ^ bs) * 1609587791953885689
	return int64(uint64(bt)>>32) ^ bt
}
func Fn2696(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, ai, b, aj, D, E, ak, w, al, am, F, G, an, j, f, p int32
	var x, ao, H, I, ap, aq, J, K, L, N, O, P, Q, ar, as, y int32
	var R, at, S, k, q, g, T, au, U, V, av, W, z, aw, X, Y int32
	var Z, A, r, aa, ax, ab, c, e, ay, az, s, B, aA, h, n, aB int32
	var d, ac, aC, aD, aE, aF, aG, aH, ad, ae, aI, t, i, aJ, l, aK int32
	var C, aL, u, aM, af, ag, aN, ah, aO, aP, v, aQ, aR int32
	_ = aO
	o = 0
	ai = m.G0
	b = ai - 96
	m.G0 = b
	Fn2371(m, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(D-3) <= 4294967293 {
		goto h
	}
	w = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al == 6 {
		goto i
	}
	F = 1
	G = Fn9542(m, w, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if G != 0 {
		j = G
		goto f
	}
	J = w
	K = F
	L = 4
j:
	N = 9
	O = J
	P = K
	Q = L
k:
	Fn9525(m, N, P, 0, Q, O)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	return
a:
	return
d:
	R = Fn2694(m, y, b+92)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = j + 16
	k = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	q = k & 255
	g = -1
	if 0 <= k {
		goto l
	}
	if p == 1 {
		c = g
		e = f
		goto b
	}
	if 4294967264 <= uint32(k) {
		goto m
	}
	if uint32(k) < 4294967234 {
		c = g
		e = f
		goto b
	}
	r = f
	aa = q & 31
n:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r+S))))
	ab = (ax ^ -128) & 255
	if 63 < uint32(ab) {
		c = g
		e = r
		goto b
	}
	c = aa<<6 | ab
	e = r + 1
b:
	if e != p {
		goto o
	}
	if uint32(c) < 1114112 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[20])) = 1
	Fn2372(m, 0, 8844712)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
r:
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = as
	goto d
h:
	E = 1
	Fn9524(m, E, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	N = E
	O = o
	P = o
	Q = o
	goto k
f:
	f = 1
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if D == f {
		y = 16
		goto d
	}
	x = l0 - -64
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao == 4 {
		goto s
	}
	I = 2
	ap = Fn9548(m, x, b+12, I)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto r
	}
	J = x
	K = I
	L = 0
	goto j
i:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	j = am
	goto f
s:
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	y = H
	goto d
p:
	s = b + 16
	B = 0
	aA = m.G0
	h = aA - 80
	m.G0 = h
	n = b + 92
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if B < aB {
		v = B
		goto g
	}
	if s == 0 {
		goto t
	}
	d = h + 16
	ac = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	if s == ac {
		goto u
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 32
v:
	aE = *(*int32)(unsafe.Add(a, uint32(R)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, R, c, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	ad = h + 12
	ae = 32
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if t < 0 {
		goto x
	}
	i = t >> 5
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if aJ <= 0 {
		goto z
	}
	af = i
A:
	ag = af
B:
	aN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aN
	ah = ag
C:
	aO = Fn26647(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	v = ah
g:
	m.G0 = h + 80
	if v == -1 {
		goto D
	}
	aQ = Fn2365(m, b+16, v, b+92)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ
	goto c
l:
	c = q
	e = f
	goto b
m:
	if uint32(k) <= 4294967279 {
		goto E
	}
	if 4294967284 < uint32(k) {
		c = g
		e = f
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	av = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(V)>>4))+uint32(_consts[21]))))
	W = q - 240
	if int32(uint32(av)>>(uint(W)%32))&1 == 0 {
		c = g
		e = f
		goto b
	}
	z = 2
	if p == z {
		c = g
		e = z
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	X = aw ^ -128
	if 63 < uint32(X&255) {
		c = g
		e = z
		goto b
	}
	Y = X
	Z = V&63 | W<<6
	A = 3
F:
	if p == A {
		goto q
	}
	r = A
	aa = Y&255 | Z<<6
	goto n
E:
	T = q & 15
	au = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[22]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if int32(uint32(au)>>(uint(int32(uint32(U)>>5))%32))&1 == 0 {
		c = g
		e = f
		goto b
	}
	Y = U & 63
	Z = T
	A = 2
	goto F
o:
	*(*int32)(unsafe.Add(a, _consts[20])) = 1
	Fn2372(m, 0, 9219715)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	v = B
	goto g
u:
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aC)
	goto v
w:
	ah = -1
	goto C
x:
	i = aI
	goto y
z:
	if t&1 != 0 {
		goto G
	}
	l = *(*int32)(unsafe.Add(a, uint32(ad)))
	if l != 0 {
		goto H
	}
G:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	ag = i
	goto B
H:
	if i <= 0 {
		u = l
		goto e
	}
	if ae < i {
		u = l
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if t&2 != 0 {
		goto I
	}
	C = aK
J:
	if C == l {
		u = l
		goto e
	}
	Fn26902(m, l, C, i)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	u = aL
e:
	aM = Fn26906(m, u, ae, i, n)
	a = m.M
	af = aM
	goto A
I:
	C = h + 22
	goto J
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
}
func Fn3176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, q, ad, r, s, ae, t, u, af, v, ag, ah, ai, w, x, y int32
	var z, A, B, C, D, h, j, k, d, l, E, F, b, e, f, G int32
	var c, H, I, J, K, aj, L, N, O, P, Q, ak, al, am, n, R int32
	var o, an, S, i, T, U, V, W, X, Y, ao, Z, ap, aq, ar, as int32
	var p, aa, ab, ac int32
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	q = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if ad == q {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if x != 0 {
		goto h
	}
	A = g
	B = g
	C = g
	D = 0
i:
	h = w
	j = D
	k = A
	d = B
	l = C
b:
	if j == 0 {
		goto j
	}
	b = k
	e = l
k:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l1 != 0 {
		goto l
	}
	c = G<<8 + d
m:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H == 0 {
		goto n
	}
	I = c - 56320
	if uint32(I) <= 1023 {
		goto o
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == L {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(O+b) {
		goto q
	}
	Q = O << 2
	if Q != 0 {
		goto r
	}
s:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = al + am
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(n) < uint32(R) {
		b = n
		e = R
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d + 1
	return 15
c:
	ac = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ac
	return ac
d:
	return ab
f:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == r {
		ab = q
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ae) < uint32(t+u) {
		goto t
	}
	v = t << 2
	if v != 0 {
		goto u
	}
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah + ai
	goto g
t:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(af)
	return 15
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ag+u<<2, s, v)
	goto v
w:
	A = y
	B = x - 1
	C = z
	D = 1
	goto i
h:
	if uint32(l3) <= uint32(w) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(z) <= uint32(y)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		goto w
	}
	return 15
x:
	aa = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = W + 1
	ab = aa
	goto d
a:
	h = p
	j = 0
	k = b
	l = e
	goto b
y:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(Y+b) {
		goto A
	}
	Z = Y << 2
	if Z != 0 {
		goto B
	}
C:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq + ar
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = as
	goto a
e:
	V = i + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(l3) <= uint32(V) {
		goto x
	}
	h = i
	j = 1
	k = T
	d = W
	l = U
	goto b
j:
	if uint32(l3) <= uint32(h) {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(E) < uint32(F) {
		i = h
		T = E
		U = F
		goto e
	}
	return 15
D:
	return 0
n:
	o = f + 1
	if c&-2048 != 55296 {
		goto E
	}
	S = 56320
	if c&S == S {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	if uint32(l3) <= uint32(o) {
		goto c
	}
	i = o
	T = b
	U = e
	goto e
l:
	c = d<<8 | G
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	J = H<<10 + I - 56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + K
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aj+b<<2))) = J
	p = f + K
	goto a
p:
	return 1
q:
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d + P
	return 15
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ak+b<<2, N, Q)
	goto s
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(an+b<<2))) = c
	p = o
	goto a
z:
	return 1
A:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ao)
	return 15
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ap+b<<2, X, Z)
	goto C
}
func Fn3918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, B, C, c, D, V, W, E, d, F, ak, p, G, X, H, al int32
	var am, I, r, an, Y, Z, ao, z, aa, J, K, L, ab, N, O, P int32
	var Q, e, s, A, i, b, t, g, u, f, v, R, S, ap, w, aq int32
	var ac, ar, as, ad, ae, af, ag, j, T, ah, U, q, k, x, ai, aj int32
	var h, l, n, o int32
	y = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = B + C
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	V = int32(uint32(D) >> 8)
	W = D & 255
	if C == y {
		K = B
		L = W
		goto h
	}
	E = l2 + l3<<2
	d = B
	F = C - 1
j:
	switch D & 255 {
	case 0:
		goto k
	default:
	case 3:
		goto l
	case 4:
		goto m
	case 8:
		goto n
	}
	aa = 1
	J = d + aa
	if uint32(J) < uint32(c) {
		d = J
		F = F - aa
		goto j
	}
	K = J
	L = W
h:
	h = K
	l = L
	n = l2
	o = V
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = c - h
	*(*int32)(unsafe.Add(a, uint32(l4))) = o<<8 | l
	return (n - l2) >> 2
c:
	s = N
	i = O
	t = l2
	u = P
	v = V
	S = Q
	e = s
	A = i
	b = t
	g = u
	f = v
	R = S
d:
	switch A {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	aj = 3
	if uint32(c) <= uint32(e) {
		h = e
		l = aj
		n = b
		o = f
		goto a
	}
	if E-b <= 8 {
		h = e
		l = aj
		n = b
		o = f
		goto a
	}
	i = 0
	u = e + 1
	A = i
	g = u
	goto d
l:
	N = d
	O = 0
	P = d + 1
	Q = y
	goto c
m:
	ab = 1
	N = d
	O = ab
	P = d
	Q = d + ab
	goto c
b:
	N = z
	O = 2
	P = y
	Q = y
	goto c
n:
	z = d + 1
	goto b
k:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = d + 5
	G = F
	X = ak
q:
	H = p - 4
	if X&255 != 98 {
		goto e
	}
	if G < 5 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if al^1852401509|(am^32) != 0 {
		goto e
	}
	I = p + 1
	if uint32(c) <= uint32(I) {
		z = I
		goto b
	}
	r = I
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if an != 10 {
		goto s
	}
	z = r + 1
	goto b
t:
	K = p - 4
	L = 0
	goto h
e:
	if uint32(H) < uint32(c) {
		goto u
	}
	goto t
v:
	z = r + 1
	goto b
s:
	Y = r + 1
	if uint32(Y) < uint32(c) {
		r = Y
		goto r
	}
	goto v
u:
	Z = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	p = p + Z
	G = G - Z
	X = ao
	goto q
w:
	s = g + 5
	i = 2
	t = j
	v = T
	e = s
	A = i
	b = t
	f = v
	goto d
i:
	s = U
	i = 1
	t = q
	u = k
	v = x
	S = k + 1
	e = s
	A = i
	b = t
	g = u
	f = v
	R = S
	goto d
x:
	if 8 < E-q {
		goto i
	}
	h = k
	l = ai
	n = q
	o = x
	goto a
f:
	ai = 4
	if uint32(k) < uint32(c) {
		goto x
	}
	h = k
	l = ai
	n = q
	o = x
	goto a
p:
	if c-R < 4 {
		goto y
	}
	w = g + 4
	if f == 0 {
		j = b
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ad = as&63 ^ 32
	*(*int32)(unsafe.Add(a, uint32(b))) = (ar<<2^128)&252 | int32(uint32(ad)>>4)
	if f == 1 {
		goto z
	}
	ae = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad<<4&240 | (int32(uint32(ac)>>(uint(ae)%32))&15 ^ 8)
	if f == ae {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = (aq&63 | ac<<6 ^ 32) & 255
	af = b + 12
	ag = f - 3
	if ag != 0 {
		goto B
	}
	j = af
g:
	T = 0
	ah = 8
	if uint32(c) <= uint32(w) {
		h = w
		l = ah
		n = j
		o = T
		goto a
	}
	if E-j <= 8 {
		h = w
		l = ah
		n = j
		o = T
		goto a
	}
	goto w
o:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	U = e
	q = b
	k = g
	x = ap&63 ^ 32
	goto f
y:
	U = e
	q = b
	k = c
	x = f
	goto f
B:
	U = w
	q = af
	k = w
	x = ag
	goto f
z:
	j = b + 4
	goto g
A:
	j = b + 8
	goto g
	goto i
}
func Fn4143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, x, n, o, y, z, p, A, B, q, b, C, d, e, D int32
	var f, g, h, r, s, t, i, u, j, v, E, F, w, k int32
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == c {
		goto d
	}
	o = l
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, _consts[23]))
	p = z ^ o
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = base.I32_rem_u_s(p, A)
	q = *(*int32)(unsafe.Add(a, uint32(y+B<<2)))
	if q == 0 {
		k = c
		goto a
	}
	b = q
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C != p {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 != d {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if E != 1 {
		k = v
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+12))
	return F
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = Fn11766(m, l1+16, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	o = n
	goto e
a:
	return k
i:
	k = c
	goto a
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != 0 {
		b = w
		goto f
	}
	goto i
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != D {
		goto b
	}
	f = 0
	if e == f {
		j = f
		goto c
	}
	g = d + 16
	h = l1 + 16
	r = e
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s == t {
		goto k
	}
	j = s - t
c:
	if j != 0 {
		goto b
	}
	goto h
k:
	i = 1
	u = r - i
	if u != 0 {
		g = g + i
		h = h + i
		r = u
		goto j
	}
	j = f
	goto c
}
func Fn4395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, b, L, r, s, N, O, P, i, Q, t, u, R, S, T, j int32
	var k, U, v, V, W, X, l, w, x, Y, e, y, Z, aa, f, z int32
	var ab, c, ac, A, ad, ae, af, n, ag, ah, ai, B, aj, ak, al, o int32
	var am, an, C, g, D, ao, ap, h, E, aq, d, ar, F, as, at, au int32
	var p, av, aw, ax, G, ay, az, aA, q, aB, aC, H, I, aD, aE, aF int32
	var aG, aH, aI, J int32
	var aJ, aK, aL, aM int64
	K = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	b = 25637248
	L = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[25])) = L
	r = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	if r != 0 {
		goto i
	}
j:
	switch K&15 - 8 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0-72)))
	if e == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if y == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = aa
	z = y
m:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if ab == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ac != 0 {
		goto n
	}
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if ai == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[25]))
	aj = *(*int32)(unsafe.Add(a, _consts[26]))
	if B == aj {
		goto p
	}
	o = B
q:
	aK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(o))) = aK
	an = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = an + 16
d:
	C = z - 1
	if C != 0 {
		f = f + (Z<<1&8 ^ 24)
		z = C
		goto m
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0+-64)))
	if g == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if D == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = ap
	E = D
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if aq == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ar != 0 {
		goto s
	}
t:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if ax == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[25]))
	ay = *(*int32)(unsafe.Add(a, _consts[26]))
	if G == ay {
		goto u
	}
	q = G
v:
	aM = *(*int64)(unsafe.Add(a, uint32(d)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(q))) = aM
	aC = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = aC + 16
f:
	H = E - 1
	if H != 0 {
		h = h + (ao<<1&8 ^ 24)
		E = H
		goto r
	}
e:
	I = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	aD = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aD - I) >> 4
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aE == 0 {
		goto w
	}
g:
	aH = Fn11536(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	J = aH
x:
	return J
i:
	s = *(*int32)(unsafe.Add(a, _consts[25]))
	N = *(*int32)(unsafe.Add(a, _consts[26]))
	if s == N {
		goto y
	}
	i = s
z:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	Q = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = Q + 16
	goto j
y:
	Fn11217(m, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, _consts[25]))
		i = P
		goto z
	}
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	Y = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = Y + 16
	goto b
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	if k == 0 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if U&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[25]))
	V = *(*int32)(unsafe.Add(a, _consts[26]))
	if v == V {
		goto A
	}
	l = v
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	w = l
	x = 775
	goto h
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[25]))
	R = *(*int32)(unsafe.Add(a, _consts[26]))
	if u == R {
		goto C
	}
	j = u
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	w = j
	x = 776
	goto h
C:
	Fn11217(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[25]))
	j = T
	goto D
A:
	Fn11217(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[25]))
	l = X
	goto B
n:
	A = *(*int32)(unsafe.Add(a, _consts[25]))
	ad = *(*int32)(unsafe.Add(a, _consts[26]))
	if A == ad {
		goto E
	}
	n = A
F:
	aJ = *(*int64)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(n))) = aJ
	ah = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = ah + 16
	goto o
E:
	Fn11217(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[25]))
	n = af
	goto F
p:
	Fn11217(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[25]))
	o = al
	goto q
s:
	F = *(*int32)(unsafe.Add(a, _consts[25]))
	as = *(*int32)(unsafe.Add(a, _consts[26]))
	if F == as {
		goto G
	}
	p = F
H:
	aL = *(*int64)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(p))) = aL
	aw = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = aw + 16
	goto t
G:
	Fn11217(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[25]))
	p = au
	goto H
u:
	Fn11217(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[25]))
	q = aA
	goto v
w:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	if aG < 2 {
		J = 0
		goto x
	}
	goto g
	goto g
}
func Fn4616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, ae, b, f, af, g, ag, h, ah, A, B, ai, C, i, D, aj int32
	var ak, E, o, al, am, F, G, an, H, p, j, I, d, ao, k, ap int32
	var J, aq, q, r, K, L, N, l, O, n, P, ar, Q, R, as, at int32
	var au, s, t, av, aw, ax, ay, S, az, aA, T, U, aB, u, V, W int32
	var aC, aD, c, X, Y, e, aE, Z, aF, aa, aG, aH, aI, aJ, aK, aL int32
	var ab, ac, aM, aN, ad, v, aO, aP, w, x, y, aQ int32
	_, _ = aI, aM
	z = 0
	ae = m.G0
	b = ae - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967291 {
		goto n
	}
	h = l0 + 48
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah != 6 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C != 0 {
		i = C
		goto g
	}
	E = 0
p:
	if f == 1 {
		goto q
	}
	o = l0 - -64
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if al == 6 {
		goto r
	}
	F = 2
	G = Fn9542(m, o, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if G != 0 {
		H = G
		goto h
	}
	w = o
	x = 4
	y = F
i:
	Fn9525(m, 9, y, 0, x, w)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
n:
	Fn9524(m, 1, 4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		goto b
	}
a:
	return
g:
	D = 16
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = Fn27955(m, i+D)
	a = m.M
	if aj == ak {
		E = i
		goto p
	}
	w = h
	x = D
	y = 1
	goto i
o:
	A = 1
	B = Fn9542(m, h, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if B != 0 {
		i = B
		goto g
	}
	w = h
	x = 16
	y = A
	goto i
s:
	aa = 8
	aG = Fn9138(m, e, 0, b+aa, aa)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == -1 {
		goto t
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+64)))
	aL = aK | 16
	*(*uint16)(unsafe.Add(a, uint32(e)+64)) = uint16(aL)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if ac != 0 {
		goto u
	}
v:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = ad
	if ab == ad {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = ab
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < v {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
y:
	Z = 0
	Fn11869(m, Z, 8479551, Z)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
k:
	Y = 0
	e = Fn9264(m, E+16, X, 8, Y, Y)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if e != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	V = *(*int32)(unsafe.Add(a, _consts[27]))
	W = 0
	Fn8924(m, W, 8192, 8910371, W)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if V == 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(V-16)))
	c = aD
	X = u
	goto k
q:
	u = 8425703
	goto c
h:
	p = H + 16
	if uint32(f) < 3 {
		u = p
		goto c
	}
	j = l0 + 80
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if I == 8 {
		goto z
	}
	Q = I
A:
	if Q&255 == 1 {
		s = 0
		goto l
	}
	R = *(*int32)(unsafe.Add(a, _consts[28]))
	if R == 0 {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(R)+4))
	Fn9525(m, 4, 3, at+16, 0, j)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
r:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	H = am
	goto h
l:
	if f != 4 {
		goto d
	}
	t = l0 + 96
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if av == 4 {
		goto C
	}
	ax = Fn9548(m, t, b+12, 4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto d
	}
	S = 0
	Fn9525(m, 9, 4, S, S, t)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
e:
	s = j
	goto l
z:
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	if d == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if k == d {
		goto e
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ap&1 != 0 {
		goto D
	}
	N = k
E:
	l = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(l == d)
	if l == d {
		n = O
		goto f
	}
	if l != 0 {
		N = l
		goto E
	}
	n = O
f:
	P = n
F:
	if P != 0 {
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	Q = ar
	goto A
D:
	J = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if J == 0 {
		goto G
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+288))
	q = aq
	r = J - 1
H:
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = base.B2i32(K == d)
	if K == d {
		n = L
		goto f
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto H
	}
	n = L
	goto f
G:
	P = 0
	goto F
B:
	Fn9525(m, 9, 3, 0, 19, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
d:
	if s == 0 {
		u = p
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	T = *(*int32)(unsafe.Add(a, uint32(aA-16)))
	if T != 0 {
		c = T
		X = p
		goto k
	}
	U = 0
	Fn11869(m, U, 8915501, U)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
C:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	goto d
t:
	aI = Fn9230(m, e, 3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	aM = Fn27888(m, ac)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 0
	goto v
w:
	if v&3 == 0 {
		goto I
	}
	if c == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if aP == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = v
m:
	goto x
I:
	Fn9533(m, 4, 9115280, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4629(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, g, ae, B, af, h, ag, i, e, ah, ai, j, aj, C, ak, p int32
	var q, D, E, F, k, G, l, H, al, r, am, an, ao, s, ap, aq int32
	var ar, as, I, at, J, K, n, L, au, t, av, aw, u, N, d, v int32
	var ax, b, O, ay, az, aA, P, aB, w, aC, aD, Q, aE, aF, R, x int32
	var aG, c, y, aH, aI, aJ, S, aK, aL, z, aM, aN, T, aO, aP, U int32
	var o, V int32
	var f, A, W, X, Y, Z, aa, ab, ac int64
	ad = m.G0
	g = ad - 16
	m.G0 = g
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != 2 {
		goto i
	}
	i = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[29]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 8 {
		goto j
	}
	r = e
k:
	if r == 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9525(m, 3, 1, an+16, 0, i)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	m.G0 = g + 16
	return
i:
	B = 2
	Fn9524(m, B, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = 0
	Fn9525(m, 1, h, h, h, h)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		goto b
	}
a:
	return
c:
	s = l0 - -64
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ap == 4 {
		goto m
	}
	ar = Fn9548(m, s, g+12, 2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto f
	}
	I = 0
	Fn9525(m, 9, 2, I, I, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
j:
	if e == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if j == e {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aj&1 != 0 {
		goto n
	}
	F = j
o:
	k = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(k == e)
	if k == e {
		l = G
		goto d
	}
	if k != 0 {
		F = k
		goto o
	}
	l = G
d:
	H = l
p:
	if H != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[29]))
	r = al
	goto k
n:
	C = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if C == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+288))
	p = ak
	q = C - 1
r:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = base.B2i32(D == e)
	if D == e {
		l = E
		goto d
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto r
	}
	l = E
	goto d
q:
	H = 0
	goto p
l:
	Fn9525(m, 9, 1, 0, 18, i)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
f:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	K = J - 8
	n = *(*int32)(unsafe.Add(a, uint32(K)))
	if n == 0 {
		goto s
	}
	t = 0
	if n == t {
		u = t
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+256))
	if av == 1 {
		u = t
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+468))
	u = aw
g:
	N = *(*int32)(unsafe.Add(a, uint32(J-4)))
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 90300 <= u {
		goto t
	}
	aG = m.G0
	c = aG - 48
	m.G0 = c
	y = -1
	aH = Fn27136(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH < 0 {
		o = y
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+608))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+36))
	if S == 0 {
		goto u
	}
	if v < 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	ac = 4294967300
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ac
	z = Fn27109(m, d, S, c+12, c+8, c+16, 2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if z == 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)+28))
	T = aN
x:
	Fn27076(m, z)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != 1 {
		goto y
	}
	U = aP
z:
	o = U
e:
	m.G0 = c + 48
	V = o
A:
	if V == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aq
	goto f
s:
	L = 0
	Fn11869(m, L, 8915453, L)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
t:
	f = base.I64_extend_i32_s(v)
	ax = m.G0
	b = ax - 48
	m.G0 = b
	O = -1
	ay = Fn27136(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay < 0 {
		x = O
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+608))
	P = *(*int32)(unsafe.Add(a, uint32(aA)+40))
	if P == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967300
	A = 8
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = A
	W = 56
	X = 65280
	Y = 40
	Z = 16711680
	aa = 24
	ab = 4278190080
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f<<(uint(W)%64) | f&X<<(uint(Y)%64) | (f&Z<<(uint(aa)%64) | f&ab<<(uint(A)%64)) | (int64(uint64(f)>>(uint(A)%64))&ab | int64(uint64(f)>>(uint(aa)%64))&Z | (int64(uint64(f)>>(uint(Y)%64))&X | int64(uint64(f)>>(uint(W)%64))))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 40
	w = Fn27109(m, d, P, b+12, b+8, b+16, 2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if w == 0 {
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)+28))
	Q = aD
E:
	Fn27076(m, w)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q != 1 {
		goto F
	}
	R = aF
G:
	x = R
h:
	m.G0 = b + 48
	V = x
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = 9180690
	Fn27161(m, d, 8565907, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	x = O
	goto h
D:
	Q = 7
	goto E
F:
	R = -1
	goto G
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8793167
	Fn27161(m, d, 8565907, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	o = y
	goto e
v:
	Fn27161(m, d, 8844387, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	o = y
	goto e
w:
	T = 7
	goto x
y:
	U = -1
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn4635(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, f, v, ae, g, af, h, w, p, d, i, ag, x, ah, q, r int32
	var y, z, A, j, B, k, C, ai, s, D, E, aj, ak, F, G, al int32
	var am, an, H, I, ao, ap, b, aq, l, ar, J, as, n, at, K, L int32
	var au, av, aw, N, ax, ay, O, az, aA, P, Q, aB, aC, aD, R, aE int32
	var aF, aG, aH, S, T, t, aI, aJ, o, aK, aL, aM, U, V, W, X int32
	var aN, aO, Y, aP, aQ, aR, aS, c, Z, aT, aU, u, e, aV, aW, aa int32
	var aX, ab, aY, ac, aZ int32
	ad = m.G0
	f = ad - 16
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(v) {
		goto n
	}
	if v == 0 {
		goto f
	}
	h = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 8 {
		goto o
	}
	F = w
p:
	if F&255 == 1 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[28]))
	if G == 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Fn9525(m, 4, 1, am+16, 0, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
n:
	Fn9524(m, 0, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto b
	}
a:
	return
r:
	ac = 0
	Fn11869(m, ac, 8479551, ac)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
g:
	if b != 0 {
		goto s
	}
	Z = 0
t:
	if Z != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
f:
	H = *(*int32)(unsafe.Add(a, _consts[27]))
	I = 0
	Fn8924(m, I, 8192, 8910371, I)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if H == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H-16)))
	b = ap
	goto g
o:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	if d == 0 {
		s = p
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if i == d {
		s = p
		goto h
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ag&1 != 0 {
		goto v
	}
	A = i
w:
	j = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(j == d)
	if j == d {
		k = B
		goto d
	}
	if j != 0 {
		A = j
		goto w
	}
	k = B
d:
	C = k
x:
	if C == 0 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	s = ai
h:
	D = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if D != 0 {
		b = D
		goto g
	}
	E = 0
	Fn11869(m, E, 8915501, E)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
y:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	F = ak
	goto p
v:
	x = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if x == 0 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)+288))
	q = ah
	r = x - 1
A:
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	z = base.B2i32(y == d)
	if y == d {
		k = z
		goto d
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto A
	}
	k = z
	goto d
z:
	C = 0
	goto x
q:
	Fn9525(m, 9, 1, 0, 19, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
s:
	aq = m.G0
	l = aq - 16
	m.G0 = l
	ar = *(*int32)(unsafe.Add(a, uint32(b)+260))
	J = ar - 4
	if 3 <= uint32(J) {
		goto B
	}
	switch J {
	case 0, 2:
		goto C
	default:
	}
e:
	aG = Fn27162(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+275)))
	if aG != 0 {
		goto D
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = t
	if S&t == 0 {
		goto i
	}
	aI = Fn27095(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		c = t
		goto c
	}
i:
	o = Fn27096(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if o == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if aL != 1 {
		goto j
	}
	Fn27076(m, o)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	c = 0
c:
	m.G0 = l + 16
	Z = c
	goto t
k:
	c = 1
	goto c
B:
	Fn27161(m, b, 8510573, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto k
C:
	n = 1
	at = 99
	K = *(*int32)(unsafe.Add(a, uint32(b)+660))
	L = K + 5
	au = Fn27147(m, L, b)
	a = m.M
	if au != 0 {
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+652))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+660))
	*(*uint8)(unsafe.Add(a, uint32(av+aw))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = K + 1
	N = 0
F:
	if N < 0 {
		c = n
		goto c
	}
	ax = Fn27157(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax < 0 {
		c = n
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if O == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if az == 0 {
		goto e
	}
	aA = 83
	P = *(*int32)(unsafe.Add(a, uint32(b)+660))
	Q = P + 5
	aB = Fn27147(m, Q, b)
	a = m.M
	if aB != 0 {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+652))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+660))
	*(*uint8)(unsafe.Add(a, uint32(aC+aD))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = P + 1
	R = 0
H:
	if R < 0 {
		c = n
		goto c
	}
	aE = Fn27157(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE < 0 {
		c = n
		goto c
	}
	goto e
E:
	N = -1
	goto F
G:
	R = -1
	goto H
D:
	T = 1
	if S&T != 0 {
		c = T
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 1
	goto i
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if U != 0 {
		goto I
	}
J:
	Fn27076(m, o)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto k
I:
	V = *(*int32)(unsafe.Add(a, uint32(b)+724))
	W = V + U - 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if X == 10 {
		goto K
	}
	Y = V
L:
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	Fn27078(m, b+228, 8580213, l)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+724))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(aQ+aR-1))) = uint8(X)
	goto J
K:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(b)+724))
	Y = aO
	goto L
u:
	if b == 0 {
		goto M
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if aT == 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+724))
	u = aU
l:
	e = Fn4567(m, u)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 16
	Fn8924(m, 0, 2, 8575593, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa&64 != 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = aX - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto m
	}
	if aa&128 != 0 {
		goto O
	}
	Fn9438(m, e)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
M:
	u = 9327185
	goto l
N:
	u = 9301590
	goto l
O:
	Fn27978(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, E, F, G, b, c, H, n, o, p, I, q, r, J, K int32
	var s, t, u, h, i, L, v, w, g, l, N, O, P, Q, R, x int32
	var y, j, z, A, B, e, f, S, C, D, T int32
	_ = L
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch k - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
d:
	b = d
b:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(c) <= 91 {
		goto l
	}
	if 236 < uint32(c) {
		goto m
	}
	if 193 < uint32(c) {
		goto n
	}
	if c == 92 {
		goto o
	}
	if base.I32_extend8_s(c) < 0 {
		goto a
	}
e:
	b = b + 1
	goto b
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if F != 46 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if G != 46 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8870195
	return 3
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if E != 46 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8870167
	return 4
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8601491
	return 7
a:
	goto p
h:
	D = C + b
	T = int32(*(*int8)(unsafe.Add(a, uint32(D)+1)))
	if -64 <= T {
		goto a
	}
	b = D + 2
	goto b
f:
	S = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -64 <= S {
		goto a
	}
	C = 2
	goto h
g:
	C = 1
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	return e
q:
	x = 4
	y = 8870167
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if j == 0 {
		e = x
		f = y
		goto c
	}
	if uint32(j) < 46 {
		b = g
		goto b
	}
	if j != 46 {
		goto r
	}
	z = 3
	A = 8870195
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if B == 47 {
		e = z
		f = A
		goto c
	}
	if B != 0 {
		b = g
		goto b
	}
	e = z
	f = A
	goto c
s:
	R = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -64 <= R {
		goto a
	}
	goto f
t:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 48 <= uint32((Q+112)&255) {
		goto a
	}
	goto f
u:
	P = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -96 <= P {
		goto a
	}
	goto g
i:
	O = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -64 <= O {
		goto a
	}
	goto g
v:
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -64 <= N {
		goto a
	}
	b = b + 2
	goto b
w:
	g = b + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(l) < 46 {
		b = g
		goto b
	}
	if l == 46 {
		goto q
	}
	if 48 <= uint32(l) {
		b = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8739445
	return 2
x:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if K == 47 {
		goto y
	}
	h = d
	i = k
z:
	L = base.B2i32(h^-1+(b+1) == i)
	if h^-1+(b+1) == i {
		goto A
	}
	v = 8601491
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	if h^-1+(b+1) == i {
		goto C
	}
	w = 7
D:
	return w
m:
	if uint32(c) <= 240 {
		goto E
	}
	if uint32(c) < 244 {
		goto s
	}
	q = 7
	r = 8601491
	if c != 244 {
		e = q
		f = r
		goto c
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -112 <= J {
		e = q
		f = r
		goto c
	}
	goto f
n:
	if uint32(c) < 224 {
		goto v
	}
	if c != 224 {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if I&224 != 160 {
		goto a
	}
	goto g
l:
	if uint32(c) <= 41 {
		goto F
	}
	if uint32(c) <= 47 {
		goto G
	}
	if c != 63 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H == 47 {
		goto H
	}
	o = d
I:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o ^ -1 + (b + 1)
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	return p
F:
	if uint32(c) <= 12 {
		goto J
	}
	if uint32(c) < 26 {
		goto a
	}
	goto e
J:
	if c == 0 {
		goto x
	}
	goto a
G:
	switch c - 42 {
	case 0:
		e = 6
		f = 8619935
		goto c
	default:
		goto e
	case 5:
		goto w
	}
H:
	n = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	o = n
	goto I
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8739434
	return 5
E:
	switch c - 237 {
	case 0:
		goto u
	default:
		goto i
	case 3:
		goto t
	}
y:
	s = 1
	t = k - s
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	u = d + s
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	h = u
	i = t
	goto z
A:
	v = 0
	goto B
C:
	w = 1
	goto D
r:
	if 48 <= uint32(j) {
		b = g
		goto b
	}
	e = x
	f = y
	goto c
}
func Fn4853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, X, b, D, E, q, g, r, h, s, Y, Z, t, F, G, H int32
	var k, l, aa, ab, ac, I, ad, u, ae, J, K, c, af, L, ag, ah int32
	var ai, e, aj, i, ak, al, am, an, ao, v, ap, aq, ar, N, as, at int32
	var w, x, au, O, y, P, n, o, av, Q, aw, ax, R, z, S, A int32
	var p, ay, j, az, aA, aB, aC, T, aD, aE, B, aF, aG, U, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, V, aV, aW, C int32
	var aX, aY, W, aZ, a0, d int32
	_, _, _ = ar, as, aO
	f = 0
	X = m.G0
	b = X - 112
	m.G0 = b
	D = 9214035
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if E != 0 {
		goto m
	}
	H = D
n:
	k = H
	l = 0
d:
	aa = Fn27806(m, l)
	a = m.M
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ac = Fn27806(m, ab)
	a = m.M
	if aa-ac != 0 {
		d = f
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if I == 97 {
		goto o
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	ae = Fn27955(m, l2)
	a = m.M
	J = 2
	if I == 119 {
		goto p
	}
	K = u
q:
	c = Fn4835(m, l2, ae, b+104, J, K, b+100)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c == 0 {
		goto r
	}
	e = Fn9493(m, 1, 32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	i = Fn9459(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1918986352
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	switch an - 114 {
	case 0:
		goto s
	default:
	case 5:
		goto g
	}
t:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = 0
	aV = Fn4810(m, c+16, aU, V, l4, V, b+108)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != -1 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto c
	}
	if l4&2 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	Fn9217(m, l0, l1, l4, 16, 8580213, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	W = aY
w:
	Fn9438(m, W)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
c:
	Fn7980(m, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = b + 112
	return d
m:
	q = l2 + 1
	g = D
	r = 6
	h = E
x:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if s == 0 {
		k = g
		l = h
		goto d
	}
	if r == 0 {
		k = g
		l = h
		goto d
	}
	if h != s {
		goto y
	}
z:
	t = 1
	F = g + t
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if G != 0 {
		q = q + t
		g = F
		r = r - t
		h = G
		goto x
	}
	H = F
	goto n
y:
	Y = Fn27806(m, h)
	a = m.M
	Z = Fn27806(m, s)
	a = m.M
	if Y != Z {
		k = g
		l = h
		goto d
	}
	goto z
o:
	if l4&2 != 0 {
		d = f
		goto b
	}
	Fn9217(m, l0, l1, l4, 36, 8901548, 0)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		d = f
		goto b
	}
a:
	return 0
p:
	K = J
	goto q
r:
	if l4&2 != 0 {
		d = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	Fn9217(m, l0, l1, l4, 19, 9234445, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = f
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn9217(m, l0, l1, l4, 61, 9275090, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = f
	goto b
g:
	v = 0
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if ap != 1 {
		j = v
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if aq&8 != 0 {
		j = v
		goto e
	}
	ar = 25545332
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N == 0 {
		goto A
	}
	w = N
B:
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	au = *(*int32)(unsafe.Add(a, _consts[33]))
	O = *(*int32)(unsafe.Add(a, uint32(x+(au|w)<<2)))
	if O == -1 {
		goto C
	}
	y = O + x
	P = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if P == c {
		A = y
		goto i
	}
	n = y
	o = P
D:
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if av != w {
		goto f
	}
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != aw {
		goto f
	}
	ax = Fn27942(m, o+16, c+16, Q)
	a = m.M
	if ax == 0 {
		A = n
		goto i
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == -1 {
		goto E
	}
	z = R + x
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if S != c {
		n = z
		o = S
		goto D
	}
	A = z
i:
	p = A
j:
	if p == 0 {
		j = v
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	j = ay
e:
	az = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if az != 1 {
		goto k
	}
	if j != 0 {
		goto F
	}
G:
	if l4&2 != 0 {
		goto c
	}
	Fn9217(m, l0, l1, l4, 37, 8401529, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
s:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if ao != 43 {
		goto t
	}
	goto g
A:
	as = Fn11765(m, c)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = at
	goto B
C:
	p = 0
	goto j
E:
	p = 0
	goto j
k:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = 0
	aD = Fn4825(m, aC, T, T, l4, b+96, b+108)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+229)))
	if aJ&1 == 0 {
		goto l
	}
	aK = Fn4880(m, b+96)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != -1 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM == 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN + 16
	aO = Fn11843(m, b+108, 0, 8925718, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if l4&2 == 0 {
		goto I
	}
J:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9438(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
F:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+228)))
	if aA&128 != 0 {
		goto k
	}
	goto G
H:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto c
	}
	if l4&2 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	Fn9217(m, l0, 0, l4, 21, 8580213, b+48)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = aG
L:
	Fn9438(m, U)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
K:
	U = B
	goto L
l:
	d = e
	goto b
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	Fn9217(m, l0, l1, l4, 21, 8580213, b - -64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto J
u:
	d = e
	goto b
v:
	W = C
	goto w
}
func Fn4876(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, az, e, aA, aB, R, t, S, u, v, aC, T, aD, g, w, U int32
	var V, W, x, k, y, l, z, aE, aF, A, X, Y, Z, p, q, aG int32
	var aH, aI, aa, aJ, ab, h, ac, B, C, D, ad, ae, af, E, ag, F int32
	var o, aK, ah, aL, aM, n, f, aN, aO, aP, G, ai, aQ, aR, aS, aj int32
	var aT, d, ak, H, aU, b, aV, aW, aX, aY, al, aZ, a0, I, a1, a2 int32
	var a3, am, a4, a5, a6, an, a7, ao, a8, a9, J, K, ba, ap, L, aq int32
	var r, s, bb, ar, bc, bd, as, N, at, O, P, Q, be, bf, bg, au int32
	var bh, bi, bj, av, bk, bl, bm, aw, bn, i, ax, bo, bp, bq, br, bs int32
	var bt, ay, bu, bv, bw, bx, by, bz, bA, c int32
	_, _ = a8, bq
	j = 0
	az = m.G0
	e = az - 32
	m.G0 = e
	aA = *(*int32)(unsafe.Add(a, _consts[35]))
	if base.B2i32(aA != j) == 0 {
		c = j
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[36]))
	if aB == 0 {
		c = j
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[37]))
	if R != 0 {
		g = R
		goto d
	}
	t = 0
	S = *(*int32)(unsafe.Add(a, _consts[35]))
	if S == t {
		g = t
		goto d
	}
	u = S
p:
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v != 0 {
		goto q
	}
r:
	T = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if T != 0 {
		u = T
		goto p
	}
	g = t
d:
	if g == 0 {
		c = j
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(w) < 7 {
		c = j
		goto b
	}
	U = g + 16
	V = 9214035
	W = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if W != 0 {
		goto s
	}
	Z = V
t:
	p = Z
	q = 0
e:
	aG = Fn27806(m, q)
	a = m.M
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aI = Fn27806(m, aH)
	a = m.M
	aa = aG - aI
	aJ = *(*int32)(unsafe.Add(a, _consts[38]))
	if aJ == 0 {
		goto h
	}
	if aa != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[39]))
	h = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if uint32(w-7) < uint32(h) {
		goto f
	}
	ac = ab + 16
	B = 0
	if h == B {
		F = B
		goto i
	}
	C = g + 23
	D = ac
	ad = h
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ae == af {
		goto v
	}
	F = ae - af
i:
	if F != 0 {
		goto f
	}
	o = Fn9485(m, h&-8+24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ah = o + 16
	if h != 0 {
		goto w
	}
x:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+h))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, _consts[38]))
	d = o
	ak = aM
y:
	H = ak + 36
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Fn4834(m, l0+16, aU, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aW == 47 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao == 0 {
		goto A
	}
	J = ao
B:
	K = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(K+(ba|J)<<2)))
	if ap == -1 {
		goto C
	}
	L = ap + K
	aq = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aq == b {
		O = L
		goto j
	}
	r = L
	s = aq
D:
	bb = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bb != J {
		goto g
	}
	if s == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ar != bc {
		goto g
	}
	bd = Fn27942(m, s+16, b+16, ar)
	a = m.M
	if bd == 0 {
		O = r
		goto j
	}
g:
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if as == -1 {
		goto E
	}
	N = as + K
	at = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if at != b {
		r = N
		s = at
		goto D
	}
	O = N
j:
	P = O
k:
	if P == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	Q = Fn11845(m, 0, 9030753, e+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bf&64 != 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	au = bg - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto m
	}
	Fn9438(m, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
m:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bi&64 != 0 {
		c = Q
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	av = bj - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		c = Q
		goto b
	}
	Fn9438(m, d)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c = Q
b:
	m.G0 = e + 32
	return c
F:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+104))
	g = aD
	goto d
q:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aC != 1 {
		goto F
	}
	goto r
s:
	x = g + 17
	k = V
	y = 6
	l = W
G:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if z == 0 {
		p = k
		q = l
		goto e
	}
	if y == 0 {
		p = k
		q = l
		goto e
	}
	if l != z {
		goto H
	}
I:
	A = 1
	X = k + A
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if Y != 0 {
		x = x + A
		k = X
		y = y - A
		l = Y
		goto G
	}
	Z = X
	goto t
H:
	aE = Fn27806(m, l)
	a = m.M
	aF = Fn27806(m, z)
	a = m.M
	if aE != aF {
		p = k
		q = l
		goto e
	}
	goto I
c:
	ax = *(*int32)(unsafe.Add(a, _consts[40]))
	bo = Fn27955(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 58
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	bp = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	bq = Fn11843(m, e+28, bo+4097, 8559663, e)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bs&64 != 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = bt - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto n
	}
	Fn9438(m, i)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
n:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bx = Fn8908(m, l0+16, bv, bw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Fn9438(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c = bx
	goto b
f:
	n = 0
	f = Fn4836(m, U, w, n, 1, n)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if f == 0 {
		c = n
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aO != 46 {
		i = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = 0
	ai = Fn4877(m, f+16, aP, G, G, G)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if ai != 0 {
		d = f
		ak = ai
		goto y
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aR&64 != 0 {
		c = n
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = aS - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		c = n
		goto b
	}
	Fn9438(m, f)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = n
	goto b
h:
	if aa != 0 {
		c = j
		goto b
	}
	goto f
v:
	E = 1
	ag = ad - E
	if ag != 0 {
		C = C + E
		D = D + E
		ad = ag
		goto u
	}
	F = B
	goto i
a:
	return 0
w:
	base.MemoryCopy(m, ah, ac, h)
	goto x
l:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bl&64 != 0 {
		i = d
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = bm - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if aw != 0 {
		i = d
		goto c
	}
	Fn9438(m, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	i = d
	goto c
z:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = Fn11250(m, H, b+17, aX-1)
	a = m.M
	if aY == 0 {
		goto l
	}
	al = 16
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = Fn11779(m, 9214035, 7, d+al, aZ, b+al, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if a2&64 != 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	am = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		goto o
	}
	Fn9438(m, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
o:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a5&64 != 0 {
		c = I
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	an = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		c = I
		goto b
	}
	Fn9438(m, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	c = I
	goto b
A:
	a8 = Fn11765(m, b)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = a9
	goto B
C:
	P = 0
	goto k
E:
	P = 0
	goto k
}
func Fn4938(m *base.Module, l0 int32) {
	a := m.M
	var t, u, Z, f, v, d, aa, w, g, x, b, y, z, ab, A, o int32
	var B, C, h, D, E, ac, i, F, G, ad, H, I, ae, p, J, j int32
	var q, e, af, K, L, N, k, ag, O, P, c, Q, r, ah, R, l int32
	var S, T, s, U, V, ai, n, W, X, aj, Y, ak int32
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Z != 0 {
		j = t
		q = u
		for {
			e = l0 + j
			af = *(*int32)(unsafe.Add(a, uint32(e+1596)))
			K = 0
			L = 1
			N = e + 12
			k = *(*int32)(unsafe.Add(a, uint32(N)))
			*(*int32)(unsafe.Add(a, uint32(e+8))) = af ^ (K-q&L)&-1727483681 ^ int32(uint32(k&2147483646|q&-2147483648)>>(uint(L)%32))
			if base.B2i32(j == 904) == K {
				ag = *(*int32)(unsafe.Add(a, uint32(e+1600)))
				O = 1
				P = *(*int32)(unsafe.Add(a, uint32(e+16)))
				*(*int32)(unsafe.Add(a, uint32(N))) = ag ^ (0-k&O)&-1727483681 ^ int32(uint32(P&2147483646|k&-2147483648)>>(uint(O)%32))
				j = j + 8
				q = P
				continue
			}
			break
			break
		}
		c = e - 896
		Q = -396
		r = k
		for {
			ah = *(*int32)(unsafe.Add(a, uint32(c)))
			R = 0
			l = 1
			S = -1727483681
			T = c + 912
			s = *(*int32)(unsafe.Add(a, uint32(T)))
			U = 2147483646
			V = -2147483648
			*(*int32)(unsafe.Add(a, uint32(c+908))) = ah ^ (R-r&l)&S ^ int32(uint32(s&U|r&V)>>(uint(l)%32))
			ai = *(*int32)(unsafe.Add(a, uint32(c+4)))
			n = *(*int32)(unsafe.Add(a, uint32(c+916)))
			*(*int32)(unsafe.Add(a, uint32(T))) = ai ^ (R-s&l)&S ^ int32(uint32(n&U|s&V)>>(uint(l)%32))
			W = c + 8
			X = Q + 2
			if X != 0 {
				c = W
				Q = X
				r = n
				continue
			}
			break
			break
		}
		aj = *(*int32)(unsafe.Add(a, uint32(W)))
		Y = 1
		ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(c+916))) = aj ^ (0-n&Y)&-1727483681 ^ int32(uint32(ak&2147483646|n&-2147483648)>>(uint(Y)%32))
	} else {
		f = t
		v = u
		for {
			d = l0 + f
			aa = *(*int32)(unsafe.Add(a, uint32(d+1596)))
			w = d + 12
			g = *(*int32)(unsafe.Add(a, uint32(w)))
			x = 1
			*(*int32)(unsafe.Add(a, uint32(d+8))) = aa ^ int32(uint32(g&2147483646|v&-2147483648)>>(uint(x)%32)) ^ (0-g&x)&-1727483681
			if f == 904 {
				break
			}
			ae = *(*int32)(unsafe.Add(a, uint32(d+1600)))
			p = *(*int32)(unsafe.Add(a, uint32(d+16)))
			J = 1
			*(*int32)(unsafe.Add(a, uint32(w))) = ae ^ int32(uint32(p&2147483646|g&-2147483648)>>(uint(J)%32)) ^ (0-p&J)&-1727483681
			f = f + 8
			v = p
			continue
			break
		}
		b = d - 896
		y = -396
		z = g
		for {
			ab = *(*int32)(unsafe.Add(a, uint32(b)))
			A = b + 912
			o = *(*int32)(unsafe.Add(a, uint32(A)))
			B = 2147483646
			C = -2147483648
			h = 1
			D = 0
			E = -1727483681
			*(*int32)(unsafe.Add(a, uint32(b+908))) = ab ^ int32(uint32(o&B|z&C)>>(uint(h)%32)) ^ (D-o&h)&E
			ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
			i = *(*int32)(unsafe.Add(a, uint32(b+916)))
			*(*int32)(unsafe.Add(a, uint32(A))) = ac ^ int32(uint32(i&B|o&C)>>(uint(h)%32)) ^ (D-i&h)&E
			F = b + 8
			G = y + 2
			if G != 0 {
				b = F
				y = G
				z = i
				continue
			}
			break
			break
		}
		ad = *(*int32)(unsafe.Add(a, uint32(F)))
		H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		I = 1
		*(*int32)(unsafe.Add(a, uint32(b+916))) = ad ^ int32(uint32(H&2147483646|i&-2147483648)>>(uint(I)%32)) ^ (0-H&I)&-1727483681
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn5381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, a3, c, v, a4, w, a5, a6, ae, af, a7, ag, a8, A, B, C int32
	var D, a9, ah, x, ba, ai, E, aj, bb, bc, o, ak, j, k, l, n int32
	var bd, e, al, d, am, F, G, an, be, ao, bf, ap, H, aq, I, ar int32
	var as, J, K, at, bg, au, bh, av, L, aw, N, bi, ax, ay, O, P int32
	var az, bj, aA, bk, aB, Q, aC, R, aD, aE, S, T, aF, bl, aG, bm int32
	var aH, U, aI, V, bn, aJ, aK, W, X, aL, bo, aM, bp, aN, Y, aO int32
	var Z, bq, p, aP, aQ, aa, ab, aR, br, aS, bs, aT, ac, aU, ad, f int32
	var g, h, i, aV, q, s, t, u, y, aW, bt, bu, bv, bw, bx, by int32
	var z, aX, bz, bA, aY, aZ, bB, bC, a0, bD, bE, a1, a2, r int32
	b = 0
	a3 = m.G0
	c = a3 - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v) <= 2 {
		goto n
	}
	w = l0 + 48
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a5 == 6 {
		goto o
	}
	ae = 1
	af = Fn9542(m, w, ae)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if af != 0 {
		ag = af
		goto e
	}
	A = w
	B = ae
	C = 9
	D = 4
f:
	Fn9525(m, C, B, 0, D, A)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	r = -1
d:
	m.G0 = c + 16
	return r
p:
	ah = 1
	x = v - ah
	if x&ah == 0 {
		goto q
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ba != 7 {
		goto r
	}
	ai = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if aj == 0 {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(E)+16))
	o = bc
	ak = aj
	j = b
	k = b
	l = b
	n = b
t:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if bd != 6 {
		f = j
		g = k
		h = l
		i = n
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if al != 2 {
		p = al
		goto c
	}
	d = e + 16
	am = 9012780
	if d == am {
		goto u
	}
	F = d
	G = am
	an = 2
v:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[41]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[41]))))
	if ao == ap {
		goto w
	}
	I = ao - ap
g:
	if I != 0 {
		goto x
	}
y:
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	f = bi
	g = k
	h = l
	i = n
b:
	aV = ak - 1
	if aV != 0 {
		o = o + (bb<<1&8 ^ 24)
		ak = aV
		j = f
		k = g
		l = h
		n = i
		goto t
	}
	q = ai
	s = f
	t = g
	u = h
	y = i
h:
	aW = 0
	Fn5440(m, c, v-q+u+y+base.B2i32(t != aW)+base.B2i32(s != aW), 9124694, 4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn5481(m, c, ag, l1, l4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if s != 0 {
		goto z
	}
A:
	if t != 0 {
		goto B
	}
C:
	if y != 0 {
		goto D
	}
E:
	if u != 0 {
		goto F
	}
G:
	if q < x {
		goto H
	}
I:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bE
	a1 = 0
	if u != 0 {
		goto J
	}
	a2 = a1
K:
	*(*int32)(unsafe.Add(a, uint32(l5))) = a2
	r = a1
	goto d
n:
	Fn9524(m, 3, -1)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		A = b
		B = b
		C = 1
		D = 0
		goto f
	}
a:
	return 0
e:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if a8&8 == 0 {
		goto p
	}
	A = w
	B = v
	C = 10
	D = 0
	goto f
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	ag = a6
	goto e
q:
	q = 0
	s = b
	t = b
	u = b
	y = b
	goto h
r:
	r = -1
	goto d
s:
	q = ai
	s = b
	t = b
	u = b
	y = b
	goto h
c:
	if p != 4 {
		f = j
		g = k
		h = l
		i = n
		goto b
	}
	aP = e + 16
	aQ = 9061787
	if aP == aQ {
		goto L
	}
	aa = aP
	ab = aQ
	aR = 4
M:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[41]))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[41]))))
	if aS == aT {
		goto N
	}
	ad = aS - aT
i:
	if ad != 0 {
		f = j
		g = k
		h = l
		i = n
		goto b
	}
	if x != 3 {
		goto O
	}
	f = j
	g = k
	h = 1
	i = n
	goto b
P:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ax != 2 {
		p = ax
		goto c
	}
	ay = 9025857
	if d == ay {
		goto Q
	}
	O = d
	P = ay
	az = 2
R:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[41]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[41]))))
	if aA == aB {
		goto S
	}
	R = aA - aB
j:
	if R != 0 {
		goto T
	}
U:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	f = j
	g = bn
	h = l
	i = n
	goto b
u:
	I = 0
	goto g
V:
	I = 0
	goto g
w:
	H = 1
	aq = an - H
	if aq != 0 {
		F = F + H
		G = G + H
		an = aq
		goto v
	}
	goto V
x:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ar != 2 {
		p = ar
		goto c
	}
	as = 9012560
	if d == as {
		goto W
	}
	J = d
	K = as
	at = 2
X:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[41]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[41]))))
	if au == av {
		goto Y
	}
	N = au - av
k:
	if N != 0 {
		goto P
	}
	goto y
W:
	N = 0
	goto k
Z:
	N = 0
	goto k
Y:
	L = 1
	aw = at - L
	if aw != 0 {
		J = J + L
		K = K + L
		at = aw
		goto X
	}
	goto Z
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aJ != 2 {
		p = aJ
		goto c
	}
	aK = 9093030
	if d == aK {
		goto ab
	}
	W = d
	X = aK
	aL = 2
ac:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[41]))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[41]))))
	if aM == aN {
		goto ad
	}
	Z = aM - aN
l:
	if Z == 0 {
		goto ae
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = bq
	goto c
Q:
	R = 0
	goto j
af:
	R = 0
	goto j
S:
	Q = 1
	aC = az - Q
	if aC != 0 {
		O = O + Q
		P = P + Q
		az = aC
		goto R
	}
	goto af
T:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aD != 2 {
		p = aD
		goto c
	}
	aE = 9027084
	if d == aE {
		goto ag
	}
	S = d
	T = aE
	aF = 2
ah:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[41]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[41]))))
	if aG == aH {
		goto ai
	}
	V = aG - aH
m:
	if V != 0 {
		goto aa
	}
	goto U
ag:
	V = 0
	goto m
aj:
	V = 0
	goto m
ai:
	U = 1
	aI = aF - U
	if aI != 0 {
		S = S + U
		T = T + U
		aF = aI
		goto ah
	}
	goto aj
ab:
	Z = 0
	goto l
ak:
	Z = 0
	goto l
ad:
	Y = 1
	aO = aL - Y
	if aO != 0 {
		W = W + Y
		X = X + Y
		aL = aO
		goto ac
	}
	goto ak
ae:
	f = j
	g = k
	h = l
	i = 1
	goto b
L:
	ad = 0
	goto i
al:
	ad = 0
	goto i
N:
	ac = 1
	aU = aR - ac
	if aU != 0 {
		aa = aa + ac
		ab = ab + ac
		aR = aU
		goto M
	}
	goto al
O:
	r = -1
	goto d
z:
	Fn5479(m, c, s)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto A
B:
	Fn5479(m, c, t)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto C
D:
	Fn5441(m, c, 9093030, 2)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto E
F:
	Fn5441(m, c, 9061787, 4)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto G
H:
	z = q<<4 + l0 + 80
	aX = q
am:
	bz = Fn5331(m, c, z-16)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == -1 {
		goto an
	}
	Fn5478(m, c, z, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	a0 = aX + 2
	if a0 < x {
		z = z + 32
		aX = a0
		goto am
	}
	goto I
an:
	aY = -1
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ == 0 {
		r = aY
		goto d
	}
	Fn9438(m, aZ)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	r = aY
	goto d
J:
	a2 = -559038242
	goto K
}
func Fn5809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, c, ad, p, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var q, aq, b, r, ar, as, at, s, t, u, au, av, aw, v, ax, ay int32
	var j, az, aA, aB, aC, aD, d, k, w, aE, aF, aG, x, aH, y, aI int32
	var z, A, f, aJ, aK, B, l, g, e, n, C, aL, aM, aN, D, aO int32
	var E, aP, F, G, h, aQ, aR, H, o, i, I, aS, aT, J, aU, K int32
	var aV, aW, aX, L, aY, N, aZ, O, a0, P, a1, a2, a3, Q, a4, R int32
	var a5, a6, a7, S, a8, T, a9, U, ba, bb, bc, bd, V, be, W, bf int32
	var bg, X, bh, bi, bj, bk int32
	var Y, bl, Z, aa, ab int64
	_ = ao
	ac = m.G0
	c = ac - 16
	m.G0 = c
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+uint32(_consts[42]))))
	if ad == 65535 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = Fn5335(m, l0, af, l3, c+12, c+8, c+2, c+4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto q
	}
	ai = int32(*(*int16)(unsafe.Add(a, uint32(l2)+uint32(_consts[42]))))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = Fn5909(m, l2, ai, aj, ak, 42)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G0
	b = aq - 32
	m.G0 = b
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn9438(m, q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn11253(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	if r == 0 {
		goto h
	}
	s = 1
	t = r
s:
	u = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	if s&u == 0 {
		goto t
	}
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[43])))
	if aw != 42 {
		goto b
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[44])))
	if bl == -1 {
		goto b
	}
	v = Fn11253(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[44])))
	if Z != 0 {
		goto v
	}
	d = v
w:
	k = 1
	w = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aE&4 != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y+(aI|k)<<2)))
	if z == -1 {
		l = w
		goto e
	}
	A = z
y:
	f = A + y
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aJ != k {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aK != 0 {
		goto i
	}
	g = f
j:
	if g == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = 2
	C = 0
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aL&4 != 0 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E+(aP|n)<<2)))
	if F == -1 {
		o = C
		goto f
	}
	G = F
A:
	h = G + E
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aQ != n {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aR != 0 {
		goto k
	}
	i = h
l:
	if i != 0 {
		goto B
	}
m:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if aT == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aU - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11795(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
n:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aX == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aY - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto c
	}
C:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
h:
	m.G0 = b + 32
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9438(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	return
p:
	p = 0
	Fn8924(m, p, 2, 8626322, p)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto g
	}
a:
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
r:
	an = *(*int32)(unsafe.Add(a, _consts[45]))
	ao = Fn9980(m, an, 9287435, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	U = a9 + 16
	ba = Fn27955(m, U)
	a = m.M
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	Fn9574(m, l1, U, ba, base.B2i32(bb == 49))
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if bd == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	W = be - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11795(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
o:
	X = t - 1
	if X != 0 {
		s = 0
		t = X
		goto s
	}
	goto h
d:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if a7 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(S)))
	T = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T == 0 {
		goto C
	}
	goto c
b:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if a3 == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11795(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto d
t:
	au = Fn5912(m, l2, l2+83024)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au < 0 {
		goto b
	}
	goto u
E:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if aZ == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	P = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11795(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
v:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[46])))
	aa = Z
F:
	j = Fn5458(m, ay, b+28)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if j == 0 {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9593(m, b+8, j, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn9438(m, j)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ab = aa - 1
	if ab != 0 {
		aa = ab
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = aD
	goto w
e:
	g = l
	goto j
x:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(k) < uint32(aF) {
		goto G
	}
H:
	g = 0
	goto j
G:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = aG + 16
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aH != 0 {
		l = x
		goto e
	}
	goto H
I:
	l = w
	goto e
i:
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if B != -1 {
		A = B
		goto y
	}
	goto I
f:
	i = o
	goto l
z:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(n) < uint32(aM) {
		goto J
	}
K:
	i = 0
	goto l
J:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = aN + 32
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aO != 0 {
		o = D
		goto f
	}
	goto K
L:
	o = C
	goto f
k:
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if H != -1 {
		G = H
		goto A
	}
	goto L
B:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if aS == 2 {
		goto D
	}
	goto m
	goto m
}
func Fn6352(m *base.Module, l0 int32) {
	a := m.M
	var T, b, j, c, y, k, f, z, l, U, n, V, W, A, X, o int32
	var B, C, D, g, Y, Z, aa, ab, E, ac, F, p, G, q, r, h int32
	var s, H, t, ad, u, ae, af, I, ag, v, J, K, L, i, ah, ai int32
	var aj, ak, N, al, am, O, an, ao, w, ap, aq, ar, as, d, at, au int32
	var P, av, aw, x, ax, ay, az, Q, aA, e, aB, aC, R, aD, aE, aF int32
	var aG int32
	var S int64
	_, _, _, _ = V, Z, ae, ai
	T = m.G0
	b = T - 96
	m.G0 = b
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	j = -128
	c = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	if y == 0 {
		p = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	if k == 0 {
		p = c
		goto b
	}
	f = Fn27955(m, k)
	a = m.M
	if c != 0 {
		goto f
	}
	n = f
g:
	V = Fn11736(m, b+88, n, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	X = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = n
	B = A
	C = X
h:
	if f != 0 {
		goto i
	}
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = o
	g = o + 1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(Y) <= uint32(g) {
		goto k
	}
	E = D
l:
	ac = 32
	*(*uint8)(unsafe.Add(a, uint32(E+g+15))) = uint8(ac)
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = g
	p = F
b:
	G = j + 4
	if G != 0 {
		j = G
		c = p
		goto e
	}
	q = -384
m:
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[48])))
	if r != 0 {
		goto n
	}
o:
	O = q + 12
	if O != 0 {
		q = O
		goto m
	}
	Fn7596(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8447270
	Fn7598(m, 2, b - -64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8817096
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8518953
	Fn7598(m, 2, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8817096
	*(*int32)(unsafe.Add(a, uint32(b))) = 8518922
	Fn7598(m, 2, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
s:
	Fn7599(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn9028(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.G0 = b + 96
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = z + f
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(l) < uint32(U) {
		o = l
		B = c
		C = z
		goto h
	}
	n = l
	goto g
a:
	return
i:
	base.MemoryCopy(m, B+C+16, k, f)
	goto j
k:
	Z = Fn11736(m, b+88, g, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	E = ab
	goto l
n:
	h = Fn27955(m, r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s != 0 {
		goto t
	}
	u = h
u:
	ae = Fn11736(m, b+80, u, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(I)+12))
	v = u
	J = I
	K = ag
v:
	if h != 0 {
		goto w
	}
x:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = v
	i = v + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(ah) <= uint32(i) {
		goto y
	}
	N = L
z:
	al = 32
	*(*uint8)(unsafe.Add(a, uint32(N+i+15))) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = i
	goto o
t:
	H = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = H + h
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(t) < uint32(ad) {
		v = t
		J = s
		K = H
		goto v
	}
	u = t
	goto u
w:
	base.MemoryCopy(m, J+K+16, r, h)
	goto x
y:
	ai = Fn11736(m, b+80, i, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	N = ak
	goto z
p:
	ap = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(w+ap)+16)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8518953
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 16
	Fn7598(m, 2, b+48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if d != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto q
A:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if at&64 != 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	P = au - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto B
r:
	ax = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(x+ax)+16)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8518922
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Q = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az + Q
	Fn7598(m, 2, b+Q)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if e != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto s
C:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aB&64 != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	R = aC - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto d
	}
	Fn9438(m, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto D
}
func Fn7395(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, g, f, w, K, L, b, N, n, x, h, c, d, s, y, i int32
	var o, z, A, O, P, j, p, t, k, u, B, C, Q, D, R, S int32
	var T, E, U, V, F, e, G, W, X, q, Y, Z, l, aa, H, ab int32
	var ac, r, v int32
	var I int64
	J = m.G0
	g = J - 32
	m.G0 = g
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(w-3) < uint32(f) {
		goto i
	}
	b = Fn9488(m, 2, f, 24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f << 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	n = b + 16
	if f != 0 {
		goto j
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(F)
	e = F
	G = n
k:
	I = 1
	if uint64(base.I64_extend_i32_u(f)<<(uint(I)%64)|I-base.I64_extend_i32_u(e)) < 4097 {
		goto l
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if W&64 != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X != 1 {
		goto e
	}
	q = Fn9490(m, b, 1, e, 24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Z & -513
	r = q
c:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	v = r
f:
	m.G0 = g + 32
	return v
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	Fn11873(m, 8539866, g)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, _consts[50]))
		v = L
		goto f
	}
a:
	return 0
j:
	x = 0
	h = x
	c = x
	d = 0
m:
	s = h + (l0 + 16)
	y = f - h
	i = Fn27861(m, 0, s, y)
	a = m.M
	if i < 0 {
		t = h
		k = c
		u = d
		goto g
	}
	if 2 <= uint32(i) {
		goto n
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch o - 10 {
	case 0, 25, 26, 28, 30, 31, 32, 49, 50, 52, 53, 81, 82, 83, 84, 86, 113, 114, 115, 116:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 27, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 51, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 85, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112:
		j = c
		p = d
		goto b
	case 24, 29:
		goto o
	default:
	}
	if o != 255 {
		j = c
		p = d
		goto b
	}
d:
	P = 92
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(P)
	j = c + 1
	p = d
b:
	*(*uint8)(unsafe.Add(a, uint32(j+n))) = uint8(o)
	t = h
	k = j + 1
	u = p
g:
	B = t + 1
	if uint32(B) < uint32(f) {
		h = B
		c = k
		d = u
		goto m
	}
	C = b + 16
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(C+k))) = uint8(Q)
	D = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(k) <= uint32(D+1) {
		e = k
		G = C
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	Fn11873(m, 8539810, g+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if S&64 != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	E = T - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto h
	}
	Fn9438(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
h:
	V = *(*int32)(unsafe.Add(a, _consts[50]))
	v = V
	goto f
n:
	if i != 0 {
		goto p
	}
q:
	t = h + i - 1
	k = c + i
	u = d
	goto g
p:
	base.MemoryCopy(m, c+n, s, i)
	goto q
o:
	if d == 0 {
		goto r
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O != o {
		goto d
	}
	j = c
	p = 0
	goto b
r:
	z = 1
	A = Fn27941(m, s+z, o, y-z)
	a = m.M
	if A == 0 {
		goto d
	}
	j = c
	p = A
	goto b
l:
	r = b
	goto c
e:
	l = Fn9485(m, e&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	H = e + 1
	if H != 0 {
		goto s
	}
t:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ab&64 != 0 {
		r = l
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac - 1
	r = l
	goto c
s:
	base.MemoryCopy(m, l+16, G, H)
	goto t
}
func Fn7432(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, d, h, i, c, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = p, s, v, y, B, E, H, K, O, R, U, X, aa
	e = m.G0
	b = e - 352
	m.G0 = b
	f = Fn9242(m, l0, b+208)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	d = Fn11256(m, 26)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Fn11264(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	aC = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*uint32)(unsafe.Add(a, uint32(b)+192)) = uint32(aC)
	aD = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint32)(unsafe.Add(a, uint32(b)+176)) = uint32(aD)
	j = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*uint32)(unsafe.Add(a, uint32(b)+144)) = uint32(aE)
	k = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	aF = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	aG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aG)
	aH = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint32)(unsafe.Add(a, uint32(b)+64)) = uint32(aH)
	aI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(aI)
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aJ)
	n = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	aK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aK)
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = Fn11301(m, o, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = Fn11301(m, r, b+176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = Fn11301(m, u, b+160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = Fn11301(m, x, b+144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn11301(m, A, b+128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = Fn11301(m, D, b+112)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = Fn11301(m, G, b+96)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = Fn11301(m, J, b+80)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = Fn11301(m, N, b - -64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = Fn11301(m, Q, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = Fn11301(m, T, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = Fn11301(m, W, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = Fn11301(m, Z, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11291(m, ac, 8427016, 3, b+192)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11291(m, ae, 8633540, 3, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11291(m, ag, 8854400, 4, b+160)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11291(m, ai, 8721313, 5, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11291(m, ak, 8889756, 3, b+128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11291(m, am, 8892088, 3, b+112)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11291(m, ao, 8427015, 4, b+96)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11291(m, aq, 8773817, 4, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11291(m, as, 8819549, 5, b - -64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11291(m, au, 8819286, 5, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11291(m, aw, 8819539, 5, b+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11291(m, ay, 8772147, 7, b+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11291(m, aA, 8533826, 6, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	m.G0 = b + 352
	return
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn7608(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, X, i, b, Y, w, Z, aa, ab, ac, x, ad, ae, o, p, af int32
	var y, q, z, j, k, ag, A, ah, ai, B, r, C, s, d, D, E int32
	var aj, F, G, t, H, ak, I, J, c, l, al, am, an, K, g, L int32
	var N, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, u, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, O, P, aP int32
	var h, Q, aQ, e, aR, aS, aT, aU, aV, aW, aX, aY, aZ, R, a0, a1 int32
	var a2, S, a3, f, n, a4, T, a5, a6, a7, U, a8, a9, ba, bb, bc int32
	var V, bd, be, bf, bg, bh, bi, W, bj int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aa, ac, ad, aq, as, au, ax, az, aF, aI, aL, aN, aS, aW, a5, a9
	_, _ = bf, bh
	v = 0
	X = m.G0
	i = X - 16
	m.G0 = i
	b = Fn9485(m, l1&8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	w = b + 16
	if l1 != 0 {
		goto j
	}
k:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+w))) = uint8(Z)
	aa = Fn9854(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 25636192
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == 0 {
		goto l
	}
	o = x
m:
	p = *(*int32)(unsafe.Add(a, _consts[51]))
	af = *(*int32)(unsafe.Add(a, _consts[52]))
	y = *(*int32)(unsafe.Add(a, uint32(p+(af|o)<<2)))
	if y == -1 {
		goto n
	}
	q = y + p
	z = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if z == b {
		s = q
		goto f
	}
	j = q
	k = z
o:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ag != o {
		goto c
	}
	if k == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if A != ah {
		goto c
	}
	ai = Fn27942(m, k+16, b+16, A)
	a = m.M
	if ai == 0 {
		s = j
		goto f
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if B == -1 {
		goto p
	}
	r = B + p
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if C != b {
		j = r
		k = C
		goto o
	}
	s = r
f:
	d = s
g:
	if d == 0 {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if D == 10 {
		goto q
	}
	F = d
	G = D
r:
	if G&255 != 7 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if H == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)+16))
	I = v
	J = H
	c = ak
	l = v
s:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if al&4 != 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = an
	g = am
	L = l
	N = c + 24
u:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ao == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, _consts[53]))
	if ap == 0 {
		goto v
	}
w:
	au = Fn8985(m, 9272390, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn27955(m, l0)
	a = m.M
	ax = Fn8985(m, l0, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn8985(m, 9267703, 2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if g != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	Fn7595(m, 8433155, i)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
h:
	aI = Fn8985(m, 9006142, 2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[53]))
	if aK == 0 {
		goto y
	}
	aN = Fn8985(m, 9295112, 4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
z:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O == 10 {
		goto A
	}
	h = c
	Q = O
B:
	switch Q&255 - 6 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	S = Fn11646(m, h)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	f = S
	n = S
E:
	a4 = *(*int32)(unsafe.Add(a, _consts[53]))
	if a4 == 0 {
		goto F
	}
	U = n + 16
	a8 = Fn27955(m, U)
	a = m.M
	a9 = Fn8985(m, U, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
i:
	if f == 0 {
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bb&64 != 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	V = bc - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto b
	}
	Fn9438(m, f)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
b:
	be = *(*int32)(unsafe.Add(a, _consts[53]))
	if be == 0 {
		goto G
	}
	bh = Fn8985(m, 9355080, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
e:
	W = J - 1
	if W != 0 {
		I = g
		J = W
		c = N
		l = L
		goto s
	}
d:
	Fn9438(m, b)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		m.G0 = i + 16
		return
	}
a:
	return
j:
	base.MemoryCopy(m, w, l0, l1)
	goto k
l:
	ad = Fn11765(m, b)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = ae
	goto m
n:
	d = 0
	goto g
p:
	d = 0
	goto g
q:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	F = E + 8
	G = aj
	goto r
t:
	K = l
	g = I
	L = l + 1
	N = c + 16
	goto u
v:
	aq = Fn8985(m, 9138440, 4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn8985(m, 9154836, 14)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto w
x:
	u = g + 16
	aB = *(*int32)(unsafe.Add(a, _consts[53]))
	if aB == 0 {
		goto H
	}
	aE = Fn27955(m, u)
	a = m.M
	aF = Fn8985(m, u, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
H:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn7609(m, u, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto h
y:
	aL = Fn8985(m, 9154686, 19)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto z
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	f = 0
	n = a2
	goto E
D:
	aQ = *(*int32)(unsafe.Add(a, _consts[53]))
	if aQ == 0 {
		goto I
	}
	Fn11849(m, h)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
A:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	h = P + 8
	Q = aP
	goto B
I:
	e = Fn11846(m, h)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn8985(m, 9139639, 5)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn7609(m, e+16, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn8985(m, 9139652, 6)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aY&64 != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	R = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto b
	}
	Fn9438(m, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
F:
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if T == 0 {
		goto J
	}
	Fn7609(m, n+16, T)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto i
J:
	a5 = Fn8985(m, 9139344, 15)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto i
G:
	bf = Fn8985(m, 9328690, 11)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7658(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, an, b, n, ao, ap, aq, o, p, c, q, r, j, s, Q, g int32
	var ar, d, as, at, t, au, u, v, k, w, x, R, e, f, S, T int32
	var y, z, A, B, U, V, W, X, av, h, C, Y, D, i, E, F int32
	var G, H, Z, aw, I, J, aa, K, ab, ac, ad, ae, af, ax, ay, ag int32
	var ah, L, N, ai, aj, ak, al, O, am, az, aA, aB, P, aC int32
	l = 0
	an = m.G0
	b = an - 48
	m.G0 = b
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	ap = Fn9560(m, ao, 8710500, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Q = base.B2i32(c == s) & base.B2i32(j == s) & base.B2i32(uint32(r) < uint32(p))
	if Q != 0 {
		goto f
	}
	g = o
g:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = Fn9499(m, ar+1, 4, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	t = Fn9499(m, at+1, 4, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	if Q != 0 {
		goto i
	}
	u = q
j:
	v = 1
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = k + v
	if uint32(w) <= uint32(v) {
		goto k
	}
	x = w
l:
	R = x & 3
	if 4 <= uint32(w) {
		goto m
	}
	z = l
n:
	A = c * z
	B = d + z<<2
	U = R
o:
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	V = U - 1
	if V != 0 {
		A = A + c
		B = B + 4
		U = V
		goto o
	}
p:
	W = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if W == 0 {
		goto q
	}
	X = 16
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	C = d
	D = av
	E = t
	G = l
	h = C
	Y = D
	i = E
	F = G
r:
	H = Y + j
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if k != 0 {
		goto s
	}
t:
	al = F + 1
	if al != W {
		C = i
		D = H
		E = h
		G = al
		h = C
		Y = D
		i = E
		F = G
		goto r
	}
	O = i
	am = h
u:
	az = *(*int32)(unsafe.Add(a, uint32(O+k<<2)))
	Fn9438(m, O)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn9438(m, am)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	P = az
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
b:
	m.G0 = b + 48
	return
a:
	return
h:
	Fn9438(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
d:
	P = p * c
	goto c
e:
	P = r * j
	goto c
f:
	g = q
	goto g
i:
	u = o
	goto j
k:
	x = v
	goto l
m:
	e = 0
	f = d
	S = l
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f+12))) = e + c*3
	*(*int32)(unsafe.Add(a, uint32(f+8))) = e + c<<1
	T = 4
	*(*int32)(unsafe.Add(a, uint32(f+T))) = e + c
	y = S + T
	if x&-4 != y {
		e = e + c<<2
		f = f + 16
		S = y
		goto v
	}
	if R == 0 {
		goto p
	}
	z = y
	goto n
q:
	O = d
	am = t
	goto u
s:
	Z = 4
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	I = h + Z
	J = i + Z
	aa = aw
	K = g + X
	ab = k
	ac = H
w:
	ad = c + ac
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	af = ae + j
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(F+(u+X)))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ax != ay {
		goto x
	}
	ag = 0
y:
	ah = ag + aa
	if af < ah {
		goto z
	}
	L = ah
A:
	if ad < L {
		goto B
	}
	N = L
C:
	*(*int32)(unsafe.Add(a, uint32(J))) = N
	ai = 1
	aj = 4
	ak = ab - ai
	if ak != 0 {
		I = I + aj
		J = J + aj
		aa = ae
		K = K + ai
		ab = ak
		ac = N
		goto w
	}
	goto t
x:
	ag = s
	goto y
z:
	L = af
	goto A
B:
	N = ad
	goto C
}
func Fn7729(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cR, dU, c, c8, c9, dV, cS, dW, da, db, dX, dc, cj, dd, dY, dZ int32
	var de, df, dg, dh, di, dj, dk, d0, cT, cU, cV, cW, d1, ck, dl, aw int32
	var d2, dm, d3, cX, k, d4, cY, dn, cZ, do, ax, d, d5, d6, d7, d8 int32
	var f, dp, l, o, ay, c0, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, cl, p, q, cm, r, cn int32
	var s, t, u, v, w, x, y, z, A, B, aT, C, D, co, E, cp int32
	var F, cq, G, H, I, J, K, L, N, O, P, Q, R, aU, cr, dq int32
	var aV, aW, cs, aX, aY, ct, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, h, cu, bc, cv, bd, cw, be, cx, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, cy, c1, dr, ds, dt, du, dv, dw, bp, c2, e int32
	var d9, ea, eb, ec, g, dx, n, S, bq, c3, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, cz, T int32
	var U, cA, V, cB, W, X, Y, Z, aa, ab, ac, ad, ae, af, bL, ag int32
	var ah, cC, ai, cD, aj, cE, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, bM, cF, dy, bN, bO, cG, bP, bQ, cH, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, i, cI, b4, cJ, b5, cK, b6, cL, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, cM, c4, dz, dA, dB, dC, dD int32
	var dE, dF, dG, c5, dH, ed, ee, ef, eg, eh, j, b, ch, dI, dJ, c6 int32
	var ei, dK, cN, dL, ej, ek, dM, dN, dO, dP, dQ, el, em, en, eo, cO int32
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, eG, av, eH, eI, ci, eJ, dR, cP, cQ, dS, eK, eL, c7, eM, eN int32
	var dT, eO int32
	var eP, eQ int64
	_, _, _ = eg, ej, em
	cR = 0
	dU = m.G0
	c = dU - 1200
	m.G0 = c
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c8-3) <= 4294967293 {
		goto h
	}
	cS = l0 + 48
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if dW != 6 {
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(cS)))
	if dc != 0 {
		cj = dc
		goto e
	}
	dg = 0
j:
	if c8 == 1 {
		ck = 0
		goto b
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if dh == 3 {
		ck = 1
		goto b
	}
	di = 2
	if dh == di {
		goto k
	}
	dj = l0 - -64
	dk = Fn9545(m, dj, 2)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dk != 2 {
		goto l
	}
	cT = 9
	cU = dj
	cV = 2
	cW = di
f:
	Fn9525(m, cT, cV, 0, cW, cU)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
c:
	m.G0 = c + 1200
	return
b:
	dl = 0
	aw = Fn9264(m, dg+16, 8990680, 8, dl, dl)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if aw == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	dm = Fn9235(m, aw, c+176, 1024)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if 0 < dm {
		goto n
	}
o:
	ee = Fn9237(m, aw)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = Fn9230(m, aw, 3)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	j = c + 160
	b = c + 8
	ch = c + 32
	dI = *(*int32)(unsafe.Add(a, uint32(b)))
	dJ = 63
	c6 = dI & dJ
	ei = 128
	*(*uint8)(unsafe.Add(a, uint32(ch+c6))) = uint8(ei)
	dK = c6 + 1
	cN = c6 ^ dJ
	if 7 < uint32(cN) {
		goto p
	}
	if cN != 0 {
		goto q
	}
r:
	dL = 64
	ej = Fn7725(m, b, ch, dL)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(b)))
	dM = dL
	dN = ek
	dO = 0
s:
	dP = dM - 8
	if dP != 0 {
		goto t
	}
u:
	dQ = dN << 3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b))) = dQ
	el = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = el
	em = Fn7725(m, b, ch, 64)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(en)
	eo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cO = 8
	ep = int32(uint32(eo) >> (uint(cO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(ep)
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(eq)
	er = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(er)
	es = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(es)
	et = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eu = int32(uint32(et) >> (uint(cO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+5)) = uint8(eu)
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(j)+6)) = uint8(ev)
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(j)+7)) = uint8(ew)
	ex = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(ex)
	ey = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ez = int32(uint32(ey) >> (uint(cO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+9)) = uint8(ez)
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	*(*uint8)(unsafe.Add(a, uint32(j)+10)) = uint8(eA)
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	*(*uint8)(unsafe.Add(a, uint32(j)+11)) = uint8(eB)
	eC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(eC)
	eD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eE = int32(uint32(eD) >> (uint(cO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+13)) = uint8(eE)
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(eF)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(eG)
	Fn22760(m, b, 152)
	a = m.M
	if ee == 0 {
		goto v
	}
	if ck != 0 {
		goto w
	}
	ci = Fn9463(m)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ci)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(ci))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ci
	dR = 16
	cP = ci + dR
	cQ = c + 160
	dS = dR
x:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(eK)>>4))+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(eL)
	c7 = 1
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM&15)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(cP+c7))) = uint8(eN)
	dT = dS - c7
	if dT != 0 {
		cP = cP + 2
		cQ = cQ + c7
		dS = dT
		goto x
	}
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(ci)+48)) = uint8(eO)
	goto c
l:
	ck = base.B2i32(dk != 0)
	goto b
k:
	ck = 0
	goto b
h:
	c9 = 1
	Fn9524(m, c9, 2)
	a = m.M
	dV = m.ExcPending
	if dV == 0 {
		cT = c9
		cU = cR
		cV = cR
		cW = cR
		goto f
	}
a:
	return
g:
	cT = 9
	cU = cS
	cV = de
	cW = df
	goto f
e:
	dd = 16
	dY = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	dZ = Fn27955(m, cj+dd)
	a = m.M
	if dY == dZ {
		dg = cj
		goto j
	}
	de = 1
	df = dd
	goto g
i:
	da = 1
	db = Fn9542(m, cS, da)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if db != 0 {
		cj = db
		goto e
	}
	de = da
	df = 16
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
n:
	cX = c + 32
	k = dm
y:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dn = (cY + k) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d4 + int32(uint32(k)>>29) + base.B2i32(uint32(dn) < uint32(cY))
	cZ = cY & 63
	if cZ != 0 {
		goto z
	}
	bp = k
	c2 = c + 176
A:
	if uint32(bp) < 64 {
		goto B
	}
	e = c + 8
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = c2
	dx = bp & 2147483584
	n = eb
	S = ea
	bq = d9
	c3 = ec
C:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = br
	bs = 4
	bt = *(*int32)(unsafe.Add(a, uint32(g+bs)))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = bu
	bv = 12
	bw = *(*int32)(unsafe.Add(a, uint32(g+bv)))
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = bw
	bx = 16
	by = *(*int32)(unsafe.Add(a, uint32(g+bx)))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = by
	bz = 20
	bA = *(*int32)(unsafe.Add(a, uint32(g+bz)))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g+32)))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g+36)))
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g+40)))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g+44)))
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g+48)))
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(g+52)))
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g+56)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g+60)))
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = bK
	cz = 7
	T = base.I32_rotl(br+(c3+(n&(S^bq)^bq))-680876936, cz) + n
	U = base.I32_rotl(bq+bt+(T&(n^S)^S)-389564586, bv) + T
	cA = 17
	V = base.I32_rotl(S+bu+(U&(T^n)^n)+606105819, cA) + U
	cB = 22
	W = base.I32_rotl(n+bw+(V&(T^U)^T)-1044525330, cB) + V
	X = base.I32_rotl(T+by+(W&(U^V)^U)-176418897, cz) + W
	Y = base.I32_rotl(U+bA+(X&(W^V)^V)+1200080426, bv) + X
	Z = base.I32_rotl(bB+V+(Y&(W^X)^W)-1473231341, cA) + Y
	aa = base.I32_rotl(W+bC+(Z&(X^Y)^X)-45705983, cB) + Z
	ab = base.I32_rotl(X+bD+(aa&(Y^Z)^Y)+1770035416, cz) + aa
	ac = base.I32_rotl(Y+bE+(ab&(aa^Z)^Z)-1958414417, bv) + ab
	ad = base.I32_rotl(bF+Z+(ac&(aa^ab)^aa)-42063, cA) + ac
	ae = base.I32_rotl(aa+bG+(ad&(ab^ac)^ab)-1990404162, cB) + ad
	af = base.I32_rotl(ab+bH+(ae&(ac^ad)^ac)+1804603682, cz) + ae
	bL = base.I32_rotl(ac+bI+(af&(ae^ad)^ad)-40341101, bv) + af
	ag = base.I32_rotl(bJ+ad+(bL&(ae^af)^ae)-1502002290, cA) + bL
	ah = base.I32_rotl(ae+bK+(ag&(af^bL)^af)+1236535329, cB) + ag
	cC = 5
	ai = base.I32_rotl(af+bt+((ah^ag)&bL^ag)-165796510, cC) + ah
	cD = 9
	aj = base.I32_rotl(bL+bB+((ai^ah)&ag^ah)-1069501632, cD) + ai
	cE = 14
	ak = base.I32_rotl(bG+ag+((aj^ai)&ah^ai)+643717713, cE) + aj
	al = base.I32_rotl(ah+br+((aj^ak)&ai^aj)-373897302, bz) + ak
	am = base.I32_rotl(ai+bA+((al^ak)&aj^ak)-701558691, cC) + al
	an = base.I32_rotl(aj+bF+((am^al)&ak^al)+38016083, cD) + am
	ao = base.I32_rotl(bK+ak+((an^am)&al^am)-660478335, cE) + an
	ap = base.I32_rotl(al+by+((an^ao)&am^an)-405537848, bz) + ao
	aq = base.I32_rotl(am+bE+((ap^ao)&an^ao)+568446438, cC) + ap
	ar = base.I32_rotl(an+bJ+((aq^ap)&ao^ap)-1019803690, cD) + aq
	as = base.I32_rotl(bw+ao+((ar^aq)&ap^aq)-187363961, cE) + ar
	at = base.I32_rotl(ap+bD+((ar^as)&aq^ar)+1163531501, bz) + as
	au = base.I32_rotl(aq+bI+((at^as)&ar^as)-1444681467, cC) + at
	bM = base.I32_rotl(ar+bu+((au^at)&as^at)-51403784, cD) + au
	cF = base.I32_rotl(bC+as+((bM^au)&at^au)+1735328473, cE) + bM
	dy = bM ^ cF
	bN = base.I32_rotl(at+bH+(au&dy^bM)-1926607734, bz) + cF
	bO = base.I32_rotl(au+bA+(dy^bN)-378558, bs) + bN
	cG = 11
	bP = base.I32_rotl(bM+bD+(bN^cF^bO)-2022574463, cG) + bO
	bQ = base.I32_rotl(bG+cF+(bO^bN^bP)+1839030562, bx) + bP
	cH = 23
	bR = base.I32_rotl(bN+bJ+(bO^bP^bQ)-35309556, cH) + bQ
	bS = base.I32_rotl(bO+bt+(bR^(bP^bQ))-1530992060, bs) + bR
	bT = base.I32_rotl(bP+by+(bR^bQ^bS)+1272893353, cG) + bS
	bU = base.I32_rotl(bC+bQ+(bS^bR^bT)-155497632, bx) + bT
	bV = base.I32_rotl(bR+bF+(bS^bT^bU)-1094730640, cH) + bU
	bW = base.I32_rotl(bS+bI+(bV^(bT^bU))+681279174, bs) + bV
	bX = base.I32_rotl(bT+br+(bV^bU^bW)-358537222, cG) + bW
	bY = base.I32_rotl(bw+bU+(bW^bV^bX)-722521979, bx) + bX
	bZ = base.I32_rotl(bV+bB+(bW^bX^bY)+76029189, cH) + bY
	b0 = base.I32_rotl(bW+bE+(bZ^(bX^bY))-640364487, bs) + bZ
	b1 = base.I32_rotl(bX+bH+(bZ^bY^b0)-421815835, cG) + b0
	b2 = base.I32_rotl(bK+bY+(b0^bZ^b1)+530742520, bx) + b1
	b3 = base.I32_rotl(bZ+bu+(b0^b1^b2)-995338651, cH) + b2
	i = -1
	cI = 6
	b4 = base.I32_rotl(b0+br+(b3|(b1^i)^b2)-198630844, cI) + b3
	cJ = 10
	b5 = base.I32_rotl(b1+bC+(b4|(b2^i)^b3)+1126891415, cJ) + b4
	cK = 15
	b6 = base.I32_rotl(bJ+b2+(b5|(b3^i)^b4)-1416354905, cK) + b5
	cL = 21
	b7 = base.I32_rotl(b3+bA+(b6|(b4^i)^b5)-57434055, cL) + b6
	b8 = base.I32_rotl(b4+bH+(b7|(b5^i)^b6)+1700485571, cI) + b7
	b9 = base.I32_rotl(b5+bw+(b8|(b6^i)^b7)-1894986606, cJ) + b8
	ca = base.I32_rotl(bF+b6+(b9|(b7^i)^b8)-1051523, cK) + b9
	cb = base.I32_rotl(b7+bt+(ca|(b8^i)^b9)-2054922799, cL) + ca
	cc = base.I32_rotl(b8+bD+(cb|(b9^i)^ca)+1873313359, cI) + cb
	cd = base.I32_rotl(b9+bK+(cc|(ca^i)^cb)-30611744, cJ) + cc
	ce = base.I32_rotl(bB+ca+(cd|(cb^i)^cc)-1560198380, cK) + cd
	cf = base.I32_rotl(cb+bI+(ce|(cc^i)^cd)+1309151649, cL) + ce
	cg = base.I32_rotl(cc+by+(cf|(cd^i)^ce)-145523070, cI) + cf
	cM = base.I32_rotl(cd+bG+(cg|(ce^i)^cf)-1120210379, cJ) + cg
	c4 = base.I32_rotl(bu+ce+(cM|(cf^i)^cg)+718787259, cK) + cM
	dz = n + c4 + base.I32_rotl(cf+bE+(c4|(cg^i)^cM)-343485551, cL)
	dA = c4 + S
	dB = cM + bq
	dC = cg + c3
	dD = -64
	dE = g - dD
	dF = dx + dD
	if dF != 0 {
		g = dE
		dx = dF
		n = dz
		S = dA
		bq = dB
		c3 = dC
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dB
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dA
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dC
	dG = dE
	c5 = bp & 63
D:
	if c5 == 0 {
		goto d
	}
	base.MemoryCopy(m, cX, dG, c5)
d:
	dH = Fn9235(m, aw, c+176, 1024)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if 0 < dH {
		k = dH
		goto y
	}
	goto o
z:
	do = cZ + cX
	ax = 64 - cZ
	if uint32(k) < uint32(ax) {
		goto E
	}
	if ax != 0 {
		goto F
	}
G:
	d = c + 8
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = cX
	dp = 64
	l = d7
	o = d6
	ay = d5
	c0 = d8
H:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = az
	aA = 4
	aB = *(*int32)(unsafe.Add(a, uint32(f+aA)))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = aC
	aD = 12
	aE = *(*int32)(unsafe.Add(a, uint32(f+aD)))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = aE
	aF = 16
	aG = *(*int32)(unsafe.Add(a, uint32(f+aF)))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aG
	aH = 20
	aI = *(*int32)(unsafe.Add(a, uint32(f+aH)))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f+32)))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f+36)))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f+40)))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(f+44)))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(f+48)))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f+52)))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f+56)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(f+60)))
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = aS
	cl = 7
	p = base.I32_rotl(az+(c0+(l&(o^ay)^ay))-680876936, cl) + l
	q = base.I32_rotl(ay+aB+(p&(l^o)^o)-389564586, aD) + p
	cm = 17
	r = base.I32_rotl(o+aC+(q&(p^l)^l)+606105819, cm) + q
	cn = 22
	s = base.I32_rotl(l+aE+(r&(p^q)^p)-1044525330, cn) + r
	t = base.I32_rotl(p+aG+(s&(q^r)^q)-176418897, cl) + s
	u = base.I32_rotl(q+aI+(t&(s^r)^r)+1200080426, aD) + t
	v = base.I32_rotl(aJ+r+(u&(s^t)^s)-1473231341, cm) + u
	w = base.I32_rotl(s+aK+(v&(t^u)^t)-45705983, cn) + v
	x = base.I32_rotl(t+aL+(w&(u^v)^u)+1770035416, cl) + w
	y = base.I32_rotl(u+aM+(x&(w^v)^v)-1958414417, aD) + x
	z = base.I32_rotl(aN+v+(y&(w^x)^w)-42063, cm) + y
	A = base.I32_rotl(w+aO+(z&(x^y)^x)-1990404162, cn) + z
	B = base.I32_rotl(x+aP+(A&(y^z)^y)+1804603682, cl) + A
	aT = base.I32_rotl(y+aQ+(B&(A^z)^z)-40341101, aD) + B
	C = base.I32_rotl(aR+z+(aT&(A^B)^A)-1502002290, cm) + aT
	D = base.I32_rotl(A+aS+(C&(B^aT)^B)+1236535329, cn) + C
	co = 5
	E = base.I32_rotl(B+aB+((D^C)&aT^C)-165796510, co) + D
	cp = 9
	F = base.I32_rotl(aT+aJ+((E^D)&C^D)-1069501632, cp) + E
	cq = 14
	G = base.I32_rotl(aO+C+((F^E)&D^E)+643717713, cq) + F
	H = base.I32_rotl(D+az+((F^G)&E^F)-373897302, aH) + G
	I = base.I32_rotl(E+aI+((H^G)&F^G)-701558691, co) + H
	J = base.I32_rotl(F+aN+((I^H)&G^H)+38016083, cp) + I
	K = base.I32_rotl(aS+G+((J^I)&H^I)-660478335, cq) + J
	L = base.I32_rotl(H+aG+((J^K)&I^J)-405537848, aH) + K
	N = base.I32_rotl(I+aM+((L^K)&J^K)+568446438, co) + L
	O = base.I32_rotl(J+aR+((N^L)&K^L)-1019803690, cp) + N
	P = base.I32_rotl(aE+K+((O^N)&L^N)-187363961, cq) + O
	Q = base.I32_rotl(L+aL+((O^P)&N^O)+1163531501, aH) + P
	R = base.I32_rotl(N+aQ+((Q^P)&O^P)-1444681467, co) + Q
	aU = base.I32_rotl(O+aC+((R^Q)&P^Q)-51403784, cp) + R
	cr = base.I32_rotl(aK+P+((aU^R)&Q^R)+1735328473, cq) + aU
	dq = aU ^ cr
	aV = base.I32_rotl(Q+aP+(R&dq^aU)-1926607734, aH) + cr
	aW = base.I32_rotl(R+aI+(dq^aV)-378558, aA) + aV
	cs = 11
	aX = base.I32_rotl(aU+aL+(aV^cr^aW)-2022574463, cs) + aW
	aY = base.I32_rotl(aO+cr+(aW^aV^aX)+1839030562, aF) + aX
	ct = 23
	aZ = base.I32_rotl(aV+aR+(aW^aX^aY)-35309556, ct) + aY
	a0 = base.I32_rotl(aW+aB+(aZ^(aX^aY))-1530992060, aA) + aZ
	a1 = base.I32_rotl(aX+aG+(aZ^aY^a0)+1272893353, cs) + a0
	a2 = base.I32_rotl(aK+aY+(a0^aZ^a1)-155497632, aF) + a1
	a3 = base.I32_rotl(aZ+aN+(a0^a1^a2)-1094730640, ct) + a2
	a4 = base.I32_rotl(a0+aQ+(a3^(a1^a2))+681279174, aA) + a3
	a5 = base.I32_rotl(a1+az+(a3^a2^a4)-358537222, cs) + a4
	a6 = base.I32_rotl(aE+a2+(a4^a3^a5)-722521979, aF) + a5
	a7 = base.I32_rotl(a3+aJ+(a4^a5^a6)+76029189, ct) + a6
	a8 = base.I32_rotl(a4+aM+(a7^(a5^a6))-640364487, aA) + a7
	a9 = base.I32_rotl(a5+aP+(a7^a6^a8)-421815835, cs) + a8
	ba = base.I32_rotl(aS+a6+(a8^a7^a9)+530742520, aF) + a9
	bb = base.I32_rotl(a7+aC+(a8^a9^ba)-995338651, ct) + ba
	h = -1
	cu = 6
	bc = base.I32_rotl(a8+az+(bb|(a9^h)^ba)-198630844, cu) + bb
	cv = 10
	bd = base.I32_rotl(a9+aK+(bc|(ba^h)^bb)+1126891415, cv) + bc
	cw = 15
	be = base.I32_rotl(aR+ba+(bd|(bb^h)^bc)-1416354905, cw) + bd
	cx = 21
	bf = base.I32_rotl(bb+aI+(be|(bc^h)^bd)-57434055, cx) + be
	bg = base.I32_rotl(bc+aP+(bf|(bd^h)^be)+1700485571, cu) + bf
	bh = base.I32_rotl(bd+aE+(bg|(be^h)^bf)-1894986606, cv) + bg
	bi = base.I32_rotl(aN+be+(bh|(bf^h)^bg)-1051523, cw) + bh
	bj = base.I32_rotl(bf+aB+(bi|(bg^h)^bh)-2054922799, cx) + bi
	bk = base.I32_rotl(bg+aL+(bj|(bh^h)^bi)+1873313359, cu) + bj
	bl = base.I32_rotl(bh+aS+(bk|(bi^h)^bj)-30611744, cv) + bk
	bm = base.I32_rotl(aJ+bi+(bl|(bj^h)^bk)-1560198380, cw) + bl
	bn = base.I32_rotl(bj+aQ+(bm|(bk^h)^bl)+1309151649, cx) + bm
	bo = base.I32_rotl(bk+aG+(bn|(bl^h)^bm)-145523070, cu) + bn
	cy = base.I32_rotl(bl+aO+(bo|(bm^h)^bn)-1120210379, cv) + bo
	c1 = base.I32_rotl(aC+bm+(cy|(bn^h)^bo)+718787259, cw) + cy
	dr = l + c1 + base.I32_rotl(bn+aM+(c1|(bo^h)^cy)-343485551, cx)
	ds = c1 + o
	dt = cy + ay
	du = bo + c0
	dv = -64
	dw = dp + dv
	if dw != 0 {
		f = f - dv
		dp = dw
		l = dr
		o = ds
		ay = dt
		c0 = du
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dt
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ds
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dr
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = du
	bp = k - ax
	c2 = c + 176 + ax
	goto A
E:
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, do, c+176, k)
	goto d
F:
	base.MemoryCopy(m, do, c+176, ax)
	goto G
B:
	dG = c2
	c5 = bp
	goto D
p:
	dM = cN
	dN = dI
	dO = dK
	goto s
q:
	base.MemoryFill(m, ch+dK, int32(0), cN)
	goto r
t:
	base.MemoryFill(m, ch+dO, int32(0), dP)
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
w:
	av = Fn9461(m)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(av))) = 94489280513
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+32)) = uint8(eI)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	eP = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = eQ
	goto c
}
func Fn7874(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, ap, c, E, aq, w, ar, as, F, G, at, j, x, au, av, H int32
	var I, aw, f, ax, y, ay, J, K, az, aA, aB, n, aC, z, A, L int32
	var aD, B, C, D, o, d, p, N, O, P, Q, R, S, e, T, U int32
	var aE, g, V, W, k, q, X, Y, Z, aa, aF, aG, b, r, s, ab int32
	var t, aH, aI, aJ, aK, ac, aL, h, aM, i, ad, ae, u, v, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, aN int32
	l = 0
	ap = m.G0
	c = ap - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E&-2 != 2 {
		goto k
	}
	w = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ar == 6 {
		goto l
	}
	F = 1
	G = Fn9542(m, w, F)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if G == 0 {
		ag = w
		ah = F
		goto d
	}
	j = G
m:
	x = l0 - -64
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if au == 6 {
		goto n
	}
	H = 2
	I = Fn9542(m, x, H)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if I == 0 {
		ag = x
		ah = H
		goto d
	}
	f = I
o:
	if E == 2 {
		goto p
	}
	y = l0 + 80
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ay == 4 {
		goto q
	}
	K = 3
	az = Fn9548(m, y, c+12, K)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		ai = y
		aj = K
		ak = 0
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = aB
r:
	if n < 0 {
		goto s
	}
	A = n
t:
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(A) <= uint32(L) {
		B = A
		C = L
		goto f
	}
u:
	Fn9533(m, 3, 9235878, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
g:
	Fn9525(m, ao, am, 0, an, al)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
k:
	Fn9524(m, 2, 3)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		al = l
		am = l
		an = l
		ao = 1
		goto g
	}
a:
	return
e:
	al = ai
	am = aj
	an = ak
	ao = 9
	goto g
d:
	ai = ag
	aj = ah
	ak = 4
	goto e
l:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	j = as
	goto m
n:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	f = av
	goto o
f:
	D = j + 16
	o = D + B
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d == 0 {
		af = o
		goto h
	}
	p = C - B
	if uint32(p) < uint32(d) {
		goto b
	}
	N = f + 16
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[55]))))
	Q = base.I32_extend8_s(P)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[41]))))
	S = base.I32_extend8_s(R)
	e = Fn27941(m, o, S, p)
	a = m.M
	if P != R {
		goto v
	}
	g = 0
w:
	if uint32(e) < uint32(g) {
		goto x
	}
	V = g
y:
	if e != 0 {
		goto z
	}
	W = g
A:
	if g != 0 {
		goto B
	}
	k = e
C:
	if d == 1 {
		v = k
		goto i
	}
	if k == 0 {
		goto b
	}
	q = C + D - d
	if uint32(q) < uint32(k) {
		goto b
	}
	X = f + 17
	Y = X + d - 2
	Z = d - 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(N+Z))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[41]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[55]))))
	b = k
	r = e
	s = g
D:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+Z))))
	if base.B2i32(ab != aF)&base.B2i32(ab != aG) != 0 {
		goto j
	}
	if uint32(Y) <= uint32(X) {
		v = b
		goto i
	}
	t = 17
E:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(t+f))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[41]))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t+b-16))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[41]))))
	if aI != aK {
		goto j
	}
	ac = t + 1
	if uint32(f+ac) < uint32(Y) {
		t = ac
		goto E
	}
	v = b
i:
	if v != 0 {
		af = v
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = 0
	C = ax
	goto f
q:
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	n = J
	goto r
s:
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	z = aC + n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if z < 0 {
		goto u
	}
	A = z
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = af - D
	goto c
v:
	if e != 0 {
		goto F
	}
	T = p
G:
	if d == 1 {
		goto H
	}
	U = p
I:
	aE = Fn27941(m, o, Q, U)
	a = m.M
	g = aE
	goto w
F:
	T = e - o
	goto G
H:
	U = T
	goto I
x:
	V = e
	goto y
z:
	W = V
	goto A
B:
	k = W
	goto C
j:
	if b == r {
		goto J
	}
	h = r
K:
	if b == s {
		goto L
	}
	i = s
M:
	if uint32(h) < uint32(i) {
		goto N
	}
	ad = i
O:
	if h != 0 {
		goto P
	}
	ae = i
Q:
	if i != 0 {
		goto R
	}
	u = h
S:
	if u == 0 {
		goto b
	}
	if uint32(u) <= uint32(q) {
		b = u
		r = h
		s = i
		goto D
	}
	goto b
J:
	aL = Fn27941(m, r+1, S, q-b)
	a = m.M
	h = aL
	goto K
L:
	aM = Fn27941(m, s+1, Q, q-b)
	a = m.M
	i = aM
	goto M
N:
	ad = h
	goto O
P:
	ae = ad
	goto Q
R:
	u = ae
	goto S
}
func Fn7923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, ac, b, u, v, ad, o, ae, af, w, x, ag, p, q, ah, y int32
	var z, ai, aj, A, B, C, D, E, F, G, ak, al, r, am, H, I int32
	var l, J, K, g, L, n, an, h, N, ao, i, ap, O, aq, ar, P int32
	var as, at, Q, au, R, S, T, U, s, V, av, W, aw, t, X, ax int32
	var ay, Y, e, f, d, az, aA, aB, Z, aC, aD, aE, aF, aG, c, aa int32
	var aH, j, aI, ab, aJ int32
	k = 0
	ac = m.G0
	b = ac - 1296
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-3) <= 4294967293 {
		goto i
	}
	o = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae == 6 {
		goto j
	}
	w = 1
	x = Fn9542(m, o, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if x != 0 {
		p = x
		goto d
	}
	A = o
	B = w
	C = 4
k:
	D = 9
	E = A
	F = C
	G = B
l:
	Fn9525(m, D, G, 0, F, E)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	m.G0 = b + 1296
	return
e:
	I = 0
	base.MemoryFill(m, b+272, I, int32(1024))
	l = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if l == I {
		goto f
	}
	J = l & 3
	K = p + 16
	if 4 <= uint32(l) {
		goto m
	}
	U = K
n:
	s = U
	V = J
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	W = b + 272 + av<<2
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + t
	X = V - t
	if X != 0 {
		s = s + t
		V = X
		goto o
	}
f:
	if uint32(H) <= 2 {
		goto p
	}
q:
	Y = 0
	e = b + 272
	f = Y
	d = Y
r:
	az = *(*int32)(unsafe.Add(a, uint32(b)+268))
	switch az {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	default:
		c = d
	}
b:
	aa = f + 1
	if aa != 256 {
		e = e + 4
		f = aa
		d = c
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if 1 < uint32(aH-3) {
		goto c
	}
	j = Fn9485(m, c&-8+24)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	ab = j + 16
	if c != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+c))) = uint8(aJ)
	goto c
g:
	if uint32(r) < 5 {
		H = r
		goto e
	}
	Fn9533(m, 2, 9236827, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
z:
	al = *(*int32)(unsafe.Add(a, uint32(b)+268))
	r = al
	goto g
i:
	v = 1
	Fn9524(m, v, 2)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		D = v
		E = k
		F = k
		G = k
		goto l
	}
a:
	return
d:
	if u == 1 {
		H = 0
		goto e
	}
	q = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ah == 4 {
		goto A
	}
	z = 2
	ai = Fn9548(m, q, b+268, z)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto z
	}
	A = q
	B = z
	C = 0
	goto k
j:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	p = af
	goto d
A:
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = y
	r = y
	goto g
m:
	g = K
	L = l & -4
B:
	n = b + 272
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = 2
	N = n + an<<(uint(h)%32)
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + i
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g+i))))
	O = n + ap<<(uint(h)%32)
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + i
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g+h))))
	P = n + ar<<(uint(h)%32)
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = as + i
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	Q = n + at<<(uint(h)%32)
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + i
	R = 4
	S = g + R
	T = L - R
	if T != 0 {
		g = S
		L = T
		goto B
	}
	if J == 0 {
		goto f
	}
	U = S
	goto n
p:
	ax = Fn11253(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	goto q
h:
	c = d + 1
	goto b
w:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if aG != 0 {
		c = d
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(f)
	goto h
v:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF == 0 {
		c = d
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(f)
	goto h
u:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if aD != 0 {
		c = d
		goto b
	}
	Fn9580(m, l1, f, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = d
	goto b
t:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z == 0 {
		c = d
		goto b
	}
	Fn9580(m, l1, f, Z)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = d
	goto b
s:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn9580(m, l1, f, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = d
	goto b
x:
	base.MemoryCopy(m, ab, b, c)
	goto y
}
func Fn7933(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, Z, b, p, C, aa, q, ab, ac, D, E, ad, g, r, ae, af int32
	var F, ag, ah, s, G, H, I, ai, J, t, aj, d, o, ak, K, al int32
	var am, an, L, N, ao, ap, O, k, u, aq, ar, as, l, v, at, au int32
	var P, Q, h, c, i, R, av, w, S, x, aw, T, f, ax, ay, n int32
	var j, U, V, az, W, X, Y, y, z, A, B, aA int32
	e = 0
	Z = m.G0
	b = Z - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-4) <= 4294967292 {
		goto o
	}
	q = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 6 {
		goto p
	}
	D = 1
	E = Fn9542(m, q, D)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if E != 0 {
		g = E
		goto h
	}
	y = 9
	z = q
	A = D
	B = 4
i:
	Fn9525(m, y, A, 0, B, z)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = b + 272
	return
j:
	y = W
	z = X
	A = Y
	B = 0
	goto i
o:
	C = 1
	Fn9524(m, C, 3)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		W = C
		X = e
		Y = e
		goto j
	}
a:
	return
h:
	if p == 1 {
		goto k
	}
	r = l0 - -64
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ae == 4 {
		goto q
	}
	F = 2
	ag = Fn9548(m, r, b+12, F)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto l
	}
	W = 9
	X = r
	Y = F
	goto j
p:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	g = ac
	goto h
c:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch ak {
	case 0:
		goto r
	case 1, 2:
		goto s
	default:
	}
	Fn9533(m, 2, 8781100, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
k:
	d = e
	o = 0
	goto c
l:
	if p != 3 {
		goto k
	}
	s = l0 + 80
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if G != 6 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if J != 0 {
		t = J
		goto m
	}
	d = e
	o = 0
	goto c
q:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	goto l
m:
	aj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	d = t + 16
	o = aj
	goto c
t:
	if G == 1 {
		d = e
		o = 0
		goto c
	}
	H = 3
	I = Fn9542(m, s, H)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if I != 0 {
		t = I
		goto m
	}
	y = 9
	z = s
	A = H
	B = 5
	goto i
n:
	if d != 0 {
		goto u
	}
	O = N
v:
	k = g + 16
	u = O + k
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	switch aq - 39 {
	case 0:
		goto w
	default:
		l = k
	case 6:
		goto x
	}
f:
	v = u - 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if at == 45 {
		goto y
	}
	h = u
z:
	if uint32(l) < uint32(h) {
		goto A
	}
	V = e
B:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	goto b
s:
	am = Fn11253(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L == 0 {
		goto b
	}
	N = L
	goto n
r:
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if K != 0 {
		N = K
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
u:
	Fn7831(m, d, o, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = ap
	goto v
d:
	l = g + 17
	goto f
x:
	if d == 0 {
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	if as != 0 {
		l = k
		goto f
	}
	goto d
w:
	if d == 0 {
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	if ar == 0 {
		goto d
	}
	l = k
	goto f
y:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	if au != 0 {
		goto C
	}
	P = v
D:
	if d != 0 {
		goto E
	}
	Q = v
F:
	h = Q
	goto z
C:
	P = u
	goto D
E:
	Q = P
	goto F
A:
	c = l
	i = e
G:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R != 0 {
		goto H
	}
I:
	if uint32(h) <= uint32(c) {
		goto J
	}
	w = 0
K:
	S = w + c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if uint32(x|32-97) < 26 {
		goto g
	}
	if d != 0 {
		goto L
	}
M:
	switch x - 39 {
	case 0, 6:
		goto g
	default:
		f = S
	}
N:
	if uint32(f) <= uint32(c) {
		n = f
		j = i
		goto e
	}
	switch R - 1 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	n = f
	j = i + 1
e:
	U = n + 1
	if uint32(U) < uint32(h) {
		c = U
		i = j
		goto G
	}
	V = j
	goto B
H:
	av = *(*int32)(unsafe.Add(a, _consts[56]))
	if av != 0 {
		goto b
	}
	goto I
J:
	n = c
	j = i
	goto e
Q:
	f = h
	goto N
g:
	T = w + 1
	if h-c != T {
		w = T
		goto K
	}
	goto Q
L:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+x))))
	if aw != 0 {
		goto g
	}
	goto M
P:
	Fn9585(m, l1, c-k, c, f-c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = f
	j = i
	goto e
O:
	Fn9593(m, l1, c, f-c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	n = f
	j = i
	goto e
}
func Fn8387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, E, b, F, G, H, q, k, i, r, s, I, t, J, u, v int32
	var K, l, L, N, w, x, O, P, Q, f, R, S, T, n, U, V int32
	var W, X, Y, Z, aa, y, ab, ac, ad, c, ae, af, o, ag, ah, z int32
	var ai, aj, A, j, ak, h, al, am, an, ao, ap, e, B, aq, ar, as int32
	var g, C, at, D, au, p, av, aw, ax, ay, az int32
	_, _, _, _, _ = S, U, W, Y, aa
	d = 0
	E = m.G0
	b = E - 4160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 4148
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 4140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 4156
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 4144
	G = Fn9560(m, F, 8719120, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if q != 8 {
		l = d
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = k - 16
	r = k - 12
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t != 0 {
		goto h
	}
i:
	u = k - 8
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		l = i
		goto d
	}
	Fn12826(m, v)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	l = i
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if L == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if w != 0 {
		goto k
	}
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	f = Fn1154(m, Q, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
n:
	if l3 != 0 {
		goto o
	}
	D = 0
	Fn8924(m, D, 2, 8997494, D)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 4160
	return
a:
	return
f:
	Fn12594(m, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	goto g
h:
	Fn12751(m, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto i
j:
	Fn9538(m, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
p:
	Fn9533(m, 2, 8762204, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
k:
	x = Fn12180(m, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if x == 0 {
		goto p
	}
	Fn12184(m, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto l
q:
	if q != 8 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
m:
	S = 25695164
	T = *(*int32)(unsafe.Add(a, _consts[62]))
	n = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = n
	U = 25695152
	V = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = n
	W = 25695168
	X = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = n
	Y = 25695172
	Z = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
	aa = 25695160
	y = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	ad = m.G0
	c = ad - 32
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, _consts[67]))
	if ae != 0 {
		goto s
	}
	z = Fn12598(m, f, 0, 8, c+28)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if z != 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A = aj
u:
	j = Fn12743(m, A, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if j == 0 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ao | 1
	e = j
c:
	m.G0 = c + 32
	B = 0
	if e == B {
		g = B
		goto e
	}
	aq = Fn12772(m, e, 0, ab, ac)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 <= aq {
		g = e
		goto e
	}
	Fn12751(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = 0
e:
	*(*int32)(unsafe.Add(a, _consts[62])) = T
	*(*int32)(unsafe.Add(a, _consts[63])) = V
	*(*int32)(unsafe.Add(a, _consts[64])) = X
	*(*int32)(unsafe.Add(a, _consts[65])) = Z
	*(*int32)(unsafe.Add(a, _consts[66])) = y
	if y == 0 {
		goto w
	}
x:
	if g != 0 {
		goto q
	}
	goto n
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	Fn12750(m, z, 8566690, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	e = d
	goto c
s:
	af = *(*int32)(unsafe.Add(a, _consts[67]))
	o = m.T0[af].(func(*base.Module, int32, int32) int32)(m, f, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	if o != 0 {
		A = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	Fn12750(m, 1524, 8566708, c+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = d
	goto c
v:
	h = 0
	Fn12202(m, h, h, h, 1, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn12594(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = h
	goto c
w:
	*(*int32)(unsafe.Add(a, _consts[68])) = 1
	goto x
o:
	C = 0
	Fn11869(m, C, 8997494, C)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
r:
	p = 0
	av = Fn9570(m, l1, l2, p, p, p)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(ay-16))) = g
		goto b
	}
	Fn12751(m, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8658(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, c, i, d, au, av, aw, B, ax, C, D, ay, E, F, j, k int32
	var az, l, aA, aB, G, aC, H, I, J, K, aD, e, n, f, aE, aF int32
	var aG, L, aH, N, O, aI, P, Q, o, p, aJ, q, aK, aL, R, aM int32
	var S, T, U, V, aN, W, aO, b, r, g, aP, aQ, aR, X, aS, Y int32
	var Z, aT, aa, ab, s, t, aU, u, aV, aW, ac, aX, ad, ae, af, ag int32
	var aY, aZ, v, h, a0, a1, a2, ah, a3, ai, aj, a4, ak, al, w, x int32
	var a5, y, a6, a7, am, a8, an, ao, ap, aq, a9, ba, z, ar, as, at int32
	var bb int32
	var bc, bd, be int64
	_, _, _, _, _, _, _, _ = av, aA, aF, aK, aQ, aV, a1, a6
	A = 0
	switch l2&3 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch l2&12 - 4 {
	case 0:
		goto g
	default:
	case 4:
		goto h
	}
	if b == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = b
	at = ba
j:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(as+at)+16)) = uint8(bb)
i:
	return
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = W
	goto f
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n == 0 {
		goto l
	}
	f = n + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aE) <= uint32(f) {
		goto m
	}
	N = n
	O = e
n:
	aI = 32
	*(*uint8)(unsafe.Add(a, uint32(N+O)+16)) = uint8(aI)
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = f
	Q = P
	o = f
o:
	p = o + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(p) < uint32(aJ) {
		S = p
		T = Q
		U = o
		goto p
	}
	q = p
q:
	aK = Fn11736(m, l1, q, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = q
	T = R
	U = aM
p:
	V = T + U
	aN = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = aN
	bd = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = bd
	W = S
	goto b
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		goto s
	}
	d = i + 1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(au) <= uint32(d) {
		goto t
	}
	C = i
	D = c
u:
	ay = 32
	*(*uint8)(unsafe.Add(a, uint32(C+D)+16)) = uint8(ay)
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = d
	F = E
	j = d
v:
	k = j + 9
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(k) < uint32(az) {
		H = k
		I = F
		J = j
		goto w
	}
	l = k
x:
	aA = Fn11736(m, l1, l, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = l
	I = G
	J = aC
w:
	K = I + J
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	*(*uint8)(unsafe.Add(a, uint32(K)+24)) = uint8(aD)
	bc = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = bc
	W = H
	goto b
r:
	l = 9
	goto x
s:
	F = c
	j = A
	goto v
t:
	av = Fn11736(m, l1, d, 0)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l1)))
		ax = *(*int32)(unsafe.Add(a, uint32(B)+12))
		C = ax
		D = B
		goto u
	}
a:
	return
k:
	q = 12
	goto q
l:
	Q = e
	o = A
	goto o
m:
	aF = Fn11736(m, l1, f, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = aH
	O = L
	goto n
c:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = z
	as = ar
	at = z
	goto j
h:
	if b == 0 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto z
	}
	h = v + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a0) <= uint32(h) {
		goto A
	}
	ai = b
	aj = v
B:
	a4 = 32
	*(*uint8)(unsafe.Add(a, uint32(aj+ai)+16)) = uint8(a4)
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = h
	al = ak
	w = h
C:
	x = w + 10
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(x) < uint32(a5) {
		an = al
		ao = x
		ap = w
		goto D
	}
	y = x
E:
	a6 = Fn11736(m, l1, y, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = am
	ao = y
	ap = a8
D:
	aq = an + ap
	a9 = int32(*(*uint16)(unsafe.Add(a, _consts[73])))
	*(*uint16)(unsafe.Add(a, uint32(aq)+24)) = uint16(a9)
	be = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = be
	z = ao
	goto c
g:
	if b == 0 {
		goto F
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		goto G
	}
	g = r + 1
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aP) <= uint32(g) {
		goto H
	}
	Y = b
	Z = r
I:
	aT = 32
	*(*uint8)(unsafe.Add(a, uint32(Z+Y)+16)) = uint8(aT)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = g
	ab = aa
	s = g
J:
	t = s + 7
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(t) < uint32(aU) {
		ad = ab
		ae = t
		af = s
		goto K
	}
	u = t
L:
	aV = Fn11736(m, l1, u, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = ac
	ae = u
	af = aX
K:
	ag = ad + af
	aY = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(ag)+19)) = aY
	aZ = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aZ
	z = ae
	goto c
F:
	u = 7
	goto L
G:
	ab = b
	s = 0
	goto J
H:
	aQ = Fn11736(m, l1, g, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = X
	Z = aS
	goto I
y:
	y = 10
	goto E
z:
	al = b
	w = 0
	goto C
A:
	a1 = Fn11736(m, l1, h, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = ah
	aj = a3
	goto B
}
func Fn8744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, c, g, w, e, d, N, O, x, P, Q, R, S, b, y, T int32
	var U, V, z, W, X, Y, j, A, Z, aa, ab, ac, ad, k, B, l int32
	var C, ae, af, ag, ah, n, D, ai, aj, E, ak, al, am, an, ao, F int32
	var ap, aq, ar, G, H, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, I, h, aH, i, aI, aJ, J, aK, aL, aM, aN, o int32
	var p, q, aO, r, aP, aQ, s, K, t, u, v, aR, aS, aT, f int32
	var aU, aV, aW, aX, aY int64
	L = m.G0
	c = L - 32
	m.G0 = c
	g = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(w)+60))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		f = g
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == 0 {
		f = g
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(O) <= 4 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if b == 0 {
		f = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+80))
	T = *(*int32)(unsafe.Add(a, uint32(y)+556))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.T0[U].(func(*base.Module, int32))(m, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+128))
	W = *(*int32)(unsafe.Add(a, uint32(z)+556))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	m.T0[X].(func(*base.Module, int32))(m, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	A = 8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	aa = *(*int32)(unsafe.Add(a, uint32(j)+852))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	aU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, j, c+A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 1 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aj
	E = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(E)+24))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.T0[al].(func(*base.Module, int32))(m, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	F = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aq != 0 {
		goto e
	}
	if l1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
i:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, d, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if I != 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[78]))
	if h == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if aH == 42 {
		goto c
	}
	aW = *(*int64)(unsafe.Add(a, uint32(h)+344))
	*(*int64)(unsafe.Add(a, uint32(h)+344)) = aW + 1
c:
	if I == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+780))
	if i == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if aI == 42 {
		goto d
	}
	aX = *(*int64)(unsafe.Add(a, uint32(i)+344))
	*(*int64)(unsafe.Add(a, uint32(i)+344)) = aX + 1
d:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aJ)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aY = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = aY + 1
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+84))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	s = aK
	K = aF
	t = aM
	u = aN
	v = aL
j:
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn8575(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = D
	f = K
b:
	m.G0 = c + 32
	return f
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)+128))
	P = *(*int32)(unsafe.Add(a, _consts[79]))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+556))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.T0[R].(func(*base.Module, int32, int32, int32, int32))(m, x, 2014, 9209277, P)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		f = g
		goto b
	}
a:
	return 0
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)+80))
	B = *(*int32)(unsafe.Add(a, uint32(k)+556))
	l = *(*int32)(unsafe.Add(a, uint32(j)+128))
	C = *(*int32)(unsafe.Add(a, uint32(l)+520))
	if C != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	m.T0[ag].(func(*base.Module, int32))(m, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = 1
	goto b
k:
	ae = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.T0[ae].(func(*base.Module, int32, int32, int32, int32))(m, k, C, l+513, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = 1
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(e)+40))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aO)
	r = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(aP)+56)) = uint8(aQ)
	s = q
	K = F
	t = r
	u = o
	v = p
	goto j
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(ar)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	au = *(*int32)(unsafe.Add(a, uint32(d)+716))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+52)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+780))
	ax = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, H+32, G, as, at, av, aw)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn8575(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = D
	f = 1
	goto b
}
func Fn8795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, P, Q, t, u, R, d, S, T, v, U, w, V, h, W, X int32
	var x, y, Y, z, Z, i, j, A, b, f, B, c, aa, ab, l, ac int32
	var g, C, ad, e, ae, af, ag, D, ah, E, ai, n, aj, ak, o, al int32
	var am, p, an, ao, q, ap, aq, r, ar, as, F, at, G, H, au, av int32
	var s, aw, ax, I, ay, J, K, L, az, aA, aB, N, aC int32
	var O int64
	k = 0
	P = m.G0
	m.G0 = P - 32
	Q = m.G0
	if Q < k {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d = m.T0[R].(func(*base.Module, int32, int32) int32)(m, u, 16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
k:
	N = 0
l:
	aC = m.G0
	m.G0 = aC + 32
	return N
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
j:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(d))) = O
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = 96
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	h = m.T0[V].(func(*base.Module, int32, int32) int32)(m, v, U*w+w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = 96
	y = X*x + x
	if y != 0 {
		goto m
	}
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = Y * 96
	if z != 0 {
		goto o
	}
p:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Z != 0 {
		goto q
	}
	L = 0
r:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	N = d
	goto l
b:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+28))
	m.T0[aA].(func(*base.Module, int32))(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto k
m:
	base.MemoryFill(m, h, int32(0), y)
	goto n
o:
	base.MemoryCopy(m, h, t, z)
	goto p
q:
	i = *(*int32)(unsafe.Add(a, _consts[80]))
	j = k
	A = k
s:
	b = h + j
	f = b + 88
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = j + t
	aa = *(*int32)(unsafe.Add(a, uint32(c+92)))
	ab = *(*int32)(unsafe.Add(a, uint32(B)+8))
	l = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, B, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if l == 0 {
		goto b
	}
	g = c + 88
	C = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if C != 0 {
		goto t
	}
u:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto v
	}
w:
	D = 4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+D))))
	*(*uint8)(unsafe.Add(a, uint32(b+D))) = uint8(ah)
	E = 8
	ai = *(*int32)(unsafe.Add(a, uint32(c+E)))
	*(*int32)(unsafe.Add(a, uint32(b+E))) = ai
	n = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if n == 0 {
		goto c
	}
	if n == i {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aj + (n - ak)
c:
	o = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if o == 0 {
		goto d
	}
	if o == i {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = al + (o - am)
d:
	p = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if p == 0 {
		goto e
	}
	if p == i {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = an + (p - ao)
e:
	q = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if q == 0 {
		goto f
	}
	if q == i {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ap + (q - aq)
f:
	r = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if r == 0 {
		goto g
	}
	if r == i {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ar + (r - as)
g:
	F = c + 36
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if at == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = c + 68
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	av = *(*int32)(unsafe.Add(a, uint32(G)+8))
	s = m.T0[av].(func(*base.Module, int32, int32) int32)(m, G, au+1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+36))) = s
	if s == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ax + 1
	if I == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	base.MemoryCopy(m, s, ay, I)
h:
	J = A + 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(J) < uint32(K) {
		j = j + 96
		A = J
		goto s
	}
	L = K
	goto r
t:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, l, ad, C)
	goto u
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ae&64 == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e + 16
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = ag
	goto w
x:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
	goto y
}
func Fn9121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, i, c, Q, b, o, aG, R, aH, aI, S, T, aJ, aK, aL, aM int32
	var p, aN, q, U, C, D, V, aO, r, f, s, aP, aQ, W, X, Y int32
	var aR, Z, aS, aT, aa, aU, ab, E, ac, aV, j, ad, ae, aW, k, F int32
	var t, u, af, ag, ah, g, v, ai, aj, ak, aX, al, am, aY, w, an int32
	var x, ao, y, aZ, ap, a0, aq, a1, ar, a2, G, as, at, H, I, au int32
	var a3, av, aw, a4, z, ax, a5, ay, l, J, K, h, a6, L, a7, a8 int32
	var N, a9, az, ba, A, O, bb, bc, bd, be, B, bf, bg, bh, d, n int32
	var aA, bi, bj, aB, bk, P, bl, bm, bn, bo, bp, bq, aC, e int32
	var br, aD, aE int64
	_, _ = bd, bp
	aF = m.G0
	i = aF - 16
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if b == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b <= aH {
		goto o
	}
	S = b << 3
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aJ&2 != 0 {
		goto p
	}
	aL = Fn9486(m, T, S)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	p = aL
q:
	if p == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	q = aN
	U = p
s:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	D = i + 8
	V = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if V == C {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = C
	f = aO
	s = V - 1
t:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aP&4 != 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = r
	X = aQ
	Y = f + 24
v:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aR == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+12)))
	if aS != 1 {
		goto g
	}
	aT = 0
	aa = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aa + 1
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	ab = 3
	E = aU + aa<<(uint(ab)%32)
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	*(*uint16)(unsafe.Add(a, uint32(E)+6)) = uint16(aT)
	ac = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aV = ac<<10&12288 | ac&ab
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(aV)
	if s != 0 {
		goto h
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l3 == 0 {
		k = -1
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 2147481 < aD {
		k = 2147483647
		goto c
	}
	ad = base.I32_wrap_i64(aD) * 1000
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae <= 0 {
		k = ad
		goto c
	}
	aW = base.I32_div_u_s(ae+999999, int32(1000000))
	k = aW + ad
c:
	F = 0
	if b == F {
		goto i
	}
	t = j
	u = 1
w:
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 <= af {
		goto x
	}
	if uint32(u) < uint32(b) {
		goto j
	}
i:
	a4 = Fn12024(m, j, b, k)
	a = m.M
	z = a4
k:
	if z < 0 {
		goto y
	}
	l = 0
	if z == l {
		e = l
		goto a
	}
	if b <= 0 {
		e = l
		goto a
	}
	if l2 <= 0 {
		e = l
		goto a
	}
	J = 1
	K = 6
	h = l
z:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = a6 + K
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if a7 == 0 {
		d = h
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	N = L - 6
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	az = Fn11325(m, a8, a9)
	a = m.M
	if az == 0 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(az)))
	A = ba
B:
	if A == 0 {
		d = h
		goto d
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if O&16384 != 0 {
		goto C
	}
	B = l1 + h<<4
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = int32(uint32(O)>>10)&12 | O&3
	d = h + 1
d:
	if J < b {
		goto D
	}
E:
	if d <= 0 {
		e = d
		goto a
	}
	n = l1
	aA = d
F:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = Fn11325(m, bi, bj)
	a = m.M
	if aB == 0 {
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aB)))
	P = bk
H:
	if P == 0 {
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if bl&32 == 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bm == 0 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = Fn9133(m, bn, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
e:
	aC = aA - 1
	if aC != 0 {
		n = n + 16
		aA = aC
		goto F
	}
	e = d
a:
	m.G0 = i + 16
	return e
n:
	o = 0
	if l3 == o {
		e = o
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	if br <= 0 {
		goto I
	}
J:
	R = Fn27707(m, l3)
	a = m.M
	if R != 0 {
		goto K
	}
L:
	e = o
	goto a
I:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG <= 0 {
		e = o
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, _consts[81])) = R
	goto L
l:
	e = -1
	goto a
o:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = Q
	U = aI
	goto s
p:
	aK = Fn27980(m, T, S)
	a = m.M
	p = aK
	goto q
b:
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto l
u:
	W = r + 1
	X = r
	Y = f + 16
	goto v
h:
	r = W
	f = Y
	s = s - 1
	goto t
g:
	if s == 0 {
		goto f
	}
	goto h
j:
	t = t + 8
	u = u + 1
	goto w
m:
	if ag == ah {
		goto i
	}
	g = Fn27977(m, b<<3)
	a = m.M
	if g != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 48
	z = -1
	goto k
x:
	ag = Fn12031(m, af)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(b) <= uint32(u) {
		goto m
	}
	if ag != ah {
		goto m
	}
	goto j
M:
	v = 0
	ai = b
N:
	aj = v + g
	aE = *(*int64)(unsafe.Add(a, uint32(j+v)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = aE
	ak = base.I32_wrap_i64(aE)
	if 0 <= ak {
		goto O
	}
P:
	al = ai - 1
	if al != 0 {
		v = v + 8
		ai = al
		goto N
	}
	am = b & 3
	aY = Fn12024(m, g, b, k)
	a = m.M
	if 4 <= uint32(b) {
		goto Q
	}
	as = F
R:
	at = as<<3 | 6
	H = g + at
	I = j + at
	au = am
S:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(a3)
	av = 8
	aw = au - 1
	if aw != 0 {
		H = H + av
		I = I + av
		au = aw
		goto S
	}
T:
	Fn27978(m, g)
	a = m.M
	z = aY
	goto k
O:
	aX = Fn12031(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj))) = aX
	goto P
Q:
	w = 0
	an = F
U:
	x = j + w
	ao = 6
	y = w + g
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(y+ao))))
	*(*uint16)(unsafe.Add(a, uint32(x+ao))) = uint16(aZ)
	ap = 14
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(y+ap))))
	*(*uint16)(unsafe.Add(a, uint32(x+ap))) = uint16(a0)
	aq = 22
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(y+aq))))
	*(*uint16)(unsafe.Add(a, uint32(x+aq))) = uint16(a1)
	ar = 30
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(y+ar))))
	*(*uint16)(unsafe.Add(a, uint32(x+ar))) = uint16(a2)
	G = an + 4
	if b&-4 != G {
		w = w + 32
		an = G
		goto U
	}
	if am == 0 {
		goto T
	}
	as = G
	goto R
y:
	ax = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(ax) <= 73 {
		goto V
	}
	ay = 1
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
	goto l
V:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[82]))))
	ay = a5
	goto W
A:
	A = 0
	goto B
C:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	bd = Fn9133(m, bb, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	d = h
	goto d
D:
	if d < l2 {
		J = J + 1
		K = K + 8
		h = d
		goto z
	}
	goto E
G:
	P = 0
	goto H
}
func Fn10165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, j, P, k, Q, R, b, c, g, S, p, T, q, U, V, r int32
	var h, W, s, X, t, Y, Z, u, v, aa, w, ab, x, e, ac, ad int32
	var y, ae, z, A, af, B, ag, ah, C, D, f, ai, E, l, aj, F int32
	var ak, G, al, am, H, an, ao, ap, I, i, aq, ar, as, at, au, n int32
	var av, J, aw, K, ax, ay, az, o, aA, L, aB, N, aC, aD, aE, d int32
	var aF int32
	_ = as
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if Q != 6 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if R != 6 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = v & aa & 512
	if v&64 != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != 1 {
		goto e
	}
	if uint32(-25-h) < uint32(g) {
		goto k
	}
	x = g + h
	e = Fn9490(m, c, 1, x, 24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = ad & -513
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = ae + 1
	if z != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y | w
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + af
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ag&64 != 0 {
		d = l1
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	C = ah - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C == 0 {
		i = b
		goto c
	}
	d = l1
a:
	return d + 28
k:
	Fn11865(m, 1, 8663063, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = Fn11668(m, l0+ar, k, j)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if av == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aw - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
f:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aA == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aB - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aE
	goto a
c:
	Fn9438(m, i)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	d = l1
	goto a
i:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + S
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if T&64 != 0 {
		goto n
	}
	q = 262
o:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U&64 != 0 {
		d = l1
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	r = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r == 0 {
		i = c
		goto c
	}
	d = l1
	goto a
n:
	q = 6
	goto o
j:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + W
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X&64 != 0 {
		goto p
	}
	t = 262
q:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Y&64 != 0 {
		d = l1
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	u = Z - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u == 0 {
		i = b
		goto c
	}
	d = l1
	goto a
p:
	t = 6
	goto q
e:
	D = g + h
	f = Fn9485(m, D&-8+24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	E = f + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto r
	}
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = aj + 1
	if F != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w | 22
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 262
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	H = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto h
	}
	Fn9438(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
h:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ao&64 != 0 {
		d = l1
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	I = ap - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		d = l1
		goto a
	}
	i = b
	goto c
b:
	return 0
l:
	A = 16
	base.MemoryCopy(m, e+g+A, b+A, z)
	goto m
r:
	base.MemoryCopy(m, E, c+16, l)
	goto s
t:
	base.MemoryCopy(m, E+l, b+16, F)
	goto u
}
func Fn10363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, L, N, h, n, u, v, w, f, d, O, x, P, Q, R, S int32
	var c, o, T, U, V, W, X, b, Y, Z, aa, ab, ac, y, ad, z int32
	var A, ae, af, B, ag, g, ah, i, ai, j, C, D, aj, ak, e, al int32
	var p, E, am, an, k, ao, ap, aq, ar, l, as, q, at, au, r, F int32
	var av, aw, ax, s, ay, G, az, H, aA, aB, aC, aD, t, aE, I, aF int32
	var J, aG, aH, aI, aJ, aK, aL int32
	_ = aq
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + N
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if n != 7 {
		goto k
	}
	f = h
l:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(O) < 2 {
		goto m
	}
	x = Fn11278(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		g = x
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = R - 1
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	g = S
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn10357(m, g, l0+ah, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if C&6 != 0 {
		goto n
	}
	switch C - 1 {
	case 0:
		goto o
	default:
		e = 0
	case 7:
		goto p
	}
d:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if al != 10 {
		k = i
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	E = p + 8
	am = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if am == 0 {
		k = E
		goto g
	}
	Fn10346(m, p, e, l1, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	l = E
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(l)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + au
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if F&65280 == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
h:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aw&6 == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ay == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	H = az - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = m.G0
	m.G0 = aL + 32
	return aK + 56
j:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aC&6 == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aE == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aF - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11795(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
f:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 1
	goto b
i:
	if o == 8 {
		goto r
	}
	if uint32(o) <= 2 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + z
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if ae != 0 {
		goto t
	}
	Fn10097(m, z, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = 25636024
u:
	Fn10354(m, c, B, l1, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
k:
	if n != 10 {
		c = h
		o = n
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = u + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if w != 7 {
		c = v
		o = w
		goto i
	}
	f = v
	goto l
m:
	g = d
	goto c
a:
	return 0
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10353(m, T, l0+U, l1, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
s:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W == 0 {
		goto v
	}
w:
	b = Fn11253(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if Z != 2 {
		g = b
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	y = ac - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		g = b
		goto c
	}
	Fn11314(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
v:
	Fn10091(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto w
t:
	B = A
	goto u
n:
	e = l0 + j
	goto d
p:
	D = l0 + j
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aj != 0 {
		e = D
		goto d
	}
	Fn10097(m, j, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = 25636024
	goto d
o:
	e = j
	goto d
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[83])))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, k, k, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = k
	goto q
}
func Fn10568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, g, J, d, p, h, K, L, N, O, P, Q, R, S, T, f int32
	var e, q, U, r, V, W, X, Y, Z, i, aa, j, ab, ac, ad, ae int32
	var af, ag, s, t, ah, ai, aj, ak, al, am, an, k, ao, u, ap, v int32
	var aq, ar, as, at, au, av, w, x, aw, y, z, ax, A, B, ay, az int32
	var aA, C, b, aB, aC, D, aD, aE, l, aF, E, aG, F, aH, aI, aJ int32
	var aK, aL, aM, G, H, aN, n, aO, aP, aQ, aR, o, c int32
	var aS, aT int64
	_, _, _ = af, au, aL
	I = m.G0
	g = I - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + J
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p != 7 {
		goto i
	}
	aT = *(*int64)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + aR
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(o))) = aT
	c = l1 + 28
b:
	m.G0 = g + 16
	return c
i:
	if p == 8 {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y == 10 {
		goto k
	}
	A = d
	B = y
l:
	switch B&255 - 2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8, 9, 13, 15:
		goto u
	case 10:
		goto v
	case 11:
		goto w
	case 12:
		goto x
	case 14:
		goto y
	case 16:
		goto z
	case 17:
		goto A
	default:
		C = 8710061
	}
B:
	b = C
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	Fn11863(m, 2, 8678870, g)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aC)+8)) = D
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+12)) = -1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if aF == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aG - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
d:
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if aJ != 0 {
		goto C
	}
	aL = 25491588
	aM = *(*int32)(unsafe.Add(a, _consts[84]))
	G = aM - 1
	*(*int32)(unsafe.Add(a, _consts[84])) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == 0 {
		goto D
	}
E:
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if aN != 1 {
		c = H
		goto b
	}
	n = H
e:
	aO = Fn10119(m, l0, n)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	c = aO
	goto b
j:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+256))
	if L == 0 {
		goto F
	}
	al = Fn10569(m, d, 0, l1, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ao == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ap - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11795(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
f:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	if as != 0 {
		goto G
	}
	if al != 0 {
		goto H
	}
	c = l1 + 28
	goto b
F:
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(N) < 1073741824 {
		f = h
		goto g
	}
	O = Fn11492(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q == 0 {
		f = O
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 != 0 {
		goto I
	}
J:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = T
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if e != 0 {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+56))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	i = Y
h:
	aS = *(*int64)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(j))) = aS
	ac = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ac == 0 {
		goto L
	}
	ai = Fn11274(m, i, 0)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		*(*int32)(unsafe.Add(a, uint32(j)+12)) = ai
		ak = *(*int32)(unsafe.Add(a, uint32(l0)))
		c = ak + 28
		goto b
	}
c:
	return 0
I:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
	goto J
K:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(q) < 2 {
		i = e
		goto h
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if U&64 == 0 {
		goto M
	}
N:
	r = Fn11278(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	i = r
	goto h
M:
	*(*int32)(unsafe.Add(a, uint32(e))) = q - 1
	goto N
L:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if ad != 0 {
		goto O
	}
	af = 25491588
	ag = *(*int32)(unsafe.Add(a, _consts[84]))
	s = ag - 1
	*(*int32)(unsafe.Add(a, _consts[84])) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto P
	}
Q:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if ah == 1 {
		n = t
		goto e
	}
	c = t
	goto b
O:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = ae
	goto b
P:
	*(*int32)(unsafe.Add(a, _consts[84])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto Q
G:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = at
	goto b
H:
	au = 25491588
	av = *(*int32)(unsafe.Add(a, _consts[84]))
	w = av - 1
	*(*int32)(unsafe.Add(a, _consts[84])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto R
	}
S:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if aw == 1 {
		n = x
		goto e
	}
	c = x
	goto b
R:
	*(*int32)(unsafe.Add(a, _consts[84])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto S
z:
	C = 8704188
	goto B
n:
	b = 8779819
	goto a
m:
	b = 8799752
	goto a
u:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	b = 8493834
	goto a
y:
	b = 8894789
	goto a
x:
	b = 8890053
	goto a
r:
	b = 8414624
	goto a
w:
	b = 8837936
	goto a
v:
	b = 8838188
	goto a
t:
	b = 8868385
	goto a
q:
	b = 8757634
	goto a
p:
	b = 8493975
	goto a
o:
	b = 8459706
	goto a
s:
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	b = aA + 16
	goto a
k:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	B = ax
	goto l
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = aK
	goto b
D:
	*(*int32)(unsafe.Add(a, _consts[84])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto E
}
func Fn10570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, g, o, k, H, I, J, b, p, h, K, L, N, O, P, Q int32
	var R, S, T, U, l, q, r, V, f, e, s, W, t, X, Y, Z int32
	var aa, ab, i, ac, j, ad, u, ae, af, ag, ah, ai, aj, v, w, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, x, y, au, z, A, av, B int32
	var C, aw, ax, ay, D, c, az, aA, aB, aC, aD, aE, aF, E, F, aG int32
	var n, aH, aI, d int32
	var aJ, aK int64
	_, _, _ = ai, as, aE
	G = m.G0
	g = G - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + o
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch H {
	case 0:
		goto h
	default:
		b = k
	case 10:
		goto i
	}
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 7 {
		goto j
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + U
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l))) = aJ
	if q&65280 != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	d = l1 + 28
b:
	m.G0 = g + 16
	return d
i:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	b = J + 8
	goto e
h:
	Fn10097(m, o, l0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		b = 25636024
		goto e
	}
c:
	return 0
d:
	aH = Fn10119(m, l0, n)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	d = aH
	goto b
m:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if z == 10 {
		goto n
	}
	B = b
	C = z
o:
	switch C&255 - 2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8, 9, 13, 15:
		goto x
	case 10:
		goto y
	case 11:
		goto z
	case 12:
		goto A
	case 14:
		goto B
	case 16:
		goto C
	case 17:
		goto D
	default:
		D = 8710061
	}
E:
	c = D
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	Fn11863(m, 2, 8678870, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aB)+12)) = -1
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	if aC != 0 {
		goto F
	}
	aE = 25491588
	aF = *(*int32)(unsafe.Add(a, _consts[84]))
	E = aF - 1
	*(*int32)(unsafe.Add(a, _consts[84])) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E == 0 {
		goto G
	}
H:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if aG != 1 {
		d = F
		goto b
	}
	n = F
	goto d
I:
	ao = Fn10569(m, b, 0, l1, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if aq != 0 {
		goto J
	}
	if ao != 0 {
		goto K
	}
	d = l1 + 28
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if e != 0 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	i = aa
g:
	aK = *(*int64)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(j))) = aK
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ae + 1
	af = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if af == 0 {
		goto M
	}
	al = Fn11274(m, i, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = al
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = an + 28
	goto b
j:
	if p != 8 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+256))
	if L != 0 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(N) < 1073741824 {
		f = h
		goto f
	}
	O = Fn11492(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q == 0 {
		f = O
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 != 0 {
		goto N
	}
O:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = T
	goto b
N:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
	goto O
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
	goto l
L:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(s) < 2 {
		i = e
		goto g
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if W&64 == 0 {
		goto P
	}
Q:
	t = Fn11278(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	i = t
	goto g
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = s - 1
	goto Q
M:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if ag != 0 {
		goto R
	}
	ai = 25491588
	aj = *(*int32)(unsafe.Add(a, _consts[84]))
	v = aj - 1
	*(*int32)(unsafe.Add(a, _consts[84])) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto S
	}
T:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if ak == 1 {
		n = w
		goto d
	}
	d = w
	goto b
R:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ah
	goto b
S:
	*(*int32)(unsafe.Add(a, _consts[84])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto T
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ar
	goto b
K:
	as = 25491588
	at = *(*int32)(unsafe.Add(a, _consts[84]))
	x = at - 1
	*(*int32)(unsafe.Add(a, _consts[84])) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto U
	}
V:
	au = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if au == 1 {
		n = y
		goto d
	}
	d = y
	goto b
U:
	*(*int32)(unsafe.Add(a, _consts[84])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto V
C:
	D = 8704188
	goto E
q:
	c = 8779819
	goto a
p:
	c = 8799752
	goto a
x:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	c = 8493834
	goto a
B:
	c = 8894789
	goto a
A:
	c = 8890053
	goto a
u:
	c = 8414624
	goto a
z:
	c = 8837936
	goto a
y:
	c = 8838188
	goto a
w:
	c = 8868385
	goto a
t:
	c = 8757634
	goto a
s:
	c = 8493975
	goto a
r:
	c = 8459706
	goto a
v:
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	c = ay + 16
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	C = av
	goto o
F:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aD
	goto b
G:
	*(*int32)(unsafe.Add(a, _consts[84])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto H
}
func Fn10665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, an, ao, r, H, I, ap, J, d, aq, ar, as, f, at, g, au int32
	var av, j, aw, c, K, ax, ay, k, l, az, aA, s, aB, L, t, u int32
	var v, N, O, P, w, Q, x, aC, y, z, R, aD, S, A, T, n int32
	var o, aE, U, aF, aG, V, B, W, C, h, aH, aI, aJ, X, Y, aK int32
	var e, Z, aa, ab, aL, D, ac, aM, p, aN, ad, aO, aP, aQ, aR, aS int32
	var aT, b, aU, aV, ae, af, ag, aW, E, ah, aX, q, aY, ai, aZ, a0 int32
	var i, aj, a1, a2, F, G, a3, ak, a4, a5, al, a6 int32
	var a7, a8, a9 int64
	am = m.G0
	m.G0 = am - 32
	an = m.G0
	if an < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ao
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if H != 8 {
		goto o
	}
	J = r
p:
	d = *(*int32)(unsafe.Add(a, uint32(J)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = ar + as
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if aq != at {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= g {
		X = g
		goto f
	}
	if 0 < g {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(aw)))
	if g != -1 {
		goto r
	}
	y = j
s:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	S = *(*int32)(unsafe.Add(a, uint32(z+(R|aD)<<2)))
	if S == -1 {
		goto t
	}
	A = S + z
	T = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if T == c {
		C = A
		goto g
	}
	n = A
	o = T
u:
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aE != R {
		goto d
	}
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U != aF {
		goto d
	}
	aG = Fn27942(m, o+16, c+16, U)
	a = m.M
	if aG == 0 {
		C = n
		goto g
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if V == -1 {
		goto v
	}
	B = V + z
	W = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if W != c {
		n = B
		o = W
		goto u
	}
	C = B
g:
	h = C
h:
	if h == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aI - h - 2
	e = h
e:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Z&65280 == 0 {
		p = e
		goto i
	}
	if Z&255 == 10 {
		goto w
	}
	D = e
x:
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aM + 1
	p = D
i:
	a7 = *(*int64)(unsafe.Add(a, uint32(p)))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + aN
	aO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(ad))) = a7
	al = l1
y:
	a6 = m.G0
	m.G0 = a6 + 32
	return al + 28
n:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = a5
	goto y
b:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	b = m.T0[aT].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, aQ, 3, f, l0+aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != l0+aV {
		goto z
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a0 != 10 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if aj == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj - 1
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if ak&65280 == 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a4 + 1
	goto a
f:
	Y = X + d
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if aK == 0 {
		goto b
	}
	e = Y
	goto e
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 1
	goto a
o:
	if H != 10 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if ap != 8 {
		goto k
	}
	J = I + 8
	goto p
q:
	if g&2 == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	X = av
	goto f
r:
	K = -2 - g
	ax = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(ax*24) <= uint32(K) {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = ay + K
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l == c {
		e = k
		goto e
	}
	if l == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if az != aA {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != aB {
		goto c
	}
	L = 16
	t = 0
	if s == t {
		x = t
		goto l
	}
	u = l + L
	v = c + L
	N = s
B:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if O == P {
		goto C
	}
	x = O - P
l:
	if x == 0 {
		e = k
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = -1
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	y = aC
	goto s
C:
	w = 1
	Q = N - w
	if Q != 0 {
		u = u + w
		v = v + w
		N = Q
		goto B
	}
	x = t
	goto l
t:
	h = 0
	goto h
v:
	h = 0
	goto h
w:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = aa + 8
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	if aL == 0 {
		p = ab
		goto i
	}
	D = ab
	goto x
j:
	return 0
z:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae&65280 == 0 {
		q = b
		goto m
	}
	if ae&255 == 10 {
		goto D
	}
	E = b
E:
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX + 1
	q = E
m:
	a8 = *(*int64)(unsafe.Add(a, uint32(q)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = l0 + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(ai))) = a8
	goto a
D:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = af + 8
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aW == 0 {
		q = ag
		goto m
	}
	E = ag
	goto E
A:
	a9 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	Fn9481(m, i)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto j
	}
	goto a
	goto a
}
func Fn10771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, d, Y, f, Z, v, aa, ab, j, ac, w, ad, x, ae, af, ag int32
	var ah, g, k, y, z, A, B, C, D, ai, aj, ak, l, al, E, am int32
	var F, an, ao, ap, G, aq, ar, n, as, H, at, I, au, av, aw, J int32
	var h, K, ax, ay, az, b, aA, aB, aC, aD, aE, aF, o, aG, L, aH int32
	var N, aI, aJ, aK, aL, p, aM, aN, O, aO, aP, q, aQ, P, aR, Q int32
	var aS, aT, aU, r, aV, R, s, i, aW, S, aX, aY, T, U, V, t int32
	var aZ, u, a0, a1, c, W, a2, e int32
	X = m.G0
	d = X - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Z != 6 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + ah
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k == 8 {
		J = g
		goto c
	}
	if k == 10 {
		goto l
	}
	C = k
	D = g
m:
	if C != 0 {
		G = D
		goto d
	}
	Fn10091(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if aj == 0 {
		G = 25636024
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if al == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ap
b:
	m.G0 = d + 16
	return e
k:
	v = 0
	Fn11869(m, v, 8757181, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ac == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ad - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ag
	goto b
a:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	b = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, d+12, ax, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if b == 0 {
		goto n
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aL != 2 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p&1 != 0 {
		goto o
	}
	O = p
p:
	if O != 0 {
		goto g
	}
	Fn10109(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
g:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aQ == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aR - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11795(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
h:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aU&16 != 0 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aV + 1
	R = r
	s = 2097928
r:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = i + aW + 3
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aX != 1 {
		goto s
	}
	V = S
t:
	t = V << 4
	aZ = *(*int32)(unsafe.Add(a, _consts[86]))
	u = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(aZ-u) < uint32(t) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = u + t
	c = u
	W = s
v:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a2
	e = l1 + 28
	goto b
l:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = 8
	A = y + z
	B = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if B == z {
		J = A
		goto c
	}
	C = B
	D = A
	goto m
d:
	Fn10761(m, G, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if as == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	I = at - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
i:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aw
	goto b
n:
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	if aB == 0 {
		goto w
	}
x:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aG == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aH - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
j:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aK
	goto b
w:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn10083(m, aC, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto x
o:
	aM = *(*int32)(unsafe.Add(a, _consts[88]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+p)))
	O = aN
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	R = K
	s = 0
	goto r
s:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(T) < uint32(i) {
		goto y
	}
	U = i
z:
	V = aY + S - U
	goto t
y:
	U = T
	goto z
u:
	a0 = Fn10053(m, t)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c = a0
	W = s | 262144
	goto v
}
func Fn10812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, R, b, S, T, U, u, c, v, w, V, l, x, y, i, W int32
	var e, n, X, o, Y, z, Z, A, aa, ab, ac, j, ad, B, ae, af int32
	var ag, ah, ai, g, aj, C, ak, al, am, an, ao, D, p, ap, aq, E int32
	var F, ar, as, at, au, av, aw, ax, ay, q, az, G, aA, H, aB, aC int32
	var aD, aE, aF, I, r, aG, J, K, k, aH, L, N, O, P, s, aI int32
	var t, aJ, aK, d, Q, aL, f int32
	h = 0
	R = m.G0
	b = R - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = Fn9626(m, l0+S, h, h, h, b+12, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	Fn11871(m, 8579132, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if az == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aA - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11795(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aD
b:
	m.G0 = b + 32
	return f
e:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aL
	f = l1 + 28
	goto b
f:
	s = P << 4
	aI = *(*int32)(unsafe.Add(a, _consts[86]))
	t = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(aI-t) < uint32(s) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = t + s
	d = t
	Q = e
	goto e
g:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(k) {
		goto m
	}
	N = k
n:
	O = k
	P = aH + K - N
	goto f
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	J = r + aG + 3
	if I&255 == 1 {
		O = r
		P = J
		goto f
	}
	K = J
	k = r
	goto g
o:
	Fn10109(m, c)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		I = aF
		goto h
	}
a:
	return 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v&4194304 != 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	e = 35652360
	n = i
i:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if Y == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Z - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if ac != 0 {
		goto r
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if D != 2 {
		I = D
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p&1 != 0 {
		goto s
	}
	E = p
t:
	if E == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = F + ar + 3
	k = F
	goto g
p:
	w = c - 48
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l != 0 {
		goto u
	}
	x = 37748736
v:
	if l != 0 {
		goto w
	}
	y = u
x:
	e = v&8388608 | x
	n = y
	goto i
u:
	x = 37749512
	goto v
w:
	y = l
	goto x
q:
	e = 33554432
	n = u
	goto i
r:
	if e&4194304 != 0 {
		goto y
	}
	if e&2097152 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	C = aj - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C == 0 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if am&-1008 != 0 {
		goto c
	}
	Fn11207(m, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ao
	goto b
y:
	j = c - 48
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	B = ad - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B == 0 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c-44)))
	if ag&-1008 != 0 {
		goto c
	}
	Fn11207(m, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ai
	goto b
A:
	Fn11591(m, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = af
	goto b
z:
	Fn11591(m, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = al
	goto b
s:
	ap = *(*int32)(unsafe.Add(a, _consts[88]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+p)))
	E = aq
	goto t
m:
	N = L
	goto n
l:
	aJ = Fn10053(m, s)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = aJ
	Q = e | 262144
	goto e
}
func Fn10837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, ao, e, ap, k, aq, ar, as, G, at, H, au, I, J, o, av int32
	var aw, K, r, g, s, t, ax, ay, az, L, aA, N, aB, O, P, p int32
	var aC, aD, Q, u, h, R, S, aE, T, U, aF, v, w, V, x, aG int32
	var W, X, aH, l, Y, y, aI, i, aJ, j, aK, Z, aa, aL, aM, aN int32
	var aO, d, aP, aQ, aR, aS, aT, aU, q, aV, aW, ab, aX, aY, ac, aZ int32
	var a0, a1, z, a2, a3, a4, a5, a6, a7, A, a8, a9, ad, ae, ba, c int32
	var B, C, af, D, bb, bc, ag, bd, be, bf, ah, bg, ai, aj, bh, ak int32
	var al, am, E, bi, f, n, bj, an, bk, b int32
	F = 0
	ao = m.G0
	e = ao - 16
	m.G0 = e
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ap == 2 {
		goto k
	}
	an = 0
	Fn11869(m, an, 8504676, an)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	b = F
b:
	m.G0 = e + 16
	return b
k:
	k = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aq&4 != 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H+(au|k)<<2)))
	if I == -1 {
		r = k
		goto c
	}
	J = I
m:
	o = J + H
	av = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if av != k {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aw != 0 {
		goto e
	}
	g = o
f:
	s = 0
	t = 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ax&4 != 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+(aB|t)<<2)))
	if O == -1 {
		u = s
		goto d
	}
	P = O
o:
	p = P + N
	aC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aC != t {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aD != 0 {
		goto g
	}
	h = p
h:
	if h != 0 {
		goto p
	}
	R = s
q:
	if R == 0 {
		goto r
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if T == 10 {
		goto s
	}
	v = T
	w = g
t:
	V = v & 255
	if V == 6 {
		goto i
	}
	if V == 8 {
		goto i
	}
	x = 0
	Fn11869(m, x, 8490342, x)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b = x
	goto b
c:
	g = r
	goto f
l:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(k) < uint32(ar) {
		goto u
	}
v:
	g = 0
	goto f
u:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = as + 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if at != 0 {
		r = G
		goto c
	}
	goto v
w:
	r = k
	goto c
e:
	K = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if K != -1 {
		J = K
		goto m
	}
	goto w
d:
	h = u
	goto h
n:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(t) < uint32(ay) {
		goto x
	}
y:
	h = 0
	goto h
x:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = az + 16
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if aA != 0 {
		u = L
		goto d
	}
	goto y
z:
	u = s
	goto d
g:
	Q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if Q != -1 {
		P = Q
		goto o
	}
	goto z
p:
	R = g
	goto q
r:
	S = 0
	Fn11869(m, S, 9205883, S)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		b = F
		goto b
	}
a:
	return 0
s:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	v = aF
	w = U + 8
	goto t
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if W == 10 {
		goto A
	}
	l = h
	Y = W
B:
	if Y&255 != 6 {
		goto C
	}
	if v&255 == 6 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+60))
	z = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, e+12, aZ, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if z == 0 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if a8&16 != 0 {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = a9 + 1
	ad = 35652360
	ae = e + 12
G:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	c = z
	B = ba
	C = ad
H:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if af == 2 {
		goto I
	}
	ah = af
J:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ai = l1 + bg + 3
	if ah&255 == 1 {
		am = ai
		goto K
	}
	aj = ai
L:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ak) < uint32(l1) {
		goto M
	}
	al = l1
N:
	am = bh + aj - al
K:
	E = am << 4
	bi = *(*int32)(unsafe.Add(a, _consts[86]))
	f = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(bi-f) < uint32(E) {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = f + E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	b = f
	goto b
A:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	l = X + 8
	Y = aH
	goto B
C:
	y = 0
	Fn11869(m, y, 8879247, y)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b = y
	goto b
D:
	i = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	j = Fn10048(m, aJ, i, 512)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if j == 0 {
		b = i
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+260))
	if aa != 0 {
		goto P
	}
	aN = Fn11576(m, j, Z, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = aN
Q:
	if d == 0 {
		goto R
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aS&16 != 0 {
		c = d
		B = j
		C = 33554432
		goto H
	}
	Fn10084(m, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aU&4 == 0 {
		b = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aV&64 != 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = aW - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto j
	}
	Fn9438(m, q)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
j:
	Fn11569(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b = i
	goto b
P:
	aL = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, j, Z)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = aL
	goto Q
R:
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	if aP != 0 {
		b = i
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn10083(m, j, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b = i
	goto b
E:
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a3 == 0 {
		goto S
	}
T:
	b = 0
	goto b
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn10083(m, a5, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto T
F:
	ad = 33554432
	ae = A + 16
	goto G
I:
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if D&1 != 0 {
		goto U
	}
	ag = D
V:
	if ag != 0 {
		goto W
	}
	Fn10109(m, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ah = bf
	goto J
U:
	bb = *(*int32)(unsafe.Add(a, _consts[88]))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+D)))
	ag = bc
	goto V
W:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aj = l1 + bd + 3
	goto L
M:
	al = ak
	goto N
O:
	n = Fn10053(m, E)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = C | 262144
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	b = n
	goto b
}
func Fn12166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ag, f, o, G, e, H, g, ah, ai, aj, ak, al, am, h, i, j int32
	var I, an, k, ao, J, ap, aq, ar, as, p, q, r, s, at, au, K int32
	var av, L, N, O, t, u, P, aw, Q, ax, ay, v, w, x, y, R int32
	var az, S, l, T, z, aA, U, A, aB, n, V, B, aC, c, aD, W int32
	var aE, aF, aG, aH, C, X, aI, Y, aJ, Z, aa, ab, D, ac, aK, aL int32
	var ad, ae, d, af, aM, aN, aO, aP, E, F, b int32
	ag = m.G0
	f = ag - 16
	m.G0 = f
	if l7 != 0 {
		goto l
	}
m:
	o = 115
	if l0 == 0 {
		b = o
		goto a
	}
	if l2 == 0 {
		b = o
		goto a
	}
	if l1 != 0 {
		goto n
	}
	G = 44
o:
	e = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	if e == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	switch l3 - 1 {
	case 0, 1, 2:
		goto q
	case 3, 4:
		goto r
	default:
		b = o
	}
a:
	m.G0 = f + 16
	return b
l:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 0
	goto m
n:
	G = 48
	goto o
p:
	b = 522
	goto a
d:
	V = 2
	B = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aC = *(*int32)(unsafe.Add(a, _consts[89]))
	c = m.T0[aC].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if c != 0 {
		goto s
	}
	ae = 0
t:
	d = ae
u:
	if d == 0 {
		b = V
		goto a
	}
	af = Fn12222(m, n, l2, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if af < 0 {
		goto v
	}
	if af == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	aP = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aP
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if E == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = d
y:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	F = 0
	if l7 == F {
		b = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = d
	b = F
	goto a
r:
	U = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if U != 0 {
		n = U
		goto d
	}
	A = Fn12219(m, 0, H)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = A
	if A != 0 {
		n = A
		goto d
	}
	b = 2
	goto a
q:
	g = 0
	if l2 == g {
		h = g
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch ah - 97 {
	case 0:
		goto z
	default:
		h = g
	case 6:
		goto A
	case 11:
		goto B
	case 16:
		goto C
	}
c:
	i = h
e:
	if i == 0 {
		goto g
	}
	j = 117
	if l3 != 1 {
		b = j
		goto a
	}
	if l6 == 0 {
		b = j
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	an = *(*int32)(unsafe.Add(a, uint32(i)+40))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if I != k {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+1)))
	if ao != 0 {
		goto h
	}
	J = k - 34
	if 28 < uint32(J) {
		goto h
	}
	if int32(1)<<(uint(J)%32)&268435489 != 0 {
		goto g
	}
h:
	if I != 38 {
		b = j
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+1)))
	if ap != 35 {
		b = j
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+2)))
	if aq == 120 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 3878960
	u = 10
	P = base.I32_div_u_s(k&255, u)
	aw = base.I32_rem_u_s(P, u)
	Q = 48
	ax = aw | Q
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ax)
	ay = k - P*u | Q
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(ay)
	v = l6 + 2
	w = f + 8
	if v == w {
		goto E
	}
	if v == 0 {
		goto F
	}
	if w == 0 {
		goto G
	}
	x = v
	y = w
H:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if R != az {
		goto I
	}
	S = 1
	if R != 0 {
		x = x + S
		y = y + S
		goto H
	}
	l = 1
f:
	if l == 0 {
		b = j
		goto a
	}
g:
	T = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if T != 0 {
		n = T
		goto d
	}
	z = Fn12219(m, 0, H)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = z
	if z != 0 {
		n = z
		goto d
	}
	b = 2
	goto a
C:
	am = Fn12625(m, l2, 8453920)
	a = m.M
	if am == 0 {
		h = g
		goto c
	}
	h = 25496288
	goto c
z:
	ak = Fn12625(m, l2, 8627710)
	a = m.M
	if ak != 0 {
		goto J
	}
	al = Fn12625(m, l2, 8523172)
	a = m.M
	if al == 0 {
		h = g
		goto c
	}
	i = 25496208
	goto e
A:
	aj = Fn12625(m, l2, 8478903)
	a = m.M
	if aj == 0 {
		h = g
		goto c
	}
	i = 25496048
	goto e
B:
	ai = Fn12625(m, l2, 8473150)
	a = m.M
	if ai == 0 {
		h = g
		goto c
	}
	i = 25495968
	goto e
J:
	i = 25496128
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 3878960
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k&15)+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>4))+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(as)
	p = l6 + 3
	q = f + 12
	if p != q {
		goto K
	}
L:
	O = 0
M:
	t = O
j:
	if t == 0 {
		goto g
	}
	b = j
	goto a
K:
	if p == 0 {
		goto N
	}
	if q == 0 {
		goto O
	}
	r = p
	s = q
P:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[91]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[91]))))
	L = au - av
	if L != 0 {
		O = L
		goto M
	}
	N = 1
	if K != 0 {
		r = r + N
		s = s + N
		goto P
	}
	goto L
N:
	t = -1
	goto j
O:
	t = 1
	goto j
E:
	l = 1
	goto f
F:
	l = 0
	goto f
G:
	l = 0
	goto f
I:
	l = 0
	goto f
b:
	return 0
s:
	base.MemoryFill(m, c, int32(0), int32(80))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	if B != 0 {
		goto Q
	}
R:
	aE = Fn12622(m, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	C = aE
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	if C == 0 {
		goto i
	}
	if l4 != 0 {
		goto T
	}
U:
	if l5 != 0 {
		goto V
	}
W:
	if l6 == 0 {
		goto X
	}
	if l6 == 0 {
		goto Y
	}
	Z = Fn27955(m, l6)
	a = m.M
	aa = 0
	if aa < Z {
		goto Z
	}
	ab = aa
aa:
	D = ab
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D
	ac = Fn12621(m, l6, D)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	if ac != 0 {
		goto k
	}
i:
	Fn12165(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	d = 0
	goto u
ac:
	aG = Fn12158(m, W, l2, -1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	C = aG
	goto S
Q:
	W = *(*int32)(unsafe.Add(a, uint32(B)+80))
	if W != 0 {
		goto ac
	}
	goto R
k:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ad
	ae = c
	goto t
X:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto k
T:
	X = Fn12622(m, l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = X
	if X == 0 {
		goto i
	}
	goto U
V:
	Y = Fn12622(m, l5)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Y
	if Y == 0 {
		goto i
	}
	goto W
Y:
	D = 0
	goto ab
Z:
	ab = Z
	goto aa
v:
	Fn12165(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	b = V
	goto a
w:
	Fn12165(m, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	b = 107
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	goto y
}
func Fn12865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, Q, c, R, S, b, T, U, f, V, W, s, X, Y, Z, t int32
	var aa, ab, h, ac, i, ad, ae, af, u, v, ag, ah, j, ai, aj, w int32
	var x, ak, al, y, am, z, A, an, ao, ap, aq, d, B, C, ar, k int32
	var g, D, E, as, F, l, at, G, H, I, au, n, av, o, p, J int32
	var K, q, L, aw, ax, ay, N, r, az, O, P, aA, aB, aC, aD int32
	e = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	if l3 == e {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = 1
	if l2 == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Z != 4 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ac != 1 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	if u == 0 {
		goto j
	}
	v = Fn12774(m, u, 8876, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	Fn12866(m, l3, v)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	j = Fn12870(m, l3, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if j == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if w != 0 {
		goto m
	}
	A = j
n:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	an = Fn12872(m, l3, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto o
	}
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	Fn12873(m, l3, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	if aB != -1 {
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if aC&1 != 0 {
		goto d
	}
	Fn12867(m, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = aj
b:
	m.G0 = c + 16
	return
f:
	R = *(*int32)(unsafe.Add(a, _consts[92]))
	S = *(*int32)(unsafe.Add(a, _consts[93]))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	T = Fn12213(m, b, R, S, b, b, 19, 1, 2, b, l1, b, b, b, 9302977, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		goto b
	}
	f = 0
	Fn12202(m, f, f, f, 19, f)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto b
	}
a:
	return
g:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if W == 35 {
		goto b
	}
	s = 0
	Fn12869(m, l3, s, 1, 9320278, l1, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if Y == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 37
	goto r
h:
	t = 0
	Fn12869(m, l3, t, 1, 9304105, l1, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if ab == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 37
	goto t
i:
	i = 0
	Fn12864(m, l3, 23, i, i, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if ae&1 == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto b
u:
	Fn12867(m, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto v
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+108)) = l2
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = 0
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto b
w:
	d = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < C {
		goto x
	}
y:
	I = base.B2i32(x == 0)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = B | 1
	Fn12874(m, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if av <= 0 {
		O = n
		P = I
		goto z
	}
	o = n
	p = I
e:
	J = 0
	K = J
	q = J
	L = o
A:
	aw = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+q)))
	Fn12873(m, l3, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = K + 1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if N < az {
		K = N
		q = q + 4
		L = r
		goto A
	}
	O = r
	P = p
z:
	Fn12875(m, l3, O)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = 0
	if P != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = B
	goto c
m:
	x = Fn12871(m, l3, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if x != 0 {
		goto D
	}
E:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	if z == 0 {
		goto w
	}
	A = z
	goto n
D:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	y = 0
	Fn12864(m, l3, 24, al, y, y)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto E
o:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto p
x:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = e
F:
	g = *(*int32)(unsafe.Add(a, uint32(ar+k<<2)))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = g
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E <= D {
		o = d
		p = e
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+28))
	F = E
	l = as
G:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if at == 0 {
		goto H
	}
	H = k + 1
	if H != C {
		k = H
		goto F
	}
	goto y
H:
	G = F - 1
	if G != 0 {
		F = G
		l = l + 4
		goto G
	}
	o = d
	p = e
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto C
}
func Fn13170(m *base.Module, l0 int32) float64 {
	a := m.M
	var i, N, O, q, P, r, s, av, t, aw, Q, ax, ay, az float64
	var b, u, R, S, T, e, v, U, w, V, W, X, Y, x, y, c int32
	var Z, f, z, A, aa, g, j, k, ab, ac, ad, ae, af, ag, l, n int32
	var ah, B, C, ai, D, aj, E, d, ak, o, aA, h, F, G, al, am int32
	var p, H, I, J, an, ao, ap, aq, ar, K, as, L, at, aB, au int32
	i = float64(0)
	if l0 == 0 {
		goto f
	}
	b = l0
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	R = u - 9
	if 23 < uint32(R) {
		goto a
	}
	if int32(1)<<(uint(R)%32)&8388627 == 0 {
		goto a
	}
	b = b + 1
	goto g
f:
	return float64(0)
h:
	S = base.B2i32(u == 45)
	T = b + S
	e = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if e != 46 {
		goto i
	}
j:
	v = e - 48
	if uint32(v&255) <= 9 {
		goto k
	}
	y = e
	c = T
	q = i
l:
	if y&255 == 46 {
		goto m
	}
	E = y
	d = c
	t = q
n:
	if (E|32)&255 != 101 {
		goto o
	}
	o = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch aA - 43 {
	case 0:
		goto p
	default:
		h = d + 1
		F = o
	case 2:
		goto q
	}
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((G-48)&255) <= 9 {
		goto r
	}
	an = h
	ao = G
	ap = o
s:
	aq = ao
	ar = an
	K = ap
	as = F
t:
	L = ar + 1
	at = aq
u:
	switch at & 255 {
	case 0:
		goto v
	default:
	case 9, 10, 13, 32:
		goto w
	}
	aw = *(*float64)(unsafe.Add(a, _consts[94]))
	return aw
a:
	goto h
c:
	az = *(*float64)(unsafe.Add(a, _consts[94]))
	return az
x:
	ay = *(*float64)(unsafe.Add(a, _consts[94]))
	return ay
i:
	if uint32((e-58)&255) < 246 {
		goto x
	}
	goto j
k:
	U = e
	w = S
	N = i
y:
	V = 255
	W = 48
	O = base.F64_add(base.F64_mul(N, float64(10)), base.F64_convert_i32_u(U&V-W))
	X = 1
	Y = w + X
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+w+X))))
	if uint32((x-W)&V) < 10 {
		U = x
		w = Y
		N = O
		goto y
	}
	y = x
	c = b + Y
	q = O
	goto l
m:
	Z = c + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 48 <= uint32(f) {
		goto z
	}
	if 10 <= uint32(v&255) {
		goto c
	}
	g = 0
	j = f
	k = Z
d:
	if 9 < uint32((j-48)&255) {
		B = g
		C = k
		s = i
		goto e
	}
	ab = g
	ac = j
	ad = k
	P = i
A:
	ae = 255
	af = 48
	r = base.F64_add(base.F64_mul(P, float64(10)), base.F64_convert_i32_u(ac&ae-af))
	ag = 1
	l = ab + ag
	n = ad + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if 9 < uint32((ah-af)&ae) {
		B = l
		C = n
		s = r
		goto e
	}
	if uint32(l) < uint32(g+20) {
		ab = l
		ac = ah
		ad = n
		P = r
		goto A
	}
	B = l
	C = n
	s = r
e:
	ai = C - 1
B:
	D = ai + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if uint32((aj-48)&255) < 10 {
		ai = D
		goto B
	}
	av = Fn27848(m, float64(10), base.F64_convert_i32_u(B))
	a = m.M
	E = aj
	d = D
	t = base.F64_add(q, base.F64_div(s, av))
	goto n
C:
	z = 0
D:
	A = z + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z+c+2))))
	if aa == 48 {
		z = A
		goto D
	}
	g = A
	j = aa
	k = A + c + 1
	goto d
z:
	if base.B2i32(10 <= uint32(v&255))&base.B2i32(58 <= uint32(f)) != 0 {
		goto c
	}
	if f == 48 {
		goto C
	}
	g = 0
	j = f
	k = Z
	goto d
o:
	ak = 0
	aq = E
	ar = d
	K = ak
	as = ak
	goto t
p:
	h = d + 2
	F = o
	goto b
q:
	h = d + 2
	F = 1
	goto b
r:
	al = h
	am = G
	p = o
E:
	if p < 1000000 {
		goto F
	}
	H = p
G:
	I = al + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if uint32((J-48)&255) < 10 {
		al = I
		am = J
		p = H
		goto E
	}
	an = I
	ao = J
	ap = H
	goto s
F:
	H = p*10 + am&255 - 48
	goto G
v:
	if u == 45 {
		goto H
	}
	Q = t
I:
	if as != 0 {
		goto J
	}
	au = K
K:
	ax = Fn27848(m, float64(10), base.F64_convert_i32_s(au))
	a = m.M
	return base.F64_mul(Q, ax)
w:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	L = L + 1
	at = aB
	goto u
H:
	Q = base.F64_neg(t)
	goto I
J:
	au = 0 - K
	goto K
}
func Fn13829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, ae, b, af, ag, ah, C, ai, aj, ak, D, al, am, an, E, ao int32
	var ap, aq, F, ar, s, G, as, at, au, H, av, j, k, aw, ax, I int32
	var J, ay, az, aA, aB, aC, aD, aE, aF, aG, K, L, N, aH, t, u int32
	var O, e, f, o, aI, v, aJ, P, p, Q, R, S, aK, q, T, aL int32
	var U, l, w, aM, aN, aO, V, x, r, aP, y, W, aQ, X, g, aR int32
	var aS, aT, d, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, h, i, Y int32
	var a4, Z, aa, ab, a5, a6, a7, a8, a9, ba, ac, bb, bc, z, bd, be int32
	var bf, bg, ad, bh, bi, bj, A, bk, bl, bm, B, bn, c int32
	n = 0
	ae = m.G0
	b = ae - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+116))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	C = Fn13972(m, l0, b+20, b+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if C != 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = Fn13828(m, l0, 1, am, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = Fn13828(m, l0, 0, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if E|F != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ah&8 != 0 {
		goto k
	}
	if s < 772 {
		c = 2
		goto b
	}
h:
	if l2 != 128 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if as != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if at == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if au != 0 {
		goto d
	}
	H = Fn13781(m, l0, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if uint32(H) < 2 {
		c = H
		goto b
	}
d:
	j = b + 28
	k = b + 24
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+18)))
	switch ax&3 - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	if I == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+2156))
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
e:
	aB = Fn15882(m, l1, 10, 2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto f
	}
	aD = Fn15871(m, l1, 2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto f
	}
	aF = Fn15871(m, l1, 2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto f
	}
	K = 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if L == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = K
	N = 1
q:
	if N == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aH != 0 {
		goto r
	}
	aa = K
	ab = 1
s:
	a5 = Fn15872(m, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto t
	}
u:
	Fn14959(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if aa != 0 {
		goto v
	}
	Fn14960(m, 8975409, 365, 8521819)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	z = 0
	Fn13931(m, l0, 80, 786691, z, z)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	c = z
b:
	m.G0 = b + 32
	return c
a:
	return 0
j:
	Fn14959(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn14960(m, 8975409, 308, 8521819)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = 0
	Fn13931(m, l0, 80, C, D, D)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = n
	goto b
k:
	G = 2
	if s == 256 {
		c = G
		goto b
	}
	if s <= 65276 {
		goto h
	}
	c = G
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(j))) = 23321594
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(j))) = 23321592
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(j))) = 23321592
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	goto e
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(J)+400))
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(J)+396))
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	goto e
w:
	Fn14959(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn14960(m, 8975409, 353, 8521819)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	B = 0
	Fn13931(m, l0, 80, 786691, B, B)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c = B
	goto b
f:
	Fn14959(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn14960(m, 8975409, 335, 8521819)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	A = 0
	Fn13931(m, l0, 80, 786691, A, A)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c = A
	goto b
p:
	N = 0
	goto q
r:
	t = 0
	u = t
	O = t
	e = t
	f = n
x:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(aI+u))))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = b + 8
	Q = b + 12
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+980))
	if S == o {
		l = o
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(R)+976))
	q = aK
	T = S
y:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(q+16))))
	if v != aL {
		goto z
	}
	l = q
i:
	if p != 0 {
		goto A
	}
B:
	if l == 0 {
		goto C
	}
	w = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+116))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+40))
	V = l + aO&8
	x = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if x < w {
		d = w
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if r < 0 {
		d = w
		goto c
	}
	if r != 0 {
		goto D
	}
	y = 1
E:
	if x != 0 {
		goto F
	}
	g = y
G:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+116))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+40)))
	if aT&8 != 0 {
		d = g
		goto c
	}
	if p == 0 {
		d = g
		goto c
	}
	if P != 772 {
		d = g
		goto c
	}
	if g == 0 {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = base.B2i32(uint32(r-772) < 4294966525)
	d = 1
c:
	if Q != 0 {
		goto H
	}
I:
	if d == 0 {
		h = e
		i = f
		goto g
	}
	if E == 0 {
		goto J
	}
K:
	if F == 0 {
		goto L
	}
M:
	aY = Fn13628(m, l0, v, 131076)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		h = e
		i = f
		goto g
	}
	a0 = Fn15882(m, l1, base.I64_extend_i32_u(v), 2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = e + base.B2i32(a2 == 772)&base.B2i32(a3 != 0)
	i = f + 1
g:
	Y = O + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(Y) < uint32(a4) {
		u = u + 2
		O = Y
		e = h
		f = i
		goto x
	}
	Z = 0
	aa = base.B2i32(i == Z)
	ab = base.B2i32(h == Z)
	goto s
z:
	U = T - 1
	if U != 0 {
		q = q + 40
		T = U
		goto y
	}
	l = o
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto B
C:
	d = 0
	goto c
D:
	aP = Fn13973(m, l0, aJ, r)
	a = m.M
	y = base.B2i32(aP <= 0)
	goto E
F:
	W = 0
	aQ = Fn13973(m, l0, P, x)
	a = m.M
	if W <= aQ {
		goto N
	}
	X = W
O:
	g = X
	goto G
N:
	X = y
	goto O
H:
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	goto I
J:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+16)))
	if uint32(aV) < 256 {
		h = e
		i = f
		goto g
	}
	goto K
L:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+17)))
	if aX<<8 == 256 {
		h = e
		i = f
		goto g
	}
	goto M
P:
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ab&base.B2i32(be == 772) == 0 {
		c = 1
		goto b
	}
	Fn14959(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn14960(m, 8975409, 370, 8521819)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ad = 0
	Fn13931(m, l0, 80, 295, 8669908, ad)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c = ad
	goto b
t:
	a7 = Fn15872(m, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto P
	}
	goto u
v:
	Fn14960(m, 8975409, 362, 8521819)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ac = 0
	Fn13931(m, l0, 80, 295, 8669908, ac)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c = ac
	goto b
}
func Fn13856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, ad, ae, v, w, af, f, c, ag, ah, x, g, b, y, z, A int32
	var ai, aj, B, ak, h, al, C, i, D, e, E, j, k, l, F, G int32
	var H, n, I, o, am, an, d, ao, ap, aq, J, ar, K, as, at, L int32
	var au, N, O, P, av, p, q, r, Q, R, S, s, T, t, U, aw int32
	var ax, ay, az, V, aA, W, aB, X, aC, u, aD, aE, Y, aF, aG, Z int32
	var aH, aI, aa, aJ, aK, aL, ab, aM int32
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	if ac == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) < 2 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	x = 2
	g = f - x
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + x
	if g == 0 {
		goto b
	}
	if g != ah<<8|ag {
		goto b
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	y = 3
	z = f - y
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	A = c + y
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	if b == z {
		goto h
	}
b:
	Fn14959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1973, 8642587)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = 0
	Fn13931(m, l0, 50, 110, B, B)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return 0
g:
	Fn14959(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1961, 8642587)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = 110
	w = 0
	Fn13931(m, l0, v, v, w, w)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		return 0
	}
a:
	return 0
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2212))
	if 0 <= h {
		goto i
	}
	Fn14959(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1979, 8642587)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ab = 0
	Fn13931(m, l0, 80, 786691, ab, ab)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	return 0
i:
	if h == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2208))
	C = h
	i = al
j:
	D = C - 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(D) < uint32(e) {
		goto c
	}
	E = i + 1
	if e != b {
		goto d
	}
	j = 0
	if b == j {
		o = j
		goto e
	}
	k = A
	l = E
	F = b
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if G == H {
		goto l
	}
	o = G - H
e:
	if o != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	Fn15841(m, am, 8975409, 1998)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = Fn15838(m, b, 8975409, 1999)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+908)) = d
	if d == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(K) < uint32(b) {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K - b
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + N
	*(*int32)(unsafe.Add(a, uint32(l0)+912)) = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	P = *(*int32)(unsafe.Add(a, uint32(O)+760))
	if P != 0 {
		goto q
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2236)) = W
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if aB == W {
		goto r
	}
s:
	return 1
c:
	Fn14959(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1994, 8642587)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aa = 0
	Fn13931(m, l0, 50, 110, aa, aa)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	return 0
d:
	Z = D - e
	if Z != 0 {
		C = Z
		i = e + E
		goto j
	}
	goto c
l:
	n = 1
	I = F - n
	if I != 0 {
		k = k + n
		l = l + n
		F = I
		goto k
	}
	o = j
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+912)) = 0
	Fn14959(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2002, 8642587)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = 0
	Fn13931(m, l0, 80, 786691, J, J)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	return 0
n:
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2006, 8642587)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = 0
	Fn13931(m, l0, 50, 110, L, L)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return 0
o:
	base.MemoryCopy(m, d, N, b)
	goto p
q:
	av = *(*int32)(unsafe.Add(a, uint32(O)+764))
	if b == av {
		goto t
	}
u:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2236)) = U
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if aw != U {
		return 1
	}
v:
	Fn14959(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2024, 8642587)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	V = 0
	Fn13931(m, l0, 80, 786691, V, V)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return 0
w:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if ax == 0 {
		goto v
	}
	return 1
t:
	p = 0
	if b == p {
		t = p
		goto f
	}
	q = P
	r = d
	Q = b
x:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if R == S {
		goto y
	}
	t = R - S
f:
	if t == 0 {
		goto w
	}
	goto u
y:
	s = 1
	T = Q - s
	if T != 0 {
		q = q + s
		r = r + s
		Q = T
		goto x
	}
	t = p
	goto f
r:
	X = Fn15855(m, d, b, 8975409, 2027)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(u)+760)) = X
	if X != 0 {
		aG = *(*int32)(unsafe.Add(a, uint32(l0)+912))
		*(*int32)(unsafe.Add(a, uint32(u)+764)) = aG
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u)+764)) = 0
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2030, 8642587)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = 0
	Fn13931(m, l0, 80, 786691, Y, Y)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return 0
}
func Fn13992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, p, X, i, q, r, f, g, Y, Z, aa, s, ab, t, j, ac int32
	var ad, ae, af, ag, u, v, ah, ai, aj, ak, al, am, w, x, b, h int32
	var c, y, z, A, B, an, C, D, ao, ap, aq, E, F, ar, k, as int32
	var at, au, av, G, H, I, aw, J, K, l, L, N, O, ax, n, ay int32
	var e, P, az, Q, aA, aB, R, S, o, T, aC, d, U, aD, aE, V int32
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	if p == 65536 {
		goto i
	}
	if p != 131071 {
		goto j
	}
	i = 23326528
k:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if q == 0 {
		goto f
	}
	if l1 == 256 {
		goto l
	}
	r = l1
m:
	f = q
	g = i
n:
	if l1 != f {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ab != 0 {
		goto p
	}
	t = 4
q:
	j = *(*int32)(unsafe.Add(a, uint32(g+t)))
	if j == 0 {
		goto b
	}
	ac = m.T0[j].(func(*base.Module) int32)(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	ae = Fn13971(m, l0, ac)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	if ae != 0 {
		goto b
	}
	if l1 != 772 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ag == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	if v == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)+336))
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)+336))
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+1976))
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+1980))
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	am = *(*int32)(unsafe.Add(a, uint32(al)+52))
	if am != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if w == 0 {
		goto b
	}
	x = 0
	b = x
	h = x
	c = w
r:
	if int32(1)<<(uint(b)%32)&116 != 0 {
		goto s
	}
	y = 0
t:
	if y != 0 {
		d = c
		goto c
	}
	if b < 0 {
		d = c
		goto c
	}
	if c <= b {
		d = c
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if z != 0 {
		goto u
	}
	A = 4160
v:
	B = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	if B == 0 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if z != 0 {
		goto x
	}
	D = 4164
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	ap = Fn27941(m, B, 2, ao)
	a = m.M
	if ap == 0 {
		E = C
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)+20))
	k = aq
z:
	as = *(*int32)(unsafe.Add(a, uint32(k+h+4)))
	if as == 0 {
		d = c
		goto c
	}
	if b != 3 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+64))
	au = Fn13645(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if H != 0 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(I)+972))
	J = I + 964
	K = aw
B:
	l = 0
	L = *(*int32)(unsafe.Add(a, uint32(J)))
	if L == l {
		o = l
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+960))
	if O == 0 {
		o = l
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)+968))
	n = 0
C:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(K+n<<1))))
	e = ax + 36
	P = O
D:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(e-28))))
	if ay != az {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if aA == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if aB != 408 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if R == 0 {
		goto d
	}
	if R != au {
		goto d
	}
	o = 1
h:
	T = o
F:
	if T != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	d = aC
c:
	U = b + 1
	if uint32(U) < uint32(d) {
		b = U
		h = h + 20
		c = d
		goto r
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if V != 0 {
		f = V
		g = g + 12
		goto n
	}
f:
	return 0
i:
	i = 23326464
	goto k
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	return base.B2i32(l1 == X)
l:
	r = 65280
	goto m
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+116))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+40)))
	if aa&8 == 0 {
		goto G
	}
	if f == 256 {
		goto H
	}
	s = f
I:
	if r <= s {
		goto f
	}
	goto b
G:
	if l1 < f {
		goto b
	}
	goto f
H:
	s = 65280
	goto I
p:
	t = 8
	goto q
e:
	return 0
a:
	if l2 != 0 {
		goto J
	}
K:
	return 1
s:
	y = base.B2i32(uint32(b) <= 6)
	goto t
g:
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(F+h)))
	if ar == 0 {
		d = c
		goto c
	}
	k = F
	goto z
u:
	A = 4168
	goto v
w:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	E = an
	goto g
x:
	D = 4172
	goto y
A:
	J = G + 40
	K = H
	goto B
L:
	T = 0
	goto F
d:
	S = n + 1
	if S != L {
		n = S
		goto C
	}
	goto L
E:
	Q = P - 1
	if Q != 0 {
		e = e + 60
		P = Q
		goto D
	}
	goto d
J:
	aD = m.T0[j].(func(*base.Module) int32)(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aD
	goto K
}
func Fn14350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, n, ak, b, e, G, al, am, H, I, u, J, d, v, K, h int32
	var L, f, o, an, N, ao, O, p, P, Q, w, ap, aq, ar, x, R int32
	var S, as, at, au, av, aw, T, c, y, U, q, z, ax, V, A, W int32
	var B, ay, X, Y, Z, C, aa, az, ab, ac, ad, D, ae, aA, af, ag int32
	var i, j, k, l, ah, r, s, E, aB, ai, F, aj, t int32
	g = 0
	if l1 < g {
		t = g
		goto c
	}
	if l2 == 0 {
		goto i
	}
	b = l2
	e = g
j:
	if l1 == 0 {
		goto k
	}
	I = l0 + l1 - 1
	if l3 != 0 {
		goto l
	}
	u = l0
m:
	if l4 == 0 {
		goto n
	}
	d = g
	v = g
o:
	if l3 != 0 {
		goto p
	}
	K = 1
q:
	if l3 != 0 {
		goto r
	}
	h = -1
s:
	if l3 != 0 {
		goto t
	}
	L = I
u:
	f = l1
	o = u
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if d != an {
		goto w
	}
	N = 1
	if N < f {
		f = f - N
		o = K + o
		goto v
	}
	if d == 255 {
		O = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
d:
	t = b
c:
	return t
i:
	n = Fn15839(m, 20, 8987060, 246)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if n == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	b = n
	e = n
	goto j
a:
	return 0
x:
	return 0
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != 0 {
		goto y
	}
z:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	goto d
y:
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15844(m, G, al<<2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto z
l:
	u = I
	goto m
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	d = J << 24 >> 31 & 255
	v = int32(uint32(J) >> 7)
	goto o
p:
	K = -1
	goto q
r:
	h = 1
	goto s
t:
	L = l0
	goto u
e:
	P = 1
	Q = int32(uint32(p-P) >> 2)
	w = Q + P
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q < ap {
		goto g
	}
	aq = Fn14342(m, b, w)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto g
	}
	x = 0
	if e == x {
		t = x
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if R&2 != 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if R&8 != 0 {
		goto A
	}
	Fn15841(m, S, 8987060, 209)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
h:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if av&1 == 0 {
		t = x
		goto c
	}
	Fn15841(m, e, 8987060, 231)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	return 0
f:
	p = O + 1
	goto e
w:
	if d != 255 {
		p = f
		goto e
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if ao < 0 {
		p = f
		goto e
	}
	O = f
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	c = p
	y = T
	U = w
	q = L
	z = v
B:
	if c <= 0 {
		goto C
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	V = d ^ ax
	A = (V + z) & 255
	W = base.B2i32(uint32(A) < uint32(V))
	B = q + h
	if c == 1 {
		goto D
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	X = d ^ ay
	Y = (X + W) & 255
	Z = base.B2i32(uint32(Y) < uint32(X))
	C = B + h
	aa = Y<<8 | A
	if c < 3 {
		goto E
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ab = d ^ az
	ac = (ab + Z) & 255
	ad = base.B2i32(uint32(ac) < uint32(ab))
	D = C + h
	ae = ac<<16 | aa
	if c == 3 {
		goto F
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	af = d ^ aA
	ag = af + ad
	i = c - 4
	j = ag<<24 | ae
	k = D + h
	l = base.B2i32(uint32(ag&255) < uint32(af))
b:
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	ah = U - 1
	if ah != 0 {
		c = i
		y = y + 4
		U = ah
		q = k
		z = l
		goto B
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < r {
		goto G
	}
	aj = r
H:
	if aj != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto d
A:
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn15848(m, S, as<<2, 8987060, 205)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
C:
	i = c
	j = 0
	k = q
	l = z
	goto b
D:
	i = c - 1
	j = A
	k = B
	l = W
	goto b
E:
	i = c - 2
	j = aa
	k = C
	l = Z
	goto b
F:
	i = c - 3
	j = ae
	k = D
	l = ad
	goto b
G:
	s = r
	E = r<<2 + T - 4
I:
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	if aB != 0 {
		F = s
		goto J
	}
	ai = 1
	if ai < s {
		s = s - ai
		E = E - 4
		goto I
	}
	F = 0
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	aj = F
	goto H
}
func Fn15357(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, w, x, y, h, n, o, z, f, q, A, r, ag, B, s int32
	var ah, C, t, ai, i, j, D, u, E, p, F, e, v, G, H, I int32
	var aj, J, K, ak, L, al, k, l, N, c, O, am, P, Q, an, ao int32
	var R, ap int32
	var g, aq, ar, S, as, at, d, T, au, av, U, aw, ax, V, ay, az int64
	var W, aA, aB, X, aC, aD, Y, aE, aF, Z, aG, aH, aa, aI, aJ, ab int64
	var aK, aL, ac, aM, aN, ad, aO, aP, ae, aQ, aR, aS, aT, aU, aV, aW int64
	af = m.G0
	b = af - 128
	m.G0 = b
	if l2 == 0 {
		goto e
	}
	w = 56
	x = base.I32_rem_u_s(l2, w)
	y = l2 - x
	if x != 0 {
		goto f
	}
	h = y - w
g:
	n = l2 - h
	o = l1 + h
	z = 0
	f = z
	q = z
h:
	if uint32(n) <= uint32(f) {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f+o))))
	r = f + 1
	if uint32(n) <= uint32(r) {
		goto j
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r+o))))
	B = ag<<8 | A
	s = f + 2
	if uint32(n) <= uint32(s) {
		goto k
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(s+o))))
	C = ah<<16 | B
	t = f + 3
	if uint32(n) <= uint32(t) {
		goto l
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t+o))))
	i = f + 4
	j = ai<<24 | C
a:
	*(*int32)(unsafe.Add(a, uint32(b - -64 + q))) = j
	D = q + 4
	if D != 56 {
		f = i
		q = D
		goto h
	}
	if l2 != 56 {
		goto m
	}
	R = b - -64
	Fn15353(m, l0, R, 23415200)
	a = m.M
	Fn15353(m, l0, l0, 23415328)
	a = m.M
	Fn15844(m, R, 56)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
d:
	m.G0 = b + 128
	return
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto d
f:
	h = y
	goto g
i:
	i = f
	j = 0
	goto a
j:
	i = r
	j = A
	goto a
k:
	i = s
	j = B
	goto a
l:
	i = t
	j = C
	goto a
m:
	if h != 0 {
		goto n
	}
o:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	Fn15844(m, b - -64, 56)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	Fn15844(m, b, 56)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	goto d
n:
	u = h
p:
	E = b - -64
	Fn15353(m, E, E, 23415328)
	a = m.M
	p = l1 - 56 + u
	F = 0
	e = F
	v = F
q:
	if 55 < uint32(e) {
		goto r
	}
	G = e + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e+p))))
	if e == 55 {
		goto s
	}
	I = e + 2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(G+p))))
	J = aj<<8 | H
	if e == 54 {
		goto t
	}
	K = e + 3
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I+p))))
	L = ak<<16 | J
	if e == 53 {
		goto u
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(K+p))))
	k = e + 4
	l = al<<24 | L
b:
	*(*int32)(unsafe.Add(a, uint32(b+v))) = l
	N = v + 4
	if N != 56 {
		e = k
		v = N
		goto q
	}
	Fn15353(m, b, b, 23415200)
	a = m.M
	Fn15353(m, b, b, 23415328)
	a = m.M
	c = b - -64
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	P = O + am
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	S = aq + (ar + base.I64_extend_i32_u(base.B2i32(uint32(P) < uint32(O))))
	*(*uint32)(unsafe.Add(a, uint32(c)+4)) = uint32(S)
	as = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	at = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	d = 32
	T = as + (at + int64(uint64(S)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(T)
	au = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	av = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	U = au + (av + int64(uint64(T)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(U)
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	V = aw + (ax + int64(uint64(U)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(V)
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	az = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	W = ay + (az + int64(uint64(V)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(W)
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	X = aA + (aB + int64(uint64(W)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(X)
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	Y = aC + (aD + int64(uint64(X)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(Y)
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+32)))
	Z = aE + (aF + int64(uint64(Y)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+32)) = uint32(Z)
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+36)))
	aH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+36)))
	aa = aG + (aH + int64(uint64(Z)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+36)) = uint32(aa)
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+40)))
	ab = aI + (aJ + int64(uint64(aa)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+40)) = uint32(ab)
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+44)))
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(c)+44)))
	ac = aK + (aL + int64(uint64(ab)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+44)) = uint32(ac)
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+48)))
	ad = aM + (aN + int64(uint64(ac)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(ad)
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+52)))
	ae = aO + (aP + int64(uint64(ad)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+52)) = uint32(ae)
	Fn15354(m, c, c, 23415392, base.I32_wrap_i64(int64(uint64(ae)>>(uint(d)%64))))
	a = m.M
	Q = u - 56
	if Q != 0 {
		u = Q
		goto p
	}
	goto o
r:
	k = e
	l = 0
	goto b
s:
	k = G
	l = H
	goto b
t:
	k = I
	l = J
	goto b
u:
	k = K
	l = L
	goto b
c:
	return
}
func Fn15587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, f, r, R, S, T, U, s, t, g, V, u, v, j, W, X int32
	var Y, Z, h, w, aa, ab, ac, ad, k, ae, i, d, af, ag, ah, x int32
	var y, ai, aj, ak, al, l, am, b, an, ao, ap, z, A, B, aq, ar int32
	var C, D, as, at, au, av, aw, E, F, ax, ay, G, H, az, aA, n int32
	var aB, o, aC, aD, aE, aF, p, I, aG, aH, aI, J, aJ, aK, K, aL int32
	var q, L, N, aM, aN, c, e, O, P, aO, aP, aQ, aR, aS, aT, aU int32
	Q = m.G0
	f = Q - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto m
	}
	g = l1
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if V != 0 {
		i = g
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+48))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v == 0 {
		goto g
	}
	if u != 0 {
		goto g
	}
	j = 0
	W = Fn15589(m, l0, v, j, -1, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		c = j
		goto b
	}
	d = g
e:
	af = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if af != 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x == 0 {
		b = d
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if y == 0 {
		b = d
		goto c
	}
	ai = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		b = d
		goto c
	}
p:
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8986999, 186, 8516359)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 6, 103, l, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = l
b:
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+20))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = O - P
	if P < O {
		goto h
	}
	Fn15593(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn15812(m, 17, e, e+40)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Fn16043(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Fn16460(m, aS, 10050)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn15841(m, e, 8986999, 1769)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
h:
	m.G0 = f + 16
	return c
c:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if an != 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+68))
	if B == 0 {
		goto i
	}
	aq = m.T0[B].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aq != 0 {
		o = C
		goto j
	}
	D = C
r:
	if D != 0 {
		goto s
	}
i:
	as = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if as == 0 {
		goto t
	}
s:
	at = Fn15591(m, l0, b, 4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = at
u:
	H = 1
	if G == H {
		c = H
		goto b
	}
f:
	Fn14959(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14960(m, 8986999, 194, 8516359)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 6, 153, n, n)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = n
	goto b
d:
	if i != 0 {
		d = i
		goto e
	}
	b = 0
	goto c
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aa != 0 {
		i = h
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if w == ab {
		d = h
		goto e
	}
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8986999, 179, 8516359)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 6, 101, k, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = k
	goto b
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if R != 0 {
		i = l1
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if S == 0 {
		h = l1
		w = r
		goto k
	}
	T = Fn15588(m, f+12, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != 0 {
		h = s
		w = t
		goto k
	}
	g = s
	goto n
a:
	return 0
v:
	c = 0
	goto b
g:
	Y = Fn15590(m, l0, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		d = g
		goto e
	}
	c = 0
	goto b
o:
	ag = Fn15454(m, d, 4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto p
	}
	b = d
	goto c
j:
	if o == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aC != 0 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aF != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	p = 0
	I = Fn15592(m, b, p, f+8, p)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if I == 0 {
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	K = Fn15474(m, aK, I, 4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = K
	c = base.B2i32(K != 0)
	goto b
t:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != aw {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+76))
	if F == 0 {
		goto f
	}
	ax = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = ax
	goto u
q:
	ao = Fn15454(m, l0, 4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ao != 0 {
		D = z
		goto r
	}
	o = z
	goto j
l:
	q = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L == q {
		c = q
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if N == 0 {
		c = q
		goto b
	}
	aM = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = aM
	goto b
w:
	aD = Fn15455(m, l0, b, 4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = aD
	goto b
x:
	Fn14959(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn14960(m, 8986999, 222, 8516359)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 6, 101, J, J)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = p
	goto b
}
func Fn15649(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, d, b, S, j, n, T, o, p, U, V, q, r, W, X, k int32
	var Y, Z, e, f, aa, s, t, u, ab, v, ac, w, ad, ae, g, af int32
	var x, y, z, ag, A, ah, B, ai, aj, h, ak, C, D, E, al, F int32
	var am, G, an, ao, i, ap, H, I, J, aq, K, ar, L, as, at, l int32
	var N, au, O, av, P, aw, ax, ay, az, Q, aA, aB, aC, aD, aE, c int32
	R = m.G0
	d = R - 16
	m.G0 = d
	b = Fn15839(m, 80, 8987182, 273)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if b != 0 {
		goto e
	}
f:
	c = 0
c:
	m.G0 = d + 16
	return c
b:
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j != 0 {
		goto g
	}
	o = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto i
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e&2048 != 0 {
		goto m
	}
	if e&49648 != 0 {
		goto n
	}
	if e&1536 != 0 {
		goto o
	}
	if e&12288 != 0 {
		goto p
	}
	if e&6 != 0 {
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l != 0 {
		goto q
	}
	O = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	if p != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if P == 0 {
		c = b
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = Fn15592(m, P, aw, d+12, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15461(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	c = b
	goto c
a:
	Fn15645(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = n + 1
	if base.B2i32(0 < n) == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	o = T
	goto h
i:
	r = Fn15852(m, q, 8987182, 286)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if r == 0 {
		goto a
	}
	goto j
k:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	goto l
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto s
	}
t:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if u == 0 {
		goto u
	}
	v = m.T0[u].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = v
v:
	if w != 0 {
		c = b
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15424(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aa + 1
	goto t
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = ab
	goto v
n:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto w
	}
x:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+108))
	if z == 0 {
		goto y
	}
	A = m.T0[z].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	B = A
z:
	if B != 0 {
		c = b
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15666(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	af = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = af + 1
	goto x
y:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = ag
	goto z
o:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		goto A
	}
B:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+44))
	if E == 0 {
		goto C
	}
	F = m.T0[E].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	G = F
D:
	if G != 0 {
		c = b
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn14983(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ak + 1
	goto B
C:
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	G = al
	goto D
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto E
	}
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if I == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+44))
	if J == 0 {
		goto G
	}
	K = m.T0[J].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	L = K
H:
	if L != 0 {
		c = b
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15441(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	ap = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ap + 1
	goto F
G:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = aq
	goto H
q:
	N = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = N + 1
	if base.B2i32(0 < N) == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	O = au
	goto r
}
func Fn16910(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, H, ae, aD, I, af, aE, c, J, j, aF, aG, aH, k, l int32
	var K, n, aI, aJ, aK, o, g, aL, ag, aM, L, ah, aN, h, aO, ai int32
	var aP, aQ, N, aj, O, ak, P, p, aR, aS, aT, Q, al, aU, aV, aW int32
	var am, aX, q, an, aY, r, d, R, s, aZ, a0, a1, t, a2, S, u int32
	var a3, a4, a5, v, a6, a7, ao, a8, a9, ap, e, T, w, ba, bb, bc int32
	var x, bd, U, y, be, bf, bg, z, bh, bi, aq, bj, bk, ar, as, at int32
	var au, V, A, bl, bm, bn, W, av, aw, bo, bp, bq, X, br, Y, f int32
	var Z, B, bs, bt, bu, C, bv, aa, D, bw, bx, by, E, ax, bz, ay int32
	var bA, bB, az, aA, ab, aB, ac, F, bC, bD, bE, ad, aC, bF, bG, bH int32
	var G int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if H == 0 {
		goto b
	}
	ae = b + 80
	if H == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aD
s:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af != 0 {
		goto t
	}
u:
	if I <= 0 {
		goto b
	}
	c = 0
v:
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = 0
	if J == j {
		k = j
		goto c
	}
	if c < 0 {
		k = j
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if aF <= c {
		k = j
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+c<<2)))
	k = aH
c:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n = 0
	if K == n {
		o = n
		goto d
	}
	if c < 0 {
		o = n
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if aI <= c {
		o = n
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+c<<2)))
	o = aK
d:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ag = -2
	if g == 0 {
		N = ag
		goto n
	}
	if l == 0 {
		goto w
	}
	L = 1
	if l == L {
		goto x
	}
	ah = l - L
y:
	aN = Fn27941(m, g, 0, ah)
	a = m.M
	if aN != 0 {
		N = ag
		goto n
	}
	h = l
z:
	if 2 <= uint32(h) {
		goto A
	}
	ai = h
B:
	aP = Fn16798(m, i, g, ai, aL, 2, 0, ae)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	N = aP
n:
	if 0 < N {
		goto b
	}
	aj = c + 1
	if I != aj {
		c = aj
		goto v
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = O
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ak == O {
		goto C
	}
	al = ak
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 62
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = al
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		G = O
		goto e
	}
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == 0 {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, uint32(am)))
	q = aX
F:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	r = aY
H:
	if 0 < q {
		goto I
	}
J:
	if 0 < r {
		goto K
	}
L:
	as = 0
	if base.B2i32(q <= as)&base.B2i32(r <= as) != 0 {
		goto f
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if au == at {
		goto M
	}
	av = au
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 63
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = av
	aw = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bp = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, aw, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		G = aw
		goto e
	}
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		goto g
	}
	if X == 0 {
		goto O
	}
	br = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = br
P:
	if Y <= 0 {
		goto g
	}
	f = 0
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	B = 0
	if Z == B {
		C = B
		goto h
	}
	if f < 0 {
		C = B
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bs <= f {
		C = B
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+f<<2)))
	C = bu
h:
	bv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D = 0
	if aa == D {
		E = D
		goto i
	}
	if f < 0 {
		E = D
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bw <= f {
		E = D
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx+f<<2)))
	E = by
i:
	ax = *(*int32)(unsafe.Add(a, uint32(E)))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax == 0 {
		az = -2
		goto R
	}
	ay = 0
	bA = Fn16798(m, i, ax, bv, bz, 7, ay, ay)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	az = bA
R:
	if 0 < az {
		goto g
	}
	aA = f + 1
	if Y != aA {
		f = aA
		goto Q
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ab
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aB == ab {
		goto S
	}
	aC = aB
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 64
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aC
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bG = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		G = ab
		goto e
	}
g:
	G = 1
e:
	return G
r:
	I = -1
	goto s
t:
	Fn15841(m, af, 8972590, 933)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		*(*int32)(unsafe.Add(a, uint32(ae))) = 0
		goto u
	}
a:
	return 0
w:
	aM = Fn27955(m, g)
	a = m.M
	h = aM
	goto z
x:
	ah = L
	goto y
A:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h+g-1))))
	ai = h - base.B2i32(aO == 0)
	goto B
C:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	p = 0
	if P == p {
		Q = p
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	if aR <= p {
		Q = p
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+0)))
	Q = aT
o:
	al = Q
	goto D
E:
	q = -1
	goto F
G:
	r = -1
	goto H
I:
	d = 0
U:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = 0
	if R == s {
		t = s
		goto j
	}
	if d < 0 {
		t = s
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if aZ <= d {
		t = s
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+d<<2)))
	t = a1
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = 0
	if S == u {
		v = u
		goto k
	}
	if d < 0 {
		v = u
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if a3 <= d {
		v = u
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+d<<2)))
	v = a5
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ao = 0
	a8 = Fn16798(m, i, a6, a2, a7, 1, ao, ao)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 1 {
		goto f
	}
	ap = d + 1
	if q != ap {
		d = ap
		goto U
	}
	goto J
K:
	e = 0
V:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	w = 0
	if T == w {
		x = w
		goto l
	}
	if e < 0 {
		x = w
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(T)))
	if ba <= e {
		x = w
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+e<<2)))
	x = bc
l:
	bd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	y = 0
	if U == y {
		z = y
		goto m
	}
	if e < 0 {
		z = y
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(U)))
	if be <= e {
		z = y
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+e<<2)))
	z = bg
m:
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aq = 0
	bj = Fn16798(m, i, bh, bd, bi, aq, 1208, aq)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 1 {
		goto f
	}
	ar = e + 1
	if r != ar {
		e = ar
		goto V
	}
	goto L
M:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	A = 0
	if V == A {
		W = A
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(V)))
	if bl <= A {
		W = A
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+0)))
	W = bn
p:
	av = W
	goto N
O:
	Y = -1
	goto P
S:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	F = 0
	if ac == F {
		ad = F
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bC <= F {
		ad = F
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+0)))
	ad = bE
q:
	aC = ad
	goto T
}
func Fn19251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, K, b, L, v, n, N, O, e, P, h, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, w, x, ab, ac, y, ad, ae, af, z, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, A, aq, ar, o, c, d, as int32
	var at, au, av, aw, ax, i, ay, az, aA, p, aB, f, q, B, C, D int32
	var r, aC, aD, aE, aF, s, t, aG, u, E, j, F, G, H, k, I int32
	var J, aH, aI, aJ, l int32
	_ = aI
	g = 0
	K = m.G0
	b = K - 96
	m.G0 = b
	if l2 == g {
		goto j
	}
	v = l2
k:
	n = 1
	if l1 == 0 {
		l = n
		goto e
	}
	N = Fn27955(m, l1)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn15034(m, O, l1, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = Fn19230(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	if h == 0 {
		goto m
	}
	if 50 <= uint32(N) {
		goto n
	}
	if e == 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = 1
	x = int32(uint32(aa)>>(uint(w)%32)) & w
p:
	if x != 0 {
		goto q
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ae&2 == 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	Fn15016(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	Fn15012(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = 0
	A = l0 + 24
	aq = Fn15875(m, b+68, A, 256)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto g
	}
	o = b + 68
	switch h - 672 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
	}
	switch h - 1096 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
	}
	if h != 64 {
		i = g
		goto f
	}
	c = 9
	d = 23759592
b:
	as = Fn18672(m, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		i = g
		goto f
	}
	au = Fn18667(m, o, -1, d, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		i = g
		goto f
	}
	aw = Fn18673(m, o)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	i = base.B2i32(aw != 0)
f:
	if i == 0 {
		goto g
	}
	ay = Fn15880(m, b+68)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto A
	}
g:
	Fn15888(m, b+68)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 0
	E = l0 + 284
	j = 0
B:
	F = E + j
	G = l1 + j
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H == 0 {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(H)
	k = j + 1
	if 49 != k {
		j = k
		goto B
	}
	I = E + k
	J = l1 + k
D:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aH)
	aI = Fn27955(m, J)
	a = m.M
	l = n
e:
	m.G0 = b + 96
	return l
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = L
	goto k
a:
	return 0
c:
	Fn15012(m, e)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	l = 0
	goto e
l:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8983510, 175, 8885019)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn14961(m, 57, 122, 8931784, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
m:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8983510, 180, 8885019)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn14961(m, 57, 174, 8559855, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
n:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8983510, 185, 8885019)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn14961(m, 57, 122, 8735992, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
o:
	x = 0
	goto p
q:
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8983510, 191, 8885019)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 57, 183, y, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
r:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+284)))
	if af == 0 {
		goto h
	}
	z = l0 + 284
	ag = Fn15101(m, e, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn14960(m, 8983510, 213, 8885019)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	Fn14961(m, 57, 174, 8569395, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
h:
	Fn15012(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = n
	goto e
A:
	p = l0 + 280
	if p == 0 {
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+68)+12))
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
E:
	f = b + 68
	q = 0
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if B == q {
		goto F
	}
	r = B
G:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if aC&1 != 0 {
		goto H
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = r + aF
i:
	t = s
I:
	Fn15888(m, b+68)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if u == 0 {
		goto d
	}
	if u == 0 {
		goto d
	}
	base.MemoryCopy(m, A, t, u)
	goto d
z:
	c = 11
	d = 23759678
	goto b
y:
	c = 11
	d = 23759667
	goto b
x:
	c = 11
	d = 23759656
	goto b
w:
	c = 11
	d = 23759645
	goto b
u:
	c = 11
	d = 23759634
	goto b
t:
	c = 11
	d = 23759623
	goto b
s:
	c = 11
	d = 23759612
	goto b
v:
	c = 11
	d = 23759601
	goto b
F:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if C == 0 {
		s = q
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		s = q
		goto i
	}
	r = D
	goto G
H:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = r + aD - aE
	goto I
C:
	I = F
	J = G
	goto D
}
func Fn19803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, W, D, I, c, d, e, f, g, h, i, q, r, s, t, u int32
	var X, Y, Z, aa, J, K, ab, F, ac, ad, C, ae, af, ag, v, w int32
	var x, y, z, j, k, l, n, o, L, N, A, B, E, G, H, O int32
	var ah, P, ai, aj, ak, al, am, Q, an, R, ao, ap, S, aq, ar, as int32
	var at, au, T, av, U, aw, ax, V, ay, az, aA, aB, p int32
	b = 0
	W = m.G0
	D = W - 16
	m.G0 = D
	if l0 == b {
		goto k
	}
	if l1 == 0 {
		A = b
		B = b
		E = b
		G = b
		H = b
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == 0 {
		A = b
		B = b
		E = b
		G = b
		H = b
		goto h
	}
	c = l1
	d = I
	e = b
	f = b
	g = b
	h = b
	i = b
	q = b
	r = b
	s = b
	t = b
	u = b
l:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch X - 100 {
	case 0:
		goto m
	default:
		v = e
		w = f
		x = g
		y = h
		z = i
		j = q
		k = r
		l = s
		n = t
		o = u
	case 5:
		goto n
	case 12:
		goto o
	case 15:
		goto p
	}
c:
	L = c + 20
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		c = L
		d = N
		e = v
		f = w
		g = x
		h = y
		i = z
		q = j
		r = k
		s = l
		t = n
		u = o
		goto l
	}
	A = j
	B = k
	E = l
	G = n
	H = o
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = ah
r:
	ai = Fn17074(m, l0+4, G, H, P)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto s
	}
	if A == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15843(m, ak, al, 8988793, 169)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	Q = l0 + 12
	an = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if an == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ap == 0 {
		goto f
	}
	S = 0
	aq = Fn15926(m, A, Q, S, l0+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		p = S
		goto b
	}
f:
	if B == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15843(m, as, at, 8988793, 169)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	T = l0 + 20
	av = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if av == 0 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ax == 0 {
		goto g
	}
	V = 0
	ay = Fn15926(m, B, T, V, l0+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		p = V
		goto b
	}
g:
	if E != 0 {
		goto v
	}
i:
	p = 1
b:
	m.G0 = D + 16
	return p
k:
	p = 0
	goto b
d:
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8967439, C, 8612634)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	Fn14961(m, 57, 252, 8908320, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = 0
	goto b
w:
	if i == 0 {
		v = e
		w = f
		x = g
		y = h
		z = c
		j = q
		k = c
		l = s
		n = t
		o = u
		goto c
	}
	C = 99
	goto d
e:
	v = e
	w = f
	x = g
	y = h
	z = i
	j = q
	k = r
	l = s
	n = t
	o = u
	goto c
p:
	ad = Fn27948(m, 8473149, d+1)
	a = m.M
	if ad == 0 {
		goto w
	}
	goto e
o:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch aa - 97 {
	case 0:
		goto x
	default:
		v = e
		w = f
		x = g
		y = h
		z = i
		j = q
		k = r
		l = s
		n = t
		o = u
		goto c
	case 17:
		goto y
	}
n:
	Z = Fn27948(m, 8601931, d+1)
	a = m.M
	if Z != 0 {
		goto e
	}
	if f == 0 {
		v = e
		w = c
		x = g
		y = h
		z = i
		j = q
		k = r
		l = c
		n = t
		o = u
		goto c
	}
	C = 61
	goto d
m:
	Y = Fn27948(m, 8445567, d+1)
	a = m.M
	if Y != 0 {
		goto e
	}
	if e == 0 {
		v = c
		w = f
		x = g
		y = h
		z = i
		j = q
		k = r
		l = s
		n = c
		o = u
		goto c
	}
	C = 50
	goto d
y:
	ac = Fn27948(m, 8549526, d+2)
	a = m.M
	if ac != 0 {
		goto e
	}
	if h == 0 {
		v = e
		w = f
		x = g
		y = c
		z = i
		j = q
		k = r
		l = s
		n = t
		o = c
		goto c
	}
	C = 87
	goto d
x:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if J != 115 {
		goto z
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if K != 115 {
		goto A
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = ab
j:
	if F != 0 {
		goto e
	}
	if g == 0 {
		v = e
		w = f
		x = c
		y = h
		z = i
		j = c
		k = r
		l = s
		n = t
		o = u
		goto c
	}
	C = 76
	goto d
z:
	F = 115 - J
	goto j
A:
	F = 115 - K
	goto j
a:
	return 0
q:
	P = 0
	goto r
s:
	p = 0
	goto b
t:
	R = Fn15838(m, 1, 8988793, 174)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto f
	}
	p = 0
	goto b
u:
	U = Fn15838(m, 1, 8988793, 174)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto g
	}
	p = 0
	goto b
v:
	aA = Fn15918(m, E, l0+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		p = 0
		goto b
	}
	goto i
	goto i
}
func Fn20247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, ah, d, g, l, x, y, z, A, B, C, n, D, E, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, F, h, i, G, H, I int32
	var au, av, aw, o, J, ax, K, L, ay, az, p, N, aA, O, P, aB int32
	var aC, aD, q, r, s, t, Q, R, S, u, T, k, U, V, j, c int32
	var b, aE int32
	var W, X, v, Y, Z, aa, w, ab int64
	var ac, ad, e, ae, f, af float64
	ag = m.G0
	m.G0 = ag - 32
	ah = m.G0
	if ah < 0 {
		goto g
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	l = d | g
	if l&1 != 0 {
		goto h
	}
	if l&44 != 0 {
		goto i
	}
	if l&2 == 0 {
		goto d
	}
	if g&2 == 0 {
		goto j
	}
	if d&2 == 0 {
		goto k
	}
	if l2 == 0 {
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if ai == aj {
		goto l
	}
	as = Fn20306(m, l0, l1, l2, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto m
	}
	F = as
n:
	b = F
a:
	aE = m.G0
	m.G0 = aE + 32
	return b
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = 1
	b = d&x - g&x
	goto a
b:
	b = c
	goto a
i:
	y = d & g
	if y&36 != 0 {
		goto o
	}
	if y&8 != 0 {
		goto p
	}
	if g&36 != 0 {
		goto q
	}
	n = 1
	if g&8 == 0 {
		c = n
		goto b
	}
	if d&36 == 0 {
		goto r
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(f, f) != 0 {
		goto s
	}
	if base.F64_lt(f, float64(-9.223372036854776e+18)) != 0 {
		goto t
	}
	if base.F64_ge(f, float64(9.223372036854776e+18)) != 0 {
		c = n
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	ab = base.I64_trunc_sat_f64_s(f)
	if w < ab {
		c = n
		goto b
	}
	if ab < w {
		c = -1
		goto b
	}
	af = base.F64_convert_i64_s(w)
	if base.F64_lt(f, af) != 0 {
		goto u
	}
	D = 0
v:
	if base.F64_gt(f, af) != 0 {
		goto w
	}
	E = D
x:
	b = E
	goto a
o:
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	if !(W < X) {
		b = base.B2i32(X < W)
		goto a
	}
	b = -1
	goto a
p:
	ac = *(*float64)(unsafe.Add(a, uint32(l0)))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(ac, ad) == 0 {
		b = base.F64_gt(ac, ad)
		goto a
	}
	b = -1
	goto a
q:
	if d&8 != 0 {
		goto y
	}
	C = -1
	if d&36 == 0 {
		c = C
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	if Z < aa {
		c = C
		goto b
	}
	b = base.B2i32(aa < Z)
	goto a
y:
	z = 1
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(e, e) != 0 {
		c = z
		goto b
	}
	if base.F64_lt(e, float64(-9.223372036854776e+18)) != 0 {
		c = z
		goto b
	}
	A = -1
	if base.F64_ge(e, float64(9.223372036854776e+18)) != 0 {
		c = A
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	Y = base.I64_trunc_sat_f64_s(e)
	if v < Y {
		c = A
		goto b
	}
	if Y < v {
		c = 1
		goto b
	}
	ae = base.F64_convert_i64_s(v)
	if base.F64_gt(e, ae) != 0 {
		goto z
	}
	B = base.F64_lt(e, ae)
A:
	b = B
	goto a
z:
	B = -1
	goto A
r:
	b = -1
	goto a
s:
	b = -1
	goto a
t:
	b = -1
	goto a
u:
	D = -1
	goto v
w:
	E = 1
	goto x
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if (G|H)&1024 != 0 {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i < h {
		goto C
	}
	q = h
D:
	r = 0
	if q == r {
		k = r
		goto e
	}
	s = aC
	t = aD
	Q = q
E:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if R == S {
		goto F
	}
	k = R - S
e:
	if k != 0 {
		goto G
	}
	U = i - h
H:
	V = U
I:
	j = V
c:
	c = j
	goto b
j:
	b = 1
	goto a
k:
	b = -1
	goto a
l:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ak, al, am, an, ao)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		F = aq
		goto n
	}
m:
	return 0
B:
	I = H & 1024
	if I&G != 0 {
		goto J
	}
	if I != 0 {
		goto K
	}
	if i <= 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = az
	N = i
L:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aA == 0 {
		goto M
	}
	j = 1
	goto c
J:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = au - av
	goto c
K:
	if 0 < h {
		goto N
	}
O:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = ay - h
	goto c
N:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = aw
	J = h
P:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ax != 0 {
		V = -1
		goto I
	}
	K = 1
	L = J - K
	if L != 0 {
		o = o + K
		J = L
		goto P
	}
	goto O
f:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = i - aB
	goto c
M:
	O = 1
	P = N - O
	if P != 0 {
		p = p + O
		N = P
		goto L
	}
	goto f
C:
	q = i
	goto D
F:
	u = 1
	T = Q - u
	if T != 0 {
		s = s + u
		t = t + u
		Q = T
		goto E
	}
	k = r
	goto e
G:
	U = k
	goto H
}
func Fn20260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, V, e, t, j, u, k, v, W, w, x, l, y, X, Y, z int32
	var Z, A, n, B, aa, b, ab, g, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, c, C, o, d, au, D int32
	var E, h, i, F, G, H, p, av, I, q, J, r, K, aw, L, N int32
	var O, ax, ay, P, az, aA, aB, aC, Q, aD, R, aE, S, T, f, aF int32
	var U int32
	_, _ = ao, aq
	s = 0
	V = m.G0
	e = V - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(t+l1<<4)+12))
	u = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if u != 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if x != 0 {
		goto h
	}
	A = t
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(A+l1<<4)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	B = Fn20055(m, l0, 9196085, n)
	a = m.M
	if B == 0 {
		c = s
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B)+43)))
	if aa != 0 {
		c = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	b = Fn20047(m, l0, 9196057, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if b == 0 {
		goto j
	}
	g = Fn19908(m, l0, b, 14076, e+8, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ad) <= uint32(b) {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(ae) <= uint32(b) {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(ag) {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
	c = g
a:
	C = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if C != 0 {
		goto l
	}
m:
	if c != 7 {
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if az != 0 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aA != 0 {
		goto c
	}
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < aC {
		goto n
	}
o:
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(Q)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = aD + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if R == Q {
		goto c
	}
	Fn19917(m, R, 8397341, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 7
	T = *(*int32)(unsafe.Add(a, uint32(S)+168))
	if T == 0 {
		goto c
	}
	f = T
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 7
	aF = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aF + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if U != 0 {
		f = U
		goto p
	}
c:
	m.G0 = e + 16
	return c
f:
	k = u
q:
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	W = *(*int32)(unsafe.Add(a, uint32(v)+28))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = W & -17
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w != 0 {
		k = w
		goto q
	}
	goto g
h:
	l = x
r:
	y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(y)+55)))
	Y = X & 65407
	*(*uint16)(unsafe.Add(a, uint32(y)+55)) = uint16(Y)
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z != 0 {
		l = z
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = Z
	goto i
b:
	return 0
j:
	c = 7
	goto a
d:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if ai != 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, _consts[95]))
	if ak != 0 {
		goto t
	}
u:
	as = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[as].(func(*base.Module, int32))(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	c = g
	goto a
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	c = g
	goto a
s:
	Fn19856(m, l0, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	c = g
	goto a
t:
	al = *(*int32)(unsafe.Add(a, _consts[97]))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = 25702016
	ap = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = ap - am
	aq = 25702052
	ar = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = ar - 1
	goto u
l:
	o = C
v:
	d = *(*int32)(unsafe.Add(a, uint32(o)+8))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	if au&128 != 0 {
		goto e
	}
	D = 5
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	if uint32(D) <= uint32(E) {
		goto w
	}
	h = E
x:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = int32(*(*int16)(unsafe.Add(a, uint32(F)+38)))
	if G <= 98 {
		goto y
	}
	p = G
z:
	av = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if av != 0 {
		goto A
	}
	I = p
B:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(I)
	q = h << 1
	if q != 0 {
		goto C
	}
D:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	if uint32(h) < uint32(J) {
		goto E
	}
	O = J
F:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	if ax == 0 {
		goto e
	}
	ay = 0
	*(*uint16)(unsafe.Add(a, uint32(i+O<<1))) = uint16(ay)
e:
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if P != 0 {
		o = P
		goto v
	}
	goto m
w:
	h = D
	goto x
y:
	H = 99
	*(*uint16)(unsafe.Add(a, uint32(F)+38)) = uint16(H)
	p = H
	goto z
A:
	I = p - 10
	goto B
C:
	base.MemoryCopy(m, i+2, int32(23766640), q)
	goto D
E:
	r = q + i + 2
	K = h
G:
	aw = 23
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aw)
	L = K + 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	if uint32(L) < uint32(N) {
		r = r + 2
		K = L
		goto G
	}
	O = N
	goto F
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto o
}
func Fn20469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, f, e, b, n, w, p, g, c, x, q, o, y, h, i, j int32
	var r, s, z, t, u, v, A, B, C, k, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, d, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw int32
	_, _, _, _ = Q, S, ap, ar
	l = 0
	f = m.G0
	e = f + -64
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = l
	n = Fn20632(m, l0, l1, f+-4, f+-8, base.B2i32(l2 != l))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	if l2 != 0 {
		goto k
	}
	W = Fn20633(m, l0, n, l3, f+-12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Y
	Z = Fn20047(m, b, 8961680, f+-16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = Z
b:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	Fn20495(m, l0, 8800341, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	if b == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ae) <= uint32(d) {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(af) <= uint32(d) {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(ah) {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
c:
	av = *(*int32)(unsafe.Add(a, uint32(e)+60))
	Fn20629(m, l0, av, 4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
d:
	m.G0 = e - -64
	return
a:
	return
k:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = Fn19876(m, b, base.I64_extend_i32_u(g)+1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	if g != 0 {
		goto m
	}
n:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c))) = uint8(q)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[100]))))
	if q <= y {
		goto h
	}
	if o == 91 {
		goto o
	}
	h = o
p:
	i = c
	j = 1
q:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j+c))))
	if h == r {
		goto r
	}
	t = j
	u = r
s:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(u)
	v = 1
	i = i + v
	j = t + v
	goto q
h:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	k = Fn20047(m, b, 9062967, f+-32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(E) <= uint32(c) {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(F) <= uint32(c) {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(H) {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
	d = k
	goto b
u:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(C)
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	A = Fn20047(m, b, 9062967, f+-48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto b
m:
	base.MemoryCopy(m, c, p, g)
	goto n
o:
	h = 93
	goto p
r:
	s = j + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+s))))
	if z != h {
		goto u
	}
	t = s
	u = h
	goto s
i:
	L = *(*int32)(unsafe.Add(a, _consts[95]))
	if L != 0 {
		goto v
	}
w:
	U = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[U].(func(*base.Module, int32))(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = k
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if J == 0 {
		goto i
	}
	Fn19856(m, b, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = k
	goto b
t:
	G = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	d = k
	goto b
v:
	N = *(*int32)(unsafe.Add(a, _consts[97]))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 25702016
	R = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = R - O
	S = 25702052
	T = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = T - 1
	goto w
e:
	al = *(*int32)(unsafe.Add(a, _consts[95]))
	if al != 0 {
		goto x
	}
y:
	at = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[at].(func(*base.Module, int32))(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
f:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if aj == 0 {
		goto e
	}
	Fn19856(m, b, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	goto c
x:
	am = *(*int32)(unsafe.Add(a, _consts[97]))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 25702016
	aq = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = aq - an
	ar = 25702052
	as = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = as - 1
	goto y
}
func Fn20558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, e, u, U, v, V, W, X, Y, b, w, f, g, Z, k, l int32
	var x, y, d, aa, ab, ac, ad, h, ae, af, ag, z, ah, A, i, n int32
	var B, C, o, D, E, F, p, G, ai, aj, H, I, J, K, L, N int32
	var O, j, ak, al, q, r, s, P, am, an, Q, R, t, ao, ap, aq int32
	var S, c, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH int32
	_, _ = aC, aE
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if T != 0 {
		goto b
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+55)))
	if U&8 != 0 {
		goto h
	}
	X = Fn20567(m, u, e, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = X
i:
	if b == 0 {
		goto b
	}
	if e != 0 {
		goto j
	}
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ah == 0 {
		goto l
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+55)))
	if A&256 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if B == 0 {
		goto m
	}
	C = B
	o = n + 1
	D = 0
n:
	E = (D + C&223) * -1640531535
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if F != 0 {
		C = F
		o = o + 1
		D = E
		goto n
	}
	p = E
o:
	G = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if G != 0 {
		goto p
	}
	I = i + 28
	J = i + 32
q:
	K = 25702500
	L = *(*int32)(unsafe.Add(a, uint32(I)))
	if L == 0 {
		t = K
		goto d
	}
	N = J
	O = L
r:
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if p != ak {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = al
	r = n
s:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if s == P {
		goto t
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[101]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[101]))))
	if am != an {
		goto f
	}
u:
	Q = 1
	q = q + Q
	r = r + Q
	goto s
b:
	return 0
h:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	V = Fn20567(m, u, v, e-v)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		b = V
		goto i
	}
a:
	return 0
j:
	w = 0
	f = w
	g = w
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = *(*int32)(unsafe.Add(a, uint32(Z+f)))
	if k == 23765584 {
		h = 0
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+84)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+181)))
	d = Fn20113(m, l, x, k, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if y != 0 {
		h = d
		goto e
	}
	if d != 0 {
		goto w
	}
x:
	ac = Fn20413(m, l0, x, d, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = ac
e:
	*(*int32)(unsafe.Add(a, uint32(f+(b+20)))) = h
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+g))))
	*(*uint8)(unsafe.Add(a, uint32(ae+g))) = uint8(ag)
	z = g + 1
	if e != z {
		f = f + 4
		g = z
		goto v
	}
	goto k
w:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ab != 0 {
		h = d
		goto e
	}
	goto x
l:
	return b
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	S = aq - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(ar) <= uint32(b) {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(as) <= uint32(b) {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(au) {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
	return 0
m:
	p = 0
	goto o
p:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aj = base.I32_rem_u_s(p, ai)
	H = G + aj<<3
	I = H
	J = H + 4
	goto q
d:
	ao = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ao == 0 {
		goto c
	}
	ap = A | 256
	*(*uint16)(unsafe.Add(a, uint32(l1)+55)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 513
	goto c
z:
	t = K
	goto d
f:
	R = O - 1
	if R != 0 {
		N = j
		O = R
		goto r
	}
	goto z
t:
	if s != 0 {
		goto u
	}
	t = j
	goto d
g:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if aw != 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, _consts[95]))
	if ay != 0 {
		goto B
	}
C:
	aG = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[aG].(func(*base.Module, int32))(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
y:
	at = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	return 0
A:
	Fn19856(m, c, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return 0
B:
	az = *(*int32)(unsafe.Add(a, _consts[97]))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 25702016
	aD = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = aD - aA
	aE = 25702052
	aF = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = aF - 1
	goto C
}
func Fn20874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var an, md, u, ao, gj, gk, me, mf, mg, mh, v, ap, gl, gm, mi, mj int32
	var mk, ml, ce, cf, a0, h, b, aq, mm, gn, cg, mn, gp, mo, mp, ch int32
	var mq, mr, ms, gq, a1, gr, mt, gs, mu, mv, mw, mx, my, gt, mz, gu int32
	var mA, gv, gw, mB, mC, mD, ci, cj, mE, ck, gx, cl, mF, gy, gz, cm int32
	var mG, cn, a2, gA, mH, mI, gB, mJ, mK, co, gC, mL, mM, mN, gD, gE int32
	var gF, a3, cp, mO, mP, mQ, cq, cr, mR, mS, gG, gH, mT, mU, gI, cs int32
	var gJ, mV, ct, cu, mW, mX, cv, mY, mZ, a4, a5, ar, gK, gL, gM, m0 int32
	var gN, cw, as, cx, cy, gO, cz, cA, gP, cB, gQ, at, gR, gS, gT, m1 int32
	var cC, cD, au, m2, cE, m3, m4, m5, a6, gU, gV, cF, i, c, av, m6 int32
	var gW, cG, m7, gX, m8, m9, cH, na, nb, nc, gY, a7, gZ, nd, g0, ne int32
	var nf, ng, nh, ni, g1, nj, g2, nk, g3, g4, nl, nm, nn, cI, cJ, no int32
	var cK, g5, cL, np, g6, g7, cM, nq, cN, a8, g8, nr, ns, g9, nt, nu int32
	var cO, ha, nv, nw, nx, hb, hc, hd, a9, cP, ny, nz, nA, cQ, cR, nB int32
	var nC, he, hf, nD, nE, hg, cS, hh, nF, cT, cU, nG, nH, cV, nI, nJ int32
	var ba, bb, aw, hi, hj, hk, nK, hl, cW, ax, cX, cY, hm, cZ, c0, hn int32
	var c1, ho, ay, hp, hq, hr, nL, c2, c3, az, nM, c4, nN, nO, c5, c6 int32
	var c7, bc, j, d, aA, nP, hs, c8, nQ, ht, nR, nS, c9, nT, nU, nV int32
	var hu, bd, hv, nW, hw, nX, nY, nZ, n0, n1, hx, n2, hy, n3, hz, hA int32
	var n4, n5, n6, da, db, n7, dc, hB, dd, n8, hC, hD, de, n9, df, be int32
	var hE, oa, ob, hF, oc, od, dg, hG, oe, of, og, hH, hI, hJ, bf, dh int32
	var oh, oi, oj, di, dj, ok, ol, hK, hL, om, on, hM, dk, hN, oo, dl int32
	var dm, op, oq, dn, or, os, bg, bh, aB, hO, hP, hQ, ot, hR, do, aC int32
	var dp, dq, hS, dr, ds, hT, dt, hU, aD, hV, hW, hX, ou, du, dv, aE int32
	var ov, dw, ow, ox, dx, hY, dy, bi, hZ, dz, h0, dA, h1, bj, k, e int32
	var aF, oy, h2, dB, oz, h3, oA, oB, dC, oC, oD, oE, h4, bk, h5, oF int32
	var h6, oG, oH, oI, oJ, oK, h7, oL, h8, oM, h9, ia, oN, oO, oP, dD int32
	var dE, oQ, dF, ib, dG, oR, ic, id, dH, oS, dI, bl, ie, oT, oU, ig int32
	var oV, oW, dJ, ih, oX, oY, oZ, ii, ij, ik, bm, dK, o0, o1, o2, dL int32
	var dM, o3, o4, il, im, o5, o6, in, dN, io, o7, dO, dP, o8, o9, dQ int32
	var pa, pb, bn, bo, aG, ip, iq, ir, pc, is, dR, aH, dS, dT, it, dU int32
	var dV, iu, dW, iv, aI, iw, ix, iy, pd, dX, dY, aJ, pe, dZ, pf, pg int32
	var ph, iz, iA, d0, d1, l, f, aK, pi, iB, d2, pj, iC, pk, pl, d3 int32
	var pm, pn, po, iD, bp, iE, pp, iF, pq, pr, ps, pt, pu, iG, pv, iH int32
	var pw, iI, iJ, px, py, pz, d4, d5, pA, d6, iK, d7, pB, iL, iM, d8 int32
	var pC, d9, bq, iN, pD, pE, iO, pF, pG, ea, iP, pH, pI, pJ, iQ, iR int32
	var iS, br, eb, pK, pL, pM, ec, ed, pN, pO, iT, iU, pP, pQ, iV, ee int32
	var iW, pR, ef, eg, pS, pT, eh, pU, pV, bs, bt, aL, iX, iY, iZ, pW int32
	var i0, ei, aM, ej, ek, i1, el, em, i2, en, i3, aN, i4, i5, i6, pX int32
	var eo, ep, aO, pY, eq, pZ, p0, er, es, et, bu, n, g, aP, p1, i7 int32
	var eu, p2, i8, p3, p4, ev, p5, p6, p7, i9, bv, ja, p8, jb, p9, qa int32
	var qb, qc, qd, jc, qe, jd, qf, je, jf, qg, qh, qi, ew, ex, qj, ey int32
	var jg, ez, qk, jh, ji, eA, ql, eB, bw, jj, qm, qn, jk, qo, qp, eC int32
	var jl, qq, qr, qs, jm, jn, jo, bx, eD, qt, qu, qv, eE, eF, qw, qx int32
	var jp, jq, qy, qz, jr, eG, js, qA, eH, eI, qB, qC, eJ, qD, qE, by int32
	var bz, aQ, jt, ju, jv, qF, jw, eK, aR, eL, eM, jx, eN, eO, jy, eP int32
	var jz, aS, jA, jB, jC, qG, eQ, eR, aT, qH, eS, qI, qJ, eT, bA, jD int32
	var eU, bB, eV, eW, qK, qL, qM, bC, qN, qO, bD, qP, qQ, qR, qS int32
	var bE, aU, jE, jF, eX, jG, bF, jH, jI, eY, bG, jJ, eZ, jK, e0, e1 int64
	var jL, jM, jN, C, V, e2, jO, jP, jQ, e3, e4, bH, e5, jR, jS, w int64
	var qT, qU, qV, qW, jT, jU, jV, bI, jW, e6, jX, jY, D, jZ, j0, bJ int64
	var e7, e8, j1, e9, W, fa, E, j2, j3, X, o, bK, aV, j4, j5, fb int64
	var j6, bL, j7, j8, fc, bM, j9, fd, ka, fe, ff, kb, kc, kd, F, Y int64
	var fg, ke, kf, kg, fh, fi, bN, fj, kh, ki, x, qX, qY, qZ, q0, kj int64
	var kk, kl, bO, km, fk, kn, ko, G, kp, kq, bP, fl, fm, kr, fn, Z int64
	var fo, H, ks, kt, aa, p, bQ, aW, ku, kv, fp, kw, bR, kx, ky, fq int64
	var bS, kz, fr, kA, fs, ft, kB, kC, kD, I, ab, fu, kE, kF, kG, fv int64
	var fw, bT, fx, kH, kI, y, q1, q2, q3, q4, kJ, kK, kL, bU, kM, fy int64
	var kN, kO, J, kP, kQ, bV, fz, fA, kR, fB, ac, fC, K, kS, kT, ad int64
	var q, bW, aX, kU, kV, fD, kW, bX, kX, kY, fE, bY, kZ, fF, k0, fG int64
	var fH, k1, k2, k3, L, ae, fI, k4, k5, k6, fJ, fK, bZ, fL, k7, k8 int64
	var z, q5, q6, q7, q8, k9, la, lb, b0, lc, fM, ld, le, N, lf, lg int64
	var b1, fN, fO, lh, fP, af, fQ, O, li, lj, ag, r, b2, aY, lk, ll int64
	var fR, lm, b3, ln, lo, fS, b4, lp, fT, lq, fU, fV, lr, ls, lt, P int64
	var ah, fW, lu, lv, lw, fX, fY, b5, fZ, lx, ly, A, q9, ra, rb, rc int64
	var lz, lA, lB, b6, lC, f0, lD, lE, Q, lF, lG, b7, f1, f2, lH, f3 int64
	var ai, f4, R, lI, lJ, aj, s, b8, aZ, lK, lL, f5, lM, b9, lN, lO int64
	var f6, ca, lP, f7, lQ, f8, f9, lR, lS, lT, S, ak, ga, lU, lV, lW int64
	var gb, gc, cb, gd, lX, lY, B, rd, re, rf, rg, lZ, l3, l4, cc, l5 int64
	var ge, l6, l7, T, l8, l9, cd, gf, gg, ma, gh, al, gi, U, mb, mc int64
	var am, t int64
	an = 0
	md = m.G0
	u = md - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ao == an {
		v = an
		goto M
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+16)))
	gk = 514
	if gj&gk != gk {
		goto aa
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+18)))
	if me != 1 {
		goto aa
	}
	mf = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	v = mf
M:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ap == 0 {
		goto m
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+16)))
	gm = 514
	if gl&gm != gm {
		goto ab
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+18)))
	if mi != 1 {
		goto ab
	}
	mj = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ce = mj
bD:
	if v == 0 {
		goto m
	}
	if ce == 0 {
		goto m
	}
	cf = 0
	a0 = an
bE:
	if cf == 186 {
		goto ac
	}
	if cf == 22 {
		goto ac
	}
	h = a0 + v
	b = u + 8
	bE = 0
	aU = 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[102]))))
	switch mm {
	case 0:
		goto bF
	case 1:
		goto bG
	case 2, 27:
		D = aU
		goto n
	case 3:
		goto ad
	case 4, 5:
		goto bH
	case 6:
		goto bI
	case 7:
		goto bJ
	case 8:
		goto bK
	case 9:
		goto bL
	case 10:
		goto bM
	case 11:
		goto bN
	case 12:
		goto bO
	case 13:
		goto bP
	case 14:
		goto bQ
	case 15:
		goto bR
	case 16:
		goto bS
	case 17:
		goto bT
	case 18:
		goto bU
	case 19:
		goto bV
	case 20:
		goto bW
	case 21:
		goto bX
	case 22:
		goto bY
	case 23:
		goto bZ
	case 24:
		goto b0
	case 25:
		goto b1
	case 26:
		goto b2
	default:
	case 29:
		goto b3
	case 30:
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
g:
	X = 1
t:
	o = X
a:
	m5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cf = m5
	a0 = a0 + base.I32_wrap_i64(o)
	goto bE
aa:
	if gj&1 != 0 {
		v = an
		goto M
	}
	mg = Fn19870(m, ao, 1)
	a = m.M
	mh = m.ExcPending
	if mh == 0 {
		v = mg
		goto M
	}
F:
	return
m:
	m.G0 = u + 16
	return
ab:
	if gl&1 != 0 {
		goto m
	}
	mk = Fn19870(m, ap, 1)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto F
	}
	ce = mk
	goto bD
b5:
	a6 = a0
ae:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = gU
	gV = a6 + v
	cF = gU
b6:
	i = cF + gV
	c = u + 12
	bK = 0
	aV = 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[102]))))
	switch m6 {
	case 0:
		goto b7
	case 1:
		goto b8
	case 2, 27:
		G = aV
		goto o
	case 3:
		goto af
	case 4, 5:
		goto b9
	case 6:
		goto ca
	case 7:
		goto cb
	case 8:
		goto cc
	case 9:
		goto cd
	case 10:
		goto ce
	case 11:
		goto cf
	case 12:
		goto cg
	case 13:
		goto ch
	case 14:
		goto ci
	case 15:
		goto cj
	case 16:
		goto ck
	case 17:
		goto cl
	case 18:
		goto cm
	case 19:
		goto cn
	case 20:
		goto co
	case 21:
		goto cp
	case 22:
		goto cq
	case 23:
		goto cr
	case 24:
		goto cs
	case 25:
		goto ct
	case 26:
		goto cu
	default:
	case 29:
		goto cv
	case 30:
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
h:
	aa = 1
u:
	p = aa
b:
	c5 = cF + base.I32_wrap_i64(p)
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if c6&-2 == 184 {
		cF = c5
		goto b6
	}
	if c6 == 22 {
		goto cx
	}
	dz = c6
	h0 = c5
cy:
	dA = h0 + a6
	if dz != 120 {
		goto cz
	}
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h1
	bj = h1
cA:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	k = dA + v + bj
	e = u + 12
	bW = 0
	aX = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[102]))))
	switch oy {
	case 0:
		goto cB
	case 1:
		goto cC
	case 2, 27:
		N = aX
		goto p
	case 3:
		goto ag
	case 4, 5:
		goto cD
	case 6:
		goto cE
	case 7:
		goto cF
	case 8:
		goto cG
	case 9:
		goto cH
	case 10:
		goto cI
	case 11:
		goto cJ
	case 12:
		goto cK
	case 13:
		goto cL
	case 14:
		goto cM
	case 15:
		goto cN
	case 16:
		goto cO
	case 17:
		goto cP
	case 18:
		goto cQ
	case 19:
		goto cR
	case 20:
		goto cS
	case 21:
		goto cT
	case 22:
		goto cU
	case 23:
		goto cV
	case 24:
		goto cW
	case 25:
		goto cX
	case 26:
		goto cY
	default:
	case 29:
		goto cZ
	case 30:
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
i:
	ag = 1
v:
	r = ag
c:
	ph = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if 4294967293 < uint32(ph-186) {
		bj = bj + base.I32_wrap_i64(r)
		goto cA
	}
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = iz
	iA = bj + dA
	d0 = v + iA
	d1 = iz
c1:
	l = d1 + d0
	f = u + 12
	b2 = 0
	aY = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[102]))))
	switch pi {
	case 0:
		goto c2
	case 1:
		goto c3
	case 2, 27:
		Q = aY
		goto q
	case 3:
		goto ah
	case 4, 5:
		goto c4
	case 6:
		goto c5
	case 7:
		goto c6
	case 8:
		goto c7
	case 9:
		goto c8
	case 10:
		goto c9
	case 11:
		goto da
	case 12:
		goto db
	case 13:
		goto dc
	case 14:
		goto dd
	case 15:
		goto de
	case 16:
		goto df
	case 17:
		goto dg
	case 18:
		goto dh
	case 19:
		goto di
	case 20:
		goto dj
	case 21:
		goto dk
	case 22:
		goto dl
	case 23:
		goto dm
	case 24:
		goto dn
	case 25:
		goto do
	case 26:
		goto dp
	default:
	case 29:
		goto dq
	case 30:
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
j:
	aj = 1
w:
	s = aj
d:
	er = d1 + base.I32_wrap_i64(s)
	es = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if es&-2 == 184 {
		d1 = er
		goto c1
	}
	if es != 22 {
		eV = es
		eW = er
		goto ai
	}
	et = er
	bu = 1
ds:
	n = et + d0
	g = u + 12
	b8 = 0
	aZ = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[102]))))
	switch p1 {
	case 0:
		goto dt
	case 1:
		goto du
	case 2, 27:
		T = aZ
		goto r
	case 3:
		goto aj
	case 4, 5:
		goto dv
	case 6:
		goto dw
	case 7:
		goto dx
	case 8:
		goto dy
	case 9:
		goto dz
	case 10:
		goto dA
	case 11:
		goto dB
	case 12:
		goto dC
	case 13:
		goto dD
	case 14:
		goto dE
	case 15:
		goto dF
	case 16:
		goto dG
	case 17:
		goto dH
	case 18:
		goto dI
	case 19:
		goto dJ
	case 20:
		goto dK
	case 21:
		goto dL
	case 22:
		goto dM
	case 23:
		goto dN
	case 24:
		goto dO
	case 25:
		goto dP
	case 26:
		goto dQ
	default:
	case 29:
		goto dR
	case 30:
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
k:
	am = 1
x:
	t = am
e:
	eT = et + base.I32_wrap_i64(t)
	bA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	switch bA - 22 {
	case 0:
		goto dT
	case 1:
		goto dU
	default:
	}
	if bA != 186 {
		eU = bA
		bB = bu
		goto N
	}
	eV = bA
	eW = eT
ai:
	qK = Fn20869(m, l0, eV, d0, eW, ce, u+4)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto F
	}
	if qK != 0 {
		goto m
	}
	qM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if qM != 0 {
		a6 = iA
		goto ae
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+17)))
	if qN&144 == 0 {
		goto dV
	}
	Fn19920(m, bC, 1)
	a = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto F
	}
	goto m
ac:
	goto b5
y:
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(au&255)+uint32(_consts[100]))))
	if m2&70 == 0 {
		X = E
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	cE = base.I32_wrap_i64(E) + h + 1
	j2 = E
dW:
	j3 = j2 + 1
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(m3)+uint32(_consts[100]))))
	if m4&70 != 0 {
		cE = cE + 1
		j2 = j3
		goto dW
	}
	X = j3
	goto t
O:
	a4 = 0
	bJ = bE
	a5 = gw
	ar = gv
dX:
	if uint32((a5-58)&255) <= 245 {
		goto dY
	}
	gM = ar
dZ:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+(h+1)))))
	a4 = a4 + 1
	bJ = bJ + 1
	a5 = m0
	ar = gM
	goto dX
n:
	cv = h + base.I32_wrap_i64(D)
	jZ = D - 1
d0:
	j0 = jZ + 1
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(mY)+uint32(_consts[100]))))
	if mZ&70 != 0 {
		cv = cv + 1
		jZ = j0
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	o = j0
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(b))) = 110
	goto g
b3:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	o = 0
	goto a
b4:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mW != 187 {
		D = aU
		goto n
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if mX != 191 {
		D = aU
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	o = 3
	goto a
bF:
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mU != 39 {
		D = aU
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 155
	gI = h + 1
	jV = 1
d1:
	bI = jV + 1
	cs = gI + 1
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(gJ)+uint32(_consts[100]))))
	if mV&8 != 0 {
		gI = cs
		jV = bI
		goto d1
	}
	if gJ == 39 {
		goto d2
	}
d3:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	ct = cs
	e6 = bI
d4:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if cu == 0 {
		goto al
	}
	if cu == 39 {
		goto al
	}
	ct = ct + 1
	e6 = e6 + 1
	goto d4
bG:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(mJ)+uint32(_consts[102]))))
	if 2 < uint32(mK) {
		D = aU
		goto n
	}
	co = h + 2
	jS = 1
d5:
	w = jS + 1
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+uint32(_consts[102]))))
	if uint32(mL) < 3 {
		co = co + 1
		jS = w
		goto d5
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+uint32(_consts[100]))))
	if mM&70 != 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(w)-1))))
	qT = int64(*(*uint8)(unsafe.Add(a, uint32(mN)+uint32(_consts[101]))))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	qU = int64(*(*uint8)(unsafe.Add(a, uint32(gD)+uint32(_consts[101]))))
	qV = base.I64_rem_s(w^(qT*3^qU<<2), int64(127))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(qV))+uint32(_consts[103]))))
	if gE != 0 {
		goto d7
	}
am:
	o = w
	goto a
bH:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gy == 0 {
		goto d8
	}
	gz = gy
	C = 1
	V = bE
d9:
	cm = gz & 255
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[100]))))
	if mG&70 != 0 {
		goto ea
	}
	if cm != 40 {
		goto an
	}
	if V <= 0 {
		goto an
	}
	cn = h + base.I32_wrap_i64(C) + 1
	e2 = C + 1
eb:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if a2 == 0 {
		goto ec
	}
	jO = e2 + 1
	if a2 != 41 {
		goto ed
	}
ee:
	if a2 == 41 {
		X = jO
		goto t
	}
ec:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	o = e2
	goto a
bI:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	cl = h + 1
	jM = bE
ef:
	jN = jM + 1
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if 246 <= uint32((mF-58)&255) {
		cl = cl + 1
		jM = jN
		goto ef
	}
	X = jN
	goto t
eg:
	ck = h + 1
	e1 = 1
eh:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if gx == 0 {
		goto ei
	}
	jL = e1 + 1
	if gx != 93 {
		ck = ck + 1
		e1 = jL
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	o = jL
	goto a
ad:
	gv = 156
	*(*int32)(unsafe.Add(a, uint32(b))) = gv
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if gw != 48 {
		goto O
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mB|32 != 120 {
		goto O
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(mC)+uint32(_consts[100]))))
	if mD&8 == 0 {
		goto O
	}
	ci = h + 3
	e0 = 3
ej:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[100]))))
	if mE&8 == 0 {
		goto ek
	}
el:
	ci = ci + 1
	e0 = e0 + 1
	goto ej
b2:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 245 < uint32((mA-58)&255) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 142
	goto g
em:
	if aq == 39 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	o = bG
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	o = jK
	goto a
eo:
	eY = 1
	gt = gn
ep:
	if aq == gt&255 {
		goto eq
	}
	jJ = eY
er:
	eZ = jJ + 1
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(eZ)))))
	if gu != 0 {
		eY = eZ
		gt = gu
		goto ep
	}
	jK = eZ
	goto ao
b1:
	*(*int32)(unsafe.Add(a, uint32(b))) = 115
	goto g
b0:
	*(*int32)(unsafe.Add(a, uint32(b))) = 103
	goto g
bZ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25
	goto g
bM:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if my != 124 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 112
	o = 2
	goto a
bR:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mx != 61 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	o = 2
	goto a
bP:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch mw - 61 {
	case 0:
		goto eu
	case 1:
		goto ev
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 55
	goto g
bO:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch mv - 60 {
	case 0:
		goto ew
	case 1:
		goto ex
	case 2:
		goto ey
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 57
	goto g
bQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 54
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mu == 61 {
		goto ez
	}
	jI = 1
eA:
	o = jI
	goto a
bY:
	*(*int32)(unsafe.Add(a, uint32(b))) = 111
	goto g
bS:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ms != 42 {
		goto ak
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if gq == 0 {
		goto ak
	}
	a1 = h + 3
	bF = 3
	gr = gq
eB:
	if gr&255 == 42 {
		goto eC
	}
eD:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if gs == 0 {
		jH = bF
		goto ap
	}
	a1 = a1 + 1
	bF = bF + 1
	gr = gs
	goto eB
bX:
	*(*int32)(unsafe.Add(a, uint32(b))) = 109
	goto g
bW:
	*(*int32)(unsafe.Add(a, uint32(b))) = 107
	goto g
bV:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto g
bU:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23
	goto g
bT:
	*(*int32)(unsafe.Add(a, uint32(b))) = 22
	goto g
bN:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch mp - 45 {
	case 0:
		goto eE
	default:
	case 17:
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 108
	goto g
bJ:
	cg = h + 1
	jE = bE
eG:
	jF = jE + 1
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	gp = 1
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(mn)+uint32(_consts[100]))))
	if mo&gp != 0 {
		cg = cg + gp
		jE = jF
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	o = jF
	goto a
bK:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gn != 0 {
		goto eo
	}
	jK = 1
	goto ao
bL:
	if aq != 93 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	o = 1
	goto a
eF:
	*(*int32)(unsafe.Add(a, uint32(b))) = 113
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if mr == 62 {
		goto eH
	}
	jG = 2
eI:
	o = jG
	goto a
eE:
	ch = h + 2
	eX = 2
eJ:
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	switch mq {
	case 0, 10:
		goto eK
	default:
	}
	ch = ch + 1
	eX = eX + 1
	goto eJ
eK:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	o = eX
	goto a
eH:
	jG = 3
	goto eI
ap:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	o = jH
	goto a
eL:
	jH = bF + 1
	goto ap
eC:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if mt == 47 {
		goto eL
	}
	goto eD
ez:
	jI = 2
	goto eA
ew:
	*(*int32)(unsafe.Add(a, uint32(b))) = 105
	o = 2
	goto a
ey:
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	o = 2
	goto a
ex:
	*(*int32)(unsafe.Add(a, uint32(b))) = 56
	o = 2
	goto a
ev:
	*(*int32)(unsafe.Add(a, uint32(b))) = 106
	o = 2
	goto a
eu:
	*(*int32)(unsafe.Add(a, uint32(b))) = 58
	o = 2
	goto a
et:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	goto g
es:
	*(*int32)(unsafe.Add(a, uint32(b))) = 104
	goto g
eq:
	bG = eY + 1
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(bG)))))
	if mz != aq {
		goto em
	}
	jJ = bG
	goto er
en:
	*(*int32)(unsafe.Add(a, uint32(b))) = 118
	o = bG
	goto a
ek:
	if cj != 95 {
		E = e0
		au = cj
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 183
	goto el
ei:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	o = e1
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	o = jR
	goto a
d8:
	jR = 1
	goto aq
eM:
	if e5 != 0 {
		X = bH
		goto t
	}
	jR = bH
	goto aq
P:
	goto eM
ar:
	e4 = jQ + 1
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(e4)))))
	if gB != 0 {
		gz = gB
		C = e4
		V = e3
		goto d9
	}
	bH = e4
	e5 = e3
	goto P
ea:
	jQ = C
	e3 = V + 1
	goto ar
an:
	if cm != 58 {
		bH = C
		e5 = V
		goto P
	}
	jP = C + 1
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(jP)))))
	if mI != 58 {
		bH = C
		e5 = V
		goto P
	}
	jQ = jP
	e3 = V
	goto ar
ed:
	gA = 1
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[100]))))
	if mH&gA == 0 {
		cn = cn + gA
		e2 = jO
		goto eb
	}
	goto ee
d6:
	D = w + 1
	goto n
as:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[104]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = mT
	goto am
d7:
	gF = gE
eN:
	a3 = gF & 255
	qW = int64(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[105]))))
	if w != qW {
		goto G
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[106]))))
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[107]))))
	if gD&223 != mO {
		goto G
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[108]))))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mP != mQ&223 {
		goto G
	}
	if w < 3 {
		goto as
	}
	jT = w - 2
	cq = h + 2
	cr = cp + 23762786
eO:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if mR != mS&223 {
		goto G
	}
	gG = 1
	jU = jT - 1
	if jU != 0 {
		jT = jU
		cq = cq + gG
		cr = cr + gG
		goto eO
	}
	goto as
G:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[109]))))
	if gH != 0 {
		gF = gH
		goto eN
	}
	goto am
at:
	o = jY + jX
	goto a
d2:
	jW = 1
	if bI&jW == 0 {
		jX = bI
		jY = jW
		goto at
	}
	goto d3
eP:
	jX = e6
	jY = base.I64_extend_i32_u(base.B2i32(cu != 0))
	goto at
al:
	goto eP
au:
	if (at|32)&255 != 101 {
		E = W
		au = at
		goto y
	}
	gS = h + gQ
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(gS+1))))
	if uint32((gT-58)&255) <= 245 {
		goto eQ
	}
eR:
	if gR == 156 {
		goto eS
	}
eT:
	cC = base.I32_wrap_i64(W) + h + 2
	fa = W + 2
eU:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if uint32((cD-58)&255) <= 245 {
		goto eV
	}
eW:
	cC = cC + 1
	fa = fa + 1
	goto eU
av:
	as = gN
	e8 = bJ
	cy = 154
	cz = ar
	cw = as
	e7 = e8
	cx = cy
	gO = cz
aw:
	if cw == 0 {
		goto eX
	}
	cA = base.I32_wrap_i64(e7)
	j1 = e7
eY:
	gP = cA + 1
	e9 = j1 + 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA+(h+1)))))
	if 245 < uint32((cB-58)&255) {
		cA = gP
		j1 = e9
		goto eY
	}
	if cB&255 != 95 {
		gQ = gP
		W = e9
		at = cB
		gR = gO
		goto au
	}
	as = 0
	e8 = e9
	cy = 183
	cw = as
	e7 = e8
	cx = cy
	goto aw
eZ:
	gN = 1
	goto av
dY:
	gK = a5 & 255
	if gK == 95 {
		gL = 183
		*(*int32)(unsafe.Add(a, uint32(b))) = gL
		gM = gL
		goto dZ
	}
	if gK != 46 {
		gQ = a4
		W = bJ
		at = a5
		gR = ar
		goto au
	}
	if ar != 156 {
		goto eZ
	}
	gN = 0
	goto av
eX:
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	as = 1
	cz = cx
	cw = as
	gO = cz
	goto aw
eQ:
	switch gT - 43 {
	case 0, 2:
	default:
		E = W
		au = at
		goto y
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(gS+2))))
	if uint32((m1-58)&255) < 246 {
		E = W
		au = at
		goto y
	}
	goto eR
eS:
	*(*int32)(unsafe.Add(a, uint32(b))) = 154
	goto eT
eV:
	if cD&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 183
		goto eW
	}
	E = fa
	au = cD
	goto y
dV:
	qS = 4
	*(*uint16)(unsafe.Add(a, uint32(bC)+16)) = uint16(qS)
	*(*int64)(unsafe.Add(a, uint32(bC))) = 1
	goto m
ax:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+17)))
	if qP&144 != 0 {
		goto e0
	}
	qR = 4
	*(*uint16)(unsafe.Add(a, uint32(bD)+16)) = uint16(qR)
	*(*int64)(unsafe.Add(a, uint32(bD))) = 0
	goto m
z:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(az&255)+uint32(_consts[100]))))
	if nM&70 == 0 {
		aa = H
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	c4 = base.I32_wrap_i64(H) + i + 1
	ks = H
e1:
	kt = ks + 1
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(nN)+uint32(_consts[100]))))
	if nO&70 != 0 {
		c4 = c4 + 1
		ks = kt
		goto e1
	}
	aa = kt
	goto u
Q:
	ba = 0
	bP = bK
	bb = g4
	aw = g3
e2:
	if uint32((bb-58)&255) <= 245 {
		goto e3
	}
	hk = aw
e4:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(ba+(i+1)))))
	ba = ba + 1
	bP = bP + 1
	bb = nK
	aw = hk
	goto e2
o:
	cV = i + base.I32_wrap_i64(G)
	kp = G - 1
e5:
	kq = kp + 1
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(nI)+uint32(_consts[100]))))
	if nJ&70 != 0 {
		cV = cV + 1
		kp = kq
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	p = kq
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto h
cv:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	p = 0
	goto b
cw:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nG != 187 {
		G = aV
		goto o
	}
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if nH != 191 {
		G = aV
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	p = 3
	goto b
b7:
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nE != 39 {
		G = aV
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	hg = i + 1
	kl = 1
e6:
	bO = kl + 1
	cS = hg + 1
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+uint32(_consts[100]))))
	if nF&8 != 0 {
		hg = cS
		kl = bO
		goto e6
	}
	if hh == 39 {
		goto e7
	}
e8:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	cT = cS
	fk = bO
e9:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if cU == 0 {
		goto az
	}
	if cU == 39 {
		goto az
	}
	cT = cT + 1
	fk = fk + 1
	goto e9
b8:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(nt)+uint32(_consts[102]))))
	if 2 < uint32(nu) {
		G = aV
		goto o
	}
	cO = i + 2
	ki = 1
fa:
	x = ki + 1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+uint32(_consts[102]))))
	if uint32(nv) < 3 {
		cO = cO + 1
		ki = x
		goto fa
	}
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+uint32(_consts[100]))))
	if nw&70 != 0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(x)-1))))
	qX = int64(*(*uint8)(unsafe.Add(a, uint32(nx)+uint32(_consts[101]))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	qY = int64(*(*uint8)(unsafe.Add(a, uint32(hb)+uint32(_consts[101]))))
	qZ = base.I64_rem_s(x^(qX*3^qY<<2), int64(127))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(qZ))+uint32(_consts[103]))))
	if hc != 0 {
		goto fc
	}
aA:
	p = x
	goto b
b9:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if g6 == 0 {
		goto fd
	}
	g7 = g6
	F = 1
	Y = bK
fe:
	cM = g7 & 255
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[100]))))
	if nq&70 != 0 {
		goto ff
	}
	if cM != 40 {
		goto aB
	}
	if Y <= 0 {
		goto aB
	}
	cN = i + base.I32_wrap_i64(F) + 1
	fg = F + 1
fg:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if a8 == 0 {
		goto fh
	}
	ke = fg + 1
	if a8 != 41 {
		goto fi
	}
fj:
	if a8 == 41 {
		aa = ke
		goto u
	}
fh:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	p = fg
	goto b
ca:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	cL = i + 1
	kc = bK
fk:
	kd = kc + 1
	np = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if 246 <= uint32((np-58)&255) {
		cL = cL + 1
		kc = kd
		goto fk
	}
	aa = kd
	goto u
fl:
	cK = i + 1
	ff = 1
fm:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if g5 == 0 {
		goto fn
	}
	kb = ff + 1
	if g5 != 93 {
		cK = cK + 1
		ff = kb
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	p = kb
	goto b
af:
	g3 = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = g3
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if g4 != 48 {
		goto Q
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nl|32 != 120 {
		goto Q
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(nm)+uint32(_consts[100]))))
	if nn&8 == 0 {
		goto Q
	}
	cI = i + 3
	fe = 3
fo:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[100]))))
	if no&8 == 0 {
		goto fp
	}
fq:
	cI = cI + 1
	fe = fe + 1
	goto fo
cu:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 245 < uint32((nk-58)&255) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto h
fr:
	if av == 39 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	p = bM
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	p = ka
	goto b
ft:
	fc = 1
	g1 = gW
fu:
	if av == g1&255 {
		goto fv
	}
	j9 = fc
fw:
	fd = j9 + 1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(fd)))))
	if g2 != 0 {
		fc = fd
		g1 = g2
		goto fu
	}
	ka = fd
	goto aC
ct:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto h
cs:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto h
cr:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto h
ce:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ni != 124 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	p = 2
	goto b
cj:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nh != 61 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	p = 2
	goto b
ch:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch ng - 61 {
	case 0:
		goto fz
	case 1:
		goto fA
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto h
cg:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch nf - 60 {
	case 0:
		goto fB
	case 1:
		goto fC
	case 2:
		goto fD
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto h
ci:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ne == 61 {
		goto fE
	}
	j8 = 1
fF:
	p = j8
	goto b
cq:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto h
ck:
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nc != 42 {
		goto ay
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if gY == 0 {
		goto ay
	}
	a7 = i + 3
	bL = 3
	gZ = gY
fG:
	if gZ&255 == 42 {
		goto fH
	}
fI:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if g0 == 0 {
		j7 = bL
		goto aD
	}
	a7 = a7 + 1
	bL = bL + 1
	gZ = g0
	goto fG
cp:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto h
co:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto h
cn:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto h
cm:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto h
cl:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto h
cf:
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch m9 - 45 {
	case 0:
		goto fJ
	default:
	case 17:
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto h
cb:
	cG = i + 1
	j4 = bK
fL:
	j5 = j4 + 1
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	gX = 1
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(m7)+uint32(_consts[100]))))
	if m8&gX != 0 {
		cG = cG + gX
		j4 = j5
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	p = j5
	goto b
cc:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if gW != 0 {
		goto ft
	}
	ka = 1
	goto aC
cd:
	if av != 93 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	p = 1
	goto b
fK:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if nb == 62 {
		goto fM
	}
	j6 = 2
fN:
	p = j6
	goto b
fJ:
	cH = i + 2
	fb = 2
fO:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	switch na {
	case 0, 10:
		goto fP
	default:
	}
	cH = cH + 1
	fb = fb + 1
	goto fO
fP:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	p = fb
	goto b
fM:
	j6 = 3
	goto fN
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	p = j7
	goto b
fQ:
	j7 = bL + 1
	goto aD
fH:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if nd == 47 {
		goto fQ
	}
	goto fI
fE:
	j8 = 2
	goto fF
fB:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	p = 2
	goto b
fD:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	p = 2
	goto b
fC:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	p = 2
	goto b
fA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	p = 2
	goto b
fz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	p = 2
	goto b
fy:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto h
fx:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto h
fv:
	bM = fc + 1
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(bM)))))
	if nj != av {
		goto fr
	}
	j9 = bM
	goto fw
fs:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	p = bM
	goto b
fp:
	if cJ != 95 {
		H = fe
		az = cJ
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto fq
fn:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	p = ff
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	p = kh
	goto b
fd:
	kh = 1
	goto aE
fR:
	if fj != 0 {
		aa = bN
		goto u
	}
	kh = bN
	goto aE
R:
	goto fR
aF:
	fi = kg + 1
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(fi)))))
	if g9 != 0 {
		g7 = g9
		F = fi
		Y = fh
		goto fe
	}
	bN = fi
	fj = fh
	goto R
ff:
	kg = F
	fh = Y + 1
	goto aF
aB:
	if cM != 58 {
		bN = F
		fj = Y
		goto R
	}
	kf = F + 1
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(kf)))))
	if ns != 58 {
		bN = F
		fj = Y
		goto R
	}
	kg = kf
	fh = Y
	goto aF
fi:
	g8 = 1
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[100]))))
	if nr&g8 == 0 {
		cN = cN + g8
		fg = ke
		goto fg
	}
	goto fj
fb:
	G = x + 1
	goto o
aG:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[104]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = nD
	goto aA
fc:
	hd = hc
fS:
	a9 = hd & 255
	q0 = int64(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[105]))))
	if x != q0 {
		goto H
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[106]))))
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[107]))))
	if hb&223 != ny {
		goto H
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[108]))))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nz != nA&223 {
		goto H
	}
	if x < 3 {
		goto aG
	}
	kj = x - 2
	cQ = i + 2
	cR = cP + 23762786
fT:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if nB != nC&223 {
		goto H
	}
	he = 1
	kk = kj - 1
	if kk != 0 {
		kj = kk
		cQ = cQ + he
		cR = cR + he
		goto fT
	}
	goto aG
H:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[109]))))
	if hf != 0 {
		hd = hf
		goto fS
	}
	goto aA
aH:
	p = ko + kn
	goto b
e7:
	km = 1
	if bO&km == 0 {
		kn = bO
		ko = km
		goto aH
	}
	goto e8
fU:
	kn = fk
	ko = base.I64_extend_i32_u(base.B2i32(cU != 0))
	goto aH
az:
	goto fU
aI:
	if (ay|32)&255 != 101 {
		H = Z
		az = ay
		goto z
	}
	hq = i + ho
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq+1))))
	if uint32((hr-58)&255) <= 245 {
		goto fV
	}
fW:
	if hp == 156 {
		goto fX
	}
fY:
	c2 = base.I32_wrap_i64(Z) + i + 2
	fo = Z + 2
fZ:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if uint32((c3-58)&255) <= 245 {
		goto f0
	}
f1:
	c2 = c2 + 1
	fo = fo + 1
	goto fZ
aJ:
	ax = hl
	fm = bP
	cY = 154
	cZ = aw
	cW = ax
	fl = fm
	cX = cY
	hm = cZ
aK:
	if cW == 0 {
		goto f2
	}
	c0 = base.I32_wrap_i64(fl)
	kr = fl
f3:
	hn = c0 + 1
	fn = kr + 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0+(i+1)))))
	if 245 < uint32((c1-58)&255) {
		c0 = hn
		kr = fn
		goto f3
	}
	if c1&255 != 95 {
		ho = hn
		Z = fn
		ay = c1
		hp = hm
		goto aI
	}
	ax = 0
	fm = fn
	cY = 183
	cW = ax
	fl = fm
	cX = cY
	goto aK
f4:
	hl = 1
	goto aJ
e3:
	hi = bb & 255
	if hi == 95 {
		hj = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = hj
		hk = hj
		goto e4
	}
	if hi != 46 {
		ho = ba
		Z = bP
		ay = bb
		hp = aw
		goto aI
	}
	if aw != 156 {
		goto f4
	}
	hl = 0
	goto aJ
f2:
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	ax = 1
	cZ = cX
	cW = ax
	hm = cZ
	goto aK
fV:
	switch hr - 43 {
	case 0, 2:
	default:
		H = Z
		az = ay
		goto z
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(hq+2))))
	if uint32((nL-58)&255) < 246 {
		H = Z
		az = ay
		goto z
	}
	goto fW
fX:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto fY
f0:
	if c3&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto f1
	}
	H = fo
	az = c3
	goto z
cx:
	c7 = c5
	bc = 1
f5:
	j = c7 + gV
	d = u + 12
	bQ = 0
	aW = 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[102]))))
	switch nP {
	case 0:
		goto f6
	case 1:
		goto f7
	case 2, 27:
		J = aW
		goto s
	case 3:
		goto aL
	case 4, 5:
		goto f8
	case 6:
		goto f9
	case 7:
		goto ga
	case 8:
		goto gb
	case 9:
		goto gc
	case 10:
		goto gd
	case 11:
		goto ge
	case 12:
		goto gf
	case 13:
		goto gg
	case 14:
		goto gh
	case 15:
		goto gi
	case 16:
		goto gj
	case 17:
		goto gk
	case 18:
		goto gl
	case 19:
		goto gm
	case 20:
		goto gn
	case 21:
		goto gp
	case 22:
		goto gq
	case 23:
		goto gr
	case 24:
		goto gs
	case 25:
		goto gt
	case 26:
		goto gu
	default:
	case 29:
		goto gv
	case 30:
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
l:
	ad = 1
A:
	q = ad
f:
	dx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	switch dx - 22 {
	case 0:
		goto gx
	case 1:
		goto gy
	default:
	}
	if dx == 186 {
		goto ax
	}
	dy = dx
	bi = bc
aM:
	hZ = c7 + base.I32_wrap_i64(q)
	if 0 < bi {
		c7 = hZ
		bc = bi
		goto f5
	}
	dz = dy
	h0 = hZ
	goto cy
B:
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(aE&255)+uint32(_consts[100]))))
	if ov&70 == 0 {
		ad = K
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	dw = base.I32_wrap_i64(K) + j + 1
	kS = K
gz:
	kT = kS + 1
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(ow)+uint32(_consts[100]))))
	if ox&70 != 0 {
		dw = dw + 1
		kS = kT
		goto gz
	}
	ad = kT
	goto A
S:
	bg = 0
	bV = bQ
	bh = hA
	aB = hz
gA:
	if uint32((bh-58)&255) <= 245 {
		goto gB
	}
	hQ = aB
gC:
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(bg+(j+1)))))
	bg = bg + 1
	bV = bV + 1
	bh = ot
	aB = hQ
	goto gA
s:
	dn = j + base.I32_wrap_i64(J)
	kP = J - 1
gD:
	kQ = kP + 1
	or = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	os = int32(*(*uint8)(unsafe.Add(a, uint32(or)+uint32(_consts[100]))))
	if os&70 != 0 {
		dn = dn + 1
		kP = kQ
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	q = kQ
	goto f
aN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto l
gv:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	q = 0
	goto f
gw:
	op = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if op != 187 {
		J = aW
		goto s
	}
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if oq != 191 {
		J = aW
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	q = 3
	goto f
f6:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if on != 39 {
		J = aW
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	hM = j + 1
	kL = 1
gE:
	bU = kL + 1
	dk = hM + 1
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(hN)+uint32(_consts[100]))))
	if oo&8 != 0 {
		hM = dk
		kL = bU
		goto gE
	}
	if hN == 39 {
		goto gF
	}
gG:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	dl = dk
	fy = bU
gH:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if dm == 0 {
		goto aO
	}
	if dm == 39 {
		goto aO
	}
	dl = dl + 1
	fy = fy + 1
	goto gH
f7:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	od = int32(*(*uint8)(unsafe.Add(a, uint32(oc)+uint32(_consts[102]))))
	if 2 < uint32(od) {
		J = aW
		goto s
	}
	dg = j + 2
	kI = 1
gI:
	y = kI + 1
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+uint32(_consts[102]))))
	if uint32(oe) < 3 {
		dg = dg + 1
		kI = y
		goto gI
	}
	of = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+uint32(_consts[100]))))
	if of&70 != 0 {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	og = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(y)-1))))
	q1 = int64(*(*uint8)(unsafe.Add(a, uint32(og)+uint32(_consts[101]))))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	q2 = int64(*(*uint8)(unsafe.Add(a, uint32(hH)+uint32(_consts[101]))))
	q3 = base.I64_rem_s(y^(q1*3^q2<<2), int64(127))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(q3))+uint32(_consts[103]))))
	if hI != 0 {
		goto gK
	}
aP:
	q = y
	goto f
f8:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if hC == 0 {
		goto gL
	}
	hD = hC
	I = 1
	ab = bQ
gM:
	de = hD & 255
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(de)+uint32(_consts[100]))))
	if n9&70 != 0 {
		goto gN
	}
	if de != 40 {
		goto aQ
	}
	if ab <= 0 {
		goto aQ
	}
	df = j + base.I32_wrap_i64(I) + 1
	fu = I + 1
gO:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if be == 0 {
		goto gP
	}
	kE = fu + 1
	if be != 41 {
		goto gQ
	}
gR:
	if be == 41 {
		ad = kE
		goto A
	}
gP:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	q = fu
	goto f
f9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	dd = j + 1
	kC = bQ
gS:
	kD = kC + 1
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if 246 <= uint32((n8-58)&255) {
		dd = dd + 1
		kC = kD
		goto gS
	}
	ad = kD
	goto A
gT:
	dc = j + 1
	ft = 1
gU:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if hB == 0 {
		goto gV
	}
	kB = ft + 1
	if hB != 93 {
		dc = dc + 1
		ft = kB
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	q = kB
	goto f
aL:
	hz = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if hA != 48 {
		goto S
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if n4|32 != 120 {
		goto S
	}
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n5)+uint32(_consts[100]))))
	if n6&8 == 0 {
		goto S
	}
	da = j + 3
	fs = 3
gW:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[100]))))
	if n7&8 == 0 {
		goto gX
	}
gY:
	da = da + 1
	fs = fs + 1
	goto gW
gu:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 245 < uint32((n3-58)&255) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto l
gZ:
	if aA == 39 {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	q = bS
	goto f
aR:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	q = kA
	goto f
g1:
	fq = 1
	hx = hs
g2:
	if aA == hx&255 {
		goto g3
	}
	kz = fq
g4:
	fr = kz + 1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(fr)))))
	if hy != 0 {
		fq = fr
		hx = hy
		goto g2
	}
	kA = fr
	goto aR
gt:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto l
gs:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto l
gr:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto l
gd:
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if n1 != 124 {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	q = 2
	goto f
gi:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if n0 != 61 {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	q = 2
	goto f
gg:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch nZ - 61 {
	case 0:
		goto g7
	case 1:
		goto g8
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto l
gf:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch nY - 60 {
	case 0:
		goto g9
	case 1:
		goto ha
	case 2:
		goto hb
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto l
gh:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nX == 61 {
		goto hc
	}
	ky = 1
hd:
	q = ky
	goto f
gq:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto l
gj:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nV != 42 {
		goto aN
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if hu == 0 {
		goto aN
	}
	bd = j + 3
	bR = 3
	hv = hu
he:
	if hv&255 == 42 {
		goto hf
	}
hg:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if hw == 0 {
		kx = bR
		goto aS
	}
	bd = bd + 1
	bR = bR + 1
	hv = hw
	goto he
gp:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto l
gn:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto l
gm:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto l
gl:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto l
gk:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto l
ge:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch nS - 45 {
	case 0:
		goto hh
	default:
	case 17:
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto l
ga:
	c8 = j + 1
	ku = bQ
hj:
	kv = ku + 1
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	ht = 1
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(nQ)+uint32(_consts[100]))))
	if nR&ht != 0 {
		c8 = c8 + ht
		ku = kv
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	q = kv
	goto f
gb:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if hs != 0 {
		goto g1
	}
	kA = 1
	goto aR
gc:
	if aA != 93 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	q = 1
	goto f
hi:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if nU == 62 {
		goto hk
	}
	kw = 2
hl:
	q = kw
	goto f
hh:
	c9 = j + 2
	fp = 2
hm:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	switch nT {
	case 0, 10:
		goto hn
	default:
	}
	c9 = c9 + 1
	fp = fp + 1
	goto hm
hn:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	q = fp
	goto f
hk:
	kw = 3
	goto hl
aS:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	q = kx
	goto f
ho:
	kx = bR + 1
	goto aS
hf:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if nW == 47 {
		goto ho
	}
	goto hg
hc:
	ky = 2
	goto hd
g9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	q = 2
	goto f
hb:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	q = 2
	goto f
ha:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	q = 2
	goto f
g8:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	q = 2
	goto f
g7:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	q = 2
	goto f
g6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto l
g5:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto l
g3:
	bS = fq + 1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(bS)))))
	if n2 != aA {
		goto gZ
	}
	kz = bS
	goto g4
g0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	q = bS
	goto f
gX:
	if db != 95 {
		K = fs
		aE = db
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto gY
gV:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	q = ft
	goto f
aT:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	q = kH
	goto f
gL:
	kH = 1
	goto aT
hp:
	if fx != 0 {
		ad = bT
		goto A
	}
	kH = bT
	goto aT
T:
	goto hp
aU:
	fw = kG + 1
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(fw)))))
	if hF != 0 {
		hD = hF
		I = fw
		ab = fv
		goto gM
	}
	bT = fw
	fx = fv
	goto T
gN:
	kG = I
	fv = ab + 1
	goto aU
aQ:
	if de != 58 {
		bT = I
		fx = ab
		goto T
	}
	kF = I + 1
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(kF)))))
	if ob != 58 {
		bT = I
		fx = ab
		goto T
	}
	kG = kF
	fv = ab
	goto aU
gQ:
	hE = 1
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[100]))))
	if oa&hE == 0 {
		df = df + hE
		fu = kE
		goto gO
	}
	goto gR
gJ:
	J = y + 1
	goto s
aV:
	om = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[104]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = om
	goto aP
gK:
	hJ = hI
hq:
	bf = hJ & 255
	q4 = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[105]))))
	if y != q4 {
		goto I
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[106]))))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[107]))))
	if hH&223 != oh {
		goto I
	}
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[108]))))
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if oi != oj&223 {
		goto I
	}
	if y < 3 {
		goto aV
	}
	kJ = y - 2
	di = j + 2
	dj = dh + 23762786
hr:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if ok != ol&223 {
		goto I
	}
	hK = 1
	kK = kJ - 1
	if kK != 0 {
		kJ = kK
		di = di + hK
		dj = dj + hK
		goto hr
	}
	goto aV
I:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[109]))))
	if hL != 0 {
		hJ = hL
		goto hq
	}
	goto aP
aW:
	q = kO + kN
	goto f
gF:
	kM = 1
	if bU&kM == 0 {
		kN = bU
		kO = kM
		goto aW
	}
	goto gG
hs:
	kN = fy
	kO = base.I64_extend_i32_u(base.B2i32(dm != 0))
	goto aW
aO:
	goto hs
aX:
	if (aD|32)&255 != 101 {
		K = ac
		aE = aD
		goto B
	}
	hW = j + hU
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(hW+1))))
	if uint32((hX-58)&255) <= 245 {
		goto ht
	}
hu:
	if hV == 156 {
		goto hv
	}
hw:
	du = base.I32_wrap_i64(ac) + j + 2
	fC = ac + 2
hx:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if uint32((dv-58)&255) <= 245 {
		goto hy
	}
hz:
	du = du + 1
	fC = fC + 1
	goto hx
aY:
	aC = hR
	fA = bV
	dq = 154
	dr = aB
	do = aC
	fz = fA
	dp = dq
	hS = dr
aZ:
	if do == 0 {
		goto hA
	}
	ds = base.I32_wrap_i64(fz)
	kR = fz
hB:
	hT = ds + 1
	fB = kR + 1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds+(j+1)))))
	if 245 < uint32((dt-58)&255) {
		ds = hT
		kR = fB
		goto hB
	}
	if dt&255 != 95 {
		hU = hT
		ac = fB
		aD = dt
		hV = hS
		goto aX
	}
	aC = 0
	fA = fB
	dq = 183
	do = aC
	fz = fA
	dp = dq
	goto aZ
hC:
	hR = 1
	goto aY
gB:
	hO = bh & 255
	if hO == 95 {
		hP = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = hP
		hQ = hP
		goto gC
	}
	if hO != 46 {
		hU = bg
		ac = bV
		aD = bh
		hV = aB
		goto aX
	}
	if aB != 156 {
		goto hC
	}
	hR = 0
	goto aY
hA:
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	aC = 1
	dr = dp
	do = aC
	hS = dr
	goto aZ
ht:
	switch hX - 43 {
	case 0, 2:
	default:
		K = ac
		aE = aD
		goto B
	}
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(hW+2))))
	if uint32((ou-58)&255) < 246 {
		K = ac
		aE = aD
		goto B
	}
	goto hu
hv:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto hw
hy:
	if dv&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto hz
	}
	K = fC
	aE = dv
	goto B
gy:
	hY = 22
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = hY
	dy = hY
	bi = bc - 1
	goto aM
gx:
	dy = 22
	bi = bc + 1
	goto aM
cz:
	if dz != 186 {
		a6 = dA
		goto ae
	}
	goto ax
C:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(aJ&255)+uint32(_consts[100]))))
	if pe&70 == 0 {
		ag = O
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	dZ = base.I32_wrap_i64(O) + k + 1
	li = O
hD:
	lj = li + 1
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(pf)+uint32(_consts[100]))))
	if pg&70 != 0 {
		dZ = dZ + 1
		li = lj
		goto hD
	}
	ag = lj
	goto v
U:
	bn = 0
	b1 = bW
	bo = ia
	aG = h9
hE:
	if uint32((bo-58)&255) <= 245 {
		goto hF
	}
	ir = aG
hG:
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(bn+(k+1)))))
	bn = bn + 1
	b1 = b1 + 1
	bo = pc
	aG = ir
	goto hE
p:
	dQ = k + base.I32_wrap_i64(N)
	lf = N - 1
hH:
	lg = lf + 1
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(pa)+uint32(_consts[100]))))
	if pb&70 != 0 {
		dQ = dQ + 1
		lf = lg
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	r = lg
	goto c
a0:
	*(*int32)(unsafe.Add(a, uint32(e))) = 110
	goto i
cZ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	r = 0
	goto c
c0:
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if o8 != 187 {
		N = aX
		goto p
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if o9 != 191 {
		N = aX
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	r = 3
	goto c
cB:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if o6 != 39 {
		N = aX
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 155
	in = k + 1
	lb = 1
hI:
	b0 = lb + 1
	dN = in + 1
	io = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(io)+uint32(_consts[100]))))
	if o7&8 != 0 {
		in = dN
		lb = b0
		goto hI
	}
	if io == 39 {
		goto hJ
	}
hK:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	dO = dN
	fM = b0
hL:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if dP == 0 {
		goto a1
	}
	if dP == 39 {
		goto a1
	}
	dO = dO + 1
	fM = fM + 1
	goto hL
cC:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(oV)+uint32(_consts[102]))))
	if 2 < uint32(oW) {
		N = aX
		goto p
	}
	dJ = k + 2
	k8 = 1
hM:
	z = k8 + 1
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(ih)+uint32(_consts[102]))))
	if uint32(oX) < 3 {
		dJ = dJ + 1
		k8 = z
		goto hM
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(ih)+uint32(_consts[100]))))
	if oY&70 != 0 {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(z)-1))))
	q5 = int64(*(*uint8)(unsafe.Add(a, uint32(oZ)+uint32(_consts[101]))))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	q6 = int64(*(*uint8)(unsafe.Add(a, uint32(ii)+uint32(_consts[101]))))
	q7 = base.I64_rem_s(z^(q5*3^q6<<2), int64(127))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(q7))+uint32(_consts[103]))))
	if ij != 0 {
		goto hO
	}
a2:
	r = z
	goto c
cD:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ic == 0 {
		goto hP
	}
	id = ic
	L = 1
	ae = bW
hQ:
	dH = id & 255
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[100]))))
	if oS&70 != 0 {
		goto hR
	}
	if dH != 40 {
		goto a3
	}
	if ae <= 0 {
		goto a3
	}
	dI = k + base.I32_wrap_i64(L) + 1
	fI = L + 1
hS:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if bl == 0 {
		goto hT
	}
	k4 = fI + 1
	if bl != 41 {
		goto hU
	}
hV:
	if bl == 41 {
		ag = k4
		goto v
	}
hT:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	r = fI
	goto c
cE:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	dG = k + 1
	k2 = bW
hW:
	k3 = k2 + 1
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if 246 <= uint32((oR-58)&255) {
		dG = dG + 1
		k2 = k3
		goto hW
	}
	ag = k3
	goto v
hX:
	dF = k + 1
	fH = 1
hY:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if ib == 0 {
		goto hZ
	}
	k1 = fH + 1
	if ib != 93 {
		dF = dF + 1
		fH = k1
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	r = k1
	goto c
ag:
	h9 = 156
	*(*int32)(unsafe.Add(a, uint32(e))) = h9
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ia != 48 {
		goto U
	}
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oN|32 != 120 {
		goto U
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(oO)+uint32(_consts[100]))))
	if oP&8 == 0 {
		goto U
	}
	dD = k + 3
	fG = 3
h0:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+uint32(_consts[100]))))
	if oQ&8 == 0 {
		goto h1
	}
h2:
	dD = dD + 1
	fG = fG + 1
	goto h0
cY:
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 245 < uint32((oM-58)&255) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 142
	goto i
h3:
	if aF == 39 {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	r = bY
	goto c
a4:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	r = k0
	goto c
h5:
	fE = 1
	h7 = h2
h6:
	if aF == h7&255 {
		goto h7
	}
	kZ = fE
h8:
	fF = kZ + 1
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(fF)))))
	if h8 != 0 {
		fE = fF
		h7 = h8
		goto h6
	}
	k0 = fF
	goto a4
cX:
	*(*int32)(unsafe.Add(a, uint32(e))) = 115
	goto i
cW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 103
	goto i
cV:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25
	goto i
cI:
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oK != 124 {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 112
	r = 2
	goto c
cN:
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oJ != 61 {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	r = 2
	goto c
cL:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oI - 61 {
	case 0:
		goto ib
	case 1:
		goto ic
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 55
	goto i
cK:
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oH - 60 {
	case 0:
		goto id
	case 1:
		goto ie
	case 2:
		goto ig
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 57
	goto i
cM:
	*(*int32)(unsafe.Add(a, uint32(e))) = 54
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oG == 61 {
		goto ih
	}
	kY = 1
ii:
	r = kY
	goto c
cU:
	*(*int32)(unsafe.Add(a, uint32(e))) = 111
	goto i
cO:
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oE != 42 {
		goto a0
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if h4 == 0 {
		goto a0
	}
	bk = k + 3
	bX = 3
	h5 = h4
ij:
	if h5&255 == 42 {
		goto ik
	}
il:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if h6 == 0 {
		kX = bX
		goto a5
	}
	bk = bk + 1
	bX = bX + 1
	h5 = h6
	goto ij
cT:
	*(*int32)(unsafe.Add(a, uint32(e))) = 109
	goto i
cS:
	*(*int32)(unsafe.Add(a, uint32(e))) = 107
	goto i
cR:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto i
cQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 23
	goto i
cP:
	*(*int32)(unsafe.Add(a, uint32(e))) = 22
	goto i
cJ:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oB - 45 {
	case 0:
		goto im
	default:
	case 17:
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 108
	goto i
cF:
	dB = k + 1
	kU = bW
io:
	kV = kU + 1
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	h3 = 1
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(oz)+uint32(_consts[100]))))
	if oA&h3 != 0 {
		dB = dB + h3
		kU = kV
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	r = kV
	goto c
cG:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if h2 != 0 {
		goto h5
	}
	k0 = 1
	goto a4
cH:
	if aF != 93 {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	r = 1
	goto c
in:
	*(*int32)(unsafe.Add(a, uint32(e))) = 113
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if oD == 62 {
		goto ip
	}
	kW = 2
iq:
	r = kW
	goto c
im:
	dC = k + 2
	fD = 2
ir:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	switch oC {
	case 0, 10:
		goto is
	default:
	}
	dC = dC + 1
	fD = fD + 1
	goto ir
is:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	r = fD
	goto c
ip:
	kW = 3
	goto iq
a5:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	r = kX
	goto c
it:
	kX = bX + 1
	goto a5
ik:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if oF == 47 {
		goto it
	}
	goto il
ih:
	kY = 2
	goto ii
id:
	*(*int32)(unsafe.Add(a, uint32(e))) = 105
	r = 2
	goto c
ig:
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	r = 2
	goto c
ie:
	*(*int32)(unsafe.Add(a, uint32(e))) = 56
	r = 2
	goto c
ic:
	*(*int32)(unsafe.Add(a, uint32(e))) = 106
	r = 2
	goto c
ib:
	*(*int32)(unsafe.Add(a, uint32(e))) = 58
	r = 2
	goto c
ia:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	goto i
h9:
	*(*int32)(unsafe.Add(a, uint32(e))) = 104
	goto i
h7:
	bY = fE + 1
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(bY)))))
	if oL != aF {
		goto h3
	}
	kZ = bY
	goto h8
h4:
	*(*int32)(unsafe.Add(a, uint32(e))) = 118
	r = bY
	goto c
h1:
	if dE != 95 {
		O = fG
		aJ = dE
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 183
	goto h2
hZ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	r = fH
	goto c
a6:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	r = k7
	goto c
hP:
	k7 = 1
	goto a6
iu:
	if fL != 0 {
		ag = bZ
		goto v
	}
	k7 = bZ
	goto a6
V:
	goto iu
a7:
	fK = k6 + 1
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(fK)))))
	if ig != 0 {
		id = ig
		L = fK
		ae = fJ
		goto hQ
	}
	bZ = fK
	fL = fJ
	goto V
hR:
	k6 = L
	fJ = ae + 1
	goto a7
a3:
	if dH != 58 {
		bZ = L
		fL = ae
		goto V
	}
	k5 = L + 1
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(k5)))))
	if oU != 58 {
		bZ = L
		fL = ae
		goto V
	}
	k6 = k5
	fJ = ae
	goto a7
hU:
	ie = 1
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[100]))))
	if oT&ie == 0 {
		dI = dI + ie
		fI = k4
		goto hS
	}
	goto hV
hN:
	N = z + 1
	goto p
a8:
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[104]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = o5
	goto a2
hO:
	ik = ij
iv:
	bm = ik & 255
	q8 = int64(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[105]))))
	if z != q8 {
		goto J
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<1)+uint32(_consts[106]))))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+uint32(_consts[107]))))
	if ii&223 != o0 {
		goto J
	}
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+uint32(_consts[108]))))
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if o1 != o2&223 {
		goto J
	}
	if z < 3 {
		goto a8
	}
	k9 = z - 2
	dL = k + 2
	dM = dK + 23762786
iw:
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if o3 != o4&223 {
		goto J
	}
	il = 1
	la = k9 - 1
	if la != 0 {
		k9 = la
		dL = dL + il
		dM = dM + il
		goto iw
	}
	goto a8
J:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[109]))))
	if im != 0 {
		ik = im
		goto iv
	}
	goto a2
a9:
	r = le + ld
	goto c
hJ:
	lc = 1
	if b0&lc == 0 {
		ld = b0
		le = lc
		goto a9
	}
	goto hK
ix:
	ld = fM
	le = base.I64_extend_i32_u(base.B2i32(dP != 0))
	goto a9
a1:
	goto ix
ba:
	if (aI|32)&255 != 101 {
		O = af
		aJ = aI
		goto C
	}
	ix = k + iv
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(ix+1))))
	if uint32((iy-58)&255) <= 245 {
		goto iy
	}
iz:
	if iw == 156 {
		goto iA
	}
iB:
	dX = base.I32_wrap_i64(af) + k + 2
	fQ = af + 2
iC:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if uint32((dY-58)&255) <= 245 {
		goto iD
	}
iE:
	dX = dX + 1
	fQ = fQ + 1
	goto iC
bb:
	aH = is
	fO = b1
	dT = 154
	dU = aG
	dR = aH
	fN = fO
	dS = dT
	it = dU
bc:
	if dR == 0 {
		goto iF
	}
	dV = base.I32_wrap_i64(fN)
	lh = fN
iG:
	iu = dV + 1
	fP = lh + 1
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV+(k+1)))))
	if 245 < uint32((dW-58)&255) {
		dV = iu
		lh = fP
		goto iG
	}
	if dW&255 != 95 {
		iv = iu
		af = fP
		aI = dW
		iw = it
		goto ba
	}
	aH = 0
	fO = fP
	dT = 183
	dR = aH
	fN = fO
	dS = dT
	goto bc
iH:
	is = 1
	goto bb
hF:
	ip = bo & 255
	if ip == 95 {
		iq = 183
		*(*int32)(unsafe.Add(a, uint32(e))) = iq
		ir = iq
		goto hG
	}
	if ip != 46 {
		iv = bn
		af = b1
		aI = bo
		iw = aG
		goto ba
	}
	if aG != 156 {
		goto iH
	}
	is = 0
	goto bb
iF:
	*(*int32)(unsafe.Add(a, uint32(e))) = dS
	aH = 1
	dU = dS
	dR = aH
	it = dU
	goto bc
iy:
	switch iy - 43 {
	case 0, 2:
	default:
		O = af
		aJ = aI
		goto C
	}
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(ix+2))))
	if uint32((pd-58)&255) < 246 {
		O = af
		aJ = aI
		goto C
	}
	goto iz
iA:
	*(*int32)(unsafe.Add(a, uint32(e))) = 154
	goto iB
iD:
	if dY&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 183
		goto iE
	}
	O = fQ
	aJ = dY
	goto C
D:
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(aO&255)+uint32(_consts[100]))))
	if pY&70 == 0 {
		aj = R
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	eq = base.I32_wrap_i64(R) + l + 1
	lI = R
iI:
	lJ = lI + 1
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(pZ)+uint32(_consts[100]))))
	if p0&70 != 0 {
		eq = eq + 1
		lI = lJ
		goto iI
	}
	aj = lJ
	goto w
W:
	bs = 0
	b7 = b2
	bt = iJ
	aL = iI
iJ:
	if uint32((bt-58)&255) <= 245 {
		goto iK
	}
	iZ = aL
iL:
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(bs+(l+1)))))
	bs = bs + 1
	b7 = b7 + 1
	bt = pW
	aL = iZ
	goto iJ
q:
	eh = l + base.I32_wrap_i64(Q)
	lF = Q - 1
iM:
	lG = lF + 1
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(pU)+uint32(_consts[100]))))
	if pV&70 != 0 {
		eh = eh + 1
		lF = lG
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	s = lG
	goto d
bd:
	*(*int32)(unsafe.Add(a, uint32(f))) = 110
	goto j
dq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	s = 0
	goto d
dr:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pS != 187 {
		Q = aY
		goto q
	}
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if pT != 191 {
		Q = aY
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	s = 3
	goto d
c2:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pQ != 39 {
		Q = aY
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 155
	iV = l + 1
	lB = 1
iN:
	b6 = lB + 1
	ee = iV + 1
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(iW)+uint32(_consts[100]))))
	if pR&8 != 0 {
		iV = ee
		lB = b6
		goto iN
	}
	if iW == 39 {
		goto iO
	}
iP:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	ef = ee
	f0 = b6
iQ:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if eg == 0 {
		goto be
	}
	if eg == 39 {
		goto be
	}
	ef = ef + 1
	f0 = f0 + 1
	goto iQ
c3:
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(pF)+uint32(_consts[102]))))
	if 2 < uint32(pG) {
		Q = aY
		goto q
	}
	ea = l + 2
	ly = 1
iR:
	A = ly + 1
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+uint32(_consts[102]))))
	if uint32(pH) < 3 {
		ea = ea + 1
		ly = A
		goto iR
	}
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+uint32(_consts[100]))))
	if pI&70 != 0 {
		goto iS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(A)-1))))
	q9 = int64(*(*uint8)(unsafe.Add(a, uint32(pJ)+uint32(_consts[101]))))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ra = int64(*(*uint8)(unsafe.Add(a, uint32(iQ)+uint32(_consts[101]))))
	rb = base.I64_rem_s(A^(q9*3^ra<<2), int64(127))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rb))+uint32(_consts[103]))))
	if iR != 0 {
		goto iT
	}
bf:
	s = A
	goto d
c4:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if iL == 0 {
		goto iU
	}
	iM = iL
	P = 1
	ah = b2
iV:
	d8 = iM & 255
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(d8)+uint32(_consts[100]))))
	if pC&70 != 0 {
		goto iW
	}
	if d8 != 40 {
		goto bg
	}
	if ah <= 0 {
		goto bg
	}
	d9 = l + base.I32_wrap_i64(P) + 1
	fW = P + 1
iX:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if bq == 0 {
		goto iY
	}
	lu = fW + 1
	if bq != 41 {
		goto iZ
	}
i0:
	if bq == 41 {
		aj = lu
		goto w
	}
iY:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	s = fW
	goto d
c5:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	d7 = l + 1
	ls = b2
i1:
	lt = ls + 1
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if 246 <= uint32((pB-58)&255) {
		d7 = d7 + 1
		ls = lt
		goto i1
	}
	aj = lt
	goto w
i2:
	d6 = l + 1
	fV = 1
i3:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if iK == 0 {
		goto i4
	}
	lr = fV + 1
	if iK != 93 {
		d6 = d6 + 1
		fV = lr
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	s = lr
	goto d
ah:
	iI = 156
	*(*int32)(unsafe.Add(a, uint32(f))) = iI
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if iJ != 48 {
		goto W
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if px|32 != 120 {
		goto W
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(py)+uint32(_consts[100]))))
	if pz&8 == 0 {
		goto W
	}
	d4 = l + 3
	fU = 3
i5:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+uint32(_consts[100]))))
	if pA&8 == 0 {
		goto i6
	}
i7:
	d4 = d4 + 1
	fU = fU + 1
	goto i5
dp:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if 245 < uint32((pw-58)&255) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 142
	goto j
i8:
	if aK == 39 {
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	s = b4
	goto d
bh:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	s = lq
	goto d
ja:
	fS = 1
	iG = iB
jb:
	if aK == iG&255 {
		goto jc
	}
	lp = fS
jd:
	fT = lp + 1
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(fT)))))
	if iH != 0 {
		fS = fT
		iG = iH
		goto jb
	}
	lq = fT
	goto bh
do:
	*(*int32)(unsafe.Add(a, uint32(f))) = 115
	goto j
dn:
	*(*int32)(unsafe.Add(a, uint32(f))) = 103
	goto j
dm:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25
	goto j
c9:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pu != 124 {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 112
	s = 2
	goto d
de:
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pt != 61 {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	s = 2
	goto d
dc:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch ps - 61 {
	case 0:
		goto jg
	case 1:
		goto jh
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 55
	goto j
db:
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch pr - 60 {
	case 0:
		goto ji
	case 1:
		goto jj
	case 2:
		goto jk
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 57
	goto j
dd:
	*(*int32)(unsafe.Add(a, uint32(f))) = 54
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pq == 61 {
		goto jl
	}
	lo = 1
jm:
	s = lo
	goto d
dl:
	*(*int32)(unsafe.Add(a, uint32(f))) = 111
	goto j
df:
	po = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if po != 42 {
		goto bd
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if iD == 0 {
		goto bd
	}
	bp = l + 3
	b3 = 3
	iE = iD
jn:
	if iE&255 == 42 {
		goto jo
	}
jp:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if iF == 0 {
		ln = b3
		goto bi
	}
	bp = bp + 1
	b3 = b3 + 1
	iE = iF
	goto jn
dk:
	*(*int32)(unsafe.Add(a, uint32(f))) = 109
	goto j
dj:
	*(*int32)(unsafe.Add(a, uint32(f))) = 107
	goto j
di:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto j
dh:
	*(*int32)(unsafe.Add(a, uint32(f))) = 23
	goto j
dg:
	*(*int32)(unsafe.Add(a, uint32(f))) = 22
	goto j
da:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch pl - 45 {
	case 0:
		goto jq
	default:
	case 17:
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 108
	goto j
c6:
	d2 = l + 1
	lk = b2
js:
	ll = lk + 1
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	iC = 1
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(pj)+uint32(_consts[100]))))
	if pk&iC != 0 {
		d2 = d2 + iC
		lk = ll
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	s = ll
	goto d
c7:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if iB != 0 {
		goto ja
	}
	lq = 1
	goto bh
c8:
	if aK != 93 {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	s = 1
	goto d
jr:
	*(*int32)(unsafe.Add(a, uint32(f))) = 113
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if pn == 62 {
		goto jt
	}
	lm = 2
ju:
	s = lm
	goto d
jq:
	d3 = l + 2
	fR = 2
jv:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	switch pm {
	case 0, 10:
		goto jw
	default:
	}
	d3 = d3 + 1
	fR = fR + 1
	goto jv
jw:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	s = fR
	goto d
jt:
	lm = 3
	goto ju
bi:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	s = ln
	goto d
jx:
	ln = b3 + 1
	goto bi
jo:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if pp == 47 {
		goto jx
	}
	goto jp
jl:
	lo = 2
	goto jm
ji:
	*(*int32)(unsafe.Add(a, uint32(f))) = 105
	s = 2
	goto d
jk:
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	s = 2
	goto d
jj:
	*(*int32)(unsafe.Add(a, uint32(f))) = 56
	s = 2
	goto d
jh:
	*(*int32)(unsafe.Add(a, uint32(f))) = 106
	s = 2
	goto d
jg:
	*(*int32)(unsafe.Add(a, uint32(f))) = 58
	s = 2
	goto d
jf:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	goto j
je:
	*(*int32)(unsafe.Add(a, uint32(f))) = 104
	goto j
jc:
	b4 = fS + 1
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(b4)))))
	if pv != aK {
		goto i8
	}
	lp = b4
	goto jd
i9:
	*(*int32)(unsafe.Add(a, uint32(f))) = 118
	s = b4
	goto d
i6:
	if d5 != 95 {
		R = fU
		aO = d5
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 183
	goto i7
i4:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	s = fV
	goto d
bj:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	s = lx
	goto d
iU:
	lx = 1
	goto bj
jy:
	if fZ != 0 {
		aj = b5
		goto w
	}
	lx = b5
	goto bj
X:
	goto jy
bk:
	fY = lw + 1
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(fY)))))
	if iO != 0 {
		iM = iO
		P = fY
		ah = fX
		goto iV
	}
	b5 = fY
	fZ = fX
	goto X
iW:
	lw = P
	fX = ah + 1
	goto bk
bg:
	if d8 != 58 {
		b5 = P
		fZ = ah
		goto X
	}
	lv = P + 1
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(lv)))))
	if pE != 58 {
		b5 = P
		fZ = ah
		goto X
	}
	lw = lv
	fX = ah
	goto bk
iZ:
	iN = 1
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[100]))))
	if pD&iN == 0 {
		d9 = d9 + iN
		fW = lu
		goto iX
	}
	goto i0
iS:
	Q = A + 1
	goto q
bl:
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[104]))))
	*(*int32)(unsafe.Add(a, uint32(f))) = pP
	goto bf
iT:
	iS = iR
jz:
	br = iS & 255
	rc = int64(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[105]))))
	if A != rc {
		goto K
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[106]))))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+uint32(_consts[107]))))
	if iQ&223 != pK {
		goto K
	}
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+uint32(_consts[108]))))
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pL != pM&223 {
		goto K
	}
	if A < 3 {
		goto bl
	}
	lz = A - 2
	ec = l + 2
	ed = eb + 23762786
jA:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if pN != pO&223 {
		goto K
	}
	iT = 1
	lA = lz - 1
	if lA != 0 {
		lz = lA
		ec = ec + iT
		ed = ed + iT
		goto jA
	}
	goto bl
K:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[109]))))
	if iU != 0 {
		iS = iU
		goto jz
	}
	goto bf
bm:
	s = lE + lD
	goto d
iO:
	lC = 1
	if b6&lC == 0 {
		lD = b6
		lE = lC
		goto bm
	}
	goto iP
jB:
	lD = f0
	lE = base.I64_extend_i32_u(base.B2i32(eg != 0))
	goto bm
be:
	goto jB
bn:
	if (aN|32)&255 != 101 {
		R = ai
		aO = aN
		goto D
	}
	i5 = l + i3
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(i5+1))))
	if uint32((i6-58)&255) <= 245 {
		goto jC
	}
jD:
	if i4 == 156 {
		goto jE
	}
jF:
	eo = base.I32_wrap_i64(ai) + l + 2
	f4 = ai + 2
jG:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if uint32((ep-58)&255) <= 245 {
		goto jH
	}
jI:
	eo = eo + 1
	f4 = f4 + 1
	goto jG
bo:
	aM = i0
	f2 = b7
	ek = 154
	el = aL
	ei = aM
	f1 = f2
	ej = ek
	i1 = el
bp:
	if ei == 0 {
		goto jJ
	}
	em = base.I32_wrap_i64(f1)
	lH = f1
jK:
	i2 = em + 1
	f3 = lH + 1
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+(l+1)))))
	if 245 < uint32((en-58)&255) {
		em = i2
		lH = f3
		goto jK
	}
	if en&255 != 95 {
		i3 = i2
		ai = f3
		aN = en
		i4 = i1
		goto bn
	}
	aM = 0
	f2 = f3
	ek = 183
	ei = aM
	f1 = f2
	ej = ek
	goto bp
jL:
	i0 = 1
	goto bo
iK:
	iX = bt & 255
	if iX == 95 {
		iY = 183
		*(*int32)(unsafe.Add(a, uint32(f))) = iY
		iZ = iY
		goto iL
	}
	if iX != 46 {
		i3 = bs
		ai = b7
		aN = bt
		i4 = aL
		goto bn
	}
	if aL != 156 {
		goto jL
	}
	i0 = 0
	goto bo
jJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = ej
	aM = 1
	el = ej
	ei = aM
	i1 = el
	goto bp
jC:
	switch i6 - 43 {
	case 0, 2:
	default:
		R = ai
		aO = aN
		goto D
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(i5+2))))
	if uint32((pX-58)&255) < 246 {
		R = ai
		aO = aN
		goto D
	}
	goto jD
jE:
	*(*int32)(unsafe.Add(a, uint32(f))) = 154
	goto jF
jH:
	if ep&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 183
		goto jI
	}
	R = f4
	aO = ep
	goto D
jM:
	eV = eU
	eW = eT
	goto ai
E:
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(aT&255)+uint32(_consts[100]))))
	if qH&70 == 0 {
		am = U
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	eS = base.I32_wrap_i64(U) + n + 1
	mb = U
jN:
	mc = mb + 1
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI)+uint32(_consts[100]))))
	if qJ&70 != 0 {
		eS = eS + 1
		mb = mc
		goto jN
	}
	am = mc
	goto x
Y:
	by = 0
	cd = b8
	bz = jf
	aQ = je
jO:
	if uint32((bz-58)&255) <= 245 {
		goto jP
	}
	jv = aQ
jQ:
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(by+(n+1)))))
	by = by + 1
	cd = cd + 1
	bz = qF
	aQ = jv
	goto jO
r:
	eJ = n + base.I32_wrap_i64(T)
	l8 = T - 1
jR:
	l9 = l8 + 1
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(qD)+uint32(_consts[100]))))
	if qE&70 != 0 {
		eJ = eJ + 1
		l8 = l9
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	t = l9
	goto e
bq:
	*(*int32)(unsafe.Add(a, uint32(g))) = 110
	goto k
dR:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	t = 0
	goto e
dS:
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qB != 187 {
		T = aZ
		goto r
	}
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if qC != 191 {
		T = aZ
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	t = 3
	goto e
dt:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qz != 39 {
		T = aZ
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 155
	jr = n + 1
	l4 = 1
jS:
	cc = l4 + 1
	eG = jr + 1
	js = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(js)+uint32(_consts[100]))))
	if qA&8 != 0 {
		jr = eG
		l4 = cc
		goto jS
	}
	if js == 39 {
		goto jT
	}
jU:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	eH = eG
	ge = cc
jV:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if eI == 0 {
		goto br
	}
	if eI == 39 {
		goto br
	}
	eH = eH + 1
	ge = ge + 1
	goto jV
du:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(qo)+uint32(_consts[102]))))
	if 2 < uint32(qp) {
		T = aZ
		goto r
	}
	eC = n + 2
	lY = 1
jW:
	B = lY + 1
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+uint32(_consts[102]))))
	if uint32(qq) < 3 {
		eC = eC + 1
		lY = B
		goto jW
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+uint32(_consts[100]))))
	if qr&70 != 0 {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(B)-1))))
	rd = int64(*(*uint8)(unsafe.Add(a, uint32(qs)+uint32(_consts[101]))))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	re = int64(*(*uint8)(unsafe.Add(a, uint32(jm)+uint32(_consts[101]))))
	rf = base.I64_rem_s(B^(rd*3^re<<2), int64(127))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rf))+uint32(_consts[103]))))
	if jn != 0 {
		goto jY
	}
bs:
	t = B
	goto e
dv:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if jh == 0 {
		goto jZ
	}
	ji = jh
	S = 1
	ak = b8
j0:
	eA = ji & 255
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[100]))))
	if ql&70 != 0 {
		goto j1
	}
	if eA != 40 {
		goto bt
	}
	if ak <= 0 {
		goto bt
	}
	eB = n + base.I32_wrap_i64(S) + 1
	ga = S + 1
j2:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if bw == 0 {
		goto j3
	}
	lU = ga + 1
	if bw != 41 {
		goto j4
	}
j5:
	if bw == 41 {
		am = lU
		goto x
	}
j3:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	t = ga
	goto e
dw:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	ez = n + 1
	lS = b8
j6:
	lT = lS + 1
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if 246 <= uint32((qk-58)&255) {
		ez = ez + 1
		lS = lT
		goto j6
	}
	am = lT
	goto x
j7:
	ey = n + 1
	f9 = 1
j8:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	if jg == 0 {
		goto j9
	}
	lR = f9 + 1
	if jg != 93 {
		ey = ey + 1
		f9 = lR
		goto j8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	t = lR
	goto e
aj:
	je = 156
	*(*int32)(unsafe.Add(a, uint32(g))) = je
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if jf != 48 {
		goto Y
	}
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qg|32 != 120 {
		goto Y
	}
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(qh)+uint32(_consts[100]))))
	if qi&8 == 0 {
		goto Y
	}
	ew = n + 3
	f8 = 3
ka:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+uint32(_consts[100]))))
	if qj&8 == 0 {
		goto kb
	}
kc:
	ew = ew + 1
	f8 = f8 + 1
	goto ka
dQ:
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if 245 < uint32((qf-58)&255) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 142
	goto k
kd:
	if aP == 39 {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	t = ca
	goto e
bu:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	t = lQ
	goto e
kf:
	f6 = 1
	jc = i7
kg:
	if aP == jc&255 {
		goto kh
	}
	lP = f6
ki:
	f7 = lP + 1
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(f7)))))
	if jd != 0 {
		f6 = f7
		jc = jd
		goto kg
	}
	lQ = f7
	goto bu
dP:
	*(*int32)(unsafe.Add(a, uint32(g))) = 115
	goto k
dO:
	*(*int32)(unsafe.Add(a, uint32(g))) = 103
	goto k
dN:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25
	goto k
dA:
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qd != 124 {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 112
	t = 2
	goto e
dF:
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qc != 61 {
		goto kk
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	t = 2
	goto e
dD:
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch qb - 61 {
	case 0:
		goto kl
	case 1:
		goto km
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 55
	goto k
dC:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch qa - 60 {
	case 0:
		goto kn
	case 1:
		goto ko
	case 2:
		goto kp
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 57
	goto k
dE:
	*(*int32)(unsafe.Add(a, uint32(g))) = 54
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if p9 == 61 {
		goto kq
	}
	lO = 1
kr:
	t = lO
	goto e
dM:
	*(*int32)(unsafe.Add(a, uint32(g))) = 111
	goto k
dG:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if p7 != 42 {
		goto bq
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if i9 == 0 {
		goto bq
	}
	bv = n + 3
	b9 = 3
	ja = i9
ks:
	if ja&255 == 42 {
		goto kt
	}
ku:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if jb == 0 {
		lN = b9
		goto bv
	}
	bv = bv + 1
	b9 = b9 + 1
	ja = jb
	goto ks
dL:
	*(*int32)(unsafe.Add(a, uint32(g))) = 109
	goto k
dK:
	*(*int32)(unsafe.Add(a, uint32(g))) = 107
	goto k
dJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto k
dI:
	*(*int32)(unsafe.Add(a, uint32(g))) = 23
	goto k
dH:
	*(*int32)(unsafe.Add(a, uint32(g))) = 22
	goto k
dB:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch p4 - 45 {
	case 0:
		goto kv
	default:
	case 17:
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 108
	goto k
dx:
	eu = n + 1
	lK = b8
kx:
	lL = lK + 1
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	i8 = 1
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(p2)+uint32(_consts[100]))))
	if p3&i8 != 0 {
		eu = eu + i8
		lK = lL
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	t = lL
	goto e
dy:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if i7 != 0 {
		goto kf
	}
	lQ = 1
	goto bu
dz:
	if aP != 93 {
		goto j7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	t = 1
	goto e
kw:
	*(*int32)(unsafe.Add(a, uint32(g))) = 113
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if p6 == 62 {
		goto ky
	}
	lM = 2
kz:
	t = lM
	goto e
kv:
	ev = n + 2
	f5 = 2
kA:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	switch p5 {
	case 0, 10:
		goto kB
	default:
	}
	ev = ev + 1
	f5 = f5 + 1
	goto kA
kB:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	t = f5
	goto e
ky:
	lM = 3
	goto kz
bv:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	t = lN
	goto e
kC:
	lN = b9 + 1
	goto bv
kt:
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if p8 == 47 {
		goto kC
	}
	goto ku
kq:
	lO = 2
	goto kr
kn:
	*(*int32)(unsafe.Add(a, uint32(g))) = 105
	t = 2
	goto e
kp:
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	t = 2
	goto e
ko:
	*(*int32)(unsafe.Add(a, uint32(g))) = 56
	t = 2
	goto e
km:
	*(*int32)(unsafe.Add(a, uint32(g))) = 106
	t = 2
	goto e
kl:
	*(*int32)(unsafe.Add(a, uint32(g))) = 58
	t = 2
	goto e
kk:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	goto k
kj:
	*(*int32)(unsafe.Add(a, uint32(g))) = 104
	goto k
kh:
	ca = f6 + 1
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(ca)))))
	if qe != aP {
		goto kd
	}
	lP = ca
	goto ki
ke:
	*(*int32)(unsafe.Add(a, uint32(g))) = 118
	t = ca
	goto e
kb:
	if ex != 95 {
		U = f8
		aT = ex
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 183
	goto kc
j9:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	t = f9
	goto e
bw:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	t = lX
	goto e
jZ:
	lX = 1
	goto bw
kD:
	if gd != 0 {
		am = cb
		goto x
	}
	lX = cb
	goto bw
Z:
	goto kD
bx:
	gc = lW + 1
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(gc)))))
	if jk != 0 {
		ji = jk
		S = gc
		ak = gb
		goto j0
	}
	cb = gc
	gd = gb
	goto Z
j1:
	lW = S
	gb = ak + 1
	goto bx
bt:
	if eA != 58 {
		cb = S
		gd = ak
		goto Z
	}
	lV = S + 1
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(lV)))))
	if qn != 58 {
		cb = S
		gd = ak
		goto Z
	}
	lW = lV
	gb = ak
	goto bx
j4:
	jj = 1
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[100]))))
	if qm&jj == 0 {
		eB = eB + jj
		ga = lU
		goto j2
	}
	goto j5
jX:
	T = B + 1
	goto r
by:
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[104]))))
	*(*int32)(unsafe.Add(a, uint32(g))) = qy
	goto bs
jY:
	jo = jn
kE:
	bx = jo & 255
	rg = int64(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[105]))))
	if B != rg {
		goto L
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[106]))))
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[107]))))
	if jm&223 != qt {
		goto L
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[108]))))
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qu != qv&223 {
		goto L
	}
	if B < 3 {
		goto by
	}
	lZ = B - 2
	eE = n + 2
	eF = eD + 23762786
kF:
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	if qw != qx&223 {
		goto L
	}
	jp = 1
	l3 = lZ - 1
	if l3 != 0 {
		lZ = l3
		eE = eE + jp
		eF = eF + jp
		goto kF
	}
	goto by
L:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[109]))))
	if jq != 0 {
		jo = jq
		goto kE
	}
	goto bs
bz:
	t = l7 + l6
	goto e
jT:
	l5 = 1
	if cc&l5 == 0 {
		l6 = cc
		l7 = l5
		goto bz
	}
	goto jU
kG:
	l6 = ge
	l7 = base.I64_extend_i32_u(base.B2i32(eI != 0))
	goto bz
br:
	goto kG
bA:
	if (aS|32)&255 != 101 {
		U = al
		aT = aS
		goto E
	}
	jB = n + jz
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB+1))))
	if uint32((jC-58)&255) <= 245 {
		goto kH
	}
kI:
	if jA == 156 {
		goto kJ
	}
kK:
	eQ = base.I32_wrap_i64(al) + n + 2
	gi = al + 2
kL:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if uint32((eR-58)&255) <= 245 {
		goto kM
	}
kN:
	eQ = eQ + 1
	gi = gi + 1
	goto kL
bB:
	aR = jw
	gg = cd
	eM = 154
	eN = aQ
	eK = aR
	gf = gg
	eL = eM
	jx = eN
bC:
	if eK == 0 {
		goto kO
	}
	eO = base.I32_wrap_i64(gf)
	ma = gf
kP:
	jy = eO + 1
	gh = ma + 1
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO+(n+1)))))
	if 245 < uint32((eP-58)&255) {
		eO = jy
		ma = gh
		goto kP
	}
	if eP&255 != 95 {
		jz = jy
		al = gh
		aS = eP
		jA = jx
		goto bA
	}
	aR = 0
	gg = gh
	eM = 183
	eK = aR
	gf = gg
	eL = eM
	goto bC
kQ:
	jw = 1
	goto bB
jP:
	jt = bz & 255
	if jt == 95 {
		ju = 183
		*(*int32)(unsafe.Add(a, uint32(g))) = ju
		jv = ju
		goto jQ
	}
	if jt != 46 {
		jz = by
		al = cd
		aS = bz
		jA = aQ
		goto bA
	}
	if aQ != 156 {
		goto kQ
	}
	jw = 0
	goto bB
kO:
	*(*int32)(unsafe.Add(a, uint32(g))) = eL
	aR = 1
	eN = eL
	eK = aR
	jx = eN
	goto bC
kH:
	switch jC - 43 {
	case 0, 2:
	default:
		U = al
		aT = aS
		goto E
	}
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(jB+2))))
	if uint32((qG-58)&255) < 246 {
		U = al
		aT = aS
		goto E
	}
	goto kI
kJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 154
	goto kK
kM:
	if eR&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 183
		goto kN
	}
	U = gi
	aT = eR
	goto E
N:
	if 0 < bB {
		et = eT
		bu = bB
		goto ds
	}
	goto jM
dU:
	jD = 22
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = jD
	eU = jD
	bB = bu - 1
	goto N
dT:
	eU = 22
	bB = bu + 1
	goto N
e0:
	Fn19920(m, bD, 0)
	a = m.M
	qQ = m.ExcPending
	if qQ != 0 {
		goto F
	}
	goto m
	goto m
}
func Fn21235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, u, W, X, f, b, v, p, w, Y, x, y, Z, aa, q, z int32
	var i, j, ab, ac, ad, c, k, ae, af, ag, A, ah, r, s, B, ai int32
	var aj, l, ak, al, am, an, n, C, ao, ap, D, E, aq, ar, as, F int32
	var G, at, au, d, av, aw, t, ax, ay, az, H, I, e, J, K, aA int32
	var L, N, aB, g, O, aC, P, Q, R, aD, aE, aF, S, aG, h, aH int32
	var aI, aJ, T int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, U, V, aT, aU, aV, aW, aX int64
	var aY, aZ, a0 int64
	_ = aI
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if o != 0 {
		f = l0 + 40
		goto d
	}
	u = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if W == u {
		f = u
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = X
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 0
	p = l0 + (v-o)<<2 + 68
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if w == v {
		goto g
	}
	q = w
h:
	z = 0
	if f == z {
		h = z
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	j = *(*int32)(unsafe.Add(a, uint32(q)+24))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if uint32(ab<<8|ac) <= uint32(i) {
		h = 4
		goto c
	}
	if l2 == 0 {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if l2 <= A {
		goto j
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if an == 0 {
		goto k
	}
	H = A
l:
	I = 23766712
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
		g = I
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if J == 0 {
		goto f
	}
	K = l2 - H + 1
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	if uint32(aA) <= uint32(K) {
		goto f
	}
	g = J + K*40
e:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if O&8192 != 0 {
		goto m
	}
n:
	if e != 0 {
		goto o
	}
p:
	Fn20006(m, l1, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	h = 0
c:
	return h
q:
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	aI = Fn19907(m, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if t != 101 {
		goto r
	}
	T = 0
s:
	return T
g:
	if o != 1 {
		goto t
	}
	x = l0 + 48
u:
	aK = *(*int64)(unsafe.Add(a, uint32(x)))
	y = Fn21229(m, b, aK, 0, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if y != 0 {
		h = y
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aa
	goto h
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = Y + 8
	goto u
a:
	return 0
i:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	c = j + ad*i
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	U = aL<<48 | aM<<56 | aN<<40 | aO<<32 | aP<<24 | aQ<<16 | aR<<8 + aS
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if ae&144 == 0 {
		ag = 4
		*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(ag)
		*(*int64)(unsafe.Add(a, uint32(k))) = U
		goto b
	}
	Fn19920(m, k, U)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
j:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	r = 8
	s = *(*int32)(unsafe.Add(a, uint32(j+ah*i+l2<<2+r)))
	B = int32(uint32((s^base.I32_rotr(s, int32(16)))&-16711936)>>(uint(r)%32)) ^ base.I32_rotr(s, r)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	if ai == 0 {
		goto v
	}
	V = base.I64_extend_i32_s(B)
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if ak&144 != 0 {
		goto w
	}
	am = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(l))) = V
	goto b
v:
	Fn19999(m, l1, base.F64_promote_f32(base.F32_reinterpret_i32(B)))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
w:
	Fn19920(m, l, V)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
k:
	n = l0 + 36
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if C != 0 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	D = 0
	E = Fn19904(m, ao, ap, -1, 128, D, n, D)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if E != 0 {
		h = E
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	F = ar
	G = as
y:
	at = *(*int32)(unsafe.Add(a, uint32(q)+24))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	d = at + F*au
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	Fn20028(m, G, 1, aT<<48|aU<<56|aV<<40|aW<<32|aX<<24|aY<<16|aZ<<8+a0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	t = Fn19905(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if t != 100 {
		goto q
	}
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	H = az
	goto l
x:
	F = i
	G = C
	goto y
f:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = 25
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = N
	Fn19925(m, L, N)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	g = I
	goto e
m:
	aC = O&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aC)
	goto n
o:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if Q == 0 {
		goto z
	}
A:
	aE = Fn19916(m, P, Q)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	S = aE
B:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = S
	goto p
z:
	R = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if aD == R {
		S = R
		goto B
	}
	goto A
r:
	T = t
	goto s
}
func Fn21500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, T, e, y, z, h, U, l, r, A, s, V, B, C, f, t int32
	var n, u, D, E, F, G, i, c, W, X, Y, b, Z, j, H, aa int32
	var ab, I, k, J, ac, g, K, L, o, N, ad, O, ae, P, p, v int32
	var Q, af, R, ag, ah, ai, aj, d, ak, S, al, am, an, ao, w, ap int32
	var aq, ar, as, x int32
	q = 0
	T = m.G0
	e = T - 16
	m.G0 = e
	y = 4
	if l2&12 == y {
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w == 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, w, l2, l3, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	x = ar
d:
	m.G0 = e + 16
	return x
l:
	if l2&16 != 0 {
		h = y
		goto e
	}
	if l2&32 != 0 {
		h = 8
		goto e
	}
	if l2&64 != 0 {
		goto o
	}
	z = 1
p:
	h = z
e:
	U = m.G0
	l = U - 16
	m.G0 = l
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	switch r - 10 {
	case 0, 3:
		d = q
		goto a
	default:
	}
	if l4 == 0 {
		f = q
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3+l4-1))))
	if A == 10 {
		goto q
	}
	B = l4
	C = A
r:
	f = B - base.B2i32(C&255 == 13)
f:
	t = 8
	if l4 == f {
		d = t
		goto a
	}
	if base.B2i32(r != 32)&base.B2i32(r != 9) != 0 {
		G = l3
		i = f
		goto g
	}
	if f == 0 {
		d = t
		goto a
	}
	n = l3
	u = f
s:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(D != 32)&base.B2i32(D != 9) != 0 {
		G = n
		i = u
		goto g
	}
	E = 1
	F = u - E
	if F != 0 {
		n = n + E
		u = F
		goto s
	}
	d = t
a:
	m.G0 = l + 16
	if l0 == 0 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ak&8 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if S != 0 {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, _consts[110]))
	if an <= 0 {
		goto c
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	Fn21457(m, l0, 8959926, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
c:
	if d != 0 {
		x = d
		goto d
	}
	goto m
o:
	z = 2
	goto p
q:
	s = l4 - 1
	if s == 0 {
		f = q
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l3+s-1))))
	B = s
	C = V
	goto r
g:
	c = l0 + 1956
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 5000 <= uint32(W) {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, _consts[111]))
	b = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, 1, i+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if b == 0 {
		goto w
	}
	j = b + 29
	if i != 0 {
		goto x
	}
y:
	H = i + j
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aa)
	if h == 16 {
		goto z
	}
	I = j
A:
	k = I
B:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if J == 0 {
		goto h
	}
	if J != 58 {
		goto C
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ac)
	g = k + 1
D:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(K != 32)&base.B2i32(K != 9) == 0 {
		goto E
	}
	L = H - 1
	if uint32(L) <= uint32(g) {
		goto i
	}
	o = L
F:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(N != 32)&base.B2i32(N != 9) != 0 {
		goto i
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ad)
	O = o - 1
	if uint32(g) < uint32(O) {
		o = O
		goto F
	}
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+1584))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P == 0 {
		goto G
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = p + 12
	if p != 0 {
		goto H
	}
	Q = c
I:
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	if p != 0 {
		goto J
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P + 1
	d = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l))) = 5000
	Fn21447(m, l0, 8421252, l)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		d = 100
		goto a
	}
b:
	return 0
w:
	d = 27
	goto a
x:
	base.MemoryCopy(m, j, G, i)
	goto y
h:
	Fn21447(m, l0, 8616383, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[ai].(func(*base.Module, int32))(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	d = 43
	goto a
z:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ab != 58 {
		goto h
	}
	I = b + 30
	goto A
C:
	k = k + 1
	goto B
E:
	g = g + 1
	goto D
G:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	goto j
H:
	Q = v
	goto I
k:
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	goto j
K:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	goto k
J:
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if R == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b
	goto k
t:
	al = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if al <= 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[110]))
	if 0 < am {
		goto u
	}
	goto c
n:
	x = 23
	goto d
}
func Fn21755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, I, g, J, c, K, r, b, L, l, N, e, O, P, s, Q int32
	var R, S, o, T, t, U, V, u, W, v, X, Y, w, Z, x, y int32
	var i, d, aa, ab, ac, z, ad, ae, af, ag, ah, ai, A, aj, ak, n int32
	var f, al, am, B, an, ao, ap, aq, ar, C, as, D, at, au, av, j int32
	var p, aw, ax, E, ay, az, k, F, aA, G, aB, aC, aD, aE, aF, h int32
	var aG, H int32
	q = 0
	I = m.G0
	g = I - 16
	m.G0 = g
	J = m.G0
	c = J - 928
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	r = g + 12
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	b = l2 + 48
g:
	*(*int32)(unsafe.Add(a, uint32(c)+924)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if L != 0 {
		goto h
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	if S == 0 {
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = Fn27941(m, w, 10, Z)
	a = m.M
	if x != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+924))
	if at == 900 {
		goto g
	}
n:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+80)))
	av = au & 253
	*(*uint8)(unsafe.Add(a, uint32(l2)+80)) = uint8(av)
o:
	j = 0
c:
	m.G0 = c + 928
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+155)))
	if aw&64 == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	if p == 421 {
		goto r
	}
	H = j
s:
	m.G0 = g + 16
	return H
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	e = l - N
	if uint32(l) < uint32(e) {
		goto d
	}
	if e == l {
		goto d
	}
	if e == 0 {
		goto t
	}
	if e != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+e))) = uint8(R)
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = 0
	goto i
t:
	if l != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto d
w:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(P)
	goto x
u:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, s, s+(l-e), e)
	goto v
j:
	o = Fn21329(m, l0, 0, c+16, 900, c+924)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if o != 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+924))
	if t == 0 {
		goto z
	}
	u = Fn22102(m, b, c+16, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if u != 0 {
		j = u
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+924))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = v + X
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = v + Y
	goto k
a:
	return 0
y:
	if o == 81 {
		goto o
	}
	j = o
	goto c
z:
	U = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	Fn21447(m, l0, 9242939, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = 56
	goto c
l:
	y = x
	i = w
A:
	d = y - i + 1
	aa = Fn27941(m, i, 0, d)
	a = m.M
	if aa != 0 {
		goto B
	}
	Fn21446(m, l0, 1, i, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = Fn21819(m, l0, 2, i, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if z != 0 {
		j = z
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, K, i, d, r)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(d) < uint32(ak) {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ap != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
G:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = Fn27941(m, C, 10, as)
	a = m.M
	if D != 0 {
		y = D
		i = C
		goto A
	}
	goto m
B:
	Fn21447(m, l0, 8818294, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = 8
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = d
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(d) < uint32(ah) {
		goto H
	}
	A = 0
I:
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = A
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aj
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto n
H:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = ai - d
	goto I
D:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = n - d
	if uint32(n) < uint32(f) {
		goto e
	}
	if f == n {
		goto e
	}
	if f == 0 {
		goto J
	}
	if f != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(an+f))) = uint8(ao)
e:
	goto G
J:
	if n != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto e
M:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(am)
	goto N
K:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, B, B+(n-f), f)
	goto L
E:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ar)
	goto F
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+2244)) = p
	goto q
r:
	if l0 == 0 {
		goto O
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ax&8 == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if E != 0 {
		goto P
	}
Q:
	Fn21450(m, l0, 8437645, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	k = l1 + 152
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if F == 0 {
		h = k
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aA&8 == 0 {
		h = k
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if G != 0 {
		goto R
	}
	aD = *(*int32)(unsafe.Add(a, _consts[113]))
	if aD <= 0 {
		h = k
		goto b
	}
S:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 9063818
	aE = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	Fn21459(m, l0, 9005384, g)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	h = k
b:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aG)
	H = 28
	goto s
O:
	h = l1 + 152
	goto b
P:
	ay = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ay <= 0 {
		goto f
	}
	goto Q
R:
	aB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aB <= 0 {
		h = k
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[113]))
	if 0 < aC {
		goto S
	}
	h = k
	goto b
}
func Fn22019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var K, b, L, N, t, u, O, P, Q, v, w, R, S, d, T, U int32
	var V, W, X, x, Y, g, Z, aa, ab, ac, y, z, h, ad, i, ae int32
	var af, f, c, ag, ah, A, e, ai, aj, ak, al, am, j, k, an, ao int32
	var l, ap, aq, ar, as, B, at, au, av, aw, C, ax, D, E, ay, az int32
	var aA, aB, F, aC, n, o, aD, aE, p, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, q, r, aN, aO, s, aP, aQ, aR, aS, G, H, I, aT, aU, J int32
	var aV, aW, aX int32
	_, _ = aq, aQ
	K = m.G0
	b = K - 336
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	t = 10
	if N&t == t {
		goto l
	}
	u = 520
m:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	v = 10
	if Q&v == v {
		goto n
	}
	w = 272
o:
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	d = Fn13393(m, 0, b+332, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d != 0 {
		goto p
	}
	if l2 == 0 {
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1032)))
	if aU&8 == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+2024))
	if J != 0 {
		goto q
	}
e:
	Fn21450(m, l2, 8437000, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	m.G0 = b + 336
	return int32(uint32(aX&4) >> 2)
l:
	u = 616
	goto m
n:
	w = 352
	goto o
a:
	return 0
p:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = Fn13598(m, U, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto r
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O+w)+78)))
	if am&1 == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 0
	if j == k {
		l = k
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if an != 0 {
		l = k
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+1992))
	l = ao
g:
	if l == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = Fn13598(m, ap, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1032)))
	if as&8 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+2024))
	if B != 0 {
		goto s
	}
t:
	Fn21450(m, l2, 8752766, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn13588(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
b:
	Fn13588(m, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
r:
	if l2 == 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1032)))
	if X&8 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+2024))
	if x != 0 {
		goto u
	}
v:
	g = Fn14949(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(aa)
	ab = Fn15802(m, 6)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9078291
	y = 256
	z = b - -64
	h = Fn21616(m, z, y, 8561871, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if uint32(h) <= 253 {
		goto w
	}
	f = y
	c = z
x:
	Fn14955(m, g, c, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn21450(m, l2, 8569781, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn13588(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
u:
	Y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if Y <= 0 {
		goto b
	}
	goto v
w:
	i = b - -64 + h
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(ae)
	af = 8250
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(af)
	f = 254 - h
	c = i + 2
	goto x
y:
	if g != 0 {
		goto A
	}
	A = 8589463
B:
	if g != 0 {
		goto C
	}
	e = 8
D:
	if uint32(e) < uint32(f) {
		goto E
	}
	if f != 0 {
		goto F
	}
h:
	goto z
A:
	A = 8589576
	goto B
C:
	e = 13
	goto D
E:
	if e != 0 {
		goto G
	}
H:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(ai)
	goto h
G:
	base.MemoryCopy(m, c, A, e)
	goto H
F:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aj)
	goto h
f:
	if l2 != 0 {
		goto I
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	aH = aG | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aH)
d:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2+u)+92)))
	if aI&2 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if aJ == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+756))
	if aK == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+440)))
	if aM&1 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = 0
	if q == r {
		s = r
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if aN != 0 {
		s = r
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+36))
	s = aO
i:
	if s != 772 {
		goto b
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(aP)
	aQ = Fn22030(m, l1, l2, l3, l4, b - -64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if aS != 1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	H = Fn27955(m, G)
	a = m.M
	if uint32(H) <= 9 {
		goto J
	}
K:
	goto b
s:
	at = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if at <= 0 {
		goto b
	}
	goto t
I:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1032)))
	if aw&8 == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+2024))
	if C != 0 {
		goto L
	}
M:
	D = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if D != 0 {
		goto N
	}
	E = 9225772
O:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	Fn21450(m, l2, 9264524, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
j:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	aA = az | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1032)))
	if aB&8 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+2024))
	if F != 0 {
		goto P
	}
Q:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = 0
	if n == o {
		p = o
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if aD != 0 {
		p = o
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+1992))
	p = aE
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	Fn21450(m, l2, 8416885, b+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto d
L:
	ax = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ax <= 0 {
		goto j
	}
	goto M
N:
	E = D
	goto O
P:
	aC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aC <= 0 {
		goto d
	}
	goto Q
J:
	I = H + 1
	if I != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 1
	goto K
R:
	base.MemoryCopy(m, l3, G, I)
	goto S
q:
	aV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aV <= 0 {
		goto c
	}
	goto e
	goto e
}
func Fn22413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, N, O, b, c, P, l, Q, R, S, T, U, V, n, o, d int32
	var p, W, j, X, q, Y, e, r, s, Z, aa, t, ab, u, ac, ad int32
	var v, f, w, ae, g, x, af, ag, ah, y, z, ai, aj, A, ak, B int32
	var C, al, h, D, E, am, an, k, F, ao, ap, aq, G, H, ar, as int32
	var I, at, J, K, au, av, aw int32
	var L int64
	i = 0
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < i {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if P == 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15061
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15062
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1000)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
c:
	if l1 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15064
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if ad <= 0 {
		goto b
	}
	v = b + 108
	if c != 0 {
		goto h
	}
	h = 248
	D = 0
i:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(h+b-196))) = E
	am = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if am == E {
		goto j
	}
k:
	K = D + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if K < au {
		h = h + 4
		D = K
		goto i
	}
b:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	aw = m.G0
	m.G0 = aw + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15057
	if c != 0 {
		goto l
	}
	l = 15059
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	goto c
l:
	l = 15058
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15060
	goto c
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15063
	V = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if V <= 0 {
		goto b
	}
	n = base.B2i32(c == 0)
	o = b + 92
	if c != 0 {
		goto n
	}
	e = 248
	r = 0
o:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(e+b-196))) = s
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if Z == s {
		goto p
	}
q:
	u = r + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if u < ac {
		e = e + 4
		r = u
		goto o
	}
	goto b
n:
	d = 248
	p = i
r:
	*(*int32)(unsafe.Add(a, uint32(d+b-196))) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	j = *(*int32)(unsafe.Add(a, uint32(W)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	Fn22334(m, l0, n, j, o+j<<2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = p + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if q < Y {
		d = d + 4
		p = q
		goto r
	}
	goto b
p:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	t = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	Fn22334(m, l0, n, t, o+t<<2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto q
h:
	f = 248
	w = i
s:
	*(*int32)(unsafe.Add(a, uint32(f+b-196))) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	g = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	if 4 <= uint32(g) {
		goto t
	}
u:
	y = v + g<<2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto v
	}
	B = z
w:
	base.MemoryFill(m, B, int32(0), int32(1028))
	C = w + 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if C < al {
		f = f + 4
		w = C
		goto s
	}
	goto b
t:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 50
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	m.T0[ag].(func(*base.Module, int32))(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto u
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	A = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1028)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	B = A
	goto w
j:
	an = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	k = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if 4 <= uint32(k) {
		goto x
	}
y:
	G = v + k<<2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		goto z
	}
	J = H
A:
	base.MemoryFill(m, J, int32(0), int32(1028))
	goto k
x:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = 50
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.T0[ap].(func(*base.Module, int32))(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto y
z:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	I = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1028)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = I
	J = I
	goto A
}
func Fn22605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, ao, D, ap, E, aq, F, G, H, r, s, e, i, I, J, K int32
	var L, N, O, j, k, l, t, u, P, ar, f, Q, as, at, R, au int32
	var av, b, aw, n, v, ax, d, o, ay, p, az, S, q, T, w, aA int32
	var U, aB, aC, V, W, c, x, aD, aE, aF, y, aG, aH, aI, X, Y int32
	var z, Z, aa, ab, aJ, ac, ad, g, h, ae, af, ag, aK, ah, ai, aL int32
	var aM, aj, aN, aO, aP, ak, A, aQ, al, aR, am, aS, an, B, aT, aU int32
	var aV int32
	C = l2 << 2
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C+ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ap+C)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = aq + l2<<3
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	I = *(*int32)(unsafe.Add(a, uint32(i)+52))
	J = *(*int32)(unsafe.Add(a, uint32(i)+48))
	K = *(*int32)(unsafe.Add(a, uint32(i)+44))
	L = *(*int32)(unsafe.Add(a, uint32(i)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	O = int32(uint32(N) >> 1)
	if O != 0 {
		j = 0
		k = G
		l = H
		t = D
		u = E
		P = O
		for {
			ar = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
			f = 2
			Q = ar << (uint(f) % 32)
			as = *(*int32)(unsafe.Add(a, uint32(K+Q)))
			at = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
			R = at << (uint(f) % 32)
			au = *(*int32)(unsafe.Add(a, uint32(J+R)))
			av = *(*int32)(unsafe.Add(a, uint32(Q+I)))
			b = j + s
			aw = *(*int32)(unsafe.Add(a, uint32(R+L)))
			n = e + aw
			v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
			ax = int32(*(*uint8)(unsafe.Add(a, uint32(n+v))))
			*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(ax)
			d = 1
			o = e + (au+av)>>16
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(v+o))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(ay)
			p = as + e
			az = int32(*(*uint8)(unsafe.Add(a, uint32(v+p))))
			S = 3
			q = 255
			*(*uint8)(unsafe.Add(a, uint32(b+S))) = uint8(q)
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(az)
			T = 6
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l+d))))
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(n+w))))
			*(*uint8)(unsafe.Add(a, uint32(b+T))) = uint8(aA)
			U = 5
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(w+o))))
			*(*uint8)(unsafe.Add(a, uint32(b+U))) = uint8(aB)
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(w+p))))
			V = 7
			*(*uint8)(unsafe.Add(a, uint32(b+V))) = uint8(q)
			W = 4
			*(*uint8)(unsafe.Add(a, uint32(b+W))) = uint8(aC)
			c = j + r
			x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(n+x))))
			*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(aD)
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(x+o))))
			*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(aE)
			aF = int32(*(*uint8)(unsafe.Add(a, uint32(x+p))))
			*(*uint8)(unsafe.Add(a, uint32(c+S))) = uint8(q)
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aF)
			y = int32(*(*uint8)(unsafe.Add(a, uint32(k+d))))
			aG = int32(*(*uint8)(unsafe.Add(a, uint32(n+y))))
			*(*uint8)(unsafe.Add(a, uint32(c+T))) = uint8(aG)
			aH = int32(*(*uint8)(unsafe.Add(a, uint32(y+o))))
			*(*uint8)(unsafe.Add(a, uint32(c+U))) = uint8(aH)
			aI = int32(*(*uint8)(unsafe.Add(a, uint32(y+p))))
			*(*uint8)(unsafe.Add(a, uint32(c+V))) = uint8(q)
			*(*uint8)(unsafe.Add(a, uint32(c+W))) = uint8(aI)
			X = k + f
			Y = l + f
			z = j + 8
			Z = t + d
			aa = u + d
			ab = P - d
			if ab != 0 {
				j = z
				k = X
				l = Y
				t = Z
				u = aa
				P = ab
				continue
			}
			break
			break
		}
		aJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		ac = X
		ad = Y
		g = z + r
		h = z + s
		ae = Z
		af = aa
		ag = aJ
	} else {
		ac = G
		ad = H
		g = r
		h = s
		ae = D
		af = E
		ag = N
	}
	if ag&1 != 0 {
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
		ah = 2
		ai = aK << (uint(ah) % 32)
		aL = *(*int32)(unsafe.Add(a, uint32(K+ai)))
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		aj = aM << (uint(ah) % 32)
		aN = *(*int32)(unsafe.Add(a, uint32(J+aj)))
		aO = *(*int32)(unsafe.Add(a, uint32(ai+I)))
		aP = *(*int32)(unsafe.Add(a, uint32(aj+L)))
		ak = e + aP
		A = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ak+A))))
		*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aQ)
		al = e + (aO+aN)>>16
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(A+al))))
		*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(aR)
		am = aL + e
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(A+am))))
		an = 255
		*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(an)
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aS)
		B = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(ak+B))))
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(aT)
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(B+al))))
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aU)
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(B+am))))
		*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(an)
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aV)
	} else {
	}
	return
}
func Fn22606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, ao, D, ap, E, aq, F, G, H, r, s, e, i, I, J, K int32
	var L, N, O, j, k, l, t, u, P, ar, f, Q, as, at, R, au int32
	var av, b, S, aw, n, v, ax, o, ay, p, az, q, d, T, w, aA int32
	var U, aB, aC, V, W, c, x, aD, aE, aF, y, aG, aH, aI, X, Y int32
	var z, Z, aa, ab, aJ, ac, ad, g, h, ae, af, ag, aK, ah, ai, aL int32
	var aM, aj, aN, aO, aP, ak, A, aQ, al, aR, am, aS, an, B, aT, aU int32
	var aV int32
	C = l2 << 2
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C+ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ap+C)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = aq + l2<<3
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	I = *(*int32)(unsafe.Add(a, uint32(i)+52))
	J = *(*int32)(unsafe.Add(a, uint32(i)+48))
	K = *(*int32)(unsafe.Add(a, uint32(i)+44))
	L = *(*int32)(unsafe.Add(a, uint32(i)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	O = int32(uint32(N) >> 1)
	if O != 0 {
		j = 0
		k = G
		l = H
		t = D
		u = E
		P = O
		for {
			ar = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
			f = 2
			Q = ar << (uint(f) % 32)
			as = *(*int32)(unsafe.Add(a, uint32(K+Q)))
			at = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
			R = at << (uint(f) % 32)
			au = *(*int32)(unsafe.Add(a, uint32(J+R)))
			av = *(*int32)(unsafe.Add(a, uint32(Q+I)))
			b = j + s
			S = 3
			aw = *(*int32)(unsafe.Add(a, uint32(R+L)))
			n = e + aw
			v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
			ax = int32(*(*uint8)(unsafe.Add(a, uint32(n+v))))
			*(*uint8)(unsafe.Add(a, uint32(b+S))) = uint8(ax)
			o = e + (au+av)>>16
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(v+o))))
			*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(ay)
			p = as + e
			az = int32(*(*uint8)(unsafe.Add(a, uint32(v+p))))
			q = 255
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(q)
			d = 1
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(az)
			T = 7
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l+d))))
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(n+w))))
			*(*uint8)(unsafe.Add(a, uint32(b+T))) = uint8(aA)
			U = 6
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(w+o))))
			*(*uint8)(unsafe.Add(a, uint32(b+U))) = uint8(aB)
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(w+p))))
			V = 4
			*(*uint8)(unsafe.Add(a, uint32(b+V))) = uint8(q)
			W = 5
			*(*uint8)(unsafe.Add(a, uint32(b+W))) = uint8(aC)
			c = j + r
			x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(n+x))))
			*(*uint8)(unsafe.Add(a, uint32(c+S))) = uint8(aD)
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(x+o))))
			*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(aE)
			aF = int32(*(*uint8)(unsafe.Add(a, uint32(x+p))))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(q)
			*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(aF)
			y = int32(*(*uint8)(unsafe.Add(a, uint32(k+d))))
			aG = int32(*(*uint8)(unsafe.Add(a, uint32(n+y))))
			*(*uint8)(unsafe.Add(a, uint32(c+T))) = uint8(aG)
			aH = int32(*(*uint8)(unsafe.Add(a, uint32(y+o))))
			*(*uint8)(unsafe.Add(a, uint32(c+U))) = uint8(aH)
			aI = int32(*(*uint8)(unsafe.Add(a, uint32(y+p))))
			*(*uint8)(unsafe.Add(a, uint32(c+V))) = uint8(q)
			*(*uint8)(unsafe.Add(a, uint32(c+W))) = uint8(aI)
			X = k + f
			Y = l + f
			z = j + 8
			Z = t + d
			aa = u + d
			ab = P - d
			if ab != 0 {
				j = z
				k = X
				l = Y
				t = Z
				u = aa
				P = ab
				continue
			}
			break
			break
		}
		aJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		ac = X
		ad = Y
		g = z + r
		h = z + s
		ae = Z
		af = aa
		ag = aJ
	} else {
		ac = G
		ad = H
		g = r
		h = s
		ae = D
		af = E
		ag = N
	}
	if ag&1 != 0 {
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
		ah = 2
		ai = aK << (uint(ah) % 32)
		aL = *(*int32)(unsafe.Add(a, uint32(K+ai)))
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		aj = aM << (uint(ah) % 32)
		aN = *(*int32)(unsafe.Add(a, uint32(J+aj)))
		aO = *(*int32)(unsafe.Add(a, uint32(ai+I)))
		aP = *(*int32)(unsafe.Add(a, uint32(aj+L)))
		ak = e + aP
		A = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ak+A))))
		*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(aQ)
		al = e + (aO+aN)>>16
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(A+al))))
		*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aR)
		am = aL + e
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(A+am))))
		an = 255
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(an)
		*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(aS)
		B = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(ak+B))))
		*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(aT)
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(B+al))))
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(aU)
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(B+am))))
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(an)
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aV)
	} else {
	}
	return
}
func Fn22607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, ao, D, ap, E, aq, F, G, H, r, s, e, i, I, J, K int32
	var L, N, O, j, k, l, t, u, P, ar, f, Q, as, at, R, au int32
	var av, b, d, aw, n, v, ax, o, ay, p, az, q, S, T, w, aA int32
	var U, aB, aC, V, W, c, x, aD, aE, aF, y, aG, aH, aI, X, Y int32
	var z, Z, aa, ab, aJ, ac, ad, g, h, ae, af, ag, aK, ah, ai, aL int32
	var aM, aj, aN, aO, aP, ak, A, aQ, al, aR, am, aS, an, B, aT, aU int32
	var aV int32
	C = l2 << 2
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C+ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ap+C)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = aq + l2<<3
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	I = *(*int32)(unsafe.Add(a, uint32(i)+52))
	J = *(*int32)(unsafe.Add(a, uint32(i)+48))
	K = *(*int32)(unsafe.Add(a, uint32(i)+44))
	L = *(*int32)(unsafe.Add(a, uint32(i)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	O = int32(uint32(N) >> 1)
	if O != 0 {
		j = 0
		k = G
		l = H
		t = D
		u = E
		P = O
		for {
			ar = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
			f = 2
			Q = ar << (uint(f) % 32)
			as = *(*int32)(unsafe.Add(a, uint32(K+Q)))
			at = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
			R = at << (uint(f) % 32)
			au = *(*int32)(unsafe.Add(a, uint32(J+R)))
			av = *(*int32)(unsafe.Add(a, uint32(Q+I)))
			b = j + s
			d = 1
			aw = *(*int32)(unsafe.Add(a, uint32(R+L)))
			n = e + aw
			v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
			ax = int32(*(*uint8)(unsafe.Add(a, uint32(n+v))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(ax)
			o = e + (au+av)>>16
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(v+o))))
			*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(ay)
			p = as + e
			az = int32(*(*uint8)(unsafe.Add(a, uint32(v+p))))
			q = 255
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(q)
			S = 3
			*(*uint8)(unsafe.Add(a, uint32(b+S))) = uint8(az)
			T = 5
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l+d))))
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(n+w))))
			*(*uint8)(unsafe.Add(a, uint32(b+T))) = uint8(aA)
			U = 6
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(w+o))))
			*(*uint8)(unsafe.Add(a, uint32(b+U))) = uint8(aB)
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(w+p))))
			V = 4
			*(*uint8)(unsafe.Add(a, uint32(b+V))) = uint8(q)
			W = 7
			*(*uint8)(unsafe.Add(a, uint32(b+W))) = uint8(aC)
			c = j + r
			x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(n+x))))
			*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(aD)
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(x+o))))
			*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(aE)
			aF = int32(*(*uint8)(unsafe.Add(a, uint32(x+p))))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(q)
			*(*uint8)(unsafe.Add(a, uint32(c+S))) = uint8(aF)
			y = int32(*(*uint8)(unsafe.Add(a, uint32(k+d))))
			aG = int32(*(*uint8)(unsafe.Add(a, uint32(n+y))))
			*(*uint8)(unsafe.Add(a, uint32(c+T))) = uint8(aG)
			aH = int32(*(*uint8)(unsafe.Add(a, uint32(y+o))))
			*(*uint8)(unsafe.Add(a, uint32(c+U))) = uint8(aH)
			aI = int32(*(*uint8)(unsafe.Add(a, uint32(y+p))))
			*(*uint8)(unsafe.Add(a, uint32(c+V))) = uint8(q)
			*(*uint8)(unsafe.Add(a, uint32(c+W))) = uint8(aI)
			X = k + f
			Y = l + f
			z = j + 8
			Z = t + d
			aa = u + d
			ab = P - d
			if ab != 0 {
				j = z
				k = X
				l = Y
				t = Z
				u = aa
				P = ab
				continue
			}
			break
			break
		}
		aJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		ac = X
		ad = Y
		g = z + r
		h = z + s
		ae = Z
		af = aa
		ag = aJ
	} else {
		ac = G
		ad = H
		g = r
		h = s
		ae = D
		af = E
		ag = N
	}
	if ag&1 != 0 {
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
		ah = 2
		ai = aK << (uint(ah) % 32)
		aL = *(*int32)(unsafe.Add(a, uint32(K+ai)))
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		aj = aM << (uint(ah) % 32)
		aN = *(*int32)(unsafe.Add(a, uint32(J+aj)))
		aO = *(*int32)(unsafe.Add(a, uint32(ai+I)))
		aP = *(*int32)(unsafe.Add(a, uint32(aj+L)))
		ak = e + aP
		A = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ak+A))))
		*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(aQ)
		al = e + (aO+aN)>>16
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(A+al))))
		*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aR)
		am = aL + e
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(A+am))))
		an = 255
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(an)
		*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(aS)
		B = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(ak+B))))
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aT)
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(B+al))))
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(aU)
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(B+am))))
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(an)
		*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(aV)
	} else {
	}
	return
}
func Fn22833(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, ai, b, aj, ak, al, A, am, an, ao, B, ap, C, D, E, aq int32
	var ar, as, at, F, au, G, e, c, j, H, k, l, n, o, I, p int32
	var J, q, K, L, N, O, g, P, Q, R, S, av, T, r, aw, ax int32
	var ay, az, aA, aB, aC, U, aD, V, f, d, s, W, t, u, v, w int32
	var X, x, Y, y, Z, aa, ab, ac, h, ad, ae, af, ag, aE, ah, z int32
	var aF, aG, aH int32
	i = 0
	ai = m.G0
	b = ai - 16
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < aj {
		goto a
	}
	if 24 <= uint32(l1) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	A = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+84))
	B = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	C = l0 + l1<<2
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if A < E {
		goto d
	}
	if B <= E {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if az&8 != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(D))) = B
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if U == 127 {
		goto g
	}
	z = U
h:
	aF = z + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(l0+l1)+100)) = uint8(z)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aH = aG & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(aH)
a:
	m.G0 = b + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
b:
	return
d:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aq&8 != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(D))) = A
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if F == 127 {
		goto k
	}
	r = F
l:
	aw = r + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(l0+l1)+100)) = uint8(r)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	ay = ax & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ay)
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	m.T0[as].(func(*base.Module, int32, int32))(m, l0, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto j
k:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(au)
	G = i
m:
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	c = 0
	j = 127
	H = -1
n:
	k = l0 + c
	l = int32(*(*int8)(unsafe.Add(a, uint32(k+102))))
	n = int32(*(*int8)(unsafe.Add(a, uint32(k+101))))
	o = int32(*(*int8)(unsafe.Add(a, uint32(k+100))))
	I = base.B2i32(e < o) & base.B2i32(o < j)
	if I != 0 {
		goto o
	}
	p = j
p:
	J = base.B2i32(e < n) & base.B2i32(n < p)
	if J != 0 {
		goto q
	}
	q = p
r:
	K = base.B2i32(e < l) & base.B2i32(l < q)
	if K != 0 {
		goto s
	}
	L = q
t:
	if I != 0 {
		goto u
	}
	N = H
v:
	if J != 0 {
		goto w
	}
	O = N
x:
	if K != 0 {
		goto y
	}
	g = O
z:
	P = c + 3
	if P != 24 {
		c = P
		j = L
		H = g
		goto n
	}
	if g < 0 {
		T = e
		goto A
	}
	Q = 1
	R = e + Q
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(g+(l0+100)))) = uint8(R)
	S = G + Q
	if S != 24 {
		G = S
		goto m
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	T = av
A:
	r = T + 1
	goto l
o:
	p = o
	goto p
q:
	q = n
	goto r
s:
	L = l
	goto t
u:
	N = c
	goto v
w:
	O = c + 1
	goto x
y:
	g = c + 2
	goto z
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+128))
	m.T0[aB].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto f
g:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aD)
	V = i
B:
	f = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	d = 0
	s = 127
	W = -1
C:
	t = l0 + d
	u = int32(*(*int8)(unsafe.Add(a, uint32(t+102))))
	v = int32(*(*int8)(unsafe.Add(a, uint32(t+101))))
	w = int32(*(*int8)(unsafe.Add(a, uint32(t+100))))
	X = base.B2i32(f < w) & base.B2i32(w < s)
	if X != 0 {
		goto D
	}
	x = s
E:
	Y = base.B2i32(f < v) & base.B2i32(v < x)
	if Y != 0 {
		goto F
	}
	y = x
G:
	Z = base.B2i32(f < u) & base.B2i32(u < y)
	if Z != 0 {
		goto H
	}
	aa = y
I:
	if X != 0 {
		goto J
	}
	ab = W
K:
	if Y != 0 {
		goto L
	}
	ac = ab
M:
	if Z != 0 {
		goto N
	}
	h = ac
O:
	ad = d + 3
	if ad != 24 {
		d = ad
		s = aa
		W = h
		goto C
	}
	if h < 0 {
		ah = f
		goto P
	}
	ae = 1
	af = f + ae
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(h+(l0+100)))) = uint8(af)
	ag = V + ae
	if ag != 24 {
		V = ag
		goto B
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	ah = aE
P:
	z = ah + 1
	goto h
D:
	x = w
	goto E
F:
	y = v
	goto G
H:
	aa = u
	goto I
J:
	ab = d
	goto K
L:
	ac = d + 1
	goto M
N:
	h = d + 2
	goto O
}
func Fn23609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aH, b, z, aI, c, aJ, e, A, B, C, aK, Y, o, p, D, q int32
	var E, F, Z, h, r, s, t, aL, aa, ab, ac, ad, i, ae, G, af int32
	var ag, aM, ah, l, j, aN, ai, aj, f, aO, g, aP, aQ, aR, ak, al int32
	var am, aS, k, H, I, J, K, aT, d, L, an, ao, N, ap, aU, u int32
	var O, aq, n, ar, aV, aW, as, P, Q, v, aX, aY, at, R, au, S int32
	var w, aZ, x, av, T, U, a0, V, aw, ax, W, ay, az, aA, aB, X int32
	var aC, aD, a1, a2 int32
	var a3, aE, aF, aG int64
	var y float64
	aH = m.G0
	b = aH - 80
	m.G0 = b
	z = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = z
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aI
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aJ <= c {
		ao = z
		goto i
	}
	e = l1 + 12
	A = c
	B = z
	C = -1
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(aK+A))))
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o == 0 {
		goto m
	}
	p = o + 1
	D = int32(uint32(Y)>>23)&256 + Y
	q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= E {
		goto n
	}
	if 16 <= uint32(q) {
		goto o
	}
	af = q
	ag = p
p:
	aM = Fn25358(m, e, ag, af, D)
	a = m.M
	j = aM
c:
	switch j {
	case 0:
		d = B
		L = C
		goto j
	case 1:
		goto q
	default:
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = 1
	f = ai + aj
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	g = int32(uint32(aO) >> (uint(aj) % 32))
	if g <= 80 {
		goto r
	}
	if uint32(g) <= 107 {
		goto s
	}
	if uint32(g) <= 125 {
		goto t
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if g == 126 {
		goto u
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	k = aS | (al<<16 | am<<24 | ak<<8)
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 2 {
		d = k
		L = H
		goto j
	}
	I = H
	J = k
	K = H
v:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I < aT {
		A = I
		B = J
		C = K
		goto l
	}
	d = J
	L = K
j:
	if d < 0 {
		ao = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(d)
	if uint32(d) < 128 {
		goto w
	}
	if uint32(d) < 192 {
		goto x
	}
	if uint32(d) < 256 {
		goto y
	}
	if uint32(d) < 512 {
		goto z
	}
	if uint32(d) < 51200 {
		goto A
	}
	an = 7
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
a:
	m.G0 = b + 80
	return
i:
	N = b + 28
	ap = 9225772
	*(*int32)(unsafe.Add(a, uint32(N))) = ap
	aU = Fn27955(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aU
	a3 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	u = l1 + 4
	O = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aq = b + 8
	n = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if O|n == 0 {
		S = 0
		goto f
	}
	ar = -1
	if O <= c {
		S = ar
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = c
	P = c + n
	Q = aV + c
C:
	if n <= 0 {
		w = c
		goto k
	}
	v = 0
D:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v+Q))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v+aW))))
	if aX != aY {
		goto E
	}
	at = v + 1
	if n != at {
		v = at
		goto D
	}
	w = P - n
k:
	if w == -1 {
		goto F
	}
	x = w
G:
	if x <= c {
		goto H
	}
	T = b + 16
	U = x - c
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	V = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if c < V {
		goto I
	}
	aw = V
J:
	ax = 0
	if ax <= c {
		goto K
	}
	W = ax
L:
	*(*int32)(unsafe.Add(a, uint32(T))) = a0 + W
	ay = V - W
	if U < ay {
		goto M
	}
	az = ay
N:
	aA = 0
	if aA <= U {
		goto O
	}
	aB = aA
P:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	aE = *(*int64)(unsafe.Add(a, uint32(T)))
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(X)
	aC = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = base.I32_wrap_i64(int64(uint64(aE) >> 32))
	y = Fn23523(m, b+40, base.I32_wrap_i64(aE), aD, b+36)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a1 != aD {
		goto e
	}
	if base.F64_gt(y, float64(9.223372036854776e+18)) != 0 {
		goto e
	}
	if base.F64_lt(y, float64(1)) != 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a2 {
		goto e
	}
	aG = base.I64_trunc_sat_f64_u(y)
	if base.F64_gt(base.F64_abs(base.F64_sub(y, base.F64_convert_i64_u(aG))), float64(1e-09)) == 0 {
		goto Q
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
q:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = aN
	J = B
	K = C
	goto v
m:
	j = 0
	goto c
b:
	j = l
	goto c
g:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah
	l = ah
	goto b
n:
	if q != D {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	F = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E - F
	if E != 0 {
		l = F
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32(Z) < 32 {
		l = F
		goto b
	}
	j = Z&1 ^ 3
	goto c
o:
	h = q
	r = o
	s = p
R:
	t = h & 255
	if uint32(t) <= 31 {
		goto S
	}
	if h&1 != 0 {
		goto g
	}
	if uint32(t) < 162 {
		i = s
		goto h
	}
	if uint32(t) <= 215 {
		i = r + 2
		goto h
	}
	if uint32(t) <= 251 {
		i = r + 3
		goto h
	}
	ad = 1
	i = s + int32(uint32(h)>>(uint(ad)%32))&ad + 3
h:
	ae = i + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 16 <= uint32(G) {
		h = G
		r = i
		s = ae
		goto R
	}
	af = G
	ag = ae
	goto p
S:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if D != aL {
		goto g
	}
	aa = r + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h - 17
	ab = 1
	if h&255 != 16 {
		l = ab
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if uint32(ac) < 32 {
		l = ab
		goto b
	}
	j = ac&1 ^ 3
	goto c
r:
	k = g - 16
	goto d
s:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = aP | g<<8 - 20736
	goto d
t:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = aQ | (g<<16 | aR<<8) - 7077888
	goto d
u:
	k = al<<8 | am<<16 | ak
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	goto a
A:
	an = 5
	goto B
f:
	w = S
	goto k
T:
	S = ar
	goto f
E:
	R = 1
	au = as + R
	if au < O {
		as = au
		P = P + R
		Q = Q + R
		goto C
	}
	goto T
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = aZ
	goto G
H:
	av = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(l2))) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_s(ao)
	goto a
I:
	aw = c
	goto J
K:
	W = aw
	goto L
M:
	az = U
	goto N
O:
	aB = az
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto a
}
func Fn24228(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var R, b, S, T, w, U, V, W, X, e, Y, o, c, p, j, Z int32
	var x, aa, ab, ac, k, y, ad, ae, z, A, B, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, C, ap, aq, ar, as, at, D, au, av, E, F int32
	var aw, ax, g, q, d, r, G, f, H, l, h, ay, az, aA, aB, aC int32
	var aD, I, aE, J, K, aF, aG, aH, aI, aJ, aK, aL, L, N, s, O int32
	var aM, aN, P, aO, t, u, aP, aQ, aR, n, aS, aT, aU, aV, v int32
	var aW, Q, aX, aY float64
	var i int64
	_, _, _, _, _, _, _, _, _, _, _, _ = Y, aj, al, an, aq, as, aA, aC, aF, aK, aS, aU
	R = m.G0
	b = R - 528
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < S {
		v = l3
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if T == 0 {
		goto i
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l0)+216))
	e = b + 160
	*(*int32)(unsafe.Add(a, uint32(e))) = 23895680
	Y = Fn23205(m, b+164)
	a = m.M
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = o
	*(*uint8)(unsafe.Add(a, uint32(e)+148)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = b + 312
	*(*uint8)(unsafe.Add(a, uint32(e)+136)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23911364
	c = b + 448
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(p)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23908372
	j = b + 512
	Z = 17
	*(*uint8)(unsafe.Add(a, uint32(j)+10)) = uint8(Z)
	x = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j))) = 23903124
	*(*int32)(unsafe.Add(a, uint32(e)+364)) = 9355702
	Q = base.F64_sub(l2, aW)
	aX = *(*float64)(unsafe.Add(a, uint32(l0)+216))
	if base.F64_eq(aX, float64(0)) != 0 {
		goto j
	}
	Fn23566(m, c, Q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
k:
	ac = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 24307284
	k = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if k == 0 {
		goto d
	}
	y = Fn12103(m, k, 23915624, 23892336, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ae <= 0 {
		goto l
	}
	B = 0
m:
	af = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < af {
		n = l3
		goto b
	}
	Fn23587(m, B, e, l5)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ah {
		n = l3
		goto b
	}
	Fn23219(m, b, b+164)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn26655(m, b+96, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn26647(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	D = Fn24229(m, l0+112, 0, l0+224, c, l2, l5)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < av {
		n = l3
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	F = E + D<<4
	aw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(F)+8)))
	g = l0 + 120
	q = D
	d = aw + ax
	r = E
f:
	G = 1
	f = q + G
	H = f << 4
	l = r + H
	h = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	switch ay - G {
	case 0:
		goto n
	case 1:
		goto o
	default:
		t = f
		u = d
	case 3:
		goto p
	case 4:
		goto q
	}
g:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	q = t
	d = u
	r = aP
	goto f
c:
	m.G0 = b + 528
	return v
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	W = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, w, l1, l3, l4, l5)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		v = W
		goto c
	}
a:
	return 0
j:
	Fn23194(m, l1, c, l5)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto k
b:
	aS = Fn26647(m, b+96)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn23760(m, e)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	v = n
	goto c
d:
	aY = *(*float64)(unsafe.Add(a, uint32(l0)+216))
	if base.F64_eq(aY, float64(0)) != 0 {
		goto r
	}
	C = Fn23175(m, b, Q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn23201(m, k, C, b+96, l5)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn23181(m, C)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(y)+112))
	if z == 0 {
		goto s
	}
	A = z + 752
t:
	B = A
	goto m
s:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	A = 0
	goto t
r:
	an = Fn23201(m, k, l1, b+96, l5)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
n:
	aQ = Fn26686(m, l3, g, d, h-d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	n = aQ
	goto b
q:
	aK = Fn26686(m, l3, g, d, h-d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	N = *(*int32)(unsafe.Add(a, uint32(L+H)+12))
	if f < N {
		goto u
	}
	s = f
v:
	O = L + s<<4
	aM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(O)+8)))
	P = aM + aN
	Fn25615(m, g, h, P, l3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	t = s
	u = P
	goto g
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	q = f
	d = aH + aI
	r = aJ
	goto f
p:
	aC = Fn26686(m, l3, g, d, h-d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	I = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = int32(*(*int16)(unsafe.Add(a, uint32(b)+100)))
	if J < I {
		goto w
	}
	K = J >> 5
x:
	aF = Fn26686(m, l3, b+96, I, K)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
o:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if az != 1 {
		t = f
		u = d
		goto g
	}
	aA = Fn26686(m, l3, g, d, h-d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto h
w:
	K = aE
	goto x
u:
	s = N
	goto v
}
func Fn24259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, q, t, K, L, e, u, N, b, O, P, g, d, f, Q int32
	var h, v, l, w, i, R, x, S, y, c, j, z, k, A, n, B int32
	var o, T, C, U, V, p, D, W, X, Y, Z, r, E, s, aa, F int32
	var G, ab, ac, ad, ae, H, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao int64
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto j
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23927672
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t
	if q < t {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ao
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if L != 0 {
		goto k
	}
l:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ae == 0 {
		goto e
	}
	H = Fn25405(m, 36)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if H == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ah = Fn24259(m, H, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ah
c:
	an = m.G0
	m.G0 = an + 32
	return l0
j:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 30064771072
	goto c
e:
	goto c
o:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am <= 0 {
		goto n
	}
	goto e
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	m.T0[ak].(func(*base.Module, int32))(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
k:
	e = l0 + 32
	u = Fn25405(m, 20)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if u == 0 {
		goto o
	}
	b = Fn27020(m, u, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < P {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(0 <= d)&base.B2i32(d <= f) != 0 {
		c = d
		j = f
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Q {
		goto b
	}
	if d < 0 {
		goto g
	}
	if d <= f {
		c = d
		j = f
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h <= 0 {
		goto i
	}
	if d <= h {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 15
b:
	goto l
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c <= z {
		goto h
	}
	if j < c {
		goto q
	}
	p = z
r:
	if c <= p {
		goto h
	}
	D = (c - p) << 2
	if D == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryFill(m, W+p<<2, int32(0), D)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
d:
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if X <= 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = Y
	E = 0
	s = Z
s:
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	F = 4
	G = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G < ab {
		r = r + F
		E = G
		s = s + F
		goto s
	}
	goto b
i:
	if 1073741823 < f {
		goto g
	}
	v = f << 1
	if d < v {
		goto t
	}
	l = d
u:
	if l < h {
		goto v
	}
	w = h
w:
	if 0 < h {
		goto x
	}
	i = l
y:
	if 536870911 < i {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = Fn25406(m, R, i<<2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if x == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y < 0 {
		goto b
	}
	c = y
	j = i
	goto f
t:
	l = v
	goto u
v:
	w = l
	goto w
x:
	i = w
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto b
q:
	if 1073741823 < j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.B2i32(0 < k)&base.B2i32(k < c) != 0 {
		goto d
	}
	A = j << 1
	if c < A {
		goto A
	}
	n = c
B:
	if n < k {
		goto C
	}
	B = k
D:
	if 0 < k {
		goto E
	}
	o = n
F:
	if 536870911 < o {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = Fn25406(m, T, o<<2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = V
	goto r
A:
	n = A
	goto B
C:
	B = n
	goto D
E:
	o = B
	goto F
}
func Fn24711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, ah, b, ai, E, aj, h, ak, al, am, i, j, an, F, k, c int32
	var ao, G, ap, aq, ar, as, at, au, av, q, r, aw, H, l, n, I int32
	var ax, s, o, t, J, K, L, f, ay, N, az, u, v, O, P, w int32
	var Q, x, R, S, T, U, V, g, aA, aB, aC, aD, aE, W, aF, aG int32
	var aH, X, aI, Y, y, aJ, z, Z, aa, aK, ab, aL, aM, ac, aN, aO int32
	var aP, aQ, aR, aS, A, B, ad, C, ae, aT, aU, d, aV, aW, af, aX int32
	var aY, e, aZ, ag, a0, p, a1 int32
	_, _, _, _, _, _ = aD, aG, aO, aT, aV, aX
	D = 0
	ah = m.G0
	b = ah - 144
	m.G0 = b
	Fn24923(m, 20, 16924)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	E = Fn26805(m, 0, 9180643, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = Fn26792(m, E, 8546982, E, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < al {
		goto b
	}
	if h == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+108))
	i = am
j:
	j = Fn25405(m, i<<2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if j != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
b:
	Fn26767(m, h)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		m.G0 = b + 144
		return
	}
a:
	return
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aZ {
		goto b
	}
	ag = Fn25406(m, j, e<<2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ag != 0 {
		goto l
	}
	p = j
m:
	switch l0 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
		goto b
	}
f:
	aX = Fn26647(m, b+76)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	e = c
	goto e
i:
	i = 0
	goto j
k:
	if i <= 0 {
		e = D
		goto e
	}
	F = 1
	k = 0
	c = D
q:
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	G = Fn26782(m, h, k, b+12, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq <= 0 {
		goto r
	}
	Fn26629(m, b+76)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
s:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < av {
		goto f
	}
	q = b + 76
	r = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = int32(*(*int16)(unsafe.Add(a, uint32(b)+80)))
	if H < r {
		goto t
	}
	l = H >> 5
u:
	n = 11
	I = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if I&1 != 0 {
		g = 255
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)+8))
	s = base.I32_extend16_s(I)
	if s < 0 {
		goto v
	}
	o = s >> 5
w:
	if r < o {
		goto x
	}
	t = o
y:
	J = o - t
	if l < J {
		goto z
	}
	K = J
A:
	L = 0
	if L <= l {
		goto B
	}
	f = L
C:
	ay = *(*int32)(unsafe.Add(a, uint32(q)+16))
	N = 23938544
	az = base.B2i32(f < n)
	u = base.B2i32(n < f) - az
	if f < n {
		goto D
	}
	v = n
E:
	if v <= 0 {
		g = u
		goto d
	}
	if s&2 != 0 {
		goto F
	}
	O = ay
G:
	P = t<<1 + O
	if P == N {
		g = u
		goto d
	}
	w = P
	Q = v + 1
	x = N
H:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if R == S {
		goto I
	}
	g = int32(uint32(R-S)>>15) | 1
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23938544
	if base.I32_extend8_s(g) == 0 {
		d = c
		goto c
	}
	if uint32(F) < uint32(l0-F) {
		goto g
	}
	aA = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	Fn25323(m, b+76, b+12, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aC {
		goto J
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if W&1 != 0 {
		goto K
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	if X&1 != 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = base.I32_extend16_s(W)
	if Y < 0 {
		goto L
	}
	y = Y >> 5
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	z = base.I32_extend16_s(X)
	if z < 0 {
		goto N
	}
	Z = z >> 5
O:
	if y != Z {
		goto h
	}
	aa = b + 12
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if z&2 != 0 {
		goto P
	}
	ab = aK
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	if aM&2 != 0 {
		goto R
	}
	ac = aL
S:
	aN = Fn27942(m, ac, ab, y<<1)
	a = m.M
	aO = Fn26647(m, b+12)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if base.B2i32(aN == 0) == 0 {
		d = c
		goto c
	}
T:
	if l0 != 2 {
		goto g
	}
	aQ = Fn24715(m, b+76, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aS {
		goto f
	}
	A = aQ
	B = 23938698
U:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if C == 0 {
		goto V
	}
	ae = 2
	if ad == C {
		A = A + ae
		B = B + ae
		goto U
	}
V:
	if C-ad == 0 {
		d = c
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(j+c<<2))) = k
	d = c + 1
c:
	aV = Fn26647(m, b+76)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	af = k + 1
	if i != af {
		k = af
		c = d
		goto q
	}
	e = d
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn26639(m, b+76, 1, b+140, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	goto s
t:
	l = aw
	goto u
v:
	o = ax
	goto w
x:
	t = r
	goto y
z:
	K = l
	goto A
B:
	f = K
	goto C
D:
	v = f
	goto E
F:
	O = b + 82
	goto G
I:
	T = 2
	U = 1
	V = Q - U
	if U < V {
		w = w + T
		Q = V
		x = x + T
		goto H
	}
	g = u
	goto d
h:
	aT = Fn26647(m, b+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = c
	goto c
J:
	aD = Fn26647(m, b+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
K:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	aG = Fn26647(m, b+12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aF&1 != 0 {
		goto T
	}
	d = c
	goto c
L:
	y = aI
	goto M
N:
	Z = aJ
	goto O
P:
	ab = b + 82
	goto Q
R:
	ac = b + 18
	goto S
l:
	p = ag
	goto m
p:
	*(*int32)(unsafe.Add(a, _consts[115])) = e
	*(*int32)(unsafe.Add(a, _consts[116])) = p
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[117])) = e
	*(*int32)(unsafe.Add(a, _consts[118])) = p
	goto b
n:
	*(*int32)(unsafe.Add(a, _consts[119])) = e
	*(*int32)(unsafe.Add(a, _consts[120])) = p
	goto b
}
func Fn24874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var at, c, au, av, aw, ax, i, P, ay, Q, j, R, w, az, aA, p int32
	var aB, S, x, aC, aD, k, q, T, y, U, aE, V, aF, aG, W, X int32
	var e, aH, aI, aJ, aK, d, Y, aL, r, aM, aN, Z, aO, aa, aP, aQ int32
	var ab, z, aR, aS, aT, aU, aV, aW, aX, f, aY, ac, aZ, a0, b, a1 int32
	var ad, A, ae, B, C, D, af, a2, ag, a3, a4, a5, a6, E, F, ah int32
	var ai, aj, a7, a8, a9, ba, bb, bc, g, bd, ak, be, bf, h, al, G int32
	var s, bg, am, bh, bi, bj, bk, bl, bm, bn, t, bo, bp, bq, br, bs int32
	var bt, bu, bv, l, H, bw, an, n, ao, I, bx, by, u, bz, J, bA int32
	var bB, o, v, ap, K, aq, bC, ar, bD, bE, as, L int32
	var N, O int64
	_, _, _, _ = aZ, be, br, bt
	at = m.G0
	c = at - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+44))
	m.T0[av].(func(*base.Module, int32, int32, int32))(m, c+4, l2, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ax {
		goto c
	}
	i = c + 4
	P = 0
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ay <= P {
		X = P
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = 0
	x = *(*int32)(unsafe.Add(a, uint32(aB+S)))
	if S <= x {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	k = p
	q = aD + x&2147483647
d:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = q
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if T != 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+0)))
	W = aG
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = W
	X = 1
h:
	if X == 0 {
		goto c
	}
	e = 1
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 2 {
		goto n
	}
o:
	bv = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bv {
		goto c
	}
	l = c + 4
	H = 0
	if e < H {
		L = H
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bw <= e {
		L = H
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if an != 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	J = *(*int32)(unsafe.Add(a, uint32(bz+e<<2)))
	if 0 <= J {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	o = u
	v = bB + J&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = v
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ap != 0 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+e<<2)))
	as = bE
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = as
	L = 1
f:
	if L != 0 {
		e = e + 1
		goto m
	}
c:
	m.G0 = c + 32
	return
a:
	return
i:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, uint32(j)+20))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(Q+0))))
	if !(w < R) {
		aA = *(*int32)(unsafe.Add(a, uint32(j)+12))
		k = j
		q = aA + w - R
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = j
	q = az + w
	goto d
j:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k = p
	q = aC + x
	goto d
k:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(T+0))))
	U = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if U <= y {
		goto t
	}
	V = y
u:
	W = V | 1610612736
	goto l
t:
	aE = *(*int32)(unsafe.Add(a, uint32(k)+28))
	V = aE + (y - U)
	goto u
n:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Y = 0
	aL = m.G0
	r = aL + -64
	m.G0 = r
	aM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Y < aM {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = Fn26376(m, aN, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if Z == 0 {
		goto v
	}
	t = Z
w:
	if t == 23940668 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	m.T0[bp].(func(*base.Module, int32, int32, int32, int32, int32))(m, t, d, l2, l3, l4)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
b:
	m.G0 = r - -64
	goto o
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	bt = Fn26647(m, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	br = Fn26647(m, z)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
v:
	aa = Fn27955(m, d)
	a = m.M
	if uint32(aa) < 5 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if aP^1635018093|(aQ^58) != 0 {
		goto g
	}
	ab = 5
	z = Fn26638(m, r, d+ab, aa-ab)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+48))
	aU = Fn26680(m, z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn26376(m, aT, aU)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto z
	}
	ac = 23940668
A:
	aZ = Fn26647(m, z)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	h = ac
B:
	al = Fn27955(m, d)
	a = m.M
	G = al + 1
	s = Fn25405(m, G)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if s == 0 {
		goto C
	}
	if G != 0 {
		goto D
	}
E:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(s+al))) = uint8(am)
	bh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bh <= am {
		goto F
	}
G:
	if h == 23940668 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	m.T0[bj].(func(*base.Module, int32))(m, h)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
g:
	b = Fn26638(m, r, d, -1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if A < 0 {
		goto H
	}
	ae = A >> 5
I:
	if 0 < ae {
		goto J
	}
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+44))
	a9 = Fn26680(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn26376(m, a8, a9)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto L
	}
	ak = 23940668
M:
	be = Fn26647(m, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	h = ak
	goto B
z:
	f = Fn25405(m, 32)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if f == 0 {
		goto y
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(f))) = 23940288
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	ac = f
	goto A
H:
	ae = ad
	goto I
J:
	B = 0
	C = A
	D = Y
	af = ad
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if C&2 != 0 {
		goto O
	}
	ag = a2
P:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(ag+B))))
	if a3 == 58 {
		goto Q
	}
	E = C
	F = af
R:
	ah = D + 1
	ai = base.I32_extend16_s(E)
	if ai < 0 {
		goto S
	}
	aj = ai >> 5
T:
	if ah < aj {
		B = B + 2
		C = E
		D = ah
		af = F
		goto N
	}
	goto K
O:
	ag = b + 6
	goto P
Q:
	Fn26682(m, b, D, 47)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	E = a6
	F = a5
	goto R
S:
	aj = F
	goto T
L:
	g = Fn25405(m, 32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(g))) = 23940288
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	ak = g
	goto M
F:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn26378(m, bl, s, h, l4)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bn {
		goto b
	}
	t = h
	goto w
C:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto G
D:
	base.MemoryCopy(m, s, d, G)
	goto E
p:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+20))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(an+e<<1))))
	if !(I < ao) {
		by = *(*int32)(unsafe.Add(a, uint32(n)+12))
		o = n
		v = by + I - ao
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = n
	v = bx + I
	goto e
q:
	bA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	o = u
	v = bA + J
	goto e
r:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(ap+e<<1))))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if aq <= K {
		goto U
	}
	ar = K
V:
	as = ar | 1610612736
	goto s
U:
	bC = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ar = bC + (K - aq)
	goto V
}
func Fn24984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, an, b, ao, w, x, g, h, i, d, ap, y, z, aq, ar, j int32
	var as, A, B, at, au, av, k, C, D, E, F, aw, G, l, ax, e int32
	var H, f, ay, az, aA, I, J, aB, K, aC, aD, aE, L, N, n, O int32
	var P, aF, Q, aG, aH, o, R, aI, aJ, aK, S, p, T, aL, q, aM int32
	var aN, aO, aP, U, V, W, X, Y, Z, r, aa, ab, aQ, ac, aR, aS int32
	var s, ad, ae, t, aT, aU, aV, af, aW, aX, ag, ah, u, ai, aj, aY int32
	var ak, aZ, a0, v, al, a1, a2, a3 int32
	var am, a4, a5 int64
	_ = aO
	c = 0
	an = m.G0
	b = an - 144
	m.G0 = b
	am = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 20
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c < ao {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w <= 0 {
		goto b
	}
	x = b + 104
	g = b + 44
	h = c
	i = c
d:
	d = b + 136
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = 2
	z = *(*int32)(unsafe.Add(a, uint32(ap+i<<(uint(y)%32))))
	aq = *(*int32)(unsafe.Add(a, _consts[121]))
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	j = *(*int32)(unsafe.Add(a, uint32(aq+ar<<(uint(y)%32))))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == 0 {
		goto e
	}
	as = Fn27955(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
f:
	a4 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	A = b + 8
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	l = 0
i:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ax {
		goto b
	}
	if l == 0 {
		goto j
	}
	e = b + 16
	H = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if H != 0 {
		goto k
	}
	f = 9355702
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f == 0 {
		goto m
	}
	ay = Fn27955(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
n:
	a5 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	Fn23608(m, b+24, b, l3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(aB)
	if I == g {
		goto o
	}
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn24872(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < L {
		goto p
	}
q:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aI != 0 {
		goto r
	}
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S <= 0 {
		goto t
	}
	p = 0
	T = S
u:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	q = *(*int32)(unsafe.Add(a, uint32(aL+p)))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aM * aN
	aO = Fn23600(m, l0, q, l3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < U {
		W = 1
		goto v
	}
	V = T - 1
	if V != 0 {
		p = p + 4
		T = V
		goto u
	}
	W = h
v:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X < Y {
		goto w
	}
x:
	ae = base.B2i32(X < U)
	t = W
y:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if aT != 0 {
		goto z
	}
A:
	if ae == 0 {
		goto B
	}
	if t&1 != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn24872(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < ag {
		goto C
	}
D:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if a1 == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25407(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	m.G0 = b + 144
	return
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto f
g:
	at = *(*int32)(unsafe.Add(a, uint32(A)+4))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = av
	C = B
E:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E != 0 {
		goto F
	}
	F = 9355702
G:
	aw = Fn27958(m, F, au, at)
	a = m.M
	if aw == 0 {
		l = D
		goto i
	}
	G = C - 1
	if G != 0 {
		k = k + 4
		C = G
		goto E
	}
	goto h
F:
	F = E
	goto G
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto b
k:
	f = H
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto n
a:
	return
o:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	K = J << 2
	if K == 0 {
		goto c
	}
	base.MemoryCopy(m, x, g, K)
	goto c
p:
	N = 0
	n = N
	O = N
	P = L
H:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(aF+n)))
	if Q != 0 {
		goto I
	}
	o = P
J:
	R = O + 1
	if R < o {
		n = n + 4
		O = R
		P = o
		goto H
	}
	goto q
I:
	Fn24872(m, Q)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = aH
	goto J
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn25407(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto s
t:
	ae = 0
	t = h
	goto y
w:
	Z = 0
	r = Z
	aa = Z
	ab = Y
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ+r)))
	if ac != 0 {
		goto L
	}
	s = ab
M:
	ad = aa + 1
	if ad < s {
		r = r + 4
		aa = ad
		ab = s
		goto K
	}
	goto x
L:
	Fn24872(m, ac)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = aS
	goto M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn25407(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto A
B:
	af = i + 1
	if af == w {
		goto b
	}
	h = t
	i = af
	goto d
C:
	ah = 0
	u = ah
	ai = ah
	aj = ag
N:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(aY+u)))
	if ak != 0 {
		goto O
	}
	v = aj
P:
	al = ai + 1
	if al < v {
		u = u + 4
		ai = al
		aj = v
		goto N
	}
	goto D
O:
	Fn24872(m, ak)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = a0
	goto P
}
func Fn25600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, k, Q, v, R, S, T, U, V, l, b, W, w, e, X, x int32
	var y, c, i, z, Y, Z, aa, ab, A, n, ac, ad, ae, af, ag, o int32
	var B, ah, C, ai, aj, ak, al, D, E, f, am, F, G, H, an, g int32
	var d, p, ao, ap, aq, I, q, ar, as, at, au, av, r, J, aw, ax int32
	var s, K, ay, az, aA, h, j, t, L, N int32
	var u, O int64
	_ = R
	P = m.G0
	k = P - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23951760
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	v = 8
	R = Fn26640(m, l0+v, l1+v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = u
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+96)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+96)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+97)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+97)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+98)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+98)) = uint8(V)
	l = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	b = k + 12
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if l < W {
		h = l
		goto b
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = O
	w = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if w == 0 {
		goto e
	}
	c = w
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if 0 < i {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if D <= 0 {
		h = 1
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if E == 0 {
		goto i
	}
	g = D
	d = E
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if g <= 0 {
		s = p
		goto d
	}
	if 0 < p {
		s = p
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g <= ap {
		goto k
	}
	I = g << 3
	q = Fn25405(m, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if q == 0 {
		goto l
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if as != 0 {
		goto m
	}
n:
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	r = I
	J = q
o:
	if r != 0 {
		goto p
	}
q:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	s = ax
d:
	K = 0
	if K < s {
		h = K
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aA
	h = 1
b:
	j = h
c:
	if j == 0 {
		goto r
	}
s:
	m.G0 = k + 16
	return l0
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	j = 0
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	j = 0
	goto c
e:
	e = Fn25405(m, 524)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e != 0 {
		base.MemoryFill(m, e+8, int32(0), int32(516))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 32
		y = e + 12
		*(*int32)(unsafe.Add(a, uint32(e))) = y
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = y
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e
		c = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x
	j = x
	goto c
g:
	z = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if z < Y {
		h = z
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i <= aa {
		goto u
	}
	A = i << 4
	n = Fn25405(m, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if n == 0 {
		goto t
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ad != 0 {
		goto v
	}
w:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = A
	B = n
x:
	if o != 0 {
		goto y
	}
z:
	C = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if C < ai {
		h = C
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = al
	goto h
u:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	o = i << 4
	B = ab
	goto x
v:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn25407(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto w
y:
	ah = *(*int32)(unsafe.Add(a, uint32(Z)))
	base.MemoryCopy(m, B, ah, o)
	goto z
i:
	f = Fn25405(m, 80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if f != 0 {
		G = 8
		base.MemoryFill(m, f+G, int32(0), int32(72))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
		H = f + 16
		*(*int32)(unsafe.Add(a, uint32(f))) = H
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = H
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
		an = *(*int32)(unsafe.Add(a, uint32(l1)+92))
		g = an
		d = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = F
	j = F
	goto c
k:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	r = g << 3
	J = aq
	goto o
m:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn25407(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto n
p:
	aw = *(*int32)(unsafe.Add(a, uint32(ao)))
	base.MemoryCopy(m, J, aw, r)
	goto q
r:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+95)) = t
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if L&1 != 0 {
		goto A
	}
	N = L & 30
B:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(N)
	goto s
A:
	N = 2
	goto B
}
func Fn26198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, f, c, e, g, d, h, n, o, p, q, r, i, s, J, t int32
	var u, K, v, j, L, w, x, N, O, y, P, Q, z, A, B, R int32
	var S, T, U, V, C, D, k, W, X, l, E, F, Y, G, H, Z int32
	var aa, ab, ac, b int32
	_ = J
	I = m.G0
	f = I - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) <= uint32(c) {
		goto d
	}
	g = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 31 < base.I32_extend8_s(d) {
		b = d
		goto a
	}
	h = d & 255
	if 25 < uint32(h) {
		goto c
	}
	if int32(1)<<(uint(h)%32)&33564161 != 0 {
		b = d
		goto a
	}
	if h != 15 {
		goto e
	}
	o = c + 2
	if uint32(e) < uint32(o) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	p = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	q = p & 255
	if p < 0 {
		goto g
	}
	r = q - 32
h:
	b = r
a:
	m.G0 = f + 16
	return b
b:
	b = 65535
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	goto b
c:
	if uint32(h) <= 32 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(V)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+80)))
	k = *(*int32)(unsafe.Add(a, uint32(C+D<<2)))
	if 16 <= uint32(D) {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)+36))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab+d<<2))))
	b = ac
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	J = base.B2i32(i == 246)
	if i == 246 {
		goto l
	}
	t = i
m:
	if i == 246 {
		goto n
	}
	u = s
o:
	b = t&255<<8 | u&255
	goto a
e:
	if h != 20 {
		goto c
	}
	n = c + 3
	if uint32(n) <= uint32(e) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	goto b
g:
	r = q
	goto h
l:
	t = s
	goto m
n:
	u = 0
	goto o
i:
	if uint32(d&255) <= 19 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10
	b = 0
	goto a
r:
	if 16 <= uint32(d&255) {
		goto s
	}
	z = c + 2
	if uint32(e) < uint32(z) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	B = base.I32_extend8_s(A)
	if B < 0 {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(d)
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = Fn26288(m, T, f+14, 2)
	a = m.M
	b = U
	goto a
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(K)+8))
	j = *(*int32)(unsafe.Add(a, uint32(v+d<<2)))
	if j != 0 {
		goto r
	}
	goto q
s:
	if uint32(e) < uint32(c+3) {
		goto v
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if d == L {
		goto w
	}
	y = 2
	P = Fn26288(m, j, g, y)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q + y
	b = P
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	goto b
w:
	w = c + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	x = 1
	N = Fn26288(m, j, w, x)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O + x
	b = N
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	goto b
u:
	R = *(*int32)(unsafe.Add(a, uint32(j)+36))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R+A<<2))))
	b = S
	goto a
j:
	W = *(*int32)(unsafe.Add(a, uint32(k)+36))
	X = *(*int32)(unsafe.Add(a, uint32(W+base.I32_extend8_s(d)&255<<2)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if int32(uint32(X^-1)>>31) == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(G) < uint32(l+1) {
		goto y
	}
	H = 1
	Z = Fn26288(m, k, l-H, 2)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa + H
	b = Z
	goto a
x:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if !(uint32(E) < uint32(l)) {
		F = 1
		Y = Fn26288(m, k, l-F, F)
		a = m.M
		b = Y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	goto b
}
func Fn26523(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, y, k, c, z, af, h, f, r, l, A, ag, B, s, d, C int32
	var ah, D, E, ai, F, aj, G, ak, H, t, n, I, al, J, K, u int32
	var i, am, L, an, N, ao, O, ap, P, v, o, Q, p, w, j, aq int32
	var R, ar, S, as, T, at, U, g, V, W, e, X, au, Y, Z, av int32
	var aa, aw, ab, ax, x, ac, q, ad, ay, ae int32
	b = l1 & 63
	y = 1
	k = l1 >> 6
	c = y << (uint(k) % 32)
	if l2 == l1+y {
		goto b
	}
	h = l2 & 63
	f = l2 >> 6
	if f == k {
		goto c
	}
	if b != 0 {
		goto d
	}
	v = k
e:
	if v < f {
		goto f
	}
g:
	if h == 0 {
		goto a
	}
	if f == 32 {
		goto h
	}
	g = int32(1) << (uint(f) % 32)
i:
	V = l2 & 3
	W = 0
	if 4 <= uint32(h) {
		goto j
	}
	ac = W
k:
	q = l0 + ac<<2
	ad = V
l:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ay | g
	ae = ad - 1
	if ae != 0 {
		q = q + 4
		ad = ae
		goto l
	}
a:
	return
b:
	z = l0 + b<<2
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = int32(int64(af) | int64(c))
	return
c:
	if uint32(h) <= uint32(b) {
		goto a
	}
	r = (l2 - l1) & 3
	if r != 0 {
		goto m
	}
	s = b
n:
	if 4294967292 < uint32(b-h) {
		goto a
	}
	d = l0 + s<<2
	C = h - s
o:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(int64(ah) | int64(c))
	D = 4
	E = d + D
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = int32(int64(ai) | int64(c))
	F = d + 8
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = int32(int64(aj) | int64(c))
	G = d + 12
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = int32(int64(ak) | int64(c))
	H = C - D
	if H != 0 {
		d = d + 16
		C = H
		goto o
	}
	goto a
m:
	l = l0 + b<<2
	A = r
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = int32(int64(ag) | int64(c))
	B = A - 1
	if B != 0 {
		l = l + 4
		A = B
		goto p
	}
	s = b + r
	goto n
d:
	t = (0 - l1) & 3
	if t != 0 {
		goto q
	}
	K = b
r:
	if 3 <= uint32(b^63) {
		goto s
	}
t:
	v = k + 1
	goto e
q:
	n = l0 + b<<2
	I = t
u:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(int64(al) | int64(c))
	J = I - 1
	if J != 0 {
		n = n + 4
		I = J
		goto u
	}
	K = b + t
	goto r
s:
	u = K << 2
v:
	i = l0 + u
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = int32(int64(am) | int64(c))
	L = i + 4
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = int32(int64(an) | int64(c))
	N = i + 8
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = int32(int64(ao) | int64(c))
	O = i + 12
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = int32(int64(ap) | int64(c))
	P = u + 16
	if P != 256 {
		u = P
		goto v
	}
	goto t
f:
	o = -1
	if 32 <= f {
		goto w
	}
	Q = int32(int64(o<<(uint(f)%32)) ^ int64(o))
x:
	p = o << (uint(v) % 32) & Q
	w = 0
y:
	j = l0 + w
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aq | p
	R = j + 4
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ar | p
	S = j + 8
	as = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = as | p
	T = j + 12
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = at | p
	U = w + 16
	if U != 256 {
		w = U
		goto y
	}
	goto g
w:
	Q = o
	goto x
h:
	g = -2147483648
	goto i
j:
	e = l0
	X = W
z:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = au | g
	Y = 4
	Z = e + Y
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = av | g
	aa = e + 8
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw | g
	ab = e + 12
	ax = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ax | g
	x = X + Y
	if l2&60 != x {
		e = e + 16
		X = x
		goto z
	}
	if V == 0 {
		goto a
	}
	ac = x
	goto k
}
func Fn26600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, W, c, X, Y, D, E, j, Z, b, aa, ab, ac, ad, ae, F int32
	var af, d, ag, ah, r, s, k, G, t, ai, aj, ak, al, am, an, l int32
	var H, I, ao, J, ap, aq, ar, as, at, K, au, av, u, e, v, aw int32
	var L, ax, ay, N, w, n, az, aA, O, aB, P, x, f, o, aC, aD int32
	var Q, aE, aF, p, q, R, aG, aH, aI, aJ, y, z, S, T, aK, aL int32
	var aM, g, h, U, V, aN, A, B int32
	var C int64
	_, _, _, _, _ = ah, au, aE, aG, aI
	i = 0
	W = m.G0
	c = W - 32
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < X {
		A = i
		B = c
		goto d
	}
	if 76 <= uint32(l0) {
		goto i
	}
	Fn26494(m, 25708796)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = l0 << 2
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[122])))
	if E == 0 {
		goto j
	}
	U = E
	V = c
k:
	aN = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn27779(m, aN)
	a = m.M
	A = U
	B = V
d:
	m.G0 = B + 32
	return A
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	A = i
	B = c
	goto d
a:
	return 0
j:
	j = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < Z {
		g = j
		h = c
		goto b
	}
	b = Fn25405(m, 152)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if b == 0 {
		goto l
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307000
	if 6 < uint32(l0-65) {
		goto m
	}
	ac = Fn26591(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ae {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 18078
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 18079
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 18080
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	F = c + 8
	af = m.G0
	d = af - 112
	m.G0 = d
	if uint32(l0-72) < 4294967289 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ag {
		goto c
	}
	ah = base.B2i32(l0 == 71)
	if l0 == 71 {
		goto o
	}
	r = l0
p:
	if l0 == 71 {
		goto q
	}
	s = l0
r:
	if uint32(s) < uint32(r) {
		goto c
	}
	k = r
s:
	G = *(*int32)(unsafe.Add(a, uint32(ac-252+k<<2)))
	if G != 0 {
		goto t
	}
u:
	if k != s {
		k = k + 1
		goto s
	}
c:
	m.G0 = d + 112
	K = l0 - 65
	switch K {
	case 0, 6:
		u = b
		goto v
	default:
	}
	au = Fn26581(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = 0
v:
	switch K {
	case 0, 6:
		e = u
		goto e
	default:
		y = b
		z = u
	}
w:
	if z == 0 {
		g = y
		h = c
		goto b
	}
	S = z
	T = y
x:
	aK = Fn26540(m, S)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn24872(m, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = T
	h = c
b:
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[122]))) = g
	U = g
	V = h
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	g = j
	h = c
	goto b
e:
	v = Fn26594(m, l0, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L < ax {
		y = L
		z = e
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)+16))
	N = base.I32_div_s(ay, int32(2))
	if N <= 0 {
		goto f
	}
	w = -1
	n = i
y:
	az = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(az+n<<3+4)))
	O = aA - 1
	aB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	P = *(*int32)(unsafe.Add(a, uint32(aB+n<<3)))
	if P <= O {
		goto z
	}
	q = w
A:
	R = n + 1
	if R != N {
		w = q
		n = R
		goto y
	}
	if q < 0 {
		goto f
	}
	aG = Fn26530(m, e, q, 1114111)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
f:
	aI = Fn26581(m, e)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = e
	h = c
	goto b
m:
	e = b
	goto e
n:
	S = b
	T = j
	goto x
o:
	r = 65
	goto p
q:
	s = 70
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	t = Fn26092(m, d+12, d+8, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aj
	ak = Fn26094(m, t, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto g
	}
B:
	Fn26093(m, t)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto u
g:
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+52))
	l = int32(*(*int16)(unsafe.Add(a, uint32(d)+40)))
	if l&2 != 0 {
		goto C
	}
	H = an
D:
	if l&17 != 0 {
		goto E
	}
	I = H
F:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if l < 0 {
		goto G
	}
	J = l >> 5
H:
	ap = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.T0[ap].(func(*base.Module, int32, int32, int32))(m, am, I, J)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn26094(m, t, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto g
	}
	goto B
C:
	H = d + 42
	goto D
E:
	I = 0
	goto F
G:
	J = ao
	goto H
z:
	x = P - 1
	f = w
I:
	o = x + 1
	aC = Fn26709(m, o, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto J
	}
	if f < 0 {
		p = f
		goto h
	}
	aE = Fn26530(m, e, f, x)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	p = -1
h:
	if o != O {
		x = o
		f = p
		goto I
	}
	q = p
	goto A
J:
	if f < 0 {
		goto K
	}
	Q = f
L:
	p = Q
	goto h
K:
	Q = o
	goto L
}
func Fn27158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, D, aj, ak, al, am, E, F, p, w, q, an, s, ao, e, ap int32
	var aq, d, ar, c, as, G, H, t, at, au, av, I, J, K, aw, ax int32
	var L, u, ay, az, aA, N, O, P, aB, aC, Q, aD, aE, aF, x, b int32
	var aG, aH, i, R, v, aI, aJ, aK, aL, S, aM, aN, j, aO, aP, aQ int32
	var aR, aS, y, aT, aU, T, U, aV, aW, V, f, g, aX, aY, r, W int32
	var X, aZ, a0, a1, a2, Y, Z, aa, ab, ac, k, l, z, a3, a4, a5 int32
	var ad, ae, a6, a7, n, h, o, a8, A, af, ag, a9, B, C, ah int32
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+478)))
	if ai == 1 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if am == -1 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	if l1 <= 0 {
		n = 0
		h = F
		o = E
		goto d
	}
	p = l1
	w = F
	q = E
g:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+707)))
	if an == 1 {
		goto p
	}
	aX = Fn27179(m, l0, q, p)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	r = aX
q:
	if r < 0 {
		goto r
	}
	Y = w - r
	Z = r + q
	aa = 0
	ab = p - r
	if ab <= aa {
		n = aa
		h = Y
		o = Z
		goto d
	}
	ac = ab
	k = Y
	l = Z
s:
	z = -1
	a3 = Fn27159(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 < 0 {
		n = z
		h = k
		o = l
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+275)))
	if a5 != 0 {
		goto t
	}
	ad = 1
	ae = Fn27160(m, l0, ad, ad, -1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if ae < 0 {
		n = z
		h = k
		o = l
		goto d
	}
	if ae != 0 {
		p = ac
		w = k
		q = l
		goto g
	}
	Fn27161(m, l0, 8917494, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	n = z
	h = k
	o = l
d:
	if h <= 0 {
		goto h
	}
	if h == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	base.MemoryCopy(m, a8, o, h)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+660)) = h
	A = n
i:
	return A
o:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+478)) = uint8(af)
	ag = 9316294
	a9 = Fn27955(m, ag)
	a = m.M
	B = a9 + af
	C = Fn27977(m, B)
	a = m.M
	if C == 0 {
		goto j
	}
	if B == 0 {
		goto j
	}
	base.MemoryCopy(m, C, ag, B)
j:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+660)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = C
	return ah
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+660)) = 0
	D = -1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if aj != D {
		goto u
	}
v:
	return 0
u:
	ak = Fn27159(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak < 0 {
		A = D
		goto i
	}
	goto v
a:
	return 0
p:
	s = 0
	ao = m.G0
	e = ao - 304
	m.G0 = e
	*(*int32)(unsafe.Add(a, _consts[81])) = s
	Fn14946(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	d = Fn13495(m, aq, q, p)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	if c != 0 {
		goto w
	}
	b = base.B2i32(d <= 0)
b:
	if d < 0 {
		goto k
	}
	if b != 0 {
		goto k
	}
	f = d
	g = s
c:
	*(*int32)(unsafe.Add(a, _consts[81])) = g
	m.G0 = e + 304
	r = f
	goto q
w:
	if 0 < d {
		x = 0
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as != 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+124))
	switch G - 1 {
	case 0:
		x = G
		goto e
	case 1:
		goto f
	default:
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if H == 3 {
		goto y
	}
	L = H
z:
	if L == 2 {
		goto A
	}
B:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Q = aC - 4
	if uint32(Q) < 5 {
		goto C
	}
l:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aD&2 == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if aE != 0 {
		goto f
	}
	b = 6
	goto b
e:
	b = x
	goto b
x:
	b = 1
	goto b
C:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[124]))))
	x = aF
	goto e
f:
	b = 5
	goto b
y:
	t = *(*int32)(unsafe.Add(a, uint32(c)+40))
	at = Fn14235(m, t, 1)
	a = m.M
	if at != 0 {
		goto D
	}
	au = Fn14235(m, t, 2)
	a = m.M
	if au != 0 {
		goto E
	}
	av = Fn14235(m, t, 4)
	a = m.M
	if av != 0 {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw != 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+52))
	L = ax
	goto z
D:
	b = 2
	goto b
E:
	b = 3
	goto b
F:
	I = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if I == 3 {
		goto G
	}
	J = 5
H:
	if I == 2 {
		goto I
	}
	K = J
J:
	b = K
	goto b
G:
	J = 8
	goto H
I:
	K = 7
	goto J
A:
	u = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ay = Fn14235(m, u, 2)
	a = m.M
	if ay != 0 {
		goto K
	}
	az = Fn14235(m, u, 1)
	a = m.M
	if az != 0 {
		goto L
	}
	aA = Fn14235(m, u, 4)
	a = m.M
	if aA != 0 {
		goto M
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB != 0 {
		goto l
	}
	goto B
K:
	b = 3
	goto b
L:
	b = 2
	goto b
M:
	N = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if N == 3 {
		goto N
	}
	O = 5
O:
	if N == 2 {
		goto P
	}
	P = O
Q:
	b = P
	goto b
N:
	O = 8
	goto O
P:
	P = 7
	goto Q
k:
	aG = Fn14949(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	switch b {
	case 0:
		goto R
	case 1:
		goto S
	case 2, 3:
		f = 0
		g = s
		goto c
	default:
	case 5:
		goto T
	case 6:
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	Fn27161(m, l0, 8961149, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
V:
	V = -1
W:
	f = V
	g = 15
	goto c
U:
	Fn27161(m, l0, 8403674, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto V
S:
	y = Fn27198(m, aG)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	Fn27161(m, l0, 8571525, e+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	T = -1
	U = 15
	if y == 25521744 {
		f = T
		g = U
		goto c
	}
	Fn27978(m, y)
	a = m.M
	f = T
	g = U
	goto c
T:
	if 0 <= d {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, _consts[81]))
	if j == 0 {
		goto m
	}
	if base.B2i32(j != 64)&base.B2i32(j != 15) == 0 {
		goto X
	}
	aP = Fn27317(m, j, e+48, 256)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aP
	Fn27161(m, l0, 8571539, e+16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	f = d
	g = j
	goto c
R:
	if 0 <= d {
		goto Y
	}
	i = l0 + 724
	R = 9315521
	v = Fn27955(m, R)
	a = m.M
	aI = Fn27190(m, i, v)
	a = m.M
	if aI != 0 {
		goto Z
	}
aa:
	f = d
	g = 15
	goto c
Y:
	f = d
	g = s
	goto c
Z:
	if v != 0 {
		goto ab
	}
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = aL + v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = S
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+S))) = uint8(aN)
	goto aa
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	base.MemoryCopy(m, aJ+aK, R, v)
	goto ac
m:
	Fn27161(m, l0, 8906048, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	V = -1
	goto W
X:
	Fn27161(m, l0, 9215811, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	f = d
	g = j
	goto c
r:
	W = *(*int32)(unsafe.Add(a, _consts[81]))
	if W == 27 {
		goto g
	}
	if W == 6 {
		ac = p
		k = w
		l = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+660)) = 0
	X = -1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if aZ != X {
		goto ad
	}
ae:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+478)))
	return 0 - (a2 ^ 1)
ad:
	a0 = Fn27159(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 < 0 {
		A = X
		goto i
	}
	goto ae
t:
	n = 1
	h = k
	o = l
	goto d
}
func Fn27497(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var aU, cY, cZ, aV, c0, aW, c1, c2, c3, cp, c4, c5, c6, eD, eE, eF int64
	var eG, cq, c7, eH, eI, eJ, eK, cr, aX, c8, c9, da, cs, db, dc, dd int64
	var de, df, ct, dg, dh, di int64
	var eL, b, dj, bz, bA, bB, eM, eN, eO, eP, dk, cu, cv, eQ, dl, g int32
	var bC, cw, dm, dn, aY, aZ, a0, a1, a2, a3, a4, e, eR, eS, c, do int32
	var eT, aH, h, i, j, bD, cx, dp, eU, af, ag, k, l, n, cy, a5 int32
	var G, eV, dq, eW, dr, ah, H, eX, ds, eY, dt, ai, I, eZ, du, e0 int32
	var dv, aj, J, e1, dw, e2, dx, K, ak, e3, dy, e4, dz, L, al, e5 int32
	var dA, e6, dB, N, am, e7, dC, e8, dD, O, an, e9, dE, fa, dF, P int32
	var ao, fb, cz, fc, dG, Q, ap, fd, cA, fe, dH, R, aq, ff, cB, fg int32
	var dI, S, ar, fh, cC, fi, dJ, as, aI, fj, cD, fk, dK, aN, aR, fl int32
	var cE, fm, dL, a6, a7, fn, cF, fo, dM, dN, fp, dO, bE, o, p, q int32
	var bF, r, s, t, aJ, bG, aO, bH, a8, bI, bJ, a9, bK, bL, ba, bM int32
	var bN, bb, bO, bP, bc, bQ, bR, bd, be, bS, cG, bf, fq, bT, fr, bU int32
	var fs, bV, ft, bW, fu, fv, dP, fw, fx, dQ, fy, fz, dR, fA, fB, dS int32
	var fC, fD, dT, fE, fF, dU, fG, fH, dV, fI, fJ, dW, cH, bX, cI, dX int32
	var dY, bg, bh, bi, bj, bk, bl, bm, f, fK, fL, d, dZ, fM, aK, u int32
	var v, w, bY, cJ, d0, fN, at, au, x, y, z, cK, bn, T, fO, d1 int32
	var fP, d2, av, U, fQ, d3, fR, d4, aw, V, fS, d5, fT, d6, ax, W int32
	var fU, d7, fV, d8, X, ay, fW, d9, fX, ea, Y, az, fY, eb, fZ, ec int32
	var Z, aA, f0, ed, f1, ee, aa, aB, f2, ef, f3, eg, ab, aC, f4, cL int32
	var f5, eh, ac, aD, f6, cM, f7, ei, ad, aE, f8, cN, f9, ej, ae, aF int32
	var ga, cO, gb, ek, aG, aL, gc, cP, gd, el, aP, aS, ge, cQ, gf, em int32
	var bo, bp, gg, cR, gh, en, eo, gi, ep, bZ, A, B, C, b0, D, E int32
	var F, aM, b1, aQ, b2, bq, b3, b4, br, b5, b6, bs, b7, b8, bt, b9 int32
	var ca, bu, cb, cc, bv, bw, cd, cS, bx, gj, ce, gk, cf, gl, cg, gm int32
	var ch, gn, gp, eq, gq, gr, er, gs, gt, es, gu, gv, et, gw, gx, eu int32
	var gy, gz, ev, gA, gB, ew, gC, gD, ex, cT, ci, cj, ck, gE, gF, gG int32
	var gH, ey, cU, cV, gI, ez, gJ, by, aT, gK, cl, gL, gM, gN, eA, cm int32
	var cn, co, gO, gP, gQ, gR, eB, cW, cX, gS, eC int32
	aU = 0
	eL = m.G0
	b = eL - 288
	m.G0 = b
	if l2 == aU {
		goto a
	}
	dj = l0 + 32
	cY = *(*int64)(unsafe.Add(a, uint32(dj)))
	cZ = 3
	*(*int64)(unsafe.Add(a, uint32(dj))) = cY + l2<<(uint(cZ)%64)
	aV = int64(uint64(cY) >> (uint(cZ) % 64))
	c0 = aV & 63
	aW = 64 - c0
	if uint64(aW) <= uint64(l2) {
		goto c
	}
	de = l2 & 3
	if 4 <= uint64(l2) {
		goto d
	}
	dg = aU
e:
	eB = base.I32_wrap_i64(dg)
	cW = base.I32_wrap_i64(aV)&63 + eB + l0 + 40
	cX = l1 + eB
	dh = de
f:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(gS)
	eC = 1
	di = dh - 1
	if di != 0 {
		cW = cW + eC
		cX = cX + eC
		dh = di
		goto f
	}
a:
	m.G0 = b + 288
	return
c:
	c1 = 3
	c2 = aW & c1
	if uint64(c1) <= uint64(c0^63) {
		goto g
	}
	c4 = aU
h:
	dk = base.I32_wrap_i64(c4)
	cu = base.I32_wrap_i64(aV)&63 + dk + l0 + 40
	cv = l1 + dk
	c5 = c2
i:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(eQ)
	dl = 1
	c6 = c5 - 1
	if c6 != 0 {
		cu = cu + dl
		cv = cv + dl
		c5 = c6
		goto i
	}
j:
	g = b + 256
	bC = 0
k:
	cw = *(*int32)(unsafe.Add(a, uint32(l0+40+bC)))
	dm = 8
	*(*int32)(unsafe.Add(a, uint32(b+bC))) = int32(uint32((cw^base.I32_rotr(cw, int32(16)))&-16711936)>>(uint(dm)%32)) ^ base.I32_rotr(cw, dm)
	dn = bC + 4
	if dn != 64 {
		bC = dn
		goto k
	}
	eD = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(g))) = eG
	aY = b + 276
	aZ = b + 280
	a0 = b + 272
	a1 = b + 284
	a2 = b + 268
	a3 = b + 260
	a4 = b + 264
	e = -192
l:
	eR = *(*int32)(unsafe.Add(a, uint32(a1)))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	c = b + e
	do = c + 192
	eT = *(*int32)(unsafe.Add(a, uint32(do)))
	aH = *(*int32)(unsafe.Add(a, uint32(a0)))
	h = 26
	i = 21
	j = 7
	bD = *(*int32)(unsafe.Add(a, uint32(aY)))
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dp = eR + (eS + (eT + (base.I32_rotl(aH, h) ^ base.I32_rotl(aH, i) ^ base.I32_rotl(aH, j))) + (aH&(bD^cx) ^ cx))
	eU = *(*int32)(unsafe.Add(a, uint32(a2)))
	af = dp + eU
	*(*int32)(unsafe.Add(a, uint32(a2))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	k = 30
	l = 19
	n = 10
	cy = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	G = base.I32_rotl(ag, k) ^ base.I32_rotl(ag, l) ^ base.I32_rotl(ag, n) + dp + ((cy|a5)&ag | cy&a5)
	*(*int32)(unsafe.Add(a, uint32(a1))) = G
	eV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	dq = c + 196
	eW = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = eV + (eW + (cx + (bD ^ af&(bD^aH)) + (base.I32_rotl(af, h) ^ base.I32_rotl(af, i) ^ base.I32_rotl(af, j))))
	ah = cy + dr
	*(*int32)(unsafe.Add(a, uint32(a4))) = ah
	H = G&(ag|a5) | ag&a5 + dr + (base.I32_rotl(G, k) ^ base.I32_rotl(G, l) ^ base.I32_rotl(G, n))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = H
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	ds = c + 200
	eY = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = eX + (bD + eY) + (aH ^ ah&(aH^af)) + (base.I32_rotl(ah, h) ^ base.I32_rotl(ah, i) ^ base.I32_rotl(ah, j))
	ai = a5 + dt
	*(*int32)(unsafe.Add(a, uint32(a3))) = ai
	I = H&(G|ag) | G&ag + (base.I32_rotl(H, k) ^ base.I32_rotl(H, l) ^ base.I32_rotl(H, n)) + dt
	*(*int32)(unsafe.Add(a, uint32(aY))) = I
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	du = c + 204
	e0 = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = eZ + (aH + e0) + (ai&(ah^af) ^ af) + (base.I32_rotl(ai, h) ^ base.I32_rotl(ai, i) ^ base.I32_rotl(ai, j))
	aj = ag + dv
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	J = I&(G|H) | G&H + (base.I32_rotl(I, k) ^ base.I32_rotl(I, l) ^ base.I32_rotl(I, n)) + dv
	*(*int32)(unsafe.Add(a, uint32(a0))) = J
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	dw = c + 208
	e2 = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = e1 + (e2 + af) + (aj&(ah^ai) ^ ah) + (base.I32_rotl(aj, h) ^ base.I32_rotl(aj, i) ^ base.I32_rotl(aj, j))
	K = dx + (J&(I|H) | I&H + (base.I32_rotl(J, k) ^ base.I32_rotl(J, l) ^ base.I32_rotl(J, n)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = K
	ak = G + dx
	*(*int32)(unsafe.Add(a, uint32(a1))) = ak
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	dy = c + 212
	e4 = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = e3 + (e4 + ah) + (ak&(aj^ai) ^ ai) + (base.I32_rotl(ak, h) ^ base.I32_rotl(ak, i) ^ base.I32_rotl(ak, j))
	L = dz + (K&(I|J) | I&J + (base.I32_rotl(K, k) ^ base.I32_rotl(K, l) ^ base.I32_rotl(K, n)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = L
	al = dz + H
	*(*int32)(unsafe.Add(a, uint32(aZ))) = al
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	dA = c + 216
	e6 = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = e5 + (e6 + ai) + (al&(aj^ak) ^ aj) + (base.I32_rotl(al, h) ^ base.I32_rotl(al, i) ^ base.I32_rotl(al, j))
	N = dB + (L&(J|K) | J&K + (base.I32_rotl(L, k) ^ base.I32_rotl(L, l) ^ base.I32_rotl(L, n)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = N
	am = I + dB
	*(*int32)(unsafe.Add(a, uint32(aY))) = am
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	dC = c + 220
	e8 = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = e7 + (e8 + aj) + (am&(al^ak) ^ ak) + (base.I32_rotl(am, h) ^ base.I32_rotl(am, i) ^ base.I32_rotl(am, j))
	O = dD + (N&(L|K) | L&K + (base.I32_rotl(N, k) ^ base.I32_rotl(N, l) ^ base.I32_rotl(N, n)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	an = J + dD
	*(*int32)(unsafe.Add(a, uint32(a0))) = an
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	dE = c + 224
	fa = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = e9 + (fa + ak) + (an&(al^am) ^ al) + (base.I32_rotl(an, h) ^ base.I32_rotl(an, i) ^ base.I32_rotl(an, j))
	P = dF + (O&(L|N) | L&N + (base.I32_rotl(O, k) ^ base.I32_rotl(O, l) ^ base.I32_rotl(O, n)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	ao = K + dF
	*(*int32)(unsafe.Add(a, uint32(a2))) = ao
	fb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	cz = c + 228
	fc = *(*int32)(unsafe.Add(a, uint32(cz)))
	dG = fb + (fc + al) + (ao&(an^am) ^ am) + (base.I32_rotl(ao, h) ^ base.I32_rotl(ao, i) ^ base.I32_rotl(ao, j))
	Q = dG + (P&(O|N) | O&N + (base.I32_rotl(P, k) ^ base.I32_rotl(P, l) ^ base.I32_rotl(P, n)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Q
	ap = L + dG
	*(*int32)(unsafe.Add(a, uint32(a4))) = ap
	fd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	cA = c + 232
	fe = *(*int32)(unsafe.Add(a, uint32(cA)))
	dH = fd + (am + fe) + (ap&(an^ao) ^ an) + (base.I32_rotl(ap, h) ^ base.I32_rotl(ap, i) ^ base.I32_rotl(ap, j))
	R = dH + (Q&(O|P) | O&P + (base.I32_rotl(Q, k) ^ base.I32_rotl(Q, l) ^ base.I32_rotl(Q, n)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = R
	aq = N + dH
	*(*int32)(unsafe.Add(a, uint32(a3))) = aq
	ff = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	cB = c + 236
	fg = *(*int32)(unsafe.Add(a, uint32(cB)))
	dI = ff + fg + an + (aq&(ap^ao) ^ ao) + (base.I32_rotl(aq, h) ^ base.I32_rotl(aq, i) ^ base.I32_rotl(aq, j))
	S = dI + (R&(P|Q) | P&Q + (base.I32_rotl(R, k) ^ base.I32_rotl(R, l) ^ base.I32_rotl(R, n)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = S
	ar = O + dI
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	fh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	cC = c + 240
	fi = *(*int32)(unsafe.Add(a, uint32(cC)))
	dJ = fh + fi + ao + (ar&(ap^aq) ^ ap) + (base.I32_rotl(ar, h) ^ base.I32_rotl(ar, i) ^ base.I32_rotl(ar, j))
	as = dJ + (S&(R|Q) | R&Q + (base.I32_rotl(S, k) ^ base.I32_rotl(S, l) ^ base.I32_rotl(S, n)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = as
	aI = P + dJ
	*(*int32)(unsafe.Add(a, uint32(a1))) = aI
	fj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	cD = c + 244
	fk = *(*int32)(unsafe.Add(a, uint32(cD)))
	dK = fj + fk + ap + (aI&(ar^aq) ^ aq) + (base.I32_rotl(aI, h) ^ base.I32_rotl(aI, i) ^ base.I32_rotl(aI, j))
	aN = dK + (as&(R|S) | R&S + (base.I32_rotl(as, k) ^ base.I32_rotl(as, l) ^ base.I32_rotl(as, n)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = aN
	aR = Q + dK
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aR
	fl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	cE = c + 248
	fm = *(*int32)(unsafe.Add(a, uint32(cE)))
	dL = fl + fm + aq + (aR&(ar^aI) ^ ar) + (base.I32_rotl(aR, h) ^ base.I32_rotl(aR, i) ^ base.I32_rotl(aR, j))
	a6 = dL + (aN&(as|S) | as&S + (base.I32_rotl(aN, k) ^ base.I32_rotl(aN, l) ^ base.I32_rotl(aN, n)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a6
	a7 = R + dL
	*(*int32)(unsafe.Add(a, uint32(aY))) = a7
	fn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	cF = c + 252
	fo = *(*int32)(unsafe.Add(a, uint32(cF)))
	dM = fn + fo + ar + (a7&(aI^aR) ^ aI) + (base.I32_rotl(a7, h) ^ base.I32_rotl(a7, i) ^ base.I32_rotl(a7, j))
	dN = dM + (a6&(aN|as) | aN&as + (base.I32_rotl(a6, k) ^ base.I32_rotl(a6, l) ^ base.I32_rotl(a6, n)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	*(*int32)(unsafe.Add(a, uint32(a0))) = S + dM
	if e != 0 {
		goto m
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = fv + dN
	dP = l0 + 4
	fw = *(*int32)(unsafe.Add(a, uint32(dP)))
	fx = *(*int32)(unsafe.Add(a, uint32(b+260)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = fw + fx
	dQ = l0 + 8
	fy = *(*int32)(unsafe.Add(a, uint32(dQ)))
	fz = *(*int32)(unsafe.Add(a, uint32(b+264)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = fy + fz
	dR = l0 + 12
	fA = *(*int32)(unsafe.Add(a, uint32(dR)))
	fB = *(*int32)(unsafe.Add(a, uint32(b+268)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = fA + fB
	dS = l0 + 16
	fC = *(*int32)(unsafe.Add(a, uint32(dS)))
	fD = *(*int32)(unsafe.Add(a, uint32(b+272)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = fC + fD
	dT = l0 + 20
	fE = *(*int32)(unsafe.Add(a, uint32(dT)))
	fF = *(*int32)(unsafe.Add(a, uint32(b+276)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = fE + fF
	dU = l0 + 24
	fG = *(*int32)(unsafe.Add(a, uint32(dU)))
	fH = *(*int32)(unsafe.Add(a, uint32(b+280)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = fG + fH
	dV = l0 + 28
	fI = *(*int32)(unsafe.Add(a, uint32(dV)))
	fJ = *(*int32)(unsafe.Add(a, uint32(b+284)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = fI + fJ
	dW = l1 + base.I32_wrap_i64(aW)
	cq = l2 - aW
	if 64 <= uint64(cq) {
		goto n
	}
	cT = dW
	aX = cq
o:
	if aX == 0 {
		goto b
	}
	c8 = aX & 3
	c9 = 0
	if 4 <= uint64(aX) {
		goto p
	}
	db = c9
q:
	ey = base.I32_wrap_i64(db)
	cU = l0 + ey + 40
	cV = cT + ey
	dc = c8
r:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(gI)
	ez = 1
	dd = dc - 1
	if dd != 0 {
		cU = cU + ez
		cV = cV + ez
		dc = dd
		goto r
	}
b:
	gJ = m.G0
	by = gJ - 16
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = b
	aT = 0
s:
	gK = *(*int32)(unsafe.Add(a, uint32(by)+12))
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(gK+aT))) = uint8(cl)
	gL = *(*int32)(unsafe.Add(a, uint32(by)+12))
	*(*uint8)(unsafe.Add(a, uint32(gL+aT+1))) = uint8(cl)
	gM = *(*int32)(unsafe.Add(a, uint32(by)+12))
	*(*uint8)(unsafe.Add(a, uint32(gM+aT+2))) = uint8(cl)
	gN = *(*int32)(unsafe.Add(a, uint32(by)+12))
	*(*uint8)(unsafe.Add(a, uint32(gN+aT+3))) = uint8(cl)
	eA = aT + 4
	if 288 != eA {
		aT = eA
		goto s
	}
	goto a
g:
	bz = 0
	c3 = aU
t:
	bA = bz + (l0 + base.I32_wrap_i64(aV)&63)
	bB = l1 + bz
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	*(*uint8)(unsafe.Add(a, uint32(bA+40))) = uint8(eM)
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bB+1))))
	*(*uint8)(unsafe.Add(a, uint32(bA+41))) = uint8(eN)
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bB+2))))
	*(*uint8)(unsafe.Add(a, uint32(bA+42))) = uint8(eO)
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bB+3))))
	*(*uint8)(unsafe.Add(a, uint32(bA+43))) = uint8(eP)
	cp = c3 + 4
	if aW&124 != cp {
		bz = bz + 4
		c3 = cp
		goto t
	}
	if c2 == 0 {
		goto j
	}
	c4 = cp
	goto h
m:
	fp = *(*int32)(unsafe.Add(a, uint32(do)))
	dO = *(*int32)(unsafe.Add(a, uint32(cz)))
	bE = *(*int32)(unsafe.Add(a, uint32(cE)))
	o = 15
	p = 13
	q = 10
	bF = *(*int32)(unsafe.Add(a, uint32(dq)))
	r = 25
	s = 14
	t = 3
	aJ = fp + (dO + (base.I32_rotl(bE, o) ^ base.I32_rotl(bE, p) ^ int32(uint32(bE)>>(uint(q)%32)))) + (base.I32_rotl(bF, r) ^ base.I32_rotl(bF, s) ^ int32(uint32(bF)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+256))) = aJ
	bG = *(*int32)(unsafe.Add(a, uint32(cA)))
	aO = *(*int32)(unsafe.Add(a, uint32(cF)))
	bH = *(*int32)(unsafe.Add(a, uint32(ds)))
	a8 = bF + bG + (base.I32_rotl(aO, o) ^ base.I32_rotl(aO, p) ^ int32(uint32(aO)>>(uint(q)%32))) + (base.I32_rotl(bH, r) ^ base.I32_rotl(bH, s) ^ int32(uint32(bH)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+260))) = a8
	bI = *(*int32)(unsafe.Add(a, uint32(cB)))
	bJ = *(*int32)(unsafe.Add(a, uint32(du)))
	a9 = bH + (bI + (base.I32_rotl(aJ, o) ^ base.I32_rotl(aJ, p) ^ int32(uint32(aJ)>>(uint(q)%32)))) + (base.I32_rotl(bJ, r) ^ base.I32_rotl(bJ, s) ^ int32(uint32(bJ)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+264))) = a9
	bK = *(*int32)(unsafe.Add(a, uint32(cC)))
	bL = *(*int32)(unsafe.Add(a, uint32(dw)))
	ba = bJ + (bK + (base.I32_rotl(a8, o) ^ base.I32_rotl(a8, p) ^ int32(uint32(a8)>>(uint(q)%32)))) + (base.I32_rotl(bL, r) ^ base.I32_rotl(bL, s) ^ int32(uint32(bL)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+268))) = ba
	bM = *(*int32)(unsafe.Add(a, uint32(cD)))
	bN = *(*int32)(unsafe.Add(a, uint32(dy)))
	bb = bL + (bM + (base.I32_rotl(a9, o) ^ base.I32_rotl(a9, p) ^ int32(uint32(a9)>>(uint(q)%32)))) + (base.I32_rotl(bN, r) ^ base.I32_rotl(bN, s) ^ int32(uint32(bN)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+272))) = bb
	bO = *(*int32)(unsafe.Add(a, uint32(cE)))
	bP = *(*int32)(unsafe.Add(a, uint32(dA)))
	bc = bN + (bO + (base.I32_rotl(ba, o) ^ base.I32_rotl(ba, p) ^ int32(uint32(ba)>>(uint(q)%32)))) + (base.I32_rotl(bP, r) ^ base.I32_rotl(bP, s) ^ int32(uint32(bP)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+276))) = bc
	bQ = *(*int32)(unsafe.Add(a, uint32(dC)))
	bR = *(*int32)(unsafe.Add(a, uint32(dE)))
	bd = bQ + aJ + (base.I32_rotl(bc, o) ^ base.I32_rotl(bc, p) ^ int32(uint32(bc)>>(uint(q)%32))) + (base.I32_rotl(bR, r) ^ base.I32_rotl(bR, s) ^ int32(uint32(bR)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+284))) = bd
	be = bP + (aO + (base.I32_rotl(bb, o) ^ base.I32_rotl(bb, p) ^ int32(uint32(bb)>>(uint(q)%32)))) + (base.I32_rotl(bQ, r) ^ base.I32_rotl(bQ, s) ^ int32(uint32(bQ)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+280))) = be
	bS = dO + (base.I32_rotl(bG, r) ^ base.I32_rotl(bG, s) ^ int32(uint32(bG)>>(uint(t)%32))) + a9 + (base.I32_rotl(bd, o) ^ base.I32_rotl(bd, p) ^ int32(uint32(bd)>>(uint(q)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+292))) = bS
	cG = *(*int32)(unsafe.Add(a, uint32(cz)))
	bf = a8 + bR + (base.I32_rotl(be, o) ^ base.I32_rotl(be, p) ^ int32(uint32(be)>>(uint(q)%32))) + (base.I32_rotl(cG, r) ^ base.I32_rotl(cG, s) ^ int32(uint32(cG)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+288))) = bf
	fq = *(*int32)(unsafe.Add(a, uint32(cB)))
	bT = fq + (bb + (base.I32_rotl(bK, r) ^ base.I32_rotl(bK, s) ^ int32(uint32(bK)>>(uint(t)%32)))) + (base.I32_rotl(bS, o) ^ base.I32_rotl(bS, p) ^ int32(uint32(bS)>>(uint(q)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+300))) = bT
	fr = *(*int32)(unsafe.Add(a, uint32(cA)))
	bU = fr + (ba + (base.I32_rotl(bI, r) ^ base.I32_rotl(bI, s) ^ int32(uint32(bI)>>(uint(t)%32)))) + (base.I32_rotl(bf, o) ^ base.I32_rotl(bf, p) ^ int32(uint32(bf)>>(uint(q)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+296))) = bU
	fs = *(*int32)(unsafe.Add(a, uint32(cC)))
	bV = fs + (bc + (base.I32_rotl(bM, r) ^ base.I32_rotl(bM, s) ^ int32(uint32(bM)>>(uint(t)%32)))) + (base.I32_rotl(bU, o) ^ base.I32_rotl(bU, p) ^ int32(uint32(bU)>>(uint(q)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+304))) = bV
	ft = *(*int32)(unsafe.Add(a, uint32(cD)))
	bW = ft + (be + (base.I32_rotl(bO, r) ^ base.I32_rotl(bO, s) ^ int32(uint32(bO)>>(uint(t)%32)))) + (base.I32_rotl(bT, o) ^ base.I32_rotl(bT, p) ^ int32(uint32(bT)>>(uint(q)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+308))) = bW
	*(*int32)(unsafe.Add(a, uint32(c+312))) = bE + (base.I32_rotl(aO, r) ^ base.I32_rotl(aO, s) ^ int32(uint32(aO)>>(uint(t)%32))) + bd + (base.I32_rotl(bV, o) ^ base.I32_rotl(bV, p) ^ int32(uint32(bV)>>(uint(q)%32)))
	fu = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(c+316))) = fu + (bf + (base.I32_rotl(aJ, r) ^ base.I32_rotl(aJ, s) ^ int32(uint32(aJ)>>(uint(t)%32)))) + (base.I32_rotl(bW, o) ^ base.I32_rotl(bW, p) ^ int32(uint32(bW)>>(uint(q)%32)))
	e = e - -64
	goto l
n:
	cH = dW
	c7 = cq
u:
	bX = 0
v:
	cI = *(*int32)(unsafe.Add(a, uint32(cH+bX)))
	dX = 8
	*(*int32)(unsafe.Add(a, uint32(b+bX))) = int32(uint32((cI^base.I32_rotr(cI, int32(16)))&-16711936)>>(uint(dX)%32)) ^ base.I32_rotr(cI, dX)
	dY = bX + 4
	if dY != 64 {
		bX = dY
		goto v
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(g))) = eK
	bg = b + 276
	bh = b + 280
	bi = b + 272
	bj = b + 284
	bk = b + 268
	bl = b + 260
	bm = b + 264
	f = -192
w:
	fK = *(*int32)(unsafe.Add(a, uint32(bj)))
	fL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	d = b + f
	dZ = d + 192
	fM = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aK = *(*int32)(unsafe.Add(a, uint32(bi)))
	u = 26
	v = 21
	w = 7
	bY = *(*int32)(unsafe.Add(a, uint32(bg)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	d0 = fK + (fL + (fM + (base.I32_rotl(aK, u) ^ base.I32_rotl(aK, v) ^ base.I32_rotl(aK, w))) + (aK&(bY^cJ) ^ cJ))
	fN = *(*int32)(unsafe.Add(a, uint32(bk)))
	at = d0 + fN
	*(*int32)(unsafe.Add(a, uint32(bk))) = at
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	x = 30
	y = 19
	z = 10
	cK = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(bl)))
	T = base.I32_rotl(au, x) ^ base.I32_rotl(au, y) ^ base.I32_rotl(au, z) + d0 + ((cK|bn)&au | cK&bn)
	*(*int32)(unsafe.Add(a, uint32(bj))) = T
	fO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	d1 = d + 196
	fP = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = fO + (fP + (cJ + (bY ^ at&(bY^aK)) + (base.I32_rotl(at, u) ^ base.I32_rotl(at, v) ^ base.I32_rotl(at, w))))
	av = cK + d2
	*(*int32)(unsafe.Add(a, uint32(bm))) = av
	U = T&(au|bn) | au&bn + d2 + (base.I32_rotl(T, x) ^ base.I32_rotl(T, y) ^ base.I32_rotl(T, z))
	*(*int32)(unsafe.Add(a, uint32(bh))) = U
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	d3 = d + 200
	fR = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = fQ + (bY + fR) + (aK ^ av&(aK^at)) + (base.I32_rotl(av, u) ^ base.I32_rotl(av, v) ^ base.I32_rotl(av, w))
	aw = bn + d4
	*(*int32)(unsafe.Add(a, uint32(bl))) = aw
	V = U&(T|au) | T&au + (base.I32_rotl(U, x) ^ base.I32_rotl(U, y) ^ base.I32_rotl(U, z)) + d4
	*(*int32)(unsafe.Add(a, uint32(bg))) = V
	fS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	d5 = d + 204
	fT = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = fS + (aK + fT) + (aw&(av^at) ^ at) + (base.I32_rotl(aw, u) ^ base.I32_rotl(aw, v) ^ base.I32_rotl(aw, w))
	ax = au + d6
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	W = V&(T|U) | T&U + (base.I32_rotl(V, x) ^ base.I32_rotl(V, y) ^ base.I32_rotl(V, z)) + d6
	*(*int32)(unsafe.Add(a, uint32(bi))) = W
	fU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	d7 = d + 208
	fV = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = fU + (fV + at) + (ax&(av^aw) ^ av) + (base.I32_rotl(ax, u) ^ base.I32_rotl(ax, v) ^ base.I32_rotl(ax, w))
	X = d8 + (W&(V|U) | V&U + (base.I32_rotl(W, x) ^ base.I32_rotl(W, y) ^ base.I32_rotl(W, z)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = X
	ay = T + d8
	*(*int32)(unsafe.Add(a, uint32(bj))) = ay
	fW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	d9 = d + 212
	fX = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = fW + (fX + av) + (ay&(ax^aw) ^ aw) + (base.I32_rotl(ay, u) ^ base.I32_rotl(ay, v) ^ base.I32_rotl(ay, w))
	Y = ea + (X&(V|W) | V&W + (base.I32_rotl(X, x) ^ base.I32_rotl(X, y) ^ base.I32_rotl(X, z)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = Y
	az = ea + U
	*(*int32)(unsafe.Add(a, uint32(bh))) = az
	fY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	eb = d + 216
	fZ = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = fY + (fZ + aw) + (az&(ax^ay) ^ ax) + (base.I32_rotl(az, u) ^ base.I32_rotl(az, v) ^ base.I32_rotl(az, w))
	Z = ec + (Y&(W|X) | W&X + (base.I32_rotl(Y, x) ^ base.I32_rotl(Y, y) ^ base.I32_rotl(Y, z)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = Z
	aA = V + ec
	*(*int32)(unsafe.Add(a, uint32(bg))) = aA
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	ed = d + 220
	f1 = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = f0 + (f1 + ax) + (aA&(az^ay) ^ ay) + (base.I32_rotl(aA, u) ^ base.I32_rotl(aA, v) ^ base.I32_rotl(aA, w))
	aa = ee + (Z&(Y|X) | Y&X + (base.I32_rotl(Z, x) ^ base.I32_rotl(Z, y) ^ base.I32_rotl(Z, z)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	aB = W + ee
	*(*int32)(unsafe.Add(a, uint32(bi))) = aB
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	ef = d + 224
	f3 = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = f2 + (f3 + ay) + (aB&(az^aA) ^ az) + (base.I32_rotl(aB, u) ^ base.I32_rotl(aB, v) ^ base.I32_rotl(aB, w))
	ab = eg + (aa&(Y|Z) | Y&Z + (base.I32_rotl(aa, x) ^ base.I32_rotl(aa, y) ^ base.I32_rotl(aa, z)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ab
	aC = X + eg
	*(*int32)(unsafe.Add(a, uint32(bk))) = aC
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	cL = d + 228
	f5 = *(*int32)(unsafe.Add(a, uint32(cL)))
	eh = f4 + (f5 + az) + (aC&(aB^aA) ^ aA) + (base.I32_rotl(aC, u) ^ base.I32_rotl(aC, v) ^ base.I32_rotl(aC, w))
	ac = eh + (ab&(aa|Z) | aa&Z + (base.I32_rotl(ab, x) ^ base.I32_rotl(ab, y) ^ base.I32_rotl(ab, z)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ac
	aD = Y + eh
	*(*int32)(unsafe.Add(a, uint32(bm))) = aD
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	cM = d + 232
	f7 = *(*int32)(unsafe.Add(a, uint32(cM)))
	ei = f6 + (aA + f7) + (aD&(aB^aC) ^ aB) + (base.I32_rotl(aD, u) ^ base.I32_rotl(aD, v) ^ base.I32_rotl(aD, w))
	ad = ei + (ac&(aa|ab) | aa&ab + (base.I32_rotl(ac, x) ^ base.I32_rotl(ac, y) ^ base.I32_rotl(ac, z)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ad
	aE = Z + ei
	*(*int32)(unsafe.Add(a, uint32(bl))) = aE
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	cN = d + 236
	f9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	ej = f8 + f9 + aB + (aE&(aD^aC) ^ aC) + (base.I32_rotl(aE, u) ^ base.I32_rotl(aE, v) ^ base.I32_rotl(aE, w))
	ae = ej + (ad&(ab|ac) | ab&ac + (base.I32_rotl(ad, x) ^ base.I32_rotl(ad, y) ^ base.I32_rotl(ad, z)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ae
	aF = aa + ej
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	ga = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	cO = d + 240
	gb = *(*int32)(unsafe.Add(a, uint32(cO)))
	ek = ga + gb + aC + (aF&(aD^aE) ^ aD) + (base.I32_rotl(aF, u) ^ base.I32_rotl(aF, v) ^ base.I32_rotl(aF, w))
	aG = ek + (ae&(ad|ac) | ad&ac + (base.I32_rotl(ae, x) ^ base.I32_rotl(ae, y) ^ base.I32_rotl(ae, z)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aG
	aL = ab + ek
	*(*int32)(unsafe.Add(a, uint32(bj))) = aL
	gc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	cP = d + 244
	gd = *(*int32)(unsafe.Add(a, uint32(cP)))
	el = gc + gd + aD + (aL&(aF^aE) ^ aE) + (base.I32_rotl(aL, u) ^ base.I32_rotl(aL, v) ^ base.I32_rotl(aL, w))
	aP = el + (aG&(ad|ae) | ad&ae + (base.I32_rotl(aG, x) ^ base.I32_rotl(aG, y) ^ base.I32_rotl(aG, z)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aP
	aS = ac + el
	*(*int32)(unsafe.Add(a, uint32(bh))) = aS
	ge = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	cQ = d + 248
	gf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	em = ge + gf + aE + (aS&(aF^aL) ^ aF) + (base.I32_rotl(aS, u) ^ base.I32_rotl(aS, v) ^ base.I32_rotl(aS, w))
	bo = em + (aP&(aG|ae) | aG&ae + (base.I32_rotl(aP, x) ^ base.I32_rotl(aP, y) ^ base.I32_rotl(aP, z)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bo
	bp = ad + em
	*(*int32)(unsafe.Add(a, uint32(bg))) = bp
	gg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	cR = d + 252
	gh = *(*int32)(unsafe.Add(a, uint32(cR)))
	en = gg + gh + aF + (bp&(aL^aS) ^ aL) + (base.I32_rotl(bp, u) ^ base.I32_rotl(bp, v) ^ base.I32_rotl(bp, w))
	eo = en + (bo&(aP|aG) | aP&aG + (base.I32_rotl(bo, x) ^ base.I32_rotl(bo, y) ^ base.I32_rotl(bo, z)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eo
	*(*int32)(unsafe.Add(a, uint32(bi))) = ae + en
	if f != 0 {
		goto x
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = gp + eo
	eq = l0 + 4
	gq = *(*int32)(unsafe.Add(a, uint32(eq)))
	gr = *(*int32)(unsafe.Add(a, uint32(b+260)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = gq + gr
	er = l0 + 8
	gs = *(*int32)(unsafe.Add(a, uint32(er)))
	gt = *(*int32)(unsafe.Add(a, uint32(b+264)))
	*(*int32)(unsafe.Add(a, uint32(er))) = gs + gt
	es = l0 + 12
	gu = *(*int32)(unsafe.Add(a, uint32(es)))
	gv = *(*int32)(unsafe.Add(a, uint32(b+268)))
	*(*int32)(unsafe.Add(a, uint32(es))) = gu + gv
	et = l0 + 16
	gw = *(*int32)(unsafe.Add(a, uint32(et)))
	gx = *(*int32)(unsafe.Add(a, uint32(b+272)))
	*(*int32)(unsafe.Add(a, uint32(et))) = gw + gx
	eu = l0 + 20
	gy = *(*int32)(unsafe.Add(a, uint32(eu)))
	gz = *(*int32)(unsafe.Add(a, uint32(b+276)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = gy + gz
	ev = l0 + 24
	gA = *(*int32)(unsafe.Add(a, uint32(ev)))
	gB = *(*int32)(unsafe.Add(a, uint32(b+280)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = gA + gB
	ew = l0 + 28
	gC = *(*int32)(unsafe.Add(a, uint32(ew)))
	gD = *(*int32)(unsafe.Add(a, uint32(b+284)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = gC + gD
	ex = cH - -64
	cr = c7 + -64
	if 63 < uint64(cr) {
		cH = ex
		c7 = cr
		goto u
	}
	cT = ex
	aX = cr
	goto o
x:
	gi = *(*int32)(unsafe.Add(a, uint32(dZ)))
	ep = *(*int32)(unsafe.Add(a, uint32(cL)))
	bZ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	A = 15
	B = 13
	C = 10
	b0 = *(*int32)(unsafe.Add(a, uint32(d1)))
	D = 25
	E = 14
	F = 3
	aM = gi + (ep + (base.I32_rotl(bZ, A) ^ base.I32_rotl(bZ, B) ^ int32(uint32(bZ)>>(uint(C)%32)))) + (base.I32_rotl(b0, D) ^ base.I32_rotl(b0, E) ^ int32(uint32(b0)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+256))) = aM
	b1 = *(*int32)(unsafe.Add(a, uint32(cM)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cR)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bq = b0 + b1 + (base.I32_rotl(aQ, A) ^ base.I32_rotl(aQ, B) ^ int32(uint32(aQ)>>(uint(C)%32))) + (base.I32_rotl(b2, D) ^ base.I32_rotl(b2, E) ^ int32(uint32(b2)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+260))) = bq
	b3 = *(*int32)(unsafe.Add(a, uint32(cN)))
	b4 = *(*int32)(unsafe.Add(a, uint32(d5)))
	br = b2 + (b3 + (base.I32_rotl(aM, A) ^ base.I32_rotl(aM, B) ^ int32(uint32(aM)>>(uint(C)%32)))) + (base.I32_rotl(b4, D) ^ base.I32_rotl(b4, E) ^ int32(uint32(b4)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+264))) = br
	b5 = *(*int32)(unsafe.Add(a, uint32(cO)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bs = b4 + (b5 + (base.I32_rotl(bq, A) ^ base.I32_rotl(bq, B) ^ int32(uint32(bq)>>(uint(C)%32)))) + (base.I32_rotl(b6, D) ^ base.I32_rotl(b6, E) ^ int32(uint32(b6)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+268))) = bs
	b7 = *(*int32)(unsafe.Add(a, uint32(cP)))
	b8 = *(*int32)(unsafe.Add(a, uint32(d9)))
	bt = b6 + (b7 + (base.I32_rotl(br, A) ^ base.I32_rotl(br, B) ^ int32(uint32(br)>>(uint(C)%32)))) + (base.I32_rotl(b8, D) ^ base.I32_rotl(b8, E) ^ int32(uint32(b8)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+272))) = bt
	b9 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ca = *(*int32)(unsafe.Add(a, uint32(eb)))
	bu = b8 + (b9 + (base.I32_rotl(bs, A) ^ base.I32_rotl(bs, B) ^ int32(uint32(bs)>>(uint(C)%32)))) + (base.I32_rotl(ca, D) ^ base.I32_rotl(ca, E) ^ int32(uint32(ca)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+276))) = bu
	cb = *(*int32)(unsafe.Add(a, uint32(ed)))
	cc = *(*int32)(unsafe.Add(a, uint32(ef)))
	bv = cb + aM + (base.I32_rotl(bu, A) ^ base.I32_rotl(bu, B) ^ int32(uint32(bu)>>(uint(C)%32))) + (base.I32_rotl(cc, D) ^ base.I32_rotl(cc, E) ^ int32(uint32(cc)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+284))) = bv
	bw = ca + (aQ + (base.I32_rotl(bt, A) ^ base.I32_rotl(bt, B) ^ int32(uint32(bt)>>(uint(C)%32)))) + (base.I32_rotl(cb, D) ^ base.I32_rotl(cb, E) ^ int32(uint32(cb)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+280))) = bw
	cd = ep + (base.I32_rotl(b1, D) ^ base.I32_rotl(b1, E) ^ int32(uint32(b1)>>(uint(F)%32))) + br + (base.I32_rotl(bv, A) ^ base.I32_rotl(bv, B) ^ int32(uint32(bv)>>(uint(C)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+292))) = cd
	cS = *(*int32)(unsafe.Add(a, uint32(cL)))
	bx = bq + cc + (base.I32_rotl(bw, A) ^ base.I32_rotl(bw, B) ^ int32(uint32(bw)>>(uint(C)%32))) + (base.I32_rotl(cS, D) ^ base.I32_rotl(cS, E) ^ int32(uint32(cS)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+288))) = bx
	gj = *(*int32)(unsafe.Add(a, uint32(cN)))
	ce = gj + (bt + (base.I32_rotl(b5, D) ^ base.I32_rotl(b5, E) ^ int32(uint32(b5)>>(uint(F)%32)))) + (base.I32_rotl(cd, A) ^ base.I32_rotl(cd, B) ^ int32(uint32(cd)>>(uint(C)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+300))) = ce
	gk = *(*int32)(unsafe.Add(a, uint32(cM)))
	cf = gk + (bs + (base.I32_rotl(b3, D) ^ base.I32_rotl(b3, E) ^ int32(uint32(b3)>>(uint(F)%32)))) + (base.I32_rotl(bx, A) ^ base.I32_rotl(bx, B) ^ int32(uint32(bx)>>(uint(C)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+296))) = cf
	gl = *(*int32)(unsafe.Add(a, uint32(cO)))
	cg = gl + (bu + (base.I32_rotl(b7, D) ^ base.I32_rotl(b7, E) ^ int32(uint32(b7)>>(uint(F)%32)))) + (base.I32_rotl(cf, A) ^ base.I32_rotl(cf, B) ^ int32(uint32(cf)>>(uint(C)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+304))) = cg
	gm = *(*int32)(unsafe.Add(a, uint32(cP)))
	ch = gm + (bw + (base.I32_rotl(b9, D) ^ base.I32_rotl(b9, E) ^ int32(uint32(b9)>>(uint(F)%32)))) + (base.I32_rotl(ce, A) ^ base.I32_rotl(ce, B) ^ int32(uint32(ce)>>(uint(C)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+308))) = ch
	*(*int32)(unsafe.Add(a, uint32(d+312))) = bZ + (base.I32_rotl(aQ, D) ^ base.I32_rotl(aQ, E) ^ int32(uint32(aQ)>>(uint(F)%32))) + bv + (base.I32_rotl(cg, A) ^ base.I32_rotl(cg, B) ^ int32(uint32(cg)>>(uint(C)%32)))
	gn = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(d+316))) = gn + (bx + (base.I32_rotl(aM, D) ^ base.I32_rotl(aM, E) ^ int32(uint32(aM)>>(uint(F)%32)))) + (base.I32_rotl(ch, A) ^ base.I32_rotl(ch, B) ^ int32(uint32(ch)>>(uint(C)%32)))
	f = f - -64
	goto w
p:
	ci = 0
	da = c9
y:
	cj = l0 + ci
	ck = ci + cT
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	*(*uint8)(unsafe.Add(a, uint32(cj+40))) = uint8(gE)
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(ck+1))))
	*(*uint8)(unsafe.Add(a, uint32(cj+41))) = uint8(gF)
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(ck+2))))
	*(*uint8)(unsafe.Add(a, uint32(cj+42))) = uint8(gG)
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(ck+3))))
	*(*uint8)(unsafe.Add(a, uint32(cj+43))) = uint8(gH)
	cs = da + 4
	if aX&60 != cs {
		ci = ci + 4
		da = cs
		goto y
	}
	if c8 == 0 {
		goto b
	}
	db = cs
	goto q
d:
	cm = 0
	df = aU
z:
	cn = cm + (l0 + base.I32_wrap_i64(aV)&63)
	co = l1 + cm
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	*(*uint8)(unsafe.Add(a, uint32(cn+40))) = uint8(gO)
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(co+1))))
	*(*uint8)(unsafe.Add(a, uint32(cn+41))) = uint8(gP)
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(co+2))))
	*(*uint8)(unsafe.Add(a, uint32(cn+42))) = uint8(gQ)
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(co+3))))
	*(*uint8)(unsafe.Add(a, uint32(cn+43))) = uint8(gR)
	ct = df + 4
	if l2&-4 != ct {
		cm = cm + 4
		df = ct
		goto z
	}
	if de == 0 {
		goto a
	}
	dg = ct
	goto e
}
