//go:build !arm64 && !amd64

package p95

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p94"
	"unsafe"
)

func Fn813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, aH, c, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, b, aR, L int32
	var N, aS, aT, aU, aV, aW, aX, O, aY, aZ, a0, a1, x, a2, a3, aa int32
	var a4, a5, ab, P, ac, Q, p, q, R, a6, a7, ad, ae, af, y, z int32
	var a8, a9, ba, r, bb, bc, ag, bd, be, bf, bg, ah, A, ai, aj, ak int32
	var al, S, bh, bi, bj, B, bk, f, bl, bm, bn, am, T, an, U, s int32
	var t, V, bo, bp, ao, ap, aq, C, D, bq, br, bs, g, E, u, bt int32
	var bu, ar, bv, bw, bx, by, F, G, as, at, au, W, av, bz, bA, bB int32
	var H, bC, h, X, I, aw, ax, ay, Y, az, bD, bE, bF, J, bG, i int32
	var K, aA, aB, aC, Z, aD, bH, bI, bJ, bK, bL, bM, v, w, l, bN int32
	var bO, n, j, o, bP, bQ, bR, aE, aF, aG, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, e int32
	k = l2
	d = 0
	aH = m.G0
	c = aH - 144
	m.G0 = c
	if l1 == d {
		goto g
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aI != 8 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l0
	Fn8924(m, 8666822, 8192, 8937912, c+128)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	if aK == 0 {
		goto g
	}
	e = d
b:
	m.G0 = c + 144
	return e
g:
	aL = Fn9151(m, l1, c+140)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == -1 {
		e = d
		goto b
	}
	if k != 0 {
		goto o
	}
	aP = Fn9493(m, 1, 80)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	b = aP
p:
	if b == 0 {
		goto q
	}
	L = 32768
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 492
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 493
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b
	if k != 0 {
		goto r
	}
	O = Fn9477(m, 32768)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	if O == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a0 = Fn9485(m, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	x = a0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if x == 0 {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	ab = 8790795
	P = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ac == P {
		y = ab
		z = P
		goto h
	}
	Q = l0 + 1
	p = ab
	q = ac
v:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if R == 0 {
		goto w
	}
	if q == R {
		goto k
	}
	a6 = Fn27806(m, q)
	a = m.M
	a7 = Fn27806(m, R)
	a = m.M
	if a6 == a7 {
		goto k
	}
	y = p
	z = q
h:
	a8 = Fn27806(m, z)
	a = m.M
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ba = Fn27806(m, a9)
	a = m.M
	if a8-ba == 0 {
		goto x
	}
	am = 8790832
	T = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if an == T {
		C = am
		D = T
		goto i
	}
	U = l0 + 1
	s = am
	t = an
y:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if V == 0 {
		goto z
	}
	if t == V {
		goto l
	}
	bo = Fn27806(m, t)
	a = m.M
	bp = Fn27806(m, V)
	a = m.M
	if bo == bp {
		goto l
	}
	C = s
	D = t
i:
	bq = Fn27806(m, D)
	a = m.M
	br = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	bs = Fn27806(m, br)
	a = m.M
	if bq-bs != 0 {
		goto A
	}
	g = 9
	E = -15
	u = -1
	if l1 == 0 {
		n = g
		j = E
		o = u
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch bt - 4 {
	case 0:
		goto B
	case 1, 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	default:
	}
	Fn8924(m, 8666822, 2, 8916456, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	n = g
	j = E
	o = u
c:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	bP = Fn13277(m, b, o, 8, j, n, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(bR)
	aE = 9896944
	aF = bP
F:
	if aF == 0 {
		goto G
	}
A:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		goto H
	}
	Fn9438(m, aG)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	bW = m.ExcPending
	if bW == 0 {
		e = d
		goto b
	}
a:
	return 0
o:
	aN = Fn9514(m, 1, 80)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	b = aN
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = 80
	Fn8924(m, 8666822, 2, 8540876, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	e = d
	goto b
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = b0
	Fn8924(m, 8666822, 2, 8540876, c+112)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = d
	goto b
r:
	N = Fn9436(m, 32768)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	if N == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aW = Fn9436(m, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	x = aW
	goto t
I:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aT
	Fn8924(m, 8666822, 2, 8540876, c+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn27978(m, b)
	a = m.M
	e = d
	goto b
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a2
	Fn8924(m, 8666822, 2, 8540876, c+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k != 0 {
		goto J
	}
	Fn9438(m, aa)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	e = d
	goto b
J:
	Fn27978(m, aa)
	a = m.M
	Fn27978(m, b)
	a = m.M
	e = d
	goto b
G:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bY = Fn9150(m, aE, b, k, 1, bX)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	e = bY
	goto b
K:
	y = ae
	z = P
	goto h
w:
	y = p
	z = q
	goto h
k:
	ad = 1
	ae = p + ad
	af = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if af != 0 {
		Q = Q + ad
		p = ae
		q = af
		goto v
	}
	goto K
x:
	r = -15
	if l1 == 0 {
		f = r
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch bb - 7 {
	case 0:
		goto L
	case 1:
		goto M
	default:
		f = r
	}
d:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bm = Fn13289(m, b, f)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aE = 9896928
	aF = bm
	goto F
m:
	A = Fn11250(m, ah, 8424622, 6)
	a = m.M
	if A == 0 {
		f = r
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if ai == 12 {
		goto N
	}
	al = ai
	S = A
O:
	if al == 4 {
		goto P
	}
	bi = Fn11633(m, S, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	B = bi
Q:
	if 4294967232 < uint32(B-48) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	Fn8924(m, 8666822, 2, 9242109, c+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	f = r
	goto d
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+56))
	bf = m.T0[be].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ah = bf
	goto m
L:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = bc
	goto m
N:
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if ak == 0 {
		f = r
		goto d
	}
	al = ak
	S = aj
	goto O
P:
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	B = bh
	goto Q
R:
	f = B
	goto d
S:
	C = ap
	D = T
	goto i
z:
	C = s
	D = t
	goto i
l:
	ao = 1
	ap = s + ao
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aq != 0 {
		U = U + ao
		s = ap
		t = aq
		goto y
	}
	goto S
e:
	if 4294967284 < uint32(l-10) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	Fn8924(m, 8666822, 2, 9242362, c - -64)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	n = v
	j = w
	o = u
	goto c
C:
	bL = Fn11633(m, l1, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	v = g
	w = E
	l = bL
	goto e
B:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = g
	w = E
	l = bK
	goto e
f:
	X = -15
	I = Fn11250(m, F, 8424622, 6)
	a = m.M
	if I == 0 {
		i = X
		goto j
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if aw == 12 {
		goto U
	}
	Y = I
	az = aw
V:
	if az == 4 {
		goto W
	}
	bE = Fn11633(m, Y, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	J = bE
X:
	if 4294967248 < uint32(J-32) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = J
	Fn8924(m, 8666822, 2, 9242109, c+80)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	i = X
j:
	K = Fn11250(m, F, 8713665, 5)
	a = m.M
	if K == 0 {
		n = h
		j = i
		o = u
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if aA == 12 {
		goto Z
	}
	Z = K
	aD = aA
aa:
	if aD == 4 {
		goto ab
	}
	bI = Fn11633(m, Z, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	v = h
	w = i
	l = bI
	goto e
n:
	G = Fn11250(m, F, 8397539, 6)
	a = m.M
	if G == 0 {
		h = g
		goto f
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if as == 12 {
		goto ac
	}
	W = G
	av = as
ad:
	if av == 4 {
		goto ae
	}
	bA = Fn11633(m, W, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	H = bA
af:
	if 4294967286 < uint32(H-10) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = H
	Fn8924(m, 8666822, 2, 9242063, c+96)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	h = g
	goto f
E:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+56))
	bx = m.T0[bw].(func(*base.Module, int32) int32)(m, ar)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	F = bx
	goto n
D:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = bu
	goto n
ac:
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if au == 0 {
		h = g
		goto f
	}
	W = at
	av = au
	goto ad
ae:
	bz = *(*int32)(unsafe.Add(a, uint32(W)))
	H = bz
	goto af
ag:
	h = H
	goto f
U:
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if ay == 0 {
		i = X
		goto j
	}
	Y = ax
	az = ay
	goto V
W:
	bD = *(*int32)(unsafe.Add(a, uint32(Y)))
	J = bD
	goto X
Y:
	i = J
	goto j
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if aC == 0 {
		n = h
		j = i
		o = u
		goto c
	}
	Z = aB
	aD = aC
	goto aa
ab:
	bH = *(*int32)(unsafe.Add(a, uint32(Z)))
	v = h
	w = i
	l = bH
	goto e
T:
	n = v
	j = w
	o = l
	goto c
H:
	Fn27978(m, aG)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn27978(m, bS)
	a = m.M
	Fn27978(m, b)
	a = m.M
	e = d
	goto b
}
func Fn1423(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, br, d, bs, bt, aG, aH, bu, bv, bw, A, bx, e, by, c, bz int32
	var aI, aJ, aK, aL, B, aM, aN, bA, C, bB, J, K, aO, L, aP, N int32
	var aQ, l, b, bC, bD, bE, bF, bG, bH, bI, aR, aS, bJ, bK, bL, bM int32
	var bN, aT, O, bO, bP, aU, n, i, bQ, P, Q, R, S, aV, bR, aW int32
	var o, T, U, V, W, X, Y, aX, bS, aY, p, g, aZ, a0, q, bT int32
	var Z, aa, ab, ac, ad, a1, bU, a2, r, ae, af, ag, ah, ai, aj, a3 int32
	var bV, a4, s, a5, bW, bX, a6, ak, a7, bY, al, a8, a9, am, ba, bb int32
	var bZ, b0, bc, an, bd, b1, ao, be, bf, ap, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, bg, D, aq, ca, ar, as, at, au, bh, cb, bi, t, E, bj int32
	var bk, F, cc, av, aw, ax, ay, bl, cd, bm, u, G, bn, h, v, ce int32
	var cf, cg, ch, ci, cj, bo, bp, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var az, aA, aB, aC, aD, aE, aF, ct, cu, cv, w, H, j, I, k, cw int32
	var x, y, cx, bq, cy, cz, cA, z int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bD, bH, bJ, bL, bO, bW, bZ, b3, b6, b8, ce, cg, ci, ck, cm, cp
	f = 0
	br = m.G0
	d = br - 16
	m.G0 = d
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bs != 0 {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(aG-16)))
	if aH == 0 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(aH)))
	bx = m.G0
	e = bx - 48
	m.G0 = e
	if A == 0 {
		w = l1
		H = l2
		j = f
		I = e
		k = d
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if by == 18 {
		w = l1
		H = l2
		j = f
		I = e
		k = d
		goto n
	}
	c = Fn12132(m, 50)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if c == 0 {
		w = l1
		H = l2
		j = f
		I = e
		k = d
		goto n
	}
	aI = f
	aJ = A
	aK = f
v:
	aL = aK + 4
	B = aI + 1
	aM = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if aM != 0 {
		aI = B
		aJ = aM
		aK = aL
		goto v
	}
	aN = 0
	if 1073741823 < uint32(B) {
		aA = l1
		aB = l2
		aC = aN
		aD = f
		aE = e
		aF = d
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	C = m.T0[bA].(func(*base.Module, int32) int32)(m, aL)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if C == 0 {
		aA = l1
		aB = l2
		aC = aN
		aD = f
		aE = e
		aF = d
		goto o
	}
	if B != 0 {
		goto w
	}
x:
	cr = Fn12134(m, c)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	az = cr
p:
	aA = l1
	aB = l2
	aC = az
	aD = C
	aE = e
	aF = d
o:
	Fn12135(m, c)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[cu].(func(*base.Module, int32))(m, aD)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	w = aA
	H = aB
	j = aC
	I = aE
	k = aF
n:
	m.G0 = I + 48
	if j == 0 {
		goto y
	}
	x = Fn27955(m, j)
	a = m.M
	y = Fn9485(m, x&-8+24)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	bq = y + 16
	if x != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(x+bq))) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 262
	cz = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[cz].(func(*base.Module, int32))(m, j)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	z = k
f:
	m.G0 = z + 16
	return
t:
	Fn9523(m)
	a = m.M
	bt = m.ExcPending
	if bt == 0 {
		z = d
		goto f
	}
a:
	return
u:
	bu = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	Fn11869(m, 0, 9034556, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	z = d
	goto f
B:
	az = 0
	goto p
w:
	J = C
	K = A
	aO = f
C:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	L = aO + 1
	aP = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aP == 0 {
		goto D
	}
	if uint32(L) < uint32(B) {
		J = J + 4
		K = aP
		aO = L
		goto C
	}
D:
	N = L
q:
	aQ = 1
	l = N - aQ
	b = *(*int32)(unsafe.Add(a, uint32(C+l<<2)))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch bC - aQ {
	case 0:
		goto E
	case 1:
		goto F
	case 2, 3:
		goto G
	default:
		goto B
	case 6:
		goto H
	case 7:
		goto I
	case 8, 12:
		goto J
	}
K:
	goto x
b:
	if l != 0 {
		N = l
		goto q
	}
	goto K
F:
	ci = Fn12146(m, c, 9136401)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bo == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if bp == 0 {
		goto r
	}
	ck = Fn12146(m, c, bp)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = Fn12146(m, c, 9158226)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
r:
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cp = Fn12146(m, c, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	ce = Fn27917(m, e+16, 30, 9005923, e)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = Fn12146(m, c, e+16)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
c:
	if h <= 0 {
		goto b
	}
	v = h
	goto d
H:
	b3 = Fn12146(m, c, 9270830)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b6 = Fn12146(m, c, b5)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = Fn12146(m, c, 9257411)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bg != 0 {
		goto L
	}
M:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bk == 0 {
		goto b
	}
	F = bk
N:
	cc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cc == 7 {
		goto O
	}
	G = 0
P:
	if G != 0 {
		h = G
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if bn != 0 {
		F = bn
		goto N
	}
	h = G
	goto c
G:
	bZ = Fn12146(m, c, 9250920)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bc != 0 {
		goto Q
	}
R:
	bf = b
S:
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	if ap == 0 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if 2 <= uint32(b2-3) {
		bf = ap
		goto S
	}
	v = 1
	goto d
I:
	bW = Fn12146(m, c, 9251152)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a6 != 0 {
		goto T
	}
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a9 == 0 {
		goto b
	}
	am = a9
V:
	ba = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if bb == 0 {
		goto W
	}
	if ba != 8 {
		am = bb
		goto V
	}
W:
	h = base.B2i32(ba == 8)
	goto c
E:
	bH = Fn12146(m, c, 9215187)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aR != 0 {
		goto X
	}
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aT = bN
	O = 1
Z:
	bO = Fn12146(m, c, aT)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aU != 0 {
		goto aa
	}
ab:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a0 == 0 {
		goto b
	}
	q = a0
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bT != 1 {
		goto g
	}
	Z = 1
	if O == 0 {
		v = Z
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aa == ab {
		goto ad
	}
	if aa == 0 {
		goto ae
	}
	if ab == 0 {
		goto af
	}
	ac = aa
	ad = ab
ag:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a1 != bU {
		goto ah
	}
	a2 = 1
	if a1 != 0 {
		ac = ac + a2
		ad = ad + a2
		goto ag
	}
	r = 1
h:
	if r == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+36))
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ae == af {
		v = Z
		goto d
	}
	if ae == 0 {
		goto g
	}
	if af == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if ag == ah {
		goto ai
	}
	if ag == 0 {
		goto aj
	}
	if ah == 0 {
		goto ak
	}
	ai = ag
	aj = ah
al:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if a3 != bV {
		goto am
	}
	a4 = 1
	if a3 != 0 {
		ai = ai + a4
		aj = aj + a4
		goto al
	}
	s = 1
i:
	if s != 0 {
		v = Z
		goto d
	}
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if a5 != 0 {
		q = a5
		goto ac
	}
	goto b
J:
	if l != 0 {
		N = l
		goto q
	}
	bD = Fn12146(m, c, 9215187)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn12134(m, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	az = bF
	goto p
X:
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if aS == 0 {
		goto an
	}
	bJ = Fn12146(m, c, aS)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = Fn12146(m, c, 9158226)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto Y
an:
	aT = 9226329
	O = 0
	goto Z
ao:
	h = g + 1
	goto c
aa:
	n = aU
	i = 0
ap:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bQ != 1 {
		g = i
		goto e
	}
	if O == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if P == Q {
		goto aq
	}
	if P == 0 {
		goto ar
	}
	if Q == 0 {
		goto as
	}
	R = P
	S = Q
at:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aV != bR {
		goto au
	}
	aW = 1
	if aV != 0 {
		R = R + aW
		S = S + aW
		goto at
	}
	o = 1
j:
	if o == 0 {
		g = i
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+36))
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if T == U {
		goto s
	}
	if T == 0 {
		g = i
		goto e
	}
	if U == 0 {
		g = i
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if V == W {
		goto av
	}
	if V == 0 {
		goto aw
	}
	if W == 0 {
		goto ax
	}
	X = V
	Y = W
ay:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aX != bS {
		goto az
	}
	aY = 1
	if aX != 0 {
		X = X + aY
		Y = Y + aY
		goto ay
	}
	p = 1
k:
	if p == 0 {
		g = i
		goto e
	}
s:
	g = i + 1
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if aZ != 0 {
		n = aZ
		i = g
		goto ap
	}
	if g != 0 {
		goto ao
	}
	goto ab
aq:
	o = 1
	goto j
ar:
	o = 0
	goto j
as:
	o = 0
	goto j
au:
	o = 0
	goto j
av:
	p = 1
	goto k
aw:
	p = 0
	goto k
ax:
	p = 0
	goto k
az:
	p = 0
	goto k
ad:
	r = 1
	goto h
ae:
	r = 0
	goto h
af:
	r = 0
	goto h
ah:
	r = 0
	goto h
ai:
	s = 1
	goto i
aj:
	s = 0
	goto i
ak:
	s = 0
	goto i
am:
	s = 0
	goto i
aA:
	h = al + 1
	goto c
T:
	ak = a6
	a7 = 0
aB:
	bY = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = a7 + base.B2i32(bY == 8)
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	if a8 != 0 {
		ak = a8
		a7 = al
		goto aB
	}
	if al != 0 {
		goto aA
	}
	goto U
aC:
	h = ao + 1
	goto c
Q:
	an = bc
	bd = 0
aD:
	b1 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = bd + base.B2i32(uint32(b1-3) < 2)
	be = *(*int32)(unsafe.Add(a, uint32(an)+28))
	if be != 0 {
		an = be
		bd = ao
		goto aD
	}
	if ao != 0 {
		goto aC
	}
	goto R
aE:
	h = E + 1
	goto c
L:
	D = bg
	aq = 0
aF:
	ca = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ca == 7 {
		goto aG
	}
	E = aq
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if bj != 0 {
		D = bj
		aq = E
		goto aF
	}
	if E != 0 {
		goto aE
	}
	goto M
aG:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ar == as {
		goto aI
	}
	if ar == 0 {
		goto aJ
	}
	if as == 0 {
		goto aK
	}
	at = ar
	au = as
aL:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bh != cb {
		goto aM
	}
	bi = 1
	if bh != 0 {
		at = at + bi
		au = au + bi
		goto aL
	}
	t = 1
l:
	E = aq + base.B2i32(t != 0)
	goto aH
aI:
	t = 1
	goto l
aJ:
	t = 0
	goto l
aK:
	t = 0
	goto l
aM:
	t = 0
	goto l
O:
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if av == aw {
		goto aN
	}
	if av == 0 {
		goto aO
	}
	if aw == 0 {
		goto aP
	}
	ax = av
	ay = aw
aQ:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bl != cd {
		goto aR
	}
	bm = 1
	if bl != 0 {
		ax = ax + bm
		ay = ay + bm
		goto aQ
	}
	u = 1
m:
	G = base.B2i32(u != 0)
	goto P
aN:
	u = 1
	goto m
aO:
	u = 0
	goto m
aP:
	u = 0
	goto m
aR:
	u = 0
	goto m
y:
	if H == 0 {
		z = k
		goto f
	}
	Fn1201(m, 11, 1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	z = k
	goto f
z:
	base.MemoryCopy(m, bq, j, x)
	goto A
}
func Fn2207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, U, V, k, W, X, l, Y, Z, n, aa, ab, o, ac, ad int32
	var p, ae, af, q, ag, ah, r, ai, aj, s, ak, al, t, am, an, u int32
	var ao, ap, v, aq, ar, w, as, at, x, au, av, y, aw, ax, z, ay int32
	var az, A, d, e, f, B, g, b, aA, aB, C, D, h, aC, aD, E int32
	var F, aE, aF, G, H, I, J, aG, c, K, L, N, aH, O, aI, P int32
	var aJ, Q, R, aK, aL, aM, S, T int32
	i = 0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(j)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	V = j ^ U
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(V)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(k)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	X = k ^ W
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(X)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(l)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	Z = l ^ Y
	*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(Z)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(n)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	ab = n ^ aa
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(ab)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(o)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	ad = o ^ ac
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ad)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(p)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	af = p ^ ae
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(af)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(q)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	ah = q ^ ag
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(ah)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(r)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	aj = r ^ ai
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(aj)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(s)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	al = s ^ ak
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(al)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(t)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	an = t ^ am
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(an)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(u)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	ap = u ^ ao
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(ap)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(v)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	ar = v ^ aq
	*(*uint8)(unsafe.Add(a, uint32(l0)+43)) = uint8(ar)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(w)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	at = w ^ as
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(at)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(x)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	av = x ^ au
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(av)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(y)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	ax = y ^ aw
	*(*uint8)(unsafe.Add(a, uint32(l0)+46)) = uint8(ax)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(z)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	az = z ^ ay
	*(*uint8)(unsafe.Add(a, uint32(l0)+47)) = uint8(az)
	d = i
	f = i
	A = d
	e = f
	for {
		B = A & 255
		g = 0
		for {
			b = l0 + g
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[3]))))
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			C = aA ^ aB
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
			D = b + 1
			h = 255
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(C&h)+uint32(_consts[3]))))
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
			E = aC ^ aD
			*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(E)
			F = b + 2
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(E&h)+uint32(_consts[3]))))
			aF = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
			G = aE ^ aF
			*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(G)
			H = G & h
			I = g + 3
			if I != 48 {
				B = H
				g = I
				continue
			}
			break
			break
		}
		J = e + 1
		if J != 18 {
			d = H + e
			f = J
			A = d
			e = f
			continue
		}
		break
		break
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+63)))
	c = 0
	K = aG
	for {
		L = l0 + c
		N = L + 48
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		O = l1 + c
		aI = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
		P = 255
		aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI^K&P)+uint32(_consts[3]))))
		Q = aH ^ aJ
		*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(Q)
		R = L + 49
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
		aL = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
		aM = int32(*(*uint8)(unsafe.Add(a, uint32((aL^Q)&P)+uint32(_consts[3]))))
		S = aK ^ aM
		*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(S)
		T = c + 2
		if T != 16 {
			c = T
			K = S
			continue
		}
		break
		break
	}
	return
}
func Fn2672(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, aD, b, aE, aF, aG, aH, O, aI, aJ, s, aK, aL, aM, aN, P int32
	var aO, A, Q, aP, R, aQ, S, aR, aS, aT, aU, c, aV, aW, aX, aY int32
	var aZ, a0, a1, B, a2, t, T, U, k, a3, V, a4, u, a5, a6, a7 int32
	var W, a8, X, a9, Y, ba, Z, bb, l, bc, bd, aa, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, f, ab, ac, bn, bo, h, ad, bp, bq, C, v int32
	var ae, br, i, D, E, bs, n, bt, bu, bv, F, bw, bx, by, bz, bA int32
	var bB, af, G, bC, o, H, I, ag, ah, bD, bE, bF, ai, bG, aj, ak int32
	var al, am, J, an, bH, ao, p, bI, bJ, bK, bL, w, bM, K, d, ap int32
	var bN, g, x, aq, bO, bP, q, ar, as, at, au, y, bQ, r, bR, bS int32
	var bT, bU, bV, bW, bX, bY, L, bZ, b0, b1 int32
	var b2, av, aw, ax, ay, az, aA, N, aB, aC, e int64
	var z, b3 float64
	_, _, _, _, _ = aV, a9, bz, bV, b0
	j = 0
	aD = m.G0
	b = aD - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = j
	Fn2371(m, j)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 236
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 220
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 216
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 232
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 228
	if aG == 8 {
		goto p
	}
	O = 0
q:
	aI = Fn9561(m, aF, O, 9286311, b+16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == -1 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if s != 0 {
		goto r
	}
s:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+216))
	A = *(*int32)(unsafe.Add(a, uint32(aO)))
	Q = A - 16
	Fn2371(m, Q)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	R = A - 8
	aQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if aQ == 0 {
		goto t
	}
	aS = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+156)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 24307284
	aT = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+228))
	c = A - 12
	aV = Fn2390(m, b+152, aT, aU, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[5])) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < aY {
		L = 8926580
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if aZ == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	B = b + 224
	a2 = m.G0
	t = a2 - 16
	m.G0 = t
	T = 1
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if U < 0 {
		u = T
		goto h
	}
	if uint32(a1) < uint32(U) {
		u = T
		goto h
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	Fn26911(m, k, k, t+12, a0, a3, c)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(V != 15)&base.B2i32(k < V) != 0 {
		u = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	u = 1
h:
	m.G0 = t + 16
	if u != 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[5])) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6 <= 0 {
		goto g
	}
	L = 8480684
k:
	Fn2379(m, Q, L)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
u:
	b0 = Fn26647(m, b+152)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
j:
	m.G0 = b + 240
	return
a:
	return
p:
	O = l0 + 16
	goto q
r:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aK == 4 {
		goto v
	}
	aM = Fn11633(m, s, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	P = aM
w:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = P
	goto s
v:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	P = aL
	goto w
t:
	S = 0
	Fn11869(m, S, 8597536, S)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto j
g:
	a7 = Fn27818(m, 1, 0)
	a = m.M
	W = Fn9494(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	X = 1
	a9 = Fn27818(m, X, 9128942)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if 3 <= uint32(Y-X) {
		goto x
	}
	l = Fn23174(m, b+56)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 23988876
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	aa = *(*int32)(unsafe.Add(a, uint32(R)))
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+80))
	m.T0[bf].(func(*base.Module, int32, int32, int32, int32))(m, aa, b+152, l, b+44)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 <= bh {
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(b)+236))
	switch bj - 1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
d:
	bz = Fn23181(m, l)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bB == 0 {
		goto c
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+156)))
	G = base.I32_extend16_s(af)
	if af&17 != 0 {
		w = 0
		goto l
	}
	if G&2 == 0 {
		goto C
	}
	w = b + 158
l:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if G < 0 {
		goto D
	}
	K = G >> 5
E:
	d = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ap = 0
	bN = m.G0
	g = bN - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ap
	if d < ap {
		y = d
		goto m
	}
	if K < d {
		y = d
		goto m
	}
	x = 0
	if d == x {
		q = x
		goto i
	}
	if K <= d {
		q = d
		goto i
	}
	aq = w + d<<1
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(aq-2))))
	if bO&64512 != 55296 {
		q = d
		goto i
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	q = d - base.B2i32(bP&64512 == 56320)
i:
	Fn26913(m, x, x, g+12, w, q, g+8)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < as {
		goto F
	}
	at = ar
G:
	if as != 15 {
		goto H
	}
	au = ar
I:
	y = au
m:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	r = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if bR != 0 {
		goto J
	}
	Fn11797(m, r+8)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 4
	bU = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bU
c:
	bV = Fn27818(m, 1, W)
	a = m.M
	Fn9438(m, W)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[5])) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if bY <= 0 {
		goto u
	}
	L = 8925431
	goto k
C:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	w = bL
	goto l
K:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bC == 8 {
		goto L
	}
	Fn9533(m, 3, 8940015, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto c
x:
	if Y == 4 {
		goto K
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ba == 8 {
		goto M
	}
	Z = 3
N:
	Fn9533(m, Z, 8470271, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto c
M:
	Z = 2
	goto N
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = 9
	goto d
B:
	b3 = Fn23185(m, l, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = b3
	goto d
A:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm <= 0 {
		goto O
	}
P:
	e = 0
b:
	if uint64(e-2147483648) <= 18446744069414584319 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(e)
	goto d
z:
	bk = Fn23184(m, l, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = bk
	goto d
O:
	f = l
R:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ab != 6 {
		goto S
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if F == 0 {
		goto T
	}
	bw = Fn12103(m, F, 24307492, 23905572, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		f = F + 8
		goto R
	}
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	goto P
S:
	switch ab - 1 {
	case 0:
	case 1, 4:
		goto V
	default:
		goto U
	}
	z = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_gt(z, float64(9.223372036854776e+18)) != 0 {
		goto W
	}
	if base.F64_lt(z, float64(-9.223372036854776e+18)) != 0 {
		goto X
	}
	if base.F64_gt(base.F64_abs(z), float64(9.007199254740992e+15)) == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ac == 0 {
		goto n
	}
	bn = Fn23569(m, ac, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	bu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+16)))
	if bv&1 != 0 {
		goto Z
	}
	aC = 9223372036854775807
aa:
	e = aC
	goto b
V:
	b2 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	e = b2
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	e = 9223372036854775807
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	e = int64(-9223372036854775807 - 1)
	goto b
n:
	e = base.I64_trunc_sat_f64_s(z)
	goto b
Y:
	h = *(*int32)(unsafe.Add(a, uint32(f)+20))
	av = 0
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+44))
	C = bp + bq
	v = ad + C - 1
	if 0 <= v {
		goto ab
	}
	N = av
ac:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bt&1 != 0 {
		goto ad
	}
	aB = N
ae:
	e = aB
	goto b
ab:
	ae = 2
	aw = *(*int64)(unsafe.Add(a, uint32(h)+48))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h)+56)))
	i = v - C
	ax = av
	D = v<<(uint(ae)%32) - C<<(uint(ae)%32)
	ay = base.I64_extend_i32_u(v) + 1
af:
	if br&1 != 0 {
		goto ag
	}
	if 15 < uint32(i) {
		n = 0
		goto e
	}
	n = base.I32_wrap_i64(int64(uint64(aw)>>(uint(base.I64_extend_i32_u(D))%64))) & 15
e:
	az = base.I64_extend8_s(base.I64_extend_i32_u(n)) + ax*10
	aA = ay - 1
	if 0 < aA {
		i = i - 1
		ax = az
		D = D - 4
		ay = aA
		goto af
	}
	N = az
	goto ac
ag:
	E = 0
	if i < E {
		n = E
		goto e
	}
	if ad <= i {
		n = E
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(aw)))))
	n = bs
	goto e
ad:
	aB = 0 - N
	goto ae
Z:
	aC = int64(-9223372036854775807 - 1)
	goto aa
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	e = 0
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i64_s(e)
	goto d
L:
	o = b + 56
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	if H == 0 {
		goto ah
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ag != 1 {
		goto ai
	}
	am = I
aj:
	J = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if o != 0 {
		goto ak
	}
al:
	if J == 0 {
		goto am
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p = bH + 16
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	bI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	Fn9533(m, 2, 8941113, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto c
o:
	ao = 9355702
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	p = ao
	goto f
ah:
	if o != 0 {
		goto o
	}
	p = 9355702
	goto f
an:
	if o != 0 {
		goto o
	}
	p = 9355702
	goto f
ai:
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+24)))
	if bD&252 == 204 {
		goto ao
	}
	aj = I
	ak = ag
ap:
	al = 1
	if uint32(al) < uint32((ak-al)&255) {
		goto an
	}
	am = aj
	goto aj
ao:
	bE = *(*int32)(unsafe.Add(a, _consts[7]))
	bF = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(bE+bF<<2)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = ai
	ak = bG
	goto ap
ak:
	if J != 0 {
		goto aq
	}
	an = 9355702
ar:
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	goto al
aq:
	an = 9158084
	goto ar
am:
	p = 9355702
	goto f
D:
	K = bM
	goto E
F:
	at = q
	goto G
H:
	au = at
	goto I
J:
	Fn9634(m, r, y)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, az, o, K, L, N, O, r, P, Q, R, A, s, S, T, p int32
	var U, t, u, e, v, n, V, aA, W, aB, X, Y, aC, B, Z, aa int32
	var ab, aD, C, ac, aE, ad, aF, D, ae, af, f, aG, aH, g, w, d int32
	var j, ag, ah, aI, b, x, ai, aj, aJ, aK, aL, aM, ak, aN, al, E int32
	var am, an, k, l, aO, aP, c, ao, F, aQ, h, y, aR, q, aS, ap int32
	var aT, aq, G, ar, as, z, at, aU, au, av, aV, H, aw, ax, I, J int32
	var aW, ay int32
	i = l1 + l2
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if az&8 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if o == 0 {
		w = l1
		goto h
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+129)))
	L = K & 240
	if L != 224 {
		goto k
	}
	N = 3
l:
	O = K & 224
	if O == 192 {
		goto m
	}
	r = N
n:
	P = 0
	Q = base.B2i32(l2 != P)
	R = l0 + 129
	if l2 == P {
		goto o
	}
	if uint32(r) <= uint32(o) {
		goto p
	}
	A = o
	s = l1
q:
	S = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if -65 < S {
		g = s
		goto b
	}
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = A + T
	*(*uint8)(unsafe.Add(a, uint32(A+R))) = uint8(S)
	p = s + T
	U = base.B2i32(uint32(p) < uint32(i))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if uint32(r) <= uint32(t) {
		u = t
		e = p
		v = U
		goto f
	}
	if uint32(p) < uint32(i) {
		A = t
		s = p
		goto q
	}
	u = t
	e = p
	v = U
f:
	if u != r {
		goto r
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if n&224 == 192 {
		goto s
	}
	if O == 192 {
		g = e
		goto b
	}
	if n&240 == 224 {
		goto t
	}
	if L == 224 {
		g = e
		goto b
	}
	if n&248 != 240 {
		g = e
		goto b
	}
	ab = 6
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+130)))
	C = 63
	ac = n<<18&1835008 | aD&C<<12
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+131)))
	ad = ac | aE&C<<(uint(ab)%32)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+132)))
	D = ad | aF&C
	if D&2097120 == 128 {
		f = ab
		goto c
	}
	if ad&2095104 == 55296 {
		goto u
	}
	ae = 36
	if uint32(D-64976) < 32 {
		f = ae
		goto c
	}
	af = 65534
	if D&af != af {
		g = e
		goto b
	}
	if 1114111 < uint32(ac) {
		g = e
		goto b
	}
	f = ae
c:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, aG, l1, f)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto g
	}
	g = e
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	w = g
h:
	if uint32(i) <= uint32(w) {
		goto e
	}
	d = w
v:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ag = base.I32_extend8_s(j)
	if 0 <= ag {
		goto w
	}
	if j&224 == 192 {
		b = 2
		goto i
	}
	if j&240 == 224 {
		b = 3
		goto i
	}
	if j&248 != 240 {
		c = 1
		goto a
	}
	b = 4
i:
	x = i - d
	if uint32(x) < uint32(b) {
		goto x
	}
	switch j - 237 {
	case 0:
		goto y
	case 1:
		goto j
	case 2:
		goto z
	default:
	}
	if j != 194 {
		goto j
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 159 < uint32(ai) {
		c = b
		goto a
	}
	if ai&32 != 0 {
		c = b
		goto a
	}
	k = 6
	l = b
d:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, aO, d, k)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto g
	}
	c = l
a:
	ao = d + c
	if uint32(ao) < uint32(i) {
		d = ao
		goto v
	}
e:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = F
	*(*uint8)(unsafe.Add(a, uint32(l0)+128)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = i
	if l2 != 0 {
		goto A
	}
	ay = F
B:
	return ay
k:
	N = 4
	goto l
m:
	r = 2
	goto n
r:
	if v == 0 {
		goto e
	}
	w = e
	goto h
o:
	u = o
	e = l1
	v = Q
	goto f
p:
	u = o
	e = l1
	v = Q
	goto f
s:
	V = 6
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+130)))
	if n<<(uint(V)%32)&1984|aA&32 == 128 {
		f = V
		goto c
	}
	g = e
	goto b
t:
	W = 6
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+130)))
	X = 63
	Y = n<<12&61440 | aB&X<<(uint(W)%32)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+131)))
	B = Y | aC&X
	if B&65504 == 128 {
		f = W
		goto c
	}
	if Y&63488 == 55296 {
		goto C
	}
	Z = 36
	if uint32(B-64976) < 32 {
		f = Z
		goto c
	}
	aa = 65534
	if B&aa == aa {
		f = Z
		goto c
	}
	g = e
	goto b
C:
	f = 40
	goto c
u:
	f = 40
	goto c
g:
	return 0
w:
	ah = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))))
	if aI == 0 {
		c = ah
		goto a
	}
	k = 6
	l = ah
	goto d
x:
	if x != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = x
	goto e
D:
	base.MemoryCopy(m, l0+129, d, x)
	goto E
j:
	if 4 < uint32((ag+16)&255) {
		c = b
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aM != 191 {
		c = b
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ak&254 != 190 {
		c = b
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	al = j<<18&1835008 | aN&63<<12
	E = al | ak | 4032
	if E&2095104 == 55296 {
		goto F
	}
	am = 36
	if uint32(E-64976) < 32 {
		k = am
		l = b
		goto d
	}
	an = 65534
	if E&an != an {
		c = b
		goto a
	}
	if 1114111 < uint32(al) {
		c = b
		goto a
	}
	k = am
	l = b
	goto d
z:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch aJ - 183 {
	case 0:
		goto G
	default:
		c = b
		goto a
	case 8:
		goto H
	}
y:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(aj) < 160 {
		c = b
		goto a
	}
	if aj&32 == 0 {
		c = b
		goto a
	}
	k = 40
	l = b
	goto d
H:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aL&254 != 190 {
		c = b
		goto a
	}
	k = 36
	l = b
	goto d
G:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 32 <= uint32((aK+112)&255) {
		c = b
		goto a
	}
	k = 36
	l = b
	goto d
F:
	k = 40
	l = b
	goto d
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h = l1
	y = aQ
I:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, i)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto g
	}
	if uint32(h) < uint32(q) {
		goto J
	}
	I = h
	J = y
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = J
	if uint32(I) < uint32(i) {
		h = I
		y = J
		goto I
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ay = aW
	goto B
J:
	if (q-h)&1 != 0 {
		goto L
	}
	G = y
	ar = h
M:
	if h != q-1 {
		goto N
	}
	ax = G
O:
	I = q
	J = ax
	goto K
L:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if ap != 10 {
		goto P
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aT + 1
	aq = 0
Q:
	G = aq
	ar = h + 1
	goto M
P:
	aq = y + base.B2i32(-65 < ap)
	goto Q
N:
	as = G
	z = ar
R:
	at = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if at == 10 {
		goto S
	}
	au = as + base.B2i32(-65 < at)
T:
	av = int32(*(*int8)(unsafe.Add(a, uint32(z+1))))
	if av != 10 {
		goto U
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aV + 1
	H = 0
V:
	aw = z + 2
	if aw != q {
		as = H
		z = aw
		goto R
	}
	ax = H
	goto O
S:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aU + 1
	au = 0
	goto T
U:
	H = au + base.B2i32(-65 < av)
	goto V
}
func Fn3708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, p, f, d, q, r, s, t, u, v, g, e, w, x, y, z int32
	var A, B, C, D, h, i, j, k, E, l, n, F, o, b int32
	_, _ = p, B
	if l0 == 92 {
		goto c
	}
	if l0 == 39 {
		goto c
	}
	if l0 == 34 {
		goto c
	}
	if 92 < uint32(l0-33) {
		goto c
	}
	if l4&1 != 0 {
		return l0 + 65248
	}
c:
	if l4&2 == 0 {
		goto r
	}
	if !(25 < uint32(l0&-33-65)) {
		return l0 + 65248
	}
r:
	if 9 < uint32(l0-48) {
		goto s
	}
	if l4&4 != 0 {
		return l0 + 65248
	}
s:
	if l0 != 32 {
		goto t
	}
	if l4&8 != 0 {
		return 12288
	}
t:
	if l4&48 == 0 {
		goto g
	}
	c = l0 - 65377
	p = base.B2i32(62 < uint32(c))
	if 62 < uint32(c) {
		goto k
	}
	f = 65552
	if l4&f != f {
		goto k
	}
	d = l0 - 65376
	if 62 < uint32(l1-65377) {
		goto d
	}
	if l1 == 65438 {
		goto u
	}
	if l1 != 65439 {
		goto d
	}
	if 4 < uint32(l0-65418) {
		goto d
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))))
	return u + 12290
g:
	if l4&64 == 0 {
		goto e
	}
	h = 65509
	if l0 <= 125 {
		goto v
	}
	if l0 != 126 {
		goto w
	}
x:
	return 65507
k:
	if 62 < uint32(c) {
		goto l
	}
	g = 65568
	if l4&g != g {
		goto l
	}
	e = l0 - 65376
	if 62 < uint32(l1-65377) {
		goto f
	}
	if l1 == 65438 {
		goto y
	}
	if l1 != 65439 {
		goto f
	}
	if 4 < uint32(l0-65418) {
		goto f
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))))
	return z + 12290
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))))
	return v | 12288
u:
	if base.B2i32(4 < uint32(l0-65418))&base.B2i32(15 <= uint32(l0-65398)) == 0 {
		goto z
	}
	if d != 19 {
		goto d
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(s)
	return 12532
z:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))))
	return r + 12289
l:
	B = base.B2i32(62 < uint32(c))
	if 62 < uint32(c) {
		goto m
	}
	if l4&16 == 0 {
		goto m
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))))
	return C | 12288
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))))
	return A | 12288
y:
	if base.B2i32(4 < uint32(l0-65418))&base.B2i32(15 <= uint32(l0-65398)) != 0 {
		goto f
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))))
	return x + 12289
m:
	if 62 < uint32(c) {
		goto g
	}
	if l4&32 == 0 {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))))
	return D | 12288
a:
	return b
e:
	if l4&3840 == 0 {
		goto h
	}
	i = l4 & 256
	if l0 == 65340 {
		goto b
	}
	if l0 == 65287 {
		goto b
	}
	if l0 == 65282 {
		goto b
	}
	if 92 < uint32(l0-65281) {
		goto b
	}
	if i == 0 {
		goto b
	}
	return l0 - 65248
A:
	if l0 == 92 {
		b = h
		goto a
	}
	goto e
B:
	return 8221
C:
	return 8217
v:
	switch l0 - 34 {
	case 0:
		goto B
	case 1, 2, 3, 4:
		goto e
	case 5:
		goto C
	default:
		goto A
	}
w:
	if l0 == 165 {
		b = h
		goto a
	}
	if l0 != 8254 {
		goto e
	}
	goto x
h:
	if l4&12288 == 0 {
		goto i
	}
	if 83 < uint32(l0-12449) {
		goto n
	}
	if l4&4096 == 0 {
		goto n
	}
	j = l0 << 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))))
	if k != 0 {
		goto D
	}
E:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))))
	return E | 65280
b:
	if l4&512 == 0 {
		goto F
	}
	if base.B2i32(25 < uint32(l0-65345))&base.B2i32(26 <= uint32(l0-65313)) == 0 {
		return l0 - 65248
	}
F:
	if 9 < uint32(l0-65296) {
		goto G
	}
	if l4&1024 != 0 {
		return l0 - 65248
	}
G:
	if l0 != 12288 {
		goto H
	}
	if l4&2048 != 0 {
		return 32
	}
H:
	if l0 != 8722 {
		goto h
	}
	if i == 0 {
		goto h
	}
	return 45
i:
	if l4&32896 == 0 {
		goto j
	}
	if l4&128 == 0 {
		goto o
	}
	if base.B2i32(1 < uint32(l0-12445))&base.B2i32(83 <= uint32(l0-12353)) != 0 {
		goto o
	}
	return l0 + 96
n:
	if 82 < uint32(l0-12353) {
		goto p
	}
	if l4&8192 == 0 {
		goto p
	}
	l = l0 << 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[15]))))
	if n != 0 {
		goto I
	}
J:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[16]))))
	return F | 65280
D:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k | 65280
	goto E
p:
	switch l0 - 12289 {
	case 0:
		b = 65380
		goto a
	case 1:
		goto K
	case 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto i
	case 11:
		goto L
	case 12:
		goto M
	default:
	}
	switch l0 - 12443 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	switch l0 - 12539 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
		goto i
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l3))) = n | 65280
	goto J
P:
	return 65381
Q:
	return 65392
O:
	return 65439
N:
	return 65438
M:
	return 65379
L:
	return 65378
K:
	return 65377
j:
	if l4&16384 == 0 {
		goto R
	}
	o = 92
	switch l0 - 65507 {
	case 0:
		goto q
	case 1:
		goto S
	case 2:
		b = o
		goto a
	default:
	}
	if l0 == 8254 {
		goto q
	}
	if l0 == 65340 {
		b = o
		goto a
	}
S:
	switch l0&-2 - 8216 {
	case 0:
		b = 39
		goto a
	default:
	case 4:
		goto T
	}
	return l0
o:
	if l4&32768 == 0 {
		goto j
	}
	if base.B2i32(1 < uint32(l0-12541))&base.B2i32(83 <= uint32(l0-12449)) != 0 {
		goto j
	}
	return l0 - 96
R:
	return l0
T:
	b = 34
	goto a
q:
	return 126
}
func Fn3747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, P, e, d, c, j, q, r, s, Q, R, S, g, v, w, x int32
	var T, U, y, z, A, V, B, C, W, D, X, E, F, ai, Y, Z int32
	var aa, n, h, i, ab, G, ac, b, ad, aj, H, ae, I, J, af, K int32
	var ag, L, N, ak, O, ah, al, am, f, o, k, l, t, p int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = u + P
	if P == 0 {
		goto g
	}
	if uint32(l3) < 2 {
		goto g
	}
	d = u
	c = l2
k:
	j = d + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	r = base.I32_extend8_s(q)
	if 0 <= r {
		goto l
	}
	if uint32((r+95)&255) <= 93 {
		goto m
	}
	if r != -114 {
		goto h
	}
	if uint32(e) <= uint32(j) {
		goto h
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 63 <= uint32((Z+95)&255) {
		goto n
	}
	aa = Z + 65216
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	k = d + 2
	l = c + 4
i:
	if uint32(e) <= uint32(k) {
		t = l
		p = k
		goto e
	}
	if uint32(l) < uint32(l2+l3<<2-4) {
		d = k
		c = l
		goto k
	}
	t = l
	p = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	*(*int32)(unsafe.Add(a, uint32(l1))) = e - p
	return (t - l2) >> 2
g:
	t = l2
	p = u
	goto e
c:
	k = o
	l = c + 4
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	o = j
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	o = f
	goto c
p:
	ah = x << 1 & -4
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+uint32(_consts[17]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	am = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+uint32(_consts[18]))))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	k = s
	l = c + 8
	goto i
m:
	if j == e {
		goto q
	}
	s = d + 2
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((Q+1)&255) <= 161 {
		f = s
		goto b
	}
	R = Q - 128
	S = R + q<<8
	g = S - 32768
	if uint32(S-42103) < 5 {
		goto d
	}
	if uint32(g-9591) < 8 {
		goto d
	}
	if g == 9848 {
		goto d
	}
	if g == 11076 {
		goto d
	}
	if g&32632 == 11080 {
		goto d
	}
	if 1 < uint32(g-11109) {
		goto r
	}
d:
	v = 0
	w = 24
s:
	x = v + w
	T = int32(uint32(x) >> 1)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(x&-2)+uint32(_consts[19]))))
	if g < U {
		goto t
	}
	if uint32(g) <= uint32(U) {
		goto p
	}
	y = T + 1
	z = w
u:
	if y <= z {
		v = y
		w = z
		goto s
	}
r:
	A = q*94 + R - 15167
	V = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[20]))))
	if V != 0 {
		goto v
	}
	B = 0
	C = 302
w:
	W = B + C
	D = int32(uint32(W) >> 1)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W&-2)+uint32(_consts[21]))))
	if A < X {
		goto x
	}
	if uint32(A) <= uint32(X) {
		goto y
	}
	E = D + 1
	F = C
z:
	if E <= F {
		B = E
		C = F
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	o = s
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	t = c + 4
	p = e
	goto e
t:
	y = v
	z = T - 1
	goto u
v:
	Y = V
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	o = s
	goto c
y:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[22]))))
	Y = ai | 131072
	goto A
x:
	E = B
	F = D - 1
	goto z
h:
	if r != -113 {
		f = j
		goto b
	}
	if uint32(e) <= uint32(j) {
		f = j
		goto b
	}
	n = d + 2
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	i = h - 161
	if int32(1)<<(uint(i)%32)&157 != 0 {
		goto B
	}
	ab = 0
C:
	if ab == 0 {
		goto D
	}
	if uint32(e) <= uint32(n) {
		f = n
		goto b
	}
E:
	G = d + 3
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 93 < uint32((ac+95)&255) {
		f = G
		goto b
	}
	if base.B2i32(i != 1)&base.B2i32(uint32(h) < 166) != 0 {
		goto f
	}
	if h&252 == 172 {
		goto f
	}
	if uint32((h+18)&255) < 17 {
		goto f
	}
	if i != 7 {
		f = G
		goto b
	}
f:
	switch i {
	case 0, 7:
		b = base.B2i32(i != 0)
		goto a
	default:
	case 2, 3, 4:
		goto F
	case 11:
		goto G
	case 12:
		goto H
	case 13:
		goto I
	case 14:
		goto J
	case 77:
		goto K
	case 78:
		goto L
	case 79:
		goto M
	case 80:
		goto N
	case 81:
		goto O
	case 82:
		goto P
	case 83:
		goto Q
	case 84:
		goto R
	case 85:
		goto S
	case 86:
		goto T
	case 87:
		goto U
	case 88:
		goto V
	case 89:
		goto W
	case 90:
		goto X
	case 91:
		goto Y
	case 92:
		goto Z
	case 93:
		goto aa
	}
	b = 26
a:
	ad = 1
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(ad)%32))+uint32(_consts[23]))))
	H = (b+h-aj)*94 + (ac - 161) - 6298
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(H<<(uint(ad)%32))+uint32(_consts[20]))))
	if ae != 0 {
		O = ae
		goto j
	}
	I = 0
	J = 302
ab:
	af = I + J
	K = int32(uint32(af) >> 1)
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af&-2)+uint32(_consts[21]))))
	if uint32(H) < uint32(ag) {
		goto ac
	}
	if uint32(H) <= uint32(ag) {
		goto ad
	}
	L = K + 1
	N = J
ae:
	if L <= N {
		I = L
		J = N
		goto ab
	}
	O = -1
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	o = G
	goto c
n:
	aa = -1
	goto o
B:
	ab = base.B2i32(uint32(i) <= 7)
	goto C
D:
	if base.B2i32(h&252 != 172)&base.B2i32(16 < uint32((h+18)&255)) != 0 {
		f = n
		goto b
	}
	if uint32(n) < uint32(e) {
		goto E
	}
	f = n
	goto b
F:
	b = i
	goto a
aa:
	b = 25
	goto a
Z:
	b = 24
	goto a
Y:
	b = 23
	goto a
X:
	b = 22
	goto a
W:
	b = 21
	goto a
V:
	b = 20
	goto a
U:
	b = 19
	goto a
T:
	b = 18
	goto a
S:
	b = 17
	goto a
R:
	b = 16
	goto a
Q:
	b = 15
	goto a
P:
	b = 14
	goto a
O:
	b = 13
	goto a
N:
	b = 12
	goto a
M:
	b = 11
	goto a
L:
	b = 10
	goto a
K:
	b = 9
	goto a
J:
	b = 8
	goto a
I:
	b = 7
	goto a
H:
	b = 6
	goto a
G:
	b = 5
	goto a
ad:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[22]))))
	O = ak | 131072
	goto j
ac:
	L = I
	N = K - 1
	goto ae
}
func Fn3910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, y, aw, ax, ay, az, aA, aB, P, bs, bt, aC, aD, aE, aF, t int32
	var C, e, f, d, b, c, bu, aG, aH, bv, Q, R, S, T, aI, U int32
	var aJ, V, W, X, aK, Y, Z, aL, aa, aM, ab, ac, ad, aN, ae, af int32
	var aO, ag, aP, ah, ai, aj, ak, g, h, i, j, k, l, bw, D, z int32
	var n, E, F, G, al, aQ, aR, aS, aT, aU, aV, am, bx, by, aW, aX int32
	var H, aY, bz, bA, I, J, A, aZ, an, K, ao, a0, a1, a2, a3, a4 int32
	var a5, ap, bB, bC, a6, a7, B, a8, a9, ba, bD, bE, bF, aq, L, u int32
	var ar, bb, bc, bd, be, bf, bg, as, bG, bH, bh, bi, v, bj, at, au int32
	var bI, bJ, bK, bL, bM, N, O, bk, bl, bm, bn, bo, bp, av, bN, bO int32
	var bq, br, w, o, p, q, r, s int32
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(x-y) < uint32(l1) {
		goto k
	}
	if l1 == 0 {
		r = y
		s = x
		goto b
	}
	aE = y
	aF = x
l:
	t = l0
	C = l1
	e = aE
	f = aF
m:
	d = t + 4
	b = C - 1
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(c) <= 1114111 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	Fn3932(m, c, 2934, l2)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(b) <= uint32(N-O) {
		w = d
		o = b
		p = O
		q = N
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bl = 1
	bm = N - bk - 16
	bn = int32(uint32(bm) >> (uint(bl) % 32))
	if uint32(b) < uint32(bn) {
		goto o
	}
	bo = b
p:
	bp = bo + bm
	av = Fn9502(m, bk, bl, bp, 17)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto c
	}
	if av == 0 {
		r = O
		s = N
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = av
	bq = 16
	br = av + bq
	w = d
	o = b
	p = br + (O - bO) - bq
	q = bp + br
d:
	if o != 0 {
		t = w
		C = o
		e = p
		f = q
		goto m
	}
	r = p
	s = q
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	return
k:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ax = 1
	ay = x - aw - 16
	az = int32(uint32(ay) >> (uint(ax) % 32))
	if uint32(l1) < uint32(az) {
		goto q
	}
	aA = l1
r:
	aB = aA + ay
	P = Fn9502(m, aw, ax, aB, 17)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	if P == 0 {
		r = y
		s = x
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = P
	aC = 16
	aD = P + aC
	aE = aD + (y - bt) - aC
	aF = aB + aD
	goto l
q:
	aA = az
	goto r
c:
	return
n:
	if c != 35 {
		goto s
	}
	aH = 35
	if b == 0 {
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bv != 8419 {
		E = d
		F = b
		G = aH
		goto e
	}
	h = t + 8
	i = C - 2
	j = -10578
	k = 22730498
	l = 10596
a:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	D = h
	z = i
	n = bw + (j + l)
u:
	if 127 < uint32(n) {
		goto v
	}
	E = D
	F = z
	G = n
e:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(G)
	w = E
	o = F
	p = e + 1
	q = f
	goto d
f:
	ar = L + 4
	if uint32(f-e) < uint32(ar) {
		goto w
	}
	v = e
	bj = f
x:
	at = 63
	au = 128
	bI = u&at | au
	*(*uint8)(unsafe.Add(a, uint32(v)+3)) = uint8(bI)
	bJ = int32(uint32(u)>>6)&at | au
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(bJ)
	bK = int32(uint32(u)>>12)&at | au
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(bK)
	bL = int32(uint32(u)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bL)
	w = aq
	o = L
	p = v + 4
	q = bj
	goto d
h:
	ao = an + 3
	if uint32(f-e) < uint32(ao) {
		goto y
	}
	B = e
	a8 = f
z:
	a9 = 63
	ba = 128
	bD = K&a9 | ba
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(bD)
	bE = int32(uint32(K)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bE)
	bF = int32(uint32(K)>>6)&a9 | ba
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(bF)
	w = aZ
	o = an
	p = B + 3
	q = a8
	goto d
g:
	if 65535 < uint32(A) {
		aq = I
		L = J
		u = A
		goto f
	}
	aZ = I
	an = J
	K = A
	goto h
v:
	if 2047 < uint32(n) {
		I = D
		J = z
		A = n
		goto g
	}
	al = z + 2
	if uint32(f-e) < uint32(al) {
		goto A
	}
	H = e
	aY = f
B:
	bz = n&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(H)+1)) = uint8(bz)
	bA = int32(uint32(n)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bA)
	w = D
	o = z
	p = H + 2
	q = aY
	goto d
i:
	Q = -10578
	R = 22730498
	switch c - 169 {
	case 0:
		h = d
		i = b
		j = Q
		k = R
		l = 10677
		goto a
	default:
	case 5:
		goto C
	}
	if uint32(c-8252) <= 4701 {
		goto D
	}
	if uint32(c-127359) <= 1340 {
		goto E
	}
	if 1542 < uint32(c-1042477) {
		D = d
		z = b
		n = c
		goto u
	}
	aN = c - 983040
	ae = 36
	af = 0
F:
	aO = ae + af
	ag = int32(uint32(aO) >> 1)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO&-2)+uint32(_consts[24]))))
	if aN < aP {
		goto G
	}
	if uint32(aN) <= uint32(aP) {
		aj = ag
		goto H
	}
	ah = ae
	ai = ag + 1
I:
	if ai <= ah {
		ae = ah
		af = ai
		goto F
	}
	aj = -1
H:
	if aj < 0 {
		aq = d
		L = b
		u = c
		goto f
	}
	ak = aj<<1 + 22731552
j:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if uint32(g) < 10434 {
		I = d
		J = b
		A = c
		goto g
	}
	if uint32(g) < 10544 {
		goto J
	}
	if uint32(g) < 10549 {
		goto K
	}
	if uint32(g) < 10578 {
		goto L
	}
	if 10715 < uint32(g) {
		I = d
		J = b
		A = c
		goto g
	}
	h = d
	i = b
	j = Q
	k = R
	l = g
	goto a
s:
	if b == 0 {
		goto i
	}
	if 10 <= uint32(c-48) {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu != 8419 {
		E = d
		F = b
		G = c
		goto e
	}
	if c == 48 {
		goto M
	}
	aG = c + 10549
N:
	h = t + 8
	i = C - 2
	j = -10578
	k = 22730498
	l = aG
	goto a
M:
	aG = 10607
	goto N
t:
	E = d
	F = 0
	G = aH
	goto e
C:
	h = d
	i = b
	j = Q
	k = R
	l = 10682
	goto a
D:
	S = 62
	T = 0
O:
	aI = S + T
	U = int32(uint32(aI) >> 1)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI&-2)+uint32(_consts[25]))))
	if c < aJ {
		goto P
	}
	if uint32(c) <= uint32(aJ) {
		X = U
		goto Q
	}
	V = S
	W = U + 1
R:
	if W <= V {
		S = V
		T = W
		goto O
	}
	X = -1
Q:
	if X < 0 {
		aZ = d
		an = b
		K = c
		goto h
	}
	ak = X<<1 + 22730640
	goto j
P:
	V = U - 1
	W = T
	goto R
E:
	aK = c - 65536
	Y = 168
	Z = 0
S:
	aL = Y + Z
	aa = int32(uint32(aL) >> 1)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL&-2)+uint32(_consts[26]))))
	if aK < aM {
		goto T
	}
	if uint32(aK) <= uint32(aM) {
		ad = aa
		goto U
	}
	ab = Y
	ac = aa + 1
V:
	if ac <= ab {
		Y = ab
		Z = ac
		goto S
	}
	ad = -1
U:
	if ad < 0 {
		aq = d
		L = b
		u = c
		goto f
	}
	ak = ad<<1 + 22731120
	goto j
T:
	ab = aa - 1
	ac = Z
	goto V
G:
	ah = ag - 1
	ai = af
	goto I
J:
	h = d
	i = b
	j = -10434
	k = 22730480
	l = g
	goto a
K:
	h = d
	i = b
	j = -10544
	k = 22730486
	l = g
	goto a
L:
	h = d
	i = b
	j = -10549
	k = 22730492
	l = g
	goto a
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aR = 1
	aS = f - aQ - 16
	aT = int32(uint32(aS) >> (uint(aR) % 32))
	if uint32(al) < uint32(aT) {
		goto W
	}
	aU = al
X:
	aV = aU + aS
	am = Fn9502(m, aQ, aR, aV, 17)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	if am == 0 {
		r = e
		s = f
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = am
	aW = 16
	aX = am + aW
	H = aX + (e - by) - aW
	aY = aX + aV
	goto B
W:
	aU = aT
	goto X
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a1 = 1
	a2 = f - a0 - 16
	a3 = int32(uint32(a2) >> (uint(a1) % 32))
	if uint32(ao) < uint32(a3) {
		goto Y
	}
	a4 = ao
Z:
	a5 = a4 + a2
	ap = Fn9502(m, a0, a1, a5, 17)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	if ap == 0 {
		r = e
		s = f
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ap
	a6 = 16
	a7 = ap + a6
	B = a7 + (e - bC) - a6
	a8 = a7 + a5
	goto z
Y:
	a4 = a3
	goto Z
w:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bc = 1
	bd = f - bb - 16
	be = int32(uint32(bd) >> (uint(bc) % 32))
	if uint32(ar) < uint32(be) {
		goto aa
	}
	bf = ar
ab:
	bg = bf + bd
	as = Fn9502(m, bb, bc, bg, 17)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	if as == 0 {
		r = e
		s = f
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = as
	bh = 16
	bi = as + bh
	v = bi + (e - bH) - bh
	bj = bi + bg
	goto x
aa:
	bf = be
	goto ab
o:
	bo = bn
	goto p
}
func Fn4384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, ac, d, ad, ae, af, ag, k, g, C, l, ah, ai, D, aj, E int32
	var ak, n, al, am, F, an, G, ao, ap, H, I, aq, J, K, ar, as int32
	var at, L, e, au, N, av, o, aw, ax, O, ay, P, az, p, aA, aB int32
	var Q, aC, R, aD, S, q, aE, aF, T, aG, U, aH, aI, aJ, aK, r int32
	var aL, aM, aN, aO, V, W, aP, aQ, aR, s, aS, aT, X, aU, Y, aV int32
	var aW, aX, aY, aZ, y, z, A, f, h, t, u, w, a0, a1, a2, i int32
	var j, B, a3, a4, a5, a6, a7, v, a8, Z, a9, ba, bb, x, bc, bd int32
	var aa, be, c int32
	var ab int64
	b = 0
	ac = m.G0
	d = ac - 112
	m.G0 = d
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+38)))
	af = Fn4364(m, ae, l1, l2, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 0 {
		c = b
		goto a
	}
	k = l2 + l4
	g = l2 + 1
	C = l1 & 15
	switch C {
	case 0, 1, 2, 3, 4, 5, 6, 11, 12:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	default:
	}
	Fn9533(m, l2, 8506169, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	c = b
a:
	m.G0 = d + 112
	return c
b:
	return 0
d:
	w = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	switch a0&15 - 8 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		i = w
		j = w
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ab
	B = l0 + 40
	switch C {
	case 0:
		goto o
	default:
		v = l1
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = v
	if i == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z == 0 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ba&-1008 != 0 {
		goto f
	}
	Fn11207(m, i)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
f:
	x = 1
	if j == 0 {
		c = x
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bc&64 != 0 {
		c = x
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = bd - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		c = x
		goto a
	}
	Fn11314(m, j)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	c = x
	goto a
g:
	f = A
	h = y
	t = z
	u = b
	goto d
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = aZ
	z = b
	A = 0
	goto g
l:
	if l4 != 1 {
		goto u
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if aW == 8 {
		goto t
	}
	Fn9530(m, g, 18, l3)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	c = b
	goto a
k:
	if l1&128 != 0 {
		goto v
	}
	if l4 == 0 {
		goto w
	}
	S = l2 + 2
	if 3 <= uint32(l4) {
		goto x
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if aI != 6 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = Fn10037(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if r == 0 {
		goto z
	}
	if l4 != 2 {
		y = b
		z = r
		A = 0
		goto g
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	switch aN - 1 {
	case 0:
		f = b
		h = b
		t = r
		u = b
		goto d
	default:
	case 6:
		goto A
	}
	Fn9530(m, S, 7, l3+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	c = b
	goto a
j:
	if l4 != 1 {
		goto B
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if ap != 4 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 <= N {
		f = b
		h = b
		t = b
		u = N
		goto d
	}
	Fn9533(m, g, 9211118, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	c = b
	goto a
i:
	if l4 == 0 {
		f = b
		h = b
		t = b
		u = b
		goto d
	}
	l = Fn10019(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 16
	Fn11872(m, 8682417, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if D&64 != 0 {
		c = b
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	E = aj - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		c = b
		goto a
	}
	if D&128 != 0 {
		goto D
	}
	Fn9438(m, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	c = b
	goto a
D:
	Fn27978(m, l)
	a = m.M
	c = b
	goto a
B:
	n = Fn10019(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n + 16
	Fn11872(m, 8682417, d+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if F&64 != 0 {
		c = b
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		c = b
		goto a
	}
	if F&128 != 0 {
		goto E
	}
	Fn9438(m, n)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	c = b
	goto a
E:
	Fn27978(m, n)
	a = m.M
	c = b
	goto a
C:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if H == 10 {
		goto F
	}
	J = l3
	K = H
G:
	switch K&255 - 2 {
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
		L = 8710061
	}
W:
	e = L
c:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	Fn9532(m, g, 8678729, d+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	c = b
	goto a
U:
	L = 8704188
	goto W
I:
	e = 8779819
	goto c
H:
	e = 8799752
	goto c
P:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	e = 8493834
	goto c
T:
	e = 8894789
	goto c
S:
	e = 8890053
	goto c
M:
	e = 8414624
	goto c
R:
	e = 8837936
	goto c
Q:
	e = 8838188
	goto c
O:
	e = 8868385
	goto c
L:
	e = 8757634
	goto c
K:
	e = 8493975
	goto c
J:
	e = 8459706
	goto c
N:
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	e = at + 16
	goto c
F:
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	J = I + 8
	K = aq
	goto G
v:
	if l4 == 0 {
		f = b
		h = b
		t = b
		u = b
		goto d
	}
	o = Fn10019(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = o + 16
	Fn11872(m, 8682417, d+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if O&64 != 0 {
		c = b
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	P = ay - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		c = b
		goto a
	}
	if O&128 != 0 {
		goto X
	}
	Fn9438(m, o)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	c = b
	goto a
X:
	Fn27978(m, o)
	a = m.M
	c = b
	goto a
w:
	p = Fn10019(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = p + 16
	Fn11872(m, 8682561, d+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if Q&64 != 0 {
		c = b
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	R = aC - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		c = b
		goto a
	}
	if Q&128 != 0 {
		goto Y
	}
	Fn9438(m, p)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	c = b
	goto a
Y:
	Fn27978(m, p)
	a = m.M
	c = b
	goto a
x:
	q = Fn10019(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = q + 16
	Fn11872(m, 8682489, d - -64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if T&64 != 0 {
		c = b
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	U = aG - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		c = b
		goto a
	}
	if T&128 != 0 {
		goto Z
	}
	Fn9438(m, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	c = b
	goto a
Z:
	Fn27978(m, q)
	a = m.M
	c = b
	goto a
y:
	Fn9530(m, g, 4, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	c = b
	goto a
z:
	Fn9532(m, g, 8513718, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	c = b
	goto a
A:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if aP == V {
		y = b
		z = r
		A = V
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if aQ != 0 {
		f = W
		h = b
		t = r
		u = b
		goto d
	}
	Fn9533(m, 3, 8583872, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	c = b
	goto a
u:
	s = Fn10019(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = s + 16
	Fn11872(m, 8682417, d+96)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if X&64 != 0 {
		c = b
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	Y = aU - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	if Y != 0 {
		c = b
		goto a
	}
	if X&128 != 0 {
		goto aa
	}
	Fn9438(m, s)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	c = b
	goto a
aa:
	Fn27978(m, s)
	a = m.M
	c = b
	goto a
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = w
	j = a2
	goto h
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = a1
	j = w
	goto h
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+38)))
	v = a7
	goto e
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	v = l1
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = t
	if f == 0 {
		v = l1
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a3&64 == 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	v = l1
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(B))) = u
	v = l1
	goto e
ab:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a4 + 1
	goto ac
s:
	Fn11591(m, i)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn4844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, ag, b, D, d, e, c, E, u, ah, ai, aj, l, v, w, s int32
	var ak, F, t, G, H, x, I, J, al, n, y, am, an, h, ao, ap int32
	var i, aq, j, ar, as, at, au, av, o, K, aw, L, ax, ay, k, N int32
	var az, O, aA, aB, aC, P, Q, aD, aE, R, aF, aG, aH, aI, aJ, S int32
	var aK, aL, aM, T, aN, aO, g, aP, aQ, U, V, f, p, z, W, aR int32
	var X, aS, Y, A, Z, aT, aa, aU, aV, aW, ab, ac, B, ad, ae, aX int32
	var C, aY, aZ, a0, a1, af int32
	var q, a2, a3, a4, a5, a6, a7 int64
	_, _, _ = aK, aN, aP
	r = 0
	ag = m.G0
	b = ag - 240
	m.G0 = b
	D = -1
	d = r
	e = r
	c = r
	E = r
j:
	if D == 1 {
		goto k
	}
	if l0 != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	ah = *(*int32)(unsafe.Add(a, _consts[27]))
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	af = ai
n:
	m.G0 = b + 240
	return af
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto o
a:
	aW = int32(m.ExcTag)
	a7 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aW == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return 0
g:
	W = 0
	if z == W {
		goto s
	}
	Y = W
	A = c
t:
	*(*int32)(unsafe.Add(a, _consts[28])) = p
	if f == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z&64 != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = aT - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto c
	}
	if Z&128 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = f
	Fn9438(m, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
c:
	if z == 0 {
		af = Y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = f
	Fn11853(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto p
k:
	f = e
	p = d
	z = E
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	l = u + 16
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = 0
	if v == w {
		t = w
		goto h
	}
	s = v
w:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s+(l-1)))))
	if 47 != ak {
		goto x
	}
	t = l + s - 1
h:
	if t != 0 {
		goto y
	}
	G = l
z:
	H = G
A:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	x = Fn27963(m, H, 8620502)
	a = m.M
	I = 0
	if x == I {
		goto B
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	if J != 46 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	al = Fn27963(m, l, 9214126)
	a = m.M
	n = 0
	if al != 0 {
		g = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	y = 0
	am = Fn4810(m, l, v, y, y, b+224, y)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		g = n
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h)+228)))
	if ao&96 != 0 {
		goto E
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+170)))
	if aE&240 == 0 {
		g = n
		goto b
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3687
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 3688
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	aF = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aF)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+229)))
	if aG&1 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	aM = *(*int32)(unsafe.Add(a, uint32(h)+180))
	T = 0
	aN = Fn9248(m, aM, T, T)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	g = n
b:
	aP = 25636280
	aQ = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b + 16
	U = b + 16
	V = b + 12
	if V == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	f = g
	p = aQ
	z = I
	goto g
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u != 0 {
		goto v
	}
	goto m
x:
	F = s - 1
	if F != 0 {
		s = F
		goto w
	}
	t = w
	goto h
y:
	G = t + 1
	goto z
B:
	g = 0
	goto b
C:
	if J != 0 {
		H = x + 5
		goto A
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8629342
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	i = Fn11845(m, 4096, 8561901, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	j = b + 184
	q = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(j))) = q
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ar&64 == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	at = *(*int32)(unsafe.Add(a, _consts[29]))
	au = m.T0[at].(func(*base.Module, int32) int32)(m, b+184)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		g = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+204))
	K = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if K&64 != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	L = aw - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto e
	}
	if K&128 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	Fn9438(m, o)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ay
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if k == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if N&64 != 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	O = az - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto d
	}
	if N&128 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	Fn9438(m, k)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aC != 2 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	m.T0[P].(func(*base.Module, int32))(m, Q)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
f:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	g = i
	goto b
H:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = as + 1
	goto I
J:
	Fn27978(m, o)
	a = m.M
	goto e
K:
	Fn27978(m, k)
	a = m.M
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	aH = *(*int32)(unsafe.Add(a, _consts[30]))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+224))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH+aI*12)))
	S = 0
	aK = Fn9248(m, aJ, S, S)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	g = n
	goto b
G:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = f
	aR = *(*int32)(unsafe.Add(a, _consts[27]))
	X = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Y = X
	A = X
	goto t
u:
	Fn27978(m, f)
	a = m.M
	goto c
q:
	ab = int32(a7)
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	B = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = b + 12
	ae = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if ae == 0 {
		goto i
	}
	if ad == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if aX == ad {
		goto L
	}
	C = 0
M:
	if C != 0 {
		goto N
	}
	Fn12098(m, B, ac)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	C = ae
	goto M
N:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+236))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	D = C
	d = aZ
	e = aY
	c = a0
	E = ac
	goto j
}
func Fn5428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, c, X, d, Y, Z, F, l, aa, ab, ac, ad, h, n, ae, af int32
	var ag, ah, G, o, ai, aj, ak, al, H, p, am, an, ao, ap, I, aq int32
	var ar, as, q, at, au, av, aw, J, f, K, ax, L, ay, r, az, g int32
	var aA, aB, aC, aD, e, aE, i, N, aF, O, aG, s, aH, aI, P, Q int32
	var aJ, aK, aL, aM, aN, t, aO, aP, aQ, aR, R, S, aS, T, aT, aU int32
	var aV, aW, u, aX, aY, aZ, a0, j, a1, a2, U, a3, v, a4, a5, a6 int32
	var a7, w, x, a8, a9, ba, bb, y, z, bc, bd, be, bf, A, B, bg int32
	var bh, bi, bj, C, D, bk, bl, bm, bn, E, bo, b int32
	var bp, bq, k float64
	var V int64
	_ = aJ
	W = m.G0
	c = W - 48
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	d = 2
	Y = Fn9560(m, X, 8389713, c+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == -1 {
		b = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch F - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	case 13:
		goto r
	case 14:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	Fn8924(m, 0, 2, 9267157, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	b = d
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	m.G0 = c + 48
	return
b:
	return
r:
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if bk == 4 {
		goto t
	}
	bm = Fn11633(m, D, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	E = bm
u:
	if E < 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = E * 1000
	b = 3
	goto a
q:
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if bg == 4 {
		goto v
	}
	bi = Fn11633(m, B, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	C = bi
w:
	if C < 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = C * 1000
	b = 3
	goto a
p:
	z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if bc == 4 {
		goto x
	}
	be = Fn11633(m, z, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	A = be
y:
	if 6 < uint32(A) {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = A
	b = 3
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if a8 == 4 {
		goto z
	}
	ba = Fn11633(m, x, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	y = ba
A:
	if y < 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = y
	b = 3
	goto a
i:
	if l3 == 0 {
		b = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if a4 == 4 {
		goto B
	}
	a6 = Fn11633(m, v, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	w = a6
C:
	if 3 < uint32(w) {
		b = d
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l3)+10)) = uint16(w)
	b = 3
	goto a
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if aX == 4 {
		goto D
	}
	aZ = Fn11633(m, u, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	j = aZ
E:
	switch j {
	case 0:
		goto F
	default:
	case 3:
		goto G
	}
	U = 2
	if uint32(U) < uint32(j) {
		b = U
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+152))
	*(*int32)(unsafe.Add(a, uint32(l2)+152)) = a3 | j
	b = 3
	goto a
j:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	if aM == 47 {
		goto H
	}
I:
	t = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aO == 4 {
		goto J
	}
	aQ = Fn11633(m, t, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	R = aQ
K:
	S = base.B2i32(0 < R)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+159)))
	if S == aS {
		goto L
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T == 0 {
		goto M
	}
	aT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = Fn12014(m, aU, 2147483647, 9, c+24, 4)
	a = m.M
	if aV == -1 {
		b = d
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*uint8)(unsafe.Add(a, uint32(l2)+159)) = uint8(base.B2i32(aW != 0))
	b = 3
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aH == 5 {
		goto N
	}
	bq = Fn11645(m, s)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	k = bq
O:
	*(*float64)(unsafe.Add(a, uint32(l2)+32)) = k
	P = 3
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q == 0 {
		b = P
		goto a
	}
	V = base.I64_trunc_sat_f64_s(k)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_sub(k, base.F64_convert_i64_s(V)), float64(1e+06))))
	aJ = Fn9238(m, Q, 4, 0, c+24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	b = P
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	if f != 0 {
		goto P
	}
Q:
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if az == 6 {
		goto R
	}
	aC = Fn11646(m, r)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	e = aC
d:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aE != 0 {
		goto S
	}
	i = 3
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if N&64 != 0 {
		b = i
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	O = aF - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		b = i
		goto a
	}
	if N&128 != 0 {
		goto T
	}
	Fn9438(m, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	b = i
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if at == 4 {
		goto U
	}
	av = Fn11633(m, q, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	J = av
V:
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = J
	b = 3
	goto a
s:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ar = Fn11659(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l2)+92)) = uint8(ar)
	b = 3
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(c)+40))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if am == 4 {
		goto W
	}
	ao = Fn11633(m, p, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	I = ao
X:
	if I != 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = 0
	b = 3
	goto a
n:
	o = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ai == 4 {
		goto Y
	}
	ak = Fn11633(m, o, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	H = ak
Z:
	*(*uint8)(unsafe.Add(a, uint32(l2)+158)) = uint8(base.B2i32(H != 0))
	b = 3
	goto a
l:
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ae == 4 {
		goto aa
	}
	ag = Fn11633(m, n, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	G = ag
ab:
	*(*uint8)(unsafe.Add(a, uint32(l2)+157)) = uint8(base.B2i32(G != 0))
	b = 3
	goto a
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aa == 4 {
		goto ac
	}
	ac = Fn11633(m, l, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	h = ac
ad:
	if 4 < uint32(h) {
		b = d
		goto a
	}
	if int32(1)<<(uint(h)%32)&19 == 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+88)) = h
	b = 3
	goto a
ac:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	h = ab
	goto ad
aa:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	G = af
	goto ab
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	H = aj
	goto Z
W:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	I = an
	goto X
U:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	J = au
	goto V
P:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K&64 != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	L = ax - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto c
	}
	if K&128 != 0 {
		goto ae
	}
	Fn9438(m, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+108)) = 0
	goto Q
ae:
	Fn27978(m, f)
	a = m.M
	goto c
R:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aA&64 != 0 {
		e = g
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
	e = g
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(l2)+108)) = e
	b = 3
	goto a
T:
	Fn27978(m, e)
	a = m.M
	b = i
	goto a
N:
	bp = *(*float64)(unsafe.Add(a, uint32(s)))
	k = bp
	goto O
H:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aN <= 0 {
		b = d
		goto a
	}
	goto I
J:
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	R = aP
	goto K
L:
	b = 3
	goto a
M:
	b = 3
	goto a
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+152))
	*(*int32)(unsafe.Add(a, uint32(l2)+152)) = a2 & -3
	b = 3
	goto a
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+152))
	*(*int32)(unsafe.Add(a, uint32(l2)+152)) = a1 & -2
	b = 3
	goto a
D:
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	j = aY
	goto E
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	w = a5
	goto C
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	y = a9
	goto A
x:
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	A = bd
	goto y
v:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	C = bh
	goto w
t:
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	E = bl
	goto u
}
func Fn6254(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aN, b, aO, aP, aQ, d, J, aR, aS, K, aT, L, aU, aV, i, aW int32
	var N, aX, O, aY, P, f, j, aZ, a0, a1, Q, a2, R, S, T, U int32
	var k, a3, a4, a5, V, a6, W, X, a7, r, Y, a8, a9, s, ba, bb int32
	var Z, bc, aa, ab, ac, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, l int32
	var t, bn, ad, u, n, v, ae, w, bo, x, bp, bq, af, br, o, ag int32
	var ah, ai, aj, y, bs, bt, bu, ak, bv, al, am, an, bw, bx, by, bz int32
	var ao, bA, z, ap, A, bB, B, bC, bD, aq, bE, ar, as, at, au, av int32
	var aw, bF, bG, p, bH, bI, bJ, ax, bK, ay, C, az, D, bL, E, bM int32
	var bN, aA, bO, aB, aC, q, aD, F, bP, bQ, bR, aE, bS, aF, aG, bT int32
	var G, aH, bU, c, e, bV, bW, bX, h, bY, bZ, g, b0, aI, aJ, aK int32
	var aL, b1, b2, H, I, b3, aM int32
	var b4 int64
	_, _, _, _, _, _, _, _, _, _ = aU, a0, a4, ba, bp, bt, bC, bH, bM, bQ
	aN = m.G0
	b = aN - 32
	m.G0 = b
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aO != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(aQ-16)))
	if d == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	L = 12
	aU = Fn11736(m, b+24, L, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = i + aW
	aX = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = aX
	b4 = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = b4
	O = 12
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aY)))
	f = *(*int32)(unsafe.Add(a, uint32(P)+12))
	j = f + O
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aZ) <= uint32(j) {
		goto j
	}
	R = i
	S = L
k:
	if f != 0 {
		goto l
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = j
	k = f + 14
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(a3) <= uint32(k) {
		goto n
	}
	W = j
	X = U
o:
	a7 = 23840
	*(*uint16)(unsafe.Add(a, uint32(W+X)+16)) = uint16(a7)
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	if a9 != 0 {
		goto p
	}
	p = f + 15
	if uint32(Y) <= uint32(p) {
		goto q
	}
	ax = r
r:
	bK = 10
	*(*uint8)(unsafe.Add(a, uint32(p+ax+15))) = uint8(bK)
	G = p
s:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+G)+16)) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = G
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bV) <= uint32(e) {
		goto t
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bW&64 != 0 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if bX != 1 {
		goto c
	}
	h = Fn9490(m, c, 1, e, 24)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bZ & -513
	H = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	I = H
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if b3&64 != 0 {
		goto v
	}
	aM = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aM
b:
	m.G0 = b + 32
	return
h:
	Fn9523(m)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		goto b
	}
a:
	return
i:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if J != 0 {
		goto x
	}
y:
	K = 0
	Fn11869(m, K, 8491073, K)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
x:
	aR = *(*int32)(unsafe.Add(a, uint32(J)+16))
	aS = *(*int32)(unsafe.Add(a, _consts[34]))
	if aR == aS {
		goto b
	}
	goto y
j:
	a0 = Fn11736(m, b+24, j, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = Q
	S = a2
	goto k
l:
	T = 16
	base.MemoryCopy(m, R+S+T, P+T, f)
	goto m
n:
	a4 = Fn11736(m, b+24, k, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = a6
	X = V
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(aB+aC)+16)) = 175972384
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = q
	F = q + 2
	bP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bP) <= uint32(F) {
		goto z
	}
	aF = aD
	aG = q
A:
	bT = 2685
	*(*uint16)(unsafe.Add(a, uint32(aF+aG)+16)) = uint16(bT)
	G = F
	goto s
f:
	bM = Fn11736(m, b+24, E, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = bO
	aC = aA
	q = E
	goto e
g:
	az = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = az + 4
	bL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(D) < uint32(bL) {
		aB = az
		aC = C
		q = D
		goto e
	}
	E = D
	goto f
B:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ay != 0 {
		C = ay
		goto g
	}
	E = 4
	goto f
p:
	s = f + 17
	if uint32(Y) <= uint32(s) {
		goto C
	}
	aa = r
	ab = k
D:
	ac = ab + aa
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(ac)+18)) = uint8(bd)
	be = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(ac)+16)) = uint16(be)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = s
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	Fn11740(m, b+24, 9300121, b+16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	if bk == 0 {
		goto B
	}
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	bm = int32(*(*uint16)(unsafe.Add(a, _consts[38])))
	l = 32
	t = 0
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn11740(m, b+24, 9293461, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ad+l)))
	if u != 0 {
		goto F
	}
	ao = ad
G:
	Fn6046(m, b+24, ao+l+8)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z == 0 {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = ap + 3
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(A) < uint32(bB) {
		ar = z
		as = A
		at = ap
		goto I
	}
	B = A
J:
	bC = Fn11736(m, b+24, B, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = aq
	as = B
	at = bE
I:
	au = ar + at
	*(*uint8)(unsafe.Add(a, uint32(au)+18)) = uint8(bl)
	*(*uint16)(unsafe.Add(a, uint32(au)+16)) = uint16(bm)
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = as
	aw = t + 1
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	if uint32(aw) < uint32(bG) {
		l = l + 24
		t = aw
		goto E
	}
	C = av
	goto g
C:
	ba = Fn11736(m, b+24, s, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = Z
	ab = bc
	goto D
F:
	n = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v != 0 {
		goto K
	}
	x = n
L:
	bp = Fn11736(m, b+24, x, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	br = *(*int32)(unsafe.Add(a, uint32(af)+12))
	o = x
	ag = af
	ah = br
M:
	if n != 0 {
		goto N
	}
O:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = o
	y = o + 3
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bs) <= uint32(y) {
		goto P
	}
	al = o
	am = aj
Q:
	an = al + am
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	*(*uint8)(unsafe.Add(a, uint32(an)+18)) = uint8(bw)
	bx = int32(*(*uint16)(unsafe.Add(a, _consts[40])))
	*(*uint16)(unsafe.Add(a, uint32(an)+16)) = uint16(bx)
	by = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = y
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = bz
	goto G
K:
	ae = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = ae + n
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(w) < uint32(bo) {
		o = w
		ag = v
		ah = ae
		goto M
	}
	x = w
	goto L
N:
	ai = 16
	base.MemoryCopy(m, ag+ah+ai, u+ai, n)
	goto O
P:
	bt = Fn11736(m, b+24, y, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = bv
	am = ak
	goto Q
H:
	B = 3
	goto J
q:
	bH = Fn11736(m, b+24, p, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = bJ
	goto r
z:
	bQ = Fn11736(m, b+24, F, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = aE
	aG = bS
	goto A
t:
	I = c
	goto u
c:
	g = Fn9485(m, e&-8+24)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(aI) {
		goto R
	}
	aJ = aI
S:
	aK = aJ + 1
	if aK != 0 {
		goto T
	}
U:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if b1&64 != 0 {
		H = g
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b2 - 1
	H = g
	goto d
R:
	aJ = e
	goto S
T:
	aL = 16
	base.MemoryCopy(m, g+aL, c+aL, aK)
	goto U
v:
	aM = 6
	goto w
}
func Fn7195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, aU, c, v, R, aV, S, T, U, V, aW, aX, b, aY, l, aZ int32
	var a0, a1, a2, a3, a4, d, a5, W, w, x, y, z, a6, X, a7, a8 int32
	var a9, Y, ba, n, Z, bb, aa, bc, bd, be, ab, bf, C, ac, bg, g int32
	var ad, bh, ae, bi, bj, bk, bl, af, ag, bm, bn, D, ah, h, A, ai int32
	var bo, aj, bp, ak, bq, al, am, an, i, o, ao, ap, j, aq, ar, as int32
	var br, bs, at, au, av, E, aw, k, p, F, ax, bt, bu, q, G, ay int32
	var bv, az, bw, aA, H, aB, r, bx, by, f, bz, aC, I, J, aD, aE int32
	var bA, aF, aG, B, bB, aH, bC, aI, aJ, aK, aL, e, bD, aM, bE, bF int32
	var aN, bG, bH, aO, bI, bJ, aP, bK, aQ, bL, bM, bN, bO, bP, aR, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, s, K, t, b8, b9, L, N, ca, aS, cb, O, P, cc, aT, Q int32
	var cd, ce int32
	var cf, cg, ch, ci int64
	_, _, _ = bd, bi, bk
	u = 0
	aU = m.G0
	c = aU - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == u {
		goto k
	}
	S = l0 + 48
	T = 1
	U = 6
	V = 9
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aW == 10 {
		goto l
	}
	b = S
m:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aY != 7 {
		w = V
		x = U
		y = T
		z = b
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aZ) < 2 {
		goto d
	}
	a0 = Fn11278(m, l)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if a2&64 != 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a3 - 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a4 != 7 {
		w = V
		x = U
		y = T
		z = b
		goto b
	}
d:
	d = v - 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if a5&8 == 0 {
		goto n
	}
	if d != 0 {
		goto o
	}
	W = 1
p:
	w = 10
	x = 0
	y = W
	z = b
b:
	Fn9525(m, w, y, 0, x, z)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
q:
	m.G0 = c + 48
	return
n:
	X = l0 - -64
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	Fn11252(m, c+4, a8+d, 1104, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if ba&4 == 0 {
		goto r
	}
	Fn11262(m, c+4)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ah = bn + D<<4
	if d != 0 {
		goto s
	}
	i = ah
	o = D
t:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if ap == 0 {
		r = o
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	aq = ap << 4
	ar = 16
	as = aq - ar
	if as&ar != 0 {
		goto u
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if br != 0 {
		goto v
	}
	at = i
	au = o
w:
	av = at
	E = au
	aw = j + 16
x:
	if as == 0 {
		r = E
		goto e
	}
	k = aw
	p = av
	F = E
y:
	ax = k + 8
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bt != 0 {
		goto z
	}
	q = p
	G = F
A:
	ay = k + 24
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bv != 0 {
		goto B
	}
	aA = q
	H = G
C:
	aB = k + 32
	if aB != j+aq {
		k = aB
		p = aA
		F = H
		goto y
	}
	r = H
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	bx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = by + (r - bx)
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if bz != 0 {
		goto D
	}
	aR = f
E:
	*(*int32)(unsafe.Add(a, uint32(aR)+40)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11312(m, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bU)+28)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bY)+20)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b0)+24)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b2)+36)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b6)+40)) = b7
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	K = s + 32
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if b8&4 != 0 {
		goto F
	}
	if t != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
g:
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ce
	goto q
k:
	R = 1
	Fn9524(m, R, -1)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		w = R
		x = u
		y = u
		z = u
		goto b
	}
a:
	return
l:
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	b = aX + 8
	goto m
o:
	W = v
	goto p
r:
	if d != 0 {
		goto H
	}
	C = Y
I:
	ac = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ac == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)+16))
	g = bg
	ad = ac * 24
J:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if bh == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if ae != 0 {
		goto K
	}
	bk = Fn11301(m, c+4, g)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
h:
	af = 24
	ag = ad - af
	if ag != 0 {
		g = g + af
		ad = ag
		goto J
	}
	goto f
H:
	n = X
	Z = d
L:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	if bb != 0 {
		goto M
	}
N:
	bd = Fn11301(m, c+4, n)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ab = Z - 1
	if ab != 0 {
		n = n + 16
		Z = ab
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	C = bf
	goto I
M:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bc + 1
	goto N
K:
	bi = Fn11284(m, c+4, ae, g)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto h
s:
	h = X
	A = ah
	ai = d
O:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if bo != 0 {
		goto P
	}
Q:
	cf = *(*int64)(unsafe.Add(a, uint32(h)))
	ak = 8
	bq = *(*int32)(unsafe.Add(a, uint32(h+ak)))
	*(*int32)(unsafe.Add(a, uint32(A+ak))) = bq
	*(*int64)(unsafe.Add(a, uint32(A))) = cf
	al = 16
	am = A + al
	an = ai - 1
	if an != 0 {
		h = h + al
		A = am
		ai = an
		goto O
	}
	i = am
	o = D + v - 1
	goto t
P:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bp + 1
	goto Q
u:
	av = i
	E = o
	aw = j
	goto x
v:
	cg = *(*int64)(unsafe.Add(a, uint32(j)))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(i))) = cg
	at = i + 16
	au = o + 1
	goto w
z:
	ch = *(*int64)(unsafe.Add(a, uint32(k)))
	bu = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(p))) = ch
	q = p + 16
	G = F + 1
	goto A
B:
	az = 16
	ci = *(*int64)(unsafe.Add(a, uint32(k+az)))
	bw = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(q))) = ci
	aA = q + az
	H = G + 1
	goto C
D:
	aC = *(*int32)(unsafe.Add(a, _consts[41]))
	if aC == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[42]))
	J = 12
	aD = aC * J
	aE = aD - J
	bA = base.I32_div_u_s(aE, J)
	aF = (bA + 1) & 3
	if aF != 0 {
		goto R
	}
	aL = I
S:
	if uint32(aE) < 36 {
		goto i
	}
	e = aL
T:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == bD {
		goto U
	}
V:
	bF = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if f == bF {
		goto W
	}
X:
	bH = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if f == bH {
		goto Y
	}
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(e+36)))
	if f == bJ {
		goto aa
	}
ab:
	aQ = e + 48
	if aQ != I+aD {
		e = aQ
		goto T
	}
i:
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+10)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(bN)+10)) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = bP
	goto E
R:
	aG = aF * 12
	B = I
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if f == bB {
		goto ad
	}
ae:
	aI = 12
	aJ = B + aI
	aK = aG - aI
	if aK != 0 {
		aG = aK
		B = aJ
		goto ac
	}
	aL = aJ
	goto S
ad:
	aH = B + 4
	bC = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bC + d
	goto ae
U:
	aM = e + 4
	bE = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bE + d
	goto V
W:
	aN = e + 16
	bG = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bG + d
	goto X
Y:
	aO = e + 28
	bI = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bI + d
	goto Z
aa:
	aP = e + 40
	bK = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bK + d
	goto ab
c:
	*(*int32)(unsafe.Add(a, uint32(K))) = Q
	goto g
j:
	Q = t
	goto c
G:
	cb = *(*int32)(unsafe.Add(a, uint32(s)+16))
	O = 0
	P = cb + 8
af:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cc != 0 {
		Q = O
		goto c
	}
	aT = O + 1
	if t != aT {
		O = aT
		P = P + 24
		goto af
	}
	goto j
ag:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	L = 0
	N = b9 + 8
ah:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ca != 0 {
		Q = L
		goto c
	}
	aS = L + 1
	if t != aS {
		L = aS
		N = N + 16
		goto ah
	}
	goto j
F:
	if t != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	goto g
}
func Fn7497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ag, aD, bz, bA, bB, bC, bD, bE, bF, b, bG, bH, bI, bJ, ah, ai int32
	var aj, ak, al, am, an, aE, bK, r, s, t, u, v, w, x, j, k int32
	var n, p, y, z, q, l, aF, aG, bL, bM, J, aH, aI, aJ, A, N int32
	var bN, bO, aK, bP, bQ, aL, bR, bS, aM, bT, bU, O, aN, aO, aP, ao int32
	var ap, aQ, bV, bW, aq, aR, aS, aT, bX, aU, aV, aW, aX, aY, aZ, a0 int32
	var E, F, G, H, B, I, C, c, d, g, e, h, f, i, ar, bY int32
	var bZ, b0, o, b1, b2, b3, a1, as, b4, b5, b6, a2, P, a3, Q, R int32
	var at, au, b7, a4, b8, a5, av, a6, aw, ax, a7, a8, a9, ba, bb, b9 int32
	var ca, cb, cc, bc, ay, cd, ce, cf, K, S, T, az, bd, be, bf, cg int32
	var ch, ci, bg, aA, cj, ck, cl, D, L, U, cm, cn, co, aB, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, aC int32
	ag = 0
	if l1 == ag {
		aC = ag
		goto e
	}
	if l2 == 0 {
		aC = ag
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l4)))
	bA = *(*int32)(unsafe.Add(a, uint32(l3)))
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = l0
	bG = l1
	bH = l2
	bI = l3
	bJ = l4
	ah = bA
	ai = bz
	aj = bB
	ak = bD
	al = bE
	am = bC
	an = bF
	aE = aD & 1
	bK = aD & 2
h:
	r = ah
	s = ai
	t = aj
	u = ak
	v = al
	w = am
	x = an
	j = 0
a:
	if aE != 0 {
		E = r
		F = s
		G = t
		H = u
		B = v
		I = w
		C = x
		goto b
	}
	k = r
	n = s
	p = t
	y = u
	z = v
	q = w
	l = x
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aF == 0 {
		E = k
		F = n
		G = p
		H = y
		B = z
		I = q
		C = l
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aG == 0 {
		E = k
		F = n
		G = p
		H = y
		B = z
		I = q
		C = l
		goto b
	}
	if p == 0 {
		E = k
		F = n
		G = p
		H = y
		B = z
		I = q
		C = l
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(aF+l))))
	if bL != bM {
		c = k
		d = n
		g = p
		e = y
		h = z
		f = q
		i = l
		goto f
	}
	J = l + 1
	if uint32(J) < uint32(aG) {
		goto r
	}
	if uint32(n) < uint32(J) {
		Y = k
		Z = n
		aa = p
		ab = y
		ac = z
		ad = q
		ae = l
		af = 2
		goto c
	}
	aH = 3
	aI = J & aH
	aJ = 0
	if uint32(aH) <= uint32(l) {
		goto s
	}
	aO = k
	aP = aJ
t:
	ao = aO
	ap = aP
	aQ = aI
u:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+ap))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bW)
	aq = 1
	aR = ao + aq
	aS = aQ - aq
	if aS != 0 {
		ao = aR
		ap = ap + aq
		aQ = aS
		goto u
	}
	aT = aR
v:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aU = 0
	aV = aT
	aW = n + (l ^ -1)
	aX = bX
	aY = aU
	aZ = aU
w:
	a0 = 1
	k = aV
	n = aW
	p = p - a0
	y = aX
	z = aY
	q = q + a0
	l = aZ
	goto q
e:
	return aC
c:
	*(*int32)(unsafe.Add(a, uint32(bH))) = aa
	*(*int32)(unsafe.Add(a, uint32(bG))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Z
	*(*int32)(unsafe.Add(a, uint32(bI))) = Y
	aC = af
	goto e
d:
	Y = V
	Z = W
	aa = g
	ab = X
	ac = h
	ad = f
	ae = i
	af = 2
	goto c
x:
	Y = bx
	Z = 0
	aa = g
	ab = by
	ac = h
	ad = f
	ae = i
	af = 2
	goto c
i:
	goto x
j:
	r = bt
	s = bu
	t = g
	u = bv
	v = h + 1
	w = f
	x = i
	j = bw
	goto a
y:
	bs = 0
	Y = E
	Z = F
	aa = bs
	ab = H
	ac = B
	ad = I
	ae = C
	af = bs
	goto c
f:
	ar = base.B2i32(uint32(i) <= uint32(h))
	if ar == 0 {
		goto z
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	o = b0
A:
	if j|aE != 0 {
		goto k
	}
	if base.B2i32(o != 32)&base.B2i32(o != 9) != 0 {
		goto k
	}
	if 1 < uint32(e) {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b1 == 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(d) < uint32(b2+1) {
		V = c
		W = d
		X = e
		goto d
	}
	b3 = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b3)
	a1 = c + 1
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if as != 0 {
		goto B
	}
C:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ah = as + a1
	ai = d + (b5 ^ -1)
	aj = g
	ak = b6
	al = h
	am = f
	an = i
	goto h
b:
	if uint32(B) < uint32(C) {
		c = E
		d = F
		g = G
		e = H
		h = B
		f = I
		i = C
		goto f
	}
	if G == 0 {
		goto y
	}
	c = E
	d = F
	g = G
	e = H
	h = B
	f = I
	i = C
	goto f
r:
	aV = k
	aW = n
	aX = y
	aY = z
	aZ = J
	goto w
s:
	A = aJ
D:
	N = k + A
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN+A))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bO)
	aK = 1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+A+aK))))
	*(*uint8)(unsafe.Add(a, uint32(N+aK))) = uint8(bQ)
	aL = 2
	bR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+A+aL))))
	*(*uint8)(unsafe.Add(a, uint32(N+aL))) = uint8(bS)
	aM = 3
	bT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+A+aM))))
	*(*uint8)(unsafe.Add(a, uint32(N+aM))) = uint8(bU)
	O = A + 4
	if J&-4 != O {
		A = O
		goto D
	}
	aN = k + O
	if aI == 0 {
		aT = aN
		goto v
	}
	aO = aN
	aP = O
	goto t
z:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(bY+h))))
	o = bZ
	goto A
k:
	if bK != 0 {
		goto E
	}
F:
	if base.B2i32(64 < uint32(o-62))&base.B2i32(28 <= uint32(o-33)) != 0 {
		goto m
	}
	if 1 < uint32(e) {
		K = c
		S = d
		T = e
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ca == 0 {
		K = c
		S = d
		T = e
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(d) < uint32(cb+1) {
		V = c
		W = d
		X = e
		goto d
	}
	cc = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cc)
	bc = c + 1
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ay != 0 {
		goto G
	}
H:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	K = bc + ay
	S = d + (ce ^ -1)
	T = cf
n:
	if S == 0 {
		bx = K
		by = T
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(o)
	az = 1
	bd = T - az
	be = S - az
	bf = K + az
	if uint32(i) <= uint32(h) {
		bm = bf
		bn = be
		bo = bd
		bp = j
		goto o
	}
	bt = bf
	bu = be
	bv = bd
	bw = j
	goto j
l:
	if d == 0 {
		bx = c
		by = e
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a2 == 0 {
		goto g
	}
	P = 1
	if g == P {
		r = c
		s = d
		t = P
		u = e
		v = h
		w = f
		x = i
		j = P
		goto a
	}
	a3 = 0
	Q = a3
	R = P
	at = a3
I:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f+at))))
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(Q+a2))))
	if au == b7 {
		goto J
	}
	if Q != 0 {
		goto g
	}
	if base.B2i32(au != 32)&base.B2i32(au != 9) != 0 {
		goto g
	}
	a5 = 0
	av = R + 1
K:
	a6 = at + 1
	if g-1 != a6 {
		Q = a5
		R = av
		at = a6
		goto I
	}
	aw = av
L:
	if aw != 0 {
		r = c
		s = d
		t = g
		u = e
		v = h
		w = f
		x = i
		j = aw
		goto a
	}
g:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(o)
	ax = 1
	a7 = e - ax
	a8 = d - ax
	a9 = c + ax
	if ar == 0 {
		goto M
	}
	ba = 1
	bb = 0
	ah = a9
	ai = a8
	aj = g - ba
	ak = a7
	al = bb
	am = f + ba
	an = bb
	goto h
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, a1, b4, as)
	goto C
J:
	a4 = Q + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(a4) < uint32(b8) {
		a5 = a4
		av = R
		goto K
	}
	aw = R
	goto L
M:
	r = a9
	s = a8
	t = g
	u = a7
	v = h + 1
	w = f
	x = i
	j = 0
	goto a
o:
	bq = 1
	br = 0
	r = bm
	s = bn
	t = g - bq
	u = bo
	v = br
	w = f + bq
	x = br
	j = bp
	goto a
m:
	if 3 < uint32(e) {
		D = c
		L = d
		U = e
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cg == 0 {
		D = c
		L = d
		U = e
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(d) < uint32(ch+1) {
		V = c
		W = d
		X = e
		goto d
	}
	ci = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ci)
	bg = c + 1
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aA != 0 {
		goto N
	}
O:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = bg + aA
	L = d + (ck ^ -1)
	U = cl
p:
	if uint32(L) < 3 {
		V = D
		W = L
		X = U
		goto d
	}
	cm = 61
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(cm)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(o&15)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(cn)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>4))+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(co)
	aB = 3
	bh = U - aB
	bi = L - aB
	bj = D + aB
	bk = 0
	bl = j - base.B2i32(j != bk)
	if ar == bk {
		bt = bj
		bu = bi
		bv = bh
		bw = bl
		goto j
	}
	bm = bj
	bn = bi
	bo = bh
	bp = bl
	goto o
E:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(b9) <= uint32(e) {
		goto m
	}
	goto F
G:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, bc, cd, ay)
	goto H
N:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, bg, cj, aA)
	goto O
}
func Fn7671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, J, a3, p, a4, Y, Z, a5, aa, a6, q, ab, ac, a7, r, ad int32
	var s, a8, ae, af, a9, ag, ba, t, ah, bb, u, ai, v, bc, aj, ak int32
	var bd, al, w, be, bf, am, an, x, ao, bg, ap, aq, bh, bi, ar, h int32
	var K, as, y, bj, at, au, bk, av, z, bl, bm, i, bn, bo, bp, bq int32
	var br, bs, bt, bu, j, b, L, c, bv, N, aw, ax, bw, ay, az, A int32
	var aA, O, P, bx, aB, aC, B, aD, by, Q, aE, aF, aG, f, R, d int32
	var bz, S, aH, aI, bA, aJ, aK, C, aL, T, U, bB, aM, aN, D, aO int32
	var bC, V, aP, aQ, aR, g, aS, bD, aT, bE, aU, bF, aV, E, bG, aW int32
	var bH, bI, e, aX, bJ, aY, bK, bL, aZ, bM, bN, a0, bO, bP, bQ, a1 int32
	var bR, bS, a2, bT, bU, bV, W, X, F, G, H, k, l, n, o, bW int32
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(J-6) <= 4294967292 {
		goto t
	}
	p = l0 + 48
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a4 != 6 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if aa != 0 {
		q = aa
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, 12))
	r = a6
	ad = 0
v:
	s = l0 - -64
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a8 != 6 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if ag != 0 {
		t = ag
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, 12))
	u = ba
	ai = 0
x:
	v = l0 + 80
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bc != 6 {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al != 0 {
		w = al
		goto r
	}
	am = 0
z:
	if J == 3 {
		goto A
	}
	x = l0 + 96
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ao != 6 {
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	ar = bi
C:
	h = ar
	K = 0
D:
	as = 0
	if J != 5 {
		i = as
		goto d
	}
	y = l0 + 112
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bj != 6 {
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av == 0 {
		i = as
		goto d
	}
	z = av
F:
	bl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bm = Fn27955(m, z+16)
	a = m.M
	if bl == bm {
		i = z
		goto d
	}
	F = y
	G = 5
	H = 9
e:
	k = H
	l = 16
	n = F
	o = G
b:
	Fn9525(m, k, o, 0, l, n)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	return
t:
	Fn9524(m, 3, 5)
	a = m.M
	a3 = m.ExcPending
	if a3 == 0 {
		k = 1
		l = I
		n = I
		o = I
		goto b
	}
a:
	return
f:
	F = W
	G = X
	H = 9
	goto e
p:
	ab = 16
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a7 = Fn27955(m, q+ab)
	a = m.M
	if ac == a7 {
		r = ac
		ad = q
		goto v
	}
	k = 9
	l = ab
	n = p
	o = 1
	goto b
u:
	Y = 1
	Z = Fn9542(m, p, Y)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if Z != 0 {
		q = Z
		goto p
	}
	W = p
	X = Y
	goto f
q:
	ah = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bb = Fn27955(m, t+16)
	a = m.M
	if ah == bb {
		u = ah
		ai = t
		goto x
	}
	F = s
	G = 2
	H = 9
	goto e
w:
	ae = 2
	af = Fn9542(m, s, ae)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if af != 0 {
		t = af
		goto q
	}
	k = 9
	l = 16
	n = s
	o = ae
	goto b
r:
	be = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bf = Fn27955(m, w+16)
	a = m.M
	if be == bf {
		am = w
		goto z
	}
	F = v
	G = 3
	H = 9
	goto e
y:
	aj = 3
	ak = Fn9542(m, v, aj)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if ak == 0 {
		W = v
		X = aj
		goto f
	}
	w = ak
	goto r
g:
	return
c:
	L = ad + 16
	if r == 0 {
		f = L
		goto h
	}
	c = Fn9495(m, L, r)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	N = r
G:
	aw = N + c - 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if base.B2i32(5 <= uint32(ax-9))&base.B2i32(ax != 32) == 0 {
		goto H
	}
I:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if az == 0 {
		f = c
		goto h
	}
	A = 0
	aA = az
	O = c
J:
	P = aA & 255
	if base.B2i32(P == 127)|base.B2i32(uint32(P) < 32) == 0 {
		Q = A
		goto i
	}
	if P != 13 {
		goto j
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	if bx != 10 {
		goto j
	}
	aB = A + 2
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c+aB))))
	if base.B2i32(aC != 32)&base.B2i32(aC != 9) != 0 {
		goto j
	}
	B = aB
K:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(B+c+1))))
	if base.B2i32(aD != 32)&base.B2i32(aD != 9) != 0 {
		goto L
	}
	B = B + 1
	goto K
A:
	an = 0
	j = an
	b = an
	goto c
B:
	if ao == 7 {
		goto M
	}
	ap = 4
	aq = Fn9542(m, x, ap)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if aq != 0 {
		ar = aq
		goto C
	}
	k = 9
	l = 26
	n = x
	o = ap
	goto b
M:
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	h = 0
	K = bg
	goto D
d:
	if h != 0 {
		goto N
	}
	if K == 0 {
		goto O
	}
	bs = Fn7668(m, K)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	if bu != 0 {
		goto g
	}
	j = i
	b = bs
	goto c
E:
	at = 5
	au = Fn9542(m, y, at)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if au == 0 {
		W = y
		X = at
		goto f
	}
	z = au
	goto F
N:
	bn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = Fn27955(m, h+16)
	a = m.M
	if bn != bo {
		goto P
	}
	bq = Fn7830(m, h, 2)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	j = i
	b = bq
	goto c
P:
	Fn9533(m, 4, 8540414, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	return
O:
	j = i
	b = 0
	goto c
h:
	R = ai + 16
	if u == 0 {
		g = R
		goto k
	}
	d = Fn9495(m, R, u)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	S = u
Q:
	aH = d + S - 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if base.B2i32(5 <= uint32(aI-9))&base.B2i32(aI != 32) == 0 {
		goto R
	}
S:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aK == 0 {
		g = d
		goto k
	}
	C = 0
	aL = aK
	T = d
T:
	U = aL & 255
	if base.B2i32(U == 127)|base.B2i32(uint32(U) < 32) == 0 {
		V = C
		goto l
	}
	if U != 13 {
		goto m
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(T+1))))
	if bB != 10 {
		goto m
	}
	aM = C + 2
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+aM))))
	if base.B2i32(aN != 32)&base.B2i32(aN != 9) != 0 {
		goto m
	}
	D = aM
U:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(D+d+1))))
	if base.B2i32(aO != 32)&base.B2i32(aO != 9) != 0 {
		goto V
	}
	D = D + 1
	goto U
H:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bw)
	ay = N - 1
	if ay != 0 {
		N = ay
		goto G
	}
	goto I
W:
	f = c
	goto h
i:
	aE = Q + 1
	aF = c + aE
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aG != 0 {
		A = aE
		aA = aG
		O = aF
		goto J
	}
	goto W
L:
	Q = B
	goto i
j:
	by = 32
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(by)
	Q = A
	goto i
k:
	aS = 0
	bD = *(*int32)(unsafe.Add(a, _consts[44]))
	aT = Fn11250(m, bD, 8516465, 27)
	a = m.M
	if aT == aS {
		goto X
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(bE+20)))
	bF = *(*int32)(unsafe.Add(a, _consts[45]))
	if aU != 0 {
		goto Y
	}
	aV = bF
Z:
	E = aV
aa:
	if E != 0 {
		goto ab
	}
ac:
	if j == 0 {
		e = aS
		goto ad
	}
	aW = j
ae:
	bH = Fn7395(m, aW)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	e = bH
ad:
	aX = am + 16
	if b != 0 {
		goto af
	}
	bP = Fn7672(m, f, g, aX, 0, e)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		goto ag
	}
	a1 = 2
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a1
n:
	if e == 0 {
		goto o
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bR&64 != 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = bS - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto o
	}
	Fn9438(m, e)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
o:
	if f != L {
		goto ai
	}
s:
	if g == R {
		goto g
	}
	Fn9438(m, g)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto g
R:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bA)
	aJ = S - 1
	if aJ != 0 {
		S = aJ
		goto Q
	}
	goto S
aj:
	g = d
	goto k
l:
	aP = V + 1
	aQ = d + aP
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if aR != 0 {
		C = aP
		aL = aR
		T = aQ
		goto T
	}
	goto aj
V:
	V = D
	goto l
m:
	bC = 32
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bC)
	V = C
	goto l
X:
	E = 0
	goto aa
Y:
	aV = aU
	goto Z
ab:
	bG = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bG != 0 {
		aW = E
		goto ae
	}
	goto ac
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bJ != 0 {
		goto ak
	}
	aY = 0
al:
	bK = Fn7672(m, f, g, aX, aY, e)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		goto am
	}
	aZ = 2
an:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aZ
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bM&64 != 0 {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = bN - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	if a0 != 0 {
		goto n
	}
	Fn9438(m, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto n
ak:
	aY = b + 16
	goto al
am:
	aZ = 3
	goto an
ag:
	a1 = 3
	goto ah
ai:
	Fn9438(m, f)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn7826(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, aP, b, A, aQ, B, aR, aS, S, T, aT, C, D, aU, aV, U int32
	var V, aW, E, F, G, aX, aY, W, aZ, a0, H, X, Y, a1, Z, a2 int32
	var a3, n, r, s, aa, ab, ac, I, J, t, u, ad, ae, af, v, c int32
	var ag, l, g, ah, d, ai, a4, w, aj, a5, ak, al, am, an, K, ao int32
	var a6, L, ap, aq, ar, e, a7, j, h, a8, a9, ba, bb, bc, bd, be int32
	var as, x, at, bf, bg, au, av, o, bh, y, aw, bi, ax, ay, az, aA int32
	var N, aB, bj, O, aC, aD, aE, f, bk, k, i, bl, bm, bn, bo, bp int32
	var bq, br, aF, z, aG, bs, bt, aH, aI, p, aJ, aK, P, Q, R, aL int32
	var aM, aN, aO, bu int32
	q = 0
	aP = m.G0
	b = aP - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A-5) <= 4294967292 {
		goto l
	}
	B = l0 + 48
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aR == 6 {
		goto m
	}
	S = 1
	T = Fn9542(m, B, S)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if T == 0 {
		aJ = B
		aK = S
		goto f
	}
	C = T
n:
	D = l0 - -64
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aU == 6 {
		goto o
	}
	U = 2
	V = Fn9542(m, D, U)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if V == 0 {
		aJ = D
		aK = U
		goto f
	}
	E = V
p:
	F = 1
	if A == 2 {
		n = F
		goto b
	}
	G = l0 + 80
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aX == 4 {
		goto q
	}
	W = 3
	aZ = Fn9548(m, G, b+12, W)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto g
	}
	P = G
	Q = 0
	R = W
h:
	aL = P
	aM = Q
	aN = R
	aO = 9
r:
	Fn9525(m, aO, aN, 0, aM, aL)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
e:
	m.G0 = b + 272
	return
l:
	Fn9524(m, 2, 4)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		aL = q
		aM = 0
		aN = q
		aO = 1
		goto r
	}
a:
	return
f:
	P = aJ
	Q = 4
	R = aK
	goto h
m:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aS
	goto n
o:
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aV
	goto p
b:
	r = *(*int32)(unsafe.Add(a, uint32(C)+12))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s < 0 {
		goto s
	}
	if uint32(s) <= uint32(r) {
		J = s
		goto t
	}
	I = r
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	J = I
t:
	t = r - J
	if n != 0 {
		v = t
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u < 0 {
		goto v
	}
	if uint32(u) <= uint32(t) {
		c = u
		goto w
	}
	v = t
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	c = v
w:
	if c == 0 {
		goto x
	}
	ag = 16
	l = E + ag
	g = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ah = l + g
	d = J + C + ag
	ai = d + c
	if l2 != 0 {
		goto y
	}
	if g == 1 {
		goto z
	}
	az = 0
	base.MemoryFill(m, b+16, az, int32(256))
	if g == az {
		goto j
	}
	aA = g & 7
	if aA != 0 {
		goto A
	}
	aE = l
B:
	if uint32(g) < 8 {
		goto j
	}
	f = aE
C:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = b + 16
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(bk+k))) = uint8(i)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
	*(*uint8)(unsafe.Add(a, uint32(bl+k))) = uint8(i)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	*(*uint8)(unsafe.Add(a, uint32(bm+k))) = uint8(i)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint8)(unsafe.Add(a, uint32(bn+k))) = uint8(i)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	*(*uint8)(unsafe.Add(a, uint32(bo+k))) = uint8(i)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint8)(unsafe.Add(a, uint32(bp+k))) = uint8(i)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	*(*uint8)(unsafe.Add(a, uint32(bq+k))) = uint8(i)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	*(*uint8)(unsafe.Add(a, uint32(br+k))) = uint8(i)
	aF = f + 8
	if aF != ah {
		f = aF
		goto C
	}
j:
	if c <= 0 {
		goto D
	}
	z = d
	aG = c
E:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+(b+16)))))
	if bt != 0 {
		p = z
		goto c
	}
	aH = 1
	aI = aG - aH
	if aI != 0 {
		z = z + aH
		aG = aI
		goto E
	}
F:
	p = ai
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p - d
	goto e
g:
	if A != 4 {
		n = F
		goto b
	}
	H = l0 + 96
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if X != 4 {
		goto G
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	n = 0
	goto b
q:
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	goto g
H:
	Z = 4
	a2 = Fn9548(m, H, b+8, Z)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		P = H
		Q = Y
		R = Z
		goto h
	}
	n = 0
	goto b
G:
	Y = 1
	if X != Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = F
	goto b
s:
	aa = r + s
	ab = 0
	if ab < aa {
		goto I
	}
	ac = ab
J:
	I = ac
	goto u
I:
	ac = aa
	goto J
v:
	ad = t + u
	ae = 0
	if ae < ad {
		goto K
	}
	af = ae
L:
	v = af
	goto i
K:
	af = ad
	goto L
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto e
y:
	if g == 1 {
		goto M
	}
	am = 0
	base.MemoryFill(m, b+16, am, int32(256))
	if g == am {
		goto k
	}
	an = g & 7
	if an != 0 {
		goto N
	}
	ar = l
O:
	if uint32(g) < 8 {
		goto k
	}
	e = ar
P:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = b + 16
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(a7+j))) = uint8(h)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+h))))
	*(*uint8)(unsafe.Add(a, uint32(a8+j))) = uint8(h)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	*(*uint8)(unsafe.Add(a, uint32(a9+j))) = uint8(h)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	*(*uint8)(unsafe.Add(a, uint32(ba+j))) = uint8(h)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	*(*uint8)(unsafe.Add(a, uint32(bb+j))) = uint8(h)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	*(*uint8)(unsafe.Add(a, uint32(bc+j))) = uint8(h)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	*(*uint8)(unsafe.Add(a, uint32(bd+j))) = uint8(h)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	*(*uint8)(unsafe.Add(a, uint32(be+j))) = uint8(h)
	as = e + 8
	if as != ah {
		e = as
		goto P
	}
k:
	if c <= 0 {
		goto Q
	}
	x = d
	at = c
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+(b+16)))))
	if bg == 0 {
		o = x
		goto d
	}
	au = 1
	av = at - au
	if av != 0 {
		x = x + au
		at = av
		goto R
	}
S:
	o = ai
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o - d
	goto e
M:
	if c <= 0 {
		goto T
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	w = d
	aj = c
U:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a5 != a4 {
		o = w
		goto d
	}
	ak = 1
	al = aj - ak
	if al != 0 {
		w = w + ak
		aj = al
		goto U
	}
	goto S
T:
	o = d
	goto d
N:
	K = l
	ao = an
V:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(a6+(b+16)))) = uint8(L)
	ap = K + L
	aq = ao - L
	if aq != 0 {
		K = ap
		ao = aq
		goto V
	}
	ar = ap
	goto O
Q:
	o = d
	goto d
z:
	if c <= 0 {
		goto W
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	y = d
	aw = c
X:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bi == bh {
		p = y
		goto c
	}
	ax = 1
	ay = aw - ax
	if ay != 0 {
		y = y + ax
		aw = ay
		goto X
	}
	goto F
W:
	p = d
	goto c
A:
	N = l
	aB = aA
Y:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(bj+(b+16)))) = uint8(O)
	aC = N + O
	aD = aB - O
	if aD != 0 {
		N = aC
		aB = aD
		goto Y
	}
	aE = aC
	goto B
D:
	p = d
	goto c
}
func Fn7946(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aA, ci, d, cj, aB, ck, u, cl, cm, aC, aD, cn, aE, aF, aG, aH int32
	var co, c, r, cp, v, aI, cq, cr, b, aJ, aK, aL, o, aM, aN, aO int32
	var w, x, aP, cs, aQ, ct, aR, y, aS, z, cu, cv, e, A, aT, cw int32
	var aU, aV, aW, B, C, aX, cx, aY, cy, aZ, D, a0, E, cz, cA, f int32
	var F, a1, cB, a2, a3, a4, G, H, a5, cC, a6, cD, a7, I, a8, J int32
	var cE, cF, g, K, a9, cG, ba, bb, bc, L, N, bd, cH, be, cI, bf int32
	var O, bg, P, cJ, cK, h, Q, bh, cL, bi, bj, bk, R, S, bl, cM int32
	var bm, cN, bn, T, bo, U, cO, cP, i, V, bp, cQ, bq, br, bs, W int32
	var X, bt, cR, bu, cS, bv, Y, bw, Z, cT, cU, j, aa, bx, cV, by int32
	var bz, bA, ab, ac, bB, cW, bC, cX, bD, ad, bE, ae, cY, cZ, k, af int32
	var bF, c0, bG, bH, bI, ag, ah, bJ, c1, bK, c2, bL, ai, bM, aj, c3 int32
	var c4, l, ak, bN, c5, bO, bP, bQ, al, am, bR, c6, bS, c7, bT, an int32
	var bU, ao, c8, c9, n, bV, bW, da, bX, bY, bZ, ap, aq, b0, db, b1 int32
	var dc, b2, ar, b3, as, dd, de, df, dg, dh, b4, p, di, b5, b6, b7 int32
	var at, au, b8, dj, b9, dk, ca, av, cb, aw, dl, dm, dn, do, dp, dq int32
	var s, cc, dr, q, ds, dt, du, dv, dw, dx, dy, ax, dz, cd, dA, dB int32
	var t, ce, dC, dD, ay, az, dE, cf, dF, dG, dH, dI, cg, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV int64
	var ch float64
	_ = dP
	aA = 0
	ci = m.G0
	d = ci - 16
	m.G0 = d
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cj != 2 {
		goto L
	}
	u = l0 - -64
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cl == 6 {
		goto M
	}
	aC = 2
	aD = Fn9542(m, u, aC)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if aD != 0 {
		c = aD
		goto g
	}
	aE = u
	aF = 9
	aG = aC
	aH = 4
N:
	Fn9525(m, aF, aG, 0, aH, aE)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
d:
	m.G0 = d + 16
	return
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cp = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if cp == 0 {
		goto O
	}
	v = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aI
	cq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if aI&65280 == 0 {
		b = d
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cr + 1
	b = d
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = *(*int32)(unsafe.Add(a, _consts[46]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+176))
	o = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if aJ == o {
		goto P
	}
	e = aJ
	A = aK
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(A)+216))
	cw = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if cw == e {
		goto R
	}
	f = e
	F = A
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+220))
	cB = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if cB == f {
		goto T
	}
	g = f
	K = F
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)+180))
	cG = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if cG == g {
		goto V
	}
	h = g
	Q = K
W:
	bh = *(*int32)(unsafe.Add(a, uint32(Q)+120))
	cL = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if cL == h {
		goto X
	}
	i = h
	V = Q
Y:
	bp = *(*int32)(unsafe.Add(a, uint32(V)+184))
	cQ = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if cQ == i {
		goto Z
	}
	j = i
	aa = V
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if cV == j {
		goto ab
	}
	k = j
	af = aa
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(af)+212))
	c0 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if c0 == k {
		goto ad
	}
	l = k
	ak = af
ae:
	bN = *(*int32)(unsafe.Add(a, uint32(ak)+172))
	c5 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	if c5 == l {
		goto af
	}
	n = l
	bV = ak
ag:
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+248))
	da = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if n != da {
		goto i
	}
	bX = 16
	bY = c + bX
	bZ = bW + bX
	if bY == bZ {
		goto ah
	}
	if n == 0 {
		goto j
	}
	ap = bY
	aq = bZ
	b0 = n
ai:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[47]))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[47]))))
	if b1 == b2 {
		goto aj
	}
	as = b1 - b2
k:
	if as != 0 {
		goto i
	}
	Fn11635(m, b)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
b:
	if b == d {
		goto ak
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
L:
	aB = 2
	Fn9524(m, aB, aB)
	a = m.M
	ck = m.ExcPending
	if ck == 0 {
		aE = aA
		aF = 1
		aG = aA
		aH = 0
		goto N
	}
a:
	return
M:
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	c = cm
	goto g
O:
	b = r + 8
	goto h
m:
	Fn11637(m, b)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
al:
	dq = m.G0
	s = dq - 16
	m.G0 = s
e:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cc != 10 {
		goto am
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	if ce == 1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ce - 1
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if cf&65280 == 0 {
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = dF + 1
	goto e
ao:
	Fn11642(m, b)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto b
n:
	Fn11634(m, b)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto b
o:
	Fn11632(m, b)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto b
P:
	aM = 16
	aN = c + aM
	aO = aL + aM
	if aN == aO {
		goto ap
	}
	if o == 0 {
		goto p
	}
	w = aN
	x = aO
	aP = o
aq:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[47]))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[47]))))
	if aQ == aR {
		goto ar
	}
	z = aQ - aR
q:
	if z == 0 {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, _consts[46]))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = cv
	A = cu
	goto Q
ap:
	z = 0
	goto q
p:
	z = base.B2i32(uint32(o) < uint32(o)) - base.B2i32(uint32(o) < uint32(o))
	goto q
ar:
	y = 1
	aS = aP - y
	if aS != 0 {
		w = w + y
		x = x + y
		aP = aS
		goto aq
	}
	goto p
R:
	aU = 16
	aV = c + aU
	aW = aT + aU
	if aV == aW {
		goto as
	}
	if e == 0 {
		goto r
	}
	B = aV
	C = aW
	aX = e
at:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[47]))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+uint32(_consts[47]))))
	if aY == aZ {
		goto au
	}
	E = aY - aZ
s:
	if E == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, _consts[46]))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = cA
	F = cz
	goto S
as:
	E = 0
	goto s
r:
	E = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto s
au:
	D = 1
	a0 = aX - D
	if a0 != 0 {
		B = B + D
		C = C + D
		aX = a0
		goto at
	}
	goto r
T:
	a2 = 16
	a3 = c + a2
	a4 = a1 + a2
	if a3 == a4 {
		goto av
	}
	if f == 0 {
		goto t
	}
	G = a3
	H = a4
	a5 = f
aw:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+uint32(_consts[47]))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[47]))))
	if a6 == a7 {
		goto ax
	}
	J = a6 - a7
u:
	if J == 0 {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, _consts[46]))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = cF
	K = cE
	goto U
av:
	J = 0
	goto u
t:
	J = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto u
ax:
	I = 1
	a8 = a5 - I
	if a8 != 0 {
		G = G + I
		H = H + I
		a5 = a8
		goto aw
	}
	goto t
V:
	ba = 16
	bb = c + ba
	bc = a9 + ba
	if bb == bc {
		goto ay
	}
	if g == 0 {
		goto v
	}
	L = bb
	N = bc
	bd = g
az:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[47]))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[47]))))
	if be == bf {
		goto aA
	}
	P = be - bf
w:
	if P == 0 {
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[46]))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = cK
	Q = cJ
	goto W
ay:
	P = 0
	goto w
v:
	P = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto w
aA:
	O = 1
	bg = bd - O
	if bg != 0 {
		L = L + O
		N = N + O
		bd = bg
		goto az
	}
	goto v
i:
	if b == d {
		goto aB
	}
aC:
	dh = *(*int32)(unsafe.Add(a, _consts[46]))
	b4 = *(*int32)(unsafe.Add(a, uint32(dh)+188))
	p = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != di {
		goto x
	}
	b5 = 16
	b6 = c + b5
	b7 = b4 + b5
	if b6 == b7 {
		goto aD
	}
	if p == 0 {
		goto y
	}
	at = b6
	au = b7
	b8 = p
aE:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[47]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[47]))))
	if b9 == ca {
		goto aF
	}
	aw = b9 - ca
z:
	if aw != 0 {
		goto x
	}
	Fn11873(m, 8813543, 0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto d
aG:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if de == 6 {
		goto b
	}
	Fn11638(m, b)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto b
X:
	bi = 16
	bj = c + bi
	bk = bh + bi
	if bj == bk {
		goto aH
	}
	if h == 0 {
		goto A
	}
	R = bj
	S = bk
	bl = h
aI:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[47]))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[47]))))
	if bm == bn {
		goto aJ
	}
	U = bm - bn
B:
	if U == 0 {
		goto aG
	}
	cO = *(*int32)(unsafe.Add(a, _consts[46]))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = cP
	V = cO
	goto Y
aH:
	U = 0
	goto B
A:
	U = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto B
aJ:
	T = 1
	bo = bl - T
	if bo != 0 {
		R = R + T
		S = S + T
		bl = bo
		goto aI
	}
	goto A
Z:
	bq = 16
	br = c + bq
	bs = bp + bq
	if br == bs {
		goto aK
	}
	if i == 0 {
		goto C
	}
	W = br
	X = bs
	bt = i
aL:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[47]))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[47]))))
	if bu == bv {
		goto aM
	}
	Z = bu - bv
D:
	if Z == 0 {
		goto ao
	}
	cT = *(*int32)(unsafe.Add(a, _consts[46]))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = cU
	aa = cT
	goto aa
aK:
	Z = 0
	goto D
C:
	Z = base.B2i32(uint32(i) < uint32(i)) - base.B2i32(uint32(i) < uint32(i))
	goto D
aM:
	Y = 1
	bw = bt - Y
	if bw != 0 {
		W = W + Y
		X = X + Y
		bt = bw
		goto aL
	}
	goto C
ab:
	by = 16
	bz = c + by
	bA = bx + by
	if bz == bA {
		goto aN
	}
	if j == 0 {
		goto E
	}
	ab = bz
	ac = bA
	bB = j
aO:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[47]))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+uint32(_consts[47]))))
	if bC == bD {
		goto aP
	}
	ae = bC - bD
F:
	if ae == 0 {
		goto al
	}
	cY = *(*int32)(unsafe.Add(a, _consts[46]))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = cZ
	af = cY
	goto ac
aN:
	ae = 0
	goto F
E:
	ae = base.B2i32(uint32(j) < uint32(j)) - base.B2i32(uint32(j) < uint32(j))
	goto F
aP:
	ad = 1
	bE = bB - ad
	if bE != 0 {
		ab = ab + ad
		ac = ac + ad
		bB = bE
		goto aO
	}
	goto E
ad:
	bG = 16
	bH = c + bG
	bI = bF + bG
	if bH == bI {
		goto aQ
	}
	if k == 0 {
		goto G
	}
	ag = bH
	ah = bI
	bJ = k
aR:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[47]))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[47]))))
	if bK == bL {
		goto aS
	}
	aj = bK - bL
H:
	if aj == 0 {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[46]))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = c4
	ak = c3
	goto ae
aQ:
	aj = 0
	goto H
G:
	aj = base.B2i32(uint32(k) < uint32(k)) - base.B2i32(uint32(k) < uint32(k))
	goto H
aS:
	ai = 1
	bM = bJ - ai
	if bM != 0 {
		ag = ag + ai
		ah = ah + ai
		bJ = bM
		goto aR
	}
	goto G
af:
	bO = 16
	bP = c + bO
	bQ = bN + bO
	if bP == bQ {
		goto aT
	}
	if l == 0 {
		goto I
	}
	al = bP
	am = bQ
	bR = l
aU:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[47]))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[47]))))
	if bS == bT {
		goto aV
	}
	ao = bS - bT
J:
	if ao == 0 {
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[46]))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = c9
	bV = c8
	goto ag
aT:
	ao = 0
	goto J
I:
	ao = base.B2i32(uint32(l) < uint32(l)) - base.B2i32(uint32(l) < uint32(l))
	goto J
aV:
	an = 1
	bU = bR - an
	if bU != 0 {
		al = al + an
		am = am + an
		bR = bU
		goto aU
	}
	goto I
ah:
	as = 0
	goto k
j:
	as = base.B2i32(uint32(n) < uint32(n)) - base.B2i32(uint32(n) < uint32(n))
	goto k
aj:
	ar = 1
	b3 = b0 - ar
	if b3 != 0 {
		ap = ap + ar
		aq = aq + ar
		b0 = b3
		goto ai
	}
	goto j
aB:
	Fn11796(m, d)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto aC
x:
	Fn9533(m, 2, 8813793, 0)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto d
aD:
	aw = 0
	goto z
y:
	aw = base.B2i32(uint32(p) < uint32(p)) - base.B2i32(uint32(p) < uint32(p))
	goto z
aF:
	av = 1
	cb = b8 - av
	if cb != 0 {
		at = at + av
		au = au + av
		b8 = cb
		goto aE
	}
	goto y
c:
	m.G0 = s + 16
	goto b
f:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dH
	dV = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(s))) = dV
	Fn9571(m, b)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)))
	dJ = *(*int32)(unsafe.Add(a, uint32(cg)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+56))
	dL = m.T0[dK].(func(*base.Module, int32) int32)(m, cg)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, _consts[46]))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+76))
	dP = Fn11284(m, dL, dO, s)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto c
aW:
	ch = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_eq(ch, ch) != 0 {
		goto f
	}
	Fn11636(m, 8)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto f
am:
	switch cc - 1 {
	case 0:
	default:
		goto f
	case 4:
		goto aW
	case 6:
		goto aX
	case 7:
		goto c
	}
	Fn9571(m, b)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto c
aX:
	dr = *(*int32)(unsafe.Add(a, uint32(b)))
	q = Fn11342(m, dr)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if dt&64 != 0 {
		goto aY
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)))
	if dw != q {
		goto aZ
	}
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = dy - 1
	ax = q
K:
	dz = *(*int32)(unsafe.Add(a, _consts[48]))
	cd = Fn11597(m, dz)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = cd
	goto c
aY:
	du = Fn11278(m, q)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ax = du
	goto K
aZ:
	Fn11796(m, b)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ax = q
	goto K
an:
	dU = *(*int64)(unsafe.Add(a, uint32(t)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dC
	*(*int64)(unsafe.Add(a, uint32(b))) = dU
	Fn9481(m, t)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto e
ak:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn9631(m, dS, d)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn8039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, aC, b, k, aD, aE, aF, aG, u, F, G, aH, i, H, I, J int32
	var aI, K, L, aJ, aK, aL, N, d, aM, aN, aO, h, aP, aQ, aR, aS int32
	var O, P, aT, aU, y, Q, aV, aW, o, R, S, T, aX, n, U, V int32
	var W, aY, X, Y, aZ, a0, a1, Z, e, a2, z, a3, a4, p, g, aa int32
	var A, B, ab, a5, ac, ad, ae, af, a6, a7, a8, ag, a9, q, ba, bb int32
	var bc, bd, be, ah, bf, bg, bh, ai, bi, aj, l, v, ak, al, bj, r int32
	var am, an, ao, bk, ap, aq, bl, bm, bn, ar, f, bo, as, bp, j, bq int32
	var br, bs, s, at, bt, bu, bv, bw, bx, by, bz, au, bA, bB, bC, C int32
	var bD, av, bE, bF, w, aw, bG, ax, bH, ay, az, bI, c, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, t, aA, bR, bS, D, E, bT, aB, bU int32
	var bV int64
	_ = bb
	x = 0
	aC = m.G0
	b = aC - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	k = Fn8012(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	aE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l3 != 0 {
		goto o
	}
	j = 0
p:
	bq = *(*int32)(unsafe.Add(a, _consts[49]))
	if 2 <= uint32(bq) {
		goto q
	}
	s = l0
r:
	at = l1 + l2
	bt = Fn8018(m, s, b+108, at, b+104)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(at) <= uint32(au) {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	if bA != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au - l1
	Fn8924(m, 0, 2, 8540969, b+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
j:
	bC = *(*int32)(unsafe.Add(a, _consts[49]))
	if 2 <= uint32(bC) {
		goto t
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bF == 0 {
		c = j
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aw == 26 {
		goto u
	}
	ay = w
	az = aw
v:
	if az&-1008 != 0 {
		c = j
		goto b
	}
	Fn11207(m, ay)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c = j
b:
	if c == 0 {
		goto k
	}
	Fn11312(m, c)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn9482(m, c)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
k:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = aE
	bM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bM)+24)) = aF
	bN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bN)+20)) = aG
	bO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8013(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bQ != 10 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if aA == 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA - 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	if aB&65280 == 0 {
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bU + 1
g:
	m.G0 = b + 112
	return
a:
	return
o:
	u = Fn11250(m, l3, 8543689, 15)
	a = m.M
	if u == 0 {
		l = x
		goto h
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if F == 10 {
		goto x
	}
	i = u
	H = F
y:
	switch H&255 - 2 {
	case 0, 1:
		goto z
	default:
	case 5:
		goto l
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if I == 10 {
		goto A
	}
	K = i
	L = I
B:
	switch L&255 - 2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8, 9, 13, 15:
		goto K
	case 10:
		goto L
	case 11:
		goto M
	case 12:
		goto N
	case 14:
		goto O
	case 16:
		goto P
	case 17:
		goto Q
	default:
		N = 8710061
	}
R:
	d = N
c:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	Fn11871(m, 8679633, b - -64)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	v = Fn11250(m, l3, 8733933, 9)
	a = m.M
	if v != 0 {
		goto S
	}
T:
	j = l
	goto p
l:
	h = Fn9462(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aQ == 7 {
		goto U
	}
	O = 0
V:
	P = 0
	Fn11252(m, h, O, P, P)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if h == 0 {
		l = x
		goto h
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aU != 7 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if Q == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(y)+16))
	o = aW
	R = Q
W:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	switch S {
	case 0:
		goto f
	default:
		n = o
		U = S
	case 10:
		goto X
	}
Y:
	switch U&255 - 6 {
	case 0:
		goto Z
	default:
	case 2:
		goto aa
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if V == 10 {
		goto ab
	}
	X = n
	Y = V
ac:
	switch Y&255 - 2 {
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
		Z = 8710061
	}
as:
	e = Z
d:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l4
	Fn11871(m, 8679352, b+80)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	c = h
	goto b
z:
	aN = Fn11659(m, i)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		l = x
		goto h
	}
	goto l
x:
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	i = G + 8
	H = aH
	goto y
P:
	N = 8704188
	goto R
D:
	d = 8779819
	goto c
C:
	d = 8799752
	goto c
K:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	d = 8493834
	goto c
O:
	d = 8894789
	goto c
N:
	d = 8890053
	goto c
H:
	d = 8414624
	goto c
M:
	d = 8837936
	goto c
L:
	d = 8838188
	goto c
J:
	d = 8868385
	goto c
G:
	d = 8757634
	goto c
F:
	d = 8493975
	goto c
E:
	d = 8459706
	goto c
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	d = aL + 16
	goto c
A:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	K = J + 8
	L = aI
	goto B
U:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	O = aS
	goto V
i:
	l = h
	goto h
f:
	aj = R - 1
	if aj != 0 {
		o = o + (aV<<1&8 ^ 24)
		R = aj
		goto W
	}
	goto i
X:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	n = T + 8
	U = aX
	goto Y
m:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aa == 0 {
		goto at
	}
	A = p + 16
	B = aa - 1
au:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>3)&28)+uint32(_consts[50])))
	ac = int32(1) << (uint(ab) % 32) & a5
	ad = 0
	if ac == ad {
		goto av
	}
	ae = 1
	if B != 0 {
		A = A + ae
		B = B - ae
		goto au
	}
av:
	af = base.B2i32(ac != ad)
aw:
	if af == 0 {
		goto ax
	}
	q = Fn11703(m, p, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn11297(m, h, q)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bd&64 != 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = be - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto n
	}
	Fn9438(m, q)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
n:
	if g == 0 {
		goto f
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bg&64 != 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = bh - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	Fn9438(m, g)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto f
Z:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	p = a4
	g = 0
	goto m
aa:
	z = Fn11641(m, n)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if z != 0 {
		p = z
		g = z
		goto m
	}
	c = h
	goto b
aq:
	Z = 8704188
	goto as
ae:
	e = 8779819
	goto d
ad:
	e = 8799752
	goto d
al:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	e = 8493834
	goto d
ap:
	e = 8894789
	goto d
ao:
	e = 8890053
	goto d
ai:
	e = 8414624
	goto d
an:
	e = 8837936
	goto d
am:
	e = 8838188
	goto d
ak:
	e = 8868385
	goto d
ah:
	e = 8757634
	goto d
ag:
	e = 8493975
	goto d
af:
	e = 8459706
	goto d
aj:
	aZ = *(*int32)(unsafe.Add(a, uint32(X)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	e = a1 + 16
	goto d
ab:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	X = W + 8
	Y = aY
	goto ac
at:
	af = 1
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l4
	Fn11873(m, 8683782, b+96)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if g == 0 {
		c = h
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a7&64 != 0 {
		c = h
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		c = h
		goto b
	}
	Fn9438(m, g)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	c = h
	goto b
S:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if ak == 10 {
		goto ay
	}
	r = v
	am = ak
az:
	if am&255 != 4 {
		goto aA
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if as < 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 0
	goto T
ay:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	r = al + 8
	am = bj
	goto az
aA:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if an == 10 {
		goto aC
	}
	ap = r
	aq = an
aD:
	switch aq&255 - 2 {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
		goto aH
	case 4:
		goto aI
	case 5:
		goto aJ
	case 6:
		goto aK
	case 7:
		goto aL
	case 8, 9, 13, 15:
		goto aM
	case 10:
		goto aN
	case 11:
		goto aO
	case 12:
		goto aP
	case 14:
		goto aQ
	case 16:
		goto aR
	case 17:
		goto aS
	default:
		ar = 8710061
	}
aT:
	f = ar
e:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	Fn11871(m, 8678653, b+48)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c = l
	goto b
aR:
	ar = 8704188
	goto aT
aF:
	f = 8779819
	goto e
aE:
	f = 8799752
	goto e
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	f = 8493834
	goto e
aQ:
	f = 8894789
	goto e
aP:
	f = 8890053
	goto e
aJ:
	f = 8414624
	goto e
aO:
	f = 8837936
	goto e
aN:
	f = 8838188
	goto e
aL:
	f = 8868385
	goto e
aI:
	f = 8757634
	goto e
aH:
	f = 8493975
	goto e
aG:
	f = 8459706
	goto e
aK:
	bl = *(*int32)(unsafe.Add(a, uint32(ap)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	f = bn + 16
	goto e
aC:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	ap = ao + 8
	aq = bk
	goto aD
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	Fn11873(m, 9211093, b+32)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c = l
	goto b
q:
	br = Fn8017(m, b+104)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	s = br
	goto r
s:
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	if bv == 0 {
		goto aU
	}
aV:
	by = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(by) <= 1 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = j
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	bw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw - l1
	Fn8924(m, 0, 2, 8540937, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto aV
aW:
	Fn11796(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto aX
t:
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	av = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	if av&65280 == 0 {
		c = j
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bE + 1
	c = j
	goto b
u:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if bG&2 == 0 {
		c = j
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ay = ax
	az = bH
	goto v
w:
	bV = *(*int64)(unsafe.Add(a, uint32(t)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	Fn9481(m, t)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn9412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, aP, aQ, ca, r, cb, cc, cd, ce, cf, cg, aR, d, aS, aT, ch int32
	var ci, Y, Z, cj, aU, aa, aV, x, y, ck, aW, cl, cm, aX, ab, aY int32
	var ac, z, cn, aZ, a0, co, cp, ad, ae, cq, a1, af, a2, A, B, cr int32
	var a3, cs, ct, a4, ag, a5, ah, s, n, cu, cv, cw, cx, cy, cz, cA int32
	var cB, a6, cC, cD, cE, cF, a7, cG, a8, cH, ai, a9, h, ba, cI, cJ int32
	var aj, ak, cK, bb, al, bc, C, D, cL, bd, cM, cN, be, am, bf, an int32
	var E, cO, bg, i, bh, cP, cQ, ao, ap, cR, bi, aq, bj, F, G, cS int32
	var bk, cT, cU, bl, ar, bm, as, t, o, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, bn, c3, H, bo, c4, c5, c6, bp, c7, c8, c9, da, db, at, dc int32
	var I, bq, dd, de, au, df, br, p, dg, dh, di, dj, dk, dl, dm, bs int32
	var u, bt, bu, dn, av, bv, do, dp, f, aw, dq, J, bw, dr, ax, ay int32
	var bx, ds, dt, du, by, j, bz, dv, dw, az, aA, dx, bA, aB, bB, K int32
	var L, dy, bC, dz, dA, bD, aC, bE, aD, N, O, bF, dB, dC, dD, dE int32
	var bG, bH, bI, dF, bJ, aE, bK, dG, aF, dH, bL, dI, bM, k, bN, dJ int32
	var dK, aG, aH, dL, bO, aI, bP, P, Q, dM, bQ, dN, dO, bR, aJ, bS int32
	var aK, R, l, bT, dP, dQ, bU, dR, dS, dT, dU, dV, bV, dW, S, dX int32
	var bW, dY, bX, bY, dZ, d0, v, T, bZ, d1, U, d2, b0, d3, d4, d5 int32
	var d6, e, d7, b1, b2, d8, d9, ea, eb, ec, ed, aL, ee, V, b3, ef int32
	var eg, aM, eh, b4, q, ei, ej, ek, el, em, en, eo, b5, w, b6, b7 int32
	var ep, aN, b8, eq, er, g, aO, W, es, b9, et, X, eu, ev, b int32
	_, _, _, _, _, _ = ch, co, cI, cP, dv, dJ
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(c)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	switch aP - 59 {
	case 0, 10:
		goto H
	case 1, 3, 4, 5, 6, 7, 8, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52:
		b = c
		goto a
	case 2:
		goto I
	case 9:
		goto J
	case 53:
		goto K
	case 54:
		goto L
	default:
	}
	if aP != 209 {
		b = c
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	if ca&8 == 0 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if r == 0 {
		b = c
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if cb&2 == 0 {
		goto M
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bV = cc
N:
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	S = *(*int32)(unsafe.Add(a, uint32(bV)))
	dX = m.G0
	bW = dX - 16
	m.G0 = bW
	dY = *(*int32)(unsafe.Add(a, uint32(r)+112))
	if dY != 0 {
		goto O
	}
P:
	bY = 0
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if dZ != 0 {
		e = bY
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if d0 == 0 {
		e = bY
		goto e
	}
	e = -1
e:
	m.G0 = bW + 16
	if 4294967293 < uint32(e-1) {
		b = c
		goto a
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if d7&4 != 0 {
		b = c
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if b1 == 0 {
		b = c
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+dW<<2)))
	if b2 == 0 {
		b = c
		goto a
	}
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d8)
	return b2
b:
	return 0
a:
	return b
J:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	switch d9 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		b = c
		goto a
	}
M:
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	dV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bV = dU + dV<<4
	goto N
K:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if dD != 0 {
		b = c
		goto a
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	if dE != 1 {
		b = c
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = bG & 33554432
	if bH != 0 {
		goto S
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aE = bJ
	bK = dF + bJ<<4
T:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+8)))
	if dG != 6 {
		b = c
		goto a
	}
	if bG&1048576 != 0 {
		b = c
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aF == 0 {
		b = c
		goto a
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	if dH&2 != 0 {
		b = c
		goto a
	}
	bL = aF + 44
	if bH != 0 {
		goto U
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	bM = dI + aE<<4
V:
	k = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bN == 0 {
		goto W
	}
	aG = bN
X:
	aH = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aH+(dL|aG)<<2)))
	if bO == -1 {
		goto Y
	}
	aI = bO + aH
	bP = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if bP == k {
		aK = aI
		goto q
	}
	P = aI
	Q = bP
Z:
	dM = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if dM != aG {
		goto f
	}
	if Q == 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bQ != dN {
		goto f
	}
	dO = Fn27942(m, Q+16, k+16, bQ)
	a = m.M
	if dO == 0 {
		aK = P
		goto q
	}
f:
	bR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bR == -1 {
		goto aa
	}
	aJ = bR + aH
	bS = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if bS != k {
		P = aJ
		Q = bS
		goto Z
	}
	aK = aJ
q:
	R = aK
r:
	if R == 0 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(R)))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bT&4 != 0 {
		goto ab
	}
	if bT&32 != 0 {
		b = l
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+16)))
	if dS&32 != 0 {
		b = l
		goto a
	}
	dT = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(dT)
	return l
L:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	if c3 != 1 {
		b = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = H & 33554432
	if bo != 0 {
		goto ac
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bp = c5 + c6<<4
ad:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+8)))
	if c7 != 6 {
		b = c
		goto a
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	switch c8 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
		goto b
	}
H:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	if cC != 1 {
		b = c
		goto a
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if cD&2 == 0 {
		goto ag
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+8)))
	if cH != 6 {
		b = c
		goto a
	}
	ai = a8
ah:
	if l0 == 0 {
		goto s
	}
	a9 = l0 + 160
	h = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ba == 0 {
		goto ai
	}
	aj = ba
aj:
	ak = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ak+(cK|aj)<<2)))
	if bb == -1 {
		goto ak
	}
	al = bb + ak
	bc = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if bc == h {
		an = al
		goto t
	}
	C = al
	D = bc
al:
	cL = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if cL != aj {
		goto g
	}
	if D == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bd != cM {
		goto g
	}
	cN = Fn27942(m, D+16, h+16, bd)
	a = m.M
	if cN == 0 {
		an = C
		goto t
	}
g:
	be = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if be == -1 {
		goto am
	}
	am = be + ak
	bf = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bf != h {
		C = am
		D = bf
		goto al
	}
	an = am
t:
	E = an
u:
	if E == 0 {
		goto s
	}
	cO = *(*int32)(unsafe.Add(a, uint32(E)))
	return cO
I:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if cd&2 != 0 {
		goto an
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aR = cf + cg<<4
ao:
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	if l0 == 0 {
		goto v
	}
	aS = l0 + 160
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT == 0 {
		goto ap
	}
	Y = aT
aq:
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(Z+(cj|Y)<<2)))
	if aU == -1 {
		goto ar
	}
	aa = aU + Z
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if aV == d {
		ac = aa
		goto w
	}
	x = aa
	y = aV
as:
	ck = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ck != Y {
		goto h
	}
	if y == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aW != cl {
		goto h
	}
	cm = Fn27942(m, y+16, d+16, aW)
	a = m.M
	if cm == 0 {
		ac = x
		goto w
	}
h:
	aX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aX == -1 {
		goto at
	}
	ab = aX + Z
	aY = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if aY != d {
		x = ab
		y = aY
		goto as
	}
	ac = ab
w:
	z = ac
x:
	if z == 0 {
		goto v
	}
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	return cn
an:
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aR = ce
	goto ao
v:
	aZ = *(*int32)(unsafe.Add(a, _consts[51]))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a0 == 0 {
		goto au
	}
	ad = a0
av:
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(ae+(cq|ad)<<2)))
	if a1 == -1 {
		goto aw
	}
	af = a1 + ae
	a2 = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if a2 == d {
		ah = af
		goto y
	}
	A = af
	B = a2
ax:
	cr = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if cr != ad {
		goto i
	}
	if B == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a3 != cs {
		goto i
	}
	ct = Fn27942(m, B+16, d+16, a3)
	a = m.M
	if ct == 0 {
		ah = A
		goto y
	}
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if a4 == -1 {
		goto ay
	}
	ag = a4 + ae
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if a5 != d {
		A = ag
		B = a5
		goto ax
	}
	ah = ag
y:
	s = ah
z:
	if s == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(s)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch cu - 1 {
	case 0:
		b = n
		goto a
	case 1:
		goto az
	default:
		goto b
	}
ap:
	ch = Fn11765(m, d)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = ci
	goto aq
ar:
	z = 0
	goto x
at:
	z = 0
	goto x
au:
	co = Fn11765(m, d)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = cp
	goto av
aw:
	s = 0
	goto z
ay:
	s = 0
	goto z
az:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if cw&4 != 0 {
		goto aA
	}
aB:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+104))
	if a6 == 0 {
		goto b
	}
	if a6 == cv {
		b = n
		goto a
	}
	goto b
aA:
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if cx&16 != 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, _consts[53]))
	cz = *(*int32)(unsafe.Add(a, _consts[51]))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	cB = base.I32_div_s(s-cA, int32(24))
	if uint32(cB) < uint32(cy) {
		b = n
		goto a
	}
	goto aB
ag:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a7 = cE + cF<<4
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+8)))
	if cG == 6 {
		ai = a7
		goto ah
	}
	b = c
	goto a
s:
	bg = *(*int32)(unsafe.Add(a, _consts[51]))
	i = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bh == 0 {
		goto aC
	}
	ao = bh
aD:
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ap+(cR|ao)<<2)))
	if bi == -1 {
		goto aE
	}
	aq = bi + ap
	bj = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if bj == i {
		as = aq
		goto A
	}
	F = aq
	G = bj
aF:
	cS = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if cS != ao {
		goto j
	}
	if G == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bk != cT {
		goto j
	}
	cU = Fn27942(m, G+16, i+16, bk)
	a = m.M
	if cU == 0 {
		as = F
		goto A
	}
j:
	bl = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bl == -1 {
		goto aG
	}
	ar = bl + ap
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if bm != i {
		F = ar
		G = bm
		goto aF
	}
	as = ar
A:
	t = as
B:
	if t == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(t)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch cV - 1 {
	case 0:
		b = o
		goto a
	case 1:
		goto aH
	default:
		goto b
	}
ai:
	cI = Fn11765(m, h)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = cJ
	goto aj
ak:
	E = 0
	goto u
am:
	E = 0
	goto u
aC:
	cP = Fn11765(m, i)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = cQ
	goto aD
aE:
	t = 0
	goto B
aG:
	t = 0
	goto B
aH:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if cX&4 != 0 {
		goto aI
	}
aJ:
	bn = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if bn == 0 {
		goto b
	}
	if bn != cW {
		goto b
	}
	b = o
	goto a
aI:
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if cY&16 != 0 {
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[53]))
	c0 = *(*int32)(unsafe.Add(a, _consts[51]))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+16))
	c2 = base.I32_div_s(t-c1, int32(24))
	if uint32(c2) < uint32(cZ) {
		b = o
		goto a
	}
	goto aJ
ac:
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bp = c4
	goto ad
k:
	bx = ax + 44
	if ay&33554432 != 0 {
		goto aK
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	du = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	by = dt + du<<4
aL:
	j = *(*int32)(unsafe.Add(a, uint32(by)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bz == 0 {
		goto aM
	}
	az = bz
aN:
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aA+(dx|az)<<2)))
	if bA == -1 {
		goto aO
	}
	aB = bA + aA
	bB = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if bB == j {
		aD = aB
		goto C
	}
	K = aB
	L = bB
aP:
	dy = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if dy != az {
		goto l
	}
	if L == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bC != dz {
		goto l
	}
	dA = Fn27942(m, L+16, j+16, bC)
	a = m.M
	if dA == 0 {
		aD = K
		goto C
	}
l:
	bD = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bD == -1 {
		goto aQ
	}
	aC = bD + aA
	bE = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if bE != j {
		K = aC
		L = bE
		goto aP
	}
	aD = aC
C:
	N = aD
D:
	if N == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	bF = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bF&64 != 0 {
		goto b
	}
	if bF&1 != 0 {
		b = O
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dB != dC {
		goto b
	}
	b = O
	goto a
ae:
	if H&1048576 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if J == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if bw&2 != 0 {
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch dr&15 - 1 {
	case 0:
		ax = J
		ay = H
		goto k
	default:
		goto b
	case 2:
		goto aR
	}
af:
	if bo != 0 {
		goto aS
	}
	da = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	db = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	at = da + db<<4
aT:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if dc != 6 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if l0 == 0 {
		goto E
	}
	bq = Fn11323(m, l0+204, I)
	a = m.M
	if bq == 0 {
		goto E
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bq)))
	aw = dd
aU:
	if aw == 0 {
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = aw
	ay = dq
	goto k
aS:
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	at = c9
	goto aT
E:
	de = *(*int32)(unsafe.Add(a, _consts[54]))
	au = Fn11323(m, de, I)
	a = m.M
	if au == 0 {
		goto m
	}
	if l1 != 0 {
		goto aV
	}
	br = 0
aW:
	p = *(*int32)(unsafe.Add(a, uint32(au)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if dg&4 != 0 {
		goto aX
	}
aY:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if dm != 2 {
		f = p
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)+320))
	if bs == 0 {
		goto m
	}
	if bs == br {
		f = p
		goto c
	}
m:
	u = 0
	if l1 == u {
		f = u
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bt == 0 {
		f = u
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	av = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if dn != av {
		f = u
		goto c
	}
	bv = 16
	do = Fn11669(m, bu+bv, av, I+bv, av)
	a = m.M
	if do != 0 {
		f = u
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = dp
c:
	aw = f
	goto aU
aV:
	df = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	br = df
	goto aW
aX:
	dh = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if dh&16 != 0 {
		goto m
	}
	di = *(*int32)(unsafe.Add(a, _consts[55]))
	dj = *(*int32)(unsafe.Add(a, _consts[56]))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+16))
	dl = base.I32_div_s(au-dk, int32(24))
	if uint32(dl) < uint32(di) {
		f = p
		goto c
	}
	goto aY
aR:
	if bw&32 == 0 {
		goto b
	}
	ax = J
	ay = H
	goto k
aK:
	ds = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	by = ds
	goto aL
aM:
	dv = Fn11765(m, j)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = dw
	goto aN
aO:
	N = 0
	goto D
aQ:
	N = 0
	goto D
S:
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aE = bI
	bK = bI
	goto T
U:
	bM = aE
	goto V
W:
	dJ = Fn11765(m, k)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aG = dK
	goto X
Y:
	R = 0
	goto r
aa:
	R = 0
	goto r
ab:
	dP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dP == dQ {
		goto aZ
	}
	bU = 0
a0:
	return bU
aZ:
	bU = l
	goto a0
a1:
	v = *(*int32)(unsafe.Add(a, uint32(bX)))
	T = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if T&14 == 0 {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[57]))
	if bZ == 0 {
		goto a2
	}
	U = bZ
a3:
	d2 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if d2 == U {
		goto n
	}
	if T&8 != 0 {
		goto a4
	}
a5:
	if T&4 != 0 {
		goto a6
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+32))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+20))
	d6 = Fn11543(m, d5, U)
	a = m.M
	if d6 == 0 {
		goto F
	}
n:
	e = v
	goto e
O:
	bX = Fn11323(m, r+88, S)
	a = m.M
	if bX != 0 {
		goto a1
	}
	goto P
F:
	e = -1
	goto e
a2:
	d1 = Fn10026(m)
	a = m.M
	U = d1
	goto a3
a4:
	b0 = Fn11542(m, U, r, S)
	a = m.M
	if b0 != 0 {
		goto a7
	}
	if T&1 != 0 {
		goto n
	}
	goto a5
a7:
	e = b0
	goto e
a6:
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if d3 != r {
		e = 0
		goto e
	}
	goto F
o:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if eu != 2 {
		b = c
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(X)+188))
	b = ev
	goto a
Q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if W == 0 {
		b = c
		goto a
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if es&16 != 0 {
		b = c
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if b9&2 != 0 {
		b = c
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch et&15 - 1 {
	case 0:
		X = W
		goto o
	default:
		b = c
		goto a
	case 2:
		goto a8
	}
R:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if ea&2 != 0 {
		goto a9
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	ed = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aL = ec + ed<<4
ba:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if ee != 6 {
		b = c
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if l0 == 0 {
		goto G
	}
	b3 = Fn11323(m, l0+204, V)
	a = m.M
	if b3 == 0 {
		goto G
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b3)))
	aO = ef
bb:
	if aO != 0 {
		X = aO
		goto o
	}
	b = c
	goto a
a9:
	eb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aL = eb
	goto ba
G:
	eg = *(*int32)(unsafe.Add(a, _consts[54]))
	aM = Fn11323(m, eg, V)
	a = m.M
	if aM == 0 {
		goto p
	}
	if l1 != 0 {
		goto bc
	}
	b4 = 0
bd:
	q = *(*int32)(unsafe.Add(a, uint32(aM)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if ei&4 != 0 {
		goto be
	}
bf:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if eo != 2 {
		g = q
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+320))
	if b5 == 0 {
		goto p
	}
	if b5 == b4 {
		g = q
		goto d
	}
p:
	w = 0
	if l1 == w {
		g = w
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b6 == 0 {
		g = w
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if ep != aN {
		g = w
		goto d
	}
	b8 = 16
	eq = Fn11669(m, b7+b8, aN, V+b8, aN)
	a = m.M
	if eq != 0 {
		g = w
		goto d
	}
	er = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = er
d:
	aO = g
	goto bb
bc:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	b4 = eh
	goto bd
be:
	ej = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if ej&16 != 0 {
		goto p
	}
	ek = *(*int32)(unsafe.Add(a, _consts[55]))
	el = *(*int32)(unsafe.Add(a, _consts[56]))
	em = *(*int32)(unsafe.Add(a, uint32(el)+16))
	en = base.I32_div_s(aM-em, int32(24))
	if uint32(en) < uint32(ek) {
		g = q
		goto d
	}
	goto bf
a8:
	if b9&32 == 0 {
		b = c
		goto a
	}
	X = W
	goto o
}
func Fn10478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aQ, g, b, c, aR, x, aS, aT, H, y, aU, aV, z, aW, I, r int32
	var aX, J, aY, aZ, a0, a1, a2, a3, K, L, h, a4, s, t, l, a5 int32
	var a6, N, a7, a8, O, A, P, a9, Q, R, S, T, i, U, V, u int32
	var W, X, Y, Z, B, aa, ab, ac, ad, C, ae, af, ag, o, ah, ai int32
	var aj, ba, v, ak, al, D, E, am, an, ao, ap, aq, d, ar, f, as int32
	var at, F, bb, bc, au, av, bd, aw, be, bf, bg, ax, bh, ay, bi, bj int32
	var bk, az, bl, bm, aA, p, aB, bn, aC, bo, aD, bp, bq, aE, br, bs int32
	var bt, bu, j, bv, aF, bw, aG, bx, aH, by, aI, aJ, bz, k, n, bA int32
	var q, bB, aK, bC, bD, bE, bF, bG, e, aL, bH, aM, aN, bI, bJ, bK int32
	var aO, bL, bM, bN, bO, bP, G, bQ, aP, w int32
	var bR, bS, bT, bU int64
	_, _, _, _ = bj, bG, bI, bM
	aQ = m.G0
	g = aQ - 16
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aR
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&536872960 == 0 {
		goto h
	}
	if x&2048 != 0 {
		goto n
	}
	H = x
o:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if H&536870912 == 0 {
		z = y
		goto i
	}
	if y != 0 {
		z = y
		goto i
	}
	Fn10076(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	z = aV
i:
	if z == 0 {
		goto h
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if aW&64 == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = I - 48
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	J = aX - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	if J == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(I-44)))
	if aZ&-1008 != 0 {
		goto d
	}
	Fn11207(m, r)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
d:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a1&6 != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aA != 0 {
		goto t
	}
u:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if br&8 != 0 {
		goto v
	}
w:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bu == 0 {
		k = l0
		n = l1
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = bv - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF == 0 {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aG == 26 {
		goto y
	}
	aI = j
	aJ = aG
z:
	if aJ&-1008 != 0 {
		k = l0
		n = l1
		goto b
	}
	Fn11207(m, aI)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	k = l0
	n = l1
b:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if bA&32 == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = bB - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK == 0 {
		goto A
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bD&-1008 != 0 {
		goto e
	}
	Fn11207(m, q)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
e:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if bF&4 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = b
c:
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	if bP != 0 {
		goto C
	}
	w = n + 28
f:
	m.G0 = g + 16
	return w
h:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a3 == 2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	ax = *(*int32)(unsafe.Add(a, _consts[59]))
	if ax != 0 {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ay = bh
F:
	m.T0[ay].(func(*base.Module, int32, int32))(m, b, g)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 25491588
	bk = *(*int32)(unsafe.Add(a, _consts[60]))
	az = bk - 1
	*(*int32)(unsafe.Add(a, _consts[60])) = az
	if az == 0 {
		goto G
	}
H:
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if bl == 1 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, _consts[6])) = l0
	goto s
n:
	Fn10074(m, c)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
		H = aT
		goto o
	}
a:
	return 0
p:
	Fn11591(m, r)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto d
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a2)+8)) = 0
	goto r
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(a4) < uint32(h) {
		goto K
	}
	if L&256 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + h*28
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(v) <= uint32(h) {
		goto j
	}
	ak = b + h<<4 + 48
	al = v - h
	D = al & 7
	if D != 0 {
		goto L
	}
	ap = ak
	aq = al
M:
	if 4294967288 < uint32(h-v) {
		goto j
	}
	d = ap
	ar = aq
N:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d+120))) = f
	*(*int32)(unsafe.Add(a, uint32(d+104))) = f
	*(*int32)(unsafe.Add(a, uint32(d+88))) = f
	*(*int32)(unsafe.Add(a, uint32(d+72))) = f
	*(*int32)(unsafe.Add(a, uint32(d+56))) = f
	*(*int32)(unsafe.Add(a, uint32(d+40))) = f
	*(*int32)(unsafe.Add(a, uint32(d+24))) = f
	as = 8
	*(*int32)(unsafe.Add(a, uint32(d+as))) = f
	at = ar - as
	if at != 0 {
		d = d + 128
		ar = at
		goto N
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if F&1 != 0 {
		goto O
	}
	au = F
P:
	*(*int32)(unsafe.Add(a, _consts[6])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int32)(unsafe.Add(a, _consts[62]))
	if av == 7408 {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	be = *(*int32)(unsafe.Add(a, uint32(aw)))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bf | 131072
	m.T0[av].(func(*base.Module, int32))(m, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	k = aw
	n = be
	goto b
K:
	if L&262144 != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(t)+20))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if a5&1 == 0 {
		goto R
	}
S:
	N = s << 4
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+44))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+60))
	O = a7 + a8
	if l == O {
		goto T
	}
	R = b + N
	S = (O - l) << 4
	if l+1 == s {
		goto U
	}
	T = s - l
	i = R
	U = 0
	V = T & -2
V:
	u = i + S
	W = 40
	X = i + W
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(u+W))) = Y
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = Z
	B = 32
	bR = *(*int64)(unsafe.Add(a, uint32(i+B)))
	*(*int64)(unsafe.Add(a, uint32(u+B))) = bR
	aa = 24
	ab = i + aa
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(u+aa))) = ac
	ad = 16
	bS = *(*int64)(unsafe.Add(a, uint32(i+ad)))
	*(*int64)(unsafe.Add(a, uint32(u+ad))) = bS
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z
	C = ac | (U | Y)
	ae = i - B
	af = V - 2
	if af != 0 {
		i = ae
		U = C
		V = af
		goto V
	}
	if T&1 == 0 {
		aj = C
		goto W
	}
	ag = C
	o = ae + 32
X:
	ah = S + o
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ai
	bT = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = bT
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	aj = ag | ai
W:
	if aj&65280 == 0 {
		goto k
	}
Y:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ba | 524288
k:
	goto g
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + l*28
	goto S
T:
	A = b + N + 41
	P = l - s
Z:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a9 != 0 {
		goto Y
	}
	Q = P + 1
	if Q != 0 {
		A = A - 16
		P = Q
		goto Z
	}
	goto k
U:
	ag = 0
	o = R + 32
	goto X
L:
	E = ak
	am = D
aa:
	*(*int32)(unsafe.Add(a, uint32(E+8))) = 0
	an = E + 16
	ao = am - 1
	if ao != 0 {
		E = an
		am = ao
		goto aa
	}
	ap = an
	aq = v - h - D
	goto M
O:
	bb = *(*int32)(unsafe.Add(a, _consts[63]))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+F)))
	au = bc
	goto P
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	w = bd | 1
	goto f
E:
	ay = ax
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[60])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto H
I:
	Fn10106(m, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto J
t:
	p = b + 48
	aB = aA
ab:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(p+9))))
	if bn == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	bo = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bo - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11795(m, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
l:
	aE = aB - 1
	if aE != 0 {
		p = p + 16
		aB = aE
		goto ab
	}
	goto u
v:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10114(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto w
x:
	Fn11795(m, j)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	k = l0
	n = l1
	goto b
y:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if bx&2 == 0 {
		k = l0
		n = l1
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	by = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = aH
	aJ = by
	goto z
A:
	Fn11591(m, q)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto e
B:
	bG = 25636336
	e = *(*int32)(unsafe.Add(a, _consts[64]))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[64])) = aL
	bU = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, _consts[58])) = bU
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = bH - e
	if aM == 16384 {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, _consts[65]))
	if 31 < uint32(aO) {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, _consts[66]))
	if aM != bL {
		goto m
	}
	bM = 25637460
	bN = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bN
	*(*int32)(unsafe.Add(a, _consts[65])) = aO + 1
	*(*int32)(unsafe.Add(a, _consts[67])) = e
	goto c
ac:
	aN = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(aN) <= 31 {
		goto ad
	}
	Fn9438(m, e)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto c
ad:
	bI = 25637468
	bJ = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bJ
	*(*int32)(unsafe.Add(a, _consts[68])) = aN + 1
	*(*int32)(unsafe.Add(a, _consts[69])) = e
	goto c
m:
	Fn9438(m, e)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto c
C:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+24)))
	if bQ == 149 {
		w = G
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = G
	aP = 25636712
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	w = aP
	goto f
}
func Fn10647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a0, c, a1, b, C, ab, ac, ad, ae, h, p, af, a2, i, D, s int32
	var a3, E, F, q, ag, G, ah, H, ai, I, aj, ak, al, J, a4, am int32
	var K, an, ao, t, a5, j, a6, a7, a8, a9, ba, L, N, k, bb, bc int32
	var bd, u, be, ap, aq, bf, bg, l, bh, ar, as, at, bi, O, au, bj int32
	var v, bk, g, f, P, bl, Q, bm, av, bn, aw, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, ax, bz, bA, ay, bB, bC, bD, bE, bF, d int32
	var az, aA, aB, aC, aD, bG, bH, aE, bI, r, aF, bJ, bK, R, S, bL int32
	var aG, bM, bN, aH, bO, bP, bQ, e, aI, bR, bS, T, U, bT, aJ, V int32
	var aK, w, x, bU, aL, bV, bW, aM, W, aN, X, y, aO, z, bX, bY int32
	var bZ, aP, b0, aQ, b1, aR, aS, A, b2, b3, aT, Y, n, aU, aV, aW int32
	var b4, Z, aX, b5, B, b6 int32
	var b7, b8, b9 int64
	var o, aY, aa, aZ float64
	_ = bR
	a0 = m.G0
	c = a0 - 32
	m.G0 = c
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	b = l4 + a1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if C != 7 {
		goto s
	}
	ae = l0
t:
	h = *(*int32)(unsafe.Add(a, uint32(ae)))
	p = l1
u:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if af != 4 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a2
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bX&4 != 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+(b1|z)<<2)))
	if aR != -1 {
		goto x
	}
y:
	Y = 0
z:
	if Y != 0 {
		n = Y
		goto g
	}
h:
	n = 25636024
g:
	aU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aU&65280 == 0 {
		B = n
		goto k
	}
	if aU&255 == 10 {
		goto A
	}
	Z = n
B:
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = b5 + 1
	B = Z
k:
	b9 = *(*int64)(unsafe.Add(a, uint32(B)))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(b))) = b9
b:
	m.G0 = c + 32
	return
f:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aI == 0 {
		goto C
	}
	T = aI
D:
	U = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(U+(bT|T)<<2)))
	if aJ == -1 {
		goto E
	}
	V = aJ + U
	aK = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if aK == e {
		X = V
		goto l
	}
	w = V
	x = aK
F:
	bU = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bU != T {
		goto i
	}
	if x == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aL != bV {
		goto i
	}
	bW = Fn27942(m, x+16, e+16, aL)
	a = m.M
	if bW == 0 {
		X = w
		goto l
	}
i:
	aM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aM == -1 {
		goto G
	}
	W = aM + U
	aN = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aN != e {
		w = W
		x = aN
		goto F
	}
	X = W
l:
	y = X
m:
	if y != 0 {
		goto H
	}
	aO = 25636024
I:
	n = aO
	goto g
n:
	if N != 6 {
		goto J
	}
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	f = l1
K:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if P == 4 {
		goto L
	}
	switch P {
	case 0:
		goto M
	case 1, 2, 3, 5:
		ay = P
		goto o
	default:
	case 6:
		goto N
	case 10:
		goto O
	}
	Fn10092(m, f, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
s:
	if C != 10 {
		L = l0
		N = C
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = ab + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if ad != 7 {
		L = ac
		N = ad
		goto n
	}
	ae = ac
	goto t
P:
	a7 = Fn10089(m, h, p, c+16, l4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	switch a7 - 4 {
	case 0:
		goto Q
	default:
		goto h
	case 2:
		goto R
	}
S:
	goto P
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	p = a6 + 8
	goto u
U:
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	D = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < D {
		e = i
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if D <= 47 {
		goto V
	}
W:
	E = i + 16
	F = c + 28
	q = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	G = base.B2i32(ag == 45)
	ah = E + G
	H = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if base.B2i32(H == 48)&base.B2i32(2 <= uint32(s)) != 0 {
		j = q
		goto c
	}
	ai = s - G
	if 10 < ai {
		j = q
		goto c
	}
	if base.B2i32(ai == 10)&base.B2i32(51 <= H) != 0 {
		j = q
		goto c
	}
	I = H - 48
	*(*int32)(unsafe.Add(a, uint32(F))) = I
	if ag == 45 {
		goto X
	}
	aj = 1
Y:
	if s != aj {
		goto Z
	}
	t = I
aa:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a5 == 45 {
		goto ab
	}
	if t < 0 {
		j = q
		goto c
	}
ac:
	j = 1
c:
	if j != 0 {
		goto j
	}
	e = i
	goto f
v:
	switch af - 6 {
	case 0:
		goto U
	default:
		goto S
	case 4:
		goto T
	}
V:
	if D != 45 {
		e = i
		goto f
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((a3-58)&255) < 246 {
		e = i
		goto f
	}
	goto W
X:
	aj = 2
	goto Y
Z:
	ak = G ^ -1 + s
	al = I
	J = ah + 1
ad:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	am = (a4 - 48) & 255
	if 9 < uint32(am) {
		j = q
		goto c
	}
	K = al*10 + am
	*(*int32)(unsafe.Add(a, uint32(F))) = K
	an = 1
	ao = ak - an
	if ao != 0 {
		ak = ao
		al = K
		J = J + an
		goto ad
	}
	t = K
	goto aa
ab:
	if t-1 < 0 {
		j = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0 - t
	goto ac
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ba
	goto j
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = a9
	goto f
a:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
ae:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bP == 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
d:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	aH = bN - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto b
	}
	Fn11591(m, k)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto d
ai:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bI != 10 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if aF == 1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aF - 1
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if aG&65280 == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bM + 1
	goto d
J:
	if N != 8 {
		goto ae
	}
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bb + 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bc == 0 {
		goto ak
	}
	u = l1
al:
	if l2 == 1 {
		goto am
	}
	aq = u
an:
	bf = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	l = m.T0[bg].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, aq, 3, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if l == 0 {
		goto ah
	}
	if l == b {
		goto ai
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ar&65280 == 0 {
		v = l
		goto q
	}
	if ar&255 == 10 {
		goto ao
	}
	O = l
ap:
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	bj = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bj + 1
	v = O
q:
	b7 = *(*int64)(unsafe.Add(a, uint32(v)))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(b))) = b7
	goto d
ak:
	Fn10093(m, l4)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	u = 25636024
	goto al
am:
	be = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if be == 1 {
		goto aq
	}
	ap = 0
ar:
	aq = u + ap
	goto an
aq:
	ap = 16
	goto ar
ao:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	at = as + 8
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(as)+17)))
	if bi == 0 {
		v = at
		goto q
	}
	O = at
	goto ap
e:
	az = 1
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = 0
	if d < aB {
		goto as
	}
	aC = d + az
at:
	if uint32(aC) <= uint32(aA) {
		goto au
	}
	aE = az
av:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	goto b
L:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	d = bF
	goto e
aw:
	bD = Fn11633(m, f, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	d = bD
	goto e
O:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	f = bB + 8
	goto K
o:
	if ay&255 != 5 {
		goto aw
	}
	o = *(*float64)(unsafe.Add(a, uint32(f)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(o)<<1) {
		d = 0
		goto e
	}
	if base.F64_lt(o, float64(-2.147483648e+09))|base.F64_gt(o, float64(2.147483647e+09)) != 0 {
		goto ax
	}
	d = base.I32_trunc_sat_f64_s(o)
	goto e
M:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bu&64 == 0 {
		goto ay
	}
az:
	Fn10093(m, l4)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bx&64 != 0 {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = by - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto r
	}
	Fn9438(m, g)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
N:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(bl)
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(Q)+16)))
	if 57 < bm {
		goto p
	}
	av = 16
	bn = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aw = 0
	bo = Fn11629(m, Q+av, bn, c+av, aw, 1, aw, c+28)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 4 {
		goto p
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bq == 1 {
		goto aA
	}
aB:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = bt
	goto e
aA:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	Fn11863(m, 2, 9283110, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto aB
ay:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bv + 1
	goto az
r:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	ay = bA
	goto o
ax:
	aY = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), aY)), o)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto aC
	}
	aZ = aa
aD:
	d = base.I32_trunc_sat_f64_u(aZ)
	goto e
aC:
	aZ = base.F64_add(base.F64_ceil(aa), aY)
	goto aD
as:
	aC = aB - d
	goto at
au:
	if d < 0 {
		goto aE
	}
	aD = d
aF:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(g+aD+16))))
	bH = *(*int32)(unsafe.Add(a, uint32(bG<<2)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	aE = 6
	goto av
aE:
	aD = d + aA
	goto aF
aj:
	b8 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	Fn9481(m, r)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto d
af:
	Fn10093(m, l4)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ag
C:
	bR = Fn11765(m, e)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = bS
	goto D
E:
	y = 0
	goto m
G:
	y = 0
	goto m
H:
	aO = y
	goto I
w:
	bY = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(bY) <= uint32(z) {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aP = bZ + z<<4
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if b0 != 0 {
		n = aP
		goto g
	}
	goto h
x:
	aS = aR
aG:
	A = aS + aQ
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if b2 != z {
		goto aH
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if b3 == 0 {
		Y = A
		goto z
	}
aH:
	aT = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aT != -1 {
		aS = aT
		goto aG
	}
	goto y
A:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = aV + 8
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+17)))
	if b4 == 0 {
		B = aW
		goto k
	}
	Z = aW
	goto B
}
func Fn11727(m *base.Module, l0 int32) {
	a := m.M
	var aE, b, aF, W, aG, F, k, q, r, l, aH, X, aI, G, H, aJ int32
	var Y, aK, I, J, aL, Z, D, aa, n, ab, d, ac, ad, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, K, ae, af, aY, f, ag, L int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, o, a9, ba, ah, bb, bc int32
	var j, ai, bd, aj, be, s, bf, c, ak, g, t, al, am, N, bg, an int32
	var bh, ao, bi, bj, ap, bk, E, aq, bl, ar, bm, u, h, bn, bo, O int32
	var P, bp, as, bq, Q, R, br, at, v, bs, S, bt, bu, bv, e, bw int32
	var au, bx, by, bz, bA, bB, w, bC, bD, T, bE, av, bF, x, bG, bH int32
	var bI, U, bJ, bK, bL, aw, y, z, bM, ax, bN, i, bO, A, bP, bQ int32
	var ay, bR, az, bS, aA, bT, aB, V, bU, p, bV, bW, bX, aC, B, C int32
	var bY, aD, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7 int64
	_, _, _, _ = aT, a5, bK, bW
	aE = m.G0
	b = aE - 32
	m.G0 = b
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aF != 0 {
		goto d
	}
	W = l0 + 128
o:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if aG == 0 {
		goto p
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if be != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	ak = *(*int32)(unsafe.Add(a, _consts[42]))
	g = ak + s*12
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if c != t {
		goto q
	}
r:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = bs
s:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bt) <= uint32(S) {
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = bv + S*24
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bw == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if au != 0 {
		goto u
	}
v:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bA != 1 {
		goto j
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bB == 10 {
		goto j
	}
	w = Fn9460(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = 111669149697
	b7 = *(*int64)(unsafe.Add(a, uint32(e)))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bD
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = w
j:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bE
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = T
	if av&65280 != 0 {
		goto w
	}
x:
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if x != 0 {
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bI
b:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if b2 != 0 {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if b3 != 0 {
		goto d
	}
	Fn11730(m, l0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto o
d:
	m.G0 = b + 32
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if bV == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = p
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if b0&64 != 0 {
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 262
	goto b
k:
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bU + 1
	goto e
i:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if bJ == 0 {
		goto B
	}
	i = U
C:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	A = Fn9653(m, bO, F, i, 1, W)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == bQ {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ay&64 != 0 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	az = bR - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto f
	}
	if ay&128 != 0 {
		goto D
	}
	Fn9438(m, i)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
f:
	if A == 25636024 {
		goto b
	}
	if A == W {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	bT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aA
	if aB&65280 == 0 {
		goto e
	}
	V = aA
	goto k
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(k)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k+32)))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = aH & 4
	if X != 0 {
		goto E
	}
	if uint32(r) <= uint32(l) {
		n = q
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	I = l
	J = aK + l*24 + 8
F:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aL != 0 {
		D = I
		goto l
	}
	Z = I + 1
	if r != Z {
		I = Z
		J = J + 24
		goto F
	}
	n = q
c:
	ab = n
G:
	d = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ac != 0 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	K = F + aX
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if ae == 12 {
		goto I
	}
	f = K
	ag = ae
J:
	L = ag & 255
	if L == 0 {
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aZ == 0 {
		goto K
	}
	if L == 10 {
		j = f
		goto g
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a1&128 != 0 {
		goto L
	}
	o = Fn9460(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 111669149697
	b5 = *(*int64)(unsafe.Add(a, uint32(f)))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ba
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	bb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bb&33554431 == ah {
		j = f
		goto g
	}
	Fn10103(m, o+24, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	j = f
g:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ai
	if aj&65280 == 0 {
		goto e
	}
	V = ai
	goto k
l:
	if uint32(r) <= uint32(D) {
		n = q
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if X != 0 {
		goto M
	}
	n = aa + D*24
	goto c
E:
	if uint32(r) <= uint32(l) {
		n = q
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	G = l
	H = aI + l<<4 + 8
N:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aJ != 0 {
		D = G
		goto l
	}
	Y = G + 1
	if r != Y {
		G = Y
		H = H + 16
		goto N
	}
	n = q
	goto c
M:
	ab = aa + D<<4
	goto G
H:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		goto O
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aO != 1 {
		goto i
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+5)))
	if aP&16 != 0 {
		goto i
	}
P:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aT = Fn9852(m, aS, b+28, b+24, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	Fn11869(m, 0, 8563014, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
O:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aM&2 != 0 {
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aN != 0 {
		goto P
	}
	goto i
a:
	return
I:
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	f = af
	ag = aY
	goto J
K:
	if L != 10 {
		j = f
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	j = a0 + 8
	goto g
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = Fn9852(m, a4, b+28, b+24, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	Fn11869(m, 0, 8562902, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
q:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if s != al {
		goto Q
	}
	E = t
R:
	if 4294967293 < uint32(E-1) {
		goto m
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E)+10)))
	if aq == 255 {
		goto m
	}
	bl = aq - 1
	*(*uint8)(unsafe.Add(a, uint32(E)+10)) = uint8(bl)
m:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ar != 255 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bn&4 != 0 {
		goto U
	}
	if uint32(u) <= uint32(h) {
		v = h
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = h
	R = bq + h*24 + 8
V:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if br != 0 {
		v = Q
		goto h
	}
	at = Q + 1
	if u != at {
		Q = at
		R = R + 24
		goto V
	}
W:
	v = u
h:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	goto r
Q:
	am = al
X:
	N = ak + am*12
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	if c == bg {
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if ap != s {
		am = ap
		goto X
	}
	Fn11276(m, s)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	E = bk
	goto R
Y:
	if 4294967293 < uint32(t-1) {
		goto n
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t)+10)))
	if an == 255 {
		goto n
	}
	bh = an - 1
	*(*uint8)(unsafe.Add(a, uint32(t)+10)) = uint8(bh)
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ao != 255 {
		goto Z
	}
aa:
	b6 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(g))) = b6
	Fn11276(m, s)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = bj
	goto s
Z:
	bi = ao + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(bi)
	goto aa
S:
	bm = ar + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(bm)
	goto T
U:
	if uint32(u) <= uint32(h) {
		v = h
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = h
	P = bo + h<<4 + 8
ab:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bp != 0 {
		v = O
		goto h
	}
	as = O + 1
	if u != as {
		O = as
		P = P + 16
		goto ab
	}
	goto W
t:
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+96)) = uint8(bu)
	goto b
u:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	by = Fn11545(m, bx, au, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto b
	}
	goto v
w:
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bF + 1
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = x
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if bG&64 == 0 {
		bH = *(*int32)(unsafe.Add(a, uint32(x)))
		*(*int32)(unsafe.Add(a, uint32(x))) = bH + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 6
	goto b
B:
	bK = Fn9852(m, U, b+28, b+24, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = Fn27955(m, aw)
	a = m.M
	z = Fn9485(m, y&-8+24)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	ax = z + 16
	if y != 0 {
		goto ac
	}
ad:
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(y+ax))) = uint8(bN)
	i = z
	goto C
ac:
	base.MemoryCopy(m, ax, aw, y)
	goto ad
D:
	Fn27978(m, i)
	a = m.M
	goto f
z:
	bW = Fn9852(m, p, b+28, b+24, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = Fn27955(m, aC)
	a = m.M
	C = Fn9485(m, B&-8+24)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	aD = C + 16
	if B != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = C
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(B+aD))) = uint8(bZ)
	goto b
ae:
	base.MemoryCopy(m, aD, aC, B)
	goto af
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 6
	goto b
}
func Fn12726(m *base.Module, l0 int32) {
	a := m.M
	var ae, af, x, B, ag, ah, ai, aj, ak, r, C, al, am, an, bc, g int32
	var ao, bd, d, ap, aq, ar, as, at, au, be, D, k, E, av, aw, ax int32
	var ay, bf, F, b, az, aA, bg, bh, bi, bj, c, bk, aB, bl, i, aC int32
	var s, bm, aD, G, bn, bo, H, bp, bq, br, I, J, aE, aF, aG, bs int32
	var bt, bu, K, aH, aI, aJ, j, aK, t, bv, aL, L, bw, bx, N, by int32
	var bz, O, aM, P, Q, R, u, aN, S, aO, aP, bA, v, h, aQ, bB int32
	var e, aR, aS, aT, aU, aV, bC, T, l, U, aW, aX, aY, aZ, bD, V int32
	var f, a0, a1, bE, bF, bG, bH, a2, o, bI, bJ, bK, bL, bM, a3, bN int32
	var bO, W, bP, y, z, bQ, X, Y, Z, a4, bR, a5, w, bS, a6, bT int32
	var a7, bU, bV, bW, bX, aa, bY, a8, ab, A, bZ, b0, b1, n, b2, b3 int32
	var b4, b5, a9, b6, ba, b7, b8, b9, ca, cb, cc, ac, ad, bb, cd, ce int32
	var cf, cg, p, q, ch, ci, cj, ck, cl, cm, cn, co int32
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = af
	B = af
u:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ah = ag - 9
	if int32(1)<<(uint(ah)%32)&8388627 != 0 {
		goto v
	}
	ai = 0
w:
	if ai != 0 {
		goto x
	}
	r = x + 1
	C = B
	al = ag
y:
	am = al&255 - 9
	if 23 < uint32(am) {
		goto j
	}
	if int32(1)<<(uint(am)%32)&8388627 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	an = 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	r = r + an
	C = C + an
	al = bc
	goto y
b:
	return
e:
	if p == 0 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if ci != 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[cj].(func(*base.Module, int32))(m, p)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
k:
	if q == 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if cm != 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[cn].(func(*base.Module, int32))(m, q)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if ce != 0 {
		p = ac
		q = ad
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[cf].(func(*base.Module, int32))(m, c)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	p = ac
	q = ad
	goto e
m:
	u = b + 2
	aN = aI
	S = aH
z:
	aO = aN&255 - 9
	if 23 < uint32(aO) {
		goto n
	}
	if int32(1)<<(uint(aO)%32)&8388627 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	aP = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	u = u + aP
	aN = bA
	S = S + aP
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	return
v:
	ai = base.B2i32(uint32(ah) <= 23)
	goto w
x:
	aj = 1
	ak = x + aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	x = ak
	B = B + aj
	goto u
o:
	goto A
B:
	g = r - 1
	ao = 50000
	bd = m.G0
	d = bd - 16
	m.G0 = d
	ap = 58
	aq = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if aq < 0 {
		goto C
	}
	as = aq & 255
	if ap == as {
		b = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	at = as
D:
	au = 0
	be = Fn12259(m, at, au)
	a = m.M
	if be == 0 {
		b = g
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(ao) < uint32(D) {
		goto p
	}
	k = g + D
	E = ao - D
E:
	av = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4
	ax = Fn12639(m, k, d+12)
	a = m.M
	if ax < 0 {
		b = k
		goto c
	}
	ay = ax
G:
	bf = Fn12258(m, ay, au)
	a = m.M
	if bf == 0 {
		b = k
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(E) < uint32(F) {
		goto p
	}
	k = k + F
	E = E - F
	goto E
j:
	goto B
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bt < 0 {
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bu == 58 {
		goto I
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	t = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aK < t {
		goto J
	}
	if t <= 0 {
		goto K
	}
	if 178956970 < uint32(t) {
		goto L
	}
	aL = 1
	L = int32(uint32(t+aL)>>(uint(aL)%32)) + t
M:
	bw = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bx = *(*int32)(unsafe.Add(a, _consts[72]))
	N = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, bw, L*12)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if N == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = N
	bz = *(*int32)(unsafe.Add(a, uint32(j)+20))
	O = bz
	aM = N
O:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = O + 1
	P = aM + O*12
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(P))) = 4
	return
q:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bk < 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bl == 42 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	return
Q:
	if b == 0 {
		goto q
	}
	if b == g {
		goto q
	}
	az = b - C
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aA != 0 {
		goto R
	}
	bi = Fn12621(m, g, az)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = bi
S:
	if c != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	return
c:
	m.G0 = d + 16
	goto Q
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4
	ar = Fn12639(m, g, d+12)
	a = m.M
	if 0 <= ar {
		at = ar
		goto D
	}
	b = g
	goto c
p:
	b = 0
	goto c
F:
	aw = av & 255
	if ap == aw {
		b = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	ay = aw
	goto G
R:
	bg = Fn12158(m, aA, g, az)
	a = m.M
	bh = m.ExcPending
	if bh == 0 {
		c = bg
		goto S
	}
a:
	return
P:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	s = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aC < s {
		goto T
	}
	if s <= 0 {
		goto U
	}
	if 178956970 < uint32(s) {
		goto o
	}
	aD = 1
	G = int32(uint32(s+aD)>>(uint(aD)%32)) + s
V:
	bn = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bo = *(*int32)(unsafe.Add(a, _consts[72]))
	H = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, bn, G*12)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if H == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = H
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(i)+20))
	I = bq
	J = br
	aE = H
W:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = J + 1
	aF = aE + J*12
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(aF))) = 4
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bs == aG {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = I + 1
	return
T:
	bm = *(*int32)(unsafe.Add(a, uint32(i)+28))
	I = aB
	J = aC
	aE = bm
	goto W
U:
	G = 10
	goto V
h:
	ac = 0
	ad = Q
	bb = R
	goto l
X:
	if int32(base.Ui32(int32(8388627))>>(uint(aJ)%32))&1 == 0 {
		goto m
	}
	Q = 0
	R = K
	goto h
I:
	K = 1
	aH = b + K
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aJ = (aI - 9) & 255
	if uint32(aJ) < 24 {
		goto X
	}
	goto m
J:
	bv = *(*int32)(unsafe.Add(a, uint32(j)+28))
	O = aK
	aM = bv
	goto O
K:
	L = 10
	goto M
L:
	Q = ae
	R = -1
	goto h
N:
	Q = ae
	R = -1
	goto h
Y:
	v = 0
	h = u - 1
	aQ = 50000
	bB = m.G0
	e = bB - 16
	m.G0 = e
	aR = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if aR < v {
		goto Z
	}
	aT = aR & 255
	if v == aT {
		f = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	aU = aT
aa:
	aV = 0
	bC = Fn12259(m, aU, aV)
	a = m.M
	if bC == 0 {
		f = h
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(aQ) < uint32(T) {
		goto r
	}
	l = h + T
	U = aQ - T
ab:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 0 <= aW {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	aY = Fn12639(m, l, e+12)
	a = m.M
	if aY < 0 {
		f = l
		goto d
	}
	aZ = aY
ad:
	bD = Fn12258(m, aZ, aV)
	a = m.M
	if bD == 0 {
		f = l
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(U) < uint32(V) {
		goto r
	}
	l = l + V
	U = U - V
	goto ab
n:
	goto Y
i:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bI != 120 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bJ != 109 {
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bK != 108 {
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bL != 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if a3 == 0 {
		goto ae
	}
	bN = Fn12158(m, a3, 8873668, -1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	n = bN
s:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if b3 == 0 {
		goto af
	}
ag:
	if o == 0 {
		goto ah
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cb = Fn12725(m, l0, ca, 4, o, n)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		p = n
		q = o
		goto e
	}
	goto b
ai:
	if f == 0 {
		o = v
		goto i
	}
	if f == h {
		o = v
		goto i
	}
	a0 = f - S
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a1 != 0 {
		goto aj
	}
	bG = Fn12621(m, h, a0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	a2 = bG
ak:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	o = a2
	goto i
d:
	m.G0 = e + 16
	goto ai
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	aS = Fn12639(m, h, e+12)
	a = m.M
	if 0 <= aS {
		aU = aS
		goto aa
	}
	f = h
	goto d
r:
	f = 0
	goto d
ac:
	aX = aW & 255
	if v == aX {
		f = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	aZ = aX
	goto ad
aj:
	bE = Fn12158(m, a1, h, a0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	a2 = bE
	goto ak
ae:
	b0 = Fn12622(m, 8873668)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	n = b0
	goto s
f:
	W = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W < bP {
		goto al
	}
	a8 = W
am:
	ab = a8
	A = 0
t:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ab < bZ {
		n = A
		goto s
	}
	ac = A
	ad = o
	bb = K
	goto l
al:
	y = 0
	z = W
an:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = *(*int32)(unsafe.Add(a, uint32(bQ+y+4)))
	if X == c {
		goto ao
	}
	if X == 0 {
		goto ap
	}
	if c == 0 {
		goto aq
	}
	Y = X
	Z = c
ar:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if a4 != bR {
		goto as
	}
	a5 = 1
	if a4 != 0 {
		Y = Y + a5
		Z = Z + a5
		goto ar
	}
	w = 1
g:
	if w != 0 {
		goto at
	}
	aa = z + 1
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa < bY {
		y = y + 8
		z = aa
		goto an
	}
	a8 = aa
	goto am
ao:
	w = 1
	goto g
ap:
	w = 0
	goto g
aq:
	w = 0
	goto g
as:
	w = 0
	goto g
at:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(bS+y)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if a7 != 0 {
		goto au
	}
	bW = Fn12622(m, a6)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ab = z
	A = bW
	goto t
au:
	bU = Fn12158(m, a7, a6, -1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ab = z
	A = bU
	goto t
af:
	b4 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[b4].(func(*base.Module, int32))(m, c)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto ag
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if b6 != 42 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
		p = n
		q = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a9 + 1
	ba = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b8 = Fn12725(m, l0, b7, 4, ba, n)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		p = n
		q = ba
		goto e
	}
	goto b
	goto b
}
func Fn12849(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, a3, a4, a5, W, X, Y, Z, aa, ab, ac, a6, d, a7, ad, j int32
	var n, ae, x, a8, y, a9, ba, bb, bc, bd, be, bf, bg, af, ag, ah int32
	var e, ai, bh, b, bi, bj, bk, aj, z, A, c, B, ak, al, C, q int32
	var bl, D, am, an, f, E, o, F, bm, ao, G, bn, bo, bp, H, ap int32
	var aq, ar, as, bq, at, br, au, av, aw, I, bs, r, bt, J, ax, ay int32
	var g, K, p, L, bu, az, N, bv, bw, bx, O, aA, aB, aC, aD, by int32
	var aE, bz, aF, aG, aH, aI, P, Q, aJ, k, s, R, bA, bB, bC, bD int32
	var aK, l, t, bE, bF, bG, aL, aM, bH, bI, bJ, aN, bK, bL, aO, bM int32
	var bN, bO, aP, bP, bQ, bR, bS, bT, S, bU, bV, aQ, aR, h, aS, aT int32
	var u, aU, bW, bX, T, v, bY, aV, aW, aX, bZ, aY, b0, b1, b2, U int32
	var w, aZ, V, a0, b3, b4, b5, a1, b6, b7, a2, b8, b9, ca int32
	i = 0
	a3 = m.G0
	m.G0 = a3 - 32
	a4 = m.G0
	if a4 < i {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if a5 != 0 {
		goto d
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if X != 0 {
		goto p
	}
	ac = W
q:
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	d = m.T0[a6].(func(*base.Module, int32) int32)(m, ac)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if d == 0 {
		aV = i
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ad == 0 {
		goto r
	}
	j = ad
	n = d
	ae = i
	x = i
s:
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	y = m.T0[a8].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	if y == 0 {
		T = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	bb = Fn12860(m, l1, j, 2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = bb
	be = Fn12860(m, l1, j, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = be
	af = x + 1
	ag = ae + base.B2i32(ba == 3)
	ah = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ah != 0 {
		j = ah
		n = n + 4
		ae = ag
		x = af
		goto s
	}
	e = af
	ai = base.B2i32(ag == 0)
t:
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	b = m.T0[bh].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if b == 0 {
		T = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	bj = Fn12218(m, e)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	if e == 0 {
		goto u
	}
	aj = 1
	z = i
v:
	A = *(*int32)(unsafe.Add(a, uint32(d+z<<2)))
	c = z + 1
	if uint32(c) < uint32(e) {
		goto w
	}
x:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if Q == P {
		u = P
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aJ == 0 {
		u = P
		goto h
	}
	k = aj
	s = aJ
	R = Q
y:
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	switch bA - 3 {
	case 0:
		goto z
	case 1:
		goto A
	default:
		h = -1
	}
e:
	aS = R + 4
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT != 0 {
		k = h
		s = aT
		R = aS
		goto y
	}
	u = h
h:
	if e != c {
		aj = u
		z = c
		goto v
	}
	aU = u
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if ai == 0 {
		goto C
	}
D:
	switch aU - 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
d:
	ca = m.G0
	m.G0 = ca + 32
	return
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Y = W
	Z = X
G:
	aa = Y + 4
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if ab != 0 {
		Y = aa
		Z = ab
		goto G
	}
	ac = aa
	goto q
i:
	if U != 0 {
		goto H
	}
I:
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[b8].(func(*base.Module, int32))(m, d)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto d
f:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aX == aW {
		goto J
	}
	aY = aW
K:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = b0 + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn12202(m, aX, aY, b1, 18, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	U = aV
	goto i
a:
	return
g:
	if l1 != 0 {
		aV = T
		goto f
	}
	v = 0
	Fn12202(m, v, v, v, 18, v)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	U = T
	goto i
r:
	e = i
	ai = 1
	goto t
u:
	aU = 1
	goto B
w:
	B = c
L:
	ak = d + B<<2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if C == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if q == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if bl == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if D == 0 {
		goto c
	}
	am = q + 4
	if D != 0 {
		goto M
	}
	an = 0
N:
	f = C
	E = D
	o = am
	F = an
j:
	if F == 0 {
		goto O
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = Fn12861(m, bn, E)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto P
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = o + 4
	if H == 0 {
		au = f
		av = H
		aw = ap
		goto k
	}
	aq = f
	ar = H
	as = ap
Q:
	f = aq
	E = ar
	o = as
	F = 1
	goto j
b:
	aI = B + 1
	if aI != e {
		B = aI
		goto L
	}
	goto x
c:
	I = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if I == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	r = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if r == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if bt == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if J == 0 {
		goto b
	}
	ax = r + 4
	if J != 0 {
		goto R
	}
	ay = 0
S:
	g = I
	K = J
	p = ax
	L = ay
l:
	if L == 0 {
		goto T
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	bw = Fn12861(m, bv, K)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto U
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	aA = p + 4
	if O == 0 {
		aF = g
		aG = O
		aH = aA
		goto m
	}
	aB = g
	aC = O
	aD = aA
V:
	g = aB
	K = aC
	p = aD
	L = 1
	goto l
M:
	an = 1
	goto N
k:
	f = au
	E = av
	o = aw
	F = 0
	goto j
P:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = 0
	Fn12845(m, l1, bq, 1021, 9318294, at, at)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto c
O:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bm == 0 {
		goto c
	}
	ao = f + 4
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == 0 {
		au = ao
		av = G
		aw = o
		goto k
	}
	aq = ao
	ar = G
	as = am
	goto Q
R:
	ay = 1
	goto S
m:
	g = aF
	K = aG
	p = aH
	L = 0
	goto l
U:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = 0
	Fn12845(m, l1, by, 1001, 9318335, aE, aE)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
T:
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bu == 0 {
		goto b
	}
	az = g + 4
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if N == 0 {
		aF = az
		aG = N
		aH = p
		goto m
	}
	aB = az
	aC = N
	aD = ax
	goto V
A:
	l = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t != 0 {
		goto W
	}
	if l == 0 {
		goto X
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bP == 0 {
		goto Y
	}
	bS = Fn12228(m, aP, 8400844, l, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	S = bS
n:
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+40))
	if bV != 0 {
		goto Z
	}
	aQ = k
aa:
	if S != 0 {
		goto ab
	}
	aR = aQ
ac:
	h = aR
	goto e
z:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bC = Fn12228(m, bB, 8435960, 0, c)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		goto ad
	}
	aK = k
ae:
	h = aK
	goto e
ad:
	aK = -1
	goto ae
W:
	if l == 0 {
		goto af
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bH == 0 {
		goto ag
	}
	bK = Fn12228(m, aM, t, l, c)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		goto ah
	}
	aO = k
ai:
	h = aO
	goto e
af:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = Fn12228(m, bE, t, 0, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto aj
	}
	aL = k
ak:
	h = aL
	goto e
aj:
	aL = -1
	goto ak
ag:
	bI = Fn12228(m, aM, t, 0, c)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto al
	}
	aN = k
am:
	h = aN
	goto e
al:
	aN = -1
	goto am
ah:
	aO = -1
	goto ai
X:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = Fn12228(m, bM, 8400844, 0, c)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	S = bN
	goto n
Y:
	bQ = Fn12228(m, aP, 8400844, 0, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	S = bQ
	goto n
Z:
	aQ = 2
	goto aa
ab:
	aR = -1
	goto ac
C:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	bX = bW | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(bX)
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto d
J:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = bZ
	goto K
H:
	w = d
	aZ = U
an:
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if V != 0 {
		goto ao
	}
ap:
	a2 = aZ - 1
	if a2 != 0 {
		w = w + 4
		aZ = a2
		goto an
	}
	goto I
ao:
	a0 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if a0 != 0 {
		goto aq
	}
	a1 = V
ar:
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[b6].(func(*base.Module, int32))(m, a1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto ap
aq:
	b3 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[b3].(func(*base.Module, int32))(m, a0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(w)))
	a1 = b5
	goto ar
}
func Fn13463(m *base.Module, l0 int32) {
	a := m.M
	var n, o, x, y, z, A, B, C, p, D, E, F, G, H, I, J int32
	var e, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, f, aM, aN, g, aO, aP, h, i, aQ, aR int32
	var q, j, k, aS, aT, r, aU, d, s, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, t, a4, a5, a6, a7, u, b, v, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, w, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, l, bQ, bR, bS, bT, bU int32
	var c int64
	if l0 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = n - o
	if o < n {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	Fn16941(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	Fn15841(m, z, 8987124, 151)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	Fn15841(m, B, 8987124, 154)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+588)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = p
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if D != 0 {
		goto h
	}
i:
	Fn15812(m, 1, l0, l0+152)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15734(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn16858(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if e != 0 {
		goto j
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn16448(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn16448(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn16448(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	Fn13400(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	Fn16460(m, Y, 9020)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	Fn16460(m, aa, 9020)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	Fn16528(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	Fn16448(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if l0 != 0 {
		goto l
	}
m:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	Fn15841(m, aA, 8987124, 4613)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	Fn15841(m, aC, 8987124, 4614)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	Fn15841(m, aE, 8987124, 4615)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	Fn15841(m, aG, 8987124, 4616)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	Fn15841(m, aI, 8987124, 4617)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	Fn15848(m, aK, 64, 8987124, 4618)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if f == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aM == 0 {
		goto c
	}
	Fn15012(m, f)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if g == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if aO == 0 {
		goto d
	}
	Fn15012(m, g)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
d:
	h = 736
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	if i == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if aQ == 0 {
		goto e
	}
	Fn15057(m, i)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
e:
	q = h + 4
	if q != 840 {
		h = q
		goto n
	}
	j = 840
o:
	k = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	if k == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if aS == 0 {
		goto f
	}
	Fn15012(m, k)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
f:
	r = j + 4
	if r != 900 {
		j = r
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+980))
	if aU != 0 {
		goto p
	}
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+976))
	Fn15841(m, a5, 8987124, 4632)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	if a7 != 0 {
		goto r
	}
s:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	Fn15841(m, bA, 8987124, 4644)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	Fn15841(m, bC, 8987124, 4645)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+968))
	Fn15841(m, bE, 8987124, 4647)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	Fn15841(m, bG, 8987124, 4648)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+1016))
	Fn15841(m, bI, 8987124, 4650)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+1024))
	Fn15841(m, bK, 8987124, 4651)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	Fn16043(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	Fn15841(m, bO, 8987124, 4659)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	l = l0 + 484
	if l != 0 {
		goto t
	}
g:
	Fn15841(m, l0, 8987124, 4672)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
b:
	return
a:
	return
h:
	Fn13607(m, l0, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn15841(m, K, 8983120, 134)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn16460(m, N, 9596)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15841(m, e, 8983120, 136)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto k
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	Fn15841(m, ag, 8978638, 37)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+568))
	Fn15841(m, ai, 8978638, 38)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	Fn14339(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	Fn14339(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	Fn14339(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	Fn14339(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+552))
	Fn14339(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	Fn14339(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	Fn14339(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	Fn14339(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+572)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+564)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+556)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+548)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+540)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+532)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+524)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+516)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+572)) = 1024
	goto m
p:
	d = 8
	s = 0
u:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+976))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+d-8)))
	Fn15841(m, aW, 8987124, 4628)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+976))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+d-4)))
	Fn15841(m, aZ, 8987124, 4629)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+976))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+d)))
	Fn15841(m, a2, 8987124, 4630)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	t = s + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+980))
	if uint32(t) < uint32(a4) {
		d = d + 40
		s = t
		goto u
	}
	goto q
r:
	u = 0
	b = u
	v = u
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+b)))
	Fn15841(m, a9, 8987124, 4634)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+b+8)))
	Fn15841(m, bc, 8987124, 4635)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	bf = *(*int32)(unsafe.Add(a, uint32(be+b+12)))
	Fn15841(m, bf, 8987124, 4636)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+b+16)))
	Fn15841(m, bi, 8987124, 4637)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+b+20)))
	Fn15841(m, bl, 8987124, 4638)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+b+24)))
	Fn15841(m, bo, 8987124, 4639)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	br = *(*int32)(unsafe.Add(a, uint32(bq+b+28)))
	Fn15841(m, br, 8987124, 4640)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+b+32)))
	Fn15841(m, bu, 8987124, 4641)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+b+36)))
	Fn15841(m, bx, 8987124, 4642)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	w = v + 1
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	if uint32(w) < uint32(bz) {
		b = b + 60
		v = w
		goto v
	}
	goto s
t:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn13450(m, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn15841(m, bS, 8981437, 162)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn13844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, an, b, z, ao, ap, A, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, k, aA, aB, aC, aD, B, aE, C, D, E, aF, aG, l, aH, aI int32
	var aJ, aK, n, aL, F, G, H, d, aM, aN, aO, I, aP, aQ, J, aR int32
	var aS, K, aT, L, aU, aV, aW, N, aX, i, aY, O, aZ, a0, a1, a2 int32
	var P, a3, a4, a5, a6, a7, Q, a8, a9, ba, bb, R, bc, S, bd, be int32
	var T, bf, bg, U, bh, V, bi, o, bj, f, bk, W, X, bl, bm, bn int32
	var p, bo, Y, Z, bp, bq, q, br, aa, r, s, ab, ac, e, t, bs int32
	var ad, h, j, ae, af, bt, ag, bu, ah, bv, bw, u, v, w, ai, bx int32
	var by, aj, ak, al, bz, bA, x, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var y, bK, bL, bM, am, bN, c int32
	g = 0
	an = m.G0
	b = an - 816
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = g
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if ao == g {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	if ap != 0 {
		goto e
	}
	A = 2
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+2232))
	if aq != 1 {
		c = A
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+2236))
	if ar != 1 {
		c = A
		goto b
	}
	as = Fn15882(m, l1, 42, 2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto f
	}
	au = Fn15871(m, l1, 2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto f
	}
	aw = Fn15872(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		c = 1
		goto b
	}
f:
	Fn14959(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1014, 8995053)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = 0
	Fn13931(m, l0, 80, 786691, k, k)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = k
b:
	m.G0 = b + 816
	return c
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if aB == 1 {
		goto n
	}
	D = g
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+1984))
	if E == 0 {
		goto g
	}
	aF = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, z, D, b+540, b+536, b+532)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+532))
	if aF != 0 {
		goto p
	}
q:
	Fn13588(m, l)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1031, 8995053)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	n = 0
	Fn13931(m, l0, 80, 219, n, n)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		c = n
		goto b
	}
a:
	return 0
n:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = Fn13382(m, l0)
	a = m.M
	B = aD & 255
	if uint32(B) <= 14 {
		goto r
	}
	C = 0
s:
	D = C
	goto o
r:
	aE = *(*int32)(unsafe.Add(a, uint32(aC+B<<2)+840))
	C = aE
	goto s
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	Fn13588(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+532))
	*(*int32)(unsafe.Add(a, uint32(l0)+1900)) = Q
	if Q != 0 {
		goto t
	}
u:
	U = 2
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if bh != U {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bi = *(*int32)(unsafe.Add(a, uint32(V)+756))
	if bi != 0 {
		f = V
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+532))
	if o == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)+756))
	if bj != 0 {
		f = o
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = 0
	c = U
	goto b
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+1972))
	if F == 0 {
		goto c
	}
	G = b + 544
	H = 0
	base.MemoryFill(m, G, H, int32(257))
	d = m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, z, H, G, 256, b+16, 512)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if 513 <= uint32(d) {
		goto v
	}
	if d == 0 {
		goto c
	}
	aQ = 275
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aQ)
	J = Fn27955(m, b+544)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = J
	if 257 <= uint32(J) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = b + 544
	L = Fn13441(m, l0, b+14)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if L == 0 {
		goto x
	}
	i = Fn13587(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = i
	if i == 0 {
		goto j
	}
	if uint32(d) <= 512 {
		goto y
	}
	O = 0
z:
	if O == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+532))
	*(*int32)(unsafe.Add(a, uint32(aZ)+716)) = L
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+532))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 772
	Fn15844(m, b+16, d)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto c
p:
	if l == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if aH == 772 {
		goto c
	}
	goto q
v:
	Fn14959(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1046, 8995053)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	I = 0
	Fn13931(m, l0, 40, 786691, I, I)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = 0
	goto b
w:
	Fn14959(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1054, 8995053)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	K = 0
	Fn13931(m, l0, 80, 786691, K, K)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = 0
	goto b
x:
	Fn14959(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1066, 8995053)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	N = 0
	Fn13931(m, l0, 80, 786691, N, N)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c = 0
	goto b
j:
	Fn14959(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1075, 8995053)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	P = 0
	Fn13931(m, l0, 80, 786691, P, P)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15844(m, b+16, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = 0
	goto b
y:
	if d != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	O = 1
	goto z
A:
	base.MemoryCopy(m, i+72, b+16, d)
	goto B
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+1904))
	Fn15841(m, a8, 8975409, 1087)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+540))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+536))
	R = Fn15855(m, ba, bb, 8975409, 1088)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1904)) = R
	if R != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(b)+536))
		*(*int32)(unsafe.Add(a, uint32(l0)+1908)) = bg
		goto u
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1908)) = S
	Fn14959(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1091, 8995053)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	T = 0
	Fn13931(m, l0, 80, 786691, T, T)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	c = S
	goto b
i:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = bk
	W = *(*int32)(unsafe.Add(a, uint32(f)+736))
	if W == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	if X != 0 {
		goto C
	}
D:
	Fn14959(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1111, 8995053)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	p = 0
	Fn13931(m, l0, 80, 231, p, p)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c = p
	goto b
k:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+760))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+2208))
	if Z == 0 {
		goto E
	}
	if Y == 0 {
		goto d
	}
	aa = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2212))
	if r < aa {
		goto F
	}
	if r == 0 {
		goto l
	}
	s = Z
	ab = r
G:
	ac = ab - 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if uint32(ac) < uint32(e) {
		goto l
	}
	t = s + 1
	bs = *(*int32)(unsafe.Add(a, uint32(f)+764))
	if e == bs {
		goto H
	}
I:
	al = ac - e
	if al != 0 {
		s = e + t
		ab = al
		goto G
	}
l:
	Fn14959(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1142, 8995053)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	x = 0
	Fn13931(m, l0, 80, 222, x, x)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c = x
	goto b
C:
	bl = Fn27948(m, X, W)
	a = m.M
	if bl == 0 {
		goto k
	}
	goto D
F:
	Fn14959(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1130, 8995053)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	am = 0
	Fn13931(m, l0, 80, 786691, am, am)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c = aa
	goto b
d:
	bC = Fn15882(m, l1, 42, 2)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto m
	}
	bE = Fn15871(m, l1, 2)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto m
	}
	bG = Fn15872(m, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto J
	}
m:
	Fn14959(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1150, 8995053)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	y = 0
	Fn13931(m, l0, 80, 786691, y, y)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c = y
	goto b
E:
	if Y == 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1117, 8995053)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	q = 0
	Fn13931(m, l0, 80, 222, q, q)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c = q
	goto b
H:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+760))
	h = 0
	if e == h {
		goto K
	}
	if e != 1 {
		goto L
	}
	w = h
	ai = h
M:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(t+w))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ad+w))))
	aj = ai | (bx ^ by)
N:
	ak = aj
O:
	if ak == 0 {
		goto d
	}
	goto I
K:
	ak = 0
	goto O
L:
	j = h
	ae = h
P:
	af = t + j
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ag = ad + j
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ah = 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(af+ah))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ag+ah))))
	u = ae | (bt ^ bu) | (bv ^ bw)
	v = j + 2
	if e&-2 != v {
		j = v
		ae = u
		goto P
	}
	if e&1 == 0 {
		aj = u
		goto N
	}
	w = v
	ai = u
	goto M
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+2232)) = 4294967297
	c = 1
	goto b
}
func Fn13912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, Y, c, g, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, r int32
	var ak, C, D, al, am, an, ao, s, ap, E, aq, ar, as, at, au, av int32
	var aw, ax, ay, t, az, F, aA, u, G, aB, j, H, aC, I, k, aD int32
	var aE, v, aF, aG, f, aH, aI, aJ, w, aK, J, aL, aM, aN, x, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, y, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, e, a6, d, a7, a8, K, a9, L, ba, bb, l, bc, bd, be int32
	var N, bf, bg, O, bh, bi, bj, P, bk, h, bl, bm, i, bn, Q, bo int32
	var bp, z, bq, br, bs, bt, bu, R, bv, bw, bx, n, o, p, by, bz int32
	var bA, bB, S, T, U, V, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, W, A, B, bN, bO, X, bP, bQ, bR, b int32
	var bS, bT int64
	q = 0
	Y = m.G0
	c = Y - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if Z == 1 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if g == 0 {
		goto k
	}
	if C != 0 {
		goto l
	}
m:
	ar = Fn15882(m, l1, 51, 2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto g
	}
	at = Fn15871(m, l1, 2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto g
	}
	bT = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	av = Fn15882(m, l1, bT, 2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto n
	}
g:
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1989, 8807051)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	t = 0
	Fn13931(m, l0, 80, 786691, t, t)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	b = t
b:
	m.G0 = c + 16
	return b
j:
	if g != 0 {
		goto o
	}
	aa = Fn15882(m, l1, 51, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto c
	}
	ac = Fn15871(m, l1, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto c
	}
	bS = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	ae = Fn15882(m, l1, bS, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto c
	}
	ag = Fn15872(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto c
	}
	b = 1
	goto b
o:
	b = 2
	goto b
c:
	Fn14959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1960, 8807051)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	r = 0
	Fn13931(m, l0, 80, 786691, r, r)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		b = r
		goto b
	}
a:
	return 0
k:
	if C == 0 {
		goto p
	}
	D = 0
	al = Fn13677(m, l0, D, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		b = 2
		goto b
	}
p:
	Fn14959(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1970, 8807051)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	s = 0
	Fn13931(m, l0, 80, 786691, s, s)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	b = s
	goto b
l:
	E = 2
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2224)))
	if aq&E == 0 {
		b = E
		goto b
	}
	goto m
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	u = 0
	G = *(*int32)(unsafe.Add(a, uint32(F)+980))
	if G == u {
		k = u
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(F)+976))
	j = aB
	H = G
q:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(j+16))))
	if aA != aC {
		goto r
	}
	k = j
h:
	if k == 0 {
		goto s
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+36)))
	if aG == 0 {
		goto t
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	a6 = m.G0
	d = a6 - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	if g == e {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	bb = *(*int32)(unsafe.Add(a, uint32(L)+672))
	l = Fn15646(m, ba, g, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn15442(m, l, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd <= 0 {
		goto d
	}
	N = 0
	bf = Fn15443(m, l, N, d+8, N, d+12)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf <= 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bh != 0 {
		goto v
	}
d:
	Fn14959(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn14960(m, 8987442, 5617, 8789592)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	P = 0
	Fn13931(m, l0, 80, 786691, P, P)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	n = 0
	o = q
	p = q
e:
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn15843(m, o, by, 8987442, 5652)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn15841(m, p, 8987442, 5653)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn15645(m, l)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	S = n
w:
	m.G0 = d + 16
	if S == 0 {
		b = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if T == 0 {
		goto x
	}
	U = 2059
	V = 2058
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = Fn15885(m, l1, bC, T, 2)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		A = V
		B = U
		goto f
	}
	bF = Fn15872(m, l1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		A = V
		B = U
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15841(m, bH, 8977694, 2062)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+700))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	bL = Fn13388(m, l0, bJ, bK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto i
	}
	b = e
	goto b
r:
	I = H - 1
	if I != 0 {
		j = j + 40
		H = I
		goto q
	}
	k = u
	goto h
s:
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1996, 8807051)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	v = 0
	Fn13931(m, l0, 80, 786691, v, v)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b = v
	goto b
f:
	Fn14959(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn14960(m, 8977694, A, 8807051)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	X = 0
	Fn13931(m, l0, 80, 786691, X, X)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15841(m, bQ, 8977694, B)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	b = e
	goto b
i:
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+929)) = uint8(W)
	b = W
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = f
	goto i
t:
	f = Fn13385(m, l0, g)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if f == 0 {
		goto z
	}
	J = Fn15619(m, f, c+12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if J == 0 {
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = Fn15885(m, l1, aQ, J, 2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto B
	}
C:
	Fn14959(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2018, 8807051)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	y = 0
	Fn13931(m, l0, 80, 786691, y, y)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn15598(m, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15841(m, aZ, 8977694, 2020)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b = y
	goto b
z:
	Fn14959(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2004, 8807051)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	w = 0
	Fn13931(m, l0, 80, 524308, w, w)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b = w
	goto b
A:
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2011, 8807051)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	x = 0
	Fn13931(m, l0, 80, 524304, x, x)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn15598(m, f)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b = x
	goto b
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15841(m, a1, 8977694, 2023)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn13389(m, l0, f, g, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto y
	}
	Fn15598(m, f)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b = 0
	goto b
B:
	aT = Fn15872(m, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto D
	}
	goto C
u:
	Fn14959(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn14960(m, 8987442, 5608, 8789592)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	K = 0
	Fn13931(m, l0, 80, 786691, K, K)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	S = q
	goto w
E:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = i
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = bx
	n = 1
	o = 0
	p = 0
	goto e
v:
	h = Fn15838(m, O, 8987442, 5621)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = Fn15838(m, bm, 8987442, 5622)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if i != 0 {
		goto F
	}
	Q = 0
G:
	if Q == 0 {
		goto H
	}
	br = Fn15443(m, l, i, d+8, h, d+12)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br <= 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+700)) = h
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = bw
	goto E
F:
	Q = h
	goto G
H:
	Fn14959(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn14960(m, 8987442, 5624, 8789592)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	z = 0
	Fn13931(m, l0, 80, 524303, z, z)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	n = z
	o = h
	p = i
	goto e
I:
	Fn14959(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn14960(m, 8987442, 5629, 8789592)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	R = 0
	Fn13931(m, l0, 47, 108, R, R)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	n = 0
	o = h
	p = i
	goto e
x:
	A = 2051
	B = 2052
	goto f
}
func Fn14650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, ar, C, as, t, at, au, D, E, av, aw, F, ax, d, u, v int32
	var G, ay, az, aA, n, aB, o, aC, f, w, x, aD, aE, H, I, e int32
	var aF, aG, J, aH, aI, g, b, aJ, K, c, L, N, aK, O, aL, aM int32
	var h, P, Q, aN, y, z, aO, aP, aQ, R, aR, aS, aT, S, aU, k int32
	var aV, aW, T, aX, aY, U, V, W, A, aZ, a0, X, a1, a2, a3, i int32
	var a4, p, Y, a5, a6, Z, a7, a8, a9, aa, ab, ba, ac, ad, ae, j int32
	var bb, af, bc, ag, q, r, bd, be, ah, bf, l, bg, s, bh, bi, bj int32
	var bk, bl, bm, ai, bn, bo, bp, B int32
	var bq, aj, br, ak, bs, al, bt, am, bu, an, bv, ao, bw, ap, bx int64
	if uint32(l2-65536) <= 4294901761 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	D = 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + D
	E = at | au<<8
	if E != l2-D {
		goto o
	}
	if l0 == 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto h
	}
p:
	u = 0
	if d == u {
		n = u
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v == 0 {
		n = u
		goto i
	}
	G = v - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(ay != 0) | base.B2i32(v < 3)
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az+G<<2)))
	n = aA
i:
	if n == 0 {
		f = d
		goto j
	}
	Fn14654(m, n)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto p
n:
	Fn14959(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn14960(m, 8976507, 262, 9019399)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 50, 105, C, C)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		return 0
	}
a:
	return 0
o:
	Fn14959(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn14960(m, 8976507, 268, 9019399)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 50, 105, F, F)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return 0
e:
	return B
f:
	B = 0
	goto e
j:
	w = E
q:
	switch w {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	H = 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + H
	I = w - H
	e = aD | aE<<8
	if uint32(I) <= uint32(e-1) {
		goto t
	}
	aI = m.G0
	g = aI - 16
	m.G0 = g
	if uint32(e-65536) < 4294901761 {
		goto u
	}
	b = Fn15839(m, 64, 8976488, 24)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if b != 0 {
		goto v
	}
w:
	if b == 0 {
		goto x
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L == 0 {
		goto y
	}
	af = Fn15855(m, c, e, 8976507, 135)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if af == 0 {
		l = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	ag = c + e
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	s = b
A:
	m.G0 = g + 16
	if s == 0 {
		goto g
	}
	bh = Fn16457(m, f, s)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		w = I - e
		goto q
	}
	Fn14654(m, s)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
g:
	if l0 != 0 {
		goto B
	}
k:
	Fn14655(m, f)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto f
h:
	o = Fn16444(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if o != 0 {
		goto C
	}
D:
	if o == 0 {
		goto f
	}
	f = o
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 9597
	goto D
s:
	Fn14959(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn14960(m, 8976507, 289, 9019399)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ai = 0
	Fn14961(m, 50, 105, ai, ai)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto g
r:
	if l0 == 0 {
		B = f
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bk != 0 {
		B = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return f
t:
	Fn14959(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn14960(m, 8976507, 296, 9019399)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 50, 105, J, J)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto g
b:
	Fn14654(m, l)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	s = 0
	goto A
c:
	Fn14959(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn14960(m, 8976507, r, 9028399)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ah = 0
	Fn14961(m, 50, 104, ah, ah)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	l = q
	goto b
u:
	q = 0
	r = 76
	goto c
v:
	K = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto w
x:
	l = 0
	goto b
y:
	if uint32(e) < 43 {
		goto E
	}
	N = Fn15855(m, c+1, 32, 8976507, 104)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	if N == 0 {
		l = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	aj = bq << 56
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	br = int64(*(*uint8)(unsafe.Add(a, uint32(c)+34)))
	ak = br<<48 | aj
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	al = bs<<40 | ak
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	am = bt<<32 | al
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	an = bu<<24 | am
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	ao = bv<<16 | an
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	ap = bw<<8 | ao
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap | bx
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c + 36
	O = e - 43
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	h = aL | aM<<8
	if uint32(O) < uint32(h) {
		goto F
	}
	P = c + 43
	if h != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P + h
	y = g + 12
	z = O - h
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if aO != 0 {
		goto I
	}
	if uint32(z) <= 4 {
		goto J
	}
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(aW)
	T = 0
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if aX != 0 {
		A = T
		goto l
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aY != 4 {
		A = T
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if U == 1 {
		goto K
	}
	V = 0
L:
	if U == 3 {
		goto M
	}
	W = V
N:
	A = W
l:
	if A == 0 {
		goto O
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	i = a2 | a3<<8
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	p = k + 4
	Y = a4 - p
	if uint32(Y+z) < uint32(i) {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn15841(m, a8, 8976488, 172)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	if p == aa {
		goto m
	}
	if i == 0 {
		goto m
	}
	ab = Fn15855(m, p, i, 8976488, 178)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	ac = 0
	if ab == ac {
		ad = ac
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
m:
	ad = 1
Q:
	if ad == 1 {
		goto R
	}
	ae = -1
S:
	j = ae
d:
	if j <= 0 {
		goto T
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = bb + (z - j)
	goto z
E:
	q = b
	r = 99
	goto c
F:
	q = b
	r = 114
	goto c
G:
	Q = Fn15855(m, P, h, 8976507, 118)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	if Q == 0 {
		l = b
		goto b
	}
	goto H
I:
	Fn14959(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn14960(m, 8976507, 31, 8802496)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	R = 0
	Fn14961(m, 50, 103, R, R)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	j = -1
	goto d
J:
	Fn14959(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14960(m, 8976507, 42, 8802496)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	S = 0
	Fn14961(m, 50, 107, S, S)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	j = -1
	goto d
K:
	V = 668
	goto L
M:
	W = 794
	goto N
O:
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8976507, 51, 8802496)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	X = 0
	Fn14961(m, 50, 107, X, X)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	j = -1
	goto d
P:
	Fn14959(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn14960(m, 8976507, 58, 8802496)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Z = 0
	Fn14961(m, 50, 107, Z, Z)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	j = -1
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(y))) = i + p
	ae = i - Y
	goto S
T:
	q = b
	r = 128
	goto c
B:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bo != 0 {
		goto f
	}
	goto k
	goto k
}
func Fn15157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var a5, do, dp, a6, dq, dr, ds, a7, dt, f, du, dv, B, dw, C, a8 int32
	var a9, ba, bb, bc, i, bd, be, bf, bg, c, dx, bh, dy, dz, dA, dB int32
	var k, bi, bj, d, bk, bl, l, bm, bn, bo, bp, bq, n, br, g, o int32
	var bs, D, bt, dC, dD, E, dE, bu, bv, bw, bx, dF, dG, F, G, H int32
	var dH, by, dI, I, p, bz, bA, bB, J, bC, bD, K, L, bE, bF, N int32
	var O, bG, P, Q, bH, R, S, bI, bJ, bK, bL, bM, bN, bO, bP, dJ int32
	var T, bQ, bR, U, bS, V, W, bT, X, Y, bU, Z, aa, bV, bW, ab int32
	var bX, dK, dL, dM, bY, ac, dN, bZ, dO, dP, ad, b0, dQ, dR, ae, b1 int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, af, ag, ah, d2, b2, d3 int32
	var ai, q, b3, b4, b5, aj, b6, b7, ak, al, b8, b9, am, an, ca, ao int32
	var ap, cb, aq, ar, cc, cd, ce, cf, cg, ch, ci, cj, d4, as, ck, cl int32
	var at, cm, au, av, cn, aw, ax, co, ay, az, cp, cq, aA, cr, d5, d6 int32
	var aB, d7, d8, r, cs, ct, e, cu, cv, s, cw, cx, cy, cz, cA, t int32
	var cB, h, u, cC, aC, cD, d9, ea, aD, eb, cE, cF, ec, ed, aE, cG int32
	var cH, ee, ef, cI, eg, cJ, aF, eh, v, cK, w, aG, aH, cL, cM, ei int32
	var ej, aI, aJ, aK, cN, ek, el, aL, em, en, cO, cP, eo, ep, cQ, eq int32
	var cR, aM, er, x, cS, y, aN, aO, cT, cU, es, et, aP, aQ, aR, cV int32
	var eu, ev, aS, ew, ex, cW, cX, cY, ey, cZ, ez, eA, eB, eC, eD, aT int32
	var c0, c1, eE, eF, eG, c2, j, eH, eI, eJ, eK, eL, c3, eM, eN, eO int32
	var eP, eQ, c4, c5, b, eR, c6, eS, c7, aU, eT, z, c8, A, aV, aW int32
	var c9, da, eU, eV, aX, aY, aZ, db, eW, eX, a0, eY, eZ, dc, dd int32
	var de, a1, df, e0, e1, dg, e2, a2, dh, e3, e4, di, dj, a3, dk, e5 int64
	var e6, dl, e7, a4, dm, e8, e9, dn int64
	a5 = 0
	if l1 <= 1 {
		goto G
	}
	if 5 < uint32(l1) {
		goto d
	}
	if l1 == 3 {
		goto d
	}
	if l2 == 0 {
		goto d
	}
	if l3 != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	Fn14960(m, 8984941, 143, 9188301)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	a7 = 0
	Fn14961(m, 3, 118, a7, a7)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	return 0
G:
	Fn14959(m)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	Fn14960(m, 8984941, 135, 9188301)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	a6 = 0
	Fn14961(m, 3, 118, a6, a6)
	a = m.M
	dq = m.ExcPending
	if dq == 0 {
		return 0
	}
a:
	return 0
d:
	f = Fn15744(m, 2048, 2, 8984941, 147)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if f == 0 {
		goto H
	}
	Fn14317(m, l6)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	B = Fn14319(m, l6)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if B == 0 {
		goto I
	}
	if 2048 < l1 {
		goto J
	}
	C = 64
K:
	if l2 != 0 {
		goto L
	}
	a8 = 3
M:
	if l2 != 0 {
		goto N
	}
	a9 = 1
O:
	if uint32(l1) < 513 {
		goto P
	}
	ba = 128
Q:
	if uint32(l1) < 4097 {
		goto R
	}
	bb = 2048
S:
	if uint32(l1) < 2049 {
		goto T
	}
	bc = bb
U:
	if uint32(l1) < 1025 {
		goto V
	}
	i = bc
W:
	bd = 1
	be = i - bd
	bf = i << (uint(bd) % 32)
	bg = base.B2i32(uint32(l1) < 32)
	c = a5
g:
	if l3 == 0 {
		goto X
	}
	Fn14317(m, l6)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+uint32(_consts[74]))))
	ac = Fn14319(m, l6)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if ac == 0 {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 1 < bZ {
		goto Y
	}
	if bZ != 1 {
		goto Z
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l3)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	ad = dP
h:
	if uint32(bY) < uint32(ad) {
		goto aa
	}
	b1 = bY
ab:
	dS = Fn14678(m, l0, l1, l6)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS == 0 {
		goto c
	}
ac:
	dU = Fn14329(m, 0, ac, l0, l3, l6)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU == 0 {
		goto c
	}
	dW = Fn14383(m, l0, l0, ac)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 0 {
		goto c
	}
	if l4 == 0 {
		goto ad
	}
	d0 = Fn14380(m, l0, l0, l4)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if d0 == 0 {
		goto c
	}
ae:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = ag - 1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if d2&4 != 0 {
		goto af
	}
	if ag == 0 {
		goto ag
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(d4+ah<<2)))
	ck = 0
	cl = 16
	at = int32(uint32(as) >> (uint(cl) % 32))
	if at != 0 {
		goto ah
	}
	cm = ck
ai:
	if at != 0 {
		goto aj
	}
	au = as
ak:
	av = int32(uint32(au) >> 8)
	if av != 0 {
		goto al
	}
	cn = 0
am:
	if av != 0 {
		goto an
	}
	aw = au
ao:
	ax = int32(uint32(aw) >> 4)
	if ax != 0 {
		goto ap
	}
	co = 0
aq:
	if ax != 0 {
		goto ar
	}
	ay = aw
as:
	az = int32(uint32(ay) >> 2)
	if az != 0 {
		goto at
	}
	cp = 0
au:
	if az != 0 {
		goto av
	}
	cq = ay
aw:
	aA = ah<<5 | base.B2i32(as != ck) | cm | cn | co | cp + base.B2i32(1 < uint32(cq))
i:
	if l1 <= aA {
		goto ax
	}
ay:
	d7 = Fn14380(m, l0, l0, l3)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 == 0 {
		goto c
	}
az:
	r = 2
	cs = 1
aA:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[75]))))
	dj = 0
	if ct == 0 {
		goto aB
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e <= 0 {
		goto aC
	}
	a3 = base.I64_extend_i32_u(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 1 {
		goto aD
	}
	cA = e
	dm = dj
aE:
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(cu+cA<<2-4))))
	e9 = base.I64_rem_u_s(e8|dm<<32, a3)
	dn = e9
aF:
	t = base.I32_wrap_i64(dn)
j:
	if t == -1 {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(r+f))) = uint16(t)
	cB = cs + 1
	if i != cB {
		r = r + 2
		cs = cB
		goto aA
	}
	h = 0
aG:
	u = 2
	cC = be
aH:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[75]))))
	if bg&base.B2i32(0 <= h) != 0 {
		goto aI
	}
aJ:
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(u+f))))
	cE = base.I32_rem_u_s(h+eb, aC)
	if l2 != 0 {
		goto aK
	}
	if cE != 0 {
		goto k
	}
aL:
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 1 < cF {
		goto aM
	}
	if cF != 1 {
		goto aN
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l3)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	aE = ed
l:
	cG = aE + h
	if uint32(b1^-1) < uint32(cG) {
		goto aO
	}
	h = cG
	goto aG
H:
	return 0
b:
	Fn15841(m, f, 8984941, 204)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if l6 != 0 {
		goto aP
	}
m:
	return b
I:
	b = a5
	goto b
J:
	C = 128
	goto K
L:
	a8 = 5
	goto M
N:
	a9 = 3
	goto O
P:
	ba = 64
	goto Q
R:
	bb = 1024
	goto S
T:
	bc = 384
	goto U
V:
	i = ba
	goto W
aQ:
	b = c4
	goto b
n:
	if l5 == 0 {
		goto e
	}
	cY = 0
	ey = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch ey - 1 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
		b = cY
		goto b
	}
X:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+uint32(_consts[74]))))
	bh = 1
	dy = Fn14680(m, l0, l1, bh, bh, l6)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy == 0 {
		goto aT
	}
aU:
	if l2 == 0 {
		goto o
	}
	dA = Fn14359(m, l0, 1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		goto o
	}
	b = 0
	goto b
aT:
	b = 0
	goto b
aV:
	b = 0
	goto b
o:
	k = 2
	bi = 1
aW:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[75]))))
	de = 0
	if bj == 0 {
		goto aX
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d <= 0 {
		goto aY
	}
	a1 = base.I64_extend_i32_u(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 1 {
		goto aZ
	}
	bq = d
	dh = de
a0:
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(bk+bq<<2-4))))
	e4 = base.I64_rem_u_s(e3|dh<<32, a1)
	di = e4
a1:
	n = base.I32_wrap_i64(di)
p:
	if n == -1 {
		goto a2
	}
	*(*uint16)(unsafe.Add(a, uint32(k+f))) = uint16(n)
	br = bi + 1
	if i != br {
		k = k + 2
		bi = br
		goto aW
	}
	g = 0
a3:
	o = 2
	bs = be
a4:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[75]))))
	if bg&base.B2i32(0 <= g) != 0 {
		goto a5
	}
a6:
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(o+f))))
	bu = base.I32_rem_u_s(g+dE, D)
	if l2 != 0 {
		goto a7
	}
	if bu != 0 {
		goto q
	}
	bv = 2
a8:
	bw = bv + g
	if uint32(bw) <= uint32(dx^-1) {
		g = bw
		goto a3
	}
a9:
	bX = 1
	dK = Fn14680(m, l0, l1, bX, bX, l6)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK != 0 {
		goto aU
	}
	goto aV
aX:
	n = -1
	goto p
aY:
	n = 0
	goto p
aZ:
	bl = d & 2147483646
	l = d<<2 + bk - 8
	bm = d
	df = de
ba:
	e0 = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(l+4))))
	dg = 32
	e2 = base.I64_rem_u_s(e1|df<<(uint(dg)%64), a1)
	a2 = base.I64_rem_u_s(e0|e2<<(uint(dg)%64), a1)
	bn = 2
	bo = bm - bn
	bp = bl - bn
	if bp != 0 {
		bl = bp
		l = l - 8
		bm = bo
		df = a2
		goto ba
	}
	if d&1 == 0 {
		di = a2
		goto a1
	}
	bq = bo
	dh = a2
	goto a0
a2:
	b = 0
	goto b
bb:
	dF = Fn14429(m, l0, g)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF == 0 {
		goto bc
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = G - 1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if dH&4 != 0 {
		goto bd
	}
	if G == 0 {
		goto be
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(dJ+H<<2)))
	bQ = 0
	bR = 16
	U = int32(uint32(T) >> (uint(bR) % 32))
	if U != 0 {
		goto bf
	}
	bS = bQ
bg:
	if U != 0 {
		goto bh
	}
	V = T
bi:
	W = int32(uint32(V) >> 8)
	if W != 0 {
		goto bj
	}
	bT = 0
bk:
	if W != 0 {
		goto bl
	}
	X = V
bm:
	Y = int32(uint32(X) >> 4)
	if Y != 0 {
		goto bn
	}
	bU = 0
bo:
	if Y != 0 {
		goto bp
	}
	Z = X
bq:
	aa = int32(uint32(Z) >> 2)
	if aa != 0 {
		goto br
	}
	bV = 0
bs:
	if aa != 0 {
		goto bt
	}
	bW = Z
bu:
	ab = H<<5 | base.B2i32(T != bQ) | bS | bT | bU | bV + base.B2i32(1 < uint32(bW))
r:
	if ab == l1 {
		goto n
	}
	goto a9
s:
	goto bb
a5:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < bt {
		goto bv
	}
	if bt != 1 {
		goto bw
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	E = dD
t:
	if uint32(E+g) < uint32(D*D) {
		goto s
	}
	goto a6
bv:
	E = -1
	goto t
bw:
	E = 0
	goto t
q:
	bx = bs - 1
	if bx != 0 {
		o = o + 2
		bs = bx
		goto a4
	}
	goto s
a7:
	if 2 <= uint32(bu) {
		goto q
	}
	bv = 4
	goto a8
bc:
	b = 0
	goto b
bd:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < by {
		goto bx
	}
	bO = F
by:
	if G != 0 {
		goto bz
	}
	bP = 0
bA:
	ab = bP
	goto r
bx:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = dI
	p = H
	bz = F
	bA = by
	bB = F
bB:
	if p != 0 {
		goto bC
	}
	J = -1
bD:
	bC = 0
	bD = 16
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	L = int32(uint32(K) >> (uint(bD) % 32))
	if L != 0 {
		goto bE
	}
	bE = bC
bF:
	bF = 0
	if L != 0 {
		goto bG
	}
	N = K
bH:
	O = int32(uint32(N) >> 8)
	if O != 0 {
		goto bI
	}
	bG = bF
bJ:
	if O != 0 {
		goto bK
	}
	P = N
bL:
	Q = int32(uint32(P) >> 4)
	if Q != 0 {
		goto bM
	}
	bH = 0
bN:
	if Q != 0 {
		goto bO
	}
	R = P
bP:
	S = int32(uint32(R) >> 2)
	if S != 0 {
		goto bQ
	}
	bI = 0
bR:
	if S != 0 {
		goto bS
	}
	bJ = R
bT:
	if p != 0 {
		goto bU
	}
	bK = bE | base.B2i32(K != bF) | bG | bH | bI + base.B2i32(1 < uint32(bJ))
bV:
	bL = (J^-1)&32 + bz + bK
	bM = 1
	bN = bA - bM
	if bN != 0 {
		I = I + 4
		p = p - bM
		bz = bL
		bA = bN
		bB = J
		goto bB
	}
	bO = bL
	goto by
bC:
	J = bB
	goto bD
bE:
	bE = bD
	goto bF
bG:
	N = L
	goto bH
bI:
	bG = 8
	goto bJ
bK:
	P = O
	goto bL
bM:
	bH = 4
	goto bN
bO:
	R = Q
	goto bP
bQ:
	bI = 2
	goto bR
bS:
	bJ = S
	goto bT
bU:
	bK = bC
	goto bV
bz:
	bP = bO
	goto bA
be:
	ab = 0
	goto r
bf:
	bS = bR
	goto bg
bh:
	V = U
	goto bi
bj:
	bT = 8
	goto bk
bl:
	X = W
	goto bm
bn:
	bU = 4
	goto bo
bp:
	Z = Y
	goto bq
br:
	bV = 2
	goto bs
bt:
	bW = aa
	goto bu
c:
	if l6 != 0 {
		goto bW
	}
u:
	b = 0
	goto b
Y:
	ad = -1
	goto h
Z:
	ad = 0
	goto h
aa:
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 1 < b0 {
		goto bX
	}
	if b0 != 1 {
		goto bY
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	ae = dR
v:
	b1 = ae
	goto ab
bX:
	ae = -1
	goto v
bY:
	ae = 0
	goto v
ad:
	dY = Fn14429(m, l0, a9)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY != 0 {
		goto ae
	}
	goto c
af:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < b2 {
		goto bZ
	}
	ci = af
b0:
	if ag != 0 {
		goto b1
	}
	cj = 0
b2:
	aA = cj
	goto i
bZ:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = d3
	q = ah
	b3 = af
	b4 = b2
	b5 = af
b3:
	if q != 0 {
		goto b4
	}
	aj = -1
b5:
	b6 = 0
	b7 = 16
	ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	al = int32(uint32(ak) >> (uint(b7) % 32))
	if al != 0 {
		goto b6
	}
	b8 = b6
b7:
	b9 = 0
	if al != 0 {
		goto b8
	}
	am = ak
b9:
	an = int32(uint32(am) >> 8)
	if an != 0 {
		goto ca
	}
	ca = b9
cb:
	if an != 0 {
		goto cc
	}
	ao = am
cd:
	ap = int32(uint32(ao) >> 4)
	if ap != 0 {
		goto ce
	}
	cb = 0
cf:
	if ap != 0 {
		goto cg
	}
	aq = ao
ch:
	ar = int32(uint32(aq) >> 2)
	if ar != 0 {
		goto ci
	}
	cc = 0
cj:
	if ar != 0 {
		goto ck
	}
	cd = aq
cl:
	if q != 0 {
		goto cm
	}
	ce = b8 | base.B2i32(ak != b9) | ca | cb | cc + base.B2i32(1 < uint32(cd))
cn:
	cf = (aj^-1)&32 + b3 + ce
	cg = 1
	ch = b4 - cg
	if ch != 0 {
		ai = ai + 4
		q = q - cg
		b3 = cf
		b4 = ch
		b5 = aj
		goto b3
	}
	ci = cf
	goto b0
b4:
	aj = b5
	goto b5
b6:
	b8 = b7
	goto b7
b8:
	am = al
	goto b9
ca:
	ca = 8
	goto cb
cc:
	ao = an
	goto cd
ce:
	cb = 4
	goto cf
cg:
	aq = ap
	goto ch
ci:
	cc = 2
	goto cj
ck:
	cd = ar
	goto cl
cm:
	ce = b6
	goto cn
b1:
	cj = ci
	goto b2
ag:
	aA = 0
	goto i
ah:
	cm = cl
	goto ai
aj:
	au = at
	goto ak
al:
	cn = 8
	goto am
an:
	aw = av
	goto ao
ap:
	co = 4
	goto aq
ar:
	ay = ax
	goto as
at:
	cp = 2
	goto au
av:
	cq = az
	goto aw
ax:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < cr {
		goto co
	}
	if cr != 1 {
		goto cp
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	aB = d6
w:
	if uint32(a8) <= uint32(aB) {
		goto az
	}
	goto ay
co:
	aB = -1
	goto w
cp:
	aB = 0
	goto w
aB:
	t = -1
	goto j
aC:
	t = 0
	goto j
aD:
	cv = e & 2147483646
	s = e<<2 + cu - 8
	cw = e
	dk = dj
cq:
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(s+4))))
	dl = 32
	e7 = base.I64_rem_u_s(e6|dk<<(uint(dl)%64), a3)
	a4 = base.I64_rem_u_s(e5|e7<<(uint(dl)%64), a3)
	cx = 2
	cy = cw - cx
	cz = cv - cx
	if cz != 0 {
		cv = cz
		s = s - 8
		cw = cy
		dk = a4
		goto cq
	}
	if e&1 == 0 {
		dn = a4
		goto aF
	}
	cA = cy
	dm = a4
	goto aE
aO:
	eo = Fn14678(m, l0, l1, l6)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo != 0 {
		goto ac
	}
	goto c
cr:
	ee = Fn14429(m, l0, h)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if l6 != 0 {
		goto cs
	}
x:
	if ee != 0 {
		goto n
	}
	b = 0
	goto b
y:
	goto cr
aI:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < cD {
		goto ct
	}
	if cD != 1 {
		goto cu
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aD = ea
z:
	if uint32(aD+h) < uint32(aC*aC) {
		goto y
	}
	goto aJ
ct:
	aD = -1
	goto z
cu:
	aD = 0
	goto z
k:
	cH = cC - 1
	if cH != 0 {
		u = u + 2
		cC = cH
		goto aH
	}
	goto y
aK:
	if uint32(cE) < 2 {
		goto aL
	}
	goto k
aM:
	aE = -1
	goto l
aN:
	aE = 0
	goto l
cs:
	cI = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if cI != 0 {
		goto cv
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	cJ = eg - 1
	*(*int32)(unsafe.Add(a, uint32(l6)+24)) = cJ
	aF = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	eh = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	v = *(*int32)(unsafe.Add(a, uint32(eh+cJ<<2)))
	if uint32(aF) <= uint32(v) {
		goto A
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	w = aF - v
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = cK - w
	aG = 1
	aH = (cK - aG) & 15
	if w&aG == 0 {
		aI = w
		aJ = aH
		goto B
	}
	cL = 1
	cM = w - cL
	if aH != 0 {
		aI = cM
		aJ = aH - cL
		goto B
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = ej
	aI = cM
	aJ = 15
B:
	if aF == v+aG {
		goto A
	}
	aK = aJ
	cN = aI
cw:
	if aK == 0 {
		goto cx
	}
	aL = aK - 1
cy:
	if aL != 0 {
		goto cz
	}
	em = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	en = *(*int32)(unsafe.Add(a, uint32(em)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = en
	cO = 15
cA:
	cP = cN - 2
	if cP != 0 {
		aK = cO
		cN = cP
		goto cw
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l6)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+32)) = v
	goto x
cv:
	*(*int32)(unsafe.Add(a, uint32(l6)+36)) = cI - 1
	goto x
cx:
	ek = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = el
	aL = 15
	goto cy
cz:
	cO = aL - 1
	goto cA
bW:
	cQ = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if cQ != 0 {
		goto cB
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	cR = eq - 1
	*(*int32)(unsafe.Add(a, uint32(l6)+24)) = cR
	aM = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	er = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	x = *(*int32)(unsafe.Add(a, uint32(er+cR<<2)))
	if uint32(aM) <= uint32(x) {
		goto C
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	y = aM - x
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = cS - y
	aN = 1
	aO = (cS - aN) & 15
	if y&aN == 0 {
		aP = y
		aQ = aO
		goto D
	}
	cT = 1
	cU = y - cT
	if aO != 0 {
		aP = cU
		aQ = aO - cT
		goto D
	}
	es = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = et
	aP = cU
	aQ = 15
D:
	if aM == x+aN {
		goto C
	}
	aR = aQ
	cV = aP
cC:
	if aR == 0 {
		goto cD
	}
	aS = aR - 1
cE:
	if aS != 0 {
		goto cF
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = ex
	cW = 15
cG:
	cX = cV - 2
	if cX != 0 {
		aR = cW
		cV = cX
		goto cC
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l6)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+32)) = x
	goto u
cB:
	*(*int32)(unsafe.Add(a, uint32(l6)+36)) = cQ - 1
	goto u
cD:
	eu = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = ev
	aS = 15
	goto cE
cF:
	cW = aS - 1
	goto cG
e:
	aT = c + 1
	if l2 == 0 {
		goto cH
	}
	eF = Fn14418(m, B, l0)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF == 0 {
		goto cI
	}
	c2 = C
cJ:
	j = 0
	eH = Fn15158(m, l0, 1, l6, j, l5)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	switch eH + 1 {
	case 0:
		b = j
		goto b
	case 1:
		c = aT
		goto g
	default:
	}
	eJ = Fn15158(m, B, 1, l6, 0, l5)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	switch eJ + 1 {
	case 0:
		b = j
		goto b
	case 1:
		c = aT
		goto g
	default:
	}
	if l5 == 0 {
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch eL - 1 {
	case 0:
		goto cK
	case 1:
		goto cL
	default:
		b = j
		goto b
	}
aS:
	eB = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	eC = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, 0, c, l5)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC == 0 {
		b = cY
		goto b
	}
	goto e
aR:
	cZ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if cZ == 0 {
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.T0[cZ].(func(*base.Module, int32, int32, int32))(m, 0, c, ez)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto e
cH:
	c0 = 0
	c1 = Fn15158(m, l0, C, l6, c0, l5)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if c1 == 0 {
		c = aT
		goto g
	}
	if c1 == -1 {
		b = c0
		goto b
	}
	b = 1
	goto b
cI:
	b = 0
	goto b
f:
	c4 = 1
	c5 = c2 - c4
	if c5 != 0 {
		c2 = c5
		goto cJ
	}
	goto aQ
cL:
	eO = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	eP = m.T0[eO].(func(*base.Module, int32, int32, int32) int32)(m, 2, c, l5)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if eP == 0 {
		b = j
		goto b
	}
	goto f
cK:
	c3 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if c3 == 0 {
		goto f
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.T0[c3].(func(*base.Module, int32, int32, int32))(m, 2, c, eM)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto f
aP:
	c6 = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if c6 != 0 {
		goto cM
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	c7 = eS - 1
	*(*int32)(unsafe.Add(a, uint32(l6)+24)) = c7
	aU = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	eT = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	z = *(*int32)(unsafe.Add(a, uint32(eT+c7<<2)))
	if uint32(aU) <= uint32(z) {
		goto E
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	A = aU - z
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = c8 - A
	aV = 1
	aW = (c8 - aV) & 15
	if A&aV == 0 {
		aX = A
		aY = aW
		goto F
	}
	c9 = 1
	da = A - c9
	if aW != 0 {
		aX = da
		aY = aW - c9
		goto F
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eV
	aX = da
	aY = 15
F:
	if aU == z+aV {
		goto E
	}
	aZ = aY
	db = aX
cN:
	if aZ == 0 {
		goto cO
	}
	a0 = aZ - 1
cP:
	if a0 != 0 {
		goto cQ
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eZ
	dc = 15
cR:
	dd = db - 2
	if dd != 0 {
		aZ = dc
		db = dd
		goto cN
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l6)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+32)) = z
	goto m
cM:
	*(*int32)(unsafe.Add(a, uint32(l6)+36)) = c6 - 1
	goto m
cO:
	eW = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+320))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eX
	a0 = 15
	goto cP
cQ:
	dc = a0 - 1
	goto cR
}
func Fn16175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var av, b, aw, ax, ay, az, aA, aB, P, aC, x, aD, aE, aF, y, aG int32
	var n, o, z, Q, R, S, T, aH, aI, aJ, A, U, B, aK, V, aL int32
	var W, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, g, aY, aZ int32
	var a0, X, a1, p, a2, Y, a3, Z, a4, q, a5, r, a6, a7, a8, aa int32
	var a9, ab, ba, bb, bc, bd, be, bf, bg, ac, bh, bi, bj, bk, bl, ad int32
	var bm, e, bn, bo, C, bp, ae, af, bq, br, bs, bt, f, D, c, bu int32
	var s, bv, bw, h, bx, by, bz, E, bA, F, bB, bC, bD, bE, ag, ah int32
	var t, bF, ai, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, aj int32
	var bS, k, G, ak, bT, bU, al, u, v, am, H, bV, I, an, J, K int32
	var bW, ao, bX, ap, l, aq, w, bY, ar, d, bZ, b0, b1, as, b2, b3 int32
	var L, b4, b5, b6, b7, b8, N, b9, O, at, ca, au, cb, cc, cd, ce int32
	var cf, i, cg, ch, j int32
	var ci, cj, ck, cl int64
	av = m.G0
	b = av - 256
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ay = Fn16077(m, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 21 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aD == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(x)+28))
	o = *(*int32)(unsafe.Add(a, uint32(x)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	T = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if T == 0 {
		goto l
	}
	aH = Fn14033(m, T)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = aH
	U = aJ
m:
	B = 0
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	V = b + 156
	if V != 0 {
		goto n
	}
o:
	W = b + 152
	aM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if W != 0 {
		goto p
	}
q:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aP = Fn16077(m, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 162 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aW = Fn16076(m, b+160, 80, aV, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 0 {
		j = B
		goto c
	}
s:
	g = Fn15034(m, o, b+160, n)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if g == 0 {
		goto t
	}
	p = Fn15111(m, g)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if p <= 0 {
		goto u
	}
	if l5 != 0 {
		goto v
	}
	if base.B2i32(Y != 809)&base.B2i32(2 <= uint32(Y-982)) != 0 {
		goto i
	}
	u = 9192180
	v = 0
	Fn27733(m)
	a = m.M
	am = Fn27947(m, u, 61)
	a = m.M
	if u == am {
		goto w
	}
	H = am - u
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[76]))))
	if bV != 0 {
		l = v
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[77]))
	if I == 0 {
		l = v
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if an == 0 {
		l = v
		goto e
	}
	J = an
	K = I + 4
x:
	bW = Fn27958(m, u, J, H)
	a = m.M
	if bW == 0 {
		goto y
	}
z:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if ap != 0 {
		J = ap
		K = K + 4
		goto x
	}
	l = v
e:
	aq = l
A:
	if aq != 0 {
		goto i
	}
	w = b + 16
	bY = m.G0
	ar = 96
	d = bY - ar
	m.G0 = d
	bZ = Fn15513(m, l1, l2, S, R, A, g, ar, d)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		goto B
	}
	as = 0
C:
	m.G0 = d + 96
	if as != 0 {
		O = 32
		goto g
	}
	Fn14959(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn14960(m, 8980704, 252, 8971999)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	L = 0
	Fn14961(m, 35, 107, L, L)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	i = L
d:
	Fn15844(m, b+16, 64)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn15012(m, g)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	j = i
c:
	m.G0 = b + 256
	return j
a:
	return 0
j:
	Fn14959(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn14960(m, 8980704, 201, 8971999)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	P = 0
	Fn14961(m, 35, 121, P, P)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	j = 0
	goto c
k:
	Fn14959(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn14960(m, 8980704, 206, 8971999)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 35, 101, y, y)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	j = y
	goto c
l:
	A = 1
	U = z
	goto m
n:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aL
	goto o
p:
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aN
	goto q
r:
	aR = Fn16067(m, l5)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn16076(m, b+160, 80, aR, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if 0 <= aT {
		goto s
	}
	j = B
	goto c
t:
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8980704, 230, 8971999)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	X = 0
	Fn14961(m, 35, 118, X, X)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	j = B
	goto c
u:
	i = 0
	goto d
g:
	at = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(au)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(au)))
	cd = Fn15495(m, o, n, b+160, at, b+16, O, cb, cc, l3, p, b+252)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		i = at
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(l4))) = cf
	i = 1
	goto d
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Z = 0
	a4 = m.G0
	q = a4 - 16
	m.G0 = q
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	r = Fn14072(m, 23349120, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if r == 0 {
		goto D
	}
	ab = q + 12
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if ab != 0 {
		goto E
	}
F:
	bc = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bd = Fn16077(m, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 69 {
		goto G
	}
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bk = Fn14072(m, 23349000, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ad = bk
H:
	Fn14573(m, r)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = ad
I:
	m.G0 = q + 16
	if e == 0 {
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ae != 0 {
		goto K
	}
	f = 163
L:
	D = 0
	if f <= 987 {
		goto M
	}
	switch f - 1102 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	default:
	}
	switch f - 988 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	switch f - 1193 {
	case 0:
		goto T
	case 1:
		goto U
	default:
		s = D
	}
h:
	bv = Fn16069(m, s)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	h = Fn15034(m, o, bv, n)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if h == 0 {
		goto V
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F != 0 {
		goto W
	}
X:
	Fn14959(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn14960(m, 8980704, 145, 9128473)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn14961(m, 35, 114, 8473135, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	k = h
f:
	G = -1
	ak = k
Y:
	Fn15012(m, ak)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn14572(m, e)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	al = 0
	if G < al {
		i = al
		goto d
	}
	O = G
	goto g
D:
	Fn14959(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn14960(m, 8980704, 93, 8699672)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aa = 0
	Fn14961(m, 35, 524550, aa, aa)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = Z
	goto I
E:
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb
	goto F
G:
	Fn14959(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn14960(m, 8980704, 99, 8699672)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ac = 0
	Fn14961(m, 35, 524550, ac, ac)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ad = Z
	goto H
J:
	Fn14959(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn14960(m, 8980704, 125, 9128473)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 35, 524556, C, C)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	k = C
	goto f
K:
	af = b + 252
	if af != 0 {
		goto Z
	}
aa:
	br = *(*int32)(unsafe.Add(a, uint32(b)+252))
	bs = Fn16077(m, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	f = bs
	goto L
Z:
	bq = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bq
	goto aa
b:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	s = bu
	goto h
U:
	c = 23372160
	goto b
T:
	c = 23372152
	goto b
Q:
	c = 23372144
	goto b
P:
	c = 23372136
	goto b
O:
	c = 23372128
	goto b
N:
	c = 23372120
	goto b
S:
	c = 23372112
	goto b
R:
	c = 23372104
	goto b
ab:
	c = 23372096
	goto b
ac:
	c = 23372088
	goto b
ad:
	c = 23372080
	goto b
ae:
	c = 23372072
	goto b
af:
	c = 23372064
	goto b
ag:
	c = 23372056
	goto b
M:
	switch f - 797 {
	case 0:
		goto ag
	case 1:
		goto af
	case 2:
		goto ae
	case 3:
		goto ad
	case 4:
		goto ac
	case 5, 6, 7, 8, 9, 10, 11, 12:
		s = D
		goto h
	case 13:
		goto ab
	default:
	}
	if f == 163 {
		c = 23372048
		goto b
	}
	s = D
	goto h
V:
	Fn14959(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn14960(m, 8980704, 138, 9128473)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 35, 524557, E, E)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	k = E
	goto f
ah:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag == 0 {
		goto ai
	}
	ah = *(*int32)(unsafe.Add(a, uint32(F)+4))
	t = Fn14033(m, ag)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if 4294967250 < uint32(t-65) {
		goto aj
	}
	ai = t
ak:
	Fn14959(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn14960(m, 8980704, 155, 9128473)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	Fn14961(m, 35, 114, 9247447, b)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	k = h
	goto f
W:
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	if bB == 4 {
		goto ah
	}
	goto X
aj:
	bJ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(ah)))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = Fn14033(m, bL)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn15513(m, l1, l2, bJ, bK, bM, h, t, b+16)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if 0 < bO {
		G = t
		ak = h
		goto Y
	}
	Fn14959(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn14960(m, 8980704, 163, 9128473)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aj = 0
	Fn14961(m, 35, 786691, aj, aj)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	k = h
	goto f
ai:
	ai = 0
	goto ak
i:
	b5 = Fn16171(m, l1, l2, S, R, 3, A, p, b+16, g, o, n)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		O = p
		goto g
	}
	Fn14959(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn14960(m, 8980704, 285, 8971999)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 35, 107, N, N)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	i = N
	goto d
w:
	aq = 0
	goto A
al:
	l = ao + 1
	goto e
y:
	ao = J + H
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bX == 61 {
		goto al
	}
	goto z
B:
	ci = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(w))) = cl
	Fn15844(m, d, 96)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	as = 1
	goto C
}
func Fn16574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, aw, b, ax, y, j, ay, z, az, aA, aB, N, aC, aD, u, O int32
	var P, aa, A, aE, aF, aG, e, B, aH, aI, aJ, v, Q, ab, ac, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, R, S, ad, k, C, aV int32
	var d, aW, aX, T, aY, aZ, a0, U, a1, D, a2, a3, ae, a4, a5, a6 int32
	var l, a7, a8, af, ag, a9, ah, ai, ba, aj, n, E, bb, bc, bd, ak int32
	var al, am, V, be, bf, bg, bh, bi, an, bj, bk, w, f, bl, bm, W int32
	var bn, ao, ap, F, aq, X, ar, as, G, bo, bp, bq, br, bs, o, g int32
	var h, at, bt, bu, Y, bv, i, bw, x, bx, by, bz, Z, bA, bB, bC int32
	var bD, bE, au, bF, H, I, J, K, L, p, q, r, s, t, bG, bH int32
	var bI, bJ, bK, bL, av int32
	var bM int64
	_, _ = a2, a7
	c = 0
	aw = m.G0
	b = aw - 48
	m.G0 = b
	if l2 == c {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = ax
w:
	j = Fn14131(m, 23552352)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if j == 0 {
		p = 0
		q = c
		r = c
		s = c
		t = c
		goto b
	}
	if y == 1 {
		goto x
	}
	if 0 < y {
		goto j
	}
	k = c
	C = c
y:
	if l1 != 0 {
		goto z
	}
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8985915, 163, 9120336)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	U = 0
	Fn14961(m, 34, 786690, U, U)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	K = U
e:
	L = 0
	p = L
	q = L
	r = K
	s = L
	t = L
b:
	Fn16448(m, r)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn16555(m, t)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn16987(m, s)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn14084(m, p)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn14084(m, q)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn16572(m, j)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	av = c
A:
	m.G0 = b + 48
	return av
v:
	y = -1
	goto w
a:
	return 0
f:
	av = j
	goto A
j:
	u = c
	O = c
	P = c
B:
	aa = 2
	A = 0
	if l2 == A {
		e = A
		goto g
	}
	if u < 0 {
		e = A
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aE <= u {
		e = A
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+u<<2)))
	e = aG
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B == 0 {
		v = aa
		goto h
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aH == 0 {
		v = aa
		goto h
	}
	aI = Fn27948(m, B, 8497043)
	a = m.M
	if aI == 0 {
		goto C
	}
	aJ = Fn27948(m, B, 8509575)
	a = m.M
	if aJ != 0 {
		goto D
	}
	v = 1
h:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = Fn27948(m, Q, 8889473)
	a = m.M
	if ab|P == 0 {
		goto E
	}
	ac = Fn27948(m, Q, 8596938)
	a = m.M
	if ac|O == 0 {
		R = v
		S = P
		goto k
	}
	aK = Fn27948(m, Q, 8817096)
	a = m.M
	Fn14959(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if ac == 0 {
		goto l
	}
	if ab == 0 {
		goto l
	}
	if aK != 0 {
		goto F
	}
l:
	Fn14960(m, 8985915, 149, 9120336)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	Fn14961(m, 34, 171, 8560351, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
m:
	K = 0
	goto e
x:
	z = 0
	if l2 == z {
		N = z
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if az <= z {
		N = z
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+0)))
	N = aB
n:
	aC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aD = Fn27948(m, aC, 8817096)
	a = m.M
	if aD == 0 {
		goto f
	}
	goto j
G:
	k = R
	C = S
	goto y
k:
	ad = u + 1
	if y != ad {
		u = ad
		O = R
		P = S
		goto B
	}
	goto G
D:
	Fn14959(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14960(m, 8985915, 137, 9120336)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	Fn14961(m, 34, 120, 8560066, b+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto m
C:
	v = 3
	goto h
E:
	R = O
	S = v
	goto k
F:
	Fn14960(m, 8985915, 153, 9120336)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	Fn14961(m, 34, 172, 8560351, b+16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto m
H:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = Fn14963(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ae != 0 {
		goto I
	}
	l = base.B2i32(d == D)
J:
	a7 = Fn14964(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 1 < uint32(C) {
		goto o
	}
	af = 1
	if (base.B2i32(C != af)|l)&af == 0 {
		goto o
	}
	if (base.B2i32(d != D)|l)&1 != 0 {
		goto K
	}
	ao = 0
L:
	ap = 0
	o = ao
	g = ap
	h = ap
M:
	if k == 3 {
		goto N
	}
	if g != 0 {
		goto p
	}
	H = h
	I = o
	J = 0
i:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	goto f
z:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aV&1 != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d != 0 {
		goto H
	}
	Fn14959(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn14960(m, 8985915, 167, 9120336)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	T = 0
	Fn14961(m, 34, 121, T, T)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	K = T
	goto e
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = Fn16836(m, a4, ae)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	l = base.B2i32(a5 != 0)
	goto J
c:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bp = Fn16988(m, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = Fn14082(m, d+4)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	o = G
	g = bp
	h = br
	goto M
q:
	X = 0
	if k == 2 {
		G = X
		goto c
	}
	ar = 0
	as = 1
	if (base.B2i32(k != as)|l)&as != 0 {
		H = ar
		I = X
		J = ar
		goto i
	}
	G = X
	goto c
r:
	if k == 3 {
		G = F
		goto c
	}
	if F == 0 {
		goto q
	}
	aq = 0
	H = aq
	I = F
	J = aq
	goto i
K:
	if k == 3 {
		G = 0
		goto c
	}
	goto q
o:
	ag = Fn16846(m, d, 82, -1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if ag < 0 {
		goto O
	}
	ai = base.B2i32(d != D) | l
	ba = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aj = Fn16883(m, ba, ag)
	a = m.M
	if aj == 0 {
		goto s
	}
	if ai&1 == 0 {
		goto s
	}
	n = 0
	E = Fn16688(m, aj)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if E == 0 {
		p = n
		q = n
		r = n
		s = n
		t = n
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if bc != 0 {
		goto P
	}
	Fn14084(m, E)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	w = 1
	f = n
d:
	if C != 3 {
		goto t
	}
	if f != 0 {
		goto t
	}
	Fn14959(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn14960(m, 8985915, 216, 9120336)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	W = 0
	Fn14961(m, 34, 123, W, W)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	K = W
	goto e
u:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if al == 0 {
		goto Q
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	be = Fn17004(m, b+44, al)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto R
	}
	an = V
S:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn17002(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	w = V
	f = an
	goto d
O:
	ah = 1
	if (base.B2i32(d != D)|l)&ah == 0 {
		goto u
	}
	w = ah
	f = 0
	goto d
s:
	ak = 1
	if ai&ak == 0 {
		goto u
	}
	w = ak
	f = 0
	goto d
P:
	F = E
	goto r
Q:
	am = 0
	w = am
	f = am
	goto d
R:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bh = Fn16758(m, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	an = bh
	goto S
t:
	if w != 0 {
		F = f
		goto r
	}
	ao = f
	goto L
p:
	i = Fn16444(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if i != 0 {
		goto T
	}
U:
	if i != 0 {
		goto V
	}
W:
	Fn14959(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn14960(m, 8985915, 245, 9120336)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Z = 0
	Fn14961(m, 34, 524301, Z, Z)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	p = h
	q = o
	r = i
	s = g
	t = Z
	goto b
N:
	if h != 0 {
		goto X
	}
	at = 0
Y:
	if at != 0 {
		goto p
	}
	Fn14959(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn14960(m, 8985915, 238, 9120336)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Y = 0
	Fn14961(m, 34, 122, Y, Y)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	p = h
	q = o
	r = Y
	s = g
	t = 0
	goto b
X:
	at = g
	goto Y
Z:
	bB = Fn16457(m, i, x)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x))) = 4
	H = h
	I = o
	J = i
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 10468
	goto U
V:
	x = Fn14131(m, 23550984)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if x != 0 {
		goto Z
	}
	goto W
aa:
	Fn14959(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn14960(m, 8985915, 249, 9120336)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	au = 0
	Fn14961(m, 34, 524303, au, au)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	p = h
	q = o
	r = i
	s = g
	t = x
	goto b
}
func Fn16749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aI, j, c, aJ, aK, x, aL, d, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, e, aM, f, aN int32
	var aO, at, aP, au, aQ, aR, aS, y, aT, b, av, aU, k, aV, g, aw int32
	var ax, aW, z, h, aX, ay, aY, l, aZ, a0, a1, a2, A, n, a3, a4 int32
	var a5, o, p, a6, a7, q, B, a8, r, az, a9, s, ba, bb, bc, bd int32
	var t, C, be, bf, bg, u, bh, v, bi, bj, bk, bl, bm, bn, bo, aA int32
	var aB, bp, w, D, bq, br, bs, aC, bt, bu, E, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, aD, bG, bH, bI, aE, bJ, F, bK, bL, bM int32
	var bN, bO, aF, bP, bQ, bR, aG, bS, bT, bU, bV, G, bW, bX, bY, bZ int32
	var aH, b0, b1, i, b2, b3, b4, H int32
	I = 0
	aI = m.G0
	j = aI - 16
	m.G0 = j
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c == I {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	J = 8712870
	K = Fn27955(m, J)
	a = m.M
	L = Fn27958(m, d, J, K)
	a = m.M
	if L != 0 {
		goto p
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d+K))))
	O = base.B2i32(N != 46) & base.B2i32(N != 0)
q:
	if O == 0 {
		e = 1
		goto b
	}
	P = 9087857
	Q = Fn27955(m, P)
	a = m.M
	R = Fn27958(m, d, P, Q)
	a = m.M
	if R != 0 {
		goto r
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+Q))))
	T = base.B2i32(S != 46) & base.B2i32(S != 0)
s:
	if T == 0 {
		e = 6
		goto b
	}
	U = 9042239
	V = Fn27955(m, U)
	a = m.M
	W = Fn27958(m, d, U, V)
	a = m.M
	if W != 0 {
		goto t
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d+V))))
	Y = base.B2i32(X != 46) & base.B2i32(X != 0)
u:
	if Y == 0 {
		e = 2
		goto b
	}
	Z = 9120466
	aa = Fn27955(m, Z)
	a = m.M
	ab = Fn27958(m, d, Z, aa)
	a = m.M
	if ab != 0 {
		goto v
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+aa))))
	ad = base.B2i32(ac != 46) & base.B2i32(ac != 0)
w:
	if ad == 0 {
		e = 8
		goto b
	}
	ae = 9064990
	af = Fn27955(m, ae)
	a = m.M
	ag = Fn27958(m, d, ae, af)
	a = m.M
	if ag != 0 {
		goto x
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d+af))))
	ai = base.B2i32(ah != 46) & base.B2i32(ah != 0)
y:
	if ai == 0 {
		e = 7
		goto b
	}
	aj = 8827270
	ak = Fn27955(m, aj)
	a = m.M
	al = Fn27958(m, d, aj, ak)
	a = m.M
	if al != 0 {
		goto z
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d+ak))))
	an = base.B2i32(am != 46) & base.B2i32(am != 0)
A:
	if an == 0 {
		e = 4
		goto b
	}
	ao = 8827337
	ap = Fn27955(m, ao)
	a = m.M
	aq = Fn27958(m, d, ao, ap)
	a = m.M
	if aq != 0 {
		goto B
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d+ap))))
	as = base.B2i32(ar != 46) & base.B2i32(ar != 0)
C:
	if as != 0 {
		goto D
	}
	e = 0
b:
	aM = m.G0
	f = aM - 48
	m.G0 = f
	if c == 0 {
		goto E
	}
	if l0 != 0 {
		b = l0
		goto j
	}
	au = Fn14131(m, 23550984)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if au != 0 {
		b = au
		goto j
	}
	Fn14959(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn14960(m, 8979824, 525, 9110788)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 34, 524301, y, y)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	i = y
d:
	m.G0 = f + 48
	H = i
k:
	m.G0 = j + 16
	return H
o:
	Fn14959(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn14960(m, 8979824, 608, 8420470)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 34, 124, x, x)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		H = x
		goto k
	}
a:
	return 0
D:
	Fn14959(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn14960(m, 8979824, 627, 8420470)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	Fn14961(m, 34, 117, 8560351, j)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	H = 0
	goto k
p:
	O = L
	goto q
r:
	T = R
	goto s
t:
	Y = W
	goto u
v:
	ad = ab
	goto w
x:
	ai = ag
	goto y
z:
	an = al
	goto A
B:
	as = aq
	goto C
E:
	Fn14959(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn14960(m, 8979824, 516, 9110788)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	at = 0
	Fn14961(m, 34, 124, at, at)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	i = I
	goto d
j:
	switch e {
	case 0:
		goto F
	case 1, 2, 6:
		goto G
	default:
	case 4:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	}
	Fn14959(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn14960(m, 8979824, 573, 9110788)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aE = 0
	Fn14961(m, 34, 167, aE, aE)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
c:
	if l0 == 0 {
		goto K
	}
l:
	i = 0
	goto d
f:
	Fn16987(m, u)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn16538(m, l1, G)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn14960(m, 8979824, 561, 9110788)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aH = 0
	Fn14961(m, 34, 149, aH, aH)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	i = b
	goto d
L:
	Fn14959(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn14960(m, 8979824, 540, 9110788)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	Fn14961(m, 34, 119, 8560257, f)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto c
G:
	F = Fn14086(m, 22)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	if F != 0 {
		goto M
	}
	aF = 0
N:
	Fn14084(m, aF)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn14959(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn14960(m, 8979824, 581, 9110788)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aG = 0
	Fn14961(m, 34, 524301, aG, aG)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto c
F:
	aA = 59
	aB = Fn27947(m, c, aA)
	a = m.M
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bp == aA {
		goto O
	}
	w = 0
P:
	if w == 0 {
		goto m
	}
	D = Fn14131(m, 23550836)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	if D == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn14156(m, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aC = Fn14632(m, w+1, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aC
	if aC == 0 {
		goto n
	}
	E = Fn15853(m, c, w-c, 8979824, 653)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if E == 0 {
		goto n
	}
	bw = Fn16071(m, E, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(by))) = bw
	Fn15841(m, E, 8979824, 657)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB != 0 {
		goto e
	}
n:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14126(m, bC, 23550836)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
m:
	Fn14959(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn14960(m, 8979824, 568, 9110788)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aD = 0
	Fn14961(m, 34, 147, aD, aD)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto c
H:
	u = Fn14131(m, 23564856)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if u == 0 {
		G = 0
		goto f
	}
	v = Fn16537(m, l1, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if v == 0 {
		goto Q
	}
	bm = Fn16808(m, u, v)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		G = v
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	Fn16538(m, l1, v)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto e
I:
	if l3 != 0 {
		goto R
	}
	B = 0
	a8 = m.G0
	r = a8 - 16
	m.G0 = r
	az = Fn16804(m, r, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if az == 0 {
		t = B
		goto g
	}
	s = Fn14086(m, 4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if s == 0 {
		t = B
		goto g
	}
	bb = Fn14081(m, s, r, az)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto S
	}
	Fn14084(m, s)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	t = B
g:
	m.G0 = r + 16
	C = t
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	if C != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn14960(m, 8979824, 553, 9110788)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	Fn14961(m, 34, 118, 8560257, f+16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto c
J:
	av = Fn16071(m, c, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if av == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	i = b
	goto d
R:
	k = 0
	aV = m.G0
	g = aV - 32
	m.G0 = g
	aw = 47
	ax = Fn27947(m, c, aw)
	a = m.M
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if aW == aw {
		goto U
	}
	z = k
V:
	if z == 0 {
		q = k
		goto h
	}
	h = Fn15852(m, c, 8980752, 1153)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if h == 0 {
		q = k
		goto h
	}
	ay = h + (z - c)
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(aY)
	l = Fn16804(m, g, h)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if l == 0 {
		o = k
		p = h
		goto i
	}
	a0 = Fn16804(m, l+g, ay+1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn15841(m, h, 8980752, 1166)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	A = 0
	if l != a0 {
		goto W
	}
	n = Fn14086(m, 4)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if n == 0 {
		goto X
	}
	a4 = Fn14081(m, n, g, l<<1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		q = n
		goto h
	}
	o = n
	p = A
i:
	Fn15841(m, p, 8980752, 1181)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn14084(m, o)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	q = 0
h:
	m.G0 = g + 32
	C = q
	goto T
U:
	z = ax
	goto V
W:
	o = 0
	p = A
	goto i
X:
	o = 0
	p = A
	goto i
S:
	t = s
	goto g
Q:
	Fn14959(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn14960(m, 8979824, 678, 8822654)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	Fn14961(m, 34, 150, 8560092, f+32)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	G = 0
	goto f
O:
	w = aB
	goto P
M:
	bL = Fn27955(m, c)
	a = m.M
	bM = Fn14081(m, F, c, bL)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = bO
	goto N
K:
	Fn16555(m, b)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn18477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, ag, b, P, e, c, n, o, p, q, r, u, v, s, t, w int32
	var x, y, z, A, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, Q int32
	var as, at, au, R, S, av, N, T, U, aw, O, J, ax, ay, az, B int32
	var C, D, E, F, f, g, G, H, h, i, j, k, l, V, W, aA int32
	var aB, aC, X, K, Y, aD, aE, aF, aG, aH, aI, aJ, L, aK, aL, Z int32
	var aa, aM, aN, ab, aO, aP, aQ, aR, aS, aT, aU, aV, ac, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, ad, a7, a8, ae, a9, ba, af, bb int32
	var I int32
	var bc, bd int64
	d = 0
	ag = m.G0
	b = ag - 192
	m.G0 = b
	base.MemoryFill(m, b+112, d, int32(80))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if l0 == d {
		I = d
		goto c
	}
	if l1 == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P == 0 {
		goto f
	}
	e = l1
	c = P
	n = d
	o = d
	p = d
	q = d
	r = d
	u = d
	v = d
	s = d
	t = d
	w = d
	x = d
	y = d
	z = d
	A = d
l:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ah - 99 {
	case 0:
		goto m
	default:
		B = n
		C = o
		D = p
		E = q
		F = r
		f = u
		g = v
		G = s
		H = t
		h = w
		i = x
		j = y
		k = z
		l = A
	case 8:
		goto n
	case 13:
		goto o
	}
d:
	V = e + 20
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W != 0 {
		e = V
		c = W
		n = B
		o = C
		p = D
		q = E
		r = F
		u = f
		v = g
		s = G
		t = H
		w = h
		x = i
		y = j
		z = k
		A = l
		goto l
	}
	if k != 0 {
		goto p
	}
q:
	if i == 0 {
		goto i
	}
	K = 0
	Y = 80
	base.MemoryFill(m, b+16, K, Y)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 112
	aD = Fn15924(m, i, b+108, Y)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		I = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 16
	if h != 0 {
		goto r
	}
s:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15012(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = Fn15034(m, aJ, b+112, b+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	if L == 0 {
		I = K
		goto c
	}
	if L == 0 {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Z = 1
	aa = int32(uint32(aL)>>(uint(Z)%32)) & Z
u:
	if aa == 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8982879, 400, 8529547)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ab = 0
	Fn14961(m, 57, 183, ab, ab)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	I = K
c:
	m.G0 = b + 192
	return I
g:
	I = 0
	goto c
f:
	I = 1
	goto c
b:
	B = n
	C = o
	D = p
	E = q
	F = r
	f = u
	g = v
	G = s
	H = t
	h = w
	i = x
	j = y
	k = z
	l = A
	goto d
e:
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8965895, J, 8611573)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto g
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if T != 97 {
		goto v
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if U != 100 {
		goto w
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	O = aw
j:
	if O != 0 {
		goto b
	}
	if t == 0 {
		B = n
		C = o
		D = p
		E = q
		F = r
		f = u
		g = v
		G = s
		H = e
		h = w
		i = x
		j = y
		k = z
		l = e
		goto d
	}
	J = 206
	goto e
n:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aj != 100 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ak != 102 {
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if al != 45 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch am - 100 {
	case 0:
		goto x
	default:
		B = n
		C = o
		D = p
		E = q
		F = r
		f = u
		g = v
		G = s
		H = t
		h = w
		i = x
		j = y
		k = z
		l = A
		goto d
	case 11:
		goto y
	case 16:
		goto z
	case 17:
		goto A
	}
m:
	ai = Fn27948(m, 8764704, c+1)
	a = m.M
	if ai != 0 {
		goto b
	}
	if n == 0 {
		B = e
		C = o
		D = p
		E = q
		F = r
		f = e
		g = v
		G = s
		H = t
		h = w
		i = x
		j = y
		k = z
		l = A
		goto d
	}
	J = 66
	goto e
A:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if R != 107 {
		goto B
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if S != 109 {
		goto C
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	N = av
k:
	if N != 0 {
		goto b
	}
	if s == 0 {
		B = n
		C = o
		D = p
		E = q
		F = r
		f = u
		g = e
		G = e
		H = t
		h = w
		i = x
		j = y
		k = z
		l = A
		goto d
	}
	J = 177
	goto e
z:
	au = Fn27948(m, 8815412, c+5)
	a = m.M
	if au != 0 {
		goto b
	}
	if o == 0 {
		B = n
		C = e
		D = p
		E = q
		F = r
		f = u
		g = v
		G = s
		H = t
		h = w
		i = x
		j = y
		k = e
		l = A
		goto d
	}
	J = 166
	goto e
y:
	at = Fn27948(m, 8685522, c+5)
	a = m.M
	if at != 0 {
		goto b
	}
	if p == 0 {
		B = n
		C = o
		D = e
		E = q
		F = r
		f = u
		g = v
		G = s
		H = t
		h = w
		i = x
		j = e
		k = z
		l = A
		goto d
	}
	J = 155
	goto e
x:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if an != 105 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ao != 103 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if ap != 101 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aq != 115 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ar != 116 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if Q != 0 {
		goto D
	}
	if q == 0 {
		B = n
		C = o
		D = p
		E = e
		F = r
		f = u
		g = v
		G = s
		H = t
		h = w
		i = e
		j = y
		k = z
		l = A
		goto d
	}
	J = 139
	goto e
D:
	if Q != 45 {
		goto b
	}
	as = Fn27948(m, 8522728, c+11)
	a = m.M
	if as != 0 {
		goto b
	}
	if r == 0 {
		B = n
		C = o
		D = p
		E = q
		F = e
		f = u
		g = v
		G = s
		H = t
		h = e
		i = x
		j = y
		k = z
		l = A
		goto d
	}
	J = 130
	goto e
B:
	N = 107 - R
	goto k
C:
	N = 109 - S
	goto k
v:
	O = 97 - T
	goto j
w:
	O = 100 - U
	goto j
a:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 112
	aA = Fn15924(m, k, b+108, 80)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if aC != 0 {
		goto E
	}
	X = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X
	goto q
E:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+112))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+117))
	if bc^3262370069832022360|(bd^13878393341560388) != 0 {
		goto g
	}
	X = 1
	goto F
i:
	if j != 0 {
		goto G
	}
H:
	if g == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15841(m, aS, 8982879, 424)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aU == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aV == 0 {
		goto h
	}
	ac = 0
	aW = Fn15926(m, g, b+16, ac, b+12)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		I = ac
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aZ
h:
	if l != 0 {
		goto I
	}
J:
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 112
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15841(m, a5, 8982879, 445)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ad
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a7 == ad {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a8 == 0 {
		goto f
	}
	ae = 0
	a9 = Fn15924(m, f, b+108, 80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		I = ae
		goto c
	}
	af = Fn15852(m, b+112, 8982879, 450)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = af
	if af == 0 {
		I = ae
		goto c
	}
	goto f
r:
	aF = Fn15924(m, h, b+108, 80)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		I = K
		goto c
	}
	goto s
t:
	aa = 0
	goto u
G:
	aP = Fn15912(m, j, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aR
	goto H
I:
	a0 = Fn15912(m, l, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto g
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a4 = a2&254 | base.B2i32(a3 != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(a4)
	goto J
}
func Fn18678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, al, e, am, an, ao, ap, aq, ar, J, as, at, au, av, aw, ax int32
	var ay, az, K, aA, aB, aC, aD, L, aE, t, aF, aG, u, aH, v, w int32
	var aI, aJ, x, aK, y, aL, aM, aN, z, aO, aP, aQ, A, N, O, P int32
	var Q, R, S, T, U, V, aR, b, W, B, X, aS, aT, Y, aU, Z int32
	var aV, aW, f, aX, aY, aZ, a0, k, C, aa, ab, ac, D, a1, a2, a3 int32
	var a4, E, ad, r, a5, a6, a7, h, i, a8, a9, ae, ba, bb, F, bc int32
	var bd, af, ag, ah, ai, be, n, bf, bg, G, bh, o, bi, j, bj, p int32
	var bk, bl, bm, bn, bo, s, l, q, bp, bq, br, bs, H, bt, bu, aj int32
	var bv, bw, ak, bx, by, d, bz, bA, bB, I, bC, g int32
	c = 0
	al = m.G0
	e = al - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	am = Fn18679(m, l0, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		g = c
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ao == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ap == 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn14960(m, 8984331, 484, 8778011)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 57, 198, J, J)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = c
c:
	m.G0 = e + 16
	return g
a:
	return 0
f:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if at == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if au != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if av != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aw != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ax == 0 {
		goto g
	}
e:
	Fn14959(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn14960(m, 8984331, 496, 8778011)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 57, 115, K, K)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	g = c
	goto c
g:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aB == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if v != 0 {
		goto o
	}
p:
	Fn14959(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14960(m, 8984331, 509, 8778011)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 57, 144, x, x)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	g = x
	goto c
m:
	Fn14959(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn14960(m, 8984331, 500, 8778011)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	L = 0
	Fn14961(m, 57, 132, L, L)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	g = c
	goto c
n:
	Fn14959(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn14960(m, 8984331, 505, 8778011)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 57, 129, u, u)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	g = u
	goto c
q:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(aL) < 1073741824 {
		goto h
	}
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8984331, 517, 8778011)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 57, 200, z, z)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	g = z
	goto c
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if w != 0 {
		goto q
	}
	goto p
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aP != 0 {
		goto r
	}
	A = 0
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = m.G0
	b = aR - 48
	m.G0 = b
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	if uint32(A) <= 16777215 {
		goto t
	}
	ae = c
u:
	m.G0 = b + 48
	if ae == 0 {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	be = m.G0
	n = be + -64
	m.G0 = n
	if 1073741824 < uint32(af) {
		goto i
	}
	if 1073741824 < uint32(ah) {
		goto i
	}
	if 3221225471 < uint32(l2-1073741825) {
		goto w
	}
i:
	Fn14959(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn14960(m, 8984331, 288, 8698846)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	G = 0
	Fn14961(m, 57, 142, G, G)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	I = G
j:
	m.G0 = n - -64
	Fn15841(m, ag, 8984331, 534)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	g = I
	goto c
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	A = aQ
	goto s
t:
	B = 0
	X = A << 3
	aS = Fn18683(m, b+12, B, B, v, w, N, O, y, P, Q, R, S, T, U, V, X, B)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto x
	}
	Y = b + 40
	if Y == 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+12)+12))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU
	Z = 1
z:
	if Z == 0 {
		goto k
	}
	Fn15888(m, b+12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	f = Fn15839(m, aW, 8984331, 234)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aZ = Fn18683(m, b+12, f, aY, v, w, N, O, y, P, Q, R, S, T, U, V, X, b+44)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		h = f
		i = c
		goto d
	}
	k = b + 12
	C = 0
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aa == C {
		goto A
	}
	D = aa
B:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if a1&1 != 0 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	E = D + a4
l:
	ad = E
D:
	if ad != f {
		h = f
		i = c
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		h = f
		i = c
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a5 != 4 {
		h = f
		i = c
		goto d
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if a6 != 4 {
		h = f
		i = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = r + 2
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = a7
	*(*int32)(unsafe.Add(a, uint32(e+8))) = f
	h = 0
	i = 1
d:
	Fn15841(m, h, 8984331, 267)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15888(m, b+12)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ae = i
	goto u
x:
	h = 0
	i = c
	goto d
k:
	h = 0
	i = c
	goto d
y:
	Z = 0
	goto z
A:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if ab == 0 {
		E = C
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ac == 0 {
		E = C
		goto l
	}
	D = ac
	goto B
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ad = D + a2 - a3
	goto D
v:
	Fn14959(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn14960(m, 8984331, 529, 8778011)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 57, 141, F, F)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	g = F
	goto c
w:
	o = Fn15111(m, t)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if o <= 0 {
		goto E
	}
	j = Fn15015(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	p = Fn15015(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if j == 0 {
		goto F
	}
	if p == 0 {
		goto G
	}
	bl = Fn15021(m, p, t)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 16777216
	bn = Fn15030(m, j, p)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto I
	}
	s = l1
	l = l2
	q = 2
J:
	bp = Fn15023(m, j, bd, af)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto K
	}
	br = Fn15023(m, j, ag, ah)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		goto L
	}
	if uint32(o) <= uint32(l) {
		goto M
	}
	aj = 0
	bv = Fn15025(m, j, n, aj)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		d = aj
		goto b
	}
	if l != 0 {
		goto N
	}
O:
	d = 1
b:
	Fn15016(m, j)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn15016(m, p)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn15844(m, n, 64)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	I = d
	goto j
E:
	I = 0
	goto j
F:
	d = 0
	goto b
G:
	d = 0
	goto b
H:
	d = 0
	goto b
I:
	d = 0
	goto b
P:
	d = H
	goto b
K:
	d = 0
	goto b
L:
	d = 0
	goto b
Q:
	ak = 8
	*(*int32)(unsafe.Add(a, uint32(ai))) = int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(ak)%32)) ^ base.I32_rotr(q, ak)
	bx = Fn15030(m, j, p)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		s = s + o
		l = l - o
		q = q + 1
		goto J
	}
	goto P
M:
	H = 0
	bt = Fn15025(m, j, s, H)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		d = H
		goto b
	}
	if l != o {
		goto Q
	}
	d = 1
	goto b
N:
	base.MemoryCopy(m, s, n, l)
	goto O
}
func Fn18746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, J, b, E, A, c, f, p, g, h, i, j, q, r, s, t int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, F, G, aE int32
	var D, aF, aG, aH, aI, aJ, aK, aL, u, e, v, w, x, y, k, l int32
	var n, o, H, I, C, aM, aN, aO, aP, z int32
	var B int64
	d = 0
	J = m.G0
	b = J - 240
	m.G0 = b
	if l0 == d {
		z = d
		goto c
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	if l1 == 0 {
		C = d
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E == 0 {
		C = d
		goto d
	}
	A = l1
	c = E
	f = d
	p = d
	g = d
	h = d
	i = d
	j = d
	q = d
	r = d
	s = d
	t = d
g:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch K - 100 {
	case 0:
		goto h
	default:
		u = f
		e = p
		v = g
		w = h
		x = i
		y = j
		k = q
		l = r
		n = s
		o = t
	case 3:
		goto i
	case 4:
		goto j
	case 12:
		goto k
	case 13:
		goto l
	case 15:
		goto m
	case 16:
		goto n
	}
b:
	H = A + 20
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		A = H
		c = I
		f = u
		p = e
		g = v
		h = w
		i = x
		j = y
		q = k
		r = l
		s = n
		t = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	C = e
d:
	aM = Fn18747(m, l0, b+192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		z = d
		goto c
	}
	if C != 0 {
		goto o
	}
e:
	z = 1
c:
	m.G0 = b + 240
	return z
n:
	aI = Fn27948(m, 8815412, c+1)
	a = m.M
	if aI != 0 {
		goto p
	}
	if g == 0 {
		u = f
		e = p
		v = A
		w = h
		x = i
		y = j
		k = q
		l = r
		n = s
		o = A
		goto b
	}
	Fn14959(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn14960(m, 8964497, 722, 8614259)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	Fn14961(m, 57, 252, 8908320, b+176)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	z = d
	goto c
m:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch az - 97 {
	case 0:
		goto q
	default:
		u = f
		e = p
		v = g
		w = h
		x = i
		y = j
		k = q
		l = r
		n = s
		o = t
		goto b
	case 4:
		goto r
	}
l:
	av = Fn27948(m, 8507795, c+1)
	a = m.M
	if av != 0 {
		u = f
		e = p
		v = g
		w = h
		x = i
		y = j
		k = q
		l = r
		n = s
		o = t
		goto b
	}
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8964497, 689, 8614259)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	Fn14961(m, 57, 524556, 8898576, b+128)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = d
	goto c
k:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch ad - 98 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		u = f
		e = p
		v = g
		w = h
		x = i
		y = j
		k = q
		l = r
		n = s
		o = t
		goto b
	case 16:
		goto u
	}
j:
	Z = Fn27948(m, 8418649, c+1)
	a = m.M
	if Z != 0 {
		u = f
		e = p
		v = g
		w = h
		x = i
		y = j
		k = q
		l = r
		n = s
		o = t
		goto b
	}
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8964497, 633, 8614259)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn14961(m, 57, 524556, 8898576, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = d
	goto c
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch Q - 105 {
	case 0:
		goto v
	default:
		u = f
		e = p
		v = g
		w = h
		x = i
		y = j
		k = q
		l = r
		n = s
		o = t
		goto b
	case 9:
		goto w
	}
h:
	L = Fn27948(m, 8445567, c+1)
	a = m.M
	if L != 0 {
		u = f
		e = p
		v = g
		w = h
		x = i
		y = j
		k = q
		l = r
		n = s
		o = t
		goto b
	}
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8964497, 601, 8614259)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn14961(m, 57, 524556, 8898576, b)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		z = d
		goto c
	}
a:
	return 0
w:
	V = Fn27948(m, 8624470, c+2)
	a = m.M
	if V != 0 {
		u = f
		e = p
		v = g
		w = h
		x = i
		y = j
		k = q
		l = r
		n = s
		o = t
		goto b
	}
	if f == 0 {
		u = A
		e = p
		v = g
		w = h
		x = i
		y = j
		k = A
		l = r
		n = s
		o = t
		goto b
	}
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8964497, 622, 8614259)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn14961(m, 57, 252, 8908320, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = d
	goto c
v:
	R = Fn27948(m, 8418950, c+2)
	a = m.M
	if R != 0 {
		u = f
		e = p
		v = g
		w = h
		x = i
		y = j
		k = q
		l = r
		n = s
		o = t
		goto b
	}
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8964497, 613, 8614259)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn14961(m, 57, 524556, 8898576, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = d
	goto c
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch am - 105 {
	case 0:
		goto x
	default:
		u = f
		e = p
		v = g
		w = h
		x = i
		y = j
		k = q
		l = r
		n = s
		o = t
		goto b
	case 6:
		goto y
	}
t:
	ai = Fn27948(m, 8598537, c+2)
	a = m.M
	if ai != 0 {
		u = f
		e = p
		v = g
		w = h
		x = i
		y = j
		k = q
		l = r
		n = s
		o = t
		goto b
	}
	Fn14959(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn14960(m, 8964497, 656, 8614259)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Fn14961(m, 57, 524556, 8898576, b+80)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = d
	goto c
s:
	ae = Fn27948(m, 8507876, c+2)
	a = m.M
	if ae != 0 {
		u = f
		e = p
		v = g
		w = h
		x = i
		y = j
		k = q
		l = r
		n = s
		o = t
		goto b
	}
	if j == 0 {
		u = f
		e = p
		v = g
		w = h
		x = i
		y = A
		k = q
		l = A
		n = s
		o = t
		goto b
	}
	Fn14959(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14960(m, 8964497, 646, 8614259)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Fn14961(m, 57, 252, 8908320, b - -64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = d
	goto c
y:
	ar = Fn27948(m, 8549527, c+3)
	a = m.M
	if ar != 0 {
		u = f
		e = p
		v = g
		w = h
		x = i
		y = j
		k = q
		l = r
		n = s
		o = t
		goto b
	}
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8964497, 679, 8614259)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	Fn14961(m, 57, 524556, 8898576, b+112)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	z = d
	goto c
x:
	an = Fn27948(m, 8686036, c+3)
	a = m.M
	if an != 0 {
		u = f
		e = p
		v = g
		w = h
		x = i
		y = j
		k = q
		l = r
		n = s
		o = t
		goto b
	}
	if i == 0 {
		u = f
		e = p
		v = g
		w = h
		x = A
		y = j
		k = q
		l = r
		n = A
		o = t
		goto b
	}
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8964497, 669, 8614259)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	Fn14961(m, 57, 252, 8908320, b+96)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	z = d
	goto c
r:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if F != 101 {
		goto z
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if G != 100 {
		goto A
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	D = 0 - aE
f:
	if D != 0 {
		u = f
		e = p
		v = g
		w = h
		x = i
		y = j
		k = q
		l = r
		n = s
		o = t
		goto b
	}
	Fn14959(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn14960(m, 8964497, 712, 8614259)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	Fn14961(m, 57, 524556, 8898576, b+160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = d
	goto c
q:
	aA = Fn27948(m, 8586647, c+2)
	a = m.M
	if aA != 0 {
		u = f
		e = p
		v = g
		w = h
		x = i
		y = j
		k = q
		l = r
		n = s
		o = t
		goto b
	}
	if h == 0 {
		u = f
		e = A
		v = g
		w = A
		x = i
		y = j
		k = q
		l = r
		n = s
		o = t
		goto b
	}
	Fn14959(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14960(m, 8964497, 702, 8614259)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	Fn14961(m, 57, 252, 8908320, b+144)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	z = d
	goto c
z:
	D = 101 - F
	goto f
A:
	D = 100 - G
	goto f
p:
	u = f
	e = p
	v = g
	w = h
	x = i
	y = j
	k = q
	l = r
	n = s
	o = t
	goto b
o:
	aO = Fn15907(m, C, l0+40)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		z = d
		goto c
	}
	goto e
	goto e
}
func Fn18754(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, ar, N, S, T, K, L, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, as, at, au, U, av, aw, ax, ay int32
	var az, V, aA, aB, aC, W, aD, X, aE, Y, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, Z, aR, aa, b, c, d, e, f, g, z int32
	var A, B, C, D, E, F, G, H, I, J, ab, ac, ad, aS, ae, aT int32
	var aU, af, aV, ag, ah, ai, aj, aW, aX, ak, aY, aZ, al, a0, a1, am int32
	var a2, a3, a4, an, a5, ao, a6, ap, a7, a8, R, aq, a9, ba, bb, bc int32
	var bd, be, P, bf, bg, bh, Q int32
	O = 0
	ar = m.G0
	N = ar - 96
	m.G0 = N
	if l0 == O {
		goto i
	}
	S = 0
	base.MemoryFill(m, N+8, S, int32(88))
	if l1 == S {
		R = O
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if T == 0 {
		R = O
		goto e
	}
	K = l1
	L = T
	h = O
	i = O
	j = O
	k = O
	l = O
	n = O
	o = O
	p = O
	q = O
	r = O
	s = O
	t = O
	u = O
	v = O
	w = O
	x = O
	y = O
j:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	switch as - 98 {
	case 0:
		goto k
	default:
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
	case 3:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 8:
		goto o
	case 11:
		goto p
	case 14:
		goto q
	case 15:
		goto r
	case 17:
		goto s
	}
a:
	ab = K + 20
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 0 {
		K = ab
		L = ac
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		o = z
		p = A
		q = B
		r = C
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		goto j
	}
	if c == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ad == 0 {
		goto t
	}
	aS = Fn14336(m, ad)
	a = m.M
	ae = aS
u:
	aT = Fn15909(m, c, ae)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	if aT != 0 {
		goto f
	}
	Q = 0
d:
	m.G0 = N + 96
	return Q
i:
	Q = 0
	goto d
b:
	Fn14959(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	Fn14960(m, 8964497, P, 8614578)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	Fn14961(m, 57, 252, 8908320, N)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	Q = 0
	goto d
e:
	aq = 0
	a9 = Fn15211(m, l0, aq, R, N+8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	if a9 == 0 {
		Q = aq
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(N)+88))
	bc = *(*int32)(unsafe.Add(a, uint32(N)+80))
	bd = Fn15212(m, l0, 0, bb, bc, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	Q = base.B2i32(bd != 0)
	goto d
s:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if aG != 101 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	switch aH - 99 {
	case 0:
		goto v
	default:
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	case 2:
		goto w
	}
r:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if aF != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	if x != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = K
	b = h
	c = i
	d = j
	e = k
	f = l
	g = n
	z = o
	A = p
	B = q
	C = r
	D = s
	E = t
	F = u
	G = v
	H = w
	I = K
	J = y
	goto a
q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	switch V - 99 {
	case 0:
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17:
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	case 15:
		goto z
	case 18:
		goto A
	default:
	}
	if V != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	if t == 0 {
		goto B
	}
	P = 224
	goto b
p:
	az = Fn27948(m, 8772980, L+1)
	a = m.M
	if az != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	if j != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N)+72)) = K
	b = h
	c = i
	d = K
	e = k
	f = l
	g = n
	z = o
	A = p
	B = q
	C = r
	D = s
	E = t
	F = u
	G = v
	H = w
	I = x
	J = y
	goto a
o:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if ay != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	if s != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = K
	b = h
	c = i
	d = j
	e = k
	f = l
	g = n
	z = o
	A = p
	B = q
	C = r
	D = K
	E = t
	F = u
	G = v
	H = w
	I = x
	J = y
	goto a
n:
	ax = Fn27948(m, 8418649, L+1)
	a = m.M
	if ax != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	if r != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = K
	b = h
	c = i
	d = j
	e = k
	f = l
	g = n
	z = o
	A = p
	B = q
	C = K
	D = s
	E = t
	F = u
	G = v
	H = w
	I = x
	J = y
	goto a
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	switch U - 105 {
	case 0:
		goto F
	case 1, 2, 3, 4, 5, 6, 7, 8:
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	case 9:
		goto G
	default:
	}
	if U != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	if o == 0 {
		goto H
	}
	P = 120
	goto b
l:
	au = Fn27948(m, 8407715, L+1)
	a = m.M
	if au != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	if h != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N)+92)) = K
	b = K
	c = i
	d = j
	e = k
	f = l
	g = n
	z = o
	A = p
	B = q
	C = r
	D = s
	E = t
	F = u
	G = v
	H = w
	I = x
	J = y
	goto a
k:
	at = Fn27948(m, 8507876, L+1)
	a = m.M
	if at != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(N)+64)) = K
		b = h
		c = K
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	P = 74
	goto b
I:
	P = 85
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = K
	b = h
	c = i
	d = j
	e = k
	f = l
	g = n
	z = K
	A = p
	B = q
	C = r
	D = s
	E = t
	F = u
	G = v
	H = w
	I = x
	J = y
	goto a
G:
	aw = Fn27948(m, 8624470, L+2)
	a = m.M
	if aw != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	if q != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = K
	b = h
	c = i
	d = j
	e = k
	f = l
	g = n
	z = o
	A = p
	B = K
	C = r
	D = s
	E = t
	F = u
	G = v
	H = w
	I = x
	J = y
	goto a
F:
	av = Fn27948(m, 8418950, L+2)
	a = m.M
	if av != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(N)+24)) = K
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = K
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	P = 100
	goto b
J:
	P = 111
	goto b
E:
	P = 131
	goto b
D:
	P = 144
	goto b
C:
	P = 155
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	b = h
	c = i
	d = j
	e = k
	f = l
	g = n
	z = o
	A = p
	B = q
	C = r
	D = s
	E = K
	F = u
	G = v
	H = w
	I = x
	J = y
	goto a
A:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if X != 98 {
		goto K
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	Y = aE
L:
	if Y != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	if w != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = K
	b = h
	c = i
	d = j
	e = k
	f = l
	g = n
	z = o
	A = p
	B = q
	C = r
	D = s
	E = t
	F = u
	G = v
	H = K
	I = x
	J = y
	goto a
z:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if aB != 105 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	if aC != 118 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if W != 0 {
		goto N
	}
	if v != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N)+80)) = K
	b = h
	c = i
	d = j
	e = k
	f = l
	g = n
	z = o
	A = p
	B = q
	C = r
	D = s
	E = t
	F = u
	G = K
	H = w
	I = x
	J = y
	goto a
y:
	aA = Fn27948(m, 8598537, L+2)
	a = m.M
	if aA != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(N)+28)) = K
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = K
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	P = 170
	goto b
N:
	if W != 95 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	aD = Fn27948(m, 8686230, L+5)
	a = m.M
	if aD != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(N)+84)) = K
		b = h
		c = i
		d = j
		e = k
		f = l
		g = K
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	P = 193
	goto b
O:
	P = 202
	goto b
K:
	Y = 98 - X
	goto L
M:
	P = 215
	goto b
x:
	P = 237
	goto b
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	if Z != 100 {
		goto P
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	aa = aR
Q:
	if aa != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	if y != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = K
	b = h
	c = i
	d = j
	e = k
	f = l
	g = n
	z = o
	A = p
	B = q
	C = r
	D = s
	E = t
	F = u
	G = v
	H = w
	I = x
	J = K
	goto a
v:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	if aI != 117 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if aJ != 114 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(L)+5)))
	if aK != 105 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(L)+6)))
	if aL != 116 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(L)+7)))
	if aM != 121 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if aN != 45 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	switch aO - 98 {
	case 0:
		goto S
	case 1:
	default:
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	aQ = Fn27948(m, 8398961, L+10)
	a = m.M
	if aQ != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	if l != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = K
	b = h
	c = i
	d = j
	e = k
	f = K
	g = n
	z = o
	A = p
	B = q
	C = r
	D = s
	E = t
	F = u
	G = v
	H = w
	I = x
	J = y
	goto a
S:
	aP = Fn27948(m, 8507876, L+10)
	a = m.M
	if aP != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(N)+68)) = K
		b = h
		c = i
		d = j
		e = K
		f = l
		g = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		goto a
	}
	P = 284
	goto b
T:
	P = 295
	goto b
P:
	aa = 100 - Z
	goto Q
R:
	P = 313
	goto b
f:
	if e == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if af != 0 {
		goto U
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ag != 0 {
		goto V
	}
	ah = -1
W:
	ai = ah
X:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aj == 0 {
		goto Y
	}
	aW = Fn14336(m, aj)
	a = m.M
	aX = Fn14366(m, aW, ai)
	a = m.M
	ak = aX
Z:
	aY = Fn15909(m, e, ak)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	if aY != 0 {
		goto g
	}
	Q = 0
	goto d
t:
	ae = -1
	goto u
c:
	return 0
g:
	if d == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if al == 0 {
		goto aa
	}
	a0 = Fn14336(m, al)
	a = m.M
	a1 = base.I32_div_s(a0+7, int32(8))
	am = a1
ab:
	a2 = Fn15909(m, d, am)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	if a2 != 0 {
		goto h
	}
	Q = 0
	goto d
U:
	aV = Fn14336(m, af)
	a = m.M
	ai = aV
	goto X
V:
	ah = ag
	goto W
Y:
	ak = -1
	goto Z
h:
	if b != 0 {
		goto ac
	}
ad:
	if f == 0 {
		R = g
		goto e
	}
	ap = 0
	a7 = Fn15909(m, f, ap)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	if a7 == 0 {
		Q = ap
		goto d
	}
	R = g
	goto e
aa:
	am = -1
	goto ab
ac:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a4 != 5 {
		goto ae
	}
	an = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = Fn15170(m, l0, b+8, a5, an)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	if ao == 0 {
		Q = an
		goto d
	}
	goto ad
ae:
	Q = 0
	goto d
}
func Fn19642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, Y, Z, aa, ab, G, ac, ad, i, c, d, ae, e, b, af, f int32
	var ag, g, ah, H, ai, aj, j, ak, al, am, an, I, ao, k, ap, aq int32
	var ar, as, J, at, au, l, av, aw, ax, ay, K, az, aA, n, aB, aC int32
	var aD, aE, L, aF, o, aG, aH, aI, aJ, N, aK, aL, p, aM, aN, aO int32
	var aP, O, aQ, aR, q, aS, aT, aU, aV, P, aW, r, aX, aY, aZ, a0 int32
	var Q, a1, a2, s, a3, a4, a5, a6, R, a7, a8, t, a9, ba, bb, bc int32
	var E, bd, u, be, bf, bg, bh, F, bi, bj, bk, bl, v, w, x, bm int32
	var y, h, bn, z, bo, A, bp, S, bq, br, B, bs, bt, bu, bv, T int32
	var bw, C, bx, by, bz, bA, U, bB, bC, D, bD, bE, bF, bG, V, W int32
	X = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = base.I32_rotl(G+ac, ad)
	c = 255
	d = 2
	ae = *(*int32)(unsafe.Add(a, uint32(i&c<<(uint(d)%32))+uint32(_consts[78])))
	e = 6
	b = 1020
	af = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(e)%32))&b)+uint32(_consts[79])))
	f = 22
	ag = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(f)%32))&b)+uint32(_consts[80])))
	g = 14
	ah = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(g)%32))&b)+uint32(_consts[81])))
	H = ab ^ (ae ^ af - ag + ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = base.I32_rotl(H^ai, aj)
	ak = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(g)%32))&b)+uint32(_consts[81])))
	al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(f)%32))&b)+uint32(_consts[80])))
	am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(e)%32))&b)+uint32(_consts[79])))
	an = *(*int32)(unsafe.Add(a, uint32(j&c<<(uint(d)%32))+uint32(_consts[78])))
	I = ak ^ (al + (am - an)) ^ G
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = base.I32_rotl(aa-I, ao)
	ap = *(*int32)(unsafe.Add(a, uint32(k&c<<(uint(d)%32))+uint32(_consts[78])))
	aq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(e)%32))&b)+uint32(_consts[79])))
	ar = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(f)%32))&b)+uint32(_consts[80])))
	as = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(g)%32))&b)+uint32(_consts[81])))
	J = ap + aq ^ ar - as ^ H
	at = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	l = base.I32_rotl(J+at, au)
	av = *(*int32)(unsafe.Add(a, uint32(l&c<<(uint(d)%32))+uint32(_consts[78])))
	aw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(e)%32))&b)+uint32(_consts[79])))
	ax = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(f)%32))&b)+uint32(_consts[80])))
	ay = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(g)%32))&b)+uint32(_consts[81])))
	K = av ^ aw - ax + ay ^ I
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	n = base.I32_rotl(K^az, aA)
	aB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(g)%32))&b)+uint32(_consts[81])))
	aC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(f)%32))&b)+uint32(_consts[80])))
	aD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(e)%32))&b)+uint32(_consts[79])))
	aE = *(*int32)(unsafe.Add(a, uint32(n&c<<(uint(d)%32))+uint32(_consts[78])))
	L = aB ^ (aC + (aD - aE)) ^ J
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	o = base.I32_rotl(Z-L, aF)
	aG = *(*int32)(unsafe.Add(a, uint32(o&c<<(uint(d)%32))+uint32(_consts[78])))
	aH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(e)%32))&b)+uint32(_consts[79])))
	aI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(f)%32))&b)+uint32(_consts[80])))
	aJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(g)%32))&b)+uint32(_consts[81])))
	N = aG + aH ^ aI - aJ ^ K
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	p = base.I32_rotl(N+aK, aL)
	aM = *(*int32)(unsafe.Add(a, uint32(p&c<<(uint(d)%32))+uint32(_consts[78])))
	aN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(e)%32))&b)+uint32(_consts[79])))
	aO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(f)%32))&b)+uint32(_consts[80])))
	aP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(g)%32))&b)+uint32(_consts[81])))
	O = aM ^ aN - aO + aP ^ L
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	q = base.I32_rotl(O^aQ, aR)
	aS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(g)%32))&b)+uint32(_consts[81])))
	aT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(f)%32))&b)+uint32(_consts[80])))
	aU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(e)%32))&b)+uint32(_consts[79])))
	aV = *(*int32)(unsafe.Add(a, uint32(q&c<<(uint(d)%32))+uint32(_consts[78])))
	P = aS ^ (aT + (aU - aV)) ^ N
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	r = base.I32_rotl(Y-P, aW)
	aX = *(*int32)(unsafe.Add(a, uint32(r&c<<(uint(d)%32))+uint32(_consts[78])))
	aY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(e)%32))&b)+uint32(_consts[79])))
	aZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(f)%32))&b)+uint32(_consts[80])))
	a0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(g)%32))&b)+uint32(_consts[81])))
	Q = aX + aY ^ aZ - a0 ^ O
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	s = base.I32_rotl(Q+a1, a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(s&c<<(uint(d)%32))+uint32(_consts[78])))
	a4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(e)%32))&b)+uint32(_consts[79])))
	a5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[80])))
	a6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(g)%32))&b)+uint32(_consts[81])))
	R = a3 ^ a4 - a5 + a6 ^ P
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	t = base.I32_rotl(R^a7, a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(g)%32))&b)+uint32(_consts[81])))
	ba = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[80])))
	bb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(e)%32))&b)+uint32(_consts[79])))
	bc = *(*int32)(unsafe.Add(a, uint32(t&c<<(uint(d)%32))+uint32(_consts[78])))
	E = a9 ^ (ba + (bb - bc)) ^ Q
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	u = base.I32_rotl(X-E, bd)
	be = *(*int32)(unsafe.Add(a, uint32(u&c<<(uint(d)%32))+uint32(_consts[78])))
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(e)%32))&b)+uint32(_consts[79])))
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[80])))
	bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[81])))
	F = be + bf ^ bg - bh ^ R
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if bi != 0 {
		V = E
		W = F
	} else {
		bj = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		bk = *(*int32)(unsafe.Add(a, uint32(l1)+96))
		bl = *(*int32)(unsafe.Add(a, uint32(l1)+100))
		v = base.I32_rotl(bk+F, bl)
		w = 255
		x = 2
		bm = *(*int32)(unsafe.Add(a, uint32(v&w<<(uint(x)%32))+uint32(_consts[78])))
		y = 6
		h = 1020
		bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(y)%32))&h)+uint32(_consts[79])))
		z = 22
		bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(z)%32))&h)+uint32(_consts[80])))
		A = 14
		bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(A)%32))&h)+uint32(_consts[81])))
		S = bm ^ bn - bo + bp ^ E
		bq = *(*int32)(unsafe.Add(a, uint32(l1)+104))
		br = *(*int32)(unsafe.Add(a, uint32(l1)+108))
		B = base.I32_rotl(S^bq, br)
		bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(A)%32))&h)+uint32(_consts[81])))
		bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(z)%32))&h)+uint32(_consts[80])))
		bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(y)%32))&h)+uint32(_consts[79])))
		bv = *(*int32)(unsafe.Add(a, uint32(B&w<<(uint(x)%32))+uint32(_consts[78])))
		T = bs ^ (bt + (bu - bv)) ^ F
		bw = *(*int32)(unsafe.Add(a, uint32(l1)+116))
		C = base.I32_rotl(bj-T, bw)
		bx = *(*int32)(unsafe.Add(a, uint32(C&w<<(uint(x)%32))+uint32(_consts[78])))
		by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(y)%32))&h)+uint32(_consts[79])))
		bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(z)%32))&h)+uint32(_consts[80])))
		bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(A)%32))&h)+uint32(_consts[81])))
		U = bx + by ^ bz - bA ^ S
		bB = *(*int32)(unsafe.Add(a, uint32(l1)+120))
		bC = *(*int32)(unsafe.Add(a, uint32(l1)+124))
		D = base.I32_rotl(U+bB, bC)
		bD = *(*int32)(unsafe.Add(a, uint32(D&w<<(uint(x)%32))+uint32(_consts[78])))
		bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(y)%32))&h)+uint32(_consts[79])))
		bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(z)%32))&h)+uint32(_consts[80])))
		bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(A)%32))&h)+uint32(_consts[81])))
		V = U
		W = bD ^ bE - bF + bG ^ T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	return
}
func Fn19643(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, G, X, Y, Z, aa, ab, ac, i, j, k, ad, l, c, ae, n int32
	var af, o, ag, H, ah, p, ai, aj, ak, al, I, am, an, q, ao, ap int32
	var aq, ar, J, as, at, r, au, av, aw, ax, F, K, ay, az, aA, aB int32
	var aC, s, d, e, aD, f, b, aE, g, aF, h, aG, L, aH, aI, t int32
	var aJ, aK, aL, aM, N, aN, aO, u, aP, aQ, aR, aS, O, aT, v, aU int32
	var aV, aW, aX, P, aY, aZ, w, a0, a1, a2, a3, Q, a4, a5, x, a6 int32
	var a7, a8, a9, R, ba, y, bb, bc, bd, be, S, bf, bg, z, bh, bi int32
	var bj, bk, T, bl, bm, A, bn, bo, bp, bq, U, br, B, bs, bt, bu int32
	var bv, V, bw, bx, C, by, bz, bA, bB, W, D, bC, bD, bE, bF int32
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if Z == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		ab = *(*int32)(unsafe.Add(a, uint32(l1)+120))
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+124))
		i = base.I32_rotl(ab+E, ac)
		j = 255
		k = 2
		ad = *(*int32)(unsafe.Add(a, uint32(i&j<<(uint(k)%32))+uint32(_consts[78])))
		l = 6
		c = 1020
		ae = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(l)%32))&c)+uint32(_consts[79])))
		n = 22
		af = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(n)%32))&c)+uint32(_consts[80])))
		o = 14
		ag = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(o)%32))&c)+uint32(_consts[81])))
		H = ad ^ ae - af + ag ^ G
		ah = *(*int32)(unsafe.Add(a, uint32(l1)+116))
		p = base.I32_rotl(aa-H, ah)
		ai = *(*int32)(unsafe.Add(a, uint32(p&j<<(uint(k)%32))+uint32(_consts[78])))
		aj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(l)%32))&c)+uint32(_consts[79])))
		ak = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(n)%32))&c)+uint32(_consts[80])))
		al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(o)%32))&c)+uint32(_consts[81])))
		I = ai + aj ^ ak - al ^ E
		am = *(*int32)(unsafe.Add(a, uint32(l1)+104))
		an = *(*int32)(unsafe.Add(a, uint32(l1)+108))
		q = base.I32_rotl(I^am, an)
		ao = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(o)%32))&c)+uint32(_consts[81])))
		ap = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(n)%32))&c)+uint32(_consts[80])))
		aq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(l)%32))&c)+uint32(_consts[79])))
		ar = *(*int32)(unsafe.Add(a, uint32(q&j<<(uint(k)%32))+uint32(_consts[78])))
		J = ao ^ (ap + (aq - ar)) ^ H
		as = *(*int32)(unsafe.Add(a, uint32(l1)+96))
		at = *(*int32)(unsafe.Add(a, uint32(l1)+100))
		r = base.I32_rotl(J+as, at)
		au = *(*int32)(unsafe.Add(a, uint32(r&j<<(uint(k)%32))+uint32(_consts[78])))
		av = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(l)%32))&c)+uint32(_consts[79])))
		aw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(n)%32))&c)+uint32(_consts[80])))
		ax = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(o)%32))&c)+uint32(_consts[81])))
		F = au ^ av - aw + ax ^ I
		K = J
	} else {
		F = E
		K = G
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	s = base.I32_rotl(aB-F, aC)
	d = 255
	e = 2
	aD = *(*int32)(unsafe.Add(a, uint32(s&d<<(uint(e)%32))+uint32(_consts[78])))
	f = 6
	b = 1020
	aE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[79])))
	g = 22
	aF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(g)%32))&b)+uint32(_consts[80])))
	h = 14
	aG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(h)%32))&b)+uint32(_consts[81])))
	L = aD + aE ^ aF - aG ^ K
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	t = base.I32_rotl(L^aH, aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(h)%32))&b)+uint32(_consts[81])))
	aK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(g)%32))&b)+uint32(_consts[80])))
	aL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[79])))
	aM = *(*int32)(unsafe.Add(a, uint32(t&d<<(uint(e)%32))+uint32(_consts[78])))
	N = aJ ^ (aK + (aL - aM)) ^ F
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	u = base.I32_rotl(N+aN, aO)
	aP = *(*int32)(unsafe.Add(a, uint32(u&d<<(uint(e)%32))+uint32(_consts[78])))
	aQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[79])))
	aR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[80])))
	aS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(h)%32))&b)+uint32(_consts[81])))
	O = aP ^ aQ - aR + aS ^ L
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	v = base.I32_rotl(aA-O, aT)
	aU = *(*int32)(unsafe.Add(a, uint32(v&d<<(uint(e)%32))+uint32(_consts[78])))
	aV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(f)%32))&b)+uint32(_consts[79])))
	aW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(g)%32))&b)+uint32(_consts[80])))
	aX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(h)%32))&b)+uint32(_consts[81])))
	P = aU + aV ^ aW - aX ^ N
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	w = base.I32_rotl(P^aY, aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(h)%32))&b)+uint32(_consts[81])))
	a1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(g)%32))&b)+uint32(_consts[80])))
	a2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(f)%32))&b)+uint32(_consts[79])))
	a3 = *(*int32)(unsafe.Add(a, uint32(w&d<<(uint(e)%32))+uint32(_consts[78])))
	Q = a0 ^ (a1 + (a2 - a3)) ^ O
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	x = base.I32_rotl(Q+a4, a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(x&d<<(uint(e)%32))+uint32(_consts[78])))
	a7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(f)%32))&b)+uint32(_consts[79])))
	a8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(g)%32))&b)+uint32(_consts[80])))
	a9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(h)%32))&b)+uint32(_consts[81])))
	R = a6 ^ a7 - a8 + a9 ^ P
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	y = base.I32_rotl(az-R, ba)
	bb = *(*int32)(unsafe.Add(a, uint32(y&d<<(uint(e)%32))+uint32(_consts[78])))
	bc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(f)%32))&b)+uint32(_consts[79])))
	bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(g)%32))&b)+uint32(_consts[80])))
	be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(h)%32))&b)+uint32(_consts[81])))
	S = bb + bc ^ bd - be ^ Q
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = base.I32_rotl(S^bf, bg)
	bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(h)%32))&b)+uint32(_consts[81])))
	bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(g)%32))&b)+uint32(_consts[80])))
	bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(f)%32))&b)+uint32(_consts[79])))
	bk = *(*int32)(unsafe.Add(a, uint32(z&d<<(uint(e)%32))+uint32(_consts[78])))
	T = bh ^ (bi + (bj - bk)) ^ R
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	A = base.I32_rotl(T+bl, bm)
	bn = *(*int32)(unsafe.Add(a, uint32(A&d<<(uint(e)%32))+uint32(_consts[78])))
	bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(f)%32))&b)+uint32(_consts[79])))
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(g)%32))&b)+uint32(_consts[80])))
	bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(h)%32))&b)+uint32(_consts[81])))
	U = bn ^ bo - bp + bq ^ S
	br = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	B = base.I32_rotl(ay-U, br)
	bs = *(*int32)(unsafe.Add(a, uint32(B&d<<(uint(e)%32))+uint32(_consts[78])))
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(f)%32))&b)+uint32(_consts[79])))
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(g)%32))&b)+uint32(_consts[80])))
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(h)%32))&b)+uint32(_consts[81])))
	V = bs + bt ^ bu - bv ^ T
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = base.I32_rotl(V^bw, bx)
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(h)%32))&b)+uint32(_consts[81])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(g)%32))&b)+uint32(_consts[80])))
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(f)%32))&b)+uint32(_consts[79])))
	bB = *(*int32)(unsafe.Add(a, uint32(C&d<<(uint(e)%32))+uint32(_consts[78])))
	W = by ^ (bz + (bA - bB)) ^ U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	D = base.I32_rotl(W+Y, X)
	bC = *(*int32)(unsafe.Add(a, uint32(D&d<<(uint(e)%32))+uint32(_consts[78])))
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(f)%32))&b)+uint32(_consts[79])))
	bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(g)%32))&b)+uint32(_consts[80])))
	bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(h)%32))&b)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bC ^ bD - bE + bF ^ V
	return
}
func Fn20177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aH, c, h, N, r, aI, aJ, O, aK, z, aL, aM, aN, P, aO, Q int32
	var R, b, aP, A, aQ, S, aR, k, i, B, T, U, aS, V, W, X int32
	var Y, Z, aa, C, ab, aT, ac, aU, D, ad, E, ae, aV, af, ag, ah int32
	var F, ai, aW, aj, ak, G, al, am, v, w, an, aX, aY, aZ, a0, ao int32
	var ap, H, a1, aq, a2, ar, a3, a4, as, a5, a6, a7, l, a8, s, x int32
	var a9, ba, d, bb, bc, t, bd, at, n, I, be, J, bf, g, o, au int32
	var av, aw, bg, ax, bh, bi, ay, bj, az, bk, bl, bm, aA, bn, bo, bp int32
	var f, y, aB, bq, j, K, br, bs, bt, bu, p, q, L, aC, bv, bw int32
	var bx, by, bz, e int32
	var bA, bB, bC, bD, aD, u, bE, aE, bF, bG, aF, bH, bI, bJ, aG, bK int64
	var bL int64
	aH = m.G0
	c = aH - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if l3 != 0 {
		goto m
	}
	N = 72
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	O = m.T0[aJ].(func(*base.Module, int32, int32, int32, int64) int32)(m, r, c+12, 4, bA)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if O != 0 {
		e = O
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	P = m.T0[aN].(func(*base.Module, int32, int32, int32, int64) int32)(m, r, h, aL, bB+4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if P != 0 {
		e = P
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	bD = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	aD = bC + (bD + base.I64_extend_i32_u(l3<<2+4))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aD
	Q = 101
	R = 8
	b = int32(uint32((z^base.I32_rotr(z, int32(16)))&-16711936)>>(uint(R)%32)) ^ base.I32_rotr(z, R)
	if b == 0 {
		e = Q
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if b == aP {
		e = Q
		goto a
	}
	A = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aQ) < uint32(b) {
		e = A
		goto a
	}
	if l2 == 0 {
		goto c
	}
	S = b - 1
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(aR) <= uint32(S) {
		goto c
	}
	k = l2
	i = S
o:
	B = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if B != 0 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 4001 <= uint32(aS) {
		goto q
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(k+int32(uint32(i)>>3))+12)))
	if int32(uint32(aT)>>(uint(i&7)%32))&1 != 0 {
		e = A
		goto a
	}
c:
	if l3 == 0 {
		goto h
	}
	ac = Fn20178(m, r, aD-4, c+4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if ac != 0 {
		e = ac
		goto a
	}
	if l4 != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	E = ad - 200
	if E <= 0 {
		H = D
		goto i
	}
	ae = ad - 201
	aV = base.I32_div_u_s(ae, int32(200))
	af = (aV + 1) & 3
	if af != 0 {
		goto r
	}
	G = D
	al = E
s:
	if uint32(ae) < 600 {
		H = G
		goto i
	}
	am = G
	v = al - 600
t:
	w = v + h
	an = 600
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(w+an))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w+400))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(w+200))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ao = am + aX + aY + aZ + a0
	ap = 800
	if ap < v+an {
		am = ao
		v = v - ap
		goto t
	}
	H = ao
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H != a1 {
		e = 101
		goto a
	}
h:
	if l2 != 0 {
		goto u
	}
v:
	if b != 1 {
		goto j
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+150)))
	if ar == a3 {
		goto j
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+150)) = uint16(ar)
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if a4 == 0 {
		goto w
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	if l3 != 0 {
		J = I
		goto k
	}
	g = I
	o = 1
d:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 0 {
		goto g
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if uint32(aw) <= 3 {
		goto x
	}
	if o == 0 {
		goto g
	}
y:
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	bg = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = m.T0[bg].(func(*base.Module, int32, int32, int32, int64) int32)(m, au, h, base.I32_wrap_i64(aG), aG*base.I64_extend_i32_u(b-1))
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(bi) < uint32(b) {
		goto z
	}
A:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ay == 0 {
		p = g
		q = ax
		goto e
	}
	Fn20179(m, ay, b, h)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	p = g
	q = ax
e:
	if p == 0 {
		e = q
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if aC != 0 {
		goto B
	}
C:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	m.T0[bw].(func(*base.Module, int32))(m, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if b == 1 {
		goto D
	}
E:
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn19910(m, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	e = q
a:
	m.G0 = c + 16
	return e
m:
	N = 68
	goto n
b:
	return 0
p:
	T = base.I32_div_u_s(i, B)
	U = *(*int32)(unsafe.Add(a, uint32(k+T<<2)+12))
	if U != 0 {
		k = U
		i = i - T*B
		goto o
	}
	goto c
q:
	V = k + 12
	W = base.I32_rem_u_s(i, int32(125))
	X = *(*int32)(unsafe.Add(a, uint32(V+W<<2)))
	if X == 0 {
		goto c
	}
	Y = X
	Z = W
F:
	if Y == i+1 {
		e = A
		goto a
	}
	aa = Z + 1
	if aa != 125 {
		goto G
	}
	C = 0
H:
	ab = *(*int32)(unsafe.Add(a, uint32(V+C<<2)))
	if ab != 0 {
		Y = ab
		Z = C
		goto F
	}
	goto c
G:
	C = aa
	goto H
r:
	ag = af
	ah = D
	F = E
I:
	ai = F - 200
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(F+h))))
	aj = ah + aW
	ak = ag - 1
	if ak != 0 {
		ag = ak
		ah = aj
		F = ai
		goto I
	}
	G = aj
	al = ai
	goto s
u:
	aq = Fn20120(m, l2, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if aq != 0 {
		e = aq
		goto a
	}
	goto v
k:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bf != 0 {
		g = J
		o = 1
		goto d
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	g = J
	o = base.B2i32(bI <= bJ)
	goto d
J:
	if n == 0 {
		goto K
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	g = n
	o = base.B2i32(be&8 == 0)
	goto d
w:
	as = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = *(*int32)(unsafe.Add(a, _consts[82]))
	l = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, a6, b, as)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if l != 0 {
		goto L
	}
	at = as
M:
	n = at
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	if l3 == 0 {
		goto J
	}
	J = n
	goto k
L:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a9 != 0 {
		bG = *(*int64)(unsafe.Add(a, uint32(s)+16))
		aF = 1
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = bG + aF
		bH = *(*int64)(unsafe.Add(a, uint32(x)+32))
		*(*int64)(unsafe.Add(a, uint32(x)+32)) = bH + aF
		at = x
		goto M
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = ba
O:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 48
	bc = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bb
	t = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if bd == 0 {
		d = t
		goto O
	}
	bE = *(*int64)(unsafe.Add(a, uint32(s)+16))
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bE + aE
	bF = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = bF + aE
	n = t
	goto N
K:
	g = 0
	o = 1
	goto d
g:
	az = 0
	if l3 != 0 {
		p = g
		q = az
		goto e
	}
	if g != 0 {
		p = g
		q = az
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	bl = bk | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	aA = m.T0[bm].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, c+8, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	bp = bo & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(bp)
	if aA != 0 {
		e = aA
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(f)+28)))
	if y&17 == 0 {
		goto f
	}
	aB = y & 65519
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aB)
	if y&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	bq = aB ^ 3
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(bq)
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = K
	if K != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	br = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if br == 0 {
		goto l
	}
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+41)) = uint8(bs)
l:
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	if y&8 != 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bt != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
f:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = bu
	q = 0
	goto e
x:
	if base.B2i32(aw == 0)&o != 0 {
		goto y
	}
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b
	goto A
P:
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = f
	goto l
B:
	base.MemoryCopy(m, L, h, aC)
	goto C
D:
	bK = *(*int64)(unsafe.Add(a, uint32(L)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = bL
	goto E
}
func Fn20382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cZ, g, aT, c0, c1, ar, U, c2, c3, aU, aV, af, V, as, at, au int32
	var s, c4, h, y, aW, W, b, aX, aY, aZ, a0, c5, a1, a2, c6, c7 int32
	var a3, a4, c8, c9, da, db, a5, a6, dc, a7, dd, a8, de, a9, df, ba int32
	var dg, dh, di, dj, G, H, dk, bb, bc, i, dl, z, bd, av, dm, ag int32
	var dn, ah, ai, aw, A, B, I, be, do, ax, ay, J, K, aj, dp, az int32
	var t, ak, dq, bf, aA, aB, aC, bg, bh, bi, X, aD, dr, ds, bj, bk int32
	var al, aE, aF, aG, dt, du, bl, am, dv, dw, dx, bm, dy, dz, bn, dA int32
	var dB, dC, dD, dE, an, dF, dG, dH, dI, aH, u, j, C, bo, Y, c int32
	var bp, bq, br, bs, dJ, bt, bu, dK, dL, bv, bw, dM, dN, dO, dP, bx int32
	var by, dQ, bz, dR, bA, dS, bB, dT, bC, dU, dV, dW, dX, L, N, dY int32
	var bD, bE, k, dZ, bF, d0, bG, d1, aI, d2, d3, d4, d5, aJ, d6, d7 int32
	var d8, d9, aK, v, l, D, bH, Z, d, bI, bJ, bK, bL, ea, bM, bN int32
	var eb, ec, bO, bP, ed, ee, ef, eg, bQ, bR, eh, bS, ei, bT, ej, bU int32
	var ek, bV, el, em, en, eo, O, P, ep, bW, bX, n, eq, bY, er, bZ int32
	var es, b0, et, eu, ev, ew, ex, aL, w, o, E, b1, aa, e, b2, b3 int32
	var b4, b5, ey, b6, b7, ez, eA, b8, b9, eB, eC, eD, eE, ca, cb, eF int32
	var cc, eG, cd, eH, ce, eI, cf, eJ, eK, eL, eM, Q, R, eN, cg, ch int32
	var p, eO, ci, eP, cj, eQ, aM, eR, eS, eT, ao, eU, eV, eW, ck, eX int32
	var eY, cl, ap, eZ, e0, e1, e2, e3, e4, e5, ab, e6, e7, cm, cn, aq int32
	var ac, aN, aO, aP, x, e8, q, F, co, ad, f, cp, cq, cr, cs, e9 int32
	var ct, cu, fa, fb, cv, cw, fc, fd, fe, ff, cx, cy, fg, cz, fh, cA int32
	var fi, cB, fj, cC, fk, fl, fm, fn, S, T, fo, cD, cE, r, fp, ae int32
	var fq, fr, cF, fs, ft, fu, cG, fv, fw, fx, fy int32
	var cH, cI, aQ, cJ, aR, cK, aS, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, fz, cX, cY int64
	cZ = m.G0
	g = cZ - 16
	m.G0 = g
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8:
		goto F
	default:
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn19995(m, l1, fw, fx, 1, 0)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto b
	}
a:
	m.G0 = g + 16
	return 0
F:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if cF == 0 {
		goto G
	}
	cG = -1
	Fn19995(m, l1, cF, cG, 1, cG)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto b
	}
	goto a
E:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e6 != 0 {
		ae = ab
		goto h
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if e7 == 0 {
		ae = ab
		goto h
	}
	if uint32(ab) < 2 {
		ae = ab
		goto h
	}
	cm = 1
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aq = l0 + 168
	ac = ab - cm
H:
	aN = cn + ac
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if base.B2i32(aO != 91)&base.B2i32(aO != 46) != 0 {
		goto q
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(aP)
	x = Fn20376(m, aq, aP, cn+cm, aP)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(aO)
	if 4294967290 < uint32(x) {
		goto q
	}
	q = g + 8
	F = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if uint32(F) <= uint32(x) {
		goto I
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aq)))
	f = ad + x
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	cq = int32(uint32(cp) >> 4)
	if uint32(cp) <= 191 {
		S = cq
		T = 1
		goto i
	}
	switch cq - 12 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
	}
	cx = x + 8
	if uint32(F) <= uint32(cx) {
		goto M
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if fg != 0 {
		goto N
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if fh != 0 {
		goto O
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	if fi != 0 {
		goto P
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if fj != 0 {
		goto Q
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cx+ad))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	S = fk | (fl<<16 | fm<<24 | fn<<8)
	T = 9
i:
	cY = base.I64_extend_i32_u(T) + (base.I64_extend_i32_u(S) + base.I64_extend_i32_u(x))
	if uint64(base.I64_extend_i32_u(F)) < uint64(cY) {
		goto R
	}
S:
	cD = S
	cE = T
T:
	*(*int32)(unsafe.Add(a, uint32(q))) = cD
	r = cE
c:
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r+x == fp {
		ae = ac
		goto h
	}
q:
	if 2 <= uint32(ac) {
		ac = ac - 1
		goto H
	}
	ae = 1
h:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn20004(m, l1, fq, base.I64_extend_i32_u(ae), -1, 1)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto b
	}
	goto a
D:
	cW = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e2 != 0 {
		goto U
	}
	cX = cW
V:
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn20004(m, l1, e4, cX, -1, 1)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cW
	goto a
C:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ck == 0 {
		goto a
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if eX == 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cl = 24
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(eY+ck*cl-cl))))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+17)))
	if eZ&144 != 0 {
		goto W
	}
	e1 = 4
	*(*uint16)(unsafe.Add(a, uint32(ap)+16)) = uint16(e1)
	*(*int64)(unsafe.Add(a, uint32(ap))) = cV
	goto a
B:
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+17)))
	if eU&144 != 0 {
		goto X
	}
	eW = 4
	*(*uint16)(unsafe.Add(a, uint32(ao)+16)) = uint16(eW)
	*(*int64)(unsafe.Add(a, uint32(ao))) = cU
	goto a
A:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if ex == 12 {
		goto Y
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = eQ
Z:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aM+eR))))
	if 10 < uint32(eS&15) {
		goto a
	}
	Fn20383(m, l0+168, aM, l1, 1)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto b
	}
	goto a
z:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if d9 == 12 {
		goto aa
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b0 = es
ab:
	et = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(b0+et))))
	ev = *(*int32)(unsafe.Add(a, uint32(eu&15<<2)+uint32(_consts[83])))
	Fn19995(m, l1, ev, -1, 1, 0)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto b
	}
	goto a
y:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if dI == 12 {
		goto ac
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = d1
ad:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	Fn20383(m, l0+168, aI, l1, d2)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+aI))))
	if uint32(d5&15) < 11 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	d6 = 74
	*(*uint8)(unsafe.Add(a, uint32(aJ)+19)) = uint8(d6)
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+16)))
	d8 = d7 | 2048
	*(*uint16)(unsafe.Add(a, uint32(aJ)+16)) = uint16(d8)
	goto a
x:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aT == 0 {
		goto ae
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if dB == 12 {
		goto af
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cQ = *(*int64)(unsafe.Add(a, uint32(dE+aT*24-8)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(an)+17)))
	if dF&144 != 0 {
		goto ag
	}
	dH = 4
	*(*uint16)(unsafe.Add(a, uint32(an)+16)) = uint16(dH)
	*(*int64)(unsafe.Add(a, uint32(an))) = cQ
	goto a
ae:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c0 == 1 {
		goto a
	}
	c1 = m.G0
	ar = c1 - 16
	m.G0 = ar
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c2 != 0 {
		z = U
		goto j
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if c3 == 0 {
		z = U
		goto j
	}
	if uint32(U) < 2 {
		z = U
		goto j
	}
	aU = 1
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	af = l0 + 168
	V = U - aU
ah:
	as = aV + V
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if base.B2i32(at != 91)&base.B2i32(at != 46) != 0 {
		goto r
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(au)
	s = Fn20376(m, af, au, aV+aU, au)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(at)
	if 4294967290 < uint32(s) {
		goto r
	}
	h = ar + 12
	y = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if uint32(y) <= uint32(s) {
		goto ai
	}
	W = *(*int32)(unsafe.Add(a, uint32(af)))
	b = W + s
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aY = int32(uint32(aX) >> 4)
	if uint32(aX) <= 191 {
		G = aY
		H = 1
		goto k
	}
	switch aY - 12 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
	a5 = s + 8
	if uint32(y) <= uint32(a5) {
		goto am
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if dc != 0 {
		goto an
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if dd != 0 {
		goto ao
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if de != 0 {
		goto ap
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if df != 0 {
		goto aq
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(a5+W))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	G = dg | (dh<<16 | di<<24 | dj<<8)
	H = 9
k:
	cH = base.I64_extend_i32_u(H) + (base.I64_extend_i32_u(G) + base.I64_extend_i32_u(s))
	if uint64(base.I64_extend_i32_u(y)) < uint64(cH) {
		goto ar
	}
as:
	bb = G
	bc = H
at:
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	i = bc
d:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i+s == dl {
		z = V
		goto j
	}
r:
	if 2 <= uint32(V) {
		V = V - 1
		goto ah
	}
	z = 1
j:
	m.G0 = ar + 16
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bd == z {
		goto a
	}
	av = bd - z
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ag = dm + z
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dn == 91 {
		goto au
	}
	bm = ag + 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if dy == 34 {
		goto av
	}
	bn = 1
	Fn19995(m, l1, bm, av-bn, bn, -1)
	a = m.M
	dA = m.ExcPending
	if dA == 0 {
		goto a
	}
b:
	return 0
ai:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	i = aW
	goto d
al:
	a3 = s + 4
	if uint32(y) <= uint32(a3) {
		goto aw
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+W))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	G = c8 | (c9<<16 | da<<24 | db<<8)
	H = 5
	goto k
ak:
	a1 = s + 2
	if uint32(y) <= uint32(a1) {
		goto ax
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+W))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	G = c6 | c7<<8
	H = 3
	goto k
aj:
	aZ = s + 1
	if !(uint32(y) <= uint32(aZ)) {
		c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+W))))
		G = c5
		H = 2
		goto k
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	i = a0
	goto d
ax:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	i = a2
	goto d
aw:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	i = a4
	goto d
am:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	i = a6
	goto d
an:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	i = a7
	goto d
ao:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	i = a8
	goto d
ap:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	i = a9
	goto d
aq:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	i = ba
	goto d
ar:
	dk = *(*int32)(unsafe.Add(a, uint32(af)+40))
	if uint64(base.I64_extend_i32_u(y-dk)) < uint64(cH) {
		bb = 0
		bc = 0
		goto at
	}
	goto as
au:
	ah = 1
	ai = ag + ah
	aw = g + 8
	cI = 0
	A = 1
	B = ai + (av - ah)
	if uint32(B) <= uint32(ai) {
		J = ai
		K = ah
		goto s
	}
	I = ai
ay:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[84]))))
	if do&1 != 0 {
		goto az
	}
	switch be - 43 {
	case 0:
		goto aA
	default:
		ay = I
	case 2:
		goto aB
	}
t:
	J = ay
	K = ah
s:
	if uint32(B) <= uint32(J) {
		t = J
		goto u
	}
	aj = J
aC:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dp != 48 {
		t = aj
		goto u
	}
	az = aj + A
	if uint32(az) < uint32(B) {
		aj = az
		goto aC
	}
	t = az
u:
	if uint32(B) <= uint32(t) {
		goto aD
	}
	ak = 0
	aQ = cI
aE:
	dq = int32(*(*int8)(unsafe.Add(a, uint32(ak+t))))
	bf = dq - 48
	if 9 < uint32(bf) {
		aB = ak
		aR = aQ
		aC = 0
		goto aF
	}
	cJ = base.I64_extend_i32_u(bf) + aQ*10
	aA = ak + A
	if uint32(t+aA) < uint32(B) {
		ak = aA
		aQ = cJ
		goto aE
	}
	aB = aA
	aR = cJ
	aC = 1
aF:
	if 0 <= aR {
		bg = aC
		bh = aB
		aS = aR
		goto v
	}
	if K != 0 {
		goto aG
	}
	cK = int64(-9223372036854775807 - 1)
aH:
	bi = aC
	X = aB
	cM = cK
aI:
	*(*int64)(unsafe.Add(a, uint32(aw))) = cM
	if X != 0 {
		goto w
	}
	if J != t {
		goto w
	}
o:
	bk = 19
	if uint32(X) < uint32(bk) {
		goto p
	}
	if uint32(bk) < uint32(X) {
		goto aJ
	}
	al = 0
	aE = t
aK:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[85]))))
	dt = base.B2i32(aF != aG)
	if dt == 0 {
		goto aL
	}
aM:
	if aF != aG {
		goto aN
	}
	du = int32(*(*int8)(unsafe.Add(a, uint32(t+18))))
	bl = du - 56
aO:
	if bl < 0 {
		goto p
	}
	if K != 0 {
		goto aP
	}
	cN = int64(-9223372036854775807 - 1)
aQ:
	*(*int64)(unsafe.Add(a, uint32(aw))) = cN
p:
	cP = *(*int64)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(am)+17)))
	if dv&144 != 0 {
		goto aR
	}
	dx = 4
	*(*uint16)(unsafe.Add(a, uint32(am)+16)) = uint16(dx)
	*(*int64)(unsafe.Add(a, uint32(am))) = cP
	goto a
az:
	ax = I + A
	if uint32(ax) < uint32(B) {
		I = ax
		goto ay
	}
	ay = ax
	goto t
aA:
	ay = I + A
	goto t
aB:
	J = I + A
	K = 0
	goto s
v:
	if K != 0 {
		goto aS
	}
	cL = 0 - aS
aT:
	bi = bg
	X = bh
	cM = cL
	goto aI
aD:
	bg = 1
	bh = 0
	aS = cI
	goto v
aG:
	cK = 9223372036854775807
	goto aH
aS:
	cL = aS
	goto aT
w:
	if bi != 0 {
		goto o
	}
	aD = X + t
aU:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[84]))))
	if ds&1 == 0 {
		goto o
	}
	bj = aD + A
	if uint32(bj) < uint32(B) {
		aD = bj
		goto aU
	}
	goto o
aJ:
	if K != 0 {
		goto aV
	}
	cO = int64(-9223372036854775807 - 1)
aW:
	*(*int64)(unsafe.Add(a, uint32(aw))) = cO
	goto p
aL:
	if uint32(al) < 17 {
		al = al + 1
		aE = aE + A
		goto aK
	}
	goto aM
aN:
	bl = (base.I32_extend8_s(aF) - base.I32_extend8_s(aG)) * 10
	goto aO
aP:
	cN = 9223372036854775807
	goto aQ
aV:
	cO = 9223372036854775807
	goto aW
aR:
	Fn19920(m, am, cP)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	goto a
av:
	Fn19995(m, l1, ag+2, av-3, 1, -1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	goto a
af:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn20383(m, l0+168, dC, l1, 1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto b
	}
	goto a
ag:
	Fn19920(m, an, cQ)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto b
	}
	goto a
ac:
	aH = l0 + 168
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = g + 8
	C = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if uint32(C) <= uint32(u) {
		goto aX
	}
	Y = *(*int32)(unsafe.Add(a, uint32(aH)))
	c = Y + u
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bq = int32(uint32(bp) >> 4)
	if uint32(bp) <= 191 {
		L = bq
		N = 1
		goto l
	}
	switch bq - 12 {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	default:
	}
	bx = u + 8
	if uint32(C) <= uint32(bx) {
		goto a1
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if dQ != 0 {
		goto a2
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if dR != 0 {
		goto a3
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if dS != 0 {
		goto a4
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if dT != 0 {
		goto a5
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bx+Y))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	L = dU | (dV<<16 | dW<<24 | dX<<8)
	N = 9
l:
	cR = base.I64_extend_i32_u(N) + (base.I64_extend_i32_u(L) + base.I64_extend_i32_u(u))
	if uint64(base.I64_extend_i32_u(C)) < uint64(cR) {
		goto a6
	}
a7:
	bD = L
	bE = N
a8:
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	k = bE
e:
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bF = k + u + dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if uint32(bF) < uint32(d0) {
		goto a9
	}
	bG = u
ba:
	aI = bG
	goto ad
aX:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	k = bo
	goto e
a0:
	bv = u + 4
	if uint32(C) <= uint32(bv) {
		goto bb
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bv+Y))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	L = dM | (dN<<16 | dO<<24 | dP<<8)
	N = 5
	goto l
aZ:
	bt = u + 2
	if uint32(C) <= uint32(bt) {
		goto bc
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bt+Y))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	L = dK | dL<<8
	N = 3
	goto l
aY:
	br = u + 1
	if !(uint32(C) <= uint32(br)) {
		dJ = int32(*(*uint8)(unsafe.Add(a, uint32(br+Y))))
		L = dJ
		N = 2
		goto l
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = bs
	k = bs
	goto e
bc:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	k = bu
	goto e
bb:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	k = bw
	goto e
a1:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	k = by
	goto e
a2:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	k = bz
	goto e
a3:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	k = bA
	goto e
a4:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	k = bB
	goto e
a5:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	k = bC
	goto e
a6:
	dY = *(*int32)(unsafe.Add(a, uint32(aH)+40))
	if uint64(base.I64_extend_i32_u(C-dY)) < uint64(cR) {
		bD = 0
		bE = 0
		goto a8
	}
	goto a7
a9:
	bG = bF
	goto ba
aa:
	aK = l0 + 168
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = g + 8
	D = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if uint32(D) <= uint32(v) {
		goto bd
	}
	Z = *(*int32)(unsafe.Add(a, uint32(aK)))
	d = Z + v
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bJ = int32(uint32(bI) >> 4)
	if uint32(bI) <= 191 {
		O = bJ
		P = 1
		goto m
	}
	switch bJ - 12 {
	case 0:
		goto be
	case 1:
		goto bf
	case 2:
		goto bg
	default:
	}
	bQ = v + 8
	if uint32(D) <= uint32(bQ) {
		goto bh
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if eh != 0 {
		goto bi
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if ei != 0 {
		goto bj
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if ej != 0 {
		goto bk
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if ek != 0 {
		goto bl
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+Z))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	O = el | (em<<16 | en<<24 | eo<<8)
	P = 9
m:
	cS = base.I64_extend_i32_u(P) + (base.I64_extend_i32_u(O) + base.I64_extend_i32_u(v))
	if uint64(base.I64_extend_i32_u(D)) < uint64(cS) {
		goto bm
	}
bn:
	bW = O
	bX = P
bo:
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	n = bX
f:
	eq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bY = n + v + eq
	er = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if uint32(bY) < uint32(er) {
		goto bp
	}
	bZ = v
bq:
	b0 = bZ
	goto ab
bd:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	n = bH
	goto f
bg:
	bO = v + 4
	if uint32(D) <= uint32(bO) {
		goto br
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bO+Z))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	O = ed | (ee<<16 | ef<<24 | eg<<8)
	P = 5
	goto m
bf:
	bM = v + 2
	if uint32(D) <= uint32(bM) {
		goto bs
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bM+Z))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	O = eb | ec<<8
	P = 3
	goto m
be:
	bK = v + 1
	if !(uint32(D) <= uint32(bK)) {
		ea = int32(*(*uint8)(unsafe.Add(a, uint32(bK+Z))))
		O = ea
		P = 2
		goto m
	}
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	n = bL
	goto f
bs:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	n = bN
	goto f
br:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	n = bP
	goto f
bh:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	n = bR
	goto f
bi:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	n = bS
	goto f
bj:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	n = bT
	goto f
bk:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = bU
	n = bU
	goto f
bl:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	n = bV
	goto f
bm:
	ep = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if uint64(base.I64_extend_i32_u(D-ep)) < uint64(cS) {
		bW = 0
		bX = 0
		goto bo
	}
	goto bn
bp:
	bZ = bY
	goto bq
Y:
	aL = l0 + 168
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = g + 8
	E = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if uint32(E) <= uint32(w) {
		goto bt
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aL)))
	e = aa + w
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	b3 = int32(uint32(b2) >> 4)
	if uint32(b2) <= 191 {
		Q = b3
		R = 1
		goto n
	}
	switch b3 - 12 {
	case 0:
		goto bu
	case 1:
		goto bv
	case 2:
		goto bw
	default:
	}
	ca = w + 8
	if uint32(E) <= uint32(ca) {
		goto bx
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if eF != 0 {
		goto by
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if eG != 0 {
		goto bz
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	if eH != 0 {
		goto bA
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if eI != 0 {
		goto bB
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(ca+aa))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	Q = eJ | (eK<<16 | eL<<24 | eM<<8)
	R = 9
n:
	cT = base.I64_extend_i32_u(R) + (base.I64_extend_i32_u(Q) + base.I64_extend_i32_u(w))
	if uint64(base.I64_extend_i32_u(E)) < uint64(cT) {
		goto bC
	}
bD:
	cg = Q
	ch = R
bE:
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	p = ch
g:
	eO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ci = p + w + eO
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if uint32(ci) < uint32(eP) {
		goto bF
	}
	cj = w
bG:
	aM = cj
	goto Z
bt:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = b1
	p = b1
	goto g
bw:
	b8 = w + 4
	if uint32(E) <= uint32(b8) {
		goto bH
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(b8+aa))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	Q = eB | (eC<<16 | eD<<24 | eE<<8)
	R = 5
	goto n
bv:
	b6 = w + 2
	if uint32(E) <= uint32(b6) {
		goto bI
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b6+aa))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	Q = ez | eA<<8
	R = 3
	goto n
bu:
	b4 = w + 1
	if !(uint32(E) <= uint32(b4)) {
		ey = int32(*(*uint8)(unsafe.Add(a, uint32(b4+aa))))
		Q = ey
		R = 2
		goto n
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = b5
	p = b5
	goto g
bI:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	p = b7
	goto g
bH:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	p = b9
	goto g
bx:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	p = cb
	goto g
by:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	p = cc
	goto g
bz:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = cd
	p = cd
	goto g
bA:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	p = ce
	goto g
bB:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = cf
	p = cf
	goto g
bC:
	eN = *(*int32)(unsafe.Add(a, uint32(aL)+40))
	if uint64(base.I64_extend_i32_u(E-eN)) < uint64(cT) {
		cg = 0
		ch = 0
		goto bE
	}
	goto bD
bF:
	cj = ci
	goto bG
X:
	Fn19920(m, ao, cU)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto b
	}
	goto a
W:
	Fn19920(m, ap, cV)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto b
	}
	goto a
U:
	Fn20380(m, l0)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto b
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	cX = fz
	goto V
I:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = co
	r = co
	goto c
L:
	cv = x + 4
	if uint32(F) <= uint32(cv) {
		goto bJ
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(cv+ad))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	S = fc | (fd<<16 | fe<<24 | ff<<8)
	T = 5
	goto i
K:
	ct = x + 2
	if uint32(F) <= uint32(ct) {
		goto bK
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ct+ad))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	S = fa | fb<<8
	T = 3
	goto i
J:
	cr = x + 1
	if !(uint32(F) <= uint32(cr)) {
		e9 = int32(*(*uint8)(unsafe.Add(a, uint32(cr+ad))))
		S = e9
		T = 2
		goto i
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = cs
	r = cs
	goto c
bK:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = cu
	r = cu
	goto c
bJ:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	r = cw
	goto c
M:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	r = cy
	goto c
N:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = cz
	r = cz
	goto c
O:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	r = cA
	goto c
P:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = cB
	r = cB
	goto c
Q:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	r = cC
	goto c
R:
	fo = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	if uint64(base.I64_extend_i32_u(F-fo)) < uint64(cY) {
		cD = 0
		cE = 0
		goto T
	}
	goto S
G:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	Fn19995(m, l1, fs, ft, 0, -1)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn20998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, aa, b, B, q, c, ab, ac, ad, ae, af, ag, r, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, C, D, ar, as, n, h, s, E, at int32
	var o, au, av, F, G, H, I, aw, ax, g, i, ay, az, t, p, u int32
	var aA, j, aB, J, aC, aD, K, f, aE, L, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, N, aR, aS, aT, O, aU, aV, aW, aX, aY int32
	var e, P, Q, aZ, a0, R, S, k, a1, T, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, U, V, W, X, v, w int32
	var x, d, y, bi, Y, bj, z, bk, bl, bm, bn, bo, A int32
	var bp, bq, br, bs, bt, Z int64
	_, _, _, _, _ = aK, aM, a7, a9, bn
	l = 0
	aa = m.G0
	b = aa - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l
	B = l0 + l1<<2
	q = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if q != 0 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch l1 {
	case 0, 1:
		goto j
	case 2, 3:
		goto k
	case 4, 5:
		goto l
	default:
	case 7:
		goto m
	case 9:
		goto n
	case 11:
		goto o
	}
	bs = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	aW = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[86])))
	aX = Fn19881(m, aW, b+16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	e = aX
b:
	P = B + 32
	if e != 0 {
		goto p
	}
	v = 7
q:
	w = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	if w == 0 {
		A = v
		goto e
	}
	x = v
	d = w
r:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = *(*int64)(unsafe.Add(a, uint32(d)+136))
	if 0 < bt {
		goto s
	}
t:
	Y = Fn19915(m, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = z
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+151)) = uint8(bk)
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Z
	bl = 65282
	*(*uint16)(unsafe.Add(a, uint32(d)+148)) = uint16(bl)
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = z
	if Y == z {
		goto u
	}
f:
	bn = Fn19916(m, y, Y)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	A = x
e:
	m.G0 = b + 192
	return A
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	x = l
	d = q
	goto r
n:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	br = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = br
	if aT != 0 {
		goto v
	}
	O = 9355702
w:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = O
	aU = Fn19881(m, 9137772, b+176)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	e = aU
	goto b
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bq
	if aQ != 0 {
		goto x
	}
	N = 9355702
y:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	aR = Fn19881(m, 9231919, b+160)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = aR
	goto b
l:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aq < 0 {
		goto z
	}
	C = 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	D = Fn20993(m, b+188, 8949768, b+144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if as != 0 {
		g = D
		i = C
		goto c
	}
	n = 1
	h = D
A:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = base.B2i32(n <= s)
	if s < n {
		g = h
		i = E
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+36))
	o = n - 1
B:
	if at == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+o))))
	if av != 0 {
		goto g
	}
	F = o + 1
	if F < s {
		o = F
		goto B
	}
	g = h
	i = 0
c:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ay == 0 {
		f = g
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if az|i != 0 {
		f = g
		goto d
	}
	t = 0
	p = g
C:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u <= t {
		f = p
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = t
D:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j+aA))))
	if aB == 0 {
		goto E
	}
	K = j + 1
	if K < u {
		j = K
		goto D
	}
	f = p
d:
	bp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	aE = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[86])))
	L = Fn20993(m, b+188, aE, b+96)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if f == 0 {
		e = L
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[87]))
	if aG != 0 {
		goto F
	}
G:
	aO = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[aO].(func(*base.Module, int32))(m, f)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = L
	goto b
k:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+72))
	al = *(*int32)(unsafe.Add(a, uint32(c)+48))
	am = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	an = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[86])))
	ao = Fn19881(m, an, b+80)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	e = ao
	goto b
j:
	af = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+48))
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	ah = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[86])))
	ai = Fn19881(m, ah, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = ai
	goto b
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	ad = Fn19881(m, 9030102, b+32)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		e = ad
		goto b
	}
a:
	return 0
z:
	g = l
	i = l
	goto c
H:
	g = I
	i = E
	goto c
g:
	G = o + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	if h != 0 {
		goto I
	}
	H = 9355702
J:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	I = Fn20993(m, b+188, 8949768, b+128)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ax == 0 {
		n = G
		h = I
		goto A
	}
	goto H
I:
	H = 9225967
	goto J
E:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j + u + 2
	J = Fn20993(m, b+188, 8949784, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aD == 0 {
		t = j + 1
		p = J
		goto C
	}
	f = J
	goto d
F:
	aH = *(*int32)(unsafe.Add(a, _consts[89]))
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 25702016
	aL = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = aL - aI
	aM = 25702052
	aN = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = aN - 1
	goto G
x:
	N = 9137948
	goto y
v:
	O = 8674083
	goto w
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)+108))
	*(*int32)(unsafe.Add(a, uint32(Q)+108)) = aZ + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 3 < uint32(l1) {
		goto K
	}
	R = 129
L:
	S = 0
	k = Fn19904(m, a0, e, -1, R, S, P, S)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+108))
	*(*int32)(unsafe.Add(a, uint32(T)+108)) = a2 - 1
	a3 = *(*int32)(unsafe.Add(a, _consts[87]))
	if a3 != 0 {
		goto M
	}
N:
	bb = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[bb].(func(*base.Module, int32))(m, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if l3 == 0 {
		goto h
	}
	if k == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = Fn19928(m, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bg = Fn19881(m, 8580213, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bg
h:
	U = 11
	if uint32(l1) < uint32(U) {
		goto O
	}
	V = k
P:
	if k == 1 {
		goto Q
	}
	W = k
R:
	if 3 < uint32(l1) {
		goto S
	}
	X = k
T:
	v = X
	goto q
K:
	R = 133
	goto L
M:
	a4 = *(*int32)(unsafe.Add(a, _consts[89]))
	a5 = m.T0[a4].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 25702016
	a8 = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = a8 - a5
	a9 = 25702052
	ba = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = ba - 1
	goto N
O:
	V = U
	goto P
Q:
	W = V
	goto R
S:
	X = W
	goto T
s:
	Fn19914(m, y, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto t
u:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if bm == 0 {
		A = x
		goto e
	}
	goto f
	goto f
}
func Fn21181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, au, b, e, A, p, av, B, C, aw, q, ax, ay, D, az, E int32
	var F, d, g, aA, G, H, I, J, aB, K, aC, L, aD, h, r, aE int32
	var aF, N, aG, O, i, aH, aI, P, s, aJ, aK, Q, aL, R, t, j int32
	var n, S, T, U, V, aM, W, aN, X, aO, Y, aP, Z, aQ, aR, aS int32
	var u, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, aa, ab, a3, ac, a4 int32
	var v, a5, c, a6, a7, ad, ae, af, ag, ah, a8, ai, a9, aj, ba, ak int32
	var w, k, x, bb, bc, al, bd, am, y, o, an, ao, ap, aq, be, ar int32
	var bf, as, bg, at, z, l int32
	f = 0
	au = m.G0
	b = au - 144
	m.G0 = b
	if l1&1 != 0 {
		l = f
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A < 0 {
		goto d
	}
	if A < e {
		l = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e < p {
		l = f
		goto c
	}
	if p == 0 {
		goto d
	}
	if e != p {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l4
d:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if av == 0 {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if B < e {
		goto s
	}
t:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l4 <= aw {
		d = f
		g = 0
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto u
	}
	F = f
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	d = F
	g = 1
e:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e != aA {
		goto h
	}
	if g == 0 {
		goto h
	}
	if d != 0 {
		h = d
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		h = d
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = G + H
	J = l4 - H
	if J < 0 {
		goto w
	}
	K = J
x:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	L = Fn19881(m, 8557544, b+80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = L
	if L != 0 {
		h = 0
		goto f
	}
	i = 7
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l4
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e != aH {
		c = i
		goto b
	}
	j = i
	n = l0 + 48
i:
	if j != 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	U = S + T
	V = l5 - T
	if V < 0 {
		goto y
	}
	W = V
z:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	X = Fn19881(m, 8557544, b+48)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = X
	if X != 0 {
		goto k
	}
	c = 7
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != a6 {
		l = c
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a7 != 0 {
		goto A
	}
	o = c
B:
	if o != 0 {
		z = o
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an == 0 {
		z = o
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = an + ao
	aq = l5 - ao
	if aq < 0 {
		goto C
	}
	ar = aq
D:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	as = Fn19881(m, 8557544, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = as
	if as != 0 {
		goto E
	}
	at = 7
F:
	z = at
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l5
	l = z
c:
	m.G0 = b + 144
	return l
r:
	d = f
	g = 1
	goto e
s:
	C = 0
	if C <= B {
		d = f
		g = C
		goto e
	}
	goto t
u:
	ax = Fn27955(m, q)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	D = Fn19881(m, 8557544, b+112)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = D
	if D != 0 {
		goto G
	}
	E = 7
H:
	F = E
	goto v
a:
	return 0
G:
	E = 0
	goto H
h:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e != aI {
		c = d
		goto b
	}
	P = l0 + 48
	if g == 0 {
		j = d
		n = P
		goto i
	}
	if d != 0 {
		t = d
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == 0 {
		t = d
		goto m
	}
	aJ = Fn27955(m, s)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	Q = Fn19881(m, 8557544, b+96)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = Q
	if Q != 0 {
		goto I
	}
	R = 7
J:
	t = R
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	j = t
	n = P
	goto i
f:
	if h != 0 {
		i = h
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		i = h
		goto g
	}
	aE = Fn27955(m, r)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	N = Fn19881(m, 8557544, b - -64)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = N
	if N != 0 {
		goto K
	}
	O = 7
L:
	i = O
	goto g
w:
	aB = Fn27955(m, I)
	a = m.M
	K = aB
	goto x
K:
	O = 0
	goto L
I:
	R = 0
	goto J
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = -1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if Y < aP {
		goto M
	}
N:
	c = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l5
	if j != 0 {
		c = j
		goto b
	}
	goto k
y:
	aM = Fn27955(m, U)
	a = m.M
	W = aM
	goto z
M:
	Z = Y
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+36))
	u = m.T0[aS].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aQ, Z, b+140, b+136, b+132)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if u != 0 {
		c = u
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aU != aV {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, aX, aY)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aa = aW + a1 - 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+132))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if a3 < 0 {
		goto P
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if ac < ab {
		c = u
		goto b
	}
	if aa <= ac {
		goto n
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = v
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if v < a5 {
		Z = v
		goto O
	}
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ab
	goto Q
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ad < 0 {
		k = c
		goto o
	}
	if e < ad {
		k = c
		goto o
	}
	if c != 0 {
		w = c
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae == 0 {
		w = c
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = ae + af
	ah = l5 - af
	if ah < 0 {
		goto R
	}
	ai = ah
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9
	aj = Fn19881(m, 8557544, b+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aj
	if aj != 0 {
		goto T
	}
	ak = 7
U:
	w = ak
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l5
	k = w
o:
	if k != 0 {
		y = k
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
		y = k
		goto q
	}
	bb = Fn27955(m, x)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bc
	al = Fn19881(m, 8557544, b+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = al
	if al != 0 {
		goto V
	}
	am = 7
W:
	y = am
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	o = y
	goto B
R:
	a8 = Fn27955(m, ag)
	a = m.M
	ai = a8
	goto S
T:
	ak = 0
	goto U
V:
	am = 0
	goto W
C:
	be = Fn27955(m, ap)
	a = m.M
	ar = be
	goto D
E:
	at = 0
	goto F
}
func Fn21199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Y, aI, i, Z, aJ, aK, f, aa, aL, aM, ab, ac, aN, ad, ae, aO int32
	var af, j, ag, ah, k, aP, aQ, b, aR, ai, B, l, aj, n, C, ak int32
	var o, D, p, E, al, aS, am, F, an, ao, G, aT, q, H, ap, aU int32
	var aV, r, I, aq, ar, aW, aX, s, J, as, aY, aZ, a0, a1, at, K int32
	var t, u, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, au, bd, be int32
	var bf, c, bg, av, L, aw, g, v, N, ax, w, O, P, x, ay, bh int32
	var az, Q, aA, aB, R, bi, S, h, y, T, aC, z, U, V, A, aD int32
	var bj, aE, W, aF, aG, X, bk, d, e int32
	var aH int64
	_, _ = a6, a8
	Y = 0
	aI = m.G0
	i = aI - 16
	m.G0 = i
	if l2 != 6 {
		f = Y
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aJ = Fn27955(m, Z)
	a = m.M
	if aJ != 4 {
		f = Y
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = base.B2i32(aK == 1886217588)
d:
	if l2 == 5 {
		goto e
	}
	if f != 0 {
		goto e
	}
	aa = 0
	aL = Fn19881(m, 8503786, aa)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = aL
	d = aa
	e = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	m.G0 = i + 16
	return e
e:
	if f != 0 {
		goto q
	}
	ab = 4
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l3+ab)))
	aN = Fn27955(m, ac)
	a = m.M
	if f != 0 {
		goto s
	}
	ad = 12
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l3+ad)))
	aO = Fn27955(m, ae)
	a = m.M
	af = 0
	j = 7
	if f != 0 {
		goto u
	}
	ag = 16
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l3+ag)))
	k = Fn27955(m, ah)
	a = m.M
	aP = Fn19861(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		d = af
		e = j
		goto b
	}
	b = Fn19863(m, base.I64_extend_i32_s(k)+1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if b == 0 {
		d = af
		e = j
		goto b
	}
	if k != 0 {
		goto w
	}
x:
	ai = 1
	B = aN + ai
	l = aO + ai
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(b+k))) = uint8(aj)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch n - 34 {
	case 0, 5:
		goto f
	case 1, 2, 3, 4:
		goto g
	default:
	}
	switch n - 91 {
	case 0, 5:
		goto f
	default:
	}
g:
	q = aj
y:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q+b))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[92]))))
	if H == ap {
		goto z
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[93]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[93]))))
	if aU == aV {
		goto h
	}
	r = 0
A:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r+b))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[94]))))
	if I == aq {
		goto B
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[93]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[93]))))
	if aW == aX {
		goto i
	}
	s = 0
C:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s+b))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[95]))))
	if J == as {
		goto D
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[93]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[93]))))
	if aY != aZ {
		goto E
	}
F:
	s = s + 1
	goto C
a:
	return 0
q:
	ab = 12
	goto r
s:
	ad = 16
	goto t
u:
	ag = 20
	goto v
w:
	base.MemoryCopy(m, b, ah, k)
	goto x
f:
	C = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ak == C {
		G = C
		goto j
	}
	if n == 91 {
		goto G
	}
	o = n
H:
	D = 1
	p = C
	E = ak
I:
	al = D + 1
	if o != E&255 {
		goto J
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b+al))))
	if aS != o {
		G = p
		goto j
	}
	am = o
	F = D + 2
K:
	*(*uint8)(unsafe.Add(a, uint32(b+p))) = uint8(am)
	an = p + 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F+b))))
	if ao != 0 {
		D = F
		p = an
		E = ao
		goto I
	}
	G = an
j:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(b+G))) = uint8(aT)
	goto g
G:
	o = 93
	goto H
J:
	am = E
	F = al
	goto K
c:
	u = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[87]))
	if a2 != 0 {
		goto L
	}
M:
	ba = *(*int32)(unsafe.Add(a, _consts[88]))
	m.T0[ba].(func(*base.Module, int32))(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if K == 0 {
		goto N
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[96])))
	au = Fn20080(m, l0, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if au != 0 {
		goto O
	}
	be = Fn19861(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		d = u
		e = j
		goto b
	}
	aH = base.I64_extend_i32_u(B) + base.I64_extend_i32_u(l) + 36
	c = Fn19863(m, aH)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if c == 0 {
		d = u
		e = j
		goto b
	}
	av = base.I32_wrap_i64(aH)
	if av != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	L = c + 36
	aw = L + l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	if l != 0 {
		goto R
	}
S:
	if B != 0 {
		goto T
	}
U:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch v - 34 {
	case 0, 5:
		goto k
	case 1, 2, 3, 4:
		goto l
	default:
	}
	switch v - 91 {
	case 0, 5:
		goto k
	default:
	}
l:
	S = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch y - 34 {
	case 0, 5:
		goto m
	case 1, 2, 3, 4:
		d = c
		e = S
		goto b
	default:
	}
	switch y - 91 {
	case 0, 5:
		goto m
	default:
		d = c
		e = S
		goto b
	}
V:
	K = at
	t = 0
	goto c
n:
	goto V
h:
	q = q + 1
	goto y
z:
	if H != 0 {
		goto h
	}
	at = 1
	goto n
i:
	r = r + 1
	goto A
B:
	if I != 0 {
		goto i
	}
	ar = 1
	K = ar
	t = ar
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	a0 = Fn19881(m, 9062936, i)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = a0
	at = 0
	goto n
D:
	if J != 0 {
		goto F
	}
	K = 1
	t = 2
	goto c
L:
	a3 = *(*int32)(unsafe.Add(a, _consts[89]))
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = 25702016
	a7 = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = a7 - a4
	a8 = 25702052
	a9 = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = a9 - 1
	goto M
N:
	d = u
	e = 1
	goto b
O:
	d = u
	e = au
	goto b
P:
	base.MemoryFill(m, c, int32(0), av)
	goto Q
R:
	base.MemoryCopy(m, L, ae, l)
	goto S
T:
	base.MemoryCopy(m, aw, ac, B)
	goto U
k:
	N = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ax == N {
		R = N
		goto o
	}
	if v == 91 {
		goto W
	}
	w = v
X:
	O = ax
	P = 1
	x = N
Y:
	ay = P + 1
	if w != O&255 {
		goto Z
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g+ay))))
	if bh != w {
		R = x
		goto o
	}
	az = w
	Q = P + 2
aa:
	*(*uint8)(unsafe.Add(a, uint32(g+x))) = uint8(az)
	aA = x + 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g+Q))))
	if aB != 0 {
		O = aB
		P = Q
		x = aA
		goto Y
	}
	R = aA
o:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(g+R))) = uint8(bi)
	goto l
W:
	w = 93
	goto X
Z:
	az = O
	Q = ay
	goto aa
m:
	T = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if aC == T {
		X = T
		goto p
	}
	if y == 91 {
		goto ab
	}
	z = y
ac:
	U = aC
	V = 1
	A = T
ad:
	aD = V + 1
	if z != U&255 {
		goto ae
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aD+h))))
	if bj != z {
		X = A
		goto p
	}
	aE = z
	W = V + 2
af:
	*(*uint8)(unsafe.Add(a, uint32(h+A))) = uint8(aE)
	aF = A + 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(W+h))))
	if aG != 0 {
		U = aG
		V = W
		A = aF
		goto ad
	}
	X = aF
p:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(h+X))) = uint8(bk)
	d = c
	e = S
	goto b
ab:
	z = 93
	goto ac
ae:
	aE = U
	W = aD
	goto af
}
func Fn21250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, E, c, F, q, G, H, d, I, J, K, r, L, N, O, P int32
	var Q, g, s, R, S, e, b, h, T, t, U, i, V, W, X, u int32
	var Y, v, j, k, Z, aa, w, x, l, ab, ac, n, y, z, ad, ae int32
	var af, ag, ah, ai, A, aj, ak, al, am, an, o, f, ao int32
	var p, B, ap, aq, C int64
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < 0 {
		goto h
	}
	c = l1
i:
	p = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if p == 1 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	G = Fn20025(m, q, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)+100))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if I&144 != 0 {
		goto j
	}
	K = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(d))) = p
e:
	r = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	N = Fn19905(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 100 {
		e = r
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	B = Fn19906(m, P, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l1 != 0 {
		goto k
	}
l:
	R = Fn21229(m, l0, B, 0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = R
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if b == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < aq {
		goto m
	}
n:
	t = Fn19915(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(V)
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	W = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	if t == i {
		goto o
	}
p:
	u = Fn19916(m, h, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if u != 0 {
		o = u
		goto b
	}
g:
	if e != 0 {
		o = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v != 0 {
		c = v
		goto i
	}
	f = 267
c:
	ao = m.G0
	m.G0 = ao + 32
	return f
h:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = o
	goto c
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	w = j * (Z<<8 | aa + (l2 ^ -1))
	if w != 0 {
		goto q
	}
r:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	n = 8
	y = 1
	z = ab | ac<<(uint(n)%32) - y
	ad = z<<(uint(n)%32) | int32(uint32(z&65280)>>(uint(n)%32))
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = y
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ae == 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	ah = base.I32_div_s(af-4, ag)
	ai = base.I32_div_s(ah, int32(3))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	if aj<<8|ak < ai {
		goto t
	}
	an = Fn21258(m, l0, l1)
	a = m.M
	o = an
	goto b
a:
	return 0
j:
	Fn19920(m, d, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
k:
	g = l1
u:
	ap = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if ap == B {
		e = r
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 0 {
		g = s
		goto u
	}
	goto l
m:
	Fn19914(m, h, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto n
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if X == 0 {
		goto g
	}
	goto p
q:
	x = k + l2*j + 4
	base.MemoryCopy(m, x, x+j, w)
	goto r
s:
	f = 0
	goto c
t:
	al = Fn21251(m, l0, l1, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = al
	goto c
}
func Fn21251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, e, i, I, J, s, K, d, j, t, L, N, u, v, O, P int32
	var Q, k, w, R, S, f, T, U, V, W, X, Y, b, l, Z, x int32
	var aa, n, ab, ac, ad, y, ae, z, af, ag, g, ah, ai, aj, ak, al int32
	var am, c, o, an, A, ao, p, ap, aq, ar, B, as, at, q, C, au int32
	var av, aw, h int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, D, aG, E, F, aH, G, H int64
	_, _, _ = L, X, al
	r = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == r {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+24))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	s = I<<8 | J
	if s != 0 {
		goto i
	}
j:
	L = Fn21231(m, l0, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return 267
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	v = Fn21250(m, l0, e, u, l2+1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn21231(m, l0, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if v != 0 {
		goto k
	}
	k = P
l:
	if k != 0 {
		h = k
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	R = Fn20025(m, w, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(w)+100))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if T&144 != 0 {
		goto m
	}
	V = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(f))) = D
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	X = Fn19905(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if b == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < aG {
		goto n
	}
o:
	x = Fn19915(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(ab)
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	ac = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	if x == n {
		goto p
	}
q:
	y = Fn19916(m, l, x)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if y != 0 {
		h = y
		goto b
	}
e:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	af = Fn20025(m, z, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(z)+100))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if ah&144 != 0 {
		goto r
	}
	aj = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aj)
	*(*int64)(unsafe.Add(a, uint32(g))) = F
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	al = Fn19905(m, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if c == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int64)(unsafe.Add(a, uint32(c)+136))
	if 0 < aH {
		goto s
	}
t:
	A = Fn19915(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(ap)
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = G
	aq = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(aq)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	if A == p {
		goto u
	}
v:
	B = Fn19916(m, o, A)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if B != 0 {
		h = B
		goto b
	}
g:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if H != 0 {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_extend_i32_s(l2)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aw + 1
	h = 0
b:
	return h
h:
	u = -1
	goto c
i:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	d = i
	j = r
y:
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	az = int64(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	if ay+(az<<48|aA<<56|aB<<40|aC<<32|aD<<24|aE<<16|aF<<8) == ax {
		u = j
		goto c
	}
	t = j + 1
	if s != t {
		d = d + K
		j = t
		goto y
	}
	goto j
a:
	return 0
k:
	k = v
	goto l
m:
	Fn19920(m, f, D)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
n:
	Fn19914(m, l, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto o
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if ad == 0 {
		goto e
	}
	goto q
r:
	Fn19920(m, g, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto f
s:
	Fn19914(m, o, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto t
u:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if ar == 0 {
		goto g
	}
	goto v
w:
	at = base.I32_rem_u_s(base.I32_wrap_i64(H), int32(97))
	q = l0 + at<<2 + 112
z:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if l1 != C {
		q = C + 28
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	goto x
}
func Fn21501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cI, d, l, bs, i, k, bt, n, c, as, bu, o, b, p, bv, bw int32
	var bx, cJ, by, cK, bz, cL, cM, cN, cO, at, bA, au, av, aw, ax, bB int32
	var cP, cQ, cR, bC, ay, az, q, bD, aA, aB, aC, cS, cT, cU, r, aD int32
	var j, cV, bE, bF, aE, bG, cW, bH, bI, bJ, s, aF, aG, aH, bK, cX int32
	var cY, cZ, bL, aI, aJ, t, bM, u, v, w, c0, c1, c2, bN, x, c3 int32
	var c4, aK, bO, aL, aM, aN, aO, bP, c5, c6, c7, bQ, aP, aQ, y, bR int32
	var aR, aS, aT, c8, c9, da, z, bS, db, bT, dc, dd, de, df, aU, dg int32
	var dh, di, bU, bV, aV, bW, dj, bX, bY, bZ, dk, A, aW, aX, aY, b0 int32
	var dl, dm, dn, b1, aZ, a0, B, b2, C, D, E, do, dp, dq, b3, F int32
	var dr, h, b4, b5, G, H, a1, a2, a3, b6, ds, dt, du, b7, a4, a5 int32
	var I, b8, J, K, L, dv, dw, dx, b9, N, ca, O, P, a6, a7, a8 int32
	var cb, dy, dz, dA, cc, a9, ba, Q, cd, R, S, T, dB, dC, dD, ce int32
	var U, dE, cf, V, W, bb, bc, bd, cg, dF, dG, dH, ch, be, bf, X int32
	var ci, Y, Z, aa, dI, dJ, dK, cj, ab, ac, ad, bg, bh, bi, ck, dL int32
	var dM, dN, cl, bj, bk, ae, cm, af, ag, ah, dO, dP, dQ, cn, ai, co int32
	var aj, ak, bl, bm, bn, cp, dR, dS, dT, cq, bo, bp, al, cr, am, an int32
	var ao, dU, dV, dW, cs, ap, ct, cu, e, f, cv, aq, dX, dY, dZ, cw int32
	var cx, d0, cy, cz, ar, d1, cA, cB, d2, cC, d3, d4, d5, d6, bq, br int32
	var d7, d8, cD, d9, ea, eb, ec, ed, ee, cE, ef, eg, eh, cF, ei, cG int32
	var cH, g int32
	cI = m.G0
	d = cI - 96
	m.G0 = d
	if l2 != 0 {
		goto O
	}
	l = 8460308
P:
	if l2 != 0 {
		goto Q
	}
	bs = 4
R:
	i = *(*int32)(unsafe.Add(a, _consts[97]))
	k = *(*int32)(unsafe.Add(a, _consts[98]))
	bt = l1
	n = 0
S:
	c = bt
T:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch as - 32 {
	case 0, 12:
		goto z
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto U
	default:
	}
	if as == 9 {
		goto z
	}
U:
	bu = 0
	o = bu
	b = bu
	p = as
V:
	bv = p & 255
	if bv == 0 {
		goto A
	}
	if bv == 44 {
		goto A
	}
	bw = o + 1
	if 32 < base.I32_extend8_s(p) {
		goto W
	}
	bx = b
X:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(o+c+1))))
	o = bw
	b = bx
	p = cJ
	goto V
O:
	l = 8608767
	goto P
Q:
	bs = 1
	goto R
b:
	m.G0 = d + 96
	return g
Y:
	g = 0
	goto b
B:
	if cG&255 != 0 {
		bt = by
		n = cH
		goto S
	}
	goto Y
C:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	cG = ei
	cH = cF
	goto B
Z:
	cF = f | n
	goto C
c:
	goto Z
z:
	c = c + 1
	goto T
aa:
	by = o + c
	if b == 0 {
		cG = p
		cH = n
		goto B
	}
	if l0 == 0 {
		goto e
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if cK&8 == 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bz != 0 {
		goto ab
	}
	cN = *(*int32)(unsafe.Add(a, _consts[99]))
	if cN <= 0 {
		goto e
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l
	Fn21457(m, l0, 8557928, d+80)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
e:
	if l2 == 0 {
		goto D
	}
	if b != 7 {
		goto D
	}
	at = 8929032
	bA = 7
	if c == 0 {
		goto ad
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if au == 0 {
		goto ae
	}
	av = c + 1
	aw = at
	ax = bA
	bB = au
af:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[100]))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[100]))))
	if cP != cR {
		goto ag
	}
	bC = 1
	ay = aw + bC
	az = ax - bC
	q = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if q == 0 {
		aA = ay
		aB = q
		aC = az
		goto E
	}
	bD = 1
	if ax != bD {
		av = av + bD
		aw = ay
		ax = az
		bB = q
		goto af
	}
	aA = ay
	aB = q
	aC = az
E:
	if aC == 0 {
		goto ah
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[100]))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[100]))))
	r = base.B2i32(cS == cU)
i:
	j = base.B2i32(r != 0)
ai:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1031)))
	if cV&32|j == 0 {
		goto F
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if bF == bE {
		goto aj
	}
	aE = bF
	bG = bE
ak:
	cW = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	bH = bG + base.B2i32(cW == 1)
	bI = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bI != 0 {
		aE = bI
		bG = bH
		goto ak
	}
	bJ = bH
al:
	if 4 < uint32(bJ) {
		goto G
	}
	if c == 0 {
		goto H
	}
	if k == 0 {
		goto H
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b == 0 {
		goto am
	}
	if s == 0 {
		goto an
	}
	aF = c + 1
	aG = k
	aH = b
	bK = s
ao:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[100]))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+uint32(_consts[100]))))
	if cX != cZ {
		goto ap
	}
	bL = 1
	aI = aG + bL
	aJ = aH - bL
	t = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if t == 0 {
		u = aI
		v = t
		w = aJ
		goto j
	}
	bM = 1
	if aH != bM {
		aF = aF + bM
		aG = aI
		aH = aJ
		bK = t
		goto ao
	}
	u = aI
	v = t
	w = aJ
j:
	if w == 0 {
		goto aq
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[100]))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[100]))))
	x = base.B2i32(c0 == c2)
k:
	if x == 0 {
		goto I
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	if c3 != 0 {
		goto I
	}
	e = 23802840
	f = j
d:
	if l2 == 0 {
		goto l
	}
	if f != 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if cv != 0 {
		goto ar
	}
as:
	cx = 0
at:
	if cx == 0 {
		goto l
	}
	Fn21447(m, l0, 8763061, 0)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	g = 61
	goto b
A:
	goto aa
W:
	bx = bw
	goto X
ab:
	cL = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if cL <= 0 {
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, _consts[99]))
	if 0 < cM {
		goto ac
	}
	goto e
a:
	return 0
g:
	b4 = 23802480
	b5 = 0
	G = 8392534
	if c == b5 {
		goto au
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b == 0 {
		goto av
	}
	if H == 0 {
		goto aw
	}
	a1 = c + 1
	a2 = G
	a3 = b
	b6 = H
ax:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[100]))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+uint32(_consts[100]))))
	if ds != du {
		goto ay
	}
	b7 = 1
	a4 = a2 + b7
	a5 = a3 - b7
	I = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if I == 0 {
		J = a4
		K = I
		L = a5
		goto m
	}
	b8 = 1
	if a3 != b8 {
		a1 = a1 + b8
		a2 = a4
		a3 = a5
		b6 = I
		goto ax
	}
	J = a4
	K = I
	L = a5
m:
	if L == 0 {
		goto az
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[100]))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[100]))))
	N = base.B2i32(dv == dx)
n:
	if N != 0 {
		goto aA
	}
	ca = b5
aB:
	if ca != 0 {
		e = b4
		f = h
		goto d
	}
	O = 8817096
	if c == 0 {
		goto aC
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b == 0 {
		goto aD
	}
	if P == 0 {
		goto aE
	}
	a6 = c + 1
	a7 = O
	a8 = b
	cb = P
aF:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[100]))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[100]))))
	if dy != dA {
		goto aG
	}
	cc = 1
	a9 = a7 + cc
	ba = a8 - cc
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if Q == 0 {
		R = a9
		S = Q
		T = ba
		goto o
	}
	cd = 1
	if a8 != cd {
		a6 = a6 + cd
		a7 = a9
		a8 = ba
		cb = Q
		goto aF
	}
	R = a9
	S = Q
	T = ba
o:
	if T == 0 {
		goto aH
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[100]))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[100]))))
	U = base.B2i32(dB == dD)
p:
	dE = base.B2i32(b != 4)
	if U != 0 {
		goto aI
	}
	cf = 1
aJ:
	if cf == 0 {
		e = b4
		f = h
		goto d
	}
	V = 8790863
	if c == 0 {
		goto aK
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b == 0 {
		goto aL
	}
	if W == 0 {
		goto aM
	}
	bb = c + 1
	bc = V
	bd = b
	cg = W
aN:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[100]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+uint32(_consts[100]))))
	if dF != dH {
		goto aO
	}
	ch = 1
	be = bc + ch
	bf = bd - ch
	X = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if X == 0 {
		Y = be
		Z = X
		aa = bf
		goto q
	}
	ci = 1
	if bd != ci {
		bb = bb + ci
		bc = be
		bd = bf
		cg = X
		goto aN
	}
	Y = be
	Z = X
	aa = bf
q:
	if aa == 0 {
		goto aP
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[100]))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[100]))))
	ab = base.B2i32(dI == dK)
r:
	if b != 7 {
		goto J
	}
	if ab == 0 {
		goto J
	}
	e = 23802512
	f = h
	goto d
I:
	if i == 0 {
		h = j
		goto g
	}
	if c == 0 {
		goto K
	}
	if i == 0 {
		goto K
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b == 0 {
		goto aQ
	}
	if A == 0 {
		goto aR
	}
	aW = c + 1
	aX = i
	aY = b
	b0 = A
aS:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[100]))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[100]))))
	if dl != dn {
		goto aT
	}
	b1 = 1
	aZ = aX + b1
	a0 = aY - b1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if B == 0 {
		C = aZ
		D = B
		E = a0
		goto s
	}
	b2 = 1
	if aY != b2 {
		aW = aW + b2
		aX = aZ
		aY = a0
		b0 = B
		goto aS
	}
	C = aZ
	D = B
	E = a0
s:
	if E == 0 {
		goto aU
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[100]))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+uint32(_consts[100]))))
	F = base.B2i32(do == dq)
t:
	if F == 0 {
		h = j
		goto g
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
	if dr != 0 {
		h = j
		goto g
	}
	e = 23802840
	f = j
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	Fn21447(m, l0, 8536476, d)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	g = 61
	goto b
aV:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if bV == bU {
		goto aW
	}
	aV = bV
	bW = bU
aX:
	dj = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	bX = bW + base.B2i32(dj == 4)
	bY = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if bY != 0 {
		aV = bY
		bW = bX
		goto aX
	}
	bZ = bX
aY:
	if uint32(bZ) < 5 {
		h = aD
		goto g
	}
	goto G
F:
	if b == 8 {
		goto aZ
	}
	bS = 0
a0:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if db&8 == 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bT != 0 {
		goto a1
	}
	de = *(*int32)(unsafe.Add(a, _consts[99]))
	if de <= 0 {
		goto h
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b
	Fn21457(m, l0, 8558023, d - -64)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
h:
	aU = 0
	if l2 == aU {
		g = aU
		goto b
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1033)))
	if dg&2 != 0 {
		g = aU
		goto b
	}
	if n&1 != 0 {
		goto a3
	}
	if bS != 0 {
		cF = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b
	Fn21447(m, l0, 8882509, d+48)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	g = 61
	goto b
a4:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1033)))
	if c4&4 == 0 {
		goto aV
	}
	goto F
D:
	aD = 0
	if l2 == aD {
		goto a4
	}
	j = aD
	goto ai
ad:
	r = base.B2i32(c|at == 0) & 1
	goto i
ae:
	aA = at
	aB = au
	aC = bA
	goto E
ag:
	r = 0
	goto i
ah:
	r = 1
	goto i
aj:
	bJ = 0
	goto al
H:
	bN = 0
	x = base.B2i32(c|k == bN) & base.B2i32(b != bN)
	goto k
am:
	u = k
	v = s
	w = b
	goto j
an:
	u = k
	v = s
	w = b
	goto j
ap:
	x = 0
	goto k
aq:
	x = 1
	goto k
aZ:
	aK = 8392534
	bO = 8
	if c == 0 {
		goto a5
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aL == 0 {
		goto a6
	}
	aM = c + 1
	aN = aK
	aO = bO
	bP = aL
a7:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[100]))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[100]))))
	if c5 != c7 {
		goto a8
	}
	bQ = 1
	aP = aN + bQ
	aQ = aO - bQ
	y = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if y == 0 {
		aR = aP
		aS = y
		aT = aQ
		goto L
	}
	bR = 1
	if aO != bR {
		aM = aM + bR
		aN = aP
		aO = aQ
		bP = y
		goto a7
	}
	aR = aP
	aS = y
	aT = aQ
L:
	if aT == 0 {
		goto a9
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[100]))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[100]))))
	z = base.B2i32(c8 == da)
u:
	bS = base.B2i32(z != 0)
	goto a0
a5:
	z = base.B2i32(c|aK == 0) & 1
	goto u
a6:
	aR = aK
	aS = aL
	aT = bO
	goto L
a8:
	z = 0
	goto u
a9:
	z = 1
	goto u
a1:
	dc = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if dc <= 0 {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, _consts[99]))
	if 0 < dd {
		goto a2
	}
	goto h
a3:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b
	Fn21447(m, l0, 8928910, d+32)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	g = 61
	goto b
aW:
	bZ = 0
	goto aY
K:
	b3 = 0
	F = base.B2i32(c|i == b3) & base.B2i32(b != b3)
	goto t
aQ:
	C = i
	D = A
	E = b
	goto s
aR:
	C = i
	D = A
	E = b
	goto s
aT:
	F = 0
	goto t
aU:
	F = 1
	goto t
au:
	b9 = 0
	N = base.B2i32(c|G == b9) & base.B2i32(b != b9)
	goto n
av:
	J = G
	K = H
	L = b
	goto m
aw:
	J = G
	K = H
	L = b
	goto m
ay:
	N = 0
	goto n
az:
	N = 1
	goto n
aA:
	ca = base.B2i32(b == 8)
	goto aB
aC:
	ce = 0
	U = base.B2i32(c|O == ce) & base.B2i32(b != ce)
	goto p
aD:
	R = O
	S = P
	T = b
	goto o
aE:
	R = O
	S = P
	T = b
	goto o
aG:
	U = 0
	goto p
aH:
	U = 1
	goto p
aI:
	cf = dE
	goto aJ
aK:
	cj = 0
	ab = base.B2i32(c|V == cj) & base.B2i32(b != cj)
	goto r
aL:
	Y = V
	Z = W
	aa = b
	goto q
aM:
	Y = V
	Z = W
	aa = b
	goto q
aO:
	ab = 0
	goto r
aP:
	ab = 1
	goto r
J:
	ac = 8628017
	if c == 0 {
		goto ba
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b == 0 {
		goto bb
	}
	if ad == 0 {
		goto bc
	}
	bg = c + 1
	bh = ac
	bi = b
	ck = ad
bd:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[100]))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+uint32(_consts[100]))))
	if dL != dN {
		goto be
	}
	cl = 1
	bj = bh + cl
	bk = bi - cl
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if ae == 0 {
		af = bj
		ag = ae
		ah = bk
		goto v
	}
	cm = 1
	if bi != cm {
		bg = bg + cm
		bh = bj
		bi = bk
		ck = ae
		goto bd
	}
	af = bj
	ag = ae
	ah = bk
v:
	if ah == 0 {
		goto bf
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[100]))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+uint32(_consts[100]))))
	ai = base.B2i32(dO == dQ)
w:
	if b != 4 {
		goto M
	}
	if ai == 0 {
		goto M
	}
	e = 23802544
	f = h
	goto d
ba:
	cn = 0
	ai = base.B2i32(c|ac == cn) & base.B2i32(b != cn)
	goto w
bb:
	af = ac
	ag = ad
	ah = b
	goto v
bc:
	af = ac
	ag = ad
	ah = b
	goto v
be:
	ai = 0
	goto w
bf:
	ai = 1
	goto w
M:
	co = 0
	aj = 8627992
	if c == co {
		goto bg
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b == 0 {
		goto bh
	}
	if ak == 0 {
		goto bi
	}
	bl = c + 1
	bm = aj
	bn = b
	cp = ak
bj:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[100]))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+uint32(_consts[100]))))
	if dR != dT {
		goto bk
	}
	cq = 1
	bo = bm + cq
	bp = bn - cq
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if al == 0 {
		am = bo
		an = al
		ao = bp
		goto x
	}
	cr = 1
	if bn != cr {
		bl = bl + cr
		bm = bo
		bn = bp
		cp = al
		goto bj
	}
	am = bo
	an = al
	ao = bp
x:
	if ao == 0 {
		goto bl
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[100]))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[100]))))
	ap = base.B2i32(dU == dW)
y:
	if ap != 0 {
		goto bm
	}
	ct = co
bn:
	if b == 6 {
		goto bo
	}
	cu = 0
bp:
	e = cu
	f = h
	goto d
bg:
	cs = 0
	ap = base.B2i32(c|aj == cs) & base.B2i32(b != cs)
	goto y
bh:
	am = aj
	an = ak
	ao = b
	goto x
bi:
	am = aj
	an = ak
	ao = b
	goto x
bk:
	ap = 0
	goto y
bl:
	ap = 1
	goto y
bm:
	ct = 23802544
	goto bn
bo:
	cu = ct
	goto bp
l:
	cy = 0
	if base.B2i32(e != cy)&f == cy {
		goto N
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if cz != 0 {
		goto bq
	}
br:
	cB = 0
bs:
	if cB == 0 {
		goto N
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if d2&8 == 0 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if cC != 0 {
		goto bt
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[99]))
	if d5 <= 0 {
		goto c
	}
bu:
	Fn21457(m, l0, 8614879, 0)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto c
ar:
	aq = cv
bv:
	dX = *(*int32)(unsafe.Add(a, uint32(aq)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = Fn27948(m, 8929032, dY)
	a = m.M
	if dZ == 0 {
		goto bw
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if cw != 0 {
		aq = cw
		goto bv
	}
	goto as
bw:
	cx = aq
	goto at
N:
	if e != 0 {
		goto bx
	}
	bq = 23802576
by:
	br = Fn21821(m, d+92, l0, bq, bs)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if d8&8 == 0 {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if cD != 0 {
		goto bz
	}
	eb = *(*int32)(unsafe.Add(a, _consts[99]))
	if eb <= 0 {
		goto f
	}
bA:
	ec = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ec
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	Fn21457(m, l0, 8959076, d+16)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
f:
	if br != 0 {
		g = br
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)+92))
	cE = Fn21824(m, l0, ee)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if cE == 0 {
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)+92))
	Fn21822(m, l0, eg)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	g = cE
	goto b
bq:
	ar = cz
bB:
	d1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if e == d1 {
		goto bC
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if cA != 0 {
		ar = cA
		goto bB
	}
	goto br
bC:
	cB = ar
	goto bs
bt:
	d3 = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if d3 <= 0 {
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[99]))
	if 0 < d4 {
		goto bu
	}
	goto c
bx:
	bq = e
	goto by
bz:
	d9 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if d9 <= 0 {
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, _consts[99]))
	if 0 < ea {
		goto bA
	}
	goto f
	goto f
}
func Fn22658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, ao, ap, aq, ar, N, O, s, as, t, b, at, u, bo, au, bp int32
	var v, bq, br, d, P, w, bs, Q, h, bt, bu, av, bv, aw, bw, bx int32
	var x, by, bz, R, bA, S, bB, bC, bD, ax, y, ay, z, T, U, V int32
	var k, l, bE, c, bF, az, e, bG, bH, W, A, bI, n, bJ, aA, aB int32
	var bK, bL, aC, aD, aE, aF, bM, aG, bN, aH, aI, X, aJ, aK, aL, Y int32
	var aM, B, C, Z, aN, o, aO, aP, bO, bP, aa, ab, D, aQ, i, bQ int32
	var E, aR, bR, ac, bS, bT, aS, aT, bU, ad, bV, aU, ae, aV, aW, aX int32
	var F, aY, g, bW, aZ, bX, p, bY, bZ, f, b0, b1, G, b2, q, b3 int32
	var a0, b4, b5, a1, a2, a3, a4, b6, a5, b7, a6, a7, a8, af, a9, ag int32
	var ba, bb, H, bc, I, ah, r, bd, be, b8, b9, ai, aj, J, bf, j int32
	var ca, K, bg, cb, ak, cc, cd, bh, bi, ce, al, cf, bj, bk, am, bl int32
	var bm, an, cg, bn, ch int32
	L = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if ao <= L {
	} else {
		ap = *(*int32)(unsafe.Add(a, uint32(l3)))
		aq = 1
		ar = int32(uint32(ao-aq) >> (uint(aq) % 32))
		N = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		O = N - 2
		if O == 0 {
			s = l2 - 4
			as = ar + 1
			t = ap
			for {
				b = 4
				at = s + b
				u = *(*int32)(unsafe.Add(a, uint32(at)))
				bo = int32(*(*int16)(unsafe.Add(a, uint32(u))))
				au = *(*int32)(unsafe.Add(a, uint32(s)))
				bp = int32(*(*int16)(unsafe.Add(a, uint32(au))))
				v = *(*int32)(unsafe.Add(a, uint32(t)))
				bq = int32(*(*int16)(unsafe.Add(a, uint32(au)+2)))
				br = int32(*(*int16)(unsafe.Add(a, uint32(u)+2)))
				d = 3
				P = bq + br*d
				w = 2
				bs = int32(uint32(P<<(uint(w)%32)+b) >> (uint(b) % 32))
				*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(bs)
				Q = bp + bo*d
				h = 8
				bt = int32(uint32(Q<<(uint(w)%32)+h) >> (uint(b) % 32))
				*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bt)
				bu = int32(uint32(Q+P*d+h) >> (uint(b) % 32))
				*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(bu)
				av = 7
				bv = int32(uint32(Q*d+P+av) >> (uint(b) % 32))
				*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(bv)
				aw = *(*int32)(unsafe.Add(a, uint32(s+h)))
				bw = int32(*(*int16)(unsafe.Add(a, uint32(aw)+2)))
				bx = int32(*(*int16)(unsafe.Add(a, uint32(u)+2)))
				x = *(*int32)(unsafe.Add(a, uint32(t+b)))
				by = int32(*(*int16)(unsafe.Add(a, uint32(aw))))
				bz = int32(*(*int16)(unsafe.Add(a, uint32(u))))
				R = by + bz*d
				bA = int32(uint32(R<<(uint(w)%32)+h) >> (uint(b) % 32))
				*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bA)
				S = bw + bx*d
				bB = int32(uint32(S<<(uint(w)%32)+b) >> (uint(b) % 32))
				*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(bB)
				bC = int32(uint32(R*d+S+av) >> (uint(b) % 32))
				*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(bC)
				bD = int32(uint32(R+S*d+h) >> (uint(b) % 32))
				*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(bD)
				ax = as - 1
				if ax != 0 {
					s = at
					as = ax
					t = t + h
					continue
				}
				break
				break
			}
		} else {
			y = N - 3
			ay = N & 1
			z = L
			T = L
			for {
				U = 2
				V = l2 + z<<(uint(U)%32)
				k = 4
				l = *(*int32)(unsafe.Add(a, uint32(V-k)))
				bE = int32(*(*int16)(unsafe.Add(a, uint32(l)+2)))
				c = *(*int32)(unsafe.Add(a, uint32(V)))
				bF = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
				az = ap + T<<(uint(U)%32)
				e = *(*int32)(unsafe.Add(a, uint32(az)))
				bG = int32(*(*int16)(unsafe.Add(a, uint32(l))))
				bH = int32(*(*int16)(unsafe.Add(a, uint32(c))))
				W = 3
				A = bG + bH*W
				bI = int32(uint32(A<<(uint(U)%32)+8) >> (uint(k) % 32))
				*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bI)
				n = bE + bF*W
				bJ = int32(uint32(n+A*W+7) >> (uint(k) % 32))
				*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(bJ)
				aA = e + k
				aB = c + k
				if ay == 0 {
					aI = l + 4
					X = n
					aJ = A
					aK = O
					aL = e
					Y = aA
					aM = aB
				} else {
					bK = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
					bL = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
					aC = 3
					aD = n * aC
					aE = 8
					aF = 4
					bM = int32(uint32(A+aD+aE) >> (uint(aF) % 32))
					*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bM)
					aG = bK + bL*aC
					bN = int32(uint32(aD+aG+7) >> (uint(aF) % 32))
					*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(bN)
					aH = 6
					aI = l + aH
					X = aG
					aJ = n
					aK = y
					aL = aA
					Y = e + aE
					aM = c + aH
				}
				if y != 0 {
					B = aM
					C = aI
					Z = X
					aN = aJ
					o = Y - 8
					aO = aK
					aP = aL
					for {
						bO = int32(*(*int16)(unsafe.Add(a, uint32(C))))
						bP = int32(*(*int16)(unsafe.Add(a, uint32(B))))
						aa = 8
						ab = o + aa
						D = 3
						aQ = Z * D
						i = 4
						bQ = int32(uint32(aN+aQ+aa) >> (uint(i) % 32))
						*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(bQ)
						E = bO + bP*D
						aR = 7
						bR = int32(uint32(aQ+E+aR) >> (uint(i) % 32))
						*(*uint16)(unsafe.Add(a, uint32(aP)+6)) = uint16(bR)
						ac = 2
						bS = int32(*(*int16)(unsafe.Add(a, uint32(C+ac))))
						bT = int32(*(*int16)(unsafe.Add(a, uint32(B+ac))))
						aS = o + 12
						aT = E * D
						bU = int32(uint32(Z+aT+aa) >> (uint(i) % 32))
						*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(bU)
						ad = bS + bT*D
						bV = int32(uint32(aT+ad+aR) >> (uint(i) % 32))
						*(*uint16)(unsafe.Add(a, uint32(o+14))) = uint16(bV)
						aU = aO - ac
						if aU != 0 {
							B = B + i
							C = C + i
							Z = ad
							aN = E
							o = ab
							aO = aU
							aP = aS
							continue
						}
						break
						break
					}
					ae = ad
					aV = E
					aW = ab
					aX = o + 16
				} else {
					ae = X
					aV = n
					aW = e
					aX = Y
				}
				F = 3
				aY = 8
				g = 4
				bW = int32(uint32(aV+ae*F+aY) >> (uint(g) % 32))
				*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(bW)
				aZ = 2
				bX = int32(uint32(ae<<(uint(aZ)%32)+g) >> (uint(g) % 32))
				*(*uint16)(unsafe.Add(a, uint32(aW)+10)) = uint16(bX)
				p = *(*int32)(unsafe.Add(a, uint32(V+g)))
				bY = int32(*(*int16)(unsafe.Add(a, uint32(p)+2)))
				bZ = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
				f = *(*int32)(unsafe.Add(a, uint32(az)+4))
				b0 = int32(*(*int16)(unsafe.Add(a, uint32(p))))
				b1 = int32(*(*int16)(unsafe.Add(a, uint32(c))))
				G = b0 + b1*F
				b2 = int32(uint32(G<<(uint(aZ)%32)+aY) >> (uint(g) % 32))
				*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(b2)
				q = bY + bZ*F
				b3 = int32(uint32(q+G*F+7) >> (uint(g) % 32))
				*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(b3)
				a0 = f + g
				if ay == 0 {
					a7 = aB
					a8 = G
					af = q
					a9 = f
					ag = a0
					ba = O
					bb = p + 4
				} else {
					b4 = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
					b5 = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
					a1 = 3
					a2 = q * a1
					a3 = 8
					a4 = 4
					b6 = int32(uint32(G+a2+a3) >> (uint(a4) % 32))
					*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(b6)
					a5 = b4 + b5*a1
					b7 = int32(uint32(a2+a5+7) >> (uint(a4) % 32))
					*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(b7)
					a6 = 6
					a7 = c + a6
					a8 = q
					af = a5
					a9 = a0
					ag = f + a3
					ba = y
					bb = p + a6
				}
				if y != 0 {
					H = a7
					bc = a8
					I = bb
					ah = af
					r = ag - 8
					bd = a9
					be = ba
					for {
						b8 = int32(*(*int16)(unsafe.Add(a, uint32(I))))
						b9 = int32(*(*int16)(unsafe.Add(a, uint32(H))))
						ai = 8
						aj = r + ai
						J = 3
						bf = ah * J
						j = 4
						ca = int32(uint32(bc+bf+ai) >> (uint(j) % 32))
						*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(ca)
						K = b8 + b9*J
						bg = 7
						cb = int32(uint32(bf+K+bg) >> (uint(j) % 32))
						*(*uint16)(unsafe.Add(a, uint32(bd)+6)) = uint16(cb)
						ak = 2
						cc = int32(*(*int16)(unsafe.Add(a, uint32(I+ak))))
						cd = int32(*(*int16)(unsafe.Add(a, uint32(H+ak))))
						bh = r + 12
						bi = K * J
						ce = int32(uint32(ah+bi+ai) >> (uint(j) % 32))
						*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(ce)
						al = cc + cd*J
						cf = int32(uint32(bi+al+bg) >> (uint(j) % 32))
						*(*uint16)(unsafe.Add(a, uint32(r+14))) = uint16(cf)
						bj = be - ak
						if bj != 0 {
							H = H + j
							bc = K
							I = I + j
							ah = al
							r = aj
							bd = bh
							be = bj
							continue
						}
						break
						break
					}
					bk = K
					am = al
					bl = aj
					bm = r + 16
				} else {
					bk = q
					am = af
					bl = f
					bm = ag
				}
				an = 4
				cg = int32(uint32(bk+am*3+8) >> (uint(an) % 32))
				*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(cg)
				bn = 2
				ch = int32(uint32(am<<(uint(bn)%32)+an) >> (uint(an) % 32))
				*(*uint16)(unsafe.Add(a, uint32(bl)+10)) = uint16(ch)
				if z != ar {
					z = z + 1
					T = T + bn
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, ao, ap, aq, ar, N, O, s, as, t, b, at, u, bo, au, bp int32
	var v, bq, br, d, P, w, bs, Q, h, bt, bu, av, bv, aw, bw, bx int32
	var x, by, bz, R, bA, S, bB, bC, bD, ax, y, ay, z, T, U, V int32
	var k, l, bE, c, bF, az, e, bG, bH, W, A, bI, n, bJ, aA, aB int32
	var bK, bL, aC, aD, aE, aF, bM, aG, bN, aH, aI, X, aJ, aK, aL, Y int32
	var aM, B, C, Z, aN, o, aO, aP, bO, bP, aa, ab, D, aQ, i, bQ int32
	var E, aR, bR, ac, bS, bT, aS, aT, bU, ad, bV, aU, ae, aV, aW, aX int32
	var F, aY, g, bW, aZ, bX, p, bY, bZ, f, b0, b1, G, b2, q, b3 int32
	var a0, b4, b5, a1, a2, a3, a4, b6, a5, b7, a6, a7, a8, af, a9, ag int32
	var ba, bb, H, bc, I, ah, r, bd, be, b8, b9, ai, aj, J, bf, j int32
	var ca, K, bg, cb, ak, cc, cd, bh, bi, ce, al, cf, bj, bk, am, bl int32
	var bm, an, cg, bn, ch int32
	L = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if ao <= L {
	} else {
		ap = *(*int32)(unsafe.Add(a, uint32(l3)))
		aq = 1
		ar = int32(uint32(ao-aq) >> (uint(aq) % 32))
		N = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		O = N - 2
		if O == 0 {
			s = l2 - 4
			as = ar + 1
			t = ap
			for {
				b = 4
				at = s + b
				u = *(*int32)(unsafe.Add(a, uint32(at)))
				bo = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
				au = *(*int32)(unsafe.Add(a, uint32(s)))
				bp = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
				v = *(*int32)(unsafe.Add(a, uint32(t)))
				bq = int32(*(*uint16)(unsafe.Add(a, uint32(au)+2)))
				br = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
				d = 3
				P = bq + br*d
				w = 2
				bs = int32(uint32(P<<(uint(w)%32)+b) >> (uint(b) % 32))
				*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(bs)
				Q = bp + bo*d
				h = 8
				bt = int32(uint32(Q<<(uint(w)%32)+h) >> (uint(b) % 32))
				*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bt)
				bu = int32(uint32(Q+P*d+h) >> (uint(b) % 32))
				*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(bu)
				av = 7
				bv = int32(uint32(Q*d+P+av) >> (uint(b) % 32))
				*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(bv)
				aw = *(*int32)(unsafe.Add(a, uint32(s+h)))
				bw = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+2)))
				bx = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
				x = *(*int32)(unsafe.Add(a, uint32(t+b)))
				by = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
				bz = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
				R = by + bz*d
				bA = int32(uint32(R<<(uint(w)%32)+h) >> (uint(b) % 32))
				*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bA)
				S = bw + bx*d
				bB = int32(uint32(S<<(uint(w)%32)+b) >> (uint(b) % 32))
				*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(bB)
				bC = int32(uint32(R*d+S+av) >> (uint(b) % 32))
				*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(bC)
				bD = int32(uint32(R+S*d+h) >> (uint(b) % 32))
				*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(bD)
				ax = as - 1
				if ax != 0 {
					s = at
					as = ax
					t = t + h
					continue
				}
				break
				break
			}
		} else {
			y = N - 3
			ay = N & 1
			z = L
			T = L
			for {
				U = 2
				V = l2 + z<<(uint(U)%32)
				k = 4
				l = *(*int32)(unsafe.Add(a, uint32(V-k)))
				bE = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
				c = *(*int32)(unsafe.Add(a, uint32(V)))
				bF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
				az = ap + T<<(uint(U)%32)
				e = *(*int32)(unsafe.Add(a, uint32(az)))
				bG = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
				bH = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
				W = 3
				A = bG + bH*W
				bI = int32(uint32(A<<(uint(U)%32)+8) >> (uint(k) % 32))
				*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bI)
				n = bE + bF*W
				bJ = int32(uint32(n+A*W+7) >> (uint(k) % 32))
				*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(bJ)
				aA = e + k
				aB = c + k
				if ay == 0 {
					aI = l + 4
					X = n
					aJ = A
					aK = O
					aL = e
					Y = aA
					aM = aB
				} else {
					bK = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
					bL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
					aC = 3
					aD = n * aC
					aE = 8
					aF = 4
					bM = int32(uint32(A+aD+aE) >> (uint(aF) % 32))
					*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bM)
					aG = bK + bL*aC
					bN = int32(uint32(aD+aG+7) >> (uint(aF) % 32))
					*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(bN)
					aH = 6
					aI = l + aH
					X = aG
					aJ = n
					aK = y
					aL = aA
					Y = e + aE
					aM = c + aH
				}
				if y != 0 {
					B = aM
					C = aI
					Z = X
					aN = aJ
					o = Y - 8
					aO = aK
					aP = aL
					for {
						bO = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
						bP = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
						aa = 8
						ab = o + aa
						D = 3
						aQ = Z * D
						i = 4
						bQ = int32(uint32(aN+aQ+aa) >> (uint(i) % 32))
						*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(bQ)
						E = bO + bP*D
						aR = 7
						bR = int32(uint32(aQ+E+aR) >> (uint(i) % 32))
						*(*uint16)(unsafe.Add(a, uint32(aP)+6)) = uint16(bR)
						ac = 2
						bS = int32(*(*uint16)(unsafe.Add(a, uint32(C+ac))))
						bT = int32(*(*uint16)(unsafe.Add(a, uint32(B+ac))))
						aS = o + 12
						aT = E * D
						bU = int32(uint32(Z+aT+aa) >> (uint(i) % 32))
						*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(bU)
						ad = bS + bT*D
						bV = int32(uint32(aT+ad+aR) >> (uint(i) % 32))
						*(*uint16)(unsafe.Add(a, uint32(o+14))) = uint16(bV)
						aU = aO - ac
						if aU != 0 {
							B = B + i
							C = C + i
							Z = ad
							aN = E
							o = ab
							aO = aU
							aP = aS
							continue
						}
						break
						break
					}
					ae = ad
					aV = E
					aW = ab
					aX = o + 16
				} else {
					ae = X
					aV = n
					aW = e
					aX = Y
				}
				F = 3
				aY = 8
				g = 4
				bW = int32(uint32(aV+ae*F+aY) >> (uint(g) % 32))
				*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(bW)
				aZ = 2
				bX = int32(uint32(ae<<(uint(aZ)%32)+g) >> (uint(g) % 32))
				*(*uint16)(unsafe.Add(a, uint32(aW)+10)) = uint16(bX)
				p = *(*int32)(unsafe.Add(a, uint32(V+g)))
				bY = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
				bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
				f = *(*int32)(unsafe.Add(a, uint32(az)+4))
				b0 = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
				b1 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
				G = b0 + b1*F
				b2 = int32(uint32(G<<(uint(aZ)%32)+aY) >> (uint(g) % 32))
				*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(b2)
				q = bY + bZ*F
				b3 = int32(uint32(q+G*F+7) >> (uint(g) % 32))
				*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(b3)
				a0 = f + g
				if ay == 0 {
					a7 = aB
					a8 = G
					af = q
					a9 = f
					ag = a0
					ba = O
					bb = p + 4
				} else {
					b4 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
					b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
					a1 = 3
					a2 = q * a1
					a3 = 8
					a4 = 4
					b6 = int32(uint32(G+a2+a3) >> (uint(a4) % 32))
					*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(b6)
					a5 = b4 + b5*a1
					b7 = int32(uint32(a2+a5+7) >> (uint(a4) % 32))
					*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(b7)
					a6 = 6
					a7 = c + a6
					a8 = q
					af = a5
					a9 = a0
					ag = f + a3
					ba = y
					bb = p + a6
				}
				if y != 0 {
					H = a7
					bc = a8
					I = bb
					ah = af
					r = ag - 8
					bd = a9
					be = ba
					for {
						b8 = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
						b9 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
						ai = 8
						aj = r + ai
						J = 3
						bf = ah * J
						j = 4
						ca = int32(uint32(bc+bf+ai) >> (uint(j) % 32))
						*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(ca)
						K = b8 + b9*J
						bg = 7
						cb = int32(uint32(bf+K+bg) >> (uint(j) % 32))
						*(*uint16)(unsafe.Add(a, uint32(bd)+6)) = uint16(cb)
						ak = 2
						cc = int32(*(*uint16)(unsafe.Add(a, uint32(I+ak))))
						cd = int32(*(*uint16)(unsafe.Add(a, uint32(H+ak))))
						bh = r + 12
						bi = K * J
						ce = int32(uint32(ah+bi+ai) >> (uint(j) % 32))
						*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(ce)
						al = cc + cd*J
						cf = int32(uint32(bi+al+bg) >> (uint(j) % 32))
						*(*uint16)(unsafe.Add(a, uint32(r+14))) = uint16(cf)
						bj = be - ak
						if bj != 0 {
							H = H + j
							bc = K
							I = I + j
							ah = al
							r = aj
							bd = bh
							be = bj
							continue
						}
						break
						break
					}
					bk = K
					am = al
					bl = aj
					bm = r + 16
				} else {
					bk = q
					am = af
					bl = f
					bm = ag
				}
				an = 4
				cg = int32(uint32(bk+am*3+8) >> (uint(an) % 32))
				*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(cg)
				bn = 2
				ch = int32(uint32(am<<(uint(bn)%32)+an) >> (uint(an) % 32))
				*(*uint16)(unsafe.Add(a, uint32(bl)+10)) = uint16(ch)
				if z != ar {
					z = z + 1
					T = T + bn
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn23595(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, ai, b, aj, p, ak, al, L, am, an, ao, N, q, l, r, O int32
	var f, P, ap, aq, s, Q, R, S, t, ar, u, as, v, T, at, au int32
	var av, aw, ax, w, U, ay, az, aA, aB, aC, x, V, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, y, W, aQ, aR, aS, aT, aU int32
	var z, X, aV, aW, aX, aY, aZ, e, a0, A, a1, c, g, Y, Z, B int32
	var C, aa, a2, n, ab, a3, a4, a5, a6, a7, a8, D, ac, a9, E, ad int32
	var ba, F, G, bb, bc, bd, be, bf, h, i, d, bg, bh, bi, bj, ae int32
	var o, H, bk, bl, bm, bn, bo, bp, bq, I, br, bs, bt, bu, bv, af int32
	var bw, ag, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var j, bL, bM, bN, bO, bP, J, bQ, bR, bS, K, bT, bU, bV, bW, bX int32
	var bY, ah, bZ, b0 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = aw, aB, aG, aL, aT, aY, a6, bd, bn, bu, bA, bF
	k = 0
	ai = m.G0
	b = ai - 160
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k < aj {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		goto k
	}
l:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak == 1 {
		goto m
	}
	N = p
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 113
	if q < N {
		goto o
	}
p:
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if bZ == 0 {
		goto e
	}
	ag = 9225414
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	bx = Fn27955(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bA = Fn25397(m, b+104, by, bz, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	Fn23599(m, b+24, b0, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bF = Fn25397(m, b+104, bD, bE, l1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if bH == 0 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25407(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
e:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bK {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if j == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn24872(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	J = Fn25405(m, j+1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = J
	if J != 0 {
		goto r
	}
s:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bR != 0 {
		goto i
	}
d:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if bV == 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn25407(m, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
c:
	m.G0 = b + 160
	return
k:
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if bY == 0 {
		goto c
	}
	goto l
m:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = 0
	Fn25994(m, al, p, 4, 16113, L, L, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < an {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = ao
	goto n
a:
	return
o:
	l = 0
	r = k
	O = 1
	f = k
	P = k
t:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+l)))
	s = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if O == 0 {
		goto u
	}
	R = 0
	S = base.B2i32(R <= s)
	t = base.B2i32(s < R) | r
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ar {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+156))
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if as == 2 {
		goto w
	}
	if t&1 != 0 {
		goto x
	}
	if u == 0 {
		e = f
		goto b
	}
	z = b + 8
	X = 9225772
	*(*int32)(unsafe.Add(a, uint32(z))) = X
	aV = Fn27955(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = Fn25397(m, b+104, aW, aX, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = f
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(a0+l)))
	a1 = m.G0
	c = a1 - 48
	m.G0 = c
	g = b + 104
	Y = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Z = Y >> 31
	B = Y ^ Z - Z
	switch B - 1 {
	case 0:
		goto j
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	if uint32(B) <= 15 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
f:
	m.G0 = c + 48
	af = P + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if af < bw {
		l = l + 4
		r = t
		O = S
		f = e
		P = af
		goto t
	}
	if e != 0 {
		goto e
	}
	goto p
u:
	Q = 0
	S = Q
	t = base.B2i32(Q <= s) & r
	goto v
w:
	if u == 0 {
		e = f
		goto b
	}
	v = b + 96
	T = 9225479
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	at = Fn27955(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = at
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aw = Fn25397(m, b+104, au, av, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = f
	goto b
x:
	if u == 0 {
		goto B
	}
	x = b + 80
	V = 9225414
	*(*int32)(unsafe.Add(a, uint32(x))) = V
	aD = Fn27955(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aG = Fn25397(m, b+104, aE, aF, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
C:
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if ah == 0 {
		e = f
		goto b
	}
	Fn23599(m, b+24, ah, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = Fn25397(m, b+104, aJ, aK, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if aN != 0 {
		goto D
	}
E:
	y = b + 16
	W = 9225772
	*(*int32)(unsafe.Add(a, uint32(y))) = W
	aQ = Fn27955(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aT = Fn25397(m, b+104, aR, aS, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = 1
	goto b
B:
	w = b + 88
	U = 9225415
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	ay = Fn27955(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aB = Fn25397(m, b+104, az, aA, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto C
D:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25407(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto E
j:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bf {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if h != 30 {
		goto F
	}
G:
	bp = *(*int32)(unsafe.Add(a, _consts[101]))
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	I = *(*int32)(unsafe.Add(a, uint32(bp+bq<<2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		goto H
	}
	br = Fn27955(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = br
I:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = Fn25397(m, g, bs, bt, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto f
g:
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	bd = Fn25397(m, g, bb, bc, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto j
y:
	E = c + 40
	ad = 9225471
	*(*int32)(unsafe.Add(a, uint32(E))) = ad
	ba = Fn27955(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ba
	F = c + 44
	G = E
	goto g
z:
	C = c + 32
	aa = 9225491
	*(*int32)(unsafe.Add(a, uint32(C))) = aa
	a2 = Fn27955(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = a2
	F = c + 36
	G = C
	goto g
A:
	n = c + 24
	ab = 8423761
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	a3 = Fn27955(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a6 = Fn25397(m, g, a4, a5, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn25401(m, g, base.I64_extend_i32_u(B), l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	D = c + 16
	ac = 9225772
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	a9 = Fn27955(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a9
	F = c + 20
	G = D
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
	goto f
F:
	i = c + 8
	d = 0
K:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	if h != bg {
		goto L
	}
	o = d + 23908864
h:
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H == 0 {
		goto M
	}
	bk = Fn27955(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bk
N:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bn = Fn25397(m, g, bl, bm, l1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto G
O:
	o = d + 23908872
	goto h
P:
	o = d + 23908880
	goto h
Q:
	o = d + 23908888
	goto h
L:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	if bh == h {
		goto O
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	if bi == h {
		goto P
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	if bj == h {
		goto Q
	}
	ae = d + 32
	if ae != 256 {
		d = ae
		goto K
	}
	goto J
M:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	goto N
H:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto I
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto d
r:
	if j != 0 {
		goto R
	}
S:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(bS+j))) = uint8(K)
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if base.B2i32(bT == K)^base.B2i32(bU != K) != 0 {
		goto d
	}
	goto i
q:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn24872(m, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto s
R:
	base.MemoryCopy(m, J, bN, j)
	goto S
}
func Fn24867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aV, d, aW, aX, aY, aZ, ah, a0, ai, a1, a2, aj, a3, ak, v int32
	var a4, al, am, a5, w, p, a6, j, a7, O, a8, x, a9, ba, bb, bc int32
	var an, P, bd, y, q, ao, be, ap, z, bf, Q, bg, bh, R, bi, aq int32
	var bj, A, bk, bl, ar, bm, S, bn, bo, bp, as, r, bq, br, T, at int32
	var U, au, bs, B, bt, V, C, W, av, aw, ax, D, bu, ay, bv, az int32
	var aA, bw, aB, X, s, bx, b, by, Y, E, bz, bA, i, bB, bC, bD int32
	var Z, bE, bF, aC, aD, bG, bH, bI, bJ, bK, F, bL, bM, aE, bN, e int32
	var aa, k, bO, aF, ab, G, ac, bP, bQ, bR, t, bS, u, H, bT, aG int32
	var aH, aI, aJ, aK, I, J, aL, K, bU, aM, L, bV, aN, ad, aO, bW int32
	var bX, bY, aP, f, g, l, bZ, b0, b1, ae, af, aQ, b2, b3, aR, b4 int32
	var n, b5, c, aS, b6, b7, aT, b8, b9, ca, cb, cc, cd, ce, cf, N int32
	var cg, aU, ag, ch, o int32
	_ = a9
	h = 0
	aV = m.G0
	d = aV - 432
	m.G0 = d
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < aW {
		o = h
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, _consts[106]))
	if aX == 2 {
		goto h
	}
	aY = Fn26496(m, 25705204)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto h
	}
	ah = Fn26366(m, 16952, 16953, 0, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ai {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = 16992
	Fn24923(m, 16, 16993)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = a2
o:
	*(*int32)(unsafe.Add(a, _consts[108])) = aj
	Fn26497(m, 25705204)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
p:
	v = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v < a4 {
		o = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = d + 160
	al = d + 156
	am = 128
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if w < 0 {
		goto q
	}
	p = w >> 5
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a6 <= 0 {
		goto s
	}
i:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bb {
		o = v
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if an < 0 {
		goto t
	}
	P = an >> 5
u:
	bd = 0
	*(*uint16)(unsafe.Add(a, uint32(d+160+P<<1))) = uint16(bd)
	y = d + 160
	q = P
v:
	if q < 0 {
		goto w
	}
	if q == 0 {
		goto x
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	ap = q - 1
	z = be
y:
	if uint32(z) <= 127 {
		goto z
	}
A:
	Q = 0
j:
	if Q == 0 {
		goto B
	}
	Fn26494(m, 25705128)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[107]))
	R = Fn26376(m, bh, d+160)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if R == 0 {
		goto C
	}
	if R != 23940004 {
		goto D
	}
	aU = 0
E:
	ag = aU
k:
	ch = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn27779(m, ch)
	a = m.M
	o = ag
c:
	m.G0 = d + 432
	return o
h:
	ak = *(*int32)(unsafe.Add(a, _consts[108]))
	if ak <= 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	o = 0
	goto c
a:
	return 0
n:
	*(*int32)(unsafe.Add(a, _consts[107])) = 0
	aj = ai
	goto o
q:
	p = a5
	goto r
s:
	if w&1 != 0 {
		goto F
	}
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	if j != 0 {
		goto G
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto i
G:
	if p <= 0 {
		x = j
		goto e
	}
	if am < p {
		x = j
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w&2 != 0 {
		goto H
	}
	O = a7
I:
	if O == j {
		x = j
		goto e
	}
	Fn26902(m, j, O, p)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	x = a8
e:
	a9 = Fn26906(m, x, am, p, l1)
	a = m.M
	goto i
H:
	O = l0 + 6
	goto I
t:
	P = bc
	goto u
w:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if ao != 0 {
		ap = q
		z = ao
		goto y
	}
	Q = 1
	goto j
x:
	Q = 1
	goto j
z:
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>3)&8188)+uint32(_consts[110])))
	if int32(uint32(bf)>>(uint(z)%32))&1 != 0 {
		y = y + 2
		q = ap
		goto v
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	o = v
	goto c
C:
	aq = Fn26805(m, 8816862, 8546970, l1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	A = Fn26792(m, aq, 23939992, aq, l1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bl {
		goto f
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(ar) <= 31 {
		goto J
	}
	S = 0
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = base.I32_extend16_s(ar)
	if as < S {
		goto K
	}
	r = as >> 5
L:
	if uint32(r-124) <= 4294967165 {
		goto M
	}
	T = 0
	at = 16
	U = d + at | 5
	au = 124
	bs = m.G0
	B = bs - at
	m.G0 = B
	if U == 0 {
		az = T
		goto N
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if V < 0 {
		goto O
	}
	C = V >> 5
P:
	if T < C {
		goto Q
	}
	W = C
R:
	av = C - W
	if r < av {
		goto S
	}
	aw = av
T:
	ax = 0
	if ax <= r {
		goto U
	}
	D = ax
V:
	if D <= au {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	bv = Fn26907(m, U, au, D, B+12)
	a = m.M
	az = bv
N:
	m.G0 = B + 16
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(az+d+21))) = uint8(aA)
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aA < bw {
		N = S
		goto g
	}
Y:
	aB = 16
	X = d + aB
	s = 0
	bx = m.G0
	b = bx - aB
	m.G0 = b
	if A == s {
		c = h
		goto b
	}
	if X == 0 {
		c = h
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if by == 0 {
		c = h
		goto b
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	E = Fn26792(m, A, X, Y, b+12)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < bA {
		c = h
		goto b
	}
	i = Fn25405(m, 8)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if i == 0 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	bC = Fn26794(m, E, 8514385, b+8, b+12)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Z = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aC = base.B2i32(bE != Z) & base.B2i32(bF <= Z)
	if aC != 0 {
		goto Z
	}
	aD = Z
aa:
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	bG = Fn26794(m, E, 8876265, b+8, b+12)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < bI {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bJ == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bG
ab:
	F = Fn26792(m, E, 8527181, 0, b+12)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < bM {
		goto ac
	}
	aE = 1
	if F == 0 {
		goto ad
	}
	bN = *(*int32)(unsafe.Add(a, uint32(F)+108))
	e = bN
ae:
	if e <= 0 {
		f = s
		g = e
		l = aE
		goto d
	}
	aa = e << 2
	k = Fn25405(m, aa)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if k == 0 {
		f = s
		g = e
		l = aE
		goto d
	}
	if aa != 0 {
		goto af
	}
ag:
	aF = 0
	ab = s
	G = k
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ac = Fn26782(m, F, ab, b+8, b+12)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < bQ {
		goto ai
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = Fn25405(m, bR+1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = t
	if t == 0 {
		goto aj
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u <= 0 {
		goto m
	}
	if u&1 != 0 {
		goto ak
	}
	aI = ac
	aJ = t
	aK = u
al:
	if u == 1 {
		goto m
	}
	I = aI
	J = aJ
	aL = aK + 2
am:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if uint32(K) <= 127 {
		goto an
	}
ao:
	aM = 0
ap:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aM)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(I+2))))
	if uint32(L) <= 127 {
		goto aq
	}
ar:
	aN = 0
as:
	*(*uint8)(unsafe.Add(a, uint32(J+1))) = uint8(aN)
	ad = 2
	aO = aL - ad
	if ad < aO {
		I = I + 4
		J = J + ad
		aL = aO
		goto am
	}
m:
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(bW+bX))) = uint8(bY)
	aP = ab + 1
	if e != aP {
		ab = aP
		G = G + 4
		goto ah
	}
	f = k
	g = e
	l = 1
d:
	Fn26767(m, F)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn26767(m, E)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if l == 0 {
		goto at
	}
	n = Fn25405(m, 16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if n == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(n))) = 23940088
	c = n
b:
	m.G0 = b + 16
	aS = Fn25330(m, l0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if aS != 0 {
		goto av
	}
	if c == 0 {
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	m.T0[ce].(func(*base.Module, int32))(m, c)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
f:
	N = 0
g:
	Fn26767(m, A)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ag = N
	goto k
J:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bm)
	goto Y
K:
	r = bp
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bq)
	Fn26767(m, A)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ag = S
	goto k
O:
	C = bt
	goto P
Q:
	W = T
	goto R
S:
	aw = r
	goto T
U:
	D = aw
	goto V
W:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V&2 != 0 {
		goto aw
	}
	ay = bu
ax:
	Fn26399(m, W<<1+ay, U, D)
	a = m.M
	goto X
aw:
	ay = l0 + 6
	goto ax
Z:
	aD = bC
	goto aa
l:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	if aC != 0 {
		goto ab
	}
	Fn25407(m, i)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c = 0
	goto b
ac:
	f = s
	g = 0
	l = 1
	goto d
ad:
	e = 0
	goto ae
af:
	base.MemoryFill(m, k, int32(0), aa)
	goto ag
ai:
	f = k
	g = e
	l = aF
	goto d
aj:
	f = k
	g = e
	l = aF
	goto d
ak:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if uint32(H) <= 127 {
		goto ay
	}
az:
	aG = 0
aA:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aG)
	aH = 1
	aI = ac + 2
	aJ = t + aH
	aK = u - aH
	goto al
ay:
	bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>3)&8188)+uint32(_consts[110])))
	if int32(uint32(bT)>>(uint(H)%32))&1 != 0 {
		aG = H
		goto aA
	}
	goto az
an:
	bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>3)&8188)+uint32(_consts[110])))
	if int32(uint32(bU)>>(uint(K)%32))&1 != 0 {
		aM = K
		goto ap
	}
	goto ao
aq:
	bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>3)&8188)+uint32(_consts[110])))
	if int32(uint32(bV)>>(uint(L)%32))&1 != 0 {
		aN = L
		goto as
	}
	goto ar
at:
	Fn25407(m, i)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ae = 0
	if f == ae {
		c = ae
		goto b
	}
	if 0 < g {
		goto aB
	}
aC:
	Fn25407(m, f)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	c = ae
	goto b
aB:
	af = f
	aQ = g
aD:
	b2 = *(*int32)(unsafe.Add(a, uint32(af)))
	Fn25407(m, b2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aR = aQ - 1
	if aR != 0 {
		af = af + 4
		aQ = aR
		goto aD
	}
	goto aC
au:
	c = 0
	goto b
av:
	b7 = *(*int32)(unsafe.Add(a, _consts[107]))
	if c != 0 {
		goto aE
	}
	aT = 23940004
aF:
	Fn26378(m, b7, aS, aT, l1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if c == 0 {
		N = c
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b9 <= 0 {
		N = c
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	m.T0[cb].(func(*base.Module, int32))(m, c)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto f
aE:
	aT = c
	goto aF
D:
	aU = R
	goto E
}
func Fn27328(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b3, b, b4, b5, b6, b7, b8, b9, ca, cb, p, q, r, s, z, A int32
	var B, cc, C, D, c, cd, E, F, ce, G, H, cf, I, J, K, cg int32
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, t int32
	var u, L, N, O, cw, P, Q, d, cx, R, S, cy, T, U, cz, V int32
	var W, X, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, v, w, Y, Z, aa, cQ, ab, ac, e, cR, ad, ae, cS, af int32
	var ag, cT, ah, ai, aj, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, x, y, ak, al, am, da, an, ao, f, db, ap int32
	var aq, dc, ar, as, dd, at, au, av, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, aw, ax, ay, du, az, aA, g, dv int32
	var aB, aC, dw, aD, aE, dx, aF, aG, aH, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, aI, aJ, aK, dO, aL, aM, h int32
	var dP, aN, aO, dQ, aP, aQ, dR, aR, aS, aT, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, aU, aV int32
	var aW, ec, aX, aY, i, ed, aZ, a0, ee, a1, a2, ef, a3, a4, a5, eg int32
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, a6 int32
	var a7, a8, ew, a9, ba, j, ex, bb, bc, ey, bd, be, ez, bf, bg, bh int32
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int32
	var bi, bj, bk, eQ, bl, bm, k, eR, bn, bo, eS, bp, bq, eT, br, bs int32
	var bt, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, bu, bv, bw, fa, bx, by, l, fb, bz, bA, fc, bB, bC, fd, bD int32
	var bE, bF, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int32
	var fs, ft, bG, bH, bI, fu, bJ, bK, n, fv, bL, bM, fw, bN, bO, fx int32
	var bP, bQ, bR, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK int32
	var fL, fM, fN, bS, bT, fO, bU, bV, o, fP, bW, bX, fQ, bY, bZ, fR int32
	var b0, b1, b2, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs int64
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI int64
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int64
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int64
	var hf, hg, hh, hi, hj, hk, hl, hm int64
	b3 = m.G0
	b = b3 - 416
	m.G0 = b
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = l1 + 88
	gc = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gc
	q = l1 + 80
	gd = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gd
	r = l1 - -64
	ge = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ge
	s = l1 + 72
	gf = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gh
	z = b + 384
	A = b + 368
	B = b + 352
	cc = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(A)+12))
	D = 22
	c = 1020
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(D)%32))&c)+uint32(_consts[113])))
	E = *(*int32)(unsafe.Add(a, uint32(A)+8))
	F = 14
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(F)%32))&c)+uint32(_consts[114])))
	G = *(*int32)(unsafe.Add(a, uint32(A)+4))
	H = 6
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(H)%32))&c)+uint32(_consts[115])))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	J = 255
	K = 2
	cg = *(*int32)(unsafe.Add(a, uint32(I&J<<(uint(K)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(z))) = cc ^ (cd ^ (ce ^ (cf ^ cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(D)%32))&c)+uint32(_consts[113])))
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(F)%32))&c)+uint32(_consts[114])))
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(H)%32))&c)+uint32(_consts[115])))
	cl = *(*int32)(unsafe.Add(a, uint32(G&J<<(uint(K)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ch ^ (ci ^ (cj ^ (ck ^ cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(D)%32))&c)+uint32(_consts[113])))
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(F)%32))&c)+uint32(_consts[114])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(H)%32))&c)+uint32(_consts[115])))
	cq = *(*int32)(unsafe.Add(a, uint32(E&J<<(uint(K)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cm ^ (cn ^ (co ^ (cp ^ cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(D)%32))&c)+uint32(_consts[113])))
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(F)%32))&c)+uint32(_consts[114])))
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(H)%32))&c)+uint32(_consts[115])))
	cv = *(*int32)(unsafe.Add(a, uint32(C&J<<(uint(K)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cr ^ (cs ^ (ct ^ (cu ^ cv)))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(p))) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(q))) = gj
	t = l1 + 48
	gk = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gk
	u = l1 + 56
	gl = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gn
	L = b + 384
	N = b + 336
	O = b + 320
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Q = 22
	d = 1020
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(Q)%32))&d)+uint32(_consts[113])))
	R = *(*int32)(unsafe.Add(a, uint32(N)+8))
	S = 14
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(S)%32))&d)+uint32(_consts[114])))
	T = *(*int32)(unsafe.Add(a, uint32(N)+4))
	U = 6
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(U)%32))&d)+uint32(_consts[115])))
	V = *(*int32)(unsafe.Add(a, uint32(N)))
	W = 255
	X = 2
	cA = *(*int32)(unsafe.Add(a, uint32(V&W<<(uint(X)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(L))) = cw ^ (cx ^ (cy ^ (cz ^ cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Q)%32))&d)+uint32(_consts[113])))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(S)%32))&d)+uint32(_consts[114])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(U)%32))&d)+uint32(_consts[115])))
	cF = *(*int32)(unsafe.Add(a, uint32(T&W<<(uint(X)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cB ^ (cC ^ (cD ^ (cE ^ cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(Q)%32))&d)+uint32(_consts[113])))
	cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(S)%32))&d)+uint32(_consts[114])))
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(U)%32))&d)+uint32(_consts[115])))
	cK = *(*int32)(unsafe.Add(a, uint32(R&W<<(uint(X)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cG ^ (cH ^ (cI ^ (cJ ^ cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(Q)%32))&d)+uint32(_consts[113])))
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(S)%32))&d)+uint32(_consts[114])))
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(U)%32))&d)+uint32(_consts[115])))
	cP = *(*int32)(unsafe.Add(a, uint32(P&W<<(uint(X)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cL ^ (cM ^ (cN ^ (cO ^ cP)))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(s))) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(r))) = gq
	v = l1 + 32
	gr = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gr
	w = l1 + 40
	gs = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gu
	Y = b + 384
	Z = b + 304
	aa = b + 288
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ac = 22
	e = 1020
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ac)%32))&e)+uint32(_consts[113])))
	ad = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ae = 14
	cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ae)%32))&e)+uint32(_consts[114])))
	af = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ag = 6
	cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ag)%32))&e)+uint32(_consts[115])))
	ah = *(*int32)(unsafe.Add(a, uint32(Z)))
	ai = 255
	aj = 2
	cU = *(*int32)(unsafe.Add(a, uint32(ah&ai<<(uint(aj)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cQ ^ (cR ^ (cS ^ (cT ^ cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ac)%32))&e)+uint32(_consts[113])))
	cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ae)%32))&e)+uint32(_consts[114])))
	cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ag)%32))&e)+uint32(_consts[115])))
	cZ = *(*int32)(unsafe.Add(a, uint32(af&ai<<(uint(aj)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cV ^ (cW ^ (cX ^ (cY ^ cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ac)%32))&e)+uint32(_consts[113])))
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ae)%32))&e)+uint32(_consts[114])))
	c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ag)%32))&e)+uint32(_consts[115])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ad&ai<<(uint(aj)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = c0 ^ (c1 ^ (c2 ^ (c3 ^ c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ac)%32))&e)+uint32(_consts[113])))
	c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ae)%32))&e)+uint32(_consts[114])))
	c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ag)%32))&e)+uint32(_consts[115])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ab&ai<<(uint(aj)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c5 ^ (c6 ^ (c7 ^ (c8 ^ c9)))
	gv = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(u))) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(t))) = gw
	x = l1 + 16
	gx = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gx
	y = l1 + 24
	gy = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gA
	ak = b + 384
	al = b + 272
	am = b + 256
	da = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ao = 22
	f = 1020
	db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ao)%32))&f)+uint32(_consts[113])))
	ap = *(*int32)(unsafe.Add(a, uint32(al)+8))
	aq = 14
	dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(aq)%32))&f)+uint32(_consts[114])))
	ar = *(*int32)(unsafe.Add(a, uint32(al)+4))
	as = 6
	dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(as)%32))&f)+uint32(_consts[115])))
	at = *(*int32)(unsafe.Add(a, uint32(al)))
	au = 255
	av = 2
	de = *(*int32)(unsafe.Add(a, uint32(at&au<<(uint(av)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(ak))) = da ^ (db ^ (dc ^ (dd ^ de)))
	df = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(ao)%32))&f)+uint32(_consts[113])))
	dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(aq)%32))&f)+uint32(_consts[114])))
	di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(as)%32))&f)+uint32(_consts[115])))
	dj = *(*int32)(unsafe.Add(a, uint32(ar&au<<(uint(av)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = df ^ (dg ^ (dh ^ (di ^ dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(am)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(ao)%32))&f)+uint32(_consts[113])))
	dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(aq)%32))&f)+uint32(_consts[114])))
	dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(as)%32))&f)+uint32(_consts[115])))
	do = *(*int32)(unsafe.Add(a, uint32(ap&au<<(uint(av)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = dk ^ (dl ^ (dm ^ (dn ^ do)))
	dp = *(*int32)(unsafe.Add(a, uint32(am)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(ao)%32))&f)+uint32(_consts[113])))
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(aq)%32))&f)+uint32(_consts[114])))
	ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(as)%32))&f)+uint32(_consts[115])))
	dt = *(*int32)(unsafe.Add(a, uint32(an&au<<(uint(av)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = dp ^ (dq ^ (dr ^ (ds ^ dt)))
	gB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(w))) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(v))) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gG
	aw = b + 384
	ax = b + 240
	ay = b + 224
	du = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	aA = 22
	g = 1020
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aA)%32))&g)+uint32(_consts[113])))
	aB = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aC = 14
	dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aC)%32))&g)+uint32(_consts[114])))
	aD = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	aE = 6
	dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aE)%32))&g)+uint32(_consts[115])))
	aF = *(*int32)(unsafe.Add(a, uint32(ax)))
	aG = 255
	aH = 2
	dy = *(*int32)(unsafe.Add(a, uint32(aF&aG<<(uint(aH)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(aw))) = du ^ (dv ^ (dw ^ (dx ^ dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aA)%32))&g)+uint32(_consts[113])))
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aC)%32))&g)+uint32(_consts[114])))
	dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aE)%32))&g)+uint32(_consts[115])))
	dD = *(*int32)(unsafe.Add(a, uint32(aD&aG<<(uint(aH)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = dz ^ (dA ^ (dB ^ (dC ^ dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aA)%32))&g)+uint32(_consts[113])))
	dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aC)%32))&g)+uint32(_consts[114])))
	dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aE)%32))&g)+uint32(_consts[115])))
	dI = *(*int32)(unsafe.Add(a, uint32(aB&aG<<(uint(aH)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = dE ^ (dF ^ (dG ^ (dH ^ dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aA)%32))&g)+uint32(_consts[113])))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aC)%32))&g)+uint32(_consts[114])))
	dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aE)%32))&g)+uint32(_consts[115])))
	dN = *(*int32)(unsafe.Add(a, uint32(az&aG<<(uint(aH)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = dJ ^ (dK ^ (dL ^ (dM ^ dN)))
	gH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(y))) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(x))) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gM
	aI = b + 384
	aJ = b + 208
	aK = b + 192
	dO = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aM = 22
	h = 1020
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aM)%32))&h)+uint32(_consts[113])))
	aN = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aO = 14
	dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aO)%32))&h)+uint32(_consts[114])))
	aP = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aQ = 6
	dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aQ)%32))&h)+uint32(_consts[115])))
	aR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aS = 255
	aT = 2
	dS = *(*int32)(unsafe.Add(a, uint32(aR&aS<<(uint(aT)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(aI))) = dO ^ (dP ^ (dQ ^ (dR ^ dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aM)%32))&h)+uint32(_consts[113])))
	dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aO)%32))&h)+uint32(_consts[114])))
	dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aQ)%32))&h)+uint32(_consts[115])))
	dX = *(*int32)(unsafe.Add(a, uint32(aP&aS<<(uint(aT)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = dT ^ (dU ^ (dV ^ (dW ^ dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aM)%32))&h)+uint32(_consts[113])))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aO)%32))&h)+uint32(_consts[114])))
	d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aQ)%32))&h)+uint32(_consts[115])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aN&aS<<(uint(aT)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = dY ^ (dZ ^ (d0 ^ (d1 ^ d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aM)%32))&h)+uint32(_consts[113])))
	d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aO)%32))&h)+uint32(_consts[114])))
	d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aQ)%32))&h)+uint32(_consts[115])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aL&aS<<(uint(aT)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = d3 ^ (d4 ^ (d5 ^ (d6 ^ d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ca ^ d8
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b9 ^ d9
	ea = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b8 ^ ea
	eb = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cb ^ eb
	gN = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gS
	aU = b + 384
	aV = b + 176
	aW = b + 160
	ec = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aY = 22
	i = 1020
	ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(aY)%32))&i)+uint32(_consts[113])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	a0 = 14
	ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a0)%32))&i)+uint32(_consts[114])))
	a1 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	a2 = 6
	ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a2)%32))&i)+uint32(_consts[115])))
	a3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	a4 = 255
	a5 = 2
	eg = *(*int32)(unsafe.Add(a, uint32(a3&a4<<(uint(a5)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ec ^ (ed ^ (ee ^ (ef ^ eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(aY)%32))&i)+uint32(_consts[113])))
	ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(a0)%32))&i)+uint32(_consts[114])))
	ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a2)%32))&i)+uint32(_consts[115])))
	el = *(*int32)(unsafe.Add(a, uint32(a1&a4<<(uint(a5)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = eh ^ (ei ^ (ej ^ (ek ^ el)))
	em = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	en = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(aY)%32))&i)+uint32(_consts[113])))
	eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a0)%32))&i)+uint32(_consts[114])))
	ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(a2)%32))&i)+uint32(_consts[115])))
	eq = *(*int32)(unsafe.Add(a, uint32(aZ&a4<<(uint(a5)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = em ^ (en ^ (eo ^ (ep ^ eq)))
	er = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aY)%32))&i)+uint32(_consts[113])))
	et = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a0)%32))&i)+uint32(_consts[114])))
	eu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a2)%32))&i)+uint32(_consts[115])))
	ev = *(*int32)(unsafe.Add(a, uint32(aX&a4<<(uint(a5)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = er ^ (es ^ (et ^ (eu ^ ev)))
	gT = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(p))) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(q))) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gY
	a6 = b + 384
	a7 = b + 144
	a8 = b + 128
	ew = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ba = 22
	j = 1020
	ex = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(ba)%32))&j)+uint32(_consts[113])))
	bb = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	bc = 14
	ey = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(bc)%32))&j)+uint32(_consts[114])))
	bd = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	be = 6
	ez = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(be)%32))&j)+uint32(_consts[115])))
	bf = *(*int32)(unsafe.Add(a, uint32(a7)))
	bg = 255
	bh = 2
	eA = *(*int32)(unsafe.Add(a, uint32(bf&bg<<(uint(bh)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ew ^ (ex ^ (ey ^ (ez ^ eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(ba)%32))&j)+uint32(_consts[113])))
	eD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(bc)%32))&j)+uint32(_consts[114])))
	eE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(be)%32))&j)+uint32(_consts[115])))
	eF = *(*int32)(unsafe.Add(a, uint32(bd&bg<<(uint(bh)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = eB ^ (eC ^ (eD ^ (eE ^ eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(ba)%32))&j)+uint32(_consts[113])))
	eI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(bc)%32))&j)+uint32(_consts[114])))
	eJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(be)%32))&j)+uint32(_consts[115])))
	eK = *(*int32)(unsafe.Add(a, uint32(bb&bg<<(uint(bh)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = eG ^ (eH ^ (eI ^ (eJ ^ eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(ba)%32))&j)+uint32(_consts[113])))
	eN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(bc)%32))&j)+uint32(_consts[114])))
	eO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(be)%32))&j)+uint32(_consts[115])))
	eP = *(*int32)(unsafe.Add(a, uint32(a9&bg<<(uint(bh)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = eL ^ (eM ^ (eN ^ (eO ^ eP)))
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(s))) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(r))) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g4
	bi = b + 384
	bj = b + 112
	bk = b + 96
	eQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bm = 22
	k = 1020
	eR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(bm)%32))&k)+uint32(_consts[113])))
	bn = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	bo = 14
	eS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(bo)%32))&k)+uint32(_consts[114])))
	bp = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	bq = 6
	eT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(bq)%32))&k)+uint32(_consts[115])))
	br = *(*int32)(unsafe.Add(a, uint32(bj)))
	bs = 255
	bt = 2
	eU = *(*int32)(unsafe.Add(a, uint32(br&bs<<(uint(bt)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bi))) = eQ ^ (eR ^ (eS ^ (eT ^ eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(bm)%32))&k)+uint32(_consts[113])))
	eX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(bo)%32))&k)+uint32(_consts[114])))
	eY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(bq)%32))&k)+uint32(_consts[115])))
	eZ = *(*int32)(unsafe.Add(a, uint32(bp&bs<<(uint(bt)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = eV ^ (eW ^ (eX ^ (eY ^ eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(bm)%32))&k)+uint32(_consts[113])))
	e2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(bo)%32))&k)+uint32(_consts[114])))
	e3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(bq)%32))&k)+uint32(_consts[115])))
	e4 = *(*int32)(unsafe.Add(a, uint32(bn&bs<<(uint(bt)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = e0 ^ (e1 ^ (e2 ^ (e3 ^ e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(bm)%32))&k)+uint32(_consts[113])))
	e7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(bo)%32))&k)+uint32(_consts[114])))
	e8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(bq)%32))&k)+uint32(_consts[115])))
	e9 = *(*int32)(unsafe.Add(a, uint32(bl&bs<<(uint(bt)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = e5 ^ (e6 ^ (e7 ^ (e8 ^ e9)))
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(u))) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(t))) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ha
	bu = b + 384
	bv = b + 80
	bw = b - -64
	fa = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	by = 22
	l = 1020
	fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(by)%32))&l)+uint32(_consts[113])))
	bz = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	bA = 14
	fc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(bA)%32))&l)+uint32(_consts[114])))
	bB = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bC = 6
	fd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(bC)%32))&l)+uint32(_consts[115])))
	bD = *(*int32)(unsafe.Add(a, uint32(bv)))
	bE = 255
	bF = 2
	fe = *(*int32)(unsafe.Add(a, uint32(bD&bE<<(uint(bF)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bu))) = fa ^ (fb ^ (fc ^ (fd ^ fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(by)%32))&l)+uint32(_consts[113])))
	fh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(bA)%32))&l)+uint32(_consts[114])))
	fi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(bC)%32))&l)+uint32(_consts[115])))
	fj = *(*int32)(unsafe.Add(a, uint32(bB&bE<<(uint(bF)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = ff ^ (fg ^ (fh ^ (fi ^ fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(by)%32))&l)+uint32(_consts[113])))
	fm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(bA)%32))&l)+uint32(_consts[114])))
	fn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(bC)%32))&l)+uint32(_consts[115])))
	fo = *(*int32)(unsafe.Add(a, uint32(bz&bE<<(uint(bF)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = fk ^ (fl ^ (fm ^ (fn ^ fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(by)%32))&l)+uint32(_consts[113])))
	fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(bA)%32))&l)+uint32(_consts[114])))
	fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(bC)%32))&l)+uint32(_consts[115])))
	ft = *(*int32)(unsafe.Add(a, uint32(bx&bE<<(uint(bF)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = fp ^ (fq ^ (fr ^ (fs ^ ft)))
	hb = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(w))) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(v))) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hg
	bG = b + 384
	bH = b + 48
	bI = b + 32
	fu = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bK = 22
	n = 1020
	fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(bK)%32))&n)+uint32(_consts[113])))
	bL = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	bM = 14
	fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(bM)%32))&n)+uint32(_consts[114])))
	bN = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	bO = 6
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(bO)%32))&n)+uint32(_consts[115])))
	bP = *(*int32)(unsafe.Add(a, uint32(bH)))
	bQ = 255
	bR = 2
	fy = *(*int32)(unsafe.Add(a, uint32(bP&bQ<<(uint(bR)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bG))) = fu ^ (fv ^ (fw ^ (fx ^ fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(bK)%32))&n)+uint32(_consts[113])))
	fB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(bM)%32))&n)+uint32(_consts[114])))
	fC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(bO)%32))&n)+uint32(_consts[115])))
	fD = *(*int32)(unsafe.Add(a, uint32(bN&bQ<<(uint(bR)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = fz ^ (fA ^ (fB ^ (fC ^ fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(bK)%32))&n)+uint32(_consts[113])))
	fG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(bM)%32))&n)+uint32(_consts[114])))
	fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(bO)%32))&n)+uint32(_consts[115])))
	fI = *(*int32)(unsafe.Add(a, uint32(bL&bQ<<(uint(bR)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = fE ^ (fF ^ (fG ^ (fH ^ fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(bK)%32))&n)+uint32(_consts[113])))
	fL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(bM)%32))&n)+uint32(_consts[114])))
	fM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(bO)%32))&n)+uint32(_consts[115])))
	fN = *(*int32)(unsafe.Add(a, uint32(bJ&bQ<<(uint(bR)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = fJ ^ (fK ^ (fL ^ (fM ^ fN)))
	hh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(y))) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(x))) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hm
	bS = b + 384
	bT = b + 16
	fO = *(*int32)(unsafe.Add(a, uint32(b)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bV = 22
	o = 1020
	fP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(bV)%32))&o)+uint32(_consts[113])))
	bW = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	bX = 14
	fQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(bX)%32))&o)+uint32(_consts[114])))
	bY = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bZ = 6
	fR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(bZ)%32))&o)+uint32(_consts[115])))
	b0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	b1 = 255
	b2 = 2
	fS = *(*int32)(unsafe.Add(a, uint32(b0&b1<<(uint(b2)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bS))) = fO ^ (fP ^ (fQ ^ (fR ^ fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(bV)%32))&o)+uint32(_consts[113])))
	fV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(bX)%32))&o)+uint32(_consts[114])))
	fW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(bZ)%32))&o)+uint32(_consts[115])))
	fX = *(*int32)(unsafe.Add(a, uint32(bY&b1<<(uint(b2)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = fT ^ (fU ^ (fV ^ (fW ^ fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(bV)%32))&o)+uint32(_consts[113])))
	f0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(bX)%32))&o)+uint32(_consts[114])))
	f1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(bZ)%32))&o)+uint32(_consts[115])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bW&b1<<(uint(b2)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = fY ^ (fZ ^ (f0 ^ (f1 ^ f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(bV)%32))&o)+uint32(_consts[113])))
	f5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(bX)%32))&o)+uint32(_consts[114])))
	f6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(bZ)%32))&o)+uint32(_consts[115])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bU&b1<<(uint(b2)%32))+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = f3 ^ (f4 ^ (f5 ^ (f6 ^ f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b7 ^ f8
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b6 ^ f9
	ga = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b5 ^ ga
	gb = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b4 ^ gb
	m.G0 = b + 416
	return
}
