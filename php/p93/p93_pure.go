//go:build !arm64 && !amd64

package p93

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p92"
	"unsafe"
)

func Fn407(m *base.Module, l0 int32) int32 {
	a := m.M
	var bz, aa, ab, aL, bA, G, aM, aN, H, bB, bC, ac, I, bD, J, K int32
	var L, aO, bE, aP, aQ, ad, l, ae, n, af, bF, bG, ag, aR, aS, aT int32
	var N, O, bH, bI, bJ, o, ah, p, z, bK, aU, aV, c, P, ai, bL int32
	var aW, b, aj, ak, aX, bM, aY, Q, al, am, aZ, an, a0, a1, ao, q int32
	var R, a2, bN, a3, a4, S, ap, aq, a5, ar, a6, a7, as, a8, at, au int32
	var a9, A, bO, ba, bb, bc, d, T, bP, av, B, bd, r, bQ, s, bR int32
	var U, be, bS, bf, bg, t, u, g, bT, aw, bU, C, bh, bV, bi, bj int32
	var bW, bk, j, bX, V, ax, D, ay, az, aA, bl, bm, e, aB, v, aC int32
	var bY, bZ, b0, bn, aD, h, f, b1, W, bo, b2, bp, bq, b3, w, i int32
	var E, br, bs, aE, x, aF, y, aG, b4, b5, aH, bt, bu, bv, X, Y int32
	var b6, b7, b8, aI, aJ, bw, Z, F, b9, aK, k, bx, by int32
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bz != 7 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if ab == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	G = bA + (aL<<1&8^24)*ab
	aM = ab
x:
	if aL&4 != 0 {
		goto y
	}
	H = G - 24
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(G-16))))
	if bB != 12 {
		goto z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	ac = H
	I = bC
o:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if bD != 6 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = J + 16
	L = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aO = Fn27941(m, K, 58, L)
	a = m.M
	if aO == 0 {
		goto b
	}
	bE = Fn27941(m, K, 32, L)
	a = m.M
	if uint32(bE) < uint32(aO) {
		goto b
	}
	if uint32(L) < 13 {
		goto e
	}
	aP = 9157651
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aQ != 0 {
		goto A
	}
	aT = aP
B:
	N = aT
	O = 0
f:
	bH = Fn27806(m, O)
	a = m.M
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bJ = Fn27806(m, bI)
	a = m.M
	if bH-bJ != 0 {
		goto e
	}
	o = 0
	ah = J + 29
	p = K + L
	if uint32(p) <= uint32(ah) {
		c = ah
		goto g
	}
	z = ah
C:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aU = bK - 9
	if 23 < uint32(aU) {
		c = z
		goto g
	}
	if int32(1)<<(uint(aU)%32)&8388627 == 0 {
		c = z
		goto g
	}
	aV = z + 1
	if aV != p {
		z = aV
		goto C
	}
	c = p
g:
	if uint32(p) <= uint32(c) {
		b = p
		goto h
	}
	P = p
D:
	ai = P - 1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aW = bL - 9
	if 23 < uint32(aW) {
		b = P
		goto h
	}
	if int32(1)<<(uint(aW)%32)&8388627 == 0 {
		b = P
		goto h
	}
	if uint32(c) < uint32(ai) {
		P = ai
		goto D
	}
	b = c
h:
	if uint32(b) <= uint32(c) {
		goto E
	}
	aj = b - c
	ak = 0
F:
	aX = ak + c
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if bM == 47 {
		Q = aX
		goto G
	}
	aY = ak + 1
	if aj != aY {
		ak = aY
		goto F
	}
	Q = c + aj
G:
	al = Q - c
	if al == 0 {
		goto H
	}
	am = c
	aZ = al
I:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	switch an - 33 {
	case 0, 2, 3, 4, 5, 6, 9, 10, 12, 13, 61, 62, 63, 91, 93:
		goto i
	default:
	}
	if uint32((an-48)&255) < 10 {
		goto i
	}
	if uint32((an&223-65)&255) <= 25 {
		goto i
	}
	ao = 1
p:
	if uint32(b) <= uint32(Q) {
		k = o
		goto a
	}
	if ao != 0 {
		k = o
		goto a
	}
	q = c + al + 1
	if uint32(b) <= uint32(q) {
		S = q
		goto q
	}
	R = q
	a2 = Q ^ -1 + b
J:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bN == 59 {
		S = R
		goto q
	}
	a3 = 1
	a4 = a2 - a3
	if a4 != 0 {
		R = R + a3
		a2 = a4
		goto J
	}
	S = c + aj
q:
	ap = S - q
	if ap == 0 {
		goto K
	}
	aq = q
	a5 = ap
L:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	switch ar - 33 {
	case 0, 2, 3, 4, 5, 6, 9, 10, 12, 13, 61, 62, 63, 91, 93:
		goto j
	default:
	}
	if uint32((ar-48)&255) < 10 {
		goto j
	}
	if uint32((ar&223-65)&255) <= 25 {
		goto j
	}
	as = 1
r:
	if uint32(b) <= uint32(S) {
		k = o
		goto a
	}
	if as != 0 {
		k = o
		goto a
	}
	a8 = b - 1
	at = ap + q
M:
	au = at + 1
	if uint32(b) <= uint32(au) {
		d = au
		goto k
	}
	a9 = a8 - at
	A = au
N:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ba = bO - 9
	if 23 < uint32(ba) {
		d = A
		goto k
	}
	if int32(1)<<(uint(ba)%32)&8388627 == 0 {
		d = A
		goto k
	}
	bb = 1
	bc = a9 - bb
	if bc != 0 {
		a9 = bc
		A = A + bb
		goto N
	}
	d = b
k:
	if uint32(b) <= uint32(d) {
		B = d
		goto s
	}
	T = d
O:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	switch bP - 59 {
	case 0, 2:
		B = T
		goto s
	default:
	}
	av = T + 1
	if uint32(av) < uint32(b) {
		T = av
		goto O
	}
	B = av
s:
	bd = B - d
	r = d + bd
	if uint32(b) <= uint32(r) {
		k = o
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bQ != 59 {
		goto P
	}
	aK = r
Q:
	if uint32(aK) < uint32(b) {
		at = aK
		goto M
	}
	k = o
a:
	bx = k
R:
	return bx
b:
	return 0
e:
	by = aM - 1
	if by != 0 {
		G = ac
		aM = by
		goto x
	}
	goto b
y:
	aN = G - 16
	ac = aN
	I = aN
	goto o
z:
	ac = H
	I = H
	goto o
A:
	ad = J + 17
	l = aP
	ae = 12
	n = aQ
S:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if af == 0 {
		N = l
		O = n
		goto f
	}
	if ae == 0 {
		N = l
		O = n
		goto f
	}
	if n != af {
		goto T
	}
U:
	ag = 1
	aR = l + ag
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aS != 0 {
		ad = ad + ag
		l = aR
		ae = ae - ag
		n = aS
		goto S
	}
	aT = aR
	goto B
T:
	bF = Fn27806(m, n)
	a = m.M
	bG = Fn27806(m, af)
	a = m.M
	if bF != bG {
		N = l
		O = n
		goto f
	}
	goto U
E:
	bx = 0
	goto R
H:
	ao = 1
	goto p
V:
	ao = 0
	goto p
i:
	a0 = 1
	a1 = aZ - a0
	if a1 != 0 {
		am = am + a0
		aZ = a1
		goto I
	}
	goto V
K:
	as = 1
	goto r
W:
	as = 0
	goto r
j:
	a6 = 1
	a7 = a5 - a6
	if a7 != 0 {
		aq = aq + a6
		a5 = a7
		goto L
	}
	goto W
P:
	s = r + 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if bR != 34 {
		goto X
	}
	bk = 0
	j = Fn9485(m, (b-s)&-8+24)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	V = j + 16
	ax = r + 2
	if uint32(b) <= uint32(ax) {
		h = ax
		f = bk
		goto c
	}
	D = ax
	ay = bk
Y:
	az = 0
Z:
	aA = D + az
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bl == 34 {
		e = aA
		goto t
	}
	if bl == 92 {
		e = aA
		goto t
	}
	bm = az + 1
	if b-D != bm {
		az = bm
		goto Z
	}
	e = b
t:
	aB = e - D
	if aB != 0 {
		goto aa
	}
ab:
	v = aB + ay
	if uint32(b) <= uint32(e) {
		goto ac
	}
	aC = e + 1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bY != 92 {
		h = aC
		f = v
		goto c
	}
	if uint32(b) <= uint32(aC) {
		goto ad
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(v+V))) = uint8(b0)
	bn = v + 1
	aD = e + 2
	if uint32(aD) < uint32(b) {
		D = aD
		ay = bn
		goto Y
	}
	h = aD
	f = bn
c:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(f+V))) = uint8(b1)
	if uint32(b) <= uint32(h) {
		w = h
		i = j
		E = f
		goto m
	}
	W = h
	bo = b - h
ae:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if b2 == 59 {
		w = W
		i = j
		E = f
		goto m
	}
	bp = 1
	bq = bo - bp
	if bq != 0 {
		W = W + bp
		bo = bq
		goto ae
	}
	w = b
	i = j
	E = f
m:
	if bd != 7 {
		Z = w
		F = i
		goto d
	}
	br = 8479954
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bs != 0 {
		goto af
	}
	bv = br
ag:
	X = bv
	Y = 0
n:
	b6 = Fn27806(m, Y)
	a = m.M
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	b8 = Fn27806(m, b7)
	a = m.M
	if b6-b8 != 0 {
		Z = w
		F = i
		goto d
	}
	if E != 0 {
		goto ah
	}
ai:
	k = i
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	Fn9438(m, F)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto l
	}
	aK = Z
	goto Q
u:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(bh+17))) = uint8(b3)
	w = t
	i = g
	E = C + 1
	goto m
X:
	if uint32(b) <= uint32(s) {
		t = s
		goto v
	}
	U = s
	be = a8 - B
aj:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bS == 59 {
		t = U
		goto v
	}
	bf = 1
	bg = be - bf
	if bg != 0 {
		U = U + bf
		be = bg
		goto aj
	}
	t = b
v:
	u = t - s
	g = Fn9485(m, u&-8+24)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	aw = g + 16
	if u != 0 {
		goto ak
	}
al:
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(u+aw))) = uint8(bU)
	if u != 0 {
		goto am
	}
an:
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bW)
	Z = t
	F = g
	goto d
l:
	return 0
ak:
	base.MemoryCopy(m, aw, s, u)
	goto al
am:
	C = t - B - 2
ao:
	bh = C + g
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bh+16))))
	bi = bV - 9
	if 23 < uint32(bi) {
		goto u
	}
	if int32(1)<<(uint(bi)%32)&8388627 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	bj = C - 1
	if bj != -1 {
		C = bj
		goto ao
	}
	goto an
aa:
	base.MemoryCopy(m, ay+V, D, aB)
	goto ab
ac:
	h = e
	f = v
	goto c
ad:
	bZ = 92
	*(*uint8)(unsafe.Add(a, uint32(v+V))) = uint8(bZ)
	h = aC
	f = v + 1
	goto c
af:
	aE = d + 1
	x = br
	aF = 6
	y = bs
ap:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aG == 0 {
		X = x
		Y = y
		goto n
	}
	if aF == 0 {
		X = x
		Y = y
		goto n
	}
	if y != aG {
		goto aq
	}
ar:
	aH = 1
	bt = x + aH
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bu != 0 {
		aE = aE + aH
		x = bt
		aF = aF - aH
		y = bu
		goto ap
	}
	bv = bt
	goto ag
aq:
	b4 = Fn27806(m, y)
	a = m.M
	b5 = Fn27806(m, aG)
	a = m.M
	if b4 != b5 {
		X = x
		Y = y
		goto n
	}
	goto ar
ah:
	aI = 0
as:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+i+16))))
	if aJ != 9 {
		goto at
	}
w:
	bw = aI + 1
	if E != bw {
		aI = bw
		goto as
	}
	goto ai
at:
	if base.B2i32(aJ != 127)&base.B2i32(31 < uint32(aJ)) == 0 {
		Z = w
		F = i
		goto d
	}
	goto w
	goto w
}
func Fn2203(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ah, ai, aj, ak, aA, g, O, x, d, y, al, P, z, e, A, Q int32
	var B, C, am, an, ao, ap, D, E, F, G, aq, ar, as, at, H, I int32
	var J, K, au, av, aw, L, h, i, b, j, R, k, f, l, S, n int32
	var o, p, q, r, s, t, u, v, w, N, ax, ay, aB, c, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, az, aC int32
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = 3
	y = base.I32_rotl(ak+aA+(g&(O^x)^O), d)
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = 7
	z = base.I32_rotl(O+ai+(y&(g^x)^x), P)
	e = 11
	A = base.I32_rotl(x+aj+(z&(y^g)^g), e)
	Q = 19
	B = base.I32_rotl(g+ah+(A&(y^z)^y), Q)
	C = base.I32_rotl(y+al+(B&(z^A)^z), d)
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	D = base.I32_rotl(z+ap+(C&(B^A)^A), P)
	E = base.I32_rotl(A+ao+(D&(B^C)^B), e)
	F = base.I32_rotl(B+an+(E&(D^C)^C), Q)
	G = base.I32_rotl(C+am+(F&(E^D)^D), d)
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	H = base.I32_rotl(D+at+(G&(E^F)^E), P)
	I = base.I32_rotl(E+as+(H&(F^G)^F), e)
	J = base.I32_rotl(F+ar+(I&(H^G)^G), Q)
	K = base.I32_rotl(G+aq+(J&(H^I)^H), d)
	au = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	L = base.I32_rotl(H+aw+(K&(I^J)^I), P)
	h = base.I32_rotl(I+av+(L&(J^K)^J), e)
	i = base.I32_rotl(J+au+(h&(K^L)^K), Q)
	b = 1518500249
	j = base.I32_rotl(ak+K+(i&(h|L)|h&L)+b, d)
	R = 5
	k = base.I32_rotl(L+al+(j&(h|i)|h&i)+b, R)
	f = 9
	l = base.I32_rotl(h+am+(k&(i|j)|i&j)+b, f)
	S = 13
	n = base.I32_rotl(i+aq+(l&(k|j)|k&j)+b, S)
	o = base.I32_rotl(ai+j+(n&(k|l)|k&l)+b, d)
	p = base.I32_rotl(k+ap+(o&(l|n)|l&n)+b, R)
	q = base.I32_rotl(l+at+(p&(n|o)|n&o)+b, f)
	r = base.I32_rotl(n+aw+(q&(p|o)|p&o)+b, S)
	s = base.I32_rotl(aj+o+(r&(p|q)|p&q)+b, d)
	t = base.I32_rotl(p+ao+(s&(q|r)|q&r)+b, R)
	u = base.I32_rotl(q+as+(t&(r|s)|r&s)+b, f)
	v = base.I32_rotl(r+av+(u&(t|s)|t&s)+b, S)
	w = base.I32_rotl(ah+s+(v&(t|u)|t&u)+b, d)
	N = base.I32_rotl(t+an+(w&(u|v)|u&v)+b, R)
	ax = base.I32_rotl(u+ar+(N&(v|w)|v&w)+b, f)
	ay = base.I32_rotl(v+au+(ax&(N|w)|N&w)+b, S)
	aB = ay ^ ax
	c = 1859775393
	T = base.I32_rotl(ak+w+(aB^N)+c, d)
	U = base.I32_rotl(N+am+(T^aB)+c, f)
	V = base.I32_rotl(ax+al+(U^(T^ay))+c, e)
	W = 15
	X = base.I32_rotl(ay+aq+(U^T^V)+c, W)
	Y = base.I32_rotl(aj+T+(V^U^X)+c, d)
	Z = base.I32_rotl(U+as+(X^V^Y)+c, f)
	aa = base.I32_rotl(V+ao+(Z^(X^Y))+c, e)
	ab = base.I32_rotl(X+av+(Z^Y^aa)+c, W)
	ac = base.I32_rotl(ai+Y+(aa^Z^ab)+c, d)
	ad = base.I32_rotl(Z+at+(ab^aa^ac)+c, f)
	ae = base.I32_rotl(aa+ap+(ad^(ab^ac))+c, e)
	af = base.I32_rotl(ab+aw+(ad^ac^ae)+c, W)
	ag = base.I32_rotl(ah+ac+(ae^ad^af)+c, d)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag + aA
	az = base.I32_rotl(ad+ar+(af^ae^ag)+c, f)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + az
	aC = base.I32_rotl(ae+an+(af^ag^az)+c, e)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x + aC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + base.I32_rotl(af+au+(az^ag^aC)+c, W)
	return
}
func Fn2529(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, bs, D, P, bt, Q, bu, bv, at, au, bw, R, S, c, bx, by int32
	var av, aw, bz, s, b, ax, ay, az, aA, aB, aC, bA, E, F, bB, aD int32
	var aE, bC, aF, G, aG, bD, bE, aH, T, H, aI, d, k, aJ, U, aK int32
	var aL, bF, aM, V, aN, W, aO, aP, bG, aQ, X, bH, bI, Y, aR, aS int32
	var aT, bJ, aU, bK, Z, t, bL, aa, ab, ac, aV, aW, aX, ad, aY, ae int32
	var aZ, af, bM, g, a0, i, ag, j, a1, a2, a3, o, ah, I, bN, p int32
	var a4, bO, bP, a5, bQ, a6, ai, aj, ak, al, a7, bR, am, a8, an, l int32
	var u, bS, bT, a9, ba, bU, bV, bb, q, ao, J, r, v, bW, bc, bX int32
	var w, x, bY, bd, bZ, K, b0, b1, be, h, ap, n, y, bf, bg, b2 int32
	var aq, b3, bh, bi, b4, ar, b5, as, b6, bj, f, e, z, b7, bk, b8 int32
	var A, B, b9, bl, ca, bm, bn, L, N, O, bo, bp, bq, br, cb int32
	C = 0
	bs = m.G0
	D = bs - 16
	m.G0 = D
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(P-5) <= 4294967292 {
		goto t
	}
	Q = l0 + 48
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bu == 6 {
		goto u
	}
	at = 1
	au = Fn9542(m, Q, at)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if au == 0 {
		bm = Q
		bn = at
		goto j
	}
	R = au
v:
	S = l0 - -64
	c = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bx == 6 {
		goto w
	}
	av = 2
	aw = Fn9542(m, S, av)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if aw == 0 {
		bm = S
		bn = av
		goto j
	}
	s = aw
x:
	b = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ax = 9355702
	if P == 2 {
		goto y
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ay == 3 {
		E = 1
		goto k
	}
	az = 2
	if ay != az {
		goto z
	}
	E = 0
k:
	if P != 4 {
		T = ax
		H = E
		goto l
	}
	F = l0 + 96
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bB != 6 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	if aF != 0 {
		G = aF
		goto m
	}
	aH = 0
B:
	T = aH + 16
	H = E
l:
	aI = 16
	d = R + aI
	k = s + aI
	if l2 != 0 {
		goto h
	}
	aJ = 0
	if c == aJ {
		goto C
	}
	U = aJ
D:
	aK = d + U
	aL = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	if aL < 0 {
		goto n
	}
	if aL == 13 {
		goto E
	}
F:
	aM = U + 1
	if c != aM {
		U = aM
		goto D
	}
	V = c
o:
	if V < 0 {
		goto h
	}
	aN = 0
	if b == aN {
		goto G
	}
	W = aN
H:
	aO = k + W
	aP = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	if aP < 0 {
		goto p
	}
	if aP == 13 {
		goto I
	}
J:
	aQ = W + 1
	if b != aQ {
		W = aQ
		goto H
	}
	X = b
q:
	if X < 0 {
		goto h
	}
	switch b {
	case 0:
		J = d
		goto i
	case 1:
		goto K
	default:
	}
	if uint32(c) < uint32(b) {
		goto f
	}
	Y = c + d
	if base.B2i32(8 < uint32(b))&base.B2i32(1024 <= uint32(c)) == 0 {
		goto L
	}
	af = 0
	bM = m.G0
	g = bM - 1024
	m.G0 = g
	a0 = b - 1
	if uint32(Y-d) <= uint32(a0) {
		goto M
	}
	i = b + 1
	ag = -1024
N:
	j = g + ag
	*(*int32)(unsafe.Add(a, uint32(j+1052))) = i
	*(*int32)(unsafe.Add(a, uint32(j+1048))) = i
	*(*int32)(unsafe.Add(a, uint32(j+1044))) = i
	*(*int32)(unsafe.Add(a, uint32(j+1040))) = i
	*(*int32)(unsafe.Add(a, uint32(j+1036))) = i
	*(*int32)(unsafe.Add(a, uint32(j+1032))) = i
	*(*int32)(unsafe.Add(a, uint32(j+1028))) = i
	*(*int32)(unsafe.Add(a, uint32(j+1024))) = i
	a1 = ag + 32
	if a1 != 0 {
		ag = a1
		goto N
	}
	a2 = 3
	a3 = b & a2
	if uint32(a2) <= uint32(a0) {
		goto O
	}
	aj = af
P:
	ak = b - aj
	al = k + aj
	a7 = a3
Q:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*int32)(unsafe.Add(a, uint32(g+bR<<2))) = ak
	am = 1
	a8 = a7 - am
	if a8 != 0 {
		ak = ak - am
		al = al + am
		a7 = a8
		goto Q
	}
R:
	an = Y - b
	if uint32(an) < uint32(d) {
		goto S
	}
	l = d
T:
	u = 0
U:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(k+u))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l+u))))
	if bS != bT {
		goto V
	}
	a9 = u + 1
	if b != a9 {
		u = a9
		goto U
	}
	q = l
e:
	m.G0 = g + 1024
	ao = q
W:
	if ao != 0 {
		J = ao
		goto i
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = D + 16
	return
r:
	Fn9525(m, br, bp, 0, bq, bo)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto c
t:
	Fn9524(m, 2, 4)
	a = m.M
	bt = m.ExcPending
	if bt == 0 {
		bo = C
		bp = C
		bq = C
		br = 1
		goto r
	}
a:
	return
g:
	bo = L
	bp = N
	bq = O
	br = 9
	goto r
j:
	L = bm
	N = bn
	O = 4
	goto g
u:
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = bv
	goto v
w:
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	s = by
	goto x
y:
	T = ax
	H = C
	goto l
z:
	aA = 3
	aB = l0 + 80
	aC = Fn9545(m, aB, aA)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if aC == 2 {
		L = aB
		N = aA
		O = az
		goto g
	}
	E = base.B2i32(aC != 0)
	goto k
m:
	aG = 16
	bD = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bE = Fn27955(m, G+aG)
	a = m.M
	if bD == bE {
		aH = G
		goto B
	}
	L = F
	N = 4
	O = aG
	goto g
A:
	aD = 4
	aE = Fn9542(m, F, aD)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if aE != 0 {
		G = aE
		goto m
	}
	L = F
	N = aD
	O = 16
	goto g
h:
	K = 0
	b0 = Fn2538(m, d, c, k, b, K, D+12, l2, K, T)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 < 0 {
		goto X
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if be <= 0 {
		e = K
		goto d
	}
	if c == 0 {
		e = K
		goto d
	}
	h = 0
	ap = be
Y:
	n = h + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h+d))))
	if uint32((y+11)&255) < 205 {
		f = n
		goto b
	}
	if n == c {
		f = n
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(n+d))))
	bg = base.I32_extend8_s(bf)
	if y&240 == 224 {
		goto Z
	}
	if uint32(y) <= 223 {
		goto aa
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bf)>>4))+uint32(_consts[0]))))
	if int32(uint32(b4)>>(uint(y&7)%32))&1 == 0 {
		f = n
		goto b
	}
	ar = h + 2
	if c == ar {
		goto ab
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(ar+d))))
	if -65 < b5 {
		f = ar
		goto b
	}
	as = h + 3
	if c == as {
		goto ac
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(as+d))))
	if b6 < -64 {
		goto ad
	}
	bj = as
ae:
	f = bj
b:
	if uint32(ap) < 2 {
		e = f
		goto d
	}
	if uint32(f) < uint32(c) {
		h = f
		ap = ap - 1
		goto Y
	}
	e = f
d:
	if H != 0 {
		goto af
	}
	A = c - e
	B = Fn9485(m, A&-8+24)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	bl = B + 16
	if A != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(A+bl))) = uint8(ca)
	goto c
C:
	V = c
	goto o
n:
	V = -1
	goto o
E:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aK+1))))
	if bF == 10 {
		goto n
	}
	goto F
G:
	X = b
	goto q
p:
	X = -1
	goto q
I:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aO+1))))
	if bG == 10 {
		goto p
	}
	goto J
i:
	r = J - d
	if H != 0 {
		goto ai
	}
	w = c - r
	x = Fn9485(m, w&-8+24)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	bd = x + 16
	if w != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(w+bd))) = uint8(bZ)
	goto c
K:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	bI = Fn27941(m, d, bH, c)
	a = m.M
	ao = bI
	goto W
L:
	if c-b < 0 {
		goto f
	}
	aR = b - 2
	aS = Y - b
	aT = 1
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(s)+16)))
	aU = b - aT
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(k+aU))))
	Z = d
al:
	t = Fn27941(m, Z, bJ, aS+aT-Z)
	a = m.M
	if t == 0 {
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(t+aU))))
	if bL == bK {
		goto am
	}
an:
	aZ = t + 1
	if uint32(aZ) <= uint32(aS) {
		Z = aZ
		goto al
	}
	goto f
am:
	aa = 0
	if aR == aa {
		ae = aa
		goto s
	}
	ab = s + 17
	ac = t + 1
	aV = aR
ao:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aW == aX {
		goto ap
	}
	ae = aW - aX
s:
	if ae == 0 {
		J = t
		goto i
	}
	goto an
ap:
	ad = 1
	aY = aV - ad
	if aY != 0 {
		ab = ab + ad
		ac = ac + ad
		aV = aY
		goto ao
	}
	ae = aa
	goto s
M:
	q = af
	goto e
O:
	o = b
	ah = af
aq:
	I = k + ah
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	p = 2
	*(*int32)(unsafe.Add(a, uint32(g+bN<<(uint(p)%32)))) = o
	a4 = 1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(I+a4))))
	*(*int32)(unsafe.Add(a, uint32(g+bO<<(uint(p)%32)))) = o - a4
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(I+p))))
	*(*int32)(unsafe.Add(a, uint32(g+bP<<(uint(p)%32)))) = o - p
	a5 = 3
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(I+a5))))
	*(*int32)(unsafe.Add(a, uint32(g+bQ<<(uint(p)%32)))) = o - a5
	a6 = 4
	ai = ah + a6
	if b&-4 != ai {
		o = o - a6
		ah = ai
		goto aq
	}
	if a3 == 0 {
		goto R
	}
	aj = ai
	goto P
S:
	q = 0
	goto e
ar:
	q = ba
	goto e
V:
	if b == u {
		goto as
	}
	ba = 0
	if l == an {
		q = ba
		goto e
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l+b))))
	bV = *(*int32)(unsafe.Add(a, uint32(g+bU<<2)))
	bb = l + bV
	if uint32(bb) <= uint32(an) {
		l = bb
		goto T
	}
	goto ar
as:
	q = l
	goto e
ai:
	v = Fn9485(m, r&-8+24)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	bc = v + 16
	if r != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(r+bc))) = uint8(bX)
	goto c
at:
	base.MemoryCopy(m, bc, d, r)
	goto au
aj:
	base.MemoryCopy(m, bd, J, w)
	goto ak
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
Z:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(y&15)+uint32(_consts[1]))))
	if int32(uint32(b2)>>(uint(int32(uint32(bg&224)>>5))%32))&1 == 0 {
		f = n
		goto b
	}
	aq = h + 2
	if c == aq {
		goto av
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(aq+d))))
	if b3 < -64 {
		goto aw
	}
	bh = aq
ax:
	f = bh
	goto b
av:
	e = c
	goto d
aw:
	bh = h + 3
	goto ax
aa:
	if bg < -64 {
		goto ay
	}
	bi = n
az:
	f = bi
	goto b
ay:
	bi = h + 2
	goto az
ab:
	e = c
	goto d
ac:
	e = c
	goto d
ad:
	bj = h + 4
	goto ae
af:
	z = Fn9485(m, e&-8+24)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	bk = z + 16
	if e != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(e+bk))) = uint8(b8)
	goto c
aA:
	base.MemoryCopy(m, bk, d, e)
	goto aB
ag:
	base.MemoryCopy(m, bl, e+d, A)
	goto ah
}
func Fn2551(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, aK, b, aL, G, aM, u, aN, aO, H, I, aP, v, w, aQ, aR int32
	var aS, J, K, aT, x, y, L, aU, aV, N, aW, aX, z, O, aY, aZ int32
	var a0, a1, P, Q, R, S, T, a2, a3, a4, n, A, U, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, l, bg, V, bh, bi, W, bj, bk int32
	var bl, bm, bn, bo, o, bp, bq, br, X, B, Y, bs, e, bt, bu, bv int32
	var bw, p, bx, by, bz, bA, bB, h, Z, bC, i, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, aa, bP, bQ, bR, ab, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, f, b5, b6, g, b7, C, b8 int32
	var ac, q, D, b9, ad, ca, cb, ae, r, af, cc, j, k, ag, cd, E int32
	var ah, ai, ce, aj, cf, ak, al, am, s, an, t, ao, ap, aq, ar, as int32
	var at, c, d, au, av, aw, ax, ay, az, aA, aB, aC, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, aD, aE, aF, aG, aH, aI, ct int32
	var cu, cv, cw, cx, cy, aJ, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a9, bj, bm, bq, bx, bE, bG, bV, bX, bZ, b1, b3, cg, cm, co, cq
	F = 0
	aK = m.G0
	b = aK - 2480
	m.G0 = b
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aL != 4 {
		goto g
	}
	u = l0 + 48
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aN == 6 {
		goto h
	}
	H = 1
	I = Fn9542(m, u, H)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if I == 0 {
		aD = H
		aE = u
		goto d
	}
	v = I
i:
	w = l0 - -64
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aR == 6 {
		goto j
	}
	J = 2
	K = Fn9542(m, w, J)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if K == 0 {
		aD = J
		aE = w
		goto d
	}
	x = K
k:
	y = l0 + 80
	L = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aU == 4 {
		goto l
	}
	N = 3
	aW = Fn9548(m, y, b+2476, N)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		P = N
		Q = y
		goto m
	}
n:
	z = l0 + 96
	O = 4
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aY == O {
		goto o
	}
	a0 = Fn9548(m, z, b+2472, 4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto e
	}
	P = O
	Q = z
m:
	R = P
	S = Q
	T = 9
p:
	aF = T
	aG = R
	aH = S
	aI = 0
q:
	Fn9525(m, aF, aG, 0, aI, aH)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
b:
	m.G0 = b + 2480
	return
d:
	aF = 9
	aG = aD
	aH = aE
	aI = 4
	goto q
e:
	Fn2371(m, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if L == 0 {
		goto r
	}
	if 157 <= uint32(L) {
		goto s
	}
	n = x + 16
t:
	A = 0
	U = Fn25527(m, b+1640, n, A, A, A)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn25540(m, U)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a9 = Fn25523(m, U)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a8 == 0 {
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+2476))
	if 4 <= uint32(bc) {
		goto v
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+2472))
	if 4 <= uint32(be) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = 0
	l = b + 2404
	bg = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(l))) = 24307284
	V = v + 16
	if V != 0 {
		goto x
	}
y:
	Fn23844(m, b+2168, l, b+2468)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+2468))
	if 0 < W {
		goto z
	}
	o = Fn25405(m, 528)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if o != 0 {
		goto A
	}
B:
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = Fn9485(m, (b5-int32(uint32(b6^-1)>>30)&1)<<4 - -64)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(g))) = aJ
	C = g + 16
	Fn11593(m, C, f)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = ac
	q = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if q == ac {
		goto c
	}
	D = g + 48
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if b9&2 == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if ad == 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, _consts[3]))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+ad)))
	ae = cb
C:
	r = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = r + q<<4
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cc != 1 {
		goto D
	}
	am = q & 3
	if am != 0 {
		goto E
	}
	as = D
	at = r
F:
	if uint32((q-1)&268435455) < 3 {
		goto c
	}
	c = as
	d = at
G:
	cB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cC
	au = 24
	cD = *(*int64)(unsafe.Add(a, uint32(d+au)))
	*(*int64)(unsafe.Add(a, uint32(c+au))) = cD
	av = 16
	cE = *(*int64)(unsafe.Add(a, uint32(d+av)))
	*(*int64)(unsafe.Add(a, uint32(c+av))) = cE
	aw = 40
	cF = *(*int64)(unsafe.Add(a, uint32(d+aw)))
	*(*int64)(unsafe.Add(a, uint32(c+aw))) = cF
	ax = 32
	cG = *(*int64)(unsafe.Add(a, uint32(d+ax)))
	*(*int64)(unsafe.Add(a, uint32(c+ax))) = cG
	ay = 48
	cH = *(*int64)(unsafe.Add(a, uint32(d+ay)))
	*(*int64)(unsafe.Add(a, uint32(c+ay))) = cH
	az = 56
	cI = *(*int64)(unsafe.Add(a, uint32(d+az)))
	*(*int64)(unsafe.Add(a, uint32(c+az))) = cI
	aA = -64
	aB = d - aA
	if aB != af {
		c = c - aA
		d = aB
		goto G
	}
c:
	if g != 0 {
		goto H
	}
	aC = 25536356
I:
	*(*int64)(unsafe.Add(a, uint32(aC))) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 25537024
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
J:
	cg = Fn25523(m, b+2352)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn23861(m, b+2328)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn23861(m, b+2316)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn23744(m, b+2304)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn23854(m, b+2280)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = Fn23435(m, b+2196)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = Fn23435(m, b+2184)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn26647(m, l)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
g:
	G = 4
	Fn9524(m, G, G)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		R = F
		S = F
		T = 1
		goto p
	}
a:
	return
h:
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aO
	goto i
j:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	x = aS
	goto k
l:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = aV
	goto n
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = aZ
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156
	Fn9533(m, 2, 8517959, b+16)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto b
r:
	a3 = Fn2382(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	n = a3
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn9533(m, 2, 8890938, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
v:
	Fn9533(m, 3, 9081541, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
w:
	Fn9533(m, 4, 9114085, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
x:
	Fn26707(m, l, V, aQ)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto y
z:
	bj = 25536368
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	bl = 1
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(bl)
	bm = 25536364
	bn = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	Fn2376(m, W, 8642736)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = bn
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(bk)
	goto J
A:
	bq = Fn24035(m, b+56)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	X = b + 56
	B = 0
	Y = Fn25527(m, b+20, n, B, B, B)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	e = Fn24035(m, b+584)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+520)) = 0
	Fn23581(m, e+8, b+64)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn23581(m, e+240, b+296)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(X)+480))
	*(*int32)(unsafe.Add(a, uint32(e)+480)) = bw
	cu = *(*int64)(unsafe.Add(a, uint32(X)+472))
	*(*int64)(unsafe.Add(a, uint32(e)+472)) = cu
	p = e + 484
	bx = Fn25531(m, p, b+540)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn25530(m, p, Y)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn25530(m, e+192, p)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn25530(m, e+424, p)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	h = b + 2168
	Z = b + 1112
	Fn24036(m, Z, b+584)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	i = b + 1120
	bD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bD
	cv = *(*int64)(unsafe.Add(a, uint32(h)+4))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = cv
	bE = Fn23427(m, b+1136, b+2184)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn23427(m, b+1148, b+2196)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.MemoryCopy(m, b+1160, b+2208, int32(69))
	Fn23852(m, b+1232, b+2280)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(h)+128))
	*(*int64)(unsafe.Add(a, uint32(i)+128)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(h)+120))
	*(*int64)(unsafe.Add(a, uint32(i)+120)) = cx
	Fn23741(m, b+1256, b+2304)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn23858(m, b+1268, b+2316)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn23858(m, b+1280, b+2328)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)+180))
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = bM
	cy = *(*int64)(unsafe.Add(a, uint32(h)+172))
	*(*int64)(unsafe.Add(a, uint32(i)+172)) = cy
	Fn25530(m, b+1304, b+2352)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+472)) = uint8(bO)
	aa = b + 1596
	Fn25530(m, b+1304, aa)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn25530(m, b+1536, aa)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+2476))
	ab = b + 1640
	Fn24036(m, ab, b+1112)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+476)) = bR
	bT = *(*int32)(unsafe.Add(a, uint32(b)+2472))
	Fn24036(m, o, b+1640)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+480)) = bT
	bV = Fn24037(m, b+1640)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = Fn24037(m, b+1112)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn24037(m, b+584)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn25523(m, Y)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = Fn2552(m, b+56)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto B
f:
	ae = f + 32
	goto C
D:
	j = D
	k = r
K:
	ag = 4
	cd = *(*int32)(unsafe.Add(a, uint32(k+ag)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = 8
	ai = *(*int32)(unsafe.Add(a, uint32(k+ah)))
	*(*int32)(unsafe.Add(a, uint32(j+ah))) = ai
	*(*int32)(unsafe.Add(a, uint32(j+ag))) = cd
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if ai&65280 != 0 {
		goto L
	}
M:
	aj = 12
	cf = *(*int32)(unsafe.Add(a, uint32(k+aj)))
	*(*int32)(unsafe.Add(a, uint32(j+aj))) = cf
	ak = 16
	al = k + ak
	if al != af {
		j = j + ak
		k = al
		goto K
	}
	goto c
L:
	ce = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ce + 1
	goto M
E:
	s = D
	an = am
	t = r
N:
	cz = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(s))) = cA
	ao = 16
	ap = s + ao
	aq = t + ao
	ar = an - 1
	if ar != 0 {
		s = ap
		an = ar
		t = aq
		goto N
	}
	as = ap
	at = aq
	goto F
H:
	aC = g
	goto I
}
func Fn2668(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, ah, b, ai, aj, L, ak, u, al, am, N, O, an, v, w, P int32
	var ao, ap, Q, aq, ar, x, R, S, T, as, U, y, at, j, k, au int32
	var av, aw, ax, ay, az, d, z, aA, e, aB, V, aC, A, aD, aE, aF int32
	var aG, aH, aI, aJ, l, B, W, aK, aL, aM, aN, aO, aP, aQ, o, aR int32
	var X, C, f, aS, Y, h, D, aT, p, aU, aV, aW, aX, aY, aZ, Z int32
	var a0, aa, a1, ab, E, a2, a3, a4, a5, a6, a7, a8, a9, F, ba, c int32
	var bb, bc, bd, n, be, bf, G, bg, bh, bi, H, bj, bk, bl, I, bm int32
	var bn, bo, J, bp, bq, br, bs, ac, bt, bu, bv, ad, bw, bx, by, bz int32
	var bA, bB, bC, ae, bD, bE, bF, af, bG, bH, q, r, s, t, bI, i int32
	var bJ, bK int32
	var ag, K int64
	_, _, _, _, _, _, _, _, _ = au, aD, aO, bc, bh, bk, bn, bG, bJ
	g = 0
	ah = m.G0
	b = ah - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 24307284
	ai = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(ai)
	Fn2371(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L&-2 != 2 {
		goto k
	}
	u = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al == 6 {
		goto l
	}
	N = 1
	O = Fn9542(m, u, N)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if O != 0 {
		v = O
		goto g
	}
	q = 9
	r = u
	s = N
	t = 4
d:
	Fn9525(m, q, s, 0, t, r)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	i = -1
c:
	bJ = Fn26647(m, b+140)
	a = m.M
	bK = m.ExcPending
	if bK == 0 {
		m.G0 = b + 208
		return i
	}
a:
	return 0
k:
	Fn9524(m, 2, 3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	q = 1
	r = g
	s = g
	t = g
	goto d
g:
	w = l0 - -64
	P = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao == 4 {
		goto m
	}
	Q = 2
	aq = Fn9548(m, w, b+204, Q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto h
	}
	q = 9
	r = w
	s = Q
	t = g
	goto d
l:
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	v = am
	goto g
h:
	if L == 2 {
		j = g
		k = 0
		goto e
	}
	x = l0 + 80
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if R != 6 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if U != 0 {
		y = U
		goto i
	}
	j = g
	k = 0
e:
	if 157 <= uint32(P) {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = d - 16
	Fn2371(m, z)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = d - 8
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB != 0 {
		goto p
	}
	if k == 0 {
		goto f
	}
	if j == 0 {
		goto f
	}
	A = d - 12
	aD = Fn2390(m, b+140, k, j, A)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, _consts[6])) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if aG <= 0 {
		goto f
	}
	Fn2379(m, z, 9172919)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	i = -1
	goto c
m:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ap
	goto h
i:
	at = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = at
	k = y + 16
	goto e
n:
	if R == 1 {
		j = g
		k = 0
		goto e
	}
	S = 3
	T = Fn9542(m, x, S)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if T != 0 {
		y = T
		goto i
	}
	q = 9
	r = x
	s = S
	t = 5
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = 156
	au = Fn11843(m, b+32, 0, 8517996, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn2376(m, 1, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	i = -1
	goto c
p:
	V = 0
	Fn11869(m, V, 8905503, V)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	i = -1
	goto c
f:
	if P != 0 {
		goto q
	}
	aI = Fn2382(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	l = aI
r:
	B = 0
	W = Fn25527(m, b+32, l, B, B, B)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn25540(m, W)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aO = Fn25523(m, W)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aN == 0 {
		goto s
	}
	o = Fn2383(m, l)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if o != 0 {
		goto t
	}
	X = l
u:
	C = 0
	f = Fn25527(m, b+104, X, C, C, C)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+204))
	switch Y {
	case 0:
		goto v
	default:
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 9:
		goto A
	case 14:
		goto B
	case 15:
		goto C
	}
	bA = Fn23916(m, f, Y, d-12)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
b:
	if o != 0 {
		goto D
	}
E:
	ae = d - 12
	bD = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, _consts[6])) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 0 < bE {
		goto F
	}
	af = 0
G:
	bG = Fn25523(m, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	i = af
	goto c
q:
	l = v + 16
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Fn9533(m, 1, 8890938, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	i = -1
	goto c
t:
	X = o
	goto u
C:
	by = Fn22935(m, f, 1, d-12)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	goto b
B:
	bw = Fn22935(m, f, 0, d-12)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	goto b
z:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	bp = Fn25546(m, f, 8520986, J, J, b+32)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if 0 < bp {
		goto H
	}
	ac = Fn25405(m, 268)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if ac != 0 {
		goto I
	}
	ad = 0
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	goto b
y:
	I = Fn25405(m, 268)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if I != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	goto b
x:
	H = Fn25405(m, 268)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if H != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	goto b
w:
	G = Fn25405(m, 268)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if G != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	goto b
A:
	F = Fn25405(m, 268)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if F != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	goto b
v:
	h = d - 12
	D = Fn25405(m, 2436)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if D != 0 {
		goto S
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < aZ {
		goto b
	}
	Z = Fn25405(m, 116)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if Z != 0 {
		ab = Z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	m.T0[a8].(func(*base.Module, int32))(m, p)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
j:
	E = Fn23045(m, ab, D, h)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a3 <= 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	goto b
W:
	aa = Fn25405(m, 116)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if aa == 0 {
		goto T
	}
	ab = aa
	goto j
S:
	p = Fn23027(m, D, f, h)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if aV <= 0 {
		goto W
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	m.T0[aX].(func(*base.Module, int32))(m, p)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+112))
	Fn23803(m, b+140, a4+8, 1, h)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn23046(m, E, h)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto V
Q:
	c = Fn23892(m, F)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = ag
	*(*int32)(unsafe.Add(a, uint32(c))) = 23932984
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = ag
	bc = Fn25528(m, c+128, f)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+172)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = K
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = n
	*(*uint8)(unsafe.Add(a, uint32(c)+262)) = uint8(n)
	*(*uint16)(unsafe.Add(a, uint32(c)+260)) = uint16(n)
	be = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+200)) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 24307284
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = K
	*(*uint8)(unsafe.Add(a, uint32(c)+184)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 7
	Fn24407(m, c, b+140, n, b+32, d-12)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto R
O:
	bh = Fn24411(m, G, 0, f, d-12)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto P
M:
	bk = Fn24411(m, H, 1, f, d-12)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto N
K:
	bn = Fn24411(m, I, 2, f, d-12)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto L
H:
	br = Fn23916(m, f, 1, d-12)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	goto b
I:
	bu = Fn24411(m, ac, 3, f, d-12)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ad = bu
	goto J
D:
	Fn9438(m, o)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto E
F:
	Fn2379(m, z, 8924277)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	af = -1
	goto G
}
func Fn3716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, P, l, d, c, s, j, o, v, ag, w, ah, k, Q, g, p int32
	var h, x, y, z, R, S, A, B, C, T, D, E, U, F, V, G int32
	var H, ai, W, q, b, X, aj, I, Y, J, K, Z, L, aa, N, O int32
	var ak, ab, ac, ad, ae, af, al, am, n, i, e, f, r, t int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = u + P
	if P == 0 {
		goto j
	}
	if uint32(l3) < 2 {
		goto j
	}
	d = u
	c = l2
l:
	s = d + 1
	j = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if j < 0 {
		n = s
		goto c
	}
	if j == 27 {
		goto m
	}
	k = j & 255
	if j == 127 {
		goto g
	}
	if uint32(j) < 33 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Q == 0 {
		goto g
	}
	if s == l {
		goto h
	}
	g = d + 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((p-127)&255) <= 161 {
		n = g
		goto c
	}
	switch Q - 2 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	ac = k*94 + p - 3102
	if uint32(ac) <= 7840 {
		goto p
	}
k:
	ae = -1
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	i = g
b:
	e = i
	f = c + 4
d:
	if uint32(l) <= uint32(e) {
		r = e
		t = f
		goto i
	}
	if uint32(f) < uint32(l2+l3<<2-4) {
		d = e
		c = f
		goto l
	}
	r = e
	t = f
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = l - r
	return (t - l2) >> 2
j:
	r = u
	t = l2
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	r = l
	t = c + 4
	goto i
h:
	goto r
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	i = n
	goto b
s:
	n = d + 2
	goto c
m:
	if l-s < 2 {
		goto h
	}
	o = d + 3
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch ag - 36 {
	case 0:
		goto t
	default:
		goto s
	case 4:
	}
	if v != 66 {
		n = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	e = o
	f = c
	goto d
t:
	if v != 40 {
		goto u
	}
	if o == l {
		goto h
	}
	w = d + 4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	switch ah - 80 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		n = w
		goto c
	}
u:
	if v != 66 {
		n = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = o
	f = c
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	e = w
	f = c
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	e = w
	f = c
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	i = s
	goto b
x:
	af = z << 1 & -4
	al = int32(*(*uint16)(unsafe.Add(a, uint32(af)+uint32(_consts[7]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	am = int32(*(*uint16)(unsafe.Add(a, uint32(af)+uint32(_consts[8]))))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	e = g
	f = c + 8
	goto d
o:
	q = k - 33
	if base.B2i32(q != 1)&base.B2i32(uint32(j) < 38) != 0 {
		goto f
	}
	if k&124 == 44 {
		goto f
	}
	if 109 < uint32(j) {
		goto f
	}
	if q == 7 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	i = g
	goto b
n:
	h = k<<8 | p
	if uint32(h-9335) < 5 {
		goto e
	}
	if uint32(h-9591) < 8 {
		goto e
	}
	if h == 9848 {
		goto e
	}
	if h == 11076 {
		goto e
	}
	if h&32632 == 11080 {
		goto e
	}
	if 1 < uint32(h-11109) {
		goto y
	}
e:
	x = 0
	y = 24
z:
	z = x + y
	R = int32(uint32(z) >> 1)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(z&-2)+uint32(_consts[9]))))
	if uint32(h) < uint32(S) {
		goto A
	}
	if uint32(h) <= uint32(S) {
		goto x
	}
	A = R + 1
	B = y
B:
	if A <= B {
		x = A
		y = B
		goto z
	}
y:
	C = k*94 + p - 3135
	T = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[10]))))
	if T != 0 {
		goto C
	}
	D = 0
	E = 302
D:
	U = D + E
	F = int32(uint32(U) >> 1)
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U&-2)+uint32(_consts[11]))))
	if C < V {
		goto E
	}
	if uint32(C) <= uint32(V) {
		goto F
	}
	G = F + 1
	H = E
G:
	if G <= H {
		D = G
		E = H
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	i = g
	goto b
A:
	A = x
	B = R - 1
	goto B
C:
	W = T
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	i = g
	goto b
F:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[12]))))
	W = ai | 131072
	goto H
E:
	G = D
	H = F - 1
	goto G
f:
	switch q {
	case 0, 7:
		b = base.B2i32(q != 0)
		goto a
	default:
	case 2, 3, 4:
		goto I
	case 11:
		goto J
	case 12:
		goto K
	case 13:
		goto L
	case 14:
		goto M
	case 77:
		goto N
	case 78:
		goto O
	case 79:
		goto P
	case 80:
		goto Q
	case 81:
		goto R
	case 82:
		goto S
	case 83:
		goto T
	case 84:
		goto U
	case 85:
		goto V
	case 86:
		goto W
	case 87:
		goto X
	case 88:
		goto Y
	case 89:
		goto Z
	case 90:
		goto aa
	case 91:
		goto ab
	case 92:
		goto ac
	case 93:
		goto ad
	}
	b = 26
a:
	X = 1
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(X)%32))+uint32(_consts[13]))))
	I = (b+k-aj)*94 + (p - 33) + 5734
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(I<<(uint(X)%32))+uint32(_consts[10]))))
	if Y != 0 {
		goto ae
	}
	J = 0
	K = 302
af:
	Z = J + K
	L = int32(uint32(Z) >> 1)
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z&-2)+uint32(_consts[11]))))
	if uint32(I) < uint32(aa) {
		goto ag
	}
	if uint32(I) <= uint32(aa) {
		goto ah
	}
	N = L + 1
	O = K
ai:
	if N <= O {
		J = N
		K = O
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	i = g
	goto b
I:
	b = q
	goto a
ad:
	b = 25
	goto a
ac:
	b = 24
	goto a
ab:
	b = 23
	goto a
aa:
	b = 22
	goto a
Z:
	b = 21
	goto a
Y:
	b = 20
	goto a
X:
	b = 19
	goto a
W:
	b = 18
	goto a
V:
	b = 17
	goto a
U:
	b = 16
	goto a
T:
	b = 15
	goto a
S:
	b = 14
	goto a
R:
	b = 13
	goto a
Q:
	b = 12
	goto a
P:
	b = 11
	goto a
O:
	b = 10
	goto a
N:
	b = 9
	goto a
M:
	b = 8
	goto a
L:
	b = 7
	goto a
K:
	b = 6
	goto a
J:
	b = 5
	goto a
ae:
	ab = Y
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	i = g
	goto b
ah:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[12]))))
	ab = ak | 131072
	goto aj
ag:
	N = J
	O = L - 1
	goto ai
p:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[14]))))
	if ad != 0 {
		ae = ad
		goto q
	}
	goto k
	goto k
}
func Fn3719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, w, aa, ab, ac, ad, ae, af, D, bm, bn, ag, ah, ai, aj, E int32
	var ak, al, j, g, c, d, F, f, am, bo, bp, bq, an, ao, ap, aq int32
	var ar, as, at, G, br, bs, au, av, x, aw, bt, bu, bv, y, H, ax int32
	var bw, I, bx, ay, J, k, b, az, by, z, aA, K, bz, L, aB, aC int32
	var aD, A, B, C, bA, bB, aE, l, n, bC, bD, bE, bF, aF, o, aG int32
	var aH, aI, N, aJ, e, bG, O, aK, aL, aM, aN, aO, aP, P, bH, bI int32
	var aQ, aR, p, aS, bJ, bK, bL, Q, R, aT, aU, aV, aW, aX, aY, S int32
	var bM, bN, aZ, a0, q, a1, bO, bP, bQ, T, bR, U, a2, a3, a4, a5 int32
	var a6, a7, V, bS, bT, a8, a9, r, ba, bU, bV, bW, bb, W, bc, bX int32
	var X, bd, be, bf, bg, bh, bi, Y, bY, bZ, bj, bk, s, bl, b0, b1 int32
	var b2, Z, b3, b4, b5, b6, t, u, h, i int32
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(v-w) < uint32(l1) {
		goto t
	}
	ai = w
	aj = v
u:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E&16776960 != 0 {
		goto v
	}
	ak = 0
	al = 0
w:
	j = l0
	g = l1
	c = ai
	d = aj
	F = al
	f = ak
l:
	if F == 0 {
		goto x
	}
	if l3 != 0 {
		goto f
	}
	if g != 0 {
		goto f
	}
	if uint32(f-65440) < 4294967233 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bp | f<<8
y:
	if l3 == 0 {
		h = c
		i = d
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bq == 0 {
		h = c
		i = d
		goto a
	}
	if uint32(d-c) <= 2 {
		goto z
	}
	x = c
	aw = d
A:
	bt = 66
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(bt)
	bu = 10267
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bu)
	h = x + 3
	i = aw
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	return
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ab = 1
	ac = v - aa - 16
	ad = int32(uint32(ac) >> (uint(ab) % 32))
	if uint32(l1) < uint32(ad) {
		goto B
	}
	ae = l1
C:
	af = ae + ac
	D = Fn9502(m, aa, ab, af, 17)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if D == 0 {
		h = w
		i = v
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = D
	ag = 16
	ah = D + ag
	ai = ah + (w - bn) - ag
	aj = ah + af
	goto u
B:
	ae = ad
	goto C
b:
	return
D:
	ak = int32(uint32(E) >> 8)
	al = 1
	goto w
v:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = E & 255
	goto D
f:
	if g != 0 {
		goto E
	}
	y = 0
F:
	if 62 < uint32(f-65377) {
		J = j
		k = g
		b = f
		goto m
	}
	H = f - 65376
	if 62 < uint32(y-65377) {
		goto g
	}
	if y == 65438 {
		goto G
	}
	if 4 < uint32(f-65418) {
		goto g
	}
	if y == 65439 {
		I = 12290
		goto h
	}
g:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[15]))))
	J = j
	k = g
	b = bw | 12288
m:
	if uint32(b) <= 1119 {
		z = b<<1 + 22085152
		goto i
	}
	if b == 8254 {
		A = 65662
		goto d
	}
	if uint32(b+-8192) <= 4351 {
		z = b<<1 + 22071008
		goto i
	}
	if uint32(b-19968) <= 20991 {
		z = b<<1 + 22056160
		goto i
	}
	az = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(b) < uint32(az) {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, _consts[17]))
	if uint32(by) <= uint32(b) {
		goto n
	}
	z = (b-az)<<1 + 22138080
i:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if aA != 0 {
		L = aA
		goto o
	}
H:
	if b <= 65292 {
		goto I
	}
	switch b - 65504 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
	}
	if b != 65293 {
		goto M
	}
	e = 8541
c:
	if b == 0 {
		goto p
	}
	if e != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3932(m, b, 2744, l2)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
N:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = b5
	u = b6
e:
	j = J
	g = k
	c = u
	d = t
	F = 0
	f = b
	goto l
x:
	if g == 0 {
		goto y
	}
	am = 1
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	j = j + 4
	g = g - am
	F = am
	f = bo
	goto l
z:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ao = 1
	ap = 3
	aq = d - an - 16
	ar = int32(uint32(aq) >> (uint(ao) % 32))
	if uint32(ar) <= uint32(ap) {
		goto O
	}
	as = ar
P:
	at = as + aq
	G = Fn9502(m, an, ao, at, 17)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	if G == 0 {
		h = c
		i = d
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = G
	au = 16
	av = G + au
	x = av + (c - bs) - au
	aw = at + av
	goto A
O:
	as = ap
	goto P
E:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	y = bv
	goto F
q:
	J = j + 4
	k = g - 1
	b = ay
	goto m
h:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[15]))))
	ay = I + bx
	goto q
G:
	ax = 12289
	if uint32(f-65398) < 15 {
		I = ax
		goto h
	}
	if uint32(f-65418) < 5 {
		I = ax
		goto h
	}
	if H != 19 {
		goto g
	}
	ay = 12532
	goto q
Q:
	e = 8514
	goto c
r:
	e = aJ + 11553
	goto c
j:
	e = N
	goto c
d:
	B = 22138544
	C = 1
R:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if bA == b {
		goto S
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(B+2))))
	if b == bB {
		aJ = C
		goto r
	}
	aE = C + 2
	if aE != 95 {
		B = B + 4
		C = aE
		goto R
	}
	l = 22139072
	n = 3
T:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if bC != b {
		goto U
	}
	o = n - 3
k:
	aG = 65535
	aH = 94
	aI = base.I32_div_u_s(o&aG, aH)
	N = (o - aI*aH + aI<<8 + 31009) & aG
	goto j
o:
	aB = 65535
	aC = L & aB
	aD = 32640
	if uint32((L+aD)&aB) <= uint32(aD) {
		A = aC
		goto d
	}
	N = aC
	goto j
n:
	K = b - 57344
	if 1879 < uint32(K) {
		goto H
	}
	bz = base.I32_div_u_s(K&65535, int32(94))
	L = bz*162 + K + 32545
	goto o
s:
	A = 0
	goto d
V:
	if b == 8741 {
		goto Q
	}
	goto s
I:
	if b == 0 {
		goto W
	}
	if b != 165 {
		goto V
	}
	A = 65628
	goto d
W:
	e = b
	goto c
L:
	e = 8780
	goto c
K:
	e = 8562
	goto c
J:
	e = 8561
	goto c
M:
	if b != 65340 {
		goto s
	}
	e = 8512
	goto c
S:
	aJ = C - 1
	goto r
X:
	o = n - 1
	goto k
Y:
	o = n - 2
	goto k
U:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(l+2))))
	if b == bD {
		goto Y
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(l+4))))
	if b == bE {
		goto X
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(l+6))))
	if b == bF {
		o = n
		goto k
	}
	aF = n + 4
	if aF != 379 {
		l = l + 8
		n = aF
		goto T
	}
	N = A
	goto j
p:
	if uint32(e) <= 127 {
		goto Z
	}
	if uint32(e-160) <= 63 {
		goto aa
	}
	if uint32(e) <= 37502 {
		goto ab
	}
	if 65536 <= uint32(e) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3932(m, b, 2744, l2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	goto N
Z:
	O = k + 4
	if uint32(d-c) < uint32(O) {
		goto ad
	}
	p = c
	aS = d
ae:
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bJ != 0 {
		goto af
	}
	Q = p
ag:
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(e)
	t = aS
	u = Q + 1
	goto e
ad:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aL = 1
	aM = d - aK - 16
	aN = int32(uint32(aM) >> (uint(aL) % 32))
	if uint32(O) < uint32(aN) {
		goto ah
	}
	aO = O
ai:
	aP = aO + aM
	P = Fn9502(m, aK, aL, aP, 17)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	if P == 0 {
		h = c
		i = d
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = P
	aQ = 16
	aR = P + aQ
	p = c - bI + aR - aQ
	aS = aR + aP
	goto ae
ah:
	aO = aN
	goto ai
af:
	bK = 66
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(bK)
	bL = 10267
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bL)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	Q = p + 3
	goto ag
aa:
	R = k + 4
	if uint32(d-c) < uint32(R) {
		goto aj
	}
	q = c
	a1 = d
ak:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bO != 2 {
		goto al
	}
	T = q
am:
	bR = e & 127
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bR)
	t = a1
	u = T + 1
	goto e
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aU = 1
	aV = d - aT - 16
	aW = int32(uint32(aV) >> (uint(aU) % 32))
	if uint32(R) < uint32(aW) {
		goto an
	}
	aX = R
ao:
	aY = aX + aV
	S = Fn9502(m, aT, aU, aY, 17)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	if S == 0 {
		h = c
		i = d
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = S
	aZ = 16
	a0 = S + aZ
	q = c - bN + a0 - aZ
	a1 = a0 + aY
	goto ak
an:
	aX = aW
	goto ao
al:
	bP = 73
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(bP)
	bQ = 10267
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	T = q + 3
	goto am
ab:
	U = k + 5
	if uint32(d-c) < uint32(U) {
		goto ap
	}
	r = c
	ba = d
aq:
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bU != 3 {
		goto ar
	}
	W = r
as:
	bc = 8
	bX = e<<(uint(bc)%32) | int32(uint32(e&65280)>>(uint(bc)%32))
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bX)
	t = ba
	u = W + 2
	goto e
ap:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a3 = 1
	a4 = d - a2 - 16
	a5 = int32(uint32(a4) >> (uint(a3) % 32))
	if uint32(U) < uint32(a5) {
		goto at
	}
	a6 = U
au:
	a7 = a6 + a4
	V = Fn9502(m, a2, a3, a7, 17)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if V == 0 {
		h = c
		i = d
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = V
	a8 = 16
	a9 = V + a8
	r = c - bT + a9 - a8
	ba = a9 + a7
	goto aq
at:
	a6 = a5
	goto au
ar:
	bV = 66
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(bV)
	bW = 9243
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bW)
	bb = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bb
	W = r + bb
	goto as
ac:
	X = k + 4
	if uint32(d-c) < uint32(X) {
		goto av
	}
	s = c
	bl = d
aw:
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b0 != 1 {
		goto ax
	}
	Z = s
ay:
	b3 = e & 127
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(b3)
	t = bl
	u = Z + 1
	goto e
av:
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	be = 1
	bf = d - bd - 16
	bg = int32(uint32(bf) >> (uint(be) % 32))
	if uint32(X) < uint32(bg) {
		goto az
	}
	bh = X
aA:
	bi = bh + bf
	Y = Fn9502(m, bd, be, bi, 17)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	if Y == 0 {
		h = c
		i = d
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = Y
	bj = 16
	bk = Y + bj
	s = c - bZ + bk - bj
	bl = bk + bi
	goto aw
az:
	bh = bg
	goto aA
ax:
	b1 = 74
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(b1)
	b2 = 10267
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(b2)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	Z = s + 3
	goto ay
}
func Fn3892(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, g, c, U, f, d, H, V, I, W, X, Y, w, q, Z, x int32
	var r, aa, y, ab, J, D, ac, h, ad, K, ae, L, N, z, O, s int32
	var af, A, ag, P, E, ah, i, ai, Q, as, at, aj, t, p, F, j int32
	var ak, R, au, av, al, u, B, am, an, C, n, ao, ap, aq, v, ar int32
	var S, T, k, o, l, G, b int32
	a = 0
	if l1 == a {
		goto s
	}
	g = l0 + l1
	c = l0
	U = a
	f = a
t:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(c))))
	if U&1 == 0 {
		goto u
	}
	I = c + 1
	W = d - 65
	if uint32(W&255) < 26 {
		w = W
		goto e
	}
	if uint32((d-97)&255) <= 25 {
		goto v
	}
	if uint32((d-48)&255) <= 9 {
		goto w
	}
	switch d - 43 {
	case 0:
		w = 62
		goto e
	default:
	case 2:
		goto p
	case 4:
		goto x
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(d))%64)))&base.B2i32(uint32(d) < 64) != 0 {
		goto p
	}
	switch d - 33 {
	case 0, 1, 2, 3, 4, 5, 9, 26, 27, 28, 29, 31, 58, 60, 61, 62, 63, 90, 91, 92:
		X = 1
		goto y
	default:
	}
	X = 0
y:
	Y = 0
	if ((X^-1)&base.B2i32(d != Y)|f)&1 == Y {
		k = I
		o = 0
		l = f
		goto b
	}
	b = a
a:
	return b & 1
k:
	b = G ^ 1
	goto a
s:
	G = a
	goto k
z:
	G = l
	goto k
b:
	if uint32(k) < uint32(g) {
		c = k
		U = o
		f = l
		goto t
	}
	goto z
q:
	if v == g {
		goto A
	}
	S = 1
	T = int32(*(*uint8)(unsafe.Add(e, uint32(v))))
	if uint32((T-48)&255) < 10 {
		k = v
		o = S
		l = f
		goto b
	}
	if uint32((T&223-65)&255) < 26 {
		k = v
		o = S
		l = f
		goto b
	}
	switch T - 43 {
	case 0, 4:
		k = v
		o = S
		l = f
		goto b
	default:
		b = a
		goto a
	case 2:
		goto B
	}
p:
	aq = 0
	if f&1 != 0 {
		b = a
		goto a
	}
	k = I
	o = aq
	l = aq
	goto b
c:
	if uint32(g) <= uint32(H) {
		G = f
		goto k
	}
	C = H
C:
	n = int32(*(*uint8)(unsafe.Add(e, uint32(C))))
	if n == 43 {
		goto D
	}
	if uint32((n-47)&255) < 11 {
		goto d
	}
	if uint32(n&223-65) < 26 {
		goto d
	}
	if n == 0 {
		goto d
	}
	if n == 45 {
		goto d
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(n))%64)))&base.B2i32(uint32(n) < 64) != 0 {
		goto d
	}
	switch n - 33 {
	case 0, 1, 2, 3, 4, 5, 9, 26, 27, 28, 29, 31, 58, 60, 61, 62, 63, 90, 91, 92:
		ao = 1
		goto E
	default:
	}
	ao = 0
E:
	if n == 0 {
		goto d
	}
	if ao != 0 {
		goto d
	}
	b = a
	goto a
u:
	H = c + 1
	if d == 43 {
		goto F
	}
	if uint32((d-47)&255) < 11 {
		goto c
	}
	if uint32(d&223-65) < 26 {
		goto c
	}
	if d == 0 {
		goto c
	}
	if d == 45 {
		goto c
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(d))%64)))&base.B2i32(uint32(d) < 64) != 0 {
		goto c
	}
	switch d - 33 {
	case 0, 1, 2, 3, 4, 5, 9, 26, 27, 28, 29, 31, 58, 60, 61, 62, 63, 90, 91, 92:
		V = 1
		goto G
	default:
	}
	V = 0
G:
	if d == 0 {
		goto c
	}
	if V != 0 {
		goto c
	}
	b = a
	goto a
F:
	v = H
	ar = c
	goto q
e:
	if I == g {
		b = a
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(e, uint32(c)+1)))
	Z = q - 65
	if uint32(Z&255) < 26 {
		x = Z
		goto f
	}
	if uint32((q-97)&255) <= 25 {
		goto H
	}
	if uint32((q-48)&255) <= 9 {
		goto I
	}
	switch q - 43 {
	case 0:
		x = 62
		goto f
	default:
		b = a
		goto a
	case 4:
		goto J
	}
v:
	w = d - 71
	goto e
w:
	w = d + 4
	goto e
x:
	w = 63
	goto e
f:
	if c+2 == g {
		b = a
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(e, uint32(c)+2)))
	aa = r - 65
	if uint32(aa&255) < 26 {
		y = aa
		goto g
	}
	if uint32((r-97)&255) <= 25 {
		goto K
	}
	if uint32((r-48)&255) <= 9 {
		goto L
	}
	switch r - 43 {
	case 0:
		y = 62
		goto g
	default:
		b = a
		goto a
	case 4:
		goto M
	}
H:
	x = q - 71
	goto f
I:
	x = q + 4
	goto f
J:
	x = 63
	goto f
g:
	ab = x<<4&1024 | w<<10
	if f&1 == base.B2i32(ab&64512 != 56320) {
		b = a
		goto a
	}
	J = y & 255
	D = (f ^ 1) & base.B2i32(ab&65535 == 55296)
	if g == c+3 {
		goto N
	}
	ac = c + 4
	h = int32(*(*uint8)(unsafe.Add(e, uint32(c)+3)))
	ad = h - 65
	if uint32(ad&255) < 26 {
		z = ad
		goto h
	}
	if uint32((h-97)&255) <= 25 {
		goto O
	}
	if uint32((h-48)&255) <= 9 {
		goto P
	}
	K = 0
	switch h - 43 {
	case 0:
		z = 62
		goto h
	default:
	case 2:
		L = K
		goto r
	case 4:
		goto Q
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(h))%64)))&base.B2i32(uint32(h) < 64) != 0 {
		L = K
		goto r
	}
	switch h - 33 {
	case 0, 1, 2, 3, 4, 5, 9, 26, 27, 28, 29, 31, 58, 60, 61, 62, 63, 90, 91, 92:
		ae = 1
		goto R
	default:
	}
	ae = 0
R:
	L = (ae ^ 1) & base.B2i32(h != 0)
r:
	N = 0
	if D|(base.B2i32(J&3 != N)|L) == N {
		k = ac
		o = N
		l = K
		goto b
	}
	b = a
	goto a
K:
	y = r - 71
	goto g
L:
	y = r + 4
	goto g
M:
	y = 63
	goto g
N:
	b = base.B2i32(J&3 == 0) & (D ^ 1)
	goto a
h:
	if ac == g {
		b = a
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(e, uint32(c)+4)))
	if uint32((O-48)&255) < 10 {
		goto o
	}
	if uint32((O&223-65)&255) < 26 {
		goto o
	}
	switch O - 43 {
	case 0, 4:
		goto o
	default:
		b = a
		goto a
	}
O:
	z = h - 71
	goto h
P:
	z = h + 4
	goto h
Q:
	z = 63
	goto h
o:
	if c+5 == g {
		b = a
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(e, uint32(c)+5)))
	af = s - 65
	if uint32(af&255) < 26 {
		A = af
		goto l
	}
	if uint32((s-97)&255) <= 25 {
		goto S
	}
	if uint32((s-48)&255) <= 9 {
		goto T
	}
	switch s - 43 {
	case 0:
		A = 62
	default:
		b = a
		goto a
	case 4:
		goto U
	}
l:
	ag = (z<<8 | J<<14) & 64512
	if D == base.B2i32(ag != 56320) {
		b = a
		goto a
	}
	P = A & 255
	E = (D ^ 1) & base.B2i32(ag == 55296)
	if g == c+6 {
		goto V
	}
	ah = c + 7
	i = int32(*(*uint8)(unsafe.Add(e, uint32(c)+6)))
	ai = i - 65
	if uint32(ai&255) < 26 {
		t = ai
		goto i
	}
	if uint32((i-97)&255) <= 25 {
		goto W
	}
	if uint32((i-48)&255) <= 9 {
		goto X
	}
	switch i - 43 {
	case 0:
		t = 62
		goto i
	default:
	case 2:
		goto Y
	case 4:
		goto Z
	}
	Q = 253
	as = Fn3887(m, i)
	e = m.M
	if as != 0 {
		t = Q
		goto i
	}
	at = Fn3888(m, i)
	e = m.M
	if i == 0 {
		t = Q
		goto i
	}
	if at != 0 {
		t = Q
		goto i
	}
	if 0 <= base.I32_extend8_s(i) {
		goto aa
	}
	aj = -1
ab:
	t = aj
i:
	p = t & 255
m:
	if 252 <= uint32(p) {
		goto ac
	}
	if ah == g {
		b = a
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(e, uint32(c)+7)))
	ak = j - 65
	if uint32(ak&255) < 26 {
		u = ak
		goto j
	}
	if uint32((j-97)&255) <= 25 {
		goto ad
	}
	if uint32((j-48)&255) <= 9 {
		goto ae
	}
	switch j - 43 {
	case 0:
		u = 62
		goto j
	default:
	case 2:
		goto af
	case 4:
		goto ag
	}
	R = 253
	au = Fn3887(m, j)
	e = m.M
	if au != 0 {
		u = R
		goto j
	}
	av = Fn3888(m, j)
	e = m.M
	if j == 0 {
		u = R
		goto j
	}
	if av != 0 {
		u = R
		goto j
	}
	if 0 <= base.I32_extend8_s(j) {
		goto ah
	}
	al = -1
ai:
	u = al
j:
	B = u & 255
n:
	if 251 < uint32(B) {
		b = a
		goto a
	}
	am = (p<<6 | P<<12) & 64512
	if E == base.B2i32(am != 56320) {
		b = a
		goto a
	}
	an = 1
	k = c + 8
	o = an
	l = (E ^ an) & base.B2i32(am == 55296)
	goto b
S:
	A = s - 71
	goto l
T:
	A = s + 4
	goto l
U:
	A = 63
	goto l
V:
	b = base.B2i32(P&15 == 0) & (E ^ 1)
	goto a
W:
	p = (i - 71) & 255
	goto m
X:
	p = (i + 4) & 255
	goto m
Y:
	p = 252
	goto m
Z:
	p = 63
	goto m
aa:
	aj = -2
	goto ab
ac:
	F = 0
	if E|(base.B2i32(P&15 != F)|base.B2i32(253 < uint32(p))) == F {
		k = ah
		o = F
		l = F
		goto b
	}
	b = a
	goto a
ad:
	B = (j - 71) & 255
	goto n
ae:
	B = (j + 4) & 255
	goto n
af:
	B = 252
	goto n
ag:
	B = 63
	goto n
ah:
	al = -2
	goto ai
aj:
	G = f
	goto k
D:
	v = C + 1
	ar = C
	goto q
d:
	ap = C + 1
	if uint32(ap) < uint32(g) {
		C = ap
		goto C
	}
	goto aj
A:
	b = f ^ 1
	goto a
B:
	k = ar + 2
	o = 0
	l = f
	goto b
}
func Fn4176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, v, h, w, x, k, y, l, f, n, b, z, c, A, B, e int32
	var C, D, d, E, o, p, q, r, F, G, g, H, s, t, i, I int32
	var J, u int32
	j = Fn11325(m, 25543944, base.I32_rotl(l0, int32(29)))
	a = m.M
	if j == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	h = v
e:
	if h == 0 {
		goto f
	}
	u = h
g:
	return u
d:
	h = 0
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	k = x | 1
	Fn4231(m, l0, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	f = w&-8 + 24
	n = l + f
	b = *(*int32)(unsafe.Add(a, _consts[18]))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(n) <= uint32(z) {
		goto h
	}
	c = (n+4112)&-4096 - 17
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if A&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != 1 {
		goto b
	}
	e = Fn9490(m, b, 1, c, 24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D & -513
	g = e
c:
	*(*int32)(unsafe.Add(a, _consts[18])) = g
	H = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	s = g
	t = H
i:
	i = s + t
	if f != 0 {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I&-353 | 64
	J = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = J + f
	u = k
	goto g
a:
	return 0
h:
	s = b
	t = l
	goto i
b:
	d = Fn9485(m, c&-24+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(c) < uint32(o) {
		goto l
	}
	p = o
m:
	q = p + 1
	if q != 0 {
		goto n
	}
o:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if F&64 != 0 {
		g = d
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G - 1
	g = d
	goto c
l:
	p = c
	goto m
n:
	r = 16
	base.MemoryCopy(m, d+r, b+r, q)
	goto o
j:
	base.MemoryCopy(m, i+16, l0, f)
	goto k
}
func Fn4219(m *base.Module, l0 int32) {
	a := m.M
	var bm, g, bn, W, bo, i, j, bp, b, c, bq, s, br, h, X, bs int32
	var t, bt, bu, k, e, u, bv, Y, Z, bw, bx, aa, by, ab, ac, bz int32
	var bA, ad, ae, bB, af, v, ag, bC, bD, bE, bF, ah, l, ai, bG, aj int32
	var bH, ak, bI, w, bJ, al, bK, n, am, an, bL, x, y, ao, bM, ap int32
	var aq, bN, ar, bO, as, at, bP, z, A, au, bQ, av, aw, f, ax, bR int32
	var ay, bS, az, bT, aA, bU, B, bV, d, aB, bW, bX, C, D, bY, aC int32
	var E, aD, o, p, bZ, aE, b0, b1, aF, F, aG, G, q, b2, aH, b3 int32
	var aI, b4, aJ, b5, aK, b6, aL, b7, b8, aM, r, aN, b9, aO, ca, aP int32
	var cb, aQ, cc, aR, aS, cd, aT, ce, aU, cf, aV, cg, aW, aX, ch, H int32
	var aY, aZ, ci, I, a0, a1, cj, J, a2, a3, ck, K, a4, a5, cl, L int32
	var a6, a7, cm, N, a8, a9, cn, O, ba, bb, co, P, bc, bd, cp, Q int32
	var be, bf, cq, R, bg, bh, cr, S, bi, bj, cs, T, bk, bl, ct, U int32
	var V int64
	_ = bW
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bm&8 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto c
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bn != 2 {
		j = g
		goto d
	}
	W = Fn11325(m, 25543944, base.I32_rotl(g, int32(29)))
	a = m.M
	if W == 0 {
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(W)))
	i = bo
x:
	if i == 0 {
		j = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	j = i
d:
	bp = *(*int32)(unsafe.Add(a, uint32(j)+28))
	b = bp - 1
	c = j
y:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bq == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto z
	}
	h = 0
A:
	if b < h {
		goto B
	}
	if (b+h)&1 == 0 {
		goto C
	}
	k = b
D:
	if b != h {
		goto E
	}
	ae = k
F:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = ae
	v = bB
G:
	if v != 0 {
		b = af
		c = v
		goto y
	}
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if ag == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	bD = Fn4225(m, bC, ag<<2)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = bD
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if bF == 0 {
		goto e
	}
	ah = 0
	l = ah
	ai = ah
I:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	aj = *(*int32)(unsafe.Add(a, uint32(bG+l)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bH != 2 {
		goto f
	}
	ak = Fn11325(m, 25543944, base.I32_rotl(aj, int32(29)))
	a = m.M
	if ak == 0 {
		goto J
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ak)))
	w = bI
K:
	if w == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(bJ+l))) = w
f:
	al = ai + 1
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if uint32(al) < uint32(bK) {
		l = l + 4
		ai = al
		goto I
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if n == 0 {
		goto g
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(n))) = V
	am = *(*int32)(unsafe.Add(a, _consts[19]))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if an == 0 {
		goto L
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	x = bL
	y = an - 1
M:
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	bM = base.B2i32(ao == am)
	if ao == am {
		goto N
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto M
	}
N:
	ap = bM
O:
	if ap != 0 {
		goto P
	}
Q:
	as = *(*int32)(unsafe.Add(a, _consts[20]))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if at == 0 {
		goto R
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	z = bP
	A = at - 1
S:
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	bQ = base.B2i32(au == as)
	if au == as {
		goto T
	}
	if A != 0 {
		z = z + 4
		A = A - 1
		goto S
	}
T:
	av = bQ
U:
	if av == 0 {
		goto g
	}
	aw = 0
	f = l0 + 44
	ax = Fn11250(m, f, 8883094, 6)
	a = m.M
	if ax != 0 {
		goto V
	}
	ay = aw
W:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(bS)+20)) = ay
	az = Fn11250(m, f, 8891910, 5)
	a = m.M
	if az != 0 {
		goto X
	}
	aA = aw
Y:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = aA
	B = 0
	bV = *(*int32)(unsafe.Add(a, _consts[21]))
	d = *(*int32)(unsafe.Add(a, uint32(bV)+96))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aB == B {
		goto Z
	}
	C = aB
aa:
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(D+(bY|C)<<2)))
	if aC == -1 {
		goto ab
	}
	E = aC + D
	aD = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if aD == d {
		G = E
		goto h
	}
	o = E
	p = aD
ac:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bZ != C {
		goto a
	}
	if p == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aE != b0 {
		goto a
	}
	b1 = Fn27942(m, p+16, d+16, aE)
	a = m.M
	if b1 == 0 {
		G = o
		goto h
	}
a:
	aF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aF == -1 {
		goto ad
	}
	F = aF + D
	aG = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if aG != d {
		o = F
		p = aG
		goto ac
	}
	G = F
h:
	q = G
i:
	if q != 0 {
		goto ae
	}
	aH = B
af:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = aH
	aI = Fn11250(m, f, 8462463, 7)
	a = m.M
	if aI != 0 {
		goto ag
	}
	aJ = B
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = aJ
	aK = Fn11250(m, f, 8436145, 4)
	a = m.M
	if aK != 0 {
		goto ai
	}
	aL = 0
aj:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = aL
g:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if b8 == 0 {
		goto b
	}
	aM = 0
	r = l0 + 44
	aN = Fn11250(m, r, 8485507, 9)
	a = m.M
	if aN != 0 {
		goto ak
	}
	aO = aM
al:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aO
	aP = Fn11250(m, r, 8499607, 12)
	a = m.M
	if aP != 0 {
		goto am
	}
	aQ = aM
an:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = aQ
	aR = 0
	aS = Fn11250(m, r, 8479771, 9)
	a = m.M
	if aS != 0 {
		goto ao
	}
	aT = aR
ap:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = aT
	aU = Fn11250(m, r, 8480008, 11)
	a = m.M
	if aU != 0 {
		goto aq
	}
	aV = aR
ar:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = aV
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if aW == 0 {
		goto j
	}
	aX = Fn11325(m, 25543944, base.I32_rotl(aW, int32(29)))
	a = m.M
	if aX == 0 {
		goto as
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aX)))
	H = ch
at:
	if H == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = H
j:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if aY == 0 {
		goto k
	}
	aZ = Fn11325(m, 25543944, base.I32_rotl(aY, int32(29)))
	a = m.M
	if aZ == 0 {
		goto au
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)))
	I = ci
av:
	if I == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = I
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if a0 == 0 {
		goto l
	}
	a1 = Fn11325(m, 25543944, base.I32_rotl(a0, int32(29)))
	a = m.M
	if a1 == 0 {
		goto aw
	}
	cj = *(*int32)(unsafe.Add(a, uint32(a1)))
	J = cj
ax:
	if J == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = J
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if a2 == 0 {
		goto m
	}
	a3 = Fn11325(m, 25543944, base.I32_rotl(a2, int32(29)))
	a = m.M
	if a3 == 0 {
		goto ay
	}
	ck = *(*int32)(unsafe.Add(a, uint32(a3)))
	K = ck
az:
	if K == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = K
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if a4 == 0 {
		goto n
	}
	a5 = Fn11325(m, 25543944, base.I32_rotl(a4, int32(29)))
	a = m.M
	if a5 == 0 {
		goto aA
	}
	cl = *(*int32)(unsafe.Add(a, uint32(a5)))
	L = cl
aB:
	if L == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = L
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if a6 == 0 {
		goto o
	}
	a7 = Fn11325(m, 25543944, base.I32_rotl(a6, int32(29)))
	a = m.M
	if a7 == 0 {
		goto aC
	}
	cm = *(*int32)(unsafe.Add(a, uint32(a7)))
	N = cm
aD:
	if N == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = N
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if a8 == 0 {
		goto p
	}
	a9 = Fn11325(m, 25543944, base.I32_rotl(a8, int32(29)))
	a = m.M
	if a9 == 0 {
		goto aE
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a9)))
	O = cn
aF:
	if O == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = O
p:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if ba == 0 {
		goto q
	}
	bb = Fn11325(m, 25543944, base.I32_rotl(ba, int32(29)))
	a = m.M
	if bb == 0 {
		goto aG
	}
	co = *(*int32)(unsafe.Add(a, uint32(bb)))
	P = co
aH:
	if P == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = P
q:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if bc == 0 {
		goto r
	}
	bd = Fn11325(m, 25543944, base.I32_rotl(bc, int32(29)))
	a = m.M
	if bd == 0 {
		goto aI
	}
	cp = *(*int32)(unsafe.Add(a, uint32(bd)))
	Q = cp
aJ:
	if Q == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = Q
r:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if be == 0 {
		goto s
	}
	bf = Fn11325(m, 25543944, base.I32_rotl(be, int32(29)))
	a = m.M
	if bf == 0 {
		goto aK
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bf)))
	R = cq
aL:
	if R == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = R
s:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if bg == 0 {
		goto t
	}
	bh = Fn11325(m, 25543944, base.I32_rotl(bg, int32(29)))
	a = m.M
	if bh == 0 {
		goto aM
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bh)))
	S = cr
aN:
	if S == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = S
t:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if bi == 0 {
		goto u
	}
	bj = Fn11325(m, 25543944, base.I32_rotl(bi, int32(29)))
	a = m.M
	if bj == 0 {
		goto aO
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bj)))
	T = cs
aP:
	if T == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = T
u:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if bk == 0 {
		goto v
	}
	bl = Fn11325(m, 25543944, base.I32_rotl(bk, int32(29)))
	a = m.M
	if bl == 0 {
		goto aQ
	}
	ct = *(*int32)(unsafe.Add(a, uint32(bl)))
	U = ct
aR:
	if U == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = U
v:
	return
w:
	i = 0
	goto x
z:
	br = *(*int32)(unsafe.Add(a, uint32(s)+28))
	h = br
	goto A
B:
	af = b
	v = s
	goto G
C:
	X = b << 4
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	t = X + bs
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if bt == 12 {
		goto aS
	}
aT:
	k = b - 1
	goto D
aS:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(t))) = X + bu
	goto aT
E:
	e = k<<4 - 16
	u = k
aU:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Y = bv + e
	Z = Y + 24
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bw == 12 {
		goto aV
	}
aW:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ab = by + e
	ac = ab + 8
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bz == 12 {
		goto aX
	}
aY:
	ad = u - 2
	if h < u-1 {
		e = e - 32
		u = ad
		goto aU
	}
	ae = ad
	goto F
aV:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 12
	aa = 16
	*(*int32)(unsafe.Add(a, uint32(Y+aa))) = e + bx + aa
	goto aW
aX:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 12
	*(*int32)(unsafe.Add(a, uint32(ab))) = e + bA
	goto aY
H:
	return
J:
	w = 0
	goto K
L:
	ap = 0
	goto O
P:
	aq = Fn11250(m, l0+44, 8584837, 11)
	a = m.M
	if aq != 0 {
		goto aZ
	}
	ar = 0
a0:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ar
	goto Q
aZ:
	bN = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bN
	goto a0
R:
	av = 0
	goto U
V:
	bR = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bR
	goto W
X:
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bT
	goto Y
Z:
	bW = Fn11765(m, d)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = bX
	goto aa
ab:
	q = 0
	goto i
ad:
	q = 0
	goto i
ae:
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	aH = b2
	goto af
ag:
	b4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = b4
	goto ah
ai:
	b6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = b6
	goto aj
ak:
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = b9
	goto al
am:
	cb = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cb
	goto an
ao:
	cd = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cd
	goto ap
aq:
	cf = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cf
	goto ar
as:
	H = 0
	goto at
au:
	I = 0
	goto av
aw:
	J = 0
	goto ax
ay:
	K = 0
	goto az
aA:
	L = 0
	goto aB
aC:
	N = 0
	goto aD
aE:
	O = 0
	goto aF
aG:
	P = 0
	goto aH
aI:
	Q = 0
	goto aJ
aK:
	R = 0
	goto aL
aM:
	S = 0
	goto aN
aO:
	T = 0
	goto aP
aQ:
	U = 0
	goto aR
}
func Fn4572(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, aX, h, aY, i, ai, J, c, j, aZ, aj, a0, K, L, ak, al int32
	var am, k, an, l, ao, a1, N, ap, aq, a2, a3, ar, as, a4, a5, a6 int32
	var at, au, a7, a8, b, av, a9, ba, bb, O, aw, bc, bd, ax, be, ay int32
	var az, bf, P, bg, aA, aB, aC, aD, bh, aE, Q, bi, R, bj, S, aF int32
	var bk, bl, bm, T, bn, bo, U, bp, V, aG, n, bq, br, bs, W, bt int32
	var X, aH, o, bu, bv, bw, p, bx, by, Y, aI, q, bz, bA, bB, r int32
	var bC, bD, Z, aJ, s, bE, bF, bG, t, bH, bI, aa, aK, u, bJ, bK int32
	var bL, v, bM, bN, ab, aL, w, bO, bP, bQ, x, bR, bS, ac, aM, y int32
	var bT, bU, bV, z, bW, bX, ad, aN, A, bY, bZ, b0, B, b1, b2, ae int32
	var aO, C, b3, b4, b5, D, b6, b7, af, aP, E, b8, b9, ca, F, cb int32
	var cc, ag, aQ, G, cd, ce, cf, H, cg, ch, ci, cj, I, ck, cl, aR int32
	var cm, aS, cn, co, cp, cq, e, cr, cs, aT, ct, cu, aU, cv, cw, cx int32
	var cy, cz, aV, d, f, g, cA, aW, cB, cC int32
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(ah) {
		goto w
	}
	if ah == 0 {
		goto d
	}
	i = l0 + 48
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai == 8 {
		goto x
	}
	ar = ai
y:
	if ar&255 == 1 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, _consts[22]))
	if as == 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Fn9525(m, 4, 1, a5+16, 0, i)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	return
w:
	Fn9524(m, 0, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	h = 0
	Fn9525(m, 1, h, h, h, h)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		return
	}
a:
	return
b:
	if d != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	cC = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cC
	return
B:
	if b == 0 {
		goto C
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aV = cz
D:
	d = aV
	goto b
E:
	ci = Fn11253(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ci
	I = Fn27097(m, b, 8615160)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if I == 0 {
		goto F
	}
	cl = *(*int32)(unsafe.Add(a, uint32(I)+28))
	aR = cl
G:
	if aR != 2 {
		goto H
	}
	aS = 0
	cn = Fn27121(m, I, aS, aS)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn9577(m, l1, 8615165, 12, cn)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
I:
	Fn27076(m, I)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	e = Fn27097(m, b, 8475973)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if e == 0 {
		goto J
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aT = cs
K:
	if aT != 2 {
		goto L
	}
	aU = 0
	cv = Fn27121(m, e, aU, aU)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn9577(m, l1, 8475978, 3, cv)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn27076(m, e)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	return
M:
	bk = Fn11253(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bk
	Fn9577(m, l1, 8469494, 6, 25545168)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	T = 0
	if b == T {
		U = T
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bn == 1 {
		U = T
		goto e
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+466)))
	U = bo
e:
	Fn9572(m, l1, 8704545, 8, U)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	V = 0
	if b == V {
		W = V
		goto f
	}
	aG = b + 580
N:
	n = *(*int32)(unsafe.Add(a, uint32(aG)))
	if n == 0 {
		W = V
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	br = Fn27948(m, bq, 8668354)
	a = m.M
	if br != 0 {
		aG = n
		goto N
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = bs
f:
	Fn9577(m, l1, 8596342, 6, W)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	X = 0
	if b == X {
		p = X
		goto g
	}
	aH = b + 580
O:
	o = *(*int32)(unsafe.Add(a, uint32(aH)))
	if o == 0 {
		p = X
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bv = Fn27948(m, bu, 8761680)
	a = m.M
	if bv != 0 {
		aH = o
		goto O
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = bw
g:
	if p != 0 {
		goto P
	}
	Fn9573(m, l1, 8761680, 15)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
Q:
	Y = 0
	if b == Y {
		r = Y
		goto h
	}
	aI = b + 580
R:
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	if q == 0 {
		r = Y
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bA = Fn27948(m, bz, 8761607)
	a = m.M
	if bA != 0 {
		aI = q
		goto R
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = bB
h:
	if r != 0 {
		goto S
	}
	Fn9573(m, l1, 8761607, 15)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
T:
	Z = 0
	if b == Z {
		t = Z
		goto i
	}
	aJ = b + 580
U:
	s = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if s == 0 {
		t = Z
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bF = Fn27948(m, bE, 8601956)
	a = m.M
	if bF != 0 {
		aJ = s
		goto U
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = bG
i:
	if t != 0 {
		goto V
	}
	Fn9573(m, l1, 8601956, 12)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
W:
	aa = 0
	if b == aa {
		v = aa
		goto j
	}
	aK = b + 580
X:
	u = *(*int32)(unsafe.Add(a, uint32(aK)))
	if u == 0 {
		v = aa
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bK = Fn27948(m, bJ, 8655626)
	a = m.M
	if bK != 0 {
		aK = u
		goto X
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = bL
j:
	if v != 0 {
		goto Y
	}
	Fn9573(m, l1, 8655626, 21)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
Z:
	ab = 0
	if b == ab {
		x = ab
		goto k
	}
	aL = b + 580
aa:
	w = *(*int32)(unsafe.Add(a, uint32(aL)))
	if w == 0 {
		x = ab
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bP = Fn27948(m, bO, 8828646)
	a = m.M
	if bP != 0 {
		aL = w
		goto aa
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = bQ
k:
	if x != 0 {
		goto ab
	}
	Fn9573(m, l1, 8828646, 9)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
ac:
	ac = 0
	if b == ac {
		z = ac
		goto l
	}
	aM = b + 580
ad:
	y = *(*int32)(unsafe.Add(a, uint32(aM)))
	if y == 0 {
		z = ac
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bU = Fn27948(m, bT, 8828632)
	a = m.M
	if bU != 0 {
		aM = y
		goto ad
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = bV
l:
	if z != 0 {
		goto ae
	}
	Fn9573(m, l1, 8828632, 13)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
af:
	ad = 0
	if b == ad {
		B = ad
		goto m
	}
	aN = b + 580
ag:
	A = *(*int32)(unsafe.Add(a, uint32(aN)))
	if A == 0 {
		B = ad
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bZ = Fn27948(m, bY, 8817638)
	a = m.M
	if bZ != 0 {
		aN = A
		goto ag
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = b0
m:
	if B != 0 {
		goto ah
	}
	Fn9573(m, l1, 8817638, 8)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
ai:
	ae = 0
	if b == ae {
		D = ae
		goto n
	}
	aO = b + 580
aj:
	C = *(*int32)(unsafe.Add(a, uint32(aO)))
	if C == 0 {
		D = ae
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b4 = Fn27948(m, b3, 8546185)
	a = m.M
	if b4 != 0 {
		aO = C
		goto aj
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = b5
n:
	if D != 0 {
		goto ak
	}
	Fn9573(m, l1, 8546185, 17)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
al:
	af = 0
	if b == af {
		F = af
		goto o
	}
	aP = b + 580
am:
	E = *(*int32)(unsafe.Add(a, uint32(aP)))
	if E == 0 {
		F = af
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b9 = Fn27948(m, b8, 8535853)
	a = m.M
	if b9 != 0 {
		aP = E
		goto am
	}
	ca = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = ca
o:
	if F != 0 {
		goto an
	}
	Fn9573(m, l1, 8535853, 27)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
ao:
	ag = 0
	if b == ag {
		H = ag
		goto p
	}
	aQ = b + 580
ap:
	G = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if G == 0 {
		H = ag
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ce = Fn27948(m, cd, 8824262)
	a = m.M
	if ce != 0 {
		aQ = G
		goto ap
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = cf
p:
	if H != 0 {
		goto aq
	}
	Fn9573(m, l1, 8824262, 16)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	return
ar:
	if b != 0 {
		goto as
	}
	aF = 0
at:
	d = aF
	goto b
au:
	if b != 0 {
		goto av
	}
	aC = 0
aw:
	d = aC
	goto b
ax:
	if b != 0 {
		goto ay
	}
	aB = 0
az:
	d = aB
	goto b
aA:
	if b == 0 {
		goto aB
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ay = be
aC:
	d = ay
	goto b
aD:
	if b == 0 {
		goto aE
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if ba == 0 {
		goto aF
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+724))
	O = bb
q:
	aw = Fn4567(m, O)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
	bd = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bd&64 != 0 {
		goto aG
	}
	ax = 262
aH:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ax
	return
aI:
	av = 0
	Fn11869(m, av, 8479551, av)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	return
r:
	switch l2 - 2 {
	case 0:
		goto aD
	case 1:
		goto aA
	case 2:
		goto ax
	case 3:
		goto au
	case 4:
		goto ar
	case 5:
		goto M
	case 6:
		goto E
	default:
		goto B
	}
d:
	at = *(*int32)(unsafe.Add(a, _consts[24]))
	au = 0
	Fn8924(m, au, 8192, 8910371, au)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if at == 0 {
		goto aI
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(at-16)))
	b = a8
	goto r
x:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	c = *(*int32)(unsafe.Add(a, _consts[22]))
	if c == 0 {
		N = J
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if j == c {
		N = J
		goto s
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aZ&1 != 0 {
		goto aJ
	}
	am = j
aK:
	k = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = base.B2i32(k == c)
	if k == c {
		l = an
		goto c
	}
	if k != 0 {
		am = k
		goto aK
	}
	l = an
c:
	ao = l
aL:
	if ao == 0 {
		goto aM
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	N = a1
s:
	ap = *(*int32)(unsafe.Add(a, uint32(N-16)))
	if ap != 0 {
		b = ap
		goto r
	}
	aq = 0
	Fn11869(m, aq, 8915501, aq)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	return
aM:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	ar = a3
	goto y
aJ:
	aj = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if aj == 0 {
		goto aN
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+288))
	K = a0
	L = aj - 1
aO:
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	al = base.B2i32(ak == c)
	if ak == c {
		l = al
		goto c
	}
	if L != 0 {
		K = K + 4
		L = L - 1
		goto aO
	}
	l = al
	goto c
aN:
	ao = 0
	goto aL
z:
	Fn9525(m, 9, 1, 0, 19, i)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	return
aE:
	O = 9327185
	goto q
aF:
	O = 9301590
	goto q
aG:
	ax = 6
	goto aH
aB:
	ay = 0
	goto aC
ay:
	az = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if az == 0 {
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+308))
	P = *(*int32)(unsafe.Add(a, uint32(az+bf*20)+12))
	if P == 0 {
		goto t
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bg != 0 {
		aA = P
		goto aP
	}
t:
	aA = 9191819
aP:
	aB = aA
	goto az
av:
	aC = 9355702
	goto aw
as:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if aD == 0 {
		goto u
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+308))
	aE = aD + bh*20
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if Q != 0 {
		goto aQ
	}
aR:
	R = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if R == 0 {
		goto u
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bj != 0 {
		S = R
		goto v
	}
u:
	S = 9355702
v:
	aF = S
	goto at
aQ:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bi != 0 {
		S = Q
		goto v
	}
	goto aR
P:
	Fn9577(m, l1, 8761680, 15, p)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto Q
S:
	Fn9577(m, l1, 8761607, 15, r)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto T
V:
	Fn9577(m, l1, 8601956, 12, t)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto W
Y:
	Fn9577(m, l1, 8655626, 21, v)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto Z
ab:
	Fn9577(m, l1, 8828646, 9, x)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto ac
ae:
	Fn9577(m, l1, 8828632, 13, z)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto af
ah:
	Fn9577(m, l1, 8817638, 8, B)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto ai
ak:
	Fn9577(m, l1, 8546185, 17, D)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto al
an:
	Fn9577(m, l1, 8535853, 27, F)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto ao
aq:
	Fn9577(m, l1, 8824262, 16, H)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	return
F:
	aR = 7
	goto G
H:
	Fn9573(m, l1, 8615165, 12)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto I
J:
	aT = 7
	goto K
L:
	Fn9573(m, l1, 8475978, 3)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn27076(m, e)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	return
C:
	aV = 0
	goto D
A:
	f = Fn27955(m, d)
	a = m.M
	g = Fn9485(m, f&-8+24)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	aW = g + 16
	if f != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(f+aW))) = uint8(cB)
	return
aS:
	base.MemoryCopy(m, aW, d, f)
	goto aT
}
func Fn5118(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, aX, g, aY, aZ, d, a0, a1, a2, a3, a4, a5, a6, b, w, a7 int32
	var X, a8, a9, Y, C, Z, aa, ba, bb, j, ab, o, ac, i, h, bc int32
	var bd, k, ad, ae, be, l, af, x, ag, D, E, ah, bf, ai, bg, aj int32
	var F, ak, G, bh, s, bi, bj, bk, bl, al, am, H, I, an, bm, ao int32
	var bn, ap, J, aq, K, bo, bp, bq, br, bs, L, ar, as, N, O, at int32
	var bt, au, bu, av, P, aw, Q, bv, bw, c, e, f, ax, ay, az, bx int32
	var t, aA, by, aB, bz, bA, aC, aD, aE, bB, aF, bC, bD, bE, bF, bG int32
	var aG, bH, aH, bI, bJ, aI, bK, aJ, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, n, p, y, bU, aK, bV, aL, bW, bX, bY, R, aM, bZ, b0, b1 int32
	var b2, aN, b3, b4, b5, z, b6, aO, aP, S, q, T, u, aQ, U, aR int32
	var aS, A, B, aT, aU, b7, b8, b9, V, ca, cb, r, cc, cd, aV, ce int32
	var W, cf, aW, cg int32
	_, _ = a1, b4
	v = 0
	aX = m.G0
	g = aX - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aY == 8 {
		goto m
	}
n:
	a0 = *(*int32)(unsafe.Add(a, _consts[25]))
	a1 = Fn9980(m, a0, 8413189, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = g + 16
	return
p:
	a6 = m.G0
	b = a6 - 48
	m.G0 = b
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	X = -1
	a8 = Fn9560(m, a7, 8715050, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == -1 {
		n = X
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Y != 0 {
		goto q
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	aI = 0
	bK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aI < bK {
		goto r
	}
	aJ = aI
s:
	Fn5440(m, b+32, bJ|aJ, 9057959, 8)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
e:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if bM == 1 {
		goto t
	}
u:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < bO {
		goto v
	}
w:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(g+4))) = bT
	n = 0
d:
	m.G0 = b + 48
	if n == -1 {
		goto x
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+120)))
	if bU&2 != 0 {
		goto y
	}
	bZ = Fn5446(m, d, y, p)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if 0 <= bZ {
		goto g
	}
	Fn9438(m, y)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
z:
	a3 = Fn5545(m, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if 0 <= a3 {
		goto p
	}
	Fn5012(m, d)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto o
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(aZ-8)))
	if d != 0 {
		goto z
	}
	goto n
a:
	return
q:
	C = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if Z == 0 {
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)+16))
	j = v
	ab = 0
	o = bb
	ac = Z
	i = v
	h = v
B:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if bc&4 != 0 {
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)+20))
	k = bd
	ad = o + 24
D:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ae == 0 {
		c = j
		e = i
		f = h
		goto b
	}
	if k == 0 {
		c = j
		e = i
		f = h
		goto b
	}
	if ae == 10 {
		goto E
	}
	l = o
F:
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if af != 4 {
		L = af
		goto h
	}
	x = k + 16
	ag = 8439047
	if x == ag {
		goto G
	}
	D = x
	E = ag
	ah = 4
H:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[26]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[26]))))
	if ai == aj {
		goto I
	}
	G = ai - aj
i:
	if G == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if al != 4 {
		L = al
		goto h
	}
	am = 8448181
	if x == am {
		goto K
	}
	H = x
	I = am
	an = 4
L:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[26]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[26]))))
	if ao == ap {
		goto M
	}
	K = ao - ap
j:
	if K == 0 {
		goto N
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	L = bs
h:
	if L != 5 {
		c = j
		e = i
		f = h
		goto b
	}
	ar = k + 16
	as = 8868736
	if ar == as {
		goto O
	}
	N = ar
	O = as
	at = 5
P:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[26]))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[26]))))
	if au == av {
		goto Q
	}
	Q = au - av
k:
	if Q != 0 {
		c = j
		e = i
		f = h
		goto b
	}
	bv = Fn11659(m, l)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c = j
	e = i
	f = bv
b:
	ax = ac - 1
	if ax != 0 {
		j = c
		ab = k
		o = ad
		ac = ax
		i = e
		h = f
		goto B
	}
	if e != 0 {
		goto R
	}
	ay = 0
S:
	if ay == 0 {
		goto T
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	aC = f & 1
	if aC != 0 {
		goto U
	}
	aD = 3
V:
	aE = 0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aE < bB {
		goto W
	}
	aF = aE
X:
	Fn5440(m, b+32, bA+aD+aF, 9057959, 8)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn5441(m, b+32, 9066214, 2)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn5479(m, b+32, c)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn5476(m, b+32, e)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if aC != 0 {
		goto Y
	}
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aG&64 != 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = bH - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto e
	}
	if aG&128 != 0 {
		goto aa
	}
	Fn9438(m, c)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto e
A:
	aa = 0
	Fn8924(m, aa, 2, 9289377, aa)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	n = X
	goto d
C:
	k = ab
	ad = o + 16
	goto D
E:
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	l = be + 8
	goto F
G:
	G = 0
	goto i
ab:
	G = 0
	goto i
I:
	F = 1
	ak = ah - F
	if ak != 0 {
		D = D + F
		E = E + F
		ah = ak
		goto H
	}
	goto ab
J:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bh == 6 {
		goto ac
	}
	bk = Fn11646(m, l)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	c = bk
	e = i
	f = h
	goto b
ac:
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bi&64 != 0 {
		c = s
		e = i
		f = h
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bj + 1
	c = s
	e = i
	f = h
	goto b
K:
	K = 0
	goto j
ad:
	K = 0
	goto j
M:
	J = 1
	aq = an - J
	if aq != 0 {
		H = H + J
		I = I + J
		an = aq
		goto L
	}
	goto ad
N:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bo == 4 {
		goto ae
	}
	bq = Fn11633(m, l, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c = j
	e = bq
	f = h
	goto b
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	c = j
	e = bp
	f = h
	goto b
O:
	Q = 0
	goto k
af:
	Q = 0
	goto k
Q:
	P = 1
	aw = at - P
	if aw != 0 {
		N = N + P
		O = O + P
		at = aw
		goto P
	}
	goto af
R:
	ay = c
	goto S
T:
	az = 0
	Fn8924(m, az, 2, 9289377, az)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	t = -1
	if c == 0 {
		n = t
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aA&64 != 0 {
		n = t
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = by - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		n = t
		goto d
	}
	if aA&128 != 0 {
		goto ag
	}
	Fn9438(m, c)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	n = t
	goto d
ag:
	Fn27978(m, c)
	a = m.M
	n = t
	goto d
U:
	aD = 4
	goto V
W:
	aF = 2
	goto X
Y:
	Fn5441(m, b+32, 9116101, 5)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto Z
aa:
	Fn27978(m, c)
	a = m.M
	goto e
r:
	aJ = 2
	goto s
t:
	Fn5441(m, b+32, 9020751, 5)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto u
v:
	Fn5441(m, b+32, 9018667, 7)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5476(m, b+32, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
g:
	Fn9438(m, y)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+120)))
	if aN == 0 {
		goto ah
	}
	if aN&2 != 0 {
		goto l
	}
	z = Fn5458(m, d, g+12)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if z != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
y:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if aK != 0 {
		goto ak
	}
al:
	Fn11741(m, d+136, p)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+136))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+140))
	R = bY
	aM = bX
am:
	if p != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = p + R
	goto g
ak:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+144))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if uint32(p) < uint32(bV-aL) {
		R = aL
		aM = aK
		goto am
	}
	goto al
an:
	base.MemoryCopy(m, R+aM, y, p)
	goto ao
ah:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = Fn5486(m, l0, l1, d, 0, b3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto c
l:
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = Fn5549(m, d)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(V))) = 3820
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+172)))
	*(*uint8)(unsafe.Add(a, uint32(V)+4)) = uint8(cb)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if cc != 10 {
		goto ap
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	if aW&65280 == 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cg + 1
	goto c
ai:
	aO = 9121617
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aP == 0 {
		goto aq
	}
	S = z + 1
	q = aO
	T = 6
	u = aP
ar:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if u != aQ {
		A = q
		B = u
		goto f
	}
	if aQ == 0 {
		A = q
		B = u
		goto f
	}
	if T == 0 {
		A = q
		B = u
		goto f
	}
	U = 1
	aR = q + U
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aS != 0 {
		S = S + U
		q = aR
		T = T - U
		u = aS
		goto ar
	}
	A = aR
	B = 0
f:
	aT = A
	aU = B
as:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	Fn9438(m, z)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if aU-b7 == 0 {
		goto l
	}
	goto aj
aq:
	aT = aO
	aU = 0
	goto as
ap:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if aV&65280 == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ce + 1
	goto c
}
func Fn5922(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, aB, c, aC, i, aD, h, O, e, f, P, Q, v, w, x, y int32
	var R, S, T, q, r, aE, aF, U, V, aG, s, aH, aI, aJ, z, aK int32
	var aL, d, aM, aN, W, X, aO, Y, aP, aQ, A, aR, Z, aa, aS, aT int32
	var aU, aV, aW, aX, aY, ab, aZ, a0, a1, b, a2, n, j, B, a3, ac int32
	var C, a4, D, a5, a6, a7, a8, a9, ad, E, ae, ba, bb, af, bc, bd int32
	var be, bf, bg, F, ag, bh, ah, bi, ai, bj, k, bk, o, bl, p, G int32
	var bm, aj, H, bn, I, bo, bp, bq, br, J, ak, bs, al, bt, bu, bv int32
	var am, an, bw, bx, ao, by, ap, bz, K, aq, l, L, ar, t, N, as int32
	var at, au, g, av, aw, ax, ay, az, bA, bB int32
	var bC, aA int64
	var bD, bE, bF, bG, bH, bI float64
	_, _, _, _ = aE, aW, be, bw
	u = 0
	aB = m.G0
	c = aB - 288
	m.G0 = c
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn9485(m, aC<<2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto b
	}
	O = h & 7
	if 8 <= uint32(h) {
		goto d
	}
	w = u
e:
	x = i + w<<2
	y = w
	R = O
f:
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	S = 1
	T = R - S
	if T != 0 {
		x = x + 4
		y = y + S
		R = T
		goto f
	}
g:
	if h < 2 {
		goto b
	}
	q = h<<2 + i - 4
	r = h
h:
	aE = 25709960
	bC = *(*int64)(unsafe.Add(a, _consts[27]))
	aA = bC*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[27])) = aA
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	U = 2
	V = i + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(aA)>>33))), float64(4.656612873077393e-10)), base.F64_convert_i32_u(r)))<<(uint(U)%32)
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	*(*int32)(unsafe.Add(a, uint32(V))) = aF
	if uint32(U) < uint32(r) {
		q = q - 4
		r = r - 1
		goto h
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aH&64 == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28]))) = s
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aJ != 0 {
		goto k
	}
l:
	Fn9438(m, i)
	a = m.M
	bB = m.ExcPending
	if bB == 0 {
		m.G0 = c + 288
		return
	}
a:
	return
d:
	e = i
	f = u
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e+28))) = f + 7
	*(*int32)(unsafe.Add(a, uint32(e+24))) = f + 6
	*(*int32)(unsafe.Add(a, uint32(e+20))) = f + 5
	P = 4
	*(*int32)(unsafe.Add(a, uint32(e+16))) = f + P
	*(*int32)(unsafe.Add(a, uint32(e+12))) = f + 3
	Q = 8
	*(*int32)(unsafe.Add(a, uint32(e+Q))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(e+P))) = f + 1
	v = f + Q
	if v != h&-8 {
		e = e + 32
		f = v
		goto m
	}
	if O == 0 {
		goto g
	}
	w = v
	goto e
i:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
	goto j
k:
	z = u
n:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(i+z<<2)))
	d = aK + aL*24
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	W = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + W
	X = Fn9111(m, c+W, 255, 8431132, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = *(*float64)(unsafe.Add(a, uint32(A)+24))
	bE = *(*float64)(unsafe.Add(a, uint32(A)+32))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(A)+68)))
	Z = 0
	aa = Fn5544(m, Y+16, aP, aQ, bD, bE, aR, Z, Z)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = aa
	aW = Fn11292(m, aV, c+16, X, c+272)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	b = Fn9462(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(a1)
	j = b + 8
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = *(*float64)(unsafe.Add(a, uint32(B)+24))
	bG = *(*float64)(unsafe.Add(a, uint32(B)+32))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+68)))
	ac = 0
	C = Fn5544(m, ab+16, aZ, aY, bF, bG, a3, ac, ac)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	Fn5436(m, C, a6, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a9 != 0 {
		goto o
	}
p:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = b
	be = Fn11292(m, bd, c+16, X, c+272)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bg != 0 {
		goto q
	}
r:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ap != 0 {
		goto s
	}
t:
	az = z + 1
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(az) < uint32(bA) {
		z = az
		goto n
	}
	goto l
o:
	ad = 0
	E = ad
	ae = ad
u:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn11514(m, j, ba+E)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	af = ae + 1
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(af) < uint32(bc) {
		E = E + 4
		ae = af
		goto u
	}
	goto p
q:
	F = 4
	ag = 0
v:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = bh + F
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	ai = *(*int32)(unsafe.Add(a, uint32(ah-4)))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	k = Fn9462(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = o
	bl = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+36)) = uint16(bl)
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(o)
	p = k + 8
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*float64)(unsafe.Add(a, uint32(G)+24))
	bI = *(*float64)(unsafe.Add(a, uint32(G)+32))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(G)+68)))
	aj = 0
	H = Fn5544(m, ai+16, bj, bi, bH, bI, bm, aj, aj)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(I)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(I)+20))
	Fn5436(m, H, bp, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if J == 0 {
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)+36))
	am = J
	an = bv
x:
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = k
	bw = Fn11302(m, am, an, c+272)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ao = ag + 1
	by = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ao) < uint32(by) {
		F = F + 8
		ag = ao
		goto v
	}
	goto r
w:
	ak = Fn9462(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	al = 0
	Fn11252(m, ak, al, 4524, al)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	am = bu
	an = 1
	goto x
s:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = 0
y:
	aq = bz + K<<2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+2)))
	if uint32(L) < uint32(l) {
		goto c
	}
	ar = L - l
	t = (ar + 1) & 7
	if t != 0 {
		goto z
	}
	au = l
A:
	if uint32(ar) < 7 {
		goto c
	}
	g = l0 + au<<2
	av = l + t + (L ^ -1)
B:
	*(*int32)(unsafe.Add(a, uint32(g+44))) = b
	*(*int32)(unsafe.Add(a, uint32(g+40))) = b
	*(*int32)(unsafe.Add(a, uint32(g+36))) = b
	aw = g + 32
	*(*int32)(unsafe.Add(a, uint32(aw))) = b
	*(*int32)(unsafe.Add(a, uint32(g+28))) = b
	*(*int32)(unsafe.Add(a, uint32(g+24))) = b
	*(*int32)(unsafe.Add(a, uint32(g+20))) = b
	*(*int32)(unsafe.Add(a, uint32(g+16))) = b
	ax = av + 8
	if ax != 0 {
		g = aw
		av = ax
		goto B
	}
c:
	ay = K + 1
	if ay != ap {
		K = ay
		goto y
	}
	goto t
z:
	N = l0 + 16 + l<<2
	as = t
C:
	*(*int32)(unsafe.Add(a, uint32(N))) = b
	at = as - 1
	if at != 0 {
		N = N + 4
		as = at
		goto C
	}
	au = l + t
	goto A
}
func Fn5924(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, aB, b, x, S, aC, T, aD, s, t, U, aE, g, aF, aG, u int32
	var aH, h, aI, aJ, aK, aL, aM, l, aN, aO, aP, e, aQ, aR, aS, n int32
	var y, V, aT, W, aU, z, aV, X, A, aW, Y, aX, B, o, Z, aa int32
	var ab, aY, aZ, ac, a0, d, a1, p, q, C, a2, ad, D, a3, E, a4 int32
	var a5, a6, a7, a8, a9, ba, F, bb, G, bc, ae, H, bd, af, be, bf int32
	var bg, i, bh, v, bi, r, I, bj, ag, J, bk, K, bl, bm, bn, bo int32
	var L, ah, bp, ai, bq, br, bs, aj, ak, bt, bu, c, N, j, w, al int32
	var O, am, an, ao, f, ap, aq, bv, ar, bw, bx, by, as, bz, bA, k int32
	var at, bB, bC, bD, bE, au int32
	var bF, bG, bH, P, bI, bJ, bK, av, aw, ax, bL, ay, bM, Q, az, aA int64
	var bN int64
	var bO, bP, bQ, bR float64
	_, _, _, _, _ = a9, bt, bw, bz, bD
	R = 0
	aB = m.G0
	b = aB - 1072
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if S == R {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	T = l0 + 16
	aD = *(*int32)(unsafe.Add(a, uint32(x)+16))
	s = R
	t = aD
	U = S
j:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aE == 0 {
		k = s
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	if g == 0 {
		k = s
		goto c
	}
	aF = Fn5545(m, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		k = s
		goto c
	}
	u = 0
	aH = m.G0
	h = aH - 16
	m.G0 = h
	aI = Fn5446(m, g, 9350386, 28)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI < 0 {
		e = u
		goto d
	}
	aK = Fn5451(m, g, h+12, h+8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		e = u
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bF = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	l = Fn5907(m, g, aM, 0, bF)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if l == 0 {
		e = u
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if aO != 42 {
		goto f
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l)+24))
	if bG <= 0 {
		goto f
	}
	e = l
d:
	m.G0 = h + 16
	if e == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	Fn11315(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if 0 < bH {
		goto l
	}
m:
	ar = 0
	bw = Fn5447(m, g, ar, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn5905(m, e, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	au = ar
n:
	m.G0 = b + 1072
	return au
e:
	bC = *(*int32)(unsafe.Add(a, _consts[30]))
	bD = Fn9980(m, bC, 8933097, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	au = -1
	goto n
o:
	if k == 0 {
		goto e
	}
	Fn5905(m, k, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto e
c:
	at = U - 1
	if at != 0 {
		s = k
		t = t + (aC<<1&8 ^ 24)
		U = at
		goto j
	}
	goto o
a:
	return 0
f:
	Fn5905(m, l, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = u
	goto d
g:
	bz = Fn5447(m, g, 0, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	k = as
	goto c
k:
	as = 0
	goto g
b:
	base.MemoryFill(m, T, int32(0), int32(65536))
	as = e
	goto g
l:
	P = 0
p:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+32))
	n = *(*int32)(unsafe.Add(a, uint32(aS+base.I32_wrap_i64(P)<<2)))
	bI = *(*int64)(unsafe.Add(a, uint32(n)+24))
	if bI < 3 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+32))
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	if aT != 58 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	if aU != 58 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if aV != 42 {
		goto b
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(z)+24))
	if bJ < 2 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(z)+32))
	A = *(*int32)(unsafe.Add(a, uint32(X)))
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if aW != 36 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aX != 58 {
		goto b
	}
	bK = *(*int64)(unsafe.Add(a, uint32(A)+8))
	B = *(*int32)(unsafe.Add(a, uint32(W)+4))
	o = *(*int32)(unsafe.Add(a, uint32(V)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	ab = Fn9111(m, b+16, 1024, 8952218, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	ac = Fn11250(m, aZ, b+16, ab)
	a = m.M
	if ac != 0 {
		goto q
	}
	d = Fn9462(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = p
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(o)
	q = d + 8
	*(*uint8)(unsafe.Add(a, uint32(q)+20)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*float64)(unsafe.Add(a, uint32(C)+24))
	bP = *(*float64)(unsafe.Add(a, uint32(C)+32))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+68)))
	ad = 0
	D = Fn5544(m, Z, base.I32_wrap_i64(bK), aa, bO, bP, a2, ad, ad)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	Fn5436(m, D, a5, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = d
	a9 = Fn11292(m, a8, b+16, ab, b+1056)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(n)+24))
	if av < 4 {
		c = d
		goto h
	}
	F = 12
	aw = 3
	ax = av
r:
	bb = *(*int32)(unsafe.Add(a, uint32(n)+32))
	G = *(*int32)(unsafe.Add(a, uint32(bb+F)))
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if bc != 42 {
		goto b
	}
	bL = *(*int64)(unsafe.Add(a, uint32(G)+24))
	if bL < 2 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G)+32))
	H = *(*int32)(unsafe.Add(a, uint32(ae)))
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if bd != 36 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	be = *(*int32)(unsafe.Add(a, uint32(af)))
	if be != 58 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if ay != 0 {
		goto s
	}
	Q = ax
t:
	az = aw + 1
	if az < Q {
		F = F + 4
		aw = az
		ax = Q
		goto r
	}
	c = d
h:
	N = base.I32_extend16_s(B)
	j = base.I32_extend16_s(o)
	if N < j {
		goto i
	}
	w = (B - o + 1) & 7
	if w != 0 {
		goto u
	}
	an = j
v:
	if uint32(N-j) < 7 {
		goto i
	}
	ao = j + w + (N ^ -1)
	f = l0 + an<<2
w:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = c
	*(*int32)(unsafe.Add(a, uint32(f+40))) = c
	*(*int32)(unsafe.Add(a, uint32(f+36))) = c
	ap = f + 32
	*(*int32)(unsafe.Add(a, uint32(ap))) = c
	*(*int32)(unsafe.Add(a, uint32(f+28))) = c
	*(*int32)(unsafe.Add(a, uint32(f+24))) = c
	*(*int32)(unsafe.Add(a, uint32(f+20))) = c
	*(*int32)(unsafe.Add(a, uint32(f+16))) = c
	aq = ao + 8
	if aq != 0 {
		ao = aq
		f = ap
		goto w
	}
i:
	*(*uint16)(unsafe.Add(a, uint32(b)+1054)) = uint16(B)
	*(*uint16)(unsafe.Add(a, uint32(b)+1052)) = uint16(o)
	Fn11514(m, c+8, b+1052)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aA = P + 1
	bN = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if aA < bN {
		P = aA
		goto p
	}
	goto m
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	c = a0
	goto h
s:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(H)+16))
	i = Fn9462(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = v
	bi = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+36)) = uint16(bi)
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(o)
	r = i + 8
	*(*uint8)(unsafe.Add(a, uint32(r)+20)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*float64)(unsafe.Add(a, uint32(I)+24))
	bR = *(*float64)(unsafe.Add(a, uint32(I)+32))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(I)+68)))
	ag = 0
	J = Fn5544(m, bg, base.I32_wrap_i64(ay), bf, bQ, bR, bj, ag, ag)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(K)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(K)+20))
	Fn5436(m, J, bm, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if L == 0 {
		goto x
	}
	bs = *(*int32)(unsafe.Add(a, uint32(L)+36))
	aj = L
	ak = bs
y:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = i
	bt = Fn11302(m, aj, ak, b+1056)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(n)+24))
	Q = bM
	goto t
x:
	ah = Fn9462(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ah
	ai = 0
	Fn11252(m, ah, ai, 4524, ai)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aj = br
	ak = 1
	goto y
u:
	al = w
	O = T + j<<2
z:
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	am = al - 1
	if am != 0 {
		al = am
		O = O + 4
		goto z
	}
	an = j + w
	goto v
}
func Fn6227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, bI, i, ay, az, bJ, P, aA, aB, aC, bK, bL, r, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, bM, bN, c, Q, g, aN, bO, bP, aO int32
	var bQ, n, bR, bS, bT, bU, s, o, bV, aP, bW, R, S, aQ, aR, aS int32
	var y, aT, z, aU, bX, bY, t, A, bZ, j, b0, aV, aW, b1, b2, T int32
	var U, b3, aX, V, aY, B, C, b4, aZ, b5, b6, a0, W, a1, X, D int32
	var b7, E, a2, Y, Z, aa, k, a3, b8, b9, ab, ac, ca, a4, ad, a5 int32
	var F, G, cb, a6, cc, cd, a7, ae, a8, af, ag, ce, cf, cg, e, h int32
	var ah, a9, ch, ci, cj, ck, cl, d, p, f, cm, ba, cn, ai, aj, bb int32
	var bc, bd, H, be, I, bf, co, cp, bg, cq, ak, al, bh, bi, bj, J int32
	var bk, K, bl, bm, am, u, bn, cr, bo, cs, v, ct, bp, cu, bq, cv int32
	var br, cw, cx, an, cy, cz, bs, cA, ao, cB, cC, bt, cD, cE, bu, b int32
	var q, cF, cG, cH, w, cI, cJ, cK, cL, bv, cM, bw, cN, cO, bx, cP int32
	var cQ, x, by, cR, cS, ap, aq, cT, bz, cU, cV, cW, bA, cX, cY, cZ int32
	var c0, bB, c1, ar, l, bC, c2, c3, as, at, c4, bD, au, bE, L, N int32
	var c5, bF, c6, c7, bG, av, bH, aw, ax int32
	var c8 int64
	_, _, _, _, _ = bT, b1, b8, ck, c2
	O = 0
	bI = m.G0
	i = bI - 32
	m.G0 = i
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ay-3) <= 4294967293 {
		goto E
	}
	P = l0 + 48
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aA != 6 {
		goto F
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	r = bL
r:
	aD = 0
	if ay == 1 {
		c = aD
		goto g
	}
	aE = l0 - -64
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aF == 8 {
		goto G
	}
	if aF == 1 {
		c = aD
		goto g
	}
	aG = aE
	aH = 2
	aI = 19
H:
	aJ = aI
	aK = 9
	aL = aG
	aM = aH
I:
	Fn9525(m, aK, aM, 0, aJ, aL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
a:
	m.G0 = i + 32
	return
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(Q-16)))
	if g == 0 {
		goto J
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		E = n
		goto h
	}
	if c == 0 {
		E = n
		goto h
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bR&16 != 0 {
		goto K
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if s != o {
		goto L
	}
	t = n
	A = s
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(Q-12)))
	if bZ == A {
		E = t
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t != 0 {
		goto N
	}
O:
	aV = A + 88
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aW == 0 {
		goto P
	}
	T = aW
Q:
	U = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(U+(b3|T)<<2)))
	if aX == -1 {
		goto R
	}
	V = aX + U
	aY = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if aY == j {
		X = V
		goto s
	}
	B = V
	C = aY
S:
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if b4 != T {
		goto i
	}
	if C == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aZ != b5 {
		goto i
	}
	b6 = Fn27942(m, C+16, j+16, aZ)
	a = m.M
	if b6 == 0 {
		X = B
		goto s
	}
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if a0 == -1 {
		goto T
	}
	W = a0 + U
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if a1 != j {
		B = W
		C = a1
		goto S
	}
	X = W
s:
	D = X
t:
	if D != 0 {
		goto U
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = b7
V:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aa == 0 {
		b = c
		q = Z
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a3 == 0 {
		goto W
	}
	ab = a3
X:
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac+(ca|ab)<<2)))
	if a4 == -1 {
		goto Y
	}
	ad = a4 + ac
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if a5 == k {
		af = ad
		goto u
	}
	F = ad
	G = a5
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if cb != ab {
		goto j
	}
	if G == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a6 != cc {
		goto j
	}
	cd = Fn27942(m, G+16, k+16, a6)
	a = m.M
	if cd == 0 {
		af = F
		goto u
	}
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if a7 == -1 {
		goto aa
	}
	ae = a7 + ac
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if a8 != k {
		F = ae
		G = a8
		goto Z
	}
	af = ae
u:
	ag = af
v:
	if ag == 0 {
		b = c
		q = Z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
G:
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	c = bN
	goto g
E:
	az = 1
	Fn9524(m, az, 2)
	a = m.M
	bJ = m.ExcPending
	if bJ == 0 {
		aJ = 0
		aK = az
		aL = O
		aM = O
		goto I
	}
b:
	return
F:
	aB = 1
	if aA == aB {
		r = O
		goto r
	}
	aC = Fn9542(m, P, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	if aC != 0 {
		r = aC
		goto r
	}
	aG = P
	aH = aB
	aI = 5
	goto H
J:
	aN = *(*int32)(unsafe.Add(a, _consts[31]))
	if aN != 0 {
		goto ab
	}
ac:
	aO = 0
	Fn11869(m, aO, 8491073, aO)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	goto a
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	bP = *(*int32)(unsafe.Add(a, _consts[32]))
	if bO == bP {
		goto a
	}
	goto ac
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
ad:
	if b == 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(c0) < 1073741824 {
		goto c
	}
	bB = Fn11492(m, b)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	if bB == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+24))
	if ar == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bC == 0 {
		goto ae
	}
	as = bC
af:
	at = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(at+(c4|as)<<2)))
	if bD == -1 {
		goto ag
	}
	au = bD + at
	bE = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if bE == l {
		aw = au
		goto w
	}
	L = au
	N = bE
ah:
	c5 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if c5 != as {
		goto k
	}
	if N == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bF != c6 {
		goto k
	}
	c7 = Fn27942(m, N+16, l+16, bF)
	a = m.M
	if c7 == 0 {
		aw = L
		goto w
	}
k:
	bG = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bG == -1 {
		goto ai
	}
	av = bG + at
	bH = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if bH != l {
		L = av
		N = bH
		goto ah
	}
	aw = av
w:
	ax = aw
x:
	if ax == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
d:
	cF = *(*int32)(unsafe.Add(a, uint32(q)+200))
	if cF == 0 {
		goto ad
	}
	if b == 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(q)+212))
	if cG == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = Fn11547(m, b, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if cJ&8 != 0 {
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cK + 1
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cL | 8
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bv
	cM = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if cM&64 != 0 {
		goto aj
	}
	bw = 262
ak:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bw
	cN = *(*int32)(unsafe.Add(a, uint32(q)+212))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bx = 0
	Fn10032(m, cN, b, cO, l1, 1, i+16, bx, bx)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if cQ != 10 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if by == 1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = by - 1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	if bz&65280 == 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = cU + 1
l:
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cV & -9
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	bA = cW - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	if bA == 0 {
		goto am
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cY&-1008 != 0 {
		goto a
	}
	Fn11207(m, b)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto b
	}
	goto a
y:
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == f {
		u = p
		goto f
	}
	if p&1 != 0 {
		u = p
		goto f
	}
	if d == 0 {
		am = p
		goto z
	}
	if 3 < uint32(p&7) {
		am = p
		goto z
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if cm&1 != 0 {
		goto an
	}
	bd = d
ao:
	H = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	be = base.B2i32(H == f)
	if H == f {
		I = be
		goto m
	}
	if H != 0 {
		bd = H
		goto ao
	}
	I = be
m:
	bf = I
ap:
	if bf != 0 {
		goto aq
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cp&1 != 0 {
		goto ar
	}
	bj = f
as:
	J = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	bk = base.B2i32(J == d)
	if J == d {
		K = bk
		goto n
	}
	if J != 0 {
		bj = J
		goto as
	}
	K = bk
n:
	bl = K
at:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bl != 0 {
		u = bm
		goto f
	}
	am = bm
z:
	if am&16 == 0 {
		b = c
		q = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
au:
	cj = *(*int32)(unsafe.Add(a, _consts[32]))
	ck = Fn9980(m, cj, 8676049, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	goto a
o:
	if r == 0 {
		goto av
	}
	a9 = Fn10037(m, r)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if a9 != 0 {
		d = a9
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	Fn11869(m, 0, 8880636, i)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	goto a
U:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(D)))
	e = cg
	h = cf
	ah = 0
	goto o
aw:
	ce = *(*int32)(unsafe.Add(a, uint32(Y)+200))
	if ce != 0 {
		goto e
	}
	goto c
h:
	if c != 0 {
		goto ax
	}
	a2 = Q - 12
ay:
	Y = *(*int32)(unsafe.Add(a, uint32(a2)))
	if E != 0 {
		e = E
		h = Y
		ah = base.B2i32(c == 0)
		goto o
	}
	if c == 0 {
		goto aw
	}
	Z = Y
	goto V
K:
	bS = *(*int32)(unsafe.Add(a, _consts[32]))
	bT = Fn9980(m, bS, 8549294, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	goto a
L:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if bV&1 != 0 {
		goto az
	}
	aS = s
aA:
	y = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aT = base.B2i32(y == o)
	if y == o {
		z = aT
		goto p
	}
	if y != 0 {
		aS = y
		goto aA
	}
	z = aT
p:
	aU = z
aB:
	if aU == 0 {
		goto au
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	t = bY
	A = bX
	goto M
az:
	aP = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if aP == 0 {
		goto aC
	}
	bW = *(*int32)(unsafe.Add(a, uint32(s)+288))
	R = bW
	S = aP - 1
aD:
	aQ = *(*int32)(unsafe.Add(a, uint32(R)))
	aR = base.B2i32(aQ == o)
	if aQ == o {
		z = aR
		goto p
	}
	if S != 0 {
		R = R + 4
		S = S - 1
		goto aD
	}
	z = aR
	goto p
aC:
	aU = 0
	goto aB
N:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if b0&4 != 0 {
		e = t
		h = A
		ah = 0
		goto o
	}
	goto O
P:
	b1 = Fn11765(m, j)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = b2
	goto Q
R:
	D = 0
	goto t
T:
	D = 0
	goto t
ax:
	a2 = c + 16
	goto ay
W:
	b8 = Fn11765(m, k)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ab = b9
	goto X
Y:
	ag = 0
	goto v
aa:
	ag = 0
	goto v
av:
	d = 0
	goto y
f:
	if u&512 == 0 {
		goto A
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bn == 0 {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cr != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
an:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if ba == 0 {
		goto aE
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+288))
	ai = cn
	aj = ba - 1
aF:
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	bc = base.B2i32(bb == f)
	if bb == f {
		I = bc
		goto m
	}
	if aj != 0 {
		ai = ai + 4
		aj = aj - 1
		goto aF
	}
	I = bc
	goto m
aE:
	bf = 0
	goto ap
aq:
	co = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = co
	goto f
ar:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if bg == 0 {
		goto aG
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)+288))
	ak = cq
	al = bg - 1
aH:
	bh = *(*int32)(unsafe.Add(a, uint32(ak)))
	bi = base.B2i32(bh == d)
	if bh == d {
		K = bi
		goto n
	}
	if al != 0 {
		ak = ak + 4
		al = al - 1
		goto aH
	}
	K = bi
	goto n
aG:
	bl = 0
	goto at
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
A:
	if ah != 0 {
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bo != 0 {
		goto aI
	}
aJ:
	v = c
aK:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	bp = v + ct
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+8)))
	if cu != 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(cv) < 1073741824 {
		goto C
	}
	if bq&4 == 0 {
		goto C
	}
	br = Fn11492(m, v)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	if br != 0 {
		v = br
		goto aK
	}
	goto a
B:
	if u&16 == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if cx == 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if an&1 != 0 {
		goto aL
	}
	bs = an
aM:
	if bs != 0 {
		goto D
	}
	Fn11577(m, h)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
D:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if ao&1 != 0 {
		goto aN
	}
	bt = ao
aO:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bt+cD<<4)+8)))
	if cE != 0 {
		goto aP
	}
	bu = 2
aQ:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bu
	goto a
aI:
	cs = *(*int32)(unsafe.Add(a, uint32(bo)))
	if cs != 0 {
		goto B
	}
	goto aJ
aR:
	if bq&1 == 0 {
		b = v
		q = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
C:
	goto aR
aL:
	cy = *(*int32)(unsafe.Add(a, _consts[3]))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+an)))
	bs = cz
	goto aM
aN:
	cB = *(*int32)(unsafe.Add(a, _consts[3]))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+ao)))
	bt = cC
	goto aO
aP:
	bu = 3
	goto aQ
aj:
	bw = 6
	goto ak
al:
	c8 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cR
	*(*int64)(unsafe.Add(a, uint32(l1))) = c8
	Fn9481(m, x)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	goto l
am:
	Fn11591(m, b)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	goto a
ae:
	c2 = Fn11765(m, l)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	as = c3
	goto af
ag:
	ax = 0
	goto x
ai:
	ax = 0
	goto x
}
func Fn8569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var d, aW, b, aX, aY, aZ, a0, a1, a2, a3, Q, a4, r, s, l, R int32
	var ak, S, al, z, am, T, U, A, an, V, ao, B, ap, g, e, h int32
	var t, a5, C, D, W, X, aq, Y, ar, as, Z, u, v, w, n, o int32
	var p, E, F, at, au, aa, av, aw, ax, G, H, a6, a7, ab, ay, az int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, aA, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, aB, bq, c, br, bs, ac, bt, ad, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, aC int32
	var bO, bP, bQ, bR, bS, aD, bT, bU, bV, bW, bX, I, bY, aE, bZ, b0 int32
	var aF, b1, aG, aH, ae, b2, i, b3, b4, aI, b5, J, b6, b7, b8, aJ int32
	var b9, aK, ca, x, cb, cc, j, q, cd, ce, aL, k, af, aM, K, ag int32
	var L, ah, cf, cg, aN, ch, ci, aO, aP, cj, ck, cl, aQ, ai, aj, aR int32
	var cm, cn, co, cp, aS, N, cq, cr, aT, cs, ct, cu, cv, aU, cw, cx int32
	var cy, cz, cA, y, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, O int32
	var cM, P, cN, cO, cP, cQ, cR, cS, cT, cU, aV, cV, cW, cX, cY, cZ int32
	var c0, f int32
	_, _, _, _, _, _, _ = a7, bo, bW, b7, cb, cP, cT
	d = 0
	aW = m.G0
	b = aW - 576
	m.G0 = b
	if l5 == d {
		f = d
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+68))
	m.T0[aY].(func(*base.Module, int32))(m, b+12)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, l1, b+12)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 1 {
		f = d
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch Q - 3 {
	case 0:
		f = d
		goto b
	case 1:
		goto n
	default:
	}
	switch Q - 254 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	cT = Fn11843(m, b+8, 0, 8733349, b)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(aV)+556))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	m.T0[cX].(func(*base.Module, int32, int32, int32, int32))(m, aV, 2054, 9209277, cV)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	f = d
b:
	m.G0 = b + 576
	return f
a:
	return 0
n:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if bh == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l5 + 1
	bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bo = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, l1, b+12)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	f = d
	goto b
o:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l7))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l8))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l9))) = bf
	f = 1
	goto b
p:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+565)))
	if a4 != 0 {
		goto s
	}
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)+556))
	az = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if az != 0 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.T0[ba].(func(*base.Module, int32))(m, ab)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	f = 1
	goto b
s:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	s = r + 513
	l = b + 565
	R = 5
	if (s^l)&3 != 0 {
		goto v
	}
	if l&3 == 0 {
		goto w
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ak)
	if ak == 0 {
		goto x
	}
	S = r + 514
	al = 4
	z = b + 566
	if z&3 == 0 {
		g = S
		e = z
		h = al
		t = 1
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(am)
	if am == 0 {
		n = S
		o = z
		p = al
		goto c
	}
	T = r + 515
	U = 3
	A = b + 567
	if A&U == 0 {
		g = T
		e = A
		h = U
		t = 1
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(an)
	if an == 0 {
		n = T
		o = A
		p = U
		goto c
	}
	V = r + 516
	ao = 2
	B = b + 568
	if B&3 == 0 {
		g = V
		e = B
		h = ao
		t = 1
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(ap)
	if ap == 0 {
		n = V
		o = B
		p = ao
		goto c
	}
	g = r + 517
	e = b + 569
	h = 1
	t = 1
d:
	if t == 0 {
		G = g
		H = e
		goto f
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a5 == 0 {
		u = g
		v = e
		w = h
		goto g
	}
	if uint32(h) < 4 {
		u = g
		v = e
		w = h
		goto g
	}
	C = g
	D = e
	W = h
y:
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	aq = -2139062144
	if (16843008-X|X)&aq != aq {
		n = C
		o = D
		p = W
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	Y = 4
	ar = C + Y
	as = D + Y
	Z = W - Y
	if 3 < uint32(Z) {
		C = ar
		D = as
		W = Z
		goto y
	}
	u = ar
	v = as
	w = Z
g:
	if w == 0 {
		G = u
		H = v
		goto f
	}
	n = u
	o = v
	p = w
c:
	E = n
	F = o
	at = p
z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(au)
	if au == 0 {
		G = E
		H = F
		goto f
	}
	aa = 1
	av = E + aa
	aw = F + aa
	ax = at - aa
	if ax != 0 {
		E = av
		F = aw
		at = ax
		goto z
	}
	G = av
	H = aw
f:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(a6)
	a7 = Fn27955(m, H)
	a = m.M
	goto t
v:
	u = s
	v = l
	w = R
	goto g
w:
	g = s
	e = l
	h = R
	t = 1
	goto d
x:
	n = s
	o = l
	p = R
	goto c
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	m.T0[a8].(func(*base.Module, int32, int32, int32, int32))(m, ab, az, 9209277, b+52)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = 1
	goto b
A:
	aB = b + 28
	bq = m.G0
	c = bq - 608
	m.G0 = c
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	if ac != 0 {
		goto B
	}
C:
	ad = *(*int32)(unsafe.Add(a, _consts[33]))
	if ad != 0 {
		goto D
	}
E:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+68))
	m.T0[bw].(func(*base.Module, int32))(m, c+44)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+64))
	m.T0[bz].(func(*base.Module, int32))(m, c+24)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+58)) = uint8(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bE = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, l1, c+44)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto F
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, l1, c+24)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 1 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 42
	Fn11863(m, 2, 8951617, c+16)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+696))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	m.T0[bQ].(func(*base.Module, int32, int32))(m, l1+692, 6)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	I = d
j:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aE = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if aE != 0 {
		goto I
	}
J:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if aF == 0 {
		j = I
		goto k
	}
	m.T0[aF].(func(*base.Module, int32))(m, c+24)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	j = I
k:
	if j == 0 {
		goto K
	}
	q = l5 + 1
	if 32769 <= uint32(q) {
		goto L
	}
	aL = c - (l5+16)&-16
	m.G0 = aL
	k = aL
M:
	if l5 != 0 {
		goto N
	}
O:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l5+k))) = uint8(af)
	aM = 1
	if uint32(q) <= uint32(aM) {
		goto P
	}
	K = q
Q:
	if K != 1 {
		goto R
	}
	aj = af
S:
	aR = aj + k
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	cn = base.I32_rem_u_s(aj, int32(20))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l2+cn))))
	cp = cm ^ co
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(cp)
T:
	aS = 0
	N = Fn15623(m, j)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if N <= 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = N
	if uint32(N) <= uint32(l5+41) {
		goto V
	}
	cz = Fn9485(m, N)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cz
	y = Fn15648(m, j)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if y == 0 {
		goto h
	}
	cC = Fn14979(m, y)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC <= 0 {
		goto h
	}
	cE = Fn16395(m, y, 4)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE <= 0 {
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aB)))
	cH = Fn14984(m, y, cG, c+44, k, q)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if 0 < cH {
		goto W
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
W:
	Fn15645(m, y)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn15598(m, j)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	O = cL
l:
	if uint32(q) < 32769 {
		P = O
		goto i
	}
	Fn9438(m, k)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	P = O
i:
	m.G0 = c + 608
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	cN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	cP = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, l1, b+12)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9438(m, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	f = d
	goto b
q:
	bi = *(*int32)(unsafe.Add(a, uint32(aA)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	bl = Fn27948(m, bk, 8483891)
	a = m.M
	if bl != 0 {
		goto A
	}
	goto r
m:
	aH = 0
	ae = Fn9264(m, aG, 8990680, 8, aH, aH)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if ae == 0 {
		P = 0
		goto i
	}
	i = Fn9252(m, ae, -1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if i == 0 {
		x = d
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aI = Fn14289(m, i+16, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	J = Fn16147(m, aI)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn14230(m, aI)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aJ&64 != 0 {
		x = J
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		x = J
		goto e
	}
	if aJ&128 != 0 {
		goto X
	}
	Fn9438(m, i)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	x = J
e:
	cb = Fn9230(m, ae, 3)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	j = x
	goto k
B:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bt != 0 {
		aG = ac
		goto m
	}
	goto C
D:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bu != 0 {
		aG = ad
		goto m
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = 42
	Fn11863(m, 2, 8951658, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+696))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	m.T0[bI].(func(*base.Module, int32, int32))(m, l1+692, 6)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	I = d
	goto j
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aD = Fn14289(m, aC, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = Fn16147(m, aD)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn14230(m, aD)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	I = bU
	goto j
G:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aC != 0 {
		goto Y
	}
	goto H
I:
	m.T0[aE].(func(*base.Module, int32))(m, c+44)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto J
X:
	Fn27978(m, i)
	a = m.M
	x = J
	goto e
K:
	P = 0
	goto i
L:
	cd = Fn9485(m, q)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	k = cd
	goto M
N:
	base.MemoryCopy(m, k, l4, l5)
	goto O
P:
	K = aM
	goto Q
R:
	ag = l2
	L = af
Z:
	ah = L + k
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cg = base.I32_div_u_s(L, int32(20))
	aN = ag + cg*-20
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	ci = cf ^ ch
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ci)
	aO = 1
	aP = ah + aO
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aO))))
	cl = cj ^ ck
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(cl)
	aQ = 2
	ai = L + aQ
	if K&-2 != ai {
		ag = ag + aQ
		L = ai
		goto Z
	}
	if K&1 == 0 {
		goto T
	}
	aj = ai
	goto S
U:
	Fn15598(m, j)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	cs = *(*int32)(unsafe.Add(a, uint32(aT)+556))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	m.T0[ct].(func(*base.Module, int32, int32, int32, int32))(m, aT, 2000, 9209277, 8773135)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	O = aS
	goto l
V:
	Fn15598(m, j)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	cw = *(*int32)(unsafe.Add(a, uint32(aU)+556))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	m.T0[cx].(func(*base.Module, int32, int32, int32, int32))(m, aU, 2000, 9209277, 8750221)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	O = aS
	goto l
}
func Fn8578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, R, s, t, u, e, S, T, U, V, v, w, j, x, y int32
	var W, X, z, k, Y, A, B, l, Z, n, C, f, aa, D, ab, E int32
	var g, h, ac, ad, ae, af, ag, c, ah, F, ai, G, o, aj, ak, H int32
	var p, I, al, am, J, K, L, q, N, O, P, an, Q, r, ao, ap int32
	var b int32
	_ = ac
	d = 2
	switch l0 - d {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		b = d
		goto b
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto c
	case 11:
		goto o
	case 12:
		goto p
	default:
	}
	i = 0
	if l2-l1 < 2 {
		b = i
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 88 < uint32((R+95)&255) {
		b = i
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((s+-64)&255) < 63 {
		goto q
	}
	t = s & 255
	if uint32(t) < 161 {
		b = i
		goto b
	}
	if t != 255 {
		goto r
	}
	u = 0
s:
	return u
a:
	return 0
b:
	return b
c:
	b = 4
	goto b
p:
	O = 0
	P = l2 - l1
	if P < 2 {
		b = O
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((an+1)&255) < 130 {
		b = O
		goto b
	}
	Q = 2
	r = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if r < -1 {
		b = Q
		goto b
	}
	if 192 < uint32((r-127)&255) {
		b = Q
		goto b
	}
	if uint32(P) < 4 {
		goto a
	}
	if 9 < uint32((r-48)&255) {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((ao+1)&255) < 130 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if 10 <= uint32((ap-48)&255) {
		goto a
	}
	goto c
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 31 <= uint32((K+127)&255) {
		goto t
	}
	if l2-l1 < 2 {
		goto a
	}
u:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((q+-64)&255) < 63 {
		b = 2
		goto b
	}
	if 0 <= base.I32_extend8_s(q) {
		goto a
	}
	if uint32(q&255) < 253 {
		goto v
	}
	N = 0
w:
	return N
n:
	p = 0
	I = l1 + 2
	if uint32(l2) < uint32(I) {
		b = p
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch al&252 - 216 {
	case 0:
		goto x
	default:
	case 4:
		b = p
		goto b
	}
	return 2
m:
	if uint32(l2) <= uint32(l1) {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(c) < 194 {
		goto a
	}
	if uint32(c) <= 223 {
		goto y
	}
	if uint32(c) <= 239 {
		goto z
	}
	if 244 < uint32(c) {
		goto a
	}
	if uint32(l2) < uint32(l1+4) {
		goto a
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if -65 < o {
		goto a
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	if -65 < aj {
		goto a
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	if -65 < ak {
		goto a
	}
	if base.B2i32(c == 240)&base.B2i32(uint32(o) < 4294967184) != 0 {
		goto a
	}
	H = 4
	if c != 244 {
		b = H
		goto b
	}
	if uint32(o) < 4294967184 {
		b = H
		goto b
	}
	goto a
l:
	g = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 0 <= g {
		goto a
	}
	h = l2 - l1
	ac = base.B2i32(h < 2)
	if h < 2 {
		goto d
	}
	if 93 < uint32((g+95)&255) {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((ad+1)&255) < 162 {
		goto a
	}
	return 2
k:
	if uint32(l2) <= uint32(l1) {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(f) < 194 {
		goto a
	}
	if uint32(f) <= 223 {
		goto A
	}
	if 239 < uint32(f) {
		goto a
	}
	if uint32(l2) < uint32(l1+3) {
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if -65 < D {
		goto a
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	if -65 < ab {
		goto a
	}
	E = 3
	if f != 224 {
		b = E
		goto b
	}
	if uint32(D) <= 4294967199 {
		goto a
	}
	b = E
	goto b
j:
	l = 0
	if l2-l1 < 2 {
		b = l
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 125 < uint32((Z+127)&255) {
		b = l
		goto b
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((n+-64)&255) < 63 {
		goto B
	}
	if 0 <= n {
		b = l
		goto b
	}
	if n != -1 {
		goto C
	}
	C = 0
D:
	return C
i:
	k = 0
	if l2-l1 < 2 {
		b = k
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 86 < uint32((Y+95)&255) {
		b = k
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32(A) < 161 {
		b = k
		goto b
	}
	if A != 255 {
		goto E
	}
	B = 0
F:
	return B
h:
	y = 0
	if l2-l1 < 2 {
		b = y
		goto b
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 0 <= W {
		b = y
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 162 <= uint32((X+1)&255) {
		goto G
	}
	z = 0
H:
	return z
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 31 <= uint32((v+127)&255) {
		goto I
	}
	if l2-l1 < 2 {
		goto a
	}
J:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((j+-64)&255) < 63 {
		b = 2
		goto b
	}
	if 0 <= base.I32_extend8_s(j) {
		goto a
	}
	if uint32(j&255) < 253 {
		goto K
	}
	x = 0
L:
	return x
f:
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 0 <= e {
		goto a
	}
	if 162 <= uint32((e+1)&255) {
		goto M
	}
	if e == -114 {
		goto N
	}
	if l2-l1 < 3 {
		goto a
	}
	if e != -113 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((U+1)&255) < 162 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((V+1)&255) < 162 {
		goto a
	}
	return 3
q:
	return 2
r:
	u = 2
	goto s
M:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((S+1)&255) < 162 {
		goto a
	}
	b = 2
	goto b
N:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 63 <= uint32((T+95)&255) {
		goto a
	}
	b = 2
	goto b
I:
	w = 0
	if l2-l1 < 2 {
		b = w
		goto b
	}
	if uint32((v+32)&255) < 29 {
		goto J
	}
	b = w
	goto b
K:
	x = 2
	goto L
G:
	z = 2
	goto H
E:
	B = 2
	goto F
B:
	return 2
C:
	C = 2
	goto D
A:
	if uint32(l2) < uint32(l1+2) {
		goto a
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if -64 <= aa {
		goto a
	}
	b = d
	goto b
d:
	if h < 2 {
		goto e
	}
	if g != -114 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 63 <= uint32((ae+95)&255) {
		goto a
	}
	return 2
e:
	if h < 3 {
		goto a
	}
	if g != -113 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((af+1)&255) < 162 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((ag+1)&255) < 162 {
		goto a
	}
	return 3
y:
	if uint32(l2) < uint32(l1+2) {
		goto a
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if -64 <= ah {
		goto a
	}
	b = d
	goto b
z:
	if uint32(l2) < uint32(l1+3) {
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if -65 < F {
		goto a
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	if -65 < ai {
		goto a
	}
	G = 3
	if c != 224 {
		b = G
		goto b
	}
	if uint32(F) <= 4294967199 {
		goto a
	}
	b = G
	goto b
x:
	if uint32(l2) < uint32(l1+4) {
		b = p
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if am&252 == 220 {
		goto O
	}
	J = 0
P:
	return J
O:
	J = 4
	goto P
t:
	L = 0
	if l2-l1 < 2 {
		b = L
		goto b
	}
	if uint32((K+32)&255) < 29 {
		goto u
	}
	b = L
	goto b
v:
	N = 2
	goto w
}
func Fn9154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, aE, d, q, b, aF, H, I, r, J, j, aG, K, L, s, aH int32
	var t, aI, N, aJ, h, O, P, aK, Q, k, aL, aM, aN, aO, aP, aQ int32
	var aR, R, S, e, u, T, v, U, l, V, W, aS, X, aT, Y, aU int32
	var aV, aW, aX, Z, aa, f, w, ab, x, ac, n, ad, ae, aY, af, aZ int32
	var ag, a0, a1, a2, a3, ah, ai, c, y, aj, ak, a4, z, al, a5, a6 int32
	var a7, a8, a9, A, ba, bb, B, am, an, bc, bd, be, C, ao, D, ap int32
	var o, aq, ar, bf, as, bg, at, bh, bi, bj, bk, au, av, g, E, aw int32
	var F, ax, p, ay, az, bl, aA, bm, aB, bn, bo, bp, bq, aC, aD, br int32
	var i int32
	G = 0
	aE = m.G0
	d = aE - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = G
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = q
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = l0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF + 1
	H = 0
	if b+8 != l0 {
		i = H
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I <= r {
		i = H
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	J = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	j = I - r
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	K = aG + r
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	if L&1 == J {
		goto s
	}
	t = Fn9436(m, 28)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	N = Fn9436(m, j)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = N
	if j != 0 {
		goto t
	}
u:
	h = t
	O = 1
v:
	P = 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = P
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	aK = L & P
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	Q = d + 24
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	k = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b, l1, Q, d+16, d+12, k)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(aQ+aR) <= uint32(aP) {
		goto w
	}
	R = 0
x:
	switch R {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
		i = k
	}
b:
	m.G0 = d + 32
	return i
q:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = l1
	goto r
s:
	s = Fn9460(m)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		*(*int32)(unsafe.Add(a, uint32(s)+12)) = K
		*(*int64)(unsafe.Add(a, uint32(s))) = 0
		h = s
		O = G
		goto v
	}
a:
	return 0
t:
	base.MemoryCopy(m, N, K, j)
	goto u
c:
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if av != 0 {
		goto B
	}
C:
	aD = 0
	Fn9216(m, b, aD, 2, 1, 49, 8997850, aD)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	i = -1
	goto b
d:
	i = 0
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ai == 0 {
		i = k
		goto b
	}
	c = ai
D:
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(y) <= uint32(aj-ak) {
		goto E
	}
	z = y + aj
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if a5&1 != 0 {
		goto F
	}
	a8 = Fn9486(m, al, z)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	A = a8
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	B = ba
	am = bb
	an = A
H:
	if B != 0 {
		goto I
	}
J:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+120))
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd + be
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C != 0 {
		goto K
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap == 0 {
		o = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = D
	o = D
e:
	if o == 0 {
		goto L
	}
	ar = o
M:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = C
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	as = bf - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	if as != 0 {
		goto f
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bg != 1 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if bh == 1 {
		goto O
	}
	Fn9438(m, at)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
g:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if bj == 1 {
		goto P
	}
	Fn9438(m, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
f:
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if au != 0 {
		c = au
		goto D
	}
	goto d
z:
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aa == 0 {
		i = k
		goto b
	}
	f = aa
Q:
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w != 0 {
		goto R
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ac == 0 {
		n = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = x
	n = x
h:
	if n == 0 {
		goto S
	}
	ae = n
T:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = w
U:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	af = aY - 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = af
	if af != 0 {
		goto i
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if aZ != 1 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	if a0 == 1 {
		goto V
	}
	Fn9438(m, ag)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
j:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	if a2 == 1 {
		goto W
	}
	Fn9438(m, f)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
i:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ah != 0 {
		f = ah
		goto Q
	}
	goto d
y:
	S = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if S == 0 {
		goto c
	}
	e = S
X:
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u != 0 {
		goto Y
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U == 0 {
		l = v
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = v
	l = v
k:
	if l == 0 {
		goto Z
	}
	W = l
aa:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = u
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	X = aS - 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = X
	if X != 0 {
		goto l
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if aT != 1 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	if aU == 1 {
		goto ac
	}
	Fn9438(m, Y)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
m:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	if aW == 1 {
		goto ad
	}
	Fn9438(m, e)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
l:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if Z != 0 {
		e = Z
		goto X
	}
	goto c
w:
	R = aN
	goto x
Y:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	l = T
	goto k
Z:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if V == 0 {
		goto ab
	}
	W = V
	goto aa
ac:
	Fn27978(m, Y)
	a = m.M
	goto m
ad:
	Fn27978(m, e)
	a = m.M
	goto l
R:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	n = ab
	goto h
S:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ad == 0 {
		goto U
	}
	ae = ad
	goto T
V:
	Fn27978(m, ag)
	a = m.M
	goto j
W:
	Fn27978(m, f)
	a = m.M
	goto i
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	B = y
	am = ak
	an = a4
	goto H
F:
	a6 = Fn9492(m, al, z)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	A = a6
	goto G
I:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, am+an, bc, B)
	goto J
K:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ao
	o = ao
	goto e
L:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aq == 0 {
		goto N
	}
	ar = aq
	goto M
O:
	Fn27978(m, at)
	a = m.M
	goto g
P:
	Fn27978(m, c)
	a = m.M
	goto f
B:
	g = av
ae:
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E != 0 {
		goto af
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ax == 0 {
		p = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = F
	p = F
n:
	if p == 0 {
		goto ag
	}
	az = p
ah:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = E
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aA = bl - 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aA
	if aA != 0 {
		goto o
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if bm != 1 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+21)))
	if bn == 1 {
		goto aj
	}
	Fn9438(m, aB)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
p:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+21)))
	if bp == 1 {
		goto ak
	}
	Fn9438(m, g)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
o:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aC != 0 {
		g = aC
		goto ae
	}
	goto C
af:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aw
	p = aw
	goto n
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ay == 0 {
		goto ai
	}
	az = ay
	goto ah
aj:
	Fn27978(m, aB)
	a = m.M
	goto p
ak:
	Fn27978(m, g)
	a = m.M
	goto o
}
func Fn9248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, aC, b, B, aD, aE, aF, aG, aH, aI, c, aJ, C, aK, D, aL int32
	var aM, aN, E, aO, F, aP, aQ, t, n, G, H, o, u, p, I, J int32
	var aR, aS, aT, K, L, aU, N, aV, aW, aX, e, O, P, aY, aZ, a0 int32
	var a1, Q, a2, v, w, f, R, S, a3, a4, a5, a6, T, x, a7, U int32
	var a8, a9, y, V, ba, q, W, g, X, Y, bb, bc, bd, be, Z, aa int32
	var h, ab, ac, bf, bg, bh, bi, ad, ae, bj, bk, bl, z, af, bm, ag int32
	var ah, ai, aj, ak, k, l, r, bn, bo, al, bp, bq, am, i, an, ao int32
	var br, bs, bt, bu, ap, aq, j, ar, as, bv, bw, bx, by, at, au, bz int32
	var bA, bB, s, av, aw, ax, bC, ay, bD, bE, az, bF, aA, bG, bH, bI int32
	var aB, bJ, bK, bL, d int32
	_, _, _ = aF, aL, aP
	A = 0
	aC = m.G0
	b = aC - 1088
	m.G0 = b
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if B&352 == 64 {
		goto p
	}
q:
	c = l1 | l2
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aJ == 0 {
		o = A
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if aK != 0 {
		goto r
	}
	E = C
s:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aO & 2147483647
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if F != 0 {
		goto t
	}
u:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == 0 {
		o = A
		goto e
	}
	n = t
v:
	G = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if G == 0 {
		goto w
	}
	if c == 0 {
		goto g
	}
	if G != 1 {
		goto g
	}
	aB = 8648500
x:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bK
	Fn8924(m, 0, 2, aB, b+48)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
b:
	d = -1
c:
	m.G0 = b + 1088
	return d
p:
	aD = B | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aF = Fn27888(m, aE)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		aH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		aI = aH & 65279
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(aI)
		goto q
	}
a:
	return 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 0 {
		goto y
	}
z:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if L&2 != 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
d:
	if L&1 != 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if ag == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	default:
		k = l1
		l = l2
	}
i:
	r = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, k, l, l0+104)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if r != 0 {
		goto E
	}
	al = 0
F:
	if al != 0 {
		goto f
	}
	if r == 0 {
		goto G
	}
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if am != 0 {
		goto I
	}
J:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aq == 0 {
		d = r
		goto c
	}
	j = aq
K:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ar != 2 {
		goto L
	}
M:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, j, k, l)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == -1 {
		au = j
		goto j
	}
N:
	at = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if at != 0 {
		j = at
		goto K
	}
	d = r
	goto c
r:
	D = 0
	aL = Fn9231(m, l0, D, D, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = aN
	goto s
t:
	aP = m.T0[F].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto u
O:
	o = t
	goto e
w:
	aB = 8839280
	goto x
g:
	H = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if H != 0 {
		n = H
		goto v
	}
	goto O
y:
	p = u
P:
	I = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if I != 0 {
		goto Q
	}
	J = 8839280
R:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	Fn8924(m, 0, 2, J, b+32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
k:
	K = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if K != 0 {
		p = K
		goto P
	}
	goto z
Q:
	if c == 0 {
		goto k
	}
	if I != 1 {
		goto k
	}
	J = 8648500
	goto R
l:
	bG = *(*int32)(unsafe.Add(a, uint32(aA)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bH
	Fn8924(m, 0, 2, 8923403, b+16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
A:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if l1 <= x {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if a7+x-U < l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l1 - x + U
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	a9 = a8 & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(a9)
	y = 0
	V = base.B2i32(c == y)
	ba = m.G0
	q = ba - 16
	m.G0 = q
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if W != 0 {
		goto S
	}
T:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aa == 0 {
		z = y
		goto m
	}
	h = aa
U:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ac = 0
	if base.B2i32(ab != 2)&base.B2i32(V&base.B2i32(ab == 1) == ac) == ac {
		goto V
	}
W:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ad != 0 {
		h = ad
		goto U
	}
	z = y
m:
	m.G0 = q + 16
	if z != 0 {
		goto X
	}
	af = 0
Y:
	d = af
	goto c
B:
	if l1 <= 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if aU-N < l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l1 + N
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aV + l1
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	aX = aW & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(aX)
	if o != 0 {
		goto Z
	}
	v = u
aa:
	w = 0
	if v == w {
		d = w
		goto c
	}
	f = v
ab:
	R = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if R != 2 {
		goto ac
	}
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, l1, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != -1 {
		goto n
	}
	aA = f
	goto l
Z:
	e = o
ae:
	O = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if O != 2 {
		goto af
	}
ag:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, l1, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == -1 {
		aA = e
		goto l
	}
ah:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if Q != 0 {
		e = Q
		goto ae
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = a2
	goto aa
af:
	P = 0
	if base.B2i32(c == P)&base.B2i32(O == 1) == P {
		goto ah
	}
	goto ag
ai:
	d = w
	goto c
n:
	T = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if T != 0 {
		f = T
		goto ab
	}
	goto ai
ac:
	S = 0
	if base.B2i32(c == S)&base.B2i32(R == 1) == S {
		goto n
	}
	goto ad
o:
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	Fn8924(m, 0, 2, 8923403, q)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	z = -1
	goto m
S:
	g = W
aj:
	X = *(*int32)(unsafe.Add(a, uint32(g)+36))
	Y = 0
	if base.B2i32(X != 2)&base.B2i32(V&base.B2i32(X == 1) == Y) == Y {
		goto ak
	}
al:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if Z != 0 {
		g = Z
		goto aj
	}
	goto T
ak:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, l1, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == -1 {
		ae = g
		goto o
	}
	goto al
V:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, h, l1, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == -1 {
		ae = h
		goto o
	}
	goto W
X:
	af = -1
	goto Y
f:
	az = 0
	Fn9216(m, l0, az, 2, 1, 6, 8760422, az)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
h:
	if l1 < 0 {
		goto f
	}
	if l2 != 1 {
		goto f
	}
	if l1 != 0 {
		goto am
	}
an:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	bE = bD & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(bE)
	d = 0
	goto c
D:
	ai = 2147483647
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aj^ai < l1 {
		goto ao
	}
	ak = aj + l1
ap:
	k = ak
	l = 0
	goto i
C:
	ah = 0
	if ah <= l1 {
		k = l1
		l = ah
		goto i
	}
	goto b
ao:
	ak = ai
	goto ap
E:
	al = bo & 1
	goto F
G:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	bq = bp & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(bq)
	goto H
j:
	bz = *(*int32)(unsafe.Add(a, uint32(au)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	Fn8924(m, 0, 2, 8923403, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
I:
	i = am
aq:
	an = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if an != 2 {
		goto ar
	}
as:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	bt = m.T0[bs].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, i, k, l)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == -1 {
		au = i
		goto j
	}
at:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ap != 0 {
		i = ap
		goto aq
	}
	goto J
ar:
	ao = 0
	if base.B2i32(c == ao)&base.B2i32(an == 1) == ao {
		goto at
	}
	goto as
L:
	as = 0
	if base.B2i32(c == as)&base.B2i32(ar == 1) == as {
		goto N
	}
	goto M
am:
	s = l1
au:
	av = 1024
	if uint32(av) <= uint32(s) {
		goto av
	}
	aw = s
aw:
	ax = Fn9235(m, l0, b - -64, aw)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if ax <= 0 {
		goto b
	}
	ay = s - ax
	if 0 < ay {
		s = ay
		goto au
	}
	goto an
av:
	aw = av
	goto aw
}
func Fn9292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, g, i, X, p, Y, Z, aa, ab, ac, ad, A, ae, k, af int32
	var ag, ah, ai, q, B, aj, ak, al, r, C, D, am, E, F, an, ao int32
	var ap, G, d, H, aq, ar, l, n, j, as, at, au, av, aw, ax, ay int32
	var az, I, aA, s, aB, aC, aD, aE, t, aF, f, aG, J, aH, u, aI int32
	var aJ, aK, K, aL, aM, aN, aO, aP, aQ, L, aR, o, aS, aT, aU, aV int32
	var v, N, aW, aX, aY, w, O, P, aZ, Q, R, a0, a1, a2, S, e int32
	var a3, a4, x, a5, a6, y, h, a7, a8, a9, ba, bb, bc, bd, be, T int32
	var bf, z, bg, bh, bi, bj, bk, bl, bm, bn, U, V, c int32
	var bo, bp, bq, br, bs, bt, bu int64
	W = m.G0
	b = W - 160
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l1 - 1 {
	case 0, 1, 2, 3:
		goto k
	default:
		c = -2
	case 5:
		goto l
	case 9:
		goto m
	case 11:
		goto n
	}
b:
	m.G0 = b + 160
	return c
o:
	if v != 3 {
		goto p
	}
	V = 0
q:
	c = V
	goto b
r:
	if q == 3 {
		goto s
	}
	U = 0
t:
	c = U
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	x = 4
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l1
	if l1 == x {
		goto u
	}
	if l1&-2 != 2 {
		goto v
	}
	if l3 == 0 {
		y = 1024
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = a6
f:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = y
v:
	h = Fn9461(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+33)) = uint8(a8)
	bt = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bu
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bb = Fn10034(m, ba, h, b+96, 3, b+112)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bd&64 != 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	T = be - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto g
	}
	Fn9438(m, h)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
g:
	z = -1
	if bb == z {
		goto w
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if bk == 0 {
		c = z
		goto b
	}
	bl = Fn11659(m, b+96)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn11796(m, b+96)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c = bl - 1
	goto b
m:
	f = Fn9460(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+31)) = uint8(J)
	bq = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(f)+23)) = br
	if l2 == J {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = Fn10034(m, aM, f, b+112, 1, b+96)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aP&64 != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	L = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto h
	}
	Fn9438(m, f)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	o = -1
	if aN == o {
		goto z
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	N = 2
	if uint32(v-N) < uint32(N) {
		goto o
	}
	if v == 0 {
		c = o
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	w = b + 112
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if O == 10 {
		goto A
	}
	Q = w
	R = O
B:
	switch R&255 - 2 {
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
		S = 8710061
	}
R:
	e = S
c:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY + 16
	Fn9216(m, l0, 0, 2, 1, 77, 8679967, b - -64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn11796(m, b+112)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = o
	goto b
l:
	l = l2 & 4
	switch l2&-5 - 1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
		n = l
	case 7:
		goto U
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	j = Fn9460(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+27)) = uint8(at)
	bp = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bp
	au = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(j)+23)) = au
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = Fn10034(m, av, j, b+112, 1, b+96)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ay&64 != 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	I = az - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto i
	}
	Fn9438(m, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
i:
	s = -1
	if aw == s {
		goto V
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if t == 0 {
		c = s
		goto b
	}
	if t&254 == 2 {
		goto W
	}
	Fn11796(m, b+112)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = -2
	goto b
n:
	i = Fn9460(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+26)) = uint8(p)
	bo = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bo
	Y = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = Fn10034(m, Z, i, b+112, p, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ac&64 != 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	A = ad - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto j
	}
	Fn9438(m, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
j:
	k = -1
	if aa == k {
		goto X
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	B = 2
	if uint32(q-B) < uint32(B) {
		goto r
	}
	if q == 0 {
		c = k
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	r = b + 112
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if C == 10 {
		goto Y
	}
	E = r
	F = C
Z:
	switch F&255 - 2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	case 8, 9, 13, 15:
		goto ai
	case 10:
		goto aj
	case 11:
		goto ak
	case 12:
		goto al
	case 14:
		goto am
	case 16:
		goto an
	case 17:
		goto ao
	default:
		G = 8710061
	}
ap:
	d = G
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	H = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + H
	Fn9216(m, l0, 0, 2, 1, 77, 8679915, b+H)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn11796(m, b+112)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		c = k
		goto b
	}
a:
	return 0
X:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 16
	Fn9216(m, l0, 0, 2, 1, 39, 9099105, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = k
	goto b
an:
	G = 8704188
	goto ap
ab:
	d = 8779819
	goto d
aa:
	d = 8799752
	goto d
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	d = 8493834
	goto d
am:
	d = 8894789
	goto d
al:
	d = 8890053
	goto d
af:
	d = 8414624
	goto d
ak:
	d = 8837936
	goto d
aj:
	d = 8838188
	goto d
ah:
	d = 8868385
	goto d
ae:
	d = 8757634
	goto d
ad:
	d = 8493975
	goto d
ac:
	d = 8459706
	goto d
ag:
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	d = ap + 16
	goto d
Y:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	F = am
	goto Z
U:
	n = l | 3
	goto e
T:
	n = l | 2
	goto e
S:
	n = l | 1
	goto e
V:
	if l2 == 0 {
		goto aq
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 16
	Fn9216(m, l0, 0, 2, 1, 39, 9289106, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = s
	goto b
aq:
	c = 0
	goto b
W:
	c = base.B2i32(t == 2)
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = 0
	aI = Fn9626(m, b+112, aH, 2, u, u, u)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn11796(m, b+112)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c = aI - 1
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	Fn9438(m, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = -1
	goto b
z:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 16
	Fn9216(m, l0, 0, 2, 1, 39, 9289179, b+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	c = o
	goto b
P:
	S = 8704188
	goto R
D:
	e = 8779819
	goto c
C:
	e = 8799752
	goto c
K:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	e = 8493834
	goto c
O:
	e = 8894789
	goto c
N:
	e = 8890053
	goto c
H:
	e = 8414624
	goto c
M:
	e = 8837936
	goto c
L:
	e = 8838188
	goto c
J:
	e = 8868385
	goto c
G:
	e = 8757634
	goto c
F:
	e = 8493975
	goto c
E:
	e = 8459706
	goto c
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	e = a2 + 16
	goto c
A:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	Q = P + 8
	R = aZ
	goto B
u:
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*uint32)(unsafe.Add(a, uint32(b)+128)) = uint32(bs)
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	y = a5
	goto f
w:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi + 16
	Fn9216(m, l0, 0, 2, 1, 39, 9288997, b+80)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = z
	goto b
s:
	U = -1
	goto t
p:
	V = -1
	goto q
}
func Fn9869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, i, g, e, aa, ab, q, ac, ad, E, c, b, ae, A, B, af int32
	var j, ag, F, G, r, ah, H, s, ai, I, J, K, L, N, aj, ak int32
	var O, k, al, am, an, ao, t, ap, aq, ar, as, u, at, au, av, aw int32
	var ax, h, P, Q, R, ay, az, aA, aB, aC, aD, aE, f, aF, aG, aH int32
	var aI, aJ, S, l, n, aK, T, aL, v, aM, U, aN, o, aO, aP, aQ int32
	var w, aR, V, aS, aT, x, aU, aV, y, aW, aX, W, aY, aZ, z, C int32
	var D, a0, a1, a2, a3, p, a4, X, d, Y int32
	_, _ = aI, a2
	Z = m.G0
	i = Z - 16
	m.G0 = i
	g = *(*int32)(unsafe.Add(a, _consts[43]))
	e = *(*int32)(unsafe.Add(a, _consts[44]))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	switch aa - 347 {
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
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	d = 4
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	Y = 1
x:
	m.G0 = i + 16
	return Y
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if a4&64 != 0 {
		goto y
	}
	X = 262
z:
	d = X
	goto b
i:
	if V&255 != 46 {
		p = b
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aS&64 != 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if aT != 1 {
		goto j
	}
	x = Fn9490(m, b, 1, 4096, 24)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 17592186044416
	aV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aV & -513
	z = x
A:
	C = z + 16
	D = *(*int32)(unsafe.Add(a, _consts[45]))
	if C == 0 {
		goto B
	}
	a1 = Fn27955(m, D)
	a = m.M
	if 4096 < uint32(a1+1) {
		goto C
	}
	a2 = Fn27949(m, C, D)
	a = m.M
e:
	a3 = Fn27955(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = a3
	p = z
	goto d
f:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	V = w
	goto i
g:
	w = 47
	goto f
a:
	d = 6
	goto b
u:
	if e == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aO&64 != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aP + 1
	d = 262
	goto b
v:
	f = *(*int32)(unsafe.Add(a, _consts[46]))
	if f != 0 {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN
	goto a
t:
	if e == 0 {
		goto l
	}
	if g == 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aw != 0 {
		goto h
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if ax&64 != 0 {
		goto h
	}
m:
	aE = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aE
	goto a
r:
	if g != 0 {
		goto E
	}
	av = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	goto a
s:
	if g == 0 {
		goto n
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ao&2 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if ap&64 != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
	d = 262
	goto b
w:
	k = *(*int32)(unsafe.Add(a, _consts[47]))
	if k != 0 {
		goto F
	}
	an = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	goto a
q:
	E = *(*int32)(unsafe.Add(a, _consts[48]))
	c = *(*int32)(unsafe.Add(a, uint32(E)+12))
	b = Fn9485(m, c&-8+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	A = b + 16
	if c != 0 {
		goto G
	}
H:
	B = b + c
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(B+16))) = uint8(af)
	if c != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	p = b
	goto d
p:
	q = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if ac&64 != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
	d = 262
	goto b
c:
	return 0
G:
	base.MemoryCopy(m, A, E+16, c)
	goto H
J:
	j = 0
K:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j+B+15))))
	if ag == 47 {
		goto L
	}
	G = 46
	if j+c+16 < 18 {
		w = G
		goto f
	}
	r = j
M:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r+B+14))))
	if ah == 47 {
		goto N
	}
	O = r - 1
	if 18 <= c+O+16 {
		r = O
		goto M
	}
	w = G
	goto f
I:
	if c <= 0 {
		goto g
	}
	goto J
L:
	F = j - 1
	if 18 <= c+F+17 {
		j = F
		goto K
	}
	goto g
N:
	H = c + 14
	s = r
O:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s+(b+H)))))
	if ai == 47 {
		goto P
	}
	K = s + c
	L = K + 14
	N = 1
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(L+b+N))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K - N
	if L != 16 {
		p = b
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	V = ak
	goto i
P:
	I = 1
	J = s - I
	if 16 < H+J+I {
		s = J
		goto O
	}
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if al&64 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = am + 1
	d = 262
	goto b
n:
	ar = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
	goto a
E:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if as&2 != 0 {
		Y = 0
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	at = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if at&64 != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
	d = 262
	goto b
h:
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aC&64 != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
	d = 262
	goto b
l:
	if e == 0 {
		goto m
	}
	goto h
Q:
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	R = 16
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aA = Fn11779(m, Q+R, ay, 9158084, 2, h+R, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aA
	d = 262
	goto b
D:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aF != 0 {
		goto R
	}
	aI = Fn9852(m, f, i+12, i+8, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	l = Fn27955(m, S)
	a = m.M
	n = Fn9485(m, l&-8+24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	T = n + 16
	if l != 0 {
		goto S
	}
T:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(T+l))) = uint8(aL)
	v = n
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if aM&64 != 0 {
		goto U
	}
	U = 262
V:
	d = U
	goto b
R:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aG&64 != 0 {
		v = f
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
	v = f
	goto o
S:
	base.MemoryCopy(m, T, S, l)
	goto T
U:
	U = 6
	goto V
k:
	aQ = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ
	goto a
j:
	y = Fn9477(m, 4120)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 17592186044416
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = aX + 1
	if W != 0 {
		goto W
	}
X:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aY&64 == 0 {
		goto Y
	}
Z:
	z = y
	goto A
W:
	base.MemoryCopy(m, y+16, A, W)
	goto X
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ - 1
	goto Z
B:
	a0 = Fn27951(m, D)
	a = m.M
	if a0 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 48
	goto e
C:
	*(*int32)(unsafe.Add(a, _consts[49])) = 68
	goto e
y:
	X = 6
	goto z
}
func Fn11322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aU, U, l, u, v, aV, V, aW, aX, aY, aZ, W, a0, w, a1, g int32
	var X, Y, a2, d, Z, b, a3, a4, a5, aa, a6, a7, x, ab, a8, ac int32
	var y, ad, n, o, a9, z, ba, A, B, C, ae, af, ag, D, ah, E int32
	var ai, F, aj, h, bb, bc, p, ak, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, al, am, bq, an, ao, i, ap, br, aq, bs, bt int32
	var bu, bv, q, ar, as, bw, bx, by, at, bz, au, bA, G, H, bB, av int32
	var bC, aw, bD, bE, ax, bF, I, bG, j, ay, az, bH, e, aA, c, bI int32
	var bJ, bK, aB, bL, bM, J, aC, bN, aD, K, aE, r, s, bO, L, bP int32
	var N, O, P, aF, aG, aH, Q, aI, R, aJ, S, aK, t, bQ, k, bR int32
	var aL, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, aM, aN, b3, aO int32
	var aP, f, aQ, b4, aR, b5, b6, b7, aS, b8, T, b9, aT, ca int32
	var cb, cc int64
	_, _, _, _, _, _ = a6, bh, bl, bL, bU, bY
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = aU & 4
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l3 != 0 {
		goto r
	}
	if U != 0 {
		goto s
	}
	if l == 0 {
		goto b
	}
	I = 0
t:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = bG + I*24
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ay == 12 {
		goto u
	}
	e = j
	aA = ay
v:
	if aA&255 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if c != 0 {
		goto w
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aS = Fn11296(m, l0, b7, e)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	if aS == 0 {
		goto c
	}
	T = aS
l:
	m.T0[l2].(func(*base.Module, int32))(m, T)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
c:
	aT = I + 1
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(aT) < uint32(ca) {
		I = aT
		goto t
	}
b:
	return
r:
	if U != 0 {
		goto x
	}
	if l == 0 {
		goto b
	}
	w = 0
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = a1 + w*24
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if X == 12 {
		goto z
	}
	d = g
	Z = X
A:
	if Z&255 == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if b != 0 {
		goto B
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bx = Fn11302(m, l0, bw, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	at = bx
C:
	m.T0[l2].(func(*base.Module, int32))(m, at)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
d:
	au = w + 1
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(au) < uint32(bA) {
		w = au
		goto y
	}
	goto b
x:
	if l == 0 {
		goto b
	}
	u = 8
	v = 0
D:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = aV + u
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aW == 0 {
		goto m
	}
	aX = Fn11302(m, l0, v, V-8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if l2 == 0 {
		goto m
	}
	m.T0[l2].(func(*base.Module, int32))(m, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
m:
	W = v + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(W) < uint32(a0) {
		u = u + 16
		v = W
		goto D
	}
	goto b
a:
	return
z:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	d = Y
	Z = a2
	goto A
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a3 == 0 {
		goto E
	}
F:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aa&12 != 0 {
		goto G
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(x+(ab|a8)<<2)))
	if ac == -1 {
		goto e
	}
	y = ac + x
	ad = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if ad == b {
		h = y
		goto n
	}
	n = y
	o = ad
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a9 != ab {
		goto f
	}
	if o == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z != ba {
		goto f
	}
	A = 0
	if z == A {
		E = A
		goto o
	}
	B = o + 16
	C = b + 16
	ae = z
I:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if af == ag {
		goto J
	}
	E = af - ag
o:
	if E == 0 {
		h = n
		goto n
	}
f:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ai == -1 {
		goto e
	}
	F = ai + x
	aj = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if aj != b {
		n = F
		o = aj
		goto H
	}
	h = F
n:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bb == 12 {
		goto K
	}
	p = h
L:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ak != 0 {
		goto M
	}
N:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	q = p
	ar = be
	as = bf
O:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ar
	if l2 != 0 {
		at = q
		goto C
	}
	goto d
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = Fn11766(m, b+16, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	goto F
g:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bn&64 == 0 {
		goto P
	}
Q:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al + am
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bq + am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = al * 24
	i = an + ao
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ap
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = an + (ap|br)<<2
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(aq))) = ao
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	q = i
	ar = bt
	as = bu
	goto O
e:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bj) < uint32(bk) {
		goto g
	}
	bl = Fn11287(m, l0, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto g
R:
	bh = Fn11266(m, l0, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto e
G:
	if aa&8 == 0 {
		goto R
	}
	a6 = Fn11265(m, l0, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto g
J:
	D = 1
	ah = ae - D
	if ah != 0 {
		B = B + D
		C = C + D
		ae = ah
		goto I
	}
	E = A
	goto o
K:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	p = bc
	goto L
M:
	m.T0[ak].(func(*base.Module, int32))(m, p)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto N
P:
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo + 1
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bp & -17
	goto Q
s:
	if l == 0 {
		goto b
	}
	G = 8
	H = 0
S:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = bB + G
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bC == 0 {
		goto h
	}
	aw = Fn11296(m, l0, H, av-8)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if l2 == 0 {
		goto h
	}
	if aw == 0 {
		goto h
	}
	m.T0[l2].(func(*base.Module, int32))(m, aw)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
h:
	ax = H + 1
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(ax) < uint32(bF) {
		G = G + 16
		H = ax
		goto S
	}
	goto b
u:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	e = az
	aA = bH
	goto v
w:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bI == 0 {
		goto T
	}
U:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aB&12 != 0 {
		goto V
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(J+(aC|bN)<<2)))
	if aD == -1 {
		goto i
	}
	K = aD + J
	aE = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aE == c {
		t = K
		goto p
	}
	r = K
	s = aE
W:
	bO = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bO != aC {
		goto j
	}
	if s == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != bP {
		goto j
	}
	N = 0
	if L == N {
		R = N
		goto q
	}
	O = s + 16
	P = c + 16
	aF = L
X:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aG == aH {
		goto Y
	}
	R = aG - aH
q:
	if R == 0 {
		t = r
		goto p
	}
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aJ == -1 {
		goto i
	}
	S = aJ + J
	aK = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aK != c {
		r = S
		s = aK
		goto W
	}
	t = S
p:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if bQ != 12 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bR != 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aL != 0 {
		goto Z
	}
aa:
	cb = *(*int64)(unsafe.Add(a, uint32(e)))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bT
	*(*int64)(unsafe.Add(a, uint32(k))) = cb
	if l2 != 0 {
		T = k
		goto l
	}
	goto c
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = Fn11766(m, c+16, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bK
	goto U
k:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if b0&64 == 0 {
		goto ab
	}
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aM + aN
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b3 + aN
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = aM * 24
	f = aO + aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aQ
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aR = aO + (aQ|b4)<<2
	b5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(aR))) = aP
	cc = *(*int64)(unsafe.Add(a, uint32(e)))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(f))) = cc
	if l2 != 0 {
		T = f
		goto l
	}
	goto c
i:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bW) < uint32(bX) {
		goto k
	}
	bY = Fn11287(m, l0, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto k
ad:
	bU = Fn11266(m, l0, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto i
V:
	if aB&8 == 0 {
		goto ad
	}
	bL = Fn11265(m, l0, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto k
Y:
	Q = 1
	aI = aF - Q
	if aI != 0 {
		O = O + Q
		P = P + Q
		aF = aI
		goto X
	}
	R = N
	goto q
Z:
	m.T0[aL].(func(*base.Module, int32))(m, k)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto aa
ab:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b1 + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b2 & -17
	goto ac
}
func Fn11466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, aO, b, e, y, T, U, aP, n, f, o, aQ, V, aR, W, aS int32
	var aT, X, aU, aV, Y, aW, Z, z, p, aX, q, aa, A, aY, aZ, B int32
	var C, ab, ac, a0, ad, a1, ae, a2, a3, r, d, af, ag, s, t, u int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, D, E, F, G, as int32
	var at, au, H, av, a4, g, h, a5, aw, a6, a7, I, J, ax, ay, az int32
	var i, a8, aA, v, w, aB, aC, aD, j, k, l, x, a9, K, ba, bb int32
	var L, N, aE, aF, aG, aH, aI, aJ, aK, aL, O, P, bc, bd, Q, R int32
	var aM, aN, c int32
	_, _, _, _ = aY, a6, ba, bc
	S = 0
	aO = m.G0
	b = aO - 192
	m.G0 = b
	e = Fn27955(m, l1)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if l0 != 0 {
		goto m
	}
n:
	if y&1 != 0 {
		goto o
	}
	U = y
p:
	aP = U | 1
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(aP)
	n = *(*int32)(unsafe.Add(a, _consts[51]))
	f = *(*int32)(unsafe.Add(a, _consts[52]))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o != 0 {
		goto c
	}
	if n != 1 {
		goto c
	}
	aQ = Fn27948(m, l1, 9282373)
	a = m.M
	if aQ != 0 {
		goto c
	}
	V = 11
	if l0 == 0 {
		c = V
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6646889
	*(*int64)(unsafe.Add(a, uint32(l0))) = 7358994418594246245
	c = V
a:
	m.G0 = b + 192
	return c
e:
	if n != 1 {
		goto f
	}
	a5 = Fn27948(m, l1, 9281919)
	a = m.M
	if a5 != 0 {
		goto f
	}
	aw = 14
	if l0 == 0 {
		c = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	a6 = Fn27917(m, b - -64, 120, 9012405, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	I = l0
	J = b - -64
q:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ax)
	ay = 1
	if ax != 0 {
		I = I + ay
		J = J + ay
		goto q
	}
	c = aw
	goto a
o:
	a0 = Fn27948(m, l1, 9285513)
	a = m.M
	if a0 == 0 {
		goto r
	}
	a1 = Fn27948(m, l1, 9282018)
	a = m.M
	if a1 == 0 {
		goto s
	}
	if uint32(e) < 2 {
		r = l1
		d = e
		goto g
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a3 != 34 {
		r = l1
		d = e
		goto g
	}
	r = l1 + 1
	d = e - 2
g:
	if l0 == 0 {
		c = d
		goto a
	}
	if d == 0 {
		goto h
	}
	af = d & 3
	ag = 0
	if 4 <= uint32(d) {
		goto t
	}
	E = ag
u:
	F = r + E
	G = l0 + E
	as = af
v:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if at == 39 {
		goto w
	}
	au = at
x:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(au)
	H = 1
	av = as - H
	if av != 0 {
		F = F + H
		G = G + H
		as = av
		goto v
	}
h:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(a4)
	c = d
	goto a
m:
	T = 2
	if uint32(y&255) < uint32(T) {
		U = T
		goto p
	}
	goto n
c:
	aR = Fn27948(m, l1, 9285513)
	a = m.M
	if aR == 0 {
		goto y
	}
	aT = Fn27948(m, l1, 9282018)
	a = m.M
	if aT == 0 {
		goto z
	}
	aV = Fn27948(m, l1, 9271228)
	a = m.M
	if aV == 0 {
		goto A
	}
	if uint32(e) < 2 {
		goto B
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Z != 34 {
		goto C
	}
	z = e - 2
	p = l1 + 1
D:
	if z == 0 {
		goto E
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = z
	aa = aX
	A = p
F:
	if aa&255 != 39 {
		g = q
		h = A
		goto e
	}
	if l0 != 0 {
		goto G
	}
H:
	c = q + 6
	goto a
y:
	W = 9
	if l0 == 0 {
		c = W
		goto a
	}
	aS = 34
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aS)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 6638904459217563508
	c = W
	goto a
z:
	X = 9
	if l0 == 0 {
		c = X
		goto a
	}
	aU = 34
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aU)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2747794381169454964
	c = X
	goto a
A:
	Y = 17
	if l0 == 0 {
		c = Y
		goto a
	}
	aW = 107
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(aW)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 8241988778973228917
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8155286016420573028
	c = Y
	goto a
B:
	z = e
	p = l1
	goto D
C:
	q = e
	aa = Z
	A = l1
	goto F
E:
	g = 0
	h = p
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q - 2
	aY = Fn27917(m, b - -64, 120, 9273329, b+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	B = l0
	C = b - -64
I:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ab)
	ac = 1
	if ab != 0 {
		B = B + ac
		C = C + ac
		goto I
	}
	goto H
b:
	return 0
r:
	ad = 3
	if l0 == 0 {
		c = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2251810
	c = ad
	goto a
s:
	ae = 9
	if l0 == 0 {
		c = ae
		goto a
	}
	a2 = 34
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(a2)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2747794381169454964
	c = ae
	goto a
t:
	s = ag
J:
	t = l0 + s
	u = r + s
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ah == 39 {
		goto K
	}
	ai = ah
L:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ai)
	aj = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u+aj))))
	if ak == 39 {
		goto M
	}
	al = ak
N:
	*(*uint8)(unsafe.Add(a, uint32(t+aj))) = uint8(al)
	am = 2
	an = int32(*(*uint8)(unsafe.Add(a, uint32(u+am))))
	if an == 39 {
		goto O
	}
	ao = an
P:
	*(*uint8)(unsafe.Add(a, uint32(t+am))) = uint8(ao)
	ap = 3
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u+ap))))
	if aq == 39 {
		goto Q
	}
	ar = aq
R:
	*(*uint8)(unsafe.Add(a, uint32(t+ap))) = uint8(ar)
	D = s + 4
	if d&-4 != D {
		s = D
		goto J
	}
	if af == 0 {
		goto h
	}
	E = D
	goto u
K:
	ai = 34
	goto L
M:
	al = 34
	goto N
O:
	ao = 34
	goto P
Q:
	ar = 34
	goto R
w:
	au = 34
	goto x
f:
	az = Fn27941(m, f, 10, n)
	a = m.M
	if az != 0 {
		goto S
	}
	i = n
T:
	if i == 0 {
		aG = g
		aH = f
		aI = h
		aJ = S
		goto i
	}
	a8 = Fn27948(m, l1, 9282231)
	a = m.M
	if a8 == 0 {
		goto U
	}
	switch o - 34 {
	case 0, 5:
		v = h
		w = g
		goto d
	default:
		j = i
		k = g
		l = f
		x = h
	}
j:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(j+l-1))))
	switch a9 - 34 {
	case 0, 5:
		goto V
	default:
		K = j
	}
W:
	if uint32(K) < 34 {
		goto X
	}
	if l0 != 0 {
		goto Y
	}
Z:
	c = k + 36
	goto a
k:
	if l0 != 0 {
		goto aa
	}
l:
	c = O + P + 3
	goto a
i:
	aK = aI
	aL = aH
	O = aG
	P = aJ
	goto k
S:
	i = az - f
	goto T
d:
	aB = 1
	aC = f + aB
	aD = i - aB
	if aD == 0 {
		aK = v
		aL = aC
		O = w
		P = S
		goto k
	}
	j = aD
	k = w
	l = aC
	x = v
	goto j
ab:
	v = 8756386
	w = aA
	goto d
U:
	aA = 20
	switch o - 34 {
	case 0:
		v = 8756407
		w = aA
		goto d
	default:
		j = i
		k = g
		l = f
		x = h
		goto j
	case 5:
		goto ab
	}
V:
	K = j - 1
	goto W
X:
	aG = k
	aH = l
	aI = x
	aJ = K
	goto i
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 30
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	ba = Fn27917(m, b - -64, 120, 9284550, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	L = l0
	N = b - -64
ac:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aE)
	aF = 1
	if aE != 0 {
		L = L + aF
		N = N + aF
		goto ac
	}
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	bc = Fn27917(m, b - -64, 120, 9273241, b+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	Q = l0
	R = b - -64
ad:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aM)
	aN = 1
	if aM != 0 {
		Q = Q + aN
		R = R + aN
		goto ad
	}
	goto l
	goto l
}
func Fn11911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ay, b, S, az, x, aA, d, aB, aC, aD, n, T, aE, aF, e, aG int32
	var aH, aI, aJ, aK, aL, U, y, V, W, z, o, X, Y, aM, A, aN int32
	var aO, Z, p, B, aa, ab, aP, C, D, aQ, f, aR, aS, aT, aU, ac int32
	var aV, aW, g, aX, aY, aZ, a0, a1, a2, ad, ae, E, af, q, F, ag int32
	var ah, a3, G, a4, a5, r, ai, H, aj, ak, a6, I, J, a7, h, a8 int32
	var a9, ba, bb, al, bc, i, bd, c, be, bf, bg, bh, bi, bj, bk, am int32
	var an, s, K, ao, ap, bl, L, bm, bn, t, aq, N, ar, as, bo, O int32
	var P, j, bp, bq, br, bs, at, bt, bu, k, bv, bw, bx, by, bz, bA int32
	var bB, au, bC, bD, Q, u, av, bE, R, bF, l, bG, bH, bI, v, aw int32
	var bJ, bK, w, bL, bM, bN, bO, ax, bP, bQ, bR int32
	_, _, _, _, _, _, _, _, _, _ = aC, aI, aT, aZ, ba, bg, br, bx, bH, bN
	ay = m.G0
	b = ay - 32
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = az + 4
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(aA) {
		n = x
		goto c
	}
	d = x
m:
	if l3 != 0 {
		goto n
	}
	aC = Fn11736(m, l0, d, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	n = d
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(T+aE)+16)) = 1347703880
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = n
	e = n + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(aG) {
		goto d
	}
	if l3 != 0 {
		goto o
	}
	aI = Fn11736(m, l0, e, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
d:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = 47
	*(*uint8)(unsafe.Add(a, uint32(aK+e+15))) = uint8(aL)
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = e
	y = base.I32_div_s(l1, int32(100))
	V = b + 31
	if l1 <= -100 {
		goto p
	}
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aO)
	Z = V
	p = y
q:
	B = Z - 1
	aa = 10
	ab = base.I32_div_u_s(p, aa)
	aP = p - ab*aa | 48
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aP)
	if 9 < uint32(p) {
		Z = B
		p = ab
		goto q
	}
	C = B
r:
	D = V - C
	aQ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	f = D + aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < uint32(aR) {
		goto e
	}
	if l3 != 0 {
		goto s
	}
	aT = Fn11736(m, l0, f, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
e:
	if D != 0 {
		goto t
	}
u:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = f
	g = f + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(aX) {
		goto f
	}
	if l3 != 0 {
		goto v
	}
	aZ = Fn11736(m, l0, g, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = 46
	*(*uint8)(unsafe.Add(a, uint32(a1+g+15))) = uint8(a2)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = g
	ae = b + 31
	E = l1 - y*100
	if E < 0 {
		goto w
	}
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(a5)
	r = E
	ai = ae
x:
	H = ai - 1
	aj = 10
	ak = base.I32_div_u_s(r, aj)
	a6 = r - ak*aj | 48
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(a6)
	if 9 < uint32(r) {
		r = ak
		ai = H
		goto x
	}
	I = H
y:
	J = ae - I
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	h = J + a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(a8) {
		goto g
	}
	if l3 != 0 {
		goto z
	}
	ba = Fn11736(m, l0, h, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
g:
	if J != 0 {
		goto A
	}
B:
	if l2 != 0 {
		goto C
	}
	i = 200
D:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = h
	c = h + 1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c) < uint32(be) {
		goto h
	}
	if l3 != 0 {
		goto E
	}
	bg = Fn11736(m, l0, c, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
h:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = 32
	*(*uint8)(unsafe.Add(a, uint32(bi+c+15))) = uint8(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = c
	am = b + 31
	if i < 0 {
		goto F
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bn)
	t = i
	aq = am
G:
	N = aq - 1
	ar = 10
	as = base.I32_div_u_s(t, ar)
	bo = t - as*ar | 48
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bo)
	if 9 < uint32(t) {
		t = as
		aq = N
		goto G
	}
	O = N
H:
	P = am - O
	j = P + c
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(bp) {
		goto i
	}
	if l3 != 0 {
		goto I
	}
	br = Fn11736(m, l0, j, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
i:
	if P != 0 {
		goto J
	}
K:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = j
	k = j + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(bv) {
		goto j
	}
	if l3 != 0 {
		goto L
	}
	bx = Fn11736(m, l0, k, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
j:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = 32
	*(*uint8)(unsafe.Add(a, uint32(bz+k+15))) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	au = Fn27929(m, b, 23228768, 48, 8, 8672)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if au != 0 {
		goto M
	}
	Q = 8867199
N:
	u = Fn27955(m, Q)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if av != 0 {
		goto O
	}
	l = u
P:
	if l3 != 0 {
		goto Q
	}
	bH = Fn11736(m, l0, l, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	v = l
k:
	if u != 0 {
		goto R
	}
S:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = v
	w = v + 2
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(w) < uint32(bL) {
		goto b
	}
	if l3 != 0 {
		goto T
	}
	bN = Fn11736(m, l0, w, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
b:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	bQ = 2573
	*(*uint16)(unsafe.Add(a, uint32(ax+bP)+16)) = uint16(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = w
	m.G0 = b + 32
	return
l:
	d = 4
	goto m
n:
	Fn11737(m, l0, d)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		n = d
		goto c
	}
a:
	return
o:
	Fn11737(m, l0, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
p:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(W)
	z = b + 30
	o = W - y
U:
	X = 10
	Y = base.I32_div_u_s(o, X)
	aM = o - Y*X | 48
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aM)
	A = z - 1
	if 9 < uint32(o) {
		z = A
		o = Y
		goto U
	}
	aN = 45
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aN)
	C = A
	goto r
s:
	Fn11737(m, l0, f)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto e
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	base.MemoryCopy(m, ac+aV+16, C, D)
	goto u
v:
	Fn11737(m, l0, g)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto f
w:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(af)
	q = af - E
	F = b + 30
V:
	ag = 10
	ah = base.I32_div_u_s(q, ag)
	a3 = q - ah*ag | 48
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(a3)
	G = F - 1
	if 9 < uint32(q) {
		q = ah
		F = G
		goto V
	}
	a4 = 45
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(a4)
	I = G
	goto y
z:
	Fn11737(m, l0, h)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto g
A:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(al)+12))
	base.MemoryCopy(m, al+bc+16, I, J)
	goto B
C:
	i = l2
	goto D
E:
	Fn11737(m, l0, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto h
F:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(an)
	s = an - i
	K = b + 30
W:
	ao = 10
	ap = base.I32_div_u_s(s, ao)
	bl = s - ap*ao | 48
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bl)
	L = K - 1
	if 9 < uint32(s) {
		s = ap
		K = L
		goto W
	}
	bm = 45
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bm)
	O = L
	goto H
I:
	Fn11737(m, l0, j)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto i
J:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(at)+12))
	base.MemoryCopy(m, at+bt+16, O, P)
	goto K
L:
	Fn11737(m, l0, k)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto j
M:
	bD = *(*int32)(unsafe.Add(a, uint32(au)+4))
	Q = bD
	goto N
O:
	bE = *(*int32)(unsafe.Add(a, uint32(av)+12))
	R = bE + u
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(R) < uint32(bF) {
		v = R
		goto k
	}
	l = R
	goto P
Q:
	Fn11737(m, l0, l)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	v = l
	goto k
R:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	base.MemoryCopy(m, aw+bJ+16, Q, u)
	goto S
T:
	Fn11737(m, l0, w)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bC, e, c, ae, af, F, k, bD, ag, bE, G, H, ah, ai, aj, I int32
	var ak, al, am, an, bF, ao, J, K, ap, aq, ar, L, as, at, au, av int32
	var bG, aw, N, O, ax, ay, az, P, aA, aB, aC, aD, bH, aE, Q, R int32
	var aF, aG, aH, S, aI, aJ, aK, aL, bI, aM, w, T, U, aN, bJ, aO int32
	var l, n, aP, bK, bL, bM, bN, bO, bP, x, aQ, aR, aS, g, o, aT int32
	var aU, y, bQ, aV, aW, bR, aX, bS, p, V, aY, aZ, a0, q, W, a1 int32
	var a2, h, r, a3, a4, z, bT, a5, a6, bU, a7, bV, s, X, a8, a9 int32
	var ba, t, Y, Z, A, bb, f, B, aa, C, D, bW, bc, bd, bX, be int32
	var bY, bf, ab, bg, bh, bZ, i, bi, bj, j, ac, d, b0, bk, b1, b2 int32
	var b3, bl, bm, b4, b5, b6, bn, b7, b8, b9, bo, u, ca, cb, E, cc int32
	var cd, bp, v, bq, ce, br, cf, cg, ad, bs, bt, ch, ci, bu, bv, bw int32
	var cj, ck, bx, cl, cm, cn, co, cp, cq, cr, by, cs, ct, bz, cu, bA int32
	var bB, b int32
	_ = co
	bC = m.G0
	e = bC - 16
	m.G0 = e
	c = -1
	if l0 == 0 {
		b = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ae - 1000 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4, 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	default:
	case 9:
		goto C
	case 10, 11:
		goto D
	}
c:
	b = 0
a:
	m.G0 = e + 16
	return b
E:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(by)))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bz = Fn13109(m, cs, by, ct, l1, l2, l4, l3, l5)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	if bz != 0 {
		goto F
	}
	bA = 0
G:
	if bz == -2 {
		goto H
	}
	bB = bA
I:
	b = bB
	goto a
z:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u == 0 {
		b = c
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1 < uint32(ca-33) {
		b = c
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if cb != 1 {
		b = c
		goto a
	}
	if l4 == 0 {
		b = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(E+cc)+2)))
	if cd != 48 {
		b = c
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(13 <= uint32(bp-30))&base.B2i32(bp != 3) != 0 {
		b = c
		goto a
	}
	if ae == 1004 {
		goto J
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if bx != 1 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cl+cm)+2)))
	if cn != 48 {
		goto n
	}
	co = Fn27939(m, E+1, e+12, 10)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	goto c
o:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n == 0 {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if aP == 33 {
		goto p
	}
	if aP == 3 {
		goto p
	}
	b = -1
	goto a
D:
	switch l2 - 21 {
	case 0, 7:
		b = 0
		goto a
	default:
		goto o
	}
C:
	switch l2 - 21 {
	case 0, 7:
		b = 0
		goto a
	default:
		goto o
	}
B:
	if l5 != 0 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 0 {
		goto L
	}
M:
	b = 1840
	goto a
v:
	if l4 == 0 {
		b = c
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Q == 0 {
		b = c
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	aF = 2
	if R == aF {
		goto N
	}
	aG = 3
O:
	if R == 1 {
		goto P
	}
	aH = aG
Q:
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	aI = 2
	if S == aI {
		goto R
	}
	aJ = 3
S:
	if S == 1 {
		goto T
	}
	aK = aJ
U:
	aL = Fn13109(m, R, l4, 0, aH, S, Q, 0, aK)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if aL == -2 {
		b = c
		goto a
	}
	if 2 <= uint32(aL) {
		goto V
	}
	aM = 0
W:
	b = aM
	goto a
e:
	b = -1
	goto a
w:
	if l4 == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if N == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	ax = 2
	if O == ax {
		goto X
	}
	ay = 3
Y:
	if O == 1 {
		goto Z
	}
	az = ay
aa:
	P = *(*int32)(unsafe.Add(a, uint32(N)))
	aA = 2
	if P == aA {
		goto ab
	}
	aB = 3
ac:
	if P == 1 {
		goto ad
	}
	aC = aB
ae:
	aD = Fn13109(m, O, l4, 0, az, P, N, 0, aC)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	if aD == -2 {
		goto e
	}
	if aD != 1 {
		goto af
	}
	aE = 0
ag:
	b = aE
	goto a
x:
	if l4 == 0 {
		b = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if J == 0 {
		b = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	ap = 2
	if K == ap {
		goto ah
	}
	aq = 3
ai:
	if K == 1 {
		goto aj
	}
	ar = aq
ak:
	L = *(*int32)(unsafe.Add(a, uint32(J)))
	as = 2
	if L == as {
		goto al
	}
	at = 3
am:
	if L == 1 {
		goto an
	}
	au = at
ao:
	av = Fn13109(m, K, l4, 0, ar, L, J, 0, au)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	if av == -2 {
		b = c
		goto a
	}
	if 2 <= uint32(av+1) {
		goto ap
	}
	aw = 0
aq:
	b = aw
	goto a
y:
	if l4 == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if G == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	ah = 2
	if H == ah {
		goto ar
	}
	ai = 3
as:
	if H == 1 {
		goto at
	}
	aj = ai
au:
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = 2
	if I == ak {
		goto av
	}
	al = 3
aw:
	if I == 1 {
		goto ax
	}
	am = al
ay:
	an = Fn13109(m, H, l4, 0, aj, I, G, 0, am)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if an == -2 {
		goto e
	}
	if an != -1 {
		goto az
	}
	ao = 0
aA:
	b = ao
	goto a
A:
	if l3 == 0 {
		b = c
		goto a
	}
	if l4 == 0 {
		k = l3
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if af == 0 {
		k = l3
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 2 <= uint32(F-1) {
		goto aB
	}
aC:
	k = af
g:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ag = Fn12793(m, bD, k)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	switch ag {
	case 0:
		goto aD
	case 1:
		b = 0
		goto a
	default:
	}
	b = ag
	goto a
aB:
	if F == 21 {
		k = l3
		goto g
	}
	if uint32(F-28) < 4294967284 {
		k = l3
		goto g
	}
	goto aC
aD:
	b = 1839
	goto a
b:
	return 0
ar:
	ai = ah
	goto as
at:
	aj = 1
	goto au
av:
	al = ak
	goto aw
ax:
	am = 1
	goto ay
az:
	ao = 1836
	goto aA
ah:
	aq = ap
	goto ai
aj:
	ar = 1
	goto ak
al:
	at = as
	goto am
an:
	au = 1
	goto ao
ap:
	aw = 1834
	goto aq
X:
	ay = ax
	goto Y
Z:
	az = 1
	goto aa
ab:
	aB = aA
	goto ac
ad:
	aC = 1
	goto ae
af:
	aE = 1835
	goto ag
N:
	aG = aF
	goto O
P:
	aH = 1
	goto Q
R:
	aJ = aI
	goto S
T:
	aK = 1
	goto U
V:
	aM = 1833
	goto W
L:
	if w == l3 {
		goto aE
	}
	if w == 0 {
		goto aF
	}
	if l3 == 0 {
		goto aG
	}
	T = w
	U = l3
aH:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aN != bJ {
		goto aI
	}
	aO = 1
	if aN != 0 {
		T = T + aO
		U = U + aO
		goto aH
	}
	l = 1
h:
	if l != 0 {
		goto c
	}
	goto M
aE:
	l = 1
	goto h
aF:
	l = 0
	goto h
aG:
	l = 0
	goto h
aI:
	l = 0
	goto h
K:
	b = -1
	goto a
p:
	bK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bK != 1 {
		goto aJ
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bL+bM)+2)))
	if bN != 48 {
		b = -1
		goto a
	}
	if l4 == 0 {
		goto aK
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch bO - 43 {
	case 0, 1:
		goto aL
	default:
	}
aK:
	x = 0
	if 29 < uint32(l2) {
		d = x
		goto d
	}
	aQ = int32(1) << (uint(l2) % 32)
	if aQ&567738368 == 0 {
		goto aM
	}
	if l3 == 0 {
		d = x
		goto d
	}
q:
	Z = 0
	if l3 == Z {
		goto aN
	}
	A = l3
aO:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch bb {
	case 0:
		goto aP
	default:
	case 9, 10, 13, 32:
		goto aQ
	}
	f = A
	B = bb
	aa = Z
aR:
	C = B & 255
	if base.I32_extend8_s(B) < 0 {
		goto aS
	}
	bf = C - 9
	if 23 < uint32(bf) {
		goto r
	}
	if int32(1)<<(uint(bf)%32)&8388627 == 0 {
		goto r
	}
	ab = f
	bg = B
aT:
	switch bg & 255 {
	case 0:
		goto aU
	default:
		i = ab
	case 9, 10, 13, 32:
		goto aV
	}
i:
	bi = aa + 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bj != 0 {
		f = i
		B = bj
		aa = bi
		goto aR
	}
	j = bi
f:
	ac = j
s:
	d = ac
d:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch b0 - 1009 {
	case 0:
		goto aW
	default:
	case 2:
		goto aX
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bn != 0 {
		goto aY
	}
	bo = 0
aZ:
	if uint32(d) <= uint32(bo) {
		goto c
	}
	b = 1832
	goto a
aJ:
	b = -1
	goto a
aL:
	bP = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	d = bP
	goto d
aM:
	if aQ&6 == 0 {
		d = x
		goto d
	}
	if l5 == 0 {
		goto a0
	}
	if l3 == 0 {
		d = x
		goto d
	}
	if l5 == 3 {
		goto q
	}
	a1 = 0
	if l3 == a1 {
		goto a1
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if a2 == 0 {
		goto a2
	}
	h = l3
	r = a2
	a3 = a1
a3:
	a4 = h + 1
	if 0 <= base.I32_extend8_s(r) {
		s = a4
		goto l
	}
	z = -1
	bT = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	if -65 < bT {
		t = z
		goto j
	}
	a5 = h + 2
	a6 = 224
	if r&a6 != a6 {
		s = a5
		goto l
	}
	bU = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	if -65 < bU {
		t = z
		goto j
	}
	a7 = 240
	if r&a7 == a7 {
		goto a4
	}
	s = h + 3
l:
	X = a3 + 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a8 != 0 {
		h = s
		r = a8
		a3 = X
		goto a3
	}
	a9 = 0
	if a9 < X {
		goto a5
	}
	ba = a9
a6:
	t = ba
j:
	Y = t
t:
	d = Y
	goto d
a0:
	if l2 != 1 {
		goto q
	}
	aR = 0
	if l3 == aR {
		goto a7
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aS == 0 {
		goto a8
	}
	g = l3
	o = aS
	aT = aR
a9:
	aU = g + 1
	if 0 <= base.I32_extend8_s(o) {
		p = aU
		goto m
	}
	y = -1
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	if -65 < bQ {
		q = y
		goto k
	}
	aV = g + 2
	aW = 224
	if o&aW != aW {
		p = aV
		goto m
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	if -65 < bR {
		q = y
		goto k
	}
	aX = 240
	if o&aX == aX {
		goto ba
	}
	p = g + 3
m:
	V = aT + 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aY != 0 {
		g = p
		o = aY
		aT = V
		goto a9
	}
	aZ = 0
	if aZ < V {
		goto bb
	}
	a0 = aZ
bc:
	q = a0
k:
	W = q
u:
	d = W
	goto d
a7:
	W = -1
	goto u
a8:
	W = 0
	goto u
ba:
	if o&248 != 240 {
		q = y
		goto k
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	if -65 < bS {
		q = y
		goto k
	}
	p = g + 4
	goto m
bb:
	a0 = V
	goto bc
a1:
	Y = -1
	goto t
a2:
	Y = 0
	goto t
a4:
	if r&248 != 240 {
		t = z
		goto j
	}
	bV = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	if -65 < bV {
		t = z
		goto j
	}
	s = h + 4
	goto l
a5:
	ba = X
	goto a6
aN:
	ac = -1
	goto s
aP:
	j = Z
	goto f
aQ:
	A = A + 1
	goto aO
aU:
	ac = aa
	goto s
aS:
	D = -1
	bW = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -65 < bW {
		j = D
		goto f
	}
	bc = f + 2
	bd = 224
	if C&bd != bd {
		goto bd
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	if -65 < bX {
		j = D
		goto f
	}
	be = 240
	if C&be == be {
		goto be
	}
	i = f + 3
	goto i
bd:
	i = bc
	goto i
be:
	if C&248 != 240 {
		j = D
		goto f
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	if -65 < bY {
		j = D
		goto f
	}
	i = f + 4
	goto i
r:
	i = f + 1
	goto i
aV:
	bh = ab + 1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	ab = bh
	bg = bZ
	goto aT
aX:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bm == 0 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	b5 = Fn27939(m, b4+1, e+12, 10)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	if uint32(b5) <= uint32(d) {
		goto c
	}
	b = 1831
	goto a
aW:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bk != 0 {
		goto bf
	}
	bl = 0
bg:
	if bl == d {
		goto c
	}
	b = 1830
	goto a
bf:
	b1 = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	b2 = Fn27939(m, b1+1, e+12, 10)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	bl = b2
	goto bg
aY:
	b7 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	b8 = Fn27939(m, b7+1, e+12, 10)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	bo = b8
	goto aZ
J:
	v = l4 + 8
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bq != 1 {
		goto bh
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(br+cf)+2)))
	ad = br
	bs = base.B2i32(cg != 48)
bi:
	bt = 1
	if ad == bt {
		goto bj
	}
	bu = ad
bk:
	bv = bu + bs
	if uint32(bv) <= 1 {
		goto bl
	}
	bw = bv
bm:
	cj = Fn27939(m, E+1, e+12, 10)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if uint32(bw) <= uint32(cj) {
		goto c
	}
	b = 1837
	goto a
bh:
	ce = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ad = ce
	bs = bq
	goto bi
bj:
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+1)))
	bu = base.B2i32(ci != 48)
	goto bk
bl:
	bw = bt
	goto bm
n:
	cq = Fn27939(m, E+1, e+12, 10)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	if uint32(bx) <= uint32(cq) {
		goto c
	}
	b = 1838
	goto a
F:
	bA = 1840
	goto G
H:
	bB = -1
	goto I
}
func Fn13722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var ae, e, f, af, c, ag, ah, ai, aj, C, ak, al, am, an, i, ao int32
	var D, ap, aq, ar, n, as, at, E, au, av, F, aw, ax, ay, az, g int32
	var aA, j, h, aB, aC, aD, aE, aF, aG, aH, aI, aJ, G, aK, aL, aM int32
	var aN, o, aO, H, k, p, l, I, aP, J, q, u, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, K, a1, a2, r, a3, L, a4, a5, a6 int32
	var a7, a8, a9, N, ba, bb, O, P, bc, bd, be, bf, bg, bh, bi, bj int32
	var Q, bk, bl, bm, bn, R, bo, bp, bq, br, bs, S, bt, bu, T, bv int32
	var bw, bx, by, U, bz, bA, V, bB, bC, b, W, bD, X, bE, Y, bF int32
	var s, t, bG, v, bH, bI, bJ, bK, bL, w, bM, Z, x, y, bN, z int32
	var bO, aa, A, bP, bQ, bR, bS, ab, B, d int32
	var ac, bT, bU, bV, bW, ad, bX, bY int64
	_ = aL
	ae = m.G0
	e = ae - 80
	m.G0 = e
	f = -2
	if l1 != 3 {
		d = f
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = Fn15058(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2476)) = c
	if c == 0 {
		goto m
	}
	C = Fn15015(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2488)) = C
	if C == 0 {
		goto n
	}
	if l12 == 0 {
		goto h
	}
	if l12 == 0 {
		goto i
	}
	i = Fn15839(m, 24, 8986976, 25)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l12
	D = *(*int32)(unsafe.Add(a, uint32(l12)+8))
	if D == 0 {
		n = i
		goto j
	}
	ap = m.T0[D].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		n = i
		goto j
	}
	Fn15841(m, i, 8986976, 29)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
i:
	n = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+2492)) = n
	if n != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8982577, 53, 8788444)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 20, 142, E, E)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = f
b:
	m.G0 = e + 80
	return d
a:
	return 0
m:
	Fn14959(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn14960(m, 8982577, 38, 8788444)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 524294)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = f
	goto b
n:
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8982577, 46, 8788444)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = f
	goto b
h:
	if l8 == 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(l8)+16))
	F = av
p:
	if F&2097152 == 0 {
		goto q
	}
r:
	r = base.B2i32(af == 1)
	if l8 == 0 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l8)+16))
	L = a3 & 983047
t:
	if L == 6 {
		goto u
	}
	if l8 == 0 {
		goto v
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l8)+16))
	O = bb & 983047
w:
	if O == 7 {
		goto x
	}
	bp = Fn15060(m, c, l8, l2, l4, r)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn14960(m, 8982577, 125, 8788444)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	S = 0
	Fn14961(m, 20, 786691, S, S)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	d = f
	goto b
o:
	F = 0
	goto p
q:
	if l10 == 855 {
		goto y
	}
	g = 0
	aA = m.G0
	j = aA - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	h = Fn15644(m, g, g, g, g, l10)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if h != 0 {
		goto z
	}
	H = g
A:
	m.G0 = j + 16
	k = H
B:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p != 0 {
		goto C
	}
	q = e + 32
D:
	u = e + 12
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(u))) = ac
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aQ
	bT = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(q))) = bU
	if k != 0 {
		goto E
	}
F:
	Fn15598(m, k)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8982577, 94, 8788444)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 20, 786691, K, K)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = f
	goto b
y:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = Fn15600(m, aw, ax, l6, l7)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = ay
	goto B
z:
	aC = Fn15633(m, h, 4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC <= 0 {
		o = g
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aF = Fn15662(m, h, base.B2i32(aE == 0), 8426733, 4, 6, l6, l7)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF <= 0 {
		o = g
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if aH != 4 {
		goto G
	}
	aL = Fn15635(m, h, j+12)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	o = aN
e:
	Fn15645(m, h)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	H = o
	goto A
G:
	Fn14959(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14960(m, 8979688, 212, 8687108)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	G = 0
	Fn14961(m, 6, 151, G, G)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	o = g
	goto e
C:
	l = e + 32
	I = 0
	if p == I {
		J = I
		goto H
	}
	aP = Fn27955(m, p)
	a = m.M
	J = aP
H:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(l))) = 8549431
	q = e + 52
	goto D
I:
	Fn15598(m, k)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto r
E:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	aS = Fn15109(m, l11)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = Fn15475(m, aR, 0, aS, aU, aV, k, e+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if 0 < aW {
		goto I
	}
	goto F
d:
	if l8 == 0 {
		goto J
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l8)+16))
	T = bu
K:
	if l7 == 0 {
		goto f
	}
	if T&2097152 == 0 {
		goto f
	}
	bv = Fn15074(m, c, 23, l7, l6)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if 0 < bv {
		goto f
	}
	Fn14959(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn14960(m, 8982577, 135, 8788444)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	U = 0
	Fn14961(m, 20, 786691, U, U)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	d = f
	goto b
s:
	L = 0
	goto t
u:
	a4 = Fn15060(m, c, l8, l2, 0, r)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto L
	}
M:
	Fn14959(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn14960(m, 8982577, 105, 8788444)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 20, 786691, N, N)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	d = f
	goto b
L:
	a6 = Fn15074(m, c, 18, l5, l4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if 0 < a6 {
		goto d
	}
	goto M
v:
	O = 0
	goto w
x:
	P = 0
	bc = Fn15060(m, c, l8, P, P, r)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto c
	}
	be = Fn15074(m, c, 9, 12, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be <= 0 {
		goto c
	}
	bg = Fn15074(m, c, 17, l9, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg <= 0 {
		goto c
	}
	bi = Fn15074(m, c, 18, l5, l4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi <= 0 {
		goto c
	}
	Q = 0
	bk = Fn15060(m, c, Q, l2, Q, r)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto d
	}
c:
	Fn14959(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn14960(m, 8982577, 120, 8788444)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	R = 0
	Fn14961(m, 20, 786691, R, R)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = f
	goto b
J:
	T = 0
	goto K
f:
	if c == 0 {
		goto N
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	V = bA
O:
	bB = *(*int32)(unsafe.Add(a, uint32(V)+36))
	if bB != 0 {
		goto P
	}
Q:
	x = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(y-770) < 2 {
		goto k
	}
	switch y - 65277 {
	case 0, 2:
		goto k
	case 1:
		d = x
		goto b
	default:
	}
	if y != 256 {
		d = x
		goto b
	}
k:
	if c == 0 {
		goto R
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	z = bN
S:
	if z == 0 {
		goto T
	}
	bO = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aa = bO & 983047
U:
	switch aa - 2 {
	case 0:
		goto V
	default:
	case 4, 5:
		B = 8
		goto l
	}
	B = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+2484)) = B
	d = x
	goto b
N:
	V = 0
	goto O
P:
	bC = m.G0
	b = bC - 96
	m.G0 = b
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	if l8 == W {
		goto W
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l8)+16))
	X = bD
X:
	if X&2097152 != 0 {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+2584))
	if bE != 0 {
		goto g
	}
	Y = Fn15111(m, l11)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if Y <= 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
g:
	s = b + 32
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = 8668689
	t = b + 8
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(t))) = 8773011
	bG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	bV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bW
	v = b + 8
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(v))) = ad
	bH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	bX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	bI = Fn15063(m, c, b+32)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto Y
	}
	Z = 1
Z:
	m.G0 = b + 96
	if Z == 0 {
		d = f
		goto b
	}
	goto Q
W:
	X = 0
	goto X
Y:
	Fn14959(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn14960(m, 8979225, 86, 8516411)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 20, 786691, w, w)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Z = w
	goto Z
V:
	A = Fn15099(m, c)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if A < 0 {
		goto aa
	}
	if 2 <= uint32(A) {
		goto ab
	}
	ab = 0
ac:
	B = ab
	goto l
R:
	z = 0
	goto S
T:
	aa = 0
	goto U
aa:
	Fn14959(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn14960(m, 8982577, 153, 8788444)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 274)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	d = -2
	goto b
ab:
	ab = A
	goto ac
}
func Fn15459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, J, w, K, b, L, x, N, C, D, O, P, Q, R, S, E int32
	var c, e, t, f, d, g, h, i, j, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var k, l, n, o, p, q, r, s, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, F, G, a5, a6, a7, a8, a9, ba, y, bb, H, bc, bd, be, bf int32
	var bg, z, bh, I, A, bi, bj, bk, bl, B, v int32
	_ = bj
	u = 0
	J = m.G0
	w = J - 16
	m.G0 = w
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn15839(m, 136, 8982324, 34)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if b == 0 {
		v = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	x = Fn15767(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	if x == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	E = 0
	c = E
	e = E
	t = K
	f = u
	d = u
	g = u
	h = u
	i = u
	j = u
i:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	switch T {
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
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	default:
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	case 16:
		goto y
	case 17:
		goto z
	case 20:
		goto A
	case 21:
		goto B
	case 22:
		goto C
	case 23:
		goto D
	case 40:
		goto E
	case 41:
		goto F
	case 42:
		goto G
	case 43:
		goto H
	case 44:
		goto I
	case 45:
		goto J
	case 46:
		goto K
	}
a:
	c = k
	e = l
	t = t + 8
	f = n
	d = o
	g = p
	h = q
	i = r
	j = s
	goto i
d:
	m.G0 = w + 16
	return v
b:
	return 0
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C - D
	if D < C {
		v = u
		goto d
	}
	Fn15841(m, 0, 8982324, 312)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15975(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	Fn15841(m, b, 8982324, 315)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	v = u
	goto d
j:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aW == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aX != 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aY != 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aZ != 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a0 == 0 {
		goto c
	}
e:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a1 == 0 {
		goto c
	}
	if h&-3 != 0 {
		goto c
	}
	if g&-3 != 0 {
		goto c
	}
	if i&-3 != 0 {
		goto c
	}
	if j&-3 != 0 {
		goto c
	}
	if e&-3 != 0 {
		goto c
	}
	if f&-3 != 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a2 == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a3 == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a4 != 0 {
		goto f
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F - G
	if F <= G {
		goto L
	}
M:
	Fn14959(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	Fn14960(m, 8982324, 257, 8695435)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	y = 0
	Fn14961(m, 6, 193, y, y)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	v = y
	goto d
K:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aU != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	k = c
	l = e
	n = f + base.B2i32(d == 0)
	o = d + 1
	p = g
	q = h
	r = i
	s = j
	goto a
H:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aS != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	k = c
	l = e
	n = f + base.B2i32(d == 0)
	o = d + 1
	p = g
	q = h
	r = i
	s = j
	goto a
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aQ != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	k = c
	l = e
	n = f + 1
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
J:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aO != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	k = c + 1
	l = e + base.B2i32(c == 0)
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
F:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aM != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	k = c + 1
	l = e + base.B2i32(c == 0)
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
E:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aK != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	k = c
	l = e + 1
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
D:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
C:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aG != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
I:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aE != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
B:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aC != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
A:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aA != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
w:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ay != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	k = c
	l = e
	n = f
	o = d
	p = g + 1
	q = h
	r = i
	s = j
	goto a
v:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aw != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	k = c
	l = e
	n = f
	o = d
	p = g + 1
	q = h
	r = i
	s = j
	goto a
u:
	au = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if au != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h + 1
	r = i
	s = j
	goto a
t:
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if as != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h + 1
	r = i
	s = j
	goto a
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
s:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ao != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if am != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
y:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ai != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j + 1
	goto a
x:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j + 1
	goto a
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i + 1
	s = j
	goto a
n:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i + 1
	s = j
	goto a
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aa != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
z:
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if W != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if U != 0 {
		k = c
		l = e
		n = f
		o = d
		p = g
		q = h
		r = i
		s = j
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	k = c
	l = e
	n = f
	o = d
	p = g
	q = h
	r = i
	s = j
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	H = 0
	if l2 == H {
		B = H
		goto g
	}
	bc = Fn15978(m, l2)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if bc == 0 {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = A
	if I == A {
		B = A
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = Fn15088(m, I, bi, 9986, w+12)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	B = bl
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	v = b
	goto d
L:
	Fn15841(m, x, 8982324, 312)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15975(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	Fn15841(m, b, 8982324, 315)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto M
N:
	Fn15461(m, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	Fn14960(m, 8982324, 263, 8695435)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	z = 0
	Fn14961(m, 6, 134, z, z)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	v = z
	goto d
}
func Fn16355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, aY, c, U, s, V, aZ, W, X, t, Y, u, Z, a0, aa, ab int32
	var v, a1, a2, a3, a4, a5, a6, w, a7, l, ac, x, ad, a8, ae, af int32
	var y, a9, ba, ag, z, ah, bb, ai, aj, o, bc, bd, be, bf, ak, bg int32
	var bh, bi, A, bj, al, B, am, bk, an, ao, C, ap, D, aq, bl, ar int32
	var as, E, bm, bn, bo, bp, bq, br, at, bs, f, F, bt, bu, au, bv int32
	var bw, n, b, bx, av, G, H, aw, I, ax, by, ay, az, J, bz, bA int32
	var bB, bC, bD, bE, bF, aA, d, bG, bH, bI, e, bJ, bK, bL, bM, bN int32
	var aB, bO, aC, bP, aD, bQ, bR, aE, bS, bT, aF, bU, bV, aG, bW, bX int32
	var aH, r, bY, bZ, b0, K, L, b1, b2, b3, N, b4, b5, b6, b7, aI int32
	var b8, O, b9, P, ca, cb, cc, cd, ce, cf, cg, aJ, ch, ci, cj, ck int32
	var cl, cm, cn, aK, co, cp, cq, cr, cs, aL, ct, cu, aM, cv, cw, cx int32
	var aN, cy, aO, cz, aP, cA, cB, cC, aQ, cD, aR, cE, aS, cF, Q, R int32
	var S, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, p, q, aT int32
	var T, aU, g, h, i, j, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, aV, aW, c5, aX int32
	_ = cj
	k = 0
	aY = m.G0
	c = aY - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	if l0 != 0 {
		goto A
	}
	aX = k
B:
	m.G0 = c + 48
	return aX
A:
	if l1 == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U == 0 {
		goto j
	}
	s = l1
	V = U
C:
	aZ = Fn27948(m, 8690105, V)
	a = m.M
	if aZ == 0 {
		goto D
	}
	W = s + 20
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != 0 {
		s = W
		V = X
		goto C
	}
j:
	t = 0
E:
	if l1 == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Y == 0 {
		goto k
	}
	u = l1
	Z = Y
F:
	a0 = Fn27948(m, 8875596, Z)
	a = m.M
	if a0 == 0 {
		goto G
	}
	aa = u + 20
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != 0 {
		u = aa
		Z = ab
		goto F
	}
k:
	v = 0
H:
	if t == 0 {
		goto e
	}
	a1 = Fn15921(m, t, c+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto e
	}
	if v == 0 {
		goto e
	}
	a3 = Fn15921(m, v, c+28)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto I
	}
e:
	Fn14959(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn14960(m, 8985666, 83, 8994438)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 4, 786690, w, w)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	T = w
l:
	aU = 0
	g = aU
	h = T
	i = k
	j = aU
b:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn14339(m, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn14339(m, cU)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn14339(m, cW)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Fn14337(m, cY)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Fn14337(m, c0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if h != 0 {
		goto J
	}
K:
	Fn16460(m, h, 10359)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if i != 0 {
		goto L
	}
M:
	Fn16460(m, i, 10359)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if g != 0 {
		goto N
	}
O:
	Fn16460(m, g, 10359)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aV = j
	aW = 0
P:
	Fn14316(m, aV)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	aX = aW
	goto B
D:
	t = s
	goto E
G:
	v = u
	goto H
I:
	l = 0
	if l2 == l {
		f = l
		F = k
		goto f
	}
	if l1 == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac == 0 {
		goto m
	}
	x = l1
	ad = ac
Q:
	a8 = Fn27948(m, 8622794, ad)
	a = m.M
	if a8 == 0 {
		goto R
	}
	ae = x + 20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af != 0 {
		x = ae
		ad = af
		goto Q
	}
m:
	y = 0
S:
	if y != 0 {
		goto T
	}
U:
	if l1 == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag == 0 {
		goto n
	}
	z = l1
	ah = ag
V:
	bb = Fn27948(m, 8961760, ah)
	a = m.M
	if bb == 0 {
		goto W
	}
	ai = z + 20
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 0 {
		z = ai
		ah = aj
		goto V
	}
n:
	o = 0
X:
	if o == 0 {
		goto o
	}
	bc = Fn15921(m, o, c+24)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto o
	}
	Fn14959(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn14960(m, 8985666, 97, 8994438)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ak = 0
	Fn14961(m, 4, 786690, ak, ak)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		T = l
		goto l
	}
a:
	return 0
p:
	T = l
	goto l
c:
	aT = 0
	g = aT
	h = p
	i = aT
	j = q
	goto b
f:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = Fn16381(m, l0, bt, bu, au)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		p = l
		q = f
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	if au == n {
		Q = n
		R = l
		S = n
		goto q
	}
	b = Fn16444(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if b != 0 {
		goto Y
	}
Z:
	if b == 0 {
		goto aa
	}
	av = *(*int32)(unsafe.Add(a, _consts[53]))
	if av != 0 {
		goto ab
	}
ac:
	d = Fn16444(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if d != 0 {
		goto ad
	}
ae:
	bH = Fn16356(m, d, l1, 25508464)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		g = n
		h = b
		i = d
		j = f
		goto b
	}
	e = Fn16444(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if e != 0 {
		goto af
	}
ag:
	bK = Fn16356(m, e, l1, 25508512)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		g = e
		h = b
		i = d
		j = f
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bM == 0 {
		goto g
	}
	if d == 0 {
		goto ah
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = bN
ai:
	if aB != 0 {
		goto g
	}
	if e == 0 {
		goto aj
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = bO
ak:
	if aC != 0 {
		goto g
	}
	if b == 0 {
		goto al
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = bP
am:
	if aD <= 1 {
		goto an
	}
	if b == 0 {
		goto ao
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = bT
ap:
	if F != 0 {
		goto r
	}
	if aF < 3 {
		goto r
	}
	Fn14959(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn14960(m, 8985666, 149, 8994438)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aG = 0
	Fn14961(m, 4, 786690, aG, aG)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	g = e
	h = b
	i = d
	j = f
	goto b
R:
	y = x
	goto S
T:
	a9 = Fn15907(m, y, c+20)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto p
	}
	goto U
o:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bh == 0 {
		goto aq
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = Fn14312(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if A == 0 {
		goto p
	}
	if l1 == 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if al == 0 {
		goto s
	}
	B = l1
	am = al
ar:
	bk = Fn27948(m, 9199827, am)
	a = m.M
	if bk == 0 {
		goto as
	}
	an = B + 20
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao != 0 {
		B = an
		am = ao
		goto ar
	}
s:
	C = 0
at:
	if l1 == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap == 0 {
		goto t
	}
	D = l1
	aq = ap
au:
	bl = Fn27948(m, 9188938, aq)
	a = m.M
	if bl == 0 {
		goto av
	}
	ar = D + 20
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		D = ar
		aq = as
		goto au
	}
t:
	E = 0
aw:
	if C == 0 {
		goto h
	}
	bm = Fn15921(m, C, c+40)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto h
	}
	if E == 0 {
		goto h
	}
	bo = Fn15921(m, E, c+36)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		f = A
		F = o
		goto f
	}
h:
	Fn14959(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn14960(m, 8985666, 111, 8994438)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	at = 0
	Fn14961(m, 4, 786690, at, at)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	p = l
	q = A
	goto c
W:
	o = z
	goto X
aq:
	f = 0
	F = o
	goto f
as:
	C = B
	goto at
av:
	E = D
	goto aw
q:
	cG = Fn16394(m, l0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto ax
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Fn14337(m, cL)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Fn14337(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn16448(m, R)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn16448(m, S)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn16448(m, Q)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aV = f
	aW = 1
	goto P
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10358
	goto Z
aa:
	p = 0
	q = f
	goto c
ab:
	G = av
	H = 25508420
ay:
	if l1 == 0 {
		goto i
	}
	if G == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aw == 0 {
		goto i
	}
	I = l1
	ax = aw
az:
	by = Fn27948(m, G, ax)
	a = m.M
	if by == 0 {
		goto aA
	}
	ay = I + 20
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az != 0 {
		I = ay
		ax = az
		goto az
	}
i:
	J = 0
aB:
	if J == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	bz = Fn15921(m, J, c+44)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		p = b
		q = f
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bC = Fn16457(m, b, bB)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		goto u
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn14337(m, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	p = b
	q = f
	goto c
u:
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	if aA != 0 {
		G = aA
		H = H + 4
		goto ay
	}
	goto ac
aA:
	J = I
	goto aB
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10358
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 10358
	goto ag
d:
	if b == 0 {
		goto aC
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = cx
aD:
	if aN != 0 {
		goto v
	}
	if d == 0 {
		goto aE
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = cy
aF:
	if aO != 0 {
		goto v
	}
	if e == 0 {
		goto aG
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = cz
aH:
	if aP == 0 {
		Q = e
		R = b
		S = d
		goto q
	}
v:
	Fn14959(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn14960(m, 8985666, 223, 8994438)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if b == 0 {
		goto aI
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = cC
aJ:
	if d == 0 {
		goto aK
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = cD
aL:
	if e == 0 {
		goto aM
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = cE
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	Fn14961(m, 4, 786691, 9306827, c)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	g = e
	h = b
	i = d
	j = f
	goto b
g:
	if b == 0 {
		goto aO
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = cu
aP:
	if aM == 0 {
		goto d
	}
	cv = Fn16392(m, l0, b, d, e)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		g = e
		h = b
		i = d
		j = f
		goto b
	}
	goto d
ah:
	aB = -1
	goto ai
aj:
	aC = -1
	goto ak
al:
	aD = -1
	goto am
an:
	Fn14959(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn14960(m, 8985666, 139, 8994438)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aE = 0
	Fn14961(m, 4, 786690, aE, aE)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	g = e
	h = b
	i = d
	j = f
	goto b
ao:
	aF = -1
	goto ap
r:
	if b == 0 {
		goto aQ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = bX
aR:
	if aH == 2 {
		goto aS
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cj = Fn14336(m, ci)
	a = m.M
	if b != 0 {
	}
	ck = Fn16376(m, l0, b, d, e)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		goto aT
	}
	cp = Fn16392(m, l0, b, d, e)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn14960(m, 8985666, 199, 8994438)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aL = 0
	Fn14961(m, 4, 786691, aL, aL)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	g = e
	h = b
	i = d
	j = f
	goto b
aQ:
	aH = -1
	goto aR
aS:
	r = 0
	if b == r {
		K = r
		goto w
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	if bY <= r {
		K = r
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+0)))
	K = b0
w:
	L = 0
	if b == L {
		N = L
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b1 <= 1 {
		N = L
		goto x
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	N = b3
x:
	b4 = Fn16382(m, l0, K, N)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		goto aU
	}
	if b == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = O - 1
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(b9 != 0) | base.B2i32(O < 3)
y:
	if b == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P - 1
	ca = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(ca != 0) | base.B2i32(P < 3)
z:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cc = Fn14336(m, cb)
	a = m.M
	cd = Fn16437(m, l0, cc, 0, f)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn14960(m, 8985666, 177, 8994438)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aJ = 0
	Fn14961(m, 4, 786691, aJ, aJ)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	g = e
	h = b
	i = d
	j = f
	goto b
aU:
	Fn14959(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn14960(m, 8985666, 158, 8994438)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aI = 0
	Fn14961(m, 4, 786691, aI, aI)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	g = e
	h = b
	i = d
	j = f
	goto b
aT:
	Fn14959(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn14960(m, 8985666, 190, 8994438)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aK = 0
	Fn14961(m, 4, 786691, aK, aK)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	g = e
	h = b
	i = d
	j = f
	goto b
aO:
	aM = -1
	goto aP
aC:
	aN = -1
	goto aD
aE:
	aO = -1
	goto aF
aG:
	aP = -1
	goto aH
aI:
	aQ = -1
	goto aJ
aK:
	aR = -1
	goto aL
aM:
	aS = -1
	goto aN
ax:
	Fn14959(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn14960(m, 8985666, 232, 8994438)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn14961(m, 4, 171, 9305713, 0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	g = Q
	h = R
	i = S
	j = f
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 10358
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 10358
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 10358
	goto O
}
func Fn17090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, T, b, J, K, A, x, l, n, o, p, q, r, s, t, u int32
	var v, U, V, W, X, Y, Z, L, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, w, c, d, e, f, g, h int32
	var i, j, k, N, O, F, ar, as, at, au, av, aw, ax, P, ay, az int32
	var aA, aB, aC, C, aD, aE, aF, aG, D, Q, G, aH, aI, R, aJ, aK int32
	var E, H, aL, aM, aN, aO, aP, aQ, aR, aS, S, aT, I, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, B, a9, ba, bb int32
	var z int32
	y = 0
	T = m.G0
	b = T - 336
	m.G0 = b
	base.MemoryFill(m, b+16, y, int32(256))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	if l0 == y {
		z = y
		goto c
	}
	J = 1
	if l1 == 0 {
		z = J
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K == 0 {
		z = J
		goto c
	}
	A = l1
	x = K
	l = 0
	n = y
	o = y
	p = y
	q = y
	r = y
	s = y
	t = y
	u = y
	v = y
i:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch U - 100 {
	case 0:
		goto j
	default:
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
	case 5:
		goto k
	case 9:
		goto l
	case 11:
		goto m
	case 12:
		goto n
	case 16:
		goto o
	}
a:
	N = A + 20
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O != 0 {
		A = N
		x = O
		l = w
		n = c
		o = d
		p = e
		q = f
		r = g
		s = h
		t = i
		u = j
		v = k
		goto i
	}
	if w == 0 {
		goto h
	}
	if e != 0 {
		goto p
	}
q:
	if c != 0 {
		goto r
	}
s:
	if g != 0 {
		goto t
	}
u:
	if i != 0 {
		goto v
	}
w:
	if j != 0 {
		goto x
	}
y:
	if k != 0 {
		goto z
	}
A:
	if f == 0 {
		goto h
	}
	a6 = Fn15912(m, f, b+8)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if a6 == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = a8
h:
	z = 1
c:
	m.G0 = b + 336
	return z
e:
	z = 0
	goto c
d:
	Fn14959(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	Fn14960(m, 8966988, B, 8612262)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	goto e
o:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if al != 108 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if am != 115 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	if an != 45 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	switch ao - 99 {
	case 0:
		goto B
	default:
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	case 11:
		goto C
	}
n:
	ak = Fn27948(m, 8852562, x+1)
	a = m.M
	if ak != 0 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	if n != 0 {
		goto D
	}
	w = l + 1
	c = A
	d = o
	e = p
	f = q
	g = r
	h = s
	i = t
	j = u
	k = v
	goto a
m:
	aj = Fn27948(m, 8714665, x+1)
	a = m.M
	if aj != 0 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	if t != 0 {
		goto E
	}
	w = l + 1
	c = n
	d = o
	e = p
	f = q
	g = r
	h = s
	i = A
	j = u
	k = v
	goto a
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if ac != 103 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if ad != 102 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	if ae != 49 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if af != 45 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	switch ag - 100 {
	case 0:
		goto F
	default:
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	case 12:
		goto G
	}
k:
	ab = Fn27948(m, 8654698, x+1)
	a = m.M
	if ab != 0 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	if q != 0 {
		goto H
	}
	w = l + 1
	c = n
	d = o
	e = p
	f = A
	g = r
	h = s
	i = t
	j = u
	k = v
	goto a
j:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if V != 105 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if W != 103 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	if X != 101 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if Y != 115 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	if Z != 116 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(x)+6)))
	if L != 0 {
		goto I
	}
	if p != 0 {
		goto J
	}
	w = l + 1
	c = n
	d = o
	e = A
	f = q
	g = r
	h = s
	i = t
	j = u
	k = v
	goto a
I:
	if L != 45 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	aa = Fn27948(m, 8522728, x+7)
	a = m.M
	if aa != 0 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	if o == 0 {
		w = l + 1
		c = n
		d = A
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	B = 256
	goto d
J:
	B = 266
	goto d
H:
	B = 283
	goto d
G:
	ai = Fn27948(m, 8549525, x+6)
	a = m.M
	if ai != 0 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	if s != 0 {
		goto K
	}
	w = l + 1
	c = n
	d = o
	e = p
	f = q
	g = r
	h = A
	i = t
	j = u
	k = v
	goto a
F:
	ah = Fn27948(m, 8445567, x+6)
	a = m.M
	if ah != 0 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	if r == 0 {
		w = l + 1
		c = n
		d = o
		e = p
		f = q
		g = A
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	B = 329
	goto d
K:
	B = 341
	goto d
E:
	B = 358
	goto d
D:
	B = 370
	goto d
C:
	aq = Fn27948(m, 8668735, x+5)
	a = m.M
	if aq != 0 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	if v != 0 {
		goto L
	}
	w = l + 1
	c = n
	d = o
	e = p
	f = q
	g = r
	h = s
	i = t
	j = u
	k = A
	goto a
B:
	ap = Fn27948(m, 8668675, x+5)
	a = m.M
	if ap != 0 {
		w = l
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = u
		k = v
		goto a
	}
	if u == 0 {
		w = l + 1
		c = n
		d = o
		e = p
		f = q
		g = r
		h = s
		i = t
		j = A
		k = v
		goto a
	}
	B = 412
	goto d
L:
	B = 424
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 272
	F = 0
	ar = Fn15924(m, e, b+12, 50)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar == 0 {
		z = F
		goto c
	}
	if d != 0 {
		goto M
	}
N:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15012(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = Fn15034(m, ax, b+272, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	if P == 0 {
		z = F
		goto c
	}
	goto q
b:
	return 0
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	at = Fn15924(m, d, b+12, 256)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at == 0 {
		z = F
		goto c
	}
	goto N
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if az != 4 {
		goto O
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C == 0 {
		goto e
	}
	aD = Fn27948(m, C, 9199789)
	a = m.M
	if aD == 0 {
		D = 23592048
		goto f
	}
	aE = Fn27948(m, C, 8817096)
	a = m.M
	if aE == 0 {
		D = 23592056
		goto f
	}
	aF = Fn27948(m, C, 8629785)
	a = m.M
	if aF == 0 {
		D = 23592064
		goto f
	}
	aG = Fn27948(m, C, 8630705)
	a = m.M
	if aG != 0 {
		goto P
	}
	D = 23592072
f:
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	G = Q
Q:
	switch G - 4 {
	case 0:
		goto R
	default:
		E = G
	case 2:
		goto e
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	goto s
O:
	aA = Fn15907(m, c, b+8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = aC
	goto Q
P:
	E = 0
	goto g
R:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aH != 0 {
		goto S
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = Fn15034(m, aI, 9201853, b+16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R
	if R == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = aK
	goto g
S:
	E = 4
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 272
	H = 0
	aL = Fn15924(m, g, b+12, 50)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aL == 0 {
		z = H
		goto c
	}
	if h != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
U:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15012(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = Fn15034(m, aR, b+272, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S
	if S == 0 {
		z = H
		goto c
	}
	goto u
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	aN = Fn15924(m, h, b+12, 256)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if aN != 0 {
		goto U
	}
	z = H
	goto c
v:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	aU = Fn15926(m, i, b+8, I, b+4)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU == 0 {
		z = I
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15841(m, aW, 8986340, 552)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aZ
	goto w
x:
	a0 = Fn15912(m, j, b+8)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 == 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a2
	goto y
z:
	a3 = Fn15912(m, k, b+8)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if a3 == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a5
	goto A
}
func Fn18608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, aH, aI, G, aJ, aK, H, aL, I, aM, aN, J, aO, K, aP, aQ int32
	var aR, w, aS, aT, aU, L, x, y, N, O, aV, P, aW, aX, Q, aY int32
	var aZ, a0, R, a1, a2, a3, S, a4, a5, a6, T, a7, a8, a9, U, ba int32
	var bb, bc, V, bd, W, i, be, z, bf, bg, p, d, X, Y, A, q int32
	var Z, aa, j, k, ab, bh, ac, bi, ad, bj, ae, af, ag, r, bk, bl int32
	var e, l, s, bm, bn, B, bo, bp, C, bq, br, D, bs, bt, ah, bu int32
	var n, o, bv, ai, bw, aj, bx, ak, by, al, bz, am, bA, bB, bC, bD int32
	var E, bE, an, bF, f, bG, bH, ao, bI int32
	var c, b, t, ap, bJ, aq, u, ar, bK, g, as, at, au, av, F, aw int64
	var ax, ay, az, v, bL, bM, aA, aB, aC, aD, aE, aF, aG int64
	h = 0
	aH = Fn18609(m, l0, l3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		f = h
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if K == 0 {
		goto h
	}
	L = I
	x = K
	y = G
i:
	c = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if uint64(c) < 2 {
		f = h
		goto b
	}
	b = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if b == 0 {
		f = h
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		f = h
		goto b
	}
	if 1 < uint64(base.I64_popcnt(c)) {
		f = h
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bJ = base.I64_div_u_s(int64(1073741823), b)
	if uint64(bJ) < uint64(t) {
		goto j
	}
	aq = b << 4
	if 63 < uint64(aq) {
		goto c
	}
	if int64(uint64(c)>>(uint(aq)%64)) == 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8975237, 458, 8764770)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	R = 0
	Fn14961(m, 6, 172, R, R)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	return 0
k:
	Fn14959(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn14960(m, 8975237, 170, 8445031)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ao = 0
	Fn14961(m, 57, 147, ao, ao)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	return 0
b:
	return f
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn14960(m, 8975237, 197, 8777738)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 57, 130, H, H)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return 0
g:
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8975237, 202, 8777738)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 57, 131, J, J)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	return 0
h:
	Fn15012(m, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Fn15034(m, aQ, 9167585, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = w
	if w == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = aU
	x = w
	y = aT
	goto i
j:
	Fn14959(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn14960(m, 8975237, 447, 8764770)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Q = 0
	Fn14961(m, 6, 172, Q, Q)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	return 0
c:
	u = b * t << 7
	if 2147483648 <= uint64(u) {
		goto l
	}
	ar = c + 2
	bK = base.I64_div_u_s(int64(144115188075855871), b)
	if uint64(bK) < uint64(ar) {
		goto m
	}
	g = b << 5
	as = ar * g << 2
	if uint64(as^-1) < uint64(u) {
		goto n
	}
	at = u + as
	au = 4294967295
	if uint64(au) <= uint64(ap) {
		goto o
	}
	av = ap
p:
	if uint64(av) < uint64(at) {
		goto q
	}
	if l1 == 0 {
		goto r
	}
	W = base.I32_wrap_i64(at)
	i = Fn15838(m, W, 8975237, 510)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if i == 0 {
		f = h
		goto b
	}
	z = base.I32_wrap_i64(u)
	bf = Fn15512(m, y, P, L, aV, 1, x, z, i, O, N)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto s
	}
t:
	Fn14959(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn14960(m, 8975237, 531, 8764770)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 6, 181, E, E)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	an = E
u:
	Fn15843(m, i, W, 8975237, 533)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	f = an
	goto b
l:
	Fn14959(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn14960(m, 8975237, 476, 8764770)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	S = 0
	Fn14961(m, 6, 172, S, S)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	return 0
m:
	Fn14959(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn14960(m, 8975237, 486, 8764770)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	T = 0
	Fn14961(m, 6, 172, T, T)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	return 0
n:
	Fn14959(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn14960(m, 8975237, 493, 8764770)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	U = 0
	Fn14961(m, 6, 172, U, U)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	return 0
o:
	av = au
	goto p
q:
	Fn14959(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn14960(m, 8975237, 502, 8764770)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	V = 0
	Fn14961(m, 6, 172, V, V)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	return 0
r:
	return 1
s:
	p = base.I32_wrap_i64(b) << 7
	d = i + z
	X = 2
	Y = base.I32_wrap_i64(g) << (uint(X) % 32)
	A = d + Y
	q = A + Y
	F = 0
v:
	Z = i + base.I32_wrap_i64(F*(b<<7))
	aa = base.B2i32(g == 0)
	if aa == 0 {
		goto w
	}
	ag = q
x:
	r = ag
	ay = 1
y:
	Fn18610(m, r, r+(0-p), b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	az = ay + 1
	if c != az {
		r = r + p
		ay = az
		goto y
	}
	Fn18610(m, d, q+base.I32_wrap_i64((c<<5+4294967264)*b)<<(uint(X)%32), b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	v = 0
d:
	if aa == 0 {
		goto z
	}
	Fn18610(m, d, A, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aF = v + 1
	if aF != c {
		v = aF
		goto d
	}
e:
	aG = F + 1
	if aG != t {
		F = aG
		goto v
	}
	am = 1
	bA = Fn15512(m, y, P, i, z, am, x, l2, l1, O, N)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		an = am
		goto u
	}
	goto t
w:
	j = q
	k = Z
	aw = g
A:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	ac = ab | bh<<8
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	ad = bi<<16 | ac
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	*(*int32)(unsafe.Add(a, uint32(j))) = bj<<24 | ad
	ae = 4
	af = j + ae
	ax = aw - 1
	if ax != 0 {
		j = af
		k = k + ae
		aw = ax
		goto A
	}
	ag = af
	goto x
z:
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(d+p+-64))))
	bM = base.I64_rem_u_s(bL, c)
	e = d
	l = q + base.I32_wrap_i64(bM*g)<<2
	aA = g
B:
	s = e + p
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bm ^ bn
	B = 4
	bo = *(*int32)(unsafe.Add(a, uint32(l+B)))
	bp = *(*int32)(unsafe.Add(a, uint32(e+B)))
	*(*int32)(unsafe.Add(a, uint32(s+B))) = bo ^ bp
	C = 8
	bq = *(*int32)(unsafe.Add(a, uint32(l+C)))
	br = *(*int32)(unsafe.Add(a, uint32(e+C)))
	*(*int32)(unsafe.Add(a, uint32(s+C))) = bq ^ br
	D = 12
	bs = *(*int32)(unsafe.Add(a, uint32(l+D)))
	bt = *(*int32)(unsafe.Add(a, uint32(e+D)))
	*(*int32)(unsafe.Add(a, uint32(s+D))) = bs ^ bt
	ah = 16
	aB = aA - 4
	if aB != 0 {
		e = e + ah
		l = l + ah
		aA = aB
		goto B
	}
	Fn18610(m, d, A, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aC = v + 1
	if aC != c {
		v = aC
		goto d
	}
	n = d
	aD = g
	o = Z
C:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	ai = 4
	bw = *(*int32)(unsafe.Add(a, uint32(n+ai)))
	*(*int32)(unsafe.Add(a, uint32(o+ai))) = bw
	aj = 8
	bx = *(*int32)(unsafe.Add(a, uint32(n+aj)))
	*(*int32)(unsafe.Add(a, uint32(o+aj))) = bx
	ak = 12
	by = *(*int32)(unsafe.Add(a, uint32(n+ak)))
	*(*int32)(unsafe.Add(a, uint32(o+ak))) = by
	al = 16
	aE = aD - 4
	if aE != 0 {
		n = n + al
		aD = aE
		o = o + al
		goto C
	}
	goto e
	goto e
}
func Fn19164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, ac, I, Q, R, H, G, b, c, d, e, f, g, h, i, j int32
	var k, l, n, o, p, q, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, S, aF, aG, aH, T, U, aI, O, aJ, aK, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, V, W, aL, aM, aN int32
	var X, Y, aO, Z, aP, aQ, aR, aa, P, ab, aS, aT, aU, aV, aW, aX int32
	var N, aY, K, aZ, a0, a1, L int32
	J = 0
	ac = m.G0
	I = ac - 80
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = J
	if l0 == J {
		L = J
		goto d
	}
	Q = 0
	base.MemoryFill(m, I+12, Q, int32(68))
	if l1 == Q {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R == 0 {
		goto f
	}
	H = l1
	G = R
	b = J
	c = J
	d = J
	e = J
	f = J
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
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch ad - 99 {
	case 0:
		goto k
	default:
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
	case 10:
		goto l
	case 15:
		goto m
	case 16:
		goto n
	case 18:
		goto o
	}
a:
	V = H + 20
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W != 0 {
		H = V
		G = W
		b = r
		c = s
		d = t
		e = u
		f = v
		g = w
		h = x
		i = y
		j = z
		k = A
		l = B
		n = C
		o = D
		p = E
		q = F
		goto j
	}
f:
	aL = Fn19145(m, l0, I+12, l1, I+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	if aL == 0 {
		L = J
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if aN != 0 {
		L = 1
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y != 0 {
		goto p
	}
q:
	Z = *(*int32)(unsafe.Add(a, uint32(I)+72))
	if Z == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(X)+24))
	aQ = Fn15909(m, Z, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	if aQ != 0 {
		goto g
	}
	N = 0
e:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aY == 0 {
		L = N
		goto d
	}
	L = N
d:
	m.G0 = I + 80
	return L
b:
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	Fn14960(m, 8965027, K, 8612858)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	Fn14961(m, 57, 252, 8908320, I)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	L = J
	goto d
o:
	aK = Fn27948(m, 8651431, G+1)
	a = m.M
	if aK != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if q != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(I)+72)) = H
	r = b
	s = c
	t = d
	u = e
	v = f
	w = g
	x = h
	y = i
	z = j
	A = k
	B = l
	C = n
	D = o
	E = p
	F = H
	goto a
n:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if aG != 116 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	switch aH - 97 {
	case 0:
		goto s
	default:
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	case 17:
		goto t
	}
m:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if at != 101 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if au != 115 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	if av != 101 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if aw != 101 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	if ax != 100 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(G)+6)))
	if ay != 95 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(G)+7)))
	switch az - 99 {
	case 0:
		goto u
	default:
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	case 15:
		goto v
	case 17:
		goto w
	}
l:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	switch af - 97 {
	case 0:
		goto x
	default:
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	case 8:
		goto y
	}
k:
	ae = Fn27948(m, 8607484, G+1)
	a = m.M
	if ae != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(I)+68)) = H
		r = H
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	K = 76
	goto b
y:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if ao != 110 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	if ap != 95 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	switch aq - 101 {
	case 0:
		goto z
	default:
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	case 9:
		goto A
	}
x:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if ag != 120 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	if ah != 95 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	switch ai - 97 {
	case 0:
		goto B
	default:
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	case 4:
		goto C
	case 13:
		goto D
	case 15:
		goto E
	case 17:
	}
	an = Fn27948(m, 8444772, G+5)
	a = m.M
	if an != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if g != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = H
	r = b
	s = c
	t = d
	u = e
	v = f
	w = H
	x = h
	y = i
	z = j
	A = k
	B = l
	C = n
	D = o
	E = p
	F = q
	goto a
E:
	am = Fn27948(m, 8685791, G+5)
	a = m.M
	if am != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if f != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = H
	r = b
	s = c
	t = d
	u = e
	v = H
	w = g
	x = h
	y = i
	z = j
	A = k
	B = l
	C = n
	D = o
	E = p
	F = q
	goto a
D:
	al = Fn27948(m, 8685957, G+5)
	a = m.M
	if al != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if e != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = H
	r = b
	s = c
	t = d
	u = H
	v = f
	w = g
	x = h
	y = i
	z = j
	A = k
	B = l
	C = n
	D = o
	E = p
	F = q
	goto a
C:
	ak = Fn27948(m, 8685423, G+5)
	a = m.M
	if ak != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if d != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = H
	r = b
	s = c
	t = H
	u = e
	v = f
	w = g
	x = h
	y = i
	z = j
	A = k
	B = l
	C = n
	D = o
	E = p
	F = q
	goto a
B:
	aj = Fn27948(m, 8685850, G+5)
	a = m.M
	if aj != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(I)+44)) = H
		r = b
		s = H
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	K = 116
	goto b
I:
	K = 127
	goto b
H:
	K = 138
	goto b
G:
	K = 149
	goto b
F:
	K = 160
	goto b
A:
	as = Fn27948(m, 8685957, G+5)
	a = m.M
	if as != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if i != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = H
	r = b
	s = c
	t = d
	u = e
	v = f
	w = g
	x = h
	y = H
	z = j
	A = k
	B = l
	C = n
	D = o
	E = p
	F = q
	goto a
z:
	ar = Fn27948(m, 8685423, G+5)
	a = m.M
	if ar != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(I)+24)) = H
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = H
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	K = 186
	goto b
J:
	K = 197
	goto b
w:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aC != 105 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if aD != 109 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(G)+10)))
	if aE != 101 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(G)+11)))
	if S != 0 {
		goto K
	}
	if n != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = H
	r = b
	s = c
	t = d
	u = e
	v = f
	w = g
	x = h
	y = i
	z = j
	A = k
	B = l
	C = H
	D = o
	E = p
	F = q
	goto a
v:
	aB = Fn27948(m, 8501187, G+8)
	a = m.M
	if aB != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if k != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = H
	r = b
	s = c
	t = d
	u = e
	v = f
	w = g
	x = h
	y = i
	z = j
	A = H
	B = l
	C = n
	D = o
	E = p
	F = q
	goto a
u:
	aA = Fn27948(m, 8598537, G+8)
	a = m.M
	if aA != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(I)+48)) = H
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = H
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	K = 240
	goto b
M:
	K = 251
	goto b
K:
	if S != 95 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	aF = Fn27948(m, 8715184, G+12)
	a = m.M
	if aF != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(I)+60)) = H
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = H
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	K = 278
	goto b
L:
	K = 287
	goto b
t:
	aJ = Fn27948(m, 8737316, G+3)
	a = m.M
	if aJ != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if p != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = H
	r = b
	s = c
	t = d
	u = e
	v = f
	w = g
	x = h
	y = i
	z = j
	A = k
	B = l
	C = n
	D = o
	E = H
	F = q
	goto a
s:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	if T != 116 {
		goto O
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if U != 101 {
		goto P
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	O = aI
h:
	if O != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if o != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = H
	r = b
	s = c
	t = d
	u = e
	v = f
	w = g
	x = h
	y = i
	z = j
	A = k
	B = l
	C = n
	D = H
	E = p
	F = q
	goto a
O:
	O = 116 - T
	goto h
P:
	O = 101 - U
	goto h
Q:
	K = 316
	goto b
N:
	K = 327
	goto b
r:
	K = 340
	goto b
c:
	return 0
p:
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if base.B2i32(aO == 1) == 0 {
		L = 0
		goto d
	}
	goto q
g:
	aa = *(*int32)(unsafe.Add(a, uint32(I)+68))
	if aa != 0 {
		goto R
	}
i:
	aW = Fn19144(m, l0, I+12)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	N = aW
	goto e
R:
	P = 0
	ab = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if ab == P {
		N = P
		goto e
	}
	aS = Fn15108(m, ab)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	aU = Fn15927(m, aa, aS)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	if aU == 0 {
		N = P
		goto e
	}
	goto i
	goto i
}
func Fn19745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, ab, ac, ad, d, e, ae, af, f, n, c, ag, o, ah, ai, aj int32
	var bn, bo, bp, p, ak, q, al, am, an, bq, br, bs, r, ao, s, ap int32
	var aq, ar, bt, bu, bv, t, as, u, at, au, av, bw, bx, by, v, aw int32
	var w, ax, ay, az, bz, bA, bB, x, aA, y, aB, aC, aD, bC, bD, bE int32
	var z, aE, A, aF, aG, aH, bF, bG, bH, B, C, aI, D, E, aJ, aK int32
	var bI, bJ, bK, aL, aM, aN, h, i, F, g, l, aO, aP, G, aQ, H int32
	var I, aR, aS, bL, bM, bN, aT, aU, J, aV, K, L, aW, aX, bO, bP int32
	var bQ, aY, aZ, N, a0, O, P, a1, a2, bR, bS, bT, a3, a4, Q, a5 int32
	var R, S, a6, a7, bU, bV, bW, a8, a9, T, ba, U, V, bb, bc, bX int32
	var bY, bZ, bd, be, W, bf, X, Y, bg, bh, b0, b1, b2, bi, Z, bj int32
	var aa, bk, bl, bm, b3, b4, b5, j, k int32
	b = l0 + 2
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ad = int32(uint32(l1) >> 3)
	if ad != 0 {
		d = l2
		e = l3
		ae = ab
		af = ad
		f = ac
		for {
			n = 1
			c = 255
			ag = b + (f+n)&c
			o = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
			ah = o + ae
			ai = b + ah&c
			aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
			*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aj)
			*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(o)
			bn = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+(o+aj)&c))))
			bp = bn ^ bo
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bp)
			p = 2
			ak = b + (f+p)&c
			q = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
			al = q + ah
			am = b + al&c
			an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
			*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(an)
			*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(q)
			bq = int32(*(*uint8)(unsafe.Add(a, uint32(d+n))))
			br = int32(*(*uint8)(unsafe.Add(a, uint32(b+(q+an)&c))))
			bs = bq ^ br
			*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(bs)
			r = 3
			ao = b + (f+r)&c
			s = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
			ap = s + al
			aq = b + ap&c
			ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
			*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ar)
			*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(s)
			bt = int32(*(*uint8)(unsafe.Add(a, uint32(d+p))))
			bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+(s+ar)&c))))
			bv = bt ^ bu
			*(*uint8)(unsafe.Add(a, uint32(e+p))) = uint8(bv)
			t = 4
			as = b + (f+t)&c
			u = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
			at = u + ap
			au = b + at&c
			av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
			*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(av)
			*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(u)
			bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+r))))
			bx = int32(*(*uint8)(unsafe.Add(a, uint32(b+(u+av)&c))))
			by = bw ^ bx
			*(*uint8)(unsafe.Add(a, uint32(e+r))) = uint8(by)
			v = 5
			aw = b + (f+v)&c
			w = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
			ax = w + at
			ay = b + ax&c
			az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
			*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(az)
			*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(w)
			bz = int32(*(*uint8)(unsafe.Add(a, uint32(d+t))))
			bA = int32(*(*uint8)(unsafe.Add(a, uint32(b+(w+az)&c))))
			bB = bz ^ bA
			*(*uint8)(unsafe.Add(a, uint32(e+t))) = uint8(bB)
			x = 6
			aA = b + (f+x)&c
			y = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
			aB = y + ax
			aC = b + aB&c
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
			*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(aD)
			*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(y)
			bC = int32(*(*uint8)(unsafe.Add(a, uint32(d+v))))
			bD = int32(*(*uint8)(unsafe.Add(a, uint32(b+(y+aD)&c))))
			bE = bC ^ bD
			*(*uint8)(unsafe.Add(a, uint32(e+v))) = uint8(bE)
			z = 7
			aE = b + (f+z)&c
			A = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
			aF = A + aB
			aG = b + aF&c
			aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
			*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(aH)
			*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(A)
			bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+x))))
			bG = int32(*(*uint8)(unsafe.Add(a, uint32(b+(A+aH)&c))))
			bH = bF ^ bG
			*(*uint8)(unsafe.Add(a, uint32(e+x))) = uint8(bH)
			B = 8
			C = f + B
			aI = b + C&c
			D = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
			E = D + aF
			aJ = b + E&c
			aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
			*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(aK)
			*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(D)
			bI = int32(*(*uint8)(unsafe.Add(a, uint32(d+z))))
			bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+(D+aK)&c))))
			bK = bI ^ bJ
			*(*uint8)(unsafe.Add(a, uint32(e+z))) = uint8(bK)
			aL = e + B
			aM = d + B
			aN = af - n
			if aN != 0 {
				d = aM
				e = aL
				ae = E
				af = aN
				f = C
				continue
			}
			break
			break
		}
		h = aM
		i = aL
		F = E
		g = C
	} else {
		h = l2
		i = l3
		F = ab
		g = ac
	}
	l = l1 & 7
	if l == 0 {
		j = F
		k = g
	} else {
		aO = 1
		aP = g + aO
		G = 255
		aQ = b + aP&G
		H = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
		I = H + F
		aR = b + I&G
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
		*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(aS)
		*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(H)
		bL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		bM = int32(*(*uint8)(unsafe.Add(a, uint32(b+(H+aS)&G))))
		bN = bL ^ bM
		*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bN)
		if l == aO {
			j = I
			k = aP
		} else {
			aT = 2
			aU = g + aT
			J = 255
			aV = b + aU&J
			K = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
			L = K + I
			aW = b + L&J
			aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
			*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(aX)
			*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(K)
			bO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
			bP = int32(*(*uint8)(unsafe.Add(a, uint32(b+(K+aX)&J))))
			bQ = bO ^ bP
			*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(bQ)
			if l == aT {
				j = L
				k = aU
			} else {
				aY = 3
				aZ = g + aY
				N = 255
				a0 = b + aZ&N
				O = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
				P = O + L
				a1 = b + P&N
				a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
				*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(a2)
				*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(O)
				bR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
				bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+(O+a2)&N))))
				bT = bR ^ bS
				*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(bT)
				if l == aY {
					j = P
					k = aZ
				} else {
					a3 = 4
					a4 = g + a3
					Q = 255
					a5 = b + a4&Q
					R = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
					S = R + P
					a6 = b + S&Q
					a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
					*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(a7)
					*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(R)
					bU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
					bV = int32(*(*uint8)(unsafe.Add(a, uint32(b+(R+a7)&Q))))
					bW = bU ^ bV
					*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(bW)
					if l == a3 {
						j = S
						k = a4
					} else {
						a8 = 5
						a9 = g + a8
						T = 255
						ba = b + a9&T
						U = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
						V = U + S
						bb = b + V&T
						bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
						*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(bc)
						*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(U)
						bX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
						bY = int32(*(*uint8)(unsafe.Add(a, uint32(b+(U+bc)&T))))
						bZ = bX ^ bY
						*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(bZ)
						bd = l - a8
						if bd == 0 {
							j = V
							k = a9
						} else {
							be = g + 6
							W = 255
							bf = b + be&W
							X = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
							Y = X + V
							bg = b + Y&W
							bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
							*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(bh)
							*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(X)
							b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
							b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+(X+bh)&W))))
							b2 = b0 ^ b1
							*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(b2)
							if bd == 1 {
								j = Y
								k = be
							} else {
								bi = g + 7
								Z = 255
								bj = b + bi&Z
								aa = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
								bk = aa + Y
								bl = b + bk&Z
								bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
								*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(bm)
								*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(aa)
								b3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
								b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+(aa+bm)&Z))))
								b5 = b3 ^ b4
								*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(b5)
								j = bk
								k = bi
							}
						}
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	return
}
func Fn20098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, p, aV, aW, aX, q, B, C, V, W, X, Y, D, Z, aa, aY int32
	var aZ, ab, ac, ad, ae, af, ag, ah, r, a0, a1, E, F, G, ai, a2 int32
	var a3, aj, ak, H, al, am, g, an, j, s, a4, ao, I, ap, t, aq int32
	var ar, c, a5, h, J, as, at, a6, k, a7, a8, au, u, a9, K, L int32
	var N, av, aw, l, i, v, ba, ax, O, ay, w, az, aA, d, bb, P int32
	var Q, aB, bc, bd, aC, aD, x, R, aE, aF, S, be, bf, bg, bh, b int32
	var y, aG, aH, T, aI, bi, aJ, aK, bj, aL, aM, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, n, bC, bD int32
	var bE, bF, aN, bG, aO, bH, aP, aQ, o, bI, aR, U, z, aS, A, bJ int32
	var e, aT, bK int32
	var aU int64
	_, _, _, _ = a5, bb, bw, by
	f = l2
	p = 0
	aV = m.G0
	m.G0 = aV - 32
	aW = m.G0
	if aW < p {
		goto r
	}
	if l1 != 0 {
		goto s
	}
	q = p
t:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if B != 0 {
		goto u
	}
	D = p
v:
	Z = l0 + 416
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	if aa != 0 {
		goto w
	}
	ac = l0 + 420
	ad = l0 + 424
x:
	ae = 25702500
	af = *(*int32)(unsafe.Add(a, uint32(ac)))
	if af == 0 {
		H = ae
		goto e
	}
	ag = ad
	ah = af
y:
	r = *(*int32)(unsafe.Add(a, uint32(ag)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if D != a0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	E = a1
	F = l1
z:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if G == ai {
		goto A
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[54]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[54]))))
	if a2 != a3 {
		goto j
	}
B:
	aj = 1
	E = E + aj
	F = F + aj
	goto z
r:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bK = m.G0
	m.G0 = bK + 32
	return aT
s:
	aX = Fn27955(m, l1)
	a = m.M
	q = aX & 1073741823
	goto t
u:
	C = l1 + 1
	V = B
	W = p
C:
	X = (W + V&223) * -1640531535
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if Y != 0 {
		C = C + 1
		V = Y
		W = X
		goto C
	}
	D = X
	goto v
w:
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	aZ = base.I32_rem_u_s(D, aY)
	ab = aa + aZ<<3
	ac = ab
	ad = ab + 4
	goto x
e:
	al = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if al != 0 {
		goto D
	}
	if l4 != 0 {
		goto l
	}
	k = 0
m:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[54]))))
	a8 = base.I32_rem_u_s(q+a7, int32(23))
	au = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[55])))
	if au == 0 {
		goto E
	}
	u = au
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	K = a9
	L = l1
G:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if N == av {
		goto H
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[54]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[54]))))
	if bc != bd {
		goto I
	}
J:
	aC = 1
	K = K + aC
	L = L + aC
	goto G
K:
	H = ae
	goto e
j:
	ak = ah - 1
	if ak != 0 {
		ag = r
		ah = ak
		goto y
	}
	goto K
A:
	if G != 0 {
		goto B
	}
	H = r
	goto e
a:
	aT = e
	goto k
f:
	aT = 0
	goto k
n:
	if aS != 0 {
		e = A
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bJ != 0 {
		e = A
		goto a
	}
	goto f
g:
	if z == 0 {
		goto f
	}
	aS = U
	A = z
	goto n
l:
	S = q + 41
	aU = base.I64_extend_i32_u(S)
	if l0 != 0 {
		goto L
	}
	bg = Fn19863(m, aU)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	b = bg
M:
	if b == 0 {
		goto f
	}
	if S != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(f)
	y = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	aG = q + 1
	if aG != 0 {
		goto P
	}
Q:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aH != 0 {
		goto R
	}
	aL = y
S:
	aM = Fn20100(m, Z, aL, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	if b == aM {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	e = b
	goto a
h:
	aE = 0
	aF = base.B2i32(l4 != aE)
	if l4 == aE {
		U = aF
		z = x
		goto g
	}
	if 5 < R {
		U = aF
		z = x
		goto g
	}
	goto l
U:
	at = 0
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if a6&2 == at {
		aS = at
		A = h
		goto n
	}
	k = h
	goto m
D:
	am = 0
	g = al
	an = am
	j = am
V:
	s = int32(*(*int16)(unsafe.Add(a, uint32(g))))
	if f == s {
		t = 4
		goto o
	}
	if base.B2i32(f != -2) == 0 {
		goto W
	}
	I = 0
	if I <= s {
		c = I
		goto c
	}
	ap = 1
	if 4294967293 < uint32(s) {
		t = ap
		goto o
	}
	if f < -2-s {
		c = I
		goto c
	}
	t = ap
o:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if l3 == aq&3 {
		goto X
	}
	ar = 1
	c = int32(uint32(l3&aq)>>(uint(ar)%32))&ar + t
c:
	a5 = base.B2i32(uint32(j) < uint32(c))
	if uint32(j) < uint32(c) {
		goto Y
	}
	h = an
Z:
	if uint32(j) < uint32(c) {
		goto aa
	}
	J = j
ab:
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if as != 0 {
		g = as
		an = h
		j = J
		goto V
	}
	if l4 != 0 {
		x = h
		R = J
		goto h
	}
	if h != 0 {
		goto U
	}
	k = 0
	goto m
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if a4 != 0 {
		goto ac
	}
	ao = 0
ad:
	c = ao
	goto c
ac:
	ao = 6
	goto ad
X:
	c = t | 2
	goto c
Y:
	h = g
	goto Z
aa:
	J = c
	goto ab
E:
	U = 0
	z = k
	goto g
ae:
	x = k
	R = 0
	goto h
I:
	aD = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if aD != 0 {
		u = aD
		goto F
	}
	goto ae
H:
	if N != 0 {
		goto J
	}
	aw = k
	l = 0
	i = u
af:
	v = int32(*(*int16)(unsafe.Add(a, uint32(i))))
	if f == v {
		w = 4
		goto p
	}
	if base.B2i32(f != -2) == 0 {
		goto ag
	}
	O = 0
	if O <= v {
		d = O
		goto d
	}
	ay = 1
	if 4294967293 < uint32(v) {
		w = ay
		goto p
	}
	if f < -2-v {
		d = O
		goto d
	}
	w = ay
p:
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if l3 == az&3 {
		goto ah
	}
	aA = 1
	d = int32(uint32(l3&az)>>(uint(aA)%32))&aA + w
d:
	bb = base.B2i32(uint32(l) < uint32(d))
	if uint32(l) < uint32(d) {
		goto ai
	}
	P = aw
aj:
	if uint32(l) < uint32(d) {
		goto ak
	}
	Q = l
al:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aB != 0 {
		aw = P
		l = Q
		i = aB
		goto af
	}
	x = P
	R = Q
	goto h
ag:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ba != 0 {
		goto am
	}
	ax = 0
an:
	d = ax
	goto d
am:
	ax = 6
	goto an
ah:
	d = w | 2
	goto d
ai:
	P = i
	goto aj
ak:
	Q = d
	goto al
L:
	be = Fn19876(m, l0, aU)
	a = m.M
	bf = m.ExcPending
	if bf == 0 {
		b = be
		goto M
	}
b:
	return 0
N:
	base.MemoryFill(m, b, int32(0), S)
	goto O
P:
	base.MemoryCopy(m, y, l1, aG)
	goto Q
R:
	T = y
	aI = aH
ao:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aI&255)+uint32(_consts[54]))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bi)
	aJ = T + 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if aK != 0 {
		T = aJ
		aI = aK
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aL = bj
	goto S
T:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(bl) <= uint32(b) {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(bm) <= uint32(b) {
		goto ap
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(bo) {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
i:
	n = 0
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if bC != 0 {
		e = n
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bD != 0 {
		e = n
		goto a
	}
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < bF {
		goto aq
	}
ar:
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(aN)
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = bG + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if aO == aN {
		e = n
		goto a
	}
	Fn19917(m, aO, 8397341, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = 7
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+168))
	if aQ == 0 {
		e = n
		goto a
	}
	o = aQ
as:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 7
	bI = *(*int32)(unsafe.Add(a, uint32(o)+40))
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = bI + 1
	aR = *(*int32)(unsafe.Add(a, uint32(o)+168))
	if aR != 0 {
		o = aR
		goto as
	}
	e = n
	goto a
q:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if bq != 0 {
		goto at
	}
	bs = *(*int32)(unsafe.Add(a, _consts[56]))
	if bs != 0 {
		goto au
	}
av:
	bA = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[bA].(func(*base.Module, int32))(m, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	goto i
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto i
at:
	Fn19856(m, l0, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	goto i
au:
	bt = *(*int32)(unsafe.Add(a, _consts[58]))
	bu = m.T0[bt].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	bw = 25702016
	bx = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = bx - bu
	by = 25702052
	bz = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = bz - 1
	goto av
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto ar
}
func Fn20781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, B, b, e, ay, az, Q, h, aA, R, aB, S, T, aC, d, C int32
	var aD, aE, aF, aG, i, U, D, aH, aI, aJ, aK, j, V, E, aL, W int32
	var o, aM, X, k, F, p, Y, Z, aN, aO, aP, G, H, aQ, aa, q int32
	var ab, I, aR, aS, aT, aU, l, ac, r, aV, aW, aX, aY, n, ad, aZ int32
	var a0, ae, J, a1, a2, a3, a4, a5, a6, af, ag, a7, a8, a9, ba, ah int32
	var c, K, s, bb, t, bc, u, ai, f, aj, bd, v, w, x, be, bf int32
	var bg, L, N, ak, al, am, O, an, bh, ao, ap, aq, y, bi, bj, z int32
	var bk, ar, P, bl, as, bm, bn, bo, A, at, au, bp, bq, br, bs, av int32
	var aw, bt, bu, ax, bv int32
	_, _, _, _, _ = aE, aI, aS, aZ, bm
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = l1
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if ay == 0 {
		h = e
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if az == l3 {
		h = e
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Q != 0 {
		e = Q
		goto h
	}
	h = 0
d:
	if l3 == 0 {
		goto b
	}
	if l4 == g {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if aA&128 == 0 {
		goto i
	}
	W = l2 + 8
j:
	o = *(*int32)(unsafe.Add(a, uint32(W)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(o)+55)))
	if aM&3 != 2 {
		W = o + 20
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(o)+50)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = X + k
	F = X + 1
	if k != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV <= r {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r + 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = aY + r*20
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n))) = 64797
	ad = r
n:
	aZ = Fn20477(m, b, 72, 11, 2, 0, 8801117, -1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ae != 0 {
		goto o
	}
	J = l0
p:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(J)+27)))
	a2 = a1 | 2
	*(*uint16)(unsafe.Add(a, uint32(J)+27)) = uint16(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+87)))
	if a5 != 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	af = a6 + ad*20
r:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = a3
b:
	ag = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a8 = Fn20622(m, B, a7, ag)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	if 0 < ba {
		goto s
	}
t:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	br = Fn20513(m, B, bq, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if av != 0 {
		goto u
	}
	ax = ag
v:
	Fn20446(m, l0, a8, br, ax, 2, h)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	return
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if R == 0 {
		goto w
	}
	T = R - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(T)
	aC = *(*int32)(unsafe.Add(a, uint32(l0+T&255<<2)+136))
	d = aC
x:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD <= C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C + 1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = aG + C*20
	U = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(i))) = 144
z:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aH <= D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D + 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = aK + D*20
	V = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j))) = 30
B:
	if d == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(E) {
		goto b
	}
	aL = E + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(l0+E<<2)+136)) = d
	goto b
w:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	S = aB + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = S
	d = S
	goto x
y:
	aE = Fn20060(m, b, 144, l4, d, 0)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		goto z
	}
a:
	return
A:
	aI = Fn20060(m, b, 30, g, 0, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto B
k:
	p = 0
C:
	Y = -1
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+52)))
	if Z == 0 {
		q = Y
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO+p<<1))))
	G = 0
	H = aN
D:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if aQ == aP {
		goto E
	}
	aa = G + 1
	if Z != aa {
		G = aa
		H = H + 2
		goto D
	}
	q = Y
e:
	ab = p + F
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aR <= I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = aU + I*20
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(l))) = 96
G:
	ac = p + 1
	if ac != k {
		p = ac
		goto C
	}
	goto l
E:
	q = G
	goto e
F:
	aS = Fn20060(m, b, 96, l4, q, ab)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto G
m:
	aW = Fn20049(m, b, 29, g, 0, F, k)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ad = aW
	goto n
o:
	J = ae
	goto p
q:
	af = 25702520
	goto r
s:
	ah = 0
	c = ah
	K = ah
H:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(s+c*12)+5)))
	if bb != 69 {
		goto f
	}
	t = base.I32_extend16_s(c)
	if t < 0 {
		z = t
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if bc&32 == 0 {
		z = t
		goto c
	}
	if c&65535 == 0 {
		goto I
	}
	u = 0
	if 3 <= uint32(c-1) {
		goto J
	}
	ak = u
	al = u
K:
	am = ak
	O = s + al*12 + 10
	an = K & 3
L:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	ao = 1
	ap = int32(uint32(bh^-1)>>5)&ao + am
	aq = an - ao
	if aq != 0 {
		am = ap
		O = O + 12
		an = aq
		goto L
	}
	y = ap
g:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s+t*12)+10)))
	if bi&32 == 0 {
		goto M
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+36)))
	z = bj + (c - y)
c:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ar = bk + base.I32_extend16_s(z)
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bl <= P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P + 1
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = bo + P*20
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(A))) = 89
f:
	at = 1
	au = c + at
	bp = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	if au < bp {
		c = au
		K = K + at
		goto H
	}
	goto t
I:
	y = 0
	goto g
J:
	ai = u
	f = s + 46
	aj = u
O:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(f-36))))
	v = -1
	w = 5
	x = 1
	be = int32(*(*uint16)(unsafe.Add(a, uint32(f-24))))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(f-12))))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	L = int32(uint32(bd^v)>>(uint(w)%32))&x + ai + int32(uint32(be^v)>>(uint(w)%32))&x + int32(uint32(bf^v)>>(uint(w)%32))&x + int32(uint32(bg^v)>>(uint(w)%32))&x
	N = aj + 4
	if c&2147450876 != N {
		ai = L
		f = f + 48
		aj = N
		goto O
	}
	if c&3 == 0 {
		y = L
		goto g
	}
	ak = L
	al = N
	goto K
M:
	z = y
	goto c
N:
	as = 0
	bm = Fn20060(m, b, 89, ar, as, as)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto f
u:
	aw = 0
	bt = Fn20498(m, B, av, aw, aw)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ax = bt
	goto v
}
func Fn21082(m *base.Module, l0 int32) {
	a := m.M
	var e, a9, v, b, O, P, w, Q, R, ba, ap, f, x, bb, bc, n int32
	var bd, y, be, bf, bg, bh, bi, S, bj, z, T, bk, aq, bl, bm, bn int32
	var bo, A, bp, ar, U, V, o, W, B, bq, br, g, as, at, bs, bt int32
	var bu, X, Y, p, Z, c, bv, au, aa, av, bw, bx, by, bz, aw, bA int32
	var bB, bC, bD, ax, bE, bF, ay, az, C, i, D, ab, bG, bH, aA, ac int32
	var bI, bJ, aB, E, ad, ae, af, aC, bK, bL, aD, F, aE, bM, ag, aF int32
	var bN, bO, bP, G, aG, bQ, bR, bS, ah, bT, aH, aI, bU, H, aJ, bV int32
	var bW, bX, ai, bY, bZ, q, b0, b1, b2, b3, aK, b4, aL, b5, aM, b6 int32
	var b7 int32
	var aN, aO, aP, r, aj, b8, h, aQ, I, b9, ak, ca, aR, aS, al, aT int64
	var aU, am, aV, aW, cb, aX, cc, an, aY, s, aZ, a0, cd, a1, a2, j int64
	var J, a3, k, K, a4, L, l, N, a5, d, ao, a6, a7, t, a8, u int64
	var ce, cf int64
	_, _, _ = bH, bJ, bL
	e = 0
	aN = 0
	a9 = m.G0
	v = a9 - 16
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if aN < aO {
		goto n
	}
o:
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bb)
a:
	m.G0 = v + 16
	return
p:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bc)
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	if f != 1 {
		goto d
	}
	if y != 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if be != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)))
	if I != b9 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bh = Fn19861(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh != 0 {
		goto e
	}
	if I == 0 {
		goto r
	}
	ak = I << 1
s:
	S = Fn19865(m, bg, ak*24)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if S == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	ca = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aR = ca
	z = S
t:
	T = 24
	*(*int64)(unsafe.Add(a, uint32(z+base.I32_wrap_i64(aR)*T))) = h
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(z+bk*T)+8)) = -1
	aS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS + 1
	aq = z + base.I32_wrap_i64(aS)*T
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = x
	goto a
n:
	O = b + 56
	aP = aO
	P = e
	w = e
	Q = e
	r = int64(-9223372036854775807 - 1)
u:
	R = *(*int32)(unsafe.Add(a, uint32(O)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if ba != 0 {
		f = w
		x = Q
		h = r
		goto f
	}
	aj = *(*int64)(unsafe.Add(a, uint32(R)))
	if r <= aj {
		goto v
	}
	ap = 0
w:
	if ap == 0 {
		goto x
	}
	f = w + base.B2i32(aj == r)
	x = Q
	h = r
f:
	aQ = aP - 1
	if aQ != 0 {
		O = O + 4
		aP = aQ
		P = P + 1
		w = f
		Q = x
		r = h
		goto u
	}
	if f != 0 {
		goto p
	}
	goto o
v:
	ap = w
	goto w
x:
	b8 = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	f = 1
	x = P
	h = aj
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = 7
	goto a
d:
	if f < 2 {
		goto a
	}
	if y == 1 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bl == 0 {
		goto y
	}
	am = al
z:
	if am <= 0 {
		goto A
	}
	aV = 0
	U = b + 56
	aW = am
	V = 0
	o = e
	W = e
B:
	B = *(*int32)(unsafe.Add(a, uint32(U)))
	cb = *(*int64)(unsafe.Add(a, uint32(B)))
	if cb == h {
		goto C
	}
	an = aW
	X = o
	Y = W
D:
	aY = aV + 1
	if aY < an {
		aV = aY
		U = U + 4
		aW = an
		V = V + 1
		o = X
		W = Y
		goto B
	}
	p = X
	Z = Y
E:
	c = l0 + 32
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	au = bv + (Z + f*10)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(aa) < uint32(au) {
		goto F
	}
G:
	if y != 0 {
		goto c
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)))
	a0 = base.I64_extend_i32_s(Z)
	cd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if a0+cd <= aZ {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bC = Fn19861(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	if bC == 0 {
		goto H
	}
I:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(bF)+44)) = 7
	goto a
q:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aR = I
	z = bf
	goto t
b:
	return
r:
	ak = 64
	goto s
y:
	bm = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if bm != 0 {
		goto g
	}
	bn = Fn19861(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if bn == 0 {
		goto J
	}
K:
	if al <= 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = 7
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto a
L:
	ar = base.I32_wrap_i64(aT)
	if ar != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	aU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + base.I32_wrap_i64(aU)*24
	am = aU
	goto z
J:
	aT = al * 28
	A = Fn19863(m, aT)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if A != 0 {
		goto L
	}
	goto K
M:
	base.MemoryFill(m, A, int32(0), ar)
	goto N
A:
	p = e
	Z = e
	goto E
C:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bq+o<<2))) = V
	br = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g = br + o*24
	as = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	at = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = at
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aX
	bs = Fn21091(m, as, at, g+8, g+16)
	a = m.M
	if bs != 0 {
		goto O
	}
P:
	bu = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	an = cc
	X = o + 1
	Y = bu + W
	goto D
O:
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(bt)
	goto P
h:
	*(*int32)(unsafe.Add(a, uint32(bw)+44)) = 7
	goto a
F:
	if aa != 0 {
		goto Q
	}
	av = 64
R:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = base.I64_extend_i32_s(av)
S:
	if uint64(s) < uint64(base.I64_extend_i32_u(au)) {
		s = s << 1
		goto S
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	by = Fn19861(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if by != 0 {
		goto h
	}
	aw = Fn19865(m, bx, s)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if aw == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aw
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(s)
	goto G
Q:
	av = aa
	goto R
c:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ay
	if p <= ay {
		goto i
	}
j:
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	C = 0
	a2 = 9223372036854775807
	if p != 1 {
		goto T
	}
	l = a2
	ae = C
	af = C
U:
	aC = az + ae*24
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+13)))
	if bK != 0 {
		d = l
		F = af
		goto k
	}
	N = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	bL = base.B2i32(N < l)
	if N < l {
		goto V
	}
	a5 = l
W:
	if N < l {
		goto X
	}
	aD = af
Y:
	d = a5
	F = aD
k:
	if d == 9223372036854775807 {
		goto i
	}
	aE = v + 8
	ao = *(*int64)(unsafe.Add(a, uint32(aE)))
	if ao <= d {
		goto Z
	}
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q = bZ + F*24
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b2 = Fn21091(m, b0, b1, q+8, q+16)
	a = m.M
	if b2 != 0 {
		goto ab
	}
ac:
	if y != 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aL = 24
	*(*int64)(unsafe.Add(a, uint32(aK+b4*aL)+8)) = d
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aM = aK + b5*aL
	*(*int64)(unsafe.Add(a, uint32(aM))) = h
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+F<<2)))
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = b7
	ce = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ce + 1
	goto j
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(b))) = a1 << 1
	goto c
H:
	a1 = aZ + a0
	ax = Fn19865(m, bB, a1*48)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	if ax != 0 {
		goto ad
	}
	goto I
i:
	cf = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	goto a
T:
	i = az + 40
	j = a2
	D = C
	ab = C
ae:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(i-27))))
	if bG == 0 {
		goto af
	}
	k = j
	ac = ab
ag:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(i-3))))
	if bI == 0 {
		goto ah
	}
	L = k
	E = ac
ai:
	ad = D + 2
	if p&2147483646 != ad {
		i = i + 48
		j = L
		D = ad
		ab = E
		goto ae
	}
	if p&1 == 0 {
		d = L
		F = E
		goto k
	}
	l = L
	ae = ad
	af = E
	goto U
af:
	J = *(*int64)(unsafe.Add(a, uint32(i-24)))
	bH = base.B2i32(J < j)
	if J < j {
		goto aj
	}
	a3 = j
ak:
	if J < j {
		goto al
	}
	aA = ab
am:
	k = a3
	ac = aA
	goto ag
aj:
	a3 = J
	goto ak
al:
	aA = D
	goto am
ah:
	K = *(*int64)(unsafe.Add(a, uint32(i)))
	bJ = base.B2i32(K < k)
	if K < k {
		goto an
	}
	a4 = k
ao:
	if K < k {
		goto ap
	}
	aB = ac
aq:
	L = a4
	E = aB
	goto ai
an:
	a4 = K
	goto ao
ap:
	aB = D + 1
	goto aq
V:
	a5 = N
	goto W
X:
	aD = ae
	goto Y
Z:
	a6 = 9223372032559808512
	a7 = d & a6
	if a7 == ao&a6 {
		goto ar
	}
	ag = 1
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aF + ag
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(aF+bN))) = uint8(ag)
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = bO + bP
	t = d >> 32
	if uint64(t) <= 127 {
		goto as
	}
	if uint64(t) <= 16383 {
		goto at
	}
	bS = Fn20280(m, G, t)
	a = m.M
	ah = bS
l:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = bT + ah
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
	aI = aH
	a8 = a7
au:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	H = bU + aI
	u = d - a8 + 2
	if uint64(u) <= 127 {
		goto av
	}
	if uint64(u) <= 16383 {
		goto aw
	}
	bX = Fn20280(m, H, u)
	a = m.M
	ai = bX
m:
	*(*int64)(unsafe.Add(a, uint32(aE))) = d
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bY + ai
	goto aa
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = bM
	a8 = ao
	goto au
as:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(t)
	ah = ag
	goto l
at:
	aG = base.I32_wrap_i64(t)
	bQ = aG & 127
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(bQ)
	bR = int32(uint32(aG)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bR)
	ah = 2
	goto l
av:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(u)
	ai = 1
	goto m
aw:
	aJ = base.I32_wrap_i64(u)
	bV = aJ & 127
	*(*uint8)(unsafe.Add(a, uint32(H)+1)) = uint8(bV)
	bW = int32(uint32(aJ)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bW)
	ai = 2
	goto m
ab:
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+13)) = uint8(b3)
	goto ac
}
func Fn22679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aV, p, aW, aX, b, q, H, f, d, I, J, r, aY, aZ, a0, a1 int32
	var a2, a3, a4, h, o, K, a5, w, a6, L, a7, a8, N, O, P, Q int32
	var a9, x, ba, R, bb, S, T, U, t, V, W, bc, y, X, bd, be int32
	var z, Y, Z, bf, bg, A, aa, bh, bi, B, ab, ac, ad, ae, i, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, g, C, D int32
	var bj, c, e, u, at, s, bk, bl, bm, bn, bo, bp, j, n, au, av int32
	var aw, ax, ay, az, aA, v, aB, E, aC, F, aD, G, aE, aF, aG, aH int32
	var k, l, bq, br, aI, aJ, aK, aL, aM, aN, bs, bt, aO, aP, bu, bv int32
	var aQ, aR, bw, bx, aS, aT, aU int32
	aV = m.G0
	p = aV - 256
	m.G0 = p
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = l2
	q = 0
	H = 9
c:
	f = q + aX
	d = q + p
	I = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b+32))))
	if (I|J)&65535 != 0 {
		o = J
		goto a
	}
	r = 0
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b+48))))
	if aY != 0 {
		o = r
		goto a
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b - -64))))
	if aZ != 0 {
		o = r
		goto a
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b+80))))
	if a0 != 0 {
		o = r
		goto a
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b+96))))
	if a1 != 0 {
		o = r
		goto a
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b+112))))
	if a2 != 0 {
		o = r
		goto a
	}
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	h = a3 * a4 << 2
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d+192))) = h
	*(*int32)(unsafe.Add(a, uint32(d+160))) = h
	*(*int32)(unsafe.Add(a, uint32(d+128))) = h
	*(*int32)(unsafe.Add(a, uint32(d+96))) = h
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = h
	*(*int32)(unsafe.Add(a, uint32(d+32))) = h
	ap = h
	aq = 224
d:
	*(*int32)(unsafe.Add(a, uint32(p+(aq+q)))) = ap
	ar = 1
	as = H - ar
	if uint32(ar) < uint32(as) {
		b = b + 2
		q = q + 4
		H = as
		goto c
	}
	g = aW + 128
	C = l3
	D = 0
e:
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	c = bj + l4
	e = D + p
	u = *(*int32)(unsafe.Add(a, uint32(e+4)))
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if u|at != 0 {
		n = at
		goto b
	}
	s = 0
	bk = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bk != 0 {
		n = s
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if bl != 0 {
		n = s
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if bm != 0 {
		n = s
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if bn != 0 {
		n = s
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if bo != 0 {
		n = s
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(bp+16)>>5)&1023))))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	aS = j
	aT = 7
f:
	*(*uint8)(unsafe.Add(a, uint32(c+aT))) = uint8(aS)
	aU = D + 32
	if aU != 256 {
		C = C + 4
		D = aU
		goto e
	}
	m.G0 = p + 256
	return
a:
	K = 128
	a5 = *(*int32)(unsafe.Add(a, uint32(f+K)))
	w = -64
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(b-w))))
	L = a5 * a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	N = a7 * a8
	O = 13
	P = (L + N) << (uint(O) % 32)
	Q = 192
	a9 = *(*int32)(unsafe.Add(a, uint32(f+Q)))
	x = 96
	ba = int32(*(*int16)(unsafe.Add(a, uint32(b+x))))
	R = a9 * ba
	bb = *(*int32)(unsafe.Add(a, uint32(f-w)))
	S = bb * base.I32_extend16_s(o)
	T = (R + S) * 4433
	U = T + S*6270
	t = 1024
	V = P + U + t
	W = 32
	bc = *(*int32)(unsafe.Add(a, uint32(f+W)))
	y = bc * I
	X = 224
	bd = *(*int32)(unsafe.Add(a, uint32(f+X)))
	be = int32(*(*int16)(unsafe.Add(a, uint32(b+112))))
	z = bd * be
	Y = (y + z) * -7373
	Z = 160
	bf = *(*int32)(unsafe.Add(a, uint32(f+Z)))
	bg = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
	A = bf * bg
	aa = y + A
	bh = *(*int32)(unsafe.Add(a, uint32(f+x)))
	bi = int32(*(*int16)(unsafe.Add(a, uint32(b+48))))
	B = bh * bi
	ab = B + z
	ac = (aa + ab) * 9633
	ad = ac + aa*-3196
	ae = Y + y*12299 + ad
	i = 11
	*(*int32)(unsafe.Add(a, uint32(d))) = (V + ae) >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(d+X))) = (V - ae) >> (uint(i) % 32)
	af = (N - L) << (uint(O) % 32)
	ag = T + R*-15137
	ah = af + ag + t
	ai = (B + A) * -20995
	aj = ac + ab*-16069
	ak = ai + B*25172 + aj
	*(*int32)(unsafe.Add(a, uint32(d+Q))) = (ah - ak) >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(d+W))) = (ah + ak) >> (uint(i) % 32)
	al = af - ag + t
	am = ai + A*16819 + ad
	*(*int32)(unsafe.Add(a, uint32(d+Z))) = (al - am) >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(d-w))) = (am + al) >> (uint(i) % 32)
	an = P - U + t
	ao = Y + z*2446 + aj
	*(*int32)(unsafe.Add(a, uint32(d+x))) = (an + ao) >> (uint(i) % 32)
	ap = (an - ao) >> (uint(i) % 32)
	aq = K
	goto d
b:
	au = *(*int32)(unsafe.Add(a, uint32(e+16)))
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = 13
	ax = (au + av) << (uint(aw) % 32)
	ay = *(*int32)(unsafe.Add(a, uint32(e+24)))
	az = (ay + n) * 4433
	aA = az + n*6270
	v = 131072
	aB = ax + aA + v
	E = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aC = (E + u) * -7373
	F = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aD = F + E
	G = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aE = G + u
	aF = (aD + aE) * 9633
	aG = aF + aE*-3196
	aH = aC + u*12299 + aG
	k = 18
	l = 1023
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aB+aH)>>(uint(k)%32))&l))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aB-aH)>>(uint(k)%32))&l))))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(br)
	aI = (av - au) << (uint(aw) % 32)
	aJ = az + ay*-15137
	aK = aI + aJ + v
	aL = (G + F) * -20995
	aM = aF + aD*-16069
	aN = aL + F*25172 + aM
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aK+aN)>>(uint(k)%32))&l))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aK-aN)>>(uint(k)%32))&l))))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bt)
	aO = aI - aJ + v
	aP = aL + G*16819 + aG
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aO+aP)>>(uint(k)%32))&l))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bu)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aO-aP)>>(uint(k)%32))&l))))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bv)
	aQ = ax - aA + v
	aR = aC + E*2446 + aM
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aQ+aR)>>(uint(k)%32))&l))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bw)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aQ-aR)>>(uint(k)%32))&l))))
	aS = bx
	aT = 4
	goto f
}
func Fn22700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aV, o, aW, aX, aY, aZ, H, j, c, a0, h, p, d, k, I, a1 int32
	var x, a2, J, K, L, y, a3, q, a4, z, N, O, a5, a6, P, a7 int32
	var a8, r, Q, R, a9, ba, A, S, bb, bc, s, T, bd, be, l, U int32
	var bf, bg, t, V, B, W, X, e, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, i, C, bh, f, D int32
	var ar, as, u, v, at, n, E, au, av, aw, F, ax, G, ay, bi, w int32
	var b, bj, az, aA, aB, g, bk, bl, aC, aD, aE, aF, aG, aH, bm, bn int32
	var aI, aJ, aK, aL, aM, aN, bo, bp, aO, aP, bq, br, aQ, aR, bs, bt int32
	var aS, aT, bu, bv, aU int32
	aV = m.G0
	o = aV - 384
	m.G0 = o
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+124))
	if aY == 8 {
		aZ = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if aZ == 12 {
			H = 16
		} else {
			H = 1
		}
		j = H
	} else {
		j = 1
	}
	c = aW + 4096
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	p = 0
	for {
		d = p + o
		k = p + a0
		I = 192
		a1 = *(*int32)(unsafe.Add(a, uint32(k+I)))
		x = 96
		a2 = int32(*(*int16)(unsafe.Add(a, uint32(h+x))))
		J = a1 * (j * a2)
		K = 13
		L = J << (uint(K) % 32)
		y = -64
		a3 = *(*int32)(unsafe.Add(a, uint32(k-y)))
		q = 32
		a4 = int32(*(*int16)(unsafe.Add(a, uint32(h+q))))
		z = a3 * (j * a4)
		N = L + z*11190
		O = 128
		a5 = *(*int32)(unsafe.Add(a, uint32(k+O)))
		a6 = int32(*(*int16)(unsafe.Add(a, uint32(h-y))))
		P = a5 * (j * 10033 * a6)
		a7 = *(*int32)(unsafe.Add(a, uint32(k)))
		a8 = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		r = a7*(j<<13*a8) | 2048
		Q = P + r
		R = N + Q
		a9 = *(*int32)(unsafe.Add(a, uint32(k+x)))
		ba = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		A = a9 * (j * ba)
		S = A * 10703
		bb = *(*int32)(unsafe.Add(a, uint32(k+q)))
		bc = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		s = bb * (j * bc)
		T = 224
		bd = *(*int32)(unsafe.Add(a, uint32(k+T)))
		be = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		l = bd * (j * be)
		U = 160
		bf = *(*int32)(unsafe.Add(a, uint32(k+U)))
		bg = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		t = bf * (j * bg)
		V = t + s
		B = (l + V) * 7053
		W = B + V*2139
		X = S + s*2295 + W
		e = 12
		*(*int32)(unsafe.Add(a, uint32(d+352))) = (R - X) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d))) = (R + X) >> (uint(e) % 32)
		Y = (z - J) << (uint(K) % 32)
		Z = Y + r
		aa = s - l
		ab = A - t
		ac = (aa + ab) * 4433
		ad = ac + aa*6270
		*(*int32)(unsafe.Add(a, uint32(d+320))) = (Z - ad) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+q))) = (Z + ad) >> (uint(e) % 32)
		ae = A * -4433
		af = (t + l) * -8565
		ag = ae + t*-12112 + af + W
		ah = z*2998 - L
		ai = r - P
		aj = ah + ai
		*(*int32)(unsafe.Add(a, uint32(d-y))) = (ag + aj) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+288))) = (aj - ag) >> (uint(e) % 32)
		ak = l*12998 - S + B + af
		al = ai - ah
		*(*int32)(unsafe.Add(a, uint32(d+x))) = (ak + al) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+256))) = (al - ak) >> (uint(e) % 32)
		am = ac + ab*-15137
		an = r - Y
		*(*int32)(unsafe.Add(a, uint32(d+O))) = (am + an) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+T))) = (an - am) >> (uint(e) % 32)
		ao = ae + s*-5540 + l*-16244 + B
		ap = Q - N
		*(*int32)(unsafe.Add(a, uint32(d+U))) = (ao + ap) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+I))) = (ap - ao) >> (uint(e) % 32)
		aq = p + 4
		if aq != q {
			h = h + 2
			p = aq
			continue
		}
		break
		break
	}
	i = o
	C = 0
	for {
		bh = *(*int32)(unsafe.Add(a, uint32(l3+C)))
		f = bh + l4<<1
		D = *(*int32)(unsafe.Add(a, uint32(i+12)))
		ar = D * 10703
		as = 4
		u = *(*int32)(unsafe.Add(a, uint32(i+as)))
		v = *(*int32)(unsafe.Add(a, uint32(i+20)))
		at = v + u
		n = *(*int32)(unsafe.Add(a, uint32(i+28)))
		E = (at + n) * 7053
		au = E + at*2139
		av = ar + u*2295 + au
		aw = *(*int32)(unsafe.Add(a, uint32(i+24)))
		F = 13
		ax = aw << (uint(F) % 32)
		G = *(*int32)(unsafe.Add(a, uint32(i+8)))
		ay = ax + G*11190
		bi = *(*int32)(unsafe.Add(a, uint32(i)))
		w = bi<<(uint(F)%32) + 65536
		b = 16
		bj = *(*int32)(unsafe.Add(a, uint32(i+b)))
		az = bj * 10033
		aA = w + az
		aB = ay + aA
		g = 32766
		bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(av+aB)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bk)
		bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aB-av)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+22)) = uint16(bl)
		aC = u - n
		aD = D - v
		aE = (aC + aD) * 4433
		aF = aE + aC*6270
		aG = (G - aw) << (uint(F) % 32)
		aH = aG + w
		bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aF+aH)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(bm)
		bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aH-aF)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(bn)
		aI = D * -4433
		aJ = (n + v) * -8565
		aK = aI + v*-12112 + aJ + au
		aL = G*2998 - ax
		aM = w - az
		aN = aL + aM
		bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aK+aN)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bo)
		bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aN-aK)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(bp)
		aO = n*12998 - ar + E + aJ
		aP = aM - aL
		bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aO+aP)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(bq)
		br = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aP-aO)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(br)
		aQ = aE + aD*-15137
		aR = w - aG
		bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aQ+aR)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(bs)
		bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aR-aQ)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(bt)
		aS = aI + u*-5540 + n*-16244 + E
		aT = aA - ay
		bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aS+aT)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(bu)
		bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aT-aS)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(bv)
		aU = C + as
		if aU != 48 {
			i = i + 32
			C = aU
			continue
		}
		break
		break
	}
	m.G0 = o + 384
	return
}
func Fn24310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, du, b, dv, dw, dx, dy, dz, dA, P, dB, dC, e, f, dD, Q int32
	var dE, A, aK, aL, R, dF, dG, dH, dI, g, dJ, aM, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, aN, dX, dY, dZ, d0, d1, d2 int32
	var S, d3, d4, aO, d5, T, d6, d7, aP, d8, c, U, d9, ea, eb, aQ int32
	var aR, aS, aT, ec, aU, aV, aW, aX, V, ed, aY, W, aZ, ee, ef, eg int32
	var eh, a0, ei, ej, ek, a1, B, el, em, en, a2, a3, a4, a5, X, Y int32
	var k, C, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, Z, bg, bh, bi int32
	var aa, ab, l, D, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, ac, bt int32
	var bu, bv, ad, ae, n, E, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var af, bG, bH, bI, ag, ah, o, F, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, ai, bT, bU, bV, aj, ak, p, G, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, al, b6, b7, b8, am, an, q, H, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, ao, cj, ck, cl, ap, aq, r, I, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, ar, cw, cx, cy, as, at, s, J int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, au, cJ, cK, cL, av, aw int32
	var t, K, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, ax, cW, cX, cY int32
	var ay, az, u, L, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, aA, c9 int32
	var da, db, aB, aC, v, N, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var aD, d, eo, ep, eq, er, es, dm, et, eu, dn, h, aE, O, aF, aG int32
	var ev, ew, ex, ey, ez, eA, eB, eC, do, w, aH, aI, eD, eE, eF, eG int32
	var eH, aJ, x, eI, eJ, eK, eL, eM, dp, j, eN, eO, eP, eQ, dq, dr int32
	var ds, dt, i, eR, eS, eT, y int32
	_, _, _, _, _, _ = dG, dM, dO, dS, d1, eP
	z = 0
	du = m.G0
	b = du - 1904
	m.G0 = b
	dv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z < dv {
		y = z
		goto e
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dw == 0 {
		goto B
	}
	dx = *(*int32)(unsafe.Add(a, _consts[61]))
	if dx == 0 {
		goto i
	}
	dy = *(*int32)(unsafe.Add(a, _consts[61]))
	if dy == 2 {
		goto j
	}
	dz = Fn26496(m, 25704208)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz == 0 {
		goto j
	}
	P = Fn25405(m, 192)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if P != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, _consts[62])) = P
	Fn24923(m, 28, 16643)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	Fn26497(m, 25704208)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
j:
	dW = *(*int32)(unsafe.Add(a, _consts[62]))
	if dW == 0 {
		goto i
	}
	aN = Fn25525(m, b+880)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, _consts[62]))
	dZ = Fn25919(m, dY, l0, -1, aN, l1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = Fn25523(m, aN)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	c = dZ
k:
	U = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U < d9 {
		y = U
		goto e
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch ea {
	case 0:
		aS = 9355702
		goto l
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 1904
	return y
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	y = z
	goto e
i:
	S = Fn24935(m, l0, l1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d4 <= 0 {
		goto G
	}
H:
	T = 0
	if S == T {
		c = T
		goto k
	}
	aP = T
I:
	Fn25951(m, S)
	a = m.M
	d8 = m.ExcPending
	if d8 == 0 {
		c = aP
		goto k
	}
a:
	return 0
C:
	dC = m.G0
	e = dC - 80
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 23931720
	f = e + 16
	dD = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(dD)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307284
	Q = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if Q == 0 {
		goto J
	}
	A = Fn26892(m, Q)
	a = m.M
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if A <= 1023 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	aL = aK | -32
L:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A + 1
M:
	R = Fn25917(m, P, f)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = Fn26647(m, f)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(R))) = 23931388
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	g = Fn25405(m, 136)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if g != 0 {
		goto N
	}
O:
	dQ = *(*int32)(unsafe.Add(a, uint32(R)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+36))
	dS = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, R, g, e+8)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	m.G0 = e + 80
	goto D
J:
	dE = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(dE)
	goto M
K:
	aL = aK&31 | A<<5
	goto L
N:
	aM = Fn26638(m, e+16, 8710446, -1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = 0
	dL = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(dL)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(g))) = 24041212
	*(*int32)(unsafe.Add(a, uint32(g))) = 24041648
	dM = Fn26640(m, g+72, aM)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = Fn26647(m, aM)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 23931300
	goto O
P:
	d6 = Fn24501(m, aO, S)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	aP = d6
	goto I
G:
	aO = Fn25405(m, 64)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if aO != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto H
d:
	if i <= 0 {
		goto Q
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	m.T0[eS].(func(*base.Module, int32))(m, c)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	y = U
	goto e
m:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch ec {
	case 0:
		W = 9355702
		goto h
	case 1:
		goto R
	case 2:
		goto S
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aT = aS
	goto m
E:
	aS = l0 + 19
	goto l
F:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	if aQ != 0 {
		goto T
	}
	aR = 9355702
U:
	aT = aR
	goto m
T:
	aR = aQ
	goto U
n:
	ee = Fn27948(m, aT, aZ)
	a = m.M
	if ee == 0 {
		goto V
	}
	eg = Fn25546(m, l0, 8399948, b+880, 1024, l1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	a0 = 1
	ei = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ei {
		goto W
	}
	if eg != 0 {
		goto o
	}
	ej = Fn25546(m, l0, 8626428, b+880, 1024, l1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a1 {
		goto X
	}
	if ej != 0 {
		goto o
	}
	if a1 == -124 {
		goto Y
	}
Z:
	B = -56
aa:
	el = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[63])))
	em = Fn25546(m, l0, el, b+880, 1024, l1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a2 {
		goto b
	}
	if a2 == -124 {
		goto b
	}
	if em != 0 {
		goto ab
	}
ac:
	dm = B + 8
	if dm != 0 {
		B = dm
		goto aa
	}
	et = Fn25546(m, l0, 8609935, b+880, 1024, l1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dn {
		goto b
	}
	if dn == -124 {
		goto b
	}
	if et != 0 {
		goto ad
	}
ae:
	eG = Fn25546(m, l0, 8426553, b+880, 1024, l1)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aJ {
		goto b
	}
	if aJ == -124 {
		goto b
	}
	if eG == 0 {
		i = aJ
		goto d
	}
	x = b + 880
	eI = Fn25414(m, x, 8874456)
	a = m.M
	if eI == 0 {
		goto af
	}
	eJ = Fn25414(m, x, 8488117)
	a = m.M
	if eJ == 0 {
		goto ag
	}
	eK = Fn25414(m, x, 8704875)
	a = m.M
	if eK == 0 {
		goto ah
	}
	eL = Fn25414(m, x, 8412147)
	a = m.M
	if eL == 0 {
		goto ai
	}
	eM = Fn25414(m, x, 8476175)
	a = m.M
	if eM != 0 {
		goto aj
	}
	dp = 4100
ak:
	j = dp
f:
	if j < 0 {
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+100))
	eP = m.T0[eO].(func(*base.Module, int32, int32, int32) int32)(m, c, j, l1)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dq <= 0 {
		i = dq
		goto d
	}
	dr = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dr
	i = dr
	goto d
h:
	aZ = W
	goto n
R:
	W = l0 + 19
	goto h
S:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if aV != 0 {
		W = aV
		goto h
	}
	aW = 9355702
	aX = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aX != 0 {
		goto al
	}
	V = aW
am:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if ed == 64 {
		goto an
	}
	aY = V
ao:
	aZ = aY
	goto n
al:
	V = aX
	goto am
an:
	aY = aW
	goto ao
V:
	ef = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = ef
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	i = a0
	goto d
o:
	dt = 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = dt
	i = dt
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	i = a0
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto Z
b:
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ds
	i = ds
	goto d
ab:
	a3 = b + 880
	if a3 == 0 {
		goto ap
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if a5 != 0 {
		goto aq
	}
	bd = a4
ar:
	if bd&255 != 0 {
		goto as
	}
	be = 0
at:
	bf = be
au:
	Z = bf
p:
	if Z == 0 {
		d = 23931632
		goto c
	}
	bg = b + 880
	if bg == 0 {
		goto av
	}
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if bi != 0 {
		goto aw
	}
	bq = bh
ax:
	if bq&255 != 0 {
		goto ay
	}
	br = 0
az:
	bs = br
aA:
	ac = bs
q:
	if ac == 0 {
		d = 23931640
		goto c
	}
	bt = b + 880
	if bt == 0 {
		goto aB
	}
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if bv != 0 {
		goto aC
	}
	bD = bu
aD:
	if bD&255 != 0 {
		goto aE
	}
	bE = 0
aF:
	bF = bE
aG:
	af = bF
r:
	if af == 0 {
		d = 23931648
		goto c
	}
	bG = b + 880
	if bG == 0 {
		goto aH
	}
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if bI != 0 {
		goto aI
	}
	bQ = bH
aJ:
	if bQ&255 != 0 {
		goto aK
	}
	bR = 0
aL:
	bS = bR
aM:
	ai = bS
s:
	if ai == 0 {
		d = 23931656
		goto c
	}
	bT = b + 880
	if bT == 0 {
		goto aN
	}
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if bV != 0 {
		goto aO
	}
	b3 = bU
aP:
	if b3&255 != 0 {
		goto aQ
	}
	b4 = 0
aR:
	b5 = b4
aS:
	al = b5
t:
	if al == 0 {
		d = 23931664
		goto c
	}
	b6 = b + 880
	if b6 == 0 {
		goto aT
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if b8 != 0 {
		goto aU
	}
	cg = b7
aV:
	if cg&255 != 0 {
		goto aW
	}
	ch = 0
aX:
	ci = ch
aY:
	ao = ci
u:
	if ao == 0 {
		d = 23931672
		goto c
	}
	cj = b + 880
	if cj == 0 {
		goto aZ
	}
	ck = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if cl != 0 {
		goto a0
	}
	ct = ck
a1:
	if ct&255 != 0 {
		goto a2
	}
	cu = 0
a3:
	cv = cu
a4:
	ar = cv
v:
	if ar == 0 {
		d = 23931680
		goto c
	}
	cw = b + 880
	if cw == 0 {
		goto a5
	}
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if cy != 0 {
		goto a6
	}
	cG = cx
a7:
	if cG&255 != 0 {
		goto a8
	}
	cH = 0
a9:
	cI = cH
ba:
	au = cI
w:
	if au == 0 {
		d = 23931688
		goto c
	}
	cJ = b + 880
	if cJ == 0 {
		goto bb
	}
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if cL != 0 {
		goto bc
	}
	cT = cK
bd:
	if cT&255 != 0 {
		goto be
	}
	cU = 0
bf:
	cV = cU
bg:
	ax = cV
x:
	if ax == 0 {
		d = 23931696
		goto c
	}
	cW = b + 880
	if cW == 0 {
		goto bh
	}
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if cY != 0 {
		goto bi
	}
	c6 = cX
bj:
	if c6&255 != 0 {
		goto bk
	}
	c7 = 0
bl:
	c8 = c7
bm:
	aA = c8
y:
	if aA == 0 {
		d = 23931704
		goto c
	}
	c9 = b + 880
	if c9 == 0 {
		goto bn
	}
	da = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if db != 0 {
		goto bo
	}
	dj = da
bp:
	if dj&255 != 0 {
		goto bq
	}
	dk = 0
br:
	dl = dk
bs:
	aD = dl
z:
	if aD != 0 {
		goto b
	}
	d = 23931712
c:
	eo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[75])))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+92))
	m.T0[er].(func(*base.Module, int32, int32, int32, int32))(m, c, eo, ep, l1)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto ac
ap:
	Z = -1
	goto p
aq:
	X = b + 881
	Y = 8400191
	k = a4
	C = a5
bt:
	if k&255 == 0 {
		goto bu
	}
	if uint32((C-65)&255) < 26 {
		goto bv
	}
	a6 = C
bw:
	a7 = 255
	if uint32((k-65)&a7) < 26 {
		goto bx
	}
	a8 = k
by:
	a9 = a6&a7 - a8&255
	if a9 != 0 {
		bf = a9
		goto au
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bc = 1
	if bb != 0 {
		X = X + bc
		Y = Y + bc
		k = ba
		C = bb
		goto bt
	}
	bd = ba
	goto ar
bu:
	Z = 1
	goto p
bv:
	a6 = C | 32
	goto bw
bx:
	a8 = k | 32
	goto by
as:
	be = -1
	goto at
av:
	ac = -1
	goto q
aw:
	aa = b + 881
	ab = 8400358
	l = bh
	D = bi
bz:
	if l&255 == 0 {
		goto bA
	}
	if uint32((D-65)&255) < 26 {
		goto bB
	}
	bj = D
bC:
	bk = 255
	if uint32((l-65)&bk) < 26 {
		goto bD
	}
	bl = l
bE:
	bm = bj&bk - bl&255
	if bm != 0 {
		bs = bm
		goto aA
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bp = 1
	if bo != 0 {
		aa = aa + bp
		ab = ab + bp
		l = bn
		D = bo
		goto bz
	}
	bq = bn
	goto ax
bA:
	ac = 1
	goto q
bB:
	bj = D | 32
	goto bC
bD:
	bl = l | 32
	goto bE
ay:
	br = -1
	goto az
aB:
	af = -1
	goto r
aC:
	ad = b + 881
	ae = 8400199
	n = bu
	E = bv
bF:
	if n&255 == 0 {
		goto bG
	}
	if uint32((E-65)&255) < 26 {
		goto bH
	}
	bw = E
bI:
	bx = 255
	if uint32((n-65)&bx) < 26 {
		goto bJ
	}
	by = n
bK:
	bz = bw&bx - by&255
	if bz != 0 {
		bF = bz
		goto aG
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bC = 1
	if bB != 0 {
		ad = ad + bC
		ae = ae + bC
		n = bA
		E = bB
		goto bF
	}
	bD = bA
	goto aD
bG:
	af = 1
	goto r
bH:
	bw = E | 32
	goto bI
bJ:
	by = n | 32
	goto bK
aE:
	bE = -1
	goto aF
aH:
	ai = -1
	goto s
aI:
	ag = b + 881
	ah = 8399938
	o = bH
	F = bI
bL:
	if o&255 == 0 {
		goto bM
	}
	if uint32((F-65)&255) < 26 {
		goto bN
	}
	bJ = F
bO:
	bK = 255
	if uint32((o-65)&bK) < 26 {
		goto bP
	}
	bL = o
bQ:
	bM = bJ&bK - bL&255
	if bM != 0 {
		bS = bM
		goto aM
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bP = 1
	if bO != 0 {
		ag = ag + bP
		ah = ah + bP
		o = bN
		F = bO
		goto bL
	}
	bQ = bN
	goto aJ
bM:
	ai = 1
	goto s
bN:
	bJ = F | 32
	goto bO
bP:
	bL = o | 32
	goto bQ
aK:
	bR = -1
	goto aL
aN:
	al = -1
	goto t
aO:
	aj = b + 881
	ak = 8718640
	p = bU
	G = bV
bR:
	if p&255 == 0 {
		goto bS
	}
	if uint32((G-65)&255) < 26 {
		goto bT
	}
	bW = G
bU:
	bX = 255
	if uint32((p-65)&bX) < 26 {
		goto bV
	}
	bY = p
bW:
	bZ = bW&bX - bY&255
	if bZ != 0 {
		b5 = bZ
		goto aS
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	b2 = 1
	if b1 != 0 {
		aj = aj + b2
		ak = ak + b2
		p = b0
		G = b1
		goto bR
	}
	b3 = b0
	goto aP
bS:
	al = 1
	goto t
bT:
	bW = G | 32
	goto bU
bV:
	bY = p | 32
	goto bW
aQ:
	b4 = -1
	goto aR
aT:
	ao = -1
	goto u
aU:
	am = b + 881
	an = 8633734
	q = b7
	H = b8
bX:
	if q&255 == 0 {
		goto bY
	}
	if uint32((H-65)&255) < 26 {
		goto bZ
	}
	b9 = H
b0:
	ca = 255
	if uint32((q-65)&ca) < 26 {
		goto b1
	}
	cb = q
b2:
	cc = b9&ca - cb&255
	if cc != 0 {
		ci = cc
		goto aY
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	cf = 1
	if ce != 0 {
		am = am + cf
		an = an + cf
		q = cd
		H = ce
		goto bX
	}
	cg = cd
	goto aV
bY:
	ao = 1
	goto u
bZ:
	b9 = H | 32
	goto b0
b1:
	cb = q | 32
	goto b2
aW:
	ch = -1
	goto aX
aZ:
	ar = -1
	goto v
a0:
	ap = b + 881
	aq = 8537794
	r = ck
	I = cl
b3:
	if r&255 == 0 {
		goto b4
	}
	if uint32((I-65)&255) < 26 {
		goto b5
	}
	cm = I
b6:
	cn = 255
	if uint32((r-65)&cn) < 26 {
		goto b7
	}
	co = r
b8:
	cp = cm&cn - co&255
	if cp != 0 {
		cv = cp
		goto a4
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cs = 1
	if cr != 0 {
		ap = ap + cs
		aq = aq + cs
		r = cq
		I = cr
		goto b3
	}
	ct = cq
	goto a1
b4:
	ar = 1
	goto v
b5:
	cm = I | 32
	goto b6
b7:
	co = r | 32
	goto b8
a2:
	cu = -1
	goto a3
a5:
	au = -1
	goto w
a6:
	as = b + 881
	at = 8904655
	s = cx
	J = cy
b9:
	if s&255 == 0 {
		goto ca
	}
	if uint32((J-65)&255) < 26 {
		goto cb
	}
	cz = J
cc:
	cA = 255
	if uint32((s-65)&cA) < 26 {
		goto cd
	}
	cB = s
ce:
	cC = cz&cA - cB&255
	if cC != 0 {
		cI = cC
		goto ba
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	cF = 1
	if cE != 0 {
		as = as + cF
		at = at + cF
		s = cD
		J = cE
		goto b9
	}
	cG = cD
	goto a7
ca:
	au = 1
	goto w
cb:
	cz = J | 32
	goto cc
cd:
	cB = s | 32
	goto ce
a8:
	cH = -1
	goto a9
bb:
	ax = -1
	goto x
bc:
	av = b + 881
	aw = 8837737
	t = cK
	K = cL
cf:
	if t&255 == 0 {
		goto cg
	}
	if uint32((K-65)&255) < 26 {
		goto ch
	}
	cM = K
ci:
	cN = 255
	if uint32((t-65)&cN) < 26 {
		goto cj
	}
	cO = t
ck:
	cP = cM&cN - cO&255
	if cP != 0 {
		cV = cP
		goto bg
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	cS = 1
	if cR != 0 {
		av = av + cS
		aw = aw + cS
		t = cQ
		K = cR
		goto cf
	}
	cT = cQ
	goto bd
cg:
	ax = 1
	goto x
ch:
	cM = K | 32
	goto ci
cj:
	cO = t | 32
	goto ck
be:
	cU = -1
	goto bf
bh:
	aA = -1
	goto y
bi:
	ay = b + 881
	az = 8595814
	u = cX
	L = cY
cl:
	if u&255 == 0 {
		goto cm
	}
	if uint32((L-65)&255) < 26 {
		goto cn
	}
	cZ = L
co:
	c0 = 255
	if uint32((u-65)&c0) < 26 {
		goto cp
	}
	c1 = u
cq:
	c2 = cZ&c0 - c1&255
	if c2 != 0 {
		c8 = c2
		goto bm
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	c5 = 1
	if c4 != 0 {
		ay = ay + c5
		az = az + c5
		u = c3
		L = c4
		goto cl
	}
	c6 = c3
	goto bj
cm:
	aA = 1
	goto y
cn:
	cZ = L | 32
	goto co
cp:
	c1 = u | 32
	goto cq
bk:
	c7 = -1
	goto bl
bn:
	aD = -1
	goto z
bo:
	aB = b + 881
	aC = 8602438
	v = da
	N = db
cr:
	if v&255 == 0 {
		goto cs
	}
	if uint32((N-65)&255) < 26 {
		goto ct
	}
	dc = N
cu:
	dd = 255
	if uint32((v-65)&dd) < 26 {
		goto cv
	}
	de = v
cw:
	df = dc&dd - de&255
	if df != 0 {
		dl = df
		goto bs
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	di = 1
	if dh != 0 {
		aB = aB + di
		aC = aC + di
		v = dg
		N = dh
		goto cr
	}
	dj = dg
	goto bp
cs:
	aD = 1
	goto z
ct:
	dc = N | 32
	goto cu
cv:
	de = v | 32
	goto cw
bq:
	dk = -1
	goto br
ad:
	h = b + 880
	aE = z
cx:
	O = 0
cy:
	aF = O + h
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aG == 0 {
		goto A
	}
	if aG == 45 {
		goto A
	}
	O = O + 1
	goto cy
cz:
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+84))
	m.T0[eE].(func(*base.Module, int32, int32, int32, int32))(m, c, b, aI, l1)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto ae
cA:
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(ev)
	if O == 4 {
		goto cB
	}
	ey = Fn25414(m, h, 8874456)
	a = m.M
	if ey == 0 {
		goto cC
	}
	ez = Fn25414(m, h, 8488117)
	a = m.M
	if ez == 0 {
		goto cD
	}
	eA = Fn25414(m, h, 8704875)
	a = m.M
	if eA == 0 {
		goto cE
	}
	eB = Fn25414(m, h, 8412147)
	a = m.M
	if eB == 0 {
		goto cF
	}
	eC = Fn25414(m, h, 8476175)
	a = m.M
	if eC != 0 {
		goto cG
	}
	do = 4100
cH:
	w = do
g:
	aH = w
cI:
	if aH < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+aE<<2))) = aH
	aI = aE + 1
	if aG != 0 {
		goto cJ
	}
	goto cz
A:
	goto cA
cB:
	ew = Fn25714(m, 4106, h)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	aH = ew
	goto cI
cC:
	w = 4096
	goto g
cD:
	w = 4097
	goto g
cE:
	w = 4098
	goto g
cF:
	w = 4099
	goto g
cG:
	do = -1
	goto cH
cJ:
	if aI == 218 {
		goto b
	}
	h = aF + 1
	aE = aI
	goto cx
af:
	j = 4096
	goto f
ag:
	j = 4097
	goto f
ah:
	j = 4098
	goto f
ai:
	j = 4099
	goto f
aj:
	dp = -1
	goto ak
Q:
	y = c
	goto e
}
func Fn24750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, aN, b, aO, e, aP, B, C, X, aQ, Y, Z, aa, ab, ac, D int32
	var p, aR, c, ad, aS, aT, E, u, aU, ae, F, G, o, aV, H, af int32
	var ag, aW, ah, aX, ai, aj, I, ak, J, al, aY, v, am, an, q, ao int32
	var K, aZ, L, ap, a0, aq, ar, N, as, a1, at, f, g, h, r, au int32
	var av, O, w, a2, d, a3, aw, ax, P, a4, ay, Q, R, s, az, a5 int32
	var aA, S, aB, x, aC, aD, t, aE, aF, aG, a6, aH, y, T, z, i int32
	var j, k, l, aI, aJ, aK, a7, aL, U, V, a8, a9, aM, A int32
	var ba, W int64
	n = 0
	aN = m.G0
	b = aN - 32
	m.G0 = b
	if l2 != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if B < 0 {
		goto m
	}
	C = B >> 5
n:
	if C <= e {
		goto o
	}
	if uint32(C) <= uint32(e) {
		goto p
	}
	X = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B&2 != 0 {
		goto q
	}
	Y = aQ
r:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(e<<(uint(X)%32)+Y))))
	if Z&65503 == 90 {
		goto s
	}
	switch Z - 43 {
	case 0:
		aa = X
		goto f
	default:
	case 2:
		goto t
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	A = n
d:
	m.G0 = b + 32
	return A
k:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aO)
	goto l
m:
	C = aP
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	A = n
	goto d
f:
	ab = -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	ac = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23988876
	D = b + 20
	p = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aR = m.G0
	c = aR - 32
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aS = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS
	ba = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(c))) = ba
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if E < ad {
		goto u
	}
	u = E >> 5
v:
	if u <= p {
		f = n
		g = ab
		h = n
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E&2 != 0 {
		goto w
	}
	ae = aU
x:
	F = p<<1 + ae
	G = p
	o = n
y:
	if uint32(G) < uint32(u) {
		goto z
	}
	H = 65535
A:
	af = H & 65535
	if af == 58 {
		goto B
	}
	ai = o << 2
	aj = c + ai
	I = *(*int32)(unsafe.Add(a, uint32(aj)))
	if I == -1 {
		goto c
	}
	ak = 48
	if 10 <= uint32((H-ak)&65535) {
		goto C
	}
	J = af - ak
D:
	if J < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = I + 1
	al = c + 16 + ai
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aY*10 + J
	v = o + base.B2i32(0 < I)
g:
	am = G + 1
	if u <= am {
		goto c
	}
	an = 2
	if v <= an {
		F = F + an
		G = am
		o = v
		goto y
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 24 <= K {
		goto F
	}
	L = K * 3600000
	ap = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a0 != 2 {
		f = q
		g = ap
		h = L
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 59 < aq {
		f = q
		g = ap
		h = L
		goto a
	}
	ar = q + 3
	N = aq*60000 + L
	as = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 != 2 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 59 < at {
		goto H
	}
	f = q + 6
	g = 2
	h = at*1000 + N
a:
	if g < 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = f + p
	r = h
J:
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if au == -1 {
		goto K
	}
	if au == -1 {
		V = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	aM = 0
L:
	A = aM
	goto d
t:
	aa = -1
	goto f
q:
	Y = l0 + 6
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e + 1
	A = n
	goto d
u:
	u = aT
	goto v
w:
	ae = l0 + 6
	goto x
z:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	H = aV
	goto A
B:
	if o == 0 {
		goto M
	}
	ah = c + o<<2
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aX != -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	v = o
	goto g
M:
	ag = 0
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW != 0 {
		v = ag
		goto g
	}
	f = 0
	g = -1
	h = ag
	goto a
C:
	J = -1
	goto D
E:
	ao = 0
	f = ao
	g = -1
	h = ao
	goto a
F:
	aZ = base.I32_div_u_s(K, int32(10))
	f = 1
	g = 0
	h = aZ * 3600000
	goto a
G:
	f = ar
	g = as
	h = N
	goto a
H:
	f = ar
	g = as
	h = N
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = p
	r = 0
	goto J
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a8
	if l2 != 0 {
		goto N
	}
O:
	aM = V * aa
	goto L
K:
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 3 < av-e {
		V = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23988876
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	O = b + 8
	w = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a2 = m.G0
	d = a2 - 32
	W = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(d))) = W
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	ax = base.I32_extend16_s(aw)
	if ax < 0 {
		goto P
	}
	P = ax >> 5
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw&2 != 0 {
		goto R
	}
	ay = a4
S:
	Q = w<<1 + ay
	R = d
	s = 0
T:
	az = s + w
	if base.B2i32(P <= az)|base.B2i32(uint32(P) <= uint32(az)) != 0 {
		x = s
		goto h
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	aA = a5 - 48
	if 10 <= uint32(aA&65535) {
		goto U
	}
	S = aA
V:
	if S < 0 {
		x = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	aB = s + 1
	if aB != 6 {
		Q = Q + 2
		R = R + 4
		s = aB
		goto T
	}
	x = 6
h:
	if 0 < x {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = w
	aK = 0
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a7 != -1 {
		U = r
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aL <= av {
		U = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	U = aK
i:
	V = U
	goto e
P:
	P = a3
	goto Q
R:
	ay = l0 + 6
	goto S
U:
	S = -1
	goto V
Z:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = z + w
	aJ = 60
	aK = ((j*aJ+k)*aJ + l) * 1000
	goto Y
W:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = 10
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = aE + aF*t
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = aE*t + aD
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	T = y*t + aF
	z = x
aa:
	i = 0
	switch z - 1 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto af
	case 5:
		goto ag
	default:
		j = i
		k = i
		l = i
	}
b:
	if 23 < j {
		goto j
	}
	if 59 < k {
		goto j
	}
	if l < 60 {
		goto Z
	}
j:
	aI = z - 1
	if 0 < aI {
		z = aI
		goto aa
	}
	goto X
ag:
	j = T
	k = aH
	l = a6 + aC*t
	goto b
af:
	j = y
	k = aG
	l = aC + aD*t
	goto b
ae:
	j = T
	k = aH
	l = i
	goto b
ad:
	j = y
	k = aG
	l = i
	goto b
ac:
	j = T
	k = i
	l = i
	goto b
ab:
	j = y
	k = i
	l = i
	goto b
N:
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a9)
	goto O
}
func Fn25674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var L, ai, bq, k, br, aj, ak, l, x, bs, al, p, bt, q, y, bu int32
	var N, O, am, z, an, bv, P, ao, bw, bx, Q, R, ap, A, by, aq int32
	var bz, bA, ar, as, bB, at, S, au, av, T, aw, ax, U, V, bC, ay int32
	var az, aA, aB, W, aC, d, e, bD, aD, bE, aE, bF, aF, bG, aG, bH int32
	var aH, bI, aI, bJ, aJ, bK, aK, aL, aM, aN, r, B, aO, s, f, X int32
	var Y, bL, bM, aP, bN, Z, C, bO, aa, t, bP, aQ, aR, c, aS, bQ int32
	var n, bR, bS, bT, bU, bV, bW, bX, D, aT, aU, aV, E, aW, ab, aX int32
	var bY, aY, h, bZ, b0, aZ, a0, F, a1, u, v, a2, b, o, w, i int32
	var b1, b2, b3, b4, b5, G, b6, a3, b7, a4, a5, ac, a6, a7, b8, ad int32
	var a8, a9, b9, ba, ca, bb, cb, H, bc, bd, be, j, cc, cd, ce, cf int32
	var cg, I, ch, bf, ci, bg, bh, ae, bi, bj, cj, af, bk, bl, ck, bm int32
	var cl, bn, cm, J, ag, K, ah, cn, co, cp, bo, cq, cr, g, cs, ct int32
	var cu, cv, bp int32
	_, _ = cs, cu
	L = l5
	if l2 == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ai < l2 {
		goto p
	}
	as = ai
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as - l2
	if l4 != 0 {
		goto r
	}
s:
	if uint32(L) <= 1 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 1 < uint32(l4) {
		T = S
		goto u
	}
	au = S
	av = S + 2
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = av
	T = au
u:
	aw = l2 & 7
	if aw == 0 {
		goto w
	}
	ax = aw
	U = T
	V = l1
x:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(bC)
	ay = 2
	az = U + ay
	aA = V + ay
	aB = ax - 1
	if aB != 0 {
		ax = aB
		U = az
		V = aA
		goto x
	}
	W = az
	aC = aA
y:
	if 7 <= uint32((l2-1)&2147483647) {
		goto z
	}
	aN = W
A:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aN
k:
	bp = 1
B:
	return bp
p:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = br - aj
	l = ak >> 1
	if l < -1 {
		goto l
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if x&16 == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = x & 2
	if al != 0 {
		goto C
	}
	p = bs
D:
	if l == -1 {
		goto E
	}
	if l < p {
		goto F
	}
	am = p
G:
	z = am
H:
	if z <= 1023 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	an = x | -32
J:
	bv = an & 65519
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(bv)
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = l2 + l
	bw = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if bx&2 != 0 {
		goto K
	}
	Q = bw << 1
L:
	if Q < ao {
		goto M
	}
	R = Q
N:
	if R <= 256 {
		goto O
	}
	ap = R
P:
	A = Fn26651(m, P, ap)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	if A == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A + ak
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A + (bq - aj)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if bA&2 != 0 {
		goto R
	}
	ar = bz
S:
	as = ar - l
	goto q
C:
	p = 29
	goto D
E:
	bt = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if al != 0 {
		goto T
	}
	q = bt
U:
	if p <= 0 {
		O = q
		goto m
	}
	y = q
V:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if bu == 0 {
		O = y
		goto m
	}
	N = y + 2
	if uint32(N) < uint32(q+p<<1) {
		y = N
		goto V
	}
	O = N
m:
	z = (O - q) >> 1
	goto H
T:
	q = k + 6
	goto U
F:
	am = l
	goto G
I:
	an = x&31 | z<<5
	goto J
K:
	Q = 58
	goto L
M:
	R = ao
	goto N
O:
	ap = 256
	goto P
c:
	return 0
Q:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	return 0
R:
	ar = 29
	goto S
W:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	B = 1
	if l2 == B {
		s = B
		f = r
		goto d
	}
	if r&64512 != 55296 {
		s = B
		f = r
		goto d
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if aO&64512 != 56320 {
		s = B
		f = r
		goto d
	}
	s = 2
	f = r<<10 + aO - 56613888
d:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = X - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Y
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if bL&64512 != 56320 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Y) <= uint32(bM) {
		goto b
	}
	aP = X - 4
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if bN&64512 != 55296 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aP
b:
	Z = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(C) <= uint32(bO) {
		E = Z
		goto e
	}
	aa = C - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aa
	t = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if t&64512 != 56320 {
		c = t
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aa) <= uint32(bP) {
		c = t
		goto f
	}
	aQ = C - 4
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if aR&64512 != 55296 {
		c = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aQ
	c = t + aR<<10 - 56613888
f:
	if c&-1024 == 55296 {
		E = Z
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+6)))
	if uint32(c) < uint32(bQ) {
		E = Z
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(aS)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(c) <= 65535 {
		goto X
	}
	if uint32(c) <= 1114111 {
		goto Y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	D = bX - 1
g:
	aT = 1
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(bR+D<<(uint(aT)%32)))))
	if 64511 < uint32(aU) {
		goto Z
	}
	aV = 0
aa:
	E = aV
e:
	if uint32(l4) < uint32(E&255) {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f) < 65536 {
		goto ab
	}
	ab = 2
ac:
	aX = ab << 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aW + aX
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aY = aW
ad:
	h = aY - 2
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(h+aX))) = uint16(bZ)
	if h != bY {
		aY = h
		goto ad
	}
	if 65535 < uint32(f) {
		goto ae
	}
	aZ = f
af:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aZ)
	a0 = 1
	if uint32(l4) <= uint32(a0) {
		goto ag
	}
ah:
	if l2 <= s {
		bp = a0
		goto B
	}
	F = s
ai:
	a1 = 1
	u = F + a1
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1+F<<(uint(a1)%32)))))
	if v&64512 != 55296 {
		b = v
		o = u
		goto h
	}
	if l2 == u {
		b = v
		o = u
		goto h
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+u<<1))))
	if a2&64512 != 56320 {
		b = v
		o = u
		goto h
	}
	b = v<<10 + a2 - 56613888
	o = F + 2
h:
	if l2 <= o {
		g = L
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 != 0 {
		goto aj
	}
	if b&-1024 == 55296 {
		K = 1
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(b) <= 65535 {
		goto ak
	}
	if uint32(b) <= 1114111 {
		goto al
	}
	cm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	J = cm - 1
i:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(cc+J<<1))))
	if uint32(ag) < 64512 {
		K = ag
		goto n
	}
	g = int32(uint32(ag) >> 1)
a:
	if uint32(b) <= 65535 {
		goto am
	}
	cu = Fn25673(m, l0, b, g&255, l6)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
o:
	if o < l2 {
		F = o
		goto ai
	}
	goto k
r:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if uint32(l4) < uint32(bB) {
		goto W
	}
	goto s
t:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = at
	av = at + l2<<1
	goto v
w:
	W = T
	aC = l1
	goto y
z:
	d = W
	e = aC
an:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bD)
	aD = 2
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(e+aD))))
	*(*uint16)(unsafe.Add(a, uint32(d+aD))) = uint16(bE)
	aE = 4
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(e+aE))))
	*(*uint16)(unsafe.Add(a, uint32(d+aE))) = uint16(bF)
	aF = 6
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(e+aF))))
	*(*uint16)(unsafe.Add(a, uint32(d+aF))) = uint16(bG)
	aG = 8
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(e+aG))))
	*(*uint16)(unsafe.Add(a, uint32(d+aG))) = uint16(bH)
	aH = 10
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(e+aH))))
	*(*uint16)(unsafe.Add(a, uint32(d+aH))) = uint16(bI)
	aI = 12
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+aI))))
	*(*uint16)(unsafe.Add(a, uint32(d+aI))) = uint16(bJ)
	aJ = 14
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(e+aJ))))
	*(*uint16)(unsafe.Add(a, uint32(d+aJ))) = uint16(bK)
	aK = 16
	aL = d + aK
	aM = e + aK
	if aM != l1+l2<<1 {
		d = aL
		e = aM
		goto an
	}
	aN = aL
	goto A
X:
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bS+int32(uint32(c)>>5)&134217726))))
	D = bT + c&63
	goto g
Y:
	bU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if !(bU <= c) {
		bW = Fn26316(m, n, c)
		a = m.M
		D = bW
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	D = bV - 2
	goto g
Z:
	aV = int32(uint32(aU) >> (uint(aT) % 32))
	goto aa
ab:
	ab = 1
	goto ac
ae:
	b0 = f&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(h+2))) = uint16(b0)
	aZ = int32(uint32(f)>>10) - 10304
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + ab<<1
	goto ah
aj:
	i = *(*int32)(unsafe.Add(a, uint32(w)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(b) <= 65535 {
		goto ao
	}
	if uint32(b) <= 1114111 {
		goto ap
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = cb - 1
j:
	bc = 1
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b1+H<<(uint(bc)%32)))))
	if 64511 < uint32(bd) {
		goto aq
	}
	be = 0
ar:
	g = be
	goto a
ao:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2+int32(uint32(b)>>5)&134217726))))
	H = b3 + b&63
	goto j
ap:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if b4 <= b {
		goto as
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+22)))
	if b6 != 0 {
		goto at
	}
	a3 = 2040
au:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(G+b>>14<<1+a3))))
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(G+int32(uint32(b)>>8)&62+b7<<1))))
	a5 = a4 & 65535
	ac = int32(uint32(b) >> 4)
	a6 = ac & 31
	if 0 <= a4 {
		goto av
	}
	ad = 1
	a8 = 2
	a9 = G + a5&32767<<(uint(ad)%32) + ac&24<<(uint(ad)%32) + int32(uint32(a6)>>(uint(a8)%32))&6
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	ba = ac & 7 << (uint(ad) % 32)
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(a9+ba)+2)))
	bb = b9<<(uint(ba+a8)%32)&196608 | ca
aw:
	H = bb + b&15
	goto j
as:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = b5 - 2
	goto j
at:
	a3 = 128
	goto au
av:
	a7 = 1
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(G+a6<<(uint(a7)%32)+a5<<(uint(a7)%32)))))
	bb = b8
	goto aw
aq:
	be = int32(uint32(bd) >> (uint(bc) % 32))
	goto ar
n:
	ah = 0
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(w)+14)))
	if uint32(K) < uint32(cn) {
		g = ah
		goto a
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(w)+22)))
	if uint32(co) <= uint32(K) {
		g = ah
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(w)+36))
	bo = cp + K&65534
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if cq&128 == 0 {
		g = ah
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bo-2))))
	g = cr
	goto a
ak:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd+int32(uint32(b)>>5)&134217726))))
	J = ce + b&63
	goto i
al:
	cf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cf <= b {
		goto ax
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(j)+22)))
	if ch != 0 {
		goto ay
	}
	bf = 2040
az:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(I+b>>14<<1+bf))))
	bg = int32(*(*int16)(unsafe.Add(a, uint32(I+int32(uint32(b)>>8)&62+ci<<1))))
	bh = bg & 65535
	ae = int32(uint32(b) >> 4)
	bi = ae & 31
	if 0 <= bg {
		goto aA
	}
	af = 1
	bk = 2
	bl = I + bh&32767<<(uint(af)%32) + ae&24<<(uint(af)%32) + int32(uint32(bi)>>(uint(bk)%32))&6
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	bm = ae & 7 << (uint(af) % 32)
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(bl+bm)+2)))
	bn = ck<<(uint(bm+bk)%32)&196608 | cl
aB:
	J = bn + b&15
	goto i
ax:
	cg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	J = cg - 2
	goto i
ay:
	bf = 128
	goto az
aA:
	bj = 1
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(I+bi<<(uint(bj)%32)+bh<<(uint(bj)%32)))))
	bn = cj
	goto aB
am:
	cs = Fn25675(m, l0, b, g&255, l6)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
	goto o
	goto o
}
func Fn26150(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, bc, d, D, t, c, P, p, aj, bd, be, bf, bg, bh, Q, R int32
	var S, E, j, k, e, q, f, bi, g, o, ak, bj, bk, al, bl, am int32
	var bm, bn, an, ao, bo, ap, bp, bq, u, T, aq, br, b, bs, U, ar int32
	var as, at, au, bt, av, v, aw, V, ax, W, n, ay, X, Y, F, az int32
	var G, w, aA, bu, aB, bv, bw, aC, bx, H, by, aD, bz, bA, aE, bB int32
	var bC, bD, bE, bF, aF, bG, aG, bH, Z, I, aa, aH, aI, aJ, ab, bI int32
	var bJ, aK, bK, bL, aL, bM, bN, bO, aM, aN, bP, ac, aO, aP, aQ, x int32
	var bQ, r, aR, aS, bR, ad, bS, aT, bT, aU, aV, aW, aX, bU, ae, aY int32
	var aZ, y, z, A, bV, bW, bX, bY, bZ, a0, i, l, h, s, a1, b0 int32
	var a2, b1, b2, af, ag, b3, a3, a4, b4, a5, J, b5, a6, ah, a7, a8 int32
	var b6, b7, b8, b9, ai, a9, ba, bb, B, K, L, N, O int32
	C = 0
	bc = m.G0
	d = bc - 16
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(t)+8))
	P = c + 48
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bd != 0 {
		goto v
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(t)+36)))
	if be != 1 {
		goto h
	}
	if uint32(p) <= uint32(D) {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bf) <= uint32(aj) {
		goto h
	}
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+36)) = uint8(bg)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t)+37)))
	Q = bh
	R = C
	S = 2
l:
	E = S
	j = D
	k = Q
	e = aj
	q = R
	f = t
i:
	switch E {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aR = r - 33
	if 93 < uint32((k+223)&254) {
		goto m
	}
	if 93 < uint32(aR&255) {
		goto m
	}
	aS = j + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aS
	bR = int32(*(*int8)(unsafe.Add(a, uint32(c)+52)))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(P+bR))))
	if 32 <= ad {
		goto y
	}
	aT = 2
	bT = *(*int32)(unsafe.Add(a, uint32(c+ad<<(uint(aT)%32))))
	aU = k
	aV = bT
	aW = aT
	aX = r
z:
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(aU)
	bU = Fn26288(m, aV, d+13, aW)
	a = m.M
	y = bU
	z = aS
	A = k<<8 | r
j:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(c)+52)))
	if bV < 2 {
		i = y
		l = z
		h = A
		s = q
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(bW)
	i = y
	l = z
	h = A
	s = q
d:
	if uint32(i) <= 65533 {
		goto A
	}
	if 65536 <= uint32(i) {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 256 <= uint32(h) {
		goto C
	}
	a9 = 1
	ba = h
D:
	*(*uint8)(unsafe.Add(a, uint32(ai)+37)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(ai)+36)) = uint8(a9)
	if i == 65534 {
		goto E
	}
	bb = 12
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	B = l
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
n:
	m.G0 = d + 16
	return
v:
	Q = C
	R = D
	S = 1
	goto l
h:
	Q = C
	R = C
	S = 0
	goto l
f:
	E = 0
	j = K
	k = L
	e = N
	q = O
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	B = j
	goto e
H:
	if aP < 0 {
		goto I
	}
	a0 = o
J:
	i = a0
	l = x
	h = o
	s = g
	goto d
K:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(bX)+37)) = uint8(aP)
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(bY)+36)) = uint8(bZ)
	B = x
	goto e
L:
	aP = base.I32_extend8_s(o)
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(aQ)
	x = g + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if bQ == aQ {
		goto H
	}
	if uint32(p) <= uint32(x) {
		goto K
	}
	E = 2
	j = x
	k = o
	q = g
	goto i
M:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = ac
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(ac)
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(ac)
	aO = g + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aO
	i = o
	l = aO
	h = o
	s = g
	goto d
x:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	u = d + 8
	T = 0
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(p) <= uint32(aq) {
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	b = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	U = aq
	ar = bs
N:
	as = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = U + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	au = int32(*(*int8)(unsafe.Add(a, uint32(f)+36)))
	bt = au + as
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(au+(f+37)))) = uint8(at)
	av = int32(*(*int8)(unsafe.Add(a, uint32(at)+uint32(_consts[78]))))
	if av == 0 {
		goto O
	}
	v = ar<<5 + av
	aw = 0
	V = 74
	ax = aw
	W = aw
P:
	n = (V + W) >> 1
	if n == ax {
		G = T
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[79])))
	if ay <= v {
		goto Q
	}
	X = n
	Y = W
R:
	if X != Y {
		V = X
		ax = n
		W = Y
		goto P
	}
	G = T
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
S:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(f)+36)))
	if Z < 2 {
		goto c
	}
	I = base.I32_extend8_s(Z - br)
	aa = base.I32_extend8_s(Z - 1)
	if aa <= I {
		goto T
	}
	aH = I - aa
	*(*uint8)(unsafe.Add(a, uint32(f)+254)) = uint8(aH)
	aI = 0
	aJ = aI - base.I32_extend8_s(aH)
	if aJ == aI {
		ab = I
		goto o
	}
	base.MemoryCopy(m, f+222, f+38, aJ)
	ab = I
o:
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ - ab
c:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bK != 0 {
		goto p
	}
	if aK <= 0 {
		goto U
	}
V:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aN = bO
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(bP)
	goto n
w:
	if uint32(p) <= uint32(j) {
		B = j
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = j
X:
	if uint32(bi) <= uint32(e) {
		goto G
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch o - 10 {
	case 0, 3:
		goto M
	default:
		goto L
	case 4:
		goto Y
	case 5:
		goto Z
	case 17:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = 1
	k = o
	q = g
	f = bp
	goto i
aa:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(bo)
	ap = g + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	i = 65535
	l = ap
	h = 14
	s = g
	goto d
ab:
	B = p
	goto e
q:
	ao = g + 1
	if ao != p {
		g = ao
		goto X
	}
	goto ab
Y:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if bn == 0 {
		goto aa
	}
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(an)
	goto q
Z:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(ak)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if bj == ak {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(bk)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = 15
	*(*uint8)(unsafe.Add(a, uint32(al)+37)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(al)+256)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + am
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(bm)+36)) = uint8(am)
	goto n
r:
	switch int32(1) {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[80]))))
	aA = base.I32_extend8_s(w)
	switch w - 1 {
	case 0, 1:
		goto ae
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto af
	case 15:
		goto ag
	default:
	}
	if w == 255 {
		goto b
	}
af:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aF = 1
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<(uint(aF)%32))+uint32(_consts[81]))))
	if int32(uint32(bG)>>(uint(aA)%32))&aF == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(w)
a:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG <= 0 {
		goto ah
	}
	switch aG - 18 {
	case 0:
		goto S
	case 1:
		goto s
	default:
		goto c
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto r
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	if F == 0 {
		goto c
	}
	if F == 255 {
		goto g
	}
	goto r
ak:
	G = v
	goto k
O:
	G = T
	goto k
al:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[82]))))
	if uint32(F-1) < 2 {
		goto ai
	}
	if F != 255 {
		goto am
	}
	goto ak
Q:
	if v <= ay {
		goto al
	}
	X = V
	Y = n
	goto R
am:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(p) <= uint32(az) {
		goto aj
	}
	U = az
	ar = v
	goto N
s:
	*(*int32)(unsafe.Add(a, uint32(f)+256)) = 0
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 19
	goto s
ac:
	if n != 48 {
		goto b
	}
	goto a
ad:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[83]))))
	switch H - 1 {
	case 0, 32:
		goto t
	case 1:
		goto an
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31:
		goto ao
	case 15:
		goto ap
	case 16:
		goto aq
	case 33:
		goto ar
	default:
	}
	if H == 255 {
		goto b
	}
ao:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bE == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+51)) = uint8(H)
	goto a
ae:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aC = 1
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<(uint(aC)%32))+uint32(_consts[81]))))
	if int32(uint32(bx)>>(uint(aA)%32))&aC == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(w)
	goto a
ag:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if bu == 0 {
		goto g
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(b)+52)))
	if aB <= 1 {
		goto as
	}
at:
	bv = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(bv)
	goto a
as:
	*(*uint8)(unsafe.Add(a, uint32(b)+53)) = uint8(aB)
	goto at
ar:
	bD = 34
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(bD)
	goto a
t:
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(H)
	goto a
an:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bC == 0 {
		goto b
	}
	goto t
aq:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	if bA == 0 {
		goto g
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(b)+52)))
	if aE <= 1 {
		goto au
	}
av:
	bB = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(bB)
	goto a
ap:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if by == 0 {
		goto g
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(b)+52)))
	if aD <= 1 {
		goto aw
	}
ax:
	bz = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(bz)
	goto a
aw:
	*(*uint8)(unsafe.Add(a, uint32(b)+53)) = uint8(aD)
	goto ax
au:
	*(*uint8)(unsafe.Add(a, uint32(b)+53)) = uint8(aE)
	goto av
ah:
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bH)
	goto c
T:
	ab = aa
	goto o
p:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK <= 0 {
		K = aM
		L = k
		N = e
		O = q
		goto f
	}
	aN = aM
	goto W
U:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if bL == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+256)) = 2
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bN = bq + (bM - q)
	*(*uint8)(unsafe.Add(a, uint32(aL)+36)) = uint8(bN)
	goto V
m:
	ae = 65535
	if uint32(aR&255) < 94 {
		y = ae
		z = j
		A = k
		goto j
	}
	if int32(1)<<(uint(r)%32)&134266880 != 0 {
		goto ay
	}
	aY = 0
az:
	if aY != 0 {
		y = ae
		z = j
		A = k
		goto j
	}
	aZ = j + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ
	y = ae
	z = aZ
	A = k<<8 | r | 65536
	goto j
y:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(r)
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = ad + 96
	aV = bS
	aW = 3
	aX = k
	goto z
ay:
	aY = base.B2i32(uint32(r) <= 31)
	goto az
I:
	a0 = 65535
	goto J
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a1 != 0 {
		goto aA
	}
aB:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(i)
	K = l
	L = h
	N = e + 2
	O = s
	goto f
aA:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(h) < 256 {
		goto aC
	}
	a2 = -2
aD:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(a1+(e-b0)<<1))) = a2 + l - b1
	goto aB
aC:
	a2 = -1
	goto aD
B:
	b2 = int32(uint32(i+67043328)>>10) - 10240
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(b2)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if af == 0 {
		goto aE
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(h) < 256 {
		goto aF
	}
	a4 = -2
aG:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a5 = a4 + l - b4
	*(*int32)(unsafe.Add(a, uint32(af+(e-a3)<<1))) = a5
	J = e + 2
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(J) < uint32(b5) {
		goto aH
	}
	a6 = J
aI:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(ah)+65)))
	a8 = 1
	b6 = a7 + a8
	*(*uint8)(unsafe.Add(a, uint32(ah)+65)) = uint8(b6)
	b7 = i&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(ah+a7<<(uint(a8)%32)+116))) = uint16(b7)
	K = l
	L = h
	N = a6
	O = s
	goto f
u:
	K = l
	L = h
	N = e + 4
	O = s
	goto f
aH:
	b9 = i&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(b9)
	*(*int32)(unsafe.Add(a, uint32(af+(J-a3)<<1))) = a5
	goto u
aJ:
	b8 = i&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(b8)
	goto u
aE:
	ag = e + 2
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ag) < uint32(b3) {
		goto aJ
	}
	a6 = ag
	goto aI
aF:
	a4 = -1
	goto aG
C:
	*(*uint8)(unsafe.Add(a, uint32(ai)+38)) = uint8(h)
	a9 = 2
	ba = int32(uint32(h) >> 8)
	goto D
E:
	bb = 10
	goto F
}
func Fn26512(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, cy, o, cz, cA, cB, p, aZ, a0, cC, a1, a2, cD, i, cE, a3 int32
	var a4, j, b, a5, cF, a6, ab, ac, a7, cG, a8, a9, ba, bb, cH, bc int32
	var bd, be, ad, bf, bg, bh, ae, af, bi, cI, bj, bk, bl, E, ag, bm int32
	var ah, bn, F, ai, aj, bo, bp, ak, al, bq, cJ, br, bs, bt, G, am int32
	var an, bu, bv, bw, bx, by, ao, bz, H, cK, bA, bB, c, ap, aq, bC int32
	var bD, ar, as, bE, cL, bF, bG, bH, at, I, bI, cM, q, d, cN, J int32
	var cO, bJ, bK, K, k, bL, L, au, cP, cQ, cR, bM, av, r, aw, e int32
	var f, ax, N, s, bN, ay, az, t, bO, bP, bQ, bR, aA, aB, aC, O int32
	var aD, aE, P, Q, bS, bT, R, u, aF, bU, v, w, aG, g, bV, cS int32
	var bW, bX, cT, bY, cU, S, l, aH, bZ, cV, b0, aI, b1, b2, b3, aJ int32
	var aK, b4, cW, b5, aL, b6, b7, aM, aN, b8, cX, b9, ca, cb, x, y int32
	var T, U, V, cY, W, aO, cc, z, A, aP, h, cd, cZ, ce, cf, c0 int32
	var cg, c1, X, n, aQ, ch, c2, ci, aR, cj, ck, cl, aS, aT, cm, c3 int32
	var cn, aU, co, cp, aV, aW, cq, c4, cr, cs, ct, B, C, Y, Z, cu int32
	var D, cv, cw, cx, c5, aX, aY int32
	aa = 0
	cy = m.G0
	o = cy - 176
	m.G0 = o
	cz = *(*int32)(unsafe.Add(a, _consts[84]))
	if cz != 0 {
		aX = 1
		aY = o
		goto d
	}
	cA = Fn26499(m, l0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto c
	}
	if cA == 0 {
		aX = 0
		aY = o
		goto d
	}
	p = -18
n:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[85]))))
	a0 = int32(uint32(aZ)>>3) & 28
	cC = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[86]))) = int32(int64(cC) | int64(int32(1)<<(uint(aZ)%32)))
	if p != 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, _consts[87]))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = i + cE
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 != 0 {
		goto p
	}
	bB = aa
	c = o
q:
	ap = bB
	aq = aa
r:
	bC = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[88])))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if bD == 0 {
		goto s
	}
	ar = 9
	as = bD
t:
	bE = int32(uint32(as)>>3) & 28
	cL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[86])))
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[86]))) = int32(int64(cL) | int64(bF<<(uint(as)%32)))
	bG = ar + bF
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ar+bC-8))))
	if bH != 0 {
		ar = bG
		as = bH
		goto t
	}
	at = bG
u:
	if ap < at {
		goto v
	}
	I = ap
w:
	bI = aq + 1
	if bI != 33 {
		ap = I
		aq = bI
		goto r
	}
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	d = Fn25405(m, q)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto c
	}
	if d == 0 {
		goto e
	}
	if q == 0 {
		goto e
	}
	base.MemoryFill(m, d, int32(0), q)
e:
	J = *(*int32)(unsafe.Add(a, _consts[87]))
	cO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bJ = J + cO
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	if bK != 0 {
		goto x
	}
	cx = I
y:
	if d != 0 {
		goto z
	}
f:
	*(*int32)(unsafe.Add(a, _consts[84])) = cx
	aX = 1
	aY = c
d:
	m.G0 = aY + 176
	return aX
c:
	return 0
o:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[89]))))
	a2 = int32(uint32(a1)>>3) & 28
	cD = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[86]))) = int32(int64(cD) | int64(int32(1)<<(uint(a1)%32)))
	p = p + 2
	goto n
p:
	j = aa
	b = a3 + 4
	a5 = a4
A:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch cF {
	case 0:
		goto B
	case 1:
		goto C
	default:
		H = j
	}
g:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	bA = a5 - 1
	if bA != 0 {
		j = H
		b = b + cK
		a5 = bA
		goto A
	}
	bB = H
	c = o
	goto q
C:
	be = b + 12
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	bf = ad << 1
	bg = be + bf
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if bh == 0 {
		goto D
	}
	ae = bh
	af = 0
E:
	bi = int32(uint32(ae)>>3) & 28
	cI = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[86])))
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[86]))) = int32(int64(cI) | int64(bj<<(uint(ae)%32)))
	bk = af + bj
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(af+(bf+b+13)))))
	if bl != 0 {
		ae = bl
		af = bk
		goto E
	}
	E = bk
F:
	if ad != 0 {
		goto G
	}
	ao = E
H:
	if j < ao {
		goto I
	}
	bz = j
J:
	H = bz
	goto g
B:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if a6 == 0 {
		goto K
	}
	ab = 0
	ac = a6
L:
	a7 = int32(uint32(ac)>>3) & 28
	cG = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[86])))
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[86]))) = int32(int64(cG) | int64(a8<<(uint(ac)%32)))
	a9 = ab + a8
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ab+(b+13)))))
	if ba != 0 {
		ab = a9
		ac = ba
		goto L
	}
	bb = a9
M:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	bc = bb + cH
	if j < bc {
		goto N
	}
	bd = j
O:
	H = bd
	goto g
K:
	bb = 0
	goto M
N:
	bd = bc
	goto O
D:
	E = 0
	goto F
G:
	ag = bg + E + 1
	bm = E
	ah = 0
P:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(be+ah<<1))))
	if bn == 0 {
		goto Q
	}
	F = ag
	ai = bn
	aj = 0
R:
	bo = 0
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bp != 0 {
		goto S
	}
	G = bo
T:
	if aj < G {
		goto U
	}
	am = aj
V:
	an = 1
	bu = G + F + an
	if an < ai {
		F = bu
		ai = ai - an
		aj = am
		goto R
	}
	bv = bu
	bw = am
W:
	bx = bm + bw
	by = ah + 1
	if by != ad {
		ag = bv
		bm = bx
		ah = by
		goto P
	}
	ao = bx
	goto H
Q:
	bv = ag
	bw = 0
	goto W
S:
	ak = bo
	al = bp
X:
	bq = int32(uint32(al)>>3) & 28
	cJ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[86])))
	br = 1
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[86]))) = int32(int64(cJ) | int64(br<<(uint(al)%32)))
	bs = ak + br
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ak+(F+1)))))
	if bt != 0 {
		ak = bs
		al = bt
		goto X
	}
	G = bs
	goto T
U:
	am = G
	goto V
I:
	bz = ao
	goto J
s:
	at = 9
	goto u
v:
	I = at
	goto w
x:
	K = i + 18
	k = cM + i
	bL = I
	L = bJ + 2
	au = bK
Y:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	bM = 16
	av = 0
	r = av
	aw = cP + (J + cQ + cR<<(uint(bM)%32))
	e = c + 96
	f = c + bM
	ax = av
	N = av
Z:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if 12 <= uint32(ax&65535) {
		goto aa
	}
	if 191 < uint32(s&255) {
		goto ab
	}
	ay = int32(uint32(s&240) >> 4)
ac:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ay)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	az = r + ay
	t = s & 15
	if 11 < uint32(t) {
		goto ad
	}
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(t)
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(az)
	bP = 4
	aA = az + t
	aB = f + bP
	aC = t
	O = N + 2
	aD = e + bP
h:
	aE = aw + 1
	if uint32(O&65535) < 32 {
		r = aA
		aw = aE
		e = aD
		f = aB
		ax = aC
		N = O
		goto Z
	}
	P = 0
	Q = bL
ae:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+96+P))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE + bS
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+16+P))))
	if bT == 0 {
		D = Q
		goto i
	}
	R = c + 12
	u = aE + (bS + bT)
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if u == aF {
		goto af
	}
	bU = k + 1
	v = aF
	w = 0
ag:
	aG = v + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if g == 59 {
		goto ah
	}
	if uint32(q) <= uint32(g) {
		goto ai
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(K+g<<1))))
	if bX != 65534 {
		goto aj
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bY = cT | g<<8
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(K+bY<<1))))
	S = bY
	l = cU
	aH = v + 2
ak:
	if l == 65535 {
		goto al
	}
	if d != 0 {
		goto am
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	if b7 == 0 {
		goto an
	}
	aM = 0
	aN = b7
ao:
	b8 = int32(uint32(aN)>>3) & 28
	cX = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[86])))
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[86]))) = int32(int64(cX) | int64(b9<<(uint(aN)%32)))
	ca = aM + b9
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aM+(l+bU)))))
	if cb != 0 {
		aM = ca
		aN = cb
		goto ao
	}
	x = ca
a:
	y = aH
	T = x + w
j:
	if u != y {
		v = y
		w = T
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = y
	U = T
k:
	if Q < U {
		goto ap
	}
	V = Q
aq:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == cY {
		D = V
		goto i
	}
	W = c + 12
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	if u == aO {
		goto ar
	}
	cc = k + 1
	z = aO
	A = 0
as:
	aP = z + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if h == 59 {
		goto at
	}
	if uint32(q) <= uint32(h) {
		goto au
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(K+h<<1))))
	if cf != 65534 {
		goto av
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	cg = c0 | h<<8
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(K+cg<<1))))
	X = cg
	n = c1
	aQ = z + 2
aw:
	if n == 65535 {
		goto ax
	}
	if d != 0 {
		goto ay
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(k+n))))
	if cp == 0 {
		goto az
	}
	aV = 0
	aW = cp
aA:
	cq = int32(uint32(aW)>>3) & 28
	c4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[86])))
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[86]))) = int32(int64(c4) | int64(cr<<(uint(aW)%32)))
	cs = aV + cr
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aV+(n+cc)))))
	if ct != 0 {
		aV = cs
		aW = ct
		goto aA
	}
	B = cs
b:
	C = aQ
	Y = B + A
l:
	if u != C {
		z = C
		A = Y
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = C
	Z = Y
m:
	if V < Z {
		goto aB
	}
	cu = V
aC:
	D = cu
i:
	cv = P + 2
	if cv != 64 {
		P = cv
		Q = D
		goto ae
	}
	cw = 1
	if cw < au {
		bL = D
		L = L + 6
		au = au - cw
		goto Y
	}
	cx = D
	goto y
ab:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	bQ = s&63 + 12
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bQ)
	bR = 2
	aA = r + bQ
	aB = f + bR
	aC = 0
	O = N + 1
	aD = e + bR
	goto h
aa:
	bN = 4
	ay = ax<<(uint(bN)%32)&48 | int32(uint32(s&240)>>(uint(bN)%32)) + 12
	goto ac
ad:
	bO = 2
	aA = az
	aB = f + bO
	aC = t
	O = N + 1
	aD = e + bO
	goto h
af:
	*(*int32)(unsafe.Add(a, uint32(R))) = aF
	U = 0
	goto k
ah:
	*(*int32)(unsafe.Add(a, uint32(R))) = aG
	U = w
	goto k
ai:
	bV = int32(uint32(g)>>3) & 28
	cS = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[86])))
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[86]))) = int32(int64(cS) | int64(bW<<(uint(g)%32)))
	y = aG
	T = w + bW
	goto j
aj:
	S = g
	l = bX
	aH = aG
	goto ak
al:
	bZ = int32(uint32(S)>>3) & 28
	cV = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[86])))
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[86]))) = int32(int64(cV) | int64(b0<<(uint(S)%32)))
	y = aH
	T = w + b0
	goto j
am:
	aI = d + S
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	if b1 != 0 {
		x = b1
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	if b2 == 0 {
		goto aD
	}
	aJ = 0
	aK = b2
aE:
	b4 = int32(uint32(aK)>>3) & 28
	cW = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[86])))
	b5 = 1
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[86]))) = int32(int64(cW) | int64(b5<<(uint(aK)%32)))
	aL = aJ + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+(l+bU)))))
	if b6 != 0 {
		aJ = aL
		aK = b6
		goto aE
	}
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(aL)
	x = aL
	goto a
aD:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(b3)
	x = b3
	goto a
an:
	x = 0
	goto a
ap:
	V = U
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(W))) = aO
	Z = 0
	goto m
at:
	*(*int32)(unsafe.Add(a, uint32(W))) = aP
	Z = A
	goto m
au:
	cd = int32(uint32(h)>>3) & 28
	cZ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[86])))
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[86]))) = int32(int64(cZ) | int64(ce<<(uint(h)%32)))
	C = aP
	Y = A + ce
	goto l
av:
	X = h
	n = cf
	aQ = aP
	goto aw
ax:
	ch = int32(uint32(X)>>3) & 28
	c2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[86])))
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[86]))) = int32(int64(c2) | int64(ci<<(uint(X)%32)))
	C = aQ
	Y = A + ci
	goto l
ay:
	aR = d + X
	cj = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	if cj != 0 {
		B = cj
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(k+n))))
	if ck == 0 {
		goto aF
	}
	aS = 0
	aT = ck
aG:
	cm = int32(uint32(aT)>>3) & 28
	c3 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[86])))
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[86]))) = int32(int64(c3) | int64(cn<<(uint(aT)%32)))
	aU = aS + cn
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aS+(n+cc)))))
	if co != 0 {
		aS = aU
		aT = co
		goto aG
	}
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(aU)
	B = aU
	goto b
aF:
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(cl)
	B = cl
	goto b
az:
	B = 0
	goto b
aB:
	cu = Z
	goto aC
z:
	Fn25407(m, d)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn26983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var bw, r, D, bx, by, bz, bA, ay, bB, n, bC, az, S, E, aA, aB int32
	var T, aC, U, aD, V, W, bD, bE, bF, bG, bH, bI, bJ, bK, aE, bL int32
	var aF, X, bM, Y, bN, Z, bO, aG, aa, h, c, b, F, G, aH, H int32
	var aI, aJ, bP, bQ, aK, bR, bS, aL, bT, ab, aM, s, bU, I, bV, d int32
	var bW, bX, ac, t, bY, aN, bZ, aO, aP, b0, b1, b2, aQ, u, f, e int32
	var i, aR, v, aS, aT, J, aU, b3, ad, K, b4, aV, w, b5, x, L int32
	var b6, ae, af, aW, N, aX, b7, aY, b8, b9, ca, aZ, ag, a0, a1, a2 int32
	var a3, ah, a4, a5, ai, cb, a6, a7, aj, cc, ak, al, am, a8, an, g int32
	var a9, ao, ba, O, cd, bb, y, ce, z, P, cf, ap, aq, bc, Q, bd int32
	var cg, ch, be, bf, ci, o, cj, bg, ar, R, bh, bi, as, bj, at, bk int32
	var au, av, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, bl, cv, bm int32
	var bn, cw, cx, bo, cy, bp, cz, bq, br, cA, cB, j, cC, aw, bs, cD int32
	var bt, cE, cF, cG, cH, bu, cI, k, A, p, l, q, B, C, ax, bv int32
	var cJ, cK, cL, cM int32
	_, _, _, _, _, _, _, _, _, _, _ = bz, bD, bH, bJ, ck, co, cq, ct, cw, cA, cJ
	bw = m.G0
	r = bw + -64
	m.G0 = r
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l3 == 0 {
		goto t
	}
	ay = 2147483647
	bB = m.G0
	n = bB - 16
	m.G0 = n
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	S = base.I32_extend16_s(az)
	if S < 0 {
		goto u
	}
	E = S >> 5
v:
	if l3 < E {
		goto w
	}
	aA = E
x:
	aB = 0
	if aB <= l3 {
		goto y
	}
	T = aB
z:
	if az&17 == 0 {
		goto A
	}
B:
	V = -2
	W = l1 + 6
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = W + T<<1
	bD = Fn26636(m, r, 0, n+12, V)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bE
	m.G0 = n + 16
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, l6, r, l8)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn26647(m, r)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
C:
	aE = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l8)))
	if aE < bL {
		goto d
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	X = base.I32_extend16_s(aF)
	if aF&17 != 0 {
		Y = aE
		goto h
	}
	if X&2 != 0 {
		goto D
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	Y = bM
h:
	bN = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if X < 0 {
		goto E
	}
	Z = X >> 5
F:
	if Z <= l2 {
		goto G
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l5 != 0 {
		goto H
	}
	aG = 32
I:
	aa = l6 + 6
	h = Y
	c = l2
	b = l2
	F = Z
	G = base.B2i32(bO&aG == 0)
J:
	aH = h + b<<1
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if l4 != 0 {
		goto i
	}
	if H&65535 != 46 {
		goto i
	}
	aI = b - c
	aJ = Fn26992(m, l0, l6, c, aI, l5, l7, l8)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = aK
	bR = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = bQ | bR
	bS = *(*int32)(unsafe.Add(a, uint32(l8)))
	if aK < bS {
		goto d
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	if aL&17 != 0 {
		ab = 0
		goto j
	}
	if aL&2 != 0 {
		ab = aa
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	ab = bT
j:
	aM = c + aJ + 1
	A = ab
	p = aM
	l = aM
	q = F - aI + aJ
	B = G
e:
	if l < q {
		h = A
		c = p
		b = l
		F = q
		G = B
		goto J
	}
	C = p
	ax = l
K:
	if ax <= C {
		goto L
	}
	bv = 0
M:
	if bv != 0 {
		goto d
	}
	cJ = Fn26992(m, l0, l6, C, ax-C, l5, l7, l8)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l7)))
	cM = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	*(*int32)(unsafe.Add(a, uint32(l7))) = cL | cM
d:
	m.G0 = r - -64
	return l6
t:
	bx = *(*int32)(unsafe.Add(a, uint32(D)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	bz = m.T0[by].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, l1, l6, l8)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		goto C
	}
a:
	return 0
u:
	E = bC
	goto v
w:
	aA = l3
	goto x
y:
	T = aA
	goto z
A:
	aC = E - T
	if ay < aC {
		goto N
	}
	U = aC
O:
	if S&2 != 0 {
		goto P
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aD != 0 {
		V = U
		W = aD
		goto g
	}
	goto B
N:
	U = ay
	goto O
P:
	V = U
	W = l1 + 6
	goto g
D:
	Y = l6 + 6
	goto h
E:
	Z = bN
	goto F
G:
	C = l2
	ax = l2
	goto K
H:
	aG = 16
	goto I
i:
	s = H & 65535
	if uint32(s) < 223 {
		k = h
		goto b
	}
	if 8205 < uint32(s) {
		goto k
	}
	if 8203 < uint32(s) {
		goto l
	}
	if s == 962 {
		goto l
	}
	if s != 223 {
		goto k
	}
l:
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(l7)+8)) = uint8(bU)
	if G == 0 {
		k = h
		goto b
	}
	I = 0
	bV = m.G0
	d = bV - 128
	m.G0 = d
	bW = *(*int32)(unsafe.Add(a, uint32(l8)))
	if I < bW {
		j = I
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l6)+4)))
	if ac < 0 {
		goto Q
	}
	t = ac >> 5
R:
	if uint32(b) < uint32(t) {
		goto S
	}
	aO = I
T:
	aP = Fn26651(m, l6, aO+t)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if aP == 0 {
		goto U
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+4)))
	if b2&2 != 0 {
		goto V
	}
	aQ = b1
W:
	u = b
	f = b
	e = t
	i = aP
	aR = I
	v = aQ
X:
	aS = 1
	aT = u + aS
	J = int32(*(*uint16)(unsafe.Add(a, uint32(i+u<<(uint(aS)%32)))))
	if 2 <= uint32(J-8204) {
		goto Y
	}
	a6 = 1
	ak = f
	al = e - a6
	am = a6
m:
	a8 = aT
	an = ak
	g = al
	a9 = i
	ao = am
	ba = v
Z:
	if an < g {
		u = a8
		f = an
		e = g
		i = a9
		aR = ao
		v = ba
		goto X
	}
	if g < -1 {
		goto n
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	if O&16 == 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	bb = O & 2
	if bb != 0 {
		goto aa
	}
	y = cd
ab:
	if g == -1 {
		goto ac
	}
	if g < y {
		goto ad
	}
	bc = y
ae:
	Q = bc
af:
	if Q <= 1023 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = Q
	bd = O | -32
ah:
	cg = bd & 65519
	*(*uint16)(unsafe.Add(a, uint32(l6)+4)) = uint16(cg)
n:
	if ao == 0 {
		j = g
		goto c
	}
	ch = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+68)) = uint16(ch)
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 24307284
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = 2147483647
	ci = m.G0
	o = ci - 16
	m.G0 = o
	cj = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	ar = base.I32_extend16_s(bg)
	if ar < 0 {
		goto ai
	}
	R = ar >> 5
aj:
	if c < R {
		goto ak
	}
	bh = R
al:
	bi = 0
	if bi <= c {
		goto am
	}
	as = bi
an:
	if bg&17 == 0 {
		goto ao
	}
ap:
	au = -2
	av = l6 + 6
o:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = av + as<<1
	ck = Fn26636(m, d, 0, o+12, au)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cl
	m.G0 = o + 16
	cm = *(*int32)(unsafe.Add(a, uint32(be)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	co = m.T0[cn].(func(*base.Module, int32, int32, int32, int32) int32)(m, be, d, d - -64, l8)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn26647(m, d)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < cs {
		goto aq
	}
	bl = 0
	cv = *(*int32)(unsafe.Add(a, uint32(d)+72))
	bm = int32(*(*int16)(unsafe.Add(a, uint32(d)+68)))
	if bm < bl {
		goto ar
	}
	bn = bm >> 5
as:
	cw = Fn26684(m, l6, c, 2147483647, d - -64, bl, bn)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	if bo&1 != 0 {
		goto at
	}
	bp = bo
au:
	cz = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	bq = base.I32_extend16_s(bp)
	if bq < 0 {
		goto av
	}
	br = bq >> 5
aw:
	cA = Fn26647(m, d - -64)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	j = br
c:
	m.G0 = d + 128
	cC = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < cC {
		goto d
	}
	aw = 0
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	if bs&17 != 0 {
		goto ax
	}
	if bs&2 != 0 {
		goto ay
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	A = cD
	p = c
	l = b
	q = j
	B = aw
	goto e
b:
	A = k
	p = c
	l = b + 1
	q = F
	B = G
	goto e
k:
	if H&63488 != 55296 {
		k = h
		goto b
	}
	if H&1024 == 0 {
		goto az
	}
	if c == b {
		goto f
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aH-2))))
	if cF&64512 == 55296 {
		k = h
		goto b
	}
f:
	cG = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = cG | 128
	Fn26682(m, l6, b, 65533)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	if bu&17 != 0 {
		k = 0
		goto b
	}
	if bu&2 != 0 {
		k = aa
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	k = cI
	goto b
Q:
	t = bX
	goto R
S:
	bY = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	if ac&2 != 0 {
		goto aA
	}
	aN = bY
aB:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1+aN))))
	aO = base.B2i32(bZ == 223)
	goto T
aA:
	aN = l6 + 6
	goto aB
U:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	j = t
	goto c
V:
	aQ = 29
	goto W
aC:
	aj = 1
	cc = 963
	*(*uint16)(unsafe.Add(a, uint32(i+f<<(uint(aj)%32)))) = uint16(cc)
	ak = f + aj
	al = e
	am = aj
	goto m
aD:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	j = e
	goto c
aE:
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(i+f<<(uint(a7)%32)))) = uint16(J)
	ak = f + a7
	al = e
	am = aR
	goto m
Y:
	if J == 962 {
		goto aC
	}
	if J != 223 {
		goto aE
	}
	aU = 1
	b3 = 115
	*(*uint16)(unsafe.Add(a, uint32(i+f<<(uint(aU)%32)))) = uint16(b3)
	ad = f + aU
	if u != f {
		goto aF
	}
	if e == v {
		goto aG
	}
	ag = i
	a0 = v
aH:
	a1 = ag + ad<<1
	a2 = e - ad
	if a2 <= 0 {
		goto p
	}
	a3 = a2 << 1
	if a3 == 0 {
		goto p
	}
	base.MemoryCopy(m, a1+2, a1, a3)
p:
	ah = ag
	a4 = a0
	a5 = u + 2
aI:
	ai = 1
	cb = 115
	*(*uint16)(unsafe.Add(a, uint32(ah+ad<<(uint(ai)%32)))) = uint16(cb)
	a8 = a5
	an = f + 2
	g = e + ai
	a9 = ah
	ao = ai
	ba = a4
	goto Z
aF:
	ah = i
	a4 = v
	a5 = aT
	goto aI
aG:
	if e < -1 {
		goto q
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	if K&16 == 0 {
		goto q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	aV = K & 2
	if aV != 0 {
		goto aJ
	}
	w = b4
aK:
	if e == -1 {
		goto aL
	}
	if e < w {
		goto aM
	}
	aW = w
aN:
	N = aW
aO:
	if N <= 1023 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = N
	aX = K | -32
aQ:
	b7 = aX & 65519
	*(*uint16)(unsafe.Add(a, uint32(l6)+4)) = uint16(b7)
q:
	aY = Fn26651(m, l6, e+1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if aY == 0 {
		goto aD
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+4)))
	if ca&2 != 0 {
		goto aR
	}
	aZ = b9
aS:
	ag = aY
	a0 = aZ
	goto aH
aJ:
	w = 29
	goto aK
aL:
	b5 = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	if aV != 0 {
		goto aT
	}
	x = b5
aU:
	if w <= 0 {
		af = x
		goto r
	}
	L = x
aV:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if b6 == 0 {
		af = L
		goto r
	}
	ae = L + 2
	if uint32(ae) < uint32(x+w<<1) {
		L = ae
		goto aV
	}
	af = ae
r:
	N = (af - x) >> 1
	goto aO
aT:
	x = l6 + 6
	goto aU
aM:
	aW = e
	goto aN
aP:
	aX = K&31 | N<<5
	goto aQ
aR:
	aZ = 29
	goto aS
aa:
	y = 29
	goto ab
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	if bb != 0 {
		goto aW
	}
	z = ce
aX:
	if y <= 0 {
		aq = z
		goto s
	}
	P = z
aY:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if cf == 0 {
		aq = P
		goto s
	}
	ap = P + 2
	if uint32(ap) < uint32(z+y<<1) {
		P = ap
		goto aY
	}
	aq = ap
s:
	Q = (aq - z) >> 1
	goto af
aW:
	z = l6 + 6
	goto aX
ad:
	bc = g
	goto ae
ag:
	bd = O&31 | Q<<5
	goto ah
ai:
	R = cj
	goto aj
ak:
	bh = c
	goto al
am:
	as = bh
	goto an
ao:
	bj = R - as
	if bf < bj {
		goto aZ
	}
	at = bj
a0:
	if ar&2 != 0 {
		goto a1
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	if bk != 0 {
		au = at
		av = bk
		goto o
	}
	goto ap
aZ:
	at = bf
	goto a0
a1:
	au = at
	av = l6 + 6
	goto o
aq:
	ct = Fn26647(m, d - -64)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	j = g
	goto c
ar:
	bn = cv
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(l6)+4)))
	bp = cy
	goto au
av:
	br = cz
	goto aw
ax:
	A = 0
	p = c
	l = b
	q = j
	B = aw
	goto e
ay:
	A = aa
	p = c
	l = b
	q = j
	B = aw
	goto e
az:
	bt = b + 1
	if bt == F {
		goto f
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(h+bt<<1))))
	if cE&64512 != 56320 {
		goto f
	}
	k = h
	goto b
L:
	bv = C
	goto M
}
func Fn26988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var o, ab, b, ac, e, t, C, ad, ae, af, ag, ah, ai, aj, i, ak int32
	var al, d, c, u, D, j, am, an, E, F, ao, ap, aq, ar, as, at int32
	var v, G, H, f, w, au, I, av, aw, ax, ay, az, J, K, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, L, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, x, y, N, O, z, aT, aU, aV, aW, aX, aY, h, aZ, P int32
	var a0, k, p, Q, a1, q, r, a2, R, a3, S, a4, a5, a6, a7, T int32
	var a8, U, g, l, V, n, W, X, s, Y, Z, A, B, a9, ba int32
	var aa, bb, bc int64
	_, _, _, _, _, _, _ = av, ax, aM, aO, aV, aX, a9
	o = 0
	ab = m.G0
	b = ab - 448
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l6)))
	if o < ac {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t != 0 {
		goto i
	}
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
g:
	m.G0 = b + 448
	return
i:
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(l5)+8)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+10)) = uint8(ad)
	if e == C {
		goto o
	}
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+388)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 24307284
	if e <= 256 {
		goto p
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	Fn26649(m, b+128, b+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	I = 0
	av = Fn26983(m, l0, b+128, I, I, l2, l3, b+384, l5, l6)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26647(m, b+128)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	h = o
q:
	Fn26673(m, b+384, l4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if l2 != 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	P = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	k = int32(*(*int16)(unsafe.Add(a, uint32(b)+388)))
	if k < P {
		goto r
	}
	p = k >> 5
s:
	Q = p + h
	if Q < 254 {
		goto b
	}
	if k&17 != 0 {
		q = P
		goto j
	}
	if k&2 != 0 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	q = a1
j:
	r = q
u:
	if uint32(r) < uint32(q+p<<1) {
		goto v
	}
	if Q != 254 {
		goto k
	}
	if 253 < h {
		goto b
	}
	R = 253 - h
	if uint32(p) <= uint32(R) {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if k&2 != 0 {
		goto w
	}
	S = a3
x:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1+S))))
	if a4 == 46 {
		goto b
	}
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = a5 | 4
b:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+9)))
	if a6 == 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < a7 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l5)))
	if T&1984 != 0 {
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+10)))
	if a8 != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l5))) = T | 2048
c:
	a9 = Fn26647(m, b+384)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	ae = *(*int32)(unsafe.Add(a, uint32(l4)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	m.T0[af].(func(*base.Module, int32))(m, l4)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		goto g
	}
a:
	return
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	aK = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aJ | aK
	L = d - c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c + i
	bb = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	Fn26649(m, b+60, b+16)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn26655(m, b+384, b+60)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn26647(m, b+60)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	m.T0[aR].(func(*base.Module, int32, int32, int32))(m, l4, i, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	x = b + 44
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c < y {
		goto A
	}
	N = y
B:
	O = 0
	if O <= c {
		goto C
	}
	z = O
D:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = y - z
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + z
	bc = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn26649(m, b+60, b+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn26983(m, l0, b+60, 0, L, l2, l3, b+384, l5, l6)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn26647(m, b+60)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	h = c
	goto q
E:
	if l3 == 0 {
		goto e
	}
	if 64 <= e-f {
		goto F
	}
G:
	if l2 != 0 {
		goto e
	}
	J = w - 1
	if uint32(J) < 253 {
		goto e
	}
	K = 253
	if base.B2i32(uint32(J) <= uint32(K))&base.B2i32(K < f) != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aA | 4
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l5)))
	aC = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aB | aC
	aD = *(*int32)(unsafe.Add(a, uint32(l4)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	m.T0[aE].(func(*base.Module, int32, int32, int32))(m, l4, i, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	m.T0[aH].(func(*base.Module, int32))(m, l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	i = m.T0[aj].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l4, e, e+20, b+128, 256, b+124)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = o
	c = o
H:
	u = d + t
	D = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	j = base.I32_extend8_s(D)
	if j < 0 {
		goto d
	}
	if uint32(j-65) <= 25 {
		goto I
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[90]))))
	E = 0
	if al&2 != 0 {
		goto J
	}
	F = E
K:
	if F != 0 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(j)
	switch D - 45 {
	case 0:
		goto L
	case 1:
		goto M
	default:
		f = c
	}
f:
	w = d + 1
	if w != e {
		d = w
		c = f
		goto H
	}
	goto E
I:
	am = j | 32
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(am)
	f = c
	goto f
J:
	F = base.B2i32(an < E)
	goto K
M:
	if l2 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l5)))
	v = as | base.B2i32(d == c)
	if 63 < d-c {
		goto N
	}
	G = v
O:
	if l3 != 0 {
		goto P
	}
	H = v
Q:
	*(*int32)(unsafe.Add(a, uint32(l5))) = at | H
	f = d + 1
	goto f
L:
	if c+3 == d {
		goto R
	}
S:
	if d == c {
		goto T
	}
U:
	if d != e-1 {
		goto V
	}
W:
	ar = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = ar | 16
	f = c
	goto f
R:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u-1))))
	if ao == 45 {
		goto d
	}
	goto S
T:
	ap = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = ap | 8
	goto U
V:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	if aq != 46 {
		f = c
		goto f
	}
	goto W
N:
	G = v | 2
	goto O
P:
	H = G
	goto Q
F:
	az = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = az | 2
	goto G
A:
	N = c
	goto B
C:
	z = N
	goto D
r:
	p = a0
	goto s
t:
	q = b + 390
	goto j
v:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if uint32(a2) <= 127 {
		r = r + 2
		goto u
	}
	goto b
w:
	S = b + 390
	goto x
y:
	if h <= 0 {
		goto c
	}
	U = 0
	g = U
	l = U
X:
	V = g + t
	n = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if n == 46 {
		goto Y
	}
	if g == l {
		goto Z
	}
	if 32 < n {
		s = l
		goto h
	}
	X = 0
	if 27 < n {
		A = X
		goto l
	}
	if uint32((n-9)&255) < 5 {
		A = X
		goto l
	}
	s = l
h:
	Y = 1
	Z = g + Y
	if h != Z {
		g = Z
		l = s
		goto X
	}
	A = Y
l:
	B = A
m:
	if B != 0 {
		goto c
	}
	goto z
Y:
	if g <= l {
		goto n
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V-1))))
	if uint32((W-48)&255) < 10 {
		goto n
	}
	if !(uint32((W&-33-65)&255) <= 25) {
		B = 0
		goto m
	}
n:
	s = g + 1
	goto h
Z:
	if uint32((n&223-65)&255) < 26 {
		s = g
		goto h
	}
	B = 0
	goto m
}
func Fn27319(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bA, b, bh, bi, bj, bk, bl, bm, s, t, u, bn, l, v, bo, n int32
	var o, k, bp, p, q, r, bq, br, bs, be, bt, bf, bu, bg, bv, bw int32
	var w, x, y, bB, z, A, c, bC, B, C, bD, D, E, bE, F, G int32
	var H, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, I, J, K, bV, L, N, d, bW, O, P, bX, Q, R, bY, S int32
	var T, U, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, V, W, X, cf, Y, Z, e, cg, aa, ab, ch, ac, ad, ci int32
	var ae, af, ag, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, ah, ai, aj, cz, ak, al, f, cA, am, an, cB, ao, ap int32
	var cC, aq, ar, as, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, at, au, av, cT, aw, ax, g, cU, ay, az, cV, aA int32
	var aB, cW, aC, aD, aE, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, aF, aG, aH, dd, aI, aJ, h, de, aK, aL, df int32
	var aM, aN, dg, aO, aP, aQ, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, aR, aS, aT, dx, aU, aV, i, dy, aW, aX int32
	var dz, aY, aZ, dA, a0, a1, a2, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, a3, a4, dR, a5, a6, j, dS, a7, a8 int32
	var dT, a9, ba, dU, bb, bc, bd, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, bx int32
	var by, bz, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew int64
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6 int64
	bA = m.G0
	b = bA - 288
	m.G0 = b
	bh = 4
	bi = *(*int32)(unsafe.Add(a, uint32(l1+bh)))
	bj = 8
	bk = *(*int32)(unsafe.Add(a, uint32(l1+bj)))
	bl = 12
	bm = *(*int32)(unsafe.Add(a, uint32(l1+bl)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+bh)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+bj)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = l2 + 112
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = v ^ 33620224
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	n = l2 + 96
	*(*int32)(unsafe.Add(a, uint32(n))) = v ^ 1427652059
	o = l2 + 80
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	k = l2 - -64
	bp = v ^ bn
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	by = -2510557285622673120
	*(*int64)(unsafe.Add(a, uint32(l2+56))) = by
	p = l2 + 48
	bz = -1067420811828642341
	*(*int64)(unsafe.Add(a, uint32(p))) = bz
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = 7095959494080274965
	q = l2 + 32
	*(*int64)(unsafe.Add(a, uint32(q))) = 939006032783409408
	*(*int64)(unsafe.Add(a, uint32(l2+24))) = by
	r = l2 + 16
	*(*int64)(unsafe.Add(a, uint32(r))) = bz
	*(*int32)(unsafe.Add(a, uint32(l2))) = bp
	bq = u ^ 1652156816
	*(*int32)(unsafe.Add(a, uint32(l2+124))) = bq
	br = t ^ 1496785429
	*(*int32)(unsafe.Add(a, uint32(l2+120))) = br
	bs = s ^ 218629379
	*(*int32)(unsafe.Add(a, uint32(l2+116))) = bs
	*(*int32)(unsafe.Add(a, uint32(l2+108))) = u ^ -584534669
	*(*int32)(unsafe.Add(a, uint32(l2+104))) = t ^ 1110511904
	*(*int32)(unsafe.Add(a, uint32(l2+100))) = s ^ -248528275
	*(*int32)(unsafe.Add(a, uint32(l2+92))) = bq
	*(*int32)(unsafe.Add(a, uint32(l2+88))) = br
	*(*int32)(unsafe.Add(a, uint32(l2+84))) = bs
	be = l2 + 76
	bt = u ^ bm
	*(*int32)(unsafe.Add(a, uint32(be))) = bt
	bf = l2 + 72
	bu = t ^ bk
	*(*int32)(unsafe.Add(a, uint32(bf))) = bu
	bg = l2 + 68
	bv = s ^ bi
	*(*int32)(unsafe.Add(a, uint32(bg))) = bv
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bv
	bw = 10
	for {
		ej = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = ej
		ek = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = ek
		el = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = el
		em = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = em
		en = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = en
		eo = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = eo
		w = b + 256
		x = b + 240
		y = b + 224
		bB = *(*int32)(unsafe.Add(a, uint32(y)))
		z = *(*int32)(unsafe.Add(a, uint32(x)+12))
		A = 22
		c = 1020
		bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(A)%32))&c)+uint32(_consts[91])))
		B = *(*int32)(unsafe.Add(a, uint32(x)+8))
		C = 14
		bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(C)%32))&c)+uint32(_consts[92])))
		D = *(*int32)(unsafe.Add(a, uint32(x)+4))
		E = 6
		bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(E)%32))&c)+uint32(_consts[93])))
		F = *(*int32)(unsafe.Add(a, uint32(x)))
		G = 255
		H = 2
		bF = *(*int32)(unsafe.Add(a, uint32(F&G<<(uint(H)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(w))) = bB ^ (bC ^ (bD ^ (bE ^ bF)))
		bG = *(*int32)(unsafe.Add(a, uint32(y)+4))
		bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(A)%32))&c)+uint32(_consts[91])))
		bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(C)%32))&c)+uint32(_consts[92])))
		bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(E)%32))&c)+uint32(_consts[93])))
		bK = *(*int32)(unsafe.Add(a, uint32(D&G<<(uint(H)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(w)+4)) = bG ^ (bH ^ (bI ^ (bJ ^ bK)))
		bL = *(*int32)(unsafe.Add(a, uint32(y)+8))
		bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(A)%32))&c)+uint32(_consts[91])))
		bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(C)%32))&c)+uint32(_consts[92])))
		bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(E)%32))&c)+uint32(_consts[93])))
		bP = *(*int32)(unsafe.Add(a, uint32(B&G<<(uint(H)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(w)+8)) = bL ^ (bM ^ (bN ^ (bO ^ bP)))
		bQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
		bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(A)%32))&c)+uint32(_consts[91])))
		bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(C)%32))&c)+uint32(_consts[92])))
		bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(E)%32))&c)+uint32(_consts[93])))
		bU = *(*int32)(unsafe.Add(a, uint32(z&G<<(uint(H)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(w)+12)) = bQ ^ (bR ^ (bS ^ (bT ^ bU)))
		ep = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = ep
		eq = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(l))) = eq
		er = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = er
		es = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = es
		et = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = et
		eu = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = eu
		I = b + 256
		J = b + 208
		K = b + 192
		bV = *(*int32)(unsafe.Add(a, uint32(K)))
		L = *(*int32)(unsafe.Add(a, uint32(J)+12))
		N = 22
		d = 1020
		bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(N)%32))&d)+uint32(_consts[91])))
		O = *(*int32)(unsafe.Add(a, uint32(J)+8))
		P = 14
		bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(P)%32))&d)+uint32(_consts[92])))
		Q = *(*int32)(unsafe.Add(a, uint32(J)+4))
		R = 6
		bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(R)%32))&d)+uint32(_consts[93])))
		S = *(*int32)(unsafe.Add(a, uint32(J)))
		T = 255
		U = 2
		bZ = *(*int32)(unsafe.Add(a, uint32(S&T<<(uint(U)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(I))) = bV ^ (bW ^ (bX ^ (bY ^ bZ)))
		b0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
		b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(N)%32))&d)+uint32(_consts[91])))
		b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(P)%32))&d)+uint32(_consts[92])))
		b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(R)%32))&d)+uint32(_consts[93])))
		b4 = *(*int32)(unsafe.Add(a, uint32(Q&T<<(uint(U)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(I)+4)) = b0 ^ (b1 ^ (b2 ^ (b3 ^ b4)))
		b5 = *(*int32)(unsafe.Add(a, uint32(K)+8))
		b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(N)%32))&d)+uint32(_consts[91])))
		b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(P)%32))&d)+uint32(_consts[92])))
		b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(R)%32))&d)+uint32(_consts[93])))
		b9 = *(*int32)(unsafe.Add(a, uint32(O&T<<(uint(U)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(I)+8)) = b5 ^ (b6 ^ (b7 ^ (b8 ^ b9)))
		ca = *(*int32)(unsafe.Add(a, uint32(K)+12))
		cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(N)%32))&d)+uint32(_consts[91])))
		cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(P)%32))&d)+uint32(_consts[92])))
		cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(R)%32))&d)+uint32(_consts[93])))
		ce = *(*int32)(unsafe.Add(a, uint32(L&T<<(uint(U)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(I)+12)) = ca ^ (cb ^ (cc ^ (cd ^ ce)))
		ev = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = ev
		ew = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(n))) = ew
		ex = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = ex
		ey = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = ey
		ez = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = ez
		eA = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = eA
		V = b + 256
		W = b + 176
		X = b + 160
		cf = *(*int32)(unsafe.Add(a, uint32(X)))
		Y = *(*int32)(unsafe.Add(a, uint32(W)+12))
		Z = 22
		e = 1020
		cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(Z)%32))&e)+uint32(_consts[91])))
		aa = *(*int32)(unsafe.Add(a, uint32(W)+8))
		ab = 14
		ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(ab)%32))&e)+uint32(_consts[92])))
		ac = *(*int32)(unsafe.Add(a, uint32(W)+4))
		ad = 6
		ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ad)%32))&e)+uint32(_consts[93])))
		ae = *(*int32)(unsafe.Add(a, uint32(W)))
		af = 255
		ag = 2
		cj = *(*int32)(unsafe.Add(a, uint32(ae&af<<(uint(ag)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(V))) = cf ^ (cg ^ (ch ^ (ci ^ cj)))
		ck = *(*int32)(unsafe.Add(a, uint32(X)+4))
		cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(Z)%32))&e)+uint32(_consts[91])))
		cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ab)%32))&e)+uint32(_consts[92])))
		cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(ad)%32))&e)+uint32(_consts[93])))
		co = *(*int32)(unsafe.Add(a, uint32(ac&af<<(uint(ag)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(V)+4)) = ck ^ (cl ^ (cm ^ (cn ^ co)))
		cp = *(*int32)(unsafe.Add(a, uint32(X)+8))
		cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(Z)%32))&e)+uint32(_consts[91])))
		cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(ab)%32))&e)+uint32(_consts[92])))
		cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ad)%32))&e)+uint32(_consts[93])))
		ct = *(*int32)(unsafe.Add(a, uint32(aa&af<<(uint(ag)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(V)+8)) = cp ^ (cq ^ (cr ^ (cs ^ ct)))
		cu = *(*int32)(unsafe.Add(a, uint32(X)+12))
		cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Z)%32))&e)+uint32(_consts[91])))
		cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ab)%32))&e)+uint32(_consts[92])))
		cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(ad)%32))&e)+uint32(_consts[93])))
		cy = *(*int32)(unsafe.Add(a, uint32(Y&af<<(uint(ag)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(V)+12)) = cu ^ (cv ^ (cw ^ (cx ^ cy)))
		eB = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = eB
		eC = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(o))) = eC
		eD = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = eD
		eE = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = eE
		eF = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = eF
		eG = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = eG
		ah = b + 256
		ai = b + 144
		aj = b + 128
		cz = *(*int32)(unsafe.Add(a, uint32(aj)))
		ak = *(*int32)(unsafe.Add(a, uint32(ai)+12))
		al = 22
		f = 1020
		cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(al)%32))&f)+uint32(_consts[91])))
		am = *(*int32)(unsafe.Add(a, uint32(ai)+8))
		an = 14
		cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(an)%32))&f)+uint32(_consts[92])))
		ao = *(*int32)(unsafe.Add(a, uint32(ai)+4))
		ap = 6
		cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(ap)%32))&f)+uint32(_consts[93])))
		aq = *(*int32)(unsafe.Add(a, uint32(ai)))
		ar = 255
		as = 2
		cD = *(*int32)(unsafe.Add(a, uint32(aq&ar<<(uint(as)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(ah))) = cz ^ (cA ^ (cB ^ (cC ^ cD)))
		cE = *(*int32)(unsafe.Add(a, uint32(aj)+4))
		cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(al)%32))&f)+uint32(_consts[91])))
		cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(an)%32))&f)+uint32(_consts[92])))
		cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(ap)%32))&f)+uint32(_consts[93])))
		cI = *(*int32)(unsafe.Add(a, uint32(ao&ar<<(uint(as)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(ah)+4)) = cE ^ (cF ^ (cG ^ (cH ^ cI)))
		cJ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
		cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(al)%32))&f)+uint32(_consts[91])))
		cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(an)%32))&f)+uint32(_consts[92])))
		cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(ap)%32))&f)+uint32(_consts[93])))
		cN = *(*int32)(unsafe.Add(a, uint32(am&ar<<(uint(as)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(ah)+8)) = cJ ^ (cK ^ (cL ^ (cM ^ cN)))
		cO = *(*int32)(unsafe.Add(a, uint32(aj)+12))
		cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(al)%32))&f)+uint32(_consts[91])))
		cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(an)%32))&f)+uint32(_consts[92])))
		cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(ap)%32))&f)+uint32(_consts[93])))
		cS = *(*int32)(unsafe.Add(a, uint32(ak&ar<<(uint(as)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cO ^ (cP ^ (cQ ^ (cR ^ cS)))
		eH = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = eH
		eI = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(k))) = eI
		eJ = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = eJ
		eK = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = eK
		eL = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = eL
		eM = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = eM
		at = b + 256
		au = b + 112
		av = b + 96
		cT = *(*int32)(unsafe.Add(a, uint32(av)))
		aw = *(*int32)(unsafe.Add(a, uint32(au)+12))
		ax = 22
		g = 1020
		cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(ax)%32))&g)+uint32(_consts[91])))
		ay = *(*int32)(unsafe.Add(a, uint32(au)+8))
		az = 14
		cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(az)%32))&g)+uint32(_consts[92])))
		aA = *(*int32)(unsafe.Add(a, uint32(au)+4))
		aB = 6
		cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(aB)%32))&g)+uint32(_consts[93])))
		aC = *(*int32)(unsafe.Add(a, uint32(au)))
		aD = 255
		aE = 2
		cX = *(*int32)(unsafe.Add(a, uint32(aC&aD<<(uint(aE)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(at))) = cT ^ (cU ^ (cV ^ (cW ^ cX)))
		cY = *(*int32)(unsafe.Add(a, uint32(av)+4))
		cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(ax)%32))&g)+uint32(_consts[91])))
		c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(az)%32))&g)+uint32(_consts[92])))
		c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(aB)%32))&g)+uint32(_consts[93])))
		c2 = *(*int32)(unsafe.Add(a, uint32(aA&aD<<(uint(aE)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(at)+4)) = cY ^ (cZ ^ (c0 ^ (c1 ^ c2)))
		c3 = *(*int32)(unsafe.Add(a, uint32(av)+8))
		c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(ax)%32))&g)+uint32(_consts[91])))
		c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(az)%32))&g)+uint32(_consts[92])))
		c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(aB)%32))&g)+uint32(_consts[93])))
		c7 = *(*int32)(unsafe.Add(a, uint32(ay&aD<<(uint(aE)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(at)+8)) = c3 ^ (c4 ^ (c5 ^ (c6 ^ c7)))
		c8 = *(*int32)(unsafe.Add(a, uint32(av)+12))
		c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(ax)%32))&g)+uint32(_consts[91])))
		da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(az)%32))&g)+uint32(_consts[92])))
		db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(aB)%32))&g)+uint32(_consts[93])))
		dc = *(*int32)(unsafe.Add(a, uint32(aw&aD<<(uint(aE)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(at)+12)) = c8 ^ (c9 ^ (da ^ (db ^ dc)))
		eN = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = eN
		eO = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(p))) = eO
		eP = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = eP
		eQ = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = eQ
		eR = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = eR
		eS = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = eS
		aF = b + 256
		aG = b + 80
		aH = b - -64
		dd = *(*int32)(unsafe.Add(a, uint32(aH)))
		aI = *(*int32)(unsafe.Add(a, uint32(aG)+12))
		aJ = 22
		h = 1020
		de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aJ)%32))&h)+uint32(_consts[91])))
		aK = *(*int32)(unsafe.Add(a, uint32(aG)+8))
		aL = 14
		df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aL)%32))&h)+uint32(_consts[92])))
		aM = *(*int32)(unsafe.Add(a, uint32(aG)+4))
		aN = 6
		dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(aN)%32))&h)+uint32(_consts[93])))
		aO = *(*int32)(unsafe.Add(a, uint32(aG)))
		aP = 255
		aQ = 2
		dh = *(*int32)(unsafe.Add(a, uint32(aO&aP<<(uint(aQ)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(aF))) = dd ^ (de ^ (df ^ (dg ^ dh)))
		di = *(*int32)(unsafe.Add(a, uint32(aH)+4))
		dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(aJ)%32))&h)+uint32(_consts[91])))
		dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aL)%32))&h)+uint32(_consts[92])))
		dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aN)%32))&h)+uint32(_consts[93])))
		dm = *(*int32)(unsafe.Add(a, uint32(aM&aP<<(uint(aQ)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(aF)+4)) = di ^ (dj ^ (dk ^ (dl ^ dm)))
		dn = *(*int32)(unsafe.Add(a, uint32(aH)+8))
		do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(aJ)%32))&h)+uint32(_consts[91])))
		dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(aL)%32))&h)+uint32(_consts[92])))
		dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aN)%32))&h)+uint32(_consts[93])))
		dr = *(*int32)(unsafe.Add(a, uint32(aK&aP<<(uint(aQ)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(aF)+8)) = dn ^ (do ^ (dp ^ (dq ^ dr)))
		ds = *(*int32)(unsafe.Add(a, uint32(aH)+12))
		dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aJ)%32))&h)+uint32(_consts[91])))
		du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(aL)%32))&h)+uint32(_consts[92])))
		dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(aN)%32))&h)+uint32(_consts[93])))
		dw = *(*int32)(unsafe.Add(a, uint32(aI&aP<<(uint(aQ)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ds ^ (dt ^ (du ^ (dv ^ dw)))
		eT = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = eT
		eU = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(q))) = eU
		eV = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = eV
		eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = eW
		eX = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = eX
		eY = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = eY
		aR = b + 256
		aS = b + 48
		aT = b + 32
		dx = *(*int32)(unsafe.Add(a, uint32(aT)))
		aU = *(*int32)(unsafe.Add(a, uint32(aS)+12))
		aV = 22
		i = 1020
		dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aV)%32))&i)+uint32(_consts[91])))
		aW = *(*int32)(unsafe.Add(a, uint32(aS)+8))
		aX = 14
		dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aX)%32))&i)+uint32(_consts[92])))
		aY = *(*int32)(unsafe.Add(a, uint32(aS)+4))
		aZ = 6
		dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(aZ)%32))&i)+uint32(_consts[93])))
		a0 = *(*int32)(unsafe.Add(a, uint32(aS)))
		a1 = 255
		a2 = 2
		dB = *(*int32)(unsafe.Add(a, uint32(a0&a1<<(uint(a2)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(aR))) = dx ^ (dy ^ (dz ^ (dA ^ dB)))
		dC = *(*int32)(unsafe.Add(a, uint32(aT)+4))
		dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(aV)%32))&i)+uint32(_consts[91])))
		dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aX)%32))&i)+uint32(_consts[92])))
		dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aZ)%32))&i)+uint32(_consts[93])))
		dG = *(*int32)(unsafe.Add(a, uint32(aY&a1<<(uint(a2)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(aR)+4)) = dC ^ (dD ^ (dE ^ (dF ^ dG)))
		dH = *(*int32)(unsafe.Add(a, uint32(aT)+8))
		dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(aV)%32))&i)+uint32(_consts[91])))
		dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(aX)%32))&i)+uint32(_consts[92])))
		dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aZ)%32))&i)+uint32(_consts[93])))
		dL = *(*int32)(unsafe.Add(a, uint32(aW&a1<<(uint(a2)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(aR)+8)) = dH ^ (dI ^ (dJ ^ (dK ^ dL)))
		dM = *(*int32)(unsafe.Add(a, uint32(aT)+12))
		dN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aV)%32))&i)+uint32(_consts[91])))
		dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(aX)%32))&i)+uint32(_consts[92])))
		dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(aZ)%32))&i)+uint32(_consts[93])))
		dQ = *(*int32)(unsafe.Add(a, uint32(aU&a1<<(uint(a2)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(aR)+12)) = dM ^ (dN ^ (dO ^ (dP ^ dQ)))
		eZ = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = eZ
		e0 = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(r))) = e0
		e1 = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = e1
		e2 = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = e2
		e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b))) = e3
		e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = e4
		a3 = b + 256
		a4 = b + 16
		dR = *(*int32)(unsafe.Add(a, uint32(b)))
		a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
		a6 = 22
		j = 1020
		dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a6)%32))&j)+uint32(_consts[91])))
		a7 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
		a8 = 14
		dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a8)%32))&j)+uint32(_consts[92])))
		a9 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
		ba = 6
		dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(ba)%32))&j)+uint32(_consts[93])))
		bb = *(*int32)(unsafe.Add(a, uint32(a4)))
		bc = 255
		bd = 2
		dV = *(*int32)(unsafe.Add(a, uint32(bb&bc<<(uint(bd)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(a3))) = dR ^ (dS ^ (dT ^ (dU ^ dV)))
		dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
		dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(a6)%32))&j)+uint32(_consts[91])))
		dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a8)%32))&j)+uint32(_consts[92])))
		dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(ba)%32))&j)+uint32(_consts[93])))
		d0 = *(*int32)(unsafe.Add(a, uint32(a9&bc<<(uint(bd)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(a3)+4)) = dW ^ (dX ^ (dY ^ (dZ ^ d0)))
		d1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
		d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(a6)%32))&j)+uint32(_consts[91])))
		d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(a8)%32))&j)+uint32(_consts[92])))
		d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(ba)%32))&j)+uint32(_consts[93])))
		d5 = *(*int32)(unsafe.Add(a, uint32(a7&bc<<(uint(bd)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(a3)+8)) = d1 ^ (d2 ^ (d3 ^ (d4 ^ d5)))
		d6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a6)%32))&j)+uint32(_consts[91])))
		d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(a8)%32))&j)+uint32(_consts[92])))
		d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(ba)%32))&j)+uint32(_consts[93])))
		ea = *(*int32)(unsafe.Add(a, uint32(a5&bc<<(uint(bd)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(a3)+12)) = d6 ^ (d7 ^ (d8 ^ (d9 ^ ea)))
		e5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = e5
		e6 = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(l2))) = e6
		eb = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = eb ^ bm
		ec = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ec ^ bk
		ed = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ed ^ bi
		ee = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = ee ^ bn
		ef = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = ef ^ v
		eg = *(*int32)(unsafe.Add(a, uint32(bg)))
		*(*int32)(unsafe.Add(a, uint32(bg))) = eg ^ s
		eh = *(*int32)(unsafe.Add(a, uint32(bf)))
		*(*int32)(unsafe.Add(a, uint32(bf))) = eh ^ t
		ei = *(*int32)(unsafe.Add(a, uint32(be)))
		*(*int32)(unsafe.Add(a, uint32(be))) = ei ^ u
		bx = bw - 1
		if bx != 0 {
			bw = bx
			continue
		}
		break
		break
	}
	m.G0 = b + 288
	return
}
func Fn27330(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) {
	a := m.M
	var aU, b, aV, aW, aX, aM, i, aY, j, k, l, n, aN, o, p, q int32
	var aZ, r, s, c, a0, t, u, a1, v, w, a2, x, y, z, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, A, B int32
	var C, bj, D, E, d, bk, F, G, bl, H, I, bm, J, K, L, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, N int32
	var O, P, bD, Q, R, e, bE, S, T, bF, U, V, bG, W, X, Y int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var Z, aa, ab, bX, ac, ad, f, bY, ae, af, bZ, ag, ah, b0, ai, aj int32
	var ak, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, al, am, an, ch, ao, ap, g, ci, aq, ar, cj, as, at, ck, au int32
	var av, aw, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, ax, ay, cB, az, aA, h, cC, aB, aC, cD, aD, aE, cE, aF int32
	var aG, aH, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, aI, cW, aJ, cX, aK, cY, aL, aO, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var aP, dk, dl, aQ, dm, dn, aR, do, dp, aS, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC int32
	var aT, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int64
	var d8, d9, ea, eb, ec int64
	aU = m.G0
	b = aU - 224
	m.G0 = b
	aV = *(*int32)(unsafe.Add(a, uint32(l4+60)))
	aT = 29
	aW = *(*int32)(unsafe.Add(a, uint32(l4+52)))
	aX = *(*int32)(unsafe.Add(a, uint32(l4+56)))
	aM = 3
	i = l4 + 48
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	j = l4 + 16
	k = l4 + 32
	l = l4 - -64
	n = l4 + 80
	aN = 7
	for {
		dD = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = dD
		dE = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = dE
		dF = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = dF
		dG = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = dG
		dH = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = dH
		dI = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = dI
		o = b + 192
		p = b + 176
		q = b + 160
		aZ = *(*int32)(unsafe.Add(a, uint32(q)))
		r = *(*int32)(unsafe.Add(a, uint32(p)+12))
		s = 22
		c = 1020
		a0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(s)%32))&c)+uint32(_consts[91])))
		t = *(*int32)(unsafe.Add(a, uint32(p)+8))
		u = 14
		a1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(u)%32))&c)+uint32(_consts[92])))
		v = *(*int32)(unsafe.Add(a, uint32(p)+4))
		w = 6
		a2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(w)%32))&c)+uint32(_consts[93])))
		x = *(*int32)(unsafe.Add(a, uint32(p)))
		y = 255
		z = 2
		a3 = *(*int32)(unsafe.Add(a, uint32(x&y<<(uint(z)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(o))) = aZ ^ (a0 ^ (a1 ^ (a2 ^ a3)))
		a4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
		a5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(s)%32))&c)+uint32(_consts[91])))
		a6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(u)%32))&c)+uint32(_consts[92])))
		a7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(w)%32))&c)+uint32(_consts[93])))
		a8 = *(*int32)(unsafe.Add(a, uint32(v&y<<(uint(z)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(o)+4)) = a4 ^ (a5 ^ (a6 ^ (a7 ^ a8)))
		a9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
		ba = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(s)%32))&c)+uint32(_consts[91])))
		bb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(u)%32))&c)+uint32(_consts[92])))
		bc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(w)%32))&c)+uint32(_consts[93])))
		bd = *(*int32)(unsafe.Add(a, uint32(t&y<<(uint(z)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(o)+8)) = a9 ^ (ba ^ (bb ^ (bc ^ bd)))
		be = *(*int32)(unsafe.Add(a, uint32(q)+12))
		bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(s)%32))&c)+uint32(_consts[91])))
		bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(u)%32))&c)+uint32(_consts[92])))
		bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(w)%32))&c)+uint32(_consts[93])))
		bi = *(*int32)(unsafe.Add(a, uint32(r&y<<(uint(z)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(o)+12)) = be ^ (bf ^ (bg ^ (bh ^ bi)))
		dJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = dJ
		dK = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(n))) = dK
		dL = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = dL
		dM = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = dM
		dN = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = dN
		dO = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = dO
		A = b + 192
		B = b + 144
		C = b + 128
		bj = *(*int32)(unsafe.Add(a, uint32(C)))
		D = *(*int32)(unsafe.Add(a, uint32(B)+12))
		E = 22
		d = 1020
		bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(E)%32))&d)+uint32(_consts[91])))
		F = *(*int32)(unsafe.Add(a, uint32(B)+8))
		G = 14
		bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(G)%32))&d)+uint32(_consts[92])))
		H = *(*int32)(unsafe.Add(a, uint32(B)+4))
		I = 6
		bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(I)%32))&d)+uint32(_consts[93])))
		J = *(*int32)(unsafe.Add(a, uint32(B)))
		K = 255
		L = 2
		bn = *(*int32)(unsafe.Add(a, uint32(J&K<<(uint(L)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(A))) = bj ^ (bk ^ (bl ^ (bm ^ bn)))
		bo = *(*int32)(unsafe.Add(a, uint32(C)+4))
		bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(E)%32))&d)+uint32(_consts[91])))
		bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(G)%32))&d)+uint32(_consts[92])))
		br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(I)%32))&d)+uint32(_consts[93])))
		bs = *(*int32)(unsafe.Add(a, uint32(H&K<<(uint(L)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(A)+4)) = bo ^ (bp ^ (bq ^ (br ^ bs)))
		bt = *(*int32)(unsafe.Add(a, uint32(C)+8))
		bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(E)%32))&d)+uint32(_consts[91])))
		bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(G)%32))&d)+uint32(_consts[92])))
		bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(I)%32))&d)+uint32(_consts[93])))
		bx = *(*int32)(unsafe.Add(a, uint32(F&K<<(uint(L)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(A)+8)) = bt ^ (bu ^ (bv ^ (bw ^ bx)))
		by = *(*int32)(unsafe.Add(a, uint32(C)+12))
		bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(E)%32))&d)+uint32(_consts[91])))
		bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(G)%32))&d)+uint32(_consts[92])))
		bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(I)%32))&d)+uint32(_consts[93])))
		bC = *(*int32)(unsafe.Add(a, uint32(D&K<<(uint(L)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(A)+12)) = by ^ (bz ^ (bA ^ (bB ^ bC)))
		dP = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = dP
		dQ = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(l))) = dQ
		dR = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = dR
		dS = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = dS
		dT = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = dT
		dU = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = dU
		N = b + 192
		O = b + 112
		P = b + 96
		bD = *(*int32)(unsafe.Add(a, uint32(P)))
		Q = *(*int32)(unsafe.Add(a, uint32(O)+12))
		R = 22
		e = 1020
		bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(R)%32))&e)+uint32(_consts[91])))
		S = *(*int32)(unsafe.Add(a, uint32(O)+8))
		T = 14
		bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(T)%32))&e)+uint32(_consts[92])))
		U = *(*int32)(unsafe.Add(a, uint32(O)+4))
		V = 6
		bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(V)%32))&e)+uint32(_consts[93])))
		W = *(*int32)(unsafe.Add(a, uint32(O)))
		X = 255
		Y = 2
		bH = *(*int32)(unsafe.Add(a, uint32(W&X<<(uint(Y)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(N))) = bD ^ (bE ^ (bF ^ (bG ^ bH)))
		bI = *(*int32)(unsafe.Add(a, uint32(P)+4))
		bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(R)%32))&e)+uint32(_consts[91])))
		bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(T)%32))&e)+uint32(_consts[92])))
		bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(V)%32))&e)+uint32(_consts[93])))
		bM = *(*int32)(unsafe.Add(a, uint32(U&X<<(uint(Y)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(N)+4)) = bI ^ (bJ ^ (bK ^ (bL ^ bM)))
		bN = *(*int32)(unsafe.Add(a, uint32(P)+8))
		bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(R)%32))&e)+uint32(_consts[91])))
		bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(T)%32))&e)+uint32(_consts[92])))
		bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(V)%32))&e)+uint32(_consts[93])))
		bR = *(*int32)(unsafe.Add(a, uint32(S&X<<(uint(Y)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(N)+8)) = bN ^ (bO ^ (bP ^ (bQ ^ bR)))
		bS = *(*int32)(unsafe.Add(a, uint32(P)+12))
		bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(R)%32))&e)+uint32(_consts[91])))
		bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(T)%32))&e)+uint32(_consts[92])))
		bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(V)%32))&e)+uint32(_consts[93])))
		bW = *(*int32)(unsafe.Add(a, uint32(Q&X<<(uint(Y)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(N)+12)) = bS ^ (bT ^ (bU ^ (bV ^ bW)))
		dV = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = dV
		dW = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(i))) = dW
		dX = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = dX
		dY = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = dY
		dZ = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = dZ
		d0 = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = d0
		Z = b + 192
		aa = b + 80
		ab = b - -64
		bX = *(*int32)(unsafe.Add(a, uint32(ab)))
		ac = *(*int32)(unsafe.Add(a, uint32(aa)+12))
		ad = 22
		f = 1020
		bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ad)%32))&f)+uint32(_consts[91])))
		ae = *(*int32)(unsafe.Add(a, uint32(aa)+8))
		af = 14
		bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(af)%32))&f)+uint32(_consts[92])))
		ag = *(*int32)(unsafe.Add(a, uint32(aa)+4))
		ah = 6
		b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(ah)%32))&f)+uint32(_consts[93])))
		ai = *(*int32)(unsafe.Add(a, uint32(aa)))
		aj = 255
		ak = 2
		b1 = *(*int32)(unsafe.Add(a, uint32(ai&aj<<(uint(ak)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(Z))) = bX ^ (bY ^ (bZ ^ (b0 ^ b1)))
		b2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
		b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(ad)%32))&f)+uint32(_consts[91])))
		b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(af)%32))&f)+uint32(_consts[92])))
		b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(ah)%32))&f)+uint32(_consts[93])))
		b6 = *(*int32)(unsafe.Add(a, uint32(ag&aj<<(uint(ak)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(Z)+4)) = b2 ^ (b3 ^ (b4 ^ (b5 ^ b6)))
		b7 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
		b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(ad)%32))&f)+uint32(_consts[91])))
		b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(af)%32))&f)+uint32(_consts[92])))
		ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ah)%32))&f)+uint32(_consts[93])))
		cb = *(*int32)(unsafe.Add(a, uint32(ae&aj<<(uint(ak)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(Z)+8)) = b7 ^ (b8 ^ (b9 ^ (ca ^ cb)))
		cc = *(*int32)(unsafe.Add(a, uint32(ab)+12))
		cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(ad)%32))&f)+uint32(_consts[91])))
		ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(af)%32))&f)+uint32(_consts[92])))
		cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(ah)%32))&f)+uint32(_consts[93])))
		cg = *(*int32)(unsafe.Add(a, uint32(ac&aj<<(uint(ak)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cc ^ (cd ^ (ce ^ (cf ^ cg)))
		d1 = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = d1
		d2 = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(k))) = d2
		d3 = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = d3
		d4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = d4
		d5 = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = d5
		d6 = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = d6
		al = b + 192
		am = b + 48
		an = b + 32
		ch = *(*int32)(unsafe.Add(a, uint32(an)))
		ao = *(*int32)(unsafe.Add(a, uint32(am)+12))
		ap = 22
		g = 1020
		ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(ap)%32))&g)+uint32(_consts[91])))
		aq = *(*int32)(unsafe.Add(a, uint32(am)+8))
		ar = 14
		cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(ar)%32))&g)+uint32(_consts[92])))
		as = *(*int32)(unsafe.Add(a, uint32(am)+4))
		at = 6
		ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(at)%32))&g)+uint32(_consts[93])))
		au = *(*int32)(unsafe.Add(a, uint32(am)))
		av = 255
		aw = 2
		cl = *(*int32)(unsafe.Add(a, uint32(au&av<<(uint(aw)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(al))) = ch ^ (ci ^ (cj ^ (ck ^ cl)))
		cm = *(*int32)(unsafe.Add(a, uint32(an)+4))
		cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(ap)%32))&g)+uint32(_consts[91])))
		co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(ar)%32))&g)+uint32(_consts[92])))
		cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(at)%32))&g)+uint32(_consts[93])))
		cq = *(*int32)(unsafe.Add(a, uint32(as&av<<(uint(aw)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(al)+4)) = cm ^ (cn ^ (co ^ (cp ^ cq)))
		cr = *(*int32)(unsafe.Add(a, uint32(an)+8))
		cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(ap)%32))&g)+uint32(_consts[91])))
		ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(ar)%32))&g)+uint32(_consts[92])))
		cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(at)%32))&g)+uint32(_consts[93])))
		cv = *(*int32)(unsafe.Add(a, uint32(aq&av<<(uint(aw)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(al)+8)) = cr ^ (cs ^ (ct ^ (cu ^ cv)))
		cw = *(*int32)(unsafe.Add(a, uint32(an)+12))
		cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(ap)%32))&g)+uint32(_consts[91])))
		cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(ar)%32))&g)+uint32(_consts[92])))
		cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(at)%32))&g)+uint32(_consts[93])))
		cA = *(*int32)(unsafe.Add(a, uint32(ao&av<<(uint(aw)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(al)+12)) = cw ^ (cx ^ (cy ^ (cz ^ cA)))
		d7 = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = d7
		d8 = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(j))) = d8
		d9 = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d9
		ea = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = ea
		eb = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b))) = eb
		ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = ec
		ax = b + 192
		ay = b + 16
		cB = *(*int32)(unsafe.Add(a, uint32(b)))
		az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
		aA = 22
		h = 1020
		cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aA)%32))&h)+uint32(_consts[91])))
		aB = *(*int32)(unsafe.Add(a, uint32(ay)+8))
		aC = 14
		cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aC)%32))&h)+uint32(_consts[92])))
		aD = *(*int32)(unsafe.Add(a, uint32(ay)+4))
		aE = 6
		cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aE)%32))&h)+uint32(_consts[93])))
		aF = *(*int32)(unsafe.Add(a, uint32(ay)))
		aG = 255
		aH = 2
		cF = *(*int32)(unsafe.Add(a, uint32(aF&aG<<(uint(aH)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(ax))) = cB ^ (cC ^ (cD ^ (cE ^ cF)))
		cG = *(*int32)(unsafe.Add(a, uint32(b)+4))
		cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aA)%32))&h)+uint32(_consts[91])))
		cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aC)%32))&h)+uint32(_consts[92])))
		cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aE)%32))&h)+uint32(_consts[93])))
		cK = *(*int32)(unsafe.Add(a, uint32(aD&aG<<(uint(aH)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(ax)+4)) = cG ^ (cH ^ (cI ^ (cJ ^ cK)))
		cL = *(*int32)(unsafe.Add(a, uint32(b)+8))
		cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aA)%32))&h)+uint32(_consts[91])))
		cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aC)%32))&h)+uint32(_consts[92])))
		cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aE)%32))&h)+uint32(_consts[93])))
		cP = *(*int32)(unsafe.Add(a, uint32(aB&aG<<(uint(aH)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(ax)+8)) = cL ^ (cM ^ (cN ^ (cO ^ cP)))
		cQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
		cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aA)%32))&h)+uint32(_consts[91])))
		cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aC)%32))&h)+uint32(_consts[92])))
		cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aE)%32))&h)+uint32(_consts[93])))
		cU = *(*int32)(unsafe.Add(a, uint32(az&aG<<(uint(aH)%32))+uint32(_consts[94])))
		*(*int32)(unsafe.Add(a, uint32(ax)+12)) = cQ ^ (cR ^ (cS ^ (cT ^ cU)))
		cV = *(*int32)(unsafe.Add(a, uint32(b)+204))
		aI = aV ^ base.I32_wrap_i64(int64(uint64(l3)>>(uint(aT)%64))) ^ cV
		*(*int32)(unsafe.Add(a, uint32(l4)+12)) = aI
		cW = *(*int32)(unsafe.Add(a, uint32(b)+200))
		aJ = aX ^ base.I32_wrap_i64(l3)<<(uint(aM)%32) ^ cW
		*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aJ
		cX = *(*int32)(unsafe.Add(a, uint32(b)+196))
		aK = aW ^ base.I32_wrap_i64(int64(uint64(l2)>>(uint(aT)%64))) ^ cX
		*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aK
		cY = *(*int32)(unsafe.Add(a, uint32(b)+192))
		aL = aY ^ base.I32_wrap_i64(l2)<<(uint(aM)%32) ^ cY
		*(*int32)(unsafe.Add(a, uint32(l4))) = aL
		aO = aN - 1
		if aO != 0 {
			aN = aO
			continue
		}
		break
		break
	}
	switch l1 - 16 {
	case 0:
		cZ = *(*int32)(unsafe.Add(a, uint32(l4+16)))
		c0 = *(*int32)(unsafe.Add(a, uint32(l4+48)))
		c1 = *(*int32)(unsafe.Add(a, uint32(l4+32)))
		c2 = *(*int32)(unsafe.Add(a, uint32(l4+80)))
		c3 = *(*int32)(unsafe.Add(a, uint32(l4 - -64)))
		c4 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
		c5 = *(*int32)(unsafe.Add(a, uint32(l4+52)))
		c6 = *(*int32)(unsafe.Add(a, uint32(l4+36)))
		c7 = *(*int32)(unsafe.Add(a, uint32(l4+84)))
		c8 = *(*int32)(unsafe.Add(a, uint32(l4+68)))
		c9 = *(*int32)(unsafe.Add(a, uint32(l4+24)))
		da = *(*int32)(unsafe.Add(a, uint32(l4+56)))
		db = *(*int32)(unsafe.Add(a, uint32(l4+40)))
		dc = *(*int32)(unsafe.Add(a, uint32(l4+88)))
		dd = *(*int32)(unsafe.Add(a, uint32(l4+72)))
		de = *(*int32)(unsafe.Add(a, uint32(l4+28)))
		df = *(*int32)(unsafe.Add(a, uint32(l4+60)))
		dg = *(*int32)(unsafe.Add(a, uint32(l4+44)))
		dh = *(*int32)(unsafe.Add(a, uint32(l4+92)))
		di = *(*int32)(unsafe.Add(a, uint32(l4+76)))
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = de ^ (df ^ (dg ^ (dh ^ di))) ^ aI
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = c9 ^ (da ^ (db ^ (dc ^ dd))) ^ aJ
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = c4 ^ (c5 ^ (c6 ^ (c7 ^ c8))) ^ aK
		*(*int32)(unsafe.Add(a, uint32(l0))) = cZ ^ (c0 ^ (c1 ^ (c2 ^ c3))) ^ aL
	default:
		if l1 == 0 {
		} else {
			base.MemoryFill(m, l0, int32(0), l1)
		}
	case 16:
		dj = *(*int32)(unsafe.Add(a, uint32(l4+32)))
		aP = 16
		dk = *(*int32)(unsafe.Add(a, uint32(l4+aP)))
		dl = *(*int32)(unsafe.Add(a, uint32(l4+36)))
		aQ = 20
		dm = *(*int32)(unsafe.Add(a, uint32(l4+aQ)))
		dn = *(*int32)(unsafe.Add(a, uint32(l4+40)))
		aR = 24
		do = *(*int32)(unsafe.Add(a, uint32(l4+aR)))
		dp = *(*int32)(unsafe.Add(a, uint32(l4+44)))
		aS = 28
		dq = *(*int32)(unsafe.Add(a, uint32(l4+aS)))
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = dp ^ dq ^ aI
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = dn ^ do ^ aJ
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = dl ^ dm ^ aK
		*(*int32)(unsafe.Add(a, uint32(l0))) = dj ^ dk ^ aL
		dr = *(*int32)(unsafe.Add(a, uint32(l4+48)))
		ds = *(*int32)(unsafe.Add(a, uint32(l4+80)))
		dt = *(*int32)(unsafe.Add(a, uint32(l4 - -64)))
		du = *(*int32)(unsafe.Add(a, uint32(l4+52)))
		dv = *(*int32)(unsafe.Add(a, uint32(l4+84)))
		dw = *(*int32)(unsafe.Add(a, uint32(l4+68)))
		dx = *(*int32)(unsafe.Add(a, uint32(l4+56)))
		dy = *(*int32)(unsafe.Add(a, uint32(l4+88)))
		dz = *(*int32)(unsafe.Add(a, uint32(l4+72)))
		dA = *(*int32)(unsafe.Add(a, uint32(l4+60)))
		dB = *(*int32)(unsafe.Add(a, uint32(l4+92)))
		dC = *(*int32)(unsafe.Add(a, uint32(l4+76)))
		*(*int32)(unsafe.Add(a, uint32(l0+aS))) = dA ^ (dB ^ dC)
		*(*int32)(unsafe.Add(a, uint32(l0+aR))) = dx ^ (dy ^ dz)
		*(*int32)(unsafe.Add(a, uint32(l0+aQ))) = du ^ (dv ^ dw)
		*(*int32)(unsafe.Add(a, uint32(l0+aP))) = dr ^ (ds ^ dt)
	}
	m.G0 = b + 224
	return
}
func Fn27436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var gr, b, da, A, db, dc, bU, dd, bV, de, df, dg, dh, bW, bX, bY int32
	var di, B, dj, dk, bZ, dl, b0, dm, dn, do, dp, b1, b2, dq, C, dr int32
	var ds, b3, dt, b4, du, dv, dw, dx, b5, b6, dy, a8, dz, a9, dA, b7 int32
	var dB, ba, dC, b8, dD, bb, dE, dF, dG, dH, dI, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, dJ, dK, gs, gt, gu, gv, gw, gx, gy, gz, gA int32
	var gB, dL, dM, dN, dO, dP, dQ, dR, dS, dT, cj, bc, c, d, ad, bd int32
	var gC, ck, gD, be, ae, dU, gE, bf, gF, af, gG, ag, cl, gH, dV, gI int32
	var dW, gJ, dX, ah, gK, cm, gL, cn, gM, dY, ai, co, gN, gO, gP, aj int32
	var gQ, gR, gS, ak, gT, gU, gV, al, gW, dZ, gX, gY, am, gZ, g0, g1 int32
	var bg, g2, g3, g4, g5, d0, g6, j, cp, bh, g7, g8, g9, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, d1, hj, d2, d3, cq, d4, d5, d6, cr, d7 int32
	var d8, d9, cs, ea, ct, eb, ec, cu, bi, e, f, an, bj, hk, cv, hl int32
	var bk, ao, ed, hm, bl, hn, ap, ho, aq, cw, hp, ee, hq, ef, hr, eg int32
	var ar, hs, cx, ht, cy, hu, eh, as, cz, hv, hw, hx, at, hy, hz, hA int32
	var au, hB, hC, hD, av, hE, ei, hF, hG, aw, hH, hI, hJ, bm, hK, hL int32
	var hM, hN, ej, hO, k, cA, bn, hP, hQ, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, ek, h1, el, em, en, cB, eo, ep, eq, cC, er, es, et int32
	var cD, eu, cE, ev, ew, cF, bo, g, h, ax, bp, h2, cG, h3, bq, ay int32
	var ex, h4, br, h5, az, h6, aA, cH, h7, ey, h8, ez, h9, eA, aB, ia int32
	var cI, ib, cJ, ic, eB, aC, cK, id, ie, ig, aD, ih, ii, ij, aE, ik int32
	var il, im, aF, in, eC, io, ip, aG, iq, ir, is, bs, it, iu, iv, iw int32
	var eD, ix, l, cL, bt, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, eE, iK, cM, bu, eF, cN, bv, eG, eH, bw, eI, cO, bx, eJ, eK int32
	var by, eL, cP, bz, eM, bA, eN, bB, eO, eP, iL, iM, iN, iO, iP, iQ int32
	var iR, iS, iT, bC, n, eQ, iU, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var W, eR, eS, eT, eU, eV, eW, eX, eY, cQ, cR, o, p, aH, cS, iV int32
	var eZ, iW, cT, aI, iX, cU, iY, bM, iZ, aJ, e0, i0, i1, i2, aK, i3 int32
	var e1, i4, e2, i5, aL, e3, i6, i7, i8, aM, i9, ja, jb, aN, jc, jd int32
	var je, aO, jf, jg, jh, aP, ji, jj, jk, bN, jl, jm, jn, jo, i, jp int32
	var q int32
	var D, cV, E, X, Y, r, J, s, K, bO, t, cW, bP, aQ, aR, cX int64
	var e4, L, e5, N, e6, aS, e7, aT, e8, e9, aU, jq, fa, cY, cZ, fb int64
	var fc, fd, fe, ff, fg, fh, jr, fi, fj, aV, js, fk, fl, jt, fm, fn int64
	var fo, ju, fp, fq, fr, jv, jw, fs, ft, jx, fu, fv, jy, jz, F, c0 int64
	var G, Z, aa, u, O, v, P, bQ, w, c1, bR, aW, aX, c2, fw, Q int64
	var fx, R, fy, aY, fz, aZ, fA, fB, a0, jA, fC, c3, c4, fD, fE, fF int64
	var fG, fH, fI, fJ, jB, fK, fL, a1, jC, fM, fN, jD, fO, fP, fQ, jE int64
	var fR, fS, fT, jF, jG, fU, fV, jH, fW, fX, jI, jJ, H, c5, I, ab int64
	var ac, x, S, y, T, bS, z, c6, bT, a2, a3, c7, fY, U, fZ, V int64
	var f0, a4, f1, a5, f2, f3, a6, jK, f4, c8, c9, f5, f6, f7, f8, f9 int64
	var ga, gb, jL, gc, gd, a7, jM, ge, gf, jN, gg, gh, gi, jO, gj, gk int64
	var gl, jP, jQ, gm, gn, jR, gp, gq, jS, jT int64
	gr = m.G0
	b = gr - 320
	m.G0 = b
	da = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	A = 1
	D = base.I64_extend_i32_s(da << (uint(A) % 32))
	cV = base.I64_extend_i32_s(da)
	db = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	E = base.I64_extend_i32_s(db)
	dc = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	X = base.I64_extend_i32_s(dc << (uint(A) % 32))
	bU = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	Y = base.I64_extend_i32_s(bU << (uint(A) % 32))
	dd = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	r = base.I64_extend_i32_s(dd << (uint(A) % 32))
	bV = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	J = base.I64_extend_i32_s(bV)
	de = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = base.I64_extend_i32_s(de << (uint(A) % 32))
	df = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	dg = 19
	K = base.I64_extend_i32_s(df * dg)
	bO = base.I64_extend_i32_s(df)
	dh = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	bW = 38
	t = base.I64_extend_i32_s(dh * bW)
	bX = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	cW = base.I64_extend_i32_s(bX << (uint(A) % 32))
	bP = base.I64_extend_i32_s(bU)
	aQ = base.I64_extend_i32_s(dc)
	aR = base.I64_extend_i32_s(bX * bW)
	cX = base.I64_extend_i32_s(bX)
	e4 = r*D + aQ*aQ + s*E + aR*cX + K*base.I64_extend_i32_s(bV<<(uint(A)%32)) + t*Y
	L = 33554432
	e5 = e4 + L
	N = 26
	e6 = r*E + X*cV + bP*s + K*cW + t*J + e5>>(uint(N)%64)
	aS = 16777216
	e7 = e6 + aS
	aT = 25
	e8 = D*cV + E*X + Y*r + J*s + K*bO + t*cW + e7>>(uint(aT)%64)
	e9 = e8 + L
	aU = 4227858432
	jq = e8 - e9&aU
	*(*uint32)(unsafe.Add(a, uint32(b+264))) = uint32(jq)
	fa = base.I64_extend_i32_s(dd)
	cY = base.I64_extend_i32_s(bV * dg)
	cZ = base.I64_extend_i32_s(db << (uint(A) % 32))
	fb = base.I64_extend_i32_s(de)
	fc = base.I64_extend_i32_s(bU*bW)*bP + fb*fb + cY*cZ + D*aR + K*X + r*t
	fd = fc + L
	fe = Y*cY + s*fa + E*aR + K*D + t*aQ + fd>>(uint(N)%64)
	ff = fe + aS
	fg = s*aQ + r*fa + cY*J + Y*aR + K*cZ + t*D + ff>>(uint(aT)%64)
	fh = fg + L
	jr = fg - fh&aU
	*(*uint32)(unsafe.Add(a, uint32(b+248))) = uint32(jr)
	fi = X*bP + E*D + r*J + s*cX + t*bO + e9>>(uint(N)%64)
	fj = fi + aS
	aV = 4261412864
	js = fi - fj&aV
	*(*uint32)(unsafe.Add(a, uint32(b+268))) = uint32(js)
	fk = s*cV + r*aQ + J*aR + K*Y + t*E + fh>>(uint(N)%64)
	fl = fk + aS
	jt = fk - fl&aV
	*(*uint32)(unsafe.Add(a, uint32(b+252))) = uint32(jt)
	fm = base.I64_extend_i32_s(dh)
	fn = J*X + E*E + D*Y + r*cW + s*bO + t*fm + fj>>(uint(aT)%64)
	fo = fn + L
	ju = fn - fo&aU
	*(*uint32)(unsafe.Add(a, uint32(b+272))) = uint32(ju)
	fp = -67108864
	fq = e4 - e5&fp + fl>>(uint(aT)%64)
	fr = fq + L
	jv = e6 - e7&aV + int64(uint64(fr)>>(uint(N)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+260))) = uint32(jv)
	jw = fq - fr&aU
	*(*uint32)(unsafe.Add(a, uint32(b+256))) = uint32(jw)
	fs = D*J + bP*cZ + X*cX + r*bO + s*fm + fo>>(uint(N)%64)
	ft = fs + aS
	jx = fs - ft&aV
	*(*uint32)(unsafe.Add(a, uint32(b+276))) = uint32(jx)
	fu = fc - fd&fp + ft>>(uint(aT)%64)*19
	fv = fu + L
	jy = fe - ff&aV + int64(uint64(fv)>>(uint(N)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+244))) = uint32(jy)
	jz = fu - fv&aU
	*(*uint32)(unsafe.Add(a, uint32(b+240))) = uint32(jz)
	bY = b + 240
	Fn27416(m, bY, bY, l2)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(b+252)))
	B = 1
	F = base.I64_extend_i32_s(di << (uint(B) % 32))
	c0 = base.I64_extend_i32_s(di)
	dj = *(*int32)(unsafe.Add(a, uint32(b+256)))
	G = base.I64_extend_i32_s(dj)
	dk = *(*int32)(unsafe.Add(a, uint32(b+248)))
	Z = base.I64_extend_i32_s(dk << (uint(B) % 32))
	bZ = *(*int32)(unsafe.Add(a, uint32(b+260)))
	aa = base.I64_extend_i32_s(bZ << (uint(B) % 32))
	dl = *(*int32)(unsafe.Add(a, uint32(b+244)))
	u = base.I64_extend_i32_s(dl << (uint(B) % 32))
	b0 = *(*int32)(unsafe.Add(a, uint32(b+264)))
	O = base.I64_extend_i32_s(b0)
	dm = *(*int32)(unsafe.Add(a, uint32(bY)))
	v = base.I64_extend_i32_s(dm << (uint(B) % 32))
	dn = *(*int32)(unsafe.Add(a, uint32(b+272)))
	do = 19
	P = base.I64_extend_i32_s(dn * do)
	bQ = base.I64_extend_i32_s(dn)
	dp = *(*int32)(unsafe.Add(a, uint32(b+276)))
	b1 = 38
	w = base.I64_extend_i32_s(dp * b1)
	b2 = *(*int32)(unsafe.Add(a, uint32(b+268)))
	c1 = base.I64_extend_i32_s(b2 << (uint(B) % 32))
	bR = base.I64_extend_i32_s(bZ)
	aW = base.I64_extend_i32_s(dk)
	aX = base.I64_extend_i32_s(b2 * b1)
	c2 = base.I64_extend_i32_s(b2)
	fw = u*F + aW*aW + v*G + aX*c2 + P*base.I64_extend_i32_s(b0<<(uint(B)%32)) + w*aa
	Q = 33554432
	fx = fw + Q
	R = 26
	fy = u*G + Z*c0 + bR*v + P*c1 + w*O + fx>>(uint(R)%64)
	aY = 16777216
	fz = fy + aY
	aZ = 25
	fA = F*c0 + G*Z + aa*u + O*v + P*bQ + w*c1 + fz>>(uint(aZ)%64)
	fB = fA + Q
	a0 = 4227858432
	jA = fA - fB&a0
	*(*uint32)(unsafe.Add(a, uint32(l0+24))) = uint32(jA)
	fC = base.I64_extend_i32_s(dl)
	c3 = base.I64_extend_i32_s(b0 * do)
	c4 = base.I64_extend_i32_s(dj << (uint(B) % 32))
	fD = base.I64_extend_i32_s(dm)
	fE = base.I64_extend_i32_s(bZ*b1)*bR + fD*fD + c3*c4 + F*aX + P*Z + u*w
	fF = fE + Q
	fG = aa*c3 + v*fC + G*aX + P*F + w*aW + fF>>(uint(R)%64)
	fH = fG + aY
	fI = v*aW + u*fC + c3*O + aa*aX + P*c4 + w*F + fH>>(uint(aZ)%64)
	fJ = fI + Q
	jB = fI - fJ&a0
	*(*uint32)(unsafe.Add(a, uint32(l0+8))) = uint32(jB)
	fK = Z*bR + G*F + u*O + v*c2 + w*bQ + fB>>(uint(R)%64)
	fL = fK + aY
	a1 = 4261412864
	jC = fK - fL&a1
	*(*uint32)(unsafe.Add(a, uint32(l0+28))) = uint32(jC)
	fM = v*c0 + u*aW + O*aX + P*aa + w*G + fJ>>(uint(R)%64)
	fN = fM + aY
	jD = fM - fN&a1
	*(*uint32)(unsafe.Add(a, uint32(l0+12))) = uint32(jD)
	fO = base.I64_extend_i32_s(dp)
	fP = O*Z + G*G + F*aa + u*c1 + v*bQ + w*fO + fL>>(uint(aZ)%64)
	fQ = fP + Q
	jE = fP - fQ&a0
	*(*uint32)(unsafe.Add(a, uint32(l0+32))) = uint32(jE)
	fR = -67108864
	fS = fw - fx&fR + fN>>(uint(aZ)%64)
	fT = fS + Q
	jF = fy - fz&a1 + int64(uint64(fT)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+20))) = uint32(jF)
	jG = fS - fT&a0
	*(*uint32)(unsafe.Add(a, uint32(l0+16))) = uint32(jG)
	fU = F*O + bR*c4 + Z*c2 + u*bQ + v*fO + fQ>>(uint(R)%64)
	fV = fU + aY
	jH = fU - fV&a1
	*(*uint32)(unsafe.Add(a, uint32(l0+36))) = uint32(jH)
	fW = fE - fF&fR + fV>>(uint(aZ)%64)*19
	fX = fW + Q
	jI = fG - fH&a1 + int64(uint64(fX)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+4))) = uint32(jI)
	jJ = fW - fX&a0
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(jJ)
	Fn27416(m, l0, l0, l2)
	a = m.M
	Fn27416(m, l0, l0, l1)
	a = m.M
	Fn27418(m, l0, l0)
	a = m.M
	Fn27416(m, l0, l0, b+240)
	a = m.M
	Fn27416(m, l0, l0, l1)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	C = 1
	H = base.I64_extend_i32_s(dq << (uint(C) % 32))
	c5 = base.I64_extend_i32_s(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	I = base.I64_extend_i32_s(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = base.I64_extend_i32_s(ds << (uint(C) % 32))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ac = base.I64_extend_i32_s(b3 << (uint(C) % 32))
	dt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = base.I64_extend_i32_s(dt << (uint(C) % 32))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	S = base.I64_extend_i32_s(b4)
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = base.I64_extend_i32_s(du << (uint(C) % 32))
	dv = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	dw = 19
	T = base.I64_extend_i32_s(dv * dw)
	bS = base.I64_extend_i32_s(dv)
	dx = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	b5 = 38
	z = base.I64_extend_i32_s(dx * b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c6 = base.I64_extend_i32_s(b6 << (uint(C) % 32))
	bT = base.I64_extend_i32_s(b3)
	a2 = base.I64_extend_i32_s(ds)
	a3 = base.I64_extend_i32_s(b6 * b5)
	c7 = base.I64_extend_i32_s(b6)
	fY = x*H + a2*a2 + y*I + a3*c7 + T*base.I64_extend_i32_s(b4<<(uint(C)%32)) + z*ac
	U = 33554432
	fZ = fY + U
	V = 26
	f0 = x*I + ab*c5 + bT*y + T*c6 + z*S + fZ>>(uint(V)%64)
	a4 = 16777216
	f1 = f0 + a4
	a5 = 25
	f2 = H*c5 + I*ab + ac*x + S*y + T*bS + z*c6 + f1>>(uint(a5)%64)
	f3 = f2 + U
	a6 = 4227858432
	jK = f2 - f3&a6
	*(*uint32)(unsafe.Add(a, uint32(b+216))) = uint32(jK)
	f4 = base.I64_extend_i32_s(dt)
	c8 = base.I64_extend_i32_s(b4 * dw)
	c9 = base.I64_extend_i32_s(dr << (uint(C) % 32))
	f5 = base.I64_extend_i32_s(du)
	f6 = base.I64_extend_i32_s(b3*b5)*bT + f5*f5 + c8*c9 + H*a3 + T*ab + x*z
	f7 = f6 + U
	f8 = ac*c8 + y*f4 + I*a3 + T*H + z*a2 + f7>>(uint(V)%64)
	f9 = f8 + a4
	ga = y*a2 + x*f4 + c8*S + ac*a3 + T*c9 + z*H + f9>>(uint(a5)%64)
	gb = ga + U
	jL = ga - gb&a6
	*(*uint32)(unsafe.Add(a, uint32(b+200))) = uint32(jL)
	gc = ab*bT + I*H + x*S + y*c7 + z*bS + f3>>(uint(V)%64)
	gd = gc + a4
	a7 = 4261412864
	jM = gc - gd&a7
	*(*uint32)(unsafe.Add(a, uint32(b+220))) = uint32(jM)
	ge = y*c5 + x*a2 + S*a3 + T*ac + z*I + gb>>(uint(V)%64)
	gf = ge + a4
	jN = ge - gf&a7
	*(*uint32)(unsafe.Add(a, uint32(b+204))) = uint32(jN)
	gg = base.I64_extend_i32_s(dx)
	gh = S*ab + I*I + H*ac + x*c6 + y*bS + z*gg + gd>>(uint(a5)%64)
	gi = gh + U
	jO = gh - gi&a6
	*(*uint32)(unsafe.Add(a, uint32(b+224))) = uint32(jO)
	gj = -67108864
	gk = fY - fZ&gj + gf>>(uint(a5)%64)
	gl = gk + U
	jP = f0 - f1&a7 + int64(uint64(gl)>>(uint(V)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+212))) = uint32(jP)
	jQ = gk - gl&a6
	*(*uint32)(unsafe.Add(a, uint32(b+208))) = uint32(jQ)
	gm = H*S + bT*c9 + ab*c7 + x*bS + y*gg + gi>>(uint(V)%64)
	gn = gm + a4
	jR = gm - gn&a7
	*(*uint32)(unsafe.Add(a, uint32(b+228))) = uint32(jR)
	gp = f6 - f7&gj + gn>>(uint(a5)%64)*19
	gq = gp + U
	jS = f8 - f9&a7 + int64(uint64(gq)>>(uint(V)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+196))) = uint32(jS)
	jT = gp - gq&a6
	*(*uint32)(unsafe.Add(a, uint32(b+192))) = uint32(jT)
	dy = b + 192
	Fn27416(m, dy, dy, l2)
	a = m.M
	a8 = 4
	dz = *(*int32)(unsafe.Add(a, uint32(l1+a8)))
	a9 = 8
	dA = *(*int32)(unsafe.Add(a, uint32(l1+a9)))
	b7 = 12
	dB = *(*int32)(unsafe.Add(a, uint32(l1+b7)))
	ba = 16
	dC = *(*int32)(unsafe.Add(a, uint32(l1+ba)))
	b8 = 20
	dD = *(*int32)(unsafe.Add(a, uint32(l1+b8)))
	bb = 24
	dE = *(*int32)(unsafe.Add(a, uint32(l1+bb)))
	dF = 28
	dG = *(*int32)(unsafe.Add(a, uint32(l1+dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	dI = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+212))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dJ = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ci - dJ
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ch - dH
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cg - dG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cf - dE
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ce - dD
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cd - dC
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cc - dB
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cb - dA
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca - dz
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b9 - dI
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci + dJ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ch + dH
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg + dG
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cf + dE
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ce + dD
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd + dC
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc + dB
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cb + dA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dz + ca
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9 + dI
	dK = 24422896
	Fn27416(m, b+48, l1, dK)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ci + gs
	gt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ch + gt
	gu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cg + gu
	gv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cf + gv
	gw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce + gw
	gx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd + gx
	gy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc + gy
	gz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb + gz
	gA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca + gA
	gB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9 + gB
	dL = *(*int32)(unsafe.Add(a, uint32(b+176)))
	dM = *(*int32)(unsafe.Add(a, uint32(b+172)))
	dN = *(*int32)(unsafe.Add(a, uint32(b+168)))
	dO = *(*int32)(unsafe.Add(a, uint32(b+164)))
	dP = *(*int32)(unsafe.Add(a, uint32(b+160)))
	dQ = *(*int32)(unsafe.Add(a, uint32(b+156)))
	dR = *(*int32)(unsafe.Add(a, uint32(b+152)))
	dS = *(*int32)(unsafe.Add(a, uint32(b+148)))
	dT = *(*int32)(unsafe.Add(a, uint32(b+144)))
	cj = *(*int32)(unsafe.Add(a, uint32(b+180)))
	bc = 19
	c = 25
	d = 26
	ad = ((dL+(dM+(dN+(dO+(dP+(dQ+(dR+(dS+(dT+int32(uint32(cj*bc+16777216)>>(uint(c)%32)))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32)+cj)>>(uint(c)%32)*bc + dT
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ad)
	bd = 2
	gC = int32(uint32(ad) >> (uint(ba) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+bd))) = uint8(gC)
	ck = 1
	gD = int32(uint32(ad) >> (uint(a9) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+ck))) = uint8(gD)
	be = 5
	ae = dS + ad>>(uint(d)%32)
	dU = 14
	gE = int32(uint32(ae) >> (uint(dU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+be))) = uint8(gE)
	bf = 6
	gF = int32(uint32(ae) >> (uint(bf) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+a8))) = uint8(gF)
	af = 3
	gG = int32(uint32(ad)>>(uint(bb)%32))&af | ae<<(uint(bd)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+af))) = uint8(gG)
	ag = dR + ae>>(uint(c)%32)
	cl = 13
	gH = int32(uint32(ag) >> (uint(cl) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+a9))) = uint8(gH)
	dV = 7
	gI = int32(uint32(ag) >> (uint(be) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+dV))) = uint8(gI)
	dW = 22
	gJ = ag<<(uint(af)%32) | int32(uint32(ae&29360128)>>(uint(dW)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+bf))) = uint8(gJ)
	dX = 11
	ah = dQ + ag>>(uint(d)%32)
	gK = int32(uint32(ah) >> (uint(dX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+dX))) = uint8(gK)
	cm = 10
	gL = int32(uint32(ah) >> (uint(af) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cm))) = uint8(gL)
	cn = 21
	gM = ah<<(uint(be)%32) | int32(uint32(ag&65011712)>>(uint(cn)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+9))) = uint8(gM)
	dY = 15
	ai = dP + ah>>(uint(c)%32)
	co = 18
	gN = int32(uint32(ai) >> (uint(co) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+dY))) = uint8(gN)
	gO = int32(uint32(ai) >> (uint(cm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+dU))) = uint8(gO)
	gP = int32(uint32(ai) >> (uint(bd) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cl))) = uint8(gP)
	aj = dO + ai>>(uint(d)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+ba))) = uint8(aj)
	gQ = ai<<(uint(bf)%32) | int32(uint32(ah&33030144)>>(uint(bc)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+b7))) = uint8(gQ)
	gR = int32(uint32(aj) >> (uint(ba) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+co))) = uint8(gR)
	gS = int32(uint32(aj) >> (uint(a9) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(gS)
	ak = dN + aj>>(uint(c)%32)
	gT = int32(uint32(ak) >> (uint(dY) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cn))) = uint8(gT)
	gU = int32(uint32(ak) >> (uint(dV) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+b8))) = uint8(gU)
	gV = int32(uint32(aj)>>(uint(bb)%32))&ck | ak<<(uint(ck)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+bc))) = uint8(gV)
	al = dM + ak>>(uint(d)%32)
	gW = int32(uint32(al) >> (uint(cl) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+bb))) = uint8(gW)
	dZ = 23
	gX = int32(uint32(al) >> (uint(be) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+dZ))) = uint8(gX)
	gY = al<<(uint(af)%32) | int32(uint32(ak&58720256)>>(uint(dZ)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+dW))) = uint8(gY)
	am = dL + al>>(uint(c)%32)
	gZ = int32(uint32(am) >> (uint(b7) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(gZ)
	g0 = int32(uint32(am) >> (uint(a8) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(g0)
	g1 = am<<(uint(a8)%32) | int32(uint32(al&31457280)>>(uint(cn)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(g1)
	bg = cj + am>>(uint(d)%32)
	g2 = int32(uint32(bg) >> (uint(cm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+30))) = uint8(g2)
	g3 = int32(uint32(bg) >> (uint(bd) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(g3)
	g4 = int32(uint32(bg&33292288) >> (uint(co) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+31))) = uint8(g4)
	g5 = bg<<(uint(bf)%32) | int32(uint32(am&66060288)>>(uint(b8)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+dF))) = uint8(g5)
	d0 = 0
	g6 = m.G0
	j = g6 - 16
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(d0)
	cp = d0
	for {
		bh = b + cp
		g7 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
		g8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
		g9 = g7 | g8
		*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(g9)
		ha = int32(*(*uint8)(unsafe.Add(a, uint32(bh+1))))
		hb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
		hc = ha | hb
		*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(hc)
		hd = int32(*(*uint8)(unsafe.Add(a, uint32(bh+2))))
		he = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
		hf = hd | he
		*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(hf)
		hg = int32(*(*uint8)(unsafe.Add(a, uint32(bh+3))))
		hh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
		hi = hg | hh
		*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(hi)
		d1 = cp + 4
		if 32 != d1 {
			cp = d1
			continue
		}
		break
		break
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	d2 = *(*int32)(unsafe.Add(a, uint32(b+128)))
	d3 = *(*int32)(unsafe.Add(a, uint32(b+124)))
	cq = 24
	d4 = *(*int32)(unsafe.Add(a, uint32(b+120)))
	d5 = 20
	d6 = *(*int32)(unsafe.Add(a, uint32(b+116)))
	cr = 16
	d7 = *(*int32)(unsafe.Add(a, uint32(b+112)))
	d8 = 12
	d9 = *(*int32)(unsafe.Add(a, uint32(b+108)))
	cs = 8
	ea = *(*int32)(unsafe.Add(a, uint32(b+104)))
	ct = 4
	eb = *(*int32)(unsafe.Add(a, uint32(b+100)))
	ec = *(*int32)(unsafe.Add(a, uint32(b+96)))
	cu = *(*int32)(unsafe.Add(a, uint32(b+132)))
	bi = 19
	e = 25
	f = 26
	an = ((d2+(d3+(d4+(d6+(d7+(d9+(ea+(eb+(ec+int32(uint32(cu*bi+16777216)>>(uint(e)%32)))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32)+cu)>>(uint(e)%32)*bi + ec
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(an)
	bj = 2
	hk = int32(uint32(an) >> (uint(cr) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+bj))) = uint8(hk)
	cv = 1
	hl = int32(uint32(an) >> (uint(cs) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cv))) = uint8(hl)
	bk = 5
	ao = eb + an>>(uint(f)%32)
	ed = 14
	hm = int32(uint32(ao) >> (uint(ed) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+bk))) = uint8(hm)
	bl = 6
	hn = int32(uint32(ao) >> (uint(bl) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+ct))) = uint8(hn)
	ap = 3
	ho = int32(uint32(an)>>(uint(cq)%32))&ap | ao<<(uint(bj)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+ap))) = uint8(ho)
	aq = ea + ao>>(uint(e)%32)
	cw = 13
	hp = int32(uint32(aq) >> (uint(cw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cs))) = uint8(hp)
	ee = 7
	hq = int32(uint32(aq) >> (uint(bk) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+ee))) = uint8(hq)
	ef = 22
	hr = aq<<(uint(ap)%32) | int32(uint32(ao&29360128)>>(uint(ef)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+bl))) = uint8(hr)
	eg = 11
	ar = d9 + aq>>(uint(f)%32)
	hs = int32(uint32(ar) >> (uint(eg) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+eg))) = uint8(hs)
	cx = 10
	ht = int32(uint32(ar) >> (uint(ap) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cx))) = uint8(ht)
	cy = 21
	hu = ar<<(uint(bk)%32) | int32(uint32(aq&65011712)>>(uint(cy)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+9))) = uint8(hu)
	eh = 15
	as = d7 + ar>>(uint(e)%32)
	cz = 18
	hv = int32(uint32(as) >> (uint(cz) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+eh))) = uint8(hv)
	hw = int32(uint32(as) >> (uint(cx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+ed))) = uint8(hw)
	hx = int32(uint32(as) >> (uint(bj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cw))) = uint8(hx)
	at = d6 + as>>(uint(f)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+cr))) = uint8(at)
	hy = as<<(uint(bl)%32) | int32(uint32(ar&33030144)>>(uint(bi)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+d8))) = uint8(hy)
	hz = int32(uint32(at) >> (uint(cr) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cz))) = uint8(hz)
	hA = int32(uint32(at) >> (uint(cs) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(hA)
	au = d4 + at>>(uint(e)%32)
	hB = int32(uint32(au) >> (uint(eh) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cy))) = uint8(hB)
	hC = int32(uint32(au) >> (uint(ee) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+d5))) = uint8(hC)
	hD = int32(uint32(at)>>(uint(cq)%32))&cv | au<<(uint(cv)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+bi))) = uint8(hD)
	av = d3 + au>>(uint(f)%32)
	hE = int32(uint32(av) >> (uint(cw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cq))) = uint8(hE)
	ei = 23
	hF = int32(uint32(av) >> (uint(bk) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+ei))) = uint8(hF)
	hG = av<<(uint(ap)%32) | int32(uint32(au&58720256)>>(uint(ei)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+ef))) = uint8(hG)
	aw = d2 + av>>(uint(e)%32)
	hH = int32(uint32(aw) >> (uint(d8) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(hH)
	hI = int32(uint32(aw) >> (uint(ct) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(hI)
	hJ = aw<<(uint(ct)%32) | int32(uint32(av&31457280)>>(uint(cy)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(hJ)
	bm = cu + aw>>(uint(f)%32)
	hK = int32(uint32(bm) >> (uint(cx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+30))) = uint8(hK)
	hL = int32(uint32(bm) >> (uint(bj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(hL)
	hM = int32(uint32(bm&33292288) >> (uint(cz) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+31))) = uint8(hM)
	hN = bm<<(uint(bl)%32) | int32(uint32(aw&66060288)>>(uint(d5)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+28))) = uint8(hN)
	ej = 0
	hO = m.G0
	k = hO - 16
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(ej)
	cA = ej
	for {
		bn = b + cA
		hP = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
		hQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
		hR = hP | hQ
		*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(hR)
		hS = int32(*(*uint8)(unsafe.Add(a, uint32(bn+1))))
		hT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
		hU = hS | hT
		*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(hU)
		hV = int32(*(*uint8)(unsafe.Add(a, uint32(bn+2))))
		hW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
		hX = hV | hW
		*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(hX)
		hY = int32(*(*uint8)(unsafe.Add(a, uint32(bn+3))))
		hZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
		h0 = hY | hZ
		*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(h0)
		ek = cA + 4
		if 32 != ek {
			cA = ek
			continue
		}
		break
		break
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	el = int32(uint32(h1-1) >> 31)
	em = *(*int32)(unsafe.Add(a, uint32(b+80)))
	en = *(*int32)(unsafe.Add(a, uint32(b+76)))
	cB = 24
	eo = *(*int32)(unsafe.Add(a, uint32(b+72)))
	ep = 20
	eq = *(*int32)(unsafe.Add(a, uint32(b+68)))
	cC = 16
	er = *(*int32)(unsafe.Add(a, uint32(b+64)))
	es = 12
	et = *(*int32)(unsafe.Add(a, uint32(b+60)))
	cD = 8
	eu = *(*int32)(unsafe.Add(a, uint32(b+56)))
	cE = 4
	ev = *(*int32)(unsafe.Add(a, uint32(b+52)))
	ew = *(*int32)(unsafe.Add(a, uint32(b+48)))
	cF = *(*int32)(unsafe.Add(a, uint32(b+84)))
	bo = 19
	g = 25
	h = 26
	ax = ((em+(en+(eo+(eq+(er+(et+(eu+(ev+(ew+int32(uint32(cF*bo+16777216)>>(uint(g)%32)))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32)+cF)>>(uint(g)%32)*bo + ew
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ax)
	bp = 2
	h2 = int32(uint32(ax) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+bp))) = uint8(h2)
	cG = 1
	h3 = int32(uint32(ax) >> (uint(cD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cG))) = uint8(h3)
	bq = 5
	ay = ev + ax>>(uint(h)%32)
	ex = 14
	h4 = int32(uint32(ay) >> (uint(ex) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+bq))) = uint8(h4)
	br = 6
	h5 = int32(uint32(ay) >> (uint(br) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cE))) = uint8(h5)
	az = 3
	h6 = int32(uint32(ax)>>(uint(cB)%32))&az | ay<<(uint(bp)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+az))) = uint8(h6)
	aA = eu + ay>>(uint(g)%32)
	cH = 13
	h7 = int32(uint32(aA) >> (uint(cH) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cD))) = uint8(h7)
	ey = 7
	h8 = int32(uint32(aA) >> (uint(bq) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+ey))) = uint8(h8)
	ez = 22
	h9 = aA<<(uint(az)%32) | int32(uint32(ay&29360128)>>(uint(ez)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+br))) = uint8(h9)
	eA = 11
	aB = et + aA>>(uint(h)%32)
	ia = int32(uint32(aB) >> (uint(eA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+eA))) = uint8(ia)
	cI = 10
	ib = int32(uint32(aB) >> (uint(az) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cI))) = uint8(ib)
	cJ = 21
	ic = aB<<(uint(bq)%32) | int32(uint32(aA&65011712)>>(uint(cJ)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+9))) = uint8(ic)
	eB = 15
	aC = er + aB>>(uint(g)%32)
	cK = 18
	id = int32(uint32(aC) >> (uint(cK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+eB))) = uint8(id)
	ie = int32(uint32(aC) >> (uint(cI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+ex))) = uint8(ie)
	ig = int32(uint32(aC) >> (uint(bp) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cH))) = uint8(ig)
	aD = eq + aC>>(uint(h)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+cC))) = uint8(aD)
	ih = aC<<(uint(br)%32) | int32(uint32(aB&33030144)>>(uint(bo)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+es))) = uint8(ih)
	ii = int32(uint32(aD) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cK))) = uint8(ii)
	ij = int32(uint32(aD) >> (uint(cD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(ij)
	aE = eo + aD>>(uint(g)%32)
	ik = int32(uint32(aE) >> (uint(eB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cJ))) = uint8(ik)
	il = int32(uint32(aE) >> (uint(ey) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+ep))) = uint8(il)
	im = int32(uint32(aD)>>(uint(cB)%32))&cG | aE<<(uint(cG)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+bo))) = uint8(im)
	aF = en + aE>>(uint(h)%32)
	in = int32(uint32(aF) >> (uint(cH) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+cB))) = uint8(in)
	eC = 23
	io = int32(uint32(aF) >> (uint(bq) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+eC))) = uint8(io)
	ip = aF<<(uint(az)%32) | int32(uint32(aE&58720256)>>(uint(eC)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+ez))) = uint8(ip)
	aG = em + aF>>(uint(g)%32)
	iq = int32(uint32(aG) >> (uint(es) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(iq)
	ir = int32(uint32(aG) >> (uint(cE) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(ir)
	is = aG<<(uint(cE)%32) | int32(uint32(aF&31457280)>>(uint(cJ)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(is)
	bs = cF + aG>>(uint(h)%32)
	it = int32(uint32(bs) >> (uint(cI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+30))) = uint8(it)
	iu = int32(uint32(bs) >> (uint(bp) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(iu)
	iv = int32(uint32(bs&33292288) >> (uint(cK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+31))) = uint8(iv)
	iw = bs<<(uint(br)%32) | int32(uint32(aG&66060288)>>(uint(ep)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+28))) = uint8(iw)
	eD = 0
	ix = m.G0
	l = ix - 16
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(eD)
	cL = eD
	for {
		bt = b + cL
		iy = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
		iz = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
		iA = iy | iz
		*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(iA)
		iB = int32(*(*uint8)(unsafe.Add(a, uint32(bt+1))))
		iC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
		iD = iB | iC
		*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(iD)
		iE = int32(*(*uint8)(unsafe.Add(a, uint32(bt+2))))
		iF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
		iG = iE | iF
		*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(iG)
		iH = int32(*(*uint8)(unsafe.Add(a, uint32(bt+3))))
		iI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
		iJ = iH | iI
		*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(iJ)
		eE = cL + 4
		if 32 != eE {
			cL = eE
			continue
		}
		break
		break
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
	Fn27416(m, b, l0, dK)
	a = m.M
	cM = 4
	bu = l0 + cM
	eF = *(*int32)(unsafe.Add(a, uint32(bu)))
	cN = 8
	bv = l0 + cN
	eG = *(*int32)(unsafe.Add(a, uint32(bv)))
	eH = 12
	bw = l0 + eH
	eI = *(*int32)(unsafe.Add(a, uint32(bw)))
	cO = 16
	bx = l0 + cO
	eJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	eK = 20
	by = l0 + eK
	eL = *(*int32)(unsafe.Add(a, uint32(by)))
	cP = 24
	bz = l0 + cP
	eM = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = l0 + 28
	eN = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = l0 + 32
	eO = *(*int32)(unsafe.Add(a, uint32(bB)))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	iL = *(*int32)(unsafe.Add(a, uint32(b)))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	iT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bC = l0 + 36
	n = 0 - (int32(uint32(iK-1)>>31) | el)
	eQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	iU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bD = n&(eQ^iU) ^ eQ
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	bE = eO ^ (eO^iT)&n
	*(*int32)(unsafe.Add(a, uint32(bB))) = bE
	bF = eN ^ (eN^iS)&n
	*(*int32)(unsafe.Add(a, uint32(bA))) = bF
	bG = eM ^ (eM^iR)&n
	*(*int32)(unsafe.Add(a, uint32(bz))) = bG
	bH = eL ^ (eL^iQ)&n
	*(*int32)(unsafe.Add(a, uint32(by))) = bH
	bI = eJ ^ (eJ^iP)&n
	*(*int32)(unsafe.Add(a, uint32(bx))) = bI
	bJ = eI ^ (eI^iO)&n
	*(*int32)(unsafe.Add(a, uint32(bw))) = bJ
	bK = eG ^ (eG^iN)&n
	*(*int32)(unsafe.Add(a, uint32(bv))) = bK
	bL = eF ^ (eF^iM)&n
	*(*int32)(unsafe.Add(a, uint32(bu))) = bL
	W = eP ^ (eP^iL)&n
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	eR = *(*int32)(unsafe.Add(a, uint32(bB)))
	eS = *(*int32)(unsafe.Add(a, uint32(bA)))
	eT = *(*int32)(unsafe.Add(a, uint32(bz)))
	eU = *(*int32)(unsafe.Add(a, uint32(by)))
	eV = *(*int32)(unsafe.Add(a, uint32(bx)))
	eW = *(*int32)(unsafe.Add(a, uint32(bw)))
	eX = *(*int32)(unsafe.Add(a, uint32(bv)))
	eY = *(*int32)(unsafe.Add(a, uint32(bu)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	cR = 19
	o = 25
	p = 26
	aH = ((eR+(eS+(eT+(eU+(eV+(eW+(eX+(eY+(W+int32(uint32(cQ*cR+16777216)>>(uint(o)%32)))>>(uint(p)%32))>>(uint(o)%32))>>(uint(p)%32))>>(uint(o)%32))>>(uint(p)%32))>>(uint(o)%32))>>(uint(p)%32))>>(uint(o)%32))>>(uint(p)%32)+cQ)>>(uint(o)%32)*cR + W
	*(*uint8)(unsafe.Add(a, uint32(b+288))) = uint8(aH)
	cS = 2
	iV = int32(uint32(aH) >> (uint(cO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+290))) = uint8(iV)
	eZ = 1
	iW = int32(uint32(aH) >> (uint(cN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+289))) = uint8(iW)
	cT = 5
	aI = eY + aH>>(uint(p)%32)
	iX = int32(uint32(aI) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(b+293))) = uint8(iX)
	cU = 6
	iY = int32(uint32(aI) >> (uint(cU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+292))) = uint8(iY)
	bM = 3
	iZ = int32(uint32(aH)>>(uint(cP)%32))&bM | aI<<(uint(cS)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+291))) = uint8(iZ)
	aJ = eX + aI>>(uint(o)%32)
	e0 = 13
	i0 = int32(uint32(aJ) >> (uint(e0) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+296))) = uint8(i0)
	i1 = int32(uint32(aJ) >> (uint(cT) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+295))) = uint8(i1)
	i2 = aJ<<(uint(bM)%32) | int32(uint32(aI&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(b+294))) = uint8(i2)
	aK = eW + aJ>>(uint(p)%32)
	i3 = int32(uint32(aK) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(b+299))) = uint8(i3)
	e1 = 10
	i4 = int32(uint32(aK) >> (uint(bM) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+298))) = uint8(i4)
	e2 = 21
	i5 = aK<<(uint(cT)%32) | int32(uint32(aJ&65011712)>>(uint(e2)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+297))) = uint8(i5)
	aL = eV + aK>>(uint(o)%32)
	e3 = 18
	i6 = int32(uint32(aL) >> (uint(e3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+303))) = uint8(i6)
	i7 = int32(uint32(aL) >> (uint(e1) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+302))) = uint8(i7)
	i8 = int32(uint32(aL) >> (uint(cS) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+301))) = uint8(i8)
	aM = eU + aL>>(uint(p)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+304))) = uint8(aM)
	i9 = aL<<(uint(cU)%32) | int32(uint32(aK&33030144)>>(uint(cR)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+300))) = uint8(i9)
	ja = int32(uint32(aM) >> (uint(cO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+306))) = uint8(ja)
	jb = int32(uint32(aM) >> (uint(cN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+305))) = uint8(jb)
	aN = eT + aM>>(uint(o)%32)
	jc = int32(uint32(aN) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(b+309))) = uint8(jc)
	jd = int32(uint32(aN) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(b+308))) = uint8(jd)
	je = int32(uint32(aM)>>(uint(cP)%32))&eZ | aN<<(uint(eZ)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+307))) = uint8(je)
	aO = eS + aN>>(uint(p)%32)
	jf = int32(uint32(aO) >> (uint(e0) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+312))) = uint8(jf)
	jg = int32(uint32(aO) >> (uint(cT) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+311))) = uint8(jg)
	jh = aO<<(uint(bM)%32) | int32(uint32(aN&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(b+310))) = uint8(jh)
	aP = eR + aO>>(uint(o)%32)
	ji = int32(uint32(aP) >> (uint(eH) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+315))) = uint8(ji)
	jj = int32(uint32(aP) >> (uint(cM) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+314))) = uint8(jj)
	jk = aP<<(uint(cM)%32) | int32(uint32(aO&31457280)>>(uint(e2)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+313))) = uint8(jk)
	bN = cQ + aP>>(uint(p)%32)
	jl = int32(uint32(bN) >> (uint(e1) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+318))) = uint8(jl)
	jm = int32(uint32(bN) >> (uint(cS) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+317))) = uint8(jm)
	jn = int32(uint32(bN&33292288) >> (uint(e3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+319))) = uint8(jn)
	jo = bN<<(uint(cU)%32) | int32(uint32(aP&66060288)>>(uint(eK)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+316))) = uint8(jo)
	i = 0
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	q = i - jp&1
	*(*int32)(unsafe.Add(a, uint32(bC))) = q&(bD^(i-bD)) ^ bD
	*(*int32)(unsafe.Add(a, uint32(bB))) = (bE^(i-bE))&q ^ bE
	*(*int32)(unsafe.Add(a, uint32(bA))) = (bF^(i-bF))&q ^ bF
	*(*int32)(unsafe.Add(a, uint32(bz))) = (bG^(i-bG))&q ^ bG
	*(*int32)(unsafe.Add(a, uint32(by))) = (bH^(i-bH))&q ^ bH
	*(*int32)(unsafe.Add(a, uint32(bx))) = (bI^(i-bI))&q ^ bI
	*(*int32)(unsafe.Add(a, uint32(bw))) = (bJ^(i-bJ))&q ^ bJ
	*(*int32)(unsafe.Add(a, uint32(bv))) = (bK^(i-bK))&q ^ bK
	*(*int32)(unsafe.Add(a, uint32(bu))) = (bL^(i-bL))&q ^ bL
	*(*int32)(unsafe.Add(a, uint32(l0))) = (W^(i-W))&q ^ W
	m.G0 = b + 320
	return el | int32(uint32(hj-1)>>31)
}
func Fn27963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, U, V, ax, bB, b, W, X, ay, bC, az, aA, aB, Y, aC, aD int32
	var Z, aE, aF, aG, bD, aH, aI, bE, aJ, aK, aL, aa, aM, aN, ab, aO int32
	var aP, bF, bG, ac, ad, aQ, aR, bH, aS, bI, bJ, ae, aT, af, aU, aV int32
	var aW, F, ag, aX, aY, aZ, G, H, a0, a1, bK, d, a2, a3, I, J int32
	var bL, a4, h, a5, bM, a6, a7, a8, ah, p, K, L, q, k, a9, ba int32
	var ai, r, s, t, u, bb, aj, v, N, O, l, w, bc, bd, ak, x int32
	var y, z, A, be, B, bf, f, bg, C, n, bN, P, D, i, al, am int32
	var an, bh, bi, bj, ao, bk, ap, bl, bm, bn, bo, aq, bp, e, c, g int32
	var bq, Q, ar, o, br, bs, bt, as, bO, bu, bv, bw, R, bx, S, by int32
	var at, bP, bz, bA, au, bQ, av, bR, aw, E int32
	var T int64
	_ = bN
	j = 0
	U = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	V = U & 255
	if V == j {
		goto j
	}
	ax = Fn27947(m, l0, U)
	a = m.M
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bB == U&255 {
		goto k
	}
	b = 0
l:
	if b == 0 {
		E = j
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if W == 0 {
		goto m
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if X == 0 {
		E = j
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if ay == 0 {
		goto n
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aG == 0 {
		E = j
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if bD == 0 {
		goto o
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bF == 0 {
		E = j
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bG == 0 {
		goto p
	}
	a1 = 0
	bK = m.G0
	d = bK - 1056
	m.G0 = d
	T = 0
	*(*int64)(unsafe.Add(a, uint32(d)+1048)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+1040)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+1032)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+1024)) = T
	a2 = -1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a3 != 0 {
		goto q
	}
	a7 = a1
r:
	a8 = 1
	B = -1
	bf = a8
	f = a7
	bg = a8
	C = a2
s:
	n = 1
	bN = base.B2i32(uint32(C+n) < uint32(B+n))
	if uint32(C+n) < uint32(B+n) {
		goto t
	}
	P = bg
u:
	if uint32(C+n) < uint32(B+n) {
		goto v
	}
	D = C
w:
	i = D + 1
	al = 0
	if i == al {
		ap = al
		goto f
	}
	am = l1
	an = l1 + P
	bh = i
x:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bi == bj {
		goto y
	}
	ap = bi - bj
f:
	if ap != 0 {
		goto z
	}
	bn = P
	bo = f - P
A:
	aq = 1
	bp = f | 63
	e = 0
	c = b
	g = b
b:
	if uint32(f) <= uint32(g-c) {
		o = g
		goto g
	}
	bq = 0
	Q = Fn27941(m, g, bq, bp)
	a = m.M
	if Q != 0 {
		goto B
	}
	ar = g + bp
C:
	if Q == 0 {
		o = ar
		goto g
	}
	if uint32(Q-c) < uint32(f) {
		aw = bq
		goto h
	}
	o = ar
g:
	br = 0
	bs = c + f
	bt = 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bs-bt))))
	bO = *(*int32)(unsafe.Add(a, uint32(d+1024+int32(uint32(as)>>3)&28)))
	if int32(uint32(bO)>>(uint(as)%32))&bt == br {
		e = br
		c = bs
		g = o
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+as<<2)))
	if bu != f {
		goto D
	}
	if uint32(e) < uint32(i) {
		goto E
	}
	R = e
F:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1+R))))
	if bx != 0 {
		goto G
	}
H:
	if uint32(e) < uint32(i) {
		goto I
	}
i:
	aw = c
h:
	m.G0 = d + 1056
	E = aw
a:
	return E
j:
	return l0
k:
	b = ax
	goto l
m:
	return b
n:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	az = 8
	aA = bC<<(uint(az)%32) | X
	aB = V<<(uint(az)%32) | W
	if aA == aB {
		goto J
	}
	Y = b
	aC = aA
K:
	aD = Y + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+2))))
	if Z == 0 {
		goto L
	}
	aE = aC<<8&65280 | Z
	if aE != aB {
		Y = aD
		aC = aE
		goto K
	}
L:
	if Z&255 != 0 {
		goto M
	}
	aF = 0
N:
	return aF
J:
	return b
M:
	aF = aD
	goto N
o:
	aH = 8
	aI = 16
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aJ = 24
	aK = aG<<(uint(aH)%32) | X<<(uint(aI)%32) | bE<<(uint(aJ)%32)
	aL = W<<(uint(aI)%32) | V<<(uint(aJ)%32) | ay<<(uint(aH)%32)
	if aK == aL {
		goto O
	}
	aa = b
	aM = aK
P:
	aN = aa + 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+3))))
	if ab == 0 {
		goto Q
	}
	aO = (aM | ab) << 8
	if aO != aL {
		aa = aN
		aM = aO
		goto P
	}
Q:
	if ab&255 != 0 {
		goto R
	}
	aP = 0
S:
	return aP
O:
	return b
R:
	aP = aN
	goto S
p:
	ac = b + 3
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aQ = 0
	aR = base.B2i32(ad != aQ)
	if ad == aQ {
		G = aR
		H = ac
		goto c
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aS = 16
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ae = 8
	aT = bH<<(uint(aS)%32) | bI<<24 | bJ<<(uint(ae)%32) | ad
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = int32(uint32((af^base.I32_rotr(af, aS))&-16711936)>>(uint(ae)%32)) ^ base.I32_rotr(af, ae)
	if aT == aU {
		G = aR
		H = ac
		goto c
	}
	aV = aT
	aW = ac
T:
	F = aW + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aX = 0
	aY = base.B2i32(ag != aX)
	if ag == aX {
		G = aY
		H = F
		goto c
	}
	aZ = aV<<8 | ag
	if aZ != aU {
		aV = aZ
		aW = F
		goto T
	}
	G = aY
	H = F
c:
	if G != 0 {
		goto U
	}
	a0 = 0
V:
	return a0
U:
	a0 = H - 3
	goto V
W:
	ah = 1
	p = 0
	K = ah
	L = ah
	q = ah
	k = a2
X:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k+L))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(K+l1))))
	if a9 == ba {
		goto Y
	}
	if uint32(ba) < uint32(a9) {
		goto Z
	}
	ai = 1
	r = p + ai
	s = ai
	t = p
	u = ai
d:
	bb = u + r
	if uint32(bb) < uint32(h) {
		p = r
		K = bb
		L = u
		q = s
		k = t
		goto X
	}
	aj = 1
	v = 0
	N = aj
	O = aj
	l = -1
	w = aj
aa:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l+l1+O))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(N+l1))))
	if bc == bd {
		goto ab
	}
	if uint32(bc) < uint32(bd) {
		goto ac
	}
	ak = 1
	x = v + ak
	y = v
	z = ak
	A = ak
e:
	be = A + x
	if uint32(be) < uint32(h) {
		v = x
		N = be
		O = A
		l = y
		w = z
		goto aa
	}
	B = y
	bf = z
	f = h
	bg = s
	C = t
	goto s
q:
	I = a1
	J = a3
ad:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(I+b))))
	if bL == 0 {
		aw = j
		goto h
	}
	a4 = 1
	h = I + a4
	*(*int32)(unsafe.Add(a, uint32(d+J&255<<2))) = h
	a5 = d + 1024 + int32(uint32(J)>>3)&28
	bM = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = int32(int64(bM) | int64(a4<<(uint(J)%32)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(I+(l1+1)))))
	if a6 != 0 {
		I = h
		J = a6
		goto ad
	}
	if 2 <= uint32(h) {
		goto W
	}
	a7 = h
	goto r
Y:
	if L != q {
		r = p
		s = q
		t = k
		u = L + 1
		goto d
	}
	r = p + q
	s = q
	t = k
	u = 1
	goto d
Z:
	r = K
	s = K - k
	t = k
	u = 1
	goto d
ab:
	if O != w {
		x = v
		y = l
		z = w
		A = O + 1
		goto e
	}
	x = v + w
	y = l
	z = w
	A = 1
	goto e
ac:
	x = N
	y = l
	z = N - l
	A = 1
	goto e
t:
	P = bf
	goto u
v:
	D = B
	goto w
y:
	ao = 1
	bk = bh - ao
	if bk != 0 {
		am = am + ao
		an = an + ao
		bh = bk
		goto x
	}
	ap = al
	goto f
z:
	bl = f + (D ^ -1)
	if uint32(bl) < uint32(D) {
		goto ae
	}
	bm = bl
af:
	bn = bm + 1
	bo = 0
	goto A
ae:
	bm = D
	goto af
B:
	ar = Q
	goto C
D:
	bv = f - bu
	if uint32(e) < uint32(bv) {
		goto ag
	}
	bw = e
ah:
	e = 0
	c = c + bw
	g = o
	goto b
ag:
	bw = bv
	goto ah
I:
	au = i
ai:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(au+(l1-aq)))))
	av = au - 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(av+c))))
	if bQ == bR {
		goto aj
	}
	e = bo
	c = c + bn
	g = o
	goto b
ak:
	e = 0
	c = S + (aq - i)
	g = o
	goto b
E:
	R = i
	goto F
G:
	S = R + c
	by = bx
	at = R + (l1 + aq)
al:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bP != by&255 {
		goto ak
	}
	bz = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bA != 0 {
		S = S + bz
		by = bA
		at = at + bz
		goto al
	}
	goto H
aj:
	if uint32(e) < uint32(av) {
		au = av
		goto ai
	}
	goto i
	goto i
}
