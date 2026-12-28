//go:build !arm64 && !amd64

package p122

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p121"
	"math"
	"unsafe"
)

func Fn206(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, aG, c, U, l, V, aH, n, aI, aJ, W, X, aK, Y, o, aL int32
	var aM, Z, aN, aO, p, aP, aQ, aa, aR, aS, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, aT, ak, q, al, r, d, s, t, u, v, w, am, aU int32
	var an, aV, ao, x, ap, y, z, A, B, C, D, E, aq, aW, ar, aX int32
	var as, F, at, G, au, H, av, I, aw, ax, e, j, J, K, L, N int32
	var O, ay, aY, az, aZ, aA, P, aB, Q, R, aC, aD, b, a0, a1, a2 int32
	var aE, a3, a4, a5, S, g, a6, f, h, i, a7, aF, a8 int32
	var k, a9, ba, bb, bc float32
	T = 0
	aG = m.G0
	c = aG - 16
	m.G0 = c
	U = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-4) <= 4294967292 {
		goto o
	}
	n = l0 + 48
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aI == 6 {
		goto p
	}
	W = 1
	X = Fn9542(m, n, W)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if X != 0 {
		Y = X
		goto e
	}
	ad = n
	ae = W
	af = 4
q:
	ag = 9
	ah = ad
	ai = af
	aj = ae
r:
	Fn9525(m, ag, aj, 0, ai, ah)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	return
c:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = 9385936
	r = 8961845
	d = Y + 16
	s = Fn27955(m, r)
	a = m.M
	t = Fn27955(m, d)
	a = m.M
	if r == d {
		goto s
	}
	if uint32(s) < uint32(t) {
		goto t
	}
	u = t
u:
	if u == 0 {
		goto g
	}
	v = r
	w = d
	am = u
v:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[0]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[0]))))
	if an == ao {
		goto w
	}
	y = an - ao
h:
	if y == 0 {
		g = al
		goto b
	}
	z = 8471270
	A = Fn27955(m, z)
	a = m.M
	B = Fn27955(m, d)
	a = m.M
	if z == d {
		goto x
	}
	if uint32(A) < uint32(B) {
		goto y
	}
	C = B
z:
	if C == 0 {
		goto i
	}
	D = z
	E = d
	aq = C
A:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[0]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[0]))))
	if ar == as {
		goto B
	}
	G = ar - as
j:
	if G == 0 {
		g = al
		goto b
	}
	k = base.F32_convert_i32_s(ak)
	au = 0
	H = au
	av = 9365856
	I = au
	aw = 8487753
	ax = 1
C:
	e = av + 16
	j = aw
D:
	J = Fn27955(m, d)
	a = m.M
	K = Fn27955(m, j)
	a = m.M
	if d == j {
		goto E
	}
	if uint32(J) < uint32(K) {
		goto F
	}
	L = K
G:
	if L == 0 {
		goto k
	}
	N = d
	O = j
	ay = L
H:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[0]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[0]))))
	if az == aA {
		goto I
	}
	Q = az - aA
l:
	if Q == 0 {
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if aD != 0 {
		e = e + 16
		j = aD
		goto D
	}
	if ax == 0 {
		S = H
		goto m
	}
	b = 9385952
K:
	ba = *(*float32)(unsafe.Add(a, uint32(b+8)))
	if base.F32_eq(k, ba) != 0 {
		goto L
	}
M:
	bb = *(*float32)(unsafe.Add(a, uint32(b+24)))
	if base.F32_eq(k, bb) != 0 {
		goto N
	}
O:
	bc = *(*float32)(unsafe.Add(a, uint32(b+40)))
	if base.F32_eq(k, bc) != 0 {
		goto P
	}
Q:
	aE = b + 48
	a3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if a3 != 0 {
		b = aE
		goto K
	}
	f = 0
d:
	if f != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
o:
	V = 1
	Fn9524(m, V, 3)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		ag = V
		ah = T
		ai = 0
		aj = T
		goto r
	}
a:
	return
e:
	if l == 1 {
		goto c
	}
	o = l0 - -64
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aL == 4 {
		goto S
	}
	Z = 2
	aN = Fn9548(m, o, c+12, Z)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		ab = o
		ac = Z
		goto T
	}
U:
	if l != 3 {
		goto c
	}
	p = l0 + 80
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aP == 4 {
		goto V
	}
	aa = 3
	aR = Fn9548(m, p, c+8, aa)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto c
	}
	ab = p
	ac = aa
T:
	ad = ab
	ae = ac
	af = 0
	goto q
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = aJ
	goto e
S:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	goto U
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	goto c
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f = a6
	goto d
s:
	y = 0
	goto h
g:
	y = s - t
	goto h
t:
	u = s
	goto u
w:
	x = 1
	ap = am - x
	if ap != 0 {
		v = v + x
		w = w + x
		am = ap
		goto v
	}
	goto g
x:
	G = 0
	goto j
i:
	G = A - B
	goto j
y:
	C = A
	goto z
B:
	F = 1
	at = aq - F
	if at != 0 {
		D = D + F
		E = E + F
		aq = at
		goto A
	}
	goto i
m:
	if S != 0 {
		g = S
		goto b
	}
	f = 0
	goto d
n:
	g = e - 16
	goto b
E:
	Q = 0
	goto l
k:
	Q = J - K
	goto l
F:
	L = J
	goto G
I:
	P = 1
	aB = ay - P
	if aB != 0 {
		N = N + P
		O = O + P
		ay = aB
		goto H
	}
	goto k
J:
	if base.B2i32(ak == -1)&(I^1) != 0 {
		goto n
	}
	a9 = *(*float32)(unsafe.Add(a, uint32(e-8)))
	if base.F32_eq(a9, k) != 0 {
		goto n
	}
	if I&1 != 0 {
		goto W
	}
	R = e - 16
X:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC != 0 {
		H = R
		av = e
		I = 1
		aw = aC
		ax = 0
		goto C
	}
	S = R
	goto m
W:
	R = H
	goto X
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+16)+12))
	f = a5
	goto d
Z:
	a4 = *(*int32)(unsafe.Add(a, uint32(b+32)+12))
	f = a4
	goto d
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if a0 == q {
		g = b
		goto b
	}
	goto M
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if a1 == q {
		goto Y
	}
	goto O
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if a2 == q {
		goto Z
	}
	goto Q
R:
	h = Fn27955(m, f)
	a = m.M
	i = Fn9485(m, h&-8+24)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	aF = i + 16
	if h != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(h+aF))) = uint8(a8)
	goto f
aa:
	base.MemoryCopy(m, aF, f, h)
	goto ab
}
func Fn239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, C, D, j, e, aC, E, aD, t, u, F, G, H, k, I, l int32
	var J, aE, K, L, N, O, aF, aG, P, aH, aI, aJ, aK, aL, Q, h int32
	var R, S, T, n, f, aM, U, aN, v, w, V, W, X, o, Y, p int32
	var Z, aO, aa, ab, ac, aP, ad, aQ, aR, ae, aS, aT, aU, af, i, ag int32
	var ah, ai, q, g, aV, aj, aW, x, y, ak, al, am, r, an, s, ao int32
	var aX, ap, aq, ar, aY, as, aZ, a0, at, a1, a2, a3, au, z, c, a4 int32
	var A, a5, a6, a7, av, a8, a9, ba, bb, B, bc, aw, ax, ay, az, aA int32
	var aB, b int32
	d = Fn11250(m, l1, 8450371, 5)
	a = m.M
	if d == 0 {
		goto j
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if C == 8 {
		goto k
	}
	Q = C
l:
	if Q&255 == 1 {
		goto f
	}
	return 0
j:
	return 0
a:
	return b
f:
	h = Fn11250(m, l1, 8884055, 3)
	a = m.M
	if h == 0 {
		goto m
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if R == 8 {
		goto n
	}
	af = R
o:
	if af&255 == 1 {
		goto g
	}
	return 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != e {
		goto p
	}
	K = D
q:
	L = K - 8
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		b = 0
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != 0 {
		goto r
	}
	P = N
s:
	aH = Fn322(m, P)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	goto f
t:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	Q = aL
	goto l
p:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aC&1 != 0 {
		goto u
	}
	H = j
v:
	k = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(k == e)
	if k == e {
		l = I
		goto c
	}
	if k != 0 {
		H = k
		goto v
	}
	l = I
c:
	J = l
w:
	if J == 0 {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	K = aE
	goto q
u:
	E = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if E == 0 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)+288))
	t = aD
	u = E - 1
y:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = base.B2i32(F == e)
	if F == e {
		l = G
		goto c
	}
	if u != 0 {
		t = t + 4
		u = u - 1
		goto y
	}
	l = G
	goto c
x:
	J = 0
	goto w
r:
	Fn320(m, O)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		aG = *(*int32)(unsafe.Add(a, uint32(L)))
		P = aG
		goto s
	}
b:
	return 0
m:
	return 0
g:
	i = Fn11250(m, l1, 8462463, 7)
	a = m.M
	if i == 0 {
		goto z
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ag == 8 {
		goto A
	}
	au = ag
B:
	if au&255 == 1 {
		goto h
	}
	return 0
n:
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	n = *(*int32)(unsafe.Add(a, uint32(T)+16))
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if n != f {
		goto C
	}
	aa = T
D:
	ab = aa - 8
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 0 {
		b = S
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aP == 0 {
		b = S
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ad != 0 {
		goto E
	}
	ae = ac
F:
	aS = Fn322(m, ae)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aS
	goto g
G:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	af = aU
	goto o
C:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aM&1 != 0 {
		goto H
	}
	X = n
I:
	o = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(o == f)
	if o == f {
		p = Y
		goto d
	}
	if o != 0 {
		X = o
		goto I
	}
	p = Y
d:
	Z = p
J:
	if Z == 0 {
		goto G
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = aO
	goto D
H:
	U = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if U == 0 {
		goto K
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+288))
	v = aN
	w = U - 1
L:
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	W = base.B2i32(V == f)
	if V == f {
		p = W
		goto d
	}
	if w != 0 {
		v = v + 4
		w = w - 1
		goto L
	}
	p = W
	goto d
K:
	Z = 0
	goto J
E:
	Fn320(m, ad)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	ae = aR
	goto F
z:
	return 0
h:
	z = Fn11250(m, l1, 8715184, 8)
	a = m.M
	if z == 0 {
		goto M
	}
	c = 0
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if a4 != 8 {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a5 != a6 {
		b = c
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(A-8))))
	if a7 != 1 {
		b = c
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if av != 0 {
		goto N
	}
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(A-16)))
	ba = Fn325(m, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ba
	B = Fn11250(m, l1, 8552038, 11)
	a = m.M
	if B == 0 {
		b = c
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if bc != 4 {
		b = c
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if aw < 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw
	ax = Fn11250(m, l1, 8792796, 18)
	a = m.M
	if ax == 0 {
		b = c
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if ay&254 != 2 {
		b = c
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(base.B2i32(ay == 3))
	az = Fn11250(m, l1, 8792840, 16)
	a = m.M
	if az == 0 {
		b = c
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if aA&254 != 2 {
		b = c
		goto a
	}
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(base.B2i32(aA == 3))
	b = aB
	goto a
A:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if q != g {
		goto O
	}
	ap = ai
P:
	aq = ap - 8
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == 0 {
		b = ah
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aY == 0 {
		b = ah
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if as != 0 {
		goto Q
	}
	at = ar
R:
	a1 = Fn322(m, at)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a1
	goto h
S:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	au = a3
	goto B
O:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aV&1 != 0 {
		goto T
	}
	am = q
U:
	r = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = base.B2i32(r == g)
	if r == g {
		s = an
		goto e
	}
	if r != 0 {
		am = r
		goto U
	}
	s = an
e:
	ao = s
V:
	if ao == 0 {
		goto S
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = aX
	goto P
T:
	aj = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if aj == 0 {
		goto W
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)+288))
	x = aW
	y = aj - 1
X:
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	al = base.B2i32(ak == g)
	if ak == g {
		s = al
		goto e
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto X
	}
	s = al
	goto e
W:
	ao = 0
	goto V
Q:
	Fn320(m, as)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	at = a0
	goto R
M:
	return 0
N:
	Fn324(m, av)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto i
	goto i
}
func Fn867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, b, w, x, af, e, y, n, g, i, ag, z, ah, o, p int32
	var A, B, C, j, D, k, E, ai, aj, F, G, H, ak, I, al, am int32
	var an, ao, J, K, ap, L, N, aq, ar, as, O, c, at, au, f, P int32
	var q, Q, R, av, S, aw, ax, l, T, r, ay, az, U, aA, aB, V int32
	var aC, aD, aE, aF, aG, W, aH, X, aI, aJ, aK, Y, Z, aa, ab, ac int32
	var aL, ad, ae, aM, aN, s, t, u, v, aO int32
	h = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-3) <= 4294967293 {
		goto k
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
		goto l
	}
	F = y
m:
	G = F & 255
	if G != 6 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
o:
	f = 0
c:
	P = 1
	if w == P {
		l = P
		goto d
	}
	q = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q != 4 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	l = 0
d:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	if f != 0 {
		goto q
	}
	if r == 0 {
		goto r
	}
	V = r + 16
	aC = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aD = Fn905(m, d+-20, V, V+aC, 0, d+-4, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD == 0 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	W = aG
t:
	if 0 <= W {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2147483647
	Fn9533(m, 1, 8958312, d+-48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
i:
	if f != 0 {
		goto e
	}
	Fn890(m, d+-20)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
e:
	m.G0 = b - -64
	return
f:
	Fn9525(m, v, t, 0, u, s)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto e
k:
	x = 1
	Fn9524(m, x, 2)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		s = h
		t = h
		u = 0
		v = x
		goto f
	}
b:
	return
l:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	if g == 0 {
		f = n
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if i == g {
		f = n
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ag&1 != 0 {
		goto u
	}
	C = i
v:
	j = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(j == g)
	if j == g {
		k = D
		goto g
	}
	if j != 0 {
		C = j
		goto v
	}
	k = D
g:
	E = k
w:
	if E != 0 {
		goto x
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	F = aj
	goto m
u:
	z = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if z == 0 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)+288))
	o = ah
	p = z - 1
z:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = base.B2i32(A == g)
	if A == g {
		k = B
		goto g
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto z
	}
	k = B
	goto g
y:
	E = 0
	goto w
x:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	f = ai
	goto c
n:
	if G == 4 {
		goto A
	}
	I = 1
	al = Fn9555(m, e, d+-8, d+-12, I)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al != 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if J == 10 {
		goto B
	}
	L = e
	N = J
C:
	switch N&255 - 2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	case 8, 9, 13, 15:
		goto L
	case 10:
		goto M
	case 11:
		goto N
	case 12:
		goto O
	case 14:
		goto P
	case 16:
		goto Q
	case 17:
		goto R
	default:
		O = 8710061
	}
S:
	c = O
a:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	Fn9532(m, 1, 8681259, d+-32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	s = e
	t = 1
	u = 0
	v = I
	goto f
A:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	f = H
	goto c
Q:
	O = 8704188
	goto S
E:
	c = 8779819
	goto a
D:
	c = 8799752
	goto a
L:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c = 8493834
	goto a
P:
	c = 8894789
	goto a
O:
	c = 8890053
	goto a
I:
	c = 8414624
	goto a
N:
	c = 8837936
	goto a
M:
	c = 8838188
	goto a
K:
	c = 8868385
	goto a
H:
	c = 8757634
	goto a
G:
	c = 8493975
	goto a
F:
	c = 8459706
	goto a
J:
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	c = as + 16
	goto a
B:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	L = K + 8
	N = ap
	goto C
T:
	S = 2
	aw = Fn9548(m, q, d+-16, S)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw == 0 {
		s = q
		t = S
		u = R
		v = 9
		goto f
	}
	l = 0
	goto d
p:
	R = 1
	if Q != R {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	l = 1
	goto d
U:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(aK-8)))
	if l != 0 {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = X
	ae = aL
W:
	aM = Fn876(m, Y, ae, ad, 1)
	a = m.M
	if f == 0 {
		goto X
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM
	goto e
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 <= X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 2, 8958312, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	goto i
q:
	az = *(*int32)(unsafe.Add(a, uint32(f-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	U = *(*int32)(unsafe.Add(a, uint32(f-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	W = U
	goto t
r:
	aA = Fn887(m, ay)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	goto h
s:
	Fn9533(m, 1, 8922241, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto i
V:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if uint32(ab) < uint32(Z) {
		goto Y
	}
	ac = ab
Z:
	ad = ac
	ae = aa
	goto W
Y:
	ac = Z
	goto Z
X:
	Fn890(m, d+-20)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto j
	goto j
}
func Fn1634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, U, V, W, c, X, e, r, Y, Z, d, s, t, aa, ab, u int32
	var ac, ad, ae, i, af, ag, v, j, w, ah, f, x, ai, y, z, A int32
	var aj, ak, al, k, am, B, C, an, ao, ap, l, aq, D, E, n, F int32
	var G, g, ar, H, I, as, h, J, at, K, L, N, au, av, aw, o int32
	var ax, O, P, ay, az, aA, p, aB, Q, R, S, T, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, q int32
	var aK int64
	b = l0 - 40
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W == 0 {
		goto l
	}
b:
	c = 25637248
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[5])) = X
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = Z
	s = r
m:
	t = d + 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aa == 0 {
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if ab == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	if u == ac {
		goto n
	}
	i = u
o:
	aK = *(*int64)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(i))) = aK
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = ag + 16
d:
	v = s - 1
	if v != 0 {
		d = d + (Y<<1&8 ^ 24)
		s = v
		goto m
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if w == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	f = ah
	x = w * 24
p:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if ai == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z != 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if B == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	if C == an {
		goto s
	}
	l = C
t:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = aq + 16
f:
	D = 24
	E = x - D
	if E != 0 {
		f = f + D
		x = E
		goto p
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if F == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+16))
	g = G
u:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ar == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if I == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)+16))
	h = as
	J = I * 24
v:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if at == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if L != 0 {
		goto w
	}
x:
	O = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if O == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	if P == ay {
		goto y
	}
	p = P
z:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = aB + 16
i:
	Q = 24
	R = J - Q
	if R != 0 {
		h = h + Q
		J = R
		goto v
	}
h:
	S = g + 24
	if S != G+F*24 {
		g = S
		goto u
	}
g:
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aC - T) >> 4
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aD != 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if aF != 0 {
		goto j
	}
	q = 0
k:
	return q
l:
	aI = Fn11538(m, l0, l1, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	q = aI
	goto k
n:
	Fn11217(m, c)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		ae = *(*int32)(unsafe.Add(a, _consts[5]))
		i = ae
		goto o
	}
a:
	return 0
q:
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	if A == aj {
		goto A
	}
	k = A
B:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = am + 16
	goto r
A:
	Fn11217(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	k = al
	goto B
s:
	Fn11217(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	l = ap
	goto t
w:
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	if N == au {
		goto C
	}
	o = N
D:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = ax + 16
	goto x
C:
	Fn11217(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	o = aw
	goto D
y:
	Fn11217(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	p = aA
	goto z
j:
	aG = Fn11536(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	q = aG
	goto k
}
func Fn1782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var n, g, t, h, o, u, p, v, q, w, r, i, x, y, z, j int32
	var k, A, B, C, b, U, V, D, c, W, s, E, F, G, H, I int32
	var d, l, J, K, X, L, Y, Z, N, O, P, Q, R, f, S, e int32
	var T int32
	n = 128
	if l3 != 0 {
		f = n
		goto b
	}
	switch l2 - 5 {
	case 0, 8:
		goto f
	default:
		f = n
	case 12:
		goto g
	case 13, 14:
		goto h
	case 15, 43:
		goto i
	}
b:
	if l2 == 52 {
		goto j
	}
	if uint32(l6) <= uint32(l5) {
		goto k
	}
	S = l6 - l5
	if uint32(S) < uint32(f) {
		goto l
	}
	e = f
m:
	if e != 0 {
		goto n
	}
o:
	if 127 < uint32(e) {
		goto d
	}
	T = 128 - e
	if T == 0 {
		goto d
	}
	base.MemoryFill(m, l1+e, int32(0), T)
d:
	return
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	if 127 <= uint32(Q-1) {
		goto p
	}
	R = Q
q:
	f = R
	goto b
h:
	if uint32(l6) <= uint32(l5) {
		f = n
		goto b
	}
	H = l5 + base.B2i32(l2 == 18)
	if uint32(H) < uint32(l6) {
		goto r
	}
	O = l1
s:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+127)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(P)
	return
g:
	if uint32(l5) <= uint32(l6) {
		goto t
	}
	t = 0
u:
	if t == 0 {
		goto v
	}
	h = l4 + l5
	o = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l7)+28))
	if u&2048 != 0 {
		goto w
	}
	p = o
x:
	v = l6 - l5
	if uint32(p-1) < uint32(v) {
		goto y
	}
	q = v
z:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+218)))
	if uint32(q) < uint32(w) {
		goto A
	}
	r = w
B:
	i = h + r
	x = u << 20 >> 31 & o
	if x == 0 {
		goto c
	}
	if r == 0 {
		goto c
	}
	y = 1
	z = i - y
	j = h
	k = x - y
C:
	A = i - j
	B = Fn27941(m, j, 10, A)
	a = m.M
	if B == 0 {
		goto D
	}
	b = B
E:
	if uint32(z) <= uint32(b) {
		c = b
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if U != 13 {
		c = b
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if V == 10 {
		goto F
	}
	D = b
G:
	c = D
e:
	if uint32(c) < uint32(z) {
		goto H
	}
	s = c
I:
	if k != 0 {
		goto J
	}
K:
	if k == 0 {
		G = s
		goto L
	}
c:
	G = i
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = G - h
	return
i:
	if uint32(l5) < uint32(l6) {
		goto M
	}
	g = l6
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l6 - g
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l4 + g
	return
M:
	g = l5
	goto N
t:
	t = l4
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	return
w:
	p = o * 80
	goto x
y:
	q = p
	goto z
A:
	r = q
	goto B
D:
	C = Fn27941(m, j, 13, A)
	a = m.M
	if C == 0 {
		goto c
	}
	b = C
	goto E
F:
	D = b + 1
	goto G
H:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	s = c + base.B2i32(W == 10)
	goto I
J:
	E = 1
	F = s + E
	if uint32(F) < uint32(i) {
		j = F
		k = k - E
		goto C
	}
	goto K
r:
	I = l4 + l6
	d = l4 + H + 2
	l = 0
O:
	J = l1 + l
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d-2))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	if K != 0 {
		goto a
	}
	if base.B2i32(l2 != 18) == 0 {
		goto P
	}
	L = d - 1
	if uint32(I) <= uint32(L) {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if Y == 0 {
		goto a
	}
Q:
	Z = 32
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(Z)
a:
	N = l + 1
	if uint32(d) < uint32(I) {
		goto R
	}
S:
	O = l1 + N
	goto s
P:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d-3))))
	if X != 0 {
		goto Q
	}
	goto a
R:
	if uint32(l) < 126 {
		d = d + 2
		l = N
		goto O
	}
	goto S
p:
	R = 128
	goto q
j:
	base.MemoryFill(m, l1+8, int32(0), int32(120))
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(l5)
	return
k:
	base.MemoryFill(m, l1, int32(0), int32(128))
	return
l:
	e = S
	goto m
n:
	base.MemoryCopy(m, l1, l4+l5, e)
	goto o
}
func Fn1900(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, F, b, l, n, G, H, I, J, K, L, f, N, o, O, P int32
	var p, Q, R, e, S, T, U, V, q, r, s, W, X, Y, Z, aa int32
	var ab, h, i, ac, ad, j, ae, t, af, ag, c, ah, u, v, w, ai int32
	var aj, x, ak, al, y, am, z, an, ao, A, ap, aq, ar, as, B, at int32
	var k, C, au, av, g, aw, ax, D, ay, E, az int32
	_, _, _, _, _, _, _ = Y, aa, ag, ak, an, aq, av
	d = 0
	F = m.G0
	b = F - 4192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 128
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 == 8 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 4176
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 4180
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 4172
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 4184
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 4188
	I = Fn9560(m, n, 8712405, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto b
	}
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	f = *(*int32)(unsafe.Add(a, uint32(L-8)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if N != 0 {
		goto g
	}
	h = b + 60
	if h != 0 {
		goto h
	}
i:
	i = Fn9045(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if i == 0 {
		c = d
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad == 0 {
		c = d
		goto c
	}
	j = Fn9047(m, i, 9217511, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if j == -1 {
		c = d
		goto c
	}
	t = Fn27877(m, j, 8993328)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if t != 0 {
		c = t
		goto c
	}
	ag = Fn12021(m, j)
	a = m.M
	c = 0
c:
	if c == 0 {
		goto j
	}
	if l2 == 8 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if u == -1 {
		goto l
	}
	w = u
m:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	Fn1990(m, f, c, w, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
n:
	x = 0
	ak = Fn27908(m, c, x, x)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	y = Fn27905(m, b - -64, 1, 4096, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if y != 0 {
		goto o
	}
p:
	aq = Fn27885(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = 16
	at = m.G0
	k = at - B
	m.G0 = k
	C = Fn27732(m, as+B, k+12, 25709156, 25709160, 1)
	a = m.M
	if C == -1 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, _consts[13]))
	av = Fn27728(m, C, au)
	a = m.M
r:
	m.G0 = k + 16
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aw&64 != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	D = ax - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto d
	}
	Fn9438(m, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 4192
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4172
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 4184
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 4188
	G = Fn9560(m, n, 9287430, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != -1 {
		goto f
	}
	goto b
a:
	return
j:
	E = 0
	Fn8924(m, E, 2, 8831119, E)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if o != 0 {
		goto s
	}
t:
	p = 0
	Fn8924(m, p, 2, 8823450, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	e = Fn27895(m, R, 8989422)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if e == 0 {
		goto v
	}
	if l2 == 8 {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if q == -1 {
		goto x
	}
	s = q
y:
	W = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	Fn1990(m, f, e, s, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
z:
	Y = Fn27888(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn27885(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
s:
	O = Fn8907(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto u
	}
	goto t
v:
	T = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	Fn8924(m, 0, 2, 8752174, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	Fn1985(m, f, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto z
x:
	r = 128
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = r
	s = r
	goto y
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto i
k:
	Fn1985(m, f, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto n
l:
	v = 128
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = v
	w = v
	goto m
o:
	z = y
A:
	an = Fn8985(m, b - -64, z)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = Fn27905(m, b - -64, 1, 4096, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if A != 0 {
		z = A
		goto A
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[14])) = 44
	goto r
}
func Fn1912(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, t, I, d, J, e, c, K, L, f, N, u, O, j, k int32
	var v, w, x, g, y, h, z, P, l, Q, R, S, n, T, U, V int32
	var W, A, X, o, Y, Z, aa, ab, B, ac, p, ad, ae, af, ag, C int32
	var ah, q, ai, aj, ak, al, D, am, r, an, ao, ap, aq, E, ar, F int32
	var as, at, au, av, aw, ax, ay, s, az, G, aA, i, aB, aC, aD int32
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-7) <= 4294967293 {
		goto k
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 8 {
		goto l
	}
	l = c
m:
	if l == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, R+16, 0, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
k:
	Fn9524(m, 5, 6)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		goto b
	}
a:
	return
c:
	n = l0 - -64
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T == 4 {
		goto o
	}
	V = Fn9548(m, n, b+76, 2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto f
	}
	A = 0
	Fn9525(m, 9, 2, A, A, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
l:
	if c == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if f == c {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if N&1 != 0 {
		goto p
	}
	x = f
q:
	g = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(g == c)
	if g == c {
		h = y
		goto d
	}
	if g != 0 {
		x = g
		goto q
	}
	h = y
d:
	z = h
r:
	if z != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	l = P
	goto m
p:
	u = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if u == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+288))
	j = O
	k = u - 1
t:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	w = base.B2i32(v == c)
	if v == c {
		h = w
		goto d
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto t
	}
	h = w
	goto d
s:
	z = 0
	goto r
n:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
f:
	o = l0 + 80
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Y == 4 {
		goto u
	}
	aa = Fn9548(m, o, b+72, 3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto g
	}
	B = 0
	Fn9525(m, 9, 3, B, B, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
o:
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto f
g:
	p = l0 + 96
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ad == 4 {
		goto v
	}
	af = Fn9548(m, p, b+68, 4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto h
	}
	C = 0
	Fn9525(m, 9, 4, C, C, p)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
u:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	goto g
h:
	q = l0 + 112
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ai == 4 {
		goto w
	}
	ak = Fn9548(m, q, b - -64, 5)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto i
	}
	D = 0
	Fn9525(m, 9, 5, D, D, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
v:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	goto h
i:
	if t == 5 {
		goto e
	}
	r = l0 + 128
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if an == 4 {
		goto x
	}
	ap = Fn9548(m, r, b+60, 6)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto e
	}
	E = 0
	Fn9525(m, 9, 6, E, E, r)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	goto i
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if 256 <= uint32(F) {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 256 <= uint32(at) {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 256 <= uint32(av) {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 128 <= uint32(ax) {
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s < 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(az-8)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aA <= s {
		goto j
	}
	i = G + s<<2
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = F
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+1040)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(i)+2064)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15]))) = aD
	goto b
x:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 255
	Fn9533(m, 3, 9236711, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 255
	Fn9533(m, 4, 9236711, b+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 255
	Fn9533(m, 5, 9236711, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 127
	Fn9533(m, 6, 9236711, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, d, aP, V, aQ, o, aR, p, c, aS, aT, q, aU, W, aV, y int32
	var z, X, Y, Z, r, aa, s, ab, aW, A, aX, B, aY, aZ, a0, a1 int32
	var ac, a2, a3, a4, C, a5, ad, a6, a7, ae, a8, a9, f, D, ba, b int32
	var af, bb, ag, bc, E, ah, t, u, g, bd, be, F, v, bf, bg, bh int32
	var bi, h, ai, aj, ak, al, am, G, i, an, ao, H, j, ap, aq, I int32
	var k, ar, bj, l, J, K, bk, as, L, n, at, N, O, bl, au, e int32
	var P, Q, w, R, bm, bn, av, bo, aw, bp, ax, bq, ay, az, aA, aB int32
	var aC, aD, S, aE, aF, T, aG, aH, aI, br, aJ, U, aK, aL, x, aM int32
	var aN int32
	aO = m.G0
	d = aO - 16
	m.G0 = d
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aP != 3 {
		goto h
	}
	p = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aS == 8 {
		goto i
	}
	A = c
j:
	if A != 0 {
		goto k
	}
	Fn9525(m, 9, 1, 0, 18, p)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
h:
	V = 3
	Fn9524(m, V, V)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	o = 0
	Fn9525(m, 1, o, o, o, o)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		goto b
	}
a:
	return
f:
	C = l0 + 80
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a5 == 4 {
		goto l
	}
	a6 = Fn9548(m, C, d+12, 3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = a9
n:
	D = 0
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	b = *(*int32)(unsafe.Add(a, uint32(ba-8)))
	if b == D {
		x = D
		goto c
	}
	if uint32(f-256) < 4294966785 {
		x = D
		goto c
	}
	if f == 0 {
		aM = 1
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af <= 0 {
		x = 1
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if bb != 0 {
		goto p
	}
	ag = 1343
q:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = bc
	ah = af
	t = 0
r:
	if 0 < E {
		goto s
	}
	aJ = E
	U = ah
t:
	aK = 1
	aL = t + aK
	if aL < U {
		E = aJ
		ah = U
		t = aL
		goto r
	}
	x = aK
c:
	aM = x
o:
	if aM == 1 {
		goto u
	}
	aN = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN
	goto b
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Fn9525(m, 3, 1, a3+16, 0, p)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
d:
	B = l0 - -64
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aY == 4 {
		goto w
	}
	a0 = Fn9548(m, B, d+8, 2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto f
	}
	ac = 0
	Fn9525(m, 9, 2, ac, ac, B)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
i:
	if c == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if q == c {
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aU&1 != 0 {
		goto x
	}
	Z = q
y:
	r = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aa = base.B2i32(r == c)
	if r == c {
		s = aa
		goto e
	}
	if r != 0 {
		Z = r
		goto y
	}
	s = aa
e:
	ab = s
z:
	if ab != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, _consts[11]))
	A = aW
	goto j
x:
	W = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if W == 0 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)+288))
	y = aV
	z = W - 1
B:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = base.B2i32(X == c)
	if X == c {
		s = Y
		goto e
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto B
	}
	s = Y
	goto e
A:
	ab = 0
	goto z
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ
	goto f
l:
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	f = ad
	goto n
m:
	ae = 0
	Fn9525(m, 9, 3, ae, ae, C)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
p:
	ag = 1342
	goto q
s:
	u = 0
C:
	g = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, b, u, t)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if be != 0 {
		goto D
	}
	v = g << 2
	bf = *(*int32)(unsafe.Add(a, uint32(b+6200+v)))
	bg = *(*int32)(unsafe.Add(a, uint32(v+(b+2064))))
	bh = *(*int32)(unsafe.Add(a, uint32(v+(b+1040))))
	bi = *(*int32)(unsafe.Add(a, uint32(v+(b+16))))
	h = bf
	ai = bg
	aj = bh
	ak = bi
E:
	al = ak + f
	am = 0
	if am < al {
		goto F
	}
	G = am
G:
	if 255 <= G {
		goto H
	}
	i = G
I:
	an = f + aj
	ao = 0
	if ao < an {
		goto J
	}
	H = ao
K:
	if 255 <= H {
		goto L
	}
	j = H
M:
	ap = f + ai
	aq = 0
	if aq < ap {
		goto N
	}
	I = aq
O:
	if 255 <= I {
		goto P
	}
	k = I
Q:
	ar = 0
	bj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if bj == ar {
		goto R
	}
	N = j<<8 + i<<16 + k + h<<24
S:
	if N == -1 {
		goto T
	}
	aG = N
U:
	Fn2115(m, b, u, t, aG)
	a = m.M
	aH = u + 1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aH < aI {
		u = aH
		goto C
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = aI
	U = br
	goto t
D:
	F = 255
	h = int32(uint32(g)>>24) & 127
	ai = g & F
	aj = int32(uint32(g)>>8) & F
	ak = int32(uint32(g)>>16) & F
	goto E
F:
	G = al
	goto G
H:
	i = 255
	goto I
J:
	H = an
	goto K
L:
	j = 255
	goto M
N:
	I = ap
	goto O
P:
	k = 255
	goto Q
R:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < l {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 1
	L = l
X:
	n = b + L<<2
	*(*int32)(unsafe.Add(a, uint32(n+1040))) = j
	*(*int32)(unsafe.Add(a, uint32(n+16))) = i
	*(*int32)(unsafe.Add(a, uint32(n+2064))) = k
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15]))) = h
	*(*int32)(unsafe.Add(a, uint32(n+3088))) = 0
	at = L
Y:
	N = at
	goto S
V:
	J = b + 3088
	K = ar
Z:
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if bk != 0 {
		goto aa
	}
	as = K + 1
	if l != as {
		J = J + 4
		K = as
		goto Z
	}
	if l == 256 {
		at = -1
		goto Y
	}
	goto W
aa:
	L = K
	goto X
T:
	O = 0
	bl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if bl == O {
		goto ab
	}
	T = j<<8 + i<<16 + k + h<<24
g:
	aG = T
	goto U
ac:
	e = b + 6200
	P = 1
	Q = -1
	w = O
	R = O
ad:
	bm = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if bm == 0 {
		goto ae
	}
	aD = P
	S = Q
	aE = w
af:
	aF = R + 1
	if au != aF {
		e = e + 4
		P = aD
		Q = S
		w = aE
		R = aF
		goto ad
	}
	T = S
	goto g
ab:
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < au {
		goto ac
	}
	T = -1
	goto g
ae:
	bn = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	av = bn - j
	bo = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	aw = bo - i
	bp = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	ax = bp - k
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = bq - h
	az = av*av + aw*aw + ax*ax + ay*ay
	aA = P | base.B2i32(az < w)
	if aA != 0 {
		goto ag
	}
	aB = w
ah:
	if aA != 0 {
		goto ai
	}
	aC = Q
aj:
	aD = 0
	S = aC
	aE = aB
	goto af
ag:
	aB = az
	goto ah
ai:
	aC = R
	goto aj
u:
	aN = 3
	goto v
}
func Fn1999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, X, b, Y, Z, H, j, k, l, f, x, g, y, c int32
	var e, aa, ab, ac, ad, ae, af int64
	var I, J, ag, K, ah, L, ai, aj, ak, al, am, N, an, O, ao, ap float64
	var aq, ar, as, P, at, Q, au, av, aw, ax, ay, R, az, S, aA, aB float64
	var aC, aD, n, o, p, q, z, A, T, h, r, s, t, u, B, C float64
	var U, i, D, E, V, v, F, G, W, w float64
	d = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = base.F64_convert_i32_s(Y)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = I
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = base.F64_convert_i32_s(Z)
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = J
	H = b + 16
	ag = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	K = *(*float64)(unsafe.Add(a, uint32(b)))
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ai = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(ag, base.F64_add(base.F64_mul(K, ah), base.F64_mul(L, ai)))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	ak = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(H)+8)) = base.F64_add(aj, base.F64_add(base.F64_mul(K, ak), base.F64_mul(L, al)))
	j = b + 32
	aa = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	am = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(am, base.F64_add(base.F64_mul(N, an), base.F64_mul(O, ao)))
	ap = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	aq = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = base.F64_add(ap, base.F64_add(base.F64_mul(N, aq), base.F64_mul(O, ar)))
	k = b + 48
	ac = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	as = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*float64)(unsafe.Add(a, uint32(b)+8))
	au = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(as, base.F64_add(base.F64_mul(P, at), base.F64_mul(Q, au)))
	av = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	aw = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = base.F64_add(av, base.F64_add(base.F64_mul(P, aw), base.F64_mul(Q, ax)))
	l = b - -64
	ae = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ay = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	R = *(*float64)(unsafe.Add(a, uint32(b)))
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*float64)(unsafe.Add(a, uint32(b)+8))
	aA = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(ay, base.F64_add(base.F64_mul(R, az), base.F64_mul(S, aA)))
	aB = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = base.F64_add(aB, base.F64_add(base.F64_mul(R, aC), base.F64_mul(S, aD)))
	n = *(*float64)(unsafe.Add(a, uint32(b)+64))
	o = *(*float64)(unsafe.Add(a, uint32(b)+48))
	p = *(*float64)(unsafe.Add(a, uint32(b)+32))
	q = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_lt(p, q) != 0 {
		z = p
	} else {
		z = q
	}
	if base.F64_lt(o, z) != 0 {
		A = o
	} else {
		A = z
	}
	if base.F64_lt(n, A) != 0 {
		T = n
	} else {
		T = A
	}
	h = base.F64_floor(T)
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		c = d
	} else {
		r = *(*float64)(unsafe.Add(a, uint32(b)+72))
		s = *(*float64)(unsafe.Add(a, uint32(b)+56))
		t = *(*float64)(unsafe.Add(a, uint32(b)+40))
		u = *(*float64)(unsafe.Add(a, uint32(b)+24))
		if base.F64_lt(t, u) != 0 {
			B = t
		} else {
			B = u
		}
		if base.F64_gt(B, s) != 0 {
			C = s
		} else {
			C = B
		}
		if base.F64_gt(C, r) != 0 {
			U = r
		} else {
			U = C
		}
		i = base.F64_floor(U)
		if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
			c = d
		} else {
			if base.F64_gt(p, q) != 0 {
				D = p
			} else {
				D = q
			}
			if base.F64_gt(o, D) != 0 {
				E = o
			} else {
				E = D
			}
			if base.F64_lt(E, n) != 0 {
				V = n
			} else {
				V = E
			}
			v = base.F64_sub(base.F64_ceil(V), h)
			if 18437736874454810623 < uint64(base.I64_reinterpret_f64(v)<<1) {
				c = d
			} else {
				if base.F64_gt(t, u) != 0 {
					F = t
				} else {
					F = u
				}
				if base.F64_lt(F, s) != 0 {
					G = s
				} else {
					G = F
				}
				if base.F64_lt(G, r) != 0 {
					W = r
				} else {
					W = G
				}
				w = base.F64_sub(base.F64_ceil(W), i)
				if 18437736874454810623 < uint64(base.I64_reinterpret_f64(w)<<1) {
					c = d
				} else {
					if base.F64_lt(h, float64(-2.147483648e+09)) != 0 {
						c = d
					} else {
						if base.F64_gt(h, float64(2.147483647e+09)) != 0 {
							c = d
						} else {
							if base.F64_lt(i, float64(-2.147483648e+09)) != 0 {
								c = d
							} else {
								if base.F64_gt(i, float64(2.147483647e+09)) != 0 {
									c = d
								} else {
									if base.F64_lt(v, float64(0)) != 0 {
										c = d
									} else {
										if base.F64_gt(v, float64(2.147483647e+09)) != 0 {
											c = d
										} else {
											if base.F64_lt(w, float64(0)) != 0 {
												c = d
											} else {
												if base.F64_gt(w, float64(2.147483647e+09)) != 0 {
													c = d
												} else {
													f = base.I32_trunc_sat_f64_s(h)
													x = base.I32_trunc_sat_f64_s(v)
													if base.B2i32(f < 0)&base.B2i32(f+2147483647 < x) != 0 {
														c = d
													} else {
														if base.B2i32(f^2147483647 < x)&base.B2i32(0 < f) != 0 {
															c = d
														} else {
															g = base.I32_trunc_sat_f64_s(i)
															y = base.I32_trunc_sat_f64_s(w)
															if base.B2i32(g < 0)&base.B2i32(g+2147483647 < y) != 0 {
																c = d
															} else {
																if base.B2i32(g^2147483647 < y)&base.B2i32(0 < g) != 0 {
																	c = d
																} else {
																	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = y
																	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = x
																	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
																	*(*int32)(unsafe.Add(a, uint32(l2))) = f
																	c = 1
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	m.G0 = b + 80
	return c
}
func Fn2351(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, R, b, S, T, U, V, j, W, k, X, l, Y, n, y, Z int32
	var aa, ab, ac, z, A, ad, o, p, ae, af, B, ag, c, ah, ai, C int32
	var aj, ak, al, am, an, q, D, h, d, r, s, ao, ap, E, t, u int32
	var v, i, F, G, H, I, e, J, aq, f, ar, as, at, K, au, av int32
	var aw, ax, ay, az, aA, L, aB, aC, w, N, O, P, g, aD, aE, Q int32
	var aF, aG int32
	_ = aw
	x = 0
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 68
	T = Fn9560(m, S, 9287070, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(Z) < 64 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 64
	Fn8924(m, 0, 2, 8518105, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 80
	return
a:
	return
f:
	ab = Fn11253(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[17]))
	if ad != 0 {
		goto b
	}
	o = A
	p = z + 16
j:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	B = Fn2350(m, b+56, p, o, ae, b+52, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B != 0 {
		goto k
	}
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == 0 {
		goto c
	}
	D = c + 16
	h = D + q
	d = D
	r = c
	s = q - 1
l:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ao == 58 {
		goto m
	}
	w = 1
	N = d + w
	if uint32(N) < uint32(h) {
		d = N
		r = r + w
		s = s - w
		goto l
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	P = o + p - O
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if g == 0 {
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aD&64 != 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = aE - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto d
	}
	Fn9438(m, g)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
d:
	if P == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[17]))
	if aG == 0 {
		o = P
		p = O
		goto j
	}
	goto b
i:
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	if j != 0 {
		goto n
	}
o:
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	if k != 0 {
		goto p
	}
q:
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	if l != 0 {
		goto r
	}
s:
	n = 9164328
g:
	y = n
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto f
n:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W != 0 {
		y = j
		goto t
	}
	goto o
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if X != 0 {
		n = k
		goto g
	}
	goto q
r:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Y != 0 {
		n = l
		goto g
	}
	goto s
k:
	if c == 0 {
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&64 != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ai - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto e
	}
	Fn9438(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn2340(m, B, ak, 9137611)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11314(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ap)
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t = r - E
	u = E + 16
	v = d + 1
	if uint32(h) <= uint32(v) {
		e = v
		goto h
	}
	i = v
	F = s
u:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(G != 32)&base.B2i32(G != 9) != 0 {
		e = i
		goto h
	}
	H = 1
	I = F - H
	if I != 0 {
		i = i + H
		F = I
		goto u
	}
	e = h
h:
	J = h - e
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn11250(m, aq, u, t)
	a = m.M
	if f != 0 {
		goto v
	}
	Fn9578(m, l1, u, t, e, J)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
v:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ar != 7 {
		goto w
	}
	L = f
x:
	Fn9593(m, L, e, J)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
w:
	as = Fn11253(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = au + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aw = Fn11300(m, av, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = Fn11292(m, ay, u, t, b+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	L = az
	goto x
}
func Fn2354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aQ, b, aR, aS, aT, i, ag, ah, ai, j, k, aj, aU, ak, aV, al int32
	var l, am, n, an, aW, o, p, ao, ap, q, r, aq, aX, ar, aY, as int32
	var s, at, t, au, aZ, u, v, av, aw, w, x, ax, a0, ay, a1, az int32
	var y, aA, z, aB, a2, aC, aD, aE, aF, A, B, aG, a3, aH, a4, aI int32
	var C, aJ, D, E, a5, F, a6, G, a7, H, I, c, d, a8, aK, a9 int32
	var ba, bb, J, bc, K, bd, L, be, N, aL, bf, O, bg, P, bh, Q int32
	var bi, R, aM, bj, S, bk, T, bl, U, bm, V, aN, bn, W, bo, X int32
	var bp, Y, bq, Z, aa, e, f, br, aO, bs, ab, bt, ac, bu, ad, bv int32
	var ae, af, g, h, bw, aP, bx int32
	aQ = m.G0
	b = aQ - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	aS = Fn9560(m, aR, 9030126, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ag == 3 {
		goto o
	}
	o = i
	p = ag
p:
	if p == 14 {
		goto q
	}
	u = o
	v = p
r:
	if v == 15 {
		goto s
	}
	aC = u
	aD = v
t:
	if aD != 17 {
		goto d
	}
	aE = aC + 16
	aF = 8761836
	if aE == aF {
		goto u
	}
	A = aE
	B = aF
	aG = 17
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[21]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[21]))))
	if aH == aI {
		goto w
	}
	D = aH - aI
e:
	if D != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[18]))
	if E != 0 {
		goto x
	}
y:
	F = *(*int32)(unsafe.Add(a, _consts[19]))
	if F != 0 {
		goto z
	}
A:
	G = *(*int32)(unsafe.Add(a, _consts[20]))
	if G != 0 {
		goto B
	}
C:
	H = 9164328
f:
	I = H
D:
	c = Fn27955(m, I)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aK = d + 16
	if c != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c+aK))) = uint8(a9)
b:
	m.G0 = b + 16
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
G:
	ab = *(*int32)(unsafe.Add(a, _consts[22]))
	if ab != 0 {
		goto H
	}
I:
	ac = *(*int32)(unsafe.Add(a, _consts[23]))
	if ac != 0 {
		goto J
	}
K:
	ad = *(*int32)(unsafe.Add(a, _consts[20]))
	if ad != 0 {
		goto L
	}
M:
	ae = 9164328
g:
	af = ae
N:
	g = Fn27955(m, af)
	a = m.M
	h = Fn9485(m, g&-8+24)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aP = h + 16
	if g != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(g+aP))) = uint8(bx)
	goto b
Q:
	W = *(*int32)(unsafe.Add(a, _consts[24]))
	if W != 0 {
		goto R
	}
S:
	X = *(*int32)(unsafe.Add(a, _consts[25]))
	if X != 0 {
		goto T
	}
U:
	Y = *(*int32)(unsafe.Add(a, _consts[20]))
	if Y != 0 {
		goto V
	}
W:
	Z = 9164328
h:
	aa = Z
X:
	e = Fn27955(m, aa)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	aO = f + 16
	if e != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(e+aO))) = uint8(bs)
	goto b
c:
	ba = Fn11253(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	J = *(*int32)(unsafe.Add(a, _consts[24]))
	if J != 0 {
		goto aa
	}
ab:
	K = *(*int32)(unsafe.Add(a, _consts[25]))
	if K != 0 {
		goto ac
	}
ad:
	L = *(*int32)(unsafe.Add(a, _consts[20]))
	if L != 0 {
		goto ae
	}
af:
	N = 9164328
i:
	aL = N
ag:
	Fn9577(m, l1, 8761525, 14, aL)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[22]))
	if O != 0 {
		goto ah
	}
ai:
	P = *(*int32)(unsafe.Add(a, _consts[23]))
	if P != 0 {
		goto aj
	}
ak:
	Q = *(*int32)(unsafe.Add(a, _consts[20]))
	if Q != 0 {
		goto al
	}
am:
	R = 9164328
j:
	aM = R
an:
	Fn9577(m, l1, 8761503, 15, aM)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[18]))
	if S != 0 {
		goto ao
	}
ap:
	T = *(*int32)(unsafe.Add(a, _consts[19]))
	if T != 0 {
		goto aq
	}
ar:
	U = *(*int32)(unsafe.Add(a, _consts[20]))
	if U != 0 {
		goto as
	}
at:
	V = 9164328
k:
	aN = V
au:
	Fn9577(m, l1, 8761836, 17, aN)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
o:
	ah = i + 16
	ai = 8712293
	if ah == ai {
		goto av
	}
	j = ah
	k = ai
	aj = 3
aw:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[21]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[21]))))
	if ak == al {
		goto ax
	}
	n = ak - al
l:
	if n == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(an)+12))
	o = an
	p = aW
	goto p
av:
	n = 0
	goto l
ay:
	n = 0
	goto l
ax:
	l = 1
	am = aj - l
	if am != 0 {
		j = j + l
		k = k + l
		aj = am
		goto aw
	}
	goto ay
q:
	ao = o + 16
	ap = 8761525
	if ao == ap {
		goto az
	}
	q = ao
	r = ap
	aq = 14
aA:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[21]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[21]))))
	if ar == as {
		goto aB
	}
	t = ar - as
m:
	if t == 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	u = au
	v = aZ
	goto r
az:
	t = 0
	goto m
aC:
	t = 0
	goto m
aB:
	s = 1
	at = aq - s
	if at != 0 {
		q = q + s
		r = r + s
		aq = at
		goto aA
	}
	goto aC
s:
	av = u + 16
	aw = 8761503
	if av == aw {
		goto aD
	}
	w = av
	x = aw
	ax = 15
aE:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[21]))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[21]))))
	if ay == az {
		goto aF
	}
	z = ay - az
n:
	if z == 0 {
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = aB
	aD = a2
	goto t
aD:
	z = 0
	goto n
aG:
	z = 0
	goto n
aF:
	y = 1
	aA = ax - y
	if aA != 0 {
		w = w + y
		x = x + y
		ax = aA
		goto aE
	}
	goto aG
u:
	D = 0
	goto e
aH:
	D = 0
	goto e
w:
	C = 1
	aJ = aG - C
	if aJ != 0 {
		A = A + C
		B = B + C
		aG = aJ
		goto v
	}
	goto aH
x:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a5 != 0 {
		I = E
		goto D
	}
	goto y
z:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a6 != 0 {
		H = F
		goto f
	}
	goto A
B:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a7 != 0 {
		H = G
		goto f
	}
	goto C
E:
	base.MemoryCopy(m, aK, I, c)
	goto F
aa:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bc != 0 {
		aL = J
		goto ag
	}
	goto ab
ac:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bd != 0 {
		N = K
		goto i
	}
	goto ad
ae:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if be != 0 {
		N = L
		goto i
	}
	goto af
ah:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bg != 0 {
		aM = O
		goto an
	}
	goto ai
aj:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bh != 0 {
		R = P
		goto j
	}
	goto ak
al:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bi != 0 {
		R = Q
		goto j
	}
	goto am
ao:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bk != 0 {
		aN = S
		goto au
	}
	goto ap
aq:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bl != 0 {
		V = T
		goto k
	}
	goto ar
as:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bm != 0 {
		V = U
		goto k
	}
	goto at
R:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bo != 0 {
		aa = W
		goto X
	}
	goto S
T:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bp != 0 {
		Z = X
		goto h
	}
	goto U
V:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bq != 0 {
		Z = Y
		goto h
	}
	goto W
Y:
	base.MemoryCopy(m, aO, aa, e)
	goto Z
H:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bt != 0 {
		af = ab
		goto N
	}
	goto I
J:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bu != 0 {
		ae = ac
		goto g
	}
	goto K
L:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bv != 0 {
		ae = ad
		goto g
	}
	goto M
O:
	base.MemoryCopy(m, aP, af, g)
	goto P
}
func Fn3200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, t, u, h, i, b, d, e, j, v, w, x, k, l, n int32
	var y, z, A, B, C, o, D, E, p, F, G, H, I, q, r, J int32
	var K, c, L, N, O, s int32
	f = 0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if g == f {
		goto g
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(u)
	h = f
	i = 1
h:
	b = g
	d = i
	e = h
c:
	if d == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch w {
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
	default:
	}
a:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(s) {
		goto d
	}
	d = 0
	e = s
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = t
	i = 0
	goto h
d:
	return 3145727
i:
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + j
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	b = v
	d = j
	goto c
p:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	switch q - 36 {
	case 0:
		goto q
	default:
	case 4:
		goto r
	}
e:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(r)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K - 1
	return 2097151
o:
	switch b - 36 {
	case 0, 4:
		goto s
	default:
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G - 1
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = I
	return 2097151
n:
	if b == 27 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 3
	if 93 < uint32((b-33)&255) {
		goto u
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	p = b + E*94 - 3135
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	F = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[26])))
	return F
m:
	if b == 27 {
		goto v
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(D)
	if 93 < uint32((b-33)&255) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	goto a
l:
	if b == 27 {
		goto x
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(C)
	if 63 <= uint32((b-33)&255) {
		goto y
	}
	o = b + 65344
z:
	return o
k:
	if b != 27 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	goto a
j:
	if b == 27 {
		goto B
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(x)
	k = 2097151
	if 254 <= uint32((b-16)&255) {
		goto C
	}
	l = b
D:
	if base.I32_extend8_s(b) < 0 {
		goto E
	}
	n = l
F:
	return n
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	goto a
C:
	l = k
	goto D
E:
	n = k
	goto F
f:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(B)
	return 2097151
G:
	if base.I32_extend8_s(b) < 0 {
		goto f
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(A)
	return b
H:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(z)
	return 165
A:
	if uint32(b-14) < 2 {
		goto f
	}
	if b == 92 {
		goto H
	}
	if b != 126 {
		goto G
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(y)
	return 8254
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	goto a
y:
	o = 2097151
	goto z
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	goto a
w:
	return 2097151
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	return 2097151
u:
	return 2097151
s:
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 6
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if N != 0 {
		goto I
	}
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(O)
	goto a
J:
	c = 1
	goto b
q:
	if b&253 == 64 {
		c = 3
		goto b
	}
	goto e
r:
	switch b - 66 {
	case 0:
		c = 0
		goto b
	default:
		goto e
	case 7:
	case 8:
		goto J
	}
	c = 2
	goto b
I:
	return 2097151
	goto d
}
func Fn3420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, u, v, j, k, w, f, O, x, P, y, l, z, A, n int32
	var o, B, g, Q, C, R, D, p, E, S, T, U, V, d, F, G int32
	var W, X, Y, Z, q, aa, ab, ac, H, ad, ae, r, af, ag, c, ah int32
	var I, s, t, J, h, ai, i, aj, ak, al, am, K, b, an int32
	var e int64
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch u - 45 {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto f
	case 15:
		goto g
	default:
	}
	if u == 0 {
		goto h
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2567
	K = l1
i:
	b = K
a:
	an = m.G0
	m.G0 = an + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if S == 1 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(I) < uint32(s+3) {
		goto l
	}
	i = s
m:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(aj)
	ak = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + 3
	al = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, al, l1, 45)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2567
	b = l1 + 1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(A) < uint32(n+1) {
		goto p
	}
	D = 60
	p = n
q:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2569
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p + E
	b = l1 + E
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(v) < uint32(j+1) {
		goto r
	}
	y = 45
	l = j
s:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2570
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l + z
	b = l1 + z
	goto a
r:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = v - k + 4097
	f = Fn3530(m, k, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f + w
	x = f + (j - k)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = x
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	y = P
	l = x
	goto s
b:
	return 0
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	B = A - o + 4097
	g = Fn3530(m, o, B)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	if g == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g + B
	C = g + (n - o)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	D = R
	p = C
	goto q
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, T, U, 15)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 2
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	W = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	if G == F {
		c = d
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if X&16 == 0 {
		goto t
	}
	q = d
u:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q)+44)))
	if aa&1 != 0 {
		goto v
	}
	H = q
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l0, H, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	if r != 0 {
		c = r
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ag != 0 {
		K = l2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	b = l2
	goto a
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ah
	b = l2
	goto a
t:
	Fn3365(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = Z
	goto u
v:
	Fn3366(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = ac
	goto w
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	J = I - t + 4099
	h = Fn3530(m, t, J)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h + J
	i = h + (s - t)
	goto m
}
func Fn3562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, g, b, l, i, z, Q, R, S, A, B, C, q, c, n, r int32
	var j, D, o, E, T, U, V, W, X, F, Y, Z, G, aa, ab, H int32
	var ac, ad, s, ae, k, af, I, ag, ah, ai, t, J, u, h, v, d int32
	var aj, ak, w, x, K, L, al, N, am, O, P, y, an, p, e int32
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(g) < uint32(l5) {
		goto o
	}
p:
	e = 0
a:
	return e
o:
	b = g
	l = f
q:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if i != 92 {
		goto r
	}
	z = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q != z {
		c = b
		n = l
		r = z
		goto d
	}
s:
	if l6 != 0 {
		goto t
	}
u:
	switch i - 37 {
	case 0:
		goto v
	default:
		e = f
		goto a
	case 9:
		A = b
		goto f
	}
d:
	if uint32(n-3) < 4294967294 {
		e = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(j) < uint32(g) {
		goto w
	}
x:
	if n != 2 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae != 7 {
		goto g
	}
	if s != 1 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(af) < 3 {
		t = k
		J = 0
		goto h
	}
	I = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 25 < uint32((ag&223-65)&255) {
		u = I
		h = k
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ah != 58 {
		u = I
		h = k
		goto e
	}
b:
	if r == 0 {
		goto y
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if x != 35 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c - 1
	p = c
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	goto p
j:
	c = b
	n = l
	r = 1
	goto d
B:
	c = q
	n = C
	r = 0
	goto d
r:
	if i != 47 {
		goto s
	}
	goto j
t:
	if base.B2i32(i == 63)|base.B2i32(i == 35) != 0 {
		goto j
	}
	goto u
f:
	B = 1
	C = l + B
	q = A + B
	if uint32(q) < uint32(l5) {
		b = q
		l = C
		goto q
	}
	goto B
v:
	if uint32(l5) < uint32(b+3) {
		e = f
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if R != 50 {
		e = f
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if S|32 != 101 {
		e = f
		goto a
	}
	A = b + 2
	goto f
w:
	D = l1 + 52
	o = j ^ -1 + g
	E = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if T == 0 {
		goto C
	}
	W = Fn2994(m, D, E, o+2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	F = W
D:
	if F == 0 {
		goto E
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	G = Y + Z
	aa = 47
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aa)
	if o == 0 {
		goto k
	}
	if o == 0 {
		goto k
	}
	base.MemoryCopy(m, G+1, j, o)
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	H = ab + (g - j)
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = H
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+H))) = uint8(ad)
	goto x
C:
	U = Fn2990(m, D, E, g-j)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		F = U
		goto D
	}
c:
	return 0
E:
	return 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if v == 0 {
		goto F
	}
	d = v + h - 1
G:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aj != 47 {
		goto H
	}
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ak)
	w = d
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = w - h
	goto b
h:
	if t == 0 {
		goto b
	}
	u = J
	h = t
	goto e
g:
	if s == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	t = ai
	J = s - 1
	goto h
F:
	w = v + h
	goto l
H:
	if uint32(h) < uint32(d) {
		d = d - 1
		goto G
	}
	w = d
	goto l
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l5 - 1
	p = l5
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	p = c + 1
	goto i
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K != 0 {
		P = K
		goto n
	}
	L = Fn3531(m, 1, 16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	N = Fn2985(m, L)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if N != 0 {
		e = N
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O != 0 {
		P = O
		goto n
	}
	return 2
z:
	if x == 92 {
		goto I
	}
	if x != 63 {
		goto m
	}
	goto A
n:
	y = Fn2946(m, P)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if y != 0 {
		*(*int64)(unsafe.Add(a, uint32(y)+4)) = 94489280512
		*(*int32)(unsafe.Add(a, uint32(y))) = c
		goto m
	}
	return 2
}
func Fn3587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, w, x, y, z, A, B, C, D, f, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, b, U, g, V, d, W int32
	var h, X, Y, i, Z, aa, j, ab, ac, k, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, l, am, n, an, o, e, ao, p, ap, aq, ar, q, r int32
	var s, c, t, as int32
	var at, au, av, aw, ax, ay, az, aA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = C, E, G, I, K, N, P, R, ae, ag, ah, ai, aj
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto d
	}
	Fn11404(m, 21953584, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 2644
	Fn3588(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if y == 1 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[31])) = 2645
g:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if A == 1 {
		goto h
	}
i:
	C = Fn9949(m, 9059126, 13, 0, 1, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 1
	E = Fn9949(m, 9057551, 13, f, f, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9949(m, 9111512, 13, 2, 1, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn9949(m, 9119700, 12, 3, 1, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn9949(m, 9111575, 20, 4, 1, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9949(m, 9111554, 20, 5, 1, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9949(m, 9111596, 20, 6, 1, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9949(m, 9111617, 19, 7, 1, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = m.G0
	b = T - 16
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, _consts[33]))
	g = m.T0[U].(func(*base.Module, int32) int32)(m, 9117519)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = g
	d = -1
	if g == 0 {
		c = d
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[33]))
	h = m.T0[W].(func(*base.Module, int32) int32)(m, 9113358)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = h
	if h == 0 {
		c = d
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[33]))
	i = m.T0[Y].(func(*base.Module, int32) int32)(m, 9117502)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = i
	if i == 0 {
		c = d
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[33]))
	j = m.T0[aa].(func(*base.Module, int32) int32)(m, 9113341)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = j
	if j == 0 {
		c = d
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[33]))
	k = m.T0[ac].(func(*base.Module, int32) int32)(m, 9164328)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = k
	if k == 0 {
		c = d
		goto b
	}
	ae = 25492000
	af = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[40])) = af
	ag = 25491992
	at = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, _consts[42])) = at
	ah = 25491984
	au = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, _consts[44])) = au
	ai = 25491976
	av = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, _consts[46])) = av
	aj = 25491968
	aw = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, _consts[48])) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, _consts[47])) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, _consts[45])) = ay
	az = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, _consts[43])) = az
	aA = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, _consts[41])) = aA
	ak = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[39])) = ak
	al = *(*int32)(unsafe.Add(a, _consts[54]))
	l = Fn11250(m, al, 8761560, 20)
	a = m.M
	if l == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(am+20)))
	an = *(*int32)(unsafe.Add(a, _consts[55]))
	if n != 0 {
		goto k
	}
	o = an
l:
	e = o
m:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	ap = *(*int32)(unsafe.Add(a, _consts[41]))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e+16, ao, b+12, b+8, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == -1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, _consts[56]))
	if s != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[57])) = r
	*(*int32)(unsafe.Add(a, _consts[56])) = q
c:
	c = 0
b:
	m.G0 = b + 16
	if c != -1 {
		goto q
	}
	t = -1
r:
	as = m.G0
	m.G0 = as + 32
	return t
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	z = *(*int32)(unsafe.Add(a, _consts[58]))
	if z != 0 {
		goto g
	}
	goto f
h:
	Fn9098(m, 21951552)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
j:
	e = 0
	goto m
k:
	o = n
	goto l
n:
	Fn27978(m, q)
	a = m.M
	goto c
o:
	Fn27978(m, s)
	a = m.M
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[59])) = 2647
	*(*int32)(unsafe.Add(a, _consts[60])) = 2646
	*(*int32)(unsafe.Add(a, _consts[61])) = 2649
	*(*int32)(unsafe.Add(a, _consts[62])) = 2650
	*(*int32)(unsafe.Add(a, _consts[63])) = 2651
	t = 0
	goto r
}
func Fn3905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var p, u, h, g, d, a, e, i, v, j, w, q, r, B, x, k int32
	var y, z, f, A, l, C, s, c, n, t, o int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = p + u
	if u == 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	d = p
h:
	a = d + 1
	e = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	i = e & 255
	if 0 <= e {
		goto i
	}
	if uint32(e) <= 4294967233 {
		f = a
		goto b
	}
	if uint32(e) <= 4294967263 {
		goto j
	}
	if uint32(e) <= 4294967279 {
		goto k
	}
	if 4294967284 < uint32(e) {
		f = a
		goto b
	}
	if h-a < 3 {
		goto l
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if k&192 != 128 {
		f = a
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if base.B2i32(e == -16)&base.B2i32(uint32(k) < 144) != 0 {
		f = a
		goto b
	}
	if base.B2i32(e == -12)&base.B2i32(144 <= uint32(k)) != 0 {
		f = a
		goto b
	}
	if z&192 != 128 {
		goto d
	}
	if y&192 == 128 {
		goto m
	}
	f = d + 3
b:
	*(*int32)(unsafe.Add(b, uint32(g))) = -1
	c = f
a:
	n = g + 4
	if uint32(h) <= uint32(c) {
		t = n
		o = c
		goto e
	}
	if uint32(n) < uint32(l2+l3<<2) {
		g = n
		d = c
		goto h
	}
	t = n
	o = c
e:
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	*(*int32)(unsafe.Add(b, uint32(l1))) = h - o
	return (t - l2) >> 2
c:
	t = l2
	o = p
	goto e
i:
	*(*int32)(unsafe.Add(b, uint32(g))) = i
	c = a
	goto a
d:
	*(*int32)(unsafe.Add(b, uint32(g))) = -1
	c = d + 2
	goto a
l:
	*(*int32)(unsafe.Add(b, uint32(g))) = -1
	if uint32(h) <= uint32(a) {
		c = a
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if base.B2i32(e == -16)&base.B2i32(143 < uint32(A)) != 0 {
		goto f
	}
	if e&-5 != -16 {
		goto f
	}
	if base.B2i32(e == -12)&base.B2i32(uint32(A&255) < 144) == 0 {
		c = a
		goto a
	}
f:
	l = a
n:
	C = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	if -65 < C {
		c = l
		goto a
	}
	s = l + 1
	if uint32(s) < uint32(h) {
		l = s
		goto n
	}
	c = s
	goto a
m:
	*(*int32)(unsafe.Add(b, uint32(g))) = z<<6&4032 | y&63 | (k<<12&258048 | i<<18&1835008)
	c = d + 4
	goto a
j:
	if uint32(h) <= uint32(a) {
		f = a
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if v&192 != 128 {
		f = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = v&63 | i<<6&1984
	c = d + 2
	goto a
k:
	if 2 <= h-a {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = -1
	if uint32(h) <= uint32(a) {
		c = a
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	switch i - 224 {
	case 0:
		goto p
	default:
	case 13:
		goto q
	}
	if -65 < q {
		c = a
		goto a
	}
g:
	r = d + 2
	if uint32(h) <= uint32(r) {
		c = r
		goto a
	}
	B = int32(*(*int8)(unsafe.Add(b, uint32(d)+2)))
	if B < -64 {
		goto r
	}
	x = r
s:
	c = x
	goto a
o:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if j&192 != 128 {
		f = a
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if base.B2i32(e == -32)&base.B2i32(uint32(j) < 160) != 0 {
		f = a
		goto b
	}
	if base.B2i32(e == -19)&base.B2i32(160 <= uint32(j)) != 0 {
		f = a
		goto b
	}
	if w&192 != 128 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = w&63 | (j<<6&4032 | i<<12&61440)
	c = d + 3
	goto a
q:
	if q < -96 {
		goto g
	}
	c = a
	goto a
p:
	if q&-32 == -96 {
		goto g
	}
	c = a
	goto a
r:
	x = d + 3
	goto s
}
func Fn4802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, T, U, r, V, W, c, e, X, s, Y, Z, i, aa, t int32
	var ab, ac, f, ad, ae, af, ag, u, ah, ai, aj, v, ak, al, am, an int32
	var w, ao, ap, aq, ar, x, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, y, aD, d, z, aE, aF, j, k, aG, A, l, B, g, h, aH int32
	var C, aI, aJ, D, n, E, o, p, q, aK, F, G, H, I, aL, aM int32
	var J, aN, aO, aP, aQ, aR, aS, aT, aU, aV, K, aW, L, aX, aY, N int32
	var aZ, O, a0, P, a1, a2, a3, a4, a5, a6, Q, a7, a8, a9, ba, bb int32
	var bc, R, bd, be int32
	_, _, _, _, _, _, _, _, _, _, _, _ = Y, ab, ah, ak, ao, as, aA, aE, aS, a5, a8, bd
	S = m.G0
	b = S - 48
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(r)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	c = r - W
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto j
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(e)+106)))
	if i&8 != 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f&61440 == 0 {
		goto l
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if ad != 1 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+88))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+228)))
	if af&128 != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[65]))
	u = 0
	ah = Fn10001(m, ag, u, 8509775, u)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
i:
	Fn9523(m)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto b
	}
a:
	return
j:
	X = *(*int32)(unsafe.Add(a, _consts[65]))
	s = 0
	Y = Fn10001(m, X, s, 8490946, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
k:
	aa = *(*int32)(unsafe.Add(a, _consts[65]))
	t = 0
	ab = Fn10001(m, aa, t, 8666943, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	if i&4 != 0 {
		goto m
	}
	if f&4096 == 0 {
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if am&1 != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, _consts[65]))
	w = 0
	ao = Fn10001(m, an, w, 8928392, w)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, _consts[65]))
	v = 0
	ak = Fn10001(m, aj, v, 8832957, v)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
e:
	if f&8192 == 0 {
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if aq&1 != 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, _consts[65]))
	x = 0
	as = Fn10001(m, ar, x, 8928531, x)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
f:
	if i&256 != 0 {
		goto n
	}
	F = e
	G = f
o:
	H = G & 61440
	if H != 4096 {
		goto p
	}
	I = 8628017
q:
	aL = Fn4882(m, F, b+44, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = aW
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aX & -61441
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(N)+228)))
	O = 2
	a0 = aZ | O
	*(*uint16)(unsafe.Add(a, uint32(N)+228)) = uint16(a0)
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(P)+106)))
	a2 = a1 | O
	*(*uint16)(unsafe.Add(a, uint32(P)+106)) = uint16(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+88))
	a5 = Fn4818(m, a4, b+44)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Q != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
n:
	au = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au
	av = Fn4880(m, b+44)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == -1 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = aC + 36
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(aD)+48))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z == 0 {
		goto u
	}
	j = z
v:
	k = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = *(*int32)(unsafe.Add(a, uint32(k+(aG|j)<<2)))
	if A == -1 {
		goto w
	}
	l = A + k
	B = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if B == d {
		o = l
		goto g
	}
	g = l
	h = B
x:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aH != j {
		goto c
	}
	if h == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C != aI {
		goto c
	}
	aJ = Fn27942(m, h+16, d+16, C)
	a = m.M
	if aJ == 0 {
		o = g
		goto g
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == -1 {
		goto y
	}
	n = D + k
	E = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if E != d {
		g = n
		h = E
		goto x
	}
	o = n
g:
	p = o
h:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	aK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	F = q
	G = aK
	goto o
t:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int32)(unsafe.Add(a, _consts[68]))
	aA = Fn10001(m, az, 0, 8787063, b+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
u:
	aE = Fn11765(m, d)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = aF
	goto v
w:
	p = 0
	goto h
y:
	p = 0
	goto h
z:
	bc = *(*int32)(unsafe.Add(a, _consts[65]))
	R = 0
	bd = Fn10001(m, bc, R, 8811355, R)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
p:
	if H != 8192 {
		goto z
	}
	I = 9188239
	goto q
r:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(J)+88))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(J)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	aR = *(*int32)(unsafe.Add(a, _consts[65]))
	aS = Fn10001(m, aR, 0, 8578490, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9438(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	a7 = *(*int32)(unsafe.Add(a, _consts[68]))
	a8 = Fn10001(m, a7, 0, 8580213, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9438(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4966(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, T, b, U, c, n, o, V, p, e, q, r, s, W, X, t int32
	var u, v, w, Y, Z, aa, ab, ac, ad, ae, d, x, af, ag, ah int32
	var y, z, A, B, f, C, g, h, D, i, j, E, k, F, G, H int64
	var I, J, K, L, N, O, P, Q, R, S int64
	_ = ac
	l = 0
	T = m.G0
	b = T - 48
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(U-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(n) {
		goto g
	}
	if n == 0 {
		goto d
	}
	e = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q != 6 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	d = r
i:
	if d != 0 {
		goto j
	}
	x = b + 40
k:
	f = int64(*(*int32)(unsafe.Add(a, uint32(x))))
	C = f + 8709371129873690708
	g = 30
	h = -4658895280553007687
	D = (int64(uint64(C)>>(uint(g)%64)) ^ C) * h
	i = 27
	j = -7723592293110705685
	E = (int64(uint64(D)>>(uint(i)%64)) ^ D) * j
	k = 31
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = int64(uint64(E)>>(uint(k)%64)) ^ E
	F = f - 2691343689449507777
	G = (int64(uint64(F)>>(uint(g)%64)) ^ F) * h
	H = (int64(uint64(G)>>(uint(i)%64)) ^ G) * j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = int64(uint64(H)>>(uint(k)%64)) ^ H
	I = f + 4354685564936845354
	J = (int64(uint64(I)>>(uint(g)%64)) ^ I) * h
	K = (int64(uint64(J)>>(uint(i)%64)) ^ J) * j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(K)>>(uint(k)%64)) ^ K
	L = f - 7046029254386353131
	N = (int64(uint64(L)>>(uint(g)%64)) ^ L) * h
	O = (int64(uint64(N)>>(uint(i)%64)) ^ N) * j
	*(*int64)(unsafe.Add(a, uint32(c))) = int64(uint64(O)>>(uint(k)%64)) ^ O
a:
	m.G0 = b + 48
	return
j:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af == 32 {
		goto l
	}
	Fn9533(m, 1, 8757606, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = ae
	goto i
d:
	Z = Fn4936(m, b, 32, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == -1 {
		goto n
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	if B != 0 {
		goto e
	}
	if A != 0 {
		goto e
	}
	if z != 0 {
		goto e
	}
	if y == 0 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	goto a
f:
	Fn9525(m, t, v, 0, w, u)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
g:
	o = 1
	Fn9524(m, 0, o)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		p = 0
		t = o
		u = p
		v = l
		w = p
		goto f
	}
b:
	return
o:
	s = 1
	W = Fn9555(m, e, b+44, b+40, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto m
	}
	t = 9
	u = e
	v = s
	w = 29
	goto f
h:
	switch q - 1 {
	case 0:
		goto d
	default:
		goto o
	case 3:
		x = e
		goto k
	}
n:
	ab = *(*int32)(unsafe.Add(a, _consts[69]))
	ac = Fn9980(m, ab, 8932933, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
l:
	P = *(*int64)(unsafe.Add(a, uint32(d)+40))
	Q = *(*int64)(unsafe.Add(a, uint32(d)+32))
	R = *(*int64)(unsafe.Add(a, uint32(d)+24))
	S = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if S != 0 {
		goto c
	}
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto c
	}
	if P != 0 {
		goto c
	}
	Fn9533(m, 1, 8541700, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(c))) = S
	goto a
}
func Fn5393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, ab, b, B, ac, t, ad, ae, C, D, af, E, F, ag, u, v int32
	var w, x, ah, j, ai, aj, l, n, ak, al, G, am, y, H, an, ao int32
	var I, f, J, z, A, ap, o, K, L, N, p, q, O, P, aq, ar int32
	var d, e, k, g, as, Q, at, au, R, av, aw, ax, ay, az, aA, aB int32
	var S, aC, T, U, V, h, r, aD, aE, aF, s, W, X, Y, aG, aH int32
	var aI, Z, aJ, aK, aa, aL, i int32
	c = 0
	ab = m.G0
	b = ab - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B&-2 != 2 {
		goto k
	}
	t = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 6 {
		goto l
	}
	C = 1
	D = Fn9542(m, t, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if D != 0 {
		E = D
		goto e
	}
	u = t
	v = 4
	w = C
	x = 9
f:
	Fn9525(m, x, w, 0, v, u)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = -1
b:
	m.G0 = b + 16
	return i
m:
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	if B != 2 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aj == 0 {
		goto g
	}
	d = c
	e = -1
	k = j + 24
c:
	g = Fn5356(m, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if g == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if d != 0 {
		goto p
	}
	R = 3
q:
	Fn5440(m, b, au+(int32(uint32(e^-1)>>31)+R), 9013270, 6)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn5481(m, b, E, l1, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	Fn5479(m, b, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e < 0 {
		goto h
	}
	Fn5476(m, b, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
h:
	Fn5441(m, b, 9050782, 6)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Fn5476(m, b, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if S != 0 {
		goto r
	}
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aK
	*(*int32)(unsafe.Add(a, uint32(l5))) = g
	i = 0
	goto b
k:
	Fn9524(m, 2, 3)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		u = c
		v = 0
		w = c
		x = 1
		goto f
	}
a:
	return 0
e:
	F = l0 - -64
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ag == 7 {
		goto m
	}
	u = F
	v = 6
	w = 2
	x = 9
	goto f
l:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	E = ae
	goto e
g:
	aa = 0
	Fn8924(m, aa, 2, 8887813, aa)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	i = -1
	goto b
t:
	l = j + 24
	n = -1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ak == 1 {
		d = c
		e = n
		k = l
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch al - 6 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	G = 0
	Fn8924(m, G, 2, 8536177, G)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	i = -1
	goto b
n:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ai != 0 {
		goto t
	}
	goto g
u:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d = ar
	e = n
	k = l
	goto c
v:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	H = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if H == 0 {
		d = c
		e = n
		k = l
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(y)+16))
	I = H
	f = ao
	J = 0
	z = c
	A = n
w:
	if an&4 != 0 {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	o = ap
	K = f + 24
y:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if L == 0 {
		p = z
		q = A
		goto i
	}
	if o == 0 {
		p = z
		q = A
		goto i
	}
	if L != 4 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N < 0 {
		goto j
	}
	p = o
	q = N
i:
	O = I - 1
	if O != 0 {
		I = O
		f = K
		J = o
		z = p
		A = q
		goto w
	}
	d = p
	e = q
	k = l
	goto c
z:
	P = 0
	Fn8924(m, P, 2, 9212090, P)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = -1
	goto b
x:
	o = J
	K = f + 16
	goto y
j:
	goto z
o:
	Q = 0
	Fn8924(m, Q, 2, 8836979, Q)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	i = -1
	goto b
p:
	R = 4
	goto q
r:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	T = 0
	U = T
	V = S
	h = aC
	r = T
A:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aD&4 != 0 {
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = aE
	W = aF
	X = r
	Y = h + 24
C:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aG == 0 {
		goto d
	}
	if s != 0 {
		goto D
	}
	Fn5476(m, b, W)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
d:
	Z = V - 1
	if Z != 0 {
		U = s
		V = Z
		h = Y
		r = X
		goto A
	}
	goto s
B:
	s = U
	W = r
	X = r + 1
	Y = h + 16
	goto C
D:
	Fn5479(m, b, s)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, a2, c, r, V, s, a3, a4, W, X, a5, b, Y, h, a6, Z int32
	var aa, ab, ac, a7, f, ad, ae, af, ag, ah, ai, aj, t, u, ak, a8 int32
	var al, a9, am, v, an, w, ao, ba, x, ap, aq, y, z, ar, bb, as int32
	var bc, at, A, au, B, av, aw, ax, C, D, ay, bd, az, be, aA, E int32
	var aB, F, bf, o, aC, aD, G, H, aE, bg, aF, bh, aG, I, aH, J int32
	var bi, K, aI, aJ, L, N, aK, bj, aL, bk, aM, O, aN, P, bl, aO int32
	var aP, aQ, Q, R, aR, bm, aS, bn, aT, S, aU, T, bo, aV, i, g int32
	var j, k, e, bp, bq, l, aW, br, n, bs, bt, bu, bv, d, aX, bw int32
	var bx, aY, by, aZ, bz, a0, bA, bB, U, bC, bD, p int32
	var bE, a1 int64
	_ = bC
	q = 0
	a2 = m.G0
	c = a2 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == q {
		goto r
	}
	s = l0 + 48
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a3 == 6 {
		goto s
	}
	W = 1
	X = Fn9542(m, s, W)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if X != 0 {
		b = X
		goto e
	}
	aa = W
	ab = 4
	ac = 9
t:
	Fn9525(m, ac, aa, 0, ab, s)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	p = -1
c:
	m.G0 = c + 32
	return p
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	Fn5440(m, c+16, e+base.B2i32(g != 0), 9119622, 7)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if j == 0 {
		goto u
	}
v:
	if 0 < e {
		goto w
	}
x:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bB
	U = 0
	if l3 == U {
		p = U
		goto c
	}
	bC = 25709960
	bE = *(*int64)(unsafe.Add(a, _consts[70]))
	a1 = bE*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[70])) = a1
	bD = base.I32_rem_s(base.I32_wrap_i64(int64(uint64(a1)>>33)), int32(16383))
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(bD)
	p = U
	goto c
y:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ah == 5 {
		goto z
	}
	x = ah
A:
	if x != 4 {
		o = x
		goto f
	}
	ap = b + 16
	aq = 9050925
	if ap == aq {
		goto B
	}
	y = ap
	z = aq
	ar = 4
C:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[21]))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[21]))))
	if as == at {
		goto D
	}
	B = as - at
g:
	if B == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if av != 4 {
		o = av
		goto f
	}
	aw = b + 16
	ax = 9067433
	if aw == ax {
		goto E
	}
	C = aw
	D = ax
	ay = 4
F:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[21]))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[21]))))
	if az == aA {
		goto G
	}
	F = az - aA
i:
	if F == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = bf
f:
	if o == 7 {
		goto H
	}
	K = o
I:
	if K == 4 {
		goto J
	}
	aO = K
K:
	if aO != 15 {
		goto j
	}
	aP = b + 16
	aQ = 9045201
	if aP == aQ {
		goto L
	}
	Q = aP
	R = aQ
	aR = 15
M:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[21]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[21]))))
	if aS == aT {
		goto N
	}
	T = aS - aT
k:
	if T != 0 {
		goto j
	}
	i = f
	g = b
	j = 0
	k = -559038240
	e = h
	goto b
l:
	ag = 0
	i = ad
	g = ag
	j = ae
	k = af
	e = ag
	goto b
r:
	V = 0
	ad = V
	ae = 1
	af = V
	goto l
O:
	if h != 0 {
		goto P
	}
	f = 0
Q:
	if b != 0 {
		goto y
	}
	ad = f
	ae = Y
	af = 0
	goto l
e:
	Y = 1
	h = r - Y
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if a6&8 == 0 {
		goto O
	}
	if h != 0 {
		goto R
	}
	Z = 1
S:
	aa = Z
	ab = q
	ac = 10
	goto t
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	b = a4
	goto e
a:
	return 0
R:
	Z = r
	goto S
P:
	f = l0 - -64
	goto Q
z:
	ai = b + 16
	aj = 9022587
	if ai == aj {
		goto T
	}
	t = ai
	u = aj
	ak = 5
U:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[21]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[21]))))
	if al == am {
		goto V
	}
	w = al - am
m:
	if w == 0 {
		goto W
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = ba
	goto A
T:
	w = 0
	goto m
X:
	w = 0
	goto m
V:
	v = 1
	an = ak - v
	if an != 0 {
		t = t + v
		u = u + v
		ak = an
		goto U
	}
	goto X
W:
	ao = 0
	i = f
	g = b
	j = ao
	k = -559038242
	e = ao
	goto b
h:
	aV = 0
	i = f
	g = b
	j = aV
	k = aV
	e = h
	goto b
B:
	B = 0
	goto g
Y:
	B = 0
	goto g
D:
	A = 1
	au = ar - A
	if au != 0 {
		y = y + A
		z = z + A
		ar = au
		goto C
	}
	goto Y
E:
	F = 0
	goto i
Z:
	F = 0
	goto i
G:
	E = 1
	aB = ay - E
	if aB != 0 {
		C = C + E
		D = D + E
		ay = aB
		goto F
	}
	goto Z
n:
	i = f
	g = b
	j = 0
	k = -559038241
	e = h
	goto b
H:
	aC = b + 16
	aD = 9036673
	if aC == aD {
		goto aa
	}
	G = aC
	H = aD
	aE = 7
ab:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[21]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[21]))))
	if aF == aG {
		goto ac
	}
	J = aF - aG
o:
	if J == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = bi
	goto I
aa:
	J = 0
	goto o
ad:
	J = 0
	goto o
ac:
	I = 1
	aH = aE - I
	if aH != 0 {
		G = G + I
		H = H + I
		aE = aH
		goto ab
	}
	goto ad
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = b + 16
	Fn8924(m, 0, 2, 9262972, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	p = -1
	goto c
J:
	aI = b + 16
	aJ = 9019544
	if aI == aJ {
		goto ae
	}
	L = aI
	N = aJ
	aK = 4
af:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[21]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[21]))))
	if aL == aM {
		goto ag
	}
	P = aL - aM
p:
	if P == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aO = bl
	goto K
ae:
	P = 0
	goto p
ah:
	P = 0
	goto p
ag:
	O = 1
	aN = aK - O
	if aN != 0 {
		L = L + O
		N = N + O
		aK = aN
		goto af
	}
	goto ah
L:
	T = 0
	goto k
ai:
	T = 0
	goto k
N:
	S = 1
	aU = aR - S
	if aU != 0 {
		Q = Q + S
		R = R + S
		aR = aU
		goto M
	}
	goto ai
u:
	Fn5479(m, c+16, g)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto v
w:
	l = i
	aW = e
aj:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if br == 6 {
		goto ak
	}
	bu = Fn11646(m, l)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	d = bu
q:
	aX = 16
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn5441(m, c+aX, d+aX, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aY&64 != 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = by - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto d
	}
	if aY&128 != 0 {
		goto al
	}
	Fn9438(m, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
d:
	a0 = aW - 1
	if a0 != 0 {
		l = l + 16
		aW = a0
		goto aj
	}
	goto x
ak:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bs&64 != 0 {
		d = n
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bt + 1
	d = n
	goto q
al:
	Fn27978(m, d)
	a = m.M
	goto d
}
func Fn5513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, b, n, K, L, N, O, P, Q, R, S, T, c, i, U, V int32
	var z, A, j, B, o, W, e, X, C, Y, p, Z, aa, f, q, ab int32
	var D, ac, ad, ae, E, k, r, af, g, ag, F, ah, s, ai, aj, h int32
	var G, ak, t, u, al, am, an, ao, ap, H, v, aq, ar, as, l, at int32
	var I, au, av, aw, w, ax, ay, az, aA, x, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, y, aM, aN, aO, aP, aQ, aR, aS, aT, d int32
	var aU, aV, aW, aX int64
	_, _, _, _, _, _ = R, ad, ao, aE, aM, aS
	J = m.G0
	b = J - 32
	m.G0 = b
	switch l4 + 559038242 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	default:
	}
	if l4 != 0 {
		goto k
	}
	n = Fn5458(m, l2, b+28)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n == 0 {
		goto l
	}
	Fn5493(m, n, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9438(m, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if O == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = Fn11301(m, Q, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = b + 32
	return d
k:
	aG = Fn5456(m, l2, b+28)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG < 0 {
		goto n
	}
	aK = Fn11253(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	y = 0
	aW = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	aM = Fn5509(m, l2, aW, y, b+8)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn5506(m, b+8, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if aP == 0 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)))
	aS = Fn11301(m, aR, b+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	d = y
	goto b
j:
	w = Fn5458(m, l2, b+28)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if w == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5459(m, l2, w, ay, b+8)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn9438(m, w)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	x = 0
q:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if aB == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)))
	aE = Fn11301(m, aD, b+8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = x
	goto b
i:
	av = Fn5463(m, b, l1, l2, l3, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = av
	goto b
h:
	v = Fn5458(m, l2, b+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if v != 0 {
		goto s
	}
	l = 0
t:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if at == 0 {
		goto u
	}
	Fn9588(m, l3, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
v:
	d = l - 1
	goto b
g:
	T = m.G0
	c = T - 48
	m.G0 = c
	i = Fn5458(m, l2, c+20)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if i == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < V {
		goto x
	}
	G = Fn11253(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	t = G
	u = 775
e:
	Fn9438(m, i)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if am == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	ao = Fn11301(m, an, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
z:
	H = 0
A:
	m.G0 = c + 48
	d = H
	goto b
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	d = -1
	goto b
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	aU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aU
	d = 0
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	H = -1
	goto A
x:
	z = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	A = 9350794
	j = c + 44
	if i != 0 {
		o = i
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B != 0 {
		o = B
		goto f
	}
	f = 0
c:
	if f == 0 {
		t = 0
		u = z
		goto e
	}
	q = Fn11253(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	D = f
B:
	Fn5493(m, D, c+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn11300(m, q, c+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = 9350794
	k = c + 44
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if r != 0 {
		goto C
	}
	h = 0
d:
	if h != 0 {
		D = h
		goto B
	}
	t = q
	u = 775
	goto e
f:
	W = Fn27962(m, o, A)
	a = m.M
	e = W + o
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if X == 0 {
		goto D
	}
	Y = Fn27950(m, e, A)
	a = m.M
	p = Y + e
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Z != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	f = e
	goto c
D:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	f = C
	goto c
E:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
	f = e
	goto c
C:
	af = Fn27962(m, r, E)
	a = m.M
	g = af + r
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ag == 0 {
		goto F
	}
	ah = Fn27950(m, g, E)
	a = m.M
	s = ah + g
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ai != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	h = g
	goto d
F:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	h = F
	goto d
G:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	h = g
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto z
s:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Fn9438(m, v)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = base.B2i32(ar == 43)
	goto t
u:
	if l != 0 {
		goto H
	}
	I = 2
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	goto v
H:
	I = 3
	goto I
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	x = -1
	goto q
r:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	aV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aV
	d = x
	goto b
n:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if aI == 0 {
		goto J
	}
	Fn9588(m, l3, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = -1
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	d = -1
	goto b
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aQ
	aX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aX
	d = y
	goto b
}
func Fn5515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, A, B, C, D, E, F, G, H, I, r, J, s, K, L int32
	var N, c, t, O, u, P, Q, R, d, S, T, U, V, i, W, f int32
	var X, Y, Z, aa, ab, g, e, v, ac, w, ad, ae, j, af, h, ag int32
	var ah, ai, aj, ak, k, al, x, am, y, an, ao, n, ap, o, aq, p int32
	var ar, l, as, at, au, av, aw, q int32
	var ax, ay, az int64
	_ = au
	z = m.G0
	b = z - 32
	m.G0 = b
	A = Fn5456(m, l1, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 0 {
		goto e
	}
	C = Fn11253(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	ax = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	E = Fn5509(m, l1, ax, 0, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto k
	}
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if I == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	s = J - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+120)))
	if N != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
n:
	q = -1
g:
	m.G0 = b + 32
	return q
m:
	Fn9588(m, l2, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto n
o:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&64 != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	u = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto p
	}
	Fn9438(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = Fn11250(m, Q, 8668225, 17)
	a = m.M
	if R != 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = Fn11250(m, V, 8596342, 6)
	a = m.M
	if i != 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, _consts[55]))
	g = ab
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if e == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v&64 != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	w = ac - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto d
	}
	if v&128 != 0 {
		goto s
	}
	Fn9438(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = Fn11250(m, ae, 8670099, 7)
	a = m.M
	if j != 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, _consts[55]))
	k = ak
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = k
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if al == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	y = am - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	if l3 == -559038242 {
		goto u
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aq&64 == 0 {
		p = o
		goto i
	}
	l = 6
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+120)))
	if as == 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = Fn11300(m, at, b+16)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		q = 0
		goto g
	}
a:
	return 0
k:
	G = Fn5516(m, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto o
	}
	goto l
p:
	Fn27978(m, c)
	a = m.M
	goto b
q:
	d = Fn9460(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(T)
	ay = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ay
	U = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(U)
	g = d
	goto c
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if W == 6 {
		goto w
	}
	Z = Fn11646(m, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = Z
	goto c
w:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if X&64 != 0 {
		g = f
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
	g = f
	goto c
s:
	Fn27978(m, e)
	a = m.M
	goto d
t:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if af == 6 {
		goto x
	}
	ai = Fn11646(m, j)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = ai
	goto f
x:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ag&64 != 0 {
		k = h
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
	k = h
	goto f
i:
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
	l = 262
	goto j
u:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if ap&64 == 0 {
		p = n
		goto i
	}
	l = 6
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	q = 0
	goto g
}
func Fn5988(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, ae, af, e, f, ag, x, ah, y, ai, z, aj, A, ak, al, k int32
	var B, am, b, an, C, c, D, l, ao, g, h, ap, E, aq, ar, F int32
	var G, as, H, I, J, at, p, q, r, K, au, L, N, s, O, t int32
	var P, av, Q, aw, u, R, ax, ay, n, S, v, az, T, U, o, aA int32
	var i, j, aB, V, aC, aD, aE, W, X, w, Y, Z, aF, aa, ab, ac int32
	var ad, aG, aH, aI, aJ int32
	_ = aI
	d = Fn9514(m, 1, 12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if af&64 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = Fn9436(m, e&-8+24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	x = f + 16
	if e != 0 {
		goto e
	}
f:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(e+x))) = uint8(ah)
	y = f
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = Fn9514(m, ai, 24)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if A != 0 {
		goto h
	}
i:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aH = *(*int32)(unsafe.Add(a, _consts[73]))
	aI = Fn11512(m, ad+16, aG, d, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		return
	}
a:
	return
d:
	y = l0
	goto g
e:
	base.MemoryCopy(m, x, l0+16, e)
	goto f
h:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = al
	B = A
j:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if am == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	if an != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = z + C*24
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ao&64 != 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l)+12))
	h = Fn9436(m, g&-8+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	E = h + 16
	if g != 0 {
		goto l
	}
m:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(g+E))) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	F = h
	G = ar
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	as = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(as)
	H = b + 8
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	J = Fn9436(m, I<<2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = p
	if p != 0 {
		goto o
	}
	q = 0
p:
	if q != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if P == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(P)+24))
	Q = Fn9514(m, av, 8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	R = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if R == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+16))
	n = ay
	S = R
	v = Q
s:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if az != 0 {
		goto t
	}
	aa = v
u:
	ab = S - 1
	if ab != 0 {
		n = n + (ax<<1&8 ^ 24)
		S = ab
		v = aa
		goto s
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C + 1
b:
	ac = B - 1
	if ac != 0 {
		k = k + (ak<<1&8 ^ 24)
		B = ac
		goto j
	}
	goto i
k:
	F = l
	G = D
	goto n
l:
	base.MemoryCopy(m, E, l+16, g)
	goto m
o:
	q = p + 8
	goto p
q:
	r = J
	K = q
v:
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	L = b + 32
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	if s != 0 {
		goto x
	}
	O = 0
y:
	t = O
z:
	if t != 0 {
		r = r + 4
		K = t
		goto v
	}
	goto r
w:
	t = 0
	goto z
x:
	O = s + 8
	goto y
t:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	o = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aA&64 != 0 {
		goto A
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+12))
	j = Fn9436(m, i&-8+24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 644245094401
	V = j + 16
	if i != 0 {
		goto B
	}
C:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(i+V))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	W = j
	X = aE
	w = aD
D:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y + 1
	Z = w + Y<<3
	*(*int32)(unsafe.Add(a, uint32(Z))) = W
	aF = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*uint16)(unsafe.Add(a, uint32(Z)+4)) = uint16(aF)
	aa = w
	goto u
A:
	W = o
	X = U
	w = v
	goto D
B:
	base.MemoryCopy(m, V, o+16, i)
	goto C
}
func Fn6569(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ez, k, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, aq, eL, aG int32
	var aH, aI, eM, b, bp, aJ, bq, a1, eN, br, eO, bs, aK, bt, eP, eQ int32
	var bu, bv, bw, bx, eR, by, bz, a2, C, bA, a3, bB, D, bC, a4, bD int32
	var a5, bE, bF, bG, bH, bI, a6, bJ, bK, bL, bM, bN, bO, bP, bQ, a7 int32
	var a8, bR, bS, bT, aL, bU, a9, eS, bV, eT, bW, bX, bY, eU, eV, bZ int32
	var b0, b1, b2, eW, b3, b4, ba, E, b5, bb, b6, F, b7, bc, b8, bd int32
	var b9, ca, cb, cc, cd, be, ce, cf, cg, ch, ci, cj, ck, cl, bf, bg int32
	var cm, cn, eX, ar, I, eY, aM, eZ, e0, e1, co, e2 int32
	var G, e3, e4, e5, e6, e7, e8, e9, fa, J, l, fb, fc, y, bh, cp int64
	var e, cq, c, K, fd, L, g, N, n, fe, A, ff, O, P, o, fg int64
	var fh, Q, p, fi, aN, R, q, fj, fk, as, S, r, cr, cs, i, fl int64
	var fm, ct, cu, cv, cw, cx, cy, fn, fo, at, cz, cA, cB, cC, T, fp int64
	var fq, cD, cE, cF, cG, U, cH, cI, cJ, cK, fr, fs, cL, cM, cN, cO int64
	var V, W, cP, cQ, cR, cS, ft, fu, fv, cT, cU, X, cV, cW, cX, cY int64
	var cZ, c0, Y, fw, fx, fy, c1, c2, c3, c4, fz, fA, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, bi, Z, aO, fB, au int64
	var dk, fC, fD, dl, bj, fE, aP, fF, dm, dn, fG, av, do, fH, fI, dp int64
	var dq, fJ, aw, fK, dr, fL, ds, fM, aQ, fN, fO, ax, fP, fQ, fR, aR int64
	var fS, fT, aS, fU, fV, ay, fW, fX, fY, aT, fZ, f0, dt, bk, f1, f2 int64
	var f3, f4, f5, f6, f7, f8, H, f9, ga, gb, gc, gd, ge, gf, gg, gh int64
	var gi, gj, gk, aa, s, gl, gm, z, bl, du, f, dv, d, ab, gn, ac int64
	var h, ad, t, gp, B, gq, ae, af, u, gr, gs, ag, v, gt, aU, ah int64
	var w, gu, gv, az, ai, x, dw, dx, j, gw, gx, dy, dz, dA, dB, dC int64
	var dD, gy, gz, aA, dE, dF, dG, dH, aj, gA, gB, dI, dJ, dK, dL, ak int64
	var dM, dN, dO, dP, gC, gD, dQ, dR, dS, dT, al, am, dU, dV, dW, dX int64
	var gE, gF, gG, dY, dZ, an, d0, d1, d2, d3, d4, d5, ao, gH, gI, gJ int64
	var d6, d7, d8, d9, gK, gL, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, bm, ap, aV, gM, aB, ep, gN, gO, eq, bn, gP int64
	var aW, gQ, er, es, gR, aC, et, gS, gT, eu, ev, gU, aD, gV, ew, gW int64
	var ex, gX, aX, gY, gZ, aE, g0, g1, g2, aY, g3, g4, aZ, g5, g6, aF int64
	var g7, g8, g9, a0, ha, hb, ey, bo, hc, hd, he, hf, hg, hh, hi, hj int64
	ez = m.G0
	k = ez - 32
	m.G0 = k
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 24
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 20
	*(*int32)(unsafe.Add(a, uint32(k))) = k + 28
	eB = Fn9560(m, eA, 8514385, k)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB == -1 {
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if eF != 32 {
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if eI != 32 {
		goto e
	}
	aq = Fn9463(m)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(aq))) = 94489280513
	aG = aq + 16
	aH = *(*int32)(unsafe.Add(a, uint32(k)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+24))
	eM = m.G0
	b = eM - 192
	m.G0 = b
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	e3 = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e3
	e4 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e4
	e5 = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e5
	e6 = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(aI)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fa
	bp = 0
	aJ = bp
	bq = bp
f:
	a1 = b + 128 + aJ
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	br = b - -64 + aJ
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	bs = eN - (bq + eO)
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(bs)
	aK = 1
	bt = a1 + aK
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(br+aK))))
	bu = 8
	bv = eP - (eQ + int32(uint32(bs)>>(uint(bu)%32))&aK)
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(bv)
	bw = aJ + 2
	if bw != 64 {
		aJ = bw
		bq = int32(uint32(bv)>>(uint(bu)%32)) & aK
		goto f
	}
	bx = b + 128
	eR = *(*int32)(unsafe.Add(a, uint32(b+188)))
	J = base.I64_extend_i32_u(int32(uint32(eR) >> 3))
	l = -683901
	fb = int64(*(*uint16)(unsafe.Add(a, uint32(b+170))))
	by = b + 172
	fc = int64(*(*uint8)(unsafe.Add(a, uint32(by))))
	y = 16
	bh = 2031616
	cp = J*l + (fb | fc<<(uint(y)%64)&bh)
	e = -1048576
	cq = cp - e
	c = 21
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	a2 = 5
	C = 2097151
	K = cq>>(uint(c)%64) + base.I64_extend_i32_u(int32(uint32(bz)>>(uint(a2)%32))&C)
	bA = b + 177
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(bA))))
	L = 7
	g = 2097151
	N = int64(uint64(fd)>>(uint(L)%64)) & g
	n = -997805
	a3 = b + 151
	bB = *(*int32)(unsafe.Add(a, uint32(a3)))
	D = 24
	bC = b + 155
	fe = int64(*(*uint8)(unsafe.Add(a, uint32(bC))))
	A = 8
	a4 = b + 156
	ff = int64(*(*uint8)(unsafe.Add(a, uint32(a4))))
	O = 2
	bD = *(*int32)(unsafe.Add(a, uint32(b+180)))
	a5 = 4
	P = base.I64_extend_i32_u(int32(uint32(bD)>>(uint(a5)%32)) & C)
	o = 654183
	fg = int64(*(*uint8)(unsafe.Add(a, uint32(b+176))))
	fh = int64(*(*uint8)(unsafe.Add(a, uint32(bA))))
	Q = int64(uint64(base.I64_extend_i32_u(int32(uint32(bz)>>(uint(D)%32)))|fg<<(uint(A)%64)|fh<<(uint(y)%64))>>(uint(O)%64)) & g
	p = 136657
	bE = b + 185
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(bE))))
	aN = 6
	R = int64(uint64(fi)>>(uint(aN)%64)) & g
	q = 666643
	fj = int64(*(*uint8)(unsafe.Add(a, uint32(b+184))))
	fk = int64(*(*uint8)(unsafe.Add(a, uint32(bE))))
	as = 1
	S = int64(uint64(base.I64_extend_i32_u(int32(uint32(bD)>>(uint(D)%32)))|fj<<(uint(A)%64)|fk<<(uint(y)%64))>>(uint(as)%64)) & g
	r = 470296
	cr = N*n + int64(uint64(base.I64_extend_i32_u(int32(uint32(bB)>>(uint(D)%32)))|fe<<(uint(A)%64)|ff<<(uint(y)%64))>>(uint(O)%64))&g + P*o + Q*p + R*q + S*r
	cs = cr - e
	i = -2097152
	bF = b + 149
	fl = int64(*(*uint16)(unsafe.Add(a, uint32(bF))))
	fm = int64(*(*uint8)(unsafe.Add(a, uint32(a3))))
	ct = N*r + (fl | fm<<(uint(y)%64)&bh) + P*q + Q*o
	cu = ct - e
	cv = base.I64_extend_i32_u(int32(uint32(bB)>>(uint(a2)%32))&C) + N*o + P*r + Q*n + S*q + int64(uint64(cu)>>(uint(c)%64))
	cw = cv - e
	cx = K*l + cr - cs&i + cw>>(uint(c)%64)
	cy = cx - e
	bG = b + 164
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	fn = int64(*(*uint8)(unsafe.Add(a, uint32(b+168))))
	fo = int64(*(*uint8)(unsafe.Add(a, uint32(b+169))))
	at = 3
	bI = 6
	cz = base.I64_extend_i32_u(int32(uint32(bH)>>(uint(bI)%32))&C) + J*n + R*p + S*l
	cA = cz - e
	cB = J*p + int64(uint64(base.I64_extend_i32_u(int32(uint32(bH)>>(uint(D)%32)))|fn<<(uint(A)%64)|fo<<(uint(y)%64))>>(uint(at)%64)) + R*l + cA>>(uint(c)%64)
	cC = cB - e
	T = cp - cq&i + cC>>(uint(c)%64)
	a6 = b + 143
	bJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	bK = b + 147
	fp = int64(*(*uint8)(unsafe.Add(a, uint32(bK))))
	bL = b + 148
	fq = int64(*(*uint8)(unsafe.Add(a, uint32(bL))))
	cD = base.I64_extend_i32_u(int32(uint32(bJ)>>(uint(bI)%32))&C) + Q*q
	cE = cD - e
	cF = N*q + int64(uint64(base.I64_extend_i32_u(int32(uint32(bJ)>>(uint(D)%32)))|fp<<(uint(A)%64)|fq<<(uint(y)%64))>>(uint(at)%64)) + Q*r + int64(uint64(cE)>>(uint(c)%64))
	cG = cF - e
	U = cB - cC&i
	cH = ct - cu&17592183947264 + int64(uint64(cG)>>(uint(c)%64)) + K*n + T*p + U*l
	cI = cH - e
	cJ = cv + K*p - cw&i + T*l + cI>>(uint(c)%64)
	cK = cJ - e
	bM = b + 159
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	fr = int64(*(*uint8)(unsafe.Add(a, uint32(b+163))))
	fs = int64(*(*uint8)(unsafe.Add(a, uint32(bG))))
	cL = base.I64_extend_i32_u(int32(uint32(bN)>>(uint(a5)%32))&C) + N*l + P*p + J*r + R*o + S*n
	cM = cL - e
	cN = P*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(bN)>>(uint(D)%32)))|fr<<(uint(A)%64)|fs<<(uint(y)%64))>>(uint(as)%64))&g + J*o + R*n + S*p + cM>>(uint(c)%64)
	cO = cN - e
	V = cz - cA&i + cO>>(uint(c)%64)
	W = cN - cO&i
	cP = cD - cE&8796090925056 + K*r + T*o + U*n + V*p + W*l
	cQ = cP - e
	cR = cF - cG&9223372036852678656 + K*o + T*n + U*p + V*l + cQ>>(uint(c)%64)
	cS = cR - e
	bO = b + 138
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = b + 142
	ft = int64(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	fu = int64(*(*uint8)(unsafe.Add(a, uint32(a6))))
	fv = int64(*(*uint32)(unsafe.Add(a, uint32(a4))))
	cT = N*p + int64(uint64(fv)>>(uint(L)%64))&g + P*n + Q*l + J*q + R*r + S*o + cs>>(uint(c)%64)
	cU = cT - e
	X = cL - cM&i + cU>>(uint(c)%64)
	cV = base.I64_extend_i32_u(int32(uint32(bP)>>(uint(a5)%32))&C) + T*q + U*r + V*o + W*n + X*p
	cW = cV - e
	cX = K*q + int64(uint64(base.I64_extend_i32_u(int32(uint32(bP)>>(uint(D)%32)))|ft<<(uint(A)%64)|fu<<(uint(y)%64))>>(uint(as)%64))&g + T*r + U*o + V*n + W*p + X*l + cW>>(uint(c)%64)
	cY = cX - e
	cZ = cT - cU&i + cy>>(uint(c)%64)
	c0 = cZ - e
	Y = c0 >> (uint(c) % 64)
	a7 = b + 135
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(a7))))
	a8 = b + 130
	bR = *(*int32)(unsafe.Add(a, uint32(a8)))
	bS = b + 134
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(bS))))
	fy = int64(*(*uint8)(unsafe.Add(a, uint32(a7))))
	c1 = V*q + int64(uint64(base.I64_extend_i32_u(int32(uint32(bR)>>(uint(D)%32)))|fx<<(uint(A)%64)|fy<<(uint(y)%64))>>(uint(O)%64))&g + W*r + X*o
	c2 = c1 - e
	c3 = U*q + int64(uint64(fw)>>(uint(L)%64))&g + V*r + W*o + X*n + c2>>(uint(c)%64)
	c4 = c3 - e
	fz = int64(*(*uint16)(unsafe.Add(a, uint32(bx))))
	fA = int64(*(*uint8)(unsafe.Add(a, uint32(a8))))
	c5 = X*q + (fz | fA<<(uint(y)%64)&bh)
	c6 = c5 - e
	c7 = base.I64_extend_i32_u(int32(uint32(bR)>>(uint(a2)%32))&C) + W*q + X*r + c6>>(uint(c)%64)
	c8 = c7 - e
	c9 = c5 - c6&i + Y*q
	da = Y*r + c7 - c8&i + c9>>(uint(c)%64)
	db = Y*o + c1 - c2&i + c8>>(uint(c)%64) + da>>(uint(c)%64)
	dc = c3 + Y*n - c4&i + db>>(uint(c)%64)
	dd = Y*p + cV - cW&i + c4>>(uint(c)%64) + dc>>(uint(c)%64)
	de = cX + Y*l - cY&i + dd>>(uint(c)%64)
	df = cP - cQ&i + cY>>(uint(c)%64) + de>>(uint(c)%64)
	dg = cR - cS&i + df>>(uint(c)%64)
	dh = cH - cI&i + cS>>(uint(c)%64) + dg>>(uint(c)%64)
	di = cJ - cK&i + dh>>(uint(c)%64)
	dj = cx - cy&i + cK>>(uint(c)%64) + di>>(uint(c)%64)
	bi = dj>>(uint(c)%64) + (cZ - c0&i)
	Z = bi >> (uint(c) % 64)
	aO = Z*q + c9&g
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(aO)
	fB = int64(uint64(aO) >> (uint(A) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+129))) = uint8(fB)
	au = Z*r + da&g + aO>>(uint(c)%64)
	dk = 11
	fC = int64(uint64(au) >> (uint(dk) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+132))) = uint8(fC)
	fD = int64(uint64(au) >> (uint(at) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+131))) = uint8(fD)
	dl = 31
	bj = 5
	fE = int64(uint64(aO)>>(uint(y)%64))&dl | au<<(uint(bj)%64)
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(fE)
	aP = Z*o + db&g + au>>(uint(c)%64)
	fF = int64(uint64(aP) >> (uint(aN) % 64))
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(fF)
	dm = 1572864
	dn = 19
	fG = aP<<(uint(O)%64) | int64(uint64(au&dm)>>(uint(dn)%64))
	*(*uint8)(unsafe.Add(a, uint32(b+133))) = uint8(fG)
	av = Z*n + dc&g + aP>>(uint(c)%64)
	do = 9
	fH = int64(uint64(av) >> (uint(do) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+137))) = uint8(fH)
	fI = int64(uint64(av) >> (uint(as) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+136))) = uint8(fI)
	dp = 2080768
	dq = 14
	fJ = av<<(uint(L)%64) | int64(uint64(aP&dp)>>(uint(dq)%64))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(fJ)
	aw = Z*p + dd&g + av>>(uint(c)%64)
	fK = int64(uint64(aw) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b+140))) = uint8(fK)
	dr = 4
	fL = int64(uint64(aw) >> (uint(dr) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+139))) = uint8(fL)
	ds = 17
	fM = aw<<(uint(dr)%64) | int64(uint64(av&1966080)>>(uint(ds)%64))
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(fM)
	aQ = Z*l + de&g + aw>>(uint(c)%64)
	fN = int64(uint64(aQ) >> (uint(L) % 64))
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(fN)
	fO = aQ<<(uint(as)%64) | int64(uint64(aw&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b+141))) = uint8(fO)
	ax = df&g + aQ>>(uint(c)%64)
	fP = int64(uint64(ax) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(b+145))) = uint8(fP)
	fQ = int64(uint64(ax) >> (uint(O) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+144))) = uint8(fQ)
	fR = ax<<(uint(aN)%64) | int64(uint64(aQ&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(fR)
	aR = dg&g + ax>>(uint(c)%64)
	fS = int64(uint64(aR) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(fS)
	fT = int64(uint64(aR) >> (uint(bj) % 64))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(fT)
	aS = dh&g + aR>>(uint(c)%64)
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(aS)
	fU = aR<<(uint(at)%64) | int64(uint64(ax&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(b+146))) = uint8(fU)
	fV = int64(uint64(aS) >> (uint(A) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+150))) = uint8(fV)
	ay = di&g + aS>>(uint(c)%64)
	fW = int64(uint64(ay) >> (uint(dk) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+153))) = uint8(fW)
	fX = int64(uint64(ay) >> (uint(at) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+152))) = uint8(fX)
	fY = int64(uint64(aS)>>(uint(y)%64))&dl | ay<<(uint(bj)%64)
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(fY)
	aT = dj&g + ay>>(uint(c)%64)
	fZ = int64(uint64(aT) >> (uint(aN) % 64))
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(fZ)
	f0 = aT<<(uint(O)%64) | int64(uint64(ay&dm)>>(uint(dn)%64))
	*(*uint8)(unsafe.Add(a, uint32(b+154))) = uint8(f0)
	dt = aT >> (uint(c) % 64)
	bk = dt + bi&g
	f1 = int64(uint64(bk) >> (uint(ds) % 64))
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(f1)
	f2 = int64(uint64(bk) >> (uint(do) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+158))) = uint8(f2)
	f3 = bk<<(uint(L)%64) | int64(uint64(aT&dp)>>(uint(dq)%64))
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(f3)
	f4 = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(dt)+base.I32_wrap_i64(bi)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(b+157))) = uint8(f4)
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = f8
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	f9 = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(aH)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	bT = 0
	aL = bT
	bU = bT
g:
	a9 = b - -64 + aL
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	bV = b + aL
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	bW = bU + eS + eT
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(bW)
	bX = 1
	bY = a9 + bX
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bV+bX))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	bZ = 8
	b0 = eU + (eV + int32(uint32(bW)>>(uint(bZ)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(b0)
	b1 = aL + 2
	if 32 != b1 {
		aL = b1
		bU = int32(uint32(b0) >> (uint(bZ) % 32))
		goto g
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gk
	b2 = b + 128
	eW = *(*int32)(unsafe.Add(a, uint32(b+188)))
	aa = base.I64_extend_i32_u(int32(uint32(eW) >> 3))
	s = -683901
	gl = int64(*(*uint16)(unsafe.Add(a, uint32(b+170))))
	b3 = b + 172
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(b3))))
	z = 16
	bl = 2031616
	du = aa*s + (gl | gm<<(uint(z)%64)&bl)
	f = -1048576
	dv = du - f
	d = 21
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ba = 5
	E = 2097151
	ab = dv>>(uint(d)%64) + base.I64_extend_i32_u(int32(uint32(b4)>>(uint(ba)%32))&E)
	b5 = b + 177
	gn = int64(*(*uint32)(unsafe.Add(a, uint32(b5))))
	ac = 7
	h = 2097151
	ad = int64(uint64(gn)>>(uint(ac)%64)) & h
	t = -997805
	bb = b + 151
	b6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	F = 24
	b7 = b + 155
	gp = int64(*(*uint8)(unsafe.Add(a, uint32(b7))))
	B = 8
	bc = b + 156
	gq = int64(*(*uint8)(unsafe.Add(a, uint32(bc))))
	ae = 2
	b8 = *(*int32)(unsafe.Add(a, uint32(b+180)))
	bd = 4
	af = base.I64_extend_i32_u(int32(uint32(b8)>>(uint(bd)%32)) & E)
	u = 654183
	gr = int64(*(*uint8)(unsafe.Add(a, uint32(b+176))))
	gs = int64(*(*uint8)(unsafe.Add(a, uint32(b5))))
	ag = int64(uint64(base.I64_extend_i32_u(int32(uint32(b4)>>(uint(F)%32)))|gr<<(uint(B)%64)|gs<<(uint(z)%64))>>(uint(ae)%64)) & h
	v = 136657
	b9 = b + 185
	gt = int64(*(*uint32)(unsafe.Add(a, uint32(b9))))
	aU = 6
	ah = int64(uint64(gt)>>(uint(aU)%64)) & h
	w = 666643
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(b+184))))
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(b9))))
	az = 1
	ai = int64(uint64(base.I64_extend_i32_u(int32(uint32(b8)>>(uint(F)%32)))|gu<<(uint(B)%64)|gv<<(uint(z)%64))>>(uint(az)%64)) & h
	x = 470296
	dw = ad*t + int64(uint64(base.I64_extend_i32_u(int32(uint32(b6)>>(uint(F)%32)))|gp<<(uint(B)%64)|gq<<(uint(z)%64))>>(uint(ae)%64))&h + af*u + ag*v + ah*w + ai*x
	dx = dw - f
	j = -2097152
	ca = b + 149
	gw = int64(*(*uint16)(unsafe.Add(a, uint32(ca))))
	gx = int64(*(*uint8)(unsafe.Add(a, uint32(bb))))
	dy = ad*x + (gw | gx<<(uint(z)%64)&bl) + af*w + ag*u
	dz = dy - f
	dA = base.I64_extend_i32_u(int32(uint32(b6)>>(uint(ba)%32))&E) + ad*u + af*x + ag*t + ai*w + int64(uint64(dz)>>(uint(d)%64))
	dB = dA - f
	dC = ab*s + dw - dx&j + dB>>(uint(d)%64)
	dD = dC - f
	cb = b + 164
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(b+168))))
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(b+169))))
	aA = 3
	cd = 6
	dE = base.I64_extend_i32_u(int32(uint32(cc)>>(uint(cd)%32))&E) + aa*t + ah*v + ai*s
	dF = dE - f
	dG = aa*v + int64(uint64(base.I64_extend_i32_u(int32(uint32(cc)>>(uint(F)%32)))|gy<<(uint(B)%64)|gz<<(uint(z)%64))>>(uint(aA)%64)) + ah*s + dF>>(uint(d)%64)
	dH = dG - f
	aj = du - dv&j + dH>>(uint(d)%64)
	be = b + 143
	ce = *(*int32)(unsafe.Add(a, uint32(be)))
	cf = b + 147
	gA = int64(*(*uint8)(unsafe.Add(a, uint32(cf))))
	cg = b + 148
	gB = int64(*(*uint8)(unsafe.Add(a, uint32(cg))))
	dI = base.I64_extend_i32_u(int32(uint32(ce)>>(uint(cd)%32))&E) + ag*w
	dJ = dI - f
	dK = ad*w + int64(uint64(base.I64_extend_i32_u(int32(uint32(ce)>>(uint(F)%32)))|gA<<(uint(B)%64)|gB<<(uint(z)%64))>>(uint(aA)%64)) + ag*x + int64(uint64(dJ)>>(uint(d)%64))
	dL = dK - f
	ak = dG - dH&j
	dM = dy - dz&17592183947264 + int64(uint64(dL)>>(uint(d)%64)) + ab*t + aj*v + ak*s
	dN = dM - f
	dO = dA + ab*v - dB&j + aj*s + dN>>(uint(d)%64)
	dP = dO - f
	ch = b + 159
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(b+163))))
	gD = int64(*(*uint8)(unsafe.Add(a, uint32(cb))))
	dQ = base.I64_extend_i32_u(int32(uint32(ci)>>(uint(bd)%32))&E) + ad*s + af*v + aa*x + ah*u + ai*t
	dR = dQ - f
	dS = af*s + int64(uint64(base.I64_extend_i32_u(int32(uint32(ci)>>(uint(F)%32)))|gC<<(uint(B)%64)|gD<<(uint(z)%64))>>(uint(az)%64))&h + aa*u + ah*t + ai*v + dR>>(uint(d)%64)
	dT = dS - f
	al = dE - dF&j + dT>>(uint(d)%64)
	am = dS - dT&j
	dU = dI - dJ&8796090925056 + ab*x + aj*u + ak*t + al*v + am*s
	dV = dU - f
	dW = dK - dL&9223372036852678656 + ab*u + aj*t + ak*v + al*s + dV>>(uint(d)%64)
	dX = dW - f
	cj = b + 138
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = b + 142
	gE = int64(*(*uint8)(unsafe.Add(a, uint32(cl))))
	gF = int64(*(*uint8)(unsafe.Add(a, uint32(be))))
	gG = int64(*(*uint32)(unsafe.Add(a, uint32(bc))))
	dY = ad*v + int64(uint64(gG)>>(uint(ac)%64))&h + af*t + ag*s + aa*w + ah*x + ai*u + dx>>(uint(d)%64)
	dZ = dY - f
	an = dQ - dR&j + dZ>>(uint(d)%64)
	d0 = base.I64_extend_i32_u(int32(uint32(ck)>>(uint(bd)%32))&E) + aj*w + ak*x + al*u + am*t + an*v
	d1 = d0 - f
	d2 = ab*w + int64(uint64(base.I64_extend_i32_u(int32(uint32(ck)>>(uint(F)%32)))|gE<<(uint(B)%64)|gF<<(uint(z)%64))>>(uint(az)%64))&h + aj*x + ak*u + al*t + am*v + an*s + d1>>(uint(d)%64)
	d3 = d2 - f
	d4 = dY - dZ&j + dD>>(uint(d)%64)
	d5 = d4 - f
	ao = d5 >> (uint(d) % 64)
	bf = b + 135
	gH = int64(*(*uint32)(unsafe.Add(a, uint32(bf))))
	bg = b + 130
	cm = *(*int32)(unsafe.Add(a, uint32(bg)))
	cn = b + 134
	gI = int64(*(*uint8)(unsafe.Add(a, uint32(cn))))
	gJ = int64(*(*uint8)(unsafe.Add(a, uint32(bf))))
	d6 = al*w + int64(uint64(base.I64_extend_i32_u(int32(uint32(cm)>>(uint(F)%32)))|gI<<(uint(B)%64)|gJ<<(uint(z)%64))>>(uint(ae)%64))&h + am*x + an*u
	d7 = d6 - f
	d8 = ak*w + int64(uint64(gH)>>(uint(ac)%64))&h + al*x + am*u + an*t + d7>>(uint(d)%64)
	d9 = d8 - f
	gK = int64(*(*uint16)(unsafe.Add(a, uint32(b2))))
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(bg))))
	ea = an*w + (gK | gL<<(uint(z)%64)&bl)
	eb = ea - f
	ec = base.I64_extend_i32_u(int32(uint32(cm)>>(uint(ba)%32))&E) + am*w + an*x + eb>>(uint(d)%64)
	ed = ec - f
	ee = ea - eb&j + ao*w
	ef = ao*x + ec - ed&j + ee>>(uint(d)%64)
	eg = ao*u + d6 - d7&j + ed>>(uint(d)%64) + ef>>(uint(d)%64)
	eh = d8 + ao*t - d9&j + eg>>(uint(d)%64)
	ei = ao*v + d0 - d1&j + d9>>(uint(d)%64) + eh>>(uint(d)%64)
	ej = d2 + ao*s - d3&j + ei>>(uint(d)%64)
	ek = dU - dV&j + d3>>(uint(d)%64) + ej>>(uint(d)%64)
	el = dW - dX&j + ek>>(uint(d)%64)
	em = dM - dN&j + dX>>(uint(d)%64) + el>>(uint(d)%64)
	en = dO - dP&j + em>>(uint(d)%64)
	eo = dC - dD&j + dP>>(uint(d)%64) + en>>(uint(d)%64)
	bm = eo>>(uint(d)%64) + (d4 - d5&j)
	ap = bm >> (uint(d) % 64)
	aV = ap*w + ee&h
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(aV)
	gM = int64(uint64(aV) >> (uint(B) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+129))) = uint8(gM)
	aB = ap*x + ef&h + aV>>(uint(d)%64)
	ep = 11
	gN = int64(uint64(aB) >> (uint(ep) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+132))) = uint8(gN)
	gO = int64(uint64(aB) >> (uint(aA) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+131))) = uint8(gO)
	eq = 31
	bn = 5
	gP = int64(uint64(aV)>>(uint(z)%64))&eq | aB<<(uint(bn)%64)
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(gP)
	aW = ap*u + eg&h + aB>>(uint(d)%64)
	gQ = int64(uint64(aW) >> (uint(aU) % 64))
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(gQ)
	er = 1572864
	es = 19
	gR = aW<<(uint(ae)%64) | int64(uint64(aB&er)>>(uint(es)%64))
	*(*uint8)(unsafe.Add(a, uint32(b+133))) = uint8(gR)
	aC = ap*t + eh&h + aW>>(uint(d)%64)
	et = 9
	gS = int64(uint64(aC) >> (uint(et) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+137))) = uint8(gS)
	gT = int64(uint64(aC) >> (uint(az) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+136))) = uint8(gT)
	eu = 2080768
	ev = 14
	gU = aC<<(uint(ac)%64) | int64(uint64(aW&eu)>>(uint(ev)%64))
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(gU)
	aD = ap*v + ei&h + aC>>(uint(d)%64)
	gV = int64(uint64(aD) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b+140))) = uint8(gV)
	ew = 4
	gW = int64(uint64(aD) >> (uint(ew) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+139))) = uint8(gW)
	ex = 17
	gX = aD<<(uint(ew)%64) | int64(uint64(aC&1966080)>>(uint(ex)%64))
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(gX)
	aX = ap*s + ej&h + aD>>(uint(d)%64)
	gY = int64(uint64(aX) >> (uint(ac) % 64))
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(gY)
	gZ = aX<<(uint(az)%64) | int64(uint64(aD&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b+141))) = uint8(gZ)
	aE = ek&h + aX>>(uint(d)%64)
	g0 = int64(uint64(aE) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(b+145))) = uint8(g0)
	g1 = int64(uint64(aE) >> (uint(ae) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+144))) = uint8(g1)
	g2 = aE<<(uint(aU)%64) | int64(uint64(aX&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(g2)
	aY = el&h + aE>>(uint(d)%64)
	g3 = int64(uint64(aY) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(g3)
	g4 = int64(uint64(aY) >> (uint(bn) % 64))
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(g4)
	aZ = em&h + aY>>(uint(d)%64)
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(aZ)
	g5 = aY<<(uint(aA)%64) | int64(uint64(aE&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(b+146))) = uint8(g5)
	g6 = int64(uint64(aZ) >> (uint(B) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+150))) = uint8(g6)
	aF = en&h + aZ>>(uint(d)%64)
	g7 = int64(uint64(aF) >> (uint(ep) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+153))) = uint8(g7)
	g8 = int64(uint64(aF) >> (uint(aA) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+152))) = uint8(g8)
	g9 = int64(uint64(aZ)>>(uint(z)%64))&eq | aF<<(uint(bn)%64)
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(g9)
	a0 = eo&h + aF>>(uint(d)%64)
	ha = int64(uint64(a0) >> (uint(aU) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(ha)
	hb = a0<<(uint(ae)%64) | int64(uint64(aF&er)>>(uint(es)%64))
	*(*uint8)(unsafe.Add(a, uint32(b+154))) = uint8(hb)
	ey = a0 >> (uint(d) % 64)
	bo = ey + bm&h
	hc = int64(uint64(bo) >> (uint(ex) % 64))
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(hc)
	hd = int64(uint64(bo) >> (uint(et) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+158))) = uint8(hd)
	he = bo<<(uint(ac)%64) | int64(uint64(a0&eu)>>(uint(ev)%64))
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(he)
	hf = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(ey)+base.I32_wrap_i64(bm)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(b+157))) = uint8(hf)
	hg = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(aG)+24)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(aG))) = hj
	eX = m.G0
	ar = eX - 16
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b + 128
	I = 0
h:
	eY = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(eY+I))) = uint8(aM)
	eZ = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*uint8)(unsafe.Add(a, uint32(eZ+I+1))) = uint8(aM)
	e0 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*uint8)(unsafe.Add(a, uint32(e0+I+2))) = uint8(aM)
	e1 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*uint8)(unsafe.Add(a, uint32(e1+I+3))) = uint8(aM)
	co = I + 4
	if 64 != co {
		I = co
		goto h
	}
	m.G0 = b + 192
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aq)+48)) = uint8(e2)
b:
	m.G0 = k + 32
	return
a:
	return
c:
	eD = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn6476(m, eD)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto b
d:
	eG = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn9536(m, eG, 1, 8748625, 0)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto b
e:
	eJ = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn9536(m, eJ, 2, 8748625, 0)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, aV, b, aW, w, aX, N, q, x, aY, O, aZ, a0, P, r, Q int32
	var a1, n, o, R, a2, y, S, T, a3, U, a4, V, W, X, s, Y int32
	var t, Z, aa, ab, ac, ad, ae, c, d, af, ag, ah, ai, aj, ak, al int32
	var am, z, f, j, a5, an, A, ao, ap, aq, ar, as, e, g, at, k int32
	var p, au, av, aw, B, a6, ax, ay, az, aA, a7, C, D, h, i, aB int32
	var a8, E, aC, aD, a9, aE, F, aF, ba, aG, aH, bb, aI, aJ, bc, bd int32
	var aK, be, l, aL, bf, bg, G, H, bh, aM, I, aN, u, v, bi, aO int32
	var bj, bk, aP, J, aQ, K, L, aR, bl, bm, aS int32
	var aT, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	_ = bf
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9485(m, (aU-int32(uint32(aV^-1)>>30)&1)<<4 - -64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	w = b + 16
	Fn11593(m, w, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = N
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == N {
		goto b
	}
	x = b + 48
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aY&2 == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if O == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[80]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+O)))
	P = a0
m:
	r = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = r + q<<4
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a1 != 1 {
		goto n
	}
	X = q & 3
	if X != 0 {
		goto o
	}
	ad = x
	ae = r
p:
	if uint32((q-1)&268435455) < 3 {
		goto b
	}
	c = ad
	d = ae
q:
	bp = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bq
	af = 24
	br = *(*int64)(unsafe.Add(a, uint32(d+af)))
	*(*int64)(unsafe.Add(a, uint32(c+af))) = br
	ag = 16
	bs = *(*int64)(unsafe.Add(a, uint32(d+ag)))
	*(*int64)(unsafe.Add(a, uint32(c+ag))) = bs
	ah = 40
	bt = *(*int64)(unsafe.Add(a, uint32(d+ah)))
	*(*int64)(unsafe.Add(a, uint32(c+ah))) = bt
	ai = 32
	bu = *(*int64)(unsafe.Add(a, uint32(d+ai)))
	*(*int64)(unsafe.Add(a, uint32(c+ai))) = bu
	aj = 48
	bv = *(*int64)(unsafe.Add(a, uint32(d+aj)))
	*(*int64)(unsafe.Add(a, uint32(c+aj))) = bv
	ak = 56
	bw = *(*int64)(unsafe.Add(a, uint32(d+ak)))
	*(*int64)(unsafe.Add(a, uint32(c+ak))) = bw
	al = -64
	am = d - al
	if am != Q {
		c = c - al
		d = am
		goto q
	}
b:
	if l1 == 0 {
		goto f
	}
	if l2 == 0 {
		goto f
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	f = *(*int32)(unsafe.Add(a, uint32(l1-16)))
	if z < f {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -4294967296
	if f == 0 {
		goto g
	}
	k = z
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	au = f << 4
	av = 16
	aw = au - av
	if aw&av != 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	ay = 16
	az = p + ay
	aA = k + ay
	if ax&65280 == 0 {
		C = aA
		D = az
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a7 + 1
	C = aA
	D = az
i:
	if aw == 0 {
		goto g
	}
	h = C
	i = D
t:
	aB = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(i+aB)))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = 8
	aD = *(*int32)(unsafe.Add(a, uint32(i+aC)))
	*(*int32)(unsafe.Add(a, uint32(h+aC))) = aD
	*(*int32)(unsafe.Add(a, uint32(h+aB))) = a8
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if aD&65280 != 0 {
		goto u
	}
v:
	aE = 16
	F = *(*int32)(unsafe.Add(a, uint32(i+aE)))
	aF = 20
	ba = *(*int32)(unsafe.Add(a, uint32(i+aF)))
	aG = 24
	aH = *(*int32)(unsafe.Add(a, uint32(i+aG)))
	*(*int32)(unsafe.Add(a, uint32(h+aG))) = aH
	*(*int32)(unsafe.Add(a, uint32(h+aF))) = ba
	*(*int32)(unsafe.Add(a, uint32(h+aE))) = F
	if aH&65280 != 0 {
		goto w
	}
x:
	aI = 32
	aJ = i + aI
	if aJ != p+au {
		h = h + aI
		i = aJ
		goto t
	}
g:
	bc = *(*int32)(unsafe.Add(a, _consts[81]))
	if l0 != bc {
		goto j
	}
c:
	return w
a:
	return 0
e:
	P = l0 + 32
	goto m
n:
	n = x
	o = r
y:
	R = 4
	a2 = *(*int32)(unsafe.Add(a, uint32(o+R)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	S = 8
	T = *(*int32)(unsafe.Add(a, uint32(o+S)))
	*(*int32)(unsafe.Add(a, uint32(n+S))) = T
	*(*int32)(unsafe.Add(a, uint32(n+R))) = a2
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	if T&65280 != 0 {
		goto z
	}
A:
	U = 12
	a4 = *(*int32)(unsafe.Add(a, uint32(o+U)))
	*(*int32)(unsafe.Add(a, uint32(n+U))) = a4
	V = 16
	W = o + V
	if W != Q {
		n = n + V
		o = W
		goto y
	}
	goto b
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a3 + 1
	goto A
o:
	s = x
	Y = X
	t = r
B:
	bn = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(s))) = bo
	Z = 16
	aa = s + Z
	ab = t + Z
	ac = Y - 1
	if ac != 0 {
		s = aa
		Y = ac
		t = ab
		goto B
	}
	ad = aa
	ae = ab
	goto p
j:
	aK = l0 + 44
	be = *(*int32)(unsafe.Add(a, _consts[82]))
	l = *(*int32)(unsafe.Add(a, uint32(be)+304))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aL == 0 {
		goto C
	}
	G = aL
D:
	H = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(H+(bh|G)<<2)))
	if aM == -1 {
		goto E
	}
	I = aM + H
	aN = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aN == l {
		K = I
		goto k
	}
	u = I
	v = aN
F:
	bi = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bi != G {
		goto d
	}
	if v == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aO != bj {
		goto d
	}
	bk = Fn27942(m, v+16, l+16, aO)
	a = m.M
	if bk == 0 {
		K = u
		goto k
	}
d:
	aP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aP == -1 {
		goto G
	}
	J = aP + H
	aQ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aQ != l {
		u = J
		v = aQ
		goto F
	}
	K = J
k:
	L = K
l:
	aR = *(*int32)(unsafe.Add(a, uint32(L)))
	bl = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	bm = *(*int32)(unsafe.Add(a, _consts[81]))
	if bl != bm {
		goto H
	}
	aS = 0
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	bd = *(*int32)(unsafe.Add(a, _consts[81]))
	if l0 == bd {
		goto c
	}
	goto j
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	j = Fn9499(m, f, 16, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	an = f & 7
	if an != 0 {
		goto J
	}
	as = j
K:
	if uint32((f-1)&268435455) < 7 {
		k = j
		goto h
	}
	e = as
L:
	g = 1
	*(*int32)(unsafe.Add(a, uint32(e+120))) = g
	*(*int32)(unsafe.Add(a, uint32(e+104))) = g
	*(*int32)(unsafe.Add(a, uint32(e+88))) = g
	*(*int32)(unsafe.Add(a, uint32(e+72))) = g
	*(*int32)(unsafe.Add(a, uint32(e+56))) = g
	*(*int32)(unsafe.Add(a, uint32(e+40))) = g
	*(*int32)(unsafe.Add(a, uint32(e+24))) = g
	*(*int32)(unsafe.Add(a, uint32(e+8))) = g
	at = e + 128
	if at != j+f<<4 {
		e = at
		goto L
	}
	k = j
	goto h
J:
	A = j
	ao = an
M:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(A+8))) = ap
	aq = A + 16
	ar = ao - ap
	if ar != 0 {
		A = aq
		ao = ar
		goto M
	}
	as = aq
	goto K
s:
	C = k
	D = p
	goto i
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
	goto v
w:
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bb + 1
	goto x
C:
	bf = Fn11765(m, l)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	G = bg
	goto D
E:
	L = 0
	goto l
G:
	L = 0
	goto l
H:
	aS = aR
	goto I
}
func Fn7397(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, B, T, C, U, n, V, D, E, W, F, o, G, X, Y, t int32
	var u, v, w, Z, x, aa, f, c, H, ab, ac, b, ad, ae, I, j int32
	var J, g, d, y, h, K, L, af, ag, z, A, p, N, q, ah, O int32
	var e, P, ai, aj, ak, Q, al, am, an, ao, k, ap, aq, i, ar, R int32
	var as, at, l, r, au, S int32
	s = 0
	B = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != B {
		goto i
	}
	n = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V != 6 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if F != 0 {
		o = F
		goto d
	}
	x = 0
k:
	aa = m.G0
	f = aa - 32
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(x)+12))
	H = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(H-3) < uint32(c) {
		goto l
	}
	b = Fn9488(m, 4, c, 24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 39
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	I = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c<<(uint(I)%32) | I
	j = b + 16
	J = 1
	if c != 0 {
		goto m
	}
	q = J
n:
	ah = 39
	*(*uint16)(unsafe.Add(a, uint32(q+j))) = uint16(ah)
	O = 1
	e = q + O
	P = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(P+O) < uint32(e) {
		goto o
	}
	if uint64(base.I64_extend_i32_u(c)<<2|3-base.I64_extend_i32_u(e)) < 4097 {
		goto p
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if an&64 != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao != 1 {
		goto e
	}
	k = Fn9490(m, b, 1, e, 24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aq & -513
	l = k
b:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	r = l
f:
	m.G0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	au = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if au&64 != 0 {
		goto q
	}
	S = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	return
c:
	Fn9525(m, u, v, 0, w, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
i:
	C = 1
	Fn9524(m, C, C)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		t = s
		u = B
		v = s
		w = s
		goto c
	}
a:
	return
d:
	G = 16
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Y = Fn27955(m, o+G)
	a = m.M
	if X == Y {
		x = o
		goto k
	}
	t = n
	u = 9
	v = 1
	w = G
	goto c
j:
	D = 1
	E = Fn9542(m, n, D)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if E != 0 {
		o = E
		goto d
	}
	t = n
	u = 9
	v = D
	w = 16
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	Fn11873(m, 8539761, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[55]))
	r = ac
	goto f
m:
	g = 0
	d = J
s:
	y = g + (x + 16)
	h = Fn27861(m, 0, y, c-g)
	a = m.M
	if h < 0 {
		A = g
		p = d
		goto g
	}
	if 2 <= uint32(h) {
		goto t
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if K == 39 {
		goto u
	}
	z = d
v:
	*(*uint8)(unsafe.Add(a, uint32(z+j))) = uint8(K)
	A = g
	p = z + 1
g:
	N = A + 1
	if uint32(N) < uint32(c) {
		g = N
		d = p
		goto s
	}
	q = p
	goto n
t:
	if h != 0 {
		goto w
	}
x:
	A = g + h - 1
	p = h + d
	goto g
w:
	base.MemoryCopy(m, d+j, y, h)
	goto x
u:
	L = d + j
	af = 23591
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(af)
	ag = 39
	*(*uint8)(unsafe.Add(a, uint32(L+2))) = uint8(ag)
	z = d + 3
	goto v
o:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	Fn11873(m, 8539704, f+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aj&64 != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = ak - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto h
	}
	Fn9438(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
h:
	am = *(*int32)(unsafe.Add(a, _consts[55]))
	r = am
	goto f
p:
	l = b
	goto b
e:
	i = Fn9485(m, e&-8+24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	R = q + 2
	if R != 0 {
		goto y
	}
z:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if as&64 != 0 {
		l = i
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = at - 1
	l = i
	goto b
y:
	base.MemoryCopy(m, i+16, j, R)
	goto z
q:
	S = 6
	goto r
}
func Fn7414(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, I, b, u, v, J, w, K, L, n, N, O, P, Q, x, y int32
	var z, A, i, R, o, B, C, S, D, j, T, U, E, V, W, p int32
	var q, r, s, X, g, e, Y, Z, F, aa, ab, ac, ad, t, ae, c int32
	var af, G, ag, ah, ai, aj, ak, d, al, am, an, h, ao, ap, f, aq int32
	var H, ar, as, k int32
	l = 0
	I = m.G0
	b = I - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-3) <= 4294967293 {
		goto h
	}
	w = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 9 {
		goto i
	}
j:
	x = 1
	y = *(*int32)(unsafe.Add(a, _consts[74]))
	if y != 0 {
		goto k
	}
	z = 9
l:
	if y != 0 {
		goto m
	}
	A = 14
n:
	p = z
	q = w
	r = x
	s = A
d:
	Fn9525(m, p, r, 0, s, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	Fn9208(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t <= 0 {
		goto o
	}
	c = Fn9485(m, t&2147483640+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	G = c + 16
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = Fn9244(m, i, G, ag, b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9211(m, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ah == 0 {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(int32(uint32(al)>>1)) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	k = c
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto b
r:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	goto e
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn9499(m, g, 1, 24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if e == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	F = e + 16
	if g != 0 {
		goto u
	}
v:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(g+F))) = uint8(aa)
	Fn9438(m, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto b
h:
	v = 1
	Fn9524(m, v, 2)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		p = v
		q = l
		r = 0
		s = l
		goto d
	}
a:
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if u == 1 {
		goto w
	}
	o = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B == 4 {
		goto r
	}
	C = 1
	if B != C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn9208(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
y:
	D = 0
	j = Fn9244(m, i, D, D, b+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn9211(m, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	L = *(*int32)(unsafe.Add(a, _consts[84]))
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if L == N {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, _consts[85]))
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if O == P {
		goto f
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto j
k:
	z = x
	goto l
m:
	A = 0
	goto n
x:
	E = 2
	V = Fn9548(m, o, b+12, E)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto e
	}
	p = 9
	q = o
	r = E
	s = C
	goto d
w:
	Fn9208(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto y
t:
	Fn9438(m, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
u:
	base.MemoryCopy(m, F, j, g)
	goto v
o:
	Fn9533(m, 2, 9211844, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
p:
	Fn9438(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if am&64 != 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an != 1 {
		goto g
	}
	h = Fn9490(m, c, 1, d, 24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ap & -513
	k = h
	goto c
g:
	f = Fn9485(m, d&-8+24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	H = d + 1
	if H != 0 {
		goto z
	}
A:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ar&64 != 0 {
		k = f
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = as - 1
	k = f
	goto c
z:
	base.MemoryCopy(m, f+16, G, H)
	goto A
}
func Fn7782(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, O, b, k, P, v, Q, R, l, S, T, U, V, w, x, y int32
	var z, n, A, W, X, B, Y, Z, o, p, aa, ab, C, ac, ad, D int32
	var i, ae, af, ag, g, f, q, ah, d, ai, aj, ak, al, am, c, E int32
	var F, G, H, an, ao, ap, aq, j, ar, I, h, as, at, au, J, av int32
	var K, aw, ax, L, N, r, s, t, u, ay int32
	e = 0
	O = m.G0
	b = O - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-5) <= 4294967292 {
		goto h
	}
	v = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 9 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[74]))
	if w != 0 {
		goto k
	}
	x = 14
l:
	y = 1
	if w != 0 {
		goto m
	}
	z = 9
n:
	r = v
	s = x
	t = y
	u = z
e:
	Fn9525(m, u, t, 0, s, r)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
h:
	Fn9524(m, 2, 4)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		r = e
		s = e
		t = e
		u = 1
		goto e
	}
a:
	return
f:
	n = l0 - -64
	A = *(*int32)(unsafe.Add(a, uint32(l)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W == 4 {
		goto o
	}
	B = 2
	Y = Fn9548(m, n, b+8, B)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		L = n
		N = B
		goto g
	}
p:
	o = 0
	if k == 2 {
		g = o
		f = o
		goto c
	}
	p = l0 + 80
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aa == 4 {
		goto q
	}
	C = 3
	ac = Fn9548(m, p, b+4, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		L = p
		N = C
		goto g
	}
r:
	if k != 4 {
		g = o
		f = 0
		goto c
	}
	D = l0 + 96
	i = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ae != 0 {
		goto s
	}
	Fn11797(m, i+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	g = D
	f = b + 12
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q <= 0 {
		goto t
	}
	d = Fn9485(m, q&2147483640+24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	Fn9208(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = m.G0
	c = am - 80
	m.G0 = c
	E = 0
	base.MemoryFill(m, c+12, E, int32(68))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak
	F = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	if f != 0 {
		goto u
	}
	G = E
v:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(G)
	H = 7
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	an = Fn9238(m, A, H, 0, c+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto w
	}
	j = -1
x:
	m.G0 = c + 80
	Fn9211(m, A)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 <= j {
		goto y
	}
	Fn9438(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	R = *(*int32)(unsafe.Add(a, _consts[84]))
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	S = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if R == S {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, _consts[85]))
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if T == U {
		goto f
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto j
k:
	x = 0
	goto l
m:
	z = y
	goto n
g:
	r = L
	s = 0
	t = N
	u = 9
	goto e
o:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	goto p
q:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	goto r
s:
	Fn9632(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = D
	f = b + 12
	goto c
t:
	Fn9533(m, 2, 9211844, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
u:
	G = 2
	goto v
w:
	if f != 0 {
		goto z
	}
A:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	j = aq
	goto x
z:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	goto A
y:
	if g == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if as != 0 {
		goto B
	}
	Fn11797(m, h+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	av = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if av&64 != 0 {
		goto C
	}
	K = 262
D:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(j+F))) = uint8(aw)
	goto b
B:
	Fn9637(m, h, I)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
C:
	K = 6
	goto D
}
func Fn7873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aE, b, u, aF, A, aG, aH, aI, X, aJ, Y, Z, aK, aL, v, w int32
	var x, aM, B, aN, aO, aP, aa, aQ, ab, ac, aR, aS, h, i, aT, ad int32
	var aU, aV, aW, aX, y, j, ae, k, aY, af, r, C, l, c, aZ, a0 int32
	var ag, D, ah, ai, aj, a1, ak, a2, E, s, a3, F, G, H, al, am int32
	var an, I, ao, J, ap, K, a4, d, aq, e, L, f, ar, as, at, n int32
	var N, z, a5, o, au, a6, a7, av, a8, aw, O, P, Q, R, ax, a9 int32
	var S, ay, T, g, t, ba, bb, az, aA, bc, bd, aB, p, U, V, q int32
	var aC, aD, be, W, bf int32
	aE = m.G0
	b = aE - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aF == 6 {
		v = l1
		w = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG
	if A&65280 != 0 {
		goto j
	}
	X = A
k:
	if X&255 == 6 {
		goto l
	}
	Y = b + 32
	Z = Fn9554(m, Y, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if Z != 0 {
		v = Y
		w = Z
		goto e
	}
	Fn9530(m, 1, 4, b+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aC = b + 32
	aD = l2
m:
	Fn11796(m, aC)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	W = aD
n:
	if b+16 == W {
		goto o
	}
h:
	m.G0 = b + 48
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aM == 6 {
		h = l2
		i = x
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	if B&65280 != 0 {
		goto p
	}
	aa = B
q:
	if aa&255 == 6 {
		goto r
	}
	ab = b + 16
	ac = Fn9554(m, ab, 2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if ac != 0 {
		h = ab
		i = ac
		goto f
	}
	Fn9530(m, 2, 4, b+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	q = b + 16
c:
	if v != b+32 {
		W = q
		goto n
	}
	aC = v
	aD = q
	goto m
j:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aH + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	X = aI
	goto k
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	v = b + 32
	w = aJ
	goto e
a:
	return
f:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if aT == 4 {
		goto s
	}
	aU = Fn9549(m, l3, b+12, 3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto t
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = aX
u:
	j = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if y < 0 {
		goto v
	}
	k = y
w:
	if uint32(k) <= uint32(j) {
		goto x
	}
y:
	Fn9533(m, 3, 9235878, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	q = h
	goto c
p:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aO + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	aa = aP
	goto q
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = b + 16
	i = aQ
	goto f
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	y = ad
	goto u
t:
	Fn9530(m, 3, 0, l3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	q = h
	goto c
x:
	af = 16
	r = i + af
	C = w + af
	l = C + k
	c = *(*int32)(unsafe.Add(a, uint32(i)+12))
	switch c {
	case 0:
		V = l
		goto g
	case 1:
		goto z
	default:
	}
	ag = j - k
	if uint32(ag) < uint32(c) {
		goto d
	}
	D = j + C
	if base.B2i32(8 < uint32(c))&base.B2i32(1024 <= uint32(ag)) == 0 {
		goto A
	}
	K = 0
	a4 = m.G0
	d = a4 - 1024
	m.G0 = d
	aq = c - 1
	if uint32(D-l) <= uint32(aq) {
		goto B
	}
	e = c + 1
	L = -1024
C:
	f = d + L
	*(*int32)(unsafe.Add(a, uint32(f+1052))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1048))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1044))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1040))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1036))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1032))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1028))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1024))) = e
	ar = L + 32
	if ar != 0 {
		L = ar
		goto C
	}
	as = 3
	at = c & as
	if uint32(as) <= uint32(aq) {
		goto D
	}
	P = K
E:
	Q = c - P
	R = r + P
	ax = at
F:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*int32)(unsafe.Add(a, uint32(d+a9<<2))) = Q
	S = 1
	ay = ax - S
	if ay != 0 {
		Q = Q - S
		R = R + S
		ax = ay
		goto F
	}
G:
	T = D - c
	if uint32(T) < uint32(l) {
		goto H
	}
	g = l
I:
	t = 0
J:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(r+t))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g+t))))
	if ba != bb {
		goto K
	}
	az = t + 1
	if c != az {
		t = az
		goto J
	}
	p = g
b:
	m.G0 = d + 1024
	U = p
L:
	if U != 0 {
		V = U
		goto g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	q = h
	goto c
v:
	ae = y + j
	if ae < 0 {
		goto y
	}
	k = ae
	goto w
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = V - C
	q = h
	goto c
z:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	a0 = Fn27941(m, l, aZ, j-k)
	a = m.M
	U = a0
	goto L
A:
	if j-c < k {
		goto d
	}
	ah = c - 2
	ai = D - c
	aj = 1
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	ak = c - aj
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r+ak))))
	E = l
M:
	s = Fn27941(m, E, a1, ai+aj-E)
	a = m.M
	if s == 0 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(s+ak))))
	if a3 == a2 {
		goto N
	}
O:
	ap = s + 1
	if uint32(ap) <= uint32(ai) {
		E = ap
		goto M
	}
	goto d
N:
	F = 0
	if ah == F {
		J = F
		goto i
	}
	G = i + 17
	H = s + 1
	al = ah
P:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if am == an {
		goto Q
	}
	J = am - an
i:
	if J == 0 {
		V = s
		goto g
	}
	goto O
Q:
	I = 1
	ao = al - I
	if ao != 0 {
		G = G + I
		H = H + I
		al = ao
		goto P
	}
	J = F
	goto i
B:
	p = K
	goto b
D:
	n = c
	N = K
R:
	z = r + N
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	o = 2
	*(*int32)(unsafe.Add(a, uint32(d+a5<<(uint(o)%32)))) = n
	au = 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(z+au))))
	*(*int32)(unsafe.Add(a, uint32(d+a6<<(uint(o)%32)))) = n - au
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(z+o))))
	*(*int32)(unsafe.Add(a, uint32(d+a7<<(uint(o)%32)))) = n - o
	av = 3
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(z+av))))
	*(*int32)(unsafe.Add(a, uint32(d+a8<<(uint(o)%32)))) = n - av
	aw = 4
	O = N + aw
	if c&-4 != O {
		n = n - aw
		N = O
		goto R
	}
	if at == 0 {
		goto G
	}
	P = O
	goto E
H:
	p = 0
	goto b
S:
	p = aA
	goto b
K:
	if c == t {
		goto T
	}
	aA = 0
	if g == T {
		p = aA
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g+c))))
	bd = *(*int32)(unsafe.Add(a, uint32(d+bc<<2)))
	aB = g + bd
	if uint32(aB) <= uint32(T) {
		g = aB
		goto I
	}
	goto S
T:
	p = g
	goto b
o:
	Fn11796(m, W)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn8066(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, aB, d, aC, H, aD, k, aE, e, aF, I, J, aG, K, aH, aI int32
	var L, aJ, aK, N, O, P, aL, Q, aM, aN, R, l, q, S, r, aO int32
	var T, s, t, u, U, V, W, v, X, w, x, y, Y, aP, aQ, i int32
	var j, f, Z, aa, ab, aR, ac, g, ad, ae, aS, af, aT, aU, n, aV int32
	var aW, ag, ah, aX, ai, aY, aZ, aj, ak, h, z, A, a0, al, B, C int32
	var D, am, an, ao, E, ap, F, aq, ar, a1, as, at, a2, a3, a4, au int32
	var b, a5, o, p, av, aw, ax, a6, ay, az, a7, a8, a9, aA, c, ba int32
	G = 0
	aB = m.G0
	d = aB - 32
	m.G0 = d
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aC != 1 {
		goto j
	}
	e = l0 + 48
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch aF - 4 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	case 3:
		goto m
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aw == 10 {
		goto n
	}
	ay = e
	az = aw
o:
	switch az&255 - 2 {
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
		aA = 8710061
	}
E:
	c = aA
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Fn9532(m, 1, 8677303, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto d
	}
b:
	m.G0 = d + 32
	return
j:
	H = 1
	Fn9524(m, H, H)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	k = 0
	Fn9525(m, 1, k, k, k, k)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		goto b
	}
d:
	return
m:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if Y != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = O + 48
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(O)+56)))
	switch aL {
	case 0:
		goto H
	default:
		R = P
	case 10:
		goto I
	}
J:
	l = *(*int32)(unsafe.Add(a, uint32(R)))
	if l == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q != l {
		goto K
	}
L:
	x = 3
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = I + 32
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+40)))
	switch aG {
	case 0:
		goto M
	default:
		L = J
	case 10:
		goto N
	}
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ == aK {
		goto P
	}
	N = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	goto b
N:
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	L = aI + 8
	goto O
M:
	K = 0
	Fn11869(m, K, 8656313, K)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	goto b
P:
	N = 3
	goto Q
I:
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	R = aN + 8
	goto J
H:
	Q = 0
	Fn11869(m, Q, 8656076, Q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	goto b
K:
	S = 2
	r = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r != aO {
		x = S
		goto f
	}
	T = 16
	s = 0
	if r == s {
		w = s
		goto g
	}
	t = l + T
	u = q + T
	U = r
R:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if V == W {
		goto S
	}
	w = V - W
g:
	if w != 0 {
		x = S
		goto f
	}
	goto L
S:
	v = 1
	X = U - v
	if X != 0 {
		t = t + v
		u = u + v
		U = X
		goto R
	}
	w = s
	goto g
F:
	aP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	i = aQ
	j = G
	f = G
	Z = Y
T:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	switch aa {
	case 0:
		o = j
		p = f
		goto e
	default:
		ac = aa
		g = i
	case 10:
		goto U
	}
V:
	switch ac&255 - 4 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aq == 10 {
		goto Y
	}
	as = g
	at = aq
Z:
	switch at&255 - 2 {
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
		au = 8710061
	}
ap:
	b = au
c:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	Fn9532(m, 1, 8677834, d+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto d
	}
	goto b
e:
	av = Z - 1
	if av != 0 {
		i = i + (aP<<1&8 ^ 24)
		j = o
		f = p
		Z = av
		goto T
	}
	goto G
U:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	ac = aR
	g = ab + 8
	goto V
X:
	if j == 0 {
		goto aq
	}
	h = j
ar:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z != h {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
W:
	if f != 0 {
		n = f
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = ad + 32
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+40)))
	switch aS {
	case 0:
		goto au
	default:
		n = ae
	case 10:
		goto av
	}
h:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if aV != aW {
		o = j
		p = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
av:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	n = aU + 8
	goto h
au:
	af = 0
	Fn11869(m, af, 8656313, af)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto d
	}
	goto b
aq:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = ag + 48
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+56)))
	switch aX {
	case 0:
		goto aw
	default:
		aj = ah
	case 10:
		goto ax
	}
ay:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == 0 {
		goto b
	}
	h = ak
	goto ar
ax:
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = aZ + 8
	goto ay
aw:
	ai = 0
	Fn11869(m, ai, 8656076, ai)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto d
	}
	goto b
as:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A != a0 {
		o = h
		p = f
		goto e
	}
	al = 16
	B = 0
	if A == B {
		F = B
		goto i
	}
	C = h + al
	D = z + al
	am = A
az:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if an == ao {
		goto aA
	}
	F = an - ao
i:
	if F != 0 {
		o = h
		p = f
		goto e
	}
	goto at
aA:
	E = 1
	ap = am - E
	if ap != 0 {
		C = C + E
		D = D + E
		am = ap
		goto az
	}
	F = B
	goto i
an:
	au = 8704188
	goto ap
ab:
	b = 8779819
	goto c
aa:
	b = 8799752
	goto c
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	b = 8493834
	goto c
am:
	b = 8894789
	goto c
al:
	b = 8890053
	goto c
af:
	b = 8414624
	goto c
ak:
	b = 8837936
	goto c
aj:
	b = 8838188
	goto c
ah:
	b = 8868385
	goto c
ae:
	b = 8757634
	goto c
ad:
	b = 8493975
	goto c
ac:
	b = 8459706
	goto c
ag:
	a2 = *(*int32)(unsafe.Add(a, uint32(as)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	b = a4 + 16
	goto c
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	as = ar + 8
	at = a1
	goto Z
C:
	aA = 8704188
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
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	c = a9 + 16
	goto a
n:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+16)))
	ay = ax + 8
	az = a6
	goto o
}
func Fn10309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, k, r, s, t, c, l, H, I, J, e, K, u, n, L int32
	var N, O, o, P, Q, v, R, w, S, T, U, V, W, f, X, Y int32
	var Z, aa, ab, x, ac, ad, b, i, ae, af, ag, ah, ai, y, z, aj int32
	var d, ak, al, am, A, an, B, ao, ap, C, aq, j, ar, as, at, D int32
	var g, au, av, aw, E, ax, ay, p, az, aA, q, F, aB, aC, aD, aE int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + G
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if k == 7 {
		goto i
	}
	if k == 10 {
		goto j
	}
	c = h
	l = k
k:
	if l != 8 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + u
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch L {
	case 0:
		goto m
	default:
		o = n
	case 10:
		goto n
	}
g:
	Fn10285(m, e, 0, o, l1, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	v = Q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto b
	}
	Fn11591(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aE + 56
c:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = 1
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ae) < 2 {
		goto h
	}
	af = Fn11278(m, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ah&64 != 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ai - 1
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + y
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aj != 0 {
		j = z
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ak&64 != 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	A = am
p:
	Fn10097(m, A, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = 25636024
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ao&64 != 0 {
		j = B
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	C = ap - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		j = B
		goto e
	}
	Fn11314(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
i:
	b = h
	goto d
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = r + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if t == 7 {
		b = s
		goto d
	}
	c = s
	l = t
	goto k
q:
	if uint32(l) <= 2 {
		goto r
	}
	Fn10286(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
l:
	if l != 6 {
		goto q
	}
	Fn10295(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I&6 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 0
	goto b
a:
	return 0
n:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	o = O + 8
	goto g
m:
	Fn10097(m, u, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = 25636024
	goto g
r:
	if k != 10 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if S == 0 {
		goto f
	}
	T = Fn10094(m, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto b
f:
	f = Fn11253(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if Y != 2 {
		b = c
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	x = ab - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		b = c
		goto d
	}
	Fn11314(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if as == 10 {
		goto s
	}
	D = j
t:
	g = Fn11300(m, ar, D)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if g == 0 {
		goto u
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aw != 0 {
		goto v
	}
w:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ay == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + aA
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if F&65280 == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aB + 1
	goto b
o:
	A = y
	goto p
s:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	D = at + 8
	goto t
u:
	Fn10086(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
v:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ax + 1
	goto w
}
func Fn10373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, H, c, I, J, g, h, v, w, K, L, b, i, x, y, N int32
	var z, k, O, P, Q, R, l, S, T, U, n, d, V, W, j, X int32
	var Y, Z, aa, o, A, ab, ac, e, p, ad, ae, af, ag, ah, ai, f int32
	var aj, q, ak, al, r, B, am, an, ao, ap, C, aq, ar, as, s, at int32
	var D, au, E, av, aw, ax, t, ay, F, az, G, aA, aB, aC int32
	_ = ah
	u = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + J
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if v&6 != 0 {
		goto j
	}
	switch v - 1 {
	case 0:
		goto k
	default:
		b = u
	case 7:
		goto l
	}
d:
	i = l0 + I
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if x != 8 {
		goto m
	}
	z = g
n:
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if O != 6 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	n = P
	d = 0
p:
	V = *(*int32)(unsafe.Add(a, uint32(k)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+36))
	j = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, n, 2, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if j != 0 {
		goto q
	}
	Fn10366(m, k, n, c, b, l1, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ao&64 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	C = ap - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto b
	}
	Fn9438(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ar&6 == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if at == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	E = au - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ay == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	G = az - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11795(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return aC + 56
j:
	b = l0 + h
	goto d
l:
	w = l0 + h
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if K != 0 {
		b = w
		goto d
	}
	Fn10097(m, h, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = 25636024
	goto d
k:
	b = h
	goto d
a:
	return 0
o:
	l = Fn11641(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if l != 0 {
		n = l
		d = l
		goto p
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T&6 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 0
	goto b
f:
	Fn10314(m, g, i, l1, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
r:
	Fn10091(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
m:
	switch x {
	case 0:
		goto r
	default:
		goto f
	case 10:
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if N != 8 {
		goto f
	}
	z = y + 8
	goto n
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch Y - 10 {
	case 0:
		goto s
	default:
		e = j
	case 5:
		goto t
	}
u:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if ad&33554431 == 0 {
		goto h
	}
	Fn10365(m, p, e, b, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = e
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + al
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if B&65280 == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	goto c
s:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	A = o + 8
	ab = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if ab == 0 {
		e = A
		goto u
	}
	Fn10346(m, o, b, l1, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = A
	goto i
t:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = 1
	goto c
h:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[86])))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, e, e, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = e
	goto i
}
func Fn10487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aC, aD, aE, aF, aG, aH, f, aI, L, aJ, N, w, O, g, P, x int32
	var aK, y, b, z, Q, A, R, S, h, aL, aM, aN, aO, aP, aQ, k int32
	var aR, aS, T, aT, U, V, aU, W, aV, c, aW, l, aX, X, aY, B int32
	var C, Y, Z, aa, n, ab, o, ac, ad, p, aZ, a0, ae, a1, af, ag int32
	var a2, ah, a3, d, a4, q, a5, ai, a6, D, E, aj, ak, al, r, am int32
	var s, an, F, i, a7, a8, a9, ao, j, G, ba, bb, H, bc, bd, ap int32
	var aq, e, be, t, bf, ar, bg, I, J, as, at, au, u, av, v, aw int32
	var bh, ax, bi, ay, az, aA, bj, K, bk, bl, bm, bn, bo, bp, bq, br int32
	var aB int32
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aD) < uint32(aC) {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if int32(uint32(aG)>>(uint(aI)%32))&1 == 0 {
		goto p
	}
	return l1 + 28
o:
	aE = Fn10488(m, l0, l1)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		return aE
	}
b:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)+28))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = aJ + N*20
	O = w - 12
	g = *(*int32)(unsafe.Add(a, uint32(O)))
	if g&33554431 == 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if P == 10 {
		goto q
	}
	y = P
	b = f
	z = 0
r:
	if int32(uint32(g)>>(uint(y)%32))&1 != 0 {
		goto a
	}
	if g&29360128 == 0 {
		goto c
	}
	if y&255 != 8 {
		goto c
	}
	Q = w - 16
	if g&4194304 != 0 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(Q)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aZ&32 != 0 {
		goto t
	}
	ah = Fn10044(m, p, 388)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if ah == 0 {
		goto c
	}
	d = ah
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if q == d {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if a5&1 != 0 {
		goto u
	}
	al = q
v:
	r = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(r == d)
	if r == d {
		s = am
		goto d
	}
	if r != 0 {
		al = r
		goto v
	}
	s = am
d:
	an = s
w:
	if an != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(O)))
	if F&4096 != 0 {
		goto x
	}
y:
	if F&32768 == 0 {
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a9 != 8 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, _consts[58]))
	if ao == 0 {
		goto f
	}
	j = ao
z:
	G = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if ba == 8 {
		goto A
	}
	if G != 0 {
		aq = G
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if H != 0 {
		goto C
	}
D:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ap != 0 {
		j = ap
		goto z
	}
f:
	aq = 0
B:
	e = aq
E:
	if e == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if t == e {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bf&1 != 0 {
		goto F
	}
	au = t
G:
	u = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = base.B2i32(u == e)
	if u == e {
		v = av
		goto g
	}
	if u != 0 {
		au = u
		goto G
	}
	v = av
g:
	aw = v
H:
	if aw != 0 {
		goto a
	}
e:
	if z != 0 {
		goto I
	}
k:
	ax = 0
	bi = *(*int32)(unsafe.Add(a, _consts[58]))
	ay = *(*int32)(unsafe.Add(a, uint32(bi)+32))
	if ay == ax {
		K = ax
		goto l
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if aA == az {
		K = az
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	K = int32(uint32(bj) >> 31)
l:
	bk = Fn10057(m, F, b, K, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 0 {
		goto a
	}
m:
	Fn10055(m, L, w-20, N, f)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = br
J:
	return aB
a:
	aB = l1 + 28
	goto J
q:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	y = aK
	b = x + 8
	z = x
	goto r
K:
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	bo = Fn10069(m, A, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bo != 0 {
		goto a
	}
	goto m
s:
	A = *(*int32)(unsafe.Add(a, uint32(Q)))
	if g&524288 != 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if R == 0 {
		goto c
	}
	S = A + 4
	h = S
L:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	if aL&8 != 0 {
		goto M
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aR&32 != 0 {
		goto N
	}
	W = Fn10044(m, k, 388)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if W == 0 {
		goto h
	}
	c = W
n:
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if l == c {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aX&1 != 0 {
		goto O
	}
	aa = l
P:
	n = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = base.B2i32(n == c)
	if n == c {
		o = ab
		goto i
	}
	if n != 0 {
		aa = n
		goto P
	}
	o = ab
i:
	ac = o
Q:
	if ac != 0 {
		goto a
	}
h:
	ad = h + 8
	if uint32(ad) < uint32(S+R<<3) {
		h = ad
		goto L
	}
	goto c
M:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	aP = Fn10069(m, aM, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP == 0 {
		goto h
	}
	goto a
N:
	aS = *(*int32)(unsafe.Add(a, _consts[87]))
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(int32(uint32(T-1)>>2)) < uint32(aS) {
		goto R
	}
S:
	V = Fn10036(m, k, 0, 128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if V != 0 {
		c = V
		goto n
	}
	goto h
R:
	aT = *(*int32)(unsafe.Add(a, _consts[80]))
	U = *(*int32)(unsafe.Add(a, uint32(aT+T)))
	if U != 0 {
		c = U
		goto n
	}
	goto S
O:
	X = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if X == 0 {
		goto T
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)+288))
	B = aY
	C = X - 1
U:
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	Z = base.B2i32(Y == c)
	if Y == c {
		o = Z
		goto i
	}
	if C != 0 {
		B = B + 4
		C = C - 1
		goto U
	}
	o = Z
	goto i
T:
	ac = 0
	goto Q
t:
	a0 = *(*int32)(unsafe.Add(a, _consts[87]))
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(int32(uint32(ae-1)>>2)) < uint32(a0) {
		goto V
	}
W:
	ag = Fn10036(m, p, 0, 128)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if ag != 0 {
		d = ag
		goto j
	}
	goto c
V:
	a1 = *(*int32)(unsafe.Add(a, _consts[80]))
	af = *(*int32)(unsafe.Add(a, uint32(a1+ae)))
	if af != 0 {
		d = af
		goto j
	}
	goto W
u:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ai == 0 {
		goto X
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+288))
	D = a6
	E = ai - 1
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	ak = base.B2i32(aj == d)
	if aj == d {
		s = ak
		goto d
	}
	if E != 0 {
		D = D + 4
		E = E - 1
		goto Y
	}
	s = ak
	goto d
X:
	an = 0
	goto w
x:
	i = 0
	a7 = Fn9626(m, b, i, i, i, i, i)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if a7 != 0 {
		goto a
	}
	goto y
A:
	bb = *(*int32)(unsafe.Add(a, uint32(G)+16))
	e = bb
	goto E
C:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bc != 1 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bd != 0 {
		goto f
	}
	goto D
F:
	ar = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if ar == 0 {
		goto Z
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)+288))
	I = bg
	J = ar - 1
aa:
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	at = base.B2i32(as == e)
	if as == e {
		v = at
		goto g
	}
	if J != 0 {
		I = I + 4
		J = J - 1
		goto aa
	}
	v = at
	goto g
Z:
	aw = 0
	goto H
I:
	bh = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if bh != 0 {
		goto m
	}
	goto k
	goto k
}
func Fn10533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, h, q, d, l, E, r, F, i, G, H, I, J, n, s, K int32
	var j, L, t, N, b, f, u, O, P, k, o, Q, R, S, T, U int32
	var v, V, W, X, Y, Z, g, aa, ab, w, ac, ad, ae, af, ag, x int32
	var ah, y, ai, aj, z, ak, al, am, an, ao, e, ap, aq, ar, as, at int32
	var A int32
	var au int64
	var c, B, p, C float64
	_, _ = an, ar
	D = m.G0
	h = D - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + q
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if E&1 != 0 {
		goto h
	}
	if l == 0 {
		goto i
	}
	n = d
	s = l
j:
	if s&255 == 10 {
		goto k
	}
	j = n
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if L == 0 {
		b = j
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
	b = j
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if u == 6 {
		z = f
		goto e
	}
	switch u - 1 {
	case 0:
		goto m
	case 1:
		e = 0
		goto b
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	default:
	case 8:
		goto q
	}
	Fn10540(m, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ag == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ah - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = at + 28
r:
	m.G0 = h + 16
	return A
h:
	switch l {
	case 0:
		goto s
	default:
	case 10:
		goto t
	}
u:
	i = Fn9460(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	au = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = au
	b = d
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto u
t:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
	b = d
	goto d
a:
	return 0
i:
	Fn10097(m, q, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	n = 25636024
	s = J
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	j = K + 8
	goto l
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+ap)))
	ar = Fn11302(m, aq, e, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0+ak)))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	an = Fn11285(m, al, am, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
q:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	Fn11863(m, 2, 9241943, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	e = ae
	goto b
p:
	c = *(*float64)(unsafe.Add(a, uint32(f)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto v
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto w
	}
	g = base.I32_trunc_sat_f64_s(c)
f:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		e = g
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		e = g
		goto b
	}
	if base.F64_eq(c, base.F64_convert_i32_s(g)) != 0 {
		e = g
		goto b
	}
	Fn11643(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = g
	goto b
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o&65280 != 0 {
		goto x
	}
y:
	Fn11863(m, 8192, 8940111, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	T = *(*int32)(unsafe.Add(a, _consts[74]))
	if T == 0 {
		z = 25641172
		goto e
	}
	if o&65280 == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	v = U - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	if v != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = X
	goto r
n:
	e = 1
	goto b
o:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	e = O
	goto b
x:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	goto y
v:
	Fn11644(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = 0
	goto f
w:
	Fn11644(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	B = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), B)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto z
	}
	C = p
A:
	g = base.I32_trunc_sat_f64_u(C)
	goto f
z:
	C = base.F64_add(base.F64_ceil(p), B)
	goto A
}
func Fn10551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, f, d, O, j, q, r, P, h, k, s, t, u, v, g, e int32
	var Q, w, R, S, T, U, b, x, V, W, X, Y, Z, aa, ab, i int32
	var ac, ad, ae, y, af, ag, z, ah, ai, aj, ak, A, al, am, an, ao int32
	var ap, aq, B, l, C, D, ar, E, F, as, at, G, au, H, av, aw int32
	var ax, n, ay, az, aA, o, aB, I, aC, J, aD, aE, aF int32
	var c, K, p, L float64
	_, _, _, _ = W, ai, ao, ay
	N = m.G0
	f = N - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + O
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if q == 12 {
		goto j
	}
	h = j
	k = q
k:
	s = k & 255
	if s != 7 {
		goto l
	}
	g = h
m:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(Q) < 2 {
		goto n
	}
	w = Fn11278(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S&64 != 0 {
		b = w
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = T - 1
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	b = U
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x != 6 {
		goto o
	}
	z = d
p:
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	ai = Fn11308(m, b, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aB == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aC - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
f:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return aF + 28
j:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	h = r
	k = P
	goto k
c:
	ay = Fn11311(m, b, n)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
g:
	C = l & 255
	if C != 8 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(B)))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if au == 1 {
		goto r
	}
	H = 0
s:
	av = *(*int32)(unsafe.Add(a, uint32(G)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+52))
	m.T0[aw].(func(*base.Module, int32, int32))(m, G, d+H)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
l:
	if s != 10 {
		B = h
		l = k
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v != 7 {
		B = u
		l = v
		goto g
	}
	g = u
	goto m
n:
	b = e
	goto e
a:
	return 0
t:
	Fn10552(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
u:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	Fn11863(m, 2, 9241943, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ao = Fn11311(m, b, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
o:
	switch x - 1 {
	case 0:
	case 1:
		n = 0
		goto c
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	default:
		goto t
	case 8:
		goto u
	}
	z = 25641172
	goto p
x:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Y&64 == 0 {
		goto y
	}
z:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto A
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto B
	}
	i = base.I32_trunc_sat_f64_s(c)
h:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(c, base.F64_convert_i32_s(i)) != 0 {
		goto d
	}
	Fn11643(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ad&64 != 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	y = ae - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto i
	}
	Fn11314(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
v:
	n = 1
	goto c
w:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = Fn11311(m, b, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
y:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
	goto z
A:
	Fn11644(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = 0
	goto h
B:
	Fn11644(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	K = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), K)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto C
	}
	L = p
D:
	i = base.I32_trunc_sat_f64_u(L)
	goto h
C:
	L = base.F64_add(base.F64_ceil(p), K)
	goto D
i:
	ag = *(*int32)(unsafe.Add(a, _consts[74]))
	if ag == 0 {
		n = i
		goto c
	}
	goto b
q:
	if C == 6 {
		goto E
	}
	E = l & 255
	if 3 <= uint32(E) {
		goto F
	}
	if E != 2 {
		goto b
	}
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
E:
	D = 0
	Fn11869(m, D, 8508018, D)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
F:
	F = 0
	Fn11869(m, F, 8839765, F)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
r:
	H = 16
	goto s
}
func Fn10933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, D, E, F, G, H, I, e, o, J, K, L, c, p, N, O int32
	var g, P, q, Q, r, R, S, d, T, U, s, V, h, W, t, X int32
	var u, Y, Z, f, i, aa, v, ab, ac, j, ad, w, ae, x, af, ag int32
	var ah, k, l, ai, y, aj, ak, n, al, z, am, A, an, ao, ap, B int32
	var aq, ar, as, C int32
	var at, au int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if D&2 != 0 {
		goto f
	}
	Fn11796(m, b+56)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + I
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+5)))
	if K&16 != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if o&255 == 10 {
		goto h
	}
	au = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ah
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	if y&65280 != 0 {
		goto i
	}
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if al == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	A = am - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if ap != 4 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B <= aq {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
d:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
f:
	E = Fn10924(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return E
	}
a:
	return 0
g:
	if o&255 == 12 {
		goto m
	}
	c = e
n:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if N == 1 {
		goto o
	}
	if p&255 != 10 {
		goto p
	}
q:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	s = S
r:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
e:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if W == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	u = X - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
m:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	c = L
	goto n
p:
	d = Fn9460(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	at = *(*int64)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = d
	goto r
o:
	if p&255 == 10 {
		goto q
	}
	Fn11863(m, 8, 8870686, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	if q&65280 == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto e
h:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if v&65280 != 0 {
		goto s
	}
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ad == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ae - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
s:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
	goto t
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aj + 1
	goto j
k:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + as
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 1
	goto l
}
func Fn11041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, C, D, E, r, d, g, h, F, G, i, H, I, J, b, e int32
	var j, k, K, L, l, N, O, P, c, Q, R, S, n, T, s, U int32
	var t, V, W, X, Y, o, Z, u, aa, v, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, p, ak, w, al, x, am, an, ao, ap, aq, ar, q, as int32
	var y, at, z, au, av, aw, ax, A, ay, az, aA, B, aB int32
	_ = aw
	f = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < f {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + E
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto k
	}
	switch g - 1 {
	case 0:
		goto l
	default:
		b = f
	case 7:
		goto m
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if j&6 != 0 {
		goto n
	}
	switch j - 1 {
	case 0:
		goto o
	default:
		c = f
	case 7:
		goto p
	}
b:
	Q = *(*int32)(unsafe.Add(a, _consts[74]))
	if Q != 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, _consts[89]))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<2)))
	m.T0[ag].(func(*base.Module, int32, int32, int32))(m, r, b, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ai&6 == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ak == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	x = al - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11795(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ao&6 == 0 {
		goto g
	}
h:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+ap)+8)) = 0
g:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aq&6 == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if as == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	z = at - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11795(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
d:
	aw = 25491588
	ax = *(*int32)(unsafe.Add(a, _consts[90]))
	A = ax - 1
	*(*int32)(unsafe.Add(a, _consts[90])) = A
	if A == 0 {
		goto r
	}
s:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if ay == 1 {
		goto t
	}
i:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = aA + 28
u:
	aB = m.G0
	m.G0 = aB + 32
	return B
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if g == 2 {
		goto v
	}
	h = l0 + d
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if F != 10 {
		b = h
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	b = G + 8
	goto a
v:
	b = l0 + d
	goto a
m:
	i = l0 + d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch H {
	case 0:
		goto w
	default:
		b = i
		goto a
	case 10:
		goto x
	}
l:
	b = d
	goto a
x:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	b = J + 8
	goto a
w:
	Fn10097(m, d, l0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		b = 25636024
		goto a
	}
c:
	return 0
n:
	if j == 2 {
		goto y
	}
	k = l0 + e
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if K != 10 {
		c = k
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	c = L + 8
	goto b
y:
	c = l0 + e
	goto b
p:
	l = l0 + e
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch N {
	case 0:
		goto z
	default:
		c = l
		goto b
	case 10:
		goto A
	}
o:
	c = e
	goto b
A:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	c = P + 8
	goto b
z:
	Fn10097(m, e, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	c = 25636024
	goto b
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if R&6 == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if T == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	t = U - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
e:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if X&6 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if Z == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = ad
	goto u
r:
	*(*int32)(unsafe.Add(a, _consts[90])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
t:
	Fn10106(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	goto i
	goto i
}
func Fn11299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, K, L, e, N, O, P, Q, R, b, S, T, U, V, W int32
	var X, Y, h, Z, aa, n, ab, ac, ad, c, ae, af, ag, ah, o, p int32
	var q, i, r, ai, aj, ak, al, s, t, u, f, am, v, an, ao, ap int32
	var w, x, aq, ar, as, at, y, z, A, B, C, j, D, E, F, G int32
	var H, au, av, aw, ax, I, J, g int32
	var d int64
	_, _, _, _ = K, O, Q, ak
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&4 != 0 {
		goto g
	}
	if k&8 != 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ai) < uint32(aj) {
		goto b
	}
	ak = Fn11287(m, l0, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = s * 24
	f = t + u
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = (am | l1) << 2
	an = *(*int32)(unsafe.Add(a, uint32(t+v)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ao+v))) = u
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ap <= l1 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aq + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	I = as
	J = ar
	g = f
k:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	return g
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = l1 << 4
	A = y + z
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(B) < uint32(l1) {
		goto l
	}
d:
	G = 1
	H = l1 + G
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = au + G
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	I = aw
	J = av
	g = A
	goto k
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(l) {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto c
	}
	if uint32(e) <= uint32(int32(uint32(l1)>>1)) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(N) <= uint32(int32(uint32(e)>>1)) {
		goto e
	}
	O = Fn11259(m, l0, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
m:
	K = Fn11266(m, l0, 0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto b
	}
a:
	return 0
e:
	if uint32(e) <= uint32(l) {
		goto n
	}
o:
	Q = Fn11266(m, l0, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e << 1
	goto o
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(b) {
		goto p
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ab&128 != 0 {
		goto q
	}
	if b == 8 {
		goto r
	}
	ag = Fn9485(m, b<<5)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	o = ag
s:
	p = 0
	q = p - b<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	i = b << 3
	r = o + i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	if i == p {
		goto b
	}
	base.MemoryFill(m, r+q<<2, int32(255), i)
	goto b
p:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if S&128 != 0 {
		goto t
	}
	if b == 8 {
		goto u
	}
	X = Fn9485(m, b<<4|8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = X
f:
	Z = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = h - aa<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(n-8))) = -1
	goto c
t:
	T = Fn9436(m, b<<4|8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = T
	goto f
u:
	V = Fn9469(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = V
	goto f
q:
	ac = Fn9436(m, b<<5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = ac
	goto s
r:
	c = Fn9472(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	af = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(af)
	d = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c - -64
	goto b
i:
	w = l1 + 1
	if w < l1 {
		goto v
	}
	x = w
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	goto j
v:
	x = 2147483647
	goto w
l:
	C = B << 4
	j = y + C + 8
	D = z - C
x:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	E = 16
	F = D - E
	if F != 0 {
		j = j + E
		D = F
		goto x
	}
	goto d
	goto d
}
func Fn11314(m *base.Module, l0 int32) {
	a := m.M
	var at, t, q, au, av, aw, ax, ay, u, az, v, g, aA, aB, l, w int32
	var n, x, aC, b, aD, y, aE, z, aF, A, aG, B, C, aH, D, E int32
	var o, F, aI, c, aJ, G, aK, H, aL, I, aM, J, K, aN, L, N int32
	var aO, h, O, aP, aQ, d, aR, P, aS, Q, aT, R, aU, S, T, aV int32
	var i, aW, aX, U, aY, V, W, aZ, j, X, a0, e, a1, Y, a2, Z int32
	var a3, aa, a4, ab, ac, a5, k, a6, a7, ad, a8, ae, af, a9, ba, bb int32
	var bc, ag, r, s, ah, ai, bd, aj, ak, p, be, al, am, an, ao, f int32
	var bf, ap, bg, aq, bh, ar, bi, as, bj int32
	_, _ = av, ax
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1024 <= uint32(at) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 17
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto m
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aZ&8 != 0 {
		goto i
	}
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn9438(m, a9+ba<<2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
i:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if bc != 0 {
		goto n
	}
o:
	Fn9482(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	return
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t & 1023
	q = int32(uint32(t)>>10) & 1048575
	au = *(*int32)(unsafe.Add(a, _consts[92]))
	if 524288 <= uint32(au) {
		goto p
	}
	av = 25639944
	aw = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = q
	ax = 25639960
	ay = *(*int32)(unsafe.Add(a, _consts[94]))
	u = 1
	*(*int32)(unsafe.Add(a, _consts[94])) = ay - u
	az = *(*int32)(unsafe.Add(a, _consts[95]))
	v = 2
	*(*int32)(unsafe.Add(a, uint32(az+q<<(uint(v)%32)))) = aw<<(uint(v)%32) | u
q:
	goto l
p:
	Fn11210(m, l0, q)
	a = m.M
	goto q
r:
	j = l
	X = g * 24
s:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if a0 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y == 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Z == 26 {
		goto u
	}
	ab = e
	ac = Z
v:
	if ac&-1008 != 0 {
		goto c
	}
	Fn11207(m, ab)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if k == 0 {
		goto h
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a6&64 != 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto h
	}
	Fn9438(m, k)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
h:
	ae = 24
	af = X - ae
	if af != 0 {
		j = j + ae
		X = af
		goto s
	}
	goto b
m:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aA != 1104 {
		goto w
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w&4 != 0 {
		goto x
	}
	if w&16 != 0 {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == aO {
		goto r
	}
	h = l
	O = g * 24
z:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if aP == 0 {
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if aQ == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	P = aR - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P == 0 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q == 26 {
		goto B
	}
	S = d
	T = Q
C:
	if T&-1008 != 0 {
		goto e
	}
	Fn11207(m, S)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if i == 0 {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aW&64 != 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	U = aX - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto d
	}
	Fn9438(m, i)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
d:
	V = 24
	W = O - V
	if W != 0 {
		h = h + V
		O = W
		goto z
	}
	goto b
w:
	Fn11312(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		goto i
	}
a:
	return
x:
	n = l
	x = g << 4
D:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	if aC == 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	y = aD - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y == 0 {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z == 26 {
		goto F
	}
	B = b
	C = z
G:
	if C&-1008 != 0 {
		goto f
	}
	Fn11207(m, B)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
f:
	D = 16
	E = x - D
	if E != 0 {
		n = n + D
		x = E
		goto D
	}
	goto b
E:
	Fn11795(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
F:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if aF&2 == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = A
	C = aG
	goto G
y:
	o = l
	F = g * 24
H:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	if aI == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	G = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G == 0 {
		goto I
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H == 26 {
		goto J
	}
	J = c
	K = H
K:
	if K&-1008 != 0 {
		goto g
	}
	Fn11207(m, J)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
g:
	L = 24
	N = F - L
	if N != 0 {
		o = o + L
		F = N
		goto H
	}
	goto b
I:
	Fn11795(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto g
J:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if aL&2 == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = I
	K = aM
	goto K
A:
	Fn11795(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto e
B:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if aT&2 == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = R
	T = aU
	goto C
t:
	Fn11795(m, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
u:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if a3&2 == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = aa
	ac = a4
	goto v
n:
	ag = *(*int32)(unsafe.Add(a, _consts[96]))
	if ag == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, _consts[97]))
	s = 12
	ah = ag * s
	ai = ah - s
	bd = base.I32_div_u_s(ai, s)
	aj = (bd + 1) & 3
	if aj != 0 {
		goto L
	}
	ao = r
M:
	if uint32(ai) < 36 {
		goto j
	}
	f = ao
N:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == bf {
		goto O
	}
P:
	ap = f + 12
	bg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if l0 == bg {
		goto Q
	}
R:
	aq = f + 24
	bh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l0 == bh {
		goto S
	}
T:
	ar = f + 36
	bi = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l0 == bi {
		goto U
	}
V:
	as = f + 48
	if as != r+ah {
		f = as
		goto N
	}
j:
	goto o
L:
	ak = aj * 12
	p = r
W:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == be {
		goto X
	}
Y:
	al = 12
	am = p + al
	an = ak - al
	if an != 0 {
		ak = an
		p = am
		goto W
	}
	ao = am
	goto M
X:
	*(*int32)(unsafe.Add(a, uint32(p))) = -1
	goto Y
O:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(ap))) = -1
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(aq))) = -1
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(ar))) = -1
	goto V
}
func Fn11968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, Y, K, z, c, j, L, Z, d, N, O, A, k, o, p, P int32
	var e, Q, aa, q, B, r, R, C, D, ab, ac, ad, ae, af, E, l int32
	var f, S, ag, s, F, t, g, T, ah, u, G, v, b, U, H, w int32
	var h, V, ai, x, I, y, J, aj, W, n, i int32
	X = *(*int32)(unsafe.Add(a, _consts[98]))
	Y = *(*int32)(unsafe.Add(a, _consts[99]))
	K = X - Y
	if uint32(K) < uint32(l1) {
		goto j
	}
	z = l1
k:
	c = *(*int32)(unsafe.Add(a, _consts[100]))
	j = 0
l:
	if uint32(j) < uint32(z) {
		goto m
	}
n:
	return j
j:
	z = K
	goto k
m:
	L = 0
	Z = m.G0
	d = Z - 272
	m.G0 = d
	N = 2147483647
	O = z - j
	if uint32(N) <= uint32(O) {
		goto o
	}
	A = O
p:
	if A <= 0 {
		i = L
		goto a
	}
	k = A
	o = L
	p = l0 + j
q:
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if P == 0 {
		goto r
	}
	l = P
s:
	if k <= l {
		goto t
	}
	g = 0
u:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = T
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = Fn12017(m, ah, g+p, l-g)
	a = m.M
	if T < u {
		goto v
	}
	G = *(*int32)(unsafe.Add(a, _consts[14]))
	if u|G == 0 {
		goto w
	}
	if G == 27 {
		v = g
		goto d
	}
	if G != 0 {
		b = u
		goto b
	}
	v = g
d:
	if v != l {
		g = v
		goto u
	}
	b = l
b:
	if b < 0 {
		n = b
		goto c
	}
	if b == 0 {
		i = o
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U - b
	H = b + o
	if U != b {
		i = H
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if w != 0 {
		goto x
	}
y:
	W = k - b
	if 0 < W {
		k = W
		o = H
		p = b + p
		goto q
	}
	i = H
a:
	m.G0 = d + 272
	if 0 < i {
		j = j + i
		goto l
	}
	goto n
o:
	A = N
	goto p
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	i = n
	goto a
c:
	goto z
r:
	e = 0
A:
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = Q
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn12017(m, aa, d+264+e, 8-e)
	a = m.M
	if Q < q {
		goto B
	}
	B = *(*int32)(unsafe.Add(a, _consts[14]))
	if q|B == 0 {
		goto C
	}
	if B == 27 {
		r = e
		goto e
	}
	if B != 0 {
		C = q
		goto f
	}
	r = e
e:
	R = 8
	if r != R {
		e = r
		goto A
	}
	C = R
f:
	D = 0
	if C != 8 {
		n = D
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+264)))
	if ab == 0 {
		n = D
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+265)))
	if ac != 5 {
		n = D
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+269)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+268)))
	E = ae | af<<8
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	if E == 0 {
		i = o
		goto a
	}
	l = E
	goto s
B:
	r = e + q
	goto e
C:
	C = e
	goto f
t:
	f = 0
D:
	S = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = S
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = Fn12017(m, ag, f+p, k-f)
	a = m.M
	if S < s {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	if s|F == 0 {
		goto F
	}
	if F == 27 {
		t = f
		goto g
	}
	if F != 0 {
		b = s
		goto b
	}
	t = f
g:
	if t != k {
		f = t
		goto D
	}
	b = k
	goto b
E:
	t = f + s
	goto g
F:
	b = f
	goto b
v:
	v = g + u
	goto d
w:
	b = g
	goto b
x:
	h = 0
G:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = V
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = Fn12017(m, ai, h+d, w-h)
	a = m.M
	if V < x {
		goto H
	}
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	if x|I == 0 {
		goto I
	}
	if I == 27 {
		y = h
		goto h
	}
	if I != 0 {
		J = x
		goto i
	}
	y = h
h:
	if y != w {
		h = y
		goto G
	}
	J = w
i:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if J != aj {
		n = b
		goto c
	}
	goto y
H:
	y = h + x
	goto h
I:
	J = h
	goto i
}
func Fn12175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aj, ak, al, am, an, ao, N, r, O, ap, k, s, t, u, aq, ar int32
	var P, as, Q, R, S, v, at, au, T, av, aw, w, ax, c, ay, U int32
	var x, y, az, V, z, aA, W, l, f, A, X, d, Y, Z, aB, g int32
	var aC, aa, B, C, aD, ab, D, aE, ac, n, h, ad, ae, af, E, i int32
	var ag, aF, b, aG, aH, ah, aI, aJ, aK, F, aL, aM, ai, G, aN, aO int32
	var o, j, p, H, aP, aQ, q, I, J, aR, aS, K, e, aT int32
	var L int64
	aj = m.G0
	m.G0 = aj - 32
	ak = m.G0
	if ak < 0 {
		goto o
	}
	if l3 != 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, _consts[101]))
	if an == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, _consts[102]))
	if ao <= 0 {
		goto g
	}
	N = 0
	r = N
	O = N
q:
	ap = *(*int32)(unsafe.Add(a, _consts[101]))
	k = *(*int32)(unsafe.Add(a, uint32(ap+r)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if l1 != s {
		goto r
	}
s:
	S = 0
t:
	v = S
h:
	if v != 0 {
		goto i
	}
	if l2&1 != 0 {
		goto u
	}
v:
	if l2&2 == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if au != 0 {
		goto j
	}
i:
	T = O + 1
	av = *(*int32)(unsafe.Add(a, _consts[102]))
	if T < av {
		r = r + 4
		O = T
		goto q
	}
g:
	aw = Fn27963(m, l1, 9215177)
	a = m.M
	if aw != 0 {
		goto w
	}
	w = 0
	if l2&1 != 0 {
		goto x
	}
	d = w
	Y = w
y:
	Z = 2
	if l2&Z != 0 {
		goto z
	}
	i = 0
	ag = w
A:
	aF = *(*int32)(unsafe.Add(a, _consts[103]))
	b = m.T0[aF].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	aH = *(*int32)(unsafe.Add(a, _consts[104]))
	ah = m.T0[aH].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8762
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l5))) = b
	e = 0
b:
	aT = m.G0
	m.G0 = aT + 32
	return e
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	al = m.T0[l3].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l0, l2, l5)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		e = al
		goto b
	}
a:
	return 0
f:
	e = K
	goto b
l:
	if q == 0 {
		K = I
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if J != -1 {
		goto B
	}
C:
	aR = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[aR].(func(*base.Module, int32))(m, q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = I
	goto b
c:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H != -1 {
		goto D
	}
E:
	aP = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[aP].(func(*base.Module, int32))(m, j)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	q = o
	I = p
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(l5))) = k
	e = 0
	goto b
r:
	if l1 == 0 {
		goto F
	}
	if s == 0 {
		goto G
	}
	t = l1
	u = s
H:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[106]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[106]))))
	Q = ar - as
	if Q != 0 {
		S = Q
		goto t
	}
	R = 1
	if P != 0 {
		t = t + R
		u = u + R
		goto H
	}
	goto s
F:
	v = -1
	goto h
G:
	v = 1
	goto h
u:
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if at == 0 {
		goto i
	}
	goto v
w:
	e = 32
	goto b
x:
	ax = *(*int32)(unsafe.Add(a, _consts[103]))
	c = m.T0[ax].(func(*base.Module, int32) int32)(m, 4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if c == 0 {
		goto I
	}
	U = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	x = Fn27810(m, 9164328)
	a = m.M
	if x == U {
		goto m
	}
	y = Fn27810(m, l1)
	a = m.M
	if y == -1 {
		goto m
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[107]))))
	if uint32(az) < 216 {
		goto J
	}
m:
	*(*int32)(unsafe.Add(a, _consts[14])) = 28
	f = -1
d:
	if f == -1 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	d = c
	Y = 8761
	goto y
I:
	e = 2
	goto b
J:
	V = 1
	z = x<<(uint(V)%32) | y<<16 | V
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[107]))))
	W = aA - 202
	if 8 < uint32(W) {
		goto L
	}
	if int32(1)<<(uint(W)%32)&263 == 0 {
		goto M
	}
	l = Fn27977(m, 8)
	a = m.M
	if l == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	f = l
	goto d
L:
	f = z
	goto d
M:
	f = z
	goto d
N:
	f = -1
	goto d
K:
	A = 0
	X = *(*int32)(unsafe.Add(a, _consts[14]))
	if X == 28 {
		goto O
	}
	if X == 48 {
		goto P
	}
	o = A
	j = c
	p = 116
	goto c
O:
	o = A
	j = c
	p = 32
	goto c
P:
	o = A
	j = c
	p = 2
	goto c
z:
	aB = *(*int32)(unsafe.Add(a, _consts[103]))
	g = m.T0[aB].(func(*base.Module, int32) int32)(m, 4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if g != 0 {
		goto Q
	}
	E = Z
R:
	if d != 0 {
		o = g
		j = d
		p = E
		goto c
	}
	q = g
	I = E
	goto l
S:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	i = g
	ag = 8761
	goto A
Q:
	aa = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	B = Fn27810(m, l1)
	a = m.M
	if B == aa {
		goto n
	}
	C = Fn27810(m, 9164328)
	a = m.M
	if C == -1 {
		goto n
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[107]))))
	if uint32(aD) < 216 {
		goto T
	}
n:
	*(*int32)(unsafe.Add(a, _consts[14])) = 28
	h = -1
e:
	if h != -1 {
		goto S
	}
	ad = *(*int32)(unsafe.Add(a, _consts[14]))
	if ad == 48 {
		goto U
	}
	ae = 116
V:
	if ad == 28 {
		goto W
	}
	af = ae
X:
	E = af
	goto R
T:
	ab = 1
	D = B<<(uint(ab)%32) | C<<16 | ab
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[107]))))
	ac = aE - 202
	if 8 < uint32(ac) {
		goto Y
	}
	if int32(1)<<(uint(ac)%32)&263 == 0 {
		goto Z
	}
	n = Fn27977(m, 8)
	a = m.M
	if n == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	h = n
	goto e
Y:
	h = D
	goto e
Z:
	h = D
	goto e
aa:
	h = -1
	goto e
U:
	ae = 2
	goto V
W:
	af = 32
	goto X
k:
	aJ = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[aJ].(func(*base.Module, int32))(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if d != 0 {
		goto ab
	}
ac:
	ai = 2
	if i == 0 {
		K = ai
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G != -1 {
		goto ad
	}
ae:
	aN = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[aN].(func(*base.Module, int32))(m, i)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	K = ai
	goto f
ab:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F != -1 {
		goto af
	}
ag:
	aL = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[aL].(func(*base.Module, int32))(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto ac
af:
	if F&1 == 0 {
		goto ah
	}
ai:
	goto ag
ah:
	Fn27978(m, F)
	a = m.M
	goto ai
ad:
	if G&1 == 0 {
		goto aj
	}
ak:
	goto ae
aj:
	Fn27978(m, G)
	a = m.M
	goto ak
D:
	if H&1 == 0 {
		goto al
	}
am:
	goto E
al:
	Fn27978(m, H)
	a = m.M
	goto am
B:
	if J&1 == 0 {
		goto an
	}
ao:
	goto C
an:
	Fn27978(m, J)
	a = m.M
	goto ao
}
func Fn12252(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, e, R, k, S, T, U, V, W, X, q, r, s, y, h, z int32
	var i, A, B, Y, Z, C, aa, t, ab, D, b, ac, u, d, l, n int32
	var ad, c, E, v, f, F, ae, G, af, ag, H, ah, ai, aj, w, x int32
	var I, g, J, ak, K, al, am, L, an, ao, ap, j, aq, N, o, ar int32
	var as, at, au, av, O, P, aw, ax, p int32
	_ = V
	Q = m.G0
	e = Q - 16
	m.G0 = e
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+52)))
	if S&64 != 0 {
		q = k
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+20))
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if 249 < T-U {
		q = k
		goto g
	}
	V = Fn12331(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = X
g:
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32((s&223-65)&255) < 26 {
		goto h
	}
	if s == 95 {
		goto h
	}
	if s != 58 {
		goto i
	}
h:
	if R&8 != 0 {
		goto k
	}
	y = 50000
l:
	h = 1
m:
	z = h + r
	i = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32((i-48)&255) < 10 {
		goto d
	}
	if uint32((i&223-65)&255) < 26 {
		goto d
	}
	A = i - 45
	if int32(1)<<(uint(A)%32)&8195 != 0 {
		goto n
	}
	B = 0
o:
	if B != 0 {
		goto d
	}
	if i == 95 {
		goto d
	}
	if i == 0 {
		goto i
	}
	if 0 <= base.I32_extend8_s(i) {
		goto p
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	b = Fn12335(m, l0, e+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	u = int32(uint32(D)>>17) & 1
	if u == 0 {
		goto q
	}
	switch b - 47 {
	case 0, 15:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto r
	default:
	}
	if b == 32 {
		goto c
	}
r:
	if b <= 255 {
		goto s
	}
	n = 1
	ad = Fn12241(m, b, 23246836)
	a = m.M
	if ad != 0 {
		c = n
		goto a
	}
	if b == 12295 {
		c = n
		goto a
	}
	if uint32(b-19968) < 20902 {
		c = n
		goto a
	}
	if uint32(b-12321) < 9 {
		c = n
		goto a
	}
c:
	c = 0
a:
	E = c
t:
	if E == 0 {
		p = 0
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ae == 10 {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ag + 1
v:
	if D&524288 != 0 {
		goto w
	}
	H = 50000
x:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v + F
	ah = Fn12335(m, l0, e+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = Fn12258(m, ah, u)
	a = m.M
	if aj != 0 {
		goto y
	}
	j = v
z:
	if H < j {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = *(*int32)(unsafe.Add(a, uint32(N)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if o-ar < j {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if au != 10 {
		goto j
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	if av != 13 {
		goto j
	}
	O = j ^ -1
C:
	P = Fn12158(m, at, O+o, j)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if P != 0 {
		p = P
		goto e
	}
D:
	Fn12324(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
f:
	p = 0
e:
	m.G0 = e + 16
	return p
b:
	return 0
k:
	y = 10000000
	goto l
p:
	if uint32(y) < uint32(h) {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	C = Fn12158(m, Z, r, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = z
	ab = *(*int32)(unsafe.Add(a, uint32(t)+32))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = ab + h
	if C == 0 {
		goto D
	}
	p = C
	goto e
d:
	h = h + 1
	goto m
n:
	B = base.B2i32(uint32(A) <= 13)
	goto o
E:
	Fn12329(m, l0, 110, 8828362)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto f
q:
	switch b - 47 {
	case 0, 15:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto F
	default:
	}
	if b == 32 {
		goto c
	}
F:
	d = 1
	if uint32(b&-33-65) < 26 {
		c = d
		goto a
	}
	if b == 58 {
		c = d
		goto a
	}
	if b == 95 {
		c = d
		goto a
	}
	if uint32(b-65536) < 917504 {
		c = d
		goto a
	}
	if uint32(b-65008) < 526 {
		c = d
		goto a
	}
	if uint32(b-63744) < 1232 {
		c = d
		goto a
	}
	if uint32(b-12289) < 43007 {
		c = d
		goto a
	}
	if uint32(b-11264) < 1008 {
		c = d
		goto a
	}
	if uint32(b-8304) < 288 {
		c = d
		goto a
	}
	if b&-2 == 8204 {
		c = d
		goto a
	}
	if uint32(b-895) < 7297 {
		c = d
		goto a
	}
	if uint32(b-880) < 14 {
		c = d
		goto a
	}
	if uint32(b-248) < 520 {
		c = d
		goto a
	}
	if uint32(b-192) < 23 {
		c = d
		goto a
	}
	if 31 <= uint32(b-216) {
		goto c
	}
	c = d
	goto a
s:
	l = 1
	if uint32(b-192) < 23 {
		c = l
		goto a
	}
	if uint32(b&-33-65) < 26 {
		c = l
		goto a
	}
	if 247 < b {
		c = l
		goto a
	}
	if uint32(b-216) < 31 {
		c = l
		goto a
	}
	E = base.B2i32(b == 95) | base.B2i32(b == 58)
	goto t
u:
	G = 1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = G
	af = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = af + G
	goto v
w:
	H = 10000000
	goto x
y:
	w = v
G:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w <= x^2147483647 {
		goto H
	}
	I = 0
I:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ak == 10 {
		goto J
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = am + 1
K:
	L = w + I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x + J
	an = Fn12335(m, l0, e+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = Fn12258(m, an, u)
	a = m.M
	if ap != 0 {
		w = L
		goto G
	}
	j = L
	goto z
H:
	I = x
	goto I
J:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = K
	al = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = al + K
	goto K
A:
	Fn12329(m, l0, 110, 8828362)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto f
B:
	Fn12329(m, l0, 1, 8609219)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto f
j:
	O = 0 - j
	goto C
}
func Fn12342(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var W, d, X, A, Y, Z, B, aa, ab, e, ac, C, a, D, o, E int32
	var F, p, j, ad, q, ae, af, ag, f, ah, ai, G, r, H, b, h int32
	var aj, ak, al, I, am, k, l, J, n, s, t, u, an, ao, K, ap int32
	var L, N, O, v, P, aq, ar, as, Q, at, i, au, R, S, T, w int32
	var av, U, aw, x, y, z, ax, ay, g, V, az, aA int32
	W = m.G0
	d = W - 48
	m.G0 = d
	X = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	A = *(*int32)(unsafe.Add(c, uint32(X)+52))
	if A&1 != 0 {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+362)))
	if Y&32 != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if Z != 0 {
		goto p
	}
	B = 1
q:
	aa = *(*int32)(unsafe.Add(c, uint32(l0)+512))
	ab = *(*int32)(unsafe.Add(c, uint32(l0)+516))
	e = Fn12178(m, l1, B, aa, ab, d+44)
	c = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if e != 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	ag = *(*int32)(unsafe.Add(c, uint32(d)+44))
	f = Fn12338(m, af, ag)
	c = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	switch f - 1524 {
	case 0:
		goto s
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto g
	case 19:
		r = 2
		goto h
	default:
	}
	if f == 0 {
		goto t
	}
	if f != 1500 {
		goto g
	}
s:
	ai = *(*int32)(unsafe.Add(c, uint32(l0)+104))
	if ai != 0 {
		goto u
	}
	G = 1
v:
	r = G
h:
	switch f - 1 {
	case 0:
		goto w
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		H = 8782231
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 17:
		goto E
	case 18:
		goto F
	case 19:
		goto G
	case 20:
		goto H
	case 22:
		goto I
	case 23:
		goto J
	case 24:
		goto K
	case 31:
		goto L
	case 32:
		goto M
	case 33:
		goto N
	case 35, 36:
		goto O
	case 37:
		goto P
	case 38:
		goto Q
	case 42:
		goto R
	case 43:
		goto S
	case 45:
		goto T
	case 47:
		goto U
	case 48:
		goto V
	case 49:
		goto W
	case 50:
		goto X
	case 51:
		goto Y
	case 53:
		goto Z
	case 54:
		goto aa
	case 55:
		goto ab
	case 56:
		goto ac
	case 58:
		goto ad
	case 59:
		goto ae
	case 60:
		goto af
	case 61:
		goto ag
	case 63:
		goto ah
	case 66:
		goto ai
	case 68:
		goto aj
	case 69:
		goto ak
	case 70:
		goto al
	case 72:
		goto am
	case 73:
		goto an
	case 74:
		goto ao
	case 77:
		goto ap
	case 78:
		goto aq
	case 79:
		goto ar
	case 80:
		goto as
	case 81:
		goto at
	case 82:
		goto au
	case 83:
		goto av
	case 84:
		goto aw
	case 85:
		goto ax
	case 87:
		goto ay
	case 88:
		goto az
	case 91:
		goto aA
	case 94:
		goto aB
	case 95:
		goto aC
	case 109:
		goto aD
	case 113:
		goto aE
	case 114:
		goto i
	case 115:
		goto aF
	case 116:
		goto aG
	case 117:
		goto aH
	default:
	}
	switch f - 1500 {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	case 5:
		goto aN
	case 6:
		goto aO
	case 7:
		goto aP
	case 8:
		goto aQ
	case 9:
		goto aR
	case 10:
		goto aS
	case 11:
		goto aT
	case 12:
		goto aU
	case 13:
		goto aV
	case 14:
		goto aW
	case 15:
		goto i
	case 16:
		goto aX
	case 17:
		goto aY
	case 18:
		goto aZ
	case 19:
		goto a0
	case 20:
		goto a1
	case 21:
		goto a2
	case 22:
		goto a3
	case 23:
		goto a4
	case 24:
		goto a5
	case 25:
		goto a6
	case 26:
		goto a7
	case 27:
		goto a8
	case 28:
		goto a9
	case 29:
		goto ba
	case 30:
		goto bb
	case 31:
		goto bc
	case 32:
		goto bd
	case 33:
		goto be
	case 34:
		goto bf
	case 35:
		goto bg
	case 36:
		goto bh
	case 37:
		goto bi
	case 38:
		goto bj
	case 39:
		goto bk
	case 40:
		goto bl
	case 41:
		goto bm
	case 42:
		goto bn
	case 43:
		goto bo
	case 44:
		goto bp
	case 45:
		goto bq
	case 46:
		goto br
	case 47:
		goto bs
	case 48:
		goto bt
	case 49:
		goto bu
	case 50:
		goto bv
	case 51:
		goto bw
	case 52:
		goto bx
	case 53:
		goto by
	case 54:
		goto bz
	case 55:
		goto bA
	case 56:
		goto bB
	case 57:
		goto bC
	default:
	}
x:
	H = 8847984
A:
	b = H
a:
	h = 0
	*(*int32)(unsafe.Add(c, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(c, uint32(d))) = b
	Fn12326(m, l0, 8, f, r, h, h, h, h, 9313814, d)
	c = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
j:
	ak = *(*int32)(unsafe.Add(c, _consts[105]))
	m.T0[ak].(func(*base.Module, int32))(m, l1)
	c = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
bD:
	m.G0 = d + 48
	return
d:
	V = *(*int32)(unsafe.Add(c, uint32(l0)+24))
	if V != 0 {
		goto bE
	}
k:
	*(*int32)(unsafe.Add(c, uint32(l0)+24)) = g
	goto bD
f:
	switch A&14 - 2 {
	case 0:
		k = 23247664
		l = 9164328
		goto e
	default:
		g = l1
		goto d
	case 2:
		goto bF
	case 4:
		goto bG
	}
t:
	I = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	am = *(*int32)(unsafe.Add(c, uint32(I)+52))
	*(*int32)(unsafe.Add(c, uint32(I)+52)) = am | 16
	g = l1
	goto d
p:
	B = 5
	goto q
c:
	return
r:
	switch e - 1 {
	case 0:
		goto bH
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto bI
	case 3:
		goto bJ
	case 4:
		goto bK
	case 5:
		C = 8782231
		goto bL
	case 6:
		goto bM
	case 7:
		goto bN
	case 8:
		goto bO
	case 17:
		goto bP
	case 18:
		goto bQ
	case 19:
		goto bR
	case 20:
		goto bS
	case 22:
		goto bT
	case 23:
		goto bU
	case 24:
		goto bV
	case 31:
		goto bW
	case 32:
		goto bX
	case 33:
		goto bY
	case 35, 36:
		goto bZ
	case 37:
		goto b0
	case 38:
		goto b1
	case 42:
		goto b2
	case 43:
		goto b3
	case 45:
		goto b4
	case 47:
		goto b5
	case 48:
		goto b6
	case 49:
		goto b7
	case 50:
		goto b8
	case 51:
		goto b9
	case 53:
		goto ca
	case 54:
		goto cb
	case 55:
		goto cc
	case 56:
		goto cd
	case 58:
		goto ce
	case 59:
		goto cf
	case 60:
		goto cg
	case 61:
		goto ch
	case 63:
		goto ci
	case 66:
		goto cj
	case 68:
		goto ck
	case 69:
		goto cl
	case 70:
		goto cm
	case 72:
		goto cn
	case 73:
		goto co
	case 74:
		goto cp
	case 77:
		goto cq
	case 78:
		goto cr
	case 79:
		goto cs
	case 80:
		goto ct
	case 81:
		goto cu
	case 82:
		goto cv
	case 83:
		goto cw
	case 84:
		goto cx
	case 85:
		goto cy
	case 87:
		goto cz
	case 88:
		goto cA
	case 91:
		goto cB
	case 94:
		goto cC
	case 95:
		goto cD
	case 109:
		goto cE
	case 113:
		goto cF
	case 114:
		goto l
	case 115:
		goto cG
	case 116:
		goto cH
	case 117:
		goto cI
	default:
	}
	switch e - 1500 {
	case 0:
		goto cJ
	case 1:
		goto cK
	case 2:
		goto cL
	case 3:
		goto cM
	case 4:
		goto cN
	case 5:
		goto cO
	case 6:
		goto cP
	case 7:
		goto cQ
	case 8:
		goto cR
	case 9:
		goto cS
	case 10:
		goto cT
	case 11:
		goto cU
	case 12:
		goto cV
	case 13:
		goto cW
	case 14:
		goto cX
	case 15:
		goto l
	case 16:
		goto cY
	case 17:
		goto cZ
	case 18:
		goto c0
	case 19:
		goto c1
	case 20:
		goto c2
	case 21:
		goto c3
	case 22:
		goto c4
	case 23:
		goto c5
	case 24:
		goto c6
	case 25:
		goto c7
	case 26:
		goto c8
	case 27:
		goto c9
	case 28:
		goto da
	case 29:
		goto db
	case 30:
		goto dc
	case 31:
		goto dd
	case 32:
		goto de
	case 33:
		goto df
	case 34:
		goto dg
	case 35:
		goto dh
	case 36:
		goto di
	case 37:
		goto dj
	case 38:
		goto dk
	case 39:
		goto dl
	case 40:
		goto dm
	case 41:
		goto dn
	case 42:
		goto do
	case 43:
		goto dp
	case 44:
		goto dq
	case 45:
		goto dr
	case 46:
		goto ds
	case 47:
		goto dt
	case 48:
		goto du
	case 49:
		goto dv
	case 50:
		goto dw
	case 51:
		goto dx
	case 52:
		goto dy
	case 53:
		goto dz
	case 54:
		goto dA
	case 55:
		goto dB
	case 56:
		goto dC
	case 57:
		goto dD
	default:
	}
bI:
	C = 8847984
bL:
	a = C
b:
	D = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if D != 0 {
		goto dE
	}
	o = 1
dF:
	E = 3
	if D != 0 {
		goto dG
	}
	F = E
dH:
	if e != 32 {
		goto dI
	}
	p = F
dJ:
	if l1 == 0 {
		goto dK
	}
	*(*int32)(unsafe.Add(c, uint32(d)+36)) = l1
	*(*int32)(unsafe.Add(c, uint32(d)+32)) = a
	q = 0
	Fn12326(m, l0, o, e, p, l1, q, q, q, 9312218, d+32)
	c = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	goto j
dD:
	a = 8704451
	goto b
dC:
	a = 8403380
	goto b
dB:
	a = 8796871
	goto b
dA:
	a = 8796945
	goto b
dz:
	a = 8719826
	goto b
dy:
	a = 8913087
	goto b
dx:
	a = 8907313
	goto b
dw:
	a = 8484498
	goto b
dv:
	a = 8590991
	goto b
du:
	a = 8710124
	goto b
dt:
	a = 8436728
	goto b
ds:
	a = 8591069
	goto b
dr:
	a = 8590796
	goto b
dq:
	a = 8589328
	goto b
dp:
	a = 8392755
	goto b
do:
	a = 8721439
	goto b
dn:
	a = 8437914
	goto b
dm:
	a = 8511675
	goto b
dl:
	a = 8722333
	goto b
dk:
	a = 8698073
	goto b
dj:
	a = 8843456
	goto b
di:
	a = 8816206
	goto b
dh:
	a = 8897885
	goto b
dg:
	a = 8510638
	goto b
df:
	a = 8659806
	goto b
de:
	a = 8902004
	goto b
dd:
	a = 8391051
	goto b
dc:
	a = 8396211
	goto b
db:
	a = 8903988
	goto b
da:
	a = 8872648
	goto b
c9:
	a = 8874390
	goto b
c8:
	a = 8838796
	goto b
c7:
	a = 8588863
	goto b
c6:
	a = 8395825
	goto b
c5:
	a = 8872672
	goto b
c4:
	a = 8698000
	goto b
c3:
	a = 8750773
	goto b
c2:
	a = 8736022
	goto b
c1:
	a = 8533634
	goto b
c0:
	a = 8547728
	goto b
cZ:
	a = 8396337
	goto b
cY:
	a = 8588482
	goto b
cX:
	a = 8711800
	goto b
cW:
	a = 8510551
	goto b
cV:
	a = 8843851
	goto b
cU:
	a = 8510759
	goto b
cT:
	a = 8501018
	goto b
cS:
	a = 8590169
	goto b
cR:
	a = 8934476
	goto b
cQ:
	a = 8543642
	goto b
cP:
	a = 8927668
	goto b
cO:
	a = 8394596
	goto b
cN:
	a = 8848283
	goto b
cM:
	a = 8582861
	goto b
cL:
	a = 8838233
	goto b
cK:
	a = 8929579
	goto b
cJ:
	a = 8592251
	goto b
bO:
	a = 8601802
	goto b
bW:
	a = 8762507
	goto b
cH:
	a = 8392786
	goto b
cG:
	a = 8551947
	goto b
l:
	a = 8464191
	goto b
cF:
	a = 8934763
	goto b
ct:
	a = 8762168
	goto b
cE:
	a = 8750872
	goto b
cD:
	a = 8669475
	goto b
cy:
	a = 8720911
	goto b
cx:
	a = 8935852
	goto b
bK:
	a = 8464673
	goto b
bJ:
	a = 8391071
	goto b
cq:
	a = 9265304
	goto b
cr:
	a = 8826196
	goto b
bX:
	a = 9286225
	goto b
bY:
	a = 9271275
	goto b
cp:
	a = 9268582
	goto b
co:
	a = 8880471
	goto b
cg:
	a = 8907543
	goto b
bT:
	a = 9268599
	goto b
cu:
	a = 8817123
	goto b
cd:
	a = 8907029
	goto b
cc:
	a = 8917191
	goto b
ce:
	a = 8915280
	goto b
cC:
	a = 8906663
	goto b
cf:
	a = 8481132
	goto b
cI:
	a = 8481272
	goto b
cv:
	a = 8906954
	goto b
cn:
	a = 9268569
	goto b
bS:
	a = 8481211
	goto b
cb:
	a = 8907108
	goto b
ca:
	a = 8907146
	goto b
ck:
	a = 8906991
	goto b
b9:
	a = 8907068
	goto b
b8:
	a = 8660290
	goto b
cj:
	a = 8660250
	goto b
b7:
	a = 8660208
	goto b
cB:
	a = 8895295
	goto b
cw:
	a = 8917005
	goto b
b6:
	a = 8660751
	goto b
b5:
	a = 8806536
	goto b
ci:
	a = 8826742
	goto b
b4:
	a = 8825374
	goto b
cs:
	a = 9235406
	goto b
cm:
	a = 8753033
	goto b
cl:
	a = 8753184
	goto b
ch:
	a = 8460261
	goto b
b3:
	a = 8907211
	goto b
b2:
	a = 8907181
	goto b
b0:
	a = 8538880
	goto b
b1:
	a = 8907287
	goto b
cz:
	a = 8481169
	goto b
bZ:
	a = 8907258
	goto b
cA:
	a = 8626288
	goto b
bV:
	a = 9268624
	goto b
bU:
	a = 8825789
	goto b
bR:
	a = 8745530
	goto b
bQ:
	a = 8745492
	goto b
bP:
	a = 8464618
	goto b
bH:
	a = 8590594
	goto b
bN:
	a = 8783238
	goto b
bM:
	a = 8782266
	goto b
dE:
	o = 5
	goto dF
dG:
	F = 2
	goto dH
dI:
	p = E
	goto dJ
dK:
	*(*int32)(unsafe.Add(c, uint32(d)+16)) = a
	j = 0
	Fn12326(m, l0, o, e, p, j, j, j, j, 9313814, d+16)
	c = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	goto j
g:
	r = 3
	goto h
u:
	G = 2
	goto v
bC:
	b = 8704451
	goto a
bB:
	b = 8403380
	goto a
bA:
	b = 8796871
	goto a
bz:
	b = 8796945
	goto a
by:
	b = 8719826
	goto a
bx:
	b = 8913087
	goto a
bw:
	b = 8907313
	goto a
bv:
	b = 8484498
	goto a
bu:
	b = 8590991
	goto a
bt:
	b = 8710124
	goto a
bs:
	b = 8436728
	goto a
br:
	b = 8591069
	goto a
bq:
	b = 8590796
	goto a
bp:
	b = 8589328
	goto a
bo:
	b = 8392755
	goto a
bn:
	b = 8721439
	goto a
bm:
	b = 8437914
	goto a
bl:
	b = 8511675
	goto a
bk:
	b = 8722333
	goto a
bj:
	b = 8698073
	goto a
bi:
	b = 8843456
	goto a
bh:
	b = 8816206
	goto a
bg:
	b = 8897885
	goto a
bf:
	b = 8510638
	goto a
be:
	b = 8659806
	goto a
bd:
	b = 8902004
	goto a
bc:
	b = 8391051
	goto a
bb:
	b = 8396211
	goto a
ba:
	b = 8903988
	goto a
a9:
	b = 8872648
	goto a
a8:
	b = 8874390
	goto a
a7:
	b = 8838796
	goto a
a6:
	b = 8588863
	goto a
a5:
	b = 8395825
	goto a
a4:
	b = 8872672
	goto a
a3:
	b = 8698000
	goto a
a2:
	b = 8750773
	goto a
a1:
	b = 8736022
	goto a
a0:
	b = 8533634
	goto a
aZ:
	b = 8547728
	goto a
aY:
	b = 8396337
	goto a
aX:
	b = 8588482
	goto a
aW:
	b = 8711800
	goto a
aV:
	b = 8510551
	goto a
aU:
	b = 8843851
	goto a
aT:
	b = 8510759
	goto a
aS:
	b = 8501018
	goto a
aR:
	b = 8590169
	goto a
aQ:
	b = 8934476
	goto a
aP:
	b = 8543642
	goto a
aO:
	b = 8927668
	goto a
aN:
	b = 8394596
	goto a
aM:
	b = 8848283
	goto a
aL:
	b = 8582861
	goto a
aK:
	b = 8838233
	goto a
aJ:
	b = 8929579
	goto a
aI:
	b = 8592251
	goto a
D:
	b = 8601802
	goto a
L:
	b = 8762507
	goto a
aG:
	b = 8392786
	goto a
aF:
	b = 8551947
	goto a
i:
	b = 8464191
	goto a
aE:
	b = 8934763
	goto a
as:
	b = 8762168
	goto a
aD:
	b = 8750872
	goto a
aC:
	b = 8669475
	goto a
ax:
	b = 8720911
	goto a
aw:
	b = 8935852
	goto a
z:
	b = 8464673
	goto a
y:
	b = 8391071
	goto a
ap:
	b = 9265304
	goto a
aq:
	b = 8826196
	goto a
M:
	b = 9286225
	goto a
N:
	b = 9271275
	goto a
ao:
	b = 9268582
	goto a
an:
	b = 8880471
	goto a
af:
	b = 8907543
	goto a
I:
	b = 9268599
	goto a
at:
	b = 8817123
	goto a
ac:
	b = 8907029
	goto a
ab:
	b = 8917191
	goto a
ad:
	b = 8915280
	goto a
aB:
	b = 8906663
	goto a
ae:
	b = 8481132
	goto a
aH:
	b = 8481272
	goto a
au:
	b = 8906954
	goto a
am:
	b = 9268569
	goto a
H:
	b = 8481211
	goto a
aa:
	b = 8907108
	goto a
Z:
	b = 8907146
	goto a
aj:
	b = 8906991
	goto a
Y:
	b = 8907068
	goto a
X:
	b = 8660290
	goto a
ai:
	b = 8660250
	goto a
W:
	b = 8660208
	goto a
aA:
	b = 8895295
	goto a
av:
	b = 8917005
	goto a
V:
	b = 8660751
	goto a
U:
	b = 8806536
	goto a
ah:
	b = 8826742
	goto a
T:
	b = 8825374
	goto a
ar:
	b = 9235406
	goto a
al:
	b = 8753033
	goto a
ak:
	b = 8753184
	goto a
ag:
	b = 8460261
	goto a
S:
	b = 8907211
	goto a
R:
	b = 8907181
	goto a
P:
	b = 8538880
	goto a
Q:
	b = 8907287
	goto a
ay:
	b = 8481169
	goto a
O:
	b = 8907258
	goto a
az:
	b = 8626288
	goto a
K:
	b = 9268624
	goto a
J:
	b = 8825789
	goto a
G:
	b = 8745530
	goto a
F:
	b = 8745492
	goto a
E:
	b = 8464618
	goto a
w:
	b = 8590594
	goto a
C:
	b = 8783238
	goto a
B:
	b = 8782266
	goto a
e:
	J = *(*int32)(unsafe.Add(c, uint32(k)))
	if J != 0 {
		goto dL
	}
dM:
	Fn12242(m, l0, 113, 9345592, l1, l)
	c = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(c, _consts[105]))
	m.T0[ar].(func(*base.Module, int32))(m, l1)
	c = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	Q = Fn12622(m, l)
	c = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	if Q != 0 {
		g = Q
		goto d
	}
	if l0 == 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+172)) = -1
	R = 2
	*(*int32)(unsafe.Add(c, uint32(l0)+84)) = R
	*(*int32)(unsafe.Add(c, uint32(l0)+212)) = R
	S = 0
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = S
	T = *(*int32)(unsafe.Add(c, uint32(l0)+496))
	if T != 0 {
		goto dO
	}
	w = *(*int32)(unsafe.Add(c, uint32(l0)))
	av = *(*int32)(unsafe.Add(c, uint32(w)+108))
	if av != -554844497 {
		goto m
	}
	U = *(*int32)(unsafe.Add(c, uint32(w)+124))
	if U == 0 {
		goto m
	}
	x = U
	y = 0
	z = 4
n:
	ax = *(*int32)(unsafe.Add(c, uint32(l0+z)))
	Fn12202(m, x, y, ax, 1, l0+384)
	c = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	g = S
	goto d
bG:
	k = 23247696
	l = 9117502
	goto e
bF:
	k = 23247680
	l = 9113341
	goto e
dL:
	n = J
	s = k + 4
dP:
	if l1 != n {
		goto dQ
	}
dR:
	O = 0
dS:
	v = O
o:
	if v == 0 {
		g = l1
		goto d
	}
	P = *(*int32)(unsafe.Add(c, uint32(s)))
	if P != 0 {
		n = P
		s = s + 4
		goto dP
	}
	goto dM
dQ:
	if l1 == 0 {
		goto dT
	}
	if n == 0 {
		goto dU
	}
	t = l1
	u = n
dV:
	an = int32(*(*uint8)(unsafe.Add(c, uint32(t))))
	ao = int32(*(*uint8)(unsafe.Add(c, uint32(an)+uint32(_consts[106]))))
	K = int32(*(*uint8)(unsafe.Add(c, uint32(u))))
	ap = int32(*(*uint8)(unsafe.Add(c, uint32(K)+uint32(_consts[106]))))
	L = ao - ap
	if L != 0 {
		O = L
		goto dS
	}
	N = 1
	if K != 0 {
		t = t + N
		u = u + N
		goto dV
	}
	goto dR
dT:
	v = -1
	goto o
dU:
	v = 1
	goto o
dN:
	i = 0
	Fn12202(m, i, i, i, 1, i)
	c = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	g = i
	goto d
dO:
	x = T
	y = 0
	z = 500
	goto n
m:
	aw = *(*int32)(unsafe.Add(c, uint32(w)+88))
	x = 0
	y = aw
	z = 4
	goto n
bE:
	az = *(*int32)(unsafe.Add(c, _consts[105]))
	m.T0[az].(func(*base.Module, int32))(m, V)
	c = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	goto k
	goto k
}
func Fn12471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, a2, c, w, Y, a3, Z, k, a4, q, aa, h, r, a5, ab, ac int32
	var x, y, a6, a7, ad, a8, ae, af, ag, ah, z, ai, A, B, a9, ba int32
	var aj, bb, ak, al, am, an, C, ao, D, E, bc, bd, ap, be, aq, ar int32
	var as, at, bf, bg, au, s, av, aw, ax, i, f, bh, bi, bj, bk, bl int32
	var ay, bm, az, g, bn, F, aA, G, H, aB, bo, aC, t, bp, u, aD int32
	var I, J, aE, bq, aF, v, aG, br, bs, bt, bu, bv, bw, l, bx, by int32
	var aH, bz, bA, bB, bC, bD, bE, bF, n, aI, K, L, N, bG, aJ, aK int32
	var O, aL, aM, d, aN, P, Q, R, bH, aO, aP, S, aQ, aR, aS, T int32
	var U, V, bI, aT, aU, W, aV, aW, o, aX, j, X, aY, aZ, bJ, bK int32
	var bL, bM, a0, a1, bN, e, b int32
	p = 0
	a2 = m.G0
	c = a2 - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	w = 1
	if l2 == p {
		b = w
		goto a
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y
	if l0|l1 == Y {
		b = w
		goto a
	}
	if l1 != 0 {
		goto o
	}
p:
	if l0 != 0 {
		k = l0
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Z != 0 {
		k = Z
		goto h
	}
	aw = 0
	ax = 1
q:
	i = l1
	f = p
r:
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch bh - 1 {
	case 0:
		goto s
	default:
		o = f
	case 16:
		goto t
	}
e:
	aX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aX != 0 {
		i = aX
		f = o
		goto r
	}
	j = o
u:
	if ax != 0 {
		e = j
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if X == 0 {
		e = j
		goto c
	}
	if j != 0 {
		goto v
	}
	a0 = X
w:
	a1 = Fn12622(m, a0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	if a1 != 0 {
		e = a1
		goto c
	}
	b = -1
a:
	m.G0 = c + 16
	return b
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a3 == 18 {
		b = w
		goto a
	}
	goto p
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	b = 0
	goto a
v:
	aZ = Fn12513(m, j, X, c+8)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[bK].(func(*base.Module, int32))(m, j)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	if aZ != 0 {
		b = aZ
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = bM
	goto c
x:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if aY != 0 {
		a0 = aY
		goto w
	}
	e = p
	goto c
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a4 == 13 {
		goto y
	}
	if l1 == 0 {
		goto x
	}
	aw = k
	ax = 0
	goto q
y:
	q = 0
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aa == q {
		b = q
		goto a
	}
	h = aa
z:
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if r == 0 {
		b = q
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a5 != 1 {
		s = 24
		goto d
	}
	ab = 12
	ac = 8708661
	if r != ac {
		goto A
	}
B:
	ag = 0
C:
	ah = ag
D:
	if ah == 0 {
		s = ab
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = 8948223
	if z != ai {
		goto E
	}
F:
	am = 0
G:
	an = am
H:
	if an == 0 {
		s = ab
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ao = 8801599
	if C != ao {
		goto I
	}
J:
	as = 0
K:
	at = as
L:
	if at != 0 {
		s = 24
		goto d
	}
	bf = Fn12469(m, h, 8770790, 0, c+12)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if bf < 0 {
		goto M
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au != 0 {
		e = au
		goto c
	}
	b = 1
	goto a
N:
	b = q
	goto a
d:
	av = *(*int32)(unsafe.Add(a, uint32(s+h)))
	if av != 0 {
		h = av
		goto z
	}
	goto N
A:
	if r == 0 {
		goto O
	}
	x = r
	y = ac
P:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[106]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[106]))))
	ae = a7 - a8
	if ae != 0 {
		ag = ae
		goto C
	}
	af = 1
	if ad != 0 {
		x = x + af
		y = y + af
		goto P
	}
	goto B
O:
	ah = -1
	goto D
E:
	if z == 0 {
		goto Q
	}
	A = z
	B = ai
R:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[106]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[106]))))
	ak = ba - bb
	if ak != 0 {
		am = ak
		goto G
	}
	al = 1
	if aj != 0 {
		A = A + al
		B = B + al
		goto R
	}
	goto F
Q:
	an = -1
	goto H
I:
	if C == 0 {
		goto S
	}
	D = C
	E = ao
T:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[106]))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[106]))))
	aq = bd - be
	if aq != 0 {
		as = aq
		goto K
	}
	ar = 1
	if ap != 0 {
		D = D + ar
		E = E + ar
		goto T
	}
	goto J
S:
	at = -1
	goto L
b:
	return 0
M:
	b = -1
	goto a
s:
	az = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if az == 0 {
		o = f
		goto e
	}
	g = az
U:
	bn = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if bn == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = 8801599
	if F == aA {
		goto V
	}
	if F == 0 {
		goto W
	}
	G = F
	H = aA
X:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aB != bo {
		goto Y
	}
	aC = 1
	if aB != 0 {
		G = G + aC
		H = H + aC
		goto X
	}
	t = 1
f:
	if t == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+36))
	u = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if u == 8873668 {
		goto j
	}
	aD = 8873668
	if u == aD {
		goto Z
	}
	if u == 0 {
		goto aa
	}
	I = u
	J = aD
ab:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aE != bq {
		goto ac
	}
	aF = 1
	if aE != 0 {
		I = I + aF
		J = J + aF
		goto ab
	}
	v = 1
g:
	if v != 0 {
		goto j
	}
i:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aG != 0 {
		g = aG
		goto U
	}
	o = f
	goto e
t:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if bi == 0 {
		j = f
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[bj].(func(*base.Module, int32))(m, f)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)+64))
	ay = Fn12622(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if ay != 0 {
		e = ay
		goto c
	}
	b = -1
	goto a
ad:
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch br - 2 {
	case 0:
		goto ae
	default:
	case 14:
		goto af
	}
ag:
	bx = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[bx].(func(*base.Module, int32))(m, f)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	b = -1
	goto a
j:
	goto ad
V:
	t = 1
	goto f
W:
	t = 0
	goto f
Y:
	t = 0
	goto f
Z:
	v = 1
	goto g
aa:
	v = 0
	goto g
ac:
	v = 0
	goto g
ah:
	if f != 0 {
		goto ai
	}
	n = l
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	aI = 9214043
	if n == aI {
		goto k
	}
	if n == 0 {
		goto ak
	}
	K = n
	L = aI
	N = 6
al:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aK = bG - aJ
	if aK != 0 {
		aL = aK
		goto am
	}
	if N == 0 {
		goto k
	}
	O = 1
	if aJ != 0 {
		K = K + O
		L = L + O
		N = N - O
		goto al
	}
k:
	aL = 0
am:
	aM = aL
an:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aM == 0 {
		e = d
		goto c
	}
	aN = 9214051
	if d == aN {
		goto l
	}
	if d == 0 {
		goto ao
	}
	P = d
	Q = aN
	R = 5
ap:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aP = bH - aO
	if aP != 0 {
		aQ = aP
		goto aq
	}
	if R == 0 {
		goto l
	}
	S = 1
	if aO != 0 {
		P = P + S
		Q = Q + S
		R = R - S
		goto ap
	}
l:
	aQ = 0
aq:
	aR = aQ
ar:
	if aR == 0 {
		e = d
		goto c
	}
	aS = 9157238
	if d == aS {
		goto m
	}
	if d == 0 {
		goto as
	}
	T = d
	U = aS
	V = 3
at:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aU = bI - aT
	if aU != 0 {
		aV = aU
		goto au
	}
	if V == 0 {
		goto m
	}
	W = 1
	if aT != 0 {
		T = T + W
		U = U + W
		V = V - W
		goto at
	}
m:
	aV = 0
au:
	aW = aV
av:
	if aW == 0 {
		e = d
		goto c
	}
	o = d
	goto e
n:
	if l != 0 {
		goto ah
	}
	goto ag
af:
	bu = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bv = Fn12622(m, bu)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	l = bv
	goto n
ae:
	bs = Fn12456(m, g)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	l = bs
	goto n
ai:
	aH = Fn12513(m, f, l, c+8)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[bB].(func(*base.Module, int32))(m, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[bD].(func(*base.Module, int32))(m, l)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	if aH != 0 {
		b = aH
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = bF
	goto aj
ak:
	aM = -1
	goto an
ao:
	aR = -1
	goto ar
as:
	aW = -1
	goto av
}
func Fn12532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, H, d, e, f, I, J, K, L, N, O, n, o, p, q, g int32
	var h, r, s, t, u, v, w, P, Q, R, S, x, T, U, V, y int32
	var W, X, z, Y, i, A, j, Z, aa, ab, b, B, ac, C, ad, k int32
	var D, l, ae, af, ag, c, E, ah, F, ai, aj, ak, al, am, an, ao int32
	var ap, aq int32
	_, _ = Q, U
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < 0 {
		goto e
	}
	if l2 == 0 {
		goto a
	}
	d = Fn27955(m, l0)
	a = m.M
	e = l1 - d
	if e <= 49 {
		goto f
	}
	if l3 != 0 {
		goto g
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch N - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
	}
b:
	F = Fn27955(m, l0)
	a = m.M
	if uint32(l1-F) < 3 {
		goto a
	}
	if l3 != 0 {
		goto m
	}
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch aj - 2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
a:
	aq = m.G0
	m.G0 = aq + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if e < 5 {
		goto a
	}
	f = l0 + d
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f-1))))
	if I == 46 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	goto a
g:
	L = 40
	*(*uint16)(unsafe.Add(a, uint32(l0+d))) = uint16(L)
	goto h
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	Fn12532(m, l0, l1, C, base.B2i32(uint32(ad-3) < 2))
	a = m.M
	k = Fn27955(m, l0)
	a = m.M
	D = l1 - k
	if D <= 49 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+k))) = 2128928
	c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 3 {
		goto s
	}
t:
	Fn12532(m, l0, l1, c, 1)
	a = m.M
	goto b
k:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn12532(m, l0, l1, z, base.B2i32(uint32(Y-3) < 2))
	a = m.M
	i = Fn27955(m, l0)
	a = m.M
	A = l1 - i
	if A <= 49 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+i))) = 2108448
	b = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != 4 {
		goto v
	}
w:
	Fn12532(m, l0, l1, b, 1)
	a = m.M
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto x
	}
	o = Fn27955(m, n)
	a = m.M
	p = 0
	if p < o {
		goto y
	}
	q = p
z:
	g = q
A:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if h != 0 {
		goto B
	}
	v = g
C:
	if v+10 <= e {
		goto D
	}
	V = Fn27955(m, l0)
	a = m.M
	y = V + l0
	W = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	*(*uint8)(unsafe.Add(a, uint32(y)+4)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	goto a
i:
	O = Fn27955(m, l0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(O+l0))) = 18388512781062179
	goto b
x:
	g = 0
	goto A
y:
	q = o
	goto z
B:
	if h == 0 {
		goto E
	}
	r = Fn27955(m, h)
	a = m.M
	s = 0
	if s < r {
		goto F
	}
	t = s
G:
	u = t
H:
	v = u + g + 1
	goto C
E:
	u = 0
	goto H
F:
	t = r
	goto G
D:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if w != 0 {
		goto I
	}
J:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto b
	}
	T = Fn27955(m, l0)
	a = m.M
	U = Fn27949(m, T+l0, x)
	a = m.M
	goto b
I:
	P = Fn27955(m, l0)
	a = m.M
	Q = Fn27949(m, P+l0, w)
	a = m.M
	R = Fn27955(m, l0)
	a = m.M
	S = 58
	*(*uint16)(unsafe.Add(a, uint32(R+l0))) = uint16(S)
	goto J
u:
	if A < 5 {
		goto a
	}
	j = l0 + i
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if Z == 46 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	goto a
c:
	Fn12532(m, l0, l1, b, 0)
	a = m.M
	goto b
v:
	if B == 2 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac == 1 {
		goto c
	}
	goto w
r:
	if D < 5 {
		goto a
	}
	l = l0 + k
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l-1))))
	if ae == 46 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	goto a
d:
	Fn12532(m, l0, l1, c, 0)
	a = m.M
	goto b
s:
	if E == 2 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah == 1 {
		goto d
	}
	goto t
m:
	ai = 41
	*(*uint16)(unsafe.Add(a, uint32(l0+F))) = uint16(ai)
	goto n
q:
	ao = Fn27955(m, l0)
	a = m.M
	ap = 43
	*(*uint16)(unsafe.Add(a, uint32(ao+l0))) = uint16(ap)
	goto a
p:
	am = Fn27955(m, l0)
	a = m.M
	an = 42
	*(*uint16)(unsafe.Add(a, uint32(am+l0))) = uint16(an)
	goto a
o:
	ak = Fn27955(m, l0)
	a = m.M
	al = 63
	*(*uint16)(unsafe.Add(a, uint32(ak+l0))) = uint16(al)
	goto a
}
func Fn12788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, d, v, N, w, x, b, O, P, j, Q, y, R, z, A, c int32
	var S, T, k, U, f, V, B, e, C, W, X, Y, Z, aa, D, E int32
	var g, ab, F, q, ac, ad, r, ae, l, af, ag, G, s, h, ah, ai int32
	var H, i, aj, I, t, ak, al, u, am, n, an, ao, J, K, ap, o int32
	var aq, p, ar int32
	L = m.G0
	d = L - 32
	m.G0 = d
	if l1 == 0 {
		goto d
	}
	if l3 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if 0 < f {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f < g {
		goto h
	}
	if g <= 0 {
		goto i
	}
	if 107374182 < uint32(g) {
		goto j
	}
	F = 1
	q = int32(uint32(g+F)>>(uint(F)%32)) + g
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ad = *(*int32)(unsafe.Add(a, _consts[110]))
	r = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, ac, q*20)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if r == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = r
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	G = r
	s = ag
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = s + 1
	h = G + s*20
	*(*int32)(unsafe.Add(a, uint32(h))) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l4
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	i = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if H < i {
		goto n
	}
	if i <= 0 {
		goto o
	}
	if 536870911 < uint32(i) {
		goto p
	}
	I = 1
	t = int32(uint32(i+I)>>(uint(I)%32)) + i
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	al = *(*int32)(unsafe.Add(a, _consts[110]))
	u = m.T0[al].(func(*base.Module, int32, int32) int32)(m, ak, t<<2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if u == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = u
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	J = u
	K = ao
s:
	*(*int32)(unsafe.Add(a, uint32(J+K<<2))) = ai
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = ap + 1
a:
	m.G0 = d + 32
	return
d:
	v = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 9080726
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	b = 0
	O = Fn12213(m, b, b, b, b, b, 14, v, 3, b, x, w, b, N-w, 9312576, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if 0 <= O {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	j = 0
	Fn12202(m, j, j, j, 14, j)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto a
	}
b:
	return
e:
	y = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 9080676
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	c = 0
	S = Fn12213(m, c, c, c, c, c, 14, y, 3, c, A, z, c, R-z, 9312576, d+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if 0 <= S {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	k = 0
	Fn12202(m, k, k, k, 14, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto a
f:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	B = 20
	e = V + f*B - B
	C = f + 1
t:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if W != l2 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if X != Y {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if Z != l4 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aa == l5 {
		goto a
	}
c:
	D = 1
	E = C - D
	if uint32(D) < uint32(E) {
		e = e - 20
		C = E
		goto t
	}
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	p = 0
	Fn12202(m, p, p, p, 14, p)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	o = 0
	Fn12202(m, o, o, o, 14, o)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	G = ab
	s = f
	goto m
i:
	q = 8
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	l = 0
	Fn12202(m, l, l, l, 14, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	J = aj
	K = H
	goto s
o:
	t = 8
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	n = 0
	Fn12202(m, n, n, n, 14, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, n, o, p, q, r, s, b, t, g, f, h, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, i, Q, j, R, k, l, S, T, U, e int32
	_ = T
	d = 0
	if l0 == d {
		e = d
		goto a
	}
	if l1 == 0 {
		e = d
		goto a
	}
	if l2 == 0 {
		e = d
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if n != -554844497 {
		e = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if q != 0 {
		e = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if r != 0 {
		e = d
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, _consts[103]))
	b = m.T0[s].(func(*base.Module, int32) int32)(m, 152)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if b == 0 {
		e = d
		goto a
	}
	g = 0
	base.MemoryFill(m, b+12, g, int32(136))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -554844497
	*(*int32)(unsafe.Add(a, uint32(b))) = -599541215
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	f = b + 20
	if c == g {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u != 0 {
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 0 {
		goto h
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y != 0 {
		goto n
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if z != 0 {
		goto p
	}
q:
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A != 0 {
		goto r
	}
s:
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if B != 0 {
		goto t
	}
u:
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if C != 0 {
		goto v
	}
w:
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if D != 0 {
		goto x
	}
y:
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if E != 0 {
		goto z
	}
A:
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if F != 0 {
		goto B
	}
C:
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if G != 0 {
		goto D
	}
E:
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if H != 0 {
		goto F
	}
G:
	I = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if I != 0 {
		goto H
	}
I:
	J = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if J != 0 {
		goto J
	}
K:
	K = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if K != 0 {
		goto L
	}
M:
	L = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if L != 0 {
		goto N
	}
O:
	N = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if N != 0 {
		goto P
	}
Q:
	O = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if O != 0 {
		goto R
	}
S:
	P = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if P != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 8910
	i = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if i != 0 {
		goto V
	}
d:
	j = 8910
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 8912
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 8913
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 8914
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8915
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = R
	l = b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	S = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = S | 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	T = Fn12991(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	e = b
a:
	return e
c:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 8884
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 8885
	h = 8886
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 8887
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8888
	k = l0
	l = l0
	goto X
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8889
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8890
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 8891
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8892
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8893
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8894
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 8895
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8896
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8897
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8898
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 8899
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8900
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8901
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8902
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8903
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8904
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 8905
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 8906
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8907
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8908
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 8909
	goto U
V:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if i != Q {
		j = 8911
		goto W
	}
	goto d
	goto d
}
func Fn13408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, R, v, e, S, w, T, j, U, V, b, W, X, Y, x, Z int32
	var f, aa, ab, ac, k, ad, ae, af, ag, y, ah, z, A, ai, aj, ak int32
	var B, al, c, l, am, an, ao, n, ap, aq, ar, C, as, at, au, av int32
	var o, aw, ax, ay, D, az, E, p, aA, aB, aC, aD, q, r, aE, aF int32
	var s, F, aG, aH, aI, aJ, G, aK, aL, aM, aN, aO, H, aP, I, aQ int32
	var aR, J, K, aS, aT, aU, L, aV, N, O, g, aW, aX, aY, P, aZ int32
	var Q, a0, a1, a2, t, a3, h, a4, a5, i, a6, u int32
	_, _ = aK, aQ
	d = 0
	if l1 != 0 {
		goto m
	}
	if l2 != 0 {
		goto f
	}
	return 0
b:
	return u
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	w = *(*int32)(unsafe.Add(a, uint32(S)+64))
	if w == 0 {
		goto n
	}
	j = w
o:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+672))
	b = Fn16923(m, U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if b == 0 {
		goto p
	}
	if l1 != 0 {
		goto q
	}
	z = 0
	A = Fn16926(m, b, j, z, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if A != 0 {
		goto r
	}
s:
	if A != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn14960(m, 8975150, 467, 8716183)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 20, 524299, B, B)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	i = d
c:
	Fn16925(m, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	u = i
	goto b
m:
	if l1 == 0 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = R
u:
	if l2 != 0 {
		u = d
		goto b
	}
	if v == 0 {
		u = d
		goto b
	}
	goto f
t:
	v = -1
	goto u
n:
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	j = T
	goto o
a:
	return 0
p:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8975150, 455, 8716183)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 20, 524299, x, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = 0
	if l0 == l {
		n = l
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am != 0 {
		n = l
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+80))
	n = ao
h:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn16946(m, ar, aq&196608)
	a = m.M
	C = -1
	as = Fn16044(m, 25695984, 9035)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		o = C
		goto i
	}
	au = *(*int32)(unsafe.Add(a, _consts[111]))
	if au == 0 {
		o = C
		goto i
	}
	av = *(*int32)(unsafe.Add(a, _consts[112]))
	o = av
i:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ax = Fn15811(m, b+128, o, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		i = d
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+964))
	if D == 0 {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	E = az
w:
	if 0 < E {
		goto x
	}
y:
	p = 0
	if l0 == p {
		q = p
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aA != 0 {
		q = p
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+116))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+40))
	q = int32(uint32(aD)>>3) & 1
j:
	if q != 0 {
		goto d
	}
	r = 0
	if l0 == r {
		s = r
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE != 0 {
		s = r
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = aF
k:
	if s < 772 {
		goto d
	}
	F = 0
	aG = Fn13470(m, l0, 127, F, F)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 1 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aJ != 0 {
		goto z
	}
	G = 8595925
A:
	aK = Fn16935(m, b, G)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+956))
	if c == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I | 1
	aQ = Fn16943(m, c, aM)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
C:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+1956))
	if J != 0 {
		goto D
	}
E:
	K = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if K != 0 {
		goto F
	}
	L = Fn16911(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	N = 0
	if N < L {
		goto G
	}
	O = N
H:
	g = O
I:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+1992)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+1988))
	Fn16528(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1988)) = P
	if l1 == P {
		h = g
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aZ == 0 {
		h = g
		goto e
	}
	Q = Fn16920(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1988)) = Q
	if Q != 0 {
		h = g
		goto e
	}
	Fn14959(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn14960(m, 8975150, 542, 8716183)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 20, 524299, t, t)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	h = t
e:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+956))
	Fn16948(m, a4, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	i = h
	goto c
q:
	f = 0
	if l1 == f {
		k = f
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa <= f {
		k = f
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+0)))
	k = ac
l:
	ad = Fn16926(m, b, j, k, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14960(m, 8975150, 462, 8716183)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 20, 524299, y, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = d
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l2
	goto s
v:
	E = -1
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l0 + 960
	goto y
z:
	G = 8469447
	goto A
B:
	Fn14959(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn14960(m, 8979890, 500, 9196034)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 11, 786690, H, H)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	goto E
F:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+120))
	aT = m.T0[K].(func(*base.Module, int32, int32) int32)(m, b, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	g = aT
	goto I
G:
	O = L
	goto H
}
func Fn13595(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, ai, aj, ak, al, b, am, d, e, o, x, P, an, ao, ap, aq int32
	var ar, Q, y, as, at, z, au, av, R, aw, ax, S, ay, az, p, q int32
	var D, r, aA, aB, T, aC, aD, c, aE, f, g, U, aF, V, aG, W int32
	var aH, aI, X, aJ, aK, aL, A, h, i, s, B, Y, aM, E, t, F int32
	var G, Z, j, aa, u, ab, ac, aN, aO, k, l, v, C, ad, aP, H int32
	var w, I, J, ae, n, af int32
	var K, aQ, ag, ah, L, aR, aS, aT, N, aU, aV, aW int64
	O = *(*int32)(unsafe.Add(a, uint32(l1)+800))
	*(*int32)(unsafe.Add(a, uint32(l1)+800)) = O + 1
	if O <= 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(aj == 1) == 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = Fn15736(m, al, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	if l1 == b {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+796))
	if d == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if e == 0 {
		goto l
	}
	o = l0 + 32
	x = l0 + 36
	if x == d {
		goto r
	}
	if o == e {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+792)) = e
	an = *(*int32)(unsafe.Add(a, uint32(b)+792))
	*(*int32)(unsafe.Add(a, uint32(an)+796)) = d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+796)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+788)) = 0
l:
	Fn13588(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	y = 0
m:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if as&4 != 0 {
		goto t
	}
u:
	if y == 0 {
		goto v
	}
	Fn13588(m, y)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
w:
	return
x:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+796))
	if k == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+792))
	if l == 0 {
		goto n
	}
	v = l0 + 32
	C = l0 + 36
	if C == k {
		goto y
	}
	if l == v {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k)+792)) = l
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+792))
	*(*int32)(unsafe.Add(a, uint32(aP)+796)) = k
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+788)) = 0
n:
	H = l0 + 32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w == 0 {
		goto A
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+704))
	aU = *(*int64)(unsafe.Add(a, uint32(w)+704))
	if uint64(aU) <= uint64(N) {
		goto B
	}
	I = l0 + 36
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aV = *(*int64)(unsafe.Add(a, uint32(J)+704))
	if uint64(N) < uint64(aV) {
		goto C
	}
	ae = w
D:
	n = *(*int32)(unsafe.Add(a, uint32(ae)+796))
	if n == I {
		goto E
	}
	aW = *(*int64)(unsafe.Add(a, uint32(n)+704))
	if uint64(N) < uint64(aW) {
		ae = n
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = n
	af = *(*int32)(unsafe.Add(a, uint32(n)+792))
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = af
	*(*int32)(unsafe.Add(a, uint32(af)+796)) = l1
	*(*int32)(unsafe.Add(a, uint32(n)+792)) = l1
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
e:
	goto w
b:
	return
q:
	Fn13588(m, l1)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		return
	}
a:
	return
k:
	if b != 0 {
		y = b
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aq = Fn15738(m, ap, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto F
	}
	Q = l1
G:
	y = Q
	goto m
r:
	if o != e {
		*(*int32)(unsafe.Add(a, uint32(e)+796)) = x
		*(*int32)(unsafe.Add(a, uint32(x))) = e
		goto c
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(d)+792)) = o
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	goto c
F:
	Q = 0
	goto G
t:
	K = Fn16051(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+696)) = K
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+688))
	ag = K + aQ
	if uint64(ag) < uint64(K) {
		goto H
	}
	ah = ag
I:
	*(*int64)(unsafe.Add(a, uint32(l1)+704)) = ah
	goto u
H:
	ah = -1
	goto I
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+796))
	if h == 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+792))
	if i == 0 {
		goto o
	}
	s = l0 + 32
	B = l0 + 36
	if B == h {
		goto J
	}
	if i == s {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h)+792)) = i
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+792))
	*(*int32)(unsafe.Add(a, uint32(aM)+796)) = h
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+788)) = 0
o:
	E = l0 + 32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t == 0 {
		goto L
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+704))
	aR = *(*int64)(unsafe.Add(a, uint32(t)+704))
	if uint64(aR) <= uint64(L) {
		goto M
	}
	F = l0 + 36
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aS = *(*int64)(unsafe.Add(a, uint32(G)+704))
	if uint64(L) < uint64(aS) {
		goto N
	}
	Z = t
O:
	j = *(*int32)(unsafe.Add(a, uint32(Z)+796))
	if j == F {
		goto P
	}
	aT = *(*int64)(unsafe.Add(a, uint32(j)+704))
	if uint64(L) < uint64(aT) {
		Z = j
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = j
	aa = *(*int32)(unsafe.Add(a, uint32(j)+792))
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+796)) = l1
	*(*int32)(unsafe.Add(a, uint32(j)+792)) = l1
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
h:
	if A == 0 {
		goto b
	}
	u = A
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(u)+796))
	*(*int32)(unsafe.Add(a, uint32(u)+796)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ac != 0 {
		goto R
	}
S:
	Fn13588(m, u)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ab != 0 {
		u = ab
		goto Q
	}
	goto b
i:
	A = D
	goto f
T:
	*(*int32)(unsafe.Add(a, uint32(r)+664)) = 1
	goto i
v:
	z = 0
	au = Fn13498(m, l0, 43, z, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au <= 0 {
		goto x
	}
	R = 0
	aw = Fn13498(m, l0, 20, R, R)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	S = 0
	ay = Fn13498(m, l0, 43, S, S)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if aw < ay {
		A = z
		goto f
	}
	p = l0 + 32
	q = l0 + 36
	D = z
U:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)+584))
	if aA == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = Fn15738(m, aB, r)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if T == 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = Fn15737(m, aD, T)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+796))
	if f == 0 {
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+792))
	if g == 0 {
		goto p
	}
	if f == q {
		goto V
	}
	if p == g {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f)+792)) = g
	aF = *(*int32)(unsafe.Add(a, uint32(c)+792))
	*(*int32)(unsafe.Add(a, uint32(aF)+796)) = f
j:
	*(*int32)(unsafe.Add(a, uint32(c)+796)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+788)) = 0
p:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(r)+664)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aG + V
	*(*int32)(unsafe.Add(a, uint32(c)+796)) = D
	W = 0
	aH = Fn13498(m, l0, 20, W, W)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	X = 0
	aJ = Fn13498(m, l0, 43, X, X)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ <= aH {
		D = c
		goto U
	}
	A = c
	goto f
V:
	if p != g {
		*(*int32)(unsafe.Add(a, uint32(g)+796)) = q
		*(*int32)(unsafe.Add(a, uint32(q))) = g
		goto j
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	goto j
W:
	*(*int32)(unsafe.Add(a, uint32(f)+792)) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	goto j
J:
	if i != s {
		*(*int32)(unsafe.Add(a, uint32(i)+796)) = B
		*(*int32)(unsafe.Add(a, uint32(B))) = i
		goto g
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	goto g
K:
	*(*int32)(unsafe.Add(a, uint32(h)+792)) = s
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
	goto h
M:
	*(*int32)(unsafe.Add(a, uint32(t)+792)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = t
	*(*int32)(unsafe.Add(a, uint32(E))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(G)+796)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = G
	*(*int32)(unsafe.Add(a, uint32(F))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
	goto h
R:
	m.T0[ac].(func(*base.Module, int32, int32))(m, l0, u)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto S
y:
	if l != v {
		*(*int32)(unsafe.Add(a, uint32(l)+796)) = C
		*(*int32)(unsafe.Add(a, uint32(C))) = l
		goto d
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = ad
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(k)+792)) = v
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = H
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(w)+792)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = w
	*(*int32)(unsafe.Add(a, uint32(H))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = H
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(J)+796)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = J
	*(*int32)(unsafe.Add(a, uint32(I))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
	goto e
}
func Fn13612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	a := m.M
	var s, N, b, O, t, c, P, Q, R, S, l, u, C, T, v, U int32
	var V, w, W, X, x, Y, D, Z, aa, y, ab, n, ac, ad, d, z int32
	var ae, E, af, F, e, ag, f, ah, g, ai, h, aj, i, ak, j, G int32
	var al, o, am, p, k, H, an, I, ao, q, A, ap, aq, ar, B, as int32
	var at, J, au, av, K, aw, ax, ay, r int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, L, aN int64
	var aO int64
	s = 0
	N = m.G0
	b = N - 224
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if t == s {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(t)+52))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+116))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+40)))
	if R&4 != 0 {
		goto h
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	if S&456 == 0 {
		l = c
		goto b
	}
	if c != 1285 {
		l = c
		goto b
	}
	l = 2313
b:
	u = l
d:
	C = int32(uint32(u)>>8) & 255
	if uint32(C) <= 14 {
		goto i
	}
	v = 0
j:
	if v == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+672))
	y = Fn15434(m, Z, 9098832, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if y == 0 {
		B = s
		goto e
	}
	n = Fn15430(m, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15436(m, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if n == 0 {
		B = s
		goto e
	}
	d = b + 32
	z = Fn15109(m, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = 0
	if z == E {
		F = E
		goto l
	}
	af = Fn27955(m, z)
	a = m.M
	F = af
l:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8445505
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l10
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l9
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8483519
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	az = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aA
	f = b + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = 8933146
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	aB = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 8933146
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	aD = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aE
	h = b + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(h))) = 8933146
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aj
	aF = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	i = b + 12
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l8
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l7
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(i))) = 8933146
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ak
	aH = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aI
	j = b + 12
	G = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(j))) = 8933146
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = al
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	o = b + 172
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(am)+672))
	if p != 0 {
		goto m
	}
	q = o
n:
	A = b + 12
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	L = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(A))) = L
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ap
	aN = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(q))) = aO
	aq = Fn15432(m, n, l11, l12, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto o
	}
	B = n
e:
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if l13 != 0 {
		goto p
	}
	Fn14960(m, 8986465, 91, 9098823)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 20, 786691, K, K)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	Fn15431(m, B)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	r = 0
c:
	m.G0 = b + 224
	return r
g:
	u = -1
	goto d
h:
	if c != 2313 {
		l = c
		goto b
	}
	u = 1028
	goto d
i:
	T = *(*int32)(unsafe.Add(a, uint32(O+C<<2)+840))
	v = T
	goto j
k:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l13 != 0 {
		goto q
	}
	Fn14960(m, 8986465, 46, 9098823)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 20, 786691, x, x)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		r = x
		goto c
	}
a:
	return 0
q:
	Fn14960(m, 8986465, 44, 9098823)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	Fn13931(m, l0, 80, 786691, w, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = w
	goto c
o:
	Fn15431(m, n)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	r = 1
	goto c
m:
	k = b + 12
	H = 0
	if p == H {
		I = H
		goto r
	}
	an = Fn27955(m, p)
	a = m.M
	I = an
r:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(k))) = 8549431
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ao
	aL = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(o))) = aM
	q = b + 192
	goto n
p:
	Fn14960(m, 8986465, 89, 9098823)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	J = 0
	Fn13931(m, l0, 80, 786691, J, J)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn13734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, p, i, c, O, P, u, v, j, Q, R, S, k, l, w, x int32
	var y, z, A, b, T, U, V, W, q, X, Y, Z, r, B, aa, C int32
	var h, d, D, E, F, n, G, ab, ac, H, I, ad, ae, af, ag, J int32
	var ah, ai, aj, f, ak, al, am, an, ao, ap, aq, ar, s, K, as, L int32
	var e, o, at, au, N, g int32
	_ = ad
	t = -1
	if l1 == 0 {
		g = t
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	i = p&7 ^ 3
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1008))
	if l3 != 0 {
		goto g
	}
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1004)) = i
	u = i
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+2448)) = 0
	v = u + p
	*(*int32)(unsafe.Add(a, uint32(l0)+2444)) = v
	j = v
j:
	if j == 0 {
		goto k
	}
	k = p + i
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2448))
	if l4 != 1 {
		goto c
	}
	if j == k {
		goto c
	}
	w = c + l
	if w != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+1004)) = i + l
	*(*int32)(unsafe.Add(a, uint32(l0)+2444)) = k
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x != 0 {
		goto n
	}
	b = l1
o:
	if uint32(b) <= uint32(c) {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+1004))
	q = V - W
	if uint32(q) < uint32(b) {
		goto q
	}
	if uint32(b) < uint32(l2) {
		goto r
	}
	r = b
s:
	if uint32(r) < uint32(q) {
		goto t
	}
	B = q
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2464))
	if aa|x != 0 {
		goto v
	}
	C = b
w:
	h = b
	d = c
x:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if D != 0 {
		goto y
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if F == E {
		goto z
	}
	n = F
A:
	G = Fn14239(m, n, d+(k+l), C-d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 < G {
		goto B
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if ac&8 != 0 {
		goto C
	}
	af = Fn14248(m, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto D
	}
	J = -2
E:
	f = J
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+1008)) = d
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak&16 == 0 {
		g = f
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if al != 0 {
		g = f
		goto b
	}
	if l != 0-d {
		g = f
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if am&2 != 0 {
		goto F
	}
G:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	Fn15841(m, aq, 8979225, 284)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2444)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+992)) = 0
	return f
b:
	return g
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+2444))
	j = O
	goto j
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+1004))
	u = P
	goto i
k:
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8979225, 332, 8689087)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return -2
	}
a:
	return 0
l:
	base.MemoryCopy(m, k, j, w)
	goto m
n:
	if c != 0 {
		goto H
	}
	y = l3
I:
	if y != 0 {
		g = t
		goto b
	}
	if uint32(l1) < uint32(c) {
		goto J
	}
	z = c
K:
	if c != 0 {
		goto L
	}
	A = l1
M:
	b = A
	goto o
H:
	y = 0
	goto I
J:
	z = l1
	goto K
L:
	A = z
	goto M
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = N
	g = 1
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+1008)) = c - b
	T = *(*int32)(unsafe.Add(a, uint32(l0)+2448))
	*(*int32)(unsafe.Add(a, uint32(l0)+2448)) = T + b
	U = *(*int32)(unsafe.Add(a, uint32(l0)+1004))
	*(*int32)(unsafe.Add(a, uint32(l0)+1004)) = U + b
	N = b
	goto e
q:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8979225, 378, 8689087)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return -2
r:
	r = l2
	goto s
t:
	B = r
	goto u
v:
	C = B
	goto w
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+1008)) = o - e
	at = *(*int32)(unsafe.Add(a, uint32(l0)+1004))
	*(*int32)(unsafe.Add(a, uint32(l0)+1004)) = at + e
	au = *(*int32)(unsafe.Add(a, uint32(l0)+2448))
	*(*int32)(unsafe.Add(a, uint32(l0)+2448)) = au + e
	N = e
	goto e
f:
	if uint32(o) < uint32(e) {
		h = e
		d = o
		goto x
	}
	goto N
B:
	s = G + d
	if uint32(h) < uint32(s) {
		goto O
	}
	K = s
P:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if as != 0 {
		goto Q
	}
	L = h
R:
	e = L
	o = s
	goto f
z:
	Fn14959(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn14960(m, 8979225, 427, 8689087)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 211)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = -2
	goto d
y:
	*(*int32)(unsafe.Add(a, _consts[14])) = 0
	n = D
	goto A
C:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if I == H {
		f = H
		goto d
	}
	ad = Fn14230(m, I)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	e = h
	o = d
	goto f
D:
	J = -3
	goto E
F:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	Fn15844(m, an, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto G
O:
	K = h
	goto P
Q:
	L = K
	goto R
}
func Fn13742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	a := m.M
	var b, q, h, d, g, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, i, j, k, G, H, l, n, c, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, o, e, f, W, X, p, Y int32
	var Z int32
	b = Fn15839(m, 2688, 8979225, 1213)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l16))) = 0
	if b != 0 {
		goto i
	}
	o = -2
j:
	return o
a:
	return 0
d:
	Fn13743(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return -2
b:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8979225, f, 8595461)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 20, e, p, p)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = 16384
	if l12 == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l12)))
	if h == 0 {
		goto g
	}
	d = l12
	g = h
k:
	r = Fn27948(m, g, 8693060)
	a = m.M
	if r == 0 {
		goto l
	}
	u = Fn27948(m, g, 8686078)
	a = m.M
	if u == 0 {
		goto m
	}
	x = Fn27948(m, g, 8995038)
	a = m.M
	if x == 0 {
		goto n
	}
	A = Fn27948(m, g, 8972014)
	a = m.M
	if A == 0 {
		goto o
	}
	D = Fn27948(m, g, 8849930)
	a = m.M
	if D != 0 {
		goto p
	}
	E = Fn15907(m, d, b+2592)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	e = 316
	f = 1260
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+2612)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+2440)) = 240
	if l5 == 0 {
		goto q
	}
r:
	if l10 != 0 {
		goto s
	}
t:
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn14256(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l10
	if l9 != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l9
	if l11 != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = l15
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l11
	if l14 == 0 {
		goto h
	}
	c = l14
e:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	switch I {
	case 0:
		goto h
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	default:
	}
C:
	c = c + 8
	goto e
c:
	i = d + 20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		d = i
		g = j
		goto k
	}
	goto g
l:
	s = Fn15907(m, d, b+2584)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	e = 316
	f = 1232
	goto b
m:
	v = Fn15912(m, d, b+2500)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto c
	}
	e = 316
	f = 1239
	goto b
n:
	y = Fn15912(m, d, b+2504)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	e = 316
	f = 1246
	goto b
o:
	B = Fn15907(m, d, b+2588)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	e = 316
	f = 1253
	goto b
p:
	e = 323
	f = 1264
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+2608)) = 1
	goto r
s:
	k = *(*int32)(unsafe.Add(a, uint32(l10)+52))
	*(*int32)(unsafe.Add(a, uint32(l10)+52)) = k + 1
	if base.B2i32(0 < k) == 0 {
		goto d
	}
	goto t
u:
	l = *(*int32)(unsafe.Add(a, uint32(l9)+52))
	*(*int32)(unsafe.Add(a, uint32(l9)+52)) = l + 1
	if base.B2i32(0 < l) == 0 {
		goto d
	}
	goto v
w:
	n = *(*int32)(unsafe.Add(a, uint32(l11)+52))
	*(*int32)(unsafe.Add(a, uint32(l11)+52)) = n + 1
	if base.B2i32(0 < n) == 0 {
		goto d
	}
	goto x
h:
	O = Fn13741(m, b, l13)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto D
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if Q&8 != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 769 < R {
		goto f
	}
	S = Fn15101(m, l6, 9081039)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto f
	}
	U = Fn15101(m, l6, 9177762)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l16))) = b
	o = 1
	goto j
B:
	N = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+2676)) = N
	goto C
A:
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+2672)) = L
	c = c + 8
	goto e
z:
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = K
	c = c + 8
	goto e
y:
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = J
	c = c + 8
	goto e
D:
	e = 316
	f = 1320
	goto b
}
func Fn14004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, n, f, g, o, p, q, r, s, h, t, u, v, w, x int32
	var b, y, i, j, z, A, B, C, d, D, E, c, F, G, H, I int32
	var k, J int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)+116))
	n = *(*int32)(unsafe.Add(a, uint32(l)+40))
	f = n & 8
	if f != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 772 {
		goto d
	}
	if g == 65536 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch o - 1 {
	case 0:
		goto j
	default:
	case 29, 30:
		goto k
	case 32:
		goto l
	case 39, 52:
		goto e
	case 49:
		goto m
	}
a:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	Fn14960(m, 8977723, 326, 8648982)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto f
	}
	k = 0
	Fn13931(m, l0, 10, 244, k, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	return 0
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch y {
	case 0, 1, 23:
		goto n
	default:
	case 29:
		goto o
	case 30:
		goto p
	case 32:
		goto q
	case 33:
		goto r
	case 34:
		goto s
	case 35:
		goto t
	case 40:
		goto u
	}
c:
	if l1 != 257 {
		goto a
	}
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = d
	if l0 == d {
		c = d
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D != 0 {
		c = d
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = E
g:
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F & -16
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G | 9
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = b
	return 1
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if v == 11 {
		goto a
	}
	if l1 != 11 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if w != 4 {
		goto h
	}
	b = 30
	goto b
l:
	if l1 != 20 {
		goto a
	}
	b = 36
	goto b
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	t = *(*int32)(unsafe.Add(a, uint32(h)+668))
	if t != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+672))
	if u != 0 {
		goto i
	}
	if l1 != 20 {
		goto a
	}
	b = 36
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	if s != 0 {
		goto v
	}
	if l1 != 20 {
		goto a
	}
	b = 36
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if p == 1 {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2232))
	if q != 2 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if r&32 != 0 {
		goto e
	}
	if l1 != 5 {
		goto a
	}
	b = 53
	goto b
w:
	if l1 != 1 {
		goto a
	}
	b = 22
	goto b
v:
	if l1 != 11 {
		goto a
	}
	b = 30
	goto b
i:
	if l1 != 15 {
		goto a
	}
	b = 33
	goto b
h:
	if l1 != 24 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if x&32 != 0 {
		goto a
	}
	b = 48
	goto b
u:
	if l1 != 257 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 35
	return 1
s:
	if l1 != 20 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 36
	return 1
t:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+904))
	if C != 0 {
		goto x
	}
	if l1 != 20 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 36
	return 1
r:
	if l1 != 257 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 35
	return 1
q:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	z = *(*int32)(unsafe.Add(a, uint32(j)+668))
	if z == 0 {
		goto y
	}
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if B == 0 {
		goto A
	}
B:
	if l1 != 257 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 35
	return 1
p:
	if l1 != 16 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 32
	return 1
o:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	if l1 == 16 {
		goto C
	}
	if l1 != 11 {
		goto c
	}
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 30
	return 1
n:
	if l1 != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 22
	return 1
C:
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 32
	return 1
A:
	if l1 != 15 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 33
	return 1
y:
	A = *(*int32)(unsafe.Add(a, uint32(j)+672))
	if A == 0 {
		goto B
	}
	goto z
x:
	if l1 != 67 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 34
	return 1
f:
	return 0
}
func Fn14671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, e, h, z, dV, dW, bu, dX, c, N, O, dY, dZ, s, t, f int32
	var ax, bv, ay, bw, A, B, bx, by, az, bz, bA, aA, bB, bC, bD, bE int32
	var bF, P, d0, bG, aB, bH, aC, bI, aD, bJ, bK, bL, bM, bN, Q, bO int32
	var d1, R, bP, bQ, aE, aF, S, bR, bS, d2, T, bT, bU, d3, U, bV int32
	var bW, bX, bY, C, bZ, d4, V, b0, aG, aH, W, b1, b2, d5, X, b3 int32
	var b4, d6, Y, b5, b6, b7, k, b8, d7, d8, d9, aI, ea, d, b9, Z int32
	var aa, eb, ec, u, v, g, aJ, ca, aK, cb, D, E, cc, cd, aL, ce int32
	var cf, aM, cg, ch, ci, cj, ck, ab, ed, cl, aN, cm, aO, cn, aP, co int32
	var cp, cq, cr, cs, ac, ct, ee, ad, cu, cv, aQ, aR, ae, cw, cx, ef int32
	var af, cy, cz, eg, ag, cA, cB, cC, cD, F, cE, eh, ah, cF, aS, aT int32
	var ai, cG, cH, ei, aj, cI, cJ, ej, ak, cK, cL, cM, l, aU, cN, ek int32
	var el, em, en, i, eo, ep, eq, er, es, et, eu, b, cO, cP, cQ, cR int32
	var cS, aV, n, o, p, cT, aW, cU, cV, cW, cX, al, cY, aX, cZ, aY int32
	var c0, aZ, c1, a0, c2, a1, c3, G, a2, a3, a4, a5, q, c4, c5, c6 int32
	var c7, c8, c9, a6, da, am, an, ao, a7, db, dc, dd, de, a8, df, dg int32
	var dh, di, dj, a9, dk, ba, w, x, y, dl, H, bb, bc, bd, be, bf int32
	var bg, I, J, dm, ap, bh, dn, do, K, aq, ar, as, at, bi, bj, dp int32
	var dq, dr, bk, bl, ds, ev, ew, j, ex, ey, ez, eA, eB, eC, eD, dt int32
	var eE, au, bm, eF, du, bn, L, bo int32
	var eG, dv, eH, dw, dx, eI, r, dy, eJ, dz, dA, eK, dB, eL, dC, dD int64
	var eM, dE, dF, eN, dG, eO, dH, eP, bp, dI, eQ, eR, dJ, eS, eT, av int64
	var dK, eU, eV, dL, eW, eX, dM, bq, dN, eY, eZ, dO, br, dP, e0, e1 int64
	var dQ, e2, e3, aw, dR, e4, e5, dS, e6, e7, dT, dU, bs int64
	_ = dW
	bt = m.G0
	e = bt + -64
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(dV != 0) == 0 {
		goto l
	}
m:
	d7 = Fn14384(m, l0, l1, 23367636, l3)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto c
	}
	L = d7
d:
	m.G0 = e - -64
	return L
n:
	d9 = 23367636
	aI = 0
	ea = m.G0
	d = ea - 16
	if l1 != 0 {
		goto o
	}
	b9 = aI
p:
	if b9 == 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, _consts[113]))
	eb = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if eb&4 == 0 {
		goto r
	}
s:
	u = *(*int32)(unsafe.Add(a, _consts[115]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u < v {
		goto t
	}
	g = v
u:
	if g <= 0 {
		ac = aI
		goto v
	}
	aJ = aa
	ca = aI
	aK = Z
	cb = g
w:
	D = *(*int32)(unsafe.Add(a, uint32(aJ)))
	E = *(*int32)(unsafe.Add(a, uint32(aK)))
	cc = D ^ E
	cd = 31
	aL = (D - E ^ E | cc ^ D) >> (uint(cd) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL
	ce = -1
	cf = aL ^ ce
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cf
	aM = (E ^ (D ^ (E - D) | cc)) >> (uint(cd) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	cg = aM ^ ce
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cg
	ch = 1
	ci = cg&(aL|ca&cf) | aM&ch
	cj = 4
	ck = cb - ch
	if ck != 0 {
		aJ = aJ + cj
		ca = ci
		aK = aK + cj
		cb = ck
		goto w
	}
	ac = ci
v:
	if u <= v {
		F = ac
		goto e
	}
	ct = u - g
	if ct&1 != 0 {
		goto x
	}
	aQ = ac
	aR = g
y:
	if ct == 1 {
		F = aQ
		goto e
	}
	ae = aa + aR<<2
	cw = u - aR
	cx = aQ
z:
	ef = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ef != 0 {
		goto A
	}
	af = -1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	cy = -1
	cz = af ^ cy
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cz
	eg = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if eg != 0 {
		goto C
	}
	ag = cy
D:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	cA = ag ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cA
	cB = 1
	cC = cA&cB | ag&(cz&cB|cx&af)
	cD = cw - 2
	if cD != 0 {
		ae = ae + 8
		cw = cD
		cx = cC
		goto z
	}
	F = cC
e:
	if v <= u {
		l = F
		goto a
	}
	cE = v - g
	if cE&1 != 0 {
		goto E
	}
	aS = F
	aT = g
F:
	if cE == 1 {
		l = aS
		goto a
	}
	ai = Z + aT<<2
	cG = v - aT
	cH = aS
G:
	ei = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ei != 0 {
		goto H
	}
	aj = -1
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	cI = -1
	cJ = aj ^ cI
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cJ
	ej = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if ej != 0 {
		goto J
	}
	ak = cI
K:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	cK = ak ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cK
	cL = cK | ak&(cJ|cH&aj)
	cM = cG - 2
	if cM != 0 {
		ai = ai + 8
		cG = cM
		cH = cL
		goto G
	}
	l = cL
a:
	aU = l
L:
	if aU == 0 {
		goto M
	}
	if 0 < aU {
		goto N
	}
	if l0 != l1 {
		goto O
	}
	b = h
P:
	if 8 <= z {
		goto Q
	}
R:
	cP = 7
	if z <= cP {
		goto S
	}
	cQ = z
T:
	cR = cQ << 2
	cS = 56 - cR
	if cS == 0 {
		goto f
	}
	base.MemoryFill(m, cR+e+8, int32(0), cS)
f:
	eG = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(e)+52)))
	eH = int64(*(*uint32)(unsafe.Add(a, uint32(e)+36)))
	dw = dv + eH
	dx = eG - dw
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(dx)
	eI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	r = 32
	dy = int64(*(*uint32)(unsafe.Add(a, uint32(e)+56)))
	eJ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+40)))
	dz = dy + eJ
	dA = eI + dx>>(uint(r)%64) - dz
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(dA)
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	dB = int64(*(*uint32)(unsafe.Add(a, uint32(e)+60)))
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+44)))
	dC = dB + eL
	dD = eK + dA>>(uint(r)%64) - dC
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(dD)
	eM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	dE = int64(*(*uint32)(unsafe.Add(a, uint32(e)+48)))
	dF = dw + eM + dD>>(uint(r)%64) - dE
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(dF)
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	dG = eN + (dz - dv) + dF>>(uint(r)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(dG)
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	dH = eO + (dC - dy) + dG>>(uint(r)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(dH)
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	bp = eP + (dE - dB) + dH>>(uint(r)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(bp)
	aV = base.I32_wrap_i64(int64(uint64(bp) >> (uint(r) % 64)))
	if 0 < aV {
		goto U
	}
	if 0 <= bp {
		bk = 1
		bl = 9600
		goto g
	}
	w = b
	x = b
	y = (aV^-1)*28 + 23367952
	dl = 7
	dI = 0
V:
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	dJ = eQ + (dI + eR)
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(dJ)
	H = 4
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(y+H))))
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(x+H))))
	av = 32
	dK = eS + eT + int64(uint64(dJ)>>(uint(av)%64))
	*(*uint32)(unsafe.Add(a, uint32(w+H))) = uint32(dK)
	bb = 8
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(y+bb))))
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(x+bb))))
	dL = eU + eV + int64(uint64(dK)>>(uint(av)%64))
	*(*uint32)(unsafe.Add(a, uint32(w+bb))) = uint32(dL)
	bc = 12
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(y+bc))))
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(x+bc))))
	dM = eW + eX + int64(uint64(dL)>>(uint(av)%64))
	*(*uint32)(unsafe.Add(a, uint32(w+bc))) = uint32(dM)
	bq = int64(uint64(dM) >> (uint(av) % 64))
	bd = 16
	be = w + bd
	bf = y + bd
	bg = x + bd
	I = dl - H
	if uint32(H) <= uint32(I) {
		w = be
		x = bg
		y = bf
		dl = I
		dI = bq
		goto V
	}
	if I == 0 {
		bs = bq
		goto h
	}
	dN = bq
	J = 0
	dm = I
W:
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(bf+J))))
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(bg+J))))
	dO = eY + (dN + eZ)
	*(*uint32)(unsafe.Add(a, uint32(be+J))) = uint32(dO)
	br = int64(uint64(dO) >> 32)
	ap = J + 4
	bh = dm - 1
	if bh != 0 {
		dN = br
		J = ap
		dm = bh
		goto W
	}
	if uint32(I) < 4 {
		bs = br
		goto h
	}
	dn = 0
	do = dn
	dP = br
	K = dn
X:
	aq = K + (be + ap)
	ar = K + (bf + ap)
	e0 = int64(*(*uint32)(unsafe.Add(a, uint32(ar))))
	as = K + (bg + ap)
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(as))))
	dQ = e0 + (dP + e1)
	*(*uint32)(unsafe.Add(a, uint32(aq))) = uint32(dQ)
	at = 4
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(ar+at))))
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(as+at))))
	aw = 32
	dR = e2 + (e3 + int64(uint64(dQ)>>(uint(aw)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aq+at))) = uint32(dR)
	bi = 8
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(ar+bi))))
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(as+bi))))
	dS = e4 + (e5 + int64(uint64(dR)>>(uint(aw)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aq+bi))) = uint32(dS)
	bj = 12
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(ar+bj))))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(as+bj))))
	dT = e6 + (e7 + int64(uint64(dS)>>(uint(aw)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aq+bj))) = uint32(dT)
	dU = int64(uint64(dT) >> (uint(aw) % 64))
	dp = do + at
	if bh != dp {
		do = dp
		dP = dU
		K = K + 16
		goto X
	}
	bs = dU
h:
	dq = base.I32_wrap_i64(bs)
	if dq != 0 {
		goto Y
	}
	dr = 9601
Z:
	bk = dq
	bl = dr
g:
	if bk != 0 {
		goto aa
	}
	ds = e
ab:
	ev = m.T0[bl].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, b, 23367952, 7)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto c
	}
	if ev != 0 {
		goto ac
	}
	j = e
ad:
	ex = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eD
	dt = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dt
	eE = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = dt
	bm = eE + 28 - 4
ae:
	eF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if eF != 0 {
		bn = au
		goto af
	}
	du = 1
	if du < au {
		au = au - du
		bm = bm - 4
		goto ae
	}
	bn = 0
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bn
	if bn == 0 {
		goto ag
	}
i:
	L = 1
	goto d
l:
	dW = 23367864
	bu = 0
	dX = m.G0
	c = dX - 16
	if l1 == 0 {
		goto ah
	}
	N = *(*int32)(unsafe.Add(a, _consts[116]))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if dY&4 == 0 {
		goto ai
	}
aj:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, _consts[117]))
	if s < t {
		goto ak
	}
	f = t
al:
	if f <= 0 {
		Q = bu
		goto am
	}
	ax = O
	bv = bu
	ay = N
	bw = f
an:
	A = *(*int32)(unsafe.Add(a, uint32(ax)))
	B = *(*int32)(unsafe.Add(a, uint32(ay)))
	bx = A ^ B
	by = 31
	az = (A - B ^ B | bx ^ A) >> (uint(by) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	bz = -1
	bA = az ^ bz
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bA
	aA = (B ^ (A ^ (B - A) | bx)) >> (uint(by) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	bB = aA ^ bz
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bB
	bC = 1
	bD = bB&(az|bv&bA) | aA&bC
	bE = 4
	bF = bw - bC
	if bF != 0 {
		ax = ax + bE
		bv = bD
		ay = ay + bE
		bw = bF
		goto an
	}
	Q = bD
am:
	if s <= t {
		C = Q
		goto j
	}
	bO = s - f
	if bO&1 != 0 {
		goto ao
	}
	aE = Q
	aF = f
ap:
	if bO == 1 {
		C = aE
		goto j
	}
	S = O + aF<<2
	bR = s - aF
	bS = aE
aq:
	d2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if d2 != 0 {
		goto ar
	}
	T = -1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	bT = -1
	bU = T ^ bT
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bU
	d3 = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if d3 != 0 {
		goto at
	}
	U = bT
au:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	bV = U ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bV
	bW = 1
	bX = bV&bW | U&(bU&bW|bS&T)
	bY = bR - 2
	if bY != 0 {
		S = S + 8
		bR = bY
		bS = bX
		goto aq
	}
	C = bX
j:
	if t <= s {
		k = C
		goto b
	}
	bZ = t - f
	if bZ&1 != 0 {
		goto av
	}
	aG = C
	aH = f
aw:
	if bZ == 1 {
		k = aG
		goto b
	}
	W = N + aH<<2
	b1 = t - aH
	b2 = aG
ax:
	d5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if d5 != 0 {
		goto ay
	}
	X = -1
az:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	b3 = -1
	b4 = X ^ b3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b4
	d6 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if d6 != 0 {
		goto aA
	}
	Y = b3
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	b5 = Y ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b5
	b6 = b5 | Y&(b4|b2&X)
	b7 = b1 - 2
	if b7 != 0 {
		W = W + 8
		b1 = b7
		b2 = b6
		goto ax
	}
	k = b6
b:
	b8 = k
aC:
	if b8 < 0 {
		goto n
	}
	goto m
ah:
	b8 = 0 - base.B2i32(l1 == 0)
	goto aC
aD:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d0 = *(*int32)(unsafe.Add(a, _consts[117]))
	bG = P - d0
	if bG != 0 {
		k = bG
		goto b
	}
	aB = 0
	if P <= aB {
		k = aB
		goto b
	}
	bH = P<<2 - 4
	aC = bH + N
	bI = P + 1
	aD = O + bH
aE:
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	bK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bJ == bK {
		goto aF
	}
	if uint32(bK) < uint32(bJ) {
		goto aG
	}
	bN = -1
aH:
	k = bN
	goto b
ai:
	dZ = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if dZ&4 == 0 {
		goto aD
	}
	goto aj
ak:
	f = s
	goto al
aF:
	bL = 4
	bM = bI - 1
	if 2 <= bM {
		aC = aC - bL
		bI = bM
		aD = aD - bL
		goto aE
	}
	k = aB
	goto b
aG:
	bN = 1
	goto aH
ao:
	d1 = *(*int32)(unsafe.Add(a, uint32(O+f<<2)))
	if d1 != 0 {
		goto aI
	}
	R = -1
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	bP = R ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bP
	bQ = 1
	aE = bP&bQ | R&Q
	aF = f + bQ
	goto ap
aI:
	R = 0
	goto aJ
ar:
	T = 0
	goto as
at:
	U = 0
	goto au
av:
	d4 = *(*int32)(unsafe.Add(a, uint32(N+f<<2)))
	if d4 != 0 {
		goto aK
	}
	V = -1
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	b0 = V ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b0
	aG = b0 | V&C
	aH = f + 1
	goto aw
aK:
	V = 0
	goto aL
ay:
	X = 0
	goto az
aA:
	Y = 0
	goto aB
c:
	return 0
o:
	b9 = d9
	goto p
q:
	aU = base.B2i32(l1 == 0) - 0
	goto L
aM:
	ab = *(*int32)(unsafe.Add(a, _consts[115]))
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = ab - ed
	if cl != 0 {
		l = cl
		goto a
	}
	aN = 0
	if ab <= aN {
		l = aN
		goto a
	}
	cm = ab<<2 - 4
	aO = cm + Z
	cn = ab + 1
	aP = aa + cm
aN:
	co = *(*int32)(unsafe.Add(a, uint32(aP)))
	cp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if co == cp {
		goto aO
	}
	if uint32(cp) < uint32(co) {
		goto aP
	}
	cs = -1
aQ:
	l = cs
	goto a
r:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ec&4 == 0 {
		goto aM
	}
	goto s
t:
	g = u
	goto u
aO:
	cq = 4
	cr = cn - 1
	if 2 <= cr {
		aO = aO - cq
		cn = cr
		aP = aP - cq
		goto aN
	}
	l = aN
	goto a
aP:
	cs = 1
	goto aQ
x:
	ee = *(*int32)(unsafe.Add(a, uint32(aa+g<<2)))
	if ee != 0 {
		goto aR
	}
	ad = -1
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	cu = ad ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cu
	cv = 1
	aQ = cu&cv | ad&ac
	aR = g + cv
	goto y
aR:
	ad = 0
	goto aS
A:
	af = 0
	goto B
C:
	ag = 0
	goto D
E:
	eh = *(*int32)(unsafe.Add(a, uint32(Z+g<<2)))
	if eh != 0 {
		goto aT
	}
	ah = -1
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	cF = ah ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cF
	aS = cF | ah&F
	aT = g + 1
	goto F
aT:
	ah = 0
	goto aU
H:
	aj = 0
	goto I
J:
	ak = 0
	goto K
M:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cN
	goto i
N:
	if l0 == l1 {
		L = 1
		goto d
	}
	ek = Fn14344(m, l0, l1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto c
	}
	L = base.B2i32(ek != 0)
	goto d
O:
	em = Fn14345(m, l0, 7)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto c
	}
	if em != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		eo = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(i))) = eo
		ep = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = ep
		eq = *(*int32)(unsafe.Add(a, uint32(h)+8))
		*(*int32)(unsafe.Add(a, uint32(i)+8)) = eq
		er = *(*int32)(unsafe.Add(a, uint32(h)+12))
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = er
		es = *(*int32)(unsafe.Add(a, uint32(h)+16))
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = es
		et = *(*int32)(unsafe.Add(a, uint32(h)+20))
		*(*int32)(unsafe.Add(a, uint32(i)+20)) = et
		eu = *(*int32)(unsafe.Add(a, uint32(h)+24))
		*(*int32)(unsafe.Add(a, uint32(i)+24)) = eu
		b = i
		goto P
	}
	L = 0
	goto d
Q:
	cO = z<<2 - 28
	if cO != 0 {
		goto aV
	}
aW:
	if 13 < uint32(z) {
		goto f
	}
	goto R
aV:
	base.MemoryCopy(m, bt+-28, h+28, cO)
	goto aW
S:
	cQ = cP
	goto T
U:
	n = b
	o = b
	p = aV*28 + 23367924
	cT = 7
	aW = 0
aX:
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	cV = cU - aW
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(n))) = cV - cW
	if uint32(cU) < uint32(aW) {
		goto aY
	}
	cX = 0
aZ:
	al = 4
	cY = *(*int32)(unsafe.Add(a, uint32(o+al)))
	aX = cX - base.B2i32(uint32(cV) < uint32(cW)) + cY
	cZ = *(*int32)(unsafe.Add(a, uint32(p+al)))
	*(*int32)(unsafe.Add(a, uint32(n+4))) = aX - cZ
	aY = 8
	c0 = *(*int32)(unsafe.Add(a, uint32(o+aY)))
	aZ = c0 - base.B2i32(uint32(aX) < uint32(cZ)) - base.B2i32(uint32(cY) < uint32(aX))
	c1 = *(*int32)(unsafe.Add(a, uint32(p+aY)))
	*(*int32)(unsafe.Add(a, uint32(n+aY))) = aZ - c1
	a0 = 12
	c2 = *(*int32)(unsafe.Add(a, uint32(o+a0)))
	a1 = c2 - base.B2i32(uint32(aZ) < uint32(c1)) - base.B2i32(uint32(c0) < uint32(aZ))
	c3 = *(*int32)(unsafe.Add(a, uint32(p+a0)))
	*(*int32)(unsafe.Add(a, uint32(n+a0))) = a1 - c3
	G = base.B2i32(uint32(a1) < uint32(c3)) + base.B2i32(uint32(c2) < uint32(a1))
	a2 = 16
	a3 = n + a2
	a4 = p + a2
	a5 = o + a2
	q = cT - al
	if uint32(al) <= uint32(q) {
		n = a3
		o = a5
		p = a4
		cT = q
		aW = G
		goto aX
	}
	if q == 0 {
		ba = G
		goto k
	}
	if q&1 != 0 {
		goto a0
	}
	c7 = a3
	c8 = a5
	c9 = a4
	a6 = G
	da = q
a1:
	if q == 1 {
		ba = a6
		goto k
	}
	am = c7
	an = c8
	ao = c9
	a7 = a6
	db = da
a2:
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	dd = dc - a7
	de = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(am))) = dd - de
	a8 = 4
	df = *(*int32)(unsafe.Add(a, uint32(an+a8)))
	dg = base.B2i32(uint32(dd) < uint32(de)) + base.B2i32(uint32(dc) < uint32(a7))
	dh = df - dg
	di = *(*int32)(unsafe.Add(a, uint32(ao+a8)))
	*(*int32)(unsafe.Add(a, uint32(am+a8))) = dh - di
	dj = base.B2i32(uint32(dh) < uint32(di)) + base.B2i32(uint32(df) < uint32(dg))
	a9 = 8
	dk = db - 2
	if dk != 0 {
		am = am + a9
		an = an + a9
		ao = ao + a9
		a7 = dj
		db = dk
		goto a2
	}
	ba = dj
k:
	bk = ba
	bl = 9600
	goto g
aY:
	cX = -1
	goto aZ
a0:
	c4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	c5 = c4 - G
	c6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = c5 - c6
	bo = 20
	c7 = n + bo
	c8 = o + bo
	c9 = p + bo
	a6 = base.B2i32(uint32(c5) < uint32(c6)) + base.B2i32(uint32(c4) < uint32(G))
	da = q - 1
	goto a1
Y:
	dr = 9600
	goto Z
aa:
	ds = b
	goto ab
ac:
	j = ds
	goto ad
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto i
}
func Fn14964(m *base.Module) int32 {
	a := m.M
	var i, b, w, j, x, k, c, g, l, n, o, y, p, z, h, q int32
	var d, r, A, B, s, C, D, t, u, e, E, v, f int32
	i = 0
	b = Fn14947(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		f = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+576))
	x = *(*int32)(unsafe.Add(a, uint32(b)+580))
	if j == x {
		f = i
		goto b
	}
	k = j
c:
	c = k << 2
	g = b - -64 + c
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto d
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = l - v
	f = v
b:
	return f
a:
	return 0
d:
	n = c + (b + 192)
	o = c + (b + 320)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if y&1 != 0 {
		goto e
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(c+(b+256)))) = h
	q = h
f:
	*(*int32)(unsafe.Add(a, uint32(o))) = q
g:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(c+b))) = d
	*(*int32)(unsafe.Add(a, uint32(c+(b+128)))) = d
	*(*int32)(unsafe.Add(a, uint32(c+(b+448)))) = -1
	r = c + (b + 384)
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn15841(m, A, 8744670, 109)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	s = c + (b + 512)
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn15841(m, C, 8744670, 111)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if u <= t {
		goto h
	}
	e = u - 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = e
	E = *(*int32)(unsafe.Add(a, uint32(b)+580))
	if E != e {
		k = e
		goto c
	}
	f = d
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p == 0 {
		goto g
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(z)
	q = 1
	goto f
h:
	e = 15
	goto i
}
func Fn15510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var E, b, l, F, G, H, I, J, n, K, i, L, N, O, o, P int32
	var Q, e, R, S, p, T, q, U, V, r, W, w, X, Y, x, y int32
	var Z, aa, s, ab, t, z, ac, A, ad, f, ae, af, B, g, ag, j int32
	var ah, k, h, ai, C, aj, u, ak, al, am, an, ao, ap, aq, ar, c int32
	var d, as, at, v int32
	var au, av, aw, ax, ay, az, D, aA, aB int64
	E = m.G0
	b = E - 256
	m.G0 = b
	l = Fn15109(m, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	if G != 16 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if H != 0 {
		goto f
	}
c:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8975322, 48, 8419866)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 6, 114, n, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	v = n
d:
	m.G0 = b + 256
	return v
a:
	return 0
f:
	i = Fn14072(m, 23439756, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	if l4 == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	e = Q
i:
	if 17 <= uint32(e) {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if 65 <= uint32(q) {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if w != 0 {
		goto l
	}
	x = 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+8))
	s = 0
	if l1 == s {
		t = s
		goto e
	}
	if l2 != -1 {
		t = l2
		goto e
	}
	ab = Fn27955(m, l1)
	a = m.M
	t = ab
e:
	z = Fn15111(m, l5)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if z <= 0 {
		goto n
	}
	A = Fn15434(m, l7, 9201370, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = Fn15430(m, A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15436(m, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = 8512440
	g = b + 192
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 8473094
	ag = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	au = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = av
	j = b + 192
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = 8599850
	ah = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	aw = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	k = 0
	h = b + 192
	if l == k {
		C = k
		goto p
	}
	ai = Fn27955(m, l)
	a = m.M
	C = ai
p:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8445505
	aj = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	ay = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = az
	u = b + 192
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	D = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(u))) = D
	ak = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	aA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	al = Fn15432(m, f, b+192, z, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 1 {
		c = k
		d = f
		goto b
	}
	if q != 0 {
		goto q
	}
r:
	if e != 0 {
		goto s
	}
t:
	an = Fn15060(m, l0, l4, b+128, b+112, l6)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		c = k
		d = f
		goto b
	}
	Fn15844(m, b+192, 64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15844(m, b+128, 64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15844(m, b+112, 16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = 1
	d = f
b:
	Fn15431(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15508(m, i)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	v = c
	goto d
g:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8975322, 54, 8419866)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 6, 114, o, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = o
	goto d
h:
	e = 0
	goto i
j:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8975322, 60, 8419866)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 6, 194, p, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = p
	d = 0
	goto b
k:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8975322, 65, 8419866)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 6, 130, r, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = r
	d = 0
	goto b
l:
	X = Fn14033(m, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = X
	goto m
n:
	c = s
	d = 0
	goto b
o:
	B = 0
	c = B
	d = B
	goto b
q:
	base.MemoryCopy(m, b+128, b+192, q)
	goto r
s:
	base.MemoryCopy(m, b+112, b-e+208, e)
	goto t
}
func Fn15899(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, X, g, Y, Z, C, aa, D, ab, E, F, ac, ad, q, G, ae int32
	var af, ag, H, ah, n, I, h, ai, aj, J, ak, o, e, r, s, k int32
	var t, p, al, am, an, c, ao, u, b, v, d, K, L, N, w, O int32
	var ap, aq, ar, P, as, at, au, Q, R, x, f, av, S, aw, y, T int32
	var i, z, A, U, ax, ay, az, B, aA, V, l int32
	var W, aB, aC int64
	_, _ = ap, aq
	j = 0
	X = m.G0
	g = X - 32
	m.G0 = g
	if l0 == j {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ab
j:
	F = int32(uint32(E*20+27) >> 3)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = ad << 3
	if q == 0 {
		n = j
		goto f
	}
	G = Fn15838(m, q, 8985780, 469)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if G != 0 {
		n = G
		goto f
	}
	Fn14959(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14960(m, 8985780, 471, 8699570)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 15, 111, H, H)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = j
c:
	m.G0 = g + 32
	return l
h:
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8985780, 459, 8699570)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 15, 786690, C, C)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		l = j
		goto c
	}
a:
	return 0
i:
	E = -1
	goto j
f:
	I = (F + ac) << 3
	h = Fn15838(m, I, 8985780, 475)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if h == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	o = ak
m:
	if o <= 0 {
		goto n
	}
	e = h
	r = h + F<<3
	s = n
	k = j
o:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = 0
	if t == p {
		c = p
		goto d
	}
	if k < 0 {
		c = p
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if al <= k {
		c = p
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am+k<<2)))
	c = an
d:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = -1
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = u
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = b
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v != 0 {
		goto p
	}
	d = r
q:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v != 0 {
		goto r
	}
	L = K
s:
	if v != 0 {
		goto t
	}
	N = 0
u:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if w != 0 {
		goto v
	}
	switch u - 4 {
	case 0, 1:
		goto w
	case 2, 3:
		goto x
	default:
	}
	if 9 <= uint32(b) {
		goto y
	}
	if b == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	base.MemoryCopy(m, d, c+32, b)
b:
	Q = k + 1
	if o != Q {
		e = e + 20
		r = r + L<<3
		s = N<<3 + s
		k = Q
		goto o
	}
	R = o
z:
	x = g + 12
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	W = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(x))) = W
	f = h + R*20
	av = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	aB = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(f))) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(f))) = 545460846592
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if S == 0 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	y = aw
B:
	if y <= 0 {
		l = h
		goto c
	}
	T = y
C:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = 0
	if i == z {
		B = z
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 0 {
		B = z
		goto g
	}
	U = A - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = base.B2i32(ax != 0) | base.B2i32(A < 3)
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay+U<<2)))
	B = az
g:
	Fn15841(m, B, 8985780, 110)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	V = T - 1
	if V != 0 {
		T = V
		goto C
	}
	l = h
	goto c
k:
	Fn15841(m, n, 8985780, 477)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = 0
	goto c
l:
	o = -1
	goto m
n:
	R = 0
	goto z
p:
	d = s
	goto q
r:
	L = 0
	goto s
t:
	N = K
	goto u
v:
	if u == 2 {
		goto D
	}
	if b < 0 {
		goto E
	}
	aq = Fn14352(m, w, d, b, 1, 0)
	a = m.M
E:
	goto b
D:
	if b < 0 {
		goto F
	}
	O = 1
	ap = Fn14352(m, w, d, b, O, O)
	a = m.M
F:
	goto b
w:
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if P != 0 {
		goto G
	}
	if b == 0 {
		goto e
	}
	base.MemoryFill(m, d, int32(0), b)
e:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if as != 4 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(d+at))) = uint8(au)
	goto b
x:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	goto b
G:
	if b == 0 {
		goto e
	}
	base.MemoryCopy(m, d, P, b)
	goto e
y:
	if b == 0 {
		goto b
	}
	base.MemoryFill(m, d, int32(0), b)
	goto b
A:
	y = -1
	goto B
}
func Fn17159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, ao, G, q, r, e, s, H, I, J, K, L, N, O, ap, P int32
	var f, a6, l, Q, a7, a8, aq, a9, ba, R, bb, ar, bc, as, at, S int32
	var au, av, t, T, aw, u, i, ax, ay, az, aA, U, g, bd, V, be int32
	var bf, bg, bh, W, X, Y, Z, bi, aB, aC, aa, aD, aE, v, ab, aF int32
	var aG, w, j, aH, aI, aJ, aK, ac, d, bj, ad, bk, bl, bm, bn, ae int32
	var af, ag, k, bo, bp, ah, bq, br, bs, aL, bt, aM, bu, aN, aO, n int32
	var ai, aj, aP, ak, al, am, aQ, o, bv, p, bw, x, aR, bx, aS, by int32
	var aT, aU, bz, aV, bA, aW, aX, bB, aY, bC, aZ, a0, bD, h, a1, y int32
	var z, c, bE, b, bF, A, bG, bH, B, bI, bJ, C, bK, bL, a2, D int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, a3, E, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, a4, F, b2, b3, b4, b5, b6, b7, b8, b9, a5, ca int32
	an = 0
	ao = -1
	if l0 == an {
		n = ao
		goto a
	}
	if l2 == 0 {
		n = ao
		goto a
	}
	if l1 == 128 {
		goto b
	}
	if l1 == 256 {
		goto b
	}
	if l1 == 192 {
		goto b
	}
	ai = -2
f:
	if ai < 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+240))
	if aj <= 0 {
		goto c
	}
	aP = 4
	ak = aj << (uint(aP) % 32)
	al = an
	am = aP
	aQ = aj << 2
g:
	o = l2 + al
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	p = l2 + ak
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bw
	x = 4
	aR = o + x
	bx = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = p + x
	by = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = by
	aT = 8
	aU = o + aT
	bz = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = p + aT
	bA = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bA
	aW = 12
	aX = o + aW
	bB = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = p + aW
	bC = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bC
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	*(*int32)(unsafe.Add(a, uint32(aS))) = bx
	*(*int32)(unsafe.Add(a, uint32(aV))) = bz
	*(*int32)(unsafe.Add(a, uint32(aY))) = bB
	aZ = 16
	a0 = aQ - x
	if am < a0 {
		ak = ak - aZ
		al = al + aZ
		am = am + x
		aQ = a0
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+240))
	if bD < 2 {
		goto c
	}
	h = l2 + 16
	a1 = 1
h:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = 14
	c = 1020
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(z)%32))&c)+uint32(_consts[119]))))
	b = 2
	bF = *(*int32)(unsafe.Add(a, uint32(bE<<(uint(b)%32))+uint32(_consts[120])))
	A = 22
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(A)%32))&c)+uint32(_consts[119]))))
	bH = *(*int32)(unsafe.Add(a, uint32(bG<<(uint(b)%32))+uint32(_consts[121])))
	B = 6
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(B)%32))&c)+uint32(_consts[119]))))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI<<(uint(b)%32))+uint32(_consts[122])))
	C = 255
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(y&C<<(uint(b)%32))+uint32(_consts[119]))))
	bL = *(*int32)(unsafe.Add(a, uint32(bK<<(uint(b)%32))+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(h))) = bF ^ bH ^ bJ ^ bL
	a2 = h + 4
	D = *(*int32)(unsafe.Add(a, uint32(a2)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(z)%32))&c)+uint32(_consts[119]))))
	bN = *(*int32)(unsafe.Add(a, uint32(bM<<(uint(b)%32))+uint32(_consts[120])))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(A)%32))&c)+uint32(_consts[119]))))
	bP = *(*int32)(unsafe.Add(a, uint32(bO<<(uint(b)%32))+uint32(_consts[121])))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(B)%32))&c)+uint32(_consts[119]))))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ<<(uint(b)%32))+uint32(_consts[122])))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(D&C<<(uint(b)%32))+uint32(_consts[119]))))
	bT = *(*int32)(unsafe.Add(a, uint32(bS<<(uint(b)%32))+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(a2))) = bN ^ bP ^ bR ^ bT
	a3 = h + 8
	E = *(*int32)(unsafe.Add(a, uint32(a3)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(z)%32))&c)+uint32(_consts[119]))))
	bV = *(*int32)(unsafe.Add(a, uint32(bU<<(uint(b)%32))+uint32(_consts[120])))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(A)%32))&c)+uint32(_consts[119]))))
	bX = *(*int32)(unsafe.Add(a, uint32(bW<<(uint(b)%32))+uint32(_consts[121])))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(B)%32))&c)+uint32(_consts[119]))))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY<<(uint(b)%32))+uint32(_consts[122])))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(E&C<<(uint(b)%32))+uint32(_consts[119]))))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0<<(uint(b)%32))+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV ^ bX ^ bZ ^ b1
	a4 = h + 12
	F = *(*int32)(unsafe.Add(a, uint32(a4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(z)%32))&c)+uint32(_consts[119]))))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2<<(uint(b)%32))+uint32(_consts[120])))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(A)%32))&c)+uint32(_consts[119]))))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4<<(uint(b)%32))+uint32(_consts[121])))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(B)%32))&c)+uint32(_consts[119]))))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6<<(uint(b)%32))+uint32(_consts[122])))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(F&C<<(uint(b)%32))+uint32(_consts[119]))))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8<<(uint(b)%32))+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(a4))) = b3 ^ b5 ^ b7 ^ b9
	a5 = a1 + 1
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+240))
	if a5 < ca {
		h = h + 16
		a1 = a5
		goto h
	}
c:
	return ai
a:
	ai = n
	goto f
b:
	if l1 == 128 {
		goto i
	}
	if l1 == 192 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 14
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 16
	r = -16711936
	e = 8
	s = int32(uint32((G^base.I32_rotr(G, q))&r)>>(uint(e)%32)) ^ base.I32_rotr(G, e)
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = int32(uint32((H^base.I32_rotr(H, q))&r)>>(uint(e)%32)) ^ base.I32_rotr(H, e)
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = int32(uint32((J^base.I32_rotr(J, q))&r)>>(uint(e)%32)) ^ base.I32_rotr(J, e)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = int32(uint32((L^base.I32_rotr(L, q))&r)>>(uint(e)%32)) ^ base.I32_rotr(L, e)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = N
	if l1 == 128 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = 16
	av = -16711936
	t = 8
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = int32(uint32((S^base.I32_rotr(S, au))&av)>>(uint(t)%32)) ^ base.I32_rotr(S, t)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = int32(uint32((T^base.I32_rotr(T, au))&av)>>(uint(t)%32)) ^ base.I32_rotr(T, t)
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aw
	if l1 == 192 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aD = 16
	aE = -16711936
	v = 8
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = int32(uint32((aa^base.I32_rotr(aa, aD))&aE)>>(uint(v)%32)) ^ base.I32_rotr(aa, v)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aF = int32(uint32((ab^base.I32_rotr(ab, aD))&aE)>>(uint(v)%32)) ^ base.I32_rotr(ab, v)
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = aF
	aG = 0
	if l1 != 256 {
		n = aG
		goto a
	}
	w = -192
	j = aF
	aH = N
	aI = s
	aJ = I
	aK = K
	ac = 23601072
m:
	d = w + l2
	bj = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = 1020
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&ad)+uint32(_consts[119]))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&ad)+uint32(_consts[124]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&ad)+uint32(_consts[125]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[126]))))
	ae = bj ^ (bk ^ (bl<<24 ^ aI ^ bm<<16 ^ bn<<8))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = ae
	af = ae ^ aJ
	*(*int32)(unsafe.Add(a, uint32(d+228))) = af
	ag = af ^ aK
	*(*int32)(unsafe.Add(a, uint32(d+232))) = ag
	k = aH ^ ag
	*(*int32)(unsafe.Add(a, uint32(d+236))) = k
	if w == 0 {
		n = aG
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[119]))))
	bp = *(*int32)(unsafe.Add(a, uint32(d+208)))
	ah = 1020
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&ah)+uint32(_consts[124]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&ah)+uint32(_consts[125]))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&ah)+uint32(_consts[126]))))
	aL = bo ^ (bp ^ bq<<24 ^ br<<16 ^ bs<<8)
	*(*int32)(unsafe.Add(a, uint32(d+240))) = aL
	bt = *(*int32)(unsafe.Add(a, uint32(d+212)))
	aM = bt ^ aL
	*(*int32)(unsafe.Add(a, uint32(d+244))) = aM
	bu = *(*int32)(unsafe.Add(a, uint32(d+216)))
	aN = bu ^ aM
	*(*int32)(unsafe.Add(a, uint32(d+248))) = aN
	aO = j ^ aN
	*(*int32)(unsafe.Add(a, uint32(d+252))) = aO
	w = w + 32
	j = aO
	aH = k
	aI = ae
	aJ = af
	aK = ag
	ac = ac + 4
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 10
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 12
	goto d
e:
	n = 0
	goto a
k:
	O = -160
	ap = s
	P = 23601072
n:
	f = l2 + O
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	l = *(*int32)(unsafe.Add(a, uint32(f+172)))
	Q = 1020
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&Q)+uint32(_consts[124]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&Q)+uint32(_consts[125]))))
	aq = 16
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[126]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&Q)+uint32(_consts[119]))))
	R = a6 ^ (a7<<24 ^ ap ^ a8<<(uint(aq)%32) ^ a9<<8 ^ ba)
	*(*int32)(unsafe.Add(a, uint32(f+176))) = R
	bb = *(*int32)(unsafe.Add(a, uint32(f+164)))
	ar = bb ^ R
	*(*int32)(unsafe.Add(a, uint32(f+180))) = ar
	bc = *(*int32)(unsafe.Add(a, uint32(f+168)))
	as = bc ^ ar
	*(*int32)(unsafe.Add(a, uint32(f+184))) = as
	*(*int32)(unsafe.Add(a, uint32(f+188))) = l ^ as
	at = O + aq
	if at != 0 {
		O = at
		ap = R
		P = P + 4
		goto n
	}
	goto e
l:
	u = -168
	i = aw
	ax = N
	ay = s
	az = I
	aA = K
	U = 23601072
o:
	g = u + l2
	bd = *(*int32)(unsafe.Add(a, uint32(U)))
	V = 1020
	be = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&V)+uint32(_consts[119]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&V)+uint32(_consts[124]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&V)+uint32(_consts[125]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[126]))))
	W = bd ^ (be ^ (bf<<24 ^ ay ^ bg<<16 ^ bh<<8))
	*(*int32)(unsafe.Add(a, uint32(g+192))) = W
	X = W ^ az
	*(*int32)(unsafe.Add(a, uint32(g+196))) = X
	Y = X ^ aA
	*(*int32)(unsafe.Add(a, uint32(g+200))) = Y
	Z = ax ^ Y
	*(*int32)(unsafe.Add(a, uint32(g+204))) = Z
	if u == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g+184)))
	aB = bi ^ Z
	*(*int32)(unsafe.Add(a, uint32(g+208))) = aB
	aC = i ^ aB
	*(*int32)(unsafe.Add(a, uint32(g+212))) = aC
	u = u + 24
	i = aC
	ax = Z
	ay = W
	az = X
	aA = Y
	U = U + 4
	goto o
}
func Fn20273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, b, t, af, i, u, ag, ah, ai, aj, c, ak, al, am, v, an int32
	var ao, w, x, y, z, A, f, n, ap, aq, j, B, C, D, E, o int32
	var F, G, H, g, d, p, ar, as, at, au, av, I, J, K, L, N int32
	var O, P, Q, R, S, T, k, q, r, U, V, W, h, e, s, aw int32
	var ax, ay, az, aA, X, Y, Z, aa, aB, l, ab, aC, aD, ac int32
	var aE, ad int64
	ae = m.G0
	b = ae - 272
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto e
	}
	w = t
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+68)))
	if x == 2 {
		goto g
	}
	y = 14082
h:
	if x == 1 {
		goto i
	}
	z = y
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryFill(m, b, int32(0), int32(256))
	if A != 0 {
		goto k
	}
l:
	T = 0
	k = T
	q = T
m:
	r = *(*int32)(unsafe.Add(a, uint32(b+q<<2)))
	if r == 0 {
		l = k
		goto b
	}
	if k == 0 {
		goto n
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = U
	V = k
	W = b + 268
	h = r
o:
	e = V
	s = W
p:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, b+264, e+8, aw, h+8, ax)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 < az {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	X = e + 4
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Y != 0 {
		e = Y
		s = X
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = h
r:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+268))
	l = aB
b:
	ab = q + 1
	if ab != 64 {
		k = l
		q = ab
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+23)))
	ac = aD
s:
	m.G0 = b + 272
	return ac
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ac = 7
	goto s
e:
	i = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aE = int64(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	ad = aE*40 + 72
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if u != 0 {
		goto u
	}
	ai = Fn19863(m, ad)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = ai
v:
	if c == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	al = ak + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an)+6)))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(ao)
	w = v
	goto f
u:
	ag = Fn19876(m, u, ad)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		c = ag
		goto v
	}
a:
	return 0
g:
	y = 14081
	goto h
i:
	z = 14080
	goto j
k:
	f = A
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n != 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aq
c:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C == B {
		goto y
	}
	D = f
	E = C
	o = 0
z:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = F
	G = D
	H = b + 268
	g = E
A:
	d = G
	p = H
B:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	au = m.T0[at].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, b+264, d+8, ar, g+8, as)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	I = d + 4
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J != 0 {
		d = J
		p = I
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = g
D:
	N = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b+o<<2))) = 0
	O = o + 1
	P = b + O<<2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		D = N
		E = Q
		o = O
		goto z
	}
	R = N
	S = P
E:
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	if j != 0 {
		f = j
		goto w
	}
	goto l
x:
	if f == n {
		j = 0
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = n + ap
	goto c
y:
	R = f
	S = b
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	goto D
C:
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	K = g + 4
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L != 0 {
		G = d
		H = K
		g = L
		goto A
	}
	goto F
n:
	l = r
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(Z))) = e
	goto r
q:
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	Z = h + 4
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa != 0 {
		V = e
		W = Z
		h = aa
		goto o
	}
	goto d
	goto d
}
func Fn20414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, bv, y, as, at, au, u, av, S, aw, ax, bw, i, ay, az, T int32
	var U, V, W, f, n, j, o, z, p, H, q, A, B, c, C, aA int32
	var v, aB, bx, g, aC, aD, by, aE, r, aF, D, aG, I, bz, s, X int32
	var Y, Z, aa, ab, ac, aH, aI, ad, J, ae, K, af, L, N, ag, aJ int32
	var t, w, ah, aK, aL, d, O, bA, bB, bC, h, aM, P, aN, bD, aO int32
	var aP, ai, bE, aQ, aR, aj, bF, aS, ak, bG, aT, aU, al, bH, aV, aW int32
	var am, bI, aX, an, bJ, aY, aZ, a0, ao, bK, a1, k, l, bL, bM, E int32
	var bN, ap, Q, a2, aq, a3, e, ar, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bO, bd, be, bP, bf, bg, bh, bi, F, bj int32
	var G, R, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, b, bu int64
	x = 0
	bv = m.G0
	y = bv - 16
	m.G0 = y
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if as == x {
		goto p
	}
	at = l0
	au = x
	u = x
	av = as
	S = 67
	aw = x
q:
	ax = at + 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(av&255)+uint32(_consts[127]))))
	i = bw | au<<8
	if i <= 1668050785 {
		goto r
	}
	if i == 1668050786 {
		az = aw
		goto j
	}
	if i == 1952807028 {
		az = u
		goto j
	}
	T = i
k:
	U = T
	V = u
	W = 0
l:
	n = ax
	o = U
	p = u
	q = W
	B = S
	C = V
	f = n
	j = o
	z = p
	H = q
	A = B
	c = C
g:
	switch H {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aE = by
	r = z
	aF = j << 8
	D = 66
u:
	aG = aE & 255
	if aG == 0 {
		t = r
		w = D
		goto c
	}
	I = f + 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[127]))))
	s = aF | bz
	if s == 1667785074 {
		ac = I
		aH = s
		aI = c
		goto m
	}
	if s == 1668050786 {
		X = I
		Y = s
		Z = r
		aa = D
		ab = c
		goto n
	}
	if s != 1952807028 {
		goto v
	}
	X = I
	Y = s
	Z = r
	aa = D
	ab = r
n:
	n = X
	o = Y
	p = Z
	q = 2
	B = aa
	C = ab
	f = n
	j = o
	z = p
	H = q
	A = B
	c = C
	goto g
c:
	if l1 != 0 {
		goto w
	}
x:
	m.G0 = y + 16
	return base.I32_extend8_s(w)
p:
	t = x
	w = 67
	goto c
y:
	t = L
	w = N
	goto c
h:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aJ != 0 {
		at = K
		au = af
		u = L
		av = aJ
		S = N
		aw = ag
		goto q
	}
	goto y
i:
	if J&16777215 != 6909556 {
		goto z
	}
	t = c
	w = 68
	goto c
o:
	ad = f
	J = j
	ae = A
	goto i
m:
	K = ac
	af = aH
	L = ac
	N = 66
	ag = aI
	goto h
A:
	U = ay
	V = u
	W = 1
	goto l
j:
	U = i
	V = az
	W = 2
	goto l
B:
	ay = 1651273570
	switch S&255 - 67 {
	case 0, 2:
		goto A
	default:
		T = ay
		goto k
	}
r:
	if i == 1651273570 {
		goto B
	}
	if i != 1667785074 {
		T = i
		goto k
	}
	ac = ax
	aH = i
	aI = u
	goto m
v:
	n = I
	o = s
	p = r
	q = 0
	B = D
	C = r
	f = n
	j = o
	z = p
	H = q
	A = B
	c = C
	goto g
C:
	if g != 1667785074 {
		ad = v
		J = g
		ae = aB
		goto i
	}
	K = v
	af = g
	L = v
	N = 66
	ag = c
	goto h
D:
	if base.B2i32(g != 1668050786)&base.B2i32(g != 1952807028) != 0 {
		ad = v
		J = g
		ae = aB
		goto i
	}
	X = v
	Y = g
	Z = c
	aa = A
	ab = c
	goto n
t:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aC == 40 {
		goto E
	}
	aD = z
F:
	aE = aC
	r = aD
	aF = 1819238912
	D = 65
	goto u
s:
	if base.B2i32(j != 1919246700)&base.B2i32(j != 1718382433)&base.B2i32(j != 1685026146) != 0 {
		goto o
	}
	if A&255 != 67 {
		goto o
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aA == 0 {
		goto G
	}
	v = f + 1
	aB = 69
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[127]))))
	g = bx | j<<8
	if 1668050785 < g {
		goto D
	}
	if g != 1651273570 {
		goto C
	}
	n = v
	o = g
	p = c
	q = 1
	f = n
	j = o
	z = p
	H = q
	goto g
G:
	t = c
	w = 69
	goto c
E:
	aD = f
	goto F
z:
	K = ad
	af = J
	L = c
	N = ae
	ag = c
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	ah = 1
	if 66 < uint32(w&255) {
		F = ah
		goto e
	}
	if t == 0 {
		goto H
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aK == 0 {
		F = ah
		goto e
	}
	aL = aK
	d = t
I:
	if 246 <= uint32((aL-58)&255) {
		goto J
	}
	bh = d + 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if bi != 0 {
		aL = bi
		d = bh
		goto I
	}
	F = ah
e:
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(F)
	goto x
H:
	F = 5
	goto e
J:
	G = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O == 45 {
		goto K
	}
	switch O - 43 {
	case 0:
		goto L
	default:
		ap = d
		Q = O
		bk = G
	case 5:
		goto M
	}
N:
	if uint32((Q-58)&255) < 246 {
		goto d
	}
	if Q&255 == 48 {
		goto O
	}
	e = ap
	ar = Q
P:
	if 10 <= uint32((ar-48)&255) {
		b = G
		goto a
	}
	bl = base.I64_extend_i32_u(ar) & 15
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32((a4-48)&255) {
		b = bl
		goto a
	}
	bm = bl*10 + base.I64_extend_i32_u(a4)&15
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 9 < uint32((a5-48)&255) {
		b = bm
		goto a
	}
	bn = bm*10 + base.I64_extend_i32_u(a5)&15
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if 9 < uint32((a6-48)&255) {
		b = bn
		goto a
	}
	bo = bn*10 + base.I64_extend_i32_u(a6)&15
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 9 < uint32((a7-48)&255) {
		b = bo
		goto a
	}
	bp = bo*10 + base.I64_extend_i32_u(a7)&15
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 9 < uint32((a8-48)&255) {
		b = bp
		goto a
	}
	bq = bp*10 + base.I64_extend_i32_u(a8)&15
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if 9 < uint32((a9-48)&255) {
		b = bq
		goto a
	}
	br = bq*10 + base.I64_extend_i32_u(a9)&15
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if 9 < uint32((ba-48)&255) {
		b = br
		goto a
	}
	bs = br*10 + base.I64_extend_i32_u(ba)&15
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if 9 < uint32((bb-48)&255) {
		b = bs
		goto a
	}
	bt = bs*10 + base.I64_extend_i32_u(bb)&15
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if 9 < uint32((bc-48)&255) {
		b = bt
		goto a
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if uint32((bO-48)&255) < 10 {
		goto d
	}
	b = bt*10 + base.I64_extend_i32_u(bc)&15
a:
	if 2147483647 < b+bk {
		goto d
	}
	if O == 45 {
		goto Q
	}
	bu = b
R:
	bd = base.I32_wrap_i64(bu)
S:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = bd
d:
	be = 254
	bP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bf = base.I32_div_s(bP, int32(4))
	if be <= bf {
		goto T
	}
	bg = bf
U:
	F = bg + 1
	goto e
f:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ap = E
	Q = bN
	bk = R
	goto N
K:
	E = d + 1
	R = -1
	goto f
L:
	E = d + 1
	R = G
	goto f
M:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bA|32 != 120 {
		E = d
		R = G
		goto f
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[128]))))
	if bC&8 == 0 {
		E = d
		R = G
		goto f
	}
	h = d
V:
	aM = h + 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if P == 48 {
		h = aM
		goto V
	}
	aN = 0
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[128]))))
	if bD&8 == aN {
		k = aN
		l = 0
		goto b
	}
	aO = 1
	aP = (int32(uint32(base.I32_extend8_s(P<<(uint(aO)%32)))>>7)&9 + P) & 15
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[128]))))
	if bE&8 == 0 {
		k = aP
		l = aO
		goto b
	}
	aQ = 4
	aR = (int32(uint32(base.I32_extend8_s(ai<<1))>>7)&9+ai)&15 | aP<<(uint(aQ)%32)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h+aQ))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[128]))))
	if bF&8 == 0 {
		goto W
	}
	aS = (int32(uint32(base.I32_extend8_s(aj<<1))>>7)&9+aj)&15 | aR<<4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[128]))))
	if bG&8 == 0 {
		k = aS
		l = 3
		goto b
	}
	aT = 4
	aU = (int32(uint32(base.I32_extend8_s(ak<<1))>>7)&9+ak)&15 | aS<<(uint(aT)%32)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[128]))))
	if bH&8 == 0 {
		k = aU
		l = aT
		goto b
	}
	aV = 7
	aW = (int32(uint32(base.I32_extend8_s(al<<1))>>(uint(aV)%32))&9+al)&15 | aU<<4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h+aV))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[128]))))
	if bI&8 == 0 {
		goto X
	}
	aX = (int32(uint32(base.I32_extend8_s(am<<1))>>7)&9+am)&15 | aW<<4
	bj = 8
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h+bj))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[128]))))
	if bJ&bj == 0 {
		k = aX
		l = 6
		goto b
	}
	aY = 7
	aZ = 9
	a0 = (int32(uint32(base.I32_extend8_s(an<<1))>>(uint(aY)%32))&aZ+an)&15 | aX<<4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h+aZ))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[128]))))
	if bK&8 == 0 {
		k = a0
		l = aY
		goto b
	}
	a1 = a0 << 4
	if a1 < 0 {
		goto d
	}
	k = a1 | (int32(uint32(base.I32_extend8_s(ao<<1))>>7)&9+ao)&15
	l = 8
b:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aM+l+1))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[128]))))
	if bM&8 == 0 {
		bd = k
		goto S
	}
	goto d
W:
	k = aR
	l = 2
	goto b
X:
	k = aW
	l = 5
	goto b
O:
	a2 = ap
Y:
	aq = a2 + 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if a3 == 48 {
		a2 = aq
		goto Y
	}
	e = aq
	ar = a3
	goto P
Q:
	bu = 0 - b
	goto R
T:
	bg = be
	goto U
}
func Fn20419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, f, b, d, g, D, E, p, F, G, q, H, r, s, t, I int32
	var J, K, L, N, O, P, Q, u, v, w, i, j, k, R, S, x int32
	var l, y, n, h, T, U, c, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, z, ar, as int32
	var at, au int32
	var e, A, B, C int64
	_, _, _, _ = I, ak, am, as
	o = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if g == o {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if D != 0 {
		goto g
	}
	p = o
h:
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = int32(*(*int16)(unsafe.Add(a, uint32(g)+34)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14044
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14045
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	H = p | 4
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(H)
	r = 12
	s = F + G*r
	t = s - r
	if l1 == q {
		goto d
	}
	I = Fn20461(m, f+-56, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	if K != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	Fn19917(m, l0, 8469912, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 2 <= uint32(z) {
		goto i
	}
j:
	if l1 != 0 {
		goto k
	}
e:
	m.G0 = b - -64
	return
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+180)))
	p = base.B2i32(E != 1)
	goto h
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s-2))))
	if O&96 != 0 {
		goto l
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Q = 181
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Q)
	u = 1
	v = l3 - l2 + u
	w = l2 - u
m:
	i = 1
	j = v - i
	k = w + i
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[128]))))
	if S&i != 0 {
		v = j
		w = k
		goto m
	}
	x = 1
	l = l3 - x
	y = j + x
	A = base.I64_extend_i32_s(j) + 2
n:
	B = A - 1
	n = 1
	h = y - n
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[128]))))
	if U&n != 0 {
		l = l - n
		y = h
		A = B
		goto n
	}
	c = Fn19876(m, d, B)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8192
	X = Fn20498(m, d, f+-56, 1, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(Z) <= uint32(c) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(aa) <= uint32(c) {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(c) < uint32(ac) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = c
b:
	Fn20490(m, l0, g, t, X)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		goto c
	}
a:
	return
l:
	Fn19917(m, l0, 8673357, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
o:
	if h != 0 {
		goto r
	}
s:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(W)
	goto p
r:
	base.MemoryCopy(m, c, k, h)
	goto s
f:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if ae != 0 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, _consts[129]))
	if ag != 0 {
		goto u
	}
v:
	ao = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[ao].(func(*base.Module, int32))(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
q:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
	goto b
t:
	Fn19856(m, d, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
u:
	ah = *(*int32)(unsafe.Add(a, _consts[131]))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 25702016
	al = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = al - ai
	am = 25702052
	an = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = an - 1
	goto v
i:
	ar = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+220)) = uint8(ar)
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14084
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14085
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l1 != 0 {
		goto w
	}
x:
	*(*uint8)(unsafe.Add(a, uint32(l0)+220)) = uint8(z)
	goto j
w:
	as = Fn20461(m, f+-56, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto x
k:
	Fn19857(m, d, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn20423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, v, az, d, b, N, aA, aB, j, aC, aD, w, k, O, aE, aF int32
	var x, l, y, z, P, e, Q, aG, R, S, aH, T, aI, aJ, U, i int32
	var n, V, W, X, A, aK, Y, Z, o, aL, aa, ab, ac, ad, aM, aN int32
	var B, C, D, ae, aO, aP, af, ag, ah, ai, p, aj, aQ, aR, E, F int32
	var G, ak, aS, aT, al, am, c, aU, q, an, aV, aW, f, g, ao, H int32
	var r, I, aX, aY, J, ap, s, aZ, aq, K, ar, t, a0, as, a1, a2 int32
	var at, u, au, a3, av, aw, ax, ay, a4, a5, a6, a7, h, a8 int32
	L = l2
	v = 0
	az = m.G0
	d = az - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if b == v {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if N&4 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N | 4
	if l1 == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x <= 0 {
		goto b
	}
	l = v
	y = v
	z = -1
q:
	P = l1 + 8 + y<<4
r:
	e = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = e + 12
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aG&32 != 0 {
		P = Q
		goto r
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch R - 114 {
	case 0:
		goto s
	default:
		U = R
	case 4:
		T = e
		goto j
	}
t:
	if U != 60 {
		f = l
		g = z
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = 0
	if i == n {
		o = n
		goto k
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if V == 0 {
		o = n
		goto k
	}
	W = V
	X = n
	A = i + 1
u:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(W&255)+uint32(_consts[127]))))
	Y = aK + X
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if Z != 0 {
		W = Z
		X = Y
		A = A + 1
		goto u
	}
	o = Y
k:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	aa = o & 255
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+o&15)+64)))
	ad = ab + ac*12
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+7)))
	if aa != aM {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = aN
	C = i
v:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D == ae {
		goto w
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[127]))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[127]))))
	if aO != aP {
		goto l
	}
x:
	af = 1
	B = B + af
	C = C + af
	goto v
d:
	m.G0 = d + 32
	return
y:
	h = 0
	Fn20424(m, l0, h, h, h, l1, L, h, h, l4, h, 2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto d
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn20066(m, a6, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto d
g:
	if l1 == 0 {
		goto d
	}
	goto e
o:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	Fn19917(m, l0, 8407730, d+16)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		goto g
	}
a:
	return
b:
	if l3 == 0 {
		goto y
	}
	Fn19917(m, l0, 9010078, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto g
h:
	if H == 0 {
		goto b
	}
	if r == 0 {
		goto b
	}
	if l4 == 1 {
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aX&-16 != 64 {
		goto b
	}
	if l1 == 0 {
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(aY) < 2 {
		goto f
	}
	J = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == J {
		K = J
		goto m
	}
	s = ap
z:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if aZ&32 == 0 {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aq != 0 {
		s = aq
		goto z
	}
	K = J
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if ar == 0 {
		goto f
	}
	t = ar
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if K == a0 {
		goto C
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if as != 0 {
		t = as
		goto B
	}
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(L)
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(I)
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1 | l3<<3
	if l1 == 0 {
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+218)) = uint8(a2)
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at <= 0 {
		goto e
	}
	u = l1 + 16
	au = at
D:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	if a3&32 == 0 {
		goto E
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aw == 3 {
		goto F
	}
	ax = 9020015
G:
	if aw != 0 {
		goto H
	}
	ay = 9018885
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	Fn19917(m, l0, 8569016, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto e
p:
	j = 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	w = aD - j
	k = aC + w*12
	O = int32(*(*uint16)(unsafe.Add(a, uint32(k)+10)))
	aE = O | j
	*(*uint16)(unsafe.Add(a, uint32(k)+10)) = uint16(aE)
	if O&96 == 0 {
		H = j
		r = k
		I = w
		goto h
	}
	Fn19917(m, l0, 9010026, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	H = j
	r = k
	I = w
	goto h
J:
	H = base.B2i32(x == 1)
	r = f
	I = g
	goto h
c:
	ao = y + 1
	if ao != x {
		l = f
		y = ao
		z = g
		goto q
	}
	goto J
j:
	aI = 60
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	U = aJ
	goto t
s:
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aH != 118 {
		f = l
		g = z
		goto c
	}
	T = S
	goto j
K:
	if c < 0 {
		f = l
		g = c
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = aU + c*12
	an = int32(*(*uint16)(unsafe.Add(a, uint32(q)+10)))
	aV = an | 1
	*(*uint16)(unsafe.Add(a, uint32(q)+10)) = uint16(aV)
	if an&96 == 0 {
		f = q
		g = c
		goto c
	}
	Fn19917(m, l0, 9010026, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = q
	g = c
	goto c
i:
	goto K
l:
	ag = 1
	ah = base.I32_extend16_s(aL)
	if ah <= ag {
		goto L
	}
	ai = ah
M:
	p = 0
N:
	aj = ab + p*12
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+7)))
	if aQ != aa {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aj)))
	E = aR
	F = i
O:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if G == ak {
		goto P
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[127]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[127]))))
	if aS != aT {
		goto n
	}
Q:
	al = 1
	E = E + al
	F = F + al
	goto O
w:
	if D != 0 {
		goto x
	}
	c = ac
	goto i
L:
	ai = ag
	goto M
R:
	c = -1
	goto i
n:
	am = p + 1
	if am != ai {
		p = am
		goto N
	}
	goto R
P:
	if G != 0 {
		goto Q
	}
	c = p
	goto i
A:
	K = s
	goto m
C:
	*(*int32)(unsafe.Add(a, uint32(t))) = b + 32
	goto f
E:
	av = au - 1
	if av != 0 {
		u = u + 16
		au = av
		goto D
	}
	goto e
F:
	ax = 9018885
	goto G
H:
	ay = ax
	goto I
}
func Fn20686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, S, b, j, T, U, V, d, k, e, c, u, W, X, v, w int32
	var Y, Z, x, y, l, h, z, aa, A, n, o, p, B, ab, ac, C int32
	var D, E, ad, ae, F, af, ag, i, G, H, I, J, K, ah, ai, aj int32
	var L, ak, q, r, N, al, am, an, ao, ap, aq, ar, O, P, as, Q int32
	var at, R, au, av, f, g int32
	var s int64
	_ = ap
	t = 0
	S = m.G0
	b = S - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t < T {
		goto j
	}
	R = b
k:
	au = Fn20695(m, j, l1, l2, l3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	f = au
	g = R
b:
	m.G0 = g + 48
	return f
j:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	d = l2 + 8
	k = t
l:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto c
	}
	c = e
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&532480 == 0 {
		goto f
	}
	if u&524288 != 0 {
		goto n
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if X != 114 {
		goto f
	}
	v = c + 12
o:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		c = w
		goto m
	}
c:
	Q = k + 1
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q < at {
		d = d + 16
		k = Q
		goto l
	}
	R = b
	goto k
p:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if Y != 71 {
		goto q
	}
r:
	ad = Fn20569(m, c, b+12, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 4294901760 < uint32(F-65536) {
		J = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
	Fn19917(m, j, 8957904, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	i = c
t:
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if G&3 == 0 {
		goto u
	}
v:
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if I != 0 {
		i = I
		goto t
	}
	f = 1
	g = b
	goto b
f:
	goto p
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = W + 8
	goto o
s:
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(ah)
	ai = Fn20489(m, l0, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if ak <= 0 {
		goto c
	}
	q = 8
	r = 0
	N = L
x:
	al = *(*int32)(unsafe.Add(a, uint32(q+N)))
	am = Fn20651(m, 0, e, al, -1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto y
	}
z:
	O = r + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if O < as {
		q = q + 16
		r = O
		N = P
		goto x
	}
	goto c
A:
	K = 1
	if G&1073741824 != 0 {
		f = K
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+68)) = H
	f = K
	g = b
	goto b
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(J)
	goto c
q:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Z != 60 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y <= 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = 0
B:
	z = x + 8 + h<<4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if aa&3 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == 0 {
		goto C
	}
	if l == 0 {
		goto d
	}
	n = A
	o = l
D:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if p == B {
		goto E
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[127]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[127]))))
	if ab != ac {
		goto d
	}
F:
	C = 1
	n = n + C
	o = o + C
	goto D
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto r
d:
	E = h + 1
	if E != y {
		h = E
		goto B
	}
	goto e
h:
	D = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	J = D
	goto g
C:
	if l == 0 {
		goto h
	}
	goto d
E:
	if p != 0 {
		goto F
	}
	goto h
a:
	return 0
u:
	H = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if 0 < H {
		goto A
	}
	goto v
w:
	f = 1
	g = b
	goto b
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if ao != 0 {
		goto G
	}
i:
	ar = r + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(ar)
	goto z
G:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14135
	ap = Fn20461(m, b+16, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn21010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, H, b, h, I, J, K, t, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, l, c, Y, Z, u, v, n, aa, w, ab, x, y int32
	var ac, d, z, ad, A, B, C, ae, af, ag, D, i, o, E, p, ah int32
	var ai, aj, ak, F, f, al, am, an, ao, ap, aq, e, ar, as, j, q int32
	var at, au, k int32
	var av, aw, G, ax, r int64
	var s float64
	_, _, _, _ = S, U, ao, ap
	g = 0
	H = m.G0
	b = H - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 17179873234
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 1048576
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 17179869200
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	av = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	h = Fn20993(m, b+40, 9265957, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 0
	L = Fn19904(m, K, h, -1, 128, t, b+44, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[129]))
	if O != 0 {
		goto j
	}
k:
	W = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[W].(func(*base.Module, int32))(m, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = L
l:
	if l != 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Y = Fn19905(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 100 {
		goto n
	}
	j = g
o:
	q = Fn19911(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	if 4294967293 < uint32(j-6) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 21474836484
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn21031(m, l0, 9266638, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = 1
c:
	m.G0 = b + 48
	return k
a:
	return 0
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = J
	goto l
j:
	P = *(*int32)(unsafe.Add(a, _consts[131]))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 25702016
	T = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = T - Q
	U = 25702052
	V = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = V - 1
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	k = l
	goto c
n:
	u = g
p:
	v = 23766712
	n = Fn19927(m, c, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if c == 0 {
		d = v
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if w == 0 {
		goto f
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c)+144)))
	if uint32(ab) < 2 {
		goto f
	}
	d = w + 40
e:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if z&8192 != 0 {
		goto q
	}
r:
	if c != 0 {
		goto s
	}
t:
	if n == 0 {
		goto g
	}
	i = 0
u:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i+n))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[134]))))
	if o == E {
		goto v
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[127]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[127]))))
	if ah != ai {
		goto g
	}
w:
	i = i + 1
	goto u
x:
	j = e
	goto o
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = 25
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = y
	Fn19925(m, x, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = v
	goto e
q:
	ad = z&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ad)
	goto r
s:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if B == 0 {
		goto y
	}
z:
	af = Fn19916(m, A, B)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	D = af
A:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	goto t
y:
	C = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if ae == C {
		D = C
		goto A
	}
	goto z
b:
	ar = Fn19905(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 100 {
		u = e
		goto p
	}
	goto x
g:
	ap = Fn21032(m, l0, n, d, b+36)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = u
	goto b
B:
	if p&8 != 0 {
		goto C
	}
	G = 0
	if p&18 == 0 {
		r = G
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj == 0 {
		r = G
		goto h
	}
	ak = m.G0
	F = 16
	f = ak - F
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	ao = Fn20042(m, al, f+8, am, an)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + F
	r = ax
h:
	e = base.I32_wrap_i64(r)
	goto b
v:
	if o != 0 {
		goto w
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if p&36 == 0 {
		goto B
	}
	aw = *(*int64)(unsafe.Add(a, uint32(d)))
	e = base.I32_wrap_i64(aw)
	goto b
C:
	s = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(s, float64(-9.223372036854775e+18)) != 0 {
		goto D
	}
	if base.F64_gt(s, float64(9.223372036854775e+18)) != 0 {
		goto E
	}
	e = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
	goto b
D:
	e = 0
	goto b
E:
	e = -1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = j
	if q != 0 {
		k = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l1
	k = 0
	goto c
}
func Fn21024(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var s, I, d, J, K, t, u, L, b, N, O, e, P, Q, R, S int32
	var T, j, c, U, v, w, x, k, y, z, l, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, n, A, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, B, aq, ar, f, as, at, au, C, av, aw, D, E, g, ax int32
	var o, ay, az, aA, aB, aC, aD, aE, aF, aG, p, aH, F, aI, q, aJ int32
	var aK, aL, aM, aN, r, aO, aP, h int32
	var G, i, aQ, aR, H int64
	_, _, _, _, _, _, _, _ = Z, ab, ak, am, aB, aD, aF, aO
	s = 0
	I = m.G0
	d = I - 16
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+56))
	if K == s {
		goto i
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	u = Fn20998(m, l0, 7, d+12, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if u != 0 {
		h = u
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = Fn20025(m, b, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if P&144 != 0 {
		goto j
	}
	R = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(R)
	*(*int64)(unsafe.Add(a, uint32(e))) = l1
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+40))
	if T != 0 {
		goto k
	}
l:
	aQ = int64(*(*int32)(unsafe.Add(a, uint32(l2)+4)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	av = Fn20025(m, b, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto d
	}
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	E = 0
	g = Fn19921(m, D+40, C, aQ, E, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o)+84)))
	*(*uint8)(unsafe.Add(a, uint32(D)+58)) = uint8(ay)
	if g != 0 {
		goto m
	}
n:
	aD = Fn19905(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
o:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < aR {
		goto p
	}
q:
	F = Fn19915(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(aJ)
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	aK = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(aK)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	if F == q {
		goto r
	}
e:
	aM = Fn19916(m, p, F)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	r = aM
f:
	aO = Fn20025(m, b, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	h = r
b:
	m.G0 = d + 16
	return h
i:
	h = s
	goto b
a:
	return 0
j:
	Fn19920(m, e, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn21014(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c == 0 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v - w
	G = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if w < v {
		i = G
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < x {
		goto t
	}
u:
	ag = *(*int32)(unsafe.Add(a, _consts[129]))
	if ag != 0 {
		goto v
	}
w:
	ao = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[ao].(func(*base.Module, int32))(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	i = G
g:
	B = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 0
	aq = Fn20025(m, b, 2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+97)))
	if as&144 != 0 {
		goto x
	}
	au = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+96)) = uint16(au)
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = i
h:
	if B != 0 {
		h = B
		goto b
	}
	goto l
s:
	i = 0
	goto g
t:
	k = c + 40
	y = 0
	z = x
y:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		goto z
	}
	n = z
A:
	A = y + 1
	if A < n {
		k = k + 12
		y = A
		z = n
		goto y
	}
	goto u
z:
	V = *(*int32)(unsafe.Add(a, _consts[129]))
	if V != 0 {
		goto B
	}
C:
	ad = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[ad].(func(*base.Module, int32))(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = af
	goto A
B:
	W = *(*int32)(unsafe.Add(a, _consts[131]))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 25702016
	aa = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = aa - X
	ab = 25702052
	ac = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = ac - 1
	goto C
v:
	ah = *(*int32)(unsafe.Add(a, _consts[131]))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 25702016
	al = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = al - ai
	am = 25702052
	an = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = an - 1
	goto w
x:
	Fn19920(m, f+80, i)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
d:
	aF = Fn19905(m, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
	r = 0
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = g
	Fn19925(m, o, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = Fn19916(m, aA, g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto n
p:
	Fn19914(m, p, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto q
r:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if aL == 0 {
		r = 0
		goto f
	}
	goto e
	goto e
}
func Fn21446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, x, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var d, ab, ac, y, o, p, q, z, e, g, r, ad, A, B, C, D int32
	var ae, af, ag, ah, E, ai, aj, ak, i, al, c, am, an, ao, ap, aq int32
	var ar, as, at, j, au, av, aw, ax, ay, az, aA, aB, aC, s, F, G int32
	var f, h, t, aD, H, I, J, K, aE, aF, aG, aH, L, u, k, aI int32
	var aJ, aK int32
	var l, v, n, w int64
	_, _, _, _, _ = ag, av, ay, aB, aG
	N = m.G0
	b = N - 2112
	m.G0 = b
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if O&8 == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if P != 0 {
		goto k
	}
	if 2 < uint32(l1) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if E != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, _consts[135]))
	if ak <= 0 {
		goto g
	}
m:
	i = b - -64
	al = m.G0
	c = al - 48
	m.G0 = c
	n = *(*int64)(unsafe.Add(a, uint32(l0)+1528))
	w = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if 0 <= w {
		goto n
	}
	if 0 <= n {
		goto o
	}
	as = Fn21616(m, i, 2048, 9293349, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	j = as
h:
	m.G0 = c + 48
	au = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	av = Fn27911(m, b - -64, j, 1, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
g:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	ay = Fn27911(m, l1*3+23796848, 2, 1, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	aB = Fn27911(m, l2, l3, 1, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	m.G0 = b + 2112
	return
j:
	L = b + 56
	u = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if u == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	if k == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if aI != 764702 {
		goto c
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(k)+84)))
	if uint32(aJ) < uint32(u) {
		goto c
	}
	aK = u - 1
	*(*uint16)(unsafe.Add(a, uint32(k)+84)) = uint16(aK)
c:
	goto f
b:
	s = b + 56
	F = 0
	G = 16390
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(F)
	if l0 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	if h == 0 {
		goto p
	}
	t = h << 1
q:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(t+(f+84)))))
	if G == aD {
		goto d
	}
	H = t - 2
	if H != 0 {
		t = H
		goto q
	}
	if 14 < uint32(h) {
		goto d
	}
	I = h
r:
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(f+I<<(uint(J)%32))+86)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	K = h + J
	*(*uint16)(unsafe.Add(a, uint32(f)+84)) = uint16(K)
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(K)
d:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, aE)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if x != 0 {
		goto s
	}
	if 2047 < uint32(l3) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[135]))
	if S <= 0 {
		goto b
	}
t:
	l = *(*int64)(unsafe.Add(a, uint32(l0)+1528))
	v = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if 0 <= v {
		goto u
	}
	if 0 <= l {
		goto v
	}
	Z = Fn21616(m, b - -64, 2048, 9293349, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = Z
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	ab = Fn21616(m, b - -64 + d, 2048-d, 8558088, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = ab + d
	if 2047 <= uint32(y) {
		goto w
	}
	o = y
x:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b - -64 + o))) = uint8(p)
	q = b + 56
	z = 16390
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(p)
	if l0 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	if g == 0 {
		goto y
	}
	r = g << 1
z:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(r+(e+84)))))
	if z == ad {
		goto e
	}
	A = r - 2
	if A != 0 {
		r = A
		goto z
	}
	if 14 < uint32(g) {
		goto e
	}
	B = g
A:
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(e+B<<(uint(C)%32))+86)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	D = g + C
	*(*uint16)(unsafe.Add(a, uint32(e)+84)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(D)
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, b - -64, o, ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto j
s:
	if 2047 < uint32(l3) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if Q <= 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[135]))
	if 0 < R {
		goto t
	}
	goto b
u:
	if 0 <= l {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	V = Fn21616(m, b - -64, 2048, 9293356, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = V
	goto i
B:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	T = Fn21616(m, b - -64, 2048, 9293399, b+16)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		d = T
		goto i
	}
a:
	return
v:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	X = Fn21616(m, b - -64, 2048, 9293389, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
	goto i
w:
	*(*int32)(unsafe.Add(a, uint32(b)+2107)) = 170798638
	o = 2047
	goto x
y:
	B = p
	goto A
l:
	ai = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ai <= 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, _consts[135]))
	if 0 < aj {
		goto m
	}
	goto g
n:
	if 0 <= n {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	ao = Fn21616(m, i, 2048, 9293356, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = ao
	goto h
C:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	am = Fn21616(m, i, 2048, 9293399, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	j = am
	goto h
o:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	aq = Fn21616(m, i, 2048, 9293389, c+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = aq
	goto h
p:
	I = F
	goto r
}
func Fn22195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, K, L, N, s, O, P, Q, R, S, g, T, U, V, W, X int32
	var i, j, Y, k, Z, l, n, t, aa, u, v, w, o, ab, ac, ad int32
	var b, c, p, ae, x, af, y, ag, ah, ai, z, A, d, B, C, D int32
	var q, aj, ak, h, al, r, am, E, F, an, ao, G, H, e, f, I int32
	var ap, aq, ar int32
	_ = W
	J = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	if J != 0 {
		goto m
	}
	if l3 == 0 {
		goto n
	}
	g = l3
o:
	switch g - 2 {
	case 0:
		goto p
	case 1:
		goto e
	default:
	}
q:
	W = Fn22194(m, l0, l2, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = g
f:
	j = 1
	switch i - 2 {
	case 0:
		goto d
	case 1:
		l = j
		goto g
	default:
		e = j
		f = j
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+804))
	if I != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+804)) = 0
	if f != 0 {
		goto t
	}
h:
	return e
i:
	H = 1
	e = H
	f = H
	goto b
j:
	e = G
	f = 0
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	switch n {
	case 0:
		goto u
	case 1:
		e = n
		f = l
		goto b
	case 2:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = n - 1
u:
	u = l0 + 796
	if u == 0 {
		goto c
	}
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	o = Fn22184(m, l0, v, w, 1, 20)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if o == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+204)) = o
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = ad | 512
	b = o + w*20
	c = u
	p = 1
x:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	y = af & 11
	if y == x {
		goto y
	}
	A = y
z:
	d = A
A:
	B = d & (0 - d)
	if d != B {
		d = B ^ d
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(d)
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == 0 {
		goto B
	}
	q = Fn22183(m, l0, C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if q == 0 {
		goto C
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		r = h
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, q, al, h)
	r = h
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	am = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	*(*int32)(unsafe.Add(a, uint32(l1)+208)) = am + 1
	E = b + 20
D:
	F = 1
	if F < p {
		b = E
		c = c + 20
		p = p - F
		goto x
	}
	Fn22180(m, l0, v)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	G = 2
	goto j
d:
	k = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if Z&32 == 0 {
		e = k
		f = k
		goto b
	}
	l = k
	goto g
E:
	Fn22171(m, l0, 8720800)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	K = Fn22196(m, l0, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	s = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l0, l0+796)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s < 0 {
		goto E
	}
	if s != 0 {
		G = 3
		goto j
	}
	if 1 < l3 {
		i = l3
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	if 1 < P {
		goto d
	}
	Fn22172(m, l0, 9157428)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn22173(m, l0, 8533382)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto d
	}
a:
	return 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	g = S
	goto o
e:
	U = Fn22196(m, l0, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto i
	}
	i = g
	goto f
p:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if T&32 == 0 {
		goto q
	}
	goto e
v:
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = t
	Fn22175(m, l0, 8842927)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = t
	f = l
	goto b
w:
	Fn22176(m, l0, 8533521)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
l:
	Fn22165(m, l0, 8533339)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if ag&128 != 0 {
		goto l
	}
	Fn22173(m, l0, 8663171)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	z = ai & 11
	if z == 0 {
		goto l
	}
	A = z
	goto z
B:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	r = D
	goto k
C:
	Fn22176(m, l0, 8397326)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = b
	goto D
r:
	Fn22180(m, l0, I)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto s
F:
	Fn22171(m, l0, 8720854)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if aq&32 == 0 {
		goto F
	}
	goto h
	goto h
}
func Fn22212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, X, b, Y, o, p, Z, q, aa, ab, r, ac, ad, ae, s, t int32
	var af, ag, ah, d, ai, u, v, aj, ak, al, w, x, am, y, z, an int32
	var ao, ap, A, B, aq, C, D, ar, as, at, E, F, au, G, H, av int32
	var aw, ax, I, J, ay, K, L, az, aA, aB, N, O, aC, P, Q, aD int32
	var aE, aF, R, S, aG, T, e, aH, aI, aJ, U, V, aK, f, g, h int32
	var i, j, k, l, aL, W, aM, c int32
	n = 0
	X = m.G0
	b = X - 32
	m.G0 = b
	if l0 != 0 {
		goto e
	}
f:
	r = 0
	ac = Fn22194(m, l0, r, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		c = n
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	s = ae << 24
	t = 0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	d = af | ag<<16 | ah<<8 | s
	if base.B2i32(s < t)&base.B2i32(t <= d-1) != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	u = ai << 24
	v = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	w = aj | ak<<16 | al<<8 | u
	x = base.B2i32(u < v) & base.B2i32(v <= w-1)
	if x != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	y = am << 24
	z = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	A = an | ao<<16 | ap<<8 | y
	B = base.B2i32(y < z) & base.B2i32(z <= A-1)
	if B != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	C = aq << 24
	D = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	E = ar | as<<16 | at<<8 | C
	F = base.B2i32(C < D) & base.B2i32(D <= E-1)
	if F != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	G = au << 24
	H = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	I = av | aw<<16 | ax<<8 | G
	J = base.B2i32(G < H) & base.B2i32(H <= I-1)
	if J != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	K = ay << 24
	L = 0
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	N = az | aA<<16 | aB<<8 | K
	O = base.B2i32(K < L) & base.B2i32(L <= N-1)
	if O != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	P = aC << 24
	Q = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	R = aD | aE<<16 | aF<<8 | P
	S = base.B2i32(P < Q) & base.B2i32(Q <= R-1)
	if S != 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	T = aG << 24
	e = 0
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	U = aH | aI<<16 | aJ<<8 | T
	V = base.B2i32(T < e) & base.B2i32(e <= U-1)
	if V == e {
		goto g
	}
a:
	Fn22175(m, l0, 8891348)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	c = n
c:
	m.G0 = b + 32
	return c
e:
	Fn22187(m, l0, b, 32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	p = 768
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if Z&32 != 0 {
		goto h
	}
	q = base.B2i32(o&2048 == 0)
i:
	if q == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	ab = Fn13275(m, aa, b, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = ab
j:
	goto f
b:
	return 0
h:
	q = base.B2i32(o&p != p)
	goto i
g:
	if V != 0 {
		goto k
	}
	f = U
l:
	if S != 0 {
		goto m
	}
	g = R
n:
	if O != 0 {
		goto o
	}
	h = N
p:
	if J != 0 {
		goto q
	}
	i = I
r:
	if F != 0 {
		goto s
	}
	j = E
t:
	if B != 0 {
		goto u
	}
	k = A
v:
	if x != 0 {
		goto w
	}
	l = w
x:
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+264)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+260)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+252)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+248)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+244)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+240)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+236)) = h
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aL | 4
d:
	W = 3
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+358)))
	if aM&1 != 0 {
		c = W
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+512)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+500)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+496)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = h
	c = W
	goto c
k:
	f = 0
	goto l
m:
	g = 0
	goto n
o:
	h = 0
	goto p
q:
	i = 0
	goto r
s:
	j = 0
	goto t
u:
	k = 0
	goto v
w:
	l = 0
	goto x
}
func Fn22603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, ap, z, aq, A, ar, B, C, D, E, F, e, i, G, H, I int32
	var J, K, L, b, c, j, k, q, r, N, as, f, O, at, au, P int32
	var av, aw, ax, l, s, ay, d, n, az, o, aA, Q, p, R, t, aB int32
	var S, aC, aD, T, U, u, aE, aF, aG, v, aH, aI, aJ, V, W, X int32
	var Y, Z, aa, ab, ac, aK, g, h, ad, ae, af, ag, ah, aL, ai, aj int32
	var aM, aN, ak, aO, aP, aQ, al, w, aR, am, aS, an, aT, ao, x, aU int32
	var aV, aW int32
	y = l2 << 2
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y+ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aq+y)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = ar + l2<<3
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	G = *(*int32)(unsafe.Add(a, uint32(i)+52))
	H = *(*int32)(unsafe.Add(a, uint32(i)+48))
	I = *(*int32)(unsafe.Add(a, uint32(i)+44))
	J = *(*int32)(unsafe.Add(a, uint32(i)+40))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	L = int32(uint32(K) >> 1)
	if L != 0 {
		b = E
		c = F
		j = D
		k = C
		q = z
		r = A
		N = L
		for {
			as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
			f = 2
			O = as << (uint(f) % 32)
			at = *(*int32)(unsafe.Add(a, uint32(I+O)))
			au = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
			P = au << (uint(f) % 32)
			av = *(*int32)(unsafe.Add(a, uint32(H+P)))
			aw = *(*int32)(unsafe.Add(a, uint32(O+G)))
			ax = *(*int32)(unsafe.Add(a, uint32(P+J)))
			l = e + ax
			s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(l+s))))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ay)
			d = 1
			n = e + (av+aw)>>16
			az = int32(*(*uint8)(unsafe.Add(a, uint32(s+n))))
			*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(az)
			o = at + e
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(s+o))))
			Q = 3
			p = 255
			*(*uint8)(unsafe.Add(a, uint32(c+Q))) = uint8(p)
			*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(aA)
			R = 4
			t = int32(*(*uint8)(unsafe.Add(a, uint32(j+d))))
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(l+t))))
			*(*uint8)(unsafe.Add(a, uint32(c+R))) = uint8(aB)
			S = 5
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(t+n))))
			*(*uint8)(unsafe.Add(a, uint32(c+S))) = uint8(aC)
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(t+o))))
			T = 7
			*(*uint8)(unsafe.Add(a, uint32(c+T))) = uint8(p)
			U = 6
			*(*uint8)(unsafe.Add(a, uint32(c+U))) = uint8(aD)
			u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(l+u))))
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aE)
			aF = int32(*(*uint8)(unsafe.Add(a, uint32(u+n))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(aF)
			aG = int32(*(*uint8)(unsafe.Add(a, uint32(u+o))))
			*(*uint8)(unsafe.Add(a, uint32(b+Q))) = uint8(p)
			*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(aG)
			v = int32(*(*uint8)(unsafe.Add(a, uint32(k+d))))
			aH = int32(*(*uint8)(unsafe.Add(a, uint32(l+v))))
			*(*uint8)(unsafe.Add(a, uint32(b+R))) = uint8(aH)
			aI = int32(*(*uint8)(unsafe.Add(a, uint32(v+n))))
			*(*uint8)(unsafe.Add(a, uint32(b+S))) = uint8(aI)
			aJ = int32(*(*uint8)(unsafe.Add(a, uint32(v+o))))
			*(*uint8)(unsafe.Add(a, uint32(b+T))) = uint8(p)
			*(*uint8)(unsafe.Add(a, uint32(b+U))) = uint8(aJ)
			V = k + f
			W = 8
			X = c + W
			Y = j + f
			Z = b + W
			aa = q + d
			ab = r + d
			ac = N - d
			if ac != 0 {
				b = Z
				c = X
				j = Y
				k = V
				q = aa
				r = ab
				N = ac
				continue
			}
			break
			break
		}
		aK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		g = Z
		h = X
		ad = Y
		ae = V
		af = aa
		ag = ab
		ah = aK
	} else {
		g = E
		h = F
		ad = D
		ae = C
		af = z
		ag = A
		ah = K
	}
	if ah&1 != 0 {
		aL = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
		ai = 2
		aj = aL << (uint(ai) % 32)
		aM = *(*int32)(unsafe.Add(a, uint32(I+aj)))
		aN = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
		ak = aN << (uint(ai) % 32)
		aO = *(*int32)(unsafe.Add(a, uint32(H+ak)))
		aP = *(*int32)(unsafe.Add(a, uint32(aj+G)))
		aQ = *(*int32)(unsafe.Add(a, uint32(ak+J)))
		al = e + aQ
		w = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(al+w))))
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aR)
		am = e + (aP+aO)>>16
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(w+am))))
		*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(aS)
		an = aM + e
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(w+an))))
		ao = 255
		*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(ao)
		*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aT)
		x = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(al+x))))
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aU)
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(x+am))))
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aV)
		aW = int32(*(*uint8)(unsafe.Add(a, uint32(x+an))))
		*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(ao)
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(aW)
	} else {
	}
	return
}
func Fn22616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, at, D, au, E, av, F, G, H, I, J, e, i, K, L, N int32
	var O, P, Q, j, k, l, n, u, v, R, aw, b, S, ax, c, o int32
	var ay, w, az, aA, T, aB, aC, g, p, aD, aE, q, aF, aG, x, aH int32
	var d, r, aI, f, s, aJ, U, aK, aL, aM, y, aN, aO, aP, aQ, z int32
	var aR, aS, aT, V, aU, aV, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, aW, ak, al, aX, aY, am, aZ, h, an, a0, A, a1 int32
	var t, ao, a2, ap, a3, aq, ar, a4, as, a5, a6, a7, B, a8, a9, ba int32
	var bb int32
	C = l2 << 2
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C+at)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(au+C)))
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = av + l2<<3
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	K = *(*int32)(unsafe.Add(a, uint32(i)+52))
	L = *(*int32)(unsafe.Add(a, uint32(i)+48))
	N = *(*int32)(unsafe.Add(a, uint32(i)+44))
	O = *(*int32)(unsafe.Add(a, uint32(i)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = int32(uint32(P) >> 1)
	if Q != 0 {
		j = G
		k = H
		l = J
		n = I
		u = D
		v = E
		R = Q
		for {
			aw = int32(*(*int16)(unsafe.Add(a, uint32(v))))
			b = 2
			S = aw << (uint(b) % 32)
			ax = *(*int32)(unsafe.Add(a, uint32(N+S)))
			c = 1
			o = e + ax<<(uint(c)%32)
			ay = int32(*(*int16)(unsafe.Add(a, uint32(k+b))))
			w = ay << (uint(c) % 32)
			az = int32(*(*int16)(unsafe.Add(a, uint32(o+w))))
			aA = int32(*(*int16)(unsafe.Add(a, uint32(u))))
			T = aA << (uint(b) % 32)
			aB = *(*int32)(unsafe.Add(a, uint32(L+T)))
			aC = *(*int32)(unsafe.Add(a, uint32(S+K)))
			g = 16
			p = e + (aB+aC)>>(uint(g)%32)<<(uint(c)%32)
			aD = int32(*(*uint16)(unsafe.Add(a, uint32(p+w))))
			aE = *(*int32)(unsafe.Add(a, uint32(T+O)))
			q = e + aE<<(uint(c)%32)
			aF = int32(*(*uint16)(unsafe.Add(a, uint32(q+w))))
			aG = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			x = aG << (uint(c) % 32)
			aH = int32(*(*uint16)(unsafe.Add(a, uint32(p+x))))
			d = 3
			r = 2016
			aI = int32(*(*uint16)(unsafe.Add(a, uint32(x+q))))
			f = 8
			s = 63488
			aJ = int32(*(*int16)(unsafe.Add(a, uint32(o+x))))
			U = int32(uint32(aJ) >> (uint(d) % 32))
			aK = aH<<(uint(d)%32)&r | aI<<(uint(f)%32)&s | U
			*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aK)
			aL = int32(uint32((aD<<(uint(d)%32)&r|aF<<(uint(f)%32)&s|int32(uint32(az)>>(uint(d)%32)))<<(uint(g)%32)|U) >> (uint(g) % 32))
			*(*uint16)(unsafe.Add(a, uint32(l+b))) = uint16(aL)
			aM = int32(*(*int16)(unsafe.Add(a, uint32(j+b))))
			y = aM << (uint(c) % 32)
			aN = int32(*(*int16)(unsafe.Add(a, uint32(o+y))))
			aO = int32(*(*uint16)(unsafe.Add(a, uint32(p+y))))
			aP = int32(*(*uint16)(unsafe.Add(a, uint32(y+q))))
			aQ = int32(*(*int16)(unsafe.Add(a, uint32(j))))
			z = aQ << (uint(c) % 32)
			aR = int32(*(*uint16)(unsafe.Add(a, uint32(p+z))))
			aS = int32(*(*uint16)(unsafe.Add(a, uint32(z+q))))
			aT = int32(*(*int16)(unsafe.Add(a, uint32(o+z))))
			V = int32(uint32(aT) >> (uint(d) % 32))
			aU = aR<<(uint(d)%32)&r | aS<<(uint(f)%32)&s | V
			*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aU)
			aV = int32(uint32((aO<<(uint(d)%32)&r|aP<<(uint(f)%32)&s|int32(uint32(aN)>>(uint(d)%32)))<<(uint(g)%32)|V) >> (uint(g) % 32))
			*(*uint16)(unsafe.Add(a, uint32(n+b))) = uint16(aV)
			W = 4
			X = j + W
			Y = l + f
			Z = k + W
			aa = n + f
			ab = u + b
			ac = v + b
			ad = R - c
			if ad != 0 {
				j = X
				k = Z
				l = Y
				n = aa
				u = ab
				v = ac
				R = ad
				continue
			}
			break
			break
		}
		ae = X
		af = Z
		ag = Y
		ah = aa
		ai = ab
		aj = ac
	} else {
		ae = G
		af = H
		ag = J
		ah = I
		ai = D
		aj = E
	}
	if P&1 != 0 {
		aW = int32(*(*int16)(unsafe.Add(a, uint32(ai))))
		ak = 2
		al = aW << (uint(ak) % 32)
		aX = *(*int32)(unsafe.Add(a, uint32(L+al)))
		aY = int32(*(*int16)(unsafe.Add(a, uint32(aj))))
		am = aY << (uint(ak) % 32)
		aZ = *(*int32)(unsafe.Add(a, uint32(K+am)))
		h = 1
		an = e + (aX+aZ)>>16<<(uint(h)%32)
		a0 = int32(*(*int16)(unsafe.Add(a, uint32(af))))
		A = a0 << (uint(h) % 32)
		a1 = int32(*(*uint16)(unsafe.Add(a, uint32(an+A))))
		t = 3
		ao = 2016
		a2 = *(*int32)(unsafe.Add(a, uint32(al+O)))
		ap = e + a2<<(uint(h)%32)
		a3 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+A))))
		aq = 8
		ar = 63488
		a4 = *(*int32)(unsafe.Add(a, uint32(am+N)))
		as = e + a4<<(uint(h)%32)
		a5 = int32(*(*int16)(unsafe.Add(a, uint32(as+A))))
		a6 = a1<<(uint(t)%32)&ao | a3<<(uint(aq)%32)&ar | int32(uint32(a5)>>(uint(t)%32))
		*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(a6)
		a7 = int32(*(*int16)(unsafe.Add(a, uint32(ae))))
		B = a7 << (uint(h) % 32)
		a8 = int32(*(*uint16)(unsafe.Add(a, uint32(an+B))))
		a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+B))))
		ba = int32(*(*int16)(unsafe.Add(a, uint32(B+as))))
		bb = a8<<(uint(t)%32)&ao | a9<<(uint(aq)%32)&ar | int32(uint32(ba)>>(uint(t)%32))
		*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(bb)
	} else {
	}
	return
}
func Fn22694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, l, af, ag, ah, ai, w, d, f, aj, b, n, g, x, h, ak int32
	var y, al, z, am, an, A, k, B, C, ao, ap, p, aq, D, ar, q int32
	var as, at, r, E, F, au, av, G, H, I, J, K, L, N, O, P int32
	var c, s, aw, i, t, Q, u, R, v, o, S, ax, T, e, U, V int32
	var ay, W, X, j, az, aA, Y, Z, aB, aC, aa, ab, aD, aE, ac, ad int32
	ae = m.G0
	l = ae - 144
	m.G0 = l
	af = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+124))
	if ah == 8 {
		ai = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if ai == 12 {
			w = 16
		} else {
			w = 1
		}
		d = w
	} else {
		d = 1
	}
	f = af + 4096
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = l2
	n = 0
	for {
		g = n + l
		x = 96
		h = n + aj
		ak = *(*int32)(unsafe.Add(a, uint32(h+128)))
		y = -64
		al = int32(*(*int16)(unsafe.Add(a, uint32(b-y))))
		z = ak * (d * al)
		am = *(*int32)(unsafe.Add(a, uint32(h)))
		an = int32(*(*int16)(unsafe.Add(a, uint32(b))))
		A = am*(d<<13*an) | 2048
		k = 12
		B = (z*-11586 + A) >> (uint(k) % 32)
		C = 32
		ao = *(*int32)(unsafe.Add(a, uint32(h+C)))
		ap = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
		p = ao * (d * ap)
		aq = *(*int32)(unsafe.Add(a, uint32(h+x)))
		D = 48
		ar = int32(*(*int16)(unsafe.Add(a, uint32(b+D))))
		q = aq * (d * ar)
		as = *(*int32)(unsafe.Add(a, uint32(h+160)))
		at = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
		r = as * (d * at)
		E = (p - (q + r)) << 1
		*(*int32)(unsafe.Add(a, uint32(g+x))) = B - E
		F = 24
		*(*int32)(unsafe.Add(a, uint32(g+F))) = B + E
		au = *(*int32)(unsafe.Add(a, uint32(h-y)))
		av = int32(*(*int16)(unsafe.Add(a, uint32(b+C))))
		G = au * (d * 10033 * av)
		H = z*5793 + A
		I = G + H
		J = (p + r) * 2998
		K = 13
		L = J + (p+q)<<(uint(K)%32)
		*(*int32)(unsafe.Add(a, uint32(g+120))) = (I - L) >> (uint(k) % 32)
		*(*int32)(unsafe.Add(a, uint32(g))) = (L + I) >> (uint(k) % 32)
		N = H - G
		O = J + (r-q)<<(uint(K)%32)
		*(*int32)(unsafe.Add(a, uint32(g+72))) = (N - O) >> (uint(k) % 32)
		*(*int32)(unsafe.Add(a, uint32(g+D))) = (N + O) >> (uint(k) % 32)
		P = n + 4
		if P != F {
			b = b + 2
			n = P
			continue
		}
		break
		break
	}
	c = l
	s = 0
	for {
		aw = *(*int32)(unsafe.Add(a, uint32(l3+s)))
		i = aw + l4<<1
		t = *(*int32)(unsafe.Add(a, uint32(c+20)))
		Q = 4
		u = *(*int32)(unsafe.Add(a, uint32(c+Q)))
		R = (t + u) * 2998
		v = *(*int32)(unsafe.Add(a, uint32(c+12)))
		o = 13
		S = R + (v+u)<<(uint(o)%32)
		ax = *(*int32)(unsafe.Add(a, uint32(c)))
		T = ax<<(uint(o)%32) + 65536
		e = 16
		U = *(*int32)(unsafe.Add(a, uint32(c+e)))
		V = T + U*5793
		ay = *(*int32)(unsafe.Add(a, uint32(c+8)))
		W = ay * 10033
		X = V + W
		j = 32766
		az = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(S+X)>>(uint(e)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(az)
		aA = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(X-S)>>(uint(e)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(aA)
		Y = (u - (t + v)) << (uint(o) % 32)
		Z = U*-11586 + T
		aB = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(Y+Z)>>(uint(e)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aB)
		aC = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(Z-Y)>>(uint(e)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(aC)
		aa = R + (t-v)<<(uint(o)%32)
		ab = V - W
		aD = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(aa+ab)>>(uint(e)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(aD)
		aE = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(ab-aa)>>(uint(e)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aE)
		ac = 24
		ad = s + Q
		if ad != ac {
			c = c + ac
			s = ad
			continue
		}
		break
		break
	}
	m.G0 = l + 144
	return
}
func Fn23026(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, P, e, Q, R, p, q, r, s, d, S, f, T, U, V int32
	var W, X, Y, t, Z, u, v, aa, ab, ac, l, ad, ae, w, af, x int32
	var y, ag, ah, ai, aj, g, ak, z, h, i, A, j, al, B, k, am int32
	var C, n, D, an, ao, E, F, G, H, o, ap, c, aq, ar, as, at int32
	var au, I, av, aw, J, ax, ay, az, K, aA, aB, aC, aD, aE, aF, L int32
	var N, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY int32
	_, _, _, _, _, _, _, _, _, _ = aa, ag, ai, ar, av, aN, aP, aR, aT, aX
	O = m.G0
	b = O - 240
	m.G0 = b
	if l1 != 0 {
		goto h
	}
i:
	m.G0 = b + 240
	return
h:
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+172)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 24307284
	e = l0 + 1928
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch Q {
	case 0:
		r = 9355702
		goto b
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = b + 168
	S = m.G0
	f = S - 16
	m.G0 = f
	T = Fn26325(m, l1, s, 0, f+12, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V <= 0 {
		goto l
	}
m:
	m.G0 = f + 16
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac <= 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if uint32(g) <= 127 {
		goto p
	}
q:
	z = 0
r:
	*(*uint8)(unsafe.Add(a, uint32(b+164))) = uint8(z)
	h = l1 + 2
	i = b + 165
	A = 4
s:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(j) <= 127 {
		goto t
	}
u:
	B = 0
v:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(B)
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if uint32(k) <= 127 {
		goto w
	}
x:
	C = 0
y:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(C)
	n = 2
	D = A - n
	if n < D {
		h = h + 4
		i = i + n
		A = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch an {
	case 0:
		G = 9355702
		goto d
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = r
	goto c
j:
	r = l0 + 1947
	goto b
k:
	R = *(*int32)(unsafe.Add(a, uint32(e)+28))
	p = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if p != 0 {
		goto B
	}
	q = 9355702
C:
	s = q
	goto c
B:
	q = p
	goto C
a:
	return
l:
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if X&1 != 0 {
		goto D
	}
E:
	t = 0
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if u < t {
		goto F
	}
	v = u >> 5
G:
	aa = Fn26644(m, d, t, v, T, 0, W)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto m
D:
	Y = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(Y)
	goto E
F:
	v = Z
	goto G
n:
	l = l0 + 580
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ad&1 != 0 {
		goto H
	}
I:
	w = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l0)+584)))
	if x < w {
		goto J
	}
	y = x >> 5
K:
	ag = Fn26644(m, l, w, y, l1, 0, 3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn26653(m, l0+516, b+168)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto o
H:
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(ae)
	goto I
J:
	y = af
	goto K
p:
	ak = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[136])))
	if int32(uint32(ak)>>(uint(g)%32))&1 != 0 {
		z = g
		goto r
	}
	goto q
t:
	al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[136])))
	if int32(uint32(al)>>(uint(j)%32))&1 != 0 {
		B = j
		goto v
	}
	goto u
w:
	am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[136])))
	if int32(uint32(am)>>(uint(k)%32))&1 != 0 {
		C = k
		goto y
	}
	goto x
e:
	o = Fn26784(m, 8581621, H, b+160)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = Fn26786(m, o, 8550587, 0, b+160)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn26786(m, c, b+164, c, b+160)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if 0 < at {
		goto f
	}
	if c == 0 {
		goto L
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+108))
	I = au
M:
	if I < 3 {
		goto f
	}
	av = Fn26779(m, c, 2, c, b+160)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J
	ax = Fn26782(m, c, J, b+156, b+160)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = ax
	az = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	K = Fn26782(m, c, 1, b+28, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	aB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aB <= 0 {
		goto N
	}
	Fn26629(m, b+92)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
O:
	L = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	N = Fn26782(m, c, L, b+236, b+160)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	aH = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aH <= 0 {
		goto P
	}
	Fn26629(m, b+28)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aM <= 0 {
		goto R
	}
S:
	aR = Fn26647(m, b+28)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn26647(m, b+92)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
f:
	if c != 0 {
		goto T
	}
U:
	if o != 0 {
		goto V
	}
g:
	aX = Fn26647(m, b+168)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto i
d:
	H = G
	goto e
z:
	G = l0 + 1947
	goto d
A:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+28))
	E = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if E != 0 {
		goto W
	}
	F = 9355702
X:
	H = F
	goto e
W:
	F = E
	goto X
L:
	I = 0
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = K
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn26639(m, b+92, 1, b+236, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = N
	aI = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn26639(m, b+28, 1, b+232, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	goto Q
R:
	aN = Fn26653(m, l0+1092, b+28)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn26653(m, l0+644, b+92)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto S
T:
	Fn26767(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto U
V:
	Fn26767(m, o)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn24344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, ap, aq, ar, as, V, at, au, W, av, g, d, w, q, x, y int32
	var z, A, aw, l, X, Y, ax, Z, aa, r, G, ab, ay, ac, h, i int32
	var az, ad, H, ae, af, ag, ah, ai, s, c, b, n, p, t, u, I int32
	var o, J, K, aj, ak, e, j, f, v, L, B, C, D, E, F, N int32
	var O, P, Q, R, S, T, U, aA, al, am, aB, aC, an int32
	var ao int64
	k = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap <= k {
		goto h
	}
	an = k
i:
	return an
h:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137])))
	Fn25407(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
	V = Fn25405(m, as<<1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137]))) = V
	if V == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
	if 0 < au {
		goto k
	}
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = base.B2i32(aC <= 0)
	goto i
c:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	return 0
k:
	W = l0 + 7272
	av = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[139])))
	g = 0
	d = k
	w = k
	q = k
	x = k
	y = av
	z = k
	A = k
m:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[140])))
	ao = *(*int64)(unsafe.Add(a, uint32(aw+z<<3)))
	l = base.I32_wrap_i64(int64(uint64(ao) >> 32))
	if l == q {
		goto n
	}
	if uint32(l) <= uint32(y) {
		h = g
		i = y
		goto d
	}
	X = g + 1
	Y = d & 65535
	Fn26682(m, W, X, Y)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	if 2 < g {
		goto o
	}
	Z = 3
	if g <= Z {
		goto p
	}
	aa = g
q:
	r = g
	G = l0 + 7240 + g<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(ab) < uint32(l) {
		goto s
	}
	h = r + 1
	i = ab
d:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[141])))
	if uint32(l) < uint32(az) {
		goto t
	}
	af = 1280
	ag = 0
	ah = 160
	if uint32(d) < 4096 {
		goto u
	}
	if uint32(d) <= 63487 {
		goto v
	}
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[142]))) = uint8(ai)
	N = h
	O = d
	P = w
	Q = ai
	R = q
	S = x
	T = i
	U = A
g:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137])))
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(aA+z<<(uint(al)%32)))) = uint16(Q)
	am = z + al
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
	if am < aB {
		g = N
		d = O
		w = P
		q = R
		x = S
		y = T
		z = am
		A = U
		goto m
	}
	goto l
b:
	I = base.I32_wrap_i64(ao)
	o = int32(uint32(I) >> 16)
	if n == o {
		goto w
	}
	if c == 0 {
		goto x
	}
	if uint32(I) <= 83886079 {
		goto y
	}
	K = 0
	if o == 1280 {
		goto z
	}
	aj = 192
	if uint32(b) < uint32(aj) {
		e = K
		j = o
		f = aj
		goto a
	}
	if 351 < uint32(b) {
		L = c
		goto e
	}
	ak = K
A:
	e = ak
	j = o
	f = b + 32
a:
	if 1281 <= uint32(I&16191) {
		goto B
	}
	v = e
C:
	if uint32(c-3072) <= 1016 {
		B = c
		C = v
		D = j
		E = f
		F = c | v
		goto f
	}
	B = c
	C = v
	D = j
	E = f
	F = c | f | v
f:
	N = s
	O = B
	P = C
	Q = F
	R = t
	S = D
	T = u
	U = E
	goto g
n:
	s = g
	c = d
	b = A
	n = x
	p = w
	t = q
	u = y
	goto b
o:
	h = X
	i = -1
	goto d
p:
	aa = Z
	goto q
D:
	h = r + 2
	i = -1
	goto d
s:
	Fn26682(m, W, r+2, Y)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	ac = r + 1
	if ac != aa {
		r = ac
		G = G + 4
		goto r
	}
	goto D
E:
	s = h
	c = d + 8
	b = ae
	n = ad
	p = H
	t = l
	u = i
	goto b
t:
	ad = 1280
	H = 0
	ae = 160
	if d == H {
		goto F
	}
	if uint32(d) <= 4087 {
		goto E
	}
	N = h
	O = d
	P = w
	Q = 1
	R = q
	S = x
	T = i
	U = A
	goto g
F:
	s = h
	c = 3072
	b = ae
	n = ad
	p = H
	t = l
	u = i
	goto b
u:
	s = h
	c = 4096
	b = ah
	n = af
	p = ag
	t = l
	u = i
	goto b
v:
	s = h
	c = d + 1024
	b = ah
	n = af
	p = ag
	t = l
	u = i
	goto b
e:
	B = L
	C = p
	D = n
	E = b
	F = 1
	goto f
w:
	e = p
	j = n
	f = b
	goto a
x:
	if b == 0 {
		goto G
	}
	if 991 < uint32(b) {
		goto H
	}
	e = 0
	j = o
	f = b + 32
	goto a
G:
	e = 0
	j = o
	f = 384
	goto a
H:
	L = 0
	goto e
y:
	J = 0
	if b == 160 {
		e = J
		j = o
		f = J
		goto a
	}
	if uint32(b) <= 127 {
		ak = J
		goto A
	}
	L = c
	goto e
z:
	e = K
	j = 1280
	f = 160
	goto a
B:
	if 6 < uint32(e) {
		B = c
		C = e
		D = j
		E = f
		F = 1
		goto f
	}
	v = e + 1
	goto C
}
func Fn24700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, ak, c, al, l, I, am, q, an, J, n, r, K, ao, o, ap int32
	var s, L, t, aq, N, ar, u, as, e, v, at, O, P, au, Q, av int32
	var i, d, aw, w, p, R, S, ax, ay, T, x, az, aA, aB, aC, aD int32
	var U, aE, V, aF, y, z, aG, f, A, aH, W, X, aI, Y, aJ, B int32
	var j, k, aK, C, D, aL, Z, aM, aa, E, aN, g, F, aO, ab, ac int32
	var aP, ad, aQ, G, ae, aR, af, ag, aS, H, aT, aU, b int32
	var ah, ai, aj int64
	h = 0
	ak = m.G0
	c = ak - 16
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if l < h {
		goto l
	}
	I = l >> 5
m:
	if I < 3 {
		b = h
		goto a
	}
	if l&17 != 0 {
		q = 0
		goto b
	}
	if l&2 != 0 {
		q = l0 + 6
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = am
b:
	an = m.G0
	J = 16
	n = an - J
	m.G0 = n
	r = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	K = 3
	ao = Fn26873(m, q, K, 23938620, K, 69632, r, r, n+12)
	a = m.M
	m.G0 = n + J
	if ao != 0 {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if s < o {
		goto n
	}
	L = s >> 5
o:
	if uint32(L) < 4 {
		b = h
		goto a
	}
	t = l0 + 6
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s&2 != 0 {
		goto p
	}
	N = aq
q:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	switch ar - 43 {
	case 0:
		goto c
	default:
		b = h
	case 2:
		goto r
	}
a:
	m.G0 = c + 16
	return b
l:
	I = al
	goto m
n:
	L = ap
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	u = c + 12
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	e = as
	v = 0
s:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if O < 0 {
		goto t
	}
	P = O >> 5
u:
	if P <= e {
		goto d
	}
	au = Fn26664(m, l0, e)
	a = m.M
	Q = Fn26055(m, au, 10)
	a = m.M
	if Q < 0 {
		goto d
	}
	ah = base.I64_extend_i32_u(Q) + base.I64_extend_i32_s(v)*10
	if ah <= 2147483647 {
		e = e + 1
		v = base.I32_wrap_i64(ah)
		goto s
	}
	i = -1
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if w < 0 {
		goto v
	}
	p = w >> 5
w:
	if d == p {
		goto x
	}
	if 1 < uint32(d-5) {
		goto y
	}
	if uint32(p) <= uint32(d) {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w&2 != 0 {
		goto A
	}
	V = aE
B:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+V))))
	if aF != 58 {
		goto C
	}
	y = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	if p == y {
		goto D
	}
	z = c + 12
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	f = aG
	A = 0
E:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if W < 0 {
		goto F
	}
	X = W >> 5
G:
	if X <= f {
		goto f
	}
	aI = Fn26664(m, l0, f)
	a = m.M
	Y = Fn26055(m, aI, 10)
	a = m.M
	if Y < 0 {
		goto f
	}
	ai = base.I64_extend_i32_u(Y) + base.I64_extend_i32_s(A)*10
	if ai <= 2147483647 {
		f = f + 1
		A = base.I32_wrap_i64(ai)
		goto E
	}
	B = -1
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = B
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j-y != 2 {
		goto H
	}
	k = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if C < k {
		goto I
	}
	D = C >> 5
J:
	if D <= j {
		goto h
	}
	if uint32(D) <= uint32(j) {
		b = k
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C&2 != 0 {
		goto K
	}
	Z = aL
L:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1+Z))))
	if aM != 58 {
		b = k
		goto a
	}
	aa = j + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	E = c + 12
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	g = aN
	F = 0
M:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ab < 0 {
		goto N
	}
	ac = ab >> 5
O:
	if ac <= g {
		goto i
	}
	aP = Fn26664(m, l0, g)
	a = m.M
	ad = Fn26055(m, aP, 10)
	a = m.M
	if ad < 0 {
		goto i
	}
	aj = base.I64_extend_i32_u(ad) + base.I64_extend_i32_s(F)*10
	if aj <= 2147483647 {
		g = g + 1
		F = base.I32_wrap_i64(aj)
		goto M
	}
	G = -1
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = G
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ae-aa != 2 {
		b = k
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if af < 0 {
		goto P
	}
	ag = af >> 5
Q:
	if ae < ag {
		b = k
		goto a
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = aS
k:
	if 23 < H {
		goto R
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 59 < aT {
		b = 0
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l4)))
	b = base.B2i32(aU < 60)
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto c
p:
	N = t
	goto q
d:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if e == av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	i = v
	goto e
t:
	P = at
	goto u
S:
	i = -1
	goto e
v:
	p = aw
	goto w
x:
	if 10 < uint32(d) {
		goto T
	}
	R = int32(1) << (uint(d) % 32)
	if R&96 != 0 {
		goto h
	}
	if R&384 == 0 {
		goto U
	}
	S = 100
	ax = base.I32_rem_s(i, S)
	*(*int32)(unsafe.Add(a, uint32(l3))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = base.I32_div_s(ay, S)
	*(*int32)(unsafe.Add(a, uint32(l2))) = T
	H = T
	goto k
T:
	b = 0
	goto a
V:
	x = 100
	az = base.I32_rem_s(i, x)
	*(*int32)(unsafe.Add(a, uint32(l4))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = base.I32_div_s(aA, x)
	aC = base.I32_rem_s(aB, x)
	*(*int32)(unsafe.Add(a, uint32(l3))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = base.I32_div_s(aD, int32(10000))
	*(*int32)(unsafe.Add(a, uint32(l2))) = U
	H = U
	goto k
U:
	if int32(1)<<(uint(d)%32)&1536 != 0 {
		goto V
	}
	b = 0
	goto a
y:
	b = 0
	goto a
z:
	b = 0
	goto a
A:
	V = t
	goto B
C:
	b = 0
	goto a
D:
	b = 0
	goto a
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if f == aJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	B = A
	goto g
F:
	X = aH
	goto G
W:
	B = -1
	goto g
H:
	b = 0
	goto a
I:
	D = aK
	goto J
K:
	Z = t
	goto L
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if g == aQ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	G = F
	goto j
N:
	ac = aO
	goto O
X:
	G = -1
	goto j
P:
	ag = aR
	goto Q
R:
	b = 0
	goto a
}
func Fn24934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, aQ, b, aR, w, aS, aT, aU, aV, c, aW, aX, aY, g, aZ, x int32
	var U, a0, a1, V, W, a2, y, a3, z, X, Y, A, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, d, bg, Z, aa, ab, ac, B, bh int32
	var ad, C, D, E, bi, ae, af, ag, ah, F, bj, ai, G, aj, H, n int32
	var bk, I, o, bl, ak, bm, bn, al, am, J, bo, bp, an, ao, K, bq int32
	var br, bs, bt, bu, h, bv, L, bw, ap, p, i, bx, N, by, bz, bA int32
	var aq, ar, j, bB, as, k, q, bC, at, au, av, aw, r, s, ax, t int32
	var bD, ay, u, bE, az, O, aA, bF, bG, bH, aB, bI, aC, bJ, bK, bL int32
	var aD, aE, aF, aG, bM, aH, aI, aJ, aK, P, bN, aL, Q, aM, bO, aN int32
	var bP, aO, bQ, bR, bS, aP, bT, R, bU, bV, bW, e, f, bX, S, v int32
	var bY, bZ, b0, T int32
	var b1 int64
	_, _ = br, bt
	l = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l < aR {
		T = l
		goto i
	}
	w = Fn25405(m, 164)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if w != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	S = l
	v = w
v:
	if v == 0 {
		T = S
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	m.T0[bZ].(func(*base.Module, int32))(m, v)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	T = S
i:
	m.G0 = b + 96
	return T
w:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	g = Fn26792(m, aY, 8675970, 0, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	U = b + 92
	if l1 != 0 {
		goto x
	}
y:
	A = 0
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+52))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn24303(m, a5, A, a6, c, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a8 {
		e = l
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ba = Fn26794(m, a9, 8869570, b+16, b+52)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bc <= 0 {
		goto z
	}
A:
	d = l0 + 44
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch bg {
	case 0:
		C = 9355702
		goto c
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
t:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+52))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	c = Fn24292(m, w, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aX != 0 {
		goto w
	}
	goto u
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a0 {
		A = x
		goto j
	}
	if g != 0 {
		goto D
	}
	Y = 1
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	goto y
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if V&-268435456 == 268435456 {
		goto F
	}
	z = 0
	X = x
G:
	if U != 0 {
		goto H
	}
I:
	if z != 0 {
		A = z
		goto j
	}
	Y = 17
	goto E
F:
	W = V & 268435455
	if W != 0 {
		goto J
	}
	y = 24325656
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	z = y + 4
	X = a3
	goto G
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+20)+4))
	y = a2 + W<<2
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(U))) = X
	goto I
b:
	if g != 0 {
		goto L
	}
k:
	S = e
	v = f
	goto v
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn26639(m, c+24, 1, b+88, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf
	goto A
l:
	E = l0 + 8
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	switch bi {
	case 0:
		G = 9355702
		goto d
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = C
	goto l
B:
	C = l0 + 63
	goto c
C:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if aa != 0 {
		C = aa
		goto c
	}
	ab = 9355702
	ac = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if ac != 0 {
		goto O
	}
	B = ab
P:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bh == 64 {
		goto Q
	}
	ad = B
R:
	D = ad
	goto l
O:
	B = ac
	goto P
Q:
	ad = ab
	goto R
m:
	H = 0
	n = Fn25527(m, b+52, D, H, H, H)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	I = 0
	o = Fn25527(m, b+16, aj, I, I, I)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ak = 9355702
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	switch bm {
	case 0:
		J = ak
		goto e
	case 1:
		goto S
	case 2:
		goto T
	default:
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = G
	goto m
M:
	G = l0 + 27
	goto d
N:
	ae = *(*int32)(unsafe.Add(a, uint32(E)+28))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if af != 0 {
		G = af
		goto d
	}
	ag = 9355702
	ah = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if ah != 0 {
		goto V
	}
	F = ag
W:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bj == 64 {
		goto X
	}
	ai = F
Y:
	aj = ai
	goto m
V:
	F = ah
	goto W
X:
	ai = ag
	goto Y
Z:
	br = Fn25523(m, o)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn25523(m, n)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bq == 0 {
		goto n
	}
	h = Fn26784(m, 8710446, D, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	L = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L < bw {
		goto aa
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	p = l0 + 96
	i = Fn26786(m, h, 8472266, ap, b+52)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	N = b + 52
	if N != 0 {
		goto ab
	}
ac:
	j = 0
o:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < bB {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 15 < as {
		goto p
	}
	k = as + 1
	if k <= 0 {
		goto f
	}
	if k&1 != 0 {
		goto ad
	}
	au = j
	av = p
	aw = k
ae:
	if k == 1 {
		goto f
	}
	r = au
	s = av
	ax = aw + 2
af:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if uint32(t) <= 127 {
		goto ag
	}
ah:
	ay = 0
ai:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ay)
	u = int32(*(*uint16)(unsafe.Add(a, uint32(r+2))))
	if uint32(u) <= 127 {
		goto aj
	}
ak:
	az = 0
al:
	*(*uint8)(unsafe.Add(a, uint32(s+1))) = uint8(az)
	O = 2
	aA = ax - O
	if O < aA {
		r = r + 4
		s = s + O
		ax = aA
		goto af
	}
f:
	if i != 0 {
		goto am
	}
an:
	if h == 0 {
		goto n
	}
	Fn26767(m, h)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
n:
	aB = c + 88
	Fn25530(m, aB, d)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aC = l0 + 80
	bJ = Fn27948(m, aC, l0+96)
	a = m.M
	if bJ == 0 {
		goto ao
	}
	aN = aC
ap:
	Fn24936(m, aB, 8661969, aN, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
aq:
	aO = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aO < bQ {
		e = aO
		f = c
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if bR != 0 {
		goto ar
	}
as:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aP = Fn25405(m, 56)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if aP == 0 {
		goto at
	}
	R = Fn24308(m, aP, E, c)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bV + 1
	e = R
	f = 0
	goto b
g:
	bq = Fn27948(m, J, K)
	a = m.M
	goto Z
au:
	K = n + 19
	goto g
e:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	switch bo {
	case 0:
		K = ak
		goto g
	case 1:
		goto au
	case 2:
		goto av
	default:
		goto U
	}
S:
	J = o + 19
	goto e
T:
	bn = *(*int32)(unsafe.Add(a, uint32(o)+28))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if al != 0 {
		goto aw
	}
	am = 9355702
ax:
	J = am
	goto e
aw:
	am = al
	goto ax
av:
	bp = *(*int32)(unsafe.Add(a, uint32(n)+28))
	an = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if an != 0 {
		goto ay
	}
	ao = 9355702
az:
	K = ao
	goto g
ay:
	ao = an
	goto az
aa:
	if h == 0 {
		e = L
		f = c
		goto b
	}
	Fn26767(m, h)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	e = L
	f = c
	goto b
ab:
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 0 < by {
		j = 0
		goto o
	}
	if i != 0 {
		goto aA
	}
	ar = 1
aB:
	*(*int32)(unsafe.Add(a, uint32(N))) = ar
	goto ac
aA:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aq = Fn26820(m, bz+20, bA, b+16)
	a = m.M
	if aq != 0 {
		j = aq
		goto o
	}
	ar = 17
	goto aB
p:
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(bF)
	b1 = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(p))) = b1
	goto f
ad:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(q) <= 127 {
		goto aC
	}
aD:
	at = 0
aE:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(at)
	au = j + 2
	av = l0 + 97
	aw = k - 1
	goto ae
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&8188)+uint32(_consts[136])))
	if int32(uint32(bC)>>(uint(q)%32))&1 != 0 {
		at = q
		goto aE
	}
	goto aD
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>3)&8188)+uint32(_consts[136])))
	if int32(uint32(bD)>>(uint(t)%32))&1 != 0 {
		ay = t
		goto ai
	}
	goto ah
aj:
	bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>3)&8188)+uint32(_consts[136])))
	if int32(uint32(bE)>>(uint(u)%32))&1 != 0 {
		az = u
		goto al
	}
	goto ak
am:
	Fn26767(m, i)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto an
ao:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch bK {
	case 0:
		aF = 9355702
		goto q
	case 1:
		goto aF
	case 2:
		goto aG
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch bM {
	case 0:
		Q = 9355702
		goto h
	case 1:
		goto aH
	case 2:
		goto aI
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aG = aF
	goto r
aF:
	aF = l0 + 63
	goto q
aG:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if aD != 0 {
		goto aJ
	}
	aE = 9355702
aK:
	aG = aE
	goto r
aJ:
	aE = aD
	goto aK
s:
	bO = Fn27948(m, aG, aM)
	a = m.M
	if bO == 0 {
		goto aq
	}
	aN = 0
	goto ap
h:
	aM = Q
	goto s
aH:
	Q = l0 + 63
	goto h
aI:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if aI != 0 {
		Q = aI
		goto h
	}
	aJ = 9355702
	aK = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aK != 0 {
		goto aL
	}
	P = aJ
aM:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bN == 64 {
		goto aN
	}
	aL = P
aO:
	aM = aL
	goto s
aL:
	P = aK
	goto aM
aN:
	aL = aJ
	goto aO
ar:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -127
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	e = 0
	f = c
	goto b
L:
	Fn26767(m, g)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn25219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aB, d, aC, r, aD, aE, aF, aG, aH, b, aI, N, aJ, s, aK, O int32
	var i, j, P, aL, t, k, u, Q, R, S, e, aM, T, aN, v, w int32
	var U, V, x, W, y, X, Y, Z, aa, ab, f, z, aO, ac, l, n int32
	var ad, aP, A, o, B, ae, af, ag, g, aQ, ah, aR, C, D, ai, aj int32
	var E, ak, F, al, am, an, ao, ap, h, aq, ar, c, aS, G, aT, aU int32
	var aV, aW, H, aX, aY, aZ, a0, I, as, at, a1, a2, au, a3, a4, a5 int32
	var a6, a7, av, aw, a8, a9, ba, bb, J, bc, bd, be, bf, bg, bh, bi int32
	var bj, K, bk, bl, bm, bn, bo, p, bp, q, bq, br, ax, bs, ay, bt int32
	var az, aA, L, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	_, _, _, _, _ = aE, aY, bd, bl, bv
	aB = m.G0
	d = aB - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = Fn25405(m, 64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if r != 0 {
		goto h
	}
i:
	Fn26378(m, aC, r, l5, d+12)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if l6 != 0 {
		goto j
	}
	bo = m.G0
	p = bo - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	q = Fn26376(m, bp, l2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = Fn26376(m, br, l3)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if ax == 0 {
		goto c
	}
	ay = Fn27013(m, l0+116, l4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if ay < 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	aA = ax & base.I32_rotl(int32(-2), ay)
	if aA != 0 {
		goto k
	}
	Fn26385(m, az, l3)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	if bA != 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn26385(m, bB, l2)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
c:
	m.G0 = p + 16
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Fn26385(m, bD, l1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	return
a:
	return
h:
	aE = Fn26640(m, r, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto i
j:
	aH = m.G0
	b = aH - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	N = Fn26376(m, aI, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if N == 0 {
		goto l
	}
	I = N
m:
	as = l0 + 116
	at = Fn27013(m, as, l4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if at < 0 {
		goto n
	}
	aw = at
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	a9 = Fn26376(m, a8, l3)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	J = Fn25405(m, 64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if J != 0 {
		goto p
	}
q:
	Fn26382(m, bb, J, int32(int64(a9)|int64(int32(1)<<(uint(aw)%32))), b+12)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bh = Fn26388(m, bg, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	K = Fn25405(m, 64)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if K != 0 {
		goto r
	}
s:
	Fn26382(m, bj, K, 1, d+12)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto f
l:
	s = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if O < s {
		goto t
	}
	i = O >> 5
u:
	j = 3
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if P&1 != 0 {
		f = 255
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	t = base.I32_extend16_s(P)
	if t < 0 {
		goto v
	}
	k = t >> 5
w:
	if s < k {
		goto x
	}
	u = k
y:
	Q = k - u
	if i < Q {
		goto z
	}
	R = Q
A:
	S = 0
	if S <= i {
		goto B
	}
	e = S
C:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	T = 23944804
	aN = base.B2i32(e < j)
	v = base.B2i32(j < e) - aN
	if e < j {
		goto D
	}
	w = j
E:
	if w <= 0 {
		f = v
		goto d
	}
	if t&2 != 0 {
		goto F
	}
	U = aM
G:
	V = u<<1 + U
	if V == T {
		f = v
		goto d
	}
	x = V
	W = w + 1
	y = T
H:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if X == Y {
		goto I
	}
	f = int32(uint32(X-Y)>>15) | 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23944804
	if base.I32_extend8_s(f) != 0 {
		goto J
	}
	ar = 125
K:
	c = Fn25405(m, 56)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	G = c + 4
	Fn26370(m, G, ar, b+12)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < aU {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 15796
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < aV {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	H = Fn25405(m, 64)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if H != 0 {
		goto L
	}
M:
	Fn26378(m, aW, H, c, b+12)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	I = c
	goto m
t:
	i = aK
	goto u
v:
	k = aL
	goto w
x:
	u = s
	goto y
z:
	R = i
	goto A
B:
	e = R
	goto C
D:
	w = e
	goto E
F:
	U = l2 + 6
	goto G
I:
	Z = 2
	aa = 1
	ab = W - aa
	if aa < ab {
		x = x + Z
		W = ab
		y = y + Z
		goto H
	}
	f = v
	goto d
J:
	z = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if ac < z {
		goto N
	}
	l = ac >> 5
O:
	n = 3
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if ad&1 != 0 {
		h = 255
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = base.I32_extend16_s(ad)
	if A < 0 {
		goto P
	}
	o = A >> 5
Q:
	if z < o {
		goto R
	}
	B = o
S:
	ae = o - B
	if l < ae {
		goto T
	}
	af = ae
U:
	ag = 0
	if ag <= l {
		goto V
	}
	g = ag
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ah = 23944812
	aR = base.B2i32(g < n)
	C = base.B2i32(n < g) - aR
	if g < n {
		goto X
	}
	D = n
Y:
	if D <= 0 {
		h = C
		goto e
	}
	if A&2 != 0 {
		goto Z
	}
	ai = aQ
aa:
	aj = B<<1 + ai
	if aj == ah {
		h = C
		goto e
	}
	E = aj
	ak = D + 1
	F = ah
ab:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if al == am {
		goto ac
	}
	h = int32(uint32(al-am)>>15) | 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23944812
	if base.I32_extend8_s(h) != 0 {
		goto ad
	}
	aq = 23
ae:
	ar = aq
	goto K
N:
	l = aO
	goto O
P:
	o = aP
	goto Q
R:
	B = z
	goto S
T:
	af = l
	goto U
V:
	g = af
	goto W
X:
	D = g
	goto Y
Z:
	ai = l2 + 6
	goto aa
ac:
	an = 2
	ao = 1
	ap = ak - ao
	if ao < ap {
		E = E + an
		ak = ap
		F = F + an
		goto ab
	}
	h = C
	goto e
ad:
	aq = 3
	goto ae
L:
	aY = Fn26640(m, H, l2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto M
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if 30 < a2 {
		goto b
	}
	au = Fn25405(m, 64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	a4 = Fn26640(m, au, l4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn27005(m, as, a4, b+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < a7 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if av <= 0 {
		goto b
	}
	aw = av - 1
	goto o
p:
	bd = Fn26640(m, J, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto q
r:
	bl = Fn26640(m, K, l1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto s
k:
	L = Fn25405(m, 64)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if L != 0 {
		goto af
	}
g:
	Fn26382(m, az, L, aA, p+12)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
af:
	bv = Fn26640(m, L, l3)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn25253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, aj, c, ak, H, I, al, am, an, ao, ap, d, J, aq, ar, as int32
	var b, at, au, K, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, L, aP, g, aQ, N, v, q, aR int32
	var w, x, aS, y, O, h, P, Q, R, j, e, aT, S, aU, aV, aW int32
	var r, aX, z, aY, A, B, aZ, C, T, i, U, V, W, k, f, a0 int32
	var X, a1, a2, a3, s, a4, t, a5, a6, a7, a8, Y, a9, ba, bb, bc int32
	var Z, bd, n, be, aa, ab, ac, bf, bg, ad, ae, bh, af, bi, bj, bk int32
	var ag, o, D, bl, bm, ah, ai, bn, bo, E, bp, F, bq, br, bs, u int32
	var G, bt, bu, bv, p, bw, bx, by int32
	_, _, _ = aw, aL, br
	l = 0
	aj = m.G0
	c = aj - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l
	Fn26494(m, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = 0
	al = *(*int32)(unsafe.Add(a, _consts[145]))
	Fn27779(m, al)
	a = m.M
	if I == 0 {
		goto l
	}
	d = I
m:
	if H == 0 {
		goto n
	}
	b = H
o:
	if d == 0 {
		u = b
		G = d
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 < at {
		u = b
		G = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	au = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 24307284
	K = Fn12103(m, l1, 24307416, 24307452, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if K != 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	m.T0[aD].(func(*base.Module, int32, int32, int32, int32))(m, l1, 0, aA, c+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
q:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	m.T0[aG].(func(*base.Module, int32, int32))(m, d, c+12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	aL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, d, aI)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	L = m.T0[aO].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if L == -1 {
		goto h
	}
	g = L
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aQ <= g {
		goto h
	}
	if g == 0 {
		goto d
	}
	N = 1
	v = c + 12
	q = g - N
	aR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if w < 0 {
		goto s
	}
	x = w >> 5
t:
	if uint32(x) <= uint32(q) {
		j = 65535
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if w&2 != 0 {
		goto u
	}
	y = aS
v:
	O = y + q<<1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if h&63488 != 55296 {
		j = h
		goto b
	}
	if h&1024 == 0 {
		goto w
	}
	if q <= 0 {
		j = h
		goto b
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(O-2))))
	if R&64512 != 55296 {
		j = h
		goto b
	}
	j = h + R<<10 - 56613888
b:
	e = j
x:
	if uint32(e) <= 55295 {
		goto y
	}
	if uint32(e) <= 65535 {
		goto z
	}
	if 1114111 < uint32(e) {
		r = 4756
		goto e
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[146]))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+aV<<1)+uint32(_consts[147]))))
	r = e&31 + aW<<2
e:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[147]))))
	if N<<(uint(aX&31)%32)&510 == 0 {
		goto d
	}
	z = c + 12
	aY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	if A < 0 {
		goto A
	}
	B = A >> 5
B:
	if uint32(B) <= uint32(g) {
		k = 65535
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if A&2 != 0 {
		goto C
	}
	C = aZ
D:
	T = C + g<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if i&63488 != 55296 {
		k = i
		goto c
	}
	if i&1024 == 0 {
		goto E
	}
	if g <= 0 {
		k = i
		goto c
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(T-2))))
	if W&64512 != 55296 {
		k = i
		goto c
	}
	k = i + W<<10 - 56613888
c:
	f = k
F:
	if uint32(f) <= 55295 {
		goto G
	}
	if uint32(f) <= 65535 {
		goto H
	}
	if 1114111 < uint32(f) {
		s = 4756
		goto f
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>10)&4194302)+uint32(_consts[146]))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&126+a2<<1)+uint32(_consts[147]))))
	s = f&31 + a3<<2
f:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[147]))))
	if int32(1)<<(uint(a4&31)%32)&510 == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if -1 <= t {
		goto I
	}
J:
	a6 = Fn27028(m, b, t+1, c+76)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = a8
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(a9+Y<<2))) = g
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba + 1
d:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+52))
	Z = m.T0[bc].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if Z != -1 {
		g = Z
		goto r
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		o = l
		D = l
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(l0)+88)))
	if aa < 0 {
		goto L
	}
	ab = aa >> 5
M:
	ac = ab * n
	if n <= 0 {
		o = ac
		D = l
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+n<<2-4)))
	ad = n
N:
	ae = ad - 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = *(*int32)(unsafe.Add(a, uint32(bh+ae<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	m.T0[bj].(func(*base.Module, int32, int32, int32, int32))(m, l1, af, af, l0+84)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < ag {
		ad = ag
		goto N
	}
	o = ac
	D = bg
i:
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bl + o
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ah = bm + o
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ah
	if l3 != 0 {
		goto O
	}
	ai = ah
P:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ai
	Fn26494(m, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bo == 0 {
		goto Q
	}
	E = d
R:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bp == 0 {
		goto S
	}
	F = b
T:
	bq = *(*int32)(unsafe.Add(a, _consts[145]))
	Fn27779(m, bq)
	a = m.M
	br = Fn26647(m, c+12)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if F == 0 {
		p = E
		goto j
	}
	u = F
	G = E
g:
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	m.T0[bu].(func(*base.Module, int32))(m, u)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	p = G
j:
	if p != 0 {
		goto U
	}
k:
	m.G0 = c + 80
	return
a:
	return
l:
	am = Fn25542(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn25334(m, am, c+76)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = ao
	goto m
n:
	J = Fn25405(m, 20)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if J == 0 {
		p = d
		goto j
	}
	ar = Fn27020(m, J, c+76)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	b = ar
	goto o
p:
	aw = Fn26653(m, c+12, K)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto q
s:
	x = aR
	goto t
u:
	y = c + 18
	goto v
w:
	P = q + 1
	if P == x {
		j = h
		goto b
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(y+P<<1))))
	if Q&64512 != 56320 {
		j = h
		goto b
	}
	e = h<<10 + Q - 56613888
	goto x
y:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[147]))))
	r = e&31 + aT<<2
	goto e
z:
	if uint32(e) < 56320 {
		goto V
	}
	S = 0
W:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+S)+uint32(_consts[147]))))
	r = e&31 + aU<<2
	goto e
V:
	S = 640
	goto W
A:
	B = aY
	goto B
C:
	C = c + 18
	goto D
E:
	U = g + 1
	if U == B {
		k = i
		goto c
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(C+U<<1))))
	if V&64512 != 56320 {
		k = i
		goto c
	}
	f = i<<10 + V - 56613888
	goto F
G:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454)+uint32(_consts[147]))))
	s = f&31 + a0<<2
	goto f
H:
	if uint32(f) < 56320 {
		goto X
	}
	X = 0
Y:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454+X)+uint32(_consts[147]))))
	s = f&31 + a1<<2
	goto f
X:
	X = 640
	goto Y
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t < a5 {
		Y = t
		goto K
	}
	goto J
L:
	ab = be
	goto M
O:
	ai = o + D
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = d
	E = 0
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
	F = 0
	goto T
U:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	m.T0[bx].(func(*base.Module, int32))(m, p)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn25271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, h, i, j, x, b, Z, aa, y, d, e, z, A, B, ab, ac int32
	var ad, ae, af, f, ag, ah, C, ai, D, k, l, E, aj, ak, al, am int32
	var n, F, an, g, G, ao, H, I, ap, aq, J, ar, as, at, o, K int32
	var au, L, N, av, aw, p, q, c, ax, ay, az, O, aA, P, aB, Q int32
	var R, aC, aD, aE, aF, aG, S, aH, aI, aJ, aK, aL, r, aM, T, U int32
	var aN, aO, V, s, aP, aQ, aR, aS, W, t, u, v, X, w, aT, aU int32
	var aV, aW int32
	_, _, _, _, _, _ = ah, ap, av, aC, aN, aV
	Y = m.G0
	h = Y + -64
	m.G0 = h
	i = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = l0 + 76
	b = Fn26640(m, h, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if j < i {
		goto g
	}
	X = j
	w = i
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = X
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = w
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aU + (w - aT)
	aV = Fn26647(m, b)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		m.G0 = h - -64
		return
	}
a:
	return
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+80)))
	if y < 0 {
		goto i
	}
	d = y >> 5
j:
	e = j
	z = 0
	A = i
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+212)))
	if ab == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(B)+40))
	f = m.T0[af].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = base.B2i32(uint32(f) < 65536)
	if uint32(f) < 65536 {
		p = 1
		q = f
		goto c
	}
	C = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+212)))
	if ai != 0 {
		goto m
	}
	D = C
n:
	if uint32(f) < 65536 {
		goto o
	}
	k = D
p:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if l == 0 {
		p = k
		q = f
		goto c
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if E&1 != 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = base.I32_extend16_s(E)
	if n < 0 {
		goto r
	}
	F = n >> 5
s:
	if F == 0 {
		g = l
		goto d
	}
	an = n & 30
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(an)
	g = l
d:
	G = 0
	ao = *(*int32)(unsafe.Add(a, uint32(g)+84))
	H = int32(*(*int16)(unsafe.Add(a, uint32(g)+80)))
	if H < G {
		goto t
	}
	I = H >> 5
u:
	ap = Fn26686(m, b, g+76, G, I)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	ar = *(*int32)(unsafe.Add(a, uint32(J)+204))
	as = *(*int32)(unsafe.Add(a, uint32(J)+208))
	Fn26959(m, b, f, ar, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	K = 0
	au = *(*int32)(unsafe.Add(a, uint32(o)+148))
	L = int32(*(*int16)(unsafe.Add(a, uint32(o)+144)))
	if L < K {
		goto v
	}
	N = L >> 5
w:
	av = Fn26686(m, b, o+140, K, N)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	V = 1
	s = k
x:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	m.T0[aQ].(func(*base.Module, int32, int32, int32, int32))(m, l1, e, e+s, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if W < 0 {
		goto y
	}
	t = W >> 5
z:
	u = t + e
	v = A - s + t
	if u < v {
		e = u
		z = V
		A = v
		goto k
	}
	X = u
	w = v
	goto h
i:
	d = aa
	goto j
c:
	c = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if z&255 != 0 {
		goto A
	}
	if d != 0 {
		goto e
	}
	if c&1 == 0 {
		goto e
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aE&1 != 0 {
		goto B
	}
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	Fn26959(m, b, q, aJ, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	r = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	T = int32(*(*int16)(unsafe.Add(a, uint32(l0)+144)))
	if T < r {
		goto C
	}
	U = T >> 5
D:
	aN = Fn26686(m, b, l0+140, r, U)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	V = r
	s = p
	goto x
l:
	ac = *(*int32)(unsafe.Add(a, uint32(B)+36))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	p = 1
	q = ad
	goto c
m:
	D = 2
	goto n
o:
	k = C
	goto p
q:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aj&1 != 0 {
		goto E
	}
F:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	g = al
	goto d
E:
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ak)
	goto F
r:
	F = am
	goto s
t:
	I = ao
	goto u
v:
	N = au
	goto w
A:
	if c&1 != 0 {
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c < 0 {
		goto H
	}
	O = c >> 5
I:
	if O == 0 {
		goto f
	}
	aA = c & 30
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aA)
f:
	P = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+80)))
	if Q < P {
		goto J
	}
	R = Q >> 5
K:
	aC = Fn26686(m, b, x, P, R)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
G:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ax&1 != 0 {
		goto L
	}
M:
	goto f
L:
	ay = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ay)
	goto M
H:
	O = az
	goto I
J:
	R = aB
	goto K
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c < 0 {
		goto N
	}
	S = c >> 5
O:
	if uint32(S) <= uint32(d) {
		goto b
	}
	if base.B2i32(1023 < d) == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	aI = c | 65504
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aI)
	goto b
B:
	aF = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aF)
	goto b
N:
	S = aG
	goto O
P:
	aH = c&31 | d<<5
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aH)
	goto b
C:
	U = aM
	goto D
y:
	t = aS
	goto z
}
func Fn25358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, p, q, t, r, b, i, Q, g, R, S, T, u, v, w, U int32
	var x, l, n, d, e, y, z, A, c, V, B, C, f, W, X, Y int32
	var D, E, F, Z, j, k, s, G, H, o, I, h, J, aa, K, L int32
	var N, O int32
	if l2 != 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = P
	q = l1 + 1
e:
	t = p + 1
	if 5 <= p {
		goto f
	}
	y = t
	z = q
g:
	A = y + 1
	c = z
h:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if V == l3 {
		goto i
	}
	H = c + 2
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(o) < 162 {
		h = H
		goto c
	}
	if uint32(o) <= 215 {
		h = c + 3
		goto c
	}
	if uint32(o) <= 251 {
		h = c + 4
		goto c
	}
	I = 1
	h = H + int32(uint32(o)>>(uint(I)%32))&I + 3
c:
	J = A - 1
	if 2 < J {
		A = J
		c = h
		goto h
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aa == l3 {
		goto j
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	O = N
k:
	return O
d:
	p = l2
	q = l1
	goto e
f:
	r = t
	b = q
l:
	i = int32(uint32(r) >> 1)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l3 < Q {
		goto m
	}
	x = b + 2
	l = r - i
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(n) < 192 {
		d = l
		e = x
		goto a
	}
	if uint32(n) <= 239 {
		d = l
		e = b + 3
		goto a
	}
	if uint32(n) <= 253 {
		d = l
		e = b + 4
		goto a
	}
	d = l
	e = x + n&1 + 3
a:
	if 5 < d {
		r = d
		b = e
		goto l
	}
	y = d
	z = e
	goto g
m:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(g) < 192 {
		goto n
	}
	if uint32(g) <= 239 {
		goto o
	}
	if uint32(g) <= 253 {
		goto p
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if g == 254 {
		d = i
		e = b + 5 + (v<<8 | w<<16 | u)
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	d = i
	e = b + 6 + (U | (v<<16 | w<<24 | u<<8))
	goto a
n:
	d = i
	e = b + 2 + g
	goto a
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	d = i
	e = R | g<<8 + b - 49149
	goto a
p:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	d = i
	e = S | (g<<16 | T<<8) + b - 15728636
	goto a
i:
	B = 1
	C = c + B
	f = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if f&B != 0 {
		goto q
	}
	if uint32(f) <= 161 {
		goto r
	}
	if uint32(f) <= 215 {
		goto s
	}
	if uint32(f) <= 251 {
		goto t
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if f == 252 {
		goto u
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	j = Z | (E<<16 | F<<24 | D<<8)
	k = c + 6
b:
	s = j + k
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if uint32(G) < 32 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	return G&1 ^ 3
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	return 2
r:
	j = int32(uint32(f)>>1) - 16
	k = c + 2
	goto b
s:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	j = W + f<<7 - 20736
	k = c + 3
	goto b
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	j = X | (f<<15 + Y<<8) - 7077888
	k = c + 4
	goto b
u:
	j = E<<8 | F<<16 | D
	k = c + 5
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	return 1
j:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if uint32(L) < 32 {
		O = K
		goto k
	}
	return L&1 ^ 3
}
func Fn25606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var K, az, b, aA, aB, j, g, f, L, aC, u, N, O, P, aD, k int32
	var l, Q, v, w, n, R, S, o, d, c, aE, x, aF, T, U, y int32
	var z, V, W, aG, aH, aI, aJ, aK, A, X, aL, h, Y, Z, aM, aN int32
	var aa, ab, e, B, ac, C, ad, aO, p, aP, D, q, ae, af, E, ag int32
	var ah, ai, r, aQ, aj, aR, aS, aT, aU, aV, aW, aX, s, ak, al, aY int32
	var F, am, an, aZ, ao, a0, ap, i, aq, ar, G, as, a1, H, I, at int32
	var au, av, a2, aw, a3, ax, t, J, a4 int32
	var a5, ay float64
	_ = aR
	K = 0
	az = m.G0
	b = az - 144
	m.G0 = b
	aA = *(*int32)(unsafe.Add(a, uint32(l5)))
	if K < aA {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if j < 0 {
		goto i
	}
	g = j >> 5
j:
	if uint32(g) <= uint32(l1) {
		goto b
	}
	f = l1 + 1
	L = 32767
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j&2 != 0 {
		goto k
	}
	u = aC
l:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(u+l1<<1))))
	switch N - 43 {
	case 0:
		goto m
	default:
		k = f
		l = N
		Q = L
		v = K
	case 2:
		goto n
	}
o:
	if l&65535 == 8734 {
		goto p
	}
	if 9 < uint32((l-48)&65535) {
		goto b
	}
	w = k << 1
	n = k
	R = l
	S = 0
q:
	o = S*10 + R&65535 - 48
	if Q < o {
		goto b
	}
	if l2 == n {
		goto r
	}
	if uint32(g) <= uint32(n) {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j&2 != 0 {
		goto s
	}
	aa = aN
t:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa+w))))
	if uint32((ab-48)&65535) < 10 {
		w = w + 2
		n = n + 1
		R = ab
		S = o
		goto q
	}
b:
	e = l2 - l1
	if 127 < e {
		goto a
	}
	B = l0 + 8
	ac = 16
	C = b + ac
	ad = 128
	aO = m.G0
	p = aO - ac
	m.G0 = p
	if C == 0 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	if D < 0 {
		goto v
	}
	q = D >> 5
w:
	if l1 < q {
		goto x
	}
	ae = q
y:
	af = 0
	if af <= l1 {
		goto z
	}
	E = af
A:
	ag = q - E
	if e < ag {
		goto B
	}
	ah = ag
C:
	ai = 0
	if ai <= e {
		goto D
	}
	r = ai
E:
	if r <= ad {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	aR = Fn26907(m, C, ad, r, p+12)
	a = m.M
u:
	m.G0 = p + 16
	aS = Fn27955(m, b+16)
	a = m.M
	if aS < e {
		goto a
	}
	a5 = Fn27974(m, b+16, b+12)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aU != b+16+e {
		goto a
	}
	Fn25614(m, l0, a5, l1, e, l5)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
c:
	m.G0 = b + 144
	return
a:
	aX = m.G0
	s = aX - 16
	m.G0 = s
	if l4 != 0 {
		goto H
	}
I:
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(l5))) = 65799
	goto c
p:
	if l3 == 0 {
		goto a
	}
	if l2 != k {
		goto a
	}
	if v != 0 {
		goto J
	}
	ay = math.Float64frombits(uint64(0x7ff0000000000000))
K:
	Fn25614(m, l0, ay, l1, l2-l1, l5)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto c
i:
	g = aB
	goto j
f:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(u+f<<1))))
	k = l1 + 2
	l = aD
	Q = O
	v = P
	goto o
m:
	if l2 == f {
		goto a
	}
	if uint32(g) <= uint32(f) {
		goto b
	}
	O = L
	P = 0
	goto f
n:
	if l2 == f {
		goto a
	}
	if uint32(g) <= uint32(f) {
		goto b
	}
	O = 32768
	P = 1
	goto f
k:
	u = l0 + 14
	goto l
r:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aE <= d {
		goto L
	}
	A = d
	X = c
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = A + 1
	aL = *(*int32)(unsafe.Add(a, uint32(X)))
	h = aL + A<<4
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Y
	if v != 0 {
		goto N
	}
	Z = o
O:
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(Z)
	aM = l2 - l1
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = 12
	goto c
L:
	if d <= 0 {
		goto e
	}
	x = Fn25405(m, d<<5)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	if x == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d < U {
		goto P
	}
	y = U
Q:
	z = d << 1
	if y < z {
		goto R
	}
	V = z
S:
	W = V << 4
	if W != 0 {
		goto T
	}
U:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aG != 0 {
		goto V
	}
W:
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	A = aK
	X = aJ
	goto M
d:
	return
P:
	y = d
	goto Q
R:
	V = y
	goto S
T:
	base.MemoryCopy(m, x, T, W)
	goto U
V:
	Fn25407(m, T)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	goto W
N:
	Z = Y - o
	goto O
s:
	aa = l0 + 14
	goto t
v:
	q = aP
	goto w
x:
	ae = l1
	goto y
z:
	E = ae
	goto A
B:
	ah = e
	goto C
D:
	r = ah
	goto E
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if D&2 != 0 {
		goto X
	}
	aj = aQ
Y:
	Fn26399(m, E<<1+aj, C, r)
	a = m.M
	goto G
X:
	aj = l0 + 14
	goto Y
J:
	ay = math.Float64frombits(uint64(0xfff0000000000000))
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = l1
	if l1 < 16 {
		i = l1
		goto g
	}
	ak = 15
	al = l1 - ak
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if F < 0 {
		goto Z
	}
	am = F >> 5
aa:
	if uint32(am) <= uint32(al) {
		i = ak
		goto g
	}
	an = 14
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if F&2 != 0 {
		goto ab
	}
	ao = aZ
ac:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1+ao))))
	if a0&64512 == 56320 {
		goto ad
	}
	ap = 15
ae:
	i = ap
g:
	aq = 8
	ar = l0 + aq
	G = l4 + aq
	Fn26668(m, ar, l1-i, i, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	as = 0
	*(*uint16)(unsafe.Add(a, uint32(G+i<<1))) = uint16(as)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if H < as {
		goto af
	}
	I = H >> 5
ag:
	at = I - l1
	if at < 16 {
		t = at
		goto h
	}
	au = l1 + 14
	if uint32(I) <= uint32(au) {
		t = 15
		goto h
	}
	av = 14
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H&2 != 0 {
		goto ah
	}
	aw = a2
ai:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1+aw))))
	if a3&64512 == 55296 {
		goto aj
	}
	ax = 15
ak:
	t = ax
h:
	J = l4 + 40
	Fn26668(m, ar, l1, t, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = J
	a4 = 0
	*(*uint16)(unsafe.Add(a, uint32(J+t<<1))) = uint16(a4)
	goto I
Z:
	am = aY
	goto aa
ab:
	ao = l0 + an
	goto ac
ad:
	ap = an
	goto ae
af:
	I = a1
	goto ag
ah:
	aw = l0 + av
	goto ai
aj:
	ax = av
	goto ak
}
func Fn25634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, aa, b, c, h, d, ab, f, ac, ad, ae, af, ag, i, ah, y int32
	var ai, z, A, q, B, C, aj, r, D, E, ak, F, al, G, am, j int32
	var an, g, H, I, ao, J, ap, s, K, L, t, aq, ar, N, O, P int32
	var as, u, Q, v, at, k, au, av, aw, R, l, w, x, S, T, n int32
	var U, V, o, e, ax, ay, az, W, aA, X, Y, aB, aC, aD, aE, aF int32
	var Z int32
	_ = aB
	p = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	c = b + 16
	h = b + 12
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if l1 < ab {
		o = p
		goto b
	}
	if l1&-1024 != 55296 {
		goto g
	}
	g = 1
h:
	H = g & 65535
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if uint32(H) < uint32(I) {
		o = p
		goto b
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+30)))
	if uint32(ao) <= uint32(H) {
		o = p
		goto b
	}
	J = g & 65535
	if I != J {
		goto i
	}
j:
	s = l1 - 44032
	K = 28
	L = base.I32_div_s(s, K)
	t = s - L*K
	if t == 0 {
		goto k
	}
	N = l1 - t
	O = t
	P = 4519
l:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	as = P + O
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(as)
	e = c
a:
	if e != 0 {
		goto m
	}
	Z = 0
n:
	m.G0 = b + 80
	return Z
b:
	e = o
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(l1) <= 65535 {
		goto o
	}
	if uint32(l1) <= 1114111 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = am - 1
c:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(ac+j<<1))))
	g = an
	goto h
o:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad+int32(uint32(l1)>>5)&134217726))))
	j = ae + l1&63
	goto c
p:
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if af <= l1 {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	if ah != 0 {
		goto r
	}
	y = 2040
s:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(i+l1>>14<<1+y))))
	z = int32(*(*int16)(unsafe.Add(a, uint32(i+int32(uint32(l1)>>8)&62+ai<<1))))
	A = z & 65535
	q = int32(uint32(l1) >> 4)
	B = q & 31
	if 0 <= z {
		goto t
	}
	r = 1
	D = 2
	E = i + A&32767<<(uint(r)%32) + q&24<<(uint(r)%32) + int32(uint32(B)>>(uint(D)%32))&6
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	F = q & 7 << (uint(r) % 32)
	al = int32(*(*uint16)(unsafe.Add(a, uint32(E+F)+2)))
	G = ak<<(uint(F+D)%32)&196608 | al
u:
	j = G + l1&15
	goto c
q:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = ag - 2
	goto c
r:
	y = 128
	goto s
t:
	C = 1
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(i+B<<(uint(C)%32)+A<<(uint(C)%32)))))
	G = aj
	goto u
v:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	v = g & 65535
	if uint32(v) < uint32(Q) {
		goto d
	}
	if uint32(u&65535) <= uint32(v) {
		goto d
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	k = l1 + int32(uint32(g&65528)>>3) - at
	if uint32(k) <= 65535 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	au = int32(uint32(k)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(au)
	av = k&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(av)
	e = c
	goto a
i:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if J != ap|1 {
		goto v
	}
	goto j
k:
	aq = base.I32_rem_s(L, int32(21))
	ar = base.I32_div_s(s, int32(588))
	N = ar + 4352
	O = aq
	P = 4449
	goto l
d:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(u&65535) <= uint32(v) {
		goto x
	}
	R = g
y:
	l = aw + R&65534
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	x = w & 31
	if w&64 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	o = l + 2
	goto b
w:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = c
	goto a
x:
	R = g + Q - u
	goto y
z:
	S = 31
	T = l + w<<24>>(uint(S)%32)<<1 - 2
	n = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if uint32(n) <= uint32(S) {
		goto A
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	U = x - 2
	if U <= 0 {
		goto e
	}
	V = U << 1
	if V == 0 {
		goto e
	}
	base.MemoryCopy(m, b+18, l+6, V)
e:
	*(*int32)(unsafe.Add(a, uint32(h))) = x - 1
	e = c
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	e = T - n<<1
	goto a
m:
	if b+16 == e {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn26639(m, l2, 0, b+8, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
C:
	Z = 1
	goto n
B:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if ay&1 != 0 {
		goto D
	}
E:
	W = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	X = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if X < W {
		goto F
	}
	Y = X >> 5
G:
	aB = Fn26644(m, l2, W, Y, b+16, 0, ax)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto f
	}
	goto C
D:
	az = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(az)
	goto E
F:
	Y = aA
	goto G
f:
	return 0
}
func Fn26229(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, n, q, r, i, ac, G, ad, H, I, ae, J, K, w, o, b int32
	var f, c, d, j, L, N, O, x, y, z, P, Q, A, B, C, R int32
	var S, D, E, F, s, t, u, T, U, V, e, h, g, af, W, X int32
	var Y, ag, ah, k, l, p, ai, Z, aa, ab int32
	v = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = n + 37
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = int32(*(*int8)(unsafe.Add(a, uint32(n)+36)))
	if H <= v {
		goto e
	}
	if uint32(r) <= uint32(G) {
		goto e
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(I)
	ae = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = I
	J = ae - 1
	K = 1
i:
	w = K
	o = J
	b = ad
	f = H
	c = G
	d = ac
	j = v
f:
	if w == 0 {
		goto j
	}
	if 3 < uint32(f) {
		e = o
		h = b
		g = f
		goto a
	}
	if uint32(i) <= uint32(b) {
		s = o
		t = b
		u = f
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(N)
	O = 1
	x = b + O
	y = N | o<<8
	z = f + O
	if z == 4 {
		goto k
	}
	if uint32(i) <= uint32(x) {
		goto l
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(z+q))) = uint8(P)
	Q = 2
	A = b + Q
	B = P | y<<8
	C = f + Q
	if C == 4 {
		goto m
	}
	if uint32(i) <= uint32(A) {
		goto n
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(C+q))) = uint8(R)
	S = 3
	D = b + S
	E = R | B<<8
	F = f + S
	if F == 4 {
		goto o
	}
	if uint32(D) < uint32(i) {
		goto p
	}
	s = E
	t = D
	u = F
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+44)) = s + 1
	*(*uint8)(unsafe.Add(a, uint32(T)+36)) = uint8(u)
	k = t
	l = c
	p = d
b:
	if uint32(i) <= uint32(k) {
		goto d
	}
	if uint32(l) < uint32(r) {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ai {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	return
e:
	J = v
	K = 0
	goto i
g:
	w = 0
	o = e
	b = h
	f = g
	c = Z
	d = aa
	j = ab
	goto f
j:
	if uint32(i) <= uint32(b) {
		k = b
		l = c
		p = d
		goto b
	}
	L = 0
	if uint32(r) <= uint32(c) {
		k = b
		l = c
		p = d
		goto b
	}
	w = 1
	o = L
	f = L
	goto f
a:
	if 1114111 < uint32(e) {
		goto h
	}
	if e&2095104 == 55296 {
		goto h
	}
	if uint32(e) <= 65535 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	af = int32(uint32(e)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(af)
	W = e&1023 | -9216
	X = c + 2
	if uint32(X) < uint32(r) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(Y)+116)) = uint16(W)
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+65)) = uint8(ag)
	k = h
	l = X
	p = d + 4
	goto b
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(F+q))) = uint8(U)
	V = 4
	e = U | E<<8
	h = b + V
	g = V
	goto a
k:
	e = y
	h = x
	g = 4
	goto a
l:
	s = y
	t = x
	u = z
	goto c
m:
	e = B
	h = A
	g = 4
	goto a
n:
	s = B
	t = A
	u = C
	goto c
o:
	e = E
	h = D
	g = 4
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ah)+36)) = uint8(g)
	k = h
	l = c
	p = d
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	Z = c + 2
	aa = d + 4
	ab = g + j
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(W)
	Z = c + 4
	aa = d + 8
	ab = g + j
	goto g
}
func Fn26239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aJ, b1, dx, b2, N, gn, aK, O, R, dy, bb, bc, gp, ad, bd, gq int32
	var gr, dz, aL, gs, dA, b3, dB, gt, b4, b5, S, aM, be, bf, dC, dD int32
	var dE, gu, dF, dG, b6, aN, b, G, n, dH, dI, dJ, b7, b8, b9, dK int32
	var dL, ca, cb, cc, dM, dN, cd, ce, cf, bg, bh, bi, dO, dP, dQ, w int32
	var T, ae, gv, dR, dS, dT, gw, gx, af, ag, gy, dU, cg, bj, ch, ci int32
	var dV, dW, cj, ck, aO, dX, gz, dY, aP, bk, bl, ah, dZ, gA, d0, d1 int32
	var gB, d2, d3, cl, aQ, c, j, o, d4, d5, d6, cm, cn, d7, bm, d8 int32
	var d9, co, cp, ea, bn, eb, cq, cr, cs, ct, ai, bo, bp, bq, ec, ed int32
	var aR, x, U, aS, gC, ee, ef, eg, gD, gE, aj, ak, gF, eh, gG, cu int32
	var aT, br, bs, al, gH, ei, gI, ej, ek, gJ, el, em, cv, aU, d, k int32
	var p, y, am, en, eo, ep, cw, cx, eq, bt, er, es, cy, cz, et, bu int32
	var eu, cA, cB, cC, cD, an, bv, bw, bx, ev, ew, V, z, W, aV, gK int32
	var ex, ey, ez, gL, gM, ao, ap, aW, gN, eA, eB, eC, gO, eD, gP, cE int32
	var cF, eE, cG, eF, cH, aX, eG, gQ, eH, aY, by, bz, aq, eI, gR, eJ int32
	var eK, gS, eL, eM, cI, aZ, e, H, q, eN, eO, eP, cJ, cK, cL, eQ int32
	var eR, cM, cN, cO, eS, eT, cP, cQ, cR, bA, bB, bC, eU, eV, eW, A int32
	var X, ar, gT, eX, eY, eZ, gU, gV, as, at, gW, e0, gX, cS, a0, bD int32
	var bE, au, gY, e1, gZ, e2, e3, g0, e4, e5, cT, a1, f, I, r, B int32
	var av, e6, e7, e8, cU, cV, cW, e9, fa, cX, cY, cZ, fb, fc, c0, c1 int32
	var c2, bF, bG, bH, fd, fe, ff, C, Y, P, g1, fg, fh, fi, g2, g3 int32
	var aw, ax, a2, g4, fj, fk, fl, g5, fm, s, J, Q, fn, bI, g6, fo int32
	var g7, fp, a3, bJ, bK, ay, fq, g8, fr, fs, g9, ft, fu, c3, a4, g int32
	var K, t, fv, fw, fx, c4, c5, c6, fy, fz, c7, c8, c9, fA, fB, da int32
	var db, dc, bL, bM, bN, fC, fD, fE, D, Z, az, ha, fF, fG, fH, hb int32
	var hc, aA, aB, hd, fI, fJ, a5, bO, bP, aC, fK, he, fL, fM, hf, fN int32
	var fO, dd, a6, h, l, u, fP, fQ, fR, de, df, fS, bQ, fT, fU, dg int32
	var dh, fV, bR, fW, di, dj, dk, dl, aD, bS, bT, bU, fX, fY, a7, E int32
	var aa, a8, hg, fZ, f0, f1, hh, hi, aE, aF, hj, f2, dm, ab, f3, a9 int32
	var bV, bW, f4, f5, f6, hk, f7, f8, dn, ba, i, L, v, f9, ga, gb int32
	var do, dp, dq, gc, gd, dr, ds, dt, ge, gf, du, dv, dw, bX, bY, bZ int32
	var gg, gh, gi, F, ac, aG, hl, gj, gk, gl, hm, hn, aH, aI, ho, gm int32
	var b0 int32
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(b1)+48))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(N) <= uint32(b2) {
		ch = dx
		ci = b2
		goto K
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = dx
	O = b2
ay:
	R = 0
	if R < gn {
		s = aK
		J = O
		Q = R
		goto a
	}
	switch aK {
	case 0:
		goto az
	case 1, 2, 3, 5, 6, 7:
		ad = aK
		bd = O
		goto L
	default:
		cg = aK
		bj = O
	case 8:
		goto M
	case 9:
		goto aA
	}
aB:
	if uint32(bj) < uint32(N) {
		aK = cg
		O = bj
		goto ay
	}
	ch = cg
	ci = bj
K:
	s = ch
	J = ci
	Q = 0
a:
	if aJ == 0 {
		goto r
	}
	if Q == 0 {
		goto r
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(fn) <= uint32(aJ) {
		goto r
	}
	bI = aJ
aC:
	g6 = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = g6 + Q
	fo = bI + 4
	if uint32(fo) < uint32(fn) {
		bI = fo
		goto aC
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	if J != N {
		b0 = s
		goto s
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if g7 == 0 {
		b0 = s
		goto s
	}
	switch s {
	case 0:
		b0 = s
		goto s
	default:
	case 8:
		goto aD
	case 9:
		goto aE
	}
	dm = s&4 + 24290724
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dm
	ab = dm + s&3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab
	f3 = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bV = a9 + 37
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(a9)+36)))
	if f5 <= f3 {
		goto N
	}
	if uint32(bW) <= uint32(f4) {
		goto N
	}
	f6 = 0
	*(*uint8)(unsafe.Add(a, uint32(a9)+36)) = uint8(f6)
	hk = *(*int32)(unsafe.Add(a, uint32(a9)+44))
	*(*int32)(unsafe.Add(a, uint32(a9)+44)) = f6
	f7 = hk - 1
	f8 = 1
aF:
	dn = f8
	ba = f7
	i = dm
	L = f5
	v = f4
O:
	if dn == 0 {
		goto aG
	}
	if 3 < uint32(L) {
		F = ba
		ac = i
		aG = L
		goto b
	}
	if uint32(ab) <= uint32(i) {
		bX = ba
		bY = i
		bZ = L
		goto t
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(L+bV))) = uint8(ga)
	gb = 1
	do = i + gb
	dp = ga | ba<<8
	dq = L + gb
	if dq == 4 {
		goto aH
	}
	if uint32(ab) <= uint32(do) {
		goto aI
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*uint8)(unsafe.Add(a, uint32(dq+bV))) = uint8(gc)
	gd = 2
	dr = i + gd
	ds = gc | dp<<8
	dt = L + gd
	if dt == 4 {
		goto aJ
	}
	if uint32(ab) <= uint32(dr) {
		goto aK
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	*(*uint8)(unsafe.Add(a, uint32(dt+bV))) = uint8(ge)
	gf = 3
	du = i + gf
	dv = ge | ds<<8
	dw = L + gf
	if dw == 4 {
		goto aL
	}
	if uint32(du) < uint32(ab) {
		goto aM
	}
	bX = dv
	bY = du
	bZ = dw
t:
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(gg)+44)) = bX + 1
	*(*uint8)(unsafe.Add(a, uint32(gg)+36)) = uint8(bZ)
	aH = bY
	aI = v
j:
	if uint32(ab) <= uint32(aH) {
		goto u
	}
	if uint32(aI) < uint32(bW) {
		goto u
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ho {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
aN:
	b0 = 8
s:
	*(*int32)(unsafe.Add(a, uint32(b1)+48)) = b0
	return
P:
	cH = eF
	aX = eE
Q:
	if cH == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aX
	if aJ == 0 {
		goto aP
	}
	cS = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = a0 + 37
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(a0)+36)))
	if e2 <= cS {
		goto R
	}
	if uint32(bE) <= uint32(e1) {
		goto R
	}
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0)+36)) = uint8(e3)
	g0 = *(*int32)(unsafe.Add(a, uint32(a0)+44))
	*(*int32)(unsafe.Add(a, uint32(a0)+44)) = e3
	e4 = g0 - 1
	e5 = 1
aQ:
	cT = e5
	a1 = e4
	f = gZ
	I = e2
	r = e1
	B = gY
	av = cS
S:
	if cT == 0 {
		goto aR
	}
	if 3 < uint32(I) {
		C = a1
		Y = f
		P = I
		goto c
	}
	if uint32(au) <= uint32(f) {
		bF = a1
		bG = f
		bH = I
		goto v
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(I+bD))) = uint8(e7)
	e8 = 1
	cU = f + e8
	cV = e7 | a1<<8
	cW = I + e8
	if cW == 4 {
		goto aS
	}
	if uint32(au) <= uint32(cU) {
		goto aT
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(cW+bD))) = uint8(e9)
	fa = 2
	cX = f + fa
	cY = e9 | cV<<8
	cZ = I + fa
	if cZ == 4 {
		goto aU
	}
	if uint32(au) <= uint32(cX) {
		goto aV
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(cZ+bD))) = uint8(fb)
	fc = 3
	c0 = f + fc
	c1 = fb | cY<<8
	c2 = I + fc
	if c2 == 4 {
		goto aW
	}
	if uint32(c0) < uint32(au) {
		goto aX
	}
	bF = c1
	bG = c0
	bH = c2
v:
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(fd)+44)) = bF + 1
	*(*uint8)(unsafe.Add(a, uint32(fd)+36)) = uint8(bH)
	aw = bG
	ax = r
	a2 = B
k:
	if uint32(au) <= uint32(aw) {
		goto w
	}
	if uint32(ax) < uint32(bE) {
		goto w
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < g4 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fm = g5
aY:
	cH = 0
	aX = fm
	goto Q
x:
	eE = cE
	cG = cF
	eF = 0
	goto P
aZ:
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cE = aL
	cF = aL - gP
	goto x
T:
	ck = dV
	aO = dW
U:
	if ck == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aO
	if aJ == 0 {
		goto a1
	}
	cu = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	br = aT + 37
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ej = int32(*(*int8)(unsafe.Add(a, uint32(aT)+36)))
	if ej <= cu {
		goto V
	}
	if uint32(bs) <= uint32(ei) {
		goto V
	}
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(aT)+36)) = uint8(ek)
	gJ = *(*int32)(unsafe.Add(a, uint32(aT)+44))
	*(*int32)(unsafe.Add(a, uint32(aT)+44)) = ek
	el = gJ - 1
	em = 1
a2:
	cv = em
	aU = el
	d = gI
	k = ej
	p = ei
	y = gH
	am = cu
W:
	if cv == 0 {
		goto a3
	}
	if 3 < uint32(k) {
		goto a4
	}
	if uint32(al) <= uint32(d) {
		bv = aU
		bw = d
		bx = k
		goto y
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(k+br))) = uint8(eo)
	ep = 1
	cw = d + ep
	cx = int32(int64(eo<<(uint(k<<3)%32)) | int64(aU))
	eq = 4
	bt = k + ep
	if bt == eq {
		goto a5
	}
	if uint32(al) <= uint32(cw) {
		goto a6
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(bt+br))) = uint8(er)
	es = 2
	cy = d + es
	cz = int32(int64(er<<(uint(bt<<3)%32)) | int64(cx))
	et = 4
	bu = k + es
	if bu == et {
		goto a7
	}
	if uint32(al) <= uint32(cy) {
		goto a8
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bu+br))) = uint8(eu)
	cA = 3
	cB = d + cA
	cC = int32(int64(eu<<(uint(bu<<(uint(cA)%32))%32)) | int64(cz))
	cD = 4
	an = k + cA
	if an == cD {
		goto a9
	}
	if uint32(cB) < uint32(al) {
		goto ba
	}
	bv = cC
	bw = cB
	bx = an
y:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ev)+44)) = bv + 1
	*(*uint8)(unsafe.Add(a, uint32(ev)+36)) = uint8(bx)
	ao = bw
	ap = p
	aW = y
l:
	if uint32(al) <= uint32(ao) {
		goto z
	}
	if uint32(ap) < uint32(bs) {
		goto z
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gN {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ap
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eD = gO
bb:
	ck = 0
	aO = eD
	goto U
L:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[148]))))
	if gq == gr {
		goto bc
	}
	dA = ad & 3
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dB = bd - b3
	if dA == dB {
		goto bd
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(b4)
	b5 = ad&4 + 24290724
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b5
	S = b5 + (dA - dB)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = aM + 37
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dD = int32(*(*int8)(unsafe.Add(a, uint32(aM)+36)))
	if dD <= b4 {
		goto X
	}
	if uint32(bf) <= uint32(dC) {
		goto X
	}
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(aM)+36)) = uint8(dE)
	gu = *(*int32)(unsafe.Add(a, uint32(aM)+44))
	*(*int32)(unsafe.Add(a, uint32(aM)+44)) = dE
	dF = gu - 1
	dG = 1
be:
	b6 = dG
	aN = dF
	b = b5
	G = dD
	n = dC
Y:
	if b6 == 0 {
		goto bf
	}
	if 3 < uint32(G) {
		w = aN
		T = b
		ae = G
		goto d
	}
	if uint32(S) <= uint32(b) {
		bg = aN
		bh = b
		bi = G
		goto A
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(G+be))) = uint8(dI)
	dJ = 1
	b7 = b + dJ
	b8 = dI | aN<<8
	b9 = G + dJ
	if b9 == 4 {
		goto bg
	}
	if uint32(S) <= uint32(b7) {
		goto bh
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b9+be))) = uint8(dK)
	dL = 2
	ca = b + dL
	cb = dK | b8<<8
	cc = G + dL
	if cc == 4 {
		goto bi
	}
	if uint32(S) <= uint32(ca) {
		goto bj
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(cc+be))) = uint8(dM)
	dN = 3
	cd = b + dN
	ce = dM | cb<<8
	cf = G + dN
	if cf == 4 {
		goto bk
	}
	if uint32(cd) < uint32(S) {
		goto bl
	}
	bg = ce
	bh = cd
	bi = cf
A:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(dO)+44)) = bg + 1
	*(*uint8)(unsafe.Add(a, uint32(dO)+36)) = uint8(bi)
	af = bh
	ag = n
m:
	if uint32(S) <= uint32(af) {
		goto B
	}
	if uint32(ag) < uint32(bf) {
		goto B
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gy {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ag
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(gt)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	cE = b3
	cF = R
	goto x
Z:
	bc = O + 1
	if uint32(N) <= uint32(bc) {
		ch = bb
		ci = bc
		goto K
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gp {
		s = bb
		J = bc
		Q = R
		goto a
	}
	ad = bb
	bd = bc
	goto L
M:
	eE = O
	cG = R
	eF = 1
	goto P
aA:
	dV = 1
	dW = O
	cj = R
	goto T
az:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dy == 0 {
		bb = 1
		goto Z
	}
	if dy != 255 {
		goto M
	}
	bb = 5
	goto Z
bc:
	dz = 1
	aL = bd + dz
	switch ad - 3 {
	case 0:
		goto aZ
	default:
		cg = ad + dz
		bj = aL
		goto aB
	case 4:
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dV = 0
	dW = aL
	cj = aL - gs
	goto T
bd:
	cE = b3
	cF = R
	goto x
X:
	dF = b4
	dG = 0
	goto be
aa:
	b6 = 0
	aN = w
	b = T
	G = ae
	n = dU
	goto Y
bf:
	if uint32(S) <= uint32(b) {
		af = b
		ag = n
		goto m
	}
	dH = 0
	if uint32(bf) <= uint32(n) {
		af = b
		ag = n
		goto m
	}
	b6 = 1
	aN = dH
	G = dH
	goto Y
d:
	if 1114111 < uint32(w) {
		goto ab
	}
	if w&2095104 == 55296 {
		goto ab
	}
	if uint32(w) <= 65535 {
		goto bm
	}
	gv = int32(uint32(w)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(gv)
	dR = w&1023 | -9216
	dS = n + 2
	if uint32(dS) < uint32(bf) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(dT)+116)) = uint16(dR)
	gw = 1
	*(*uint8)(unsafe.Add(a, uint32(dT)+65)) = uint8(gw)
	af = T
	ag = dS
	goto m
bl:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(cf+be))) = uint8(dP)
	dQ = 4
	w = dP | ce<<8
	T = b + dQ
	ae = dQ
	goto d
bg:
	w = b8
	T = b7
	ae = 4
	goto d
bh:
	bg = b8
	bh = b7
	bi = b9
	goto A
bi:
	w = cb
	T = ca
	ae = 4
	goto d
bj:
	bg = cb
	bh = ca
	bi = cc
	goto A
bk:
	w = ce
	T = cd
	ae = 4
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(gx)+36)) = uint8(ae)
	af = T
	ag = n
	goto m
bm:
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(w)
	dU = n + 2
	goto aa
bn:
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(dR)
	dU = n + 4
	goto aa
bo:
	ck = 1
	goto U
a0:
	dX = 9
	if uint32(N) <= uint32(aO) {
		s = dX
		J = aO
		Q = cj
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gz <= 0 {
		goto bo
	}
	s = dX
	J = aO
	Q = cj
	goto a
a1:
	dY = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = aP + 37
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(aP)+36)))
	if d0 <= dY {
		goto ac
	}
	if uint32(bl) <= uint32(dZ) {
		goto ac
	}
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aP)+36)) = uint8(d1)
	gB = *(*int32)(unsafe.Add(a, uint32(aP)+44))
	*(*int32)(unsafe.Add(a, uint32(aP)+44)) = d1
	d2 = gB - 1
	d3 = 1
bp:
	cl = d3
	aQ = d2
	c = gA
	j = d0
	o = dZ
ad:
	if cl == 0 {
		goto bq
	}
	if 3 < uint32(j) {
		goto br
	}
	if uint32(ah) <= uint32(c) {
		bo = aQ
		bp = c
		bq = j
		goto C
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(j+bk))) = uint8(d5)
	d6 = 1
	cm = c + d6
	cn = int32(int64(d5<<(uint(j<<3)%32)) | int64(aQ))
	d7 = 4
	bm = j + d6
	if bm == d7 {
		goto bs
	}
	if uint32(ah) <= uint32(cm) {
		goto bt
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(bm+bk))) = uint8(d8)
	d9 = 2
	co = c + d9
	cp = int32(int64(d8<<(uint(bm<<3)%32)) | int64(cn))
	ea = 4
	bn = j + d9
	if bn == ea {
		goto bu
	}
	if uint32(ah) <= uint32(co) {
		goto bv
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bn+bk))) = uint8(eb)
	cq = 3
	cr = c + cq
	cs = int32(int64(eb<<(uint(bn<<(uint(cq)%32))%32)) | int64(cp))
	ct = 4
	ai = j + cq
	if ai == ct {
		goto bw
	}
	if uint32(cr) < uint32(ah) {
		goto bx
	}
	bo = cs
	bp = cr
	bq = ai
C:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ec)+44)) = bo + 1
	*(*uint8)(unsafe.Add(a, uint32(ec)+36)) = uint8(bq)
	aj = bp
	ak = o
n:
	if uint32(ah) <= uint32(aj) {
		goto D
	}
	if uint32(ak) < uint32(bl) {
		goto D
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gF {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eD = gG
	goto bb
ac:
	d2 = dY
	d3 = 0
	goto bp
ae:
	cl = 0
	aQ = x
	c = U
	j = aS
	o = eh
	goto ad
bq:
	if uint32(ah) <= uint32(c) {
		aj = c
		ak = o
		goto n
	}
	d4 = 0
	if uint32(bl) <= uint32(o) {
		aj = c
		ak = o
		goto n
	}
	cl = 1
	aQ = d4
	j = d4
	goto ad
e:
	if 1114111 < uint32(x) {
		goto af
	}
	if x&2095104 == 55296 {
		goto af
	}
	if uint32(x) <= 65535 {
		goto by
	}
	gC = int32(uint32(x)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(gC)
	ee = x&1023 | -9216
	ef = o + 2
	if uint32(ef) < uint32(bl) {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(eg)+116)) = uint16(ee)
	gD = 1
	*(*uint8)(unsafe.Add(a, uint32(eg)+65)) = uint8(gD)
	aj = U
	ak = ef
	goto n
br:
	aR = j
	x = aQ
	U = c
	aS = j
	goto e
bx:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*uint8)(unsafe.Add(a, uint32(ai+bk))) = uint8(ed)
	aR = ct
	x = int32(int64(ed<<(uint(ai<<3)%32)) | int64(cs))
	U = c + 4
	aS = ai
	goto e
bs:
	aR = d7
	x = cn
	U = cm
	aS = j
	goto e
bt:
	bo = cn
	bp = cm
	bq = bm
	goto C
bu:
	aR = ea
	x = cp
	U = co
	aS = j
	goto e
bv:
	bo = cp
	bp = co
	bq = bn
	goto C
bw:
	aR = ct
	x = cs
	U = cr
	aS = ai
	goto e
af:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(gE)+36)) = uint8(aR)
	aj = U
	ak = o
	goto n
by:
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(x)
	eh = o + 2
	goto ae
bz:
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(ee)
	eh = o + 4
	goto ae
V:
	el = cu
	em = 0
	goto a2
ag:
	cv = 0
	aU = z
	d = W
	k = aV
	p = eA
	y = eB
	am = eC
	goto W
a3:
	if uint32(al) <= uint32(d) {
		ao = d
		ap = p
		aW = y
		goto l
	}
	en = 0
	if uint32(bs) <= uint32(p) {
		ao = d
		ap = p
		aW = y
		goto l
	}
	cv = 1
	aU = en
	k = en
	goto W
f:
	if 1114111 < uint32(z) {
		goto ah
	}
	if z&2095104 == 55296 {
		goto ah
	}
	if uint32(z) <= 65535 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	gK = int32(uint32(z)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(gK)
	ex = z&1023 | -9216
	ey = p + 2
	if uint32(ey) < uint32(bs) {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(ez)+116)) = uint16(ex)
	gL = 1
	*(*uint8)(unsafe.Add(a, uint32(ez)+65)) = uint8(gL)
	ao = W
	ap = ey
	aW = y + 4
	goto l
a4:
	V = k
	z = aU
	W = d
	aV = k
	goto f
ba:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	*(*uint8)(unsafe.Add(a, uint32(an+br))) = uint8(ew)
	V = cD
	z = int32(int64(ew<<(uint(an<<3)%32)) | int64(cC))
	W = d + 4
	aV = an
	goto f
a5:
	V = eq
	z = cx
	W = cw
	aV = k
	goto f
a6:
	bv = cx
	bw = cw
	bx = bt
	goto y
a7:
	V = et
	z = cz
	W = cy
	aV = k
	goto f
a8:
	bv = cz
	bw = cy
	bx = bu
	goto y
a9:
	V = cD
	z = cC
	W = cB
	aV = an
	goto f
ah:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(gM)+36)) = uint8(V)
	ao = W
	ap = p
	aW = y
	goto l
bA:
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(z)
	eA = p + 2
	eB = y + 4
	eC = V + am
	goto ag
bB:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = am
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(ex)
	eA = p + 4
	eB = y + 8
	eC = V + am
	goto ag
aO:
	eG = 8
	if uint32(N) <= uint32(aX) {
		s = eG
		J = aX
		Q = cG
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gQ {
		s = eG
		J = aX
		Q = cG
		goto a
	}
	cH = 1
	goto Q
aP:
	eH = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = aY + 37
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(aY)+36)))
	if eJ <= eH {
		goto ai
	}
	if uint32(bz) <= uint32(eI) {
		goto ai
	}
	eK = 0
	*(*uint8)(unsafe.Add(a, uint32(aY)+36)) = uint8(eK)
	gS = *(*int32)(unsafe.Add(a, uint32(aY)+44))
	*(*int32)(unsafe.Add(a, uint32(aY)+44)) = eK
	eL = gS - 1
	eM = 1
bC:
	cI = eM
	aZ = eL
	e = gR
	H = eJ
	q = eI
aj:
	if cI == 0 {
		goto bD
	}
	if 3 < uint32(H) {
		A = aZ
		X = e
		ar = H
		goto g
	}
	if uint32(aq) <= uint32(e) {
		bA = aZ
		bB = e
		bC = H
		goto E
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(H+by))) = uint8(eO)
	eP = 1
	cJ = e + eP
	cK = eO | aZ<<8
	cL = H + eP
	if cL == 4 {
		goto bE
	}
	if uint32(aq) <= uint32(cJ) {
		goto bF
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(cL+by))) = uint8(eQ)
	eR = 2
	cM = e + eR
	cN = eQ | cK<<8
	cO = H + eR
	if cO == 4 {
		goto bG
	}
	if uint32(aq) <= uint32(cM) {
		goto bH
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(cO+by))) = uint8(eS)
	eT = 3
	cP = e + eT
	cQ = eS | cN<<8
	cR = H + eT
	if cR == 4 {
		goto bI
	}
	if uint32(cP) < uint32(aq) {
		goto bJ
	}
	bA = cQ
	bB = cP
	bC = cR
E:
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(eU)+44)) = bA + 1
	*(*uint8)(unsafe.Add(a, uint32(eU)+36)) = uint8(bC)
	as = bB
	at = q
o:
	if uint32(aq) <= uint32(as) {
		goto F
	}
	if uint32(at) < uint32(bz) {
		goto F
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gW {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = at
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fm = gX
	goto aY
ai:
	eL = eH
	eM = 0
	goto bC
ak:
	cI = 0
	aZ = A
	e = X
	H = ar
	q = e0
	goto aj
bD:
	if uint32(aq) <= uint32(e) {
		as = e
		at = q
		goto o
	}
	eN = 0
	if uint32(bz) <= uint32(q) {
		as = e
		at = q
		goto o
	}
	cI = 1
	aZ = eN
	H = eN
	goto aj
g:
	if 1114111 < uint32(A) {
		goto al
	}
	if A&2095104 == 55296 {
		goto al
	}
	if uint32(A) <= 65535 {
		goto bK
	}
	gT = int32(uint32(A)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(gT)
	eX = A&1023 | -9216
	eY = q + 2
	if uint32(eY) < uint32(bz) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(eZ)+116)) = uint16(eX)
	gU = 1
	*(*uint8)(unsafe.Add(a, uint32(eZ)+65)) = uint8(gU)
	as = X
	at = eY
	goto o
bJ:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(cR+by))) = uint8(eV)
	eW = 4
	A = eV | cQ<<8
	X = e + eW
	ar = eW
	goto g
bE:
	A = cK
	X = cJ
	ar = 4
	goto g
bF:
	bA = cK
	bB = cJ
	bC = cL
	goto E
bG:
	A = cN
	X = cM
	ar = 4
	goto g
bH:
	bA = cN
	bB = cM
	bC = cO
	goto E
bI:
	A = cQ
	X = cP
	ar = 4
	goto g
al:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(gV)+36)) = uint8(ar)
	as = X
	at = q
	goto o
bK:
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(A)
	e0 = q + 2
	goto ak
bL:
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(eX)
	e0 = q + 4
	goto ak
R:
	e4 = cS
	e5 = 0
	goto aQ
am:
	cT = 0
	a1 = C
	f = Y
	I = P
	r = fj
	B = fk
	av = fl
	goto S
aR:
	if uint32(au) <= uint32(f) {
		aw = f
		ax = r
		a2 = B
		goto k
	}
	e6 = 0
	if uint32(bE) <= uint32(r) {
		aw = f
		ax = r
		a2 = B
		goto k
	}
	cT = 1
	a1 = e6
	I = e6
	goto S
c:
	if 1114111 < uint32(C) {
		goto an
	}
	if C&2095104 == 55296 {
		goto an
	}
	if uint32(C) <= 65535 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	g1 = int32(uint32(C)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(g1)
	fg = C&1023 | -9216
	fh = r + 2
	if uint32(fh) < uint32(bE) {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(fi)+116)) = uint16(fg)
	g2 = 1
	*(*uint8)(unsafe.Add(a, uint32(fi)+65)) = uint8(g2)
	aw = Y
	ax = fh
	a2 = B + 4
	goto k
aX:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c2+bD))) = uint8(fe)
	ff = 4
	C = fe | c1<<8
	Y = f + ff
	P = ff
	goto c
aS:
	C = cV
	Y = cU
	P = 4
	goto c
aT:
	bF = cV
	bG = cU
	bH = cW
	goto v
aU:
	C = cY
	Y = cX
	P = 4
	goto c
aV:
	bF = cY
	bG = cX
	bH = cZ
	goto v
aW:
	C = c1
	Y = c0
	P = 4
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(g3)+36)) = uint8(P)
	aw = Y
	ax = r
	a2 = B
	goto k
bM:
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(C)
	fj = r + 2
	fk = B + 4
	fl = P + av
	goto am
bN:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = av
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(fg)
	fj = r + 4
	fk = B + 8
	fl = P + av
	goto am
aE:
	fJ = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bO = a5 + 37
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	he = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fL = int32(*(*int8)(unsafe.Add(a, uint32(a5)+36)))
	if fL <= fJ {
		goto ao
	}
	if uint32(bP) <= uint32(fK) {
		goto ao
	}
	fM = 0
	*(*uint8)(unsafe.Add(a, uint32(a5)+36)) = uint8(fM)
	hf = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	*(*int32)(unsafe.Add(a, uint32(a5)+44)) = fM
	fN = hf - 1
	fO = 1
bO:
	dd = fO
	a6 = fN
	h = he
	l = fL
	u = fK
ap:
	if dd == 0 {
		goto bP
	}
	if 3 < uint32(l) {
		goto bQ
	}
	if uint32(aC) <= uint32(h) {
		bS = a6
		bT = h
		bU = l
		goto G
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(l+bO))) = uint8(fQ)
	fR = 1
	de = h + fR
	df = int32(int64(fQ<<(uint(l<<3)%32)) | int64(a6))
	fS = 4
	bQ = l + fR
	if bQ == fS {
		goto bR
	}
	if uint32(aC) <= uint32(de) {
		goto bS
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	*(*uint8)(unsafe.Add(a, uint32(bQ+bO))) = uint8(fT)
	fU = 2
	dg = h + fU
	dh = int32(int64(fT<<(uint(bQ<<3)%32)) | int64(df))
	fV = 4
	bR = l + fU
	if bR == fV {
		goto bT
	}
	if uint32(aC) <= uint32(dg) {
		goto bU
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bR+bO))) = uint8(fW)
	di = 3
	dj = h + di
	dk = int32(int64(fW<<(uint(bR<<(uint(di)%32))%32)) | int64(dh))
	dl = 4
	aD = l + di
	if aD == dl {
		goto bV
	}
	if uint32(dj) < uint32(aC) {
		goto bW
	}
	bS = dk
	bT = dj
	bU = aD
G:
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(fX)+44)) = bS + 1
	*(*uint8)(unsafe.Add(a, uint32(fX)+36)) = uint8(bU)
	aE = bT
	aF = u
p:
	if uint32(aC) <= uint32(aE) {
		goto H
	}
	if uint32(aF) < uint32(bP) {
		goto H
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(b1)+48)) = 9
	return
aD:
	fp = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bJ = a3 + 37
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fr = int32(*(*int8)(unsafe.Add(a, uint32(a3)+36)))
	if fr <= fp {
		goto aq
	}
	if uint32(bK) <= uint32(fq) {
		goto aq
	}
	fs = 0
	*(*uint8)(unsafe.Add(a, uint32(a3)+36)) = uint8(fs)
	g9 = *(*int32)(unsafe.Add(a, uint32(a3)+44))
	*(*int32)(unsafe.Add(a, uint32(a3)+44)) = fs
	ft = g9 - 1
	fu = 1
bX:
	c3 = fu
	a4 = ft
	g = g8
	K = fr
	t = fq
ar:
	if c3 == 0 {
		goto bY
	}
	if 3 < uint32(K) {
		D = a4
		Z = g
		az = K
		goto h
	}
	if uint32(ay) <= uint32(g) {
		bL = a4
		bM = g
		bN = K
		goto I
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(K+bJ))) = uint8(fw)
	fx = 1
	c4 = g + fx
	c5 = fw | a4<<8
	c6 = K + fx
	if c6 == 4 {
		goto bZ
	}
	if uint32(ay) <= uint32(c4) {
		goto b0
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c6+bJ))) = uint8(fy)
	fz = 2
	c7 = g + fz
	c8 = fy | c5<<8
	c9 = K + fz
	if c9 == 4 {
		goto b1
	}
	if uint32(ay) <= uint32(c7) {
		goto b2
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c9+bJ))) = uint8(fA)
	fB = 3
	da = g + fB
	db = fA | c8<<8
	dc = K + fB
	if dc == 4 {
		goto b3
	}
	if uint32(da) < uint32(ay) {
		goto b4
	}
	bL = db
	bM = da
	bN = dc
I:
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(fC)+44)) = bL + 1
	*(*uint8)(unsafe.Add(a, uint32(fC)+36)) = uint8(bN)
	aA = bM
	aB = t
q:
	if uint32(ay) <= uint32(aA) {
		goto J
	}
	if uint32(aB) < uint32(bK) {
		goto J
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hd {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aB
	goto aN
aq:
	ft = fp
	fu = 0
	goto bX
as:
	c3 = 0
	a4 = D
	g = Z
	K = az
	t = fI
	goto ar
bY:
	if uint32(ay) <= uint32(g) {
		aA = g
		aB = t
		goto q
	}
	fv = 0
	if uint32(bK) <= uint32(t) {
		aA = g
		aB = t
		goto q
	}
	c3 = 1
	a4 = fv
	K = fv
	goto ar
h:
	if 1114111 < uint32(D) {
		goto at
	}
	if D&2095104 == 55296 {
		goto at
	}
	if uint32(D) <= 65535 {
		goto b5
	}
	ha = int32(uint32(D)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(ha)
	fF = D&1023 | -9216
	fG = t + 2
	if uint32(fG) < uint32(bK) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(fH)+116)) = uint16(fF)
	hb = 1
	*(*uint8)(unsafe.Add(a, uint32(fH)+65)) = uint8(hb)
	aA = Z
	aB = fG
	goto q
b4:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(dc+bJ))) = uint8(fD)
	fE = 4
	D = fD | db<<8
	Z = g + fE
	az = fE
	goto h
bZ:
	D = c5
	Z = c4
	az = 4
	goto h
b0:
	bL = c5
	bM = c4
	bN = c6
	goto I
b1:
	D = c8
	Z = c7
	az = 4
	goto h
b2:
	bL = c8
	bM = c7
	bN = c9
	goto I
b3:
	D = db
	Z = da
	az = 4
	goto h
at:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(hc)+36)) = uint8(az)
	aA = Z
	aB = t
	goto q
b5:
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(D)
	fI = t + 2
	goto as
b6:
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(fF)
	fI = t + 4
	goto as
ao:
	fN = fJ
	fO = 0
	goto bO
au:
	dd = 0
	a6 = E
	h = aa
	l = a8
	u = f2
	goto ap
bP:
	if uint32(aC) <= uint32(h) {
		aE = h
		aF = u
		goto p
	}
	fP = 0
	if uint32(bP) <= uint32(u) {
		aE = h
		aF = u
		goto p
	}
	dd = 1
	a6 = fP
	l = fP
	goto ap
i:
	if 1114111 < uint32(E) {
		goto av
	}
	if E&2095104 == 55296 {
		goto av
	}
	if uint32(E) <= 65535 {
		goto b7
	}
	hg = int32(uint32(E)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(hg)
	fZ = E&1023 | -9216
	f0 = u + 2
	if uint32(f0) < uint32(bP) {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(f1)+116)) = uint16(fZ)
	hh = 1
	*(*uint8)(unsafe.Add(a, uint32(f1)+65)) = uint8(hh)
	aE = aa
	aF = f0
	goto p
bQ:
	a7 = l
	E = a6
	aa = h
	a8 = l
	goto i
bW:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	*(*uint8)(unsafe.Add(a, uint32(aD+bO))) = uint8(fY)
	a7 = dl
	E = int32(int64(fY<<(uint(aD<<3)%32)) | int64(dk))
	aa = h + 4
	a8 = aD
	goto i
bR:
	a7 = fS
	E = df
	aa = de
	a8 = l
	goto i
bS:
	bS = df
	bT = de
	bU = bQ
	goto G
bT:
	a7 = fV
	E = dh
	aa = dg
	a8 = l
	goto i
bU:
	bS = dh
	bT = dg
	bU = bR
	goto G
bV:
	a7 = dl
	E = dk
	aa = dj
	a8 = aD
	goto i
av:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(hi)+36)) = uint8(a7)
	aE = aa
	aF = u
	goto p
b7:
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(E)
	f2 = u + 2
	goto au
b8:
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(fZ)
	f2 = u + 4
	goto au
N:
	f7 = f3
	f8 = 0
	goto aF
aw:
	dn = 0
	ba = F
	i = ac
	L = aG
	v = gm
	goto O
aG:
	if uint32(ab) <= uint32(i) {
		aH = i
		aI = v
		goto j
	}
	f9 = 0
	if uint32(bW) <= uint32(v) {
		aH = i
		aI = v
		goto j
	}
	dn = 1
	ba = f9
	L = f9
	goto O
b:
	if 1114111 < uint32(F) {
		goto ax
	}
	if F&2095104 == 55296 {
		goto ax
	}
	if uint32(F) <= 65535 {
		goto b9
	}
	hl = int32(uint32(F)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(hl)
	gj = F&1023 | -9216
	gk = v + 2
	if uint32(gk) < uint32(bW) {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(gl)+116)) = uint16(gj)
	hm = 1
	*(*uint8)(unsafe.Add(a, uint32(gl)+65)) = uint8(hm)
	aH = ac
	aI = gk
	goto j
aM:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	*(*uint8)(unsafe.Add(a, uint32(dw+bV))) = uint8(gh)
	gi = 4
	F = gh | dv<<8
	ac = i + gi
	aG = gi
	goto b
aH:
	F = dp
	ac = do
	aG = 4
	goto b
aI:
	bX = dp
	bY = do
	bZ = dq
	goto t
aJ:
	F = ds
	ac = dr
	aG = 4
	goto b
aK:
	bX = ds
	bY = dr
	bZ = dt
	goto t
aL:
	F = dv
	ac = du
	aG = 4
	goto b
ax:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(hn)+36)) = uint8(aG)
	aH = ac
	aI = v
	goto j
b9:
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(F)
	gm = v + 2
	goto aw
ca:
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(gj)
	gm = v + 4
	goto aw
}
func Fn27144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, F, b, c, p, q, r, j, G, s, e, H, I, J, K, L int32
	var N, O, P, Q, k, R, S, t, T, U, u, V, W, f, X, Y int32
	var Z, aa, ab, l, ac, ad, v, ae, g, h, af, ag, ah, ai, aj, ak int32
	var al, am, w, an, ao, ap, x, y, z, n, aq, A, ar, as, at, au int32
	var B, av, aw, ax, ay, o, az, aA, C, aB, aC, D, aD, d int32
	var E int64
	_, _, _, _, _ = X, ah, ap, au, aD
	i = 0
	F = m.G0
	b = F - 8512
	m.G0 = b
	if l0 == i {
		goto g
	}
	c = l0 + 724
	if c != 0 {
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 438
	e = Fn12033(m, l1, 67108864, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e < 0 {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	V = Fn27142(m, l0, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = V
e:
	if f == 0 {
		goto k
	}
	Y = Fn27136(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	E = 4294967300
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 131072
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = E
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	l = Fn27109(m, l0, ab, b+48, b+8508, b+304, 2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+28))
	v = ad
m:
	Fn27076(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if v != 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if g == -1 {
		goto c
	}
n:
	h = Fn12017(m, e, b+304, 8192)
	a = m.M
	if h <= 0 {
		goto o
	}
	af = Fn27139(m, l0, g, b+304, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == h {
		goto n
	}
	ah = Fn12021(m, e)
	a = m.M
	d = 0
b:
	m.G0 = b + 8512
	return d
g:
	d = i
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 24330144 {
		goto p
	}
	r = 256
	j = Fn27977(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j == 0 {
		goto q
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(G)
	s = r
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	goto d
p:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(q)
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = 24330144
	s = 0
	goto r
a:
	return 0
i:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn27317(m, I, b+48, 256)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn27161(m, l0, 8578299, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = i
	goto b
j:
	N = Fn27136(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 0 {
		f = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 393216
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4294967300
	P = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	k = Fn27109(m, l0, Q, b+48, b+8508, b+304, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if k == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+28))
	t = S
t:
	Fn27076(m, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t == 1 {
		goto u
	}
	u = 0
v:
	f = u
	goto e
s:
	t = 7
	goto t
u:
	u = U
	goto v
k:
	X = Fn12021(m, e)
	a = m.M
	d = 0
	goto b
c:
	aD = Fn12021(m, e)
	a = m.M
	d = 0
	goto b
l:
	v = 7
	goto m
o:
	if h < 0 {
		goto w
	}
	au = Fn12021(m, e)
	a = m.M
	B = 0
	av = Fn27136(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av < 0 {
		d = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967300
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	o = Fn27109(m, l0, ay, b+8508, b+8504, b+48, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if o == 0 {
		goto x
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+28))
	C = aA
y:
	Fn27076(m, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if C != 1 {
		d = B
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	if aC != 0 {
		goto z
	}
	D = f
A:
	d = D
	goto b
w:
	ai = *(*int32)(unsafe.Add(a, _consts[14]))
	aj = Fn27136(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if 0 <= aj {
		goto B
	}
C:
	ap = Fn12021(m, e)
	a = m.M
	if c != 0 {
		goto D
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = 0
	ar = Fn27317(m, ai, b+48, 256)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn27161(m, l0, 8578328, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = 0
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967300
	al = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	w = Fn27109(m, l0, am, b+8508, b+8504, b+48, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if w != 0 {
	}
	Fn27076(m, w)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto C
D:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 24330144 {
		goto E
	}
	z = 256
	n = Fn27977(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n == 0 {
		goto F
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aq)
	A = z
G:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	goto f
E:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = 24330144
	A = 0
	goto G
x:
	C = 7
	goto y
z:
	D = 0
	goto A
}
func Fn27350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, t, u, K, d, c, L, f, N, O, P int32
	var v, g, h, w, i, e, x, Q, y, z, j, A, B, C, D, k int32
	var R, S, T, U, l int32
	var E, F, G, H, V, n, I, J int64
	_ = S
	o = -1
	if uint32(l1-65) < 4294967232 {
		l = o
		goto b
	}
	if 64 < uint32(l5) {
		l = o
		goto b
	}
	p = m.G0
	b = (p - 512) & -64
	m.G0 = b
	if base.B2i32(l2 == 0)&base.B2i32(l3 != 0) != 0 {
		goto a
	}
	if l0 == 0 {
		goto a
	}
	if uint32((l1-65)&255) <= 191 {
		goto a
	}
	if l5 != 0 {
		goto d
	}
	q = 1
e:
	if q == 0 {
		goto a
	}
	if 65 <= uint32(l5) {
		goto a
	}
	if l5 != 0 {
		goto f
	}
	base.MemoryFill(m, b - -64, int32(0), int32(293))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l1) ^ 7640891576939301128
	g = 0
g:
	if l3 != 0 {
		goto h
	}
i:
	S = Fn27349(m, b, l0, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	m.G0 = p
	l = 0
b:
	return l
a:
	Fn27482(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = l4
	goto e
f:
	if l4 == 0 {
		goto a
	}
	base.MemoryFill(m, b - -64, int32(0), int32(293))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l1) | base.I64_extend_i32_u(l5)<<8 ^ 7640891576939301128
	r = 128
	s = r - l5
	if s != 0 {
		goto j
	}
k:
	if l5 != 0 {
		goto l
	}
m:
	t = b + 384
	u = 128
	base.MemoryCopy(m, b+96, t, u)
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = u
	K = m.G0
	d = K - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	c = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(L+c))) = uint8(f)
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(N+c+1))) = uint8(f)
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(O+c+2))) = uint8(f)
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(P+c+3))) = uint8(f)
	v = c + 4
	if 128 != v {
		c = v
		goto n
	}
	g = r
	goto g
j:
	base.MemoryFill(m, b+384+l5, int32(0), s)
	goto k
l:
	base.MemoryCopy(m, b+384, l4, l5)
	goto m
h:
	h = b + 96
	w = 256 - g
	E = base.I64_extend_i32_u(w)
	if uint64(E) < uint64(l3) {
		goto o
	}
	C = l2
	J = l3
	D = g
p:
	k = base.I32_wrap_i64(J)
	if k != 0 {
		goto q
	}
r:
	R = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = R + k
	goto i
o:
	i = l2
	F = l3
	e = w
	x = g
	G = E
s:
	if e != 0 {
		goto t
	}
u:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = Q + e
	H = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H + 128
	V = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(H)))
	Fn27348(m, b, h)
	a = m.M
	y = 128
	base.MemoryCopy(m, h, b+224, y)
	z = *(*int32)(unsafe.Add(a, uint32(b)+352))
	j = z - y
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = j
	A = i + e
	B = 384 - z
	n = F - G
	I = base.I64_extend_i32_u(B)
	if uint64(I) < uint64(n) {
		i = A
		F = n
		e = B
		x = j
		G = I
		goto s
	}
	C = A
	J = n
	D = j
	goto p
t:
	base.MemoryCopy(m, h+x, i, e)
	goto u
q:
	base.MemoryCopy(m, h+D, C, k)
	goto r
c:
	return 0
}
func Fn27413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, H, o, I, x, J, p, K, y, L, q, N, r, O, P int32
	var z, s, b, c, d, t, W, A, X, u, e, Q, Y, v, Z, f int32
	var aa, g, B, ab, R, ac, S, ad, T, h, ae, C, af, D, ag, U int32
	var i, E, ah, ai, aj, j, ak, al, am, k, an, ao, ap, l, aq, V int32
	var ar, as, n, at, au, av, w, aw, ax, ay, az int32
	F = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	G = 28
	H = *(*int32)(unsafe.Add(a, uint32(l1+G)))
	o = 24
	I = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	x = 20
	J = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	p = 16
	K = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	y = 12
	L = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	q = 8
	N = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	r = 4
	O = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	s = 19
	b = 25
	c = 26
	d = ((F+(H+(I+(J+(K+(L+(N+(O+(P+int32(uint32(z*s+16777216)>>(uint(b)%32)))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32)+z)>>(uint(b)%32)*s + P
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	t = 2
	W = int32(uint32(d) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+t))) = uint8(W)
	A = 1
	X = int32(uint32(d) >> (uint(q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+A))) = uint8(X)
	u = 5
	e = O + d>>(uint(c)%32)
	Q = 14
	Y = int32(uint32(e) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+u))) = uint8(Y)
	v = 6
	Z = int32(uint32(e) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+r))) = uint8(Z)
	f = 3
	aa = int32(uint32(d)>>(uint(o)%32))&f | e<<(uint(t)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0+f))) = uint8(aa)
	g = N + e>>(uint(b)%32)
	B = 13
	ab = int32(uint32(g) >> (uint(B) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+q))) = uint8(ab)
	R = 7
	ac = int32(uint32(g) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+R))) = uint8(ac)
	S = 22
	ad = g<<(uint(f)%32) | int32(uint32(e&29360128)>>(uint(S)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+v))) = uint8(ad)
	T = 11
	h = L + g>>(uint(c)%32)
	ae = int32(uint32(h) >> (uint(T) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+T))) = uint8(ae)
	C = 10
	af = int32(uint32(h) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+C))) = uint8(af)
	D = 21
	ag = h<<(uint(u)%32) | int32(uint32(g&65011712)>>(uint(D)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+9))) = uint8(ag)
	U = 15
	i = K + h>>(uint(b)%32)
	E = 18
	ah = int32(uint32(i) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+U))) = uint8(ah)
	ai = int32(uint32(i) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+Q))) = uint8(ai)
	aj = int32(uint32(i) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+B))) = uint8(aj)
	j = J + i>>(uint(c)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0+p))) = uint8(j)
	ak = i<<(uint(v)%32) | int32(uint32(h&33030144)>>(uint(s)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+y))) = uint8(ak)
	al = int32(uint32(j) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+E))) = uint8(al)
	am = int32(uint32(j) >> (uint(q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+17))) = uint8(am)
	k = I + j>>(uint(b)%32)
	an = int32(uint32(k) >> (uint(U) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+D))) = uint8(an)
	ao = int32(uint32(k) >> (uint(R) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+x))) = uint8(ao)
	ap = int32(uint32(j)>>(uint(o)%32))&A | k<<(uint(A)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0+s))) = uint8(ap)
	l = H + k>>(uint(c)%32)
	aq = int32(uint32(l) >> (uint(B) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+o))) = uint8(aq)
	V = 23
	ar = int32(uint32(l) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+V))) = uint8(ar)
	as = l<<(uint(f)%32) | int32(uint32(k&58720256)>>(uint(V)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+S))) = uint8(as)
	n = F + l>>(uint(b)%32)
	at = int32(uint32(n) >> (uint(y) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+27))) = uint8(at)
	au = int32(uint32(n) >> (uint(r) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+c))) = uint8(au)
	av = n<<(uint(r)%32) | int32(uint32(l&31457280)>>(uint(D)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+b))) = uint8(av)
	w = z + n>>(uint(c)%32)
	aw = int32(uint32(w) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+30))) = uint8(aw)
	ax = int32(uint32(w) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+29))) = uint8(ax)
	ay = int32(uint32(w&33292288) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+31))) = uint8(ay)
	az = w<<(uint(v)%32) | int32(uint32(n&66060288)>>(uint(x)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+G))) = uint8(az)
	return
}
func Fn27732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bV, r, ay, az, bW, aA, aB, b, aC, L, w, bX, aD, aE, aF, N int32
	var bY, O, bZ, c, d, b0, aG, aH, aI, P, aJ, aK, aL, Q, aM, R int32
	var aN, S, aO, aP, h, l, x, aQ, aR, aS, T, aT, aU, U, y, aV int32
	var V, z, A, W, aW, aX, aY, aZ, b1, g, b2, a0, a1, a2, X, a3 int32
	var a4, a5, Y, a6, Z, a7, aa, a8, a9, i, n, B, ba, bb, bc, ab int32
	var bd, be, ac, C, bf, ad, D, E, ae, bg, bh, bi, bj, af, bk, o int32
	var b3, bl, b4, s, ag, t, bm, F, j, bn, ah, ai, aj, bo, bp, bq int32
	var ak, br, al, G, b5, bs, bt, b6, bu, bv, b7, u, p, bw, bx, am int32
	var by, bz, an, b8, bA, b9, ao, ca, cb, ap, cc, e, f, cd, bB, bC int32
	var bD, aq, bE, bF, bG, ar, bH, as, bI, at, bJ, bK, k, q, H, bL int32
	var bM, bN, au, bO, bP, av, I, bQ, aw, J, K, ax, bR, bS, bT, bU int32
	var v int32
	bV = m.G0
	r = bV - 16
	m.G0 = r
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch ay - 46 {
	case 0:
		goto q
	case 1:
		af = l0
		goto h
	default:
	}
	if ay != 0 {
		b = l0
		goto j
	}
k:
	aB = *(*int32)(unsafe.Add(a, _consts[150]))
	if aB != 0 {
		af = aB
		goto h
	}
r:
	*(*int32)(unsafe.Add(a, _consts[14])) = 48
	v = -1
d:
	m.G0 = r + 16
	return v
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b9 = Fn27955(m, bA)
	a = m.M
	ao = b9 + 1
	if uint32(ao) <= uint32(b8) {
		goto t
	}
	if l4 == 0 {
		goto u
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = Fn27980(m, cb, ao)
	a = m.M
	if ap == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao
	*(*int32)(unsafe.Add(a, uint32(l2))) = ap
	cc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e = cc
	f = ap
w:
	if (e^f)&3 != 0 {
		goto x
	}
	if e&3 == 0 {
		k = e
		q = f
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bB)
	if bB == 0 {
		goto a
	}
	bC = 1
	bD = f + bC
	aq = e + bC
	if aq&3 == 0 {
		goto y
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(bE)
	if bE == 0 {
		goto a
	}
	bF = 2
	bG = f + bF
	ar = e + bF
	if ar&3 == 0 {
		goto z
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(bH)
	if bH == 0 {
		goto a
	}
	as = 3
	bI = f + as
	at = e + as
	if at&as == 0 {
		goto A
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(bJ)
	if bJ == 0 {
		goto a
	}
	bK = 4
	k = e + bK
	q = f + bK
e:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	bL = -2139062144
	if (16843008-H|H)&bL != bL {
		aw = k
		J = H
		K = q
		goto l
	}
	bM = k
	bN = H
	au = q
B:
	*(*int32)(unsafe.Add(a, uint32(au))) = bN
	bO = 4
	bP = au + bO
	av = bM + bO
	I = *(*int32)(unsafe.Add(a, uint32(av)))
	bQ = -2139062144
	if (16843008-I|I)&bQ == bQ {
		bM = av
		bN = I
		au = bP
		goto B
	}
	aw = av
	J = I
	K = bP
l:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(J)
	if J&255 == 0 {
		goto a
	}
	ax = aw + 1
	bR = K
C:
	bS = 1
	bT = bR + bS
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(bU)
	if bU != 0 {
		ax = ax + bS
		bR = bT
		goto C
	}
a:
	v = an
	goto d
h:
	Fn27750(m)
	a = m.M
	bk = af - 1
D:
	o = bk + 1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if b3 == 47 {
		bk = o
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, _consts[151]))
	if bl != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, _consts[14])) = 44
	an = -1
G:
	if an != -1 {
		goto s
	}
	v = -1
	goto d
j:
	aC = *(*int32)(unsafe.Add(a, _consts[152]))
	L = *(*int32)(unsafe.Add(a, _consts[150]))
	w = Fn27955(m, L)
	a = m.M
	bX = Fn27955(m, b)
	a = m.M
	aD = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w+L-aD))))
	aF = base.B2i32(aE != 47)
	N = w + bX + aF + aD
	bY = *(*int32)(unsafe.Add(a, _consts[153]))
	if uint32(bY) < uint32(N) {
		goto H
	}
	c = aC
	d = L
I:
	if (d^c)&3 != 0 {
		goto J
	}
	if d&3 == 0 {
		h = d
		l = c
		goto f
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aG)
	if aG == 0 {
		goto b
	}
	aH = 1
	aI = c + aH
	P = d + aH
	if P&3 == 0 {
		goto K
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(aJ)
	if aJ == 0 {
		goto b
	}
	aK = 2
	aL = c + aK
	Q = d + aK
	if Q&3 == 0 {
		goto L
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(aM)
	if aM == 0 {
		goto b
	}
	R = 3
	aN = c + R
	S = d + R
	if S&R == 0 {
		goto M
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(aO)
	if aO == 0 {
		goto b
	}
	aP = 4
	h = d + aP
	l = c + aP
f:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = -2139062144
	if (16843008-x|x)&aQ != aQ {
		V = h
		z = x
		A = l
		goto m
	}
	aR = h
	aS = x
	T = l
N:
	*(*int32)(unsafe.Add(a, uint32(T))) = aS
	aT = 4
	aU = T + aT
	U = aR + aT
	y = *(*int32)(unsafe.Add(a, uint32(U)))
	aV = -2139062144
	if (16843008-y|y)&aV == aV {
		aR = U
		aS = y
		T = aU
		goto N
	}
	V = U
	z = y
	A = aU
m:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(z)
	if z&255 == 0 {
		goto b
	}
	W = V + 1
	aW = A
O:
	aX = 1
	aY = aW + aX
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(aZ)
	if aZ != 0 {
		W = W + aX
		aW = aY
		goto O
	}
b:
	if aE != 47 {
		goto P
	}
Q:
	g = c + w + aF
	if (b^g)&3 != 0 {
		goto R
	}
	if b&3 == 0 {
		i = b
		n = g
		goto g
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(a0)
	if a0 == 0 {
		goto c
	}
	a1 = 1
	a2 = g + a1
	X = b + a1
	if X&3 == 0 {
		goto S
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(a3)
	if a3 == 0 {
		goto c
	}
	a4 = 2
	a5 = g + a4
	Y = b + a4
	if Y&3 == 0 {
		goto T
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(a6)
	if a6 == 0 {
		goto c
	}
	Z = 3
	a7 = g + Z
	aa = b + Z
	if aa&Z == 0 {
		goto U
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(a8)
	if a8 == 0 {
		goto c
	}
	a9 = 4
	i = b + a9
	n = g + a9
g:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	ba = -2139062144
	if (16843008-B|B)&ba != ba {
		ad = i
		D = B
		E = n
		goto n
	}
	bb = i
	bc = B
	ab = n
V:
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc
	bd = 4
	be = ab + bd
	ac = bb + bd
	C = *(*int32)(unsafe.Add(a, uint32(ac)))
	bf = -2139062144
	if (16843008-C|C)&bf == bf {
		bb = ac
		bc = C
		ab = be
		goto V
	}
	ad = ac
	D = C
	E = be
n:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(D)
	if D&255 == 0 {
		goto c
	}
	ae = ad + 1
	bg = E
W:
	bh = 1
	bi = bg + bh
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(bj)
	if bj != 0 {
		ae = ae + bh
		bg = bi
		goto W
	}
c:
	af = c
	goto h
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if az == 0 {
		goto k
	}
	if az != 47 {
		goto X
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bW == 0 {
		goto k
	}
	aA = 2
Y:
	b = aA + l0
	goto j
X:
	aA = 0
	goto Y
H:
	O = Fn27980(m, aC, N)
	a = m.M
	if O == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = N
	*(*int32)(unsafe.Add(a, _consts[152])) = O
	bZ = *(*int32)(unsafe.Add(a, _consts[150]))
	c = O
	d = bZ
	goto I
J:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	V = d
	z = b0
	A = c
	goto m
K:
	h = P
	l = aI
	goto f
L:
	h = Q
	l = aL
	goto f
M:
	h = S
	l = aN
	goto f
P:
	b1 = 47
	*(*uint16)(unsafe.Add(a, uint32(c+w))) = uint16(b1)
	goto Q
R:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ad = b
	D = b2
	E = g
	goto n
S:
	i = X
	n = a2
	goto g
T:
	i = Y
	n = a5
	goto g
U:
	i = aa
	n = a7
	goto g
Z:
	bx = u + o - 1
aa:
	am = bx + 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if by == 47 {
		bx = am
		goto aa
	}
	if by != 0 {
		goto ab
	}
	bz = 9225378
ac:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = bz
	an = p
	goto G
E:
	b4 = *(*int32)(unsafe.Add(a, _consts[154]))
	s = 0
	ag = bl
	t = -1
ad:
	bm = b4 + ag<<3
	F = *(*int32)(unsafe.Add(a, uint32(bm-8)))
	j = Fn27955(m, F)
	a = m.M
	if base.B2i32(t != -1)&base.B2i32(uint32(j) <= uint32(s)) != 0 {
		u = s
		p = t
		goto i
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(j == 0)&base.B2i32(bn != 47) != 0 {
		goto o
	}
	ah = 0
	if j == ah {
		al = ah
		goto p
	}
	ai = o
	aj = F
	bo = j
ae:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bp == bq {
		goto af
	}
	al = bp - bq
p:
	if al != 0 {
		u = s
		p = t
		goto i
	}
	if j != 0 {
		goto ag
	}
	bu = bn
ah:
	bv = bu & 255
	if bv == 47 {
		goto o
	}
	if bv != 0 {
		u = s
		p = t
		goto i
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	b7 = *(*int32)(unsafe.Add(a, uint32(bm-4)))
	u = j
	p = b7
i:
	bw = ag - 1
	if bw != 0 {
		s = u
		ag = bw
		t = p
		goto ad
	}
	if p != -1 {
		goto Z
	}
	goto F
af:
	ak = 1
	br = bo - ak
	if br != 0 {
		ai = ai + ak
		aj = aj + ak
		bo = br
		goto ae
	}
	al = ah
	goto p
ag:
	G = j
ai:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(G+(F-1)))))
	if b5 != 47 {
		bt = G
		goto aj
	}
	bs = G - 1
	if bs != 0 {
		G = bs
		goto ai
	}
	bt = 0
aj:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bt))))
	bu = b6
	goto ah
ab:
	bz = am
	goto ac
t:
	ca = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = bA
	f = ca
	goto w
u:
	*(*int32)(unsafe.Add(a, _consts[14])) = 68
	v = -1
	goto d
v:
	*(*int32)(unsafe.Add(a, _consts[14])) = 48
	v = -1
	goto d
x:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aw = e
	J = cd
	K = f
	goto l
y:
	k = aq
	q = bD
	goto e
z:
	k = ar
	q = bG
	goto e
A:
	k = at
	q = bI
	goto e
}
