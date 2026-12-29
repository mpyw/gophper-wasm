//go:build !arm64 && !amd64

package p126

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p125"
	"unsafe"
)

func Fn909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, b, c, C, ai, D, aj, ak, al, E, am, k, l, F, G, H int32
	var g, an, n, ao, ap, aq, I, ar, o, as, J, p, at, q, au, K int32
	var h, av, aw, ax, r, s, ay, az, t, aA, aB, aC, aD, aE, e, aF int32
	var aG, f, aH, L, aI, u, v, N, O, P, Q, R, S, w, aJ, T int32
	var x, aK, aL, aM, U, y, d, aN, i, aO, aP, aQ, aR, aS, aT, V int32
	var aU, aV, W, aW, aX, aY, j, aZ, a0, a1, X, Y, Z, a2, z, A int32
	var aa, B, ab, ac, ad, ae, af, ag, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb int32
	_, _, _ = aK, aQ, a6
	ah = m.G0
	b = ah - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = base.B2i32(C == 1)
	if C == 1 {
		goto b
	}
	D = 1
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == aj {
		g = D
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = ak + al
	if E == 0 {
		g = D
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = am
	l = E - 1
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = base.B2i32(F == 0)
	if F != 0 {
		g = G
		goto c
	}
	H = 1
	if l != 0 {
		k = k + H
		l = l - H
		goto f
	}
	g = G
c:
	if g != 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = Fn881(m, c, ap, aq, 1)
	a = m.M
	if I == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = p
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = at + 1
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	au = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = au + 1
	K = 1
	h = Fn893(m, K, K)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = 5
	*(*uint8)(unsafe.Add(a, uint32(aw)+1)) = uint8(ax)
	if uint32(J) < uint32(l1) {
		goto i
	}
	r = J
j:
	if I == -1 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = t
	aA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aA + 1
	Fn898(m, b+12, 10)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn898(m, b+8, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn904(m, aE, h, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn895(m, b+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if L != 0 {
		goto l
	}
	w = f
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aJ != 0 {
		goto n
	}
	T = w
o:
	x = T
d:
	aK = Fn902(m, aH, x, b+12, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn895(m, b+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	U = 3
p:
	y = r + 1
	d = U
e:
	Fn895(m, b+8)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = Fn886(m, aP, i, b+12, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = Fn880(m, aS, aT, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn895(m, b+12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	W = Fn904(m, V, h, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn895(m, b+12)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = Fn911(m, W, aY, d+1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn895(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(d) < uint32(X) {
		goto q
	}
	Y = X
r:
	Z = a1 + Y
	if Z != 0 {
		goto s
	}
	ae = 1
t:
	if ae == 0 {
		goto e
	}
	if uint32(d) < uint32(y) {
		goto u
	}
	Fn895(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = Fn886(m, a4, a5, l0, r)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn895(m, b+12)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn895(m, b+8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn895(m, b+4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn895(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return ai ^ 1
g:
	Fn895(m, l0)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, uint32(l0))) = n
		ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = ao + 1
		goto b
	}
a:
	return 0
h:
	Fn895(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	as = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = as + 1
	goto b
i:
	r = l1
	goto j
k:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ay + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = az
	goto p
l:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = f
	v = aI
	N = L
v:
	if 214748364 < u {
		x = f
		goto d
	}
	O = u * 10
	P = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if P^2147483647 < O {
		x = f
		goto d
	}
	Q = 1
	R = O + P
	S = N - Q
	if S != 0 {
		u = R
		v = v + Q
		N = S
		goto v
	}
	w = R
	goto m
n:
	T = 0 - w
	goto o
q:
	Y = d
	goto r
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = a2
	A = Z
w:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aa == 0 {
		goto x
	}
	ac = 1
	ad = base.B2i32(A == ac) & base.B2i32(aa == ac)
y:
	ae = ad
	goto t
x:
	B = 1
	ab = A - B
	if ab != 0 {
		z = z + B
		A = ab
		goto w
	}
	ad = B
	goto y
u:
	af = d * 3
	if uint32(af) < uint32(y) {
		goto z
	}
	ag = y
A:
	d = ag
	goto e
z:
	ag = af
	goto A
}
func Fn910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bv, ai, aj, H, ak, al, I, l, J, am, K, an, L, c, e, N int32
	var ao, w, bw, ap, O, x, bx, y, z, aq, A, r, by, ar, P, as int32
	var at, n, b, d, au, av, aw, Q, bz, bA, B, bB, ax, R, C, bC int32
	var ay, az, aA, S, s, aB, T, U, aC, bD, bE, V, aD, aE, aF, aG int32
	var aH, f, g, bF, o, bG, aI, bH, bI, aJ, bJ, bK, aK, bL, bM, aL int32
	var bN, bO, aM, bP, bQ, aN, bR, bS, aO, bT, bU, aP, aQ, t, W, D int32
	var bV, aR, aS, aT, E, u, aU, X, Y, aV, bW, bX, Z, aW, aX, aY int32
	var aa, aZ, h, i, bY, p, bZ, a0, b0, b1, a1, b2, b3, a2, b4, b5 int32
	var a3, b6, b7, a4, b8, b9, a5, ca, cb, a6, cc, cd, a7, a8, a9, F int32
	var ab, G, ce, ba, bb, bc, ac, v, bd, ad, ae, be, cf, cg, af, bf int32
	var bg, bh, bi, bj, j, k, ch, q, ci, bk, cj, ck, bl, cl, cm, bm int32
	var cn, co, bn, cp, cq, bo, cr, cs, bp, ct, cu, bq, cv, cw, br, bs int32
	var ag, cx, bt, ah, cy, bu int32
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bv - 43 {
	case 0, 2:
		goto h
	default:
		ai = l1
	}
i:
	aj = ai - 1
	H = aj
	ak = aj
j:
	al = 1
	I = ak + al
	l = H + al
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if J == 48 {
		H = l
		ak = I
		goto j
	}
	if uint32((J-48)&255) <= 9 {
		goto k
	}
	L = J
	c = l
l:
	if base.B2i32(L&255 != 46)&base.B2i32(l2 != c) != 0 {
		goto c
	}
	if L&255 == 46 {
		goto m
	}
	if l4 != 0 {
		goto n
	}
o:
	as = 0
	at = 0
p:
	n = 0
	b = as
	d = at
a:
	if I != n+c {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cx + bt
	return bt
h:
	ai = l1 + 1
	goto i
k:
	am = l
r:
	K = am + 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32((an-48)&255) < 10 {
		am = K
		goto r
	}
	L = an
	c = K
	goto l
d:
	return bu
c:
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	cy = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cy + 1
	bu = 0
	goto d
m:
	e = c + 1
	if l2 != e {
		goto s
	}
	O = 0
	if l4 == O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	n = O
	b = e
	d = e
	goto a
b:
	z = y - 1
	aq = y + c
	if l5 != 0 {
		goto u
	}
	if uint32(z) <= uint32(l3) {
		goto v
	}
	A = l3 - z + y
	if l3 == 0 {
		goto w
	}
	if 2 <= A {
		goto x
	}
y:
	if 0 < A {
		goto z
	}
	P = A
A:
	n = P - 1
	b = P + c
	d = e
	goto a
B:
	x = w
C:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c-1+x))))
	if bx == 48 {
		goto D
	}
	y = x
	goto b
s:
	N = 0
E:
	ao = 1
	w = N + ao
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c+N+ao))))
	if uint32((bw-48)&255) < 10 {
		N = w
		goto E
	}
	if w+c != l2 {
		goto c
	}
	if l4 != 0 {
		goto F
	}
G:
	ap = 1
	if uint32(w) < 2 {
		y = ap
		goto b
	}
	goto B
F:
	*(*int32)(unsafe.Add(a, uint32(l4))) = w - 1
	goto G
t:
	n = O
	b = e
	d = e
	goto a
D:
	if base.B2i32(x < 3) == 0 {
		x = x - 1
		goto C
	}
	y = ap
	goto b
u:
	n = z
	b = aq
	d = e
	goto a
v:
	n = z
	b = aq
	d = e
	goto a
w:
	as = c + A
	at = e
	goto p
H:
	n = r
	b = c + (r + 1)
	d = e
	goto a
x:
	r = l3
I:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r+c))))
	if by != 48 {
		goto H
	}
	ar = 1
	if 2 < r+ar {
		r = r - ar
		goto I
	}
	goto y
z:
	P = 1
	goto A
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto o
q:
	au = 1
	av = c - I
	if l == c {
		goto J
	}
	aw = av
K:
	Q = Fn894(m, aw, n)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = base.B2i32(bA == 45)
	B = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if l == c {
		goto M
	}
	t = l + av
	if uint32(H+5) <= uint32(t) {
		goto N
	}
	E = B
	u = l
O:
	if uint32(t) <= uint32(u) {
		F = E
		goto e
	}
	aU = (t - u) & 7
	if aU == 0 {
		goto P
	}
	X = E
	Y = u
	aV = aU
Q:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bX = bW ^ 48
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bX)
	Z = 1
	aW = Y + Z
	aX = X + Z
	aY = aV - Z
	if aY != 0 {
		X = aX
		Y = aW
		aV = aY
		goto Q
	}
	aa = aX
	aZ = aW
R:
	if 4294967288 < uint32(u-t) {
		F = aa
		goto e
	}
	h = aa
	i = aZ
S:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	p = 48
	bZ = bY ^ p
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bZ)
	a0 = 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+a0))))
	b1 = b0 ^ p
	*(*uint8)(unsafe.Add(a, uint32(h+a0))) = uint8(b1)
	a1 = 2
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+a1))))
	b3 = b2 ^ p
	*(*uint8)(unsafe.Add(a, uint32(h+a1))) = uint8(b3)
	a2 = 3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+a2))))
	b5 = b4 ^ p
	*(*uint8)(unsafe.Add(a, uint32(h+a2))) = uint8(b5)
	a3 = 4
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+a3))))
	b7 = b6 ^ p
	*(*uint8)(unsafe.Add(a, uint32(h+a3))) = uint8(b7)
	a4 = 5
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+a4))))
	b9 = b8 ^ p
	*(*uint8)(unsafe.Add(a, uint32(h+a4))) = uint8(b9)
	a5 = 6
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(i+a5))))
	cb = ca ^ p
	*(*uint8)(unsafe.Add(a, uint32(h+a5))) = uint8(cb)
	a6 = 7
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(i+a6))))
	cd = cc ^ p
	*(*uint8)(unsafe.Add(a, uint32(h+a6))) = uint8(cd)
	a7 = 8
	a8 = h + a7
	a9 = i + a7
	if a9 != t {
		h = a8
		i = a9
		goto S
	}
	F = a8
e:
	if n == 0 {
		bu = au
		goto d
	}
	if uint32(d+4) <= uint32(b) {
		goto T
	}
	ac = F
	v = d
U:
	if uint32(b) <= uint32(v) {
		goto f
	}
	bd = (b - v) & 7
	if bd == 0 {
		goto V
	}
	ad = ac
	ae = v
	be = bd
W:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cg = cf ^ 48
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(cg)
	af = 1
	bf = ae + af
	bg = ad + af
	bh = be - af
	if bh != 0 {
		ad = bg
		ae = bf
		be = bh
		goto W
	}
	bi = bg
	bj = bf
X:
	if 4294967288 < uint32(v-b) {
		goto f
	}
	j = bi
	k = bj
Y:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	q = 48
	ci = ch ^ q
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ci)
	bk = 1
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(k+bk))))
	ck = cj ^ q
	*(*uint8)(unsafe.Add(a, uint32(j+bk))) = uint8(ck)
	bl = 2
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(k+bl))))
	cm = cl ^ q
	*(*uint8)(unsafe.Add(a, uint32(j+bl))) = uint8(cm)
	bm = 3
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(k+bm))))
	co = cn ^ q
	*(*uint8)(unsafe.Add(a, uint32(j+bm))) = uint8(co)
	bn = 4
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(k+bn))))
	cq = cp ^ q
	*(*uint8)(unsafe.Add(a, uint32(j+bn))) = uint8(cq)
	bo = 5
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(k+bo))))
	cs = cr ^ q
	*(*uint8)(unsafe.Add(a, uint32(j+bo))) = uint8(cs)
	bp = 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(k+bp))))
	cu = ct ^ q
	*(*uint8)(unsafe.Add(a, uint32(j+bp))) = uint8(cu)
	bq = 7
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(k+bq))))
	cw = cv ^ q
	*(*uint8)(unsafe.Add(a, uint32(j+bq))) = uint8(cw)
	br = 8
	bs = k + br
	if bs != b {
		j = j + br
		k = bs
		goto Y
	}
f:
	return 1
J:
	aw = au
	goto K
L:
	return 0
M:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bB)
	ax = B + 1
	if uint32(d+4) <= uint32(b) {
		goto Z
	}
	S = ax
	s = d
aa:
	if uint32(b) <= uint32(s) {
		goto g
	}
	aB = (b - s) & 7
	if aB == 0 {
		goto ab
	}
	T = S
	U = s
	aC = aB
ac:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bE = bD ^ 48
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bE)
	V = 1
	aD = U + V
	aE = T + V
	aF = aC - V
	if aF != 0 {
		T = aE
		U = aD
		aC = aF
		goto ac
	}
	aG = aE
	aH = aD
ad:
	if 4294967288 < uint32(s-b) {
		goto g
	}
	f = aG
	g = aH
ae:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	o = 48
	bG = bF ^ o
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bG)
	aI = 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(g+aI))))
	bI = bH ^ o
	*(*uint8)(unsafe.Add(a, uint32(f+aI))) = uint8(bI)
	aJ = 2
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+aJ))))
	bK = bJ ^ o
	*(*uint8)(unsafe.Add(a, uint32(f+aJ))) = uint8(bK)
	aK = 3
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(g+aK))))
	bM = bL ^ o
	*(*uint8)(unsafe.Add(a, uint32(f+aK))) = uint8(bM)
	aL = 4
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(g+aL))))
	bO = bN ^ o
	*(*uint8)(unsafe.Add(a, uint32(f+aL))) = uint8(bO)
	aM = 5
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(g+aM))))
	bQ = bP ^ o
	*(*uint8)(unsafe.Add(a, uint32(f+aM))) = uint8(bQ)
	aN = 6
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g+aN))))
	bS = bR ^ o
	*(*uint8)(unsafe.Add(a, uint32(f+aN))) = uint8(bS)
	aO = 7
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g+aO))))
	bU = bT ^ o
	*(*uint8)(unsafe.Add(a, uint32(f+aO))) = uint8(bU)
	aP = 8
	aQ = g + aP
	if aQ != b {
		f = f + aP
		g = aQ
		goto ae
	}
g:
	return 1
Z:
	R = ax
	C = d
af:
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bC ^ 808464432
	ay = 4
	az = C + ay
	aA = R + ay
	if uint32(C+8) <= uint32(b) {
		R = aA
		C = az
		goto af
	}
	S = aA
	s = az
	goto aa
ab:
	aG = S
	aH = s
	goto ad
N:
	W = B
	D = l
ag:
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bV ^ 808464432
	aR = 4
	aS = D + aR
	aT = W + aR
	if uint32(D+8) <= uint32(t) {
		W = aT
		D = aS
		goto ag
	}
	E = aT
	u = aS
	goto O
P:
	aa = E
	aZ = u
	goto R
T:
	ab = F
	G = d
ah:
	ce = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce ^ 808464432
	ba = 4
	bb = G + ba
	bc = ab + ba
	if uint32(G+8) <= uint32(b) {
		ab = bc
		G = bb
		goto ah
	}
	ac = bc
	v = bb
	goto U
V:
	bi = ac
	bj = v
	goto X
}
func Fn1150(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, W, b, X, Y, Z, f, n, v, aa, ab, ac, j, w, k, ad int32
	var x, g, y, ae, af, ag, z, ah, A, B, ai, c, aj, ak, o, al int32
	var C, am, an, ao, p, D, E, F, G, ap, aq, ar, h, as, q, at int32
	var au, av, r, H, s, t, I, aw, J, l, K, ax, ay, L, az, aA int32
	var aB, aC, N, O, P, Q, aD, aE, aF, u, R, aG, aH, S, d, e int32
	var aI, aJ, aK, aL, aM, aN, aO, T, U, V, aP, aQ, aR int32
	i = 0
	W = m.G0
	b = W - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 44
	Y = Fn9565(m, X, 9053377, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = f - 16
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if v == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	if j == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if w == 0 {
		goto e
	}
	k = w
k:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ad == 1 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if x != 0 {
		k = x
		goto k
	}
e:
	g = 0
m:
	if g == 0 {
		goto n
	}
o:
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = Fn1554(m, af, ag, b+36, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if z != 0 {
		goto p
	}
	B = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+36))
	c = Fn12493(m, j, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if c == 0 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o == 0 {
		d = B
		e = c
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if al == 0 {
		d = B
		e = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if C == 0 {
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C)+24)))
	if am != 2 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p == 0 {
		goto r
	}
	D = Fn28022(m, p)
	a = m.M
	E = 0
	if E < D {
		goto s
	}
	F = E
t:
	G = F
u:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aq = Fn1350(m, ao+8, p, G, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aq
	d = 0
	e = c
b:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[aJ].(func(*base.Module, int32))(m, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[aM].(func(*base.Module, int32))(m, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if d != 0 {
		goto v
	}
	Fn1511(m, e, l1, n)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
a:
	return
j:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	Fn11878(m, 0, 9036108, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
w:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(A)+24)))
	if aH&65535 != 2 {
		goto x
	}
	S = z
y:
	d = S
	e = i
	goto b
g:
	R = 0
	Fn8929(m, R, 2, 8469149, R)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
l:
	g = k
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if y == 0 {
		goto g
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if ae != 2 {
		goto g
	}
	goto o
p:
	A = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if A != 0 {
		goto w
	}
	d = 14
	e = i
	goto b
q:
	Fn1206(m, 11, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
f:
	h = Fn12547(m, g, o+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	at = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if at == 5 {
		goto z
	}
A:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = 8709409
	if r == H {
		goto B
	}
	if r == 0 {
		goto C
	}
	s = r
	t = H
D:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if I != aw {
		goto E
	}
	J = 1
	if I != 0 {
		s = s + J
		t = t + J
		goto D
	}
	l = 1
d:
	if l == 0 {
		goto F
	}
G:
	if h != 0 {
		goto H
	}
	K = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	L = Fn12471(m, K, ax+16, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn370(m, j, L)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L
	d = K
	e = c
	goto b
r:
	G = 0
	goto u
s:
	F = D
	goto t
F:
	if h == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aB == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	d = 0
	e = c
	goto b
z:
	au = *(*int32)(unsafe.Add(a, uint32(q)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q+20))))
	if au^1852599672|(av^115) == 0 {
		goto G
	}
	goto A
B:
	l = 1
	goto d
C:
	l = 0
	goto d
E:
	l = 0
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	d = 0
	e = c
	goto b
h:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = aC + 16
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if O != 0 {
		goto I
	}
	P = 8472840
J:
	Q = Fn12471(m, g, N, P)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if Q == 0 {
		goto K
	}
	u = Q
L:
	if u != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	d = 14
	e = c
	goto b
I:
	P = O
	goto J
K:
	aE = Fn1556(m, g, N)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	u = aE
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	d = 0
	e = c
	goto b
x:
	S = 14
	goto y
v:
	Fn12481(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if T != 0 {
		goto N
	}
i:
	V = 9909848
O:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(V)+9)))
	Fn1206(m, d, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
N:
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if U != 0 {
		V = U
		goto O
	}
	goto i
	goto i
}
func Fn2315(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, K, b, L, N, O, P, c, Q, R, S, T, U, s, V, W int32
	var X, Y, Z, i, t, j, u, aa, v, w, x, ab, ac, d, ad, ae int32
	var af, y, z, A, ag, e, ah, g, p, k, ai, aj, ak, al, am, an int32
	var ao, ap, f, B, C, q, h, aq, l, ar, D, as, at, E, au, av int32
	var F, aw, ax, r, G, H, n, ay, az, I, J, aA, aB int32
	_ = Y
	o = 0
	K = m.G0
	b = K - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	N = Fn9565(m, L, 8745486, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = Fn11259(m, 25538200, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if S&1 == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if T&1 == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s != 0 {
		goto h
	}
i:
	Fn9538(m, 3, 8899447, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
f:
	Fn9538(m, 1, 8697465, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
c:
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = Fn9574(m, l1, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+40))
	j = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if j != 0 {
		goto j
	}
	ab = Fn9498(m, 1, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = ab
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[ae].(func(*base.Module, int32, int32))(m, d, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i-12))) = d
	*(*int32)(unsafe.Add(a, uint32(i-16))) = c
	y = i - 4
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(i-8))) = A
	if A&1 == z {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e = Fn9490(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if g != 0 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if uint32(g) < uint32(k) {
		goto n
	}
	if k == 0 {
		f = g
		goto d
	}
	base.MemoryCopy(m, e, p+16, k)
	f = g
d:
	if f == 0 {
		goto e
	}
	B = f & 3
	C = 0
	if 4 <= uint32(f) {
		goto o
	}
	G = C
p:
	H = B
	n = G + e
q:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	az = ay ^ 54
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(az)
	I = 1
	J = H - I
	if J != 0 {
		H = J
		n = n + I
		goto q
	}
e:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[aA].(func(*base.Module, int32, int32, int32))(m, d, e, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	goto b
g:
	Fn9538(m, 1, 8899488, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
h:
	V = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if V != 0 {
		goto c
	}
	goto i
j:
	u = Fn9498(m, 1, j+t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = 1
	w = j - u&(j-v)
	x = u + w
	*(*uint8)(unsafe.Add(a, uint32(x-v))) = uint8(w)
	d = x
	goto k
l:
	base.MemoryFill(m, e, int32(0), g)
	goto m
n:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[ai].(func(*base.Module, int32, int32, int32))(m, d, p+16, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.T0[ak].(func(*base.Module, int32, int32))(m, e, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[an].(func(*base.Module, int32, int32))(m, d, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f = ap
	goto d
o:
	q = C
r:
	h = q + e
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = 54
	ar = aq ^ l
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ar)
	D = h + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	at = as ^ l
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(at)
	E = h + 2
	au = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	av = au ^ l
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(av)
	F = h + 3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ax = aw ^ l
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ax)
	r = q + 4
	if f&-4 != r {
		q = r
		goto r
	}
	if B == 0 {
		goto e
	}
	G = r
	goto p
}
func Fn2341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, b, aF, aG, aH, ab, aI, ac, d, ad, ae, n, e, o, f, p int32
	var aJ, aK, q, af, ag, ah, j, k, aL, aM, aN, ai, aj, aO, r, ak int32
	var aP, al, am, g, h, an, ao, s, aQ, t, aR, u, aS, v, ap, w int32
	var aT, aq, l, aU, x, aV, y, aW, z, ar, A, aX, B, aY, C, aZ int32
	var D, E, F, a0, a1, a2, as, G, a3, H, a4, I, a5, J, at, a6 int32
	var a7, au, av, a8, a9, aw, c, ba, bb, bc, bd, ax, be, bf, K, bg int32
	var L, bh, N, bi, O, ay, P, bj, Q, bk, R, bl, S, az, bm, bn int32
	var T, bo, U, bp, V, bq, W, aA, X, br, Y, bs, Z, bt, aa, aB int32
	var bu, i, bv, bw, bx, by, bz, aC, aD int32
	aE = m.G0
	b = aE - 48
	m.G0 = b
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aF&1 == 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	if aH != 0 {
		goto q
	}
	ab = 0
r:
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
	if aI != 0 {
		goto s
	}
	ac = 0
t:
	if (aG|ab|ac)&8 != 0 {
		aD = -1
		goto u
	}
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	if d == 0 {
		goto f
	}
	ad = 9213811
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ae != 0 {
		goto v
	}
	ah = ad
w:
	j = ah
	k = 0
d:
	aL = Fn27873(m, k)
	a = m.M
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aN = Fn27873(m, aM)
	a = m.M
	if aL-aN != 0 {
		goto f
	}
	ai = 59
	aj = Fn28014(m, d, ai)
	a = m.M
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if aO == ai {
		goto x
	}
	r = 0
y:
	if r != 0 {
		goto z
	}
	ak = 0
A:
	g = d
	h = ak
B:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if an&9 != 1 {
		goto C
	}
	ao = 0
D:
	if ao != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if s != 0 {
		goto E
	}
F:
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	if t != 0 {
		goto G
	}
H:
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	if u != 0 {
		goto I
	}
J:
	v = 9165880
g:
	ap = v
K:
	w = Fn28030(m, ap, 9216729)
	a = m.M
	if w != 0 {
		goto L
	}
	if h == 0 {
		goto M
	}
	as = h
N:
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	if G != 0 {
		goto O
	}
P:
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	if H != 0 {
		goto Q
	}
R:
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	if I != 0 {
		goto S
	}
T:
	J = 9165880
h:
	at = J
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	a6 = Fn11852(m, b+44, 0, 8560061, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	au = a6
V:
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if av == 0 {
		goto a
	}
	a8 = Fn9100(m, av, au, 0, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if a8 != 0 {
		goto a
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(aw)
	c = *(*int32)(unsafe.Add(a, _consts[6]))
	if c == aw {
		goto a
	}
	switch int32(3) {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	default:
	}
a:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ax == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = be | 1
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	if K != 0 {
		goto ab
	}
ac:
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	if L != 0 {
		goto ad
	}
ae:
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	if N != 0 {
		goto af
	}
ag:
	O = 9165880
i:
	ay = O
ah:
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	if P != 0 {
		goto ai
	}
aj:
	Q = *(*int32)(unsafe.Add(a, _consts[13]))
	if Q != 0 {
		goto ak
	}
al:
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	if R != 0 {
		goto am
	}
an:
	S = 9165880
j:
	az = S
ao:
	bm = Fn2342(m, bf, ax, b+40, ay, az)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	if T != 0 {
		goto ap
	}
aq:
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	if U != 0 {
		goto ar
	}
as:
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	if V != 0 {
		goto at
	}
au:
	W = 9165880
k:
	aA = W
av:
	X = *(*int32)(unsafe.Add(a, _consts[12]))
	if X != 0 {
		goto aw
	}
ax:
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	if Y != 0 {
		goto ay
	}
az:
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	if Z != 0 {
		goto aA
	}
aB:
	aa = 9165880
l:
	aB = aa
aC:
	Fn2345(m, bm, aA, aB)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i != 0 {
		goto aD
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aC
e:
	aD = 0
u:
	m.G0 = b + 48
	return aD
q:
	ab = 16
	goto r
s:
	ac = 32
	goto t
f:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if aP == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[14]))
	if al != 0 {
		goto aE
	}
	am = 8709551
aF:
	g = am
	h = 0
	goto B
v:
	n = d + 1
	e = ad
	o = 4
	f = ae
aG:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if p == 0 {
		j = e
		k = f
		goto d
	}
	if o == 0 {
		j = e
		k = f
		goto d
	}
	if f != p {
		goto aH
	}
aI:
	q = 1
	af = e + q
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ag != 0 {
		n = n + q
		e = af
		o = o - q
		f = ag
		goto aG
	}
	ah = af
	goto w
aH:
	aJ = Fn27873(m, f)
	a = m.M
	aK = Fn27873(m, p)
	a = m.M
	if aJ != aK {
		j = e
		k = f
		goto d
	}
	goto aI
x:
	r = aj
	goto y
z:
	ak = r - d
	goto A
aE:
	am = al
	goto aF
C:
	ao = an & 2
	goto D
E:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aQ != 0 {
		ap = s
		goto K
	}
	goto F
G:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aR != 0 {
		v = t
		goto g
	}
	goto H
I:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aS != 0 {
		v = u
		goto g
	}
	goto J
L:
	if h == 0 {
		goto aJ
	}
	aq = h
aK:
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	if l == 0 {
		goto m
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aU == 0 {
		goto m
	}
	E = l
	F = w - l
n:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	a0 = Fn11852(m, b+44, 0, 8557764, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	au = a0
	goto V
aJ:
	aT = Fn28022(m, g)
	a = m.M
	aq = aT
	goto aK
m:
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	if x != 0 {
		goto aL
	}
aM:
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	if y != 0 {
		goto aN
	}
aO:
	z = 9165880
o:
	ar = w - z
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	if A != 0 {
		goto aP
	}
aQ:
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	if B != 0 {
		goto aR
	}
aS:
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	if C != 0 {
		goto aT
	}
aU:
	D = 9165880
p:
	E = D
	F = ar
	goto n
aL:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aV != 0 {
		z = x
		goto o
	}
	goto aM
aN:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aW != 0 {
		z = y
		goto o
	}
	goto aO
aP:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aX != 0 {
		E = A
		F = ar
		goto n
	}
	goto aQ
aR:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aY != 0 {
		D = B
		goto p
	}
	goto aS
aT:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aZ != 0 {
		D = C
		goto p
	}
	goto aU
b:
	return 0
M:
	a2 = Fn28022(m, g)
	a = m.M
	as = a2
	goto N
O:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a3 != 0 {
		at = G
		goto U
	}
	goto P
Q:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a4 != 0 {
		J = H
		goto h
	}
	goto R
S:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a5 != 0 {
		J = I
		goto h
	}
	goto T
c:
	goto a
aa:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bd | 8192
	goto c
Z:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bc & -81
	goto c
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, 0)) = bb
	goto c
X:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, 0)) = ba
	goto c
W:
	*(*int32)(unsafe.Add(a, 0)) = c + 32
	goto c
ab:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bg != 0 {
		ay = K
		goto ah
	}
	goto ac
ad:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bh != 0 {
		O = L
		goto i
	}
	goto ae
af:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bi != 0 {
		O = N
		goto i
	}
	goto ag
ai:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bj != 0 {
		az = P
		goto ao
	}
	goto aj
ak:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bk != 0 {
		S = Q
		goto j
	}
	goto al
am:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bl != 0 {
		S = R
		goto j
	}
	goto an
ap:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bo != 0 {
		aA = T
		goto av
	}
	goto aq
ar:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bp != 0 {
		W = U
		goto k
	}
	goto as
at:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bq != 0 {
		W = V
		goto k
	}
	goto au
aw:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if br != 0 {
		aB = X
		goto aC
	}
	goto ax
ay:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bs != 0 {
		aa = Y
		goto l
	}
	goto az
aA:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bt != 0 {
		aa = Z
		goto l
	}
	goto aB
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = Fn9500(m, i+16, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bw
	by = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = by
	Fn9443(m, i)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn2564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, c, ab, ac, A, i, j, ad, B, ae, C, o, g, af, D, ag int32
	var u, v, E, F, G, p, H, q, I, w, J, ah, ai, aj, K, ak int32
	var L, al, r, h, am, N, an, x, y, O, P, Q, s, R, t, S int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, T, b, k, aA int32
	var l, U, V, aB, aC, aD, aE, aF, aG, W, e, aH, n, aI, aJ, aK int32
	var X, aL, aM, aN, aO, aP, aQ, aR, aS, aT, Y, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, Z, z, a2, d, a3, a4, f int32
	_, _ = aV, a3
	aa = m.G0
	c = aa - 80
	m.G0 = c
	if l0|l1 == 0 {
		goto k
	}
	C = 0
	if l0 == C {
		b = l1
		k = C
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	if o != g {
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if w == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+48))
	K = m.T0[aj].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if K != 0 {
		f = K
		goto c
	}
	L = 0
	Fn2565(m, 8818543, L)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = L
c:
	m.G0 = c + 80
	return f
b:
	a3 = Fn26714(m, c+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	f = d
	goto c
d:
	Fn9443(m, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = z
	goto b
o:
	if k == 0 {
		d = e
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if a0&64 != 0 {
		d = e
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		d = e
		goto b
	}
	z = e
	goto d
i:
	f = 0
	goto c
h:
	aA = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 24309316
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	U = 16
	V = b + U
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aC = Fn2395(m, c+U, V, aB, c+12)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == -1 {
		goto p
	}
	e = Fn24764(m, c+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if e == 0 {
		goto q
	}
	aL = Fn24758(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, e, aL)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto o
	}
	Fn2565(m, 9298388, V)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aS&64 != 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = aT - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto e
	}
	Fn9443(m, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
e:
	aV = Fn26714(m, c+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	m.T0[aY].(func(*base.Module, int32))(m, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto i
j:
	b = T
	k = 1
	goto h
k:
	ab = Fn122(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(ab)))
	i = Fn28022(m, A)
	a = m.M
	j = Fn9490(m, i&-8+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	B = j + 16
	if i != 0 {
		goto r
	}
s:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(i+B))) = uint8(ae)
	T = j
	goto j
a:
	return 0
r:
	base.MemoryCopy(m, B, A, i)
	goto s
t:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	if r != h {
		goto u
	}
v:
	ao = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	ap = Fn2444(m, ao, l0-24, 0, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = ap
	goto c
l:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if af&1 != 0 {
		goto w
	}
	G = o
x:
	p = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(p == g)
	if p == g {
		q = H
		goto f
	}
	if p != 0 {
		G = p
		goto x
	}
	q = H
f:
	I = q
y:
	if I == 0 {
		goto t
	}
	goto m
w:
	D = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if D == 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+288))
	u = ag
	v = D - 1
A:
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	F = base.B2i32(E == g)
	if E == g {
		q = F
		goto f
	}
	if v != 0 {
		u = u + 4
		v = v - 1
		goto A
	}
	q = F
	goto f
z:
	I = 0
	goto y
n:
	J = 0
	Fn2565(m, 8906499, J)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = J
	goto c
B:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+16, 6)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = az
	goto j
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if am&1 != 0 {
		goto D
	}
	Q = r
E:
	s = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.B2i32(s == h)
	if s == h {
		t = R
		goto g
	}
	if s != 0 {
		Q = s
		goto E
	}
	t = R
g:
	S = t
F:
	if S == 0 {
		goto B
	}
	goto v
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if N == 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)+288))
	x = an
	y = N - 1
H:
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	P = base.B2i32(O == h)
	if O == h {
		t = P
		goto g
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto H
	}
	t = P
	goto g
G:
	S = 0
	goto F
C:
	av = *(*int32)(unsafe.Add(a, _consts[17]))
	if av != 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 16
	Fn9537(m, l3, 8756383, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	f = 0
	goto c
p:
	Fn2565(m, 8758309, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if k == 0 {
		d = l
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aF&64 != 0 {
		d = l
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	W = aG - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W == 0 {
		z = l
		goto d
	}
	d = l
	goto b
q:
	n = 0
	Fn2565(m, 8817895, n)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if k == 0 {
		d = n
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aJ&64 != 0 {
		d = n
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	X = aK - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X == 0 {
		z = n
		goto d
	}
	d = n
	goto b
}
func Fn2689(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, q, b, r, s, e, t, u, v, w, x, y, z, A, B, f int32
	var C, g, h, D, E, F, i, G, H, j, I, k, J, K, L, N int32
	var l, O, P, n, Q, d, o, R, S, T, U, p, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
	_, _ = w, R
	c = 0
	q = m.G0
	b = q - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 252
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 236
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 240
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 228
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 232
	if s == 8 {
		goto g
	}
	e = c
h:
	t = Fn9566(m, r, e, 9001052, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if 157 <= uint32(v) {
		goto i
	}
	f = b + 144
	base.MemoryFill(m, f, int32(0), int32(80))
	Fn2685(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if h == 0 {
		goto d
	}
	Fn2368(m, b+248, b+244, g, h, b+144|4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if E <= 0 {
		goto e
	}
	Fn2381(m, 1, 9174471)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 256
	return
g:
	e = l0 + 16
	goto h
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 156
	w = Fn11852(m, b+144, 0, 8518154, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn2381(m, 1, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if G != 0 {
		goto j
	}
	j = Fn2387(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = j
	k = j
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+248))
	K = *(*int32)(unsafe.Add(a, uint32(b)+244))
	L = Fn25037(m, J, K, k, b+72, b+144|4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	l = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if l == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if O == 0 {
		goto f
	}
	Fn9443(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if 0 < n {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn2688(m, b+144, ae, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2686(m, b+144)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
d:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i
	goto e
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+232))
	k = H
	goto k
l:
	if n == 65799 {
		goto m
	}
	Fn2384(m, 0, 8925060)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
n:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn23998(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn2386(m, b+60, b+72)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if d != 0 {
		goto o
	}
	o = 8589732
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	R = Fn11852(m, b+68, 0, 9234166, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	p = U - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, _consts[18])) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn2384(m, 0, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9443(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto n
o:
	o = d + 16
	goto p
}
func Fn3070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, R, d, S, p, T, U, V, A, W, q, X, Y, i, B, Z int32
	var aa, r, ab, s, ac, ad, ae, af, ag, C, ah, ai, aj, t, u, ak int32
	var D, j, E, F, al, G, e, H, I, g, k, J, K, v, L, N int32
	var l, h, O, w, am, an, x, ao, ap, aq, P, ar, as, Q, at, au int32
	var av, c, f, y, aw, ax, ay, n, az, aA, aB, b int32
	var z float64
	o = 0
	R = m.G0
	d = R - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	if uint32(l3) <= uint32(l2) {
		goto k
	}
	t = l2 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	u = 12
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ak != 45 {
		b = u
		goto a
	}
	if uint32(t) < uint32(l3) {
		goto l
	}
	Fn3072(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	x = Fn3071(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if x == 0 {
		goto m
	}
	P = 1
	ar = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if ar != 10 {
		c = x
		f = P
		goto c
	}
	Fn3072(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	Q = Fn3071(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if Q != 0 {
		c = Q
		f = P
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+52))
	b = av
a:
	m.G0 = d + 16
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	b = o
	goto a
n:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	b = aB
	goto a
e:
	Fn3072(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	b = 0
	goto a
c:
	y = 12
	aw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aw != 14 {
		b = y
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ax != 0 {
		b = y
		goto a
	}
	if f != 0 {
		goto o
	}
g:
	z = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_gt(z, float64(2.147483647e+09)) != 0 {
		n = 2147483647
		goto h
	}
	if base.F64_lt(z, float64(-2.147483648e+09)) != 0 {
		n = -2147483647
		goto h
	}
	n = base.I32_trunc_sat_f64_s(z)
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	if f != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0 - n
	goto e
k:
	Fn3072(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	p = Fn3071(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if p == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+56))
	if A == 10 {
		goto q
	}
	i = p
	B = A
r:
	switch B - 12 {
	case 0:
		goto s
	default:
		goto d
	case 2:
		goto t
	}
b:
	return 0
p:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+52))
	b = V
	goto a
s:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	switch aa - 43 {
	case 0:
		goto u
	default:
		goto d
	case 2:
		r = 1
		goto i
	}
t:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	if Z != 0 {
		c = i
		f = 0
		goto c
	}
	goto d
q:
	Fn3072(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	q = Fn3071(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if q == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)+56))
	i = q
	B = Y
	goto r
i:
	Fn3072(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	s = Fn3071(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if s == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if af != 10 {
		c = s
		f = r
		goto c
	}
	Fn3072(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	C = Fn3071(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if C != 0 {
		c = C
		f = r
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	b = aj
	goto a
u:
	r = 2
	goto i
v:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	b = ae
	goto a
l:
	D = d + 12
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	E = j + (l3 - t)
	F = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch al - 43 {
	case 0:
		G = o
		goto j
	default:
		e = j
		H = o
	case 2:
		goto w
	}
x:
	if uint32(E) <= uint32(e) {
		l = e
		h = F
		goto f
	}
	I = E - e
	g = e
	k = F
	J = I
y:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((K-58)&255) < 246 {
		l = g
		h = k
		goto f
	}
	v = k*10 + K - 48
	if v < 0 {
		goto z
	}
	L = 1
	N = J - L
	if N != 0 {
		g = g + L
		k = v
		J = N
		goto y
	}
	l = e + I
	h = v
f:
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	O = 0
	if H != 0 {
		goto A
	}
	w = h
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = O - w
	if w < 0 {
		b = u
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(l3) <= uint32(am) {
		goto e
	}
	b = u
	goto a
j:
	e = j + 1
	H = G
	goto x
w:
	G = 1
	goto j
z:
	l = g - 1
	h = k
	goto f
A:
	w = O - h
	goto B
m:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	b = aq
	goto a
o:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if ay != 0 {
		b = y
		goto a
	}
	goto g
	goto g
}
func Fn3084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, ab, e, q, f, B, r, C, g, ac, D, E, ad, F, G int32
	var H, ae, I, af, J, h, s, i, K, t, L, j, ag, N, O, ah int32
	var P, Q, ai, k, u, R, v, w, x, l, d, S, y, T, n, aj int32
	var U, V, ak, W, o, X, z, Y, p, al, Z, aa, am, A, an int32
	c = l2
	b = l2
d:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch ab - 9 {
	case 0, 1, 23:
		u = c
		R = b
		goto c
	default:
		w = c
		x = b
	case 3:
		goto e
	case 4:
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 10
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = x - w
	if 0 < d {
		goto h
	}
	o = l
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(X) <= uint32(o) {
		goto j
	}
	aa = o
k:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(am)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = A
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = an - A
	return x
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	return 0
c:
	v = R + 1
	if uint32(v) < uint32(l3) {
		c = u
		b = v
		goto d
	}
	w = u
	x = v
	goto g
b:
	u = k + 1
	R = k
	goto c
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = b - c
	if 0 <= s {
		goto p
	}
	Q = h
q:
	ai = 10
	*(*uint8)(unsafe.Add(a, uint32(Q-1))) = uint8(ai)
	k = b
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = b - c
	if 0 <= q {
		goto r
	}
	G = e
s:
	H = 1
	ae = 10
	*(*uint8)(unsafe.Add(a, uint32(G-H))) = uint8(ae)
	I = b + H
	if uint32(l3) <= uint32(I) {
		k = b
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if af == 10 {
		goto t
	}
	J = b
u:
	k = J
	goto b
r:
	f = q + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(B-e) <= uint32(f) {
		goto v
	}
	E = e
w:
	if f != 0 {
		goto x
	}
y:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	F = ad + f
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	G = F
	goto s
v:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = q + (B - r) + 1025
	g = Fn3535(m, r, C)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if g == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g + C
	D = g + (e - r)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = D
	E = D
	goto w
a:
	return 0
x:
	base.MemoryCopy(m, E, c, f)
	goto y
t:
	J = I
	goto u
p:
	i = s + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(K-h) <= uint32(i) {
		goto z
	}
	O = h
A:
	if i != 0 {
		goto B
	}
C:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = ah + i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	Q = P
	goto q
z:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = s + (K - t) + 1025
	j = Fn3535(m, t, L)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if j == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j + L
	N = j + (h - t)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	O = N
	goto A
B:
	base.MemoryCopy(m, O, c, i)
	goto C
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(S-l) <= uint32(d) {
		goto D
	}
	V = l
E:
	if d != 0 {
		goto F
	}
G:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	W = ak + d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = W
	o = W
	goto i
D:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	T = d + (S - y) + 1024
	n = Fn3535(m, y, T)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n + T
	U = n + (l - y)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = U
	V = U
	goto E
F:
	base.MemoryCopy(m, V, w, d)
	goto G
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = X - z + 1024
	p = Fn3535(m, z, Y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if p == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p + Y
	Z = p + (o - z)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Z
	aa = Z
	goto k
}
func Fn3321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, g, D, t, j, f, b, E, u, l, n, d, v, w, x, y int32
	var z, c, o, A, B, k, h, F, p, q, i, G, r, C, e int32
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	if uint32(l0) < uint32(l1) {
		goto f
	}
	j = l0
g:
	if j == l1 {
		e = j
		goto a
	}
	f = j
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if uint32(f) < uint32(l1) {
		goto i
	}
	l = f
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	n = l
k:
	if uint32(l1) <= uint32(n) {
		goto l
	}
	d = n
m:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	w = v - 9
	if 23 < uint32(w) {
		goto b
	}
	if int32(1)<<(uint(w)%32)&8388635 == 0 {
		goto b
	}
	x = d + 1
	if x != l1 {
		d = x
		goto m
	}
	return l1
a:
	return e
f:
	g = l0
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch D - 9 {
	case 0, 1, 3, 4, 23, 38:
		goto o
	default:
		f = g
		goto h
	case 53:
		goto p
	}
q:
	j = l1
	goto g
o:
	t = g + 1
	if t != l1 {
		g = t
		goto n
	}
	goto q
p:
	return g + 1
c:
	z = y + 1
	if uint32(l1) <= uint32(z) {
		goto r
	}
	c = z
s:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = o - 9
	if 23 < uint32(A) {
		goto d
	}
	if int32(1)<<(uint(A)%32)&8388635 == 0 {
		goto d
	}
	B = c + 1
	if B != l1 {
		c = B
		goto s
	}
	return l1
i:
	b = f
t:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch E - 9 {
	case 0, 1, 3, 4, 23:
		goto u
	default:
	case 38, 53:
		goto v
	case 52:
		goto w
	}
x:
	u = b + 1
	if u != l1 {
		b = u
		goto t
	}
	l = l1
	goto j
w:
	if f == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	y = b
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return b
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	n = b + 1
	goto k
l:
	return l1
b:
	if d == l1 {
		e = d
		goto a
	}
	if v != 61 {
		e = d
		goto a
	}
	y = d
	goto c
r:
	return l1
d:
	if c == l1 {
		e = c
		goto a
	}
	switch o - 34 {
	case 0, 5:
		goto y
	default:
	case 28:
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	q = c + 1
	if uint32(l1) <= uint32(q) {
		C = q
		goto z
	}
	i = q
A:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch G - 9 {
	case 0, 1, 3, 4, 23, 53:
		goto e
	default:
	}
	r = i + 1
	if uint32(r) < uint32(l1) {
		i = r
		goto A
	}
	C = r
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	e = C
	goto a
y:
	k = c + 1
	if k == l1 {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	h = k
B:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if o == F {
		goto C
	}
	p = h + 1
	if uint32(p) < uint32(l1) {
		h = p
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	return p
C:
	*(*int32)(unsafe.Add(a, uint32(l5))) = h
	return h + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = i
	return i
	goto e
}
func Fn3598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, s, aa, ab, t, l, u, ac, J, d, e, K, v, w, L int32
	var N, ad, O, P, Q, n, x, y, z, ae, R, A, p, h, i, B int32
	var af, b, S, T, ag, C, ah, f, g, U, D, ai, aj, V, ak, W int32
	var X, Y, o, E, F, G, al, Z, H, q, j, k, I, am int32
	c = l1
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(r-9) < 5 {
		goto f
	}
	s = base.I32_extend8_s(r)
	switch r {
	case 0:
		goto l
	default:
	case 32:
		goto f
	case 34, 39:
		goto m
	}
	b = 0
	S = s
n:
	switch S & 255 {
	case 0, 9, 10, 11, 12, 13, 32:
		goto o
	default:
	}
	T = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c+b+T))))
	b = b + T
	S = ag
	goto n
m:
	t = c + 1
	l = Fn28022(m, t)
	a = m.M
	u = Fn9490(m, l+2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if l == 0 {
		B = u
		goto g
	}
	J = s & 255
	d = 0
	e = u
p:
	K = d + t
	v = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if v == J {
		B = e
		goto g
	}
	if v != 92 {
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	if w != 92 {
		goto q
	}
r:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(w)
	h = d + 2
	i = e + 1
a:
	if uint32(h) < uint32(l) {
		d = h
		e = i
		goto p
	}
	B = i
g:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(af)
	return u
l:
	aa = Fn9499(m, 9357320)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	return aa
f:
	c = c + 1
	goto k
c:
	return 0
h:
	if l0 != 0 {
		goto s
	}
t:
	n = 1
d:
	if n == 0 {
		h = d
		i = e
		goto a
	}
	if uint32(l) <= uint32(d) {
		h = d
		i = e
		goto a
	}
	x = d
	y = n - 1
	z = e
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(x+t))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ae)
	R = 1
	A = z + R
	p = x + R
	if y == 0 {
		h = p
		i = A
		goto a
	}
	if uint32(p) < uint32(l) {
		x = p
		y = y - 1
		z = A
		goto u
	}
	h = p
	i = A
	goto a
q:
	L = 0
	if base.B2i32(w == J)&base.B2i32(s != L) == L {
		goto h
	}
	goto r
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N != 0 {
		goto v
	}
	O = 2
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P&O != 0 {
		n = O
		goto d
	}
	Q = 4
	if P&Q != 0 {
		n = Q
		goto d
	}
	goto t
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(N+v))))
	n = ad
	goto d
o:
	C = Fn9490(m, b+2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if b == 0 {
		I = C
		goto i
	}
	f = 0
	g = C
w:
	U = c + f
	D = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if D != 92 {
		goto x
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(U+1))))
	if ai != 92 {
		goto j
	}
	aj = 92
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aj)
	j = f + 2
	k = g + 1
b:
	if uint32(j) < uint32(b) {
		f = j
		g = k
		goto w
	}
	I = k
i:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(am)
	return C
j:
	if l0 != 0 {
		goto y
	}
z:
	o = 1
e:
	if uint32(b) <= uint32(f) {
		j = f
		k = g
		goto b
	}
	if o == 0 {
		j = f
		k = g
		goto b
	}
	E = f
	F = o - 1
	G = g
A:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+E))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(al)
	Z = 1
	H = G + Z
	q = E + Z
	if F == 0 {
		j = q
		k = H
		goto b
	}
	if uint32(q) < uint32(b) {
		E = q
		F = F - 1
		G = H
		goto A
	}
	j = q
	k = H
	goto b
x:
	if D == 0 {
		I = g
		goto i
	}
	goto j
y:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V != 0 {
		goto B
	}
	W = 2
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if X&W != 0 {
		o = W
		goto e
	}
	Y = 4
	if X&Y != 0 {
		o = Y
		goto e
	}
	goto z
B:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D+V))))
	o = ak
	goto e
}
func Fn3761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, o, p, z, A, B, C, D, E, s, ad, ae, F, G, t, u int32
	var v, H, b, d, h, c, j, e, af, ag, w, q, r, I, J, K int32
	var L, N, O, x, ah, ai, P, Q, R, aj, ak, S, T, U, V, W int32
	var X, y, al, am, Y, Z, i, aa, an, ab, ao, ap, aq, f, g, ac int32
	var k, l int32
	n = l1 << 1
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(o-p) < uint32(n) {
		goto e
	}
	t = p
	u = o
f:
	if l1 == 0 {
		k = t
		l = u
		goto b
	}
	v = l0
	H = l1
	b = t
	d = u
	h = n + 2
g:
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(c) <= 969 {
		goto h
	}
	if uint32(c+-8192) <= 1602 {
		j = c<<2 + 22508704
		goto c
	}
	if uint32(c-12032) <= 1237 {
		j = c<<2 + 22499760
		goto c
	}
	if uint32(c-19712) <= 21157 {
		j = c<<2 + 22474000
		goto c
	}
	if 485 < uint32(c-65024) {
		goto i
	}
	j = c<<2 + 22377392
c:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e != 0 {
		goto j
	}
i:
	if c == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3937(m, c, 2760, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	w = h - 4
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(w) <= uint32(q-r) {
		f = r
		g = q
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	J = 1
	K = q - I - 16
	L = int32(uint32(K) >> (uint(J) % 32))
	if uint32(w) < uint32(L) {
		goto l
	}
	N = w
m:
	O = N + K
	x = Fn9507(m, I, J, O, 17)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	if x == 0 {
		k = r
		l = q
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = x
	P = 16
	Q = x + P
	f = Q + (r - ai) - P
	g = Q + O
a:
	ac = H - 1
	if ac != 0 {
		v = v + 4
		H = ac
		b = f
		d = g
		h = h - 2
		goto g
	}
	k = f
	l = g
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	A = 1
	B = o - z - 16
	C = int32(uint32(B) >> (uint(A) % 32))
	if uint32(n) < uint32(C) {
		goto n
	}
	D = n
o:
	E = D + B
	s = Fn9507(m, z, A, E, 17)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	if s == 0 {
		k = p
		l = o
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = s
	F = 16
	G = s + F
	t = G + (p - ae) - F
	u = G + E
	goto f
n:
	D = C
	goto o
d:
	return
j:
	if uint32(e) <= 131071 {
		goto p
	}
	if uint32(d-b) < uint32(h) {
		goto q
	}
	i = b
	aa = d
r:
	an = 142
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(an)
	ab = 128
	ao = e | ab
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(ao)
	ap = int32(uint32(e)>>16) - 96
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(ap)
	aq = int32(uint32(e)>>8) | ab
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(aq)
	f = i + 4
	g = aa
	goto a
h:
	j = c<<2 + 22537584
	goto c
k:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(af)
	f = b + 1
	g = d
	goto a
l:
	N = L
	goto m
p:
	if !(uint32(e) <= 127) {
		R = 128
		aj = e | R
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aj)
		ak = int32(uint32(e)>>8) | R
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ak)
		f = b + 2
		g = d
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	f = b + 1
	g = d
	goto a
q:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	T = 1
	U = d - S - 16
	V = int32(uint32(U) >> (uint(T) % 32))
	if uint32(h) < uint32(V) {
		goto s
	}
	W = h
t:
	X = W + U
	y = Fn9507(m, S, T, X, 17)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	if y == 0 {
		k = b
		l = d
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = y
	Y = 16
	Z = y + Y
	i = Z + (b - am) - Y
	aa = Z + X
	goto r
s:
	W = V
	goto t
}
func Fn3783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, i, p, e, d, j, q, f, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, c, H, g, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, k, V, W, X, Y, Z, aa, ab int32
	var ac, ad, h, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, b, l, au int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto j
	}
	if uint32(l0) <= 1119 {
		e = l0<<1 + 22086816
		goto e
	}
	if uint32(l0+-8192) <= 4351 {
		e = l0<<1 + 22072672
		goto e
	}
	if uint32(l0-19968) <= 20991 {
		e = l0<<1 + 22057824
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	if l0 < i {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	if p <= l0 {
		goto f
	}
	e = (l0-i)<<1 + 22139744
e:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if d != 0 {
		goto k
	}
f:
	if l0 <= 65292 {
		goto l
	}
	switch l0 - 65504 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	if l0 == 65293 {
		goto p
	}
	if l0 == 65340 {
		c = 8512
		goto c
	}
d:
	l = 0
q:
	au = m.G0
	m.G0 = au + 32
	return l
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = b
	goto q
g:
	b = -1
	goto b
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if ad<<8 != 1024 {
		goto s
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1024
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, 92, aq)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if 0 <= as {
		goto d
	}
	goto g
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if H<<8 != 512 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	k = -1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, int32(uint32(c)>>8)&127, V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 0 {
		b = k
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c&127, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 0 <= ab {
		goto d
	}
	b = k
	goto b
p:
	c = 8541
	goto c
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if q != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, j, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 <= F {
		goto d
	}
	goto g
k:
	if 32896 < uint32(d) {
		goto d
	}
	if uint32((d-128)&65535) < 8353 {
		goto d
	}
	if 127 < uint32(d) {
		c = d
		goto c
	}
	j = d
	goto i
l:
	if l0 == 0 {
		goto x
	}
	if l0 == 165 {
		goto r
	}
	if l0 != 8741 {
		goto d
	}
	c = 8514
	goto c
x:
	j = l0
	goto i
o:
	c = 8780
	goto c
n:
	c = 8562
	goto c
m:
	c = 8561
	goto c
v:
	f = -1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 27, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		b = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, 40, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		b = f
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, 66, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 0 {
		b = f
		goto b
	}
	goto w
a:
	return 0
t:
	g = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 27, I)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 0 {
		b = g
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, 36, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 0 {
		b = g
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, 66, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		b = g
		goto b
	}
	goto u
s:
	h = -1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, 27, ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		b = h
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, 40, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak < 0 {
		b = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, 74, am)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao < 0 {
		b = h
		goto b
	}
	goto h
	goto h
}
func Fn4217(m *base.Module, l0 int32) {
	a := m.M
	var o, g, F, G, H, I, J, b, K, L, N, O, P, Q, R, p int32
	var S, q, e, T, r, U, V, h, W, X, s, Y, i, t, u, c int32
	var d, Z, aa, ab, ac, ad, v, ae, af, ag, w, f, x, y, z, j int32
	var ah, ai, A, aj, B, ak, al, am, k, C, an, ao, l, D, n, E int32
	var ap, aq, ar int32
	_, _, _ = V, Z, ao
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g | 16
	if g&8 != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		goto f
	}
	if g&4 != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(b) < 9 {
		goto b
	}
	t = 0 - i
	if uint32(int32(uint32(t)>>2)) <= uint32(b) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = t
h:
	if uint32(b) < uint32(int32(uint32(c)>>2)) {
		c = int32(uint32(c) >> 1)
		goto h
	}
	d = c << 2
	Z = 25546036
	aa = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d + aa
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ab + (d+b*24+4)&-8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0 - c
	if d != 0 {
		goto i
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = ad * 24
	if v != 0 {
		goto k
	}
l:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if af&64 == 0 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w == 0 {
		goto c
	}
	f = 8
	x = 0
	y = w
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = z + f
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ah != 0 {
		goto p
	}
	k = y
q:
	C = x + 1
	if uint32(C) < uint32(k) {
		f = f + 24
		x = C
		y = k
		goto o
	}
c:
	return
e:
	F = *(*int32)(unsafe.Add(a, _consts[21]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+264)))
	if G != 0 {
		J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 22753764 - J<<2
		return
	}
	H = *(*int32)(unsafe.Add(a, _consts[22]))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H - I<<2 + 100
	return
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn9443(m, K+L<<2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -2
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+264)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q | 8
	R = *(*int32)(unsafe.Add(a, _consts[22]))
	if P != 0 {
		goto r
	}
	p = R + 108
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	return
a:
	return
r:
	p = 22753772
	goto s
g:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = S << 2
	e = b<<4 - q
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = T + q
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if U&64 != 0 {
		goto t
	}
	W = Fn4230(m, r, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = W
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s - Y<<2
	return
t:
	V = 25546036
	h = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = h + (e+7)&-8
	if e != 0 {
		goto v
	}
w:
	s = h
	goto u
v:
	base.MemoryCopy(m, h, r, e)
	goto w
b:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = 25546036
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	D = i << 2
	n = b*24 - D
	*(*int32)(unsafe.Add(a, _consts[23])) = l + (n+4)&-8
	E = D + an
	if n != 0 {
		goto x
	}
y:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ap&64 == 0 {
		goto z
	}
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l - ar<<2
	goto c
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, ac-d, int32(255), d)
	goto j
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, ae, u, v)
	goto l
m:
	Fn9443(m, u+i<<2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = 8
	aj = *(*int32)(unsafe.Add(a, uint32(j+A)))
	B = (ai | aj) << 2
	ak = *(*int32)(unsafe.Add(a, uint32(z+B)))
	*(*int32)(unsafe.Add(a, uint32(j+4))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(al+B))) = f - A
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = am
	goto q
x:
	base.MemoryCopy(m, l, E, n)
	goto y
z:
	Fn9443(m, E)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, e, l, w, c, au, av, aw, I, ax, ay, az, aA, aB, aC, aD int32
	var aE, o, g, aF, J, K, x, L, N, y, O, P, z, Q, f, h int32
	var p, R, S, T, A, U, V, B, q, W, C, r, s, D, X, Y int32
	var Z, aa, aG, E, aH, ab, aI, aJ, t, aK, i, aL, j, ac, aM, ad int32
	var aN, aO, aP, aQ, aR, aS, b, ae, aT, af, aU, aV, ag, aW, aX, aY int32
	var aZ, ah, a0, a1, a2, a3, a4, a5, ai, a6, aj, a7, ak, a8, al, a9 int32
	var ba, am, bb, bc, bd, F, n, G, an, be, bf, bg, ao, bh, ap, bi int32
	var aq, ar, u, bj, bk, as, H, k, bl, bm, bn, bo, v, bp, bq, d int32
	_ = a2
	at = m.G0
	e = at - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = 1
	c = Fn9498(m, w, 48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = 22761444
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if av&8 != 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(I)+856))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az < 40100 {
		goto i
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+14)))
	aC = aB&65523 | 8
	*(*uint16)(unsafe.Add(a, uint32(l2)+14)) = uint16(aC)
	aD = Fn4418(m, l2, l1, e+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	switch aD + 1 {
	case 0:
		goto m
	default:
		E = l1
	case 2:
		goto n
	}
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)+856))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	t = m.T0[aJ].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	if t == 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, t, E+16, aO)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aR == 0 {
		goto q
	}
	if b == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ae&64 != 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	af = aT - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto d
	}
	if ae&128 != 0 {
		goto r
	}
	Fn9443(m, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
d:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+856))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+68))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 1295 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, ah, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
i:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+14)))
	a5 = a4 & 65523
	*(*uint16)(unsafe.Add(a, uint32(l2)+14)) = uint16(a5)
	d = w
b:
	m.G0 = e + 16
	return d
a:
	return 0
q:
	if b == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aj&64 != 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		goto e
	}
	if aj&128 != 0 {
		goto t
	}
	Fn9443(m, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+96))
	am = m.T0[ba].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am
	if am != 0 {
		goto u
	}
v:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	bd = bc | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bd)
	F = 0
	if l3 == F {
		v = F
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = 18
	an = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if be&4 != 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+(bi|G)<<2)))
	if aq == -1 {
		H = an
		goto h
	}
	ar = aq
x:
	u = ar + ap
	bj = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bj != G {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bk != 0 {
		goto j
	}
	k = u
k:
	if k == 0 {
		v = F
		goto g
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bl == 4 {
		goto y
	}
	bn = Fn11642(m, k, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	v = bn
g:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	bq = bp&254 | v&1
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(bq)
	d = w
	goto b
s:
	ai = 0
	Fn4428(m, l0, ai, 8979563, 223)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d = ai
	goto b
n:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = aG
	goto o
m:
	o = l0 + 32
	g = l2 + 8
	if (g^o)&3 != 0 {
		goto z
	}
	if g&3 == 0 {
		f = g
		h = o
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(J)
	if J == 0 {
		goto c
	}
	K = l0 + 33
	x = l2 + 9
	if x&3 == 0 {
		goto A
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(L)
	if L == 0 {
		goto c
	}
	N = l0 + 34
	y = l2 + 10
	if y&3 == 0 {
		goto B
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(O)
	if O == 0 {
		goto c
	}
	P = l0 + 35
	z = l2 + 11
	if z&3 == 0 {
		goto C
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(Q)
	if Q == 0 {
		goto c
	}
	f = l2 + 12
	h = l0 + 36
f:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	R = -2139062144
	if (16843008-p|p)&R != R {
		C = f
		r = p
		s = h
		goto l
	}
	S = f
	T = p
	A = h
D:
	*(*int32)(unsafe.Add(a, uint32(A))) = T
	U = 4
	V = A + U
	B = S + U
	q = *(*int32)(unsafe.Add(a, uint32(B)))
	W = -2139062144
	if (16843008-q|q)&W == W {
		S = B
		T = q
		A = V
		goto D
	}
	C = B
	r = q
	s = V
l:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(r)
	if r&255 == 0 {
		goto c
	}
	D = C + 1
	X = s
E:
	Y = 1
	Z = X + Y
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aa)
	if aa != 0 {
		D = D + Y
		X = Z
		goto E
	}
c:
	d = 0
	goto b
z:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	C = g
	r = aF
	s = o
	goto l
A:
	f = x
	h = K
	goto f
B:
	f = y
	h = N
	goto f
C:
	f = z
	h = P
	goto f
p:
	i = 0
	Fn4428(m, l0, i, 8979563, 205)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j == 0 {
		d = i
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ac&64 != 0 {
		d = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = aM - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		d = i
		goto b
	}
	if ac&128 != 0 {
		goto F
	}
	Fn9443(m, j)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = i
	goto b
F:
	Fn28045(m, j)
	a = m.M
	d = i
	goto b
r:
	Fn28045(m, b)
	a = m.M
	goto d
t:
	Fn28045(m, b)
	a = m.M
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	goto v
h:
	k = H
	goto k
w:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(G) < uint32(bf) {
		goto G
	}
H:
	k = 0
	goto k
G:
	bg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ao = bg + 288
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if bh != 0 {
		H = ao
		goto h
	}
	goto H
I:
	H = an
	goto h
j:
	as = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if as != -1 {
		ar = as
		goto x
	}
	goto I
y:
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	v = bm
	goto g
}
func Fn4609(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, O, b, f, P, g, Q, h, c, R, S, i, T, w, U, p int32
	var q, x, y, z, j, A, k, B, V, r, W, C, s, D, X, E int32
	var F, Y, Z, aa, ab, ac, l, G, ad, ae, H, af, I, ag, ah, ai int32
	var n, d, J, K, L, aj, ak, al, am, an, ao, t, ap, aq, ar, as int32
	var at, au, av, aw, N, ax, ay, e, az, aA, u, aB, aC, aD, aE, aF int32
	var aG, aH, o, aI, aJ, aK int32
	_ = ax
	v = 0
	O = m.G0
	b = O - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967291 {
		goto i
	}
	h = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[24]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 8 {
		goto j
	}
	r = c
k:
	if r != 0 {
		goto l
	}
	Fn9530(m, 9, 1, 0, 18, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
i:
	Fn9529(m, 1, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto b
	}
a:
	return
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J == 0 {
		goto m
	}
	L = J
n:
	aj = Fn9574(m, l1, L)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	am = Fn4606(m, b+8, h, al, n, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if ap != 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)+204))
	if aq != 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = as
	N = t
p:
	ax = 25638380
	ay = *(*int32)(unsafe.Add(a, _consts[25]))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[25])) = N
	az = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+64))
	u = m.T0[aA].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = ay
	aC = *(*int32)(unsafe.Add(a, _consts[17]))
	if aC != 0 {
		goto b
	}
	if u != 0 {
		goto g
	}
	if d == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aD == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	Fn9538(m, 4, 8584572, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
h:
	if uint32(f) < 3 {
		n = l
		d = 0
		goto c
	}
	G = l0 + 80
	ad = Fn9546(m, G, b+24, 3, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto q
	}
	if f != 4 {
		n = l
		d = 0
		goto c
	}
	I = l0 + 96
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ag != 7 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	n = l
	d = ai
	goto c
l:
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9530(m, 3, 1, ab+16, 0, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
d:
	C = 1
	if f == C {
		n = C
		d = 0
		goto c
	}
	s = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D != 4 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	E = 0
	F = X
t:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	l = E
	goto h
j:
	if c == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if i == c {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if T&1 != 0 {
		goto u
	}
	z = i
v:
	j = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(j == c)
	if j == c {
		k = A
		goto e
	}
	if j != 0 {
		z = j
		goto v
	}
	k = A
e:
	B = k
w:
	if B != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[24]))
	r = V
	goto k
u:
	w = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if w == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+288))
	p = U
	q = w - 1
y:
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	y = base.B2i32(x == c)
	if x == c {
		k = y
		goto e
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto y
	}
	k = y
	goto e
x:
	B = 0
	goto w
z:
	Y = Fn9553(m, s, b+28, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		l = 0
		goto h
	}
	Fn9530(m, 9, 2, 0, 1, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	if D != 1 {
		goto z
	}
	E = 1
	F = 0
	goto t
q:
	H = 0
	Fn9530(m, 1, 3, H, H, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
r:
	Fn9530(m, 9, 4, 0, 6, I)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
m:
	K = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	L = K
	goto n
o:
	Fn11805(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9567(m, l1, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn11805(m, b+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = aw
	goto p
g:
	if u == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = 0
	Fn10039(m, u, e, aH, o, o, o, d, o)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[17]))
	if aJ == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aK | 256
	goto b
}
func Fn4743(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, b, ag, ah, ai, C, D, aj, E, ak, al, am, an, F, G, H int32
	var ao, ap, aq, ar, as, at, I, n, J, o, p, au, K, av, d, L int32
	var N, O, P, q, e, r, f, s, aw, ax, t, Q, R, S, i, j int32
	var ay, az, aA, T, c, aB, g, u, aC, U, v, w, x, V, W, X int32
	var y, Y, z, aD, aE, Z, aF, aG, A, aH, aI, aJ, aK, aL, aa, aM int32
	var k, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, l, aX, aY, aZ, a0 int32
	var ab, a1, B, ac, a2, a3, h, ad, a4, ae, a5 int32
	_, _, _, _, _, _, _ = ak, ao, as, aI, aQ, aV, a3
	af = m.G0
	b = af - 96
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 88
	ah = Fn9565(m, ag, 9067644, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto j
	}
	am = Fn4815(m, C+16, D, 0, 8, b+84, b+92)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, _consts[27]))
	if I != 0 {
		d = I
		goto d
	}
	n = 0
	J = *(*int32)(unsafe.Add(a, _consts[28]))
	if J == n {
		d = n
		goto d
	}
	o = J
l:
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if p != 0 {
		goto m
	}
n:
	K = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if K != 0 {
		o = K
		goto l
	}
	d = n
d:
	if d == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(L) < 7 {
		goto c
	}
	N = d + 16
	O = 9215587
	P = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if P != 0 {
		goto o
	}
	S = O
p:
	i = S
	j = 0
e:
	ay = Fn27873(m, j)
	a = m.M
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aA = Fn27873(m, az)
	a = m.M
	if ay-aA != 0 {
		goto c
	}
	T = 0
	c = Fn4841(m, N, L, T, 2, T)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if g != c {
		goto q
	}
r:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aD&64 != 0 {
		A = g
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aE - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		A = g
		goto g
	}
	Fn9443(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	A = aG
g:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	aH = *(*int32)(unsafe.Add(a, _consts[29]))
	aI = Fn10008(m, aH, 0, 8770854, b - -64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
j:
	aj = *(*int32)(unsafe.Add(a, _consts[29]))
	E = 0
	ak = Fn10008(m, aj, E, 9287690, E)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
k:
	F = *(*int32)(unsafe.Add(a, _consts[29]))
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	as = Fn10008(m, F, 0, 9285315, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	ao = Fn10008(m, F, 0, 8579085, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9443(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+229)))
	if aN&1 != 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+176))
	if aS != 0 {
		goto u
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aX&64 == 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, _consts[30])) = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	Fn4818(m, k)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ab = 16
	a1 = m.G0
	B = a1 - ab
	m.G0 = B
	ac = Fn27799(m, a0+ab, B+12, 25711556, 25711560, 1)
	a = m.M
	if ac == -1 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[32]))
	a3 = Fn27795(m, ac, a2)
	a = m.M
y:
	m.G0 = B + 16
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ad&64 != 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto f
	}
	if ad&128 != 0 {
		goto z
	}
	Fn9443(m, h)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
A:
	av = *(*int32)(unsafe.Add(a, uint32(p)+104))
	d = av
	goto d
m:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if au != 1 {
		goto A
	}
	goto n
o:
	q = d + 17
	e = O
	r = 6
	f = P
B:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s == 0 {
		i = e
		j = f
		goto e
	}
	if r == 0 {
		i = e
		j = f
		goto e
	}
	if f != s {
		goto C
	}
D:
	t = 1
	Q = e + t
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if R != 0 {
		q = q + t
		e = Q
		r = r - t
		f = R
		goto B
	}
	S = Q
	goto p
C:
	aw = Fn27873(m, f)
	a = m.M
	ax = Fn27873(m, s)
	a = m.M
	if aw != ax {
		i = e
		j = f
		goto e
	}
	goto D
h:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aK&64 != 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aL - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
q:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if u != aC {
		goto h
	}
	U = 16
	v = 0
	if u == v {
		z = v
		goto i
	}
	w = c + U
	x = g + U
	V = u
E:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if W == X {
		goto F
	}
	z = W - X
i:
	if z != 0 {
		goto h
	}
	goto r
F:
	y = 1
	Y = V - y
	if Y != 0 {
		w = w + y
		x = x + y
		V = Y
		goto E
	}
	z = v
	goto i
t:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, _consts[29]))
	aQ = Fn10008(m, aP, 0, 9256356, b+48)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
u:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int32)(unsafe.Add(a, _consts[29]))
	aV = Fn10008(m, aU, 0, 9256421, b+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
v:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aY + 1
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[33])) = 44
	goto y
z:
	Fn28045(m, h)
	a = m.M
	goto f
}
func Fn4750(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, C, b, l, D, E, F, n, G, H, c, g, I, o, J, K int32
	var L, N, p, O, P, Q, R, h, i, q, r, j, e, S, d, T int32
	var s, U, V, W, t, X, Y, Z, aa, u, ab, ac, ad, v, ae, af int32
	var ag, ah, w, ai, aj, ak, al, f, x, y, am, an, ao, z, ap, A int32
	var aq, ar, as, B, at, au int32
	_, _, _, _, _, _, _, _ = J, O, U, X, ab, ae, ai, at
	k = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(l)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 30
	E = Fn9565(m, D, 9288995, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(n)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	c = n - H
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto f
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if L == 1 {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if Q == 1 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	switch h {
	case 0:
		i = g
		goto d
	case 1, 2, 3:
		e = h
		goto i
	default:
	}
	if h != 9021976 {
		goto j
	}
	i = g
d:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i)+228)))
	if q&32 != 0 {
		goto k
	}
	r = 1
l:
	if q&64 != 0 {
		goto m
	}
	j = r
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	e = j
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	if S != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d <= 8191 {
		goto o
	}
	if d == 8192 {
		goto p
	}
	if d == 9021976 {
		goto e
	}
q:
	W = *(*int32)(unsafe.Add(a, _consts[34]))
	t = 0
	X = Fn10008(m, W, t, 9191391, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
f:
	I = *(*int32)(unsafe.Add(a, _consts[34]))
	o = 0
	J = Fn10008(m, I, o, 8490653, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	N = *(*int32)(unsafe.Add(a, _consts[36]))
	p = 0
	O = Fn10008(m, N, p, 8402369, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
j:
	as = *(*int32)(unsafe.Add(a, _consts[34]))
	B = 0
	at = Fn10008(m, as, B, 9066398, B)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	i = R
	goto d
k:
	r = 3
	goto l
m:
	j = 2
	goto n
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x)+228)))
	am = y & 65407
	*(*uint16)(unsafe.Add(a, uint32(x)+228)) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = Fn4751(m, an, e, ao, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(A)+228)))
	ar = aq&65407 | y&128
	*(*uint16)(unsafe.Add(a, uint32(A)+228)) = uint16(ar)
	if z != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+168))
	f = al & 15728640
	goto c
p:
	if e == 3 {
		goto s
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if ag != 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, _consts[34]))
	w = 0
	ai = Fn10008(m, ah, w, 8728516, w)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
u:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if Z != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, _consts[34]))
	u = 0
	ab = Fn10008(m, aa, u, 8728374, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
o:
	if d == 0 {
		f = d
		goto c
	}
	if d != 4096 {
		goto q
	}
	if e != 3 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, _consts[34]))
	s = 0
	U = Fn10008(m, T, s, 8667810, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
v:
	f = 1048576
	goto c
s:
	ad = *(*int32)(unsafe.Add(a, _consts[34]))
	v = 0
	ae = Fn10008(m, ad, v, 8667906, v)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
t:
	f = 2097152
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto b
}
func Fn5233(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, c, O, P, b, Q, R, S, T, U, V, W, d, w, n, x int32
	var X, Y, y, o, Z, aa, ab, ac, ad, p, e, i, ae, z, af, A int32
	var ag, ah, ai, q, B, aj, ak, al, am, C, an, ao, ap, j, aq, D int32
	var E, r, f, s, h, F, t, G, H, k, l, I, J, ar, as, at int32
	var u, au, av, g, aw, ax, K, ay, v, az, L, aA int32
	_, _ = R, ao
	N = m.G0
	c = N - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if O == 8 {
		goto g
	}
h:
	Q = *(*int32)(unsafe.Add(a, _consts[39]))
	R = Fn9987(m, Q, 8413250, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
j:
	W = m.G0
	d = W - 16
	m.G0 = d
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == w {
		goto k
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if Y&8 == 0 {
		goto l
	}
	y = 10
m:
	o = 0
	Fn9530(m, y, n, o, o, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	p = -1
d:
	m.G0 = d + 16
	if p == -1 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if ae&2 != 0 {
		goto o
	}
	aj = Fn5451(m, b, i, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if 0 <= aj {
		goto e
	}
	Fn9443(m, i)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	T = Fn5550(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		goto j
	}
	Fn5017(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto i
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(P-8)))
	if b != 0 {
		goto p
	}
	goto h
a:
	return
l:
	aa = Fn5313(m, d, n, l0+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		p = -1
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ad
	p = 0
	goto d
k:
	x = 1
	Fn9529(m, x, -1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = x
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	Fn9443(m, i)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if C == 0 {
		goto q
	}
	if C&2 != 0 {
		goto f
	}
	j = Fn5463(m, b, c+12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if j != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if z != 0 {
		goto t
	}
u:
	Fn11750(m, b+136, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+140))
	q = ai
	B = ah
v:
	if e != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e + q
	goto e
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)+144))
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(e) < uint32(af-A) {
		q = A
		B = z
		goto v
	}
	goto u
w:
	base.MemoryCopy(m, q+B, i, e)
	goto x
q:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = Fn5470(m, l0, l1, b, 0, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
f:
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = Fn5554(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(u))) = 3825
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(av)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aw != 10 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	if L&65280 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aA + 1
	goto b
r:
	D = 9123169
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if E == 0 {
		goto z
	}
	r = j + 1
	f = D
	s = 6
	h = E
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != F {
		k = f
		l = h
		goto c
	}
	if F == 0 {
		k = f
		l = h
		goto c
	}
	if s == 0 {
		k = f
		l = h
		goto c
	}
	t = 1
	G = f + t
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if H != 0 {
		r = r + t
		f = G
		s = s - t
		h = H
		goto A
	}
	k = G
	l = 0
c:
	I = k
	J = l
B:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	Fn9443(m, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if J-ar == 0 {
		goto f
	}
	goto s
z:
	I = D
	J = 0
	goto B
y:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if K&65280 == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ay + 1
	goto b
}
func Fn5339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bc, b, h, bd, be, bf, bg, bh, bi, d, G, al, H, am, I, p int32
	var q, J, bj, bk, an, ao, ap, v, w, bl, bm, bn, x, r, bo, bp int32
	var K, L, bq, aq, br, N, O, bs, ar, P, s, t, j, bt, as, bu int32
	var Q, R, bv, at, bw, S, T, bx, au, y, av, k, l, aw, by, bz int32
	var i, bA, ax, bB, bC, ay, bD, bE, az, bF, bG, c, e, U, z, bH int32
	var aA, n, aB, f, bI, aC, aD, A, aE, V, W, bJ, bK, aF, B, aG int32
	var bL, X, aH, aI, aJ, aK, Y, bM, aL, bN, aM, C, aN, Z, aa, bO int32
	var bP, aO, D, aP, bQ, ab, aQ, aR, aS, aT, ac, bR, aU, bS, aV, aW int32
	var ad, aX, ae, af, bT, aY, E, aZ, a0, ag, bU, bV, ah, a1, a2, ai int32
	var bW, a3, bX, g, bY, u, a4, bZ, b0, a5, b1, a6, b2, a7, F, b3 int32
	var b4, b5, a8, b6, a9, b7, ba, b8, b9, aj, ak, ca, cb, cc, o int32
	var cd float64
	var ce, bb int64
	_ = ca
	bc = m.G0
	b = bc - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	h = Fn9498(m, 1, 80)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h + 56
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	bf = Fn9565(m, be, 8772438, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == -1 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l2
	G = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	if G == 0 {
		goto g
	}
	al = 8876460
	H = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if am == H {
		v = al
		w = H
		goto h
	}
	I = l2 + 1
	p = al
	q = am
q:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if J == 0 {
		goto r
	}
	if q == J {
		goto j
	}
	bj = Fn27873(m, q)
	a = m.M
	bk = Fn27873(m, J)
	a = m.M
	if bj == bk {
		goto j
	}
	v = p
	w = q
h:
	bl = Fn27873(m, w)
	a = m.M
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bn = Fn27873(m, bm)
	a = m.M
	if bl-bn != 0 {
		goto s
	}
	x = d + 32
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bo&4 != 0 {
		goto t
	}
	if r != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
k:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = bt & 4
	if as != 0 {
		goto v
	}
	if uint32(t) <= uint32(j) {
		k = s
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = j
	T = bw + j*24 + 8
w:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bx != 0 {
		y = S
		goto l
	}
	au = S + 1
	if t != au {
		S = au
		T = T + 24
		goto w
	}
	k = s
c:
	l = k
x:
	if l == 0 {
		goto y
	}
	bz = m.G0
	i = bz - 288
	m.G0 = i
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch bA - 4 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		c = 5
		e = 8414900
		goto d
	case 4:
		goto C
	default:
	}
	c = 0
	e = 9357320
d:
	U = 0
	if c <= U {
		n = U
		goto m
	}
	z = U
D:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	if bH == 123 {
		n = z
		goto m
	}
	aA = z + 1
	if c != aA {
		z = aA
		goto D
	}
E:
	if c <= 0 {
		goto F
	}
	aD = 0
	if c != 1 {
		goto G
	}
	aK = e
	Y = aD
H:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aL = 8
	bN = int32(*(*uint16)(unsafe.Add(a, uint32((bM^int32(uint32(Y&65280)>>(uint(aL)%32)))<<1)+uint32(_consts[40]))))
	g = bN ^ Y<<(uint(aL)%32)
b:
	m.G0 = i + 288
	bY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u = g & 16383
	a4 = bY
I:
	bZ = Fn28022(m, l2)
	a = m.M
	Fn5445(m, b+16, a4, l2, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if a5 != 0 {
		goto J
	}
K:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = b9
	*(*int32)(unsafe.Add(a, uint32(l6))) = h
	if u != 16384 {
		goto L
	}
	ak = 0
	if l5 == ak {
		o = ak
		goto e
	}
	ca = 25712360
	ce = *(*int64)(unsafe.Add(a, _consts[41]))
	bb = ce*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[41])) = bb
	cb = base.I32_rem_s(base.I32_wrap_i64(int64(uint64(bb)>>33)), int32(16383))
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(cb)
	o = ak
e:
	m.G0 = b + 32
	return o
a:
	return 0
p:
	Fn9443(m, h)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	o = -1
	goto e
g:
	Fn9443(m, h)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	o = -1
	goto e
M:
	v = ao
	w = H
	goto h
r:
	v = p
	w = q
	goto h
j:
	an = 1
	ao = p + an
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ap != 0 {
		I = I + an
		p = ao
		q = ap
		goto q
	}
	goto M
s:
	u = 16384
	a4 = G
	goto I
i:
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	goto k
n:
	P = r
	goto i
u:
	br = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = 0
	O = br + 8
N:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bs != 0 {
		P = N
		goto i
	}
	ar = N + 1
	if r != ar {
		N = ar
		O = O + 24
		goto N
	}
	goto n
O:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = 0
	L = bp + 8
P:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bq != 0 {
		P = K
		goto i
	}
	aq = K + 1
	if r != aq {
		K = aq
		L = L + 16
		goto P
	}
	goto n
t:
	if r != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto k
l:
	if uint32(t) <= uint32(y) {
		k = s
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if as != 0 {
		goto Q
	}
	k = av + y*24
	goto c
v:
	if uint32(t) <= uint32(j) {
		k = s
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = j
	R = bu + j<<4 + 8
R:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bv != 0 {
		y = Q
		goto l
	}
	at = Q + 1
	if t != at {
		Q = at
		R = R + 16
		goto R
	}
	k = s
	goto c
Q:
	l = av + y<<4
	goto x
y:
	aw = 0
	Fn8929(m, aw, 2, 8592083, aw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto g
C:
	c = 6
	e = 8492657
	goto d
A:
	cd = *(*float64)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = cd
	az = i + 32
	bF = Fn9116(m, az, 255, 8773054, i+16)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c = bF
	e = az
	goto d
z:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	ay = i + 32
	bD = Fn9116(m, ay, 255, 8963206, i)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c = bD
	e = ay
	goto d
B:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	c = bB
	e = ax + 16
	goto d
S:
	if f <= 0 {
		goto T
	}
	aV = e + n
	aW = 0
	if f != 1 {
		goto U
	}
	a2 = aV
	ai = aW
V:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+1)))
	a3 = 8
	bX = int32(*(*uint16)(unsafe.Add(a, uint32((bW^int32(uint32(ai&65280)>>(uint(a3)%32)))<<1)+uint32(_consts[40]))))
	g = bX ^ ai<<(uint(a3)%32)
	goto b
f:
	if c <= 0 {
		goto W
	}
	aM = 0
	if c != 1 {
		goto X
	}
	aT = e
	ac = aM
Y:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aU = 8
	bS = int32(*(*uint16)(unsafe.Add(a, uint32((bR^int32(uint32(ac&65280)>>(uint(aU)%32)))<<1)+uint32(_consts[40]))))
	g = bS ^ ac<<(uint(aU)%32)
	goto b
Z:
	if n^-1+c == f {
		goto f
	}
	if f != 0 {
		goto S
	}
	goto f
m:
	if c == n {
		goto E
	}
	aB = n + 1
	if c <= aB {
		goto f
	}
	f = 0
aa:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f+(e+aB)))))
	if bI == 125 {
		goto Z
	}
	aC = f + 1
	if n^-1+c != aC {
		f = aC
		goto aa
	}
	goto f
F:
	g = 0
	goto b
G:
	A = e
	aE = c & 2147483646
	V = aD
ab:
	W = 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(A+W))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aF = 65280
	B = 8
	aG = int32(*(*uint16)(unsafe.Add(a, uint32((bK^int32(uint32(V&aF)>>(uint(B)%32)))<<(uint(W)%32))+uint32(_consts[40]))))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32((bJ^int32(uint32((aG^V<<(uint(B)%32))&aF)>>(uint(B)%32)))<<(uint(W)%32))+uint32(_consts[40]))))
	X = bL ^ aG<<(uint(B)%32)
	aH = 2
	aI = A + aH
	aJ = aE - aH
	if aJ != 0 {
		A = aI
		aE = aJ
		V = X
		goto ab
	}
	if c&1 == 0 {
		g = X
		goto b
	}
	aK = aI
	Y = X
	goto H
W:
	g = 0
	goto b
X:
	C = e
	aN = c & 2147483646
	Z = aM
ac:
	aa = 1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(C+aa))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aO = 65280
	D = 8
	aP = int32(*(*uint16)(unsafe.Add(a, uint32((bP^int32(uint32(Z&aO)>>(uint(D)%32)))<<(uint(aa)%32))+uint32(_consts[40]))))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32((bO^int32(uint32((aP^Z<<(uint(D)%32))&aO)>>(uint(D)%32)))<<(uint(aa)%32))+uint32(_consts[40]))))
	ab = bQ ^ aP<<(uint(D)%32)
	aQ = 2
	aR = C + aQ
	aS = aN - aQ
	if aS != 0 {
		C = aR
		aN = aS
		Z = ab
		goto ac
	}
	if c&1 == 0 {
		g = ab
		goto b
	}
	aT = aR
	ac = ab
	goto Y
T:
	g = 0
	goto b
U:
	ad = aV
	aX = f & 2147483646
	ae = aW
ad:
	af = 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ad+af))))
	aY = 65280
	E = 8
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32((bT^int32(uint32(ae&aY)>>(uint(E)%32)))<<(uint(af)%32))+uint32(_consts[40]))))
	a0 = 2
	ag = ad + a0
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((aZ^ae<<(uint(E)%32))&aY)>>(uint(E)%32))^bU)<<(uint(af)%32))+uint32(_consts[40]))))
	ah = bV ^ aZ<<(uint(E)%32)
	a1 = aX - a0
	if a1 != 0 {
		ad = ag
		aX = a1
		ae = ah
		goto ad
	}
	if f&1 == 0 {
		g = ah
		goto b
	}
	a2 = ag
	ai = ah
	goto V
J:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l5 != 0 {
		goto ae
	}
	a6 = 0
af:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = a5
	F = b2
ag:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(F+8))))
	if b3 == 0 {
		goto o
	}
	Fn5487(m, b+16, F, l1, a6)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(b)+14)))
	if base.B2i32(l5 == 0)|base.B2i32(u&65535 == 16384)|base.B2i32(b5 == u) != 0 {
		goto o
	}
	a8 = 0
	Fn8929(m, a8, 2, 8454877, a8)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a9 != 0 {
		goto ah
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	goto g
ae:
	a6 = b + 14
	goto af
o:
	ba = a7 - 1
	if ba != 0 {
		a7 = ba
		F = F + (b1<<1&8 ^ 24)
		goto ag
	}
	goto K
ah:
	Fn9443(m, a9)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto ai
L:
	aj = 0
	if l5 == aj {
		o = aj
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(u)
	o = aj
	goto e
}
func Fn5355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, T, d, U, p, V, i, W, X, q, r, Y, s, j, Z, aa int32
	var t, u, ab, v, k, ac, w, ad, b, ae, c, af, ag, x, ah, ai int32
	var y, aj, z, ak, A, al, g, B, am, C, an, ao, D, ap, aq, ar int32
	var as, l, E, at, F, au, h, G, av, H, I, aw, J, K, L, N int32
	var O, P, Q, R, S, ax, e int32
	var ay, n, f float64
	o = 0
	T = m.G0
	d = T - 48
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != 3 {
		goto j
	}
	i = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 6 {
		goto k
	}
	q = 1
	r = Fn9547(m, i, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if r == 0 {
		J = i
		K = q
		goto e
	}
	s = r
l:
	j = l0 - -64
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z == 6 {
		goto m
	}
	t = 2
	u = Fn9547(m, j, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if u == 0 {
		J = j
		K = t
		goto e
	}
	v = u
n:
	k = l0 + 80
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ac == 5 {
		goto o
	}
	w = 3
	n = Fn9556(m, k, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if base.F64_eq(n, n) != 0 {
		f = n
		goto f
	}
	L = k
	N = w
	O = 20
p:
	P = O
	Q = L
	R = N
	S = 9
q:
	Fn9530(m, S, R, 0, P, Q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = -1
b:
	m.G0 = d + 48
	return e
j:
	p = 3
	Fn9529(m, p, p)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		P = 0
		Q = o
		R = o
		S = 1
		goto q
	}
a:
	return 0
e:
	L = J
	N = K
	O = 4
	goto p
k:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	s = X
	goto l
m:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	v = aa
	goto n
f:
	b = Fn5558(m, l1, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = Fn5558(m, l1, v)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if l4 == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = Fn5920(m, b+16, ag)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(x)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = Fn5920(m, c+16, ah)
	a = m.M
	if ai == base.I32_extend16_s(x) {
		goto g
	}
	y = 0
	Fn8929(m, y, 2, 8454740, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z&64 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	A = ak - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto c
	}
	if z&128 != 0 {
		goto r
	}
	Fn9443(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	g = -1
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B&64 != 0 {
		e = g
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	C = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		e = g
		goto b
	}
	if B&128 == 0 {
		I = g
		goto h
	}
	Fn28045(m, c)
	a = m.M
	e = g
	goto b
o:
	ay = *(*float64)(unsafe.Add(a, uint32(k)))
	f = ay
	goto f
h:
	Fn9443(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = I
	goto b
g:
	if base.F64_lt(f, float64(0)) != 0 {
		goto s
	}
	D = base.I32_trunc_sat_f64_s(f)
	if base.F64_lt(base.F64_abs(base.F64_sub(f, base.F64_convert_i32_s(D))), float64(0.0001)) != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b
	ar = Fn5476(m, l1, l4, l2, 9092193, 8772441, d+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = ar
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if E&64 != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	F = at - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto d
	}
	if E&128 != 0 {
		goto u
	}
	Fn9443(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	h = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G&64 != 0 {
		e = h
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	H = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		e = h
		goto b
	}
	if G&128 == 0 {
		I = h
		goto h
	}
	Fn28045(m, c)
	a = m.M
	e = h
	goto b
r:
	Fn28045(m, b)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	an = Fn5476(m, l1, l4, l2, 9092194, 9041110, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = an
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	ap = Fn5476(m, l1, l4, l2, 9092193, 8950003, d+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = ap
	goto i
u:
	Fn28045(m, b)
	a = m.M
	goto d
}
func Fn5660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aU, b, al, aV, n, aW, aX, aY, c, am, aZ, A, v, a0, a1, B int32
	var C, a2, an, a3, D, E, a4, ao, F, w, a5, a6, ap, d, o, a7 int32
	var aq, a8, G, H, a9, ar, ba, I, J, bb, as, g, at, bc, bd, K int32
	var L, be, au, N, O, bf, av, p, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, aw, i, j, bs, ax, bt, P, Q, bu, ay, az, bv int32
	var R, S, bw, aA, q, bx, T, by, bz, aB, x, aC, U, V, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var aD, aE, e, r, bS, aF, bT, W, X, bU, aG, bV, Y, Z, bW, aH int32
	var h, aI, bX, bY, aa, ab, bZ, aJ, ac, ad, b0, aK, s, k, l, b1 int32
	var aL, b2, ae, af, b3, aM, aN, b4, ag, ah, b5, aO, t, b6, ai, b7 int32
	var b8, aP, y, aQ, aR, b9, ca, cb, cc, cd, z, ce, cf, u, cg, ch int32
	var aS, ci, aj, cj, aT, ck, f int32
	var ak int64
	_, _ = bx, b6
	aU = m.G0
	b = aU - 112
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	n = -1
	aW = Fn9565(m, aV, 9005980, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == -1 {
		f = n
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(aY)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if am == 0 {
		f = n
		goto b
	}
	aZ = 0
	*(*uint16)(unsafe.Add(a, uint32(al-83304))) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	A = b + 16
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a0&4 != 0 {
		goto r
	}
	if v != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
l:
	w = al - 83312
	a5 = Fn5661(m, w, c, b+16, b+60)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == -1 {
		f = n
		goto b
	}
	ap = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(ap)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = a7 & 4
	if aq != 0 {
		goto t
	}
	if uint32(d) <= uint32(o) {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = o
	J = ba + o*24 + 8
u:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bb != 0 {
		g = I
		goto m
	}
	as = I + 1
	if d != as {
		I = as
		J = J + 24
		goto u
	}
c:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5922(m, b+24, bg, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5922(m, b+24, bj, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bm != 0 {
		goto v
	}
w:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bp != 0 {
		goto x
	}
y:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+96)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = bs & 4
	if ax == 0 {
		goto z
	}
	az = 3
	if uint32(i) <= uint32(j) {
		x = az
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = j
	S = bv + j<<4 + 8
A:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bw != 0 {
		q = R
		goto i
	}
	aA = R + 1
	if i != aA {
		R = aA
		S = S + 16
		goto A
	}
	x = az
g:
	aC = x
B:
	if aC != 3 {
		goto C
	}
	aR = aw
D:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b9 <= 0 {
		goto n
	}
	ca = Fn5658(m, l0, l1, w, base.I32_extend16_s(aR), b+24, l4, 1, l5)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if 0 <= ca {
		goto n
	}
	Fn5921(m, b+24)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	f = n
b:
	m.G0 = b + 112
	return f
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(A))) = F
	goto l
o:
	F = v
	goto j
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = 0
	E = a3 + 8
E:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a4 != 0 {
		F = D
		goto j
	}
	ao = D + 1
	if v != ao {
		D = ao
		E = E + 24
		goto E
	}
	goto o
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = 0
	C = a1 + 8
G:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if a2 != 0 {
		F = B
		goto j
	}
	an = B + 1
	if v != an {
		B = an
		C = C + 16
		goto G
	}
	goto o
r:
	if v != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	goto l
m:
	if uint32(d) <= uint32(g) {
		goto c
	}
	at = d - 1
	if aq != 0 {
		goto H
	}
	if g == at {
		p = d
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = bd + g*24 + 32
	O = g + 1
I:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bf == 0 {
		goto J
	}
	p = O
d:
	*(*int32)(unsafe.Add(a, uint32(ap))) = p
	goto c
t:
	if uint32(d) <= uint32(o) {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = o
	H = a8 + o<<4 + 8
K:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a9 != 0 {
		g = G
		goto m
	}
	ar = G + 1
	if d != ar {
		G = ar
		H = H + 16
		goto K
	}
	goto c
L:
	K = bc + g<<4 + 24
	L = g + 1
M:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if be == 0 {
		goto N
	}
	p = L
	goto d
H:
	if g == at {
		p = d
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	goto L
N:
	au = L + 1
	if au != d {
		K = K + 16
		L = au
		goto M
	}
	p = d
	goto d
J:
	av = O + 1
	if av != d {
		N = N + 24
		O = av
		goto I
	}
	p = d
	goto d
v:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9443(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto w
x:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9443(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto y
i:
	bx = base.B2i32(uint32(i) <= uint32(q))
	if uint32(i) <= uint32(q) {
		goto O
	}
	T = 2
P:
	if ax != 0 {
		x = T
		goto g
	}
	if uint32(i) <= uint32(q) {
		x = T
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(by+q*24)+20))
	if bz != 0 {
		goto Q
	}
	aB = 2
R:
	x = aB
	goto g
z:
	if uint32(i) <= uint32(j) {
		q = j
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = j
	Q = bt + j*24 + 8
S:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bu != 0 {
		q = P
		goto i
	}
	ay = P + 1
	if i != ay {
		P = ay
		Q = Q + 24
		goto S
	}
	aC = 3
	goto B
O:
	T = 3
	goto P
Q:
	aB = 1
	goto R
C:
	U = am - 1
	V = aw
T:
	bA = Fn5661(m, w, c, b+16, b+60)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == -1 {
		f = n
		goto b
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+96)))
	if bC == V&65535 {
		goto p
	}
	bD = Fn5658(m, l0, l1, w, base.I32_extend16_s(V), b+24, l4, base.B2i32(U == 0), l5)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if 0 <= bD {
		goto p
	}
	Fn5921(m, b+24)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	f = n
	goto b
U:
	aR = aD
	goto D
p:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5922(m, b+24, bG, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5922(m, b+24, bJ, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bM != 0 {
		goto V
	}
W:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bP != 0 {
		goto X
	}
Y:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+96)))
	aE = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = *(*int32)(unsafe.Add(a, uint32(aE)))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = bS & 4
	if aF != 0 {
		goto Z
	}
	if uint32(e) <= uint32(r) {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = r
	Z = bV + r*24 + 8
aa:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bW != 0 {
		h = Y
		goto q
	}
	aH = Y + 1
	if e != aH {
		Y = aH
		Z = Z + 24
		goto aa
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = *(*int32)(unsafe.Add(a, uint32(b+16)))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = b1 & 4
	if aL == 0 {
		goto ab
	}
	aN = 3
	if uint32(k) <= uint32(l) {
		y = aN
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = l
	ah = b4 + l<<4 + 8
ac:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if b5 != 0 {
		t = ag
		goto k
	}
	aO = ag + 1
	if k != aO {
		ag = aO
		ah = ah + 16
		goto ac
	}
	y = aN
h:
	aQ = y
ad:
	if aQ != 3 {
		U = U - 1
		V = aD
		goto T
	}
	goto U
V:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn9443(m, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto W
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9443(m, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto Y
q:
	if uint32(e) <= uint32(h) {
		goto e
	}
	aI = e - 1
	if aF != 0 {
		goto ae
	}
	if h == aI {
		s = e
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = bY + h*24 + 32
	ad = h + 1
af:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if b0 == 0 {
		goto ag
	}
	s = ad
f:
	*(*int32)(unsafe.Add(a, uint32(aE))) = s
	goto e
Z:
	if uint32(e) <= uint32(r) {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = r
	X = bT + r<<4 + 8
ah:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bU != 0 {
		h = W
		goto q
	}
	aG = W + 1
	if e != aG {
		W = aG
		X = X + 16
		goto ah
	}
	goto e
ai:
	aa = bX + h<<4 + 24
	ab = h + 1
aj:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bZ == 0 {
		goto ak
	}
	s = ab
	goto f
ae:
	if h == aI {
		s = e
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	goto ai
ak:
	aJ = ab + 1
	if aJ != e {
		aa = aa + 16
		ab = aJ
		goto aj
	}
	s = e
	goto f
ag:
	aK = ad + 1
	if aK != e {
		ac = ac + 24
		ad = aK
		goto af
	}
	s = e
	goto f
k:
	b6 = base.B2i32(uint32(k) <= uint32(t))
	if uint32(k) <= uint32(t) {
		goto al
	}
	ai = 2
am:
	if aL != 0 {
		y = ai
		goto h
	}
	if uint32(k) <= uint32(t) {
		y = ai
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+t*24)+20))
	if b8 != 0 {
		goto an
	}
	aP = 2
ao:
	y = aP
	goto h
ab:
	if uint32(k) <= uint32(l) {
		t = l
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = l
	af = b2 + l*24 + 8
ap:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if b3 != 0 {
		t = ae
		goto k
	}
	aM = ae + 1
	if k != aM {
		ae = aM
		af = af + 24
		goto ap
	}
	aQ = 3
	goto ad
al:
	ai = 3
	goto am
an:
	aP = 1
	goto ao
n:
	Fn5921(m, b+24)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	z = 0
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(ce)+120)))
	if cf != 1 {
		f = z
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if cg != 10 {
		goto aq
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	if aT&65280 == 0 {
		f = z
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ck + 1
	f = z
	goto b
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	if aS&65280 == 0 {
		f = z
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ci + 1
	f = z
	goto b
}
func Fn5845(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, b, J, h, ax, ay, az, aA, aB, aC, aD, aE, K, aF, aG int32
	var aH, aI, s, aJ, g, d, t, k, aK, L, i, N, e, aL, O, P int32
	var l, Q, u, v, aM, aN, R, n, S, aO, w, T, U, V, W, x int32
	var aP, X, aQ, Y, o, Z, y, z, aR, aS, aa, p, ab, aT, A, ac int32
	var ad, ae, af, B, aU, ag, aV, ah, ai, C, aj, D, E, aW, ak, q int32
	var al, am, F, aX, aY, G, an, ao, H, aZ, ap, a0, f, aq, a1, a2 int32
	var a3, ar, a4, a5, as, a6, at, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var au, r, bL, I, av, aw, bM int64
	_, _, _ = aA, bk, bt
	j = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	h = J - 83312
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+120)))
	if ay == 1 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = c + -28
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -12
	aD = Fn9565(m, aC, 8719990, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto j
	}
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(J-83304))) = uint16(K)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	au = Fn5570(m, aF, c+-29)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if aH == 1 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	s = Fn5478(m, aI, c+-12, c+-16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	t = 0
	if d <= t {
		i = t
		goto e
	}
	k = t
l:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g+k))))
	if aK == 123 {
		i = k
		goto e
	}
	L = k + 1
	if d != L {
		k = L
		goto l
	}
m:
	if d <= 0 {
		goto n
	}
	P = 0
	if d != 1 {
		goto o
	}
	W = g
	x = P
p:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	X = 8
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32((aP^int32(uint32(x&65280)>>(uint(X)%32)))<<1)+uint32(_consts[40]))))
	f = aQ ^ x<<(uint(X)%32)
b:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+152)))
	if a1&2 != 0 {
		goto q
	}
	ar = K
r:
	r = au
s:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if a4 == 7 {
		goto t
	}
	av = r
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	be = Fn5326(m, c+-4, l2, a9, ba, av, bb, bc, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = Fn5932(m, h, base.I32_extend16_s(f&16383), bg, be)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == -1 {
		goto v
	}
	bq = Fn5963(m, l1, h, l2, c+-40)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == -1 {
		goto w
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9443(m, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+152))
	if bE&1 == 0 {
		goto f
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if aw == 0 {
		goto f
	}
	if bA == 0 {
		r = aw
		goto s
	}
f:
	if ar == 0 {
		goto x
	}
y:
	if s != 0 {
		goto z
	}
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Fn5569(m, bJ, bM)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
i:
	az = *(*int32)(unsafe.Add(a, _consts[42]))
	aA = Fn9987(m, az, 9290133, 0)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto c
	}
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
A:
	if e <= 0 {
		goto B
	}
	ah = g + i
	ai = 0
	if e != 1 {
		goto C
	}
	ao = ah
	H = ai
D:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	ap = 8
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32((aZ^int32(uint32(H&65280)>>(uint(ap)%32)))<<1)+uint32(_consts[40]))))
	f = a0 ^ H<<(uint(ap)%32)
	goto b
d:
	if d <= 0 {
		goto E
	}
	Y = 0
	if d != 1 {
		goto F
	}
	af = g
	B = Y
G:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ag = 8
	aV = int32(*(*uint16)(unsafe.Add(a, uint32((aU^int32(uint32(B&65280)>>(uint(ag)%32)))<<1)+uint32(_consts[40]))))
	f = aV ^ B<<(uint(ag)%32)
	goto b
H:
	if i^-1+d == e {
		goto d
	}
	if e != 0 {
		goto A
	}
	goto d
e:
	if d == i {
		goto m
	}
	N = i + 1
	if d <= N {
		goto d
	}
	e = 0
I:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e+(g+N)))))
	if aL == 125 {
		goto H
	}
	O = e + 1
	if i^-1+d != O {
		e = O
		goto I
	}
	goto d
n:
	f = 0
	goto b
o:
	l = g
	Q = d & 2147483646
	u = P
J:
	v = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l+v))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	R = 65280
	n = 8
	S = int32(*(*uint16)(unsafe.Add(a, uint32((aN^int32(uint32(u&R)>>(uint(n)%32)))<<(uint(v)%32))+uint32(_consts[40]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32((aM^int32(uint32((S^u<<(uint(n)%32))&R)>>(uint(n)%32)))<<(uint(v)%32))+uint32(_consts[40]))))
	w = aO ^ S<<(uint(n)%32)
	T = 2
	U = l + T
	V = Q - T
	if V != 0 {
		l = U
		Q = V
		u = w
		goto J
	}
	if d&1 == 0 {
		f = w
		goto b
	}
	W = U
	x = w
	goto p
E:
	f = 0
	goto b
F:
	o = g
	Z = d & 2147483646
	y = Y
K:
	z = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o+z))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aa = 65280
	p = 8
	ab = int32(*(*uint16)(unsafe.Add(a, uint32((aS^int32(uint32(y&aa)>>(uint(p)%32)))<<(uint(z)%32))+uint32(_consts[40]))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32((aR^int32(uint32((ab^y<<(uint(p)%32))&aa)>>(uint(p)%32)))<<(uint(z)%32))+uint32(_consts[40]))))
	A = aT ^ ab<<(uint(p)%32)
	ac = 2
	ad = o + ac
	ae = Z - ac
	if ae != 0 {
		o = ad
		Z = ae
		y = A
		goto K
	}
	if d&1 == 0 {
		f = A
		goto b
	}
	af = ad
	B = A
	goto G
B:
	f = 0
	goto b
C:
	C = ah
	aj = e & 2147483646
	D = ai
L:
	E = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(C+E))))
	ak = 65280
	q = 8
	al = int32(*(*uint16)(unsafe.Add(a, uint32((aW^int32(uint32(D&ak)>>(uint(q)%32)))<<(uint(E)%32))+uint32(_consts[40]))))
	am = 2
	F = C + am
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((al^D<<(uint(q)%32))&ak)>>(uint(q)%32))^aX)<<(uint(E)%32))+uint32(_consts[40]))))
	G = aY ^ al<<(uint(q)%32)
	an = aj - am
	if an != 0 {
		C = F
		aj = an
		D = G
		goto L
	}
	if e&1 == 0 {
		f = G
		goto b
	}
	ao = F
	H = G
	goto D
q:
	a2 = Fn5478(m, aq, c+-8, c+-20)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ar = base.B2i32(a2 == 0)
	goto r
t:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if a5 == 0 {
		I = r
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(as)))
	at = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		I = r
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	I = bL
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	av = I
	goto u
v:
	bj = *(*int32)(unsafe.Add(a, _consts[42]))
	bk = Fn9987(m, bj, 8885716, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if s != 0 {
		goto M
	}
N:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9443(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
M:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9443(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto N
w:
	bs = *(*int32)(unsafe.Add(a, _consts[42]))
	bt = Fn9987(m, bs, 8800074, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if s != 0 {
		goto O
	}
P:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9443(m, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
O:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9443(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto P
x:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9443(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto y
z:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9443(m, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, az, b, p, aA, aB, aC, d, aD, z, aE, A, e, U, V, B int32
	var f, C, g, D, aF, aG, E, W, X, Y, q, r, aH, aI, aJ, Z int32
	var aa, F, h, G, i, H, aK, aL, I, ab, ac, ad, s, t, aM, aN int32
	var aO, j, ae, af, J, k, K, l, L, aP, aQ, N, ag, ah, ai, u int32
	var v, aR, aS, aT, aj, ak, O, n, P, o, Q, aU, aV, R, al, am int32
	var an, w, x, aW, aX, aY, ao, ap, aZ, a0, aq, ar, a1, as, S, T int32
	var at, a2, au, a3, a4, a5, a6, a7, av, a8, a9, aw, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, c, bl, bm, bn, ax, bo, ay, bp, bq int32
	var br int32
	_ = be
	y = 0
	az = m.G0
	b = az - 80
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 56
	aB = Fn9565(m, aA, 8496102, b+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == -1 {
		goto m
	}
	d = p - 83312
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z = Fn5842(m, d, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if z < 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	switch A - 4 {
	case 0:
		goto o
	default:
	case 3:
		goto p
	}
g:
	ar = 0
	Fn8929(m, ar, 2, 8893080, ar)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 80
	return
a:
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch a2 - 2 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	Fn9522(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	S = as
	T = 4228
	at = 43
	goto h
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+120)))
	if a0 == 1 {
		goto s
	}
	aq = 36
t:
	S = ao
	T = ap
	at = aq
	goto h
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ae = 8823522
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if af != 0 {
		goto u
	}
	ai = ae
v:
	u = ai
	v = 0
c:
	aR = Fn27873(m, v)
	a = m.M
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aT = Fn27873(m, aS)
	a = m.M
	if aR-aT == 0 {
		as = j
		goto i
	}
	aj = 8823530
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ak != 0 {
		goto w
	}
	an = aj
x:
	w = an
	x = 0
d:
	aW = Fn27873(m, x)
	a = m.M
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aY = Fn27873(m, aX)
	a = m.M
	if aW-aY != 0 {
		goto g
	}
	ao = j
	ap = 4220
	goto j
o:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = 8443368
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if V != 0 {
		goto y
	}
	Y = U
z:
	q = Y
	r = 0
e:
	aH = Fn27873(m, r)
	a = m.M
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aJ = Fn27873(m, aI)
	a = m.M
	if aH-aJ == 0 {
		ao = e
		ap = 4255
		goto j
	}
	Z = 8711526
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aa != 0 {
		goto A
	}
	ad = Z
B:
	s = ad
	t = 0
f:
	aM = Fn27873(m, t)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aO = Fn27873(m, aN)
	a = m.M
	if aM-aO != 0 {
		goto g
	}
	as = e
	goto i
y:
	B = e + 1
	f = U
	C = 3
	g = V
C:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if D == 0 {
		q = f
		r = g
		goto e
	}
	if C == 0 {
		q = f
		r = g
		goto e
	}
	if g != D {
		goto D
	}
E:
	E = 1
	W = f + E
	X = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if X != 0 {
		B = B + E
		f = W
		C = C - E
		g = X
		goto C
	}
	Y = W
	goto z
D:
	aF = Fn27873(m, g)
	a = m.M
	aG = Fn27873(m, D)
	a = m.M
	if aF != aG {
		q = f
		r = g
		goto e
	}
	goto E
A:
	F = e + 1
	h = Z
	G = 3
	i = aa
F:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if H == 0 {
		s = h
		t = i
		goto f
	}
	if G == 0 {
		s = h
		t = i
		goto f
	}
	if i != H {
		goto G
	}
H:
	I = 1
	ab = h + I
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ac != 0 {
		F = F + I
		h = ab
		G = G - I
		i = ac
		goto F
	}
	ad = ab
	goto B
G:
	aK = Fn27873(m, i)
	a = m.M
	aL = Fn27873(m, H)
	a = m.M
	if aK != aL {
		s = h
		t = i
		goto f
	}
	goto H
u:
	J = j + 1
	k = ae
	K = 6
	l = af
I:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if L == 0 {
		u = k
		v = l
		goto c
	}
	if K == 0 {
		u = k
		v = l
		goto c
	}
	if l != L {
		goto J
	}
K:
	N = 1
	ag = k + N
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ah != 0 {
		J = J + N
		k = ag
		K = K - N
		l = ah
		goto I
	}
	ai = ag
	goto v
J:
	aP = Fn27873(m, l)
	a = m.M
	aQ = Fn27873(m, L)
	a = m.M
	if aP != aQ {
		u = k
		v = l
		goto c
	}
	goto K
w:
	O = j + 1
	n = aj
	P = 6
	o = ak
L:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Q == 0 {
		w = n
		x = o
		goto d
	}
	if P == 0 {
		w = n
		x = o
		goto d
	}
	if o != Q {
		goto M
	}
N:
	R = 1
	al = n + R
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if am != 0 {
		O = O + R
		n = al
		P = P - R
		o = am
		goto L
	}
	an = al
	goto x
M:
	aU = Fn27873(m, o)
	a = m.M
	aV = Fn27873(m, Q)
	a = m.M
	if aU != aV {
		w = n
		x = o
		goto d
	}
	goto N
s:
	aq = 43
	goto t
k:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bb = Fn5914(m, d, z, ba, aw, at)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb < 0 {
		goto O
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+120)))
	if bj != 1 {
		goto P
	}
	c = Fn9464(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bn)
	ax = p - 17756
	bo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bo == 0 {
		goto Q
	}
	ay = p - 17752
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
l:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9443(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	av = 0
	a8 = Fn5476(m, av, av, b+76, 9025977, 8514543, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aw = a8
	goto k
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	au = 0
	a3 = Fn5476(m, au, au, b+76, 9025977, 8580701, b+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aw = a3
	goto k
O:
	bd = *(*int32)(unsafe.Add(a, _consts[42]))
	be = Fn9987(m, bd, 8852227, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9443(m, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
P:
	m.T0[T].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, d, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto l
Q:
	*(*int32)(unsafe.Add(a, uint32(ax))) = c
	*(*int32)(unsafe.Add(a, uint32(p-17752))) = c
	goto l
}
func Fn5931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, X, Y, w, Z, c, f, aa, ab, x, y, d, e, z, A, p int32
	var q, r, s, B, C, D, j, k, ac, ad, E, F, ae, i, t, G int32
	var g, af, ag, ah, H, I, J, h, K, ai, aj, ak, L, al, N, am int32
	var O, P, l, an, ao, Q, u, n, ap, R, S, b, aq, ar, T, as int32
	var at, au, av, aw, ax, ay, v, az, aA, aB, U, V, aC int32
	var aD, W int64
	_ = ac
	o = l0 + 16
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	Y = *(*int32)(unsafe.Add(a, uint32(o+X<<2)))
	w = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	if w != 0 {
		goto g
	}
	c = 1
h:
	f = Fn9490(m, c<<2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if c <= 0 {
		goto i
	}
	x = c & 7
	y = 0
	if 8 <= uint32(c) {
		goto j
	}
	q = y
k:
	r = f + q<<2
	s = q
	B = x
l:
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	C = 1
	D = B - C
	if D != 0 {
		r = r + 4
		s = s + C
		B = D
		goto l
	}
m:
	if c != 1 {
		goto n
	}
o:
	i = f
	t = 0
	G = c
p:
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	if l3 != 0 {
		goto q
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	H = *(*int32)(unsafe.Add(a, uint32(o+ah<<2)))
	if g == 0 {
		goto r
	}
	I = H
	J = f + t<<2
s:
	h = *(*int32)(unsafe.Add(a, uint32(I)+40))
	if h == 0 {
		goto a
	}
	K = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ai&4 != 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+(am|g)<<2)))
	if O == -1 {
		u = K
		goto c
	}
	P = O
u:
	l = P + N
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if an != g {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ao != 0 {
		goto d
	}
	n = l
e:
	if n == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	R = ap
	S = J
v:
	b = *(*int32)(unsafe.Add(a, uint32(R)))
	if b == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if aq == 0 {
		goto f
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	if ar != 0 {
		goto f
	}
	T = Fn5915(m, b, 9351785, 18)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(base.B2i32(T == 0))
	if T != 0 {
		goto a
	}
f:
	at = Fn5550(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if av == 0 {
		goto a
	}
	aw = Fn5448(m, b, 0, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	v = Fn9245(m, ay, l1, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if 0 < v {
		goto w
	}
x:
	if l2 != v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = b
	Fn9443(m, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	return 0
g:
	Z = *(*int32)(unsafe.Add(a, uint32(w)+24))
	c = Z + 1
	goto h
b:
	return 0
i:
	Fn9443(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	return -1
j:
	d = f
	e = y
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d+28))) = e + 7
	*(*int32)(unsafe.Add(a, uint32(d+24))) = e + 6
	*(*int32)(unsafe.Add(a, uint32(d+20))) = e + 5
	z = 4
	*(*int32)(unsafe.Add(a, uint32(d+16))) = e + z
	*(*int32)(unsafe.Add(a, uint32(d+12))) = e + 3
	A = 8
	*(*int32)(unsafe.Add(a, uint32(d+A))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(d+z))) = e + 1
	p = e + A
	if p != c&2147483640 {
		d = d + 32
		e = p
		goto y
	}
	if x == 0 {
		goto m
	}
	q = p
	goto k
n:
	j = c
	k = c<<2 + f - 4
z:
	ac = 25712360
	aD = *(*int64)(unsafe.Add(a, _consts[41]))
	W = aD*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[41])) = W
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	E = 2
	F = f + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(W)>>33))), float64(4.656612873077393e-10)), base.F64_convert_i32_u(j)))<<(uint(E)%32)
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	if uint32(E) < uint32(j) {
		j = j - 1
		k = k - 4
		goto z
	}
	goto o
A:
	Fn9443(m, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	return -1
a:
	U = 1
	V = G - U
	if V != 0 {
		i = i + 4
		t = t + U
		G = V
		goto p
	}
	goto A
q:
	if g == 0 {
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))))
	ag = *(*int32)(unsafe.Add(a, uint32(o+af<<2)))
	I = ag
	J = i
	goto s
r:
	R = H
	S = i
	goto v
c:
	n = u
	goto e
t:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(g) < uint32(aj) {
		goto B
	}
C:
	n = 0
	goto e
B:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = ak + g<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if al != 0 {
		u = L
		goto c
	}
	goto C
D:
	u = K
	goto c
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Q != -1 {
		P = Q
		goto u
	}
	goto D
w:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA + v
	goto x
}
func Fn6672(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, e, L, N, O, P, t, Q, u, R, S, v, T, U, V int32
	var W, w, X, Y, j, Z, k, aa, l, ab, ac, ad, i, x, ae, y int32
	var n, af, o, z, p, ag, q, ah, ai, A, aj, B, C, D, ak, al int32
	var am, an, ao, E, ap, aq, r, ar, as, at, s, au, av, c, d, aw int32
	var ax, ay, f, az, aA, g, aB, F, G, H, I, aC, aD, aE, h, aF int32
	var J int32
	_, _, _ = R, ab, ah
	K = m.G0
	b = K - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != 0 {
		goto e
	}
	O = Fn8040(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	t = e - 32
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q & 16842751
	u = 2
	R = Fn11745(m, b, u, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(v)+12))
	U = 14968
	*(*uint16)(unsafe.Add(a, uint32(v+T)+16)) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 2
	Fn8035(m, b, b+16, b+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if X&w == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == 0 {
		q = u
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = af
	z = n
h:
	p = o + 2
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(p) < uint32(ag) {
		B = o
		C = p
		D = z
		goto i
	}
	q = p
g:
	ah = Fn11745(m, b, q, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = aj
	C = q
	D = A
i:
	ak = 14957
	*(*uint16)(unsafe.Add(a, uint32(B+D)+16)) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = C
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(am) {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if E != 0 {
		r = E
		goto c
	}
	ap = Fn11542(m, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = ap
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	Fn8035(m, b, b+32, b+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8042(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, _consts[45]))
	h = aE
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aF&64 != 0 {
		goto l
	}
	J = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
n:
	m.G0 = b + 48
	return
e:
	Fn9528(m)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto n
	}
a:
	return
f:
	Fn8035(m, b, e-56, b+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto o
	}
	l = w
p:
	ab = Fn11745(m, b, l, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	i = l
	x = ad
q:
	ae = 59
	*(*uint8)(unsafe.Add(a, uint32(i+x+15))) = uint8(ae)
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	o = i
	z = y
	goto h
o:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(k) < uint32(aa) {
		i = k
		x = j
		goto q
	}
	l = k
	goto p
j:
	an = Fn11503(m, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = an
	goto c
k:
	au = *(*int32)(unsafe.Add(a, uint32(s)+12))
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(s+au)+16)) = uint8(av)
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aw) <= uint32(d) {
		goto r
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ax&64 != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay != 1 {
		goto d
	}
	f = Fn9495(m, c, 1, d, 24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aA & -513
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	h = f
	goto b
r:
	h = c
	goto b
d:
	g = Fn9490(m, d&-8+24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) < uint32(F) {
		goto s
	}
	G = F
t:
	H = G + 1
	if H != 0 {
		goto u
	}
v:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aC&64 == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	h = g
	goto b
s:
	G = d
	goto t
u:
	I = 16
	base.MemoryCopy(m, g+I, c+I, H)
	goto v
w:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aD - 1
	goto x
l:
	J = 6
	goto m
}
func Fn7385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, b, aa, v, f, g, w, ab, x, e, c, ac, h, ad, i, ae int32
	var af, y, ag, z, ah, ai, n, o, aj, A, p, B, j, k, ak, C int32
	var al, am, D, q, E, r, s, F, an, G, ao, H, ap, I, aq, J int32
	var ar, K, t, L, as, N, d, O, P, at, Q, R, au, av, aw, S int32
	var ax, ay, az, aA, aB, T, aC, aD, u, U, V, W, aE, X, aF, aG int32
	var aH, aI, Y, aJ, aK, aL, aM, aN, aO, aP, aQ, l int32
	_, _, _, _, _, _ = ag, ah, aA, aC, aF, aH
	Z = m.G0
	b = Z - 192
	m.G0 = b
	if l1 == 1 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, _consts[46]))
	N = 0
	d = as
j:
	O = 47
	P = Fn28014(m, l0, O)
	a = m.M
	at = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if at == O {
		goto k
	}
	Q = 0
l:
	if Q != 0 {
		goto m
	}
	S = -1
	if d == 0 {
		l = S
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ax == 0 {
		l = S
		goto b
	}
	ay = Fn28022(m, d)
	a = m.M
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+d-1))))
	if az == 47 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 47
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	T = 0
	aC = Fn11852(m, b+188, T, 8559870, b+176)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	u = T
e:
	U = 2
	if l1 == U {
		goto o
	}
	V = 32
p:
	W = Fn9499(m, 8937226)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if u != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 47
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	aH = Fn11852(m, b+188, 0, 8633289, b+144)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
f:
	Y = Fn9499(m, 8937226)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = Y
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	Fn8929(m, 0, V, 9250674, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn9443(m, X)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn9443(m, W)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn9443(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn9443(m, Y)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
r:
	l = -1
b:
	m.G0 = b + 192
	return l
i:
	aa = Fn28022(m, l0)
	a = m.M
	v = Fn28010(m, l0, 47, aa+1)
	a = m.M
	if v != 0 {
		goto s
	}
	f = l0
t:
	g = Fn28022(m, f)
	a = m.M
	if 4 <= uint32(g) {
		goto u
	}
	e = g
v:
	c = Fn9490(m, e&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	if e != 0 {
		goto w
	}
x:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(ad)
	if e != 0 {
		goto y
	}
z:
	ag = 25637252
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		goto A
	}
	n = z
B:
	o = *(*int32)(unsafe.Add(a, _consts[47]))
	aj = *(*int32)(unsafe.Add(a, _consts[48]))
	A = *(*int32)(unsafe.Add(a, uint32(o+(aj|n)<<2)))
	if A == -1 {
		goto C
	}
	p = A + o
	B = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if B == c {
		r = p
		goto g
	}
	j = p
	k = B
D:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ak != n {
		goto c
	}
	if k == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != al {
		goto c
	}
	am = Fn28009(m, k+16, c+16, C)
	a = m.M
	if am == 0 {
		r = j
		goto g
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if D == -1 {
		goto E
	}
	q = D + o
	E = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if E != c {
		j = q
		k = E
		goto D
	}
	r = q
g:
	s = r
h:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F&64 != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto d
	}
	if F&128 != 0 {
		goto F
	}
	Fn9443(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	H = 0
	if s != 0 {
		l = H
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, _consts[49]))
	I = Fn11258(m, ap, 8594747, 13)
	a = m.M
	if I != 0 {
		goto G
	}
	t = 0
H:
	if t != 0 {
		goto I
	}
	L = 0
J:
	N = H
	d = L
	goto j
s:
	f = v + 1
	goto t
u:
	w = g - 3
	ab = Fn28015(m, w+f, 8633295)
	a = m.M
	if ab != 0 {
		goto K
	}
	x = w
L:
	e = x
	goto v
K:
	x = g
	goto L
a:
	return 0
w:
	base.MemoryCopy(m, h, f, e)
	goto x
y:
	i = h
M:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[50]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(af)
	y = i + 1
	if uint32(y) < uint32(h+e) {
		i = y
		goto M
	}
	goto z
A:
	ah = Fn11774(m, c)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = ai
	goto B
C:
	s = 0
	goto h
E:
	s = 0
	goto h
F:
	Fn28045(m, c)
	a = m.M
	goto d
G:
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(aq+20)))
	ar = *(*int32)(unsafe.Add(a, _consts[45]))
	if J != 0 {
		goto N
	}
	K = ar
O:
	t = K
	goto H
N:
	K = J
	goto O
I:
	L = t + 16
	goto J
k:
	Q = P
	goto l
m:
	if l1 == 2 {
		goto P
	}
	av = Fn9499(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = av
	u = N
	goto e
P:
	R = 0
	Fn8929(m, R, 2, 8824213, R)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto r
n:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	aA = Fn11852(m, b+188, 0, 8559703, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	u = 1
	goto e
o:
	V = U
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	aF = Fn11852(m, b+188, 0, 8633281, b+128)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7840(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, R, j, w, x, S, o, T, U, y, z, V, b, p, W, A int32
	var B, X, C, D, E, F, G, H, Y, I, q, r, J, e, K, Z int32
	var k, aa, L, ab, ac, l, ad, ae, s, af, f, n, t, u, N, O int32
	var ag, d, c, h, ah, ai, aj, g, ak, P, al, i, am, Q int32
	v = 0
	R = m.G0
	j = R - 256
	m.G0 = j
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-3) <= 4294967293 {
		goto g
	}
	o = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto h
	}
	y = 1
	z = Fn9547(m, o, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if z == 0 {
		C = o
		D = y
		goto i
	}
	b = z
j:
	if w == 1 {
		goto d
	}
	p = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W == 6 {
		goto k
	}
	A = 2
	B = Fn9547(m, p, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if B != 0 {
		q = B
		goto e
	}
	C = p
	D = A
i:
	E = 9
	F = C
	G = D
	H = 4
l:
	Fn9530(m, E, G, 0, H, F)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
m:
	m.G0 = j + 256
	return
a:
	h = c - 16
	if h == d {
		goto n
	}
	if c == 16 {
		goto o
	}
	g = Fn9490(m, h&-8+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	if h != 0 {
		goto p
	}
q:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c))) = uint8(al)
	i = g
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if am&64 != 0 {
		goto r
	}
	Q = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	goto m
t:
	d = f
	c = n + 16
	goto a
u:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = ag
	c = s + 16
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto v
	}
	n = f
	t = f + 16
w:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n+(b+15)))))
	if 32 < uint32(u) {
		d = f
		c = t
		goto a
	}
	if u&59 == 9 {
		goto f
	}
	switch u {
	case 0, 10, 11, 12, 32:
		goto f
	default:
		goto t
	}
e:
	r = 16
	J = q + r
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if K == 1 {
		goto x
	}
	Fn7836(m, J, K, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if e == 0 {
		goto y
	}
	l = e
z:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+(b+15)))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j+ad))))
	if ae != 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = af
	c = l + 16
	goto a
k:
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if I == 0 {
		goto d
	}
	q = I
	goto e
g:
	x = 1
	Fn9529(m, x, 2)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		E = x
		F = v
		G = v
		H = 0
		goto l
	}
b:
	return
h:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	b = U
	goto j
x:
	if e == 0 {
		d = e
		c = r
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	k = e
B:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k+(b+15)))))
	if Z != aa {
		d = e
		c = k + 16
		goto a
	}
	L = k - 1
	if L != 0 {
		k = L
		goto B
	}
	d = e
	c = r
	goto a
y:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = ac
	c = e + 16
	goto a
A:
	s = l - 1
	if s != 0 {
		l = s
		goto z
	}
	goto u
v:
	d = 0
	c = 16
	goto a
C:
	d = f
	c = 16
	goto a
f:
	N = 1
	O = n - N
	if O != 0 {
		n = O
		t = t - N
		goto w
	}
	goto C
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ah&64 == 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = ai + 1
		i = b
		goto c
	}
	i = b
	goto c
o:
	aj = *(*int32)(unsafe.Add(a, _consts[45]))
	i = aj
	goto c
p:
	P = 16
	base.MemoryCopy(m, g+P, b+P, h)
	goto q
r:
	Q = 6
	goto s
}
func Fn7868(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aB, b, u, aC, B, aD, aE, aF, X, aG, Y, Z, aH, aI, v, o int32
	var w, aJ, C, aK, aL, aM, aa, aN, ab, aO, aP, x, j, ac, p, h int32
	var e, c, aQ, aR, D, ad, ae, af, aS, ag, aT, E, q, aU, F, G int32
	var H, ah, ai, aj, I, ak, J, al, K, aV, d, am, f, L, g, an int32
	var ao, ap, k, N, y, aW, l, aq, aX, aY, ar, aZ, as, O, P, Q int32
	var R, at, a0, S, au, T, i, r, a1, a2, av, aw, a3, a4, ax, n int32
	var U, a5, z, V, s, t, a6, ay, a7, A, az, aA, a8, W, a9 int32
	aB = m.G0
	b = aB - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aC == 6 {
		v = l1
		o = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	if B&65280 != 0 {
		goto j
	}
	X = B
k:
	if X&255 == 6 {
		goto l
	}
	Y = b + 16
	Z = Fn9559(m, Y, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if Z != 0 {
		v = Y
		o = Z
		goto d
	}
	Fn9535(m, 1, 4, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	az = b + 16
	aA = l2
m:
	Fn11805(m, az)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	W = aA
n:
	if W == b {
		goto o
	}
f:
	m.G0 = b + 32
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aJ == 6 {
		x = l2
		j = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	if C&65280 != 0 {
		goto p
	}
	aa = C
q:
	if aa&255 == 6 {
		goto r
	}
	ab = Fn9559(m, b, 2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ab != 0 {
		x = b
		j = ab
		goto e
	}
	Fn9535(m, 2, 4, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	A = b
g:
	if v != b+16 {
		W = A
		goto n
	}
	az = v
	aA = A
	goto m
j:
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aE + 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	X = aF
	goto k
l:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = b + 16
	o = aG
	goto d
a:
	return
e:
	ac = 16
	p = j + ac
	h = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e = o + ac
	c = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch c {
	case 0:
		z = e
		V = h
		goto h
	case 1:
		goto s
	default:
	}
	if uint32(h) < uint32(c) {
		goto b
	}
	D = h + e
	if base.B2i32(1023 < uint32(h))&base.B2i32(9 <= uint32(c)) == 0 {
		goto t
	}
	K = 0
	aV = m.G0
	d = aV - 1024
	m.G0 = d
	am = c - 1
	if uint32(D-e) <= uint32(am) {
		goto u
	}
	f = c + 1
	L = -1024
v:
	g = d + L
	*(*int32)(unsafe.Add(a, uint32(g+1052))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1048))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1044))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1040))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1036))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1032))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1028))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1024))) = f
	an = L + 32
	if an != 0 {
		L = an
		goto v
	}
	ao = 3
	ap = c & ao
	if uint32(ao) <= uint32(am) {
		goto w
	}
	P = K
x:
	Q = c - P
	R = p + P
	at = ap
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*int32)(unsafe.Add(a, uint32(d+a0<<2))) = Q
	S = 1
	au = at - S
	if au != 0 {
		Q = Q - S
		R = R + S
		at = au
		goto y
	}
z:
	T = D - c
	if uint32(T) < uint32(e) {
		goto A
	}
	i = e
B:
	r = 0
C:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+r))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+r))))
	if a1 != a2 {
		goto D
	}
	av = r + 1
	if c != av {
		r = av
		goto C
	}
	n = i
c:
	m.G0 = d + 1024
	U = n
E:
	if U == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	z = U
	V = a5
h:
	s = e - z + V
	t = Fn9490(m, s&-8+24)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	ay = t + 16
	if s != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(s+ay))) = uint8(a7)
	A = x
	goto g
p:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aL + 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aa = aM
	goto q
r:
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	x = b
	j = aN
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	A = x
	goto g
s:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	aR = Fn28008(m, e, aQ, h)
	a = m.M
	U = aR
	goto E
t:
	if h-c < 0 {
		goto b
	}
	ad = c - 2
	ae = D - c
	af = 1
	aS = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	ag = c - af
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p+ag))))
	E = e
H:
	q = Fn28008(m, E, aS, ae+af-E)
	a = m.M
	if q == 0 {
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q+ag))))
	if aU == aT {
		goto I
	}
J:
	al = q + 1
	if uint32(al) <= uint32(ae) {
		E = al
		goto H
	}
	goto b
I:
	F = 0
	if ad == F {
		J = F
		goto i
	}
	G = j + 17
	H = q + 1
	ah = ad
K:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ai == aj {
		goto L
	}
	J = ai - aj
i:
	if J == 0 {
		z = q
		V = h
		goto h
	}
	goto J
L:
	I = 1
	ak = ah - I
	if ak != 0 {
		G = G + I
		H = H + I
		ah = ak
		goto K
	}
	J = F
	goto i
u:
	n = K
	goto c
w:
	k = c
	N = K
M:
	y = p + N
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	l = 2
	*(*int32)(unsafe.Add(a, uint32(d+aW<<(uint(l)%32)))) = k
	aq = 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y+aq))))
	*(*int32)(unsafe.Add(a, uint32(d+aX<<(uint(l)%32)))) = k - aq
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(y+l))))
	*(*int32)(unsafe.Add(a, uint32(d+aY<<(uint(l)%32)))) = k - l
	ar = 3
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(y+ar))))
	*(*int32)(unsafe.Add(a, uint32(d+aZ<<(uint(l)%32)))) = k - ar
	as = 4
	O = N + as
	if c&-4 != O {
		k = k - as
		N = O
		goto M
	}
	if ap == 0 {
		goto z
	}
	P = O
	goto x
A:
	n = 0
	goto c
N:
	n = aw
	goto c
D:
	if c == r {
		goto O
	}
	aw = 0
	if i == T {
		n = aw
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+c))))
	a4 = *(*int32)(unsafe.Add(a, uint32(d+a3<<2)))
	ax = i + a4
	if uint32(ax) <= uint32(T) {
		i = ax
		goto B
	}
	goto N
O:
	n = i
	goto c
F:
	base.MemoryCopy(m, ay, z, s)
	goto G
o:
	Fn11805(m, W)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn9070(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, G, b, H, I, J, j, k, n, K, o, d, e, L, p, N int32
	var O, P, Q, R, S, q, r, T, f, s, t, u, U, g, V, c int32
	var h, W, v, X, Y, Z, aa, ab, ac, w, x, ad, l, y, z, A int32
	var B, ae, C, af, ag, ah, ai, aj, ak, al, am, an, D, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, E, aA, F, aB, aC int32
	_, _, _, _ = ah, al, as, ax
	i = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	if l1 == i {
		goto g
	}
h:
	I = Fn11261(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	j = *(*int32)(unsafe.Add(a, _consts[51]))
	if j != 0 {
		goto i
	}
	if l0 == 0 {
		goto j
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if T == 0 {
		goto k
	}
	f = l0
	s = i
l:
	t = 43
	u = Fn28014(m, f, t)
	a = m.M
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if U == t {
		goto m
	}
	g = 0
n:
	if g != 0 {
		goto o
	}
	V = Fn28022(m, f)
	a = m.M
	c = V
p:
	h = Fn9490(m, c&-8+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	v = h + 16
	if c != 0 {
		goto q
	}
r:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c+v))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Z = Fn11308(m, Y, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto s
	}
c:
	w = 1
	x = s + w
	if g != 0 {
		f = g + w
		s = x
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, _consts[51]))
	l = ad
	y = x
t:
	if l != 0 {
		A = l
		goto d
	}
	z = y
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
e:
	if l1 == 0 {
		goto f
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if an != 7 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ao + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, _consts[52]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+200))
	as = Fn11293(m, ap, ar, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, _consts[52]))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+204))
	ax = Fn11293(m, au, aw, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
f:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if az == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aA - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
g:
	H = *(*int32)(unsafe.Add(a, _consts[51]))
	if H == 0 {
		goto b
	}
	goto h
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ae + 1
	C = 25638224
	af = *(*int32)(unsafe.Add(a, _consts[52]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+200))
	ah = Fn11293(m, C, ag, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[52]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+204))
	al = Fn11293(m, C, ak, b+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto e
i:
	if j <= 0 {
		A = j
		goto d
	}
	k = 0
	n = i
v:
	K = *(*int32)(unsafe.Add(a, _consts[53]))
	o = *(*int32)(unsafe.Add(a, uint32(K+k)))
	d = Fn28022(m, o)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto w
	}
x:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	P = Fn11308(m, O, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto y
	}
z:
	q = n + 1
	r = *(*int32)(unsafe.Add(a, _consts[51]))
	if q < r {
		k = k + 4
		n = q
		goto v
	}
	l = r
	y = 0
	goto t
w:
	base.MemoryCopy(m, p, o, d)
	goto x
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto z
k:
	z = i
	goto u
m:
	g = u
	goto n
o:
	c = g - f
	goto p
q:
	base.MemoryCopy(m, v, f, c)
	goto r
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, ac, ad, r, ae, af, ag, ah, C, ai, aj, ak, j, al, D, k int32
	var E, am, s, an, F, ao, G, H, t, ap, g, I, aq, J, ar, as int32
	var f, d, at, e, u, l, v, K, L, au, w, N, av, O, aw, n int32
	var ax, P, ay, Q, R, az, aA, h, aB, aC, S, aD, aE, T, aF, aG int32
	var aH, U, V, aI, aJ, x, y, aK, W, z, X, o, p, aL, Y, aM int32
	var aN, Z, A, aa, B, q, aO, ab, aP, i, aQ, aR, aS, b int32
	var aT, aU, aV, aW, aX, aY, aZ, a0 int64
	_ = aI
	c = -1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch ac - 7 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		b = c
	case 4:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	}
a:
	return b
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = l1 + 19
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if aq^1852991844|(ar^1701667182) == 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	if aG^1600745065|(aH^1952802655) != 0 {
		b = c
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[49]))
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto o
	}
	x = V
p:
	y = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = *(*int32)(unsafe.Add(a, uint32(y+(aK|x)<<2)))
	if W == -1 {
		goto q
	}
	z = W + y
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X == l2 {
		B = z
		goto f
	}
	o = z
	p = X
r:
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aL != x {
		goto e
	}
	if p == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if Y != aM {
		goto e
	}
	aN = Fn28009(m, p+16, l2+16, Y)
	a = m.M
	if aN == 0 {
		B = o
		goto f
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if Z == -1 {
		goto s
	}
	A = Z + y
	aa = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if aa != l2 {
		o = A
		p = aa
		goto r
	}
	B = A
f:
	q = B
g:
	if q == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+36)))
	if aP != 4 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if i != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	aS = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aS
	b = 0
	goto a
j:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if aZ != 8389750308618530659 {
		b = c
		goto a
	}
	j = 0
	al = *(*int32)(unsafe.Add(a, _consts[54]))
	D = Fn11331(m, al, l2)
	a = m.M
	if D != 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if H&-2 != 4 {
		g = j
		goto b
	}
	t = Fn9953(m, l2+16, H)
	a = m.M
	if t == 0 {
		g = j
		goto b
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(t)))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	g = 1
b:
	I = g
w:
	return I - 1
m:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aY = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	if aX^8028074728750348389|(aY^7234298746084548462) != 0 {
		b = c
		goto a
	}
	C = Fn11259(m, 25637252, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if C == 0 {
		goto x
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C)+76)))
	if ak != 1 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	return 0
h:
	ad = *(*int32)(unsafe.Add(a, _consts[55]))
	r = Fn11259(m, ad, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if r == 0 {
		b = c
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if af != 1 {
		b = c
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)+60))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+76)))
	if ah != 1 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	return 0
k:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aW = *(*int64)(unsafe.Add(a, uint32(l1+19)))
	if aV^7020105084698588009|(aW^7308324465885864291) != 0 {
		b = c
		goto a
	}
	goto h
l:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int64)(unsafe.Add(a, uint32(l1+23)))
	if aT^7957695015192261990|(aU^8319401308488818542) == 0 {
		goto h
	}
	b = c
	goto a
c:
	return 0
x:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aj != 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	return 0
v:
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if E&5 != 1 {
		g = j
		goto b
	}
	if E&2 != 0 {
		goto y
	}
z:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	if F&65280 == 0 {
		g = 1
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + G
	I = G
	goto w
y:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if am&16 != 0 {
		g = j
		goto b
	}
	goto z
n:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if as != 47 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	d = Fn9490(m, f&-8+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if f != 0 {
		goto A
	}
B:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(f+e))) = uint8(u)
	if f == u {
		goto C
	}
	l = e + f
	v = u
D:
	K = v + (l - 1)
	if uint32(K) < uint32(e) {
		goto E
	}
	L = v - 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if au == 47 {
		v = L
		goto D
	}
	w = L
F:
	N = w + (l - 1)
	if uint32(N) < uint32(e) {
		goto G
	}
	O = w - 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aw != 47 {
		w = O
		goto F
	}
	n = O
H:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n+l))))
	if ax != 47 {
		goto I
	}
	P = n - 1
	if uint32(e) <= uint32(l+P) {
		n = P
		goto H
	}
	ay = 47
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ay)
	h = 1
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aB == 47 {
		goto J
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aD&64 != 0 {
		b = c
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aE - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		b = c
		goto a
	}
	Fn9443(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	return -1
A:
	base.MemoryCopy(m, e, l2+16, f)
	goto B
C:
	h = 0
	goto d
E:
	aA = 47
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aA)
	h = 1
	goto d
G:
	av = 46
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(av)
	h = 1
	goto d
I:
	Q = f + n
	R = 1
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+e+R))) = uint8(az)
	h = Q + R
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aC&64 != 0 {
		goto K
	}
	S = 262
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	return 0
K:
	S = 6
	goto L
o:
	aI = Fn11774(m, l2)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = aJ
	goto p
q:
	q = 0
	goto g
s:
	q = 0
	goto g
t:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aO != 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aQ&64 == 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = aR + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	return 0
}
func Fn9454(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, N, c, g, b, O, P, v, w, Q, R, h, x, S, i, T int32
	var U, V, y, j, k, l, z, A, B, C, W, X, Y, Z, aa, ab int32
	var ac, D, ad, ae, af, E, ag, f, ah, ai, aj, n, F, G, e, o int32
	var ak, al, p, H, am, an, d, q, ao, r, ap, s, I, J, K, L int32
	var t, aq, ar, as int32
	_, _ = Q, aa
	u = 0
	N = m.G0
	c = N - 48
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[58]))
	b = (l1 + g - 1) & (u - g)
	if uint32(b) < uint32(l1) {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if base.B2i32(uint32(w) <= uint32(v))&base.B2i32(uint32(b) <= uint32(v-w)) != 0 {
		goto b
	}
	Q = Fn9444(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if base.B2i32(x&1 == 0)&base.B2i32(uint32(S-i) < uint32(b)) != 0 {
		goto g
	}
	if base.B2i32(uint32(b) <= uint32(h-i))&base.B2i32(uint32(i) <= uint32(h)) != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[62]))
	if T == 0 {
		goto h
	}
	y = x
i:
	if y&255 != 0 {
		t = 0
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, j, b, 2097152)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if D != 0 {
		f = D
		goto d
	}
k:
	ae = Fn9444(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto e
	}
	E = Fn9484(m, l0, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if E == 0 {
		goto e
	}
	f = E
d:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = aj + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(n) < uint32(F) {
		goto l
	}
	G = n
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto n
	}
	am = Fn9452(m, l0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = am
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	if q != 0 {
		goto p
	}
q:
	*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = d
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	r = ao + b
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = r
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = ap + b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	I = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if uint32(r) < uint32(I) {
		goto r
	}
	J = r
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(s) < uint32(K) {
		goto t
	}
	L = s
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
	t = f
c:
	m.G0 = c + 48
	return t
v:
	Fn9440(m, 8904480)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9450(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn9449(m, l0, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn9438(m, O, 9229646, c)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		t = u
		goto c
	}
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	Fn9447(m, c+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	y = V
	goto i
j:
	k = Fn28049(m, 2097152, b)
	a = m.M
	if k == 0 {
		goto w
	}
	if b != 0 {
		goto x
	}
y:
	f = k
	goto d
w:
	l = *(*int32)(unsafe.Add(a, _consts[33]))
	z = *(*int32)(unsafe.Add(a, _consts[59]))
	if z == 0 {
		goto z
	}
	B = z
A:
	if uint32(l) <= 76 {
		goto B
	}
	C = 0
C:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[60]))))
	X = *(*int32)(unsafe.Add(a, uint32(B)+20))
	Y = Fn27883(m, W+24459168, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	Z = *(*int32)(unsafe.Add(a, _consts[61]))
	aa = Fn27967(m, Z, 9313483, c+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto k
z:
	A = 25711880
	*(*int32)(unsafe.Add(a, _consts[59])) = A
	B = A
	goto A
B:
	C = l
	goto C
x:
	base.MemoryFill(m, k, int32(0), b)
	goto y
l:
	G = F
	goto m
n:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	d = e
	goto o
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = ak ^ (al ^ (e + 12))
	H = 8
	if o != int32(uint32((p^base.I32_rotr(p, int32(16)))&-16711936)>>(uint(H)%32))^base.I32_rotr(p, H) {
		goto v
	}
	goto E
p:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	goto q
r:
	J = I
	goto s
t:
	L = K
	goto u
}
func Fn9695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, d, B, e, C, f, W, g, X, Y, D, Z, E, F, G, aa int32
	var ab, h, ac, i, j, k, l, H, n, ad, o, ae, af, I, ag, J int32
	var K, L, ah, ai, aj, ak, al, p, am, q, an, r, ao, ap, aq, s int32
	var N, ar, as, at, au, t, av, u, aw, v, ax, ay, az, O, w, aA int32
	var aB, P, aC, x, aD, y, aE, z, aF, aG, aH, c, Q, aI, A, b int32
	var R, aJ, aK, aL, S, aM, aN, aO, aP, aQ, aR, T, aS, aT, U, aU int32
	_, _, _, _, _, _, _ = X, ae, ao, ax, aF, aJ, aP
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V != 0 {
		goto b
	}
c:
	return
b:
	d = l1 + 12
	B = 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto e
	}
	g = 2
f:
	X = Fn11745(m, l0, g, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = g
	F = D
	G = Z
g:
	aa = 23331
	*(*uint16)(unsafe.Add(a, uint32(F+G)+16)) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = E
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ac != 0 {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = aD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(aE) {
		c = y
		Q = x
		goto k
	}
	z = y
l:
	aF = Fn11745(m, l0, z, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = z
	Q = aH
k:
	aI = 93
	*(*uint8)(unsafe.Add(a, uint32(c+Q+15))) = uint8(aI)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	b = c + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l3 != 0 {
		goto m
	}
	if uint32(R) <= uint32(b) {
		goto n
	}
	T = A
o:
	aS = 32
	*(*uint8)(unsafe.Add(a, uint32(T+b+15))) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = b
p:
	U = B + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(U) < uint32(aU) {
		d = d + 4
		B = U
		goto d
	}
	goto c
e:
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = C + 2
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < uint32(W) {
		E = f
		F = e
		G = C
		goto g
	}
	g = f
	goto f
a:
	return
h:
	i = 0
	j = h + 12
q:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if i != 0 {
		goto r
	}
s:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn9705(m, l0, aj, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if al != 0 {
		goto t
	}
u:
	P = i + 1
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(P) < uint32(aC) {
		i = P
		j = j + 4
		goto q
	}
	goto i
r:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = H + 2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(ad) {
		J = l
		K = n
		L = H
		goto w
	}
	o = n
x:
	ae = Fn11745(m, l0, o, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = I
	K = o
	L = ag
w:
	ah = 8236
	*(*uint16)(unsafe.Add(a, uint32(J+L)+16)) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = K
	goto s
v:
	o = 2
	goto x
t:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = am + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(an) {
		s = q
		N = p
		goto z
	}
	r = q
A:
	ao = Fn11745(m, l0, r, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = r
	N = aq
z:
	ar = 40
	*(*uint8)(unsafe.Add(a, uint32(s+N+15))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = s
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn9694(m, l0, at, 0, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = av + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(aw) {
		O = t
		w = u
		goto C
	}
	v = u
D:
	ax = Fn11745(m, l0, v, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = az
	w = v
C:
	aA = 41
	*(*uint8)(unsafe.Add(a, uint32(O+w+15))) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = w
	goto u
y:
	r = 1
	goto A
B:
	v = 1
	goto D
j:
	z = 1
	goto l
m:
	if uint32(R) <= uint32(b) {
		goto E
	}
	S = A
F:
	aM = 10
	*(*uint8)(unsafe.Add(a, uint32(S+b+15))) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = b
	Fn9699(m, l0, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto p
E:
	aJ = Fn11745(m, l0, b, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = aL
	goto F
n:
	aP = Fn11745(m, l0, b, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = aR
	goto o
}
func Fn9704(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, B, Y, c, g, C, b, e, D, h, i, f, E, j, F, d int32
	var G, k, Z, l, aa, ab, H, ac, I, J, K, ad, L, n, ae, o int32
	var af, ag, N, ah, O, P, Q, ai, aj, ak, al, p, R, q, am, r int32
	var an, ao, S, ap, T, U, V, aq, ar, as, s, at, t, au, u, av int32
	var aw, ax, v, W, ay, az, aA, w, aB, x, aC, y, aD, aE, aF, z int32
	var X, aG, aH int32
	_, _, _, _, _ = aa, af, an, av, aD
	A = 0
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if B != 256 {
		goto e
	}
	Fn9694(m, l0, l1, 0, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(t) < uint32(au) {
		v = t
		W = s
		goto g
	}
	u = t
h:
	av = Fn11745(m, l0, u, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = u
	W = ax
g:
	ay = 123
	*(*uint8)(unsafe.Add(a, uint32(v+W+15))) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = v
	Fn9707(m, l0, l1, 0, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = aB + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(aC) {
		z = x
		X = w
		goto j
	}
	y = x
k:
	aD = Fn11745(m, l0, y, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y
	X = aF
j:
	aG = 125
	*(*uint8)(unsafe.Add(a, uint32(z+X+15))) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = z
	return
e:
	if B != 64 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if Y != 6 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = g + 16
	b = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b == 0 {
		d = A
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if e == 95 {
		goto c
	}
	if 126 < uint32(e) {
		goto c
	}
	if 229 < uint32((e-91)&255) {
		goto c
	}
	if uint32((e-123)&255) < 230 {
		d = A
		goto b
	}
c:
	D = 1
	if b == D {
		d = D
		goto b
	}
	h = g + 17
	i = b - 2
l:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	E = 255
	j = base.B2i32(f == 95) | base.B2i32(126 < uint32(f)) | base.B2i32(uint32((f-48)&E) < 10) | base.B2i32(uint32((f&223-65)&E) < 26)
	if j == 0 {
		d = j
		goto b
	}
	F = 1
	if i != 0 {
		h = h + F
		i = i - F
		goto l
	}
	d = j
b:
	if d != 0 {
		goto m
	}
	if c == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = L + 2
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(ae) {
		O = n
		P = c
		Q = L
		goto o
	}
	o = n
p:
	af = Fn11745(m, l0, o, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = o
	P = N
	Q = ah
o:
	ai = 10107
	*(*uint16)(unsafe.Add(a, uint32(P+Q)+16)) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = O
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9715(m, l0, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = R + 2
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(am) {
		T = p
		U = q
		V = R
		goto r
	}
	r = q
s:
	an = Fn11745(m, l0, r, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = S
	U = r
	V = ap
r:
	aq = 32039
	*(*uint16)(unsafe.Add(a, uint32(T+V)+16)) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = U
	return
m:
	if c != 0 {
		goto t
	}
	l = b
u:
	aa = Fn11745(m, l0, l, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = l
	J = H
	K = ac
v:
	if b != 0 {
		goto w
	}
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = I
	return
t:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = G + b
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(Z) {
		I = k
		J = c
		K = G
		goto v
	}
	l = k
	goto u
a:
	return
w:
	base.MemoryCopy(m, J+K+16, C, b)
	goto x
n:
	o = 2
	goto p
q:
	r = 2
	goto s
f:
	u = 1
	goto h
i:
	y = 1
	goto k
}
func Fn9979(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var au, b, D, E, av, F, aw, ax, f, g, c, ay, G, az, q, r int32
	var H, I, J, h, K, i, L, N, aA, O, aB, aC, s, aD, P, Q int32
	var aE, R, S, t, u, aF, aG, T, aH, aI, j, d, aJ, U, aK, v int32
	var w, V, W, X, k, Y, l, Z, aa, aL, aM, ab, ac, aN, aO, x int32
	var aP, ad, ae, aQ, af, ag, ah, n, e, aR, ai, aS, y, z, aj, ak int32
	var al, o, am, p, an, ao, aT, aU, A, ap, aV, aW, B, aX, aq, ar int32
	var aY, C, as, aZ, a0, a1, a2, a3, a4, a5, at, a6, a7, a8 int32
	au = m.G0
	b = au - 48
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	if l0 == l1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 25640040 {
		goto c
	}
	if D == 25640372 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if E == 25640040 {
		goto c
	}
	if E != 25640372 {
		goto h
	}
c:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = av - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	if F == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ax&-1008 == 0 {
		goto d
	}
a:
	m.G0 = b + 48
	return
d:
	Fn11215(m, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	f = b + 24
j:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int32)(unsafe.Add(a, _consts[63]))
	if g != c {
		goto k
	}
	O = c
l:
	aB = *(*int32)(unsafe.Add(a, _consts[52]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+104))
	s = Fn9659(m, O, l1, aC, 1, b+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if P == 10 {
		goto m
	}
	R = s
	S = P
n:
	if S&255 == 8 {
		goto o
	}
p:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	n = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	e = *(*int32)(unsafe.Add(a, _consts[63]))
	if n != e {
		goto q
	}
	A = e
	ap = ah
r:
	aV = *(*int32)(unsafe.Add(a, _consts[52]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+104))
	B = Fn9659(m, A, ap, aW, 1, b+8)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aq == 10 {
		goto s
	}
	C = B
	as = aq
t:
	if as&255 == 1 {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a4 != l1 {
		f = C
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	if at == 0 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a7&-1008 != 0 {
		goto a
	}
	goto d
i:
	Fn11600(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		goto a
	}
b:
	return
k:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ay&1 != 0 {
		goto w
	}
	J = g
x:
	h = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(h == c)
	if h == c {
		i = K
		goto e
	}
	if h != 0 {
		J = h
		goto x
	}
	i = K
e:
	L = i
y:
	if L&1 != 0 {
		goto z
	}
	N = 25640016
A:
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aA
	goto l
w:
	G = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if G == 0 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+288))
	q = az
	r = G - 1
C:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = base.B2i32(H == c)
	if H == c {
		i = I
		goto e
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto C
	}
	i = I
	goto e
B:
	L = 0
	goto y
z:
	N = 25639892
	goto A
m:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	S = aE
	goto n
o:
	t = R
D:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == aF {
		goto E
	}
	j = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = *(*int32)(unsafe.Add(a, _consts[63]))
	if j != d {
		goto F
	}
	ab = u
	ac = d
G:
	aN = *(*int32)(unsafe.Add(a, _consts[52]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+104))
	x = Fn9659(m, ac, ab, aO, 1, b+8)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if ad == 10 {
		goto H
	}
	af = x
	ag = ad
I:
	if ag&255 == 8 {
		t = af
		goto D
	}
	goto p
E:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = aG - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	if T == 0 {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aI&-1008 == 0 {
		goto d
	}
	goto a
J:
	Fn11600(m, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
F:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aJ&1 != 0 {
		goto K
	}
	X = j
L:
	k = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(k == d)
	if k == d {
		l = Y
		goto f
	}
	if k != 0 {
		X = k
		goto L
	}
	l = Y
f:
	Z = l
M:
	if Z&1 != 0 {
		goto N
	}
	aa = 25640016
O:
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	ab = aM
	ac = aL
	goto G
K:
	U = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if U == 0 {
		goto P
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+288))
	v = aK
	w = U - 1
Q:
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	W = base.B2i32(V == d)
	if V == d {
		l = W
		goto f
	}
	if w != 0 {
		v = v + 4
		w = w - 1
		goto Q
	}
	l = W
	goto f
P:
	Z = 0
	goto M
N:
	aa = 25639892
	goto O
H:
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	af = ae + 8
	ag = aQ
	goto I
q:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aR&1 != 0 {
		goto R
	}
	al = n
S:
	o = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(o == e)
	if o == e {
		p = am
		goto g
	}
	if o != 0 {
		al = o
		goto S
	}
	p = am
g:
	an = p
T:
	if an&1 != 0 {
		goto U
	}
	ao = 25640016
V:
	aT = *(*int32)(unsafe.Add(a, uint32(ao)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	A = aT
	ap = aU
	goto r
R:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if ai == 0 {
		goto W
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+288))
	y = aS
	z = ai - 1
X:
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	ak = base.B2i32(aj == e)
	if aj == e {
		p = ak
		goto g
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto X
	}
	p = ak
	goto g
W:
	an = 0
	goto T
U:
	ao = 25639892
	goto V
s:
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	C = ar + 8
	as = aY
	goto t
u:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, _consts[52]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+104))
	Fn9650(m, A, aZ, a1, b+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a3 - 1
	goto a
v:
	Fn11600(m, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, F, i, k, r, s, t, f, d, G, u, H, I, J, K int32
	var c, l, L, N, O, P, b, Q, R, S, T, U, v, V, W, g int32
	var e, X, Y, j, w, x, Z, aa, h, ab, ac, ad, ae, af, n, ag int32
	var ah, o, y, ai, aj, ak, p, al, z, am, A, an, ao, ap, aq, q int32
	var ar, B, as, C, at, au, av, aw, ax, ay int32
	_ = ad
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + F
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if k != 7 {
		goto j
	}
	f = i
k:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(G) < 2 {
		goto l
	}
	u = Fn11286(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if I&64 != 0 {
		g = u
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = J - 1
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	g = K
c:
	e = Fn11308(m, g, 25638056)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if w&6 != 0 {
		goto n
	}
	switch w - 1 {
	case 0:
		goto o
	default:
		h = 0
	case 7:
		goto p
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[64])))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, e, e, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ah
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if y&65280 == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ai + 1
g:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aj&6 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if al == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	A = am - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11804(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = m.G0
	m.G0 = ay + 32
	return ax + 56
i:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ap&6 == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ar == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	C = as - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11804(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
f:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if av == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = 1
	goto b
h:
	if l == 8 {
		goto q
	}
	if uint32(l) <= 2 {
		goto r
	}
	Fn10362(m, c, 0, l1, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
j:
	if k != 10 {
		c = i
		l = k
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = r + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if t != 7 {
		c = s
		l = t
		goto h
	}
	f = s
	goto k
l:
	g = d
	goto c
a:
	return 0
q:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn10361(m, L, 0, l1, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
r:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		goto s
	}
t:
	b = Fn11261(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if R != 2 {
		g = b
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	v = U - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		g = b
		goto c
	}
	Fn11322(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
s:
	Fn10099(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto t
m:
	Fn10094(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
n:
	h = l0 + j
	goto d
p:
	x = l0 + j
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if Z != 0 {
		h = x
		goto d
	}
	Fn10105(m, j, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = 25638056
	goto d
o:
	h = j
	goto d
}
func Fn10480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, e, af, g, ag, w, ah, ai, aj, ak, al, h, am, x, an int32
	var y, ao, ap, aq, z, i, f, ar, as, A, at, B, au, av, aw, ax int32
	var C, j, k, l, D, c, E, F, G, H, ay, I, az, J, K, aA int32
	var L, aB, n, aC, aD, aE, aF, o, p, N, O, P, q, Q, R, S int32
	var T, aG, U, aH, V, W, r, X, aI, d, aJ, Y, Z, s, t, aa int32
	var b, ab, aK, aL, aM, ac, aN, ad, ae, aO, aP int32
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + v
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ag == 6 {
		goto e
	}
	ai = Fn11655(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+ak<<2))) = ai
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if am == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	y = an - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	aq = *(*int32)(unsafe.Add(a, _consts[17]))
	if aq != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = ax
g:
	j = 1
	k = C + j
	if uint32(k) <= uint32(j) {
		goto h
	}
	l = k
i:
	D = l & 3
	if uint32(k) < 4 {
		goto j
	}
	c = e
	E = 0
	F = 512
	G = u
k:
	H = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c+8)))
	az = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+J)))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	n = ay + (az + (aA + (aB + E)))
	aC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	o = aC & (aD & (aE & (F & aF)))
	p = G + J
	if l&-4 != p {
		c = c + 16
		E = n
		F = o
		G = p
		goto k
	}
	if D == 0 {
		r = n
		X = o
		goto l
	}
	N = n
	O = o
	P = p
m:
	q = l0 + (v + P<<2)
	Q = N
	R = O
	S = D
n:
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = aG + Q
	aH = *(*int32)(unsafe.Add(a, uint32(T)+4))
	V = R & aH
	W = S - 1
	if W != 0 {
		q = q + 4
		Q = U
		R = V
		S = W
		goto n
	}
	r = U
	X = V
l:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = Fn9490(m, r&-8+24)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	Z = l0 + aI
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(Z))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X | 22
	s = d + 16
	t = e
	aa = Y
o:
	b = *(*int32)(unsafe.Add(a, uint32(t)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ab != 0 {
		goto p
	}
q:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aL&64 != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = aM - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
c:
	ad = s + aK
	ae = aa + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(ae) <= uint32(aO) {
		s = ad
		t = t + 4
		aa = ae
		goto o
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aP)
	return l1 + 28
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e+w<<2))) = ah
	C = w
	goto g
a:
	return 0
f:
	z = 0
	i = e
r:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ar&64 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	A = as - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto d
	}
	Fn9443(m, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	B = z + 1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(B) <= uint32(au) {
		z = B
		i = i + 4
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aw
h:
	l = j
	goto i
j:
	N = 0
	O = 512
	P = u
	goto m
p:
	base.MemoryCopy(m, s, b+16, ab)
	goto q
}
func Fn10563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, f, d, I, h, j, p, q, r, g, e, J, s, K, L, N int32
	var O, b, t, P, Q, R, S, T, U, V, i, W, X, Y, u, Z int32
	var aa, v, ab, ac, ad, ae, w, af, ag, ah, ai, aj, ak, x, k, al int32
	var am, y, l, z, A, an, B, C, ao, ap, D, aq, E, ar, as, at int32
	var n, au, av, aw int32
	var c, F, o, G float64
	_, _, _, _ = Q, ac, ai, au
	H = m.G0
	f = H - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + I
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if j != 7 {
		goto i
	}
	g = h
j:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(J) < 2 {
		goto k
	}
	s = Fn11286(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if L&64 != 0 {
		b = s
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N - 1
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	b = O
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t != 6 {
		goto l
	}
	v = d
m:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	ac = Fn11316(m, b, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return aw + 28
c:
	au = Fn11319(m, b, n)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
f:
	if k == 0 {
		goto n
	}
	y = x
	l = k
o:
	z = l & 255
	if z != 8 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(y)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aq == 1 {
		goto q
	}
	E = 0
r:
	ar = *(*int32)(unsafe.Add(a, uint32(D)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	m.T0[as].(func(*base.Module, int32, int32))(m, D, d+E)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
i:
	if j != 10 {
		x = h
		k = j
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = p + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if r != 7 {
		x = q
		k = r
		goto f
	}
	g = q
	goto j
k:
	b = e
	goto e
a:
	return 0
s:
	Fn10560(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
t:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	Fn11872(m, 2, 9243495, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ai = Fn11319(m, b, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
l:
	switch t - 1 {
	case 0:
	case 1:
		n = 0
		goto c
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	default:
		goto s
	case 8:
		goto t
	}
	v = 25643204
	goto m
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if S&64 == 0 {
		goto x
	}
y:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto z
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto A
	}
	i = base.I32_trunc_sat_f64_s(c)
g:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(c, base.F64_convert_i32_s(i)) != 0 {
		goto d
	}
	Fn11652(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if X&64 != 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	u = Y - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto h
	}
	Fn11322(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
u:
	n = 1
	goto c
v:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = Fn11319(m, b, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
x:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 1
	goto y
z:
	Fn11653(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	goto g
A:
	Fn11653(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	F = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), F)), c)
	if base.F64_lt(o, float64(0)) != 0 {
		goto B
	}
	G = o
C:
	i = base.I32_trunc_sat_f64_u(G)
	goto g
B:
	G = base.F64_add(base.F64_ceil(o), F)
	goto C
h:
	aa = *(*int32)(unsafe.Add(a, _consts[17]))
	if aa == 0 {
		n = i
		goto c
	}
	goto b
n:
	Fn10099(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	y = 25638056
	l = am
	goto o
p:
	if z == 6 {
		goto D
	}
	B = l & 255
	if 3 <= uint32(B) {
		goto E
	}
	if B != 2 {
		goto b
	}
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
D:
	A = 0
	Fn11878(m, A, 8508176, A)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
E:
	C = 0
	Fn11878(m, C, 8840908, C)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
q:
	E = 16
	goto r
}
func Fn10648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, S, T, U, V, b, p, W, j, A, B, X, C, c, Y, e int32
	var Z, q, f, aa, d, D, E, ab, r, ac, ad, ae, af, ag, s, ah int32
	var t, ai, F, aj, ak, al, am, an, ao, g, G, ap, H, aq, u, i int32
	var v, I, ar, J, w, K, k, l, as, L, at, au, N, x, O, y int32
	var n, P, av, aw, z, ax, ay, az, h, aA, aB, o, aC, aD, aE, aF int32
	var aG, Q, aH, aI int32
	var aJ int64
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + V
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + W
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if A != 8 {
		goto k
	}
	C = j
l:
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = T + U
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y != Z {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q < 16 {
		goto n
	}
	f = q + c
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D&7296 == 0 {
		goto a
	}
	if D&128 == 0 {
		goto o
	}
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ah != 8 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if F&65280 == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
a:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = m.G0
	m.G0 = aI + 32
	return aH + 28
j:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+36))
	z = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, P, 2, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if z == 0 {
		goto r
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aG != 15 {
		Q = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto c
n:
	if 0 < q {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(G) {
		goto s
	}
	u = g
t:
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+12))
	J = *(*int32)(unsafe.Add(a, uint32(v+(I|ar)<<2)))
	if J == -1 {
		goto u
	}
	w = J + v
	K = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if K == i {
		y = w
		goto g
	}
	k = w
	l = K
v:
	as = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if as != I {
		goto d
	}
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+12))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L != at {
		goto d
	}
	au = Fn28009(m, l+16, i+16, L)
	a = m.M
	if au == 0 {
		y = k
		goto g
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if N == -1 {
		goto w
	}
	x = N + v
	O = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if O != i {
		k = x
		l = O
		goto v
	}
	y = x
g:
	n = y
h:
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	goto a
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if am&128 != 0 {
		goto x
	}
	Fn10071(m, d, 8405036)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
e:
	Fn10322(m, j, p, l1, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
z:
	Fn10099(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto e
k:
	switch A {
	case 0:
		goto z
	default:
		goto e
	case 10:
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if X != 8 {
		goto e
	}
	C = B + 8
	goto l
o:
	E = *(*int32)(unsafe.Add(a, _consts[25]))
	if E == 0 {
		goto A
	}
	r = E
B:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r == ac {
		goto C
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ad&8 == 0 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+32))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ag = Fn11551(m, af, r)
	a = m.M
	s = ag
i:
	if s != 0 {
		goto a
	}
	goto p
A:
	ab = Fn10033(m)
	a = m.M
	r = ab
	goto B
C:
	s = 1
	goto i
D:
	s = 0
	goto i
b:
	return 0
x:
	Fn10069(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto y
s:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ap&64 == 0 {
		goto E
	}
F:
	H = Fn11286(m, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	u = H
	goto t
E:
	*(*int32)(unsafe.Add(a, uint32(g))) = G - 1
	goto F
u:
	n = 0
	goto h
w:
	n = 0
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	goto a
r:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	h = m.T0[az].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, P, 2, e, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if b == h {
		goto G
	}
	aF = *(*int32)(unsafe.Add(a, _consts[17]))
	if aF == 0 {
		Q = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
G:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aB != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if aC != 1 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(h))) = aJ
	Fn9486(m, o)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, e, K, l, L, b, h, N, O, u, P, Q, R, S, T, n int32
	var U, v, V, w, W, X, Y, o, Z, aa, ab, c, ac, ad, ae, af int32
	var ag, ah, x, ai, aj, p, ak, al, am, y, an, g, ao, z, ap, A int32
	var aq, ar, q, as, at, B, au, d, i, av, aw, C, ax, ay, az, D int32
	var r, j, aA, E, aB, aC, F, G, H, s, aD, t, aE, aF, f, I int32
	var aG, k int32
	J = m.G0
	e = J - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if L == 8 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10769(m, l, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if U == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	w = V - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Y
c:
	m.G0 = e + 16
	return k
b:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if av&16 == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	C = aw - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto e
	}
	Fn11600(m, i)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[17]))
	if ay == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = az
	goto c
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	c = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, e+12, Z, o+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ak&12 != 0 {
		g = p
		goto f
	}
	if b != p {
		g = p
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = al + am
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = an
f:
	if b == g {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + z
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	A = ap - z
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto g
	}
	Fn11600(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
g:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ar != 2 {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q&1 != 0 {
		goto m
	}
	B = q
n:
	if B != 0 {
		d = c
		goto b
	}
	Fn10117(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = c
	goto b
i:
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = N + O
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if h != P {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u+4)))
	d = Q
	goto b
a:
	return 0
l:
	ad = *(*int32)(unsafe.Add(a, _consts[17]))
	if ad == 0 {
		goto o
	}
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	x = ah - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x == 0 {
		goto q
	}
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = aj
	goto c
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn10091(m, ae, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto p
q:
	Fn11600(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto r
m:
	as = *(*int32)(unsafe.Add(a, _consts[66]))
	at = *(*int32)(unsafe.Add(a, uint32(as+q)))
	B = at
	goto n
h:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	E = j + aA + 3
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aB != 1 {
		goto s
	}
	H = E
t:
	s = H << 4
	aD = *(*int32)(unsafe.Add(a, _consts[67]))
	t = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(aD-t) < uint32(s) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = t + s
	f = t
	I = r
v:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aG
	k = l1 + 28
	goto c
j:
	D = i
	r = 2097928
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	D = h
	r = 0
	goto h
s:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+60))
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(F) < uint32(j) {
		goto w
	}
	G = j
x:
	H = aC + E - G
	goto t
w:
	G = F
	goto x
u:
	aE = Fn10060(m, s)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = aE
	I = r | 262144
	goto v
}
func Fn10795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, k, S, T, v, U, e, d, V, W, X, Y, Z, l, w, aa int32
	var ab, n, o, ac, x, p, y, h, i, ad, z, ae, af, A, q, B int32
	var r, f, ag, ah, C, ai, aj, ak, al, j, am, D, an, ao, E, b int32
	var F, ap, aq, ar, G, H, s, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, c, g, aC, aD, I, aE, J, aF, aG, K, L, aH, aI, aJ, N int32
	var O, aK, P, aL, aM, t int32
	var u, aN, Q float64
	_, _, _, _ = X, aa, aF, aI
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if S == 6 {
		goto k
	}
	v = Fn11655(m, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	e = v
	d = v
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if V&10 != 0 {
		goto m
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if W&16 == 0 {
		goto n
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = Z
p:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w == 0 {
		goto q
	}
	n = w
r:
	o = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+12))
	x = *(*int32)(unsafe.Add(a, uint32(o+(ac|n)<<2)))
	if x == -1 {
		goto s
	}
	p = x + o
	y = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if y == d {
		r = p
		goto f
	}
	h = p
	i = y
t:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ad != n {
		goto d
	}
	if i == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != ae {
		goto d
	}
	af = Fn28009(m, i+16, d+16, z)
	a = m.M
	if af == 0 {
		r = h
		goto f
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if A == -1 {
		goto u
	}
	q = A + o
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if B != d {
		h = q
		i = B
		goto t
	}
	r = q
f:
	f = r
g:
	if e == 0 {
		goto e
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ag&64 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	C = ah - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto e
	}
	Fn9443(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
e:
	if f == 0 {
		goto v
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ak == 12 {
		goto w
	}
	j = f
x:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if am&1 == 0 {
		goto y
	}
	b = j
z:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if base.B2i32(F != 10) == 0 {
		goto A
	}
	switch F - 3 {
	case 0:
		goto c
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto G
	default:
	}
H:
	c = 0
a:
	g = c ^ 1
h:
	aC = *(*int32)(unsafe.Add(a, _consts[17]))
	if aC != 0 {
		goto I
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I != 18 {
		goto J
	}
	if g&1 != 0 {
		goto K
	}
	aF = 25493620
	aG = *(*int32)(unsafe.Add(a, _consts[69]))
	K = aG - 1
	*(*int32)(unsafe.Add(a, _consts[69])) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if K == 0 {
		goto L
	}
M:
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if aH == 1 {
		P = L
		goto i
	}
	t = L
j:
	return t
k:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	e = 0
	d = T
	goto l
b:
	return 0
m:
	l = 25638224
	goto p
n:
	X = Fn10057(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto o
q:
	aa = Fn11774(m, d)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = ab
	goto r
s:
	f = 0
	goto g
u:
	f = 0
	goto g
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = aj
	goto h
w:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	j = al
	goto x
y:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if D == 10 {
		goto N
	}
	E = D
O:
	g = base.B2i32(1 < uint32(E&255))
	goto h
N:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	E = ao
	goto O
A:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	b = ap + 8
	goto z
G:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	c = base.B2i32(aB != 0)
	goto a
F:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if ax == 3283 {
		goto P
	}
	ay = Fn11669(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	c = ay
	goto a
E:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+24))
	c = base.B2i32(au != 0)
	goto a
c:
	c = 1
	goto a
D:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if 1 < uint32(H) {
		goto c
	}
	s = 0
	if H == s {
		c = s
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if as == 48 {
		c = s
		goto a
	}
	goto c
C:
	u = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(u, u) != 0 {
		goto Q
	}
	Q = u
R:
	if base.F64_ne(Q, float64(0)) != 0 {
		goto c
	}
	goto H
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(aq != 0)
	goto a
Q:
	Fn11645(m, 18)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)))
	Q = aN
	goto R
P:
	c = 1
	goto a
I:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aD
i:
	aL = Fn10127(m, l0, P)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	t = aL
	goto j
S:
	if g&1 == 0 {
		goto T
	}
	aI = 25493620
	aJ = *(*int32)(unsafe.Add(a, _consts[69]))
	N = aJ - 1
	*(*int32)(unsafe.Add(a, _consts[69])) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if N == 0 {
		goto U
	}
V:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if aK != 1 {
		t = O
		goto j
	}
	P = O
	goto i
J:
	if I == 34 {
		goto S
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g&1 != 0 {
		goto W
	}
	J = 2
X:
	*(*int32)(unsafe.Add(a, uint32(l0+aE)+8)) = J
	return l1 + 28
W:
	J = 3
	goto X
K:
	return l1 + 56
L:
	*(*int32)(unsafe.Add(a, _consts[69])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto M
T:
	return l1 + 56
U:
	*(*int32)(unsafe.Add(a, _consts[69])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto V
}
func Fn10940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, B, C, D, E, F, G, e, o, H, I, J, c, p, K, L int32
	var g, N, q, O, r, P, Q, d, R, S, s, T, h, U, t, V int32
	var u, W, X, f, i, Y, v, Z, aa, j, ab, w, ac, x, ad, ae int32
	var k, l, af, n, ag, ah, y, z, ai, aj, ak, A int32
	var al, am int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if B&2 != 0 {
		goto e
	}
	Fn11805(m, b+56)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn11805(m, b+72)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + G
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	if I&16 != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if o&255 == 10 {
		goto g
	}
	am = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	if n&65280 != 0 {
		goto h
	}
	y = n
i:
	if y&255 != 4 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z <= ai {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
e:
	C = Fn10932(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return C
	}
a:
	return 0
f:
	if o&255 == 12 {
		goto l
	}
	c = e
m:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K == 1 {
		goto n
	}
	if p&255 != 10 {
		goto o
	}
p:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	s = Q
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
d:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if U == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
l:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	c = J
	goto m
o:
	d = Fn9465(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	al = *(*int64)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = d
	goto q
n:
	if p&255 == 10 {
		goto p
	}
	Fn11872(m, 8, 8871852, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	if q&65280 == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
	goto d
g:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if v&65280 != 0 {
		goto r
	}
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ab == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ac - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
r:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	goto s
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	y = ah
	goto i
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 1
	goto k
}
func Fn11180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, v, i, c, Z, aa, w, ab, x, y, z, A, d, B, C, D int32
	var j, k, E, ac, F, ad, G, l, H, n, ae, af, b, I, J, ag int32
	var K, L, N, o, p, O, ah, P, ai, Q, q, R, r, aj, ak, al int32
	var f, e, am, S, an, s, t, T, U, V, g, W, h, X, Y int32
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u != 0 {
		goto j
	}
k:
	return 1
j:
	v = l1 + 4
	i = v
l:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&32 != 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, _consts[52]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+260))
	d = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if y == d {
		goto n
	}
	b = y
	I = z
o:
	J = *(*int32)(unsafe.Add(a, uint32(I)+264))
	ag = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if b != ag {
		goto a
	}
	K = 16
	L = c + K
	N = J + K
	if L == N {
		goto p
	}
	if b == 0 {
		goto c
	}
	o = L
	p = N
	O = b
q:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[50]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[50]))))
	if P == Q {
		goto r
	}
	r = P - Q
d:
	if r != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = aj
e:
	if f != 0 {
		e = f
		goto f
	}
	return 0
f:
	if e == l2 {
		goto g
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if am&1 != 0 {
		goto s
	}
	V = l2
t:
	g = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = base.B2i32(g == e)
	if g == e {
		h = W
		goto b
	}
	if g != 0 {
		V = g
		goto t
	}
	h = W
b:
	X = h
u:
	if X != 0 {
		goto g
	}
	return 0
a:
	ak = Fn10043(m, c, 0, 128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto v
	}
	f = ak
	goto e
m:
	aa = *(*int32)(unsafe.Add(a, _consts[71]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aa) <= uint32(int32(uint32(w-1)>>2)) {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[66]))
	x = *(*int32)(unsafe.Add(a, uint32(ab+w)))
	if x != 0 {
		e = x
		goto f
	}
	goto a
n:
	B = 16
	C = c + B
	D = A + B
	if C == D {
		goto w
	}
	if d == 0 {
		goto h
	}
	j = C
	k = D
	E = d
x:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[50]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[50]))))
	if F == G {
		goto y
	}
	n = F - G
i:
	if n == 0 {
		f = l0
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[52]))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = af
	I = ae
	goto o
w:
	n = 0
	goto i
h:
	n = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto i
y:
	l = 1
	H = E - l
	if H != 0 {
		j = j + l
		k = k + l
		E = H
		goto x
	}
	goto h
p:
	r = 0
	goto d
c:
	r = base.B2i32(uint32(b) < uint32(b)) - base.B2i32(uint32(b) < uint32(b))
	goto d
r:
	q = 1
	R = O - q
	if R != 0 {
		o = o + q
		p = p + q
		O = R
		goto q
	}
	goto c
v:
	return 0
g:
	Y = i + 8
	if uint32(Y) < uint32(v+u<<3) {
		i = Y
		goto l
	}
	goto k
s:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+272))
	if S == 0 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+288))
	s = an
	t = S - 1
A:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	U = base.B2i32(T == e)
	if T == e {
		h = U
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto A
	}
	h = U
	goto b
z:
	X = 0
	goto u
}
func Fn11309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, f, D, E, F, G, H, I, c, J, K, L, N, O int32
	var P, Q, i, R, S, n, T, U, V, d, W, X, Y, Z, o, p int32
	var q, j, r, aa, ab, ac, ad, s, t, u, g, ae, v, af, ag, ah int32
	var w, x, ai, aj, ak, al, y, z, am, an, ao, ap, A, aq, h, B int32
	var C int32
	var e int64
	_, _, _ = E, H, ac
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k != -2147483648 {
		goto f
	}
	b = 0
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l&4 != 0 {
		goto h
	}
	if l&8 != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aa) < uint32(ab) {
		goto b
	}
	ac = Fn11295(m, l0, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = s * 24
	g = t + u
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = (ae | b) << 2
	af = *(*int32)(unsafe.Add(a, uint32(t+v)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ag+v))) = u
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ah <= b {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	h = g
	B = ak
	C = aj
l:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	return h
f:
	b = k
	goto g
c:
	y = 1
	z = b + y
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am + y
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = ap + b<<4
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aq
	h = A
	B = an
	C = ao
	goto l
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(b) < uint32(f) {
		goto c
	}
	if uint32(f) <= uint32(int32(uint32(b)>>1)) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(D) <= uint32(int32(uint32(f)>>1)) {
		goto d
	}
	E = Fn11267(m, l0, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(f) <= uint32(G) {
		goto m
	}
n:
	H = Fn11274(m, l0, 0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f << 1
	goto n
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(b) < uint32(c) {
		goto o
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if T&128 != 0 {
		goto p
	}
	if c == 8 {
		goto q
	}
	Y = Fn9490(m, c<<5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = Y
r:
	p = 0
	q = p - c<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	j = c << 3
	r = o + j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	if j == p {
		goto b
	}
	base.MemoryFill(m, r+q<<2, int32(255), j)
	goto b
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if J&128 != 0 {
		goto s
	}
	if c == 8 {
		goto t
	}
	P = Fn9490(m, c<<4|8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = P
e:
	R = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = i - S<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(n-8))) = -1
	goto c
s:
	K = Fn9441(m, c<<4|8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = K
	goto e
t:
	N = Fn9474(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = N
	goto e
p:
	U = Fn9441(m, c<<5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto r
q:
	d = Fn9477(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	X = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(X)
	e = -1
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d - -64
	goto b
j:
	w = b + 1
	if w < b {
		goto u
	}
	x = w
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	goto k
u:
	x = 2147483647
	goto v
}
func Fn11400(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, u, S, v, f, w, T, U, V, W, X, x, b, y, Y, z int32
	var Z, aa, l, ab, g, A, ac, ad, ae, af, ag, B, c, C, ah, ai int32
	var aj, h, n, D, q, ak, r, E, s, t, al, F, am, G, i, o int32
	var j, H, an, ao, ap, aq, ar, I, d, J, as, at, K, k, L, au int32
	var av, aw, ax, ay, N, e, O, az, aA, p, aB, aC, aD, P, Q int32
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = Fn11866(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if u != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aa = *(*int32)(unsafe.Add(a, _consts[72]))
	l = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, z+16, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = aj + 16
	n = 0
	Fn27800(m)
	a = m.M
	D = Fn28014(m, h, 61)
	a = m.M
	if h == D {
		goto e
	}
	q = D - h
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h+q))))
	if ak != 0 {
		i = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[73]))
	if r == 0 {
		i = n
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E == 0 {
		i = n
		goto b
	}
	s = E
	t = r + 4
f:
	al = Fn28025(m, h, s, q)
	a = m.M
	if al == 0 {
		goto g
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G != 0 {
		s = G
		t = t + 4
		goto f
	}
	i = n
b:
	o = i
i:
	if o != 0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if aA == 1 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, _consts[45]))
	P = aD
	Q = 6
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	return
a:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	f = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = f&-8 + 24
	T = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if T == 1 {
		goto n
	}
	W = Fn9490(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 22
	b = W
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	y = b + 16
	if f != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(y+f))) = uint8(Y)
	return
n:
	U = Fn9441(m, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = 150
	b = U
	goto o
p:
	base.MemoryCopy(m, y, v+16, f)
	goto q
d:
	g = Fn28022(m, l)
	a = m.M
	A = g&-8 + 24
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if ac == 1 {
		goto r
	}
	af = Fn9490(m, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = 22
	c = af
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	C = c + 16
	if g != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(C+g))) = uint8(ah)
	Fn9443(m, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return
r:
	ad = Fn9441(m, A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 150
	c = ad
	goto s
t:
	base.MemoryCopy(m, C, l, g)
	goto u
e:
	o = 0
	goto i
v:
	i = F + 1
	goto b
g:
	F = s + q
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if am == 61 {
		goto v
	}
	goto h
j:
	j = Fn28022(m, o)
	a = m.M
	H = j&-8 + 24
	an = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if an == 1 {
		goto w
	}
	aq = Fn9490(m, H)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	I = 22
	d = aq
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	J = d + 16
	if j != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(J+j))) = uint8(as)
	return
w:
	ao = Fn9441(m, H)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	I = 150
	d = ao
	goto x
y:
	base.MemoryCopy(m, J, o, j)
	goto z
k:
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = at + 16
	k = Fn28022(m, K)
	a = m.M
	L = k&-8 + 24
	au = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if au == 1 {
		goto A
	}
	ax = Fn9490(m, L)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = 22
	e = ax
B:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	O = e + 16
	if k != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(O+k))) = uint8(az)
	return
A:
	av = Fn9441(m, L)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = 150
	e = av
	goto B
C:
	base.MemoryCopy(m, O, K, k)
	goto D
l:
	p = Fn9441(m, 24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 644245094401
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(aC)
	P = p
	Q = 262
	goto m
}
func Fn11641(m *base.Module, l0 int32) {
	a := m.M
	var e, b, k, u, v, w, x, y, g, z, f, A, B, C, D, l int32
	var E, F, G, H, n, I, J, K, L, N, O, P, Q, R, S, o int32
	var T, U, p, d, q, V, W, h, i, X, r, Y int32
	var c, s, j, t float64
	var Z int64
	e = m.G0
	b = e + -64
	m.G0 = b
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k != 10 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q - 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if r&65280 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	goto c
b:
	m.G0 = b - -64
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
e:
	switch k - 3 {
	case 0:
		goto h
	case 1:
		goto b
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
	case 6:
		goto l
	default:
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(n)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+72))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, n, e+-16, 4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto m
	}
n:
	Fn11805(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if U != o {
		goto o
	}
	p = T
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	Fn11805(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.B2i32(G != 0)
	goto b
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = Fn11642(m, l0, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if C&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	l = D - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if l != 0 {
		goto b
	}
	Fn9443(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto q
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto r
	}
	g = base.I32_trunc_sat_f64_s(c)
d:
	Fn11805(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	Fn11805(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
a:
	return
q:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	Fn11872(m, 2, 8917299, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn11872(m, 2, 8917299, e+-48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	s = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), s)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto s
	}
	t = j
t:
	g = base.I32_trunc_sat_f64_u(t)
	goto d
s:
	t = base.F64_add(base.F64_ceil(j), s)
	goto t
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Q = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Fn11872(m, 2, 8565988, e+-32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
o:
	p = 1
	goto p
f:
	Z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	Fn9486(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11747(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, q, x, j, y, z, k, A, l, B, C, n, r, o, D int32
	var p, E, F, g, s, G, t, T, H, U, V, I, J, K, u, L int32
	var v, N, b, d, e, W, X, f, Y, Z, aa, ab, ac, ad, ae, O int32
	var P, Q, w, af, ag, ah, c, R, S int32
	_ = U
	h = 0
	if l2 == h {
		goto f
	}
	if l2 != 1 {
		goto g
	}
	o = l2
	D = h
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+D))))
	if int32(1)<<(uint(p)%32)&134233600 != 0 {
		goto i
	}
	E = 0
j:
	if E != 0 {
		goto c
	}
	if p == 92 {
		goto c
	}
	if uint32((p-127)&255) < 161 {
		goto k
	}
	F = o
l:
	g = F
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		goto m
	}
	H = g
n:
	U = Fn11745(m, l0, H, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = J + g
	u = I
	L = J
p:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = K
	if l2 != 0 {
		goto q
	}
r:
	return
f:
	g = h
	goto b
g:
	i = l2
	q = h
s:
	x = l1 + q
	j = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if int32(1)<<(uint(j)%32)&134233600 != 0 {
		goto t
	}
	y = 0
u:
	if y != 0 {
		goto d
	}
	if j == 92 {
		goto d
	}
	if uint32((j-127)&255) < 161 {
		goto v
	}
	z = i
w:
	k = z
x:
	A = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(x+A))))
	if A<<(uint(l)%32)&134233600 != 0 {
		goto y
	}
	B = 0
z:
	if B != 0 {
		goto e
	}
	if l == 92 {
		goto e
	}
	if uint32((l-127)&255) < 161 {
		goto A
	}
	C = k
B:
	n = C
C:
	r = q + 2
	if l2&-2 != r {
		i = n
		q = r
		goto s
	}
	if l2&1 == 0 {
		g = n
		goto b
	}
	o = n
	D = r
	goto h
d:
	k = i + 1
	goto x
t:
	y = base.B2i32(uint32(j) <= 27)
	goto u
v:
	z = i + 3
	goto w
e:
	n = k + 1
	goto C
y:
	B = base.B2i32(uint32(l) <= 27)
	goto z
A:
	C = k + 3
	goto B
c:
	g = o + 1
	goto b
i:
	E = base.B2i32(uint32(p) <= 27)
	goto j
k:
	F = o + 3
	goto l
m:
	G = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = G + g
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(t) < uint32(T) {
		K = t
		u = s
		L = G
		goto p
	}
	H = t
	goto n
o:
	return
q:
	v = l1
	N = l2
	b = u + L + 16
D:
	d = b + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	W = base.B2i32(e == 92)
	if W == 0 {
		goto E
	}
F:
	X = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(X)
	f = b + 2
	switch e - 9 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		goto L
	case 18:
		goto M
	default:
	}
	if e == 92 {
		goto N
	}
L:
	ae = 120
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ae)
	O = int32(uint32(e) >> 4)
	if uint32(e) < 160 {
		goto O
	}
	P = O + 55
P:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(P)
	Q = b + 4
	w = e & 15
	if uint32(w) <= 9 {
		goto Q
	}
	ag = w + 55
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(ag)
	c = Q
a:
	R = 1
	S = N - R
	if S != 0 {
		v = v + R
		N = S
		b = c
		goto D
	}
	goto r
N:
	ah = 92
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ah)
	c = f
	goto a
R:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	c = d
	goto a
E:
	if 160 < uint32((e-127)&255) {
		goto R
	}
	goto F
M:
	ad = 101
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	c = f
	goto a
I:
	ac = 118
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ac)
	c = f
	goto a
J:
	ab = 102
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ab)
	c = f
	goto a
G:
	aa = 116
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aa)
	c = f
	goto a
K:
	Z = 114
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(Z)
	c = f
	goto a
H:
	Y = 110
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(Y)
	c = f
	goto a
O:
	P = O | 48
	goto P
Q:
	af = w | 48
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(af)
	c = Q
	goto a
}
func Fn11972(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, g, P, Q, R, S, T, U, V, W, u, C, v, o, l, p int32
	var D, E, X, q, h, r, Y, Z, aa, ab, d, f, c, ac, ad, ae int32
	var af, ag, F, s, ah, ai, aj, ak, w, i, al, b, e, j, G, am int32
	var an, H, I, J, x, K, L, ao, y, z, A, B, ap, k, n, N int32
	var t, aq int32
	var ar, as, at, au int64
	O = m.G0
	g = O - 128
	m.G0 = g
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 0 {
		goto j
	}
	R = Fn11261(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	T = Fn11959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, _consts[73]))
	if u == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if C == 0 {
		goto l
	}
	v = C
	o = u
	l = g
	p = 128
m:
	D = 61
	E = Fn28014(m, v, D)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if X == D {
		goto n
	}
	q = 0
o:
	if q == 0 {
		k = l
		n = p
		goto d
	}
	h = q - v
	if uint32(h) < uint32(p) {
		d = l
		f = p
		goto g
	}
	r = h - -64
	if l == g {
		goto p
	}
	aa = Fn9491(m, l, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = aa
	f = r
g:
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(h) < 6 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 72 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ad != 84 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ae != 84 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if af != 80 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag != 95 {
		goto c
	}
	F = h - 5
	if uint32(F) < uint32(f) {
		w = f
		i = d
		goto h
	}
	s = h + 59
	if d == g {
		goto q
	}
	aj = Fn9491(m, d, s)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = s
	i = aj
h:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(al)
	b = i + 1
	e = c + 6
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j != 95 {
		goto r
	}
	an = 45
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(an)
	H = 1
	I = e + H
	J = b + H
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if x == 0 {
		b = J
		e = I
		goto e
	}
	if x == 61 {
		b = J
		e = I
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(x)
	K = 2
	b = b + K
	e = e + K
	goto e
b:
	m.G0 = g + 128
	return
j:
	Fn9528(m)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto b
	}
a:
	return
k:
	V = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn11970(m, V, 8706, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
i:
	if t == g {
		goto b
	}
	if t == 0 {
		goto b
	}
	Fn9443(m, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
l:
	t = g
	goto i
s:
	t = k
	goto i
d:
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if N != 0 {
		v = N
		o = o + 4
		l = k
		p = n
		goto m
	}
	goto s
n:
	q = E
	goto o
p:
	Y = Fn9490(m, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = Y
	f = r
	goto g
f:
	Fn9582(m, l1, A, B, q+1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	k = y
	n = z
	goto d
c:
	switch h - 12 {
	case 0:
		goto t
	default:
		k = d
		n = f
		goto d
	case 2:
		goto u
	}
q:
	ah = Fn9490(m, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	w = s
	i = ah
	goto h
v:
	L = e + 1
	if uint32((j-65)&255) <= 25 {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	b = b + 1
	e = L
	goto e
r:
	if j != 61 {
		goto x
	}
	G = 0
y:
	if G != 0 {
		goto v
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(am)
	y = i
	z = w
	A = i
	B = F
	goto f
x:
	G = j
	goto y
w:
	ao = j | 32
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ao)
	b = b + 1
	e = L
	goto e
u:
	at = *(*int64)(unsafe.Add(a, uint32(c)))
	au = *(*int64)(unsafe.Add(a, uint32(c+6)))
	if at^6869201391320977219|(au^5211869070270160724) != 0 {
		k = d
		n = f
		goto d
	}
	y = d
	z = f
	A = 8738228
	B = 14
	goto f
t:
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	as = int64(*(*uint32)(unsafe.Add(a, uint32(c+8))))
	if ar^6869201391320977219|(as^1162893652) != 0 {
		k = d
		n = f
		goto d
	}
	y = d
	z = f
	A = 8816243
	B = 12
	goto f
}
func Fn13646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, G, c, q, H, I, J, r, s, f, h, t, K, L, i, N int32
	var u, v, b, O, P, Q, j, R, S, T, U, V, w, W, X, Y int32
	var x, Z, aa, ab, k, ac, ad, ae, af, ag, l, ah, y, ai, aj, ak int32
	var al, z, n, am, an, A, ao, ap, B, aq, ar, C, as, at, D, au int32
	var av, aw, E, ax, ay, az, o, aA, aB, aC, aD, F, aE, aF, aG, aH int32
	var aI, aJ, d, e, aK, aL, aM, aN, p int32
	_ = aM
	g = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	if l1 != 0 {
		goto e
	}
	if l0 == 0 {
		p = g
		goto c
	}
	Fn15013(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = l0
f:
	s = l0 + 124
	f = r
	h = g
	t = l0 + 128
g:
	if l2 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	b = Fn14296(m, 23331332)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	S = Fn14304(m, b, 108, 3, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S <= 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+672))
	x = Fn17098(m, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	if x == 0 {
		goto k
	}
	ad = Fn16220(m, b, c+12, u, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto m
	}
	ak = Fn13638(m, l1, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = ak
n:
	n = 0
	am = Fn15018(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		d = n
		e = b
		goto b
	}
	if z == 0 {
		d = n
		e = b
		goto b
	}
	if h == 0 {
		goto o
	}
	B = 0
	aq = Fn13537(m, l1, 88, B, B)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = aq
p:
	if C == 0 {
		d = n
		e = b
		goto b
	}
q:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+672))
	D = Fn17098(m, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	if D == 0 {
		goto r
	}
	ay = Fn16218(m, b, c+8, u, v)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay == 0 {
		goto s
	}
	if h == 0 {
		goto t
	}
	aC = Fn13537(m, l1, 89, 0, o)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	F = aC
u:
	if F != 0 {
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn17095(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = 0
	e = b
b:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn17095(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn14297(m, e)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	p = d
c:
	m.G0 = c + 16
	return p
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn15013(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l0 != 0 {
		r = q
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I != 0 {
		p = g
		goto c
	}
	s = l1 + 4084
	f = q
	h = 1
	t = l1 + 4088
	goto g
a:
	return 0
h:
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8989168, 492, 8831494)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 20, 786690, i, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = i
	e = 0
	goto b
i:
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8989168, 498, 8831494)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 20, 524295, j, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = j
	e = 0
	goto b
j:
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8989168, 503, 8831494)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 20, 524290, w, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = 0
	e = b
	goto b
k:
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8989168, 509, 8831494)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 20, 524301, k, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = k
	e = b
	goto b
l:
	Fn15026(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15027(m, 8989168, 515, 8831494)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 20, 524297, l, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = l
	e = b
	goto b
m:
	ai = Fn13642(m, l0, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	z = ai
	goto n
o:
	A = 0
	ao = Fn13565(m, l0, 88, A, A)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	C = ao
	goto p
d:
	d = 1
	e = b
	goto b
s:
	Fn17095(m, o)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn15019(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 75497580 {
		goto v
	}
	Fn15013(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
r:
	Fn15026(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15027(m, 8989168, 549, 8831494)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 20, 524301, E, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
t:
	aA = Fn13565(m, l0, 89, 0, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	F = aA
	goto u
v:
	d = 0
	e = b
	goto b
}
func Fn13856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, D, g, r, E, h, s int64
	var F, e, G, f, H, i, I, J, j, K, t, u, v, w, L, N int32
	var O, k, P, Q, R, S, T, U, x, V, W, X, Y, Z, y, aa int32
	var ab, ac, ad, ae, af, z, A, ag, c, ah, ai, aj, l, ak, al, d int32
	var am, an, ao, ap, aq, ar, n, as, at, au, o, av, aw, ax, p, ay int32
	var az, B, aA, aB, C, aC, aD, b int32
	q = 0
	F = m.G0
	e = F - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 112
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l0 == 0 {
		g = q
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H != 0 {
		g = q
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	g = D
e:
	if f != 0 {
		goto j
	}
k:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8978550, 1263, 8824903)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn13998(m, l0, 80, 786691, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = j
b:
	m.G0 = e + 16
	return b
l:
	t = *(*int32)(unsafe.Add(a, uint32(f)+336))
	if t != 0 {
		v = f
		w = t
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+336))
	if u != 0 {
		v = i
		w = u
		goto f
	}
	k = 3
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if P == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	if k != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if Q != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	S = *(*int32)(unsafe.Add(a, uint32(R)+736))
	Fn15908(m, S, 8978550, 1285)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	x = Fn15919(m, U, 8978550, 1286)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(W)+736)) = x
	if x != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	if X == 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8978550, 1288, 8824903)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = 0
	Fn13998(m, l0, 80, 786691, y, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if ab != 0 {
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	if f == ad {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if ae != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+80))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = af + z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	ag = *(*int32)(unsafe.Add(a, uint32(A)+80))
	*(*int32)(unsafe.Add(a, uint32(A)+80)) = ag - z
d:
	c = 1
	switch k {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
		b = c
		goto b
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	if i != 0 {
		goto l
	}
	goto k
a:
	return 0
f:
	L = *(*int32)(unsafe.Add(a, uint32(v)+340))
	N = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, G, e+12, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = N
	goto m
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if ac != 0 {
		goto d
	}
	goto o
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+2576)) = 0
	b = c
	goto b
q:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(B)+116))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+40)))
	if aB&8 != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C < 772 {
		goto g
	}
	if C != 65536 {
		goto t
	}
g:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn13457(m, l0, 1, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+2576)) = 0
	b = c
	goto b
r:
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8978550, 1335, 8824903)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	p = 0
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn13998(m, l0, ay, 234, p, p)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	b = p
	goto b
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+2132))
	if ah == 0 {
		b = c
		goto b
	}
	if g&16384 != 0 {
		b = c
		goto b
	}
	r = 0
	if l0 == 0 {
		h = r
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai != 0 {
		h = r
		goto h
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	h = E
h:
	if h&16384 == 0 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2132)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if aj != 0 {
		b = c
		goto b
	}
	l = 0
	if l0 == l {
		d = l
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak != 0 {
		d = l
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	d = al
i:
	if d != 0 {
		goto u
	}
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8978550, 1327, 8824903)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	o = 0
	Fn13998(m, l0, 80, 786691, o, o)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	b = o
	goto b
u:
	am = *(*int32)(unsafe.Add(a, uint32(d)+740))
	Fn15908(m, am, 8978550, 1317)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(d)+748)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+740)) = s
	ao = Fn13658(m, l0, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		b = c
		goto b
	}
	Fn15026(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15027(m, 8978550, 1323, 8824903)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = 0
	Fn13998(m, l0, 80, 786691, n, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	b = n
	goto b
}
func Fn14194(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, c, j, u, k, b, l, v, w, x, y, z, A, d, B, C int32
	var n, D, E, F, G, H, I, J, o, K, L, N, O, P, p, e int32
	var Q, R, f, S, T, q, U, r, g, s, V, h, W, X, Y, Z int32
	var t, aa, ab, ac, ad, ae, af int32
	_, _ = G, ab
	i = 0
	if l0 == i {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j != 0 {
		goto g
	}
h:
	if c != 0 {
		goto i
	}
j:
	b = 0
k:
	switch j {
	case 0:
		goto l
	case 1, 6:
		goto m
	case 2:
		goto n
	default:
	case 4:
		goto o
	case 5:
		goto d
	}
b:
	return
p:
	Fn15864(m, 9213736, 8986391, 90)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		goto b
	}
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k != 0 {
		b = k
		goto k
	}
	goto j
m:
	L = Fn14232(m, l0, -1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto q
	}
	if b != 0 {
		goto r
	}
s:
	if l0 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Q&2 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = p + R
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn15908(m, S, 8982255, 157)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 0 < q {
		goto t
	}
u:
	if b != 0 {
		goto v
	}
e:
	if l2 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15908(m, ad, 8986391, 119)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
o:
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		goto b
	}
	m.T0[o].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
n:
	if b != 0 {
		goto w
	}
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(z+A)))
	if d < 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if B <= d {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = C + d*20
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Fn14195(m, D+E, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	if b != 0 {
		goto y
	}
z:
	if l2 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15908(m, I, 8986391, 75)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
d:
	Fn14196(m, l0, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto d
	}
	Fn14195(m, l0, l)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return
	}
a:
	return
w:
	x = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, l0, l1, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 2 {
		goto b
	}
	goto x
y:
	G = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, 3, l0, l1, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto z
q:
	if l2 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
r:
	O = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, l0, l1, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 2 {
		goto b
	}
	goto s
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = 20
	g = U + q*r - r
	s = i
A:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn14234(m, V, g, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if h != 0 {
		goto B
	}
C:
	t = s + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t < aa {
		g = g - 20
		s = t
		goto A
	}
	goto u
B:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn14195(m, X+Y, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto C
v:
	ab = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, 3, l0, l1, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn14195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, i, h, e, b, o, j, d, f, p, q, r, g, s, t int32
	var u, v, k, w, l, x, y, z, A, B int32
	n = m.G0
	c = n - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = i & 4096
	if h != 0 {
		goto c
	}
	e = l0
d:
	if i&6 != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = m.T0[y].(func(*base.Module) int32)(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14194(m, e, z, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	e = c + 12
	goto d
e:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	j = o
h:
	if 0 < j {
		goto i
	}
j:
	Fn16515(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto f
g:
	j = -1
	goto h
i:
	d = 0
k:
	f = 0
	if b == f {
		g = f
		goto b
	}
	if d < 0 {
		g = f
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p <= d {
		g = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q+d<<2)))
	g = r
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = m.T0[s].(func(*base.Module) int32)(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14194(m, c+8, t, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = d + 1
	if b == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	l = w
m:
	if k < l {
		d = k
		goto k
	}
	goto j
a:
	return
l:
	l = -1
	goto m
}
func Fn14829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, r, U, e, V, b, s, z, W, A, c, X, k, d, Y, Z int32
	var aa, ab, h, ac, ad, ae, af, ag, ah, B, C, ai, f, aj, ak, al int32
	var am, i, an, ao, ap, aq, ar, as, at, au, av, aw, D, ax, ay, E int32
	var az, aA, aB, F, G, t, l, aC, j, H, I, J, aD, aE, u, v int32
	var K, L, N, O, P, n, o, aF, aG, aH, aI, g, aJ, aK, aL, p int32
	var aM, aN, Q, aO, aP, w, aQ, aR, aS, aT, R, aU, aV, aW, aX, S int32
	var aY, aZ, q, T, a0, a1, a2, x int32
	_ = a1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto l
	}
	e = y
m:
	V = m.G0
	b = V - 176
	m.G0 = b
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(s)
	z = -2
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(W)+16))
	switch A - 713 {
	case 0:
		goto n
	case 1, 4, 5, 6, 7, 9, 11, 12, 15:
		k = s
		goto h
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	case 10:
		c = 23376224
		goto b
	case 13:
		goto r
	case 14:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	default:
	}
	switch A - 409 {
	case 0:
		goto z
	default:
		k = s
	case 6:
		goto A
	}
h:
	if k == 0 {
		p = z
		goto f
	}
	d = Fn15790(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d == 0 {
		p = z
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h = Fn15797(m, 9101737, Z, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if h == 0 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(l2) < uint32(ad) {
		goto C
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	C = 8
	ai = B<<(uint(C)%32) | int32(uint32(B)>>(uint(C)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+174)) = uint16(ai)
	f = 0
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = Fn15795(m, h, b+96, aj, f, f, 23686584, b+174, 2, 8720731, l1, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		g = f
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = Fn15796(m, h, b+16, an, b+96, ao, 23686584, b+174, 2, 8793707, b+15, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		g = f
		goto c
	}
D:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	at = ar & as
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(d)+28))
	av = Fn14416(m, b+16, au, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		g = f
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if D == 255 {
		goto E
	}
	aA = D + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aB == 0 {
		goto i
	}
	if i != 0 {
		goto F
	}
	F = 0
G:
	if F == 0 {
		goto H
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != 0 {
		goto I
	}
	l = 1
J:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if t != aC {
		n = l
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if H < j {
		n = l
		goto e
	}
	if t != 0 {
		goto K
	}
	I = -1
L:
	if j < H {
		goto j
	}
	if j <= 0 {
		goto M
	}
	J = j<<2 - 4
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	u = J + aD
	v = aE + J
	K = j + 1
N:
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(N) < uint32(L) {
		n = l
		goto e
	}
	if uint32(L) < uint32(N) {
		goto j
	}
	O = 4
	P = K - 1
	if 2 <= P {
		u = u - O
		v = v - O
		K = P
		goto N
	}
	o = 0
g:
	if 0 <= o {
		goto i
	}
	g = 1
c:
	Fn15911(m, b+96, 64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn15911(m, b+16, 66)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn15498(m, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	p = g
f:
	m.G0 = b + 176
	if p <= 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM == 0 {
		goto O
	}
P:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = Fn14379(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = 0
	aU = Fn14879(m, aR, aS, aT, R, R, w)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14383(m, w)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	switch aU {
	case 0:
		goto d
	case 1:
		goto Q
	default:
		x = 1
	}
k:
	return x
d:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn14404(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if T == q {
		x = q
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = Fn14871(m, a0, T)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	x = q
	goto k
l:
	r = Fn14408(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	if r == 0 {
		goto d
	}
	e = r
	goto m
a:
	return 0
b:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	k = X
	goto h
p:
	c = 23376336
	goto b
o:
	c = 23376328
	goto b
A:
	c = 23376320
	goto b
n:
	c = 23376312
	goto b
z:
	c = 23376304
	goto b
x:
	c = 23376296
	goto b
v:
	c = 23376288
	goto b
t:
	c = 23376280
	goto b
r:
	c = 23376272
	goto b
q:
	c = 23376264
	goto b
y:
	c = 23376256
	goto b
w:
	c = 23376248
	goto b
u:
	c = 23376240
	goto b
s:
	c = 23376232
	goto b
B:
	p = 0
	goto f
C:
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8981671, 404, 8788609)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn15028(m, 57, 230, 8427698, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = 0
	goto c
R:
	g = f
	goto c
E:
	Fn15026(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15027(m, 8981671, 430, 8788609)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 57, 121, E, E)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = f
	goto c
i:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = Fn15796(m, h, b+16, aF, b+96, aG, 23686584, b+174, 2, 8793707, b+15, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto D
	}
	goto R
F:
	F = e
	goto G
H:
	if e != 0 {
		goto S
	}
	G = base.B2i32(i != 0)
T:
	o = G
	goto g
S:
	G = -1
	goto T
I:
	l = -1
	goto J
e:
	o = n
	goto g
K:
	I = 1
	goto L
j:
	n = I
	goto e
M:
	o = 0
	goto g
O:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = Fn14857(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	if Q == 0 {
		goto d
	}
	goto P
Q:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aX + S
	return S
}
func Fn14860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d4, d5, bB, d6, bC, d7, d8, d9, ea, eb, bD, ec, ed, ee, u int32
	var v, w, ef, bE, eg, x, k, bF, bG, bH, y, bI, bJ, z, A, bK int32
	var bL, B, C, bM, D, E, bN, F, G, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, eh, H, bW, bX, I, bY, J, K, bZ, L, N, b0, O, P, b1 int32
	var b2, Q, f, R, S, T, ei, b3, ej, U, l, b4, b5, b6, V, b7 int32
	var b8, W, X, b9, ca, Y, Z, cb, aa, ab, cc, ac, ad, cd, ce, cf int32
	var cg, ch, ci, cj, ck, ek, ae, cl, cm, af, cn, ag, ah, co, ai, aj int32
	var cp, ak, al, cq, cr, am, el, em, cs, en, eo, ep, eq, ct, er, cu int32
	var an, es, cv, et, eu, ev, ew, ex, ey, ez, eA, eB, c, g, ao, ap int32
	var eC, cw, eD, aq, n, cx, cy, cz, ar, cA, cB, as, at, cC, cD, au int32
	var av, cE, aw, ax, cF, ay, az, cG, cH, cI, cJ, cK, cL, cM, cN, eE int32
	var aA, cO, cP, aB, cQ, aC, aD, cR, aE, aF, cS, aG, aH, cT, cU, aI int32
	var h, aJ, aK, aL, eF, cV, eG, aM, o, cW, cX, cY, aN, cZ, c0, aO int32
	var aP, c1, c2, aQ, aR, c3, aS, aT, c4, aU, aV, c5, c6, c7, c8, c9 int32
	var da, db, dc, eH, aW, dd, de, aX, df, aY, aZ, dg, a0, a1, dh, a2 int32
	var a3, di, dj, a4, eI, dk, dl, eJ, b, eK, eL, e, eM, eN, eO, dm int32
	var i, a5, a6, a7, eP, dn, eQ, a8, p, do, dp, dq, a9, dr, ds, ba int32
	var bb, dt, du, bc, bd, dv, be, bf, dw, bg, bh, dx, dy, dz, dA, dB int32
	var dC, dD, dE, eR, bi, dF, dG, bj, dH, bk, bl, dI, bm, bn, dJ, bo int32
	var bp, dK, dL, bq, eS, eT, eU, eV, eW, eX, eY, eZ, e0, dM, e1, e2 int32
	var dN, e3, e4, dO, e5, e6, e7, d, dP, e8, dQ, br, e9, q, dR, r int32
	var bs, bt, dS, dT, fa, fb, bu, bv, bw, dU, fc, fd, bx, fe, ff, dV int32
	var dW, fg, by, dX, dY, dZ, fh, fi, fj, d0, d1, fk, bz, fl, fm, fn int32
	var d2, bA, fo, fp, fq, fr, fs, ft, d3, s, fu, fv, fw, t int32
	j = 0
	if l1 == j {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bC == 0 {
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if d7 == 0 {
		goto f
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	if base.B2i32(d9 != 0) == 0 {
		goto t
	}
f:
	Fn15026(m)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	Fn15027(m, 8988868, 381, 8587187)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bD = 0
	Fn15028(m, 16, 103, bD, bD)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	return 0
s:
	Fn15026(m)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn15027(m, 8988868, 374, 8587187)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bB = 0
	Fn15028(m, 16, 786690, bB, bB)
	a = m.M
	d6 = m.ExcPending
	if d6 == 0 {
		return 0
	}
a:
	return 0
t:
	if l2 == 0 {
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ed == 0 {
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ee != 0 {
		goto c
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = v - 1
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if ef&4 != 0 {
		goto u
	}
	if v == 0 {
		goto v
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(eh+w<<2)))
	bW = 0
	bX = 16
	I = int32(uint32(H) >> (uint(bX) % 32))
	if I != 0 {
		goto w
	}
	bY = bW
x:
	if I != 0 {
		goto y
	}
	J = H
z:
	K = int32(uint32(J) >> 8)
	if K != 0 {
		goto A
	}
	bZ = 0
B:
	if K != 0 {
		goto C
	}
	L = J
D:
	N = int32(uint32(L) >> 4)
	if N != 0 {
		goto E
	}
	b0 = 0
F:
	if N != 0 {
		goto G
	}
	O = L
H:
	P = int32(uint32(O) >> 2)
	if P != 0 {
		goto I
	}
	b1 = 0
J:
	if P != 0 {
		goto K
	}
	b2 = O
L:
	Q = w<<5 | base.B2i32(H != bW) | bY | bZ | b0 | b1 + base.B2i32(1 < uint32(b2))
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = S - 1
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ei&4 != 0 {
		goto M
	}
	if S == 0 {
		goto N
	}
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(ek+T<<2)))
	cl = 0
	cm = 16
	af = int32(uint32(ae) >> (uint(cm) % 32))
	if af != 0 {
		goto O
	}
	cn = cl
P:
	if af != 0 {
		goto Q
	}
	ag = ae
R:
	ah = int32(uint32(ag) >> 8)
	if ah != 0 {
		goto S
	}
	co = 0
T:
	if ah != 0 {
		goto U
	}
	ai = ag
V:
	aj = int32(uint32(ai) >> 4)
	if aj != 0 {
		goto W
	}
	cp = 0
X:
	if aj != 0 {
		goto Y
	}
	ak = ai
Z:
	al = int32(uint32(ak) >> 2)
	if al != 0 {
		goto aa
	}
	cq = 0
ab:
	if al != 0 {
		goto ac
	}
	cr = ak
ad:
	am = T<<5 | base.B2i32(ae != cl) | cn | co | cp | cq + base.B2i32(1 < uint32(cr))
h:
	if Q <= am+1 {
		goto ae
	}
c:
	Fn15026(m)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	Fn15027(m, 8988868, 392, 8587187)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cs = 0
	Fn15028(m, 16, 122, cs, cs)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	return 0
ae:
	if l3 == 0 {
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if base.B2i32(eo != 0) == 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	Fn15027(m, 8988868, 402, 8587187)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	ct = 0
	Fn15028(m, 16, 164, ct, ct)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	return 0
u:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < bE {
		goto af
	}
	bU = u
ag:
	if v != 0 {
		goto ah
	}
	bV = 0
ai:
	Q = bV
	goto g
af:
	eg = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = eg
	k = w
	bF = u
	bG = bE
	bH = u
aj:
	if k != 0 {
		goto ak
	}
	y = -1
al:
	bI = 0
	bJ = 16
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	A = int32(uint32(z) >> (uint(bJ) % 32))
	if A != 0 {
		goto am
	}
	bK = bI
an:
	bL = 0
	if A != 0 {
		goto ao
	}
	B = z
ap:
	C = int32(uint32(B) >> 8)
	if C != 0 {
		goto aq
	}
	bM = bL
ar:
	if C != 0 {
		goto as
	}
	D = B
at:
	E = int32(uint32(D) >> 4)
	if E != 0 {
		goto au
	}
	bN = 0
av:
	if E != 0 {
		goto aw
	}
	F = D
ax:
	G = int32(uint32(F) >> 2)
	if G != 0 {
		goto ay
	}
	bO = 0
az:
	if G != 0 {
		goto aA
	}
	bP = F
aB:
	if k != 0 {
		goto aC
	}
	bQ = bK | base.B2i32(z != bL) | bM | bN | bO + base.B2i32(1 < uint32(bP))
aD:
	bR = (y^-1)&32 + bF + bQ
	bS = 1
	bT = bG - bS
	if bT != 0 {
		x = x + 4
		k = k - bS
		bF = bR
		bG = bT
		bH = y
		goto aj
	}
	bU = bR
	goto ag
ak:
	y = bH
	goto al
am:
	bK = bJ
	goto an
ao:
	B = A
	goto ap
aq:
	bM = 8
	goto ar
as:
	D = C
	goto at
au:
	bN = 4
	goto av
aw:
	F = E
	goto ax
ay:
	bO = 2
	goto az
aA:
	bP = G
	goto aB
aC:
	bQ = bI
	goto aD
ah:
	bV = bU
	goto ai
v:
	Q = 0
	goto g
w:
	bY = bX
	goto x
y:
	J = I
	goto z
A:
	bZ = 8
	goto B
C:
	L = K
	goto D
E:
	b0 = 4
	goto F
G:
	O = N
	goto H
I:
	b1 = 2
	goto J
K:
	b2 = P
	goto L
M:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < b3 {
		goto aE
	}
	cj = R
aF:
	if S != 0 {
		goto aG
	}
	ck = 0
aH:
	am = ck
	goto h
aE:
	ej = *(*int32)(unsafe.Add(a, uint32(f)))
	U = ej
	l = T
	b4 = R
	b5 = b3
	b6 = R
aI:
	if l != 0 {
		goto aJ
	}
	V = -1
aK:
	b7 = 0
	b8 = 16
	W = *(*int32)(unsafe.Add(a, uint32(U)))
	X = int32(uint32(W) >> (uint(b8) % 32))
	if X != 0 {
		goto aL
	}
	b9 = b7
aM:
	ca = 0
	if X != 0 {
		goto aN
	}
	Y = W
aO:
	Z = int32(uint32(Y) >> 8)
	if Z != 0 {
		goto aP
	}
	cb = ca
aQ:
	if Z != 0 {
		goto aR
	}
	aa = Y
aS:
	ab = int32(uint32(aa) >> 4)
	if ab != 0 {
		goto aT
	}
	cc = 0
aU:
	if ab != 0 {
		goto aV
	}
	ac = aa
aW:
	ad = int32(uint32(ac) >> 2)
	if ad != 0 {
		goto aX
	}
	cd = 0
aY:
	if ad != 0 {
		goto aZ
	}
	ce = ac
a0:
	if l != 0 {
		goto a1
	}
	cf = b9 | base.B2i32(W != ca) | cb | cc | cd + base.B2i32(1 < uint32(ce))
a2:
	cg = (V^-1)&32 + b4 + cf
	ch = 1
	ci = b5 - ch
	if ci != 0 {
		U = U + 4
		l = l - ch
		b4 = cg
		b5 = ci
		b6 = V
		goto aI
	}
	cj = cg
	goto aF
aJ:
	V = b6
	goto aK
aL:
	b9 = b8
	goto aM
aN:
	Y = X
	goto aO
aP:
	cb = 8
	goto aQ
aR:
	aa = Z
	goto aS
aT:
	cc = 4
	goto aU
aV:
	ac = ab
	goto aW
aX:
	cd = 2
	goto aY
aZ:
	ce = ad
	goto a0
a1:
	cf = b7
	goto a2
aG:
	ck = cj
	goto aH
N:
	am = 0
	goto h
O:
	cn = cm
	goto P
Q:
	ag = af
	goto R
S:
	co = 8
	goto T
U:
	ai = ah
	goto V
W:
	cp = 4
	goto X
Y:
	ak = aj
	goto Z
aa:
	cq = 2
	goto ab
ac:
	cr = al
	goto ad
i:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cu != 0 {
		cv = cu
		goto j
	}
	an = Fn14857(m, l0)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	if an != 0 {
		cv = an
		goto j
	}
	return 0
j:
	et = Fn14858(m, cv, l1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et == 0 {
		t = j
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ew = Fn14411(m, ev, l2)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew == 0 {
		t = j
		goto d
	}
	if l3 == 0 {
		goto k
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ey == 0 {
		goto k
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eA = Fn14411(m, ez, l3)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == 0 {
		t = j
		goto d
	}
a3:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	if fh <= 0 {
		goto a4
	}
	fi = *(*int32)(unsafe.Add(a, uint32(dZ)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	d0 = fj & 1
a5:
	if d0 != 0 {
		goto a6
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn14472(m, fv)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	t = 1
d:
	return t
k:
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = ao - 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if eC&4 != 0 {
		goto a7
	}
	if ao == 0 {
		goto a8
	}
	eE = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(eE+ap<<2)))
	cO = 0
	cP = 16
	aB = int32(uint32(aA) >> (uint(cP) % 32))
	if aB != 0 {
		goto a9
	}
	cQ = cO
ba:
	if aB != 0 {
		goto bb
	}
	aC = aA
bc:
	aD = int32(uint32(aC) >> 8)
	if aD != 0 {
		goto bd
	}
	cR = 0
be:
	if aD != 0 {
		goto bf
	}
	aE = aC
bg:
	aF = int32(uint32(aE) >> 4)
	if aF != 0 {
		goto bh
	}
	cS = 0
bi:
	if aF != 0 {
		goto bj
	}
	aG = aE
bk:
	aH = int32(uint32(aG) >> 2)
	if aH != 0 {
		goto bl
	}
	cT = 0
bm:
	if aH != 0 {
		goto bn
	}
	cU = aG
bo:
	aI = ap<<5 | base.B2i32(aA != cO) | cQ | cR | cS | cT + base.B2i32(1 < uint32(cU))
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = aK - 1
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if eF&4 != 0 {
		goto bp
	}
	if aK == 0 {
		goto bq
	}
	eH = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = *(*int32)(unsafe.Add(a, uint32(eH+aL<<2)))
	dd = 0
	de = 16
	aX = int32(uint32(aW) >> (uint(de) % 32))
	if aX != 0 {
		goto br
	}
	df = dd
bs:
	if aX != 0 {
		goto bt
	}
	aY = aW
bu:
	aZ = int32(uint32(aY) >> 8)
	if aZ != 0 {
		goto bv
	}
	dg = 0
bw:
	if aZ != 0 {
		goto bx
	}
	a0 = aY
by:
	a1 = int32(uint32(a0) >> 4)
	if a1 != 0 {
		goto bz
	}
	dh = 0
bA:
	if a1 != 0 {
		goto bB
	}
	a2 = a0
bC:
	a3 = int32(uint32(a2) >> 2)
	if a3 != 0 {
		goto bD
	}
	di = 0
bE:
	if a3 != 0 {
		goto bF
	}
	dj = a2
bG:
	a4 = aL<<5 | base.B2i32(aW != dd) | df | dg | dh | di + base.B2i32(1 < uint32(dj))
m:
	eI = base.I32_div_s(a4+1, int32(2))
	if aI <= eI+3 {
		goto bH
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = Fn14379(m, eJ)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if b == 0 {
		by = 0
		goto n
	}
	Fn14384(m, b)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	e = Fn14386(m, b)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	if eO == 407 {
		goto bI
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eV = Fn14411(m, e, eU)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV == 0 {
		d = c
		goto b
	}
bJ:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eZ = Fn14485(m, eX, eY)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ == 0 {
		d = c
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e1 = Fn14447(m, dM, dM, e)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if e1 == 0 {
		d = c
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e3 = Fn14447(m, dN, dN, 23346280)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 == 0 {
		d = c
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e6 = Fn14396(m, dO, 0, dO, e5, b)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	d = base.B2i32(e6 != 0)
b:
	if b != 0 {
		goto bK
	}
o:
	Fn14383(m, b)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	by = d
n:
	if by != 0 {
		goto a3
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = dY
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = dY
	return 0
a7:
	cw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < cw {
		goto bL
	}
	cM = c
bM:
	if ao != 0 {
		goto bN
	}
	cN = 0
bO:
	aI = cN
	goto l
bL:
	eD = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = eD
	n = ap
	cx = c
	cy = cw
	cz = c
bP:
	if n != 0 {
		goto bQ
	}
	ar = -1
bR:
	cA = 0
	cB = 16
	as = *(*int32)(unsafe.Add(a, uint32(aq)))
	at = int32(uint32(as) >> (uint(cB) % 32))
	if at != 0 {
		goto bS
	}
	cC = cA
bT:
	cD = 0
	if at != 0 {
		goto bU
	}
	au = as
bV:
	av = int32(uint32(au) >> 8)
	if av != 0 {
		goto bW
	}
	cE = cD
bX:
	if av != 0 {
		goto bY
	}
	aw = au
bZ:
	ax = int32(uint32(aw) >> 4)
	if ax != 0 {
		goto b0
	}
	cF = 0
b1:
	if ax != 0 {
		goto b2
	}
	ay = aw
b3:
	az = int32(uint32(ay) >> 2)
	if az != 0 {
		goto b4
	}
	cG = 0
b5:
	if az != 0 {
		goto b6
	}
	cH = ay
b7:
	if n != 0 {
		goto b8
	}
	cI = cC | base.B2i32(as != cD) | cE | cF | cG + base.B2i32(1 < uint32(cH))
b9:
	cJ = (ar^-1)&32 + cx + cI
	cK = 1
	cL = cy - cK
	if cL != 0 {
		aq = aq + 4
		n = n - cK
		cx = cJ
		cy = cL
		cz = ar
		goto bP
	}
	cM = cJ
	goto bM
bQ:
	ar = cz
	goto bR
bS:
	cC = cB
	goto bT
bU:
	au = at
	goto bV
bW:
	cE = 8
	goto bX
bY:
	aw = av
	goto bZ
b0:
	cF = 4
	goto b1
b2:
	ay = ax
	goto b3
b4:
	cG = 2
	goto b5
b6:
	cH = az
	goto b7
b8:
	cI = cA
	goto b9
bN:
	cN = cM
	goto bO
a8:
	aI = 0
	goto l
a9:
	cQ = cP
	goto ba
bb:
	aC = aB
	goto bc
bd:
	cR = 8
	goto be
bf:
	aE = aD
	goto bg
bh:
	cS = 4
	goto bi
bj:
	aG = aF
	goto bk
bl:
	cT = 2
	goto bm
bn:
	cU = aH
	goto bo
bp:
	cV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < cV {
		goto ca
	}
	db = aJ
cb:
	if aK != 0 {
		goto cc
	}
	dc = 0
cd:
	a4 = dc
	goto m
ca:
	eG = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = eG
	o = aL
	cW = aJ
	cX = cV
	cY = aJ
ce:
	if o != 0 {
		goto cf
	}
	aN = -1
cg:
	cZ = 0
	c0 = 16
	aO = *(*int32)(unsafe.Add(a, uint32(aM)))
	aP = int32(uint32(aO) >> (uint(c0) % 32))
	if aP != 0 {
		goto ch
	}
	c1 = cZ
ci:
	c2 = 0
	if aP != 0 {
		goto cj
	}
	aQ = aO
ck:
	aR = int32(uint32(aQ) >> 8)
	if aR != 0 {
		goto cl
	}
	c3 = c2
cm:
	if aR != 0 {
		goto cn
	}
	aS = aQ
co:
	aT = int32(uint32(aS) >> 4)
	if aT != 0 {
		goto cp
	}
	c4 = 0
cq:
	if aT != 0 {
		goto cr
	}
	aU = aS
cs:
	aV = int32(uint32(aU) >> 2)
	if aV != 0 {
		goto ct
	}
	c5 = 0
cu:
	if aV != 0 {
		goto cv
	}
	c6 = aU
cw:
	if o != 0 {
		goto cx
	}
	c7 = c1 | base.B2i32(aO != c2) | c3 | c4 | c5 + base.B2i32(1 < uint32(c6))
cy:
	c8 = (aN^-1)&32 + cW + c7
	c9 = 1
	da = cX - c9
	if da != 0 {
		aM = aM + 4
		o = o - c9
		cW = c8
		cX = da
		cY = aN
		goto ce
	}
	db = c8
	goto cb
cf:
	aN = cY
	goto cg
ch:
	c1 = c0
	goto ci
cj:
	aQ = aP
	goto ck
cl:
	c3 = 8
	goto cm
cn:
	aS = aR
	goto co
cp:
	c4 = 4
	goto cq
cr:
	aU = aT
	goto cs
ct:
	c5 = 2
	goto cu
cv:
	c6 = aV
	goto cw
cx:
	c7 = cZ
	goto cy
cc:
	dc = db
	goto cd
bq:
	a4 = 0
	goto m
br:
	df = de
	goto bs
bt:
	aY = aX
	goto bu
bv:
	dg = 8
	goto bw
bx:
	a0 = aZ
	goto by
bz:
	dh = 4
	goto bA
bB:
	a2 = a1
	goto bC
bD:
	di = 2
	goto bE
bF:
	dj = a3
	goto bG
bH:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = dl
	by = 1
	goto n
bI:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dm
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a7 = a6 - 1
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if eP&4 != 0 {
		goto cz
	}
	if a6 == 0 {
		goto cA
	}
	eR = *(*int32)(unsafe.Add(a, uint32(i)))
	bi = *(*int32)(unsafe.Add(a, uint32(eR+a7<<2)))
	dF = 0
	dG = 16
	bj = int32(uint32(bi) >> (uint(dG) % 32))
	if bj != 0 {
		goto cB
	}
	dH = dF
cC:
	if bj != 0 {
		goto cD
	}
	bk = bi
cE:
	bl = int32(uint32(bk) >> 8)
	if bl != 0 {
		goto cF
	}
	dI = 0
cG:
	if bl != 0 {
		goto cH
	}
	bm = bk
cI:
	bn = int32(uint32(bm) >> 4)
	if bn != 0 {
		goto cJ
	}
	dJ = 0
cK:
	if bn != 0 {
		goto cL
	}
	bo = bm
cM:
	bp = int32(uint32(bo) >> 2)
	if bp != 0 {
		goto cN
	}
	dK = 0
cO:
	if bp != 0 {
		goto cP
	}
	dL = bo
cQ:
	bq = a7<<5 | base.B2i32(bi != dF) | dH | dI | dJ | dK + base.B2i32(1 < uint32(dL))
p:
	eS = Fn14426(m, e, bq-1)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if eS != 0 {
		goto bJ
	}
	d = c
	goto b
cz:
	dn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < dn {
		goto cR
	}
	dD = a5
cS:
	if a6 != 0 {
		goto cT
	}
	dE = 0
cU:
	bq = dE
	goto p
cR:
	eQ = *(*int32)(unsafe.Add(a, uint32(i)))
	a8 = eQ
	p = a7
	do = a5
	dp = dn
	dq = a5
cV:
	if p != 0 {
		goto cW
	}
	a9 = -1
cX:
	dr = 0
	ds = 16
	ba = *(*int32)(unsafe.Add(a, uint32(a8)))
	bb = int32(uint32(ba) >> (uint(ds) % 32))
	if bb != 0 {
		goto cY
	}
	dt = dr
cZ:
	du = 0
	if bb != 0 {
		goto c0
	}
	bc = ba
c1:
	bd = int32(uint32(bc) >> 8)
	if bd != 0 {
		goto c2
	}
	dv = du
c3:
	if bd != 0 {
		goto c4
	}
	be = bc
c5:
	bf = int32(uint32(be) >> 4)
	if bf != 0 {
		goto c6
	}
	dw = 0
c7:
	if bf != 0 {
		goto c8
	}
	bg = be
c9:
	bh = int32(uint32(bg) >> 2)
	if bh != 0 {
		goto da
	}
	dx = 0
db:
	if bh != 0 {
		goto dc
	}
	dy = bg
dd:
	if p != 0 {
		goto de
	}
	dz = dt | base.B2i32(ba != du) | dv | dw | dx + base.B2i32(1 < uint32(dy))
df:
	dA = (a9^-1)&32 + do + dz
	dB = 1
	dC = dp - dB
	if dC != 0 {
		a8 = a8 + 4
		p = p - dB
		do = dA
		dp = dC
		dq = a9
		goto cV
	}
	dD = dA
	goto cS
cW:
	a9 = dq
	goto cX
cY:
	dt = ds
	goto cZ
c0:
	bc = bb
	goto c1
c2:
	dv = 8
	goto c3
c4:
	be = bd
	goto c5
c6:
	dw = 4
	goto c7
c8:
	bg = bf
	goto c9
da:
	dx = 2
	goto db
dc:
	dy = bh
	goto dd
de:
	dz = dr
	goto df
cT:
	dE = dD
	goto cU
cA:
	bq = 0
	goto p
cB:
	dH = dG
	goto cC
cD:
	bk = bj
	goto cE
cF:
	dI = 8
	goto cG
cH:
	bm = bl
	goto cI
cJ:
	dJ = 4
	goto cK
cL:
	bo = bn
	goto cM
cN:
	dK = 2
	goto cO
cP:
	dL = bp
	goto cQ
bK:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dP != 0 {
		goto dg
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dQ = e8 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dQ
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, uint32(e9+dQ<<2)))
	if uint32(br) <= uint32(q) {
		goto q
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = br - q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dR - r
	bs = 1
	bt = (dR - bs) & 15
	if r&bs == 0 {
		bu = r
		bv = bt
		goto r
	}
	dS = 1
	dT = r - dS
	if bt != 0 {
		bu = dT
		bv = bt - dS
		goto r
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fb
	bu = dT
	bv = 15
r:
	if br == q+bs {
		goto q
	}
	bw = bv
	dU = bu
dh:
	if bw == 0 {
		goto di
	}
	bx = bw - 1
dj:
	if bx != 0 {
		goto dk
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ff
	dV = 15
dl:
	dW = dU - 2
	if dW != 0 {
		bw = dV
		dU = dW
		goto dh
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	goto o
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dP - 1
	goto o
di:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fd
	bx = 15
	goto dj
dk:
	dV = bx - 1
	goto dl
a4:
	d0 = 0
	goto a5
a6:
	d1 = 0
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bz = Fn14379(m, fk)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn14472(m, fm)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d2
	if bz == d2 {
		s = d1
		goto e
	}
	bA = Fn14471(m)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bA
	if bA == 0 {
		s = d1
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fq = Fn14473(m, bA, fp, bz)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if fq != 0 {
		s = 1
		goto e
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn14472(m, fs)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d3
	s = d3
e:
	Fn14383(m, bz)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	return s
}
func Fn15493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, q, r, s, t, u, v, j, w, k, x, y, i, g, f int32
	var h, c, d, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, e, X, Y, l, Z, n int32
	var o, aa, ab, ac, ad, ae int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn15906(m, 64, 8986797, 34)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8986797, 59, 8696469)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 6, 524294, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	k = Fn15834(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if k != 0 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n - o
	if n <= o {
		goto l
	}
e:
	return 0
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	r = Fn16045(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto i
	}
	Fn15908(m, b, 8986797, 42)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	i = 0
	g = i
	f = i
	h = i
	c = p
	d = 0
c:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	switch z {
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
	default:
		e = d
	}
b:
	c = c + 8
	d = e
	goto c
m:
	if f+d != 4 {
		goto d
	}
	if h&-3 != 0 {
		goto d
	}
	if g&-3 != 0 {
		goto d
	}
	return b
f:
	e = 1
	goto b
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		e = d
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
u:
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if T != 0 {
		e = d
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	g = g + 1
	c = c + 8
	goto c
t:
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if R != 0 {
		e = d
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	g = g + 1
	c = c + 8
	goto c
w:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P != 0 {
		e = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	h = h + 1
	c = c + 8
	goto c
v:
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if N != 0 {
		e = d
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	h = h + 1
	c = c + 8
	goto c
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if K != 0 {
		e = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	c = c + 8
	goto c
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if I != 0 {
		e = d
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	f = f + 1
	c = c + 8
	goto c
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if G != 0 {
		e = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	goto f
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if E != 0 {
		e = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	c = c + 8
	goto c
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C != 0 {
		e = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	f = f + 1
	c = c + 8
	goto c
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if A != 0 {
		e = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	f = f + 1
	c = c + 8
	goto c
d:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8986797, 150, 8696469)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 6, 193, l, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, aa, 8986797, 170)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn16042(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn15908(m, b, 8986797, 173)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn15862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, J, b, K, L, A, N, f, O, P, Q, R, S, c, i, d int32
	var B, C, T, o, U, D, V, j, r, s, t, u, v, E, F, W int32
	var w, G, X, H, Y, Z, k, aa, ab, ac, ad, ae, x, af, l, ag int32
	var h, p, ah, y, ai, aj, ak, al, z, I, n, am, q int32
	var e int64
	g = 0
	J = m.G0
	b = J - 112
	m.G0 = b
	if l0 == g {
		goto g
	}
	f = Fn15919(m, l1, 8980388, 325)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f == 0 {
		q = g
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 1 {
		goto h
	}
	Fn15908(m, f, 8980388, 329)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = g
c:
	m.G0 = b + 112
	return q
g:
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8980388, 321, 8546880)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 15, 786690, A, A)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		q = g
		goto c
	}
a:
	return 0
b:
	Fn15908(m, f, 8980388, 388)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = n
	goto c
i:
	c = b + 48
	i = g
	d = f
j:
	B = 58
	C = Fn28014(m, d, B)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if T == B {
		goto k
	}
	o = 0
l:
	if o == 0 {
		goto m
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(D)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if V == D {
		goto n
	}
	j = o + 1
o:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	r = 64
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	s = Fn28022(m, d)
	a = m.M
	if uint32(r) <= uint32(s) {
		goto p
	}
	t = s
q:
	if s == 0 {
		goto e
	}
	u = d
	v = c
	E = t
r:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if F == 0 {
		goto e
	}
	W = F & 223
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(W)
	w = 1
	G = E - w
	if G != 0 {
		u = u + w
		v = v + w
		E = G
		goto r
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = Fn15850(m, X, b+36)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if H != 0 {
		goto s
	}
	k = 0
t:
	if i == 0 {
		goto u
	}
	if k == 0 {
		l = i
		goto d
	}
	if k == i {
		l = i
		goto d
	}
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8980388, 359, 8546880)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn15028(m, 15, 118, 9259336, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
v:
	n = 0
	goto b
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if R != 0 {
		goto i
	}
	n = g
	goto b
w:
	if uint32(j) <= uint32(f) {
		goto x
	}
	h = l
	p = f
y:
	ah = Fn28022(m, p)
	a = m.M
	y = Fn15857(m, l0, h, p)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if h == 0 {
		goto z
	}
	if h == y {
		z = h
		goto f
	}
	Fn15026(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15027(m, 8980388, 378, 8546880)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Fn15028(m, 15, 786691, 8958221, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto v
d:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ag != 0 {
		i = l
		d = j
		goto j
	}
	goto w
n:
	Fn15026(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn15027(m, 8980388, 349, 8546880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 15, 117, x, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	n = x
	goto b
k:
	o = C
	goto l
m:
	U = Fn28022(m, d)
	a = m.M
	j = U + d
	goto o
p:
	t = r
	goto q
s:
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	k = Z
	goto t
u:
	l = k
	goto d
x:
	n = l
	goto b
A:
	n = z
	goto b
f:
	I = p + ah + 1
	if uint32(I) < uint32(j) {
		h = z
		p = I
		goto y
	}
	goto A
z:
	z = y
	goto f
}
func Fn16389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, ax, c, d, g, n, o, p, ay, N, az, q, j, O, P, Q int32
	var r, R, S, s, t, T, U, u, v, V, w, x, W, y, z, X int32
	var Y, Z, aa, ab, ac, ad, ae, aA, A, af, ag, B, ah, C, D, ai int32
	var E, F, aj, G, H, ak, al, I, J, am, aB, K, aC, aD, aE, aF int32
	var an, aG, aH, aI, ao, ap, aJ, aK, aL, aM, aq, ar, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, as, bb, at, i, L, k, bc, bd, be, h, bf, bg int32
	var l, bh, bi, f, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, au, av, bA, aw, bB, bC, bD, bE, bF, b int32
	e = 0
	ax = m.G0
	c = ax - 96
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g != 0 {
		goto h
	}
	J = e
i:
	am = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if am == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(am)))
	K = aB
k:
	aC = Fn14316(m, l0, l2, 128)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = e
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == 912 {
		goto l
	}
	an = 9134332
m:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = an
	aG = Fn14335(m, l0, 9292837, c+80)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG <= 0 {
		b = e
		goto b
	}
	if l3 == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aI == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	ao = 0
	if ao < K {
		goto n
	}
	ap = ao
o:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ap + 2
	aJ = Fn14335(m, l0, 9345233, c - -64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ <= 0 {
		b = e
		goto b
	}
	aq = 9158505
	ar = 9158373
p:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = Fn15259(m, l0, aq, aN, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		b = e
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aR = Fn15259(m, l0, ar, aQ, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		b = e
		goto b
	}
	if l3 == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aU = Fn15259(m, l0, 9158356, aT, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		b = e
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aX = Fn15259(m, l0, 9159684, aW, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		b = e
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a0 = Fn15259(m, l0, 9159665, aZ, l2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		b = e
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a3 = Fn15259(m, l0, 9159673, a2, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		b = e
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a6 = Fn15259(m, l0, 9159654, a5, l2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		b = e
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a9 = Fn15259(m, l0, 9158389, a8, l2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		b = e
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if as == 0 {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bb
r:
	if at <= 0 {
		goto e
	}
	i = e
s:
	L = *(*int32)(unsafe.Add(a, uint32(d)+72))
	k = 0
	if L == k {
		h = k
		goto c
	}
	if i < 0 {
		h = k
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if bc <= i {
		h = k
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd+i<<2)))
	h = be
c:
	bf = Fn14316(m, l0, l2, 128)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto t
	}
	l = i + 3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	bh = Fn14335(m, l0, 9159434, c+32)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh <= 0 {
		goto u
	}
	f = 0
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = Fn15259(m, l0, 9357320, bj, l2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		b = f
		goto b
	}
	bm = Fn14316(m, l0, l2, 128)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		b = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	bo = Fn14335(m, l0, 9159407, c+16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo <= 0 {
		b = f
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = Fn15259(m, l0, 9357320, bq, l2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		b = f
		goto b
	}
	bt = Fn14316(m, l0, l2, 128)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		b = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	bv = Fn14335(m, l0, 9159419, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv <= 0 {
		b = f
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	by = Fn15259(m, l0, 9357320, bx, l2)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		b = f
		goto b
	}
	au = l - 2
	av = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if av == 0 {
		goto v
	}
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bA
w:
	if au < aw {
		i = au
		goto s
	}
e:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC == 912 {
		goto x
	}
f:
	b = 1
b:
	m.G0 = c + 96
	return b
h:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = o - 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ay&4 != 0 {
		goto y
	}
	if o == 0 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(aA+p<<2)))
	af = 0
	ag = 16
	B = int32(uint32(A) >> (uint(ag) % 32))
	if B != 0 {
		goto A
	}
	ah = af
B:
	if B != 0 {
		goto C
	}
	C = A
D:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto E
	}
	ai = 0
F:
	if D != 0 {
		goto G
	}
	E = C
H:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto I
	}
	aj = 0
J:
	if F != 0 {
		goto K
	}
	G = E
L:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto M
	}
	ak = 0
N:
	if H != 0 {
		goto O
	}
	al = G
P:
	I = p<<5 | base.B2i32(A != af) | ah | ai | aj | ak + base.B2i32(1 < uint32(al))
g:
	J = I
	goto i
y:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < N {
		goto Q
	}
	ad = n
R:
	if o != 0 {
		goto S
	}
	ae = 0
T:
	I = ae
	goto g
Q:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	q = az
	j = p
	O = n
	P = N
	Q = n
U:
	if j != 0 {
		goto V
	}
	r = -1
W:
	R = 0
	S = 16
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	t = int32(uint32(s) >> (uint(S) % 32))
	if t != 0 {
		goto X
	}
	T = R
Y:
	U = 0
	if t != 0 {
		goto Z
	}
	u = s
aa:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto ab
	}
	V = U
ac:
	if v != 0 {
		goto ad
	}
	w = u
ae:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto af
	}
	W = 0
ag:
	if x != 0 {
		goto ah
	}
	y = w
ai:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto aj
	}
	X = 0
ak:
	if z != 0 {
		goto al
	}
	Y = y
am:
	if j != 0 {
		goto an
	}
	Z = T | base.B2i32(s != U) | V | W | X + base.B2i32(1 < uint32(Y))
ao:
	aa = (r^-1)&32 + O + Z
	ab = 1
	ac = P - ab
	if ac != 0 {
		q = q + 4
		j = j - ab
		O = aa
		P = ac
		Q = r
		goto U
	}
	ad = aa
	goto R
V:
	r = Q
	goto W
X:
	T = S
	goto Y
Z:
	u = t
	goto aa
ab:
	V = 8
	goto ac
ad:
	w = v
	goto ae
af:
	W = 4
	goto ag
ah:
	y = x
	goto ai
aj:
	X = 2
	goto ak
al:
	Y = z
	goto am
an:
	Z = R
	goto ao
S:
	ae = ad
	goto T
z:
	I = 0
	goto g
A:
	ah = ag
	goto B
C:
	C = B
	goto D
E:
	ai = 8
	goto F
G:
	E = D
	goto H
I:
	aj = 4
	goto J
K:
	G = F
	goto L
M:
	ak = 2
	goto N
O:
	al = H
	goto P
j:
	K = -1
	goto k
a:
	return 0
l:
	an = 9040261
	goto m
d:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = J
	aL = Fn14335(m, l0, 9345177, c+48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL <= 0 {
		b = e
		goto b
	}
	aq = 9158514
	ar = 9158379
	goto p
n:
	ap = K
	goto o
q:
	at = -1
	goto r
t:
	b = 0
	goto b
u:
	b = 0
	goto b
v:
	aw = -1
	goto w
x:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+68))
	bE = Fn16397(m, l0, 1, bD, l2)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		b = 0
		goto b
	}
	goto f
	goto f
}
func Fn16434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, B, e, c, C, h, D, E, F, i, G, H, j, I, J, k int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, f, b, X, l int32
	var Y, Z, n, aa, o, ab, p, ac, q, ad, ae, af, ag, r, ah, ai int32
	var aj, ak, al, am, s, an, ao, t, ap, u, v, w, aq, ar, as, at int32
	var x, au, av, aw, ax, y, z, ay, az, A, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, d int32
	g = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	if l0 == g {
		goto h
	}
	b = l0
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X == 0 {
		goto j
	}
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Z == 0 {
		goto l
	}
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l1 != 0 {
		goto n
	}
	q = o
o:
	if q == 0 {
		goto b
	}
	if l4 != 0 {
		goto p
	}
q:
	if l5 != 0 {
		goto r
	}
s:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = Fn14748(m, ad, ae, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	r = -33
t:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = Fn14462(m, ah, ai, aj, l3, e+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, w, w, aq, ar, l3, v)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto e
	}
b:
	if l0 == 0 {
		goto f
	}
	d = b
c:
	m.G0 = e + 16
	return d
h:
	c = Fn15906(m, 40, 8987127, 36)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c != 0 {
		goto v
	}
w:
	f = 0
g:
	if f == 0 {
		d = g
		goto c
	}
	b = f
	goto i
a:
	return 0
v:
	h = Fn16108(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	if h == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	j = Fn14410(m, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j != 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn14406(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn14406(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn14406(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn14406(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Fn16110(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15908(m, c, 8987127, 88)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto w
x:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8987127, 41, 8425391)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 3, 524303, i, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15908(m, c, 8987127, 42)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	goto g
y:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if J&4 != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	f = c
	goto g
z:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = K | 4
	goto A
f:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14406(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14406(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn14406(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn16110(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn15908(m, b, 8987127, 88)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = 0
	goto c
j:
	l = Fn14407(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == 0 {
		goto b
	}
	goto k
l:
	n = Fn14407(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if n == 0 {
		goto b
	}
	goto m
n:
	Fn14406(m, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = Fn14410(m, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = p
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	goto s
B:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = Fn14748(m, aD, aE, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		r = s
		goto t
	}
	goto b
u:
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if am == 0 {
		goto b
	}
	s = r + 1
	if s != 0 {
		goto B
	}
	Fn15026(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15027(m, 8987127, 283, 8700469)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 3, 113, t, t)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 0 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = Fn14470(m, z, z, y, l3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aB = Fn14470(m, A, A, aA, l3)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if l0 != 0 {
		goto D
	}
	if aB == 0 {
		goto f
	}
	d = b
	goto c
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = Fn14397(m, x, x, au, av, l3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto e
C:
	d = b
	goto c
D:
	d = b
	goto c
}
func Fn16610(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, K, b, L, u, h, e, N, O, i, P, Q, R, d, S, T int32
	var U, v, V, W, X, Y, Z, aa, n, c, w, ab, ac, ad, ae, x int32
	var af, y, z, A, ag, ah, B, ai, C, o, j, aj, ak, al, k, p int32
	var am, an, ao, ap, aq, ar, D, as, E, f, q, l, at, au, av, g int32
	var aw, ax, ay, az, r, aA, aB, aC, aD, F, G, aE, H, aF, aG, aH int32
	var s, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, I, aR, J int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = N, X, Z, ad, ag, an, aq, aw, ay, aB, aG, aK, aM, aP
	t = 0
	K = m.G0
	b = K - 96
	m.G0 = b
	if l1 == t {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = L
i:
	if 0 < u {
		goto j
	}
k:
	m.G0 = b + 96
	return
h:
	u = -1
	goto i
j:
	h = l2 + 2
	e = t
l:
	if e != 0 {
		goto m
	}
n:
	i = 0
	if l1 == i {
		d = i
		goto c
	}
	if e < 0 {
		d = i
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P <= e {
		d = i
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q+e<<2)))
	d = R
c:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = Fn16144(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	switch T - 164 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	aM = Fn14335(m, l0, 9297561, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = Fn14110(m, l0, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	I = e + 1
	if l1 == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = aR
r:
	if I < J {
		e = I
		goto l
	}
	goto k
m:
	N = Fn14312(m, l0, 9356698)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto n
	}
a:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l2
	Z = Fn14335(m, l0, 9338914, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ad = Fn14335(m, l0, 9309621, b - -64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	y = af
t:
	z = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	if 1 < y {
		goto u
	}
	A = z
v:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	ag = Fn14335(m, l0, 9297395, b+48)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B == 0 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ai
x:
	if C <= 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = 0
	if o == j {
		k = j
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if aj <= j {
		k = j
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak+0)))
	k = al
g:
	if k != 0 {
		goto y
	}
	aq = Fn14312(m, l0, 9237190)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
z:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D == 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	E = as
B:
	if E < 2 {
		goto f
	}
	f = 1
C:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = 0
	if q == l {
		g = l
		goto d
	}
	if f < 0 {
		g = l
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if at <= f {
		g = l
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au+f<<2)))
	g = av
d:
	aw = Fn14312(m, l0, 9299655)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if g == 0 {
		goto D
	}
	r = Fn16858(m, 0, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	aB = Fn14312(m, l0, r)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn15908(m, r, 8978838, 490)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
E:
	F = f + 1
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G == 0 {
		goto F
	}
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aE
G:
	if F < H {
		f = F
		goto C
	}
f:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aF == 0 {
		goto e
	}
	aG = Fn14312(m, l0, 9356698)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if s == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	aK = Fn14335(m, l0, 8558101, b+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
o:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	W = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	X = Fn14335(m, l0, 8558256, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
s:
	y = -1
	goto t
u:
	A = 8580701
	goto v
w:
	C = -1
	goto x
y:
	p = Fn16858(m, 0, k)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	an = Fn14312(m, l0, p)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15908(m, p, 8978838, 490)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto z
A:
	E = -1
	goto B
D:
	ay = Fn14312(m, l0, 9237190)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto E
F:
	H = -1
	goto G
q:
	J = -1
	goto r
}
func Fn16931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, e, k, l, c, n, E, o, p, q, r, F, G, H, I int32
	var J, K, L, N, O, s, t, P, Q, R, S, T, u, v, U, w int32
	var V, W, j, X, Y, Z, aa, x, ab, ac, y, ad, ae, z, d, af int32
	var ag, ah, ai, aj, ak, al, am, f, an, ao, ap, aq, A, ar, g, i int32
	var B, as, at, au, av, aw, ax, h int32
	var C, ay int64
	D = m.G0
	b = D - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 2 {
		goto j
	}
	l = 40
k:
	c = *(*int32)(unsafe.Add(a, uint32(e+l)))
	if c == 0 {
		goto l
	}
	switch k - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.B2i32(H == 1) == 0 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s != 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = Fn16935(m, an, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = Fn16524(m, aq, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	g = base.B2i32(A != 0)
	i = A
c:
	if i != 0 {
		h = g
		goto b
	}
	B = g
r:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch as - 1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
d:
	Fn15908(m, l1, 8976329, 686)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	h = B
b:
	m.G0 = b + 48
	return h
j:
	l = 12
	goto k
l:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	Fn15908(m, l1, 8976329, 686)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		h = n
		goto b
	}
a:
	return 0
h:
	if q != 0 {
		goto o
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	Fn15908(m, l1, 8976329, 686)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = r
	goto b
n:
	p = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = p + 1
	q = base.B2i32(0 < p)
	goto h
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = o + 1
	q = base.B2i32(0 < o)
	goto h
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch I - 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
i:
	Fn15908(m, l1, 8976329, 686)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = 0
	goto b
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn17040(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
u:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn17095(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
g:
	B = 1
	goto r
q:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != 0 {
		goto w
	}
x:
	Q = Fn17053(m, c, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = S
	v = T
y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 34359738376
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 40
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	w = Fn15850(m, u, b+28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if w == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+8)))
	j = *(*int32)(unsafe.Add(a, uint32(W)))
	if j == 0 {
		goto e
	}
	X = Fn16935(m, j, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto g
	}
	Z = Fn16524(m, j, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = base.B2i32(Z != 0)
	g = x
	i = x
	goto c
e:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab != 0 {
		goto z
	}
A:
	y = 0
	ad = Fn17053(m, c, y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad < 0 {
		f = y
		goto f
	}
B:
	z = 0
	d = Fn16514(m, 10704)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d != 0 {
		goto C
	}
D:
	if d == 0 {
		f = z
		goto f
	}
	ag = Fn16524(m, d, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 34359738376
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 40
	ay = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = Fn15846(m, aj, b+28, b+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 1 {
		f = 1
		goto f
	}
	Fn16515(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = 0
f:
	g = f
	i = f
	goto c
w:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P == 0 {
		u = s
		v = t
		goto y
	}
	goto x
z:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ac == 0 {
		goto B
	}
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 10705
	goto D
E:
	Fn16515(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = z
	i = 0
	goto c
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn17040(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto d
s:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn17095(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, az, c, b, K, aA, L, aB, N, aC, ah, aD, O, r, j, g int32
	var P, h, s, Q, k, t, R, u, aE, aF, aG, d, S, aH, aI, aJ int32
	var aK, v, l, n, T, aL, aM, aN, aO, aP, aQ, U, ai, aj, ak, V int32
	var W, aR, aS, al, aT, am, an, aU, aV, X, aW, aX, aY, Y, aZ, w int32
	var ao, Z, i, aa, o, a0, ap, aq, a1, a2, x, y, e, z, A, p int32
	var ab, a3, a4, ac, ad, ae, ar, as, at, af, au, ag, av, a5, aw, a6 int32
	var a7, B, C, q, D, E, F, G, ax, H, I, J, a8, ay int32
	f = 0
	az = m.G0
	c = az - 96
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if l2 != 0 {
		goto j
	}
	K = 10
k:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l2 < aA {
		goto l
	}
	L = K & 3
m:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aB < 0 {
		goto n
	}
	N = L & 12
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N&aC == 0 {
		H = f
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ah == 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	O = aD
q:
	if O <= 0 {
		H = f
		goto b
	}
	r = 256
	j = 0
	g = r
	P = r
	h = f
	s = r
	Q = r
	k = f
	t = f
r:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = 0
	if R == u {
		d = u
		goto d
	}
	if j < 0 {
		d = u
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(R)))
	if aE <= j {
		d = u
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+j<<2)))
	d = aG
d:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if int32(uint32(N)>>(uint(S)%32))&1 == 0 {
		B = g
		C = P
		q = h
		D = s
		E = Q
		F = k
		G = t
		goto c
	}
	if S != s {
		goto s
	}
	v = P
	l = s
	n = Q
t:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if T != g {
		goto u
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if X == 0 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+X))))
	if uint32(aY) < uint32(n) {
		B = g
		C = v
		q = h
		D = l
		E = n
		F = k
		G = t
		goto c
	}
	Y = X
w:
	if Y == v {
		x = g
		y = v
		e = h
		z = n
		A = k
		p = t
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	w = Y
	ao = aZ
	Z = g
	i = h
	aa = n
	o = k
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(a0+w<<2)))
	if ap == 0 {
		goto y
	}
	aq = c + 16
	a1 = Fn15099(m, i, o, aq, c+12, ap)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto z
	}
	x = Z
	y = w
	e = i
	z = aa
	A = o
	p = aq
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ab != a3 {
		B = x
		C = y
		q = e
		D = l
		E = z
		F = A
		G = p
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = 0
	if ab == ac {
		ag = ac
		goto g
	}
	ad = p
	ae = a4
	ar = ab
A:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if as == at {
		goto B
	}
	ag = as - at
g:
	if ag != 0 {
		B = x
		C = y
		q = e
		D = l
		E = z
		F = A
		G = p
		goto c
	}
	av = int32(base.Ui32(int32(12))>>(uint(l)%32)) & 1
	if av == 0 {
		goto C
	}
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = aw + 1
	if base.B2i32(0 < aw) == 0 {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn17095(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	I = av
	J = e
e:
	Fn15908(m, J, 8974116, 3480)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ay = I
F:
	m.G0 = c + 96
	return ay
z:
	I = -1
	J = i
	goto e
b:
	I = 0
	J = H
	goto e
j:
	K = 5
	goto k
l:
	L = K
	goto m
n:
	N = L
	goto o
p:
	O = -1
	goto q
G:
	H = q
	goto b
c:
	ax = j + 1
	if O != ax {
		j = ax
		g = B
		P = C
		h = q
		s = D
		Q = E
		k = F
		t = G
		goto r
	}
	goto G
s:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aI+aJ))))
	v = 256
	l = S
	n = aK
	goto t
u:
	Fn15908(m, h, 8974116, 3415)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	switch T {
	case 0:
		goto H
	case 1:
		goto I
	default:
		V = 133
		W = 3323
	}
h:
	Fn15026(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn15027(m, 8974116, W, 8950668)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	al = 0
	Fn15028(m, 11, V, al, al)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		ay = -1
		goto F
	}
a:
	return 0
J:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	aU = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(am+aU))))
	w = am
	ao = an
	Z = T
	i = ak
	aa = aV
	o = U
	goto x
i:
	ai = 524301
	aj = 3328
	if U < 0 {
		V = ai
		W = aj
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if ak != 0 {
		goto J
	}
	V = ai
	W = aj
	goto h
I:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aP = Fn17068(m, aO, c+92)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	U = aP
	goto i
H:
	aM = Fn17094(m, l1, c+92)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	U = aM
	goto i
v:
	Y = 0
	goto w
y:
	x = Z
	y = w
	e = i
	z = aa
	A = o
	p = i
	goto f
B:
	af = 1
	au = ar - af
	if au != 0 {
		ad = ad + af
		ae = ae + af
		ar = au
		goto A
	}
	ag = ac
	goto g
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 <= a5 {
		H = e
		goto b
	}
	goto D
E:
	I = -1
	J = e
	goto e
}
func Fn17246(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, F int32
	var u, G, j, H, k, I, J, K, L, l, v, N, b, w, O, P int64
	var Q, R, S, T, U, c, h, p, d, e, x, q, f, g, y, i int64
	var z, n, A, B, r, C, o, D, s, E int64
	base.MemoryFill(m, l0, int32(0), int32(432))
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = l2
	t = l0 + 80
	m.T0[l2].(func(*base.Module, int32, int32, int32))(m, t, t, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = 10950
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = 10951
	u = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+95)))
	G = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	j = 16
	H = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	k = 24
	I = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+91)))
	J = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	L = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+90)))
	l = 8
	v = 32
	N = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	b = u | (G<<(uint(j)%64) | H<<(uint(k)%64) | (I|(J<<(uint(j)%64)|K<<(uint(k)%64)|L<<(uint(l)%64)))<<(uint(v)%64) | N<<(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = b
	w = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+81)))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+82)))
	U = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	c = w | (O<<(uint(j)%64) | P<<(uint(k)%64) | (Q|(R<<(uint(j)%64)|S<<(uint(k)%64)|T<<(uint(l)%64)))<<(uint(v)%64) | U<<(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = 10952
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = c
	p = 63
	d = 1
	e = w<<(uint(p)%64) | int64(uint64(b)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = e
	x = int64(uint64(c) >> (uint(d) % 64))
	q = -2233785415175766016
	f = x ^ (h-u&d)&q
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = f
	g = x<<(uint(p)%64) | int64(uint64(e)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = g
	y = int64(uint64(f) >> (uint(d) % 64))
	i = y ^ (h-e&d)&q
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = i
	z = e ^ g
	*(*int64)(unsafe.Add(a, uint32(l0)+328)) = z ^ b
	*(*int64)(unsafe.Add(a, uint32(l0)+296)) = b ^ e
	*(*int64)(unsafe.Add(a, uint32(l0)+288)) = c ^ f
	*(*int64)(unsafe.Add(a, uint32(l0)+264)) = b ^ g
	*(*int64)(unsafe.Add(a, uint32(l0)+256)) = c ^ i
	n = y<<(uint(p)%64) | int64(uint64(g)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = n ^ b
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = z
	A = f ^ i
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = A
	B = e ^ n
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = B
	r = g ^ n
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = c ^ A
	*(*int64)(unsafe.Add(a, uint32(l0)+312)) = b ^ B
	*(*int64)(unsafe.Add(a, uint32(l0)+280)) = b ^ r
	C = e ^ r
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = C
	o = (h-g&d)&q ^ int64(uint64(i)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+344)) = b ^ C
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = o ^ c
	D = o ^ f
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = D
	s = o ^ i
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+304)) = c ^ D
	*(*int64)(unsafe.Add(a, uint32(l0)+272)) = s ^ c
	E = s ^ f
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(l0)+336)) = E ^ c
	return
}
func Fn17721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, b, ah, j, k, v, w, x, c, l, y, ai, d, i, z, A int32
	var e, n, f, B, g, h, C, D, o, E, F, G, H, p, I, J int32
	var K, L, q, N, O, P, Q, r, R, S, T, U, s, V, W, X int32
	var Y, t, Z, aa, ab, ac, u, ad, ae, af int32
	ag = m.G0
	b = ag - 16
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = ah
	k = 0
a:
	if uint32(j) < 4 {
		goto b
	}
	v = 4
	w = j - v
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + v
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	l = c & -2004318072
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.B2i32((int32(uint32(l)>>1)|int32(uint32(l)>>2)|int32(uint32(l)>>3))&c != y)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ai != 0 {
		af = y
		goto c
	}
	d = 4
	i = 15
	z = c & i
	A = d - z
	e = 31
	n = A >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	f = -1
	B = n ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	g = l0 + k
	h = 8380421
	*(*int32)(unsafe.Add(a, uint32(g))) = B&A | n&(h-z)
	C = int32(uint32(c)>>(uint(d)%32)) & i
	D = d - C
	o = D >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	E = o ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g+d))) = E&D | o&(h-C)
	F = 8
	G = int32(uint32(c)>>(uint(F)%32)) & i
	H = d - G
	p = H >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	I = p ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g+F))) = I&H | p&(h-G)
	J = 12
	K = int32(uint32(c)>>(uint(J)%32)) & i
	L = d - K
	q = L >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	N = q ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(g+J))) = N&L | q&(h-K)
	O = 16
	P = int32(uint32(c)>>(uint(O)%32)) & i
	Q = d - P
	r = Q >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	R = r ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(g+O))) = R&Q | r&(h-P)
	S = 20
	T = int32(uint32(c)>>(uint(S)%32)) & i
	U = d - T
	s = U >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	V = s ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(g+S))) = V&U | s&(h-T)
	W = 24
	X = int32(uint32(c)>>(uint(W)%32)) & i
	Y = d - X
	t = Y >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	Z = t ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g+W))) = Z&Y | t&(h-X)
	aa = 28
	ab = int32(uint32(c) >> (uint(aa) % 32))
	ac = d - ab
	u = ac >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	ad = u ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(g+aa))) = ad&ac | u&(h-ab)
	ae = k + 32
	if ae != 1024 {
		j = w
		k = ae
		goto a
	}
	af = 1
c:
	return af
b:
	return 0
}
func Fn17722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, b, ad, j, k, v, w, l, ae, x, af, c, y, z, ag, d int32
	var i, A, B, e, n, f, C, g, h, D, E, o, F, G, H, p int32
	var I, J, K, q, L, N, O, P, r, Q, R, S, s, T, U, V int32
	var t, W, X, Y, u, Z, aa, ab int32
	ac = m.G0
	b = ac - 16
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = ad
	k = 0
a:
	if uint32(j) < 3 {
		goto b
	}
	v = 3
	w = j - v
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + v
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	x = 2
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l+x))))
	c = ae | af<<16
	y = c & 9586980
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.B2i32((int32(uint32(y)>>1)|int32(uint32(y)>>(uint(x)%32)))&c != z)
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ag != 0 {
		ab = z
		goto c
	}
	d = 2
	i = 7
	A = c & i
	B = d - A
	e = 31
	n = B >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	f = -1
	C = n ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	g = l0 + k
	h = 8380419
	*(*int32)(unsafe.Add(a, uint32(g))) = C&B | n&(h-A)
	D = int32(uint32(c)>>3) & i
	E = d - D
	o = E >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	F = o ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(g+4))) = F&E | o&(h-D)
	G = int32(uint32(c)>>6) & i
	H = d - G
	p = H >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	I = p ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g+8))) = I&H | p&(h-G)
	J = int32(uint32(c)>>9) & i
	K = d - J
	q = K >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	L = q ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	N = 12
	*(*int32)(unsafe.Add(a, uint32(g+N))) = L&K | q&(h-J)
	O = int32(uint32(c)>>(uint(N)%32)) & i
	P = d - O
	r = P >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	Q = r ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g+16))) = Q&P | r&(h-O)
	R = int32(uint32(c)>>15) & i
	S = d - R
	s = S >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	T = s ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(g+20))) = T&S | s&(h-R)
	U = int32(uint32(c)>>18) & i
	V = d - U
	t = V >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	W = t ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(g+24))) = W&V | t&(h-U)
	X = int32(uint32(c) >> 21)
	Y = d - X
	u = Y >> (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	Z = u ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g+28))) = Z&Y | u&(h-X)
	aa = k + 32
	if aa != 1024 {
		j = w
		k = aa
		goto a
	}
	ab = 1
c:
	return ab
b:
	return 0
}
func Fn18147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, G, b, H, j, v, I, J, K, d, w, L, x, N, O, P int32
	var Q, R, S, k, T, c, n, y, o, U, V, W, X, Y, Z, z int32
	var aa, ab, p, ac, ad, A, ae, q, af, ag, ah, ai, e, r, B, aj int32
	var C, f, D, ak, al, g, E, am, an, h, ao, l, ap, s, aq, ar int32
	var as, t, u, at int32
	var au, av, aw, ax, ay, az, aA, aB, F, aC, aD int64
	i = 0
	G = m.G0
	b = G - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	H = m.G0
	j = H - 16
	m.G0 = j
	v = Fn15906(m, 24, 8974342, 69)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	if v != 0 {
		goto f
	}
	d = 0
g:
	m.G0 = j + 16
	if d == 0 {
		goto h
	}
	w = b + 216
	if w != 0 {
		goto i
	}
j:
	x = b + 212
	N = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if x != 0 {
		goto k
	}
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Q = Fn16144(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 408 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+216))
	k = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	n = c + 12
	y = c + 8
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if o == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if y == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(y))) = V
b:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch W - 6 {
	case 0:
		goto n
	default:
		q = k
	case 10:
		goto o
	}
d:
	m.G0 = c + 16
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 3296595
p:
	Fn17066(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = b + 32
	r = b + 160
	B = 0
	if r == B {
		C = B
		goto q
	}
	aj = Fn28022(m, r)
	a = m.M
	C = aj
q:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8809701
	f = b + 8
	D = 9062501
	ak = Fn28022(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8809554
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	au = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = av
	g = b + 8
	E = 8639068
	am = Fn28022(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = 8803039
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	aw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	h = b + 8
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(h))) = 8999763
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = az
	l = b + 8
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = 8815075
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	s = b + 8
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	F = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(s))) = F
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	aC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aD
	ar = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, b+32, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	t = ar
	u = i
e:
	Fn17066(m, u)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		m.G0 = b + 224
		return t
	}
a:
	return 0
f:
	J = Fn14178(m, j+12, b+220, l1, 23567112, l4, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = J
	goto g
h:
	t = 1
	u = i
	goto e
i:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	goto j
r:
	t = 0
	u = d
	goto e
k:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(x))) = O
	goto l
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ag = Fn16143(m, b+160, 50, af, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 < ag {
		goto p
	}
	goto r
m:
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	goto b
o:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	p = Fn14797(m, 0, c+4, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if p != 0 {
		goto s
	}
	A = k
t:
	Fn14853(m, p)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = A
	goto d
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = Fn16144(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = base.B2i32(Y == 1172)
	goto d
s:
	ad = *(*int32)(unsafe.Add(a, uint32(p)+16))
	A = base.B2i32(ad == 1172)
	goto t
}
func Fn18551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, P, B, D, d, b, j, k, l, n, o, q, r, s, t, u int32
	var Q, R, S, T, U, V, W, X, Y, E, F, Z, C, A, aa, ab int32
	var ac, v, w, x, y, z, e, f, g, h, i, G, H, I, ad, J int32
	var ae, af, K, ag, ah, L, ai, aj, ak, al, am, an, ao, ap, aq, N int32
	var O, ar, as, p int32
	c = 0
	P = m.G0
	B = P - 16
	m.G0 = B
	if l0 == c {
		p = c
		goto b
	}
	if l1 == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 0 {
		goto f
	}
	d = l1
	b = D
	j = c
	k = c
	l = c
	n = c
	o = c
	q = c
	r = c
	s = c
	t = c
	u = c
j:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch Q - 99 {
	case 0:
		goto k
	default:
		v = j
		w = k
		x = l
		y = n
		z = o
		e = q
		f = r
		g = s
		h = t
		i = u
	case 8:
		goto l
	}
d:
	G = d + 20
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		d = G
		b = H
		j = v
		k = w
		l = x
		n = y
		o = z
		q = e
		r = f
		s = g
		t = h
		u = i
		goto j
	}
	if h != 0 {
		goto m
	}
n:
	if f == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if K != 0 {
		goto o
	}
	L = 9357320
p:
	ai = Fn15994(m, f, L)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto g
	}
	p = 0
b:
	m.G0 = B + 16
	return p
f:
	p = 1
	goto b
c:
	v = j
	w = k
	x = l
	y = n
	z = o
	e = q
	f = r
	g = s
	h = t
	i = u
	goto d
e:
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8967421, A, 8613732)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b
	Fn15028(m, 57, 252, 8909657, B)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	p = 0
	goto b
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if S != 100 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if T != 102 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if U != 45 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch V - 100 {
	case 0:
		goto q
	default:
		v = j
		w = k
		x = l
		y = n
		z = o
		e = q
		f = r
		g = s
		h = t
		i = u
		goto d
	case 11:
		goto r
	case 16:
		goto s
	case 17:
		goto t
	}
k:
	R = Fn28015(m, 8765625, b+1)
	a = m.M
	if R != 0 {
		goto c
	}
	if j == 0 {
		v = d
		w = k
		x = l
		y = n
		z = o
		e = d
		f = r
		g = s
		h = t
		i = u
		goto d
	}
	A = 262
	goto e
t:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if E != 107 {
		goto u
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if F != 109 {
		goto v
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	C = Z
h:
	if C != 0 {
		goto c
	}
	if o == 0 {
		v = j
		w = k
		x = l
		y = n
		z = d
		e = q
		f = r
		g = s
		h = t
		i = d
		goto d
	}
	A = 335
	goto e
s:
	Y = Fn28015(m, 8816333, b+5)
	a = m.M
	if Y != 0 {
		goto c
	}
	if k == 0 {
		v = j
		w = d
		x = l
		y = n
		z = o
		e = q
		f = r
		g = s
		h = d
		i = u
		goto d
	}
	A = 324
	goto e
r:
	X = Fn28015(m, 8686303, b+5)
	a = m.M
	if X != 0 {
		goto c
	}
	if l == 0 {
		v = j
		w = k
		x = d
		y = n
		z = o
		e = q
		f = r
		g = d
		h = t
		i = u
		goto d
	}
	A = 313
	goto e
q:
	W = Fn28015(m, 8445725, b+5)
	a = m.M
	if W != 0 {
		goto c
	}
	if n == 0 {
		v = j
		w = k
		x = l
		y = d
		z = o
		e = q
		f = d
		g = s
		h = t
		i = u
		goto d
	}
	A = 302
	goto e
u:
	C = 107 - E
	goto h
v:
	C = 109 - F
	goto h
a:
	return 0
m:
	I = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch ad {
	case 0:
		J = 9357320
	case 1:
		goto w
	default:
		p = I
		goto b
	}
x:
	ae = Fn15994(m, h, J)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		p = I
		goto b
	}
	goto n
w:
	J = 9202863
	goto x
g:
	if g == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = Fn15981(m, g, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto i
	}
	p = 0
	goto b
o:
	ag = Fn15176(m, K)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	L = ag
	goto p
i:
	if i == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ap = Fn16003(m, i, an, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		p = 0
		goto b
	}
y:
	if e == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if N != 0 {
		goto z
	}
	O = 9357320
A:
	ar = Fn15994(m, e, O)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto f
	}
	p = 0
	goto b
z:
	O = N
	goto A
}
func Fn20003(m *base.Module, l0 int32) {
	a := m.M
	var b, d, l, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, f, c, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, g, e, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, h, aq, i int32
	var j, ar, k, as int32
	_, _, _, _, _, _ = x, z, T, V, ak, am
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(l) <= uint32(d) {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(n) <= uint32(d) {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(p) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if f != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(Z) <= uint32(e) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(aa) <= uint32(e) {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(e) < uint32(ac) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if h != 0 {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(b)+304))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = i - j
	if i == j {
		goto n
	}
	k = 0
o:
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(k)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = as
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if r != 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, _consts[77]))
	if t != 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[B].(func(*base.Module, int32))(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	goto b
p:
	Fn19923(m, b, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
q:
	u = *(*int32)(unsafe.Add(a, _consts[79]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25704416
	y = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = y - v
	z = 25704452
	A = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = A - 1
	goto r
i:
	c = f
s:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[F].(func(*base.Module, int32, int32))(m, b, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(H) <= uint32(c) {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(I) <= uint32(c) {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(K) {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if g != 0 {
		c = g
		goto s
	}
	goto j
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if N != 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, _consts[77]))
	if P != 0 {
		goto v
	}
w:
	X = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[X].(func(*base.Module, int32))(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
t:
	J = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto d
u:
	Fn19923(m, b, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
v:
	Q = *(*int32)(unsafe.Add(a, _consts[79]))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 25704416
	U = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = U - R
	V = 25704452
	W = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = W - 1
	goto w
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if ae != 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, _consts[77]))
	if ag != 0 {
		goto y
	}
z:
	ao = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[ao].(func(*base.Module, int32))(m, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
k:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
	goto c
x:
	Fn19923(m, b, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
y:
	ah = *(*int32)(unsafe.Add(a, _consts[79]))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 25704416
	al = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = al - ai
	am = 25704452
	an = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = an - 1
	goto z
l:
	Fn20133(m, b, h)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto m
n:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(b)+310)))
	k = ar
	goto o
}
func Fn20300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, K, c, p, L, N, q, O, P, Q, d, r, R, s, t, S int32
	var T, U, u, V, v, W, e, f, h, w, X, x, Y, y, z, i int32
	var g, A, j, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, k int32
	var l, B, al, C, D, am, an, ao, ap, n, E, aq, ar, as, F, at int32
	var G, H, au, av, aw, I, ax, o, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, J int32
	var aS int64
	_, _, _, _, _, _, _, _, _, _ = T, ad, af, ao, ar, av, aC, aE, aM, aO
	b = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	if l0 == b {
		goto e
	}
	if l4 == 0 {
		e = b
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+28))
	q = m.T0[N].(func(*base.Module, int32, int32) int32)(m, p, 4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q != 0 {
		f = b
		h = q
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if P == 0 {
		goto f
	}
g:
	d = 0
	r = Fn20169(m, l0, l1, d, d, d, l2, l3, l4, d, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if r != 0 {
		f = b
		h = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)+40))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, s, 10, c+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V != u {
		e = u
		goto b
	}
	v = 0
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if aS < 0 {
		e = v
		goto b
	}
	Fn20274(m, l0, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = v
b:
	f = e
	h = 0
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if w != 2 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 0 < x {
		goto k
	}
	C = w
l:
	if C&255 == 2 {
		goto m
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+64))
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, D, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if E != 0 {
		goto o
	}
p:
	if f == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[82]))
	if F != 0 {
		goto q
	}
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if H != 0 {
		goto s
	}
t:
	I = *(*int32)(unsafe.Add(a, _consts[83]))
	if I == 0 {
		goto d
	}
	m.T0[I].(func(*base.Module))(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o != 0 {
		goto u
	}
v:
	aI = *(*int32)(unsafe.Add(a, _consts[77]))
	if aI != 0 {
		goto w
	}
x:
	aQ = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[aQ].(func(*base.Module, int32))(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	J = h
y:
	m.G0 = c + 16
	return J
e:
	J = b
	goto y
a:
	return 0
f:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+43)) = uint8(Q)
	goto g
h:
	e = 1
	goto b
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if X == 0 {
		goto n
	}
	goto j
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = 0
	z = y
	i = Y
	g = y
	A = x
z:
	j = *(*int32)(unsafe.Add(a, uint32(i+g)))
	if j != 0 {
		goto A
	}
	k = i
	l = A
B:
	*(*int32)(unsafe.Add(a, uint32(k+g))) = 0
	B = z + 1
	if B < l {
		z = B
		i = k
		g = g + 4
		A = l
		goto z
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	C = al
	goto l
A:
	Z = *(*int32)(unsafe.Add(a, _consts[77]))
	if Z != 0 {
		goto C
	}
D:
	ah = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[ah].(func(*base.Module, int32))(m, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = ak
	l = aj
	goto B
C:
	aa = *(*int32)(unsafe.Add(a, _consts[79]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 25704416
	ae = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = ae - ab
	af = 25704452
	ag = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = ag - 1
	goto D
o:
	aq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto p
q:
	m.T0[F].(func(*base.Module))(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto r
s:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	av = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, G, au, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto t
u:
	ay = *(*int32)(unsafe.Add(a, _consts[77]))
	if ay != 0 {
		goto E
	}
F:
	aG = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[aG].(func(*base.Module, int32))(m, o)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto v
E:
	az = *(*int32)(unsafe.Add(a, _consts[79]))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 25704416
	aD = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = aD - aA
	aE = 25704452
	aF = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = aF - 1
	goto F
w:
	aJ = *(*int32)(unsafe.Add(a, _consts[79]))
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 25704416
	aN = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = aN - aK
	aO = 25704452
	aP = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = aP - 1
	goto x
}
func Fn20531(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, x, b, o, y, z, A, B, C, p, D, c, E, i, F, G int32
	var H, q, I, J, K, j, e, r, L, N, s, O, t, P, Q, R int32
	var k, S, T, U, V, W, X, Y, l, Z, f, n, aa, ab, ac, ad int32
	var g, u, v, w, ae, af, ag, ah, ai, aj, ak, al int32
	var d int64
	_, _ = Q, ab
	h = 0
	x = m.G0
	b = x - 144
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == h {
		goto f
	}
	c = o
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if E != 0 {
		goto b
	}
	if l1 != 0 {
		goto h
	}
	e = h
i:
	if l2 == 0 {
		f = h
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 24
	L = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	s = L + N
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 14130
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 14131
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(O)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 80
	if t < s {
		goto j
	}
	Q = Fn20528(m, b+116, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+116))
	S = *(*int32)(unsafe.Add(a, uint32(k)+228))
	T = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+228)) = S - T
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = U | V&32784
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W <= 0 {
		goto k
	}
l:
	f = 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aa <= n {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = n + 1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+104))
	g = ad + n*20
	u = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g))) = 5
n:
	v = 1
	w = v << (uint(e) % 32)
	ae = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = int32(int64(w) | int64(ae))
	if e == v {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+e<<4)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+9)))
	if ai == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = int32(int64(aj) | int64(w))
b:
	if l2 != 0 {
		goto o
	}
d:
	m.G0 = b + 144
	return
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if y != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+80)))
	if A&8 != 0 {
		goto e
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	C = B | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(C)
e:
	p = Fn20115(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	c = p
	goto g
a:
	return
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F != 0 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+180)))
	j = K
q:
	if j == 1 {
		goto b
	}
	e = j
	goto i
p:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+181)))
	if G != 0 {
		goto r
	}
	q = Fn20547(m, i, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 <= q {
		j = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn19984(m, l0, 9031428, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
r:
	Fn19984(m, l0, 8802038, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn19984(m, l0, 9244169, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = 0
	goto c
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	l = Y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
	Fn20546(m, l0, l2, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = l
	goto c
k:
	X = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if X <= 0 {
		goto s
	}
	goto l
m:
	ab = Fn20127(m, c, 5, e, f, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto n
o:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19924(m, ak, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20622(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, G, d, H, I, u, J, j, v, c, K, k, L, N, O, f int32
	var P, Q, b, w, R, S, g, T, U, V, x, h, W, X, y, Y int32
	var Z, aa, z, ab, ac, ad, A, ae, af, ag, ah, ai, aj, ak, B, l int32
	var al, am, an, ao, n, ap, aq, ar, o, as, p, q, e, at, i, r int32
	var s, au, C, av, aw, ax, D, ay, az, E, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, F, aL int32
	_, _ = L, aG
	t = 0
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	u = H + I
	if u == t {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if J != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = u + j - 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+112))
	k = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if K <= k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = k + 1
	O = *(*int32)(unsafe.Add(a, uint32(c)+104))
	f = O + k*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = 77
g:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if P <= 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b = Q
	w = t
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R < 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if g != 0 {
		goto i
	}
j:
	Fn19984(m, l0, 8464145, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 0 <= aj {
		goto k
	}
l:
	F = w + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if F < aL {
		b = b + 24
		w = F
		goto h
	}
b:
	m.G0 = d + 32
	return
f:
	L = Fn20127(m, c, 77, 0, j, v)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto g
	}
a:
	return
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 1
	h = Fn20634(m, V, x, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if h != 0 {
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = 0
	ae = Fn20544(m, c, 120, ad, A, A, h, -9)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	Fn20603(m, l0, 0, 9245396, d+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
i:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T == 1 {
		goto m
	}
	goto j
n:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = Fn20153(m, l0, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if y != 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	z = aa
q:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ac)
	goto o
p:
	z = y
	goto q
k:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	B = base.B2i32(ak == 0)
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if am != 0 {
		goto r
	}
	n = B
s:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	if ap != 0 {
		goto t
	}
	o = n
u:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(al)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = Fn20634(m, as, q, o+1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if q <= 0 {
		goto d
	}
	if e == 0 {
		goto d
	}
	i = p + 8
	r = e + 20
	s = 0
v:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	C = Fn20153(m, l0, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if C != 0 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	D = ax
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	*(*uint8)(unsafe.Add(a, uint32(ay+s))) = uint8(az)
	E = s + 1
	if q != E {
		i = i + 16
		r = r + 4
		s = E
		goto v
	}
d:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if aA != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aB != 0 {
		goto e
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	aD = aC + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aD)
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = Fn20544(m, c, 120, aE, aF+o, 0, e, -9)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	Fn20603(m, l0, 0, 9244941, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto l
r:
	an = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	n = ao + B
	goto s
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	o = ar + n
	goto u
w:
	D = C
	goto x
}
func Fn21188(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, p, l, G, q, H, am, an, ao, w, I, ap, aq, ar, J, as int32
	var x, r, g, h, f, i, y, j, K, k, L, N, s, at, O, t int32
	var b, z, au, A, av, aw, ax, P, Q, B, c, R, S, T, d, C int32
	var U, V, W, D, X, n, Y, u, Z, E, aa, ab, F, v, ac, ad int32
	var ae, af, ag, ah, ay, ai, e, az, aj, aA, aB, aC int32
	var aD, aE, ak, o, aF, aG, aH int64
	al = m.G0
	p = al - 16
	m.G0 = p
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = int64(*(*int32)(unsafe.Add(a, uint32(G)+8)))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if ak+base.I64_extend_i32_s(q) <= aE {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn21207(m, aB, l1, l, l0+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
b:
	m.G0 = p + 16
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	am = *(*int32)(unsafe.Add(a, uint32(H)+44))
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao < 2 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(q) <= uint32(w) {
		goto e
	}
	if w != 0 {
		goto i
	}
	I = 64
j:
	o = base.I64_extend_i32_s(I)
k:
	if uint64(o) < uint64(base.I64_extend_i32_u(q)) {
		o = o << 1
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aq = Fn19928(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	if aq != 0 {
		goto f
	}
	J = Fn19932(m, ap, o)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	if J == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(o)
e:
	x = an + base.I32_wrap_i64(ak)
	r = x + q
	g = x
	h = 0
	f = x
	i = 0
c:
	y = l + 4 + h<<2
	j = h
l:
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if i <= K {
		goto m
	}
	aj = j + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if aj != aA {
		y = y + 4
		j = aj
		goto l
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = 7
	goto b
i:
	I = w
	goto j
d:
	return
m:
	if uint32(r) <= uint32(g) {
		b = g
		z = 0
		goto g
	}
	k = g
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	N = base.B2i32(L == 1)
	if L == 1 {
		b = k
		z = N
		goto g
	}
	if uint32(k) < uint32(r) {
		goto o
	}
	t = k
p:
	if uint32(t) < uint32(r) {
		k = t
		goto n
	}
	b = t
	z = N
g:
	if i == K {
		goto q
	}
r:
	if z == 0 {
		goto s
	}
	P = b + 2
	Q = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	B = Q & 255
	if 0 <= Q {
		g = P
		h = j
		f = b
		i = B
		goto c
	}
	c = b + 1
	R = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	S = R & 255
	if 0 <= R {
		goto t
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if 0 <= T {
		goto u
	}
	d = p + 8
	C = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= C {
		goto v
	}
	U = 255
	V = C & U
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	D = W & U
	if 0 <= W {
		goto w
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	n = (X&127 | V<<14) & 2080895
	if 0 <= X {
		goto x
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	u = (D<<14 | Y&127) & 2080895
	if 0 <= Y {
		goto y
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	E = Z | n<<14
	aa = base.I32_extend8_s(Z)
	if 0 <= aa {
		goto z
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	F = ab&255 | u<<14
	v = u | n<<7
	if 0 <= ab {
		goto A
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	ad = ac&255 | E<<14
	if 0 <= ac {
		goto B
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	ag = af&255 | F<<14
	ah = ad & 2080895
	if 0 <= af {
		goto C
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ai = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ag<<8&532709120|(ay|ah<<(uint(ai)%32))) | base.I64_extend_i32_u(int32(uint32(aa)>>3)&ai|v<<4)<<32
	e = 9
a:
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = e + c
	h = j
	f = b
	i = az & 2147483647
	goto c
o:
	s = k
D:
	at = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if at < 0 {
		goto E
	}
F:
	t = s + 1
	goto p
E:
	O = s + 1
	if uint32(O) < uint32(r) {
		s = O
		goto D
	}
	goto F
q:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if au == 1 {
		goto G
	}
	A = b - f
	if A != 0 {
		goto H
	}
I:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ax + A
	goto r
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - f
	goto b
H:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	base.MemoryCopy(m, av+aw, f, A)
	goto I
s:
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	goto b
t:
	g = b + 3
	h = j
	f = b
	i = B<<7&16256 | S
	goto c
u:
	g = b + 4
	h = j
	f = b
	i = S<<7&16256 | B<<14&2080768 | T
	goto c
v:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(C) & 255
	e = 1
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(V<<7&16256 | D)
	e = 2
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(n | D<<7&16256)
	e = 3
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(u | n<<7)
	e = 4
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(E|u<<7) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	e = 5
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(F|E<<7&266354560) | base.I64_extend_i32_u(int32(uint32(v)>>18))<<32
	e = 6
	goto a
B:
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ad&-266354561|F<<(uint(ae)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(v)>>11))<<32
	e = ae
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ag&-266354561|ah<<7) | base.I64_extend_i32_u(int32(uint32(v)>>4))<<32
	e = 8
	goto a
}
func Fn21257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, T, f, p, e, q, A, r, g, B, U, C, b, s, h, D int32
	var V, E, i, t, c, W, X, Y, Z, aa, ab, ac, ad, ae, af, F int32
	var ag, ah, G, ai, d, H, I, J, k, K, L, u, N, O, v, P int32
	var w, x, y, Q, z, aj, R, l, j, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, S, n int32
	_, _, _, _ = aa, ac, ao, aq
	o = 0
	T = m.G0
	f = T + -64
	m.G0 = f
	if l4 <= o {
		goto g
	}
	p = o
	e = f
	q = 64
h:
	A = p + 1
	if A < l4 {
		goto i
	}
	r = A
j:
	g = p
k:
	B = int32(*(*int8)(unsafe.Add(a, uint32(l3+g))))
	if B < 0 {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0+B))))
	if U != 0 {
		goto m
	}
	C = g + 1
	if r != C {
		g = C
		goto k
	}
	b = r
c:
	if b == l4 {
		goto n
	}
	s = b + 1
	if l4 <= s {
		i = s
		t = b
		goto d
	}
	h = s
o:
	D = int32(*(*int8)(unsafe.Add(a, uint32(l3+h))))
	if 0 <= D {
		goto p
	}
q:
	E = h + 1
	if l4 != E {
		h = E
		goto o
	}
	i = l4
	t = l4 - 1
d:
	c = i - b
	if q < c {
		goto r
	}
	d = e
	H = q
s:
	if c <= 0 {
		goto e
	}
	I = b + l3
	J = 0
	if b+1 != i {
		goto t
	}
	x = J
u:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+I))))
	if uint32((y-65)&255) < 26 {
		goto v
	}
	Q = y
w:
	*(*uint8)(unsafe.Add(a, uint32(x+d))) = uint8(Q)
e:
	z = m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, 0, d, c, b, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	R = t + 2
	if l4 <= R {
		l = z
		j = d
		goto f
	}
	if z == 0 {
		p = R
		e = d
		q = H
		goto h
	}
	l = z
	j = d
f:
	if j != f {
		goto x
	}
y:
	if l != 101 {
		goto z
	}
	S = 0
A:
	n = S
b:
	m.G0 = f - -64
	return n
g:
	n = o
	goto b
i:
	r = l4
	goto j
l:
	b = g
	goto c
m:
	b = g
	goto c
n:
	l = 0
	j = e
	goto f
B:
	i = h
	t = h - 1
	goto d
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+D))))
	if V == 0 {
		goto B
	}
	goto q
r:
	if e != f {
		goto C
	}
D:
	F = 7
	ag = Fn19928(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		n = F
		goto b
	}
	G = Fn19930(m, base.I64_extend_i32_u(c)<<1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if G == 0 {
		n = F
		goto b
	}
	d = G
	H = c << 1
	goto s
C:
	W = *(*int32)(unsafe.Add(a, _consts[77]))
	if W != 0 {
		goto E
	}
F:
	ae = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[ae].(func(*base.Module, int32))(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto D
E:
	X = *(*int32)(unsafe.Add(a, _consts[79]))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		aa = 25704416
		ab = *(*int32)(unsafe.Add(a, _consts[80]))
		*(*int32)(unsafe.Add(a, _consts[80])) = ab - Y
		ac = 25704452
		ad = *(*int32)(unsafe.Add(a, _consts[81]))
		*(*int32)(unsafe.Add(a, _consts[81])) = ad - 1
		goto F
	}
a:
	return 0
t:
	k = J
G:
	K = k + d
	L = k + I
	u = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32((u-65)&255) < 26 {
		goto H
	}
	N = u
I:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(N)
	O = 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(L+O))))
	if uint32((v-65)&255) < 26 {
		goto J
	}
	P = v
K:
	*(*uint8)(unsafe.Add(a, uint32(K+O))) = uint8(P)
	w = k + 2
	if c&2147483646 != w {
		k = w
		goto G
	}
	if c&1 == 0 {
		goto e
	}
	x = w
	goto u
H:
	N = u | 32
	goto I
J:
	P = v | 32
	goto K
v:
	Q = y | 32
	goto w
x:
	ak = *(*int32)(unsafe.Add(a, _consts[77]))
	if ak != 0 {
		goto L
	}
M:
	as = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[as].(func(*base.Module, int32))(m, j)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto y
L:
	al = *(*int32)(unsafe.Add(a, _consts[79]))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 25704416
	ap = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = ap - am
	aq = 25704452
	ar = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = ar - 1
	goto M
z:
	S = l
	goto A
}
func Fn21809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, b, x, y, h, z, i, j, k, l, A, n, B, C, D int32
	var E, g, F, G, o, H, I, J, d, K, L, N, O, p, P, q int32
	var Q, R, S, T, U, r, s, V, t, W, X, Y, Z, aa, ab, ac int32
	var ad, u, ae, af, ag, ah, v, w, ai, aj, ak, e int32
	f = m.G0
	c = f + -64
	m.G0 = c
	b = Fn22008(m, l1, 8673860)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	h = y | 64
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(h)
	if l2 == 0 {
		goto i
	}
	j = h
j:
	k = j & 251
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(k)
	l = k
k:
	if l&4 == 0 {
		goto l
	}
	if l0 == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if A&8 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if n != 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, _consts[84]))
	if D <= 0 {
		goto e
	}
n:
	Fn21526(m, l0, 8666315, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 9027453
	g = Fn21784(m, l0, b, 8580673, f+-16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g != 0 {
		goto o
	}
	if l0 == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if s == 36 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if V&8 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if t != 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, _consts[84]))
	if Y <= 0 {
		goto c
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9027453
	Z = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	Fn21526(m, l0, 9006936, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	ab = 36
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(ab)
r:
	if l0 == 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if ac&64 == 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ad&8 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if u != 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, _consts[84]))
	if ag <= 0 {
		goto b
	}
t:
	Fn21526(m, l0, 8799461, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	v = 0
	w = 1
	ai = Fn21783(m, l0, b, w, w)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		e = v
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if ak != 0 {
		goto r
	}
	e = v
g:
	m.G0 = c - -64
	return e
a:
	return 0
h:
	e = 2
	goto g
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if base.B2i32(z != 0) == 0 {
		l = i
		goto k
	}
	j = i
	goto j
l:
	e = 0
	goto g
m:
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if B <= 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[84]))
	if 0 < C {
		goto n
	}
	goto e
o:
	if uint32(g) <= 101 {
		goto u
	}
	o = 8590163
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	Fn21514(m, l0, 8575549, f+-32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	J = I & 251
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(J)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto f
	}
	switch int32(1) {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
f:
	if l0 == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if p == 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if P&8 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if q != 0 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, _consts[84]))
	if S <= 0 {
		goto d
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9065370
	T = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	Fn21526(m, l0, 9006936, f+-48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(r)
	e = r
	goto g
u:
	G = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[86])))
	o = G
	goto v
y:
	N = Fn21384(m, d)
	a = m.M
	if N != 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+440))
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = O | 4
	goto f
x:
	L = *(*int32)(unsafe.Add(a, uint32(d)+440))
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = L | 4
	goto f
w:
	K = *(*int32)(unsafe.Add(a, uint32(d)+440))
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = K & -5
	goto f
z:
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if Q <= 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[84]))
	if 0 < R {
		goto A
	}
	goto d
p:
	W = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if W <= 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[84]))
	if 0 < X {
		goto q
	}
	goto c
s:
	ae = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ae <= 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[84]))
	if 0 < af {
		goto t
	}
	goto b
	goto b
}
func Fn22107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, K, b, f, h, L, N, s, t, g, O, d, P, u, v, i int32
	var Q, R, S, w, x, y, T, U, z, j, V, W, X, A, B, C int32
	var Y, Z, D, aa, ab, ac, n, c, ad, ae, E, af, ag, ah, ai, F int32
	var aj, o, ak, p, al, am, an, ao, ap, G, aq, ar, as, k, at, au int32
	var q, av, aw, ax, ay, az, H, I, aA, l, aB, aC, e, aD, J, aE int32
	var aF, aG, aH, aI, aJ int32
	_, _, _, _, _ = al, an, aq, av, ax
	r = 0
	K = m.G0
	b = K - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(f)+32))
	Fn15013(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = 2147483647
	if uint32(s) <= uint32(l3) {
		goto n
	}
	t = l3
o:
	g = Fn13559(m, N, l2, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if 0 < g {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d != 0 {
		goto q
	}
	c = base.B2i32(g <= 0)
b:
	switch c {
	case 0:
		goto c
	default:
	case 2:
		H = 1
		goto i
	case 3:
		goto r
	case 6:
		goto s
	}
	F = 81
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aj == F {
		l = F
		goto e
	}
	o = Fn15016(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if g|o != 0 {
		goto t
	}
	if c != 5 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if k == 81 {
		l = k
		goto e
	}
	if k != 0 {
		e = k
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	if at&1 != 0 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, _consts[33]))
	if q != 0 {
		goto v
	}
	ax = Fn21683(m, b - -64, 256, 8400945, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b - -64
	Fn21514(m, l1, 8957277, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = 56
d:
	if l1 == 0 {
		goto f
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if aD&8 == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if J != 0 {
		goto x
	}
j:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if aG <= 0 {
		goto f
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	aI = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32(aH)>>2) & 1
	Fn21519(m, l1, l0, 9241547, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	m.G0 = b + 320
	return e
a:
	return 0
n:
	t = s
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	e = r
	goto d
e:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	aC = aB & 251
	*(*uint8)(unsafe.Add(a, uint32(f)+124)) = uint8(aC)
	e = l
	goto d
c:
	I = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aA != 0 {
		e = I
		goto d
	}
	l = I
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = H
	l = 81
	goto e
r:
	H = 2
	goto i
s:
	if l1 == 0 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ad != 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if ae&8 == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if E != 0 {
		goto y
	}
z:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if ah <= 0 {
		goto c
	}
	Fn21519(m, l1, l0, 8404136, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
q:
	if 0 < g {
		n = 0
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P != 0 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+124))
	switch u - 1 {
	case 0:
		n = u
		goto g
	case 1:
		goto h
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if v == 3 {
		goto B
	}
	z = v
C:
	if z == 2 {
		goto D
	}
E:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+52))
	D = Z - 4
	if uint32(D) < 5 {
		goto F
	}
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if aa&2 == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if ab != 0 {
		goto h
	}
	c = 6
	goto b
g:
	c = n
	goto b
A:
	c = 1
	goto b
F:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[87]))))
	n = ac
	goto g
h:
	c = 5
	goto b
B:
	i = *(*int32)(unsafe.Add(a, uint32(d)+40))
	Q = Fn14302(m, i, 1)
	a = m.M
	if Q != 0 {
		goto G
	}
	R = Fn14302(m, i, 2)
	a = m.M
	if R != 0 {
		goto H
	}
	S = Fn14302(m, i, 4)
	a = m.M
	if S != 0 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T != 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+52))
	z = U
	goto C
G:
	c = 2
	goto b
H:
	c = 3
	goto b
I:
	w = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if w == 3 {
		goto J
	}
	x = 5
K:
	if w == 2 {
		goto L
	}
	y = x
M:
	c = y
	goto b
J:
	x = 8
	goto K
L:
	y = 7
	goto M
D:
	j = *(*int32)(unsafe.Add(a, uint32(d)+44))
	V = Fn14302(m, j, 2)
	a = m.M
	if V != 0 {
		goto N
	}
	W = Fn14302(m, j, 1)
	a = m.M
	if W != 0 {
		goto O
	}
	X = Fn14302(m, j, 4)
	a = m.M
	if X != 0 {
		goto P
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y != 0 {
		goto k
	}
	goto E
N:
	c = 3
	goto b
O:
	c = 2
	goto b
P:
	A = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if A == 3 {
		goto Q
	}
	B = 5
R:
	if A == 2 {
		goto S
	}
	C = B
T:
	c = C
	goto b
Q:
	B = 8
	goto R
S:
	C = 7
	goto T
y:
	af = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if af <= 0 {
		goto c
	}
	goto z
t:
	p = *(*int32)(unsafe.Add(a, _consts[33]))
	if o != 0 {
		goto U
	}
	if c != 5 {
		goto l
	}
	if p == 0 {
		goto l
	}
	an = Fn22183(m, p, b - -64, 256)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	Fn21514(m, l1, 8957277, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = 56
	goto d
U:
	al = Fn22083(m, o, b - -64, 256)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto m
l:
	if uint32(c) <= 11 {
		goto V
	}
	G = 8641305
W:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	aq = Fn21683(m, b - -64, 256, 8580673, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto m
V:
	ap = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[88])))
	G = ap
	goto W
u:
	Fn21514(m, l1, 8400945, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = 56
	goto d
v:
	av = Fn22183(m, q, b - -64, 256)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto w
x:
	aE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aE <= 0 {
		goto f
	}
	goto j
	goto j
}
func Fn22305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, U, e, y, z, n, A, V, W, X, o, Y, b, h, B, C int32
	var D, i, Z, k, aa, E, F, G, ab, p, H, ac, f, g, c, I int32
	var q, ad, J, ae, K, d, l, af, ag, r, L, ah, s, ai, N, aj int32
	var t, ak, O, al, P, u, am, j, Q, v, an, R, S, w, T, ao int32
	var ap, aq int32
	_, _ = aa, an
	x = 0
	if l2 == x {
		goto b
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U-e <= 0 {
		goto f
	}
	o = x
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	b = l2
	h = e
	B = 1
h:
	C = b + 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		w = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(i-3) <= 4294967291 {
		goto i
	}
	k = Fn28022(m, D)
	a = m.M
	aa = base.B2i32(i <= 0)
	if i <= 0 {
		goto j
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if G != 0 {
		goto k
	}
	p = F
l:
	H = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if H == 0 {
		f = p
		g = F
		goto d
	}
	ac = Fn28022(m, H)
	a = m.M
	f = p
	g = ac
d:
	c = Y + h*28
	I = b + 8
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	if q != 0 {
		goto m
	}
n:
	if i <= 0 {
		goto o
	}
	J = 1
p:
	K = J
	d = 0
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	l = Fn22250(m, l0, f+k+g+d+4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	if l == 0 {
		goto r
	}
	if k != 0 {
		goto s
	}
t:
	r = l + k
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(L)
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if L < ah {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	P = r
v:
	u = P + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	if d == 0 {
		goto e
	}
	if d == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	base.MemoryCopy(m, u, am, d)
e:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(u+d))) = uint8(j)
	Q = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = Q
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	an = base.B2i32(j < v)
	if j < v {
		goto w
	}
	R = j
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	if j < v {
		goto y
	}
	S = d
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	w = Q
c:
	T = B - 1
	if T != 0 {
		b = b + 28
		h = w
		B = T
		goto h
	}
	Fn22247(m, l0, o)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	return 0
r:
	Fn22243(m, l0, 8397310)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn22247(m, l0, o)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return 1
f:
	if e^2147483647 != 0 {
		goto A
	}
B:
	Fn22243(m, l0, 8533654)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 1
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = n
	X = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = X | 16384
	o = y
	goto g
A:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	z = e + 1
	if 2147483639 <= z {
		goto D
	}
	n = z&-8 + 8
E:
	A = Fn22251(m, l0, y, e, n-e, 28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if A != 0 {
		goto C
	}
	goto B
D:
	n = 2147483647
	goto E
a:
	return 0
i:
	Fn22243(m, l0, 8846005)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = h
	goto c
j:
	E = 0
	f = E
	g = E
	goto d
k:
	ab = Fn28022(m, G)
	a = m.M
	p = ab
	goto l
F:
	ae = Fn28022(m, q)
	a = m.M
	K = i
	d = ae
	goto q
m:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ad != 0 {
		goto F
	}
	goto n
o:
	J = -1
	goto p
s:
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	base.MemoryCopy(m, l, ag, k)
	goto t
u:
	s = r + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	if f != 0 {
		goto G
	}
H:
	N = s + f
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aj)
	t = N + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	if g != 0 {
		goto I
	}
J:
	O = t + g
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(al)
	P = O
	goto v
G:
	ai = *(*int32)(unsafe.Add(a, uint32(b+20)))
	base.MemoryCopy(m, s, ai, f)
	goto H
I:
	ak = *(*int32)(unsafe.Add(a, uint32(b+24)))
	base.MemoryCopy(m, t, ak, g)
	goto J
w:
	R = d
	goto x
y:
	S = 0
	goto z
}
func Fn22530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, E, F, G, H, I, f, g, h, i, j, e, k, l, n, o int32
	var J, K, L, N, O, P, Q, R, S, T, p, q, r, s, t, c int32
	var u, U, V, v, w, x, W, X, Y, Z, aa, ab, ac, ad, y, z int32
	var A, B, C, ae, af, ag, ah, ai, b, aj, ak, al, D, am, an, ao int32
	d = l2 + l3
	if 14 <= uint32(l2) {
		goto e
	}
	if uint32(l2) < 6 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ae != 74 {
		goto a
	}
c:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if af != 70 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if ag != 88 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if ah != 88 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ai != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	switch aj - 16 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	case 3:
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 89
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = d
b:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.T0[an].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
i:
	return
a:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 77
	goto b
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E != 74 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if F != 70 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if G != 73 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if H != 70 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if I != 0 {
		goto c
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+284)) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+285)) = uint8(h)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+286)) = uint8(i)
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	e = 8
	k = j<<(uint(e)%32) | int32(uint32(j)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+288)) = uint16(k)
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	n = l<<(uint(e)%32) | int32(uint32(l)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+290)) = uint16(n)
	if g != f {
		goto j
	}
	p = h
	q = k
	r = n
	s = i
	t = f
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	u = 65535
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r & u
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q & u
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p & 255
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 87
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[U].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if v|w != 0 {
		goto l
	}
	y = v
	z = w
m:
	A = d - 14
	B = 255
	if A == z&B*(y&B)*3 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = 88
	goto b
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 119
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+285)))
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.T0[N].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+284)))
		Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+286)))
		R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+290)))
		S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+288)))
		T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+285)))
		p = T
		q = S
		r = R
		s = Q
		t = P
		goto k
	}
d:
	return
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 90
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m.T0[aa].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	y = ad
	z = ac
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 110
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 109
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 108
	goto b
}
func Fn22665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, ap, B, aq, C, ar, D, E, F, G, H, c, f, I, J, K int32
	var L, N, O, g, h, i, j, s, t, P, as, d, Q, at, au, R int32
	var av, k, u, aw, ax, l, ay, az, n, aA, e, v, aB, b, o, aC int32
	var p, q, aD, aE, aF, w, aG, aH, aI, x, aJ, aK, aL, aM, aN, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, aO, ag, ah int32
	var aP, aQ, ai, aR, aj, y, aS, r, ak, aT, al, aU, am, an, aV, ao int32
	var aW, aX, z, aY, aZ, a0, a1 int32
	A = l2 << 2
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A+ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aq+A)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = ar + l2<<3
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	I = *(*int32)(unsafe.Add(a, uint32(f)+52))
	J = *(*int32)(unsafe.Add(a, uint32(f)+48))
	K = *(*int32)(unsafe.Add(a, uint32(f)+44))
	L = *(*int32)(unsafe.Add(a, uint32(f)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	O = int32(uint32(N) >> 1)
	if O != 0 {
		g = E
		h = F
		i = H
		j = G
		s = B
		t = C
		P = O
		for {
			as = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
			d = 2
			Q = as << (uint(d) % 32)
			at = *(*int32)(unsafe.Add(a, uint32(J+Q)))
			au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
			R = au << (uint(d) % 32)
			av = *(*int32)(unsafe.Add(a, uint32(I+R)))
			k = c + (at+av)>>16
			u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
			aw = int32(*(*uint8)(unsafe.Add(a, uint32(k+u))))
			ax = *(*int32)(unsafe.Add(a, uint32(R+K)))
			l = c + ax
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(l+u))))
			az = *(*int32)(unsafe.Add(a, uint32(Q+L)))
			n = c + az
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(n+u))))
			e = 1
			v = int32(*(*uint8)(unsafe.Add(a, uint32(h+e))))
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(k+v))))
			b = 3
			o = 2016
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(v+n))))
			p = 8
			q = 63488
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(l+v))))
			aE = aB<<(uint(b)%32)&o | aC<<(uint(p)%32)&q | int32(uint32(aD)>>(uint(b)%32))
			*(*uint16)(unsafe.Add(a, uint32(i+d))) = uint16(aE)
			aF = aw<<(uint(b)%32)&o | aA<<(uint(p)%32)&q | int32(uint32(ay)>>(uint(b)%32))
			*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aF)
			w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			aG = int32(*(*uint8)(unsafe.Add(a, uint32(k+w))))
			aH = int32(*(*uint8)(unsafe.Add(a, uint32(l+w))))
			aI = int32(*(*uint8)(unsafe.Add(a, uint32(w+n))))
			x = int32(*(*uint8)(unsafe.Add(a, uint32(g+e))))
			aJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+x))))
			aK = int32(*(*uint8)(unsafe.Add(a, uint32(x+n))))
			aL = int32(*(*uint8)(unsafe.Add(a, uint32(l+x))))
			aM = aJ<<(uint(b)%32)&o | aK<<(uint(p)%32)&q | int32(uint32(aL)>>(uint(b)%32))
			*(*uint16)(unsafe.Add(a, uint32(j+d))) = uint16(aM)
			aN = aG<<(uint(b)%32)&o | aI<<(uint(p)%32)&q | int32(uint32(aH)>>(uint(b)%32))
			*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aN)
			S = g + d
			T = 4
			U = i + T
			V = h + d
			W = j + T
			X = s + e
			Y = t + e
			Z = P - e
			if Z != 0 {
				g = S
				h = V
				i = U
				j = W
				s = X
				t = Y
				P = Z
				continue
			}
			break
			break
		}
		aa = S
		ab = V
		ac = U
		ad = W
		ae = X
		af = Y
	} else {
		aa = E
		ab = F
		ac = H
		ad = G
		ae = B
		af = C
	}
	if N&1 != 0 {
		aO = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		ag = 2
		ah = aO << (uint(ag) % 32)
		aP = *(*int32)(unsafe.Add(a, uint32(J+ah)))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
		ai = aQ << (uint(ag) % 32)
		aR = *(*int32)(unsafe.Add(a, uint32(I+ai)))
		aj = c + (aP+aR)>>16
		y = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(aj+y))))
		r = 3
		ak = 2016
		aT = *(*int32)(unsafe.Add(a, uint32(ah+L)))
		al = c + aT
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(al+y))))
		am = 8
		an = 63488
		aV = *(*int32)(unsafe.Add(a, uint32(ai+K)))
		ao = c + aV
		aW = int32(*(*uint8)(unsafe.Add(a, uint32(ao+y))))
		aX = aS<<(uint(r)%32)&ak | aU<<(uint(am)%32)&an | int32(uint32(aW)>>(uint(r)%32))
		*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(aX)
		z = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(aj+z))))
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(al+z))))
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(z+ao))))
		a1 = aY<<(uint(r)%32)&ak | aZ<<(uint(am)%32)&an | int32(uint32(a0)>>(uint(r)%32))
		*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(a1)
	} else {
	}
	return
}
func Fn22671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, ak, C, al, D, am, E, F, G, q, r, c, g, H, I, J int32
	var K, L, N, h, i, j, s, t, O, an, d, P, ao, ap, Q, aq int32
	var ar, e, as, k, u, at, b, l, au, n, av, R, v, aw, S, ax int32
	var T, ay, f, w, az, aA, aB, x, aC, aD, aE, U, V, y, W, X int32
	var Y, aF, Z, aa, o, p, ab, ac, ad, aG, ae, af, aH, aI, ag, aJ int32
	var aK, aL, ah, z, aM, ai, aN, aj, aO, A, aP, aQ, aR int32
	B = l2 << 2
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(B+ak)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(al+B)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = am + l2<<3
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	G = *(*int32)(unsafe.Add(a, uint32(E)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	H = *(*int32)(unsafe.Add(a, uint32(g)+52))
	I = *(*int32)(unsafe.Add(a, uint32(g)+48))
	J = *(*int32)(unsafe.Add(a, uint32(g)+44))
	K = *(*int32)(unsafe.Add(a, uint32(g)+40))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	N = int32(uint32(L) >> 1)
	if N != 0 {
		h = 0
		i = F
		j = G
		s = C
		t = D
		O = N
		for {
			an = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
			d = 2
			P = an << (uint(d) % 32)
			ao = *(*int32)(unsafe.Add(a, uint32(J+P)))
			ap = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
			Q = ap << (uint(d) % 32)
			aq = *(*int32)(unsafe.Add(a, uint32(I+Q)))
			ar = *(*int32)(unsafe.Add(a, uint32(P+H)))
			e = h + r
			as = *(*int32)(unsafe.Add(a, uint32(Q+K)))
			k = c + as
			u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			at = int32(*(*uint8)(unsafe.Add(a, uint32(k+u))))
			*(*uint8)(unsafe.Add(a, uint32(e+d))) = uint8(at)
			b = 1
			l = c + (aq+ar)>>16
			au = int32(*(*uint8)(unsafe.Add(a, uint32(u+l))))
			*(*uint8)(unsafe.Add(a, uint32(e+b))) = uint8(au)
			n = ao + c
			av = int32(*(*uint8)(unsafe.Add(a, uint32(u+n))))
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(av)
			R = 5
			v = int32(*(*uint8)(unsafe.Add(a, uint32(j+b))))
			aw = int32(*(*uint8)(unsafe.Add(a, uint32(k+v))))
			*(*uint8)(unsafe.Add(a, uint32(e+R))) = uint8(aw)
			S = 4
			ax = int32(*(*uint8)(unsafe.Add(a, uint32(v+l))))
			*(*uint8)(unsafe.Add(a, uint32(e+S))) = uint8(ax)
			T = 3
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(v+n))))
			*(*uint8)(unsafe.Add(a, uint32(e+T))) = uint8(ay)
			f = h + q
			w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
			az = int32(*(*uint8)(unsafe.Add(a, uint32(k+w))))
			*(*uint8)(unsafe.Add(a, uint32(f+d))) = uint8(az)
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(w+l))))
			*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(aA)
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(w+n))))
			*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aB)
			x = int32(*(*uint8)(unsafe.Add(a, uint32(i+b))))
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(k+x))))
			*(*uint8)(unsafe.Add(a, uint32(f+R))) = uint8(aC)
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(x+l))))
			*(*uint8)(unsafe.Add(a, uint32(f+S))) = uint8(aD)
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(x+n))))
			*(*uint8)(unsafe.Add(a, uint32(f+T))) = uint8(aE)
			U = i + d
			V = j + d
			y = h + 6
			W = s + b
			X = t + b
			Y = O - b
			if Y != 0 {
				h = y
				i = U
				j = V
				s = W
				t = X
				O = Y
				continue
			}
			break
			break
		}
		aF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		Z = U
		aa = V
		o = y + q
		p = y + r
		ab = W
		ac = X
		ad = aF
	} else {
		Z = F
		aa = G
		o = q
		p = r
		ab = C
		ac = D
		ad = L
	}
	if ad&1 != 0 {
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
		ae = 2
		af = aG << (uint(ae) % 32)
		aH = *(*int32)(unsafe.Add(a, uint32(J+af)))
		aI = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
		ag = aI << (uint(ae) % 32)
		aJ = *(*int32)(unsafe.Add(a, uint32(I+ag)))
		aK = *(*int32)(unsafe.Add(a, uint32(af+H)))
		aL = *(*int32)(unsafe.Add(a, uint32(ag+K)))
		ah = c + aL
		z = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(ah+z))))
		*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(aM)
		ai = c + (aK+aJ)>>16
		aN = int32(*(*uint8)(unsafe.Add(a, uint32(z+ai))))
		*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(aN)
		aj = aH + c
		aO = int32(*(*uint8)(unsafe.Add(a, uint32(z+aj))))
		*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aO)
		A = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
		aP = int32(*(*uint8)(unsafe.Add(a, uint32(ah+A))))
		*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(aP)
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A+ai))))
		*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(aQ)
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(A+aj))))
		*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aR)
	} else {
	}
	return
}
func Fn22688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, al, E, am, F, an, G, H, I, s, t, d, h, J, K, L int32
	var N, O, P, i, j, k, u, v, Q, ao, e, l, ap, b, R, aq int32
	var c, n, ar, w, as, at, S, au, o, av, aw, p, ax, T, ay, x int32
	var az, U, aA, V, aB, f, aC, y, aD, aE, aF, aG, z, aH, aI, aJ int32
	var W, X, A, Y, Z, aa, ab, ac, q, r, ad, ae, aK, aL, af, ag int32
	var aM, g, ah, aN, B, aO, aP, ai, aQ, aj, aR, aS, ak, aT, aU, C int32
	var aV, aW, aX int32
	D = l2 << 2
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(D+al)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(am+D)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = an + l2<<3
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	J = *(*int32)(unsafe.Add(a, uint32(h)+52))
	K = *(*int32)(unsafe.Add(a, uint32(h)+48))
	L = *(*int32)(unsafe.Add(a, uint32(h)+44))
	N = *(*int32)(unsafe.Add(a, uint32(h)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	P = int32(uint32(O) >> 1)
	if P != 0 {
		i = 0
		j = H
		k = I
		u = E
		v = F
		Q = P
		for {
			ao = int32(*(*int16)(unsafe.Add(a, uint32(v))))
			e = i + t
			l = 4
			ap = int32(*(*int16)(unsafe.Add(a, uint32(u))))
			b = 2
			R = ap << (uint(b) % 32)
			aq = *(*int32)(unsafe.Add(a, uint32(N+R)))
			c = 1
			n = d + aq<<(uint(c)%32)
			ar = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			w = ar << (uint(c) % 32)
			as = int32(*(*uint16)(unsafe.Add(a, uint32(n+w))))
			*(*uint16)(unsafe.Add(a, uint32(e+l))) = uint16(as)
			at = *(*int32)(unsafe.Add(a, uint32(R+K)))
			S = ao << (uint(b) % 32)
			au = *(*int32)(unsafe.Add(a, uint32(J+S)))
			o = d + (at+au)>>16<<(uint(c)%32)
			av = int32(*(*uint16)(unsafe.Add(a, uint32(o+w))))
			*(*uint16)(unsafe.Add(a, uint32(e+b))) = uint16(av)
			aw = *(*int32)(unsafe.Add(a, uint32(S+L)))
			p = d + aw<<(uint(c)%32)
			ax = int32(*(*uint16)(unsafe.Add(a, uint32(p+w))))
			*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ax)
			T = 10
			ay = int32(*(*int16)(unsafe.Add(a, uint32(k+b))))
			x = ay << (uint(c) % 32)
			az = int32(*(*uint16)(unsafe.Add(a, uint32(n+x))))
			*(*uint16)(unsafe.Add(a, uint32(e+T))) = uint16(az)
			U = 8
			aA = int32(*(*uint16)(unsafe.Add(a, uint32(x+o))))
			*(*uint16)(unsafe.Add(a, uint32(e+U))) = uint16(aA)
			V = 6
			aB = int32(*(*uint16)(unsafe.Add(a, uint32(x+p))))
			*(*uint16)(unsafe.Add(a, uint32(e+V))) = uint16(aB)
			f = i + s
			aC = int32(*(*int16)(unsafe.Add(a, uint32(j))))
			y = aC << (uint(c) % 32)
			aD = int32(*(*uint16)(unsafe.Add(a, uint32(n+y))))
			*(*uint16)(unsafe.Add(a, uint32(f+l))) = uint16(aD)
			aE = int32(*(*uint16)(unsafe.Add(a, uint32(y+o))))
			*(*uint16)(unsafe.Add(a, uint32(f+b))) = uint16(aE)
			aF = int32(*(*uint16)(unsafe.Add(a, uint32(y+p))))
			*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aF)
			aG = int32(*(*int16)(unsafe.Add(a, uint32(j+b))))
			z = aG << (uint(c) % 32)
			aH = int32(*(*uint16)(unsafe.Add(a, uint32(n+z))))
			*(*uint16)(unsafe.Add(a, uint32(f+T))) = uint16(aH)
			aI = int32(*(*uint16)(unsafe.Add(a, uint32(z+o))))
			*(*uint16)(unsafe.Add(a, uint32(f+U))) = uint16(aI)
			aJ = int32(*(*uint16)(unsafe.Add(a, uint32(z+p))))
			*(*uint16)(unsafe.Add(a, uint32(f+V))) = uint16(aJ)
			W = j + l
			X = k + l
			A = i + 12
			Y = u + b
			Z = v + b
			aa = Q - c
			if aa != 0 {
				i = A
				j = W
				k = X
				u = Y
				v = Z
				Q = aa
				continue
			}
			break
			break
		}
		ab = W
		ac = X
		q = A + s
		r = A + t
		ad = Y
		ae = Z
	} else {
		ab = H
		ac = I
		q = s
		r = t
		ad = E
		ae = F
	}
	if O&1 != 0 {
		aK = int32(*(*int16)(unsafe.Add(a, uint32(ae))))
		aL = int32(*(*int16)(unsafe.Add(a, uint32(ad))))
		af = 2
		ag = aL << (uint(af) % 32)
		aM = *(*int32)(unsafe.Add(a, uint32(N+ag)))
		g = 1
		ah = d + aM<<(uint(g)%32)
		aN = int32(*(*int16)(unsafe.Add(a, uint32(ac))))
		B = aN << (uint(g) % 32)
		aO = int32(*(*uint16)(unsafe.Add(a, uint32(ah+B))))
		*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(aO)
		aP = *(*int32)(unsafe.Add(a, uint32(ag+K)))
		ai = aK << (uint(af) % 32)
		aQ = *(*int32)(unsafe.Add(a, uint32(J+ai)))
		aj = d + (aP+aQ)>>16<<(uint(g)%32)
		aR = int32(*(*uint16)(unsafe.Add(a, uint32(aj+B))))
		*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(aR)
		aS = *(*int32)(unsafe.Add(a, uint32(ai+L)))
		ak = d + aS<<(uint(g)%32)
		aT = int32(*(*uint16)(unsafe.Add(a, uint32(ak+B))))
		*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aT)
		aU = int32(*(*int16)(unsafe.Add(a, uint32(ab))))
		C = aU << (uint(g) % 32)
		aV = int32(*(*uint16)(unsafe.Add(a, uint32(ah+C))))
		*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(aV)
		aW = int32(*(*uint16)(unsafe.Add(a, uint32(C+aj))))
		*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aW)
		aX = int32(*(*uint16)(unsafe.Add(a, uint32(C+ak))))
		*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aX)
	} else {
	}
	return
}
func Fn22858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, H, I, j, J, f, K, c, L, q, N, O, P, Q, R, S int32
	var T, U, r, s, t, u, V, W, X, Y, e, v, w, x, k, y int32
	var Z, l, g, aa, ab, ac, n, ad, ae, af, ag, ah, ai, b, aj, z int32
	var A, B, ak, al, am, an, ao, ap, aq, ar, as, at, C, D, E, au int32
	var av, aw, F, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, h, aM, aN, i, aO, d, aP, aQ, aR, aS, aT, o, G, aU int32
	var aV int64
	_, _, _, _, _, _, _ = ab, au, aE, aG, aI, aK, aM
	p = 0
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < p {
		goto j
	}
	j = 0
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < J {
		o = j
		goto e
	}
	f = l0 + 12
	K = m.G0
	c = K - 288
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if L <= 0 {
		goto k
	}
	i = p
l:
	m.G0 = c + 288
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aO {
		o = j
		goto e
	}
	d = Fn25472(m, 20)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = 23884756
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT + 1
	o = d
e:
	G = o
n:
	aU = m.G0
	m.G0 = aU + 32
	return G
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	q = Fn25592(m, c+252)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[89]))
	if O != 0 {
		goto o
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	switch T {
	case 0:
		t = 9357320
		goto f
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
	return 0
b:
	aM = Fn25590(m, q)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	i = h
	goto l
g:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w <= v {
		goto r
	}
	x = v
s:
	if x == 0 {
		goto t
	}
	y = Fn12170(m, e, 24309524, 24309484, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if y == 0 {
		h = e
		goto b
	}
	l = 0
	g = Fn25594(m, c+216, 9357320, l, l, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn25655(m, y, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = Fn25592(m, c+180)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.T0[af].(func(*base.Module, int32))(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn22859(m, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	b = Fn25986(m, ah, g, -1, n, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A <= z {
		goto u
	}
	B = z
v:
	if B == 0 {
		goto w
	}
	ak = Fn12170(m, b, 23885004, 24309484, -2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn22862(m, b, f, ar, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	C = c + 16
	D = 0
	E = 157
	base.MemoryFill(m, C, D, E)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	au = Fn25613(m, g, 23885035, C, E, c+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < aw {
		goto c
	}
	aV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if aV != 13845283292017513 {
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b)+141)))
	if F&120 != 16 {
		goto y
	}
z:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+143)))
	if aA == 4 {
		goto c
	}
	aB = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+143)) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	aD = aC & 253
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(aD)
c:
	aE = Fn25590(m, n)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn25590(m, g)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	h = b
	goto b
o:
	P = Fn22859(m, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn25986(m, P, f, -1, q, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = R
	goto g
h:
	V = Fn22860(m, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn22861(m, V, f, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = X
	goto g
f:
	u = t
	goto h
p:
	t = l0 + 31
	goto f
q:
	U = *(*int32)(unsafe.Add(a, uint32(f)+28))
	r = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if r != 0 {
		goto A
	}
	s = 9357320
B:
	u = s
	goto h
A:
	s = r
	goto B
r:
	x = e
	goto s
t:
	k = 0
	if k < w {
		h = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	h = k
	goto b
d:
	aI = Fn25590(m, n)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn25590(m, g)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = 0
	goto b
u:
	B = b
	goto v
w:
	if 0 < A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.T0[an].(func(*base.Module, int32))(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
y:
	ax = F&65415 | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+141)) = uint16(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	az = ay & 253
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(az)
	goto z
m:
	if i != 0 {
		goto C
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	G = 0
	goto n
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	m.T0[aR].(func(*base.Module, int32))(m, i)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn23280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, c, o, V, W, X, g, A, B, d, e, p, b, C, q, h int32
	var Y, r, i, Z, s, D, E, t, F, u, v, G, H, I, J, aa int32
	var ab, ac, ad, ae, af, ag, K, L, N, j, O, w, ah, x, y, P int32
	var Q, ai, k, R, aj, z, S, T, l, f, n int32
	U = m.G0
	c = U - 16
	m.G0 = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	B = A + l2
	*(*int32)(unsafe.Add(a, uint32(c+12))) = B
	if base.B2i32(l2 < 0)^base.B2i32(B < A) != 0 {
		goto i
	}
	if o != 0 {
		goto j
	}
	d = l0 + 84
k:
	if o != 0 {
		goto l
	}
	e = l0 + 4
m:
	if o != 0 {
		goto n
	}
	p = 40
o:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p < b {
		goto p
	}
	K = p - b
	L = e + K&-2
	N = 1
	j = int32(uint32(K) >> (uint(N) % 32))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	w = O << (uint(N) % 32)
	if w != 0 {
		goto q
	}
	x = O
r:
	y = (x - l1) << 1
	if y != 0 {
		goto s
	}
	k = x
t:
	R = j + d
	if k != 0 {
		goto u
	}
	z = 0
v:
	if z == l1 {
		l = b
		f = j
		goto b
	}
	S = z - l1
	if S == 0 {
		l = b
		f = j
		goto b
	}
	T = l1 + R
	base.MemoryCopy(m, T+l2, T, S)
	l = b
	f = j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = f
	n = l1 + f
c:
	m.G0 = c + 16
	return n
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 31
	n = -1
	goto c
j:
	d = W
	goto k
l:
	e = X
	goto m
n:
	p = V
	goto o
p:
	if 1073741824 <= b {
		goto w
	}
	C = 2
	q = base.I32_div_s(b, C)
	h = Fn25472(m, b<<(uint(C)%32))
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = b << 1
	i = Fn25472(m, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	if i == 0 {
		goto d
	}
	s = 1
	D = e + g<<(uint(s)%32)
	E = h + q<<(uint(s)%32)
	t = l1 << (uint(s) % 32)
	if t == 0 {
		goto e
	}
	if t == 0 {
		goto e
	}
	base.MemoryCopy(m, E, D, t)
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	u = F - l1
	v = u << 1
	if v == 0 {
		goto f
	}
	if v == 0 {
		goto f
	}
	G = 1
	H = l1 << (uint(G) % 32)
	base.MemoryCopy(m, E+H+l2<<(uint(G)%32), D+H, v)
f:
	I = d + g
	J = i + q
	if l1 == 0 {
		goto g
	}
	if l1 == 0 {
		goto g
	}
	base.MemoryCopy(m, J, I, l1)
g:
	if l1 == F {
		goto h
	}
	if u == 0 {
		goto h
	}
	base.MemoryCopy(m, l1+J+l2, l1+I, u)
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa == 1 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = ae
	f = q
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 31
	n = -1
	goto c
a:
	return 0
d:
	Fn25474(m, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn25474(m, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	n = -1
	goto c
x:
	Fn25474(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn25474(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto y
q:
	if w != 0 {
		goto z
	}
A:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	x = ah
	goto r
z:
	base.MemoryCopy(m, L, e+g<<1, w)
	goto A
s:
	if y != 0 {
		goto B
	}
C:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	k = ai
	goto t
B:
	P = 1
	Q = L + l1<<(uint(P)%32)
	base.MemoryCopy(m, Q+l2<<(uint(P)%32), Q, y)
	goto C
u:
	if k != 0 {
		goto D
	}
E:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	z = aj
	goto v
D:
	base.MemoryCopy(m, R, d+g, k)
	goto E
}
func Fn23545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, c, p, at, P, Q, au, d, R, S, e, q, av, r, aw, y int32
	var h, s, ax, z, i, t, ay, T, j, u, k, b, v, az, A, aA int32
	var aB, aC, aD, l, B, U, aE, C, V, aF, aG, aH, aI, W, X, f int32
	var D, E, F, Y, aJ, Z, G, aK, aa, w, ab, aL, H, x, I, ac int32
	var ad, ae, g, aM, af, ag, aN, n, aO, J, K, ah, ai, L, aj, N int32
	var ak, al, am, an, ao, o, ap, aq, O, aP, aQ, ar int32
	_, _ = aH, aP
	as = m.G0
	c = as - 128
	m.G0 = c
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if 32 <= uint32(p) {
		goto m
	}
	ar = 0
n:
	m.G0 = c + 128
	return ar
m:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = base.I32_extend16_s(p)
	if P < 0 {
		goto o
	}
	Q = P >> 5
p:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = Q
	if p&17 != 0 {
		d = 0
		goto f
	}
	if p&2 != 0 {
		d = l0 + 6
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = au
f:
	R = 0
	S = c + 124
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	if e <= R {
		k = d
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if 256 <= uint32(q) {
		goto q
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[90]))))
	if av&4 != 0 {
		goto e
	}
g:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d+e<<1-2))))
	if 256 <= uint32(r) {
		goto r
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[90]))))
	if aw&4 == 0 {
		k = d
		goto a
	}
e:
	y = d
	h = R
s:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if 256 <= uint32(s) {
		goto t
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[90]))))
	if ax&4 != 0 {
		goto h
	}
i:
	z = e<<1 + d - 2
	i = e
u:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if 256 <= uint32(t) {
		goto v
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[90]))))
	if ay&4 == 0 {
		j = h
		u = i
		goto b
	}
w:
	z = z - 2
	i = i - 1
	goto u
o:
	Q = at
	goto p
a:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	b = c + 60
	v = *(*int32)(unsafe.Add(a, uint32(c)+124))
	az = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	A = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if A == 0 {
		goto x
	}
	if v < -1 {
		goto j
	}
	if 1&base.B2i32(v == -1) != 0 {
		goto j
	}
	if v != -1 {
		l = v
		B = 8
		goto y
	}
	aC = Fn26959(m, A)
	a = m.M
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	l = aC
	B = aD
y:
	if l <= 1023 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	U = B | -32
A:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 0
k:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	C = 0
	V = Fn25594(m, c+20, 9357320, C, C, C)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	Fn26771(m, b, V)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	aH = Fn25590(m, V)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	W = -1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X == 0 {
		O = W
		goto l
	}
	f = X
	D = l1 + 4
	E = 0
B:
	F = 0
C:
	Y = F + 2
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(f+F))))
	if aJ != 0 {
		F = Y
		goto C
	}
	Z = (Y - 2) >> 1
	G = 0
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aa < G {
		goto D
	}
	w = aa >> 5
E:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if ab&1 != 0 {
		o = 255
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = base.I32_extend16_s(ab)
	if H < 0 {
		goto F
	}
	x = H >> 5
G:
	if G < x {
		goto H
	}
	I = x
I:
	ac = x - I
	if w < ac {
		goto J
	}
	ad = ac
K:
	ae = 0
	if ae <= w {
		goto L
	}
	g = ae
M:
	if f == 0 {
		goto N
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = 0
	ag = f + af
	if Z < af {
		goto O
	}
	n = Z
P:
	aO = base.B2i32(g < n)
	J = base.B2i32(n < g) - aO
	if g < n {
		goto Q
	}
	K = n
R:
	if K <= 0 {
		o = J
		goto d
	}
	if H&2 != 0 {
		goto S
	}
	ah = aM
T:
	ai = I<<1 + ah
	if ai == ag {
		o = J
		goto d
	}
	L = ai
	aj = K + 1
	N = ag
U:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if ak == al {
		goto V
	}
	o = int32(uint32(ak-al)>>15) | 1
d:
	ap = base.I32_extend8_s(o)
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if ap == 0 {
		goto X
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if aq != 0 {
		f = aq
		D = D + 4
		E = E + 1
		goto B
	}
	O = W
l:
	aP = Fn26714(m, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	ar = O
	goto n
q:
	if uint32((q-8234)&65535) < 65508 {
		goto g
	}
	if uint32((q-8208)&65535) < 24 {
		goto g
	}
	goto e
r:
	if uint32((r-8234)&65535) < 65508 {
		k = d
		goto a
	}
	if 24 <= uint32((r-8208)&65535) {
		goto e
	}
	k = d
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(S))) = u - j
	k = d + j<<1
	goto a
Y:
	j = e
	u = e
	goto b
h:
	T = h + 1
	if e != T {
		y = y + 2
		h = T
		goto s
	}
	goto Y
t:
	if uint32((s-8234)&65535) < 65508 {
		goto i
	}
	if uint32((s-8208)&65535) < 24 {
		goto i
	}
	goto h
v:
	if uint32((t-8234)&65535) < 65508 {
		j = h
		u = i
		goto b
	}
	if uint32((t-8208)&65535) < 24 {
		j = h
		u = i
		goto b
	}
	goto w
x:
	aA = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aA)
	goto k
j:
	aB = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aB)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto k
z:
	U = B&31 | l<<5
	goto A
c:
	return 0
D:
	w = aK
	goto E
F:
	x = aL
	goto G
H:
	I = G
	goto I
J:
	ad = w
	goto K
L:
	g = ad
	goto M
N:
	ap = base.I32_extend8_s(base.B2i32(g != 0))
	goto W
O:
	aN = Fn26959(m, f+0)
	a = m.M
	n = aN
	goto P
Q:
	K = g
	goto R
S:
	ah = c + 66
	goto T
V:
	am = 2
	an = 1
	ao = aj - an
	if an < ao {
		L = L + am
		aj = ao
		N = N + am
		goto U
	}
	o = J
	goto d
X:
	O = E
	goto l
}
func Fn24413(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) {
	a := m.M
	var p, j, U, V, W, D, q, E, X, d, Y, Z, aa, F, r, G int32
	var ab, e, ac, ad, ae, af, s, ag, f, t, H, u, I, b, k, v int32
	var w, x, g, J, ah, ai, h, y, K, z, L, c, l, A, B, C int32
	var i, N, aj int32
	var n, O, P, Q, o, R, S, T int64
	p = l0 + 7192
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if -1 <= j {
		goto f
	}
g:
	V = Fn27102(m, p, j+1, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if V == 0 {
		d = D
		goto h
	}
	q = D
i:
	E = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = E
	X = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(X+q<<3))) = base.I64_extend_i32_s(l1)
	d = E
h:
	if -1 <= d {
		goto j
	}
k:
	Z = Fn27102(m, p, d+1, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if Z == 0 {
		e = F
		goto l
	}
	r = F
m:
	G = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = G
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(ab+r<<3))) = l2
	e = G
l:
	if -1 <= e {
		goto n
	}
o:
	ad = Fn27102(m, p, e+1, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	s = af
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = s + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(ag+s<<3))) = l3
p:
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l2&-4294967296 == 4294967296 {
		h = f
		goto b
	}
	if l2 == 0 {
		h = f
		goto b
	}
	if 0 < f {
		h = f
		goto b
	}
	n = l2 & -49153
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
	if t != 0 {
		goto r
	}
	J = -1
s:
	Fn27101(m, l0+7212, n, J^-1, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l4)))
	h = ai
b:
	if l3&-4294967296 == 4294967296 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	if 0 < h {
		goto c
	}
	o = l3 & -49153
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
	if y != 0 {
		goto t
	}
	N = -1
u:
	Fn27101(m, l0+7212, o, N^-1, l4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	return
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	if j < U {
		q = j
		goto i
	}
	goto g
a:
	return
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	if d < Y {
		r = d
		goto m
	}
	goto k
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	if e < ac {
		s = e
		goto q
	}
	goto o
r:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	u = base.I32_div_s(t, int32(2))
	O = *(*int64)(unsafe.Add(a, uint32(H+u<<3)))
	if n == O {
		g = u
		goto d
	}
	I = t
	b = u
	k = 0
	P = O
v:
	if uint64(n) < uint64(P) {
		goto w
	}
	if b == k {
		goto x
	}
	v = I
	w = b
y:
	x = base.I32_div_s(v+w, int32(2))
	Q = *(*int64)(unsafe.Add(a, uint32(H+x<<3)))
	if n != Q {
		I = v
		b = x
		k = w
		P = Q
		goto v
	}
	g = x
d:
	if 0 <= g {
		h = f
		goto b
	}
	J = g
	goto s
x:
	g = -2 - b
	goto d
w:
	if b == k {
		g = b ^ -1
		goto d
	}
	v = b
	w = k
	goto y
t:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	z = base.I32_div_s(y, int32(2))
	R = *(*int64)(unsafe.Add(a, uint32(K+z<<3)))
	if o == R {
		i = z
		goto e
	}
	L = y
	c = z
	l = 0
	S = R
z:
	if uint64(o) < uint64(S) {
		goto A
	}
	if c == l {
		goto B
	}
	A = L
	B = c
C:
	C = base.I32_div_s(A+B, int32(2))
	T = *(*int64)(unsafe.Add(a, uint32(K+C<<3)))
	if o != T {
		L = A
		c = C
		l = B
		S = T
		goto z
	}
	i = C
e:
	if 0 <= i {
		goto c
	}
	N = i
	goto u
B:
	i = -2 - c
	goto e
A:
	if c == l {
		i = c ^ -1
		goto e
	}
	A = c
	B = l
	goto C
}
func Fn24839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, Z, b, aa, A, B, o, C, D, p, ab, f, c, ac, d, ad int32
	var q, ae, g, af, E, F, ag, G, ah, ai, r, aj, H, I, J, ak int32
	var al, K, am, s, t, an, L, h, u, N, ao, i, ap, v, j, w int32
	var O, P, Q, k, aq, R, ar, S, T, as, at, U, au, av, aw, ax int32
	var ay, az, aA, aB, V, aC, aD, aE, aF, aG, aH, aI, W, aJ, aK, aL int32
	var aM, aN, aO, e, aP, x, aQ, X, aR, aS, aT, aU, Y, aV, l, aW int32
	var aX, n, aY, aZ, a0, a1, y int32
	_, _, _, _, _, _ = aw, az, aE, aH, aY, a0
	z = 0
	Z = m.G0
	b = Z - 480
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if A < z {
		goto f
	}
	B = A >> 5
g:
	if 128 < B {
		y = z
		goto e
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 208
	C = b + 204
	D = 129
	p = b + 476
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if f < o {
		goto h
	}
	c = f >> 5
i:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if ac <= 0 {
		goto j
	}
	E = c
k:
	F = E
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	G = b + 208
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(G+F<<1))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = Fn26443(m, ai, G)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if r != 0 {
		goto m
	}
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(I)
	J = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(ak)
	Fn25392(m, l1, b+76, b+75)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	if 32 <= uint32(K) {
		goto n
	}
	e = o
o:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+476))
	if 0 < aP {
		goto b
	}
	x = Fn24781(m, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if e != 0 {
		goto p
	}
	X = x
q:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn26445(m, aR, X, 23941468, b+476)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	n = 0
c:
	aY = Fn26714(m, b+76)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn26714(m, b+140)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	y = n
e:
	m.G0 = b + 480
	return y
f:
	B = aa
	goto g
h:
	c = ab
	goto i
j:
	if f&1 != 0 {
		goto r
	}
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	if d != 0 {
		goto s
	}
r:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	F = c
	goto l
s:
	if c <= 0 {
		g = d
		goto d
	}
	if D < c {
		g = d
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&2 != 0 {
		goto t
	}
	q = ad
u:
	if q == d {
		g = d
		goto d
	}
	Fn26969(m, d, q, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	g = ae
d:
	af = Fn26973(m, g, D, c, p)
	a = m.M
	E = af
	goto k
t:
	q = l1 + 6
	goto u
a:
	return 0
m:
	if r != 23941468 {
		goto v
	}
	H = 0
w:
	y = H
	goto e
v:
	H = r
	goto w
b:
	n = e
	goto c
p:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn26445(m, aT, x, e, b+476)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Y = 0
	aV = *(*int32)(unsafe.Add(a, uint32(b)+476))
	if Y < aV {
		n = Y
		goto c
	}
	l = Fn25472(m, 8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	Fn24884(m, l0+200, e, l, b+476)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	if am != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309316
	aB = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(aB)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+44))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, V, l1, b+4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn26022(m, l0+52, b+4, b+140, b+476)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn26714(m, b+4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
y:
	W = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+476))
	if W < aJ {
		n = W
		goto c
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+144)))
	if uint32(aK) <= 31 {
		goto z
	}
	aN = Fn24885(m, l0+192, b+140, b+476)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = aN
	goto o
x:
	s = b + 76
	t = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = base.I32_extend16_s(K)
	if L < t {
		goto A
	}
	h = L >> 5
B:
	u = b + 71
	N = 4
	ao = m.G0
	i = ao - 16
	m.G0 = i
	if u == 0 {
		S = 0
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if v < 0 {
		goto D
	}
	j = v >> 5
E:
	if t < j {
		goto F
	}
	w = j
G:
	O = j - w
	if h < O {
		goto H
	}
	P = O
I:
	Q = 0
	if Q <= h {
		goto J
	}
	k = Q
K:
	if k <= N {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	ar = Fn26974(m, u, N, k, i+12)
	a = m.M
	S = ar
C:
	m.G0 = i + 16
	T = b + 71
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(S+T))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309316
	at = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(at)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+44))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, U, T, b+4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn26022(m, l0+52, b+4, b+140, b+476)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn26714(m, b+4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto y
A:
	h = an
	goto B
D:
	j = ap
	goto E
F:
	w = t
	goto G
H:
	P = h
	goto I
J:
	k = P
	goto K
L:
	aq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if v&2 != 0 {
		goto N
	}
	R = aq
O:
	Fn26466(m, w<<1+R, u, k)
	a = m.M
	goto M
N:
	R = b + 82
	goto O
z:
	aL = Fn24781(m, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	X = aL
	goto q
}
func Fn24869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aL, r, aM, aN, i, aO, aP, O, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var P, Q, R, b, aY, j, aZ, d, a0, a1, a2, g, S, a3, s, a4 int32
	var a5, c, a6, a7, T, U, V, C, W, X, Y, D, Z, E, aa, F int32
	var ab, ac, e, h, t, ad, ae, af, G, ag, ah, H, u, ai, I, v int32
	var w, J, aj, ak, al, am, an, a8, f, a9, ba, ao, k, bb, bc, bd int32
	var be, ap, l, n, bf, bg, bh, bi, bj, bk, bl, aq, o, bm, p, bn int32
	var ar, bo, as, q, bp, at, au, av, aw, ax, bq, ay, x, K, br, az int32
	var y, L, aA, bs, bt, bu, aB, aC, aD, aE, aF, bv, aG, z, N, bw int32
	var aH, A, bx, by int32
	var B, bz, bA, aI, bB, bC, bD, aJ, bE, bF, bG, aK, bH int64
	var bI float64
	_, _, _, _, _ = a1, bb, bm, bn, bp
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aL {
		goto g
	}
	r = Fn25472(m, 8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if r != 0 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < by {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
g:
	return 0
a:
	return 0
o:
	aN = m.G0
	i = aN - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(r))) = 23941628
	Fn26561(m, 25707456)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if aP == 0 {
		goto p
	}
q:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aV {
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch aW {
	case 0:
		R = 9357320
		goto h
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bx = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn27846(m, bx)
	a = m.M
	m.G0 = i + 16
	return r
p:
	O = Fn26433(m, 15831, 15832, 0, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = O
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aR {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 16973
	aS = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = 16991
	aT = 1
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(aT)
	Fn24990(m, 18, 16992)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto q
i:
	aY = *(*int32)(unsafe.Add(a, _consts[98]))
	j = Fn26443(m, aY, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if j == 0 {
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bk + 1
	bl = m.G0
	aq = 16
	o = bl - aq
	m.G0 = o
	bm = Fn27771(m, o)
	a = m.M
	bC = *(*int64)(unsafe.Add(a, uint32(o)))
	bD = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + aq
	aJ = 1000
	bE = base.I64_div_s(bD, aJ)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = base.F64_convert_i64_s(bC*aJ + bE)
	p = j
c:
	bn = 25707452
	ar = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = ar + 1
	if 99 <= ar {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	goto f
h:
	b = R
	goto i
r:
	R = l0 + 19
	goto h
s:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if P != 0 {
		goto w
	}
	Q = 9357320
x:
	b = Q
	goto i
w:
	Q = P
	goto x
t:
	d = Fn25472(m, 88)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if d != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	p = 0
	goto c
d:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m.T0[bg].(func(*base.Module, int32))(m, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if n != 0 {
		goto z
	}
A:
	if l == 0 {
		goto B
	}
	Fn25474(m, l)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	p = 0
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	l = 0
	n = ap
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23941960
	a1 = Fn25595(m, d+4, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(d)+46)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = B
	g = d + 56
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = B
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 17012
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(g))) = 23941868
	Fn24898(m, d, l0, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	s = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s < a4 {
		l = s
		n = s
		goto d
	}
	a5 = Fn28022(m, b)
	a = m.M
	c = Fn25472(m, a5+1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if c == 0 {
		ap = s
		goto j
	}
	if (b^c)&3 != 0 {
		goto C
	}
	if b&3 == 0 {
		e = b
		h = c
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
	if T == 0 {
		goto b
	}
	U = 1
	V = c + U
	C = b + U
	if C&3 == 0 {
		goto D
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	if W == 0 {
		goto b
	}
	X = 2
	Y = c + X
	D = b + X
	if D&3 == 0 {
		goto E
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	if Z == 0 {
		goto b
	}
	E = 3
	aa = c + E
	F = b + E
	if F&E == 0 {
		goto F
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
	if ab == 0 {
		goto b
	}
	ac = 4
	e = b + ac
	h = c + ac
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = -2139062144
	if (16843008-t|t)&ad != ad {
		I = e
		v = t
		w = h
		goto k
	}
	ae = e
	af = t
	G = h
G:
	*(*int32)(unsafe.Add(a, uint32(G))) = af
	ag = 4
	ah = G + ag
	H = ae + ag
	u = *(*int32)(unsafe.Add(a, uint32(H)))
	ai = -2139062144
	if (16843008-u|u)&ai == ai {
		ae = H
		af = u
		G = ah
		goto G
	}
	I = H
	v = u
	w = ah
k:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(v)
	if v&255 == 0 {
		goto b
	}
	J = I + 1
	aj = w
H:
	ak = 1
	al = aj + ak
	am = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(am)
	if am != 0 {
		J = J + ak
		aj = al
		goto H
	}
b:
	an = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if an < a8 {
		l = an
		n = c
		goto d
	}
	f = Fn25472(m, 16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if f == 0 {
		ap = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	ba = m.G0
	ao = 16
	k = ba - ao
	m.G0 = k
	bb = Fn27771(m, k)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(k)))
	bA = *(*int64)(unsafe.Add(a, uint32(k)+8))
	m.G0 = k + ao
	aI = 1000
	bB = base.I64_div_s(bA, aI)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_convert_i64_s(bz*aI + bB)
	bc = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn26445(m, bc, c, f, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < be {
		l = f
		n = c
		goto d
	}
	p = f
	goto c
C:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	I = b
	v = a7
	w = c
	goto k
D:
	e = C
	h = V
	goto e
E:
	e = D
	h = Y
	goto e
F:
	e = F
	h = aa
	goto e
z:
	Fn25474(m, n)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto A
B:
	p = 0
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = -1
	bo = m.G0
	as = 16
	q = bo - as
	m.G0 = q
	bp = Fn27771(m, q)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(q)))
	bG = *(*int64)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + as
	aK = 1000
	bH = base.I64_div_s(bG, aK)
	at = *(*int32)(unsafe.Add(a, _consts[98]))
	au = i + 12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = av + 1
	ax = *(*int32)(unsafe.Add(a, uint32(at)+28))
	if ax <= aw {
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(at)))
	ay = 12
	x = bq + av*ay + ay
	K = aw
J:
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 <= br {
		goto K
	}
	az = K + 1
	if az < ax {
		x = x + 12
		K = az
		goto J
	}
	y = 0
l:
	if y != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, _consts[99])) = 0
	goto v
I:
	y = 0
	goto l
K:
	*(*int32)(unsafe.Add(a, uint32(au))) = K
	y = x
	goto l
L:
	L = y
N:
	aA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if 0 < bs {
		goto m
	}
	bI = *(*float64)(unsafe.Add(a, uint32(aA)+8))
	if base.F64_gt(base.F64_sub(base.F64_convert_i64_s(bF*aK+bH), bI), float64(180000)) == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn26454(m, bt, L)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
m:
	aB = *(*int32)(unsafe.Add(a, _consts[98]))
	aC = i + 12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = aD + 1
	aF = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	if aF <= aE {
		goto O
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aB)))
	aG = 12
	z = bv + aD*aG + aG
	N = aE
P:
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 <= bw {
		goto Q
	}
	aH = N + 1
	if aH < aF {
		z = z + 12
		N = aH
		goto P
	}
	A = 0
n:
	if A != 0 {
		L = A
		goto N
	}
	goto M
O:
	A = 0
	goto n
Q:
	*(*int32)(unsafe.Add(a, uint32(aC))) = N
	A = z
	goto n
}
func Fn25828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var E, bf, b, U, bg, av, bh, g, n, i, h, w, F, j, bi, V int32
	var W, aw, X, c, ax, bj, G, bk, bl, bm, Y, Z, aa, ay, p, x int32
	var az, aA, aB, d, bn, aC, H, aD, bo, bp, bq, ab, ac, aE, aF, aG int32
	var aH, br, aI, q, aJ, bs, aK, aL, aM, I, J, r, bt, ad, ae, aN int32
	var af, e, aO, bu, K, bv, bw, bx, ag, ah, ai, aP, s, y, aQ, aR int32
	var aS, f, by, aT, L, aU, bz, bA, bB, aj, ak, aV, aW, aX, aY, bC int32
	var aZ, t, a0, bD, a1, a2, a3, N, al, am, bE, a4, a5, a6, a7, an int32
	var O, k, z, A, l, ao, ap, a8, bF, aq, P, bG, ar, as, bH, a9 int32
	var ba, bb, bc, B, u, Q, bI, bd, o, R, at, S, bJ, bK, bL, bM int32
	var bN, bO, v, au, T, be, bP, C, D, bQ, bR int32
	var bS, bT int64
	_ = bQ
	E = 0
	bf = m.G0
	b = bf - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	bS = Fn26985(m, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto d
	}
	av = Fn26982(m, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto d
	}
	if av < 0 {
		C = E
		D = E
		goto e
	}
	g = av
	n = 1
	i = E
x:
	if n == 1 {
		goto y
	}
	k = b + 16
	z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if z == 0 {
		goto z
	}
	A = z + 2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 0 <= ao {
		goto A
	}
	if uint32(l) < 48 {
		goto B
	}
	if uint32(l) < 64 {
		goto C
	}
	if base.I32_extend16_s(l) < 0 {
		goto f
	}
	aq = l & 63
	if uint32(l) < 16448 {
		P = A
		goto m
	}
	if 32704 <= uint32(l) {
		goto D
	}
	P = z + 4
m:
	if 47 < uint32(aq) {
		ar = P
		as = aq
		goto n
	}
	bG = Fn26131(m, k, P, aq, g)
	a = m.M
	u = bG
a:
	Q = u
E:
	bT = Fn26985(m, l1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto d
	}
	bd = base.I32_wrap_i64(bT) - base.I32_wrap_i64(bS)
	if 2 <= Q {
		goto F
	}
	if Q == 0 {
		C = i
		D = n
		goto e
	}
	T = i
G:
	if l2 <= bd {
		C = T
		D = n
		goto e
	}
	be = Fn26982(m, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto d
	}
	if 0 <= be {
		g = be
		n = n + 1
		i = T
		goto x
	}
	C = T
	D = n
e:
	if l7 != 0 {
		goto H
	}
I:
	bQ = Fn23438(m, b+16)
	a = m.M
	bR = m.ExcPending
	if bR == 0 {
		m.G0 = b + 32
		return C
	}
d:
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	h = b + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = w + 2
	j = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if uint32(j) < 48 {
		goto J
	}
	if uint32(j) < 64 {
		goto K
	}
	if base.I32_extend16_s(j) < 0 {
		goto o
	}
	J = j & 63
	if uint32(j) < 16448 {
		r = F
		goto p
	}
	if 32704 <= uint32(j) {
		goto L
	}
	r = w + 4
p:
	if 47 < uint32(J) {
		al = r
		am = J
		goto q
	}
	if J != 0 {
		goto M
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	ad = bt
	ae = r + 2
N:
	aN = ad + 1
	if 5 <= ad {
		goto O
	}
	aQ = aN
	aR = ae
P:
	aS = aQ + 1
	f = aR
Q:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if by == g {
		goto R
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	aZ = bC & 32767
	if uint32(aZ) < 16384 {
		t = f + 4
		goto r
	}
	if aZ != 32767 {
		t = f + 6
		goto r
	}
	t = f + 8
r:
	a0 = aS - 1
	if 2 < a0 {
		aS = a0
		f = t
		goto Q
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if bD == g {
		goto S
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a2
	a3 = a2
T:
	N = a3
g:
	O = N
h:
	Q = O
	goto E
J:
	if j != 0 {
		goto U
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	V = bi
	W = w + 4
V:
	aw = V + 1
	if 5 <= V {
		goto W
	}
	az = aw
	aA = W
X:
	aB = az + 1
	d = aA
Y:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bn == g {
		goto Z
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	aI = br & 32767
	if uint32(aI) < 16384 {
		q = d + 4
		goto s
	}
	if aI != 32767 {
		q = d + 6
		goto s
	}
	q = d + 8
s:
	aJ = aB - 1
	if 2 < aJ {
		aB = aJ
		d = q
		goto Y
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if bs == g {
		goto aa
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aL
	aM = aL
ab:
	I = aM
i:
	O = I
	goto h
U:
	V = j
	W = F
	goto V
W:
	X = aw
	c = W
ac:
	ax = int32(uint32(X) >> 1)
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if g < bj {
		goto ad
	}
	aa = X - ax
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if uint32(ay) < 64512 {
		goto ae
	}
	if ay == 65535 {
		goto af
	}
	p = aa
	x = c + 6
j:
	if 5 < p {
		X = p
		c = x
		goto ac
	}
	az = p
	aA = x
	goto X
ad:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if uint32(G) < 64512 {
		Y = G
		Z = c + 4
		goto t
	}
	if G == 65535 {
		goto ag
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	Y = bm | G<<16 + 67108864
	Z = c + 6
t:
	p = ax
	x = Z + Y<<1
	goto j
ag:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	Y = bk | bl<<16
	Z = c + 8
	goto t
ae:
	p = aa
	x = c + 4
	goto j
af:
	p = aa
	x = c + 8
	goto j
Z:
	aC = d + 2
	H = int32(*(*int16)(unsafe.Add(a, uint32(aC))))
	if H < 0 {
		goto ah
	}
	aD = H & 65535
	if uint32(H) < 16384 {
		ab = aD
		ac = d + 4
		goto u
	}
	if H != 32767 {
		goto ai
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ab = bp | bq<<16
	ac = d + 8
u:
	aE = 1
	aF = ac + ab<<(uint(aE)%32)
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if 64 <= uint32(aG) {
		goto aj
	}
	aH = aE
ak:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aF
	I = aH
	goto i
ah:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aC
	I = 2
	goto i
ai:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ab = bo | aD<<16 - 1073741824
	ac = d + 6
	goto u
aj:
	aH = int32(uint32(aG)>>15) ^ 3
	goto ak
aa:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q + 2
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if uint32(aK) < 64 {
		aM = 1
		goto ab
	}
	I = int32(uint32(aK)>>15) ^ 3
	goto i
k:
	O = an
	goto h
o:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a7
	an = a7
	goto k
q:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if g != bE {
		goto o
	}
	a4 = al + 2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = am - 49
	a5 = 1
	if am != 48 {
		an = a5
		goto k
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if uint32(a6) < 64 {
		an = a5
		goto k
	}
	O = int32(uint32(a6)>>15) ^ 3
	goto h
K:
	al = F
	am = j
	goto q
L:
	r = w + 6
	goto p
M:
	ad = J
	ae = r
	goto N
O:
	af = aN
	e = ae
al:
	aO = int32(uint32(af) >> 1)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if g < bu {
		goto am
	}
	ai = af - aO
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(aP) < 64512 {
		goto an
	}
	if aP == 65535 {
		goto ao
	}
	s = ai
	y = e + 6
l:
	if 5 < s {
		af = s
		e = y
		goto al
	}
	aQ = s
	aR = y
	goto P
am:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(K) < 64512 {
		ag = K
		ah = e + 4
		goto v
	}
	if K == 65535 {
		goto ap
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ag = bx | K<<16 + 67108864
	ah = e + 6
v:
	s = aO
	y = ah + ag<<1
	goto l
ap:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ag = bv | bw<<16
	ah = e + 8
	goto v
an:
	s = ai
	y = e + 4
	goto l
ao:
	s = ai
	y = e + 8
	goto l
R:
	aT = f + 2
	L = int32(*(*int16)(unsafe.Add(a, uint32(aT))))
	if L < 0 {
		goto aq
	}
	aU = L & 65535
	if uint32(L) < 16384 {
		aj = aU
		ak = f + 4
		goto w
	}
	if L != 32767 {
		goto ar
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	aj = bA | bB<<16
	ak = f + 8
w:
	aV = 1
	aW = ak + aj<<(uint(aV)%32)
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if 64 <= uint32(aX) {
		goto as
	}
	aY = aV
at:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aW
	N = aY
	goto g
aq:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aT
	N = 2
	goto g
ar:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	aj = bz | aU<<16 - 1073741824
	ak = f + 6
	goto w
as:
	aY = int32(uint32(aX)>>15) ^ 3
	goto at
S:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t + 2
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+2)))
	if uint32(a1) < 64 {
		a3 = 1
		goto T
	}
	N = int32(uint32(a1)>>15) ^ 3
	goto g
z:
	u = 0
	goto a
b:
	u = B
	goto a
f:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bc
	B = bc
	goto b
A:
	if g != l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ao - ap
	if ao != 0 {
		B = ap
		goto b
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if uint32(a8) < 64 {
		B = ap
		goto b
	}
	u = int32(uint32(a8)>>15) ^ 3
	goto a
B:
	bF = Fn26131(m, k, A, l, g)
	a = m.M
	u = bF
	goto a
n:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if g != bH {
		goto f
	}
	a9 = ar + 2
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = as - 49
	ba = 1
	if as != 48 {
		B = ba
		goto b
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if uint32(bb) < 64 {
		B = ba
		goto b
	}
	u = int32(uint32(bb)>>15) ^ 3
	goto a
C:
	ar = A
	as = l
	goto n
D:
	P = z + 6
	goto m
F:
	if i < l3 {
		goto au
	}
	au = i
av:
	if Q != 2 {
		T = au
		goto G
	}
	C = au
	D = n
	goto e
au:
	if l6 != 0 {
		goto aw
	}
ax:
	if l4 != 0 {
		goto ay
	}
az:
	if l5 != 0 {
		goto aA
	}
aB:
	au = i + 1
	goto av
aw:
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = int32(*(*int16)(unsafe.Add(a, uint32(o))))
	at = R & 65535
	if R < 0 {
		goto aC
	}
	if uint32(R) <= 16447 {
		goto aD
	}
	if uint32(R) <= 32703 {
		goto aE
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	v = bN | bO<<16
c:
	*(*int32)(unsafe.Add(a, uint32(l6+i<<2))) = v
	goto ax
aC:
	S = at & 32767
	if uint32(S) < 16384 {
		v = S
		goto c
	}
	if S == 32767 {
		bK = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
		bL = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
		v = bK | bL<<16
		goto c
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	v = bJ | S<<16 - 1073741824
	goto c
aD:
	v = int32(uint32(at)>>6) - 1
	goto c
aE:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	v = bM | at<<10&33488896 - 16842752
	goto c
ay:
	*(*int32)(unsafe.Add(a, uint32(l4+i<<2))) = bd
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(l5+i<<2))) = n
	goto aB
H:
	*(*int32)(unsafe.Add(a, uint32(l7))) = D
	goto I
}
func Fn26300(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, k, p, q, g, G, aa, H, I, ab, J, K, w, l, b, c int32
	var d, L, N, O, x, y, P, r, Q, R, z, A, S, s, T, B int32
	var C, D, E, h, t, u, v, U, V, n, e, f, o, ac, W, X int32
	var Y, ad, ae, i, j, af, Z int32
	F = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = k + 37
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = int32(*(*int8)(unsafe.Add(a, uint32(k)+36)))
	if H <= F {
		goto e
	}
	if uint32(q) <= uint32(G) {
		goto e
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(I)
	ab = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = I
	J = ab - 1
	K = 1
i:
	w = K
	l = J
	b = aa
	c = H
	d = G
f:
	if w == 0 {
		goto j
	}
	if 3 < uint32(c) {
		goto k
	}
	if uint32(g) <= uint32(b) {
		t = l
		u = b
		v = c
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c+p))) = uint8(N)
	O = 1
	x = b + O
	y = int32(int64(N<<(uint(c<<3)%32)) | int64(l))
	P = 4
	r = c + O
	if r == P {
		goto l
	}
	if uint32(g) <= uint32(x) {
		goto m
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(r+p))) = uint8(Q)
	R = 2
	z = b + R
	A = int32(int64(Q<<(uint(r<<3)%32)) | int64(y))
	S = 4
	s = c + R
	if s == S {
		goto n
	}
	if uint32(g) <= uint32(z) {
		goto o
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(s+p))) = uint8(T)
	B = 3
	C = b + B
	D = int32(int64(T<<(uint(s<<(uint(B)%32))%32)) | int64(A))
	E = 4
	h = c + B
	if h == E {
		goto p
	}
	if uint32(C) < uint32(g) {
		goto q
	}
	t = D
	u = C
	v = h
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+44)) = t + 1
	*(*uint8)(unsafe.Add(a, uint32(U)+36)) = uint8(v)
	i = u
	j = d
b:
	if uint32(g) <= uint32(i) {
		goto d
	}
	if uint32(j) < uint32(q) {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < af {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	return
e:
	J = F
	K = 0
	goto i
g:
	w = 0
	l = e
	b = f
	c = o
	d = Z
	goto f
j:
	if uint32(g) <= uint32(b) {
		i = b
		j = d
		goto b
	}
	L = 0
	if uint32(q) <= uint32(d) {
		i = b
		j = d
		goto b
	}
	w = 1
	l = L
	c = L
	goto f
a:
	if 1114111 < uint32(e) {
		goto h
	}
	if e&2095104 == 55296 {
		goto h
	}
	if uint32(e) <= 65535 {
		goto r
	}
	ac = int32(uint32(e)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ac)
	W = e&1023 | -9216
	X = d + 2
	if uint32(X) < uint32(q) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(Y)+116)) = uint16(W)
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+65)) = uint8(ad)
	i = f
	j = X
	goto b
k:
	n = c
	e = l
	f = b
	o = c
	goto a
q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(h+p))) = uint8(V)
	n = E
	e = int32(int64(V<<(uint(h<<3)%32)) | int64(D))
	f = b + 4
	o = h
	goto a
l:
	n = P
	e = y
	f = x
	o = c
	goto a
m:
	t = y
	u = x
	v = r
	goto c
n:
	n = S
	e = A
	f = z
	o = c
	goto a
o:
	t = A
	u = z
	v = s
	goto c
p:
	n = E
	e = D
	f = C
	o = h
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ae)+36)) = uint8(n)
	i = f
	j = d
	goto b
r:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(e)
	Z = d + 2
	goto g
s:
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(W)
	Z = d + 4
	goto g
}
func Fn26392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, V, b, W, C, X, Y, q, Z, aa, ab, f, ac, D, g, h int32
	var E, i, ad, F, j, ae, G, r, H, af, I, k, s, t, ag, c int32
	var ah, J, u, K, ai, v, L, aj, w, N, ak, x, y, al, am, an int32
	var ao, l, O, ap, aq, ar, as, at, d, z, au, av, aw, ax, ay, az int32
	var P, aA, aB, Q, R, aC, aD, aE, S, aF, aG, aH, aI, aJ, aK, T int32
	var n, aL, A, U, aM, B, aN, o, aO, aP, aQ, p int32
	var aR int64
	_, _, _, _, _ = an, as, ax, aF, aH
	e = 0
	V = m.G0
	b = V - 176
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e < W {
		p = e
		goto b
	}
	if 5 <= uint32(l2) {
		goto g
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	if l1 == C {
		goto h
	}
	q = l1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	Z = Fn28022(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	aR = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	Fn26508(m, b+116, b, b+172)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if 0 < ab {
		goto j
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(f) <= 127 {
		goto k
	}
l:
	D = 0
m:
	*(*uint8)(unsafe.Add(a, uint32(b+104))) = uint8(D)
	g = l0 + 2
	h = b + 105
	E = 4
n:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(i) <= 127 {
		goto o
	}
p:
	F = 0
q:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(F)
	j = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if uint32(j) <= 127 {
		goto r
	}
s:
	G = 0
t:
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(G)
	r = 2
	H = E - r
	if r < H {
		g = g + 4
		h = h + r
		E = H
		goto n
	}
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(af)
	I = b + 104
	if I != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = Fn26851(m, 8582081, ag, b+172)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if base.B2i32(l2 != 4)&base.B2i32(l2&6 != 2) == 0 {
		goto w
	}
	S = l2
x:
	aF = Fn26859(m, c, 24299507, c, b+172)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn26853(m, c, b+104, c, b+172)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn26849(m, c, S, l3, b+172)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	T = aJ
y:
	n = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if 0 < n {
		goto c
	}
	switch n + 128 {
	case 0:
		goto z
	case 1:
		goto d
	default:
	}
c:
	if 0 < n {
		goto A
	}
	B = T
B:
	if c == 0 {
		o = B
		goto e
	}
	Fn26834(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	o = B
e:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if aO == 0 {
		p = o
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn25474(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	p = o
b:
	m.G0 = b + 176
	return p
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	p = e
	goto b
h:
	X = Fn25585(m)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		q = X
		goto i
	}
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	o = e
	goto e
k:
	ac = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[100])))
	if int32(uint32(ac)>>(uint(f)%32))&1 != 0 {
		D = f
		goto m
	}
	goto l
o:
	ad = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[100])))
	if int32(uint32(ad)>>(uint(i)%32))&1 != 0 {
		F = i
		goto q
	}
	goto p
r:
	ae = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[100])))
	if int32(uint32(ae)>>(uint(j)%32))&1 != 0 {
		G = j
		goto t
	}
	goto s
u:
	k = I
C:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32((s-97)&255) < 26 {
		goto D
	}
	t = s
E:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(t)
	if t&255 != 0 {
		k = k + 1
		goto C
	}
	goto v
D:
	t = s - 32
	goto E
w:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 57
	switch l2 - 3 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	u = b + 40
	K = 24299424
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	ai = Fn28022(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ai
	x = b + 44
	y = u
f:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	an = Fn25464(m, b+48, al, am, b+172)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = b + 16
	O = 9216739
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	ap = Fn28022(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = Fn25464(m, b+48, aq, ar, b+172)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = b + 8
	z = b + 104
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == 0 {
		goto H
	}
	au = Fn28022(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
I:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = Fn25464(m, b+48, av, aw, b+172)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	P = Fn26852(m, c, az, l3, b+172)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aB == 2 {
		goto J
	}
	R = l2
K:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if aC != 0 {
		goto L
	}
M:
	if P != 0 {
		T = P
		goto y
	}
	S = R
	goto x
G:
	w = b + 24
	N = 24299488
	*(*int32)(unsafe.Add(a, uint32(w))) = N
	ak = Fn28022(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ak
	x = b + 28
	y = w
	goto f
F:
	v = b + 32
	L = 24299456
	*(*int32)(unsafe.Add(a, uint32(v))) = L
	aj = Fn28022(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aj
	x = b + 36
	y = v
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -128
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	R = Q
	goto K
L:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn25474(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto M
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	goto c
z:
	aL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aL == -127 {
		goto c
	}
	goto d
A:
	A = 0
N:
	U = A + 2
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l0+A))))
	if aM != 0 {
		A = U
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = -127
	*(*int32)(unsafe.Add(a, uint32(l3))) = (U - 2) >> 1
	B = l0
	goto B
}
func Fn26435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, M, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, a, ae, af int32
	if l3 < 8 {
		goto b
	}
	if uint32(l3) < 14 {
		goto c
	}
	if uint32(l3) < 32 {
		goto d
	}
	if uint32(l3) < 62 {
		goto e
	}
	if uint32(l3) < 128 {
		goto f
	}
	if uint32(l3) < 252 {
		goto g
	}
	if uint32(l3) < 510 {
		goto h
	}
	if uint32(l3) < 1022 {
		goto i
	}
	if uint32(l3) < 2040 {
		goto j
	}
	if uint32(l3) < 4094 {
		goto k
	}
	if uint32(l3) < 8192 {
		goto l
	}
	if uint32(l3) < 16382 {
		goto m
	}
	if uint32(l3) < 32750 {
		goto n
	}
	if uint32(l3) < 65522 {
		goto o
	}
	if uint32(l3) < 131072 {
		goto p
	}
	if uint32(l3) < 262140 {
		goto q
	}
	if uint32(l3) < 524288 {
		goto r
	}
	if uint32(l3) < 1048574 {
		goto s
	}
	if uint32(l3) < 2097144 {
		goto t
	}
	if uint32(l3) < 4194302 {
		goto u
	}
	if uint32(l3) < 8388594 {
		goto v
	}
	if uint32(l3) < 16777214 {
		goto w
	}
	if uint32(l3) < 33554394 {
		goto x
	}
	if uint32(l3) < 67108860 {
		goto y
	}
	if uint32(l3) < 134217690 {
		goto z
	}
	if uint32(l3) < 268435400 {
		goto A
	}
	if uint32(l3) < 536870910 {
		goto B
	}
	if 1073741789 < uint32(l3) {
		goto C
	}
	a = 27
D:
	ae = Fn26434(m, l0, l1, l2, a, l4)
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return ae
b:
	b = Fn26434(m, l0, l1, l2, 0, l4)
	c = m.ExcPending
	if c == 0 {
		return b
	}
a:
	return 0
c:
	d = Fn26434(m, l0, l1, l2, 1, l4)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return d
d:
	f = Fn26434(m, l0, l1, l2, 2, l4)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
e:
	h = Fn26434(m, l0, l1, l2, 3, l4)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h
f:
	j = Fn26434(m, l0, l1, l2, 4, l4)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
g:
	l = Fn26434(m, l0, l1, l2, 5, l4)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
h:
	o = Fn26434(m, l0, l1, l2, 6, l4)
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return o
i:
	q = Fn26434(m, l0, l1, l2, 7, l4)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
j:
	s = Fn26434(m, l0, l1, l2, 8, l4)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
k:
	u = Fn26434(m, l0, l1, l2, 9, l4)
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return u
l:
	w = Fn26434(m, l0, l1, l2, 10, l4)
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return w
m:
	y = Fn26434(m, l0, l1, l2, 11, l4)
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
n:
	A = Fn26434(m, l0, l1, l2, 12, l4)
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return A
o:
	C = Fn26434(m, l0, l1, l2, 13, l4)
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return C
p:
	E = Fn26434(m, l0, l1, l2, 14, l4)
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return E
q:
	G = Fn26434(m, l0, l1, l2, 15, l4)
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return G
r:
	I = Fn26434(m, l0, l1, l2, 16, l4)
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return I
s:
	K = Fn26434(m, l0, l1, l2, 17, l4)
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return K
t:
	M = Fn26434(m, l0, l1, l2, 18, l4)
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return M
u:
	O = Fn26434(m, l0, l1, l2, 19, l4)
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return O
v:
	Q = Fn26434(m, l0, l1, l2, 20, l4)
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return Q
w:
	S = Fn26434(m, l0, l1, l2, 21, l4)
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return S
x:
	U = Fn26434(m, l0, l1, l2, 22, l4)
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return U
y:
	W = Fn26434(m, l0, l1, l2, 23, l4)
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return W
z:
	Y = Fn26434(m, l0, l1, l2, 24, l4)
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return Y
A:
	aa = Fn26434(m, l0, l1, l2, 25, l4)
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return aa
B:
	ac = Fn26434(m, l0, l1, l2, 26, l4)
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return ac
C:
	a = 28
	goto D
}
func Fn26903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, d, G, H, g, I, J, K, i, j, L, k, ac, l, h int32
	var N, n, o, p, ad, ae, O, q, P, Q, r, s, R, S, t, af int32
	var ag, u, v, T, w, x, y, U, ah, V, W, X, z, Y, A, B int32
	var e, C, ai, D, Z, E, F, aa, aj, b, ab int32
	c = -1
	if l3 == 0 {
		b = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f == 0 {
		b = c
		goto b
	}
	d = l1 & 268435455
	switch int32(uint32(l1)>>28) - 2 {
	case 0:
		goto c
	default:
		b = c
	case 2:
		goto d
	case 3:
		goto e
	}
b:
	return b
a:
	ab = -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	return ab
d:
	if d == 0 {
		b = c
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = W + d<<2
	z = *(*int32)(unsafe.Add(a, uint32(X)))
	if z <= 0 {
		goto a
	}
	Y = X + 4
	A = z
	B = 0
f:
	e = int32(uint32(A+B) >> 1)
	C = *(*int32)(unsafe.Add(a, uint32(Y+e<<2)))
	if 0 <= C {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = ai + C&2147483647
h:
	Z = Fn28015(m, f, D)
	a = m.M
	if Z < 0 {
		goto i
	}
	if Z == 0 {
		goto j
	}
	E = A
	F = e + 1
k:
	if F < E {
		A = E
		B = F
		goto f
	}
	goto a
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = ae + d<<1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if q == 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = q
	s = P
l:
	R = r + s
	S = O + 2 + R&-2
	t = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if t < Q {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = ag + t + (P - Q)
n:
	v = int32(uint32(R) >> 1)
	T = Fn28015(m, f, u)
	a = m.M
	if T < 0 {
		goto o
	}
	if T == 0 {
		goto p
	}
	w = r
	x = v + 1
q:
	if w <= x {
		goto a
	}
	r = w
	s = x
	goto l
c:
	if d == 0 {
		b = c
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = G + d<<2
	g = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if g == 0 {
		goto a
	}
	I = H + 2
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = g
	j = J
r:
	L = i + j
	k = int32(*(*uint16)(unsafe.Add(a, uint32(I+L&-2))))
	if k < K {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = ac + k + (J - K)
t:
	h = int32(uint32(L) >> 1)
	N = Fn28015(m, f, l)
	a = m.M
	if N < 0 {
		goto u
	}
	if N == 0 {
		goto v
	}
	n = i
	o = h + 1
w:
	if o < n {
		i = n
		j = o
		goto r
	}
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	p = 1
	ad = *(*int32)(unsafe.Add(a, uint32(I+g<<(uint(p)%32)+(g^-1)&p<<(uint(p)%32)+h<<2)))
	return ad
s:
	l = k + G
	goto t
u:
	n = h
	o = j
	goto w
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	y = int32(*(*uint16)(unsafe.Add(a, uint32(S+q<<1))))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if U <= y {
		goto x
	}
	V = y
y:
	return V | 1610612736
m:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = af + t
	goto n
o:
	w = v
	x = s
	goto q
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	V = ah + (y - U)
	goto y
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	aa = 2
	aj = *(*int32)(unsafe.Add(a, uint32(Y+z<<(uint(aa)%32)+e<<(uint(aa)%32))))
	b = aj
	goto b
g:
	D = C + W
	goto h
i:
	E = e
	F = B
	goto k
}
func Fn27406(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, aK, t, aL, u, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, v int32
	var f, w, x, y, z, A, g, h, i, B, C, D, E, F, G, H int32
	var I, b, J, K, c, L, N, d, O, P, e, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, j, k, an, ao, ap, aq, ar, as, at, au, l, n, av, aw int32
	var ax, ay, az, aA, aB, o, p, aC, aD, aE, aF, aG, aH, q, r, aI int32
	var aJ int32
	s = 12
	aK = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	t = 8
	aL = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	u = 4
	aM = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	aN = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	aP = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	aR = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	aS = *(*int32)(unsafe.Add(a, uint32(l2+t)))
	aT = *(*int32)(unsafe.Add(a, uint32(l2+u)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = aU
	f = aV
	w = 857760878
	x = 1634760805
	y = 2036477234
	z = aK
	A = aM
	g = aR
	h = aS
	i = aT
	B = aN
	C = aO
	D = aQ
	E = 1797285236
	F = aL
	G = aP
	H = 10
	for {
		I = f + x
		b = 16
		J = base.I32_rotl(v^I, b)
		K = J + D
		c = 12
		L = base.I32_rotl(K^f, c)
		N = L + I
		d = 8
		O = base.I32_rotl(N^J, d)
		P = O + K
		e = 7
		Q = base.I32_rotl(P^L, e)
		R = g + E
		S = base.I32_rotl(z^R, b)
		T = S + B
		U = base.I32_rotl(T^g, c)
		V = U + R
		W = Q + V
		X = y + h
		Y = base.I32_rotl(F^X, b)
		Z = Y + C
		aa = base.I32_rotl(Z^h, c)
		ab = aa + X
		ac = base.I32_rotl(ab^Y, d)
		ad = base.I32_rotl(W^ac, b)
		ae = w + i
		af = base.I32_rotl(A^ae, b)
		ag = af + G
		ah = base.I32_rotl(ag^i, c)
		ai = ah + ae
		aj = base.I32_rotl(ai^af, d)
		ak = aj + ag
		al = ad + ak
		am = base.I32_rotl(al^Q, c)
		j = am + W
		k = base.I32_rotl(j^ad, d)
		an = k + al
		ao = base.I32_rotl(S^V, d)
		ap = ao + T
		aq = base.I32_rotl(ap^U, e)
		ar = aq + ab
		as = base.I32_rotl(ar^aj, b)
		at = as + P
		au = base.I32_rotl(at^aq, c)
		l = au + ar
		n = base.I32_rotl(l^as, d)
		av = n + at
		aw = Z + ac
		ax = base.I32_rotl(aw^aa, e)
		ay = ax + ai
		az = base.I32_rotl(ay^O, b)
		aA = az + ap
		aB = base.I32_rotl(aA^ax, c)
		o = aB + ay
		p = base.I32_rotl(o^az, d)
		aC = p + aA
		aD = base.I32_rotl(ah^ak, e)
		aE = aD + N
		aF = base.I32_rotl(aE^ao, b)
		aG = aF + aw
		aH = base.I32_rotl(aG^aD, c)
		q = aH + aE
		r = base.I32_rotl(q^aF, d)
		aI = r + aG
		aJ = H - 1
		if aJ != 0 {
			v = p
			f = base.I32_rotl(an^am, e)
			w = o
			x = q
			y = l
			z = r
			A = n
			g = base.I32_rotl(av^au, e)
			h = base.I32_rotl(aC^aB, e)
			i = base.I32_rotl(aI^aH, e)
			B = aC
			C = aI
			D = av
			E = j
			F = k
			G = an
			H = aJ
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = r
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = k
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = n
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = p
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = j
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = o
	return
}
func Fn27470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, a0, b, aa, ab, ac, ad, ae, af, ag, z, k, A, n, ah, B int32
	var ai, aj, q, r, ak, al, a1, am, an, C, l, D, o, ao, E, ap int32
	var aq, s, t, ar, as, a2, g, a3, a4, a5, F, G, at, H, au, av int32
	var aw, u, I, J, a6, a7, K, h, L, N, ax, O, ay, az, aA, aB int32
	var v, aC, d, aD, a8, a9, ba, bb, P, i, Q, R, aE, S, aF, aG int32
	var aH, aI, w, aJ, e, bc, bd, be, bf, T, j, U, V, aK, W, aL int32
	var aM, aN, aO, x, aP, f, aQ, bg, bh, aR, bi, bj, bk, bl, aS, bm int32
	var bn, aT, bo, bp, bq, br, bs, bt, bu, bv, bw, aU, bx, aV, by, bz int32
	var bA, bB, X, aW, Y, bC, aX, aY, Z, c, bD, aZ, p int32
	y = 0
	a0 = m.G0
	b = a0 - 16
	m.G0 = b
	aa = l0 + 20
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = y
	ac = l0 + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = y
	ae = -26
	switch l2 - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		p = ae
	}
f:
	m.G0 = b + 16
	return p
a:
	p = -32
	goto f
i:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a3 != 36 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if a4 != 118 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if a5 != 61 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if uint32((F-58)&255) < 246 {
		goto a
	}
	G = 0
	at = F
	H = y
p:
	if 429496729 < uint32(G) {
		goto a
	}
	au = at&255 - 48
	av = G * 10
	if uint32(av^-1) < uint32(au) {
		goto a
	}
	aw = av + au
	u = H + 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g+H+4))))
	if 245 < uint32((I-58)&255) {
		G = aw
		at = I
		H = u
		goto p
	}
	if u == 0 {
		goto a
	}
	if base.B2i32(F == 48)&base.B2i32(u != 1) != 0 {
		goto a
	}
	if aw != 19 {
		p = ae
		goto f
	}
	if I&255 != 36 {
		goto a
	}
	J = g + u
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(J+4))))
	if a6 != 109 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(J+5))))
	if a7 != 61 {
		goto a
	}
	K = J + 6
	h = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32((L-58)&255) < 246 {
		d = h
		goto c
	}
	N = h
	ax = L
	O = h
q:
	if 429496729 < uint32(O) {
		d = h
		goto c
	}
	ay = ax&255 - 48
	az = O * 10
	if uint32(az^-1) < uint32(ay) {
		d = h
		goto c
	}
	aA = ay + az
	aB = 1
	v = N + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(K+N+aB))))
	if 245 < uint32((aC-58)&255) {
		N = v
		ax = aC
		O = aA
		goto q
	}
	if v == 0 {
		d = h
		goto c
	}
	if base.B2i32(L == 48)&base.B2i32(v != 1) != 0 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aA
	d = K + v
c:
	if d == 0 {
		goto a
	}
	aD = 44
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD))) = a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a9 != aD {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ba != 116 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bb != 61 {
		goto a
	}
	P = d + 3
	i = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32((Q-58)&255) < 246 {
		e = i
		goto d
	}
	R = i
	aE = Q
	S = i
r:
	if 429496729 < uint32(S) {
		e = i
		goto d
	}
	aF = aE&255 - 48
	aG = S * 10
	if uint32(aG^-1) < uint32(aF) {
		e = i
		goto d
	}
	aH = aF + aG
	aI = 1
	w = R + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(P+R+aI))))
	if 245 < uint32((aJ-58)&255) {
		R = w
		aE = aJ
		S = aH
		goto r
	}
	if w == 0 {
		e = i
		goto d
	}
	if base.B2i32(Q == 48)&base.B2i32(w != 1) != 0 {
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aH
	e = P + w
d:
	if e == 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = bc
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bd != 44 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if be != 112 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if bf != 61 {
		goto a
	}
	T = e + 3
	j = 0
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32((U-58)&255) < 246 {
		f = j
		goto e
	}
	V = j
	aK = U
	W = j
s:
	if 429496729 < uint32(W) {
		f = j
		goto e
	}
	aL = aK&255 - 48
	aM = W * 10
	if uint32(aM^-1) < uint32(aL) {
		f = j
		goto e
	}
	aN = aL + aM
	aO = 1
	x = V + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(T+V+aO))))
	if 245 < uint32((aP-58)&255) {
		V = x
		aK = aP
		W = aN
		goto s
	}
	if x == 0 {
		f = j
		goto e
	}
	if base.B2i32(U == 48)&base.B2i32(x != 1) != 0 {
		f = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aN
	f = T + x
e:
	if f == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = aQ
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bg != 36 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	bh = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aR = f + 1
	bi = Fn28022(m, aR)
	a = m.M
	bj = Fn27545(m, bh, ab, aR, bi, 0, b+12, b+8, 3)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto j
	}
	if bj != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bl
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if bm != 36 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = aS + 1
	bo = Fn28022(m, aT)
	a = m.M
	bp = Fn27545(m, bn, ad, aT, bo, 0, b+12, b+8, 3)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto j
	}
	if bp != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l0 == 0 {
		goto t
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bt == 0 {
		goto u
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(bu) < 16 {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bv != 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bw == 0 {
		goto k
	}
	c = -18
b:
	if c != 0 {
		p = c
		goto f
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if bD != 0 {
		goto w
	}
	aZ = 0
x:
	p = aZ
	goto f
n:
	am = 8734041
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if an == 0 {
		goto y
	}
	C = l1 + 1
	l = am
	D = 7
	o = an
z:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if o != ao {
		s = l
		t = o
		goto g
	}
	if ao == 0 {
		s = l
		t = o
		goto g
	}
	if D == 0 {
		s = l
		t = o
		goto g
	}
	E = 1
	ap = l + E
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aq != 0 {
		C = C + E
		l = ap
		D = D - E
		o = aq
		goto z
	}
	s = ap
	t = 0
g:
	ar = s
	as = t
A:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as-a2 != 0 {
		goto a
	}
	g = l1 + 8
	goto i
o:
	af = 8894209
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ag == 0 {
		goto B
	}
	z = l1 + 1
	k = af
	A = 8
	n = ag
C:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if n != ah {
		q = k
		r = n
		goto h
	}
	if ah == 0 {
		q = k
		r = n
		goto h
	}
	if A == 0 {
		q = k
		r = n
		goto h
	}
	B = 1
	ai = k + B
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aj != 0 {
		z = z + B
		k = ai
		A = A - B
		n = aj
		goto C
	}
	q = ai
	r = 0
h:
	ak = q
	al = r
D:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if al-a1 != 0 {
		goto a
	}
	g = l1 + 9
	goto i
B:
	ak = af
	al = 0
	goto D
y:
	ar = am
	as = 0
	goto A
j:
	return 0
t:
	c = -25
	goto b
u:
	c = -1
	goto b
v:
	c = -2
	goto b
k:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bx == 0 {
		goto E
	}
	if uint32(aU) < 8 {
		goto F
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if by != 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if bz == 0 {
		goto l
	}
	c = -20
	goto b
E:
	if aU != 0 {
		goto G
	}
	aV = -6
H:
	c = aV
	goto b
G:
	aV = -19
	goto H
F:
	c = -6
	goto b
l:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bA != 0 {
		goto I
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bB != 0 {
		c = -21
		goto b
	}
I:
	X = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if X == 0 {
		goto J
	}
	if 16777215 < uint32(X) {
		goto K
	}
	aW = -14
	Y = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if uint32(Y) < 8 {
		Z = aW
		goto m
	}
	if 2097152 < uint32(Y) {
		goto L
	}
	if uint32(Y) < uint32(X<<3) {
		Z = aW
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if bC == 0 {
		goto M
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if aX == 0 {
		goto N
	}
	if 16777215 < uint32(aX) {
		goto O
	}
	aY = 0
P:
	Z = aY
m:
	c = Z
	goto b
J:
	c = -16
	goto b
K:
	c = -17
	goto b
L:
	c = -15
	goto b
M:
	c = -12
	goto b
N:
	c = -28
	goto b
O:
	aY = -29
	goto P
w:
	aZ = -32
	goto x
}
func Fn27717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	a := m.M
	var f, ag, ah, ai, aj, ak, al, G, a3, a4, am, r, s, an, ao, t int64
	var H, I, a5, J, k, ap, a6, a7, u, v, n, aq, ar, as, a8, a9 int64
	var K, at, au, ba, c int64
	var bb, g, bc, b, av, bd, be, o, L, bf, bg, w, aw, N, bh, ax int32
	var bi, ay, bj, bk, bl, O, j, bm, az, x, P, p, bn, bo, Q, y int32
	var bp, bq, br, bs, h, R, S, T, aA, bt, z, aB, U, bu, aC, bv int32
	var aD, bw, bx, by, bz, bA, A, aE, V, bB, aF, bC, aG, bD, bE, bF int32
	var aH, e, bG, aI, bH, aJ, aK, aL, W, aM, X, bI, aN, B, bJ, bK int32
	var l, bL, bM, q, aO, bN, bO, aP, d, bP, i, Y, Z, aa, aQ, bQ int32
	var C, aR, ab, bR, aS, bS, aT, bT, bU, bV, bW, bX, D, aU, ac, bY int32
	var aV, bZ, aW, b0, b1, b2, aX, b3, E, b4, b5, b6, ad, b7, ae, b8 int32
	var aY, b9, aZ, af, a0, a1, ca, cb, cc, F, cd, ce, a2, cf, cg int32
	f = 0
	bb = m.G0
	g = bb - 32
	m.G0 = g
	switch l4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	default:
	case 14:
		goto o
	case 19:
		goto p
	case 21:
		goto q
	}
	ba = Fn27710(m, l0, l2, l3, l4)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	c = ba
a:
	m.G0 = g + 32
	return c
n:
	if l1 == 0 {
		c = f
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn28045(m, cc)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if F != 0 {
		goto r
	}
s:
	a2 = l1 + 28
	cf = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	Fn28045(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = 0
	Fn28045(m, l1)
	a = m.M
	c = f
	goto a
m:
	a1 = l1 + 28
	if 8 <= uint64(l3) {
		goto t
	}
	au = -1
u:
	c = au
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(g+24))) = -4294967275
	aY = 16
	*(*int64)(unsafe.Add(a, uint32(g+aY))) = 81604378629
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 17179869187
	*(*int64)(unsafe.Add(a, uint32(g))) = 8589934593
	b9 = m.G0
	aZ = b9 - aY
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = g
	af = g
	K = int64(1) << (uint(base.I64_extend_i32_u(int32(0))) % 64)
v:
	a0 = af + 4
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = a0
	at = int64(*(*int32)(unsafe.Add(a, uint32(af))))
	if 0 <= at {
		af = a0
		K = K | int64(1)<<(uint(at)%64)
		goto v
	}
	c = K
	goto a
q:
	if uint64(l3) <= 3 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+22))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b8
	c = 4
	goto a
p:
	if uint64(l3) <= 23 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 524296
	b7 = 20
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(b7)
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a9 | 20
	c = f
	goto a
l:
	b6 = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+54)) = uint16(b6)
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = as | 128
	if as&8 == 0 {
		c = f
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = a8 + 12
	c = f
	goto a
k:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if E != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	c = f
	goto a
j:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e == 0 {
		l = l2
		u = l3
		v = f
		goto c
	}
	G = 0
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bG != 1 {
		k = G
		goto d
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	am = a3 - a4
	if uint64(am) < uint64(l3) {
		goto A
	}
	r = l3
B:
	if r == 0 {
		k = G
		goto d
	}
	s = G
C:
	an = 4294967295
	ao = r - s
	if uint64(an) <= uint64(ao) {
		goto D
	}
	t = ao
E:
	aI = base.I32_wrap_i64(t)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bH != 1 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(e)+16))
	I = H + t
	if uint64(I) < uint64(H) {
		goto e
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(I) <= uint64(a5) {
		goto F
	}
e:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aJ)
	W = aJ
f:
	if aI != 0 {
		goto G
	}
H:
	J = t + s
	if uint64(J) < uint64(r) {
		s = J
		goto C
	}
	k = J
d:
	ap = l3 - k
	aM = l2 + base.I32_wrap_i64(k)
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bI == 1 {
		goto I
	}
	aN = 0
J:
	if aN == 0 {
		l = aM
		u = ap
		v = k
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	l = aM
	u = ap
	v = k
c:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if bL != 0 {
		goto M
	}
	n = Fn27718(m, l0, l, u)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	if n < 0 {
		goto N
	}
	d = l1 + 4
	bP = m.G0
	i = bP - 16
	m.G0 = i
	if n != 0 {
		goto O
	}
P:
	m.G0 = i + 16
	if uint64(n) < uint64(u) {
		goto Q
	}
R:
	c = v + n
	goto a
i:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bc)
	b = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 878082192
	*(*int64)(unsafe.Add(a, uint32(b))) = 2541551403134113400
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = Fn28022(m, av)
	a = m.M
	ag = base.I64_extend_i32_u(bd)
	be = m.G0
	o = be - 16
	m.G0 = o
	if ag != 0 {
		goto S
	}
T:
	m.G0 = o + 16
	aj = 12
	O = Fn28044(m, base.I32_wrap_i64(aj))
	a = m.M
	if O == 0 {
		az = 0
		goto g
	}
	j = Fn28044(m, 24)
	a = m.M
	if j != 0 {
		goto U
	}
	Fn28045(m, O)
	a = m.M
	x = 0
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = x
	if x == 0 {
		goto W
	}
	p = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bn = Fn27756(m, p, 11)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if bn == 0 {
		goto X
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(p)+11)) = uint8(br)
	bs = m.G0
	h = bs - 16
	m.G0 = h
	R = p
	ak = 12
	S = p
Y:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if p != 0 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(T)
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	A = -1
	aE = h + 15
	V = 1
	bB = Fn13342(m, bA^A, aE, V)
	a = m.M
	aF = bB ^ A
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = (bC+aF&255)*134775813 + V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	bD = int32(uint32(aG) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bF = Fn13342(m, bE^A, aE, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bF ^ A
aa:
	aH = 1
	al = ak - 1
	if al != 0 {
		R = R + aH
		ak = al
		S = S + aH
		goto Y
	}
	m.G0 = h + 16
	c = f
	goto a
S:
	L = av
	ah = ag
ab:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	w = -1
	aw = o + 15
	N = 1
	bh = Fn13342(m, bg^w, aw, N)
	a = m.M
	ax = bh ^ w
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = (bi+ax&255)*134775813 + N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	bj = int32(uint32(ay) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bl = Fn13342(m, bk^w, aw, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl ^ w
	ai = ah - 1
	if ai != 0 {
		L = L + 1
		ah = ai
		goto ab
	}
	goto T
g:
	x = az
	goto V
U:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = O
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(int32(1))
	az = j
	goto g
W:
	P = l1 + 28
	if P != 0 {
		goto ac
	}
ad:
	c = -1
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = 14
	goto ad
b:
	return 0
X:
	Q = l1 + 28
	if Q != 0 {
		goto ae
	}
af:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	c = -1
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = 20
	goto af
ag:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if bp == 1 {
		goto ai
	}
aj:
	Fn28045(m, y)
	a = m.M
	goto ah
ai:
	bq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn28045(m, bq)
	a = m.M
	goto aj
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(T)
	z = -1
	aB = h + 14
	U = 1
	bu = Fn13342(m, bt^z, aB, U)
	a = m.M
	aC = bu ^ z
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = (bv+aC&255)*134775813 + U
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	bw = int32(uint32(aD) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = Fn13342(m, bx^z, aB, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by ^ z
	bz = T ^ int32(uint32((aA|2)*(aA&65533^3))>>8)
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bz)
	goto aa
A:
	r = am
	goto B
D:
	t = an
	goto E
F:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aL == aK {
		W = aK
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = I
	W = aL + base.I32_wrap_i64(H)
	goto f
G:
	base.MemoryCopy(m, l2+base.I32_wrap_i64(s), W, aI)
	goto H
I:
	a6 = *(*int64)(unsafe.Add(a, uint32(X)+16))
	a7 = *(*int64)(unsafe.Add(a, uint32(X)+8))
	aN = base.B2i32(a6 == a7)
	goto J
K:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if bJ == 1 {
		goto ak
	}
al:
	Fn28045(m, B)
	a = m.M
	goto L
ak:
	bK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn28045(m, bK)
	a = m.M
	goto al
M:
	c = v
	goto a
N:
	q = l1 + 28
	if l0 == 0 {
		goto am
	}
	aO = Fn27692(m, l0)
	a = m.M
	if q == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = bO
an:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aP
h:
	c = -1
	goto a
am:
	if q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 18
	aP = 0
	goto an
O:
	Y = l
	aq = n
	Z = l
ao:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if l != 0 {
		goto ap
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(aa)
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	D = -1
	aU = i + 15
	ac = 1
	bY = Fn13342(m, bX^D, aU, ac)
	a = m.M
	aV = bY ^ D
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = (bZ+aV&255)*134775813 + ac
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aW
	b0 = int32(uint32(aW) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b2 = Fn13342(m, b1^D, aU, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b2 ^ D
aq:
	aX = 1
	ar = aq - 1
	if ar != 0 {
		Y = Y + aX
		aq = ar
		Z = Z + aX
		goto ao
	}
	goto P
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(aa)
	C = -1
	aR = i + 14
	ab = 1
	bR = Fn13342(m, bQ^C, aR, ab)
	a = m.M
	aS = bR ^ C
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = (bS+aS&255)*134775813 + ab
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aT
	bT = int32(uint32(aT) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bV = Fn13342(m, bU^C, aR, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bV ^ C
	bW = aa ^ int32(uint32((aQ|2)*(aQ&65533^3))>>8)
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(bW)
	goto aq
Q:
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(b3)
	goto R
y:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if b4 == 1 {
		goto ar
	}
as:
	Fn28045(m, E)
	a = m.M
	goto z
ar:
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn28045(m, b5)
	a = m.M
	goto as
x:
	ad = l1 + 28
	if ad != 0 {
		goto at
	}
au:
	c = -1
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = 18
	goto au
w:
	ae = l1 + 28
	if ae != 0 {
		goto av
	}
aw:
	c = -1
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = 18
	goto aw
t:
	ca = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cb
	au = 8
	goto u
r:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if cd == 1 {
		goto ax
	}
ay:
	Fn28045(m, F)
	a = m.M
	goto s
ax:
	ce = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fn28045(m, ce)
	a = m.M
	goto ay
}
func Fn27887(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var h, c, i, b, j, k, l, a, g, f, n, o float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>32)) & 2147483647
	if 1072693248 <= uint32(e) {
		goto a
	}
	if uint32(e) <= 1071644671 {
		goto b
	}
	if d < 0 {
		goto c
	}
	l = float64(1)
	a = base.F64_mul(base.F64_sub(l, l0), float64(0.5))
	g = base.F64_sqrt(a)
	f = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	n = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), l)), g), base.F64_div(base.F64_sub(a, base.F64_mul(f, f)), base.F64_add(g, f))), f)
	o = base.F64_add(n, n)
d:
	return o
a:
	if base.I32_wrap_i64(d)|(e-1072693248) != 0 {
		return base.F64_div(float64(0), base.F64_sub(l0, l0))
	}
	if 0 <= d {
		goto e
	}
	h = float64(3.141592653589793)
f:
	return h
e:
	h = float64(0)
	goto f
b:
	if uint32(e) < 1012924417 {
		o = float64(1.5707963267948966)
		goto d
	}
	c = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(l0, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), l0), float64(1.5707963267948966))
c:
	i = float64(1)
	b = base.F64_mul(base.F64_add(l0, i), float64(0.5))
	j = base.F64_sqrt(b)
	k = base.F64_sub(float64(1.5707963267948966), base.F64_add(j, base.F64_add(base.F64_mul(j, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), i))), float64(-6.123233995736766e-17))))
	return base.F64_add(k, k)
}
func Fn27906(m *base.Module, l0 float64) float64 {
	var h int64
	var e, n, i, b int32
	var o, f, g, p, a, j, q, c, r, s, t, d, u, v, k, w float64
	var x, y, l float64
	h = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if 1078159482 <= uint32(e) {
		goto d
	}
	if uint32(e) < 1071001155 {
		goto e
	}
	if 1072734897 < uint32(e) {
		goto a
	}
	if 0 <= h {
		goto f
	}
	i = -1
	f = float64(-1.9082149292705877e-10)
	g = base.F64_add(l0, float64(0.6931471803691238))
b:
	p = base.F64_sub(g, f)
	a = p
	b = i
	j = base.F64_sub(base.F64_sub(g, p), f)
g:
	q = base.F64_mul(a, float64(0.5))
	c = base.F64_mul(a, q)
	r = base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	s = base.F64_sub(float64(3), base.F64_mul(r, q))
	t = base.F64_mul(c, base.F64_div(base.F64_sub(r, s), base.F64_sub(float64(6), base.F64_mul(a, s))))
	if b == 0 {
		goto h
	}
	d = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(t, j)), j), c)
	switch b + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	v = base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023) << 52)
	if 57 <= uint32(b) {
		goto k
	}
	x = base.F64_reinterpret_i64(base.I64_extend_i32_u(b^1023) << 52)
	if uint32(b) <= 19 {
		goto l
	}
	y = base.F64_add(base.F64_sub(a, base.F64_add(d, x)), float64(1))
m:
	l = base.F64_mul(y, v)
c:
	return l
e:
	if uint32(e) < 1016070144 {
		l = l0
		goto c
	}
	a = l0
	b = 0
	j = float64(0)
	goto g
a:
	n = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), l0)))
	o = base.F64_convert_i32_s(n)
	i = n
	f = base.F64_mul(o, float64(1.9082149292705877e-10))
	g = base.F64_add(l0, base.F64_mul(o, float64(-0.6931471803691238)))
	goto b
d:
	if base.F64_ne(l0, l0) != 0 {
		l = l0
		goto c
	}
	if h < 0 {
		goto n
	}
	if base.F64_gt(l0, float64(709.782712893384)) == 0 {
		goto a
	}
	return base.F64_mul(l0, float64(8.98846567431158e+307))
n:
	return float64(-1)
f:
	i = 1
	f = float64(1.9082149292705877e-10)
	g = base.F64_add(l0, float64(-0.6931471803691238))
	goto b
h:
	return base.F64_sub(a, base.F64_sub(base.F64_mul(a, t), c))
j:
	if base.F64_lt(a, float64(-0.25)) != 0 {
		goto o
	}
	u = base.F64_sub(a, d)
	return base.F64_add(base.F64_add(u, u), float64(1))
i:
	return base.F64_add(base.F64_mul(base.F64_sub(a, d), float64(0.5)), float64(-0.5))
o:
	return base.F64_mul(base.F64_sub(d, base.F64_add(a, float64(0.5))), float64(-2))
k:
	k = base.F64_add(base.F64_sub(a, d), float64(1))
	if b == 1024 {
		goto p
	}
	w = base.F64_mul(k, v)
q:
	return base.F64_add(w, float64(-1))
p:
	w = base.F64_mul(base.F64_add(k, k), float64(8.98846567431158e+307))
	goto q
l:
	y = base.F64_add(base.F64_sub(float64(1), x), base.F64_sub(a, d))
	goto m
}
