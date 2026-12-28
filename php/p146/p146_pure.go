//go:build !arm64 && !amd64

package p146

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p145"
	"unsafe"
)

func Fn272(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, p, F, q, G, H, g, I, r, J, K, L, h, s, N int32
	var t, u, v, w, x, O, P, Q, R, b, y, f, i, j, z, A int32
	var B, d, S, T, U, V, k, W, l, X, Y, Z, aa, C int32
	var e, ab, n, o, ac, D int64
	_, _ = Q, U
	E = m.G0
	c = E - 16
	m.G0 = c
	p = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != p {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 4 {
		goto e
	}
	J = Fn9548(m, g, c+12, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		t = 9
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = L
g:
	if 0 <= h {
		goto h
	}
	s = 1
	Fn9533(m, s, 9211118, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = s
f:
	u = t
	v = g
	w = 1
i:
	x = 0
	Fn9525(m, u, w, x, x, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
h:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = Fn9569(m, l1, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = 16
	f = b - y
	i = H - y
	e = base.I64_extend_i32_u(h)
	if e == 0 {
		d = 12
		goto c
	}
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(i)+8)))
	n = *(*int64)(unsafe.Add(a, uint32(i)))
	o = base.I64_div_u_s(n, e)
	ac = base.I64_div_u_s(ab+(n-o*e)*1000000000, e)
	if 9223372035 < uint64(o) {
		d = 10
		goto c
	}
	j = base.I32_wrap_i64(ac)
	if 999999999 < uint32(j) {
		d = 11
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = o
	if j != 0 {
		goto j
	}
	A = 0
k:
	if uint64(e) <= uint64(n) {
		goto l
	}
	B = A
m:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(B)
	d = 0
c:
	if d != 0 {
		goto n
	}
	D = *(*int64)(unsafe.Add(a, uint32(f)))
	if 2147483648 <= uint64(D) {
		goto o
	}
	k = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(D)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = -4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W & l
	X = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y & l
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z & l
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b-k))))
	if aa != 0 {
		goto p
	}
	C = 2
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	goto b
d:
	q = 1
	Fn9524(m, q, q)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		u = p
		v = 0
		w = 0
		goto i
	}
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	h = r
	goto g
j:
	A = z
	goto k
l:
	B = z
	goto m
n:
	Fn258(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
o:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	U = Fn9980(m, T, 9230319, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
p:
	C = 3
	goto q
}
func Fn598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, aq, ar, v, as, w, E, at, b, D, au, av, aw, ax, ay, az int32
	var aA, aB, F, aC, aD, aE, aF, d, aG, aH, aI, x, G, aJ, p, aK int32
	var aL, H, aM, aN, I, J, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, K, aZ, a0, L, a1, e, a2, N, a3, a4, O, P, u, f, a5 int32
	var a6, a7, y, Q, a8, q, a9, ba, R, bb, bc, S, T, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, U, bo, bp, V, bq, g, br, z int32
	var h, bs, bt, bu, A, W, bv, r, bw, bx, X, by, bz, Y, Z, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, aa, bL, bM, ab, bN, i int32
	var bO, bP, bQ, bR, j, bS, bT, bU, B, ac, bV, s, bW, bX, ad, bY int32
	var bZ, ae, af, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, ag, cb int32
	var cc, ah, cd, k, ce, l, cf, cg, ch, C, ai, ci, t, cj, ck, aj int32
	var cl, cm, ak, al, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, am int32
	var cy, cz, an, cA, n, cB, cC, cD, cE, cF, ao, cG, cH, ap, cI, o int32
	var cJ int32
	c = 0
	aq = m.G0
	m.G0 = aq - 32
	ar = m.G0
	if ar < c {
		goto o
	}
	v = l3 + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	w = l0
	E = as
p:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[2]))))
	b = w + at
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch D - 4 {
	case 0, 1, 165, 166:
	default:
	case 114, 141, 142, 143, 144, 145, 146:
		goto q
	case 115:
		goto r
	case 124, 125, 126, 128:
	case 135, 140:
		goto s
	case 150, 152, 154, 156, 158:
		goto t
	case 163:
		goto u
	}
n:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aF - 1 {
	case 0, 1, 26:
		goto g
	default:
		o = c
	case 84, 85, 93:
		goto v
	case 126, 130:
		goto w
	case 132:
		goto x
	case 134, 135, 139, 140:
		goto y
	case 136, 137, 141, 142:
		goto z
	case 138, 143:
		goto A
	}
a:
	cJ = m.G0
	m.G0 = cJ + 32
	return o
o:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	o = 1
	goto a
g:
	ao = 120
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	ap = cG + (w + cH<<8)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cI == ao {
		w = ap
		E = ao
		goto p
	}
	goto B
v:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cC != 13 {
		o = c
		goto a
	}
	if 0 < l3 {
		o = c
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if cD&l1 != 0 {
		o = c
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if cE|l4 != 0 {
		o = c
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if cF&128 != 0 {
		o = c
		goto a
	}
	goto g
x:
	l = 0
	cf = m.G0
	m.G0 = cf - 32
	cg = m.G0
	if cg < l {
		goto C
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	C = b
	ai = ch
D:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[2]))))
	t = Fn608(m, C+ci, 0)
	a = m.M
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch cj - 1 {
	case 0, 1, 26:
		goto h
	default:
		n = l
	case 84, 85, 93:
		goto E
	case 126, 130:
		goto F
	case 132:
		goto G
	case 134, 135, 139, 140:
		goto H
	case 136, 137, 141, 142:
		goto I
	case 138, 143:
		goto J
	}
b:
	cB = m.G0
	m.G0 = cB + 32
	if n != 0 {
		goto g
	}
	o = c
	goto a
A:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bP+(b+bQ<<8)))))
	if bR != 120 {
		o = c
		goto a
	}
	j = 0
	bS = m.G0
	m.G0 = bS - 32
	bT = m.G0
	if bT < j {
		goto K
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	B = b
	ac = bU
L:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[2]))))
	s = Fn608(m, B+bV, 0)
	a = m.M
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch bW - 1 {
	case 0, 1, 26:
		goto i
	default:
		k = j
	case 84, 85, 93:
		goto M
	case 126, 130:
		goto N
	case 132:
		goto O
	case 134, 135, 139, 140:
		goto P
	case 136, 137, 141, 142:
		goto Q
	case 138, 143:
		goto R
	}
c:
	ce = m.G0
	m.G0 = ce + 32
	if k != 0 {
		goto g
	}
	o = c
	goto a
w:
	z = 1
	h = 0
	bs = m.G0
	m.G0 = bs - 32
	bt = m.G0
	if bt < h {
		goto S
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	A = b
	W = bu
T:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[2]))))
	r = Fn608(m, A+bv, 0)
	a = m.M
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch bw - 1 {
	case 0, 1, 26:
		goto j
	default:
		i = h
	case 84, 85, 93:
		goto U
	case 126, 130:
		goto V
	case 132:
		goto W
	case 134, 135, 139, 140:
		goto X
	case 136, 137, 141, 142:
		goto Y
	case 138, 143:
		goto Z
	}
d:
	bO = m.G0
	m.G0 = bO + 32
	if i != 0 {
		goto g
	}
	o = c
	goto a
z:
	N = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	O = a3 | a4<<8
	if 32 <= uint32(O) {
		goto aa
	}
	P = N << (uint(O) % 32)
ab:
	u = P | l1
	f = 0
	a5 = m.G0
	m.G0 = a5 - 32
	a6 = m.G0
	if a6 < f {
		goto ac
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	y = b
	Q = a7
ad:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[2]))))
	q = Fn608(m, y+a8, 0)
	a = m.M
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch a9 - 1 {
	case 0, 1, 26:
		goto k
	default:
		g = f
	case 84, 85, 93:
		goto ae
	case 126, 130:
		goto af
	case 132:
		goto ag
	case 134, 135, 139, 140:
		goto ah
	case 136, 137, 141, 142:
		goto ai
	case 138, 143:
		goto aj
	}
e:
	br = m.G0
	m.G0 = br + 32
	if g != 0 {
		goto g
	}
	o = c
	goto a
y:
	d = 0
	aG = m.G0
	m.G0 = aG - 32
	aH = m.G0
	if aH < d {
		goto ak
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = b
	G = aI
al:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[2]))))
	p = Fn608(m, x+aJ, 0)
	a = m.M
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch aK - 1 {
	case 0, 1, 26:
		goto l
	default:
		e = d
	case 84, 85, 93:
		goto am
	case 126, 130:
		goto an
	case 132:
		goto ao
	case 134, 135, 139, 140:
		goto ap
	case 136, 137, 141, 142:
		goto aq
	case 138, 143:
		goto ar
	}
f:
	a2 = m.G0
	m.G0 = a2 + 32
	if e != 0 {
		goto g
	}
	o = c
	goto a
t:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[2]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	b = aD + (b + aE)
	goto m
s:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if az != 149 {
		goto n
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	F = aA + (b + aB<<8)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aC != 121 {
		goto n
	}
	b = F + 3
	goto m
u:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	b = ax + (b + ay<<8) + 4
	goto m
r:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	b = av + (b + aw<<8)
	goto m
q:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[2]))))
	b = b + au
	goto m
ak:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	e = 1
	goto f
l:
	K = 120
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	L = aZ + (x + a0<<8)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a1 == K {
		x = L
		G = K
		goto al
	}
	goto as
am:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aV != 13 {
		e = d
		goto f
	}
	if 0 < l3 {
		e = d
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if aW&l1 != 0 {
		e = d
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if aX|l4 != 0 {
		e = d
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if aY&128 != 0 {
		e = d
		goto f
	}
	goto l
ao:
	aU = Fn598(m, p, l1, l2, l3+1, l4)
	a = m.M
	if aU != 0 {
		goto l
	}
	e = d
	goto f
ar:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+(p+aR<<8)))))
	if aS != 120 {
		e = d
		goto f
	}
	aT = Fn598(m, p, l1, l2, l3, l4)
	a = m.M
	if aT != 0 {
		goto l
	}
	e = d
	goto f
an:
	aP = Fn598(m, p, l1, l2, l3, 1)
	a = m.M
	if aP != 0 {
		goto l
	}
	e = d
	goto f
aq:
	H = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	I = aM | aN<<8
	if 32 <= uint32(I) {
		goto at
	}
	J = H << (uint(I) % 32)
au:
	aO = Fn598(m, p, J|l1, l2, l3, l4)
	a = m.M
	if aO != 0 {
		goto l
	}
	e = d
	goto f
ap:
	aL = Fn598(m, p, l1, l2, l3, l4)
	a = m.M
	if aL != 0 {
		goto l
	}
	e = d
	goto f
at:
	J = H
	goto au
aa:
	P = N
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	g = 1
	goto e
k:
	U = 120
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	V = bo + (y + bp<<8)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bq == U {
		y = V
		Q = U
		goto ad
	}
	goto av
ae:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bk != 13 {
		g = f
		goto e
	}
	if 0 < l3 {
		g = f
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if bl&u != 0 {
		g = f
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if bm|l4 != 0 {
		g = f
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if bn&128 != 0 {
		g = f
		goto e
	}
	goto k
ag:
	bj = Fn598(m, q, u, l2, l3+1, l4)
	a = m.M
	if bj != 0 {
		goto k
	}
	g = f
	goto e
aj:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bf+(q+bg<<8)))))
	if bh != 120 {
		g = f
		goto e
	}
	bi = Fn598(m, q, u, l2, l3, l4)
	a = m.M
	if bi != 0 {
		goto k
	}
	g = f
	goto e
af:
	be = Fn598(m, q, u, l2, l3, 1)
	a = m.M
	if be != 0 {
		goto k
	}
	g = f
	goto e
ai:
	R = 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	S = bb | bc<<8
	if 32 <= uint32(S) {
		goto aw
	}
	T = R << (uint(S) % 32)
ax:
	bd = Fn598(m, q, T|u, l2, l3, l4)
	a = m.M
	if bd != 0 {
		goto k
	}
	g = f
	goto e
ah:
	ba = Fn598(m, q, u, l2, l3, l4)
	a = m.M
	if ba != 0 {
		goto k
	}
	g = f
	goto e
aw:
	T = R
	goto ax
S:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	i = 1
	goto d
j:
	aa = 120
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	ab = bL + (A + bM<<8)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bN == aa {
		A = ab
		W = aa
		goto T
	}
	goto ay
U:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if bH != 13 {
		i = h
		goto d
	}
	if 0 < l3 {
		i = h
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if bI&l1 != 0 {
		i = h
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if bJ|z != 0 {
		i = h
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if bK&128 != 0 {
		i = h
		goto d
	}
	goto j
W:
	bG = Fn598(m, r, l1, l2, l3+1, z)
	a = m.M
	if bG != 0 {
		goto j
	}
	i = h
	goto d
Z:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bC+(r+bD<<8)))))
	if bE != 120 {
		i = h
		goto d
	}
	bF = Fn598(m, r, l1, l2, l3, z)
	a = m.M
	if bF != 0 {
		goto j
	}
	i = h
	goto d
V:
	bB = Fn598(m, r, l1, l2, l3, 1)
	a = m.M
	if bB != 0 {
		goto j
	}
	i = h
	goto d
Y:
	X = 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	Y = by | bz<<8
	if 32 <= uint32(Y) {
		goto az
	}
	Z = X << (uint(Y) % 32)
aA:
	bA = Fn598(m, r, Z|l1, l2, l3, z)
	a = m.M
	if bA != 0 {
		goto j
	}
	i = h
	goto d
X:
	bx = Fn598(m, r, l1, l2, l3, z)
	a = m.M
	if bx != 0 {
		goto j
	}
	i = h
	goto d
az:
	Z = X
	goto aA
K:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	k = 1
	goto c
i:
	ag = 120
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	ah = cb + (B + cc<<8)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cd == ag {
		B = ah
		ac = ag
		goto L
	}
	goto aB
M:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if b7 != 13 {
		k = j
		goto c
	}
	if 0 < l3 {
		k = j
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if b8&l1 != 0 {
		k = j
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if b9|l4 != 0 {
		k = j
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if ca&128 != 0 {
		k = j
		goto c
	}
	goto i
O:
	b6 = Fn598(m, s, l1, l2, l3+1, l4)
	a = m.M
	if b6 != 0 {
		goto i
	}
	k = j
	goto c
R:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+(s+b3<<8)))))
	if b4 != 120 {
		k = j
		goto c
	}
	b5 = Fn598(m, s, l1, l2, l3, l4)
	a = m.M
	if b5 != 0 {
		goto i
	}
	k = j
	goto c
N:
	b1 = Fn598(m, s, l1, l2, l3, 1)
	a = m.M
	if b1 != 0 {
		goto i
	}
	k = j
	goto c
Q:
	ad = 1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	ae = bY | bZ<<8
	if 32 <= uint32(ae) {
		goto aC
	}
	af = ad << (uint(ae) % 32)
aD:
	b0 = Fn598(m, s, af|l1, l2, l3, l4)
	a = m.M
	if b0 != 0 {
		goto i
	}
	k = j
	goto c
P:
	bX = Fn598(m, s, l1, l2, l3, l4)
	a = m.M
	if bX != 0 {
		goto i
	}
	k = j
	goto c
aC:
	af = ad
	goto aD
C:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	n = 1
	goto b
h:
	am = 120
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	an = cy + (C + cz<<8)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cA == am {
		C = an
		ai = am
		goto D
	}
	goto aE
E:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if cu != 13 {
		n = l
		goto b
	}
	if 0 < v {
		n = l
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if cv&l1 != 0 {
		n = l
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if cw|l4 != 0 {
		n = l
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if cx&128 != 0 {
		n = l
		goto b
	}
	goto h
G:
	ct = Fn598(m, t, l1, l2, l3+2, l4)
	a = m.M
	if ct != 0 {
		goto h
	}
	n = l
	goto b
J:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cp+(t+cq<<8)))))
	if cr != 120 {
		n = l
		goto b
	}
	cs = Fn598(m, t, l1, l2, v, l4)
	a = m.M
	if cs != 0 {
		goto h
	}
	n = l
	goto b
F:
	co = Fn598(m, t, l1, l2, v, 1)
	a = m.M
	if co != 0 {
		goto h
	}
	n = l
	goto b
I:
	aj = 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	ak = cl | cm<<8
	if 32 <= uint32(ak) {
		goto aF
	}
	al = aj << (uint(ak) % 32)
aG:
	cn = Fn598(m, t, al|l1, l2, v, l4)
	a = m.M
	if cn != 0 {
		goto h
	}
	n = l
	goto b
H:
	ck = Fn598(m, t, l1, l2, v, l4)
	a = m.M
	if ck != 0 {
		goto h
	}
	n = l
	goto b
aF:
	al = aj
	goto aG
}
func Fn1031(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, y, T, i, U, j, e, V, q, k, W, z, X, r, s, A int32
	var B, C, l, D, n, E, Y, o, b, Z, g, aa, ab, t, ac, F int32
	var G, c, ad, H, I, J, d, ae, af, h, u, ag, ah, ai, aj, ak int32
	var al, am, an, v, ao, ap, aq, K, L, N, f, ar, as, O, P, w int32
	var p, at, au, av, Q, R, aw, x, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != 1 {
		goto n
	}
	j = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 8 {
		goto o
	}
	x = e
p:
	if x == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Fn9525(m, 3, 1, ay+16, 0, j)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	return
n:
	y = 1
	Fn9524(m, y, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = 0
	Fn9525(m, 1, i, i, i, i)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return
	}
a:
	return
o:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		o = q
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if k == e {
		o = q
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if W&1 != 0 {
		goto r
	}
	C = k
s:
	l = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(l == e)
	if l == e {
		n = D
		goto c
	}
	if l != 0 {
		C = l
		goto s
	}
	n = D
c:
	E = n
t:
	if E == 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	o = Y
d:
	b = *(*int32)(unsafe.Add(a, uint32(o-504)))
	Z = m.G0
	g = Z - 16
	m.G0 = g
	aa = Fn21332(m, g+8, b, 14, g+4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	if aa == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t == 0 {
		goto f
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if ac&32 == 0 {
		goto f
	}
	c = t + 56
g:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ad == 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if H != 0 {
		J = H
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if I != 0 {
		J = I
		goto h
	}
	h = b
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if u == 0 {
		goto j
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if ag&32 == 0 {
		goto j
	}
	Fn21430(m, u, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	aj = ai | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(aj)
w:
	ak = Fn21410(m, h, c, 0, 14604)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto w
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	an = am & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(an)
	v = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if v == 0 {
		goto k
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ao&32 == 0 {
		goto k
	}
	Fn21432(m, v, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	O = 0
x:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
e:
	P = g + 8
	w = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if w == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if at != -1059136595 {
		goto b
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(p)+24)))
	if uint32(au) < uint32(w) {
		goto b
	}
	av = w - 1
	*(*uint16)(unsafe.Add(a, uint32(p)+24)) = uint16(av)
b:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(o-52))) = Q
	if Q != 0 {
		goto y
	}
	R = 3
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	return
u:
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	x = aw
	goto p
r:
	z = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if z == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+288))
	r = X
	s = z - 1
B:
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	B = base.B2i32(A == e)
	if A == e {
		n = B
		goto c
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto B
	}
	n = B
	goto c
A:
	E = 0
	goto t
C:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aq == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if K != 0 {
		N = K
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if L != 0 {
		N = L
		goto m
	}
l:
	O = 0
	goto x
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if F != 0 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G == 0 {
		goto C
	}
	c = G + 368
	goto g
D:
	c = F + 368
	goto g
v:
	h = b
	goto i
h:
	d = *(*int32)(unsafe.Add(a, uint32(J)+144))
	if b != d {
		goto E
	}
F:
	h = d
	goto i
E:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(d)+432)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(d)+440)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(d)+968)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(d)+920)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(d)+944)) = aE
	ae = *(*int32)(unsafe.Add(a, uint32(d)+1029))
	af = *(*int32)(unsafe.Add(a, uint32(b)+1029))
	*(*int32)(unsafe.Add(a, uint32(d)+1029)) = ae&-1073741825 | af&1073741824
	goto F
m:
	f = *(*int32)(unsafe.Add(a, uint32(N)+144))
	if b != f {
		goto G
	}
H:
	goto l
G:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(f)+432)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(f)+440)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(f)+968)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(f)+920)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(f)+944)) = aJ
	ar = *(*int32)(unsafe.Add(a, uint32(f)+1029))
	as = *(*int32)(unsafe.Add(a, uint32(b)+1029))
	*(*int32)(unsafe.Add(a, uint32(f)+1029)) = ar&-1073741825 | as&1073741824
	goto H
y:
	R = 2
	goto z
q:
	Fn9525(m, 9, 1, 0, 18, j)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return
}
func Fn3195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, f, n, b, x, y, z, A, g, c, o, p, q, k, B, r int32
	var C, d, h, i, s, t, u, v, l, w, D, e int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	b = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if j != 0 {
		goto e
	}
	if 0 <= b {
		e = b
		goto a
	}
	if uint32((b+1)&255) <= 161 {
		goto f
	}
g:
	if uint32(l2) <= uint32(n) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 2
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	g = b
	c = A
i:
	o = c + 95
	p = g & 255
	if p != 142 {
		goto c
	}
	if 62 < uint32(o&255) {
		goto c
	}
	return c&255 + 65216
a:
	return e
b:
	s = h&255 - 161
	if 93 < uint32(s) {
		goto d
	}
	if uint32((d+1)&255) < 162 {
		goto d
	}
	t = s*94 + d&255
	u = t - 161
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	if i != 0 {
		goto j
	}
	v = 25052544
k:
	l = *(*int32)(unsafe.Add(a, uint32(v+u<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	if l != 2097151 {
		e = l
		goto a
	}
l:
	return 2097151
e:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if y != 1 {
		g = j
		c = b
		goto i
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(z)
	d = b
	h = j
	i = 1
	goto b
f:
	if uint32((b+112)&255) < 254 {
		e = 2097151
		goto a
	}
	goto g
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	return 3145727
c:
	q = 0
	if p != 143 {
		goto m
	}
	if 93 < uint32(o&255) {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(k) {
		goto o
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + r
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	d = C
	h = c
	i = r
	goto b
m:
	d = c
	h = g
	i = q
	goto b
n:
	d = c
	h = g
	i = q
	goto b
o:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(c)
	return 3145727
d:
	w = 2097151
	if base.I32_extend8_s(d) < 0 {
		e = w
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D - 1
	e = w
	goto a
j:
	if 7371 < uint32(t) {
		goto l
	}
	v = 25023696
	goto k
}
func Fn3561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, t, g, h, u, J, K, i, v, w, x, y, j, c, k, L int32
	var N, l, O, P, n, z, Q, R, o, S, T, p, A, q, B, C int32
	var U, V, W, D, X, Y, Z, aa, ab, E, r, b, d, ac, ad, ae int32
	var F, af, ag, ah, ai, e, G, s, H, I, aj int32
	f = l1 - l0
	if uint32(l1) <= uint32(l0) {
		q = f
		goto b
	}
	t = (l1 - l0) & 3
	if t == 0 {
		goto f
	}
	g = l0
	h = f
	u = t
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l4+J))))
	if l5&K != 0 {
		goto h
	}
	i = h
i:
	v = 1
	w = g + v
	x = u - v
	if x != 0 {
		g = w
		h = i
		u = x
		goto g
	}
	y = w
	j = i
j:
	if 4294967292 < uint32(l0-l1) {
		q = j
		goto b
	}
	c = y
	k = j
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l4+L))))
	if l5&N != 0 {
		goto l
	}
	l = k
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l4+O))))
	if l5&P != 0 {
		goto n
	}
	n = l
o:
	z = 2
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+z))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l4+Q))))
	if l5&R != 0 {
		goto p
	}
	o = n
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l4+S))))
	if l5&T != 0 {
		goto r
	}
	p = o
s:
	A = c + 4
	if A != l1 {
		c = A
		k = p
		goto k
	}
	q = p
b:
	B = q + 1
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = W + B
	X = *(*int32)(unsafe.Add(a, uint32(C-4)))
	if uint32(D) <= uint32(X) {
		goto a
	}
	Y = Fn2993(m, l2, l3, D)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y != 0 {
		goto a
	}
	return 2
f:
	y = l0
	j = f
	goto j
h:
	i = h + 2
	goto i
l:
	l = k + 2
	goto m
n:
	n = l + 2
	goto o
p:
	o = n + z
	goto q
r:
	p = o + 2
	goto s
a:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = aa + ab
	if uint32(l0) < uint32(l1) {
		goto u
	}
	s = E
v:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = I + s - (aj + I)
	return H
t:
	U = Fn2990(m, l2, l3, B)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U != 0 {
		goto a
	}
	return 2
c:
	return 0
u:
	r = l0
	b = E
w:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if l6 == 0 {
		goto d
	}
	if d != 32 {
		goto d
	}
	ac = 43
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ac)
	e = b + 1
e:
	G = r + 1
	if G != l1 {
		r = G
		b = e
		goto w
	}
	s = e
	goto v
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l4+d))))
	if l5&ad == 0 {
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
		e = b + 1
		goto e
	}
	ae = 37
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ae)
	F = d << 2
	af = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ai)
	e = b + 3
	goto e
}
func Fn3700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, x, y, q, z, r, b, s, i, j, g, t, A, B, C, k int32
	var D, u, E, F, v, G, d, e, f, n, c, l, h, o, H, I int32
	var p int32
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	x = int32(uint32(w) >> 8)
	y = w & 255
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = q + z
	if z == 0 {
		goto e
	}
	b = l2
	s = q
	i = x
	j = y
f:
	g = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	t = g & 255
	A = t - 9
	if int32(1)<<(uint(A)%32)&8388627 != 0 {
		goto g
	}
	B = 0
h:
	if B != 0 {
		d = b
		e = i
		f = j
		goto b
	}
	if t == 61 {
		d = b
		e = i
		f = j
		goto b
	}
	C = g - 65
	if uint32(C&255) <= 25 {
		k = C
		goto a
	}
	if uint32((g-97)&255) <= 25 {
		goto i
	}
	if uint32((g-48)&255) <= 9 {
		goto j
	}
	switch t - 43 {
	case 0:
		k = 62
		goto a
	default:
	case 4:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	d = b + 4
	e = i
	f = j
b:
	n = s + 1
	if uint32(r) <= uint32(n) {
		c = d
		l = n
		h = e
		o = f
		goto d
	}
	if 8 < l2+l3<<2-d {
		b = d
		s = n
		i = e
		j = f
		goto f
	}
	c = d
	l = n
	h = e
	o = f
d:
	if l == r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = o&255 | h<<8
	p = c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = r - l
	return (p - l2) >> 2
e:
	c = l2
	l = q
	h = x
	o = y
	goto d
g:
	B = base.B2i32(uint32(A) <= 23)
	goto h
a:
	D = 6
	u = i << (uint(D) % 32)
	E = k | u
	F = j + D
	if F != 24 {
		d = b
		e = E
		f = F
		goto b
	}
	v = 255
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E & v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(u)>>8) & v
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(u)>>16) & v
	G = 0
	d = b + 12
	e = G
	f = G
	goto b
i:
	k = g - 71
	goto a
j:
	k = g + 4
	goto a
k:
	k = 63
	goto a
l:
	switch o - 12 {
	case 0:
	default:
		p = c
		goto c
	case 6:
		goto m
	}
	I = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>(uint(I)%32)) & 255
	p = c + I
	goto c
m:
	H = 255
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(h)>>2) & H
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>10) & H
	p = c + 8
	goto c
}
func Fn3763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, z, n, A, g, B, t, u, o, b, r, s, d, C, p int32
	var D, h, E, v, w, q, i, e, j, F, x, G, H, I, J, f int32
	var k, K, y, L, N, O, P int32
	_, _ = B, E
	l = l0 + l1
	if l1 == 0 {
		b = l0
		goto a
	}
	c = l0
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((z+1)&255) <= 129 {
		goto e
	}
	n = l - c
	if n == 1 {
		b = c
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((A-48)&255) < 10 {
		goto f
	}
	g = 2
g:
	B = base.B2i32(uint32(n) < uint32(g))
	if uint32(n) < uint32(g) {
		goto h
	}
	t = g
i:
	u = c + t
	if uint32(n) < uint32(g) {
		b = u
		goto a
	}
	o = u
j:
	if uint32(o) < uint32(l) {
		c = o
		goto d
	}
	b = o
a:
	if uint32(l3) < uint32(l2+l) {
		goto k
	}
	r = l2
l:
	s = b + r
	if uint32(s) < uint32(l3) {
		goto m
	}
	f = l3 - b
	if 2 <= uint32(f) {
		goto n
	}
	if b == l3 {
		goto o
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	P = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[5])))
	return P
e:
	o = c + 1
	goto j
f:
	g = 4
	goto g
h:
	t = 0
	goto i
k:
	r = l3 - l
	goto l
m:
	if r == 0 {
		i = b
		goto b
	}
	d = b
p:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((C+1)&255) <= 129 {
		goto q
	}
	p = s - d
	if p == 1 {
		i = d
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((D-48)&255) < 10 {
		goto r
	}
	h = 2
s:
	E = base.B2i32(uint32(p) < uint32(h))
	if uint32(p) < uint32(h) {
		goto t
	}
	v = h
u:
	w = d + v
	if uint32(p) < uint32(h) {
		i = w
		goto b
	}
	q = w
v:
	if uint32(q) < uint32(s) {
		d = q
		goto p
	}
	i = q
b:
	e = i - b
	if 2 <= uint32(e) {
		goto w
	}
	if b == i {
		goto x
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	J = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[5])))
	return J
q:
	q = d + 1
	goto v
r:
	h = 4
	goto s
t:
	v = 0
	goto u
w:
	j = Fn9488(m, e, 1, 24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	x = j + 16
	if e != 0 {
		goto y
	}
z:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e+x))) = uint8(G)
	return j
c:
	return 0
y:
	base.MemoryCopy(m, x, b, e)
	goto z
x:
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	return H
n:
	k = Fn9488(m, f, 1, 24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	y = k + 16
	if f != 0 {
		goto A
	}
B:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(f+y))) = uint8(L)
	return k
A:
	base.MemoryCopy(m, y, b, f)
	goto B
o:
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	return N
}
func Fn4190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, G, n, o, p, b, q, H, r, c, s, I, J, K, L, t int32
	var d, u, N, O, P, Q, R, v, e, S, w, x, y, T, z, U int32
	var h, f, A, i, j, k, B, C, V, l, D, E, F, W, X int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(g) <= uint32(G) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	o = g - n
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	p = l3 + o
	if g != n {
		goto g
	}
	b = 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(q) <= uint32(H) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q - r
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto i
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(e) <= uint32(S) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	x = e - w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if e != w {
		goto m
	}
	y = 0
n:
	Fn4178(m, y, l1, l2, l3, 3171)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if z != 0 {
		goto o
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	A = h - f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	i = l3 + A
	if f != h {
		goto q
	}
	j = 0
r:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k != 0 {
		goto s
	}
t:
	l = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if l == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	E = l - D
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	if l != D {
		goto u
	}
	F = 0
v:
	Fn4180(m, F, l1, l2, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	Fn4191(m, p+24, l1, l2, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	return
g:
	b = p
	goto h
i:
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	I = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if uint32(c) < uint32(I) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+132))
	if uint32(J) <= uint32(c) {
		goto e
	}
	K = Fn4176(m, c, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = K
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	goto j
e:
	t = c - r
	goto w
a:
	return
k:
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	N = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if uint32(d) < uint32(N) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+132))
	if uint32(O) <= uint32(d) {
		goto f
	}
	P = Fn4176(m, d, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = P
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	goto l
f:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	v = d - R
	goto x
m:
	y = l3 + x
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z - U
	goto p
q:
	j = i
	goto r
s:
	B = k - f
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if k != f {
		goto y
	}
	C = 0
z:
	Fn4180(m, C, l1, l2, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto t
y:
	C = l3 + B
	goto z
u:
	F = l3 + E
	goto v
}
func Fn4920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, C, b, f, D, d, E, q, r, F, s, e, t, G, H, u int32
	var g, I, J, v, K, L, h, N, O, w, P, Q, i, R, S, j int32
	var T, U, k, l, n, o, p, x, y, z, A, V, W, X, Y, Z int32
	var aa, B, ab, ac, ad int32
	_ = ac
	c = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto g
	}
	d = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E != 6 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s != 0 {
		e = s
		goto d
	}
	u = 0
i:
	g = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 4 {
		goto j
	}
	v = 2
	K = Fn9548(m, g, b+12, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		k = g
		l = v
		goto e
	}
k:
	if f == 2 {
		goto b
	}
	h = l0 + 80
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if N == 4 {
		goto l
	}
	w = 3
	P = Fn9548(m, h, b+8, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		k = h
		l = w
		goto e
	}
m:
	if f != 4 {
		goto b
	}
	i = l0 + 96
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if R == 4 {
		goto n
	}
	j = 4
	T = Fn9548(m, i, b+j, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto b
	}
	k = i
	l = j
e:
	n = k
	o = l
	p = 0
f:
	x = n
	y = o
	z = p
	A = 9
o:
	Fn9525(m, A, y, 0, z, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
b:
	W = Fn8904(m, u+16, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Y&24576 != 0 {
		goto q
	}
r:
	ac = 25709124
	*(*int32)(unsafe.Add(a, _consts[8])) = 52
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[9])) = ad
	goto c
g:
	Fn9524(m, 2, 4)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		x = c
		y = c
		z = c
		A = 1
		goto o
	}
a:
	return
d:
	t = 16
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = Fn27955(m, e+t)
	a = m.M
	if G == H {
		u = e
		goto i
	}
	n = d
	o = 1
	p = t
	goto f
h:
	q = 1
	r = Fn9542(m, d, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if r != 0 {
		e = r
		goto d
	}
	n = d
	o = q
	p = 16
	goto f
j:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	goto m
n:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z == 0 {
		goto s
	}
	B = 0
	Fn8924(m, B, 2, 8940473, B)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto r
s:
	Fn9533(m, 3, 8551689, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4979(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, v, b, e, w, x, y, z, A, B, i, j, C, f, D, E int32
	var k, F, G, g, H, l, n, I, J, o, p, q, r, s, t, K int32
	var L, c, d, N, O, P, Q, R, S, T, U, V, W, u int32
	var X int64
	h = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == h {
		goto d
	}
	i = 1
	if base.B2i32(e != i)&base.B2i32(uint32(e) < 3) == 0 {
		goto e
	}
	f = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 4 {
		goto f
	}
	k = 1
	F = Fn9548(m, f, b+12, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		o = f
		p = k
		goto g
	}
h:
	g = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto i
	}
	n = 2
	I = Fn9548(m, g, b+8, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto j
	}
	o = g
	p = n
g:
	q = o
	r = p
	s = 9
k:
	t = 0
	Fn9525(m, s, r, t, t, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
d:
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if x == 0 {
		goto l
	}
m:
	m.T0[w].(func(*base.Module, int32, int32))(m, b+16, 25545748)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(B) >> 1)
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	Fn4943(m)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = 1
		*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(z)
		goto m
	}
a:
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c < d {
		goto n
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if O == 0 {
		goto o
	}
p:
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	if R == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[V].(func(*base.Module, int32, int32))(m, b+16, 25545748)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	u = d + base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_add(base.F64_sub(base.F64_convert_i32_s(c), base.F64_convert_i32_s(d)), float64(1)), base.F64_mul(base.F64_convert_i64_u(int64(uint64(X)>>1)), float64(4.656612873077393e-10))))
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto b
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = L
	goto c
e:
	j = 2
	Fn9524(m, j, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 0
	r = h
	s = i
	goto k
f:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = l
	goto c
n:
	Fn9533(m, 2, 9235195, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	Fn4943(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(Q)
	goto p
q:
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, 25545748, d, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = T
	goto r
}
func Fn5326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, W, b, X, Y, Z, w, l, x, aa, y, i, z, f, g, ab int32
	var ac, h, A, B, ad, j, C, D, E, n, o, F, ae, G, af, H int32
	var p, I, q, ag, ah, ai, aj, ak, J, K, L, r, s, N, al, O int32
	var am, P, t, Q, u, an, ao, d, e, R, k, v, S, T, U, ap int32
	var aq, ar, as, at, au, av, aw, V int32
	c = 0
	W = m.G0
	b = W - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	Y = Fn9560(m, X, 8993373, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != -1 {
		goto f
	}
	V = -1
g:
	m.G0 = b + 48
	return V
a:
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w == 0 {
		k = c
		v = c
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x == 0 {
		k = c
		v = c
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+16))
	y = 0
	i = c
	z = x
	f = aa
	g = c
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ab&4 != 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h = ac
	A = f + 24
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B == 0 {
		d = i
		e = g
		goto b
	}
	if h == 0 {
		d = i
		e = g
		goto b
	}
	if B == 10 {
		goto k
	}
	j = f
l:
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C == 5 {
		goto m
	}
	J = C
n:
	if J != 10 {
		d = i
		e = g
		goto b
	}
	K = h + 16
	L = 8544505
	if K == L {
		goto o
	}
	r = K
	s = L
	N = 10
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[14]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[14]))))
	if O == P {
		goto q
	}
	u = O - P
d:
	if u != 0 {
		d = i
		e = g
		goto b
	}
	an = Fn11659(m, j)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = i
	e = an
b:
	R = z - 1
	if R != 0 {
		y = h
		i = d
		z = R
		f = A
		g = e
		goto h
	}
	k = d
	v = e
c:
	S = 1
	T = v & S
	if k != 0 {
		goto r
	}
	U = S
s:
	Fn5440(m, b+24, T+U, 9061241, 11)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5480(m, b+24, aq, ar, l1, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if k != 0 {
		goto t
	}
u:
	if T != 0 {
		goto v
	}
w:
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l2))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aw
	V = 0
	goto g
i:
	h = y
	A = f + 16
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	j = ad + 8
	goto l
m:
	D = h + 16
	E = 8456438
	if D == E {
		goto x
	}
	n = D
	o = E
	F = 5
y:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[14]))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[14]))))
	if G == H {
		goto z
	}
	q = G - H
e:
	if q == 0 {
		goto A
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	J = ak
	goto n
x:
	q = 0
	goto e
B:
	q = 0
	goto e
z:
	p = 1
	I = F - p
	if I != 0 {
		n = n + p
		o = o + p
		F = I
		goto y
	}
	goto B
A:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ag == 4 {
		goto C
	}
	ai = Fn11633(m, j, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = ai
	e = g
	goto b
C:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	d = ah
	e = g
	goto b
o:
	u = 0
	goto d
D:
	u = 0
	goto d
q:
	t = 1
	Q = N - t
	if Q != 0 {
		r = r + t
		s = s + t
		N = Q
		goto p
	}
	goto D
r:
	U = 2
	goto s
t:
	Fn5476(m, b+24, k)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038242
	goto u
v:
	Fn5441(m, b+24, 9049380, 10)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038241
	goto w
}
func Fn5406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, u, i, K, L, o, N, v, O, w, c, j, x, e, k, P int32
	var Q, R, f, y, z, A, S, T, B, U, V, C, D, p, W, q int32
	var d, l, E, r, s, F, t, X, g, Y, Z, aa, ab, b, ac, ad int32
	var G, ae, H, af, I, J, ag, n, ah int32
	h = 0
	u = m.G0
	i = u + -64
	m.G0 = i
	Fn5441(m, l0, 9042938, 7)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = Fn9485(m, L<<2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if v == 0 {
		n = h
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = h
	c = O
	j = h
	x = v
	e = 65535
	k = h
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if P&4 != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = Q
	y = R
	z = k
	A = c + 24
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S == 0 {
		d = j
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o+j<<2))) = c
	if f != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	B = u + -48
	U = Fn9111(m, B, 40, 8889303, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = B
	D = U
j:
	p = j + 1
	Fn5480(m, l0, C, D, l2, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l3 == 0 {
		d = p
		l = e
		goto c
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if e == 65535 {
		d = p
		l = q
		goto c
	}
	if e != q {
		goto k
	}
	d = p
	l = q
c:
	E = x - 1
	if E != 0 {
		w = f
		c = A
		j = d
		x = E
		e = l
		k = z
		goto f
	}
	r = 0
	if d <= r {
		n = r
		goto b
	}
	s = o
	F = d
l:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if X == 6 {
		goto m
	}
	aa = Fn11646(m, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	b = aa
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5441(m, l0, b+16, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if G&64 != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	H = ae - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto d
	}
	if G&128 != 0 {
		goto n
	}
	Fn9438(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	I = F - 1
	if I != 0 {
		s = s + 4
		F = I
		goto l
	}
	n = r
b:
	Fn9438(m, o)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		m.G0 = i - -64
		return n
	}
a:
	return 0
k:
	J = 0
	Fn8924(m, J, 2, 9286742, J)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = -1
	goto b
g:
	f = w
	y = k
	z = k + 1
	A = c + 16
	goto h
i:
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = f + 16
	D = T
	goto j
m:
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Y&64 != 0 {
		b = g
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
	b = g
	goto e
n:
	Fn27978(m, b)
	a = m.M
	goto d
}
func Fn5505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, r, s, t, d, u, v, w, c, x, y, z, A, B, C int32
	var f, D, E, F, G, g, H, h, I, J, K, i, L, j, e, N int32
	var O, P, Q, R, S, T, U, k, V, W, X, Y, l, Z, n, aa int32
	var ab, o int32
	var p int64
	_, _ = S, W
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	if l2 < 0 {
		goto g
	}
	s = Fn11253(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	d = Fn5458(m, l0, b+20)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	v = Fn5456(m, l0, b+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto h
	}
i:
	Fn9438(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Y == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	n = Z - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	o = -1
j:
	m.G0 = b + 48
	return o
c:
	o = 0
	goto j
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+158)))
	if r != 1 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
a:
	return 0
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9593(m, l1, d, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn11256(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if l3 == -559038242 {
		goto l
	}
	if c == 0 {
		goto e
	}
	j = c
m:
	e = Fn5458(m, l0, b+28)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5459(m, l0, e, P, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = Fn11301(m, R, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn9438(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	k = j - 1
	if k != 0 {
		j = k
		goto m
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = Fn11300(m, V, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 <= c {
		goto k
	}
	goto i
l:
	if c != 0 {
		goto o
	}
p:
	Fn5506(m, b, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
o:
	f = c
q:
	D = Fn5456(m, l0, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 <= D {
		goto r
	}
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if G == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	h = H - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
t:
	Fn5457(m, l0, b, 2, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = f - 1
	if i != 0 {
		f = i
		goto q
	}
	goto p
r:
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if F == 2 {
		goto t
	}
	goto s
n:
	Fn9588(m, b, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, t, b, j, c, u, v, w, i, g, x, h, y, z, A, B int32
	var C, D, E, k, l, F, G, H, I, J, K, L, N, O, P, Q int32
	var n, R, o, S, T, p, q, U, r, V, W, X, Y, Z, aa, d int32
	var s, e int32
	_ = Z
	f = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l2 <= f {
		e = f
		goto c
	}
	j = l2
	c = f
e:
	u = Fn5451(m, l0, b+8, b+4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u < 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch w - 36 {
	case 0:
		goto f
	default:
	case 6:
		goto g
	case 22:
		goto h
	}
d:
	p = -1
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		e = p
		goto c
	}
	Fn9438(m, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = p
c:
	m.G0 = b + 32
	return e
i:
	e = 0
	goto c
b:
	s = j - 1
	if s != 0 {
		j = s
		c = d
		goto e
	}
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r != 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn11300(m, Y, b+16)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		d = c
		goto b
	}
a:
	return 0
g:
	K = Fn11253(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = Fn5526(m, l0, b+16, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto j
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if Q == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	o = R - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	I = Fn11843(m, b+12, 0, 8889303, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = I
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = Fn5452(m, l0, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto m
	}
	if h != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = i
	goto b
m:
	if h == 0 {
		goto o
	}
	Fn9573(m, l1, h, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = c
	goto b
o:
	e = -1
	goto c
n:
	Fn9578(m, l1, h, c, g, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = c
	goto b
l:
	Fn9572(m, l1, l, c, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = c
	goto b
k:
	Fn9579(m, l1, r, c, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = c
	goto b
}
func Fn5583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, c, g, N, i, O, P, r, s, Q, R, t, aE, u, aF, aG int32
	var aH, b, d, aI, aJ, S, v, w, j, aK, T, h, U, e, aL, V int32
	var W, k, X, x, y, aM, aN, Y, l, Z, aO, z, aa, ab, ac, ad int32
	var A, aP, ae, aQ, af, n, ag, B, C, aR, aS, ah, o, ai, aT, D int32
	var aj, ak, al, am, E, aU, an, aV, ao, ap, F, aq, G, H, aW, ar int32
	var p, as, at, I, aX, aY, J, au, av, K, aZ, aw, a0, f, ax, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, ay, a9, ba, bb, bc, bd, L, be, az int32
	var bf, bg, bh, aA, aB, bi, aC, bj, q int32
	aD = m.G0
	c = aD - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = -1
	i = l1 + 16
	O = Fn27955(m, i)
	a = m.M
	if uint32(O-257) < 4294967040 {
		t = N
		goto f
	}
	P = O
	r = i
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32((s&223-65)&255) < 26 {
		goto d
	}
	if uint32((s-48)&255) < 10 {
		goto d
	}
	if s&254 == 44 {
		goto d
	}
	t = -1
f:
	if t == -1 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+108))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	b = u + aH
	d = Fn9485(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+108))
	v = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if v != 0 {
		goto j
	}
k:
	if u != 0 {
		goto l
	}
m:
	w = 0
	if b <= w {
		h = w
		goto g
	}
	j = w
n:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+j))))
	if aK == 123 {
		h = j
		goto g
	}
	T = j + 1
	if b != T {
		j = T
		goto n
	}
o:
	if b <= 0 {
		goto p
	}
	W = 0
	if b != 1 {
		goto q
	}
	ad = d
	A = W
r:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ae = 8
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32((aP^int32(uint32(A&65280)>>(uint(ae)%32)))<<1)+uint32(_consts[15]))))
	f = aQ ^ A<<(uint(ae)%32)
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	ax = 0
	a1 = Fn5471(m, ax, ax, c+28, 9037432, 8580241, c+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a6 = Fn5927(m, g, base.I32_extend16_s(f&16383), a5, a1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if 0 <= a6 {
		goto s
	}
t:
	ay = 0
	Fn8924(m, ay, 8, 8838658, ay)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn9438(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	q = -1
e:
	m.G0 = c + 32
	return q
u:
	t = 0
	goto f
d:
	Q = 1
	R = P - Q
	if R != 0 {
		P = R
		r = r + Q
		goto h
	}
	goto u
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	Fn8924(m, 0, 8, 8569562, c)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		q = N
		goto e
	}
a:
	return 0
j:
	base.MemoryCopy(m, d, S+16, v)
	goto k
l:
	base.MemoryCopy(m, d+v, i, u)
	goto m
v:
	if e <= 0 {
		goto w
	}
	ao = d + h
	ap = 0
	if e != 1 {
		goto x
	}
	av = ao
	K = ap
y:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	aw = 8
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32((aZ^int32(uint32(K&65280)>>(uint(aw)%32)))<<1)+uint32(_consts[15]))))
	f = a0 ^ K<<(uint(aw)%32)
	goto b
c:
	if b <= 0 {
		goto z
	}
	af = 0
	if b != 1 {
		goto A
	}
	am = d
	E = af
B:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = 8
	aV = int32(*(*uint16)(unsafe.Add(a, uint32((aU^int32(uint32(E&65280)>>(uint(an)%32)))<<1)+uint32(_consts[15]))))
	f = aV ^ E<<(uint(an)%32)
	goto b
C:
	if h^-1+b == e {
		goto c
	}
	if e != 0 {
		goto v
	}
	goto c
g:
	if b == h {
		goto o
	}
	U = h + 1
	if b <= U {
		goto c
	}
	e = 0
D:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e+(d+U)))))
	if aL == 125 {
		goto C
	}
	V = e + 1
	if h^-1+b != V {
		e = V
		goto D
	}
	goto c
p:
	f = 0
	goto b
q:
	k = d
	X = b & 2147483646
	x = W
E:
	y = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k+y))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	Y = 65280
	l = 8
	Z = int32(*(*uint16)(unsafe.Add(a, uint32((aN^int32(uint32(x&Y)>>(uint(l)%32)))<<(uint(y)%32))+uint32(_consts[15]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32((aM^int32(uint32((Z^x<<(uint(l)%32))&Y)>>(uint(l)%32)))<<(uint(y)%32))+uint32(_consts[15]))))
	z = aO ^ Z<<(uint(l)%32)
	aa = 2
	ab = k + aa
	ac = X - aa
	if ac != 0 {
		k = ab
		X = ac
		x = z
		goto E
	}
	if b&1 == 0 {
		f = z
		goto b
	}
	ad = ab
	A = z
	goto r
z:
	f = 0
	goto b
A:
	n = d
	ag = b & 2147483646
	B = af
F:
	C = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(n+C))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ah = 65280
	o = 8
	ai = int32(*(*uint16)(unsafe.Add(a, uint32((aS^int32(uint32(B&ah)>>(uint(o)%32)))<<(uint(C)%32))+uint32(_consts[15]))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32((aR^int32(uint32((ai^B<<(uint(o)%32))&ah)>>(uint(o)%32)))<<(uint(C)%32))+uint32(_consts[15]))))
	D = aT ^ ai<<(uint(o)%32)
	aj = 2
	ak = n + aj
	al = ag - aj
	if al != 0 {
		n = ak
		ag = al
		B = D
		goto F
	}
	if b&1 == 0 {
		f = D
		goto b
	}
	am = ak
	E = D
	goto B
w:
	f = 0
	goto b
x:
	F = ao
	aq = e & 2147483646
	G = ap
G:
	H = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(F+H))))
	ar = 65280
	p = 8
	as = int32(*(*uint16)(unsafe.Add(a, uint32((aW^int32(uint32(G&ar)>>(uint(p)%32)))<<(uint(H)%32))+uint32(_consts[15]))))
	at = 2
	I = F + at
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((as^G<<(uint(p)%32))&ar)>>(uint(p)%32))^aX)<<(uint(H)%32))+uint32(_consts[15]))))
	J = aY ^ as<<(uint(p)%32)
	au = aq - at
	if au != 0 {
		F = I
		aq = au
		G = J
		goto G
	}
	if e&1 == 0 {
		f = J
		goto b
	}
	av = I
	K = J
	goto y
H:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn9438(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	L = Fn5906(m, g, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if L == 0 {
		goto I
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	if bg == 0 {
		goto J
	}
	aB = 0
	Fn8924(m, aB, 8, 8798510, aB)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aC = -1
K:
	Fn5905(m, L, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	q = aC
	goto e
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	if a8 == 0 {
		goto H
	}
	goto t
I:
	az = 0
	Fn8924(m, az, 8, 8798510, az)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	q = -1
	goto e
J:
	bh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bh != 1 {
		goto L
	}
	aA = 0
M:
	aC = aA
	goto K
L:
	aA = -1
	goto M
}
func Fn5629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, l, o, c, G, f, g, H, p, I, d, J, q, h int32
	var e, i, r, K, L, N, s, O, t, P, u, v, k, Q, R, w int32
	var n, j, x, S, T, U, y, V, z, W, X, Y, A, Z, B, aa int32
	var ab, ac, C, ad, D, ae, af, ag int32
	var ah, ai, aj, ak, al int64
	_ = S
	E = m.G0
	b = E - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(F)+24))
	o = l + 1
	c = Fn9493(m, o, 16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = Fn27955(m, l0)
	a = m.M
	g = Fn9485(m, f&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	p = g + 16
	if f != 0 {
		goto h
	}
i:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	d = Fn9462(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 103079215104
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	ah = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aj
	if q < l {
		goto j
	}
k:
	S = Fn10029(m, l2, b+16, b, o, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if U == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	z = V - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if Y == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	B = Z - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ac == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ad - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	Fn9438(m, c)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
h:
	base.MemoryCopy(m, p, l0, f)
	goto i
j:
	h = c + 16
	e = 0
l:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if K&4 != 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t+(P|e)<<2)))
	if u == -1 {
		n = r
		goto b
	}
	v = u
n:
	k = v + t
	Q = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if Q != e {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if R != 0 {
		goto f
	}
	j = k
g:
	if j == 0 {
		goto o
	}
	ak = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(h))) = al
p:
	x = e + 1
	if l != x {
		h = h + 16
		e = x
		goto l
	}
	goto k
b:
	j = n
	goto g
m:
	L = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(e) < uint32(L) {
		goto q
	}
r:
	j = 0
	goto g
q:
	N = *(*int32)(unsafe.Add(a, uint32(i)+16))
	s = N + e<<4
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if O != 0 {
		n = s
		goto b
	}
	goto r
s:
	n = r
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if w != -1 {
		v = w
		goto n
	}
	goto s
o:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	goto p
}
func Fn5643(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9028331, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5929(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4220
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5644(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9082562, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5929(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4220
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5645(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9028331, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5930(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4221
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5666(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9107955, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5950(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4230
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5668(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5372(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5942(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4232
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5672(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5377(m, l0, h, 9061265, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5939(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4234
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5673(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9073898, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5687(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9073905, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5688(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9118597, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5689(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9040646, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5941(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4233
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5311(m, l0, h, 9061196, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5949(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4229
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5691(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5339(m, l0, h, 9061206, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5953(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5704(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9078189, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5705(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9078183, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5706(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9118583, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5707(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5311(m, l0, h, 9106926, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5931(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4236
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5708(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5339(m, l0, h, 9106981, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5978(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4237
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5712(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5313(m, l0, h, 9022519, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5311(m, l0, h, 9085626, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5714(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5311(m, l0, h, 9085648, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5715(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9073945, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9036681, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5937(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4239
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5717(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9043872, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5941(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4233
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5312(m, l0, h, 9028210, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5929(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4220
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5312(m, l0, h, 9028210, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5930(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4221
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5722(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9081758, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5959(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4240
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5312(m, l0, h, 9037423, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5949(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4229
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5731(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5392(m, l0, h, 9078188, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5953(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5732(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5392(m, l0, h, 9078174, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5953(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5392(m, l0, h, 9109464, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5953(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5734(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5392(m, l0, h, 9109451, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5953(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5736(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5376(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5933(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4241
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5355(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5980(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4242
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5743(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9064189, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5928(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4243
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5754(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9109465, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9109452, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5757(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5315(m, l0, h, 9026835, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5763(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5315(m, l0, h, 9013471, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5929(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4220
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5764(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5317(m, l0, h, 9114433, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5929(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4220
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5771(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5317(m, l0, h, 9114442, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5941(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4233
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5781(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9114367, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5952(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4245
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9114381, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5952(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4245
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9106933, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5952(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4245
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5327(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5944(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4246
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5788(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5330(m, l0, h, 9072455, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5944(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4246
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5789(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5330(m, l0, h, 9058504, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5944(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4246
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5326(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5933(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4247
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9106947, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5952(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4245
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5336(m, l0, h, 9013281, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5941(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4233
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5796(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5336(m, l0, h, 9013293, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5941(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4233
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5797(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5337(m, l0, h, 9022537, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5804(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5379(m, l0, h, 9066257, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5953(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5805(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5382(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5947(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4249
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5812(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5338(m, l0, h, 9066308, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5956(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4251
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5814(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5338(m, l0, h, 9066316, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5956(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4251
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5860(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5339(m, l0, h, 9091051, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5937(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4239
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5861(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5339(m, l0, h, 9041162, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5953(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5863(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5386(m, l0, h, 9037143, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5953(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5864(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5386(m, l0, h, 9066265, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5953(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5865(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5389(m, l0, h, 9061168, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5953(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5866(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5389(m, l0, h, 9066278, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5953(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5390(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5943(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4256
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5875(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5422(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5952(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4245
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5876(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9118589, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5877(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9076649, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5878(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9067199, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5967(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4257
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5879(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5311(m, l0, h, 9061186, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5949(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4229
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5881(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5377(m, l0, h, 9061253, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5939(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4234
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5884(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5424(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5969(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4259
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5885(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5425(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5927(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5968(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4260
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn6309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, j, t, u, v, h, g, w, d, c, x, k, y, z, l int32
	var A, B, C, D, f, E, e, F, n, G, H, I, J, i, K, L int32
	var N, O, o, P, p, Q, R, S, T, U, q, V, W, X, Y, r int32
	_ = K
	s = m.G0
	b = s - 32
	m.G0 = b
	j = Fn8012(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	u = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if u == 1 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l1 != 0 {
		goto i
	}
j:
	Fn6310(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn8013(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = 0
k:
	m.G0 = b + 32
	return r
a:
	return 0
g:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(v)
	goto h
b:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn8013(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = -1
	goto k
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	q = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	Fn6310(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
i:
	h = l0 + l1
	g = l0
m:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	d = w & 127
	if uint32(h) <= uint32(g+d) {
		goto b
	}
	c = Fn9485(m, d&120+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if d != 0 {
		goto n
	}
o:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z + d + 1
	l = Fn8017(m, b+28)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn8018(m, l, b+24, h, b+28)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	D = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if D != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[22]))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if E != 7 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(F) < 2 {
		goto p
	}
	n = Fn11278(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if H&64 != 0 {
		i = n
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I - 1
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = J
e:
	K = Fn11285(m, i, c, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 != 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	o = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto f
	}
	Fn9438(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(p) < uint32(h) {
		g = p
		goto m
	}
	goto j
n:
	base.MemoryCopy(m, k, g+1, d)
	goto o
p:
	i = e
	goto e
}
func Fn6323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, t, u, v, w, h, x, b, c, y, k, z, l, A, i int32
	var B, d, e, C, n, D, o, E, F, G, H, I, J, K, j, L int32
	var f, g, N, p, O, q, P int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto b
	}
	t = Fn11253(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	v = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn9572(m, l1, 8819526, 8, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[24]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if x&64 != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = Fn9485(m, b&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if b != 0 {
		goto d
	}
e:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b+k))) = uint8(z)
	l = c
f:
	Fn9576(m, l1, 8738387, 4, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[25]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if B&64 != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e = Fn9485(m, d&-8+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto h
	}
i:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(D)
	o = e
j:
	Fn9576(m, l1, 8675213, 6, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	Fn9574(m, l1, 8805228, 6, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	Fn9574(m, l1, 8920470, 11, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	Fn9574(m, l1, 8401484, 8, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[29]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if L&64 != 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	g = Fn9485(m, f&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	p = g + 16
	if f != 0 {
		goto l
	}
m:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(O)
	q = g
n:
	Fn9576(m, l1, 8786856, 8, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
b:
	Fn9523(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
c:
	l = h
	goto f
d:
	base.MemoryCopy(m, k, h+16, b)
	goto e
g:
	o = i
	goto j
h:
	base.MemoryCopy(m, n, i+16, d)
	goto i
k:
	q = j
	goto n
l:
	base.MemoryCopy(m, p, j+16, f)
	goto m
}
func Fn6412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, g, I, t, h, u, J, v, j, K, k, L, N, c, d, O int32
	var w, P, x, y, b, z, l, A, n, o, B, Q, C, i, R, S int32
	var T, p, q, U, V, W, r, X, Y, e, f, Z, D, aa, ab, ac int32
	var ad, E, F, s, ae, G int32
	H = m.G0
	g = H - 16
	m.G0 = g
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I != 1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if t != 0 {
		goto f
	}
g:
	if l2 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if y == 0 {
		goto e
	}
	b = y
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = 9212347
	if l == A {
		goto i
	}
	if l == 0 {
		goto j
	}
	n = l
	o = A
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B != Q {
		goto l
	}
	C = 1
	if B != 0 {
		n = n + C
		o = o + C
		goto k
	}
	i = 1
d:
	if i == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if S != 0 {
		goto m
	}
	p = 9355702
n:
	q = Fn398(m, b, g+15)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = Fn27955(m, p)
	a = m.M
	r = Fn11294(m, V, p, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if Y == 1 {
		goto o
	}
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if ab != 1 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[ac].(func(*base.Module, int32))(m, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E != 0 {
		b = E
		goto h
	}
e:
	if l1 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto b
	}
	s = F
q:
	Fn6412(m, s, 1, l2, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if G != 0 {
		s = G
		goto q
	}
b:
	m.G0 = g + 16
	return
f:
	h = t
r:
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if v != 0 {
		goto s
	}
	j = 9355702
t:
	K = Fn27955(m, j)
	a = m.M
	k = Fn11294(m, J, j, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N == 1 {
		goto u
	}
v:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 0 {
		h = x
		goto r
	}
	goto g
s:
	j = v
	goto t
a:
	return
u:
	c = Fn27955(m, u)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	w = d + 16
	if c != 0 {
		goto w
	}
x:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c+w))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	goto v
w:
	base.MemoryCopy(m, w, u, c)
	goto x
i:
	i = 1
	goto d
j:
	i = 0
	goto d
l:
	i = 0
	goto d
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = T
	goto n
o:
	e = Fn27955(m, q)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	D = f + 16
	if e != 0 {
		goto y
	}
z:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(e+D))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	goto p
y:
	base.MemoryCopy(m, D, q, e)
	goto z
}
func Fn6597(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, N, d, O, p, P, b, Q, x, y, R, c, S, z, q, B int32
	var A, C, D, r, T, E, F, U, V, W, X, Y, j, e, Z, s int32
	var aa, ab, ac, G, ad, k, f, ae, t, af, ag, ah, H, ai, l, g int32
	var aj, u, ak, al, am, I, an, n, h, ao, v, ap, aq, ar, J, as int32
	var o, i, at, w, au, av, aw, K, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR int64
	_, _, _ = U, V, W
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != 0 {
		goto b
	}
	d = Fn9476(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 5360119185408
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	p = d + 16
	P = m.G0
	b = P - 3840
	m.G0 = b
	Fn27474(m, b, 32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = 0
	y = base.I32_wrap_i64(int64(32))
	R = m.G0
	c = R - 240
	m.G0 = c
	Fn2143(m, c)
	a = m.M
	S = 7936
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = x
	if y != 0 {
		goto c
	}
d:
	U = Fn27470(m, c, b+3744, 96)
	a = m.M
	m.G0 = c + 240
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	V = Fn27377(m, b+2496, b+96, b+3680)
	a = m.M
	W = Fn27443(m, b - -64, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = m.G0
	j = Y - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b + 3744
	e = 0
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+e))) = uint8(s)
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(aa+e+1))) = uint8(s)
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(ab+e+2))) = uint8(s)
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(ac+e+3))) = uint8(s)
	G = e + 4
	if 96 != G {
		e = G
		goto e
	}
	ad = m.G0
	k = ad - 16
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b + 3680
	f = 0
f:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+f))) = uint8(t)
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(af+f+1))) = uint8(t)
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(ag+f+2))) = uint8(t)
	ah = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(ah+f+3))) = uint8(t)
	H = f + 4
	if 64 != H {
		f = H
		goto f
	}
	base.MemoryCopy(m, d+48, b+2496, int32(1184))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d+1256))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d+1248))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d+1240))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d+1232))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(p))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aR
	ai = m.G0
	l = ai - 16
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b + 96
	g = 0
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+g))) = uint8(u)
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(ak+g+1))) = uint8(u)
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(al+g+2))) = uint8(u)
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(am+g+3))) = uint8(u)
	I = g + 4
	if 2400 != I {
		g = I
		goto g
	}
	an = m.G0
	n = an - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b + 32
	h = 0
h:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+h))) = uint8(v)
	ap = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(ap+h+1))) = uint8(v)
	aq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(aq+h+2))) = uint8(v)
	ar = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(ar+h+3))) = uint8(v)
	J = h + 4
	if 32 != J {
		h = J
		goto h
	}
	as = m.G0
	o = as - 16
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	i = 0
i:
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(at+i))) = uint8(w)
	au = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*uint8)(unsafe.Add(a, uint32(au+i+1))) = uint8(w)
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*uint8)(unsafe.Add(a, uint32(av+i+2))) = uint8(w)
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*uint8)(unsafe.Add(a, uint32(aw+i+3))) = uint8(w)
	K = i + 4
	if 32 != K {
		i = K
		goto i
	}
	m.G0 = b + 3840
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+1264)) = uint8(ax)
	return
b:
	Fn9523(m)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		return
	}
a:
	return
c:
	z = x
	q = x
j:
	if z == 136 {
		goto k
	}
	A = z
l:
	C = 136 - A
	D = y - q
	if uint32(C) < uint32(D) {
		goto m
	}
	r = D
n:
	Fn27369(m, c, b+q, A, r)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+224))
	E = T + r
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = E
	F = r + q
	if uint32(F) < uint32(y) {
		z = E
		q = F
		goto j
	}
	goto d
k:
	Fn27368(m, c)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = B
	A = B
	goto l
m:
	r = C
	goto n
}
func Fn6922(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, P, b, p, Q, q, R, r, S, s, t, u, v, T, d, j int32
	var U, w, x, V, W, X, c, Y, Z, aa, y, ab, ac, e, ad, ae int32
	var af, z, ag, A, ah, B, C, h, ai, aj, D, k, f, ak, al, am int32
	var E, an, ao, ap, aq, ar, as, at, F, au, av, l, G, aw, ax, ay int32
	var H, az, I, aA, J, K, i, aB, aC, L, n, g, aD, aE, aF, N int32
	var aG, aH, aI, aJ, aK, aL, aM, O, aN, aO, aP, aQ, aR, aS, aT int32
	_, _, _, _, _, _, _ = W, ab, an, au, aG, aN, aS
	o = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	p = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q != p {
		goto i
	}
	r = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 7 {
		goto j
	}
	s = 9
	t = r
	u = 6
	v = 1
k:
	Fn9525(m, s, v, 0, u, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = d - 16
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	w = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if w&1 != 0 {
		goto l
	}
	if w&2 == 0 {
		goto m
	}
	x = 9223333
n:
	V = *(*int32)(unsafe.Add(a, _consts[31]))
	W = Fn9980(m, V, x, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
i:
	q = 1
	Fn9524(m, q, q)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		s = p
		t = o
		u = o
		v = 0
		goto k
	}
a:
	return
m:
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Y != 2 {
		goto o
	}
	e = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ad&4 != 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A+(ah|e)<<2)))
	if B == -1 {
		k = e
		goto c
	}
	C = B
q:
	h = C + A
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ai != e {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aj != 0 {
		goto e
	}
	f = h
f:
	if f != 0 {
		goto r
	}
s:
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	E = 0
	an = Fn10001(m, E, E, 8492129, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
l:
	x = 9222753
	goto n
o:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	y = 0
	ab = Fn10001(m, y, y, 8492129, b - -64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
t:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9568(m, d, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[32]))
	if ar != 0 {
		goto u
	}
	l = 1
	G = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aw&4 != 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I+(aA|l)<<2)))
	if J == -1 {
		n = G
		goto d
	}
	K = J
w:
	i = K + I
	aB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aB != l {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aC != 0 {
		goto g
	}
	g = i
h:
	if g != 0 {
		goto x
	}
y:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	N = 0
	aG = Fn10001(m, N, N, 8492129, b+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
c:
	f = k
	goto f
p:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(e) < uint32(ae) {
		goto z
	}
A:
	f = 0
	goto f
z:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = af + 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if ag != 0 {
		k = z
		goto c
	}
	goto A
B:
	k = e
	goto c
e:
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if D != -1 {
		C = D
		goto q
	}
	goto B
r:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ak == 7 {
		goto t
	}
	goto s
u:
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	F = 0
	au = Fn10001(m, F, F, 8492129, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
C:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = Fn6920(m, aI, j, l0+16, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+20)))
	if aQ&1 == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, _consts[31]))
	aS = Fn9980(m, aR, 9222753, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
d:
	g = n
	goto h
v:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(l) < uint32(ax) {
		goto E
	}
F:
	g = 0
	goto h
E:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = ay + 16
	az = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if az != 0 {
		n = H
		goto d
	}
	goto F
G:
	n = G
	goto d
g:
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L != -1 {
		K = L
		goto w
	}
	goto G
x:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aD == 7 {
		goto C
	}
	goto y
D:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM
	O = 0
	aN = Fn10001(m, O, O, 8492129, b+32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7311(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, K, b, j, L, g, N, k, O, P, l, u, v, Q, R, w int32
	var x, S, T, U, y, V, W, z, X, e, n, Y, Z, o, aa, ab int32
	var A, B, c, d, ac, C, ad, p, q, D, E, F, h, G, i, H int32
	var ae, af, ag, f, I, ah, ai, r, s, J, aj, ak, al int32
	var am, an int64
	t = 0
	K = m.G0
	b = K - 96
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	if j == t {
		goto g
	}
	k = l0 + 48
	O = Fn9627(m, k, b+32, b+12, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto h
	}
	Fn9622(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = j - 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	if w != 0 {
		goto i
	}
	x = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if S&8 != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if y != 0 {
		goto l
	}
m:
	z = 0
	Fn11869(m, z, 8776283, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
g:
	Fn9524(m, 1, -1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto b
	}
a:
	return
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l != 0 {
		goto n
	}
	u = 9
o:
	if l != 0 {
		goto p
	}
	v = 12
q:
	Fn9525(m, u, 1, l, v, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
n:
	u = 2
	goto o
p:
	v = 0
	goto q
i:
	x = l0 - -64
	goto j
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9525(m, 10, j, T, 0, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 80
	if l0 == 0 {
		goto d
	}
	e = l0
s:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if Y == 8 {
		goto t
	}
	if n != 0 {
		B = n
		goto u
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o != 0 {
		goto v
	}
w:
	A = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if A != 0 {
		e = A
		goto s
	}
d:
	B = 0
u:
	c = B
x:
	if c == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == 0 {
		goto e
	}
	if c != d {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
e:
	ae = Fn10030(m, b+32, b+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	switch ag {
	case 0:
		goto b
	default:
	case 10:
		goto A
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	an = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = an
	goto b
l:
	V = *(*int32)(unsafe.Add(a, uint32(y)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if W != 0 {
		goto r
	}
	goto m
t:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c = Z
	goto x
v:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aa != 1 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ab != 0 {
		goto d
	}
	goto w
y:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ac&1 != 0 {
		goto B
	}
	F = c
C:
	h = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(h == d)
	if h == d {
		i = G
		goto f
	}
	if h != 0 {
		F = h
		goto C
	}
	i = G
f:
	H = i
D:
	if H == 0 {
		goto e
	}
	goto z
B:
	C = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if C == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+288))
	p = ad
	q = C - 1
F:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = base.B2i32(D == d)
	if D == d {
		i = E
		goto f
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto F
	}
	i = E
	goto f
E:
	H = 0
	goto D
A:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I == 1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I - 1
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	J = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	aj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	if J&65280 == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
	goto c
G:
	am = *(*int64)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	Fn9481(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, q, F, G, H, b, I, r, c, J, d, s, K, t, u, L int32
	var N, v, w, l, x, n, y, z, A, B, O, C, D, o, E, e int32
	var f, p, P, Q, R, S, T, U, V, W, X, g, h, i, j, Y int32
	k = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == 2 {
		goto e
	}
	b = q
f:
	if uint32(b-5) <= 4294967292 {
		goto g
	}
	r = l0 + 48
	c = 9
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != c {
		goto h
	}
	d = l0 - -64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if s != 6 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	v = N
j:
	w = v
	l = 0
k:
	if b == 2 {
		goto l
	}
	n = l0 + 80
	y = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z != 6 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C == 0 {
		o = y
		goto c
	}
	D = C
n:
	o = D + 16
c:
	if b == 4 {
		goto o
	}
	E = 0
p:
	e = o
	f = E
q:
	p = Fn7794(m, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if p == 0 {
		goto r
	}
	if l != 0 {
		goto s
	}
	if e == 0 {
		goto t
	}
	if f == 0 {
		goto u
	}
	Fn9268(m, p, w+16, e, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
d:
	return
b:
	Fn9525(m, j, i, 0, g, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
e:
	Fn11863(m, 8192, 8945027, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[32]))
	if G != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = H
	goto f
a:
	return
g:
	Fn9524(m, 2, 4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = 0
	h = k
	i = k
	j = 1
	goto b
h:
	g = 14
	h = r
	i = 1
	j = c
	goto b
i:
	if s == 7 {
		goto v
	}
	t = 2
	u = Fn9542(m, d, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if u != 0 {
		v = u
		goto j
	}
	g = 26
	h = d
	i = t
	j = c
	goto b
v:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	w = k
	l = K
	goto k
l:
	x = 0
	e = x
	f = x
	goto q
m:
	if z == 1 {
		o = y
		goto c
	}
	A = 3
	B = Fn9542(m, n, A)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if B != 0 {
		D = B
		goto n
	}
	g = 5
	h = n
	i = A
	j = c
	goto b
o:
	E = l0 + 96
	goto p
r:
	Fn9532(m, 1, 8433560, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
s:
	if e != 0 {
		goto w
	}
	if f != 0 {
		goto x
	}
	T = Fn7796(m, p, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
w:
	Fn9533(m, 3, 8414001, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
x:
	Fn9533(m, 4, 8414065, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
t:
	Fn9533(m, 3, 8756707, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
u:
	Fn9533(m, 4, 8756773, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return
}
func Fn7987(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, c, a, h, i, q, d, e, l, n, r, f, j, o, p, k int32
	var s int32
	if l1 != 0 {
		goto c
	}
	k = l0
d:
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(s)
	return k - l0
c:
	g = l1
	c = l0
	a = l0
e:
	h = g - 1
	i = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if i == 43 {
		goto f
	}
	if uint32(h) < 2 {
		goto a
	}
	if i != 37 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if base.B2i32(uint32(d-48) < 10)|base.B2i32(uint32(d|32-97) < 6) == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if base.B2i32(uint32(e-48) < 10)|base.B2i32(uint32(e|32-97) < 6) == 0 {
		goto a
	}
	l = 6
	n = 9
	r = int32(uint32(e)>>(uint(l)%32))*n + (e&15 | (int32(uint32(d)>>(uint(l)%32))*n+d)<<4)
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(r)
	f = g - 3
	j = a + 2
b:
	o = 1
	p = c + o
	if f != 0 {
		g = f
		c = p
		a = j + o
		goto e
	}
	k = p
	goto d
f:
	q = 32
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(q)
	f = h
	j = a
	goto b
a:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(i)
	f = h
	j = a
	goto b
}
func Fn8002(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, o, F, p, q, G, H, e, I, J, K, L, r, s int32
	var t, u, f, g, N, O, v, w, P, h, i, j, k, Q, l, c int32
	var R, S, T, U, V, n, x, W, d, X, Y, Z, aa, ab, ac, ad int32
	var y, ae, af, z, ag, A, ah, ai, aj, ak, B, al, am, an, C, ao int32
	var ap, aq int32
	_ = ac
	D = m.G0
	b = D - 16
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 2 {
		goto e
	}
	q = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 9 {
		goto f
	}
g:
	r = 1
	s = *(*int32)(unsafe.Add(a, _consts[32]))
	if s != 0 {
		goto h
	}
	t = 9
i:
	if s != 0 {
		goto j
	}
	u = 14
k:
	h = r
	i = t
	j = q
	k = u
b:
	Fn9525(m, i, h, 0, k, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+64)))
	if R&1 != 0 {
		goto m
	}
	U = Fn9485(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = U
n:
	if c != 0 {
		goto o
	}
p:
	x = 1
	W = int32(*(*uint16)(unsafe.Add(a, uint32(g)+64)))
	d = Fn9144(m, g, n, c, x, W&x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[33]))
	Z = Fn11500(m, d, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	ab = *(*int32)(unsafe.Add(a, _consts[34]))
	ac = Fn9569(m, l1, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Fn9645(m, ae, y, 8483852, 6, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ag - 1
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn9652(m, ah, A, 8998211, 4, ai, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(B)+16))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn9649(m, al, B, 8685989, 7, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn9649(m, ao, C, 8737296, 10, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto l
e:
	o = 2
	Fn9524(m, o, o)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		p = 0
		h = p
		i = 1
		j = 0
		k = p
		goto b
	}
a:
	return
d:
	f = l0 - -64
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 6 {
		goto q
	}
	v = 2
	w = Fn9542(m, f, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if w != 0 {
		l = w
		goto c
	}
	h = v
	i = 9
	j = f
	k = 4
	goto b
f:
	H = *(*int32)(unsafe.Add(a, _consts[35]))
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H == I {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[36]))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J == K {
		goto d
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
h:
	t = r
	goto i
j:
	u = 0
	goto k
q:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	l = O
	goto c
m:
	S = Fn9436(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = S
	goto n
o:
	base.MemoryCopy(m, n, l+16, c)
	goto p
}
func Fn8373(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, d, G, H, I, J, c, n, e, g, K, L, i, q, r, j int32
	var N, s, t, u, O, v, P, k, Q, l, o, w, x, p, y, z int32
	var A, R, B, S, T, b, h, f, U, V, C, W, D, E, X, Y int32
	F = m.G0
	d = F - 16
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	H = Fn9560(m, G, 8719175, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == -1 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(J-16)))
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = 0
	if c == e {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if g == 0 {
		b = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if K != 0 {
		b = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L != 1 {
		b = e
		goto a
	}
	i = e
	q = g + 48
d:
	r = i + 1
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	N = base.B2i32(n <= i)
	if n <= i {
		goto e
	}
	if j != 0 {
		i = r
		q = j
		goto d
	}
e:
	if j != 0 {
		goto f
	}
	l = 0
	o = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if o == l {
		b = l
		goto a
	}
	if N == 0 {
		goto g
	}
	z = o
h:
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A == 0 {
		b = l
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+32))
	B = Fn12422(m, R, A, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if B != 0 {
		b = B
		goto a
	}
	Fn12732(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
i:
	b = 0
a:
	if b == 0 {
		goto c
	}
	h = Fn27955(m, b)
	a = m.M
	f = Fn9499(m, h, 1, 24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if f == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	C = f + 16
	if h != 0 {
		goto k
	}
l:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(h+C))) = uint8(W)
	D = f
	E = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	X = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[X].(func(*base.Module, int32))(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
c:
	m.G0 = d + 16
	return
b:
	return
f:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t == s {
		b = s
		goto a
	}
	u = Fn12622(m, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if u != 0 {
		b = u
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v != 0 {
		goto n
	}
	k = 0
	Fn12202(m, k, k, k, 1, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	goto i
n:
	Fn12324(m, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto o
g:
	w = o
	x = n - r + 1
p:
	p = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if p == 0 {
		b = l
		goto a
	}
	y = x - 1
	if y != 0 {
		w = p
		x = y
		goto p
	}
	z = p
	goto h
j:
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	D = V
	E = 6
	goto m
k:
	base.MemoryCopy(m, C, b, h)
	goto l
}
func Fn8396(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, r, s, t, u, e, i, v, w, g, h, b, x, y, z int32
	var A, B, j, C, D, k, l, n, o, p, f, d, E int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	s = Fn9560(m, r, 8991430, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if e == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	h = -1
	if e == 0 {
		f = h
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if b == 0 {
		f = h
		goto c
	}
	switch w - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
		f = h
	}
c:
	d = f
a:
	if d == -1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 16
	return
d:
	return
e:
	i = 0
	Fn11869(m, i, 8997141, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if g != 0 {
		goto k
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = o & -3
	f = p
	goto c
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if g != 0 {
		goto l
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = k & -17
	d = n
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if g != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = j & -9
	D = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = D & -5
	d = 0
	goto a
f:
	if g == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = A & -5
		B = *(*int32)(unsafe.Add(a, uint32(b)+276))
		*(*int32)(unsafe.Add(a, uint32(b)+276)) = B & -3
		d = 0
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if x != 0 {
		d = 0
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y != 0 {
		f = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 2
	z = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = z | 4
	d = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = j | 8
	C = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = C | 4
	d = 0
	goto a
l:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = k | 16
	d = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = o | 2
	d = 0
	goto a
j:
	Fn9533(m, 1, 8390675, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn8760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, d, f, b, n, E, o, p, F, G, H, I, J, K, L, q int32
	var N, O, P, r, Q, R, S, T, s, U, e, V, W, X, t, u int32
	var g, h, v, Y, i, w, k, Z, aa, l, ab, j, ac, ad, x, ae int32
	var af, y, ag, z, ah, ai, aj, A, B, C, ak, al, am, c int32
	var an int64
	_ = K
	D = m.G0
	d = D - 16
	m.G0 = d
	f = 1
	if l0 == 0 {
		c = f
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		c = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == 0 {
		c = f
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	F = *(*int32)(unsafe.Add(a, _consts[37]))
	G = *(*int32)(unsafe.Add(a, uint32(p)+556))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.T0[H].(func(*base.Module, int32, int32, int32, int32))(m, p, 2014, 9209277, F)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = f
b:
	m.G0 = d + 16
	return c
f:
	if o == 3 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	N = *(*int32)(unsafe.Add(a, uint32(q)+556))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.T0[O].(func(*base.Module, int32))(m, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)+128))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+556))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.T0[R].(func(*base.Module, int32))(m, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if T != 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = 0
	ak = *(*int32)(unsafe.Add(a, uint32(B)+36))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, C, C, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = al
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 2 < uint32(o) {
		goto f
	}
	goto e
a:
	return 0
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+648))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto h
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(s)+36))
	e = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, d+12, 0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if W != 1 {
		c = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if t == 0 {
		c = e
		goto b
	}
	u = 0
	g = u
	h = u
	v = t
j:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = Y + h
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k = w + g
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if Z == 1 {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if af == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ag - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	A = v - 1
	if A != 0 {
		g = g + 24
		h = h + 16
		v = A
		goto j
	}
	c = e
	goto b
l:
	Fn9641(m, l, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g+w+8))))
	if aa == 10 {
		goto m
	}
	j = k
n:
	Fn11797(m, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = ad + h
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	an = *(*int64)(unsafe.Add(a, uint32(x+4)))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	goto c
m:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ab != 0 {
		goto l
	}
	j = l + 8
	goto n
}
func Fn8767(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, d, f, k, l, w, x, y, c, z, n, e, A, g, B int32
	var b, C, D, h, E, F, o, i, G, p, H, I, J, q, K, L int32
	var r, N, s, O, P, Q, R, S, T, U, t, V, W, X, Y, j int32
	var Z int32
	var aa, ab int64
	_ = T
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto f
	}
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if l == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+856))
	y = *(*int32)(unsafe.Add(a, uint32(x)+188))
	c = m.T0[y].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+128))
	V = *(*int32)(unsafe.Add(a, _consts[38]))
	W = *(*int32)(unsafe.Add(a, uint32(t)+556))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m.T0[X].(func(*base.Module, int32, int32, int32, int32))(m, t, 2008, 9209277, V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	j = 0
c:
	Z = m.G0
	m.G0 = Z + 32
	return j
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	A = *(*int32)(unsafe.Add(a, _consts[39]))
	g = A<<2 - -64
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	D = *(*int32)(unsafe.Add(a, _consts[40]))
	h = m.T0[D].(func(*base.Module) int32)(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	if d != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6998
	i = n << 2
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if i != 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	if b == 0 {
		goto e
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(J)+20))
	K = *(*int32)(unsafe.Add(a, uint32(q)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	r = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	if r == 0 {
		goto e
	}
	j = c
	goto c
h:
	base.MemoryFill(m, b, int32(0), g)
	goto i
j:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6997
	goto d
k:
	base.MemoryFill(m, p, int32(0), i)
	goto d
e:
	s = *(*int32)(unsafe.Add(a, uint32(f)+128))
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	P = *(*int32)(unsafe.Add(a, uint32(s)+556))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.T0[Q].(func(*base.Module, int32, int32, int32, int32))(m, s, 2008, 9209277, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+108))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = 0
	goto c
}
func Fn9220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, T, U, s, V, t, u, c, v, w, x, e, f, y, z int32
	var A, g, B, W, X, Y, C, D, E, h, F, i, G, j, H, d int32
	var Z, aa, I, J, k, l, K, L, n, ab, ac, ad, ae, af, ag, N int32
	var o, O, p, P, q, Q, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var r, R, ar, as, at int32
	_, _ = ae, ag
	S = m.G0
	b = S - 288
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, _consts[32]))
	if T != 0 {
		goto c
	}
	U = Fn27948(m, l0, 9001149)
	a = m.M
	if U == 0 {
		r = 8882432
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[41]))
	if s == 0 {
		goto d
	}
	V = Fn27955(m, l0)
	a = m.M
	t = Fn11250(m, s, l0, V)
	a = m.M
	if t == 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = b + 32
	if w != 0 {
		goto e
	}
	x = c + 24
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	if e != 0 {
		goto g
	}
	f = 0
h:
	if f != 0 {
		goto i
	}
	H = 1
j:
	d = Fn9485(m, H)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aa)
	I = b + 32
	if I != 0 {
		goto k
	}
	J = c + 24
l:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(J))) = k
	if k != 0 {
		goto m
	}
	l = 0
n:
	if l != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Q = 0
	ah = Fn11845(m, Q, 8571256, b+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9213(m, l0, l1, Q, 2, 1, 21, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	m.G0 = b + 288
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	R = 0
	ar = Fn11845(m, R, 8571256, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn9213(m, l0, l1, R, 2, 1, 21, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
d:
	al = *(*int32)(unsafe.Add(a, _consts[43]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+20))
	an = Fn27948(m, l0, am)
	a = m.M
	if an != 0 {
		r = 8924204
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	ap = Fn8972(m, ao, b+32, 256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = ap
	goto b
e:
	x = w
	goto f
g:
	f = e + 8
	goto h
i:
	if u != 0 {
		goto q
	}
	y = 1
r:
	z = 0
	A = z
	g = z
	B = f
s:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if uint32(g) < uint32(v-1) {
		goto t
	}
	C = 0
u:
	D = Y + (C + A)
	E = b + 32
	if E != 0 {
		goto v
	}
	h = c + 24
w:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if F == 0 {
		goto x
	}
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto y
	}
	G = 0
z:
	j = G
A:
	if j != 0 {
		A = D
		g = g + 1
		B = j
		goto s
	}
	H = D + 1
	goto j
q:
	y = 7
	goto r
t:
	C = y
	goto u
v:
	h = E
	goto w
x:
	j = 0
	goto A
y:
	G = i + 8
	goto z
a:
	return
k:
	J = I
	goto l
m:
	l = k + 8
	goto n
o:
	if u != 0 {
		goto B
	}
	K = 9355080
C:
	L = l
	n = 0
D:
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = Fn27955(m, d)
	a = m.M
	ae = Fn27949(m, ad+d, ac+16)
	a = m.M
	if uint32(n) < uint32(v-1) {
		goto E
	}
F:
	N = b + 32
	if N != 0 {
		goto G
	}
	o = c + 24
H:
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if O == 0 {
		goto I
	}
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto J
	}
	P = 0
K:
	q = P
L:
	if q != 0 {
		L = q
		n = n + 1
		goto D
	}
	goto p
B:
	K = 9336223
	goto C
E:
	af = Fn27955(m, d)
	a = m.M
	ag = Fn27949(m, af+d, K)
	a = m.M
	goto F
G:
	o = N
	goto H
I:
	q = 0
	goto L
J:
	P = p + 8
	goto K
}
func Fn10058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, u, i, b, j, v, w, x, y, c, k, z, l, A, B, d int32
	var n, C, o, D, E, F, G, H, I, J, K, L, N, p, q, r int32
	var O, P, Q, R, S, s, e, T, t, f int32
	var U, h, V float64
	g = 0
	u = m.G0
	i = 16
	b = u - i
	m.G0 = b
	j = l0 & 32
	if l0&i != 0 {
		goto i
	}
j:
	if j == 0 {
		goto f
	}
k:
	h = Fn9550(m, l1, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = h
	if base.F64_ne(h, h) != 0 {
		goto f
	}
	Fn11796(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = V
b:
	f = 1
c:
	m.G0 = b + 16
	return f
f:
	if l0&64 != 0 {
		goto l
	}
m:
	p = 12
	if l0&p != p {
		f = g
		goto c
	}
	q = 2
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if 6 < uint32(r) {
		e = q
		goto g
	}
	if r == 1 {
		goto n
	}
o:
	Q = Fn11659(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	if S != 0 {
		goto p
	}
	s = Q
q:
	e = s
g:
	if e == 2 {
		f = g
		goto c
	}
	Fn11796(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if e != 0 {
		goto r
	}
	t = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	goto b
i:
	if j == 0 {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 6 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = Fn11694(m, w, b+12, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	switch x - 4 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto k
	}
h:
	E = Fn9547(m, l1, b+12, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, _consts[32]))
	if I != 0 {
		f = g
		goto c
	}
	goto j
u:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	o = C - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	if n&128 != 0 {
		goto w
	}
	Fn9438(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = U
	goto b
t:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&64 != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto e
	}
	if k&128 != 0 {
		goto x
	}
	Fn9438(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto b
a:
	return 0
x:
	Fn27978(m, c)
	a = m.M
	goto e
w:
	Fn27978(m, d)
	a = m.M
	goto d
v:
	Fn11796(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto b
l:
	L = Fn9543(m, l1, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto b
	}
	goto m
n:
	O = Fn9544(m, 8704188, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		e = q
		goto g
	}
	goto o
p:
	s = 2
	goto q
r:
	t = 3
	goto s
}
func Fn10328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, B, k, C, e, D, E, f, F, G, g, H, l, I, n int32
	var J, K, L, N, b, o, O, P, c, Q, R, S, p, T, U, q int32
	var r, s, V, h, t, W, d, X, u, Y, Z, i, aa, v, ab, w int32
	var ac, ad, ae, j, af, x, ag, y, ah, ai, aj, ak int32
	var al int64
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if D == 6 {
		goto j
	}
	f = Fn11641(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f != 0 {
		b = f
		o = f
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if H == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11795(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L&6 == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 0
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if af == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ag - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = m.G0
	m.G0 = ak + 32
	return aj + 56
i:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(k)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	c = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, o, l0+B, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if R&64 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	p = S - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto g
	}
	if c == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q&65280 == 0 {
		d = c
		goto h
	}
	if q&255 == 10 {
		goto k
	}
	h = c
l:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = W + 1
	d = h
h:
	al = *(*int64)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(u))) = al
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if aa == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ab - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
j:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	b = 0
	o = E
	goto d
a:
	return 0
k:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = r + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if V == 0 {
		d = s
		goto h
	}
	h = s
	goto l
}
func Fn10339(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, H, d, i, j, I, k, l, n, o, p, J, K, f int32
	var q, L, r, s, N, O, t, P, Q, g, R, S, T, b, u, U int32
	var V, v, W, X, Y, w, Z, aa, c, x, y, z, ab, h, A, ac int32
	var e, ad, B, C, D, ae, af int32
	var ag int64
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + H
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i != 8 {
		goto g
	}
	k = d
h:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if p == 0 {
		goto i
	}
	f = o
	q = p
j:
	if q&255 != 6 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	b = 0
	u = L
l:
	U = *(*int32)(unsafe.Add(a, uint32(l)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	v = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, u, G, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if X&64 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	w = Y - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa == 0 {
		goto b
	}
	if v == 0 {
		goto b
	}
	c = v
m:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x&65280 == 0 {
		e = c
		goto d
	}
	if x&255 == 10 {
		goto n
	}
	h = c
o:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
	e = h
d:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+B))) = ag
	C = B
	D = ad
p:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = D
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = m.G0
	m.G0 = af + 32
	return ae + 56
f:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g = Fn11641(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if g != 0 {
		b = g
		u = g
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S&6 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = T
	D = 0
	goto p
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + r
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if N != 0 {
		goto q
	}
	Fn10097(m, r, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 25636024
r:
	Fn10314(m, d, t, l1, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto b
	}
	c = 25636024
	goto m
g:
	if i != 10 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if I != 8 {
		goto e
	}
	k = j + 8
	goto h
i:
	Fn10097(m, n, l0)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
		f = 25636024
		q = K
		goto j
	}
a:
	return 0
q:
	t = s
	goto r
n:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = y + 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if ab == 0 {
		e = z
		goto d
	}
	h = z
	goto o
}
func Fn10517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, g, u, c, e, i, v, w, x, y, j, z, k, A, B, C int32
	var D, E, f, F, G, l, H, I, J, K, L, n, N, o, O, P int32
	var p, Q, R, S, T, U, d, V, W, X, Y, Z, q int32
	var b, r, h, s float64
	_, _ = T, X
	t = m.G0
	g = t - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + u
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i == 6 {
		p = e
		goto d
	}
	switch i - 1 {
	case 0:
		goto g
	case 1:
		d = 0
		goto b
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	default:
	case 8:
		goto k
	}
	Fn10540(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if L == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	o = N - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = Z + 28
l:
	m.G0 = g + 16
	return q
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	X = Fn11302(m, W, d, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	T = Fn11285(m, R, S, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
k:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	Fn11863(m, 2, 9241943, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d = J
	goto b
j:
	b = *(*float64)(unsafe.Add(a, uint32(e)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto m
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto n
	}
	f = base.I32_trunc_sat_f64_s(b)
e:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		d = f
		goto b
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		d = f
		goto b
	}
	if base.F64_eq(b, base.F64_convert_i32_s(f)) != 0 {
		d = f
		goto b
	}
	Fn11643(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = f
	goto b
g:
	Fn11863(m, 8192, 8940111, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	if x == 0 {
		p = 25641172
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if y == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	k = z - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = C
	goto l
h:
	d = 1
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	d = v
	goto b
a:
	return 0
m:
	Fn11644(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 0
	goto e
n:
	Fn11644(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), r)), b)
	if base.F64_lt(h, float64(0)) != 0 {
		goto o
	}
	s = h
p:
	f = base.I32_trunc_sat_f64_u(s)
	goto e
o:
	s = base.F64_add(base.F64_ceil(h), r)
	goto p
}
func Fn10582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, g, n, S, o, T, b, e, w, U, V, W, X, Y, Z, aa int32
	var ab, x, ac, d, p, y, ad, z, q, A, h, i, ae, B, af, ag int32
	var C, r, D, s, j, ah, f, ai, aj, ak, E, al, F, am, G, H int32
	var k, an, ao, I, t, ap, c, J, K, L, aq, u, N, ar, l, as int32
	var O, at, au, v, av, P, aw, Q, ax, ay, az int32
	var aA int64
	R = m.G0
	g = R - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if T == 7 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ab == 1 {
		goto m
	}
	x = 0
n:
	Fn10583(m, o, n+x, l1, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
o:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if av == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aw - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn11795(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	return az + 28
b:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J&65280 == 0 {
		l = c
		goto e
	}
	if J&255 == 10 {
		goto p
	}
	u = c
q:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
	l = u
e:
	aA = *(*int64)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = l0 + as
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(O))) = aA
	goto o
f:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ai&4 != 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F+(am|f)<<2)))
	if G != -1 {
		goto s
	}
t:
	t = 0
u:
	if t != 0 {
		c = t
		goto b
	}
g:
	Fn10080(m, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = 25636024
	goto b
h:
	c = 25636024
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(p+(y|ad)<<2)))
	if z == -1 {
		goto v
	}
	q = z + p
	A = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if A == d {
		s = q
		goto j
	}
	h = q
	i = A
w:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ae != y {
		goto c
	}
	if i == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B != af {
		goto c
	}
	ag = Fn27942(m, i+16, d+16, B)
	a = m.M
	if ag == 0 {
		s = h
		goto j
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C == -1 {
		goto x
	}
	r = C + p
	D = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if D != d {
		h = r
		i = D
		goto w
	}
	s = r
j:
	j = s
k:
	if j != 0 {
		c = j
		goto b
	}
	Fn10082(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto h
l:
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	e = n
y:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w != 4 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	f = U
	goto f
A:
	X = Fn10089(m, b, e, g+8, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	switch X - 4 {
	case 0:
		goto B
	default:
		goto h
	case 2:
		goto C
	}
D:
	goto A
E:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	e = W + 8
	goto y
F:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	d = V
	goto i
z:
	switch w - 6 {
	case 0:
		goto F
	default:
		goto D
	case 4:
		goto E
	}
B:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	f = aa
	goto f
C:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = Z
	goto i
a:
	return 0
m:
	x = 16
	goto n
v:
	j = 0
	goto k
x:
	j = 0
	goto k
r:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aj) <= uint32(f) {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = ak + f<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if al == 0 {
		goto g
	}
	c = E
	goto b
s:
	H = G
G:
	k = H + F
	an = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if an != f {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ao == 0 {
		t = k
		goto u
	}
H:
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if I != -1 {
		H = I
		goto G
	}
	goto t
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = K + 8
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if aq == 0 {
		l = L
		goto e
	}
	u = L
	goto q
}
func Fn10942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, r, s, t, u, v, i, c, f, w, x, j, y, z, d, A int32
	var B, k, C, D, e, l, g, h, E, n, F, G, H, o, I, J int32
	var p, K, L, q int32
	var N, O int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if r&2 != 0 {
		goto c
	}
	Fn11796(m, b+56)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if x&16 != 0 {
		goto d
	}
	if f == 0 {
		goto e
	}
	e = c
	l = f
f:
	if l&255 == 10 {
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if H == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	p = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
c:
	s = Fn10924(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return s
	}
a:
	return 0
d:
	switch f {
	case 0:
		goto j
	default:
	case 10:
		goto k
	}
l:
	d = Fn9460(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	N = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = N
	k = d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto l
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	k = z
	goto m
e:
	Fn10097(m, i, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	e = 25636024
	l = D
	goto f
g:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	if n&65280 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	goto b
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + L
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	goto i
}
func Fn11713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, G, b, k, c, o, d, s, t, l, u, H, v, p, w, x int32
	var y, z, q, e, r, n, A, I, g, J, B, K, L, C, D, f int32
	var i, N, O, E, P, Q, F, h int32
	j = 0
	G = m.G0
	b = G - 1024
	m.G0 = b
	k = l2 - 1
	if uint32(l3-l0) <= uint32(k) {
		h = j
		goto a
	}
	c = l2 + 1
	o = -1024
c:
	d = o + b
	*(*int32)(unsafe.Add(a, uint32(d+1052))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1048))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1044))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1040))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1036))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1032))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1028))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1024))) = c
	s = o + 32
	if s != 0 {
		o = s
		goto c
	}
	if k < 0 {
		goto b
	}
	t = l2 & 3
	if t != 0 {
		goto d
	}
	x = l2
	y = k
e:
	if uint32(k) < 3 {
		goto b
	}
	q = x
	r = y - 3
	z = q
	e = r
f:
	n = l1 + e
	A = 3
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n+A))))
	g = 2
	*(*int32)(unsafe.Add(a, uint32(b+I<<(uint(g)%32)))) = z
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n+g))))
	*(*int32)(unsafe.Add(a, uint32(b+J<<(uint(g)%32)))) = e + A
	B = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n+B))))
	*(*int32)(unsafe.Add(a, uint32(b+K<<(uint(g)%32)))) = e + g
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*int32)(unsafe.Add(a, uint32(b+L<<(uint(g)%32)))) = e + B
	C = e - 4
	if C != -4 {
		q = e
		r = C
		z = q
		e = r
		goto f
	}
b:
	D = l3 - l2
	if uint32(D) < uint32(l0) {
		h = j
		goto a
	}
	f = D
g:
	i = 0
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i+f))))
	if N != O {
		goto i
	}
	E = i + 1
	if l2 != E {
		i = E
		goto h
	}
	h = f
a:
	m.G0 = b + 1024
	return h
d:
	l = l2
	u = t
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l+(l1-1)))))
	*(*int32)(unsafe.Add(a, uint32(b+H<<2))) = l
	v = 1
	p = l - v
	w = u - v
	if w != 0 {
		l = p
		u = w
		goto j
	}
	x = p
	y = p - 1
	goto e
k:
	h = j
	goto a
i:
	if l2 == i {
		goto l
	}
	if l0 == f {
		h = j
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f-1))))
	Q = *(*int32)(unsafe.Add(a, uint32(b+P<<2)))
	F = f - Q
	if uint32(l0) <= uint32(F) {
		f = F
		goto g
	}
	goto k
l:
	h = f
	goto a
}
func Fn12801(m *base.Module, l0 int32) {
	a := m.M
	var g, E, F, h, G, H, i, j, c, k, l, I, b, n, J, K int32
	var o, L, N, O, P, Q, d, p, R, q, S, T, r, U, s, e int32
	var t, V, W, X, u, Y, Z, v, aa, ab, w, ac, ad, x, ae, af int32
	var y, ag, ah, z, ai, A, f, B, aj, ak, al, am, C, an, ao, D int32
	var ap, aq, ar, as, at int32
	g = 0
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < g {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	at = m.G0
	m.G0 = at + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w != 0 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if x != 0 {
		goto m
	}
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if y != 0 {
		goto o
	}
p:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z != 0 {
		goto q
	}
r:
	ar = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[ar].(func(*base.Module, int32))(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
e:
	G = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[G].(func(*base.Module, int32))(m, h)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto f
	}
a:
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < j {
		goto s
	}
	q = i
t:
	S = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[S].(func(*base.Module, int32))(m, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto h
s:
	c = 0
	k = j
	l = g
u:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(I+c)))
	if b != 0 {
		goto v
	}
	d = k
w:
	p = l + 1
	if p < d {
		c = c + 4
		k = d
		l = p
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = R
	goto t
v:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n != 0 {
		goto x
	}
y:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o != 0 {
		goto z
	}
A:
	O = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[O].(func(*base.Module, int32))(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Q
	goto w
x:
	J = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[J].(func(*base.Module, int32))(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto y
z:
	L = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[L].(func(*base.Module, int32))(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto A
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < U {
		goto B
	}
	v = r
C:
	aa = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[aa].(func(*base.Module, int32))(m, v)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
B:
	s = 0
	e = s
	t = s
D:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V+e)))
	Fn12792(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = t + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u < Y {
		e = e + 4
		t = u
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = Z
	goto C
k:
	ac = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[ac].(func(*base.Module, int32))(m, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto l
m:
	ae = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[ae].(func(*base.Module, int32))(m, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto n
o:
	ag = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[ag].(func(*base.Module, int32))(m, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto p
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if 0 < ai {
		goto E
	}
	D = z
F:
	ap = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[ap].(func(*base.Module, int32))(m, D)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto r
E:
	A = 0
	f = A
	B = A
G:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+f)))
	al = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[al].(func(*base.Module, int32))(m, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = B + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if C < an {
		f = f + 4
		B = C
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = ao
	goto F
}
func Fn13117(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, g, o, b, p, e, q, r, k, s, c, t, u, v, w, l int32
	var x, d, y, z, A, B, C, D, n, E, F, G, H, I, J, K int32
	var L, f, N, O, P, Q, h int32
	var i int64
	_, _, _, _ = q, t, y, N
	j = m.G0
	g = j + -64
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, _consts[45]))
	b = m.T0[o].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	k = Fn12518(m, 8918, 8919)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if k == 0 {
		goto d
	}
	l = Fn12518(m, 8920, 8921)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	n = Fn12622(m, 9298503)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 34
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto f
	}
	P = Fn12416(m, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	h = b
b:
	m.G0 = g - -64
	return h
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = 9347960
	e = 0
	q = Fn12213(m, e, e, e, e, e, 25, 2, 3, e, e, e, e, e, 8580213, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 9347960
	c = 0
	t = Fn12213(m, c, c, c, c, c, 25, 2, 3, c, c, c, c, c, 8580213, j+-48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = c
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 9347960
	d = 0
	y = Fn12213(m, d, d, d, d, d, 25, 2, 3, d, d, d, d, d, 8580213, j+-32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12522(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = d
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12522(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12522(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[K].(func(*base.Module, int32))(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 9347960
	f = 0
	N = Fn12213(m, f, f, f, f, f, 25, 2, 3, f, f, f, f, f, 8580213, j+-16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = 0
	goto b
}
func Fn13460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, w, b, r, x, y, s, z, k, d, A, B, C, D, E, F int32
	var G, H, I, e, J, K, L, N, O, P, Q, R, S, T, t, l int32
	var u, U, V, n, W, X, o, Y, v, Z, aa, ab, ac, ad, p, ae int32
	var af, ag, i, j, f, g, h, ah, ai, aj int32
	var q, ak int64
	c = 0
	w = m.G0
	b = w - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	if l0 == c {
		i = c
		j = c
		goto c
	}
	if l1 == 0 {
		i = c
		j = c
		goto c
	}
	if l2 == 0 {
		f = c
		g = c
		h = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2312))
	if l3 == 1 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2316))
	p = Fn15840(m, r, ad+l2, 8981437, 2200)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2312)) = p
	if l2 != 0 {
		goto h
	}
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+2316))
	*(*int32)(unsafe.Add(a, uint32(l0)+2316)) = ag + l2
	i = 0
	j = 1
c:
	f = i
	g = j
	h = 0
b:
	Fn14433(m, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15888(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15016(m, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.G0 = b + 112
	return g
d:
	i = 0
	j = c
	goto c
e:
	i = d
	j = c
	goto c
g:
	if r == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = Fn13382(m, l0)
	a = m.M
	s = y & 255
	if uint32(s) <= 14 {
		goto j
	}
	k = 0
k:
	if k == 0 {
		goto d
	}
	d = Fn15015(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	B = Fn15022(m, d, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= 0 {
		i = d
		j = c
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2312))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2316))
	F = Fn15023(m, d, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		goto e
	}
	H = Fn15025(m, d, b+32, b+108)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		goto e
	}
	e = Fn14432(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	K = Fn15876(m, b, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		f = d
		g = c
		h = e
		goto b
	}
	N = Fn15882(m, b, 254, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		f = d
		g = c
		h = e
		goto b
	}
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(b)+108)))
	P = Fn15882(m, b, ak, 3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		f = d
		g = c
		h = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	S = Fn15884(m, b, b+32, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		f = d
		g = c
		h = e
		goto b
	}
	t = b + 28
	l = 0
	if t == l {
		n = l
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if u == 0 {
		n = l
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(t))) = U - V
	n = 1
f:
	if n == 0 {
		f = d
		g = c
		h = e
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+2312))
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = Fn15840(m, W, X+l2, 8981437, 2191)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if o == 0 {
		f = d
		g = c
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2312)) = o
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if v != 0 {
		goto l
	}
m:
	if l2 != 0 {
		goto n
	}
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+2316)) = ac + l2
	f = d
	g = 1
	h = e
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(x+s<<2)+840))
	k = z
	goto k
a:
	return 0
l:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryCopy(m, o, Z, v)
	goto m
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2312))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, aa+ab, l1, l2)
	goto o
h:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2316))
	base.MemoryCopy(m, p+af, l1, l2)
	goto i
}
func Fn14894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, z, A, h, B, i, C, l, D, E, n, F, G, H, o int32
	var I, J, j, K, L, N, p, d, k, O, P, Q, R, S, e, f int32
	var T, U, V, W, X, Y, q, r, s, t, u, v, w, x, Z, g int32
	var aa, ab, ac, ad, ae, c int32
	_, _ = ab, ad
	y = m.G0
	b = y - 48
	m.G0 = b
	if l1 == 0 {
		goto e
	}
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto c
	}
	if i == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	l = C
g:
	if l != 0 {
		goto h
	}
c:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8986853, 60, 8634764)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 60, 102, 9137180, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = n
b:
	m.G0 = b + 48
	return c
e:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8986853, 55, 8634764)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 60, 786690, h, h)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		c = h
		goto b
	}
a:
	return 0
h:
	G = Fn14952(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	I = Fn14237(m, l1, 133, o, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 <= I {
		goto i
	}
	j = Fn14229(m, 23370688)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if j == 0 {
		goto j
	}
	L = Fn14252(m, j, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = L
	d = j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	k = l0 + 28
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	P = O | 1
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(P)
	Q = Fn14895(m, 0, b+28)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if S&2 != 0 {
		g = Q
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = Fn14952(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != G {
		goto l
	}
m:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8986853, 104, 8634764)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if f != 0 {
		goto n
	}
	q = 9355702
o:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	if f != 0 {
		goto p
	}
	r = 9355702
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = r
	s = 0
	t = base.B2i32(e == s) | base.B2i32(f == s)
	if t != 0 {
		goto r
	}
	u = 9298037
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if e != 0 {
		goto t
	}
	v = 9355702
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	if e != 0 {
		goto v
	}
	w = 9355702
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if t != 0 {
		goto x
	}
	x = 9298503
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn14961(m, 60, 524556, 8558424, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = 0
d:
	Fn15950(m, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d == 0 {
		c = g
		goto b
	}
	ab = Fn14253(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn14230(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = g
	goto b
f:
	l = -1
	goto g
i:
	p = l1
	d = 0
	goto k
j:
	c = 0
	goto b
l:
	V = Fn14951(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		g = 0
		goto d
	}
	goto m
n:
	q = f
	goto o
p:
	r = 9296664
	goto q
r:
	u = 9355702
	goto s
t:
	v = e
	goto u
v:
	w = 9296722
	goto w
x:
	x = 9355702
	goto y
}
func Fn15084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, n, z, h, A, o, B, C, p, i, D, E, F, q, j int32
	var G, b, H, I, J, r, K, L, N, O, P, Q, s, R, e, S int32
	var T, U, t, V, W, X, u, Y, k, c, l, f, Z, aa, ab, d int32
	var ac, ad, ae, af, v, ag, ah, ai, aj, ak, al, am, an, w, ao, g int32
	var ap int32
	_ = ae
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto h
	}
	n = Fn15762(m, l0, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = Fn16224(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	if n == 0 {
		goto e
	}
	if l2 != 0 {
		goto i
	}
	i = Fn15762(m, l0, 14)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if i != 0 {
		goto j
	}
f:
	q = 0
	j = Fn16258(m, l0, l1, q, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j != 0 {
		goto k
	}
l:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8982970, 485, 8548922)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 6, 786691, r, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
c:
	ap = m.G0
	m.G0 = ap + 32
	return g
h:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	g = 0
	goto c
e:
	Fn14959(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14960(m, 8982970, 507, 8548922)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 6, 786691, w, w)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto g
i:
	o = Fn15762(m, l0, 14)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	p = 0
n:
	if p == 0 {
		goto f
	}
	goto g
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	p = C & 1
	goto n
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	F = E | 1
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(F)
	goto f
o:
	L = Fn16258(m, l0, l1, b, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto p
	}
	e = Fn15762(m, l0, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if e == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if base.B2i32(X == 1) == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	k = Y
s:
	if 0 < k {
		goto t
	}
b:
	Fn15841(m, b, 8982970, 496)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn16256(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	aj = Fn16241(m, n)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14934(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = aj
	goto c
k:
	b = Fn15838(m, j, 8982970, 483)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
	goto l
p:
	Fn15841(m, b, 8982970, 491)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8982970, 492, 8548922)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 6, 786691, s, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = 0
	goto c
q:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8984816, 335, 8805532)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 15, 786691, t, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
r:
	k = -1
	goto s
t:
	c = 0
u:
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = 0
	if l == f {
		d = f
		goto d
	}
	if c < 0 {
		d = f
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z <= c {
		d = f
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+c<<2)))
	d = ab
d:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, b, ac)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = c + 1
	if k != v {
		c = v
		goto u
	}
	goto b
	goto b
}
func Fn15983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, g, L, b, N, O, P, v, Q, R, S, T, U, h, V int32
	var n, o, W, X, Y, p, Z, aa, w, ab, t, i, x, u, q, ac int32
	var ad, ae, j, af, ag, ah, ai, y, z, c, A, k, aj, l, r, s int32
	var ak, B, C, D, al, E, F, am, an, d, ao, G, H, ap, aq, ar int32
	var as, at, au, I, av, J, aw, ax, ay, az, aA, aB, aC, e int32
	_ = ay
	f = 0
	K = m.G0
	g = K - 128
	m.G0 = g
	base.MemoryFill(m, g+12, f, int32(116))
	if l1 != 0 {
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = Fn15762(m, L, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if b == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if base.B2i32(S == 1) == 0 {
		e = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = Fn16455(m, U, g+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != -1 {
		goto m
	}
	Z = Fn16457(m, n, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto n
	}
o:
	e = f
b:
	m.G0 = g + 128
	return e
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto k
a:
	return 0
l:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8984816, 335, 8805532)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 15, 786691, v, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = f
	goto b
f:
	if l1 != 0 {
		goto p
	}
q:
	if 0 <= h {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn14934(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	e = 1
	goto b
m:
	o = 0
	if n == o {
		p = o
		goto c
	}
	if h < 0 {
		p = o
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if W <= h {
		p = o
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X+h<<2)))
	p = Y
c:
	d = p
	goto f
g:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	an = am & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(an)
	d = l0
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	t = ab
t:
	if t <= 0 {
		goto g
	}
	i = 0
	x = 1
u:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = 0
	if u == q {
		j = q
		goto d
	}
	if i < 0 {
		j = q
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if ac <= i {
		j = q
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+i<<2)))
	j = ae
d:
	af = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, l0, af)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = ah & x
	z = i + 1
	if t != z {
		i = z
		x = y
		goto u
	}
	if y != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = 0
	if c == A {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = aj
	r = k<<2 - 4
	s = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if l0 == ak {
		goto w
	}
	E = 4
	F = s + 1
	if k != F {
		l = l + E
		r = r - E
		s = F
		goto v
	}
e:
	goto o
s:
	t = -1
	goto t
w:
	if s != k-1 {
		goto x
	}
	C = k
	D = s
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(al != 0) | base.B2i32(C < 3)
	goto e
x:
	if r != 0 {
		goto z
	}
A:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = B
	D = B - 1
	goto y
z:
	base.MemoryCopy(m, l, l+4, r)
	goto A
p:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = 1
	H = ao + G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+104)))
	if ap&G == 0 {
		goto h
	}
	aq = Fn15964(m, d, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto h
	}
	Fn15975(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
B:
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8984816, 700, 8805562)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	I = 0
	Fn14961(m, 15, 524303, I, I)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = f
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto q
h:
	if H != 0 {
		goto C
	}
	goto B
r:
	J = 1
	aw = Fn15973(m, l0, J, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto D
	}
i:
	Fn15975(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = J
	goto b
D:
	ay = Fn15974(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn17434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, E, s, v, w, c, h, i, j, k, l, n, o, F, G, H int32
	var I, t, J, K, L, p, q, r, e, f, g, x, y, z, N, O int32
	var P, Q, A, R, B, S, T, U, V, C, W, D, X, Y, Z, aa int32
	var ab, ac, u, ad, b int32
	d = 0
	E = m.G0
	s = E - 16
	m.G0 = s
	if l0 == d {
		b = d
		goto b
	}
	v = 1
	if l1 == 0 {
		b = v
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		b = v
		goto b
	}
	c = l1
	h = 0
	i = w
	j = d
	k = d
	l = d
	n = d
	o = d
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch F - 105 {
	case 0:
		goto i
	default:
		p = h
		q = j
		r = k
		e = l
		f = n
		g = o
	case 2:
		goto j
	case 11:
		goto k
	}
c:
	x = c + 20
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		c = x
		h = p
		i = y
		j = q
		k = r
		l = e
		n = f
		o = g
		goto h
	}
	if e == 0 {
		goto f
	}
	z = 0
	N = Fn15914(m, e, z)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8981216, 126, 8530382)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 57, 104, A, A)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = z
b:
	m.G0 = s + 16
	return b
d:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8965566, t, 8613024)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	Fn14961(m, 57, 252, 8908320, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = 0
	goto b
l:
	if j == 0 {
		p = h
		q = c
		r = k
		e = l
		f = n
		g = c
		goto c
	}
	t = 68
	goto d
e:
	p = h
	q = j
	r = k
	e = l
	f = n
	g = o
	goto c
k:
	I = Fn27948(m, 8972120, i+1)
	a = m.M
	if I == 0 {
		goto l
	}
	goto e
j:
	H = Fn27948(m, 8685434, i+1)
	a = m.M
	if H != 0 {
		goto e
	}
	if k == 0 {
		p = h
		q = j
		r = c
		e = l
		f = c
		g = o
		goto c
	}
	t = 57
	goto d
i:
	G = Fn27948(m, 8685448, i+1)
	a = m.M
	if G != 0 {
		goto e
	}
	if h == 0 {
		p = c
		q = j
		r = k
		e = c
		f = n
		g = o
		goto c
	}
	t = 46
	goto d
a:
	return 0
f:
	if f == 0 {
		goto g
	}
	B = 0
	S = Fn15914(m, f, B)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8981216, 131, 8530382)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 57, 104, C, C)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = B
	goto b
g:
	D = 1
	if g == 0 {
		b = D
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = Fn15936(m, g, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		b = D
		goto b
	}
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8981216, 137, 8530382)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 57, 104, u, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = u
	goto b
}
func Fn18411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, as, c, O, at, au, i, av, P, aw, ax, j, ay, g, k, Q int32
	var az, aA, l, aB, n, R, aC, aD, o, aE, p, d, aF, aG, q, aH int32
	var r, s, t, aI, S, aJ, u, h, T, U, V, v, W, X, w, x int32
	var Y, Z, y, z, aa, A, B, ab, C, D, ac, ad, ae, af, ag, ah int32
	var ai, aj, aK, E, ak, al, F, am, G, H, an, I, J, ao, K, L int32
	var ap, aq, N, f, aL, aM, aN, aO, aP, aQ, aR, aS, ar, aT, aU, b int32
	e = 0
	as = m.G0
	c = as - 32
	m.G0 = c
	if l1 != 0 {
		goto h
	}
	O = e
i:
	if O == 0 {
		goto j
	}
	if l2&1 == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if P != 0 {
		g = P
		k = 8411298
		goto c
	}
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8974891, 67, 8435567)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 221, j, j)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b = j
b:
	m.G0 = c + 32
	return b
h:
	O = l0
	goto i
j:
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8974891, 53, 8435567)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 786690, i, i)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		b = i
		goto b
	}
a:
	return 0
c:
	if l2&3 == 0 {
		n = e
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if Q != 0 {
		n = Q
		goto d
	}
	Fn14959(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14960(m, 8974891, 74, 8435567)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 57, 220, l, l)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	b = l
	goto b
l:
	g = e
	k = l2 << 29 >> 31 & 8517508
	goto c
k:
	if l2&2 == 0 {
		goto l
	}
	g = e
	k = 8411313
	goto c
d:
	if l2&4 == 0 {
		p = e
		goto e
	}
	R = l1 + 8
	if R != 0 {
		p = R
		goto e
	}
	Fn14959(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn14960(m, 8974891, 81, 8435567)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 226, o, o)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b = o
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto m
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = s - 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aI&4 != 0 {
		goto n
	}
	if s == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(aK+t<<2)))
	ak = 0
	al = 16
	F = int32(uint32(E) >> (uint(al) % 32))
	if F != 0 {
		goto p
	}
	am = ak
q:
	if F != 0 {
		goto r
	}
	G = E
s:
	H = int32(uint32(G) >> 8)
	if H != 0 {
		goto t
	}
	an = 0
u:
	if H != 0 {
		goto v
	}
	I = G
w:
	J = int32(uint32(I) >> 4)
	if J != 0 {
		goto x
	}
	ao = 0
y:
	if J != 0 {
		goto z
	}
	K = I
A:
	L = int32(uint32(K) >> 2)
	if L != 0 {
		goto B
	}
	ap = 0
C:
	if L != 0 {
		goto D
	}
	aq = K
E:
	N = t<<5 | base.B2i32(E != ak) | am | an | ao | ap + base.B2i32(1 < uint32(aq))
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	f = 0
	aL = Fn14268(m, l0, 9343581, c+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL <= 0 {
		b = f
		goto b
	}
	if g != 0 {
		goto F
	}
G:
	if n != 0 {
		goto H
	}
I:
	if p != 0 {
		goto J
	}
K:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if 0 < ar {
		goto L
	}
g:
	b = 1
	goto b
m:
	Fn14959(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn14960(m, 8974891, 88, 8435567)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 57, 158, q, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	b = q
	goto b
n:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < S {
		goto M
	}
	ai = r
N:
	if s != 0 {
		goto O
	}
	aj = 0
P:
	N = aj
	goto f
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aJ
	h = t
	T = r
	U = S
	V = r
Q:
	if h != 0 {
		goto R
	}
	v = -1
S:
	W = 0
	X = 16
	w = *(*int32)(unsafe.Add(a, uint32(u)))
	x = int32(uint32(w) >> (uint(X) % 32))
	if x != 0 {
		goto T
	}
	Y = W
U:
	Z = 0
	if x != 0 {
		goto V
	}
	y = w
W:
	z = int32(uint32(y) >> 8)
	if z != 0 {
		goto X
	}
	aa = Z
Y:
	if z != 0 {
		goto Z
	}
	A = y
aa:
	B = int32(uint32(A) >> 4)
	if B != 0 {
		goto ab
	}
	ab = 0
ac:
	if B != 0 {
		goto ad
	}
	C = A
ae:
	D = int32(uint32(C) >> 2)
	if D != 0 {
		goto af
	}
	ac = 0
ag:
	if D != 0 {
		goto ah
	}
	ad = C
ai:
	if h != 0 {
		goto aj
	}
	ae = Y | base.B2i32(w != Z) | aa | ab | ac + base.B2i32(1 < uint32(ad))
ak:
	af = (v^-1)&32 + T + ae
	ag = 1
	ah = U - ag
	if ah != 0 {
		u = u + 4
		h = h - ag
		T = af
		U = ah
		V = v
		goto Q
	}
	ai = af
	goto N
R:
	v = V
	goto S
T:
	Y = X
	goto U
V:
	y = x
	goto W
X:
	aa = 8
	goto Y
Z:
	A = z
	goto aa
ab:
	ab = 4
	goto ac
ad:
	C = B
	goto ae
af:
	ac = 2
	goto ag
ah:
	ad = D
	goto ai
aj:
	ae = W
	goto ak
O:
	aj = ai
	goto P
o:
	N = 0
	goto f
p:
	am = al
	goto q
r:
	G = F
	goto s
t:
	an = 8
	goto u
v:
	I = H
	goto w
x:
	ao = 4
	goto y
z:
	K = J
	goto A
B:
	ap = 2
	goto C
D:
	aq = L
	goto E
F:
	aN = Fn15132(m, l0, 9156724, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		b = f
		goto b
	}
	goto G
H:
	aP = Fn15132(m, l0, 9156737, n)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		b = f
		goto b
	}
	goto I
J:
	aR = Fn15134(m, l0, p)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		b = f
		goto b
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	aT = Fn14268(m, l0, 9305935, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT <= 0 {
		b = f
		goto b
	}
	goto g
	goto g
}
func Fn19185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, e, Q, g, d, f, R, S, T, U, V, q, W, X, Y, Z int32
	var aa, r, ab, ac, c, s, t, u, n, h, v, w, x, ad, y, ae int32
	var z, A, af, ag, B, C, o, i, D, E, j, F, G, ah, ai, H int32
	var I, J, k, K, L, l, aj, p, N, O, b int32
	P = l1
	e = 0
	Q = m.G0
	g = Q - 16
	m.G0 = g
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(P)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = Fn15022(m, f, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		b = e
		goto a
	}
	U = Fn15023(m, f, g+15, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		b = e
		goto a
	}
	q = d + 16
	W = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	X = Fn15023(m, f, q, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		b = e
		goto a
	}
	if l2 != 0 {
		goto c
	}
d:
	r = d + 238
	ab = Fn15024(m, f, r, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		b = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if c == 1 {
		goto f
	}
	t = d + c
	u = s + d
	n = 0
	h = n
	v = n
g:
	w = h + u
	x = w + 15
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	y = h + t
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y+237))))
	z = v + ad + ae
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(z)
	A = w + 14
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y+236))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	B = 8
	C = af + (ag + int32(uint32(z)>>(uint(B)%32)))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(C)
	o = int32(uint32(C) >> (uint(B) % 32))
	i = h - 2
	if n-c&-2 != i {
		h = i
		v = o
		goto g
	}
	D = i + u + 15
	if c&1 == 0 {
		I = o
		J = D
		goto h
	}
	E = o
	j = D
	F = i + t + 238
i:
	G = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F-G))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	H = ah + (E + ai)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(H)
	I = int32(uint32(H) >> 8)
	J = j - G
h:
	k = 1
	if I == 0 {
		b = k
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if K == c {
		b = k
		goto a
	}
	L = c - K
	l = J
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	p = aj + 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(p)
	if p&255 == p {
		b = k
		goto a
	}
	N = 1
	O = L + N
	if O != 0 {
		L = O
		l = l - N
		goto j
	}
	b = k
a:
	m.G0 = g + 16
	return b
b:
	return 0
c:
	Z = Fn15023(m, f, l2, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		b = e
		goto a
	}
	goto d
e:
	b = 1
	goto a
f:
	E = 0
	j = s + q - 1
	F = r + c
	goto i
}
func Fn19303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, B, d, C, k, D, l, n, e, o, p, E, h, F, G, H int32
	var b, i, I, J, q, K, L, N, r, O, s, P, Q, t, u, j int32
	var R, S, T, U, v, V, W, f, X, Y, Z, w, aa, ab, ac, ad int32
	var x, ae, y, z, af, A, g int32
	c = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = Fn14741(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l1 != 0 {
		goto d
	}
	A = k
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	g = 1
b:
	m.G0 = d + 16
	return g
a:
	return 0
d:
	if uint32(l3) < uint32(k) {
		g = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if l5 != l {
		goto f
	}
	n = 0
g:
	if n != 0 {
		g = c
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if o != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if w != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8979572, 46, 8419791)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 16, 152, x, x)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = 0
j:
	z = y
k:
	if z <= 0 {
		g = c
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = af
	goto e
f:
	n = l
	goto g
h:
	p = d + 12
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if E != 0 {
		goto l
	}
	h = 0
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G0
	b = H - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l1 == i {
		goto n
	}
	if h == 0 {
		goto o
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	P = Fn14833(m, e, s, b+8, b+4, l4, l5, o, h, F, G)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		f = c
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = Fn14838(m, l4, l5, t, u, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if j != 0 {
		goto p
	}
	v = 0
q:
	Fn14337(m, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14337(m, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = v
c:
	m.G0 = b + 16
	z = f
	goto k
l:
	h = l0 + 280
	goto m
n:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8980841, 106, 8676556)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 16, 786690, q, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = c
	goto c
o:
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8980841, 110, 8676556)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 16, 151, r, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = c
	goto c
p:
	S = Fn14739(m, j, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	Fn14737(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = 1
	goto q
i:
	aa = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, 0, l4, l5, l1, d+12, X, Y, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = aa
	goto j
}
func Fn19741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, C, s, x, y, c, h, i, j, k, l, n, o, D, E, F int32
	var G, t, H, I, J, p, q, r, e, f, g, z, A, K, L, N int32
	var O, P, u, Q, R, S, T, U, V, v, W, B, X, Y, Z, aa int32
	var ab, w, ac, b int32
	d = 0
	C = m.G0
	s = C - 16
	m.G0 = s
	if l0 == d {
		b = d
		goto b
	}
	x = 1
	if l1 == 0 {
		b = x
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 0 {
		b = x
		goto b
	}
	c = l1
	h = 0
	i = y
	j = d
	k = d
	l = d
	n = d
	o = d
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch D - 105 {
	case 0:
		goto i
	default:
		p = h
		q = j
		r = k
		e = l
		f = n
		g = o
	case 2:
		goto j
	case 11:
		goto k
	}
c:
	z = c + 20
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		c = z
		h = p
		i = A
		j = q
		k = r
		l = e
		n = f
		o = g
		goto h
	}
	if f == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	L = Fn15914(m, f, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8987970, 118, 8530494)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 57, 104, u, u)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = u
b:
	m.G0 = s + 16
	return b
d:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8967234, t, 8613846)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	Fn14961(m, 57, 252, 8908320, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = 0
	goto b
l:
	if j == 0 {
		p = h
		q = c
		r = k
		e = l
		f = n
		g = c
		goto c
	}
	t = 68
	goto d
e:
	p = h
	q = j
	r = k
	e = l
	f = n
	g = o
	goto c
k:
	G = Fn27948(m, 8936584, i+1)
	a = m.M
	if G == 0 {
		goto l
	}
	goto e
j:
	F = Fn27948(m, 8685434, i+1)
	a = m.M
	if F != 0 {
		goto e
	}
	if k == 0 {
		p = h
		q = j
		r = c
		e = l
		f = c
		g = o
		goto c
	}
	t = 57
	goto d
i:
	E = Fn27948(m, 8685448, i+1)
	a = m.M
	if E != 0 {
		goto e
	}
	if h == 0 {
		p = c
		q = j
		r = k
		e = c
		f = n
		g = o
		goto c
	}
	t = 46
	goto d
a:
	return 0
f:
	if e == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	S = Fn15914(m, e, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8987970, 123, 8530494)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 57, 104, v, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = v
	goto b
g:
	B = 1
	if g == 0 {
		b = B
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	Y = Fn15914(m, g, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		b = B
		goto b
	}
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8987970, 128, 8530494)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 57, 104, w, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = w
	goto b
}
func Fn19975(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, F, b, s, c, t, e, G, H, f, I, J, g, u, h int32
	var K, L, N, O, i, j, k, v, w, l, P, n, Q, R, x, S int32
	var o, p, y, z, T, A, U, B, d, V, W, C, X, D, Y, Z int32
	var aa int32
	var E, ab int64
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[46]))
	if r != 0 {
		goto e
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b <= 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 1 {
		goto g
	}
	u = q
h:
	h = *(*int32)(unsafe.Add(a, uint32(s+u<<4)+4))
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = L
b:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if N&1 != 0 {
		goto i
	}
	i = 0
j:
	if 0 < b {
		goto k
	}
	z = 1
l:
	Fn20091(m, l0, 68)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[47]))
	if A != 0 {
		goto m
	}
n:
	if i != 0 {
		goto o
	}
p:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = E
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = E
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab & -8590458881
	D = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if D == 0 {
		goto c
	}
	if z != 0 {
		goto q
	}
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	m.T0[D].(func(*base.Module, int32))(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	return
e:
	m.T0[r].(func(*base.Module))(m)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto f
	}
a:
	return
g:
	c = s + 20
	t = q
r:
	e = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if e != 0 {
		goto s
	}
t:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto u
	}
v:
	g = t + 2
	if b&2147483646 != g {
		c = c + 32
		t = g
		goto r
	}
	if b&1 == 0 {
		goto b
	}
	u = g
	goto h
s:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = H
	goto t
u:
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = J
	goto v
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+181)))
	i = base.B2i32(O == 0)
	goto j
k:
	j = 0
	k = 4
	v = b
	w = j
	l = j
w:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(P+k)))
	if n != 0 {
		goto x
	}
	o = v
	p = l
y:
	y = w + 1
	if y < o {
		k = k + 16
		v = o
		w = y
		l = p
		goto w
	}
	z = base.B2i32(p == 0)
	goto l
x:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	Fn19972(m, n, l1, base.B2i32(i == j))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 2 {
		goto z
	}
	x = l
A:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = S
	p = x
	goto y
z:
	x = 1
	goto A
m:
	m.T0[A].(func(*base.Module))(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto n
o:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != 0 {
		goto B
	}
C:
	Fn19944(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto p
B:
	d = B
D:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+152)))
	W = V&65532 | 1
	*(*uint16)(unsafe.Add(a, uint32(d)+152)) = uint16(W)
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C != 0 {
		d = C
		goto D
	}
	goto C
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if Y != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn20390(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var b, h, i, j, k, l int64
	var n, o, g, p, q, c, r, s, t, u, d, v, e, f, w, x int32
	b = l2
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto c
	}
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint64(h) < uint64(b+base.I64_extend_i32_u(g)+9) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = q + g
	if uint64(b) <= 11 {
		goto e
	}
	if uint64(b) <= 255 {
		goto f
	}
	if uint64(b) <= 65535 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(b)
	j = int64(uint64(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	k = int64(uint64(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(k)
	l = int64(uint64(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(l)
	u = l1 | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(u)
	d = 5
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = d + v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	if l3 == 0 {
		goto b
	}
	f = base.I32_wrap_i64(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + f
	if f == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, w+e, l3, f)
b:
	x = m.G0
	m.G0 = x + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn20396(m, l0, l1, b, l3)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
	return
e:
	r = base.I32_wrap_i64(b)<<4 | l1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(r)
	d = 1
	goto a
f:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(b)
	s = l1 | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(s)
	d = 2
	goto a
g:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(b)
	i = int64(uint64(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(i)
	t = l1 | 208
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
	d = 3
	goto a
}
func Fn20396(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var k, h, i, e, d, c, b, l, n, o, p, q, r, s, t, f int32
	var u, g, v int32
	var j int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = k + base.I32_wrap_i64(l2)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto d
	}
	e = 100
e:
	if uint32(e) < uint32(h+9) {
		goto f
	}
	d = e
g:
	j = base.I64_extend_i32_u(d)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(o) <= uint32(b) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(p) <= uint32(b) {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(q) {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+310)))
	if uint32(d) <= uint32(r) {
		g = b
		goto b
	}
a:
	s = Fn19877(m, c, b, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	f = s
j:
	if f != 0 {
		g = f
		goto b
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(u)
	return
d:
	e = i << 1
	goto e
f:
	d = h + 109
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	Fn20390(m, l0, l1, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	return
h:
	l = Fn19876(m, c, j)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		f = l
		goto j
	}
c:
	return
i:
	if 129 <= uint32(d) {
		goto a
	}
	g = b
	goto b
}
func Fn20412(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, i, f, j, g, k, h, l, c, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	_, _, _, _ = y, A, Q, S
	b = l1
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		goto o
	}
p:
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c != 0 {
		goto q
	}
r:
	if l0 == 0 {
		goto d
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(E) <= uint32(b) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(F) <= uint32(b) {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(H) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
c:
	if d != 0 {
		b = d
		goto h
	}
	return
i:
	Fn20066(m, l0, e)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto j
	}
a:
	return
k:
	Fn19857(m, l0, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto l
m:
	Fn20066(m, l0, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto n
o:
	Fn19857(m, l0, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto p
d:
	L = *(*int32)(unsafe.Add(a, _consts[48]))
	if L != 0 {
		goto t
	}
u:
	U = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[U].(func(*base.Module, int32))(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
q:
	if l0 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(n) <= uint32(c) {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(o) <= uint32(c) {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(q) {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	goto b
f:
	u = *(*int32)(unsafe.Add(a, _consts[48]))
	if u != 0 {
		goto w
	}
x:
	C = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto r
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if s == 0 {
		goto f
	}
	Fn19856(m, l0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
v:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto b
w:
	v = *(*int32)(unsafe.Add(a, _consts[50]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 25702016
	z = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = z - w
	A = 25702052
	B = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = B - 1
	goto x
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if J == 0 {
		goto d
	}
	Fn19856(m, l0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
s:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto c
t:
	N = *(*int32)(unsafe.Add(a, _consts[50]))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 25702016
	R = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = R - O
	S = 25702052
	T = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = T - 1
	goto u
}
func Fn20691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, x, h, y, i, l, z, q, A, n, o, r, B, C, s, t int32
	var j, p, d, D, k, u, E, F, G, b, H, v, I, J, K, L int32
	var N, f, O, P, Q, c int32
	var g, w int64
	e = 0
	x = m.G0
	h = x - 16
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if y == e {
		c = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if i == 0 {
		c = e
		goto a
	}
	l = l1
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch z - 136 {
	case 0, 3:
		goto d
	default:
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(i)+20)))
	if A != 0 {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if n <= 0 {
		c = e
		goto a
	}
	o = n<<4 + i - 8
	r = n + 1
e:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if C&2 == 0 {
		goto f
	}
	t = 2
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	d = Fn20017(m, p, 68)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if d == 0 {
		c = t
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	k = 0
	u = Fn20432(m, j, k, k, k, h+8, d, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if F != 0 {
		goto g
	}
	base.MemoryCopy(m, d, l1, int32(68))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = u
	b = Fn19876(m, p, 53)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if b != 0 {
		goto h
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	L = Fn20442(m, K, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+44)) = w
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = f
	O = 139
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f
	P = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = d
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q&-65793 | 65536
	c = f
a:
	m.G0 = h + 16
	return c
d:
	q = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if q != 0 {
		l = q
		goto c
	}
	c = e
	goto a
f:
	s = r - 1
	if 2 <= s {
		o = o - 16
		r = s
		goto e
	}
	c = e
	goto a
b:
	return 0
g:
	Fn20319(m, p, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = t
	goto a
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(v)
	I = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(I)
	J = 180
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	goto i
}
func Fn21087(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var av, q, g, b, G, aw, H, w, ax, r, h, I, x, J, K, L int32
	var N, ay, az, i, aA, aB, O, aC, j, P, aD, s, Q, R, aE, S int32
	var c, T, U, d, y, V, W, X, z, Y, k, Z, t, aa, A, ab int32
	var ac, B, u, ad, ae, af, ag, ah, ai, aF, aj, e, C, aG, aH, ak int32
	var aI, aJ, aK, D, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, al, aV int32
	var aW, f, E, l, am, aX, n, an, aY, ao, o, ap, F, aq, ar, as int32
	var at, aZ, a0, p, a1, a2, au, a3, a4, a5 int32
	var a6, a7, v, a8, a9, ba, bb int64
	_, _ = aP, aR
	av = m.G0
	q = av - 16
	m.G0 = q
	g = l1 + l2<<5
	b = g + 8
	G = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aw = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if G <= aw {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(H)))
	ax = m.G0
	r = ax - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	x = I & 255
	if 0 <= I {
		goto h
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	K = J & 255
	if 0 <= J {
		goto i
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	if 0 <= L {
		goto j
	}
	N = 1
	ay = Fn21085(m, h+N, r+8)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az & 2147483647
	i = ay + N
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	aA = Fn21085(m, i+h, g+32)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = aA + aB
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	m.G0 = r + 16
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = aC
k:
	P = j + w
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aD != 0 {
		goto l
	}
	s = 0
m:
	Q = 1
	R = s + Q
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s+(j+w)+Q))))
	if aE == 0 {
		s = R
		goto m
	}
	S = R + j
	c = S + w
	T = S
	U = s + 2
n:
	d = q + 8
	y = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= y {
		goto o
	}
	V = 255
	W = y & V
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	z = X & V
	if 0 <= X {
		goto p
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	k = (Y&127 | W<<14) & 2080895
	if 0 <= Y {
		goto q
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	t = (z<<14 | Z&127) & 2080895
	if 0 <= Z {
		goto r
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	A = aa | k<<14
	ab = base.I32_extend8_s(aa)
	if 0 <= ab {
		goto s
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	B = ac&255 | t<<14
	u = t | k<<7
	if 0 <= ac {
		goto t
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	ae = ad&255 | A<<14
	if 0 <= ad {
		goto u
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	ah = ag&255 | B<<14
	ai = ae & 2080895
	if 0 <= ag {
		goto v
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aj = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ah<<8&532709120|(aF|ai<<(uint(aj)%32))) | base.I64_extend_i32_u(int32(uint32(ab)>>3)&aj|u<<4)<<32
	e = 9
a:
	C = e + T
	if C < G {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aH == 0 {
		goto b
	}
x:
	ak = l2 + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aI <= ak {
		goto b
	}
	Fn21087(m, l0, l1, ak)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aK != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D != 0 {
		goto y
	}
z:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	a8 = int64(*(*int32)(unsafe.Add(a, uint32(b)+48)))
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	al = Fn21093(m, l0, a8+(base.I64_extend_i32_s(l2)<<31+a9<<37)+68719476736)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al == 0 {
		goto b
	}
A:
	aW = m.G0
	f = aW - 16
	m.G0 = f
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(E)))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	F = ap & 255
	if 0 <= ap {
		goto C
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	ar = aq & 255
	if 0 <= aq {
		goto D
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	if 0 <= as {
		goto E
	}
	at = 1
	aZ = Fn21085(m, o+at, f+8)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0 & 2147483647
	p = aZ + at
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	a1 = Fn21085(m, p+o, g+32)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = a1 + a2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = f + 16
	if a5 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
b:
	m.G0 = q + 16
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto x
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	i = 2
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x<<7&16256 | K
	i = 3
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K<<7&16256 | x<<14&2080768 | L
	i = 4
	goto d
l:
	c = P
	T = j
	U = 1
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(y) & 255
	e = 1
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(W<<7&16256 | z)
	e = 2
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(k | z<<7&16256)
	e = 3
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(t | k<<7)
	e = 4
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(A|t<<7) | base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
	e = 5
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(B|A<<7&266354560) | base.I64_extend_i32_u(int32(uint32(u)>>18))<<32
	e = 6
	goto a
u:
	af = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ae&-266354561|B<<(uint(af)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(u)>>11))<<32
	e = af
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ah&-266354561|ai<<7) | base.I64_extend_i32_u(int32(uint32(u)>>4))<<32
	e = 8
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG + U
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a7 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6 + a7
	j = C
	goto k
c:
	return
y:
	aL = *(*int32)(unsafe.Add(a, _consts[48]))
	if aL != 0 {
		goto F
	}
G:
	aT = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[aT].(func(*base.Module, int32))(m, D)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	goto z
F:
	aM = *(*int32)(unsafe.Add(a, _consts[50]))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	aP = 25702016
	aQ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aQ - aN
	aR = 25702052
	aS = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = aS - 1
	goto G
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3 + n + 1
	a4 = Fn21085(m, an, f+8)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bb = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba + bb
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4 + l + n
	goto f
B:
	am = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if l < am {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto f
I:
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	n = 0
K:
	an = n + (aX + l)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if aY != 0 {
		goto H
	}
	ao = n + 1
	if l-am+ao != 0 {
		n = ao
		goto K
	}
	goto J
C:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	p = 2
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F<<7&16256 | ar
	p = 3
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar<<7&16256 | F<<14&2080768 | as
	p = 4
	goto e
}
func Fn21134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, p, ah, g, k, ai, C, q, aj, D, r, E, s, b, c, t int32
	var F, G, H, u, I, h, J, l, K, v, L, N, w, n, O, P int32
	var Q, R, S, T, ak, U, d, e, V, x, al, W, am, an, ao, y int32
	var ap, aq, X, Y, ar, o, as, Z, aa, at, z, f, ab, ac, A, au int32
	var ad, av, aw, ax, B, ay, az, ae, af, aA int32
	var i, j int64
	ag = m.G0
	p = ag - 16
	m.G0 = p
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ah != 0 {
		z = l2
		f = l3
		goto c
	}
	g = l2
	k = l3
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(ai)+120))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	D = q + aj
	if D+k < C {
		z = g
		f = k
		goto c
	}
	r = 0
	E = C - D
	if E <= r {
		o = r
		goto d
	}
	s = r
i:
	b = g + s
	c = p + 8
	t = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= t {
		goto j
	}
	F = 255
	G = t & F
	H = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	u = H & F
	if 0 <= H {
		goto k
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	h = (I&127 | G<<14) & 2080895
	if 0 <= I {
		goto l
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	l = (u<<14 | J&127) & 2080895
	if 0 <= J {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	v = K | h<<14
	L = base.I32_extend8_s(K)
	if 0 <= L {
		goto n
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	w = N&255 | l<<14
	n = l | h<<7
	if 0 <= N {
		goto o
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	P = O&255 | v<<14
	if 0 <= O {
		goto p
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	S = R&255 | w<<14
	T = P & 2080895
	if 0 <= R {
		goto q
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	U = 15
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(S<<8&532709120|(ak|T<<(uint(U)%32))) | base.I64_extend_i32_u(int32(uint32(L)>>3)&U|n<<4)<<32
	d = 9
a:
	e = d + s
	if e < E {
		s = e
		goto i
	}
	V = e + q
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(V) <= uint32(x) {
		goto r
	}
	if x != 0 {
		goto s
	}
	W = 64
t:
	i = base.I64_extend_i32_s(W)
u:
	if uint64(i) < uint64(base.I64_extend_i32_u(V)) {
		i = i << 1
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = Fn19861(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an != 0 {
		goto e
	}
	y = Fn19865(m, am, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if y == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = y
	*(*uint32)(unsafe.Add(a, uint32(l1)+20)) = uint32(i)
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = y
	Y = aq
v:
	if e != 0 {
		goto w
	}
x:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ar + e
	o = e
d:
	Fn21128(m, l0, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	Z = k - o
	aa = g + o
	at = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if at == 0 {
		g = aa
		k = Z
		goto h
	}
	z = aa
	f = Z
c:
	if f <= 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = ab + f
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(ac) <= uint32(A) {
		goto y
	}
	if A != 0 {
		goto z
	}
	ad = 64
A:
	j = base.I64_extend_i32_s(ad)
B:
	if uint64(j) < uint64(base.I64_extend_i32_u(ac)) {
		j = j << 1
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = Fn19861(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw != 0 {
		goto g
	}
	B = Fn19865(m, av, j)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if B == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = B
	*(*uint32)(unsafe.Add(a, uint32(l1)+20)) = uint32(j)
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = B
	af = az
C:
	if f != 0 {
		goto D
	}
E:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aA + f
f:
	m.G0 = p + 16
	return
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(t) & 255
	d = 1
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(G<<7&16256 | u)
	d = 2
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(h | u<<7&16256)
	d = 3
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(l | h<<7)
	d = 4
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(v|l<<7) | base.I64_extend_i32_u(int32(uint32(h)>>18))<<32
	d = 5
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(w|v<<7&266354560) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	d = 6
	goto a
p:
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(P&-266354561|w<<(uint(Q)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(n)>>11))<<32
	d = Q
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(S&-266354561|T<<7) | base.I64_extend_i32_u(int32(uint32(n)>>4))<<32
	d = 8
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	o = e
	goto d
r:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = al
	Y = q
	goto v
s:
	W = x
	goto t
b:
	return
w:
	base.MemoryCopy(m, X+Y, g, e)
	goto x
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto f
y:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = au
	af = ab
	goto C
z:
	ad = A
	goto A
D:
	base.MemoryCopy(m, ae+af, z, f)
	goto E
}
func Fn21521(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, s, b, t, h, e, u, v, w, x, i, d, y, j, z, A int32
	var B, C, c, D, E, k, F, G, H, I, J, K, l, n, L, o int32
	var N, p, O, q, P, Q, R, S, T, U, V int32
	var W, r, f int64
	g = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	W = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	r = Fn21837(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if h == 0 {
		c = g
		goto a
	}
	e = h
g:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto h
	}
	d = 1
	if l0 == 0 {
		c = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if y&8 == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if j != 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, _consts[53]))
	if B <= 0 {
		c = d
		goto a
	}
j:
	Fn21456(m, l0, 8444130, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = d
a:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if c != 0 {
		goto k
	}
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+440)))
	if J&4 != 0 {
		goto e
	}
	if D&256 != 0 {
		goto e
	}
	if r < 0 {
		goto m
	}
	f = r - W
n:
	if uint64(f) < 2000 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	l = K & 134217728
	if 0 <= f {
		goto o
	}
	if l == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if p != 0 {
		goto p
	}
q:
	q = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	Fn21450(m, l0, 8540773, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
c:
	if l1 == 0 {
		goto d
	}
	switch int32(2) {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 0
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	V = U | 2048
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(V)
e:
	m.G0 = b + 32
	return
b:
	return
h:
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i != 0 {
		e = i
		goto g
	}
	c = g
	goto a
i:
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if z <= 0 {
		c = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[53]))
	if 0 < A {
		goto j
	}
	c = d
	goto a
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if E&8 == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if k != 0 {
		goto u
	}
v:
	Fn21450(m, l0, 8444091, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
f:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	I = H&65407 | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(I)
	goto l
u:
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if F <= 0 {
		goto f
	}
	goto v
m:
	f = -1
	goto n
o:
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if n != 0 {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	o = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	Fn21450(m, l0, 8540831, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto c
w:
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if L <= 0 {
		goto c
	}
	goto x
p:
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if O <= 0 {
		goto c
	}
	goto q
t:
	S = Fn21317(m, l1)
	a = m.M
	if S != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = T | 4
	goto d
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = R | 4
	goto d
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = Q & -5
	goto d
}
func Fn21639(m *base.Module, l0 int32) {
	a := m.M
	var aE, b, v, d, w, R, x, e, y, S, T, z, A, U, V, W int32
	var h, i, B, j, aF, aG, aH, k, aI, l, aJ, X, aK, aL, aM, aN int32
	var aO, Y, Z, aP, aQ, aa, aR, C, ab, D, f, E, ac, ad, F, G int32
	var ae, af, ag, n, o, c, p, ah, aS, H, I, J, ai, aj, ak, al int32
	var K, q, aT, aU, aV, r, aW, s, aX, am, aY, aZ, a0, a1, a2, an int32
	var ao, a3, a4, ap, a5, L, aq, N, g, O, ar, as, P, Q, at, au int32
	var av, t, u, aw, a6, a7 int32
	var a8, ax, ay, a9, ba, az, aA, aB, bb, bc, aC, aD int64
	aE = m.G0
	b = aE - 32
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if v != 0 {
		goto i
	}
j:
	c = l0 + 60
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(p) < uint32(ah) {
		goto k
	}
l:
	aj = -1
	ak = -1
	al = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	if al == 0 {
		goto g
	}
	K = l0 + 16
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(q) < uint32(aT) {
		goto o
	}
	r = 0
p:
	if r != 0 {
		goto q
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if s == 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1032)))
	if aX&8 == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)+2024))
	if am != 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[54]))
	if a0 <= 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn21455(m, s, 8430477, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
a:
	Fn21927(m, K, q)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ao = int32(uint32(an) >> 6)
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(ao) < uint32(a3) {
		goto u
	}
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = 0
	aq = -1
	N = a5 + 1
	g = int32(uint32(N) >> 6)
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(O) <= uint32(g) {
		t = aq
		u = L
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int64)(unsafe.Add(a, uint32(ar+g<<3)))
	aC = int64(uint64(bc) >> (uint(base.I64_extend_i32_u(N)) % 64))
	if aC == 0 {
		goto w
	}
	av = N + base.I32_wrap_i64(base.I64_ctz(aC))
x:
	t = av
	u = 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = t
	if u != 0 {
		goto n
	}
g:
	m.G0 = b + 32
	return
h:
	Fn21642(m, l0, aw)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = a7
	goto g
i:
	d = l0 + 60
	w = 0
	R = -1
	x = v + 1
	e = int32(uint32(x) >> 6)
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(y) <= uint32(e) {
		h = R
		i = w
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int64)(unsafe.Add(a, uint32(S+e<<3)))
	ax = int64(uint64(a8) >> (uint(base.I64_extend_i32_u(x)) % 64))
	if ax == 0 {
		goto y
	}
	W = x + base.I32_wrap_i64(base.I64_ctz(ax))
z:
	h = W
	i = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = h
	if i != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 0
	goto j
C:
	z = e<<3 + S + 8
	A = T << 6
	U = T + y
D:
	ay = *(*int64)(unsafe.Add(a, uint32(z)))
	if ay == 0 {
		goto E
	}
	W = base.I32_wrap_i64(base.I64_ctz(ay)) - A
	goto z
y:
	if e == y-1 {
		h = R
		i = w
		goto e
	}
	T = e ^ -1
	goto C
E:
	V = U - 1
	if V != 0 {
		z = z + 8
		A = A + -64
		U = V
		goto D
	}
	h = -1
	i = w
	goto e
A:
	B = l0 + 16
F:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(j) < uint32(aF) {
		goto G
	}
	k = 0
H:
	if k != 0 {
		goto I
	}
J:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if l == 0 {
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1032)))
	if aJ&8 == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+2024))
	if X != 0 {
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, _consts[54]))
	if aM <= 0 {
		goto c
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn21455(m, l, 8430477, b+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
c:
	Fn21927(m, B, j)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = int32(uint32(Y) >> 6)
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(Z) < uint32(aP) {
		goto M
	}
N:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	C = 0
	ab = -1
	D = aR + 1
	f = int32(uint32(D) >> 6)
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(E) <= uint32(f) {
		n = ab
		o = C
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int64)(unsafe.Add(a, uint32(ac+f<<3)))
	az = int64(uint64(ba) >> (uint(base.I64_extend_i32_u(D)) % 64))
	if az == 0 {
		goto O
	}
	ag = D + base.I32_wrap_i64(base.I64_ctz(az))
P:
	n = ag
	o = 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = n
	if o != 0 {
		goto F
	}
	goto B
G:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+j<<2)))
	k = aH
	goto H
I:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if aI == -1059136595 {
		aw = k
		goto h
	}
	goto J
K:
	aK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aK <= 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, _consts[54]))
	if 0 < aL {
		goto L
	}
	goto c
b:
	return
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = aQ + Z<<3
	a9 = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = a9 & base.I64_rotl(int64(-2), base.I64_extend_i32_u(Y))
	goto N
Q:
	F = f<<3 + ac + 8
	G = ad << 6
	ae = ad + E
R:
	aA = *(*int64)(unsafe.Add(a, uint32(F)))
	if aA == 0 {
		goto S
	}
	ag = base.I32_wrap_i64(base.I64_ctz(aA)) - G
	goto P
O:
	if f == E-1 {
		n = ab
		o = C
		goto f
	}
	ad = f ^ -1
	goto Q
S:
	af = ae - 1
	if af != 0 {
		F = F + 8
		G = G + -64
		ae = af
		goto R
	}
	n = -1
	o = C
	goto f
k:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	H = p
	I = aS + p<<3
	J = 0 - p<<6
T:
	aB = *(*int64)(unsafe.Add(a, uint32(I)))
	if aB != 0 {
		goto U
	}
	ai = H + 1
	if ah != ai {
		H = ai
		I = I + 8
		J = J + -64
		goto T
	}
	goto l
U:
	aj = H
	ak = base.I32_wrap_i64(base.I64_ctz(aB)) - J
	al = 1
	goto m
o:
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+q<<2)))
	r = aV
	goto p
q:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if aW == -1059136595 {
		aw = r
		goto h
	}
	goto r
s:
	aY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if aY <= 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[54]))
	if 0 < aZ {
		goto t
	}
	goto a
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = a4 + ao<<3
	bb = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = bb & base.I64_rotl(int64(-2), base.I64_extend_i32_u(an))
	goto v
V:
	P = g<<3 + ar + 8
	Q = as << 6
	at = as + O
W:
	aD = *(*int64)(unsafe.Add(a, uint32(P)))
	if aD == 0 {
		goto X
	}
	av = base.I32_wrap_i64(base.I64_ctz(aD)) - Q
	goto x
w:
	if g == O-1 {
		t = aq
		u = L
		goto d
	}
	as = g ^ -1
	goto V
X:
	au = at - 1
	if au != 0 {
		P = P + 8
		Q = Q + -64
		at = au
		goto W
	}
	t = -1
	u = L
	goto d
}
func Fn21964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32, l7 int32) int32 {
	a := m.M
	var n, d, b, o, f, c, p, j, q, r, s, t, u, k, v, w int32
	var x, y, h, z, A, B, l, C, e int32
	var g, i int64
	n = m.G0
	d = n - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l6)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+1033))
	*(*int32)(unsafe.Add(a, uint32(l7))) = 0
	f = 43
	if l4|l5 < 0 {
		e = f
		goto a
	}
	g = l5 - l4
	if g < 0 {
		e = f
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	i = base.I64_extend_i32_u(l1)
	if g < i {
		e = f
		goto a
	}
	if o&2097152 != 0 {
		goto d
	}
	if l3&16 == 0 {
		goto d
	}
	if g != i {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if p&8 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if j != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[55]))
	if s <= 0 {
		goto b
	}
h:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l5
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l4
	Fn21461(m, b, 9005849, d+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
b:
	if 125 < uint32(l1) {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 64
	if l1 == 0 {
		goto f
	}
	base.MemoryCopy(m, c+200, l0, l1)
f:
	*(*int32)(unsafe.Add(a, uint32(l7))) = l1
	e = 0
a:
	m.G0 = d + 32
	return e
d:
	if base.B2i32(l1 == 0)&base.B2i32(g != i) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = l5 - (l4 + base.I64_extend_i32_u(l1))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if u&8 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if k != 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, _consts[56]))
	if x <= 0 {
		goto c
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	Fn21457(m, b, 8541237, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if h == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	l = m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, h, z|256, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	if l != 0 {
		e = l
		goto a
	}
	goto f
g:
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if q <= 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[55]))
	if 0 < r {
		goto h
	}
	goto b
e:
	return 0
i:
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if v <= 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[56]))
	if 0 < w {
		goto j
	}
	goto c
k:
	e = 23
	goto a
}
func Fn22156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var q, e, f, r, g, s, t, h, i, u, j, v, w, k, l, x int32
	var n, b, y, c, z, d, A, o, B, p, C, D, E, F, G, H int32
	var I, J, K int32
	if l1 != 0 {
		goto g
	}
	f = 9061436
h:
	Fn22167(m, l0, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 1
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if uint32(s) < uint32(l1) {
		goto j
	}
	h = g
k:
	if l2 != 0 {
		goto l
	}
	i = 9061407
m:
	Fn22167(m, l0, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 1
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if uint32(v) < uint32(l2) {
		goto o
	}
	k = j
p:
	if l3&31 != 0 {
		goto q
	}
	l = 0
r:
	if l == 0 {
		goto s
	}
	n = k
t:
	b = l4 & -5
	if base.B2i32(b != 1)&base.B2i32(uint32(l4) <= 6) == 0 {
		goto u
	}
	c = n
v:
	if base.B2i32(l4 == 3)&base.B2i32(9 <= l3) == 0 {
		goto w
	}
x:
	Fn22167(m, l0, 9061464)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 1
d:
	if 2 <= l5 {
		goto y
	}
	o = d
z:
	if l6 != 0 {
		goto A
	}
	p = o
B:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if C&16 == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	if D == 0 {
		goto e
	}
	Fn22167(m, l0, 8699980)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	if l7 == 0 {
		goto f
	}
	if l7 != 64 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	if F&4 == 0 {
		goto b
	}
	if b != 2 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if G&4096 == 0 {
		goto f
	}
b:
	Fn22167(m, l0, 9061594)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if I&16 == 0 {
		goto c
	}
	Fn22167(m, l0, 9061624)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	Fn22165(m, l0, 8998198)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l1 < 0 {
		goto C
	}
	e = 0
D:
	if uint32((l1+7)&-8) < 536870905 {
		g = e
		goto i
	}
	f = 8802285
	goto h
C:
	Fn22167(m, l0, 9061539)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = 1
		goto D
	}
a:
	return
j:
	Fn22167(m, l0, 9061339)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 1
	goto k
l:
	if 0 <= l2 {
		j = h
		goto n
	}
	i = 9061378
	goto m
o:
	Fn22167(m, l0, 9061299)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 1
	goto p
q:
	l = base.B2i32(base.I32_popcnt(l3) == 1)
	goto r
s:
	Fn22167(m, l0, 9061513)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 1
	goto t
u:
	Fn22167(m, l0, 9061567)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 1
	goto v
w:
	if 7 < l3 {
		d = c
		goto d
	}
	if base.B2i32(l4 == 4)|base.B2i32(b == 2) == 0 {
		d = c
		goto d
	}
	goto x
y:
	Fn22167(m, l0, 9061689)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 1
	goto z
A:
	Fn22167(m, l0, 9061654)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 1
	goto B
E:
	return
f:
	if p == 0 {
		goto E
	}
	goto c
	goto c
}
func Fn22556(m *base.Module, l0 int32) {
	a := m.M
	var h, w, x, b, y, z, A, B, i, C, D, E, d, j, k, l int32
	var n, F, G, o, H, I, c, f, p, J, g, e, K, L, N, O int32
	var P, q, Q, r, s, t, u, v, R, S, T int32
	h = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < h {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if z != 63 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if B == 0 {
		goto d
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 122
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.T0[C].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < E {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if 0 < I {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	T = m.G0
	m.G0 = T + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
e:
	d = 332
	j = h
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+24))
	n = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Fn22552(m, l0, 1, n, b+48+n<<2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	Fn22552(m, l0, 0, l, b - -64 + l<<2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+b-304))) = 0
	o = j + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if o < H {
		d = d + 4
		j = o
		goto i
	}
	goto f
g:
	c = b
	f = l0 + 360
	p = 0
j:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+332+J<<(uint(g)%32))))
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	L = *(*int32)(unsafe.Add(a, uint32(b+48+K<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, uint32(c+80))) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+24))
	O = *(*int32)(unsafe.Add(a, uint32(b - -64 + N<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, uint32(c+120))) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if P != 0 {
		goto k
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c+200))) = r
	s = r
	t = 160
l:
	*(*int32)(unsafe.Add(a, uint32(t+c))) = s
	u = 4
	v = p + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if v < R {
		c = c + u
		f = f + u
		p = v
		goto j
	}
	goto h
k:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(c+160))) = q
	Q = *(*int32)(unsafe.Add(a, uint32(e)+36))
	s = base.B2i32(q < Q)
	t = 200
	goto l
}
func Fn22600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, S, p, T, q, U, r, s, c, e, t, u, v, w, x, y int32
	var b, f, j, k, z, V, g, A, W, X, B, Y, Z, aa, C, l int32
	var ab, d, D, ac, E, ad, n, ae, af, ag, F, G, H, I, J, ah int32
	var h, K, L, N, O, ai, P, Q, aj, ak, R, al, am, o, an, ao int32
	var ap, aq int32
	i = l2 << 2
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i+S)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(T+i)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(U+i)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	t = *(*int32)(unsafe.Add(a, uint32(e)+52))
	u = *(*int32)(unsafe.Add(a, uint32(e)+48))
	v = *(*int32)(unsafe.Add(a, uint32(e)+44))
	w = *(*int32)(unsafe.Add(a, uint32(e)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = int32(uint32(x) >> 1)
	if y != 0 {
		b = s
		f = r
		j = q
		k = p
		z = y
		for {
			V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			g = 2
			A = V << (uint(g) % 32)
			W = *(*int32)(unsafe.Add(a, uint32(v+A)))
			X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			B = X << (uint(g) % 32)
			Y = *(*int32)(unsafe.Add(a, uint32(u+B)))
			Z = *(*int32)(unsafe.Add(a, uint32(A+t)))
			aa = *(*int32)(unsafe.Add(a, uint32(B+w)))
			C = c + aa
			l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			ab = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ab)
			d = 1
			D = c + (Y+Z)>>16
			ac = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(ac)
			E = c + W
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+E))))
			*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(ad)
			n = int32(*(*uint8)(unsafe.Add(a, uint32(f+d))))
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
			*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(ae)
			af = int32(*(*uint8)(unsafe.Add(a, uint32(n+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(af)
			ag = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
			*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(ag)
			F = f + g
			G = b + 6
			H = k + d
			I = j + d
			J = z - d
			if J != 0 {
				b = G
				f = F
				j = I
				k = H
				z = J
				continue
			}
			break
			break
		}
		ah = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		h = G
		K = F
		L = I
		N = H
		O = ah
	} else {
		h = s
		K = r
		L = q
		N = p
		O = x
	}
	if O&1 != 0 {
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
		P = 2
		Q = ai << (uint(P) % 32)
		aj = *(*int32)(unsafe.Add(a, uint32(v+Q)))
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		R = ak << (uint(P) % 32)
		al = *(*int32)(unsafe.Add(a, uint32(u+R)))
		am = *(*int32)(unsafe.Add(a, uint32(Q+t)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
		an = *(*int32)(unsafe.Add(a, uint32(R+w)))
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+an)))))
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ao)
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+(am+al)>>16)))))
		*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+aj)))))
		*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aq)
	} else {
	}
	return
}
func Fn22609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, S, p, T, q, U, r, s, c, e, t, u, v, w, x, y int32
	var b, f, j, k, z, V, g, A, W, X, B, Y, Z, aa, C, l int32
	var ab, d, D, ac, E, ad, n, ae, af, ag, F, G, H, I, J, ah int32
	var h, K, L, N, O, ai, P, Q, aj, ak, R, al, am, o, an, ao int32
	var ap, aq int32
	i = l2 << 2
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i+S)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(T+i)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(U+i)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	t = *(*int32)(unsafe.Add(a, uint32(e)+52))
	u = *(*int32)(unsafe.Add(a, uint32(e)+48))
	v = *(*int32)(unsafe.Add(a, uint32(e)+44))
	w = *(*int32)(unsafe.Add(a, uint32(e)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = int32(uint32(x) >> 1)
	if y != 0 {
		b = s
		f = r
		j = q
		k = p
		z = y
		for {
			V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			g = 2
			A = V << (uint(g) % 32)
			W = *(*int32)(unsafe.Add(a, uint32(v+A)))
			X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			B = X << (uint(g) % 32)
			Y = *(*int32)(unsafe.Add(a, uint32(u+B)))
			Z = *(*int32)(unsafe.Add(a, uint32(A+t)))
			aa = *(*int32)(unsafe.Add(a, uint32(B+w)))
			C = c + aa
			l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			ab = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
			*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(ab)
			d = 1
			D = c + (Y+Z)>>16
			ac = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(ac)
			E = c + W
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+E))))
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ad)
			n = int32(*(*uint8)(unsafe.Add(a, uint32(f+d))))
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
			*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(ae)
			af = int32(*(*uint8)(unsafe.Add(a, uint32(n+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(af)
			ag = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
			*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(ag)
			F = f + g
			G = b + 6
			H = k + d
			I = j + d
			J = z - d
			if J != 0 {
				b = G
				f = F
				j = I
				k = H
				z = J
				continue
			}
			break
			break
		}
		ah = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		h = G
		K = F
		L = I
		N = H
		O = ah
	} else {
		h = s
		K = r
		L = q
		N = p
		O = x
	}
	if O&1 != 0 {
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
		P = 2
		Q = ai << (uint(P) % 32)
		aj = *(*int32)(unsafe.Add(a, uint32(v+Q)))
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		R = ak << (uint(P) % 32)
		al = *(*int32)(unsafe.Add(a, uint32(u+R)))
		am = *(*int32)(unsafe.Add(a, uint32(Q+t)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
		an = *(*int32)(unsafe.Add(a, uint32(R+w)))
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+an)))))
		*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(ao)
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+(am+al)>>16)))))
		*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+aj)))))
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aq)
	} else {
	}
	return
}
func Fn22617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, T, q, U, r, V, s, t, c, f, u, v, w, x, y, z int32
	var b, g, k, l, A, W, X, d, B, Y, e, C, Z, n, aa, ab int32
	var D, ac, E, ad, F, ae, G, af, ag, o, ah, ai, aj, H, I, J int32
	var K, L, h, N, O, P, ak, al, i, p, am, Q, R, an, ao, ap int32
	var S, aq, ar, as, at int32
	j = l2 << 2
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(j+T)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(U+j)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(V+j)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	u = *(*int32)(unsafe.Add(a, uint32(f)+52))
	v = *(*int32)(unsafe.Add(a, uint32(f)+48))
	w = *(*int32)(unsafe.Add(a, uint32(f)+44))
	x = *(*int32)(unsafe.Add(a, uint32(f)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = int32(uint32(y) >> 1)
	if z != 0 {
		b = t
		g = s
		k = q
		l = r
		A = z
		for {
			W = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			X = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			d = 2
			B = X << (uint(d) % 32)
			Y = *(*int32)(unsafe.Add(a, uint32(x+B)))
			e = 1
			C = c + Y<<(uint(e)%32)
			Z = int32(*(*int16)(unsafe.Add(a, uint32(g))))
			n = Z << (uint(e) % 32)
			aa = int32(*(*uint16)(unsafe.Add(a, uint32(C+n))))
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aa)
			ab = *(*int32)(unsafe.Add(a, uint32(B+v)))
			D = W << (uint(d) % 32)
			ac = *(*int32)(unsafe.Add(a, uint32(u+D)))
			E = c + (ab+ac)>>16<<(uint(e)%32)
			ad = int32(*(*uint16)(unsafe.Add(a, uint32(E+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+d))) = uint16(ad)
			F = 4
			ae = *(*int32)(unsafe.Add(a, uint32(D+w)))
			G = c + ae<<(uint(e)%32)
			af = int32(*(*uint16)(unsafe.Add(a, uint32(G+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+F))) = uint16(af)
			ag = int32(*(*int16)(unsafe.Add(a, uint32(g+d))))
			o = ag << (uint(e) % 32)
			ah = int32(*(*uint16)(unsafe.Add(a, uint32(C+o))))
			*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(ah)
			ai = int32(*(*uint16)(unsafe.Add(a, uint32(o+E))))
			*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(ai)
			aj = int32(*(*uint16)(unsafe.Add(a, uint32(o+G))))
			*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(aj)
			H = g + F
			I = b + 12
			J = k + d
			K = l + d
			L = A - e
			if L != 0 {
				b = I
				g = H
				k = J
				l = K
				A = L
				continue
			}
			break
			break
		}
		h = I
		N = H
		O = J
		P = K
	} else {
		h = t
		N = s
		O = q
		P = r
	}
	if y&1 != 0 {
		ak = int32(*(*int16)(unsafe.Add(a, uint32(P))))
		al = int32(*(*int16)(unsafe.Add(a, uint32(N))))
		i = 1
		p = al << (uint(i) % 32)
		am = int32(*(*int16)(unsafe.Add(a, uint32(O))))
		Q = 2
		R = am << (uint(Q) % 32)
		an = *(*int32)(unsafe.Add(a, uint32(x+R)))
		ao = int32(*(*uint16)(unsafe.Add(a, uint32(p+(c+an<<(uint(i)%32))))))
		*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ao)
		ap = *(*int32)(unsafe.Add(a, uint32(R+v)))
		S = ak << (uint(Q) % 32)
		aq = *(*int32)(unsafe.Add(a, uint32(u+S)))
		ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+(ap+aq)>>16<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(ar)
		as = *(*int32)(unsafe.Add(a, uint32(S+w)))
		at = int32(*(*uint16)(unsafe.Add(a, uint32(c+as<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(at)
	} else {
	}
	return
}
func Fn22626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, T, q, U, r, V, s, t, c, f, u, v, w, x, y, z int32
	var b, g, k, l, A, W, B, X, d, C, Y, e, D, Z, n, aa int32
	var ab, E, ac, F, ad, ae, G, af, ag, o, ah, ai, aj, H, I, J int32
	var K, L, h, N, O, P, ak, al, i, p, am, Q, R, an, ao, ap int32
	var S, aq, ar, as, at int32
	j = l2 << 2
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(j+T)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(U+j)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(V+j)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	u = *(*int32)(unsafe.Add(a, uint32(f)+52))
	v = *(*int32)(unsafe.Add(a, uint32(f)+48))
	w = *(*int32)(unsafe.Add(a, uint32(f)+44))
	x = *(*int32)(unsafe.Add(a, uint32(f)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = int32(uint32(y) >> 1)
	if z != 0 {
		b = t
		g = s
		k = q
		l = r
		A = z
		for {
			W = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			B = 4
			X = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			d = 2
			C = X << (uint(d) % 32)
			Y = *(*int32)(unsafe.Add(a, uint32(x+C)))
			e = 1
			D = c + Y<<(uint(e)%32)
			Z = int32(*(*int16)(unsafe.Add(a, uint32(g))))
			n = Z << (uint(e) % 32)
			aa = int32(*(*uint16)(unsafe.Add(a, uint32(D+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+B))) = uint16(aa)
			ab = *(*int32)(unsafe.Add(a, uint32(C+v)))
			E = W << (uint(d) % 32)
			ac = *(*int32)(unsafe.Add(a, uint32(u+E)))
			F = c + (ab+ac)>>16<<(uint(e)%32)
			ad = int32(*(*uint16)(unsafe.Add(a, uint32(F+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+d))) = uint16(ad)
			ae = *(*int32)(unsafe.Add(a, uint32(E+w)))
			G = c + ae<<(uint(e)%32)
			af = int32(*(*uint16)(unsafe.Add(a, uint32(G+n))))
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
			ag = int32(*(*int16)(unsafe.Add(a, uint32(g+d))))
			o = ag << (uint(e) % 32)
			ah = int32(*(*uint16)(unsafe.Add(a, uint32(D+o))))
			*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(ah)
			ai = int32(*(*uint16)(unsafe.Add(a, uint32(o+F))))
			*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(ai)
			aj = int32(*(*uint16)(unsafe.Add(a, uint32(o+G))))
			*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(aj)
			H = g + B
			I = b + 12
			J = k + d
			K = l + d
			L = A - e
			if L != 0 {
				b = I
				g = H
				k = J
				l = K
				A = L
				continue
			}
			break
			break
		}
		h = I
		N = H
		O = J
		P = K
	} else {
		h = t
		N = s
		O = q
		P = r
	}
	if y&1 != 0 {
		ak = int32(*(*int16)(unsafe.Add(a, uint32(P))))
		al = int32(*(*int16)(unsafe.Add(a, uint32(N))))
		i = 1
		p = al << (uint(i) % 32)
		am = int32(*(*int16)(unsafe.Add(a, uint32(O))))
		Q = 2
		R = am << (uint(Q) % 32)
		an = *(*int32)(unsafe.Add(a, uint32(x+R)))
		ao = int32(*(*uint16)(unsafe.Add(a, uint32(p+(c+an<<(uint(i)%32))))))
		*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(ao)
		ap = *(*int32)(unsafe.Add(a, uint32(R+v)))
		S = ak << (uint(Q) % 32)
		aq = *(*int32)(unsafe.Add(a, uint32(u+S)))
		ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+(ap+aq)>>16<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(ar)
		as = *(*int32)(unsafe.Add(a, uint32(S+w)))
		at = int32(*(*uint16)(unsafe.Add(a, uint32(c+as<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(at)
	} else {
	}
	return
}
func Fn23464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, aK, aL, aM, s, W, t, aN, p, X, aO, u, v, b, aP, aQ int32
	var aR, w, Y, x, aS, y, i, aT, z, A, Z, aa, ab, ac, ad, B int32
	var C, e, ae, af, aU, D, E, ag, ah, f, q, F, c, j, ai, aj int32
	var ak, G, g, al, am, d, an, aV, aW, aX, ao, aY, H, I, aZ, J int32
	var K, a0, k, ap, L, aq, a1, N, r, ar, as, O, at, au, av, h int32
	var a2, aw, P, a3, l, a4, Q, R, ax, ay, S, az, T, aA, aB, aC int32
	var aD, aE, n, aF, a5, a6, a7, aG, a8, U, a9, aH, aI, ba, aJ, bb int32
	var o, bc, bd, be, bf int32
	_ = aU
	V = 0
	aK = m.G0
	m.G0 = aK - 32
	aL = m.G0
	if aL < V {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aM {
		o = l2
		goto h
	}
	s = 0
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	t = base.I32_extend16_s(W)
	if W&17 != 0 {
		p = s
		goto i
	}
	if t&2 != 0 {
		p = l1 + 6
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = aN
i:
	X = -2
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t < 0 {
		goto p
	}
	u = t >> 5
q:
	if u <= 0 {
		x = s
		goto j
	}
	v = p
r:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if uint32(b) <= 255 {
		goto s
	}
	if uint32(b) < 8206 {
		goto k
	}
	if uint32(b) <= 12336 {
		goto t
	}
	if 264 < uint32((b+706)&65535) {
		goto k
	}
	w = base.B2i32(uint32((b+443)&65535) < 65275)
l:
	if w != 0 {
		x = s
		goto j
	}
k:
	Y = v + 2
	if uint32(Y) < uint32(p+u<<1) {
		v = Y
		goto r
	}
	x = 1
j:
	if x == 0 {
		f = X
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if y < 0 {
		goto u
	}
	i = y >> 5
v:
	if i <= 0 {
		f = X
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y&2 != 0 {
		goto w
	}
	z = aT
x:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if A == 48 {
		goto y
	}
	if 8 < uint32((A-49)&65535) {
		f = -1
		goto a
	}
	ab = A - 48
	if i == 1 {
		f = ab
		goto a
	}
	ac = ab
	ad = 0
z:
	B = i - 1
	C = z + 2
	e = ac
	ae = ad
A:
	if B == 0 {
		goto B
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if 9 < uint32((af-48)&65535) {
		goto C
	}
	aU = base.B2i32(214748363 < e)
	if 214748363 < e {
		goto D
	}
	D = e*10 + af - 48
E:
	if 214748363 < e {
		goto F
	}
	E = ae
G:
	ag = B - 1
	if ag != 0 {
		B = ag
		C = C + 2
		e = D
		ae = E
		goto A
	}
	if E&255 != 0 {
		goto H
	}
	ah = D
I:
	f = ah
a:
	q = f
m:
	if -1 <= q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	o = l2
h:
	if o != 0 {
		goto K
	}
e:
	bf = m.G0
	m.G0 = bf + 32
	return
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	u = aO
	goto q
s:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))))
	w = aP & 1
	goto l
t:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+-8192)>>5))+uint32(_consts[58]))))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[59])))
	w = int32(uint32(aR)>>(uint(b)%32)) & 1
	goto l
u:
	i = aS
	goto v
w:
	z = l1 + 6
	goto x
y:
	Z = 1
	aa = 0
	if i != Z {
		ac = aa
		ad = Z
		goto z
	}
	f = aa
	goto a
B:
	q = -1
	goto m
C:
	q = -1
	goto m
D:
	D = e
	goto E
F:
	E = 1
	goto G
H:
	ah = -2
	goto I
J:
	F = l0 + 120
	c = V
	j = l2
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if c != 0 {
		goto L
	}
	G = 0
M:
	g = ai + G<<4
	al = G
N:
	am = 1
	d = al + am
	an = g + 16
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	switch aV - am {
	case 0:
		goto f
	default:
		g = an
		al = d
		goto N
	case 4:
		goto O
	}
P:
	o = j
	goto h
L:
	aj = *(*int32)(unsafe.Add(a, uint32(ai+c<<4)+12))
	if c < aj {
		goto Q
	}
	ak = c
R:
	G = ak
	goto M
Q:
	ak = aj
	goto R
f:
	goto P
O:
	if d-1 < -1 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aW {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if aX == 8 {
		goto S
	}
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(g+42))))
	if q != a5 {
		c = d
		goto b
	}
n:
	if j != 0 {
		U = j
		goto g
	}
	if l2 == 0 {
		U = j
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	aG = m.T0[a7].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	if aG != 0 {
		U = aG
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto e
S:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ao&1 != 0 {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(g+36)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+40))))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = base.I32_extend16_s(ao)
	if J&2 != 0 {
		goto U
	}
	K = aZ
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J < 0 {
		goto W
	}
	k = J >> 5
X:
	ap = 0
	if ap < k {
		goto Y
	}
	L = ap
Z:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if aq&1 != 0 {
		n = 255
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	N = base.I32_extend16_s(aq)
	if N < 0 {
		goto aa
	}
	r = N >> 5
ab:
	if H < r {
		goto ac
	}
	ar = r
ad:
	as = 0
	if as <= H {
		goto ae
	}
	O = as
af:
	at = r - O
	if I < at {
		goto ag
	}
	au = at
ah:
	av = 0
	if av <= I {
		goto ai
	}
	h = av
aj:
	if K == 0 {
		goto ak
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aw = k & (k >> 31) << 1
	P = K + aw
	if L < 0 {
		goto al
	}
	l = L
am:
	a4 = base.B2i32(h < l)
	Q = base.B2i32(l < h) - a4
	if h < l {
		goto an
	}
	R = l
ao:
	if R <= 0 {
		n = Q
		goto d
	}
	if N&2 != 0 {
		goto ap
	}
	ax = a2
aq:
	ay = O<<1 + ax
	if ay == P {
		n = Q
		goto d
	}
	S = ay
	az = R + 1
	T = P
ar:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if aA == aB {
		goto as
	}
	n = int32(uint32(aA-aB)>>15) | 1
d:
	aF = base.I32_extend8_s(n)
at:
	if aF != 0 {
		c = d
		goto b
	}
	goto n
T:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if (aY^-1)&1 != 0 {
		c = d
		goto b
	}
	goto n
U:
	K = l1 + 6
	goto V
W:
	k = a0
	goto X
Y:
	L = k
	goto Z
aa:
	r = a1
	goto ab
ac:
	ar = H
	goto ad
ae:
	O = ar
	goto af
ag:
	au = I
	goto ah
ai:
	h = au
	goto aj
ak:
	aF = base.I32_extend8_s(base.B2i32(h != 0))
	goto at
al:
	a3 = Fn26892(m, P+aw)
	a = m.M
	l = a3
	goto am
an:
	R = h
	goto ao
ap:
	ax = l0 + 126
	goto aq
as:
	aC = 2
	aD = 1
	aE = az - aD
	if aD < aE {
		S = S + aC
		az = aE
		T = T + aC
		goto ar
	}
	n = Q
	goto d
g:
	Fn23458(m, l0, d, U, l3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if aH == 0 {
		goto au
	}
	aJ = aH
av:
	Fn26383(m, aJ, d, 1, l3)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		c = d
		j = 0
		goto b
	}
c:
	return
au:
	aI = Fn26366(m, 15598, 15599, 0, l3)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = aI
	aJ = aI
	goto av
K:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m.T0[bd].(func(*base.Module, int32))(m, o)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn24748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, a7, c, b, a8, ab, a9, ac, ad, ba, ae, bb, af, ag, bc, ah int32
	var bd, ai, aj, ak, be, bf, F, d, bg, i, al, am, bh, j, an, bi int32
	var G, k, ao, ap, H, aq, ar, as, l, n, bj, at, au, I, J, o int32
	var av, bk, K, p, aw, L, N, ax, bl, e, bm, q, ay, bn, O, r int32
	var az, aA, P, aB, aC, aD, s, bo, aE, aF, aG, t, aH, bp, Q, u int32
	var R, aI, bq, f, br, v, aJ, bs, S, w, aK, aL, T, aM, aN, aO int32
	var x, bt, aP, aQ, aR, y, aS, bu, U, z, V, aT, bv, g, bw, A int32
	var aU, bx, W, B, aV, aW, X, aX, aY, aZ, C, by, a0, a1, a2, D int32
	var a3, bz, Y, E, Z, a4, bA, a5, a6, h int32
	aa = 0
	a7 = m.G0
	c = a7 - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	if l3 == aa {
		goto m
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ad)
	ba = Fn24755(m, l0, l1, b, c+12)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ae <= ad {
		goto n
	}
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(bb)
	af = ba
	ag = ae
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b + ag
	h = af
a:
	m.G0 = c + 16
	return h
g:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+616)))
	if ak&1 != 0 {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+620))
	F = base.I32_extend16_s(ak)
	if F < 0 {
		goto q
	}
	d = F >> 5
r:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	if F&2 != 0 {
		goto s
	}
	i = bg
t:
	al = 0
	if al < d {
		goto u
	}
	am = al
v:
	bh = m.G0
	j = bh - 16
	m.G0 = j
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if an&1 != 0 {
		p = 255
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = base.I32_extend16_s(an)
	if G < 0 {
		goto w
	}
	k = G >> 5
x:
	if b < k {
		goto y
	}
	ao = k
z:
	ap = 0
	if ap <= b {
		goto A
	}
	H = ap
B:
	aq = k - H
	if d < aq {
		goto C
	}
	ar = aq
D:
	as = 0
	if as <= d {
		goto E
	}
	l = as
F:
	if i != 0 {
		goto G
	}
	n = 0
H:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if G&2 != 0 {
		goto I
	}
	at = bj
J:
	au = H<<1 + at
	if i != 0 {
		goto K
	}
	I = 0
L:
	J = i + I<<1
	if au != J {
		goto M
	}
	if n < 0 {
		goto N
	}
	K = n
O:
	if l == K {
		goto h
	}
	p = int32(uint32(l-K)>>24) | 1
b:
	m.G0 = j + 16
	aw = base.I32_extend8_s(p)
P:
	if aw != 0 {
		goto Q
	}
	a4 = 0
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+620))
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+616)))
	if a5 < a4 {
		goto R
	}
	a6 = a5 >> 5
S:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a6 + b
	h = a4
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b + aj
	h = ai
	goto a
n:
	bc = Fn24756(m, l0, l1, b, c+12)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah <= 0 {
		goto g
	}
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(bd)
	ai = bc
	aj = ah
	goto i
m:
	a8 = Fn24755(m, l0, l1, b, c+12)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < ab {
		af = a8
		ag = ab
		goto o
	}
	a9 = Fn24756(m, l0, l1, b, c+12)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < ac {
		ai = a9
		aj = ac
		goto i
	}
	goto g
p:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aw = (be ^ -1) & 1
	goto P
q:
	d = bf
	goto r
s:
	i = l0 + 618
	goto t
u:
	am = d
	goto v
w:
	k = bi
	goto x
y:
	ao = b
	goto z
A:
	H = ao
	goto B
C:
	ar = d
	goto D
E:
	l = ar
	goto F
G:
	n = am
	goto H
h:
	p = 0
	goto b
I:
	at = l1 + 6
	goto J
K:
	I = d & (d >> 31)
	goto L
M:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	av = Fn26873(m, au, l, J, n, 65536, o, o, j+12)
	a = m.M
	if av == o {
		goto h
	}
	p = int32(uint32(av)>>24) | 1
	goto b
N:
	bk = Fn26892(m, J+I<<1)
	a = m.M
	K = bk
	goto O
Q:
	L = 0
	N = L
T:
	ax = N + 2
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(N)+uint32(_consts[60]))))
	if bl != 0 {
		N = ax
		goto T
	}
	e = (ax - 2) >> 1
	bm = m.G0
	q = bm - 16
	m.G0 = q
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ay&1 != 0 {
		u = 255
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = base.I32_extend16_s(ay)
	if O < 0 {
		goto U
	}
	r = O >> 5
V:
	if b < r {
		goto W
	}
	az = r
X:
	aA = 0
	if aA <= b {
		goto Y
	}
	P = aA
Z:
	aB = r - P
	if e < aB {
		goto aa
	}
	aC = aB
ab:
	aD = 0
	if aD <= e {
		goto ac
	}
	s = aD
ad:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if O&2 != 0 {
		goto ae
	}
	aE = bo
af:
	aF = P<<1 + aE
	aG = 23939088
	if aF != aG {
		goto ag
	}
	if e < 0 {
		goto ah
	}
	Q = e
ai:
	if s == Q {
		goto j
	}
	u = int32(uint32(s-Q)>>24) | 1
c:
	m.G0 = q + 16
	if base.I32_extend8_s(u) == 0 {
		Z = e
		goto d
	}
	R = 0
aj:
	aI = R + 2
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(R)+uint32(_consts[61]))))
	if bq != 0 {
		R = aI
		goto aj
	}
	f = (aI - 2) >> 1
	br = m.G0
	v = br - 16
	m.G0 = v
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if aJ&1 != 0 {
		z = 255
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = base.I32_extend16_s(aJ)
	if S < 0 {
		goto ak
	}
	w = S >> 5
al:
	if b < w {
		goto am
	}
	aK = w
an:
	aL = 0
	if aL <= b {
		goto ao
	}
	T = aL
ap:
	aM = w - T
	if f < aM {
		goto aq
	}
	aN = aM
ar:
	aO = 0
	if aO <= f {
		goto as
	}
	x = aO
at:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if S&2 != 0 {
		goto au
	}
	aP = bt
av:
	aQ = T<<1 + aP
	aR = 23939096
	if aQ != aR {
		goto aw
	}
	if f < 0 {
		goto ax
	}
	U = f
ay:
	if x == U {
		goto k
	}
	z = int32(uint32(x-U)>>24) | 1
e:
	m.G0 = v + 16
	if base.I32_extend8_s(z) == 0 {
		Z = f
		goto d
	}
	V = 0
az:
	aT = V + 2
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(V)+uint32(_consts[62]))))
	if bv != 0 {
		V = aT
		goto az
	}
	g = (aT - 2) >> 1
	bw = m.G0
	A = bw - 16
	m.G0 = A
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if aU&1 != 0 {
		E = 255
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = base.I32_extend16_s(aU)
	if W < 0 {
		goto aA
	}
	B = W >> 5
aB:
	if b < B {
		goto aC
	}
	aV = B
aD:
	aW = 0
	if aW <= b {
		goto aE
	}
	X = aW
aF:
	aX = B - X
	if g < aX {
		goto aG
	}
	aY = aX
aH:
	aZ = 0
	if aZ <= g {
		goto aI
	}
	C = aZ
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W&2 != 0 {
		goto aK
	}
	a0 = by
aL:
	a1 = X<<1 + a0
	a2 = 23939104
	if a1 != a2 {
		goto aM
	}
	if g < 0 {
		goto aN
	}
	Y = g
aO:
	if C == Y {
		goto l
	}
	E = int32(uint32(C-Y)>>24) | 1
f:
	m.G0 = A + 16
	if base.I32_extend8_s(E) == 0 {
		Z = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
	h = L
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = Z + b
	h = L
	goto a
U:
	r = bn
	goto V
W:
	az = b
	goto X
Y:
	P = az
	goto Z
aa:
	aC = e
	goto ab
ac:
	s = aC
	goto ad
j:
	u = 0
	goto c
ae:
	aE = l1 + 6
	goto af
ag:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	aH = Fn26873(m, aF, s, aG, e, 65536, t, t, q+12)
	a = m.M
	if aH == t {
		goto j
	}
	u = int32(uint32(aH)>>24) | 1
	goto c
ah:
	bp = Fn26892(m, 23939088)
	a = m.M
	Q = bp
	goto ai
ak:
	w = bs
	goto al
am:
	aK = b
	goto an
ao:
	T = aK
	goto ap
aq:
	aN = f
	goto ar
as:
	x = aN
	goto at
k:
	z = 0
	goto e
au:
	aP = l1 + 6
	goto av
aw:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = y
	aS = Fn26873(m, aQ, x, aR, f, 65536, y, y, v+12)
	a = m.M
	if aS == y {
		goto k
	}
	z = int32(uint32(aS)>>24) | 1
	goto e
ax:
	bu = Fn26892(m, 23939096)
	a = m.M
	U = bu
	goto ay
aA:
	B = bx
	goto aB
aC:
	aV = b
	goto aD
aE:
	X = aV
	goto aF
aG:
	aY = g
	goto aH
aI:
	C = aY
	goto aJ
l:
	E = 0
	goto f
aK:
	a0 = l1 + 6
	goto aL
aM:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = D
	a3 = Fn26873(m, a1, C, a2, g, 65536, D, D, A+12)
	a = m.M
	if a3 == D {
		goto l
	}
	E = int32(uint32(a3)>>24) | 1
	goto f
aN:
	bz = Fn26892(m, 23939104)
	a = m.M
	Y = bz
	goto aO
R:
	a6 = bA
	goto S
}
func Fn25061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, v, w, x, d, l, e, y, z, A, n, g, B, f, h, i int32
	var b, o, C, j, p, D, E, F, q, r, s, c, t, G, H, u int32
	var I, J int32
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+472)))
	if 0 < k {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = d
	if d == e {
		g = d
		goto b
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(A)
	n = 1
e:
	if d != x {
		goto f
	}
	if n != 0 {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = e
	g = e
b:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = l
	f = g
	h = l
g:
	if f == h {
		goto h
	}
	i = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = i
	b = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	if uint32(b) < 192 {
		c = b
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>5))+uint32(_consts[63]))))
	if o == 0 {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[64])))
	if int32(uint32(C)>>(uint(b)%32))&1 == 0 {
		c = b
		goto a
	}
	if b&65281 != 3841 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = f
	E = Fn25062(m, l0, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto k
	}
	if E == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = q + 2
	r = q
m:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	c = s
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)+8))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 4
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H+int32(uint32(c)>>(uint(u)%32))&4094))))
	J = *(*int32)(unsafe.Add(a, uint32(G+I<<(uint(u)%32)+c&31<<2)))
	return J
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	f = w
	h = v
	goto g
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	n = base.B2i32(y == z)
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = d + 2
	r = d
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	return 192
i:
	if i == h {
		c = b
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(j) < 768 {
		c = b
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>5))+uint32(_consts[65]))))
	if p == 0 {
		c = b
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[66])))
	if int32(uint32(D)>>(uint(j)%32))&1 == 0 {
		c = b
		goto a
	}
	goto j
k:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	return 192
}
func Fn25680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, T, U, V, W, X, i, Y, s, Z, t, u, n, v, w, aa int32
	var o, x, y, ab, z, ac, A, ad, j, g, ae, p, af, f, ag, ah int32
	var B, d, ai, aj, b, ak, al, am, an, k, ao, C, ap, D, E, q int32
	var F, G, aq, r, H, I, ar, J, as, K, at, l, au, e, L, N int32
	var av, aw, ax, ay, O, P, Q, R, S, az, h int32
	if l1&-1024 != 55296 {
		goto e
	}
	p = 1
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(p) < uint32(af) {
		e = p
		goto b
	}
	f = p
f:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(ag) <= uint32(f) {
		h = 0
		goto a
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(ah) <= uint32(f) {
		e = f
		goto b
	}
	B = f & 6
	if 3 <= uint32(B) {
		goto g
	}
	return int32(uint32(B) >> 1)
a:
	return h
b:
	L = 0
	N = e & 65535
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(N) <= uint32(av) {
		h = L
		goto a
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if N == aw|1 {
		h = L
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(e&65535) < uint32(O) {
		goto h
	}
	P = ay + (e - O)
i:
	Q = ax + P&65534
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	S = int32(uint32(R) >> 8)
	if R&128 == 0 {
		h = S
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Q-1))))
	h = az<<8 | S
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(l1) <= 65535 {
		goto j
	}
	if uint32(l1) <= 1114111 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = ad - 1
c:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(T+j<<1))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(g) < uint32(ae) {
		e = g
		goto b
	}
	if uint32(g) < 64512 {
		f = g
		goto f
	}
	return int32(uint32(g)>>1) & 255 * 257
j:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U+int32(uint32(l1)>>5)&134217726))))
	j = V + l1&63
	goto c
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W <= l1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if Y != 0 {
		goto m
	}
	s = 2040
n:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(i+l1>>14<<1+s))))
	t = int32(*(*int16)(unsafe.Add(a, uint32(i+int32(uint32(l1)>>8)&62+Z<<1))))
	u = t & 65535
	n = int32(uint32(l1) >> 4)
	v = n & 31
	if 0 <= t {
		goto o
	}
	o = 1
	x = 2
	y = i + u&32767<<(uint(o)%32) + n&24<<(uint(o)%32) + int32(uint32(v)>>(uint(x)%32))&6
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	z = n & 7 << (uint(o) % 32)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(y+z)+2)))
	A = ab<<(uint(z+x)%32)&196608 | ac
p:
	j = A + l1&15
	goto c
l:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = X - 2
	goto c
m:
	s = 128
	goto n
o:
	w = 1
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(i+v<<(uint(w)%32)+u<<(uint(w)%32)))))
	A = aa
	goto p
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	b = l1 + int32(uint32(f)>>3) - aj
	if uint32(b) <= 65535 {
		goto q
	}
	if uint32(b) <= 1114111 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = at - 1
d:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(ai+l<<1))))
	e = au
	goto b
q:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak+int32(uint32(b)>>5)&134217726))))
	l = al + b&63
	goto d
r:
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if am <= b {
		goto s
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if ao != 0 {
		goto t
	}
	C = 2040
u:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(k+b>>14<<1+C))))
	D = int32(*(*int16)(unsafe.Add(a, uint32(k+int32(uint32(b)>>8)&62+ap<<1))))
	E = D & 65535
	q = int32(uint32(b) >> 4)
	F = q & 31
	if 0 <= D {
		goto v
	}
	r = 1
	H = 2
	I = k + E&32767<<(uint(r)%32) + q&24<<(uint(r)%32) + int32(uint32(F)>>(uint(H)%32))&6
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	J = q & 7 << (uint(r) % 32)
	as = int32(*(*uint16)(unsafe.Add(a, uint32(I+J)+2)))
	K = ar<<(uint(J+H)%32)&196608 | as
w:
	l = K + b&15
	goto d
s:
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = an - 2
	goto d
t:
	C = 128
	goto u
v:
	G = 1
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(k+F<<(uint(G)%32)+E<<(uint(G)%32)))))
	K = aq
	goto w
h:
	P = e
	goto i
}
func Fn26380(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, g, F, G, H, v, j, w, k, h, l, n, d, o, i int32
	var I, x, J, K, L, p, e, f, y, N, q, z, r, c, A, O int32
	var P, s, B, C, Q, D, t, R, u, S, T, U int32
	E = m.G0
	b = E - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	G = m.T0[F].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = G & 2147483647
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	k = base.I32_rem_s(j^67108864, w)
	h = k
	l = w
	n = 0
	d = -1
g:
	o = v + h*12
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	if j == i {
		goto h
	}
	if 0 <= i {
		e = l
		f = d
		goto b
	}
	if d < 0 {
		goto i
	}
	p = d
j:
	if i == -2147483647 {
		r = p
		goto c
	}
	e = l
	f = p
b:
	if n == 0 {
		goto k
	}
	q = n
l:
	z = base.I32_rem_s(h+q, e)
	if z != k {
		h = z
		l = e
		n = q
		d = f
		goto g
	}
	if 0 <= f {
		r = f
		goto c
	}
	if i != -2147483647 {
		goto m
	}
	r = k
c:
	c = v + r*12
n:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O < A {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = P - 1
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C == 0 {
		goto e
	}
	m.T0[B].(func(*base.Module, int32))(m, C)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if D == 0 {
		goto o
	}
	t = 0
	if s == t {
		u = t
		goto f
	}
	m.T0[D].(func(*base.Module, int32))(m, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = t
f:
	*(*int64)(unsafe.Add(a, uint32(c))) = 2147483648
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if T <= S {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn26375(m, l1, b+28)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	return
a:
	return
m:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, b+12, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		c = o
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e = L
	f = d
	goto b
i:
	p = h
	goto j
k:
	y = 1
	N = base.I32_rem_s(j, e-y)
	q = N + y
	goto l
o:
	u = s
	goto f
}
