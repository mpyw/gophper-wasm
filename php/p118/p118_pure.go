//go:build !arm64 && !amd64

package p118

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p117"
	"unsafe"
)

func Fn495(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, N, b, O, P, Q, R, s, q, S, T, t, U, d, V, W int32
	var X, r, u, Y, Z, j, aa, v, ab, ac, ad, g, ae, af, ag, ah int32
	var e, w, ai, x, y, aj, h, z, ak, o, al, am, A, B, an, C int32
	var c, ao, D, ap, aq, ar, as, E, at, F, au, G, av, H, I, aw int32
	var i, J, ax, p, ay, az, K, L, aA, aB, aC, aD, k, aE, aF, aG int32
	var l, n, aH, aI, aJ int32
	f = 0
	N = m.G0
	b = N - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 76
	P = Fn9565(m, O, 9289102, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	s = 0
	q = Fn531(m, R, 1, s, s, 3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	d = Fn15715(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto b
	}
	W = Fn15046(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		e = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Y = Fn16462(m, d, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y <= 0 {
		e = f
		goto b
	}
	if r == 0 {
		g = f
		goto f
	}
	j = Fn544(m, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	if u != 4 {
		g = j
		goto f
	}
	ac = Fn16464(m, d, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac <= 0 {
		e = j
		goto b
	}
	g = j
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ag = Fn15051(m, d, 0, b+48, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 < ag {
		goto j
	}
	e = g
b:
	w = Fn15016(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if w == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if x == 0 {
		goto l
	}
	h = x
m:
	z = w
n:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+64))
	o = base.I32_rem_s(ak+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = o
	al = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if al == o {
		goto o
	}
p:
	A = 2
	*(*int32)(unsafe.Add(a, uint32(h+o<<(uint(A)%32)))) = z
	B = Fn15016(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if B != 0 {
		z = B
		goto n
	}
	l = A
	n = e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	Fn546(m, n)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15712(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15665(m, q)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
e:
	m.G0 = b + 80
	return
a:
	return
h:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if T == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
q:
	t = 0
	Fn8929(m, t, 2, 8410049, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto r
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c = Fn9490(m, C&-8+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	D = c + 16
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar = Fn15051(m, d, D, b+48, ap, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar <= 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(D+aB))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aE != 0 {
		goto t
	}
	Fn11806(m, k+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
g:
	l = 3
	n = g
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	v = 0
	Fn8929(m, v, 2, 8573275, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = v
	goto b
k:
	l = 2
	n = e
	goto c
l:
	y = Fn9519(m, 1, 72)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	h = y
	goto m
o:
	am = base.I32_rem_s(base.I32_extend8_s(o+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = am
	goto p
s:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if E&64 != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	F = at - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto d
	}
	if E&128 != 0 {
		goto u
	}
	Fn9443(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	G = Fn15016(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if G == 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if H == 0 {
		goto w
	}
	i = H
x:
	J = G
y:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+64))
	p = base.I32_rem_s(ax+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = p
	ay = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if ay == p {
		goto z
	}
A:
	K = 2
	*(*int32)(unsafe.Add(a, uint32(i+p<<(uint(K)%32)))) = J
	L = Fn15016(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if L != 0 {
		J = L
		goto y
	}
	l = K
	n = g
	goto c
u:
	Fn28045(m, c)
	a = m.M
	goto d
v:
	l = 2
	n = g
	goto c
w:
	I = Fn9519(m, 1, 72)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	i = I
	goto x
z:
	az = base.I32_rem_s(base.I32_extend8_s(p+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = az
	goto A
t:
	Fn9643(m, k, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ci = Fn9474(m)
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
	dp = int64(*(*int32)(unsafe.Add(a, _consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dr
	g = Fn9233(m, 9758112, b, l4, 9227529)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if g == 0 {
		goto s
	}
	aF = 8703260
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
	aT = 9189928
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
	a3 = 9184905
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
	bd = 8532179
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
	br = 9211965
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
	bA = 9206605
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
	bJ = 9196643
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
	bS = 9189177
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
	b1 = 8703260
	q = 0
	if l8 == q {
		C = q
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	cU = Fn28022(m, b1)
	a = m.M
	b2 = Fn11258(m, cT, b1, cU)
	a = m.M
	if b2 == 0 {
		C = q
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b2)))
	aw = Fn11258(m, cV, 8512929, 16)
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
	dh = Fn9500(m, cd, D)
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
	Fn9443(m, f)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	Fn11805(m, d+16)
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
	cg = Fn9441(m, 136)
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
	Fn9443(m, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	E = 0
	goto e
ax:
	Fn28045(m, b)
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
	aP = 8703260
	aQ = 8879959
	co = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	cp = Fn28022(m, aP)
	a = m.M
	aR = Fn11258(m, co, aP, cp)
	a = m.M
	if aR == 0 {
		goto ay
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aR)))
	cr = Fn28022(m, aQ)
	a = m.M
	cs = Fn11258(m, cq, aQ, cr)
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
	cv = Fn11642(m, t, 0)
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
	Fn9221(m, g, a2, 2, 1, 44, 8670771, a2)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = Fn9235(m, g, 3)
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
	Fn9221(m, g, bc, 2, 1, 44, 8930533, bc)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = Fn9235(m, g, 3)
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
	bn = 8703260
	bo = 8879959
	cG = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	cH = Fn28022(m, bn)
	a = m.M
	bp = Fn11258(m, cG, bn, cH)
	a = m.M
	if bp == 0 {
		goto aC
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bp)))
	cJ = Fn28022(m, bo)
	a = m.M
	cK = Fn11258(m, cI, bo, cJ)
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
	cN = Fn11642(m, x, 0)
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
	cY = Fn8079(m, C)
	a = m.M
	W = cY
	goto aq
ap:
	cX = *(*int32)(unsafe.Add(a, uint32(aw)))
	C = cX
	goto c
ar:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn11882(m, 8646875, d)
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
	b8 = 8676233
aL:
	ca = b8
	goto aJ
aG:
	c0 = *(*int32)(unsafe.Add(a, _consts[4]))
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
	aD = Fn9462(m)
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
	df = Fn9501(m, cd, D)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	r = df
	goto d
}
func Fn608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	if aM == 0 {
		goto f
	}
	U = aM
	V = 0
p:
	W = int32(uint32(U+V) >> 1)
	X = W * 6
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(X)+uint32(_consts[6]))))
	Y = b
	Z = aW + 9769968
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
	u = 8512660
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
	y = 8973181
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
	C = 8453792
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
	G = 8963728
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
	K = 8526716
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
	P = 8420858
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
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(X)+uint32(_consts[7]))))
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(aX)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(X)+uint32(_consts[8]))))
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
func Fn643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = int32(*(*uint8)(unsafe.Add(a, uint32(u&63)+uint32(_consts[9]))))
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
func Fn653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[12])))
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
	U = Fn11266(m, b+32, b+16)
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
	W = Fn11293(m, l0, l4, b)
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
	ad = Fn11309(m, l0, b)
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
	Z = Fn11291(m, l0, l4, b)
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if D == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	p = *(*int32)(unsafe.Add(a, _consts[15]))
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
	v = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if v == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	l = *(*int32)(unsafe.Add(a, _consts[17]))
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
	w = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if w&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	f = Fn11266(m, b+32, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 775
	*(*int32)(unsafe.Add(a, _consts[10])) = j
	*(*int32)(unsafe.Add(a, _consts[17])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	g = f
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	x = Fn11266(m, b+32, b+16)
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if E&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	I = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	h = Fn11266(m, b+32, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 775
	*(*int32)(unsafe.Add(a, _consts[13])) = n
	*(*int32)(unsafe.Add(a, _consts[15])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	K = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	i = h
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	F = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	G = Fn11266(m, b+32, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	goto b
f:
	d = Fn9493(m, c, 1, 24)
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
	Q = *(*int32)(unsafe.Add(a, _consts[18]))
	e = Q
	goto d
h:
	s = 6
	goto i
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	if aB != 0 {
		p = R
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = Fn645(m, Q, 1)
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
	aF = Fn659(m, h, c, c+16, aC, l1, l4, l5)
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
	Fn9443(m, g)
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
	Fn9443(m, c)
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
	ae = *(*int32)(unsafe.Add(a, _consts[18]))
	d = 0
	r = q
	s = ae
i:
	F = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if ah != 0 {
		o = F
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = Fn645(m, B, 1)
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
	al = Fn659(m, f, b, b+16, ai, s, l4, l5)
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
	Fn9443(m, d)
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
	Fn9443(m, e)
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
	Fn9443(m, b)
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
	A = Fn11655(m, j)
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
	E = Fn11655(m, k)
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
	P = Fn11655(m, l)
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
func Fn1637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	A = Fn11258(m, l1, l5, l6)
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
	j = Fn9474(m)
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
	Fn10039(m, q, al, am, b - -64, l4, l3, C, C)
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
	Fn11647(m, b - -64)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
n:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = Fn13252(m, aM+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn13234(m, l2, aN)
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
	Fn9443(m, aS)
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
	Fn11878(m, 0, 8919365, b)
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
	g = Fn9490(m, l6&-8+24)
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
	aa = Fn10037(m, b+16, y)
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
	Fn9443(m, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
f:
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	if af == 0 {
		goto j
	}
	d = -1
	goto b
d:
	w = 0
	Fn11878(m, w, 8919273, w)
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
	as = *(*int32)(unsafe.Add(a, _consts[19]))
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
	ay = Fn11309(m, P, b - -64)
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
	aC = Fn13244(m, v)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn13234(m, l2, aC)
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
	F = 25535640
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
	F = 25535688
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
	O = Fn11261(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	P = O
	goto x
o:
	Fn11880(m, 8667125, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn11805(m, b - -64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = -1
	goto b
m:
	aG = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn13234(m, l2, c)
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
func Fn1973(m *base.Module, l0 int32, l1 int32) {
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
	ai = Fn9553(m, x, d+-52, K)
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
	D = Fn9556(m, e, N)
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
		S = 8710982
	}
E:
	b = S
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn9537(m, 2, 8679998, c)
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
	Fn9530(m, z, A, T, T, y)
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
	Fn9538(m, 1, 8811241, 0)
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
	Fn9529(m, J, J)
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
	S = 8705109
	goto E
q:
	b = 8780740
	goto b
p:
	b = 8800673
	goto b
x:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	b = 8493992
	goto b
B:
	b = 8896023
	goto b
A:
	b = 8891287
	goto b
u:
	b = 8414685
	goto b
z:
	b = 8839066
	goto b
y:
	b = 8839331
	goto b
w:
	b = 8869551
	goto b
t:
	b = 8758555
	goto b
s:
	b = 8494133
	goto b
r:
	b = 8459864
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
	Fn9538(m, 2, 8410688, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
I:
	Fn9538(m, 2, 8410708, 0)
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
	V = Fn11261(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	Fn11270(m, V)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+16))
	Fn9588(m, l1, 0, a1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	Fn9588(m, l1, 1, a2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	Fn9588(m, l1, 2, a3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	Fn9588(m, l1, 3, a4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+48))
	Fn9588(m, l1, 4, a5)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	Fn9588(m, l1, 5, a6)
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
	Fn9537(m, 2, 8621948, 0)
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
	s = Fn11258(m, f, 8422406, 1)
	a = m.M
	if s == 0 {
		goto I
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if at == 5 {
		goto N
	}
	aQ = Fn11654(m, s)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	E = aQ
O:
	t = Fn11258(m, f, 8415655, 1)
	a = m.M
	if t == 0 {
		goto H
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if av == 5 {
		goto P
	}
	aS = Fn11654(m, t)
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
	Fn9537(m, 2, 8841996, 0)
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
	X = Fn27897(m, W)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = X
	Y = Fn27919(m, W)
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
	aB = Fn27895(m, n, p)
	a = m.M
	aY = *(*float64)(unsafe.Add(a, uint32(p)))
	aZ = *(*float64)(unsafe.Add(a, uint32(p)+8))
	a0 = Fn27921(m, aY, aZ, aB&1)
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
	az = Fn27895(m, l, o)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(o)))
	aV = *(*float64)(unsafe.Add(a, uint32(o)+8))
	aW = Fn27921(m, aU, aV, az&1)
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
	aT = Fn27921(m, l, float64(0), 0)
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
	aX = Fn27921(m, n, float64(0), 0)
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
func Fn2182(m *base.Module, l0 int32, l1 int32) {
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
	base.MemoryCopy(m, D+c, int32(20766160), f)
	goto m
a:
	return
n:
	g = f
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[V].(func(*base.Module, int32, int32))(m, l1, g+20766160)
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
	base.MemoryCopy(m, G+h, q+20766160, H)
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
func Fn2241(m *base.Module, l0 int32, l1 int32) {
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
			base.MemoryCopy(m, u+d, int32(20767584), f)
		} else {
		}
		Fn2240(m, l1, u)
		a = m.M
		if uint32(d^127) < uint32(e) {
			g = f
			for {
				Fn2240(m, l1, g+20767584)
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
		base.MemoryCopy(m, x+h, k+20767584, y)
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
		Fn2240(m, l1, h)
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
func Fn2485(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2456(m, l2, 1, 8601900, 0)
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
	Fn2456(m, l2, 1, 8416896, b)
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
	Fn2456(m, l2, 15, 8840187, n+-48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	Fn2456(m, l2, 15, 8840187, n+-32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	Fn2456(m, l2, 15, 8840187, n+-16)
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
	Fn2485(m, s, l1, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn2648(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, ag, b, ah, E, ai, k, aj, f, d, F, v, l, ak, G, al int32
	var w, x, H, I, J, n, K, o, L, am, an, N, ao, O, ap, aq int32
	var ar, as, at, au, P, p, e, y, z, Q, R, av, aw, S, T, h int32
	var ax, ay, az, aA, U, V, W, aB, A, aC, q, aD, aE, r, B, aF int32
	var aG, aH, s, aI, aJ, aK, aL, aM, X, aN, Y, aO, aP, aQ, aR, aS int32
	var aT, Z, aU, i, aV, aW, aa, aX, c, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, t, a7, ab, ac, a8, a9, C, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, g, bj, ad, bk, bl, bm int32
	var u, ae, af, D float64
	_, _, _ = ay, aI, aZ
	j = 0
	ag = m.G0
	b = ag - 96
	m.G0 = b
	Fn2376(m, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(E-3) <= 4294967293 {
		goto k
	}
	f = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[23]))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 8 {
		goto l
	}
	N = F
m:
	if N&255 == 6 {
		goto n
	}
	O = Fn9547(m, f, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if O != 0 {
		P = O
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, _consts[23]))
	if aq == 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, _consts[23]))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Fn9530(m, 5, 1, at+16, 0, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
k:
	Fn9529(m, 1, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = 0
	Fn9530(m, 1, k, k, k, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
d:
	y = 0
	if E == 1 {
		h = y
		goto f
	}
	z = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q != 6 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if S == 0 {
		h = y
		goto f
	}
	T = S
q:
	h = T + 16
f:
	if e == 0 {
		r = p
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, _consts[23]))
	ay = Fn9574(m, b+80, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aA&64 != 0 {
		goto r
	}
	U = 262
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(W)+188))
	A = 0
	Fn10039(m, aB, V, W, A, 1, b - -64, A, A)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	if aD == 0 {
		r = q
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aE | 256
	g = q
t:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = bj - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad == 0 {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bl&-1008 != 0 {
		goto b
	}
	Fn11215(m, g)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
h:
	p = 0
	e = P
	goto d
l:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		p = v
		e = j
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if l == d {
		p = v
		e = j
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ak&1 != 0 {
		goto v
	}
	J = l
w:
	n = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(n == d)
	if n == d {
		o = K
		goto g
	}
	if n != 0 {
		J = n
		goto w
	}
	o = K
g:
	L = o
x:
	if L != 0 {
		goto y
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	N = an
	goto m
v:
	G = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if G == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)+288))
	w = al
	x = G - 1
A:
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	I = base.B2i32(H == d)
	if H == d {
		o = I
		goto g
	}
	if x != 0 {
		w = w + 4
		x = x - 1
		goto A
	}
	o = I
	goto g
z:
	L = 0
	goto x
y:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	p = am
	e = j
	goto d
n:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	P = ao
	goto h
o:
	Fn9530(m, 9, 1, 0, 34, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
p:
	if Q == 1 {
		h = y
		goto f
	}
	R = Fn9547(m, z, 2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if R != 0 {
		T = R
		goto q
	}
	Fn9530(m, 9, 2, 0, 5, z)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
i:
	B = r - 8
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, _consts[23]))
	s = 0
	aI = Fn11440(m, r, aH, s, 8627817, 12, b+48, s, s, s)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if aK != 4 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	aN = *(*int32)(unsafe.Add(a, uint32(X)+212))
	if aN == 0 {
		goto D
	}
	aT = *(*int32)(unsafe.Add(a, uint32(X)+216))
	Z = Fn2444(m, aT, B, 1, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if Z == 0 {
		goto c
	}
	i = Z
E:
	if h != 0 {
		goto F
	}
	aV = Fn2387(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aa = aV
G:
	Fn25605(m, b+8, aa)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c = Fn22874(m, i, b+8, b+44)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn25590(m, b+8)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if c == 0 {
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	u = base.F64_mul(base.F64_convert_i32_s(a6), float64(1000))
	t = b + 44
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a7 <= 0 {
		goto I
	}
e:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < bc {
		goto J
	}
	Fn2597(m, l1, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
c:
	if e == 0 {
		goto b
	}
	g = r
	goto t
r:
	U = 6
	goto s
B:
	Fn2381(m, 1, 8906208)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
C:
	Fn2381(m, 1, 8928286)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn11805(m, b+48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
D:
	Y = Fn24760(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+48))
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	i = aR
	goto E
F:
	aa = h
	goto G
H:
	if i != 0 {
		goto K
	}
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2381(m, a4, 8490977)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto c
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.T0[a2].(func(*base.Module, int32))(m, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto e
I:
	ae = float64(1.838821689216e+17)
	if base.F64_gt(u, ae) != 0 {
		goto N
	}
	af = float64(-1.84303902528e+17)
	if base.F64_lt(u, af) != 0 {
		goto O
	}
	a8 = Fn25785(m, u)
	a = m.M
	if a8 != 0 {
		goto M
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	D = u
	C = a9
j:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = D
	ba = C&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(ba)
	base.MemoryFill(m, c+4, int32(0), int32(120))
	bb = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(bb)
	goto e
N:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if ab&16 != 0 {
		D = ae
		C = ab
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto e
O:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if ac&16 != 0 {
		D = af
		C = ac
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto e
J:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	m.T0[be].(func(*base.Module, int32))(m, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2381(m, bg, 9256787)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto c
u:
	Fn11600(m, g)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2800(m *base.Module, l0 int32, l1 int32) {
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
	Fn2376(m, l)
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
	S = Fn28022(m, D)
	a = m.M
	if r == S {
		goto l
	}
	s = n
	t = C
	u = 9
	v = 1
e:
	Fn9530(m, u, v, 0, t, s)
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
	g = Fn26504(m, o, b+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	ad = Fn11261(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	E = Fn26431(m, g, b+8, b+12)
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
	c = Fn9473(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729600
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	w = c + 16
	d = Fn26492(m, o, h, w, 100, b+12)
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
	j = Fn9495(m, c, 1, d, 24)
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
	Fn2381(m, 1, 8877583)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn9443(m, I)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11322(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn26426(m, g)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	z = 1
	Fn9529(m, z, z)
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
	B = Fn9547(m, n, A)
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
	U = Fn11852(m, b+4, 0, 8518154, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2381(m, 1, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9443(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
n:
	aa = Fn2387(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = aa
	goto o
c:
	Fn26426(m, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
s:
	aF = Fn28022(m, h)
	a = m.M
	Fn9581(m, l1, h, aF, k)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	J = Fn26431(m, g, b+8, b+12)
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
	i = Fn9495(m, c, 1, d, 24)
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
	aq = Fn26492(m, o, h, p+16, d+1, b+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = p
	goto d
g:
	e = Fn9490(m, d&-8+24)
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
	f = Fn9490(m, d&-8+24)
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
func Fn3086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, V, D, k, n, E, i, W, F, G, o, p, X, H, I, q int32
	var r, Y, J, s, t, u, Z, K, L, v, w, aa, N, e, c, ab int32
	var x, y, ac, O, g, h, ad, ae, f, b, P, Q, z, R, l, af int32
	var d, ag, ah, ai, aj, S, T, ak, al, am, A, B, an, ao, ap, aq int32
	var j, ar, U, as int32
	C = 0
	V = base.B2i32(uint32(l1) < uint32(l2))
	if V == C {
		g = l1
		h = C
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[26]))))
	if k == 255 {
		goto f
	}
	n = l1 + 1
	E = l2 - l1
	if uint32(E) <= uint32(l2) {
		goto g
	}
	i = 0
h:
	if i == 1 {
		goto i
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[26]))))
	if F == 255 {
		goto j
	}
	G = 2
	o = l1 + G
	p = k<<4 | F
	if i == G {
		goto k
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[26]))))
	if H == 255 {
		e = p
		c = o
		goto c
	}
	I = 3
	q = l1 + I
	r = p<<4 | H
	if i == I {
		goto l
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[26]))))
	if J == 255 {
		e = r
		c = q
		goto c
	}
	s = 4
	t = l1 + s
	u = r<<(uint(s)%32) | J
	if i == s {
		goto m
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[26]))))
	if K == 255 {
		e = u
		c = t
		goto c
	}
	L = 5
	v = l1 + L
	w = u<<4 | K
	if i == L {
		goto n
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[26]))))
	if N == 255 {
		e = w
		c = v
		goto c
	}
	e = w<<4 | N
	c = l1 + 6
c:
	if uint32(l2) <= uint32(c) {
		goto o
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	x = ab - 9
	if 23 < uint32(x) {
		goto p
	}
	if int32(1)<<(uint(x)%32)&8388619 == 0 {
		goto q
	}
	f = c + 1
	b = e
a:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if P-Q <= 5 {
		goto r
	}
s:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if base.B2i32(b&2095104 != 55296)&base.B2i32(4293853185 <= uint32(b-1114112)) == 0 {
		goto t
	}
	if uint32(b) <= 127 {
		goto u
	}
	if uint32(b) <= 2047 {
		goto v
	}
	if uint32(b) <= 65535 {
		goto w
	}
	A = 63
	B = 128
	an = b&A | B
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(an)
	ao = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ao)
	ap = int32(uint32(b)>>6)&A | B
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ap)
	aq = int32(uint32(b)>>12)&A | B
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aq)
	j = 4
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	U = j + ar
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = U
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(as)
	return f
b:
	if uint32(l1) < uint32(l2) {
		f = g
		b = h
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn3119(m, ad, g, 4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	f = g
	b = h
	goto a
f:
	f = l1 + 1
	b = D
	goto a
g:
	i = E
	goto h
i:
	g = n
	h = k
	goto b
j:
	e = k
	c = n
	goto c
k:
	g = o
	h = p
	goto b
l:
	g = q
	h = r
	goto b
m:
	g = t
	h = u
	goto b
n:
	g = v
	h = w
	goto b
o:
	f = c
	b = e
	goto a
p:
	f = c
	b = e
	goto a
q:
	if x != 4 {
		goto x
	}
	y = c + 1
	if uint32(l2) <= uint32(y) {
		f = y
		b = e
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ac == 10 {
		goto y
	}
	O = y
z:
	f = O
	b = e
	goto a
x:
	f = c
	b = e
	goto a
y:
	O = c + 2
	goto z
e:
	return 0
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	return 0
r:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = P - z + 1024
	l = Fn3535(m, z, R)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	if l == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l + R
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l + (Q - z)
	goto s
t:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ah)
	j = 3
	goto d
u:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
	j = 1
	goto d
v:
	ai = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ai)
	aj = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aj)
	j = 2
	goto d
w:
	S = 63
	T = 128
	ak = b&S | T
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ak)
	al = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(al)
	am = int32(uint32(b)>>6)&S | T
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(am)
	j = 3
	goto d
}
func Fn3383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, c, B, C, D, E, F, k, G, l, H, I, n, J, o int32
	var p, K, L, q, N, O, d, P, Q, R, S, T, U, V, W, X int32
	var h, Y, Z, r, s, i, aa, j, ab, ac, ad, ae, af, t, ag, u int32
	var v, ah, ai, aj, ak, al, w, am, an, ao, x, ap, aq, e, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, y, b, aD int32
	var f, g int64
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < 0 {
		goto d
	}
	if l1 == l2 {
		goto e
	}
	c = l1
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch B {
	case 0:
		goto g
	default:
	case 9, 10, 12, 13, 32:
		goto h
	case 62:
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if au&16 == 0 {
		goto j
	}
k:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ay = Fn3357(m, aw, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2527
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	*(*int32)(unsafe.Add(a, uint32(aC))) = c
	b = c
b:
	aD = m.G0
	m.G0 = aD + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = l1
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
n:
	b = l2
	goto b
c:
	goto n
h:
	y = c + 1
	if y != l2 {
		c = y
		goto f
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(v)+44))
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = ah | 4
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, ai, c, 22)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ak&16 == 0 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(w)+44)))
	if am&1 != 0 {
		goto q
	}
	x = w
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, l0, x, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto s
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	at = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	b = c + 1
	goto b
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if C == 1 {
		goto t
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if S&16 == 0 {
		goto u
	}
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = Fn3357(m, U, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	*(*int32)(unsafe.Add(a, uint32(Z))) = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(r) < uint32(h+3) {
		goto x
	}
	j = h
y:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = j + 3
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, ad, c, 45)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2527
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(a, uint32(af)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(t)+36))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = ag | u
	b = c + u
	goto b
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3119(m, D, E, 14)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = *(*int32)(unsafe.Add(a, uint32(k)+44))
	l = G | 4
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = l
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if H&16 != 0 {
		goto z
	}
	Fn3370(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = *(*int32)(unsafe.Add(a, uint32(n)+44))
	o = n
	p = J
A:
	if p&1 != 0 {
		goto B
	}
	q = o
C:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, q, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto D
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = R
	b = l2
	goto b
a:
	return 0
z:
	o = k
	p = l
	goto A
B:
	Fn3371(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = L
	goto C
D:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if Q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	b = l2
	goto b
u:
	Fn3370(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
x:
	s = r - h + 4099
	i = Fn3535(m, h, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i
	if i == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = i + s
	j = i
	goto y
o:
	Fn3370(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto p
q:
	Fn3371(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = ao
	goto r
s:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if as != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	b = l2
	goto b
j:
	Fn3370(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
}
func Fn3521(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3472(m, l0, l1, 29)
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
	q = Fn3496(m, l0)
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
	c = Fn2951(m, b)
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
	am = Fn3359(m, l1, c, al)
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
	Fn3472(m, l0, l1, 2)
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
	Fn2997(m, V+W*i, Y)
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
	Fn3472(m, l0, l1, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	ai = Fn3360(m, l1, c, ah)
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
	Fn2997(m, ap+aq*k, as)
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
	Fn2997(m, c, aA)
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
	N = Fn3480(m, l0, a5+a6*t)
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
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[27]))))
	if aR == 2 {
		goto P
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aS)
d:
	I = Fn3480(m, l0, p)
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
	Fn2997(m, aW+aX*s, aZ)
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
	Fn2997(m, ba+bb*u, bd)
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
func Fn3636(m *base.Module, l0 int32, l1 int32) {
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
	B = Fn9547(m, u, A)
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
	Fn9530(m, O, N, 0, L, K)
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
	k = Fn3621(m, j, 4)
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
	ad = Fn3637(m, e, q, s, k)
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
	Fn9529(m, 2, 4)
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
	am = Fn9553(m, v, b+32, C)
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
	J = Fn9547(m, x, I)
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
	ap = Fn9553(m, w, b+28, F)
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
	Fn9538(m, 2, 8959199, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto d
o:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9223372034707292161
	Fn9538(m, 3, 8959199, b+16)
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
func Fn4163(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[3])) = l
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l
	ab = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 16
	Fn11872(m, 2, 8568349, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = 0
	H = c
h:
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	n = q
	r = h
	s = l
	t = G
	u = H
	v = d
i:
	*(*int32)(unsafe.Add(a, _consts[29])) = n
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
	Fn11770(m, b+208)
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
	Q = Fn9565(m, P, 9053415, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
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
	W = 25637712
	k = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = k | 16384
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if k&32768 != 0 {
		goto q
	}
	Y = 25638312
	Z = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b + 32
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
	Fn11872(m, 8, 8834000, 0)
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
	B = Fn4255(m, b+208, 2)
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
	F = Fn4255(m, b+208, 2)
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
	Fn11621(m, t)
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
	Fn9443(m, t)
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
	Fn12165(m, x, K)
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
func Fn4551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	R = Fn11261(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	T = Fn11261(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = Fn20090(m, V, l1)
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
	Fn9584(m, l2, 8537559, 5, g)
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
	Fn4517(m, P, l0, 8977132, 325)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		o = p
		goto e
	}
a:
	return 0
m:
	al = *(*int32)(unsafe.Add(a, _consts[31]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+176))
	Fn9581(m, l2, 8809326, 11, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn9577(m, l2, 8809039, 8, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
f:
	ah = *(*int32)(unsafe.Add(a, _consts[31]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+120))
	Fn9581(m, l2, 8809326, 11, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn9577(m, l2, 8809039, 8, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
o:
	Fn9597(m, g, 8992729)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto f
n:
	ac = *(*int32)(unsafe.Add(a, _consts[31]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+180))
	Fn9581(m, l2, 8809326, 11, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn9577(m, l2, 8809039, 8, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
p:
	Y = *(*int32)(unsafe.Add(a, _consts[31]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+248))
	Fn9581(m, l2, 8809326, 11, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn9577(m, l2, 8809039, 8, 0)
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
	at = Fn19937(m, k, 1)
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
	Fn9582(m, l2, 8809157, 16, r)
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
	aE = Fn19937(m, n, 1)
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
	Fn9582(m, l2, 8838654, 5, s)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn5327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, ah, bG, n, ai, aj, bH, ak, al, e, bI, bJ, c, am, bK, bL int32
	var b, bM, an, ao, o, p, ap, bN, aq, bO, ar, q, as, r, bP, bQ int32
	var bR, at, au, s, t, av, bS, aw, bT, ax, u, ay, v, bU, h, i int32
	var bV, bW, bX, az, bY, aA, bZ, aB, aC, k, b0, b1, aD, w, f, j int32
	var x, aE, b2, b3, b4, aF, b5, aG, b6, aH, aI, l, b7, b8, aJ, y int32
	var g, b9, ca, cb, cc, cd, aK, ce, cf, cg, ch, aL, ci, cj, aM, aN int32
	var z, A, aO, ck, aP, cl, aQ, B, aR, C, cm, aS, cn, aT, aU, D int32
	var E, aV, co, aW, cp, aX, F, aY, G, aZ, cq, a0, a1, H, I, a2 int32
	var cr, a3, cs, a4, J, a5, K, a6, ct, a7, a8, L, N, a9, cu, ba int32
	var cv, bb, O, bc, P, bd, cw, cx, cy, d, be, bf, bg, Q, R, bh int32
	var cz, bi, cA, bj, S, bk, T, cB, cC, bl, bm, bn, U, V, bo, cD int32
	var bp, cE, bq, W, br, X, cF, cG, bs, bt, Y, Z, bu, cH, bv, cI int32
	var bw, aa, bx, ab, cJ, cK, by, bz, ac, ad, bA, cL, bB, cM, bC, ae int32
	var bD, af, cN, bE int32
	var bF int64
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ag
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	if l1 == ag {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ah != 7 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ai == 0 {
		goto c
	}
	aj = l2 & 2
	bH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ak = 0
	al = ai
	e = bH
C:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bI&4 != 0 {
		goto D
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = bJ
	am = e + 24
E:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch bK {
	case 0:
		goto a
	default:
		b = e
	case 10:
		goto F
	}
G:
	if c != 0 {
		goto H
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cy != 6 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if l2&4 == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if be == 7 {
		goto I
	}
	bl = be
J:
	if bl != 5 {
		goto e
	}
	bm = d + 16
	bn = 9014869
	if bm == bn {
		goto K
	}
	U = bm
	V = bn
	bo = 5
L:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[32]))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[32]))))
	if bp == bq {
		goto M
	}
	X = bp - bq
l:
	if X != 0 {
		goto e
	}
	cF = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(cF)
a:
	bE = al - 1
	if bE != 0 {
		ak = c
		al = bE
		e = am
		goto C
	}
c:
	return
B:
	if l2&2 == 0 {
		goto c
	}
	if ah != 3 {
		goto c
	}
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bG)
	return
D:
	c = ak
	am = e + 16
	goto E
F:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	b = bL + 8
	goto G
H:
	if aj == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bM != 10 {
		goto f
	}
	an = c + 16
	ao = 9050932
	if an == ao {
		goto N
	}
	o = an
	p = ao
	ap = 10
O:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[32]))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[32]))))
	if aq == ar {
		goto P
	}
	r = aq - ar
m:
	if r != 0 {
		goto f
	}
	bP = Fn11668(m, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bP)
	goto a
f:
	if l2&16 == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bR != 5 {
		goto d
	}
	at = c + 16
	au = 9028236
	if at == au {
		goto Q
	}
	s = at
	t = au
	av = 5
R:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[32]))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[32]))))
	if aw == ax {
		goto S
	}
	v = aw - ax
n:
	if v != 0 {
		goto d
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bU != 7 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = 0
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bV&4 != 0 {
		goto T
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+(bZ|i)<<2)))
	if aB == -1 {
		w = i
		goto g
	}
	aC = aB
U:
	k = aC + aA
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if b0 != i {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if b1 != 0 {
		goto o
	}
	f = k
p:
	if f == 0 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	x = 1
	aE = 0
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if b2&4 != 0 {
		goto V
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+(b6|x)<<2)))
	if aH == -1 {
		y = aE
		goto h
	}
	aI = aH
W:
	l = aI + aG
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if b7 != x {
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if b8 != 0 {
		goto r
	}
	g = l
s:
	if g == 0 {
		goto q
	}
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(b9)
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ca == 4 {
		goto X
	}
	cc = Fn11642(m, f, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	aK = cc
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aK
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ce == 4 {
		goto Z
	}
	cg = Fn11642(m, g, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cg
	goto a
N:
	r = 0
	goto m
aa:
	r = 0
	goto m
P:
	q = 1
	as = ap - q
	if as != 0 {
		o = o + q
		p = p + q
		ap = as
		goto O
	}
	goto aa
b:
	return
d:
	if l2&64 == 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cj != 9 {
		goto a
	}
	aM = c + 16
	aN = 9106446
	if aM == aN {
		goto ab
	}
	z = aM
	A = aN
	aO = 9
ac:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[32]))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[32]))))
	if aP == aQ {
		goto ad
	}
	C = aP - aQ
t:
	if C != 0 {
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cm != 6 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	cn = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if cn != 3 {
		goto i
	}
	aT = aS + 16
	aU = 9077018
	if aT == aU {
		goto ae
	}
	D = aT
	E = aU
	aV = 3
af:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[32]))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[32]))))
	if aW == aX {
		goto ag
	}
	G = aW - aX
u:
	if G == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	cq = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if cq != 3 {
		goto i
	}
	a0 = aZ + 16
	a1 = 9074689
	if a0 == a1 {
		goto ah
	}
	H = a0
	I = a1
	a2 = 3
ai:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[32]))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[32]))))
	if a3 == a4 {
		goto aj
	}
	K = a3 - a4
v:
	if K == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	ct = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if ct != 3 {
		goto i
	}
	a7 = a6 + 16
	a8 = 9016064
	if a7 == a8 {
		goto ak
	}
	L = a7
	N = a8
	a9 = 3
al:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[32]))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[32]))))
	if ba == bb {
		goto am
	}
	P = ba - bb
w:
	if P == 0 {
		goto j
	}
i:
	bd = 0
	Fn8929(m, bd, 2, 9269324, bd)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	goto a
Q:
	v = 0
	goto n
an:
	v = 0
	goto n
S:
	u = 1
	ay = av - u
	if ay != 0 {
		s = s + u
		t = t + u
		av = ay
		goto R
	}
	goto an
q:
	aL = 0
	Fn8929(m, aL, 2, 8505108, aL)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	goto a
g:
	f = w
	goto p
T:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(i) < uint32(bW) {
		goto ao
	}
ap:
	f = 0
	goto p
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	az = bX + 0
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if bY != 0 {
		w = az
		goto g
	}
	goto ap
aq:
	w = i
	goto g
o:
	aD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aD != -1 {
		aC = aD
		goto U
	}
	goto aq
h:
	g = y
	goto s
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(x) < uint32(b3) {
		goto ar
	}
as:
	g = 0
	goto s
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aF = b4 + 16
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+8)))
	if b5 != 0 {
		y = aF
		goto h
	}
	goto as
at:
	y = aE
	goto h
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aJ != -1 {
		aI = aJ
		goto W
	}
	goto at
X:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = cb
	goto Y
Z:
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cf
	goto a
ab:
	C = 0
	goto t
au:
	C = 0
	goto t
ad:
	B = 1
	aR = aO - B
	if aR != 0 {
		z = z + B
		A = A + B
		aO = aR
		goto ac
	}
	goto au
j:
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cx
	goto a
ae:
	G = 0
	goto u
av:
	G = 0
	goto u
ag:
	F = 1
	aY = aV - F
	if aY != 0 {
		D = D + F
		E = E + F
		aV = aY
		goto af
	}
	goto av
ah:
	K = 0
	goto v
aw:
	K = 0
	goto v
aj:
	J = 1
	a5 = a2 - J
	if a5 != 0 {
		H = H + J
		I = I + J
		a2 = a5
		goto ai
	}
	goto aw
ak:
	P = 0
	goto w
ax:
	P = 0
	goto w
am:
	O = 1
	bc = a9 - O
	if bc != 0 {
		L = L + O
		N = N + O
		a9 = bc
		goto al
	}
	goto ax
e:
	if l2&8 == 0 {
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cG != 3 {
		goto k
	}
	bs = d + 16
	bt = 9018567
	if bs == bt {
		goto ay
	}
	Y = bs
	Z = bt
	bu = 3
az:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[32]))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[32]))))
	if bv == bw {
		goto aA
	}
	ab = bv - bw
x:
	if ab != 0 {
		goto k
	}
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(cJ)
	goto a
I:
	bf = d + 16
	bg = 9108525
	if bf == bg {
		goto aB
	}
	Q = bf
	R = bg
	bh = 7
aC:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[32]))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[32]))))
	if bi == bj {
		goto aD
	}
	T = bi - bj
y:
	if T == 0 {
		goto aE
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = cC
	goto J
aB:
	T = 0
	goto y
aF:
	T = 0
	goto y
aD:
	S = 1
	bk = bh - S
	if bk != 0 {
		Q = Q + S
		R = R + S
		bh = bk
		goto aC
	}
	goto aF
aE:
	cB = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(cB)
	goto a
K:
	X = 0
	goto l
aG:
	X = 0
	goto l
M:
	W = 1
	br = bo - W
	if br != 0 {
		U = U + W
		V = V + W
		bo = br
		goto L
	}
	goto aG
k:
	if aj == 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cK != 10 {
		goto a
	}
	by = d + 16
	bz = 9050932
	if by == bz {
		goto aH
	}
	ac = by
	ad = bz
	bA = 10
aI:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[32]))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[32]))))
	if bB == bC {
		goto aJ
	}
	af = bB - bC
z:
	if af != 0 {
		goto a
	}
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cN)
	goto a
ay:
	ab = 0
	goto x
aK:
	ab = 0
	goto x
aA:
	aa = 1
	bx = bu - aa
	if bx != 0 {
		Y = Y + aa
		Z = Z + aa
		bu = bx
		goto az
	}
	goto aK
aH:
	af = 0
	goto z
A:
	af = 0
	goto z
aJ:
	ae = 1
	bD = bA - ae
	if bD != 0 {
		ac = ac + ae
		ad = ad + ae
		bA = bD
		goto aI
	}
	goto A
	goto A
}
func Fn5576(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = Fn11418(m, 8929654, 29)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		r = i
		goto d
	}
	s = Fn11418(m, 8820522, 28)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = Fn11418(m, 8550407, 26)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = Fn11418(m, 8807245, 25)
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
	Fn9443(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = W + 5
	f = Fn9490(m, x&-8+24)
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
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(A)+4)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(A))) = aa
	ab = Fn12070(m, b - -64, 255)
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
	Fn9443(m, d)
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
	l = Fn11854(m, 0, 8890249, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 9014332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	ah = Fn5476(m, l0, 0, b+328, 9029249, 8556832, b+32)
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
	ak = Fn5451(m, l0, aj, n)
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
	g = Fn5463(m, l0, b+332)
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
	I = Fn27774(m, e)
	a = m.M
	if I != 0 {
		goto v
	}
w:
	m.G0 = e + 16
	as = *(*int32)(unsafe.Add(a, uint32(b)+328))
	at = Fn5451(m, l0, as, n)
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
	Fn9443(m, aw)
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
	R = Fn11418(m, 8820745, 18)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = R
	goto h
i:
	Fn28045(m, c)
	a = m.M
	goto b
j:
	base.MemoryCopy(m, y, k+16, z)
	goto k
l:
	Fn28045(m, d)
	a = m.M
	goto c
m:
	h = t
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j * 1000
	E = 2
	*(*int32)(unsafe.Add(a, uint32(b+20))) = E
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 9014252
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9014332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	af = Fn5476(m, l0, 0, b+328, 9029249, 8877359, b)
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
	Fn9443(m, g)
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
	Fn9443(m, g)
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
	*(*int32)(unsafe.Add(a, _consts[35])) = I
	goto w
}
func Fn6533(m *base.Module, l0 int32, l1 int32) {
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
	be = Fn9565(m, bd, 8509700, c)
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
	i = Fn9490(m, w&-8+24)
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
	Fn27549(m)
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
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn6481(m, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
d:
	bj = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn9541(m, bj, 3, 8750329, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
e:
	bm = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn9541(m, bm, 4, 8747892, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
f:
	bo = *(*int32)(unsafe.Add(a, _consts[36]))
	bp = Fn9987(m, bo, 8424513, 0)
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
	Fn27517(m, b - -64, b+4, b+a6)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn27454(m, b+128, b - -64)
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
	Fn27455(m, b+128, bt, J)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn27455(m, b+128, 24419120, (0-J)&15)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn27518(m, s, bs, j, b+4, b+16)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn27455(m, b+128, s, j)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn27455(m, b+128, 24419120, (0-j)&15)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn27455(m, b+128, b+56, 8)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	Fn27455(m, b+128, b+56, 8)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn27456(m, b+128, s+base.I32_wrap_i64(j))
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
	Fn9443(m, i)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[36]))
	b9 = Fn9987(m, b8, 8424513, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6965(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, ax, b, K, c, ay, az, L, aA, N, aB, aC, o, O, aD, P int32
	var aE, aF, d, aG, aH, aI, Q, e, p, R, q, aJ, r, aK, aL, S int32
	var aM, s, T, U, V, W, f, t, X, u, aN, v, aO, aP, Y, aQ int32
	var w, Z, aa, ab, g, aR, aS, x, aT, ac, aU, ad, aV, aW, h, aX int32
	var aY, aZ, ae, i, y, af, z, a0, A, a1, a2, ag, a3, B, ah, ai int32
	var aj, ak, j, C, al, D, a4, E, a5, a6, am, a7, F, an, ao, ap int32
	var k, a8, a9, aq, l, G, ar, H, ba, I, bb, bc, as, bd, J, at int32
	var au, av, aw, be, bf int32
	_, _, _, _, _, _, _, _ = ay, aG, aK, aO, aX, a1, a5, bb
	n = 0
	ax = m.G0
	b = ax - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ay = Fn11745(m, b+24, c, n)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = c
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < aC {
		goto f
	}
	ac = n
g:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = aU + ac*40
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	h = 0
	aX = Fn11440(m, aV, aW, h, 8436184, 7, b+8, h, h, h)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch aZ {
	case 0:
		goto h
	default:
	case 3:
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C != 0 {
		goto j
	}
	E = j
k:
	a5 = Fn11745(m, b+24, E, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	F = E
	an = am
	ao = a7
l:
	if j == 0 {
		k = F
		goto b
	}
	ap = 16
	base.MemoryCopy(m, an+ao+ap, ak+ap, j)
	k = F
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = k
	Fn11805(m, b+8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
h:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G != 0 {
		goto m
	}
	I = l
n:
	bb = Fn11745(m, b+24, I, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(as)+12))
	J = I
	at = bd
	au = as
o:
	if l != 0 {
		goto p
	}
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+J)+16)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = J
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.G0 = b + 32
	return bf
a:
	return 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = 16
	base.MemoryCopy(m, L+aA+N, K+N, c)
	goto e
f:
	o = 24
	O = n
r:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = aD + o
	aE = *(*int32)(unsafe.Add(a, uint32(P-16)))
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	d = 0
	aG = Fn11440(m, aE, aF, d, 8436184, 7, b+8, d, d, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch aI {
	case 0:
		goto s
	default:
	case 3:
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t != 0 {
		goto u
	}
	v = f
v:
	aO = Fn11745(m, b+24, v, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	w = v
	Z = Y
	aa = aQ
w:
	if f == 0 {
		g = w
		goto c
	}
	ab = 16
	base.MemoryCopy(m, Z+aa+ab, W+ab, f)
	g = w
c:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = g
	Fn11805(m, b+8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
s:
	x = O + 1
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x < aT {
		o = o + 40
		O = x
		goto r
	}
	ac = x
	goto g
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	e = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		goto x
	}
	r = e
y:
	aK = Fn11745(m, b+24, r, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	s = r
	T = S
	U = aM
z:
	if e == 0 {
		g = s
		goto c
	}
	V = 16
	base.MemoryCopy(m, T+U+V, Q+V, e)
	g = s
	goto c
x:
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = R + e
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(q) < uint32(aJ) {
		s = q
		T = p
		U = R
		goto z
	}
	r = q
	goto y
u:
	X = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = X + f
	aN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(u) < uint32(aN) {
		w = u
		Z = t
		aa = X
		goto w
	}
	v = u
	goto v
i:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y != 0 {
		goto A
	}
	A = i
B:
	a1 = Fn11745(m, b+24, A, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	B = A
	ah = ag
	ai = a3
C:
	if i == 0 {
		k = B
		goto b
	}
	aj = 16
	base.MemoryCopy(m, ah+ai+aj, ae+aj, i)
	k = B
	goto b
A:
	af = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = af + i
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(z) < uint32(a0) {
		B = z
		ah = y
		ai = af
		goto C
	}
	A = z
	goto B
j:
	al = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = al + j
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(D) < uint32(a4) {
		F = D
		an = C
		ao = al
		goto l
	}
	E = D
	goto k
m:
	ar = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = ar + l
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(H) < uint32(ba) {
		J = H
		at = ar
		au = G
		goto o
	}
	I = H
	goto n
p:
	av = 16
	base.MemoryCopy(m, at+au+av, aq+av, l)
	goto q
}
func Fn7012(m *base.Module, l0 int32) {
	a := m.M
	var A, b, B, i, C, D, E, F, p, G, H, f, I, j, J, q int32
	var K, k, r, L, s, N, O, P, Q, t, R, u, v, S, T, U int32
	var w, V, W, X, Y, Z, g, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, h, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, l, aC, aD, aE, aF, aG, n, aH, x, aI, d, aJ int32
	var aK, aL, aM, y, aN, e, aO, aP, aQ, aR, c, o, z, aS, aT, aU int32
	var aV, aW, aX int32
	_, _, _ = V, aa, ao
	A = m.G0
	b = A - 48
	m.G0 = b
	Fn6976(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+64))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, uint32(p)+64))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	f = m.T0[H].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	if q&65280 == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
f:
	k = l0 + 48
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(r)+64))
	s = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if s != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Q
	t = 4
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = t
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if R != 0 {
		goto d
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = u | 65536
	if u&256 != 0 {
		goto l
	}
m:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if X != 3 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 0
	aa = Fn11440(m, Y, Z, g, 8685136, 11, b+32, g, g, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if ac != 0 {
		goto n
	}
	aj = Fn11668(m, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn11805(m, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if aj == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = 0
	ao = Fn11440(m, am, an, h, 8685120, 11, b, h, h, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if aq != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[37]))
	az = Fn9575(m, l0+88, ay, 2, b, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if az != -1 {
		goto e
	}
	l = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aC&16 == l {
		n = l
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if aE == 25640040 {
		n = l
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	n = base.B2i32(aG == 25640372) ^ 1
g:
	if n == 0 {
		goto b
	}
h:
	Fn9985(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if x&9 != 0 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)+64))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	m.T0[aU].(func(*base.Module, int32))(m, o)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aW + 1
b:
	m.G0 = b + 48
	return
a:
	return
d:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aX & -65537
	goto b
i:
	m.T0[s].(func(*base.Module, int32, int32))(m, r, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if O == 0 {
		goto k
	}
	Fn11805(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = 0
	goto j
l:
	v = l0 + 32
	S = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if T == 10 {
		goto s
	}
	w = v
t:
	V = Fn9599(m, S, k, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto m
s:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	w = U + 8
	goto t
n:
	Fn11805(m, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if ae&16 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if ag == 25640040 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if base.B2i32(ai == 25640372) == 0 {
		goto h
	}
	goto b
o:
	Fn11805(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if as&16 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if au == 25640040 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if base.B2i32(aw == 25640372) == 0 {
		goto h
	}
	goto b
p:
	if x&8 != 0 {
		goto u
	}
	y = l0 + 32
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if aN == 6 {
		goto v
	}
	aQ = Fn11655(m, y)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	c = aQ
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c
	goto q
u:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aI == 6 {
		goto w
	}
	aL = Fn11655(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	c = aL
	goto c
w:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aJ&64 != 0 {
		c = d
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
	c = d
	goto c
v:
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aO&64 != 0 {
		c = e
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aP + 1
	c = e
	goto c
r:
	z = 0
	Fn11878(m, z, 8872572, z)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7569(m *base.Module, l0 int32, l1 int32) {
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
	J = Fn9547(m, t, I)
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
	Fn9530(m, l, j, 0, n, k)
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
	Fn7568(m, A, b+8, O, Q, 0, B, P, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C != 0 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn9529(m, F, 4)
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
	ap = Fn9553(m, w, b+x, x)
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
	N = Fn9547(m, v, L)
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
	Fn8929(m, W, 8192, 8939496, W)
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
		V = 8710982
	}
Q:
	c = V
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn9537(m, 1, 8680384, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto g
O:
	V = 8705109
	goto Q
C:
	c = 8780740
	goto a
B:
	c = 8800673
	goto a
J:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	c = 8493992
	goto a
N:
	c = 8896023
	goto a
M:
	c = 8891287
	goto a
G:
	c = 8414685
	goto a
L:
	c = 8839066
	goto a
K:
	c = 8839331
	goto a
I:
	c = 8869551
	goto a
F:
	c = 8758555
	goto a
E:
	c = 8494133
	goto a
D:
	c = 8459864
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
	o = Fn9495(m, d, 1, e, 24)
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
	p = Fn9490(m, e&-8+24)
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
func Fn8685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var e, E, f, g, F, G, n, H, k, q, I, J, K, r, L, N int64
	var O, s, P, Q, R, o, S int64
	var T, d, t, U, h, V, W, u, X, Y, i, v, l, w, Z, aa int32
	var x, ab, p, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, y, an int32
	var ao, ap, aq, ar, as, z, at, A, b, au, B, av, aw, ax, ay, az int32
	var aA, c, j, aB, C, aC, aD, D, aE, aF, aG, aH int32
	_, _, _ = ak, ar, aF
	e = l3
	T = m.G0
	d = T - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t&2 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U == 0 {
		goto d
	}
	h = l0 + 20
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(W) <= uint32(V) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u <= 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	i = X + Y*(u-1)
i:
	v = t & 512
	if v != 0 {
		goto j
	}
	f = 0
k:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ac == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ad != 0 {
		goto l
	}
m:
	if v == 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	y = Fn28022(m, am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*uint32)(unsafe.Add(a, uint32(d)+20)) = uint32(e)
	*(*uint32)(unsafe.Add(a, uint32(d)+28)) = uint32(f)
	g = e - f
	*(*uint32)(unsafe.Add(a, uint32(d)+24)) = uint32(g)
	ar = m.T0[ao].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, ap-1, 0, 9229966, d+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	z = l0 + 96
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	A = Fn11258(m, z, at, y)
	a = m.M
	if A != 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	B = Fn11298(m, z, au, y, d+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if aw&128 != 0 {
		goto p
	}
	az = Fn9472(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = az
q:
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
c:
	j = l0 + 36
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aB == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if C <= 0 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	D = aC + aD*(C-1)
s:
	S = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = S + e
	aE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aE - 1
	aF = Fn11755(m, j, d+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aH - 1
d:
	m.G0 = d + 48
	return 0
h:
	i = 0
	goto i
j:
	l = l0 + 36
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if w <= 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	x = Z + aa*(w-1)
u:
	E = *(*int64)(unsafe.Add(a, uint32(x)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ab - 1
	f = E
	goto k
t:
	x = 0
	goto u
l:
	ae = Fn28022(m, p)
	a = m.M
	af = Fn11258(m, l0+52, p, ae)
	a = m.M
	if af == 0 {
		goto b
	}
	goto m
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	ak = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, ai-1, 0, 8560580, d)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		goto b
	}
a:
	return 0
o:
	b = *(*int32)(unsafe.Add(a, uint32(A)))
	F = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if uint64(f) < uint64(F) {
		goto v
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint64(f) <= uint64(G) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
e:
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	H = *(*int64)(unsafe.Add(a, uint32(b)+56))
	k = n + 1
	q = base.I64_div_u_s(n*H+f, k)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(g) < uint64(I) {
		goto w
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(g) <= uint64(J) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
f:
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = base.I64_div_u_s(K*n+g, k)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	L = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if uint64(e) < uint64(L) {
		goto x
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if uint64(e) <= uint64(N) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
g:
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	O = *(*int64)(unsafe.Add(a, uint32(b)+88))
	s = base.I64_div_u_s(O*n+e, k)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	if uint64(k) < 11 {
		goto c
	}
	if uint64(q) < uint64(f) {
		goto y
	}
z:
	if uint64(r) < uint64(g) {
		goto A
	}
B:
	if uint64(e) <= uint64(s) {
		goto c
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R + 1
	goto c
v:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	goto e
w:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	goto f
x:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	goto g
y:
	P = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P + 1
	goto z
A:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q + 1
	goto B
p:
	ax = Fn9441(m, 104)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = ax
	goto q
r:
	D = 0
	goto s
}
func Fn9378(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, T, U, n, v, w, V, h, o, x, y, z, A, f, c, W int32
	var B, X, Y, Z, aa, d, C, D, ab, E, ac, F, ad, b, ae, af int32
	var ag, ah, ai, G, aj, ak, al, g, am, i, an, j, H, I, ao, ap int32
	var e, aq, p, J, ar, as, k, at, au, av, aw, l, ax, q, ay, az int32
	var r, K, aA, aB, aC, s, aD, L, aE, N, aF, aG, aH, aI, t, aJ int32
	var O, aK, P, aL, aM, aN, aO, aP, u, aQ, Q, aR, R, aS, aT, aU int32
	var aV int32
	_ = av
	S = m.G0
	m.G0 = S - 32
	T = m.G0
	if T < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + U
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if v == 12 {
		goto l
	}
	h = n
	o = v
m:
	x = o & 255
	if x != 7 {
		goto n
	}
	f = h
o:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(W) < 2 {
		goto p
	}
	B = Fn11286(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y&64 != 0 {
		g = B
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z - 1
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	g = aa
c:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn10363(m, g, am, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if H&6 != 0 {
		goto q
	}
	switch H - 1 {
	case 0:
		goto r
	default:
		e = 0
	case 7:
		goto s
	}
d:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aq != 10 {
		k = i
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	J = p + 8
	ar = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ar == 0 {
		k = J
		goto g
	}
	Fn10354(m, p, e, l1, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = J
t:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ax == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + az
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if K&65280 == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aA + 1
h:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aB&6 == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aD == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aE - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aQ == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aR - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11804(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
i:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = m.G0
	m.G0 = aV + 32
	return aU + 56
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	h = w
	o = V
	goto m
e:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aH&6 == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aJ == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aK - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11804(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
f:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = 1
	goto b
j:
	D = C & 255
	if D == 8 {
		goto u
	}
	if uint32(D) <= 2 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10362(m, d, ak, l1, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
n:
	if x != 10 {
		d = h
		C = o
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = y + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if A != 7 {
		d = z
		C = A
		goto j
	}
	f = z
	goto o
p:
	g = c
	goto c
a:
	return 0
u:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ac == 1 {
		goto w
	}
	F = 0
x:
	Fn10361(m, ab, E+F, l1, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
w:
	F = 16
	goto x
v:
	b = Fn11261(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if af != 2 {
		g = b
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	G = ai - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		g = b
		goto c
	}
	Fn11322(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
q:
	e = l0 + j
	goto d
s:
	I = l0 + j
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if ao != 0 {
		e = I
		goto d
	}
	Fn10105(m, j, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	e = 25638056
	goto d
r:
	e = j
	goto d
g:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[38])))
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, k, k, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = k
	goto t
}
func Fn10397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, K, b, t, u, L, v, j, N, O, w, P, g, o, Q, R int32
	var p, S, T, U, h, V, W, k, X, Y, Z, aa, ab, x, l, ac int32
	var ad, y, ae, af, f, z, A, B, ag, ah, c, ai, aj, ak, al, am int32
	var an, ao, ap, i, aq, ar, C, as, q, D, at, au, d, av, r, aw int32
	var ax, s, E, ay, e, az, F, aA, G, aB, H, aC, I, J, aD int32
	var aE, aF int64
	n = 0
	K = m.G0
	b = K - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t != 8 {
		goto k
	}
	v = l0
l:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if N == 6 {
		goto m
	}
	w = Fn11655(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = w
	o = w
n:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	p = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, o, 1, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if p == 0 {
		goto o
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ab != 15 {
		x = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if g == 0 {
		f = l
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ac&64 != 0 {
		f = l
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	y = ad - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		f = l
		goto d
	}
	Fn9443(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = l
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if z != 12 {
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if ai&1 == 0 {
		goto g
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aj == 10 {
		goto g
	}
	ak = Fn10385(m, c, l2, b+12, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = ak
c:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if av == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	s = l4 + ax
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if E&65280 == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	F = az - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G == 26 {
		goto r
	}
	I = e
	J = G
s:
	if J&-1008 != 0 {
		goto e
	}
	Fn11215(m, I)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
e:
	m.G0 = b + 48
	return
i:
	Fn10322(m, l0, l1, l3, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
	f = 0
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	goto b
k:
	if t != 10 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if L != 8 {
		goto i
	}
	v = u + 8
	goto l
m:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = n
	o = O
	goto n
a:
	return
o:
	T = *(*int32)(unsafe.Add(a, uint32(j)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	h = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, o, 1, b+32, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h == b+16 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if aa == 0 {
		x = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
	goto b
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if W != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X != 1 {
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(h))) = aE
	Fn9486(m, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
p:
	A = 25638056
	if z == 15 {
		d = A
		goto c
	}
	B = 0
	Fn11878(m, B, 8492228, B)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = A
	goto c
g:
	if f == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if am&33554431 == 0 {
		goto j
	}
	an = Fn10416(m, f, c, l2, b+12, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = an
	goto c
j:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ap != 10 {
		goto u
	}
	if c == l2 {
		d = c
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	q = C
	D = as + 1
v:
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if at != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	d = c
	goto c
u:
	i = Fn9465(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 778
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aF
	q = i
	D = 2
	goto v
w:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	goto x
q:
	Fn11804(m, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
r:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if aB&2 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = H
	J = aC
	goto s
}
func Fn10642(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11804(m, C)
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
	Fn10322(m, k, q, l1, l0)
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
	aE = Fn28009(m, n+16, i+16, U)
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
	Fn10071(m, d, 8405036)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
y:
	N = *(*int32)(unsafe.Add(a, _consts[39]))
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
	as = Fn11551(m, ar, t)
	a = m.M
	u = as
k:
	if u != 0 {
		goto a
	}
	goto z
D:
	an = Fn10033(m)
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
	Fn10069(m, d)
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
	Q = Fn11286(m, g)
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
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn9486(m, p)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10991(m *base.Module, l0 int32, l1 int32) int32 {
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
	af = *(*int32)(unsafe.Add(a, _consts[40]))
	z = *(*int32)(unsafe.Add(a, uint32(af+y)))
	if z != 0 {
		goto n
	}
o:
	ag = Fn9568(m, c)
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
	al = Fn28009(m, j+16, e+16, E)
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
	ap = Fn11575(m, ao, H)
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
	Fn10085(m, b, e)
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
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aI = Fn9570(m, c)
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
	Fn11878(m, 0, 9032113, d)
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
	Fn11809(m, o)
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
	Fn10070(m, x)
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
	O = 8907126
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
	Fn11878(m, 0, 9031979, d+32)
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
	O = 8789122
	goto I
J:
	P = 8970458
	goto K
y:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = au
	Fn11878(m, 0, 8401122, d+16)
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
	aO = Fn9569(m, b, e, aN)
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
func Fn11732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, d, g, A, B, aq, e, ar, as, C, D, E, F, G, H, q int32
	var at, r, s, I, J, K, L, t, N, O, P, au, k, Q, av, f int32
	var R, h, aw, ax, S, j, b, ay, T, U, V, az, aA, u, v, aB int32
	var W, w, X, l, n, aC, Y, aD, aE, Z, x, aa, y, o, aF, aG int32
	var ab, aH, ac, aI, c, aJ, aK, aL, aM, aN, aO, aP, aQ, ad, aR, aS int32
	var aT, ae, aU, af, aV, ag, ah, aW, p, ai, aX, i, aj, ak, aY, aZ int32
	var z, al, a0, am, a1, a2, an, a3, ao int32
	_, _, _ = aw, az, aM
	ap = m.G0
	d = ap - 32
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3 != 0 {
		goto k
	}
l:
	B = g
m:
	aq = *(*int32)(unsafe.Add(a, uint32(B)+24))
	e = Fn11264(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn11272(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = 0
	if g != 0 {
		goto n
	}
	H = C
o:
	q = Fn9490(m, H)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if g != 0 {
		goto p
	}
q:
	Fn9443(m, q)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if ai == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)+16))
	i = aX
	aj = ai
	ak = 0
r:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aY&4 != 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = aZ
	al = i + 24
t:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch a0 {
	case 0, 12:
		goto f
	default:
	}
	am = Fn11292(m, e, z, i)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+9)))
	if a2 == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	a3 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a3 + 1
f:
	ao = aj - 1
	if ao != 0 {
		i = al
		aj = ao
		ak = z
		goto r
	}
d:
	m.G0 = d + 32
	return e
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A != 0 {
		B = A
		goto m
	}
	goto l
a:
	return 0
n:
	D = C
	E = g
u:
	F = D + 4
	G = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if G != 0 {
		D = F
		E = G
		goto u
	}
	H = F
	goto o
p:
	r = q
	s = g
	I = 0
v:
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	J = I + 1
	K = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if K != 0 {
		r = r + 4
		s = K
		I = J
		goto v
	}
	L = g + 88
	t = J
w:
	N = t - 1
	O = *(*int32)(unsafe.Add(a, uint32(q+N<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+108))
	if P != 0 {
		goto x
	}
y:
	if 2 <= t {
		t = N
		goto w
	}
	goto q
x:
	au = *(*int32)(unsafe.Add(a, uint32(O)+104))
	k = au
	Q = P * 24
z:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if av == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if R&16 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if R&2 == 0 {
		c = h
		goto c
	}
	aw = Fn9858(m, h, d+16, d+12, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = Fn28022(m, S)
	a = m.M
	b = Fn9490(m, j&-8+24)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	T = b + 16
	if j != 0 {
		goto A
	}
B:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(j+T))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V == U {
		goto C
	}
	u = V
D:
	v = *(*int32)(unsafe.Add(a, uint32(L)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	W = *(*int32)(unsafe.Add(a, uint32(v+(aB|u)<<2)))
	if W == -1 {
		goto E
	}
	w = W + v
	X = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if X == b {
		y = w
		goto g
	}
	l = w
	n = X
F:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aC != u {
		goto e
	}
	if n == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Y != aD {
		goto e
	}
	aE = Fn28009(m, n+16, b+16, Y)
	a = m.M
	if aE == 0 {
		y = l
		goto g
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Z == -1 {
		goto G
	}
	x = Z + v
	aa = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aa != b {
		l = x
		n = aa
		goto F
	}
	y = x
g:
	o = y
h:
	if o == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if aG&1 == 0 {
		goto i
	}
	c = b
c:
	if l1 != 0 {
		goto H
	}
I:
	if l2 == 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	aM = Fn11293(m, e, c, d+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
j:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c == aT {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ae&64 != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	af = aU - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	if ae&128 != 0 {
		goto L
	}
	Fn9443(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
b:
	ag = 24
	ah = Q - ag
	if ah != 0 {
		k = k + ag
		Q = ah
		goto z
	}
	goto y
A:
	base.MemoryCopy(m, T, S, j)
	goto B
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab&64 != 0 {
		c = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = aH - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		c = h
		goto c
	}
	if ab&128 != 0 {
		goto M
	}
	Fn9443(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = h
	goto c
C:
	az = Fn11774(m, b)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = aA
	goto D
E:
	o = 0
	goto h
G:
	o = 0
	goto h
M:
	Fn28045(m, b)
	a = m.M
	c = h
	goto c
H:
	aJ = Fn11553(m, l0, c, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == -1 {
		goto j
	}
	goto I
N:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aO)+8)))
	if aP == 0 {
		goto O
	}
P:
	ad = Fn11297(m, e, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(ad))) = l0 + aS
	goto j
J:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aL == 0 {
		goto N
	}
	goto K
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aQ | 32
	goto P
L:
	Fn28045(m, c)
	a = m.M
	goto b
s:
	z = ak
	al = i + 16
	goto t
}
func Fn11791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, ap, x, d, T, U, V, y, b, z, c, W, A, X, B, l int32
	var Y, C, n, Z, D, o, aa, p, e, ab, ac, j, E, ad, F, ae int32
	var G, q, af, H, r, ag, I, s, ah, J, f, ai, aj, t, u, ak int32
	var aq, al, am, K, L, v, N, k, ar, O, g, as, P, h, at, Q int32
	var i, au, R, S, an, ao int32
	_, _, _, _ = ar, as, at, au
	w = *(*int32)(unsafe.Add(a, _consts[41]))
	if w != 0 {
		goto e
	}
	x = Fn28044(m, 28)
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
	Fn11874(m, 1, 8397417, 0)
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
	*(*int32)(unsafe.Add(a, _consts[41])) = ap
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
func Fn11929(m *base.Module, l0 int32) {
	a := m.M
	var b, U, V, W, X, c, p, d, q, u, v, j, Y, Z, w, r int32
	var x, y, k, aa, ab, z, ac, A, B, l, f, C, s, ad, D, E int32
	var t, ae, F, n, g, af, ag, G, H, I, J, K, ah, ai, L, N int32
	var aj, ak, o, al, am, O, h, an, ao, P, i, ap, aq, Q, ar, R int32
	var e, S, as, T int32
	_, _, _ = V, X, aj
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = Fn12029(m, U, 3)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = Fn12030(m, W)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	p = c + 4
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 1023 < d {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto a
	}
	u = c + 8
	v = u + q<<2
	j = u
l:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == Y {
		goto m
	}
	w = j + 4
	if uint32(w) < uint32(v) {
		j = w
		goto l
	}
a:
	if 1023 < d {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if r == 0 {
		goto b
	}
	x = c + 4108
	y = x + r<<2
	k = x
n:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == aa {
		goto o
	}
	z = k + 4
	if uint32(z) < uint32(y) {
		k = z
		goto n
	}
b:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if ac == d {
		goto p
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if af&64 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	G = ag - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto c
	}
	Fn28045(m, g)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H != 0 {
		goto r
	}
s:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I != 0 {
		goto t
	}
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J != 0 {
		goto v
	}
w:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K != 0 {
		goto x
	}
y:
	Fn11320(m, b+108)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	Fn11320(m, b+152)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if L != 0 {
		goto z
	}
A:
	N = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if 0 <= N {
		goto B
	}
C:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn28045(m, ak)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if al&64 != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	O = am - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		goto f
	}
	Fn28045(m, o)
	a = m.M
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if h != 0 {
		goto D
	}
E:
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if i != 0 {
		goto F
	}
G:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+360)))
	if ar != 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if R == 0 {
		goto g
	}
	e = R
H:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if as != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if T == e {
		goto h
	}
	Fn28045(m, T)
	a = m.M
h:
	Fn28045(m, e)
	a = m.M
	if S != 0 {
		e = S
		goto H
	}
g:
	Fn28045(m, b)
	a = m.M
	return
m:
	*(*int32)(unsafe.Add(a, uint32(p))) = q - 1
	Z = *(*int32)(unsafe.Add(a, uint32(v-4)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = r - 1
	ab = *(*int32)(unsafe.Add(a, uint32(y-4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	goto b
p:
	if d <= 0 {
		n = d
		goto d
	}
	A = c + 4108
	B = c + 8
	l = d
I:
	f = l - 1
	if 1024 < uint32(l) {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C != 0 {
		goto J
	}
K:
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if E == 0 {
		goto i
	}
	t = A
L:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if ae == f {
		n = f
		goto d
	}
	F = t + 4
	if uint32(F) < uint32(A+E<<2) {
		t = F
		goto L
	}
i:
	if 1 < l {
		l = f
		goto I
	}
	n = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = n
	goto q
J:
	s = B
M:
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if ad == f {
		n = f
		goto d
	}
	D = s + 4
	if uint32(D) < uint32(B+C<<2) {
		s = D
		goto M
	}
	goto K
r:
	Fn28045(m, H)
	a = m.M
	goto s
t:
	Fn28045(m, I)
	a = m.M
	goto u
v:
	Fn28045(m, J)
	a = m.M
	goto w
x:
	Fn28045(m, K)
	a = m.M
	goto y
e:
	return
z:
	Fn28045(m, L)
	a = m.M
	goto A
B:
	aj = Fn12030(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = -1
	goto C
D:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if an&64 != 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	P = ao - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto j
	}
	Fn28045(m, h)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto E
F:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ap&64 != 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = aq - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto k
	}
	Fn28045(m, i)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto G
}
func Fn12358(m *base.Module, l0 int32) {
	a := m.M
	var S, c, f, T, U, V, W, X, Y, e, g, Z, aa, h, ab, y int32
	var ac, ad, ae, af, ag, p, ah, i, ai, aj, ak, z, q, b, A, al int32
	var am, an, B, j, k, r, l, C, ao, ap, aq, ar, as, at, d, s int32
	var au, av, D, aw, ax, ay, az, E, t, u, aA, F, G, aB, aC, aD int32
	var aE, n, H, I, J, aF, K, o, L, N, v, O, P, aG, Q, w int32
	var R, x, aH int32
	_, _, _, _, _ = W, ae, al, ar, ay
	S = m.G0
	c = S - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	if T&64 != 0 {
		e = f
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 249 < U-V {
		e = f
		goto e
	}
	W = Fn12398(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = Y
e:
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Z == 60 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 9323685
	h = 0
	Fn12393(m, l0, 1, 74, 3, h, h, h, h, 8580673, c+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	return
a:
	return
l:
	y = 2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g + y
	ac = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ac + y
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if ad == 0 {
		goto m
	}
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	p = Fn12359(m, l0, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+52)))
	if ai&64 != 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if 249 < aj-ak {
		goto g
	}
	z = 0
o:
	q = z
	b = i
	A = 0
h:
	if q == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = B
	k = A
	r = B
q:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if l == 32 {
		goto b
	}
	if 2 <= uint32((l-9)&255) {
		goto r
	}
	if l != 10 {
		goto b
	}
	C = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao + C
s:
	Q = k + 1
	if Q < k {
		goto t
	}
	w = Q
u:
	R = 1
	x = j + R
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aH != 0 {
		j = x
		k = w
		r = r + R
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	q = 0
	A = w
	goto h
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aa == 47 {
		goto l
	}
	goto k
m:
	ae = Fn12398(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto n
g:
	z = 1
	goto o
p:
	al = Fn12398(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = 1
	b = an
	goto h
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG + 1
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if k < 5 {
		d = b
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if ap&64 != 0 {
		d = b
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 249 < aq-r {
		d = b
		goto c
	}
	ar = Fn12398(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = at
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if au != 62 {
		goto w
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s + D
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aw + D
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if ax != 0 {
		goto i
	}
	ay = Fn12398(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
i:
	if p != 1 {
		goto x
	}
y:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+60))
	if G == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if aB != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.T0[G].(func(*base.Module, int32, int32))(m, aC, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 0 < n {
		goto z
	}
A:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if o <= 0 {
		goto f
	}
	L = 1
	N = o - L
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = N
	v = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	O = 2
	*(*int32)(unsafe.Add(a, uint32(v+N<<(uint(O)%32)))) = -1
	if o == L {
		goto B
	}
	P = v + o<<(uint(O)%32) - 8
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = P
	goto f
r:
	if l != 13 {
		goto v
	}
	goto b
w:
	Fn12396(m, l0, 73, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto i
x:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if p != 0 {
		goto D
	}
	t = 8838844
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	Fn12393(m, l0, 1, 76, 3, E, t, u, u, 9313258, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto y
D:
	t = p
	goto E
z:
	H = 1
	I = n - H
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if n != H {
		goto F
	}
	K = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = K
	*(*int32)(unsafe.Add(a, uint32(J+I<<2))) = 0
	goto A
F:
	aF = *(*int32)(unsafe.Add(a, uint32(J+n<<2-8)))
	K = aF
	goto G
B:
	P = v
	goto C
t:
	w = 2147483647
	goto u
}
func Fn13235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, X, Y, c, Z, t, aa, ab, u, v, p, w, k, ac, e int32
	var ad, x, ae, y, af, ag, z, ah, ai, aj, ak, al, f, A, am, B int32
	var an, ao, ap, aq, C, ar, as, D, at, E, au, F, l, G, H, q int32
	var I, n, av, g, aw, J, ax, K, ay, az, L, aA, aB, aC, aD, aE int32
	var h, N, d, O, P, Q, r, R, o, aF, i, aG, S, aH, T, aI int32
	var aJ, U, aK, aL, aM, aN, aO, j, V, aP, W, aQ, aR, aS, aT, aU int32
	var aV int32
	s = 0
	if l1 == s {
		goto f
	}
	if l0 != 0 {
		goto i
	}
j:
	Fn13232(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
f:
	return
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch Y - 1 {
	case 0, 8:
		goto l
	case 1, 2:
		goto b
	case 3:
		goto m
	default:
	}
n:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d != 0 {
		goto o
	}
p:
	aU = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[aU].(func(*base.Module, int32))(m, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto f
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if b != 0 {
		goto k
	}
	goto j
a:
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < G {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	return
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if at <= D {
		goto n
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F == E {
		goto f
	}
	l = F
	goto g
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if C != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto b
l:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 40 < Z {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if !(aa <= t) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
		ab = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ab
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = t + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		l = c
		goto g
	}
u:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != 0 {
		goto v
	}
w:
	ap = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[ap].(func(*base.Module, int32))(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	goto b
v:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < v {
		goto x
	}
	B = u
y:
	an = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[an].(func(*base.Module, int32))(m, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto w
x:
	p = 0
	w = s
	k = v
z:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(ac+p)))
	if e == 0 {
		f = k
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ad != 18 {
		f = k
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x == 0 {
		f = k
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ae == 18 {
		f = k
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y != 0 {
		goto A
	}
B:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z != 0 {
		goto C
	}
D:
	aj = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[aj].(func(*base.Module, int32))(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	f = al
c:
	A = w + 1
	if A < f {
		p = p + 4
		w = A
		k = f
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = am
	goto y
A:
	af = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[af].(func(*base.Module, int32))(m, y)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto B
C:
	ah = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[ah].(func(*base.Module, int32))(m, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto D
s:
	ar = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[ar].(func(*base.Module, int32))(m, C)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto t
q:
	H = 0
	q = H
	I = H
	n = G
E:
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	g = *(*int32)(unsafe.Add(a, uint32(av+q)))
	if g == 0 {
		h = n
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aw != 18 {
		h = n
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J == 0 {
		h = n
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ax == 18 {
		h = n
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if K != 0 {
		goto F
	}
G:
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L != 0 {
		goto H
	}
I:
	aC = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[aC].(func(*base.Module, int32))(m, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	h = aE
d:
	N = I + 1
	if N < h {
		q = q + 4
		I = N
		n = h
		goto E
	}
	goto r
F:
	ay = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[ay].(func(*base.Module, int32))(m, K)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto G
H:
	aA = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[aA].(func(*base.Module, int32))(m, L)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto I
o:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O != 0 {
		goto J
	}
K:
	aS = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[aS].(func(*base.Module, int32))(m, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto p
J:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < P {
		goto L
	}
	W = O
M:
	aQ = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[aQ].(func(*base.Module, int32))(m, W)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto K
L:
	Q = 0
	r = Q
	R = Q
	o = P
N:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aF+r)))
	if i == 0 {
		j = o
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aG != 18 {
		j = o
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S == 0 {
		j = o
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aH == 18 {
		j = o
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if T != 0 {
		goto O
	}
P:
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if U != 0 {
		goto Q
	}
h:
	aM = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[aM].(func(*base.Module, int32))(m, i)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	j = aO
e:
	V = R + 1
	if V < j {
		r = r + 4
		R = V
		o = j
		goto N
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = aP
	goto M
O:
	aI = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[aI].(func(*base.Module, int32))(m, T)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto P
Q:
	aK = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[aK].(func(*base.Module, int32))(m, U)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn15120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b = 23377504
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
		b = 23377376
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
func Fn15507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, r, b, s, t, u, v, w, x, l, y, n, z, A, j, h int32
	var f, g, c, i, d, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var e, ad, ae, o, af, p, q, ag, ah, ai, aj, ak int32
	k = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn15906(m, 72, 8981750, 287)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if b != 0 {
		goto g
	}
h:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn15027(m, 8981750, 312, 8696446)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	l = 0
	Fn15028(m, 6, 524294, l, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	n = Fn15834(m, l1)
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
	t = Fn16045(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto i
	}
	Fn15908(m, b, 8981750, 295)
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
	Fn15026(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	Fn15027(m, 8981750, 423, 8696446)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	o = 0
	Fn15028(m, 6, 193, o, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto k
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, ag, 8981750, 443)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn16042(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	Fn15908(m, b, 8981750, 446)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn15702(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn15661(m)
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
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8981214, 123, 8790317)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 6, 524294, s, s)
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
	Fn15665(m, p)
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
	Fn15026(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn15027(m, 8981214, 195, 8790317)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 6, 151, E, E)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15665(m, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f = l
	goto b
c:
	Fn15026(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn15027(m, 8981214, 191, 8790317)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 6, 150, D, D)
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
	n = 9357320
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto x
	}
	aj = Fn15030(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+80))
	A = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, y, 10076, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if A != 0 {
		goto h
	}
	an = Fn15032(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15027(m, 8983876, 468, 8688192)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	Fn15028(m, 6, 233, 8561365, c+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
h:
	at = Fn15033(m)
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
	Fn15534(m, b, h)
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
	U = Fn15659(m, v, S, e+4, T)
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
	Fn15026(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15027(m, 8983876, 460, 8688192)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	Fn15028(m, 6, 236, 8561365, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = 0
	goto y
D:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = h
	Fn15514(m, g)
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
	av = Fn15657(m, g, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto D
	}
i:
	Fn15026(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15027(m, 8988284, 65, 8405967)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 6, 786691, B, B)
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
	G = Fn15479(m, aK)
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
	Fn15665(m, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	f = q
	goto b
}
func Fn16143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	J = Fn16144(m, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	ak = Fn16134(m, J)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ak != 0 {
		goto r
	}
s:
	am = Fn16134(m, J)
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
	aX = Fn28022(m, n)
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
	bc = Fn14337(m, h+16, 26, 8429452, h)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	A = Fn28022(m, h+16)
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
	bf = Fn28022(m, aJ)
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
	Fn14406(m, b)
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
	aW = Fn28022(m, ar)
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
	Fn14406(m, f)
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
	Fn14406(m, 0)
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
	a0 = Fn14496(m, b, aw)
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
	bj = Fn14486(m, t, t, 7)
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
	bh = Fn14415(m, G, e)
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
	ax = Fn14407(m)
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
	a3 = Fn14497(m, b, 80)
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
	j = Fn14376(m, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if j == 0 {
		f = b
		goto b
	}
	x = Fn28022(m, j)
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
	ba = Fn28022(m, aF)
	a = m.M
	if k < x {
		goto W
	}
	ac = q + x
	ad = k - x
q:
	Fn15908(m, j, 8978134, 522)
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
func Fn16197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bk, cC, v, bl, cD, bm, bn, S, h, T, w, bo, U, bp, bq, A int32
	var B, br, bs, cE, f, i, cF, cG, j, V, cH, W, X, bt, cI, bu int32
	var bv, bw, Y, Z, cJ, aa, bx, ab, ac, by, cK, ad, ae, cL, cM, k int32
	var cN, cO, l, af, cP, ag, ah, bz, cQ, bA, bB, bC, ai, aj, cR, ak int32
	var bD, al, am, bE, cS, an, ao, bF, bG, ap, n, aq, x, bH, ar, bI int32
	var bJ, C, D, bK, bL, cT, c, cU, cV, o, as, cW, at, au, bM, cX int32
	var bN, bO, bP, av, aw, cY, ax, bQ, ay, az, bR, cZ, aA, c0, c1, bS int32
	var c2, c3, c4, p, aB, c5, aC, aD, bT, c6, bU, bV, bW, aE, aF, c7 int32
	var aG, bX, aH, aI, bY, c8, aJ, E, c9, da, db, bZ, dc, b0, b1, aK int32
	var q, aL, y, b2, aM, b3, b4, F, G, b5, b6, dd, r, de, df, s int32
	var aN, dg, aO, aP, b7, dh, b8, b9, ca, aQ, aR, di, aS, cb, aT, aU int32
	var cc, dj, aV, g, dk, dl, e, aW, dm, dn, aX, aY, cd, do, ce, cf int32
	var cg, aZ, a0, dp, a1, ch, H, d, dq, dr, t, ds, dt, du, u, a2 int32
	var dv, a3, a4, ci, dw, cj, ck, cl, a5, a6, dx, a7, cm, a8, a9, cn int32
	var dy, ba, I, dz, dA, co, dB, dC, bb, dD, dE, dF, bc, dG, dH, dI int32
	var dJ, bd, dK, cp, cq, dL, z, be, bf, cr, cs, J, bg, dM, ct, dN int32
	var bh, dO, dP, cu, dQ, cv, cw, dR, cx, dS, bi, cy, cz, dT, dU, bj int32
	var dV, dW, dX, cA, dY, b int32
	var cB, K, L, N, O, P, Q, R int64
	_, _, _, _, _, _, _ = cF, cN, cU, c3, de, dk, dt
	bk = 0
	cC = m.G0
	v = cC - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bk
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = cB
	*(*int64)(unsafe.Add(a, uint32(l1))) = cB
	bl = 1
	if l0 == bk {
		b = bl
		goto b
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch cD {
	case 0, 10:
		b = bl
		goto b
	default:
	}
	bm = 9159231
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bn == 0 {
		goto t
	}
	S = l0 + 1
	h = bm
	T = 9
	w = bn
u:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if w != bo {
		A = h
		B = w
		goto c
	}
	if bo == 0 {
		A = h
		B = w
		goto c
	}
	if T == 0 {
		A = h
		B = w
		goto c
	}
	U = 1
	bp = h + U
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bq != 0 {
		S = S + U
		h = bp
		T = T - U
		w = bq
		goto u
	}
	A = bp
	B = 0
c:
	br = A
	bs = B
v:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if bs-cE == 0 {
		goto w
	}
	Fn15026(m)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn15027(m, 8988655, 529, 9068595)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bj = 0
	Fn15028(m, 9, 107, bj, bj)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	b = bj
b:
	m.G0 = v + 16
	return b
x:
	Fn15026(m)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	Fn15027(m, 8988655, 554, 9068595)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	cA = 0
	Fn15028(m, 9, 105, cA, cA)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	b = f
	goto b
t:
	br = bm
	bs = 0
	goto v
w:
	f = 0
	i = l0 + 10
	cF = 9357257
	cG = m.G0
	j = cG - 32
	K = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(j))) = K
	V = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if V == f {
		goto y
	}
	cH = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if cH != 0 {
		goto z
	}
	ac = 0
A:
	by = ac + 1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(i+ac))))
	if cK == V {
		ac = by
		goto A
	}
	ad = by - 1
h:
	ae = ad + i
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cL != 52 {
		b = f
		goto b
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if cM != 44 {
		b = f
		goto b
	}
	k = ae + 2
	cN = 9357257
	cO = m.G0
	l = cO - 32
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l))) = L
	af = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if af == 0 {
		goto B
	}
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if cP != 0 {
		goto C
	}
	am = 0
D:
	bE = am + 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(k+am))))
	if cS == af {
		am = bE
		goto D
	}
	an = bE - 1
i:
	ao = an + k
	bF = 9123450
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bG == 0 {
		goto E
	}
	ap = ao + 1
	n = bF
	aq = 8
	x = bG
F:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if x != bH {
		C = n
		D = x
		goto d
	}
	if bH == 0 {
		C = n
		D = x
		goto d
	}
	if aq == 0 {
		C = n
		D = x
		goto d
	}
	ar = 1
	bI = n + ar
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bJ != 0 {
		ap = ap + ar
		n = bI
		aq = aq - ar
		x = bJ
		goto F
	}
	C = bI
	D = 0
d:
	bK = C
	bL = D
G:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if bL-cT == 0 {
		goto H
	}
I:
	Fn15026(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn15027(m, 8988655, 540, 9068595)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bS = 0
	Fn15028(m, 9, 106, bS, bS)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	b = f
	goto b
y:
	ad = 0
	goto h
z:
	W = 9357258
	X = V
J:
	bt = j + int32(uint32(X)>>3)&28
	cI = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = int32(int64(cI) | int64(bu<<(uint(X)%32)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bv != 0 {
		W = W + bu
		X = bv
		goto J
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bw == 0 {
		ab = i
		goto j
	}
	Y = i
	Z = bw
K:
	cJ = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(Z)>>3)&28)))
	if int32(uint32(cJ)>>(uint(Z)%32))&1 == 0 {
		ab = Y
		goto j
	}
	aa = Y + 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bx != 0 {
		Y = aa
		Z = bx
		goto K
	}
	ab = aa
j:
	ad = ab - i
	goto h
L:
	c3 = 9300135
	c4 = m.G0
	p = c4 - 32
	O = 0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(p))) = O
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if aB == 0 {
		goto M
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if c5 != 0 {
		goto N
	}
	aI = 0
O:
	bY = aI + 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aI))))
	if c8 == aB {
		aI = bY
		goto O
	}
	aJ = bY - 1
k:
	E = aJ + c
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if c9 != 10 {
		goto P
	}
	b0 = 9158780
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	if b1 == 0 {
		goto Q
	}
	aK = E + 2
	q = b0
	aL = 8
	y = b1
R:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if y != b2 {
		F = q
		G = y
		goto e
	}
	if b2 == 0 {
		F = q
		G = y
		goto e
	}
	if aL == 0 {
		F = q
		G = y
		goto e
	}
	aM = 1
	b3 = q + aM
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if b4 != 0 {
		aK = aK + aM
		q = b3
		aL = aL - aM
		y = b4
		goto R
	}
	F = b3
	G = 0
e:
	b5 = F
	b6 = G
S:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if b6-dd != 0 {
		goto x
	}
	r = E + 10
	de = 9357257
	df = m.G0
	s = df - 32
	P = 0
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(s))) = P
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if aN == 0 {
		goto T
	}
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if dg != 0 {
		goto U
	}
	aU = 0
V:
	cc = aU + 1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(r+aU))))
	if dj == aN {
		aU = cc
		goto V
	}
	aV = cc - 1
l:
	g = aV + r
	dk = 9227517
	dl = m.G0
	e = dl - 32
	m.G0 = e
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if aW != 0 {
		goto W
	}
X:
	dn = Fn28014(m, g, base.I32_extend8_s(aW))
	a = m.M
	H = dn
f:
	m.G0 = e + 32
	d = H - g + g
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dr)
	t = Fn15569(m, g)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dq)
	dt = 9357257
	du = m.G0
	u = du - 32
	R = 0
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(u))) = R
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if a2 == 0 {
		goto Y
	}
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if dv != 0 {
		goto Z
	}
	a9 = 0
aa:
	cn = a9 + 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(d+a9))))
	if dy == a2 {
		a9 = cn
		goto aa
	}
	ba = cn - 1
m:
	I = ba + d
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	if t == 0 {
		goto ab
	}
	if t == 0 {
		goto ac
	}
	dC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bb = dC
ad:
	if 0 < bb {
		goto ae
	}
	if bb != 0 {
		goto g
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if dH != 44 {
		goto g
	}
	Fn15026(m)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Fn15027(m, 8988655, 580, 9068595)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bd = 0
	Fn15028(m, 9, 130, bd, bd)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	b = bd
	goto b
B:
	an = 0
	goto i
C:
	ag = 9357258
	ah = af
af:
	bz = l + int32(uint32(ah)>>3)&28
	cQ = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = int32(int64(cQ) | int64(bA<<(uint(ah)%32)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bB != 0 {
		ag = ag + bA
		ah = bB
		goto af
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bC == 0 {
		al = k
		goto n
	}
	ai = k
	aj = bC
ag:
	cR = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(aj)>>3)&28)))
	if int32(uint32(cR)>>(uint(aj)%32))&1 == 0 {
		al = ai
		goto n
	}
	ak = ai + 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bD != 0 {
		ai = ak
		aj = bD
		goto ag
	}
	al = ak
n:
	an = al - k
	goto i
E:
	bK = bF
	bL = 0
	goto G
H:
	c = ao + 9
	cU = 9352410
	cV = m.G0
	o = cV - 32
	N = 0
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(o))) = N
	as = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if as == 0 {
		goto ah
	}
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if cW != 0 {
		goto ai
	}
	az = 0
aj:
	bR = az + 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+az))))
	if cZ == as {
		az = bR
		goto aj
	}
	aA = bR - 1
o:
	if aA != 0 {
		goto L
	}
	goto I
ah:
	aA = 0
	goto o
ai:
	at = 9352411
	au = as
ak:
	bM = o + int32(uint32(au)>>3)&28
	cX = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = int32(int64(cX) | int64(bN<<(uint(au)%32)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bO != 0 {
		at = at + bN
		au = bO
		goto ak
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bP == 0 {
		ay = c
		goto p
	}
	av = c
	aw = bP
al:
	cY = *(*int32)(unsafe.Add(a, uint32(o+int32(uint32(aw)>>3)&28)))
	if int32(uint32(cY)>>(uint(aw)%32))&1 == 0 {
		ay = av
		goto p
	}
	ax = av + 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bQ != 0 {
		av = ax
		aw = bQ
		goto al
	}
	ay = ax
p:
	aA = ay - c
	goto o
a:
	return 0
M:
	aJ = 0
	goto k
N:
	aC = 9300136
	aD = aB
am:
	bT = p + int32(uint32(aD)>>3)&28
	c6 = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = int32(int64(c6) | int64(bU<<(uint(aD)%32)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bV != 0 {
		aC = aC + bU
		aD = bV
		goto am
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bW == 0 {
		aH = c
		goto q
	}
	aE = c
	aF = bW
an:
	c7 = *(*int32)(unsafe.Add(a, uint32(p+int32(uint32(aF)>>3)&28)))
	if int32(uint32(c7)>>(uint(aF)%32))&1 == 0 {
		aH = aE
		goto q
	}
	aG = aE + 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bX != 0 {
		aE = aG
		aF = bX
		goto an
	}
	aH = aG
q:
	aJ = aH - c
	goto k
P:
	Fn15026(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn15027(m, 8988655, 545, 9068595)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bZ = 0
	Fn15028(m, 9, 112, bZ, bZ)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	b = f
	goto b
Q:
	b5 = b0
	b6 = 0
	goto S
T:
	aV = 0
	goto l
U:
	aO = 9357258
	aP = aN
ao:
	b7 = s + int32(uint32(aP)>>3)&28
	dh = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = int32(int64(dh) | int64(b8<<(uint(aP)%32)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if b9 != 0 {
		aO = aO + b8
		aP = b9
		goto ao
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ca == 0 {
		aT = r
		goto r
	}
	aQ = r
	aR = ca
ap:
	di = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aR)>>3)&28)))
	if int32(uint32(di)>>(uint(aR)%32))&1 == 0 {
		aT = aQ
		goto r
	}
	aS = aQ + 1
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if cb != 0 {
		aQ = aS
		aR = cb
		goto ap
	}
	aT = aS
r:
	aV = aT - r
	goto l
aq:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	aX = 9227518
	aY = aW
ar:
	cd = e + int32(uint32(aY)>>3)&28
	do = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = int32(int64(do) | int64(ce<<(uint(aY)%32)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if cf != 0 {
		aX = aX + ce
		aY = cf
		goto ar
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cg == 0 {
		H = g
		goto f
	}
	aZ = g
	a0 = cg
as:
	dp = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a0)>>3)&28)))
	if int32(uint32(dp)>>(uint(a0)%32))&1 != 0 {
		H = aZ
		goto f
	}
	a1 = aZ + 1
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if ch != 0 {
		aZ = a1
		a0 = ch
		goto as
	}
	H = a1
	goto f
W:
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if dm != 0 {
		goto aq
	}
	goto X
Y:
	ba = 0
	goto m
Z:
	a3 = 9357258
	a4 = a2
at:
	ci = u + int32(uint32(a4)>>3)&28
	dw = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = int32(int64(dw) | int64(cj<<(uint(a4)%32)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if ck != 0 {
		a3 = a3 + cj
		a4 = ck
		goto at
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cl == 0 {
		a8 = d
		goto s
	}
	a5 = d
	a6 = cl
au:
	dx = *(*int32)(unsafe.Add(a, uint32(u+int32(uint32(a6)>>3)&28)))
	if int32(uint32(dx)>>(uint(a6)%32))&1 == 0 {
		a8 = a5
		goto s
	}
	a7 = a5 + 1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cm != 0 {
		a5 = a7
		a6 = cm
		goto au
	}
	a8 = a7
s:
	ba = a8 - d
	goto m
ab:
	Fn15026(m)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	Fn15027(m, 8988655, 572, 9068595)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	co = 0
	Fn15028(m, 9, 114, co, co)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	b = f
	goto b
g:
	cp = v + 12
	cq = l1 + 4
	if t == 0 {
		goto av
	}
	dL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	z = dL
aw:
	be = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 0 < z {
		goto ax
	}
	cy = be
ay:
	*(*int32)(unsafe.Add(a, uint32(cp))) = cy
	cz = 1
az:
	b = cz
	goto b
ac:
	bb = 0
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I + 1
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if dD == 44 {
		goto g
	}
	Fn15026(m)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	Fn15027(m, 8988655, 577, 9068595)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bc = 0
	Fn15028(m, 9, 129, bc, bc)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	b = bc
	goto b
av:
	z = 0
	goto aw
ax:
	if z != 0 {
		goto aA
	}
aB:
	bf = 1
	cr = z << (uint(bf) % 32)
	if cr <= bf {
		goto aC
	}
	cs = cr
aD:
	J = 0
	bg = 0
aE:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(J+be))))
	ct = (dM - 48) & 255
	if uint32(ct) <= 54 {
		goto aF
	}
	bh = -1
aG:
	if bh < 0 {
		goto aH
	}
	cv = 1
	cw = cq + int32(uint32(J)>>(uint(cv)%32))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	cx = 4
	dS = int32(int64(dR) | int64(bh<<(uint((bg^-1)&cx)%32)))
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(dS)
	bi = J + cv
	if cs != bi {
		J = bi
		bg = bg + cx
		goto aE
	}
	cy = bi + be
	goto ay
aA:
	base.MemoryFill(m, cq, int32(0), z)
	goto aB
aC:
	cs = bf
	goto aD
aF:
	dN = *(*int32)(unsafe.Add(a, uint32(ct<<2)+uint32(_consts[53])))
	bh = dN
	goto aG
aH:
	Fn15026(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	Fn15027(m, 8988655, 602, 8426918)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	cu = 0
	Fn15028(m, 9, 103, cu, cu)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	cz = 0
	goto az
}
func Fn16686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	Q = Fn14335(m, l2, 8433016, b+48)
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
	ai = Fn14335(m, l2, 9230516, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l3
	O = Fn14335(m, l2, 9167783, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = l
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	L = Fn14335(m, l2, 9178648, b - -64)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		i = l
		goto h
	}
a:
	return 0
w:
	ak = Fn14312(m, l2, 9247234)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
v:
	ag = Fn14312(m, l2, 9245385)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
u:
	ae = Fn14312(m, l2, 9246495)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
t:
	ac = Fn14312(m, l2, 9237307)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
r:
	aa = Fn14312(m, l2, 9246503)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
q:
	Y = Fn14312(m, l2, 9230782)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
p:
	W = Fn14312(m, l2, 9230803)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
o:
	U = Fn14312(m, l2, 9230816)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
y:
	aq = Fn14312(m, l2, 9339156)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3 + 2
	ax = Fn14335(m, l2, 8558373, b+16)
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
	ao = Fn14312(m, l2, 9306091)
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
	aJ = Fn16687(m, l2, i, r, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		k = r
		goto c
	}
	aL = Fn14312(m, l2, 9227324)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aP = Fn16687(m, l2, i, 255, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		k = r
		goto c
	}
	aR = Fn14312(m, l2, 9356698)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto i
E:
	w = 0
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = Fn16687(m, l2, i, w, aA)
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
	aF = Fn14335(m, l2, 9326416, b)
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
func Fn16770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn16863(m, l2)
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
	Fn15026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15027(m, 8983644, 291, 8730719)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 34, 154, v, v)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn14113(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn14151(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn14151(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn16774(m, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	B = A
k:
	Fn16527(m, d, 9610)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.G0 = b + 112
	return B
l:
	as = Fn16144(m, o)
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
	Fn15026(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn15027(m, 8983644, 297, 8730719)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 34, 159, x, x)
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
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8983644, 259, 8730719)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 34, 153, q, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = 9158795
	Fn15024(m, 6, b)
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
	ai = Fn16771(m, c, b+108, b+104, b+100)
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
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 9158795
	Fn15024(m, 6, b - -64)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
t:
	e = Fn16604(m, l1, n+1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if e != 0 {
		goto u
	}
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8983644, 269, 8730719)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 34, 135, s, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 9159091
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 9159311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9158795
	Fn15024(m, 6, b+32)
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
	Y = Fn16771(m, k, b+108, b+104, b+100)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		f = f + 1
		goto v
	}
	Fn16605(m, l1, e)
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
	Fn16605(m, l1, e)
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
	l = Fn14198(m, 23560920)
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
	Fn15026(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15027(m, 8983644, 303, 8730719)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 34, 524301, y, y)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var N, c, n, z, O, P, Q, i, R, A, S, T, B, U, V, W int32
	var s, X, t, u, Y, e, Z, aa, ab, ac, ad, ae, af, ag, ah, C int32
	var ai, aj, v, ak, b, al, am, j, an, ao, w, D, ap, aq, ar, as int32
	var at, f, au, av, aw, E, ax, ay, az, aA, F, aB, aC, G, H, I int32
	var aD, aE, J, aF, aG, x, aH, aI, aJ, K, o, aK, aL, L, g, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, h, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var y, a2, k, l, a3, a4, p, q, r, a5, a6, d int32
	_, _, _, _, _ = an, aH, aQ, aY, a3
	N = m.G0
	c = N - 80
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == 0 {
		goto i
	}
	i = z
j:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R == 0 {
		goto k
	}
l:
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if T != 0 {
		goto e
	}
	B = Fn14153(m, 3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	if B != 0 {
		goto e
	}
m:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8974342, 142, 8420196)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 13, 524299, s, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = s
b:
	m.G0 = c + 80
	return d
i:
	O = Fn17083(m, l0, l0, l8, l9)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Q
	goto j
a:
	return 0
n:
	d = 0
	goto b
e:
	t = 0
	u = Fn14177(m, l0, l1, l2, 23567112, l4, l5, l6, l7, t, t, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if u <= 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == C {
		goto p
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15665(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	an = Fn15030(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = 0
	D = b + 8
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = Fn16144(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if at&1 != 0 {
		goto q
	}
	G = 0
r:
	x = G
f:
	switch x + 1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		k = w
		l = j
	}
c:
	a3 = Fn15031(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	p = k
	q = l
	r = 1
d:
	Fn14989(m, q)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn15908(m, p, 8974342, 235)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d = r
	goto b
k:
	A = Fn14198(m, 23330696)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A == 0 {
		goto m
	}
	goto l
o:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		d = u
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn14239(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn14151(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn15665(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn15908(m, af, 8974342, 91)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15908(m, e, 8974342, 92)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	d = u
	goto b
p:
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8974342, 158, 8420196)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 13, 786691, v, v)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = v
	goto b
t:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aJ&1 != 0 {
		k = w
		l = j
		goto c
	}
	K = C - n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	if l5 != 0 {
		goto u
	}
	L = n
	g = 0
v:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = L
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = Fn16143(m, c+16, 50, aN, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO <= 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = Fn15002(m, D, 9062501, 8639068, c+16, 134, aS, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if h == 0 {
		k = g
		l = h
		goto c
	}
	aV = Fn14964(m, h, c+76, c+12)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		k = g
		l = h
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aX == 0 {
		k = g
		l = h
		goto c
	}
	aY = Fn15033(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn15027(m, 8974342, 225, 8420196)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 13, 110, y, y)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	p = g
	q = h
	r = y
	goto d
s:
	aH = Fn15033(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	p = w
	q = j
	r = -1
	goto d
g:
	Fn15665(m, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	x = 0
	goto f
h:
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8974342, I, 8865904)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 11, H, J, J)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto g
q:
	f = Fn15661(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if f == 0 {
		goto x
	}
	ay = Fn15662(m, f, ar)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if F == 0 {
		goto z
	}
	aB = m.T0[F].(func(*base.Module, int32, int32) int32)(m, f, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	G = 1
	goto r
x:
	Fn15026(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15027(m, 8974342, 415, 8865904)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 11, 524294, E, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	x = -1
	goto f
y:
	H = 111
	I = 420
	goto h
z:
	H = 124
	I = 433
	goto h
A:
	d = 0
	goto b
u:
	o = Fn15922(m, n, K, 8974342, 194)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if o == 0 {
		goto A
	}
	aL = 48
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aL)
	L = o
	g = o
	goto v
w:
	aQ = Fn15033(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	p = g
	q = j
	r = 0
	goto d
}
func Fn17744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k = Fn15810(m, ak+j*c, 1024, 8974479, 333)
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
	bl = Fn17730(m, l1, bk, l0+am, b+am)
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
	Fn17738(m, b+16, b+8, b)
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
	Fn15911(m, k, ak<<10)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn15908(m, k, 8974479, 365)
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
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(l<<(uint(ap)%32)+23643344+D<<2))))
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
	bu = *(*int32)(unsafe.Add(a, uint32(O&510<<(uint(aI)%32)+23643344+(Q^-1)<<2)))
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
func Fn19385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = Fn28022(m, l1)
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
	c = Fn15101(m, S, l1, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	o = Fn15178(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if o <= 0 {
		goto n
	}
	i = Fn19297(m, c)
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
	Fn15083(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	Fn15079(m, ar)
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
	at = Fn15942(m, b+68, C, 256)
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
	e = 23761721
b:
	av = Fn18739(m, p)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		j = h
		goto e
	}
	ax = Fn18734(m, p, -1, e, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		j = h
		goto e
	}
	az = Fn18740(m, p)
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
	aB = Fn15947(m, b+68)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto A
	}
g:
	Fn15955(m, b+68)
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
	aL = Fn28022(m, L)
	a = m.M
	g = n
c:
	m.G0 = b + 96
	return g
j:
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8984915, 208, 8886245)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn15028(m, 57, 122, 8736913, b)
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
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8984915, 216, 8886245)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn15028(m, 57, 122, 8933269, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	goto c
f:
	Fn15079(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = 0
	goto c
n:
	Fn15026(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15027(m, 8984915, 222, 8886245)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn15028(m, 57, 122, 8958253, b+32)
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
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8984915, 236, 8886245)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 57, 183, z, z)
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
	aj = Fn15168(m, c, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8984915, 258, 8886245)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	Fn15028(m, 57, 174, 8569731, b+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto f
h:
	Fn15079(m, c)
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
	Fn15955(m, b+68)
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
	e = 23761803
	goto b
y:
	d = 11
	e = 23761792
	goto b
x:
	d = 11
	e = 23761781
	goto b
w:
	d = 11
	e = 23761770
	goto b
u:
	d = 10
	e = 23761760
	goto b
t:
	d = 10
	e = 23761750
	goto b
s:
	d = 10
	e = 23761740
	goto b
v:
	d = 10
	e = 23761730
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
func Fn19516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aA = Fn14403(m, az)
	a = m.M
	y = base.I32_div_s(aA+7, int32(8))
	if uint32(l3) < uint32(y) {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	z = Fn16441(m, l5, l4, l1, aE, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if 0 <= z {
		g = z
		goto c
	}
	Fn15026(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1036, 8597060)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 57, 524292, l, l)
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
	C = Fn14403(m, B)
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
	Fn15026(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1014, 8597060)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15028(m, 57, 168, 8897638, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = e
	goto b
j:
	k = Fn15178(m, n)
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
	aq = Fn19501(m, ao, w, w, l1, f+-4, l4, l5, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 < aq {
		goto i
	}
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1007, 8597060)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 57, 524292, x, x)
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
	q = Fn16441(m, l5, l4, p, K, 5)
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
	W = Fn15178(m, V)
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
	H = Fn14403(m, G)
	a = m.M
	I = base.I32_div_s(H+7, int32(8))
	i = Fn15905(m, I, 8984821, 625)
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
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8984821, 963, 8597060)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 57, 524292, r, r)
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
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8984821, 968, 8597060)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 173, j, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = j
	goto b
w:
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8984821, 972, 8597060)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = Fn15178(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn15028(m, 57, 166, 8955081, f+-32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = 0
	goto b
x:
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8984821, 981, 8597060)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	Fn15028(m, 57, 106, 8959156, f+-48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = 0
	goto b
l:
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8984821, 995, 8597060)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 57, 166, v, v)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = 0
	goto b
m:
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8984821, 999, 8597060)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	Fn15028(m, 57, 106, 8959156, f+-16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = 0
	goto b
h:
	Fn15026(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1022, 8597060)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn15028(m, 57, 106, 8959156, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = e
	goto b
}
func Fn19857(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cA, cB, cC, bq, b9, H, hP, cD, hQ, cE, hR, cF, hS, cG, hT, cH int32
	var hU, cI, hV, cJ, cK, G, K, bg, bh, aA, cL, hW, hX, hY, cM, cN int32
	var hZ, b, cO, w, cP, ca, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int32
	var ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG int32
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, B, l int32
	var L, br, g, n, bs, N, bt, O, bu, P, iV, iW, iX, iY, iZ, i0 int32
	var i1, i2, bv, bw, bx, by, cQ, bi, cR, cb, cS, i3, cT, i4, cU, i5 int32
	var i6, cc, cV, i7, i8, i9, ja, cW, cX, jb, bz, jc, cd, cY, jd, je int32
	var ce, jf, c, cZ, x, c0, cf, jg, jh, ji, jj, jk, jl, jm, jn, jo int32
	var jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE int32
	var jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, C int32
	var o, Q, bA, h, p, bB, R, bC, S, bD, T, ka, kb, kc, kd, ke int32
	var kf, kg, kh, bE, bF, bG, bH, c1, bj, c2, cg, c3, ki, c4, kj, c5 int32
	var kk, kl, ch, c6, km, kn, ko, kp, c7, c8, ci, c9, da, db, dc, kq int32
	var kr, dd, ks, d, de, y, df, cj, kt, ku, kv, kw, kx, ky, kz, kA int32
	var kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ int32
	var kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6 int32
	var k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm int32
	var D, q, U, bI, i, r, bJ, V, bK, W, bL, X, ln, lo, lp, lq int32
	var lr, ls, lt, lu, bM, bN, bO, bP, dg, bk, dh, ck, di, lv, dj, lw int32
	var dk, lx, ly, cl, dl, lz, lA, lB, lC, dm, dn, do, cm, dp, dq, dr int32
	var ds, dt, du, cn, bQ, bR, co, dv, cp, dw, bS, I, bl, J, bm, aB int32
	var bn, dx, lD, e, dy, z, dz, cq, lE, lF, lG, lH, lI, lJ, lK, lL int32
	var lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4 int32
	var l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk int32
	var ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA int32
	var E, s, Y, bT, j, t, bU, Z, bV, aa, bW, ab, mB, mC, mD, mE int32
	var mF, mG, mH, mI, bX, bY, bZ, b0, dA, bo, dB, cr, dC, mJ, dD, mK int32
	var dE, mL, mM, cs, dF, mN, mO, mP, mQ, dG, dH, dI, dJ, ct, cu, mR int32
	var f, dK, A, dL, cv, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int32
	var m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni int32
	var nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny int32
	var nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, F, u, ac int32
	var b1, k, v, b2, ad, b3, ae, b4, af, nM, nN, nO, nP, nQ, nR, nS int32
	var nT, b5, b6, b7, b8, dM, bp, dN, cw, dO, nU, dP, nV, dQ, nW, nX int32
	var cx, dR, nY, nZ, n0, n1, dS, dT, dU, dV, cy, cz int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, n2, d4, d5, d6, d7, d8, d9, ea int64
	var eb, n3, ec, n4, ed, n5, ee, n6, ef, n7, eg, n8, eh, n9, ei, oa int64
	var ej, ek, el, em, en, eo, ep, eq, er, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, ag, ob, ah, oc, ai, od, aj, oe, of, og, oh, oi, es, oj, ok int64
	var ol, om, on, oo, op, oq, et, or, os, ot, ou, ov, ow, ox, oy, oz int64
	var oA, oB, oC, oD, oE, oF, oG, eu, ev, oH, oI, oJ, oK, oL, oM, oN int64
	var oO, oP, oQ, oR, oS, oT, oU, oV, oW, ew, ex, oX, oY, oZ, o0, o1 int64
	var o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, ey, ez, pd, pe, pf int64
	var pg, ph, pi, pj, pk, eA, pl, pm, pn, po, pp, pq, pr, ps, eB, pt int64
	var pu, pv, pw, px, py, pz, pA, eC, pB, pC, pD, pE, pF, pG, pH, pI int64
	var eD, pJ, pK, pL, pM, pN, pO, pP, pQ, eE, pR, pS, pT, pU, pV, pW int64
	var pX, pY, eF, pZ, p0, p1, p2, p3, p4, p5, p6, p7, eG, p8, p9, qa int64
	var qb, qc, qd, qe, qf, eH, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp int64
	var qq, qr, qs, qt, qu, qv, eI, eJ, eK, eL, eM, eN, eO, eP, qw, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, qx, eY, qy, eZ, qz, e0, qA, e1, qB int64
	var e2, qC, e3, qD, e4, qE, e5, e6, e7, e8, e9, fa, fb, fc, fd, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, ak, qF, al, qG, am, qH, an, qI, qJ int64
	var qK, qL, qM, fe, qN, qO, qP, qQ, qR, qS, qT, qU, ff, qV, qW, qX int64
	var qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, fg, fh, rb int64
	var rc, rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, fi int64
	var fj, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF int64
	var rG, fk, fl, rH, rI, rJ, rK, rL, rM, rN, rO, fm, rP, rQ, rR, rS int64
	var rT, rU, rV, rW, fn, rX, rY, rZ, r0, r1, r2, r3, r4, fo, r5, r6 int64
	var r7, r8, r9, sa, sb, sc, fp, sd, se, sf, sg, sh, si, sj, sk, fq int64
	var sl, sm, sn, so, sp, sq, sr, ss, fr, st, su, sv, sw, sx, sy, sz int64
	var sA, sB, fs, sC, sD, sE, sF, sG, sH, sI, sJ, ft, sK, sL, sM, sN int64
	var sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, fu, fv, fw, fx int64
	var fy, fz, fA, fB, s0, fC, fD, fE, fF, fG, fH, fI, fJ, s1, fK, s2 int64
	var fL, s3, fM, s4, fN, s5, fO, s6, fP, s7, fQ, s8, fR, fS, fT, fU int64
	var fV, fW, fX, fY, fZ, aS, aT, aU, aV, aW, aX, aY, aZ, ao, s9, ap int64
	var ta, aq, tb, ar, tc, td, te, tf, tg, f0, th, ti, tj, tk, tl, tm int64
	var tn, to, f1, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB int64
	var tC, tD, tE, f2, f3, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP int64
	var tQ, tR, tS, tT, tU, f4, f5, tV, tW, tX, tY, tZ, t0, t1, t2, t3 int64
	var t4, t5, t6, t7, t8, t9, ua, f6, f7, ub, uc, ud, ue, uf, ug, uh int64
	var ui, f8, uj, uk, ul, um, un, uo, up, uq, f9, ur, us, ut, uu, uv int64
	var uw, ux, uy, ga, uz, uA, uB, uC, uD, uE, uF, uG, gb, uH, uI, uJ int64
	var uK, uL, uM, uN, uO, gc, uP, uQ, uR, uS, uT, uU, uV, uW, gd, uX int64
	var uY, uZ, u0, u1, u2, u3, u4, u5, ge, u6, u7, u8, u9, va, vb, vc int64
	var vd, gf, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr int64
	var vs, vt, gg, gh, gi, gj, gk, gl, gm, gn, vu, gp, gq, gr, gs, gt int64
	var gu, gv, gw, vv, gx, vw, gy, vx, gz, vy, gA, vz, gB, vA, gC, vB int64
	var gD, vC, gE, gF, gG, gH, gI, gJ, gK, gL, gM, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, as, vD, at, vE, au, vF, av, vG, vH, vI, vJ, vK, gN int64
	var vL, vM, vN, vO, vP, vQ, vR, vS, gO, vT, vU, vV, vW, vX, vY, vZ int64
	var v0, v1, v2, v3, v4, v5, v6, v7, v8, gP, gQ, v9, wa, wb, wc, wd int64
	var we, wf, wg, wh, wi, wj, wk, wl, wm, wn, wo, gR, gS, wp, wq, wr int64
	var ws, wt, wu, wv, ww, wx, wy, wz, wA, wB, wC, wD, wE, gT, gU, wF int64
	var wG, wH, wI, wJ, wK, wL, wM, gV, wN, wO, wP, wQ, wR, wS, wT, wU int64
	var gW, wV, wW, wX, wY, wZ, w0, w1, w2, gX, w3, w4, w5, w6, w7, w8 int64
	var w9, xa, gY, xb, xc, xd, xe, xf, xg, xh, xi, gZ, xj, xk, xl, xm int64
	var xn, xo, xp, xq, g0, xr, xs, xt, xu, xv, xw, xx, xy, xz, g1, xA int64
	var xB, xC, xD, xE, xF, xG, xH, g2, xI, xJ, xK, xL, xM, xN, xO, xP int64
	var xQ, xR, xS, xT, xU, xV, xW, xX, g3, g4, g5, g6, g7, g8, g9, ha int64
	var xY, hb, hc, hd, he, hf, hg, hh, hi, xZ, hj, x0, hk, x1, hl, x2 int64
	var hm, x3, hn, x4, ho, x5, hp, x6, hq, hr, hs, ht, hu, hv, hw, hx int64
	var hy, a8, a9, ba, bb, bc, bd, be, bf, aw, x7, ax, x8, ay, x9, az int64
	var ya, yb, yc, yd, ye, hz, yf, yg, yh, yi, yj, yk, yl, ym, hA, yn int64
	var yo, yp, yq, yr, ys, yt, yu, yv, yw, yx, yy, yz, yA, yB, yC, hB int64
	var hC, yD, yE, yF, yG, yH, yI, yJ, yK, yL, yM, yN, yO, yP, yQ, yR int64
	var yS, hD, hE, yT, yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3, y4, y5 int64
	var y6, y7, y8, hF, hG, y9, za, zb, zc, zd, ze, zf, zg, hH, zh, zi int64
	var zj, zk, zl, zm, zn, zo, hI, zp, zq, zr, zs, zt, zu, zv, zw, hJ int64
	var zx, zy, zz, zA, zB, zC, zD, zE, hK, zF, zG, zH, zI, zJ, zK, zL int64
	var zM, hL, zN, zO, zP, zQ, zR, zS, zT, zU, hM, zV, zW, zX, zY, zZ int64
	var z0, z1, z2, z3, hN, z4, z5, z6, z7, z8, z9, Aa, Ab, hO, Ac, Ad int64
	var Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao, Ap, Aq, Ar int64
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	cB = cA + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = cB
	cC = 7
	bq = (0 - l2) & cC
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	H = b9 & cC
	if uint32(cA) <= uint32(cB) {
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	cD = hP + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = cD
	if cD != 0 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	cE = hQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = cE
	if cE != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	cF = hR + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = cF
	if cF != 0 {
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cG = hS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = cG
	if cG != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	cH = hT + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = cH
	if cH != 0 {
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	cI = hU + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = cI
	if cI != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hV + 1
a:
	if H|bq != 0 {
		goto g
	}
	dv = l1
	cp = l2
	dw = b9
h:
	if cp == 0 {
		goto b
	}
	bS = l0 - -64
	bl = dv
	bm = cp
	bn = dw
	I = bl
	J = bm
	aB = bn
c:
	if aB != 0 {
		goto d
	}
	dx = int32(uint32(J) >> 9)
	if dx == 0 {
		goto d
	}
	lD = m.G0
	e = lD + -64
	dy = I & 7
	z = I
	dz = dx
i:
	if dy != 0 {
		goto j
	}
	gw = *(*int64)(unsafe.Add(a, uint32(l0)))
	vv = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gw ^ vv
	gx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	vw = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gx ^ vw
	gy = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	vx = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gy ^ vx
	gz = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	vy = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gz ^ vy
	gA = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	vz = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gA ^ vz
	gB = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	vA = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gB ^ vA
	gC = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	vB = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gC ^ vB
	gD = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	vC = *(*int64)(unsafe.Add(a, uint32(z)+56))
	gE = gw
	gF = gx
	gG = gy
	gH = gz
	gI = gA
	gJ = gB
	gK = gC
	gL = gD
	gM = gD ^ vC
k:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gM
	a0 = gE
	a1 = gF
	a2 = gG
	a3 = gH
	a4 = gI
	a5 = gJ
	a6 = gK
	a7 = gL
	cq = 16384
l:
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+57)))
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+61)))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+47)))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+62)))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+55)))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+33)))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+63)))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+34)))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(e)+49)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(e)+58)))
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+51)))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+37)))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+30)))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+23)))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+59)))
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+45)))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+38)))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+31)))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	as = 29
	E = 2040
	s = 3
	vD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[54])))
	at = 37
	vE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[55])))
	au = 45
	vF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[56])))
	av = 53
	Y = 56
	vG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[57])))
	bT = base.I32_wrap_i64(a3)
	j = 6
	t = 16320
	vH = *(*int64)(unsafe.Add(a, uint32(bT<<(uint(j)%32)&t)+uint32(_consts[57])))
	bU = base.I32_wrap_i64(a2)
	Z = 2
	vI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(Z)%32))&t)+uint32(_consts[58])))
	bV = base.I32_wrap_i64(a1)
	aa = 10
	vJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(aa)%32))&t)+uint32(_consts[59])))
	bW = base.I32_wrap_i64(a0)
	ab = 18
	vK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(ab)%32))&t)+uint32(_consts[60])))
	gN = vD ^ (vE ^ (vF ^ (vG ^ (vH ^ (vI ^ (vJ ^ vK))))))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	vL = *(*int64)(unsafe.Add(a, uint32(mB<<(uint(j)%32))+uint32(_consts[54])))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+53)))
	vM = *(*int64)(unsafe.Add(a, uint32(mC<<(uint(j)%32))+uint32(_consts[55])))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+46)))
	vN = *(*int64)(unsafe.Add(a, uint32(mD<<(uint(j)%32))+uint32(_consts[56])))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+39)))
	vO = *(*int64)(unsafe.Add(a, uint32(mE<<(uint(j)%32))+uint32(_consts[61])))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	vP = *(*int64)(unsafe.Add(a, uint32(mF<<(uint(j)%32))+uint32(_consts[57])))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	vQ = *(*int64)(unsafe.Add(a, uint32(mG<<(uint(j)%32))+uint32(_consts[58])))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	vR = *(*int64)(unsafe.Add(a, uint32(mH<<(uint(j)%32))+uint32(_consts[60])))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	vS = *(*int64)(unsafe.Add(a, uint32(mI<<(uint(j)%32))+uint32(_consts[59])))
	gO = gN ^ (vL ^ (vM ^ (vN ^ (vO ^ (vP ^ (vQ ^ (vR ^ vS)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gO
	vT = *(*int64)(unsafe.Add(a, uint32(mt<<(uint(j)%32))+uint32(_consts[60])))
	vU = *(*int64)(unsafe.Add(a, uint32(mu<<(uint(j)%32))+uint32(_consts[54])))
	vV = *(*int64)(unsafe.Add(a, uint32(mv<<(uint(j)%32))+uint32(_consts[55])))
	vW = *(*int64)(unsafe.Add(a, uint32(mw<<(uint(j)%32))+uint32(_consts[56])))
	vX = *(*int64)(unsafe.Add(a, uint32(mx<<(uint(j)%32))+uint32(_consts[61])))
	vY = *(*int64)(unsafe.Add(a, uint32(my<<(uint(j)%32))+uint32(_consts[57])))
	vZ = *(*int64)(unsafe.Add(a, uint32(mz<<(uint(j)%32))+uint32(_consts[59])))
	v0 = *(*int64)(unsafe.Add(a, uint32(mA<<(uint(j)%32))+uint32(_consts[58])))
	bX = base.I32_wrap_i64(a7)
	v1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(ab)%32))&t)+uint32(_consts[60])))
	v2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[54])))
	v3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[55])))
	v4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[56])))
	v5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[57])))
	v6 = *(*int64)(unsafe.Add(a, uint32(bU<<(uint(j)%32)&t)+uint32(_consts[57])))
	v7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(Z)%32))&t)+uint32(_consts[58])))
	v8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(aa)%32))&t)+uint32(_consts[59])))
	gP = v1 ^ (v2 ^ (v3 ^ (v4 ^ (v5 ^ (v6 ^ (v7 ^ v8))))))
	gQ = vT ^ (vU ^ (vV ^ (vW ^ (vX ^ (vY ^ (vZ ^ v0)))))) ^ gP
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gQ
	v9 = *(*int64)(unsafe.Add(a, uint32(ml<<(uint(j)%32))+uint32(_consts[59])))
	wa = *(*int64)(unsafe.Add(a, uint32(mm<<(uint(j)%32))+uint32(_consts[60])))
	wb = *(*int64)(unsafe.Add(a, uint32(mn<<(uint(j)%32))+uint32(_consts[54])))
	wc = *(*int64)(unsafe.Add(a, uint32(mo<<(uint(j)%32))+uint32(_consts[55])))
	wd = *(*int64)(unsafe.Add(a, uint32(mp<<(uint(j)%32))+uint32(_consts[56])))
	we = *(*int64)(unsafe.Add(a, uint32(mq<<(uint(j)%32))+uint32(_consts[61])))
	wf = *(*int64)(unsafe.Add(a, uint32(mr<<(uint(j)%32))+uint32(_consts[58])))
	wg = *(*int64)(unsafe.Add(a, uint32(ms<<(uint(j)%32))+uint32(_consts[57])))
	wh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(aa)%32))&t)+uint32(_consts[59])))
	bY = base.I32_wrap_i64(a6)
	wi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(ab)%32))&t)+uint32(_consts[60])))
	wj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[54])))
	wk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[55])))
	wl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[56])))
	wm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[57])))
	wn = *(*int64)(unsafe.Add(a, uint32(bV<<(uint(j)%32)&t)+uint32(_consts[57])))
	wo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(Z)%32))&t)+uint32(_consts[58])))
	gR = wh ^ (wi ^ (wj ^ (wk ^ (wl ^ (wm ^ (wn ^ wo))))))
	gS = v9 ^ (wa ^ (wb ^ (wc ^ (wd ^ (we ^ (wf ^ wg)))))) ^ gR
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gS
	wp = *(*int64)(unsafe.Add(a, uint32(md<<(uint(j)%32))+uint32(_consts[57])))
	wq = *(*int64)(unsafe.Add(a, uint32(me<<(uint(j)%32))+uint32(_consts[58])))
	wr = *(*int64)(unsafe.Add(a, uint32(mf<<(uint(j)%32))+uint32(_consts[59])))
	ws = *(*int64)(unsafe.Add(a, uint32(mg<<(uint(j)%32))+uint32(_consts[60])))
	wt = *(*int64)(unsafe.Add(a, uint32(mh<<(uint(j)%32))+uint32(_consts[54])))
	wu = *(*int64)(unsafe.Add(a, uint32(mi<<(uint(j)%32))+uint32(_consts[55])))
	wv = *(*int64)(unsafe.Add(a, uint32(mj<<(uint(j)%32))+uint32(_consts[61])))
	ww = *(*int64)(unsafe.Add(a, uint32(mk<<(uint(j)%32))+uint32(_consts[56])))
	wx = *(*int64)(unsafe.Add(a, uint32(bX<<(uint(j)%32)&t)+uint32(_consts[57])))
	wy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(Z)%32))&t)+uint32(_consts[58])))
	bZ = base.I32_wrap_i64(a5)
	wz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(aa)%32))&t)+uint32(_consts[59])))
	b0 = base.I32_wrap_i64(a4)
	wA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(ab)%32))&t)+uint32(_consts[60])))
	wB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[54])))
	wC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[55])))
	wD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[56])))
	wE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[57])))
	gT = wx ^ (wy ^ (wz ^ (wA ^ (wB ^ (wC ^ (wD ^ wE))))))
	gU = wp ^ (wq ^ (wr ^ (ws ^ (wt ^ (wu ^ (wv ^ ww)))))) ^ gT
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gU
	wF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[57])))
	wG = *(*int64)(unsafe.Add(a, uint32(bY<<(uint(j)%32)&t)+uint32(_consts[57])))
	wH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(Z)%32))&t)+uint32(_consts[58])))
	wI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(aa)%32))&t)+uint32(_consts[59])))
	wJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(ab)%32))&t)+uint32(_consts[60])))
	wK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[54])))
	wL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[55])))
	wM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[56])))
	gV = wF ^ (wG ^ (wH ^ (wI ^ (wJ ^ (wK ^ (wL ^ wM))))))
	wN = *(*int64)(unsafe.Add(a, uint32(l5<<(uint(j)%32))+uint32(_consts[61])))
	wO = *(*int64)(unsafe.Add(a, uint32(l6<<(uint(j)%32))+uint32(_consts[57])))
	wP = *(*int64)(unsafe.Add(a, uint32(l7<<(uint(j)%32))+uint32(_consts[58])))
	wQ = *(*int64)(unsafe.Add(a, uint32(l8<<(uint(j)%32))+uint32(_consts[59])))
	wR = *(*int64)(unsafe.Add(a, uint32(l9<<(uint(j)%32))+uint32(_consts[60])))
	wS = *(*int64)(unsafe.Add(a, uint32(ma<<(uint(j)%32))+uint32(_consts[54])))
	wT = *(*int64)(unsafe.Add(a, uint32(mb<<(uint(j)%32))+uint32(_consts[56])))
	wU = *(*int64)(unsafe.Add(a, uint32(mc<<(uint(j)%32))+uint32(_consts[55])))
	gW = gV ^ (wN ^ (wO ^ (wP ^ (wQ ^ (wR ^ (wS ^ (wT ^ wU)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gW
	wV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[56])))
	wW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[57])))
	wX = *(*int64)(unsafe.Add(a, uint32(bZ<<(uint(j)%32)&t)+uint32(_consts[57])))
	wY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(Z)%32))&t)+uint32(_consts[58])))
	wZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(aa)%32))&t)+uint32(_consts[59])))
	w0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(ab)%32))&t)+uint32(_consts[60])))
	w1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[54])))
	w2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[55])))
	gX = wV ^ (wW ^ (wX ^ (wY ^ (wZ ^ (w0 ^ (w1 ^ w2))))))
	w3 = *(*int64)(unsafe.Add(a, uint32(lU<<(uint(j)%32))+uint32(_consts[56])))
	w4 = *(*int64)(unsafe.Add(a, uint32(lV<<(uint(j)%32))+uint32(_consts[61])))
	w5 = *(*int64)(unsafe.Add(a, uint32(lW<<(uint(j)%32))+uint32(_consts[57])))
	w6 = *(*int64)(unsafe.Add(a, uint32(lX<<(uint(j)%32))+uint32(_consts[58])))
	w7 = *(*int64)(unsafe.Add(a, uint32(lY<<(uint(j)%32))+uint32(_consts[59])))
	w8 = *(*int64)(unsafe.Add(a, uint32(lZ<<(uint(j)%32))+uint32(_consts[60])))
	w9 = *(*int64)(unsafe.Add(a, uint32(l3<<(uint(j)%32))+uint32(_consts[55])))
	xa = *(*int64)(unsafe.Add(a, uint32(l4<<(uint(j)%32))+uint32(_consts[54])))
	gY = gX ^ (w3 ^ (w4 ^ (w5 ^ (w6 ^ (w7 ^ (w8 ^ (w9 ^ xa)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gY
	xb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[55])))
	xc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[56])))
	xd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[57])))
	xe = *(*int64)(unsafe.Add(a, uint32(b0<<(uint(j)%32)&t)+uint32(_consts[57])))
	xf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(Z)%32))&t)+uint32(_consts[58])))
	xg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(aa)%32))&t)+uint32(_consts[59])))
	xh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(ab)%32))&t)+uint32(_consts[60])))
	xi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[54])))
	gZ = xb ^ (xc ^ (xd ^ (xe ^ (xf ^ (xg ^ (xh ^ xi))))))
	xj = *(*int64)(unsafe.Add(a, uint32(lM<<(uint(j)%32))+uint32(_consts[55])))
	xk = *(*int64)(unsafe.Add(a, uint32(lN<<(uint(j)%32))+uint32(_consts[56])))
	xl = *(*int64)(unsafe.Add(a, uint32(lO<<(uint(j)%32))+uint32(_consts[61])))
	xm = *(*int64)(unsafe.Add(a, uint32(lP<<(uint(j)%32))+uint32(_consts[57])))
	xn = *(*int64)(unsafe.Add(a, uint32(lQ<<(uint(j)%32))+uint32(_consts[58])))
	xo = *(*int64)(unsafe.Add(a, uint32(lR<<(uint(j)%32))+uint32(_consts[59])))
	xp = *(*int64)(unsafe.Add(a, uint32(lS<<(uint(j)%32))+uint32(_consts[54])))
	xq = *(*int64)(unsafe.Add(a, uint32(lT<<(uint(j)%32))+uint32(_consts[60])))
	g0 = gZ ^ (xj ^ (xk ^ (xl ^ (xm ^ (xn ^ (xo ^ (xp ^ xq)))))))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g0
	xr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(Z)%32))&t)+uint32(_consts[58])))
	xs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(aa)%32))&t)+uint32(_consts[59])))
	xt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(ab)%32))&t)+uint32(_consts[60])))
	xu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(as)%64)))&E<<(uint(s)%32))+uint32(_consts[54])))
	xv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(at)%64)))&E<<(uint(s)%32))+uint32(_consts[55])))
	xw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(au)%64)))&E<<(uint(s)%32))+uint32(_consts[56])))
	xx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(av)%64)))<<(uint(s)%32)|Y)+uint32(_consts[57])))
	xy = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[57])))
	xz = *(*int64)(unsafe.Add(a, uint32(bW<<(uint(j)%32)&t)+uint32(_consts[57])))
	g1 = xr ^ (xs ^ (xt ^ (xu ^ (xv ^ (xw ^ (xx ^ (xy ^ xz)))))))
	xA = *(*int64)(unsafe.Add(a, uint32(lE<<(uint(j)%32))+uint32(_consts[58])))
	xB = *(*int64)(unsafe.Add(a, uint32(lF<<(uint(j)%32))+uint32(_consts[59])))
	xC = *(*int64)(unsafe.Add(a, uint32(lG<<(uint(j)%32))+uint32(_consts[60])))
	xD = *(*int64)(unsafe.Add(a, uint32(lH<<(uint(j)%32))+uint32(_consts[54])))
	xE = *(*int64)(unsafe.Add(a, uint32(lI<<(uint(j)%32))+uint32(_consts[55])))
	xF = *(*int64)(unsafe.Add(a, uint32(lJ<<(uint(j)%32))+uint32(_consts[56])))
	xG = *(*int64)(unsafe.Add(a, uint32(lK<<(uint(j)%32))+uint32(_consts[57])))
	xH = *(*int64)(unsafe.Add(a, uint32(lL<<(uint(j)%32))+uint32(_consts[61])))
	g2 = g1 ^ (xA ^ (xB ^ (xC ^ (xD ^ (xE ^ (xF ^ (xG ^ xH)))))))
	*(*int64)(unsafe.Add(a, uint32(e))) = g2
	dA = cq + 8
	if dA != 16464 {
		a0 = g1
		a1 = gR
		a2 = gP
		a3 = gN
		a4 = gZ
		a5 = gX
		a6 = gV
		a7 = gT
		cq = dA
		goto l
	}
	if dy != 0 {
		goto m
	}
	xI = *(*int64)(unsafe.Add(a, uint32(z)))
	xJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xI ^ xJ ^ g2
	xK = *(*int64)(unsafe.Add(a, uint32(z)+8))
	xL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xK ^ xL ^ gS
	xM = *(*int64)(unsafe.Add(a, uint32(z)+16))
	xN = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = xM ^ xN ^ gQ
	xO = *(*int64)(unsafe.Add(a, uint32(z)+24))
	xP = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = xO ^ xP ^ gO
	xQ = *(*int64)(unsafe.Add(a, uint32(z)+32))
	xR = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = xQ ^ xR ^ g0
	xS = *(*int64)(unsafe.Add(a, uint32(z)+40))
	xT = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = xS ^ xT ^ gY
	xU = *(*int64)(unsafe.Add(a, uint32(z)+48))
	xV = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = xU ^ xV ^ gW
	xW = *(*int64)(unsafe.Add(a, uint32(z)+56))
	xX = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = xW ^ xX ^ gU
n:
	dH = dz - 1
	if dH != 0 {
		z = z - -64
		dz = dH
		goto i
	}
	dI = J & 511
	if dI != 0 {
		bl = I + int32(uint32(J)>>3)&536870848
		bm = dI
		bn = 0
		I = bl
		J = bm
		aB = bn
		goto c
	}
b:
	return
g:
	if l2 == 0 {
		goto b
	}
	cJ = 8
	cK = cJ - H
	G = l0 - -64
	K = l1
	bg = l2
	bh = b9
o:
	aA = int32(uint32(bh) >> 3)
	if H == bq {
		goto p
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bz = jb << (uint(bq) % 32)
	if 9 <= uint32(bg) {
		goto q
	}
	if H != 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(aA+G))) = uint8(bz)
s:
	dd = bg + bh
	if dd != 512 {
		goto t
	}
	ks = m.G0
	d = ks + -64
	de = G & 7
	y = G
	df = 1
u:
	if de != 0 {
		goto v
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	s1 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(d))) = fJ ^ s1
	fK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	s2 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fK ^ s2
	fL = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	s3 = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fL ^ s3
	fM = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	s4 = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fM ^ s4
	fN = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	s5 = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fN ^ s5
	fO = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	s6 = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fO ^ s6
	fP = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	s7 = *(*int64)(unsafe.Add(a, uint32(y)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fP ^ s7
	fQ = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	s8 = *(*int64)(unsafe.Add(a, uint32(y)+56))
	fR = fJ
	fS = fK
	fT = fL
	fU = fM
	fV = fN
	fW = fO
	fX = fP
	fY = fQ
	fZ = fQ ^ s8
w:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = fZ
	aS = fR
	aT = fS
	aU = fT
	aV = fU
	aW = fV
	aX = fW
	aY = fX
	aZ = fY
	cj = 16384
x:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+57)))
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+61)))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+63)))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+34)))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+58)))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+51)))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(d)+37)))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+30)))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+59)))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+45)))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(d)+38)))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	ao = 29
	D = 2040
	q = 3
	s9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[54])))
	ap = 37
	ta = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[55])))
	aq = 45
	tb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[56])))
	ar = 53
	U = 56
	tc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[57])))
	bI = base.I32_wrap_i64(aV)
	i = 6
	r = 16320
	td = *(*int64)(unsafe.Add(a, uint32(bI<<(uint(i)%32)&r)+uint32(_consts[57])))
	bJ = base.I32_wrap_i64(aU)
	V = 2
	te = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(V)%32))&r)+uint32(_consts[58])))
	bK = base.I32_wrap_i64(aT)
	W = 10
	tf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(W)%32))&r)+uint32(_consts[59])))
	bL = base.I32_wrap_i64(aS)
	X = 18
	tg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(X)%32))&r)+uint32(_consts[60])))
	f0 = s9 ^ (ta ^ (tb ^ (tc ^ (td ^ (te ^ (tf ^ tg))))))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	th = *(*int64)(unsafe.Add(a, uint32(ln<<(uint(i)%32))+uint32(_consts[54])))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+53)))
	ti = *(*int64)(unsafe.Add(a, uint32(lo<<(uint(i)%32))+uint32(_consts[55])))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+46)))
	tj = *(*int64)(unsafe.Add(a, uint32(lp<<(uint(i)%32))+uint32(_consts[56])))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+39)))
	tk = *(*int64)(unsafe.Add(a, uint32(lq<<(uint(i)%32))+uint32(_consts[61])))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	tl = *(*int64)(unsafe.Add(a, uint32(lr<<(uint(i)%32))+uint32(_consts[57])))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	tm = *(*int64)(unsafe.Add(a, uint32(ls<<(uint(i)%32))+uint32(_consts[58])))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	tn = *(*int64)(unsafe.Add(a, uint32(lt<<(uint(i)%32))+uint32(_consts[60])))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	to = *(*int64)(unsafe.Add(a, uint32(lu<<(uint(i)%32))+uint32(_consts[59])))
	f1 = f0 ^ (th ^ (ti ^ (tj ^ (tk ^ (tl ^ (tm ^ (tn ^ to)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f1
	tp = *(*int64)(unsafe.Add(a, uint32(lf<<(uint(i)%32))+uint32(_consts[60])))
	tq = *(*int64)(unsafe.Add(a, uint32(lg<<(uint(i)%32))+uint32(_consts[54])))
	tr = *(*int64)(unsafe.Add(a, uint32(lh<<(uint(i)%32))+uint32(_consts[55])))
	ts = *(*int64)(unsafe.Add(a, uint32(li<<(uint(i)%32))+uint32(_consts[56])))
	tt = *(*int64)(unsafe.Add(a, uint32(lj<<(uint(i)%32))+uint32(_consts[61])))
	tu = *(*int64)(unsafe.Add(a, uint32(lk<<(uint(i)%32))+uint32(_consts[57])))
	tv = *(*int64)(unsafe.Add(a, uint32(ll<<(uint(i)%32))+uint32(_consts[59])))
	tw = *(*int64)(unsafe.Add(a, uint32(lm<<(uint(i)%32))+uint32(_consts[58])))
	bM = base.I32_wrap_i64(aZ)
	tx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(X)%32))&r)+uint32(_consts[60])))
	ty = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[54])))
	tz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[55])))
	tA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[56])))
	tB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[57])))
	tC = *(*int64)(unsafe.Add(a, uint32(bJ<<(uint(i)%32)&r)+uint32(_consts[57])))
	tD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(V)%32))&r)+uint32(_consts[58])))
	tE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(W)%32))&r)+uint32(_consts[59])))
	f2 = tx ^ (ty ^ (tz ^ (tA ^ (tB ^ (tC ^ (tD ^ tE))))))
	f3 = tp ^ (tq ^ (tr ^ (ts ^ (tt ^ (tu ^ (tv ^ tw)))))) ^ f2
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f3
	tF = *(*int64)(unsafe.Add(a, uint32(k7<<(uint(i)%32))+uint32(_consts[59])))
	tG = *(*int64)(unsafe.Add(a, uint32(k8<<(uint(i)%32))+uint32(_consts[60])))
	tH = *(*int64)(unsafe.Add(a, uint32(k9<<(uint(i)%32))+uint32(_consts[54])))
	tI = *(*int64)(unsafe.Add(a, uint32(la<<(uint(i)%32))+uint32(_consts[55])))
	tJ = *(*int64)(unsafe.Add(a, uint32(lb<<(uint(i)%32))+uint32(_consts[56])))
	tK = *(*int64)(unsafe.Add(a, uint32(lc<<(uint(i)%32))+uint32(_consts[61])))
	tL = *(*int64)(unsafe.Add(a, uint32(ld<<(uint(i)%32))+uint32(_consts[58])))
	tM = *(*int64)(unsafe.Add(a, uint32(le<<(uint(i)%32))+uint32(_consts[57])))
	tN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(W)%32))&r)+uint32(_consts[59])))
	bN = base.I32_wrap_i64(aY)
	tO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(X)%32))&r)+uint32(_consts[60])))
	tP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[54])))
	tQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[55])))
	tR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[56])))
	tS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[57])))
	tT = *(*int64)(unsafe.Add(a, uint32(bK<<(uint(i)%32)&r)+uint32(_consts[57])))
	tU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(V)%32))&r)+uint32(_consts[58])))
	f4 = tN ^ (tO ^ (tP ^ (tQ ^ (tR ^ (tS ^ (tT ^ tU))))))
	f5 = tF ^ (tG ^ (tH ^ (tI ^ (tJ ^ (tK ^ (tL ^ tM)))))) ^ f4
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f5
	tV = *(*int64)(unsafe.Add(a, uint32(kZ<<(uint(i)%32))+uint32(_consts[57])))
	tW = *(*int64)(unsafe.Add(a, uint32(k0<<(uint(i)%32))+uint32(_consts[58])))
	tX = *(*int64)(unsafe.Add(a, uint32(k1<<(uint(i)%32))+uint32(_consts[59])))
	tY = *(*int64)(unsafe.Add(a, uint32(k2<<(uint(i)%32))+uint32(_consts[60])))
	tZ = *(*int64)(unsafe.Add(a, uint32(k3<<(uint(i)%32))+uint32(_consts[54])))
	t0 = *(*int64)(unsafe.Add(a, uint32(k4<<(uint(i)%32))+uint32(_consts[55])))
	t1 = *(*int64)(unsafe.Add(a, uint32(k5<<(uint(i)%32))+uint32(_consts[61])))
	t2 = *(*int64)(unsafe.Add(a, uint32(k6<<(uint(i)%32))+uint32(_consts[56])))
	t3 = *(*int64)(unsafe.Add(a, uint32(bM<<(uint(i)%32)&r)+uint32(_consts[57])))
	t4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(V)%32))&r)+uint32(_consts[58])))
	bO = base.I32_wrap_i64(aX)
	t5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(W)%32))&r)+uint32(_consts[59])))
	bP = base.I32_wrap_i64(aW)
	t6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(X)%32))&r)+uint32(_consts[60])))
	t7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[54])))
	t8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[55])))
	t9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[56])))
	ua = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[57])))
	f6 = t3 ^ (t4 ^ (t5 ^ (t6 ^ (t7 ^ (t8 ^ (t9 ^ ua))))))
	f7 = tV ^ (tW ^ (tX ^ (tY ^ (tZ ^ (t0 ^ (t1 ^ t2)))))) ^ f6
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = f7
	ub = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[57])))
	uc = *(*int64)(unsafe.Add(a, uint32(bN<<(uint(i)%32)&r)+uint32(_consts[57])))
	ud = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(V)%32))&r)+uint32(_consts[58])))
	ue = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(W)%32))&r)+uint32(_consts[59])))
	uf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(X)%32))&r)+uint32(_consts[60])))
	ug = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[54])))
	uh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[55])))
	ui = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[56])))
	f8 = ub ^ (uc ^ (ud ^ (ue ^ (uf ^ (ug ^ (uh ^ ui))))))
	uj = *(*int64)(unsafe.Add(a, uint32(kR<<(uint(i)%32))+uint32(_consts[61])))
	uk = *(*int64)(unsafe.Add(a, uint32(kS<<(uint(i)%32))+uint32(_consts[57])))
	ul = *(*int64)(unsafe.Add(a, uint32(kT<<(uint(i)%32))+uint32(_consts[58])))
	um = *(*int64)(unsafe.Add(a, uint32(kU<<(uint(i)%32))+uint32(_consts[59])))
	un = *(*int64)(unsafe.Add(a, uint32(kV<<(uint(i)%32))+uint32(_consts[60])))
	uo = *(*int64)(unsafe.Add(a, uint32(kW<<(uint(i)%32))+uint32(_consts[54])))
	up = *(*int64)(unsafe.Add(a, uint32(kX<<(uint(i)%32))+uint32(_consts[56])))
	uq = *(*int64)(unsafe.Add(a, uint32(kY<<(uint(i)%32))+uint32(_consts[55])))
	f9 = f8 ^ (uj ^ (uk ^ (ul ^ (um ^ (un ^ (uo ^ (up ^ uq)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f9
	ur = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[56])))
	us = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[57])))
	ut = *(*int64)(unsafe.Add(a, uint32(bO<<(uint(i)%32)&r)+uint32(_consts[57])))
	uu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(V)%32))&r)+uint32(_consts[58])))
	uv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(W)%32))&r)+uint32(_consts[59])))
	uw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(X)%32))&r)+uint32(_consts[60])))
	ux = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[54])))
	uy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[55])))
	ga = ur ^ (us ^ (ut ^ (uu ^ (uv ^ (uw ^ (ux ^ uy))))))
	uz = *(*int64)(unsafe.Add(a, uint32(kJ<<(uint(i)%32))+uint32(_consts[56])))
	uA = *(*int64)(unsafe.Add(a, uint32(kK<<(uint(i)%32))+uint32(_consts[61])))
	uB = *(*int64)(unsafe.Add(a, uint32(kL<<(uint(i)%32))+uint32(_consts[57])))
	uC = *(*int64)(unsafe.Add(a, uint32(kM<<(uint(i)%32))+uint32(_consts[58])))
	uD = *(*int64)(unsafe.Add(a, uint32(kN<<(uint(i)%32))+uint32(_consts[59])))
	uE = *(*int64)(unsafe.Add(a, uint32(kO<<(uint(i)%32))+uint32(_consts[60])))
	uF = *(*int64)(unsafe.Add(a, uint32(kP<<(uint(i)%32))+uint32(_consts[55])))
	uG = *(*int64)(unsafe.Add(a, uint32(kQ<<(uint(i)%32))+uint32(_consts[54])))
	gb = ga ^ (uz ^ (uA ^ (uB ^ (uC ^ (uD ^ (uE ^ (uF ^ uG)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = gb
	uH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[55])))
	uI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[56])))
	uJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[57])))
	uK = *(*int64)(unsafe.Add(a, uint32(bP<<(uint(i)%32)&r)+uint32(_consts[57])))
	uL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(V)%32))&r)+uint32(_consts[58])))
	uM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(W)%32))&r)+uint32(_consts[59])))
	uN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(X)%32))&r)+uint32(_consts[60])))
	uO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[54])))
	gc = uH ^ (uI ^ (uJ ^ (uK ^ (uL ^ (uM ^ (uN ^ uO))))))
	uP = *(*int64)(unsafe.Add(a, uint32(kB<<(uint(i)%32))+uint32(_consts[55])))
	uQ = *(*int64)(unsafe.Add(a, uint32(kC<<(uint(i)%32))+uint32(_consts[56])))
	uR = *(*int64)(unsafe.Add(a, uint32(kD<<(uint(i)%32))+uint32(_consts[61])))
	uS = *(*int64)(unsafe.Add(a, uint32(kE<<(uint(i)%32))+uint32(_consts[57])))
	uT = *(*int64)(unsafe.Add(a, uint32(kF<<(uint(i)%32))+uint32(_consts[58])))
	uU = *(*int64)(unsafe.Add(a, uint32(kG<<(uint(i)%32))+uint32(_consts[59])))
	uV = *(*int64)(unsafe.Add(a, uint32(kH<<(uint(i)%32))+uint32(_consts[54])))
	uW = *(*int64)(unsafe.Add(a, uint32(kI<<(uint(i)%32))+uint32(_consts[60])))
	gd = gc ^ (uP ^ (uQ ^ (uR ^ (uS ^ (uT ^ (uU ^ (uV ^ uW)))))))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = gd
	uX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(V)%32))&r)+uint32(_consts[58])))
	uY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(W)%32))&r)+uint32(_consts[59])))
	uZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(X)%32))&r)+uint32(_consts[60])))
	u0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(ao)%64)))&D<<(uint(q)%32))+uint32(_consts[54])))
	u1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(ap)%64)))&D<<(uint(q)%32))+uint32(_consts[55])))
	u2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(aq)%64)))&D<<(uint(q)%32))+uint32(_consts[56])))
	u3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(ar)%64)))<<(uint(q)%32)|U)+uint32(_consts[57])))
	u4 = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[57])))
	u5 = *(*int64)(unsafe.Add(a, uint32(bL<<(uint(i)%32)&r)+uint32(_consts[57])))
	ge = uX ^ (uY ^ (uZ ^ (u0 ^ (u1 ^ (u2 ^ (u3 ^ (u4 ^ u5)))))))
	u6 = *(*int64)(unsafe.Add(a, uint32(kt<<(uint(i)%32))+uint32(_consts[58])))
	u7 = *(*int64)(unsafe.Add(a, uint32(ku<<(uint(i)%32))+uint32(_consts[59])))
	u8 = *(*int64)(unsafe.Add(a, uint32(kv<<(uint(i)%32))+uint32(_consts[60])))
	u9 = *(*int64)(unsafe.Add(a, uint32(kw<<(uint(i)%32))+uint32(_consts[54])))
	va = *(*int64)(unsafe.Add(a, uint32(kx<<(uint(i)%32))+uint32(_consts[55])))
	vb = *(*int64)(unsafe.Add(a, uint32(ky<<(uint(i)%32))+uint32(_consts[56])))
	vc = *(*int64)(unsafe.Add(a, uint32(kz<<(uint(i)%32))+uint32(_consts[57])))
	vd = *(*int64)(unsafe.Add(a, uint32(kA<<(uint(i)%32))+uint32(_consts[61])))
	gf = ge ^ (u6 ^ (u7 ^ (u8 ^ (u9 ^ (va ^ (vb ^ (vc ^ vd)))))))
	*(*int64)(unsafe.Add(a, uint32(d))) = gf
	dg = cj + 8
	if dg != 16464 {
		aS = ge
		aT = f4
		aU = f2
		aV = f0
		aW = gc
		aX = ga
		aY = f8
		aZ = f6
		cj = dg
		goto x
	}
	if de != 0 {
		goto y
	}
	ve = *(*int64)(unsafe.Add(a, uint32(y)))
	vf = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ve ^ vf ^ gf
	vg = *(*int64)(unsafe.Add(a, uint32(y)+8))
	vh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vg ^ vh ^ f5
	vi = *(*int64)(unsafe.Add(a, uint32(y)+16))
	vj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = vi ^ vj ^ f3
	vk = *(*int64)(unsafe.Add(a, uint32(y)+24))
	vl = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = vk ^ vl ^ f1
	vm = *(*int64)(unsafe.Add(a, uint32(y)+32))
	vn = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = vm ^ vn ^ gd
	vo = *(*int64)(unsafe.Add(a, uint32(y)+40))
	vp = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = vo ^ vp ^ gb
	vq = *(*int64)(unsafe.Add(a, uint32(y)+48))
	vr = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = vq ^ vr ^ f9
	vs = *(*int64)(unsafe.Add(a, uint32(y)+56))
	vt = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = vs ^ vt ^ f7
z:
	dn = df - 1
	if dn != 0 {
		y = y - -64
		df = dn
		goto u
	}
	do = 0
	cm = do
	dp = do
A:
	if H == 0 {
		goto B
	}
	dq = K
	dr = 0
	ds = dp
	dt = cm
	du = bz << (uint(cK) % 32)
C:
	*(*uint8)(unsafe.Add(a, uint32(ds+G))) = uint8(du)
	cn = dq
	bQ = dr
	bR = dt
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bR
	if bQ != 0 {
		K = cn
		bg = bQ
		bh = bR
		goto o
	}
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = co
	dv = K + 1
	cp = bg - cM
	dw = co
	goto h
f:
	goto D
p:
	cL = aA + G
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	hY = hW | hX&int32(base.Ui32(int32(255))>>(uint(H)%32))
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(hY)
	cM = 8 - H
	cN = cM + bh
	if cN != 512 {
		co = cN
		goto f
	}
	hZ = m.G0
	b = hZ + -64
	cO = G & 7
	w = G
	cP = 1
E:
	if cO != 0 {
		goto F
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l0)))
	n3 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eb ^ n3
	ec = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	n4 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ec ^ n4
	ed = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	n5 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ed ^ n5
	ee = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	n6 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ee ^ n6
	ef = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	n7 = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ef ^ n7
	eg = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	n8 = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eg ^ n8
	eh = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	n9 = *(*int64)(unsafe.Add(a, uint32(w)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh ^ n9
	ei = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	oa = *(*int64)(unsafe.Add(a, uint32(w)+56))
	ej = eb
	ek = ec
	el = ed
	em = ee
	en = ef
	eo = eg
	ep = eh
	eq = ei
	er = ei ^ oa
G:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = er
	aC = ej
	aD = ek
	aE = el
	aF = em
	aG = en
	aH = eo
	aI = ep
	aJ = eq
	ca = 16384
H:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ag = 29
	B = 2040
	l = 3
	ob = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[54])))
	ah = 37
	oc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[55])))
	ai = 45
	od = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[56])))
	aj = 53
	L = 56
	oe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[57])))
	br = base.I32_wrap_i64(aF)
	g = 6
	n = 16320
	of = *(*int64)(unsafe.Add(a, uint32(br<<(uint(g)%32)&n)+uint32(_consts[57])))
	bs = base.I32_wrap_i64(aE)
	N = 2
	og = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(N)%32))&n)+uint32(_consts[58])))
	bt = base.I32_wrap_i64(aD)
	O = 10
	oh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(O)%32))&n)+uint32(_consts[59])))
	bu = base.I32_wrap_i64(aC)
	P = 18
	oi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(P)%32))&n)+uint32(_consts[60])))
	es = ob ^ (oc ^ (od ^ (oe ^ (of ^ (og ^ (oh ^ oi))))))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	oj = *(*int64)(unsafe.Add(a, uint32(iV<<(uint(g)%32))+uint32(_consts[54])))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	ok = *(*int64)(unsafe.Add(a, uint32(iW<<(uint(g)%32))+uint32(_consts[55])))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	ol = *(*int64)(unsafe.Add(a, uint32(iX<<(uint(g)%32))+uint32(_consts[56])))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	om = *(*int64)(unsafe.Add(a, uint32(iY<<(uint(g)%32))+uint32(_consts[61])))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	on = *(*int64)(unsafe.Add(a, uint32(iZ<<(uint(g)%32))+uint32(_consts[57])))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	oo = *(*int64)(unsafe.Add(a, uint32(i0<<(uint(g)%32))+uint32(_consts[58])))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	op = *(*int64)(unsafe.Add(a, uint32(i1<<(uint(g)%32))+uint32(_consts[60])))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	oq = *(*int64)(unsafe.Add(a, uint32(i2<<(uint(g)%32))+uint32(_consts[59])))
	et = es ^ (oj ^ (ok ^ (ol ^ (om ^ (on ^ (oo ^ (op ^ oq)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = et
	or = *(*int64)(unsafe.Add(a, uint32(iN<<(uint(g)%32))+uint32(_consts[60])))
	os = *(*int64)(unsafe.Add(a, uint32(iO<<(uint(g)%32))+uint32(_consts[54])))
	ot = *(*int64)(unsafe.Add(a, uint32(iP<<(uint(g)%32))+uint32(_consts[55])))
	ou = *(*int64)(unsafe.Add(a, uint32(iQ<<(uint(g)%32))+uint32(_consts[56])))
	ov = *(*int64)(unsafe.Add(a, uint32(iR<<(uint(g)%32))+uint32(_consts[61])))
	ow = *(*int64)(unsafe.Add(a, uint32(iS<<(uint(g)%32))+uint32(_consts[57])))
	ox = *(*int64)(unsafe.Add(a, uint32(iT<<(uint(g)%32))+uint32(_consts[59])))
	oy = *(*int64)(unsafe.Add(a, uint32(iU<<(uint(g)%32))+uint32(_consts[58])))
	bv = base.I32_wrap_i64(aJ)
	oz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(P)%32))&n)+uint32(_consts[60])))
	oA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[54])))
	oB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[55])))
	oC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[56])))
	oD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[57])))
	oE = *(*int64)(unsafe.Add(a, uint32(bs<<(uint(g)%32)&n)+uint32(_consts[57])))
	oF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(N)%32))&n)+uint32(_consts[58])))
	oG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(O)%32))&n)+uint32(_consts[59])))
	eu = oz ^ (oA ^ (oB ^ (oC ^ (oD ^ (oE ^ (oF ^ oG))))))
	ev = or ^ (os ^ (ot ^ (ou ^ (ov ^ (ow ^ (ox ^ oy)))))) ^ eu
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ev
	oH = *(*int64)(unsafe.Add(a, uint32(iF<<(uint(g)%32))+uint32(_consts[59])))
	oI = *(*int64)(unsafe.Add(a, uint32(iG<<(uint(g)%32))+uint32(_consts[60])))
	oJ = *(*int64)(unsafe.Add(a, uint32(iH<<(uint(g)%32))+uint32(_consts[54])))
	oK = *(*int64)(unsafe.Add(a, uint32(iI<<(uint(g)%32))+uint32(_consts[55])))
	oL = *(*int64)(unsafe.Add(a, uint32(iJ<<(uint(g)%32))+uint32(_consts[56])))
	oM = *(*int64)(unsafe.Add(a, uint32(iK<<(uint(g)%32))+uint32(_consts[61])))
	oN = *(*int64)(unsafe.Add(a, uint32(iL<<(uint(g)%32))+uint32(_consts[58])))
	oO = *(*int64)(unsafe.Add(a, uint32(iM<<(uint(g)%32))+uint32(_consts[57])))
	oP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(O)%32))&n)+uint32(_consts[59])))
	bw = base.I32_wrap_i64(aI)
	oQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(P)%32))&n)+uint32(_consts[60])))
	oR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[54])))
	oS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[55])))
	oT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[56])))
	oU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[57])))
	oV = *(*int64)(unsafe.Add(a, uint32(bt<<(uint(g)%32)&n)+uint32(_consts[57])))
	oW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(N)%32))&n)+uint32(_consts[58])))
	ew = oP ^ (oQ ^ (oR ^ (oS ^ (oT ^ (oU ^ (oV ^ oW))))))
	ex = oH ^ (oI ^ (oJ ^ (oK ^ (oL ^ (oM ^ (oN ^ oO)))))) ^ ew
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ex
	oX = *(*int64)(unsafe.Add(a, uint32(ix<<(uint(g)%32))+uint32(_consts[57])))
	oY = *(*int64)(unsafe.Add(a, uint32(iy<<(uint(g)%32))+uint32(_consts[58])))
	oZ = *(*int64)(unsafe.Add(a, uint32(iz<<(uint(g)%32))+uint32(_consts[59])))
	o0 = *(*int64)(unsafe.Add(a, uint32(iA<<(uint(g)%32))+uint32(_consts[60])))
	o1 = *(*int64)(unsafe.Add(a, uint32(iB<<(uint(g)%32))+uint32(_consts[54])))
	o2 = *(*int64)(unsafe.Add(a, uint32(iC<<(uint(g)%32))+uint32(_consts[55])))
	o3 = *(*int64)(unsafe.Add(a, uint32(iD<<(uint(g)%32))+uint32(_consts[61])))
	o4 = *(*int64)(unsafe.Add(a, uint32(iE<<(uint(g)%32))+uint32(_consts[56])))
	o5 = *(*int64)(unsafe.Add(a, uint32(bv<<(uint(g)%32)&n)+uint32(_consts[57])))
	o6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(N)%32))&n)+uint32(_consts[58])))
	bx = base.I32_wrap_i64(aH)
	o7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(O)%32))&n)+uint32(_consts[59])))
	by = base.I32_wrap_i64(aG)
	o8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(P)%32))&n)+uint32(_consts[60])))
	o9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[54])))
	pa = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[55])))
	pb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[56])))
	pc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[57])))
	ey = o5 ^ (o6 ^ (o7 ^ (o8 ^ (o9 ^ (pa ^ (pb ^ pc))))))
	ez = oX ^ (oY ^ (oZ ^ (o0 ^ (o1 ^ (o2 ^ (o3 ^ o4)))))) ^ ey
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ez
	pd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[57])))
	pe = *(*int64)(unsafe.Add(a, uint32(bw<<(uint(g)%32)&n)+uint32(_consts[57])))
	pf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(N)%32))&n)+uint32(_consts[58])))
	pg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(O)%32))&n)+uint32(_consts[59])))
	ph = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(P)%32))&n)+uint32(_consts[60])))
	pi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[54])))
	pj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[55])))
	pk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[56])))
	eA = pd ^ (pe ^ (pf ^ (pg ^ (ph ^ (pi ^ (pj ^ pk))))))
	pl = *(*int64)(unsafe.Add(a, uint32(ip<<(uint(g)%32))+uint32(_consts[61])))
	pm = *(*int64)(unsafe.Add(a, uint32(iq<<(uint(g)%32))+uint32(_consts[57])))
	pn = *(*int64)(unsafe.Add(a, uint32(ir<<(uint(g)%32))+uint32(_consts[58])))
	po = *(*int64)(unsafe.Add(a, uint32(is<<(uint(g)%32))+uint32(_consts[59])))
	pp = *(*int64)(unsafe.Add(a, uint32(it<<(uint(g)%32))+uint32(_consts[60])))
	pq = *(*int64)(unsafe.Add(a, uint32(iu<<(uint(g)%32))+uint32(_consts[54])))
	pr = *(*int64)(unsafe.Add(a, uint32(iv<<(uint(g)%32))+uint32(_consts[56])))
	ps = *(*int64)(unsafe.Add(a, uint32(iw<<(uint(g)%32))+uint32(_consts[55])))
	eB = eA ^ (pl ^ (pm ^ (pn ^ (po ^ (pp ^ (pq ^ (pr ^ ps)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eB
	pt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[56])))
	pu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[57])))
	pv = *(*int64)(unsafe.Add(a, uint32(bx<<(uint(g)%32)&n)+uint32(_consts[57])))
	pw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(N)%32))&n)+uint32(_consts[58])))
	px = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(O)%32))&n)+uint32(_consts[59])))
	py = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(P)%32))&n)+uint32(_consts[60])))
	pz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[54])))
	pA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[55])))
	eC = pt ^ (pu ^ (pv ^ (pw ^ (px ^ (py ^ (pz ^ pA))))))
	pB = *(*int64)(unsafe.Add(a, uint32(ih<<(uint(g)%32))+uint32(_consts[56])))
	pC = *(*int64)(unsafe.Add(a, uint32(ii<<(uint(g)%32))+uint32(_consts[61])))
	pD = *(*int64)(unsafe.Add(a, uint32(ij<<(uint(g)%32))+uint32(_consts[57])))
	pE = *(*int64)(unsafe.Add(a, uint32(ik<<(uint(g)%32))+uint32(_consts[58])))
	pF = *(*int64)(unsafe.Add(a, uint32(il<<(uint(g)%32))+uint32(_consts[59])))
	pG = *(*int64)(unsafe.Add(a, uint32(im<<(uint(g)%32))+uint32(_consts[60])))
	pH = *(*int64)(unsafe.Add(a, uint32(in<<(uint(g)%32))+uint32(_consts[55])))
	pI = *(*int64)(unsafe.Add(a, uint32(io<<(uint(g)%32))+uint32(_consts[54])))
	eD = eC ^ (pB ^ (pC ^ (pD ^ (pE ^ (pF ^ (pG ^ (pH ^ pI)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eD
	pJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[55])))
	pK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[56])))
	pL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[57])))
	pM = *(*int64)(unsafe.Add(a, uint32(by<<(uint(g)%32)&n)+uint32(_consts[57])))
	pN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(N)%32))&n)+uint32(_consts[58])))
	pO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(O)%32))&n)+uint32(_consts[59])))
	pP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(P)%32))&n)+uint32(_consts[60])))
	pQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[54])))
	eE = pJ ^ (pK ^ (pL ^ (pM ^ (pN ^ (pO ^ (pP ^ pQ))))))
	pR = *(*int64)(unsafe.Add(a, uint32(h8<<(uint(g)%32))+uint32(_consts[55])))
	pS = *(*int64)(unsafe.Add(a, uint32(h9<<(uint(g)%32))+uint32(_consts[56])))
	pT = *(*int64)(unsafe.Add(a, uint32(ia<<(uint(g)%32))+uint32(_consts[61])))
	pU = *(*int64)(unsafe.Add(a, uint32(ib<<(uint(g)%32))+uint32(_consts[57])))
	pV = *(*int64)(unsafe.Add(a, uint32(ic<<(uint(g)%32))+uint32(_consts[58])))
	pW = *(*int64)(unsafe.Add(a, uint32(id<<(uint(g)%32))+uint32(_consts[59])))
	pX = *(*int64)(unsafe.Add(a, uint32(ie<<(uint(g)%32))+uint32(_consts[54])))
	pY = *(*int64)(unsafe.Add(a, uint32(ig<<(uint(g)%32))+uint32(_consts[60])))
	eF = eE ^ (pR ^ (pS ^ (pT ^ (pU ^ (pV ^ (pW ^ (pX ^ pY)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eF
	pZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(N)%32))&n)+uint32(_consts[58])))
	p0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(O)%32))&n)+uint32(_consts[59])))
	p1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(P)%32))&n)+uint32(_consts[60])))
	p2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(ag)%64)))&B<<(uint(l)%32))+uint32(_consts[54])))
	p3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(ah)%64)))&B<<(uint(l)%32))+uint32(_consts[55])))
	p4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(ai)%64)))&B<<(uint(l)%32))+uint32(_consts[56])))
	p5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(aj)%64)))<<(uint(l)%32)|L)+uint32(_consts[57])))
	p6 = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[57])))
	p7 = *(*int64)(unsafe.Add(a, uint32(bu<<(uint(g)%32)&n)+uint32(_consts[57])))
	eG = pZ ^ (p0 ^ (p1 ^ (p2 ^ (p3 ^ (p4 ^ (p5 ^ (p6 ^ p7)))))))
	p8 = *(*int64)(unsafe.Add(a, uint32(h0<<(uint(g)%32))+uint32(_consts[58])))
	p9 = *(*int64)(unsafe.Add(a, uint32(h1<<(uint(g)%32))+uint32(_consts[59])))
	qa = *(*int64)(unsafe.Add(a, uint32(h2<<(uint(g)%32))+uint32(_consts[60])))
	qb = *(*int64)(unsafe.Add(a, uint32(h3<<(uint(g)%32))+uint32(_consts[54])))
	qc = *(*int64)(unsafe.Add(a, uint32(h4<<(uint(g)%32))+uint32(_consts[55])))
	qd = *(*int64)(unsafe.Add(a, uint32(h5<<(uint(g)%32))+uint32(_consts[56])))
	qe = *(*int64)(unsafe.Add(a, uint32(h6<<(uint(g)%32))+uint32(_consts[57])))
	qf = *(*int64)(unsafe.Add(a, uint32(h7<<(uint(g)%32))+uint32(_consts[61])))
	eH = eG ^ (p8 ^ (p9 ^ (qa ^ (qb ^ (qc ^ (qd ^ (qe ^ qf)))))))
	*(*int64)(unsafe.Add(a, uint32(b))) = eH
	cQ = ca + 8
	if cQ != 16464 {
		aC = eG
		aD = ew
		aE = eu
		aF = es
		aG = eE
		aH = eC
		aI = eA
		aJ = ey
		ca = cQ
		goto H
	}
	if cO != 0 {
		goto I
	}
	qg = *(*int64)(unsafe.Add(a, uint32(w)))
	qh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qg ^ qh ^ eH
	qi = *(*int64)(unsafe.Add(a, uint32(w)+8))
	qj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qi ^ qj ^ ex
	qk = *(*int64)(unsafe.Add(a, uint32(w)+16))
	ql = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qk ^ ql ^ ev
	qm = *(*int64)(unsafe.Add(a, uint32(w)+24))
	qn = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qm ^ qn ^ et
	qo = *(*int64)(unsafe.Add(a, uint32(w)+32))
	qp = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qo ^ qp ^ eF
	qq = *(*int64)(unsafe.Add(a, uint32(w)+40))
	qr = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = qq ^ qr ^ eD
	qs = *(*int64)(unsafe.Add(a, uint32(w)+48))
	qt = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = qs ^ qt ^ eB
	qu = *(*int64)(unsafe.Add(a, uint32(w)+56))
	qv = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = qu ^ qv ^ ez
J:
	cX = cP - 1
	if cX != 0 {
		w = w - -64
		cP = cX
		goto E
	}
	co = 0
	goto f
F:
	dW = *(*int64)(unsafe.Add(a, uint32(w)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(w)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	n2 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d3 ^ n2
	d4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d4 ^ d2
	d5 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d5 ^ d1
	d6 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d6 ^ d0
	d7 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d7 ^ dZ
	d8 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d8 ^ dY
	d9 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d9 ^ dX
	ea = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	ej = d3
	ek = d4
	el = d5
	em = d6
	en = d7
	eo = d8
	ep = d9
	eq = ea
	er = ea ^ dW
	goto G
I:
	bi = -64
K:
	cR = l0 + bi
	cb = -64
	cS = cR - cb
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	cT = w + bi
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(cT-cb))))
	cU = b + bi
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(cU-cb))))
	i6 = i3 ^ (i4 ^ i5)
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(i6)
	cc = 65
	cV = cR + cc
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(cT+cc))))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(cU+cc))))
	ja = i7 ^ (i8 ^ i9)
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(ja)
	cW = bi + 2
	if cW != 0 {
		bi = cW
		goto K
	}
	goto J
q:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	cd = int32(int64(int32(uint32(jc)>>(uint(cJ-bq)%32))) | int64(bz))
	if H != 0 {
		goto L
	}
	*(*uint8)(unsafe.Add(a, uint32(aA+G))) = uint8(cd)
M:
	ce = bh + 8
	if uint32(ce) < 512 {
		goto N
	}
	jf = m.G0
	c = jf + -64
	cZ = G & 7
	x = G
	c0 = 1
O:
	if cZ != 0 {
		goto P
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l0)))
	qx = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eX ^ qx
	eY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	qy = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eY ^ qy
	eZ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	qz = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eZ ^ qz
	e0 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	qA = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e0 ^ qA
	e1 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	qB = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e1 ^ qB
	e2 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	qC = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e2 ^ qC
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	qD = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e3 ^ qD
	e4 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	qE = *(*int64)(unsafe.Add(a, uint32(x)+56))
	e5 = eX
	e6 = eY
	e7 = eZ
	e8 = e0
	e9 = e1
	fa = e2
	fb = e3
	fc = e4
	fd = e4 ^ qE
Q:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fd
	aK = e5
	aL = e6
	aM = e7
	aN = e8
	aO = e9
	aP = fa
	aQ = fb
	aR = fc
	cf = 16384
R:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+34)))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	ak = 29
	C = 2040
	o = 3
	qF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[54])))
	al = 37
	qG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[55])))
	am = 45
	qH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[56])))
	an = 53
	Q = 56
	qI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[57])))
	bA = base.I32_wrap_i64(aN)
	h = 6
	p = 16320
	qJ = *(*int64)(unsafe.Add(a, uint32(bA<<(uint(h)%32)&p)+uint32(_consts[57])))
	bB = base.I32_wrap_i64(aM)
	R = 2
	qK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(R)%32))&p)+uint32(_consts[58])))
	bC = base.I32_wrap_i64(aL)
	S = 10
	qL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(S)%32))&p)+uint32(_consts[59])))
	bD = base.I32_wrap_i64(aK)
	T = 18
	qM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(T)%32))&p)+uint32(_consts[60])))
	fe = qF ^ (qG ^ (qH ^ (qI ^ (qJ ^ (qK ^ (qL ^ qM))))))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	qN = *(*int64)(unsafe.Add(a, uint32(ka<<(uint(h)%32))+uint32(_consts[54])))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	qO = *(*int64)(unsafe.Add(a, uint32(kb<<(uint(h)%32))+uint32(_consts[55])))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	qP = *(*int64)(unsafe.Add(a, uint32(kc<<(uint(h)%32))+uint32(_consts[56])))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	qQ = *(*int64)(unsafe.Add(a, uint32(kd<<(uint(h)%32))+uint32(_consts[61])))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	qR = *(*int64)(unsafe.Add(a, uint32(ke<<(uint(h)%32))+uint32(_consts[57])))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	qS = *(*int64)(unsafe.Add(a, uint32(kf<<(uint(h)%32))+uint32(_consts[58])))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	qT = *(*int64)(unsafe.Add(a, uint32(kg<<(uint(h)%32))+uint32(_consts[60])))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	qU = *(*int64)(unsafe.Add(a, uint32(kh<<(uint(h)%32))+uint32(_consts[59])))
	ff = fe ^ (qN ^ (qO ^ (qP ^ (qQ ^ (qR ^ (qS ^ (qT ^ qU)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ff
	qV = *(*int64)(unsafe.Add(a, uint32(j2<<(uint(h)%32))+uint32(_consts[60])))
	qW = *(*int64)(unsafe.Add(a, uint32(j3<<(uint(h)%32))+uint32(_consts[54])))
	qX = *(*int64)(unsafe.Add(a, uint32(j4<<(uint(h)%32))+uint32(_consts[55])))
	qY = *(*int64)(unsafe.Add(a, uint32(j5<<(uint(h)%32))+uint32(_consts[56])))
	qZ = *(*int64)(unsafe.Add(a, uint32(j6<<(uint(h)%32))+uint32(_consts[61])))
	q0 = *(*int64)(unsafe.Add(a, uint32(j7<<(uint(h)%32))+uint32(_consts[57])))
	q1 = *(*int64)(unsafe.Add(a, uint32(j8<<(uint(h)%32))+uint32(_consts[59])))
	q2 = *(*int64)(unsafe.Add(a, uint32(j9<<(uint(h)%32))+uint32(_consts[58])))
	bE = base.I32_wrap_i64(aR)
	q3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(T)%32))&p)+uint32(_consts[60])))
	q4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[54])))
	q5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[55])))
	q6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[56])))
	q7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[57])))
	q8 = *(*int64)(unsafe.Add(a, uint32(bB<<(uint(h)%32)&p)+uint32(_consts[57])))
	q9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(R)%32))&p)+uint32(_consts[58])))
	ra = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(S)%32))&p)+uint32(_consts[59])))
	fg = q3 ^ (q4 ^ (q5 ^ (q6 ^ (q7 ^ (q8 ^ (q9 ^ ra))))))
	fh = qV ^ (qW ^ (qX ^ (qY ^ (qZ ^ (q0 ^ (q1 ^ q2)))))) ^ fg
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fh
	rb = *(*int64)(unsafe.Add(a, uint32(jU<<(uint(h)%32))+uint32(_consts[59])))
	rc = *(*int64)(unsafe.Add(a, uint32(jV<<(uint(h)%32))+uint32(_consts[60])))
	rd = *(*int64)(unsafe.Add(a, uint32(jW<<(uint(h)%32))+uint32(_consts[54])))
	re = *(*int64)(unsafe.Add(a, uint32(jX<<(uint(h)%32))+uint32(_consts[55])))
	rf = *(*int64)(unsafe.Add(a, uint32(jY<<(uint(h)%32))+uint32(_consts[56])))
	rg = *(*int64)(unsafe.Add(a, uint32(jZ<<(uint(h)%32))+uint32(_consts[61])))
	rh = *(*int64)(unsafe.Add(a, uint32(j0<<(uint(h)%32))+uint32(_consts[58])))
	ri = *(*int64)(unsafe.Add(a, uint32(j1<<(uint(h)%32))+uint32(_consts[57])))
	rj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(S)%32))&p)+uint32(_consts[59])))
	bF = base.I32_wrap_i64(aQ)
	rk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(T)%32))&p)+uint32(_consts[60])))
	rl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[54])))
	rm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[55])))
	rn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[56])))
	ro = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[57])))
	rp = *(*int64)(unsafe.Add(a, uint32(bC<<(uint(h)%32)&p)+uint32(_consts[57])))
	rq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(R)%32))&p)+uint32(_consts[58])))
	fi = rj ^ (rk ^ (rl ^ (rm ^ (rn ^ (ro ^ (rp ^ rq))))))
	fj = rb ^ (rc ^ (rd ^ (re ^ (rf ^ (rg ^ (rh ^ ri)))))) ^ fi
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fj
	rr = *(*int64)(unsafe.Add(a, uint32(jM<<(uint(h)%32))+uint32(_consts[57])))
	rs = *(*int64)(unsafe.Add(a, uint32(jN<<(uint(h)%32))+uint32(_consts[58])))
	rt = *(*int64)(unsafe.Add(a, uint32(jO<<(uint(h)%32))+uint32(_consts[59])))
	ru = *(*int64)(unsafe.Add(a, uint32(jP<<(uint(h)%32))+uint32(_consts[60])))
	rv = *(*int64)(unsafe.Add(a, uint32(jQ<<(uint(h)%32))+uint32(_consts[54])))
	rw = *(*int64)(unsafe.Add(a, uint32(jR<<(uint(h)%32))+uint32(_consts[55])))
	rx = *(*int64)(unsafe.Add(a, uint32(jS<<(uint(h)%32))+uint32(_consts[61])))
	ry = *(*int64)(unsafe.Add(a, uint32(jT<<(uint(h)%32))+uint32(_consts[56])))
	rz = *(*int64)(unsafe.Add(a, uint32(bE<<(uint(h)%32)&p)+uint32(_consts[57])))
	rA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(R)%32))&p)+uint32(_consts[58])))
	bG = base.I32_wrap_i64(aP)
	rB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(S)%32))&p)+uint32(_consts[59])))
	bH = base.I32_wrap_i64(aO)
	rC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(T)%32))&p)+uint32(_consts[60])))
	rD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[54])))
	rE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[55])))
	rF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[56])))
	rG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[57])))
	fk = rz ^ (rA ^ (rB ^ (rC ^ (rD ^ (rE ^ (rF ^ rG))))))
	fl = rr ^ (rs ^ (rt ^ (ru ^ (rv ^ (rw ^ (rx ^ ry)))))) ^ fk
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fl
	rH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[57])))
	rI = *(*int64)(unsafe.Add(a, uint32(bF<<(uint(h)%32)&p)+uint32(_consts[57])))
	rJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(R)%32))&p)+uint32(_consts[58])))
	rK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(S)%32))&p)+uint32(_consts[59])))
	rL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(T)%32))&p)+uint32(_consts[60])))
	rM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[54])))
	rN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[55])))
	rO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[56])))
	fm = rH ^ (rI ^ (rJ ^ (rK ^ (rL ^ (rM ^ (rN ^ rO))))))
	rP = *(*int64)(unsafe.Add(a, uint32(jE<<(uint(h)%32))+uint32(_consts[61])))
	rQ = *(*int64)(unsafe.Add(a, uint32(jF<<(uint(h)%32))+uint32(_consts[57])))
	rR = *(*int64)(unsafe.Add(a, uint32(jG<<(uint(h)%32))+uint32(_consts[58])))
	rS = *(*int64)(unsafe.Add(a, uint32(jH<<(uint(h)%32))+uint32(_consts[59])))
	rT = *(*int64)(unsafe.Add(a, uint32(jI<<(uint(h)%32))+uint32(_consts[60])))
	rU = *(*int64)(unsafe.Add(a, uint32(jJ<<(uint(h)%32))+uint32(_consts[54])))
	rV = *(*int64)(unsafe.Add(a, uint32(jK<<(uint(h)%32))+uint32(_consts[56])))
	rW = *(*int64)(unsafe.Add(a, uint32(jL<<(uint(h)%32))+uint32(_consts[55])))
	fn = fm ^ (rP ^ (rQ ^ (rR ^ (rS ^ (rT ^ (rU ^ (rV ^ rW)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fn
	rX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[56])))
	rY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[57])))
	rZ = *(*int64)(unsafe.Add(a, uint32(bG<<(uint(h)%32)&p)+uint32(_consts[57])))
	r0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(R)%32))&p)+uint32(_consts[58])))
	r1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(S)%32))&p)+uint32(_consts[59])))
	r2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(T)%32))&p)+uint32(_consts[60])))
	r3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[54])))
	r4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[55])))
	fo = rX ^ (rY ^ (rZ ^ (r0 ^ (r1 ^ (r2 ^ (r3 ^ r4))))))
	r5 = *(*int64)(unsafe.Add(a, uint32(jw<<(uint(h)%32))+uint32(_consts[56])))
	r6 = *(*int64)(unsafe.Add(a, uint32(jx<<(uint(h)%32))+uint32(_consts[61])))
	r7 = *(*int64)(unsafe.Add(a, uint32(jy<<(uint(h)%32))+uint32(_consts[57])))
	r8 = *(*int64)(unsafe.Add(a, uint32(jz<<(uint(h)%32))+uint32(_consts[58])))
	r9 = *(*int64)(unsafe.Add(a, uint32(jA<<(uint(h)%32))+uint32(_consts[59])))
	sa = *(*int64)(unsafe.Add(a, uint32(jB<<(uint(h)%32))+uint32(_consts[60])))
	sb = *(*int64)(unsafe.Add(a, uint32(jC<<(uint(h)%32))+uint32(_consts[55])))
	sc = *(*int64)(unsafe.Add(a, uint32(jD<<(uint(h)%32))+uint32(_consts[54])))
	fp = fo ^ (r5 ^ (r6 ^ (r7 ^ (r8 ^ (r9 ^ (sa ^ (sb ^ sc)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fp
	sd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[55])))
	se = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[56])))
	sf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[57])))
	sg = *(*int64)(unsafe.Add(a, uint32(bH<<(uint(h)%32)&p)+uint32(_consts[57])))
	sh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(R)%32))&p)+uint32(_consts[58])))
	si = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(S)%32))&p)+uint32(_consts[59])))
	sj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(T)%32))&p)+uint32(_consts[60])))
	sk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[54])))
	fq = sd ^ (se ^ (sf ^ (sg ^ (sh ^ (si ^ (sj ^ sk))))))
	sl = *(*int64)(unsafe.Add(a, uint32(jo<<(uint(h)%32))+uint32(_consts[55])))
	sm = *(*int64)(unsafe.Add(a, uint32(jp<<(uint(h)%32))+uint32(_consts[56])))
	sn = *(*int64)(unsafe.Add(a, uint32(jq<<(uint(h)%32))+uint32(_consts[61])))
	so = *(*int64)(unsafe.Add(a, uint32(jr<<(uint(h)%32))+uint32(_consts[57])))
	sp = *(*int64)(unsafe.Add(a, uint32(js<<(uint(h)%32))+uint32(_consts[58])))
	sq = *(*int64)(unsafe.Add(a, uint32(jt<<(uint(h)%32))+uint32(_consts[59])))
	sr = *(*int64)(unsafe.Add(a, uint32(ju<<(uint(h)%32))+uint32(_consts[54])))
	ss = *(*int64)(unsafe.Add(a, uint32(jv<<(uint(h)%32))+uint32(_consts[60])))
	fr = fq ^ (sl ^ (sm ^ (sn ^ (so ^ (sp ^ (sq ^ (sr ^ ss)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fr
	st = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(R)%32))&p)+uint32(_consts[58])))
	su = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(S)%32))&p)+uint32(_consts[59])))
	sv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(T)%32))&p)+uint32(_consts[60])))
	sw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(ak)%64)))&C<<(uint(o)%32))+uint32(_consts[54])))
	sx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(al)%64)))&C<<(uint(o)%32))+uint32(_consts[55])))
	sy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(am)%64)))&C<<(uint(o)%32))+uint32(_consts[56])))
	sz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(an)%64)))<<(uint(o)%32)|Q)+uint32(_consts[57])))
	sA = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[57])))
	sB = *(*int64)(unsafe.Add(a, uint32(bD<<(uint(h)%32)&p)+uint32(_consts[57])))
	fs = st ^ (su ^ (sv ^ (sw ^ (sx ^ (sy ^ (sz ^ (sA ^ sB)))))))
	sC = *(*int64)(unsafe.Add(a, uint32(jg<<(uint(h)%32))+uint32(_consts[58])))
	sD = *(*int64)(unsafe.Add(a, uint32(jh<<(uint(h)%32))+uint32(_consts[59])))
	sE = *(*int64)(unsafe.Add(a, uint32(ji<<(uint(h)%32))+uint32(_consts[60])))
	sF = *(*int64)(unsafe.Add(a, uint32(jj<<(uint(h)%32))+uint32(_consts[54])))
	sG = *(*int64)(unsafe.Add(a, uint32(jk<<(uint(h)%32))+uint32(_consts[55])))
	sH = *(*int64)(unsafe.Add(a, uint32(jl<<(uint(h)%32))+uint32(_consts[56])))
	sI = *(*int64)(unsafe.Add(a, uint32(jm<<(uint(h)%32))+uint32(_consts[57])))
	sJ = *(*int64)(unsafe.Add(a, uint32(jn<<(uint(h)%32))+uint32(_consts[61])))
	ft = fs ^ (sC ^ (sD ^ (sE ^ (sF ^ (sG ^ (sH ^ (sI ^ sJ)))))))
	*(*int64)(unsafe.Add(a, uint32(c))) = ft
	c1 = cf + 8
	if c1 != 16464 {
		aK = fs
		aL = fi
		aM = fg
		aN = fe
		aO = fq
		aP = fo
		aQ = fm
		aR = fk
		cf = c1
		goto R
	}
	if cZ != 0 {
		goto S
	}
	sK = *(*int64)(unsafe.Add(a, uint32(x)))
	sL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = sK ^ sL ^ ft
	sM = *(*int64)(unsafe.Add(a, uint32(x)+8))
	sN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sM ^ sN ^ fj
	sO = *(*int64)(unsafe.Add(a, uint32(x)+16))
	sP = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sO ^ sP ^ fh
	sQ = *(*int64)(unsafe.Add(a, uint32(x)+24))
	sR = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sQ ^ sR ^ ff
	sS = *(*int64)(unsafe.Add(a, uint32(x)+32))
	sT = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sS ^ sT ^ fr
	sU = *(*int64)(unsafe.Add(a, uint32(x)+40))
	sV = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = sU ^ sV ^ fp
	sW = *(*int64)(unsafe.Add(a, uint32(x)+48))
	sX = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = sW ^ sX ^ fn
	sY = *(*int64)(unsafe.Add(a, uint32(x)+56))
	sZ = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = sY ^ sZ ^ fl
T:
	c8 = c0 - 1
	if c8 != 0 {
		x = x - -64
		c0 = c8
		goto O
	}
	ci = ce & 511
	c9 = 0
U:
	da = K + 1
	db = bg - 8
	if H == 0 {
		cn = da
		bQ = db
		bR = ci
		goto e
	}
	dq = da
	dr = db
	ds = c9
	dt = ci
	du = cd << (uint(cK) % 32)
	goto C
L:
	cY = aA + G
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	je = jd | int32(uint32(cd&255)>>(uint(H)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(je)
	goto M
N:
	ci = ce
	c9 = aA + 1
	goto U
P:
	eI = *(*int64)(unsafe.Add(a, uint32(x)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l0)))
	qw = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eP ^ qw
	eQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eQ ^ eO
	eR = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eR ^ eN
	eS = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eS ^ eM
	eT = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eT ^ eL
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eU ^ eK
	eV = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eV ^ eJ
	eW = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	e5 = eP
	e6 = eQ
	e7 = eR
	e8 = eS
	e9 = eT
	fa = eU
	fb = eV
	fc = eW
	fd = eW ^ eI
	goto Q
S:
	bj = -64
V:
	c2 = l0 + bj
	cg = -64
	c3 = c2 - cg
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	c4 = x + bj
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(c4-cg))))
	c5 = c + bj
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(c5-cg))))
	kl = ki ^ (kj ^ kk)
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(kl)
	ch = 65
	c6 = c2 + ch
	km = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(c4+ch))))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(c5+ch))))
	kp = km ^ (kn ^ ko)
	*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(kp)
	c7 = bj + 2
	if c7 != 0 {
		bj = c7
		goto V
	}
	goto T
r:
	dc = aA + G
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	kr = kq | int32(uint32(bz&255)>>(uint(H)%32))
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(kr)
	goto s
t:
	cm = dd
	dp = aA + 1
	goto A
v:
	fu = *(*int64)(unsafe.Add(a, uint32(y)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(y)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l0)))
	s0 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(d))) = fB ^ s0
	fC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fC ^ fA
	fD = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fD ^ fz
	fE = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fE ^ fy
	fF = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = fF ^ fx
	fG = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fG ^ fw
	fH = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fH ^ fv
	fI = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	fR = fB
	fS = fC
	fT = fD
	fU = fE
	fV = fF
	fW = fG
	fX = fH
	fY = fI
	fZ = fI ^ fu
	goto w
y:
	bk = -64
W:
	dh = l0 + bk
	ck = -64
	di = dh - ck
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	dj = y + bk
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(dj-ck))))
	dk = d + bk
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(dk-ck))))
	ly = lv ^ (lw ^ lx)
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(ly)
	cl = 65
	dl = dh + cl
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(dj+cl))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(dk+cl))))
	lC = lz ^ (lA ^ lB)
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(lC)
	dm = bk + 2
	if dm != 0 {
		bk = dm
		goto W
	}
	goto z
B:
	cn = K
	bQ = 0
	bR = cm
	goto e
d:
	dJ = int32(uint32(aB) >> 3)
	ct = 512 - aB
	if uint32(ct) <= uint32(J) {
		goto X
	}
	dU = int32(uint32(J) >> 3)
	if dU != 0 {
		goto Y
	}
Z:
	dV = I
	cy = J + aB
	cz = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = cy
	if cz != 0 {
		bl = dV
		bm = cz
		bn = cy
		I = bl
		J = bm
		aB = bn
		goto c
	}
	goto b
j:
	gg = *(*int64)(unsafe.Add(a, uint32(z)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l0)))
	vu = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gn ^ vu
	gp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gp ^ gm
	gq = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gq ^ gl
	gr = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gr ^ gk
	gs = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gs ^ gj
	gt = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gt ^ gi
	gu = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gu ^ gh
	gv = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	gE = gn
	gF = gp
	gG = gq
	gH = gr
	gI = gs
	gJ = gt
	gK = gu
	gL = gv
	gM = gv ^ gg
	goto k
m:
	bo = -64
ab:
	dB = l0 + bo
	cr = -64
	dC = dB - cr
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	dD = z + bo
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(dD-cr))))
	dE = e + bo
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(dE-cr))))
	mM = mJ ^ (mK ^ mL)
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(mM)
	cs = 65
	dF = dB + cs
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(dD+cs))))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(dE+cs))))
	mQ = mN ^ (mO ^ mP)
	*(*uint8)(unsafe.Add(a, uint32(dF))) = uint8(mQ)
	dG = bo + 2
	if dG != 0 {
		bo = dG
		goto ab
	}
	goto n
X:
	cu = int32(uint32(ct) >> 3)
	if cu != 0 {
		goto ac
	}
ad:
	mR = m.G0
	f = mR + -64
	dK = bS & 7
	A = bS
	dL = 1
ae:
	if dK != 0 {
		goto af
	}
	hi = *(*int64)(unsafe.Add(a, uint32(l0)))
	xZ = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f))) = hi ^ xZ
	hj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	x0 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hj ^ x0
	hk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	x1 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hk ^ x1
	hl = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	x2 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hl ^ x2
	hm = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	x3 = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hm ^ x3
	hn = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	x4 = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = hn ^ x4
	ho = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	x5 = *(*int64)(unsafe.Add(a, uint32(A)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ho ^ x5
	hp = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	x6 = *(*int64)(unsafe.Add(a, uint32(A)+56))
	hq = hi
	hr = hj
	hs = hk
	ht = hl
	hu = hm
	hv = hn
	hw = ho
	hx = hp
	hy = hp ^ x6
ag:
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = hy
	a8 = hq
	a9 = hr
	ba = hs
	bb = ht
	bc = hu
	bd = hv
	be = hw
	bf = hx
	cv = 16384
ah:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+57)))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+61)))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+47)))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+62)))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+55)))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+33)))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(f)+63)))
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+58)))
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+51)))
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+37)))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+30)))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+59)))
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+45)))
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	aw = 29
	F = 2040
	u = 3
	x7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[54])))
	ax = 37
	x8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[55])))
	ay = 45
	x9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[56])))
	az = 53
	ac = 56
	ya = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[57])))
	b1 = base.I32_wrap_i64(bb)
	k = 6
	v = 16320
	yb = *(*int64)(unsafe.Add(a, uint32(b1<<(uint(k)%32)&v)+uint32(_consts[57])))
	b2 = base.I32_wrap_i64(ba)
	ad = 2
	yc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(ad)%32))&v)+uint32(_consts[58])))
	b3 = base.I32_wrap_i64(a9)
	ae = 10
	yd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(ae)%32))&v)+uint32(_consts[59])))
	b4 = base.I32_wrap_i64(a8)
	af = 18
	ye = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(af)%32))&v)+uint32(_consts[60])))
	hz = x7 ^ (x8 ^ (x9 ^ (ya ^ (yb ^ (yc ^ (yd ^ ye))))))
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	yf = *(*int64)(unsafe.Add(a, uint32(nM<<(uint(k)%32))+uint32(_consts[54])))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+53)))
	yg = *(*int64)(unsafe.Add(a, uint32(nN<<(uint(k)%32))+uint32(_consts[55])))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+46)))
	yh = *(*int64)(unsafe.Add(a, uint32(nO<<(uint(k)%32))+uint32(_consts[56])))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+39)))
	yi = *(*int64)(unsafe.Add(a, uint32(nP<<(uint(k)%32))+uint32(_consts[61])))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	yj = *(*int64)(unsafe.Add(a, uint32(nQ<<(uint(k)%32))+uint32(_consts[57])))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	yk = *(*int64)(unsafe.Add(a, uint32(nR<<(uint(k)%32))+uint32(_consts[58])))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	yl = *(*int64)(unsafe.Add(a, uint32(nS<<(uint(k)%32))+uint32(_consts[60])))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	ym = *(*int64)(unsafe.Add(a, uint32(nT<<(uint(k)%32))+uint32(_consts[59])))
	hA = hz ^ (yf ^ (yg ^ (yh ^ (yi ^ (yj ^ (yk ^ (yl ^ ym)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hA
	yn = *(*int64)(unsafe.Add(a, uint32(nE<<(uint(k)%32))+uint32(_consts[60])))
	yo = *(*int64)(unsafe.Add(a, uint32(nF<<(uint(k)%32))+uint32(_consts[54])))
	yp = *(*int64)(unsafe.Add(a, uint32(nG<<(uint(k)%32))+uint32(_consts[55])))
	yq = *(*int64)(unsafe.Add(a, uint32(nH<<(uint(k)%32))+uint32(_consts[56])))
	yr = *(*int64)(unsafe.Add(a, uint32(nI<<(uint(k)%32))+uint32(_consts[61])))
	ys = *(*int64)(unsafe.Add(a, uint32(nJ<<(uint(k)%32))+uint32(_consts[57])))
	yt = *(*int64)(unsafe.Add(a, uint32(nK<<(uint(k)%32))+uint32(_consts[59])))
	yu = *(*int64)(unsafe.Add(a, uint32(nL<<(uint(k)%32))+uint32(_consts[58])))
	b5 = base.I32_wrap_i64(bf)
	yv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(af)%32))&v)+uint32(_consts[60])))
	yw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[54])))
	yx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[55])))
	yy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[56])))
	yz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[57])))
	yA = *(*int64)(unsafe.Add(a, uint32(b2<<(uint(k)%32)&v)+uint32(_consts[57])))
	yB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(ad)%32))&v)+uint32(_consts[58])))
	yC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(ae)%32))&v)+uint32(_consts[59])))
	hB = yv ^ (yw ^ (yx ^ (yy ^ (yz ^ (yA ^ (yB ^ yC))))))
	hC = yn ^ (yo ^ (yp ^ (yq ^ (yr ^ (ys ^ (yt ^ yu)))))) ^ hB
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hC
	yD = *(*int64)(unsafe.Add(a, uint32(nw<<(uint(k)%32))+uint32(_consts[59])))
	yE = *(*int64)(unsafe.Add(a, uint32(nx<<(uint(k)%32))+uint32(_consts[60])))
	yF = *(*int64)(unsafe.Add(a, uint32(ny<<(uint(k)%32))+uint32(_consts[54])))
	yG = *(*int64)(unsafe.Add(a, uint32(nz<<(uint(k)%32))+uint32(_consts[55])))
	yH = *(*int64)(unsafe.Add(a, uint32(nA<<(uint(k)%32))+uint32(_consts[56])))
	yI = *(*int64)(unsafe.Add(a, uint32(nB<<(uint(k)%32))+uint32(_consts[61])))
	yJ = *(*int64)(unsafe.Add(a, uint32(nC<<(uint(k)%32))+uint32(_consts[58])))
	yK = *(*int64)(unsafe.Add(a, uint32(nD<<(uint(k)%32))+uint32(_consts[57])))
	yL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(ae)%32))&v)+uint32(_consts[59])))
	b6 = base.I32_wrap_i64(be)
	yM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(af)%32))&v)+uint32(_consts[60])))
	yN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[54])))
	yO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[55])))
	yP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[56])))
	yQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[57])))
	yR = *(*int64)(unsafe.Add(a, uint32(b3<<(uint(k)%32)&v)+uint32(_consts[57])))
	yS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(ad)%32))&v)+uint32(_consts[58])))
	hD = yL ^ (yM ^ (yN ^ (yO ^ (yP ^ (yQ ^ (yR ^ yS))))))
	hE = yD ^ (yE ^ (yF ^ (yG ^ (yH ^ (yI ^ (yJ ^ yK)))))) ^ hD
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hE
	yT = *(*int64)(unsafe.Add(a, uint32(no<<(uint(k)%32))+uint32(_consts[57])))
	yU = *(*int64)(unsafe.Add(a, uint32(np<<(uint(k)%32))+uint32(_consts[58])))
	yV = *(*int64)(unsafe.Add(a, uint32(nq<<(uint(k)%32))+uint32(_consts[59])))
	yW = *(*int64)(unsafe.Add(a, uint32(nr<<(uint(k)%32))+uint32(_consts[60])))
	yX = *(*int64)(unsafe.Add(a, uint32(ns<<(uint(k)%32))+uint32(_consts[54])))
	yY = *(*int64)(unsafe.Add(a, uint32(nt<<(uint(k)%32))+uint32(_consts[55])))
	yZ = *(*int64)(unsafe.Add(a, uint32(nu<<(uint(k)%32))+uint32(_consts[61])))
	y0 = *(*int64)(unsafe.Add(a, uint32(nv<<(uint(k)%32))+uint32(_consts[56])))
	y1 = *(*int64)(unsafe.Add(a, uint32(b5<<(uint(k)%32)&v)+uint32(_consts[57])))
	y2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(ad)%32))&v)+uint32(_consts[58])))
	b7 = base.I32_wrap_i64(bd)
	y3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(ae)%32))&v)+uint32(_consts[59])))
	b8 = base.I32_wrap_i64(bc)
	y4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(af)%32))&v)+uint32(_consts[60])))
	y5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[54])))
	y6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[55])))
	y7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[56])))
	y8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[57])))
	hF = y1 ^ (y2 ^ (y3 ^ (y4 ^ (y5 ^ (y6 ^ (y7 ^ y8))))))
	hG = yT ^ (yU ^ (yV ^ (yW ^ (yX ^ (yY ^ (yZ ^ y0)))))) ^ hF
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = hG
	y9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[57])))
	za = *(*int64)(unsafe.Add(a, uint32(b6<<(uint(k)%32)&v)+uint32(_consts[57])))
	zb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(ad)%32))&v)+uint32(_consts[58])))
	zc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(ae)%32))&v)+uint32(_consts[59])))
	zd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(af)%32))&v)+uint32(_consts[60])))
	ze = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[54])))
	zf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[55])))
	zg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[56])))
	hH = y9 ^ (za ^ (zb ^ (zc ^ (zd ^ (ze ^ (zf ^ zg))))))
	zh = *(*int64)(unsafe.Add(a, uint32(ng<<(uint(k)%32))+uint32(_consts[61])))
	zi = *(*int64)(unsafe.Add(a, uint32(nh<<(uint(k)%32))+uint32(_consts[57])))
	zj = *(*int64)(unsafe.Add(a, uint32(ni<<(uint(k)%32))+uint32(_consts[58])))
	zk = *(*int64)(unsafe.Add(a, uint32(nj<<(uint(k)%32))+uint32(_consts[59])))
	zl = *(*int64)(unsafe.Add(a, uint32(nk<<(uint(k)%32))+uint32(_consts[60])))
	zm = *(*int64)(unsafe.Add(a, uint32(nl<<(uint(k)%32))+uint32(_consts[54])))
	zn = *(*int64)(unsafe.Add(a, uint32(nm<<(uint(k)%32))+uint32(_consts[56])))
	zo = *(*int64)(unsafe.Add(a, uint32(nn<<(uint(k)%32))+uint32(_consts[55])))
	hI = hH ^ (zh ^ (zi ^ (zj ^ (zk ^ (zl ^ (zm ^ (zn ^ zo)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = hI
	zp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[56])))
	zq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[57])))
	zr = *(*int64)(unsafe.Add(a, uint32(b7<<(uint(k)%32)&v)+uint32(_consts[57])))
	zs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(ad)%32))&v)+uint32(_consts[58])))
	zt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(ae)%32))&v)+uint32(_consts[59])))
	zu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(af)%32))&v)+uint32(_consts[60])))
	zv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[54])))
	zw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[55])))
	hJ = zp ^ (zq ^ (zr ^ (zs ^ (zt ^ (zu ^ (zv ^ zw))))))
	zx = *(*int64)(unsafe.Add(a, uint32(m8<<(uint(k)%32))+uint32(_consts[56])))
	zy = *(*int64)(unsafe.Add(a, uint32(m9<<(uint(k)%32))+uint32(_consts[61])))
	zz = *(*int64)(unsafe.Add(a, uint32(na<<(uint(k)%32))+uint32(_consts[57])))
	zA = *(*int64)(unsafe.Add(a, uint32(nb<<(uint(k)%32))+uint32(_consts[58])))
	zB = *(*int64)(unsafe.Add(a, uint32(nc<<(uint(k)%32))+uint32(_consts[59])))
	zC = *(*int64)(unsafe.Add(a, uint32(nd<<(uint(k)%32))+uint32(_consts[60])))
	zD = *(*int64)(unsafe.Add(a, uint32(ne<<(uint(k)%32))+uint32(_consts[55])))
	zE = *(*int64)(unsafe.Add(a, uint32(nf<<(uint(k)%32))+uint32(_consts[54])))
	hK = hJ ^ (zx ^ (zy ^ (zz ^ (zA ^ (zB ^ (zC ^ (zD ^ zE)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = hK
	zF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[55])))
	zG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[56])))
	zH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[57])))
	zI = *(*int64)(unsafe.Add(a, uint32(b8<<(uint(k)%32)&v)+uint32(_consts[57])))
	zJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(ad)%32))&v)+uint32(_consts[58])))
	zK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(ae)%32))&v)+uint32(_consts[59])))
	zL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(af)%32))&v)+uint32(_consts[60])))
	zM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[54])))
	hL = zF ^ (zG ^ (zH ^ (zI ^ (zJ ^ (zK ^ (zL ^ zM))))))
	zN = *(*int64)(unsafe.Add(a, uint32(m0<<(uint(k)%32))+uint32(_consts[55])))
	zO = *(*int64)(unsafe.Add(a, uint32(m1<<(uint(k)%32))+uint32(_consts[56])))
	zP = *(*int64)(unsafe.Add(a, uint32(m2<<(uint(k)%32))+uint32(_consts[61])))
	zQ = *(*int64)(unsafe.Add(a, uint32(m3<<(uint(k)%32))+uint32(_consts[57])))
	zR = *(*int64)(unsafe.Add(a, uint32(m4<<(uint(k)%32))+uint32(_consts[58])))
	zS = *(*int64)(unsafe.Add(a, uint32(m5<<(uint(k)%32))+uint32(_consts[59])))
	zT = *(*int64)(unsafe.Add(a, uint32(m6<<(uint(k)%32))+uint32(_consts[54])))
	zU = *(*int64)(unsafe.Add(a, uint32(m7<<(uint(k)%32))+uint32(_consts[60])))
	hM = hL ^ (zN ^ (zO ^ (zP ^ (zQ ^ (zR ^ (zS ^ (zT ^ zU)))))))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hM
	zV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(ad)%32))&v)+uint32(_consts[58])))
	zW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(ae)%32))&v)+uint32(_consts[59])))
	zX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(af)%32))&v)+uint32(_consts[60])))
	zY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(aw)%64)))&F<<(uint(u)%32))+uint32(_consts[54])))
	zZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(ax)%64)))&F<<(uint(u)%32))+uint32(_consts[55])))
	z0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(ay)%64)))&F<<(uint(u)%32))+uint32(_consts[56])))
	z1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(az)%64)))<<(uint(u)%32)|ac)+uint32(_consts[57])))
	z2 = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[57])))
	z3 = *(*int64)(unsafe.Add(a, uint32(b4<<(uint(k)%32)&v)+uint32(_consts[57])))
	hN = zV ^ (zW ^ (zX ^ (zY ^ (zZ ^ (z0 ^ (z1 ^ (z2 ^ z3)))))))
	z4 = *(*int64)(unsafe.Add(a, uint32(mS<<(uint(k)%32))+uint32(_consts[58])))
	z5 = *(*int64)(unsafe.Add(a, uint32(mT<<(uint(k)%32))+uint32(_consts[59])))
	z6 = *(*int64)(unsafe.Add(a, uint32(mU<<(uint(k)%32))+uint32(_consts[60])))
	z7 = *(*int64)(unsafe.Add(a, uint32(mV<<(uint(k)%32))+uint32(_consts[54])))
	z8 = *(*int64)(unsafe.Add(a, uint32(mW<<(uint(k)%32))+uint32(_consts[55])))
	z9 = *(*int64)(unsafe.Add(a, uint32(mX<<(uint(k)%32))+uint32(_consts[56])))
	Aa = *(*int64)(unsafe.Add(a, uint32(mY<<(uint(k)%32))+uint32(_consts[57])))
	Ab = *(*int64)(unsafe.Add(a, uint32(mZ<<(uint(k)%32))+uint32(_consts[61])))
	hO = hN ^ (z4 ^ (z5 ^ (z6 ^ (z7 ^ (z8 ^ (z9 ^ (Aa ^ Ab)))))))
	*(*int64)(unsafe.Add(a, uint32(f))) = hO
	dM = cv + 8
	if dM != 16464 {
		a8 = hN
		a9 = hD
		ba = hB
		bb = hz
		bc = hL
		bd = hJ
		be = hH
		bf = hF
		cv = dM
		goto ah
	}
	if dK != 0 {
		goto ai
	}
	Ac = *(*int64)(unsafe.Add(a, uint32(A)))
	Ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ac ^ Ad ^ hO
	Ae = *(*int64)(unsafe.Add(a, uint32(A)+8))
	Af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ae ^ Af ^ hE
	Ag = *(*int64)(unsafe.Add(a, uint32(A)+16))
	Ah = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Ag ^ Ah ^ hC
	Ai = *(*int64)(unsafe.Add(a, uint32(A)+24))
	Aj = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Ai ^ Aj ^ hA
	Ak = *(*int64)(unsafe.Add(a, uint32(A)+32))
	Al = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ak ^ Al ^ hM
	Am = *(*int64)(unsafe.Add(a, uint32(A)+40))
	An = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Am ^ An ^ hK
	Ao = *(*int64)(unsafe.Add(a, uint32(A)+48))
	Ap = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Ao ^ Ap ^ hI
	Aq = *(*int64)(unsafe.Add(a, uint32(A)+56))
	Ar = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = Aq ^ Ar ^ hG
aj:
	dT = dL - 1
	if dT != 0 {
		A = A - -64
		dL = dT
		goto ae
	}
	dV = I + cu
	cy = 0
	cz = J - ct
	goto aa
ac:
	base.MemoryCopy(m, dJ+bS, I, cu)
	goto ad
af:
	g3 = *(*int64)(unsafe.Add(a, uint32(A)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(A)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l0)))
	xY = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ha ^ xY
	hb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hb ^ g9
	hc = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hc ^ g8
	hd = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hd ^ g7
	he = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = he ^ g6
	hf = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = hf ^ g5
	hg = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = hg ^ g4
	hh = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	hq = ha
	hr = hb
	hs = hc
	ht = hd
	hu = he
	hv = hf
	hw = hg
	hx = hh
	hy = hh ^ g3
	goto ag
ai:
	bp = -64
ak:
	dN = l0 + bp
	cw = -64
	dO = dN - cw
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	dP = A + bp
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(dP-cw))))
	dQ = f + bp
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(dQ-cw))))
	nX = nU ^ (nV ^ nW)
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(nX)
	cx = 65
	dR = dN + cx
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(dP+cx))))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+cx))))
	n1 = nY ^ (nZ ^ n0)
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(n1)
	dS = bp + 2
	if dS != 0 {
		bp = dS
		goto ak
	}
	goto aj
Y:
	base.MemoryCopy(m, dJ+bS, I, dU)
	goto Z
}
func Fn20505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, ab, ac, A, ad, ae, af, h, E, i, F, j, c, ag, G int32
	var B, ah, k, l, n, H, I, ai, J, K, L, aj, o, N, p, d int32
	var ak, O, C, al, q, r, s, P, Q, am, R, S, T, an, t, u int32
	var U, v, e, ao, V, D, ap, w, x, y, W, X, aq, Y, Z, aa int32
	var ar, z int32
	var f int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = Fn20629(m, l0, l1, 1, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if A != 0 {
		goto h
	}
	Fn20386(m, g, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return 0
e:
	i = E*48 + h - 40
	if l3 == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	if F == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c = Fn19943(m, g, base.I64_extend_i32_u(j)+1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if j != 0 {
		goto i
	}
j:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(j+c))) = uint8(G)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(B)+uint32(_consts[62]))))
	if G <= ah {
		goto b
	}
	if B == 91 {
		goto k
	}
	k = B
l:
	l = c
	n = 1
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n+c))))
	if k == H {
		goto n
	}
	J = n
	K = H
o:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(K)
	L = 1
	l = l + L
	n = J + L
	goto m
p:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	h = b
	E = 1
	goto e
g:
	b = Fn19943(m, g, 56)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if b != 0 {
		goto p
	}
	return 0
a:
	return 0
h:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	h = A
	E = ae
	goto e
f:
	u = 0
	if l2 == u {
		z = u
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U == 0 {
		z = u
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = Fn19943(m, g, base.I64_extend_i32_u(v)+1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if e == 0 {
		z = u
		goto c
	}
	if v != 0 {
		goto q
	}
r:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(v+e))) = uint8(V)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(D)+uint32(_consts[62]))))
	if ap < V {
		goto s
	}
t:
	z = e
c:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	return h
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	o = 0
	if l2 == o {
		t = o
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N == 0 {
		t = o
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = Fn19943(m, g, base.I64_extend_i32_u(p)+1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if d == 0 {
		t = o
		goto d
	}
	if p != 0 {
		goto u
	}
v:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(p+d))) = uint8(O)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[62]))))
	if al < O {
		goto w
	}
x:
	t = d
d:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = t
	return h
i:
	base.MemoryCopy(m, c, F, j)
	goto j
k:
	k = 93
	goto l
y:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aj)
	goto b
n:
	I = n + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+I))))
	if ai != k {
		goto y
	}
	J = I
	K = k
	goto o
u:
	base.MemoryCopy(m, d, N, p)
	goto v
w:
	if C == 91 {
		goto z
	}
	q = C
A:
	r = d
	s = 1
B:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s+d))))
	if q == P {
		goto C
	}
	R = s
	S = P
D:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(S)
	T = 1
	r = r + T
	s = R + T
	goto B
z:
	q = 93
	goto A
E:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(an)
	goto x
C:
	Q = s + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d+Q))))
	if am != q {
		goto E
	}
	R = Q
	S = q
	goto D
q:
	base.MemoryCopy(m, e, U, v)
	goto r
s:
	if D == 91 {
		goto F
	}
	w = D
G:
	x = e
	y = 1
H:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y+e))))
	if w == W {
		goto I
	}
	Y = y
	Z = W
J:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Z)
	aa = 1
	x = x + aa
	y = Y + aa
	goto H
F:
	w = 93
	goto G
K:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ar)
	goto t
I:
	X = y + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e+X))))
	if aq != w {
		goto K
	}
	Y = X
	Z = w
	goto J
}
func Fn20640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	S = 9106687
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
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[63]))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[63]))))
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
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[63]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[63]))))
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
	S = 9105740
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
	Fn19984(m, l0, 8548377, i)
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
func Fn20645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn20683(m, l0, l1, l3, l4)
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
	Y = Fn20127(m, l0, 137, l2, l4, 0)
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
	Fn20705(m, i, l1, c, l4)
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
	Fn19984(m, i, 9279893, j)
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
	au = Fn20127(m, l0, g, l2, f, l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn20656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, aR, e, aS, aT, aU, N, i, f, j, O, P, c, Q, R, k int32
	var l, S, T, U, V, W, X, Y, n, w, Z, aa, x, ab, ac, ad int32
	var y, ae, o, af, z, p, A, ag, ah, B, ai, aj, ak, C, al, aV int32
	var aW, am, an, ao, ap, aq, ar, as, q, aX, aY, D, E, F, at, aZ int32
	var a0, au, av, G, aw, g, H, ax, a1, a2, I, r, ay, az, aA, d int32
	var aB, aC, s, t, aD, aE, aF, aG, aH, aI, aJ, u, J, aK, aL, K int32
	var aM, aN, aO, L, aP, h, aQ, v int32
	_ = a1
	b = 0
	aR = m.G0
	e = aR - 16
	m.G0 = e
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+33)))
	if aT&64 == b {
		v = b
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if aU != 0 {
		v = b
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if N != 0 {
		goto f
	}
	z = b
g:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ag != 0 {
		goto h
	}
	C = b
i:
	al = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if al != 0 {
		goto j
	}
	an = p + 60
	ao = p - -64
k:
	ap = 25704900
	aq = *(*int32)(unsafe.Add(a, uint32(an)))
	if aq == 0 {
		G = ap
		goto b
	}
	ar = ao
	as = aq
l:
	q = *(*int32)(unsafe.Add(a, uint32(ar)))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if C != aX {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	D = aY
	E = A
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if F == at {
		goto n
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[63]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[63]))))
	if aZ != a0 {
		goto d
	}
o:
	au = 1
	D = D + au
	E = E + au
	goto m
a:
	m.G0 = e + 16
	return v
f:
	i = b
	f = N
p:
	j = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if j <= 0 {
		o = i
		goto e
	}
	O = j & 3
	P = 0
	if 4 <= uint32(j) {
		goto q
	}
	Z = P
	aa = i
r:
	x = f + Z<<3 + 36
	ab = O
	ac = aa
s:
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 31 < ad {
		goto t
	}
	y = int32(int64(int32(1)<<(uint(ad)%32)) | int64(ac))
u:
	ae = ab - 1
	if ae != 0 {
		x = x + 8
		ab = ae
		ac = y
		goto s
	}
	o = y
e:
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if af != 0 {
		i = o
		f = af
		goto p
	}
	z = o
	goto g
q:
	c = f + 60
	Q = P
	R = i
v:
	k = -1
	l = 1
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c-8)))
	U = *(*int32)(unsafe.Add(a, uint32(c-16)))
	V = *(*int32)(unsafe.Add(a, uint32(c-24)))
	if 31 < V {
		goto w
	}
	W = int32(int64(l<<(uint(V)%32)) | int64(R))
x:
	if 31 < U {
		goto y
	}
	X = int32(int64(l<<(uint(U)%32)) | int64(W))
z:
	if 31 < T {
		goto A
	}
	Y = int32(int64(l<<(uint(T)%32)) | int64(X))
B:
	if 31 < S {
		goto C
	}
	n = int32(int64(l<<(uint(S)%32)) | int64(Y))
D:
	w = Q + 4
	if j&2147483644 != w {
		c = c + 32
		Q = w
		R = n
		goto v
	}
	if O == 0 {
		o = n
		goto e
	}
	Z = w
	aa = n
	goto r
w:
	W = k
	goto x
y:
	X = k
	goto z
A:
	Y = k
	goto B
C:
	n = k
	goto D
t:
	y = -1
	goto u
h:
	ah = ag
	B = A + 1
	ai = b
E:
	aj = (ai + ah&223) * -1640531535
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ak != 0 {
		ah = ak
		B = B + 1
		ai = aj
		goto E
	}
	C = aj
	goto i
j:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+56))
	aW = base.I32_rem_u_s(C, aV)
	am = al + aW<<3
	an = am
	ao = am + 4
	goto k
b:
	aw = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aw == 0 {
		v = z
		goto a
	}
	g = z
	H = aw
F:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	a1 = Fn20687(m, l0, l1, H, e+12, ax)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I == 0 {
		h = g
		goto c
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(I)+50)))
	if r == 0 {
		h = g
		goto c
	}
	ay = r & 3
	az = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aA = 0
	if 4 <= uint32(r) {
		goto H
	}
	aK = aA
	aL = g
I:
	K = az + aK<<1
	aM = ay
	aN = aL
J:
	aO = int32(*(*int16)(unsafe.Add(a, uint32(K))))
	if 31 < aO {
		goto K
	}
	L = int32(int64(int32(1)<<(uint(aO)%32)) | int64(aN))
L:
	aP = aM - 1
	if aP != 0 {
		K = K + 2
		aM = aP
		aN = L
		goto J
	}
	h = L
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aQ != 0 {
		g = h
		H = aQ
		goto F
	}
	v = h
	goto a
M:
	G = ap
	goto b
d:
	av = as - 1
	if av != 0 {
		ar = q
		as = av
		goto l
	}
	goto M
n:
	if F != 0 {
		goto o
	}
	G = q
	goto b
G:
	return 0
H:
	d = az
	aB = aA
	aC = g
N:
	s = -1
	t = 1
	aD = int32(*(*int16)(unsafe.Add(a, uint32(d+6))))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(d+4))))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(d+2))))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	if 31 < aG {
		goto O
	}
	aH = int32(int64(t<<(uint(aG)%32)) | int64(aC))
P:
	if 31 < aF {
		goto Q
	}
	aI = int32(int64(t<<(uint(aF)%32)) | int64(aH))
R:
	if 31 < aE {
		goto S
	}
	aJ = int32(int64(t<<(uint(aE)%32)) | int64(aI))
T:
	if 31 < aD {
		goto U
	}
	u = int32(int64(t<<(uint(aD)%32)) | int64(aJ))
V:
	J = aB + 4
	if r&65532 != J {
		d = d + 8
		aB = J
		aC = u
		goto N
	}
	if ay == 0 {
		h = u
		goto c
	}
	aK = J
	aL = u
	goto I
O:
	aH = s
	goto P
Q:
	aI = s
	goto R
S:
	aJ = s
	goto T
U:
	u = s
	goto V
K:
	L = -1
	goto L
}
func Fn20788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, t, D, E, F, G, H, I, J, b, K, e, c, L, j, l int32
	var n, N, u, O, P, Q, v, R, S, w, o, T, U, V, W, f int32
	var x, X, Y, Z, y, d, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, z, at, p, g, au, av, aw int32
	var ax, h, A, q, ay, az, aA, aB, i, r, aC, B, aD, aE, aF, k int32
	var C int32
	_, _, _, _, _, _ = U, al, an, av, az, aD
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == s {
		goto e
	}
	b = t
f:
	if l1 != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aC <= r {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r + 1
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = aF + r*20
	C = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l4
	*(*int64)(unsafe.Add(a, uint32(k))) = 9
	return
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+80)))
	if F&8 != 0 {
		goto c
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	H = G | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(H)
c:
	I = Fn20115(m, l0)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		b = I
		goto f
	}
a:
	return
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn20634(m, K, e, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e <= 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	j = l1 + 8
	l = c + 20
	n = s
i:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	u = Fn20153(m, l0, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	v = Q
k:
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	*(*uint8)(unsafe.Add(a, uint32(R+n))) = uint8(S)
	w = n + 1
	if e != w {
		j = j + 16
		l = l + 4
		n = w
		goto i
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if T <= o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = W + o*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = 92
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if X != 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	z = ar + as*20
	*(*int32)(unsafe.Add(a, uint32(z-4))) = c
	at = 247
	*(*uint8)(unsafe.Add(a, uint32(z-19))) = uint8(at)
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = p + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if au <= p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = ax + p*20
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h))) = 14
p:
	A = e - 1
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay <= q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q + 1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = aB + q*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(i))) = 82
	return
j:
	v = u
	goto k
l:
	U = Fn20127(m, b, 92, l3, l2, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto m
n:
	if c == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+528))
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	y = Z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(aa) <= uint32(c) {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(ab) <= uint32(c) {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if !(uint32(c) < uint32(ad)) {
		ae = *(*int32)(unsafe.Add(a, uint32(d)+336))
		*(*int32)(unsafe.Add(a, uint32(c))) = ae
		*(*int32)(unsafe.Add(a, uint32(d)+336)) = c
		goto b
	}
r:
	af = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if af != 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, _consts[64]))
	if ah != 0 {
		goto u
	}
v:
	ap = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[ap].(func(*base.Module, int32))(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
s:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
	goto b
t:
	Fn19923(m, d, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
u:
	ai = *(*int32)(unsafe.Add(a, _consts[66]))
	aj = m.T0[ai].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 25704416
	am = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = am - aj
	an = 25704452
	ao = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = ao - 1
	goto v
o:
	av = Fn20127(m, b, 14, g, l4, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto p
q:
	az = Fn20127(m, b, 82, l2, l3, A)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return
h:
	B = 0
	aD = Fn20127(m, b, 9, B, l4, B)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	return
}
func Fn21121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = Fn19928(m)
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
	T = *(*int32)(unsafe.Add(a, _consts[64]))
	if T != 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, _consts[69]))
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[70]))))
	if u == E {
		goto o
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[63]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[63]))))
	if aj == ak {
		goto h
	}
	n = 0
p:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n+t))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[71]))))
	if v == F {
		goto q
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[63]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[63]))))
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
	ap = *(*int32)(unsafe.Add(a, _consts[64]))
	if ap != 0 {
		goto t
	}
u:
	ax = *(*int32)(unsafe.Add(a, _consts[65]))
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
	U = *(*int32)(unsafe.Add(a, _consts[72]))
	B = m.T0[U].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(W) <= 7 {
		goto v
	}
w:
	K = *(*int64)(unsafe.Add(a, _consts[74]))
	if K <= 0 {
		goto e
	}
	L = base.I64_extend_i32_s(B)
	N = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
	if K-L <= N {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
e:
	X = *(*int32)(unsafe.Add(a, _consts[69]))
	j = m.T0[X].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if j == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, _consts[66]))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[67]))
	q = aa + ac
	*(*int32)(unsafe.Add(a, _consts[67])) = q
	ad = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(ad) < uint32(q) {
		goto z
	}
A:
	ae = 25704452
	af = *(*int32)(unsafe.Add(a, _consts[68]))
	r = af + 1
	*(*int32)(unsafe.Add(a, _consts[68])) = r
	ag = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(r) <= uint32(ag) {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = r
	c = j
	goto f
v:
	*(*int32)(unsafe.Add(a, _consts[73])) = 8
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[75])) = 1
	O = *(*int64)(unsafe.Add(a, _consts[78]))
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
	*(*int32)(unsafe.Add(a, _consts[76])) = q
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
	aq = *(*int32)(unsafe.Add(a, _consts[66]))
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 25704416
	au = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = au - ar
	av = 25704452
	aw = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = aw - 1
	goto u
}
func Fn21134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, E, F, G, H, p, I, J, K, f, L, N, O, P, Q, h int32
	var R, S, T, i, U, V, q, W, r, X, Y, s, Z, aa, j, t int32
	var ab, ac, u, ad, k, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, b, c, g, e, l, az int32
	var aA, aB, v, aC, aD, aE, aF, w, x, aG, aH, n, o, y int32
	var z, A, B, C, d int64
	_, _, _, _, _ = S, ai, ak, as, au
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D == 0 {
		goto h
	}
	if l1 == 0 {
		goto f
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < aa {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != 0 {
		goto l
	}
m:
	ao = *(*int32)(unsafe.Add(a, _consts[64]))
	if ao != 0 {
		goto n
	}
o:
	aw = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[aw].(func(*base.Module, int32))(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	Fn21125(m, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	return 0
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g <= 0 {
		n = g
		goto g
	}
	e = c + 8
	l = *(*int32)(unsafe.Add(a, uint32(e+g<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if az == 0 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aE != 0 {
		n = g
		goto g
	}
	Fn21125(m, l)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w - x
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aG+w<<2-8))) = l2
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	n = aH - x
g:
	o = n
	y = l2
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o + 1
	*(*int32)(unsafe.Add(a, uint32(c+o<<2+12))) = y
	return c
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	c = b
	goto b
h:
	if l1 == 0 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r&7 != 0 {
		goto s
	}
	X = Fn19928(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	goto i
r:
	E = Fn19928(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[64]))
	if G != 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, _consts[69]))
	q = m.T0[V].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if q != 0 {
		b = q
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	goto f
a:
	return 0
v:
	H = *(*int32)(unsafe.Add(a, _consts[72]))
	p = m.T0[H].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(J) <= 47 {
		goto w
	}
x:
	z = *(*int64)(unsafe.Add(a, _consts[74]))
	if z <= 0 {
		goto e
	}
	A = base.I64_extend_i32_s(p)
	B = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
	if z-A <= B {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
e:
	K = *(*int32)(unsafe.Add(a, _consts[69]))
	f = m.T0[K].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[66]))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[67]))
	h = O + Q
	*(*int32)(unsafe.Add(a, _consts[67])) = h
	R = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(R) < uint32(h) {
		goto z
	}
A:
	S = 25704452
	T = *(*int32)(unsafe.Add(a, _consts[68]))
	i = T + 1
	*(*int32)(unsafe.Add(a, _consts[68])) = i
	U = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(i) <= uint32(U) {
		b = f
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = i
	b = f
	goto c
w:
	*(*int32)(unsafe.Add(a, _consts[73])) = 48
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[75])) = 1
	C = *(*int64)(unsafe.Add(a, _consts[78]))
	if C == 0 {
		goto e
	}
	if B < C-A {
		goto e
	}
	goto d
z:
	*(*int32)(unsafe.Add(a, _consts[76])) = h
	goto A
s:
	c = l1
	goto b
t:
	s = Fn19932(m, l1, base.I64_extend_i32_u(r<<2+48))
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if s != 0 {
		c = s
		goto b
	}
	goto u
j:
	j = l1 + 12
	t = 0
B:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn21125(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = t + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u < ad {
		j = j + 4
		t = u
		goto B
	}
	goto k
l:
	ae = *(*int32)(unsafe.Add(a, _consts[64]))
	if ae != 0 {
		goto C
	}
D:
	am = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[am].(func(*base.Module, int32))(m, k)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto m
C:
	af = *(*int32)(unsafe.Add(a, _consts[66]))
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 25704416
	aj = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = aj - ag
	ak = 25704452
	al = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = al - 1
	goto D
n:
	ap = *(*int32)(unsafe.Add(a, _consts[66]))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 25704416
	at = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = at - aq
	au = 25704452
	av = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = av - 1
	goto o
p:
	Fn21125(m, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB - v
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC - v
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	o = aD
	y = l
	goto q
}
func Fn21242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var J, av, h, aw, K, L, N, q, O, ax, i, ay, az, aA, r, P int64
	var Q, aB, R, s, aC, g, aD, aE, S, T, U, t, V, aF, j, aG int64
	var aH, aI, u, W, X, aJ, Y, v, aK int64
	var Z, aL, e, aa, w, x, ab, c, ac, aM, aN, aO, k, y, aP, aQ int32
	var ad, ae, z, l, A, af, B, ag, ah, ai, aj, f, aR, ak, C, al int32
	var D, n, E, aS, o, aT, am, b, an, ao, aU, aV, ap, aq, F, p int32
	var G, ar, as, H, at, au, d, I int32
	J = 0
	Z = 0
	aL = m.G0
	e = aL - 16
	m.G0 = e
	aa = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1&aa == Z {
		goto h
	}
	if w != 0 {
		ab = w
		goto i
	}
	x = aa
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	ab = x
i:
	if l3 < 32768 {
		goto k
	}
	c = 32768
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	switch aN {
	case 0:
		goto m
	default:
		k = Z
		h = J
	case 2:
		goto n
	}
b:
	y = Fn21245(m, ac, 0, l2, c, e+12)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y|aQ == 0 {
		goto o
	}
	if y != 0 {
		I = y
		goto d
	}
p:
	g = 0
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aD = int64(*(*int32)(unsafe.Add(a, uint32(aj)+28)))
	if aD <= g {
		goto r
	}
	f = 0
	aR = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	ak = base.I32_wrap_i64(g)
	C = *(*int32)(unsafe.Add(a, uint32(aR+ak<<2)))
	if C <= f {
		d = f
		goto a
	}
	al = 0
	D = al
	n = al
s:
	if c <= n {
		d = f
		goto a
	}
	E = n + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	if uint32(aS) < 192 {
		goto t
	}
	if c <= E {
		d = f
		goto a
	}
	o = E
u:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(l2+o))))
	if -65 < aT {
		goto v
	}
	am = o + 1
	if c != am {
		o = am
		goto u
	}
	if D+1 != C {
		d = f
		goto a
	}
	b = c
e:
	an = D + 1
	if an != C {
		D = an
		n = b
		goto s
	}
	if b == 0 {
		d = f
		goto a
	}
	ao = Fn21245(m, ac, ak+1, l2, b, e+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aV != 0 {
		d = ao
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l0)))
	S = aE*9 + h
	T = 3
	U = S + base.I64_extend_i32_s(k) + S<<(uint(T)%64)
	t = g + U + U<<(uint(T)%64) + 49
	if b <= 0 {
		v = t
		goto f
	}
	ap = b & 3
	aq = 0
	if 4 <= uint32(b) {
		goto w
	}
	ar = aq
	W = t
x:
	as = ap
	H = l2 + ar
	X = W
y:
	aJ = int64(*(*int8)(unsafe.Add(a, uint32(H))))
	Y = aJ + X*9
	at = 1
	au = as - at
	if au != 0 {
		as = au
		H = H + at
		X = Y
		goto y
	}
	v = Y
f:
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aK ^ v
	d = ao
a:
	if d == 0 {
		g = g + 1
		goto q
	}
	I = d
d:
	m.G0 = e + 16
	return I
h:
	x = w + 1
	goto j
k:
	c = l3
	goto l
n:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = aO
	h = J
	goto b
m:
	av = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	k = ab - 1
	h = av
	goto b
c:
	return 0
o:
	aw = *(*int64)(unsafe.Add(a, uint32(l0)))
	K = aw*9 + h
	L = 3
	N = K + base.I64_extend_i32_s(k) + K<<(uint(L)%64)
	q = N + N<<(uint(L)%64) + 48
	if l3 <= 0 {
		s = q
		goto g
	}
	ad = c & 3
	ae = 0
	if 4 <= l3 {
		goto z
	}
	af = ae
	P = q
A:
	B = af + l2
	ag = ad
	Q = P
B:
	aB = int64(*(*int8)(unsafe.Add(a, uint32(B))))
	R = aB + Q*9
	ah = 1
	ai = ag - ah
	if ai != 0 {
		B = B + ah
		ag = ai
		Q = R
		goto B
	}
	s = R
g:
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC ^ s
	goto p
z:
	z = ae
	O = q
C:
	l = z + l2
	ax = int64(*(*int8)(unsafe.Add(a, uint32(l))))
	i = 9
	ay = int64(*(*int8)(unsafe.Add(a, uint32(l+1))))
	az = int64(*(*int8)(unsafe.Add(a, uint32(l+2))))
	aA = int64(*(*int8)(unsafe.Add(a, uint32(l+3))))
	r = (((ax+O*i)*i+ay)*i+az)*i + aA
	A = z + 4
	if c&65532 != A {
		z = A
		O = r
		goto C
	}
	if ad == 0 {
		s = r
		goto g
	}
	af = A
	P = r
	goto A
r:
	I = 0
	goto d
t:
	b = E
	goto e
v:
	b = o
	goto e
w:
	F = aq
	V = t
D:
	p = l2 + F
	aF = int64(*(*int8)(unsafe.Add(a, uint32(p))))
	j = 9
	aG = int64(*(*int8)(unsafe.Add(a, uint32(p+1))))
	aH = int64(*(*int8)(unsafe.Add(a, uint32(p+2))))
	aI = int64(*(*int8)(unsafe.Add(a, uint32(p+3))))
	u = (((aF+V*j)*j+aG)*j+aH)*j + aI
	G = F + 4
	if b&2147483644 != G {
		F = G
		V = u
		goto D
	}
	if ap == 0 {
		v = u
		goto f
	}
	ar = G
	W = u
	goto x
}
func Fn21509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn21519(m, l3, l0, 9260891, 0)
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
	ay = *(*int32)(unsafe.Add(a, _consts[79]))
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
	Fn21519(m, l3, l0, 9268718, 0)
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
	Fn21519(m, l3, l0, 9268744, 0)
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
	p = 9357320
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn21517(m, l3, 8390189, b)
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
	Fn21519(m, l3, l0, 9267813, 0)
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
	Fn21519(m, l3, l0, 9267786, 0)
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
	Fn21519(m, l3, l0, 9260915, 0)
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
	p = 9067335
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
func Fn22214(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 14868
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b + 16
	c = b + 184
	av = m.G0
	d = av - 128
	m.G0 = d
	x = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if x != 49 {
		goto o
	}
p:
	if x == 0 {
		goto a
	}
	T = 46
	y = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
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
	z = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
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
	W = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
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
	A = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
	B = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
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
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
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
	t = Fn22252(m, b+184, 856)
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
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = 14869
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 14870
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
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if aa == 0 {
		o = i
		goto g
	}
	D = 9226983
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
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if ad == 0 {
		j = f
		goto c
	}
	ae = 127
	if uint32(ae) <= uint32(f) {
		j = f
		goto c
	}
	F = 9163765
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
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if ah == 0 {
		k = e
		goto d
	}
	ai = 127
	if uint32(ai) <= uint32(e) {
		k = e
		goto d
	}
	H = 9293803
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
	al = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if al == 0 {
		s = g
		goto e
	}
	am = 127
	if uint32(am) <= uint32(g) {
		s = g
		goto e
	}
	J = 9163765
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
	Fn22234(m, c, d)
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
	Fn12165(m, L, ar)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22315(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, ae, l, c, n, o, af, ag, p, q, ah, r, ai, s, aj int32
	var t, ak, u, al, v, am, w, x, y, z, g, A, an, ao, B, C int32
	var d, D, E, ap, aq, F, ar, G, as, H, at, I, au, J, av, K int32
	var aw, L, N, O, P, h, Q, ax, ay, R, S, e, az, T, aA, U int32
	var aB, V, aC, W, X, i, aD, aE, Y, f, aF, Z, aG, aa, aH, ab int32
	var aI, ac, ad, j, aJ, aK int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k&2 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	switch ae - 8 {
	case 0:
		goto b
	default:
	case 8:
		goto c
	}
a:
	return
c:
	switch k - 2 {
	case 0:
		goto d
	default:
		goto a
	case 4:
		goto e
	}
b:
	switch k - 2 {
	case 0:
	default:
		goto a
	case 4:
		goto f
	}
	if b == 0 {
		goto a
	}
	C = b & 3
	if 4 <= uint32(b) {
		goto g
	}
	O = l1
h:
	P = C
	h = O
i:
	Q = h + 2
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ax)
	R = P - 1
	if R != 0 {
		P = R
		h = h + 3
		goto i
	}
	goto a
f:
	if b == 0 {
		goto a
	}
	l = b & 3
	if 4 <= uint32(b) {
		goto j
	}
	y = l1
k:
	z = l
	g = y
l:
	A = g + 2
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(an)
	B = z - 1
	if B != 0 {
		z = B
		g = g + 4
		goto l
	}
	goto a
j:
	c = l1
	n = b & -4
m:
	o = c + 2
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(af)
	p = 4
	q = c + p
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = c + 6
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ah)
	s = c + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = c + 10
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aj)
	u = c + 12
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = c + 14
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(al)
	w = c + 16
	x = n - p
	if x != 0 {
		c = w
		n = x
		goto m
	}
	if l == 0 {
		goto a
	}
	y = w
	goto k
g:
	d = l1
	D = b & -4
n:
	E = d + 2
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ap)
	F = d + 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = d + 5
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ar)
	H = d + 6
	at = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = d + 8
	au = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(at)
	J = d + 9
	av = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = d + 11
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(av)
	L = d + 12
	N = D - 4
	if N != 0 {
		d = L
		D = N
		goto n
	}
	if C == 0 {
		goto a
	}
	O = L
	goto h
d:
	if b == 0 {
		goto a
	}
	if b != 1 {
		goto o
	}
	j = l1
p:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aK)
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(aJ)
	goto a
e:
	if b == 0 {
		goto a
	}
	if b != 1 {
		goto q
	}
	i = l1
r:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aE)
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(aD)
	return
q:
	S = b & -2
	e = l1
s:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	T = e + 4
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aA)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(az)
	U = e + 8
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	V = e + 12
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(aC)
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(aB)
	W = e + 16
	X = S - 2
	if X != 0 {
		S = X
		e = W
		goto s
	}
	if b&1 == 0 {
		goto a
	}
	i = W
	goto r
o:
	Y = b & -2
	f = l1
t:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	Z = f + 4
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aG)
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(aF)
	aa = f + 6
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	ab = f + 10
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(aI)
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(aH)
	ac = f + 12
	ad = Y - 2
	if ad != 0 {
		Y = ad
		f = ac
		goto t
	}
	if b&1 == 0 {
		goto a
	}
	j = ac
	goto p
}
func Fn22333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	h = Fn22308(m, l0, l2, b+1040)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if h != 0 {
		goto i
	}
	Fn22232(m, l0, 8877671)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn22232(m, l0, 8750705)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn22232(m, l0, 8668201)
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
	j = 9357320
m:
	ab = Fn28022(m, j)
	a = m.M
	if l4 != 0 {
		goto n
	}
	k = 9357320
o:
	ac = Fn28022(m, k)
	a = m.M
	if l5 != 0 {
		goto p
	}
	f = 9357320
q:
	l = Fn28022(m, f)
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
	Fn22317(m, l0, b+1128, B)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 1767135348
	s = 0
	am = Fn13342(m, s, s, s)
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
	ap = Fn13342(m, ao, b+1132, 4)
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
	Fn22317(m, l0, k, d)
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
	aB = Fn13342(m, aA, k, d)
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
	Fn22317(m, l0, f, q)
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
	aM = Fn13342(m, aL, f, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = aM
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 130
	x = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	W = 8
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = int32(uint32((x^base.I32_rotr(x, int32(16)))&-16711936)>>(uint(W)%32)) ^ base.I32_rotr(x, W)
	Fn22317(m, l0, b+1128, 4)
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
	ad = Fn22329(m, l0, 1767135348, b+4, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	Fn22232(m, l0, ag)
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
	Fn22317(m, l0, b+1040, g)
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
	at = Fn13342(m, as, b+1040, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = at
f:
	goto B
L:
	H = base.B2i32(F&G != G)
	goto M
C:
	Fn22317(m, l0, j, c)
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
	ax = Fn13342(m, aw, j, c)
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
	Fn22317(m, l0, u, e)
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
	aG = Fn13342(m, aF, u, e)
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
	Fn22232(m, l0, 8999310)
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
func Fn22505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, f, g, h, i, j, au, av, aw, ax, ay, az, u, v, w, k int32
	var x, y, z, A, B, l, C, aA, D, U, aB, aC, V, aD, E, e int32
	var aE, W, aF, aG, aH, aI, aJ, F, G, H, I, n, X, o, p, q int32
	var J, r, Y, K, aK, c, Z, aL, aM, aa, aN, s, ab, L, d, aO int32
	var t, ac, aP, aQ, N, ad, aR, aS, O, P, aT, ae, aU, aV, aW, aX int32
	var af, aY, aZ, a0, a1, ag, ah, ai, aj, ak, al, am, an, ao, ap, Q int32
	var a2, aq, ar, a3, a4, as, a5, R, S, a6, at, a7, a8, a9, ba, bb int32
	var T int32
	if 0 < l4 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+456))
		g = *(*int32)(unsafe.Add(a, uint32(f)+32))
		h = *(*int32)(unsafe.Add(a, uint32(f)+28))
		i = *(*int32)(unsafe.Add(a, uint32(f)+24))
		j = *(*int32)(unsafe.Add(a, uint32(f)+20))
		au = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		av = *(*int32)(unsafe.Add(a, uint32(au&3<<2)+uint32(_consts[89])))
		aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ay = *(*int32)(unsafe.Add(a, uint32(l1)))
		az = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		u = l2
		v = l3
		w = l4
		k = av
		x = az
		for {
			y = u << 2
			z = *(*int32)(unsafe.Add(a, uint32(aw+y)))
			A = *(*int32)(unsafe.Add(a, uint32(y+ax)))
			B = *(*int32)(unsafe.Add(a, uint32(y+ay)))
			l = *(*int32)(unsafe.Add(a, uint32(v)))
			if l&3 != 0 {
				C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
				aA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
				D = 2
				U = aA << (uint(D) % 32)
				aB = *(*int32)(unsafe.Add(a, uint32(h+U)))
				aC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
				V = aC << (uint(D) % 32)
				aD = *(*int32)(unsafe.Add(a, uint32(g+V)))
				E = k & 255
				e = 1
				aE = int32(*(*uint8)(unsafe.Add(a, uint32(C+(b+(aB+aD)>>16)+int32(uint32(E)>>(uint(e)%32))))))
				W = 3
				aF = *(*int32)(unsafe.Add(a, uint32(j+U)))
				aG = int32(*(*uint8)(unsafe.Add(a, uint32(b+aF+C+E))))
				aH = *(*int32)(unsafe.Add(a, uint32(V+i)))
				aI = int32(*(*uint8)(unsafe.Add(a, uint32(b+aH+C+E))))
				aJ = aE<<(uint(W)%32)&2016 | aG<<8&63488 | int32(uint32(aI)>>(uint(W)%32))
				*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aJ)
				F = z + e
				G = A + e
				H = B + e
				I = l + D
				n = x - e
			} else {
				F = z
				G = A
				H = B
				I = l
				n = x
			}
			X = int32(uint32(n) >> 1)
			if X != 0 {
				o = F
				p = G
				q = H
				J = I
				r = k
				Y = X
				for {
					K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
					aK = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
					c = 2
					Z = aK << (uint(c) % 32)
					aL = *(*int32)(unsafe.Add(a, uint32(h+Z)))
					aM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
					aa = aM << (uint(c) % 32)
					aN = *(*int32)(unsafe.Add(a, uint32(g+aa)))
					s = 16
					ab = 255
					L = r & ab
					d = 1
					aO = int32(*(*uint8)(unsafe.Add(a, uint32(K+(b+(aL+aN)>>(uint(s)%32))+int32(uint32(L)>>(uint(d)%32))))))
					t = 3
					ac = 2016
					aP = *(*int32)(unsafe.Add(a, uint32(Z+j)))
					aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+aP+K+L))))
					N = 8
					ad = 63488
					aR = *(*int32)(unsafe.Add(a, uint32(i+aa)))
					aS = int32(*(*uint8)(unsafe.Add(a, uint32(b+aR+K+L))))
					O = int32(uint32(r)>>(uint(N)%32)) & ab
					P = int32(*(*uint8)(unsafe.Add(a, uint32(q+d))))
					aT = int32(*(*uint8)(unsafe.Add(a, uint32(o+d))))
					ae = aT << (uint(c) % 32)
					aU = *(*int32)(unsafe.Add(a, uint32(j+ae)))
					aV = int32(*(*uint8)(unsafe.Add(a, uint32(O+(P+(b+aU))))))
					aW = *(*int32)(unsafe.Add(a, uint32(ae+h)))
					aX = int32(*(*uint8)(unsafe.Add(a, uint32(p+d))))
					af = aX << (uint(c) % 32)
					aY = *(*int32)(unsafe.Add(a, uint32(g+af)))
					aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+(aW+aY)>>(uint(s)%32)+P+int32(uint32(O)>>(uint(d)%32))))))
					a0 = *(*int32)(unsafe.Add(a, uint32(af+i)))
					a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+a0+P+O))))
					*(*int32)(unsafe.Add(a, uint32(J))) = aO<<(uint(t)%32)&ac | aQ<<(uint(N)%32)&ad | int32(uint32(aS)>>(uint(t)%32)) | (aV<<(uint(N)%32)&ad|aZ<<(uint(t)%32)&ac|int32(uint32(a1)>>(uint(t)%32)))<<(uint(s)%32)
					ag = o + c
					ah = p + c
					ai = q + c
					aj = J + 4
					ak = base.I32_rotl(r, s)
					al = Y - d
					if al != 0 {
						o = ag
						p = ah
						q = ai
						J = aj
						r = ak
						Y = al
						continue
					}
					break
					break
				}
				am = ag
				an = ah
				ao = ai
				ap = aj
				Q = ak
			} else {
				am = F
				an = G
				ao = H
				ap = I
				Q = k
			}
			if n&1 != 0 {
				a2 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
				aq = 2
				ar = a2 << (uint(aq) % 32)
				a3 = *(*int32)(unsafe.Add(a, uint32(h+ar)))
				a4 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
				as = a4 << (uint(aq) % 32)
				a5 = *(*int32)(unsafe.Add(a, uint32(g+as)))
				R = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
				S = Q & 255
				a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+(a3+a5)>>16+R+int32(uint32(S)>>1)))))
				at = 3
				a7 = *(*int32)(unsafe.Add(a, uint32(ar+j)))
				a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+a7+R+S))))
				a9 = *(*int32)(unsafe.Add(a, uint32(as+i)))
				ba = int32(*(*uint8)(unsafe.Add(a, uint32(b+a9+R+S))))
				bb = a6<<(uint(at)%32)&2016 | a8<<8&63488 | int32(uint32(ba)>>(uint(at)%32))
				*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(bb)
			} else {
			}
			T = 1
			if uint32(T) < uint32(w) {
				u = u + T
				v = v + 4
				w = w - T
				k = Q
				x = n
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn23364(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	H = Fn23361(m, h, l2)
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
	O = Fn23361(m, g+1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn23361(m, g, l2)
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
	i = 23899568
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
	K = Fn23361(m, v, l2)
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
	i = 23899664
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
func Fn23520(m *base.Module, l0 int32) int32 {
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
	p = Fn25472(m, 284)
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
	b = Fn23266(m, p, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23907680
	x = 76
	ar = Fn25595(m, b+x, l0+x)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = 112
	g = Fn25667(m, b+y, l0+y)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 23908032
	i = b + 268
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i))) = 23908032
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
	s = Fn25473(m, ay, r<<2)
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
	J = Fn26433(m, 15621, 15622, 16072, c)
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
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 15819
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
	Fn26448(m, aO, aP, W, c)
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
	aS = Fn26433(m, 15621, 15622, 0, c)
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
	Fn26450(m, aY, aZ, a0, c)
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
	Fn26453(m, G)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto r
s:
	Fn26453(m, H)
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
	Fn26438(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn26438(m, a5)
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
func Fn23606(m *base.Module, l0 int32) {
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
	Fn25474(m, au)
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
	Fn25474(m, Q)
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
	d = Fn25472(m, 40)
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
func Fn23670(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, G, b, H, q, r, s, I, t, J, K, L, N, d, u, O int32
	var P, Q, v, j, R, S, T, w, U, e, f, V, W, x, y, X int32
	var z, A, k, g, c, h, Y, Z, aa, ab, l, n, o, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, B, C, p, am, D, E, an, ao int32
	var F, ap, aq, ar, as, at, au, av int64
	i = 0
	F = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 20
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < H {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r < q {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	m.G0 = b + 32
	return
h:
	s = r
j:
	Fn23676(m, b+16, l1, l2)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < I {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t == 7 {
		goto k
	}
	d = t
l:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+85)) = uint8(u)
	if s == u {
		goto m
	}
	if d != 2 {
		goto b
	}
	v = 1
	j = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch R - 128 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
		e = v
		f = j
	}
c:
	Fn23676(m, b, l1, l2)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	ar = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < W {
		goto a
	}
	x = e
	y = f
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = X
	A = x
	k = y
r:
	if z != 6 {
		goto s
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+85)))
	if ag != 0 {
		goto t
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ao != 0 {
		goto a
	}
	goto i
k:
	Fn23677(m, l1, b+16, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	Fn23676(m, b, l1, l2)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	ap = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < L {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = N
	goto l
d:
	return
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E < an {
		s = E
		goto j
	}
	goto u
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	goto e
v:
	av = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = av
	D = 1
	goto g
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ai {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_wrap_i64(au) - 512
	aj = Fn23667(m, l0, b+16, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < al {
		goto a
	}
	B = 0
	if aj|base.B2i32(k == B) == B {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C < 2 {
		goto e
	}
	if k != 0 {
		goto y
	}
	p = 1
z:
	if C == 2 {
		D = p
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am == p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ah {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if at == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
m:
	if d != 3 {
		goto A
	}
	O = 257
	*(*uint16)(unsafe.Add(a, uint32(l1)+84)) = uint16(O)
	Fn23676(m, b, l1, l2)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	aq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Q {
		goto a
	}
	x = -1
	y = 0
	goto q
A:
	z = d
	A = 1
	k = 0
	goto r
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if U != 0 {
		goto b
	}
	e = v
	f = 1
	goto c
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if T != 0 {
		goto B
	}
	w = 1
C:
	e = w
	f = j
	goto c
n:
	S = 257
	*(*uint16)(unsafe.Add(a, uint32(l1)+84)) = uint16(S)
	e = -1
	f = j
	goto c
B:
	w = -1
	goto C
s:
	g = 0
	c = A
	h = 30
D:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch Y - 1 {
	case 0:
		goto E
	default:
		goto b
	case 3:
		goto F
	case 4:
		goto w
	case 6:
		goto G
	}
H:
	goto a
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ad <= ac {
		goto b
	}
	Fn23676(m, b, l1, l2)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	as = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if af <= 0 {
		g = l
		c = n
		h = o
		goto D
	}
	goto H
G:
	Fn23677(m, l1, b+16, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	l = g
	n = c
	o = h
	goto f
E:
	if 1 < g {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = 2
	n = c
	o = aa + -64
	goto f
F:
	if 0 < g {
		goto b
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	l = 1
	n = c * Z
	o = h
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
y:
	p = 2
	goto z
}
func Fn24483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, aq, ar, E, as, at, au, av, aw, F, G, H, I, ax, ay, J int32
	var K, n, az, aA, L, N, o, aB, aC, aD, p, q, aE, aF, aG, aH int32
	var h, i, O, P, Q, r, j, c, d, g, aI, aJ, aK, aL, R, aM int32
	var S, aN, T, s, aO, t, U, V, aP, W, aQ, aR, X, aS, u, Y int32
	var aT, aU, v, Z, aa, aV, aW, w, ab, ac, aX, aY, x, ad, ae, aZ int32
	var a0, y, af, ag, a1, a2, z, ah, ai, a3, a4, a5, aj, k, ak, a6 int32
	var a7, a8, a9, A, ba, al, bb, f, b, am, an, B, ao, C, D, bc int32
	var bd, l, e, be int32
	ap = m.G0
	m.G0 = ap - 32
	aq = m.G0
	if aq < 0 {
		goto o
	}
	if l0 == l1 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = 4
	as = *(*int32)(unsafe.Add(a, uint32(ar-E)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(au-E)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if at != aw {
		goto q
	}
	F = 128
	G = l0 + F
	H = l1 + F
	I = 9357320
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	switch ax {
	case 0:
		n = I
		goto e
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	be = m.G0
	m.G0 = be + 32
	return e
p:
	e = 1
	goto b
q:
	e = 0
	goto b
u:
	if base.B2i32(aB == 0) == 0 {
		goto v
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+184)))
	if aC != aD {
		goto w
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if q == 0 {
		goto x
	}
	if p == 0 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, q, p)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	if aG != 0 {
		goto h
	}
	e = 0
	goto b
f:
	aB = Fn28015(m, n, o)
	a = m.M
	goto u
z:
	o = l0 + 147
	goto f
e:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	switch az {
	case 0:
		o = I
		goto f
	case 1:
		goto z
	case 2:
		goto A
	default:
		goto t
	}
r:
	n = l1 + 147
	goto e
s:
	ay = *(*int32)(unsafe.Add(a, uint32(H)+28))
	J = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if J != 0 {
		goto B
	}
	K = 9357320
C:
	n = K
	goto e
B:
	K = J
	goto C
A:
	aA = *(*int32)(unsafe.Add(a, uint32(G)+28))
	L = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if L != 0 {
		goto D
	}
	N = 9357320
E:
	o = N
	goto f
D:
	N = L
	goto E
v:
	e = 0
	goto b
w:
	e = 0
	goto b
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	O = 0
	P = base.B2i32(h|i == O)
	if h == O {
		l = P
		goto g
	}
	if i == 0 {
		l = P
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q == 0 {
		C = h
		D = i
		goto i
	}
	r = h
	j = i
	c = Q
F:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto G
	}
	g = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if aI != aJ {
		b = g
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+120)))
	if aK != aL {
		b = 0
		goto a
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if R&1 != 0 {
		goto H
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if S&1 != 0 {
		f = g
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = base.I32_extend16_s(R)
	if T < 0 {
		goto I
	}
	s = T >> 5
J:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = base.I32_extend16_s(S)
	if t < 0 {
		goto K
	}
	U = t >> 5
L:
	if s != U {
		f = g
		goto d
	}
	V = c + 4
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if t&2 != 0 {
		goto M
	}
	W = aP
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(V)+4)))
	if aR&2 != 0 {
		goto O
	}
	X = aQ
P:
	aS = Fn28009(m, X, W, s<<1)
	a = m.M
	if base.B2i32(aS == 0) == 0 {
		f = g
		goto d
	}
Q:
	u = *(*int32)(unsafe.Add(a, uint32(d)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if Y != 0 {
		goto R
	}
	if u == 0 {
		goto j
	}
	b = 0
a:
	if b == 0 {
		C = r
		D = j
		goto i
	}
	am = 4
	an = j + am
	B = r + am
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if ao != 0 {
		r = B
		j = an
		c = ao
		goto F
	}
	C = B
	D = an
i:
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if bc != 0 {
		l = 0
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	l = base.B2i32(bd == 0)
g:
	e = l
	goto b
x:
	if p == 0 {
		goto h
	}
	e = 0
	goto b
y:
	e = 0
	goto b
c:
	return 0
G:
	e = 0
	goto b
d:
	b = f
	goto a
H:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if aM&1 != 0 {
		goto Q
	}
	b = 0
	goto a
I:
	s = aN
	goto J
K:
	U = aO
	goto L
M:
	W = d + 10
	goto N
O:
	X = c + 10
	goto P
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)+84))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if Z != 0 {
		goto S
	}
	if v == 0 {
		goto k
	}
	b = 0
	goto a
T:
	aT = Fn24280(m, Y, u)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	if aT != 0 {
		goto j
	}
	b = 0
	goto a
R:
	if u != 0 {
		goto T
	}
	b = 0
	goto a
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if ab != 0 {
		goto U
	}
	if w == 0 {
		goto l
	}
	b = 0
	goto a
S:
	aa = 0
	if v == aa {
		b = aa
		goto a
	}
	aV = Fn24280(m, Z, v)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	if aV != 0 {
		goto k
	}
	b = 0
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(d)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if ad != 0 {
		goto V
	}
	if x == 0 {
		goto m
	}
	b = 0
	goto a
U:
	ac = 0
	if w == ac {
		b = ac
		goto a
	}
	aX = Fn24280(m, ab, w)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	if aX != 0 {
		goto l
	}
	b = 0
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(d)+96))
	af = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if af != 0 {
		goto W
	}
	if y == 0 {
		goto n
	}
	b = 0
	goto a
V:
	ae = 0
	if x == ae {
		b = ae
		goto a
	}
	aZ = Fn24280(m, ad, x)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	if aZ != 0 {
		goto m
	}
	b = 0
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(d)+100))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if ah != 0 {
		goto X
	}
	if z != 0 {
		f = g
		goto d
	}
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if a5 == 0 {
		b = 1
		goto a
	}
	aj = 0
	k = aj
	ak = aj
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+k)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+k)))
	A = Fn24280(m, a7, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	if A == 0 {
		f = A
		goto d
	}
	al = ak + 1
	bb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(al) < uint32(bb) {
		k = k + 4
		ak = al
		goto Z
	}
	f = A
	goto d
W:
	ag = 0
	if y == ag {
		b = ag
		goto a
	}
	a1 = Fn24280(m, af, y)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	if a1 != 0 {
		goto n
	}
	b = 0
	goto a
X:
	ai = 0
	if z == ai {
		b = ai
		goto a
	}
	a3 = Fn24280(m, ah, z)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	if a3 != 0 {
		goto Y
	}
	f = g
	goto d
}
func Fn24652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	y = Fn26705(m, b+96, aa, -1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	z = Fn26443(m, ac, y)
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
	aH = Fn26714(m, y)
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
	Fn26834(m, k)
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
	k = Fn26853(m, l4, l5, A, b+92)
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
	q = Fn25472(m, B)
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
	al = Fn28016(m, r+s, t)
	a = m.M
	m.G0 = o + 32
	P = Fn26705(m, b+16, r, O)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = Fn26443(m, an, P)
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
	j = Fn26853(m, k, b+80, U, b+92)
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
	Fn26706(m, az+i, 0, b+8, aA)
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
	Fn26834(m, j)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	aE = Fn26714(m, P)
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 24309316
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
	e = 24309316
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
	ar = Fn26721(m, aq+i, Q)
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
	V = Fn26887(m, aw+20, ax, b+12)
	a = m.M
	if V != 0 {
		x = V
		goto f
	}
	W = 17
	goto F
}
func Fn25283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn25278(m, b+404, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = Fn25278(m, b+136, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 24309316
	Fn25164(m, l1, l2, l3, b+72)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn26443(m, I, b+72)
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
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 24309316
	o = 68
	Fn25164(m, c+o, d+o, l3, b+672)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = Fn26443(m, O, b+672)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn26714(m, b+672)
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
	W = Fn25289(m, d, c, l3, 1)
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
	Fn25288(m, l0, c+q, d+q, l3, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = f
b:
	aD = Fn26714(m, b+72)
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
	aI = Fn26714(m, d+196)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn26714(m, d+132)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn26714(m, d+68)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn26714(m, d+4)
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
	aT = Fn26714(m, c+196)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn26714(m, c+132)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn26714(m, c+68)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn26714(m, c+4)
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
	h = 24309316
m:
	Fn25279(m, c)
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
	Fn25164(m, u, t, b+8, b+672)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Fn26443(m, ab, b+672)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn26714(m, b+672)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn26714(m, b+8)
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
	am = Fn25289(m, d, c, b+672, 1)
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
	Fn25288(m, l0, c+x, d+x, b+672, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn26714(m, b+672)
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
	T = Fn25289(m, c, d, l3, 0)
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
	az = Fn26720(m, t, d+r)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+261)))
	*(*uint8)(unsafe.Add(a, uint32(d)+260)) = uint8(aB)
	Fn25280(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto m
e:
	ar = Fn26714(m, b+672)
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
	aj = Fn25289(m, c, d, b+672, 0)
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
	au = Fn26720(m, u, c+r)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+261)))
	*(*uint8)(unsafe.Add(a, uint32(c)+260)) = uint8(aw)
	Fn25280(m, c)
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
func Fn25359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		I = int32(uint32(e)>>4)&268435454 + 24185200
		goto k
	}
	if uint32(e) < 56320 {
		goto t
	}
	S = 0
u:
	if uint32(e) <= 65535 {
		I = int32(uint32(e)>>4)&268435454 + S + 24185200
		goto k
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[90]))))
	I = int32(uint32(e)>>4)&126 + ax<<1 + 24185200
k:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<3+e&31<<1)+uint32(_consts[91]))))
	T = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[92])))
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
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[93]))))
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
		L = int32(uint32(f)>>4)&268435454 + 24185200
		goto m
	}
	if uint32(f) < 56320 {
		goto z
	}
	X = 0
A:
	if uint32(f) <= 65535 {
		L = int32(uint32(f)>>4)&268435454 + X + 24185200
		goto m
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>10)&4194302)+uint32(_consts[90]))))
	L = int32(uint32(f)>>4)&126 + aF<<1 + 24185200
m:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<3+f&31<<1)+uint32(_consts[91]))))
	Y = *(*int32)(unsafe.Add(a, uint32(aH<<2)+uint32(_consts[92])))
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
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[93]))))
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
	Fn26561(m, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ac = Fn26443(m, aM, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn27846(m, aO)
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
	B = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[95])))
	if B == 0 {
		C = A
		goto i
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(B)+uint32(_consts[96]))))
	if aP <= 0 {
		C = A
		goto i
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[97]))))
	if aQ != 0 {
		goto E
	}
	ad = 0
F:
	C = ad
i:
	O = Fn26705(m, b+72, C, -1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	l = Fn26707(m, b+8, O)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+142)) = uint16(aT)
	aU = Fn26695(m, l, b+142, 0, 1)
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
	aX = Fn26753(m, aU, ae, af, ah)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	p = Fn25374(m, l, b+136)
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
	a4 = Fn26720(m, l, O)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	D = 0
	a6 = Fn26695(m, l, 23949600, D, -1)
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
	a9 = Fn26753(m, a6, ae, ai, ak)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23949600
	q = Fn25374(m, l, b+136)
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
	bp = Fn26714(m, l)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = Fn26714(m, O)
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
	ad = B + 24013761
	goto F
G:
	ah = aW
	goto H
p:
	Fn26561(m, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	am = Fn26443(m, bg, g)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if am == 0 {
		goto U
	}
	bl = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn27846(m, bl)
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
	Fn26448(m, bi, g, r, b+136)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn27846(m, bk)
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
func Fn25651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dn = Fn28015(m, l1, 8884054)
	a = m.M
	do = Fn28015(m, l2, 8389308)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	ea = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ea
	if dn != 0 {
		goto T
	}
	E = 9357320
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
	ds = Fn25425(m, b, b0, bZ, a2)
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
	bh = 9357320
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
	dM = Fn25425(m, b, cK, cJ, bp)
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
	dV = Fn25425(m, b, cY, cX, bt)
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
	d2 = Fn25425(m, b, dd, dc, by)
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
	d8 = Fn23438(m, b)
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
	dw = Fn25425(m, b, ck, cj, bd)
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
	dq = Fn25425(m, b, bQ, bP, aY)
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
	du = Fn25425(m, b, cb, ca, a8)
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
	dK = Fn25425(m, b, cB, cA, bk)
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
func Fn25712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var K, b, aA, z, aB, A, aC, aD, L, aE, N, O, aF, aG, s, g int32
	var P, aH, aI, Q, R, h, i, aJ, aK, t, aL, S, aM, T, U, B int32
	var V, W, aN, C, X, Y, aO, Z, aP, aa, aQ, ab, aR, e, u, j int32
	var aS, k, aT, aU, aV, ac, aW, aX, l, ad, aY, aZ, ae, n, c, v int32
	var o, a0, a1, af, ag, p, a2, a3, w, a4, ah, a5, ai, aj, D, ak int32
	var al, a6, E, am, an, a7, ao, a8, ap, a9, ba, f, x, q, bb, r int32
	var bc, bd, be, aq, bf, bg, y, F, G, H, d, I, ar, as, at, au int32
	var J, av, aw, ax, ay, az, bh, bi, bj, bk int32
	_, _, _ = aF, aY, bj
	K = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = m.G0
	z = aA - 16
	m.G0 = z
	aB = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if aC&1 != 0 {
		goto k
	}
l:
	L = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if N < L {
		goto m
	}
	O = N >> 5
n:
	aF = Fn26711(m, l4, L, O, A, 0, (aB-A)>>1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	if l3 == 0 {
		goto o
	}
	aY = Fn25753(m, b, l1, l2, l5, l6)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
j:
	m.G0 = z + 16
	return
k:
	aD = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(aD)
	goto l
m:
	O = aE
	goto n
a:
	return
d:
	if l2 == 0 {
		goto p
	}
	ay = l2
q:
	az = 255
	bh = Fn25741(m, l5, l1, (d-l1)>>1, 0, I&az, H&az, l6)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto j
	}
	bj = Fn25743(m, l5, d, ay, l6)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto j
b:
	H = K
	d = l1
	I = 0
	goto d
e:
	H = F
	d = G
	I = l
	goto d
r:
	ae = l
	n = e
	c = j
s:
	v = n + 2
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if o&63488 != 55296 {
		goto t
	}
	if o&1024 != 0 {
		goto f
	}
	if v == l2 {
		goto f
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if af&64512 != 56320 {
		goto f
	}
	ag = n + 4
	p = o<<10 + af - 56613888
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a2 <= p {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if a4 != 0 {
		goto v
	}
	ah = 2040
w:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(w+p>>14<<1+ah))))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(w+int32(uint32(p)>>8)&62+a5<<1))))
	aj = ai & 65535
	D = int32(uint32(p) >> 4)
	ak = D & 31
	if 0 <= ai {
		goto x
	}
	E = 1
	am = 2
	an = w + aj&32767<<(uint(E)%32) + D&24<<(uint(E)%32) + int32(uint32(ak)>>(uint(am)%32))&6
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	ao = D & 7 << (uint(E) % 32)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(an+ao)+2)))
	ap = a7<<(uint(ao+am)%32)&196608 | a8
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = ag
	x = ap + p&15
	q = a9
g:
	bb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(bb+x<<1))))
	if 64512 <= uint32(r) {
		goto z
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if uint32(r) < uint32(bc) {
		goto c
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(bd) <= uint32(r) {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aq = be + r&65534
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bf&128 == 0 {
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aq-2))))
	y = bg
A:
	if y&255 == 0 {
		goto c
	}
	if f != l2 {
		ae = y
		n = f
		c = q
		goto s
	}
	F = y
	G = f
	goto e
o:
	if l1 == l2 {
		goto b
	}
	s = l1 + 2
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if g&63488 != 55296 {
		goto B
	}
	if g&1024 != 0 {
		goto h
	}
	if s == l2 {
		goto h
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if Q&64512 != 56320 {
		goto h
	}
	R = l1 + 4
	h = g<<10 + Q - 56613888
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aJ <= h {
		goto C
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+22)))
	if aL != 0 {
		goto D
	}
	S = 2040
E:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(t+h>>14<<1+S))))
	T = int32(*(*int16)(unsafe.Add(a, uint32(t+int32(uint32(h)>>8)&62+aM<<1))))
	U = T & 65535
	B = int32(uint32(h) >> 4)
	V = B & 31
	if 0 <= T {
		goto F
	}
	C = 1
	X = 2
	Y = t + U&32767<<(uint(C)%32) + B&24<<(uint(C)%32) + int32(uint32(V)>>(uint(X)%32))&6
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	Z = B & 7 << (uint(C) % 32)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(Y+Z)+2)))
	aa = aO<<(uint(Z+X)%32)&196608 | aP
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = R
	u = aa + h&15
	j = aQ
i:
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(aS+u<<1))))
	if uint32(k) <= 64511 {
		goto H
	}
	l = int32(uint32(k) >> 1)
I:
	ad = 0
	if l&255 == ad {
		H = K
		d = l1
		I = ad
		goto d
	}
	if e != l2 {
		goto r
	}
	F = l
	G = e
	goto e
B:
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH+int32(uint32(g)>>5)&2046))))
	e = s
	u = aI + g&63
	j = P
	goto i
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	e = s
	u = aR - 1
	j = ab
	goto i
C:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e = R
	u = aK - 2
	j = i
	goto i
D:
	S = 128
	goto E
F:
	W = 1
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(t+V<<(uint(W)%32)+U<<(uint(W)%32)))))
	aa = aN
	goto G
H:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if uint32(k) < uint32(aT) {
		goto b
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(aU) <= uint32(k) {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ac = aV + k&65534
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aW&128 == 0 {
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ac-2))))
	l = aX
	goto I
c:
	F = ae
	G = n
	goto e
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0+int32(uint32(o)>>5)&2046))))
	f = v
	x = a1 + o&63
	q = c
	goto g
f:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = v
	x = ba - 1
	q = c
	goto g
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = ag
	x = a3 - 2
	q = c
	goto g
v:
	ah = 128
	goto w
x:
	al = 1
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(w+ak<<(uint(al)%32)+aj<<(uint(al)%32)))))
	ap = a6
	goto y
z:
	y = int32(uint32(r) >> 1)
	goto A
p:
	ar = 0
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if as == ar {
		aw = d
		goto J
	}
	at = d
	au = as
K:
	if au == 0 {
		goto L
	}
	J = at + 2
	av = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if av != ar {
		at = J
		au = av
		goto K
	}
	aw = J
J:
	ax = aw
M:
	ay = ax
	goto q
L:
	ax = 0
	goto M
}
func Fn26194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, H, b, I, J, K, L, N, x, y, O, P, Q, z, q, R int32
	var n, k, S, A, h, o, T, i, r, s, t, u, U, B, d, v int32
	var C, l, V, W, c, X, e, Y, Z, D, E, aa, j, ab, F, ac int32
	var G, ad, ae, af, w, ag, ah, ai, p, aj, ak, al, am, f int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	_, _ = O, T
	g = 0
	H = m.G0
	b = H - 80
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	an = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	J = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	aq = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	if l3 == g {
		f = g
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < K {
		f = g
		goto b
	}
	if l0 == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	x = *(*int32)(unsafe.Add(a, uint32(N)+56))
	if x != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 260
h:
	if l2 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	if 0 < q {
		n = l2
		k = q
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	f = g
b:
	m.G0 = b + 80
	return f
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	f = g
	goto b
g:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	O = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, y, b+72, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Q <= 0 {
		goto h
	}
	f = g
	goto b
a:
	return 0
d:
	if l1 == 0 {
		goto j
	}
	A = (l1 + 3) & -4
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o = A - l1
	T = base.B2i32(k < h+o)
	if k < h+o {
		goto k
	}
	i = A
l:
	if k < h+o {
		goto m
	}
	r = k - o
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	if r < h {
		s = h
		t = i
		goto e
	}
	if i != 0 {
		d = i
		v = h
		C = i
		l = 0
		goto o
	}
	s = h
	t = i
e:
	u = Fn25472(m, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if u == 0 {
		goto p
	}
	if b+76 != n {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	d = u
	v = B
	C = t
	l = u
o:
	if v != 0 {
		goto s
	}
t:
	base.MemoryCopy(m, d, l0, int32(260))
	V = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+33)) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if W == l0+108 {
		goto u
	}
	c = Fn25472(m, 64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	if c == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = at
	au = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aA
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	D = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	if D != 0 {
		goto w
	}
	j = d
x:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ab <= 0 {
		goto y
	}
z:
	if l == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if F == l+108 {
		goto c
	}
	Fn25474(m, F)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	Fn25474(m, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = 0
	goto b
i:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	n = b + 76
	k = z
	goto d
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = S
	t = g
	goto e
k:
	i = l1
	goto l
m:
	r = 1
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	f = 0
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = -126
	goto r
s:
	base.MemoryFill(m, d, int32(0), v)
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 108
	goto v
y:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G)+17)))
	if ad != 0 {
		goto A
	}
B:
	if j == C {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, ag, b+40, w, w, 5, b+68)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.T0[ak].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, aj, b+8, p, p, p, 5, b+68)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = j
	goto b
w:
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, n, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if E == 0 {
		goto z
	}
	j = E
	goto x
A:
	Fn26225(m, G)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto B
C:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+33)) = uint8(af)
	goto D
}
func Fn26228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	ad = 9156753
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
	ao = 9156619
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
	az = 8705824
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
func Fn26324(m *base.Module, l0 int32) int32 {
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
				ap = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[106]))))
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
				aq = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[106]))))
				A = aq
			}
			ar = base.I32_div_u_s(f, int32(59049))
			h = base.I32_rem_u_s(z&65535, int32(243))
			if 20 <= uint32(h) {
				B = h + 13
			} else {
				as = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[106]))))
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
			at = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[106]))))
			E = at
		}
		F = base.I32_div_u_s(i, int32(59049))
		k = base.I32_rem_u_s(D, int32(243))
		if 20 <= uint32(k) {
			G = k + 13
		} else {
			au = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[106]))))
			G = au
		}
		if 1368640 <= uint32(l0) {
			H = F + 13
		} else {
			av = int32(*(*int8)(unsafe.Add(a, uint32(F)+uint32(_consts[106]))))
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
			aw = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[106]))))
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
			ax = int32(*(*int8)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))))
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
			ay = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[106]))))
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
		az = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))))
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
		aA = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[106]))))
		an = aA
	}
	if -223 <= t {
		ao = t + 256
	} else {
		aB = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[107]))))
		ao = aB
	}
	return aj | an<<8 | ao<<16 | 553648128
}
func Fn27111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aS, bK, b, aT, aU, E, bL, aV, bM, aW, bN, F, G, aX, ag, bO int32
	var ah, aY, ai, aj, bP, aZ, bQ, a0, p, ak, H, I, J, a1, al, bR int32
	var am, a2, an, ao, bS, a3, bT, a4, q, c, r, ap, a5, aq, a6, K int32
	var a7, ar, a8, L, a9, ba, as, bb, N, bc, f, e, g, s, bU, O int32
	var P, at, au, bd, av, be, bf, aw, t, u, v, j, k, l, Q, R int32
	var bg, bh, ax, bi, bj, bk, S, T, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var ay, b3, b4, U, V, bl, az, b5, aA, bm, aB, aC, b6, bn, b7, bo int32
	var w, aD, bp, b8, b9, ca, cb, bq, cc, cd, ce, W, br, bs, n, x int32
	var bt, h, X, bu, y, cf, z, cg, o, Y, bv, aE, ch, aF, bw, aG int32
	var aH, ci, bx, cj, by, A, Z, ck, aI, aa, cl, ab, ac, bz, aJ, cm int32
	var aK, bA, aL, aM, cn, bB, co, bC, B, aN, cp, bD, cq, aO, C, ad int32
	var aP, cr, aQ, ae, cs, ct, cu, i, af, bE, bF, bG, cv, cw, bH, cx int32
	var aR, D, bI, bJ, cy, d int32
	_, _, _ = bW, bZ, b8
	aS = 0
	bK = m.G0
	b = bK - 2256
	m.G0 = b
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aT != 0 {
		goto x
	}
y:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1231)) = uint8(bM)
z:
	F = 9118017
	G = 0
	Fn27800(m)
	a = m.M
	aX = Fn28014(m, F, 61)
	a = m.M
	if F == aX {
		goto A
	}
	ag = aX - F
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[108]))))
	if bO != 0 {
		p = G
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, _consts[109]))
	if ah == 0 {
		p = G
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aY == 0 {
		p = G
		goto e
	}
	ai = aY
	aj = ah + 4
B:
	bP = Fn28025(m, F, ai, ag)
	a = m.M
	if bP == 0 {
		goto C
	}
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a0 != 0 {
		ai = a0
		aj = aj + 4
		goto B
	}
	p = G
e:
	ak = p
E:
	if ak == 0 {
		goto p
	}
	H = ak
F:
	I = 9113841
	J = 0
	Fn27800(m)
	a = m.M
	a1 = Fn28014(m, I, 61)
	a = m.M
	if I == a1 {
		goto G
	}
	al = a1 - I
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[110]))))
	if bR != 0 {
		q = J
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[109]))
	if am == 0 {
		q = J
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a2 == 0 {
		q = J
		goto f
	}
	an = a2
	ao = am + 4
H:
	bS = Fn28025(m, I, an, al)
	a = m.M
	if bS == 0 {
		goto I
	}
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a4 != 0 {
		an = a4
		ao = ao + 4
		goto H
	}
	q = J
f:
	c = q
K:
	if c != 0 {
		goto L
	}
	bX = Fn27121(m, b+48)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	if bX == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8769965
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	bZ = Fn27381(m, b+1232, 1024, 8562068, b+32)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	b1 = Fn12073(m, b+1232, b+1080)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	if b1 != 0 {
		goto q
	}
M:
	ay = Fn27125(m, b+1232, H, l0, l1, b+1231)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1231)))
	if b4 != 0 {
		W = ay
		goto l
	}
	if ay != 0 {
		W = ay
		goto l
	}
q:
	U = 9058899
	V = 0
	Fn27800(m)
	a = m.M
	bl = Fn28014(m, U, 61)
	a = m.M
	if U == bl {
		goto N
	}
	az = bl - U
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[111]))))
	if b5 != 0 {
		w = V
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, _consts[109]))
	if aA == 0 {
		w = V
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bm == 0 {
		w = V
		goto g
	}
	aB = bm
	aC = aA + 4
O:
	b6 = Fn28025(m, U, aB, az)
	a = m.M
	if b6 == 0 {
		goto P
	}
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bo != 0 {
		aB = bo
		aC = aC + 4
		goto O
	}
	w = V
g:
	aD = w
R:
	if aD != 0 {
		goto S
	}
	bp = 8704466
T:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	b8 = Fn27381(m, b+1232, 1024, 8769946, b+16)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	ca = Fn12073(m, b+1232, b+1080)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	if ca == 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	Fn27233(m, l1, 8881732, b)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	W = 3
l:
	br = 0
	bs = base.B2i32(l1 != br)
	if l1 == br {
		n = bs
		goto r
	}
	if W != 0 {
		d = aS
		goto a
	}
	n = bs
r:
	x = 1
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bt == 0 {
		d = x
		goto a
	}
	h = l0
	X = bt
	bu = 0
	y = aS
W:
	cf = Fn28015(m, X, 8449314)
	a = m.M
	z = h + 12
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	if cg != 0 {
		i = y
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if o == 0 {
		goto s
	}
	Y = 0
	Fn27800(m)
	a = m.M
	bv = Fn28014(m, o, 61)
	a = m.M
	if o == bv {
		goto X
	}
	aE = bv - o
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(o+aE))))
	if ch != 0 {
		A = Y
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, _consts[109]))
	if aF == 0 {
		A = Y
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bw == 0 {
		A = Y
		goto h
	}
	aG = bw
	aH = aF + 4
Y:
	ci = Fn28025(m, o, aG, aE)
	a = m.M
	if ci == 0 {
		goto Z
	}
aa:
	by = *(*int32)(unsafe.Add(a, uint32(aH)))
	if by != 0 {
		aG = by
		aH = aH + 4
		goto Y
	}
	A = Y
h:
	Z = A
ab:
	if Z == 0 {
		goto s
	}
	ck = Fn28022(m, Z)
	a = m.M
	aI = ck + 1
	aa = Fn28044(m, aI)
	a = m.M
	if aa == 0 {
		goto t
	}
	if aI == 0 {
		goto t
	}
	base.MemoryCopy(m, aa, Z, aI)
t:
	*(*int32)(unsafe.Add(a, uint32(z))) = aa
	if aa != 0 {
		i = y
		goto c
	}
	if n != 0 {
		goto i
	}
	d = 0
a:
	m.G0 = b + 2256
	return d
p:
	n = base.B2i32(l1 != 0)
	goto r
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(E-16)))
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1231)) = uint8(bN)
	if aW != 0 {
		H = aW
		goto F
	}
	goto z
x:
	aU = aT
	E = l0 + 28
ad:
	bL = Fn28015(m, aU, 8873435)
	a = m.M
	if bL == 0 {
		goto ac
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if aV != 0 {
		aU = aV
		E = E + 28
		goto ad
	}
	goto y
A:
	ak = 0
	goto E
ae:
	p = aZ + 1
	goto e
C:
	aZ = ai + ag
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if bQ == 61 {
		goto ae
	}
	goto D
G:
	c = 0
	goto K
af:
	q = a3 + 1
	goto f
I:
	a3 = an + al
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if bT == 61 {
		goto af
	}
	goto J
L:
	r = b + 1232
	ap = 1023
	if (r^c)&3 != 0 {
		goto ag
	}
	if c&3 == 0 {
		goto ah
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(a5)
	if a5 == 0 {
		goto ai
	}
	aq = b + 1233
	a6 = 1022
	K = c + 1
	if K&3 == 0 {
		f = aq
		e = K
		g = a6
		s = 1
		goto j
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(a7)
	if a7 == 0 {
		j = aq
		k = K
		l = a6
		goto d
	}
	ar = b + 1234
	a8 = 1021
	L = c + 2
	if L&3 == 0 {
		f = ar
		e = L
		g = a8
		s = 1
		goto j
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(a9)
	if a9 == 0 {
		j = ar
		k = L
		l = a8
		goto d
	}
	ba = 3
	as = b + 1235
	bb = 1020
	N = c + ba
	if N&ba == 0 {
		f = as
		e = N
		g = bb
		s = 1
		goto j
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bc)
	if bc == 0 {
		j = as
		k = N
		l = bb
		goto d
	}
	f = b + 1236
	e = c + 4
	g = 1019
	s = 1
j:
	if s == 0 {
		S = f
		T = e
		goto m
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bU == 0 {
		t = f
		u = e
		v = g
		goto n
	}
	if uint32(g) < 4 {
		t = f
		u = e
		v = g
		goto n
	}
	O = f
	P = e
	at = g
aj:
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	bd = -2139062144
	if (16843008-au|au)&bd != bd {
		j = O
		k = P
		l = at
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au
	av = 4
	be = O + av
	bf = P + av
	aw = at - av
	if 3 < uint32(aw) {
		O = be
		P = bf
		at = aw
		goto aj
	}
	t = be
	u = bf
	v = aw
n:
	if v == 0 {
		S = t
		T = u
		goto m
	}
	j = t
	k = u
	l = v
d:
	Q = j
	R = k
	bg = l
ak:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bh)
	if bh == 0 {
		S = Q
		T = R
		goto m
	}
	ax = 1
	bi = Q + ax
	bj = R + ax
	bk = bg - ax
	if bk != 0 {
		Q = bi
		R = bj
		bg = bk
		goto ak
	}
	S = bi
	T = bj
m:
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bV)
	bW = Fn28022(m, T)
	a = m.M
	goto M
ag:
	t = r
	u = c
	v = ap
	goto n
ah:
	f = r
	e = c
	g = ap
	s = 1
	goto j
ai:
	j = r
	k = c
	l = ap
	goto d
b:
	return 0
N:
	aD = 0
	goto R
al:
	w = bn + 1
	goto g
P:
	bn = aB + az
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if b7 == 61 {
		goto al
	}
	goto Q
S:
	bp = aD
	goto T
U:
	bq = Fn27125(m, b+1232, H, l0, l1, b+1231)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	if bq != 0 {
		W = bq
		goto l
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1231)))
	if cd != 0 {
		goto p
	}
	goto V
i:
	bJ = 0
	Fn27233(m, l1, 8397351, bJ)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	d = bJ
	goto a
am:
	if i == 0 {
		d = x
		goto a
	}
	if af == 0 {
		d = x
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if bG == 0 {
		d = x
		goto a
	}
	cv = Fn28015(m, bG, 8698946)
	a = m.M
	if cv != 0 {
		d = x
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn28045(m, cw)
	a = m.M
	bH = 8710998
	cx = Fn28022(m, bH)
	a = m.M
	aR = cx + 1
	D = Fn28044(m, aR)
	a = m.M
	if D == 0 {
		goto u
	}
	if aR == 0 {
		goto u
	}
	base.MemoryCopy(m, D, bH, aR)
u:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	bI = base.B2i32(D != 0)
	if D != 0 {
		d = bI
		goto a
	}
	if n == 0 {
		d = bI
		goto a
	}
	goto i
c:
	if cf != 0 {
		goto an
	}
	af = h
ao:
	bE = h + 28
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if bF != 0 {
		h = bE
		X = bF
		bu = af
		y = i
		goto W
	}
	goto am
s:
	cl = Fn28015(m, X, 8852528)
	a = m.M
	if cl != 0 {
		goto ap
	}
	ab = 9079979
	ac = 0
	Fn27800(m)
	a = m.M
	bz = Fn28014(m, ab, 61)
	a = m.M
	if ab == bz {
		goto aq
	}
	aJ = bz - ab
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[112]))))
	if cm != 0 {
		B = ac
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, _consts[109]))
	if aK == 0 {
		B = ac
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bA == 0 {
		B = ac
		goto k
	}
	aL = bA
	aM = aK + 4
ar:
	cn = Fn28025(m, ab, aL, aJ)
	a = m.M
	if cn == 0 {
		goto as
	}
at:
	bC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bC != 0 {
		aL = bC
		aM = aM + 4
		goto ar
	}
	B = ac
k:
	aN = B
au:
	if aN == 0 {
		ad = h
		goto o
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if cp != 49 {
		ad = h
		goto o
	}
	bD = 8807194
	cq = Fn28022(m, bD)
	a = m.M
	aO = cq + 1
	C = Fn28044(m, aO)
	a = m.M
	if C == 0 {
		goto v
	}
	if aO == 0 {
		goto v
	}
	base.MemoryCopy(m, C, bD, aO)
v:
	*(*int32)(unsafe.Add(a, uint32(z))) = C
	if n&base.B2i32(C == 0) != 0 {
		goto i
	}
	if C != 0 {
		i = y
		goto c
	}
	d = 0
	goto a
X:
	Z = 0
	goto ab
av:
	A = bx + 1
	goto h
Z:
	bx = aG + aE
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if cj == 61 {
		goto av
	}
	goto aa
o:
	aP = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aP != 0 {
		goto aw
	}
	cs = Fn28015(m, X, 8602770)
	a = m.M
	if cs == 0 {
		goto ax
	}
ay:
	i = ad
	goto c
ap:
	ad = y
	goto o
aq:
	aN = 0
	goto au
az:
	B = bB + 1
	goto k
as:
	bB = aL + aJ
	co = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if co == 61 {
		goto az
	}
	goto at
aw:
	cr = Fn28022(m, aP)
	a = m.M
	aQ = cr + 1
	ae = Fn28044(m, aQ)
	a = m.M
	if ae == 0 {
		goto w
	}
	if aQ == 0 {
		goto w
	}
	base.MemoryCopy(m, ae, aP, aQ)
w:
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
	if ae != 0 {
		i = ad
		goto c
	}
	if n != 0 {
		goto i
	}
	d = 0
	goto a
ax:
	ct = Fn27263(m, 0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ct
	goto ay
an:
	af = bu
	goto ao
}
func Fn27291(m *base.Module, l0 int32, l1 int32) int32 {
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
	aE = Fn27257(m, o, B)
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
func Fn27556(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
