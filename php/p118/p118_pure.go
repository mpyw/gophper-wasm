//go:build !arm64 && !amd64

package p118

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p117"
	"unsafe"
)

func Fn556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var cf, d, cg, ch, ci, cj, b, ck, g, cl, cm, aF, aG, aH, Y, h int32
	var Z, s, aI, aa, aJ, aK, F, G, aL, aM, cn, aN, aO, aP, aQ, co int32
	var cp, aR, cq, cr, cs, t, ct, cu, cv, cw, aS, aT, aU, aV, ab, i int32
	var ac, u, aW, ad, aX, aY, H, I, aZ, a0, cx, a1, a2, cy, cz, cA int32
	var a3, a4, a5, ae, j, af, v, a6, ag, a7, a8, J, K, a9, ba, cB int32
	var bb, bc, cC, cD, cE, bd, be, bf, ah, k, ai, w, bg, aj, bh, bi int32
	var L, N, bj, bk, cF, bl, bm, bn, bo, cG, cH, bp, cI, cJ, cK, x int32
	var cL, cM, cN, cO, bq, br, bs, bt, ak, l, al, y, bu, am, bv, bw int32
	var O, P, bx, by, cP, bz, bA, bB, bC, an, n, ao, z, bD, ap, bE int32
	var bF, Q, R, bG, bH, cQ, bI, bJ, bK, bL, aq, o, ar, A, bM, as int32
	var bN, bO, S, T, bP, bQ, cR, bR, bS, bT, bU, at, p, au, B, bV int32
	var av, bW, bX, U, V, bY, bZ, cS, b0, c, e, b1, q, cT, cU, b2 int32
	var cV, aw, cW, cX, C, cY, W, ax, ay, az, b3, b4, cZ, c0, c1, b5 int32
	var c2, aA, b6, b7, b8, b9, c3, aB, ca, c4, aC, c5, cb, c6, aD, c7 int32
	var f, c8, c9, da, db, dc, dd, aE, cc, cd, D, de, ce, df, dg, dh int32
	var di, r, dj, dk, dl, dm, dn, do, X, E int32
	var dp, dq, dr int64
	_, _ = cz, cD
	cf = m.G0
	d = cf - 32
	m.G0 = d
	if l4 != 0 {
		goto q
	}
	ci = Fn9469(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	b = ci
r:
	base.MemoryFill(m, b, int32(0), int32(136))
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	dp = int64(*(*int32)(unsafe.Add(a, _consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dr
	g = Fn9228(m, 9756496, b, l4, 9225977)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if g == 0 {
		goto s
	}
	aF = 8702339
	if l1 == 0 {
		goto t
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aG == 0 {
		goto u
	}
	aH = 1
	Y = l0 + aH
	h = aF
	Z = l1 - aH
	s = aG
v:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s != aI {
		F = h
		G = s
		goto f
	}
	if aI == 0 {
		F = h
		G = s
		goto f
	}
	if Z == 0 {
		F = h
		G = s
		goto f
	}
	aa = 1
	aJ = h + aa
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aK != 0 {
		Y = Y + aa
		h = aJ
		Z = Z - aa
		s = aK
		goto v
	}
	F = aJ
	G = 0
f:
	aL = F
	aM = G
w:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aN = aM - cn
x:
	if aN == 0 {
		goto y
	}
	aT = 9188376
	if l1 == 0 {
		goto z
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aU == 0 {
		goto A
	}
	aV = 1
	ab = l0 + aV
	i = aT
	ac = l1 - aV
	u = aU
B:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if u != aW {
		H = i
		I = u
		goto g
	}
	if aW == 0 {
		H = i
		I = u
		goto g
	}
	if ac == 0 {
		H = i
		I = u
		goto g
	}
	ad = 1
	aX = i + ad
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aY != 0 {
		ab = ab + ad
		i = aX
		ac = ac - ad
		u = aY
		goto B
	}
	H = aX
	I = 0
g:
	aZ = H
	a0 = I
C:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	a1 = a0 - cx
D:
	if a1 == 0 {
		goto E
	}
	a3 = 9183353
	if l1 == 0 {
		goto F
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a4 == 0 {
		goto G
	}
	a5 = 1
	ae = l0 + a5
	j = a3
	af = l1 - a5
	v = a4
H:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if v != a6 {
		J = j
		K = v
		goto h
	}
	if a6 == 0 {
		J = j
		K = v
		goto h
	}
	if af == 0 {
		J = j
		K = v
		goto h
	}
	ag = 1
	a7 = j + ag
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a8 != 0 {
		ae = ae + ag
		j = a7
		af = af - ag
		v = a8
		goto H
	}
	J = a7
	K = 0
h:
	a9 = J
	ba = K
I:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	bb = ba - cB
J:
	if bb == 0 {
		goto K
	}
	bd = 8531983
	if l1 == 0 {
		goto L
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if be == 0 {
		goto M
	}
	bf = 1
	ah = l0 + bf
	k = bd
	ai = l1 - bf
	w = be
N:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if w != bg {
		L = k
		N = w
		goto i
	}
	if bg == 0 {
		L = k
		N = w
		goto i
	}
	if ai == 0 {
		L = k
		N = w
		goto i
	}
	aj = 1
	bh = k + aj
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bi != 0 {
		ah = ah + aj
		k = bh
		ai = ai - aj
		w = bi
		goto N
	}
	L = bh
	N = 0
i:
	bj = L
	bk = N
O:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	bl = bk - cF
P:
	if bl == 0 {
		goto Q
	}
	br = 9210413
	if l1 == 0 {
		goto R
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bs == 0 {
		goto S
	}
	bt = 1
	ak = l0 + bt
	l = br
	al = l1 - bt
	y = bs
T:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != bu {
		O = l
		P = y
		goto j
	}
	if bu == 0 {
		O = l
		P = y
		goto j
	}
	if al == 0 {
		O = l
		P = y
		goto j
	}
	am = 1
	bv = l + am
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bw != 0 {
		ak = ak + am
		l = bv
		al = al - am
		y = bw
		goto T
	}
	O = bv
	P = 0
j:
	bx = O
	by = P
U:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	bz = by - cP
V:
	if bz == 0 {
		goto W
	}
	bA = 9205053
	if l1 == 0 {
		goto X
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bB == 0 {
		goto Y
	}
	bC = 1
	an = l0 + bC
	n = bA
	ao = l1 - bC
	z = bB
Z:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z != bD {
		Q = n
		R = z
		goto k
	}
	if bD == 0 {
		Q = n
		R = z
		goto k
	}
	if ao == 0 {
		Q = n
		R = z
		goto k
	}
	ap = 1
	bE = n + ap
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bF != 0 {
		an = an + ap
		n = bE
		ao = ao - ap
		z = bF
		goto Z
	}
	Q = bE
	R = 0
k:
	bG = Q
	bH = R
aa:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	bI = bH - cQ
ab:
	if bI == 0 {
		goto ac
	}
	bJ = 9195091
	if l1 == 0 {
		goto ad
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bK == 0 {
		goto ae
	}
	bL = 1
	aq = l0 + bL
	o = bJ
	ar = l1 - bL
	A = bK
af:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A != bM {
		S = o
		T = A
		goto l
	}
	if bM == 0 {
		S = o
		T = A
		goto l
	}
	if ar == 0 {
		S = o
		T = A
		goto l
	}
	as = 1
	bN = o + as
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bO != 0 {
		aq = aq + as
		o = bN
		ar = ar - as
		A = bO
		goto af
	}
	S = bN
	T = 0
l:
	bP = S
	bQ = T
ag:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	bR = bQ - cR
ah:
	if bR == 0 {
		goto ai
	}
	bS = 9187625
	if l1 == 0 {
		goto aj
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bT == 0 {
		goto ak
	}
	bU = 1
	at = l0 + bU
	p = bS
	au = l1 - bU
	B = bT
al:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if B != bV {
		U = p
		V = B
		goto m
	}
	if bV == 0 {
		U = p
		V = B
		goto m
	}
	if au == 0 {
		U = p
		V = B
		goto m
	}
	av = 1
	bW = p + av
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bX != 0 {
		at = at + av
		p = bW
		au = au - av
		B = bX
		goto al
	}
	U = bW
	V = 0
m:
	bY = U
	bZ = V
am:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	b0 = bZ - cS
an:
	if b0 != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	c = 65
b:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
ao:
	e = 0
	if l2 == e {
		X = e
		goto n
	}
	b1 = 8702339
	q = 0
	if l8 == q {
		C = q
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	cU = Fn27955(m, b1)
	a = m.M
	b2 = Fn11250(m, cT, b1, cU)
	a = m.M
	if b2 == 0 {
		C = q
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b2)))
	aw = Fn11250(m, cV, 8512771, 16)
	a = m.M
	if aw == 0 {
		C = q
		goto c
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	switch cW - 1 {
	case 0:
		C = q
		goto c
	default:
		W = q
	case 5:
		goto ap
	}
aq:
	if W == 0 {
		goto ar
	}
	aC = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cb = m.T0[c5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, l3, aC, aC, 1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if cb != 0 {
		goto as
	}
	f = aC
at:
	if f == 0 {
		X = e
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+44))
	db = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, c8, 0, d+16)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		r = e
		goto d
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if dd != 6 {
		r = e
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if cc == 0 {
		r = e
		goto d
	}
	cd = aE + 16
	D = cc
au:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(D+(aE+15)))))
	if de == 46 {
		goto av
	}
	if l4 != 0 {
		goto aw
	}
	dh = Fn9495(m, cd, D)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	r = dh
d:
	dj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	m.T0[dl].(func(*base.Module, int32))(m, dj)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	Fn9438(m, f)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	Fn11796(m, d+16)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	X = r
n:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	E = g
e:
	m.G0 = d + 32
	return E
q:
	cg = Fn9436(m, 136)
	a = m.M
	ch = m.ExcPending
	if ch == 0 {
		b = cg
		goto r
	}
a:
	return 0
s:
	if l4 != 0 {
		goto ax
	}
	Fn9438(m, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	E = 0
	goto e
ax:
	Fn27978(m, b)
	a = m.M
	E = 0
	goto e
t:
	aN = 0
	goto x
u:
	aL = aF
	aM = 0
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aO = 121
	if l8 == 0 {
		c = aO
		goto b
	}
	aP = 8702339
	aQ = 8878793
	co = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	cp = Fn27955(m, aP)
	a = m.M
	aR = Fn11250(m, co, aP, cp)
	a = m.M
	if aR == 0 {
		goto ay
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aR)))
	cr = Fn27955(m, aQ)
	a = m.M
	cs = Fn11250(m, cq, aQ, cr)
	a = m.M
	t = cs
az:
	if t == 0 {
		c = aO
		goto b
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ct == 4 {
		goto aA
	}
	cv = Fn11633(m, t, 0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aS = cv
aB:
	c = aS | 1
	goto b
ay:
	t = 0
	goto az
aA:
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	aS = cu
	goto aB
z:
	a1 = 0
	goto D
A:
	aZ = aT
	a0 = 0
	goto C
E:
	a2 = 0
	Fn9216(m, g, a2, 2, 1, 44, 8669990, a2)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = Fn9230(m, g, 3)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	E = 0
	goto e
F:
	bb = 0
	goto J
G:
	a9 = a3
	ba = 0
	goto I
K:
	bc = 0
	Fn9216(m, g, bc, 2, 1, 44, 8929048, bc)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = Fn9230(m, g, 3)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	E = 0
	goto e
L:
	bl = 0
	goto P
M:
	bj = bd
	bk = 0
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bm = 121
	if l8 == 0 {
		c = bm
		goto b
	}
	bn = 8702339
	bo = 8878793
	cG = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	cH = Fn27955(m, bn)
	a = m.M
	bp = Fn11250(m, cG, bn, cH)
	a = m.M
	if bp == 0 {
		goto aC
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bp)))
	cJ = Fn27955(m, bo)
	a = m.M
	cK = Fn11250(m, cI, bo, cJ)
	a = m.M
	x = cK
aD:
	if x == 0 {
		c = bm
		goto b
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if cL == 4 {
		goto aE
	}
	cN = Fn11633(m, x, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bq = cN
aF:
	c = bq | 1
	goto b
aC:
	x = 0
	goto aD
aE:
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	bq = cM
	goto aF
R:
	bz = 0
	goto V
S:
	bx = br
	by = 0
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	c = 9
	goto b
X:
	bI = 0
	goto ab
Y:
	bG = bA
	bH = 0
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	c = 17
	goto b
ad:
	bR = 0
	goto ah
ae:
	bP = bJ
	bQ = 0
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	c = 33
	goto b
aj:
	b0 = 0
	goto an
ak:
	bY = bS
	bZ = 0
	goto am
c:
	cY = Fn8074(m, C)
	a = m.M
	W = cY
	goto aq
ap:
	cX = *(*int32)(unsafe.Add(a, uint32(aw)))
	C = cX
	goto c
ar:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if ay == ax {
		aB = ax
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if b3 == 1 {
		b9 = az
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+24)))
	if cZ&252 == 204 {
		goto aG
	}
	aA = az
	b6 = b3
aH:
	switch b6 - 1 {
	case 0:
		b9 = aA
		goto p
	case 1:
		goto aI
	default:
		aB = ax
	}
o:
	ca = aB
aJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	Fn11873(m, 8646170, d)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	X = e
	goto n
p:
	c3 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	aB = c3 + 16
	goto o
aI:
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if b7 != 0 {
		goto aK
	}
	b8 = 8675452
aL:
	ca = b8
	goto aJ
aG:
	c0 = *(*int32)(unsafe.Add(a, _consts[2]))
	c1 = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(c0+c1<<2)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	aA = b5
	b6 = c2
	goto aH
aK:
	b8 = b7 + 16
	goto aL
as:
	aD = Fn9457(m)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(aD))) = W
	f = aD
	goto at
av:
	ce = D - 1
	if ce != 0 {
		D = ce
		goto au
	}
	r = e
	goto d
aw:
	df = Fn9496(m, cd, D)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	r = df
	goto d
}
func Fn603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aQ, b, h, i, j, f, aR, o, ae, k, c, d, e, af, ag, r int32
	var ah, ai, aj, ak, al, s, am, an, aS, t, u, v, w, ao, ap, aq int32
	var x, y, z, A, ar, as, at, au, B, C, D, E, av, aw, ax, F int32
	var G, H, I, ay, az, aA, aB, J, K, L, N, aC, aD, aE, O, P int32
	var Q, R, aF, aG, aH, l, aI, aJ, S, aK, aT, aU, aL, aV, p, T int32
	var aM, U, V, W, X, aW, Y, Z, aa, ab, aN, aO, n, aX, aP, aY int32
	var aZ, ac, ad, g, q int32
	_ = aZ
	aQ = m.G0
	b = aQ + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if uint32(i) <= uint32(h) {
		g = h
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	f = h + 1
	if j == 123 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+j))))
	if aU&2 == 0 {
		goto m
	}
	if uint32(j-65) < 26 {
		goto n
	}
	aL = j
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aL)
	p = 255
	T = 1
e:
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	if aM == 0 {
		goto f
	}
	U = aM
	V = 0
p:
	W = int32(uint32(U+V) >> 1)
	X = W * 6
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(X)+uint32(_consts[4]))))
	Y = b
	Z = aW + 9768352
q:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aa|ab == 0 {
		goto r
	}
	aN = 1
	if aa == ab {
		Y = Y + aN
		Z = Z + aN
		goto q
	}
	if uint32(ab) < uint32(aa) {
		goto s
	}
	aO = -1
t:
	n = aO
u:
	if n == 0 {
		goto v
	}
	aZ = base.B2i32(0 < n)
	if 0 < n {
		goto w
	}
	ac = V
x:
	if 0 < n {
		goto y
	}
	ad = W
z:
	if uint32(ac) < uint32(ad) {
		U = ad
		V = ac
		goto p
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 147
g:
	q = 0
c:
	m.G0 = b - -64
	return q
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l4))) = 146
	goto g
l:
	if uint32(i) <= uint32(f) {
		goto A
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aR == 94 {
		goto B
	}
	o = f
C:
	if uint32(i) <= uint32(o) {
		goto D
	}
	ae = 0
	k = ae
	c = ae
	d = o
h:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch e {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6, 7, 8, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44:
		goto E
	case 9, 10, 11, 12, 13, 32, 45:
		goto j
	default:
	}
	if e == 95 {
		goto j
	}
	if e == 125 {
		goto F
	}
E:
	af = k + b
	if uint32(e-65) < 26 {
		goto G
	}
	ag = e
H:
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ag)
	if uint32(k) <= 47 {
		goto I
	}
J:
	g = d + 1
	goto a
A:
	g = f
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	o = h + 2
	goto C
D:
	g = o
	goto a
K:
	g = d + 1
	goto a
i:
	goto K
j:
	aK = d + 1
	if uint32(aK) < uint32(i) {
		d = aK
		goto h
	}
	goto i
F:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + al
	s = k + b
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(am)
	an = 255
	if c == am {
		p = an
		T = al
		goto e
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aS)
	t = b
	u = 8512502
L:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if v|w == 0 {
		goto M
	}
	ao = 1
	if v == w {
		t = t + ao
		u = u + ao
		goto L
	}
	if uint32(w) < uint32(v) {
		goto N
	}
	ap = -1
O:
	aq = ap
P:
	if aq == 0 {
		goto k
	}
	x = b
	y = 8971655
Q:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z|A == 0 {
		goto R
	}
	ar = 1
	if z == A {
		x = x + ar
		y = y + ar
		goto Q
	}
	if uint32(A) < uint32(z) {
		goto S
	}
	as = -1
T:
	at = as
U:
	if at == 0 {
		goto k
	}
	au = 4
	B = b
	C = 8453634
V:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D|E == 0 {
		goto W
	}
	av = 1
	if D == E {
		B = B + av
		C = C + av
		goto V
	}
	if uint32(E) < uint32(D) {
		goto X
	}
	aw = -1
Y:
	ax = aw
Z:
	if ax == 0 {
		l = au
		goto b
	}
	F = b
	G = 8962202
aa:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H|I == 0 {
		goto ab
	}
	ay = 1
	if H == I {
		F = F + ay
		G = G + ay
		goto aa
	}
	if uint32(I) < uint32(H) {
		goto ac
	}
	az = -1
ad:
	aA = az
ae:
	if aA == 0 {
		l = au
		goto b
	}
	aB = 5
	J = b
	K = 8526520
af:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if L|N == 0 {
		goto ag
	}
	aC = 1
	if L == N {
		J = J + aC
		K = K + aC
		goto af
	}
	if uint32(N) < uint32(L) {
		goto ah
	}
	aD = -1
ai:
	aE = aD
aj:
	if aE == 0 {
		l = aB
		goto b
	}
	O = b
	P = 8420797
ak:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q|R == 0 {
		goto al
	}
	aF = 1
	if Q == R {
		O = O + aF
		P = P + aF
		goto ak
	}
	if uint32(R) < uint32(Q) {
		goto am
	}
	aG = -1
an:
	aH = aG
ao:
	if aH == 0 {
		l = aB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 147
	goto g
G:
	ag = e | 32
	goto H
I:
	if c != 0 {
		goto ap
	}
	r = af
aq:
	if e == 61 {
		goto ar
	}
	ah = c
as:
	if e == 58 {
		goto at
	}
	ai = ah
au:
	aj = 1
	ak = d + aj
	if uint32(ak) < uint32(i) {
		k = k + aj
		c = ai
		d = ak
		goto h
	}
	goto J
ap:
	r = c
	goto aq
ar:
	ah = r
	goto as
at:
	ai = r
	goto au
d:
	p = S
	T = 0
	goto e
k:
	aJ = s - c
	if aJ != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1768188258
	S = an
	goto d
M:
	aq = 0
	goto P
N:
	ap = 1
	goto O
R:
	at = 0
	goto U
S:
	as = 1
	goto T
b:
	aI = s - c
	if aI == 0 {
		S = l
		goto d
	}
	base.MemoryCopy(m, b, c+1, aI)
	S = l
	goto d
W:
	ax = 0
	goto Z
X:
	aw = 1
	goto Y
ab:
	aA = 0
	goto ae
ac:
	az = 1
	goto ad
ag:
	aE = 0
	goto aj
ah:
	aD = 1
	goto ai
al:
	aH = 0
	goto ao
am:
	aG = 1
	goto an
av:
	base.MemoryCopy(m, b|4, c+1, aJ)
	goto aw
m:
	g = f
	goto a
n:
	aL = j | 32
	goto o
r:
	n = 0
	goto u
s:
	aO = 1
	goto t
v:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(X)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(aX)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(X)+uint32(_consts[6]))))
	if (T^-1)&base.B2i32(p != 255) == 0 {
		goto ax
	}
	switch aP - 4 {
	case 0:
		goto ay
	case 1:
		goto az
	default:
		goto f
	}
ax:
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(aP)
	q = 1
	goto c
az:
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(p)
	q = 1
	goto c
ay:
	aY = 4
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(aY)
	q = 1
	goto c
w:
	ac = W + 1
	goto x
y:
	ad = U
	goto z
}
func Fn638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, t, b, n, c, u, f, v, h, d, i, j, y, z, o, A int32
	var B, C, p, D, w, E, F, G, q, H, x, k, l, e, g, s int32
	r = 0
	if l1 == r {
		s = r
		goto c
	}
	t = l1
	b = l0
g:
	n = t - 1
	c = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= c {
		e = n
		g = b
		goto a
	}
	if uint32(c) <= 4294967231 {
		goto h
	}
	if 4294967294 <= uint32(c) {
		goto i
	}
	u = c & 255
	f = int32(*(*uint8)(unsafe.Add(a, uint32(u&63)+uint32(_consts[7]))))
	if uint32(n) < uint32(f) {
		goto j
	}
k:
	h = b + 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if d&192 != 128 {
		goto l
	}
	i = n - f
	switch f - 1 {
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
	default:
	}
	if uint32(f) < 4 {
		goto r
	}
	k = -14
	l = h
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l - (l0 + f)
	return k
c:
	return s
s:
	s = r
	goto c
a:
	if e != 0 {
		t = e
		b = g + 1
		goto g
	}
	goto s
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	return -22
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	return -23
d:
	e = i
	g = o
	goto a
t:
	s = -3 - v&255
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	v = f + (n ^ -1)
	if uint32(v&255) < 5 {
		goto t
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + (l0 ^ -1)
	return -8
q:
	E = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -64 <= E {
		goto u
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -64 <= F {
		goto v
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	if -64 <= G {
		goto w
	}
	q = b + 5
	H = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	if -64 <= H {
		goto x
	}
	x = -14
	if c != -4 {
		k = x
		l = q
		goto b
	}
	if d&60 != 0 {
		k = x
		l = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = q - l0 - 5
	return -21
p:
	B = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -64 <= B {
		goto y
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -64 <= C {
		goto z
	}
	p = b + 4
	D = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	if -64 <= D {
		goto A
	}
	w = -13
	if c != -8 {
		k = w
		l = p
		goto b
	}
	if d&56 != 0 {
		k = w
		l = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p - l0 - 4
	return -20
o:
	z = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -64 <= z {
		goto B
	}
	o = b + 3
	A = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -64 <= A {
		goto C
	}
	if c != -16 {
		goto e
	}
	if d&48 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = o - l0 - 3
	return -19
n:
	j = b + 2
	y = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -64 <= y {
		goto D
	}
	if c != -32 {
		goto f
	}
	if d&32 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j - l0 - 2
	return -18
m:
	if u&62 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = h + (l0 ^ -1)
		return -17
	}
	e = i
	g = h
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j - l0 - 2
	return -9
f:
	if c != -19 {
		goto E
	}
	if uint32(d) < 160 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j - l0 - 2
	return -16
E:
	e = i
	g = j
	goto a
F:
	e = i
	g = j
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	return -9
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o - l0 - 3
	return -10
e:
	if uint32(c) <= 4294967284 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o - l0 - 3
	return -15
G:
	if c != -12 {
		goto d
	}
	if uint32(d) < 144 {
		goto d
	}
	goto H
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	return -9
z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	return -10
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p - l0 - 4
	return -11
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	return -9
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	return -10
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b - l0
	return -11
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q - l0 - 5
	return -12
r:
	e = i
	g = h
	goto a
}
func Fn648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, b, v, w, x, y, f, z, j, A, k, B, l, g, C, D int32
	var E, F, G, H, I, h, J, n, K, o, L, p, i, N, q, c int32
	var d, O, r, P, Q, R, S, e, T, s, U, V, W, X, Y, Z int32
	var aa, ab, t, ac, ad, ae int32
	_, _ = W, ad
	u = m.G0
	b = u - 48
	m.G0 = b
	if l2 == -1 {
		goto e
	}
	q = l1 + l2
	c = l3 - l2
	if 2 <= uint32(c) {
		goto f
	}
	if l2 == l3 {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[10])))
	e = S
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	if T&64 != 0 {
		goto h
	}
	s = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	U = Fn11258(m, b+32, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if l4 == 0 {
		goto c
	}
	W = Fn11285(m, l0, l4, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if Y == 0 {
		goto c
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
c:
	ad = Fn11301(m, l0, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.G0 = b + 48
	return
b:
	if l4 == 0 {
		goto c
	}
	Z = Fn11283(m, l0, l4, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ab == 0 {
		goto c
	}
	goto j
e:
	if l5 != 0 {
		goto k
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if D == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if o&65280 == 0 {
		goto b
	}
	i = p
m:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
	goto b
k:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if v == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	B = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if k&65280 == 0 {
		goto b
	}
	g = l
o:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	goto b
n:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if w&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	f = Fn11258(m, b+32, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 775
	*(*int32)(unsafe.Add(a, _consts[8])) = j
	*(*int32)(unsafe.Add(a, _consts[15])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	A = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	g = f
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	x = Fn11258(m, b+32, b+16)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(b))) = x
		goto b
	}
a:
	return
l:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if E&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	h = Fn11258(m, b+32, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 775
	*(*int32)(unsafe.Add(a, _consts[11])) = n
	*(*int32)(unsafe.Add(a, _consts[13])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	i = h
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	G = Fn11258(m, b+32, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	goto b
f:
	d = Fn9488(m, c, 1, 24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = d + 16
	if c != 0 {
		goto r
	}
s:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(P)
	e = d
	goto d
r:
	base.MemoryCopy(m, r, q, c)
	goto s
g:
	Q = *(*int32)(unsafe.Add(a, _consts[16]))
	e = Q
	goto d
h:
	s = 6
	goto i
}
func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, V, W, x, X, Y, b, i, j, y, z, Z, A, aa, e, B int32
	var q, ab, ac, C, k, n, ad, D, ae, af, E, ag, d, r, s, F int32
	var ah, ai, f, aj, ak, al, am, an, o, ao, ap, G, aq, ar, as, H int32
	var at, au, av, I, aw, t, J, K, L, ax, ay, c, l, N, O, az int32
	var P, aA, g, Q, R, aB, aC, h, aD, aE, aF, aG, aH, p, aI, aJ int32
	var S, aK, aL, aM, T, aN, u, U, v int32
	w = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if V&64 == w {
		goto l
	}
m:
	if l2 != 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L == 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = l3
	l = ay
	N = L
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if O != 6 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	g = 0
	Q = az
r:
	R = 0
	aB = *(*int32)(unsafe.Add(a, _consts[17]))
	if aB != 0 {
		p = R
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = Fn640(m, Q, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if h == 0 {
		p = R
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aE + 1
	aF = Fn654(m, h, c, c+16, aC, l1, l4, l5)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aH - 1
	p = aF
e:
	if g == 0 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aI&64 != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	S = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto b
	}
	Fn9438(m, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aL&64 != 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aM - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto f
	}
	Fn9438(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
f:
	if p == 0 {
		goto g
	}
	u = p
s:
	U = N - 1
	if U != 0 {
		c = u
		l = l + (ax<<1&8 ^ 24)
		N = U
		goto p
	}
	v = u
h:
	return v
l:
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = W + 1
	goto m
g:
	v = 0
	goto h
n:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = l3
	i = w
	j = Y
	y = x
u:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if z != 6 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	e = 0
	B = Z
w:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if q != i {
		goto x
	}
y:
	ae = *(*int32)(unsafe.Add(a, _consts[16]))
	d = 0
	r = q
	s = ae
i:
	F = 0
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	if ah != 0 {
		o = F
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = Fn640(m, B, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if f == 0 {
		o = F
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ak + 1
	al = Fn654(m, f, b, b+16, ai, s, l4, l5)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = an - 1
	o = al
j:
	if d == 0 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ao&64 != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	G = ap - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	if e == 0 {
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ar&64 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	H = as - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto d
	}
	Fn9438(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if au&64 != 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	I = av - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto k
	}
	Fn9438(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
k:
	if o == 0 {
		goto g
	}
	t = o
	J = r
z:
	K = y - 1
	if K != 0 {
		b = t
		i = J
		j = j + (X<<1&8 ^ 24)
		y = K
		goto u
	}
	v = t
	goto h
t:
	return l3
A:
	A = Fn11646(m, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = A
	B = A
	goto w
v:
	if z != 0 {
		goto A
	}
	t = b
	J = i
	goto z
a:
	return 0
B:
	E = Fn11646(m, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = E
	r = n + 1
	s = E
	goto i
C:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	d = 0
	r = n + 1
	s = af
	goto i
x:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = ac<<1&8 ^ 24
	k = ab + i*C
	n = i
D:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	switch ad {
	case 0:
		goto E
	default:
		goto B
	case 6:
		goto C
	}
F:
	goto y
E:
	D = n + 1
	if q != D {
		k = k + C
		n = D
		goto D
	}
	goto F
o:
	return l3
G:
	P = Fn11646(m, l)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	g = P
	Q = P
	goto r
q:
	if O != 0 {
		goto G
	}
	u = c
	goto s
}
func Fn1226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, c, ae, B, af, ag, ah, h, o, C, ai, aj, ak, al, D, E int32
	var am, an, ao, d, b, F, ap, G, H, aq, ar, I, as, J, K, L int32
	var at, au, p, av, aw, ax, ay, N, az, aA, aB, aC, e, q, O, aD int32
	var r, P, aE, k, aF, aG, aH, s, t, aI, aJ, aK, aL, g, u, Q int32
	var aM, i, aN, aO, R, l, v, S, aP, j, aQ, aR, T, aS, aT, f int32
	var U, V, aU, w, W, aV, X, Y, aW, x, Z, aX, aY, aZ, a0, y int32
	var aa, z, A, ab, a1, ac, n, a2 int32
	_, _ = aq, aS
	ad = m.G0
	c = ad - 48
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l3&1 != 0 {
		goto q
	}
	B = 25534208
r:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 44
	ag = Fn9560(m, ae, 9067766, c+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = h - 16
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C == 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	D = *(*int32)(unsafe.Add(a, uint32(al)))
	E = *(*int32)(unsafe.Add(a, uint32(D-16)))
	if E == 0 {
		goto t
	}
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	b = *(*int32)(unsafe.Add(a, uint32(E)))
	if l3&1 != 0 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if I == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if I == as {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if J != 0 {
		goto v
	}
w:
	L = 9908232
x:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	Fn1201(m, 4, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 48
	return
q:
	B = 25534256
	goto r
a:
	return
s:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	Fn11869(m, 0, 9034556, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
t:
	am = *(*int32)(unsafe.Add(a, uint32(D)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	Fn11869(m, 0, 9034556, c+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l2 == 0 {
		goto h
	}
	if p == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ax = Fn12483(m, d, av, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	e = ax
i:
	q = 0
	O = 1
	if e == q {
		s = O
		t = q
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aD == 16 {
		s = O
		t = q
		goto f
	}
	r = 0
	if e == r {
		k = r
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if P == 0 {
		k = r
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	k = aE
j:
	if k == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG != b {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
u:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F == 0 {
		goto l
	}
	if d == F {
		goto l
	}
	Fn1201(m, 10, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if G == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if G == H {
		goto c
	}
	aq = Fn1147(m, b, o, H)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
v:
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if K != 0 {
		L = K
		goto x
	}
	goto w
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 0 {
		goto y
	}
	aB = Fn12482(m, d, N)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	e = aB
	goto i
y:
	az = Fn12483(m, d, N, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = az
	goto i
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aI != 0 {
		goto z
	}
A:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aK != 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aL == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if g == 0 {
		goto e
	}
	u = 0
	if b == u {
		i = u
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q == 0 {
		i = u
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	i = aM
m:
	if i == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aN != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	aO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aO + 1
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R != 0 {
		goto B
	}
e:
	aS = Fn12447(m, d, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if l3&1 == 0 {
		goto C
	}
	if f != 0 {
		goto D
	}
E:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aX == 2 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if aZ != 13 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a0 != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = 8893217
	if y == aa {
		goto F
	}
	if y == 0 {
		goto G
	}
	z = y
	A = aa
H:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ab != a1 {
		goto I
	}
	ac = 1
	if ab != 0 {
		z = z + ac
		A = A + ac
		goto H
	}
	n = 1
g:
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
d:
	if s == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
k:
	Fn12449(m, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	s = 0
	t = e
	goto f
z:
	Fn12449(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto A
B:
	l = R
K:
	v = 0
	if l == v {
		j = v
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S == 0 {
		j = v
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(S)+8))
	j = aP
o:
	if j == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aQ != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	aR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aR + 1
p:
	T = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if T != 0 {
		l = T
		goto K
	}
	goto e
C:
	if f != 0 {
		goto L
	}
M:
	Fn1354(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto d
L:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = 2
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if aU == V {
		goto N
	}
	w = 3
O:
	if uint32(w) < uint32(U) {
		goto P
	}
	W = w
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	goto M
N:
	w = V
	goto O
P:
	W = U
	goto Q
D:
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = 2
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if aW == Y {
		goto R
	}
	x = 3
S:
	if uint32(x) < uint32(X) {
		goto T
	}
	Z = x
U:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	goto E
R:
	x = Y
	goto S
T:
	Z = X
	goto U
F:
	n = 1
	goto g
G:
	n = 0
	goto g
I:
	n = 0
	goto g
J:
	Fn1506(m, t, l1, o)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var W, b, X, w, Y, g, Z, x, y, aa, ab, h, ac, ad, z, ae int32
	var af, A, i, B, ag, j, ah, ai, p, aj, ak, q, al, am, C, an int32
	var r, ao, k, ap, aq, D, ar, E, as, at, F, au, e, av, G, aw int32
	var s, t, H, I, J, l, K, n, L, N, O, ax, P, ay, az, aA int32
	var Q, u, R, aB, v, aC, aD, aE, aF, S, T, aG, c, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, o, aQ, U, aR, V, aS, aT, aU, d int32
	var f int64
	_, _ = aa, ay
	W = m.G0
	b = W - 80
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	switch X {
	case 0:
		goto d
	case 1:
		goto h
	default:
	}
	A = Fn11250(m, l1, l5, l6)
	a = m.M
	if A == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	if ag&4 == 0 {
		q = B
		goto e
	}
	j = Fn9469(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, j, ai, int32(156))
	p = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aj&64 != 0 {
		q = j
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
	q = j
e:
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	C = 0
	Fn10032(m, q, al, am, b - -64, l4, l3, C, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	switch r {
	case 0:
		d = r
		goto b
	default:
		S = r
	case 8:
		goto k
	}
l:
	T = S & 255
	switch T - 2 {
	case 0, 1:
		goto m
	default:
	case 4:
		goto n
	case 6:
		goto o
	}
	Fn11638(m, b - -64)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
n:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = Fn13185(m, aM+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn13167(m, l2, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	o = 0
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if aQ == o {
		d = o
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aR - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		d = o
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9438(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	d = o
b:
	m.G0 = b + 80
	return d
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	Fn11869(m, 0, 8918007, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b - -64
	g = Fn9485(m, l6&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	x = g + 16
	if l6 != 0 {
		goto p
	}
q:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(x+l6))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	aa = Fn10030(m, b+16, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ac&64 != 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	z = ad - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto f
	}
	Fn9438(m, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
f:
	af = *(*int32)(unsafe.Add(a, _consts[17]))
	if af == 0 {
		goto j
	}
	d = -1
	goto b
d:
	w = 0
	Fn11869(m, w, 8917915, w)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		d = -1
		goto b
	}
a:
	return 0
p:
	base.MemoryCopy(m, x, l5, l6)
	goto q
k:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+64))
	k = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	D = *(*int32)(unsafe.Add(a, uint32(aq)))
	if D != 0 {
		goto r
	}
s:
	as = *(*int32)(unsafe.Add(a, _consts[18]))
	e = as
t:
	if k != e {
		goto u
	}
v:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if N == 0 {
		goto w
	}
	P = N
x:
	ay = Fn11301(m, P, b - -64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Q = aA - 16
	u = 0
	if Q == u {
		v = u
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 0 {
		v = u
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	v = aB
g:
	aC = Fn13177(m, v)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn13167(m, l2, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = 0
	goto b
y:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	S = aF
	goto l
z:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(E)+24)))
	if at&65535 == 2 {
		goto A
	}
	F = 25533608
B:
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	e = au
	goto t
r:
	ar = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if E != 0 {
		goto z
	}
	goto s
A:
	F = 25533656
	goto B
u:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if av&1 != 0 {
		goto C
	}
	J = k
D:
	l = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(l == e)
	if l == e {
		n = K
		goto c
	}
	if l != 0 {
		J = l
		goto D
	}
	n = K
c:
	L = n
E:
	if L == 0 {
		goto y
	}
	goto v
C:
	G = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if G == 0 {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+288))
	s = aw
	t = G - 1
G:
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	I = base.B2i32(H == e)
	if H == e {
		n = I
		goto c
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto G
	}
	n = I
	goto c
F:
	L = 0
	goto E
w:
	O = Fn11253(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	P = O
	goto x
o:
	Fn11871(m, 8666344, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn11796(m, b - -64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = -1
	goto b
m:
	aG = *(*int32)(unsafe.Add(a, _consts[19]))
	c = m.T0[aG].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if c != 0 {
		goto H
	}
I:
	Fn13167(m, l2, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = 0
	goto b
H:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(T == 3)
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	goto I
}
func Fn1968(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, d, c, ae, J, af, x, ag, ah, K, ai, aj, e, L, N, ak int32
	var O, P, al, Q, R, am, an, ao, S, b, ap, y, z, A, T, aq int32
	var ar, f, U, as, s, at, au, t, av, aw, ax, g, h, ay, o, B int32
	var az, i, aA, p, C, aB, j, aC, aD, k, q, V, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN int32
	var aO, D, r, aP, aQ, E, aR, aS, F, l, aT, aU, aV, aW, u, n float64
	var aX, aY, aZ, a0, v, W, X, Y, a1, a2, a3, a4, a5, a6 float64
	var Z, aa, G, ab, H, ac, ad, w int64
	I = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != 2 {
		goto i
	}
	x = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag == 4 {
		goto j
	}
	K = 1
	ai = Fn9548(m, x, d+-52, K)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		y = x
		z = 9
		A = K
		goto h
	}
k:
	e = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 7 {
		goto l
	}
	if L == 5 {
		goto m
	}
	N = 2
	D = Fn9551(m, e, N)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if base.F64_eq(D, D) != 0 {
		r = D
		f = 0
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if O == 10 {
		goto n
	}
	Q = e
	R = O
o:
	switch R&255 - 2 {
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
		S = 8710061
	}
E:
	b = S
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn9532(m, 2, 8679217, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	y = e
	z = 1
	A = N
h:
	T = 0
	Fn9525(m, z, A, T, T, y)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	m.G0 = c - -64
	return
e:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch U {
	case 0, 1:
		goto F
	case 2, 3, 4:
		goto G
	default:
	}
	Fn9533(m, 1, 8810320, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
l:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	r = float64(0)
	f = ar
	goto e
i:
	J = 2
	Fn9524(m, J, J)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		y = I
		z = 1
		A = I
		goto h
	}
a:
	return
j:
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	goto k
m:
	aO = *(*float64)(unsafe.Add(a, uint32(e)))
	r = aO
	f = 0
	goto e
C:
	S = 8704188
	goto E
q:
	b = 8779819
	goto b
p:
	b = 8799752
	goto b
x:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	b = 8493834
	goto b
B:
	b = 8894789
	goto b
A:
	b = 8890053
	goto b
u:
	b = 8414624
	goto b
z:
	b = 8837936
	goto b
y:
	b = 8838188
	goto b
w:
	b = 8868385
	goto b
t:
	b = 8757634
	goto b
s:
	b = 8493975
	goto b
r:
	b = 8459706
	goto b
v:
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	b = ao + 16
	goto b
n:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	Q = P + 8
	R = al
	goto o
H:
	Fn9533(m, 2, 8410678, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
I:
	Fn9533(m, 2, 8410698, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
d:
	if q == 0 {
		goto J
	}
	V = Fn11253(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	Fn11262(m, V)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+16))
	Fn9583(m, l1, 0, a1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	Fn9583(m, l1, 1, a2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	Fn9583(m, l1, 2, a3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	Fn9583(m, l1, 3, a4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+48))
	Fn9583(m, l1, 4, a5)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	Fn9583(m, l1, 5, a6)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
K:
	k = d + -48
	w = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(k))) = E
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = w
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = w
	q = 1
	goto d
G:
	if f == 0 {
		goto L
	}
	Fn9532(m, 2, 8621361, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
F:
	if f == 0 {
		goto M
	}
	s = Fn11250(m, f, 8422345, 1)
	a = m.M
	if s == 0 {
		goto I
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if at == 5 {
		goto N
	}
	aQ = Fn11645(m, s)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	E = aQ
O:
	t = Fn11250(m, f, 8415594, 1)
	a = m.M
	if t == 0 {
		goto H
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if av == 5 {
		goto P
	}
	aS = Fn11645(m, t)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = aS
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax != 0 {
		goto K
	}
	g = d + -48
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Z
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g))) = aa
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Z
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = F
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aa
	q = 1
	goto d
M:
	Fn9532(m, 2, 8840830, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
N:
	aP = *(*float64)(unsafe.Add(a, uint32(s)))
	E = aP
	goto O
P:
	aR = *(*float64)(unsafe.Add(a, uint32(t)))
	F = aR
	goto Q
L:
	switch U - 3 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	j = d + -48
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = ad
	W = base.F64_div(base.F64_mul(r, float64(3.141592653589793)), float64(180))
	X = Fn27830(m, W)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = X
	Y = Fn27852(m, W)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = Y
	*(*float64)(unsafe.Add(a, uint32(j))) = X
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_neg(Y)
	q = 1
	goto d
S:
	i = d + -48
	H = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = H
	ac = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(i))) = ac
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = H
	n = base.F64_div(base.F64_mul(r, float64(3.141592653589793)), float64(180))
	aA = m.G0
	p = aA - 16
	m.G0 = p
	C = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if uint32(C) <= 1072243195 {
		goto T
	}
	if 2146435072 <= uint32(C) {
		goto U
	}
	aB = Fn27828(m, n, p)
	a = m.M
	aY = *(*float64)(unsafe.Add(a, uint32(p)))
	aZ = *(*float64)(unsafe.Add(a, uint32(p)+8))
	a0 = Fn27854(m, aY, aZ, aB&1)
	a = m.M
	v = a0
f:
	m.G0 = p + 16
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = v
	q = 1
	goto d
R:
	h = d + -48
	G = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = G
	ab = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(h))) = ab
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = G
	l = base.F64_div(base.F64_mul(r, float64(3.141592653589793)), float64(180))
	ay = m.G0
	o = ay - 16
	m.G0 = o
	B = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if uint32(B) <= 1072243195 {
		goto V
	}
	if 2146435072 <= uint32(B) {
		goto W
	}
	az = Fn27828(m, l, o)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(o)))
	aV = *(*float64)(unsafe.Add(a, uint32(o)+8))
	aW = Fn27854(m, aU, aV, az&1)
	a = m.M
	u = aW
g:
	m.G0 = o + 16
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = u
	q = 1
	goto d
V:
	if uint32(B) < 1044381696 {
		u = l
		goto g
	}
	aT = Fn27854(m, l, float64(0), 0)
	a = m.M
	u = aT
	goto g
W:
	u = base.F64_sub(l, l)
	goto g
T:
	if uint32(C) < 1044381696 {
		v = n
		goto f
	}
	aX = Fn27854(m, n, float64(0), 0)
	a = m.M
	v = aX
	goto f
U:
	v = base.F64_sub(n, n)
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn2177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, w, x, c, y, d, z, A, B, P, C, Q, R, S, f int32
	var D, T, U, g, V, W, E, F, q, G, h, H, r, X, i, s int32
	var Y, Z, t, I, J, aa, j, u, k, l, n, o, p, v, ab, K int32
	var ac, e, L, ad, N, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw int32
	var ax int64
	O = m.G0
	b = O - 16
	m.G0 = b
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	w = 118
	x = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = int32(uint32(x)>>3) & 127
	if uint32(c) < uint32(w) {
		goto b
	}
	y = 246
c:
	d = y - c
	z = 3
	A = d << (uint(z) % 32)
	B = A + x
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = B
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = P + int32(uint32(d)>>29) + base.B2i32(uint32(B) < uint32(A))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	Q = int32(uint32(C) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	S = R<<(uint(z)%32)&56 | C<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(S)
	f = 128 - c
	if uint32(f) <= uint32(d) {
		goto d
	}
	q = 0
	G = c
e:
	h = l1 + 40
	H = d - q
	if H != 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = r + 80
	X = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = X + base.B2i32(4294967215 < uint32(r))
	i = int32(uint32(r)>>3) & 127
	if 118 <= uint32(i) {
		goto h
	}
	t = 0
	I = i
i:
	J = 10 - t
	if J != 0 {
		goto j
	}
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = 255
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = 65280
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = 16711680
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	v = -16777216
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aa + (j&u | (k&l | (n&o | p&v)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab + ((n&u|p&l)<<(uint(K)%32) | int32(uint32(j&o|k&v)>>(uint(K)%32)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = 8
	L = 24
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac + ((k&u|(n&l|p&o))<<(uint(e)%32) | int32(uint32(j)>>(uint(L)%32)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = ad + (p<<(uint(L)%32) | int32(uint32(j&l|(k&o|n&v))>>(uint(e)%32)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = int32(uint32(ae) >> (uint(e) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(af)
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = int32(uint32(aj) >> (uint(e) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(ak)
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = int32(uint32(ao) >> (uint(e) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(ap)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = int32(uint32(at) >> (uint(e) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(au)
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aw)
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = b + 16
	return
b:
	y = w
	goto c
d:
	D = l1 + 40
	if f != 0 {
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[T].(func(*base.Module, int32, int32))(m, l1, D)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if uint32(c^255) < uint32(d) {
		goto n
	}
	F = f
o:
	q = F
	G = 0
	goto e
l:
	base.MemoryCopy(m, D+c, int32(20764544), f)
	goto m
a:
	return
n:
	g = f
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[V].(func(*base.Module, int32, int32))(m, l1, g+20764544)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	E = g + 128
	if uint32(g+255) < uint32(d) {
		g = E
		goto p
	}
	F = E
	goto o
f:
	base.MemoryCopy(m, G+h, q+20764544, H)
	goto g
h:
	s = 128 - i
	if s != 0 {
		goto q
	}
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[Y].(func(*base.Module, int32, int32))(m, l1, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = s
	I = 0
	goto i
q:
	base.MemoryCopy(m, i+h, b+6, s)
	goto r
j:
	base.MemoryCopy(m, I+h, b+6+t, J)
	goto k
}
func Fn2236(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, c, p, j, d, q, e, r, s, t, f, u, g, v, w, k int32
	var x, h, y, l, C, i, n, o, z, A, D, E, F, b, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	B = m.G0
	c = B - 16
	m.G0 = c
	p = 56
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d = int32(uint32(j)>>3) & 63
	if uint32(d) < uint32(p) {
		q = p
	} else {
		q = 120
	}
	e = q - d
	r = e << 3
	s = r + j
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = t + int32(uint32(e)>>29) + base.B2i32(uint32(s) < uint32(r))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	f = 64 - d
	if uint32(f) <= uint32(e) {
		u = l1 + 48
		if f != 0 {
			base.MemoryCopy(m, u+d, int32(20765968), f)
		} else {
		}
		Fn2235(m, l1, u)
		a = m.M
		if uint32(d^127) < uint32(e) {
			g = f
			for {
				Fn2235(m, l1, g+20765968)
				a = m.M
				v = g - -64
				if uint32(g+127) < uint32(e) {
					g = v
					continue
				}
				break
				break
			}
			w = v
		} else {
			w = f
		}
		k = w
		x = 0
	} else {
		k = 0
		x = d
	}
	h = l1 + 48
	y = e - k
	if y != 0 {
		base.MemoryCopy(m, x+h, k+20765968, y)
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = l - -64
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = C + base.B2i32(4294967231 < uint32(l))
	i = int32(uint32(l)>>3) & 63
	if 56 <= uint32(i) {
		n = 64 - i
		if n != 0 {
			base.MemoryCopy(m, i+h, c+8, n)
		} else {
		}
		Fn2235(m, l1, h)
		a = m.M
		o = n
		z = 0
	} else {
		o = 0
		z = i
	}
	A = 8 - o
	if A != 0 {
		base.MemoryCopy(m, z+h, c+8+o, A)
	} else {
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 8
	G = int32(uint32(F) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = int32(uint32(K) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(O)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = int32(uint32(Q) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = int32(uint32(V) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(Y)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = int32(uint32(aa) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(ad)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = int32(uint32(af) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ai)
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = int32(uint32(ak) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(an)
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aq = int32(uint32(ap) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(as)
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+34)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	av = int32(uint32(au) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+39)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(ax)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+38)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aA = int32(uint32(az) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aB)
	base.MemoryFill(m, l1, int32(0), int32(112))
	m.G0 = c + 16
	return
}
func Fn2263(m *base.Module, l0 int32) {
	a := m.M
	var aW, aX, aY, aZ, a0, a1, a2, a3, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, O, g, P int32
	var Q, R, e, f, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, h, i, ag, b, c, ah, ai, aj, ak, al, d, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, j, aH, aI, k, aJ, aK, l, aL, aM, n, aN, aO, o, aP int32
	var aQ, aR, p, q, aS, r, aT, aU, aV int32
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = aX
	B = aY
	C = aZ
	D = a0
	E = a1
	F = a2
	G = a3
	H = s
	I = t
	J = u
	K = v
	L = w
	N = x
	O = aW
	g = 0
	P = z
	Q = y
	for {
		R = g << 11
		e = R + 20769120
		f = R + 20768096
		S = A
		T = B
		U = C
		V = D
		W = E
		X = F
		Y = G
		Z = H
		aa = I
		ab = J
		ac = K
		ad = L
		ae = N
		af = O
		h = P
		i = -16
		ag = Q
		for {
			b = 255
			c = 2
			ah = *(*int32)(unsafe.Add(a, uint32(f+h&b<<(uint(c)%32))))
			ai = ah ^ ag
			aj = *(*int32)(unsafe.Add(a, uint32(f+ai&b<<(uint(c)%32))))
			ak = aj ^ ae
			al = *(*int32)(unsafe.Add(a, uint32(e+ak&b<<(uint(c)%32))))
			d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
			am = base.I32_rotr(al^ai, d)
			an = al ^ ad
			ao = *(*int32)(unsafe.Add(a, uint32(e+an&b<<(uint(c)%32))))
			ap = base.I32_rotr(ao^ak, d)
			aq = ao ^ ac
			ar = *(*int32)(unsafe.Add(a, uint32(f+aq&b<<(uint(c)%32))))
			as = base.I32_rotr(ar^an, d)
			at = ar ^ ab
			au = *(*int32)(unsafe.Add(a, uint32(f+at&b<<(uint(c)%32))))
			av = base.I32_rotr(au^aq, d)
			aw = au ^ aa
			ax = *(*int32)(unsafe.Add(a, uint32(e+aw&b<<(uint(c)%32))))
			ay = base.I32_rotr(ax^at, d)
			az = ax ^ Z
			aA = *(*int32)(unsafe.Add(a, uint32(e+az&b<<(uint(c)%32))))
			aB = base.I32_rotr(aA^aw, d)
			aC = aA ^ Y
			aD = *(*int32)(unsafe.Add(a, uint32(f+aC&b<<(uint(c)%32))))
			aE = base.I32_rotr(aD^az, d)
			aF = aD ^ X
			aG = *(*int32)(unsafe.Add(a, uint32(f+aF&b<<(uint(c)%32))))
			j = base.I32_rotr(aG^aC, d)
			aH = aG ^ W
			aI = *(*int32)(unsafe.Add(a, uint32(e+aH&b<<(uint(c)%32))))
			k = base.I32_rotr(aI^aF, d)
			aJ = aI ^ V
			aK = *(*int32)(unsafe.Add(a, uint32(e+aJ&b<<(uint(c)%32))))
			l = base.I32_rotr(aK^aH, d)
			aL = aK ^ U
			aM = *(*int32)(unsafe.Add(a, uint32(f+aL&b<<(uint(c)%32))))
			n = base.I32_rotr(aM^aJ, d)
			aN = aM ^ T
			aO = *(*int32)(unsafe.Add(a, uint32(f+aN&b<<(uint(c)%32))))
			o = base.I32_rotr(aO^aL, d)
			aP = aO ^ S
			aQ = *(*int32)(unsafe.Add(a, uint32(e+aP&b<<(uint(c)%32))))
			aR = ah ^ af ^ aQ
			p = base.I32_rotr(aR, d)
			q = base.I32_rotr(aN^aQ, d)
			aS = *(*int32)(unsafe.Add(a, uint32(e+aR&b<<(uint(c)%32))))
			r = base.I32_rotr(aS^aP, d)
			aT = base.I32_rotr(h^aj^aS, d)
			aU = i + 4
			if aU != 0 {
				S = r
				T = q
				U = o
				V = n
				W = l
				X = k
				Y = j
				Z = aE
				aa = aB
				ab = ay
				ac = av
				ad = as
				ae = ap
				af = p
				h = aT
				i = aU
				ag = am
				continue
			}
			break
			break
		}
		aV = g + 1
		if aV != 8 {
			A = r
			B = q
			C = o
			D = n
			E = l
			F = k
			G = j
			H = aE
			I = aB
			J = ay
			K = av
			L = as
			N = ap
			O = p
			g = aV
			P = aT
			Q = am
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j ^ s
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k ^ t
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l ^ u
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n ^ v
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o ^ w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q ^ x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r ^ y
	*(*int32)(unsafe.Add(a, uint32(l0))) = p ^ z
	return
}
func Fn2289(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, e, c int64
	var f, d int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	if l1 == 0 {
		goto d
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+544))
	if e == l1 {
		goto e
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = 9097354517224871855 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = l1 + 2883454493032893253
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = -3588858202114426737 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = l1 - 242834301215959509
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = -7032137544937171245 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = l1 + 5321830579834785047
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = -1485321483350670907 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = l1 - 4329134394285701654
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = 7238261902898274248 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1 + 3556072174620004746
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 2111919702937427193 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = l1 + 4554437623014685352
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = -2833645246901970632 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = l1 + 5690594596133299313
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = -6688317018830679928 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = l1 - 3818837453329782724
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 5487137525590930912 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = l1 - 8204357891075471176
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = 2410270004345854594 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = l1 + 8711581037947681227
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 2262974939099578482 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = l1 - 2623469361688619810
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 2066345149520216444 - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = l1 - 4734510112055689544
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = 1
	d = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+536)) = 549755813904
	goto c
d:
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	d = 20809728
	goto g
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	if f == 0 {
		goto f
	}
	goto a
	goto a
}
func Fn2480(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, P, f, Q, R, g, o, S, T, U, V, x, i, j, W int32
	var y, p, k, t, z, X, c, d, l, Y, A, u, B, Z, q, aa int32
	var C, D, E, F, G, r, H, ab, I, ac, v, h, e, J, K, ad int32
	var w, L, ae, af, s, N, ag, ah, O int32
	n = m.G0
	b = n + -64
	m.G0 = b
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch P - 1 {
	case 0:
		goto a
	default:
	case 3:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	}
	Fn2451(m, l2, 1, 8601313, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
a:
	m.G0 = b - -64
	return
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if L == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)+8))
	af = *(*int32)(unsafe.Add(a, uint32(w)+16))
	s = af
	N = L
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if ag != 0 {
		goto k
	}
f:
	O = N - 1
	if O != 0 {
		s = s + (ae<<1&8 ^ 24)
		N = O
		goto j
	}
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if i == 0 {
		goto a
	}
	j = x + 16
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = 0
	k = y
	t = W - y
l:
	z = t >> 1
	if z <= 0 {
		goto m
	}
	c = p + 1
	d = int32(*(*int8)(unsafe.Add(a, uint32(p+j))))
	if 0 <= d {
		goto n
	}
	if c == i {
		goto d
	}
	if 4294967264 <= uint32(d) {
		goto o
	}
	if uint32(d) < 4294967234 {
		v = c
		goto e
	}
	r = c
	H = d & 31
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(r+j))))
	I = (ab ^ -128) & 255
	if 63 < uint32(I) {
		v = r
		goto e
	}
	h = H<<6 | I
	e = r + 1
c:
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(h)
	J = 2
	K = k + J
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = K
	if e != i {
		p = e
		k = K
		t = t - J
		goto l
	}
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1114112 <= uint32(f) {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = (R - g) >> 1
	if 65536 <= uint32(f) {
		goto r
	}
	if o <= 0 {
		goto s
	}
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g + 2
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn2451(m, l2, 1, 8416835, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto a
	}
b:
	return
r:
	if !(o <= 1) {
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g + 4
		T = f&1023 | 56320
		*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(T)
		U = int32(uint32(f)>>10) - 10304
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(U)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	Fn2451(m, l2, 15, 8839044, n+-48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	Fn2451(m, l2, 15, 8839044, n+-32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	Fn2451(m, l2, 15, 8839044, n+-16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
n:
	h = d & 255
	e = c
	goto c
e:
	h = 65535
	e = v
	goto c
d:
	ac = 65535
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = k + 2
	goto a
o:
	l = d & 15
	if uint32(d) <= 4294967279 {
		goto t
	}
	u = 65535
	if 4 < uint32(l) {
		h = u
		e = c
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+j))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(B)>>4))+uint32(_consts[21]))))
	if int32(uint32(Z)>>(uint(l)%32))&1 == 0 {
		h = u
		e = c
		goto c
	}
	q = p + 2
	if q == i {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q+j))))
	C = aa ^ -128
	if 63 < uint32(C&255) {
		h = u
		e = q
		goto c
	}
	D = C
	E = q
	F = B&63 | l<<6
u:
	G = E + 1
	if G == i {
		goto d
	}
	r = G
	H = D&255 | F<<6
	goto p
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[22]))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+j))))
	if int32(uint32(Y)>>(uint(int32(uint32(A)>>5))%32))&1 == 0 {
		v = c
		goto e
	}
	D = A & 63
	E = c
	F = l
	goto u
k:
	Fn2480(m, s, l1, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn2795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, K, b, L, x, y, N, z, O, n, P, A, B, Q, R, q int32
	var C, r, D, S, s, t, u, v, T, U, V, W, X, Y, Z, aa int32
	var ab, o, g, ac, ad, ae, E, af, h, c, ag, w, d, ah, F, ai int32
	var aj, i, ak, al, e, am, an, G, ao, ap, p, aq, ar, as, at, j int32
	var au, av, f, aw, H, ax, ay, k, az, I, aA, aB, aC, aD, aE, aF int32
	var aG, J, aH, aI int32
	_, _ = U, aq
	l = 0
	K = m.G0
	b = K - 16
	m.G0 = b
	Fn2371(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != y {
		goto i
	}
	n = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P != 6 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	q = R
k:
	C = 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	D = q + C
	S = Fn27955(m, D)
	a = m.M
	if r == S {
		goto l
	}
	s = n
	t = C
	u = 9
	v = 1
e:
	Fn9525(m, u, v, 0, t, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
l:
	if 157 <= uint32(r) {
		goto m
	}
	if r == 0 {
		goto n
	}
	o = D
o:
	g = Fn26437(m, o, b+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	ad = Fn11253(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	E = Fn26364(m, g, b+8, b+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	h = E
p:
	c = Fn9468(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729600
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	w = c + 16
	d = Fn26425(m, o, h, w, 100, b+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if F == 15 {
		goto q
	}
	if 0 < F {
		I = c
		goto r
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if as&64 != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at != 1 {
		goto f
	}
	j = Fn9490(m, c, 1, d, 24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	av = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = av & -513
	k = j
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if az <= 0 {
		goto s
	}
	I = k
r:
	Fn2376(m, 1, 8876417)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn9438(m, I)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11314(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn26359(m, g)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	z = 1
	Fn9524(m, z, z)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = l
	t = l
	u = y
	v = l
	goto e
j:
	A = 1
	B = Fn9542(m, n, A)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if B != 0 {
		q = B
		goto k
	}
	s = n
	t = 16
	u = 9
	v = A
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = 156
	U = Fn11843(m, b+4, 0, 8517996, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2376(m, 1, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9438(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
n:
	aa = Fn2382(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = aa
	goto o
c:
	Fn26359(m, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
s:
	aF = Fn27955(m, h)
	a = m.M
	Fn9576(m, l1, h, aF, k)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	J = Fn26364(m, g, b+8, b+12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if J != 0 {
		h = J
		goto p
	}
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ai&64 != 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj != 1 {
		goto g
	}
	i = Fn9490(m, c, 1, d, 24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = al & -513
	p = i
h:
	aq = Fn26425(m, o, h, p+16, d+1, b+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = p
	goto d
g:
	e = Fn9485(m, d&-8+24)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = an + 1
	if G != 0 {
		goto t
	}
u:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ao&64 != 0 {
		p = e
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ap - 1
	p = e
	goto h
t:
	base.MemoryCopy(m, e+16, w, G)
	goto u
f:
	f = Fn9485(m, d&-8+24)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	H = d + 1
	if H != 0 {
		goto v
	}
w:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ax&64 != 0 {
		k = f
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay - 1
	k = f
	goto d
v:
	base.MemoryCopy(m, f+16, w, H)
	goto w
}
func Fn3440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, q, b, y, c, z, A, B, C, r, g, s, D, j, Z, E int32
	var t, k, F, aa, ab, ac, ad, G, H, I, d, J, K, u, v, L int32
	var l, ae, N, w, af, O, ag, ah, ai, P, Q, R, aj, ak, al, am int32
	var e, h, an, n, ao, f, S, T, U, i, ap, V, aq, W, o, ar int32
	var as, p, X, Y, at, au int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if uint32(l2) <= uint32(l1) {
		goto f
	}
	q = x
	b = l1
g:
	if q != 21043568 {
		goto h
	}
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = b - l1
	if uint32(C) < uint32(r+g) {
		goto j
	}
	t = r
k:
	if g != 0 {
		goto l
	}
m:
	k = g + t
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k
	F = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if F != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2591
	return b
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
n:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	O = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if ag == 1 {
		goto p
	}
	if O&255 == 59 {
		e = k
		goto b
	}
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, ak, b, 28)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	e = am
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	n = h + an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = h + ao ^ -1 + e
	if f == 0 {
		p = n
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	T = e - n
	if uint32(S) < uint32(n+T+f) {
		goto r
	}
	W = e
	o = n
s:
	if f == 0 {
		p = o
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+7)))
	base.MemoryCopy(m, o+as, W-f, f)
	p = o
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+7)))
	if Y != 0 {
		goto t
	}
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+7)))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = au + (p + f)
d:
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = I
	K = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(K) < uint32(u+d) {
		goto v
	}
	w = u
w:
	if d != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = w + d
	return J
f:
	I = x
	d = l2 - l1
	J = l1
	goto e
z:
	I = G
	d = l2 - l1
	J = l2
	goto e
A:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aa != 0 {
		goto B
	}
C:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	G = ad*14 + 21043568
	H = b + 1
	if H != l2 {
		q = G
		b = H
		goto g
	}
	goto z
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = q
D:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if z == y {
		goto A
	}
	if uint32(z) < uint32(y) {
		goto E
	}
	A = 8
F:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+A))))
	if B != 0 {
		c = B*14 + 21043568
		goto D
	}
	goto i
E:
	A = 10
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	D = g + C - s + 4096
	j = Fn3530(m, s, D)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = j
	if j == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = j + D
	E = j + (r - s)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = E
	t = E
	goto k
a:
	return 0
l:
	base.MemoryCopy(m, t, l1, g)
	goto m
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = c
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ab + (b - l1) - ac
	goto C
v:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	L = K + d - v + 4096
	l = Fn3530(m, v, L)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l
	if l == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l + L
	N = l + (u - v)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = N
	w = N
	goto w
x:
	base.MemoryCopy(m, w, l1, d)
	goto y
p:
	if O&255 == 59 {
		e = k
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	P = ah + ai + 1
	if uint32(P) < uint32(k) {
		goto H
	}
	Q = b
I:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if R == 61 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[23])))
	if aj == 255 {
		goto q
	}
	goto d
H:
	Q = P
	goto I
r:
	U = T - h + S + 4096
	i = Fn3530(m, h, U)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = i + U
		V = i + (e - h)
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = V
		aq = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		W = V
		o = i + aq
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
t:
	base.MemoryCopy(m, p, X+1, Y)
	goto u
}
func Fn3516(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, Q, R, S, c, T, e, U, i, V, W, X, Y, Z, w, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, j, f, ao int32
	var k, ap, aq, ar, as, at, x, au, av, aw, ax, ay, y, az, aA, aB int32
	var z, l, aC, d, aD, A, B, n, C, aE, aF, D, aG, aH, aI, aJ int32
	var aK, o, aL, aM, p, q, aN, aO, E, aP, r, F, aQ, aR, G, H int32
	var aS, I, aT, J, K, aU, g, aV, s, aW, aX, aY, aZ, a0, L, a1 int32
	var a2, a3, a4, t, a5, a6, N, a7, O, a8, h, a9, u, ba, bb, bc int32
	var bd, be, P, bf, bg, bh, bi, bj, bk, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if Q == 2 {
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aG == 0 {
		goto h
	}
	Fn3467(m, l0, l1, 29)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK == 0 {
		goto e
	}
	o = 0
i:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = aL + aM*o
	q = Fn3491(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = q
	if q == 0 {
		goto j
	}
	J = q
k:
	if J == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aV != 0 {
		goto m
	}
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a2 == 0 {
		goto o
	}
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a4)+144)) = 3
	return 1
b:
	return v
g:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if R != 0 {
		goto q
	}
r:
	c = Fn2946(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c == 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ae != 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	am = Fn3354(m, l1, c, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	j = am
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = j
	if j != 0 {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ay == 0 {
		goto w
	}
	z = 1
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l != 0 {
		goto x
	}
	C = 0
y:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C == aE {
		v = z
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aF != 0 {
		v = z
		goto b
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(D)
	return D
q:
	Fn3467(m, l0, l1, 2)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto r
	}
a:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U != 0 {
		goto z
	}
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ab == 0 {
		goto B
	}
C:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+144)) = 3
	return 1
z:
	i = 0
D:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+88))
	Fn2992(m, V+W*i, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = i + 1
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(w) < uint32(aa) {
		i = w
		goto D
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto C
t:
	Fn3467(m, l0, l1, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	ai = Fn3355(m, l1, c, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = ai
	goto u
v:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ao != 0 {
		goto E
	}
F:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if av == 0 {
		goto G
	}
H:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ax)+144)) = 3
	return 1
E:
	k = 0
I:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	Fn2992(m, ap+aq*k, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	x = k + 1
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(x) < uint32(au) {
		k = x
		goto I
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto H
w:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y - 1
J:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+88))
	Fn2992(m, c, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	return 1
x:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	d = 0
K:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d+aC))))
	A = aD - 9
	if 23 < uint32(A) {
		n = d
		goto f
	}
	if int32(1)<<(uint(A)%32)&8388635 == 0 {
		n = d
		goto f
	}
	B = d + 1
	if l != B {
		d = B
		goto K
	}
	n = l
f:
	C = n
	goto y
c:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bk
	v = 0
	goto b
e:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bj)
	goto c
L:
	t = 0
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = Fn3475(m, l0, a5+a6*t)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = N
	if N != 0 {
		goto N
	}
	O = t + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(O) < uint32(a8) {
		t = O
		goto M
	}
	goto c
h:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aH == 0 {
		goto c
	}
	goto L
j:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if aO != 1 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if E == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	r = aP
	F = E
O:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[24]))))
	if aR == 2 {
		goto P
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aS)
d:
	I = Fn3475(m, l0, p)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = I
	J = I
	goto k
P:
	G = 1
	H = F - G
	if H != 0 {
		r = r + G
		F = H
		goto O
	}
	goto d
l:
	K = o + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(K) < uint32(aU) {
		o = K
		goto i
	}
	goto e
m:
	s = 0
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	Fn2992(m, aW+aX*s, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	L = s + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(L) < uint32(a1) {
		s = L
		goto Q
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto p
N:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a9 != 0 {
		goto R
	}
S:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bg == 0 {
		goto T
	}
U:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bi)+144)) = 3
	return 1
R:
	u = 0
V:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+88))
	Fn2992(m, ba+bb*u, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	P = u + 1
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(P) < uint32(bf) {
		u = P
		goto V
	}
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto U
}
func Fn3631(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, af, b, t, ag, u, ah, ai, A, B, aj, e, v, ak, al, C int32
	var am, an, w, D, E, ao, F, ap, aq, g, G, x, H, I, J, ar int32
	var n, o, p, K, L, N, O, as, at, j, f, au, av, aw, ax, k int32
	var ay, l, h, az, aA, P, aB, aC, aD, aE, y, Q, z, R, aF, S int32
	var T, U, V, W, aG, aH, aI, X, aJ, aK, c, d, Y, Z, q, r int32
	var aa, ab, ac, s, ad, aL, aM, ae int32
	i = 0
	af = m.G0
	b = af - 560
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-5) <= 4294967292 {
		goto k
	}
	u = l0 + 48
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 6 {
		goto l
	}
	A = 1
	B = Fn9542(m, u, A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if B != 0 {
		e = B
		goto g
	}
	n = u
	o = 4
	p = A
e:
	K = n
	L = o
	N = p
	O = 9
m:
	Fn9525(m, O, N, 0, L, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	m.G0 = b + 560
	return
b:
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if au == -2147483648 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f|base.B2i32(aw != -2147483648) == 0 {
		goto o
	}
	k = Fn3616(m, j, 4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	l = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l <= h {
		goto p
	}
q:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	P = aA & 7
	if P != 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 4 < uint32(aD-21) {
		goto h
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aE&2 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y == 0 {
		c = l
		d = h
		goto c
	}
	Q = e + 16
	z = Q
	R = y
s:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	S = R - base.B2i32(aF < -64)
	T = z + 1
	if uint32(T) < uint32(Q+y) {
		z = T
		R = S
		goto s
	}
	c = S
	d = h
c:
	Y = 0
	if uint32(Y-d) < uint32(c) {
		goto t
	}
	Z = Y
u:
	if d < 0 {
		goto v
	}
	q = d
w:
	if f != 0 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 <= r {
		s = r
		goto f
	}
	if uint32(c) <= uint32(q) {
		goto y
	}
	aa = c - q
	ab = 0
	if uint32(ab-r) < uint32(aa) {
		goto z
	}
	ac = ab
A:
	s = ac
f:
	ad = Fn3632(m, e, q, s, k)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	aM = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if aM&64 != 0 {
		goto B
	}
	ae = 262
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto d
D:
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	j = at
	f = g
	goto b
k:
	Fn9524(m, 2, 4)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		K = i
		L = i
		N = i
		O = 1
		goto m
	}
a:
	return
g:
	v = l0 - -64
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ak == 4 {
		goto E
	}
	C = 2
	am = Fn9548(m, v, b+32, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto i
	}
	n = v
	o = i
	p = C
	goto e
l:
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	e = ai
	goto g
i:
	if t == 2 {
		goto F
	}
	w = l0 + 80
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if D != 4 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	g = 0
j:
	G = 0
	if t != 4 {
		j = G
		f = g
		goto b
	}
	x = l0 + 96
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if H == 6 {
		goto D
	}
	if H == 1 {
		j = G
		f = g
		goto b
	}
	I = 4
	J = Fn9542(m, x, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if J != 0 {
		j = J
		f = g
		goto b
	}
	n = x
	o = 5
	p = I
	goto e
E:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	goto i
F:
	j = i
	f = 1
	goto b
H:
	F = 3
	ap = Fn9548(m, w, b+28, F)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		n = w
		o = E
		p = F
		goto e
	}
	g = 0
	goto j
G:
	E = 1
	if D != E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = 1
	goto j
n:
	*(*int64)(unsafe.Add(a, uint32(b))) = 9223372034707292161
	Fn9533(m, 2, 8957673, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto d
o:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9223372034707292161
	Fn9533(m, 3, 8957673, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
p:
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f|base.B2i32(0 <= az) != 0 {
		c = l
		d = h
		goto c
	}
	goto q
r:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = base.I32_div_u_s(aB, P)
	c = aC
	d = h
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 16
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	if U == V {
		c = l
		d = h
		goto c
	}
	W = l
I:
	aG = *(*int32)(unsafe.Add(a, uint32(k)+32))
	aH = m.T0[aG].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+44, b+40, b+48, 128, b+36)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	X = aH + W
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aJ != 0 {
		W = X
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = X
	d = aK
	goto c
t:
	Z = c + d
	goto u
v:
	q = Z
	goto w
x:
	s = -1
	goto f
y:
	s = 0
	goto f
z:
	ac = r + aa
	goto A
B:
	ae = 6
	goto C
}
func Fn4158(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, O, b, i, e, j, z, c, d, A, P, Q, R, S, T, g int32
	var p, U, V, W, k, w, B, X, Y, Z, C, D, q, h, l, E int32
	var F, aa, ab, ac, G, H, n, r, s, t, u, v, ad, ae, I, af int32
	var ag, J, K, x, L, N, ah, y, ai, aj, ak, al, am, an int32
	var o, ao int64
	_, _ = W, Y
	f = 0
	O = m.G0
	b = O - 272
	m.G0 = b
	i = f
	e = f
	j = f
	z = -1
	c = f
	d = f
	A = f
d:
	if z != 1 {
		goto e
	}
	q = i
	h = e
	l = j
	E = A
f:
	if E == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	*(*int32)(unsafe.Add(a, _consts[25])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l
	ab = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 16
	Fn11863(m, 2, 8568078, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = 0
	H = c
h:
	*(*int32)(unsafe.Add(a, _consts[25])) = h
	n = q
	r = h
	s = l
	t = G
	u = H
	v = d
i:
	*(*int32)(unsafe.Add(a, _consts[26])) = n
	if t != 0 {
		goto j
	}
	I = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = s
	Fn11761(m, b+208)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = b + 272
	return
a:
	ag = int32(m.ExcTag)
	ao = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ag == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = j
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 248
	Q = Fn9560(m, P, 9051863, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if S == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = j
	g = b + 208
	p = *(*int32)(unsafe.Add(a, uint32(b)+248))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(g))) = o
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if U&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	W = 25635680
	k = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = k | 16384
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if k&32768 != 0 {
		goto q
	}
	Y = 25636280
	Z = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = b + 32
	C = b + 32
	D = b + 28
	if D == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	q = k
	h = Z
	l = w
	E = 0
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = j
	Fn11863(m, 8, 8832870, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = w
	B = Fn4250(m, b+208, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = k
	r = e
	s = w
	t = B
	u = c
	v = B
	goto i
r:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l
	F = Fn4250(m, b+208, 2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	G = F
	H = F
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = s
	Fn11612(m, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = s
	Fn9438(m, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	I = 3
	goto k
l:
	J = int32(ao)
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	x = *(*int32)(unsafe.Add(a, uint32(J)))
	L = b + 28
	N = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if N == 0 {
		goto c
	}
	if L == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if ah == L {
		goto s
	}
	y = 0
t:
	if y != 0 {
		goto u
	}
	Fn12098(m, x, K)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	y = N
	goto t
u:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+264))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+260))
	al = *(*int32)(unsafe.Add(a, uint32(b)+256))
	am = *(*int32)(unsafe.Add(a, uint32(b)+252))
	i = aj
	e = al
	j = ai
	z = y
	c = am
	d = ak
	A = K
	goto d
}
func Fn4546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, L, g, p, i, q, N, O, t, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, j, ap, u, v, b, aq, w, k, x, y, ar, as, at int32
	var au, av, z, aw, A, ax, B, ay, C, d, r, az, l, h, aA, D int32
	var E, c, aB, n, F, G, aC, aD, aE, aF, aG, H, aH, I, aI, J int32
	var aJ, K, e, s, aK, aL, o int32
	f = 0
	L = m.G0
	g = L - 16
	m.G0 = g
	p = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if q == f {
		o = p
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if N&1 == 0 {
		o = p
		goto e
	}
	if q == 0 {
		goto j
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(q)+144)))
	t = O
k:
	if t <= l1 {
		goto l
	}
	R = Fn11253(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	T = Fn11253(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = Fn20023(m, V, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	switch W - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto f
	case 3:
		goto o
	case 4:
		goto p
	default:
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if l1 < 0 {
		d = f
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j)+152)))
	if ap&12 != 0 {
		d = f
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(j)+144)))
	if uint32(u) <= uint32(l1) {
		d = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+116))
	if v == 0 {
		d = f
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	w = 40
	k = v + u*w + l1*w
	x = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	y = 514
	if x&y != y {
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if ar != 1 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+8))
	r = as
q:
	if r != 0 {
		goto r
	}
s:
	l = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = 0
	if l1 < h {
		e = h
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+152)))
	if aA&12 != 0 {
		e = h
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l)+144)))
	if uint32(D) <= uint32(l1) {
		e = h
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+116))
	if E == 0 {
		e = h
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	n = E + D*120 + l1*40
	F = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	G = 514
	if F&G != G {
		goto h
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	if aC != 1 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	s = aD
t:
	if s != 0 {
		goto u
	}
i:
	Fn9579(m, l2, 8537363, 5, g)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	o = 0
e:
	m.G0 = g + 16
	return o
j:
	t = 0
	goto k
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4512(m, P, l0, 8975606, 325)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		o = p
		goto e
	}
a:
	return 0
m:
	al = *(*int32)(unsafe.Add(a, _consts[28]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+176))
	Fn9576(m, l2, 8808405, 11, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn9572(m, l2, 8808118, 8, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
f:
	ah = *(*int32)(unsafe.Add(a, _consts[28]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+120))
	Fn9576(m, l2, 8808405, 11, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn9572(m, l2, 8808118, 8, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
o:
	Fn9592(m, g, 8991177)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto f
n:
	ac = *(*int32)(unsafe.Add(a, _consts[28]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+180))
	Fn9576(m, l2, 8808405, 11, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn9572(m, l2, 8808118, 8, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
p:
	Y = *(*int32)(unsafe.Add(a, _consts[28]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+248))
	Fn9576(m, l2, 8808405, 11, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn9572(m, l2, 8808118, 8, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
b:
	r = d
	goto q
g:
	if x&1 != 0 {
		d = f
		goto b
	}
	at = Fn19870(m, k, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if uint32(av) <= uint32(aq) {
		d = at
		goto b
	}
	z = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aw != 0 {
		d = z
		goto b
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(A)
	ax = *(*int32)(unsafe.Add(a, uint32(b)+304))
	B = ax - 1
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = B
	if B != 0 {
		goto v
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b)+310)))
	C = ay
w:
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(C)
	d = z
	goto b
v:
	C = 0
	goto w
r:
	Fn9577(m, l2, 8808236, 16, r)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto s
c:
	s = e
	goto t
h:
	if F&1 != 0 {
		e = h
		goto c
	}
	aE = Fn19870(m, n, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if uint32(aG) <= uint32(aB) {
		e = aE
		goto c
	}
	H = 0
	aH = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if aH != 0 {
		e = H
		goto c
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = I
	*(*uint8)(unsafe.Add(a, uint32(c)+87)) = uint8(I)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+304))
	J = aI - 1
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = J
	if J != 0 {
		goto x
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+310)))
	K = aJ
y:
	*(*uint16)(unsafe.Add(a, uint32(c)+308)) = uint16(K)
	e = H
	goto c
x:
	K = 0
	goto y
u:
	Fn9577(m, l2, 8837524, 5, s)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn4808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var N, v, b, n, O, P, j, Q, R, S, w, x, T, y, z, U int32
	var V, W, X, Y, Z, A, k, B, o, aa, c, ab, C, ac, p, ad int32
	var ae, d, e, q, D, E, af, r, ag, F, s, ah, ai, aj, ak, al int32
	var am, an, ao, ap, G, H, aq, ar, as, at, I, l, t, au, f, av int32
	var J, aw, u, ax, ay, g, K, az, aA, aB, aC, aD, aE, L, aF, aG int32
	var h, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, i int64
	_, _, _ = ar, aC, aD
	N = m.G0
	v = 16
	b = N - v
	m.G0 = b
	n = l1 + v
	*(*int32)(unsafe.Add(a, _consts[29])) = n
	if l5 != 1 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O == 0 {
		goto b
	}
	P = 58
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(P)
	j = Fn9494(m, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 1
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(R)
	Fn11507(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = 1
	*(*int32)(unsafe.Add(a, _consts[31])) = w
	x = 25635220
	T = Fn11250(m, x, 9188239, 3)
	a = m.M
	y = 0
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(base.B2i32(T != y))
	z = 4
	U = Fn11250(m, x, 8991601, z)
	a = m.M
	*(*uint8)(unsafe.Add(a, _consts[33])) = uint8(base.B2i32(U != y))
	Fn11252(m, 25545656, z, 3680, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn11252(m, 25545612, 4, 0, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn11252(m, 25545332, 4, 3680, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn11252(m, 25545380, 4, 0, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 257
	*(*uint16)(unsafe.Add(a, _consts[34])) = uint16(Z)
	A = b + 10
	k = b + 12
	if j != 0 {
		o = j
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B != 0 {
		o = B
		goto e
	}
	d = 0
c:
	if d != 0 {
		goto f
	}
g:
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(K)
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(K)
	Fn11312(m, 25545656)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn11312(m, 25545612)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[37])) = aB
	aH = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, _consts[39])) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, _consts[41])) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, _consts[43])) = aJ
	aC = 25545340
	aK = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, _consts[45])) = aK
	aL = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, _consts[47])) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, _consts[49])) = aM
	aD = 25545388
	aN = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, _consts[51])) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, _consts[53])) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, _consts[55])) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, _consts[57])) = aQ
	aE = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[59])) = aE
	L = 8
	*(*int32)(unsafe.Add(a, _consts[50])) = L
	*(*int32)(unsafe.Add(a, _consts[44])) = L
	Fn11316(m, 25636440)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
	i = 0
	*(*int64)(unsafe.Add(a, _consts[61])) = i
	*(*int64)(unsafe.Add(a, _consts[62])) = i
	*(*int64)(unsafe.Add(a, _consts[63])) = i
	*(*int64)(unsafe.Add(a, _consts[64])) = i
	*(*int64)(unsafe.Add(a, _consts[65])) = i
	Fn9438(m, j)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return 0
a:
	return 0
e:
	aa = Fn27962(m, o, A)
	a = m.M
	c = aa + o
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab == 0 {
		goto h
	}
	ac = Fn27950(m, c, A)
	a = m.M
	p = ac + c
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ad != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	d = c
	goto c
h:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	d = C
	goto c
i:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
	d = c
	goto c
f:
	e = d
	q = 0
j:
	D = 58
	E = Fn27947(m, e, D)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if af == D {
		goto k
	}
	r = 0
l:
	if r != 0 {
		goto m
	}
	ag = Fn27955(m, e)
	a = m.M
	F = ag
n:
	s = 0
	ah = Fn4810(m, e, F, s, s, b+4, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+224)) = q
	aq = *(*int32)(unsafe.Add(a, uint32(H)+180))
	ar = Fn9230(m, aq, 3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(at)+180)) = 0
	I = b + 10
	l = b + 12
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t != 0 {
		goto p
	}
	g = 0
d:
	if g != 0 {
		e = g
		q = q + 1
		goto j
	}
	goto g
k:
	r = E
	goto l
m:
	F = r - e
	goto n
o:
	aj = 0
	*(*uint16)(unsafe.Add(a, _consts[34])) = uint16(aj)
	Fn9438(m, j)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn11312(m, 25545332)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 8
	Fn11312(m, 25545380)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 8
	Fn11312(m, 25545656)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn11312(m, 25545612)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn11316(m, 25636440)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = G
	h = 0
	*(*int64)(unsafe.Add(a, _consts[61])) = h
	*(*int64)(unsafe.Add(a, _consts[62])) = h
	*(*int64)(unsafe.Add(a, _consts[63])) = h
	*(*int64)(unsafe.Add(a, _consts[64])) = h
	*(*int64)(unsafe.Add(a, _consts[65])) = h
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(G)
	goto b
p:
	au = Fn27962(m, t, I)
	a = m.M
	f = au + t
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if av == 0 {
		goto q
	}
	aw = Fn27950(m, f, I)
	a = m.M
	u = aw + f
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ax != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	g = f
	goto d
q:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	g = J
	goto d
r:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l))) = u + 1
	g = f
	goto d
}
func Fn5386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, c, b, ad, x, ae, l, af, ag, y, z, ah, A, n, ai, B int32
	var aj, o, ak, C, al, p, am, D, an, q, ao, ap, E, F, aq, G int32
	var H, I, J, K, L, ar, as, N, O, at, au, av, aw, P, ax, ay int32
	var Q, az, r, R, S, T, d, aA, aB, aC, aD, aE, aF, aG, U, aH int32
	var V, aI, W, aJ, aK, aL, X, aM, aN, aO, aP, aQ, s, t, Y, Z int32
	var f, g, h, i, aR, j int32
	var e int64
	var aS, u, aa, aT, v, ab, aU, w, ac float64
	k = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	ad = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(ad)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-7) <= 4294967293 {
		goto i
	}
	l = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af == 6 {
		goto j
	}
	y = 1
	z = Fn9542(m, l, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if z == 0 {
		Y = l
		Z = y
		goto g
	}
	A = z
k:
	n = l0 - -64
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ai == 5 {
		goto l
	}
	B = 2
	u = Fn9551(m, n, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if base.F64_ne(u, u) != 0 {
		s = n
		t = B
		goto d
	}
	aa = u
m:
	o = l0 + 80
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ak == 5 {
		goto n
	}
	C = 3
	v = Fn9551(m, o, C)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if base.F64_ne(v, v) != 0 {
		s = o
		t = C
		goto d
	}
	ab = v
o:
	p = l0 + 96
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if am == 5 {
		goto p
	}
	D = 4
	w = Fn9551(m, p, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if base.F64_ne(w, w) != 0 {
		s = p
		t = D
		goto d
	}
	ac = w
q:
	q = l0 + 112
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ao == 6 {
		goto r
	}
	E = 5
	F = Fn9542(m, q, E)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if F == 0 {
		Y = q
		Z = E
		goto g
	}
	G = F
s:
	H = 5
	if x == H {
		goto e
	}
	I = l0 + 128
	J = 7
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if K != J {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(I)))
	if L == 0 {
		goto e
	}
	ar = Fn5387(m, L, c+-48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		j = -1
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N != 0 {
		goto u
	}
	O = 0
v:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	P = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ay != 0 {
		goto w
	}
	Q = P
x:
	az = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = base.B2i32(N != 0)
	S = O
	T = at + (au + av) + base.B2i32(aw != P) + Q + 5
	d = az
y:
	aA = Fn27955(m, l2)
	a = m.M
	Fn5440(m, c+-16, S+T, l2, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn5481(m, c+-16, A, l1, l5)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn5475(m, c+-16, aa)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn5475(m, c+-16, ab)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn5475(m, c+-16, ac)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn5479(m, c+-16, G)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if l5 != 0 {
		goto z
	}
	U = 0
A:
	Fn5385(m, l1, c+-16, U, c+-48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V&64 != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	W = aI - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto b
	}
	if V&128 != 0 {
		goto B
	}
	Fn9438(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	if base.B2i32(l5 == 0)|(R^1) != 0 {
		goto h
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if aK == aL {
		goto h
	}
	X = 0
	Fn8924(m, X, 2, 8454495, X)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9438(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	j = -1
f:
	m.G0 = b - -64
	return j
c:
	Fn9525(m, i, h, 0, g, f)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	j = -1
	goto f
i:
	Fn9524(m, 5, 6)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		f = k
		g = 0
		h = k
		i = 1
		goto c
	}
a:
	return 0
g:
	f = Y
	g = 4
	h = Z
	i = 9
	goto c
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	A = ag
	goto k
d:
	f = s
	g = 20
	h = t
	i = 9
	goto c
l:
	aS = *(*float64)(unsafe.Add(a, uint32(n)))
	aa = aS
	goto m
n:
	aT = *(*float64)(unsafe.Add(a, uint32(o)))
	ab = aT
	goto o
p:
	aU = *(*float64)(unsafe.Add(a, uint32(p)))
	ac = aU
	goto q
r:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	G = ap
	goto s
e:
	r = 0
	R = r
	S = r
	T = H
	d = r
	goto y
t:
	if K == 1 {
		goto e
	}
	f = I
	g = J
	h = 6
	i = 9
	goto c
u:
	O = 2
	goto v
w:
	Q = ax | 2
	goto x
z:
	U = c + -50
	goto A
B:
	Fn27978(m, d)
	a = m.M
	goto b
h:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aQ
	j = 0
	goto f
}
func Fn5571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, J, b, K, L, N, s, O, t, P, u, Q, R, S, j, c int32
	var v, T, w, U, V, W, x, f, X, y, k, z, Y, A, Z, aa int32
	var ab, d, B, ac, C, ad, h, l, ae, D, E, af, ag, ah, ai, n int32
	var F, aj, ak, al, o, p, g, am, an, ao, ap, aq, ar, e, G, H int32
	var I, as, at, au, av, q, aw, ax, ay, r int32
	_ = ab
	i = 0
	J = m.G0
	b = J - 336
	m.G0 = b
	base.MemoryFill(m, b - -64, i, int32(255))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K != 0 {
		r = i
		goto d
	}
	L = Fn11410(m, 8928169, 29)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		r = i
		goto d
	}
	s = Fn11410(m, 8819601, 28)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = Fn11410(m, 8550211, 26)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = Fn11410(m, 8806324, 25)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if u == 0 {
		goto g
	}
	j = u
h:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v&64 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	w = T - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto b
	}
	if v&128 != 0 {
		goto i
	}
	Fn9438(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = W + 5
	f = Fn9485(m, x&-8+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	y = f + 16
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if z != 0 {
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	A = y + Y
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	*(*uint8)(unsafe.Add(a, uint32(A)+4)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(A))) = aa
	ab = Fn12061(m, b - -64, 255)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	C = ac - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto c
	}
	if B&128 != 0 {
		goto l
	}
	Fn9438(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	if t != 0 {
		goto m
	}
	h = 100
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 42
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b - -64
	l = Fn11845(m, 0, 8889015, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < j {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 9012780
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	ah = Fn5471(m, l0, 0, b+328, 9027697, 8556636, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = ah
p:
	if h < -1 {
		goto e
	}
	F = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ak = Fn5446(m, l0, aj, n)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak < 0 {
		q = F
		goto f
	}
	if s != 0 {
		goto q
	}
	o = 20000
r:
	p = F
s:
	g = Fn5458(m, l0, b+332)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if g != 0 {
		goto t
	}
u:
	if base.B2i32(base.B2i32(h == -1) == 0)&base.B2i32(h <= p) != 0 {
		goto e
	}
	ar = m.G0
	e = ar - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	G = 1000000
	H = base.I32_div_u_s(o, G)
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(H)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = (o - H*G) * 1000
	I = Fn27707(m, e)
	a = m.M
	if I != 0 {
		goto v
	}
w:
	m.G0 = e + 16
	as = *(*int32)(unsafe.Add(a, uint32(b)+328))
	at = Fn5446(m, l0, as, n)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if 0 <= at {
		p = p + 1
		goto s
	}
	q = 0
f:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(q)
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn9438(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	r = 0 - (ay ^ 1)
d:
	m.G0 = b + 336
	return r
a:
	return 0
g:
	R = Fn11410(m, 8819824, 18)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = R
	goto h
i:
	Fn27978(m, c)
	a = m.M
	goto b
j:
	base.MemoryCopy(m, y, k+16, z)
	goto k
l:
	Fn27978(m, d)
	a = m.M
	goto c
m:
	h = t
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j * 1000
	E = 2
	*(*int32)(unsafe.Add(a, uint32(b+20))) = E
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 9012700
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9012780
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	af = Fn5471(m, l0, 0, b+328, 9027697, 8876193, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = af
	goto p
q:
	o = s
	goto r
x:
	Fn9438(m, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	q = 1
	goto f
t:
	an = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if an == 3 {
		goto y
	}
z:
	Fn9438(m, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto u
y:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if ao^20267|(ap^75) == 0 {
		goto x
	}
	goto z
v:
	*(*int32)(unsafe.Add(a, _consts[68])) = I
	goto w
}
func Fn6262(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, b, aj, ak, al, e, A, am, an, B, ao, ap, aq, k, ar, as int32
	var at, au, r, C, D, av, l, E, aw, s, ax, F, ay, az, G, H int32
	var g, aA, aB, aC, aD, c, aE, n, aF, o, I, J, aG, aH, aI, p int32
	var aJ, aK, aL, K, t, L, N, aM, O, P, aN, aO, aP, Q, d, R int32
	var aQ, aR, S, u, aS, aT, f, aU, T, h, aV, i, aW, aX, aY, aZ int32
	var U, a0, V, a1, W, a2, X, a3, j, Y, a4, a5, a6, a7, Z, aa int32
	var a8, q, ab, a9, v, ba, bb, ac, w, x, ad, bc, ae, bd, af, ag int32
	var y, ah, be, bf, z, bg, bh, bi, bj, bk int32
	var bl int64
	_ = a5
	ai = m.G0
	b = ai - 80
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aj != 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(al-16)))
	if e == 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	k = Fn10037(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if k == 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+304))
	C = 9
	if r == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if D == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)+16))
	l = av
	E = D << 4
p:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if aw == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ax != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if ay != C {
		goto f
	}
	az = Fn27942(m, F+16, 8785793, C)
	a = m.M
	if az == 0 {
		g = s
		goto q
	}
f:
	G = 16
	H = E - G
	if H != 0 {
		l = l + G
		E = H
		goto p
	}
i:
	g = 0
q:
	if g == 0 {
		goto r
	}
	aD = m.G0
	c = aD - 32
	m.G0 = c
	aE = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aE == 0 {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	aF = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	o = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	if n&65280 == 0 {
		p = n
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if I&15 != 8 {
		goto t
	}
	J = 0
u:
	if J == 0 {
		goto v
	}
	Fn11800(m, c+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	p = aI
j:
	if p&255 == 11 {
		goto w
	}
	K = p
x:
	if K&255 != 4 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(S) < 256 {
		f = S
		goto d
	}
	u = 0
	Fn11869(m, u, 8930435, u)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	f = u
d:
	m.G0 = c + 32
	aU = *(*int32)(unsafe.Add(a, _consts[17]))
	if aU != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if T&f == 0 {
		goto z
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if Y != 0 {
		goto A
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if a7 != 2 {
		z = j
		goto g
	}
	if f&128 != 0 {
		z = j
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if aa != 0 {
		goto B
	}
k:
	y = 0
l:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y == 0 {
		z = ah
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	Fn11869(m, 0, 8908341, b+48)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
m:
	Fn9523(m)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		goto b
	}
a:
	return
n:
	A = *(*int32)(unsafe.Add(a, _consts[17]))
	if A != 0 {
		goto C
	}
D:
	B = 0
	Fn11869(m, B, 8491073, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
C:
	am = *(*int32)(unsafe.Add(a, uint32(A)+16))
	an = *(*int32)(unsafe.Add(a, _consts[69]))
	if am == an {
		goto b
	}
	goto D
o:
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	Fn11869(m, 0, 8880604, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
r:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	Fn11869(m, 0, 8785439, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
s:
	f = 127
	goto d
t:
	J = I & 128
	goto u
v:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aG + 1
	p = n
	goto j
E:
	Fn11796(m, c+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = 0
	goto d
w:
	aJ = Fn10028(m, c+16, k)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto E
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	K = aL
	goto x
y:
	t = c + 16
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if L == 10 {
		goto F
	}
	O = t
	P = L
G:
	switch P&255 - 2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	case 7:
		goto O
	case 8, 9, 13, 15:
		goto P
	case 10:
		goto Q
	case 11:
		goto R
	case 12:
		goto S
	case 14:
		goto T
	case 16:
		goto U
	case 17:
		goto V
	default:
		Q = 8710061
	}
W:
	d = Q
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	R = 0
	Fn11869(m, R, 8678423, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn11796(m, c+16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	f = R
	goto d
U:
	Q = 8704188
	goto W
I:
	d = 8779819
	goto c
H:
	d = 8799752
	goto c
P:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	d = 8493834
	goto c
T:
	d = 8894789
	goto c
S:
	d = 8890053
	goto c
M:
	d = 8414624
	goto c
R:
	d = 8837936
	goto c
Q:
	d = 8838188
	goto c
O:
	d = 8868385
	goto c
L:
	d = 8757634
	goto c
K:
	d = 8493975
	goto c
J:
	d = 8459706
	goto c
N:
	aN = *(*int32)(unsafe.Add(a, uint32(O)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	d = aP + 16
	goto c
F:
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	O = N + 8
	P = aM
	goto G
z:
	h = Fn9720(m, T)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	i = Fn9720(m, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY
	Fn11869(m, 0, 9244221, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if U&64 != 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	V = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto h
	}
	if U&128 != 0 {
		goto X
	}
	Fn9438(m, h)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
h:
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if W&64 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	X = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto b
	}
	if W&128 != 0 {
		goto Y
	}
	Fn9438(m, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
X:
	Fn27978(m, h)
	a = m.M
	goto h
Y:
	Fn27978(m, i)
	a = m.M
	goto b
A:
	a4 = *(*int32)(unsafe.Add(a, _consts[70]))
	a5 = Fn9980(m, a4, Y+16, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
g:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = Fn9719(m, b - -64, k, z, bg, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bl
	goto b
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	q = a8
	ab = aa << 4
Z:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if a9 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if v == j {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ba != bb {
		goto e
	}
	ac = 1
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if w == x {
		y = ac
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ad != bc {
		goto e
	}
	ae = 16
	bd = Fn27942(m, w+ae, x+ae, ad)
	a = m.M
	if bd == 0 {
		y = ac
		goto l
	}
e:
	af = 16
	ag = ab - af
	if ag != 0 {
		q = q + af
		ab = ag
		goto Z
	}
	goto k
	goto k
}
func Fn6528(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bc, c, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, L, bo, bp int32
	var bq, w, i, br, s, bs, bt, o, d, N, bu, b, O, P, bv, Q int32
	var bw, R, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, S, x, T, U int32
	var V, W, X, y, z, A, Y, Z, aa, ab, ac, ad, ae, af, e, ag int32
	var ah, f, ai, aj, g, ak, al, h, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, B int32
	var C, aJ, aK, aL, aM, aN, aO, aP, aQ, D, E, aR, aS, aT, aU, aV int32
	var aW, aX, F, G, aY, aZ, a0, a1, a2, a3, H, I, a4, a5, a6, bH int32
	var bI, bJ, p, k, bK, t, bL, bM, bN, a7, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, q, l, bX, u, bY, bZ, b0, a8, a9, b1, r, n, b2 int32
	var v, b3, b4, b5, ba, b6, b7, b8, b9, ca, bb, cb int32
	var J, j, cc, K int64
	_, _ = bp, b9
	bc = m.G0
	c = bc - 80
	m.G0 = c
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c+24))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 72
	be = Fn9560(m, bd, 8509542, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == -1 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bi != 24 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bl != 32 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(L+41) <= 16 {
		goto f
	}
	w = L + 16
	i = Fn9485(m, w&-8+24)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	s = i + 16
	bs = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+76))
	J = int64(*(*uint32)(unsafe.Add(a, uint32(c)+52)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+68))
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	j = int64(*(*uint32)(unsafe.Add(a, uint32(c)+48)))
	if uint64(j) < 4294967280 {
		goto g
	}
	Fn27482(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 80
	return
a:
	return
c:
	bg = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn6476(m, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
d:
	bj = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn9536(m, bj, 3, 8749408, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
e:
	bm = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn9536(m, bm, 4, 8746971, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
f:
	bo = *(*int32)(unsafe.Add(a, _consts[71]))
	bp = Fn9980(m, bo, 8424405, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
h:
	K = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if base.B2i32(uint64(K) <= uint64(base.I64_extend_i32_u(w)))&base.B2i32(18446744069414584345 < uint64(K-4294967271)) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	bb = base.I32_wrap_i64(K)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bb
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(bb+s))) = uint8(cb)
	goto b
g:
	N = c + 56
	bu = m.G0
	b = bu - 384
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	O = 16
	P = 12
	bv = *(*int32)(unsafe.Add(a, uint32(o+P)))
	Q = 8
	bw = *(*int32)(unsafe.Add(a, uint32(o+Q)))
	R = 4
	bx = *(*int32)(unsafe.Add(a, uint32(o+R)))
	by = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bz = *(*int32)(unsafe.Add(a, uint32(d+24)))
	bA = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bB = *(*int32)(unsafe.Add(a, uint32(d+O)))
	bC = *(*int32)(unsafe.Add(a, uint32(d+P)))
	bD = *(*int32)(unsafe.Add(a, uint32(d+Q)))
	bE = *(*int32)(unsafe.Add(a, uint32(d+R)))
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bF
	x = bG
	T = 857760878
	U = 1634760805
	V = 2036477234
	W = bv
	X = bx
	y = bC
	z = bD
	A = bE
	Y = by
	Z = bz
	aa = bB
	ab = 1797285236
	ac = bw
	ad = bA
	ae = 10
j:
	af = x + U
	e = 16
	ag = base.I32_rotl(S^af, e)
	ah = ag + aa
	f = 12
	ai = base.I32_rotl(ah^x, f)
	aj = ai + af
	g = 8
	ak = base.I32_rotl(aj^ag, g)
	al = ak + ah
	h = 7
	am = base.I32_rotl(al^ai, h)
	an = y + ab
	ao = base.I32_rotl(W^an, e)
	ap = ao + Y
	aq = base.I32_rotl(ap^y, f)
	ar = aq + an
	as = am + ar
	at = V + z
	au = base.I32_rotl(ac^at, e)
	av = au + Z
	aw = base.I32_rotl(av^z, f)
	ax = aw + at
	ay = base.I32_rotl(ax^au, g)
	az = base.I32_rotl(as^ay, e)
	aA = T + A
	aB = base.I32_rotl(X^aA, e)
	aC = aB + ad
	aD = base.I32_rotl(aC^A, f)
	aE = aD + aA
	aF = base.I32_rotl(aE^aB, g)
	aG = aF + aC
	aH = az + aG
	aI = base.I32_rotl(aH^am, f)
	B = aI + as
	C = base.I32_rotl(B^az, g)
	aJ = C + aH
	aK = base.I32_rotl(ao^ar, g)
	aL = aK + ap
	aM = base.I32_rotl(aL^aq, h)
	aN = aM + ax
	aO = base.I32_rotl(aN^aF, e)
	aP = aO + al
	aQ = base.I32_rotl(aP^aM, f)
	D = aQ + aN
	E = base.I32_rotl(D^aO, g)
	aR = E + aP
	aS = av + ay
	aT = base.I32_rotl(aS^aw, h)
	aU = aT + aE
	aV = base.I32_rotl(aU^ak, e)
	aW = aV + aL
	aX = base.I32_rotl(aW^aT, f)
	F = aX + aU
	G = base.I32_rotl(F^aV, g)
	aY = G + aW
	aZ = base.I32_rotl(aD^aG, h)
	a0 = aZ + aj
	a1 = base.I32_rotl(a0^aK, e)
	a2 = a1 + aS
	a3 = base.I32_rotl(a2^aZ, f)
	H = a3 + a0
	I = base.I32_rotl(H^a1, g)
	a4 = I + a2
	a5 = ae - 1
	if a5 != 0 {
		S = G
		x = base.I32_rotl(aJ^aI, h)
		T = F
		U = H
		V = D
		W = I
		X = E
		y = base.I32_rotl(aR^aQ, h)
		z = base.I32_rotl(aY^aX, h)
		A = base.I32_rotl(a4^a3, h)
		Y = aY
		Z = a4
		aa = aR
		ab = B
		ac = C
		ad = aJ
		ae = a5
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+O))) = H
	*(*int32)(unsafe.Add(a, uint32(b+44))) = I
	*(*int32)(unsafe.Add(a, uint32(b+40))) = C
	*(*int32)(unsafe.Add(a, uint32(b+36))) = E
	*(*int32)(unsafe.Add(a, uint32(b+32))) = G
	*(*int32)(unsafe.Add(a, uint32(b+28))) = B
	*(*int32)(unsafe.Add(a, uint32(b+24))) = D
	*(*int32)(unsafe.Add(a, uint32(b+20))) = F
	a6 = 16
	cc = *(*int64)(unsafe.Add(a, uint32(o+a6)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cc
	Fn27450(m, b - -64, b+4, b+a6)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn27387(m, b+128, b - -64)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = m.G0
	p = bJ - 16
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b - -64
	k = 0
k:
	bK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(bK+k))) = uint8(t)
	bL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(bL+k+1))) = uint8(t)
	bM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(bM+k+2))) = uint8(t)
	bN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(bN+k+3))) = uint8(t)
	a7 = k + 4
	if 64 != a7 {
		k = a7
		goto k
	}
	Fn27388(m, b+128, bt, J)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn27388(m, b+128, 24417088, (0-J)&15)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn27451(m, s, bs, j, b+4, b+16)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn27388(m, b+128, s, j)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn27388(m, b+128, 24417088, (0-j)&15)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn27388(m, b+128, b+56, 8)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	Fn27388(m, b+128, b+56, 8)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn27389(m, b+128, s+base.I32_wrap_i64(j))
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = m.G0
	q = bW - 16
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b + 128
	l = 0
l:
	bX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(bX+l))) = uint8(u)
	bY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(bY+l+1))) = uint8(u)
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(bZ+l+2))) = uint8(u)
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(b0+l+3))) = uint8(u)
	a8 = l + 4
	if 256 != a8 {
		l = a8
		goto l
	}
	a9 = 16
	b1 = m.G0
	r = b1 - a9
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b + a9
	n = 0
m:
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b2+n))) = uint8(v)
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(b3+n+1))) = uint8(v)
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(b4+n+2))) = uint8(v)
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(b5+n+3))) = uint8(v)
	ba = n + 4
	if 32 != ba {
		n = ba
		goto m
	}
	m.G0 = b + 384
	if N != 0 {
		goto n
	}
o:
	goto h
n:
	*(*int64)(unsafe.Add(a, uint32(N))) = j + 16
	goto o
i:
	Fn9438(m, i)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[71]))
	b9 = Fn9980(m, b8, 8424405, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, A, b, c, B, C, D, q, E, F, G, H, I, J, K, L int32
	var i, N, O, r, P, s, Q, R, t, S, d, T, U, V, h, g int32
	var W, X, Y, u, v, w, Z, j, aa, ab, ac, ad, ae, af, ag, ah int32
	var k, ai, aj, ak, al, am, an, ao, ap, l, aq, ar, f, x, as, at int32
	var y, au, av, aw, o, ax, ay, az, n, aA, z, aB, p int32
	_, _, _ = C, aq, av
	e = 0
	A = m.G0
	b = A - 592
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(e)
	c = Fn7520(m, l0, l1, l3, l5, b+588, b+584, b+580, b+576)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		f = e
		goto b
	}
	C = Fn9240(m, c, 9350555, 8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(q)
	E = Fn9244(m, c, b+48, 511, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		f = e
		goto b
	}
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if 9 < uint32((G-48)&255) {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if 9 < uint32((H-48)&255) {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if 9 < uint32((I-48)&255) {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	if J == 32 {
		goto k
	}
c:
	K = Fn9244(m, c, b+48, 511, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto j
	}
	f = e
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if x != 0 {
		goto l
	}
m:
	if c != 0 {
		goto n
	}
f:
	o = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if ax == o {
		p = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	Fn9217(m, l0, l5, l3, 60, 8563597, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	p = o
g:
	m.G0 = b + 592
	return p
h:
	Fn8076(m, u)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = Fn9458(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	z = Fn9228(m, 22921788, n, 0, l2)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = z
		p = z
		goto g
	}
a:
	return 0
k:
	i = Fn27940(m, b+48, 0, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if uint32(i-300) < 4294967196 {
		f = i
		goto b
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(O)
	r = Fn7521(m, c, b+32, b+572)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if r == 0 {
		f = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if s == 0 {
		goto o
	}
	t = s
p:
	S = m.G0
	d = S - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	T = Fn11843(m, d+12, 0, 8952043, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = 0
	g = Fn9276(m, V, T, 8, 2, h, h, h, h, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9438(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.G0 = d + 16
	if g == 0 {
		f = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+584))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if v != 0 {
		goto q
	}
	w = 9215187
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn9247(m, c, 9349712, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(j)
	aa = Fn9244(m, c, b+48, 511, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		l = j
		goto d
	}
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if 9 < uint32((ac-48)&255) {
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if 9 < uint32((ad-48)&255) {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if 9 < uint32((ae-48)&255) {
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	if af == 32 {
		goto t
	}
e:
	ag = Fn9244(m, c, b+48, 511, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto s
	}
	l = j
d:
	aq = Fn9230(m, g, 3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = l
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+584))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	t = R + 16
	goto p
q:
	w = v + 16
	goto r
t:
	k = Fn27940(m, b+48, 0, 10)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if base.B2i32(k != 150)&base.B2i32(k != 125) != 0 {
		l = k
		goto d
	}
	Fn9265(m, g, l5)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if ak == 0 {
		goto h
	}
	al = Fn9277(m, g, 57, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 0 <= al {
		goto u
	}
v:
	Fn9217(m, l0, l5, l3, 56, 8853939, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = k
	goto d
u:
	an = Fn9278(m, g, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if 0 <= an {
		goto h
	}
	goto v
l:
	Fn8076(m, x)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto m
n:
	if l5 == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(l5)))
	if at == 0 {
		goto i
	}
	y = 0
	Fn9234(m, l5, 9, 2, b+48, f, y, y)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
i:
	av = Fn9230(m, c, 3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7564(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, af, b, E, q, F, ag, G, f, r, H, t, ah, ai, I, J int32
	var aj, u, ak, v, K, L, N, al, am, i, w, an, ao, x, ap, aq int32
	var j, k, l, n, ar, s, as, y, O, P, Q, at, au, av, R, S int32
	var aw, T, U, ax, ay, az, V, c, aA, W, aB, aC, X, z, aD, Y int32
	var aE, aF, aG, aH, aI, Z, A, B, aJ, aK, C, D, aL, d, e, aM int32
	var aN, aO, o, aP, aQ, p, aR, aa, ab, ac, ad, aS, aT, aU, g, aV int32
	var ae int32
	h = 0
	af = m.G0
	b = af - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	E = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-5) <= 4294967291 {
		goto l
	}
	f = l0 + 48
	r = 9
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if 1 < uint32((H-7)&255) {
		j = E
		k = f
		l = r
		n = 6
		goto c
	}
	if q == 1 {
		goto m
	}
	t = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ah == 6 {
		goto n
	}
	I = 2
	J = Fn9542(m, t, I)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if J != 0 {
		u = J
		goto f
	}
	j = I
	k = t
	l = r
	n = 4
c:
	Fn9525(m, l, j, 0, n, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
g:
	m.G0 = b + 16
	return
h:
	if y&255 == 8 {
		goto o
	}
	X = y
p:
	z = 0
	switch X&255 - 7 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		A = z
		B = z
	}
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7563(m, A, b+8, O, Q, 0, B, P, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C != 0 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, _consts[16]))
	g = aU
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aV&64 != 0 {
		goto t
	}
	ae = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto g
e:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	y = as
	O = u + 16
	P = s
	Q = ak
	goto h
l:
	F = 1
	Fn9524(m, F, 4)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		G = 0
		j = G
		k = h
		l = F
		n = G
		goto c
	}
b:
	return
m:
	y = H
	O = 0
	P = h
	Q = h
	goto h
f:
	ak = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uint32(q) < 3 {
		goto v
	}
	v = l0 + 80
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if K != 6 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	i = am
j:
	if q != 4 {
		s = i
		goto e
	}
	w = l0 + 96
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if an == 4 {
		goto x
	}
	x = 4
	ap = Fn9548(m, w, b+x, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap != 0 {
		s = i
		goto e
	}
	j = x
	k = w
	l = r
	n = 0
	goto c
n:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	u = ai
	goto f
v:
	s = h
	goto e
w:
	if K == 1 {
		i = h
		goto j
	}
	L = 3
	N = Fn9542(m, v, L)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if N != 0 {
		i = N
		goto j
	}
	j = L
	k = v
	l = r
	n = 5
	goto c
x:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	s = i
	goto e
o:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+19)))
	if av&16 != 0 {
		goto y
	}
	W = 0
	Fn8924(m, W, 8192, 8938011, W)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	X = aC
	goto p
y:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if R == 10 {
		goto z
	}
	T = f
	U = R
A:
	switch U&255 - 2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8, 9, 13, 15:
		goto J
	case 10:
		goto K
	case 11:
		goto L
	case 12:
		goto M
	case 14:
		goto N
	case 16:
		goto O
	case 17:
		goto P
	default:
		V = 8710061
	}
Q:
	c = V
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn9532(m, 1, 8679603, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto g
O:
	V = 8704188
	goto Q
C:
	c = 8779819
	goto a
B:
	c = 8799752
	goto a
J:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	c = 8493834
	goto a
N:
	c = 8894789
	goto a
M:
	c = 8890053
	goto a
G:
	c = 8414624
	goto a
L:
	c = 8837936
	goto a
K:
	c = 8838188
	goto a
I:
	c = 8868385
	goto a
F:
	c = 8757634
	goto a
E:
	c = 8493975
	goto a
D:
	c = 8459706
	goto a
H:
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	c = az + 16
	goto a
z:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	T = S + 8
	U = aw
	goto A
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aI == 8 {
		goto R
	}
	Z = 0
S:
	A = aG
	B = Z
	goto i
q:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	A = aD
	B = z
	goto i
R:
	Z = f
	goto S
s:
	D = 0
	aL = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*uint8)(unsafe.Add(a, uint32(C+aL)+16)) = uint8(D)
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == D {
		g = D
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aM) <= uint32(e) {
		goto T
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aN&64 != 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO != 1 {
		goto k
	}
	o = Fn9490(m, d, 1, e, 24)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aQ & -513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	g = o
	goto d
T:
	g = d
	goto d
k:
	p = Fn9485(m, e&-8+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(aa) {
		goto U
	}
	ab = aa
V:
	ac = ab + 1
	if ac != 0 {
		goto W
	}
X:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aS&64 == 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	g = p
	goto d
U:
	ab = e
	goto V
W:
	ad = 16
	base.MemoryCopy(m, p+ad, d+ad, ac)
	goto X
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aT - 1
	goto Z
t:
	ae = 6
	goto u
}
func Fn7660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, D, E, i, F, h, j, k, G, H, I, l, J, s, n, t int32
	var o, u, v, p, e, f, K, L, N, O, P, Q, R, S, q, w int32
	var x, y, z, A, r, B, T, U, C, V, W, g, X, b, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, c int32
	var ak, al, am int64
	d = 4
	if uint32(l2) < 8 {
		c = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = m.T0[E].(func(*base.Module, int32, int32) int32)(m, D, 8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if i == 0 {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ak + 8
	h = 8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = int32(uint32((j^base.I32_rotr(j, int32(16)))&-16711936)>>(uint(h)%32)) ^ base.I32_rotr(j, h)
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = G
	switch k {
	case 0:
		goto i
	case 1:
		goto j
	default:
		e = k
		f = h
	}
k:
	if uint32(e) < uint32(f) {
		c = d
		goto b
	}
	if uint32(l2) < uint32(e) {
		c = d
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if K == 1635018093 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if L == 1836345712 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if N == 1634562153 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if O == 1701868393 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if P == 1769498992 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if Q == 1717924457 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if R == 1131967841 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if S != 1718511977 {
		goto l
	}
c:
	r = f | 4
	B = 1
m:
	if uint32(e) < uint32(r) {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = e - r
	if l0 == 0 {
		goto n
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	C = U + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	if uint32(C) <= 4095 {
		goto f
	}
	return 3
b:
	return c
d:
	return 0
h:
	return 2
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	e = p
	f = v
	goto k
i:
	if l0 != 0 {
		c = d
		goto b
	}
	v = h
	p = l2
	goto g
j:
	if uint32(l2) < 16 {
		c = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = m.T0[I].(func(*base.Module, int32, int32) int32)(m, H, 8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if l == 0 {
		goto o
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = al + 8
	s = 16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	t = 8
	if int32(uint32((n^base.I32_rotr(n, s))&-16711936)>>(uint(t)%32))^base.I32_rotr(n, t) != 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l)+4))
	u = 8
	v = s
	p = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(u)%32)) ^ base.I32_rotr(o, u)
	goto g
o:
	return 2
p:
	return 3
l:
	q = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	w = 8
	x = int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(w)%32)) ^ base.I32_rotr(q, w)
	y = 1768842853
	z = base.B2i32(uint32(y) < uint32(x)) - base.B2i32(uint32(x) < uint32(y))
	if z != 0 {
		goto q
	}
	A = f | 4
r:
	r = A
	B = base.B2i32(z == 0)
	goto m
q:
	A = f
	goto r
f:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 0
	if B == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = m.T0[W].(func(*base.Module, int32, int32) int32)(m, V, 4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	if g == 0 {
		c = 2
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = am + 4
	b = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = b
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = Y | (Z<<16 | aa<<8)
	ab = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(b == 0)&base.B2i32(ab == 1635018093) != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(ac == 1836345712)&base.B2i32(uint32(b) < 2) != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(ad == 1634562153)&base.B2i32(uint32(b) < 2) != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(b == 0)&base.B2i32(ae == 1701868393) != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(b == 0)&base.B2i32(af == 1769498992) != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(ag == 1717924457)&base.B2i32(uint32(b) < 2) != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(b == 0)&base.B2i32(ah == 1131967841) != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(ai == 1718511977)&base.B2i32(uint32(b) < 2) != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if base.B2i32(aj == 1701211753)&base.B2i32(b&254 == 2) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 1885956979
a:
	c = 0
	goto b
n:
	T = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if T == 1887007846 {
		goto f
	}
	goto e
	goto e
}
func Fn7774(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, T, b, x, y, U, n, V, z, A, W, B, h, C, X, Y int32
	var D, E, F, G, H, I, J, Z, o, p, q, r, aa, i, K, e int32
	var ab, s, ac, t, c, ad, u, L, N, j, f, k, O, P, Q, v int32
	var R, w, ae, S, af, ag, ah, ai, d, aj, ak, al, am, an, g, ao int32
	var ap int32
	var aq, ar int64
	_, _ = ah, am
	l = 0
	T = m.G0
	b = T - 1152
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-3) <= 4294967293 {
		goto g
	}
	n = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V != 6 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B != 0 {
		h = B
		goto d
	}
	F = 0
i:
	if x == 1 {
		i = 0
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 3 {
		i = 1
		goto b
	}
	H = 2
	if G == H {
		goto j
	}
	I = l0 - -64
	J = Fn9545(m, I, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if J != 2 {
		goto k
	}
	o = 9
	p = I
	q = H
	r = 2
e:
	Fn9525(m, o, r, 0, q, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	m.G0 = b + 1152
	return
b:
	K = 0
	e = Fn9264(m, F+16, 8990680, 8, K, K)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1167088121787636991
	s = Fn9235(m, e, b+128, 1024)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 0 < s {
		goto m
	}
	S = s
n:
	if 0 <= S {
		goto o
	}
	Fn7772(m, b+96, b+4)
	a = m.M
	am = Fn9230(m, e, 3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
k:
	i = base.B2i32(J != 0)
	goto b
j:
	i = 0
	goto b
g:
	y = 1
	Fn9524(m, y, 2)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		o = y
		p = l
		q = l
		r = l
		goto e
	}
a:
	return
f:
	o = 9
	p = n
	q = D
	r = E
	goto e
d:
	C = 16
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = Fn27955(m, h+C)
	a = m.M
	if X == Y {
		F = h
		goto i
	}
	D = C
	E = 1
	goto f
h:
	z = 1
	A = Fn9542(m, n, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if A != 0 {
		h = A
		goto d
	}
	D = 16
	E = z
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
m:
	t = b + 32
	c = s
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = 3
	N = u + c<<(uint(L)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad + int32(uint32(c)>>29) + base.B2i32(uint32(N) < uint32(u))
	j = int32(uint32(u)>>(uint(L)%32)) & 63
	f = 64 - j
	if uint32(f) <= uint32(c) {
		goto r
	}
	Q = j
	v = 0
s:
	R = c - v
	if R != 0 {
		goto t
	}
u:
	w = Fn9235(m, e, b+128, 1024)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 < w {
		c = w
		goto q
	}
	S = w
	goto n
r:
	if f != 0 {
		goto v
	}
w:
	Fn7771(m, b+4, t)
	a = m.M
	if uint32(j^127) < uint32(c) {
		goto x
	}
	P = f
y:
	Q = 0
	v = P
	goto s
v:
	base.MemoryCopy(m, j+t, b+128, f)
	goto w
x:
	k = f
z:
	Fn7771(m, b+4, k+(b+128))
	a = m.M
	O = k - -64
	if uint32(k+127) < uint32(c) {
		k = O
		goto z
	}
	P = O
	goto y
t:
	base.MemoryCopy(m, Q+t, b+128+v, R)
	goto u
A:
	g = Fn9464(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 171798691840
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	Fn11767(m, g+16, b+96, 20)
	a = m.M
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(g+56))) = uint8(ap)
	goto c
o:
	af = Fn9237(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn7772(m, b+96, b+4)
	a = m.M
	ah = Fn9230(m, e, 3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if af == 0 {
		goto p
	}
	if i == 0 {
		goto A
	}
	d = Fn9461(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	aq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ar
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = al
	goto c
}
func Fn9373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, cG, aq, cH, F, b, e, cI, cJ, ar, cK, cL, cM, cN, cO, z int32
	var K, cP, g, k, cQ, cR, L, as, N, at, au, av, aw, O, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, P, l, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, A, Q, aS, aT, cS, aU, cT, aV, aW, R, aX int32
	var n, S, aY, cU, aZ, T, a0, cV, a1, U, a2, o, a3, cW, a4, cX int32
	var a5, a6, a7, a8, cY, c, f, G, cZ, c0, a9, c1, c2, c3, c4, c5 int32
	var B, V, c6, h, p, c7, c8, W, ba, X, bb, bc, bd, be, Y, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, Z, q, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, C, aa, bA, bB, c9, bC, da, bD, bE, ab int32
	var bF, r, ac, bG, db, bH, ad, bI, dc, bJ, ae, bK, s, bL, bM, dd int32
	var bN, bO, bP, bQ, de, d, df, H, bR, dg, dh, bS, di, dj, dk, dl int32
	var dm, D, af, dn, i, t, do, dp, ag, bT, ah, bU, bV, bW, bX, ai int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, aj, u, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, E, ak, cj, ck, dq, cl, dr, cm, cn int32
	var al, co, v, am, cp, ds, cq, an, cr, dt, cs, ao, ct, w, cu, cv int32
	var du, cw, cx, cy, cz, dv, j, cA, cB, ap, cC, cD, I, cE, J, cF int32
	var x int32
	y = 1612824704
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if cG != 0 {
		x = y
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aq != 2 {
		goto h
	}
	if l1 == 0 {
		x = y
		goto d
	}
i:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if cH&16 != 0 {
		x = y
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e != 0 {
		goto j
	}
	ar = 0
k:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(F)+25)))
	if cK == 1 {
		goto l
	}
	a6 = -486539265
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if a7 == 0 {
		c = a6
		f = e
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if a8 < 0 {
		c = a6
		f = e
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(a7+a8*24)))
	c = cY
	f = e
a:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f != 0 {
		goto m
	}
	a9 = 0
n:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+25)))
	if c1 == 1 {
		goto o
	}
	bO = -486539265
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bP == 0 {
		d = bO
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if bQ < 0 {
		d = bO
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(bP+bQ*24)))
	d = de
b:
	df = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if df == 3 {
		goto p
	}
	cA = 0
q:
	if d&64 != 0 {
		goto r
	}
	cB = 1073741952
s:
	if c&64 != 0 {
		goto t
	}
	ap = 1073741952
u:
	cC = ap | 32768
	if cA&1 != 0 {
		goto v
	}
	cD = ap
w:
	if (c|d)&96 != 0 {
		goto x
	}
	I = cD
y:
	if d&991 != 0 {
		goto z
	}
	cE = I
A:
	if c&991 != 0 {
		goto B
	}
	J = I
C:
	if J&114688 != 0 {
		goto D
	}
	cF = J
E:
	x = cF
d:
	return x
h:
	if l1 == 0 {
		x = y
		goto d
	}
	if aq == 3 {
		goto i
	}
	x = y
	goto d
j:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cJ = base.I32_div_s(F-cI, int32(28))
	ar = e + cJ*36
	goto k
l:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if cL&2 != 0 {
		goto F
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	z = cN + cO<<4
G:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	switch K - 7 {
	case 0:
		goto H
	default:
	case 4:
		c = -521143298
		f = e
		goto a
	}
	a4 = int32(1) << (uint(K) % 32)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if cX != 0 {
		c = a4
		f = e
		goto a
	}
	if K == 6 {
		goto I
	}
	a5 = a4
J:
	c = a5
	f = e
	goto a
F:
	cM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	z = cM
	goto G
H:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if cP != 0 {
		goto K
	}
	g = -2147483520
L:
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if cQ == 0 {
		goto M
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if cR&4 != 0 {
		goto N
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aR == 0 {
		o = g
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Q = 24
	aS = aR * Q
	aT = aS - Q
	cS = base.I32_div_u_s(aT, Q)
	if cS&1 != 0 {
		goto O
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aU != 0 {
		goto P
	}
	aW = g
Q:
	R = aW
	aX = A + 24
R:
	if uint32(aT) < 24 {
		o = R
		goto e
	}
	n = aX
	S = R
S:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if aY != 0 {
		goto T
	}
	T = S
U:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(n+32))))
	if a0 != 0 {
		goto V
	}
	U = T
W:
	a2 = n + 48
	if a2 != A+aS {
		n = a2
		S = U
		goto S
	}
	o = U
e:
	a3 = o
X:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c = a3
	f = cW
	goto a
K:
	g = -1073741696
	goto L
M:
	a3 = g | 536870912
	goto X
N:
	L = g | 2097152
	as = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if as == 0 {
		o = L
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+16))
	at = 4
	au = as << (uint(at) % 32)
	av = au - 16
	aw = (int32(uint32(av)>>(uint(at)%32)) + 1) & 3
	if aw == 0 {
		goto Y
	}
	O = N
	ax = aw << 4
	ay = L
Z:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(O+8))))
	if az != 0 {
		goto aa
	}
	aA = 0
ab:
	aB = aA | ay
	aC = 16
	aD = O + aC
	aE = ax - aC
	if aE != 0 {
		O = aD
		ax = aE
		ay = aB
		goto Z
	}
	aF = aD
	P = aB
ac:
	if uint32(av) < 48 {
		o = P
		goto e
	}
	l = aF
	aG = P
ad:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l+56))))
	if aH != 0 {
		goto ae
	}
	aI = 0
af:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+40))))
	if aJ != 0 {
		goto ag
	}
	aK = 0
ah:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l+24))))
	if aL != 0 {
		goto ai
	}
	aM = 0
aj:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if aN != 0 {
		goto ak
	}
	aO = 0
al:
	aP = aI | (aK | (aM | (aO | aG)))
	aQ = l - -64
	if aQ != N+au {
		l = aQ
		aG = aP
		goto ad
	}
	o = aP
	goto e
Y:
	aF = N
	P = L
	goto ac
aa:
	aA = int32(1024) << (uint(az) % 32)
	goto ab
ae:
	aI = int32(1024) << (uint(aH) % 32)
	goto af
ag:
	aK = int32(1024) << (uint(aJ) % 32)
	goto ah
ai:
	aM = int32(1024) << (uint(aL) % 32)
	goto aj
ak:
	aO = int32(1024) << (uint(aN) % 32)
	goto al
O:
	R = g
	aX = A
	goto R
P:
	cT = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if cT != 0 {
		goto am
	}
	aV = 4194304
an:
	aW = int32(int64(int32(1024)<<(uint(aU)%32))|int64(aV)) | g
	goto Q
am:
	aV = 8388608
	goto an
T:
	cU = *(*int32)(unsafe.Add(a, uint32(n+20)))
	if cU != 0 {
		goto ao
	}
	aZ = 4194304
ap:
	T = int32(int64(int32(1024)<<(uint(aY)%32))|int64(aZ)) | S
	goto U
ao:
	aZ = 8388608
	goto ap
V:
	cV = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if cV != 0 {
		goto aq
	}
	a1 = 4194304
ar:
	U = int32(int64(int32(1024)<<(uint(a0)%32))|int64(a1)) | T
	goto W
aq:
	a1 = 8388608
	goto ar
I:
	a5 = -2147483584
	goto J
m:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c0 = base.I32_div_s(G-cZ, int32(28))
	a9 = f + c0*36
	goto n
o:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if c2&2 != 0 {
		goto as
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	B = c4 + c5<<4
at:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	switch V - 7 {
	case 0:
		goto au
	default:
	case 4:
		d = -521143298
		goto b
	}
	bM = int32(1) << (uint(V) % 32)
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if dd != 0 {
		d = bM
		goto b
	}
	if V == 6 {
		goto av
	}
	bN = bM
aw:
	d = bN
	goto b
au:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if c6 != 0 {
		goto ax
	}
	h = -2147483520
ay:
	p = *(*int32)(unsafe.Add(a, uint32(B)))
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if c7 == 0 {
		goto az
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if c8&4 != 0 {
		goto aA
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if bz == 0 {
		s = h
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aa = 24
	bA = bz * aa
	bB = bA - aa
	c9 = base.I32_div_u_s(bB, aa)
	if c9&1 != 0 {
		goto aB
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if bC != 0 {
		goto aC
	}
	bE = h
aD:
	ab = bE
	bF = C + 24
aE:
	if uint32(bB) < 24 {
		s = ab
		goto f
	}
	r = bF
	ac = ab
aF:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if bG != 0 {
		goto aG
	}
	ad = ac
aH:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(r+32))))
	if bI != 0 {
		goto aI
	}
	ae = ad
aJ:
	bK = r + 48
	if bK != C+bA {
		r = bK
		ac = ae
		goto aF
	}
	s = ae
f:
	bL = s
aK:
	d = bL
	goto b
as:
	c3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	B = c3
	goto at
ax:
	h = -1073741696
	goto ay
az:
	bL = h | 536870912
	goto aK
aA:
	W = h | 2097152
	ba = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if ba == 0 {
		s = W
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bb = 4
	bc = ba << (uint(bb) % 32)
	bd = bc - 16
	be = (int32(uint32(bd)>>(uint(bb)%32)) + 1) & 3
	if be == 0 {
		goto aL
	}
	Y = X
	bf = be << 4
	bg = W
aM:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(Y+8))))
	if bh != 0 {
		goto aN
	}
	bi = 0
aO:
	bj = bi | bg
	bk = 16
	bl = Y + bk
	bm = bf - bk
	if bm != 0 {
		Y = bl
		bf = bm
		bg = bj
		goto aM
	}
	bn = bl
	Z = bj
aP:
	if uint32(bd) < 48 {
		s = Z
		goto f
	}
	q = bn
	bo = Z
aQ:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(q+56))))
	if bp != 0 {
		goto aR
	}
	bq = 0
aS:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(q+40))))
	if br != 0 {
		goto aT
	}
	bs = 0
aU:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(q+24))))
	if bt != 0 {
		goto aV
	}
	bu = 0
aW:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if bv != 0 {
		goto aX
	}
	bw = 0
aY:
	bx = bq | (bs | (bu | (bw | bo)))
	by = q - -64
	if by != X+bc {
		q = by
		bo = bx
		goto aQ
	}
	s = bx
	goto f
aL:
	bn = X
	Z = W
	goto aP
aN:
	bi = int32(1024) << (uint(bh) % 32)
	goto aO
aR:
	bq = int32(1024) << (uint(bp) % 32)
	goto aS
aT:
	bs = int32(1024) << (uint(br) % 32)
	goto aU
aV:
	bu = int32(1024) << (uint(bt) % 32)
	goto aW
aX:
	bw = int32(1024) << (uint(bv) % 32)
	goto aY
aB:
	ab = h
	bF = C
	goto aE
aC:
	da = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if da != 0 {
		goto aZ
	}
	bD = 4194304
a0:
	bE = int32(int64(int32(1024)<<(uint(bC)%32))|int64(bD)) | h
	goto aD
aZ:
	bD = 8388608
	goto a0
aG:
	db = *(*int32)(unsafe.Add(a, uint32(r+20)))
	if db != 0 {
		goto a1
	}
	bH = 4194304
a2:
	ad = int32(int64(int32(1024)<<(uint(bG)%32))|int64(bH)) | ac
	goto aH
a1:
	bH = 8388608
	goto a2
aI:
	dc = *(*int32)(unsafe.Add(a, uint32(r+44)))
	if dc != 0 {
		goto a3
	}
	bJ = 4194304
a4:
	ae = int32(int64(int32(1024)<<(uint(bI)%32))|int64(bJ)) | ad
	goto aJ
a3:
	bJ = 8388608
	goto a4
av:
	bN = -2147483584
	goto aw
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bR != 0 {
		goto a5
	}
	bS = 0
a6:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(H)+25)))
	if di == 1 {
		goto a7
	}
	cx = -486539265
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if cy == 0 {
		j = cx
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(bS)))
	if cz < 0 {
		j = cx
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(cy+cz*24)))
	j = dv
c:
	cA = base.B2i32(j&96 != 0)
	goto q
a5:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dh = base.I32_div_s(H-dg, int32(28))
	bS = bR + dh*36
	goto a6
a7:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if dj&2 != 0 {
		goto a8
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dm = *(*int32)(unsafe.Add(a, uint32(H)+4))
	D = dl + dm<<4
a9:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	switch af - 7 {
	case 0:
		goto ba
	default:
	case 4:
		j = -521143298
		goto c
	}
	cv = int32(1) << (uint(af) % 32)
	du = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if du != 0 {
		j = cv
		goto c
	}
	if af == 6 {
		goto bb
	}
	cw = cv
bc:
	j = cw
	goto c
a8:
	dk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	D = dk
	goto a9
ba:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if dn != 0 {
		goto bd
	}
	i = -2147483520
be:
	t = *(*int32)(unsafe.Add(a, uint32(D)))
	do = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if do == 0 {
		goto bf
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if dp&4 != 0 {
		goto bg
	}
	ci = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if ci == 0 {
		w = i
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ak = 24
	cj = ci * ak
	ck = cj - ak
	dq = base.I32_div_u_s(ck, ak)
	if dq&1 != 0 {
		goto bh
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if cl != 0 {
		goto bi
	}
	cn = i
bj:
	al = cn
	co = E + 24
bk:
	if uint32(ck) < 24 {
		w = al
		goto g
	}
	v = co
	am = al
bl:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(v+8))))
	if cp != 0 {
		goto bm
	}
	an = am
bn:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(v+32))))
	if cr != 0 {
		goto bo
	}
	ao = an
bp:
	ct = v + 48
	if ct != E+cj {
		v = ct
		am = ao
		goto bl
	}
	w = ao
g:
	cu = w
bq:
	j = cu
	goto c
bd:
	i = -1073741696
	goto be
bf:
	cu = i | 536870912
	goto bq
bg:
	ag = i | 2097152
	bT = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bT == 0 {
		w = ag
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bU = 4
	bV = bT << (uint(bU) % 32)
	bW = bV - 16
	bX = (int32(uint32(bW)>>(uint(bU)%32)) + 1) & 3
	if bX == 0 {
		goto br
	}
	ai = ah
	bY = bX << 4
	bZ = ag
bs:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+8))))
	if b0 != 0 {
		goto bt
	}
	b1 = 0
bu:
	b2 = b1 | bZ
	b3 = 16
	b4 = ai + b3
	b5 = bY - b3
	if b5 != 0 {
		ai = b4
		bY = b5
		bZ = b2
		goto bs
	}
	b6 = b4
	aj = b2
bv:
	if uint32(bW) < 48 {
		w = aj
		goto g
	}
	u = b6
	b7 = aj
bw:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(u+56))))
	if b8 != 0 {
		goto bx
	}
	b9 = 0
by:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(u+40))))
	if ca != 0 {
		goto bz
	}
	cb = 0
bA:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(u+24))))
	if cc != 0 {
		goto bB
	}
	cd = 0
bC:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	if ce != 0 {
		goto bD
	}
	cf = 0
bE:
	cg = b9 | (cb | (cd | (cf | b7)))
	ch = u - -64
	if ch != ah+bV {
		u = ch
		b7 = cg
		goto bw
	}
	w = cg
	goto g
br:
	b6 = ah
	aj = ag
	goto bv
bt:
	b1 = int32(1024) << (uint(b0) % 32)
	goto bu
bx:
	b9 = int32(1024) << (uint(b8) % 32)
	goto by
bz:
	cb = int32(1024) << (uint(ca) % 32)
	goto bA
bB:
	cd = int32(1024) << (uint(cc) % 32)
	goto bC
bD:
	cf = int32(1024) << (uint(ce) % 32)
	goto bE
bh:
	al = i
	co = E
	goto bk
bi:
	dr = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if dr != 0 {
		goto bF
	}
	cm = 4194304
bG:
	cn = int32(int64(int32(1024)<<(uint(cl)%32))|int64(cm)) | i
	goto bj
bF:
	cm = 8388608
	goto bG
bm:
	ds = *(*int32)(unsafe.Add(a, uint32(v+20)))
	if ds != 0 {
		goto bH
	}
	cq = 4194304
bI:
	an = int32(int64(int32(1024)<<(uint(cp)%32))|int64(cq)) | am
	goto bn
bH:
	cq = 8388608
	goto bI
bo:
	dt = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if dt != 0 {
		goto bJ
	}
	cs = 4194304
bK:
	ao = int32(int64(int32(1024)<<(uint(cr)%32))|int64(cs)) | an
	goto bp
bJ:
	cs = 8388608
	goto bK
bb:
	cw = -2147483584
	goto bc
r:
	cB = 1073856640
	goto s
t:
	ap = cB
	goto u
v:
	cD = cC
	goto w
x:
	I = cC
	goto y
z:
	cE = I | 16384
	goto A
B:
	J = cE
	goto C
D:
	cF = J | 2097152
	goto E
}
func Fn10301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, f, L, k, n, w, x, y, b, o, N, O, P, g, Q, z int32
	var A, R, B, S, T, U, C, V, D, W, X, Y, Z, aa, h, ab int32
	var ac, ad, ae, af, E, ag, ah, c, i, ai, F, aj, ak, al, am, q int32
	var an, d, ao, p, ap, aq, r, ar, as, at, au, av, G, aw, s, ax int32
	var e, t, ay, H, az, l, aA, u, aB, aC, v, I, aD, j, aE, J int32
	var aF, aG, aH, aI, aJ, aK int32
	K = m.G0
	f = K - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + L
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if n == 7 {
		goto j
	}
	if n == 10 {
		goto k
	}
	b = k
	o = n
l:
	if o != 8 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if R == z {
		goto n
	}
	B = 0
o:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10285(m, g, A+B, S, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	C = U - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto b
	}
	Fn11591(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return aK + 56
d:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 1
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ai) < 2 {
		goto p
	}
	F = Fn11278(m, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ak&64 != 0 {
		q = F
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = al - 1
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	q = am
f:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10287(m, q, an, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ap == 0 {
		e = d
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aq == 10 {
		goto q
	}
	s = d
r:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	e = s
g:
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+4))
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if H&65280 == 0 {
		l = e
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = az + 1
	l = e
h:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aA == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + aC
	I = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	if I&65280 == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aD + 1
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	J = aE - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J == 0 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aG&-1008 != 0 {
		goto b
	}
	Fn11207(m, j)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
j:
	c = k
	goto c
k:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	x = w + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if y == 7 {
		c = x
		goto c
	}
	b = x
	o = y
	goto l
t:
	if uint32(o) <= 2 {
		goto u
	}
	Fn10286(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
m:
	if o != 6 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10284(m, b, N, O, l1, l0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	return 0
n:
	B = 16
	goto o
u:
	if n != 10 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if W == 0 {
		goto e
	}
	X = Fn10094(m, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z&6 == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = 0
	goto b
e:
	h = Fn11253(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if ac != 2 {
		c = b
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ad + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	E = af - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		c = b
		goto c
	}
	Fn11314(m, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
p:
	q = i
	goto f
q:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ar != 0 {
		goto v
	}
	G = r + 8
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if aw == 0 {
		e = G
		goto g
	}
	s = G
	goto r
v:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	au = Fn10099(m, d, p, 1, int32(uint32(at)>>31), f+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = au
	goto h
s:
	Fn11795(m, j)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, ad, ae, af, ag, b, q, ah, r, F, G, ai, k, H, I, J int32
	var aj, K, c, ak, e, al, s, f, am, d, L, N, an, t, ao, ap int32
	var aq, ar, as, u, at, v, au, O, av, aw, ax, ay, g, P, az, Q int32
	var aA, w, i, x, R, aB, S, y, T, l, n, aC, U, aD, aE, V int32
	var z, W, A, o, X, aF, aG, B, aH, aI, aJ, h, aK, aL, p, aM int32
	var aN, aO, aP, aQ, Y, aR, aS, Z, aT, C, aU, aa, aV, j, aW, D int32
	var E, aX, ab, aY, aZ, a0, a1 int32
	var a2 int64
	ac = m.G0
	m.G0 = ac - 32
	ad = m.G0
	if ad < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + ag
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ah
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if F == 12 {
		goto m
	}
	k = r
	H = F
n:
	I = H & 255
	if I != 8 {
		goto o
	}
	K = k
p:
	c = *(*int32)(unsafe.Add(a, uint32(K)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = ae + af
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak == al {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
c:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+36))
	B = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, X, 2, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if B == 0 {
		goto r
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aQ != 15 {
		Y = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
a:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+9)))
	if aT == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(Z)))
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = aU - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = aa
	if aa != 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aW != 12 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	aX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if ab&65280 == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aY + 1
g:
	Fn11795(m, C)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = m.G0
	m.G0 = a1 + 32
	return a0 + 28
l:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10314(m, k, q, l1, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
m:
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	k = G
	H = ai
	goto n
o:
	if I != 10 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if aj != 8 {
		goto h
	}
	K = J + 8
	goto p
q:
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 16 <= s {
		goto s
	}
	if 0 < s {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(P) {
		goto t
	}
	w = g
u:
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	S = *(*int32)(unsafe.Add(a, uint32(x+(R|aB)<<2)))
	if S == -1 {
		goto v
	}
	y = S + x
	T = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if T == i {
		A = y
		goto i
	}
	l = y
	n = T
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aC != R {
		goto d
	}
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if U != aD {
		goto d
	}
	aE = Fn27942(m, n+16, i+16, U)
	a = m.M
	if aE == 0 {
		A = l
		goto i
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if V == -1 {
		goto x
	}
	z = V + x
	W = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if W != i {
		l = z
		n = W
		goto w
	}
	A = z
i:
	o = A
j:
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	goto a
s:
	f = s + c
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if am == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L&7296 == 0 {
		goto a
	}
	if L&128 == 0 {
		goto y
	}
z:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if at == 8 {
		goto A
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aw&128 != 0 {
		goto B
	}
	Fn10064(m, d, 8405026)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
y:
	N = *(*int32)(unsafe.Add(a, _consts[72]))
	if N == 0 {
		goto D
	}
	t = N
E:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if t == ao {
		goto F
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ap&8 == 0 {
		goto G
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	as = Fn11543(m, ar, t)
	a = m.M
	u = as
k:
	if u != 0 {
		goto a
	}
	goto z
D:
	an = Fn10026(m)
	a = m.M
	t = an
	goto E
F:
	u = 1
	goto k
G:
	u = 0
	goto k
A:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if O&65280 == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = av + 1
	goto a
B:
	Fn10062(m, d)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		goto C
	}
b:
	return 0
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if az&64 == 0 {
		goto H
	}
I:
	Q = Fn11278(m, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	w = Q
	goto u
H:
	*(*int32)(unsafe.Add(a, uint32(g))) = P - 1
	goto I
v:
	o = 0
	goto j
x:
	o = 0
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	goto a
r:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	h = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, X, 2, e, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if b == h {
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, _consts[17]))
	if aP == 0 {
		Y = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
J:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aL != 10 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if aM != 1 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(h))) = a2
	Fn9481(m, p)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, d, R, S, j, u, v, T, g, k, U, b, w, V, W, X int32
	var c, Y, Z, aa, ab, ac, ad, x, ae, af, ag, ah, ai, l, aj, y int32
	var ak, z, al, am, an, A, ao, ap, n, aq, B, ar, C, as, at, au int32
	var av, aw, o, ax, D, ay, E, az, aA, aB, p, aC, F, aD, G, aE int32
	var aF, q, aG, aH, H, aI, h, aJ, aK, I, aL, aM, aN, r, J, i int32
	var aO, K, aP, aQ, L, N, O, s, aR, t, aS, aT, e, P, aU, f int32
	Q = m.G0
	d = Q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + S
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if u != 6 {
		goto k
	}
	g = j
l:
	k = l0 + R
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if U != 8 {
		goto m
	}
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+60))
	c = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, d+12, V, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, _consts[17]))
	if Z == 0 {
		goto o
	}
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	x = ad - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x == 0 {
		goto q
	}
r:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = af
b:
	m.G0 = d + 16
	return f
n:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == b {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC + F
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	G = aD - F
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto d
	}
	Fn11591(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
d:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aF != 2 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q&1 != 0 {
		goto s
	}
	H = q
t:
	if H != 0 {
		goto e
	}
	Fn10109(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aJ&16 == 0 {
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	I = aK - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto f
	}
	Fn11591(m, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[17]))
	if aM == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aN
	goto b
m:
	Fn10761(m, k, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ax == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ay - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aB
	goto b
c:
	A = 0
	Fn11869(m, A, 8757181, A)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aq == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ar - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
h:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = au
	goto b
v:
	Fn10093(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	if ah == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if aj == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ak - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
i:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = an
	goto b
k:
	switch u {
	case 0:
		goto v
	default:
		goto c
	case 10:
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if T != 6 {
		goto c
	}
	g = v + 8
	goto l
a:
	return 0
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn10083(m, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto p
q:
	Fn11591(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto r
s:
	aG = *(*int32)(unsafe.Add(a, _consts[73]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+q)))
	H = aH
	goto t
j:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = i + aO + 3
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aP != 1 {
		goto w
	}
	O = K
x:
	s = O << 4
	aR = *(*int32)(unsafe.Add(a, _consts[74]))
	t = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(aR-t) < uint32(s) {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = t + s
	e = t
	P = r
z:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aU
	f = l1 + 28
	goto b
u:
	r = 2097928
	J = h
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	r = 0
	J = w
	goto j
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(i) {
		goto A
	}
	N = i
B:
	O = aQ + K - N
	goto x
A:
	N = L
	goto B
y:
	aS = Fn10053(m, s)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	e = aS
	P = r | 262144
	goto z
}
func Fn10844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, h, b, I, J, K, L, e, i, N, g, O, P, n, Q, o int32
	var R, p, S, T, U, V, W, X, q, Y, Z, aa, r, ab, ac, s int32
	var f, t, ad, u, ae, v, af, ag, w, j, ah, ai, aj, c, x, ak int32
	var y, z, al, am, A, an, ao, ap, aq, ar, as, d, at, B, au, C int32
	var av, D, aw, E, F, ax, ay, k, az, G, l int32
	var aA int64
	_, _, _, _ = Z, aj, al, ao
	H = m.G0
	h = H - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K != 0 {
		goto h
	}
	e = h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if N&260 != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if g == 0 {
		goto d
	}
	if g&1 != 0 {
		goto j
	}
	n = g
k:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Q == 1 {
		goto l
	}
	o = 25641160
m:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	p = n + R<<2
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if S == 3 {
		goto d
	}
	Fn11602(m, b, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(I)+56))
	m.T0[U].(func(*base.Module, int32, int32))(m, b, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[76]))
	if W == b {
		goto n
	}
o:
	Z = 25491588
	aa = *(*int32)(unsafe.Add(a, _consts[77]))
	r = aa - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = r
	if r == 0 {
		goto p
	}
q:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if ab == 1 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[1])) = l0
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s != 0 {
		goto t
	}
u:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j&134479872 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = b
c:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar != 0 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if as == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	B = at - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C == 26 {
		goto x
	}
	E = d
	F = C
y:
	if F&-1008 != 0 {
		goto b
	}
	Fn11207(m, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	ay = *(*int32)(unsafe.Add(a, _consts[17]))
	if ay != 0 {
		goto z
	}
	l = l1 + 28
e:
	m.G0 = h + 16
	return l
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + L
	goto i
j:
	O = *(*int32)(unsafe.Add(a, _consts[73]))
	P = *(*int32)(unsafe.Add(a, uint32(O+g)))
	n = P
	goto k
l:
	o = 25641164
	goto m
a:
	return 0
n:
	X = *(*int32)(unsafe.Add(a, _consts[17]))
	if X != 0 {
		goto A
	}
	q = e
B:
	Fn11604(m, b, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto o
A:
	q = 0
	goto B
p:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
r:
	Fn10106(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto s
t:
	f = b + 48
	t = s
C:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if ad == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ae - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	w = t - 1
	if w != 0 {
		f = f + 16
		t = w
		goto C
	}
	goto u
v:
	if j&134217728 != 0 {
		goto D
	}
E:
	if j&262144 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = b
	goto c
D:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10114(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto E
F:
	aj = 25636336
	c = *(*int32)(unsafe.Add(a, _consts[79]))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[79])) = x
	aA = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, _consts[75])) = aA
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = ak - c
	if y == 16384 {
		goto G
	}
	A = *(*int32)(unsafe.Add(a, _consts[80]))
	if 31 < uint32(A) {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[81]))
	if y == an {
		ao = 25637460
		ap = *(*int32)(unsafe.Add(a, _consts[82]))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
		*(*int32)(unsafe.Add(a, _consts[80])) = A + 1
		*(*int32)(unsafe.Add(a, _consts[82])) = c
		goto c
	}
g:
	Fn9438(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
G:
	z = *(*int32)(unsafe.Add(a, _consts[83]))
	if 31 < uint32(z) {
		goto g
	}
	al = 25637468
	am = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	*(*int32)(unsafe.Add(a, _consts[83])) = z + 1
	*(*int32)(unsafe.Add(a, _consts[84])) = c
	goto c
w:
	Fn11795(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
x:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if av&2 == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = D
	F = aw
	goto y
z:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if az == 149 {
		l = k
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = k
	G = 25636712
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	l = G
	goto e
}
func Fn10983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, d, W, c, X, Y, v, Z, aa, w, x, ab, ac, ad, e, ae int32
	var y, af, z, A, ag, ah, h, p, B, ai, C, q, D, i, j, aj int32
	var E, ak, al, F, r, G, s, k, b, am, H, I, J, an, ao, ap int32
	var K, L, N, O, P, aq, ar, as, at, t, au, av, aw, ax, u, Q int32
	var ay, az, aA, aB, aC, aD, aE, aF, l, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, R, g, n, aU, aV, o, S, T, U int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, f int32
	V = m.G0
	d = V - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = X + Y
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if c == Z {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x != 6 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if ae&1 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if y == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, _consts[73]))
	z = *(*int32)(unsafe.Add(a, uint32(af+y)))
	if z != 0 {
		goto n
	}
o:
	ag = Fn9563(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = ag
g:
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p+(B|ai)<<2)))
	if C == -1 {
		goto p
	}
	q = C + p
	D = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if D == e {
		s = q
		goto h
	}
	i = q
	j = D
q:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aj != B {
		goto d
	}
	if j == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E != ak {
		goto d
	}
	al = Fn27942(m, j+16, e+16, E)
	a = m.M
	if al == 0 {
		s = i
		goto h
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F == -1 {
		goto r
	}
	r = F + p
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if G != e {
		i = r
		j = G
		goto q
	}
	s = r
h:
	k = s
i:
	if k == 0 {
		goto s
	}
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(am)+12))
	I = 1
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J&I != 0 {
		goto t
	}
	if J&4 != 0 {
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ap = Fn11567(m, ao, H)
	a = m.M
	K = ap
v:
	L = K
w:
	if L == 0 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t&2 != 0 {
		goto y
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = u & 2048
	if Q == 0 {
		l = t
		goto j
	}
	if u&16 != 0 {
		l = t
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if az == 2 {
		goto z
	}
A:
	Fn10077(m, b, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC == 2 {
		goto B
	}
C:
	aE = *(*int32)(unsafe.Add(a, _consts[17]))
	if aE != 0 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = aF
j:
	if l&268435456 == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if aG == 0 {
		goto c
	}
	if l&4096 != 0 {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aH != 2 {
		goto c
	}
	aI = Fn9565(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != -1 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK)+8)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aL
b:
	m.G0 = d + 48
	return f
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	Fn11869(m, 0, 9030561, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a2)+8)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = a3
	goto b
D:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aY)+8)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aZ
	goto b
e:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + aV
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if S&65280 == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if T&15 != 8 {
		goto E
	}
	U = 0
F:
	if U == 0 {
		goto G
	}
	Fn11800(m, o)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
k:
	f = l1 + 28
	goto b
l:
	aa = *(*int32)(unsafe.Add(a, uint32(v+4)))
	g = aa
	goto e
m:
	Fn10063(m, x)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 0
		ad = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = ad
		goto b
	}
a:
	return 0
f:
	h = c + 132
	goto g
n:
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A != 0 {
		h = A
		goto g
	}
	goto o
p:
	k = 0
	goto i
r:
	k = 0
	goto i
t:
	K = I
	goto v
u:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = base.B2i32(an == H)
	goto w
x:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N&4 != 0 {
		goto H
	}
	O = 8905830
I:
	if N&1 != 0 {
		goto J
	}
	P = O
K:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = P
	Fn11869(m, 0, 9030427, d+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = at
	goto b
H:
	O = 8788201
	goto I
J:
	P = 8968932
	goto K
y:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = au
	Fn11869(m, 0, 8401112, d+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ax
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u | 16
	goto A
B:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD & -17
	goto C
c:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aM != 11 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aO = Fn9564(m, b, e, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aQ)+8)) = 0
		aR = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = aR
		goto b
	}
L:
	if Q != 0 {
		g = b
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = aS + aT
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	g = b
	goto e
E:
	U = T & 128
	goto F
G:
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
	goto k
}
func Fn11782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, ap, x, d, T, U, V, y, b, z, c, W, A, X, B, l int32
	var Y, C, n, Z, D, o, aa, p, e, ab, ac, j, E, ad, F, ae int32
	var G, q, af, H, r, ag, I, s, ah, J, f, ai, aj, t, u, ak int32
	var aq, al, am, K, L, v, N, k, ar, O, g, as, P, h, at, Q int32
	var i, au, R, S, an, ao int32
	_, _, _, _ = ar, as, at, au
	w = *(*int32)(unsafe.Add(a, _consts[86]))
	if w != 0 {
		goto e
	}
	x = Fn27977(m, 28)
	a = m.M
	if x == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 8589934593
	d = x
g:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = T & 2147483647
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	V = T & 1048575
	y = int32(uint32(U) >> 20)
	if y != 0 {
		goto h
	}
	b = V
i:
	z = d + 20
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto j
	}
	if b&7 != 0 {
		goto k
	}
	ae = b & 65528
	if ae != 0 {
		goto l
	}
	G = 16
m:
	if ae != 0 {
		goto n
	}
	q = int32(uint32(b) >> 16)
o:
	af = q & 255
	if af != 0 {
		goto p
	}
	H = G | 8
q:
	if af != 0 {
		goto r
	}
	r = int32(uint32(q) >> 8)
s:
	ag = r & 15
	if ag != 0 {
		goto t
	}
	I = H | 4
u:
	if ag != 0 {
		goto v
	}
	s = int32(uint32(r) >> 4)
w:
	ah = s & 3
	if ah != 0 {
		goto x
	}
	J = I | 2
y:
	if ah != 0 {
		goto z
	}
	f = int32(uint32(s) >> 2)
A:
	if f&1 != 0 {
		goto B
	}
	if f != 0 {
		goto C
	}
	ai = 32
D:
	if f != 0 {
		goto E
	}
	aj = b
F:
	t = ai
	u = aj
a:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	v = t + 32
	N = ak
G:
	if y != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v - 1074
	k = *(*int32)(unsafe.Add(a, uint32(z+N<<2-4)))
	ar = base.B2i32(uint32(k) < 65536)
	if uint32(k) < 65536 {
		goto I
	}
	O = 0
J:
	if uint32(k) < 65536 {
		goto K
	}
	g = k
L:
	as = base.B2i32(uint32(g) < 16777216)
	if uint32(g) < 16777216 {
		goto M
	}
	P = O
N:
	if uint32(g) < 16777216 {
		goto O
	}
	h = g
P:
	at = base.B2i32(uint32(h) < 268435456)
	if uint32(h) < 268435456 {
		goto Q
	}
	Q = P
R:
	if uint32(h) < 268435456 {
		goto S
	}
	i = h
T:
	au = base.B2i32(uint32(i) < 1073741824)
	if uint32(i) < 1073741824 {
		goto U
	}
	R = Q
V:
	if uint32(i) < 1073741824 {
		goto W
	}
	S = i
X:
	if uint32(S) < 1073741824 {
		goto Y
	}
	an = R + 1
Z:
	if S < 0 {
		goto aa
	}
	ao = an
ab:
	*(*int32)(unsafe.Add(a, uint32(l2))) = N<<5 - ao
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K
	if K != 0 {
		goto ac
	}
	L = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	v = am
	N = L
	goto G
c:
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	am = 0
	K = b
	goto b
f:
	Fn11865(m, 1, 8397407, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, _consts[86])) = ap
	d = w
	goto g
h:
	b = V | 1048576
	goto i
j:
	if c&7 != 0 {
		goto af
	}
	X = c & 65528
	if X != 0 {
		goto ag
	}
	B = 16
ah:
	if X != 0 {
		goto ai
	}
	l = int32(uint32(c) >> 16)
aj:
	Y = l & 255
	if Y != 0 {
		goto ak
	}
	C = B | 8
al:
	if Y != 0 {
		goto am
	}
	n = int32(uint32(l) >> 8)
an:
	Z = n & 15
	if Z != 0 {
		goto ao
	}
	D = C | 4
ap:
	if Z != 0 {
		goto aq
	}
	o = int32(uint32(n) >> 4)
ar:
	aa = o & 3
	if aa != 0 {
		goto as
	}
	p = D | 2
at:
	if aa != 0 {
		goto au
	}
	e = int32(uint32(o) >> 2)
av:
	if e&1 == 0 {
		goto aw
	}
	if p == 0 {
		al = e
		goto c
	}
	j = p
	E = e
d:
	*(*int32)(unsafe.Add(a, uint32(z))) = int32(int64(b<<(uint(32-j)%32)) | int64(E))
	am = j
	K = int32(uint32(b) >> (uint(j) % 32))
	goto b
af:
	if c&1 != 0 {
		goto ax
	}
	W = 2
	if c&W != 0 {
		goto ay
	}
	A = W
az:
	j = A
	E = int32(uint32(c) >> (uint(A) % 32))
	goto d
ax:
	al = c
	goto c
ay:
	A = 1
	goto az
ag:
	B = 0
	goto ah
ai:
	l = c
	goto aj
ak:
	C = B
	goto al
am:
	n = l
	goto an
ao:
	D = C
	goto ap
aq:
	o = n
	goto ar
as:
	p = D
	goto at
au:
	e = o
	goto av
aw:
	if e != 0 {
		goto aA
	}
	ab = 32
aB:
	if e != 0 {
		goto aC
	}
	ac = c
aD:
	j = ab
	E = ac
	goto d
aA:
	ab = p + 1
	goto aB
aC:
	ac = int32(uint32(e) >> 1)
	goto aD
k:
	if b&1 != 0 {
		t = 0
		u = b
		goto a
	}
	ad = 2
	if b&ad != 0 {
		goto aE
	}
	F = ad
aF:
	t = F
	u = int32(uint32(b) >> (uint(F) % 32))
	goto a
aE:
	F = 1
	goto aF
l:
	G = 0
	goto m
n:
	q = b
	goto o
p:
	H = G
	goto q
r:
	r = q
	goto s
t:
	I = H
	goto u
v:
	s = r
	goto w
x:
	J = I
	goto y
z:
	f = s
	goto A
B:
	t = J
	u = f
	goto a
C:
	ai = J + 1
	goto D
E:
	aj = int32(uint32(f) >> 1)
	goto F
ae:
	return 0
ac:
	L = 2
	goto ad
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + y - 1075
	*(*int32)(unsafe.Add(a, uint32(l2))) = 53 - v
	return d
I:
	O = 16
	goto J
K:
	g = k << 16
	goto L
M:
	P = O | 8
	goto N
O:
	h = g << 8
	goto P
Q:
	Q = P | 4
	goto R
S:
	i = h << 4
	goto T
U:
	R = Q | 2
	goto V
W:
	S = i << 2
	goto X
Y:
	an = 32
	goto Z
aa:
	ao = R
	goto ab
}
func Fn12692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, bf, ak, g, al, y, z, am, bg, an, h, A, ao, B, C, ap int32
	var bh, aq, i, c, D, ar, j, as, bi, at, au, av, bj, bk, aw, E int32
	var bl, bm, F, ax, G, H, ay, bn, az, k, bo, bp, bq, l, d, br int32
	var I, aA, J, aB, aC, aD, bs, bt, aE, n, aF, K, L, aG, bu, aH int32
	var o, N, aI, O, P, aJ, bv, aK, p, Q, aL, R, S, aM, bw, aN int32
	var q, r, aO, s, bx, aP, by, aQ, t, u, aR, T, U, bz, bA, aS int32
	var bB, aT, aU, aV, aW, V, aX, W, X, bC, bD, aY, bE, aZ, a0, a1 int32
	var a2, v, Y, bF, bG, w, b, bH, a3, a4, bI, bJ, Z, aa, ab, ac int32
	var ad, a5, bK, a6, e, a7, bL, a8, ae, af, ag, ah, ai, a9, bM, ba int32
	var f, bb, x, bc, bN, bd, bO, bP, bQ, be, bR, bS, bT, bU int32
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if bf != 0 {
		goto a
	}
	if 2 <= uint32(l3) {
		goto u
	}
v:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if g == 0 {
		goto p
	}
	al = 8708661
	if g == al {
		goto w
	}
	if g == 0 {
		goto x
	}
	y = g
	z = al
y:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if am != bg {
		goto z
	}
	an = 1
	if am != 0 {
		y = y + an
		z = z + an
		goto y
	}
	h = 1
h:
	if h != 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ao = 8948223
	if A == ao {
		goto A
	}
	if A == 0 {
		goto B
	}
	B = A
	C = ao
C:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ap != bh {
		goto D
	}
	aq = 1
	if ap != 0 {
		B = B + aq
		C = C + aq
		goto C
	}
	i = 1
i:
	if i == 0 {
		l = l1
		d = l2
		goto E
	}
p:
	if l2 <= 0 {
		goto a
	}
	c = 0
F:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	if D != 32 {
		goto G
	}
H:
	ar = c + 1
	if l2 != ar {
		c = ar
		goto F
	}
	j = l2
I:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if bi == 0 {
		goto J
	}
	au = *(*int32)(unsafe.Add(a, uint32(as)+68))
	if au == 0 {
		goto q
	}
	av = au
K:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[av].(func(*base.Module, int32, int32, int32))(m, bj, l1, j)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
q:
	aw = l1 + j
	E = l2 - j
L:
	if E <= 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if bl&67117056 != 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, _consts[87]))
	if bm == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ax = 8948223
	if F == ax {
		goto M
	}
	if F == 0 {
		goto N
	}
	G = F
	H = ax
O:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ay != bn {
		goto P
	}
	az = 1
	if ay != 0 {
		G = G + az
		H = H + az
		goto O
	}
	k = 1
j:
	if k != 0 {
		goto Q
	}
R:
	Fn12678(m, l0, 8631466)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
r:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < bq {
		goto a
	}
	l = aw
	d = E
E:
	if l3 != 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if br != 0 {
		goto k
	}
	if 0 < d {
		goto S
	}
T:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if aE == 0 {
		goto b
	}
	if aE != 60 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if n == 0 {
		goto b
	}
	aF = 8708661
	if n == aF {
		goto U
	}
	if n == 0 {
		goto V
	}
	K = n
	L = aF
W:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aG != bu {
		goto X
	}
	aH = 1
	if aG != 0 {
		K = K + aH
		L = L + aH
		goto W
	}
	o = 1
l:
	if o != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aI = 8948223
	if N == aI {
		goto Y
	}
	if N == 0 {
		goto Z
	}
	O = N
	P = aI
aa:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aJ != bv {
		goto ab
	}
	aK = 1
	if aJ != 0 {
		O = O + aK
		P = P + aK
		goto aa
	}
	p = 1
m:
	if p != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aL = 8411934
	if Q == aL {
		goto ac
	}
	if Q == 0 {
		goto ad
	}
	R = Q
	S = aL
ae:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aM != bw {
		goto af
	}
	aN = 1
	if aM != 0 {
		R = R + aN
		S = S + aN
		goto ae
	}
	q = 1
n:
	if q == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto e
	}
	if r == 0 {
		goto ag
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aO != 0 {
		goto ah
	}
ai:
	by = *(*int32)(unsafe.Add(a, uint32(r)+44))
	aQ = by
aj:
	t = aQ
ak:
	if t == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if u == 0 {
		goto e
	}
	aR = 9074370
	if u != aR {
		goto al
	}
am:
	aV = 0
an:
	aW = aV
ao:
	if aW == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(t)+52))
	aX = 9074347
	if V != aX {
		goto ap
	}
aq:
	a1 = 0
ar:
	a2 = a1
as:
	if a2 == 0 {
		goto b
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if v == 0 {
		goto d
	}
	Y = 0
	if v == Y {
		w = Y
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bF == 18 {
		w = Y
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = bG
s:
	if w != 0 {
		goto at
	}
au:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bI = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if bI != 1 {
		goto av
	}
aw:
	Z = -212
ax:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[88])))
	if aa == ab {
		goto ay
	}
	if aa == 0 {
		goto az
	}
	if ab == 0 {
		goto aA
	}
	ac = aa
	ad = ab
aB:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a5 != bK {
		goto aC
	}
	a6 = 1
	if a5 != 0 {
		ac = ac + a6
		ad = ad + a6
		goto aB
	}
	e = 1
f:
	if e != 0 {
		goto d
	}
	a7 = Z + 4
	if a7 != 0 {
		Z = a7
		goto ax
	}
	x = 1
o:
	bc = x
aD:
	if bc <= 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if bd == 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[bd].(func(*base.Module, int32, int32, int32))(m, bO, l, d)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto c
	}
	return
a:
	return
aE:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[ak].(func(*base.Module, int32, int32, int32))(m, bT, l1, l2)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	goto a
u:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+100))
	if ak != 0 {
		goto aE
	}
	goto v
w:
	h = 1
	goto h
x:
	h = 0
	goto h
z:
	h = 0
	goto h
A:
	i = 1
	goto i
B:
	i = 0
	goto i
D:
	i = 0
	goto i
t:
	if c == 0 {
		aw = l1
		E = l2
		goto L
	}
	j = c
	goto I
G:
	if D == 11 {
		goto t
	}
	if uint32((D-14)&255) < 251 {
		goto t
	}
	goto H
J:
	at = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if at != 0 {
		av = at
		goto K
	}
	goto q
c:
	return
M:
	k = 1
	goto j
N:
	k = 0
	goto j
P:
	k = 0
	goto j
Q:
	Fn12677(m, l0, 8631466)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
	goto R
k:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(bQ)+68))
	if be == 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[be].(func(*base.Module, int32, int32, int32))(m, bR, l, d)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto c
	}
	return
d:
	bc = 0
	goto aD
S:
	I = l
	aA = d
aF:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J != 32 {
		goto aG
	}
aH:
	aC = 1
	aD = aA - aC
	if aD != 0 {
		I = I + aC
		aA = aD
		goto aF
	}
	goto T
aG:
	aB = -1
	if J == 11 {
		x = aB
		goto o
	}
	if uint32((J-14)&255) < 251 {
		x = aB
		goto o
	}
	goto aH
b:
	x = 1
	goto o
U:
	o = 1
	goto l
V:
	o = 0
	goto l
X:
	o = 0
	goto l
Y:
	p = 1
	goto m
Z:
	p = 0
	goto m
ab:
	p = 0
	goto m
ac:
	q = 1
	goto n
ad:
	q = 0
	goto n
af:
	q = 0
	goto n
ag:
	t = 0
	goto ak
ah:
	s = aO
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bx == 14 {
		aQ = s
		goto aj
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aP != 0 {
		s = aP
		goto aI
	}
	goto ai
al:
	if u == 0 {
		goto aJ
	}
	T = u
	U = aR
aK:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[89]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[89]))))
	aT = bA - bB
	if aT != 0 {
		aV = aT
		goto an
	}
	aU = 1
	if aS != 0 {
		T = T + aU
		U = U + aU
		goto aK
	}
	goto am
aJ:
	aW = -1
	goto ao
ap:
	if V == 0 {
		goto aL
	}
	W = V
	X = aX
aM:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[89]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[89]))))
	aZ = bD - bE
	if aZ != 0 {
		a1 = aZ
		goto ar
	}
	a0 = 1
	if aY != 0 {
		W = W + a0
		X = X + a0
		goto aM
	}
	goto aq
aL:
	a2 = -1
	goto as
aN:
	if b == 0 {
		goto aO
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = base.B2i32(bL == 3)
aP:
	if a8 != 0 {
		goto d
	}
	ae = -212
aQ:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[88])))
	if af == ag {
		goto aR
	}
	if af == 0 {
		goto aS
	}
	if ag == 0 {
		goto aT
	}
	ah = af
	ai = ag
aU:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if a9 != bM {
		goto aV
	}
	ba = 1
	if a9 != 0 {
		ah = ah + ba
		ai = ai + ba
		goto aU
	}
	f = 1
g:
	if f != 0 {
		goto d
	}
	bb = ae + 4
	if bb != 0 {
		ae = bb
		goto aQ
	}
	goto b
at:
	b = w
aW:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bH != 8 {
		goto aN
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a3 != 0 {
		b = a3
		goto aW
	}
	goto au
av:
	bJ = *(*int32)(unsafe.Add(a, uint32(a4)+40))
	if bJ != 0 {
		goto d
	}
	goto aw
ay:
	e = 1
	goto f
az:
	e = 0
	goto f
aA:
	e = 0
	goto f
aC:
	e = 0
	goto f
aO:
	a8 = 0
	goto aP
aR:
	f = 1
	goto g
aS:
	f = 0
	goto g
aT:
	f = 0
	goto g
aV:
	f = 0
	goto g
}
func Fn13074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, A, d, f, ad, B, g, h, ae, C, D, q, E, r, F int32
	var G, i, s, af, ag, ah, t, ai, H, aj, ak, al, am, an, ao, e int32
	var ap, k, aq, I, ar, as, at, au, u, av, aw, v, ax, J, ay, l int32
	var az, aA, aB, aC, aD, aE, K, aF, aG, aH, w, L, N, aI, aJ, x int32
	var O, aK, P, aL, aM, Q, n, R, S, aN, aO, aP, aQ, T, aR, aS int32
	var aT, aU, U, aV, aW, y, V, z, W, aX, aY, X, aZ, Y, a0, j int32
	var a1, Z, a2, a3, a4, a5, a6, aa, a7, a8, o, p, a9, ba, bb, bc int32
	var c, bd, be, bf, ab int32
	ac = m.G0
	b = ac - 16
	m.G0 = b
	if l2 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = l1
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d == A {
		goto p
	}
	f = d
q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	B = ad - 9
	if 23 < uint32(B) {
		goto d
	}
	if int32(1)<<(uint(B)%32)&8388627 == 0 {
		goto d
	}
	f = f + 1
	goto q
e:
	m.G0 = b + 16
	return ab
o:
	ab = -1
	goto e
b:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bf = *(*int32)(unsafe.Add(a, uint32(bd+be<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bf
	ab = c
	goto e
f:
	p = 0
	Fn12929(m, l0, 1851, p, J, 8650118, o, p, p, p)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if o != 0 {
		goto r
	}
g:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = bc
	goto b
h:
	a7 = Fn12636(m, aa, 9245950)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	o = a7
	goto f
i:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	Fn12939(m, b+12, l0, W)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = Fn12636(m, aY, 8660573)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	Y = Fn12636(m, X, 9343065)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	j = 0
	Fn12930(m, l0, 2, 1852, j, j, Y, V, j, j, j)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z != 0 {
		goto s
	}
t:
	if z != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = a6
	goto b
j:
	V = y
	z = y
	goto i
k:
	aV = Fn12636(m, U, 9245950)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	y = aV
	goto j
l:
	if s != -1 {
		goto w
	}
	Fn12927(m, l0, 8660794, 9266350)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = -1
	goto b
p:
	s = -1
	goto l
d:
	g = 1
	h = Fn12257(m, f, -1, g)
	a = m.M
	if h == 0 {
		i = g
		goto c
	}
	if f == h {
		i = g
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ae == 58 {
		goto x
	}
	E = h
y:
	r = E
z:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	G = F - 9
	if 23 < uint32(G) {
		goto m
	}
	if int32(1)<<(uint(G)%32)&8388627 == 0 {
		goto m
	}
	r = r + 1
	goto z
c:
	s = i
	goto l
x:
	C = 1
	D = h + C
	q = Fn12257(m, D, -1, C)
	a = m.M
	if q == 0 {
		i = g
		goto c
	}
	if D == q {
		i = g
		goto c
	}
	E = q
	goto y
m:
	i = base.B2i32(F&255 != 0)
	goto c
w:
	if 0 < s {
		goto A
	}
	t = Fn12398(m, d, b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if t == 0 {
		goto B
	}
	al = Fn12158(m, H, t, -1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[an].(func(*base.Module, int32))(m, t)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = al
C:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = Fn12932(m, l0, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[ar].(func(*base.Module, int32))(m, I)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if k != 0 {
		goto n
	}
	at = Fn13090(m, 21)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	u = 0
	Fn12929(m, l0, 1824, 0, at, 8815770, d, u, u, u)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = 2
	goto b
A:
	af = Fn13090(m, 21)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn12935(m, l0, 1824, 0, d, af)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		c = 1
		goto b
	}
a:
	return 0
B:
	aj = Fn12158(m, H, d, -1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = aj
	goto C
n:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = Fn12974(m, aw, e, k)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	if v == 0 {
		goto D
	}
	w = 0
	if l3 == w {
		c = w
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	if L&2048 == 0 {
		goto E
	}
F:
	x = 2
G:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if L&4096 == 0 {
		goto H
	}
I:
	P = x | 1
J:
	aL = Fn13063(m, l0, v, O, P)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		c = w
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	if R == 0 {
		goto K
	}
	aN = Fn12622(m, 8389264)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn12636(m, aN, R)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	T = Fn12636(m, aP, 8389010)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if n == 0 {
		U = T
		goto k
	}
	aS = Fn12636(m, T, n)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	y = aS
	goto j
D:
	J = Fn13090(m, 21)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if k == 0 {
		goto L
	}
	aB = Fn12622(m, 8389264)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn12636(m, aB, k)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	K = Fn12636(m, aD, 8389010)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if e == 0 {
		aa = K
		goto h
	}
	aG = Fn12636(m, K, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	o = aG
	goto f
L:
	if e == 0 {
		goto M
	}
	l = 0
	Fn12929(m, l0, 1851, l, J, 8650118, e, l, l, l)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = aA
	goto b
M:
	aa = 0
	goto h
E:
	N = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+50)))
	if aJ&4 == N {
		x = N
		goto G
	}
	goto F
H:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(O)+50)))
	if aK&8 == 0 {
		P = x
		goto J
	}
	goto I
K:
	S = 0
	if n != 0 {
		V = n
		z = S
		goto i
	}
	U = S
	goto k
s:
	a2 = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[a2].(func(*base.Module, int32))(m, Z)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto t
u:
	a4 = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[a4].(func(*base.Module, int32))(m, z)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto v
r:
	ba = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[ba].(func(*base.Module, int32))(m, o)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn13922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, N, b, O, P, Q, R, S, T, U, V, W, s, X, E, Y int32
	var Z, aa, ab, ac, ad, F, ae, af, ag, ah, t, ai, aj, u, ak, n int32
	var al, am, an, G, H, g, v, w, x, ao, y, h, f, i, z, o int32
	var ap, aq, ar, e, as, I, A, at, J, au, av, p, q, K, L, aw int32
	var B, j, k, l, r, ax, ay, C, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, D, aP, aQ, aR, aS, aT, c int32
	var aU int64
	d = 0
	N = m.G0
	b = N - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if l2 == 2048 {
		goto j
	}
	n = 2
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if al != 1 {
		c = n
		goto b
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2408)))
	if am != 65037 {
		c = n
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if an == 0 {
		c = n
		goto b
	}
	G = b + 12
	H = b + 8
	g = 0
	if l0 == g {
		r = d
		goto d
	}
	if G == 0 {
		r = d
		goto d
	}
	if H == 0 {
		r = d
		goto d
	}
	v = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if w == 0 {
		j = g
		k = v
		l = d
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		j = g
		k = v
		l = d
		goto c
	}
	if x == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ao
l:
	if y == 0 {
		j = g
		k = v
		l = d
		goto c
	}
	h = g
	f = d
	i = 0
m:
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	o = 0
	if z == o {
		e = o
		goto e
	}
	if i < 0 {
		e = o
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if ap <= i {
		e = o
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+i<<2)))
	e = ar
e:
	if e == 0 {
		p = h
		q = f
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if as != 1 {
		p = h
		q = f
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if uint32(f^-1) < uint32(I) {
		goto h
	}
	A = Fn15840(m, h, f+I, 8981437, 259)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if A == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if J != 0 {
		goto n
	}
o:
	av = *(*int32)(unsafe.Add(a, uint32(e)+48))
	p = A
	q = av + f
g:
	K = 1
	L = i + K
	if y != L {
		h = p
		f = q
		i = L
		goto m
	}
	j = p
	k = K
	l = q
c:
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	r = k
d:
	if r != 1 {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aA == 0 {
		goto q
	}
	aD = Fn15882(m, l1, 65037, 2)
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
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = Fn15885(m, l1, aH, aI, 2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto f
	}
	aL = Fn15872(m, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto r
	}
f:
	Fn14959(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2607, 8744360)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	D = 0
	Fn13931(m, l0, 80, 786691, D, D)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, aQ, 8977694, 2608)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	c = D
b:
	m.G0 = b + 16
	return c
j:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+2424))
	if O != 1 {
		goto s
	}
t:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2408)))
	if Q != 65037 {
		c = 2
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	R = Fn15882(m, l1, 65037, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto u
	}
v:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2532, 8744360)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = 0
	Fn13931(m, l0, 80, 786691, s, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = s
	goto b
w:
	E = 2
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2408)))
	if Y != 65037 {
		c = E
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	if Z != 1 {
		c = E
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = Fn16293(m, ab, b, 8, 256)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac <= 0 {
		goto x
	}
	F = 2556
	aU = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+2408)))
	ae = Fn15882(m, l1, aU, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		t = F
		goto i
	}
	ag = Fn15885(m, l1, b, 8, 2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		c = 1
		goto b
	}
	t = F
i:
	Fn14959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn14960(m, 8977694, t, 8744360)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	u = 0
	Fn13931(m, l0, 80, 786691, u, u)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = u
	goto b
s:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+2416))
	if P != 1 {
		goto w
	}
	goto t
a:
	return 0
u:
	T = Fn15885(m, l1, b, 8, 2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		c = 1
		goto b
	}
	goto v
x:
	t = 2551
	goto i
k:
	y = -1
	goto l
y:
	Fn15841(m, h, 8981437, 271)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	B = 0
	j = B
	k = B
	l = B
	goto c
h:
	goto y
n:
	au = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, f+A, au, J)
	goto o
p:
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2589, 8744360)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	C = 0
	Fn13931(m, l0, 80, 786691, C, C)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = C
	goto b
q:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, aB, 8977694, 2600)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = n
	goto b
r:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, aS, 8977694, 2611)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = 1
	goto b
}
func Fn14243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, b, k, v, w, x, l, y, f, n, g, z, A, B, C, h int32
	var D, E, F, o, G, H, I, e, J, i, p, q, K, L, r, s int32
	var t, j, N, c, O, d int32
	var P, Q int64
	u = m.G0
	b = u - 16
	m.G0 = b
	if l3 != 0 {
		goto d
	}
e:
	if l0 == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto g
	}
h:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8987039, 358, 8642381)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 32, 121, l, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = b + 16
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto e
f:
	d = 0
	goto b
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto j
	}
	if f == 0 {
		goto k
	}
l:
	g = 0
	z = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 3, l1, l2, g, g, 1, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
m:
	if h <= 0 {
		d = h
		goto b
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	e = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, b+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 < e {
		goto p
	}
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == 0 {
		goto r
	}
	if i == 0 {
		goto s
	}
t:
	q = 0
	K = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 131, l1, l2, q, q, e, b+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
c:
	if l3 == 0 {
		d = c
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	d = c
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if v != 0 {
		goto i
	}
	goto h
a:
	return 0
k:
	if l2 < 0 {
		goto u
	}
	B = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 3, l1, l2, 0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
	goto m
j:
	if f != 0 {
		goto l
	}
	goto n
u:
	d = -1
	goto b
o:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8987039, 366, 8642381)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 32, 120, o, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = -1
	goto b
p:
	P = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = P + Q
	goto q
s:
	r = -1
	if l2 < 0 {
		c = r
		goto c
	}
	if 0 < e {
		goto v
	}
	t = e
w:
	j = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 131, l1, l2, 0, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if j <= 0 {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = 1
	goto c
r:
	if i != 0 {
		goto t
	}
	c = e
	goto c
v:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s < 0 {
		c = r
		goto c
	}
	t = s
	goto w
}
func Fn15053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, ac, b, c, f, D, ad, p, g, E, ae, e, h, q, r, k int32
	var F, l, G, af, s, H, ag, t, I, J, ah, u, K, ai, v, w int32
	var L, aj, N, ak, al, O, x, d, i, P, Q, R, am, y, S, an int32
	var z, T, U, ao, n, V, ap, o, W, X, Y, Z, aa, A, ab, B int32
	var aq, ar, as, j int32
	C = 0
	if l0 != 0 {
		goto f
	}
g:
	b = 23375472
h:
	if l3 <= 0 {
		goto i
	}
	c = l3
	f = l2
j:
	D = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if D < 0 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	if ad != 224 {
		goto c
	}
	p = 1
	if p < c {
		c = c - p
		f = f + p
		goto j
	}
	return 0
f:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ac&2 != 0 {
		b = 23375344
		goto h
	}
	goto g
a:
	return j
b:
	q = -1
	if e&3 != 0 {
		j = q
		goto a
	}
	if e == 0 {
		goto k
	}
	if 5 <= e {
		goto l
	}
	d = l1
	i = h
	P = 3
m:
	Q = 255
	R = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if 0 <= R {
		goto n
	}
	y = Q
o:
	S = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if 0 <= S {
		goto p
	}
	z = Q
q:
	T = 255
	U = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	if 0 <= U {
		goto r
	}
	n = T
s:
	V = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	if 0 <= V {
		goto t
	}
	o = T
u:
	if base.I32_extend8_s(y|z|n|o) < 0 {
		j = q
		goto a
	}
	W = 255
	X = z&W<<12 | y&W<<18
	Y = n << 6 & 16320
	if l4 == -1 {
		goto v
	}
	A = l4
w:
	ab = X | Y
	B = int32(uint32(X) >> 16)
	switch A - 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(B)
	ar = o | Y
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ar)
	as = int32(uint32(ab) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(as)
d:
	j = P - A
	goto a
i:
	e = l3
	h = l2
	goto b
c:
	if uint32(c) < 4 {
		goto z
	}
	g = 0
A:
	E = int32(*(*int8)(unsafe.Add(a, uint32(l2+l3-1+g))))
	if E < 0 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E+b))))
	if ae&236 != 224 {
		goto e
	}
	if 4 < c+g {
		g = g - 1
		goto A
	}
	j = -1
	goto a
z:
	e = c
	h = f
	goto b
B:
	e = c + g
	h = f
	goto b
e:
	goto B
k:
	return 0
l:
	r = C
	k = C
C:
	F = 255
	l = h + r
	G = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 0 <= G {
		goto D
	}
	s = F
E:
	H = int32(*(*int8)(unsafe.Add(a, uint32(l+1))))
	if 0 <= H {
		goto F
	}
	t = F
G:
	I = 255
	J = int32(*(*int8)(unsafe.Add(a, uint32(l+2))))
	if 0 <= J {
		goto H
	}
	u = I
I:
	K = int32(*(*int8)(unsafe.Add(a, uint32(l+3))))
	if 0 <= K {
		goto J
	}
	v = I
K:
	if base.I32_extend8_s(s|t|u|v) < 0 {
		j = q
		goto a
	}
	w = l1 + k
	L = u << 6
	aj = v | L
	*(*uint8)(unsafe.Add(a, uint32(w+2))) = uint8(aj)
	N = t << 12
	ak = int32(uint32(N|L&16128) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(w+1))) = uint8(ak)
	al = int32(uint32(N&983040|s<<18) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(al)
	O = k + 3
	x = r + 4
	if x < e-4 {
		r = x
		k = O
		goto C
	}
	d = l1 + O
	i = h + x
	P = k + 6
	goto m
D:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G+b))))
	s = af
	goto E
F:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(H+b))))
	t = ag
	goto G
H:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b+J))))
	u = ah
	goto I
J:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(K+b))))
	v = ai
	goto K
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(R+b))))
	y = am
	goto o
p:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(S+b))))
	z = an
	goto q
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+U))))
	n = ao
	goto s
t:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(V+b))))
	o = ap
	goto u
v:
	Z = 255
	aa = 61
	A = base.B2i32(o&Z == aa) + base.B2i32(n&Z == aa)
	goto w
x:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(B)
	aq = int32(uint32(ab) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aq)
	goto d
y:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(B)
	goto d
}
func Fn15440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, r, b, s, t, u, v, w, x, l, y, n, z, A, j, h int32
	var f, g, c, i, d, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var e, ad, ae, o, af, p, q, ag, ah, ai, aj, ak int32
	k = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn15839(m, 72, 8980224, 287)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if b != 0 {
		goto g
	}
h:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn14960(m, 8980224, 312, 8695588)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	l = 0
	Fn14961(m, 6, 524294, l, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	n = Fn15767(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if n != 0 {
		goto j
	}
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p - q
	if p <= q {
		goto l
	}
e:
	return 0
b:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	t = Fn15978(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto i
	}
	Fn15841(m, b, 8980224, 295)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto h
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	j = 0
	h = j
	f = j
	g = j
	c = r
	i = k
	d = k
c:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	switch B {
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
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	case 12:
		goto y
	case 13:
		goto z
	default:
		e = d
	}
a:
	c = c + 8
	d = e
	goto c
m:
	if h != 2 {
		goto d
	}
	if 3 < uint32(f) {
		goto d
	}
	if f == 1 {
		goto d
	}
	if 3 < uint32(g) {
		goto d
	}
	if g == 1 {
		goto d
	}
	if f != g {
		goto d
	}
	if i&-3 != 0 {
		goto d
	}
	if d&-3 != 0 {
		goto d
	}
	return b
f:
	e = d + 1
	goto a
x:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab != 0 {
		e = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto f
w:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Z != 0 {
		e = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	goto f
v:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X != 0 {
		e = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	c = c + 8
	i = i + 1
	goto c
u:
	V = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if V != 0 {
		e = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	c = c + 8
	i = i + 1
	goto c
t:
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if T != 0 {
		e = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	c = c + 8
	goto c
s:
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if R != 0 {
		e = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	h = h + 1
	c = c + 8
	goto c
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if P != 0 {
		e = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	g = g + 1
	c = c + 8
	goto c
z:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N != 0 {
		e = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	g = g + 1
	c = c + 8
	goto c
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if K != 0 {
		e = d
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	g = g + 1
	c = c + 8
	goto c
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if I != 0 {
		e = d
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	f = f + 1
	c = c + 8
	goto c
y:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G != 0 {
		e = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	f = f + 1
	c = c + 8
	goto c
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E != 0 {
		e = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	f = f + 1
	c = c + 8
	goto c
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if C != 0 {
		e = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	h = h + 1
	c = c + 8
	goto c
d:
	Fn14959(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	Fn14960(m, 8980224, 423, 8695588)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	o = 0
	Fn14961(m, 6, 193, o, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto k
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, ag, 8980224, 443)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15975(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	Fn15841(m, b, 8980224, 446)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn15635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, K, e, l, L, r, i, N, O, P, s, Q, t, j, u, v int32
	var R, S, T, U, V, W, X, Y, w, Z, aa, x, ab, ac, y, g int32
	var b, ad, c, z, n, ae, af, ag, ah, ai, aj, ak, al, A, am, an int32
	var ao, ap, aq, ar, as, at, au, h, av, aw, ax, ay, B, az, aA, aB int32
	var C, o, aC, aD, D, aE, aF, aG, E, aH, aI, d, F, aJ, aK, G int32
	var aL, H, I, J, aM, aN, aO, aP, aQ, p, q, aR, aS, f int32
	_, _ = aj, at
	k = 0
	K = m.G0
	e = K - 16
	m.G0 = e
	l = -1
	if l1 == k {
		f = l
		goto b
	}
	if l0 == 0 {
		o = k
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if L&6 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r != 0 {
		t = r
		j = k
		goto d
	}
	i = Fn15594(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if i != 0 {
		t = i
		j = i
		goto d
	}
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8979688, 123, 8789396)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 6, 524294, s, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = l
b:
	m.G0 = e + 16
	return f
e:
	if p == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	Fn15598(m, p)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	f = q
	goto b
f:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	p = j
	q = 0
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto f
m:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F == 0 {
		goto n
	}
	H = F
o:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if I != 0 {
		goto p
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(H)+88))
	if J != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	f = 1
	goto b
j:
	Fn14959(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn14960(m, 8979688, 195, 8789396)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 6, 151, E, E)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15598(m, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f = l
	goto b
c:
	Fn14959(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn14960(m, 8979688, 191, 8789396)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 6, 150, D, D)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	p = o
	q = -2
	goto e
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u == 0 {
		o = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 8
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if v != 0 {
		goto t
	}
	y = u
	g = t
u:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = m.G0
	c = ad - 32
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z != 0 {
		goto v
	}
	n = 9355702
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto x
	}
	aj = Fn14963(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+80))
	A = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, y, 10053, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if A != 0 {
		goto h
	}
	an = Fn14965(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn14960(m, 8982324, 468, 8687411)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	Fn14961(m, 6, 233, 8561169, c+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
h:
	at = Fn14966(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = A
y:
	m.G0 = c + 32
	if h != 0 {
		goto z
	}
A:
	Fn15467(m, b, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	C = 0
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	if C != 0 {
		goto m
	}
	goto f
a:
	return 0
t:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = Fn15592(m, v, S, e+4, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if W == 0 {
		o = j
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(Y)+60))
	if w == 0 {
		x = 1
		goto C
	}
	Z = m.T0[w].(func(*base.Module, int32, int32) int32)(m, X, U)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = Z
C:
	if x == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = ab
	g = ac
	goto u
v:
	n = z
	goto w
x:
	Fn14959(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14960(m, 8982324, 460, 8687411)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	Fn14961(m, 6, 236, 8561169, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = 0
	goto y
D:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = h
	Fn15447(m, g)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	C = h
	goto B
z:
	if g == 0 {
		goto i
	}
	if b == 0 {
		goto i
	}
	av = Fn15590(m, g, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto D
	}
i:
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8986732, 65, 8405957)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 6, 786691, B, B)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto A
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aJ == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	G = Fn15412(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if G == 0 {
		goto g
	}
	H = G
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	goto q
r:
	m.T0[J].(func(*base.Module, int32))(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto s
k:
	Fn15598(m, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	f = q
	goto b
}
func Fn16076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, aP, h, aQ, aR, J, aS, ak, aT, al, am, aU, an, n, u, ao int32
	var ap, aq, v, K, L, aV, ar, aW, aX, N, aY, aZ, g, o, O, as int32
	var P, Q, at, au, av, R, S, b, p, T, i, w, s, U, aw, a0 int32
	var a1, e, ax, a2, a3, a4, a5, ay, V, W, a6, az, X, Y, d, c int32
	var aA, Z, j, a7, x, a8, aB, q, k, y, aC, aD, aE, z, aa, ab int32
	var a9, aF, ba, ac, ad, bb, bc, bd, A, B, C, aG, aH, aI, D, ae int32
	var af, be, aJ, bf, E, F, aK, aL, ag, bg, G, bh, bi, t, bj, bk int32
	var H, ah, ai, I, aM, aj, aN, aO, f, bl, r int32
	_, _, _, _ = aW, ba, bc, bf
	l = 0
	aP = m.G0
	h = aP - 48
	m.G0 = h
	if l0 == l {
		goto f
	}
	if l1 <= 0 {
		goto f
	}
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aQ)
f:
	if l2 == 0 {
		r = l
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aR == 0 {
		r = l
		goto c
	}
	if l3 != 0 {
		goto d
	}
	J = Fn16077(m, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	ak = Fn16067(m, J)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ak != 0 {
		goto r
	}
s:
	am = Fn16067(m, J)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if am == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an == 0 {
		goto d
	}
	n = an
t:
	if l0 != 0 {
		goto u
	}
v:
	aX = Fn27955(m, n)
	a = m.M
	r = aX
c:
	m.G0 = h + 48
	return r
d:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if 586 < N {
		goto w
	}
	if N <= 0 {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g = l0
	o = l1
	O = 0
	as = N
	P = aZ
	Q = l
	at = l
y:
	au = as - 1
	av = 0
	R = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if base.B2i32(au == av)&base.B2i32(R < av) != 0 {
		f = O
		goto b
	}
	S = 0
	b = O
	p = au
	T = R
	i = S
	w = S
	s = P + 1
	U = base.B2i32(S <= R)
g:
	aw = T & 127
	if i != 0 {
		goto z
	}
	e = aw | w
A:
	if U == 0 {
		goto B
	}
	if at == 0 {
		goto C
	}
	d = g
	c = o
	aA = e
	Z = Q
D:
	if i != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	bc = Fn14270(m, h+16, 26, 8429344, h)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	A = Fn27955(m, h+16)
	a = m.M
	if d == 0 {
		E = d
		F = c
		goto e
	}
	if c <= 0 {
		E = d
		F = c
		goto e
	}
	B = h + 16
	if 2 <= uint32(c) {
		goto F
	}
	if c == 0 {
		aJ = B
		goto G
	}
	ae = d
	af = B
h:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(be)
	aJ = af
G:
	bf = Fn27955(m, aJ)
	a = m.M
	if c < A {
		goto H
	}
	E = d + A
	F = c - A
e:
	aK = E
	aL = F
	ag = A + Z
I:
	if 0 < p {
		g = aK
		o = aL
		O = b
		as = p
		P = s
		Q = ag
		at = 1
		goto y
	}
	Fn14339(m, b)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		r = ag
		goto c
	}
a:
	return 0
r:
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if al != 0 {
		n = al
		goto t
	}
	goto s
u:
	if 2 <= uint32(l1) {
		goto J
	}
	if l1 == 0 {
		ar = n
		goto K
	}
	K = l0
	L = n
i:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aV)
	ar = L
K:
	aW = Fn27955(m, ar)
	a = m.M
	goto v
J:
	u = 0
L:
	ao = l0 + u
	ap = n + u
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if aq == 0 {
		goto M
	}
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(aq)
	v = u + 1
	if l1-1 != v {
		u = v
		goto L
	}
	K = l0 + v
	L = n + v
	goto i
M:
	K = ao
	L = ap
	goto i
b:
	Fn14339(m, f)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	r = -1
	goto c
w:
	f = 0
	goto b
x:
	Fn14339(m, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	r = l
	goto c
N:
	f = H
	goto b
z:
	a0 = Fn14429(m, b, aw)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		e = w
		goto A
	}
	f = b
	goto b
j:
	I = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	aM = base.B2i32(0 <= I)
	aj = 1
	aN = s + aj
	aO = p - aj
	if p != aj {
		b = H
		p = aO
		T = I
		i = ah
		w = ai
		s = aN
		U = aM
		goto g
	}
	if 0 <= I {
		b = H
		p = aO
		T = I
		i = ah
		w = ai
		s = aN
		U = aM
		goto g
	}
	goto N
k:
	bj = Fn14419(m, t, t, 7)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		f = t
		goto b
	}
	H = t
	ah = 1
	ai = e
	goto j
l:
	bh = Fn14348(m, G, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		f = G
		goto b
	}
	t = G
	goto k
B:
	if i != 0 {
		goto m
	}
	if uint32(e) < 33554432 {
		goto m
	}
	if b != 0 {
		G = b
		goto l
	}
	ax = Fn14340(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if ax != 0 {
		G = ax
		goto l
	}
	f = 0
	goto b
m:
	if i != 0 {
		t = b
		goto k
	}
	H = b
	ah = 0
	ai = e << 7
	goto j
C:
	if 80 <= uint32(e) {
		goto O
	}
	a5 = base.B2i32(39 < uint32(e))
	if 39 < uint32(e) {
		goto P
	}
	ay = 0
Q:
	V = a5 | 48
	W = ay + e
n:
	if g == 0 {
		X = g
		Y = o
		goto o
	}
	if o < 2 {
		X = g
		Y = o
		goto o
	}
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(V)
	az = 1
	X = g + az
	Y = o - az
o:
	d = X
	c = Y
	aA = W
	Z = Q + 1
	goto D
O:
	if i == 0 {
		V = 50
		W = e - 80
		goto n
	}
	a3 = Fn14430(m, b, 80)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		V = 50
		W = e
		goto n
	}
	f = b
	goto b
P:
	ay = -40
	goto Q
E:
	j = Fn14309(m, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if j == 0 {
		f = b
		goto b
	}
	x = Fn27955(m, j)
	a = m.M
	if d == 0 {
		goto R
	}
	if 2 <= c {
		goto S
	}
	q = d
	k = c
T:
	if 2 <= uint32(k) {
		goto U
	}
	if k == 0 {
		aF = j
		goto V
	}
	aa = q
	ab = j
p:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(a9)
	aF = ab
V:
	ba = Fn27955(m, aF)
	a = m.M
	if k < x {
		goto W
	}
	ac = q + x
	ad = k - x
q:
	Fn15841(m, j, 8976608, 522)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aK = ac
	aL = ad
	ag = x + Z + 1
	goto I
R:
	ac = 0
	ad = c
	goto q
S:
	a8 = 46
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(a8)
	aB = 1
	q = d + aB
	k = c - aB
	goto T
U:
	y = 0
X:
	aC = q + y
	aD = j + y
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aE == 0 {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(aE)
	z = y + 1
	if k-1 != z {
		y = z
		goto X
	}
	aa = q + z
	ab = j + z
	goto p
Y:
	aa = aC
	ab = aD
	goto p
W:
	ac = q + k
	ad = 0
	goto q
F:
	C = 0
Z:
	aG = d + C
	aH = B + C
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI == 0 {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(aI)
	D = C + 1
	if c-1 != D {
		C = D
		goto Z
	}
	ae = d + D
	af = B + D
	goto h
aa:
	ae = aG
	af = aH
	goto h
H:
	E = d + c
	F = 0
	goto e
}
func Fn16410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, fN, fO, y, ar, as, at, fP, cs, fQ, au, J, ct, cu, cv, av int32
	var cw, cx, aw, ax, cy, cz, ay, az, cA, aA, aB, cB, aC, aD, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, fR, aE, cK, cL, aF, cM, aG, aH, cN, aI int32
	var aJ, cO, aK, aL, cP, cQ, aM, fS, fT, cR, fU, q, r, aN, fV, d int32
	var cS, cT, K, L, fW, fX, s, t, g, aO, cU, aP, cV, z, A, cW int32
	var cX, aQ, cY, cZ, aR, c0, c1, c2, c3, c4, N, fY, c5, aS, c6, aT int32
	var c7, aU, c8, c9, da, db, dc, O, dd, fZ, P, de, df, aV, aW, Q int32
	var dg, dh, f0, R, di, dj, f1, S, dk, dl, dm, dn, B, do, f2, T int32
	var dp, aX, aY, U, dq, dr, f3, V, ds, dt, f4, W, du, dv, dw, o int32
	var dx, f5, f6, dy, f7, C, aZ, a0, a1, f8, dz, f9, a2, X, dA, dB int32
	var dC, a3, dD, dE, a4, a5, dF, dG, a6, a7, dH, a8, a9, dI, ba, bb int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, ga, bc, dR, dS, bd, dT, be, bf int32
	var dU, bg, bh, dV, bi, bj, dW, dX, bk, D, bl, bm, bn, gb, dY, gc int32
	var bo, Y, dZ, d0, d1, bp, d2, d3, bq, br, d4, d5, bs, bt, d6, bu int32
	var bv, d7, bw, bx, d8, d9, ea, eb, ec, ed, ee, ef, gd, by, eg, eh int32
	var bz, ei, bA, bB, ej, bC, bD, ek, bE, bF, el, em, bG, ge, gf, en int32
	var gg, l, gh, b, gi, gj, n, gk, bH, gl, E, bI, bJ, bK, gm, eo int32
	var gn, bL, Z, ep, eq, er, bM, es, et, bN, bO, eu, ev, bP, bQ, ew int32
	var bR, bS, ex, bT, bU, ey, ez, eA, eB, eC, eD, eE, eF, gp, bV, eG int32
	var eH, bW, eI, bX, bY, eJ, bZ, b0, eK, b1, b2, eL, eM, b3, c, f int32
	var gq, gr, aa, gs, gt, gu, gv, gw, gx, eN, gy, eO, gz, gA, eP, gB int32
	var gC, gD, eQ, gE, gF, b4, b5, gG, gH, eR, F, gI, gJ, gK, gL, eS int32
	var eT, eU, b6, eV, eW, ab, b7, b8, gM, gN, u, b9, gO, e, eX, eY int32
	var ac, ad, gP, gQ, v, w, h, ca, eZ, cb, e0, G, H, e1, e2, cc int32
	var e3, e4, cd, e5, e6, e7, e8, e9, ae, gR, fa, ce, fb, cf, fc, cg int32
	var fd, fe, ff, fg, fh, af, fi, gS, ag, fj, fk, ch, ci, ah, fl, fm int32
	var gT, ai, fn, fo, gU, aj, fp, fq, fr, fs, I, ft, gV, ak, fu, cj int32
	var ck, al, fv, fw, gW, am, fx, fy, gX, an, fz, fA, fB, p, fC, gY int32
	var gZ, fD, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var fE, i, j, k, fF, he, fG, cl, hf, ao, fH, ap, cm, cn, fI, fJ int32
	var hg, hh, co, cp, cq, fK, hi, hj, cr, hk, hl, fL, fM, hm, hn, aq int32
	var ho int32
	x = 0
	fN = m.G0
	m.G0 = fN - 32
	fO = m.G0
	if fO < x {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(y)+4))
	at = as - 1
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if fP&4 != 0 {
		goto u
	}
	if as == 0 {
		goto v
	}
	fR = *(*int32)(unsafe.Add(a, uint32(y)))
	aE = *(*int32)(unsafe.Add(a, uint32(fR+at<<2)))
	cK = 0
	cL = 16
	aF = int32(uint32(aE) >> (uint(cL) % 32))
	if aF != 0 {
		goto w
	}
	cM = cK
x:
	if aF != 0 {
		goto y
	}
	aG = aE
z:
	aH = int32(uint32(aG) >> 8)
	if aH != 0 {
		goto A
	}
	cN = 0
B:
	if aH != 0 {
		goto C
	}
	aI = aG
D:
	aJ = int32(uint32(aI) >> 4)
	if aJ != 0 {
		goto E
	}
	cO = 0
F:
	if aJ != 0 {
		goto G
	}
	aK = aI
H:
	aL = int32(uint32(aK) >> 2)
	if aL != 0 {
		goto I
	}
	cP = 0
J:
	if aL != 0 {
		goto K
	}
	cQ = aK
L:
	aM = at<<5 | base.B2i32(aE != cK) | cM | cN | cO | cP + base.B2i32(1 < uint32(cQ))
h:
	if 16385 <= aM {
		goto M
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aN = 0
	fV = m.G0
	d = fV - 16
	if r != 0 {
		goto N
	}
	cS = aN
O:
	if cS == 0 {
		goto P
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if fW&4 == 0 {
		goto Q
	}
R:
	s = *(*int32)(unsafe.Add(a, uint32(q)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s < t {
		goto S
	}
	g = t
T:
	if g <= 0 {
		O = aN
		goto U
	}
	aO = L
	cU = aN
	aP = K
	cV = g
V:
	z = *(*int32)(unsafe.Add(a, uint32(aO)))
	A = *(*int32)(unsafe.Add(a, uint32(aP)))
	cW = z ^ A
	cX = 31
	aQ = (z - A ^ A | cW ^ z) >> (uint(cX) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aQ
	cY = -1
	cZ = aQ ^ cY
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cZ
	aR = (A ^ (z ^ (A - z) | cW)) >> (uint(cX) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aR
	c0 = aR ^ cY
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c0
	c1 = 1
	c2 = c0&(aQ|cU&cZ) | aR&c1
	c3 = 4
	c4 = cV - c1
	if c4 != 0 {
		aO = aO + c3
		cU = c2
		aP = aP + c3
		cV = c4
		goto V
	}
	O = c2
U:
	if s <= t {
		B = O
		goto i
	}
	dd = s - g
	if dd&1 != 0 {
		goto W
	}
	aV = O
	aW = g
X:
	if dd == 1 {
		B = aV
		goto i
	}
	Q = L + aW<<2
	dg = s - aW
	dh = aV
Y:
	f0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if f0 != 0 {
		goto Z
	}
	R = -1
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	di = -1
	dj = R ^ di
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dj
	f1 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if f1 != 0 {
		goto ab
	}
	S = di
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	dk = S ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dk
	dl = 1
	dm = dk&dl | S&(dj&dl|dh&R)
	dn = dg - 2
	if dn != 0 {
		Q = Q + 8
		dg = dn
		dh = dm
		goto Y
	}
	B = dm
i:
	if t <= s {
		o = B
		goto c
	}
	do = t - g
	if do&1 != 0 {
		goto ad
	}
	aX = B
	aY = g
ae:
	if do == 1 {
		o = aX
		goto c
	}
	U = K + aY<<2
	dq = t - aY
	dr = aX
af:
	f3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if f3 != 0 {
		goto ag
	}
	V = -1
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	ds = -1
	dt = V ^ ds
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dt
	f4 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if f4 != 0 {
		goto ai
	}
	W = ds
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	du = W ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = du
	dv = du | W&(dt|dr&V)
	dw = dq - 2
	if dw != 0 {
		U = U + 8
		dq = dw
		dr = dv
		goto af
	}
	o = dv
c:
	dx = o
ak:
	if dx <= 0 {
		goto al
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a1 = a0 - 1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if f8&4 != 0 {
		goto am
	}
	if a0 == 0 {
		goto an
	}
	ga = *(*int32)(unsafe.Add(a, uint32(C)))
	bc = *(*int32)(unsafe.Add(a, uint32(ga+a1<<2)))
	dR = 0
	dS = 16
	bd = int32(uint32(bc) >> (uint(dS) % 32))
	if bd != 0 {
		goto ao
	}
	dT = dR
ap:
	if bd != 0 {
		goto aq
	}
	be = bc
ar:
	bf = int32(uint32(be) >> 8)
	if bf != 0 {
		goto as
	}
	dU = 0
at:
	if bf != 0 {
		goto au
	}
	bg = be
av:
	bh = int32(uint32(bg) >> 4)
	if bh != 0 {
		goto aw
	}
	dV = 0
ax:
	if bh != 0 {
		goto ay
	}
	bi = bg
az:
	bj = int32(uint32(bi) >> 2)
	if bj != 0 {
		goto aA
	}
	dW = 0
aB:
	if bj != 0 {
		goto aC
	}
	dX = bi
aD:
	bk = a1<<5 | base.B2i32(bc != dR) | dT | dU | dV | dW + base.B2i32(1 < uint32(dX))
j:
	if bk < 3073 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bl = 0
	bm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bn = bm - 1
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if gb&4 != 0 {
		goto aE
	}
	if bm == 0 {
		goto aF
	}
	gd = *(*int32)(unsafe.Add(a, uint32(D)))
	by = *(*int32)(unsafe.Add(a, uint32(gd+bn<<2)))
	eg = 0
	eh = 16
	bz = int32(uint32(by) >> (uint(eh) % 32))
	if bz != 0 {
		goto aG
	}
	ei = eg
aH:
	if bz != 0 {
		goto aI
	}
	bA = by
aJ:
	bB = int32(uint32(bA) >> 8)
	if bB != 0 {
		goto aK
	}
	ej = 0
aL:
	if bB != 0 {
		goto aM
	}
	bC = bA
aN:
	bD = int32(uint32(bC) >> 4)
	if bD != 0 {
		goto aO
	}
	ek = 0
aP:
	if bD != 0 {
		goto aQ
	}
	bE = bC
aR:
	bF = int32(uint32(bE) >> 2)
	if bF != 0 {
		goto aS
	}
	el = 0
aT:
	if bF != 0 {
		goto aU
	}
	em = bE
aV:
	bG = bn<<5 | base.B2i32(by != eg) | ei | ej | ek | el + base.B2i32(1 < uint32(em))
l:
	if bG < 65 {
		goto k
	}
	Fn14959(m)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	Fn14960(m, 8980819, 127, 8451617)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	en = 0
	Fn14961(m, 4, 101, en, en)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	aq = -1
e:
	ho = m.G0
	m.G0 = ho + 32
	return aq
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 0 < cs {
		goto aW
	}
	cI = ar
aX:
	if as != 0 {
		goto aY
	}
	cJ = 0
aZ:
	aM = cJ
	goto h
aW:
	fQ = *(*int32)(unsafe.Add(a, uint32(y)))
	au = fQ
	J = at
	ct = ar
	cu = cs
	cv = ar
a0:
	if J != 0 {
		goto a1
	}
	av = -1
a2:
	cw = 0
	cx = 16
	aw = *(*int32)(unsafe.Add(a, uint32(au)))
	ax = int32(uint32(aw) >> (uint(cx) % 32))
	if ax != 0 {
		goto a3
	}
	cy = cw
a4:
	cz = 0
	if ax != 0 {
		goto a5
	}
	ay = aw
a6:
	az = int32(uint32(ay) >> 8)
	if az != 0 {
		goto a7
	}
	cA = cz
a8:
	if az != 0 {
		goto a9
	}
	aA = ay
ba:
	aB = int32(uint32(aA) >> 4)
	if aB != 0 {
		goto bb
	}
	cB = 0
bc:
	if aB != 0 {
		goto bd
	}
	aC = aA
be:
	aD = int32(uint32(aC) >> 2)
	if aD != 0 {
		goto bf
	}
	cC = 0
bg:
	if aD != 0 {
		goto bh
	}
	cD = aC
bi:
	if J != 0 {
		goto bj
	}
	cE = cy | base.B2i32(aw != cz) | cA | cB | cC + base.B2i32(1 < uint32(cD))
bk:
	cF = (av^-1)&32 + ct + cE
	cG = 1
	cH = cu - cG
	if cH != 0 {
		au = au + 4
		J = J - cG
		ct = cF
		cu = cH
		cv = av
		goto a0
	}
	cI = cF
	goto aX
a1:
	av = cv
	goto a2
a3:
	cy = cx
	goto a4
a5:
	ay = ax
	goto a6
a7:
	cA = 8
	goto a8
a9:
	aA = az
	goto ba
bb:
	cB = 4
	goto bc
bd:
	aC = aB
	goto be
bf:
	cC = 2
	goto bg
bh:
	cD = aD
	goto bi
bj:
	cE = cw
	goto bk
aY:
	cJ = cI
	goto aZ
v:
	aM = 0
	goto h
w:
	cM = cL
	goto x
y:
	aG = aF
	goto z
A:
	cN = 8
	goto B
C:
	aI = aH
	goto D
E:
	cO = 4
	goto F
G:
	aK = aJ
	goto H
I:
	cP = 2
	goto J
K:
	cQ = aL
	goto L
M:
	Fn14959(m)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	Fn14960(m, 8980819, 115, 8451617)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	cR = 0
	Fn14961(m, 4, 105, cR, cR)
	a = m.M
	fU = m.ExcPending
	if fU == 0 {
		aq = -1
		goto e
	}
a:
	return 0
N:
	cS = q
	goto O
P:
	cT = 0
	dx = base.B2i32(r == cT) - base.B2i32(q == cT)
	goto ak
bl:
	N = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c5 = N - fY
	if c5 != 0 {
		o = c5
		goto c
	}
	aS = 0
	if N <= aS {
		o = aS
		goto c
	}
	c6 = N<<2 - 4
	aT = c6 + K
	c7 = N + 1
	aU = L + c6
bm:
	c8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if c8 == c9 {
		goto bn
	}
	if uint32(c9) < uint32(c8) {
		goto bo
	}
	dc = -1
bp:
	o = dc
	goto c
Q:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if fX&4 == 0 {
		goto bl
	}
	goto R
S:
	g = s
	goto T
bn:
	da = 4
	db = c7 - 1
	if 2 <= db {
		aT = aT - da
		c7 = db
		aU = aU - da
		goto bm
	}
	o = aS
	goto c
bo:
	dc = 1
	goto bp
W:
	fZ = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	if fZ != 0 {
		goto bq
	}
	P = -1
br:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	de = P ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = de
	df = 1
	aV = de&df | P&O
	aW = g + df
	goto X
bq:
	P = 0
	goto br
Z:
	R = 0
	goto aa
ab:
	S = 0
	goto ac
ad:
	f2 = *(*int32)(unsafe.Add(a, uint32(K+g<<2)))
	if f2 != 0 {
		goto bs
	}
	T = -1
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	dp = T ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dp
	aX = dp | T&B
	aY = g + 1
	goto ae
bs:
	T = 0
	goto bt
ag:
	V = 0
	goto ah
ai:
	W = 0
	goto aj
al:
	Fn14959(m)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	Fn14960(m, 8980819, 120, 8451617)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	dy = 0
	Fn14961(m, 4, 101, dy, dy)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	aq = -1
	goto e
k:
	l = -1
	gh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b = Fn14312(m, gh)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if b == 0 {
		i = x
		j = x
		k = l
		goto b
	}
	Fn14317(m, b)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	n = Fn14319(m, b)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	bH = Fn14319(m, b)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bK = bJ - 1
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if gm&4 != 0 {
		goto bu
	}
	if bJ == 0 {
		goto bv
	}
	gp = *(*int32)(unsafe.Add(a, uint32(E)))
	bV = *(*int32)(unsafe.Add(a, uint32(gp+bK<<2)))
	eG = 0
	eH = 16
	bW = int32(uint32(bV) >> (uint(eH) % 32))
	if bW != 0 {
		goto bw
	}
	eI = eG
bx:
	if bW != 0 {
		goto by
	}
	bX = bV
bz:
	bY = int32(uint32(bX) >> 8)
	if bY != 0 {
		goto bA
	}
	eJ = 0
bB:
	if bY != 0 {
		goto bC
	}
	bZ = bX
bD:
	b0 = int32(uint32(bZ) >> 4)
	if b0 != 0 {
		goto bE
	}
	eK = 0
bF:
	if b0 != 0 {
		goto bG
	}
	b1 = bZ
bH:
	b2 = int32(uint32(b1) >> 2)
	if b2 != 0 {
		goto bI
	}
	eL = 0
bJ:
	if b2 != 0 {
		goto bK
	}
	eM = b1
bL:
	b3 = bK<<5 | base.B2i32(bV != eG) | eI | eJ | eK | eL + base.B2i32(1 < uint32(eM))
m:
	c = base.I32_div_s(b3+7, int32(8))
	f = Fn15838(m, c, 8980819, 138)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if bH == 0 {
		i = c
		j = f
		k = l
		goto b
	}
	if f == 0 {
		i = c
		j = f
		k = l
		goto b
	}
	switch l4 - 1 {
	case 0:
		goto bM
	default:
	case 2:
		goto bN
	case 3:
		goto bO
	}
	Fn14959(m)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	Fn14960(m, 8980819, 156, 8451617)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	eN = 0
	Fn14961(m, 4, 118, eN, eN)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	i = c
	j = f
	k = l
b:
	if b != 0 {
		goto bP
	}
n:
	Fn14316(m, b)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	Fn15843(m, j, i, 8980819, 221)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	aq = k
	goto e
am:
	dz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if 0 < dz {
		goto bQ
	}
	dP = aZ
bR:
	if a0 != 0 {
		goto bS
	}
	dQ = 0
bT:
	bk = dQ
	goto j
bQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(C)))
	a2 = f9
	X = a1
	dA = aZ
	dB = dz
	dC = aZ
bU:
	if X != 0 {
		goto bV
	}
	a3 = -1
bW:
	dD = 0
	dE = 16
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a5 = int32(uint32(a4) >> (uint(dE) % 32))
	if a5 != 0 {
		goto bX
	}
	dF = dD
bY:
	dG = 0
	if a5 != 0 {
		goto bZ
	}
	a6 = a4
b0:
	a7 = int32(uint32(a6) >> 8)
	if a7 != 0 {
		goto b1
	}
	dH = dG
b2:
	if a7 != 0 {
		goto b3
	}
	a8 = a6
b4:
	a9 = int32(uint32(a8) >> 4)
	if a9 != 0 {
		goto b5
	}
	dI = 0
b6:
	if a9 != 0 {
		goto b7
	}
	ba = a8
b8:
	bb = int32(uint32(ba) >> 2)
	if bb != 0 {
		goto b9
	}
	dJ = 0
ca:
	if bb != 0 {
		goto cb
	}
	dK = ba
cc:
	if X != 0 {
		goto cd
	}
	dL = dF | base.B2i32(a4 != dG) | dH | dI | dJ + base.B2i32(1 < uint32(dK))
ce:
	dM = (a3^-1)&32 + dA + dL
	dN = 1
	dO = dB - dN
	if dO != 0 {
		a2 = a2 + 4
		X = X - dN
		dA = dM
		dB = dO
		dC = a3
		goto bU
	}
	dP = dM
	goto bR
bV:
	a3 = dC
	goto bW
bX:
	dF = dE
	goto bY
bZ:
	a6 = a5
	goto b0
b1:
	dH = 8
	goto b2
b3:
	a8 = a7
	goto b4
b5:
	dI = 4
	goto b6
b7:
	ba = a9
	goto b8
b9:
	dJ = 2
	goto ca
cb:
	dK = bb
	goto cc
cd:
	dL = dD
	goto ce
bS:
	dQ = dP
	goto bT
an:
	bk = 0
	goto j
ao:
	dT = dS
	goto ap
aq:
	be = bd
	goto ar
as:
	dU = 8
	goto at
au:
	bg = bf
	goto av
aw:
	dV = 4
	goto ax
ay:
	bi = bh
	goto az
aA:
	dW = 2
	goto aB
aC:
	dX = bj
	goto aD
aE:
	dY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 0 < dY {
		goto cf
	}
	ee = bl
cg:
	if bm != 0 {
		goto ch
	}
	ef = 0
ci:
	bG = ef
	goto l
cf:
	gc = *(*int32)(unsafe.Add(a, uint32(D)))
	bo = gc
	Y = bn
	dZ = bl
	d0 = dY
	d1 = bl
cj:
	if Y != 0 {
		goto ck
	}
	bp = -1
cl:
	d2 = 0
	d3 = 16
	bq = *(*int32)(unsafe.Add(a, uint32(bo)))
	br = int32(uint32(bq) >> (uint(d3) % 32))
	if br != 0 {
		goto cm
	}
	d4 = d2
cn:
	d5 = 0
	if br != 0 {
		goto co
	}
	bs = bq
cp:
	bt = int32(uint32(bs) >> 8)
	if bt != 0 {
		goto cq
	}
	d6 = d5
cr:
	if bt != 0 {
		goto cs
	}
	bu = bs
ct:
	bv = int32(uint32(bu) >> 4)
	if bv != 0 {
		goto cu
	}
	d7 = 0
cv:
	if bv != 0 {
		goto cw
	}
	bw = bu
cx:
	bx = int32(uint32(bw) >> 2)
	if bx != 0 {
		goto cy
	}
	d8 = 0
cz:
	if bx != 0 {
		goto cA
	}
	d9 = bw
cB:
	if Y != 0 {
		goto cC
	}
	ea = d4 | base.B2i32(bq != d5) | d6 | d7 | d8 + base.B2i32(1 < uint32(d9))
cD:
	eb = (bp^-1)&32 + dZ + ea
	ec = 1
	ed = d0 - ec
	if ed != 0 {
		bo = bo + 4
		Y = Y - ec
		dZ = eb
		d0 = ed
		d1 = bp
		goto cj
	}
	ee = eb
	goto cg
ck:
	bp = d1
	goto cl
cm:
	d4 = d3
	goto cn
co:
	bs = br
	goto cp
cq:
	d6 = 8
	goto cr
cs:
	bu = bt
	goto ct
cu:
	d7 = 4
	goto cv
cw:
	bw = bv
	goto cx
cy:
	d8 = 2
	goto cz
cA:
	d9 = bx
	goto cB
cC:
	ea = d2
	goto cD
ch:
	ef = ee
	goto ci
aF:
	bG = 0
	goto l
aG:
	ei = eh
	goto aH
aI:
	bA = bz
	goto aJ
aK:
	ej = 8
	goto aL
aM:
	bC = bB
	goto aN
aO:
	ek = 4
	goto aP
aQ:
	bE = bD
	goto aR
aS:
	el = 2
	goto aT
aU:
	em = bF
	goto aV
bu:
	eo = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if 0 < eo {
		goto cE
	}
	eE = bI
cF:
	if bJ != 0 {
		goto cG
	}
	eF = 0
cH:
	b3 = eF
	goto m
cE:
	gn = *(*int32)(unsafe.Add(a, uint32(E)))
	bL = gn
	Z = bK
	ep = bI
	eq = eo
	er = bI
cI:
	if Z != 0 {
		goto cJ
	}
	bM = -1
cK:
	es = 0
	et = 16
	bN = *(*int32)(unsafe.Add(a, uint32(bL)))
	bO = int32(uint32(bN) >> (uint(et) % 32))
	if bO != 0 {
		goto cL
	}
	eu = es
cM:
	ev = 0
	if bO != 0 {
		goto cN
	}
	bP = bN
cO:
	bQ = int32(uint32(bP) >> 8)
	if bQ != 0 {
		goto cP
	}
	ew = ev
cQ:
	if bQ != 0 {
		goto cR
	}
	bR = bP
cS:
	bS = int32(uint32(bR) >> 4)
	if bS != 0 {
		goto cT
	}
	ex = 0
cU:
	if bS != 0 {
		goto cV
	}
	bT = bR
cW:
	bU = int32(uint32(bT) >> 2)
	if bU != 0 {
		goto cX
	}
	ey = 0
cY:
	if bU != 0 {
		goto cZ
	}
	ez = bT
c0:
	if Z != 0 {
		goto c1
	}
	eA = eu | base.B2i32(bN != ev) | ew | ex | ey + base.B2i32(1 < uint32(ez))
c2:
	eB = (bM^-1)&32 + ep + eA
	eC = 1
	eD = eq - eC
	if eD != 0 {
		bL = bL + 4
		Z = Z - eC
		ep = eB
		eq = eD
		er = bM
		goto cI
	}
	eE = eB
	goto cF
cJ:
	bM = er
	goto cK
cL:
	eu = et
	goto cM
cN:
	bP = bO
	goto cO
cP:
	ew = 8
	goto cQ
cR:
	bR = bQ
	goto cS
cT:
	ex = 4
	goto cU
cV:
	bT = bS
	goto cW
cX:
	ey = 2
	goto cY
cZ:
	ez = bU
	goto c0
c1:
	eA = es
	goto c2
cG:
	eF = eE
	goto cH
bv:
	b3 = 0
	goto m
bw:
	eI = eH
	goto bx
by:
	bX = bW
	goto bz
bA:
	eJ = 8
	goto bB
bC:
	bZ = bY
	goto bD
bE:
	eK = 4
	goto bF
bG:
	b1 = b0
	goto bH
bI:
	eL = 2
	goto bJ
bK:
	eM = b2
	goto bL
f:
	if b8 <= 0 {
		i = c
		j = f
		k = l
		goto b
	}
	gM = Fn14349(m, f, c, n)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	if gM == 0 {
		i = c
		j = f
		k = l
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	b9 = 0
	gO = m.G0
	e = gO - 16
	if u != 0 {
		goto c3
	}
	eX = b9
c4:
	if eX == 0 {
		goto c5
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if gP&4 == 0 {
		goto c6
	}
c7:
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	w = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v < w {
		goto c8
	}
	h = w
c9:
	if h <= 0 {
		af = b9
		goto da
	}
	ca = ad
	eZ = b9
	cb = ac
	e0 = h
db:
	G = *(*int32)(unsafe.Add(a, uint32(ca)))
	H = *(*int32)(unsafe.Add(a, uint32(cb)))
	e1 = G ^ H
	e2 = 31
	cc = (G - H ^ H | e1 ^ G) >> (uint(e2) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cc
	e3 = -1
	e4 = cc ^ e3
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e4
	cd = (H ^ (G ^ (H - G) | e1)) >> (uint(e2) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cd
	e5 = cd ^ e3
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e5
	e6 = 1
	e7 = e5&(cc|eZ&e4) | cd&e6
	e8 = 4
	e9 = e0 - e6
	if e9 != 0 {
		ca = ca + e8
		eZ = e7
		cb = cb + e8
		e0 = e9
		goto db
	}
	af = e7
da:
	if v <= w {
		I = af
		goto o
	}
	fi = v - h
	if fi&1 != 0 {
		goto dc
	}
	ch = af
	ci = h
dd:
	if fi == 1 {
		I = ch
		goto o
	}
	ah = ad + ci<<2
	fl = v - ci
	fm = ch
de:
	gT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if gT != 0 {
		goto df
	}
	ai = -1
dg:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai
	fn = -1
	fo = ai ^ fn
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fo
	gU = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if gU != 0 {
		goto dh
	}
	aj = fn
di:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	fp = aj ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fp
	fq = 1
	fr = fp&fq | aj&(fo&fq|fm&ai)
	fs = fl - 2
	if fs != 0 {
		ah = ah + 8
		fl = fs
		fm = fr
		goto de
	}
	I = fr
o:
	if w <= v {
		p = I
		goto d
	}
	ft = w - h
	if ft&1 != 0 {
		goto dj
	}
	cj = I
	ck = h
dk:
	if ft == 1 {
		p = cj
		goto d
	}
	al = ac + ck<<2
	fv = w - ck
	fw = cj
dl:
	gW = *(*int32)(unsafe.Add(a, uint32(al)))
	if gW != 0 {
		goto dm
	}
	am = -1
dn:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	fx = -1
	fy = am ^ fx
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fy
	gX = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if gX != 0 {
		goto do
	}
	an = fx
dp:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	fz = an ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fz
	fA = fz | an&(fy|fw&am)
	fB = fv - 2
	if fB != 0 {
		al = al + 8
		fv = fB
		fw = fA
		goto dl
	}
	p = fA
d:
	fC = p
dq:
	if 0 <= fC {
		goto dr
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+88)))
	if g1&2 != 0 {
		goto ds
	}
dt:
	g6 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	g7 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	g9 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+24))
	hb = m.T0[ha].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bH, n, g6, g7, b, g8)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if hb == 0 {
		i = c
		j = f
		k = l
		goto b
	}
	if c < 0 {
		goto du
	}
	hd = Fn14352(m, bH, l2, c, 0, 1)
	a = m.M
	fE = hd
dv:
	i = c
	j = f
	k = fE
	goto b
bM:
	eO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if c-11 < l0 {
		goto dw
	}
	if l0 < 0 {
		goto dx
	}
	gF = 512
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(gF)
	b4 = f + 2
	b5 = c - l0 - 3
	gG = Fn16293(m, eO, b4, b5, 0)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG <= 0 {
		ab = x
		goto g
	}
	if 0 < b5 {
		goto dy
	}
	b6 = b4
dz:
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(eV)
	eW = 1
	if l0 == eV {
		ab = eW
		goto g
	}
	base.MemoryCopy(m, b6+1, l1, l0)
	ab = eW
g:
	b7 = ab
p:
	b8 = b7
	goto f
bN:
	gu = Fn16408(m, f, c, l1, l0)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	b8 = gu
	goto f
bO:
	gr = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aa = 0
	gs = Fn16405(m, gr, f, c, l1, l0, aa, aa, aa, aa)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	b8 = gs
	goto f
dw:
	Fn14959(m)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	Fn14960(m, 8988772, 132, 8420513)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	eP = 0
	Fn14961(m, 4, 110, eP, eP)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	b7 = 0
	goto p
dx:
	Fn14959(m)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	Fn14960(m, 8988772, 135, 8420513)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	eQ = 0
	Fn14961(m, 4, 181, eQ, eQ)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	b7 = 0
	goto p
dy:
	eR = 0
	F = b4
dA:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if gI == 0 {
		goto q
	}
dB:
	eS = 1
	eT = F + eS
	eU = eR + eS
	if eU != b5 {
		eR = eU
		F = eT
		goto dA
	}
	b6 = eT
	goto dz
q:
	gJ = Fn16293(m, eO, F, 1, 0)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if gJ <= 0 {
		ab = x
		goto g
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if gL == 0 {
		goto q
	}
	goto dB
c3:
	eX = n
	goto c4
c5:
	eY = 0
	fC = base.B2i32(u == eY) - base.B2i32(n == eY)
	goto dq
dC:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fa = ae - gR
	if fa != 0 {
		p = fa
		goto d
	}
	ce = 0
	if ae <= ce {
		p = ce
		goto d
	}
	fb = ae<<2 - 4
	cf = fb + ac
	fc = ae + 1
	cg = ad + fb
dD:
	fd = *(*int32)(unsafe.Add(a, uint32(cg)))
	fe = *(*int32)(unsafe.Add(a, uint32(cf)))
	if fd == fe {
		goto dE
	}
	if uint32(fe) < uint32(fd) {
		goto dF
	}
	fh = -1
dG:
	p = fh
	goto d
c6:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if gQ&4 == 0 {
		goto dC
	}
	goto c7
c8:
	h = v
	goto c9
dE:
	ff = 4
	fg = fc - 1
	if 2 <= fg {
		cf = cf - ff
		fc = fg
		cg = cg - ff
		goto dD
	}
	p = ce
	goto d
dF:
	fh = 1
	goto dG
dc:
	gS = *(*int32)(unsafe.Add(a, uint32(ad+h<<2)))
	if gS != 0 {
		goto dH
	}
	ag = -1
dI:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag
	fj = ag ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fj
	fk = 1
	ch = fj&fk | ag&af
	ci = h + fk
	goto dd
dH:
	ag = 0
	goto dI
df:
	ai = 0
	goto dg
dh:
	aj = 0
	goto di
dj:
	gV = *(*int32)(unsafe.Add(a, uint32(ac+h<<2)))
	if gV != 0 {
		goto dJ
	}
	ak = -1
dK:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	fu = ak ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fu
	cj = fu | ak&I
	ck = h + 1
	goto dk
dJ:
	ak = 0
	goto dK
dm:
	am = 0
	goto dn
do:
	an = 0
	goto dp
dr:
	Fn14959(m)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	Fn14960(m, 8980819, 199, 8451617)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	fD = 0
	Fn14961(m, 4, 132, fD, fD)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	i = c
	j = f
	k = l
	goto b
ds:
	g2 = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	g3 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	g4 = Fn14408(m, l3+92, g2, g3, b)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	if g4 == 0 {
		i = c
		j = f
		k = l
		goto b
	}
	goto dt
du:
	fE = -1
	goto dv
bP:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if fF != 0 {
		goto dL
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fG = he - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fG
	cl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(hf+fG<<2)))
	if uint32(cl) <= uint32(ao) {
		goto r
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = cl - ao
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fH - ap
	cm = 1
	cn = (fH - cm) & 15
	if ap&cm == 0 {
		co = ap
		cp = cn
		goto s
	}
	fI = 1
	fJ = ap - fI
	if cn != 0 {
		co = fJ
		cp = cn - fI
		goto s
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hh
	co = fJ
	cp = 15
s:
	if cl == ao+cm {
		goto r
	}
	cq = cp
	fK = co
dM:
	if cq == 0 {
		goto dN
	}
	cr = cq - 1
dO:
	if cr != 0 {
		goto dP
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hl
	fL = 15
dQ:
	fM = fK - 2
	if fM != 0 {
		cq = fL
		fK = fM
		goto dM
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	goto n
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fF - 1
	goto n
dN:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hj
	cr = 15
	goto dO
dP:
	fL = cr - 1
	goto dQ
}
func Fn16525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, I, h, o, J, K, L, d, N, O, P, Q, g, R, S, T int32
	var p, U, V, W, q, X, r, s, Y, f, Z, aa, ab, t, ac, ad int32
	var ae, af, ag, u, ah, ai, i, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, j, v, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, w, aK, aL, x, aM, aN, aO, aP, c, aQ, aR, aS int32
	var aT, y, z, aU, aV, A, aW, aX, aY, B, aZ, e, C, a0, a1, a2 int32
	var D, a3, a4, a5, a6, E, a7, a8, a9, ba, F, bb, bc, k, bd, be int32
	var l, G, bf, n, bg, H int32
	var bh int64
	_, _, _, _ = O, aG, aO, aX
	b = 0
	I = m.G0
	h = I - 16
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn16466(m, J, K, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	H = b
i:
	m.G0 = h + 16
	return H
a:
	return 0
h:
	if l2 != 0 {
		goto j
	}
k:
	B = Fn16469(m, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if B == 0 {
		goto l
	}
	e = B
	C = 1
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	switch a0 - 1 {
	case 0:
		goto n
	default:
	case 4:
		goto o
	case 5:
		goto p
	}
q:
	Fn16468(m, e)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	l = C
r:
	G = Fn16469(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if G != 0 {
		e = G
		C = l
		goto m
	}
	n = l
f:
	Fn16471(m, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	H = n
	goto i
j:
	O = Fn14963(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = m.G0
	g = Q - 16
	m.G0 = g
	R = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if R != 0 {
		goto s
	}
	if l2 == 0 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r != 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if w == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = m.T0[w].(func(*base.Module, int32, int32) int32)(m, aN, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
c:
	m.G0 = g + 16
	aX = Fn14964(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto k
s:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8987268, 329, 8883124)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 44, 117, p, p)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
t:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8987268, 333, 8883124)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 44, 786690, q, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
g:
	Fn14959(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn14960(m, 8987268, y, 8883124)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 44, z, A, A)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
b:
	Fn15890(m, f)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn15841(m, aR, 8987268, 404)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14339(m, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
u:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	Y = *(*int32)(unsafe.Add(a, uint32(r)+76))
	if Y == s {
		goto w
	}
	f = Fn15889(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch aa - 1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
		c = b
		goto b
	}
w:
	y = 347
	z = 118
	goto g
x:
	y = 352
	z = 524303
	goto g
d:
	v = Fn15899(m, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, aD, v)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15947(m, v)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = j
	goto b
C:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aA = Fn15898(m, f, 8456957, ay, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		c = b
		goto b
	}
	j = b
	goto d
B:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aw = Fn15897(m, f, 8556239, au, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		j = b
		goto d
	}
	c = b
	goto b
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aq = Fn15109(m, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn15897(m, f, 8445505, aq, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto C
	}
	c = b
	goto b
z:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = Fn16986(m, ag, g+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if u <= 0 {
		c = b
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = Fn14035(m, ai, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if i == 0 {
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = Fn15898(m, f, 8826753, ak, u)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		c = i
		goto b
	}
	an = Fn15894(m, f, 8718168, i)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		j = i
		goto d
	}
	c = i
	goto b
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = Fn16986(m, ab, g+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if t <= 0 {
		c = b
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = Fn15898(m, f, 8489669, ad, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		j = b
		goto d
	}
	c = b
	goto b
D:
	c = 0
	goto b
v:
	Fn14959(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn14960(m, 8987268, 410, 8883124)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 44, 118, x, x)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
l:
	n = 1
	goto f
e:
	Fn16468(m, e)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if k != 0 {
		l = k
		goto r
	}
	n = 0
	goto f
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a9 == 5 {
		goto E
	}
	F = 0
F:
	bb = Fn16863(m, o, F)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	k = bb
	goto e
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 == 6 {
		goto G
	}
	E = 0
H:
	a7 = Fn16865(m, o, E)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	k = a7
	goto e
n:
	if l3 == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a1 == 1 {
		goto I
	}
	D = 0
J:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bh
	a3 = Fn16525(m, l0, h+4, l2, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	k = a3
	goto e
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = a2
	goto J
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = a6
	goto H
E:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = ba
	goto F
}
func Fn16619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, D, b, E, t, h, c, F, G, H, d, o, p, I, J, K int32
	var l, L, N, O, P, g, Q, R, i, u, S, T, q, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, f, at, v, j, n, au, av, aw, e, ax int32
	var ay, az, w, aA, aB, aC, x, aD, aE, aF, aG, r, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, y, aT, z, A, B, aU, C, k int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = L, O, Q, U, W, Y, aa, ac, ae, ag, ai, ak, ao, aq, ax, aF
	_, _ = aL, aR
	s = 0
	D = m.G0
	b = D - 96
	m.G0 = b
	if l1 == s {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = E
k:
	if t <= 0 {
		k = 1
		goto c
	}
	h = s
l:
	c = 0
	if l1 == c {
		d = c
		goto e
	}
	if h < 0 {
		d = c
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F <= h {
		d = c
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G+h<<2)))
	d = H
e:
	if d == 0 {
		g = c
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		g = c
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p == 0 {
		g = c
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if I < 2 {
		g = c
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	l = J | K<<8
	switch l - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		g = l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	Q = Fn14268(m, l2, 8432908, b+48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = g
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if S < 3 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	switch q - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62:
		goto s
	case 63:
		goto t
	case 64:
		goto u
	case 65:
		goto v
	default:
	}
	if q == 128 {
		goto w
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	ai = Fn14268(m, l2, 9228964, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	switch an {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
f:
	A = 1
	B = h + A
	if l1 == 0 {
		goto z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = aU
A:
	if B < C {
		h = B
		goto l
	}
	k = A
c:
	m.G0 = b + 96
	return k
j:
	t = -1
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l3
	O = Fn14268(m, l2, 9166231, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = l
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	L = Fn14268(m, l2, 9177096, b - -64)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		i = l
		goto h
	}
a:
	return 0
w:
	ak = Fn14245(m, l2, 9245682)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
v:
	ag = Fn14245(m, l2, 9243833)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
u:
	ae = Fn14245(m, l2, 9244943)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
t:
	ac = Fn14245(m, l2, 9235755)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
r:
	aa = Fn14245(m, l2, 9244951)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
q:
	Y = Fn14245(m, l2, 9229230)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
p:
	W = Fn14245(m, l2, 9229251)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
o:
	U = Fn14245(m, l2, 9229264)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
y:
	aq = Fn14245(m, l2, 9337538)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if f == 0 {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	v = at
C:
	if v <= 0 {
		goto f
	}
	j = 0
D:
	n = 0
	if f == n {
		e = n
		goto g
	}
	if j < 0 {
		e = n
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if au <= j {
		e = n
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av+j<<2)))
	e = aw
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3 + 2
	ax = Fn14268(m, l2, 8558177, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	switch az {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
i:
	y = j + 1
	if f == 0 {
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	z = aT
H:
	if y < z {
		j = y
		goto D
	}
	goto f
x:
	ao = Fn14245(m, l2, 9304473)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
B:
	v = -1
	goto C
F:
	r = 0
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = Fn16620(m, l2, i, r, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		k = r
		goto c
	}
	aL = Fn14245(m, l2, 9225772)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aP = Fn16620(m, l2, i, 255, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		k = r
		goto c
	}
	aR = Fn14245(m, l2, 9355080)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto i
E:
	w = 0
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = Fn16620(m, l2, i, w, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		k = w
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD<<3 - aE&7
	aF = Fn14268(m, l2, 9324798, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto i
G:
	z = -1
	goto H
z:
	C = -1
	goto A
}
func Fn16703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, C, b, d, D, E, p, g, i, F, G, H, c, n, I, J int32
	var K, L, q, N, O, P, Q, R, e, S, f, T, r, U, j, V int32
	var W, X, k, Y, Z, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, t, ao, u, o, ap, aq, v, ar, as, at, w, au int32
	var av, x, aw, l, ax, ay, az, y, aA, aB, z, aC, aD, aE, aF, A int32
	var aG, aH, aI, B, aJ int32
	h = 0
	C = m.G0
	b = C - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	d = Fn16796(m, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	p = E
h:
	if 0 < p {
		goto i
	}
j:
	Fn14959(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn14960(m, 8982092, 291, 8729798)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 34, 154, v, v)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn14046(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn14084(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn14084(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn16707(m, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	B = A
k:
	Fn16460(m, d, 9587)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.G0 = b + 112
	return B
l:
	as = Fn16077(m, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as&-3 != 665 {
		goto e
	}
	if w == 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn14960(m, 8982092, 297, 8729798)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 34, 159, x, x)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		goto b
	}
a:
	return 0
g:
	p = -1
	goto h
i:
	g = h
m:
	i = 0
	if d == i {
		c = i
		goto c
	}
	if g < 0 {
		c = i
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F <= g {
		c = i
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G+g<<2)))
	c = H
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n != 0 {
		goto n
	}
o:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8982092, 259, 8729798)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 34, 153, q, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = 9157243
	Fn14957(m, 6, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
p:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o != 0 {
		goto l
	}
	goto j
f:
	t = g + 1
	if d == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	u = ao
r:
	if t < u {
		g = t
		goto m
	}
	goto p
s:
	ai = Fn16704(m, c, b+108, b+104, b+100)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+84))) = am
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 9157243
	Fn14957(m, 6, b - -64)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
t:
	e = Fn16537(m, l1, n+1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if e != 0 {
		goto u
	}
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8982092, 269, 8729798)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 34, 135, s, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9157243
	Fn14957(m, 6, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if I == 64 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J != 0 {
		goto s
	}
	goto o
u:
	f = 0
v:
	if e == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	r = T
x:
	if r <= f {
		goto y
	}
	j = 0
	if e == j {
		k = j
		goto d
	}
	if f < 0 {
		k = j
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if V <= f {
		k = j
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W+f<<2)))
	k = X
d:
	Y = Fn16704(m, k, b+108, b+104, b+100)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		f = f + 1
		goto v
	}
	Fn16538(m, l1, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
w:
	r = -1
	goto x
y:
	Fn16538(m, l1, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto f
q:
	u = -1
	goto r
e:
	l = Fn14131(m, 23558888)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if l != 0 {
		aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
		*(*int32)(unsafe.Add(a, uint32(l))) = aB
		z = *(*int32)(unsafe.Add(a, uint32(l)+4))
		*(*int32)(unsafe.Add(a, uint32(z)+4)) = w
		*(*int32)(unsafe.Add(a, uint32(z))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
		B = l
		goto k
	}
	Fn14959(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn14960(m, 8982092, 303, 8729798)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 34, 524301, y, y)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, aj, c, j, ak, k, bj, al, s, bk, am, bl, bm, bn, an int32
	var bo, ao, A, bp, d, B, l, n, ap, aq, t, C, D, o, ar, as int32
	var at, E, F, au, e, G, H, av, aw, I, ax, J, ay, K, az, L int32
	var aA, aB, aC, aD, aE, bq, br, aF, aG, N, bs, aH, bt, f, O, g int32
	var P, aI, Q, R, bu, p, aJ, aK, aL, aM, S, T, aN, u, aO, U int32
	var aP, V, aQ, W, aR, aS, aT, X, Y, aU, Z, aV, aW, aa, aX, aY int32
	var aZ, ab, bv, bw, ac, ad, a0, v, bx, a1, by, ae, a2, a3, af, a4 int32
	var a5, a6, a7, a8, q, a9, bz, bA, bB, r, w, ag, ba, x, bC, h int32
	var ah, ai, bD, i, y, bE, bb, bc, bd, bF, z, bG, bH, be int32
	var bI, bJ, bf, bg, bh int64
	bi = m.G0
	b = bi - 32
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	j = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	ak = c + j
	k = Fn15743(m, ak+j*c, 1024, 8972953, 333)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	al = 10
	s = k + j<<(uint(al)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s + c<<(uint(al)%32)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = 16
	bl = Fn17663(m, l1, bk, l0+am, b+am)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	an = bn << 10
	if an != 0 {
		goto e
	}
f:
	if c != 0 {
		goto g
	}
h:
	Fn17671(m, b+16, b+8, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if br == 0 {
		goto i
	}
	aF = 0
	aG = aF
	N = aF
j:
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = bs + N
	bt = m.G0
	f = bt - 16
	O = 256
	g = 1
k:
	P = int32(uint32(O) >> 1)
	if P != 0 {
		goto l
	}
	X = g << 1
m:
	if X < 256 {
		O = P
		g = X
		goto k
	}
	Y = 0
n:
	aU = aH + Y
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(aU))))
	Z = base.I32_wrap_i64(int64(uint64(bh*8395782&4294967294*8380417+bh*41978) >> 32))
	aV = Z - 8380417
	aW = -1
	aa = aV & (Z ^ aW) >> 31
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	aX = aa ^ aW
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV&aX | Z&aa
	aY = Y + 4
	if aY != 1024 {
		Y = aY
		goto n
	}
	aZ = aG + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aZ) < uint32(ab) {
		aG = aZ
		N = N + 1024
		goto j
	}
	if ab == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = bv
	ad = bw
	a0 = 0
p:
	v = 0
q:
	bx = *(*int32)(unsafe.Add(a, uint32(v+ac)))
	a1 = v + ad
	by = *(*int32)(unsafe.Add(a, uint32(a1)))
	ae = bx + by
	a2 = ae - 8380417
	a3 = -1
	af = a2 & (ae ^ a3) >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	a4 = af ^ a3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a4&a2 | ae&af
	a5 = v + 4
	if a5 != 1024 {
		v = a5
		goto q
	}
	a6 = 1024
	a7 = a0 + 1
	if a7 != ab {
		ac = ac + a6
		ad = ad + a6
		a0 = a7
		goto p
	}
	a8 = 0
	q = a8
	a9 = a8
r:
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	bB = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = 0
s:
	w = r + (bA + q)
	ag = *(*int32)(unsafe.Add(a, uint32(bz+q+r)))
	*(*int32)(unsafe.Add(a, uint32(w))) = int32(uint32(ag) >> 13)
	ba = bB + q + r
	x = ag & 8191
	*(*int32)(unsafe.Add(a, uint32(ba))) = x
	bC = m.G0
	h = bC - 16
	ah = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ah
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ai
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 4096 < uint32(x) {
		goto t
	}
	i = ai
u:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	y = i ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(ba))) = y&x | i&(ai&(ag|-8192)|ah&(x+8372225))
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(w))) = bE&y | i&(bD+1)
	bb = r + 4
	if bb != 1024 {
		r = bb
		goto s
	}
	bc = 1
	bd = a9 + bc
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(bd) < uint32(bF) {
		q = q + 1024
		a9 = bd
		goto r
	}
	z = bc
b:
	Fn15844(m, k, ak<<10)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn15841(m, k, 8972953, 365)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	be = z
v:
	m.G0 = b + 32
	return be
a:
	return 0
c:
	be = 0
	goto v
d:
	z = 0
	goto b
e:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	base.MemoryCopy(m, s, bo, an)
	goto f
g:
	ao = 0
	A = s
w:
	bp = m.G0
	d = bp - 16
	B = 256
	l = 1
x:
	n = int32(uint32(B) >> 1)
	if 0 < l {
		goto y
	}
z:
	aD = l << 1
	if aD < 256 {
		B = n
		l = aD
		goto x
	}
	aE = ao + 1
	if uint32(aE) < uint32(c) {
		ao = aE
		A = A + 1024
		goto w
	}
	goto h
y:
	ap = 2
	aq = 0
	t = aq
	C = A
	D = aq
A:
	if n != 0 {
		goto B
	}
C:
	aC = D + 1
	if aC != l {
		t = t + B&510
		C = C + n<<3
		D = aC
		goto A
	}
	goto z
B:
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(l<<(uint(ap)%32)+23641312+D<<2))))
	o = C
	ar = t
D:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	at = o + n<<(uint(ap)%32)
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(at))))
	bf = bJ * bI
	E = base.I32_wrap_i64(int64(uint64(bf*4236238847&4294967295*8380417+bf) >> 32))
	F = 8380417
	au = E - F
	e = -1
	G = 31
	H = au & (E ^ e) >> (uint(G) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	av = H ^ e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av
	aw = au&av | E&H
	I = as + aw
	ax = I - F
	J = ax & (I ^ e) >> (uint(G) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	ay = J ^ e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(o))) = ay&ax | I&J
	K = as - aw
	az = K + F
	L = K & (az ^ e) >> (uint(G) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	aA = L ^ e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(at))) = aA&K | az&L
	aB = ar + 1
	if uint32(aB) < uint32(n+t) {
		o = o + 4
		ar = aB
		goto D
	}
	goto C
i:
	z = 1
	goto b
l:
	aI = 2
	Q = 0
	R = aH
E:
	bu = *(*int32)(unsafe.Add(a, uint32(O&510<<(uint(aI)%32)+23641312+(Q^-1)<<2)))
	p = R
	aJ = g
F:
	aK = p + g<<(uint(aI)%32)
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	S = aL + aM
	T = 8380417
	aN = S - T
	u = -1
	aO = 31
	U = aN & (S ^ u) >> (uint(aO) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	aP = U ^ u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(p))) = aP&aN | S&U
	bg = base.I64_extend_i32_u(aM-aL+T) * base.I64_extend_i32_u(8380417-bu)
	V = base.I32_wrap_i64(int64(uint64(bg*4236238847&4294967295*8380417+bg) >> 32))
	aQ = V - T
	W = aQ & (V ^ u) >> (uint(aO) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	aR = W ^ u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(aK))) = aR&aQ | V&W
	aS = aJ - 1
	if aS != 0 {
		p = p + 4
		aJ = aS
		goto F
	}
	aT = Q + 1
	if aT != P {
		Q = aT
		R = R + g<<3
		goto E
	}
	X = g << 1
	goto m
o:
	z = 1
	goto b
t:
	i = ah
	goto u
}
func Fn19318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, N, b, n, O, P, Q, R, S, T, w, c, U, V, W, X int32
	var o, Y, Z, aa, ab, i, ac, ad, x, y, ae, af, z, ag, ah, ai int32
	var A, aj, ak, al, am, an, ao, ap, aq, ar, as, B, C, at, au, p int32
	var d, e, av, aw, ax, ay, az, aA, j, aB, aC, aD, q, aE, f, r int32
	var D, E, F, s, aF, aG, aH, aI, t, u, aJ, v, G, k, H, I int32
	var J, l, K, L, aK, aL, aM, g int32
	_ = aL
	h = 0
	N = m.G0
	b = N - 96
	m.G0 = b
	n = 1
	if l1 == h {
		g = n
		goto c
	}
	O = Fn27955(m, l1)
	a = m.M
	if 50 <= uint32(O) {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = T
l:
	c = Fn15034(m, S, l1, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	o = Fn15111(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if o <= 0 {
		goto n
	}
	i = Fn19230(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = 1
	y = int32(uint32(ad)>>(uint(x)%32)) & x
p:
	if y != 0 {
		goto q
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ah&2 == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	Fn15016(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	Fn15012(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = B
	if i == B {
		goto d
	}
	C = l0 + 17
	at = Fn15875(m, b+68, C, 256)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto g
	}
	p = b + 68
	switch i - 672 {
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
	switch i - 1096 {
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
	if i != 64 {
		j = h
		goto e
	}
	d = 9
	e = 23759689
b:
	av = Fn18672(m, p)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		j = h
		goto e
	}
	ax = Fn18667(m, p, -1, e, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		j = h
		goto e
	}
	az = Fn18673(m, p)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	j = base.B2i32(az != 0)
e:
	if j == 0 {
		goto g
	}
	aB = Fn15880(m, b+68)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto A
	}
g:
	Fn15888(m, b+68)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = 0
	G = l0 + 280
	k = 0
B:
	H = G + k
	I = l1 + k
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J == 0 {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(J)
	l = k + 1
	if 49 != l {
		k = l
		goto B
	}
	K = G + l
	L = l1 + l
D:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aK)
	aL = Fn27955(m, L)
	a = m.M
	g = n
c:
	m.G0 = b + 96
	return g
j:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8983363, 208, 8885017)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn14961(m, 57, 122, 8735992, b)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		g = 0
		goto c
	}
a:
	return 0
k:
	w = l2
	goto l
m:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8983363, 216, 8885017)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn14961(m, 57, 122, 8931784, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	goto c
f:
	Fn15012(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = 0
	goto c
n:
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8983363, 222, 8885017)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn14961(m, 57, 122, 8956727, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto f
o:
	y = 0
	goto p
q:
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8983363, 236, 8885017)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 57, 183, z, z)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto f
r:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if ai == 0 {
		goto h
	}
	A = l0 + 280
	aj = Fn15101(m, c, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8983363, 258, 8885017)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	Fn14961(m, 57, 174, 8569395, b+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto f
h:
	Fn15012(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	g = n
	goto c
A:
	q = l0 + 276
	if q == 0 {
		goto E
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+68)+12))
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
E:
	f = b + 68
	r = 0
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if D == r {
		goto F
	}
	s = D
G:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if aF&1 != 0 {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = s + aI
i:
	u = t
I:
	Fn15888(m, b+68)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if v == 0 {
		goto d
	}
	if v == 0 {
		goto d
	}
	base.MemoryCopy(m, C, u, v)
	goto d
z:
	d = 11
	e = 23759771
	goto b
y:
	d = 11
	e = 23759760
	goto b
x:
	d = 11
	e = 23759749
	goto b
w:
	d = 11
	e = 23759738
	goto b
u:
	d = 10
	e = 23759728
	goto b
t:
	d = 10
	e = 23759718
	goto b
s:
	d = 10
	e = 23759708
	goto b
v:
	d = 10
	e = 23759698
	goto b
F:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E == 0 {
		t = r
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		t = r
		goto i
	}
	s = F
	goto G
H:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = s + aG - aH
	goto I
C:
	K = H
	L = I
	goto D
}
func Fn19449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, b, A, B, C, D, n, E, o, F, G, H, I, i, J int32
	var p, K, q, L, N, O, r, P, d, Q, R, s, t, h, S, T int32
	var j, U, V, W, X, Y, Z, aa, ab, ac, ad, u, ae, af, ag, k int32
	var ah, ai, aj, v, ak, al, am, an, ao, w, ap, aq, ar, as, at, x int32
	var au, av, aw, ax, ay, az, aA, y, aB, aC, aD, aE, aF, z, aG, aH int32
	var aI, l, aJ, aK, g, c int32
	e = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	if l1 == e {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n != 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = Fn14336(m, az)
	a = m.M
	y = base.I32_div_s(aA+7, int32(8))
	if uint32(l3) < uint32(y) {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	z = Fn16374(m, l5, l4, l1, aE, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if 0 <= z {
		g = z
		goto c
	}
	Fn14959(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn14960(m, 8983269, 1036, 8596473)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 57, 524292, l, l)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = l
b:
	m.G0 = b - -64
	return c
e:
	c = 1
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = Fn14336(m, B)
	a = m.M
	D = base.I32_div_s(C+7, int32(8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	goto e
i:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = aK
	goto c
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	switch E - 1 {
	case 0:
		goto j
	default:
	case 4:
		goto k
	}
	Fn14959(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn14960(m, 8983269, 1014, 8596473)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14961(m, 57, 168, 8896404, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = e
	goto b
j:
	k = Fn15111(m, n)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if k <= 0 {
		goto l
	}
	if uint32(l3) < uint32(k) {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = Fn19434(m, ao, w, w, l1, f+-4, l4, l5, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 < aq {
		goto i
	}
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8983269, 1007, 8596473)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 57, 524292, x, x)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	c = 0
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if o == 0 {
		goto n
	}
	p = o
o:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = Fn16374(m, l5, l4, p, K, 5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q <= 0 {
		goto p
	}
	d = q - 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d+Q))))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch s - 672 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if s != 64 {
		goto t
	}
	t = 51
u:
	h = t
d:
	if R != h {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = Fn15111(m, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != d {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if l1 == u {
		g = d
		goto c
	}
	if uint32(l3) < uint32(d) {
		goto x
	}
	if d == 0 {
		g = d
		goto c
	}
	base.MemoryCopy(m, l1, u, d)
	g = d
	goto c
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = Fn14336(m, G)
	a = m.M
	I = base.I32_div_s(H+7, int32(8))
	i = Fn15838(m, I, 8983269, 625)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = i
	if i == 0 {
		c = e
		goto b
	}
	p = i
	goto o
a:
	return 0
p:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8983269, 963, 8596473)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 57, 524292, r, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = e
	goto b
s:
	h = 53
	goto d
r:
	h = 54
	goto d
q:
	h = 52
	goto d
t:
	t = -1
	goto u
v:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8983269, 968, 8596473)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 173, j, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = j
	goto b
w:
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8983269, 972, 8596473)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = Fn15111(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn14961(m, 57, 166, 8953555, f+-32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = 0
	goto b
x:
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8983269, 981, 8596473)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	Fn14961(m, 57, 106, 8957630, f+-48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = 0
	goto b
l:
	Fn14959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn14960(m, 8983269, 995, 8596473)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 57, 166, v, v)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = 0
	goto b
m:
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8983269, 999, 8596473)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	Fn14961(m, 57, 106, 8957630, f+-16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = 0
	goto b
h:
	Fn14959(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14960(m, 8983269, 1022, 8596473)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn14961(m, 57, 106, 8957630, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = e
	goto b
}
func Fn20573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, ad, i, f, F, G, H, I, n, o, j, b, ae, J, af, p int32
	var q, r, K, ag, ah, ai, L, aj, ak, N, O, P, g, al, Q, s int32
	var R, am, t, u, S, c, d, v, w, T, U, x, an, y, ao, z int32
	var A, B, V, ap, aq, W, X, Y, k, C, ar, D, as, l, at, au int32
	var av, aw, e, Z, aa, ab, E, ac int32
	_ = ar
	h = l2
	ad = m.G0
	i = ad - 16
	m.G0 = i
	f = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+28))
	I = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if I != 0 {
		goto k
	}
	g = f
l:
	if g == 0 {
		goto g
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F)+34)))
	if al&4 != 0 {
		goto d
	}
	if f == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if Q != 0 {
		goto m
	}
n:
	if g == f {
		goto g
	}
	t = g
o:
	u = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if u != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = 0
d:
	if h == 129 {
		goto r
	}
	S = 9105135
s:
	c = g
	d = 0
t:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h != v {
		goto b
	}
	if l3 == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if w == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	if T <= 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if U <= 0 {
		goto b
	}
	x = 0
u:
	an = *(*int32)(unsafe.Add(a, uint32(l3+x<<4)+12))
	y = 0
v:
	ao = *(*int32)(unsafe.Add(a, uint32(w+4+y<<2)))
	z = ao
	A = an
w:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B == V {
		goto x
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[91]))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[91]))))
	if ap != aq {
		goto y
	}
z:
	W = 1
	z = z + W
	A = A + W
	goto w
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	o = I
	j = f
A:
	b = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ae != n {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if J == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = J
	q = af
B:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if r == K {
		goto C
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[91]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[91]))))
	if ah != ai {
		goto c
	}
D:
	L = 1
	p = p + L
	q = q + L
	goto B
E:
	g = N
	goto l
h:
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if P != 0 {
		o = P
		j = O
		goto A
	}
	goto E
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	N = b
	O = b
	goto h
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aj != 151 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	goto f
C:
	if r != 0 {
		goto D
	}
	if n != H {
		goto f
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ag != 0 {
		goto f
	}
	goto c
F:
	N = j
	O = j
	goto h
i:
	if l4 != 0 {
		goto G
	}
H:
	m.G0 = i + 16
	if E != 0 {
		goto I
	}
	ac = 0
J:
	return ac
g:
	aa = 0
	ab = aa
	E = aa
	goto i
m:
	s = 0
K:
	R = s + 16
	am = *(*int32)(unsafe.Add(a, uint32(s+(G+12))))
	if am != Q {
		s = R
		goto K
	}
	if R == 32 {
		goto d
	}
	goto n
p:
	if u != f {
		t = u
		goto o
	}
	goto q
r:
	S = 9104188
	goto s
L:
	ab = g
	E = e
	goto i
a:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Z != 0 {
		c = Z
		d = e
		goto t
	}
	goto L
e:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	e = d | aw
	goto a
b:
	if v == 151 {
		goto M
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if at == 0 {
		e = d
		goto a
	}
	if h != 130 {
		e = d
		goto a
	}
	if v != 128 {
		e = d
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if au != 0 {
		e = d
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	e = d | av
	goto a
N:
	Y = x + 1
	if Y != T {
		x = Y
		goto u
	}
	goto b
y:
	X = y + 1
	if X != U {
		y = X
		goto v
	}
	goto N
x:
	if B != 0 {
		goto z
	}
	goto e
M:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(h)
	k = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	ar = base.B2i32(C != k)
	if C != k {
		goto O
	}
	D = k
P:
	if C != k {
		l = D
		goto j
	}
	if h == 128 {
		l = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	Fn19917(m, l0, 8548181, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto Q
	}
	l = 1
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(l)
	e = l | d
	goto a
O:
	D = 2
	goto P
Q:
	return 0
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = E
	goto H
I:
	ac = ab
	goto J
}
func Fn20578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, j, W, t, X, Y, Z, aa, h, E, ab, k, c, u, i, ac int32
	var ad, ae, af, ag, ah, ai, F, G, l, aj, v, H, I, ak, w, x int32
	var al, J, d, K, y, n, e, L, N, am, o, p, q, an, ao, ap int32
	var z, A, O, P, B, Q, R, aq, S, T, U, r, ar, as, s, f int32
	var g, C, at, au, av, aw, b, D, ax int32
	_, _ = Y, au
	V = m.G0
	j = V - 16
	m.G0 = j
	if 0 <= l3 {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if X <= t {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = t + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h = aa + t*20
	E = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(h))) = 137
a:
	m.G0 = j + 16
	return
j:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if ab == 1 {
		f = l3
		g = 178
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = k + l3*12
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if u&32 != 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if F&128 != 0 {
		goto l
	}
	d = base.I32_extend16_s(l3)
	if d < 0 {
		s = d
		goto d
	}
	if F&32 == 0 {
		s = d
		goto d
	}
	if l3&65535 == 0 {
		goto m
	}
	K = 3
	y = l3 & K
	n = 0
	if uint32(K) <= uint32(d-1) {
		goto n
	}
	O = n
	P = n
o:
	B = P*12 + k + 10
	Q = O
	R = y
p:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	S = 1
	T = int32(uint32(aq^-1)>>5)&S + Q
	U = R - S
	if U != 0 {
		B = B + 12
		Q = T
		R = U
		goto p
	}
	r = T
e:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k+d*12)+10)))
	if ar&32 == 0 {
		goto q
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+36)))
	s = as + (l3 - r)
d:
	f = base.I32_extend16_s(s)
	g = 96
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if at <= C {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = C + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = aw + C*20
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(D)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(D)
f:
	Fn20616(m, l0, l1, l3, l4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	goto a
g:
	W = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if l3 != W {
		goto j
	}
	goto h
i:
	Y = Fn20060(m, l0, 137, l2, l4, 0)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto a
	}
c:
	return
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u&256 != 0 {
		goto s
	}
	ae = u | 256
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = l2 + 1
	Fn20638(m, i, l1, c, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = af
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	ai = ah & 65279
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(ai)
	goto a
s:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	Fn19917(m, i, 9278275, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	goto a
l:
	G = l1 + 8
t:
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l)+55)))
	if aj&3 != 2 {
		G = l + 20
		goto t
	}
	v = 96
	H = -1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l)+52)))
	if I == 0 {
		f = H
		g = v
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	w = ak
	x = 0
u:
	al = int32(*(*int16)(unsafe.Add(a, uint32(w))))
	if al == base.I32_extend16_s(l3) {
		goto v
	}
	J = x + 1
	if I != J {
		w = w + 2
		x = J
		goto u
	}
	f = H
	g = v
	goto b
v:
	f = x
	g = v
	goto b
m:
	r = 0
	goto e
n:
	e = k + 46
	L = n
	N = n
w:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(e-36))))
	o = -1
	p = 5
	q = 1
	an = int32(*(*uint16)(unsafe.Add(a, uint32(e-24))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(e-12))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	z = int32(uint32(am^o)>>(uint(p)%32))&q + L + int32(uint32(an^o)>>(uint(p)%32))&q + int32(uint32(ao^o)>>(uint(p)%32))&q + int32(uint32(ap^o)>>(uint(p)%32))&q
	A = N + 4
	if d-y != A {
		e = e + 48
		L = z
		N = A
		goto w
	}
	if y == 0 {
		r = z
		goto e
	}
	O = z
	P = A
	goto o
q:
	s = r
	goto d
r:
	au = Fn20060(m, l0, g, l2, f, l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn21054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, P, Q, z, A, R, S, T, U, B, V, W, X, j, Y, Z int32
	var aa, ab, ac, q, ad, ae, af, r, ag, ah, C, ai, c, s, d, e int32
	var D, t, k, l, u, E, aj, ak, n, v, F, al, am, G, an, w int32
	var H, ao, I, x, y, J, f, g, h, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, o, p, i, az int32
	var K, L, N, O int64
	_, _, _ = ae, at, av
	b = 0
	P = m.G0
	m.G0 = P - 32
	Q = m.G0
	if Q < b {
		goto k
	}
	z = 1
	if l2&z != 0 {
		o = z
		p = b
		goto d
	}
	A = 7
	R = Fn19861(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		o = A
		p = b
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[92]))
	if T != 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, _consts[93]))
	C = m.T0[ah].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if C == 0 {
		o = A
		p = b
		goto d
	}
	c = C
f:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	if l2 <= 0 {
		goto g
	}
	s = b
	d = 1
	e = b
m:
	D = l1 + s<<2
	t = *(*int32)(unsafe.Add(a, uint32(D)))
	if t == 0 {
		f = b
		g = d
		h = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(D)+4))
	l = 0
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l+t))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[94]))))
	if u == E {
		goto o
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[91]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[91]))))
	if aj == ak {
		goto h
	}
	n = 0
p:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n+t))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[95]))))
	if v == F {
		goto q
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[91]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[91]))))
	if al == am {
		goto i
	}
	f = b
	g = d
	h = e
b:
	if h != 0 {
		goto r
	}
	if f != 0 {
		goto g
	}
s:
	ap = *(*int32)(unsafe.Add(a, _consts[92]))
	if ap != 0 {
		goto t
	}
u:
	ax = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[ax].(func(*base.Module, int32))(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	o = 1
	p = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	i = o
c:
	az = m.G0
	m.G0 = az + 32
	return i
k:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	i = 0
	goto c
a:
	return 0
l:
	U = *(*int32)(unsafe.Add(a, _consts[97]))
	B = m.T0[U].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(W) <= 7 {
		goto v
	}
w:
	K = *(*int64)(unsafe.Add(a, _consts[99]))
	if K <= 0 {
		goto e
	}
	L = base.I64_extend_i32_s(B)
	N = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if K-L <= N {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 0
e:
	X = *(*int32)(unsafe.Add(a, _consts[93]))
	j = m.T0[X].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if j == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, _consts[102]))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[100]))
	q = aa + ac
	*(*int32)(unsafe.Add(a, _consts[100])) = q
	ad = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(ad) < uint32(q) {
		goto z
	}
A:
	ae = 25702052
	af = *(*int32)(unsafe.Add(a, _consts[104]))
	r = af + 1
	*(*int32)(unsafe.Add(a, _consts[104])) = r
	ag = *(*int32)(unsafe.Add(a, _consts[105]))
	if uint32(r) <= uint32(ag) {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = r
	c = j
	goto f
v:
	*(*int32)(unsafe.Add(a, _consts[98])) = 8
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[101])) = 1
	O = *(*int64)(unsafe.Add(a, _consts[106]))
	if O == 0 {
		goto e
	}
	if N < O-L {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	i = 7
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	i = 7
	goto c
z:
	*(*int32)(unsafe.Add(a, _consts[103])) = q
	goto A
h:
	l = l + 1
	goto n
j:
	J = s + 2
	if J < l2 {
		s = J
		d = x
		e = y
		goto m
	}
	f = 1
	g = x
	h = y
	goto b
B:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if H&254 != 48 {
		goto C
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ao != 0 {
		goto D
	}
	I = base.B2i32(H == 48)
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	x = I
	y = e
	goto j
o:
	if u == 0 {
		goto B
	}
	goto h
i:
	n = n + 1
	goto p
E:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 2 < uint32((G-48)&255) {
		goto F
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if an != 0 {
		goto G
	}
	if G&255 != 48 {
		goto H
	}
	w = 0
I:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	x = d
	y = w
	goto j
q:
	if v == 0 {
		goto E
	}
	goto i
F:
	f = b
	g = d
	h = e
	goto b
G:
	f = b
	g = d
	h = e
	goto b
H:
	w = 2
	goto I
C:
	f = b
	g = d
	h = e
	goto b
D:
	f = b
	g = d
	h = e
	goto b
r:
	if f&g == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	i = 0
	goto c
t:
	aq = *(*int32)(unsafe.Add(a, _consts[102]))
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 25702016
	au = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = au - ar
	av = 25702052
	aw = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = aw - 1
	goto u
}
func Fn21068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, A, R, b, d, B, C, S, f, D, T, U, c, V, p, i int32
	var E, j, q, r, k, F, W, G, s, H, I, t, X, J, Y, K int32
	var Z, u, L, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, l, al int32
	var am, an, ao, ap, aq, ar, as, at, au, N, n, av, aw, v, ax, ay int32
	var az, O, aA, aB, P, g, w, aC, aD, aE, e, aF, x, Q, o, aG int32
	var aH, aI, aJ, aK, y int32
	var h int64
	_, _ = ap, ar
	z = l3
	A = 0
	R = m.G0
	b = R - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if C < A {
		goto k
	}
	f = C
l:
	D = 7
	T = Fn19861(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		n = D
		goto b
	}
	c = Fn19863(m, base.I64_extend_i32_s(f)+1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == 0 {
		n = D
		goto b
	}
	if f != 0 {
		goto m
	}
n:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(f+c))) = uint8(p)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch i - 34 {
	case 0, 5:
		goto d
	case 1, 2, 3, 4:
		goto e
	default:
	}
	switch i - 91 {
	case 0, 5:
		goto d
	default:
	}
e:
	J = Fn27955(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if Y == 0 {
		goto o
	}
p:
	if z != 0 {
		goto q
	}
	u = 1
r:
	L = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if L != 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+76))
	af = *(*int32)(unsafe.Add(a, uint32(d)+100))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+104))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, ae, b+4, u, c, J, af, ag, 14168)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	l = aj
f:
	al = *(*int32)(unsafe.Add(a, _consts[92]))
	if al != 0 {
		goto t
	}
u:
	at = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[at].(func(*base.Module, int32))(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N == 0 {
		goto v
	}
	n = N
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn21058(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
g:
	m.G0 = b + 16
	return y
k:
	S = Fn27955(m, B)
	a = m.M
	f = S
	goto l
v:
	if l1 == 0 {
		goto w
	}
x:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Q == 0 {
		o = g
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(g+Q*24-4))) = uint8(z)
	o = g
c:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(aG+aH<<2-4))) = o
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = aI
	goto g
a:
	return 0
m:
	base.MemoryCopy(m, c, B, f)
	goto n
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if E == 0 {
		t = p
		goto h
	}
	if i == 91 {
		goto z
	}
	j = i
A:
	q = E
	r = 1
	k = p
B:
	F = r + 1
	if j != q&255 {
		goto C
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c+F))))
	if W != j {
		t = k
		goto h
	}
	G = j
	s = r + 2
D:
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(G)
	H = k + 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s+c))))
	if I != 0 {
		q = I
		r = s
		k = H
		goto B
	}
	t = H
h:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(X)
	goto e
z:
	j = 93
	goto A
C:
	G = q
	s = F
	goto D
o:
	K = Fn21022(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if K != 0 {
		l = K
		goto f
	}
	goto p
q:
	u = 3
	goto r
s:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+76))
	ab = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, aa, b+4, u, c, J, 14168)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = ac
	goto f
t:
	am = *(*int32)(unsafe.Add(a, _consts[102]))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 25702016
	aq = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = aq - an
	ar = 25702052
	as = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = as - 1
	goto u
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn21058(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	y = 0
	goto g
w:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v&7 != 0 {
		goto E
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = Fn19861(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto i
	}
	O = Fn19865(m, ax, base.I64_extend_i32_u(v<<2+32))
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if O == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = aB
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P + 1
	goto x
E:
	P = v
	goto F
y:
	w = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aC == w {
		goto G
	}
	x = w
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	o = x
	goto c
G:
	aD = Fn19861(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto I
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	o = w
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	x = e
	goto H
I:
	e = Fn19863(m, 44)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if e != 0 {
		goto J
	}
	goto j
	goto j
}
func Fn21141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, aY, h, aZ, V, B, W, X, Y, d, C, Z, aa, ab, D, ac int32
	var i, ad, p, ae, E, af, ag, F, q, ah, ai, aj, ak, al, am, a0 int32
	var an, e, a1, r, j, ao, ap, aq, G, a2, ar, H, as, a3, a4, at int32
	var a5, I, s, t, k, au, av, u, v, a6, c, J, a7, K, aw, a8 int32
	var a9, ax, ba, w, b, ay, L, az, aA, aB, f, N, aC, aD, aE, O int32
	var aF, l, aG, x, aH, P, aI, aJ, Q, y, aK, aL, aM, aN, aO, aP int32
	var bb, aQ, g, bc, R, S, aR, n, aS, aT, T, aU, bd, aV, U, aW int32
	var be, bf, aX, bg, o, z int32
	A = 0
	aY = m.G0
	h = aY - 16
	m.G0 = h
	if A < l3 {
		goto j
	}
k:
	m.G0 = h + 16
	return
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ != 2 {
		I = A
		goto e
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	B = V & 255
	if 0 <= V {
		goto l
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(l2)+1)))
	X = W & 255
	if 0 <= W {
		goto m
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(l2)+2)))
	if 0 <= Y {
		goto n
	}
	d = h + 8
	C = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if 0 <= C {
		goto o
	}
	Z = 255
	aa = C & Z
	ab = int32(*(*int8)(unsafe.Add(a, uint32(l2)+1)))
	D = ab & Z
	if 0 <= ab {
		goto p
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l2)+2)))
	i = (ac&127 | aa<<14) & 2080895
	if 0 <= ac {
		goto q
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(l2)+3)))
	p = (D<<14 | ad&127) & 2080895
	if 0 <= ad {
		goto r
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	E = ae | i<<14
	af = base.I32_extend8_s(ae)
	if 0 <= af {
		goto s
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l2)+5)))
	F = ag&255 | p<<14
	q = p | i<<7
	if 0 <= ag {
		goto t
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(l2)+6)))
	ai = ah&255 | E<<14
	if 0 <= ah {
		goto u
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l2)+7)))
	al = ak&255 | F<<14
	am = ai & 2080895
	if 0 <= ak {
		goto v
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	an = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(al<<8&532709120|(a0|am<<(uint(an)%32))) | base.I64_extend_i32_u(int32(uint32(af)>>3)&an|q<<4)<<32
	e = 9
a:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = a1 & 2147483647
	j = e
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap <= 0 {
		goto f
	}
	aq = ap
	G = ao + 4
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if r != a2 {
		goto x
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(as)))
	a4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*uint8)(unsafe.Add(a, uint32(a3+a4))) = uint8(H)
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = a5 + H
	I = j
e:
	s = I
	t = A
y:
	if l3 <= s {
		goto z
	}
	k = s
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k+l2))))
	av = base.B2i32(au == 1)
	if au == 1 {
		c = k
		J = av
		goto g
	}
	u = k
B:
	v = u + 1
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(l2+u))))
	if 0 <= a6 {
		goto C
	}
	if u < k+8 {
		u = v
		goto B
	}
C:
	if v < l3 {
		k = v
		goto A
	}
	c = v
	J = av
g:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a7 != 0 {
		goto D
	}
E:
	if J == 0 {
		goto F
	}
	w = c + 1
	if l3 <= w {
		goto G
	}
	b = l2 + w
	ay = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	L = ay & 255
	if 0 <= ay {
		goto H
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	aA = az & 255
	if 0 <= az {
		goto I
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if 0 <= aB {
		goto J
	}
	f = h + 8
	N = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= N {
		goto K
	}
	aC = 255
	aD = N & aC
	aE = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	O = aE & aC
	if 0 <= aE {
		goto L
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	l = (aF&127 | aD<<14) & 2080895
	if 0 <= aF {
		goto M
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	x = (O<<14 | aG&127) & 2080895
	if 0 <= aG {
		goto N
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	P = aH | l<<14
	aI = base.I32_extend8_s(aH)
	if 0 <= aI {
		goto O
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	Q = aJ&255 | x<<14
	y = x | l<<7
	if 0 <= aJ {
		goto P
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	aL = aK&255 | P<<14
	if 0 <= aK {
		goto Q
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	aO = aN&255 | Q<<14
	aP = aL & 2080895
	if 0 <= aN {
		goto R
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aQ = 15
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(aO<<8&532709120|(bb|aP<<(uint(aQ)%32))) | base.I64_extend_i32_u(int32(uint32(aI)>>3)&aQ|y<<4)<<32
	g = 9
b:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = g
	S = bc & 2147483647
h:
	aR = S
	n = R + w
S:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT <= 0 {
		goto i
	}
	T = aS + 4
	aU = aT
T:
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if aR != bd {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	U = n - c
	if U != 0 {
		goto V
	}
W:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bg + U
	o = n
	z = n
d:
	if o < l3 {
		s = o
		t = z
		goto y
	}
	goto k
l:
	r = B
	j = 1
	goto c
m:
	r = B<<7&16256 | X
	j = 2
	goto c
n:
	r = X<<7&16256 | B<<14&2080768 | Y
	j = 3
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(C) & 255
	e = 1
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(aa<<7&16256 | D)
	e = 2
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(i | D<<7&16256)
	e = 3
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(p | i<<7)
	e = 4
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(E|p<<7) | base.I64_extend_i32_u(int32(uint32(i)>>18))<<32
	e = 5
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(F|E<<7&266354560) | base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
	e = 6
	goto a
u:
	aj = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ai&-266354561|F<<(uint(aj)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(q)>>11))<<32
	e = aj
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(al&-266354561|am<<7) | base.I64_extend_i32_u(int32(uint32(q)>>4))<<32
	e = 8
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	I = j
	goto e
x:
	ar = aq - 1
	if ar != 0 {
		aq = ar
		G = G + 4
		goto w
	}
	goto f
z:
	c = s
	J = 0
	goto g
D:
	K = c - t
	if K != 0 {
		goto X
	}
Y:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ba + K
	goto E
X:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	base.MemoryCopy(m, a8+a9, l2+t, K)
	goto Y
F:
	o = c
	z = t
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	o = w
	z = c
	goto d
H:
	aR = L
	n = c + 2
	goto S
I:
	R = 2
	S = L<<7&16256 | aA
	goto h
J:
	R = 3
	S = aA<<7&16256 | L<<14&2080768 | aB
	goto h
K:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(N) & 255
	g = 1
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(aD<<7&16256 | O)
	g = 2
	goto b
M:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(l | O<<7&16256)
	g = 3
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(x | l<<7)
	g = 4
	goto b
O:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(P|x<<7) | base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
	g = 5
	goto b
P:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(Q|P<<7&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>18))<<32
	g = 6
	goto b
Q:
	aM = 7
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(aL&-266354561|Q<<(uint(aM)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>11))<<32
	g = aM
	goto b
R:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(aO&-266354561|aP<<7) | base.I64_extend_i32_u(int32(uint32(y)>>4))<<32
	g = 8
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	o = n
	z = c
	goto d
U:
	aV = aU - 1
	if aV != 0 {
		T = T + 4
		aU = aV
		goto T
	}
	goto i
V:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aW)))
	bf = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	base.MemoryCopy(m, be+bf, c+l2, U)
	goto W
}
func Fn21442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, h, v, w, x, y, c, z, A, B, d, C, D int32
	var E, F, G, H, i, I, J, K, L, j, e, N, O, P, Q, k int32
	var R, S, T, U, V, l, W, X, Y, Z, aa, n, ab, ac, ad, ae int32
	var af, o, ag, ah, ai, p, aj, ak, al, am, q, an, ao, ap, aq, f int32
	var ar, as, at, g, au, av, aw, ax, ay, az int32
	var r int64
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if t == l2 {
		goto g
	}
	switch l2 - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
	}
	if l3 == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1032)))
	if u&8 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+2024))
	if h != 0 {
		goto o
	}
	if l0 == 0 {
		goto c
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x <= 0 {
		goto c
	}
	Fn21452(m, l3, l0, 9259273, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	c = l1 + 4
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	d = l1 + 20
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+36)) = r
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+124)))
	G = F & 241
	*(*uint8)(unsafe.Add(a, uint32(l1)+124)) = uint8(G)
g:
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+120)) = l2
	f = l1 + 4
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ar != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	g = l1 + 20
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if au != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+2244)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+268))
	ay = *(*int32)(unsafe.Add(a, _consts[107]))
	m.T0[ay].(func(*base.Module, int32))(m, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+268)) = 0
	goto g
n:
	if l3 == 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1032)))
	if am&8 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+2024))
	if q != 0 {
		goto y
	}
	if l0 == 0 {
		goto b
	}
z:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if ap <= 0 {
		goto b
	}
	Fn21452(m, l3, l0, 9267100, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
m:
	if l3 == 0 {
		goto h
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1032)))
	if aa&8 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+2024))
	if n != 0 {
		goto A
	}
	if l0 == 0 {
		goto i
	}
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if ad <= 0 {
		goto i
	}
	Fn21452(m, l3, l0, 9267126, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1032)))
	if af&8 == 0 {
		goto h
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(l3)+2024))
	if o != 0 {
		goto C
	}
D:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if ai&1 != 0 {
		goto E
	}
	p = 9355702
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn21450(m, l3, 8390179, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
h:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1700)))
	al = ak&252 | 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+1700)) = uint8(al)
	goto b
l:
	if l3 == 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1032)))
	if V&8 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+2024))
	if l != 0 {
		goto G
	}
	if l0 == 0 {
		goto d
	}
H:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y <= 0 {
		goto d
	}
	Fn21452(m, l3, l0, 9266195, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+120)) = 3
	goto g
k:
	if l3 == 0 {
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1032)))
	if Q&8 == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+2024))
	if k != 0 {
		goto I
	}
	if l0 == 0 {
		goto e
	}
J:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if T <= 0 {
		goto e
	}
	Fn21452(m, l3, l0, 9266168, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+120)) = 2
	goto g
j:
	if l3 == 0 {
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1032)))
	if H&8 == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+2024))
	if i != 0 {
		goto K
	}
	if l0 == 0 {
		goto f
	}
L:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K <= 0 {
		goto f
	}
	Fn21452(m, l3, l0, 9259297, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+120)) = j
	e = l1 + 4
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if N != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto g
o:
	if l0 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 0 < v {
		goto p
	}
	goto c
a:
	return
q:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(B)
	goto r
s:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(E)
	goto t
K:
	if l0 == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 0 < I {
		goto L
	}
	goto f
M:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(P)
	goto N
I:
	if l0 == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 0 < R {
		goto J
	}
	goto e
G:
	if l0 == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if 0 < W {
		goto H
	}
	goto d
A:
	if l0 == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 0 < ab {
		goto B
	}
	goto i
C:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ag <= 0 {
		goto h
	}
	goto D
E:
	p = 9065783
	goto F
y:
	if l0 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 0 < an {
		goto z
	}
	goto b
u:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(at)
	goto v
w:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(aw)
	goto x
}
func Fn22147(m *base.Module, l0 int32) int32 {
	a := m.M
	var au, b, O, P, h, v, l, Q, R, S, w, c, av, d, x, aw int32
	var T, y, ax, U, z, ay, V, W, X, az, Y, A, aA, Z, B, aB int32
	var aC, aD, aE, i, C, aa, D, E, ab, n, ac, o, aF, f, ad, ae int32
	var F, G, af, p, ag, j, aG, e, ah, ai, H, I, aj, q, ak, k int32
	var aH, g, al, am, J, K, an, r, ao, s, aI, aJ, ap, t, aK, aL int32
	var aq, ar, L, as, at, aM, N, aN, u int32
	var aO int64
	au = m.G0
	b = au - 1040
	m.G0 = b
	O = 0
	P = -1
l:
	if P != 1 {
		goto m
	}
	S = O
n:
	w = 0
	if S != 0 {
		u = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 14845
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b + 16
	c = b + 184
	av = m.G0
	d = av - 128
	m.G0 = d
	x = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if x != 49 {
		goto o
	}
p:
	if x == 0 {
		goto a
	}
	T = 46
	y = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if y != T {
		goto q
	}
r:
	U = base.B2i32(x == T) + base.B2i32(y == 46)
	if 1 < uint32(U) {
		goto a
	}
	if y == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if z != 54 {
		goto s
	}
t:
	V = U + base.B2i32(z == 46)
	if 1 < uint32(V) {
		goto a
	}
	if z == 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	X = base.B2i32(W == 46)
	if X == 0 {
		goto u
	}
v:
	Y = X + V
	if 1 < uint32(Y) {
		goto a
	}
	if W == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if A != 53 {
		goto w
	}
x:
	Z = Y + base.B2i32(A == 46)
	if 1 < uint32(Z) {
		goto a
	}
	if A == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if B != 56 {
		goto y
	}
z:
	if 1 < uint32(Z+base.B2i32(B == 46)) {
		goto a
	}
	if B == 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if aC == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = aD | 131072
a:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+222)))
	if aE&2 != 0 {
		goto A
	}
	ap = 1
B:
	m.G0 = d + 128
	if ap == 0 {
		u = w
		goto b
	}
	t = Fn22185(m, b+184, 856)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto f
	}
	if t == 0 {
		u = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = 14846
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 14847
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = 0
	base.MemoryCopy(m, t, b+184, int32(856))
	u = t
b:
	m.G0 = b + 1040
	return u
f:
	aL = int32(m.ExcTag)
	aO = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aL == 0 {
		goto C
	}
	m.ExcPending = 1
D:
	return 0
m:
	h = b + 184
	base.MemoryFill(m, h, int32(0), int32(856))
	*(*int64)(unsafe.Add(a, uint32(b)+972)) = 34359738368001000
	*(*int64)(unsafe.Add(a, uint32(b)+964)) = 4294967297000000
	if h != 0 {
		goto E
	}
F:
	l = b + 184
	if l != 0 {
		goto G
	}
H:
	Q = b + 16
	R = b + 12
	if R == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	S = 0
	goto n
E:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(h)+760)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+756)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+752)) = v
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l)+180)) = 1394
	*(*int32)(unsafe.Add(a, uint32(l)+176)) = 1393
	*(*int32)(unsafe.Add(a, uint32(l)+184)) = l0
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = aw | 131072
	goto p
q:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = ax | 131072
	goto r
s:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = ay | 131072
	goto t
u:
	az = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = az | 131072
	goto v
w:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = aA | 131072
	goto x
y:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = aB | 131072
	goto z
A:
	i = 0
	C = 128
	if d == i {
		f = i
		goto J
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if aa == 0 {
		o = i
		goto g
	}
	D = 9225431
	E = i
	ab = aa
K:
	*(*uint8)(unsafe.Add(a, uint32(d+E))) = uint8(ab)
	n = E + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ac == 0 {
		o = n
		goto g
	}
	if uint32(n) < 127 {
		D = D + 1
		E = n
		ab = ac
		goto K
	}
	o = n
g:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(aF)
	f = o
J:
	if d == 0 {
		e = f
		goto h
	}
	if uint32(C) <= uint32(f) {
		e = f
		goto h
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if ad == 0 {
		j = f
		goto c
	}
	ae = 127
	if uint32(ae) <= uint32(f) {
		j = f
		goto c
	}
	F = 9162213
	G = f
	af = ad
L:
	*(*uint8)(unsafe.Add(a, uint32(d+G))) = uint8(af)
	p = G + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ag == 0 {
		j = p
		goto c
	}
	if uint32(p) < uint32(ae) {
		F = F + 1
		G = p
		af = ag
		goto L
	}
	j = p
c:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(aG)
	e = j
h:
	if d == 0 {
		g = e
		goto i
	}
	if uint32(C) <= uint32(e) {
		g = e
		goto i
	}
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if ah == 0 {
		k = e
		goto d
	}
	ai = 127
	if uint32(ai) <= uint32(e) {
		k = e
		goto d
	}
	H = 9292185
	I = e
	aj = ah
M:
	*(*uint8)(unsafe.Add(a, uint32(d+I))) = uint8(aj)
	q = I + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ak == 0 {
		k = q
		goto d
	}
	if uint32(q) < uint32(ai) {
		H = H + 1
		I = q
		aj = ak
		goto M
	}
	k = q
d:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(aH)
	g = k
i:
	if d == 0 {
		goto j
	}
	if uint32(C) <= uint32(g) {
		goto j
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if al == 0 {
		s = g
		goto e
	}
	am = 127
	if uint32(am) <= uint32(g) {
		s = g
		goto e
	}
	J = 9162213
	K = g
	an = al
N:
	*(*uint8)(unsafe.Add(a, uint32(d+K))) = uint8(an)
	r = K + 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ao == 0 {
		s = r
		goto e
	}
	if uint32(r) < uint32(am) {
		J = J + 1
		K = r
		an = ao
		goto N
	}
	s = r
e:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(d+s))) = uint8(aI)
j:
	Fn22167(m, c, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto f
	}
	ap = i
	goto B
C:
	aq = int32(aO)
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	L = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = b + 12
	at = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if at == 0 {
		goto k
	}
	if as == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	if aM == as {
		goto O
	}
	N = 0
P:
	if N == 0 {
		goto Q
	}
	O = ar
	P = N
	goto l
k:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	N = at
	goto P
Q:
	Fn12098(m, L, ar)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var X, b, h, Y, i, y, Z, aa, j, ab, k, ac, f, l, z, c int32
	var g, r, d, n, ad, ae, af, ag, ah, A, o, B, ai, aj, ak, al int32
	var s, am, C, D, an, E, ao, ap, aq, F, G, ar, H, as, at, au int32
	var I, J, av, K, aw, ax, ay, L, N, az, O, aA, aB, aC, t, P int32
	var u, p, e, v, aD, Q, R, aE, S, aF, aG, w, aH, aI, q, aJ int32
	var T, U, aK, V, aL, aM, x, W, aN, aO, aP, aQ int32
	X = m.G0
	b = X - 1136
	m.G0 = b
	h = Fn22241(m, l0, l2, b+1040)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if h != 0 {
		goto i
	}
	Fn22165(m, l0, 8876505)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn22165(m, l0, 8749784)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn22165(m, l0, 8667420)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	i = l1 + 1
	if 4 <= uint32(i) {
		goto k
	}
	y = h + (b + 1040)
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(y+2))) = uint8(Z)
	aa = int32(base.Ui32(int32(16777472)) >> (uint(i<<3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y+1))) = uint8(aa)
	if l3 != 0 {
		goto l
	}
	j = 9355702
m:
	ab = Fn27955(m, j)
	a = m.M
	if l4 != 0 {
		goto n
	}
	k = 9355702
o:
	ac = Fn27955(m, k)
	a = m.M
	if l5 != 0 {
		goto p
	}
	f = 9355702
q:
	l = Fn27955(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	z = 2147483647
	c = ab + 1
	g = h + 3
	if uint32(2147483644-h) < uint32(c) {
		goto r
	}
	r = c + g
s:
	d = ac + 1
	if uint32(r^2147483647) < uint32(d) {
		goto t
	}
	n = r + d
u:
	if i&1 != 0 {
		goto v
	}
	if uint32(n^2147483647) < uint32(l) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	A = l
w:
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = 1951945833
	o = n + A
	*(*uint8)(unsafe.Add(a, uint32(b)+1131)) = uint8(o)
	B = 8
	ai = int32(uint32(o) >> (uint(B) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1130)) = uint8(ai)
	aj = int32(uint32(o) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+1129)) = uint8(aj)
	ak = int32(uint32(o) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+1128)) = uint8(ak)
	Fn22250(m, l0, b+1128, B)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 1767135348
	s = 0
	am = Fn13275(m, s, s, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = am
	C = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	D = 768
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if an&32 != 0 {
		goto x
	}
	E = base.B2i32(C&2048 == 0)
y:
	if E == 0 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	ap = Fn13275(m, ao, b+1132, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = ap
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 66
	if g != 0 {
		goto A
	}
B:
	if c != 0 {
		goto C
	}
D:
	if d == 0 {
		goto b
	}
	Fn22250(m, l0, k, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	N = 768
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if az&32 != 0 {
		goto E
	}
	O = base.B2i32(L&2048 == 0)
F:
	if O == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	aB = Fn13275(m, aA, k, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = aB
b:
	if i&1 != 0 {
		goto G
	}
	if l0 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		goto d
	}
	Fn22250(m, l0, f, q)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	U = 768
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if aK&32 != 0 {
		goto H
	}
	V = base.B2i32(T&2048 == 0)
I:
	if V == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	aM = Fn13275(m, aL, f, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = aM
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 130
	x = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	W = 8
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = int32(uint32((x^base.I32_rotr(x, int32(16)))&-16711936)>>(uint(W)%32)) ^ base.I32_rotr(x, W)
	Fn22250(m, l0, b+1128, 4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
J:
	m.G0 = b + 1136
	return
l:
	j = l3
	goto m
n:
	k = l4
	goto o
p:
	f = l5
	goto q
r:
	r = z
	goto s
t:
	n = z
	goto u
v:
	ad = Fn22262(m, l0, 1767135348, b+4, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	Fn22165(m, l0, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = af
	goto w
x:
	E = base.B2i32(C&D != D)
	goto y
A:
	Fn22250(m, l0, b+1040, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	G = 768
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if ar&32 != 0 {
		goto L
	}
	H = base.B2i32(F&2048 == 0)
M:
	if H == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	at = Fn13275(m, as, b+1040, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = at
f:
	goto B
L:
	H = base.B2i32(F&G != G)
	goto M
C:
	Fn22250(m, l0, j, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	J = 768
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if av&32 != 0 {
		goto N
	}
	K = base.B2i32(I&2048 == 0)
O:
	if K == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	ax = Fn13275(m, aw, j, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = ax
g:
	goto D
N:
	K = base.B2i32(I&J != J)
	goto O
E:
	O = base.B2i32(L&N != N)
	goto F
d:
	if l0 == 0 {
		goto J
	}
	goto e
G:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = 1024
	P = l0 + 288
	u = b + 16
	p = aC
P:
	if uint32(t) < uint32(p) {
		goto Q
	}
	e = p
R:
	v = *(*int32)(unsafe.Add(a, uint32(P)))
	if l0 == 0 {
		goto c
	}
	if e == 0 {
		goto c
	}
	Fn22250(m, l0, u, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	R = 768
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if aE&32 != 0 {
		goto S
	}
	S = base.B2i32(Q&2048 == 0)
T:
	if S == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	aG = Fn13275(m, aF, u, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = aG
c:
	w = p - e
	if w == 0 {
		goto h
	}
	if v == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	t = aH
	P = v
	u = v + 4
	p = w
	goto P
U:
	if w == 0 {
		goto d
	}
	Fn22165(m, l0, 8997758)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	e = t
	goto R
S:
	S = base.B2i32(Q&R != R)
	goto T
h:
	goto U
H:
	V = base.B2i32(T&U != U)
	goto I
}
func Fn22438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, n, j, aq, ar, d, k, o, as, at, au, D, e, f, c int32
	var E, g, F, G, l, av, H, aw, ax, I, ay, az, J, aA, aB, K int32
	var aC, p, L, q, N, aD, O, aE, P, aF, r, Q, s, t, R, aG int32
	var S, u, v, T, U, w, x, aH, V, b, W, X, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, y, Y, Z, aa, ab, ac, z, ad, ae, aQ, af, ag int32
	var ah, A, ai, aR, aj, ak, al, aS, aT, am, B, aU, an, aV, aW, ao int32
	var C, aX, ap, aY int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = base.I32_div_s(i, n)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_div_s(aq, ar)
	k = j * d
	o = base.I32_div_s(k, int32(2))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	au = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if au != 0 {
		goto c
	}
	D = 3
d:
	e = as << (uint(D) % 32)
	if i <= 0 {
		r = n
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = e*d - f
	if c <= 0 {
		r = n
		goto b
	}
	E = i & 3
	if 4 <= uint32(i) {
		goto e
	}
	L = h
f:
	q = l2 + L<<2
	N = E
g:
	if c != 0 {
		goto h
	}
i:
	P = N - 1
	if P != 0 {
		q = q + 4
		N = P
		goto g
	}
j:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = aF
b:
	if r <= 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	if 0 < j {
		goto k
	}
	aW = base.I32_div_s(o, k)
	ao = 0
	C = l3
l:
	if e != 0 {
		goto m
	}
n:
	ap = ao + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ap < aY {
		ao = ap
		C = C + 4
		goto l
	}
a:
	return
c:
	D = h
	goto d
e:
	g = l2
	F = h
o:
	G = 0
	l = base.B2i32(c == G)
	if l == G {
		goto p
	}
q:
	if l == 0 {
		goto r
	}
s:
	if l == 0 {
		goto t
	}
u:
	if l == 0 {
		goto v
	}
w:
	p = F + 4
	if i&2147483644 != p {
		g = g + 16
		F = p
		goto o
	}
	if E == 0 {
		goto j
	}
	L = p
	goto f
p:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	H = av + f
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(H-1))))
	base.MemoryFill(m, H, aw, c)
	goto q
r:
	ax = *(*int32)(unsafe.Add(a, uint32(g+4)))
	I = ax + f
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(I-1))))
	base.MemoryFill(m, I, ay, c)
	goto s
t:
	az = *(*int32)(unsafe.Add(a, uint32(g+8)))
	J = az + f
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(J-1))))
	base.MemoryFill(m, J, aA, c)
	goto u
v:
	aB = *(*int32)(unsafe.Add(a, uint32(g+12)))
	K = aB + f
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(K-1))))
	base.MemoryFill(m, K, aC, c)
	goto w
h:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	O = aD + f
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(O-1))))
	base.MemoryFill(m, O, aE, c)
	goto i
k:
	if 0 < d {
		goto x
	}
	aT = base.I32_div_s(o, k)
	am = 0
	B = l3
y:
	if e != 0 {
		goto z
	}
A:
	an = am + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if an < aV {
		am = an
		B = B + 4
		goto y
	}
	goto a
x:
	Q = d & 7
	s = h
	t = h
B:
	R = 2
	aG = *(*int32)(unsafe.Add(a, uint32(l3+t<<(uint(R)%32))))
	S = 0
	u = S
	v = aG
	T = S
C:
	U = 0
	w = U
	x = U
D:
	aH = *(*int32)(unsafe.Add(a, uint32(l2+s<<(uint(R)%32)+x<<2)))
	V = aH + u
	if base.B2i32(uint32(d) < 8) == 0 {
		goto E
	}
	ab = V
	ac = w
F:
	z = ab
	ad = ac
	ae = Q
G:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	af = ad + aQ
	ag = 1
	ah = ae - ag
	if ah != 0 {
		z = z + ag
		ad = af
		ae = ah
		goto G
	}
	A = af
H:
	ai = x + 1
	if ai != j {
		w = A
		x = ai
		goto D
	}
	aR = base.I32_div_s(A+o, k)
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aR)
	aj = 1
	ak = T + aj
	if ak != e {
		u = u + d
		v = v + aj
		T = ak
		goto C
	}
	al = t + 1
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if al < aS {
		s = j + s
		t = al
		goto B
	}
	goto a
E:
	b = V
	W = w
	X = d & 2147483640
I:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	y = aI + (aJ + (aK + (aL + (aM + (aN + (aO + (W + aP)))))))
	Y = 8
	Z = b + Y
	aa = X - Y
	if aa != 0 {
		b = Z
		W = y
		X = aa
		goto I
	}
	if Q == 0 {
		A = y
		goto H
	}
	ab = Z
	ac = y
	goto F
z:
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	base.MemoryFill(m, aU, aT, e)
	goto A
m:
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	base.MemoryFill(m, aX, aW, e)
	goto n
}
func Fn22673(m *base.Module, l0 int32) {
	a := m.M
	var g, b, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P, h, i, j, Q, k, R, l, S int32
	var T, U, d, V, W, X, Y, Z, aa, n, c, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, f, o, p, q, ax, r, ay, s, az, aA, aB, e, aC, aD, aE int32
	var aF, aG, aH int32
	g = 0
	for {
		b = l0 + g
		t = b + 16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		v = b + 12
		w = *(*int32)(unsafe.Add(a, uint32(v)))
		x = u + w
		y = b + 28
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		B = z + A
		C = x + B
		D = b + 20
		E = *(*int32)(unsafe.Add(a, uint32(D)))
		F = b + 8
		G = *(*int32)(unsafe.Add(a, uint32(F)))
		H = E + G
		I = b + 24
		J = *(*int32)(unsafe.Add(a, uint32(I)))
		K = b + 4
		L = *(*int32)(unsafe.Add(a, uint32(K)))
		N = J + L
		O = H + N
		P = 2
		*(*int32)(unsafe.Add(a, uint32(t))) = (C - O) << (uint(P) % 32)
		*(*int32)(unsafe.Add(a, uint32(b))) = (C + O) << (uint(P) % 32)
		h = w - u
		i = A - z
		j = 1024
		Q = (h+i)*-7373 + j
		k = L - J
		R = h + k
		l = G - E
		S = l + i
		T = (R + S) * 9633
		U = T + R*-16069
		d = 11
		*(*int32)(unsafe.Add(a, uint32(y))) = (Q + h*2446 + U) >> (uint(d) % 32)
		V = B - x
		W = N - H
		X = (V+W)*4433 + j
		*(*int32)(unsafe.Add(a, uint32(I))) = (X + W*-15137) >> (uint(d) % 32)
		*(*int32)(unsafe.Add(a, uint32(F))) = (X + V*6270) >> (uint(d) % 32)
		Y = (l+k)*-20995 + j
		Z = T + S*-3196
		*(*int32)(unsafe.Add(a, uint32(D))) = (Y + l*16819 + Z) >> (uint(d) % 32)
		*(*int32)(unsafe.Add(a, uint32(v))) = (Y + k*25172 + U) >> (uint(d) % 32)
		*(*int32)(unsafe.Add(a, uint32(K))) = (Q + i*12299 + Z) >> (uint(d) % 32)
		aa = g + 32
		if aa != 256 {
			g = aa
			continue
		}
		break
		break
	}
	n = 0
	for {
		c = l0 + n
		ab = c + 128
		ac = *(*int32)(unsafe.Add(a, uint32(ab)))
		ad = c + 96
		ae = *(*int32)(unsafe.Add(a, uint32(ad)))
		af = ac + ae
		ag = c + 224
		ah = *(*int32)(unsafe.Add(a, uint32(ag)))
		ai = *(*int32)(unsafe.Add(a, uint32(c)))
		aj = ah + ai
		ak = af + aj
		al = c + 160
		am = *(*int32)(unsafe.Add(a, uint32(al)))
		an = c - -64
		ao = *(*int32)(unsafe.Add(a, uint32(an)))
		ap = am + ao
		aq = c + 192
		ar = *(*int32)(unsafe.Add(a, uint32(aq)))
		as = 32
		at = c + as
		au = *(*int32)(unsafe.Add(a, uint32(at)))
		av = ar + au
		aw = ap + av
		f = 2
		*(*int32)(unsafe.Add(a, uint32(ab))) = (ak - aw + f) >> (uint(f) % 32)
		*(*int32)(unsafe.Add(a, uint32(c))) = (ak + aw + f) >> (uint(f) % 32)
		o = ae - ac
		p = ai - ah
		q = 16384
		ax = (o+p)*-7373 + q
		r = au - ar
		ay = o + r
		s = ao - am
		az = s + p
		aA = (ay + az) * 9633
		aB = aA + ay*-16069
		e = 15
		*(*int32)(unsafe.Add(a, uint32(ag))) = (ax + o*2446 + aB) >> (uint(e) % 32)
		aC = aj - af
		aD = av - ap
		aE = (aC+aD)*4433 + q
		*(*int32)(unsafe.Add(a, uint32(aq))) = (aE + aD*-15137) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(an))) = (aE + aC*6270) >> (uint(e) % 32)
		aF = (s+r)*-20995 + q
		aG = aA + az*-3196
		*(*int32)(unsafe.Add(a, uint32(al))) = (aF + s*16819 + aG) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(ad))) = (aF + r*25172 + aB) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(at))) = (ax + p*12299 + aG) >> (uint(e) % 32)
		aH = n + 4
		if aH != as {
			n = aH
			continue
		}
		break
		break
	}
	return
}
func Fn22674(m *base.Module, l0 int32) {
	a := m.M
	var g, b, t, u, d, v, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I, J, K, L, N, O, P, h, i, j, Q, k, R, l int32
	var S, T, U, V, W, X, Y, Z, aa, n, c, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, f, o, p, q, ax, r, ay, s, az, aA, aB, e, aC, aD, aE int32
	var aF, aG, aH int32
	g = 0
	for {
		b = l0 + g
		t = b + 16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		d = 12
		v = b + d
		w = *(*int32)(unsafe.Add(a, uint32(v)))
		x = u + w
		y = b + 28
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		B = z + A
		C = x + B
		D = b + 20
		E = *(*int32)(unsafe.Add(a, uint32(D)))
		F = b + 8
		G = *(*int32)(unsafe.Add(a, uint32(F)))
		H = E + G
		I = b + 24
		J = *(*int32)(unsafe.Add(a, uint32(I)))
		K = b + 4
		L = *(*int32)(unsafe.Add(a, uint32(K)))
		N = J + L
		O = H + N
		P = 1
		*(*int32)(unsafe.Add(a, uint32(t))) = (C - O) << (uint(P) % 32)
		*(*int32)(unsafe.Add(a, uint32(b))) = (C + O) << (uint(P) % 32)
		h = w - u
		i = A - z
		j = 2048
		Q = (h+i)*-7373 + j
		k = L - J
		R = h + k
		l = G - E
		S = l + i
		T = (R + S) * 9633
		U = T + R*-16069
		*(*int32)(unsafe.Add(a, uint32(y))) = (Q + h*2446 + U) >> (uint(d) % 32)
		V = B - x
		W = N - H
		X = (V+W)*4433 + j
		*(*int32)(unsafe.Add(a, uint32(I))) = (X + W*-15137) >> (uint(d) % 32)
		*(*int32)(unsafe.Add(a, uint32(F))) = (X + V*6270) >> (uint(d) % 32)
		Y = (l+k)*-20995 + j
		Z = T + S*-3196
		*(*int32)(unsafe.Add(a, uint32(D))) = (Y + l*16819 + Z) >> (uint(d) % 32)
		*(*int32)(unsafe.Add(a, uint32(v))) = (Y + k*25172 + U) >> (uint(d) % 32)
		*(*int32)(unsafe.Add(a, uint32(K))) = (Q + i*12299 + Z) >> (uint(d) % 32)
		aa = g + 32
		if aa != 256 {
			g = aa
			continue
		}
		break
		break
	}
	n = 0
	for {
		c = l0 + n
		ab = c + 128
		ac = *(*int32)(unsafe.Add(a, uint32(ab)))
		ad = c + 96
		ae = *(*int32)(unsafe.Add(a, uint32(ad)))
		af = ac + ae
		ag = c + 224
		ah = *(*int32)(unsafe.Add(a, uint32(ag)))
		ai = *(*int32)(unsafe.Add(a, uint32(c)))
		aj = ah + ai
		ak = af + aj
		al = c + 160
		am = *(*int32)(unsafe.Add(a, uint32(al)))
		an = c - -64
		ao = *(*int32)(unsafe.Add(a, uint32(an)))
		ap = am + ao
		aq = c + 192
		ar = *(*int32)(unsafe.Add(a, uint32(aq)))
		as = 32
		at = c + as
		au = *(*int32)(unsafe.Add(a, uint32(at)))
		av = ar + au
		aw = ap + av
		f = 1
		*(*int32)(unsafe.Add(a, uint32(ab))) = (ak - aw + f) >> (uint(f) % 32)
		*(*int32)(unsafe.Add(a, uint32(c))) = (ak + aw + f) >> (uint(f) % 32)
		o = ae - ac
		p = ai - ah
		q = -8192
		ax = (o+p)*-7373 - q
		r = au - ar
		ay = o + r
		s = ao - am
		az = s + p
		aA = (ay + az) * 9633
		aB = aA + ay*-16069
		e = 14
		*(*int32)(unsafe.Add(a, uint32(ag))) = (ax + o*2446 + aB) >> (uint(e) % 32)
		aC = aj - af
		aD = av - ap
		aE = (aC+aD)*4433 - q
		*(*int32)(unsafe.Add(a, uint32(aq))) = (aE + aD*-15137) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(an))) = (aE + aC*6270) >> (uint(e) % 32)
		aF = (s+r)*-20995 - q
		aG = aA + az*-3196
		*(*int32)(unsafe.Add(a, uint32(al))) = (aF + s*16819 + aG) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(ad))) = (aF + r*25172 + aB) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(at))) = (ax + p*12299 + aG) >> (uint(e) % 32)
		aH = n + 4
		if aH != as {
			n = aH
			continue
		}
		break
		break
	}
	return
}
func Fn22714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ae, af, b, ag, ah, ai, w, aj, ak, x, al, am, y, an, ao, ap int32
	var z, aq, A, ar, as, c, g, B, h, C, i, at, au, D, E, j int32
	var av, F, k, aw, ax, G, ay, az, H, I, J, l, n, K, L, aA int32
	var o, aB, N, aC, d, p, O, q, P, r, aD, aE, Q, R, s, aF int32
	var S, t, aG, aH, T, aI, aJ, U, V, W, f, X, aK, aL, aM, aN int32
	var Y, aO, aP, Z, aQ, e, u, aR, aa, ab, v, ac, aS, aT, ad, aU int32
	var aV, aW int32
	ae = m.G0
	m.G0 = ae - 32
	af = m.G0
	if af < 0 {
		goto j
	}
	b = l2 + l3
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ag) < uint32(b) {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(ah) < uint32(l3) {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ai != 0 {
		goto k
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = 22
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	m.T0[aj].(func(*base.Module, int32))(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(x) <= uint32(l2) {
		goto l
	}
m:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if am == 0 {
		goto n
	}
o:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ap != 0 {
		goto p
	}
q:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = b - n
	if l < K {
		goto r
	}
	L = l
s:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(aA) < uint32(l2) {
		goto t
	}
	o = L
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = o
	if n <= 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = aB << 7
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = l
	p = aC
	O = n
	q = N * o
v:
	P = O - d
	if p < P {
		goto w
	}
	r = P
x:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = aE + d
	R = aD - Q
	if r < R {
		goto y
	}
	s = R
z:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = aF - Q
	if s < S {
		goto A
	}
	t = S
B:
	if t <= 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+d<<2)))
	T = t * N
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1+48, aH, q, T)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	V = U + d
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if V < W {
		d = V
		p = U
		O = W
		q = T + q
		goto v
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(b) <= uint32(f) {
		goto c
	}
	if uint32(f) < uint32(l2) {
		goto C
	}
	if l4 != 0 {
		Z = f
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aM != 0 {
		e = f
		goto d
	}
D:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = 22
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.T0[aO].(func(*base.Module, int32))(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
g:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aW = m.G0
	m.G0 = aW + 32
	return aU + (l2-aV)<<2
j:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
l:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b) <= uint32(al+x) {
		goto b
	}
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = 69
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	m.T0[an].(func(*base.Module, int32))(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto o
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if z <= 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = aq << 7
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = 0
	g = as
	B = z
	h = A * ar
E:
	C = B - c
	if g < C {
		goto F
	}
	i = C
G:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = au + c
	E = at - D
	if i < E {
		goto H
	}
	j = E
I:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = av - D
	if j < F {
		goto J
	}
	k = F
K:
	if k <= 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+c<<2)))
	G = k * A
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1+48, ax, h, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	I = H + c
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if I < J {
		c = I
		g = H
		B = J
		h = G + h
		goto E
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
	goto q
F:
	i = g
	goto G
H:
	j = i
	goto I
J:
	k = j
	goto K
r:
	L = K
	goto s
t:
	o = l2
	goto u
w:
	r = p
	goto x
y:
	s = r
	goto z
A:
	t = s
	goto B
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 1
	goto g
c:
	if l4 == 0 {
		goto g
	}
	goto i
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(b-u) <= uint32(e-u) {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = aR << 7
	ab = 2
	v = e<<(uint(ab)%32) - u<<(uint(ab)%32)
	ac = b - e
L:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+v)))
	if aa != 0 {
		goto M
	}
N:
	ad = ac - 1
	if ad != 0 {
		v = v + 4
		ac = ad
		goto L
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aQ == 0 {
		goto i
	}
	e = Z
	goto d
O:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aN != 0 {
		e = l2
		goto d
	}
	goto D
C:
	if l4 == 0 {
		goto O
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = 22
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	m.T0[aK].(func(*base.Module, int32))(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = l2
	goto f
M:
	base.MemoryFill(m, aT, int32(0), aa)
	goto N
}
func Fn22723(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, aK, aL, L, N, O, c, aM, d, e, P, Q, f, k, l, R int32
	var n, aN, aO, S, T, o, aP, U, p, aQ, aR, V, aS, aT, W, X int32
	var Y, Z, g, q, r, aa, s, aU, aV, ab, ac, t, aW, ad, u, aX int32
	var aY, ae, aZ, a0, af, ag, ah, v, ai, aj, w, h, x, ak, y, a1 int32
	var a2, al, am, z, a3, an, A, a4, a5, ao, a6, a7, ap, aq, ar, as int32
	var B, i, C, at, D, a8, a9, au, av, E, ba, aw, F, bb, bc, ax int32
	var bd, be, ay, az, aA, aB, G, j, H, aC, I, bf, bg, aD, aE, J int32
	var bh, aF, K, bi, bj, aG, bk, bl, aH, aI, aJ int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b <= 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL != 0 {
		goto c
	}
	L = 56
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	O = base.B2i32(8 < N)
	c = aK << (uint(O) % 32)
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = c * aM
	e = l1 + 48
	if O == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(N) <= 12 {
		goto f
	}
	if l2 != 0 {
		goto g
	}
	aB = b
	G = v
	j = 0
	H = d
h:
	aC = aB - j
	if G < aC {
		goto i
	}
	I = aC
j:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aD = bg + j
	aE = bf - aD
	if I < aE {
		goto k
	}
	J = aE
l:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = bh - aD
	if J < aF {
		goto m
	}
	K = aF
n:
	if K <= 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+j<<2)))
	aG = K * c
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[bk].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, bj, H, aG)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aI = aH + j
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aI < aJ {
		aB = aJ
		G = aH
		j = aI
		H = aG + H
		goto h
	}
a:
	return
c:
	L = 212
	goto d
e:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l2 != 0 {
		goto o
	}
	Z = b
	g = 0
	q = P
	r = d
p:
	aa = Z - g
	if q < aa {
		goto q
	}
	s = aa
r:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = aV + g
	ac = aU - ab
	if s < ac {
		goto s
	}
	t = ac
t:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = aW - ab
	if t < ad {
		goto u
	}
	u = ad
v:
	if u <= 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+g<<2)))
	ae = u * c
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[aZ].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, aY, r, ae)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = af + g
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ag < ah {
		Z = ah
		g = ag
		q = af
		r = ae + r
		goto p
	}
	goto a
o:
	Q = b
	f = 0
	k = P
	l = d
w:
	R = Q - f
	if k < R {
		goto x
	}
	n = R
y:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = aO + f
	T = aN - S
	if n < T {
		goto z
	}
	o = T
A:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = aP - S
	if o < U {
		goto B
	}
	p = U
C:
	if p <= 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+f<<2)))
	V = p * c
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	m.T0[aS].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, aR, l, V)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	X = W + f
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if X < Y {
		Q = Y
		f = X
		k = W
		l = V + l
		goto w
	}
	goto a
x:
	n = k
	goto y
z:
	o = n
	goto A
B:
	p = o
	goto C
b:
	return
q:
	s = q
	goto r
s:
	t = s
	goto t
u:
	u = t
	goto v
f:
	if l2 != 0 {
		goto D
	}
	ai = 48
E:
	aj = b
	w = v
	h = 0
	x = d
F:
	ak = aj - h
	if w < ak {
		goto G
	}
	y = ak
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = a2 + h
	am = a1 - al
	if y < am {
		goto I
	}
	z = am
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = a3 - al
	if z < an {
		goto K
	}
	A = an
L:
	if A <= 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+h<<2)))
	ao = A * c
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+ai)))
	m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, a5, x, ao)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aq = ap + h
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aq < ar {
		aj = ar
		w = ap
		h = aq
		x = ao + x
		goto F
	}
	goto a
D:
	ai = 52
	goto E
G:
	y = w
	goto H
I:
	z = y
	goto J
K:
	A = z
	goto L
g:
	as = b
	B = v
	i = 0
	C = d
M:
	at = as - i
	if B < at {
		goto N
	}
	D = at
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	au = a9 + i
	av = a8 - au
	if D < av {
		goto P
	}
	E = av
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = ba - au
	if E < aw {
		goto R
	}
	F = aw
S:
	if F <= 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+i<<2)))
	ax = F * c
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	m.T0[bd].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, bc, C, ax)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	az = ay + i
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if az < aA {
		as = aA
		B = ay
		i = az
		C = ax + C
		goto M
	}
	goto a
N:
	D = B
	goto O
P:
	E = D
	goto Q
R:
	F = E
	goto S
i:
	I = G
	goto j
k:
	J = I
	goto l
m:
	K = J
	goto n
}
func Fn22742(m *base.Module, l0 int32) {
	a := m.M
	var B, C, D, b, E, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, e, f, c, d, y, g, z int32
	var A int64
	B = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	b = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 2044)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		return
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1020)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+1028)) = 12884901890
	*(*int64)(unsafe.Add(a, uint32(b)+1012)) = -2
	*(*int64)(unsafe.Add(a, uint32(b)+1036)) = 21474836484
	*(*int64)(unsafe.Add(a, uint32(b)+1004)) = -8589934596
	*(*int64)(unsafe.Add(a, uint32(b)+1044)) = 30064771078
	*(*int64)(unsafe.Add(a, uint32(b)+996)) = -17179869190
	*(*int64)(unsafe.Add(a, uint32(b)+1052)) = 38654705672
	*(*int64)(unsafe.Add(a, uint32(b)+988)) = -25769803784
	*(*int64)(unsafe.Add(a, uint32(b)+1060)) = 47244640266
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = -9
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = -38654705675
	*(*int64)(unsafe.Add(a, uint32(b)+1068)) = 55834574860
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = -47244640269
	*(*int64)(unsafe.Add(a, uint32(b)+1076)) = 64424509454
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = -55834574863
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = 16
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = b + 1020
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 73014444048
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = -64424509456
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = 17
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = -68719476753
	*(*int64)(unsafe.Add(a, uint32(b)+1100)) = 77309411346
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = -73014444050
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = -77309411347
	*(*int64)(unsafe.Add(a, uint32(b)+1108)) = 81604378643
	*(*int64)(unsafe.Add(a, uint32(b)+1116)) = 85899345940
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = -81604378644
	*(*int64)(unsafe.Add(a, uint32(b)+1124)) = 90194313237
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = -85899345941
	*(*int64)(unsafe.Add(a, uint32(b)+1132)) = 94489280534
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = -90194313238
	*(*int64)(unsafe.Add(a, uint32(b)+1140)) = 98784247831
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = -94489280535
	h = 24
	*(*int32)(unsafe.Add(a, uint32(b)+1148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1152)) = h
	i = -24
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = i
	j = 25
	*(*int32)(unsafe.Add(a, uint32(b)+1156)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1160)) = j
	k = -25
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = k
	l = 26
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = l
	n = -26
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = n
	o = 27
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = o
	p = -27
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = p
	q = 28
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = q
	r = -28
	*(*int32)(unsafe.Add(a, uint32(b)+860)) = r
	s = 29
	*(*int32)(unsafe.Add(a, uint32(b)+1188)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1192)) = s
	t = -29
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = t
	u = 30
	*(*int32)(unsafe.Add(a, uint32(b)+1196)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = u
	v = -30
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = v
	w = 31
	*(*int32)(unsafe.Add(a, uint32(b)+1204)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1208)) = w
	x = -31
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = x
	e = 0
	f = 832
	for {
		c = b + f
		d = -32
		*(*int32)(unsafe.Add(a, uint32(c-8))) = d
		y = b + e
		A = 137438953504
		*(*int64)(unsafe.Add(a, uint32(y+1212))) = A
		*(*int64)(unsafe.Add(a, uint32(y+1220))) = A
		*(*int32)(unsafe.Add(a, uint32(c-4))) = d
		g = 16
		*(*int32)(unsafe.Add(a, uint32(c-g))) = d
		*(*int32)(unsafe.Add(a, uint32(c-12))) = d
		z = f - g
		if z != 0 {
			e = e + g
			f = z
			continue
		}
		break
		break
	}
	return
}
func Fn22775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, K, L, b, N, v, O, P, Q, R, w, S, T, U, k, h int32
	var x, y, V, W, X, Y, c, l, Z, aa, ab, ac, z, A, ad, ae int32
	var B, af, C, e, n, i, ag, ah, D, o, E, p, F, ai, aj, f int32
	var ak, G, al, am, g, j, q, an, r, ao, ap, aq, s, ar, as, at int32
	var au, H, av, I, aw, ax, t, ay, J, az int32
	var d int64
	u = 0
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < u {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if N != 0 {
		goto i
	}
j:
	af = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if af == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if e <= 0 {
		o = e
		goto d
	}
	n = e<<2 + 23881648
	i = e
k:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(C+ag<<1))))
	if ah != 0 {
		o = i
		goto d
	}
	D = 1
	if D < i {
		n = n - 4
		i = i - D
		goto k
	}
	o = 0
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if e < E {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	F = int32(1) << (uint(p) % 32)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	f = E
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b+aj<<2+132)))
	G = ak + f*3
	if o < f {
		goto m
	}
n:
	g = f
	j = G - 1
	q = f<<2 + 23881648
o:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	r = C + an<<1
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if ao != 0 {
		goto p
	}
	ar = Fn22777(m, l0, j-1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if g < av {
		g = g + 1
		j = j + 3
		q = q + 4
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 126
	aw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.T0[aw].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	J = 1
r:
	az = m.G0
	m.G0 = az + 32
	return J
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v != 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto t
	}
u:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < U {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -16
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	B = ae
x:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B - 1
	goto j
s:
	B = v
	goto x
a:
	return 0
t:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = 24
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	m.T0[S].(func(*base.Module, int32))(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto u
v:
	k = l0 + 332
	h = b + 48
	x = u
y:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if V != 0 {
		goto z
	}
A:
	Y = *(*int32)(unsafe.Add(a, uint32(y)+20))
	c = *(*int32)(unsafe.Add(a, uint32(b+68+Y<<2)))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h-16))) = l
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if Z == l {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if aa == 0 {
		goto f
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(y)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(b+132+ab<<2)))
	base.MemoryFill(m, ac, int32(0), int32(256))
f:
	z = 4
	A = x + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if A < ad {
		k = k + z
		h = h + z
		x = A
		goto y
	}
	goto w
z:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if W != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if X != 0 {
		goto f
	}
	goto A
b:
	J = 1
	goto r
m:
	al = Fn22777(m, l0, G-3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto b
	}
	goto n
g:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if g < ay {
		f = g + 1
		goto l
	}
	goto b
c:
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(t)
	goto g
B:
	t = int32(int64(F) + int64(s))
	goto c
p:
	ap = Fn22777(m, l0, j)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto g
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(r))))
	if 0 <= s {
		goto B
	}
	t = int32(int64(s) + int64(int32(65535)<<(uint(p)%32)))
	goto c
q:
	at = Fn22777(m, l0, b+196)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto C
	}
	H = F
D:
	t = H
	goto c
C:
	H = int32(-1) << (uint(p) % 32)
	goto D
}
func Fn23297(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, F, G, t, h, H, I, J, g, u, b, v, K, L, N, O int32
	var P, Q, R, S, T, i, j, k, w, l, c, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, e, d, f, ai, x, aj, ak int32
	var y, al, z, n, am, an, o, ao, ap, A, aq, ar, p, B, C, D int32
	var as int32
	var q, r, s int64
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < G {
		goto d
	}
	t = l1 - 347997
	h = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(base.F64_mul(base.F64_convert_i32_s(t), float64(25920)), float64(765433))), float64(19)), float64(234)), float64(235))), float64(1)))
	H = Fn23294(m, h, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < J {
		goto d
	}
	g = h
	u = H
	q = base.I64_extend_i32_s(h)*12 + 17
j:
	b = t - u
	if b <= 0 {
		goto k
	}
	O = Fn23294(m, g+1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn23294(m, g, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < S {
		goto d
	}
	r = base.I64_rem_s(q, int64(19))
	if r < 0 {
		goto l
	}
	s = 12
m:
	T = base.B2i32(r < s)
	if r < s {
		goto n
	}
	i = 23897536
o:
	j = O - Q
	if 380 < j {
		goto p
	}
	k = j
q:
	if k == 355 {
		goto r
	}
	w = 1
s:
	if k != 353 {
		goto t
	}
	l = 0
u:
	c = i + l<<1
	U = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	if b <= U {
		goto f
	}
	V = int32(*(*int16)(unsafe.Add(a, uint32(c+6))))
	if b <= V {
		d = 1
		f = 0
		goto b
	}
	W = int32(*(*int16)(unsafe.Add(a, uint32(c+12))))
	if b <= W {
		goto v
	}
	X = int32(*(*int16)(unsafe.Add(a, uint32(c+18))))
	if b <= X {
		goto w
	}
	Y = int32(*(*int16)(unsafe.Add(a, uint32(c+24))))
	if b <= Y {
		goto x
	}
	Z = int32(*(*int16)(unsafe.Add(a, uint32(c+30))))
	if b <= Z {
		goto y
	}
	aa = int32(*(*int16)(unsafe.Add(a, uint32(c+36))))
	if b <= aa {
		goto z
	}
	ab = int32(*(*int16)(unsafe.Add(a, uint32(c+42))))
	if b <= ab {
		e = 7
		goto c
	}
	ac = int32(*(*int16)(unsafe.Add(a, uint32(c+48))))
	if b <= ac {
		e = 8
		goto c
	}
	ad = int32(*(*int16)(unsafe.Add(a, uint32(c+54))))
	if b <= ad {
		e = 9
		goto c
	}
	ae = int32(*(*int16)(unsafe.Add(a, uint32(c+60))))
	if b <= ae {
		e = 10
		goto c
	}
	af = int32(*(*int16)(unsafe.Add(a, uint32(c+66))))
	if b <= af {
		e = 11
		goto c
	}
	ag = int32(*(*int16)(unsafe.Add(a, uint32(c+72))))
	if b <= ag {
		e = 12
		goto c
	}
	ah = int32(*(*int16)(unsafe.Add(a, uint32(c+78))))
	if ah < b {
		goto f
	}
	e = 13
c:
	d = e
	f = T
b:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(ai)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+152))
	y = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, l0, 19, x)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = 1
	n = d - z
	am = int32(*(*int16)(unsafe.Add(a, uint32(i+n*6+l<<(uint(z)%32)))))
	if y <= g {
		o = g
		goto g
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if int32(uint32(an)>>4)&1 != 0 {
		o = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
e:
	as = m.G0
	m.G0 = as + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto e
d:
	goto e
a:
	return
k:
	v = g - 1
	K = Fn23294(m, v, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N <= 0 {
		g = v
		u = K
		q = q - 12
		goto j
	}
	goto d
l:
	s = -7
	goto m
n:
	i = 23897632
	goto o
p:
	k = j - 30
	goto q
r:
	w = 2
	goto s
t:
	l = w
	goto u
v:
	d = 2
	f = 0
	goto b
w:
	d = 3
	f = 0
	goto b
x:
	d = 4
	f = 0
	goto b
y:
	d = 5
	f = 0
	goto b
z:
	d = 6
	f = 0
	goto b
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+152))
	A = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, l0, 19, 3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if o <= A {
		p = o
		goto h
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if int32(uint32(ar)>>4)&1 != 0 {
		p = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = p
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(B)
	C = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b - am
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	if f != 0 {
		goto A
	}
	D = n
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = D
	goto d
A:
	D = d - 2
	goto B
}
func Fn23440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, t, aj, bk, u, v, e, ak, h, w, bl, al, i, am, x int32
	var bm, bn, y, z, A, an, ao, ap, aq, ar, as, at, B, j, au, av int32
	var aw, ax, C, D, E, F, ay, az, aA, G, H, f, aB, aC, k, I int32
	var bo, aD, l, aE, J, bp, bq, K, L, N, aF, aG, aH, aI, aJ, aK int32
	var aL, O, n, aM, aN, aO, aP, P, Q, R, b, br, aQ, bs, bt, o int32
	var S, bu, bv, aR, bw, aS, bx, aT, aU, T, aV, by, aW, bz, bA, U int32
	var aX, bB, bC, bD, bE, bF, aY, aZ, a0, V, a1, bG, W, X, g, a2 int32
	var p, Y, bH, a3, q, a4, Z, bI, bJ, aa, ab, ac, a5, a6, a7, a8 int32
	var a9, ba, bb, ad, r, bc, bd, be, bf, ae, af, ag, ah, bK, bL, bg int32
	var bh, s, ai, bi, bj int64
	c = m.G0
	d = c + -64
	m.G0 = d
	t = c + -24
	aj = 8412147
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	bk = Fn27955(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bk
	bh = *(*int64)(unsafe.Add(a, uint32(t)))
	u = 24
	v = 0
e:
	e = c + -8
	ak = 2
	h = base.I32_div_s(u+v, ak)
	w = *(*int32)(unsafe.Add(a, uint32(h<<(uint(ak)%32))+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w == 0 {
		goto f
	}
	bl = Fn27955(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bl
g:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bh
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bh
	al = c + -40
	i = 0
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i < x {
		goto h
	}
	av = i
i:
	if av < am {
		goto j
	}
	aw = i
k:
	ax = aw
l:
	C = ax
m:
	if C < 0 {
		goto n
	}
	if C == 0 {
		F = h
		goto o
	}
	D = h
	E = v
p:
	if E < D {
		u = D
		v = E
		goto e
	}
	F = -1
o:
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(F)
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	ay = F << 24 >> 22
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[118])))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[119])))
	if aA <= az {
		goto b
	}
	G = az
	H = aA
q:
	f = c + -8
	aB = G + H
	aC = 2
	k = base.I32_div_s(aB, aC)
	I = *(*int32)(unsafe.Add(a, uint32(k<<(uint(aC)%32))+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I == 0 {
		goto r
	}
	bo = Fn27955(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bo
s:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = s
	aD = c + -48
	l = 0
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l < J {
		goto t
	}
	aN = l
u:
	if aN < aE {
		goto v
	}
	aO = l
w:
	aP = aO
x:
	P = aP
y:
	if P < 0 {
		goto z
	}
	if P == 0 {
		goto A
	}
	Q = G
	R = k
B:
	if Q < R {
		G = Q
		H = R
		goto q
	}
b:
	b = Fn25405(m, 64)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if b != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
D:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	aY = bF << 2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[119])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[118])))
	V = c + -32
	a1 = 23905543
	*(*int32)(unsafe.Add(a, uint32(V))) = a1
	bG = Fn27955(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bG
	if a0 < aZ {
		goto E
	}
F:
	ah = -1
c:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK<<2)+uint32(_consts[118])))
	bg = ah - bL
G:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bg)
	m.G0 = d - -64
	return
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto g
h:
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	y = am
	z = bm
	A = bn
	an = i
	ao = x
H:
	if y == 0 {
		goto I
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aq = base.I32_extend8_s(ap)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	as = base.I32_extend8_s(ar)
	if as < aq {
		goto J
	}
	at = an
K:
	if aq < as {
		goto L
	}
	B = at
M:
	if ap != ar {
		ax = B
		goto l
	}
	j = 1
	au = ao - j
	if au != 0 {
		y = y - j
		z = z + j
		A = A + j
		an = B
		ao = au
		goto H
	}
	av = x
	goto i
I:
	C = 1
	goto m
J:
	at = 1
	goto K
L:
	B = -1
	goto M
j:
	aw = -1
	goto k
n:
	D = u
	E = h + 1
	goto p
A:
	if 1 < uint32(aB+3) {
		ah = k
		goto c
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto s
t:
	bp = *(*int32)(unsafe.Add(a, uint32(aD)))
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	K = aE
	L = bp
	N = bq
	aF = l
	aG = J
N:
	if K == 0 {
		goto O
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aI = base.I32_extend8_s(aH)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aK = base.I32_extend8_s(aJ)
	if aK < aI {
		goto P
	}
	aL = aF
Q:
	if aI < aK {
		goto R
	}
	O = aL
S:
	if aH != aJ {
		aP = O
		goto x
	}
	n = 1
	aM = aG - n
	if aM != 0 {
		K = K - n
		L = L + n
		N = N + n
		aF = O
		aG = aM
		goto N
	}
	aN = J
	goto u
O:
	P = 1
	goto y
P:
	aL = 1
	goto Q
R:
	O = -1
	goto S
v:
	aO = -1
	goto w
z:
	Q = k + 1
	R = H
	goto B
a:
	return
C:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	bi = int64(uint64(s) >> 32)
	if bi == ai {
		goto T
	}
	Fn24872(m, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	o = base.I32_wrap_i64(bi)
	S = Fn25405(m, o+1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	if S == 0 {
		goto d
	}
	if o != 0 {
		goto U
	}
V:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(bv+o))) = uint8(aR)
	bw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bw == aR {
		goto d
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	bg = 65535
	goto G
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	aS = 0
	Fn24872(m, aS)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < aT {
		goto X
	}
Y:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bB != 0 {
		goto Z
	}
aa:
	Fn24872(m, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto D
T:
	Fn24872(m, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto W
U:
	base.MemoryCopy(m, S, base.I32_wrap_i64(s), o)
	goto V
X:
	aU = 0
	T = aS
	aV = aT
ab:
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(by+T)))
	if aW != 0 {
		goto ac
	}
	U = aV
ad:
	aX = aU + 1
	if aX < U {
		aU = aX
		T = T + 4
		aV = U
		goto ab
	}
	goto Y
ac:
	Fn24872(m, aW)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = bA
	goto ad
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto aa
E:
	bj = *(*int64)(unsafe.Add(a, uint32(V)))
	W = a0
	X = aZ
ae:
	g = c + -8
	a2 = 2
	p = base.I32_div_s(W+X, a2)
	Y = *(*int32)(unsafe.Add(a, uint32(p<<(uint(a2)%32))+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y == 0 {
		goto af
	}
	bH = Fn27955(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bH
ag:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bj
	a3 = c + -56
	q = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if q < Z {
		goto ah
	}
	bd = q
ai:
	if bd < a4 {
		goto aj
	}
	be = q
ak:
	bf = be
al:
	ae = bf
am:
	if ae < 0 {
		goto an
	}
	if ae == 0 {
		ah = p
		goto c
	}
	af = W
	ag = p
ao:
	if af < ag {
		W = af
		X = ag
		goto ae
	}
	goto F
af:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto ag
ah:
	bI = *(*int32)(unsafe.Add(a, uint32(a3)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = a4
	ab = bI
	ac = bJ
	a5 = q
	a6 = Z
ap:
	if aa == 0 {
		goto aq
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	a8 = base.I32_extend8_s(a7)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ba = base.I32_extend8_s(a9)
	if ba < a8 {
		goto ar
	}
	bb = a5
as:
	if a8 < ba {
		goto at
	}
	ad = bb
au:
	if a7 != a9 {
		bf = ad
		goto al
	}
	r = 1
	bc = a6 - r
	if bc != 0 {
		aa = aa - r
		ab = ab + r
		ac = ac + r
		a5 = ad
		a6 = bc
		goto ap
	}
	bd = Z
	goto ai
aq:
	ae = 1
	goto am
ar:
	bb = 1
	goto as
at:
	ad = -1
	goto au
aj:
	be = -1
	goto ak
an:
	af = p + 1
	ag = X
	goto ao
}
func Fn23453(m *base.Module, l0 int32) int32 {
	a := m.M
	var am, an, p, ao, ap, f, b, aq, x, ar, as, y, g, at, q, au int32
	var h, i, z, c, av, e, d, aw, A, ax, ay, B, C, r, s, az int32
	var aA, D, E, F, aB, G, aC, H, aD, I, aE, J, aF, aG, aH, K int32
	var L, N, aI, O, P, Q, R, S, aJ, T, j, t, aK, U, k, V int32
	var aL, aM, W, aN, aO, aP, aQ, X, Y, aR, aS, aT, aU, Z, aa, ab int32
	var aV, ac, ad, ae, af, ag, aW, ah, l, u, aX, ai, n, aY, aZ, a0 int32
	var a1, aj, a2, v, ak, al, a3, a4, a5, a6, w, a7 int32
	var o int64
	_ = ar
	am = m.G0
	m.G0 = am - 32
	an = m.G0
	if an < 0 {
		goto g
	}
	p = Fn25405(m, 284)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if p != 0 {
		goto h
	}
i:
	a7 = m.G0
	m.G0 = a7 + 32
	return p
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
h:
	ap = m.G0
	f = ap - 16
	m.G0 = f
	b = Fn23199(m, p, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23905648
	x = 76
	ar = Fn25528(m, b+x, l0+x)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = 112
	g = Fn25600(m, b+y, l0+y)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = q
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = o
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+232)))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+232)) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = o
	h = b + 252
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(h))) = 23906000
	i = b + 268
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i))) = 23906000
	z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	c = f + 12
	av = m.G0
	e = av - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	if d <= z {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < aw {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if d <= A {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+220))
	B = A << 1
	if B < d {
		goto k
	}
	C = B
l:
	if uint32(d) < 10 {
		goto m
	}
	r = C
n:
	s = Fn25406(m, ay, r<<2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if s == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = s
	aA = *(*int32)(unsafe.Add(a, uint32(b)+224))
	D = aA
	E = s
p:
	F = D << 2
	if F == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	base.MemoryCopy(m, E, aB, F)
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if G != 0 {
		goto q
	}
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if H != 0 {
		goto s
	}
t:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if I == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if aE != 0 {
		goto u
	}
	J = Fn26366(m, 15598, 15599, 16049, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = J
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < aG {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 15796
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	K = aH
v:
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	if L <= 0 {
		goto c
	}
	N = L
w:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < aI {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	P = e + 12
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Q + 1
	S = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if S <= R {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	T = 12
	j = aJ + Q*T + T
	t = R
y:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 <= aK {
		goto z
	}
	U = t + 1
	if U < S {
		j = j + 12
		t = U
		goto y
	}
	k = 0
e:
	V = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	W = m.T0[aM].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if W == 0 {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+244))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn26381(m, aO, aP, W, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	X = N - 1
	if X != 0 {
		N = X
		goto w
	}
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if Y == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aR != 0 {
		goto B
	}
	aS = Fn26366(m, 15598, 15599, 0, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aS
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	Z = aU
C:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	if aa <= 0 {
		goto b
	}
	ab = aa
D:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < aV {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	ad = e + 8
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = ae + 1
	ag = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	if ag <= af {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	ah = 12
	l = aW + ae*ah + ah
	u = af
F:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 <= aX {
		goto G
	}
	ai = u + 1
	if ai < ag {
		l = l + 12
		u = ai
		goto F
	}
	n = 0
f:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+248))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn26383(m, aY, aZ, a0, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	aj = ab - 1
	if aj != 0 {
		ab = aj
		goto D
	}
b:
	m.G0 = e + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 0 < a2 {
		goto H
	}
I:
	m.G0 = f + 16
	goto i
j:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+220))
	D = d
	E = ax
	goto p
k:
	C = d
	goto l
m:
	r = 10
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto b
q:
	Fn26386(m, G)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto r
s:
	Fn26386(m, H)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto t
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto b
u:
	K = I
	goto v
x:
	k = 0
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(P))) = t
	k = j
	goto e
B:
	Z = Y
	goto C
E:
	n = 0
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(ad))) = u
	n = l
	goto f
H:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+95)) = v
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if ak&1 != 0 {
		goto J
	}
	al = ak & 30
K:
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(al)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn26371(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn26371(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+232)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = w
	goto I
J:
	al = 2
	goto K
}
func Fn23539(m *base.Module, l0 int32) {
	a := m.M
	var n, Z, e, aa, b, ab, G, H, o, ac, I, ad, p, J, q, r int32
	var s, t, ae, af, K, L, N, f, ag, u, c, ah, ai, v, O, P int32
	var aj, ak, Q, al, am, d, an, ao, ap, w, aq, ar, R, as, g, x int32
	var at, y, z, A, au, av, j int32
	var B, S, aw, T, U, ax, h, C, k, D, i, V, W, l, E, X int64
	var Y, F int64
	n = 0
	B = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 1 {
		goto i
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if k == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < g {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = k
	z = g
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
a:
	return
b:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn25407(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = F
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = F
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	return
j:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < e {
		goto l
	}
	if e != 0 {
		q = n
		r = n
		s = e
		goto e
	}
	goto b
e:
	if r < s {
		goto m
	}
	N = s
n:
	f = N - q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag + q
	if f <= 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = f
o:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+u-1))))
	if ah == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	if 16 < uint32(c) {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai != 1 {
		goto g
	}
	v = c + 1
	S = B
q:
	aw = int64(*(*int8)(unsafe.Add(a, uint32(v+u-2))))
	T = aw | S<<4
	O = 1
	P = v - O
	if uint32(O) < uint32(P) {
		v = P
		S = T
		goto q
	}
	U = T
	Q = u
r:
	Fn25407(m, Q)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = U
	return
s:
	if b == e {
		goto b
	}
	H = 0
	o = H
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	I = ac + o
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b+I))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ad)
	p = o + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p < H-b+J {
		o = p
		goto t
	}
	q = b
	r = p
	s = J
	goto e
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = n
u:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+aa))))
	if ab != 0 {
		goto s
	}
	G = b + 1
	if e != G {
		b = G
		goto u
	}
	goto b
m:
	t = r
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+t))) = uint8(af)
	K = t + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if K < L {
		t = K
		goto v
	}
	N = L
	goto n
g:
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	d = Fn25405(m, 40)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ap <= 0 {
		goto a
	}
	w = 0
	C = ax
w:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ar = base.I32_wrap_i64(C) & 15
	*(*uint8)(unsafe.Add(a, uint32(aq+w))) = uint8(ar)
	R = w + 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if R < as {
		w = R
		C = int64(uint64(C) >> 4)
		goto w
	}
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f & (f >> 31)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj != 1 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	U = B
	Q = ak
	goto r
p:
	if base.B2i32(c < 2) == 0 {
		c = c - 1
		goto o
	}
	goto f
c:
	return
k:
	D = base.I64_extend_i32_u(g)
	i = B
x:
	if uint64(i) <= 15 {
		goto y
	}
z:
	V = i + 1
	if V != D {
		i = V
		goto x
	}
	x = g
A:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x + at
	W = int64(uint64(k) >> (uint(base.I64_extend_i32_u(x<<2)) % 64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = W
	y = g
	l = D
	E = D<<2 - 4
B:
	if uint64(l) <= 16 {
		goto C
	}
h:
	X = 1
	if uint64(X) < uint64(l) {
		y = y - 1
		l = l - X
		E = E - 4
		goto B
	}
	z = 0
	goto d
D:
	x = base.I32_wrap_i64(i)
	goto A
y:
	if int64(uint64(k)>>(uint(i<<2)%64))&15 != 0 {
		goto D
	}
	goto z
C:
	if int64(uint64(W)>>(uint(E)%64))&15 != 0 {
		z = y
		goto d
	}
	goto h
	goto h
}
func Fn24585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var Y, b, Z, aa, y, ab, ac, z, ad, A, k, ae, af, f, B, q int32
	var ag, g, C, D, l, ah, E, F, G, c, d, e, H, n, h, i int32
	var r, ai, o, aj, I, s, ak, p, J, K, t, u, L, v, N, O int32
	var al, P, am, an, Q, ao, ap, R, S, T, aq, ar, as, U, j, at int32
	var au, w, av, aw, ax, V, W, x, ay, az, aA, aB, aC, aD, aE, aF int32
	var X, aG, aH, aI int32
	_, _, _, _ = al, ar, aE, aH
	Y = m.G0
	b = Y - 160
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(l7)))
	if Z <= 0 {
		goto g
	}
h:
	m.G0 = b + 160
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = Fn26638(m, b+96, aa, -1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	z = Fn26376(m, ac, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if z != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 2
d:
	aH = Fn26647(m, y)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		goto h
	}
a:
	return
b:
	if k == 0 {
		goto d
	}
	Fn26767(m, k)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
i:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	k = Fn26786(m, l4, l5, A, b+92)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f = l6 + 1
	if 67108863 < uint32(f) {
		goto k
	}
	B = f<<6 | 4
l:
	q = Fn25405(m, B)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if q == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	g = q + 4
	if f == 0 {
		goto m
	}
	C = (l6 + 1) & 7
	if C != 0 {
		goto n
	}
	G = g
o:
	if 7 <= uint32(l6&67108863) {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if l6 < 0 {
		goto b
	}
	n = 0
	h = n
	i = n
r:
	r = b + 80
	ai = m.G0
	o = ai - 32
	m.G0 = o
	if 0 <= h {
		goto s
	}
	aj = 45
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aj)
	I = 0 - h
	s = 1
t:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+29)) = uint8(ak)
	p = I
	J = o + 29
	K = s
u:
	t = J - 1
	u = 10
	L = base.I32_div_u_s(p, u)
	v = p - L*u
	if uint32(v&254) < uint32(u) {
		goto v
	}
	N = v + 55
w:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(N)
	O = K + 1
	if 10 <= uint32(p) {
		p = L
		J = t
		K = O
		goto u
	}
	al = Fn27949(m, r+s, t)
	a = m.M
	m.G0 = o + 32
	P = Fn26638(m, b+16, r, O)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = Fn26376(m, an, P)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = ap + i + 4
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if S&1 != 0 {
		goto x
	}
	T = S & 30
y:
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(T)
	if Q != 0 {
		goto z
	}
	if base.B2i32(k == n)|base.B2i32(n < af) != 0 {
		goto c
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	j = Fn26786(m, k, b+80, U, b+92)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 < au {
		goto e
	}
	w = b + 92
	if w != 0 {
		goto A
	}
B:
	x = 0
f:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 < ay {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn26639(m, az+i, 0, b+8, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
e:
	if j == 0 {
		goto c
	}
	Fn26767(m, j)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	aE = Fn26647(m, P)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	X = h + 1
	if l6+1 != X {
		h = X
		i = i - -64
		goto r
	}
	goto b
k:
	B = -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto b
n:
	D = C
	l = g
C:
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(l+4))) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(l))) = 24307284
	E = l - -64
	F = D - 1
	if F != 0 {
		D = F
		l = E
		goto C
	}
	G = E
	goto o
p:
	c = G
D:
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(c+452))) = uint16(d)
	e = 24307284
	*(*int32)(unsafe.Add(a, uint32(c+448))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+388))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+384))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+324))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+320))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+260))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+256))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+196))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+192))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+132))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+128))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+68))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	H = c + 512
	if H != g+f<<6 {
		c = H
		goto D
	}
	goto q
s:
	I = h
	s = 0
	goto t
v:
	N = v | 48
	goto w
x:
	T = 2
	goto y
z:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = Fn26654(m, aq+i, Q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
A:
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < av {
		x = 0
		goto f
	}
	if j != 0 {
		goto E
	}
	W = 1
F:
	*(*int32)(unsafe.Add(a, uint32(w))) = W
	goto B
E:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+88))
	V = Fn26820(m, aw+20, ax, b+12)
	a = m.M
	if V != 0 {
		x = V
		goto f
	}
	W = 17
	goto F
}
func Fn25040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aT, e, d, aU, Q, R, i, aV, u, v, aW, w, S, f, T, U int32
	var V, h, c, aX, b, aY, p, W, q, aZ, a0, X, a1, a2, a3, r int32
	var a4, Y, Z, aa, ab, ac, a5, ad, x, y, k, z, A, l, ae, g int32
	var af, n, a6, a7, a8, a9, ba, B, bb, bc, ag, bd, be, bf, s, bg int32
	var ah, ai, aj, ak, al, bh, am, C, D, o, E, F, j, an, G, H int32
	var bi, bj, ao, I, J, ap, bk, aq, ar, t, bl, bm, bn, bo, as, bp int32
	var bq, at, br, au, bs, bt, av, bu, bv, aw, bw, ax, bx, by, ay, bz int32
	var az, bA, aA, bB, bC, aB, bD, aC, bE, aD, bF, bG, aE, bH, aF, bI int32
	var aG, bJ, bK, aH, bL, aI, bM, K, bN, bO, aJ, aK, bP, bQ, aL, bR int32
	var aM, bS, bT, aN, aO, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, aP, aQ, b8, aR, aS int32
	var L, N, O, P int64
	aT = m.G0
	e = aT - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = -1
	L = -1
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l2))) = L
	d = e + 4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	N = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(d))) = N
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if Q < 0 {
		goto q
	}
	R = Q >> 5
r:
	if R <= 0 {
		goto k
	}
	i = 0
s:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if u < 0 {
		goto t
	}
	v = u >> 5
u:
	if uint32(v) <= uint32(i) {
		h = 65535
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u&2 != 0 {
		goto v
	}
	w = aW
w:
	S = w + i<<1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if f&63488 != 55296 {
		h = f
		goto a
	}
	if f&1024 == 0 {
		goto x
	}
	if i <= 0 {
		h = f
		goto a
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(S-2))))
	if V&64512 != 55296 {
		h = f
		goto a
	}
	h = f + V<<10 - 56613888
a:
	c = h
y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	O = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(d))) = O
	aX = m.G0
	b = aX - 96
	m.G0 = b
	aY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aY {
		goto l
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	W = 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	q = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if b == p {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < aZ {
		A = p
		goto c
	}
	if q != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	l = 0
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if ae == 15 {
		goto B
	}
	G = l
	H = ae
C:
	if 0 < H {
		t = H
		goto e
	}
	if G <= 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l3)))
	ao = G
	I = bi
D:
	if 0 < bj {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(J) < 224 {
		goto E
	}
	t = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
f:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if bl == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25407(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto g
	}
l:
	m.G0 = b + 96
	bo = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bo {
		goto m
	}
	as = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bp <= as {
		goto F
	}
	at = as
G:
	if at != 0 {
		goto H
	}
I:
	ax = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bx <= ax {
		goto J
	}
	ay = ax
K:
	if ay != 0 {
		goto L
	}
M:
	aA = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bB <= aA {
		goto N
	}
	aB = aA
O:
	if aB != 0 {
		goto P
	}
Q:
	aD = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bF <= aD {
		goto R
	}
	aE = aD
S:
	if aE != 0 {
		goto T
	}
U:
	aG = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bJ <= aG {
		goto V
	}
	aH = aG
W:
	if aH != 0 {
		goto X
	}
Y:
	K = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bN <= K {
		goto Z
	}
	aJ = K
aa:
	if aJ == 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	P = -1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(d))) = P
m:
	bR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bR {
		goto k
	}
	if base.B2i32(l1 == 213) == 0 {
		goto ad
	}
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bU & bV
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bW & bX
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bY & bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = b0 & b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = b2 & b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = b4 & b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = b6 & b7
af:
	if uint32(c) < 65536 {
		goto ag
	}
	aP = 2
ah:
	aQ = aP + i
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aR < 0 {
		goto ai
	}
	aS = aR >> 5
aj:
	if aQ < aS {
		i = aQ
		goto s
	}
k:
	m.G0 = e + 32
	return
q:
	R = aU
	goto r
t:
	v = aV
	goto u
v:
	w = l0 + 6
	goto w
x:
	T = i + 1
	if T == v {
		h = f
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(w+T<<1))))
	if U&64512 != 56320 {
		h = f
		goto a
	}
	c = f<<10 + U - 56613888
	goto y
z:
	l = 0
	goto d
c:
	l = A
	goto d
A:
	if uint32(c) <= 55295 {
		goto ak
	}
	if uint32(c) <= 65535 {
		goto al
	}
	if 1114111 < uint32(c) {
		r = 6052
		goto h
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[121]))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+a2<<1)+uint32(_consts[122]))))
	r = c&31 + a3<<2
h:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[122]))))
	Y = *(*int32)(unsafe.Add(a, uint32(a4<<2)+uint32(_consts[123])))
	Z = 1023
	aa = Y & Z
	ab = Y & 4095
	if uint32(ab) <= uint32(Z) {
		goto am
	}
	ac = aa << 1
	if 3072 <= uint32(ab) {
		goto an
	}
	ad = ac + 24133776
ao:
	x = ad
	y = q
	k = 1
ap:
	z = int32(*(*int16)(unsafe.Add(a, uint32(x))))
	if k-1 < W {
		goto aq
	}
	if 0 <= z {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 15
	A = k
	goto c
ak:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[122]))))
	r = c&31 + a0<<2
	goto h
al:
	if uint32(c) < 56320 {
		goto ar
	}
	X = 0
as:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+X)+uint32(_consts[122]))))
	r = c&31 + a1<<2
	goto h
ar:
	X = 640
	goto as
am:
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	l = 1
	goto d
an:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+uint32(_consts[124]))))
	ad = a5<<1 + 24133776
	goto ao
n:
	x = x + 2
	y = y + 4
	k = k + 1
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(y))) = z & 32767
	if z < 0 {
		A = k
		goto c
	}
	goto n
B:
	g = l
at:
	af = 7
	if g <= 0 {
		t = af
		goto e
	}
	n = Fn25405(m, g<<2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto g
	}
	if n == 0 {
		t = af
		goto e
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if a7 != 0 {
		goto au
	}
av:
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if b == B {
		goto aw
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < bb {
		F = B
		goto i
	}
	if 0 <= g {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	j = 0
b:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an == 15 {
		g = j
		goto at
	}
	G = j
	H = an
	goto C
g:
	return
au:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25407(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto g
	}
	goto av
aw:
	j = 0
	goto b
i:
	j = F
	goto b
o:
	if uint32(c) <= 55295 {
		goto az
	}
	if uint32(c) <= 65535 {
		goto aA
	}
	if 1114111 < uint32(c) {
		s = 6052
		goto j
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[121]))))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+be<<1)+uint32(_consts[122]))))
	s = c&31 + bf<<2
j:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[122]))))
	ah = *(*int32)(unsafe.Add(a, uint32(bg<<2)+uint32(_consts[123])))
	ai = 1023
	aj = ah & ai
	ak = ah & 4095
	if uint32(ak) <= uint32(ai) {
		goto aB
	}
	al = aj << 1
	if 3072 <= uint32(ak) {
		goto aC
	}
	am = al + 24133776
aD:
	C = am
	D = n
	o = 1
aE:
	E = int32(*(*int16)(unsafe.Add(a, uint32(C))))
	if o-1 < g {
		goto aF
	}
	if 0 <= E {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 15
	F = o
	goto i
ax:
	if n != 0 {
		goto o
	}
	if g == 0 {
		goto o
	}
	goto ay
az:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[122]))))
	s = c&31 + bc<<2
	goto j
aA:
	if uint32(c) < 56320 {
		goto aG
	}
	ag = 0
aH:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+ag)+uint32(_consts[122]))))
	s = c&31 + bd<<2
	goto j
aG:
	ag = 640
	goto aH
aB:
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(n))) = aj
		j = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 15
	j = 1
	goto b
aC:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(al)+uint32(_consts[124]))))
	am = bh<<1 + 24133776
	goto aD
p:
	C = C + 2
	D = D + 4
	o = o + 1
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(D))) = E & 32767
	if E < 0 {
		F = o
		goto i
	}
	goto p
E:
	ap = d + int32(uint32(J)>>3)&536870908
	bk = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = int32(int64(bk) | int64(aq<<(uint(J)%32)))
	ar = ao - aq
	if ar == 0 {
		goto f
	}
	ao = ar
	I = I + 4
	goto D
F:
	bq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	at = int32(uint32(bq)>>17) & 1
	goto G
H:
	br = *(*int32)(unsafe.Add(a, uint32(l3)))
	if br <= 0 {
		goto aI
	}
aJ:
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bt <= 0 {
		goto aK
	}
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bv <= 0 {
		goto aM
	}
aN:
	goto I
aI:
	au = e + 24
	bs = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bs | 4096
	goto aJ
aK:
	av = e + 16
	bu = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bu | 512
	goto aL
aM:
	aw = e + 16
	bw = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bw | 8388608
	goto aN
J:
	by = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ay = int32(uint32(by)>>20) & 1
	goto K
L:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bz <= 0 {
		goto aO
	}
aP:
	goto M
aO:
	az = e + 16
	bA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bA | 512
	goto aP
N:
	bC = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aB = int32(uint32(bC)>>22) & 1
	goto O
P:
	bD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bD <= 0 {
		goto aQ
	}
aR:
	goto Q
aQ:
	aC = e + 16
	bE = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bE | 512
	goto aR
R:
	bG = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aE = int32(uint32(bG)>>18) & 1
	goto S
T:
	bH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bH <= 0 {
		goto aS
	}
aT:
	goto U
aS:
	aF = e + 16
	bI = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bI | 8388608
	goto aT
V:
	bK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aH = int32(uint32(bK)>>5) & 1
	goto W
X:
	bL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bL <= 0 {
		goto aU
	}
aV:
	goto Y
aU:
	aI = e + 24
	bM = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bM | 4096
	goto aV
Z:
	bO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aJ = int32(uint32(bO)>>(uint(K)%32)) & 1
	goto aa
ab:
	aK = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bP <= aK {
		goto aW
	}
	aL = aK
aX:
	if aL == 0 {
		goto m
	}
	goto ac
aW:
	bQ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aL = int32(uint32(bQ)>>1) & 1
	goto aX
ad:
	aM = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bS <= aM {
		goto aY
	}
	aN = aM
aZ:
	aO = aN
a0:
	if aO != 0 {
		goto af
	}
	goto ae
aY:
	if !(224 <= uint32(l1)) {
		bT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(l1)>>3)&536870908)))
		aN = int32(uint32(bT)>>(uint(l1)%32)) & 1
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	aO = 0
	goto a0
ag:
	aP = 1
	goto ah
ai:
	aS = b8
	goto aj
}
func Fn25216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, b, c, E, d, F, G, H, I, k, J, K, l, n, L, o int32
	var N, O, p, P, Q, R, S, T, U, V, W, X, f, q, Y, r int32
	var s, t, u, h, Z, v, aa, ab, w, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, g, x, ao, ap, aq, ar, as, at, y, z, au int32
	var av, aw, ax, A, ay, B, C, az, aA, aB, aC, e, aD, aE, i, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, j, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Q, ad, af, ap, ar, au, az, aD, aI, aK, aM, aO, aT, aV, aX, aZ
	D = m.G0
	b = D - 736
	m.G0 = b
	c = Fn25211(m, b+404, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = Fn25211(m, b+136, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 24307284
	Fn25097(m, l1, l2, l3, b+72)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn26376(m, I, b+72)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if l < 0 {
		goto f
	}
	n = l >> 5
g:
	if n == 0 {
		goto c
	}
	L = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+676)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 24307284
	o = 68
	Fn25097(m, c+o, d+o, l3, b+672)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = Fn26376(m, O, b+672)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn26647(m, b+672)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if p != 0 {
		e = p
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+260)))
	if S != 0 {
		goto h
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+260)))
	if V == 0 {
		goto c
	}
	W = Fn25222(m, d, c, l3, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = W
i:
	if f == 0 {
		goto c
	}
	q = 4
	Fn25221(m, l0, c+q, d+q, l3, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = f
b:
	aD = Fn26647(m, b+72)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+264))
	if i != 0 {
		goto j
	}
k:
	aI = Fn26647(m, d+196)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn26647(m, d+132)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn26647(m, d+68)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn26647(m, d+4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if j != 0 {
		goto l
	}
d:
	aT = Fn26647(m, c+196)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn26647(m, c+132)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn26647(m, c+68)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn26647(m, c+4)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		m.G0 = b + 736
		return e
	}
a:
	return 0
c:
	r = 132
	s = 68
	t = d + s
	u = c + s
	h = 24307284
m:
	Fn25212(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
n:
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+676)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = h
	Fn25097(m, u, t, b+8, b+672)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Fn26376(m, ab, b+672)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn26647(m, b+672)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn26647(m, b+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if w != 0 {
		e = w
		goto b
	}
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+676)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = h
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+260)))
	if ai != 0 {
		goto o
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+260)))
	if al == 0 {
		goto e
	}
	am = Fn25222(m, d, c, b+672, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = am
p:
	if g == 0 {
		goto e
	}
	x = 4
	Fn25221(m, l0, c+x, d+x, b+672, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn26647(m, b+672)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = g
	goto b
f:
	n = K
	goto g
h:
	T = Fn25222(m, c, d, l3, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = T
	goto i
q:
	A = 0
	ay = *(*int32)(unsafe.Add(a, uint32(d)+140))
	B = int32(*(*int16)(unsafe.Add(a, uint32(d)+136)))
	if B < A {
		goto r
	}
	C = B >> 5
s:
	if C == 0 {
		e = A
		goto b
	}
	az = Fn26653(m, t, d+r)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+261)))
	*(*uint8)(unsafe.Add(a, uint32(d)+260)) = uint8(aB)
	Fn25213(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto m
e:
	ar = Fn26647(m, b+672)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+140))
	y = int32(*(*int16)(unsafe.Add(a, uint32(c)+136)))
	if y < 0 {
		goto t
	}
	z = y >> 5
u:
	if z != 0 {
		goto v
	}
	goto q
o:
	aj = Fn25222(m, c, d, b+672, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = aj
	goto p
t:
	z = at
	goto u
v:
	au = Fn26653(m, u, c+r)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+261)))
	*(*uint8)(unsafe.Add(a, uint32(c)+260)) = uint8(aw)
	Fn25213(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto n
r:
	C = ay
	goto s
j:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.T0[aG].(func(*base.Module, int32))(m, i)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto k
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	m.T0[aR].(func(*base.Module, int32))(m, j)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aq, o, ar, as, E, t, d, i, h, F, G, at, au, e, av, H int32
	var R, aw, S, ax, I, ay, az, T, U, J, aA, u, v, w, V, x int32
	var j, aB, aC, f, aD, K, W, aE, X, aF, L, aG, aH, Y, Z, N int32
	var aI, y, k, z, aa, c, g, ab, aJ, b, aK, aL, aM, ac, aN, aO int32
	var A, B, aP, aQ, ad, C, O, aR, l, aS, aT, aU, aV, ae, af, aW int32
	var ag, ah, aX, aY, p, aZ, a0, a1, a2, a3, a4, a5, D, a6, a7, ai int32
	var a8, aj, ak, a9, ba, q, bb, al, bc, bd, be, r, bf, bg, am, bh int32
	var bi, bj, bk, bl, bm, bn, bo, s, bp, bq, br, bs, n, an, P, bt int32
	var bu, bv, bw, Q, ao, ap int32
	_, _, _, _, _ = aX, a4, a9, bp, br
	aq = m.G0
	o = aq - 16
	m.G0 = o
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = t
	i = ar
	h = as
c:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	if d == i {
		goto q
	}
	if d <= t {
		w = d
		goto j
	}
	F = d
r:
	G = F - 1
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+40))
	e = m.T0[au].(func(*base.Module, int32, int32) int32)(m, l1, G)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	H = o + 12
	R = -1
	if H == 0 {
		u = R
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 0 < aw {
		u = R
		goto d
	}
	if 1114112 <= uint32(e) {
		goto s
	}
	if uint32(e) <= 55295 {
		I = int32(uint32(e)>>4)&268435454 + 24183168
		goto k
	}
	if uint32(e) < 56320 {
		goto t
	}
	S = 0
u:
	if uint32(e) <= 65535 {
		I = int32(uint32(e)>>4)&268435454 + S + 24183168
		goto k
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[121]))))
	I = int32(uint32(e)>>4)&126 + ax<<1 + 24183168
k:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<3+e&31<<1)+uint32(_consts[122]))))
	T = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[123])))
	U = T & 1023
	J = T & 4095
	if uint32(J) < 1024 {
		u = U
		goto d
	}
	if uint32(J) < 2048 {
		goto v
	}
	if uint32(J) < 3072 {
		goto w
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[125]))))
	u = aA
d:
	v = u
e:
	if 1 < uint32(v) {
		w = F
		goto j
	}
	if t < G {
		F = G
		goto r
	}
	w = t
j:
	V = -1
	if i <= d {
		c = d
		g = V
		goto l
	}
	x = d
	j = V
x:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	f = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l1, x)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	K = o + 12
	W = -1
	if K == 0 {
		y = W
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 0 < aE {
		y = W
		goto f
	}
	if 1114112 <= uint32(f) {
		goto y
	}
	if uint32(f) <= 55295 {
		L = int32(uint32(f)>>4)&268435454 + 24183168
		goto m
	}
	if uint32(f) < 56320 {
		goto z
	}
	X = 0
A:
	if uint32(f) <= 65535 {
		L = int32(uint32(f)>>4)&268435454 + X + 24183168
		goto m
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>10)&4194302)+uint32(_consts[121]))))
	L = int32(uint32(f)>>4)&126 + aF<<1 + 24183168
m:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<3+f&31<<1)+uint32(_consts[122]))))
	Y = *(*int32)(unsafe.Add(a, uint32(aH<<2)+uint32(_consts[123])))
	Z = Y & 1023
	N = Y & 4095
	if uint32(N) < 1024 {
		y = Z
		goto f
	}
	if uint32(N) < 2048 {
		goto B
	}
	if uint32(N) < 3072 {
		goto C
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[125]))))
	y = aI
f:
	k = y
g:
	if uint32(k) < 2 {
		z = j
		goto n
	}
	if j == -1 {
		goto D
	}
	if k != j {
		c = x
		g = j
		goto l
	}
	z = j
n:
	aa = x + 1
	if i != aa {
		x = aa
		j = z
		goto x
	}
	c = i
	g = z
l:
	if c <= E {
		d = c
		goto c
	}
	ab = 0
	aJ = m.G0
	b = aJ - 144
	m.G0 = b
	if g == -1 {
		n = ab
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if g == aK {
		n = ab
		goto h
	}
	Fn26494(m, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ac = Fn26376(m, aM, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn27779(m, aO)
	a = m.M
	if ac != 0 {
		n = ac
		goto h
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	if 212 < uint32(g) {
		C = A
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[127])))
	if B == 0 {
		C = A
		goto i
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(B)+uint32(_consts[128]))))
	if aP <= 0 {
		C = A
		goto i
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[129]))))
	if aQ != 0 {
		goto E
	}
	ad = 0
F:
	C = ad
i:
	O = Fn26638(m, b+72, C, -1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	l = Fn26640(m, b+8, O)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+142)) = uint16(aT)
	aU = Fn26628(m, l, b+142, 0, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ae = l0 + 80
	af = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(l0)+84)))
	if ag < af {
		goto G
	}
	ah = ag >> 5
H:
	aX = Fn26686(m, aU, ae, af, ah)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	p = Fn25307(m, l, b+136)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if p != 0 {
		goto I
	}
J:
	if p != 0 {
		goto K
	}
L:
	a4 = Fn26653(m, l, O)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	D = 0
	a6 = Fn26628(m, l, 23947568, D, -1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ai = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(l0)+84)))
	if aj < ai {
		goto M
	}
	ak = aj >> 5
N:
	a9 = Fn26686(m, a6, ae, ai, ak)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23947568
	q = Fn25307(m, l, b+136)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if q == 0 {
		goto o
	}
	if al <= 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m.T0[bd].(func(*base.Module, int32))(m, q)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	s = D
b:
	bp = Fn26647(m, l)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = Fn26647(m, O)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	n = s
h:
	m.G0 = b + 144
	if n == 0 {
		goto O
	}
	if w < E {
		goto P
	}
	an = w
Q:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = an
	if h < c {
		goto R
	}
	P = c
S:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = P
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+44))
	m.T0[bu].(func(*base.Module, int32, int32, int32, int32))(m, n, l1, l2, base.B2i32(l3 != 0)&base.B2i32(h <= c))
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Q = bw - P
	ao = Q + h
	if c < h {
		d = c + Q
		i = Q + i
		h = ao
		goto c
	}
	ap = ao
T:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ap
	m.G0 = o + 16
	return
q:
	ap = h
	goto T
a:
	return
s:
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	v = -1
	goto e
t:
	S = 640
	goto u
v:
	v = 0
	goto e
w:
	v = 1
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	k = -1
	goto g
z:
	X = 640
	goto A
B:
	k = 0
	goto g
C:
	k = 1
	goto g
D:
	z = k
	goto n
E:
	ad = B + 24011729
	goto F
G:
	ah = aW
	goto H
p:
	Fn26494(m, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	am = Fn26376(m, bg, g)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if am == 0 {
		goto U
	}
	bl = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn27779(m, bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	m.T0[bn].(func(*base.Module, int32))(m, r)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	s = am
	goto b
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a0 <= 0 {
		r = p
		goto p
	}
	goto J
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.T0[a2].(func(*base.Module, int32))(m, p)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto L
M:
	ak = a8
	goto N
o:
	if q == 0 {
		s = D
		goto b
	}
	if 0 < al {
		s = D
		goto b
	}
	r = q
	goto p
U:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn26381(m, bi, g, r, b+136)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn27779(m, bk)
	a = m.M
	s = r
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c
	d = c
	goto c
P:
	an = E
	goto Q
R:
	P = h
	goto S
}
func Fn25304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, b, G, aj, ak, al, am, H, I, c, j, J, K, an, ao, L int32
	var ap, aq, ar, as, at, N, O, k, f, P, Q, au, av, R, aw, ax int32
	var ay, az, aA, aB, S, o, aC, d, e, l, aD, aE, p, aF, aG, aH int32
	var aI, T, U, aJ, aK, aL, aM, q, V, g, i, W, r, s, X, t int32
	var aN, aO, aP, u, h, n, Y, aQ, aR, aS, aT, aU, aV, aW, Z, aX int32
	var aY, aZ, a0, v, w, x, y, aa, ab, a1, a2, a3, a4, z, ac, ad int32
	var A, a5, ae, a6, a7, a8, a9, ba, bb, bc, bd, B, C, be, af, ag int32
	var D, E, bf, ah, F int32
	_, _ = aV, a9
	ai = m.G0
	b = ai + -64
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l4 != 0 {
		goto b
	}
	if G != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	m.T0[ak].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
h:
	m.G0 = b - -64
	return
b:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	H = 24307284
	I = base.B2i32(G == 0)
	c = am
i:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I&1 != 0 {
		d = j
		goto c
	}
	if c <= j {
		f = j
		goto d
	}
	J = j
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+40))
	L = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, l1, J)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, K, L)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as != 0 {
		f = N
		goto d
	}
	if uint32(L) < 65536 {
		goto k
	}
	O = 2
l:
	k = N + O
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = k
	if k < c {
		J = k
		goto j
	}
	f = k
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = f
	if c <= f {
		d = f
		goto c
	}
	P = f
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+40))
	R = m.T0[av].(func(*base.Module, int32, int32) int32)(m, l1, P)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, Q, R)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto n
	}
o:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = aC
c:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if e == d {
		F = c
		goto e
	}
	if c <= e {
		goto p
	}
	l = 0
q:
	if l4 == 0 {
		goto f
	}
	if l == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	p = m.T0[aE].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	m.T0[aH].(func(*base.Module, int32, int32, int32, int32))(m, l1, d, e, p)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+40))
	aL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l1, U)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if uint32(aL) < 65536 {
		goto r
	}
	q = 2
s:
	V = q + U
	if V <= e {
		goto t
	}
	ad = d
	A = T
u:
	a5 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	ae = A + p
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	m.T0[a7].(func(*base.Module, int32, int32, int32, int32))(m, l1, ae, ae+(e-d), b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn26647(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	af = ad
	ag = A
v:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = af
	D = ag
g:
	E = c + D
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if bf == 0 {
		F = E
		goto e
	}
	ah = 0
	if l == ah {
		I = ah
		c = E
		goto i
	}
	F = E
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = F
	goto h
a:
	return
k:
	O = 1
	goto l
n:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(R) < 65536 {
		goto w
	}
	S = 2
x:
	o = aB + S
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = o
	if o < c {
		P = o
		goto m
	}
	goto o
w:
	S = 1
	goto x
p:
	l = l3
	goto q
f:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+40))
	m.T0[bc].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	C = B - e
	if l3 != 0 {
		D = C
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if be == B {
		D = C
		goto g
	}
	af = B
	ag = C
	goto v
r:
	q = 1
	goto s
t:
	g = d
	i = V
	W = q
	r = e
	s = T
	X = 0
	t = p
y:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = i
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+40))
	m.T0[aO].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	u = W + X
	h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	n = h - i
	Y = n + t
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != aQ {
		goto z
	}
	v = h
	w = h
	x = r + n
	y = s + n
	aa = 0
	ab = u + Y
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+40))
	a3 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l1, w)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if uint32(a3) < 65536 {
		goto B
	}
	z = 2
C:
	ac = z + w
	if ac <= x {
		g = v
		i = ac
		W = z
		r = x
		s = y
		X = aa
		t = ab
		goto y
	}
	ad = v
	A = y
	goto u
z:
	aR = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	m.T0[aT].(func(*base.Module, int32, int32, int32, int32))(m, l1, g, h, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn26647(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Z = Y + (g - h)
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	m.T0[aY].(func(*base.Module, int32, int32, int32, int32))(m, l1, Z, Z+u, g)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a0 - n
	v = g
	w = i
	x = r
	y = s
	aa = u
	ab = t
	goto A
B:
	z = 1
	goto C
}
func Fn25584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dm, b, dn, do, bD, E, aV, bE, bF, bG, aW, aX, bH, bI, aa, ab int32
	var aY, ac, aZ, a0, bJ, n, ad, ae, af, dp, bK, bL, bM, bN, o, bO int32
	var a1, bP, bQ, dq, bR, F, G, bS, ag, ah, a2, ai, a3, a4, bT, p int32
	var aj, ak, al, dr, bU, bV, bW, bX, q, bY, a5, bZ, b0, ds, b1, H int32
	var I, a6, a7, b2, b3, am, an, a8, ao, a9, ba, b4, r, ap, aq, ar int32
	var dt, b5, b6, b7, b8, s, b9, bb, ca, cb, du, cc, J, K, bc, as int32
	var at, bd, au, be, bf, cd, t, av, aw, ax, dv, ce, cf, cg, ch, u int32
	var ci, bg, cj, ck, dw, cl, L, N, cm, cn, d, dx, e, dy, dz, dA int32
	var co, cp, cq, dB, f, dC, dD, dE, dF, dG, dH, dI, bh, cr, bi, bj int32
	var cs, ct, ay, az, bk, aA, bl, bm, cu, v, aB, aC, aD, dJ, cv, cw int32
	var cx, cy, w, cz, bn, cA, cB, dK, cC, O, P, bo, aE, aF, bp, aG int32
	var bq, br, cD, x, aH, aI, aJ, dL, cE, cF, cG, cH, y, cI, bs, cJ int32
	var cK, dM, cL, Q, R, cM, cN, g, dN, h, dO, dP, dQ, cO, cP, cQ int32
	var dR, z, dS, dT, S, aK, bt, aL, bu, bv, cR, A, aM, aN, aO, dU int32
	var cS, cT, cU, cV, B, cW, bw, cX, cY, dV, cZ, T, U, c0, c1, i int32
	var dW, j, dX, dY, dZ, c2, c3, c4, d0, V, bx, c5, aP, aQ, by, aR int32
	var bz, bA, c6, C, aS, aT, aU, d1, c7, c8, c9, da, D, db, bB, dc int32
	var dd, d2, de, W, X, df, dg, k, d3, l, d4, d5, d6, dh, di, dj int32
	var d7, Y, c, d8, d9 int32
	var ea, bC, dk, Z, dl int64
	_ = d8
	dm = m.G0
	b = dm - 16
	m.G0 = b
	dn = Fn27948(m, l1, 8882867)
	a = m.M
	do = Fn27948(m, l2, 8389298)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	ea = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ea
	if dn != 0 {
		goto T
	}
	E = 9355702
U:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	bE = aV - 97
	if 25 < uint32(bE) {
		goto x
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if bF == 0 {
		goto x
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l0+bE<<3)+56))
	if bC == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD + base.I32_wrap_i64(bC)
	bG = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(int64(uint64(bC)>>59)) - bG
	aW = E + bG
	aX = bF
V:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if bH != 0 {
		goto W
	}
	bS = (aX | 128) & 255
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ag == 0 {
		goto X
	}
	ah = ag + 1
	a2 = int32(uint32(bS)>>23)&256 + bS
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= a3 {
		goto Y
	}
	if 16 <= uint32(ai) {
		goto Z
	}
	bZ = ai
	b0 = ah
aa:
	ds = Fn25358(m, b, b0, bZ, a2)
	a = m.M
	I = ds
k:
	switch I - 1 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto b
	default:
	}
l:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dk = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dC + base.I32_wrap_i64(dk)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(int64(uint64(dk)>>59)) - 2
	Z = 0
Q:
	if do != 0 {
		goto ab
	}
	bh = 9355702
ac:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if cr != 0 {
		goto ad
	}
	bo = 42
ae:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aE == 0 {
		goto af
	}
	aF = aE + 1
	bp = int32(uint32(bo)>>23)&256 + bo
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bq {
		goto ag
	}
	if 16 <= uint32(aG) {
		goto ah
	}
	cJ = aG
	cK = aF
ai:
	dM = Fn25358(m, b, cK, cJ, bp)
	a = m.M
	R = dM
m:
	switch R - 1 {
	case 0:
		goto b
	case 1:
		goto aj
	case 2:
		c = 1
		goto a
	default:
	}
R:
	if Z == 0 {
		goto ak
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = dT + base.I32_wrap_i64(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(int64(uint64(Z)>>59)) - 2
	if S == 0 {
		goto al
	}
	aK = S + 1
	bt = 42
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bu {
		goto am
	}
	if 16 <= uint32(aL) {
		goto an
	}
	cX = aL
	cY = aK
ao:
	dV = Fn25358(m, b, cY, cX, bt)
	a = m.M
	U = dV
n:
	switch U - 2 {
	case 0:
		goto ap
	case 1:
		c = 1
		goto a
	default:
	}
b:
	c5 = 0
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aP == c5 {
		goto aq
	}
	aQ = aP + 1
	by = 42
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bz {
		goto ar
	}
	if 16 <= uint32(aR) {
		goto as
	}
	dc = aR
	dd = aQ
at:
	d2 = Fn25358(m, b, dd, dc, by)
	a = m.M
	X = d2
o:
	switch X - 1 {
	case 0:
		c = c5
		goto a
	case 1:
		goto au
	case 2:
		goto av
	default:
	}
	c = -1
a:
	d8 = Fn23371(m, b)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto aw
	}
	m.G0 = b + 16
	return c
O:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = base.I64_extend_i32_s(dG-dH) | base.I64_extend_i32_u(dI+2)<<59
	goto Q
ax:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch f {
	case 0:
		Z = base.I64_extend_i32_s(dD-dE) | base.I64_extend_i32_u(dF+2)<<59
		goto Q
	case 1:
		goto b
	default:
		c = f
		goto a
	}
P:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cn = 1
	d = cm + cn
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	e = int32(uint32(dx) >> (uint(cn) % 32))
	if e <= 80 {
		goto ay
	}
	if uint32(e) <= 107 {
		goto az
	}
	if uint32(e) <= 125 {
		goto aA
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if e == 126 {
		goto aB
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	f = dB | (cp<<16 | cq<<24 | co<<8)
p:
	if 0 <= f {
		goto ax
	}
	goto l
x:
	if aV != 0 {
		goto aC
	}
	bc = 42
aD:
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if as == 0 {
		goto aE
	}
	at = as + 1
	bd = int32(uint32(bc)>>23)&256 + bc
	au = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= be {
		goto aF
	}
	if 16 <= uint32(au) {
		goto aG
	}
	cj = au
	ck = at
aH:
	dw = Fn25358(m, b, ck, cj, bd)
	a = m.M
	N = dw
q:
	switch N - 1 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto b
	default:
		goto l
	}
T:
	E = l1
	goto U
W:
	bI = aX & 255
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aa == 0 {
		goto aI
	}
	ab = aa + 1
	aY = int32(uint32(bI)>>23)&256 + bI
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= aZ {
		goto aJ
	}
	if 16 <= uint32(ac) {
		goto aK
	}
	bP = ac
	bQ = ab
aL:
	dq = Fn25358(m, b, bQ, bP, aY)
	a = m.M
	G = dq
r:
	if G&1 != 0 {
		aW = aW + 1
		aX = bH
		goto V
	}
	goto l
aI:
	G = 0
	goto r
c:
	G = F
	goto r
y:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bR
	F = bR
	goto c
aJ:
	if ac != aY {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ - a0
	if aZ != 0 {
		F = a0
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if uint32(bJ) < 32 {
		F = a0
		goto c
	}
	G = bJ&1 ^ 3
	goto r
aK:
	n = ac
	ad = aa
	ae = ab
aM:
	af = n & 255
	if uint32(af) <= 31 {
		goto aN
	}
	if n&1 != 0 {
		goto y
	}
	if uint32(af) < 162 {
		o = ae
		goto z
	}
	if uint32(af) <= 215 {
		o = ad + 2
		goto z
	}
	if uint32(af) <= 251 {
		o = ad + 3
		goto z
	}
	bN = 1
	o = ae + int32(uint32(n)>>(uint(bN)%32))&bN + 3
z:
	bO = o + 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 16 <= uint32(a1) {
		n = a1
		ad = o
		ae = bO
		goto aM
	}
	bP = a1
	bQ = bO
	goto aL
aN:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aY != dp {
		goto y
	}
	bK = ad + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n - 17
	bL = 1
	if n&255 != 16 {
		F = bL
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if uint32(bM) < 32 {
		F = bL
		goto c
	}
	G = bM&1 ^ 3
	goto r
X:
	I = 0
	goto k
d:
	I = H
	goto k
A:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b1
	H = b1
	goto d
Y:
	if ai != a2 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3 - a4
	if a3 != 0 {
		H = a4
		goto d
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if uint32(bT) < 32 {
		H = a4
		goto d
	}
	I = bT&1 ^ 3
	goto k
Z:
	p = ai
	aj = ag
	ak = ah
aO:
	al = p & 255
	if uint32(al) <= 31 {
		goto aP
	}
	if p&1 != 0 {
		goto A
	}
	if uint32(al) < 162 {
		q = ak
		goto B
	}
	if uint32(al) <= 215 {
		q = aj + 2
		goto B
	}
	if uint32(al) <= 251 {
		q = aj + 3
		goto B
	}
	bX = 1
	q = ak + int32(uint32(p)>>(uint(bX)%32))&bX + 3
B:
	bY = q + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if 16 <= uint32(a5) {
		p = a5
		aj = q
		ak = bY
		goto aO
	}
	bZ = a5
	b0 = bY
	goto aa
aP:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a2 != dr {
		goto A
	}
	bU = aj + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p - 17
	bV = 1
	if p&255 != 16 {
		H = bV
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if uint32(bW) < 32 {
		H = bV
		goto d
	}
	I = bW&1 ^ 3
	goto k
aC:
	a6 = E + 1
	a7 = aV
aQ:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if b2 == 0 {
		bc = (a7 | 128) & 255
		goto aD
	}
	b3 = a7 & 255
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if am == 0 {
		goto aR
	}
	an = am + 1
	a8 = int32(uint32(b3)>>23)&256 + b3
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= a9 {
		goto aS
	}
	if 16 <= uint32(ao) {
		goto aT
	}
	ca = ao
	cb = an
aU:
	du = Fn25358(m, b, cb, ca, a8)
	a = m.M
	K = du
s:
	if K&1 != 0 {
		a6 = a6 + 1
		a7 = b2
		goto aQ
	}
	goto l
aR:
	K = 0
	goto s
e:
	K = J
	goto s
C:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	J = cc
	goto e
aS:
	if ao != a8 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9 - ba
	if a9 != 0 {
		J = ba
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if uint32(b4) < 32 {
		J = ba
		goto e
	}
	K = b4&1 ^ 3
	goto s
aT:
	r = ao
	ap = am
	aq = an
aV:
	ar = r & 255
	if uint32(ar) <= 31 {
		goto aW
	}
	if r&1 != 0 {
		goto C
	}
	if uint32(ar) < 162 {
		s = aq
		goto D
	}
	if uint32(ar) <= 215 {
		s = ap + 2
		goto D
	}
	if uint32(ar) <= 251 {
		s = ap + 3
		goto D
	}
	b8 = 1
	s = aq + int32(uint32(r)>>(uint(b8)%32))&b8 + 3
D:
	b9 = s + 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 16 <= uint32(bb) {
		r = bb
		ap = s
		aq = b9
		goto aV
	}
	ca = bb
	cb = b9
	goto aU
aW:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if a8 != dt {
		goto C
	}
	b5 = ap + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r - 17
	b6 = 1
	if r&255 != 16 {
		J = b6
		goto e
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if uint32(b7) < 32 {
		J = b6
		goto e
	}
	K = b7&1 ^ 3
	goto s
aE:
	N = 0
	goto q
f:
	N = L
	goto q
E:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cl
	L = cl
	goto f
aF:
	if au != bd {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be - bf
	if be != 0 {
		L = bf
		goto f
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if uint32(cd) < 32 {
		L = bf
		goto f
	}
	N = cd&1 ^ 3
	goto q
aG:
	t = au
	av = as
	aw = at
aX:
	ax = t & 255
	if uint32(ax) <= 31 {
		goto aY
	}
	if t&1 != 0 {
		goto E
	}
	if uint32(ax) < 162 {
		u = aw
		goto F
	}
	if uint32(ax) <= 215 {
		u = av + 2
		goto F
	}
	if uint32(ax) <= 251 {
		u = av + 3
		goto F
	}
	ch = 1
	u = aw + int32(uint32(t)>>(uint(ch)%32))&ch + 3
F:
	ci = u + 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 16 <= uint32(bg) {
		t = bg
		av = u
		aw = ci
		goto aX
	}
	cj = bg
	ck = ci
	goto aH
aY:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bd != dv {
		goto E
	}
	ce = av + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t - 17
	cf = 1
	if t&255 != 16 {
		L = cf
		goto f
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if uint32(cg) < 32 {
		L = cf
		goto f
	}
	N = cg&1 ^ 3
	goto q
ay:
	f = e - 16
	goto p
az:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	f = dy | e<<8 - 20736
	goto p
aA:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	f = dz | (e<<16 | dA<<8) - 7077888
	goto p
aB:
	f = cp<<8 | cq<<16 | co
	goto p
S:
	if 0 < bx {
		c = bx
		goto a
	}
	goto b
ab:
	bh = l2
	goto ac
ad:
	bi = bh + 1
	bj = cr
aZ:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if cs == 0 {
		bo = (bj | 128) & 255
		goto ae
	}
	ct = bj & 255
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ay == 0 {
		goto a0
	}
	az = ay + 1
	bk = int32(uint32(ct)>>23)&256 + ct
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= bl {
		goto a1
	}
	if 16 <= uint32(aA) {
		goto a2
	}
	cA = aA
	cB = az
a3:
	dK = Fn25358(m, b, cB, cA, bk)
	a = m.M
	P = dK
t:
	if P&1 != 0 {
		bi = bi + 1
		bj = cs
		goto aZ
	}
	goto R
a0:
	P = 0
	goto t
g:
	P = O
	goto t
G:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cC
	O = cC
	goto g
a1:
	if aA != bk {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl - bm
	if bl != 0 {
		O = bm
		goto g
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if uint32(cu) < 32 {
		O = bm
		goto g
	}
	P = cu&1 ^ 3
	goto t
a2:
	v = aA
	aB = ay
	aC = az
a4:
	aD = v & 255
	if uint32(aD) <= 31 {
		goto a5
	}
	if v&1 != 0 {
		goto G
	}
	if uint32(aD) < 162 {
		w = aC
		goto H
	}
	if uint32(aD) <= 215 {
		w = aB + 2
		goto H
	}
	if uint32(aD) <= 251 {
		w = aB + 3
		goto H
	}
	cy = 1
	w = aC + int32(uint32(v)>>(uint(cy)%32))&cy + 3
H:
	cz = w + 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 16 <= uint32(bn) {
		v = bn
		aB = w
		aC = cz
		goto a4
	}
	cA = bn
	cB = cz
	goto a3
a5:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bk != dJ {
		goto G
	}
	cv = aB + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v - 17
	cw = 1
	if v&255 != 16 {
		O = cw
		goto g
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if uint32(cx) < 32 {
		O = cw
		goto g
	}
	P = cx&1 ^ 3
	goto t
aj:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cN = 1
	g = cM + cN
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	h = int32(uint32(dN) >> (uint(cN) % 32))
	if h <= 80 {
		goto a6
	}
	if uint32(h) <= 107 {
		goto a7
	}
	if uint32(h) <= 125 {
		goto a8
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h == 126 {
		goto a9
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	z = dR | (cP<<16 | cQ<<24 | cO<<8)
u:
	if 0 <= z {
		bx = z
		goto S
	}
	goto R
af:
	R = 0
	goto m
h:
	R = Q
	goto m
I:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cL
	Q = cL
	goto h
ag:
	if aG != bp {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	br = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq - br
	if bq != 0 {
		Q = br
		goto h
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if uint32(cD) < 32 {
		Q = br
		goto h
	}
	R = cD&1 ^ 3
	goto m
ah:
	x = aG
	aH = aE
	aI = aF
ba:
	aJ = x & 255
	if uint32(aJ) <= 31 {
		goto bb
	}
	if x&1 != 0 {
		goto I
	}
	if uint32(aJ) < 162 {
		y = aI
		goto J
	}
	if uint32(aJ) <= 215 {
		y = aH + 2
		goto J
	}
	if uint32(aJ) <= 251 {
		y = aH + 3
		goto J
	}
	cH = 1
	y = aI + int32(uint32(x)>>(uint(cH)%32))&cH + 3
J:
	cI = y + 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if 16 <= uint32(bs) {
		x = bs
		aH = y
		aI = cI
		goto ba
	}
	cJ = bs
	cK = cI
	goto ai
bb:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bp != dL {
		goto I
	}
	cE = aH + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x - 17
	cF = 1
	if x&255 != 16 {
		Q = cF
		goto h
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if uint32(cG) < 32 {
		Q = cF
		goto h
	}
	R = cG&1 ^ 3
	goto m
a6:
	z = h - 16
	goto u
a7:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = dO | h<<8 - 20736
	goto u
a8:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = dP | (h<<16 | dQ<<8) - 7077888
	goto u
a9:
	z = cP<<8 | cQ<<16 | cO
	goto u
ak:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dl = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dS + base.I32_wrap_i64(dl)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(int64(uint64(dl)>>59)) - 2
	goto b
ap:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c1 = 1
	i = c0 + c1
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	j = int32(uint32(dW) >> (uint(c1) % 32))
	if j <= 80 {
		goto bc
	}
	if uint32(j) <= 107 {
		goto bd
	}
	if uint32(j) <= 125 {
		goto be
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if j == 126 {
		goto bf
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	V = d0 | (c3<<16 | c4<<24 | c2<<8)
v:
	bx = V
	goto S
al:
	U = 0
	goto n
i:
	U = T
	goto n
K:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cZ
	T = cZ
	goto i
am:
	if aL != bt {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu - bv
	if bu != 0 {
		T = bv
		goto i
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if uint32(cR) < 32 {
		T = bv
		goto i
	}
	U = cR&1 ^ 3
	goto n
an:
	A = aL
	aM = S
	aN = aK
bg:
	aO = A & 255
	if uint32(aO) <= 31 {
		goto bh
	}
	if A&1 != 0 {
		goto K
	}
	if uint32(aO) < 162 {
		B = aN
		goto L
	}
	if uint32(aO) <= 215 {
		B = aM + 2
		goto L
	}
	if uint32(aO) <= 251 {
		B = aM + 3
		goto L
	}
	cV = 1
	B = aN + int32(uint32(A)>>(uint(cV)%32))&cV + 3
L:
	cW = B + 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if 16 <= uint32(bw) {
		A = bw
		aM = B
		aN = cW
		goto bg
	}
	cX = bw
	cY = cW
	goto ao
bh:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bt != dU {
		goto K
	}
	cS = aM + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A - 17
	cT = 1
	if A&255 != 16 {
		T = cT
		goto i
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if uint32(cU) < 32 {
		T = cT
		goto i
	}
	U = cU&1 ^ 3
	goto n
bc:
	V = j - 16
	goto v
bd:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	V = dX | j<<8 - 20736
	goto v
be:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	V = dY | (j<<16 | dZ<<8) - 7077888
	goto v
bf:
	V = c3<<8 | c4<<16 | c2
	goto v
au:
	df = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dg = 1
	k = df + dg
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	l = int32(uint32(d3) >> (uint(dg) % 32))
	if l <= 80 {
		goto bi
	}
	if uint32(l) <= 107 {
		goto bj
	}
	if uint32(l) <= 125 {
		goto bk
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l == 126 {
		goto bl
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	Y = d7 | (di<<16 | dj<<24 | dh<<8)
w:
	c = Y
	goto a
av:
	c = 1
	goto a
aq:
	X = 0
	goto o
j:
	X = W
	goto o
M:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = de
	W = de
	goto j
ar:
	if aR != by {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz - bA
	if bz != 0 {
		W = bA
		goto j
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if uint32(c6) < 32 {
		W = bA
		goto j
	}
	X = c6&1 ^ 3
	goto o
as:
	C = aR
	aS = aP
	aT = aQ
bm:
	aU = C & 255
	if uint32(aU) <= 31 {
		goto bn
	}
	if C&1 != 0 {
		goto M
	}
	if uint32(aU) < 162 {
		D = aT
		goto N
	}
	if uint32(aU) <= 215 {
		D = aS + 2
		goto N
	}
	if uint32(aU) <= 251 {
		D = aS + 3
		goto N
	}
	da = 1
	D = aT + int32(uint32(C)>>(uint(da)%32))&da + 3
N:
	db = D + 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if 16 <= uint32(bB) {
		C = bB
		aS = D
		aT = db
		goto bm
	}
	dc = bB
	dd = db
	goto at
bn:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if by != d1 {
		goto M
	}
	c7 = aS + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C - 17
	c8 = 1
	if C&255 != 16 {
		W = c8
		goto j
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if uint32(c9) < 32 {
		W = c8
		goto j
	}
	X = c9&1 ^ 3
	goto o
bi:
	Y = l - 16
	goto w
bj:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	Y = d4 | l<<8 - 20736
	goto w
bk:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	Y = d5 | (l<<16 | d6<<8) - 7077888
	goto w
bl:
	Y = di<<8 | dj<<16 | dh
	goto w
aw:
	return 0
}
func Fn26095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, h, b, i, w, x, s, P, d, j, Q, R, S, T, y, U int32
	var z, V, A, W, t, e, k, X, Y, Z, aa, B, ab, C, ac, l int32
	var ad, ae, af, u, v, D, c, E, F, n, ag, ah, ai, o, p, aj int32
	var ak, f, q, al, am, an, ao, G, ap, H, aq, I, ar, g, r, as int32
	var at, au, av, J, aw, K, ax, L, ay, az, N int32
	_ = ay
	O = m.G0
	h = O - 16
	m.G0 = h
	if 6 <= l2 {
		goto e
	}
	c = l1
	E = l2
f:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	n = F & 32767
	if uint32(n) < 16384 {
		o = n
		p = c + 4
		goto b
	}
	if n != 32767 {
		goto g
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = ah | ai<<16
	p = c + 8
b:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if -1 <= q {
		goto h
	}
i:
	am = Fn27028(m, f, q+1, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = ao
k:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(ap+G<<2))) = (p - ak) >> (uint(H) % 32)
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq + H
j:
	I = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if -1 <= r {
		goto l
	}
m:
	at = Fn27028(m, g, r+1, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = av
o:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if I < 0 {
		goto p
	}
	K = I >> 5
q:
	*(*int32)(unsafe.Add(a, uint32(aw+J<<2))) = E<<16 - 65536 | K
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ax + 1
n:
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(aj)
	L = 0
	ay = Fn26628(m, l0+24, h+14, L, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if base.I32_extend16_s(F) < 0 {
		goto r
	}
	N = p + o<<1
s:
	m.G0 = h + 16
	return N
e:
	b = l1
	i = l2
t:
	w = b + 4
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(x) < 64512 {
		s = w
		goto c
	}
	if x == 65535 {
		s = b + 8
		goto c
	}
	s = b + 6
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if -1 <= j {
		goto u
	}
v:
	R = Fn27028(m, d, j+1, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = T
x:
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(U+y<<2))) = (s - P) >> (uint(z) % 32)
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V + z
w:
	A = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = int32(uint32(i) >> 1)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if -1 <= k {
		goto y
	}
z:
	Y = Fn27028(m, e, k+1, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = aa
B:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A < 0 {
		goto C
	}
	C = A >> 5
D:
	*(*int32)(unsafe.Add(a, uint32(ab+B<<2))) = (i-t)<<16 | C
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac + 1
A:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(l) < 64512 {
		u = l
		v = w
		goto d
	}
	if l == 65535 {
		goto E
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	u = af | l<<16 + 67108864
	v = b + 6
d:
	D = v + u<<1
	if 11 < uint32(i) {
		b = D
		i = t
		goto t
	}
	c = D
	E = t
	goto f
u:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j < Q {
		y = j
		goto x
	}
	goto v
a:
	return 0
y:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k < X {
		B = k
		goto B
	}
	goto z
C:
	C = W
	goto D
E:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	u = ad | ae<<16
	v = b + 8
	goto d
g:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = ag | n<<16 - 1073741824
	p = c + 6
	goto b
h:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q < al {
		G = q
		goto k
	}
	goto i
l:
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if r < as {
		J = r
		goto o
	}
	goto m
p:
	K = ar
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	N = L
	goto s
}
func Fn26161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, aJ, l, c, d, F, G, H, I, J, Y, Z, aa, ab, g, h int32
	var aK, e, ac, b, ad, ae, K, i, L, n, af, N, ag, ah, t, u int32
	var ai, aj, aL, o, f, p, ak, q, aM, al, v, am, w, an, x, y int32
	var z, A, aN, O, P, ao, ap, Q, j, R, r, aq, S, ar, as, B int32
	var C, at, au, aO, av, aP, aw, ax, aQ, ay, az, aA, T, k, U, s int32
	var aB, V, aC, aD, D, E, aE, aF, aR, aS, aG, W, aH, aI, aT int32
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = l0
	X = l1 + 60
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = X
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aJ
	l = 0
q:
	c = l1 + l
	d = l0 + l
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if F == 0 {
		g = d
		h = c
		goto a
	}
	if F == 44 {
		g = d
		h = c
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if G == 0 {
		goto g
	}
	if G == 44 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if H == 0 {
		goto h
	}
	if H == 44 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if I == 0 {
		goto i
	}
	if I == 44 {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if J == 0 {
		goto j
	}
	if J == 44 {
		goto j
	}
	if l != 55 {
		*(*uint8)(unsafe.Add(a, uint32(c+4))) = uint8(J)
		l = l + 5
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aT)
	return
a:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = l1
	e = g
b:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ac != 44 {
		goto r
	}
	b = e + 1
s:
	ad = 9155201
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ae == 0 {
		goto t
	}
	K = b + 1
	i = ad
	L = 6
	n = ae
u:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if n != af {
		t = i
		u = n
		goto d
	}
	if af == 0 {
		t = i
		u = n
		goto d
	}
	if L == 0 {
		t = i
		u = n
		goto d
	}
	N = 1
	ag = i + N
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ah != 0 {
		K = K + N
		i = ag
		L = L - N
		n = ah
		goto u
	}
	t = ag
	u = 0
d:
	ai = t
	aj = u
v:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aj-aL == 0 {
		goto w
	}
	ao = 9155067
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ap == 0 {
		goto x
	}
	Q = b + 1
	j = ao
	R = 7
	r = ap
y:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r != aq {
		B = j
		C = r
		goto e
	}
	if aq == 0 {
		B = j
		C = r
		goto e
	}
	if R == 0 {
		B = j
		C = r
		goto e
	}
	S = 1
	ar = j + S
	as = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if as != 0 {
		Q = Q + S
		j = ar
		R = R - S
		r = as
		goto y
	}
	B = ar
	C = 0
e:
	at = B
	au = C
z:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if au-aO == 0 {
		goto A
	}
	az = 8704903
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aA == 0 {
		goto B
	}
	T = b + 1
	k = az
	U = 7
	s = aA
C:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s != aB {
		D = k
		E = s
		goto f
	}
	if aB == 0 {
		D = k
		E = s
		goto f
	}
	if U == 0 {
		D = k
		E = s
		goto f
	}
	V = 1
	aC = k + V
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aD != 0 {
		T = T + V
		k = aC
		U = U - V
		s = aD
		goto C
	}
	D = aC
	E = 0
f:
	aE = D
	aF = E
D:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF-aR == 0 {
		goto E
	}
	W = b
F:
	aH = W + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aI == 44 {
		e = aH
		goto b
	}
	if aI != 0 {
		W = aH
		goto F
	}
k:
	return
g:
	ab = 1
	g = d + ab
	h = c + ab
	goto a
h:
	aa = 2
	g = d + aa
	h = c + aa
	goto a
i:
	Z = 3
	g = d + Z
	h = c + Z
	goto a
G:
	Y = 4
	g = d + Y
	h = c + Y
	goto a
j:
	goto G
r:
	if ac != 0 {
		b = e
		goto s
	}
	goto k
t:
	ai = ad
	aj = 0
	goto v
w:
	o = 0
H:
	f = l1 + o
	p = b + o
	ak = p + 7
	q = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if q == 0 {
		goto l
	}
	if q == 44 {
		goto l
	}
	if o == 156 {
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(f+60))) = uint8(q)
	al = p + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if v == 0 {
		goto m
	}
	if v == 44 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(f+61))) = uint8(v)
	am = p + 9
	w = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if w == 0 {
		goto n
	}
	if w == 44 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(f+62))) = uint8(w)
	an = p + 10
	x = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if x == 0 {
		goto o
	}
	if x == 44 {
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(f+63))) = uint8(x)
	o = o + 4
	goto H
p:
	if P == 0 {
		e = O
		goto b
	}
	if P == 44 {
		e = O
		goto b
	}
	goto k
c:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aN)
	O = y
	P = z
	goto p
l:
	y = ak
	z = q
	A = f + 60
	goto c
m:
	y = al
	z = v
	A = f + 61
	goto c
n:
	y = am
	z = w
	A = f + 62
	goto c
J:
	y = an
	z = x
	A = f + 63
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aM)
	O = p + 8
	P = q
	goto p
o:
	goto J
x:
	at = ao
	au = 0
	goto z
A:
	av = int32(*(*int8)(unsafe.Add(a, uint32(b)+8)))
	if av == 0 {
		goto K
	}
	ax = av - 48
	if 9 < uint32(ax&254) {
		e = b + 8
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	ay = aQ&-16 | ax
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(l1)+220)) = ay
	e = b + 9
	goto b
K:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	aw = aP & -16
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(l1)+220)) = aw
	return
B:
	aE = az
	aF = 0
	goto D
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	aG = aS | 16
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(l1)+220)) = aG
	e = b + 8
	goto b
}
func Fn26257(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, w, e, ap, x, f, y, z, g, aq, A, ar, h, as, B int32
	var i, C, D, j, at, E, F, k, au, G, av, H, I, J, K, L int32
	var N, O, P, Q, l, aw, R, S, n, T, o, U, V, b, ax, W int32
	var X, Y, Z, aa, ab, ac, ad, p, ay, ae, af, q, ag, r, ah, ai int32
	var c, az, aj, ak, al, s, am, t, d, aA, an, aB, ao int32
	if -64 <= l0 {
		if l0 <= 10512 {
			u = l0 + -64
			v = 243
			w = base.I32_div_s(base.I32_extend16_s(u), v)
			e = base.I32_extend16_s(u - w*v)
			if 20 <= e {
				x = e + 13
			} else {
				ap = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[130]))))
				x = ap
			}
			return x | (w&65535<<8 + 53248) | 33554432
		}
		if uint32(l0) <= 187659 {
			f = l0 - 10513
			y = 243
			z = base.I32_div_u_s(f, y)
			g = f - z*y
			if 20 <= uint32(g) {
				A = g + 13
			} else {
				aq = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[130]))))
				A = aq
			}
			ar = base.I32_div_u_s(f, int32(59049))
			h = base.I32_rem_u_s(z&65535, int32(243))
			if 20 <= uint32(h) {
				B = h + 13
			} else {
				as = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[130]))))
				B = as
			}
			return A | (ar<<16 + 16449536) | B<<8 | 50331648
		}
		i = l0 - 187660
		C = 243
		D = base.I32_div_u_s(i, C)
		j = i - D*C
		if 20 <= uint32(j) {
			E = j + 13
		} else {
			at = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[130]))))
			E = at
		}
		F = base.I32_div_u_s(i, int32(59049))
		k = base.I32_rem_u_s(D, int32(243))
		if 20 <= uint32(k) {
			G = k + 13
		} else {
			au = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[130]))))
			G = au
		}
		if 1368640 <= uint32(l0) {
			H = F + 13
		} else {
			av = int32(*(*int8)(unsafe.Add(a, uint32(F)+uint32(_consts[130]))))
			H = av
		}
		return E | G<<8 | H<<16 | -33554432
	}
	if 4294956783 <= uint32(l0) {
		I = -64 - l0
		J = 65535
		K = 243
		L = base.I32_div_u_s(I&J, K)
		N = I - L*K
		O = N & J
		if O != 0 {
			P = -1
		} else {
			P = 0
		}
		if O != 0 {
			Q = 243 - N
		} else {
			Q = 0
		}
		l = Q & 65535
		if 20 <= uint32(l) {
			R = l + 13
		} else {
			aw = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[130]))))
			R = aw
		}
		return R | ((P-L)<<8 + 20480) | 33554432
	}
	if 4294779636 <= uint32(l0) {
		S = -10513 - l0
		n = 243
		T = base.I32_div_u_s(S, n)
		o = S - T*n
		U = 0
		V = T + base.B2i32(o != U)
		if o != 0 {
			b = n - o
		} else {
			b = U
		}
		if 20 <= uint32(b) {
			W = b + 13
		} else {
			ax = int32(*(*int8)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))))
			W = ax
		}
		X = 65535
		Y = 243
		Z = base.I32_div_u_s(V&X, Y)
		aa = V - Z*Y
		ab = aa & X
		if ab != 0 {
			ac = -1
		} else {
			ac = 0
		}
		if ab != 0 {
			ad = 243 - aa
		} else {
			ad = 0
		}
		p = ad & 65535
		if 20 <= uint32(p) {
			ae = p + 13
		} else {
			ay = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[130]))))
			ae = ay
		}
		return W | ((ac-Z)<<16 + 2424832) | ae<<8 | 50331648
	}
	af = -187660 - l0
	q = 243
	ag = base.I32_div_u_s(af, q)
	r = af - ag*q
	ah = 0
	ai = ag + base.B2i32(r != ah)
	if r != 0 {
		c = q - r
	} else {
		c = ah
	}
	if 20 <= uint32(c) {
		aj = c + 13
	} else {
		az = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))))
		aj = az
	}
	ak = 243
	al = base.I32_div_u_s(ai, ak)
	s = ai - al*ak
	if s != 0 {
		am = -1
	} else {
		am = 0
	}
	t = am - al
	if s != 0 {
		d = 243 - s
	} else {
		d = 0
	}
	if 20 <= uint32(d) {
		an = d + 13
	} else {
		aA = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[130]))))
		an = aA
	}
	if -223 <= t {
		ao = t + 256
	} else {
		aB = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[131]))))
		ao = aB
	}
	return aj | an<<8 | ao<<16 | 553648128
}
func Fn27224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, Q, C, p, b, R, S, T, U, s, D, at, V, W, X, Y int32
	var j, k, q, au, E, F, Z, av, t, aa, ab, u, G, aw, ac, ad int32
	var ae, af, f, g, l, ax, H, I, J, ay, ag, n, r, az, v, ah int32
	var ai, w, K, aA, aj, ak, al, h, i, x, y, L, am, z, N, A int32
	var an, ao, ap, c, d, e, aB, aq, aC, aD, o, ar, B, aE, aF, aG int32
	var aH, as, aI, aJ, aK, O int32
	P = 0
	Q = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = l1 - C
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b) <= uint32(p) {
		j = l1
		k = p
		q = Q
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if R == 48 {
		goto n
	}
	if 8 < uint32((R-49)&255) {
		j = l1
		k = p
		q = Q
		goto c
	}
	T = b + C
	if b-1 == p {
		c = T
		d = b
		e = P
		goto a
	}
	U = l1 + 1
	s = U
	D = U - C
o:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 10 <= uint32((at-48)&255) {
		X = s
		Y = D
		goto g
	}
	V = 1
	W = D + V
	if b != W {
		s = s + V
		D = W
		goto o
	}
	c = T
	d = b
	e = P
a:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aB != 1 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if aC != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) < uint32(aD) {
		goto d
	}
	o = aq + 4
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = c - ar
	aE = Fn27190(m, o, B)
	a = m.M
	if aE != 0 {
		goto p
	}
q:
	O = 1
h:
	return O
c:
	if uint32(b) <= uint32(k) {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if au != 46 {
		goto i
	}
	E = 1
	F = j + E
	Z = k + E
	if Z == b {
		c = F
		d = b
		e = E
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32((av-58)&255) < 246 {
		f = F
		g = Z
		l = 1
		goto j
	}
	t = k + 2
	if uint32(t) < uint32(b) {
		goto r
	}
	aa = t
s:
	ab = j + 2
	if uint32(b) <= uint32(t) {
		af = ab
		goto k
	}
	u = ab
	G = t
t:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((aw-48)&255) < 10 {
		goto u
	}
	f = u
	g = G
	l = q
j:
	if uint32(b) <= uint32(g) {
		h = f
		i = g
		x = l
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ax|32 != 101 {
		h = f
		i = g
		x = l
		goto b
	}
	H = 1
	I = f + H
	J = g + H
	if uint32(b) <= uint32(J) {
		n = I
		r = J
		goto l
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	switch ay - 43 {
	case 0, 2:
		goto v
	default:
		n = I
		r = J
	}
l:
	if b == r {
		goto w
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32((az-58)&255) < 246 {
		goto x
	}
	v = r + 1
	if uint32(v) < uint32(b) {
		goto y
	}
	ah = v
z:
	ai = n + 1
	if uint32(b) <= uint32(v) {
		ap = ai
		goto A
	}
	w = ai
	K = v
B:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 10 <= uint32((aA-48)&255) {
		h = w
		i = K
		x = l
		goto b
	}
	aj = 1
	ak = w + aj
	al = K + aj
	if uint32(al) < uint32(b) {
		w = ak
		K = al
		goto B
	}
	ap = ak
A:
	c = ap
	d = ah
	e = l
	goto a
g:
	j = X
	k = Y
	q = 0
	goto c
n:
	S = 1
	X = l1 + S
	Y = p + S
	goto g
i:
	f = j
	g = k
	l = q
	goto j
r:
	aa = b
	goto s
k:
	c = af
	d = aa
	e = q
	goto a
u:
	ac = 1
	ad = u + ac
	ae = G + ac
	if uint32(ae) < uint32(b) {
		u = ad
		G = ae
		goto t
	}
	af = ad
	goto k
b:
	if uint32(b) <= uint32(i) {
		goto m
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if uint32((y-48)&255) < 10 {
		goto e
	}
	if uint32((y&-33-65)&255) < 26 {
		goto e
	}
	if y == 95 {
		goto e
	}
	if 0 <= y {
		goto m
	}
e:
	L = 1
	am = i + L
	if b != am {
		goto C
	}
D:
	c = h + (b - i)
	d = b
	e = L
	goto a
v:
	ag = 2
	n = f + ag
	r = g + ag
	goto l
w:
	c = n
	d = b
	e = H
	goto a
x:
	h = n
	i = r
	x = 1
	goto b
y:
	ah = b
	goto z
m:
	c = h
	d = i
	e = x
	goto a
C:
	z = h + 1
	N = am
E:
	A = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if uint32((A-48)&255) < 10 {
		goto f
	}
	if uint32((A&-33-65)&255) < 26 {
		goto f
	}
	if A == 95 {
		goto f
	}
	if !(A < 0) {
		c = z
		d = N
		e = L
		goto a
	}
f:
	an = 1
	ao = N + an
	if b != ao {
		z = z + an
		N = ao
		goto E
	}
	goto D
d:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if e != 0 {
		O = 15
		goto h
	}
	O = 0
	goto h
p:
	if B != 0 {
		goto F
	}
G:
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	as = aH + B
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = as
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+as))) = uint8(aJ)
	goto q
F:
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	base.MemoryCopy(m, aF+aG, ar, B)
	goto G
}
func Fn27489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, f int32
	var w, x, g, y, z, ac, h, ad, ae, af, ag, i, ah, ai, aj, ak int32
	var b, j, c, A, d, al, k, B, am, e, C, l, n, o, D, p int32
	var E, an, F, ao, G, q, r, H, ap, aq, I, s, t, J, ar, K int32
	var u, v, L, as, at int32
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = 4
	P = *(*int32)(unsafe.Add(a, uint32(l2+O)))
	Q = 8
	R = *(*int32)(unsafe.Add(a, uint32(l2+Q)))
	S = 12
	T = *(*int32)(unsafe.Add(a, uint32(l2+S)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(l1+O)))
	W = *(*int32)(unsafe.Add(a, uint32(l1+Q)))
	X = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	Y = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	ab = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	f = 2036477234
	w = ab
	x = Y
	g = 1634760805
	y = N
	z = U
	ac = V
	h = 1797285236
	ad = P
	ae = R
	af = T
	ag = W
	i = 857760878
	ah = aa
	ai = X
	aj = Z
	ak = 0
	for {
		b = 7
		j = base.I32_rotl(w+g, b) ^ af
		c = 9
		A = base.I32_rotl(j+g, c) ^ ag
		d = 13
		al = base.I32_rotl(A+j, d) ^ w
		k = ae ^ base.I32_rotl(x+h, b)
		B = base.I32_rotl(k+h, c) ^ ac
		am = base.I32_rotl(B+k, d) ^ x
		e = 18
		C = base.I32_rotl(am+B, e) ^ h
		l = base.I32_rotl(f+z, b) ^ aj
		n = al ^ base.I32_rotl(C+l, b)
		o = base.I32_rotl(y+i, b) ^ ai
		D = base.I32_rotl(o+i, c) ^ ah
		p = base.I32_rotl(n+C, c) ^ D
		E = base.I32_rotl(p+n, d) ^ l
		an = base.I32_rotl(E+p, e) ^ C
		F = base.I32_rotl(f+l, c) ^ ad
		ao = base.I32_rotl(l+F, d) ^ z
		G = base.I32_rotl(ao+F, e) ^ f
		q = base.I32_rotl(G+o, b) ^ am
		r = base.I32_rotl(q+G, c) ^ A
		H = base.I32_rotl(r+q, d) ^ o
		ap = base.I32_rotl(H+r, e) ^ G
		aq = base.I32_rotl(o+D, d) ^ y
		I = base.I32_rotl(D+aq, e) ^ i
		s = base.I32_rotl(I+j, b) ^ ao
		t = B ^ base.I32_rotl(s+I, c)
		J = base.I32_rotl(t+s, d) ^ j
		ar = base.I32_rotl(J+t, e) ^ I
		K = base.I32_rotl(A+al, e) ^ g
		u = base.I32_rotl(K+k, b) ^ aq
		v = base.I32_rotl(u+K, c) ^ F
		L = base.I32_rotl(v+u, d) ^ k
		as = base.I32_rotl(L+v, e) ^ K
		at = ak + 2
		if uint32(at) < 20 {
			f = ap
			w = n
			x = q
			g = as
			y = u
			z = s
			ac = t
			h = an
			ad = v
			ae = L
			af = J
			ag = r
			i = ar
			ah = p
			ai = H
			aj = E
			ak = at
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = an + 1797285236
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = E + Z
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = p + aa
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = n + ab
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = q + Y
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = ap + 2036477234
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = H + X
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = r + W
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = t + V
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = s + U
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ar + 857760878
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = J + T
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = L + R
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v + P
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = u + N
	*(*int32)(unsafe.Add(a, uint32(l0))) = as + 1634760805
	return
}
