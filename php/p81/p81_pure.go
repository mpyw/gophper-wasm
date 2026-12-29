//go:build !arm64 && !amd64

package p81

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p80"
	"unsafe"
)

func Fn1764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, bn, b, an, L, bo, aw, ax, c, d, o, ay, az, N, z, ao int32
	var g, O, Z, ap, bp, aA, aB, aC, aD, aE, aF, G, t, u, aa, aG int32
	var H, bq, aH, aI, A, br, bs, B, aJ, aK, aq, bt, ab, P, aL, aM int32
	var ac, Q, bu, aN, aO, p, aP, bv, bw, R, C, ar, h, S, ad, as int32
	var bx, aQ, aR, aS, aT, aU, aV, I, v, w, ae, af, T, by, aW, aX int32
	var x, bz, bA, J, ag, aY, k, l, aZ, a0, bB, bC, a1, a2, a3, bD int32
	var bE, bF, a4, bG, a5, a6, bH, bI, a7, bJ, bK, U, bL, ah, a8, ai int32
	var bM, a9, y, D, bN, V, bO, aj, ba, ak, bP, bb, n, E, bQ, at int32
	var al, bR, K, bS, au, bc, am, bT, bd, be, q, r, W, X, bU, f int32
	var bf, bg, bV, i, j, av, Y, bW, bh, bi, F, bj, bk, bX, bY, bl int32
	var bZ, b0, b1, b2, b3, bm, s int32
	e = 0
	bn = m.G0
	b = bn - 16
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l1) <= uint32(an) {
		c = an
		goto n
	}
	L = an
z:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aw = bo - 9
	if 23 < uint32(aw) {
		c = L
		goto n
	}
	if int32(1)<<(uint(aw)%32)&8388627 == 0 {
		c = L
		goto n
	}
	ax = L + 1
	if ax != l1 {
		L = ax
		goto z
	}
	c = l1
n:
	if l1 != c {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	s = e
d:
	m.G0 = b + 16
	return s
B:
	if l1 == F {
		goto C
	}
	bl = 0
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bZ != b0 {
		s = bl
		goto d
	}
	b1 = Fn1764(m, b+4, l1, l2, 1)
	a = m.M
	if b1 == 0 {
		s = bl
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if b2 != 0 {
		goto D
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if b3 != 0 {
		goto E
	}
	bm = 0
F:
	s = bm
	goto d
A:
	if 500 < uint32(l3) {
		goto G
	}
	d = 1
	o = c + d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ay - 91 {
	case 0:
		goto H
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto s
	case 11:
		goto I
	case 19:
		goto J
	case 25:
		goto K
	case 32:
		goto L
	default:
	}
	if ay != 34 {
		goto s
	}
	az = 4
	N = b + az
	z = 0
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(l1) <= uint32(ao) {
		t = ao
		u = z
		goto f
	}
	g = ao
M:
	O = g + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Z != 92 {
		goto N
	}
	if l1 == O {
		t = O
		u = z
		goto f
	}
	ap = g + 2
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	switch bp - 34 {
	case 0, 13, 58, 64, 68, 76, 80, 82:
		G = ap
		goto i
	default:
		t = ap
		u = z
	case 83:
		goto O
	}
f:
	*(*int32)(unsafe.Add(a, uint32(N))) = t
	aa = u
o:
	W = az
	X = aa
j:
	if X != 0 {
		f = W
		goto a
	}
	i = 1
	j = 0
b:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l1) <= uint32(av) {
		F = av
		goto p
	}
	Y = av
P:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bh = bW - 9
	if 23 < uint32(bh) {
		F = Y
		goto p
	}
	if int32(1)<<(uint(bh)%32)&8388627 == 0 {
		F = Y
		goto p
	}
	bi = Y + 1
	if bi != l1 {
		Y = bi
		goto P
	}
	F = l1
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	bj = 0
	if base.B2i32(l3 != bj)|i == bj {
		goto B
	}
	if l3 != 0 {
		goto Q
	}
	bk = 0
R:
	s = bk
	goto d
G:
	s = e
	goto d
a:
	bf = 1
	bg = l2 + f<<2
	bV = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bV + bf
	i = 0
	j = bf
	goto b
S:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if bU != 101 {
		i = d
		j = e
		goto b
	}
	f = d
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = c + base.B2i32(bK == 45)
	if uint32(l1) <= uint32(U) {
		y = U
		D = e
		goto k
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if uint32((bL-58)&255) < 246 {
		y = U
		D = e
		goto k
	}
	ah = 1
	a8 = U + ah
	if uint32(l1) <= uint32(a8) {
		goto T
	}
	ai = a8
U:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if uint32((bM-58)&255) < 246 {
		y = ai
		D = ah
		goto k
	}
	a9 = ai + 1
	if uint32(a9) < uint32(l1) {
		ai = a9
		goto U
	}
	y = l1
	D = ah
k:
	if l1 == y {
		q = y
		r = D
		goto e
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	V = y + base.B2i32(bN == 46)
	if uint32(l1) <= uint32(V) {
		n = V
		E = D
		goto l
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if uint32((bO-58)&255) < 246 {
		n = V
		E = D
		goto l
	}
	aj = 1
	ba = V + aj
	if uint32(l1) <= uint32(ba) {
		goto V
	}
	ak = ba
W:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if uint32((bP-58)&255) < 246 {
		n = ak
		E = aj
		goto l
	}
	bb = ak + 1
	if uint32(bb) < uint32(l1) {
		ak = bb
		goto W
	}
	n = l1
	E = aj
l:
	if l1 == n {
		q = n
		r = E
		goto e
	}
	if E == 0 {
		q = n
		r = E
		goto e
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bQ|32 == 101 {
		goto X
	}
	be = n
Y:
	q = be
	r = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	W = 2
	X = r
	goto j
J:
	a5 = c + 4
	if uint32(l1) < uint32(a5) {
		goto Z
	}
	a6 = a5
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if uint32(l1) <= uint32(o) {
		f = d
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bH != 117 {
		goto ab
	}
	if uint32(l1) <= uint32(c+2) {
		goto ac
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bI != 108 {
		goto ad
	}
	a7 = c + 3
	if uint32(l1) <= uint32(a7) {
		goto ae
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if bJ == 108 {
		f = d
		goto a
	}
	i = d
	j = e
	goto b
I:
	a2 = c + 5
	if uint32(l1) < uint32(a2) {
		goto af
	}
	a3 = a2
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	if uint32(l1) <= uint32(o) {
		f = d
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bD != 97 {
		goto ah
	}
	if uint32(l1) <= uint32(c+2) {
		goto ai
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bE != 108 {
		goto aj
	}
	if uint32(l1) <= uint32(c+3) {
		goto ak
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bF != 115 {
		goto al
	}
	a4 = c + 4
	if uint32(l1) <= uint32(a4) {
		goto am
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if bG == 101 {
		f = d
		goto a
	}
	i = d
	j = e
	goto b
K:
	aZ = c + 4
	if uint32(l1) < uint32(aZ) {
		goto an
	}
	a0 = aZ
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if uint32(l1) <= uint32(o) {
		f = d
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bB != 114 {
		goto ap
	}
	if uint32(l1) <= uint32(c+2) {
		goto aq
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bC != 117 {
		goto ar
	}
	a1 = c + 3
	if uint32(a1) < uint32(l1) {
		goto S
	}
	f = d
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	ac = o
as:
	if uint32(l1) <= uint32(ac) {
		k = ac
		l = e
		goto c
	}
	Q = ac
at:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aN = bu - 9
	if 23 < uint32(aN) {
		p = Q
		goto t
	}
	if int32(1)<<(uint(aN)%32)&8388627 == 0 {
		p = Q
		goto t
	}
	aO = Q + 1
	if aO != l1 {
		Q = aO
		goto at
	}
	p = l1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if l1 == p {
		k = p
		l = e
		goto c
	}
	aP = p + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bv == 125 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bw != 34 {
		goto av
	}
	R = b + 12
	C = 0
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(l1) <= uint32(ar) {
		v = ar
		w = C
		goto g
	}
	h = ar
aw:
	S = h + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ad != 92 {
		goto ax
	}
	if l1 == S {
		v = S
		w = C
		goto g
	}
	as = h + 2
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch bx - 34 {
	case 0, 13, 58, 64, 68, 76, 80, 82:
		I = as
		goto m
	default:
		v = as
		w = C
	case 83:
		goto ay
	}
g:
	*(*int32)(unsafe.Add(a, uint32(R))) = v
	ae = w
q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ae == 0 {
		k = af
		l = e
		goto c
	}
	if uint32(l1) <= uint32(af) {
		x = af
		goto r
	}
	T = af
az:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aW = by - 9
	if 23 < uint32(aW) {
		x = T
		goto r
	}
	if int32(1)<<(uint(aW)%32)&8388627 == 0 {
		x = T
		goto r
	}
	aX = T + 1
	if aX != l1 {
		T = aX
		goto az
	}
	x = l1
r:
	if l1 == x {
		k = x
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bz != 58 {
		goto aA
	}
	bA = Fn1764(m, b+12, l1, l2, l3+2)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bA == 0 {
		goto aB
	}
	if l1 == J {
		goto aC
	}
	ag = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aY == 44 {
		ac = ag
		goto as
	}
	if aY == 125 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	k = ag
	l = e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	W = 3
	X = l
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	aG = 0
	if uint32(l1) <= uint32(o) {
		P = o
		goto h
	}
	H = o
u:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aH = bq - 9
	if 23 < uint32(aH) {
		A = H
		goto v
	}
	if int32(1)<<(uint(aH)%32)&8388627 == 0 {
		A = H
		goto v
	}
	aI = H + 1
	if aI != l1 {
		H = aI
		goto u
	}
	A = l1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	if l1 == A {
		P = A
		goto h
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if br != 93 {
		goto aE
	}
	aK = A
aF:
	aq = 1
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = bt + aq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK + aq
	W = aG
	X = aq
	goto j
aG:
	t = G
	u = z
	goto f
i:
	if uint32(G) < uint32(l1) {
		g = G
		goto M
	}
	goto aG
aH:
	t = O
	u = 1
	goto f
N:
	if Z == 0 {
		goto aI
	}
	if Z == 34 {
		goto aH
	}
	G = O
	goto i
aI:
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	aa = Z
	goto o
O:
	if l1-ap < 4 {
		goto aJ
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 245 < uint32((aA-58)&255) {
		goto w
	}
	switch aA - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto w
	default:
		t = g + 3
		u = z
		goto f
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(N))) = l1
	aa = 0
	goto o
w:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if 245 < uint32((aB-58)&255) {
		goto aK
	}
	switch aB - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		t = g + 4
		u = z
		goto f
	}
aK:
	aC = g + 5
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if 245 < uint32((aD-58)&255) {
		goto aL
	}
	switch aD - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		t = aC
		u = z
		goto f
	}
aL:
	aE = g + 6
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if 245 < uint32((aF-58)&255) {
		goto aM
	}
	switch aF - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		G = aE
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = g + 6
	aa = 0
	goto o
aM:
	G = aE
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	W = aG
	X = aM
	goto j
h:
	aL = P
	aM = 0
	goto x
aN:
	P = ab
	goto h
aO:
	ab = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	if uint32(ab) < uint32(l1) {
		H = ab
		goto u
	}
	goto aN
aE:
	bs = Fn1764(m, b+8, l1, l2, l3+2)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bs == 0 {
		P = B
		goto h
	}
	if l1 == B {
		P = B
		goto h
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aJ == 44 {
		goto aO
	}
	if aJ != 93 {
		aL = B
		aM = 0
		goto x
	}
	aK = B
	goto aF
av:
	k = p + 1
	l = e
	goto c
aA:
	k = x + 1
	l = e
	goto c
au:
	k = aP
	l = 1
	goto c
aP:
	v = I
	w = C
	goto g
m:
	if uint32(I) < uint32(l1) {
		h = I
		goto aw
	}
	goto aP
aQ:
	v = S
	w = 1
	goto g
ax:
	if ad == 0 {
		goto aR
	}
	if ad == 34 {
		goto aQ
	}
	I = S
	goto m
aR:
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	ae = ad
	goto q
ay:
	if l1-as < 4 {
		goto aS
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if 245 < uint32((aQ-58)&255) {
		goto y
	}
	switch aQ - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto y
	default:
		v = h + 3
		w = C
		goto g
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(R))) = l1
	ae = 0
	goto q
y:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if 245 < uint32((aR-58)&255) {
		goto aT
	}
	switch aR - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		v = h + 4
		w = C
		goto g
	}
aT:
	aS = h + 5
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if 245 < uint32((aT-58)&255) {
		goto aU
	}
	switch aT - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		v = aS
		w = C
		goto g
	}
aU:
	aU = h + 6
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if 245 < uint32((aV-58)&255) {
		goto aV
	}
	switch aV - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		I = aU
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = h + 6
	ae = 0
	goto q
aV:
	I = aU
	goto m
aB:
	k = J
	l = e
	goto c
aC:
	k = J
	l = e
	goto c
aD:
	k = ag
	l = 1
	goto c
an:
	a0 = l1
	goto ao
ap:
	i = d
	j = e
	goto b
aq:
	f = d
	goto a
ar:
	i = d
	j = e
	goto b
af:
	a3 = l1
	goto ag
ah:
	i = d
	j = e
	goto b
ai:
	f = d
	goto a
aj:
	i = d
	j = e
	goto b
ak:
	f = d
	goto a
al:
	i = d
	j = e
	goto b
am:
	f = d
	goto a
Z:
	a6 = l1
	goto aa
ab:
	i = d
	j = e
	goto b
ac:
	f = d
	goto a
ad:
	i = d
	j = e
	goto b
ae:
	f = d
	goto a
T:
	y = l1
	D = ah
	goto k
V:
	n = l1
	E = aj
	goto l
X:
	at = 0
	al = n + 1
	if l1 == al {
		goto aW
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	switch bR - 43 {
	case 0, 2:
		goto aX
	default:
		K = al
	}
aY:
	if uint32(l1) <= uint32(K) {
		goto aZ
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32((bS-58)&255) < 246 {
		goto a0
	}
	au = 1
	bc = K + au
	if l1 == bc {
		goto a1
	}
	am = bc
a2:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if uint32((bT-58)&255) < 246 {
		q = am
		r = au
		goto e
	}
	bd = am + 1
	if bd != l1 {
		am = bd
		goto a2
	}
	be = l1
	goto Y
aW:
	q = al
	r = at
	goto e
aX:
	K = n + 2
	goto aY
aZ:
	q = K
	r = at
	goto e
a0:
	q = K
	r = at
	goto e
a1:
	q = l1
	r = au
	goto e
Q:
	bk = j
	goto R
C:
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if bX == 0 {
		bY = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		s = base.B2i32(bY != 0)
		goto d
	}
	s = 1
	goto d
D:
	s = 2
	goto d
E:
	bm = 2
	goto F
}
func Fn1843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, c, R, r, u, v, au, B, av, aw, ax, S, T, U, C, ay int32
	var az, aA, D, aB, aC, aD, g, f, E, F, V, k, G, W, H, aE int32
	var X, w, Y, l, x, aF, Z, I, aa, y, aG, h, n, o, i, p int32
	var ab, ac, aH, J, aI, aJ, aK, z, q, K, ad, aL, ae, aM, aN, af int32
	var ag, ah, aO, ai, aj, ak, aP, aQ, al, aR, aS, L, aT, aU, aV, s int32
	var j, A, aW, N, am, aX, aY, O, an, aZ, a0, a1, ao, ap, a2, a3 int32
	var aq, a4, ar, a5, d, e, P, a6, a7, a8, as, Q, a9, ba, bb, t int32
	var bc, bd, be, b int32
	at = m.G0
	c = at - 32
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = R + 16
	u = *(*int32)(unsafe.Add(a, uint32(R)+12))
	v = Fn28008(m, r, 58, u)
	a = m.M
	if v != 0 {
		goto h
	}
	au = Fn28008(m, r, 46, u)
	a = m.M
	if au != 0 {
		goto h
	}
	B = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if av != 0 {
		b = B
		goto a
	}
	if l1&268435456 != 0 {
		goto k
	}
	Fn11805(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = B
a:
	m.G0 = c + 32
	return b
h:
	S = l1 & 2097152
	T = l1 & 1048576
	if T != 0 {
		goto m
	}
	U = 0
n:
	if U != 0 {
		goto f
	}
	if T == 0 {
		goto i
	}
	if v == 0 {
		goto i
	}
	C = 0
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if ay != 0 {
		b = C
		goto a
	}
	if l1&268435456 != 0 {
		goto o
	}
	Fn11805(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = C
	goto a
k:
	Fn11805(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
		b = -1
		goto a
	}
c:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = B
	goto a
f:
	if v == 0 {
		goto q
	}
	aS = Fn1841(m, r, u, c)
	a = m.M
	if aS == 0 {
		goto r
	}
	s = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j <= 8192 {
		goto s
	}
	N = 0
	switch j - 8193 {
	case 0:
		goto t
	case 1:
		d = s
		e = N
		goto b
	default:
	}
u:
	if j&-512 == 64512 {
		goto v
	}
	if j&-64 != 65152 {
		goto w
	}
	d = 1
	e = 0
b:
	if l1&536870912 != 0 {
		goto x
	}
	as = 0
	if base.B2i32(l1&8388608 == as)|(e^1) == as {
		goto y
	}
	t = 0
	if base.B2i32(l1&4194304 == t)|(d^1) != 0 {
		b = t
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	if bc != 0 {
		b = t
		goto a
	}
	if l1&268435456 != 0 {
		goto z
	}
	Fn11805(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = t
	goto a
m:
	U = S
	goto n
i:
	if S == 0 {
		goto f
	}
	if v != 0 {
		goto f
	}
	D = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	if aB != 0 {
		b = D
		goto a
	}
	if l1&268435456 != 0 {
		goto B
	}
	Fn11805(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = D
	goto a
o:
	Fn11805(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = C
	goto a
B:
	Fn11805(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = D
	goto a
g:
	if q < 240 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 256 <= a5 {
		b = 0
		goto a
	}
	d = z
	e = 0
	goto b
q:
	g = r + u
	f = r
	E = 0
E:
	if uint32(g) <= uint32(f) {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((F-58)&255) < 246 {
		goto d
	}
	V = 1
	k = f + V
	G = (F - 48) & 255
	W = 0
	H = g - f
	if H == V {
		goto F
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	X = (aE - 48) & 255
	if 9 < uint32(X) {
		goto G
	}
	w = G*10 + X
	if 255 < uint32(w) {
		goto d
	}
	Y = 2
	l = f + Y
	x = 1
	if H == Y {
		goto H
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Z = (aF - 48) & 255
	if 9 < uint32(Z) {
		goto I
	}
	I = w*10 + Z
	if 255 < uint32(I) {
		goto d
	}
	aa = 3
	y = f + aa
	if H == aa {
		goto J
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32((aG-48)&255) < 10 {
		goto d
	}
	h = y
	n = y
	o = l
	i = I
	p = x
e:
	if i|p != 0 {
		goto K
	}
	ab = 0
L:
	if ab != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+E))) = i
	ac = E + 4
	if ac != 16 {
		goto M
	}
	if h == g {
		goto N
	}
d:
	J = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	if aI != 0 {
		b = J
		goto a
	}
	if l1&268435456 != 0 {
		goto O
	}
	Fn11805(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = J
	goto a
N:
	z = 1
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q <= 168 {
		goto Q
	}
	switch q - 169 {
	case 0:
		goto R
	default:
		goto g
	case 3:
		goto S
	case 23:
		goto T
	case 29:
		goto U
	case 34:
		goto V
	}
F:
	h = g
	n = k
	o = f
	i = G
	p = W
	goto e
G:
	h = k
	n = k
	o = f
	i = G
	p = W
	goto e
H:
	h = g
	n = l
	o = k
	i = w
	p = x
	goto e
I:
	h = l
	n = l
	o = k
	i = w
	p = x
	goto e
J:
	h = g
	n = y
	o = l
	i = I
	p = x
	goto e
K:
	ab = base.B2i32(F == 48)
	goto L
M:
	if uint32(g) <= uint32(n) {
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aH == 46 {
		f = o + 2
		E = ac
		goto E
	}
	goto d
O:
	Fn11805(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = J
	goto a
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aQ != 0 {
		goto W
	}
	al = 0
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aR == 113 {
		d = 0
		e = al
		goto b
	}
	b = al
	goto a
U:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai&-2 == 18 {
		goto X
	}
	if ai != 51 {
		goto Y
	}
	ak = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP == 100 {
		d = 0
		e = ak
		goto b
	}
	b = ak
	goto a
Z:
	if ag != 0 {
		b = af
		goto a
	}
	ah = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch aO {
	case 0, 2:
		d = ah
		e = ah
		goto b
	default:
		b = af
		goto a
	}
j:
	d = 0
	e = 1
	goto b
T:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ag != 168 {
		goto Z
	}
	goto j
S:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aN&-16 != 16 {
		goto aa
	}
	d = 0
	e = 1
	goto b
R:
	ae = 0
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aM == 254 {
		d = z
		e = ae
		goto b
	}
	b = ae
	goto a
ab:
	ad = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aL&-64 == 64 {
		d = ad
		e = K
		goto b
	}
	b = ad
	goto a
Q:
	K = 0
	switch q {
	case 0:
		d = z
		e = K
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto g
	case 10:
		goto j
	default:
	}
	if q == 100 {
		goto ab
	}
	if q == 127 {
		d = z
		e = K
		goto b
	}
	goto g
aa:
	b = 0
	goto a
X:
	aj = 0
	d = aj
	e = aj
	goto b
Y:
	b = 0
	goto a
W:
	b = 0
	goto a
r:
	L = 0
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	if aT != 0 {
		b = L
		goto a
	}
	if l1&268435456 != 0 {
		goto ac
	}
	Fn11805(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = L
	goto a
ac:
	Fn11805(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = L
	goto a
t:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ar < 512 {
		goto ae
	}
	if ar == 3512 {
		d = s
		e = N
		goto b
	}
	b = 0
	goto a
af:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a3 != 0 {
		goto ag
	}
	aq = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a4 == aq {
		d = s
		e = aq
		goto b
	}
	b = A
	goto a
ah:
	am = 0
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aX|aY != 0 {
		b = am
		goto a
	}
	O = 0
	an = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = a0 | a1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if base.B2i32(aZ|(ao|ap) == O)&base.B2i32(uint32(a2) < 2) != 0 {
		d = an
		e = O
		goto b
	}
	if base.B2i32(ao == 0)&base.B2i32(ap == 65535) != 0 {
		d = an
		e = O
		goto b
	}
	b = am
	goto a
s:
	if j == 0 {
		goto ah
	}
	A = 0
	if j == 100 {
		b = A
		goto a
	}
	if j != 256 {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aW == 0 {
		goto af
	}
	b = A
	goto a
ag:
	b = A
	goto a
ae:
	d = s
	e = N
	goto b
v:
	d = s
	e = 1
	goto b
w:
	b = 0
	goto a
D:
	b = 0
	goto a
x:
	P = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if a6 != 0 {
		b = P
		goto a
	}
	if l1&268435456 != 0 {
		goto ai
	}
	Fn11805(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = P
	goto a
ai:
	Fn11805(m, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = P
	goto a
y:
	Q = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if a9 != 0 {
		b = Q
		goto a
	}
	if l1&268435456 != 0 {
		goto ak
	}
	Fn11805(m, l0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	if l1&134217728 != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = Q
	goto a
ak:
	Fn11805(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = Q
	goto a
z:
	Fn11805(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = t
	goto a
}
func Fn2925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, q, bd, b, A, r, be, B, C, j, W, D, X, E, Y, F int32
	var Z, aa, ab, G, bf, ac, H, ad, ae, s, bg, h, c, af, ag, bh int32
	var ah, bi, bj, bk, k, bl, bm, bn, bo, bp, e, bq, br, bs, bt, bu int32
	var bv, bw, t, bx, by, ai, bz, aj, bA, d, bB, bC, ak, bD, al, am int32
	var an, I, ao, bE, ap, bF, aq, ar, u, bG, bH, as, bI, bJ, bK, at int32
	var au, av, l, bL, aw, bM, bN, bO, ax, ay, bP, bQ, v, az, aA, J int32
	var aB, aC, K, aD, aE, aF, aG, aH, bR, bS, n, aI, bT, bU, f, bV int32
	var bW, bX, aJ, bY, bZ, L, aK, b0, aL, N, aM, w, x, b1, O, b2 int32
	var P, Q, R, aN, aO, aP, S, aQ, T, aR, U, aS, o, aT, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, aU, aV, cg, aW, aX int32
	var p, aY, ch, aZ, ci, cj, ck, cl, a0, a1, y, z, a2, a3, cm, cn int32
	var co, cp, a4, cq, cr, a5, cs, a6, ct, cu, cv, a7, a8, cw, a9, cx int32
	var cy, cz, cA, cB, cC, ba, cD, cE, V, cF, cG, bb, cH, i int32
	var g, cI, cJ, cK int64
	_ = cA
	bc = m.G0
	q = bc - 16
	m.G0 = q
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bd == 7 {
		goto x
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if cm == 0 {
		goto m
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if cn != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 9
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if co&64 != 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l2)))
	a4 = cp - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4
	if a4 != 0 {
		goto n
	}
	Fn9443(m, l2)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
n:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if cr == 0 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	cs = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = cs - 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	if a6 != 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn11804(m, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
o:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if cv == 0 {
		goto p
	}
	a7 = -1
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cw - 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	if a9 != 0 {
		i = a7
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	i = a7
c:
	m.G0 = q + 16
	return i
q:
	V = 0
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if cF&64 != 0 {
		i = V
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	bb = cG - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb
	if bb != 0 {
		i = V
		goto c
	}
	Fn9443(m, l2)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	i = V
	goto c
x:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(l2)+16)))
	if 57 < A {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if A <= 47 {
		goto y
	}
z:
	B = l2 + 16
	C = q + 12
	j = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	D = base.B2i32(W == 45)
	X = B + D
	E = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if base.B2i32(E == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		h = j
		goto d
	}
	Y = r - D
	if 10 < Y {
		h = j
		goto d
	}
	if base.B2i32(Y == 10)&base.B2i32(51 <= E) != 0 {
		h = j
		goto d
	}
	F = E - 48
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	if W == 45 {
		goto A
	}
	Z = 1
B:
	if r != Z {
		goto C
	}
	s = F
D:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bg == 45 {
		goto E
	}
	if s < 0 {
		h = j
		goto d
	}
F:
	h = 1
d:
	if h == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(q)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af&4 != 0 {
		goto G
	}
	if af&8 != 0 {
		goto H
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+(bF|c)<<2)))
	if aq != -1 {
		goto I
	}
J:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bI) < uint32(bE) {
		goto e
	}
	bJ = Fn11295(m, b, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == -1 {
		v = -1
		goto g
	}
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	av = at * 24
	l = au + av
	bL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = (bL | c) << 2
	bM = *(*int32)(unsafe.Add(a, uint32(au+aw)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bN+aw))) = av
	bO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bO <= c {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	bP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bP + 1
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l))) = cI
	v = l
g:
	f = v
b:
	a2 = f
M:
	a3 = -1
	if a2 == a3 {
		i = a3
		goto c
	}
	goto q
f:
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bV == 0 {
		goto N
	}
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aJ&12 != 0 {
		goto P
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(L+(aK|b0)<<2)))
	if aL == -1 {
		goto h
	}
	N = aL + L
	aM = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aM == l2 {
		o = N
		goto r
	}
	w = N
	x = aM
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if b1 != aK {
		goto i
	}
	if x == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if O != b2 {
		goto i
	}
	P = 0
	if O == P {
		T = P
		goto s
	}
	Q = x + 16
	R = l2 + 16
	aN = O
R:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aO == aP {
		goto S
	}
	T = aO - aP
s:
	if T == 0 {
		o = w
		goto r
	}
i:
	aR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aR == -1 {
		goto h
	}
	U = aR + L
	aS = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aS != l2 {
		w = U
		x = aS
		goto Q
	}
	o = U
r:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aT != 0 {
		goto T
	}
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	a0 = b5
	a1 = b4
	y = o
V:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a1
	z = y
j:
	a2 = z
	goto M
y:
	if A != 45 {
		goto f
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if uint32((be-58)&255) < 246 {
		goto f
	}
	goto z
A:
	Z = 2
	goto B
C:
	aa = D ^ -1 + r
	ab = F
	G = X + 1
W:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ac = (bf - 48) & 255
	if 9 < uint32(ac) {
		h = j
		goto d
	}
	H = ab*10 + ac
	*(*int32)(unsafe.Add(a, uint32(C))) = H
	ad = 1
	ae = aa - ad
	if ae != 0 {
		aa = ae
		ab = H
		G = G + ad
		goto W
	}
	s = H
	goto D
E:
	if s-1 < 0 {
		h = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0 - s
	goto F
t:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aI != 0 {
		goto X
	}
Y:
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(n))) = cK
	f = n
	goto b
k:
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = c << 4
	J = az + aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aB) < uint32(c) {
		goto Z
	}
aa:
	aG = 1
	aH = c + aG
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bR + aG
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(J))) = cJ
	f = J
	goto b
G:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(c) < uint32(ag) {
		goto ab
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(c) < uint32(k) {
		goto k
	}
	if uint32(k) <= uint32(int32(uint32(c)>>1)) {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(bl) <= uint32(int32(uint32(k)>>1)) {
		goto u
	}
	bm = Fn11267(m, b, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != -1 {
		goto k
	}
	v = -1
	goto g
ab:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = bh + c<<4
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if bi != 0 {
		n = ah
		goto t
	}
	bj = Fn11274(m, b, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != -1 {
		goto e
	}
	v = -1
	goto g
a:
	return 0
u:
	if uint32(k) <= uint32(ag) {
		goto ac
	}
ad:
	bo = Fn11274(m, b, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	f = -1
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k << 1
	goto ad
H:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(c) < uint32(e) {
		goto ae
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bz&128 != 0 {
		goto af
	}
	if e == 8 {
		goto ag
	}
	ak = Fn9502(m, e<<5)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if ak != 0 {
		al = ak
		goto v
	}
	f = -1
	goto b
ae:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bq&128 != 0 {
		goto ah
	}
	if e == 8 {
		goto ai
	}
	bv = Fn9502(m, e<<4|8)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	t = bv
w:
	if t == 0 {
		f = -1
		goto b
	}
	bx = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bx)
	by = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = t - by<<2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(ai-8))) = -1
	goto k
ah:
	br = Fn9441(m, e<<4|8)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	t = br
	goto w
ai:
	bt = Fn9502(m, 136)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	t = bt
	goto w
v:
	am = 0
	an = am - e<<1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16
	I = e << 3
	ao = al + I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	if I == am {
		goto e
	}
	base.MemoryFill(m, ao+an<<2, int32(255), I)
	goto e
af:
	aj = Fn9441(m, e<<5)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if aj != 0 {
		al = aj
		goto v
	}
	f = -1
	goto b
ag:
	d = Fn9502(m, 256)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if d == 0 {
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -16
	bC = 16
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bC)
	g = -1
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d - -64
	goto e
I:
	ar = aq
aj:
	u = ar + ap
	bG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if c == bG {
		goto ak
	}
al:
	as = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if as != -1 {
		ar = as
		goto aj
	}
	goto J
ak:
	bH = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bH == 0 {
		n = u
		goto t
	}
	goto al
K:
	ax = c + 1
	if ax < c {
		goto am
	}
	ay = ax
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	goto L
am:
	ay = 2147483647
	goto an
Z:
	aC = aB << 4
	K = az + aC + 8
	aD = aA - aC
ao:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	aE = 16
	aF = aD - aE
	if aF != 0 {
		K = K + aE
		aD = aF
		goto ao
	}
	goto aa
X:
	m.T0[aI].(func(*base.Module, int32))(m, n)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto Y
N:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bX = Fn11775(m, l2+16, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bX
	goto O
l:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if cd&64 == 0 {
		goto ap
	}
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU + aV
	cg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cg + aV
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aX = aU * 24
	p = aW + aX
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aY
	ch = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = aW + (aY|ch)<<2
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aX
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(p))) = cl
	a0 = ck
	a1 = cj
	y = p
	goto V
h:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(b9) < uint32(ca) {
		goto l
	}
	cb = Fn11295(m, b, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == -1 {
		z = -1
		goto j
	}
	goto l
ar:
	b7 = Fn11274(m, b, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == -1 {
		z = -1
		goto j
	}
	goto h
P:
	if aJ&8 == 0 {
		goto ar
	}
	bY = Fn11273(m, b, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != -1 {
		goto l
	}
	z = -1
	goto j
S:
	S = 1
	aQ = aN - S
	if aQ != 0 {
		Q = Q + S
		R = R + S
		aN = aQ
		goto R
	}
	T = P
	goto s
T:
	m.T0[aT].(func(*base.Module, int32))(m, o)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto U
ap:
	ce = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ce + 1
	cf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cf & -17
	goto aq
p:
	i = -1
	goto c
m:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = Fn11562(m, cz, l2, l3, 0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if cC != 0 {
		goto as
	}
at:
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	if cE == 0 {
		goto q
	}
	goto p
as:
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	cD = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cD - 1
	goto at
}
func Fn3740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, D, r, s, ae, af, ag, ah, ai, aj, E, bh, bi, ak, al, bj int32
	var F, am, an, ao, e, c, G, b, f, g, ap, bk, aq, bl, t, ar int32
	var H, as, at, au, av, n, u, v, bm, bn, aw, k, l, bo, bp, bq int32
	var br, ax, o, ay, az, aA, aB, d, bs, aC, I, aD, aE, aF, J, K int32
	var aG, L, aH, N, O, aI, aJ, aK, aL, P, Q, aM, R, aN, S, T int32
	var aO, aP, aQ, aR, U, V, aS, W, aT, X, Y, bt, w, x, aU, aV int32
	var aW, aX, aY, aZ, Z, bu, bv, a0, a1, a2, a3, a4, j, i, h, a5 int32
	var a6, bw, aa, a7, ab, a8, a9, ba, bb, bc, bd, ac, bx, by, be, bf int32
	var y, bg, z, A, B, C, p, q int32
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = l1 + base.B2i32(ad != 0)
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(r-s) < uint32(D) {
		goto o
	}
	F = ad
	am = s
	an = r
p:
	if F != 0 {
		goto q
	}
	ao = 0
r:
	e = l0
	c = l1
	G = ao
	b = F
	f = am
	g = an
i:
	if G == 0 {
		goto s
	}
	if uint32(b) <= 1119 {
		t = b<<1 + 22086816
		goto f
	}
	if uint32(b+-8192) <= 4351 {
		t = b<<1 + 22072672
		goto f
	}
	if uint32(b-19968) <= 20991 {
		t = b<<1 + 22057824
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(b) < uint32(aq) {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bl) <= uint32(b) {
		goto j
	}
	t = (b-aq)<<1 + 22139744
f:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if ar == 0 {
		goto k
	}
	n = ar
l:
	if b != 0 {
		goto t
	}
	d = n
a:
	if base.B2i32(b != 35)&base.B2i32(9 < uint32(b-48)) == 0 {
		goto u
	}
	switch b - 169 {
	case 0:
		j = e
		i = c
		h = 37464
		goto b
	default:
	case 5:
		goto v
	}
	if uint32(b-8252) <= 4701 {
		goto w
	}
	if uint32(b-127359) <= 1340 {
		goto x
	}
	if 1542 < uint32(b-1042477) {
		goto c
	}
	aR = b - 983040
	U = 36
	V = 0
y:
	aS = U + V
	W = int32(uint32(aS) >> 1)
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS&-2)+uint32(_consts[4]))))
	if aR < aT {
		goto z
	}
	if uint32(aR) <= uint32(aT) {
		goto A
	}
	X = U
	Y = W + 1
B:
	if Y <= X {
		U = X
		V = Y
		goto y
	}
c:
	if b == 0 {
		goto m
	}
	if d != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3937(m, b, 2750, l2)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(w-x) {
		z = e
		A = c
		B = x
		C = w
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aV = 1
	aW = w - aU - 16
	aX = int32(uint32(aW) >> (uint(aV) % 32))
	if uint32(c) < uint32(aX) {
		goto C
	}
	aY = c
D:
	aZ = aY + aW
	Z = Fn9507(m, aU, aV, aZ, 17)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto e
	}
	if Z == 0 {
		p = x
		q = w
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = Z
	a0 = 16
	a1 = Z + a0
	z = e
	A = c
	B = a1 + (x - bv) - a0
	C = a1 + aZ
g:
	e = z
	c = A
	G = 0
	f = B
	g = C
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	return
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	af = 1
	ag = r - ae - 16
	ah = int32(uint32(ag) >> (uint(af) % 32))
	if uint32(D) < uint32(ah) {
		goto E
	}
	ai = D
F:
	aj = ai + ag
	E = Fn9507(m, ae, af, aj, 17)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto e
	}
	if E == 0 {
		p = s
		q = r
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = E
	ak = 16
	al = E + ak
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	F = bj
	am = al + (s - bi) - ak
	an = aj + al
	goto p
E:
	ai = ah
	goto F
e:
	return
G:
	ao = 1
	goto r
q:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto G
s:
	if c == 0 {
		p = f
		q = g
		goto d
	}
	ap = 1
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	e = e + 4
	c = c - ap
	G = ap
	b = bk
	goto i
t:
	if 4294934400 < uint32(n-32896) {
		d = n
		goto a
	}
	u = 22140208
	v = 1
H:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if bm == b {
		goto I
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(u+2))))
	if b == bn {
		aB = v
		goto n
	}
	aw = v + 2
	if aw != 95 {
		u = u + 4
		v = aw
		goto H
	}
	k = 22140736
	l = 3
J:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if bo == b {
		goto K
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if b == bp {
		goto L
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(k+4))))
	if bq != b {
		goto M
	}
	o = l - 1
h:
	ay = 65535
	az = 94
	aA = base.I32_div_u_s(o&ay, az)
	d = (o - aA*az + aA<<8 + 31009) & ay
	goto a
N:
	d = 8780
	goto a
O:
	d = 8562
	goto a
P:
	d = 8561
	goto a
Q:
	d = 8514
	goto a
R:
	d = 8512
	goto a
k:
	av = 0
	if b <= 65339 {
		goto S
	}
	switch b - 65504 {
	case 0:
		goto P
	case 1:
		goto O
	case 2:
		goto N
	default:
	}
	if b == 65340 {
		goto R
	}
	n = av
	goto l
j:
	H = b - 57344
	if 1879 < uint32(H) {
		goto k
	}
	as = 65535
	at = 94
	au = base.I32_div_u_s(H&as, at)
	d = (au<<8 | (H - au*at) + 32545) & as
	goto a
S:
	if b == 165 {
		d = 8559
		goto a
	}
	if b == 8741 {
		goto Q
	}
	if b != 65293 {
		n = av
		goto l
	}
	d = 8541
	goto a
n:
	d = aB + 11553
	goto a
I:
	aB = v - 1
	goto n
L:
	o = l - 2
	goto h
K:
	o = l - 3
	goto h
M:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(k+6))))
	if b == br {
		o = l
		goto h
	}
	ax = l + 4
	if ax != 379 {
		k = k + 8
		l = ax
		goto J
	}
	d = 0
	goto a
b:
	a5 = int32(uint32(h)>>8) & 255
	if uint32(a5) < 95 {
		goto T
	}
	a6 = 177
U:
	bw = int32(uint32(a5+511)>>1) + a6
	aa = h & 255
	if h&256 != 0 {
		goto V
	}
	a7 = aa + 126
W:
	ab = i + 2
	if uint32(g-f) < uint32(ab) {
		goto X
	}
	y = f
	bg = g
Y:
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bw)
	z = j
	A = i
	B = y + 2
	C = bg
	goto g
A:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[5]))))
	a3 = 94
	a4 = base.I32_div_u_s(a2, a3)
	j = e
	i = c
	h = a4<<8 + (a2-a4*a3+33)&65535 + 8448
	goto b
v:
	j = e
	i = c
	h = 37469
	goto b
u:
	if c == 0 {
		goto Z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if bs != 8419 {
		goto c
	}
	if b == 48 {
		goto aa
	}
	aC = b + 10549
ab:
	if b == 35 {
		goto ac
	}
	I = aC
ad:
	aD = 65535
	aE = 94
	aF = base.I32_div_u_s(I&aD, aE)
	j = e + 4
	i = c - 1
	h = (aF<<8 | (I - aF*aE) + 8481) & aD
	goto b
Z:
	if l3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
	p = f
	q = g
	goto d
aa:
	aC = 10607
	goto ab
ac:
	I = 10596
	goto ad
w:
	J = 62
	K = 0
ae:
	aG = J + K
	L = int32(uint32(aG) >> 1)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG&-2)+uint32(_consts[6]))))
	if b < aH {
		goto af
	}
	if uint32(b) <= uint32(aH) {
		goto ag
	}
	N = J
	O = L + 1
ah:
	if O <= N {
		J = N
		K = O
		goto ae
	}
	goto c
ag:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[7]))))
	aJ = 94
	aK = base.I32_div_u_s(aI, aJ)
	j = e
	i = c
	h = aK<<8 + (aI-aK*aJ+33)&65535 + 8448
	goto b
af:
	N = L - 1
	O = K
	goto ah
x:
	aL = b - 65536
	P = 168
	Q = 0
ai:
	aM = P + Q
	R = int32(uint32(aM) >> 1)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM&-2)+uint32(_consts[8]))))
	if aL < aN {
		goto aj
	}
	if uint32(aL) <= uint32(aN) {
		goto ak
	}
	S = P
	T = R + 1
al:
	if T <= S {
		P = S
		Q = T
		goto ai
	}
	goto c
ak:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[9]))))
	aP = 94
	aQ = base.I32_div_u_s(aO, aP)
	j = e
	i = c
	h = aQ<<8 + (aO-aQ*aP+33)&65535 + 8448
	goto b
aj:
	S = R - 1
	T = Q
	goto al
z:
	X = W - 1
	Y = V
	goto B
m:
	if uint32(d) <= 255 {
		goto am
	}
	j = e
	i = c
	h = d
	goto b
C:
	aY = aX
	goto D
am:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(d)
	z = e
	A = c
	B = f + 1
	C = g
	goto g
T:
	a6 = 113
	goto U
V:
	a7 = aa - base.B2i32(uint32(aa) < 96) + 32
	goto W
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a9 = 1
	ba = g - a8 - 16
	bb = int32(uint32(ba) >> (uint(a9) % 32))
	if uint32(ab) < uint32(bb) {
		goto an
	}
	bc = ab
ao:
	bd = bc + ba
	ac = Fn9507(m, a8, a9, bd, 17)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto e
	}
	if ac == 0 {
		p = f
		q = g
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ac
	be = 16
	bf = ac + be
	y = bf + (f - by) - be
	bg = bf + bd
	goto Y
an:
	bc = bb
	goto ao
}
func Fn3767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, q, ad, ae, af, ag, ah, ai, B, a4, a5, aj, ak, al, am, C int32
	var t, c, d, f, r, b, a6, a7, a8, a9, ba, bb, bc, an, bd, u int32
	var D, E, F, G, ao, be, H, I, bf, bg, g, J, K, ap, L, aq int32
	var N, O, bh, h, P, Q, R, ar, v, bi, bj, S, T, bk, w, bl int32
	var U, as, bm, bn, bo, l, s, bp, V, at, bq, br, bs, bt, x, y int32
	var au, av, aw, ax, ay, az, W, bu, bv, aA, aB, z, A, X, aC, aD int32
	var aE, aF, aG, aH, Y, bw, bx, aI, aJ, Z, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, e, aa, aU, aV, aW, aX, aY, aZ, ab, by, bz, a0 int32
	var a1, ac, a2, a3, bA, i, j, k, n, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(p-q) < uint32(l1) {
		goto l
	}
	if l1 == 0 {
		k = l2
		n = q
		o = p
		goto c
	}
	al = q
	am = p
m:
	C = l0
	t = l1
	c = l2
	d = al
	f = am
n:
	r = t - 1
	b = *(*int32)(unsafe.Add(a, uint32(C)))
	if b == 0 {
		goto o
	}
	if uint32(b) <= 1105 {
		goto p
	}
	if uint32(b+-8192) <= 1602 {
		goto q
	}
	if uint32(b-12288) <= 981 {
		goto r
	}
	if uint32(b-19968) <= 20991 {
		goto s
	}
	if uint32(b-63744) <= 302 {
		goto t
	}
	if uint32(b-65072) <= 31 {
		goto u
	}
	if uint32(b-65104) <= 31 {
		goto v
	}
	if uint32(b-65280) <= 254 {
		goto w
	}
	u = b - 57344
	if 2148 < uint32(u) {
		goto h
	}
	if uint32(b) < 59238 {
		goto x
	}
	D = 32
	E = 0
y:
	F = int32(uint32(D+E) >> 1)
	G = F * 6
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[10]))))
	if uint32(b) < uint32(ao) {
		goto z
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[11]))))
	if uint32(b&65535) <= uint32(be) {
		goto A
	}
	H = D
	I = F + 1
B:
	if uint32(I) < uint32(H) {
		D = H
		E = I
		goto y
	}
h:
	if 7981 < uint32(b-11905) {
		h = 0
		goto f
	}
	J = 78
	K = 0
C:
	ap = J + K
	L = int32(uint32(ap) >> 1)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap&-2)+uint32(_consts[12]))))
	if b < aq {
		goto D
	}
	if uint32(b) <= uint32(aq) {
		goto E
	}
	N = J
	O = L + 1
F:
	if O <= N {
		J = N
		K = O
		goto C
	}
	h = 0
f:
	if 65407 < uint32(b-128) {
		l = h
		goto g
	}
	if h != 0 {
		l = h
		goto g
	}
	P = 205
	Q = 0
G:
	R = P + Q
	ar = 1
	v = R >> (uint(ar) % 32)
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(R&2147483646<<(uint(ar)%32))+uint32(_consts[13]))))
	if uint32(b) < uint32(bi) {
		goto H
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1|2)+uint32(_consts[13]))))
	if uint32(b&65535) <= uint32(bj) {
		goto I
	}
	S = P
	T = v + 1
J:
	if T <= S {
		P = S
		Q = T
		goto G
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn3937(m, b, 2763, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(r) <= uint32(x-y) {
		i = y
		j = x
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	av = 1
	aw = x - au - 16
	ax = int32(uint32(aw) >> (uint(av) % 32))
	if uint32(r) < uint32(ax) {
		goto K
	}
	ay = r
L:
	az = ay + aw
	W = Fn9507(m, au, av, az, 17)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto d
	}
	if W == 0 {
		k = c
		n = y
		o = x
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = W
	aA = 16
	aB = W + aA
	i = aB + (y - bv) - aA
	j = az + aB
e:
	if r != 0 {
		C = C + 4
		t = r
		d = i
		f = j
		goto n
	}
	k = c
	n = i
	o = j
c:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	return
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ae = 1
	af = p - ad - 16
	ag = int32(uint32(af) >> (uint(ae) % 32))
	if uint32(l1) < uint32(ag) {
		goto M
	}
	ah = l1
N:
	ai = ah + af
	B = Fn9507(m, ad, ae, ai, 17)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto d
	}
	if B == 0 {
		k = l2
		n = q
		o = p
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = B
	aj = 16
	ak = B + aj
	al = ak + (q - a5) - aj
	am = ai + ak
	goto m
M:
	ah = ag
	goto N
d:
	return
o:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a6)
	i = d + 1
	j = f
	goto e
a:
	aa = t + 1
	if uint32(f-d) < uint32(aa) {
		goto O
	}
	ac = d
	a2 = f
P:
	a3 = 8
	bA = e<<(uint(a3)%32) | int32(uint32(e&65280)>>(uint(a3)%32))
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(bA)
	i = ac + 2
	j = a2
	goto e
x:
	if uint32(b) <= 58565 {
		goto Q
	}
	aO = b + 6970
	aP = 65535
	aQ = 96
	aR = base.I32_div_u_s(aO&aP, aQ)
	aS = (aO - aR*aQ) & aP
	if 62 < uint32(aS) {
		goto R
	}
	aT = 64
S:
	e = aR<<8 + (aT + aS) + 41216
	goto a
j:
	X = t + 3
	if uint32(f-d) < uint32(X) {
		goto T
	}
	Z = d
	aK = f
U:
	aL = 8
	*(*int32)(unsafe.Add(a, uint32(Z))) = int32(uint32((A^base.I32_rotr(A, int32(16)))&-16711936)>>(uint(aL)%32)) ^ base.I32_rotr(A, aL)
	i = Z + 4
	j = aK
	goto e
k:
	if uint32(z) < 16777216 {
		e = z
		goto a
	}
	A = z
	goto j
V:
	if 127 < uint32(l) {
		z = l
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(l)
	i = d + 1
	j = f
	goto e
g:
	s = b - 65536
	if uint32(s) <= 1048575 {
		goto W
	}
	if l != 0 {
		goto V
	}
	goto i
b:
	if g != 0 {
		l = g
		goto g
	}
	goto h
A:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(G)+uint32(_consts[14]))))
	g = bg + (b - ao)
	goto b
X:
	e = 64925
	goto a
Y:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[15]))))
	g = bf
	goto b
p:
	if b != 505 {
		goto Y
	}
	e = 43199
	goto a
q:
	if b != 8364 {
		a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[16]))))
		g = a7
		goto b
	}
	e = 41699
	goto a
r:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[17]))))
	g = a8
	goto b
s:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[18]))))
	g = a9
	goto b
t:
	if b <= 63974 {
		goto Z
	}
	switch b - 63975 {
	case 0:
		goto aa
	default:
	case 10:
		goto ab
	}
ac:
	if 29 < uint32(b-64012) {
		h = 0
		goto f
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[19]))))
	g = ba
	goto b
Z:
	if b == 63788 {
		goto ad
	}
	if b == 63865 {
		goto X
	}
	if b != 63893 {
		goto ac
	}
	e = 64926
	goto a
ad:
	e = 64924
	goto a
ab:
	e = 64928
	goto a
aa:
	e = 64927
	goto a
u:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[20]))))
	g = bb
	goto b
v:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[20]))))
	g = bc
	goto b
w:
	an = b & 255
	if an == 4 {
		goto ae
	}
	if an == 94 {
		goto af
	}
	if uint32(b-65281) <= 92 {
		goto ag
	}
	if 5 < uint32(b-65504) {
		h = 0
		goto f
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[21]))))
	g = bd
	goto b
ae:
	e = 41447
	goto a
af:
	e = 41387
	goto a
ag:
	e = b - 23392
	goto a
z:
	H = F
	I = E
	goto B
E:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[22]))))
	h = bh
	goto f
D:
	N = L - 1
	O = K
	goto F
I:
	if v < 0 {
		goto i
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[23]))))
	w = b - bk
	bl = base.I32_div_u_s(w, int32(12600))
	U = 10
	as = base.I32_div_u_s(w, U)
	bm = base.I32_rem_u_s(as, int32(126))
	bn = base.I32_div_u_s(w, int32(1260))
	bo = base.I32_rem_u_s(bn, U)
	z = bl<<24 + (bm<<8 + (w - as*U) + 33024 | bo<<16) - 2127560656
	goto k
H:
	S = v - 1
	T = Q
	goto J
W:
	bp = base.I32_div_u_s(s, int32(12600))
	V = 10
	at = base.I32_div_u_s(s, V)
	bq = base.I32_rem_u_s(at, int32(126))
	br = base.I32_div_u_s(s, int32(1260))
	bs = base.I32_rem_u_s(br&65535, V)
	A = bp<<24 - 1879048192 | (bq<<8 + (s - at*V) + 33024 | bs<<16) | 3145776
	goto j
K:
	ay = ax
	goto L
T:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = 1
	aE = f - aC - 16
	aF = int32(uint32(aE) >> (uint(aD) % 32))
	if uint32(X) < uint32(aF) {
		goto ah
	}
	aG = X
ai:
	aH = aG + aE
	Y = Fn9507(m, aC, aD, aH, 17)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto d
	}
	if Y == 0 {
		k = c
		n = d
		o = f
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	aI = 16
	aJ = Y + aI
	Z = aJ + (d - bx) - aI
	aK = aJ + aH
	goto U
ah:
	aG = aF
	goto ai
Q:
	aM = base.I32_div_u_s(u&65535, int32(94))
	if uint32(u) < 564 {
		goto aj
	}
	aN = 242
ak:
	e = (aM+aN)<<8 | (u-aM*94+161)&65535
	goto a
aj:
	aN = 170
	goto ak
R:
	aT = 65
	goto S
O:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aV = 1
	aW = f - aU - 16
	aX = int32(uint32(aW) >> (uint(aV) % 32))
	if uint32(aa) < uint32(aX) {
		goto al
	}
	aY = aa
am:
	aZ = aY + aW
	ab = Fn9507(m, aU, aV, aZ, 17)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto d
	}
	if ab == 0 {
		k = c
		n = d
		o = f
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	a0 = 16
	a1 = ab + a0
	ac = a1 + (d - bz) - a0
	a2 = a1 + aZ
	goto P
al:
	aY = aX
	goto am
}
func Fn4377(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, bP, b, z, aA, bQ, P, bR, bS, aB, bT, bU, bV, A, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, bW, bX, d, h, i, aN, bY int32
	var bZ, b0, b1, aO, b2, b3, aP, b4, b5, B, x, n, b6, Q, b7, R int32
	var b8, b9, ca, aQ, cb, cc, cd, S, ce, cf, cg, ch, o, ci, cj, ck int32
	var aR, cl, aS, cm, cn, C, co, cp, aT, cq, cr, cs, ct, cu, p, cv int32
	var cw, cx, aU, cy, aV, cz, cA, cB, aW, cC, aX, cD, q, cE, cF, aY int32
	var cG, aZ, cH, a0, cI, a1, a2, a3, r, f, s, D, cJ, cK, cL, cM int32
	var a4, cN, cO, cP, cQ, a5, a6, cR, cS, c, t, g, T, E, cT, U int32
	var u, a7, V, a8, W, a9, X, ba, bb, bc, Y, cU, bd, Z, be, bf int32
	var F, cV, j, cW, cX, cY, cZ, c0, aa, G, c1, ab, v, bg, ac, bh int32
	var ad, bi, ae, bj, bk, bl, af, c2, bm, ag, bn, bo, H, c3, k, I int32
	var bp, c4, c5, c6, bq, c7, br, c8, bs, bt, J, c9, da, bu, ah, ai int32
	var bv, db, dc, aj, ak, dd, bw, al, bx, K, L, de, by, df, dg, bz int32
	var am, bA, an, ao, ap, dh, di, bB, y, aq, N, dj, ar, as, w, bC int32
	var at, bD, au, bE, av, bF, bG, bH, aw, dk, bI, ax, bJ, bK, O, dl int32
	var l, dm, dn, do, dp, dq, bL, dr, ds, dt, du, bM, dv, bN, dw, dx int32
	var dy, bO, dz, dA, ay, dB, dC, dD, dE, dF, dG, az, dH, dI, dJ, dK int32
	var dL, dM int32
	_, _, _, _, _, _, _ = cX, cZ, db, dn, dp, ds, dE
	e = 0
	bP = m.G0
	b = bP - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4 <= uint32(z) {
		goto w
	}
	if z == 0 {
		d = e
		h = e
		goto f
	}
	P = l0 + 48
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bR == 4 {
		goto x
	}
	aB = 1
	bT = Fn9553(m, P, b+120, aB)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto n
	}
	aG = 0
	aH = P
	aI = aB
y:
	aJ = aG
	aK = aH
	aL = aI
	aM = 9
z:
	Fn9530(m, aM, aL, 0, aJ, aK)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = i - 24
	bY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if bY == 0 {
		goto A
	}
	aO = i - 52
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aP = 1
	b4 = Fn4369(m, b2, b3, aP, aP)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+120))
	x = B & -16
	n = i - 48
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = i - 44
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = B & 15
	switch R - 7 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	case 3:
		goto D
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(cD) {
		goto E
	}
	if R != 0 {
		r = R
		f = x
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	a2 = a1&-16 | B
	a3 = a1 & 15
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2 | a3
	r = a3
	f = a2
g:
	s = i - 88
	D = i - 80
	cJ = int32(*(*uint16)(unsafe.Add(a, _consts[24])))
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(cJ)
	cK = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(D))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	cL = Fn11261(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cL
	if r == 12 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if f&96 != 0 {
		goto F
	}
	ay = 0
	dB = Fn4371(m, s, b+104, a5, ay, ay, ay)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB == 0 {
		goto k
	}
G:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	dE = Fn11309(m, dD, b+104)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	az = 0
	dH = Fn4371(m, s, b+104, dG, az, az, az)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH != 0 {
		goto G
	}
k:
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	*(*int32)(unsafe.Add(a, uint32(Q))) = b7
	dJ = Fn28015(m, D, 9211274)
	a = m.M
	if dJ == 0 {
		goto b
	}
	Fn11805(m, l1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
H:
	dL = *(*int32)(unsafe.Add(a, uint32(aN)))
	Fn4332(m, dL, s)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto b
I:
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	d = A
	h = bX
	goto f
w:
	aA = 0
	Fn9529(m, aA, 3)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		aJ = aA
		aK = e
		aL = e
		aM = 1
		goto z
	}
a:
	return
n:
	if z == 1 {
		d = e
		h = e
		goto f
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bV != 1 {
		goto J
	}
	A = 0
K:
	aC = 3
	if z != aC {
		d = A
		h = e
		goto f
	}
	aD = l0 + 80
	aE = 7
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aF == aE {
		goto I
	}
	if aF == 1 {
		d = A
		h = e
		goto f
	}
	aG = aE
	aH = aD
	aI = aC
	goto y
x:
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bS
	goto n
J:
	A = l0 - -64
	goto K
A:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0 + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
B:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(cu) {
		goto L
	}
	if d != 0 {
		goto M
	}
	if B&96 != 0 {
		goto N
	}
	aX = 0
O:
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	r = 7
	f = x
	goto g
D:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ch != 2 {
		goto P
	}
	if d == 0 {
		goto Q
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	co = Fn9632(m, d, C, C, C, n, b+104)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 0 {
		goto R
	}
	r = 10
	f = x
	goto g
C:
	if d != 0 {
		goto S
	}
	cd = *(*int32)(unsafe.Add(a, _consts[26]))
	S = cd
T:
	if h == 0 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ce == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(S)+188))
	if cf == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = h
p:
	*(*int32)(unsafe.Add(a, uint32(Q))) = S
	r = 8
	f = x
	goto g
S:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b8 != 6 {
		goto V
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = Fn10044(m, ca)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aQ != 0 {
		S = aQ
		goto T
	}
	Fn9537(m, 2, 8513876, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
V:
	Fn9535(m, 2, 4, d)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
U:
	Fn9538(m, 3, 8584400, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
P:
	o = Fn10026(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 16
	Fn11881(m, 8683455, b+48)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aR&64 != 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	aS = cl - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto b
	}
	if aR&128 != 0 {
		goto W
	}
	Fn9443(m, o)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
W:
	Fn28045(m, o)
	a = m.M
	goto b
Q:
	Fn9537(m, 2, 8682258, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto b
R:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT != 0 {
		goto X
	}
	Fn11880(m, 8725874, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	Fn11880(m, 8580673, b+32)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9443(m, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto b
L:
	p = Fn10026(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p + 16
	Fn11881(m, 8683058, b - -64)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aU&64 != 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = cy - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto b
	}
	if aU&128 != 0 {
		goto Y
	}
	Fn9443(m, p)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
Y:
	Fn28045(m, p)
	a = m.M
	goto b
M:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cA != 4 {
		goto Z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW < 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	r = 7
	f = x
	goto g
Z:
	Fn9535(m, 2, 0, d)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
aa:
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
N:
	aX = -1
	goto O
E:
	q = Fn10026(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cF
	aY = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + aY
	Fn11881(m, 8683128, b+aY)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aZ&64 != 0 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	a0 = cH - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto b
	}
	if aZ&128 != 0 {
		goto ab
	}
	Fn9443(m, q)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
ab:
	Fn28045(m, q)
	a = m.M
	goto b
o:
	a4 = 0
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = Fn4370(m, s, a4, a4, cN)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		goto o
	}
	cQ = Fn28015(m, D, 9211274)
	a = m.M
	if cQ != 0 {
		goto H
	}
	goto b
F:
	a6 = 0
	cR = Fn4371(m, s, b+104, a5|f, a6, a6, b+88)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		goto k
	}
ac:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	t = c + 16
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f&64 != 0 {
		goto ad
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < aa {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa <= 47 {
		goto ae
	}
af:
	ab = b + 72
	v = 0
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ac = base.B2i32(bg == 45)
	bh = t + ac
	ad = int32(*(*int8)(unsafe.Add(a, uint32(bh))))
	if base.B2i32(ad == 48)&base.B2i32(2 <= uint32(G)) != 0 {
		k = v
		goto c
	}
	bi = G - ac
	if 10 < bi {
		k = v
		goto c
	}
	if base.B2i32(bi == 10)&base.B2i32(51 <= ad) != 0 {
		k = v
		goto c
	}
	ae = ad - 48
	*(*int32)(unsafe.Add(a, uint32(ab))) = ae
	if bg == 45 {
		goto ag
	}
	bj = 1
ah:
	if G != bj {
		goto ai
	}
	H = ae
aj:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if c3 == 45 {
		goto ak
	}
	if H < 0 {
		k = v
		goto c
	}
al:
	k = 1
c:
	if k == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bp = 0
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if c4&4 != 0 {
		goto am
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(br+(c8|I)<<2)))
	if bs == -1 {
		ah = bp
		goto l
	}
	bt = bs
an:
	J = bt + br
	c9 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if c9 != I {
		goto q
	}
	da = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if da != 0 {
		goto q
	}
	ai = J
r:
	ap = ai
ao:
	if ap != 0 {
		goto ap
	}
	dh = Fn11261(m)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dh
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(y)+16)))
	if 57 < aq {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aq <= 47 {
		goto aq
	}
ar:
	ar = y + 16
	as = b + 124
	w = 0
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	at = base.B2i32(bC == 45)
	bD = ar + at
	au = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	if base.B2i32(au == 48)&base.B2i32(2 <= uint32(N)) != 0 {
		l = w
		goto d
	}
	bE = N - at
	if 10 < bE {
		l = w
		goto d
	}
	if base.B2i32(bE == 10)&base.B2i32(51 <= au) != 0 {
		l = w
		goto d
	}
	av = au - 48
	*(*int32)(unsafe.Add(a, uint32(as))) = av
	if bC == 45 {
		goto as
	}
	bF = 1
at:
	if N != bF {
		goto au
	}
	O = av
av:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if dl == 45 {
		goto aw
	}
	if O < 0 {
		l = w
		goto d
	}
ax:
	l = 1
d:
	if l == 0 {
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dn = Fn11310(m, bB, dm, b+72)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
ay:
	bL = b + 72
az:
	dr = *(*int32)(unsafe.Add(a, uint32(bL)))
	ds = Fn11308(m, dr, b+104)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
s:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if du == 0 {
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dv = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = dv - 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bN != 0 {
		goto t
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9443(m, dw)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
t:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bO = 0
	dz = Fn4371(m, s, b+104, dy|f, bO, bO, b+88)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz != 0 {
		goto ac
	}
	goto k
ad:
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < T {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T <= 47 {
		goto aA
	}
aB:
	U = b + 72
	u = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	V = base.B2i32(a7 == 45)
	a8 = t + V
	W = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	if base.B2i32(W == 48)&base.B2i32(2 <= uint32(E)) != 0 {
		j = u
		goto e
	}
	a9 = E - V
	if 10 < a9 {
		j = u
		goto e
	}
	if base.B2i32(a9 == 10)&base.B2i32(51 <= W) != 0 {
		j = u
		goto e
	}
	X = W - 48
	*(*int32)(unsafe.Add(a, uint32(U))) = X
	if a7 == 45 {
		goto aC
	}
	ba = 1
aD:
	if E != ba {
		goto aE
	}
	F = X
aF:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cV == 45 {
		goto aG
	}
	if F < 0 {
		j = u
		goto e
	}
aH:
	j = 1
e:
	if j == 0 {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cX = Fn11310(m, g, cW, b+104)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto s
j:
	cZ = Fn11293(m, g, c, b+104)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto s
aA:
	if T != 45 {
		goto j
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((cT-58)&255) < 246 {
		goto j
	}
	goto aB
aC:
	ba = 2
	goto aD
aE:
	bb = V ^ -1 + E
	bc = X
	Y = a8 + 1
aI:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bd = (cU - 48) & 255
	if 9 < uint32(bd) {
		j = u
		goto e
	}
	Z = bc*10 + bd
	*(*int32)(unsafe.Add(a, uint32(U))) = Z
	be = 1
	bf = bb - be
	if bf != 0 {
		bb = bf
		bc = Z
		Y = Y + be
		goto aI
	}
	F = Z
	goto aF
aG:
	if F-1 < 0 {
		j = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0 - F
	goto aH
h:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv == 0 {
		goto aJ
	}
	aj = bv
aK:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ak+(dd|aj)<<2)))
	if bw == -1 {
		goto aL
	}
	al = bw + ak
	bx = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if bx == c {
		an = al
		goto u
	}
	K = al
	L = bx
aM:
	de = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if de != aj {
		goto m
	}
	if L == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(L)+12))
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if by != df {
		goto m
	}
	dg = Fn28009(m, L+16, c+16, by)
	a = m.M
	if dg == 0 {
		an = K
		goto u
	}
m:
	bz = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bz == -1 {
		goto aN
	}
	am = bz + ak
	bA = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bA != c {
		K = am
		L = bA
		goto aM
	}
	an = am
u:
	ao = an
v:
	ap = ao
	goto ao
ae:
	if aa != 45 {
		goto h
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((c1-58)&255) < 246 {
		goto h
	}
	goto af
ag:
	bj = 2
	goto ah
ai:
	bk = ac ^ -1 + G
	bl = ae
	af = bh + 1
aO:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bm = (c2 - 48) & 255
	if 9 < uint32(bm) {
		k = v
		goto c
	}
	ag = bl*10 + bm
	*(*int32)(unsafe.Add(a, uint32(ab))) = ag
	bn = 1
	bo = bk - bn
	if bo != 0 {
		bk = bo
		bl = ag
		af = af + bn
		goto aO
	}
	H = ag
	goto aj
ak:
	if H-1 < 0 {
		k = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0 - H
	goto al
l:
	ai = ah
	goto r
am:
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(I) < uint32(c5) {
		goto aP
	}
aQ:
	ai = 0
	goto r
aP:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bq = c6 + I<<4
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+8)))
	if c7 != 0 {
		ah = bq
		goto l
	}
	goto aQ
aR:
	ah = bp
	goto l
q:
	bu = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bu != -1 {
		bt = bu
		goto an
	}
	goto aR
aJ:
	db = Fn11774(m, c)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = dc
	goto aK
aL:
	ao = 0
	goto v
aN:
	ao = 0
	goto v
ap:
	bL = ap
	goto az
i:
	dp = Fn11293(m, bB, y, b+72)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto ay
aq:
	if aq != 45 {
		goto i
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if uint32((dj-58)&255) < 246 {
		goto i
	}
	goto ar
as:
	bF = 2
	goto at
au:
	bG = at ^ -1 + N
	bH = av
	aw = bD + 1
aS:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bI = (dk - 48) & 255
	if 9 < uint32(bI) {
		l = w
		goto d
	}
	ax = bH*10 + bI
	*(*int32)(unsafe.Add(a, uint32(as))) = ax
	bJ = 1
	bK = bG - bJ
	if bK != 0 {
		bG = bK
		bH = ax
		aw = aw + bJ
		goto aS
	}
	O = ax
	goto av
aw:
	if O-1 < 0 {
		l = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 0 - O
	goto ax
}
func Fn5237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, aR, d, aS, aT, c, aU, aV, aW, aX, aY, aZ, a0, b, i, x int32
	var a1, E, a2, a3, V, W, a4, X, F, a5, a6, Y, a7, a8, G, Z int32
	var a9, ba, bb, bc, H, bd, be, aa, bf, bg, ab, ac, ad, ae, af, bh int32
	var f, ag, ah, ai, aj, ak, bi, j, bj, bk, bl, al, bm, am, g, h int32
	var y, I, bn, bo, bp, an, bq, ao, J, ap, aq, br, bs, ar, bt, bu int32
	var bv, bw, bx, by, k, bz, bA, as, bB, at, bC, bD, bE, bF, bG, bH int32
	var bI, au, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, K, av, bS, bT, z int32
	var aw, bU, l, bV, bW, ax, bX, ay, bY, az, n, aA, bZ, aB, b0, o int32
	var aC, b1, aD, b2, b3, b4, L, N, s, t, u, v, b5, O, p, A int32
	var b6, aE, b7, aF, b8, b9, ca, P, aG, cb, cc, cd, ce, aH, cf, cg int32
	var ch, B, ci, aI, aJ, Q, q, R, w, aK, S, aL, aM, C, D, aN int32
	var aO, cj, ck, cl, T, cm, cn, r, co, cp, aP, cq, U, cr, aQ, cs int32
	_, _, _ = aV, bn, cg
	e = 0
	aR = m.G0
	d = aR - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aS == 8 {
		goto t
	}
u:
	aU = *(*int32)(unsafe.Add(a, _consts[27]))
	aV = Fn9987(m, aU, 8413250, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	return
w:
	a0 = m.G0
	b = a0 - 32
	m.G0 = b
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-9) <= 4294967291 {
		goto x
	}
	E = l0 + 48
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a2 == 6 {
		goto y
	}
	V = 1
	W = Fn9547(m, E, V)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if W != 0 {
		X = W
		goto k
	}
	s = E
	t = V
	u = 4
	v = 9
d:
	Fn9530(m, v, t, 0, u, s)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	O = -1
l:
	m.G0 = b + 32
	if O == -1 {
		goto z
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if b6&2 != 0 {
		goto A
	}
	cb = Fn5451(m, c, A, p)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if 0 <= cb {
		goto m
	}
	Fn9443(m, A)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
B:
	aX = Fn5550(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if 0 <= aX {
		goto w
	}
	Fn5017(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto v
t:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(aT-8)))
	if c != 0 {
		goto B
	}
	goto u
a:
	return
x:
	Fn9529(m, 5, 8)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	s = e
	t = e
	u = e
	v = 1
	goto d
k:
	F = l0 - -64
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a5 == 4 {
		goto C
	}
	Y = 2
	a7 = Fn9553(m, F, b+16, Y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		L = F
		N = Y
		goto i
	}
D:
	G = l0 + 96
	Z = 4
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if a9 == Z {
		goto E
	}
	bb = Fn9553(m, G, b+20, 4)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		L = G
		N = Z
		goto i
	}
F:
	H = l0 + 112
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bd == 4 {
		goto G
	}
	aa = 5
	bf = Fn9553(m, H, b+12, aa)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		L = H
		N = aa
		goto i
	}
H:
	if x == 5 {
		g = e
		h = e
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if ab == 3 {
		f = 1
		goto n
	}
	ac = 2
	if ab != ac {
		goto I
	}
	f = 0
n:
	if uint32(x) < 7 {
		g = f
		h = e
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if ag == 3 {
		j = 1
		goto o
	}
	ah = 2
	if ag != ah {
		goto J
	}
	j = 0
o:
	if x != 8 {
		g = f
		h = j
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if bj == 1 {
		g = f
		h = j
		goto c
	}
	bk = Fn5444(m, l0+160, b+28, b+24)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != -1 {
		g = f
		h = j
		goto c
	}
	al = 0
	Fn8929(m, al, 2, 8536283, al)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	g = f
	h = j
c:
	y = l0 + 80
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	bn = base.B2i32(I != 7)
	if I != 7 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+24))
	if bp != 0 {
		goto p
	}
	an = 0
	Fn8929(m, an, 2, 8391467, an)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	O = -1
	goto l
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	X = a3
	goto k
i:
	s = L
	t = N
	u = e
	v = 9
	goto d
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	goto D
E:
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba
	goto F
G:
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	goto H
I:
	ad = 6
	ae = l0 + 128
	af = Fn9550(m, ae, ad)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if af == 2 {
		s = ae
		t = ad
		u = ac
		v = 9
		goto d
	}
	f = base.B2i32(af != 0)
	goto n
J:
	ai = 7
	aj = l0 + 144
	ak = Fn9550(m, aj, ai)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ak == 2 {
		s = aj
		t = ai
		u = ah
		v = 9
		goto d
	}
	j = base.B2i32(ak != 0)
	goto o
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = g + h + base.B2i32(ao != J) + base.B2i32(ap != J) + base.B2i32(ao|ap != J) + 5
	if I != 7 {
		goto K
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+24))
	ar = aq + bs + 1
L:
	Fn5445(m, b, ar, 9105873, 7)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn5484(m, b, X)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn5481(m, b, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bx == 7 {
		goto M
	}
	k = Fn5557(m, c, y)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn5484(m, b, k)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if as&64 != 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	at = bB - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto e
	}
	if as&128 != 0 {
		goto N
	}
	Fn9443(m, k)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
e:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5481(m, b, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5481(m, b, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if g != 0 {
		goto O
	}
P:
	if h != 0 {
		goto Q
	}
R:
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bJ == 0 {
		goto q
	}
	if au == 0 {
		goto q
	}
	Fn5446(m, b, 9191741, 5)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5484(m, b, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
S:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5484(m, b, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
T:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bQ != 7 {
		goto r
	}
	Fn5446(m, b, 9038234, 4)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	av = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if av == 0 {
		goto r
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(K)+16))
	z = bT
	aw = av
U:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if bU == 0 {
		goto f
	}
	l = Fn5557(m, c, z)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn5484(m, b, l)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ax&64 != 0 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	ay = bX - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto f
	}
	if ax&128 != 0 {
		goto V
	}
	Fn9443(m, l)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
f:
	az = aw - 1
	if az != 0 {
		z = z + (bS<<1&8 ^ 24)
		aw = az
		goto U
	}
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aA&64 != 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto g
	}
	if aA&128 != 0 {
		goto W
	}
	Fn9443(m, n)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aC&64 != 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	aD = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto h
	}
	if aC&128 != 0 {
		goto X
	}
	Fn9443(m, o)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
h:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = b4
	O = 0
	goto l
K:
	ar = aq
	goto L
M:
	Fn5446(m, b, 9357320, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto e
N:
	Fn28045(m, k)
	a = m.M
	goto e
O:
	Fn5446(m, b, 9009897, 4)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto P
Q:
	Fn5446(m, b, 9118497, 7)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto R
q:
	if au == 0 {
		goto T
	}
	Fn5446(m, b, 9090847, 4)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto S
V:
	Fn28045(m, l)
	a = m.M
	goto f
W:
	Fn28045(m, n)
	a = m.M
	goto g
X:
	Fn28045(m, o)
	a = m.M
	goto h
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	Fn9443(m, A)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if aH == 0 {
		goto Y
	}
	if aH&2 != 0 {
		goto s
	}
	B = Fn5463(m, c, d+12)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if B != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if aE != 0 {
		goto ab
	}
ac:
	Fn11750(m, c+136, p)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+140))
	P = ca
	aG = b9
ad:
	if p != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = p + P
	goto m
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(p) < uint32(b7-aF) {
		P = aF
		aG = aE
		goto ad
	}
	goto ac
ae:
	base.MemoryCopy(m, P+aG, A, p)
	goto af
Y:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cg = Fn5491(m, l0, l1, c, 0, cf)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
s:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = Fn5554(m, c)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(T))) = 3820
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	*(*uint8)(unsafe.Add(a, uint32(T)+4)) = uint8(cn)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if co != 10 {
		goto ag
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	if aQ&65280 == 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cs + 1
	goto b
Z:
	aI = 9123169
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aJ == 0 {
		goto ah
	}
	Q = B + 1
	q = aI
	R = 6
	w = aJ
ai:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if w != aK {
		C = q
		D = w
		goto j
	}
	if aK == 0 {
		C = q
		D = w
		goto j
	}
	if R == 0 {
		C = q
		D = w
		goto j
	}
	S = 1
	aL = q + S
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aM != 0 {
		Q = Q + S
		q = aL
		R = R - S
		w = aM
		goto ai
	}
	C = aL
	D = 0
j:
	aN = C
	aO = D
aj:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	Fn9443(m, B)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if aO-cj == 0 {
		goto s
	}
	goto aa
ah:
	aN = aI
	aO = 0
	goto aj
ag:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if aP&65280 == 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cq + 1
	goto b
}
func Fn5547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cE, p, aN, cF, aO, aP, g, cG, cH, c, aQ, aR, cI, b, aS, q int32
	var aT, w, x, aU, cJ, aV, cK, aW, y, aX, z, cL, i, aY, cM, aZ int32
	var cN, cO, n, cP, cQ, cR, cS, a0, a1, a2, A, B, a3, cT, a4, cU int32
	var a5, C, a6, D, cV, cW, cX, r, a7, a8, E, F, a9, cY, ba, cZ int32
	var bb, G, bc, H, c0, c1, c2, I, bd, be, J, K, bf, c3, bg, c4 int32
	var bh, L, bi, N, c5, O, s, bj, P, Q, bk, c6, bl, c7, bm, R int32
	var bn, S, c8, j, bo, c9, bp, da, db, dc, dd, o, de, df, dg, dh int32
	var T, di, dj, dk, bq, br, U, V, bs, dl, bt, dm, bu, W, bv, X int32
	var bw, dn, bx, do, t, by, bz, Y, Z, bA, dp, bB, dq, bC, aa, bD int32
	var ab, dr, ds, dt, du, dv, ac, bE, bF, ad, ae, bG, dw, bH, dx, bI int32
	var af, bJ, ag, dy, ah, bK, bL, ai, aj, bM, dz, bN, dA, bO, ak, bP int32
	var al, dB, bQ, dC, dD, dE, dF, am, bR, dG, bS, k, bT, dH, dI, u int32
	var bU, dJ, dK, dL, bV, dM, dN, an, bW, bX, ao, ap, bY, dO, bZ, dP int32
	var b0, aq, b1, ar, dQ, b2, b3, b4, as, at, b5, dR, b6, dS, b7, au int32
	var b8, av, dT, v, b9, dU, aw, ca, dV, cb, h, cc, dW, dX, e, cd int32
	var ce, dY, f, cf, cg, ch, ax, ay, ci, dZ, cj, d0, ck, az, cl, aA int32
	var d1, d2, d3, d4, aB, d5, aC, cm, cn, aD, aE, co, d6, cp, d7, cq int32
	var aF, cr, aG, d8, cs, ct, cu, aH, aI, cv, d9, cw, ea, cx, aJ, cy int32
	var aK, eb, ec, ed, ee, ef, aL, eg, eh, ei, ej, aM, cz, l, cA, ek int32
	var cB, el, cC, d, em, cD int32
	var en, eo, ep, eq float64
	cE = m.G0
	p = cE - 16
	m.G0 = p
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aN != 0 {
		goto C
	}
D:
	cD = 0
E:
	m.G0 = p + 16
	return cD
c:
	Fn11882(m, d, 0)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto b
	}
	cD = -1
	goto E
C:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aO = 0
	aP = aN
	g = cF
F:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if cG&4 != 0 {
		goto G
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = cH
	aQ = g + 24
H:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aR == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	if aR == 10 {
		goto I
	}
	b = g
J:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aS != 4 {
		r = aS
		goto i
	}
	q = c + 16
	aT = 8439155
	if q == aT {
		goto K
	}
	w = q
	x = aT
	aU = 4
L:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[28]))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[28]))))
	if aV == aW {
		goto M
	}
	z = aV - aW
j:
	if z == 0 {
		goto N
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a1 != 4 {
		r = a1
		goto i
	}
	a2 = 8448339
	if q == a2 {
		goto O
	}
	A = q
	B = a2
	a3 = 4
P:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[28]))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[28]))))
	if a4 == a5 {
		goto Q
	}
	D = a4 - a5
k:
	if D == 0 {
		goto R
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = cX
i:
	if r == 14 {
		goto S
	}
	I = r
T:
	if I == 11 {
		goto U
	}
	O = I
V:
	if O != 10 {
		t = O
		goto f
	}
	s = c + 16
	bj = 8460120
	if s == bj {
		goto W
	}
	P = s
	Q = bj
	bk = 10
X:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[28]))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[28]))))
	if bl == bm {
		goto Y
	}
	S = bl - bm
l:
	if S != 0 {
		goto Z
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if c8 != 6 {
		goto aa
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if j == 0 {
		goto ab
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bo&64 != 0 {
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	bp = c9 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto g
	}
	if bo&128 == 0 {
		goto ac
	}
	Fn28045(m, j)
	a = m.M
g:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dd != 6 {
		goto ad
	}
ab:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if de&64 != 0 {
		T = o
		goto m
	}
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = df + 1
	T = o
m:
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(di)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = T
a:
	cC = aP - 1
	if cC != 0 {
		aO = c
		aP = cC
		g = aQ
		goto F
	}
	goto D
G:
	c = aO
	aQ = g + 16
	goto H
I:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	b = cI + 8
	goto J
K:
	z = 0
	goto j
ae:
	z = 0
	goto j
M:
	y = 1
	aX = aU - y
	if aX != 0 {
		w = w + y
		x = x + y
		aU = aX
		goto L
	}
	goto ae
N:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cL != 6 {
		goto af
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto ag
	}
ah:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cP&64 != 0 {
		a0 = n
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	goto a
af:
	d = 8438992
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0
	goto a
ai:
	cR = Fn11655(m, b)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	a0 = cR
	goto n
ag:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aY&64 != 0 {
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	aZ = cM - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto h
	}
	if aY&128 != 0 {
		goto aj
	}
	Fn9443(m, i)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
h:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cO != 6 {
		goto ai
	}
	goto ah
aj:
	Fn28045(m, i)
	a = m.M
	goto h
b:
	return 0
O:
	D = 0
	goto k
ak:
	D = 0
	goto k
Q:
	C = 1
	a6 = a3 - C
	if a6 != 0 {
		A = A + C
		B = B + C
		a3 = a6
		goto P
	}
	goto ak
R:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cV == 4 {
		cW = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cW
		goto a
	}
	d = 8448234
	goto c
S:
	a7 = c + 16
	a8 = 8437799
	if a7 == a8 {
		goto al
	}
	E = a7
	F = a8
	a9 = 14
am:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+uint32(_consts[28]))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[28]))))
	if ba == bb {
		goto an
	}
	H = ba - bb
o:
	if H == 0 {
		goto ao
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = c2
	goto T
al:
	H = 0
	goto o
ap:
	H = 0
	goto o
an:
	G = 1
	bc = a9 - G
	if bc != 0 {
		E = E + G
		F = F + G
		a9 = bc
		goto am
	}
	goto ap
ao:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch c0 - 4 {
	case 0:
	case 1:
		goto aq
	default:
		d = 8437522
		goto c
	}
	eo = Fn11654(m, b)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = eo
	goto a
aq:
	en = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = en
	goto a
f:
	if t == 13 {
		goto ar
	}
	ac = t
as:
	if ac == 3 {
		goto at
	}
	ah = ac
au:
	if ah != 4 {
		an = ah
		goto p
	}
	bK = c + 16
	bL = 8734635
	if bK == bL {
		goto av
	}
	ai = bK
	aj = bL
	bM = 4
aw:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[28]))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+uint32(_consts[28]))))
	if bN == bO {
		goto ax
	}
	al = bN - bO
q:
	if al != 0 {
		goto ay
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dB&254 == 6 {
		goto az
	}
	d = 8533122
	goto c
Z:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bq != 10 {
		t = bq
		goto f
	}
	br = 8550451
	if s == br {
		goto aA
	}
	U = s
	V = br
	bs = 10
aB:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[28]))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[28]))))
	if bt == bu {
		goto aC
	}
	X = bt - bu
r:
	if X == 0 {
		goto aD
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = do
	goto f
aa:
	dj = Fn11668(m, b)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(dj)
	goto a
ad:
	dg = Fn11655(m, b)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	T = dg
	goto m
ac:
	Fn9443(m, j)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	goto g
aE:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch da - 4 {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
		d = 8437719
		goto c
	}
U:
	bd = c + 16
	be = 8437814
	if bd == be {
		goto aH
	}
	J = bd
	K = be
	bf = 11
aI:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[28]))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+uint32(_consts[28]))))
	if bg == bh {
		goto aJ
	}
	N = bg - bh
s:
	if N == 0 {
		goto aE
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = c5
	goto V
aH:
	N = 0
	goto s
aK:
	N = 0
	goto s
aJ:
	L = 1
	bi = bf - L
	if bi != 0 {
		J = J + L
		K = K + L
		bf = bi
		goto aI
	}
	goto aK
W:
	S = 0
	goto l
aL:
	S = 0
	goto l
Y:
	R = 1
	bn = bk - R
	if bn != 0 {
		P = P + R
		Q = Q + R
		bk = bn
		goto X
	}
	goto aL
aF:
	eq = Fn11654(m, b)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = eq
	goto a
aG:
	ep = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = ep
	goto a
aA:
	X = 0
	goto r
aM:
	X = 0
	goto r
aC:
	W = 1
	bv = bs - W
	if bv != 0 {
		U = U + W
		V = V + W
		bs = bv
		goto aB
	}
	goto aM
aD:
	bw = 8609004
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dn != 4 {
		d = bw
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	if bx < 0 {
		d = bw
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bx
	goto a
ar:
	by = c + 16
	bz = 8716114
	if by == bz {
		goto aN
	}
	Y = by
	Z = bz
	bA = 13
aO:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+uint32(_consts[28]))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[28]))))
	if bB == bC {
		goto aP
	}
	ab = bB - bC
t:
	if ab == 0 {
		goto aQ
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = dv
	goto as
aN:
	ab = 0
	goto t
aR:
	ab = 0
	goto t
aP:
	aa = 1
	bD = bA - aa
	if bD != 0 {
		Y = Y + aa
		Z = Z + aa
		bA = bD
		goto aO
	}
	goto aR
aQ:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch dr - 4 {
	case 0:
		goto aS
	case 1:
	default:
		d = 8716091
		goto c
	}
	dt = Fn11642(m, b, 0)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dt
	goto a
aS:
	ds = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ds
	goto a
p:
	if an == 8 {
		goto aT
	}
	b2 = an
aU:
	if b2 != 7 {
		goto u
	}
	b3 = c + 16
	b4 = 8771312
	if b3 == b4 {
		goto aV
	}
	as = b3
	at = b4
	b5 = 7
aW:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+uint32(_consts[28]))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+uint32(_consts[28]))))
	if b6 == b7 {
		goto aX
	}
	av = b6 - b7
v:
	if av != 0 {
		goto u
	}
	dT = m.G0
	v = dT - 16
	m.G0 = v
	b9 = -1
	if l0 == 0 {
		l = b9
		goto d
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dU != 7 {
		l = b9
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	ca = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if ca != 0 {
		goto aY
	}
aZ:
	l = 0
d:
	m.G0 = v + 16
	if l == 0 {
		goto a
	}
	d = 8524388
	goto c
ay:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = dN
	goto p
az:
	Fn5443(m, l0, b)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
	goto a
a0:
	bQ = 8524360
	if l0 == 0 {
		d = bQ
		goto c
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dC != 7 {
		d = bQ
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dD == 0 {
		goto a1
	}
a2:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	bR = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bR == 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(am)+16))
	bS = bR
	k = dG
	bT = 0
a3:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if dH&4 != 0 {
		goto a4
	}
	dI = *(*int32)(unsafe.Add(a, uint32(k)+20))
	u = dI
	bU = k + 24
a5:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if dJ == 0 {
		goto w
	}
	if u == 0 {
		goto w
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9273(m, dK, 8703260, u+16, k)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
w:
	bV = bS - 1
	if bV != 0 {
		bS = bV
		k = bU
		bT = u
		goto a3
	}
	goto a
at:
	bE = c + 16
	bF = 8703260
	if bE == bF {
		goto a6
	}
	ad = bE
	ae = bF
	bG = 3
a7:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[28]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+uint32(_consts[28]))))
	if bH == bI {
		goto a8
	}
	ag = bH - bI
x:
	if ag == 0 {
		goto a0
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = dy
	goto au
a6:
	ag = 0
	goto x
a9:
	ag = 0
	goto x
a8:
	af = 1
	bJ = bG - af
	if bJ != 0 {
		ad = ad + af
		ae = ae + af
		bG = bJ
		goto a7
	}
	goto a9
av:
	al = 0
	goto q
ba:
	al = 0
	goto q
ax:
	ak = 1
	bP = bM - ak
	if bP != 0 {
		ai = ai + ak
		aj = aj + ak
		bM = bP
		goto aw
	}
	goto ba
a1:
	dE = Fn9271(m)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dE
	goto a2
a4:
	u = bT
	bU = k + 16
	goto a5
u:
	*(*int32)(unsafe.Add(a, uint32(p))) = c + 16
	Fn8929(m, 0, 2, 9264177, p)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	goto a
bb:
	cA = 8618358
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ek != 4 {
		d = cA
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)))
	if cB < 0 {
		d = cA
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cB
	goto a
aT:
	bW = c + 16
	bX = 8802309
	if bW == bX {
		goto bc
	}
	ao = bW
	ap = bX
	bY = 8
bd:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+uint32(_consts[28]))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+uint32(_consts[28]))))
	if bZ == b0 {
		goto be
	}
	ar = bZ - b0
y:
	if ar == 0 {
		goto bb
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = dQ
	goto aU
bc:
	ar = 0
	goto y
bf:
	ar = 0
	goto y
be:
	aq = 1
	b1 = bY - aq
	if b1 != 0 {
		ao = ao + aq
		ap = ap + aq
		bY = b1
		goto bd
	}
	goto bf
aV:
	av = 0
	goto v
bg:
	av = 0
	goto v
aX:
	au = 1
	b8 = b5 - au
	if b8 != 0 {
		as = as + au
		at = at + au
		b5 = b8
		goto aW
	}
	goto bg
aY:
	dV = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	cb = 0
	h = dV
	cc = ca
bh:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if dW&4 != 0 {
		goto bi
	}
	dX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	e = dX
	cd = h + 24
bj:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ce == 0 {
		goto e
	}
	if e == 0 {
		goto e
	}
	if ce == 10 {
		goto bk
	}
	f = h
bl:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cf == 9 {
		goto bm
	}
	aC = cf
bn:
	if aC == 4 {
		goto bo
	}
	cs = aC
bp:
	if cs == 3 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(v))) = e + 16
	Fn8929(m, 0, 2, 9264202, v)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
e:
	cz = cc - 1
	if cz != 0 {
		cb = e
		h = cd
		cc = cz
		goto bh
	}
	goto aZ
bi:
	e = cb
	cd = h + 16
	goto bj
bk:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	f = dY + 8
	goto bl
bm:
	cg = e + 16
	ch = 8698005
	if cg == ch {
		goto bs
	}
	ax = cg
	ay = ch
	ci = 9
bt:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[28]))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+uint32(_consts[28]))))
	if cj == ck {
		goto bu
	}
	aA = cj - ck
z:
	if aA == 0 {
		goto bv
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = d5
	goto bn
bs:
	aA = 0
	goto z
bw:
	aA = 0
	goto z
bu:
	az = 1
	cl = ci - az
	if cl != 0 {
		ax = ax + az
		ay = ay + az
		ci = cl
		goto bt
	}
	goto bw
bv:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if d1 == 4 {
		goto bx
	}
	d3 = Fn11642(m, f, 0)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto b
	}
	aB = d3
by:
	if 6 < uint32(aB) {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aB
	goto e
bx:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = d2
	goto by
bz:
	l = -1
	goto d
bA:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if eg == 4 {
		goto bB
	}
	ei = Fn11642(m, f, 0)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto b
	}
	aM = ei
bC:
	if aM < 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aM * 1000
	goto e
bE:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ec == 4 {
		goto bF
	}
	ee = Fn11642(m, f, 0)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	aL = ee
bG:
	if aL < 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aL * 1000
	goto e
bo:
	cm = e + 16
	cn = 8802520
	if cm == cn {
		goto bI
	}
	aD = cm
	aE = cn
	co = 4
bJ:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[28]))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+uint32(_consts[28]))))
	if cp == cq {
		goto bK
	}
	aG = cp - cq
A:
	if aG == 0 {
		goto bE
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = d8
	goto bp
bI:
	aG = 0
	goto A
bL:
	aG = 0
	goto A
bK:
	aF = 1
	cr = co - aF
	if cr != 0 {
		aD = aD + aF
		aE = aE + aF
		co = cr
		goto bJ
	}
	goto bL
bq:
	ct = e + 16
	cu = 8631676
	if ct == cu {
		goto bM
	}
	aH = ct
	aI = cu
	cv = 3
bN:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[28]))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+uint32(_consts[28]))))
	if cw == cx {
		goto bO
	}
	aK = cw - cx
B:
	if aK == 0 {
		goto bA
	}
	goto br
bM:
	aK = 0
	goto B
bP:
	aK = 0
	goto B
bO:
	aJ = 1
	cy = cv - aJ
	if cy != 0 {
		aH = aH + aJ
		aI = aI + aJ
		cv = cy
		goto bN
	}
	goto bP
bF:
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = ed
	goto bG
bH:
	l = -1
	goto d
bB:
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = eh
	goto bC
bD:
	l = -1
	goto d
}
func Fn5932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aS, b, r, x, Y, aT, aU, aV, aW, y, aX, i, aY, aZ, d int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, Z, ba, bb, bc, bd, be int32
	var bf, aa, bg, bh, bi, bj, bk, bl, bm, bn, bo, ab, ac, bp, ad, ae int32
	var z, bq, A, B, C, af, ag, ah, D, ai, E, br, bs, bt, aj, bu int32
	var ak, bv, s, al, bw, bx, t, am, by, an, ao, bz, bA, ap, F, bB int32
	var G, H, I, aq, ar, as, J, at, K, bC, bD, au, bE, bF, e, bG int32
	var j, k, L, bH, av, N, bI, O, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, aw, bX, bY, bZ, b0, f, b1, l, n, P int32
	var b2, ax, Q, b3, R, b4, b5, b6, b7, g, b8, ay, b9, az, ca, cb int32
	var cc, cd, ce, cf, cg, aA, ch, ci, cj, ck, h, cl, o, p, S, cm int32
	var aB, T, cn, U, co, cp, cq, cr, aC, aD, cs, ct, cu, cv, V, cw int32
	var q, cx, cy, u, W, v, X, aE, cz, cA, cB, cC, cD, cE, aF, cF int32
	var cG, aG, cH, cI, aH, cJ, cK, cL, cM, aI, cN, cO, cP, aJ, cQ, cR int32
	var cS, c int32
	var aK, aL, aM, cT, aN, cU, cV, aO, aP, aQ, cW, cX, aR, cY, cZ int64
	var c0, c1, c2, c3, c4, c5 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aU, aY, be, bl, bR, cb, ct, cx, cz, cC, cF, cH, cJ, cL, cO, cR
	w = l1
	aS = m.G0
	b = aS - 2128
	m.G0 = b
	r = l0 + 16
	x = r + w<<2
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if Y == 0 {
		goto m
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[29]))) = uint16(w)
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30]))) = aW
	y = b + 1104
	aX = m.G0
	i = aX - 16
	m.G0 = i
	if y != 0 {
		goto n
	}
o:
	m.G0 = i + 16
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	aN = 1000
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	cV = base.I64_div_s(cU, aN)
	d = l0 + 83044
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+120)))
	if a1 != 1 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+120)))
	if a3 == 1 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = Fn5915(m, a5, 9352080, 15)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	a9 = 1
	*(*uint16)(unsafe.Add(a, uint32(a8)+120)) = uint16(a9)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+164))
	*(*int32)(unsafe.Add(a, uint32(Z)+164)) = ba + 15
e:
	bb = Fn5916(m, l0, l2, l3, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == -1 {
		goto r
	}
	aa = Fn5917(m, l0, l0+83024)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if aa <= 0 {
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+120)))
	if bj == 1 {
		goto t
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	switch bn - 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
f:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cv != 0 {
		goto w
	}
	u = 0
x:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))))
	if W != 0 {
		v = u
		X = W
		goto g
	}
	if u == 0 {
		goto p
	}
	v = u
	X = W
g:
	if X&65535 != 0 {
		goto y
	}
	if (v^1)&base.B2i32(aa != -1) == 0 {
		goto z
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = aI
	c = aI
b:
	m.G0 = b + 2128
	return base.I32_extend16_s(c)
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	aT = *(*int32)(unsafe.Add(a, _consts[33]))
	aU = Fn10008(m, aT, 0, 8598428, b)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		c = 65535
		goto b
	}
a:
	return 0
n:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	aY = Fn27780(m, 0, 1000, i+8)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aL = 1000000000
	aM = base.I64_div_u_s(aK, aL)
	*(*int64)(unsafe.Add(a, uint32(y))) = aM
	aZ = base.I32_div_u_s(base.I32_wrap_i64(aK-aM*aL), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(aZ)
	goto o
h:
	cQ = *(*int32)(unsafe.Add(a, _consts[33]))
	cR = Fn9987(m, cQ, aJ, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	c = 65535
	goto b
q:
	cN = *(*int32)(unsafe.Add(a, _consts[33]))
	cO = Fn9987(m, cN, 8454929, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	c = 65535
	goto b
r:
	bd = *(*int32)(unsafe.Add(a, _consts[33]))
	be = Fn9987(m, bd, 8598556, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	c = 65535
	goto b
s:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))))
	v = 0
	X = bh
	goto g
t:
	bk = *(*int32)(unsafe.Add(a, _consts[33]))
	bl = Fn9987(m, bk, 8762304, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = 65535
	goto b
v:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ce = Fn9116(m, b+1104, 1024, 8431240, b - -64)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	aA = Fn11258(m, cg, b+1104, ce)
	a = m.M
	if aA != 0 {
		goto A
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[36])))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))))
	h = Fn9467(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = o
	*(*uint16)(unsafe.Add(a, uint32(h)+36)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(ck)
	p = h + 8
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	c4 = *(*float64)(unsafe.Add(a, uint32(S)+24))
	c5 = *(*float64)(unsafe.Add(a, uint32(S)+32))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(S)+68)))
	aB = 0
	T = Fn5549(m, d, cj, ci, c4, c5, cm, aB, aB)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(U)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(U)+20))
	Fn5441(m, T, cp, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aC = h
B:
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30]))) = aD
	if aD != 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, _consts[33]))
	ct = Fn9987(m, cs, 8654294, 0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	c = 65535
	goto b
u:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))))
	ab = *(*int32)(unsafe.Add(a, uint32(r+bo<<2)))
	if ab != 0 {
		goto C
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bT
	bU = Fn9116(m, b+1104, 1024, 8953744, b+16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	aw = Fn11258(m, bW, b+1104, bU)
	a = m.M
	if aw != 0 {
		goto D
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[36])))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))))
	f = Fn9467(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = l
	*(*uint16)(unsafe.Add(a, uint32(f)+36)) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(b0)
	n = f + 8
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	c2 = *(*float64)(unsafe.Add(a, uint32(P)+24))
	c3 = *(*float64)(unsafe.Add(a, uint32(P)+32))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+68)))
	ax = 0
	Q = Fn5549(m, d, bZ, bY, c2, c3, b2, ax, ax)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	Fn5441(m, Q, b5, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	g = f
d:
	b8 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+36)) = uint16(b8)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(r+ay<<2))) = g
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	az = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30]))) = az
	if az != 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, _consts[33]))
	cb = Fn9987(m, ca, 8654331, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	c = 65535
	goto b
C:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	bp = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))))
	if bp != ad {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	z = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[36])))
	if z != bq {
		goto j
	}
	A = 0
	if z == A {
		E = A
		goto k
	}
	B = ae + 16
	C = d
	af = z
E:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ag == ah {
		goto F
	}
	E = ag - ah
k:
	if E == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	br = Fn9116(m, b+1104, 1024, 8953744, b+48)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	aj = Fn11258(m, bt, b+1104, br)
	a = m.M
	if aj != 0 {
		goto G
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))))
	bv = *(*int32)(unsafe.Add(a, uint32(r+ak<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(bv)+40))
	if s == 0 {
		goto H
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if al != 0 {
		goto I
	}
J:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[36])))
	e = Fn9467(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = j
	*(*uint16)(unsafe.Add(a, uint32(e)+36)) = uint16(j)
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ak)
	k = e + 8
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	c0 = *(*float64)(unsafe.Add(a, uint32(L)+24))
	c1 = *(*float64)(unsafe.Add(a, uint32(L)+32))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(L)+68)))
	av = 0
	N = Fn5549(m, d, bF, bE, c0, c1, bH, av, av)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(O)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(O)+20))
	Fn5441(m, N, bK, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	bO = Fn9116(m, b+80, 1024, 8953744, b+32)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = e
	bR = Fn11300(m, bQ, b+80, bO, b+1104)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	g = e
	goto d
F:
	D = 1
	ai = af - D
	if ai != 0 {
		B = B + D
		C = C + D
		af = ai
		goto E
	}
	E = A
	goto k
G:
	bu = *(*int32)(unsafe.Add(a, uint32(aj)))
	g = bu
	goto d
H:
	aJ = 9222499
	goto h
I:
	bw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+16))
	t = bx
	am = al
K:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if by == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if an == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	bz = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))))
	if bz != bA {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	F = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[36])))
	if F != bB {
		goto c
	}
	G = 0
	if F == G {
		K = G
		goto l
	}
	H = ap + 16
	I = d
	aq = F
L:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ar == as {
		goto M
	}
	K = ar - as
l:
	if K != 0 {
		goto c
	}
	bC = Fn5929(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != -1 {
		goto i
	}
	aJ = 8597006
	goto h
c:
	au = am - 1
	if au != 0 {
		t = t + (bw<<1&8 ^ 24)
		am = au
		goto K
	}
	goto J
M:
	J = 1
	at = aq - J
	if at != 0 {
		H = H + J
		I = I + J
		aq = at
		goto L
	}
	K = G
	goto l
D:
	bX = *(*int32)(unsafe.Add(a, uint32(aw)))
	g = bX
	goto d
A:
	ch = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = ch
	goto B
w:
	V = b + 1104
	cw = m.G0
	q = cw - 16
	m.G0 = q
	if V != 0 {
		goto N
	}
O:
	m.G0 = q + 16
	cW = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	aR = 1000
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	cZ = base.I64_div_s(cY, aR)
	u = base.B2i32(cW <= cX*aR-base.I64_extend32_s(cT*aN+cV)+cZ)
	goto x
N:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	cx = Fn27780(m, 0, 1000, q+8)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aP = 1000000000
	aQ = base.I64_div_u_s(aO, aP)
	*(*int64)(unsafe.Add(a, uint32(V))) = aQ
	cy = base.I32_div_u_s(base.I32_wrap_i64(aO-aQ*aP), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = base.I64_extend_i32_u(cy)
	goto O
y:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
	if aE != 0 {
		goto P
	}
Q:
	cB = *(*int32)(unsafe.Add(a, _consts[33]))
	cC = Fn9987(m, cB, 9247194, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	c = 65535
	goto b
P:
	cz = Fn11316(m, 25638516, aE)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto Q
z:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	aF = 1
	cF = Fn5452(m, cE, aF, aF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
	if aG != 0 {
		goto R
	}
S:
	aH = *(*int32)(unsafe.Add(a, _consts[33]))
	if v != 0 {
		goto T
	}
	cL = Fn9987(m, aH, 9289832, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	c = 65535
	goto b
R:
	cH = Fn11316(m, 25638516, aG)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto S
T:
	cJ = Fn9987(m, aH, 9289777, 0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	c = 65535
	goto b
}
func Fn6049(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, bK, b, bL, aw, bM, B, ax, bN, ay, bO, bP, bQ, j, q, bR int32
	var az, T, bS, bT, bU, bV, s, t, bW, bX, bY, aA, bZ, aB, b0, aC int32
	var aD, C, b1, b2, aE, U, k, u, V, aF, b3, b4, b5, aG, b6, aH int32
	var b7, aI, aJ, D, b8, b9, aK, W, r, ca, cb, cc, cd, ce, cf, v int32
	var cg, ch, aL, ci, d, w, cj, ck, cl, cm, aM, cn, aN, co, aO, cp int32
	var aP, cq, h, cr, x, cs, ct, aQ, cu, e, c, cv, cw, cx, cy, aR int32
	var n, cz, aS, aT, aU, X, Y, aV, cA, aW, cB, aX, Z, aY, aa, cC int32
	var aZ, cD, a0, a1, cE, cF, ab, ac, cG, a2, ad, a3, E, F, cH, a4 int32
	var cI, cJ, a5, ae, a6, af, G, cK, y, a7, cL, a8, cM, cN, cO, cP int32
	var a9, cQ, ba, cR, bb, cS, bc, cT, cU, bd, cV, be, cW, bf, z, cX int32
	var bg, bh, cY, bi, cZ, o, bj, c0, c1, ag, ah, c2, bk, ai, bl, H int32
	var I, c3, bm, c4, c5, bn, aj, bo, ak, J, c6, c7, c8, c9, da, db int32
	var bp, bq, dc, br, bs, dd, de, df, bt, f, dg, dh, g, p, l, di int32
	var dj, al, am, K, bu, an, L, N, ao, dk, ap, aq, ar, bv, bw, bx int32
	var as, by, at, bz, dl, dm, dn, bA, do, dp, dq, dr, bB, bC, au, O int32
	var ds, P, dt, du, bD, dv, dw, dx, A, dy, av, dz, dA, dB, dC, dD int32
	var bE, Q, dE, dF, R, dG, dH, dI, S, dJ, dK, bF, dL, dM, dN, bG int32
	var bH, bI, bJ, dO int32
	_, _, _, _, _, _, _, _, _ = bU, cb, cl, cE, cO, c0, c9, dm, dq
	i = 0
	bK = m.G0
	b = bK - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bL != 2 {
		goto K
	}
	B = l0 - -64
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ax != 6 {
		goto L
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
m:
	j = l0 + 48
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bR - 6 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
	db = *(*int32)(unsafe.Add(a, _consts[39]))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bp == 10 {
		goto P
	}
	br = j
	bs = bp
Q:
	switch bs&255 - 2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	case 5:
		goto W
	case 6:
		goto X
	case 7:
		goto Y
	case 8, 9, 13, 15:
		goto Z
	case 10:
		goto aa
	case 11:
		goto ab
	case 12:
		goto ac
	case 14:
		goto ad
	case 16:
		goto ae
	case 17:
		goto af
	default:
		bt = 8710982
	}
ag:
	f = bt
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn9541(m, db, 1, 8679924, b)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
n:
	Fn9530(m, bI, bJ, 0, bH, bG)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto b
K:
	aw = 2
	Fn9529(m, aw, aw)
	a = m.M
	bM = m.ExcPending
	if bM == 0 {
		bG = 0
		bH = i
		bI = 1
		bJ = i
		goto n
	}
a:
	return
L:
	if ax == 4 {
		goto ah
	}
	ay = 2
	bO = Fn9560(m, B, b+76, b+72, ay)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto m
	}
	bG = B
	bH = 28
	bI = 9
	bJ = ay
	goto n
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	goto m
d:
	di = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = di + int32(uint32(dj)>>14)&1
	am = *(*int32)(unsafe.Add(a, uint32(g)+28))
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K != 0 {
		goto ai
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bA < 0 {
		goto aj
	}
	if uint32(bA) < uint32(al) {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, _consts[39]))
	dq = Fn9987(m, dp, 8882761, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
p:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if dI&4 != 0 {
		goto ak
	}
q:
	if l == 0 {
		goto b
	}
	Fn11805(m, j)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto b
al:
	dh = *(*int32)(unsafe.Add(a, uint32(T)+12))
	g = T
	p = dh
	l = i
	goto d
O:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	cX = *(*int32)(unsafe.Add(a, _consts[40]))
	if z == cX {
		goto am
	}
	bi = z + 44
	cZ = *(*int32)(unsafe.Add(a, _consts[41]))
	o = *(*int32)(unsafe.Add(a, uint32(cZ)+100))
	bj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bj == 0 {
		goto an
	}
	ag = bj
ao:
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(ah+(c2|ag)<<2)))
	if bk == -1 {
		goto ap
	}
	ai = bk + ah
	bl = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if bl == o {
		ak = ai
		goto r
	}
	H = ai
	I = bl
aq:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if c3 != ag {
		goto g
	}
	if I == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bm != c4 {
		goto g
	}
	c5 = Fn28009(m, I+16, o+16, bm)
	a = m.M
	if c5 == 0 {
		ak = H
		goto r
	}
g:
	bn = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bn == -1 {
		goto ar
	}
	aj = bn + ah
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if bo != o {
		H = aj
		I = bo
		goto aq
	}
	ak = aj
r:
	J = ak
s:
	if J != 0 {
		goto as
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8842614
	c8 = *(*int32)(unsafe.Add(a, _consts[39]))
	c9 = Fn10008(m, c8, 0, 8440541, b - -64)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto b
N:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = 0
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bW&4 != 0 {
		goto at
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+(b0|t)<<2)))
	if aC == -1 {
		U = t
		goto h
	}
	aD = aC
au:
	C = aD + aB
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if b1 != t {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if b2 != 0 {
		goto t
	}
	k = C
u:
	if k != 0 {
		goto av
	}
aw:
	ca = *(*int32)(unsafe.Add(a, _consts[39]))
	cb = Fn9987(m, ca, 9239857, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
M:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	T = Fn10115(m, az)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if T != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	bT = *(*int32)(unsafe.Add(a, _consts[39]))
	bU = Fn10008(m, bT, 0, 8440635, b+16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
ax:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch cd - 6 {
	case 0:
		goto ay
	default:
	case 2:
		goto az
	}
	aL = Fn11650(m, k)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if aL == 0 {
		goto b
	}
	d = aL
v:
	w = Fn10044(m, d)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if w == 0 {
		goto aA
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aO&64 != 0 {
		h = w
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = cp - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		h = w
		goto e
	}
	if aO&128 != 0 {
		goto aB
	}
	Fn9443(m, d)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	h = w
e:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if cr == 6 {
		goto aC
	}
	aQ = Fn11650(m, r)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
	e = aQ
w:
	c = Fn11712(m, e, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if cw != 8 {
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, _consts[40]))
	if h != cx {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, _consts[41]))
	aR = *(*int32)(unsafe.Add(a, uint32(cy)+100))
	n = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != cz {
		goto f
	}
	aS = 16
	aT = c + aS
	aU = aR + aS
	if aT == aU {
		goto aD
	}
	if n == 0 {
		goto x
	}
	X = aT
	Y = aU
	aV = n
aE:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[28]))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[28]))))
	if aW == aX {
		goto aF
	}
	aa = aW - aX
y:
	if aa != 0 {
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	aZ = Fn9822(m, cC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if aZ != 0 {
		y = aZ
		goto aG
	}
f:
	a0 = h + 44
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 == 0 {
		goto aH
	}
	ab = a1
aI:
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac+(cG|ab)<<2)))
	if a2 == -1 {
		goto aJ
	}
	ad = a2 + ac
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if a3 == c {
		af = ad
		goto z
	}
	E = ad
	F = a3
aK:
	cH = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if cH != ab {
		goto i
	}
	if F == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a4 != cI {
		goto i
	}
	cJ = Fn28009(m, F+16, c+16, a4)
	a = m.M
	if cJ == 0 {
		af = E
		goto z
	}
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if a5 == -1 {
		goto aL
	}
	ae = a5 + ac
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if a6 != c {
		E = ae
		F = a6
		goto aK
	}
	af = ae
z:
	G = af
A:
	if G == 0 {
		goto aM
	}
	cK = *(*int32)(unsafe.Add(a, uint32(G)))
	y = cK
aG:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a7&64 != 0 {
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = cL - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto j
	}
	if a7&128 == 0 {
		goto aN
	}
	Fn28045(m, e)
	a = m.M
j:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bd&64 != 0 {
		g = y
		p = h
		l = i
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	be = cV - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		g = y
		p = h
		l = i
		goto d
	}
	if bd&128 != 0 {
		goto aO
	}
	Fn9443(m, c)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	g = y
	p = h
	l = i
	goto d
h:
	k = U
	goto u
at:
	bX = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if uint32(t) < uint32(bX) {
		goto aP
	}
aQ:
	k = 0
	goto u
aP:
	bY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aA = bY + 0
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if bZ != 0 {
		U = aA
		goto h
	}
	goto aQ
aR:
	U = t
	goto h
t:
	aE = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aE != -1 {
		aD = aE
		goto au
	}
	goto aR
av:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	V = 1
	aF = 0
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if b3&4 != 0 {
		goto aS
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+(b7|V)<<2)))
	if aI == -1 {
		W = aF
		goto k
	}
	aJ = aI
aT:
	D = aJ + aH
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if b8 != V {
		goto B
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if b9 != 0 {
		goto B
	}
	r = D
C:
	if r != 0 {
		goto ax
	}
	goto aw
k:
	r = W
	goto C
aS:
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(V) < uint32(b4) {
		goto aU
	}
aV:
	r = 0
	goto C
aU:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aG = b5 + 16
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if b6 != 0 {
		W = aG
		goto k
	}
	goto aV
aW:
	W = aF
	goto k
B:
	aK = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aK != -1 {
		aJ = aK
		goto aT
	}
	goto aW
ay:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cg&64 != 0 {
		d = v
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ch + 1
	d = v
	goto v
az:
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	h = cf
	goto e
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	ck = *(*int32)(unsafe.Add(a, _consts[39]))
	cl = Fn10008(m, ck, 0, 8440695, b+32)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aM&64 != 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = cn - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto b
	}
	if aM&128 != 0 {
		goto aX
	}
	Fn9443(m, d)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
aX:
	Fn28045(m, d)
	a = m.M
	goto b
aB:
	Fn28045(m, d)
	a = m.M
	h = w
	goto e
aC:
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if cs&64 != 0 {
		e = x
		goto w
	}
	ct = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ct + 1
	e = x
	goto w
aN:
	Fn9443(m, e)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto j
aM:
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	cN = *(*int32)(unsafe.Add(a, _consts[39]))
	cO = Fn10008(m, cN, 0, 8440602, b+48)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a9&64 != 0 {
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = cQ - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto l
	}
	if a9&128 != 0 {
		goto aY
	}
	Fn9443(m, e)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
l:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bb&64 != 0 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = cS - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto b
	}
	if bb&128 != 0 {
		goto aZ
	}
	Fn9443(m, c)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
aD:
	aa = 0
	goto y
x:
	aa = base.B2i32(uint32(n) < uint32(n)) - base.B2i32(uint32(n) < uint32(n))
	goto y
aF:
	Z = 1
	aY = aV - Z
	if aY != 0 {
		X = X + Z
		Y = Y + Z
		aV = aY
		goto aE
	}
	goto x
aH:
	cE = Fn11774(m, c)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = cF
	goto aI
aJ:
	G = 0
	goto A
aL:
	G = 0
	goto A
aY:
	Fn28045(m, e)
	a = m.M
	goto l
aZ:
	Fn28045(m, c)
	a = m.M
	goto b
aO:
	Fn28045(m, c)
	a = m.M
	g = y
	p = h
	l = i
	goto d
am:
	bg = 1
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	cY = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cY + bg
	g = bf + 48
	p = z
	l = bg
	goto d
an:
	c0 = Fn11774(m, o)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ag = c1
	goto ao
ap:
	J = 0
	goto s
ar:
	J = 0
	goto s
as:
	c6 = *(*int32)(unsafe.Add(a, uint32(J)))
	g = c6
	p = z
	l = i
	goto d
ae:
	bt = 8705109
	goto ag
S:
	f = 8780740
	goto c
R:
	f = 8800673
	goto c
Z:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	f = 8493992
	goto c
ad:
	f = 8896023
	goto c
ac:
	f = 8891287
	goto c
W:
	f = 8414685
	goto c
ab:
	f = 8839066
	goto c
aa:
	f = 8839331
	goto c
Y:
	f = 8869551
	goto c
V:
	f = 8758555
	goto c
U:
	f = 8494133
	goto c
T:
	f = 8459864
	goto c
X:
	dd = *(*int32)(unsafe.Add(a, uint32(br)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+16))
	df = *(*int32)(unsafe.Add(a, uint32(de)+4))
	f = df + 16
	goto c
P:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+16)))
	br = bq + 8
	bs = dc
	goto Q
o:
	bB = q - 32
	bC = q - 16
	au = *(*int32)(unsafe.Add(a, uint32(bC)))
	if au != 0 {
		goto a0
	}
a1:
	A = Fn9463(m)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(A))) = av
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = am + av*20
	dz = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(q-12))) = p
	*(*int32)(unsafe.Add(a, uint32(q-8))) = 4
	*(*int32)(unsafe.Add(a, uint32(bC))) = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = g
	*(*uint8)(unsafe.Add(a, uint32(A)+4)) = uint8(base.B2i32(uint32(av) < uint32(dz)))
	Fn11805(m, bB)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if l != 0 {
		goto a2
	}
	bE = 0
a3:
	*(*int32)(unsafe.Add(a, uint32(q-24))) = bE
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn11805(m, Q+32)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(am+dF*20)))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = R
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if dG&64 != 0 {
		goto a4
	}
	dH = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = dH + 1
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = 262
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	if al == 0 {
		goto D
	}
	bu = 0
	an = am
	L = bu
a5:
	N = *(*int32)(unsafe.Add(a, uint32(an)))
	if N == 0 {
		goto E
	}
	if N == K {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if ao != dk {
		goto E
	}
	ap = 0
	if ao == ap {
		at = ap
		goto G
	}
	aq = K + 16
	ar = N + 16
	bv = ao
a6:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bw == bx {
		goto a7
	}
	at = bw - bx
G:
	if at == 0 {
		goto F
	}
E:
	bz = L - 1
	if bu-al != bz {
		an = an + 20
		L = bz
		goto a5
	}
D:
	dl = *(*int32)(unsafe.Add(a, _consts[39]))
	dm = Fn9987(m, dl, 8883363, 0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto p
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0 - L
	if L != 1 {
		goto o
	}
	goto D
F:
	goto a8
a7:
	as = 1
	by = bv - as
	if by != 0 {
		aq = aq + as
		ar = ar + as
		bv = by
		goto a6
	}
	at = ap
	goto G
aj:
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto p
a0:
	O = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if O == 0 {
		goto H
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(O)+6)))
	if ds&4 == 0 {
		goto H
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if dt&64 != 0 {
		goto I
	}
	du = *(*int32)(unsafe.Add(a, uint32(P)))
	bD = du - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		goto I
	}
	Fn9443(m, P)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
I:
	Fn11577(m, O)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
H:
	Fn9443(m, au)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto a1
a2:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(q-28))) = dD
	*(*int32)(unsafe.Add(a, uint32(bB))) = dC
	bE = dB
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = 6
	goto b
ak:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if dJ&64 != 0 {
		goto J
	}
	dK = *(*int32)(unsafe.Add(a, uint32(S)))
	bF = dK - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		goto J
	}
	Fn9443(m, S)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
J:
	Fn11577(m, g)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn7846(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, bx, h, P, aA, by, aa, bz, bA, aB, aC, bB, i, ab, aD, ac int32
	var bC, bD, aE, bE, bF, ad, bG, bH, aF, aG, bI, ae, Q, R, aH, aI int32
	var aJ, aK, aL, bJ, b, e, s, f, bK, bL, af, ag, bM, B, bN, aM int32
	var aN, S, aO, aP, ah, aQ, ai, o, v, C, aR, aS, aT, D, E, aU int32
	var bO, aj, J, bP, aV, aW, aX, K, bQ, aY, bR, ak, al, aZ, a0, a1 int32
	var L, a2, c, am, j, g, an, d, w, ao, ap, bS, bT, N, bU, bV int32
	var F, bW, bX, G, bY, bZ, a3, a4, b0, b1, a5, a6, b2, b3, a7, p int32
	var t, a8, aq, a9, b4, ar, ba, bb, as, H, at, O, bc, au, bd, be int32
	var T, U, bf, bg, b5, bh, av, q, aw, bi, bj, bk, bl, bm, bn, ax int32
	var bo, bp, bq, x, k, y, l, z, V, br, ay, bs, r, u, bt, b6 int32
	var b7, b8, I, b9, ca, A, cb, bu, cc, cd, az, bv, bw, W, X, Y int32
	var Z, ce int32
	n = 0
	bx = m.G0
	h = bx - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 75
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(P-5) <= 4294967291 {
		goto p
	}
	aa = l0 + 48
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bz == 6 {
		goto q
	}
	aB = 1
	aC = Fn9547(m, aa, aB)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if aC == 0 {
		bv = aa
		bw = aB
		goto i
	}
	i = aC
r:
	ab = 1
	aD = 9356698
	if P == ab {
		b = ab
		e = aD
		s = n
		goto c
	}
	ac = l0 - -64
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bC == 4 {
		goto s
	}
	aE = 2
	bE = Fn9553(m, ac, h+12, aE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto j
	}
	W = 9
	X = 0
	Y = ac
	Z = aE
f:
	Fn9530(m, W, Z, 0, X, Y)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	return
p:
	aA = 1
	Fn9529(m, aA, 4)
	a = m.M
	by = m.ExcPending
	if by == 0 {
		W = aA
		X = 0
		Y = n
		Z = n
		goto f
	}
a:
	return
i:
	W = 9
	X = 4
	Y = bv
	Z = bw
	goto f
q:
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	i = bA
	goto r
c:
	f = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if f == 0 {
		goto t
	}
	if b == 0 {
		goto u
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.B2i32(s == af)|base.B2i32(ag != af) == af {
		goto v
	}
	if base.B2i32(b != 1)|s == 0 {
		goto w
	}
	if 0 < ag {
		goto x
	}
	aX = b + 1
	K = Fn9504(m, f, aX, 24)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(K))) = 94489280513
	aY = f * aX
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = bR
	al = K
	aZ = f
	a0 = aY
y:
	if ak <= 0 {
		goto z
	}
	a1 = 1
	L = i + 16
	a2 = 0
	c = a2
	am = ak
	j = al
	g = n
	an = aZ
	d = a2
	w = n
	ao = a0 + a1
A:
	if an == 0 {
		goto B
	}
	a7 = am
	p = j
	t = an
	a8 = ao
C:
	aq = c + L
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a9 != b4 {
		goto g
	}
	ar = c + b
	if uint32(a7) < uint32(ar) {
		goto g
	}
	if b == 0 {
		goto D
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ba == 0 {
		goto E
	}
	bb = 1
	as = aq + bb
	H = e
	at = b - bb
	O = ba
F:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if O != bc {
		T = H
		U = O
		goto h
	}
	if bc == 0 {
		T = H
		U = O
		goto h
	}
	if at == 0 {
		T = H
		U = O
		goto h
	}
	au = 1
	bd = H + au
	be = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if be != 0 {
		as = as + au
		H = bd
		at = at - au
		O = be
		goto F
	}
	T = bd
	U = 0
h:
	bf = T
	bg = U
G:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	bh = bg - b5
H:
	if bh != 0 {
		goto g
	}
	av = c - d + b
	if av != 0 {
		goto I
	}
J:
	x = c + (b - a1)
	k = av + g
	y = t - 1
	l = ar
	z = ar
d:
	V = x + 1
	br = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if V < br {
		c = V
		am = br
		j = p
		g = k
		an = y
		d = l
		w = z
		ao = a8
		goto A
	}
	if V == l {
		r = p
		u = k
		goto k
	}
	ay = V - l
	if ay != 0 {
		goto K
	}
L:
	r = p
	u = ay + k
k:
	bt = r + 16
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(bt+u))) = uint8(b6)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if b7&64 != 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b8 != 1 {
		goto l
	}
	I = Fn9507(m, r, 1, u, 24)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = u
	ca = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ca & -513
	az = I
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	goto b
j:
	if uint32(P) < 3 {
		b = ab
		e = aD
		s = n
		goto c
	}
	ad = l0 + 80
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bG == 6 {
		goto M
	}
	aF = 3
	aG = Fn9547(m, ad, aF)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if aG == 0 {
		bv = ad
		bw = aF
		goto i
	}
	ae = aG
N:
	Q = ae + 16
	R = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if P != 4 {
		b = R
		e = Q
		s = n
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aH == 3 {
		goto O
	}
	aI = 2
	if aH == aI {
		b = R
		e = Q
		s = n
		goto c
	}
	aJ = 4
	aK = l0 + 96
	aL = Fn9550(m, aK, aJ)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if aL == 2 {
		goto P
	}
	b = R
	e = Q
	s = base.B2i32(aL != 0)
	goto c
s:
	bD = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bD
	goto j
M:
	bH = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = bH
	goto N
O:
	b = R
	e = Q
	s = 1
	goto c
P:
	W = 9
	X = aI
	Y = aK
	Z = aJ
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	bK = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bK
	goto b
u:
	Fn9543(m, 3)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
v:
	Fn9538(m, 4, 9212334, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
w:
	B = Fn9504(m, f, 1, 24)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	aM = 16
	aN = i + aM
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	S = B + aM
	if f != 0 {
		goto Q
	}
R:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(f+S))) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aO < aP {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto b
Q:
	base.MemoryCopy(m, S, aN, f)
	goto R
S:
	ah = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = ah
	v = ah
	C = ah
U:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o+aN))))
	if ai == aR {
		goto V
	}
	aT = o - C
	if aR == 32 {
		goto W
	}
	if aT < aQ {
		D = v
		E = C
		goto e
	}
	if v == C {
		D = v
		E = C
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(v+S))) = uint8(ai)
	D = v
	E = v + 1
e:
	aU = o + 1
	if aU < aP {
		o = aU
		v = D
		C = E
		goto U
	}
	goto T
V:
	aS = o + 1
	D = aS
	E = aS
	goto e
W:
	if aT < aQ {
		D = o
		E = C
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(o+S))) = uint8(ai)
	D = o
	E = o + 1
	goto e
x:
	bO = base.I32_div_u_s(f, ag)
	aj = bO + 1
	J = Fn9504(m, aj, b, f&-8+24)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	aV = b * aj
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aV + f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = aW
	al = J
	aZ = aj
	a0 = aW + aV
	goto y
z:
	r = al
	u = n
	goto k
B:
	ap = 1
	bS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bT = base.I32_div_u_s(am-c+ap, bS)
	N = ao + (bT+ap)*b + ap
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bU&64 != 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if bV != 1 {
		goto n
	}
	F = Fn9507(m, j, 1, N, 24)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = N
	bX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bX & -513
	a5 = F
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b3 = base.I32_div_u_s(a6-c, b2)
	a7 = a6
	p = a5
	t = b3 + 1
	a8 = N
	goto C
n:
	G = Fn9502(m, N&-8+24)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = N
	*(*int64)(unsafe.Add(a, uint32(G))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a3 = bZ + 1
	if a3 != 0 {
		goto Y
	}
Z:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if b0&64 == 0 {
		goto aa
	}
ab:
	a5 = G
	goto X
Y:
	a4 = 16
	base.MemoryCopy(m, G+a4, j+a4, a3)
	goto Z
aa:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b1 - 1
	goto ab
g:
	q = c - d
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if a9 == 32 {
		goto ac
	}
	if s&base.B2i32(aw <= q) == 0 {
		goto o
	}
	if d < w {
		goto o
	}
	bl = p + 16
	if q != 0 {
		goto ad
	}
ae:
	bm = q + g
	if b != 0 {
		goto af
	}
ag:
	x = c
	k = bm + b
	y = t - 1
	l = c
	z = c
	goto d
D:
	bh = 0
	goto H
E:
	bf = e
	bg = 0
	goto G
I:
	base.MemoryCopy(m, p+g+16, d+L, av)
	goto J
ac:
	if q < aw {
		goto ah
	}
	bi = p + 16
	if q != 0 {
		goto ai
	}
aj:
	bj = q + g
	if b != 0 {
		goto ak
	}
al:
	bk = 1
	x = c
	k = bj + b
	y = t - bk
	l = c + bk
	z = c
	goto d
ah:
	x = c
	k = g
	y = t
	l = d
	z = c
	goto d
ai:
	base.MemoryCopy(m, g+bi, d+L, q)
	goto aj
ak:
	base.MemoryCopy(m, bj+bi, e, b)
	goto al
o:
	if q < aw {
		x = c
		k = g
		y = t
		l = d
		z = w
		goto d
	}
	if w <= d {
		x = c
		k = g
		y = t
		l = d
		z = w
		goto d
	}
	bn = p + 16
	ax = w - d
	if ax != 0 {
		goto am
	}
an:
	bo = ax + g
	if b != 0 {
		goto ao
	}
ap:
	bp = 1
	bq = w + bp
	x = c
	k = bo + b
	y = t - bp
	l = bq
	z = bq
	goto d
ad:
	base.MemoryCopy(m, g+bl, d+L, q)
	goto ae
af:
	base.MemoryCopy(m, bm+bl, e, b)
	goto ag
am:
	base.MemoryCopy(m, g+bn, d+L, ax)
	goto an
ao:
	base.MemoryCopy(m, bo+bn, e, b)
	goto ap
K:
	bs = 16
	base.MemoryCopy(m, p+k+bs, l+i+bs, ay)
	goto L
l:
	A = Fn9502(m, u&-8+24)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	bu = u + 1
	if bu != 0 {
		goto aq
	}
ar:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cc&64 != 0 {
		az = A
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cd - 1
	az = A
	goto m
aq:
	base.MemoryCopy(m, A+16, bt, bu)
	goto ar
}
func Fn9316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, bu, e, O, d, ao, P, bv, ap, Q, s, R, x, y, aq, ar int32
	var as, t, z, at, au, av, bw, aw, bx, S, T, ax, by, ay, az, bz int32
	var U, bA, bB, aA, aB, aC, aD, bC, bD, aE, bE, bF, aF, bG, bH, bI int32
	var bJ, aG, bK, bL, bM, A, bN, bO, aH, aI, bP, bQ, bR, bS, bT, bU int32
	var V, bV, aJ, aK, aL, B, f, bW, bX, bY, aM, W, bZ, aN, aO, aP int32
	var C, g, b0, b1, b2, aQ, aR, X, b3, Y, b4, h, Z, b5, D, E int32
	var b6, aS, aT, aU, b7, aa, i, b8, b9, aV, ca, aW, cb, aX, aY, aZ int32
	var a0, a1, cc, a2, ab, u, cd, ac, a3, ce, a4, a5, cf, cg, ch, ad int32
	var a6, ae, ci, af, a7, F, a8, G, a9, H, I, j, ag, J, cj, k int32
	var ba, ck, bb, bc, bd, cl, ah, l, cm, cn, ai, co, be, bf, bg, cp int32
	var bh, v, cq, o, cr, cs, ct, b, bi, cu, cv, aj, cw, cx, ak, al int32
	var bj, K, cy, cz, cA, bk, cB, bl, cC, cD, bm, cE, cF, w, bn, am int32
	var n, bo, cG, cH, bp, cI, cJ, L, cK, cL, cM, cN, c int32
	var bq, cO, cP, cQ, br, an, bs, bt, cR, cS, p, q, r int64
	_, _ = cD, cF
	N = 0
	bu = m.G0
	e = bu - 288
	m.G0 = e
	O = -2
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == N {
		c = O
		goto a
	}
	switch l1 - 1 {
	case 0:
		goto t
	default:
		c = O
	case 3:
		goto u
	case 6:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	}
a:
	m.G0 = e + 288
	return c
i:
	c = 0
	goto a
v:
	bM = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch bM - 2 {
	case 0:
		goto y
	default:
		c = O
		goto a
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	}
w:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	Fn9579(m, l3, 8437919, 9, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	Fn9579(m, l3, 8930665, 7, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	aG = 3
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	Fn9579(m, l3, 8769666, aG, int32(uint32(bK&8)>>(uint(aG)%32)))
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	goto i
u:
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cS
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(aF)
	c = aF
	goto a
t:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = base.B2i32(l2 != 0)
	bE = Fn8979(m, bD, aE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE != 0 {
		c = -1
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aE)
	c = bC
	goto a
x:
	if l2 == -1 {
		goto E
	}
	br = base.I64_extend_i32_s(l2)
F:
	an = br
	bs = 0
G:
	ao = -1
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P == ao {
		c = ao
		goto a
	}
	if l2 == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 12801
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = P
	ap = 0
	Q = e + 32
	s = 1
	if 2147483 <= uint64(an) {
		goto J
	}
	R = base.I32_wrap_i64(an*1000 + bs)
K:
	x = Q
	y = 1
L:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 <= aq {
		goto M
	}
	if uint32(y) < uint32(s) {
		goto j
	}
N:
	bz = Fn12033(m, Q, s, R)
	a = m.M
	U = bz
k:
	if U <= 0 {
		c = ap
		goto a
	}
	bA = int32(*(*int16)(unsafe.Add(a, uint32(e)+38)))
	if bA <= 0 {
		c = ap
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = bB
O:
	aB = Fn12024(m, aA, e+32, 1, 65)
	a = m.M
	if aB == 0 {
		c = -1
		goto a
	}
	aC = 0
	if aC <= aB {
		c = aC
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[43]))
	c = 0 - base.B2i32(aD != 6)&base.B2i32(aD != 35)
	goto a
E:
	bq = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if bq != -1 {
		cP = *(*int64)(unsafe.Add(a, uint32(d)+16))
		cQ = base.I64_div_s(cP, int64(1000))
		an = bq
		bs = cQ
		goto G
	}
	cO = int64(*(*int32)(unsafe.Add(a, _consts[44])))
	br = cO
	goto F
H:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if bv&4 == 0 {
		aA = P
		goto O
	}
	goto I
J:
	R = -1
	goto K
j:
	x = x + 8
	y = y + 1
	goto L
l:
	if ar == as {
		goto N
	}
	t = Fn28044(m, 8)
	a = m.M
	if t != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 48
	U = -1
	goto k
M:
	ar = Fn12040(m, aq)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(s) <= uint32(y) {
		goto l
	}
	if ar != as {
		goto l
	}
	goto j
P:
	z = 0
	at = s
Q:
	au = z + t
	bt = *(*int64)(unsafe.Add(a, uint32(Q+z)))
	*(*int64)(unsafe.Add(a, uint32(au))) = bt
	av = base.I32_wrap_i64(bt)
	if 0 <= av {
		goto R
	}
S:
	aw = at - 1
	if aw != 0 {
		z = z + 8
		at = aw
		goto Q
	}
	bx = Fn12033(m, t, s, R)
	a = m.M
	S = t + 6
	T = e + 38
	ax = 1
T:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(by)
	ay = 8
	az = ax - 1
	if az != 0 {
		S = S + ay
		T = T + ay
		ax = az
		goto T
	}
	Fn28045(m, t)
	a = m.M
	U = bx
	goto k
R:
	bw = Fn12040(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au))) = bw
	goto S
b:
	return 0
D:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cL)>>1)&12)+uint32(_consts[45])))
	cN = Fn12029(m, cK, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = cN
	goto i
B:
	ad = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	af = base.B2i32(ci&3 != ad)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	F = (l3 + 56) & (a7 << 30 >> 31)
	a8 = ad - a7&1
	G = a8 & (l3 + 48)
	a9 = a8 & (l3 + 52)
	H = m.G0
	I = H + -64
	m.G0 = I
	if G|F != 0 {
		goto U
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	cJ = Fn12024(m, cI, a6, ae, af)
	a = m.M
	L = cJ
e:
	m.G0 = I - -64
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = L
	c = ad
	goto a
C:
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	Y = b3 & 1
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if Z != 0 {
		goto V
	}
	cd = Fn12025(m, h, aR, X, Y)
	a = m.M
	ac = cd
W:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = ac
	a3 = 0
	if ac != -1 {
		c = a3
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, _consts[43]))
	a4 = 0
	a5 = Fn8977(m, ce, a4, a4)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a5
	Fn9221(m, l0, 0, 2, 1, 54, 8580673, e+16)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	Fn9443(m, a5)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	c = a3
	goto a
A:
	W = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	aO = W - aN&1
	aP = 48
	C = m.G0
	g = C + -64
	m.G0 = g
	q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	b0 = Fn12021(m, bZ, C+-48, C+-52)
	a = m.M
	if b0 == W {
		goto X
	}
	aQ = -1
Y:
	m.G0 = g - -64
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = aQ
	c = W
	goto a
z:
	V = 0
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	aK = V - aJ&1
	aL = 48
	B = m.G0
	f = B + -64
	m.G0 = f
	p = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aL
	bW = Fn12020(m, bV, B+-48, B+-52)
	a = m.M
	if bW == V {
		goto Z
	}
	aM = -1
aa:
	m.G0 = f - -64
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = aM
	c = V
	goto a
y:
	A = 0
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	aH = Fn12016(m, bN, bO)
	a = m.M
	if aH != 0 {
		goto ab
	}
	aI = A
ac:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = aI
	if aH == 0 {
		c = A
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if bP&4 == 0 {
		c = A
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[43]))
	bR = Fn8977(m, bQ, e+32, 256)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	bT = Fn11854(m, 0, 8580673, e)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = bT
	c = A
	goto a
ab:
	aI = -1
	goto ac
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8975(m, B+-48, bX, (l3+56)&(aJ<<30>>31), aK&(l3+aL), aK&(l3+52))
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	aM = 0
	goto aa
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8975(m, C+-48, b1, (l3+56)&(aN<<30>>31), aO&(l3+aP), aO&(l3+52))
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	aQ = 0
	goto Y
V:
	b5 = m.G0
	D = b5 - 160
	m.G0 = D
	E = -1
	if h < 0 {
		goto ad
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[46]))
	if b6 <= h {
		goto ae
	}
	aS = *(*int32)(unsafe.Add(a, _consts[47]))
	if aS == 0 {
		goto af
	}
	aT = aS + h*20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 0 <= aU {
		aa = aU
		goto m
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+8)))
	if b7 != 1 {
		aa = h
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 8
	aa = -1
m:
	i = aa
f:
	if i < 0 {
		u = E
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[48]))
	if b8 <= i {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[49]))
	aV = b9 + i*12
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if ca != 1 {
		goto n
	}
	if Z == 0 {
		aX = N
		aY = N
		goto o
	}
	aW = Fn12014(m, Z, b4, D)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	if 0 <= aW {
		aX = D
		aY = aW
		goto o
	}
	u = E
c:
	m.G0 = D + 160
	ac = u
	goto W
ad:
	i = h
	goto f
ae:
	i = h
	goto f
af:
	i = h
	goto f
o:
	aZ = 2147483647
	if uint32(aZ) <= uint32(X) {
		goto ag
	}
	a0 = X
ah:
	a1 = Y & 1
	if Y&64 == 0 {
		goto ai
	}
aj:
	a2 = a1 | 2
ak:
	ab = m.Gophper.Sock_send(m, i, aR, a0, a2, aX, aY)
	a = m.M
	if 0 <= ab {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 0 - ab
	u = E
	goto c
n:
	*(*int32)(unsafe.Add(a, _consts[43])) = 57
	u = E
	goto c
ag:
	a0 = aZ
	goto ah
ai:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	if cc != 1 {
		a2 = a1
		goto ak
	}
	goto aj
al:
	u = ab
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 48
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = H + -48
	J = H + -52
	cj = m.G0
	k = cj - 176
	m.G0 = k
	ba = -1
	if j < 0 {
		goto am
	}
	ck = *(*int32)(unsafe.Add(a, _consts[46]))
	if ck <= j {
		goto an
	}
	bb = *(*int32)(unsafe.Add(a, _consts[47]))
	if bb == 0 {
		goto ao
	}
	bc = bb + j*20
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 0 <= bd {
		ah = bd
		goto p
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+8)))
	if cl != 1 {
		ah = j
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 8
	ah = -1
p:
	l = ah
g:
	if l < 0 {
		n = ba
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, _consts[48]))
	if cm <= l {
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, _consts[49]))
	ai = cn + l*12
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if co != 1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	be = 2147483647
	if uint32(be) <= uint32(ae) {
		goto ap
	}
	bf = ae
aq:
	bg = af & 1
	if af&64 == 0 {
		goto ar
	}
as:
	bh = bg | 2
at:
	v = m.Gophper.Sock_recv(m, l, a6, bf, bh, k+16, int32(159), k+12)
	a = m.M
	if J == 0 {
		goto h
	}
	if ag == 0 {
		goto h
	}
	if v < 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = k + 16
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(cq+o))) = uint8(cr)
	cs = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ct = m.G0
	b = ct - 96
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	if cs == 3 {
		goto au
	}
	aj = Fn28028(m, o, 58)
	a = m.M
	if aj == 0 {
		goto av
	}
	cx = Fn27994(m, aj+1)
	a = m.M
	ak = aj - o
	al = cx
aw:
	bj = 47
	if uint32(bj) <= uint32(ak) {
		goto ax
	}
	K = ak
ay:
	if K != 0 {
		goto az
	}
aA:
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(K+b))) = uint8(cy)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cz == 91 {
		goto aB
	}
	bm = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bm)
	cE = Fn1800(m, al&65535)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(cE)
	cF = Fn27834(m, bm, b, b+48|4)
	a = m.M
	w = 16
r:
	if ag == 0 {
		goto s
	}
	if J == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(w) < uint32(bn) {
		goto aC
	}
	am = bn
aD:
	if am != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(J))) = w
s:
	m.G0 = b + 96
	n = v
d:
	m.G0 = k + 176
	bo = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if bo != 0 {
		goto aG
	}
	if F != 0 {
		goto aH
	}
aI:
	if G == 0 {
		L = n
		goto e
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(a9))) = bp
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	L = n
	goto e
am:
	l = j
	goto g
an:
	l = j
	goto g
ao:
	l = j
	goto g
q:
	*(*int32)(unsafe.Add(a, _consts[43])) = 57
	n = ba
	goto d
ap:
	bf = be
	goto aq
ar:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	if cp != 1 {
		bh = bg
		goto at
	}
	goto as
h:
	if 0 <= v {
		n = v
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 0 - v
	n = -1
	goto d
au:
	bi = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bi)
	cu = Fn28026(m, b+48|2, o, 107)
	a = m.M
	cv = Fn28022(m, cu)
	a = m.M
	w = cv + bi
	goto r
av:
	cw = Fn28022(m, o)
	a = m.M
	ak = cw
	al = 0
	goto aw
ax:
	K = bj
	goto ay
az:
	base.MemoryCopy(m, b, o, K)
	goto aA
aB:
	cA = Fn28022(m, b)
	a = m.M
	bk = 1
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(cA+b-bk))) = uint8(cB)
	bl = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bl)
	cC = Fn1800(m, al&65535)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(cC)
	cD = Fn27834(m, bl, b|bk, b+48|8)
	a = m.M
	w = 32
	goto r
aC:
	am = w
	goto aD
aE:
	base.MemoryCopy(m, ag, b+48, am)
	goto aF
aG:
	Fn8975(m, H+-48, bo, F, G, a9)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	L = n
	goto e
aH:
	cH = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(F))) = cH
	goto aI
}
func Fn9635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aO, d, aP, I, J, aQ, aR, aS, k, K, t, L, N, u, e, aT int32
	var p, aU, aV, v, b, aW, aX, aY, aZ, f, O, a0, w, P, Q, R int32
	var S, T, x, g, a1, q, U, a2, a3, y, z, a4, V, A, W, r int32
	var s, a5, X, a6, a7, Y, B, Z, C, h, D, aa, a8, a9, i, ba int32
	var ab, bb, ac, bc, bd, be, bf, ad, ae, af, ag, ah, bg, bh, bi, bj int32
	var bk, E, ai, bl, aj, bm, bn, bo, bp, bq, br, bs, F, ak, bt, bu int32
	var l, bv, bw, bx, al, by, bz, bA, bB, am, an, ao, ap, aq, ar, bC int32
	var bD, bE, bF, bG, as, bH, bI, bJ, at, bK, bL, bM, bN, G, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, au, bY, c, bZ, b0, av, aw, b1 int32
	var b2, b3, b4, b5, ax, b6, b7, ay, b8, b9, ca, cb, az, cc, cd, n int32
	var ce, cf, cg, aA, ch, ci, cj, aB, aC, ck, aD, aE, j, aF, cl, cm int32
	var aG, cn, co, aH, aI, cp, o, cq, cr, cs, aJ, ct, cu, aK, aL, cv int32
	var cw, cx, cy, aM, cz, cA, cB, aN, cC, cD int32
	var cE, cF, H int64
	_, _, _, _ = a2, bd, by, cv
	aO = m.G0
	d = aO - 48
	m.G0 = d
	aP = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	I = aP & 33554431
	if I == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J | 256
	if l3&128 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J | 2097408
h:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aQ == 1 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, _consts[50]))
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 40 <= uint32(K-t) {
		goto s
	}
	L = 56
	N = K - k
	if uint32(N) <= uint32(L) {
		goto t
	}
	u = N
u:
	e = Fn9490(m, u)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[50])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + u
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 56
	p = e + 16
v:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aU != 11 {
		b = p
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = aV & -4097
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	if l3&16 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v | 33554432
	b = p
e:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aW != 6 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	if aY&64 != 0 {
		goto i
	}
	Fn9844(m, l2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
i:
	f = l3 | base.B2i32(l3&7 == 0)
	if f&7297 == 129 {
		goto x
	}
	O = l3 & 7168
	if O == 0 {
		g = f
		goto j
	}
	if I == 0 {
		goto y
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(f&7<<1)+uint32(_consts[51]))))
	if uint32(O) < uint32(a0) {
		goto z
	}
	w = f & -7169
	P = 1025
	if f&P == P {
		goto A
	}
	Q = f
B:
	R = 2050
	if l3&R == R {
		goto C
	}
	S = Q
D:
	T = 4100
	if l3&T == T {
		goto E
	}
	x = S
F:
	g = int32(uint32(x)>>7)&32 | x
j:
	if g&512 == 0 {
		goto k
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if a1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
c:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bQ != 1 {
		c = l1
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+76)))
	if bS == 1 {
		goto G
	}
	au = l1
H:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if bY != 0 {
		goto I
	}
	c = au
l:
	if g&1 != 0 {
		goto J
	}
	if g&4 != 0 {
		goto K
	}
	ay = 1
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b9 == ay {
		goto L
	}
	az = 0
M:
	cc = Fn9857(m, 9227881, ay, c+16, b8, az)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	n = cc
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	ce = *(*int32)(unsafe.Add(a, _consts[52]))
	cf = m.T0[ce].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ch != 1 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+76)))
	if cj != 1 {
		goto m
	}
	if base.I32_wrap_i64(int64(uint64(H)>>32))&4194304 == 0 {
		goto N
	}
	aB = base.I32_wrap_i64(H)
	aC = aB + 4
	ck = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = aC
	aE = aC + ck<<3
O:
	j = aD
P:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aF&16777216 != 0 {
		goto Q
	}
	if aF&4194304 == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = aH + 4
	cp = *(*int32)(unsafe.Add(a, uint32(aH)))
	o = aI
R:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	if cq&1 != 0 {
		goto S
	}
T:
	aK = o + 8
	if uint32(aK) < uint32(aI+cp<<3) {
		o = aK
		goto R
	}
n:
	aL = j + 8
	if uint32(aL) < uint32(aE) {
		j = aL
		goto P
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b
	cv = Fn11293(m, l0+88, c, d+32)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.G0 = d + 48
	return b
r:
	aR = Fn9441(m, 40)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		b = aR
		goto e
	}
a:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 40
	p = t
	goto v
t:
	u = L
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v | 67108864
	b = p
	goto e
I:
	Fn11874(m, 16, 8904871, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cB
	if cA == 1 {
		goto U
	}
	aN = 64
V:
	Fn11874(m, aN, 8394078, d+16)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cx == 1 {
		goto W
	}
	aM = 64
X:
	Fn11874(m, aM, 8812876, d)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	g = f | 2048
	goto j
A:
	Q = w
	goto B
C:
	S = w
	goto D
E:
	x = w
	goto F
k:
	q = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U == 0 {
		goto Y
	}
	y = U
Z:
	z = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	V = *(*int32)(unsafe.Add(a, uint32(z+(a4|y)<<2)))
	if V == -1 {
		goto aa
	}
	A = V + z
	W = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if W == l1 {
		C = A
		goto o
	}
	r = A
	s = W
ab:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a5 != y {
		goto g
	}
	if s == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if X != a6 {
		goto g
	}
	a7 = Fn28009(m, s+16, l1+16, X)
	a = m.M
	if a7 == 0 {
		C = r
		goto o
	}
g:
	Y = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if Y == -1 {
		goto ac
	}
	B = Y + z
	Z = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Z != l1 {
		r = B
		s = Z
		goto ab
	}
	C = B
o:
	h = C
p:
	if g&16 != 0 {
		goto ad
	}
	if h != 0 {
		goto ae
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	an = 1
	ao = am + an
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = am<<(uint(ap)%32) + 32
	aq = ao << (uint(ap) % 32)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bC == an {
		goto af
	}
	bF = Fn9491(m, ar, aq)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	as = bF
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = as
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bH != 1 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	at = Fn9497(m, bI, bJ<<2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = at
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(at+bL<<2-4))) = b
q:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	G = bM + (bN-32)&-16
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(G))) = cF
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = base.B2i32(bP == 0)
	goto c
Y:
	a2 = Fn11774(m, l1)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = a3
	goto Z
aa:
	h = 0
	goto p
ac:
	h = 0
	goto p
ad:
	if h != 0 {
		goto ah
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = 1
	af = ad + ae
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = af
	ag = af << 4
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bg == ae {
		goto ai
	}
	bj = Fn9491(m, ah, ag)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	E = bj
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = E
	ai = E
ak:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = ai + bl<<4
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(aj))) = cE
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bn != 0 {
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bo != 1 {
		c = l1
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+76)))
	if bq != 1 {
		goto c
	}
	br = Fn11886(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = br
	goto c
ah:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn11805(m, a8+aa<<4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if i == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ba != l0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ab&64 != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = bb - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto b
	}
	if ab&128 != 0 {
		goto al
	}
	Fn9443(m, i)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
b:
	bd = Fn11316(m, q, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ai = bf
	goto ak
al:
	Fn28045(m, i)
	a = m.M
	goto b
ai:
	bh = Fn9497(m, ah, ag)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	E = bh
	goto aj
ae:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn11805(m, bt+(ak-32)&-16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if l == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if bv != l0 {
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bw&64 != 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	al = bx - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto d
	}
	Fn28045(m, l)
	a = m.M
d:
	by = Fn11316(m, q, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(bA+int32(uint32(bB-32)>>2)&1073741820))) = b
	goto q
af:
	bD = Fn9497(m, ar, aq)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	as = bD
	goto ag
G:
	bT = *(*int32)(unsafe.Add(a, _consts[52]))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bU&64 == 0 {
		goto am
	}
an:
	bW = m.T0[bT].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	au = bW
	goto H
am:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bV + 1
	goto an
J:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bZ&64 != 0 {
		n = c
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
	n = c
	goto f
K:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = 16
	b1 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b3 == 1 {
		goto ao
	}
	ax = 0
ap:
	b6 = Fn9857(m, av+aw, b1, c+aw, b2, ax)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	n = b6
	goto f
ao:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+76)))
	ax = base.B2i32(b5 == 1)
	goto ap
L:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+76)))
	az = base.B2i32(cb == 1)
	goto M
N:
	aD = b + 24
	aE = b + 32
	goto O
Q:
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	cm = *(*int32)(unsafe.Add(a, _consts[52]))
	aG = m.T0[cm].(func(*base.Module, int32) int32)(m, cl)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn11888(m, aG)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	goto n
S:
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	cs = *(*int32)(unsafe.Add(a, _consts[52]))
	aJ = m.T0[cs].(func(*base.Module, int32) int32)(m, cr)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn11888(m, aJ)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	goto T
W:
	aM = 16
	goto X
U:
	aN = 16
	goto V
}
func Fn10005(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cj, b, ck, cl, aH, A, cm, B, j, cn, aI, co, ae, af, aJ, aK int32
	var aL, C, aM, D, aN, aO, cp, E, aP, cq, aQ, F, cr, c, f, aR int32
	var v, r, cs, aS, ct, ag, ah, aT, aU, aV, G, aW, H, aX, aY, cu int32
	var w, aZ, k, cv, a0, cw, ai, aj, a1, a2, a3, I, a4, J, a5, a6 int32
	var cx, cy, a7, a8, cz, cA, ak, cB, cC, x, cD, cE, cF, cG, d, a9 int32
	var K, l, cH, ba, cI, al, am, bb, bc, bd, L, be, N, bf, bg, cJ int32
	var cK, bh, bi, cL, cM, an, cN, cO, y, cP, cQ, cR, cS, g, bj, O int32
	var n, cT, bk, cU, ao, ap, bl, bm, bn, P, bo, Q, bp, bq, cV, cW int32
	var br, bs, cX, cY, aq, cZ, c0, c1, c2, c3, ar, c4, c5, c6, c7, c8 int32
	var c9, bt, da, db, dc, as, dd, de, df, bu, dg, e, dh, s, di, dj int32
	var dk, t, dl, dm, dn, h, do, at, dp, dq, bv, dr, ds, dt, du, dv int32
	var R, dw, dx, bw, dy, dz, dA, bx, dB, dC, dD, by, dE, dF, dG, bz int32
	var dH, dI, bA, dJ, bB, S, o, dK, bC, dL, au, av, bD, bE, bF, T int32
	var bG, U, bH, bI, dM, dN, bJ, bK, dO, dP, aw, dQ, bL, bM, dR, ax int32
	var bN, dS, dT, ay, dU, u, dV, V, p, dW, bO, dX, az, aA, bP, bQ int32
	var bR, W, bS, X, bT, bU, dY, i, bV, Y, dZ, bW, d0, aB, aC, bX int32
	var bY, bZ, Z, b0, aa, b1, d1, aD, b2, b3, ab, q, d2, b4, d3, aE int32
	var aF, b5, b6, b7, ac, b8, ad, b9, ca, d4, d5, cb, cc, d6, d7, aG int32
	var d8, cd, ce, d9, cf, cg, z, ea, ch, eb, ec, ed, ee, ef, ci int32
	var eg int64
	_ = c5
	cj = m.G0
	b = cj - 192
	m.G0 = b
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ck != 0 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, _consts[42]))
	A = l0 + 16
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	j = *(*int32)(unsafe.Add(a, _consts[53]))
	if B != j {
		goto x
	}
	E = j
y:
	aP = Fn11258(m, E+44, 8754906, 16)
	a = m.M
	if aP != 0 {
		goto z
	}
	aQ = 0
A:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 48
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if cr == 8 {
		goto B
	}
	z = aH
C:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = z
	ea = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ea&64 != 0 {
		goto D
	}
	ch = 262
E:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ch
	eb = *(*int32)(unsafe.Add(a, uint32(A)))
	ec = *(*int32)(unsafe.Add(a, _consts[41]))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+120))
	Fn9650(m, E, eb, ed, b+144)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	ef = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ef&64 != 0 {
		goto F
	}
	ci = 262
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ci
H:
	m.G0 = b + 192
	return
w:
	Fn9528(m)
	a = m.M
	cl = m.ExcPending
	if cl == 0 {
		goto H
	}
a:
	return
x:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if cn&1 != 0 {
		goto I
	}
	aL = B
J:
	C = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aM = base.B2i32(C == j)
	if C == j {
		D = aM
		goto d
	}
	if C != 0 {
		aL = C
		goto J
	}
	D = aM
d:
	aN = D
K:
	if aN&1 != 0 {
		goto L
	}
	aO = 25640016
M:
	cp = *(*int32)(unsafe.Add(a, uint32(aO)))
	E = cp
	goto y
I:
	aI = *(*int32)(unsafe.Add(a, uint32(B)+272))
	if aI == 0 {
		goto N
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)+288))
	ae = co
	af = aI - 1
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	aK = base.B2i32(aJ == j)
	if aJ == j {
		D = aK
		goto d
	}
	if af != 0 {
		ae = ae + 4
		af = af - 1
		goto O
	}
	D = aK
	goto d
N:
	aN = 0
	goto K
L:
	aO = 25639892
	goto M
z:
	cq = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cq
	goto A
B:
	c = A
	f = aH
P:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	r = *(*int32)(unsafe.Add(a, _consts[54]))
	if v != r {
		goto Q
	}
	w = v
	aZ = aR
R:
	k = *(*int32)(unsafe.Add(a, _consts[53]))
	if k != w {
		goto S
	}
	a7 = aZ
	a8 = k
T:
	cz = *(*int32)(unsafe.Add(a, _consts[41]))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+112))
	ak = Fn9659(m, a8, a7, cA, 0, b+160)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if cC == 6 {
		goto U
	}
	cF = Fn11655(m, ak)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	d = cF
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	l = *(*int32)(unsafe.Add(a, _consts[53]))
	if K != l {
		goto V
	}
	bh = l
	bi = a9
W:
	cL = *(*int32)(unsafe.Add(a, _consts[41]))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	an = Fn9659(m, bh, bi, cM, 0, b+160)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if cO == 6 {
		goto X
	}
	cR = Fn11655(m, an)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	g = cR
n:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	if O != n {
		goto Y
	}
	br = n
	bs = bj
Z:
	cX = *(*int32)(unsafe.Add(a, _consts[41]))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	aq = Fn9659(m, br, bs, cY, 0, b+160)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if c0 == 4 {
		goto aa
	}
	c2 = Fn11642(m, aq, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ar = c2
ab:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c4
	c5 = Fn10037(m, b+96, b+76)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if c7 != 6 {
		goto ac
	}
ad:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	da = *(*int32)(unsafe.Add(a, _consts[55]))
	if bt == da {
		goto o
	}
	db = *(*int32)(unsafe.Add(a, _consts[56]))
	if bt == db {
		goto o
	}
	e = d
b:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if dh != 6 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+176))
	di = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if di == 0 {
		goto p
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if dj&64 != 0 {
		h = s
		goto q
	}
	dk = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = dk + 1
	h = s
q:
	do = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if do != 0 {
		goto ae
	}
	at = 9357320
af:
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dr != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = f
	*(*int32)(unsafe.Add(a, uint32(b+16))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	du = Fn11854(m, 0, 9031714, b)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	R = du
ah:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if dw&64 != 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = dx - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto r
	}
	Fn9443(m, h)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
r:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dz&64 != 0 {
		goto s
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = dA - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto s
	}
	Fn9443(m, f)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
s:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dC&64 != 0 {
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	by = dD - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	if by != 0 {
		goto t
	}
	Fn9443(m, e)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
t:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dF&64 != 0 {
		goto u
	}
	dG = *(*int32)(unsafe.Add(a, uint32(g)))
	bz = dG - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto u
	}
	Fn9443(m, g)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
u:
	Fn11805(m, b+176)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = dJ | 32
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	o = *(*int32)(unsafe.Add(a, _consts[53]))
	if S != o {
		goto ai
	}
	bJ = o
	bK = bB
aj:
	dO = *(*int32)(unsafe.Add(a, _consts[41]))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+104))
	aw = Fn9659(m, bJ, bK, dP, 0, b+160)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if bL == 10 {
		goto ak
	}
	ax = aw
	bN = bL
al:
	if bN&255 != 8 {
		ay = R
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ax)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+4)))
	if dT&32 == 0 {
		c = ax
		f = R
		goto P
	}
	ay = R
v:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if dU != 8 {
		goto c
	}
	u = A
am:
	dV = *(*int32)(unsafe.Add(a, uint32(u)))
	V = *(*int32)(unsafe.Add(a, uint32(dV)+16))
	p = *(*int32)(unsafe.Add(a, _consts[53]))
	if V != p {
		goto an
	}
	i = p
ao:
	if i == 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if i != Y {
		goto ap
	}
	aD = bV
aq:
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if b2&32 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = b2 & -33
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	q = *(*int32)(unsafe.Add(a, _consts[53]))
	if ab != q {
		goto ar
	}
	cb = q
	cc = b3
as:
	d6 = *(*int32)(unsafe.Add(a, _consts[41]))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+104))
	aG = Fn9659(m, cb, cc, d7, 0, b+160)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if cd == 10 {
		goto at
	}
	cf = aG
	cg = cd
au:
	if cg&255 == 8 {
		u = cf
		goto am
	}
c:
	z = ay
	goto C
Q:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if cs&1 != 0 {
		goto av
	}
	aV = v
aw:
	G = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aW = base.B2i32(G == r)
	if G == r {
		H = aW
		goto e
	}
	if G != 0 {
		aV = G
		goto aw
	}
	H = aW
e:
	aX = H
ax:
	if aX == 0 {
		goto ay
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	w = cu
	aZ = aY
	goto R
av:
	aS = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if aS == 0 {
		goto az
	}
	ct = *(*int32)(unsafe.Add(a, uint32(v)+288))
	ag = ct
	ah = aS - 1
aA:
	aT = *(*int32)(unsafe.Add(a, uint32(ag)))
	aU = base.B2i32(aT == r)
	if aT == r {
		H = aU
		goto e
	}
	if ah != 0 {
		ag = ag + 4
		ah = ah - 1
		goto aA
	}
	H = aU
	goto e
az:
	aX = 0
	goto ax
ay:
	ay = f
	goto v
S:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if cv&1 != 0 {
		goto aB
	}
	a3 = w
aC:
	I = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	a4 = base.B2i32(I == k)
	if I == k {
		J = a4
		goto f
	}
	if I != 0 {
		a3 = I
		goto aC
	}
	J = a4
f:
	a5 = J
aD:
	if a5&1 != 0 {
		goto aE
	}
	a6 = 25640016
aF:
	cx = *(*int32)(unsafe.Add(a, uint32(a6)))
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = cy
	a8 = cx
	goto T
aB:
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+272))
	if a0 == 0 {
		goto aG
	}
	cw = *(*int32)(unsafe.Add(a, uint32(w)+288))
	ai = cw
	aj = a0 - 1
aH:
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a2 = base.B2i32(a1 == k)
	if a1 == k {
		J = a2
		goto f
	}
	if aj != 0 {
		ai = ai + 4
		aj = aj - 1
		goto aH
	}
	J = a2
	goto f
aG:
	a5 = 0
	goto aD
aE:
	a6 = 25639892
	goto aF
U:
	x = *(*int32)(unsafe.Add(a, uint32(ak)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if cD&64 != 0 {
		d = x
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cE + 1
	d = x
	goto m
V:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if cH&1 != 0 {
		goto aI
	}
	bd = K
aJ:
	L = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	be = base.B2i32(L == l)
	if L == l {
		N = be
		goto g
	}
	if L != 0 {
		bd = L
		goto aJ
	}
	N = be
g:
	bf = N
aK:
	if bf&1 != 0 {
		goto aL
	}
	bg = 25640016
aM:
	cJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = cJ
	bi = cK
	goto W
aI:
	ba = *(*int32)(unsafe.Add(a, uint32(K)+272))
	if ba == 0 {
		goto aN
	}
	cI = *(*int32)(unsafe.Add(a, uint32(K)+288))
	al = cI
	am = ba - 1
aO:
	bb = *(*int32)(unsafe.Add(a, uint32(al)))
	bc = base.B2i32(bb == l)
	if bb == l {
		N = bc
		goto g
	}
	if am != 0 {
		al = al + 4
		am = am - 1
		goto aO
	}
	N = bc
	goto g
aN:
	bf = 0
	goto aK
aL:
	bg = 25639892
	goto aM
X:
	y = *(*int32)(unsafe.Add(a, uint32(an)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if cP&64 != 0 {
		g = y
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = cQ + 1
	g = y
	goto n
Y:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if cT&1 != 0 {
		goto aP
	}
	bn = O
aQ:
	P = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bo = base.B2i32(P == n)
	if P == n {
		Q = bo
		goto h
	}
	if P != 0 {
		bn = P
		goto aQ
	}
	Q = bo
h:
	bp = Q
aR:
	if bp&1 != 0 {
		goto aS
	}
	bq = 25640016
aT:
	cV = *(*int32)(unsafe.Add(a, uint32(bq)))
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	br = cV
	bs = cW
	goto Z
aP:
	bk = *(*int32)(unsafe.Add(a, uint32(O)+272))
	if bk == 0 {
		goto aU
	}
	cU = *(*int32)(unsafe.Add(a, uint32(O)+288))
	ao = cU
	ap = bk - 1
aV:
	bl = *(*int32)(unsafe.Add(a, uint32(ao)))
	bm = base.B2i32(bl == n)
	if bl == n {
		Q = bm
		goto h
	}
	if ap != 0 {
		ao = ao + 4
		ap = ap - 1
		goto aV
	}
	Q = bm
	goto h
aU:
	bp = 0
	goto aR
aS:
	bq = 25639892
	goto aT
aa:
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = c1
	goto ab
ac:
	Fn11805(m, b+176)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	goto ad
o:
	dc = Fn28030(m, d+16, 9293501)
	a = m.M
	if dc == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	as = Fn11854(m, 0, 8922407, b - -64)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if de&64 != 0 {
		e = as
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = df - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		e = as
		goto b
	}
	Fn9443(m, d)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	e = as
	goto b
aW:
	e = d
	goto b
p:
	t = Fn9465(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+26)) = uint8(dm)
	eg = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = eg
	dn = int32(*(*uint16)(unsafe.Add(a, _consts[58])))
	*(*uint16)(unsafe.Add(a, uint32(t)+24)) = uint16(dn)
	h = t
	goto q
ae:
	at = 9292248
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = f
	*(*int32)(unsafe.Add(a, uint32(b+52))) = at
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	ds = Fn11854(m, 0, 9031709, b+32)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	R = ds
	goto ah
ai:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if dK&1 != 0 {
		goto aX
	}
	bF = S
aY:
	T = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	bG = base.B2i32(T == o)
	if T == o {
		U = bG
		goto i
	}
	if T != 0 {
		bF = T
		goto aY
	}
	U = bG
i:
	bH = U
aZ:
	if bH&1 != 0 {
		goto a0
	}
	bI = 25640016
a1:
	dM = *(*int32)(unsafe.Add(a, uint32(bI)))
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = dM
	bK = dN
	goto aj
aX:
	bC = *(*int32)(unsafe.Add(a, uint32(S)+272))
	if bC == 0 {
		goto a2
	}
	dL = *(*int32)(unsafe.Add(a, uint32(S)+288))
	au = dL
	av = bC - 1
a3:
	bD = *(*int32)(unsafe.Add(a, uint32(au)))
	bE = base.B2i32(bD == o)
	if bD == o {
		U = bE
		goto i
	}
	if av != 0 {
		au = au + 4
		av = av - 1
		goto a3
	}
	U = bE
	goto i
a2:
	bH = 0
	goto aZ
a0:
	bI = 25639892
	goto a1
ak:
	bM = *(*int32)(unsafe.Add(a, uint32(aw)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+16)))
	ax = bM + 8
	bN = dR
	goto al
an:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if dW&1 != 0 {
		goto a4
	}
	bR = V
a5:
	W = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	bS = base.B2i32(W == p)
	if W == p {
		X = bS
		goto j
	}
	if W != 0 {
		bR = W
		goto a5
	}
	X = bS
j:
	bT = X
a6:
	if bT&1 != 0 {
		goto a7
	}
	bU = 25640016
a8:
	dY = *(*int32)(unsafe.Add(a, uint32(bU)))
	i = dY
	goto ao
a4:
	bO = *(*int32)(unsafe.Add(a, uint32(V)+272))
	if bO == 0 {
		goto a9
	}
	dX = *(*int32)(unsafe.Add(a, uint32(V)+288))
	az = dX
	aA = bO - 1
ba:
	bP = *(*int32)(unsafe.Add(a, uint32(az)))
	bQ = base.B2i32(bP == p)
	if bP == p {
		X = bQ
		goto j
	}
	if aA != 0 {
		az = az + 4
		aA = aA - 1
		goto ba
	}
	X = bQ
	goto j
a9:
	bT = 0
	goto a6
a7:
	bU = 25639892
	goto a8
ap:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if dZ&1 != 0 {
		goto bb
	}
	bZ = Y
bc:
	Z = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	b0 = base.B2i32(Z == i)
	if Z == i {
		aa = b0
		goto k
	}
	if Z != 0 {
		bZ = Z
		goto bc
	}
	aa = b0
k:
	b1 = aa
bd:
	if b1 == 0 {
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = d1
	goto aq
bb:
	bW = *(*int32)(unsafe.Add(a, uint32(Y)+272))
	if bW == 0 {
		goto be
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(Y)+288))
	aB = d0
	aC = bW - 1
bf:
	bX = *(*int32)(unsafe.Add(a, uint32(aB)))
	bY = base.B2i32(bX == i)
	if bX == i {
		aa = bY
		goto k
	}
	if aC != 0 {
		aB = aB + 4
		aC = aC - 1
		goto bf
	}
	aa = bY
	goto k
be:
	b1 = 0
	goto bd
ar:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if d2&1 != 0 {
		goto bg
	}
	b7 = ab
bh:
	ac = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	b8 = base.B2i32(ac == q)
	if ac == q {
		ad = b8
		goto l
	}
	if ac != 0 {
		b7 = ac
		goto bh
	}
	ad = b8
l:
	b9 = ad
bi:
	if b9&1 != 0 {
		goto bj
	}
	ca = 25640016
bk:
	d4 = *(*int32)(unsafe.Add(a, uint32(ca)))
	d5 = *(*int32)(unsafe.Add(a, uint32(u)))
	cb = d4
	cc = d5
	goto as
bg:
	b4 = *(*int32)(unsafe.Add(a, uint32(ab)+272))
	if b4 == 0 {
		goto bl
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ab)+288))
	aE = d3
	aF = b4 - 1
bm:
	b5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	b6 = base.B2i32(b5 == q)
	if b5 == q {
		ad = b6
		goto l
	}
	if aF != 0 {
		aE = aE + 4
		aF = aF - 1
		goto bm
	}
	ad = b6
	goto l
bl:
	b9 = 0
	goto bi
bj:
	ca = 25639892
	goto bk
at:
	ce = *(*int32)(unsafe.Add(a, uint32(aG)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+16)))
	cf = ce + 8
	cg = d9
	goto au
D:
	ch = 6
	goto E
F:
	ci = 6
	goto G
}
func Fn12637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, dm, b, dn, do, bI, dp, f, dq, dr, ds, dt, bJ, du, dv, dw int32
	var Z, dx, aa, ab, B, bK, C, dy, ac, dz, dA, bL, dB, dC, dD, dE int32
	var p, aO, bM, D, aP, bN, E, dF, ad, dG, dH, bO, dI, dJ, dK, dL int32
	var F, G, bP, q, dM, ae, dN, dO, bQ, dP, dQ, dR, dS, H, aQ, bR int32
	var I, bS, r, dT, af, dU, dV, bT, dW, dX, dY, dZ, ag, h, d0, d1 int32
	var d2, ah, ai, aj, J, bU, K, d3, ak, d4, d5, bV, d6, d7, d8, d9 int32
	var s, bW, L, aR, bX, bY, N, ea, al, eb, ec, bZ, ed, ee, ef, eg int32
	var O, P, b0, t, eh, am, ei, ej, b1, ek, el, em, en, Q, b2, R int32
	var b3, u, b4, eo, an, ep, eq, b5, er, es, et, eu, ao, aS, ap, aT int32
	var aq, ev, ew, ar, ex, ey, d, ez, eA, v, w, aU, aV, b6, b7, as int32
	var eB, aW, at, eC, b8, eD, x, S, eE, b9, ca, aX, aY, cb, au, cc int32
	var cd, aZ, ce, eF, av, eG, cf, eH, c, T, aw, a0, ax, eI, eJ, ay int32
	var eK, eL, az, eM, a1, a2, a3, cg, eN, ch, U, aA, aB, a4, ci, eO int32
	var eP, aC, eQ, eR, y, cj, ck, cl, z, k, cm, cn, co, cp, cq, cr int32
	var a5, cs, ct, a6, cu, cv, a7, cw, cx, cy, cz, a8, a9, ba, bb, cA int32
	var cB, bc, cC, cD, cE, i, cF, bd, cG, eS, eT, eU, eV, eW, eX, cH int32
	var be, bf, cI, eY, l, cJ, A, n, cK, cL, cM, cN, cO, cP, bg, cQ int32
	var cR, bh, cS, cT, bi, cU, cV, cW, cX, bj, bk, bl, bm, cY, cZ, bn int32
	var c0, c1, c2, j, c3, bo, c4, eZ, e0, e1, e2, e3, e4, c5, bp, bq int32
	var c6, e5, o, aD, br, c7, e6, e7, aE, e8, e9, aF, bs, bt, bu, bv int32
	var c8, fa, c9, V, da, aG, bw, db, fb, fc, aH, fd, fe, bx, ff, by int32
	var dc, dd, bz, bA, bB, bC, de, fg, df, W, aI, bD, dg, fh, fi, aJ int32
	var fj, fk, X, fl, bE, bF, bG, dh, fm, di, Y, aK, aL, bH, dj, fn int32
	var fo, aM, fp, fq, aN, dk, dl, fr, fs, ft, e int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ev, ex, eI, eK, eO, eQ, e6, e8, fb, fd, fh, fj, fn, fp
	g = 0
	dm = m.G0
	b = dm - 288
	m.G0 = b
	if l1 == g {
		e = g
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dn == 0 {
		goto P
	}
	if l2 == 0 {
		e = g
		goto c
	}
Q:
	if l4 == 0 {
		e = g
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bI == 0 {
		e = g
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if dp == 0 {
		e = g
		goto c
	}
	if l3 != 0 {
		goto R
	}
S:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aj = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if aj != 0 {
		goto T
	}
	if ai == 0 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	if P == 0 {
		goto D
	}
	b0 = 8527647
	t = 0
	eh = m.G0
	am = eh - 16
	m.G0 = am
	if P == t {
		Q = t
		goto r
	}
	ei = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ei == 0 {
		Q = t
		goto r
	}
	ej = *(*int32)(unsafe.Add(a, uint32(P)+16))
	b1 = 0
	ek = Fn12291(m, ej, b0, t, ah, b1)
	a = m.M
	el = Fn12292(m, P, b0, t, ah, ek, am+12)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if em == b1 {
		Q = t
		goto r
	}
	en = *(*int32)(unsafe.Add(a, uint32(el)+16))
	Q = en
r:
	m.G0 = am + 16
	if Q != 0 {
		d = Q
		goto g
	}
D:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if b2 == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(b2)+44))
	if R == 0 {
		goto h
	}
	b3 = 8527647
	u = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eo = m.G0
	an = eo - 16
	m.G0 = an
	if R == u {
		ao = u
		goto s
	}
	ep = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ep == 0 {
		ao = u
		goto s
	}
	eq = *(*int32)(unsafe.Add(a, uint32(R)+16))
	b5 = 0
	er = Fn12291(m, eq, b3, u, b4, b5)
	a = m.M
	es = Fn12292(m, R, b3, u, b4, er, an+12)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if et == b5 {
		ao = u
		goto s
	}
	eu = *(*int32)(unsafe.Add(a, uint32(es)+16))
	ao = eu
s:
	m.G0 = an + 16
	aS = ao
U:
	if aS != 0 {
		d = aS
		goto g
	}
h:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if aT != 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	ar = 0
	ex = Fn12600(m, l0, l2, 533, 2, ap, ar, ar, ar, 9311196, b)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	e = ar
c:
	m.G0 = b + 288
	return e
P:
	if l2 == 0 {
		e = g
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if do != 0 {
		goto Q
	}
	e = g
	goto c
g:
	ez = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if l1 != 0 {
		goto W
	}
	v = 0
X:
	switch ez - 2 {
	case 0, 1, 3, 8:
		goto Y
	case 2, 4:
		goto Z
	case 5:
		goto aa
	case 6, 7:
		goto ab
	default:
		c = 1
	}
b:
	T = c
i:
	if T != 0 {
		az = 1
		goto E
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if a0 != 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aw
	ay = 0
	eK = Fn12600(m, l0, l2, 516, 2, aw, ay, ay, ay, 9323989, b+192)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	az = ay
E:
	eM = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if eM != 4 {
		y = az
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l5 == a1 {
		goto ad
	}
	if l5 == 0 {
		goto ae
	}
	if a1 == 0 {
		goto af
	}
	a2 = l5
	a3 = a1
ag:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if cg != eN {
		goto ah
	}
	ch = 1
	if cg != 0 {
		a2 = a2 + ch
		a3 = a3 + ch
		goto ag
	}
	U = 1
j:
	if U != 0 {
		y = az
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if a4 != 0 {
		goto ai
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aB
	eQ = Fn12600(m, l0, l2, 500, 2, aB, aA, aC, aC, 9348526, b+160)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	y = aC
t:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if cj == 10 {
		goto aj
	}
	by = y
	dc = cj
ak:
	if dc != 9 {
		X = by
		goto u
	}
	dd = d + 52
al:
	bz = *(*int32)(unsafe.Add(a, uint32(dd)))
	if bz != 0 {
		goto am
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bD != 0 {
		goto an
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	fj = Fn12600(m, l0, l2, 502, 2, l5, aI, aJ, aJ, 9306609, b - -64)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	X = aJ
u:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if fl != 4 {
		aN = X
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if bE == l5 {
		goto ao
	}
	if bE == 0 {
		goto ap
	}
	if l5 == 0 {
		goto aq
	}
	bF = bE
	bG = l5
ar:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if dh != fm {
		goto as
	}
	di = 1
	if dh != 0 {
		bF = bF + di
		bG = bG + di
		goto ar
	}
	Y = 1
k:
	if Y != 0 {
		aN = X
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bH != 0 {
		goto at
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
	fp = Fn12600(m, l0, l2, 508, 2, aL, aK, aM, aM, 9348915, b+32)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	aN = aM
v:
	dk = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if dk != 0 {
		goto au
	}
	dl = 8527647
av:
	fr = *(*int32)(unsafe.Add(a, uint32(d)+40))
	fs = Fn12636(m, l0, l1, dl, fr, l5)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	e = fs & aN
	goto c
R:
	f = Fn12464(m, bI, l3, b+224, 50)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if f == 0 {
		goto aw
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ab = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if ab != 0 {
		goto ax
	}
	if aa == 0 {
		goto F
	}
	G = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	if G == 0 {
		goto F
	}
	bP = 8527647
	q = 0
	dM = m.G0
	ae = dM - 16
	m.G0 = ae
	if G == q {
		H = q
		goto w
	}
	dN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if dN == 0 {
		H = q
		goto w
	}
	dO = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bQ = 0
	dP = Fn12291(m, dO, bP, q, f, bQ)
	a = m.M
	dQ = Fn12292(m, G, bP, q, f, dP, ae+12)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if dR == bQ {
		H = q
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dQ)+16))
	H = dS
w:
	m.G0 = ae + 16
	if H != 0 {
		h = H
		goto d
	}
F:
	aQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bR == aQ {
		h = aQ
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(bR)+44))
	if I == 0 {
		h = aQ
		goto d
	}
	bS = 8527647
	r = 0
	dT = m.G0
	af = dT - 16
	m.G0 = af
	if I == r {
		ag = r
		goto x
	}
	dU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if dU == 0 {
		ag = r
		goto x
	}
	dV = *(*int32)(unsafe.Add(a, uint32(I)+16))
	bT = 0
	dW = Fn12291(m, dV, bS, r, f, bT)
	a = m.M
	dX = Fn12292(m, I, bS, r, f, dW, af+12)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if dY == bT {
		ag = r
		goto x
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dX)+16))
	ag = dZ
x:
	m.G0 = af + 16
	h = ag
d:
	if f == b+224 {
		goto G
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f == d0 {
		goto G
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[d1].(func(*base.Module, int32))(m, f)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
G:
	if h != 0 {
		d = h
		goto g
	}
	goto S
a:
	return 0
aw:
	if l0 != 0 {
		goto ay
	}
	Z = 0
	Fn12269(m, Z, Z, Z, 23, Z)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	e = g
	goto c
ay:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if dr&2 != 0 {
		goto az
	}
	bJ = 0
	du = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, bJ, du, dv, 23, bJ)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	e = g
	goto c
az:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12391(m, ds)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	e = g
	goto c
ax:
	if aa == 0 {
		goto H
	}
	B = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	if B == 0 {
		goto H
	}
	bK = 8527647
	C = 0
	dy = m.G0
	ac = dy - 16
	m.G0 = ac
	if B == C {
		p = C
		goto l
	}
	if ab == 0 {
		p = C
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if dz == 0 {
		p = C
		goto l
	}
	dA = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bL = 0
	dB = Fn12291(m, dA, ab, bK, f, bL)
	a = m.M
	dC = Fn12292(m, B, ab, bK, f, dB, ac+12)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if dD == bL {
		p = C
		goto l
	}
	dE = *(*int32)(unsafe.Add(a, uint32(dC)+16))
	p = dE
l:
	m.G0 = ac + 16
	if p != 0 {
		h = p
		goto d
	}
H:
	aO = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bM == aO {
		h = aO
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(bM)+44))
	if D == 0 {
		h = aO
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bN = 8527647
	E = 0
	dF = m.G0
	ad = dF - 16
	m.G0 = ad
	if D == E {
		F = E
		goto m
	}
	if aP == 0 {
		F = E
		goto m
	}
	dG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if dG == 0 {
		F = E
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bO = 0
	dI = Fn12291(m, dH, aP, bN, f, bO)
	a = m.M
	dJ = Fn12292(m, D, aP, bN, f, dI, ad+12)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if dK == bO {
		F = E
		goto m
	}
	dL = *(*int32)(unsafe.Add(a, uint32(dJ)+16))
	F = dL
m:
	m.G0 = ad + 16
	h = F
	goto d
T:
	if ai == 0 {
		goto I
	}
	J = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	if J == 0 {
		goto I
	}
	bU = 8527647
	K = 0
	d3 = m.G0
	ak = d3 - 16
	m.G0 = ak
	if J == K {
		s = K
		goto n
	}
	if aj == 0 {
		s = K
		goto n
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if d4 == 0 {
		s = K
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	bV = 0
	d6 = Fn12291(m, d5, aj, bU, ah, bV)
	a = m.M
	d7 = Fn12292(m, J, aj, bU, ah, d6, ak+12)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if d8 == bV {
		s = K
		goto n
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d7)+16))
	s = d9
n:
	m.G0 = ak + 16
	if s != 0 {
		d = s
		goto g
	}
I:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bW == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(bW)+44))
	if L == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bX = 8527647
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	N = 0
	ea = m.G0
	al = ea - 16
	m.G0 = al
	if L == N {
		O = N
		goto o
	}
	if aR == 0 {
		O = N
		goto o
	}
	eb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if eb == 0 {
		O = N
		goto o
	}
	ec = *(*int32)(unsafe.Add(a, uint32(L)+16))
	bZ = 0
	ed = Fn12291(m, ec, aR, bX, bY, bZ)
	a = m.M
	ee = Fn12292(m, L, aR, bX, bY, ed, al+12)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if ef == bZ {
		O = N
		goto o
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ee)+16))
	O = eg
o:
	m.G0 = al + 16
	aS = O
	goto U
V:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	ev = Fn12600(m, l0, l2, 533, 2, aT, ap, aq, aq, 9311246, b+16)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	e = aq
	goto c
W:
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	v = eA & 4
	goto X
aA:
	T = base.B2i32(cb == 0)
	goto i
aa:
	av = 0
	if l5 == av {
		c = av
		goto b
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if eG == 0 {
		c = av
		goto b
	}
	cf = Fn12324(m, l5, -1, v|2)
	a = m.M
	if cf == 0 {
		c = av
		goto b
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	T = base.B2i32(eH == 0)
	goto i
ab:
	x = 0
	if l5 == x {
		c = x
		goto b
	}
	S = l5
aB:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	b9 = eE - 9
	if 23 < uint32(b9) {
		goto J
	}
	if int32(1)<<(uint(b9)%32)&8388627 == 0 {
		goto J
	}
	S = S + 1
	goto aB
Y:
	at = 0
	if l5 == at {
		c = at
		goto b
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if eC == 0 {
		c = at
		goto b
	}
	b8 = Fn12324(m, l5, -1, v)
	a = m.M
	if b8 == 0 {
		c = at
		goto b
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	T = base.B2i32(eD == 0)
	goto i
Z:
	w = 0
	if l5 == w {
		c = w
		goto b
	}
	aU = Fn12324(m, l5, -1, v)
	a = m.M
	if aU == 0 {
		c = w
		goto b
	}
	if aU == l5 {
		c = w
		goto b
	}
	aV = aU
aC:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if b6 != 32 {
		T = base.B2i32(b6 == 0)
		goto i
	}
	b7 = aV
aD:
	as = b7 + 1
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if eB == 32 {
		b7 = as
		goto aD
	}
	aW = Fn12324(m, as, -1, v)
	a = m.M
	if aW == 0 {
		c = w
		goto b
	}
	if aW != as {
		aV = aW
		goto aC
	}
	c = w
	goto b
aE:
	ca = v | 2
	aX = Fn12324(m, S, -1, ca)
	a = m.M
	if aX == 0 {
		c = x
		goto b
	}
	if S == aX {
		c = x
		goto b
	}
	aY = aX
aF:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if cb != 32 {
		goto aA
	}
	au = aY
	cc = 32
aG:
	cd = cc & 255
	if cd != 32 {
		goto aH
	}
	ce = au + 1
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	au = ce
	cc = eF
	goto aG
J:
	goto aE
aH:
	if cd == 0 {
		c = 1
		goto b
	}
	aZ = Fn12324(m, au, -1, ca)
	a = m.M
	if aZ == 0 {
		c = x
		goto b
	}
	if au != aZ {
		aY = aZ
		goto aF
	}
	c = x
	goto b
ac:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a0
	eI = Fn12600(m, l0, l2, 516, 2, a0, aw, ax, ax, 9324045, b+208)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	az = ax
	goto E
ad:
	U = 1
	goto j
ae:
	U = 0
	goto j
af:
	U = 0
	goto j
ah:
	U = 0
	goto j
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a4
	ci = 0
	eO = Fn12600(m, l0, l2, 500, 2, a4, aB, aA, ci, 9348590, b+176)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	y = ci
	goto t
aj:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if cl == 0 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(cl)+36))
	if z == 0 {
		goto K
	}
	k = 0
	if z == k {
		l = k
		goto e
	}
	if l5 == 0 {
		l = k
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cm == 0 {
		l = k
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(z)+16))
	co = base.I32_rotl(cn, int32(15))
	cp = cn ^ 15104
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if cq != 0 {
		goto aI
	}
	a7 = cp
	cw = co
aJ:
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	cy = a7 * 81
	cz = 7
	a8 = 5
	a9 = base.I32_rotl(cy+base.I32_rotl(cw+a7*9, cz)*a8, cz) * a8
	ba = a9 ^ cy + base.I32_rotl(a9, int32(14))
	bb = ba ^ a9 + base.I32_rotl(ba, int32(26))
	cA = bb ^ ba + base.I32_rotl(bb, a8)
	cB = cA ^ bb + base.I32_rotl(cA, int32(24))
	bc = cm - 1
	cC = cB & bc
	cD = cx + cC*20
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if cE == 0 {
		l = k
		goto e
	}
	i = cD
	cF = cE
	bd = 0
aK:
	if cF != cB|-2147483648 {
		goto y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if eS == 0 {
		goto z
	}
	if l5 != cG {
		goto z
	}
	eT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eT != 0 {
		goto z
	}
	eU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if eU == 0 {
		goto L
	}
z:
	eV = Fn28015(m, cG, l5)
	a = m.M
	if eV != 0 {
		goto y
	}
	eW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eW != 0 {
		goto y
	}
	eX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if eX == 0 {
		goto L
	}
y:
	cH = bd + (cC + 1)
	if cH&bc != 0 {
		goto aL
	}
	be = cx
aM:
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf == 0 {
		l = k
		goto e
	}
	cI = bd + 1
	if uint32(cI) <= uint32((cH-bf)&bc) {
		i = be
		cF = bf
		bd = cI
		goto aK
	}
	l = k
e:
	if l != 0 {
		aF = y
		goto A
	}
K:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cJ == 0 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(cJ)+36))
	if A == 0 {
		goto M
	}
	n = 0
	if A == n {
		o = n
		goto f
	}
	if l5 == 0 {
		o = n
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if cK == 0 {
		o = n
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cM = base.I32_rotl(cL, int32(15))
	cN = cL ^ 15104
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if cO != 0 {
		goto aN
	}
	bi = cN
	cU = cM
aO:
	cV = *(*int32)(unsafe.Add(a, uint32(A)))
	cW = bi * 81
	cX = 7
	bj = 5
	bk = base.I32_rotl(cW+base.I32_rotl(cU+bi*9, cX)*bj, cX) * bj
	bl = bk ^ cW + base.I32_rotl(bk, int32(14))
	bm = bl ^ bk + base.I32_rotl(bl, int32(26))
	cY = bm ^ bl + base.I32_rotl(bm, bj)
	cZ = cY ^ bm + base.I32_rotl(cY, int32(24))
	bn = cK - 1
	c0 = cZ & bn
	c1 = cV + c0*20
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if c2 == 0 {
		o = n
		goto f
	}
	j = c1
	c3 = c2
	bo = 0
aP:
	if c3 != cZ|-2147483648 {
		goto B
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if eZ == 0 {
		goto C
	}
	if l5 != c4 {
		goto C
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e0 != 0 {
		goto C
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e1 == 0 {
		goto N
	}
C:
	e2 = Fn28015(m, c4, l5)
	a = m.M
	if e2 != 0 {
		goto B
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e3 != 0 {
		goto B
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e4 == 0 {
		goto N
	}
B:
	c5 = bo + (c0 + 1)
	if c5&bn != 0 {
		goto aQ
	}
	bp = cV
aR:
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bq == 0 {
		o = n
		goto f
	}
	c6 = bo + 1
	if uint32(c6) <= uint32((c5-bq)&bn) {
		j = bp
		c3 = bq
		bo = c6
		goto aP
	}
	o = n
f:
	if o != 0 {
		aF = y
		goto A
	}
M:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if br != 0 {
		goto aS
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l5
	e8 = Fn12600(m, l0, l2, 537, 2, l5, aD, aE, aE, 9316661, b+128)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	aF = aE
A:
	if ck != 0 {
		goto aT
	}
aU:
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bw != 0 {
		goto aV
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l5
	fd = Fn12600(m, l0, l2, 527, 2, l5, aG, aH, aH, 9308083, b+96)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	bx = aH
O:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+40))
	by = bx
	dc = ff
	goto ak
aI:
	cr = cq
	a5 = l5 + 1
	cs = cp
	ct = co
aW:
	a6 = (cs + cr&255) * 9
	cu = base.I32_rotl(a6+ct, int32(7)) * 5
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cv != 0 {
		cr = cv
		a5 = a5 + 1
		cs = a6
		ct = cu
		goto aW
	}
	a7 = a6
	cw = cu
	goto aJ
aX:
	eY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	l = eY
	goto e
L:
	goto aX
aL:
	be = i + 20
	goto aM
aN:
	cP = cO
	bg = l5 + 1
	cQ = cN
	cR = cM
aY:
	bh = (cQ + cP&255) * 9
	cS = base.I32_rotl(bh+cR, int32(7)) * 5
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if cT != 0 {
		cP = cT
		bg = bg + 1
		cQ = bh
		cR = cS
		goto aY
	}
	bi = bh
	cU = cS
	goto aO
aZ:
	e5 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	o = e5
	goto f
N:
	goto aZ
aQ:
	bp = j + 20
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l5
	c7 = 0
	e6 = Fn12600(m, l0, l2, 537, 2, l5, br, aD, c7, 9316726, b+144)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	aF = c7
	goto A
aT:
	bs = ck
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == l5 {
		goto a1
	}
	if bt == 0 {
		goto a2
	}
	if l5 == 0 {
		goto a3
	}
	bu = bt
	bv = l5
a4:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if c8 != fa {
		goto a5
	}
	c9 = 1
	if c8 != 0 {
		bu = bu + c9
		bv = bv + c9
		goto a4
	}
	V = 1
p:
	if V != 0 {
		bx = aF
		goto O
	}
	da = *(*int32)(unsafe.Add(a, uint32(bs)))
	if da != 0 {
		bs = da
		goto a0
	}
	goto aU
a1:
	V = 1
	goto p
a2:
	V = 0
	goto p
a3:
	V = 0
	goto p
a5:
	V = 0
	goto p
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l5
	db = 0
	fb = Fn12600(m, l0, l2, 527, 2, l5, bw, aG, db, 9308159, b+112)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	bx = db
	goto O
am:
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if bA == l5 {
		goto a6
	}
	if bA == 0 {
		goto a7
	}
	if l5 == 0 {
		goto a8
	}
	bB = bA
	bC = l5
a9:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if de != fg {
		goto ba
	}
	df = 1
	if de != 0 {
		bB = bB + df
		bC = bC + df
		goto a9
	}
	W = 1
q:
	if W == 0 {
		dd = bz
		goto al
	}
	X = by
	goto u
a6:
	W = 1
	goto q
a7:
	W = 0
	goto q
a8:
	W = 0
	goto q
ba:
	W = 0
	goto q
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l5
	dg = 0
	fh = Fn12600(m, l0, l2, 502, 2, l5, bD, aI, dg, 9306679, b+80)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	X = dg
	goto u
ao:
	Y = 1
	goto k
ap:
	Y = 0
	goto k
aq:
	Y = 0
	goto k
as:
	Y = 0
	goto k
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bH
	dj = 0
	fn = Fn12600(m, l0, l2, 508, 2, bH, aL, aK, dj, 9348961, b+48)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	aN = dj
	goto v
au:
	dl = dk
	goto av
}
func Fn13221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b4, b, b5, b6, b7, b8, b9, ca, aH, cb, cc, I, Y, Z, aI int32
	var cd, aJ, y, aK, aL, aM, aN, aO, aP, aQ, aR, aS, ce, aa, cf, cg int32
	var ch, aT, ci, cj, J, ck, c, aU, ab, ac, aV, cl, ad, aW, cm, aX int32
	var aY, cn, aZ, co, a0, cp, g, t, ae, u, af, ag, ah, cq, a1, a2 int32
	var a3, a4, ai, aj, ak, al, am, cr, a5, a6, a7, a8, an, cs, ct, cu int32
	var cv, ao, ap, aq, ar, a9, cw, ba, z, bb, cx, bc, as, bd, be, cy int32
	var bf, cz, A, o, K, cA, bg, cB, L, at, bh, au, bi, N, cC, bj int32
	var O, av, j, bk, k, cD, bl, cE, bm, bn, cF, bo, cG, bp, bq, br int32
	var bs, bt, B, C, cH, v, cI, bu, P, bv, cJ, cK, bw, bx, aw, by int32
	var Q, bz, bA, bB, w, cL, cM, cN, R, ax, bC, cO, cP, cQ, bD, bE int32
	var cR, bF, bG, d, e, f, cS, bH, cT, bI, D, S, E, bJ, F, G int32
	var bK, bL, bM, bN, cU, ay, az, bO, cV, cW, cX, bP, x, T, U, p int32
	var cY, bQ, cZ, c0, bR, l, V, H, bS, aA, bT, bU, bV, bW, aB, c1 int32
	var W, X, c2, bX, c3, c4, bY, bZ, c5, c6, c7, b0, aC, c8, c9, da int32
	var db, dc, b1, q, dd, aD, n, de, b2, h, df, s, dg, dh, di, dj int32
	var dk, dl, dm, aE, aF, dn, r, do, dp, dq, dr, ds, dt, b3 int32
	var aG int64
	_, _ = cF, c6
	i = 0
	b4 = m.G0
	b = b4 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b5 == 1 {
		goto v
	}
	b3 = b
w:
	m.G0 = b3 + 32
	return
v:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b7 = Fn12538(m, b6, l1, b+28)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 < 0 {
		goto x
	}
y:
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if I == 0 {
		aD = l2
		n = b
		goto j
	}
	if I == l3 {
		goto z
	}
	if I == 0 {
		goto A
	}
	if l3 == 0 {
		goto B
	}
	Y = I
	Z = l3
C:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aI != cd {
		goto D
	}
	aJ = 1
	if aI != 0 {
		Y = Y + aJ
		Z = Z + aJ
		goto C
	}
	y = 1
e:
	if y != 0 {
		aD = l2
		n = b
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aK == 0 {
		goto E
	}
	aL = Fn28022(m, aK)
	a = m.M
	aM = 0
	if aM < aL {
		goto F
	}
	aN = aM
G:
	aO = aN
H:
	if aO <= 2000 {
		goto I
	}
J:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aa = Fn12689(m, ce)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	if aa != 0 {
		bR = l0
		l = l2
		V = aa
		H = b
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cg + 1
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aT = 0
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn12269(m, ch, aT, ci, 11, aT)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	r = b
d:
	do = *(*int32)(unsafe.Add(a, uint32(r)+28))
	dp = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[dp].(func(*base.Module, int32))(m, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(r)+24))
	ds = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[ds].(func(*base.Module, int32))(m, dr)
	a = m.M
	dt = m.ExcPending
	if dt == 0 {
		b3 = r
		goto w
	}
a:
	return
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b9 + 1
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aH = 0
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn12269(m, ca, aH, cb, 11, aH)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto y
j:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(n))) = aG
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 8874834
	if n != 0 {
		goto K
	}
	b2 = 0
L:
	h = Fn12511(m, aD, 8802520, b2, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if h != 0 {
		goto M
	}
N:
	r = n
	goto d
z:
	y = 1
	goto e
A:
	y = 0
	goto e
B:
	y = 0
	goto e
D:
	y = 0
	goto e
n:
	if V == 0 {
		goto o
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bS == 0 {
		goto o
	}
	aA = V
	bT = bS
O:
	if 47 == bT {
		goto P
	}
	bU = aA + 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if bV != 0 {
		aA = bU
		bT = bV
		goto O
	}
o:
	bW = 0
Q:
	if bW == 0 {
		aD = l
		n = H
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H)+24))
	c1 = m.G0
	W = c1 - 16
	m.G0 = W
	if l == 0 {
		goto R
	}
	X = -1
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	switch c2 - 1 {
	case 0, 1:
		goto S
	default:
		q = X
	case 8, 12:
		goto T
	}
c:
	m.G0 = W + 16
	if 0 <= q {
		r = H
		goto d
	}
	Fn13219(m, bR)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	r = H
	goto d
U:
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ck = m.G0
	c = ck - 16
	m.G0 = c
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	ab = 1
	ac = b + 24
	if ac == aU {
		x = l0
		T = l2
		U = ab
		p = b
		goto f
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = aV
	if J == aV {
		x = l0
		T = l2
		U = ab
		p = b
		goto f
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cl == 0 {
		x = l0
		T = l2
		U = ab
		p = b
		goto f
	}
	ad = -1
	aW = Fn12582(m, J, c+12, c+4)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aW < 0 {
		F = ad
		G = i
		goto g
	}
	if aW != 0 {
		goto V
	}
	if l3 == 0 {
		goto p
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if co == 0 {
		goto p
	}
	a0 = Fn12582(m, l3, c+8, c)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if a0 < 0 {
		F = ad
		G = i
		goto g
	}
	g = 0
	if a0 != 0 {
		d = g
		e = i
		f = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae != af {
		goto W
	}
X:
	a4 = 0
Y:
	ai = a4
q:
	if ai != 0 {
		d = g
		e = i
		f = g
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aj != ak {
		goto Z
	}
aa:
	a8 = 0
ab:
	an = a8
r:
	if an != 0 {
		d = g
		e = i
		f = g
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if cs != ct {
		d = g
		e = i
		f = g
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cu != cv {
		d = g
		e = i
		f = g
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if ao == ap {
		goto ac
	}
	if ao == 0 {
		goto ad
	}
	if ap == 0 {
		goto ae
	}
	aq = ao
	ar = ap
af:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if a9 != cw {
		goto ag
	}
	ba = 1
	if a9 != 0 {
		aq = aq + ba
		ar = ar + ba
		goto af
	}
	z = 1
h:
	if z != 0 {
		goto ah
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if bd == 0 {
		goto ai
	}
	if as == 0 {
		goto aj
	}
	A = as
	o = g
	K = bd
ak:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bg = 47
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(cA == bg) == base.B2i32(cB != bg) {
		d = g
		e = i
		f = o
		goto b
	}
	L = 0
al:
	at = L + 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(L+A))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L+K))))
	if au == 0 {
		goto am
	}
	if au == bh&255 {
		L = at
		goto al
	}
am:
	if au == bh&255 {
		goto an
	}
	bi = 0
	if at == 1 {
		O = bi
		goto s
	}
	N = at - 1
ao:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(N+A-1))))
	if cC == 47 {
		O = N
		goto s
	}
	bj = N - 1
	if bj != 0 {
		N = bj
		goto ao
	}
	O = 0
s:
	av = O + K
	j = bi
ap:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bk != 47 {
		goto aq
	}
	bn = j + 1
ar:
	av = av + 1
	j = bn
	goto ap
E:
	aO = 0
	goto H
F:
	aN = aL
	goto G
I:
	if l3 == 0 {
		goto as
	}
	aP = Fn28022(m, l3)
	a = m.M
	aQ = 0
	if aQ < aP {
		goto at
	}
	aR = aQ
au:
	aS = aR
av:
	if aS < 2001 {
		goto U
	}
	goto J
as:
	aS = 0
	goto av
at:
	aR = aP
	goto au
f:
	m.G0 = c + 16
	if U < 0 {
		goto aw
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if bQ != 0 {
		bR = x
		l = T
		V = bQ
		H = p
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+28))
	Fn13216(m, x, l1, 1605, 9314342, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	r = p
	goto d
t:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bO != 0 {
		goto ax
	}
ay:
	if ay == 0 {
		goto az
	}
	cW = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[cW].(func(*base.Module, int32))(m, az)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bP = 0
aA:
	*(*int32)(unsafe.Add(a, uint32(ac))) = bP
	x = l0
	T = l2
	U = ay
	p = b
	goto f
u:
	Fn12563(m, bM)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	ay = bL
	az = bN
	goto t
g:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bK == 0 {
		ay = F
		az = G
		goto t
	}
	bL = F
	bM = bK
	bN = G
	goto u
i:
	if S == 0 {
		F = E
		G = D
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bJ)+24)) = 0
	bL = E
	bM = bJ
	bN = D
	goto u
b:
	if d != 0 {
		D = e
		S = f
		E = d
		goto i
	}
	if e != 0 {
		D = e
		S = f
		E = d
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bH = Fn12576(m, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if bH != 0 {
		goto aB
	}
	bI = -1
aC:
	D = bH
	S = f
	E = bI
	goto i
V:
	aX = 0
	aY = Fn12689(m, J)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if aY != 0 {
		goto aD
	}
	aZ = -1
aE:
	d = aZ
	e = aY
	f = aX
	goto b
aD:
	aZ = aX
	goto aE
p:
	bG = 0
	d = bG
	e = i
	f = bG
	goto b
W:
	if ae == 0 {
		goto aF
	}
	if af == 0 {
		goto aG
	}
	ag = ae
	ah = af
aH:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	a2 = cq - a1
	if a2 != 0 {
		a4 = a2
		goto Y
	}
	a3 = 1
	if a1 != 0 {
		ag = ag + a3
		ah = ah + a3
		goto aH
	}
	goto X
aF:
	ai = -1
	goto q
aG:
	ai = 1
	goto q
Z:
	if aj == 0 {
		goto aI
	}
	if ak == 0 {
		goto aJ
	}
	al = aj
	am = ak
aK:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	a6 = cr - a5
	if a6 != 0 {
		a8 = a6
		goto ab
	}
	a7 = 1
	if a5 != 0 {
		al = al + a7
		am = am + a7
		goto aK
	}
	goto aa
aI:
	an = -1
	goto r
aJ:
	an = 1
	goto r
ac:
	z = 1
	goto h
ad:
	z = 0
	goto h
ae:
	z = 0
	goto h
ag:
	z = 0
	goto h
ah:
	bb = Fn12689(m, 9357320)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if bb != 0 {
		goto aL
	}
	bc = -1
aM:
	d = bc
	e = bb
	f = g
	goto b
aL:
	bc = 0
	goto aM
an:
	bE = Fn12689(m, 9357320)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if bE != 0 {
		goto aN
	}
	bF = -1
aO:
	d = bF
	e = bE
	f = o
	goto b
k:
	bC = Fn12579(m, R, 9227505)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[cP].(func(*base.Module, int32))(m, R)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if bC != 0 {
		goto aP
	}
	bD = -1
aQ:
	d = bD
	e = bC
	f = ax
	goto b
ai:
	be = Fn12689(m, as)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if be == 0 {
		F = ad
		G = i
		goto g
	}
	R = be
	ax = g
	goto k
aj:
	bf = 9216739
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = bf
	cz = *(*int32)(unsafe.Add(a, uint32(t)+24))
	A = bf
	o = 1
	K = cz
	goto ak
aR:
	bq = 0
	if k == bq {
		goto aS
	}
	br = Fn28022(m, k)
	a = m.M
	bs = 0
	if bs < br {
		goto aT
	}
	bt = bs
aU:
	B = bt
aV:
	C = B + 1
	cH = *(*int32)(unsafe.Add(a, _consts[60]))
	v = m.T0[cH].(func(*base.Module, int32) int32)(m, C+j*3)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if v == 0 {
		D = bq
		S = o
		E = -1
		goto i
	}
	bu = j & 3
	if bu == 0 {
		goto aW
	}
	P = v
	bv = bu
aX:
	cJ = 11822
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(cJ)
	cK = 47
	*(*uint8)(unsafe.Add(a, uint32(P+2))) = uint8(cK)
	bw = P + 3
	bx = bv - 1
	if bx != 0 {
		P = bw
		bv = bx
		goto aX
	}
	aw = bw
	by = j & -4
aY:
	if 4 <= uint32(j) {
		goto aZ
	}
	w = aw
a0:
	if C == 0 {
		goto l
	}
	if uint32(w) <= uint32(v) {
		goto l
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cL != 47 {
		goto l
	}
	if B != 0 {
		goto a1
	}
a2:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(w+C-2))) = uint8(cM)
	R = v
	ax = o
	goto k
a3:
	if k == 0 {
		goto a4
	}
	cF = Fn28022(m, k)
	a = m.M
a4:
	bo = Fn12579(m, k, 9227505)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if bo != 0 {
		goto a5
	}
	bp = -1
a6:
	d = bp
	e = bo
	f = o
	goto b
aq:
	if bk != 0 {
		bn = j
		goto ar
	}
	k = O + A
	if j != 0 {
		goto aR
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cD != 0 {
		goto a3
	}
	bl = Fn12689(m, 9216732)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if bl != 0 {
		goto a7
	}
	bm = -1
a8:
	d = bm
	e = bl
	f = o
	goto b
a7:
	bm = 0
	goto a8
a5:
	bp = 0
	goto a6
aS:
	B = 0
	goto aV
aT:
	bt = br
	goto aU
aW:
	aw = v
	by = j
	goto aY
aZ:
	Q = aw
	bz = by
a9:
	*(*int64)(unsafe.Add(a, uint32(Q))) = 3327649050063220270
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = 791555631
	bA = Q + 12
	bB = bz - 4
	if bB != 0 {
		Q = bA
		bz = bB
		goto a9
	}
	w = bA
	goto a0
l:
	if C != 0 {
		goto ba
	}
bb:
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(w+B))) = uint8(cN)
	R = v
	ax = o
	goto k
a1:
	base.MemoryCopy(m, w, k+1, B)
	goto a2
ba:
	base.MemoryCopy(m, w, k, C)
	goto bb
aP:
	bD = 0
	goto aQ
aN:
	bF = 0
	goto aO
aB:
	bI = 0
	goto aC
ax:
	Fn12563(m, bO)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto ay
az:
	bP = az
	goto aA
aw:
	Fn13219(m, x)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	r = p
	goto d
P:
	bW = aA
	goto Q
R:
	q = -1
	goto c
S:
	c6 = Fn12529(m, l, 8874834, W+12)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if b0 == 0 {
		q = X
		goto c
	}
	aC = Fn12583(m, aB)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if aC == 0 {
		q = X
		goto c
	}
	c9 = Fn12534(m, l, b0, 8802520, aC)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[db].(func(*base.Module, int32))(m, aC)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if c9 != 0 {
		goto bc
	}
	b1 = -1
bd:
	q = b1
	goto c
T:
	bX = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if bX != 0 {
		goto be
	}
bf:
	if aB == 0 {
		goto bg
	}
	bZ = Fn12583(m, aB)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = bZ
	if bZ == 0 {
		q = X
		goto c
	}
	q = 0
	goto c
be:
	c3 = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[c3].(func(*base.Module, int32))(m, bX)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto bf
bg:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = bY
	q = bY
	goto c
bc:
	b1 = 0
	goto bd
K:
	de = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b2 = de
	goto L
M:
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if s != 0 {
		goto bh
	}
bi:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aF != 0 {
		goto bj
	}
bk:
	if aE != 0 {
		goto bl
	}
bm:
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	Fn12481(m, h)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto N
bh:
	dg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dg == 2 {
		goto bn
	}
	dj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if h == dj {
		goto bo
	}
bp:
	dl = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if dl != h {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = dm
m:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	goto bi
bn:
	dh = *(*int32)(unsafe.Add(a, uint32(s)+44))
	if dh != h {
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = di
	goto m
bo:
	dk = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dk
	goto bp
bj:
	*(*int32)(unsafe.Add(a, uint32(aF)+28)) = aE
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = aF
	goto bm
}
func Fn13342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, y, a4, a5, G, W, X, Y, a6, H, a7, I, Z, aa, a8, a9 int32
	var J, ab, ac, ad, ba, bb, ae, o, r, s, K, af, ag, p, ah, ai int32
	var aj, ak, al, bc, z, t, e, bd, u, be, v, bf, w, x, bg, am int32
	var bh, A, bi, bj, bk, bl, an, bm, B, bn, bo, bp, bq, ao, br, C int32
	var bs, bt, bu, bv, ap, bw, D, bx, by, bz, bA, aq, ar, as, q, at int32
	var au, av, aw, ax, bB, bC, bD, bE, bF, ay, b, c, d, bG, az, bH int32
	var aA, bI, aB, bJ, aC, bK, aD, bL, aE, bM, aF, bN, aG, bO, aH, bP int32
	var aI, bQ, aJ, bR, aK, bS, aL, bT, aM, bU, aN, bV, aO, bW, aP, bX int32
	var aQ, bY, aR, bZ, L, E, N, f, aS, O, b0, j, i, b1, g, aT int32
	var b2, b3, aU, b4, b5, aV, b6, b7, aW, b8, b9, aX, ca, cb, aY, cc int32
	var cd, aZ, a0, ce, cf, a1, a2, P, k, l, F, cg, ch, Q, ci, a3 int32
	var cj, R, ck, cl, S, cm, cn, T, co, cp, U, cq, cr, V, cs, ct int32
	var n int32
	h = 0
	if l1 == h {
		goto f
	}
	y = l0 ^ -1
	if 23 <= uint32(l2) {
		goto g
	}
	L = l1
	E = l2
	N = y
h:
	if 8 <= uint32(E) {
		goto i
	}
	k = L
	l = E
	F = N
j:
	if l == 0 {
		n = F
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ch = *(*int32)(unsafe.Add(a, uint32((cg^F)&255<<2)+uint32(_consts[61])))
	Q = ch ^ int32(uint32(F)>>8)
	if l == 1 {
		n = Q
		goto a
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	a3 = 2
	cj = *(*int32)(unsafe.Add(a, uint32((ci^Q)&255<<(uint(a3)%32))+uint32(_consts[61])))
	R = cj ^ int32(uint32(Q)>>8)
	if l == a3 {
		n = R
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	cl = *(*int32)(unsafe.Add(a, uint32((ck^R)&255<<2)+uint32(_consts[61])))
	S = cl ^ int32(uint32(R)>>8)
	if l == 3 {
		n = S
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	cn = *(*int32)(unsafe.Add(a, uint32((cm^S)&255<<2)+uint32(_consts[61])))
	T = cn ^ int32(uint32(S)>>8)
	if l == 4 {
		n = T
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	cp = *(*int32)(unsafe.Add(a, uint32((co^T)&255<<2)+uint32(_consts[61])))
	U = cp ^ int32(uint32(T)>>8)
	if l == 5 {
		n = U
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	cr = *(*int32)(unsafe.Add(a, uint32((cq^U)&255<<2)+uint32(_consts[61])))
	V = cr ^ int32(uint32(U)>>8)
	if l == 6 {
		n = V
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	ct = *(*int32)(unsafe.Add(a, uint32((cs^V)&255<<2)+uint32(_consts[61])))
	n = ct ^ int32(uint32(V)>>8)
a:
	return n ^ -1
f:
	return 0
g:
	if l1&3 == 0 {
		o = l1
		r = l2
		s = y
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	a5 = *(*int32)(unsafe.Add(a, uint32((a4^y)&255<<2)+uint32(_consts[61])))
	G = a5 ^ int32(uint32(y)>>8)
	W = 1
	X = l1 + W
	Y = l2 - W
	if Y == 0 {
		goto c
	}
	if X&3 == 0 {
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	H = 2
	a7 = *(*int32)(unsafe.Add(a, uint32((a6^G)&255<<(uint(H)%32))+uint32(_consts[61])))
	I = a7 ^ int32(uint32(G)>>8)
	Z = l1 + H
	aa = l2 - H
	if aa == 0 {
		goto d
	}
	if Z&3 == 0 {
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	a9 = *(*int32)(unsafe.Add(a, uint32((a8^I)&255<<2)+uint32(_consts[61])))
	J = a9 ^ int32(uint32(I)>>8)
	ab = 3
	ac = l1 + ab
	ad = l2 - ab
	if ad == 0 {
		goto e
	}
	if ac&3 == 0 {
		goto e
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bb = *(*int32)(unsafe.Add(a, uint32((ba^J)&255<<2)+uint32(_consts[61])))
	ae = 4
	o = l1 + ae
	r = l2 - ae
	s = bb ^ int32(uint32(J)>>8)
b:
	K = base.I32_div_u_s(r, int32(20))
	af = K - 1
	if af == 0 {
		goto k
	}
	ag = s
	p = o
	ah = h
	ai = h
	aj = h
	ak = h
	al = af
l:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	z = bc ^ ag
	t = 22
	e = 1020
	bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(t)%32))&e)+uint32(_consts[62])))
	u = 14
	be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(u)%32))&e)+uint32(_consts[63])))
	v = 6
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(v)%32))&e)+uint32(_consts[64])))
	w = 255
	x = 2
	bg = *(*int32)(unsafe.Add(a, uint32(z&w<<(uint(x)%32))+uint32(_consts[65])))
	am = bd ^ (be ^ (bf ^ bg))
	bh = *(*int32)(unsafe.Add(a, uint32(p+16)))
	A = bh ^ ak
	bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(t)%32))&e)+uint32(_consts[62])))
	bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[63])))
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(v)%32))&e)+uint32(_consts[64])))
	bl = *(*int32)(unsafe.Add(a, uint32(A&w<<(uint(x)%32))+uint32(_consts[65])))
	an = bi ^ (bj ^ (bk ^ bl))
	bm = *(*int32)(unsafe.Add(a, uint32(p+12)))
	B = bm ^ aj
	bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(t)%32))&e)+uint32(_consts[62])))
	bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[63])))
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(v)%32))&e)+uint32(_consts[64])))
	bq = *(*int32)(unsafe.Add(a, uint32(B&w<<(uint(x)%32))+uint32(_consts[65])))
	ao = bn ^ (bo ^ (bp ^ bq))
	br = *(*int32)(unsafe.Add(a, uint32(p+8)))
	C = br ^ ah
	bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(t)%32))&e)+uint32(_consts[62])))
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[63])))
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(v)%32))&e)+uint32(_consts[64])))
	bv = *(*int32)(unsafe.Add(a, uint32(C&w<<(uint(x)%32))+uint32(_consts[65])))
	ap = bs ^ (bt ^ (bu ^ bv))
	bw = *(*int32)(unsafe.Add(a, uint32(p+4)))
	D = bw ^ ai
	bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(t)%32))&e)+uint32(_consts[62])))
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[63])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(v)%32))&e)+uint32(_consts[64])))
	bA = *(*int32)(unsafe.Add(a, uint32(D&w<<(uint(x)%32))+uint32(_consts[65])))
	aq = bx ^ (by ^ (bz ^ bA))
	ar = al - 1
	if ar != 0 {
		ag = am
		p = p + 20
		ah = ap
		ai = aq
		aj = ao
		ak = an
		al = ar
		goto l
	}
	as = 20
	q = o + K*as - as
	at = am
	au = ap
	av = aq
	aw = ao
	ax = an
m:
	bB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = bF ^ at
	b = 8
	c = 255
	d = 2
	bG = *(*int32)(unsafe.Add(a, uint32(ay&c<<(uint(d)%32))+uint32(_consts[61])))
	az = int32(uint32(ay)>>(uint(b)%32)) ^ bG
	bH = *(*int32)(unsafe.Add(a, uint32(az&c<<(uint(d)%32))+uint32(_consts[61])))
	aA = int32(uint32(az)>>(uint(b)%32)) ^ bH
	bI = *(*int32)(unsafe.Add(a, uint32(aA&c<<(uint(d)%32))+uint32(_consts[61])))
	aB = int32(uint32(aA)>>(uint(b)%32)) ^ bI
	bJ = *(*int32)(unsafe.Add(a, uint32(aB&c<<(uint(d)%32))+uint32(_consts[61])))
	aC = bE ^ (bJ ^ av) ^ int32(uint32(aB)>>(uint(b)%32))
	bK = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[61])))
	aD = int32(uint32(aC)>>(uint(b)%32)) ^ bK
	bL = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[61])))
	aE = int32(uint32(aD)>>(uint(b)%32)) ^ bL
	bM = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[61])))
	aF = int32(uint32(aE)>>(uint(b)%32)) ^ bM
	bN = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[61])))
	aG = bD ^ (bN ^ au) ^ int32(uint32(aF)>>(uint(b)%32))
	bO = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[61])))
	aH = int32(uint32(aG)>>(uint(b)%32)) ^ bO
	bP = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[61])))
	aI = int32(uint32(aH)>>(uint(b)%32)) ^ bP
	bQ = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[61])))
	aJ = int32(uint32(aI)>>(uint(b)%32)) ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[61])))
	aK = bC ^ (bR ^ aw) ^ int32(uint32(aJ)>>(uint(b)%32))
	bS = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[61])))
	aL = int32(uint32(aK)>>(uint(b)%32)) ^ bS
	bT = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[61])))
	aM = int32(uint32(aL)>>(uint(b)%32)) ^ bT
	bU = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[61])))
	aN = int32(uint32(aM)>>(uint(b)%32)) ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[61])))
	aO = bB ^ (bV ^ ax) ^ int32(uint32(aN)>>(uint(b)%32))
	bW = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[61])))
	aP = int32(uint32(aO)>>(uint(b)%32)) ^ bW
	bX = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[61])))
	aQ = int32(uint32(aP)>>(uint(b)%32)) ^ bX
	bY = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[61])))
	aR = int32(uint32(aQ)>>(uint(b)%32)) ^ bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[61])))
	L = q + 20
	E = r + K*-20
	N = int32(uint32(aR)>>(uint(b)%32)) ^ bZ
	goto h
c:
	o = X
	r = Y
	s = G
	goto b
d:
	o = Z
	r = aa
	s = I
	goto b
e:
	o = ac
	r = ad
	s = J
	goto b
k:
	q = o
	at = s
	au = h
	av = h
	aw = h
	ax = h
	goto m
i:
	f = L
	aS = E
	O = N
n:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = 255
	i = 2
	b1 = *(*int32)(unsafe.Add(a, uint32((b0^O)&j<<(uint(i)%32))+uint32(_consts[61])))
	g = 8
	aT = b1 ^ int32(uint32(O)>>(uint(g)%32))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	b3 = *(*int32)(unsafe.Add(a, uint32((b2^aT)&j<<(uint(i)%32))+uint32(_consts[61])))
	aU = int32(uint32(aT)>>(uint(g)%32)) ^ b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
	b5 = *(*int32)(unsafe.Add(a, uint32((b4^aU)&j<<(uint(i)%32))+uint32(_consts[61])))
	aV = int32(uint32(aU)>>(uint(g)%32)) ^ b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	b7 = *(*int32)(unsafe.Add(a, uint32((b6^aV)&j<<(uint(i)%32))+uint32(_consts[61])))
	aW = int32(uint32(aV)>>(uint(g)%32)) ^ b7
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	b9 = *(*int32)(unsafe.Add(a, uint32((b8^aW)&j<<(uint(i)%32))+uint32(_consts[61])))
	aX = int32(uint32(aW)>>(uint(g)%32)) ^ b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	cb = *(*int32)(unsafe.Add(a, uint32((ca^aX)&j<<(uint(i)%32))+uint32(_consts[61])))
	aY = int32(uint32(aX)>>(uint(g)%32)) ^ cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	cd = *(*int32)(unsafe.Add(a, uint32((cc^aY)&j<<(uint(i)%32))+uint32(_consts[61])))
	aZ = int32(uint32(aY)>>(uint(g)%32)) ^ cd
	a0 = 7
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f+a0))))
	cf = *(*int32)(unsafe.Add(a, uint32((ce^aZ)&j<<(uint(i)%32))+uint32(_consts[61])))
	a1 = int32(uint32(aZ)>>(uint(g)%32)) ^ cf
	a2 = f + g
	P = aS - g
	if uint32(a0) < uint32(P) {
		f = a2
		aS = P
		O = a1
		goto n
	}
	k = a2
	l = P
	F = a1
	goto j
}
func Fn13350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var jE, c3, c4, c5, jF, c6, aS, ad, c7, jG, c8, c9, da, bw, jH, aT int32
	var db, aU, w, dc, aV, aW, jI, dd, de, df, jJ, dg, jK, jL, dh, di int32
	var jM, dj, bx, aX, dk, dl, jN, dm, jO, jP, dn, jQ, by, jR, do, ae int32
	var jS, dp, jT, dq, jU, jV, dr, jW, jX, jY, jZ, j0, j1, j2, ds, j3 int32
	var j4, j5, dt, j6, j7, j8, D, c, du, dv, dw, j9, ka, dx, kb, kc int32
	var dy, dz, kd, ke, kf, kg, dA, dB, dC, x, kh, ki, kj, kk, kl, km int32
	var dD, kn, K, ko, kp, kq, kr, ks, af, kt, ku, kv, W, u, f, aY int32
	var e, kw, kx, ky, dE, ag, ah, kz, bz, bA, dF, dG, dH, bB, dI, dJ int32
	var dK, dL, dM, bC, q, kA, dN, kB, dO, kC, dP, kD, dQ, kE, dR, kF int32
	var dS, kG, dT, kH, dU, kI, dV, kJ, dW, kK, dX, kL, dY, kM, dZ, kN int32
	var d0, kO, d1, kP, bD, d2, d3, d4, aZ, a0, d5, bE, ai, d6, d7, d8 int32
	var d9, o, ea, eb, ec, kQ, ed, kR, ee, kS, ef, kT, eg, kU, eh, kV int32
	var ei, kW, ej, kX, ek, kY, el, kZ, em, k0, en, k1, eo, k2, ep, k3 int32
	var eq, k4, er, es, k5, a1, bF, et, eu, a2, bG, aA, bH, bI, ev, ew int32
	var ex, bJ, ey, ez, eA, bK, eB, eC, k6, bL, eD, eE, eF, eG, bM, bN int32
	var eH, aj, eI, eJ, k7, eK, k8, eL, k9, eM, la, bO, eN, eO, eP, aB int32
	var bP, eQ, lb, eR, eS, bQ, eT, eU, eV, bR, eW, eX, lc, bS, eY, eZ int32
	var e0, e1, bT, bU, e2, ak, e3, e4, ld, e5, le, e6, lf, e7, lg, bV int32
	var e8, e9, fa, bW, bX, fb, lh, li, fc, fd, fe, bY, lj, E, a3, lk int32
	var ll, bZ, ff, fg, fh, lm, b0, ln, b1, fi, fj, lo, lp, b2, fk, fl int32
	var fm, lq, lr, fn, X, al, am, b3, fo, fp, Y, fq, fr, fs, ft, fu int32
	var ls, a4, aC, s, lt, aD, lu, aE, lv, aF, aG, lw, fv, lx, a5, ly int32
	var lz, lA, lB, fw, lC, a6, lD, lE, lF, lG, fx, lH, a7, lI, lJ, lK int32
	var lL, fy, lM, a8, lN, lO, lP, lQ, fz, fA, fB, Z, fC, fD, fE, fF int32
	var fG, lR, lS, lT, lU, lV, fH, g, h, i, lW, fI, lX, fJ, lY, fK int32
	var lZ, fL, l2, fM, l3, fN, l4, fO, l5, fP, l6, fQ, l7, fR, l8, fS int32
	var l9, fT, ma, fU, mb, fV, mc, fW, md, fX, me, fY, mf, fZ, mg, f0 int32
	var mh, b4, a9, b5, y, f1, b6, mi, L, F, mj, z, f2, mk, ml, f3 int32
	var mm, mn, f4, mo, mp, f5, mq, mr, f6, ms, mt, f7, mu, mv, f8, f9 int32
	var mw, mx, ga, gb, b7, N, O, ba, my, mz, b8, mA, gc, mB, b9, mC int32
	var mD, ca, mE, mF, cb, mG, mH, cc, mI, mJ, cd, mK, mL, P, gd, mM int32
	var mN, ge, mO, an, gf, mP, mQ, mR, ao, aH, gg, mS, Q, ap, mT, mU int32
	var ce, mV, cf, cg, gh, gi, bb, mW, ch, mX, mY, mZ, m0, gj, m1, gk int32
	var gl, gm, ci, R, m2, m3, m4, m5, m6, bc, m7, m8, gn, bd, cj, gp int32
	var gq, m9, gr, be, na, aI, aJ, v, ck, b, nb, n, nc, nd, ne, gs int32
	var aq, ar, nf, cl, cm, gt, gu, gv, cn, gw, gx, gy, gz, gA, co, r int32
	var ng, gB, nh, gC, ni, gD, nj, gE, nk, gF, nl, gG, nm, gH, nn, gI int32
	var no, gJ, np, gK, nq, gL, nr, gM, ns, gN, nt, gO, nu, gP, nv, cp int32
	var gQ, gR, gS, bf, bg, gT, cq, as, gU, gV, gW, gX, p, gY, gZ, g0 int32
	var nw, g1, nx, g2, ny, g3, nz, g4, nA, g5, nB, g6, nC, g7, nD, g8 int32
	var nE, g9, nF, ha, nG, hb, nH, hc, nI, hd, nJ, he, nK, hf, hg, nL int32
	var bh, cr, hh, hi, bi, cs, aK, ct, cu, hj, hk, hl, cv, hm, hn, ho int32
	var cw, hp, hq, nM, cx, hr, hs, ht, hu, cy, cz, hv, at, hw, hx, nN int32
	var hy, nO, hz, nP, hA, nQ, cA, hB, hC, hD, aL, cB, hE, nR, hF, hG int32
	var cC, hH, hI, hJ, cD, hK, hL, nS, cE, hM, hN, hO, hP, cF, cG, hQ int32
	var au, hR, hS, nT, hT, nU, hU, nV, hV, nW, cH, hW, hX, hY, cI, cJ int32
	var hZ, nX, nY, h0, h1, h2, cK, nZ, G, bj, n0, n1, cL, h3, h4, h5 int32
	var n2, cM, n3, cN, h6, h7, n4, n5, cO, h8, h9, ia, n6, n7, ib, aa int32
	var av, aw, cP, ic, id, ab, ie, ig, ih, ii, ij, n8, bk, aM, t, n9 int32
	var aN, oa, aO, ob, aP, aQ, oc, ik, od, bl, oe, of, og, oh, il, oi int32
	var bm, oj, ok, ol, om, im, on, bn, oo, op, oq, or, in, os, bo, ot int32
	var ou, ov, ow, io, ip, iq, ac, ir, is, it, iu, iv, ox, oy, oz, oA int32
	var oB, iw, j, k, l, oC, ix, oD, iy, oE, iz, oF, iA, oG, iB, oH int32
	var iC, oI, iD, oJ, iE, oK, iF, oL, iG, oM, iH, oN, iI, oO, iJ, oP int32
	var iK, oQ, iL, oR, iM, oS, iN, oT, iO, oU, iP, oV, cQ, bp, cR, A int32
	var iQ, cS, oW, S, H, oX, B, iR, oY, oZ, iS, o0, o1, iT, o2, o3 int32
	var iU, o4, o5, iV, o6, o7, iW, o8, o9, iX, iY, pa, pb, iZ, i0, cT int32
	var T, U, bq, pc, pd, cU, pe, i1, pf, cV, pg, ph, cW, pi, pj, cX int32
	var pk, pl, cY, pm, pn, cZ, po, pp, V, i2, pq, pr, ps, i3, pt, i4 int32
	var i5, i6, aR, pu, c0, br, i7, pv, pw, i8, ax, i9, ja, bs, px, py int32
	var I, jb, pz, pA, ay, pB, bt, pC, jc, jd, je, pD, jf, pE, pF, jg int32
	var jh, pG, ji, c1, bu, jj, jk, pH, jl, pI, pJ, jm, pK, c2, pL, jn int32
	var az, pM, jo, pN, jp, pO, jq, pP, jr, js, pQ, pR, pS, pT, pU, pV int32
	var J, d, jt, ju, jv, pW, pX, jw, pY, pZ, jx, jy, p0, p1, p2, p3 int32
	var jz, jA, jB, C, p4, p5, p6, p7, p8, p9, jC, qa, jD, bv int32
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c3 = jE - 5
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(c3) < uint32(c4) {
		goto H
	}
	c5 = c4
I:
	jF = *(*int32)(unsafe.Add(a, uint32(l0)))
	c6 = *(*int32)(unsafe.Add(a, uint32(jF)+4))
J:
	aS = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	c8 = int32(uint32(jG+42) >> 3)
	if uint32(c7) < uint32(c8) {
		ao = ad
		aH = aS
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	da = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bw = c9 - da
	jH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aT = bw + jH
	db = c7 - c8
	if uint32(aT) < uint32(db) {
		goto K
	}
	aU = db
L:
	if 65535 <= uint32(aU) {
		goto M
	}
	w = aU
N:
	if uint32(w) < uint32(c5) {
		goto O
	}
P:
	dc = 0
	aV = base.B2i32(l1 == 4) & base.B2i32(aT == w)
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	if 14 <= aW {
		goto Q
	}
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))))
	dj = int32(int64(jM) | int64(aV<<(uint(aW)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = uint16(dj)
	bx = dj
	aX = aW + 3
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66]))) = aX
	if 9 <= aX {
		goto S
	}
	if aX <= 0 {
		goto j
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dn + 1
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(dn+jQ))) = uint8(bx)
j:
	by = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = uint16(by)
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66]))) = by
	do = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = do + ae
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68]))) = (jR-ae)&7 + ae
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(do+jS))) = uint8(dc)
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dp + ae
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(dp+jT))) = uint8(by)
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dq + ae
	jU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jV = 65535
	*(*uint8)(unsafe.Add(a, uint32(dq+jU))) = uint8(jV)
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dr + ae
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jX = 255
	*(*uint8)(unsafe.Add(a, uint32(dr+jW))) = uint8(jX)
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jY + dc
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*uint8)(unsafe.Add(a, uint32(jZ+j0-4))) = uint8(w)
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ds = 8
	j3 = int32(uint32(w) >> (uint(ds) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j1+j2-3))) = uint8(j3)
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dt = w ^ -1
	*(*uint8)(unsafe.Add(a, uint32(j4+j5-2))) = uint8(dt)
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j8 = int32(uint32(dt) >> (uint(ds) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j6+j7-1))) = uint8(j8)
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(D)+28))
	du = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if du == 16 {
		goto T
	}
	if du < 8 {
		goto U
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dz + 1
	kd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(dz+kd))) = uint8(ke)
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = uint16(kf)
	kg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	dA = kg - 8
V:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = dA
U:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if uint32(dB) < uint32(dC) {
		goto W
	}
	x = dC
X:
	if x == 0 {
		goto k
	}
	if x != 0 {
		goto Y
	}
Z:
	kj = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = kj + x
	kk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = kk + x
	kl = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = kl + x
	km = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = km - x
	dD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dD - x
	if dD != x {
		goto k
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = kn
k:
	if c9 != da {
		goto aa
	}
	W = w
ab:
	if W != 0 {
		goto ac
	}
ad:
	if aV == 0 {
		goto J
	}
	mR = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = mR
	aH = 0
c:
	gg = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if gg == c6 {
		goto ae
	}
	Q = c6 - gg
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(ap) <= uint32(Q) {
		goto af
	}
	mV = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(Q) < uint32(mV-cf) {
		ch = cf
		goto l
	}
	cg = cf - ap
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cg
	if cg != 0 {
		goto ag
	}
ah:
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70])))
	if uint32(gi) <= 1 {
		goto ai
	}
aj:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71])))
	if uint32(mW) <= uint32(bb) {
		ch = bb
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71]))) = bb
	ch = bb
l:
	if Q != 0 {
		goto ak
	}
al:
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	gj = m0 + Q
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = gj
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71])))
	gl = m1 - gk
	if uint32(Q) < uint32(gl) {
		goto am
	}
	gm = gl
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71]))) = gm + gk
	ci = gj
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ci
	R = ci
ap:
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[72])))
	if uint32(m2) < uint32(R) {
		goto aq
	}
ar:
	if aH != 0 {
		goto as
	}
	jD = 3
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68]))) = 8
	bv = jD
f:
	return bv
H:
	c5 = c3
	goto I
K:
	aU = aT
	goto L
M:
	w = 65535
	goto N
O:
	if base.B2i32(l1 != 4)&base.B2i32(aU == 0) != 0 {
		ao = ad
		aH = aS
		goto c
	}
	if aT != w {
		ao = ad
		aH = aS
		goto c
	}
	if l1 == 0 {
		ao = ad
		aH = aS
		goto c
	}
	goto P
Q:
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))))
	dd = int32(int64(jI) | int64(aV<<(uint(aW)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = uint16(dd)
	de = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	df = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = de + df
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(de+jJ))) = uint8(dd)
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dg + df
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(dg+jK))) = uint8(jL)
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	di = int32(uint32(aV&65535) >> (uint(16-dh) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = uint16(di)
	bx = di
	aX = dh - 13
	goto R
S:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dk + dl
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(dk+jN))) = uint8(bx)
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dm + dl
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(dm+jO))) = uint8(jP)
	goto j
T:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dv + dw
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(dv+j9))) = uint8(ka)
	dx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dx + dw
	kb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(dx+kb))) = uint8(kc)
	dy = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = uint16(dy)
	dA = dy
	goto V
W:
	x = dB
	goto X
Y:
	kh = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, kh, ki, x)
	goto Z
aa:
	if uint32(bw) < uint32(w) {
		goto au
	}
	K = w
av:
	if K != 0 {
		goto aw
	}
ax:
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ks + K
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	kt = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = kt + K
	ku = *(*int32)(unsafe.Add(a, uint32(af)+16))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = ku - K
	kv = *(*int32)(unsafe.Add(a, uint32(af)+20))
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = kv + K
	W = w - K
	goto ab
au:
	K = bw
	goto av
aw:
	ko = *(*int32)(unsafe.Add(a, uint32(l0)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+12))
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	base.MemoryCopy(m, kp, kq+kr, K)
	goto ax
ac:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aY != 0 {
		goto ay
	}
	an = u
	gf = f
az:
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = W + gf
	mP = *(*int32)(unsafe.Add(a, uint32(an)+16))
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = mP - W
	mQ = *(*int32)(unsafe.Add(a, uint32(an)+20))
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = mQ + W
	goto ad
ay:
	if uint32(aY) < uint32(W) {
		goto aA
	}
	e = W
aB:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aY - e
	if e != 0 {
		goto aC
	}
aD:
	kx = *(*int32)(unsafe.Add(a, uint32(u)+28))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+24))
	switch ky - 1 {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
m:
	mM = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = mM + e
	mN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = mN + e
	ge = *(*int32)(unsafe.Add(a, uint32(l0)))
	mO = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	an = ge
	gf = mO
	goto az
aA:
	e = aY
	goto aB
aC:
	kw = *(*int32)(unsafe.Add(a, uint32(u)))
	base.MemoryCopy(m, f, kw, e)
	goto aD
aF:
	lj = *(*int32)(unsafe.Add(a, uint32(u)+48))
	E = 0
	if f == E {
		goto aG
	}
	a3 = lj ^ -1
	if 23 <= uint32(e) {
		goto aH
	}
	b4 = f
	a9 = e
	b5 = a3
aI:
	if 8 <= uint32(a9) {
		goto aJ
	}
	N = b4
	O = a9
	ba = b5
aK:
	if O == 0 {
		P = ba
		goto a
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	mz = *(*int32)(unsafe.Add(a, uint32((my^ba)&255<<2)+uint32(_consts[61])))
	b8 = mz ^ int32(uint32(ba)>>8)
	if O == 1 {
		P = b8
		goto a
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	gc = 2
	mB = *(*int32)(unsafe.Add(a, uint32((mA^b8)&255<<(uint(gc)%32))+uint32(_consts[61])))
	b9 = mB ^ int32(uint32(b8)>>8)
	if O == gc {
		P = b9
		goto a
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	mD = *(*int32)(unsafe.Add(a, uint32((mC^b9)&255<<2)+uint32(_consts[61])))
	ca = mD ^ int32(uint32(b9)>>8)
	if O == 3 {
		P = ca
		goto a
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(N)+3)))
	mF = *(*int32)(unsafe.Add(a, uint32((mE^ca)&255<<2)+uint32(_consts[61])))
	cb = mF ^ int32(uint32(ca)>>8)
	if O == 4 {
		P = cb
		goto a
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	mH = *(*int32)(unsafe.Add(a, uint32((mG^cb)&255<<2)+uint32(_consts[61])))
	cc = mH ^ int32(uint32(cb)>>8)
	if O == 5 {
		P = cc
		goto a
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(N)+5)))
	mJ = *(*int32)(unsafe.Add(a, uint32((mI^cc)&255<<2)+uint32(_consts[61])))
	cd = mJ ^ int32(uint32(cc)>>8)
	if O == 6 {
		P = cd
		goto a
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(N)+6)))
	mL = *(*int32)(unsafe.Add(a, uint32((mK^cd)&255<<2)+uint32(_consts[61])))
	P = mL ^ int32(uint32(cd)>>8)
a:
	gd = P ^ -1
aL:
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = gd
	goto m
aE:
	dE = *(*int32)(unsafe.Add(a, uint32(u)+48))
	ag = dE & 65535
	ah = int32(uint32(dE) >> 16)
	if e == 1 {
		goto aM
	}
	if f != 0 {
		goto aN
	}
	fe = 1
aO:
	bY = fe
n:
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bY
	goto m
aM:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bz = ag + kz
	if 65520 < uint32(bz) {
		goto aP
	}
	bA = bz
aQ:
	dF = bA + ah
	dG = dF << 16
	if 65520 < uint32(dF) {
		goto aR
	}
	dH = dG
aS:
	bY = dH | bA
	goto n
aP:
	bA = bz - 65521
	goto aQ
aR:
	dH = dG + 983040
	goto aS
aN:
	if 16 <= uint32(e) {
		goto aT
	}
	if e == 0 {
		aB = ag
		bP = ah
		goto o
	}
	ew = e & 3
	if ew == 0 {
		goto aU
	}
	ex = e
	bJ = f
	ey = ag
	ez = ah
	eA = ew
aV:
	bK = 1
	eB = bJ + bK
	eC = ex - bK
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	bL = ey + k6
	eD = bL + ez
	eE = eA - bK
	if eE != 0 {
		ex = eC
		bJ = eB
		ey = bL
		ez = eD
		eA = eE
		goto aV
	}
	eF = eC
	eG = eB
	bM = bL
	bN = eD
aW:
	if uint32(e) < 4 {
		aB = bM
		bP = bN
		goto o
	}
	eH = eF
	aj = eG
	eI = bM
	eJ = bN
aX:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	eK = eI + k7
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
	eL = eK + k8
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+2))))
	eM = eL + k9
	la = int32(*(*uint8)(unsafe.Add(a, uint32(aj+3))))
	bO = eM + la
	eN = bO + (eM + (eL + (eJ + eK)))
	eO = 4
	eP = eH - eO
	if eP != 0 {
		eH = eP
		aj = aj + eO
		eI = bO
		eJ = eN
		goto aX
	}
	aB = bO
	bP = eN
o:
	eQ = 65521
	lb = base.I32_rem_u_s(bP, eQ)
	if 65520 < uint32(aB) {
		goto aY
	}
	eR = aB
aZ:
	bY = lb<<16 | eR
	goto n
p:
	fe = fd<<16 | fc
	goto aO
g:
	fb = 65521
	lh = base.I32_rem_u_s(bX, fb)
	li = base.I32_rem_u_s(bW, fb)
	fc = li
	fd = lh
	goto p
q:
	if uint32(aA) < 4 {
		bW = bT
		bX = bU
		goto g
	}
	e2 = e0
	ak = e1
	e3 = bT
	e4 = bU
a0:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	e5 = e3 + ld
	le = int32(*(*uint8)(unsafe.Add(a, uint32(ak+1))))
	e6 = e5 + le
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(ak+2))))
	e7 = e6 + lf
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(ak+3))))
	bV = e7 + lg
	e8 = bV + (e7 + (e6 + (e4 + e5)))
	e9 = 4
	fa = e2 - e9
	if fa != 0 {
		e2 = fa
		ak = ak + e9
		e3 = bV
		e4 = e8
		goto a0
	}
	bW = bV
	bX = e8
	goto g
a1:
	eS = aA
	bQ = bG
	eT = bH
	eU = bI
	eV = ev
a2:
	bR = 1
	eW = bQ + bR
	eX = eS - bR
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	bS = eT + lc
	eY = bS + eU
	eZ = eV - bR
	if eZ != 0 {
		eS = eX
		bQ = eW
		eT = bS
		eU = eY
		eV = eZ
		goto a2
	}
	e0 = eX
	e1 = eW
	bT = bS
	bU = eY
	goto q
aT:
	if 5552 <= uint32(e) {
		goto a3
	}
	d6 = f
	d7 = e
	d8 = ag
	d9 = ah
a4:
	o = d6
	ea = d7
	eb = d8
	ec = d9
a5:
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ed = eb + kQ
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	ee = ed + kR
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	ef = ee + kS
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	eg = ef + kT
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(o+4))))
	eh = eg + kU
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	ei = eh + kV
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(o+6))))
	ej = ei + kW
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	ek = ej + kX
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	el = ek + kY
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	em = el + kZ
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(o+10))))
	en = em + k0
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(o+11))))
	eo = en + k1
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(o+12))))
	ep = eo + k2
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(o+13))))
	eq = ep + k3
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(o+14))))
	er = eq + k4
	es = 15
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+es))))
	a1 = er + k5
	bF = ed + ec + ee + ef + eg + eh + ei + ej + ek + el + em + en + eo + ep + eq + er + a1
	et = 16
	eu = o + et
	a2 = ea - et
	if uint32(es) < uint32(a2) {
		o = eu
		ea = a2
		eb = a1
		ec = bF
		goto a5
	}
	if a2 == 0 {
		bW = a1
		bX = bF
		goto g
	}
	bG = eu
	aA = a2
	bH = a1
	bI = bF
a6:
	ev = aA & 3
	if ev != 0 {
		goto a1
	}
	e0 = aA
	e1 = bG
	bT = bH
	bU = bI
	goto q
a3:
	bB = f
	dI = e
	dJ = ag
	dK = ah
a7:
	dL = dJ
	dM = dK
	bC = 0
a8:
	q = bB + bC
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	dN = dL + kA
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	dO = dN + kB
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	dP = dO + kC
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	dQ = dP + kD
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(q+4))))
	dR = dQ + kE
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	dS = dR + kF
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(q+6))))
	dT = dS + kG
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(q+7))))
	dU = dT + kH
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	dV = dU + kI
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(q+9))))
	dW = dV + kJ
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(q+10))))
	dX = dW + kK
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(q+11))))
	dY = dX + kL
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(q+12))))
	dZ = dY + kM
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(q+13))))
	d0 = dZ + kN
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(q+14))))
	d1 = d0 + kO
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(q+15))))
	bD = d1 + kP
	d2 = dN + dM + dO + dP + dQ + dR + dS + dT + dU + dV + dW + dX + dY + dZ + d0 + d1 + bD
	d3 = bC + 16
	if d3 != 5552 {
		dL = bD
		dM = d2
		bC = d3
		goto a8
	}
	d4 = 65521
	aZ = base.I32_rem_u_s(d2, d4)
	a0 = base.I32_rem_u_s(bD, d4)
	d5 = 5552
	bE = bB + d5
	ai = dI - d5
	if 5551 < uint32(ai) {
		bB = bE
		dI = ai
		dJ = a0
		dK = aZ
		goto a7
	}
	if ai == 0 {
		fc = a0
		fd = aZ
		goto p
	}
	if uint32(ai) < 16 {
		bG = bE
		aA = ai
		bH = a0
		bI = aZ
		goto a6
	}
	d6 = bE
	d7 = ai
	d8 = a0
	d9 = aZ
	goto a4
aU:
	eF = e
	eG = f
	bM = ag
	bN = ah
	goto aW
aY:
	eR = aB - eQ
	goto aZ
aG:
	gd = 0
	goto aL
aH:
	if f&3 == 0 {
		X = f
		al = e
		am = a3
		goto d
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ll = *(*int32)(unsafe.Add(a, uint32((lk^a3)&255<<2)+uint32(_consts[61])))
	bZ = ll ^ int32(uint32(a3)>>8)
	ff = 1
	fg = f + ff
	fh = e - ff
	if fh == 0 {
		goto r
	}
	if fg&3 == 0 {
		goto r
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	b0 = 2
	ln = *(*int32)(unsafe.Add(a, uint32((lm^bZ)&255<<(uint(b0)%32))+uint32(_consts[61])))
	b1 = ln ^ int32(uint32(bZ)>>8)
	fi = f + b0
	fj = e - b0
	if fj == 0 {
		goto s
	}
	if fi&3 == 0 {
		goto s
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	lp = *(*int32)(unsafe.Add(a, uint32((lo^b1)&255<<2)+uint32(_consts[61])))
	b2 = lp ^ int32(uint32(b1)>>8)
	fk = 3
	fl = f + fk
	fm = e - fk
	if fm == 0 {
		goto t
	}
	if fl&3 == 0 {
		goto t
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	lr = *(*int32)(unsafe.Add(a, uint32((lq^b2)&255<<2)+uint32(_consts[61])))
	fn = 4
	X = f + fn
	al = e - fn
	am = lr ^ int32(uint32(b2)>>8)
d:
	b3 = base.I32_div_u_s(al, int32(20))
	fo = b3 - 1
	if fo == 0 {
		goto a9
	}
	fp = am
	Y = X
	fq = E
	fr = E
	fs = E
	ft = E
	fu = fo
ba:
	ls = *(*int32)(unsafe.Add(a, uint32(Y)))
	a4 = ls ^ fp
	aC = 22
	s = 1020
	lt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(aC)%32))&s)+uint32(_consts[62])))
	aD = 14
	lu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(aD)%32))&s)+uint32(_consts[63])))
	aE = 6
	lv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(aE)%32))&s)+uint32(_consts[64])))
	aF = 255
	aG = 2
	lw = *(*int32)(unsafe.Add(a, uint32(a4&aF<<(uint(aG)%32))+uint32(_consts[65])))
	fv = lt ^ (lu ^ (lv ^ lw))
	lx = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	a5 = lx ^ ft
	ly = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(aC)%32))&s)+uint32(_consts[62])))
	lz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(aD)%32))&s)+uint32(_consts[63])))
	lA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(aE)%32))&s)+uint32(_consts[64])))
	lB = *(*int32)(unsafe.Add(a, uint32(a5&aF<<(uint(aG)%32))+uint32(_consts[65])))
	fw = ly ^ (lz ^ (lA ^ lB))
	lC = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	a6 = lC ^ fs
	lD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(aC)%32))&s)+uint32(_consts[62])))
	lE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(aD)%32))&s)+uint32(_consts[63])))
	lF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(aE)%32))&s)+uint32(_consts[64])))
	lG = *(*int32)(unsafe.Add(a, uint32(a6&aF<<(uint(aG)%32))+uint32(_consts[65])))
	fx = lD ^ (lE ^ (lF ^ lG))
	lH = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	a7 = lH ^ fq
	lI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(aC)%32))&s)+uint32(_consts[62])))
	lJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(aD)%32))&s)+uint32(_consts[63])))
	lK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(aE)%32))&s)+uint32(_consts[64])))
	lL = *(*int32)(unsafe.Add(a, uint32(a7&aF<<(uint(aG)%32))+uint32(_consts[65])))
	fy = lI ^ (lJ ^ (lK ^ lL))
	lM = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	a8 = lM ^ fr
	lN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(aC)%32))&s)+uint32(_consts[62])))
	lO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(aD)%32))&s)+uint32(_consts[63])))
	lP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(aE)%32))&s)+uint32(_consts[64])))
	lQ = *(*int32)(unsafe.Add(a, uint32(a8&aF<<(uint(aG)%32))+uint32(_consts[65])))
	fz = lN ^ (lO ^ (lP ^ lQ))
	fA = fu - 1
	if fA != 0 {
		fp = fv
		Y = Y + 20
		fq = fy
		fr = fz
		fs = fx
		ft = fw
		fu = fA
		goto ba
	}
	fB = 20
	Z = X + b3*fB - fB
	fC = fv
	fD = fy
	fE = fz
	fF = fx
	fG = fw
bb:
	lR = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	lS = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	lT = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(Z)))
	fH = lV ^ fC
	g = 8
	h = 255
	i = 2
	lW = *(*int32)(unsafe.Add(a, uint32(fH&h<<(uint(i)%32))+uint32(_consts[61])))
	fI = int32(uint32(fH)>>(uint(g)%32)) ^ lW
	lX = *(*int32)(unsafe.Add(a, uint32(fI&h<<(uint(i)%32))+uint32(_consts[61])))
	fJ = int32(uint32(fI)>>(uint(g)%32)) ^ lX
	lY = *(*int32)(unsafe.Add(a, uint32(fJ&h<<(uint(i)%32))+uint32(_consts[61])))
	fK = int32(uint32(fJ)>>(uint(g)%32)) ^ lY
	lZ = *(*int32)(unsafe.Add(a, uint32(fK&h<<(uint(i)%32))+uint32(_consts[61])))
	fL = lU ^ (lZ ^ fE) ^ int32(uint32(fK)>>(uint(g)%32))
	l2 = *(*int32)(unsafe.Add(a, uint32(fL&h<<(uint(i)%32))+uint32(_consts[61])))
	fM = int32(uint32(fL)>>(uint(g)%32)) ^ l2
	l3 = *(*int32)(unsafe.Add(a, uint32(fM&h<<(uint(i)%32))+uint32(_consts[61])))
	fN = int32(uint32(fM)>>(uint(g)%32)) ^ l3
	l4 = *(*int32)(unsafe.Add(a, uint32(fN&h<<(uint(i)%32))+uint32(_consts[61])))
	fO = int32(uint32(fN)>>(uint(g)%32)) ^ l4
	l5 = *(*int32)(unsafe.Add(a, uint32(fO&h<<(uint(i)%32))+uint32(_consts[61])))
	fP = lT ^ (l5 ^ fD) ^ int32(uint32(fO)>>(uint(g)%32))
	l6 = *(*int32)(unsafe.Add(a, uint32(fP&h<<(uint(i)%32))+uint32(_consts[61])))
	fQ = int32(uint32(fP)>>(uint(g)%32)) ^ l6
	l7 = *(*int32)(unsafe.Add(a, uint32(fQ&h<<(uint(i)%32))+uint32(_consts[61])))
	fR = int32(uint32(fQ)>>(uint(g)%32)) ^ l7
	l8 = *(*int32)(unsafe.Add(a, uint32(fR&h<<(uint(i)%32))+uint32(_consts[61])))
	fS = int32(uint32(fR)>>(uint(g)%32)) ^ l8
	l9 = *(*int32)(unsafe.Add(a, uint32(fS&h<<(uint(i)%32))+uint32(_consts[61])))
	fT = lS ^ (l9 ^ fF) ^ int32(uint32(fS)>>(uint(g)%32))
	ma = *(*int32)(unsafe.Add(a, uint32(fT&h<<(uint(i)%32))+uint32(_consts[61])))
	fU = int32(uint32(fT)>>(uint(g)%32)) ^ ma
	mb = *(*int32)(unsafe.Add(a, uint32(fU&h<<(uint(i)%32))+uint32(_consts[61])))
	fV = int32(uint32(fU)>>(uint(g)%32)) ^ mb
	mc = *(*int32)(unsafe.Add(a, uint32(fV&h<<(uint(i)%32))+uint32(_consts[61])))
	fW = int32(uint32(fV)>>(uint(g)%32)) ^ mc
	md = *(*int32)(unsafe.Add(a, uint32(fW&h<<(uint(i)%32))+uint32(_consts[61])))
	fX = lR ^ (md ^ fG) ^ int32(uint32(fW)>>(uint(g)%32))
	me = *(*int32)(unsafe.Add(a, uint32(fX&h<<(uint(i)%32))+uint32(_consts[61])))
	fY = int32(uint32(fX)>>(uint(g)%32)) ^ me
	mf = *(*int32)(unsafe.Add(a, uint32(fY&h<<(uint(i)%32))+uint32(_consts[61])))
	fZ = int32(uint32(fY)>>(uint(g)%32)) ^ mf
	mg = *(*int32)(unsafe.Add(a, uint32(fZ&h<<(uint(i)%32))+uint32(_consts[61])))
	f0 = int32(uint32(fZ)>>(uint(g)%32)) ^ mg
	mh = *(*int32)(unsafe.Add(a, uint32(f0&h<<(uint(i)%32))+uint32(_consts[61])))
	b4 = Z + 20
	a9 = al + b3*-20
	b5 = int32(uint32(f0)>>(uint(g)%32)) ^ mh
	goto aI
r:
	X = fg
	al = fh
	am = bZ
	goto d
s:
	X = fi
	al = fj
	am = b1
	goto d
t:
	X = fl
	al = fm
	am = b2
	goto d
a9:
	Z = X
	fC = am
	fD = E
	fE = E
	fF = E
	fG = E
	goto bb
aJ:
	y = b4
	f1 = a9
	b6 = b5
bc:
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	L = 255
	F = 2
	mj = *(*int32)(unsafe.Add(a, uint32((mi^b6)&L<<(uint(F)%32))+uint32(_consts[61])))
	z = 8
	f2 = mj ^ int32(uint32(b6)>>(uint(z)%32))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	ml = *(*int32)(unsafe.Add(a, uint32((mk^f2)&L<<(uint(F)%32))+uint32(_consts[61])))
	f3 = int32(uint32(f2)>>(uint(z)%32)) ^ ml
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(y+F))))
	mn = *(*int32)(unsafe.Add(a, uint32((mm^f3)&L<<(uint(F)%32))+uint32(_consts[61])))
	f4 = int32(uint32(f3)>>(uint(z)%32)) ^ mn
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	mp = *(*int32)(unsafe.Add(a, uint32((mo^f4)&L<<(uint(F)%32))+uint32(_consts[61])))
	f5 = int32(uint32(f4)>>(uint(z)%32)) ^ mp
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(y+4))))
	mr = *(*int32)(unsafe.Add(a, uint32((mq^f5)&L<<(uint(F)%32))+uint32(_consts[61])))
	f6 = int32(uint32(f5)>>(uint(z)%32)) ^ mr
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	mt = *(*int32)(unsafe.Add(a, uint32((ms^f6)&L<<(uint(F)%32))+uint32(_consts[61])))
	f7 = int32(uint32(f6)>>(uint(z)%32)) ^ mt
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(y+6))))
	mv = *(*int32)(unsafe.Add(a, uint32((mu^f7)&L<<(uint(F)%32))+uint32(_consts[61])))
	f8 = int32(uint32(f7)>>(uint(z)%32)) ^ mv
	f9 = 7
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(y+f9))))
	mx = *(*int32)(unsafe.Add(a, uint32((mw^f8)&L<<(uint(F)%32))+uint32(_consts[61])))
	ga = int32(uint32(f8)>>(uint(z)%32)) ^ mx
	gb = y + z
	b7 = f1 - z
	if uint32(f9) < uint32(b7) {
		y = gb
		f1 = b7
		b6 = ga
		goto bc
	}
	N = gb
	O = b7
	ba = ga
	goto aK
ae:
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	R = mS
	goto ap
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = 2
	if ap != 0 {
		goto bd
	}
be:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71]))) = ce
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ce
	ci = ce
	goto ao
bd:
	mT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	mU = *(*int32)(unsafe.Add(a, uint32(ao)))
	base.MemoryCopy(m, mT, mU-ap, ap)
	goto be
ag:
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, gh, ap+gh, cg)
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = gi + 1
	goto aj
ak:
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	mY = *(*int32)(unsafe.Add(a, uint32(l0)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	base.MemoryCopy(m, mX+ch, mZ-Q, Q)
	goto al
am:
	gm = Q
	goto an
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[72]))) = R
	goto ar
bf:
	return 0
as:
	switch l1 {
	case 0, 4:
		goto u
	default:
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+4))
	if m4 != 0 {
		goto u
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if R == m5 {
		return 1
	}
u:
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bc = m6 - R
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+4))
	if uint32(m8) <= uint32(bc) {
		aI = bc
		aJ = R
		goto h
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if gn < bd {
		aI = bc
		aJ = R
		goto h
	}
	cj = R - bd
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cj
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = gn - bd
	if cj != 0 {
		goto bg
	}
bh:
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70])))
	if uint32(gq) <= 1 {
		goto bi
	}
bj:
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	gr = m9 + bc
	be = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	na = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71])))
	if uint32(na) <= uint32(be) {
		aI = gr
		aJ = be
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71]))) = be
	aI = gr
	aJ = be
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(aI) < uint32(ck) {
		goto bk
	}
	b = ck
bl:
	if b != 0 {
		goto bm
	}
	aR = aJ
bn:
	pu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[72])))
	if uint32(pu) < uint32(aR) {
		goto bo
	}
bp:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	br = aR - c0
	i7 = 65535
	pv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	pw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	i8 = pv - int32(uint32(pw+42)>>3)
	if uint32(i7) <= uint32(i8) {
		goto bq
	}
	ax = i8
br:
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(ax) < uint32(i9) {
		goto bs
	}
	ja = i9
bt:
	if uint32(br) < uint32(ja) {
		goto bu
	}
bv:
	if uint32(br) < uint32(ax) {
		goto bw
	}
	I = ax
bx:
	jb = 0
	if l1 != 4 {
		ay = jb
		goto v
	}
	pz = *(*int32)(unsafe.Add(a, uint32(l0)))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+4))
	if pA != 0 {
		ay = jb
		goto v
	}
	ay = base.B2i32(uint32(br) <= uint32(ax))
v:
	pB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	if 14 <= bt {
		goto by
	}
	pG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))))
	ji = int32(int64(pG) | int64(ay<<(uint(bt)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = uint16(ji)
	c1 = ji
	bu = bt + 3
bz:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66]))) = bu
	if 9 <= bu {
		goto bA
	}
	if bu <= 0 {
		goto w
	}
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jm + 1
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(jm+pK))) = uint8(c1)
w:
	c2 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = uint16(c2)
	pL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66]))) = c2
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jn + az
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68]))) = (pL-az)&7 + az
	pM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(jn+pM))) = uint8(I)
	jo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jo + az
	pN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jp = 8
	pO = int32(uint32(I) >> (uint(jp) % 32))
	*(*uint8)(unsafe.Add(a, uint32(jo+pN))) = uint8(pO)
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jq + az
	pP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jr = I ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(jq+pP))) = uint8(jr)
	js = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = js + az
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	pR = int32(uint32(jr) >> (uint(jp) % 32))
	*(*uint8)(unsafe.Add(a, uint32(js+pQ))) = uint8(pR)
	if I == c2 {
		goto x
	}
	if I == 0 {
		goto x
	}
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	pT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, pS+pT, pB+c0, I)
x:
	pU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pU + I
	pV = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = pV + I
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(J)+28))
	jt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	if jt == 16 {
		goto bB
	}
	if jt < 8 {
		goto bC
	}
	jy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = jy + 1
	p0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(jy+p0))) = uint8(p1)
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = uint16(p2)
	p3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	jz = p3 - 8
bD:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = jz
bC:
	jA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	jB = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if uint32(jA) < uint32(jB) {
		goto bE
	}
	C = jB
bF:
	if C == 0 {
		goto y
	}
	if C != 0 {
		goto bG
	}
bH:
	p6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = p6 + C
	p7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p7 + C
	p8 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = p8 + C
	p9 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p9 - C
	jC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = jC - C
	if C != jC {
		goto y
	}
	qa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = qa
y:
	if ay == 0 {
		goto bf
	}
	jD = 2
	goto at
bg:
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, gp, bd+gp, cj)
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = gq + 1
	goto bj
bk:
	b = aI
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ck - b
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = nb + aJ
	if b != 0 {
		goto bI
	}
bJ:
	nd = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+24))
	switch ne - 1 {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
	}
z:
	pq = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = pq + b
	pr = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = pr + b
	ps = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	i3 = ps + b
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = i3
	pt = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71])))
	i5 = pt - i4
	if uint32(b) < uint32(i5) {
		goto bM
	}
	i6 = i5
bN:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71]))) = i6 + i4
	aR = i3
	goto bn
bI:
	nc = *(*int32)(unsafe.Add(a, uint32(v)))
	base.MemoryCopy(m, n, nc, b)
	goto bJ
bL:
	nZ = *(*int32)(unsafe.Add(a, uint32(v)+48))
	G = 0
	if n == G {
		goto bO
	}
	bj = nZ ^ -1
	if 23 <= uint32(b) {
		goto bP
	}
	cQ = n
	bp = b
	cR = bj
bQ:
	if 8 <= uint32(bp) {
		goto bR
	}
	T = cQ
	U = bp
	bq = cR
bS:
	if U == 0 {
		V = bq
		goto b
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	pd = *(*int32)(unsafe.Add(a, uint32((pc^bq)&255<<2)+uint32(_consts[61])))
	cU = pd ^ int32(uint32(bq)>>8)
	if U == 1 {
		V = cU
		goto b
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	i1 = 2
	pf = *(*int32)(unsafe.Add(a, uint32((pe^cU)&255<<(uint(i1)%32))+uint32(_consts[61])))
	cV = pf ^ int32(uint32(cU)>>8)
	if U == i1 {
		V = cV
		goto b
	}
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	ph = *(*int32)(unsafe.Add(a, uint32((pg^cV)&255<<2)+uint32(_consts[61])))
	cW = ph ^ int32(uint32(cV)>>8)
	if U == 3 {
		V = cW
		goto b
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3)))
	pj = *(*int32)(unsafe.Add(a, uint32((pi^cW)&255<<2)+uint32(_consts[61])))
	cX = pj ^ int32(uint32(cW)>>8)
	if U == 4 {
		V = cX
		goto b
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	pl = *(*int32)(unsafe.Add(a, uint32((pk^cX)&255<<2)+uint32(_consts[61])))
	cY = pl ^ int32(uint32(cX)>>8)
	if U == 5 {
		V = cY
		goto b
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(T)+5)))
	pn = *(*int32)(unsafe.Add(a, uint32((pm^cY)&255<<2)+uint32(_consts[61])))
	cZ = pn ^ int32(uint32(cY)>>8)
	if U == 6 {
		V = cZ
		goto b
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(T)+6)))
	pp = *(*int32)(unsafe.Add(a, uint32((po^cZ)&255<<2)+uint32(_consts[61])))
	V = pp ^ int32(uint32(cZ)>>8)
b:
	i2 = V ^ -1
bT:
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = i2
	goto z
bK:
	gs = *(*int32)(unsafe.Add(a, uint32(v)+48))
	aq = gs & 65535
	ar = int32(uint32(gs) >> 16)
	if b == 1 {
		goto bU
	}
	if n != 0 {
		goto bV
	}
	h2 = 1
bW:
	cK = h2
A:
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = cK
	goto z
bU:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	cl = aq + nf
	if 65520 < uint32(cl) {
		goto bX
	}
	cm = cl
bY:
	gt = cm + ar
	gu = gt << 16
	if 65520 < uint32(gt) {
		goto bZ
	}
	gv = gu
b0:
	cK = gv | cm
	goto A
bX:
	cm = cl - 65521
	goto bY
bZ:
	gv = gu + 983040
	goto b0
bV:
	if 16 <= uint32(b) {
		goto b1
	}
	if b == 0 {
		aL = aq
		cB = ar
		goto B
	}
	hk = b & 3
	if hk == 0 {
		goto b2
	}
	hl = b
	cv = n
	hm = aq
	hn = ar
	ho = hk
b3:
	cw = 1
	hp = cv + cw
	hq = hl - cw
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	cx = hm + nM
	hr = cx + hn
	hs = ho - cw
	if hs != 0 {
		hl = hq
		cv = hp
		hm = cx
		hn = hr
		ho = hs
		goto b3
	}
	ht = hq
	hu = hp
	cy = cx
	cz = hr
b4:
	if uint32(b) < 4 {
		aL = cy
		cB = cz
		goto B
	}
	hv = ht
	at = hu
	hw = cy
	hx = cz
b5:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	hy = hw + nN
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	hz = hy + nO
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(at+2))))
	hA = hz + nP
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(at+3))))
	cA = hA + nQ
	hB = cA + (hA + (hz + (hx + hy)))
	hC = 4
	hD = hv - hC
	if hD != 0 {
		hv = hD
		at = at + hC
		hw = cA
		hx = hB
		goto b5
	}
	aL = cA
	cB = hB
B:
	hE = 65521
	nR = base.I32_rem_u_s(cB, hE)
	if 65520 < uint32(aL) {
		goto b6
	}
	hF = aL
b7:
	cK = nR<<16 | hF
	goto A
C:
	h2 = h1<<16 | h0
	goto bW
i:
	hZ = 65521
	nX = base.I32_rem_u_s(cJ, hZ)
	nY = base.I32_rem_u_s(cI, hZ)
	h0 = nY
	h1 = nX
	goto C
D:
	if uint32(aK) < 4 {
		cI = cF
		cJ = cG
		goto i
	}
	hQ = hO
	au = hP
	hR = cF
	hS = cG
b8:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	hT = hR + nT
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(au+1))))
	hU = hT + nU
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(au+2))))
	hV = hU + nV
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(au+3))))
	cH = hV + nW
	hW = cH + (hV + (hU + (hS + hT)))
	hX = 4
	hY = hQ - hX
	if hY != 0 {
		hQ = hY
		au = au + hX
		hR = cH
		hS = hW
		goto b8
	}
	cI = cH
	cJ = hW
	goto i
b9:
	hG = aK
	cC = cs
	hH = ct
	hI = cu
	hJ = hj
ca:
	cD = 1
	hK = cC + cD
	hL = hG - cD
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	cE = hH + nS
	hM = cE + hI
	hN = hJ - cD
	if hN != 0 {
		hG = hL
		cC = hK
		hH = cE
		hI = hM
		hJ = hN
		goto ca
	}
	hO = hL
	hP = hK
	cF = cE
	cG = hM
	goto D
b1:
	if 5552 <= uint32(b) {
		goto cb
	}
	gU = n
	gV = b
	gW = aq
	gX = ar
cc:
	p = gU
	gY = gV
	gZ = gW
	g0 = gX
cd:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	g1 = gZ + nw
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	g2 = g1 + nx
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	g3 = g2 + ny
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	g4 = g3 + nz
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(p+4))))
	g5 = g4 + nA
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	g6 = g5 + nB
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(p+6))))
	g7 = g6 + nC
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	g8 = g7 + nD
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	g9 = g8 + nE
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(p+9))))
	ha = g9 + nF
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(p+10))))
	hb = ha + nG
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(p+11))))
	hc = hb + nH
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(p+12))))
	hd = hc + nI
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(p+13))))
	he = hd + nJ
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(p+14))))
	hf = he + nK
	hg = 15
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(p+hg))))
	bh = hf + nL
	cr = g1 + g0 + g2 + g3 + g4 + g5 + g6 + g7 + g8 + g9 + ha + hb + hc + hd + he + hf + bh
	hh = 16
	hi = p + hh
	bi = gY - hh
	if uint32(hg) < uint32(bi) {
		p = hi
		gY = bi
		gZ = bh
		g0 = cr
		goto cd
	}
	if bi == 0 {
		cI = bh
		cJ = cr
		goto i
	}
	cs = hi
	aK = bi
	ct = bh
	cu = cr
ce:
	hj = aK & 3
	if hj != 0 {
		goto b9
	}
	hO = aK
	hP = cs
	cF = ct
	cG = cu
	goto D
cb:
	cn = n
	gw = b
	gx = aq
	gy = ar
cf:
	gz = gx
	gA = gy
	co = 0
cg:
	r = cn + co
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	gB = gz + ng
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	gC = gB + nh
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	gD = gC + ni
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	gE = gD + nj
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(r+4))))
	gF = gE + nk
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(r+5))))
	gG = gF + nl
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(r+6))))
	gH = gG + nm
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(r+7))))
	gI = gH + nn
	no = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	gJ = gI + no
	np = int32(*(*uint8)(unsafe.Add(a, uint32(r+9))))
	gK = gJ + np
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(r+10))))
	gL = gK + nq
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(r+11))))
	gM = gL + nr
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(r+12))))
	gN = gM + ns
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(r+13))))
	gO = gN + nt
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(r+14))))
	gP = gO + nu
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(r+15))))
	cp = gP + nv
	gQ = gB + gA + gC + gD + gE + gF + gG + gH + gI + gJ + gK + gL + gM + gN + gO + gP + cp
	gR = co + 16
	if gR != 5552 {
		gz = cp
		gA = gQ
		co = gR
		goto cg
	}
	gS = 65521
	bf = base.I32_rem_u_s(gQ, gS)
	bg = base.I32_rem_u_s(cp, gS)
	gT = 5552
	cq = cn + gT
	as = gw - gT
	if 5551 < uint32(as) {
		cn = cq
		gw = as
		gx = bg
		gy = bf
		goto cf
	}
	if as == 0 {
		h0 = bg
		h1 = bf
		goto C
	}
	if uint32(as) < 16 {
		cs = cq
		aK = as
		ct = bg
		cu = bf
		goto ce
	}
	gU = cq
	gV = as
	gW = bg
	gX = bf
	goto cc
b2:
	ht = b
	hu = n
	cy = aq
	cz = ar
	goto b4
b6:
	hF = aL - hE
	goto b7
bO:
	i2 = 0
	goto bT
bP:
	if n&3 == 0 {
		aa = n
		av = b
		aw = bj
		goto e
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	n1 = *(*int32)(unsafe.Add(a, uint32((n0^bj)&255<<2)+uint32(_consts[61])))
	cL = n1 ^ int32(uint32(bj)>>8)
	h3 = 1
	h4 = n + h3
	h5 = b - h3
	if h5 == 0 {
		goto E
	}
	if h4&3 == 0 {
		goto E
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	cM = 2
	n3 = *(*int32)(unsafe.Add(a, uint32((n2^cL)&255<<(uint(cM)%32))+uint32(_consts[61])))
	cN = n3 ^ int32(uint32(cL)>>8)
	h6 = n + cM
	h7 = b - cM
	if h7 == 0 {
		goto F
	}
	if h6&3 == 0 {
		goto F
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	n5 = *(*int32)(unsafe.Add(a, uint32((n4^cN)&255<<2)+uint32(_consts[61])))
	cO = n5 ^ int32(uint32(cN)>>8)
	h8 = 3
	h9 = n + h8
	ia = b - h8
	if ia == 0 {
		goto G
	}
	if h9&3 == 0 {
		goto G
	}
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	n7 = *(*int32)(unsafe.Add(a, uint32((n6^cO)&255<<2)+uint32(_consts[61])))
	ib = 4
	aa = n + ib
	av = b - ib
	aw = n7 ^ int32(uint32(cO)>>8)
e:
	cP = base.I32_div_u_s(av, int32(20))
	ic = cP - 1
	if ic == 0 {
		goto ch
	}
	id = aw
	ab = aa
	ie = G
	ig = G
	ih = G
	ii = G
	ij = ic
ci:
	n8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	bk = n8 ^ id
	aM = 22
	t = 1020
	n9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(aM)%32))&t)+uint32(_consts[62])))
	aN = 14
	oa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(aN)%32))&t)+uint32(_consts[63])))
	aO = 6
	ob = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(aO)%32))&t)+uint32(_consts[64])))
	aP = 255
	aQ = 2
	oc = *(*int32)(unsafe.Add(a, uint32(bk&aP<<(uint(aQ)%32))+uint32(_consts[65])))
	ik = n9 ^ (oa ^ (ob ^ oc))
	od = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	bl = od ^ ii
	oe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(aM)%32))&t)+uint32(_consts[62])))
	of = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(aN)%32))&t)+uint32(_consts[63])))
	og = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(aO)%32))&t)+uint32(_consts[64])))
	oh = *(*int32)(unsafe.Add(a, uint32(bl&aP<<(uint(aQ)%32))+uint32(_consts[65])))
	il = oe ^ (of ^ (og ^ oh))
	oi = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	bm = oi ^ ih
	oj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(aM)%32))&t)+uint32(_consts[62])))
	ok = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(aN)%32))&t)+uint32(_consts[63])))
	ol = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(aO)%32))&t)+uint32(_consts[64])))
	om = *(*int32)(unsafe.Add(a, uint32(bm&aP<<(uint(aQ)%32))+uint32(_consts[65])))
	im = oj ^ (ok ^ (ol ^ om))
	on = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	bn = on ^ ie
	oo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(aM)%32))&t)+uint32(_consts[62])))
	op = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(aN)%32))&t)+uint32(_consts[63])))
	oq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(aO)%32))&t)+uint32(_consts[64])))
	or = *(*int32)(unsafe.Add(a, uint32(bn&aP<<(uint(aQ)%32))+uint32(_consts[65])))
	in = oo ^ (op ^ (oq ^ or))
	os = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	bo = os ^ ig
	ot = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(aM)%32))&t)+uint32(_consts[62])))
	ou = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(aN)%32))&t)+uint32(_consts[63])))
	ov = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(aO)%32))&t)+uint32(_consts[64])))
	ow = *(*int32)(unsafe.Add(a, uint32(bo&aP<<(uint(aQ)%32))+uint32(_consts[65])))
	io = ot ^ (ou ^ (ov ^ ow))
	ip = ij - 1
	if ip != 0 {
		id = ik
		ab = ab + 20
		ie = in
		ig = io
		ih = im
		ii = il
		ij = ip
		goto ci
	}
	iq = 20
	ac = aa + cP*iq - iq
	ir = ik
	is = in
	it = io
	iu = im
	iv = il
cj:
	ox = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	oy = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	oz = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	oA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(ac)))
	iw = oB ^ ir
	j = 8
	k = 255
	l = 2
	oC = *(*int32)(unsafe.Add(a, uint32(iw&k<<(uint(l)%32))+uint32(_consts[61])))
	ix = int32(uint32(iw)>>(uint(j)%32)) ^ oC
	oD = *(*int32)(unsafe.Add(a, uint32(ix&k<<(uint(l)%32))+uint32(_consts[61])))
	iy = int32(uint32(ix)>>(uint(j)%32)) ^ oD
	oE = *(*int32)(unsafe.Add(a, uint32(iy&k<<(uint(l)%32))+uint32(_consts[61])))
	iz = int32(uint32(iy)>>(uint(j)%32)) ^ oE
	oF = *(*int32)(unsafe.Add(a, uint32(iz&k<<(uint(l)%32))+uint32(_consts[61])))
	iA = oA ^ (oF ^ it) ^ int32(uint32(iz)>>(uint(j)%32))
	oG = *(*int32)(unsafe.Add(a, uint32(iA&k<<(uint(l)%32))+uint32(_consts[61])))
	iB = int32(uint32(iA)>>(uint(j)%32)) ^ oG
	oH = *(*int32)(unsafe.Add(a, uint32(iB&k<<(uint(l)%32))+uint32(_consts[61])))
	iC = int32(uint32(iB)>>(uint(j)%32)) ^ oH
	oI = *(*int32)(unsafe.Add(a, uint32(iC&k<<(uint(l)%32))+uint32(_consts[61])))
	iD = int32(uint32(iC)>>(uint(j)%32)) ^ oI
	oJ = *(*int32)(unsafe.Add(a, uint32(iD&k<<(uint(l)%32))+uint32(_consts[61])))
	iE = oz ^ (oJ ^ is) ^ int32(uint32(iD)>>(uint(j)%32))
	oK = *(*int32)(unsafe.Add(a, uint32(iE&k<<(uint(l)%32))+uint32(_consts[61])))
	iF = int32(uint32(iE)>>(uint(j)%32)) ^ oK
	oL = *(*int32)(unsafe.Add(a, uint32(iF&k<<(uint(l)%32))+uint32(_consts[61])))
	iG = int32(uint32(iF)>>(uint(j)%32)) ^ oL
	oM = *(*int32)(unsafe.Add(a, uint32(iG&k<<(uint(l)%32))+uint32(_consts[61])))
	iH = int32(uint32(iG)>>(uint(j)%32)) ^ oM
	oN = *(*int32)(unsafe.Add(a, uint32(iH&k<<(uint(l)%32))+uint32(_consts[61])))
	iI = oy ^ (oN ^ iu) ^ int32(uint32(iH)>>(uint(j)%32))
	oO = *(*int32)(unsafe.Add(a, uint32(iI&k<<(uint(l)%32))+uint32(_consts[61])))
	iJ = int32(uint32(iI)>>(uint(j)%32)) ^ oO
	oP = *(*int32)(unsafe.Add(a, uint32(iJ&k<<(uint(l)%32))+uint32(_consts[61])))
	iK = int32(uint32(iJ)>>(uint(j)%32)) ^ oP
	oQ = *(*int32)(unsafe.Add(a, uint32(iK&k<<(uint(l)%32))+uint32(_consts[61])))
	iL = int32(uint32(iK)>>(uint(j)%32)) ^ oQ
	oR = *(*int32)(unsafe.Add(a, uint32(iL&k<<(uint(l)%32))+uint32(_consts[61])))
	iM = ox ^ (oR ^ iv) ^ int32(uint32(iL)>>(uint(j)%32))
	oS = *(*int32)(unsafe.Add(a, uint32(iM&k<<(uint(l)%32))+uint32(_consts[61])))
	iN = int32(uint32(iM)>>(uint(j)%32)) ^ oS
	oT = *(*int32)(unsafe.Add(a, uint32(iN&k<<(uint(l)%32))+uint32(_consts[61])))
	iO = int32(uint32(iN)>>(uint(j)%32)) ^ oT
	oU = *(*int32)(unsafe.Add(a, uint32(iO&k<<(uint(l)%32))+uint32(_consts[61])))
	iP = int32(uint32(iO)>>(uint(j)%32)) ^ oU
	oV = *(*int32)(unsafe.Add(a, uint32(iP&k<<(uint(l)%32))+uint32(_consts[61])))
	cQ = ac + 20
	bp = av + cP*-20
	cR = int32(uint32(iP)>>(uint(j)%32)) ^ oV
	goto bQ
E:
	aa = h4
	av = h5
	aw = cL
	goto e
F:
	aa = h6
	av = h7
	aw = cN
	goto e
G:
	aa = h9
	av = ia
	aw = cO
	goto e
ch:
	ac = aa
	ir = aw
	is = G
	it = G
	iu = G
	iv = G
	goto cj
bR:
	A = cQ
	iQ = bp
	cS = cR
ck:
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	S = 255
	H = 2
	oX = *(*int32)(unsafe.Add(a, uint32((oW^cS)&S<<(uint(H)%32))+uint32(_consts[61])))
	B = 8
	iR = oX ^ int32(uint32(cS)>>(uint(B)%32))
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	oZ = *(*int32)(unsafe.Add(a, uint32((oY^iR)&S<<(uint(H)%32))+uint32(_consts[61])))
	iS = int32(uint32(iR)>>(uint(B)%32)) ^ oZ
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(A+H))))
	o1 = *(*int32)(unsafe.Add(a, uint32((o0^iS)&S<<(uint(H)%32))+uint32(_consts[61])))
	iT = int32(uint32(iS)>>(uint(B)%32)) ^ o1
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(A+3))))
	o3 = *(*int32)(unsafe.Add(a, uint32((o2^iT)&S<<(uint(H)%32))+uint32(_consts[61])))
	iU = int32(uint32(iT)>>(uint(B)%32)) ^ o3
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(A+4))))
	o5 = *(*int32)(unsafe.Add(a, uint32((o4^iU)&S<<(uint(H)%32))+uint32(_consts[61])))
	iV = int32(uint32(iU)>>(uint(B)%32)) ^ o5
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(A+5))))
	o7 = *(*int32)(unsafe.Add(a, uint32((o6^iV)&S<<(uint(H)%32))+uint32(_consts[61])))
	iW = int32(uint32(iV)>>(uint(B)%32)) ^ o7
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(A+6))))
	o9 = *(*int32)(unsafe.Add(a, uint32((o8^iW)&S<<(uint(H)%32))+uint32(_consts[61])))
	iX = int32(uint32(iW)>>(uint(B)%32)) ^ o9
	iY = 7
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(A+iY))))
	pb = *(*int32)(unsafe.Add(a, uint32((pa^iX)&S<<(uint(H)%32))+uint32(_consts[61])))
	iZ = int32(uint32(iX)>>(uint(B)%32)) ^ pb
	i0 = A + B
	cT = iQ - B
	if uint32(iY) < uint32(cT) {
		A = i0
		iQ = cT
		cS = iZ
		goto ck
	}
	T = i0
	U = cT
	bq = iZ
	goto bS
bM:
	i6 = b
	goto bN
bo:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[72]))) = aR
	goto bp
bq:
	ax = i7
	goto br
bs:
	ja = ax
	goto bt
bu:
	bs = 0
	if l1 == bs {
		bv = bs
		goto f
	}
	if base.B2i32(l1 == 4)|base.B2i32(aR != c0) == 0 {
		bv = bs
		goto f
	}
	px = *(*int32)(unsafe.Add(a, uint32(l0)))
	py = *(*int32)(unsafe.Add(a, uint32(px)+4))
	if py != 0 {
		bv = bs
		goto f
	}
	goto bv
bw:
	I = br
	goto bx
by:
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))))
	jc = int32(int64(pC) | int64(ay<<(uint(bt)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = uint16(jc)
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	je = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jd + je
	pD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(jd+pD))) = uint8(jc)
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jf + je
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(jf+pE))) = uint8(pF)
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	jh = int32(uint32(ay&65535) >> (uint(16-jg) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = uint16(jh)
	c1 = jh
	bu = jg - 13
	goto bz
bA:
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jj + jk
	pH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(jj+pH))) = uint8(c1)
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jl + jk
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(jl+pI))) = uint8(pJ)
	goto w
bB:
	ju = *(*int32)(unsafe.Add(a, uint32(d)+20))
	jv = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ju + jv
	pW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(ju+pW))) = uint8(pX)
	jw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = jw + jv
	pY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(jw+pY))) = uint8(pZ)
	jx = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = uint16(jx)
	jz = jx
	goto bD
bE:
	C = jA
	goto bF
bG:
	p4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, p4, p5, C)
	goto bH
}
func Fn13913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, aL, d, u, v, aM, w, U, aN, aO, aP, aQ, V, aR, W, X int32
	var aS, Y, x, Z, aa, aT, aU, y, aV, aW, ab, aX, e, aY, aZ, a0 int32
	var a1, z, a2, A, ac, ad, a3, q, l, a4, a5, ae, r, a6, a7, af int32
	var ag, i, j, k, a8, n, f, h, o, ah, ai, a9, ba, aj, bb, p int32
	var bc, bd, B, be, bf, bg, bh, C, bi, ak, bj, bk, bl, al, bm, s int32
	var am, bn, bo, bp, bq, br, bs, bt, bu, D, bv, bw, bx, by, bz, bA int32
	var an, g, bB, bC, bD, E, bE, ao, bF, bG, bH, bI, bJ, bK, ap, bL int32
	var F, bM, bN, bO, bP, bQ, bR, bS, bT, G, bU, bV, bW, bX, t, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, H, b6, b7, b8, I, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, J, co, cp, cq, aq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, K, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, L, cJ, cK, cL, cM, ar, cN, as, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, at, cZ, au, N, av, O, c0, c1, aw, ax int32
	var ay, c2, c3, P, c4, Q, az, aA, aB, R, c5, c6, c7, c8, S, aC int32
	var c9, aD, T, da, db, dc, dd, de, aE, aF, df, dg, aG, dh, di, b int32
	var aH, dj, aI, aJ, dk, aK, dl int64
	c = 0
	aL = m.G0
	d = aL - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+2256)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	u = 2
	v = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if aM != 772 {
		b = u
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(v)+744))
	if U == 0 {
		goto q
	}
r:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if aO == 1 {
		goto s
	}
	Y = v
	x = c
	Z = U
t:
	if Z == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+716))
	if aa == 0 {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	ab = aW & 255
	if uint32(ab) <= 14 {
		goto v
	}
	e = 0
w:
	if e == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if aY != 1 {
		goto i
	}
	if e == x {
		goto i
	}
	i = e
	j = c
	k = c
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if a8 == 0 {
		b = u
		goto b
	}
	n = i
	f = 1
	h = j
	o = k
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if ah == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)+716))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+52))
	aj = ba & 255
	if uint32(aj) <= 14 {
		goto y
	}
	p = 0
z:
	if p == 0 {
		goto A
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if bf != 1 {
		goto j
	}
	if x == p {
		goto j
	}
	Fn15026(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1406, 8720401)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	C = 0
	Fn13998(m, l0, 80, 219, C, C)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	b = C
b:
	m.G0 = d + 16
	return b
q:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if aN == 0 {
		b = u
		goto b
	}
	goto r
h:
	i = 0
	j = c
	k = c
	goto d
s:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = Fn13449(m, l0)
	a = m.M
	V = aQ & 255
	if uint32(V) <= 14 {
		goto B
	}
	W = 0
C:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	aS = *(*int32)(unsafe.Add(a, uint32(X)+744))
	Y = X
	x = W
	Z = aS
	goto t
B:
	aR = *(*int32)(unsafe.Add(a, uint32(aP+V<<2)+840))
	W = aR
	goto C
u:
	Fn15026(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1294, 8720401)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	y = 0
	Fn13998(m, l0, 80, 786691, y, y)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		b = y
		goto b
	}
a:
	return 0
v:
	aX = *(*int32)(unsafe.Add(a, uint32(w+ab<<2)+840))
	e = aX
	goto w
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if aZ != 0 {
		goto D
	}
E:
	aH = Fn16118(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+748))
	dj = *(*int64)(unsafe.Add(a, uint32(z)+696))
	aI = aH - dj
	if uint64(aI) <= uint64(aH) {
		goto F
	}
	aJ = 0
G:
	dk = base.I64_div_u_s(aJ, int64(1000000000))
	A = base.I32_wrap_i64(dk)
	ac = A - base.B2i32(A != 0)
	if uint32(a2) < uint32(ac) {
		goto H
	}
	aK = base.I64_extend_i32_u(ac) * 1000
	ad = base.I32_wrap_i64(aK)
	if 2 <= uint32(A) {
		goto I
	}
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+752))
	q = a3 + ad
	l = Fn15178(m, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if l <= 0 {
		i = e
		j = l
		k = q
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+2256))
	ae = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2256)) = ae
	r = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if a6 == r {
		n = e
		f = r
		h = l
		o = q
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	if a7 != 1 {
		n = e
		f = r
		h = l
		o = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2420)) = ae
	n = e
	f = r
	h = l
	o = q
	goto f
K:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2420))
	*(*int32)(unsafe.Add(a, uint32(l0)+2256)) = af
	ag = 0
	if ag < af {
		n = e
		f = ag
		h = c
		o = c
		goto f
	}
	i = e
	j = c
	k = c
	goto d
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	if a0 == 0 {
		goto K
	}
	goto E
F:
	aJ = aI
	goto G
H:
	i = e
	j = 0
	k = c
	goto d
I:
	if base.I32_wrap_i64(int64(uint64(aK)>>32)) != 0 {
		i = e
		j = 0
		k = ad
		goto d
	}
	goto J
k:
	bn = Fn15949(m, l1, 41, 2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto l
	}
	bp = Fn15938(m, l1, 2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto l
	}
	br = Fn15938(m, l1, 2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto L
	}
l:
	Fn15026(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1421, 8720401)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	D = 0
	Fn13998(m, l0, 80, 786691, D, D)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	b = D
	goto b
x:
	ai = 0
	s = ai
	am = ai
	goto k
y:
	bb = *(*int32)(unsafe.Add(a, uint32(w+aj<<2)+840))
	p = bb
	goto z
A:
	Fn15026(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1397, 8720401)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	B = 0
	Fn13998(m, l0, 80, 219, B, B)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b = B
	goto b
j:
	ak = Fn15178(m, p)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if 0 < ak {
		s = ak
		am = p
		goto k
	}
	Fn15026(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1412, 8720401)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	al = 0
	Fn13998(m, l0, 80, 219, al, al)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	b = 0
	goto b
L:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if bw == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	if bx != 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+1908))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+744))
	an = by + (bA + (s + h)) + 4
	g = Fn15905(m, an, 8976935, 1441)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if g == 0 {
		goto M
	}
	ao = 0
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	bG = Fn16360(m, bF, g, an, ao)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG <= 0 {
		goto N
	}
	F = g + 4
	if f == 0 {
		goto O
	}
	t = F
P:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if bY != 0 {
		goto Q
	}
	I = t
R:
	b9 = Fn15939(m, l1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		goto e
	}
	cb = Fn15938(m, l1, 2)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto e
	}
	if f == 0 {
		goto S
	}
T:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if cf != 0 {
		goto U
	}
V:
	ci = Fn15939(m, l1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 0 {
		goto e
	}
	ck = Fn15939(m, l1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		goto W
	}
e:
	Fn15026(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1483, 8720401)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	J = 0
	Fn13998(m, l0, 80, 786691, J, J)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn15908(m, g, 8976935, 1484)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	b = J
	goto b
g:
	b = 1
	goto b
m:
	if f != 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	cr = *(*int32)(unsafe.Add(a, uint32(aq)+740))
	cs = *(*int32)(unsafe.Add(a, uint32(aq)+744))
	ct = Fn15952(m, l1, cr, cs, 2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 0 {
		goto X
	}
Y:
	Fn15026(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1495, 8720401)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	K = 0
	Fn13998(m, l0, 80, 786691, K, K)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	b = K
	goto b
M:
	Fn15026(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1443, 8720401)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	E = 0
	Fn13998(m, l0, 80, 786691, E, E)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	b = E
	goto b
N:
	Fn15908(m, g, 8976935, 1448)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1449, 8720401)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ap = 0
	Fn13998(m, l0, 80, 786691, ap, ap)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	b = ao
	goto b
O:
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+744))
	bO = Fn15952(m, l1, F, bN, 2)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto Z
	}
aa:
	Fn15026(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1460, 8720401)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	G = 0
	Fn13998(m, l0, 80, 786691, G, G)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn15908(m, g, 8976935, 1461)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	b = G
	goto b
ab:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+744))
	t = F + bX
	goto P
Z:
	bQ = Fn15949(m, l1, dl, 4)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 0 {
		goto ab
	}
	goto aa
Q:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+1908))
	b0 = Fn15952(m, l1, t, bZ, 2)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		goto ac
	}
ad:
	Fn15026(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1469, 8720401)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	H = 0
	Fn13998(m, l0, 80, 786691, H, H)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn15908(m, g, 8976935, 1470)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b = H
	goto b
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+1908))
	I = t + b8
	goto R
ac:
	b2 = Fn15949(m, l1, 0, 4)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		goto ae
	}
	goto ad
W:
	Fn15908(m, g, 8976935, 1487)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto g
S:
	cd = Fn15952(m, l1, I, h, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto e
	}
	goto T
U:
	cg = Fn15952(m, l1, I, s, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto e
	}
	goto V
n:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if cA != 0 {
		goto af
	}
ag:
	cL = Fn15939(m, l1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		goto c
	}
	ar = d + 12
	if ar == 0 {
		goto ah
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(ar))) = cN
	as = 1
ai:
	if as == 0 {
		goto c
	}
	cO = Fn15938(m, l1, 2)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO == 0 {
		goto c
	}
	if f == 0 {
		goto aj
	}
ak:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if cS != 0 {
		goto al
	}
am:
	cV = Fn15939(m, l1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == 0 {
		goto c
	}
	cX = Fn15939(m, l1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		goto c
	}
	at = d + 8
	if at == 0 {
		goto an
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(at))) = cZ
	au = 1
ao:
	if au == 0 {
		goto c
	}
	N = 0
	av = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if av == N {
		ay = N
		goto ap
	}
	O = av
aq:
	c0 = Fn15937(m, l1, O, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == 0 {
		ax = N
		goto ar
	}
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if aw != 0 {
		O = aw
		goto aq
	}
	ax = 1
ar:
	ay = ax
ap:
	if ay != 0 {
		goto as
	}
c:
	Fn15026(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1525, 8720401)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	P = 0
	Fn13998(m, l0, 80, 786691, P, P)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	b = P
	goto b
X:
	cv = Fn15949(m, l1, base.I64_extend_i32_u(o), 4)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto n
	}
	goto Y
af:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+1904))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+1908))
	cD = Fn15952(m, l1, cB, cC, 2)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto at
	}
au:
	Fn15026(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1504, 8720401)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	L = 0
	Fn13998(m, l0, 80, 786691, L, L)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	b = L
	goto b
av:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+2256))
	*(*int32)(unsafe.Add(a, uint32(l0)+2256)) = cK + 1
	goto ag
at:
	cF = Fn15949(m, l1, 0, 4)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 0 {
		goto av
	}
	goto au
as:
	Q = 0
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if az == Q {
		goto aw
	}
	R = az
ax:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if c5&1 != 0 {
		goto ay
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = R + c8
o:
	aC = S
az:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = aC - c9
	if f == 0 {
		goto aA
	}
p:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if aE == 0 {
		goto g
	}
	aF = 0
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = 1
	dh = Fn13853(m, l0, am, aD, df, aF, dg, aE, aG, aG)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh != 1 {
		b = aF
		goto b
	}
	goto g
ah:
	as = 0
	goto ai
aj:
	cQ = Fn15936(m, l1, h, d+4, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		goto c
	}
	goto ak
al:
	cT = Fn15936(m, l1, s, d, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		goto c
	}
	goto am
an:
	au = 0
	goto ao
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aA == 0 {
		S = Q
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB == 0 {
		S = Q
		goto o
	}
	R = aB
	goto ax
ay:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = R + c6 - c7
	goto az
aA:
	T = 0
	da = *(*int32)(unsafe.Add(a, uint32(d)+12))
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	dd = Fn13853(m, l0, n, aD, da, T, db, dc, 1, T)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd != 1 {
		b = T
		goto b
	}
	goto p
	goto p
}
func Fn15399(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ej, b, be, A, bf, bg, aG, bh, aH, bi, bj, bk, bl, aI, aJ, f int32
	var g, bm, B, bn, bo, aK, bp, aL, bq, br, bs, bt, aM, aN, bu, c int32
	var bv, bw, bx, by, aO, X, bz, aw, aP, bA, aQ, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, ek, el, em, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, h, bL, bM, bN, aR, bO, aS int32
	var bP, bQ, bR, aT, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN int32
	var C, aU, D, Y, Z, o, K, p, L, ax, q, aV, ay, ag, ah, aW int64
	var cw, N, cx, O, cy, ai, cz, aj, cA, cB, ak, eO, cC, aX, aY, cD int64
	var cE, cF, cG, cH, cI, cJ, eP, cK, cL, al, eQ, cM, cN, eR, cO, cP int64
	var cQ, eS, cR, cS, cT, eT, eU, cU, cV, eV, cW, cX, eW, eX, E, aZ int64
	var F, aa, ab, r, P, s, Q, az, t, a0, aA, am, an, a1, cY, R int64
	var cZ, S, c0, ao, c1, ap, c2, c3, aq, eY, c4, a2, a3, c5, c6, c7 int64
	var c8, c9, da, db, eZ, dc, dd, ar, e0, de, df, e1, dg, dh, di, e2 int64
	var dj, dk, dl, e3, e4, dm, dn, e5, do, dp, e6, e7, G, u, as, H int64
	var v, at, a4, T, w, ac, i, dq, d, dr, e, ad, a5, aB, a6, U int64
	var ds, j, dt, k, aC, du, dv, l, dw, a7, a8, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, n, dG, dH, dI, dJ, dK, aD, dL, dM, dN, dO, dP int64
	var dQ, dR, I, a9, J, ae, af, x, V, y, W, aE, z, ba, aF, au int64
	var av, bb, dS, dT, dU, dV, dW, dX, e8, dY, bc, bd, dZ, d0, d1, d2 int64
	var d3, d4, d5, e9, d6, d7, fa, d8, d9, fb, ea, eb, ec, fc, ed, ee int64
	var fd, fe, ef, eg, ff, eh, ei, fg, fh int64
	ej = m.G0
	b = ej - 48
	m.G0 = b
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = 1
	C = base.I64_extend_i32_s(be << (uint(A) % 32))
	aU = base.I64_extend_i32_s(be)
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = base.I64_extend_i32_s(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = base.I64_extend_i32_s(bg << (uint(A) % 32))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Z = base.I64_extend_i32_s(aG << (uint(A) % 32))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = base.I64_extend_i32_s(bh << (uint(A) % 32))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = base.I64_extend_i32_s(aH)
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = base.I64_extend_i32_s(bi << (uint(A) % 32))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bk = 19
	L = base.I64_extend_i32_s(bj * bk)
	ax = base.I64_extend_i32_s(bj)
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aI = 38
	q = base.I64_extend_i32_s(bl * aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aV = base.I64_extend_i32_s(aJ << (uint(A) % 32))
	ay = base.I64_extend_i32_s(aG)
	ag = base.I64_extend_i32_s(bg)
	ah = base.I64_extend_i32_s(aJ * aI)
	aW = base.I64_extend_i32_s(aJ)
	cw = o*C + ag*ag + p*D + ah*aW + L*base.I64_extend_i32_s(aH<<(uint(A)%32)) + q*Z
	N = 33554432
	cx = cw + N
	O = 26
	cy = o*D + Y*aU + ay*p + L*aV + q*K + cx>>(uint(O)%64)
	ai = 16777216
	cz = cy + ai
	aj = 25
	cA = C*aU + D*Y + Z*o + K*p + L*ax + q*aV + cz>>(uint(aj)%64)
	cB = cA + N
	ak = 4227858432
	eO = cA - cB&ak
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(eO)
	cC = base.I64_extend_i32_s(bh)
	aX = base.I64_extend_i32_s(aH * bk)
	aY = base.I64_extend_i32_s(bf << (uint(A) % 32))
	cD = base.I64_extend_i32_s(bi)
	cE = base.I64_extend_i32_s(aG*aI)*ay + cD*cD + aX*aY + C*ah + L*Y + o*q
	cF = cE + N
	cG = Z*aX + p*cC + D*ah + L*C + q*ag + cF>>(uint(O)%64)
	cH = cG + ai
	cI = p*ag + o*cC + aX*K + Z*ah + L*aY + q*C + cH>>(uint(aj)%64)
	cJ = cI + N
	eP = cI - cJ&ak
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(eP)
	cK = Y*ay + D*C + o*K + p*aW + q*ax + cB>>(uint(O)%64)
	cL = cK + ai
	al = 4261412864
	eQ = cK - cL&al
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(eQ)
	cM = p*aU + o*ag + K*ah + L*Z + q*D + cJ>>(uint(O)%64)
	cN = cM + ai
	eR = cM - cN&al
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(eR)
	cO = base.I64_extend_i32_s(bl)
	cP = K*Y + D*D + C*Z + o*aV + p*ax + q*cO + cL>>(uint(aj)%64)
	cQ = cP + N
	eS = cP - cQ&ak
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(eS)
	cR = -67108864
	cS = cw - cx&cR + cN>>(uint(aj)%64)
	cT = cS + N
	eT = cy - cz&al + int64(uint64(cT)>>(uint(O)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(eT)
	eU = cS - cT&ak
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(eU)
	cU = C*K + ay*aY + Y*aW + o*ax + p*cO + cQ>>(uint(O)%64)
	cV = cU + ai
	eV = cU - cV&al
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(eV)
	cW = cE - cF&cR + cV>>(uint(aj)%64)*19
	cX = cW + N
	eW = cG - cH&al + int64(uint64(cX)>>(uint(O)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(eW)
	eX = cW - cX&ak
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(eX)
	f = l0 + 80
	g = l1 + 40
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = 1
	E = base.I64_extend_i32_s(bm << (uint(B) % 32))
	aZ = base.I64_extend_i32_s(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	F = base.I64_extend_i32_s(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = base.I64_extend_i32_s(bo << (uint(B) % 32))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ab = base.I64_extend_i32_s(aK << (uint(B) % 32))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = base.I64_extend_i32_s(bp << (uint(B) % 32))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+24))
	P = base.I64_extend_i32_s(aL)
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	s = base.I64_extend_i32_s(bq << (uint(B) % 32))
	br = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bs = 19
	Q = base.I64_extend_i32_s(br * bs)
	az = base.I64_extend_i32_s(br)
	bt = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aM = 38
	t = base.I64_extend_i32_s(bt * aM)
	aN = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a0 = base.I64_extend_i32_s(aN << (uint(B) % 32))
	aA = base.I64_extend_i32_s(aK)
	am = base.I64_extend_i32_s(bo)
	an = base.I64_extend_i32_s(aN * aM)
	a1 = base.I64_extend_i32_s(aN)
	cY = r*E + am*am + s*F + an*a1 + Q*base.I64_extend_i32_s(aL<<(uint(B)%32)) + t*ab
	R = 33554432
	cZ = cY + R
	S = 26
	c0 = r*F + aa*aZ + aA*s + Q*a0 + t*P + cZ>>(uint(S)%64)
	ao = 16777216
	c1 = c0 + ao
	ap = 25
	c2 = E*aZ + F*aa + ab*r + P*s + Q*az + t*a0 + c1>>(uint(ap)%64)
	c3 = c2 + R
	aq = 4227858432
	eY = c2 - c3&aq
	*(*uint32)(unsafe.Add(a, uint32(f)+24)) = uint32(eY)
	c4 = base.I64_extend_i32_s(bp)
	a2 = base.I64_extend_i32_s(aL * bs)
	a3 = base.I64_extend_i32_s(bn << (uint(B) % 32))
	c5 = base.I64_extend_i32_s(bq)
	c6 = base.I64_extend_i32_s(aK*aM)*aA + c5*c5 + a2*a3 + E*an + Q*aa + r*t
	c7 = c6 + R
	c8 = ab*a2 + s*c4 + F*an + Q*E + t*am + c7>>(uint(S)%64)
	c9 = c8 + ao
	da = s*am + r*c4 + a2*P + ab*an + Q*a3 + t*E + c9>>(uint(ap)%64)
	db = da + R
	eZ = da - db&aq
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(eZ)
	dc = aa*aA + F*E + r*P + s*a1 + t*az + c3>>(uint(S)%64)
	dd = dc + ao
	ar = 4261412864
	e0 = dc - dd&ar
	*(*uint32)(unsafe.Add(a, uint32(f)+28)) = uint32(e0)
	de = s*aZ + r*am + P*an + Q*ab + t*F + db>>(uint(S)%64)
	df = de + ao
	e1 = de - df&ar
	*(*uint32)(unsafe.Add(a, uint32(f)+12)) = uint32(e1)
	dg = base.I64_extend_i32_s(bt)
	dh = P*aa + F*F + E*ab + r*a0 + s*az + t*dg + dd>>(uint(ap)%64)
	di = dh + R
	e2 = dh - di&aq
	*(*uint32)(unsafe.Add(a, uint32(f)+32)) = uint32(e2)
	dj = -67108864
	dk = cY - cZ&dj + df>>(uint(ap)%64)
	dl = dk + R
	e3 = c0 - c1&ar + int64(uint64(dl)>>(uint(S)%64))
	*(*uint32)(unsafe.Add(a, uint32(f)+20)) = uint32(e3)
	e4 = dk - dl&aq
	*(*uint32)(unsafe.Add(a, uint32(f)+16)) = uint32(e4)
	dm = E*P + aA*a3 + aa*a1 + r*az + s*dg + di>>(uint(S)%64)
	dn = dm + ao
	e5 = dm - dn&ar
	*(*uint32)(unsafe.Add(a, uint32(f)+36)) = uint32(e5)
	do = c6 - c7&dj + dn>>(uint(ap)%64)*19
	dp = do + R
	e6 = c8 - c9&ar + int64(uint64(dp)>>(uint(S)%64))
	*(*uint32)(unsafe.Add(a, uint32(f)+4)) = uint32(e6)
	e7 = do - dp&aq
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(e7)
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	c = 1
	G = base.I64_extend_i32_s(bu << (uint(c) % 32))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	u = base.I64_extend_i32_s(bv << (uint(c) % 32))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	as = base.I64_extend_i32_s(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	H = base.I64_extend_i32_s(bx)
	by = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	v = base.I64_extend_i32_s(by << (uint(c) % 32))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	X = 38
	at = base.I64_extend_i32_s(aO * X)
	a4 = base.I64_extend_i32_s(aO)
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aw = 19
	T = base.I64_extend_i32_s(bz * aw)
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	w = base.I64_extend_i32_s(bA * X)
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	ac = base.I64_extend_i32_s(aQ << (uint(c) % 32))
	i = 1
	dq = (G*u + as*as + H*v + at*a4 + T*base.I64_extend_i32_s(aP<<(uint(c)%32)) + w*ac) << (uint(i) % 64)
	d = 33554432
	dr = dq + d
	e = 26
	ad = base.I64_extend_i32_s(bw << (uint(c) % 32))
	a5 = base.I64_extend_i32_s(bu)
	aB = base.I64_extend_i32_s(aQ)
	a6 = base.I64_extend_i32_s(aO << (uint(c) % 32))
	U = base.I64_extend_i32_s(aP)
	ds = dr>>(uint(e)%64) + (u*H+ad*a5+aB*v+T*a6+w*U)<<(uint(i)%64)
	j = 16777216
	dt = ds + j
	k = 25
	aC = base.I64_extend_i32_s(bz)
	du = dt>>(uint(k)%64) + (G*a5+H*ad+u*ac+v*U+T*aC+w*a6)<<(uint(i)%64)
	dv = du + d
	l = 4227858432
	bB = base.I32_wrap_i64(du - dv&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bB
	dw = base.I64_extend_i32_s(by)
	a7 = base.I64_extend_i32_s(aP * aw)
	a8 = base.I64_extend_i32_s(bx << (uint(c) % 32))
	dx = (base.I64_extend_i32_s(aQ*X)*aB + dw*dw + a7*a8 + G*at + T*ad + u*w) << (uint(i) % 64)
	dy = dx + d
	dz = base.I64_extend_i32_s(bv)
	dA = dy>>(uint(e)%64) + (a7*ac+v*dz+H*at+T*G+w*as)<<(uint(i)%64)
	dB = dA + j
	dC = dB>>(uint(k)%64) + (v*as+u*dz+a7*U+ac*at+T*a8+w*G)<<(uint(i)%64)
	dD = dC + d
	bC = base.I32_wrap_i64(dC - dD&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bC
	dE = (ad*aB+H*G+u*U+v*a4+w*aC)<<(uint(i)%64) + dv>>(uint(e)%64)
	dF = dE + j
	n = 4261412864
	bD = base.I32_wrap_i64(dE - dF&n)
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bD
	dG = (v*a5+u*as+U*at+T*ac+w*H)<<(uint(i)%64) + dD>>(uint(e)%64)
	dH = dG + j
	bE = base.I32_wrap_i64(dG - dH&n)
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bE
	dI = base.I64_extend_i32_s(bA)
	dJ = (U*ad+H*H+G*ac+u*a6+v*aC+w*dI)<<(uint(i)%64) + dF>>(uint(k)%64)
	dK = dJ + d
	bF = base.I32_wrap_i64(dJ - dK&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bF
	aD = -67108864
	dL = dq - dr&aD + dH>>(uint(k)%64)
	dM = dL + d
	bG = base.I32_wrap_i64(ds - dt&n + int64(uint64(dM)>>(uint(e)%64)))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bG
	bH = base.I32_wrap_i64(dL - dM&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bH
	dN = (G*U+aB*a8+ad*a4+u*aC+v*dI)<<(uint(i)%64) + dK>>(uint(e)%64)
	dO = dN + j
	bI = base.I32_wrap_i64(dN - dO&n)
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bI
	dP = 19
	dQ = dx - dy&aD + dO>>(uint(k)%64)*dP
	dR = dQ + d
	bJ = base.I32_wrap_i64(dA - dB&n + int64(uint64(dR)>>(uint(e)%64)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bJ
	bK = base.I32_wrap_i64(dQ - dR&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bK
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	el = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ek + el
	em = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	en = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = em + en
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eo + ep
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	er = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eq + er
	es = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	et = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = es + et
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eu + ev
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ew + ex
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ey + ez
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eA + eB
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = eC + eD
	h = l0 + 40
	bL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = base.I64_extend_i32_s(bL << (uint(c) % 32))
	a9 = base.I64_extend_i32_s(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	J = base.I64_extend_i32_s(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = base.I64_extend_i32_s(bN << (uint(c) % 32))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	af = base.I64_extend_i32_s(aR << (uint(c) % 32))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = base.I64_extend_i32_s(bO << (uint(c) % 32))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+24))
	V = base.I64_extend_i32_s(aS)
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	y = base.I64_extend_i32_s(bP << (uint(c) % 32))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	W = base.I64_extend_i32_s(bQ * aw)
	aE = base.I64_extend_i32_s(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(h)+36))
	z = base.I64_extend_i32_s(bR * X)
	aT = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ba = base.I64_extend_i32_s(aT << (uint(c) % 32))
	aF = base.I64_extend_i32_s(aR)
	au = base.I64_extend_i32_s(bN)
	av = base.I64_extend_i32_s(aT * X)
	bb = base.I64_extend_i32_s(aT)
	dS = x*I + au*au + y*J + av*bb + W*base.I64_extend_i32_s(aS<<(uint(c)%32)) + z*af
	dT = dS + d
	dU = x*J + ae*a9 + aF*y + W*ba + z*V + dT>>(uint(e)%64)
	dV = dU + j
	dW = I*a9 + J*ae + af*x + V*y + W*aE + z*ba + dV>>(uint(k)%64)
	dX = dW + d
	e8 = dW - dX&l
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(e8)
	dY = base.I64_extend_i32_s(bO)
	bc = base.I64_extend_i32_s(aS * aw)
	bd = base.I64_extend_i32_s(bM << (uint(c) % 32))
	dZ = base.I64_extend_i32_s(bP)
	d0 = base.I64_extend_i32_s(aR*X)*aF + dZ*dZ + bc*bd + I*av + W*ae + x*z
	d1 = d0 + d
	d2 = af*bc + y*dY + J*av + W*I + z*au + d1>>(uint(e)%64)
	d3 = d2 + j
	d4 = y*au + x*dY + bc*V + af*av + W*bd + z*I + d3>>(uint(k)%64)
	d5 = d4 + d
	e9 = d4 - d5&l
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(e9)
	d6 = ae*aF + J*I + x*V + y*bb + z*aE + dX>>(uint(e)%64)
	d7 = d6 + j
	fa = d6 - d7&n
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(fa)
	d8 = y*a9 + x*au + V*av + W*af + z*J + d5>>(uint(e)%64)
	d9 = d8 + j
	fb = d8 - d9&n
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(fb)
	ea = base.I64_extend_i32_s(bR)
	eb = V*ae + J*J + I*af + x*ba + y*aE + z*ea + d7>>(uint(k)%64)
	ec = eb + d
	fc = eb - ec&l
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(fc)
	ed = dS - dT&aD + d9>>(uint(k)%64)
	ee = ed + d
	fd = dU - dV&n + int64(uint64(ee)>>(uint(e)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(fd)
	fe = ed - ee&l
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(fe)
	ef = I*V + aF*bd + ae*bb + x*aE + y*ea + ec>>(uint(e)%64)
	eg = ef + j
	ff = ef - eg&n
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(ff)
	eh = d0 - d1&aD + eg>>(uint(k)%64)*dP
	ei = eh + d
	fg = d2 - d3&n + int64(uint64(ei)>>(uint(e)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(fg)
	fh = eh - ei&l
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(fh)
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bU = bS + bT
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bX = bV + bW
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b0 = bY + bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b3 = b1 + b2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b6 = b4 + b5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b9 = b7 + b8
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = b9
	ca = b8 - b7
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ca
	cb = b5 - b4
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cb
	cc = b2 - b1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cc
	cd = bZ - bY
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cd
	ce = bW - bV
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ce
	cf = bT - bS
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ci = cg + ch
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cl = cj - ck
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cl
	cm = ck + cj
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cp = cn - co
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = cp
	cq = cn + co
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ct = cr - cs
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ct
	cu = ch - cg
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cu
	cv = cr + cs
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = cv
	eE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = eE - bU
	eF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eF - bX
	eG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eG - b0
	eH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eH - b3
	eI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eI - b6
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eJ - b9
	eK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eK - ci
	eL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = eL - cm
	eM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = eM - cq
	eN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bI - ct
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bF - cp
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bD - cl
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bB - cu
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bG - ca
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bH - cb
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bE - cc
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bC - cd
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bJ - ce
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bK - cf
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eN - cv
	m.G0 = b + 48
	return
}
func Fn17611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var a1, c, y, a2, a3, z, a4, b, ac, a5, a6, A, a7, a8, i, j int32
	var a9, ba, B, bb, bc, bd, C, be, e, ad, D, ae, af, ag, ah, ai int32
	var E, g, aj, k, bf, bg, bh, F, bi, bj, bk, bl, bm, bn, bo, G int32
	var bp, bq, br, bs, ak, bt, al, am, an, u, ao, H, bu, l, ap, aq int32
	var ar, as, at, I, au, av, bv, bw, aw, bx, ax, ay, J, az, f, v int32
	var h, K, L, aA, N, aB, r, O, aC, aD, by, aE, aF, bz, aG, P int32
	var aH, Q, R, aI, S, bA, aJ, s, p, bB, aK, aL, aM, bC, bD, aN int32
	var T, aO, bE, bF, aP, bG, t, bH, U, w, aQ, aR, aS, q, bI, bJ int32
	var bK, bL, bM, bN, aT, n, aU, aV, bO, bP, bQ, bR, V, bS, bT, bU int32
	var bV, bW, bX, bY, W, bZ, X, x, b0, b1, b2, b3, Y, b4, o, Z int32
	var b5, b6, aa, b7, b8, b9, ca, cb, cc, cd, ce, ab, cf, cg, ch, aW int32
	var aX, ci, aY, aZ, cj, ck, cl, a0, d int32
	_ = bB
	a1 = m.G0
	c = a1 - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if y&8 == 0 {
		goto l
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ac != 0 {
		goto m
	}
	t = l0 + 72
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bH != 0 {
		goto n
	}
	aT = 0
	n = l5 & (aT - b)
	aU = aT
o:
	aV = 0
	if b != aU {
		X = l1
		x = aV
		goto e
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bO&3 == 1 {
		goto p
	}
q:
	if uint32(l3) < uint32(b) {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bV = m.T0[bU].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l0+16, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	X = l1 + b
	x = b
e:
	if n == 0 {
		aX = x
		goto f
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if b0&3 != 1 {
		o = n
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != b1 {
		o = n
		goto g
	}
	if uint32(n) < uint32(b) {
		goto t
	}
	o = n - b
g:
	Z = x + o
	if uint32(l3) < uint32(Z) {
		goto u
	}
	if o == 0 {
		aX = Z
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, X, b8, o)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto v
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cg + o
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = ch - o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW
	aY = Z
	aZ = aW
w:
	if aZ != 0 {
		goto x
	}
	a0 = 1
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY
	d = a0
b:
	m.G0 = c + 16
	return d
l:
	Fn15026(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn15027(m, 8980702, 242, 8792883)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 57, 114, z, z)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		d = z
		goto b
	}
a:
	return 0
m:
	if l4 == 0 {
		goto d
	}
	if l1 != l4 {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	if y&1 != 0 {
		goto z
	}
d:
	Fn15026(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn15027(m, 8980702, 257, 8792883)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 57, 102, A, A)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d = A
	goto b
z:
	if y&2 == 0 {
		goto A
	}
	a8 = base.I32_rem_u_s(l5, b)
	i = b - a8
	j = i + l5
	if uint32(l3) < uint32(j) {
		goto B
	}
	if 257 <= uint32(i) {
		goto C
	}
	e = i - 1
	if ac != 768 {
		goto D
	}
	if uint32(i) < 2 {
		goto h
	}
	if e == 0 {
		goto h
	}
	base.MemoryFill(m, l1+l5, int32(0), e)
h:
	*(*uint8)(unsafe.Add(a, uint32(l1+l5+i-1))) = uint8(e)
	k = j
c:
	bf = base.I32_rem_u_s(k, b)
	if bf != 0 {
		goto E
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, k)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto F
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bq != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	ak = 1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bt&2 != 0 {
		d = ak
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	am = l0 + 88
	an = l0 + 92
	u = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ao = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	switch H - 768 {
	case 0:
		goto I
	case 1:
		goto J
	case 2, 3:
		goto i
	default:
	}
	switch H - 65277 {
	case 0, 2:
		goto i
	case 1:
		T = ao
		goto j
	default:
	}
	if H != 256 {
		T = ao
		goto j
	}
i:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	ax = bx - b
	*(*int32)(unsafe.Add(a, uint32(l2))) = ax
	ay = ax
	J = l1 + b
K:
	az = u + base.B2i32(b != 1)
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(az) <= uint32(f) {
		goto L
	}
	aN = 0
M:
	T = aN
j:
	aO = T
N:
	if aO != 0 {
		d = ak
		goto b
	}
	Fn15026(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn15027(m, 8980702, 315, 8792883)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aP = 0
	Fn15028(m, 57, 102, aP, aP)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d = 0
	goto b
A:
	k = l5
	goto c
B:
	Fn15026(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn15027(m, 8980702, 270, 8792883)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 57, 102, B, B)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = B
	goto b
C:
	Fn15026(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn15027(m, 8980702, 275, 8792883)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 57, 102, C, C)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	d = C
	goto b
D:
	if uint32(j) <= uint32(l5) {
		k = j
		goto c
	}
	ad = i & 7
	if ad != 0 {
		goto O
	}
	ai = l5
P:
	if uint32(i-1) < 7 {
		k = j
		goto c
	}
	E = ai
Q:
	g = l1 + E
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(g+7))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(g+6))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(g+5))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(g+4))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(g+2))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(e)
	aj = E + 8
	if uint32(aj) < uint32(j) {
		E = aj
		goto Q
	}
	k = j
	goto c
O:
	D = l5
	ae = ad
R:
	*(*uint8)(unsafe.Add(a, uint32(l1+D))) = uint8(e)
	af = 1
	ag = D + af
	ah = ae - af
	if ah != 0 {
		D = ag
		ae = ah
		goto R
	}
	ai = ag
	goto P
E:
	Fn15026(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn15027(m, 8980702, 292, 8792883)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 57, 102, F, F)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	d = F
	goto b
F:
	Fn15026(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn15027(m, 8980702, 298, 8792883)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	G = 0
	Fn15028(m, 57, 102, G, G)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	d = G
	goto b
G:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn15908(m, br, 8980702, 303)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto H
I:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = u + 1
	if uint32(ap) <= uint32(l) {
		goto S
	}
	aw = 0
T:
	aO = aw
	goto N
J:
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = bu
	J = l1
	goto K
S:
	aq = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l-aq))))
	as = ar + aq
	at = 0
	I = ar + ap
	au = (b-as)&(b^-1) | (l - I ^ I | (I ^ l) ^ l)
	if at <= au {
		goto U
	}
	av = at
V:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l - av
	bv = Fn19917(m, l2, l, l1, am, an, b, u, au>>31^-1, al)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aw = bv
	goto T
U:
	av = as
	goto V
L:
	if b != 1 {
		goto W
	}
	aM = -1
X:
	bC = Fn19917(m, l2, ay, J, am, an, b, u, aM, al)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aN = bC
	goto M
W:
	v = J + f
	h = int32(*(*uint8)(unsafe.Add(a, uint32(v-1))))
	K = az + h
	L = (f - K ^ K | (K ^ f) ^ f ^ -1) >> 31
	if f == 0 {
		s = L
		goto k
	}
	if f != 1 {
		goto Y
	}
	R = 0
	aI = L
Z:
	S = -1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(v+(R^S)))))
	if uint32(h) < uint32(R) {
		goto aa
	}
	aJ = bA ^ h ^ S
ab:
	s = aJ & aI
k:
	p = 255
	bB = base.B2i32(s&p == p)
	if s&p == p {
		goto ac
	}
	aK = 0
ad:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + f
	if s&p == p {
		goto ae
	}
	aL = 0
af:
	aM = aL
	goto X
Y:
	aA = 256
	if uint32(aA) <= uint32(f) {
		goto ag
	}
	N = f
ah:
	aB = 1
	r = 0
	O = v - aB
	aC = L
ai:
	aD = -1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(h) < uint32(r) {
		goto aj
	}
	aE = by ^ h ^ aD | -256
ak:
	aF = -1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(v+(r^-2)))))
	if uint32(h) <= uint32(r) {
		goto al
	}
	aG = bz ^ h ^ aF | -256
am:
	P = aE & aC & aG
	aH = 2
	Q = r + aH
	if N&510 != Q {
		r = Q
		O = O - aH
		aC = P
		goto ai
	}
	if N&aB == 0 {
		s = P
		goto k
	}
	R = Q
	aI = P
	goto Z
ag:
	N = aA
	goto ah
aj:
	aE = aD
	goto ak
al:
	aG = aF
	goto am
aa:
	aJ = S
	goto ab
ac:
	aK = h ^ -1
	goto ad
ae:
	aL = -1
	goto af
n:
	U = c + 12
	w = c + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	aS = b - aR
	if uint32(aQ) < uint32(aS) {
		goto an
	}
	q = aS
ao:
	if q != 0 {
		goto ap
	}
aq:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bJ - q
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bK + q
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bL + q
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	n = bM & (0 - b)
	aU = bN
	goto o
an:
	q = aQ
	goto ao
ap:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	base.MemoryCopy(m, l0+16+aR, bI, q)
	goto aq
p:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bP == 0 {
		X = l1
		x = aV
		goto e
	}
	goto q
r:
	Fn15026(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn15027(m, 8980702, 334, 8792883)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	V = 0
	Fn15028(m, 57, 106, V, V)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	d = V
	goto b
s:
	Fn15026(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn15027(m, 8980702, 338, 8792883)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	W = 0
	Fn15028(m, 57, 102, W, W)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d = W
	goto b
f:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = aX
	aZ = ci
	goto w
t:
	Fn15026(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn15027(m, 8980702, 348, 8792883)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Y = 0
	Fn15028(m, 57, 106, Y, Y)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	d = Y
	goto b
u:
	Fn15026(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn15027(m, 8980702, 355, 8792883)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aa = 0
	Fn15028(m, 57, 106, aa, aa)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = aa
	goto b
v:
	Fn15026(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn15027(m, 8980702, 361, 8792883)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ab = 0
	Fn15028(m, 57, 102, ab, ab)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	d = ab
	goto b
x:
	cj = Fn19895(m, l0+16, t, b, c+12, c+8)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj != 0 {
		cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
		a0 = base.B2i32(cl == 0)
		goto y
	}
	d = 0
	goto b
}
func Fn18746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, aB, W, ao, c, b, p, q, r, S, T, z, A, B, C, D int32
	var s, t, u, v, w, x, y, E, F, G, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, ap, a1, aq, a2, V, a3, a4, a5, H, I, J, e, f int32
	var g, h, i, j, k, K, L, N, O, P, Q, R, l, n, o, ar int32
	var as, at, a6, Z, au, a7, a8, av, a9, aw, ax, ba, bb, aa, bc, bd int32
	var be, ab, bf, bg, ac, bh, bi, bj, bk, ad, bl, bm, ae, bn, bo, bp int32
	var bq, af, br, bs, ag, bt, bu, bv, bw, ah, bx, by, ai, bz, bA, bB int32
	var bC, bD, bE, aj, bF, bG, ak, bH, bI, bJ, bK, al, bL, bM, am, bN int32
	var bO, an, bP, bQ, bR, bS, bT, bU, X, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, ay, b6, b7, Y, b8, az, b9, aA, ca, cb, U int32
	var cc int64
	d = 0
	aB = m.G0
	W = aB - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = d
	if l0 == d {
		U = d
		goto d
	}
	if l1 == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao == 0 {
		goto l
	}
	c = l1
	b = ao
	p = d
	q = d
	r = d
	S = d
	T = d
	z = d
	A = d
	B = d
	C = d
	D = d
	s = d
	t = d
	u = d
	v = d
	w = d
	x = d
	y = d
	E = d
	F = d
	G = d
r:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aC - 97 {
	case 0:
		goto s
	default:
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
	case 2:
		goto t
	case 3:
		goto u
	case 10:
		goto v
	case 15:
		goto w
	case 18:
		goto x
	case 20:
		goto y
	}
c:
	ar = c + 20
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		c = ar
		b = as
		p = H
		q = I
		r = J
		S = e
		T = f
		z = g
		A = h
		B = i
		C = j
		D = k
		s = K
		t = L
		u = N
		v = O
		w = P
		x = Q
		y = R
		E = l
		F = n
		G = o
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if at == 0 {
		goto z
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	Z = a6
A:
	if n == 0 {
		goto m
	}
	au = l0 + 4
	a7 = Fn17141(m, au, n, k, Z)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 0 {
		goto C
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = 1
	ax = int32(uint32(a9)>>(uint(aw)%32)) & aw
D:
	if ax == 0 {
		goto m
	}
	Fn15026(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn15027(m, 8985883, 560, 8529892)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aa = 0
	Fn15028(m, 57, 183, aa, aa)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	U = aa
d:
	m.G0 = W + 16
	return U
n:
	U = 1
	goto d
l:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cb != 0 {
	}
E:
	goto n
e:
	Fn15026(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15027(m, 8968330, V, 8612418)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b
	Fn15028(m, 57, 252, 8909657, W)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	U = 0
	goto d
F:
	if s == 0 {
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = c
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = c
		goto c
	}
	V = 273
	goto e
b:
	H = p
	I = q
	J = r
	e = S
	f = T
	g = z
	h = A
	i = B
	j = C
	k = D
	K = s
	L = t
	N = u
	O = v
	P = w
	Q = x
	R = y
	l = E
	n = F
	o = G
	goto c
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch a0 - 107 {
	case 0:
		goto G
	default:
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	case 8:
		goto H
	}
x:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch aR - 101 {
	case 0:
		goto I
	default:
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	case 16:
		goto J
	}
w:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch aJ - 97 {
	case 0:
		goto K
	default:
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	case 17:
		goto L
	}
v:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aG != 101 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aH != 121 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aI != 0 {
		goto b
	}
	if r == 0 {
		H = p
		I = q
		J = c
		e = c
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 124
	goto e
u:
	aF = Fn28015(m, 8445725, b+1)
	a = m.M
	if aF != 0 {
		goto b
	}
	if x == 0 {
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = c
		R = y
		l = E
		n = c
		o = G
		goto c
	}
	V = 90
	goto e
t:
	aE = Fn28015(m, 8765625, b+1)
	a = m.M
	if aE != 0 {
		goto b
	}
	if y == 0 {
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = c
		l = c
		n = F
		o = G
		goto c
	}
	V = 79
	goto e
s:
	aD = Fn28015(m, 8636687, b+1)
	a = m.M
	if aD != 0 {
		goto b
	}
	if p == 0 {
		H = c
		I = q
		J = r
		e = S
		f = T
		g = c
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 68
	goto e
L:
	aQ = Fn28015(m, 8549722, b+2)
	a = m.M
	if aQ != 0 {
		goto b
	}
	if v == 0 {
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = c
		K = s
		L = t
		N = u
		O = c
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 183
	goto e
K:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aK != 114 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aL != 116 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aM != 121 {
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	switch aN - 117 {
	case 0:
		goto M
	case 1:
	default:
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	aP = Fn28015(m, 8636703, b+6)
	a = m.M
	if aP != 0 {
		goto b
	}
	if w == 0 {
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = c
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = c
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 168
	goto e
M:
	aO = Fn28015(m, 8636703, b+6)
	a = m.M
	if aO != 0 {
		goto b
	}
	if q == 0 {
		H = p
		I = c
		J = r
		e = S
		f = c
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 157
	goto e
J:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aT != 112 {
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aU != 112 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aV != 45 {
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if aW != 112 {
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	switch aX - 114 {
	case 0:
		goto N
	default:
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	case 3:
		goto O
	}
I:
	aS = Fn28015(m, 8483720, b+2)
	a = m.M
	if aS != 0 {
		goto b
	}
	if r == 0 {
		H = p
		I = q
		J = c
		e = c
		f = T
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 199
	goto e
O:
	aZ = Fn28015(m, 8636151, b+7)
	a = m.M
	if aZ != 0 {
		goto b
	}
	if t == 0 {
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = B
		j = c
		k = D
		K = s
		L = c
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 241
	goto e
N:
	aY = Fn28015(m, 8635856, b+7)
	a = m.M
	if aY != 0 {
		goto b
	}
	if u == 0 {
		H = p
		I = q
		J = r
		e = S
		f = T
		g = z
		h = A
		i = c
		j = C
		k = D
		K = s
		L = t
		N = c
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 230
	goto e
H:
	a2 = Fn28015(m, 8507673, b+2)
	a = m.M
	if a2 == 0 {
		goto F
	}
	goto b
G:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ap != 109 {
		goto P
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aq = a1
Q:
	if aq != 0 {
		goto b
	}
	if q == 0 {
		H = p
		I = c
		J = r
		e = S
		f = c
		g = z
		h = A
		i = B
		j = C
		k = D
		K = s
		L = t
		N = u
		O = v
		P = w
		Q = x
		R = y
		l = E
		n = F
		o = G
		goto c
	}
	V = 262
	goto e
P:
	aq = 109 - ap
	goto Q
a:
	return 0
z:
	Z = 0
	goto A
m:
	if e == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bd == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be == 0 {
		goto f
	}
	ab = l0 + 12
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	Fn15908(m, bf, 8985883, 430)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	bh = Fn15993(m, e, ab, ac, l0+16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		U = ac
		goto d
	}
f:
	if g == 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bj == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bk == 0 {
		goto g
	}
	ad = l0 + 20
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	Fn15908(m, bl, 8985883, 430)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	bn = Fn15993(m, g, ad, ae, l0+24)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		U = ae
		goto d
	}
g:
	if f == 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bp == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bq == 0 {
		goto h
	}
	af = l0 + 28
	br = *(*int32)(unsafe.Add(a, uint32(af)))
	Fn15908(m, br, 8985883, 430)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	bt = Fn15993(m, f, af, ag, l0+44)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		U = ag
		goto d
	}
h:
	if h == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bv == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bw == 0 {
		goto i
	}
	ah = l0 + 32
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	Fn15908(m, bx, 8985883, 430)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	bz = Fn15993(m, h, ah, ai, l0+48)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		U = ai
		goto d
	}
i:
	if o == 0 {
		goto o
	}
	bB = Fn15974(m, o, l0+72)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto o
	}
	U = 0
	goto d
B:
	U = 0
	goto d
C:
	ax = 0
	goto D
o:
	if j != 0 {
		goto R
	}
S:
	if i == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bJ == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bK == 0 {
		goto j
	}
	al = l0 + 40
	bL = *(*int32)(unsafe.Add(a, uint32(al)))
	Fn15908(m, bL, 8985883, 430)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	bN = Fn15993(m, i, al, am, l0+56)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		U = am
		goto d
	}
j:
	if l == 0 {
		U = 1
		goto d
	}
	an = 0
	bP = Fn16008(m, l, W+12)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		U = an
		goto d
	}
	if k != 0 {
		goto T
	}
U:
	bT = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = Fn15145(m, Z, bT, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if X == 0 {
		goto p
	}
	bW = Fn15168(m, X, 9067482)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto V
	}
	bY = Fn15168(m, X, 9067518)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		goto W
	}
	b0 = Fn15168(m, X, 9067495)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		goto X
	}
	b2 = Fn15168(m, X, 9067508)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		goto p
	}
	Y = 3
k:
	*(*int32)(unsafe.Add(a, uint32(W+4))) = Y
	Fn15124(m, X)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	az = 1
Y:
	if az == 0 {
		U = an
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aA = b9 << 4
	cc = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = cc
	ca = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ca
	goto n
R:
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bD == 0 {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bE == 0 {
		goto q
	}
	aj = l0 + 36
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	Fn15908(m, bF, 8985883, 430)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	bH = Fn15993(m, j, aj, ak, l0+52)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		U = ak
		goto d
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto S
T:
	bR = Fn16008(m, k, W+8)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		U = an
		goto d
	}
	goto U
p:
	Fn15026(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn15027(m, 8985883, 100, 8893827)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ay = 0
	Fn15028(m, 57, 145, ay, ay)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn15124(m, X)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	az = 0
	goto Y
V:
	Y = 0
	goto k
W:
	Y = 1
	goto k
X:
	Y = 2
	goto k
	goto E
}
func Fn19900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, bT, l, b, an, bU, d, n, t, C, bV, D, e, ao, ap, E int32
	var aq, ar, as, F, u, bW, at, bX, au, bY, G, av, aw, ax, ay, v int32
	var az, aA, bZ, b0, aB, aC, aD, H, b1, b2, f, b3, aE, b4, aF, aG int32
	var aH, aI, b5, aJ, aK, aL, b6, aM, aN, aO, b7, aP, aQ, b8, aR, aS int32
	var b9, aT, aU, ca, aV, aW, cb, cc, aX, w, I, J, cd, K, aY, g int32
	var aZ, a0, ce, a1, cf, a2, a3, a4, cg, ch, L, ci, cj, a5, a6, ck int32
	var cl, N, o, cm, cn, a7, a8, co, cp, cq, a9, cr, ba, cs, c, h int32
	var i, O, ct, P, j, bb, bc, Q, bd, be, bf, R, x, cu, bg, cv int32
	var bh, cw, S, bi, bj, bk, bl, y, bm, bn, cx, cy, bo, bp, bq, T int32
	var cz, cA, br, z, bs, A, cB, cC, U, cD, V, cE, W, cF, X, cG int32
	var Y, cH, Z, cI, aa, cJ, cK, cL, ab, bt, bu, ac, ad, p, ae, cM int32
	var af, bv, k, bw, bx, cN, by, cO, bz, bA, bB, cP, cQ, ag, cR, cS int32
	var bC, bD, cT, cU, ah, q, cV, cW, bE, bF, cX, cY, cZ, bG, c0, bH int32
	var bI, c1, bJ, bK, r, B, bL, bM, c2, bN, c3, bO, c4, c5, ai, aj int32
	var ak, bP, c6, c7, bQ, bR, c8, bS int32
	var c9, da, db, dc, dd, de, df, al, dg, dh, am, di, dj, dk, dl, dm int64
	s = 0
	bT = m.G0
	l = bT - 16
	m.G0 = l
	b = l0 + 56
	an = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if an != 0 {
		goto h
	}
	cs = m.G0
	c = cs - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if O&64 == 0 {
		goto i
	}
j:
	P = O & 7
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
	j = P ^ 15
	if P == 0 {
		T = s
		goto e
	}
	bb = 14
	bc = bb - j
	if uint32(bc) <= uint32(bb) {
		goto k
	}
	Q = 0
l:
	bd = Q + 1
	be = 3
	bf = bd & be
	if uint32(be) <= uint32(Q) {
		goto m
	}
	bk = s
	bl = j
n:
	y = bl + b
	bm = bk
	bn = bf
o:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(cy)
	bo = 1
	bp = (cx | bm) << 8
	bq = bn - bo
	if bq != 0 {
		y = y + bo
		bm = bp
		bn = bq
		goto o
	}
	T = bp
e:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(cA)
	if l3 == T|cz {
		goto p
	}
	bH = -1
q:
	m.G0 = c + 16
	bI = bH
r:
	if bI != 0 {
		goto d
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	bJ = 2
	if int32(uint32(c1)>>(uint(bJ)%32))&14+bJ == l5 {
		goto s
	}
	bK = 0
t:
	if bK == 0 {
		goto d
	}
	r = 0
	if l5 == r {
		goto u
	}
	if l5 != 1 {
		goto v
	}
	ak = r
	bP = r
w:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l+ak))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4+ak))))
	bQ = bP | (c6 ^ c7)
x:
	bR = bQ
y:
	if bR != 0 {
		goto d
	}
	bS = 1
z:
	m.G0 = l + 16
	return bS
d:
	Fn15911(m, l2, l3)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bS = 0
	goto z
h:
	bU = m.G0
	d = bU - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if C&64 == 0 {
		goto A
	}
B:
	D = C & 7
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
	e = D ^ 15
	if D == 0 {
		H = s
		goto f
	}
	ao = 14
	ap = ao - e
	if uint32(ap) <= uint32(ao) {
		goto C
	}
	E = 0
D:
	aq = E + 1
	ar = 3
	as = aq & ar
	if uint32(ar) <= uint32(E) {
		goto E
	}
	ax = s
	ay = e
F:
	v = ay + b
	az = ax
	aA = as
G:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(b0)
	aB = 1
	aC = (az | bZ) << 8
	aD = aA - aB
	if aD != 0 {
		v = v + aB
		az = aC
		aA = aD
		goto G
	}
	H = aC
f:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(b2)
	if l3 == H|b1 {
		goto H
	}
	ba = -1
I:
	m.G0 = d + 16
	bI = ba
	goto r
A:
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, b, l0+72, n)
	a = m.M
	bV = m.ExcPending
	if bV == 0 {
		goto B
	}
a:
	return 0
C:
	E = ap
	goto D
E:
	F = 0
J:
	u = e + b + F
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	at = 0
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(at)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	au = u + 2
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(at)
	G = F + 4
	if aq&-4 != G {
		F = G
		goto J
	}
	av = 8
	aw = (bW<<16 | bY<<(uint(av)%32) | bX) << (uint(av) % 32)
	if as == 0 {
		H = aw
		goto f
	}
	ax = aw
	ay = G + e
	goto F
H:
	f = int32(uint32(l3) >> 4)
	if f != 0 {
		goto K
	}
	if l3 == 0 {
		goto g
	}
	w = l3
	I = l2
	J = l1
L:
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, b, d, n)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	K = l0 + 72
	aY = 0
	if w != 1 {
		goto M
	}
	o = aY
N:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(o+J))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(o+d))))
	a7 = cm ^ cn
	*(*uint8)(unsafe.Add(a, uint32(o+I))) = uint8(a7)
	a8 = o + K
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cp = co ^ a7
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(cp)
O:
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, K, K, n)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
g:
	a9 = 16 - e
	if a9 != 0 {
		goto P
	}
Q:
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, b, d, n)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	da = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c9 ^ da
	db = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dc = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = db ^ dc
	ba = 0
	goto I
K:
	m.T0[an].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l1, l2, f, n, b, l0+72)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aE = l3 & 15
	if aE == 0 {
		goto g
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	aF = b4 + f&255
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aF)
	aG = 8
	aH = int32(uint32(f) >> (uint(aG) % 32))
	aI = int32(uint32(aF) >> (uint(aG) % 32))
	if aH|aI == 0 {
		goto b
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	aJ = b5 + (aI + aH&255)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(aJ)
	aK = int32(uint32(f) >> 16)
	aL = int32(uint32(aJ) >> 8)
	if aK|aL == 0 {
		goto b
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	aM = b6 + (aL + aK&255)
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aM)
	aN = int32(uint32(f) >> 24)
	aO = int32(uint32(aM) >> 8)
	if aN|aO == 0 {
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aP = b7 + (aN + aO)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aP)
	aQ = int32(uint32(aP) >> 8)
	if aQ == 0 {
		goto b
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	aR = aQ + b8
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aR)
	aS = int32(uint32(aR) >> 8)
	if aS == 0 {
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	aT = aS + b9
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aT)
	aU = int32(uint32(aT) >> 8)
	if aU == 0 {
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aV = aU + ca
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aV)
	aW = int32(uint32(aV) >> 8)
	if aW == 0 {
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	cc = cb + aW
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(cc)
b:
	aX = l3 & -16
	w = aE
	I = aX + l2
	J = l1 + aX
	goto L
M:
	g = aY
R:
	aZ = g + I
	a0 = g + J
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	a1 = g + d
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a2 = ce ^ cf
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(a2)
	a3 = g + b
	a4 = a3 + 16
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	ch = cg ^ a2
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(ch)
	L = 1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(a0+L))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(a1+L))))
	a5 = ci ^ cj
	*(*uint8)(unsafe.Add(a, uint32(aZ+L))) = uint8(a5)
	a6 = a3 + 17
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	cl = ck ^ a5
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(cl)
	N = g + 2
	if w&14 != N {
		g = N
		goto R
	}
	if w&1 == 0 {
		goto O
	}
	o = N
	goto N
P:
	base.MemoryFill(m, b+e, int32(0), a9)
	goto Q
i:
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, b, l0+72, h)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto j
k:
	Q = bc
	goto l
m:
	R = 0
S:
	x = R + (j + b)
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	bg = 0
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bg)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(x+3))))
	bh = x + 2
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(bg)
	S = R + 4
	if bd&-4 != S {
		R = S
		goto S
	}
	bi = 8
	bj = (cu<<16 | cw<<(uint(bi)%32) | cv) << (uint(bi) % 32)
	if bf == 0 {
		T = bj
		goto e
	}
	bk = bj
	bl = S + j
	goto n
p:
	if 16 <= uint32(l3) {
		goto T
	}
	ad = l2
	p = l3
	ae = l1
U:
	if p != 0 {
		goto V
	}
W:
	bG = 16 - j
	if bG != 0 {
		goto X
	}
Y:
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, b, c, h)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(O)
	dj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	dk = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dj ^ dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dl ^ dm
	bH = 0
	goto q
T:
	br = l0 + 72
	z = l2
	bs = l3
	A = l1
Z:
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, b, c, h)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	U = cC + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(U)
	if U&255 == U {
		goto c
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	V = cD + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(V)
	if V&255 == V {
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	W = cE + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(W)
	if W&255 == W {
		goto c
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	X = cF + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(X)
	if X&255 == X {
		goto c
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	Y = cG + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(Y)
	if Y&255 == Y {
		goto c
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	Z = cH + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(Z)
	if Z&255 == Z {
		goto c
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aa = cI + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aa)
	if aa&255 == aa {
		goto c
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	cK = cJ + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(cK)
c:
	dd = *(*int64)(unsafe.Add(a, uint32(A+8)))
	de = *(*int64)(unsafe.Add(a, uint32(c)))
	df = *(*int64)(unsafe.Add(a, uint32(A)))
	al = de ^ df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al ^ dg
	dh = *(*int64)(unsafe.Add(a, uint32(c)+8))
	am = dd ^ dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am ^ di
	*(*int64)(unsafe.Add(a, uint32(z))) = al
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = am
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, br, br, h)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ab = 16
	bt = z + ab
	bu = A + ab
	ac = bs - ab
	if 15 < uint32(ac) {
		z = bt
		bs = ac
		A = bu
		goto Z
	}
	ad = bt
	p = ac
	ae = bu
	goto U
V:
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, b, c, h)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	af = l0 + 72
	bv = 0
	if p != 1 {
		goto aa
	}
	q = bv
ab:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(q+ae))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(q+c))))
	bE = cV ^ cW
	*(*uint8)(unsafe.Add(a, uint32(q+ad))) = uint8(bE)
	bF = q + af
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	cY = cX ^ bE
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(cY)
ac:
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, af, af, h)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto W
aa:
	k = bv
ad:
	bw = k + ad
	bx = k + ae
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	by = k + c
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	bz = cN ^ cO
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(bz)
	bA = k + b
	bB = bA + 16
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	cQ = cP ^ bz
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(cQ)
	ag = 1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bx+ag))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(by+ag))))
	bC = cR ^ cS
	*(*uint8)(unsafe.Add(a, uint32(bw+ag))) = uint8(bC)
	bD = bA + 17
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	cU = cT ^ bC
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(cU)
	ah = k + 2
	if p&14 != ah {
		k = ah
		goto ad
	}
	if p&1 == 0 {
		goto ac
	}
	q = ah
	goto ab
X:
	base.MemoryFill(m, b+j, int32(0), bG)
	goto Y
s:
	if l5 != 0 {
		goto ae
	}
af:
	bK = l5
	goto t
ae:
	base.MemoryCopy(m, l, l0+72, l5)
	goto af
u:
	bR = 0
	goto y
v:
	B = r
	bL = r
ag:
	bM = l + B
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	bN = l4 + B
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	bO = 1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bM+bO))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bN+bO))))
	ai = bL | (c2 ^ c3) | (c4 ^ c5)
	aj = B + 2
	if l5&-2 != aj {
		B = aj
		bL = ai
		goto ag
	}
	if l5&1 == 0 {
		bQ = ai
		goto x
	}
	ak = aj
	bP = ai
	goto w
}
func Fn20338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, g, F, G, f, n, H, h, I, o, J, p, q, c, e int32
	var b, K, L, N, O, P, Q, R, r, S, i, s, j, t, T, U int32
	var V, k, u, l, v, W, X, w, x, y, z, A, B, C, Y, Z int32
	var aa, ab, D int32
	E = m.G0
	d = E - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n = Fn20402(m, F+f*56)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if n == 0 {
		goto e
	}
	D = n
f:
	m.G0 = d + 16
	return D
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = I + f
	if o <= 1 {
		goto g
	}
	p = 1
	q = 56
	c = h + (f|p)*q
	e = int32(uint32(o) >> (uint(p) % 32))
	b = h + f&65534*q
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = *(*int32)(unsafe.Add(a, uint32(g)+40))
	r = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, g, d+12, N, O, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if r < 0 {
		goto c
	}
	if r != 0 {
		goto d
	}
	if uint32(c) <= uint32(b) {
		goto d
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = 2
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = 56
	T = base.I32_div_s(b-j, t)
	*(*int32)(unsafe.Add(a, uint32(i+e<<(uint(s)%32)))) = T
	U = *(*int32)(unsafe.Add(a, uint32(i+(e^1)<<(uint(s)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	w = j + U*t
	x = j
	y = b
	z = i
i:
	A = int32(uint32(e) >> 1)
	if A != 0 {
		c = w
		e = A
		b = y
		goto h
	}
	B = x
	C = z
j:
	Y = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(B+Y*56)+24))
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.B2i32(Z == 0)
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+23)))
	D = ab
	goto f
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = h
	C = J
	goto j
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = 2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = 56
	W = base.I32_div_s(c-l, v)
	*(*int32)(unsafe.Add(a, uint32(k+e<<(uint(u)%32)))) = W
	X = *(*int32)(unsafe.Add(a, uint32(k+(e^1)<<(uint(u)%32))))
	w = c
	x = l
	y = l + X*v
	z = k
	goto i
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if V == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto a
}
func Fn20402(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, bp, bq, ae, aJ, aK, aL, aM, r, G, c, aN, aO, aP, aQ, br int64
	var af, aR, s, H, ag, ah, I, J, t, K, ai, aj, L, N, u, v int64
	var bs, aS, bt, bu, aT, bv, aU, j int64
	var bw, d, b, bx, aV, k, by, aW, f, bz, ak, aX, h, l, al, aY int32
	var w, O, P, bA, bB, bC, am, bD, g, bE, bF, e, bG, x, y, an int32
	var Q, bH, ao, ap, bI, bJ, aZ, a0, n, aq, R, a1, bK, a2, a3, bL int32
	var bM, bN, a4, S, a5, a6, ar, as, a7, bO, at, a8, au, i, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, av, T, z, aw, A, o, a9, B, ba, bb int32
	var bX, bY, bZ, b0, ax, ay, az, bc, U, V, W, b1, C, aA, D, p int32
	var bd, E, be, bf, b2, b3, b4, b5, aB, aC, aD, bg, X, Y, Z, b6 int32
	var bh, b7, q, aa, aE, F, bi, b8, b9, ca, cb, bj, bk, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, aF, aG, cm, bl, aH, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, aI, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, ab, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, bm int32
	var cU, bn, cV, bo, cW, cX, ac int32
	_, _, _, _, _, _, _, _ = cg, ci, cr, ct, cB, cD, cN, cP
	ad = 0
	bw = m.G0
	d = bw - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ad
	bp = *(*int64)(unsafe.Add(a, uint32(l0)))
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bq <= bp {
		goto h
	}
i:
	bn = Fn20404(m, l0, d+8)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if bn != 0 {
		ac = bn
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bo
	cW = Fn20405(m, l0, bo, l0+32)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ac = cW
b:
	m.G0 = d + 32
	return ac
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b != 0 {
		goto j
	}
k:
	bl = 0
l:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aH != 0 {
		goto m
	}
n:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aI != 0 {
		goto o
	}
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ab != 0 {
		goto q
	}
r:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	ac = bl
	goto b
s:
	cT = *(*int32)(unsafe.Add(a, uint32(b)))
	bm = Fn20403(m, cT, l0, b+32, aU)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if bm != 0 {
		ac = bm
		goto b
	}
	goto i
j:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	by = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aJ = base.I64_extend_i32_s(aW)
	f = Fn19930(m, aJ)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if f == 0 {
		goto t
	}
	aK = base.I64_rem_s(ae, aJ)
	aX = 0
	aL = ae - aK
	h = aW
	l = bx
	al = base.I32_wrap_i64(aK)
u:
	aY = b + 48
	aM = base.I64_extend_i32_s(h)
	w = al
	O = aX
	r = aL
	P = al
	G = ad
v:
	bA = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	am = bA + bC*56
	bD = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if bD == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(am)+20))
	c = base.I64_extend_i32_s(g)
	aN = c + (r + base.I64_extend_i32_s(w))
	aO = c
w:
	aP = aN + 1
	aQ = int64(uint64(aO) >> 7)
	if aQ != 0 {
		aN = aP
		aO = aQ
		goto w
	}
	br = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
	if ae+br < aP {
		goto c
	}
	if uint32(g) <= 127 {
		goto x
	}
	if uint32(g) <= 16383 {
		goto y
	}
	e = d + 22
	if uint64(c) <= 72057594037927935 {
		goto z
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(c)
	au = base.I32_wrap_i64(c)
	i = 128
	bP = int32(uint32(au)>>8) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(bP)
	bQ = int32(uint32(au)>>15) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(bQ)
	bR = int32(uint32(au)>>22) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(bR)
	bS = base.I32_wrap_i64(int64(uint64(c)>>29)) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bS)
	bT = base.I32_wrap_i64(int64(uint64(c)>>36)) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(bT)
	bU = base.I32_wrap_i64(int64(uint64(c)>>43)) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bU)
	bV = base.I32_wrap_i64(int64(uint64(c)>>50)) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bV)
	bW = base.I32_wrap_i64(int64(uint64(c)>>57)) | i
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bW)
	av = 9
A:
	if av <= 0 {
		U = w
		V = O
		I = r
		W = P
		J = G
		goto d
	}
	T = av
e:
	z = w
	aw = O
	A = T
	s = r
	o = P
	H = G
B:
	if aw != 0 {
		U = z
		V = aw
		I = s
		W = o
		J = H
		goto d
	}
	a9 = h - z
	if A < a9 {
		goto C
	}
	B = a9
D:
	if B != 0 {
		goto E
	}
F:
	ba = z + B
	if h == ba {
		goto G
	}
	ax = ba
	ay = 0
	ag = s
	az = o
	ah = H
H:
	bc = A - B
	if 0 < bc {
		z = ax
		aw = ay
		A = bc
		s = ag
		o = az
		H = ah
		goto B
	}
	U = ax
	V = ay
	I = ag
	W = az
	J = ah
d:
	if g <= 0 {
		X = U
		Y = V
		L = I
		Z = W
		N = J
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(am)+32))
	C = U
	aA = V
	D = g
	t = I
	p = W
	K = J
I:
	if aA != 0 {
		X = C
		Y = aA
		L = t
		Z = p
		N = K
		goto f
	}
	bd = h - C
	if D < bd {
		goto J
	}
	E = bd
K:
	if E != 0 {
		goto L
	}
M:
	be = C + E
	if h == be {
		goto N
	}
	aB = be
	aC = 0
	ai = t
	aD = p
	aj = K
O:
	bg = D - E
	if 0 < bg {
		C = aB
		aA = aC
		D = bg
		t = ai
		p = aD
		K = aj
		goto I
	}
	X = aB
	Y = aC
	L = ai
	Z = aD
	N = aj
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = Fn20338(m, b6, d+16)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if bh == 0 {
		w = X
		O = Y
		r = L
		P = Z
		G = N
		goto v
	}
	q = X
	aa = Y
	aE = bh
	u = L
	F = Z
	v = N
P:
	if aa == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u + base.I64_extend_i32_s(q)
	bu = *(*int64)(unsafe.Add(a, uint32(k)+80))
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = bu + v
	if f == 0 {
		aF = aa
		goto g
	}
	bk = aa
R:
	cc = *(*int32)(unsafe.Add(a, _consts[75]))
	if cc != 0 {
		goto S
	}
T:
	ck = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[ck].(func(*base.Module, int32))(m, f)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aF = bk
g:
	aT = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	bv = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	if aE != 0 {
		goto U
	}
	aG = aF
V:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if aU == aT {
		goto W
	}
X:
	if aG != 0 {
		bl = aG
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cm == 0 {
		goto s
	}
	goto k
a:
	return 0
t:
	ak = 0
	aX = 7
	aL = ad
	h = ak
	l = ak
	al = ak
	goto u
Y:
	q = w
	aa = O
	aE = 0
	u = r
	F = P
	v = G
	goto P
c:
	goto Y
x:
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(g)
	T = 1
	goto e
y:
	bE = g & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(bE)
	bF = int32(uint32(g)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(bF)
	T = 2
	goto e
z:
	bG = m.G0
	x = bG - 16
	af = c
	y = 1
	an = x + 3
	Q = 0
Z:
	bH = base.I32_wrap_i64(af) | 128
	*(*uint8)(unsafe.Add(a, uint32(Q+(x+6)))) = uint8(bH)
	ao = 1
	ap = Q + ao
	aR = int64(uint64(af) >> 7)
	if aR != 0 {
		af = aR
		y = y + ao
		an = an + ao
		Q = ap
		goto Z
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(x)+6)))
	bJ = bI & 127
	*(*uint8)(unsafe.Add(a, uint32(x)+6)) = uint8(bJ)
	aZ = y & 3
	a0 = 0
	if 4 <= uint32(y) {
		goto aa
	}
	a5 = Q
	a6 = a0
ab:
	ar = e + a6
	as = x + 6 + a5
	a7 = aZ
ac:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bO)
	at = 1
	a8 = a7 - at
	if a8 != 0 {
		ar = ar + at
		as = as - at
		a7 = a8
		goto ac
	}
ad:
	av = ap
	goto A
aa:
	n = an
	aq = a0
ae:
	R = e + aq
	a1 = 3
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(n+a1))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bK)
	a2 = 1
	a3 = 2
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(n+a3))))
	*(*uint8)(unsafe.Add(a, uint32(R+a2))) = uint8(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(n+a2))))
	*(*uint8)(unsafe.Add(a, uint32(R+a3))) = uint8(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(R+a1))) = uint8(bN)
	a4 = 4
	S = aq + a4
	if y&-4 != S {
		n = n - a4
		aq = S
		goto ae
	}
	if aZ == 0 {
		goto ad
	}
	a5 = S ^ -1 + ap
	a6 = S
	goto ab
C:
	B = A
	goto D
E:
	base.MemoryCopy(m, z+f, d+22+(T-A), B)
	goto F
G:
	bb = h - o
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32, int64) int32)(m, l, o+f, bb, base.I64_extend_i32_s(o)+s)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ax = 0
	ay = bZ
	ag = s + aM
	az = 0
	ah = H + base.I64_extend_i32_s(bb)
	goto H
J:
	E = D
	goto K
L:
	base.MemoryCopy(m, C+f, b1+(g-D), E)
	goto M
N:
	bf = h - p
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	b4 = m.T0[b3].(func(*base.Module, int32, int32, int32, int64) int32)(m, l, p+f, bf, base.I64_extend_i32_s(p)+t)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aB = 0
	aC = b4
	ai = t + aM
	aD = 0
	aj = K + base.I64_extend_i32_s(bf)
	goto O
Q:
	if f == 0 {
		goto af
	}
	if F < q {
		goto ag
	}
	bj = 0
	aS = v
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u + base.I64_extend_i32_s(q)
	bt = *(*int64)(unsafe.Add(a, uint32(k)+80))
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = bt + aS
	bk = bj
	goto R
af:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u + base.I64_extend_i32_s(q)
	bs = *(*int64)(unsafe.Add(a, uint32(k)+80))
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = bs + v
	aF = 0
	goto g
ag:
	bi = q - F
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32, int64) int32)(m, l, F+f, bi, u+base.I64_extend_i32_s(F))
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	bj = ca
	aS = v + base.I64_extend_i32_u(bi)
	goto ah
S:
	cd = *(*int32)(unsafe.Add(a, _consts[77]))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = 25704416
	ch = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = ch - ce
	ci = 25704452
	cj = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = cj - 1
	goto T
U:
	aG = aE
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	goto X
m:
	cn = *(*int32)(unsafe.Add(a, _consts[75]))
	if cn != 0 {
		goto ai
	}
aj:
	cv = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[cv].(func(*base.Module, int32))(m, aH)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto n
ai:
	co = *(*int32)(unsafe.Add(a, _consts[77]))
	cp = m.T0[co].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = 25704416
	cs = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = cs - cp
	ct = 25704452
	cu = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = cu - 1
	goto aj
o:
	cx = *(*int32)(unsafe.Add(a, _consts[75]))
	if cx != 0 {
		goto ak
	}
al:
	cF = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[cF].(func(*base.Module, int32))(m, aI)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto p
ak:
	cy = *(*int32)(unsafe.Add(a, _consts[77]))
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = 25704416
	cC = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = cC - cz
	cD = 25704452
	cE = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = cE - 1
	goto al
q:
	cH = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	Fn20298(m, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[75]))
	if cJ != 0 {
		goto am
	}
an:
	cR = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[cR].(func(*base.Module, int32))(m, ab)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto r
am:
	cK = *(*int32)(unsafe.Add(a, _consts[77]))
	cL = m.T0[cK].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = 25704416
	cO = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = cO - cL
	cP = 25704452
	cQ = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = cQ - 1
	goto an
}
func Fn20534(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b1, c, b, b2, b3, aE, b4, aF, b5, b6, aG, aH, b7, L, aI int32
	var N, O, b8, b9, ca, aJ, cb, aK, cc, cd, ce, cf, aL, cg, u, i int32
	var ch, aM, aN, P, ci, v, w, x, aO, aP, cj, aQ, aR, aS, ck, Q int32
	var cl, cm, cn, aT, co, cp, cq, R, y, aU, z, j, cr, S, T, cs int32
	var A, B, C, aV, aW, ct, aX, aY, aZ, cu, cv, a0, g, q, D, E int32
	var U, cw, cx, a1, cy, a2, a3, V, a4, a5, a6, W, cz, a7, cA, cB int32
	var a8, a9, ba, bb, bc, bd, be, F, cC, cD, X, Y, Z, bf, cE, cF int32
	var bg, bh, aa, r, bi, bj, bk, k, ab, o, ac, ad, bl, bm, bn, cG int32
	var s, bo, bp, G, cH, ae, af, ag, bq, cI, cJ, br, H, ah, bs, cK int32
	var cL, bt, bu, ai, bv, bw, bx, aj, by, cM, cN, bz, bA, bB, bC, bD int32
	var bE, bF, I, cO, cP, ak, al, am, bG, cQ, cR, bH, bI, an, bJ, bK int32
	var ao, bL, J, ap, aq, ar, as, at, bM, cS, au, cT, av, bN, cU, cV int32
	var bO, bP, t, cW, cX, cY, aw, cZ, bQ, ax, ay, az, c0, bR, l, c1 int32
	var bS, c2, aA, c3, aB, aC, aD, bT, c4, c5, bU, bV, bW, p, bX, c6 int32
	var c7, c8, c9, bY, bZ, da, K, b0, db, e, d, n, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, f int32
	_, _, _ = c6, dn, dp
	h = 0
	b1 = m.G0
	c = b1 - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+181)))
	if b2 != 0 {
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+77)))
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(b4)
	aF = l0 + 4
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+78)))
	if b6&1 == 0 {
		goto w
	}
x:
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 2 <= L {
		goto y
	}
z:
	if b5&1 == 0 {
		goto A
	}
B:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	if cd == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ce | 16
o:
	if l1 == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aL == 0 {
		f = c
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = Fn19943(m, cg, base.I64_extend_i32_u(u)+1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if i == 0 {
		f = c
		goto b
	}
	if u != 0 {
		goto F
	}
G:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(u+i))) = uint8(aM)
	aN = -1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(P)+uint32(_consts[80]))))
	if aM <= ci {
		g = i
		q = aN
		goto d
	}
	if P == 91 {
		goto H
	}
	v = P
I:
	w = 1
	x = i
J:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(w+i))))
	if v == aO {
		goto K
	}
	aQ = aO
	aR = w
L:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aQ)
	aS = 1
	w = aR + aS
	x = x + aS
	goto J
b:
	m.G0 = f + 16
	return
e:
	if d == 0 {
		f = n
		goto b
	}
	if e == 0 {
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(dc) <= uint32(d) {
		goto q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if uint32(dd) <= uint32(d) {
		goto M
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)+352))
	if uint32(d) < uint32(df) {
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = d
	f = n
	goto b
N:
	Fn19984(m, l0, 8896079, 0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	e = b
	d = k
	n = c
	goto e
f:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bM <= 0 {
		e = b
		d = J
		n = c
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = l0
	cT = l1
	av = bM
	bN = b
	cU = J
	cV = ap
	bO = aq
	bP = at
	t = h
	cW = ar
	cX = c
	cY = as
	aw = cS
O:
	if base.B2i32(bO != t)&base.B2i32(0 <= bO) != 0 {
		K = av
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	if bQ == 0 {
		K = av
		goto g
	}
	ax = int32(1) << (uint(t) % 32)
	ay = bQ
P:
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+43)))
	if c0 == 1 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bR == 0 {
		goto h
	}
	l = bR
Q:
	if base.B2i32(l == cV)|(base.B2i32(cT == 0)|base.B2i32(az == cW)) != 0 {
		goto i
	}
	if cY != 0 {
		goto R
	}
S:
	if bP == 0 {
		goto c
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(l)+52)))
	if bS == 0 {
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aA = 0
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+aA<<2)))
	aB = c3
	aC = bP
U:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if aD == bT {
		goto V
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[81]))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[81]))))
	if c4 != c5 {
		goto W
	}
X:
	bU = 1
	aB = aB + bU
	aC = aC + bU
	goto U
j:
	bl = Fn20122(m, b, k, o)
	a = m.M
	bm = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bm < bn {
		goto Y
	}
Z:
	ao = 0
aa:
	if ao == 0 {
		goto ab
	}
	bL = ao
ac:
	J = k
	ap = bL
	aq = ac
	ar = bl
	as = ad
	at = 0
	goto f
r:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a2 == 0 {
		goto ad
	}
	a3 = a2
	V = g + 1
	a4 = h
ae:
	a5 = (a4 + a3&223) * -1640531535
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if a6 != 0 {
		a3 = a6
		V = V + 1
		a4 = a5
		goto ae
	}
	W = a5
af:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+444))
	if a7 != 0 {
		goto ag
	}
	a9 = b + 436
	ba = b + 440
ah:
	bb = 25704900
	bc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if bc == 0 {
		aa = bb
		goto k
	}
	bd = ba
	be = bc
ai:
	F = *(*int32)(unsafe.Add(a, uint32(bd)))
	cC = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if W != cC {
		goto s
	}
	cD = *(*int32)(unsafe.Add(a, uint32(F)+12))
	X = cD
	Y = g
aj:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if Z == bf {
		goto ak
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[81]))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[81]))))
	if cE != cF {
		goto s
	}
al:
	bg = 1
	X = X + bg
	Y = Y + bg
	goto aj
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a1
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cy + 1
	f = c
	goto b
w:
	aG = 0
	aH = Fn20121(m, b, aG, aF, aG)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if aH != 0 {
		a1 = aH
		goto t
	}
	goto x
a:
	return
y:
	aI = 4
	N = L<<(uint(aI)%32) - aI
	O = L + 1
am:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+N)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+78)))
	if ca&1 == 0 {
		goto an
	}
ao:
	aK = O - 1
	if 2 < uint32(aK) {
		N = N - 16
		O = aK
		goto am
	}
	goto z
an:
	aJ = Fn20121(m, b, O-2, aF, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aJ != 0 {
		a1 = aJ
		goto t
	}
	goto ao
A:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cc & -2
	goto B
C:
	J = h
	ap = h
	aq = -1
	ar = h
	as = h
	at = 0
	goto f
d:
	D = 0
ap:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+g))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[82]))))
	if E == U {
		goto aq
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[81]))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[81]))))
	if cw != cx {
		goto r
	}
ar:
	D = D + 1
	goto ap
as:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if cl != 0 {
		goto at
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+180)))
	R = l1
	y = cq
au:
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if aU == 0 {
		f = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(R)+4))
	j = Fn19943(m, b, base.I64_extend_i32_u(z)+1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if j == 0 {
		f = c
		goto b
	}
	if z != 0 {
		goto av
	}
aw:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(z+j))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	cs = int32(*(*int8)(unsafe.Add(a, uint32(T)+uint32(_consts[80]))))
	if cs < S {
		goto ax
	}
ay:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(cv+y<<4)))
	if a0 != 0 {
		k = j
		ab = S
		o = a0
		ac = y
		ad = h
		goto j
	}
	g = j
	q = y
	goto d
D:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cf != 0 {
		goto as
	}
	goto E
F:
	base.MemoryCopy(m, i, aL, u)
	goto G
H:
	v = 93
	goto I
az:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ck)
	g = i
	q = aN
	goto d
K:
	aP = w + 1
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i+aP))))
	if cj != v {
		goto az
	}
	aQ = v
	aR = aP
	goto L
at:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+181)))
	if cm != 0 {
		goto aA
	}
	aT = Fn20547(m, Q, l1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if 0 <= aT {
		R = l2
		y = aT
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn19984(m, l0, 9031428, c)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	f = c
	goto b
aA:
	Fn19984(m, l0, 8802038, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	f = c
	goto b
av:
	base.MemoryCopy(m, j, aU, z)
	goto aw
ax:
	if T == 91 {
		goto aB
	}
	A = T
aC:
	B = 1
	C = j
aD:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B+j))))
	if A == aV {
		goto aE
	}
	aX = aV
	aY = B
aF:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aX)
	aZ = 1
	B = aY + aZ
	C = C + aZ
	goto aD
aB:
	A = 93
	goto aC
aG:
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cu)
	goto ay
aE:
	aW = B + 1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(j+aW))))
	if ct != A {
		goto aG
	}
	aX = A
	aY = aW
	goto aF
aq:
	if E != 0 {
		goto ar
	}
	goto r
ad:
	W = h
	goto af
ag:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+432))
	cB = base.I32_rem_u_s(W, cA)
	a8 = a7 + cB<<3
	a9 = a8
	ba = a8 + 4
	goto ah
k:
	r = base.B2i32(E == U)
	bi = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bi == 0 {
		goto aH
	}
	bj = 0
	bk = 20
	if bi+cz*bk != bk {
		J = g
		ap = bj
		aq = q
		ar = h
		as = r
		at = g
		goto f
	}
	k = g
	ab = r
	o = bj
	ac = q
	ad = r
	goto j
aI:
	aa = bb
	goto k
s:
	bh = be - 1
	if bh != 0 {
		bd = F
		be = bh
		goto ai
	}
	goto aI
ak:
	if Z != 0 {
		goto al
	}
	aa = F
	goto k
aH:
	k = g
	ab = r
	o = 0
	ac = q
	ad = r
	goto j
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = bm
aJ:
	bo = base.B2i32(uint32(s) < 2)
	bp = cG + (s^bo)<<4
	G = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if o == 0 {
		goto l
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bp)))
	ae = cH
	af = o
aK:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ag == bq {
		goto aL
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[81]))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[81]))))
	if cI != cJ {
		goto aM
	}
aN:
	br = 1
	ae = ae + br
	af = af + br
	goto aK
m:
	bK = s + 1
	if bK != bn {
		s = bK
		goto aJ
	}
	goto Z
l:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bt == 0 {
		goto aO
	}
	bu = bt
	ai = k + 1
	bv = 0
aP:
	bw = (bv + bu&223) * -1640531535
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bx != 0 {
		bu = bx
		ai = ai + 1
		bv = bw
		goto aP
	}
	aj = bw
aQ:
	by = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if by != 0 {
		goto aR
	}
	bA = G + 28
	bB = G + 32
aS:
	bC = 25704900
	bD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bD == 0 {
		an = bC
		goto n
	}
	bE = bB
	bF = bD
aT:
	I = *(*int32)(unsafe.Add(a, uint32(bE)))
	cO = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if aj != cO {
		goto u
	}
	cP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ak = cP
	al = k
aU:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if am == bG {
		goto aV
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[81]))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[81]))))
	if cQ != cR {
		goto u
	}
aW:
	bH = 1
	ak = ak + bH
	al = al + bH
	goto aU
aM:
	if bo != s {
		goto m
	}
	H = 0
aX:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[83]))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(H+o))))
	if ah == bs {
		goto aY
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[81]))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[81]))))
	if cK != cL {
		goto m
	}
aZ:
	H = H + 1
	goto aX
aL:
	if ag != 0 {
		goto aN
	}
	goto l
aY:
	if ah != 0 {
		goto aZ
	}
	goto l
aO:
	aj = 0
	goto aQ
aR:
	cM = *(*int32)(unsafe.Add(a, uint32(G)+24))
	cN = base.I32_rem_u_s(aj, cM)
	bz = by + cN<<3
	bA = bz
	bB = bz + 4
	goto aS
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if bJ != 0 {
		ao = bJ
		goto aa
	}
	goto m
a0:
	an = bC
	goto n
u:
	bI = bF - 1
	if bI != 0 {
		bE = I
		bF = bI
		goto aT
	}
	goto a0
aV:
	if am != 0 {
		goto aW
	}
	an = I
	goto n
ab:
	if base.B2i32(bl == 0)&(ab^1) != 0 {
		goto N
	}
	bL = 0
	goto ac
a1:
	e = bN
	d = cU
	n = cX
	goto e
g:
	b0 = t + 1
	if b0 < K {
		av = K
		t = b0
		aw = aw + 16
		goto O
	}
	goto a1
a2:
	da = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	K = da
	goto g
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bZ != 0 {
		ay = bZ
		goto P
	}
	goto a2
c:
	bY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if bY != 0 {
		l = bY
		goto Q
	}
	goto h
i:
	bW = *(*int32)(unsafe.Add(a, uint32(au)+120))
	if bW != 0 {
		goto a3
	}
	p = au
a4:
	bX = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if bX&ax != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p)+92)) = int32(int64(bX) | int64(ax))
	if t != 1 {
		goto v
	}
	c6 = Fn20002(m, p)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
v:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = int32(int64(c8) | int64(ax))
	Fn20574(m, au, l, -1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto c
R:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+56)))
	if c1&8 != 0 {
		goto i
	}
	goto S
W:
	bV = aA + 1
	if bV != bS {
		aA = bV
		goto T
	}
	goto c
V:
	if aD != 0 {
		goto X
	}
	goto i
a3:
	p = bW
	goto a4
p:
	dj = *(*int32)(unsafe.Add(a, _consts[75]))
	if dj != 0 {
		goto a5
	}
a6:
	dr = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[dr].(func(*base.Module, int32))(m, d)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	f = n
	goto b
q:
	dh = *(*int32)(unsafe.Add(a, uint32(e)+528))
	if dh == 0 {
		goto p
	}
	Fn19923(m, e, d)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	f = n
	goto b
M:
	de = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = d
	f = n
	goto b
a5:
	dk = *(*int32)(unsafe.Add(a, _consts[77]))
	dl = m.T0[dk].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = 25704416
	do = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = do - dl
	dp = 25704452
	dq = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = dq - 1
	goto a6
}
func Fn21662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, ar, as, X, y, g, d, j, e, z, at, au, av, Y, o, A int32
	var Z, B, C, D, E, aa, aw, ax, ay, ab, F, G, p, ac, H, I int32
	var J, az, aA, aB, q, K, aC, aD, aE, r, L, s, N, ad, t, k int32
	var aF, O, ae, l, aG, af, b, P, Q, R, ag, aH, ah, aI, aJ, h int32
	var aK, ai, aj, aL, n, S, u, v, w, aM, ak, aN, aO, aP, aQ, c int32
	var T, aR, al, aS, aT, f, am, U, i, an, ao, ap, x, aU int32
	var aV, aW, aX, aY, aq, V int64
	_ = aS
	W = 0
	ar = m.G0
	m.G0 = ar - 32
	as = m.G0
	if as < W {
		goto m
	}
	X = l4 + 1
	if 40 < uint32(X) {
		goto n
	}
	if l2 == 0 {
		goto o
	}
	y = l0 + 104
	g = l1
	d = l2
	j = W
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	z = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	switch at {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	default:
		i = z
	case 7:
		goto v
	case 8:
		ap = j
		goto w
	}
e:
	an = i + j
	ao = d - i
	if ao != 0 {
		g = g + i
		d = ao
		j = an
		goto p
	}
	ap = an
w:
	x = ap
f:
	aU = m.G0
	m.G0 = aU + 32
	return x
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	x = -1
	goto f
o:
	x = 0
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = V
	i = U
	goto e
b:
	U = 0
	V = 0
	goto g
a:
	if j != 0 {
		goto x
	}
	am = f
y:
	x = am
	goto f
c:
	switch c + 2 {
	case 0, 1:
		f = c
		goto a
	case 2:
		goto z
	default:
	}
	if uint32(c-268435456) < 2 {
		f = c
		goto a
	}
	i = c
	goto e
A:
	aP = Fn21663(m, l0, g, d, l3, X)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	c = aP
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 7
	U = z
	V = aq
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 2
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aO
	goto b
v:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aG == 0 {
		goto A
	}
	af = -1
	if 38 < l4 {
		f = af
		goto a
	}
	b = z
	P = 0
	Q = g
	R = d
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if (base.B2i32(uint32(ag) < uint32(aH))|P)&1 != 0 {
		goto C
	}
	n = ag
D:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if n == 0 {
		goto E
	}
	u = S - n
	if n == S {
		goto k
	}
	if u == 0 {
		goto k
	}
	base.MemoryCopy(m, y, n+y, u)
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	v = u
F:
	if 256 <= uint32(v) {
		goto G
	}
	w = Fn21663(m, l0, v+y, 256-v, l3, l4+2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	switch w + 2 {
	case 0, 1:
		goto H
	case 2:
		goto I
	default:
	}
	if 2 <= uint32(w-268435456) {
		goto J
	}
H:
	if b != 0 {
		goto K
	}
	ak = w
L:
	c = ak
	goto c
t:
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	O = base.I32_wrap_i64(aX)
	if uint32(O) <= 1 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 4
	goto b
i:
	L = Fn28022(m, r)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	s = base.I32_wrap_i64(aV)
	if uint32(s) < uint32(L) {
		goto N
	}
	N = s - L
	if 1 < uint32(N) {
		goto O
	}
	ad = N + 9352412
	t = 2 - N
P:
	if uint32(t) < uint32(d) {
		goto Q
	}
	k = d
R:
	if k != 0 {
		goto S
	}
T:
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = aW + base.I64_extend_i32_u(k)
	if t != 0 {
		i = k
		goto e
	}
O:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aF
	goto b
r:
	if e == 0 {
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	r = aE
	goto i
s:
	if e == 0 {
		goto U
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	A = 8816243
	Z = 12
	if o == 0 {
		goto V
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B == 0 {
		goto W
	}
	C = o + 1
	D = A
	E = Z
	aa = B
X:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[84]))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[84]))))
	if aw != ay {
		goto Y
	}
	ab = 1
	F = D + ab
	G = E - ab
	p = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if p == 0 {
		H = F
		I = p
		J = G
		goto l
	}
	ac = 1
	if E != ac {
		C = C + ac
		D = F
		E = G
		aa = p
		goto X
	}
	H = F
	I = p
	J = G
l:
	if J == 0 {
		goto Z
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[84]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[84]))))
	q = base.B2i32(az == aB)
j:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == 0 {
		r = K
		goto i
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if aC != 58 {
		r = K
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 2
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aD
	goto b
q:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if av&2 != 0 {
		goto aa
	}
	Y = 1
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = Y
	goto b
aa:
	Y = 4
	goto ab
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 3
	goto b
V:
	q = base.B2i32(o|A == 0) & 1
	goto j
W:
	H = A
	I = B
	J = Z
	goto l
Y:
	q = 0
	goto j
Z:
	q = 1
	goto j
N:
	ad = r + s
	t = L - s
	goto P
Q:
	k = t
	goto R
S:
	base.MemoryCopy(m, g, ad, k)
	goto T
M:
	ae = 2 - O
	if uint32(ae) < uint32(d) {
		goto ac
	}
	l = d
ad:
	if l != 0 {
		goto ae
	}
af:
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	U = l
	V = aY + base.I64_extend_i32_u(l)
	goto g
ac:
	l = ae
	goto ad
ae:
	base.MemoryCopy(m, g, O+9352412, l)
	goto af
ag:
	b = b + h
	Q = h + Q
	R = R - h
	goto h
C:
	ah = P & 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	h = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, R, ah, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	if h != 0 {
		goto ah
	}
	if ah != 0 {
		c = b
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	n = aL
	goto D
d:
	return 0
ah:
	ai = 2
	if uint32(ai) <= uint32(h+ai) {
		goto ag
	}
	if b != 0 {
		goto ai
	}
	aj = h
aj:
	c = aj
	goto c
ai:
	aj = b
	goto aj
E:
	v = S
	goto F
G:
	if b != 0 {
		c = b
		goto c
	}
	f = af
	goto a
J:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aN + w
	goto h
I:
	P = 1
	goto h
K:
	ak = b
	goto L
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 8
	T = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aR != 2 {
		f = T
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if al == 0 {
		f = T
		goto a
	}
	aS = Fn27952(m, al)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	f = T
	goto a
x:
	am = j
	goto y
}
func Fn21663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, o, R, b, C, p, f, d, j, g, D, S, T, w, E, k int32
	var q, F, G, H, I, l, r, x, y, J, n, z, s, U, K, V int32
	var t, h, L, N, i, W, X, Y, O, A, P, Z, aa, ab, ac, ad int32
	var ae, c, e, u int32
	var Q, af, ag, ah, ai, aj, ak, al, v, am int64
	B = l4 + 1
	if 40 < uint32(B) {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(o+1) < 2 {
		u = o
		goto d
	}
	if uint32(o-268435456) < 2 {
		u = o
		goto d
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	if Q == -1 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if af < Q {
		goto g
	}
	e = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = e
	u = e
d:
	return u
k:
	return -1
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch R - 2 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P == 0 {
		goto n
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if Z&4 == 0 {
		goto o
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ad = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, 1, l2, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto i
	}
	c = ad
e:
	switch c + 2 {
	case 0:
		u = c
		goto d
	case 1, 2:
		e = c
		goto a
	default:
	}
	if uint32(c-268435456) < 2 {
		e = c
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = am + base.I64_extend_i32_u(c)
	e = c
	goto a
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if W < 0 {
		goto q
	}
	Y = Fn27949(m, i)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if Y == 0 {
		A = O
		goto j
	}
	Fn27950(m, i)
	a = m.M
	A = O
j:
	if int32(uint32(A)>>4)&1 == 0 {
		goto h
	}
	e = 0
	goto a
m:
	if B == 40 {
		goto r
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = b + 12
	p = b - -64
	f = l1
	d = l2
	j = 0
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	D = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	switch S {
	case 0, 4:
		goto t
	default:
		h = D
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8:
		c = j
		goto e
	}
f:
	L = h + j
	N = d - h
	if N != 0 {
		f = f + h
		d = N
		j = L
		goto s
	}
	c = L
	goto e
r:
	e = -1
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	h = t
	goto f
c:
	t = 0
	v = 0
	goto b
w:
	if g == 0 {
		goto x
	}
	s = Fn21662(m, g, f, d, l3, l4+2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	switch s + 2 {
	case 0, 1:
		goto y
	case 2:
		goto z
	default:
	}
	if 2 <= uint32(s-268435456) {
		h = s
		goto f
	}
y:
	if j != 0 {
		goto A
	}
	K = s
B:
	c = K
	goto e
v:
	if g != 0 {
		goto C
	}
	ak = *(*int64)(unsafe.Add(a, uint32(p)+8))
	r = base.I32_wrap_i64(ak)
	if uint32(r) < 46 {
		goto D
	}
	x = r - 46
	if 4 <= uint32(x) {
		z = 0
		goto E
	}
	y = 4 - x
	J = x + 9352356
F:
	if uint32(y) < uint32(d) {
		goto G
	}
	n = d
H:
	if n != 0 {
		goto I
	}
J:
	al = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = al + base.I64_extend_i32_u(n)
	z = n
E:
	if z != 0 {
		h = z
		goto f
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 7
	goto c
u:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+72))
	w = base.I32_wrap_i64(ag)
	if uint32(w) <= 3 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 6
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 5
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	t = D
	v = 2
	goto b
L:
	E = 4 - w
	if uint32(E) < uint32(d) {
		goto M
	}
	k = d
N:
	if k != 0 {
		goto O
	}
P:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+72))
	t = k
	v = ah + base.I64_extend_i32_u(k)
	goto b
M:
	k = E
	goto N
O:
	base.MemoryCopy(m, f, w+9227311, k)
	goto P
C:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+72))
	q = base.I32_wrap_i64(ai)
	if uint32(q) <= 45 {
		goto Q
	}
	F = q - 46
	if 1 < uint32(F) {
		goto K
	}
	G = F + 9352412
	H = 48
R:
	I = H - q
	if uint32(I) < uint32(d) {
		goto S
	}
	l = d
T:
	if l != 0 {
		goto U
	}
V:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	t = l
	v = aj + base.I64_extend_i32_u(l)
	goto b
Q:
	G = q + C
	H = 46
	goto R
S:
	l = I
	goto T
U:
	base.MemoryCopy(m, f, G, l)
	goto V
D:
	y = 46 - r
	J = C + r
	goto F
G:
	n = y
	goto H
I:
	base.MemoryCopy(m, f, J, n)
	goto J
x:
	*(*int32)(unsafe.Add(a, uint32(p))) = 8
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 5
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	goto c
i:
	return 0
A:
	K = j
	goto B
q:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	A = X
	goto j
n:
	e = 0
	goto a
o:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aa == 0 {
		ab = 1
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ab)
		goto p
	}
	return -2
}
func Fn21780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a4, b, e, a5, a6, a7, Y, Z, aa, a8, D, ab, ac, a9, ba, ad int32
	var n, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, t, ae int32
	var E, af, o, bo, ag, bp, bq, br, ah, bs, bt, bu, bv, bw, bx, ai int32
	var by, F, aj, bz, G, bA, bB, ak, bC, bD, i, bE, bF, al, bG, u int32
	var am, bH, an, bI, j, ao, ap, H, I, bJ, aq, bK, J, bL, bM, h int32
	var bN, bO, K, bP, ar, bQ, bR, g, bS, bT, bU, bV, bW, bX, v, bY int32
	var as, bZ, b0, b1, b2, at, b3, b4, au, b5, av, b6, b7, aw, w, b8 int32
	var L, b9, ca, cb, cc, cd, ax, ay, ce, az, cf, cg, aA, ch, aB, ci int32
	var cj, ck, cl, cm, cn, co, f, cp, aC, aD, cq, cr, cs, N, ct, x int32
	var cu, cv, cw, cx, aE, cy, O, cz, cA, aF, aG, aH, cB, p, cC, aI int32
	var cD, cE, cF, cG, aJ, aK, y, cH, cI, cJ, aL, cK, aM, cL, cM, cN int32
	var P, aN, cO, Q, aO, cP, R, d, aP, S, cQ, aQ, cR, aR, cS, aS int32
	var aT, cT, aU, cU, cV, cW, cX, cY, cZ, c0, aV, c1, c2, c3, c4, k int32
	var aW, c5, c6, c int32
	var c7, T, c8, c9, z, aX, da, U, db, l, dc, A, dd, V, aY, W int64
	var aZ, X, de, a0, q, a1, a2, r, df, B, dg, C, s, a3 int64
	_, _, _, _, _ = bk, bP, cP, cX, c4
	a4 = m.G0
	b = a4 - 384
	m.G0 = b
	e = Fn21540(m, l0, 8394652)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(a6)
	if e == 0 {
		goto s
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2078)))
	if a7&1 != 0 {
		goto t
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if bS == 1 {
		goto u
	}
	bW = Fn12044(m, g, b+240)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	v = bW
v:
	if v == -1 {
		goto w
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+2200)) = U
	bY = *(*int32)(unsafe.Add(a, uint32(b)+264))
	as = base.B2i32(g == -1) | base.B2i32(bY&61440 == 16384)
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(as)
	db = *(*int64)(unsafe.Add(a, uint32(b)+288))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
	if bZ != 0 {
		goto h
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1023)))
	if b0 == 0 {
		goto h
	}
	b1 = Fn21959(m, l0, U)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto h
	}
	c = 0
b:
	m.G0 = b + 384
	return c
a:
	return 0
s:
	c = 2
	goto b
t:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = 47
	aa = Fn28014(m, Y, Z)
	a = m.M
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if a8 == Z {
		goto x
	}
	D = 0
y:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+239)) = uint8(ab)
	ac = 37
	if D == ab {
		c = ac
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if a9 == 0 {
		c = ac
		goto b
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+876))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	if c7 == 0 {
		goto z
	}
	ad = 268439553
A:
	n = Fn12042(m, Y, ad, b+80)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if n < 0 {
		goto B
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0)+1888))
	if T != -1 {
		goto C
	}
D:
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if c8 < 0 {
		goto E
	}
F:
	bn = m.G0
	t = bn - 16
	m.G0 = t
	ae = b + 180
	E = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = E
	af = b + 96
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == E {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	if ag == 0 {
		goto H
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+488)))
	if bq&64 != 0 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+240))
	if ah != 0 {
		goto J
	}
K:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	bx = *(*int32)(unsafe.Add(a, _consts[85]))
	ai = m.T0[bx].(func(*base.Module, int32) int32)(m, bw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(F)+240)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	if ai == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F)+244)) = aj
	G = F
M:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(G)+488)))
	bB = bA | 64
	*(*uint16)(unsafe.Add(a, uint32(G)+488)) = uint16(bB)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(ak)+240))
	*(*int32)(unsafe.Add(a, uint32(af))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(ak)+244))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bD
	i = 0
e:
	m.G0 = t + 16
	if i != 0 {
		K = i
		goto k
	}
N:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	al = Fn21902(m, l0, bE, bF, b+228, b+239)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if al != 0 {
		h = al
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if u == 0 {
		goto O
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if z != 0 {
		goto P
	}
	am = u
Q:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	j = am
	ao = bH
R:
	ap = 55
	H = Fn12027(m, n, ao, j)
	a = m.M
	I = 0
	bJ = base.B2i32(I <= H)
	if I <= H {
		goto S
	}
	aq = I
T:
	*(*int32)(unsafe.Add(a, uint32(b+232))) = aq
	if bJ == 0 {
		h = ap
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bK != j {
		h = ap
		goto c
	}
	if j != 0 {
		goto U
	}
V:
	J = Fn21775(m, l0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if J != 0 {
		h = J
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+239)))
	if bM&1 == 0 {
		goto N
	}
	h = J
c:
	if h != 0 {
		K = h
		goto k
	}
	bN = Fn21762(m, l0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	K = bN
k:
	bP = Fn12030(m, n)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+488)))
	bR = bQ & 65471
	*(*uint16)(unsafe.Add(a, uint32(ar)+488)) = uint16(bR)
	c = K
	goto b
x:
	D = aa
	goto y
z:
	ad = 268472320
	goto A
B:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	Fn21514(m, l0, 8752957, b+48)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	c = 23
	goto b
C:
	if 0 <= T {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = 0
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	bh = bg & -3
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(bh)
X:
	goto D
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = T
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	bf = be | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(bf)
	goto X
E:
	bi = Fn12044(m, n, b+240)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		c9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = c9
		goto F
	}
	bk = Fn12030(m, n)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	Fn21514(m, l0, 8567539, b - -64)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = 23
	goto b
G:
	Fn21514(m, l0, 8835511, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	i = 2
	goto e
H:
	Fn21514(m, l0, 9212301, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	i = 2
	goto e
I:
	Fn21514(m, l0, 8896240, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	i = 81
	goto e
J:
	bs = *(*int32)(unsafe.Add(a, uint32(o)+244))
	if uint32(ag) <= uint32(bs) {
		G = o
		goto M
	}
	bt = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[bt].(func(*base.Module, int32))(m, ah)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(bv)+240)) = 0
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	Fn21514(m, l0, 8540428, t)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	i = 27
	goto e
O:
	h = 0
	goto c
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = 0
	an = base.I32_wrap_i64(z)
	bI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	j = u - an
	ao = bI + an
	goto R
P:
	aX = base.I64_extend_i32_u(u)
	if z < aX {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = z - aX
	am = 0
	goto Q
S:
	aq = H
	goto T
U:
	da = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+1096)) = da + base.I64_extend_i32_u(j)
	Fn21841(m, l0+1112, j)
	a = m.M
	goto V
l:
	co = m.G0
	f = co - 32
	m.G0 = f
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if cp&2 == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
	if aC == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC
	aD = f + 12
	cq = Fn22190(m, aD, f+24, 9223372036854775807)
	a = m.M
	cr = Fn22188(m, aD, 45)
	a = m.M
	if cr != 0 {
		goto f
	}
	cs = Fn22190(m, f+12, f+16, 9223372036854775807)
	a = m.M
	if cs != 0 {
		goto Z
	}
	if cq != 0 {
		goto aa
	}
	aY = *(*int64)(unsafe.Add(a, uint32(f)+16))
	W = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if aY < W {
		goto f
	}
	aZ = aY - W
	if aZ == 9223372036854775807 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = aZ + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = W
i:
	N = 0
ab:
	m.G0 = f + 32
	if N != 0 {
		c = N
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if X < 0 {
		goto ac
	}
	q = X
ad:
	if 0 < q {
		goto ae
	}
	a1 = A
af:
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	if 0 < a2 {
		goto ag
	}
	r = a1
ah:
	x = base.B2i32(v != -1) & base.B2i32(0 < r)
	if x != 0 {
		goto ai
	}
	B = q
aj:
	if B != 0 {
		goto ak
	}
al:
	aI = Fn21726(m, l0, b+96, b+180)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if aI != 0 {
		k = aI
		goto d
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if cE == 0 {
		goto am
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = m.G0
	P = cN - 16
	m.G0 = P
	aN = Fn27799(m, cM, P+12, 25711556, 25711560, 1)
	a = m.M
	if aN == -1 {
		goto an
	}
	cO = *(*int32)(unsafe.Add(a, _consts[87]))
	Q = Fn27792(m, aN, cO, 67117060)
	a = m.M
	if Q == -1 {
		R = 0
		goto n
	}
	aO = Fn12049(m, Q)
	a = m.M
	if aO != 0 {
		R = aO
		goto n
	}
	cP = Fn12030(m, Q)
	a = m.M
	R = 0
n:
	d = R
ao:
	m.G0 = P + 16
	if d == 0 {
		goto ap
	}
	aP = Fn27765(m, d)
	a = m.M
	if aP != 0 {
		goto aq
	}
ar:
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn28045(m, cV)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn28045(m, cW)
	a = m.M
	Fn28045(m, d)
	a = m.M
	cX = Fn12030(m, cU)
	a = m.M
o:
	cY = Fn21762(m, l0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	k = cY
d:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+488)))
	c6 = c5 & 65503
	*(*uint16)(unsafe.Add(a, uint32(aW)+488)) = uint16(c6)
	c = k
	goto b
u:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	bU = Fn12073(m, bT, b+240)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	v = bU
	goto v
w:
	A = -1
	goto l
h:
	if as != 0 {
		goto as
	}
	l = db
at:
	if 0 <= l {
		goto au
	}
av:
	b7 = m.G0
	aw = 16
	w = b7 - aw
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = U
	b8 = Fn27850(m, w+8, b+180)
	a = m.M
	m.G0 = w + aw
	if b8 != 0 {
		goto aw
	}
	L = 43
ax:
	if L != 0 {
		c = L
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b9
	dc = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(b+20))) = base.I64_rotl(dc, int64(32))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cb + 1900
	cc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cd = *(*int32)(unsafe.Add(a, uint32(cc<<2)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	ax = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ax != 0 {
		goto ay
	}
	ay = 6
az:
	ce = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	az = b + 96
	cf = Fn21683(m, az, 80, 9351859, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aA = Fn21886(m, l0, 4, az, cf)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if aA != 0 {
		c = aA
		goto b
	}
	aB = Fn21886(m, l0, 4, 9352412, 2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if aB != 0 {
		c = aB
		goto b
	}
	if 0 <= l {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = 0
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	cm = cl & -5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(cm)
aB:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if cn&1 == 0 {
		A = l
		goto l
	}
	c = 0
	goto b
as:
	l = -1
	goto at
au:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	at = b + 96
	b3 = Fn21683(m, at, 80, 9351626, b+32)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	au = Fn21886(m, l0, 4, at, b3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if au != 0 {
		c = au
		goto b
	}
	av = Fn21886(m, l0, 4, 23806192, 22)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if av != 0 {
		c = av
		goto b
	}
	goto av
aw:
	L = 0
	goto ax
ay:
	ay = ax - 1
	goto az
aA:
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = l
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	ck = cj | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(ck)
	goto aB
f:
	N = 33
	goto ab
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = -1
	goto i
Z:
	dd = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = dd
	goto i
aa:
	V = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if V == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = 0 - V
	goto i
ac:
	if v != -1 {
		de = *(*int64)(unsafe.Add(a, uint32(b)+288))
		a0 = de + X
		*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = a0
		q = a0
		goto ad
	}
	Fn21514(m, l0, 9223607, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	c = 26
	goto b
p:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn28045(m, c2)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn28045(m, c3)
	a = m.M
	Fn28045(m, d)
	a = m.M
	c4 = Fn12030(m, c1)
	a = m.M
	k = aV
	goto d
aC:
	Fn21514(m, l0, 8609329, 0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c = 36
	goto b
ae:
	if A < q {
		goto aC
	}
	a1 = A - q
	goto af
ag:
	r = a2
	goto ah
ai:
	if 0 <= r {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = 0
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	cx = cw & -5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(cx)
aE:
	df = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	B = df
	goto aj
aD:
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = r
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	cv = cu | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(cv)
	goto aE
ak:
	aE = 36
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if cy != 0 {
		c = aE
		goto b
	}
	O = 0
	cz = base.B2i32(g < O)
	if g < O {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, _consts[46]))
	if cA <= g {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, _consts[47]))
	if aF == 0 {
		goto aF
	}
	aG = aF + g*20
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 0 <= aH {
		p = aH
		goto g
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if cB != 1 {
		p = g
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 8
	C = -1
j:
	if C != B {
		c = aE
		goto b
	}
	goto al
g:
	cC = Fn12009(m, p)
	a = m.M
	if cC != 0 {
		goto aG
	}
	dg = Fn27777(m, p, B, O)
	a = m.M
	C = dg
	goto j
q:
	if cz == 0 {
		p = g
		goto g
	}
	C = -1
	goto j
aF:
	p = g
	goto g
aG:
	*(*int32)(unsafe.Add(a, _consts[43])) = 70
	C = -1
	goto j
am:
	s = r
aH:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aJ = cG - 1
	if base.B2i32(s < base.I64_extend_i32_u(aJ))&x != 0 {
		goto aI
	}
	aK = aJ
aJ:
	y = Fn12026(m, g, cF, aK)
	a = m.M
	if y <= 0 {
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(cH+y))) = uint8(cI)
	if x&base.B2i32(s == 0) != 0 {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aL = Fn21886(m, l0, 1, cJ, y)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if aL != 0 {
		k = aL
		goto d
	}
	if x != 0 {
		goto aK
	}
	a3 = 0
aL:
	aM = Fn21775(m, l0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if aM == 0 {
		s = s - a3
		goto aH
	}
	k = aM
	goto d
aI:
	aK = base.I32_wrap_i64(s)
	goto aJ
aK:
	a3 = base.I64_extend_i32_u(y)
	goto aL
an:
	*(*int32)(unsafe.Add(a, _consts[43])) = 44
	d = 0
	goto ao
ap:
	k = 26
	goto d
aq:
	S = aP
aM:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if cQ != 46 {
		goto aN
	}
r:
	aU = Fn27765(m, d)
	a = m.M
	if aU != 0 {
		S = aU
		goto aM
	}
	goto ar
aN:
	aQ = S + 9
	cR = Fn28022(m, aQ)
	a = m.M
	aR = Fn21886(m, l0, 1, aQ, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if aR != 0 {
		aV = aR
		goto p
	}
	aS = 1
	aT = Fn21886(m, l0, aS, 9356698, aS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if aT != 0 {
		aV = aT
		goto p
	}
	goto r
	goto r
}
func Fn22402(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, bM, b, L, i, l, n, N, O, d, g, P, Q, R, S, T int32
	var e, v, h, j, o, f, bN, U, V, W, X, Y, k, w, Z, aa int32
	var x, ab, ac, ad, bO, bP, ae, bQ, af, bR, ag, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, ah, y, ai, b9 int32
	var z, aj, ca, ak, cb, al, am, an, ao, ap, cc, aq, ar, as, at, cd int32
	var A, B, C, au, av, aw, ax, ce, ay, az, aA, aB, aC, D, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, cf, a9 int32
	var cg, ba, ch, bb, ci, bc, cj, bd, ck, be, cl, bf, cm, bg, cn, bh int32
	var co, bi, cp, bj, cq, bk, cr, bl, cs, E, p, q, bm, bn, bo, F int32
	var r, ct, bp, cu, cv, G, cw, cx, cy, bq, cz, cA, br, bs, bt, H int32
	var bu, cB, cC, I, bv, bw, bx, s, t, by, bz, cD, J, bA, bB, bC int32
	var cE, bD, cF, bE, bF, cG, bG, K, bH, bI, bJ, cH, bK, bL, cI int32
	var u, cJ, cK int64
	_ = bN
	c = 0
	bM = m.G0
	b = bM - 3312
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = u
	*(*uint16)(unsafe.Add(a, uint32(b)+3296)) = uint16(c)
	L = 1028
	base.MemoryFill(m, b+2080, c, L)
	base.MemoryFill(m, b, int32(255), L)
	*(*int32)(unsafe.Add(a, uint32(l2)+1024)) = 1
	i = c
	l = l2
	n = c
d:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if N != 0 {
		goto e
	}
	d = n
f:
	if i == 256 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if az != 0 {
		goto h
	}
	aC = d
i:
	i = i + 2
	l = l + 8
	n = aC
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+3124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3128)) = D
	aT = D + aS
	*(*int32)(unsafe.Add(a, uint32(b)+3132)) = aT
	aU = aT + aR
	*(*int32)(unsafe.Add(a, uint32(b)+3136)) = aU
	aV = aU + aQ
	*(*int32)(unsafe.Add(a, uint32(b)+3140)) = aV
	aW = aV + aP
	*(*int32)(unsafe.Add(a, uint32(b)+3144)) = aW
	aX = aW + aO
	*(*int32)(unsafe.Add(a, uint32(b)+3148)) = aX
	aY = aX + aN
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = aY
	aZ = aY + aM
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = aZ
	a0 = aZ + aL
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = a0
	a1 = a0 + aK
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = a1
	a2 = a1 + aJ
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = a2
	a3 = a2 + aI
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = a3
	a4 = a3 + aH
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = a4
	a5 = a4 + aG
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = a5
	a6 = a5 + aF
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = a6
	a7 = a6 + aE
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = a7
	a8 = a7 + aD
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = a8
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3282)))
	a9 = a8 + cf
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = a9
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3283)))
	ba = a9 + cg
	*(*int32)(unsafe.Add(a, uint32(b)+3200)) = ba
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3284)))
	bb = ba + ch
	*(*int32)(unsafe.Add(a, uint32(b)+3204)) = bb
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3285)))
	bc = bb + ci
	*(*int32)(unsafe.Add(a, uint32(b)+3208)) = bc
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3286)))
	bd = bc + cj
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = bd
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3287)))
	be = bd + ck
	*(*int32)(unsafe.Add(a, uint32(b)+3216)) = be
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3288)))
	bf = be + cl
	*(*int32)(unsafe.Add(a, uint32(b)+3220)) = bf
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3289)))
	bg = bf + cm
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = bg
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3290)))
	bh = bg + cn
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = bh
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3291)))
	bi = bh + co
	*(*int32)(unsafe.Add(a, uint32(b)+3232)) = bi
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3292)))
	bj = bi + cp
	*(*int32)(unsafe.Add(a, uint32(b)+3236)) = bj
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3293)))
	bk = bj + cq
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = bk
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3294)))
	bl = bk + cr
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = bl
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3295)))
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = bl + cs
	E = b + 3296
	p = 32
k:
	q = b + 3264 + p
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bm != 0 {
		goto l
	}
m:
	bs = 1
	if 17 < uint32(p) {
		E = E - bs
		p = p - bs
		goto k
	}
	bt = b + 3281
n:
	H = bt - 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bu == 0 {
		bt = H
		goto n
	}
	cB = bu - 1
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(cB)
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = cK
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3280)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(cC)
	if d < 2 {
		goto a
	}
	I = l1 + 17
	bv = 0
	if d != 2 {
		goto o
	}
	bH = bv
p:
	bI = 2
	bJ = bH << (uint(bI) % 32)
	cH = *(*int32)(unsafe.Add(a, uint32(bJ+(b+2080))))
	bK = b + 3120 + cH<<(uint(bI)%32)
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	cI = *(*int32)(unsafe.Add(a, uint32(b+1040+bJ)))
	*(*uint8)(unsafe.Add(a, uint32(I+bL))) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL + 1
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+276)) = 0
	m.G0 = b + 3312
	return
e:
	O = n << 2
	*(*int32)(unsafe.Add(a, uint32(l2+O))) = N
	*(*int32)(unsafe.Add(a, uint32(b+1040+O))) = i
	d = n + 1
	goto f
b:
	goto j
g:
	g = 0
	if d <= g {
		D = g
		aD = g
		aE = g
		aF = g
		aG = c
		aH = c
		aI = c
		aJ = c
		aK = c
		aL = c
		aM = c
		aN = c
		aO = c
		aP = c
		aQ = c
		aR = c
		aS = c
		goto b
	}
	P = 1000000000
	Q = P
	R = -1
	S = g
	T = P
q:
	e = Q
	v = R
	h = S
	j = -1
	o = T
c:
	f = *(*int32)(unsafe.Add(a, uint32(l2+h<<2)))
	if f <= o {
		goto r
	}
	Y = e
	k = v
	w = j
	Z = o
s:
	aa = h + 1
	if aa != d {
		e = Y
		v = k
		h = aa
		j = w
		o = Z
		goto c
	}
	if k < 0 {
		goto t
	}
	ah = 2
	y = w << (uint(ah) % 32)
	ai = l2 + y
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	z = k << (uint(ah) % 32)
	aj = l2 + z
	ca = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = b9 + ca
	ak = b + 2080 + y
	cb = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cb + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = 1000000001
	al = y + b
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 0 <= am {
		goto u
	}
	as = al
v:
	*(*int32)(unsafe.Add(a, uint32(as))) = k
	at = b + 2080 + z
	cd = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cd + 1
	A = 0
	B = 1000000000
	C = -1
	au = *(*int32)(unsafe.Add(a, uint32(b+z)))
	if au < A {
		e = B
		v = C
		h = A
		j = C
		o = B
		goto c
	}
	av = au
w:
	aw = av << 2
	ax = aw + (b + 2080)
	ce = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ce + 1
	ay = *(*int32)(unsafe.Add(a, uint32(aw+b)))
	if 0 <= ay {
		av = ay
		goto w
	}
	Q = 1000000000
	R = C
	S = A
	T = B
	goto q
r:
	bN = base.B2i32(e < f)
	if e < f {
		goto x
	}
	U = e
y:
	if e < f {
		goto z
	}
	V = j
A:
	if e < f {
		goto B
	}
	W = h
C:
	if f < e {
		goto D
	}
	X = e
E:
	Y = X
	k = V
	w = W
	Z = U
	goto s
x:
	U = f
	goto y
z:
	V = h
	goto A
B:
	W = j
	goto C
D:
	X = f
	goto E
t:
	x = b + 2080
	ab = d
F:
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 33 <= ac {
		goto G
	}
H:
	ae = b + 3264 + ac
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	af = 1
	bR = bQ + af
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bR)
	ag = ab - af
	if ag != 0 {
		x = x + 4
		ab = ag
		goto F
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3281)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3280)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3279)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3278)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3277)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3276)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3275)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3274)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3273)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3272)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3271)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3270)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3269)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3268)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3267)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3266)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3265)))
	D = b8
	aD = bS
	aE = bT
	aF = bU
	aG = bV
	aH = bW
	aI = bX
	aJ = bY
	aK = bZ
	aL = b0
	aM = b1
	aN = b2
	aO = b3
	aP = b4
	aQ = b5
	aR = b6
	aS = b7
	goto b
G:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = 39
	bO = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.T0[bO].(func(*base.Module, int32))(m, l0)
	a = m.M
	bP = m.ExcPending
	if bP == 0 {
		goto H
	}
	return
u:
	an = am
I:
	ao = an << 2
	ap = ao + (b + 2080)
	cc = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cc + 1
	aq = ao + b
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 0 <= ar {
		an = ar
		goto I
	}
	as = aq
	goto v
h:
	aA = d << 2
	*(*int32)(unsafe.Add(a, uint32(l2+aA))) = az
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(b+1040+aA))) = i + aB
	aC = d + aB
	goto i
l:
	bn = q - 1
	bo = bm
J:
	F = E
K:
	r = F - 1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(F-2))))
	if ct == 0 {
		F = r
		goto K
	}
	bp = 2
	cu = bo - bp
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(cu)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	G = 1
	cw = cv + G
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(cw)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	cy = cx + bp
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cy)
	bq = r - G
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	cA = cz - G
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(cA)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if br != 0 {
		bo = br
		goto J
	}
	goto m
o:
	bw = 1
	bx = d - bw
	s = b + 1040
	t = b + 2080
	by = bv
L:
	bz = b + 3120
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	J = 2
	bA = bz + cD<<(uint(J)%32)
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB + bC
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*uint8)(unsafe.Add(a, uint32(bB+I))) = uint8(cE)
	bD = 4
	cF = *(*int32)(unsafe.Add(a, uint32(t+bD)))
	bE = bz + cF<<(uint(J)%32)
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF + bC
	cG = *(*int32)(unsafe.Add(a, uint32(s+bD)))
	*(*uint8)(unsafe.Add(a, uint32(bF+I))) = uint8(cG)
	bG = 8
	K = by + J
	if bx&-2 != K {
		s = s + bG
		t = t + bG
		by = K
		goto L
	}
	if bx&bw == 0 {
		goto a
	}
	bH = K
	goto p
}
func Fn22771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var br, u, bs, bt, bu, bv, G, j, c, bw, h, v, d, k, z, bx int32
	var w, by, A, H, bz, B, bA, C, I, J, K, L, bB, bC, N, O int32
	var bD, bE, x, P, Q, bF, bG, l, bH, bI, n, R, S, bJ, bK, o int32
	var T, U, V, bL, bM, p, W, X, e, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, i, D, bN, f, q int32
	var aG, r, aH, s, aI, aJ, t, aK, aL, E, F, aM, aN, aO, bO, y int32
	var b, aP, aQ, aR, aS, g, bP, bQ, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, bR, bS, a2, a3, a4, a5, a6, bT, bU, a7, a8, a9, ba, bV, bW int32
	var bb, bc, bd, be, bf, bg, bX, bY, bh, bi, bj, bk, bZ, b0, bl, bm int32
	var bn, b1, b2, bo, bp, b3, b4, bq int32
	br = m.G0
	u = br - 512
	m.G0 = u
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+124))
	if bu == 8 {
		bv = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if bv == 12 {
			G = 16
		} else {
			G = 1
		}
		j = G
	} else {
		j = 1
	}
	c = bs + 4096
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	v = 0
	for {
		d = v + u
		k = v + bw
		z = -64
		bx = *(*int32)(unsafe.Add(a, uint32(k-z)))
		w = 32
		by = int32(*(*int16)(unsafe.Add(a, uint32(h+w))))
		A = bx * (j * by)
		H = 192
		bz = *(*int32)(unsafe.Add(a, uint32(k+H)))
		B = 96
		bA = int32(*(*int16)(unsafe.Add(a, uint32(h+B))))
		C = bz * (j * bA)
		I = A - C
		J = I * 11363
		K = J + C*20995
		L = 128
		bB = *(*int32)(unsafe.Add(a, uint32(k+L)))
		bC = int32(*(*int16)(unsafe.Add(a, uint32(h-z))))
		N = bB * (j * bC)
		O = N * 10703
		bD = *(*int32)(unsafe.Add(a, uint32(k)))
		bE = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		x = bD*(j<<13*bE) | 2048
		P = O + x
		Q = K + P
		bF = *(*int32)(unsafe.Add(a, uint32(k+B)))
		bG = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		l = bF * (j * bG)
		bH = *(*int32)(unsafe.Add(a, uint32(k+w)))
		bI = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		n = bH * (j * bI)
		R = (l + n) * 11086
		S = 160
		bJ = *(*int32)(unsafe.Add(a, uint32(k+S)))
		bK = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		o = bJ * (j * bK)
		T = o + n
		U = T * 10217
		V = 224
		bL = *(*int32)(unsafe.Add(a, uint32(k+V)))
		bM = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		p = bL * (j * bM)
		W = (p + n) * 8956
		X = R + n*-18730 + U + W
		e = 12
		*(*int32)(unsafe.Add(a, uint32(d+480))) = (Q - X) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d))) = (Q + X) >> (uint(e) % 32)
		Y = I * 2260
		Z = Y + A*7373
		aa = N * 4433
		ab = aa + x
		ac = Z + ab
		ad = p + l
		ae = ad * -5461
		af = (o + l) * 1136
		ag = ae + (R + l*589 + af)
		*(*int32)(unsafe.Add(a, uint32(d+448))) = (ac - ag) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+w))) = (ac + ag) >> (uint(e) % 32)
		ah = (p + o) * -11086
		ai = af + o*-9222 + U + ah
		aj = J + A*-4926
		ak = x - aa
		al = aj + ak
		*(*int32)(unsafe.Add(a, uint32(d-z))) = (ai + al) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+416))) = (al - ai) >> (uint(e) % 32)
		am = ae + p*8728 + W + ah
		an = Y + C*-4176
		ao = x - O
		ap = an + ao
		*(*int32)(unsafe.Add(a, uint32(d+B))) = (am + ap) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+384))) = (ap - am) >> (uint(e) % 32)
		aq = (n - p) * 7350
		ar = ad * -10217
		as = 3363
		at = (p - o) * as
		au = aq + (ar + p*25733) + at
		av = ao - an
		*(*int32)(unsafe.Add(a, uint32(d+L))) = (au + av) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+352))) = (av - au) >> (uint(e) % 32)
		aw = (o - l) * 11529
		ax = T * 5461
		ay = aw + o*-6278 + ax + at
		az = ak - aj
		*(*int32)(unsafe.Add(a, uint32(d+S))) = (ay + az) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+320))) = (az - ay) >> (uint(e) % 32)
		aA = (n - l) * as
		aB = aA + l*16154 + aw + ar
		aC = ab - Z
		*(*int32)(unsafe.Add(a, uint32(d+H))) = (aB + aC) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+288))) = (aC - aB) >> (uint(e) % 32)
		aD = aA + n*-15038 + ax + aq
		aE = P - K
		*(*int32)(unsafe.Add(a, uint32(d+V))) = (aD + aE) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+256))) = (aE - aD) >> (uint(e) % 32)
		aF = v + 4
		if aF != w {
			h = h + 2
			v = aF
			continue
		}
		break
		break
	}
	i = u
	D = 0
	for {
		bN = *(*int32)(unsafe.Add(a, uint32(l3+D)))
		f = bN + l4<<1
		q = *(*int32)(unsafe.Add(a, uint32(i+12)))
		aG = 4
		r = *(*int32)(unsafe.Add(a, uint32(i+aG)))
		aH = (q + r) * 11086
		s = *(*int32)(unsafe.Add(a, uint32(i+20)))
		aI = s + r
		aJ = aI * 10217
		t = *(*int32)(unsafe.Add(a, uint32(i+28)))
		aK = (t + r) * 8956
		aL = aH + r*-18730 + aJ + aK
		E = *(*int32)(unsafe.Add(a, uint32(i+8)))
		F = *(*int32)(unsafe.Add(a, uint32(i+24)))
		aM = E - F
		aN = aM * 11363
		aO = aN + F*20995
		bO = *(*int32)(unsafe.Add(a, uint32(i)))
		y = bO<<13 + 65536
		b = 16
		aP = *(*int32)(unsafe.Add(a, uint32(i+b)))
		aQ = aP * 10703
		aR = y + aQ
		aS = aO + aR
		g = 32766
		bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aL+aS)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bP)
		bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aS-aL)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+30)) = uint16(bQ)
		aT = q + t
		aU = aT * -5461
		aV = (q + s) * 1136
		aW = aU + (aH + q*589 + aV)
		aX = aM * 2260
		aY = aX + E*7373
		aZ = aP * 4433
		a0 = y + aZ
		a1 = aY + a0
		bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aW+a1)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(bR)
		bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(a1-aW)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(bS)
		a2 = (s + t) * -11086
		a3 = aV + s*-9222 + aJ + a2
		a4 = aN + E*-4926
		a5 = y - aZ
		a6 = a4 + a5
		bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(a3+a6)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bT)
		bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(a6-a3)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+26)) = uint16(bU)
		a7 = aU + t*8728 + aK + a2
		a8 = aX + F*-4176
		a9 = y - aQ
		ba = a8 + a9
		bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(a7+ba)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(bV)
		bW = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(ba-a7)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(bW)
		bb = (r - t) * 7350
		bc = aT * -10217
		bd = 3363
		be = (t - s) * bd
		bf = bb + (bc + t*25733) + be
		bg = a9 - a8
		bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(bf+bg)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(bX)
		bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(bg-bf)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+22)) = uint16(bY)
		bh = (s - q) * 11529
		bi = aI * 5461
		bj = bh + s*-6278 + bi + be
		bk = a5 - a4
		bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(bj+bk)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(bZ)
		b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(bk-bj)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(b0)
		bl = (r - q) * bd
		bm = bl + q*16154 + bh + bc
		bn = a0 - aY
		b1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(bm+bn)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(b1)
		b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(bn-bm)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(b2)
		bo = bl + r*-15038 + bi + bb
		bp = aR - aO
		b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(bo+bp)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(b3)
		b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(bp-bo)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(b4)
		bq = D + aG
		if bq != 64 {
			i = i + 32
			D = bq
			continue
		}
		break
		break
	}
	m.G0 = u + 512
	return
}
func Fn22895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bX, p, bY, bZ, b0, b1, av, b2, aw, h, b, w, ax, x, y, z int32
	var A, ay, B, az, C, aA, aB, aC, aD, q, aE, aF, aG, aH, b3, aI int32
	var D, b4, aJ, i, aK, b5, aL, j, c, E, aM, F, G, H, I, aN int32
	var J, aO, K, aP, aQ, aR, aS, r, aT, aU, aV, aW, b6, aX, b7, L int32
	var N, aY, b8, aZ, k, d, O, a0, P, Q, R, S, a1, T, a2, U int32
	var a3, a4, a5, a6, s, a7, a8, a9, ba, b9, bb, ca, bc, V, bd, be int32
	var cb, bf, l, e, W, bg, X, Y, Z, aa, bh, ab, bi, ac, bj, bk int32
	var bl, bm, t, bn, bo, bp, bq, cc, br, cd, ad, ae, bs, ce, bt, n int32
	var f, af, bu, ag, ah, ai, aj, bv, ak, bw, al, bx, by, bz, bA, u int32
	var bB, bC, bD, bE, cf, bF, cg, bG, am, bH, bI, ch, bJ, o, g, an int32
	var bK, ao, ap, aq, ar, bL, as, bM, at, bN, bO, bP, bQ, v, bR, bS int32
	var bT, bU, ci, bV, cj, au, bW, ck int32
	bX = m.G0
	p = bX - 16
	m.G0 = p
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bY&8 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if av == 127 {
		goto c
	}
	D = av
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+101)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aJ = b4 & -12
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(aJ)
	i = l0 + 100
	aK = D + 1
	if aK&255 == 127 {
		goto e
	}
	L = aJ
	N = aK
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
	aY = N + 1
	if aY&255 == 127 {
		goto g
	}
	bc = L
	V = aY
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+105)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l4
	bd = bc & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bd)
	be = V + 1
	if be&255 == 127 {
		goto i
	}
	ad = bd
	ae = be
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(l0)+111)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l5
	bs = ae + 1
	if bs&255 == 127 {
		goto k
	}
	bG = ad
	am = bs
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l6
	bH = bG & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bH)
	bI = am + 1
	if bI&255 == 127 {
		goto m
	}
	au = bI
	bW = bH
n:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint32(l0)+113)) = uint8(au)
	ck = au + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(ck)
	m.G0 = p + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	m.T0[b0].(func(*base.Module, int32, int32))(m, l0, p+12)
	a = m.M
	b1 = m.ExcPending
	if b1 == 0 {
		goto b
	}
	return
c:
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(b2)
	aw = 0
o:
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	b = 0
	w = 127
	ax = -1
p:
	x = l0 + b
	y = int32(*(*int8)(unsafe.Add(a, uint32(x+102))))
	z = int32(*(*int8)(unsafe.Add(a, uint32(x+101))))
	A = int32(*(*int8)(unsafe.Add(a, uint32(x+100))))
	ay = base.B2i32(h < A) & base.B2i32(A < w)
	if ay != 0 {
		goto q
	}
	B = w
r:
	az = base.B2i32(h < z) & base.B2i32(z < B)
	if az != 0 {
		goto s
	}
	C = B
t:
	aA = base.B2i32(h < y) & base.B2i32(y < C)
	if aA != 0 {
		goto u
	}
	aB = C
v:
	if ay != 0 {
		goto w
	}
	aC = ax
x:
	if az != 0 {
		goto y
	}
	aD = aC
z:
	if aA != 0 {
		goto A
	}
	q = aD
B:
	aE = b + 3
	if aE != 24 {
		b = aE
		w = aB
		ax = q
		goto p
	}
	if q < 0 {
		aI = h
		goto C
	}
	aF = 1
	aG = h + aF
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(q+(l0+100)))) = uint8(aG)
	aH = aw + aF
	if aH != 24 {
		aw = aH
		goto o
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	aI = b3
C:
	D = aI + 1
	goto d
q:
	B = A
	goto r
s:
	C = z
	goto t
u:
	aB = y
	goto v
w:
	aC = b
	goto x
y:
	aD = b + 1
	goto z
A:
	q = b + 2
	goto B
e:
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(b5)
	aL = 0
D:
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	c = 0
	E = 127
	aM = -1
E:
	F = l0 + c
	G = int32(*(*int8)(unsafe.Add(a, uint32(F+102))))
	H = int32(*(*int8)(unsafe.Add(a, uint32(F+101))))
	I = int32(*(*int8)(unsafe.Add(a, uint32(F+100))))
	aN = base.B2i32(j < I) & base.B2i32(I < E)
	if aN != 0 {
		goto F
	}
	J = E
G:
	aO = base.B2i32(j < H) & base.B2i32(H < J)
	if aO != 0 {
		goto H
	}
	K = J
I:
	aP = base.B2i32(j < G) & base.B2i32(G < K)
	if aP != 0 {
		goto J
	}
	aQ = K
K:
	if aN != 0 {
		goto L
	}
	aR = aM
M:
	if aO != 0 {
		goto N
	}
	aS = aR
O:
	if aP != 0 {
		goto P
	}
	r = aS
Q:
	aT = c + 3
	if aT != 24 {
		c = aT
		E = aQ
		aM = r
		goto E
	}
	if r < 0 {
		aX = j
		goto R
	}
	aU = 1
	aV = j + aU
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(r+i))) = uint8(aV)
	aW = aL + aU
	if aW != 24 {
		aL = aW
		goto D
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	aX = b6
R:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	L = b7 & -12
	N = aX + 1
	goto f
F:
	J = I
	goto G
H:
	K = H
	goto I
J:
	aQ = G
	goto K
L:
	aR = c
	goto M
N:
	aS = c + 1
	goto O
P:
	r = c + 2
	goto Q
g:
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(b8)
	aZ = 0
S:
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	d = 0
	O = 127
	a0 = -1
T:
	P = l0 + d
	Q = int32(*(*int8)(unsafe.Add(a, uint32(P+102))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(P+101))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(P+100))))
	a1 = base.B2i32(k < S) & base.B2i32(S < O)
	if a1 != 0 {
		goto U
	}
	T = O
V:
	a2 = base.B2i32(k < R) & base.B2i32(R < T)
	if a2 != 0 {
		goto W
	}
	U = T
X:
	a3 = base.B2i32(k < Q) & base.B2i32(Q < U)
	if a3 != 0 {
		goto Y
	}
	a4 = U
Z:
	if a1 != 0 {
		goto aa
	}
	a5 = a0
ab:
	if a2 != 0 {
		goto ac
	}
	a6 = a5
ad:
	if a3 != 0 {
		goto ae
	}
	s = a6
af:
	a7 = d + 3
	if a7 != 24 {
		d = a7
		O = a4
		a0 = s
		goto T
	}
	if s < 0 {
		bb = k
		goto ag
	}
	a8 = 1
	a9 = k + a8
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(s+i))) = uint8(a9)
	ba = aZ + a8
	if ba != 24 {
		aZ = ba
		goto S
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bb = b9
ag:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bc = ca
	V = bb + 1
	goto h
U:
	T = S
	goto V
W:
	U = R
	goto X
Y:
	a4 = Q
	goto Z
aa:
	a5 = d
	goto ab
ac:
	a6 = d + 1
	goto ad
ae:
	s = d + 2
	goto af
i:
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(cb)
	bf = 0
ah:
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	e = 0
	W = 127
	bg = -1
ai:
	X = l0 + e
	Y = int32(*(*int8)(unsafe.Add(a, uint32(X+102))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(X+101))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(X+100))))
	bh = base.B2i32(l < aa) & base.B2i32(aa < W)
	if bh != 0 {
		goto aj
	}
	ab = W
ak:
	bi = base.B2i32(l < Z) & base.B2i32(Z < ab)
	if bi != 0 {
		goto al
	}
	ac = ab
am:
	bj = base.B2i32(l < Y) & base.B2i32(Y < ac)
	if bj != 0 {
		goto an
	}
	bk = ac
ao:
	if bh != 0 {
		goto ap
	}
	bl = bg
aq:
	if bi != 0 {
		goto ar
	}
	bm = bl
as:
	if bj != 0 {
		goto at
	}
	t = bm
au:
	bn = e + 3
	if bn != 24 {
		e = bn
		W = bk
		bg = t
		goto ai
	}
	if t < 0 {
		br = l
		goto av
	}
	bo = 1
	bp = l + bo
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(t+i))) = uint8(bp)
	bq = bf + bo
	if bq != 24 {
		bf = bq
		goto ah
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	br = cc
av:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	ad = cd & -12
	ae = br + 1
	goto j
aj:
	ab = aa
	goto ak
al:
	ac = Z
	goto am
an:
	bk = Y
	goto ao
ap:
	bl = e
	goto aq
ar:
	bm = e + 1
	goto as
at:
	t = e + 2
	goto au
k:
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(ce)
	bt = 0
aw:
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	f = 0
	af = 127
	bu = -1
ax:
	ag = l0 + f
	ah = int32(*(*int8)(unsafe.Add(a, uint32(ag+102))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(ag+101))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(ag+100))))
	bv = base.B2i32(n < aj) & base.B2i32(aj < af)
	if bv != 0 {
		goto ay
	}
	ak = af
az:
	bw = base.B2i32(n < ai) & base.B2i32(ai < ak)
	if bw != 0 {
		goto aA
	}
	al = ak
aB:
	bx = base.B2i32(n < ah) & base.B2i32(ah < al)
	if bx != 0 {
		goto aC
	}
	by = al
aD:
	if bv != 0 {
		goto aE
	}
	bz = bu
aF:
	if bw != 0 {
		goto aG
	}
	bA = bz
aH:
	if bx != 0 {
		goto aI
	}
	u = bA
aJ:
	bB = f + 3
	if bB != 24 {
		f = bB
		af = by
		bu = u
		goto ax
	}
	if u < 0 {
		bF = n
		goto aK
	}
	bC = 1
	bD = n + bC
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(u+i))) = uint8(bD)
	bE = bt + bC
	if bE != 24 {
		bt = bE
		goto aw
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bF = cf
aK:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bG = cg
	am = bF + 1
	goto l
ay:
	ak = aj
	goto az
aA:
	al = ai
	goto aB
aC:
	by = ah
	goto aD
aE:
	bz = f
	goto aF
aG:
	bA = f + 1
	goto aH
aI:
	u = f + 2
	goto aJ
m:
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(ch)
	bJ = 0
aL:
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	g = 0
	an = 127
	bK = -1
aM:
	ao = l0 + g
	ap = int32(*(*int8)(unsafe.Add(a, uint32(ao+102))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(ao+101))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(ao+100))))
	bL = base.B2i32(o < ar) & base.B2i32(ar < an)
	if bL != 0 {
		goto aN
	}
	as = an
aO:
	bM = base.B2i32(o < aq) & base.B2i32(aq < as)
	if bM != 0 {
		goto aP
	}
	at = as
aQ:
	bN = base.B2i32(o < ap) & base.B2i32(ap < at)
	if bN != 0 {
		goto aR
	}
	bO = at
aS:
	if bL != 0 {
		goto aT
	}
	bP = bK
aU:
	if bM != 0 {
		goto aV
	}
	bQ = bP
aW:
	if bN != 0 {
		goto aX
	}
	v = bQ
aY:
	bR = g + 3
	if bR != 24 {
		g = bR
		an = bO
		bK = v
		goto aM
	}
	if v < 0 {
		bV = o
		goto aZ
	}
	bS = 1
	bT = o + bS
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(v+i))) = uint8(bT)
	bU = bJ + bS
	if bU != 24 {
		bJ = bU
		goto aL
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bV = ci
aZ:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	au = bV + 1
	bW = cj & -12
	goto n
aN:
	as = ar
	goto aO
aP:
	at = aq
	goto aQ
aR:
	bO = ap
	goto aS
aT:
	bP = g
	goto aU
aV:
	bQ = g + 1
	goto aW
aX:
	v = g + 2
	goto aY
}
func Fn24271(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, cj, b, aJ, ck, aK, s, cl, aL, N, cm, aM, t, O, aN, cn int32
	var P, aO, aP, aQ, Q, aR, u, co, aS, aT, v, k, cp, aU, cq, cr int32
	var aV, cs, aW, aX, ct, cu, aY, R, l, S, cv, T, U, cw, aZ, cx int32
	var g, V, cy, W, a0, w, cz, cA, cB, X, c, a1, cC, Y, Z, aa int32
	var cD, a2, n, x, a3, cE, ab, a4, cF, a5, f, a6, y, h, ac, cG int32
	var ad, a7, ae, a8, cH, cI, af, z, ag, a9, cJ, ah, ba, cK, bb, o int32
	var bc, bd, A, i, ai, cL, aj, be, ak, bf, B, C, bg, cM, bh, bi int32
	var bj, bk, bl, al, bm, bn, bo, bp, am, an, ao, j, D, cN, ap, E int32
	var aq, bq, cO, br, ar, as, bs, cP, bt, at, cQ, bu, cR, cS, p, F int32
	var au, bv, G, bw, cT, av, H, aw, bx, by, bz, q, cU, bA, cV, ax int32
	var ay, bB, bC, az, bD, aA, bE, bF, bG, bH, bI, r, bJ, bK, cW, aB int32
	var bL, cX, bM, bN, cY, bO, bP, cZ, aC, bQ, c0, bR, bS, c1, bT, bU int32
	var c2, aD, bV, c3, bW, bX, c4, bY, aE, bZ, c5, b0, b1, c6, c7, c8 int32
	var c9, aF, b2, da, b3, b4, db, dc, dd, de, df, dg, aG, dh, b5, b6 int32
	var di, b7, dj, I, dk, dl int32
	var d, b8, dm, J, e, b9, dn, K, ca, cb, cc, aH, aI, cd, ce, cf int64
	var cg, ch, ci, do int64
	var dp, dq float64
	_, _, _, _, _ = ct, cz, cR, df, dk
	L = 0
	cj = m.G0
	b = cj - 96
	m.G0 = b
	aJ = 58
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aK < L {
		goto r
	}
	s = aK >> 5
s:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if aL&2 != 0 {
		goto t
	}
	N = cl
u:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = base.I32_extend16_s(aL)
	if aM < 0 {
		goto v
	}
	t = aM >> 5
w:
	if L < t {
		goto x
	}
	O = t
y:
	aN = 0
	cn = m.G0
	P = cn - 16
	m.G0 = P
	*(*uint16)(unsafe.Add(a, uint32(P)+14)) = uint16(aJ)
	aO = t - O
	if s < aO {
		goto z
	}
	aP = aO
A:
	aQ = 0
	if aQ <= s {
		goto B
	}
	Q = aQ
C:
	if Q <= 0 {
		v = aN
		goto h
	}
	aR = Q << 1
	u = N + O<<1
D:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aJ == co {
		goto E
	}
	aS = 2
	aT = aR - aS
	if aT != 0 {
		aR = aT
		u = u + aS
		goto D
	}
	v = aN
h:
	m.G0 = P + 16
	if v != 0 {
		goto F
	}
	k = -1
G:
	if k != -1 {
		goto H
	}
I:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(aG) < 32 {
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b5 = base.I32_extend16_s(aG)
	if b5 < 0 {
		goto J
	}
	b6 = b5 >> 5
K:
	if b6 == 0 {
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aG&2 != 0 {
		goto L
	}
	b7 = di
M:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	if dj != 39 {
		goto d
	}
	I = 0
	dk = Fn26711(m, l1, I, 1, I, I, I)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto c
	}
d:
	m.G0 = b + 96
	return
r:
	s = ck
	goto s
t:
	N = l1 + 6
	goto u
v:
	t = cm
	goto w
x:
	O = L
	goto y
z:
	aP = s
	goto A
B:
	Q = aP
	goto C
E:
	v = u
	goto h
F:
	k = (v - N) >> 1
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24309316
	cp = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(cp)
	aU = b + 32
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	if cq&1 != 0 {
		goto N
	}
O:
	aV = 0
	cs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if aW < aV {
		goto P
	}
	aX = aW >> 5
Q:
	ct = Fn26751(m, b+32, aV, aX, l1, 0, k)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto c
	}
	aY = 1
	R = b + 40
	l = k + aY
	S = k<<(uint(aY)%32) + 2
R:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if T < 0 {
		goto S
	}
	U = T >> 5
T:
	if l < U {
		goto U
	}
V:
	w = 0
	cz = Fn26711(m, l1, w, l, w, w, w)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if X < 0 {
		goto W
	}
	c = X >> 5
X:
	if c == 0 {
		goto Y
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if X&2 != 0 {
		goto Z
	}
	Y = cC
aa:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y+c<<1-2))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if 9 < uint32((aa-48)&65535) {
		p = Z
		F = aa
		goto f
	}
	if Z&65535 == 120 {
		p = Z
		F = aa
		goto f
	}
	if c <= 0 {
		goto ab
	}
	a2 = b + 38
	n = 0
	x = 2
	d = 0
ac:
	a3 = 65535
	cE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if ab < 0 {
		goto ad
	}
	a4 = ab >> 5
ae:
	if uint32(a4) <= uint32(n) {
		y = a3
		h = a3
		goto af
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ab&2 != 0 {
		goto ag
	}
	a5 = cF
ah:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(a5+x-2))))
	a6 = f - 48
	if uint32(a6&65535) <= 9 {
		goto ai
	}
	switch f - 47 {
	case 0, 15:
		goto aj
	default:
		y = f
		h = f
	}
af:
	ac = 0
	if h < ac {
		ad = ac
		goto i
	}
	if uint32(h) <= 255 {
		goto ak
	}
	if 27 < uint32(h-8206) {
		ad = ac
		goto i
	}
	ad = base.B2i32(uint32(h-8232) < 4294967272)
i:
	a7 = ad
al:
	if y&65533 == 44 {
		ae = y
		J = d
		goto j
	}
	if a7 == 0 {
		goto b
	}
	ae = y
	J = d
j:
	a8 = n + 1
	if c != a8 {
		n = a8
		x = x + 2
		d = J
		goto ac
	}
	Fn24272(m, l0, J, l2)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto c
	}
	j = c
	D = ae
g:
	if D != 62 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if ap < 0 {
		goto am
	}
	E = ap >> 5
an:
	if E <= j {
		goto a
	}
	aq = E - j
	if uint32(aq) <= uint32(E) {
		goto ao
	}
	bq = 0
ap:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ap&2 != 0 {
		goto aq
	}
	br = cO
ar:
	ar = j<<1 + br
	as = bq
	bs = aq
as:
	if as == 0 {
		goto b
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if cP != 62 {
		goto b
	}
	bt = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bt <= 0 {
		goto b
	}
	at = 1
	cQ = bt - at
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(cQ)
	bu = bs - at
	if bu != 0 {
		ar = ar + 2
		as = as - at
		bs = bu
		goto as
	}
a:
	df = Fn26714(m, b+32)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto c
	}
	goto I
N:
	cr = 2
	*(*uint16)(unsafe.Add(a, uint32(aU)+4)) = uint16(cr)
	goto O
P:
	aX = cs
	goto Q
c:
	return
S:
	U = cv
	goto T
U:
	if uint32(l) < uint32(U) {
		goto at
	}
	g = 65535
au:
	V = 0
	if g < V {
		W = V
		goto k
	}
	if uint32(g) <= 255 {
		goto av
	}
	if 27 < uint32(g-8206) {
		W = V
		goto k
	}
	W = base.B2i32(uint32(g-8232) < 4294967272)
k:
	a0 = W
aw:
	if a0 != 0 {
		l = l + 1
		S = S + 2
		goto R
	}
	goto V
at:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if T&2 != 0 {
		goto ax
	}
	aZ = cw
ay:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+S))))
	g = cx
	goto au
ax:
	aZ = l1 + 6
	goto ay
av:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[90]))))
	a0 = int32(uint32(cy)>>2) & 1
	goto aw
f:
	au = b + 32
	bv = 0
	G = 2
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(au)+4)))
	if bw&1 != 0 {
		r = 255
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = base.I32_extend16_s(bw)
	if av < 0 {
		goto az
	}
	H = av >> 5
aA:
	if bv < H {
		goto aB
	}
	aw = H
aC:
	bx = H - aw
	if c < bx {
		goto aD
	}
	by = bx
aE:
	bz = 0
	if bz <= c {
		goto aF
	}
	q = bz
aG:
	cU = *(*int32)(unsafe.Add(a, uint32(au)+16))
	bA = 23929204
	cV = base.B2i32(q < G)
	ax = base.B2i32(G < q) - cV
	if q < G {
		goto aH
	}
	ay = G
aI:
	if ay <= 0 {
		r = ax
		goto e
	}
	if av&2 != 0 {
		goto aJ
	}
	bB = cU
aK:
	bC = aw<<1 + bB
	if bC == bA {
		r = ax
		goto e
	}
	az = bC
	bD = ay + 1
	aA = bA
aL:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if bE == bF {
		goto aM
	}
	r = int32(uint32(bE-bF)>>15) | 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23929204
	if base.I32_extend8_s(r) == 0 {
		goto aN
	}
	if c != 3 {
		goto a
	}
	bJ = F & 65535
	if bJ != 48 {
		goto l
	}
	if p&65535 != 120 {
		goto l
	}
	bK = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(bK)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = -3
	cW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if aB < bK {
		goto aO
	}
	bL = aB >> 5
aP:
	if 2 <= uint32(bL) {
		goto aQ
	}
	bO = 65535
aR:
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(bO)
	goto a
W:
	c = cB
	goto X
Y:
	a1 = 65535
	p = a1
	F = a1
	goto f
Z:
	Y = b + 38
	goto aa
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9
	cR = Fn26714(m, b+32)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto c
	}
	goto d
ab:
	Fn24272(m, l0, 0, l2)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto c
	}
	j = 0
	D = 32
	goto g
aj:
	Fn24272(m, l0, d, l2)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto c
	}
	if f != 47 {
		j = n
		D = f
		goto g
	}
	af = n + 1
	if af < c {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	bo = af
	bp = 47
aT:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9
	am = bo
	an = bp
	ao = 0
m:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(ao)
	j = am
	D = an
	goto g
ad:
	a4 = cE
	goto ae
ag:
	a5 = a2
	goto ah
ai:
	b8 = base.I64_extend_i32_u(a6)
	if 0 < d {
		goto aU
	}
	if d < -922337203685477580 {
		goto b
	}
aV:
	ae = f
	J = d*10 + b8
	goto j
aU:
	dm = base.I64_div_u_s(b8^9223372036854775806, int64(10))
	if uint64(d) <= uint64(dm) {
		goto aV
	}
	goto b
ak:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[90]))))
	a7 = int32(uint32(cG)>>2) & 1
	goto al
aS:
	z = af
	ag = x
	e = 0
aW:
	a9 = 65535
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if ah < 0 {
		goto aX
	}
	ba = ah >> 5
aY:
	if uint32(z) < uint32(ba) {
		goto aZ
	}
	A = a9
	i = a9
a0:
	ai = 0
	if i < ai {
		aj = ai
		goto n
	}
	if uint32(i) <= 255 {
		goto a1
	}
	if 27 < uint32(i-8206) {
		aj = ai
		goto n
	}
	aj = base.B2i32(uint32(i-8232) < 4294967272)
n:
	be = aj
a2:
	if A&65533 == 44 {
		ak = A
		K = e
		goto o
	}
	if be == 0 {
		goto b
	}
	ak = A
	K = e
o:
	bf = z + 1
	if c != bf {
		z = bf
		ag = ag + 2
		e = K
		goto aW
	}
	B = c
	ca = K
	C = ak
a3:
	bg = base.I32_wrap_i64(ca)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg
	if bg == 0 {
		bo = B
		bp = C
		goto aT
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l0)))
	if cb <= 0 {
		am = B
		an = C
		ao = 0
		goto m
	}
	dp = Fn27910(m, base.F64_convert_i64_u(cb))
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dq = Fn27910(m, base.F64_convert_i32_s(cM))
	a = m.M
	bh = base.I32_trunc_sat_f64_s(base.F64_div(dp, dq))
	bi = bh + 1
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bk = bi & 65535
	if bj == 0 {
		goto a4
	}
	cc = base.I64_extend_i32_u(bj)
	if bk&1 != 0 {
		goto a5
	}
	aH = 1
a6:
	bl = int32(uint32(bk) >> 1)
	if bl != 0 {
		goto a7
	}
	ch = aH
a8:
	ci = ch
a9:
	do = *(*int64)(unsafe.Add(a, uint32(l0)))
	if do < ci {
		goto ba
	}
	bn = bi
bb:
	am = B
	an = C
	ao = bn
	goto m
aX:
	ba = cJ
	goto aY
aZ:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ah&2 != 0 {
		goto bc
	}
	bb = cK
bd:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(bb+ag))))
	bc = o - 48
	if uint32(bc&65535) <= 9 {
		goto be
	}
	bd = 62
	if o == bd {
		B = z
		ca = e
		C = bd
		goto a3
	}
	A = o
	i = o
	goto a0
bc:
	bb = a2
	goto bd
be:
	b9 = base.I64_extend_i32_u(bc)
	if 0 < e {
		goto bf
	}
	if e < -922337203685477580 {
		goto b
	}
bg:
	ak = o
	K = e*10 + b9
	goto o
bf:
	dn = base.I64_div_u_s(b9^9223372036854775806, int64(10))
	if uint64(e) <= uint64(dn) {
		goto bg
	}
	goto b
a1:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[90]))))
	be = int32(uint32(cL)>>2) & 1
	goto a2
a4:
	ci = 0
	goto a9
a5:
	aH = cc
	goto a6
a7:
	al = bl
	aI = cc
	cd = aH
bh:
	ce = aI * aI
	if al&1 != 0 {
		goto bi
	}
	cf = 1
bj:
	cg = cf * cd
	bm = int32(uint32(al)>>1) & 32767
	if bm != 0 {
		al = bm
		aI = ce
		cd = cg
		goto bh
	}
	ch = cg
	goto a8
bi:
	cf = ce
	goto bj
ba:
	bn = bh
	goto bb
am:
	E = cN
	goto an
ao:
	bq = aq
	goto ap
aq:
	br = b + 38
	goto ar
az:
	H = cT
	goto aA
aB:
	aw = bv
	goto aC
aD:
	by = c
	goto aE
aF:
	q = by
	goto aG
aH:
	ay = q
	goto aI
aJ:
	bB = b + 38
	goto aK
aM:
	bG = 2
	bH = 1
	bI = bD - bH
	if bH < bI {
		az = az + bG
		bD = bI
		aA = aA + bG
		goto aL
	}
	r = ax
	goto e
aN:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	goto a
l:
	if bJ != 120 {
		goto p
	}
	if p&65535 != 120 {
		goto p
	}
	bP = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = -2
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if aC < bP {
		goto bk
	}
	bQ = aC >> 5
bl:
	if 2 <= uint32(bQ) {
		goto bm
	}
	bT = 65535
bn:
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(bT)
	goto a
aO:
	bL = cW
	goto aP
aQ:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bM = 2
	if aB&bM != 0 {
		goto bo
	}
	bN = cX + bM
bp:
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	bO = cY
	goto aR
bo:
	bN = R
	goto bp
p:
	if F&65535 != 120 {
		goto q
	}
	if p&65535 != 48 {
		goto q
	}
	bU = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if aD < bU {
		goto bq
	}
	bV = aD >> 5
br:
	if 2 <= uint32(bV) {
		goto bs
	}
	bY = 65535
bt:
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(bY)
	goto a
bk:
	bQ = cZ
	goto bl
bm:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bR = 2
	if aC&bR != 0 {
		goto bu
	}
	bS = c0 + bR
bv:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	bT = c1
	goto bn
bu:
	bS = R
	goto bv
q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 23929210
	aE = b + 32
	bZ = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(aE)+4)))
	if b0 < bZ {
		goto bw
	}
	b1 = b0 >> 5
bx:
	c6 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	c7 = Fn26728(m, aE, bZ, b1, c6, 0, 3)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c8
	if c7 == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23929218
	aF = b + 32
	b2 = 0
	da = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(aF)+4)))
	if b3 < b2 {
		goto bz
	}
	b4 = b3 >> 5
bA:
	db = *(*int32)(unsafe.Add(a, uint32(b+24)))
	dc = Fn26728(m, aF, b2, b4, db, 0, 3)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dd
	if dc != 0 {
		goto a
	}
	de = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(de)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = -5
	goto a
bq:
	bV = c2
	goto br
bs:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bW = 2
	if aD&bW != 0 {
		goto bB
	}
	bX = c3 + bW
bC:
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	bY = c4
	goto bt
bB:
	bX = R
	goto bC
bw:
	b1 = c5
	goto bx
by:
	c9 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(c9)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = -6
	goto a
bz:
	b4 = da
	goto bA
J:
	b6 = dh
	goto K
L:
	b7 = l1 + 6
	goto M
}
func Fn24288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var eC, c, eD, bU, eE, aI, l, E, eF, b, aJ, bV, bW, bX, bY, Z int32
	var u, bZ, F, f, b0, aK, eG, b1, G, eH, b2, aL, eI, eJ, eK, aa int32
	var eL, aM, eM, v, eN, b3, aN, ab, b4, b5, aO, b6, b7, b8, aP, b9 int32
	var aQ, aR, eO, eP, eQ, ca, ac, h, w, eR, cb, ad, d, cc, ae, cd int32
	var H, eS, af, I, ag, eT, eU, aS, eV, ah, ce, cf, aT, cg, ch, ci int32
	var cj, ck, cl, cm, n, eW, eX, ai, cn, J, eY, aj, K, ak, eZ, e0 int32
	var aU, e1, al, co, cp, aV, cq, cr, cs, ct, cu, cv, cw, x, L, e2 int32
	var cx, cy, e3, cz, cA, e4, e5, e6, e7, am, e8, aW, e9, y, fa, cB int32
	var aX, an, cC, cD, aY, cE, cF, cG, aZ, cH, a0, a1, fb, fc, fd, fe int32
	var ff, fg, o, fh, fi, N, p, fj, cI, cJ, fk, fl, fm, fn, fo, ao int32
	var e, fp, cK, ap, aq, a2, cL, ar, fq, fr, a3, fs, as, cM, cN, a4 int32
	var cO, cP, cQ, cR, cS, cT, i, a5, cU, ft, cV, a6, cW, cX, O, cY int32
	var a7, cZ, at, fu, fv, a8, fw, au, c0, c1, a9, c2, c3, c4, c5, c6 int32
	var c7, ba, av, bb, fx, z, fy, c8, bc, aw, bd, c9, da, db, be, dc int32
	var bf, bg, fz, fA, bh, dd, fB, A, fC, de, bi, ax, df, dg, bj, dh int32
	var bk, di, bl, bm, fD, fE, dj, fF, fG, bn, g, bo, fH, bp, dk, bq int32
	var dl, fI, br, ay, dm, dn, bs, do, dp, dq, B, fJ, dr, bt, fK, P int32
	var fL, bu, bv, ds, dt, bw, du, bx, dv, dw, dx, dy, dz, Q, dA, dB int32
	var dC, fM, fN, by, j, fO, bz, dD, bA, dE, fP, bB, az, dF, dG, bC int32
	var dH, dI, dJ, C, fQ, dK, bD, fR, R, fS, bE, bF, dL, dM, bG, dN int32
	var bH, dO, dP, dQ, dR, dS, S, dT, dU, fT, dV, bI, fU, dW, dX, dY int32
	var fV, fW, fX, fY, fZ, dZ, d0, k, f0, d1, d2, bJ, d3, d4, d5, T int32
	var bK, d6, f1, bL, q, aA, d7, U, f2, aB, d8, bM, V, aC, f3, f4 int32
	var bN, f5, aD, d9, ea, bO, eb, ec, ed, ee, ef, eg, eh, D, f6, ei int32
	var ej, bP, ek, el, em, W, en, f7, bQ, r, aE, eo, X, f8, aF, ep int32
	var bR, Y, aG, f9, ga, bS, gb, aH, eq, er, bT, es, et, eu, ev, ew int32
	var ex, ey, s, gc, gd, ez, eA, ge, gf, gg, gh, eB, gi, gj, t int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = eO, e4, fb, fd, ff, fh, fl, fn, fz, fD, ge, gg, gi
	eC = m.G0
	c = eC - 240
	m.G0 = c
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if eD != 0 {
		goto y
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fV = *(*int32)(unsafe.Add(a, uint32(dY)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+100))
	fX = m.T0[fW].(func(*base.Module, int32) int32)(m, dY)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dZ = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if dZ < 0 {
		goto z
	}
	d0 = dZ >> 5
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = d0
	k = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if fX == 0 {
		goto B
	}
	if l3 < 0 {
		goto C
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ej = k >> 5
	if k < 0 {
		goto D
	}
	bP = ej
E:
	if l3 < bP {
		goto F
	}
	ek = bP
G:
	el = ei
	em = ej
	W = ek
H:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if en&1 != 0 {
		goto j
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bQ = base.I32_extend16_s(en)
	if bQ < 0 {
		goto I
	}
	r = bQ >> 5
J:
	if r < 0 {
		goto j
	}
	aE = r & (r >> 31)
	eo = r - aE
	if uint32(r) < uint32(eo) {
		goto K
	}
	X = eo
L:
	if X == 0 {
		goto j
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bQ&2 != 0 {
		goto M
	}
	aF = f8
N:
	if k < 0 {
		goto O
	}
	ep = em
P:
	bR = ep - W
	Y = -1
	if X == 0 {
		s = Y
		goto d
	}
	if aE < 0 {
		s = Y
		goto d
	}
	if aF == 0 {
		s = Y
		goto d
	}
	aG = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aG&1 != 0 {
		s = Y
		goto d
	}
	if X < 0 {
		goto Q
	}
R:
	ga = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aG&2 != 0 {
		goto S
	}
	bS = ga
T:
	gb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aG < 0 {
		goto U
	}
	aH = aG >> 5
V:
	if W < aH {
		goto W
	}
	eq = aH
X:
	er = 0
	if er <= W {
		goto Y
	}
	bT = er
Z:
	es = aH - bT
	if bR < es {
		goto aa
	}
	et = es
ab:
	eu = 0
	if eu <= bR {
		goto ac
	}
	ev = eu
ad:
	ew = 1
	ex = Fn26957(m, bS+bT<<1, ev, aF+aE<<(uint(ew)%32), X)
	a = m.M
	if ex != 0 {
		goto ae
	}
	ey = -1
af:
	s = ey
d:
	if 0 <= s {
		t = s
		goto b
	}
j:
	gc = Fn24289(m, l0, l1, l2, l3, l4)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	t = gc
b:
	m.G0 = c + 240
	return t
m:
	gi = Fn23248(m, bU)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	t = eB
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	eB = -1
	goto m
o:
	ge = Fn26714(m, c)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	gg = Fn26714(m, c - -64)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if eA == 0 {
		eB = ez
		goto m
	}
	goto n
p:
	ez = e
	eA = 1
	goto o
y:
	bU = Fn23241(m, c+144)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 23897620
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = l3
	l = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	E = c + 128
	eF = m.G0
	b = eF - 256
	m.G0 = b
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if aJ == aI {
		goto ag
	}
	bV = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bW = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+196)) = uint16(bW)
	bX = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bX
	*(*uint16)(unsafe.Add(a, uint32(b)+132)) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bX
	if aJ <= 0 {
		goto q
	}
	bY = 0
	if bY < bV {
		goto ah
	}
	Z = bY
ai:
	u = l + 120
	bZ = b + 70
	F = 0
	f = -1
aj:
	b0 = F + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l)+188))
	eG = *(*int32)(unsafe.Add(a, uint32(aK+F<<4)))
	if eG != 11 {
		goto ak
	}
	b1 = F + 2
	G = aK + b0<<4
	eH = *(*int32)(unsafe.Add(a, uint32(G)))
	if eH != 0 {
		goto al
	}
	b2 = F + 3
	aL = aK + b1<<4
	eI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eI != 1 {
		N = b2
		p = f
		goto k
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(G)+8)))
	aa = eJ + eK
	eL = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aM = eL - aa
	eM = m.G0
	v = eM - 16
	m.G0 = v
	eN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	aN = base.I32_extend16_s(b3)
	if aN < 0 {
		goto am
	}
	ab = aN >> 5
an:
	if aa < ab {
		goto ao
	}
	b4 = ab
ap:
	b5 = 0
	if b5 <= aa {
		goto aq
	}
	aO = b5
ar:
	if b3&17 == 0 {
		goto as
	}
at:
	aQ = -2
	aR = l + 126
r:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aR + aO<<1
	eO = Fn26703(m, b - -64, 0, v+12, aQ)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = eP
	m.G0 = v + 16
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ca < 0 {
		goto au
	}
	ac = ca >> 5
av:
	if Z < ac {
		goto aw
	}
	h = ac
ax:
	w = ac - h
	eR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	ad = base.I32_extend16_s(cb)
	if ad < 0 {
		goto ay
	}
	d = ad >> 5
az:
	cc = cb & 1
	if l0 != 0 {
		goto aA
	}
	if cc != 0 {
		o = f
		goto c
	}
	if d < 0 {
		o = f
		goto c
	}
	ai = d & (d >> 31)
	cn = d - ai
	if uint32(d) < uint32(cn) {
		goto aB
	}
	J = cn
aC:
	if J == 0 {
		o = f
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad&2 != 0 {
		goto aD
	}
	aj = eY
aE:
	K = -1
	if J == 0 {
		x = K
		goto e
	}
	if ai < 0 {
		x = K
		goto e
	}
	if aj == 0 {
		x = K
		goto e
	}
	ak = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ak&1 != 0 {
		x = K
		goto e
	}
	if J < 0 {
		goto aF
	}
aG:
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ak&2 != 0 {
		goto aH
	}
	aU = e0
aI:
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ak < 0 {
		goto aJ
	}
	al = ak >> 5
aK:
	if h < al {
		goto aL
	}
	co = al
aM:
	cp = 0
	if cp <= h {
		goto aN
	}
	aV = cp
aO:
	cq = al - aV
	if w < cq {
		goto aP
	}
	cr = cq
aQ:
	cs = 0
	if cs <= w {
		goto aR
	}
	ct = cs
aS:
	cu = 1
	cv = Fn26957(m, aU+aV<<1, ct, aj+ai<<(uint(cu)%32), J)
	a = m.M
	if cv != 0 {
		goto aT
	}
	cw = -1
aU:
	x = cw
e:
	L = x
s:
	if L < 0 {
		o = f
		goto c
	}
	if L < f {
		o = f
		goto c
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cx = int32(*(*int16)(unsafe.Add(a, uint32(b)+68)))
	if cx < 0 {
		goto aV
	}
	cy = cx >> 5
aW:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cz = int32(*(*int16)(unsafe.Add(a, uint32(b)+132)))
	if cz < 0 {
		goto aX
	}
	cA = cz >> 5
aY:
	if cy <= cA {
		o = f
		goto c
	}
	e4 = Fn26720(m, b+128, b - -64)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(G)+8)))
	am = e6 + e7
	e8 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aW = e8 - am
	e9 = m.G0
	y = e9 - 16
	m.G0 = y
	fa = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	aX = base.I32_extend16_s(cB)
	if aX < 0 {
		goto aZ
	}
	an = aX >> 5
a0:
	if am < an {
		goto a1
	}
	cC = an
a2:
	cD = 0
	if cD <= am {
		goto a3
	}
	aY = cD
a4:
	if cB&17 == 0 {
		goto a5
	}
a6:
	a0 = -2
	a1 = l + 126
t:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = a1 + aY<<1
	fb = Fn26703(m, b, 0, y+12, a0)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fc
	m.G0 = y + 16
	fd = Fn26722(m, b+192, b)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = Fn26714(m, b)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	o = L
c:
	fh = Fn26714(m, b - -64)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	N = b2
	p = o
k:
	if N < aJ {
		F = N
		f = p
		goto aj
	}
	if p < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = p
	fj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cI = int32(*(*int16)(unsafe.Add(a, uint32(b)+132)))
	if cI < 0 {
		goto a7
	}
	cJ = cI >> 5
a8:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cJ + p
	Fn23258(m, bU, b+192)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
a9:
	fl = Fn26714(m, b+128)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = Fn26714(m, b+192)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
ba:
	m.G0 = b + 256
	ao = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if ao < 0 {
		goto n
	}
	e = l0 + 16
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cK = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if cK < 0 {
		goto bb
	}
	ap = cK >> 5
bc:
	aq = ap & (ap >> 31)
	a2 = ap - aq
	cL = -1
	ar = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if ar&1 != 0 {
		i = cL
		goto u
	}
	fq = int32(*(*uint16)(unsafe.Add(a, _consts[91])))
	if fq == 0 {
		i = cL
		goto u
	}
	fr = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ar&2 != 0 {
		goto bd
	}
	a3 = fr
be:
	fs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ar < 0 {
		goto bf
	}
	as = ar >> 5
bg:
	if aq < as {
		goto bh
	}
	cM = as
bi:
	cN = 0
	if cN <= aq {
		goto bj
	}
	a4 = cN
bk:
	cO = as - a4
	if a2 < cO {
		goto bl
	}
	cP = cO
bm:
	cQ = 0
	if cQ <= a2 {
		goto bn
	}
	cR = cQ
bo:
	cS = Fn26957(m, a3+a4<<1, cR, 23929226, -1)
	a = m.M
	if cS != 0 {
		goto bp
	}
	cT = -1
bq:
	i = cT
u:
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	cU = a5 >> 5
	if i < 0 {
		goto br
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a5 < 0 {
		goto bs
	}
	a6 = cU
bt:
	if i < a6 {
		goto bu
	}
	cW = a6
bv:
	cX = cV
	O = cW
bw:
	if a5 < 0 {
		goto bx
	}
	cY = cU
by:
	a7 = cY - O
	cZ = -1
	at = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if at&1 != 0 {
		ba = cZ
		goto v
	}
	fu = int32(*(*uint16)(unsafe.Add(a, _consts[92])))
	if fu == 0 {
		ba = cZ
		goto v
	}
	fv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if at&2 != 0 {
		goto bz
	}
	a8 = fv
bA:
	fw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if at < 0 {
		goto bB
	}
	au = at >> 5
bC:
	if O < au {
		goto bD
	}
	c0 = au
bE:
	c1 = 0
	if c1 <= O {
		goto bF
	}
	a9 = c1
bG:
	c2 = au - a9
	if a7 < c2 {
		goto bH
	}
	c3 = c2
bI:
	c4 = 0
	if c4 <= a7 {
		goto bJ
	}
	c5 = c4
bK:
	c6 = Fn26957(m, a8+a9<<1, c5, 23929232, -1)
	a = m.M
	if c6 != 0 {
		goto bL
	}
	c7 = -1
bM:
	ba = c7
v:
	av = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bb = 0
	fx = m.G0
	z = fx - 16
	m.G0 = z
	fy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	bc = base.I32_extend16_s(c8)
	if bc < bb {
		goto bN
	}
	aw = bc >> 5
bO:
	if bb < aw {
		goto bP
	}
	bd = aw
bQ:
	if c8&17 == 0 {
		goto bR
	}
bS:
	bf = -2
	bg = l0 + 22
w:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bg + bd<<1
	fz = Fn26703(m, c - -64, 0, z+12, bf)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = fA
	m.G0 = z + 16
	bh = ba + 2
	dd = 2147483647
	fB = m.G0
	A = fB - 16
	m.G0 = A
	fC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	bi = base.I32_extend16_s(de)
	if bi < 0 {
		goto bT
	}
	ax = bi >> 5
bU:
	if bh < ax {
		goto bV
	}
	df = ax
bW:
	dg = 0
	if dg <= bh {
		goto bX
	}
	bj = dg
bY:
	if de&17 == 0 {
		goto bZ
	}
b0:
	bl = -2
	bm = l0 + 22
x:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bm + bj<<1
	fD = Fn26703(m, c, 0, A+12, bl)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = fE
	m.G0 = A + 16
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if dj&1 != 0 {
		goto b1
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bn = base.I32_extend16_s(dj)
	if bn < 0 {
		goto b2
	}
	g = bn >> 5
b3:
	bo = ao - g
	fH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bn&2 != 0 {
		goto b4
	}
	bp = fH
b5:
	dk = 0
	if dk < g {
		goto b6
	}
	bq = dk
b7:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if dl&1 != 0 {
		Q = 255
		goto h
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = base.I32_extend16_s(dl)
	if br < 0 {
		goto b8
	}
	ay = br >> 5
b9:
	if bo < ay {
		goto ca
	}
	dm = ay
cb:
	dn = 0
	if dn <= bo {
		goto cc
	}
	bs = dn
cd:
	do = ay - bs
	if g < do {
		goto ce
	}
	dp = do
cf:
	dq = 0
	if dq <= g {
		goto cg
	}
	B = dq
ch:
	if bp == 0 {
		goto ci
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dr = g & (g >> 31) << 1
	bt = bp + dr
	if bq < 0 {
		goto cj
	}
	P = bq
ck:
	fL = base.B2i32(B < P)
	bu = base.B2i32(P < B) - fL
	if B < P {
		goto cl
	}
	bv = P
cm:
	if bv <= 0 {
		Q = bu
		goto h
	}
	if br&2 != 0 {
		goto cn
	}
	ds = fJ
co:
	dt = bs<<1 + ds
	if dt == bt {
		Q = bu
		goto h
	}
	bw = dt
	du = bv + 1
	bx = bt
cp:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	if dv == dw {
		goto cq
	}
	Q = int32(uint32(dv-dw)>>15) | 1
h:
	dA = base.I32_extend8_s(Q)
cr:
	dB = dA
cs:
	if dB != 0 {
		goto p
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if dC&1 != 0 {
		goto ct
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = base.I32_extend16_s(dC)
	if by < 0 {
		goto cu
	}
	j = by >> 5
cv:
	fO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if by&2 != 0 {
		goto cw
	}
	bz = fO
cx:
	dD = 0
	if dD < j {
		goto cy
	}
	bA = dD
cz:
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if dE&1 != 0 {
		S = 255
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = base.I32_extend16_s(dE)
	if bB < 0 {
		goto cA
	}
	az = bB >> 5
cB:
	if av < az {
		goto cC
	}
	dF = az
cD:
	dG = 0
	if dG <= av {
		goto cE
	}
	bC = dG
cF:
	dH = az - bC
	if j < dH {
		goto cG
	}
	dI = dH
cH:
	dJ = 0
	if dJ <= j {
		goto cI
	}
	C = dJ
cJ:
	if bz == 0 {
		goto cK
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dK = j & (j >> 31) << 1
	bD = bz + dK
	if bA < 0 {
		goto cL
	}
	R = bA
cM:
	fS = base.B2i32(C < R)
	bE = base.B2i32(R < C) - fS
	if C < R {
		goto cN
	}
	bF = R
cO:
	if bF <= 0 {
		S = bE
		goto i
	}
	if bB&2 != 0 {
		goto cP
	}
	dL = fQ
cQ:
	dM = bC<<1 + dL
	if dM == bD {
		S = bE
		goto i
	}
	bG = dM
	dN = bF + 1
	bH = bD
cR:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if dO == dP {
		goto cS
	}
	S = int32(uint32(dO-dP)>>15) | 1
i:
	dT = base.I32_extend8_s(S)
cT:
	dU = dT
cU:
	if dU != 0 {
		goto p
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dV = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if dV < 0 {
		goto cV
	}
	bI = dV >> 5
cW:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dW = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if dW < 0 {
		goto cX
	}
	dX = dW >> 5
cY:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bI + (av - ao) + dX
	ez = ao - bI
	eA = 0
	goto o
a:
	return 0
ag:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = -1
	goto ba
q:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = -1
	goto a9
ah:
	Z = bV
	goto ai
ak:
	N = b0
	p = f
	goto k
al:
	N = b1
	p = f
	goto k
am:
	ab = eN
	goto an
ao:
	b4 = aa
	goto ap
aq:
	aO = b4
	goto ar
as:
	b6 = ab - aO
	if aM < b6 {
		goto cZ
	}
	b7 = b6
c0:
	b8 = 0
	if b8 <= aM {
		goto c1
	}
	aP = b8
c2:
	if aN&2 != 0 {
		goto c3
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if b9 != 0 {
		aQ = aP
		aR = b9
		goto r
	}
	goto at
cZ:
	b7 = aM
	goto c0
c1:
	aP = b7
	goto c2
c3:
	aQ = aP
	aR = l + 126
	goto r
au:
	ac = eQ
	goto av
aw:
	h = Z
	goto ax
ay:
	d = eR
	goto az
aA:
	if cc != 0 {
		goto l
	}
	if d < 0 {
		goto l
	}
	ae = d & (d >> 31)
	cd = d - ae
	if uint32(d) < uint32(cd) {
		goto c4
	}
	H = cd
c5:
	if H == 0 {
		goto l
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad&2 != 0 {
		goto c6
	}
	af = eS
c7:
	I = -1
	if H == 0 {
		n = I
		goto f
	}
	if ae < 0 {
		n = I
		goto f
	}
	if af == 0 {
		n = I
		goto f
	}
	ag = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ag&1 != 0 {
		n = I
		goto f
	}
	if H < 0 {
		goto c8
	}
c9:
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ag&2 != 0 {
		goto da
	}
	aS = eU
db:
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag < 0 {
		goto dc
	}
	ah = ag >> 5
dd:
	if h < ah {
		goto de
	}
	ce = ah
df:
	cf = 0
	if cf <= h {
		goto dg
	}
	aT = cf
dh:
	cg = ah - aT
	if w < cg {
		goto di
	}
	ch = cg
dj:
	ci = 0
	if ci <= w {
		goto dk
	}
	cj = ci
dl:
	ck = 1
	cl = Fn26957(m, aS+aT<<1, cj, af+ae<<(uint(ck)%32), H)
	a = m.M
	if cl != 0 {
		goto dm
	}
	cm = -1
dn:
	n = cm
f:
	if 0 <= n {
		L = n
		goto s
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	eW = Fn24289(m, l0, l1, b - -64, Z, b)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	L = eW
	goto s
c4:
	H = d
	goto c5
c6:
	af = bZ
	goto c7
c8:
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(af+ae<<1))))
	if eT == 0 {
		n = I
		goto f
	}
	goto c9
da:
	aS = l1 + 6
	goto db
dc:
	ah = eV
	goto dd
de:
	ce = h
	goto df
dg:
	aT = ce
	goto dh
di:
	ch = w
	goto dj
dk:
	cj = ch
	goto dl
dm:
	cm = (cl - aS) >> (uint(ck) % 32)
	goto dn
aB:
	J = d
	goto aC
aD:
	aj = bZ
	goto aE
aF:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(aj+ai<<1))))
	if eZ == 0 {
		x = K
		goto e
	}
	goto aG
aH:
	aU = l1 + 6
	goto aI
aJ:
	al = e1
	goto aK
aL:
	co = h
	goto aM
aN:
	aV = co
	goto aO
aP:
	cr = w
	goto aQ
aR:
	ct = cr
	goto aS
aT:
	cw = (cv - aU) >> (uint(cu) % 32)
	goto aU
aV:
	cy = e2
	goto aW
aX:
	cA = e3
	goto aY
aZ:
	an = fa
	goto a0
a1:
	cC = am
	goto a2
a3:
	aY = cC
	goto a4
a5:
	cE = an - aY
	if aW < cE {
		goto do
	}
	cF = cE
dp:
	cG = 0
	if cG <= aW {
		goto dq
	}
	aZ = cG
dr:
	if aX&2 != 0 {
		goto ds
	}
	cH = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if cH != 0 {
		a0 = aZ
		a1 = cH
		goto t
	}
	goto a6
do:
	cF = aW
	goto dp
dq:
	aZ = cF
	goto dr
ds:
	a0 = aZ
	a1 = l + 126
	goto t
a7:
	cJ = fj
	goto a8
bb:
	ap = fp
	goto bc
bd:
	a3 = l0 + 22
	goto be
bf:
	as = fs
	goto bg
bh:
	cM = aq
	goto bi
bj:
	a4 = cM
	goto bk
bl:
	cP = a2
	goto bm
bn:
	cR = cP
	goto bo
bp:
	cT = (cS - a3) >> 1
	goto bq
br:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cX = ft
	O = 0
	goto bw
bs:
	a6 = cV
	goto bt
bu:
	cW = i
	goto bv
bx:
	cY = cX
	goto by
bz:
	a8 = l0 + 22
	goto bA
bB:
	au = fw
	goto bC
bD:
	c0 = O
	goto bE
bF:
	a9 = c0
	goto bG
bH:
	c3 = a7
	goto bI
bJ:
	c5 = c3
	goto bK
bL:
	c7 = (c6 - a8) >> 1
	goto bM
bN:
	aw = fy
	goto bO
bP:
	bd = bb
	goto bQ
bR:
	c9 = aw - bd
	if i < c9 {
		goto dt
	}
	da = c9
du:
	db = 0
	if db <= i {
		goto dv
	}
	be = db
dw:
	if bc&2 != 0 {
		goto dx
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if dc != 0 {
		bf = be
		bg = dc
		goto w
	}
	goto bS
dt:
	da = i
	goto du
dv:
	be = da
	goto dw
dx:
	bf = be
	bg = l0 + 22
	goto w
bT:
	ax = fC
	goto bU
bV:
	df = bh
	goto bW
bX:
	bj = df
	goto bY
bZ:
	dh = ax - bj
	if dd < dh {
		goto dy
	}
	bk = dh
dz:
	if bi&2 != 0 {
		goto dA
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if di != 0 {
		bl = bk
		bm = di
		goto x
	}
	goto b0
dy:
	bk = dd
	goto dz
dA:
	bl = bk
	bm = l0 + 22
	goto x
b1:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	dB = (fF ^ -1) & 1
	goto cs
b2:
	g = fG
	goto b3
b4:
	bp = c + 70
	goto b5
b6:
	bq = g
	goto b7
b8:
	ay = fI
	goto b9
ca:
	dm = bo
	goto cb
cc:
	bs = dm
	goto cd
ce:
	dp = g
	goto cf
cg:
	B = dp
	goto ch
ci:
	dA = base.I32_extend8_s(base.B2i32(B != 0))
	goto cr
cj:
	fK = Fn26959(m, bt+dr)
	a = m.M
	P = fK
	goto ck
cl:
	bv = B
	goto cm
cn:
	ds = l1 + 6
	goto co
cq:
	dx = 2
	dy = 1
	dz = du - dy
	if dy < dz {
		bw = bw + dx
		du = dz
		bx = bx + dx
		goto cp
	}
	Q = bu
	goto h
ct:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	dU = (fM ^ -1) & 1
	goto cU
cu:
	j = fN
	goto cv
cw:
	bz = c + 6
	goto cx
cy:
	bA = j
	goto cz
cA:
	az = fP
	goto cB
cC:
	dF = av
	goto cD
cE:
	bC = dF
	goto cF
cG:
	dI = j
	goto cH
cI:
	C = dI
	goto cJ
cK:
	dT = base.I32_extend8_s(base.B2i32(C != 0))
	goto cT
cL:
	fR = Fn26959(m, bD+dK)
	a = m.M
	R = fR
	goto cM
cN:
	bF = C
	goto cO
cP:
	dL = l1 + 6
	goto cQ
cS:
	dQ = 2
	dR = 1
	dS = dN - dR
	if dR < dS {
		bG = bG + dQ
		dN = dS
		bH = bH + dQ
		goto cR
	}
	S = bE
	goto i
cV:
	bI = fT
	goto cW
cX:
	dX = fU
	goto cY
z:
	d0 = fZ
	goto A
B:
	if l3 < 0 {
		goto dB
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d2 = k >> 5
	if k < 0 {
		goto dC
	}
	bJ = d2
dD:
	if l3 < bJ {
		goto dE
	}
	d3 = bJ
dF:
	d4 = d2
	d5 = d1
	T = d3
dG:
	bK = -1
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if d6&1 != 0 {
		t = bK
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bL = base.I32_extend16_s(d6)
	if bL < 0 {
		goto dH
	}
	q = bL >> 5
dI:
	if q < 0 {
		t = bK
		goto b
	}
	aA = q & (q >> 31)
	d7 = q - aA
	if uint32(q) < uint32(d7) {
		goto dJ
	}
	U = d7
dK:
	if U == 0 {
		t = bK
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bL&2 != 0 {
		goto dL
	}
	aB = f2
dM:
	if k < 0 {
		goto dN
	}
	d8 = d4
dO:
	bM = d8 - T
	V = -1
	if U == 0 {
		D = V
		goto g
	}
	if aA < 0 {
		D = V
		goto g
	}
	if aB == 0 {
		D = V
		goto g
	}
	aC = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aC&1 != 0 {
		D = V
		goto g
	}
	if U < 0 {
		goto dP
	}
dQ:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aC&2 != 0 {
		goto dR
	}
	bN = f4
dS:
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC < 0 {
		goto dT
	}
	aD = aC >> 5
dU:
	if T < aD {
		goto dV
	}
	d9 = aD
dW:
	ea = 0
	if ea <= T {
		goto dX
	}
	bO = ea
dY:
	eb = aD - bO
	if bM < eb {
		goto dZ
	}
	ec = eb
d0:
	ed = 0
	if ed <= bM {
		goto d1
	}
	ee = ed
d2:
	ef = 1
	eg = Fn26957(m, bN+bO<<1, ee, aB+aA<<(uint(ef)%32), U)
	a = m.M
	if eg != 0 {
		goto d3
	}
	eh = -1
d4:
	D = eh
g:
	t = D
	goto b
dB:
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d4 = k >> 5
	d5 = f0
	T = 0
	goto dG
dC:
	bJ = d1
	goto dD
dE:
	d3 = l3
	goto dF
dH:
	q = f1
	goto dI
dJ:
	U = q
	goto dK
dL:
	aB = l2 + 6
	goto dM
dN:
	d8 = d5
	goto dO
dP:
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(aB+aA<<1))))
	if f3 == 0 {
		D = V
		goto g
	}
	goto dQ
dR:
	bN = l1 + 6
	goto dS
dT:
	aD = f5
	goto dU
dV:
	d9 = T
	goto dW
dX:
	bO = d9
	goto dY
dZ:
	ec = bM
	goto d0
d1:
	ee = ec
	goto d2
d3:
	eh = (eg - bN) >> (uint(ef) % 32)
	goto d4
C:
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	el = f6
	em = k >> 5
	W = 0
	goto H
D:
	bP = ei
	goto E
F:
	ek = l3
	goto G
I:
	r = f7
	goto J
K:
	X = r
	goto L
M:
	aF = l2 + 6
	goto N
O:
	ep = el
	goto P
Q:
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(aF+aE<<1))))
	if f9 == 0 {
		s = Y
		goto d
	}
	goto R
S:
	bS = l1 + 6
	goto T
U:
	aH = gb
	goto V
W:
	eq = W
	goto X
Y:
	bT = eq
	goto Z
aa:
	et = bR
	goto ab
ac:
	ev = et
	goto ad
ae:
	ey = (ex - bS) >> (uint(ew) % 32)
	goto af
}
func Fn24691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bg, nw, nx, f3, ny, f4, nz, f5, bh, nA, bi, f6, f7, nB, f8, nC int32
	var nD, f9, nE, b, c, bj, R, nF, nG, nH, nI, nJ, nK, nL, nM, nN int32
	var nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3 int32
	var n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj int32
	var ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz int32
	var oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, ga, gb, oM, oN int32
	var gc, gd, ge, gf, bk, bl, S, gg, bm, gh, oO, bn, T, gi, oP, gj int32
	var bo, oQ, bp, gk, oR, gl, oS, gm, bq, gn, d, gp, gq, gr, br, gs int32
	var bs, bt, U, gt, bu, gu, oT, bv, V, gv, oU, gw, bw, oV, bx, gx int32
	var oW, gy, oX, gz, by, gA, e, gB, gC, gD, bz, gE, bA, bB, W, gF int32
	var bC, gG, oY, bD, X, gH, oZ, gI, bE, o0, bF, gJ, o1, gK, o2, gL int32
	var bG, gM, f, gN, gO, gP, bH, gQ, bI, bJ, Y, gR, bK, gS, o3, bL int32
	var Z, gT, o4, gU, bM, o5, bN, gV, o6, gW, o7, gX, bO, gY, g, gZ int32
	var g0, g1, bP, g2, bQ, bR, aa, g3, bS, g4, o8, bT, ab, g5, o9, g6 int32
	var bU, pa, bV, g7, pb, g8, pc, g9, bW, ha, h, hb, hc, hd, bX, he int32
	var bY, bZ, ac, hf, b0, hg, pd, b1, ad, hh, pe, hi, b2, pf, b3, hj int32
	var pg, hk, ph, hl, b4, hm, i, hn, ho, hp, b5, hq, b6, b7, ae, hr int32
	var b8, hs, pi, b9, af, ht, pj, hu, ca, pk, cb, hv, pl, hw, pm, hx int32
	var cc, hy, j, hz, hA, hB, cd, hC, ce, cf, ag, hD, cg, hE, pn, ch int32
	var ah, hF, po, hG, ci, pp, cj, hH, pq, hI, pr, hJ, ck, hK, k, hL int32
	var hM, hN, cl, hO, cm, cn, ai, hP, co, hQ, ps, cp, aj, hR, pt, hS int32
	var cq, pu, cr, hT, pv, hU, pw, hV, cs, hW, l, hX, hY, hZ, ct, h0 int32
	var cu, cv, ak, h1, cw, h2, px, cx, al, h3, py, h4, cy, pz, cz, h5 int32
	var pA, h6, pB, h7, cA, h8, n, h9, ia, ib, cB, ic, cC, cD, am, id int32
	var cE, ie, pC, cF, an, ig, pD, ih, cG, pE, cH, ii, pF, ij, pG, ik int32
	var cI, il, o, im, in, io, cJ, ip, cK, cL, ao, iq, cM, ir, pH, cN int32
	var ap, is, pI, it, cO, pJ, cP, iu, pK, iv, pL, iw, cQ, ix, p, iy int32
	var iz, iA, cR, iB, cS, cT, aq, iC, cU, iD, pM, cV, ar, iE, pN, iF int32
	var cW, pO, cX, iG, pP, iH, pQ, iI, cY, iJ, q, iK, iL, iM, cZ, iN int32
	var c0, c1, as, iO, c2, iP, pR, c3, at, iQ, pS, iR, c4, pT, c5, iS int32
	var pU, iT, pV, iU, c6, iV, r, iW, iX, iY, c7, iZ, c8, c9, au, i0 int32
	var da, i1, pW, db, av, i2, pX, i3, dc, pY, dd, i4, pZ, i5, p0, i6 int32
	var de, i7, s, i8, i9, ja, df, jb, dg, dh, aw, jc, di, jd, p1, dj int32
	var ax, je, p2, jf, dk, p3, dl, jg, p4, jh, p5, ji, dm, jj, t, jk int32
	var jl, jm, dn, jn, do, dp, ay, jo, dq, jp, p6, dr, az, jq, p7, jr int32
	var ds, p8, dt, js, p9, jt, qa, ju, du, jv, u, jw, jx, jy, dv, jz int32
	var dw, dx, aA, jA, dy, jB, qb, dz, aB, jC, qc, jD, dA, qd, dB, jE int32
	var qe, jF, qf, jG, dC, jH, v, jI, jJ, jK, dD, jL, dE, dF, aC, jM int32
	var dG, jN, qg, dH, aD, jO, qh, jP, dI, qi, dJ, jQ, qj, jR, qk, jS int32
	var dK, jT, w, jU, jV, jW, dL, jX, dM, dN, aE, jY, dO, jZ, ql, dP int32
	var aF, j0, qm, j1, dQ, qn, dR, j2, qo, j3, qp, j4, dS, j5, x, j6 int32
	var j7, dT, aG, j8, j9, qq, ka, qr, kb, dU, qs, dV, kc, qt, kd, qu int32
	var aH, ke, kf, dW, kg, dX, dY, aI, kh, dZ, ki, qv, d0, aJ, kj, qw int32
	var kk, d1, qx, d2, kl, qy, km, qz, kn, d3, ko, y, kp, kq, kr, d4 int32
	var ks, d5, d6, aK, kt, d7, ku, qA, d8, aL, kv, qB, kw, d9, qC, ea int32
	var kx, qD, ky, qE, kz, eb, kA, z, kB, kC, kD, ec, kE, ed, ee, aM int32
	var kF, ef, kG, qF, eg, aN, kH, qG, kI, eh, qH, ei, kJ, qI, kK, qJ int32
	var kL, ej, kM, A, kN, kO, kP, ek, kQ, el, em, aO, kR, en, kS, qK int32
	var eo, aP, kT, qL, kU, ep, qM, eq, kV, qN, kW, qO, kX, er, kY, B int32
	var kZ, k0, k1, es, k2, et, eu, aQ, k3, ev, k4, qP, ew, aR, k5, qQ int32
	var k6, ex, qR, ey, k7, qS, k8, qT, k9, ez, la, C, lb, lc, ld, eA int32
	var le, eB, eC, aS, lf, eD, lg, qU, eE, aT, lh, qV, li, eF, qW, eG int32
	var lj, qX, lk, qY, ll, eH, lm, D, ln, lo, lp, eI, lq, eJ, eK, aU int32
	var lr, eL, ls, qZ, eM, aV, lt, q0, lu, eN, q1, eO, lv, q2, lw, q3 int32
	var lx, eP, ly, E, lz, lA, lB, eQ, lC, eR, eS, aW, lD, eT, lE, q4 int32
	var eU, aX, lF, q5, lG, eV, q6, eW, lH, q7, lI, q8, lJ, eX, lK, F int32
	var lL, lM, lN, eY, lO, eZ, e0, aY, lP, e1, lQ, q9, e2, aZ, lR, ra int32
	var lS, e3, rb, e4, lT, rc, lU, rd, lV, e5, lW, G, lX, lY, lZ, e6 int32
	var l2, e7, e8, a0, l3, e9, l4, re, fa, a1, l5, rf, l6, fb, rg, fc int32
	var l7, rh, l8, ri, l9, fd, ma, H, mb, mc, md, fe, me, ff, fg, a2 int32
	var mf, fh, mg, rj, fi, a3, mh, rk, mi, fj, rl, fk, mj, rm, mk, rn int32
	var ml, fl, mm, I, mn, mo, mp, fm, mq, fn, fo, a4, mr, fp, ms, ro int32
	var fq, a5, mt, rp, mu, fr, rq, fs, mv, rr, mw, rs, mx, ft, my, J int32
	var mz, mA, mB, fu, mC, fv, fw, a6, mD, fx, mE, rt, fy, a7, mF, ru int32
	var mG, fz, rv, fA, mH, rw, mI, rx, mJ, fB, mK, K, mL, mM, mN, fC int32
	var mO, fD, fE, a8, mP, fF, mQ, ry, fG, a9, mR, rz, mS, fH, rA, fI int32
	var mT, rB, mU, rC, mV, fJ, mW, L, mX, mY, mZ, fK, m0, fL, fM, ba int32
	var m1, fN, m2, rD, fO, bb, m3, rE, m4, fP, rF, fQ, m5, rG, m6, rH int32
	var m7, fR, m8, N, m9, na, rI, nb, nc, nd, ne, rJ, rK, nf, ng, fS int32
	var rL, rM, nh, ni, fT, rN, nj, rO, rP, rQ, bc, fU, rR, nk, rS, nl int32
	var fV, nm, fW, fX, bd, nn, fY, no, rT, fZ, be, np, rU, nq, f0, rV int32
	var f1, nr, rW, ns, rX, nt, f2, nu, O, bf, rY, P, nv, rZ, r0, Q int32
	var r1, r2, r3, r4, r5, r6 int64
	var r7, r8 float64
	bg = 0
	nw = Fn23054(m, l0, l1)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto Q
	}
	if nw == 0 {
		goto R
	}
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+96)))
	if f3&1 != 0 {
		goto S
	}
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+96)))
	if f4&1 != 0 {
		Q = bg
		goto L
	}
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f5 = base.I32_extend16_s(f3)
	if f5 < 0 {
		goto T
	}
	bh = f5 >> 5
U:
	nA = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	bi = base.I32_extend16_s(f4)
	if bi < 0 {
		goto V
	}
	f6 = bi >> 5
W:
	if bh != f6 {
		Q = bg
		goto L
	}
	f7 = l0 + 92
	nB = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if bi&2 != 0 {
		goto X
	}
	f8 = nB
Y:
	nC = *(*int32)(unsafe.Add(a, uint32(f7)+16))
	nD = int32(*(*uint16)(unsafe.Add(a, uint32(f7)+4)))
	if nD&2 != 0 {
		goto Z
	}
	f9 = nC
aa:
	nE = Fn28009(m, f9, f8, bh<<1)
	a = m.M
	if base.B2i32(nE == 0) == 0 {
		Q = bg
		goto L
	}
ab:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if b == 0 {
		goto ac
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	if c == 0 {
		goto ad
	}
	bj = 1
	if b == c {
		P = bj
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != nF {
		goto a
	}
	nG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if nG != nH {
		goto a
	}
	nI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if nI != nJ {
		goto a
	}
	nK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if nK != nL {
		goto a
	}
	nM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if nM != nN {
		goto a
	}
	nO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	nP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if nO != nP {
		goto a
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if nQ != nR {
		goto a
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	nT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if nS != nT {
		goto a
	}
	nU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if nU != nV {
		goto a
	}
	nW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nX = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if nW != nX {
		goto a
	}
	nY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if nY != nZ {
		goto a
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if n0 != n1 {
		goto a
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if n2 != n3 {
		goto a
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if n4 != n5 {
		goto a
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if n6 != n7 {
		goto a
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if n8 != n9 {
		goto a
	}
	oa = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ob = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if oa != ob {
		goto a
	}
	oc = *(*int32)(unsafe.Add(a, uint32(b)+144))
	od = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if oc != od {
		goto a
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b)+152))
	of = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if oe != of {
		goto a
	}
	og = *(*int32)(unsafe.Add(a, uint32(b)+160))
	oh = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if og != oh {
		goto a
	}
	oi = *(*int32)(unsafe.Add(a, uint32(b)+232))
	oj = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if oi != oj {
		goto a
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ol = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if ok != ol {
		goto a
	}
	om = *(*int32)(unsafe.Add(a, uint32(b)+248))
	on = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if om != on {
		goto a
	}
	oo = *(*int32)(unsafe.Add(a, uint32(b)+256))
	op = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if oo != op {
		goto a
	}
	oq = *(*int32)(unsafe.Add(a, uint32(b)+264))
	or = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if oq != or {
		goto a
	}
	os = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ot = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if os != ot {
		goto a
	}
	ou = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ov = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if ou != ov {
		goto a
	}
	ow = *(*int32)(unsafe.Add(a, uint32(b)+288))
	ox = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if ow != ox {
		goto a
	}
	oy = *(*int32)(unsafe.Add(a, uint32(b)+296))
	oz = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if oy != oz {
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(b)+448))
	oB = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if oA != oB {
		goto a
	}
	oC = *(*int32)(unsafe.Add(a, uint32(b)+456))
	oD = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if oC != oD {
		goto a
	}
	oE = *(*int32)(unsafe.Add(a, uint32(b)+464))
	oF = *(*int32)(unsafe.Add(a, uint32(c)+464))
	if oE != oF {
		goto a
	}
	oG = *(*int32)(unsafe.Add(a, uint32(b)+472))
	oH = *(*int32)(unsafe.Add(a, uint32(c)+472))
	if oG != oH {
		goto a
	}
	oI = *(*int32)(unsafe.Add(a, uint32(b)+480))
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+480))
	if oI != oJ {
		goto a
	}
	oK = *(*int32)(unsafe.Add(a, uint32(b)+488))
	oL = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if oK != oL {
		goto a
	}
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	r2 = *(*int64)(unsafe.Add(a, uint32(c)+416))
	ga = 424
	r3 = *(*int64)(unsafe.Add(a, uint32(b+ga)))
	r4 = *(*int64)(unsafe.Add(a, uint32(c+ga)))
	gb = 440
	oM = *(*int32)(unsafe.Add(a, uint32(b+gb)))
	oN = *(*int32)(unsafe.Add(a, uint32(c+gb)))
	gc = 432
	r5 = *(*int64)(unsafe.Add(a, uint32(b+gc)))
	r6 = *(*int64)(unsafe.Add(a, uint32(c+gc)))
	if r1^r2|(r3^r4)|(base.I64_extend_i32_u(oM^oN)|(r5^r6)) != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gf = 1
	if gd == ge {
		d = gf
		goto b
	}
	if R <= 0 {
		d = gf
		goto b
	}
	bk = R << 6
	bl = gd
	S = ge
	gg = R + 1
ae:
	bm = bl + bk
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(bm-60))))
	if gh&1 != 0 {
		goto af
	}
	bn = 0
	T = S + bk
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(T-60))))
	if gi&1 != 0 {
		d = bn
		goto b
	}
	oP = *(*int32)(unsafe.Add(a, uint32(bm-56)))
	gj = base.I32_extend16_s(gh)
	if gj < 0 {
		goto ag
	}
	bo = gj >> 5
ah:
	oQ = *(*int32)(unsafe.Add(a, uint32(T-56)))
	bp = base.I32_extend16_s(gi)
	if bp < 0 {
		goto ai
	}
	gk = bp >> 5
aj:
	if bo != gk {
		d = bn
		goto b
	}
	oR = *(*int32)(unsafe.Add(a, uint32(T-48)))
	if bp&2 != 0 {
		goto ak
	}
	gl = oR
al:
	oS = Fn26726(m, bm+-64, gl, bo)
	a = m.M
	if oS == 0 {
		d = bn
		goto b
	}
am:
	gm = -64
	bq = 1
	gn = gg - bq
	if bq < gn {
		bl = bl + gm
		S = S + gm
		gg = gn
		goto ae
	}
	d = bq
b:
	gp = d
an:
	if gp == 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gs = 1
	if gq == gr {
		e = gs
		goto c
	}
	if br <= 0 {
		e = gs
		goto c
	}
	bs = br << 6
	bt = gq
	U = gr
	gt = br + 1
ao:
	bu = bt + bs
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(bu-60))))
	if gu&1 != 0 {
		goto ap
	}
	bv = 0
	V = U + bs
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(V-60))))
	if gv&1 != 0 {
		e = bv
		goto c
	}
	oU = *(*int32)(unsafe.Add(a, uint32(bu-56)))
	gw = base.I32_extend16_s(gu)
	if gw < 0 {
		goto aq
	}
	bw = gw >> 5
ar:
	oV = *(*int32)(unsafe.Add(a, uint32(V-56)))
	bx = base.I32_extend16_s(gv)
	if bx < 0 {
		goto as
	}
	gx = bx >> 5
at:
	if bw != gx {
		e = bv
		goto c
	}
	oW = *(*int32)(unsafe.Add(a, uint32(V-48)))
	if bx&2 != 0 {
		goto au
	}
	gy = oW
av:
	oX = Fn26726(m, bu+-64, gy, bw)
	a = m.M
	if oX == 0 {
		e = bv
		goto c
	}
aw:
	gz = -64
	by = 1
	gA = gt - by
	if by < gA {
		bt = bt + gz
		U = U + gz
		gt = gA
		goto ao
	}
	e = by
c:
	gB = e
ax:
	if gB == 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gE = 1
	if gC == gD {
		f = gE
		goto d
	}
	if bz <= 0 {
		f = gE
		goto d
	}
	bA = bz << 6
	bB = gC
	W = gD
	gF = bz + 1
ay:
	bC = bB + bA
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(bC-60))))
	if gG&1 != 0 {
		goto az
	}
	bD = 0
	X = W + bA
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(X-60))))
	if gH&1 != 0 {
		f = bD
		goto d
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(bC-56)))
	gI = base.I32_extend16_s(gG)
	if gI < 0 {
		goto aA
	}
	bE = gI >> 5
aB:
	o0 = *(*int32)(unsafe.Add(a, uint32(X-56)))
	bF = base.I32_extend16_s(gH)
	if bF < 0 {
		goto aC
	}
	gJ = bF >> 5
aD:
	if bE != gJ {
		f = bD
		goto d
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(X-48)))
	if bF&2 != 0 {
		goto aE
	}
	gK = o1
aF:
	o2 = Fn26726(m, bC+-64, gK, bE)
	a = m.M
	if o2 == 0 {
		f = bD
		goto d
	}
aG:
	gL = -64
	bG = 1
	gM = gF - bG
	if bG < gM {
		bB = bB + gL
		W = W + gL
		gF = gM
		goto ay
	}
	f = bG
d:
	gN = f
aH:
	if gN == 0 {
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gQ = 1
	if gO == gP {
		g = gQ
		goto e
	}
	if bH <= 0 {
		g = gQ
		goto e
	}
	bI = bH << 6
	bJ = gO
	Y = gP
	gR = bH + 1
aI:
	bK = bJ + bI
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(bK-60))))
	if gS&1 != 0 {
		goto aJ
	}
	bL = 0
	Z = Y + bI
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(Z-60))))
	if gT&1 != 0 {
		g = bL
		goto e
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(bK-56)))
	gU = base.I32_extend16_s(gS)
	if gU < 0 {
		goto aK
	}
	bM = gU >> 5
aL:
	o5 = *(*int32)(unsafe.Add(a, uint32(Z-56)))
	bN = base.I32_extend16_s(gT)
	if bN < 0 {
		goto aM
	}
	gV = bN >> 5
aN:
	if bM != gV {
		g = bL
		goto e
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(Z-48)))
	if bN&2 != 0 {
		goto aO
	}
	gW = o6
aP:
	o7 = Fn26726(m, bK+-64, gW, bM)
	a = m.M
	if o7 == 0 {
		g = bL
		goto e
	}
aQ:
	gX = -64
	bO = 1
	gY = gR - bO
	if bO < gY {
		bJ = bJ + gX
		Y = Y + gX
		gR = gY
		goto aI
	}
	g = bO
e:
	gZ = g
aR:
	if gZ == 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g2 = 1
	if g0 == g1 {
		h = g2
		goto f
	}
	if bP <= 0 {
		h = g2
		goto f
	}
	bQ = bP << 6
	bR = g0
	aa = g1
	g3 = bP + 1
aS:
	bS = bR + bQ
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(bS-60))))
	if g4&1 != 0 {
		goto aT
	}
	bT = 0
	ab = aa + bQ
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(ab-60))))
	if g5&1 != 0 {
		h = bT
		goto f
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(bS-56)))
	g6 = base.I32_extend16_s(g4)
	if g6 < 0 {
		goto aU
	}
	bU = g6 >> 5
aV:
	pa = *(*int32)(unsafe.Add(a, uint32(ab-56)))
	bV = base.I32_extend16_s(g5)
	if bV < 0 {
		goto aW
	}
	g7 = bV >> 5
aX:
	if bU != g7 {
		h = bT
		goto f
	}
	pb = *(*int32)(unsafe.Add(a, uint32(ab-48)))
	if bV&2 != 0 {
		goto aY
	}
	g8 = pb
aZ:
	pc = Fn26726(m, bS+-64, g8, bU)
	a = m.M
	if pc == 0 {
		h = bT
		goto f
	}
a0:
	g9 = -64
	bW = 1
	ha = g3 - bW
	if bW < ha {
		bR = bR + g9
		aa = aa + g9
		g3 = ha
		goto aS
	}
	h = bW
f:
	hb = h
a1:
	if hb == 0 {
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	he = 1
	if hc == hd {
		i = he
		goto g
	}
	if bX <= 0 {
		i = he
		goto g
	}
	bY = bX << 6
	bZ = hc
	ac = hd
	hf = bX + 1
a2:
	b0 = bZ + bY
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(b0-60))))
	if hg&1 != 0 {
		goto a3
	}
	b1 = 0
	ad = ac + bY
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(ad-60))))
	if hh&1 != 0 {
		i = b1
		goto g
	}
	pe = *(*int32)(unsafe.Add(a, uint32(b0-56)))
	hi = base.I32_extend16_s(hg)
	if hi < 0 {
		goto a4
	}
	b2 = hi >> 5
a5:
	pf = *(*int32)(unsafe.Add(a, uint32(ad-56)))
	b3 = base.I32_extend16_s(hh)
	if b3 < 0 {
		goto a6
	}
	hj = b3 >> 5
a7:
	if b2 != hj {
		i = b1
		goto g
	}
	pg = *(*int32)(unsafe.Add(a, uint32(ad-48)))
	if b3&2 != 0 {
		goto a8
	}
	hk = pg
a9:
	ph = Fn26726(m, b0+-64, hk, b2)
	a = m.M
	if ph == 0 {
		i = b1
		goto g
	}
ba:
	hl = -64
	b4 = 1
	hm = hf - b4
	if b4 < hm {
		bZ = bZ + hl
		ac = ac + hl
		hf = hm
		goto a2
	}
	i = b4
g:
	hn = i
bb:
	if hn == 0 {
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hq = 1
	if ho == hp {
		j = hq
		goto h
	}
	if b5 <= 0 {
		j = hq
		goto h
	}
	b6 = b5 << 6
	b7 = ho
	ae = hp
	hr = b5 + 1
bc:
	b8 = b7 + b6
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(b8-60))))
	if hs&1 != 0 {
		goto bd
	}
	b9 = 0
	af = ae + b6
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(af-60))))
	if ht&1 != 0 {
		j = b9
		goto h
	}
	pj = *(*int32)(unsafe.Add(a, uint32(b8-56)))
	hu = base.I32_extend16_s(hs)
	if hu < 0 {
		goto be
	}
	ca = hu >> 5
bf:
	pk = *(*int32)(unsafe.Add(a, uint32(af-56)))
	cb = base.I32_extend16_s(ht)
	if cb < 0 {
		goto bg
	}
	hv = cb >> 5
bh:
	if ca != hv {
		j = b9
		goto h
	}
	pl = *(*int32)(unsafe.Add(a, uint32(af-48)))
	if cb&2 != 0 {
		goto bi
	}
	hw = pl
bj:
	pm = Fn26726(m, b8+-64, hw, ca)
	a = m.M
	if pm == 0 {
		j = b9
		goto h
	}
bk:
	hx = -64
	cc = 1
	hy = hr - cc
	if cc < hy {
		b7 = b7 + hx
		ae = ae + hx
		hr = hy
		goto bc
	}
	j = cc
h:
	hz = j
bl:
	if hz == 0 {
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hB = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hC = 1
	if hA == hB {
		k = hC
		goto i
	}
	if cd <= 0 {
		k = hC
		goto i
	}
	ce = cd << 6
	cf = hA
	ag = hB
	hD = cd + 1
bm:
	cg = cf + ce
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(cg-60))))
	if hE&1 != 0 {
		goto bn
	}
	ch = 0
	ah = ag + ce
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(ah-60))))
	if hF&1 != 0 {
		k = ch
		goto i
	}
	po = *(*int32)(unsafe.Add(a, uint32(cg-56)))
	hG = base.I32_extend16_s(hE)
	if hG < 0 {
		goto bo
	}
	ci = hG >> 5
bp:
	pp = *(*int32)(unsafe.Add(a, uint32(ah-56)))
	cj = base.I32_extend16_s(hF)
	if cj < 0 {
		goto bq
	}
	hH = cj >> 5
br:
	if ci != hH {
		k = ch
		goto i
	}
	pq = *(*int32)(unsafe.Add(a, uint32(ah-48)))
	if cj&2 != 0 {
		goto bs
	}
	hI = pq
bt:
	pr = Fn26726(m, cg+-64, hI, ci)
	a = m.M
	if pr == 0 {
		k = ch
		goto i
	}
bu:
	hJ = -64
	ck = 1
	hK = hD - ck
	if ck < hK {
		cf = cf + hJ
		ag = ag + hJ
		hD = hK
		goto bm
	}
	k = ck
i:
	hL = k
bv:
	if hL == 0 {
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hO = 1
	if hM == hN {
		l = hO
		goto j
	}
	if cl <= 0 {
		l = hO
		goto j
	}
	cm = cl << 6
	cn = hM
	ai = hN
	hP = cl + 1
bw:
	co = cn + cm
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(co-60))))
	if hQ&1 != 0 {
		goto bx
	}
	cp = 0
	aj = ai + cm
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(aj-60))))
	if hR&1 != 0 {
		l = cp
		goto j
	}
	pt = *(*int32)(unsafe.Add(a, uint32(co-56)))
	hS = base.I32_extend16_s(hQ)
	if hS < 0 {
		goto by
	}
	cq = hS >> 5
bz:
	pu = *(*int32)(unsafe.Add(a, uint32(aj-56)))
	cr = base.I32_extend16_s(hR)
	if cr < 0 {
		goto bA
	}
	hT = cr >> 5
bB:
	if cq != hT {
		l = cp
		goto j
	}
	pv = *(*int32)(unsafe.Add(a, uint32(aj-48)))
	if cr&2 != 0 {
		goto bC
	}
	hU = pv
bD:
	pw = Fn26726(m, co+-64, hU, cq)
	a = m.M
	if pw == 0 {
		l = cp
		goto j
	}
bE:
	hV = -64
	cs = 1
	hW = hP - cs
	if cs < hW {
		cn = cn + hV
		ai = ai + hV
		hP = hW
		goto bw
	}
	l = cs
j:
	hX = l
bF:
	if hX == 0 {
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+80))
	h0 = 1
	if hY == hZ {
		n = h0
		goto k
	}
	if ct <= 0 {
		n = h0
		goto k
	}
	cu = ct << 6
	cv = hY
	ak = hZ
	h1 = ct + 1
bG:
	cw = cv + cu
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(cw-60))))
	if h2&1 != 0 {
		goto bH
	}
	cx = 0
	al = ak + cu
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(al-60))))
	if h3&1 != 0 {
		n = cx
		goto k
	}
	py = *(*int32)(unsafe.Add(a, uint32(cw-56)))
	h4 = base.I32_extend16_s(h2)
	if h4 < 0 {
		goto bI
	}
	cy = h4 >> 5
bJ:
	pz = *(*int32)(unsafe.Add(a, uint32(al-56)))
	cz = base.I32_extend16_s(h3)
	if cz < 0 {
		goto bK
	}
	h5 = cz >> 5
bL:
	if cy != h5 {
		n = cx
		goto k
	}
	pA = *(*int32)(unsafe.Add(a, uint32(al-48)))
	if cz&2 != 0 {
		goto bM
	}
	h6 = pA
bN:
	pB = Fn26726(m, cw+-64, h6, cy)
	a = m.M
	if pB == 0 {
		n = cx
		goto k
	}
bO:
	h7 = -64
	cA = 1
	h8 = h1 - cA
	if cA < h8 {
		cv = cv + h7
		ak = ak + h7
		h1 = h8
		goto bG
	}
	n = cA
k:
	h9 = n
bP:
	if h9 == 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ib = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ic = 1
	if ia == ib {
		o = ic
		goto l
	}
	if cB <= 0 {
		o = ic
		goto l
	}
	cC = cB << 6
	cD = ia
	am = ib
	id = cB + 1
bQ:
	cE = cD + cC
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(cE-60))))
	if ie&1 != 0 {
		goto bR
	}
	cF = 0
	an = am + cC
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(an-60))))
	if ig&1 != 0 {
		o = cF
		goto l
	}
	pD = *(*int32)(unsafe.Add(a, uint32(cE-56)))
	ih = base.I32_extend16_s(ie)
	if ih < 0 {
		goto bS
	}
	cG = ih >> 5
bT:
	pE = *(*int32)(unsafe.Add(a, uint32(an-56)))
	cH = base.I32_extend16_s(ig)
	if cH < 0 {
		goto bU
	}
	ii = cH >> 5
bV:
	if cG != ii {
		o = cF
		goto l
	}
	pF = *(*int32)(unsafe.Add(a, uint32(an-48)))
	if cH&2 != 0 {
		goto bW
	}
	ij = pF
bX:
	pG = Fn26726(m, cE+-64, ij, cG)
	a = m.M
	if pG == 0 {
		o = cF
		goto l
	}
bY:
	ik = -64
	cI = 1
	il = id - cI
	if cI < il {
		cD = cD + ik
		am = am + ik
		id = il
		goto bQ
	}
	o = cI
l:
	im = o
bZ:
	if im == 0 {
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(b)+92))
	io = *(*int32)(unsafe.Add(a, uint32(c)+92))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ip = 1
	if in == io {
		p = ip
		goto m
	}
	if cJ <= 0 {
		p = ip
		goto m
	}
	cK = cJ << 6
	cL = in
	ao = io
	iq = cJ + 1
b0:
	cM = cL + cK
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(cM-60))))
	if ir&1 != 0 {
		goto b1
	}
	cN = 0
	ap = ao + cK
	is = int32(*(*uint16)(unsafe.Add(a, uint32(ap-60))))
	if is&1 != 0 {
		p = cN
		goto m
	}
	pI = *(*int32)(unsafe.Add(a, uint32(cM-56)))
	it = base.I32_extend16_s(ir)
	if it < 0 {
		goto b2
	}
	cO = it >> 5
b3:
	pJ = *(*int32)(unsafe.Add(a, uint32(ap-56)))
	cP = base.I32_extend16_s(is)
	if cP < 0 {
		goto b4
	}
	iu = cP >> 5
b5:
	if cO != iu {
		p = cN
		goto m
	}
	pK = *(*int32)(unsafe.Add(a, uint32(ap-48)))
	if cP&2 != 0 {
		goto b6
	}
	iv = pK
b7:
	pL = Fn26726(m, cM+-64, iv, cO)
	a = m.M
	if pL == 0 {
		p = cN
		goto m
	}
b8:
	iw = -64
	cQ = 1
	ix = iq - cQ
	if cQ < ix {
		cL = cL + iw
		ao = ao + iw
		iq = ix
		goto b0
	}
	p = cQ
m:
	iy = p
b9:
	if iy == 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iB = 1
	if iz == iA {
		q = iB
		goto n
	}
	if cR <= 0 {
		q = iB
		goto n
	}
	cS = cR << 6
	cT = iz
	aq = iA
	iC = cR + 1
ca:
	cU = cT + cS
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(cU-60))))
	if iD&1 != 0 {
		goto cb
	}
	cV = 0
	ar = aq + cS
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(ar-60))))
	if iE&1 != 0 {
		q = cV
		goto n
	}
	pN = *(*int32)(unsafe.Add(a, uint32(cU-56)))
	iF = base.I32_extend16_s(iD)
	if iF < 0 {
		goto cc
	}
	cW = iF >> 5
cd:
	pO = *(*int32)(unsafe.Add(a, uint32(ar-56)))
	cX = base.I32_extend16_s(iE)
	if cX < 0 {
		goto ce
	}
	iG = cX >> 5
cf:
	if cW != iG {
		q = cV
		goto n
	}
	pP = *(*int32)(unsafe.Add(a, uint32(ar-48)))
	if cX&2 != 0 {
		goto cg
	}
	iH = pP
ch:
	pQ = Fn26726(m, cU+-64, iH, cW)
	a = m.M
	if pQ == 0 {
		q = cV
		goto n
	}
ci:
	iI = -64
	cY = 1
	iJ = iC - cY
	if cY < iJ {
		cT = cT + iI
		aq = aq + iI
		iC = iJ
		goto ca
	}
	q = cY
n:
	iK = q
cj:
	if iK == 0 {
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iM = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	iN = 1
	if iL == iM {
		r = iN
		goto o
	}
	if cZ <= 0 {
		r = iN
		goto o
	}
	c0 = cZ << 6
	c1 = iL
	as = iM
	iO = cZ + 1
ck:
	c2 = c1 + c0
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(c2-60))))
	if iP&1 != 0 {
		goto cl
	}
	c3 = 0
	at = as + c0
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(at-60))))
	if iQ&1 != 0 {
		r = c3
		goto o
	}
	pS = *(*int32)(unsafe.Add(a, uint32(c2-56)))
	iR = base.I32_extend16_s(iP)
	if iR < 0 {
		goto cm
	}
	c4 = iR >> 5
cn:
	pT = *(*int32)(unsafe.Add(a, uint32(at-56)))
	c5 = base.I32_extend16_s(iQ)
	if c5 < 0 {
		goto co
	}
	iS = c5 >> 5
cp:
	if c4 != iS {
		r = c3
		goto o
	}
	pU = *(*int32)(unsafe.Add(a, uint32(at-48)))
	if c5&2 != 0 {
		goto cq
	}
	iT = pU
cr:
	pV = Fn26726(m, c2+-64, iT, c4)
	a = m.M
	if pV == 0 {
		r = c3
		goto o
	}
cs:
	iU = -64
	c6 = 1
	iV = iO - c6
	if c6 < iV {
		c1 = c1 + iU
		as = as + iU
		iO = iV
		goto ck
	}
	r = c6
o:
	iW = r
ct:
	if iW == 0 {
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+116))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	iZ = 1
	if iX == iY {
		s = iZ
		goto p
	}
	if c7 <= 0 {
		s = iZ
		goto p
	}
	c8 = c7 << 6
	c9 = iX
	au = iY
	i0 = c7 + 1
cu:
	da = c9 + c8
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(da-60))))
	if i1&1 != 0 {
		goto cv
	}
	db = 0
	av = au + c8
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(av-60))))
	if i2&1 != 0 {
		s = db
		goto p
	}
	pX = *(*int32)(unsafe.Add(a, uint32(da-56)))
	i3 = base.I32_extend16_s(i1)
	if i3 < 0 {
		goto cw
	}
	dc = i3 >> 5
cx:
	pY = *(*int32)(unsafe.Add(a, uint32(av-56)))
	dd = base.I32_extend16_s(i2)
	if dd < 0 {
		goto cy
	}
	i4 = dd >> 5
cz:
	if dc != i4 {
		s = db
		goto p
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(av-48)))
	if dd&2 != 0 {
		goto cA
	}
	i5 = pZ
cB:
	p0 = Fn26726(m, da+-64, i5, dc)
	a = m.M
	if p0 == 0 {
		s = db
		goto p
	}
cC:
	i6 = -64
	de = 1
	i7 = i0 - de
	if de < i7 {
		c9 = c9 + i6
		au = au + i6
		i0 = i7
		goto cu
	}
	s = de
p:
	i8 = s
cD:
	if i8 == 0 {
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ja = *(*int32)(unsafe.Add(a, uint32(c)+124))
	df = *(*int32)(unsafe.Add(a, uint32(b)+128))
	jb = 1
	if i9 == ja {
		t = jb
		goto q
	}
	if df <= 0 {
		t = jb
		goto q
	}
	dg = df << 6
	dh = i9
	aw = ja
	jc = df + 1
cE:
	di = dh + dg
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(di-60))))
	if jd&1 != 0 {
		goto cF
	}
	dj = 0
	ax = aw + dg
	je = int32(*(*uint16)(unsafe.Add(a, uint32(ax-60))))
	if je&1 != 0 {
		t = dj
		goto q
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(di-56)))
	jf = base.I32_extend16_s(jd)
	if jf < 0 {
		goto cG
	}
	dk = jf >> 5
cH:
	p3 = *(*int32)(unsafe.Add(a, uint32(ax-56)))
	dl = base.I32_extend16_s(je)
	if dl < 0 {
		goto cI
	}
	jg = dl >> 5
cJ:
	if dk != jg {
		t = dj
		goto q
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(ax-48)))
	if dl&2 != 0 {
		goto cK
	}
	jh = p4
cL:
	p5 = Fn26726(m, di+-64, jh, dk)
	a = m.M
	if p5 == 0 {
		t = dj
		goto q
	}
cM:
	ji = -64
	dm = 1
	jj = jc - dm
	if dm < jj {
		dh = dh + ji
		aw = aw + ji
		jc = jj
		goto cE
	}
	t = dm
q:
	jk = t
cN:
	if jk == 0 {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+132))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+132))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jn = 1
	if jl == jm {
		u = jn
		goto r
	}
	if dn <= 0 {
		u = jn
		goto r
	}
	do = dn << 6
	dp = jl
	ay = jm
	jo = dn + 1
cO:
	dq = dp + do
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(dq-60))))
	if jp&1 != 0 {
		goto cP
	}
	dr = 0
	az = ay + do
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(az-60))))
	if jq&1 != 0 {
		u = dr
		goto r
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(dq-56)))
	jr = base.I32_extend16_s(jp)
	if jr < 0 {
		goto cQ
	}
	ds = jr >> 5
cR:
	p8 = *(*int32)(unsafe.Add(a, uint32(az-56)))
	dt = base.I32_extend16_s(jq)
	if dt < 0 {
		goto cS
	}
	js = dt >> 5
cT:
	if ds != js {
		u = dr
		goto r
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(az-48)))
	if dt&2 != 0 {
		goto cU
	}
	jt = p9
cV:
	qa = Fn26726(m, dq+-64, jt, ds)
	a = m.M
	if qa == 0 {
		u = dr
		goto r
	}
cW:
	ju = -64
	du = 1
	jv = jo - du
	if du < jv {
		dp = dp + ju
		ay = ay + ju
		jo = jv
		goto cO
	}
	u = du
r:
	jw = u
cX:
	if jw == 0 {
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+140))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	jz = 1
	if jx == jy {
		v = jz
		goto s
	}
	if dv <= 0 {
		v = jz
		goto s
	}
	dw = dv << 6
	dx = jx
	aA = jy
	jA = dv + 1
cY:
	dy = dx + dw
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(dy-60))))
	if jB&1 != 0 {
		goto cZ
	}
	dz = 0
	aB = aA + dw
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(aB-60))))
	if jC&1 != 0 {
		v = dz
		goto s
	}
	qc = *(*int32)(unsafe.Add(a, uint32(dy-56)))
	jD = base.I32_extend16_s(jB)
	if jD < 0 {
		goto c0
	}
	dA = jD >> 5
c1:
	qd = *(*int32)(unsafe.Add(a, uint32(aB-56)))
	dB = base.I32_extend16_s(jC)
	if dB < 0 {
		goto c2
	}
	jE = dB >> 5
c3:
	if dA != jE {
		v = dz
		goto s
	}
	qe = *(*int32)(unsafe.Add(a, uint32(aB-48)))
	if dB&2 != 0 {
		goto c4
	}
	jF = qe
c5:
	qf = Fn26726(m, dy+-64, jF, dA)
	a = m.M
	if qf == 0 {
		v = dz
		goto s
	}
c6:
	jG = -64
	dC = 1
	jH = jA - dC
	if dC < jH {
		dx = dx + jG
		aA = aA + jG
		jA = jH
		goto cY
	}
	v = dC
s:
	jI = v
c7:
	if jI == 0 {
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+148))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	jL = 1
	if jJ == jK {
		w = jL
		goto t
	}
	if dD <= 0 {
		w = jL
		goto t
	}
	dE = dD << 6
	dF = jJ
	aC = jK
	jM = dD + 1
c8:
	dG = dF + dE
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(dG-60))))
	if jN&1 != 0 {
		goto c9
	}
	dH = 0
	aD = aC + dE
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(aD-60))))
	if jO&1 != 0 {
		w = dH
		goto t
	}
	qh = *(*int32)(unsafe.Add(a, uint32(dG-56)))
	jP = base.I32_extend16_s(jN)
	if jP < 0 {
		goto da
	}
	dI = jP >> 5
db:
	qi = *(*int32)(unsafe.Add(a, uint32(aD-56)))
	dJ = base.I32_extend16_s(jO)
	if dJ < 0 {
		goto dc
	}
	jQ = dJ >> 5
dd:
	if dI != jQ {
		w = dH
		goto t
	}
	qj = *(*int32)(unsafe.Add(a, uint32(aD-48)))
	if dJ&2 != 0 {
		goto de
	}
	jR = qj
df:
	qk = Fn26726(m, dG+-64, jR, dI)
	a = m.M
	if qk == 0 {
		w = dH
		goto t
	}
dg:
	jS = -64
	dK = 1
	jT = jM - dK
	if dK < jT {
		dF = dF + jS
		aC = aC + jS
		jM = jT
		goto c8
	}
	w = dK
t:
	jU = w
dh:
	if jU == 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jW = *(*int32)(unsafe.Add(a, uint32(c)+156))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jX = 1
	if jV == jW {
		x = jX
		goto u
	}
	if dL <= 0 {
		x = jX
		goto u
	}
	dM = dL << 6
	dN = jV
	aE = jW
	jY = dL + 1
di:
	dO = dN + dM
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(dO-60))))
	if jZ&1 != 0 {
		goto dj
	}
	dP = 0
	aF = aE + dM
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(aF-60))))
	if j0&1 != 0 {
		x = dP
		goto u
	}
	qm = *(*int32)(unsafe.Add(a, uint32(dO-56)))
	j1 = base.I32_extend16_s(jZ)
	if j1 < 0 {
		goto dk
	}
	dQ = j1 >> 5
dl:
	qn = *(*int32)(unsafe.Add(a, uint32(aF-56)))
	dR = base.I32_extend16_s(j0)
	if dR < 0 {
		goto dm
	}
	j2 = dR >> 5
dn:
	if dQ != j2 {
		x = dP
		goto u
	}
	qo = *(*int32)(unsafe.Add(a, uint32(aF-48)))
	if dR&2 != 0 {
		goto do
	}
	j3 = qo
dp:
	qp = Fn26726(m, dO+-64, j3, dQ)
	a = m.M
	if qp == 0 {
		x = dP
		goto u
	}
dq:
	j4 = -64
	dS = 1
	j5 = jY - dS
	if dS < j5 {
		dN = dN + j4
		aE = aE + j4
		jY = j5
		goto di
	}
	x = dS
u:
	j6 = x
dr:
	if j6 == 0 {
		goto a
	}
	j7 = 164
	dT = b + j7
	aG = c + j7
	j8 = 0
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(dT)+4)))
	if j9&1 != 0 {
		goto ds
	}
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+4)))
	if ka&1 != 0 {
		aH = j8
		goto N
	}
	qr = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	kb = base.I32_extend16_s(j9)
	if kb < 0 {
		goto dt
	}
	dU = kb >> 5
du:
	qs = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	dV = base.I32_extend16_s(ka)
	if dV < 0 {
		goto dv
	}
	kc = dV >> 5
dw:
	if dU != kc {
		aH = j8
		goto N
	}
	qt = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if dV&2 != 0 {
		goto dx
	}
	kd = qt
dy:
	qu = Fn26726(m, dT, kd, dU)
	a = m.M
	aH = base.B2i32(qu != 0)
N:
	if aH&1 == 0 {
		goto a
	}
	ke = *(*int32)(unsafe.Add(a, uint32(b)+228))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+228))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+232))
	kg = 1
	if ke == kf {
		y = kg
		goto v
	}
	if dW <= 0 {
		y = kg
		goto v
	}
	dX = dW << 6
	dY = ke
	aI = kf
	kh = dW + 1
dz:
	dZ = dY + dX
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(dZ-60))))
	if ki&1 != 0 {
		goto dA
	}
	d0 = 0
	aJ = aI + dX
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(aJ-60))))
	if kj&1 != 0 {
		y = d0
		goto v
	}
	qw = *(*int32)(unsafe.Add(a, uint32(dZ-56)))
	kk = base.I32_extend16_s(ki)
	if kk < 0 {
		goto dB
	}
	d1 = kk >> 5
dC:
	qx = *(*int32)(unsafe.Add(a, uint32(aJ-56)))
	d2 = base.I32_extend16_s(kj)
	if d2 < 0 {
		goto dD
	}
	kl = d2 >> 5
dE:
	if d1 != kl {
		y = d0
		goto v
	}
	qy = *(*int32)(unsafe.Add(a, uint32(aJ-48)))
	if d2&2 != 0 {
		goto dF
	}
	km = qy
dG:
	qz = Fn26726(m, dZ+-64, km, d1)
	a = m.M
	if qz == 0 {
		y = d0
		goto v
	}
dH:
	kn = -64
	d3 = 1
	ko = kh - d3
	if d3 < ko {
		dY = dY + kn
		aI = aI + kn
		kh = ko
		goto dz
	}
	y = d3
v:
	kp = y
dI:
	if kp == 0 {
		goto a
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)+236))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+236))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ks = 1
	if kq == kr {
		z = ks
		goto w
	}
	if d4 <= 0 {
		z = ks
		goto w
	}
	d5 = d4 << 6
	d6 = kq
	aK = kr
	kt = d4 + 1
dJ:
	d7 = d6 + d5
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(d7-60))))
	if ku&1 != 0 {
		goto dK
	}
	d8 = 0
	aL = aK + d5
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(aL-60))))
	if kv&1 != 0 {
		z = d8
		goto w
	}
	qB = *(*int32)(unsafe.Add(a, uint32(d7-56)))
	kw = base.I32_extend16_s(ku)
	if kw < 0 {
		goto dL
	}
	d9 = kw >> 5
dM:
	qC = *(*int32)(unsafe.Add(a, uint32(aL-56)))
	ea = base.I32_extend16_s(kv)
	if ea < 0 {
		goto dN
	}
	kx = ea >> 5
dO:
	if d9 != kx {
		z = d8
		goto w
	}
	qD = *(*int32)(unsafe.Add(a, uint32(aL-48)))
	if ea&2 != 0 {
		goto dP
	}
	ky = qD
dQ:
	qE = Fn26726(m, d7+-64, ky, d9)
	a = m.M
	if qE == 0 {
		z = d8
		goto w
	}
dR:
	kz = -64
	eb = 1
	kA = kt - eb
	if eb < kA {
		d6 = d6 + kz
		aK = aK + kz
		kt = kA
		goto dJ
	}
	z = eb
w:
	kB = z
dS:
	if kB == 0 {
		goto a
	}
	kC = *(*int32)(unsafe.Add(a, uint32(b)+244))
	kD = *(*int32)(unsafe.Add(a, uint32(c)+244))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	kE = 1
	if kC == kD {
		A = kE
		goto x
	}
	if ec <= 0 {
		A = kE
		goto x
	}
	ed = ec << 6
	ee = kC
	aM = kD
	kF = ec + 1
dT:
	ef = ee + ed
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(ef-60))))
	if kG&1 != 0 {
		goto dU
	}
	eg = 0
	aN = aM + ed
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(aN-60))))
	if kH&1 != 0 {
		A = eg
		goto x
	}
	qG = *(*int32)(unsafe.Add(a, uint32(ef-56)))
	kI = base.I32_extend16_s(kG)
	if kI < 0 {
		goto dV
	}
	eh = kI >> 5
dW:
	qH = *(*int32)(unsafe.Add(a, uint32(aN-56)))
	ei = base.I32_extend16_s(kH)
	if ei < 0 {
		goto dX
	}
	kJ = ei >> 5
dY:
	if eh != kJ {
		A = eg
		goto x
	}
	qI = *(*int32)(unsafe.Add(a, uint32(aN-48)))
	if ei&2 != 0 {
		goto dZ
	}
	kK = qI
d0:
	qJ = Fn26726(m, ef+-64, kK, eh)
	a = m.M
	if qJ == 0 {
		A = eg
		goto x
	}
d1:
	kL = -64
	ej = 1
	kM = kF - ej
	if ej < kM {
		ee = ee + kL
		aM = aM + kL
		kF = kM
		goto dT
	}
	A = ej
x:
	kN = A
d2:
	if kN == 0 {
		goto a
	}
	kO = *(*int32)(unsafe.Add(a, uint32(b)+252))
	kP = *(*int32)(unsafe.Add(a, uint32(c)+252))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+256))
	kQ = 1
	if kO == kP {
		B = kQ
		goto y
	}
	if ek <= 0 {
		B = kQ
		goto y
	}
	el = ek << 6
	em = kO
	aO = kP
	kR = ek + 1
d3:
	en = em + el
	kS = int32(*(*uint16)(unsafe.Add(a, uint32(en-60))))
	if kS&1 != 0 {
		goto d4
	}
	eo = 0
	aP = aO + el
	kT = int32(*(*uint16)(unsafe.Add(a, uint32(aP-60))))
	if kT&1 != 0 {
		B = eo
		goto y
	}
	qL = *(*int32)(unsafe.Add(a, uint32(en-56)))
	kU = base.I32_extend16_s(kS)
	if kU < 0 {
		goto d5
	}
	ep = kU >> 5
d6:
	qM = *(*int32)(unsafe.Add(a, uint32(aP-56)))
	eq = base.I32_extend16_s(kT)
	if eq < 0 {
		goto d7
	}
	kV = eq >> 5
d8:
	if ep != kV {
		B = eo
		goto y
	}
	qN = *(*int32)(unsafe.Add(a, uint32(aP-48)))
	if eq&2 != 0 {
		goto d9
	}
	kW = qN
ea:
	qO = Fn26726(m, en+-64, kW, ep)
	a = m.M
	if qO == 0 {
		B = eo
		goto y
	}
eb:
	kX = -64
	er = 1
	kY = kR - er
	if er < kY {
		em = em + kX
		aO = aO + kX
		kR = kY
		goto d3
	}
	B = er
y:
	kZ = B
ec:
	if kZ == 0 {
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	es = *(*int32)(unsafe.Add(a, uint32(b)+264))
	k2 = 1
	if k0 == k1 {
		C = k2
		goto z
	}
	if es <= 0 {
		C = k2
		goto z
	}
	et = es << 6
	eu = k0
	aQ = k1
	k3 = es + 1
ed:
	ev = eu + et
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(ev-60))))
	if k4&1 != 0 {
		goto ee
	}
	ew = 0
	aR = aQ + et
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(aR-60))))
	if k5&1 != 0 {
		C = ew
		goto z
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(ev-56)))
	k6 = base.I32_extend16_s(k4)
	if k6 < 0 {
		goto ef
	}
	ex = k6 >> 5
eg:
	qR = *(*int32)(unsafe.Add(a, uint32(aR-56)))
	ey = base.I32_extend16_s(k5)
	if ey < 0 {
		goto eh
	}
	k7 = ey >> 5
ei:
	if ex != k7 {
		C = ew
		goto z
	}
	qS = *(*int32)(unsafe.Add(a, uint32(aR-48)))
	if ey&2 != 0 {
		goto ej
	}
	k8 = qS
ek:
	qT = Fn26726(m, ev+-64, k8, ex)
	a = m.M
	if qT == 0 {
		C = ew
		goto z
	}
el:
	k9 = -64
	ez = 1
	la = k3 - ez
	if ez < la {
		eu = eu + k9
		aQ = aQ + k9
		k3 = la
		goto ed
	}
	C = ez
z:
	lb = C
em:
	if lb == 0 {
		goto a
	}
	lc = *(*int32)(unsafe.Add(a, uint32(b)+268))
	ld = *(*int32)(unsafe.Add(a, uint32(c)+268))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+272))
	le = 1
	if lc == ld {
		D = le
		goto A
	}
	if eA <= 0 {
		D = le
		goto A
	}
	eB = eA << 6
	eC = lc
	aS = ld
	lf = eA + 1
en:
	eD = eC + eB
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(eD-60))))
	if lg&1 != 0 {
		goto eo
	}
	eE = 0
	aT = aS + eB
	lh = int32(*(*uint16)(unsafe.Add(a, uint32(aT-60))))
	if lh&1 != 0 {
		D = eE
		goto A
	}
	qV = *(*int32)(unsafe.Add(a, uint32(eD-56)))
	li = base.I32_extend16_s(lg)
	if li < 0 {
		goto ep
	}
	eF = li >> 5
eq:
	qW = *(*int32)(unsafe.Add(a, uint32(aT-56)))
	eG = base.I32_extend16_s(lh)
	if eG < 0 {
		goto er
	}
	lj = eG >> 5
es:
	if eF != lj {
		D = eE
		goto A
	}
	qX = *(*int32)(unsafe.Add(a, uint32(aT-48)))
	if eG&2 != 0 {
		goto et
	}
	lk = qX
eu:
	qY = Fn26726(m, eD+-64, lk, eF)
	a = m.M
	if qY == 0 {
		D = eE
		goto A
	}
ev:
	ll = -64
	eH = 1
	lm = lf - eH
	if eH < lm {
		eC = eC + ll
		aS = aS + ll
		lf = lm
		goto en
	}
	D = eH
A:
	ln = D
ew:
	if ln == 0 {
		goto a
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b)+276))
	lp = *(*int32)(unsafe.Add(a, uint32(c)+276))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+280))
	lq = 1
	if lo == lp {
		E = lq
		goto B
	}
	if eI <= 0 {
		E = lq
		goto B
	}
	eJ = eI << 6
	eK = lo
	aU = lp
	lr = eI + 1
ex:
	eL = eK + eJ
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(eL-60))))
	if ls&1 != 0 {
		goto ey
	}
	eM = 0
	aV = aU + eJ
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(aV-60))))
	if lt&1 != 0 {
		E = eM
		goto B
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(eL-56)))
	lu = base.I32_extend16_s(ls)
	if lu < 0 {
		goto ez
	}
	eN = lu >> 5
eA:
	q1 = *(*int32)(unsafe.Add(a, uint32(aV-56)))
	eO = base.I32_extend16_s(lt)
	if eO < 0 {
		goto eB
	}
	lv = eO >> 5
eC:
	if eN != lv {
		E = eM
		goto B
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(aV-48)))
	if eO&2 != 0 {
		goto eD
	}
	lw = q2
eE:
	q3 = Fn26726(m, eL+-64, lw, eN)
	a = m.M
	if q3 == 0 {
		E = eM
		goto B
	}
eF:
	lx = -64
	eP = 1
	ly = lr - eP
	if eP < ly {
		eK = eK + lx
		aU = aU + lx
		lr = ly
		goto ex
	}
	E = eP
B:
	lz = E
eG:
	if lz == 0 {
		goto a
	}
	lA = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lB = *(*int32)(unsafe.Add(a, uint32(c)+284))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	lC = 1
	if lA == lB {
		F = lC
		goto C
	}
	if eQ <= 0 {
		F = lC
		goto C
	}
	eR = eQ << 6
	eS = lA
	aW = lB
	lD = eQ + 1
eH:
	eT = eS + eR
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(eT-60))))
	if lE&1 != 0 {
		goto eI
	}
	eU = 0
	aX = aW + eR
	lF = int32(*(*uint16)(unsafe.Add(a, uint32(aX-60))))
	if lF&1 != 0 {
		F = eU
		goto C
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(eT-56)))
	lG = base.I32_extend16_s(lE)
	if lG < 0 {
		goto eJ
	}
	eV = lG >> 5
eK:
	q6 = *(*int32)(unsafe.Add(a, uint32(aX-56)))
	eW = base.I32_extend16_s(lF)
	if eW < 0 {
		goto eL
	}
	lH = eW >> 5
eM:
	if eV != lH {
		F = eU
		goto C
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(aX-48)))
	if eW&2 != 0 {
		goto eN
	}
	lI = q7
eO:
	q8 = Fn26726(m, eT+-64, lI, eV)
	a = m.M
	if q8 == 0 {
		F = eU
		goto C
	}
eP:
	lJ = -64
	eX = 1
	lK = lD - eX
	if eX < lK {
		eS = eS + lJ
		aW = aW + lJ
		lD = lK
		goto eH
	}
	F = eX
C:
	lL = F
eQ:
	if lL == 0 {
		goto a
	}
	lM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	lN = *(*int32)(unsafe.Add(a, uint32(c)+292))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+296))
	lO = 1
	if lM == lN {
		G = lO
		goto D
	}
	if eY <= 0 {
		G = lO
		goto D
	}
	eZ = eY << 6
	e0 = lM
	aY = lN
	lP = eY + 1
eR:
	e1 = e0 + eZ
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(e1-60))))
	if lQ&1 != 0 {
		goto eS
	}
	e2 = 0
	aZ = aY + eZ
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(aZ-60))))
	if lR&1 != 0 {
		G = e2
		goto D
	}
	ra = *(*int32)(unsafe.Add(a, uint32(e1-56)))
	lS = base.I32_extend16_s(lQ)
	if lS < 0 {
		goto eT
	}
	e3 = lS >> 5
eU:
	rb = *(*int32)(unsafe.Add(a, uint32(aZ-56)))
	e4 = base.I32_extend16_s(lR)
	if e4 < 0 {
		goto eV
	}
	lT = e4 >> 5
eW:
	if e3 != lT {
		G = e2
		goto D
	}
	rc = *(*int32)(unsafe.Add(a, uint32(aZ-48)))
	if e4&2 != 0 {
		goto eX
	}
	lU = rc
eY:
	rd = Fn26726(m, e1+-64, lU, e3)
	a = m.M
	if rd == 0 {
		G = e2
		goto D
	}
eZ:
	lV = -64
	e5 = 1
	lW = lP - e5
	if e5 < lW {
		e0 = e0 + lV
		aY = aY + lV
		lP = lW
		goto eR
	}
	G = e5
D:
	lX = G
e0:
	if lX == 0 {
		goto a
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b)+444))
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+444))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	l2 = 1
	if lY == lZ {
		H = l2
		goto E
	}
	if e6 <= 0 {
		H = l2
		goto E
	}
	e7 = e6 << 6
	e8 = lY
	a0 = lZ
	l3 = e6 + 1
e1:
	e9 = e8 + e7
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(e9-60))))
	if l4&1 != 0 {
		goto e2
	}
	fa = 0
	a1 = a0 + e7
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(a1-60))))
	if l5&1 != 0 {
		H = fa
		goto E
	}
	rf = *(*int32)(unsafe.Add(a, uint32(e9-56)))
	l6 = base.I32_extend16_s(l4)
	if l6 < 0 {
		goto e3
	}
	fb = l6 >> 5
e4:
	rg = *(*int32)(unsafe.Add(a, uint32(a1-56)))
	fc = base.I32_extend16_s(l5)
	if fc < 0 {
		goto e5
	}
	l7 = fc >> 5
e6:
	if fb != l7 {
		H = fa
		goto E
	}
	rh = *(*int32)(unsafe.Add(a, uint32(a1-48)))
	if fc&2 != 0 {
		goto e7
	}
	l8 = rh
e8:
	ri = Fn26726(m, e9+-64, l8, fb)
	a = m.M
	if ri == 0 {
		H = fa
		goto E
	}
e9:
	l9 = -64
	fd = 1
	ma = l3 - fd
	if fd < ma {
		e8 = e8 + l9
		a0 = a0 + l9
		l3 = ma
		goto e1
	}
	H = fd
E:
	mb = H
fa:
	if mb == 0 {
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b)+452))
	md = *(*int32)(unsafe.Add(a, uint32(c)+452))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+456))
	me = 1
	if mc == md {
		I = me
		goto F
	}
	if fe <= 0 {
		I = me
		goto F
	}
	ff = fe << 6
	fg = mc
	a2 = md
	mf = fe + 1
fb:
	fh = fg + ff
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(fh-60))))
	if mg&1 != 0 {
		goto fc
	}
	fi = 0
	a3 = a2 + ff
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(a3-60))))
	if mh&1 != 0 {
		I = fi
		goto F
	}
	rk = *(*int32)(unsafe.Add(a, uint32(fh-56)))
	mi = base.I32_extend16_s(mg)
	if mi < 0 {
		goto fd
	}
	fj = mi >> 5
fe:
	rl = *(*int32)(unsafe.Add(a, uint32(a3-56)))
	fk = base.I32_extend16_s(mh)
	if fk < 0 {
		goto ff
	}
	mj = fk >> 5
fg:
	if fj != mj {
		I = fi
		goto F
	}
	rm = *(*int32)(unsafe.Add(a, uint32(a3-48)))
	if fk&2 != 0 {
		goto fh
	}
	mk = rm
fi:
	rn = Fn26726(m, fh+-64, mk, fj)
	a = m.M
	if rn == 0 {
		I = fi
		goto F
	}
fj:
	ml = -64
	fl = 1
	mm = mf - fl
	if fl < mm {
		fg = fg + ml
		a2 = a2 + ml
		mf = mm
		goto fb
	}
	I = fl
F:
	mn = I
fk:
	if mn == 0 {
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(b)+460))
	mp = *(*int32)(unsafe.Add(a, uint32(c)+460))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+464))
	mq = 1
	if mo == mp {
		J = mq
		goto G
	}
	if fm <= 0 {
		J = mq
		goto G
	}
	fn = fm << 6
	fo = mo
	a4 = mp
	mr = fm + 1
fl:
	fp = fo + fn
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(fp-60))))
	if ms&1 != 0 {
		goto fm
	}
	fq = 0
	a5 = a4 + fn
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(a5-60))))
	if mt&1 != 0 {
		J = fq
		goto G
	}
	rp = *(*int32)(unsafe.Add(a, uint32(fp-56)))
	mu = base.I32_extend16_s(ms)
	if mu < 0 {
		goto fn
	}
	fr = mu >> 5
fo:
	rq = *(*int32)(unsafe.Add(a, uint32(a5-56)))
	fs = base.I32_extend16_s(mt)
	if fs < 0 {
		goto fp
	}
	mv = fs >> 5
fq:
	if fr != mv {
		J = fq
		goto G
	}
	rr = *(*int32)(unsafe.Add(a, uint32(a5-48)))
	if fs&2 != 0 {
		goto fr
	}
	mw = rr
fs:
	rs = Fn26726(m, fp+-64, mw, fr)
	a = m.M
	if rs == 0 {
		J = fq
		goto G
	}
ft:
	mx = -64
	ft = 1
	my = mr - ft
	if ft < my {
		fo = fo + mx
		a4 = a4 + mx
		mr = my
		goto fl
	}
	J = ft
G:
	mz = J
fu:
	if mz == 0 {
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(b)+468))
	mB = *(*int32)(unsafe.Add(a, uint32(c)+468))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+472))
	mC = 1
	if mA == mB {
		K = mC
		goto H
	}
	if fu <= 0 {
		K = mC
		goto H
	}
	fv = fu << 6
	fw = mA
	a6 = mB
	mD = fu + 1
fv:
	fx = fw + fv
	mE = int32(*(*uint16)(unsafe.Add(a, uint32(fx-60))))
	if mE&1 != 0 {
		goto fw
	}
	fy = 0
	a7 = a6 + fv
	mF = int32(*(*uint16)(unsafe.Add(a, uint32(a7-60))))
	if mF&1 != 0 {
		K = fy
		goto H
	}
	ru = *(*int32)(unsafe.Add(a, uint32(fx-56)))
	mG = base.I32_extend16_s(mE)
	if mG < 0 {
		goto fx
	}
	fz = mG >> 5
fy:
	rv = *(*int32)(unsafe.Add(a, uint32(a7-56)))
	fA = base.I32_extend16_s(mF)
	if fA < 0 {
		goto fz
	}
	mH = fA >> 5
fA:
	if fz != mH {
		K = fy
		goto H
	}
	rw = *(*int32)(unsafe.Add(a, uint32(a7-48)))
	if fA&2 != 0 {
		goto fB
	}
	mI = rw
fC:
	rx = Fn26726(m, fx+-64, mI, fz)
	a = m.M
	if rx == 0 {
		K = fy
		goto H
	}
fD:
	mJ = -64
	fB = 1
	mK = mD - fB
	if fB < mK {
		fw = fw + mJ
		a6 = a6 + mJ
		mD = mK
		goto fv
	}
	K = fB
H:
	mL = K
fE:
	if mL == 0 {
		goto a
	}
	mM = *(*int32)(unsafe.Add(a, uint32(b)+476))
	mN = *(*int32)(unsafe.Add(a, uint32(c)+476))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+480))
	mO = 1
	if mM == mN {
		L = mO
		goto I
	}
	if fC <= 0 {
		L = mO
		goto I
	}
	fD = fC << 6
	fE = mM
	a8 = mN
	mP = fC + 1
fF:
	fF = fE + fD
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(fF-60))))
	if mQ&1 != 0 {
		goto fG
	}
	fG = 0
	a9 = a8 + fD
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(a9-60))))
	if mR&1 != 0 {
		L = fG
		goto I
	}
	rz = *(*int32)(unsafe.Add(a, uint32(fF-56)))
	mS = base.I32_extend16_s(mQ)
	if mS < 0 {
		goto fH
	}
	fH = mS >> 5
fI:
	rA = *(*int32)(unsafe.Add(a, uint32(a9-56)))
	fI = base.I32_extend16_s(mR)
	if fI < 0 {
		goto fJ
	}
	mT = fI >> 5
fK:
	if fH != mT {
		L = fG
		goto I
	}
	rB = *(*int32)(unsafe.Add(a, uint32(a9-48)))
	if fI&2 != 0 {
		goto fL
	}
	mU = rB
fM:
	rC = Fn26726(m, fF+-64, mU, fH)
	a = m.M
	if rC == 0 {
		L = fG
		goto I
	}
fN:
	mV = -64
	fJ = 1
	mW = mP - fJ
	if fJ < mW {
		fE = fE + mV
		a8 = a8 + mV
		mP = mW
		goto fF
	}
	L = fJ
I:
	mX = L
fO:
	if mX == 0 {
		goto a
	}
	mY = *(*int32)(unsafe.Add(a, uint32(b)+484))
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+484))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+480))
	m0 = 1
	if mY == mZ {
		N = m0
		goto J
	}
	if fK <= 0 {
		N = m0
		goto J
	}
	fL = fK << 6
	fM = mY
	ba = mZ
	m1 = fK + 1
fP:
	fN = fM + fL
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(fN-60))))
	if m2&1 != 0 {
		goto fQ
	}
	fO = 0
	bb = ba + fL
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(bb-60))))
	if m3&1 != 0 {
		N = fO
		goto J
	}
	rE = *(*int32)(unsafe.Add(a, uint32(fN-56)))
	m4 = base.I32_extend16_s(m2)
	if m4 < 0 {
		goto fR
	}
	fP = m4 >> 5
fS:
	rF = *(*int32)(unsafe.Add(a, uint32(bb-56)))
	fQ = base.I32_extend16_s(m3)
	if fQ < 0 {
		goto fT
	}
	m5 = fQ >> 5
fU:
	if fP != m5 {
		N = fO
		goto J
	}
	rG = *(*int32)(unsafe.Add(a, uint32(bb-48)))
	if fQ&2 != 0 {
		goto fV
	}
	m6 = rG
fW:
	rH = Fn26726(m, fN+-64, m6, fP)
	a = m.M
	if rH == 0 {
		N = fO
		goto J
	}
fX:
	m7 = -64
	fR = 1
	m8 = m1 - fR
	if fR < m8 {
		fM = fM + m7
		ba = ba + m7
		m1 = m8
		goto fP
	}
	N = fR
J:
	m9 = N
fY:
	if m9 == 0 {
		goto a
	}
	na = *(*int32)(unsafe.Add(a, uint32(c)+300))
	rI = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if rI == 0 {
		goto fZ
	}
	if na == 0 {
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, uint32(b)+308))
	rO = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if nj != rO {
		goto a
	}
	rP = *(*int32)(unsafe.Add(a, uint32(b)+312))
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+312))
	if rP != rQ {
		goto a
	}
	if nj <= 0 {
		P = bj
		goto M
	}
	bc = 0
	fU = 1
f0:
	rR = *(*int32)(unsafe.Add(a, uint32(b)+300))
	nk = *(*int32)(unsafe.Add(a, uint32(rR+bc)))
	rS = *(*int32)(unsafe.Add(a, uint32(c)+300))
	nl = *(*int32)(unsafe.Add(a, uint32(rS+bc)))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+312))
	nm = 1
	if nk == nl {
		O = nm
		goto K
	}
	if fV <= 0 {
		O = nm
		goto K
	}
	fW = fV << 6
	fX = nk
	bd = nl
	nn = fV + 1
f1:
	fY = fX + fW
	no = int32(*(*uint16)(unsafe.Add(a, uint32(fY-60))))
	if no&1 != 0 {
		goto f2
	}
	fZ = 0
	be = bd + fW
	np = int32(*(*uint16)(unsafe.Add(a, uint32(be-60))))
	if np&1 != 0 {
		O = fZ
		goto K
	}
	rU = *(*int32)(unsafe.Add(a, uint32(fY-56)))
	nq = base.I32_extend16_s(no)
	if nq < 0 {
		goto f3
	}
	f0 = nq >> 5
f4:
	rV = *(*int32)(unsafe.Add(a, uint32(be-56)))
	f1 = base.I32_extend16_s(np)
	if f1 < 0 {
		goto f5
	}
	nr = f1 >> 5
f6:
	if f0 != nr {
		O = fZ
		goto K
	}
	rW = *(*int32)(unsafe.Add(a, uint32(be-48)))
	if f1&2 != 0 {
		goto f7
	}
	ns = rW
f8:
	rX = Fn26726(m, fY+-64, ns, f0)
	a = m.M
	if rX == 0 {
		O = fZ
		goto K
	}
f9:
	nt = -64
	f2 = 1
	nu = nn - f2
	if f2 < nu {
		fX = fX + nt
		bd = bd + nt
		nn = nu
		goto f1
	}
	O = f2
K:
	bf = O
ga:
	if bf == 0 {
		P = bf
		goto M
	}
	rY = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if fU < rY {
		bc = bc + 4
		fU = fU + 1
		goto f0
	}
	P = bf
M:
	nv = P
gb:
	if nv == 0 {
		goto gc
	}
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+352)))
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+352)))
	if rZ != r0 {
		Q = 0
		goto L
	}
	r7 = *(*float64)(unsafe.Add(a, uint32(l0)+328))
	r8 = *(*float64)(unsafe.Add(a, uint32(l1)+328))
	Q = base.F64_eq(r7, r8)
L:
	return Q
Q:
	return 0
R:
	return 0
S:
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+96)))
	if ny&1 != 0 {
		goto ab
	}
	return 0
T:
	bh = nz
	goto U
V:
	f6 = nA
	goto W
X:
	f8 = l1 + 98
	goto Y
Z:
	f9 = l0 + 98
	goto aa
ac:
	return 0
ad:
	return 0
a:
	nv = 0
	goto gb
af:
	oO = int32(*(*uint16)(unsafe.Add(a, uint32(S+bk-60))))
	if oO&1 != 0 {
		goto am
	}
	gp = 0
	goto an
ag:
	bo = oP
	goto ah
ai:
	gk = oQ
	goto aj
ak:
	gl = T - 58
	goto al
ap:
	oT = int32(*(*uint16)(unsafe.Add(a, uint32(U+bs-60))))
	if oT&1 != 0 {
		goto aw
	}
	gB = 0
	goto ax
aq:
	bw = oU
	goto ar
as:
	gx = oV
	goto at
au:
	gy = V - 58
	goto av
az:
	oY = int32(*(*uint16)(unsafe.Add(a, uint32(W+bA-60))))
	if oY&1 != 0 {
		goto aG
	}
	gN = 0
	goto aH
aA:
	bE = oZ
	goto aB
aC:
	gJ = o0
	goto aD
aE:
	gK = X - 58
	goto aF
aJ:
	o3 = int32(*(*uint16)(unsafe.Add(a, uint32(Y+bI-60))))
	if o3&1 != 0 {
		goto aQ
	}
	gZ = 0
	goto aR
aK:
	bM = o4
	goto aL
aM:
	gV = o5
	goto aN
aO:
	gW = Z - 58
	goto aP
aT:
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(aa+bQ-60))))
	if o8&1 != 0 {
		goto a0
	}
	hb = 0
	goto a1
aU:
	bU = o9
	goto aV
aW:
	g7 = pa
	goto aX
aY:
	g8 = ab - 58
	goto aZ
a3:
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(ac+bY-60))))
	if pd&1 != 0 {
		goto ba
	}
	hn = 0
	goto bb
a4:
	b2 = pe
	goto a5
a6:
	hj = pf
	goto a7
a8:
	hk = ad - 58
	goto a9
bd:
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(ae+b6-60))))
	if pi&1 != 0 {
		goto bk
	}
	hz = 0
	goto bl
be:
	ca = pj
	goto bf
bg:
	hv = pk
	goto bh
bi:
	hw = af - 58
	goto bj
bn:
	pn = int32(*(*uint16)(unsafe.Add(a, uint32(ag+ce-60))))
	if pn&1 != 0 {
		goto bu
	}
	hL = 0
	goto bv
bo:
	ci = po
	goto bp
bq:
	hH = pp
	goto br
bs:
	hI = ah - 58
	goto bt
bx:
	ps = int32(*(*uint16)(unsafe.Add(a, uint32(ai+cm-60))))
	if ps&1 != 0 {
		goto bE
	}
	hX = 0
	goto bF
by:
	cq = pt
	goto bz
bA:
	hT = pu
	goto bB
bC:
	hU = aj - 58
	goto bD
bH:
	px = int32(*(*uint16)(unsafe.Add(a, uint32(ak+cu-60))))
	if px&1 != 0 {
		goto bO
	}
	h9 = 0
	goto bP
bI:
	cy = py
	goto bJ
bK:
	h5 = pz
	goto bL
bM:
	h6 = al - 58
	goto bN
bR:
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(am+cC-60))))
	if pC&1 != 0 {
		goto bY
	}
	im = 0
	goto bZ
bS:
	cG = pD
	goto bT
bU:
	ii = pE
	goto bV
bW:
	ij = an - 58
	goto bX
b1:
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(ao+cK-60))))
	if pH&1 != 0 {
		goto b8
	}
	iy = 0
	goto b9
b2:
	cO = pI
	goto b3
b4:
	iu = pJ
	goto b5
b6:
	iv = ap - 58
	goto b7
cb:
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(aq+cS-60))))
	if pM&1 != 0 {
		goto ci
	}
	iK = 0
	goto cj
cc:
	cW = pN
	goto cd
ce:
	iG = pO
	goto cf
cg:
	iH = ar - 58
	goto ch
cl:
	pR = int32(*(*uint16)(unsafe.Add(a, uint32(as+c0-60))))
	if pR&1 != 0 {
		goto cs
	}
	iW = 0
	goto ct
cm:
	c4 = pS
	goto cn
co:
	iS = pT
	goto cp
cq:
	iT = at - 58
	goto cr
cv:
	pW = int32(*(*uint16)(unsafe.Add(a, uint32(au+c8-60))))
	if pW&1 != 0 {
		goto cC
	}
	i8 = 0
	goto cD
cw:
	dc = pX
	goto cx
cy:
	i4 = pY
	goto cz
cA:
	i5 = av - 58
	goto cB
cF:
	p1 = int32(*(*uint16)(unsafe.Add(a, uint32(aw+dg-60))))
	if p1&1 != 0 {
		goto cM
	}
	jk = 0
	goto cN
cG:
	dk = p2
	goto cH
cI:
	jg = p3
	goto cJ
cK:
	jh = ax - 58
	goto cL
cP:
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(ay+do-60))))
	if p6&1 != 0 {
		goto cW
	}
	jw = 0
	goto cX
cQ:
	ds = p7
	goto cR
cS:
	js = p8
	goto cT
cU:
	jt = az - 58
	goto cV
cZ:
	qb = int32(*(*uint16)(unsafe.Add(a, uint32(aA+dw-60))))
	if qb&1 != 0 {
		goto c6
	}
	jI = 0
	goto c7
c0:
	dA = qc
	goto c1
c2:
	jE = qd
	goto c3
c4:
	jF = aB - 58
	goto c5
c9:
	qg = int32(*(*uint16)(unsafe.Add(a, uint32(aC+dE-60))))
	if qg&1 != 0 {
		goto dg
	}
	jU = 0
	goto dh
da:
	dI = qh
	goto db
dc:
	jQ = qi
	goto dd
de:
	jR = aD - 58
	goto df
dj:
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(aE+dM-60))))
	if ql&1 != 0 {
		goto dq
	}
	j6 = 0
	goto dr
dk:
	dQ = qm
	goto dl
dm:
	j2 = qn
	goto dn
do:
	j3 = aF - 58
	goto dp
ds:
	qq = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+4)))
	aH = qq
	goto N
dt:
	dU = qr
	goto du
dv:
	kc = qs
	goto dw
dx:
	kd = c + 170
	goto dy
dA:
	qv = int32(*(*uint16)(unsafe.Add(a, uint32(aI+dX-60))))
	if qv&1 != 0 {
		goto dH
	}
	kp = 0
	goto dI
dB:
	d1 = qw
	goto dC
dD:
	kl = qx
	goto dE
dF:
	km = aJ - 58
	goto dG
dK:
	qA = int32(*(*uint16)(unsafe.Add(a, uint32(aK+d5-60))))
	if qA&1 != 0 {
		goto dR
	}
	kB = 0
	goto dS
dL:
	d9 = qB
	goto dM
dN:
	kx = qC
	goto dO
dP:
	ky = aL - 58
	goto dQ
dU:
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(aM+ed-60))))
	if qF&1 != 0 {
		goto d1
	}
	kN = 0
	goto d2
dV:
	eh = qG
	goto dW
dX:
	kJ = qH
	goto dY
dZ:
	kK = aN - 58
	goto d0
d4:
	qK = int32(*(*uint16)(unsafe.Add(a, uint32(aO+el-60))))
	if qK&1 != 0 {
		goto eb
	}
	kZ = 0
	goto ec
d5:
	ep = qL
	goto d6
d7:
	kV = qM
	goto d8
d9:
	kW = aP - 58
	goto ea
ee:
	qP = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+et-60))))
	if qP&1 != 0 {
		goto el
	}
	lb = 0
	goto em
ef:
	ex = qQ
	goto eg
eh:
	k7 = qR
	goto ei
ej:
	k8 = aR - 58
	goto ek
eo:
	qU = int32(*(*uint16)(unsafe.Add(a, uint32(aS+eB-60))))
	if qU&1 != 0 {
		goto ev
	}
	ln = 0
	goto ew
ep:
	eF = qV
	goto eq
er:
	lj = qW
	goto es
et:
	lk = aT - 58
	goto eu
ey:
	qZ = int32(*(*uint16)(unsafe.Add(a, uint32(aU+eJ-60))))
	if qZ&1 != 0 {
		goto eF
	}
	lz = 0
	goto eG
ez:
	eN = q0
	goto eA
eB:
	lv = q1
	goto eC
eD:
	lw = aV - 58
	goto eE
eI:
	q4 = int32(*(*uint16)(unsafe.Add(a, uint32(aW+eR-60))))
	if q4&1 != 0 {
		goto eP
	}
	lL = 0
	goto eQ
eJ:
	eV = q5
	goto eK
eL:
	lH = q6
	goto eM
eN:
	lI = aX - 58
	goto eO
eS:
	q9 = int32(*(*uint16)(unsafe.Add(a, uint32(aY+eZ-60))))
	if q9&1 != 0 {
		goto eZ
	}
	lX = 0
	goto e0
eT:
	e3 = ra
	goto eU
eV:
	lT = rb
	goto eW
eX:
	lU = aZ - 58
	goto eY
e2:
	re = int32(*(*uint16)(unsafe.Add(a, uint32(a0+e7-60))))
	if re&1 != 0 {
		goto e9
	}
	mb = 0
	goto fa
e3:
	fb = rf
	goto e4
e5:
	l7 = rg
	goto e6
e7:
	l8 = a1 - 58
	goto e8
fc:
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(a2+ff-60))))
	if rj&1 != 0 {
		goto fj
	}
	mn = 0
	goto fk
fd:
	fj = rk
	goto fe
ff:
	mj = rl
	goto fg
fh:
	mk = a3 - 58
	goto fi
fm:
	ro = int32(*(*uint16)(unsafe.Add(a, uint32(a4+fn-60))))
	if ro&1 != 0 {
		goto ft
	}
	mz = 0
	goto fu
fn:
	fr = rp
	goto fo
fp:
	mv = rq
	goto fq
fr:
	mw = a5 - 58
	goto fs
fw:
	rt = int32(*(*uint16)(unsafe.Add(a, uint32(a6+fv-60))))
	if rt&1 != 0 {
		goto fD
	}
	mL = 0
	goto fE
fx:
	fz = ru
	goto fy
fz:
	mH = rv
	goto fA
fB:
	mI = a7 - 58
	goto fC
fG:
	ry = int32(*(*uint16)(unsafe.Add(a, uint32(a8+fD-60))))
	if ry&1 != 0 {
		goto fN
	}
	mX = 0
	goto fO
fH:
	fH = rz
	goto fI
fJ:
	mT = rA
	goto fK
fL:
	mU = a9 - 58
	goto fM
fQ:
	rD = int32(*(*uint16)(unsafe.Add(a, uint32(ba+fL-60))))
	if rD&1 != 0 {
		goto fX
	}
	m9 = 0
	goto fY
fR:
	fP = rE
	goto fS
fT:
	m5 = rF
	goto fU
fV:
	m6 = bb - 58
	goto fW
fZ:
	if na != 0 {
		goto a
	}
	nb = 316
	nc = b + nb
	nd = c + nb
	ne = 9357320
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(nd)+4)))
	switch rJ {
	case 0:
		fS = ne
		goto O
	case 1:
		goto gd
	case 2:
		goto ge
	default:
	}
gf:
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	if rN == 0 {
		P = bj
		goto M
	}
	goto a
P:
	rN = Fn28015(m, fS, fT)
	a = m.M
	goto gg
gh:
	fT = b + 335
	goto P
O:
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(nc)+4)))
	switch rL {
	case 0:
		fT = ne
		goto P
	case 1:
		goto gh
	case 2:
		goto gi
	default:
		goto gf
	}
gd:
	fS = c + 335
	goto O
ge:
	rK = *(*int32)(unsafe.Add(a, uint32(nd)+28))
	nf = *(*int32)(unsafe.Add(a, uint32(rK)+4))
	if nf != 0 {
		goto gj
	}
	ng = 9357320
gk:
	fS = ng
	goto O
gj:
	ng = nf
	goto gk
gi:
	rM = *(*int32)(unsafe.Add(a, uint32(nc)+28))
	nh = *(*int32)(unsafe.Add(a, uint32(rM)+4))
	if nh != 0 {
		goto gl
	}
	ni = 9357320
gm:
	fT = ni
	goto P
gl:
	ni = nh
	goto gm
f2:
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(bd+fW-60))))
	if rT&1 != 0 {
		goto f9
	}
	bf = 0
	goto ga
f3:
	f0 = rU
	goto f4
f5:
	nr = rV
	goto f6
f7:
	ns = be - 58
	goto f8
gc:
	return 0
}
func Fn25043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aH, bv, b, bw, bx, by, bz, bA, z, aI, bB, aJ, A, aK, ai, bC int32
	var bD, O, bE, aL, aj, bF, bG, B, P, aM, ak, aN, bH, aO, bI, bJ int32
	var aP, aQ, aR, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var C, aS, bX, aT, D, aU, al, bY, bZ, Q, b0, aV, am, b1, b2, E int32
	var R, aW, an, aX, b3, aY, b4, b5, aZ, a0, j, F, b6, b7, b8, b9 int32
	var ca, d, k, cb, S, cc, cd, ce, cf, cg, r, T, a1, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, e, l, cr, U, cs, ct, cu, cv, cw int32
	var s, V, a2, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, f, n, cH int32
	var W, cI, cJ, cK, cL, cM, t, X, a3, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, g, o, cX, Y, cY, cZ, c0, c1, c2, u, Z, a4, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, h, p, dd, aa, de, df, dg int32
	var dh, di, v, ab, a5, dj, dk, dl, dm, dn, G, ao, do, a6, H, a7 int32
	var ap, dp, dq, ac, dr, aq, ds, dt, I, ad, a8, ar, a9, du, ba, dv int32
	var dw, bb, as, ae, dx, dy, dz, dA, bc, i, w, dB, x, at, dC, bd int32
	var au, be, bf, dD, dE, dF, dG, dH, y, dI, bg, dJ, c, bh, J, dK int32
	var dL, dM, dN, av, dO, dP, dQ, dR, aw, dS, dT, dU, dV, dW, dX, bi int32
	var dY, dZ, ax, bj, d0, ay, bk, az, bl, d1, d2, d3, d4, aA, bm, bn int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, bo, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, af, en, eo, ep, eq, er, es, et, eu, ev, ew, K, q int32
	var aB, ex, bp, L, bq, aC, ey, ez, ag, eA, aD, eB, eC, N, ah, br int32
	var aE, bs, eD, bt, eE, eF, bu, aF int32
	var aG, eG int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ci, ck, cy, cA, cO, cQ, c4, c6, dk, dm, dY, d1, en, ep, er, et
	_ = ev
	aH = 0
	bv = m.G0
	b = bv - 544
	m.G0 = b
	bw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aH < bw {
		goto c
	}
	bx = Fn28015(m, l1, 8507225)
	a = m.M
	if bx != 0 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+44))
	m.T0[bz].(func(*base.Module, int32, int32, int32))(m, b+516, l2, l4)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	z = b + 516
	aI = 0
	bB = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bB <= aI {
		aQ = aI
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aJ != 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aL = 0
	aj = *(*int32)(unsafe.Add(a, uint32(bE+aL)))
	if aL <= aj {
		goto J
	}
	bG = *(*int32)(unsafe.Add(a, uint32(O)+12))
	B = O
	P = bG + aj&2147483647
d:
	*(*int32)(unsafe.Add(a, uint32(b+512))) = P
	aM = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if aM != 0 {
		goto K
	}
	bI = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+0)))
	aP = bJ
L:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aP
	aQ = 1
H:
	if aQ == 0 {
		goto c
	}
	aR = aH
M:
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+44))
	m.T0[bL].(func(*base.Module, int32, int32, int32))(m, b+488, l2, l4)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+424)) = uint16(bN)
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 24309316
	Fn26696(m, b+420)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+360)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 24309316
	Fn26696(m, b+356)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+296)) = uint16(bR)
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 24309316
	Fn26696(m, b+292)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+232)) = uint16(bT)
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 24309316
	Fn26696(m, b+228)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+168)) = uint16(bV)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 24309316
	Fn26696(m, b+164)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	C = b + 488
	aS = 0
	bX = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bX <= aS {
		a0 = aS
		goto N
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if aT != 0 {
		goto O
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aV = 0
	am = *(*int32)(unsafe.Add(a, uint32(b0+aV)))
	if aV <= am {
		goto P
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	E = Q
	R = b2 + am&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b+484))) = R
	aW = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aW != 0 {
		goto Q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+0)))
	aZ = b5
R:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aZ
	a0 = 1
N:
	if a0 != 0 {
		goto S
	}
T:
	ae = 0
	dx = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ae < dx {
		af = ae
		goto f
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if dy&1 == 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	af = ae
f:
	en = Fn26714(m, b+164)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = Fn26714(m, b+228)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = Fn26714(m, b+292)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = Fn26714(m, b+356)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = Fn26714(m, b+420)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if af == 0 {
		goto c
	}
	K = b + 516
	q = aR + 1
	aB = 0
	if q < aB {
		aF = aB
		goto o
	}
	ex = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if ex <= q {
		aF = aB
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if bp != 0 {
		goto W
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(eA+q<<2)))
	if 0 <= aD {
		goto X
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	N = ag
	ah = eC + aD&2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b+512))) = ah
	br = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if br != 0 {
		goto Y
	}
	eE = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+q<<2)))
	bu = eF
Z:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bu
	aF = 1
o:
	if aF != 0 {
		aR = q
		goto M
	}
c:
	m.G0 = b + 544
	return
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
a:
	return
I:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+0))))
	if !(ai < aK) {
		bD = *(*int32)(unsafe.Add(a, uint32(A)+12))
		B = A
		P = bD + ai - aK
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = A
	P = bC + ai
	goto d
J:
	bF = *(*int32)(unsafe.Add(a, uint32(O)+4))
	B = O
	P = bF + aj
	goto d
K:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aM+0))))
	aN = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if aN <= ak {
		goto aa
	}
	aO = ak
ab:
	aP = aO | 1610612736
	goto L
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(B)+28))
	aO = bH + (ak - aN)
	goto ab
O:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+20))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aT+0))))
	if !(al < aU) {
		bZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
		E = D
		R = bZ + al - aU
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = D
	R = bY + al
	goto e
P:
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	E = Q
	R = b1 + am
	goto e
Q:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(aW+0))))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if aX <= an {
		goto ac
	}
	aY = an
ad:
	aZ = aY | 1610612736
	goto R
ac:
	b3 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aY = b3 + (an - aX)
	goto ad
S:
	j = 1
ae:
	F = *(*int32)(unsafe.Add(a, uint32(b)+484))
	b6 = Fn28015(m, F, 8485724)
	a = m.M
	if b6 == 0 {
		goto af
	}
	cm = Fn28015(m, F, 8585351)
	a = m.M
	if cm == 0 {
		goto ag
	}
	cC = Fn28015(m, F, 8480856)
	a = m.M
	if cC == 0 {
		goto ah
	}
	cS = Fn28015(m, F, 8719294)
	a = m.M
	if cS == 0 {
		goto ai
	}
	c8 = Fn28015(m, F, 8528743)
	a = m.M
	if c8 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	db = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+44, l4)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = db
	h = b + 100
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dd = 8
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(dd)
	*(*int32)(unsafe.Add(a, uint32(h))) = 24309316
	aa = *(*int32)(unsafe.Add(a, uint32(b+540)))
	if aa == 0 {
		goto aj
	}
	if p < -1 {
		goto h
	}
	if 0&base.B2i32(p == -1) != 0 {
		goto h
	}
	if p == -1 {
		goto ak
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(aa+p<<1))))
	if df != 0 {
		goto h
	}
	v = p
	ab = 8
p:
	if v <= 1023 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	a5 = ab | -32
am:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v + 1
q:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dj
	dk = Fn26722(m, b+164, h)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = Fn26714(m, h)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
b:
	G = b + 488
	ao = 0
	if j < ao {
		as = ao
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if do <= j {
		as = ao
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a6 != 0 {
		goto an
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(dr+j<<2)))
	if 0 <= aq {
		goto ao
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	I = ac
	ad = dt + aq&2147483647
i:
	*(*int32)(unsafe.Add(a, uint32(b+484))) = ad
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if a8 != 0 {
		goto ap
	}
	dv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+j<<2)))
	bb = dw
aq:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bb
	as = 1
r:
	if as != 0 {
		j = j + 1
		goto ae
	}
	goto T
af:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	b9 = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+44, l4)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = b9
	d = b + 100
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cb = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cb)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	S = *(*int32)(unsafe.Add(a, uint32(b+540)))
	if S == 0 {
		goto ar
	}
	if k < -1 {
		goto j
	}
	if 0&base.B2i32(k == -1) != 0 {
		goto j
	}
	if k == -1 {
		goto as
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(S+k<<1))))
	if cd != 0 {
		goto j
	}
	r = k
	T = 8
s:
	if r <= 1023 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	a1 = T | -32
au:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r + 1
t:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ch
	ci = Fn26722(m, b+420, d)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn26714(m, d)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
ar:
	cc = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cc)
	goto t
as:
	if k != -1 {
		r = k
		T = 8
		goto s
	}
	cf = Fn26959(m, S)
	a = m.M
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	r = cf
	T = cg
	goto s
j:
	ce = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ce)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto t
at:
	a1 = T&31 | r<<5
	goto au
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(l2)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	cp = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+44, l4)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = cp
	e = b + 100
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cr = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cr)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	U = *(*int32)(unsafe.Add(a, uint32(b+540)))
	if U == 0 {
		goto av
	}
	if l < -1 {
		goto k
	}
	if 0&base.B2i32(l == -1) != 0 {
		goto k
	}
	if l == -1 {
		goto aw
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(U+l<<1))))
	if ct != 0 {
		goto k
	}
	s = l
	V = 8
u:
	if s <= 1023 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	a2 = V | -32
ay:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s + 1
v:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cx
	cy = Fn26722(m, b+356, e)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = Fn26714(m, e)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
av:
	cs = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cs)
	goto v
aw:
	if l != -1 {
		s = l
		V = 8
		goto u
	}
	cv = Fn26959(m, U)
	a = m.M
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	s = cv
	V = cw
	goto u
k:
	cu = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cu)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto v
ax:
	a2 = V&31 | s<<5
	goto ay
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(l2)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+44, l4)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = cF
	f = b + 100
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cH = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cH)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309316
	W = *(*int32)(unsafe.Add(a, uint32(b+540)))
	if W == 0 {
		goto az
	}
	if n < -1 {
		goto l
	}
	if 0&base.B2i32(n == -1) != 0 {
		goto l
	}
	if n == -1 {
		goto aA
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(W+n<<1))))
	if cJ != 0 {
		goto l
	}
	t = n
	X = 8
w:
	if t <= 1023 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	a3 = X | -32
aC:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t + 1
x:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
	cO = Fn26722(m, b+292, f)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = Fn26714(m, f)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
az:
	cI = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cI)
	goto x
aA:
	if n != -1 {
		t = n
		X = 8
		goto w
	}
	cL = Fn26959(m, W)
	a = m.M
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	t = cL
	X = cM
	goto w
l:
	cK = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cK)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto x
aB:
	a3 = X&31 | t<<5
	goto aC
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(l2)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	cV = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+44, l4)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = cV
	g = b + 100
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cX = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cX)
	*(*int32)(unsafe.Add(a, uint32(g))) = 24309316
	Y = *(*int32)(unsafe.Add(a, uint32(b+540)))
	if Y == 0 {
		goto aD
	}
	if o < -1 {
		goto m
	}
	if 0&base.B2i32(o == -1) != 0 {
		goto m
	}
	if o == -1 {
		goto aE
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(Y+o<<1))))
	if cZ != 0 {
		goto m
	}
	u = o
	Z = 8
y:
	if u <= 1023 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	a4 = Z | -32
aG:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u + 1
z:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c3
	c4 = Fn26722(m, b+228, g)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = Fn26714(m, g)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto b
aD:
	cY = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cY)
	goto z
aE:
	if o != -1 {
		u = o
		Z = 8
		goto y
	}
	c1 = Fn26959(m, Y)
	a = m.M
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	u = c1
	Z = c2
	goto y
m:
	c0 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(c0)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	goto z
aF:
	a4 = Z&31 | u<<5
	goto aG
aj:
	de = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(de)
	goto q
ak:
	if p != -1 {
		v = p
		ab = 8
		goto p
	}
	dh = Fn26959(m, aa)
	a = m.M
	di = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	v = dh
	ab = di
	goto p
h:
	dg = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(dg)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	goto q
al:
	a5 = ab&31 | v<<5
	goto am
an:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(a6+j<<1))))
	if !(ap < a7) {
		dq = *(*int32)(unsafe.Add(a, uint32(H)+12))
		I = H
		ad = dq + ap - a7
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = H
	ad = dp + ap
	goto i
ao:
	ds = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	I = ac
	ad = ds + aq
	goto i
ap:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(a8+j<<1))))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if a9 <= ar {
		goto aH
	}
	ba = ar
aI:
	bb = ba | 1610612736
	goto aq
aH:
	du = *(*int32)(unsafe.Add(a, uint32(I)+28))
	ba = du + (ar - a9)
	goto aI
A:
	bc = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == dB {
		goto aJ
	}
aK:
	y = Fn25472(m, 28)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if y != 0 {
		goto aL
	}
aM:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bg + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(dJ+bg<<2))) = y
	c = y
B:
	if c == 0 {
		goto aN
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+512))
	J = Fn28022(m, bh)
	a = m.M
	if J == 0 {
		goto aO
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn24939(m, dM)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	av = Fn25472(m, J+1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
	if av != 0 {
		goto aP
	}
aQ:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+512))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if dQ != 0 {
		goto C
	}
D:
	Fn25522(m, b+420, c+8, l4)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dW {
		goto n
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+360)))
	if dX&1 != 0 {
		goto n
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 53
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(bi)
	dY = Fn25470(m, b+44, b+356, l4)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 109
	*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(ax)
	bj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ax < bj {
		goto aR
	}
aS:
	Fn25459(m, b+44, b+100)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if d6 != 0 {
		goto aT
	}
aU:
	d9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < d9 {
		goto E
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eb
	eG = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eG
	Fn24834(m, c+12, b+8)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bo = 0
	ee = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if base.B2i32(ed == bo)^base.B2i32(ee != bo) != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
E:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if ef == 0 {
		goto n
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn25474(m, eg)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
n:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+296)))
	if ei&1 == 0 {
		goto aV
	}
aW:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	if ek&1 == 0 {
		goto aX
	}
aY:
	Fn25522(m, b+164, c+24, l4)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	af = 1
	goto f
U:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+360)))
	if dz&1 == 0 {
		goto A
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	if dA&1 == 0 {
		goto A
	}
	goto V
aJ:
	if w == 8 {
		goto aZ
	}
	x = w << 1
a0:
	if x <= 0 {
		c = bc
		goto B
	}
	at = Fn25472(m, x<<2)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if at == 0 {
		c = bc
		goto B
	}
	if w <= 0 {
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if w < bd {
		goto a1
	}
	au = bd
a2:
	if au < x {
		goto a3
	}
	be = x
a4:
	bf = be << 2
	if bf == 0 {
		goto F
	}
	dD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	base.MemoryCopy(m, at, dD, bf)
F:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if dE != 0 {
		goto a5
	}
a6:
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(dH)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = at
	goto aK
aZ:
	x = 32
	goto a0
a1:
	au = w
	goto a2
a3:
	be = au
	goto a4
a5:
	dF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn25474(m, dF)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto a6
aL:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(y)+20)) = aG
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = aG
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = aG
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	af = ae
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto D
aP:
	if J != 0 {
		goto a7
	}
a8:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(dR+J))) = uint8(aw)
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+512))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if base.B2i32(dS == aw)^base.B2i32(dU != aw) != 0 {
		goto D
	}
	goto C
aO:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn24939(m, dK)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto aQ
a7:
	base.MemoryCopy(m, av, bh, J)
	goto a8
aR:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ay = 0
	bk = bj
	az = d0
a9:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(ay+az))))
	if bl != 32 {
		goto ba
	}
	aA = bk
	bm = az
bb:
	bn = ay + 1
	if bn < aA {
		ay = bn
		bk = aA
		az = bm
		goto a9
	}
	goto aS
ba:
	d1 = Fn25467(m, b+100, bl, l4)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aA = d4
	bm = d3
	goto bb
aT:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn25474(m, d7)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto aU
aV:
	Fn25522(m, b+292, c+16, l4)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto aW
aX:
	Fn25522(m, b+228, c+20, l4)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto aY
W:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(L)+20))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(bp+q<<1))))
	if !(aC < bq) {
		ez = *(*int32)(unsafe.Add(a, uint32(L)+12))
		N = L
		ah = ez + aC - bq
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = L
	ah = ey + aC
	goto g
X:
	eB = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	N = ag
	ah = eB + aD
	goto g
Y:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(br+q<<1))))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+32))
	if bs <= aE {
		goto bc
	}
	bt = aE
bd:
	bu = bt | 1610612736
	goto Z
bc:
	eD = *(*int32)(unsafe.Add(a, uint32(N)+28))
	bt = eD + (aE - bs)
	goto bd
}
func Fn27390(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) {
	a := m.M
	var bx, b, by, be, bz, bf, bA, bg, bh, l, bB, bi, n, o, k, p int32
	var q, r, bj, bk, bl, bm, s, t, u, bC, v, w, c, bD, x, y int32
	var bE, z, A, bF, B, C, D, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, E, F, G, bW, H, I, d, bX, J int32
	var K, bY, L, N, bZ, O, P, Q, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, R, S, T, cg, U, V, e, ch int32
	var W, X, ci, Y, Z, cj, aa, ab, ac, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, ad, ae, af, cA, ag, ah, f int32
	var cB, ai, aj, cC, ak, al, cD, am, an, ao, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ap, aq, ar, cU, as, at int32
	var g, cV, au, av, cW, aw, ax, cX, ay, az, aA, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, aB, aC, aD, de, aE int32
	var aF, h, df, aG, aH, dg, aI, aJ, dh, aK, aL, aM, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, aN, aO, aP, dy int32
	var aQ, aR, i, dz, aS, aT, dA, aU, aV, dB, aW, aX, aY, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, aZ, a0, dS int32
	var a1, a2, j, dT, a3, a4, dU, a5, a6, dV, a7, a8, a9, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ba, ed int32
	var bb, ee, bc, ef, bd, eg, bn, eh, bo, ei, bp, ej, bq, br, ek, el int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, bs, eE, eF, eG, bt, eH, eI, eJ, bu, eK, eL, eM, bv, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5 int32
	var bw, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA int64
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int64
	var fR, fS, fT int64
	bx = m.G0
	b = bx - 288
	m.G0 = b
	by = *(*int32)(unsafe.Add(a, uint32(l4+44)))
	bw = 29
	be = by ^ base.I32_wrap_i64(int64(uint64(l3)>>(uint(bw)%64)))
	bz = *(*int32)(unsafe.Add(a, uint32(l4+36)))
	bf = bz ^ base.I32_wrap_i64(int64(uint64(l2)>>(uint(bw)%64)))
	bA = *(*int32)(unsafe.Add(a, uint32(l4+40)))
	bg = 3
	bh = bA ^ base.I32_wrap_i64(l3)<<(uint(bg)%32)
	l = l4 + 32
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	bi = bB ^ base.I32_wrap_i64(l2)<<(uint(bg)%32)
	n = l4 + 16
	o = l4 + 48
	k = l4 - -64
	p = l4 + 80
	q = l4 + 96
	r = l4 + 112
	bj = l4 + 68
	bk = l4 + 72
	bl = l4 + 76
	bm = 7
	for {
		e6 = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = e6
		e7 = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = e7
		e8 = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = e8
		e9 = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = e9
		fa = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = fa
		fb = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = fb
		s = b + 256
		t = b + 240
		u = b + 224
		bC = *(*int32)(unsafe.Add(a, uint32(u)))
		v = *(*int32)(unsafe.Add(a, uint32(t)+12))
		w = 22
		c = 1020
		bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(w)%32))&c)+uint32(_consts[93])))
		x = *(*int32)(unsafe.Add(a, uint32(t)+8))
		y = 14
		bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(y)%32))&c)+uint32(_consts[94])))
		z = *(*int32)(unsafe.Add(a, uint32(t)+4))
		A = 6
		bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(A)%32))&c)+uint32(_consts[95])))
		B = *(*int32)(unsafe.Add(a, uint32(t)))
		C = 255
		D = 2
		bG = *(*int32)(unsafe.Add(a, uint32(B&C<<(uint(D)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(s))) = bC ^ (bD ^ (bE ^ (bF ^ bG)))
		bH = *(*int32)(unsafe.Add(a, uint32(u)+4))
		bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(w)%32))&c)+uint32(_consts[93])))
		bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(y)%32))&c)+uint32(_consts[94])))
		bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(A)%32))&c)+uint32(_consts[95])))
		bL = *(*int32)(unsafe.Add(a, uint32(z&C<<(uint(D)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(s)+4)) = bH ^ (bI ^ (bJ ^ (bK ^ bL)))
		bM = *(*int32)(unsafe.Add(a, uint32(u)+8))
		bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(w)%32))&c)+uint32(_consts[93])))
		bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(y)%32))&c)+uint32(_consts[94])))
		bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(A)%32))&c)+uint32(_consts[95])))
		bQ = *(*int32)(unsafe.Add(a, uint32(x&C<<(uint(D)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(s)+8)) = bM ^ (bN ^ (bO ^ (bP ^ bQ)))
		bR = *(*int32)(unsafe.Add(a, uint32(u)+12))
		bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(w)%32))&c)+uint32(_consts[93])))
		bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(y)%32))&c)+uint32(_consts[94])))
		bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(A)%32))&c)+uint32(_consts[95])))
		bV = *(*int32)(unsafe.Add(a, uint32(v&C<<(uint(D)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(s)+12)) = bR ^ (bS ^ (bT ^ (bU ^ bV)))
		fc = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = fc
		fd = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(r))) = fd
		fe = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = fe
		ff = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = ff
		fg = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = fg
		fh = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = fh
		E = b + 256
		F = b + 208
		G = b + 192
		bW = *(*int32)(unsafe.Add(a, uint32(G)))
		H = *(*int32)(unsafe.Add(a, uint32(F)+12))
		I = 22
		d = 1020
		bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(I)%32))&d)+uint32(_consts[93])))
		J = *(*int32)(unsafe.Add(a, uint32(F)+8))
		K = 14
		bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(K)%32))&d)+uint32(_consts[94])))
		L = *(*int32)(unsafe.Add(a, uint32(F)+4))
		N = 6
		bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(N)%32))&d)+uint32(_consts[95])))
		O = *(*int32)(unsafe.Add(a, uint32(F)))
		P = 255
		Q = 2
		b0 = *(*int32)(unsafe.Add(a, uint32(O&P<<(uint(Q)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(E))) = bW ^ (bX ^ (bY ^ (bZ ^ b0)))
		b1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
		b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(I)%32))&d)+uint32(_consts[93])))
		b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(K)%32))&d)+uint32(_consts[94])))
		b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(N)%32))&d)+uint32(_consts[95])))
		b5 = *(*int32)(unsafe.Add(a, uint32(L&P<<(uint(Q)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(E)+4)) = b1 ^ (b2 ^ (b3 ^ (b4 ^ b5)))
		b6 = *(*int32)(unsafe.Add(a, uint32(G)+8))
		b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(I)%32))&d)+uint32(_consts[93])))
		b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(K)%32))&d)+uint32(_consts[94])))
		b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(N)%32))&d)+uint32(_consts[95])))
		ca = *(*int32)(unsafe.Add(a, uint32(J&P<<(uint(Q)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(E)+8)) = b6 ^ (b7 ^ (b8 ^ (b9 ^ ca)))
		cb = *(*int32)(unsafe.Add(a, uint32(G)+12))
		cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(I)%32))&d)+uint32(_consts[93])))
		cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(K)%32))&d)+uint32(_consts[94])))
		ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(N)%32))&d)+uint32(_consts[95])))
		cf = *(*int32)(unsafe.Add(a, uint32(H&P<<(uint(Q)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(E)+12)) = cb ^ (cc ^ (cd ^ (ce ^ cf)))
		fi = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = fi
		fj = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(q))) = fj
		fk = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = fk
		fl = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = fl
		fm = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = fm
		fn = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = fn
		R = b + 256
		S = b + 176
		T = b + 160
		cg = *(*int32)(unsafe.Add(a, uint32(T)))
		U = *(*int32)(unsafe.Add(a, uint32(S)+12))
		V = 22
		e = 1020
		ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(V)%32))&e)+uint32(_consts[93])))
		W = *(*int32)(unsafe.Add(a, uint32(S)+8))
		X = 14
		ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(X)%32))&e)+uint32(_consts[94])))
		Y = *(*int32)(unsafe.Add(a, uint32(S)+4))
		Z = 6
		cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(Z)%32))&e)+uint32(_consts[95])))
		aa = *(*int32)(unsafe.Add(a, uint32(S)))
		ab = 255
		ac = 2
		ck = *(*int32)(unsafe.Add(a, uint32(aa&ab<<(uint(ac)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(R))) = cg ^ (ch ^ (ci ^ (cj ^ ck)))
		cl = *(*int32)(unsafe.Add(a, uint32(T)+4))
		cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(V)%32))&e)+uint32(_consts[93])))
		cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(X)%32))&e)+uint32(_consts[94])))
		co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(Z)%32))&e)+uint32(_consts[95])))
		cp = *(*int32)(unsafe.Add(a, uint32(Y&ab<<(uint(ac)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(R)+4)) = cl ^ (cm ^ (cn ^ (co ^ cp)))
		cq = *(*int32)(unsafe.Add(a, uint32(T)+8))
		cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(V)%32))&e)+uint32(_consts[93])))
		cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(X)%32))&e)+uint32(_consts[94])))
		ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(Z)%32))&e)+uint32(_consts[95])))
		cu = *(*int32)(unsafe.Add(a, uint32(W&ab<<(uint(ac)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(R)+8)) = cq ^ (cr ^ (cs ^ (ct ^ cu)))
		cv = *(*int32)(unsafe.Add(a, uint32(T)+12))
		cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(V)%32))&e)+uint32(_consts[93])))
		cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(X)%32))&e)+uint32(_consts[94])))
		cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Z)%32))&e)+uint32(_consts[95])))
		cz = *(*int32)(unsafe.Add(a, uint32(U&ab<<(uint(ac)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(R)+12)) = cv ^ (cw ^ (cx ^ (cy ^ cz)))
		fo = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = fo
		fp = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(p))) = fp
		fq = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = fq
		fr = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = fr
		fs = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = fs
		ft = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = ft
		ad = b + 256
		ae = b + 144
		af = b + 128
		cA = *(*int32)(unsafe.Add(a, uint32(af)))
		ag = *(*int32)(unsafe.Add(a, uint32(ae)+12))
		ah = 22
		f = 1020
		cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(ah)%32))&f)+uint32(_consts[93])))
		ai = *(*int32)(unsafe.Add(a, uint32(ae)+8))
		aj = 14
		cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(aj)%32))&f)+uint32(_consts[94])))
		ak = *(*int32)(unsafe.Add(a, uint32(ae)+4))
		al = 6
		cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(al)%32))&f)+uint32(_consts[95])))
		am = *(*int32)(unsafe.Add(a, uint32(ae)))
		an = 255
		ao = 2
		cE = *(*int32)(unsafe.Add(a, uint32(am&an<<(uint(ao)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(ad))) = cA ^ (cB ^ (cC ^ (cD ^ cE)))
		cF = *(*int32)(unsafe.Add(a, uint32(af)+4))
		cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(ah)%32))&f)+uint32(_consts[93])))
		cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(aj)%32))&f)+uint32(_consts[94])))
		cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(al)%32))&f)+uint32(_consts[95])))
		cJ = *(*int32)(unsafe.Add(a, uint32(ak&an<<(uint(ao)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(ad)+4)) = cF ^ (cG ^ (cH ^ (cI ^ cJ)))
		cK = *(*int32)(unsafe.Add(a, uint32(af)+8))
		cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(ah)%32))&f)+uint32(_consts[93])))
		cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(aj)%32))&f)+uint32(_consts[94])))
		cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(al)%32))&f)+uint32(_consts[95])))
		cO = *(*int32)(unsafe.Add(a, uint32(ai&an<<(uint(ao)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(ad)+8)) = cK ^ (cL ^ (cM ^ (cN ^ cO)))
		cP = *(*int32)(unsafe.Add(a, uint32(af)+12))
		cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(ah)%32))&f)+uint32(_consts[93])))
		cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(aj)%32))&f)+uint32(_consts[94])))
		cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(al)%32))&f)+uint32(_consts[95])))
		cT = *(*int32)(unsafe.Add(a, uint32(ag&an<<(uint(ao)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(ad)+12)) = cP ^ (cQ ^ (cR ^ (cS ^ cT)))
		fu = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = fu
		fv = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(k))) = fv
		fw = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = fw
		fx = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = fx
		fy = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = fy
		fz = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = fz
		ap = b + 256
		aq = b + 112
		ar = b + 96
		cU = *(*int32)(unsafe.Add(a, uint32(ar)))
		as = *(*int32)(unsafe.Add(a, uint32(aq)+12))
		at = 22
		g = 1020
		cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(at)%32))&g)+uint32(_consts[93])))
		au = *(*int32)(unsafe.Add(a, uint32(aq)+8))
		av = 14
		cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(av)%32))&g)+uint32(_consts[94])))
		aw = *(*int32)(unsafe.Add(a, uint32(aq)+4))
		ax = 6
		cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(ax)%32))&g)+uint32(_consts[95])))
		ay = *(*int32)(unsafe.Add(a, uint32(aq)))
		az = 255
		aA = 2
		cY = *(*int32)(unsafe.Add(a, uint32(ay&az<<(uint(aA)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(ap))) = cU ^ (cV ^ (cW ^ (cX ^ cY)))
		cZ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
		c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(at)%32))&g)+uint32(_consts[93])))
		c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(av)%32))&g)+uint32(_consts[94])))
		c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(ax)%32))&g)+uint32(_consts[95])))
		c3 = *(*int32)(unsafe.Add(a, uint32(aw&az<<(uint(aA)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(ap)+4)) = cZ ^ (c0 ^ (c1 ^ (c2 ^ c3)))
		c4 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
		c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(at)%32))&g)+uint32(_consts[93])))
		c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(av)%32))&g)+uint32(_consts[94])))
		c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(ax)%32))&g)+uint32(_consts[95])))
		c8 = *(*int32)(unsafe.Add(a, uint32(au&az<<(uint(aA)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(ap)+8)) = c4 ^ (c5 ^ (c6 ^ (c7 ^ c8)))
		c9 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
		da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(at)%32))&g)+uint32(_consts[93])))
		db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(av)%32))&g)+uint32(_consts[94])))
		dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(ax)%32))&g)+uint32(_consts[95])))
		dd = *(*int32)(unsafe.Add(a, uint32(as&az<<(uint(aA)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(ap)+12)) = c9 ^ (da ^ (db ^ (dc ^ dd)))
		fA = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = fA
		fB = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(o))) = fB
		fC = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = fC
		fD = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = fD
		fE = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = fE
		fF = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = fF
		aB = b + 256
		aC = b + 80
		aD = b - -64
		de = *(*int32)(unsafe.Add(a, uint32(aD)))
		aE = *(*int32)(unsafe.Add(a, uint32(aC)+12))
		aF = 22
		h = 1020
		df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aF)%32))&h)+uint32(_consts[93])))
		aG = *(*int32)(unsafe.Add(a, uint32(aC)+8))
		aH = 14
		dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aH)%32))&h)+uint32(_consts[94])))
		aI = *(*int32)(unsafe.Add(a, uint32(aC)+4))
		aJ = 6
		dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aJ)%32))&h)+uint32(_consts[95])))
		aK = *(*int32)(unsafe.Add(a, uint32(aC)))
		aL = 255
		aM = 2
		di = *(*int32)(unsafe.Add(a, uint32(aK&aL<<(uint(aM)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(aB))) = de ^ (df ^ (dg ^ (dh ^ di)))
		dj = *(*int32)(unsafe.Add(a, uint32(aD)+4))
		dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aF)%32))&h)+uint32(_consts[93])))
		dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aH)%32))&h)+uint32(_consts[94])))
		dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aJ)%32))&h)+uint32(_consts[95])))
		dn = *(*int32)(unsafe.Add(a, uint32(aI&aL<<(uint(aM)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(aB)+4)) = dj ^ (dk ^ (dl ^ (dm ^ dn)))
		do = *(*int32)(unsafe.Add(a, uint32(aD)+8))
		dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aF)%32))&h)+uint32(_consts[93])))
		dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aH)%32))&h)+uint32(_consts[94])))
		dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aJ)%32))&h)+uint32(_consts[95])))
		ds = *(*int32)(unsafe.Add(a, uint32(aG&aL<<(uint(aM)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(aB)+8)) = do ^ (dp ^ (dq ^ (dr ^ ds)))
		dt = *(*int32)(unsafe.Add(a, uint32(aD)+12))
		du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aF)%32))&h)+uint32(_consts[93])))
		dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aH)%32))&h)+uint32(_consts[94])))
		dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aJ)%32))&h)+uint32(_consts[95])))
		dx = *(*int32)(unsafe.Add(a, uint32(aE&aL<<(uint(aM)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(aB)+12)) = dt ^ (du ^ (dv ^ (dw ^ dx)))
		fG = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = fG
		fH = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(l))) = fH
		fI = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = fI
		fJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = fJ
		fK = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = fK
		fL = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = fL
		aN = b + 256
		aO = b + 48
		aP = b + 32
		dy = *(*int32)(unsafe.Add(a, uint32(aP)))
		aQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
		aR = 22
		i = 1020
		dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aR)%32))&i)+uint32(_consts[93])))
		aS = *(*int32)(unsafe.Add(a, uint32(aO)+8))
		aT = 14
		dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aT)%32))&i)+uint32(_consts[94])))
		aU = *(*int32)(unsafe.Add(a, uint32(aO)+4))
		aV = 6
		dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aV)%32))&i)+uint32(_consts[95])))
		aW = *(*int32)(unsafe.Add(a, uint32(aO)))
		aX = 255
		aY = 2
		dC = *(*int32)(unsafe.Add(a, uint32(aW&aX<<(uint(aY)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(aN))) = dy ^ (dz ^ (dA ^ (dB ^ dC)))
		dD = *(*int32)(unsafe.Add(a, uint32(aP)+4))
		dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aR)%32))&i)+uint32(_consts[93])))
		dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aT)%32))&i)+uint32(_consts[94])))
		dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aV)%32))&i)+uint32(_consts[95])))
		dH = *(*int32)(unsafe.Add(a, uint32(aU&aX<<(uint(aY)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(aN)+4)) = dD ^ (dE ^ (dF ^ (dG ^ dH)))
		dI = *(*int32)(unsafe.Add(a, uint32(aP)+8))
		dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aR)%32))&i)+uint32(_consts[93])))
		dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aT)%32))&i)+uint32(_consts[94])))
		dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aV)%32))&i)+uint32(_consts[95])))
		dM = *(*int32)(unsafe.Add(a, uint32(aS&aX<<(uint(aY)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(aN)+8)) = dI ^ (dJ ^ (dK ^ (dL ^ dM)))
		dN = *(*int32)(unsafe.Add(a, uint32(aP)+12))
		dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aR)%32))&i)+uint32(_consts[93])))
		dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aT)%32))&i)+uint32(_consts[94])))
		dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aV)%32))&i)+uint32(_consts[95])))
		dR = *(*int32)(unsafe.Add(a, uint32(aQ&aX<<(uint(aY)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(aN)+12)) = dN ^ (dO ^ (dP ^ (dQ ^ dR)))
		fM = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = fM
		fN = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(n))) = fN
		fO = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = fO
		fP = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = fP
		fQ = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b))) = fQ
		fR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = fR
		aZ = b + 256
		a0 = b + 16
		dS = *(*int32)(unsafe.Add(a, uint32(b)))
		a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
		a2 = 22
		j = 1020
		dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a2)%32))&j)+uint32(_consts[93])))
		a3 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
		a4 = 14
		dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a4)%32))&j)+uint32(_consts[94])))
		a5 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
		a6 = 6
		dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a6)%32))&j)+uint32(_consts[95])))
		a7 = *(*int32)(unsafe.Add(a, uint32(a0)))
		a8 = 255
		a9 = 2
		dW = *(*int32)(unsafe.Add(a, uint32(a7&a8<<(uint(a9)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(aZ))) = dS ^ (dT ^ (dU ^ (dV ^ dW)))
		dX = *(*int32)(unsafe.Add(a, uint32(b)+4))
		dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a2)%32))&j)+uint32(_consts[93])))
		dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a4)%32))&j)+uint32(_consts[94])))
		d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a6)%32))&j)+uint32(_consts[95])))
		d1 = *(*int32)(unsafe.Add(a, uint32(a5&a8<<(uint(a9)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = dX ^ (dY ^ (dZ ^ (d0 ^ d1)))
		d2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
		d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a2)%32))&j)+uint32(_consts[93])))
		d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a4)%32))&j)+uint32(_consts[94])))
		d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a6)%32))&j)+uint32(_consts[95])))
		d6 = *(*int32)(unsafe.Add(a, uint32(a3&a8<<(uint(a9)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = d2 ^ (d3 ^ (d4 ^ (d5 ^ d6)))
		d7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a2)%32))&j)+uint32(_consts[93])))
		d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a4)%32))&j)+uint32(_consts[94])))
		ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a6)%32))&j)+uint32(_consts[95])))
		eb = *(*int32)(unsafe.Add(a, uint32(a1&a8<<(uint(a9)%32))+uint32(_consts[96])))
		*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = d7 ^ (d8 ^ (d9 ^ (ea ^ eb)))
		fS = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fS
		fT = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(l4))) = fT
		ec = *(*int32)(unsafe.Add(a, uint32(l4)+12))
		ba = ec ^ be
		*(*int32)(unsafe.Add(a, uint32(l4)+12)) = ba
		ed = *(*int32)(unsafe.Add(a, uint32(l4)+8))
		bb = ed ^ bh
		*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bb
		ee = *(*int32)(unsafe.Add(a, uint32(l4)+4))
		bc = ee ^ bf
		*(*int32)(unsafe.Add(a, uint32(l4)+4)) = bc
		ef = *(*int32)(unsafe.Add(a, uint32(l4)))
		bd = ef ^ bi
		*(*int32)(unsafe.Add(a, uint32(l4))) = bd
		eg = *(*int32)(unsafe.Add(a, uint32(k)))
		bn = eg ^ bi
		*(*int32)(unsafe.Add(a, uint32(k))) = bn
		eh = *(*int32)(unsafe.Add(a, uint32(bj)))
		bo = eh ^ bf
		*(*int32)(unsafe.Add(a, uint32(bj))) = bo
		ei = *(*int32)(unsafe.Add(a, uint32(bk)))
		bp = ei ^ bh
		*(*int32)(unsafe.Add(a, uint32(bk))) = bp
		ej = *(*int32)(unsafe.Add(a, uint32(bl)))
		bq = ej ^ be
		*(*int32)(unsafe.Add(a, uint32(bl))) = bq
		br = bm - 1
		if br != 0 {
			bm = br
			continue
		}
		break
		break
	}
	switch l1 - 16 {
	case 0:
		ek = *(*int32)(unsafe.Add(a, uint32(l4+16)))
		el = *(*int32)(unsafe.Add(a, uint32(l4+48)))
		em = *(*int32)(unsafe.Add(a, uint32(l4+32)))
		en = *(*int32)(unsafe.Add(a, uint32(l4+96)))
		eo = *(*int32)(unsafe.Add(a, uint32(l4+80)))
		ep = *(*int32)(unsafe.Add(a, uint32(l4+20)))
		eq = *(*int32)(unsafe.Add(a, uint32(l4+52)))
		er = *(*int32)(unsafe.Add(a, uint32(l4+36)))
		es = *(*int32)(unsafe.Add(a, uint32(l4+100)))
		et = *(*int32)(unsafe.Add(a, uint32(l4+84)))
		eu = *(*int32)(unsafe.Add(a, uint32(l4+24)))
		ev = *(*int32)(unsafe.Add(a, uint32(l4+56)))
		ew = *(*int32)(unsafe.Add(a, uint32(l4+40)))
		ex = *(*int32)(unsafe.Add(a, uint32(l4+104)))
		ey = *(*int32)(unsafe.Add(a, uint32(l4+88)))
		ez = *(*int32)(unsafe.Add(a, uint32(l4+28)))
		eA = *(*int32)(unsafe.Add(a, uint32(l4+60)))
		eB = *(*int32)(unsafe.Add(a, uint32(l4+44)))
		eC = *(*int32)(unsafe.Add(a, uint32(l4+92)))
		eD = *(*int32)(unsafe.Add(a, uint32(l4+108)))
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = ez ^ (eA ^ (eB ^ (eC ^ eD))) ^ bq ^ ba
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = eu ^ (ev ^ (ew ^ (ex ^ ey))) ^ bp ^ bb
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = ep ^ (eq ^ (er ^ (es ^ et))) ^ bo ^ bc
		*(*int32)(unsafe.Add(a, uint32(l0))) = ek ^ (el ^ (em ^ (en ^ eo))) ^ bn ^ bd
	default:
		if l1 == 0 {
		} else {
			base.MemoryFill(m, l0, int32(0), l1)
		}
	case 16:
		bs = 16
		eE = *(*int32)(unsafe.Add(a, uint32(l4+bs)))
		eF = *(*int32)(unsafe.Add(a, uint32(l4+48)))
		eG = *(*int32)(unsafe.Add(a, uint32(l4+32)))
		bt = 20
		eH = *(*int32)(unsafe.Add(a, uint32(l4+bt)))
		eI = *(*int32)(unsafe.Add(a, uint32(l4+52)))
		eJ = *(*int32)(unsafe.Add(a, uint32(l4+36)))
		bu = 24
		eK = *(*int32)(unsafe.Add(a, uint32(l4+bu)))
		eL = *(*int32)(unsafe.Add(a, uint32(l4+56)))
		eM = *(*int32)(unsafe.Add(a, uint32(l4+40)))
		bv = 28
		eN = *(*int32)(unsafe.Add(a, uint32(l4+bv)))
		eO = *(*int32)(unsafe.Add(a, uint32(l4+60)))
		eP = *(*int32)(unsafe.Add(a, uint32(l4+44)))
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = eN ^ (eO ^ eP) ^ ba
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = eK ^ (eL ^ eM) ^ bb
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = eH ^ (eI ^ eJ) ^ bc
		*(*int32)(unsafe.Add(a, uint32(l0))) = eE ^ (eF ^ eG) ^ bd
		eQ = *(*int32)(unsafe.Add(a, uint32(l4+80)))
		eR = *(*int32)(unsafe.Add(a, uint32(l4 - -64)))
		eS = *(*int32)(unsafe.Add(a, uint32(l4+112)))
		eT = *(*int32)(unsafe.Add(a, uint32(l4+96)))
		eU = *(*int32)(unsafe.Add(a, uint32(l4+84)))
		eV = *(*int32)(unsafe.Add(a, uint32(l4+68)))
		eW = *(*int32)(unsafe.Add(a, uint32(l4+116)))
		eX = *(*int32)(unsafe.Add(a, uint32(l4+100)))
		eY = *(*int32)(unsafe.Add(a, uint32(l4+88)))
		eZ = *(*int32)(unsafe.Add(a, uint32(l4+72)))
		e0 = *(*int32)(unsafe.Add(a, uint32(l4+120)))
		e1 = *(*int32)(unsafe.Add(a, uint32(l4+104)))
		e2 = *(*int32)(unsafe.Add(a, uint32(l4+92)))
		e3 = *(*int32)(unsafe.Add(a, uint32(l4+76)))
		e4 = *(*int32)(unsafe.Add(a, uint32(l4+124)))
		e5 = *(*int32)(unsafe.Add(a, uint32(l4+108)))
		*(*int32)(unsafe.Add(a, uint32(l0+bv))) = e2 ^ (e3 ^ (e4 ^ e5))
		*(*int32)(unsafe.Add(a, uint32(l0+bu))) = eY ^ (eZ ^ (e0 ^ e1))
		*(*int32)(unsafe.Add(a, uint32(l0+bt))) = eU ^ (eV ^ (eW ^ eX))
		*(*int32)(unsafe.Add(a, uint32(l0+bs))) = eQ ^ (eR ^ (eS ^ eT))
	}
	m.G0 = b + 288
	return
}
func Fn27834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b6, g, an, P, ao, b7, ap, u, k, aq, b8, Q, ar, as, at int32
	var v, b9, au, av, R, aw, ca, ax, w, l, ay, cb, S, az, aA, aB int32
	var x, cc, aC, aD, T, aE, cd, aF, y, n, aG, ce, U, aH, aI, aJ int32
	var z, cf, aK, aL, V, aM, cg, aN, A, o, aO, ch, W, aP, aQ, aR int32
	var ci, aS, cj, aT, f, h, X, i, aU, aV, aW, aX, Y, aY, aZ, a0 int32
	var Z, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var B, C, aa, D, ab, bg, bh, ck, ac, bi, bj, p, E, F, ad, bk int32
	var ae, bl, bm, bn, bo, bp, j, G, bq, c, cl, br, cm, bs, cn, bt int32
	var co, bu, cp, bv, cq, bw, cr, bx, cs, ct, by, bz, bA, e, bB, af int32
	var bC, cu, bD, H, q, bE, cv, ag, bF, bG, bH, I, cw, bI, bJ, ah int32
	var bK, cx, bL, J, r, bM, cy, ai, bN, bO, bP, K, cz, bQ, bR, aj int32
	var bS, cA, bT, L, s, bU, cB, ak, bV, bW, bX, N, cC, bY, bZ, al int32
	var b0, cD, b1, O, t, b2, cE, am, b3, b4, b5, cF, b int32
	_, _, _, _, _, _, _, _ = b8, cb, ce, ch, cv, cy, cB, cE
	d = 0
	b6 = m.G0
	g = b6 - 16
	switch l0 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 5
	return -1
a:
	return b
i:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aS == 58 {
		goto j
	}
	aT = l1
k:
	f = 0
	h = aT
	X = aS
	i = -1
l:
	aU = 0
	if base.B2i32(X&255 == 58)&base.B2i32(i < aU) == aU {
		goto m
	}
	Z = 1
	a1 = 0
	*(*uint16)(unsafe.Add(a, uint32(g|f&7<<(uint(Z)%32)))) = uint16(a1)
	a2 = h + Z
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if a3 == a1 {
		goto n
	}
	if f != 7 {
		by = a3
		bz = a2
		bA = f
		goto d
	}
o:
	return 0
h:
	an = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	P = an - 48
	if 9 < uint32(P) {
		b = d
		goto a
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if 9 < uint32(ao-48) {
		goto p
	}
	if an == 48 {
		b = d
		goto a
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	ap = 48
	u = b7 - ap
	k = 10
	aq = P*k + ao - ap
	b8 = base.B2i32(uint32(u) < uint32(k))
	if uint32(u) < uint32(k) {
		goto q
	}
	Q = aq
r:
	if 255 < uint32(Q) {
		b = d
		goto a
	}
	if uint32(u) < uint32(k) {
		goto s
	}
	ar = 2
t:
	as = Q
	at = ar
u:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(as)
	v = l1 + at
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if b9 != 46 {
		b = d
		goto a
	}
	au = v + 1
	av = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	R = av - 48
	if 9 < uint32(R) {
		b = d
		goto a
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	if 9 < uint32(aw-48) {
		goto v
	}
	if av == 48 {
		b = d
		goto a
	}
	ca = int32(*(*int8)(unsafe.Add(a, uint32(v)+3)))
	ax = 48
	w = ca - ax
	l = 10
	ay = R*l + aw - ax
	cb = base.B2i32(uint32(w) < uint32(l))
	if uint32(w) < uint32(l) {
		goto w
	}
	S = ay
x:
	if 255 < uint32(S) {
		b = d
		goto a
	}
	if uint32(w) < uint32(l) {
		goto y
	}
	az = 2
z:
	aA = S
	aB = az
A:
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(aA)
	x = aB + au
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cc != 46 {
		b = d
		goto a
	}
	aC = x + 1
	aD = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	T = aD - 48
	if 9 < uint32(T) {
		b = d
		goto a
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(x)+2)))
	if 9 < uint32(aE-48) {
		goto B
	}
	if aD == 48 {
		b = d
		goto a
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(x)+3)))
	aF = 48
	y = cd - aF
	n = 10
	aG = T*n + aE - aF
	ce = base.B2i32(uint32(y) < uint32(n))
	if uint32(y) < uint32(n) {
		goto C
	}
	U = aG
D:
	if 255 < uint32(U) {
		b = d
		goto a
	}
	if uint32(y) < uint32(n) {
		goto E
	}
	aH = 2
F:
	aI = U
	aJ = aH
G:
	*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(aI)
	z = aJ + aC
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cf != 46 {
		b = d
		goto a
	}
	aK = z + 1
	aL = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	V = aL - 48
	if 9 < uint32(V) {
		b = d
		goto a
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	if uint32(aM-48) <= 9 {
		goto H
	}
	aQ = V
	aR = 1
I:
	*(*uint8)(unsafe.Add(a, uint32(l2)+3)) = uint8(aQ)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aK+aR))))
	return base.B2i32(ci == 0)
p:
	as = P
	at = 1
	goto u
q:
	Q = u + aq*k
	goto r
s:
	ar = 3
	goto t
v:
	aA = R
	aB = 1
	goto A
w:
	S = w + ay*l
	goto x
y:
	az = 3
	goto z
B:
	aI = T
	aJ = 1
	goto G
C:
	U = y + aG*n
	goto D
E:
	aH = 3
	goto F
H:
	if aL == 48 {
		b = d
		goto a
	}
	cg = int32(*(*int8)(unsafe.Add(a, uint32(z)+3)))
	aN = 48
	A = cg - aN
	o = 10
	aO = V*o + aM - aN
	ch = base.B2i32(uint32(A) < uint32(o))
	if uint32(A) < uint32(o) {
		goto J
	}
	W = aO
K:
	if 255 < uint32(W) {
		b = d
		goto a
	}
	if uint32(A) < uint32(o) {
		goto L
	}
	aP = 2
M:
	aQ = W
	aR = aP
	goto I
J:
	W = A + aO*o
	goto K
L:
	aP = 3
	goto M
j:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if cj == 58 {
		aT = l1 + 1
		goto k
	}
	return 0
N:
	e = 0
	bB = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	af = bB - 48
	if 9 < uint32(af) {
		b = e
		goto a
	}
	bC = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if 9 < uint32(bC-48) {
		goto O
	}
	if bB == 48 {
		b = e
		goto a
	}
	cu = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	bD = 48
	H = cu - bD
	q = 10
	bE = af*q + bC - bD
	cv = base.B2i32(uint32(H) < uint32(q))
	if uint32(H) < uint32(q) {
		goto P
	}
	ag = bE
Q:
	if 255 < uint32(ag) {
		b = e
		goto a
	}
	if uint32(H) < uint32(q) {
		goto R
	}
	bF = 2
S:
	bG = ag
	bH = bF
T:
	*(*uint8)(unsafe.Add(a, uint32(l2)+12)) = uint8(bG)
	I = j + bH
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cw != 46 {
		b = e
		goto a
	}
	bI = I + 1
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	ah = bJ - 48
	if 9 < uint32(ah) {
		b = e
		goto a
	}
	bK = int32(*(*int8)(unsafe.Add(a, uint32(I)+2)))
	if 9 < uint32(bK-48) {
		goto U
	}
	if bJ == 48 {
		b = e
		goto a
	}
	cx = int32(*(*int8)(unsafe.Add(a, uint32(I)+3)))
	bL = 48
	J = cx - bL
	r = 10
	bM = ah*r + bK - bL
	cy = base.B2i32(uint32(J) < uint32(r))
	if uint32(J) < uint32(r) {
		goto V
	}
	ai = bM
W:
	if 255 < uint32(ai) {
		b = e
		goto a
	}
	if uint32(J) < uint32(r) {
		goto X
	}
	bN = 2
Y:
	bO = ai
	bP = bN
Z:
	*(*uint8)(unsafe.Add(a, uint32(l2)+13)) = uint8(bO)
	K = bP + bI
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cz != 46 {
		b = e
		goto a
	}
	bQ = K + 1
	bR = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	aj = bR - 48
	if 9 < uint32(aj) {
		b = e
		goto a
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(K)+2)))
	if 9 < uint32(bS-48) {
		goto aa
	}
	if bR == 48 {
		b = e
		goto a
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(K)+3)))
	bT = 48
	L = cA - bT
	s = 10
	bU = aj*s + bS - bT
	cB = base.B2i32(uint32(L) < uint32(s))
	if uint32(L) < uint32(s) {
		goto ab
	}
	ak = bU
ac:
	if 255 < uint32(ak) {
		b = e
		goto a
	}
	if uint32(L) < uint32(s) {
		goto ad
	}
	bV = 2
ae:
	bW = ak
	bX = bV
af:
	*(*uint8)(unsafe.Add(a, uint32(l2)+14)) = uint8(bW)
	N = bX + bQ
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cC != 46 {
		b = e
		goto a
	}
	bY = N + 1
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	al = bZ - 48
	if 9 < uint32(al) {
		b = e
		goto a
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(N)+2)))
	if uint32(b0-48) <= 9 {
		goto ag
	}
	b4 = al
	b5 = 1
ah:
	*(*uint8)(unsafe.Add(a, uint32(l2)+15)) = uint8(b4)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bY+b5))))
	b = base.B2i32(cF == 0)
	goto a
d:
	f = f + 1
	h = bz
	X = by
	i = bA
	goto l
ai:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	by = ct
	bz = aa + 1
	bA = i
	goto d
b:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	c = 8
	cl = bq<<(uint(c)%32) | int32(uint32(bq)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(cl)
	br = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	cm = br<<(uint(c)%32) | int32(uint32(br)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(cm)
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	cn = bs<<(uint(c)%32) | int32(uint32(bs)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(cn)
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	co = bt<<(uint(c)%32) | int32(uint32(bt)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+6)) = uint16(co)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	cp = bu<<(uint(c)%32) | int32(uint32(bu)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(cp)
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	cq = bv<<(uint(c)%32) | int32(uint32(bv)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+10)) = uint16(cq)
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	cr = bw<<(uint(c)%32) | int32(uint32(bw)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+12)) = uint16(cr)
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	cs = bx<<(uint(c)%32) | int32(uint32(bx)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+14)) = uint16(cs)
	if G == 0 {
		goto N
	}
	return 1
e:
	bk = 1
	ae = g + ad<<(uint(bk)%32)
	bl = (p-ad)<<(uint(bk)%32) + 2
	if bl != 0 {
		goto aj
	}
ak:
	if 6 < p {
		j = E
		G = F
		goto b
	}
	bm = 1
	bn = 7 - p
	if bn <= bm {
		goto al
	}
	bo = bn
am:
	bp = bo << 1
	if bp == 0 {
		j = E
		G = F
		goto b
	}
	base.MemoryFill(m, ae, int32(0), bp)
	j = E
	G = F
	goto b
c:
	*(*uint16)(unsafe.Add(a, uint32(g|f&7<<1))) = uint16(B)
	aa = h + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if D == 0 {
		goto an
	}
	ab = 0
	if f == 7 {
		b = ab
		goto a
	}
	if D == 58 {
		goto ai
	}
	if D != 46 {
		b = ab
		goto a
	}
	if base.B2i32(i < 0)&base.B2i32(uint32(f) <= 5) != 0 {
		b = ab
		goto a
	}
	bg = 1
	bh = f + bg
	ck = 0
	*(*uint16)(unsafe.Add(a, uint32(g|bh&7<<(uint(bg)%32)))) = uint16(ck)
	ac = bh
f:
	bi = 0
	bj = base.B2i32(D == bi)
	if i < bi {
		j = h
		G = bj
		goto b
	}
	p = ac
	E = h
	F = bj
	ad = i
	goto e
g:
	a5 = 4
	a6 = a4 + Y<<(uint(a5)%32)
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	a8 = a7 - 48
	if 10 <= uint32(a8) {
		goto ao
	}
	ba = a8
ap:
	bb = a6<<(uint(a5)%32) + ba
	bc = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	bd = bc - 48
	if 10 <= uint32(bd) {
		goto aq
	}
	bf = bd
ar:
	B = bb<<4 + bf
	C = 4
	goto c
as:
	a4 = a0 - 87
	goto g
m:
	aV = base.I32_extend8_s(X)
	aW = aV - 48
	if 10 <= uint32(aW) {
		goto at
	}
	Y = aW
au:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	aZ = aY - 48
	if uint32(aZ) < 10 {
		a4 = aZ
		goto g
	}
	a0 = aY | 32
	if uint32(a0-97) <= 5 {
		goto as
	}
	B = Y
	C = 1
	goto c
at:
	aX = aV | 32
	if 5 < uint32(aX-97) {
		goto o
	}
	Y = aX - 87
	goto au
n:
	p = f
	E = a2
	F = Z
	ad = f
	goto e
av:
	B = bb
	C = 3
	goto c
aw:
	B = a6
	C = 2
	goto c
ao:
	a9 = a7 | 32
	if 5 < uint32(a9-97) {
		goto aw
	}
	ba = a9 - 87
	goto ap
aq:
	be = bc | 32
	if 5 < uint32(be-97) {
		goto av
	}
	bf = be - 87
	goto ar
an:
	if 0 <= i {
		ac = f
		goto f
	}
	if f == 7 {
		ac = f
		goto f
	}
	return 0
aj:
	base.MemoryCopy(m, ae-p<<1+14, ae, bl)
	goto ak
al:
	bo = bm
	goto am
O:
	bG = af
	bH = 1
	goto T
P:
	ag = H + bE*q
	goto Q
R:
	bF = 3
	goto S
U:
	bO = ah
	bP = 1
	goto Z
V:
	ai = J + bM*r
	goto W
X:
	bN = 3
	goto Y
aa:
	bW = aj
	bX = 1
	goto af
ab:
	ak = L + bU*s
	goto ac
ad:
	bV = 3
	goto ae
ag:
	if bZ == 48 {
		b = e
		goto a
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(N)+3)))
	b1 = 48
	O = cD - b1
	t = 10
	b2 = al*t + b0 - b1
	cE = base.B2i32(uint32(O) < uint32(t))
	if uint32(O) < uint32(t) {
		goto ax
	}
	am = b2
ay:
	if 255 < uint32(am) {
		b = e
		goto a
	}
	if uint32(O) < uint32(t) {
		goto az
	}
	b3 = 2
aA:
	b4 = am
	b5 = b3
	goto ah
ax:
	am = O + b2*t
	goto ay
az:
	b3 = 3
	goto aA
}
