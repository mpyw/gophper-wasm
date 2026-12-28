//go:build !arm64 && !amd64

package p116

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p115"
	"math"
	"unsafe"
)

func Fn117(m *base.Module) int32 {
	a := m.M
	var l, d, e, u, f, b, v, n, w, o, g, h, x, i, y, p int32
	var j, k, q, z, A, c, r, s, t, B, C, D int32
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l == 0 {
		goto e
	}
	d = l
f:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if f == 0 {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A != 0 {
		c = f
		goto b
	}
a:
	c = 9125756
b:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if r != 0 {
		goto j
	}
	s = 9748244
k:
	t = Fn118(m, c, s)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if t == 0 {
		goto l
	}
d:
	return t
e:
	d = 9748244
	goto f
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if u != 0 {
		c = e
		goto b
	}
	goto h
i:
	b = Fn11250(m, 25634036, 8816600, 14)
	a = m.M
	if b == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if v != 6 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if w == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o != 0 {
		goto m
	}
n:
	q = 0
o:
	if q == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	c = z + 16
	goto b
m:
	g = 0
	h = o - 1
p:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = int32(uint32(g+h) >> 1)
	y = *(*int32)(unsafe.Add(a, uint32(x+i<<3)))
	p = Fn333(m, n+16, y)
	a = m.M
	if p < 0 {
		goto q
	}
	if p == 0 {
		goto r
	}
	j = i + 1
	k = h
s:
	if j <= k {
		g = j
		h = k
		goto p
	}
	goto n
q:
	j = g
	k = i - 1
	goto s
r:
	q = 1
	goto o
j:
	s = r
	goto k
c:
	return 0
l:
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn11869(m, C, 8684491, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var T, aC, n, aD, c, j, g, aE, aF, k, aG, aH, o, h, aI, aJ int32
	var U, aK, aL, i, e, V, p, W, X, Y, Z, b, aM, aa, ab, q int32
	var r, s, t, u, v, ac, aN, ad, aO, ae, w, af, x, y, z, A int32
	var B, C, D, ag, aP, ah, aQ, ai, E, aj, F, G, l, H, I, J int32
	var K, L, ak, aR, al, aS, am, N, an, O, ao, ap, d, aT, aU, aV int32
	var aq, aW, f, ar, aX, aY, as, aZ, P, Q, at, a0, au, av, aw, a1 int32
	var R, a2, S, ax, a3, ay, az, aA, aB int32
	var a4, a5, a6, a7 float32
	T = 0
	aC = m.G0
	n = aC - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l3))) = T
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = aD
	j = T
p:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch g - 32 {
	case 0, 8:
		goto g
	case 1, 2, 3, 4, 5, 6, 7:
		o = g
		h = c
		goto c
	default:
	}
	if g == 9 {
		goto g
	}
	if g != 71 {
		o = g
		h = c
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if aE != 77 {
		i = c
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if aF != 84 {
		i = c
		goto d
	}
	k = c + 3
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch aG - 43 {
	case 0, 2:
		goto q
	default:
		i = c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+212)) = 1
	e = 0
r:
	V = e + i
	p = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if uint32((p-48)&255) < 10 {
		goto e
	}
	if uint32((p&-33-65)&255) < 26 {
		goto e
	}
	W = p - 43
	X = (W<<7 | int32(uint32(W&254)>>1)) & 255
	if uint32(X) < 3 {
		goto e
	}
	if X != 26 {
		goto s
	}
e:
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = V + Y
	e = e + Y
	goto r
g:
	aB = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB
	c = aB
	j = j + base.B2i32(g == 40)
	goto p
f:
	if j == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = a2
	ax = j
t:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if a3 != 41 {
		goto h
	}
	ay = 1
	az = S + ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	aA = ax - ay
	if aA != 0 {
		S = az
		ax = aA
		goto t
	}
h:
	m.G0 = n + 16
	return R
c:
	switch o&255 - 43 {
	case 0:
		goto u
	default:
		i = h
		goto d
	case 2:
		goto v
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	o = aH
	h = k
	goto c
v:
	*(*int64)(unsafe.Add(a, uint32(l2)+212)) = 4294967297
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	aK = Fn287(m, l0, l3)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	R = U - aK
	goto f
u:
	*(*int64)(unsafe.Add(a, uint32(l2)+212)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	aI = Fn287(m, l0, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		R = aI
		goto f
	}
b:
	return 0
s:
	Z = 1
	b = Fn9493(m, Z, e+Z)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if e != 0 {
		goto w
	}
x:
	aa = 0
	if 5 < e {
		goto y
	}
	ab = 9385936
	q = 8961845
	r = Fn27955(m, q)
	a = m.M
	s = Fn27955(m, b)
	a = m.M
	if q == b {
		goto z
	}
	if uint32(r) < uint32(s) {
		goto A
	}
	t = s
B:
	if t == 0 {
		goto i
	}
	u = q
	v = b
	ac = t
C:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[4]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[4]))))
	if ad == ae {
		goto D
	}
	x = ad - ae
j:
	if x == 0 {
		f = ab
		goto a
	}
	y = 8471270
	z = Fn27955(m, y)
	a = m.M
	A = Fn27955(m, b)
	a = m.M
	if y == b {
		goto E
	}
	if uint32(z) < uint32(A) {
		goto F
	}
	B = A
G:
	if B == 0 {
		goto k
	}
	C = y
	D = b
	ag = B
H:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[4]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4]))))
	if ah == ai {
		goto I
	}
	F = ah - ai
l:
	if F == 0 {
		f = ab
		goto a
	}
	G = 9365856
	l = 8487753
J:
	H = Fn27955(m, b)
	a = m.M
	I = Fn27955(m, l)
	a = m.M
	if b == l {
		goto K
	}
	if uint32(H) < uint32(I) {
		goto L
	}
	J = I
M:
	if J == 0 {
		goto m
	}
	K = b
	L = l
	ak = J
N:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[4]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[4]))))
	if al == am {
		goto O
	}
	O = al - am
n:
	if O == 0 {
		f = G
		goto a
	}
	ao = G + 16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != 0 {
		G = ao
		l = ap
		goto J
	}
	d = 9385952
P:
	a4 = *(*float32)(unsafe.Add(a, uint32(d+8)))
	if base.F32_eq(a4, float32(-1)) != 0 {
		goto Q
	}
R:
	a5 = *(*float32)(unsafe.Add(a, uint32(d+24)))
	if base.F32_eq(a5, float32(-1)) != 0 {
		goto S
	}
T:
	a6 = *(*float32)(unsafe.Add(a, uint32(d+40)))
	if base.F32_eq(a6, float32(-1)) != 0 {
		goto U
	}
V:
	aq = d + 48
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if aW != 0 {
		d = aq
		goto P
	}
	P = 0
	Q = aa
o:
	at = Fn126(m, b, l4, n+12)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if at != 0 {
		goto W
	}
	au = Q
X:
	av = base.B2i32(au == 0)
	aw = P
Y:
	Fn9438(m, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = av
	R = aw
	goto f
w:
	base.MemoryCopy(m, b, i, e)
	goto x
y:
	P = 0
	Q = aa
	goto o
a:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = 2
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = aX
	a7 = *(*float32)(unsafe.Add(a, uint32(f)+8))
	Fn326(m, l2, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	as = base.I32_trunc_sat_f32_s(a7) + ar*-3600
	aZ = Fn27948(m, 9125756, b)
	a = m.M
	if aZ != 0 {
		av = 0
		aw = as
		goto Y
	}
	P = as
	Q = 1
	goto o
z:
	x = 0
	goto j
i:
	x = r - s
	goto j
A:
	t = r
	goto B
D:
	w = 1
	af = ac - w
	if af != 0 {
		u = u + w
		v = v + w
		ac = af
		goto C
	}
	goto i
E:
	F = 0
	goto l
k:
	F = z - A
	goto l
F:
	B = z
	goto G
I:
	E = 1
	aj = ag - E
	if aj != 0 {
		C = C + E
		D = D + E
		ag = aj
		goto H
	}
	goto k
K:
	O = 0
	goto n
m:
	O = H - I
	goto n
L:
	J = H
	goto M
O:
	N = 1
	an = ak - N
	if an != 0 {
		K = K + N
		L = L + N
		ak = an
		goto N
	}
	goto m
Z:
	f = d + 16
	goto a
aa:
	f = d + 32
	goto a
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aT == 0 {
		f = d
		goto a
	}
	goto R
S:
	aU = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if aU == 0 {
		goto Z
	}
	goto T
U:
	aV = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if aV == 0 {
		goto aa
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = at
	au = 1
	goto X
}
func Fn738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, ao, b, F, G, ap, g, p, aq, ar, H, as, at, I, J, K int32
	var L, au, q, av, d, N, aw, O, ax, ay, az, aA, r, aB, aC, aD int32
	var aE, P, Q, aF, R, aG, s, e, aH, t, aI, aJ, aK, u, v, aL int32
	var aM, S, aN, h, i, aO, T, aP, aQ, U, aR, aS, V, W, X, k int32
	var w, aT, aU, aV, aW, aX, aY, aZ, a0, Y, a1, Z, a2, j, x, l int32
	var a3, y, z, f, aa, A, ab, B, ac, C, ad, ae, af, D, a4, ag int32
	var E, ah, ai, n, a5, c, a6, a7, a8, a9, ba, aj, bb, bc, ak, bd int32
	var al, be, bf, bg, am, bh, an, bi, bj, bk int32
	_, _, _ = aY, a7, a9
	o = 0
	ao = m.G0
	b = ao - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(F) {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto e
	}
	p = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 4 {
		goto k
	}
	H = 1
	as = Fn9548(m, p, b+4, H)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto e
	}
	I = 9
	J = p
	K = H
l:
	L = 0
	Fn9525(m, I, K, L, L, J)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
e:
	q = g - 24
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if av != 0 {
		goto m
	}
n:
	O = 0
	Fn11869(m, O, 8915086, O)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
j:
	G = 1
	Fn9524(m, 0, G)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		I = G
		J = 0
		K = o
		goto l
	}
a:
	return
k:
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	goto e
o:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	az = Fn19905(m, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	switch az - 100 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(bc)))
	if ak == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bd
s:
	be = Fn20103(m, al)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(bg)))
	if am == 0 {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bh
u:
	bi = Fn19928(m, an)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	Fn692(m, bb, be, 8570008, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	d = g - 20
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if aw != 0 {
		goto o
	}
	goto n
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC == 1 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+27)))
	if aE == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
g:
	P = g - 12
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == -1 {
		goto v
	}
	e = Q
w:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aH&1 == 0 {
		goto f
	}
	t = g - 8
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if aI != 0 {
		goto f
	}
	aJ = Fn9488(m, e, 4, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if e <= 0 {
		goto f
	}
	u = o
	v = o
x:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	S = Fn19926(m, aM, u)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = Fn27955(m, S)
	a = m.M
	i = Fn9485(m, h&-8+24)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	T = i + 16
	if h != 0 {
		goto y
	}
z:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(h+T))) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(aQ+v))) = i
	U = u + 1
	if e != U {
		u = U
		v = v + 4
		goto x
	}
f:
	aR = Fn11253(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aR
	if e <= 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = V & 2
	X = 0
	k = X
	w = X
A:
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	Fn707(m, aT, aV, k, b+8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if W != 0 {
		goto B
	}
C:
	if V&1 == 0 {
		goto h
	}
	if W == 0 {
		goto i
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if a0 == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = a1 + 1
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g-8)))
	j = *(*int32)(unsafe.Add(a, uint32(a2+w)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < x {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if x <= 47 {
		goto D
	}
E:
	y = j + 16
	z = b + 28
	f = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	A = base.B2i32(aa == 45)
	ab = y + A
	B = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		c = f
		goto c
	}
	ac = l - A
	if 10 < ac {
		c = f
		goto c
	}
	if base.B2i32(ac == 10)&base.B2i32(51 <= B) != 0 {
		c = f
		goto c
	}
	C = B - 48
	*(*int32)(unsafe.Add(a, uint32(z))) = C
	if aa == 45 {
		goto F
	}
	ad = 1
G:
	if l != ad {
		goto H
	}
	n = C
I:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a5 == 45 {
		goto J
	}
	if n < 0 {
		c = f
		goto c
	}
K:
	c = 1
c:
	if c == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a7 = Fn11302(m, Z, a6, b+8)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
h:
	aj = k + 1
	if e != aj {
		k = aj
		w = w + 4
		goto A
	}
	goto b
v:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(aF)))
	if R == 0 {
		goto L
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(R)+144)))
	s = aG
M:
	*(*int32)(unsafe.Add(a, uint32(P))) = s
	e = s
	goto w
L:
	s = 0
	goto M
y:
	base.MemoryCopy(m, T, S, h)
	goto z
B:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = Fn11302(m, aX, k, b+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto C
d:
	a9 = Fn11285(m, Z, j, b+8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto h
D:
	if x != 45 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if uint32((a3-58)&255) < 246 {
		goto d
	}
	goto E
F:
	ad = 2
	goto G
H:
	ae = A ^ -1 + l
	af = C
	D = ab + 1
N:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ag = (a4 - 48) & 255
	if 9 < uint32(ag) {
		c = f
		goto c
	}
	E = af*10 + ag
	*(*int32)(unsafe.Add(a, uint32(z))) = E
	ah = 1
	ai = ae - ah
	if ai != 0 {
		ae = ai
		af = E
		D = D + ah
		goto N
	}
	n = E
	goto I
J:
	if n-1 < 0 {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0 - n
	goto K
r:
	al = 0
	goto s
t:
	an = 0
	goto u
}
func Fn739(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, b, F, G, H, ap, g, p, aq, ar, I, as, at, J, K int32
	var L, N, au, q, av, e, O, aw, P, ax, Q, ay, h, az, r, aA int32
	var aB, aC, s, t, aD, aE, R, aF, i, j, aG, S, aH, aI, T, u int32
	var aJ, aK, aL, aM, U, aN, aO, aP, aQ, V, aR, W, aS, aT, aU, X int32
	var aV, Y, aW, aX, aY, aZ, a0, a1, a2, Z, aa, ab, ac, l, v, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, ad, bb, ae, bc, k, w, n, bd, x int32
	var y, f, af, z, ag, A, ah, B, ai, aj, ak, C, be, al, D, am int32
	var an, o, bf, d, bg, bh, bi, bj, bk, ao, bl, bm, bn int32
	_, _, _, _ = a8, bh, bj, bm
	E = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 3
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(F) {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto d
	}
	p = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 4 {
		goto j
	}
	I = 1
	as = Fn9548(m, p, c+-28, I)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto d
	}
	J = I
	K = p
	L = 9
k:
	N = 0
	Fn9525(m, L, J, N, N, K)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	m.G0 = b - -64
	return
d:
	q = g - 24
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if av != 0 {
		goto l
	}
m:
	P = 0
	Fn11869(m, P, 8915086, P)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
i:
	G = 1
	H = 0
	Fn9524(m, H, G)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		J = H
		K = 0
		L = G
		goto k
	}
a:
	return
j:
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	goto d
n:
	Q = *(*int32)(unsafe.Add(a, uint32(O)))
	if Q == 0 {
		goto o
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+144)))
	h = ay
p:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if az&1 == 0 {
		goto f
	}
	r = g - 8
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if aA != 0 {
		goto f
	}
	aB = Fn9488(m, h, 4, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if h <= 0 {
		goto f
	}
	s = E
	t = E
q:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	R = Fn19926(m, aE, t)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	i = Fn27955(m, R)
	a = m.M
	j = Fn9485(m, i&-8+24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	S = j + 16
	if i != 0 {
		goto r
	}
s:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(i+S))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(aI+s))) = j
	T = t + 1
	if h != T {
		s = s + 4
		t = T
		goto q
	}
f:
	u = g - 12
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	aJ = Fn11253(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aJ
t:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	U = Fn19905(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if U != 100 {
		goto u
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	a1 = Fn11256(m, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 < Z {
		goto v
	}
w:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = Fn11300(m, bl, c+-48)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto t
l:
	e = g - 20
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if aw != 0 {
		goto n
	}
	goto m
o:
	h = 0
	goto p
r:
	base.MemoryCopy(m, S, R, i)
	goto s
u:
	if U == 101 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	if aO == 0 {
		goto x
	}
y:
	Fn11796(m, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
x:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if V == 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aR
A:
	aS = Fn20103(m, W)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(aU)))
	if X == 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aV
C:
	aW = Fn19928(m, Y)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	Fn692(m, aP, aS, 8570008, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto y
z:
	W = 0
	goto A
B:
	Y = 0
	goto C
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ab = aa & 2
	ac = 0
	l = ac
	v = ac
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	Fn707(m, a3, a5, l, c+-24)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if ab != 0 {
		goto E
	}
F:
	if aa&1 == 0 {
		goto g
	}
	if ab == 0 {
		goto h
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if ba == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bb + 1
h:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(g-8)))
	k = *(*int32)(unsafe.Add(a, uint32(bc+v)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < w {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if w <= 47 {
		goto G
	}
H:
	x = k + 16
	y = c + -4
	f = 0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	z = base.B2i32(af == 45)
	ag = x + z
	A = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if base.B2i32(A == 48)&base.B2i32(2 <= uint32(n)) != 0 {
		d = f
		goto b
	}
	ah = n - z
	if 10 < ah {
		d = f
		goto b
	}
	if base.B2i32(ah == 10)&base.B2i32(51 <= A) != 0 {
		d = f
		goto b
	}
	B = A - 48
	*(*int32)(unsafe.Add(a, uint32(y))) = B
	if af == 45 {
		goto I
	}
	ai = 1
J:
	if n != ai {
		goto K
	}
	o = B
L:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bf == 45 {
		goto M
	}
	if o < 0 {
		d = f
		goto b
	}
N:
	d = 1
b:
	if d == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = Fn11302(m, ae, bg, c+-24)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
g:
	ao = l + 1
	if Z != ao {
		l = ao
		v = v + 4
		goto D
	}
	goto w
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = Fn11302(m, a7, l, c+-24)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto F
c:
	bj = Fn11285(m, ae, k, c+-24)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto g
G:
	if w != 45 {
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if uint32((bd-58)&255) < 246 {
		goto c
	}
	goto H
I:
	ai = 2
	goto J
K:
	aj = z ^ -1 + n
	ak = B
	C = ag + 1
O:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	al = (be - 48) & 255
	if 9 < uint32(al) {
		d = f
		goto b
	}
	D = ak*10 + al
	*(*int32)(unsafe.Add(a, uint32(y))) = D
	am = 1
	an = aj - am
	if an != 0 {
		aj = an
		ak = D
		C = C + am
		goto O
	}
	o = D
	goto L
M:
	if o-1 < 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0 - o
	goto N
}
func Fn924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, K, b, L, N, O, P, Q, R, S, s, e, T, t, U, u int32
	var V, W, c, y, X, q, l, Y, Z, g, aa, ab, h, ac, v, z int32
	var A, B, C, ad, ae, n, w, af, ag, o, p, d, ah, ai, aj, i int32
	var ak, al, j, am, an, f, ao, x, D, E, F, G, ap, aq, k, ar int32
	var as, H, at, I, au, r, av, aw int32
	J = 0
	K = m.G0
	b = K - 96
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(J)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 87
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 92
	N = Fn9560(m, L, 8989348, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	Q = Fn12124(m, b+36, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	e = Fn9499(m, s, 2, 24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if e != 0 {
		goto j
	}
k:
	Fn12127(m, b+36)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	return
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s<<(uint(t)%32) | t
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U << (uint(t) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e + 16
	u = Fn12126(m, b+36)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if u != 0 {
		o = e
		p = u
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if W == 0 {
		o = e
		p = u
		goto d
	}
	c = e
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X != 0 {
		d = c
		goto e
	}
	q = y + 1
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y&64 != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z != 1 {
		goto f
	}
	g = Fn9502(m, c, 1, q, l&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if g == 0 {
		r = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q + l
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ab & -513
	n = g
m:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l + n + 16
	w = Fn12126(m, b+36)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if w != 0 {
		o = n
		p = w
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ag != 0 {
		c = n
		goto l
	}
	o = n
	p = w
d:
	switch p {
	case 0, 4:
		d = o
		goto e
	default:
	}
	Fn9438(m, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
n:
	I = 4
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	Fn12127(m, b+36)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
b:
	Fn9438(m, r)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto k
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ah != 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ak&64 != 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al != 1 {
		goto g
	}
	j = Fn9502(m, d, 1, i, 24)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j == 0 {
		r = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i + 1
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = an & -513
	k = j
h:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(k+i)+16)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if as&64 != 0 {
		goto q
	}
	H = 262
r:
	I = H
	goto o
f:
	h = Fn9499(m, 1, q, l&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if h == 0 {
		r = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	v = q + l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(v) < uint32(z) {
		goto s
	}
	A = z
t:
	B = A + 1
	if B != 0 {
		goto u
	}
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 == 0 {
		goto w
	}
x:
	n = h
	goto m
s:
	A = v
	goto t
u:
	C = 16
	base.MemoryCopy(m, h+C, c+C, B)
	goto v
w:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae - 1
	goto x
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	Fn8924(m, 0, 2, 8427701, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = -3
	goto n
g:
	f = Fn9499(m, 1, i, 24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if f == 0 {
		r = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	x = i + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(x) < uint32(D) {
		goto y
	}
	E = D
z:
	F = E + 1
	if F != 0 {
		goto A
	}
B:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&64 != 0 {
		k = f
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aq - 1
	k = f
	goto h
y:
	E = x
	goto z
A:
	G = 16
	base.MemoryCopy(m, f+G, d+G, F)
	goto B
q:
	H = 6
	goto r
}
func Fn1961(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aG, b, aH, S, aI, p, aJ, q, c, aK, aL, r, aM, T, aN, C int32
	var D, U, V, W, s, X, t, Y, aO, E, aP, aQ, aR, F, aS, aT int32
	var G, aU, aV, aW, H, aX, aY, aZ, a0, a1, a2, a3, d, k, l, Z int32
	var a4, a5, a6, aa, a7, ab, a8, ac, ad, u, a9, ba, ae, I, e, af int32
	var ag, bb, v, ah, f, ai, g, bc, bd, be, aj, bf, ak, bg, al, am int32
	var w, bh, bi, an, J, h, bj, bk, x, n, ao, bl, bm, bn, ap, bo int32
	var aq, bp, ar, as, y, bq, br, at, K, i, bs, bt, z, o, au, bu int32
	var bv, bw, av, bx, aw, by, ax, ay, A, bz, bA, az, L, j, bB, bC int32
	var aA, bD, bE, bF, bG, bH, aB, bI, bJ, N, bK int32
	var B int64
	var bL, O, P, bM, Q, R, bN, bO, aC, bP, bQ, aD, bR, bS, aE float64
	var aF float32
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aH != 4 {
		goto u
	}
	q = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aK == 8 {
		goto v
	}
	E = c
w:
	if E == 0 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn9525(m, 3, 1, aQ+16, 0, q)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
u:
	S = 4
	Fn9524(m, S, S)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	p = 0
	Fn9525(m, 1, p, p, p, p)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		goto b
	}
a:
	return
c:
	F = l0 - -64
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aS != 7 {
		goto y
	}
	G = l0 + 80
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aU == 5 {
		goto z
	}
	O = Fn9551(m, G, 3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if base.F64_eq(O, O) != 0 {
		P = O
		goto j
	}
	Fn9525(m, 9, 3, 0, 20, G)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
v:
	if c == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if r == c {
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aM&1 != 0 {
		goto A
	}
	W = r
B:
	s = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = base.B2i32(s == c)
	if s == c {
		t = X
		goto d
	}
	if s != 0 {
		W = s
		goto B
	}
	t = X
d:
	Y = t
C:
	if Y != 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	E = aO
	goto w
A:
	T = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if T == 0 {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)+288))
	C = aN
	D = T - 1
E:
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	V = base.B2i32(U == c)
	if U == c {
		t = V
		goto d
	}
	if D != 0 {
		C = C + 4
		D = D - 1
		goto E
	}
	t = V
	goto d
D:
	Y = 0
	goto C
x:
	Fn9525(m, 9, 1, 0, 18, q)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
y:
	Fn9525(m, 9, 2, 0, 6, F)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
j:
	H = l0 + 96
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aX == 5 {
		goto F
	}
	Q = Fn9551(m, H, 4)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if base.F64_eq(Q, Q) != 0 {
		R = Q
		goto k
	}
	Fn9525(m, 9, 4, 0, 20, H)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
z:
	bL = *(*float64)(unsafe.Add(a, uint32(G)))
	P = bL
	goto j
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	if a1 == 3 {
		goto G
	}
	Fn9533(m, 2, 8414610, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
F:
	bM = *(*float64)(unsafe.Add(a, uint32(H)))
	R = bM
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn9533(m, 2, 9227153, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn9533(m, 2, 8505052, b+16)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2-8)))
	d = 0
	k = b + 32
I:
	l = *(*int32)(unsafe.Add(a, uint32(F)))
	Z = 0
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if a4&4 != 0 {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+(a8|d)<<2)))
	if ac == -1 {
		I = Z
		goto f
	}
	ad = ac
K:
	u = ad + ab
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if a9 != d {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ba != 0 {
		goto l
	}
	e = u
m:
	if e == 0 {
		goto n
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if af == 10 {
		goto L
	}
	v = e
	ah = af
M:
	if ah&255 != 7 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ai != 3 {
		goto H
	}
	g = 0
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bc&4 != 0 {
		goto N
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ak+(bg|g)<<2)))
	if al == -1 {
		J = g
		goto g
	}
	am = al
O:
	w = am + ak
	bh = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bh != g {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if bi != 0 {
		goto o
	}
	h = w
p:
	if h == 0 {
		N = g
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bj == 5 {
		goto P
	}
	bO = Fn11645(m, h)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aC = bO
Q:
	*(*float32)(unsafe.Add(a, uint32(k))) = base.F32_demote_f64(aC)
	x = 1
	n = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = 0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bl&4 != 0 {
		goto R
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+(bp|x)<<2)))
	if ar == -1 {
		K = ao
		goto h
	}
	as = ar
S:
	y = as + aq
	bq = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bq != x {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if br != 0 {
		goto q
	}
	i = y
r:
	if i == 0 {
		N = x
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bs != 5 {
		goto T
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(i)))
	aD = bQ
U:
	*(*float32)(unsafe.Add(a, uint32(k+4))) = base.F32_demote_f64(aD)
	z = 2
	o = *(*int32)(unsafe.Add(a, uint32(v)))
	au = 0
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bu&4 != 0 {
		goto V
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	by = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+(by|z)<<2)))
	if ax == -1 {
		L = au
		goto i
	}
	ay = ax
W:
	A = ay + aw
	bz = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bz != z {
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if bA != 0 {
		goto s
	}
	j = A
t:
	if j == 0 {
		N = z
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bB != 5 {
		goto X
	}
	bS = *(*float64)(unsafe.Add(a, uint32(j)))
	aE = bS
Y:
	*(*float32)(unsafe.Add(a, uint32(k+8))) = base.F32_demote_f64(aE)
n:
	aA = d + 1
	if aA != 3 {
		d = aA
		k = k + 12
		goto I
	}
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(P)<<1) {
		goto Z
	}
	aF = base.F32_demote_f64(P)
	if base.F32_eq(aF, float32(0)) != 0 {
		goto aa
	}
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(R)<<1) {
		goto ab
	}
	bG = Fn1980(m, a3, b+32, aF, base.F32_demote_f64(R))
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto ac
	}
	aB = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aB
	goto b
f:
	e = I
	goto m
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(d) < uint32(a5) {
		goto ae
	}
af:
	e = 0
	goto m
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aa = a6 + d<<4
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if a7 != 0 {
		I = aa
		goto f
	}
	goto af
ag:
	I = Z
	goto f
l:
	ae = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ae != -1 {
		ad = ae
		goto K
	}
	goto ag
L:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	v = ag + 8
	ah = bb
	goto M
g:
	h = J
	goto p
N:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(g) < uint32(bd) {
		goto ah
	}
ai:
	h = 0
	goto p
ah:
	be = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = be + 0
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if bf != 0 {
		J = aj
		goto g
	}
	goto ai
aj:
	J = g
	goto g
o:
	an = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if an != -1 {
		am = an
		goto O
	}
	goto aj
P:
	bN = *(*float64)(unsafe.Add(a, uint32(h)))
	aC = bN
	goto Q
h:
	i = K
	goto r
R:
	bm = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(x) < uint32(bm) {
		goto ak
	}
al:
	i = 0
	goto r
ak:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ap = bn + 16
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if bo != 0 {
		K = ap
		goto h
	}
	goto al
am:
	K = ao
	goto h
q:
	at = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if at != -1 {
		as = at
		goto S
	}
	goto am
T:
	bP = Fn11645(m, i)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aD = bP
	goto U
i:
	j = L
	goto t
V:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(z) < uint32(bv) {
		goto an
	}
ao:
	j = 0
	goto t
an:
	bw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	av = bw + 32
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if bx != 0 {
		L = av
		goto i
	}
	goto ao
ap:
	L = au
	goto i
s:
	az = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if az != -1 {
		ay = az
		goto W
	}
	goto ap
X:
	bR = Fn11645(m, j)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aE = bR
	goto Y
Z:
	Fn9533(m, 3, 8787181, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
aa:
	Fn9533(m, 3, 9211951, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
ab:
	Fn9533(m, 4, 8787181, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
ac:
	aB = 3
	goto ad
}
func Fn1977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, af, b, ag, ah, ai, G, aj, e, H, g, d, ak, al, am, an int32
	var ao, I, o, x, p, l, i, q, j, ap, J, K, L, n, N, aq int32
	var ar, O, as, y, P, Q, r, s, t, R, z, A, u, B, C, at int32
	var au, D, S, T, U, V, v, W, X, av, aw, Y, Z, E, ax, aa int32
	var ay, F, az, ab, w, ac, aA, aB, aC, aD, aE, aF, aG, ad, aH, aI int32
	var ae, aJ, h, f, aK, c int32
	k = 0
	af = m.G0
	b = af - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	ag = int32(*(*int16)(unsafe.Add(a, uint32(l2)+20)))
	ah = base.I32_div_s(int32(8), ag)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if ai != 0 {
		c = 1
		goto a
	}
	G = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aj <= G {
		c = G
		goto a
	}
	e = base.I32_extend16_s(ah)
	H = l0 + 3088
	g = k
	d = k
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g <= ak {
		goto f
	}
g:
	c = 0
a:
	m.G0 = b + 16
	return c
f:
	al = Fn2047(m, b+8, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		goto h
	}
	an = Fn2047(m, b+4, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	o = I + (d ^ -1)
	if o < 0 {
		goto j
	}
	if I <= o {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 3 <= R {
		goto m
	}
	switch R {
	case 0:
		goto n
	case 1:
		c = 0
		goto a
	case 2:
		goto o
	default:
		h = g
		f = d
	}
c:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if f < aK {
		g = h
		d = f
		goto e
	}
	goto g
b:
	return 0
h:
	c = 1
	goto a
i:
	c = 1
	goto a
j:
	c = 1
	goto a
k:
	c = 1
	goto a
l:
	if x <= 0 {
		h = g
		f = d
		goto c
	}
	p = x
	l = g
	i = 0
p:
	if e <= 0 {
		r = p
		s = l
		t = i
		goto d
	}
	if p <= i {
		r = p
		s = l
		t = i
		goto d
	}
	q = 1
	j = q
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = -1
	K = int32(*(*int16)(unsafe.Add(a, uint32(l2)+20)))
	L = 8 - j*K
	n = ap & (int32(int64(J<<(uint(K)%32))^int64(J)) << (uint(L) % 32)) >> (uint(L) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	N = j + l - 1
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq <= N {
		c = q
		goto a
	}
	if n < 0 {
		c = q
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ar <= n {
		c = q
		goto a
	}
	O = H + n<<2
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	if as != 0 {
		goto r
	}
s:
	Fn2115(m, l0, N, o, n)
	a = m.M
	y = j + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j < e {
		goto t
	}
u:
	Q = 1
	r = P
	s = l + y - Q
	t = i + y - Q
d:
	if t < r {
		p = r
		l = s
		i = t
		goto p
	}
	h = s
	f = d
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	goto s
t:
	if j+i < P {
		j = y
		goto q
	}
	goto u
m:
	z = 0
	A = z
	u = g
	B = z
	C = z
v:
	at = Fn2047(m, b+12, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at == 0 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = D - C
	if S < e {
		goto x
	}
	T = e
y:
	if 0 < T {
		goto z
	}
	ab = D
	w = u
A:
	ac = e + C
	if ac < ab {
		A = A + 1
		u = w
		B = B - e
		C = ac
		goto v
	}
	if A&1 != 0 {
		h = w
		f = d
		goto c
	}
	aA = Fn2047(m, b+12, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA != 0 {
		h = w
		f = d
		goto c
	}
	c = 1
	goto a
w:
	c = 1
	goto a
x:
	T = S
	goto y
z:
	U = D + B
	if U < e {
		goto B
	}
	V = e
C:
	v = 0
D:
	W = 1
	X = v + u
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av <= X {
		c = W
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l2)+20)))
	Z = -1
	E = aw >> (uint(8-Y*(v+1)) % 32) & int32(int64(Z<<(uint(Y)%32))^int64(Z))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ax <= E {
		c = W
		goto a
	}
	aa = H + E<<2
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ay != 0 {
		goto E
	}
F:
	Fn2115(m, l0, X, o, E)
	a = m.M
	F = v + 1
	if V != F {
		v = F
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = az
	w = F + u
	goto A
B:
	V = U
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto F
o:
	aC = Fn2047(m, b+8, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC == 0 {
		goto G
	}
	aE = Fn2047(m, b+4, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = aG + g
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH < ad {
		goto I
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = aI + d
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aJ <= ae {
		c = 1
		goto a
	}
	h = ad
	f = ae
	goto c
n:
	h = 0
	f = d + 1
	goto c
G:
	c = 1
	goto a
H:
	c = 1
	goto a
I:
	c = 1
	goto a
}
func Fn2179(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, w, x, c, y, d, z, A, B, N, C, O, P, Q, e int32
	var D, R, S, j, T, U, E, F, n, G, k, H, o, V, l, p int32
	var W, X, q, I, J, Y, f, r, g, s, h, t, Z, u, v, aa int32
	var ab, ac, K, ad, i, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB int64
	L = m.G0
	b = L - 16
	m.G0 = b
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+32))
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
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = N + int32(uint32(d)>>29) + base.B2i32(uint32(B) < uint32(A))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	O = int32(uint32(C) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	Q = P<<(uint(z)%32)&56 | C<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(Q)
	e = 128 - c
	if uint32(e) <= uint32(d) {
		goto d
	}
	n = 0
	G = c
e:
	k = l1 + 40
	H = d - n
	if H != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = o + 80
	V = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = V + base.B2i32(4294967215 < uint32(o))
	l = int32(uint32(o)>>3) & 127
	if 118 <= uint32(l) {
		goto h
	}
	q = 0
	I = l
i:
	J = 10 - q
	if J != 0 {
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	r = 63
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	s = 520192
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = 4032
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y + (f&r | (g&s | h&t))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = 33030144
	v = -33554432
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = Z + int32(uint32(f&s|(h&u|g&v))>>12)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aa + int32(uint32(f&t|(h&s|g&u))>>6)
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab + base.I32_rotl(f&v|(h&r|g&t), int32(7))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = ac + base.I32_rotl(f&u|(h&v|g&r), int32(13))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 8
	ae = int32(uint32(ad) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ae)
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = int32(uint32(ai) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(aj)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = int32(uint32(an) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(ao)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = int32(uint32(as) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(at)
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = int32(uint32(ax) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ay)
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aA)
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = b + 16
	return
b:
	y = w
	goto c
d:
	D = l1 + 40
	if e != 0 {
		goto l
	}
m:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[R].(func(*base.Module, int32, int32))(m, l1, D)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if uint32(c^255) < uint32(d) {
		goto n
	}
	F = e
o:
	n = F
	G = 0
	goto e
l:
	base.MemoryCopy(m, D+c, int32(20764544), e)
	goto m
a:
	return
n:
	j = e
p:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[T].(func(*base.Module, int32, int32))(m, l1, j+20764544)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	E = j + 128
	if uint32(j+255) < uint32(d) {
		j = E
		goto p
	}
	F = E
	goto o
f:
	base.MemoryCopy(m, G+k, n+20764544, H)
	goto g
h:
	p = 128 - l
	if p != 0 {
		goto q
	}
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[W].(func(*base.Module, int32, int32))(m, l1, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = p
	I = 0
	goto i
q:
	base.MemoryCopy(m, l+k, b+6, p)
	goto r
j:
	base.MemoryCopy(m, I+k, b+6+q, J)
	goto k
}
func Fn2518(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, ad, b, ae, af, B, ag, C, ah, p, ai, aj, D, E, ak, F int32
	var G, H, I, al, q, am, an, ao, ap, aq, ar, d, as, c, r, e int32
	var f, g, J, at, au, i, av, j, K, aw, L, ax, ay, N, O, az int32
	var aA, aB, P, s, aC, Q, k, aD, R, t, aE, S, l, u, T, aF int32
	var v, U, V, W, w, X, n, aG, Y, Z, o, x, y, aH, aI, z int32
	var aJ, aK, aa, aL, aM, aN, ab, aO, aP, aQ, aR, aS, ac, A, aT, aU int32
	var aV, aW int32
	_, _, _, _, _, _, _ = an, ax, az, aH, aJ, aT, aV
	h = 0
	ad = m.G0
	b = ad - 144
	m.G0 = b
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	Fn2371(m, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ag != B {
		goto g
	}
	p = l0 + 48
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai == 6 {
		goto h
	}
	D = 1
	E = Fn9542(m, p, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if E != 0 {
		q = E
		goto b
	}
	F = p
	G = 9
	H = D
	I = 4
i:
	Fn9525(m, G, H, 0, I, F)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	aV = Fn26647(m, b+80)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		m.G0 = b + 144
		return
	}
a:
	return
b:
	am = *(*int32)(unsafe.Add(a, uint32(q)+12))
	an = Fn2390(m, b+80, q+16, am, b+76)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, _consts[7])) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < aq {
		goto j
	}
	d = b + 12
	as = m.G0
	c = as - 3488
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = 23894040
	r = -3200
k:
	e = c + 276 + r
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(e+3464))) = uint16(f)
	g = 24307284
	*(*int32)(unsafe.Add(a, uint32(e+3460))) = g
	*(*uint16)(unsafe.Add(a, uint32(e+3400))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e+3396))) = g
	*(*uint16)(unsafe.Add(a, uint32(e+3336))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e+3332))) = g
	*(*uint16)(unsafe.Add(a, uint32(e+3272))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e+3268))) = g
	*(*uint16)(unsafe.Add(a, uint32(e+3208))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e+3204))) = g
	J = r + 320
	if J != 0 {
		r = J
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+3480)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 23894060
	base.MemoryFill(m, c+68, int32(0), int32(65))
	Fn23133(m, c+136, b+80, c+276, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = m.G0
	i = au - 16
	m.G0 = i
	av = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	j = 0
l:
	K = int32(*(*int8)(unsafe.Add(a, uint32(j+(c+116)))))
	if 0 < K {
		goto m
	}
n:
	O = j + 1
	if O != 16 {
		j = O
		goto l
	}
	az = Fn26653(m, d, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if aB == 0 {
		goto d
	}
	P = 97
	s = 0
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if Q < s {
		goto o
	}
	k = Q >> 5
p:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if R&2 != 0 {
		goto q
	}
	t = aD
r:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = base.I32_extend16_s(R)
	if S < 0 {
		goto s
	}
	l = S >> 5
t:
	if s < l {
		goto u
	}
	u = l
v:
	T = 0
	aF = m.G0
	v = aF - 16
	m.G0 = v
	*(*uint16)(unsafe.Add(a, uint32(v)+14)) = uint16(P)
	U = l - u
	if k < U {
		goto w
	}
	V = U
x:
	W = 0
	if W <= k {
		goto y
	}
	w = W
z:
	if w <= 0 {
		o = T
		goto e
	}
	X = w << 1
	n = t + u<<1
A:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if P == aG {
		goto B
	}
	Y = 2
	Z = X - Y
	if Z != 0 {
		X = Z
		n = n + Y
		goto A
	}
	o = T
e:
	m.G0 = v + 16
	if o != 0 {
		goto C
	}
	x = -1
D:
	if x < 0 {
		goto d
	}
	y = 0
	aH = Fn26644(m, d, x, 1, y, y, y)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
d:
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = 23894040
	z = 3140
E:
	aJ = Fn26647(m, c+276+z)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aa = z + -64
	if aa != -60 {
		z = aa
		goto E
	}
	m.G0 = c + 3488
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, _consts[7])) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < aM {
		goto F
	}
	ab = Fn2391(m, b+12, b+76)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, _consts[7])) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < aQ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if aS&64 != 0 {
		goto H
	}
	ac = 262
I:
	A = ac
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	aT = Fn26647(m, b+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
g:
	C = 1
	Fn9524(m, C, C)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	F = h
	G = B
	H = h
	I = 0
	goto i
h:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aj
	goto b
j:
	Fn2372(m, 0, 8757315)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
m:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(j+(c+100)))))
	L = K
J:
	*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(aw)
	ax = Fn26628(m, d, i+14, 0, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = L - 1
	if N != 0 {
		L = N
		goto J
	}
	goto n
o:
	k = aC
	goto p
q:
	t = b + 18
	goto r
s:
	l = aE
	goto t
u:
	u = s
	goto v
w:
	V = k
	goto x
y:
	w = V
	goto z
B:
	o = n
	goto e
C:
	x = (o - t) >> 1
	goto D
F:
	Fn2372(m, 0, 8642824)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	A = 2
	goto f
G:
	Fn2372(m, 0, 9163862)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	A = 2
	goto f
H:
	ac = 6
	goto I
}
func Fn2665(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, K, b, L, N, O, P, s, Q, R, S, c, d, T, h, i int32
	var t, U, u, V, W, X, Y, Z, aa, v, ab, ac, e, j, k, w int32
	var x, ad, ae, af, y, ag, z, A, B, C, l, D, ah, E, f, ai int32
	var aj, ak, al, am, F, an, n, ao, ap, aq, ar, as, at, au, o, av int32
	var p, aw, ax, ay, az, aA, aB, aC, aD, aE, G, aF, aG, q, aH, aI int32
	var aJ, aK, aL, aM, aN, r, H, aO, aP, aQ, aR, aS, I, aT, aU int32
	var aV, aW float64
	var aX, J int64
	_, _, _, _ = aq, ay, aJ, aT
	g = 0
	K = m.G0
	b = K - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	Fn2371(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 120
	if O == 8 {
		goto i
	}
	s = 0
j:
	Q = Fn9561(m, N, s, 8701606, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(S)))
	d = c - 16
	Fn2371(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = c - 8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto l
	}
	Z = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 23895588
	switch u - 1 {
	case 0:
		goto f
	case 1:
		goto m
	case 2:
		goto g
	case 3:
		goto n
	default:
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aa == 8 {
		goto o
	}
	v = 3
p:
	Fn9533(m, v, 8470271, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	aT = Fn26647(m, b+52)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
e:
	m.G0 = b + 128
	return
a:
	return
i:
	s = l0 + 16
	goto j
k:
	t = 0
	Fn11869(m, t, 8597536, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
d:
	r = c - 12
	H = Fn2391(m, b+52, r)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, _consts[7])) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 < aQ {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	aS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if aS&64 != 0 {
		goto r
	}
	I = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	goto b
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11632(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	q = c - 12
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+48))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, G, aG, b+52, b+36, q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, _consts[7])) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if aM <= 0 {
		goto d
	}
	Fn2379(m, d, 8925360)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)+124))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if av == 5 {
		goto t
	}
	aX = int64(*(*int32)(unsafe.Add(a, uint32(o))))
	J = aX
u:
	p = c - 12
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+60))
	ay = m.T0[ax].(func(*base.Module, int32, int64, int32, int32, int32) int32)(m, i, J, b+52, b+36, p)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, _consts[7])) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if aB <= 0 {
		goto d
	}
	Fn2379(m, d, 8925360)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	al = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11634(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aV = *(*float64)(unsafe.Add(a, uint32(an)))
	n = c - 12
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	aq = m.T0[ap].(func(*base.Module, int32, float64, int32, int32, int32) int32)(m, F, aV, b+52, b+36, n)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, _consts[7])) = as
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if at <= 0 {
		goto d
	}
	Fn2379(m, d, 8925360)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+124))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if W != 4 {
		*(*int32)(unsafe.Add(a, uint32(b)+120)) = 3
		Y = 2
		*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(Y)
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24307284
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967295
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 23895588
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	X = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 23895588
	goto f
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ac == 8 {
		goto v
	}
	Fn9533(m, 3, 8939918, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
o:
	v = 2
	goto p
v:
	e = b + 32
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	if j == 0 {
		goto w
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if w != 1 {
		goto x
	}
	C = k
y:
	l = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if e != 0 {
		goto z
	}
A:
	if l == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = ah + 16
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	Fn9533(m, 2, 8941022, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
h:
	E = 9355702
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	f = E
	goto c
w:
	if e != 0 {
		goto h
	}
	f = 9355702
	goto c
C:
	if e != 0 {
		goto h
	}
	f = 9355702
	goto c
x:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x)+24)))
	if ad&252 == 204 {
		goto D
	}
	z = k
	A = w
E:
	B = 1
	if uint32(B) < uint32((A-B)&255) {
		goto C
	}
	C = z
	goto y
D:
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	af = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = *(*int32)(unsafe.Add(a, uint32(ae+af<<2)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = y
	A = ag
	goto E
z:
	if l != 0 {
		goto F
	}
	D = 9355702
G:
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	goto A
F:
	D = 9158084
	goto G
B:
	f = 9355702
	goto c
t:
	aW = *(*float64)(unsafe.Add(a, uint32(o)))
	J = base.I64_trunc_sat_f64_s(aW)
	goto u
q:
	Fn2379(m, d, 9163862)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	I = 6
	goto s
}
func Fn3198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, j, w, x, X, Y, J, Z, K, aa, ab, ac, L, ad, d int32
	var N, O, k, l, y, z, e, P, A, n, B, o, Q, C, D, ae int32
	var R, p, E, S, F, af, T, U, ag, G, V, b, g, q, h, r int32
	var s, ah, t, W, u, v, H, I, ai, i int32
	c = l0 + 40
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if f != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	d = ad
k:
	if 0 <= base.I32_extend8_s(d) {
		goto l
	}
	N = d & 255
	if N == 128 {
		goto m
	}
	if N == 255 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O != l2 {
		k = O
		l = d
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
	return 3145727
a:
	return i
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
	U = 2097151
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	G = 255
	V = ag + (S&G*12600 + E&G*1260 + F&G*10)
	b = V - 1687218
	if 1237575 < uint32(b) {
		i = U
		goto a
	}
	if uint32(V-1726637) < 149581 {
		i = U
		goto a
	}
	if b == 7457 {
		goto o
	}
	g = 207
	q = 0
p:
	h = int32(uint32(g-q)>>1) + q
	r = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[11])))
	if uint32(r) < uint32(b) {
		goto q
	}
	if uint32(r) <= uint32(b) {
		goto b
	}
	t = h - 1
	if t == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(t<<3)+uint32(_consts[11])))
	if uint32(W) <= uint32(b) {
		H = t
		I = W
		goto e
	}
	u = t
	v = q
f:
	if uint32(v) < uint32(u) {
		g = u
		q = v
		goto p
	}
	H = h
	I = r
e:
	ai = *(*int32)(unsafe.Add(a, uint32(H<<3)+uint32(_consts[12])))
	i = ai + (b - I)
	goto a
c:
	return 2097151
g:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 245 < uint32((af-58)&255) {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(E)
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(T)
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(R)
	return 3145727
i:
	Q = 1
	C = o + Q
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((D+Q)&255) <= 129 {
		goto r
	}
	if l2 != C {
		p = C
		E = n
		S = B
		F = D
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(n)
	R = B
	goto h
d:
	y = k + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	e = base.I32_extend8_s(z)
	if uint32((z-58)&255) <= 245 {
		goto s
	}
	if l2 != y {
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(e)
	R = l
	goto h
j:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if w != 0 {
		goto u
	}
	if j != 0 {
		goto v
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(K)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aa == K {
		goto w
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ac)
	d = f
	goto k
u:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if X != x {
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
		return j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = Y
	E = j
	S = f
	F = w
	goto g
v:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(J)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(J)
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = j
	B = f
	o = Z
	goto i
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = ab
	l = f
	goto d
l:
	return d & 255
m:
	return 8364
s:
	if -1 <= e {
		goto x
	}
y:
	if uint32(e) < 127 {
		goto z
	}
	P = -260
A:
	A = *(*int32)(unsafe.Add(a, uint32(l&255*760+P+z<<2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	if A != 2097151 {
		i = A
		goto a
	}
B:
	if e < 0 {
		i = 2097151
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	return 2097151
x:
	if 62 < uint32((e+-64)&255) {
		goto B
	}
	goto y
z:
	P = -256
	goto A
t:
	n = e
	B = l
	o = y
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(n)
	return 2097151
o:
	return 59335
C:
	H = h
	I = r
	goto e
b:
	goto C
q:
	s = h + 1
	if uint32(g) <= uint32(s) {
		u = g
		v = s
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s<<3)+uint32(_consts[11])))
	if uint32(b) < uint32(ah) {
		goto b
	}
	u = g
	v = s
	goto f
}
func Fn3514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, aA, x, y, h, aB, i, z, j, A, B, aC, C, D, c, aD int32
	var aE, E, F, aF, G, H, I, k, aG, l, J, n, K, L, aH, N int32
	var O, aI, d, aJ, aK, P, Q, aL, R, S, T, o, aM, p, U, q int32
	var V, W, aN, X, Y, Z, r, aO, s, aa, t, ab, ac, aP, ad, ae int32
	var e, aQ, aR, af, ag, aS, ah, ai, aj, ak, g, aT, aU, al, am, aV int32
	var an, aW, aX, aY, ao, aZ, a0, a1, a2, ap, aq, u, a3, v, ar, w int32
	var as, at, a4, au, av, a5, f, a6, a7, aw, ax, a8, ay, az, a9, ba int32
	var bb int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aA&1 != 0 {
		goto r
	}
	aj = b - 179
	if 10 < uint32(aj) {
		goto d
	}
	ak = int32(1) << (uint(aj) % 32)
	if ak&1185 != 0 {
		goto e
	}
	if ak&66 == 0 {
		goto d
	}
s:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(aT+aU<<2-4)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	switch am - 181 {
	case 0, 8:
		goto t
	case 1, 2, 3, 4, 5, 6, 7:
		goto f
	default:
	}
	if am != 101 {
		goto f
	}
t:
	aV = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if aV == 2 {
		goto u
	}
f:
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if an == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = an - 1
v:
	goto s
c:
	ba = Fn3517(m, l0, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	return ba
b:
	Fn3467(m, l0, l1, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	return 1
g:
	if b != 101 {
		goto c
	}
	goto b
r:
	switch b - 178 {
	case 0:
		goto w
	case 1, 6, 8:
		goto x
	case 2, 7:
		goto b
	case 3, 4, 5, 9, 10:
		goto c
	case 11:
		goto y
	default:
	}
	x = b - 31
	if !(uint32(x) <= 10) {
		goto g
	}
	if int32(1)<<(uint(x)%32)&1553 == 0 {
		goto g
	}
	goto b
x:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if o == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	p = aM + o<<2 - 4
	U = o
z:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	W = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if base.B2i32(b == W)&base.B2i32(V == 2) != 0 {
		Y = q
		goto A
	}
	aN = Fn3350(m, W, V, 64)
	a = m.M
	if aN != 0 {
		goto h
	}
	X = U - 1
	if X != 0 {
		p = p - 4
		U = X
		goto z
	}
h:
	Y = 0
A:
	if Y == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if r == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	s = aO + r<<2 - 4
	aa = r
B:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	ab = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if base.B2i32(189 == ac)&base.B2i32(ab == 2) != 0 {
		ae = t
		goto C
	}
	aP = Fn3350(m, ac, ab, 64)
	a = m.M
	if aP != 0 {
		goto i
	}
	ad = aa - 1
	if ad != 0 {
		s = s - 4
		aa = ad
		goto B
	}
i:
	ae = 0
C:
	if ae == 0 {
		goto D
	}
E:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(aQ+aR<<2-4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	switch ag - 181 {
	case 0, 8:
		goto F
	case 1, 2, 3, 4, 5, 6, 7:
		goto j
	default:
	}
	if ag != 101 {
		goto j
	}
F:
	aS = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if aS == 2 {
		goto G
	}
j:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ah == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah - 1
H:
	goto E
w:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if k == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	l = aG + k<<2 - 4
	J = k
I:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(n)+12))
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if base.B2i32(189 == L)&base.B2i32(K == 2) != 0 {
		O = n
		goto J
	}
	aH = Fn3350(m, L, K, 64)
	a = m.M
	if aH != 0 {
		goto k
	}
	N = J - 1
	if N != 0 {
		l = l - 4
		J = N
		goto I
	}
k:
	O = 0
J:
	if O == 0 {
		goto K
	}
L:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(aJ+aK<<2-4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	switch Q - 181 {
	case 0, 8:
		goto M
	case 1, 2, 3, 4, 5, 6, 7:
		goto l
	default:
	}
	if Q != 101 {
		goto l
	}
M:
	aL = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if aL == 2 {
		goto N
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if R == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R - 1
O:
	goto L
y:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if h == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	i = aB + h<<2 - 4
	z = h
P:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if base.B2i32(189 == B)&base.B2i32(A == 2) != 0 {
		D = j
		goto Q
	}
	aC = Fn3350(m, B, A, 64)
	a = m.M
	if aC != 0 {
		goto m
	}
	C = z - 1
	if C != 0 {
		i = i - 4
		z = C
		goto P
	}
m:
	D = 0
Q:
	if D == 0 {
		goto b
	}
R:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(aD+aE<<2-4)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	switch F - 181 {
	case 0, 8:
		goto S
	case 1, 2, 3, 4, 5, 6, 7:
		goto n
	default:
	}
	if F != 101 {
		goto n
	}
S:
	aF = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aF == 2 {
		goto T
	}
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G - 1
U:
	goto R
T:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H - 1
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
	return 1
K:
	Fn3467(m, l0, l1, 0)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		return 1
	}
a:
	return 0
N:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S - 1
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
	return 0
D:
	return 1
G:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ai == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai - 1
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
	return 0
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if u == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	v = a3 + u<<2 - 4
	ar = u
Y:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if base.B2i32(189 == at)&base.B2i32(as == 2) != 0 {
		av = w
		goto Z
	}
	a4 = Fn3350(m, at, as, 64)
	a = m.M
	if a4 != 0 {
		goto o
	}
	au = ar - 1
	if au != 0 {
		v = v - 4
		ar = au
		goto Y
	}
o:
	av = 0
Z:
	if av == 0 {
		goto aa
	}
ab:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(a6+a7<<2-4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	switch ax - 181 {
	case 0, 8:
		goto ac
	case 1, 2, 3, 4, 5, 6, 7:
		goto p
	default:
	}
	if ax != 101 {
		goto p
	}
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if a8 == 2 {
		goto ad
	}
p:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ay == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay - 1
ae:
	goto ab
d:
	ap = b - 35
	if 6 < uint32(ap) {
		goto c
	}
	if int32(1)<<(uint(ap)%32)&97 == 0 {
		goto c
	}
	goto e
u:
	aW = Fn3470(m, l0, l1, 2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2609
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = Fn2951(m, aY, 25538056)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ao
	if ao == 0 {
		return 1
	}
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a0 == 0 {
		goto ah
	}
ai:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a2)+144)) = 3
	return 1
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto ai
aa:
	Fn3467(m, l0, l1, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	return 1
ad:
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if az == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az - 1
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
	return 0
	goto q
}
func Fn3655(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, ab, b, g, ac, r, ad, ae, x, y, af, z, c, A, ag, B int32
	var C, ah, ai, D, s, h, aj, i, j, k, l, ak, E, al, am, an int32
	var ao, ap, aq, ar, F, G, H, as, at, au, I, av, J, t, K, L int32
	var aw, ax, n, N, o, ay, p, az, O, P, Q, aA, aB, R, aC, aD int32
	var aE, aF, aG, S, aH, u, aI, T, aJ, aK, aL, U, aM, aN, V, v int32
	var aO, W, d, w, aP, aQ, X, aR, aS, aT, Y, aU, Z, e, f, aV int32
	var aa, aW int32
	q = 0
	ab = m.G0
	b = ab - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g) <= 2 {
		goto g
	}
	r = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 6 {
		goto h
	}
	x = 1
	y = Fn9542(m, r, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if y != 0 {
		z = y
		goto d
	}
	i = r
	j = 9
	k = x
	l = 4
c:
	Fn9525(m, j, k, 0, l, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
i:
	E = Fn3616(m, z, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	if h != 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aq = Fn3610(m, s+16, ap, b+8, b+12, 0, 2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == -1 {
		goto b
	}
	F = 1
k:
	G = l0 + 80
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch H {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	J = g - 2
	t = G
	K = 0
	L = J
n:
	aw = Fn3656(m, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	n = aw + K
	N = L - 1
	if N != 0 {
		t = t + 16
		K = n
		L = N
		goto n
	}
	o = Fn9493(m, n, 4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	p = Fn9493(m, n, 4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	O = l0 - -64
	P = J
o:
	Q = O + 16
	aA = Fn3657(m, Q, o, p, b+4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn9438(m, o)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn9438(m, p)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
	if aG != 0 {
		goto e
	}
	S = 0
	Fn8924(m, S, 2, 8552228, S)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	Fn9524(m, 3, -1)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		i = q
		j = 1
		k = q
		l = 0
		goto c
	}
a:
	return
d:
	c = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A != 6 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ai
r:
	s = D
	h = 0
s:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aj&8 == 0 {
		goto i
	}
	i = c
	j = 10
	k = g
	l = 0
	goto c
h:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	z = ae
	goto d
q:
	if A == 7 {
		goto t
	}
	B = 2
	C = Fn9542(m, c, B)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if C != 0 {
		D = C
		goto r
	}
	i = c
	j = 9
	k = B
	l = 26
	goto c
t:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	s = q
	h = ag
	goto s
j:
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	an = Fn3609(m, h, b+8, b+12, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == -1 {
		goto b
	}
	F = base.B2i32(h != am)
	goto k
f:
	Fn9438(m, V)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	W = 2
	d = G
u:
	w = W + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if aP == 10 {
		goto v
	}
	X = d
w:
	aR = Fn3658(m, w, X, v, E)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, _consts[5]))
	if aT == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	V = I
	v = av
	goto f
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn9533(m, 2, 8762317, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
A:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	T = Fn3636(m, o, p, n, u, H, aI, F)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn9438(m, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn9438(m, p)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if T != 0 {
		V = u
		v = T
		goto f
	}
	U = 0
	Fn8924(m, U, 2, 8762082, U)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn9438(m, u)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto e
p:
	R = P - 1
	if R != 0 {
		O = Q
		P = R
		goto o
	}
	goto A
B:
	Z = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = Fn27955(m, Z)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	aa = f + 16
	if e != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(e+aa))) = uint8(aW)
	goto b
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	X = aQ + 8
	goto w
x:
	if w == g {
		goto B
	}
	W = w
	d = d + 16
	goto u
y:
	Y = 0
	Fn8924(m, Y, 2, 8552228, Y)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto z
C:
	base.MemoryCopy(m, aa, Z, e)
	goto D
}
func Fn3723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, y, h, b, c, i, j, g, q, D, u, z, r, n, A, B int32
	var v, w, k, x, C, d, l, o, e, f, p, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = t + y
	if y == 0 {
		goto h
	}
	if l3 == 0 {
		goto h
	}
	b = l2
	c = t
m:
	i = c + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j == 27 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	n = base.I32_extend8_s(j)
	A = (n - 33) & 255
	if 62 < uint32(A) {
		goto i
	}
	if r != 32 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 65344
	o = i
d:
	e = o
	f = b + 4
c:
	if uint32(h) <= uint32(e) {
		p = e
		s = f
		goto e
	}
	if uint32(f) < uint32(l2+l3<<2) {
		b = f
		c = e
		goto m
	}
	p = e
	s = f
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	*(*int32)(unsafe.Add(a, uint32(l1))) = h - p
	return (s - l2) >> 2
h:
	p = t
	s = l2
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	o = l
	goto d
f:
	if 0 <= n {
		goto o
	}
	if 62 < uint32((n+95)&255) {
		l = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 65216
	o = i
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	o = c + 2
	goto d
g:
	d = -1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	p = h
	s = b + 4
	goto e
p:
	l = c + 2
	goto b
n:
	if h-i < 2 {
		goto j
	}
	g = c + 3
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch D - 36 {
	case 0:
		goto q
	default:
		goto p
	case 4:
	}
	if q&247 == 66 {
		goto r
	}
	if q&255 != 73 {
		l = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 32
	e = g
	f = b
	goto c
q:
	if q&253 == 64 {
		goto s
	}
	if q&255 != 40 {
		l = g
		goto b
	}
	if uint32(h) <= uint32(g) {
		l = g
		goto b
	}
	u = c + 4
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if z&253 == 64 {
		goto t
	}
	if z != 63 {
		l = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 160
	e = u
	f = b
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 128
	e = g
	f = b
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 128
	e = u
	f = b
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	e = g
	f = b
	goto c
i:
	if r != 128 {
		goto u
	}
	if n < 33 {
		goto f
	}
v:
	if i == h {
		goto j
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 93 < uint32((B-33)&255) {
		d = -1
		goto a
	}
	v = j*94 + B
	if r == 128 {
		goto w
	}
	if 19 < uint32(A) {
		goto g
	}
	d = v + 54209
	goto a
u:
	if n < 33 {
		goto f
	}
	if r == 160 {
		goto v
	}
	goto f
w:
	w = v - 3135
	k = v - 3102
	if uint32(k) <= 170 {
		goto x
	}
	if uint32(k-1161) <= 93 {
		x = k<<1 + 22136222
		goto k
	}
	if 7840 < uint32(k) {
		goto y
	}
l:
	x = w<<1 + 22055104
k:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if C != 0 {
		d = C
		goto a
	}
	goto g
y:
	if 375 < uint32(k-8305) {
		goto g
	}
	x = k<<1 + 22122462
	goto k
x:
	switch w - 31 {
	case 0:
		d = 65340
		goto a
	case 1:
		goto z
	case 2:
		goto A
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		goto l
	case 29:
		goto B
	case 49:
		goto C
	case 50:
		goto D
	default:
	}
	if w != 137 {
		goto l
	}
	d = 65506
	goto a
D:
	d = 65505
	goto a
C:
	d = 65504
	goto a
B:
	d = 65293
	goto a
A:
	d = 8741
	goto a
z:
	d = 65374
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	o = i
	goto d
}
func Fn4173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, l, C, D, E, F, G, n, c, aV, H, aW, I, aX, J int32
	var aY, K, aZ, L, a0, N, a1, O, a2, P, a3, Q, a4, R, a5, S int32
	var a6, T, a7, U, a8, V, a9, W, ba, o, X, Y, Z, aa, ab, ac int32
	var ad, p, f, e, g, h, ae, b, af, ag, bb, ah, bc, ai, bd, aj int32
	var be, ak, bf, al, bg, am, bh, an, bi, ao, bj, ap, bk, aq, bl, ar int32
	var bm, as, bn, at, bo, au, bp, av, bq, i, q, aw, ax, j, r, s int32
	var k, ay, t, az, aA, aB, aC, aD, br, u, aE, aF, aG, v, w, d int32
	var aH, aI, bs, aJ, bt, aK, bu, aL, bv, aM, bw, aN, bx, aO, by, aP int32
	var bz, x, aQ, aR, y, z, aS, bA, bB, aT, aU int32
	A = int32(uint32(l0) >> 16)
	B = l0 & 65535
	if 5552 <= uint32(l2) {
		goto b
	}
	f = l1
	e = l2
	g = A
	h = B
c:
	if e != 0 {
		goto d
	}
	aT = g
	aU = h
e:
	return aT<<16 | aU
b:
	l = l1
	C = l2
	D = A
	E = B
f:
	F = D
	G = E
	n = -5552
g:
	c = l + n
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	H = G + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	I = H + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	J = I + aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	K = J + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	L = K + aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	N = L + a0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	O = N + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	P = O + a2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	Q = P + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	R = Q + a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	S = R + a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	T = S + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	U = T + a7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	V = U + a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	W = V + a9
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	o = W + ba
	X = H + F + I + J + K + L + N + O + P + Q + R + S + T + U + V + W + o
	Y = n + 16
	if Y != 0 {
		F = X
		G = o
		n = Y
		goto g
	}
	Z = 65521
	aa = base.I32_rem_u_s(X, Z)
	ab = base.I32_rem_u_s(o, Z)
	ac = 5552
	ad = l + ac
	p = C - ac
	if 5551 < uint32(p) {
		l = ad
		C = p
		D = aa
		E = ab
		goto f
	}
	f = ad
	e = p
	g = aa
	h = ab
	goto c
d:
	if uint32(e) < 16 {
		goto h
	}
	ae = f + e&8176
	b = f
	af = g
	ag = h
i:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ah = ag + bb
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	ai = ah + bc
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	aj = ai + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	ak = aj + be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	al = ak + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	am = al + bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	an = am + bh
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	ao = an + bi
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	ap = ao + bj
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	aq = ap + bk
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	ar = aq + bl
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	as = ar + bm
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	at = as + bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	au = at + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	av = au + bp
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	i = av + bq
	q = ah + af + ai + aj + ak + al + am + an + ao + ap + aq + ar + as + at + au + av + i
	aw = b + 16
	if aw != ae {
		b = aw
		af = q
		ag = i
		goto i
	}
	ax = e & 15
	if ax == 0 {
		y = q
		z = i
		goto a
	}
	j = ax
	r = q
	s = i
	k = ae
j:
	ay = j & 7
	if ay == 0 {
		goto k
	}
	t = k
	az = r
	aA = s
	aB = ay
l:
	aC = 1
	aD = t + aC
	br = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = aA + br
	aE = u + az
	aF = aB - aC
	if aF != 0 {
		t = aD
		az = aE
		aA = u
		aB = aF
		goto l
	}
	aG = aD
	v = aE
	w = u
m:
	if uint32(j) < 8 {
		y = v
		z = w
		goto a
	}
	d = aG
	aH = v
	aI = w
n:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aJ = aI + bs
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	aK = aJ + bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	aL = aK + bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	aM = aL + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aN = aM + bw
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aO = aN + bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aP = aO + by
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	x = aP + bz
	aQ = x + (aP + (aO + (aN + (aM + (aL + (aK + (aH + aJ)))))))
	aR = d + 8
	if aR != j+k {
		d = aR
		aH = aQ
		aI = x
		goto n
	}
	y = aQ
	z = x
a:
	aS = 65521
	bA = base.I32_rem_u_s(z, aS)
	bB = base.I32_rem_u_s(y, aS)
	aT = bB
	aU = bA
	goto e
h:
	j = e
	r = g
	s = h
	k = f
	goto j
k:
	aG = k
	v = r
	w = s
	goto m
}
func Fn4196(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, s, Q, t, R, S, b, e, u, T, v, U, V, h, W, f int32
	var X, w, Y, Z, p, i, aa, x, j, y, ab, z, ac, A, ad, k int32
	var ae, g, af, B, ag, ah, q, l, ai, C, n, D, aj, E, ak, F int32
	var al, c, G, am, H, an, ao, I, ap, J, K, o, L, N, aq, ar int32
	var r, O, P, as, at, au, av, aw, ax, ay, az int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(s) <= uint32(d) {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, _consts[32]))
	R = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if uint32(R) <= uint32(d) {
		goto i
	}
j:
	b = l2 + d
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(u) <= uint32(e) {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(a, _consts[32]))
	U = *(*int32)(unsafe.Add(a, uint32(v)+128))
	if uint32(U) <= uint32(e) {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + l2
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		goto c
	}
	if h&1 != 0 {
		goto o
	}
	j = h + l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if ab == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y | 64
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ac & -257
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ad & -33
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		goto d
	}
	if k&1 != 0 {
		goto r
	}
	n = k + l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if aj == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D | 64
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ak & -257
t:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = al & -33
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(G) <= uint32(c) {
		goto u
	}
v:
	H = *(*int32)(unsafe.Add(a, _consts[32]))
	an = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if uint32(an) <= uint32(c) {
		goto w
	}
x:
	I = c + l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	Fn4184(m, I, l1, l2, 3177, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if J != 0 {
		goto y
	}
z:
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if K == 0 {
		goto f
	}
	o = K + l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if L != 0 {
		goto A
	}
	r = o
B:
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if O == 0 {
		goto f
	}
	P = l2 + O
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = P
	Fn4186(m, P, l1, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	Fn4197(m, b+24, l1, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	return
C:
	Fn4236(m, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn12098(m, ay, -1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn4236(m, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn12098(m, av, -1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(d) <= uint32(s+Q) {
		goto b
	}
	goto h
i:
	S = *(*int32)(unsafe.Add(a, uint32(t)+132))
	if uint32(d) < uint32(S) {
		goto b
	}
	goto j
k:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(e) <= uint32(u+T) {
		goto b
	}
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(v)+132))
	if uint32(e) < uint32(V) {
		goto b
	}
	goto n
o:
	W = *(*int32)(unsafe.Add(a, _consts[34]))
	f = W + h&-2
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if X != 0 {
		goto E
	}
	w = Fn4238(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if f == w {
		goto F
	}
	x = w
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	goto c
a:
	return
F:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p = Z + 17
	i = Fn4222(m, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if i == 0 {
		goto D
	}
	if p != 0 {
		goto H
	}
I:
	*(*int64)(unsafe.Add(a, uint32(i))) = 2018634629121
	x = i
	goto G
H:
	base.MemoryCopy(m, i, f, p)
	goto I
p:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y | 320
	goto q
r:
	ae = *(*int32)(unsafe.Add(a, _consts[34]))
	g = ae + k&-2
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if af != 0 {
		goto J
	}
	B = Fn4238(m, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if g == B {
		goto K
	}
	C = B
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	goto d
K:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = ah + 17
	l = Fn4222(m, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if l == 0 {
		goto C
	}
	if q != 0 {
		goto M
	}
N:
	*(*int64)(unsafe.Add(a, uint32(l))) = 2018634629121
	C = l
	goto L
M:
	base.MemoryCopy(m, l, g, q)
	goto N
s:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D | 320
	goto t
u:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(c) <= uint32(G+am) {
		goto e
	}
	goto v
w:
	ao = *(*int32)(unsafe.Add(a, uint32(H)+132))
	if uint32(c) < uint32(ao) {
		goto e
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + l2
	goto z
A:
	N = l2 + L
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	Fn4186(m, N, l1, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = ar
	goto B
}
func Fn4473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, b, Z, aa, ab, ac, ad, c, ae, x, y, z, j, af, A, B int32
	var g, o, C, ag, ah, ai, D, aj, E, ak, F, G, k, al, am, H int32
	var p, f, an, ao, ap, aq, l, I, q, ar, J, r, as, at, au, av int32
	var d, h, aw, s, ax, ay, az, aA, e, t, n, aB, aC, K, aD, aE int32
	var aF, aG, aH, L, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, u, N int32
	var aS, aT, O, aU, P, aV, aW, aX, Q, aY, aZ, a0, R, a1, i, a2 int32
	var a3, S, a4, v, T, a5, U, w, a6, V, a7, a8, a9, W, ba, bb int32
	var X int32
	_ = aB
	Y = m.G0
	b = Y - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if Z&1 != 0 {
		goto l
	}
	ac = Fn9493(m, 1, 60)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = ac
m:
	ae = 56
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = Fn27941(m, x, 59, y)
	a = m.M
	if z != 0 {
		goto n
	}
o:
	B = 30
	if l1 == 0 {
		l = B
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = 2
	C = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ag&4 != 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E+(ak|o)<<2)))
	if F == -1 {
		p = C
		goto c
	}
	G = F
q:
	k = G + E
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if al != o {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if am != 0 {
		goto f
	}
	f = k
g:
	if f == 0 {
		l = B
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if an == 4 {
		goto r
	}
	ap = Fn11633(m, f, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = ap
b:
	I = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ar = Fn27963(m, q, 9155008)
	a = m.M
	if ar != 0 {
		goto s
	}
	J = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == J {
		d = J
		h = q
		goto h
	}
	as = Fn27955(m, r)
	a = m.M
	at = Fn7902(m, r, as, 9267670, 3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = at
	h = av
h:
	aw = Fn27963(m, h, 9155231)
	a = m.M
	if aw != 0 {
		e = I
		t = h
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		e = I
		t = h
		goto i
	}
	ax = Fn27955(m, s)
	a = m.M
	ay = Fn7902(m, s, ax, 9267670, 3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = ay
	t = aA
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aB = Fn11736(m, b+40, n, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if n != 0 {
		goto t
	}
u:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	Fn11740(m, b+40, 8949969, b+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if d != 0 {
		goto v
	}
w:
	if e != 0 {
		goto x
	}
y:
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(L+aI)+16)) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aL = Fn27050(m, aK+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aN&1 != 0 {
		goto z
	}
	aQ = Fn9462(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	u = aQ
A:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	N = 0
	Fn11252(m, u, N, N, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aT&1 != 0 {
		goto B
	}
C:
	if d == 0 {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aW&64 != 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aX - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto d
	}
	Fn9438(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
d:
	if e == 0 {
		goto e
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aZ&64 != 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	R = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto e
	}
	Fn9438(m, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i != 0 {
		goto D
	}
E:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T == v {
		goto F
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)+256))
	U = a5
G:
	if U == 0 {
		goto H
	}
	W = 0
	Fn4465(m, l0, W, 7, 9173541, W, 8978074, 1565)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22760804
	Fn4475(m, l0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	X = v
I:
	m.G0 = b + 48
	return X
l:
	aa = Fn9514(m, 1, 60)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		c = aa
		goto m
	}
a:
	return 0
n:
	j = z
J:
	af = 32
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(af)
	A = Fn27941(m, j, 59, x+y-j)
	a = m.M
	if A != 0 {
		j = A
		goto J
	}
	goto o
c:
	f = p
	goto g
p:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(o) < uint32(ah) {
		goto K
	}
L:
	f = 0
	goto g
K:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	D = ai + 32
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aj != 0 {
		p = D
		goto c
	}
	goto L
M:
	p = C
	goto c
f:
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if H != -1 {
		G = H
		goto q
	}
	goto M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	l = ao
	goto b
s:
	d = 0
	h = q
	goto h
t:
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aD = *(*int32)(unsafe.Add(a, uint32(K)+12))
	base.MemoryCopy(m, K+aD+16, t, n)
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn11740(m, b+40, 9268150, b+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn11740(m, b+40, 9268162, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto y
z:
	aO = Fn9436(m, 44)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	u = aO
	goto A
B:
	O = Fn9436(m, 44)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = O
	P = 0
	Fn11252(m, O, P, P, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto C
D:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a2&64 != 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	S = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto j
	}
	Fn9438(m, i)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto E
F:
	U = 1
	goto G
H:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w)+240)) = l0
	*(*int32)(unsafe.Add(a, uint32(w)+236)) = 3356
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	a6 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22760804
	V = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a7 | V
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	a9 = a8 | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(a9)
	X = V
	goto I
	goto k
}
func Fn4514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, O, b, i, o, P, Q, c, d, R, S, T, U, V, f, W int32
	var X, y, z, A, Y, Z, B, g, e, h, C, aa, ab, ac, j, s int32
	var ad, k, ae, af, ag, ah, ai, aj, l, ak, n, al, D, am, p, E int32
	var F, an, q, ao, ap, t, aq, ar, u, as, at, G, au, v, H, av int32
	var I, aw, ax, J, ay, az, aA, aB, aC, aD, aE, K, aF, aG, aH, aI int32
	var aJ, aK, aL, L, aM, aN, aO int32
	var aP, N, aQ, aR, w, aS int64
	var x, aT, aU float64
	r = 0
	O = m.G0
	b = O - 16
	m.G0 = b
	if l4 != 0 {
		goto i
	}
	i = r
j:
	o = i + l1
	if o != 0 {
		goto k
	}
	c = r
l:
	if l4 != 0 {
		goto m
	}
	g = r
n:
	if 0 < l1 {
		goto o
	}
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F)+6)))
	if an&4 == 0 {
		u = F
		goto g
	}
	q = Fn9469(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, q, ap, int32(156))
	t = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if aq&64 != 0 {
		u = q
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	u = q
g:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = 0
	Fn10032(m, u, as, at, b, o, c, G, G)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if c != 0 {
		goto q
	}
r:
	if l4 != 0 {
		goto s
	}
	J = 0
t:
	if J == 0 {
		goto u
	}
	if g == 0 {
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aJ == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11796(m, aK+8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
d:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aN == 0 {
		goto e
	}
	Fn11796(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
i:
	i = 2
	goto j
k:
	P = Fn9488(m, o, 16, 0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		c = P
		goto l
	}
a:
	return
m:
	d = Fn20015(m, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if d == 0 {
		goto v
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T != 0 {
		goto w
	}
	f = Fn9460(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	X = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = X
	aP = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aP
	y = 778
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	z = f
	A = y
x:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = Z + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	g = d
	goto n
v:
	Fn9438(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
w:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = U
	A = V
	goto x
o:
	e = l2
	h = c + i<<4
	C = l1
y:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+16)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab&63)+uint32(_consts[37]))))
	switch ac - 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	case 4:
		p = 1
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = Fn19985(m, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	l = Fn19986(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = Fn9485(m, l&-8+24)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	D = n + 16
	if l != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l+D))) = uint8(am)
	p = 262
f:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = p
	E = C - 1
	if E != 0 {
		e = e + 4
		h = h + 16
		C = E
		goto y
	}
	goto p
A:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = Fn19988(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(h))) = aT
	p = 5
	goto f
z:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	N = 0
	s = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if s&36 != 0 {
		goto D
	}
	if s&8 != 0 {
		goto E
	}
	if s&18 == 0 {
		w = N
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ad == 0 {
		w = N
		goto h
	}
	aR = Fn19868(m, j)
	a = m.M
	w = aR
h:
	k = base.I32_wrap_i64(w)
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	p = 4
	goto f
D:
	aQ = *(*int64)(unsafe.Add(a, uint32(j)))
	k = base.I32_wrap_i64(aQ)
	goto c
E:
	x = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(x, float64(-9.223372036854775e+18)) != 0 {
		goto F
	}
	if base.F64_gt(x, float64(9.223372036854775e+18)) != 0 {
		goto G
	}
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
	goto c
F:
	k = 0
	goto c
G:
	k = -1
	goto c
B:
	base.MemoryCopy(m, D, ah, l)
	goto C
q:
	if 0 < l1 {
		goto H
	}
I:
	if l4 != 0 {
		goto J
	}
K:
	Fn9438(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto r
H:
	v = c + i<<4
	H = i
L:
	Fn11796(m, v)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	I = H + 1
	if I < o {
		v = v + 16
		H = I
		goto L
	}
	goto I
J:
	Fn11796(m, c+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto K
s:
	J = l2
	goto t
u:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch ay {
	case 0:
		goto M
	case 1:
		goto N
	default:
	case 4:
		goto O
	case 5:
		goto P
	case 6:
		goto Q
	}
	aD = Fn11640(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
Q:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn20003(m, l3, K+16, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	if g == 0 {
		goto d
	}
	Fn11796(m, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto d
M:
	Fn20000(m, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
P:
	aU = *(*float64)(unsafe.Add(a, uint32(b)))
	Fn19999(m, l3, aU)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
N:
	Fn20002(m, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
O:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn20001(m, l3, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4627(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, c, A, aj, j, ak, k, d, al, am, l, an, B, ao, r, s int32
	var C, D, E, n, F, o, G, ap, t, aq, u, ar, as, at, au, H int32
	var av, aw, ax, v, ay, I, az, aA, J, aB, aC, K, aD, L, N, p int32
	var O, aE, w, aF, aG, x, P, g, Q, aH, h, b, aI, aJ, aK, R int32
	var aL, y, aM, aN, S, aO, aP, aQ, aR, aS, T int32
	var e, q, U, z, V, W, X, Y, Z, aa, f, ab, ac, ad, ae, af int64
	var ag, ah, i int64
	ai = m.G0
	c = ai - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A&-2 != 2 {
		goto i
	}
	k = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[38]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al == 8 {
		goto j
	}
	t = d
k:
	if t != 0 {
		goto l
	}
	Fn9525(m, 9, 1, 0, 18, k)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
i:
	Fn9524(m, 2, 3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = 0
	Fn9525(m, 1, j, j, j, j)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		goto b
	}
a:
	return
f:
	if A == 2 {
		goto g
	}
	v = l0 + 80
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ay == 4 {
		goto m
	}
	az = Fn9548(m, v, c+8, 3)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = aC
o:
	if uint32(K) < 3 {
		goto g
	}
	Fn9533(m, 3, 9119195, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
l:
	aw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fn9525(m, 3, 1, aw+16, 0, k)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
d:
	u = l0 - -64
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ar == 4 {
		goto p
	}
	at = Fn9548(m, u, c+12, 2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto f
	}
	H = 0
	Fn9525(m, 9, 2, H, H, u)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
j:
	if d == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if l == d {
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if an&1 != 0 {
		goto q
	}
	E = l
r:
	n = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(n == d)
	if n == d {
		o = F
		goto e
	}
	if n != 0 {
		E = n
		goto r
	}
	o = F
e:
	G = o
s:
	if G != 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[38]))
	t = ap
	goto k
q:
	B = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if B == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+288))
	r = ao
	s = B - 1
u:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = base.B2i32(C == d)
	if C == d {
		o = D
		goto e
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto u
	}
	o = D
	goto e
t:
	G = 0
	goto s
p:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	goto f
g:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	N = L - 8
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	if p == 0 {
		goto v
	}
	w = 0
	if p == w {
		x = w
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+256))
	if aF == 1 {
		x = w
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+468))
	x = aG
h:
	P = *(*int32)(unsafe.Add(a, uint32(L-4)))
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 90300 <= x {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = Fn27140(m, g, P, Q, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	T = aR
x:
	if 0 <= T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	K = I
	goto o
n:
	J = 0
	Fn9525(m, 9, 3, J, J, v)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
v:
	O = 0
	Fn11869(m, O, 8915453, O)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
w:
	e = base.I64_extend_i32_s(Q)
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = m.G0
	b = h + -64
	m.G0 = b
	q = -1
	aI = Fn27136(m, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI < 0 {
		i = q
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+608))
	R = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if R == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	U = 4294967300
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	z = 8
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = z
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e<<(uint(V)%64) | e&W<<(uint(X)%64) | (e&Y<<(uint(Z)%64) | e&aa<<(uint(z)%64)) | (int64(uint64(e)>>(uint(z)%64))&aa | int64(uint64(e)>>(uint(Z)%64))&Y | (int64(uint64(e)>>(uint(X)%64))&W | int64(uint64(e)>>(uint(V)%64))))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + -8
	y = Fn27110(m, g, R, h+-56, 8, h+-60, 0, h+-48, 3)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if y == 0 {
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)+28))
	S = aN
B:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27076(m, y)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if S != 1 {
		i = q
		goto c
	}
	if aO != 8 {
		i = q
		goto c
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ab = 56
	ac = 65280
	ad = 40
	ae = 16711680
	af = 24
	ag = 4278190080
	ah = 8
	i = f<<(uint(ab)%64) | f&ac<<(uint(ad)%64) | (f&ae<<(uint(af)%64) | f&ag<<(uint(ah)%64)) | (int64(uint64(f)>>(uint(ah)%64))&ag | int64(uint64(f)>>(uint(af)%64))&ae | (int64(uint64(f)>>(uint(ad)%64))&ac | int64(uint64(f)>>(uint(ab)%64))))
c:
	m.G0 = b - -64
	T = base.I32_wrap_i64(i)
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = 9180664
	Fn27161(m, g, 8565907, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	i = q
	goto c
A:
	S = 7
	goto B
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn4826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var z, al, i, k, am, an, ao, ap, aq, ar, A, B, as, C, D, at int32
	var e, E, au, F, f, l, n, o, G, H, I, p, J, q, K, L int32
	var N, O, av, g, P, aw, Q, h, r, s, t, R, S, T, u, U int32
	var v, V, W, X, Y, Z, b, aa, ab, ac, ad, ae, ax, ay, af, az int32
	var aA, ag, ah, aB, w, ai, c, d, x, aj, y, aC, aD, j, ak int32
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	if uint32(l1) < 2 {
		j = -1
		goto c
	}
	Fn4829(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto g
	}
	i = Fn27941(m, l0, 47, l1)
	a = m.M
	if i == 0 {
		goto d
	}
	if l0 == i {
		goto d
	}
	k = i - l0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i-1))))
	if am != 58 {
		goto h
	}
	if uint32(l1-1) <= uint32(k) {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if an != 47 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = -2
	return -1
j:
	ak = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = ak
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	return ak
e:
	return -1
c:
	return j
g:
	return 0
d:
	ar = *(*int32)(unsafe.Add(a, _consts[39]))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if ar|A&1 == 0 {
		goto b
	}
	if l6 != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, _consts[41]))
	if D != 0 {
		goto p
	}
q:
	if A&1 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[42]))
	if O == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[43]))
	g = av
	P = O * 24
r:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if aw == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g+20)))
	h = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if uint32(l1) < uint32(h) {
		goto f
	}
	r = 0
	if h == r {
		v = r
		goto k
	}
	s = l0
	t = Q + 16
	R = h
s:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if S == T {
		goto t
	}
	v = S - T
k:
	if v != 0 {
		goto f
	}
	if l1 == h {
		c = l1
		d = g
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	if V == 0 {
		goto u
	}
	if V != 47 {
		goto f
	}
	c = h
	d = g
a:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aj
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + (c - aj)
	y = 0
	switch l4 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		j = y
		goto c
	default:
		goto e
	}
h:
	ao = Fn11250(m, 25545380, l0, k)
	a = m.M
	if ao != 0 {
		goto j
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if ap != 1 {
		goto d
	}
	aq = Fn11250(m, 25545612, l0, k)
	a = m.M
	if aq != 0 {
		goto j
	}
	goto d
b:
	Y = Fn27941(m, l0+1, 46, l1)
	a = m.M
	if Y == 0 {
		j = -1
		goto c
	}
	Z = l0 + l1
	b = Y
l:
	if l0 == b {
		goto m
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b-1))))
	if aa != 0 {
		goto x
	}
	ab = 0
y:
	if ab != 0 {
		goto m
	}
	ac = Fn27941(m, b+1, 46, Z-1-b)
	a = m.M
	if ac != 0 {
		b = ac
		goto l
	}
	return -1
o:
	B = Fn11250(m, 25545332, l0, l1)
	a = m.M
	if B != 0 {
		c = l1
		d = B
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if as != 1 {
		goto b
	}
	C = Fn11250(m, 25545656, l0, l1)
	a = m.M
	if C != 0 {
		c = l1
		d = C
		goto a
	}
	goto b
p:
	at = *(*int32)(unsafe.Add(a, _consts[44]))
	e = at
	E = D * 24
z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if au == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+20)))
	f = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if uint32(l1) < uint32(f) {
		goto i
	}
	l = 0
	if f == l {
		q = l
		goto n
	}
	n = l0
	o = F + 16
	G = f
A:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if H == I {
		goto B
	}
	q = H - I
n:
	if q != 0 {
		goto i
	}
	if l1 == f {
		c = l1
		d = e
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	if K == 0 {
		goto C
	}
	if K == 47 {
		c = f
		d = e
		goto a
	}
i:
	L = 24
	N = E - L
	if N != 0 {
		e = e + L
		E = N
		goto z
	}
	goto q
B:
	p = 1
	J = G - p
	if J != 0 {
		n = n + p
		o = o + p
		G = J
		goto A
	}
	q = l
	goto n
C:
	c = f
	d = e
	goto a
f:
	W = 24
	X = P - W
	if X != 0 {
		g = g + W
		P = X
		goto r
	}
	goto b
t:
	u = 1
	U = R - u
	if U != 0 {
		s = s + u
		t = t + u
		R = U
		goto s
	}
	v = r
	goto k
u:
	c = h
	d = g
	goto a
m:
	ad = Fn27941(m, b, 47, Z-b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if ad == 0 {
		goto D
	}
	af = ad - b
	*(*int32)(unsafe.Add(a, uint32(l3))) = af
	az = Fn4830(m, l0, b, af, l4, l5)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto g
	}
	if az == 0 {
		goto E
	}
	ag = 46
	ah = Fn27947(m, b+1, ag)
	a = m.M
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if aB == ag {
		goto F
	}
	w = 0
G:
	if w != 0 {
		goto H
	}
	return -1
x:
	ab = base.B2i32(aa != 47)
	goto y
D:
	ae = Fn27955(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = ae
	ax = Fn4830(m, l0, b, ae, l4, l5)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto g
	}
	return ax
E:
	return 0
F:
	w = ah
	goto G
H:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = ai
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai
	b = w
	goto l
w:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+228)))
	if aD&128 != 0 {
		goto e
	}
	j = y
	goto c
v:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+228)))
	if aC&128 != 0 {
		j = y
		goto c
	}
	goto e
	goto e
}
func Fn5648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var E, bD, b, ax, d, j, bE, ay, bF, F, az, aA, G, H, aB, aC int32
	var bG, aD, aE, aF, aG, aH, aI, aJ, h, i, aK, aL, bH, aM, aN, bI int32
	var aO, aP, bJ, aQ, aR, bK, aS, aT, I, bL, bM, aU, aV, J, bN, aW int32
	var bO, K, aX, bP, bQ, aY, c, L, r, s, bR, bS, aZ, a0, N, A int32
	var bT, bU, O, P, bV, a1, bW, Q, R, bX, a2, S, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, a3, a4, e, t, b7, a5, b8, T, U, b9, a6 int32
	var ca, V, W, cb, a7, k, a8, cc, cd, X, Y, ce, a9, Z, aa, cf int32
	var ba, u, bb, bc, n, o, cg, bd, ch, ab, ac, ci, be, bf, cj, ad int32
	var ae, ck, bg, v, cl, af, cm, cn, bh, B, bi, ag, ah, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, bj, bk, bl, f, w, cB int32
	var bm, cC, ai, aj, cD, bn, cE, ak, al, cF, bo, l, bp, cG, cH, am int32
	var an, cI, bq, ao, ap, cJ, br, x, bs, p, q, cK, bt, cL, aq, ar int32
	var cM, bu, bv, cN, as, at, cO, bw, y, cP, au, cQ, cR, bx, C, by int32
	var bz, cS, cT, bA, cU, cV, cW, cX, cY, cZ, c0, c1, D, c2, c3, z int32
	var c4, c5, bB, c6, av, c7, bC, c8, c9, da, db, g int32
	var aw, dc, dd, de, df, dg int64
	_, _, _ = bP, cl, cP
	E = 0
	bD = m.G0
	b = bD - 96
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aw
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == E {
		goto w
	}
	j = Fn9493(m, d, 16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[9]))
	bF = *(*int32)(unsafe.Add(a, uint32(ay)+28))
	if uint32(bF) < uint32(d) {
		I = -1
		goto i
	}
	F = 0
	if d == F {
		I = F
		goto i
	}
	az = ay + 48
	aA = d & 3
	if aA == 0 {
		goto x
	}
	G = j
	H = az
	aB = aA
y:
	dc = *(*int64)(unsafe.Add(a, uint32(H)))
	aC = 8
	bG = *(*int32)(unsafe.Add(a, uint32(H+aC)))
	*(*int32)(unsafe.Add(a, uint32(G+aC))) = bG
	*(*int64)(unsafe.Add(a, uint32(G))) = dc
	aD = 16
	aE = H + aD
	aF = G + aD
	aG = aB - 1
	if aG != 0 {
		G = aF
		H = aE
		aB = aG
		goto y
	}
	aH = aF
	aI = aE
	aJ = d & -4
z:
	if uint32(d) < 4 {
		I = F
		goto i
	}
	h = aH
	i = aI
	aK = aJ
A:
	dd = *(*int64)(unsafe.Add(a, uint32(i)))
	aL = 8
	bH = *(*int32)(unsafe.Add(a, uint32(i+aL)))
	*(*int32)(unsafe.Add(a, uint32(h+aL))) = bH
	*(*int64)(unsafe.Add(a, uint32(h))) = dd
	aM = 16
	de = *(*int64)(unsafe.Add(a, uint32(i+aM)))
	aN = 24
	bI = *(*int32)(unsafe.Add(a, uint32(i+aN)))
	*(*int32)(unsafe.Add(a, uint32(h+aN))) = bI
	*(*int64)(unsafe.Add(a, uint32(h+aM))) = de
	aO = 32
	df = *(*int64)(unsafe.Add(a, uint32(i+aO)))
	aP = 40
	bJ = *(*int32)(unsafe.Add(a, uint32(i+aP)))
	*(*int32)(unsafe.Add(a, uint32(h+aP))) = bJ
	*(*int64)(unsafe.Add(a, uint32(h+aO))) = df
	aQ = 48
	dg = *(*int64)(unsafe.Add(a, uint32(i+aQ)))
	aR = 56
	bK = *(*int32)(unsafe.Add(a, uint32(i+aR)))
	*(*int32)(unsafe.Add(a, uint32(h+aR))) = bK
	*(*int64)(unsafe.Add(a, uint32(h+aQ))) = dg
	aS = -64
	aT = aK - 4
	if aT != 0 {
		h = h - aS
		i = i - aS
		aK = aT
		goto A
	}
	I = F
i:
	if I == -1 {
		goto B
	}
	if d != 1 {
		goto o
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bM != 7 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	if aV != 0 {
		c = aU
		L = aV
		r = 1
		goto j
	}
k:
	Fn9438(m, j)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = b + 96
	return g
w:
	g = -1
	goto b
a:
	return 0
x:
	aH = j
	aI = az
	aJ = d
	goto z
B:
	Fn9438(m, j)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	g = -1
	goto b
j:
	s = ax - 83312
	if l3 == 4 {
		goto C
	}
	aZ = 0
D:
	*(*uint16)(unsafe.Add(a, uint32(ax-83304))) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	a0 = 4
	N = b + a0
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bT&a0 != 0 {
		goto E
	}
	if A != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
p:
	bY = Fn5652(m, s, c, b+4, b+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY < 0 {
		goto G
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn5917(m, b+60, b1, b2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b4 != 0 {
		goto H
	}
I:
	a3 = 4
	a4 = b + a3
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = *(*int32)(unsafe.Add(a, uint32(a4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = b7 & a3
	if a5 != 0 {
		goto J
	}
	if uint32(e) <= uint32(t) {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = t
	W = ca + t*24 + 8
K:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cb != 0 {
		k = V
		goto q
	}
	a7 = V + 1
	if e != a7 {
		V = a7
		W = W + 24
		goto K
	}
c:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	bc = 4
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(b+bc)))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = cg & bc
	if bd == 0 {
		goto L
	}
	bf = 3
	if uint32(n) <= uint32(o) {
		B = bf
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = o
	ae = cj + o<<4 + 8
M:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if ck != 0 {
		v = ad
		goto l
	}
	bg = ad + 1
	if n != bg {
		ad = bg
		ae = ae + 16
		goto M
	}
	B = bf
g:
	bi = B
N:
	if bi != 3 {
		goto O
	}
	bz = bb
P:
	Fn9438(m, j)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cT <= 0 {
		goto r
	}
	bA = -1
	cU = Fn5653(m, l0, l1, s, base.I32_extend16_s(bz), b+60, l4, 1, l5)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if 0 <= cU {
		goto r
	}
	Fn5916(m, b+60)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if r != 0 {
		g = bA
		goto b
	}
	Fn11312(m, c)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	g = bA
	goto b
o:
	J = Fn9462(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aW = 0
	Fn11252(m, J, d, aW, aW)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if d <= 0 {
		c = J
		L = d
		r = E
		goto j
	}
	K = j
	aX = d
Q:
	bP = Fn11300(m, J, K)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aY = aX - 1
	if aY != 0 {
		K = K + 16
		aX = aY
		goto Q
	}
	c = J
	L = d
	r = E
	goto j
C:
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bR)+120)))
	aZ = base.B2i32(bS != 1)
	goto D
m:
	*(*int32)(unsafe.Add(a, uint32(N))) = S
	goto p
s:
	S = A
	goto m
F:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = 0
	R = bW + 8
R:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bX != 0 {
		S = Q
		goto m
	}
	a2 = Q + 1
	if A != a2 {
		Q = a2
		R = R + 24
		goto R
	}
	goto s
S:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = 0
	P = bU + 8
T:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bV != 0 {
		S = O
		goto m
	}
	a1 = O + 1
	if A != a1 {
		O = a1
		P = P + 16
		goto T
	}
	goto s
E:
	if A != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	goto p
G:
	Fn9438(m, j)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	g = -1
	goto b
H:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto I
q:
	if uint32(e) <= uint32(k) {
		goto c
	}
	a8 = e - 1
	if a5 != 0 {
		goto U
	}
	if k == a8 {
		u = e
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = cd + k*24 + 32
	aa = k + 1
V:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cf == 0 {
		goto W
	}
	u = aa
d:
	*(*int32)(unsafe.Add(a, uint32(a4))) = u
	goto c
J:
	if uint32(e) <= uint32(t) {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = t
	U = b8 + t<<4 + 8
X:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if b9 != 0 {
		k = T
		goto q
	}
	a6 = T + 1
	if e != a6 {
		T = a6
		U = U + 16
		goto X
	}
	goto c
Y:
	X = cc + k<<4 + 24
	Y = k + 1
Z:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if ce == 0 {
		goto aa
	}
	u = Y
	goto d
U:
	if k == a8 {
		u = e
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	goto Y
aa:
	a9 = Y + 1
	if a9 != e {
		X = X + 16
		Y = a9
		goto Z
	}
	u = e
	goto d
W:
	ba = aa + 1
	if ba != e {
		Z = Z + 24
		aa = ba
		goto V
	}
	u = e
	goto d
t:
	Fn11312(m, c)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto k
l:
	cl = base.B2i32(uint32(n) <= uint32(v))
	if uint32(n) <= uint32(v) {
		goto ab
	}
	af = 2
ac:
	if bd != 0 {
		B = af
		goto g
	}
	if uint32(n) <= uint32(v) {
		B = af
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+v*24)+20))
	if cn != 0 {
		goto ad
	}
	bh = 2
ae:
	B = bh
	goto g
L:
	if uint32(n) <= uint32(o) {
		v = o
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = o
	ac = ch + o*24 + 8
af:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ci != 0 {
		v = ab
		goto l
	}
	be = ab + 1
	if n != be {
		ab = be
		ac = ac + 24
		goto af
	}
	bi = 3
	goto N
ab:
	af = 3
	goto ac
ad:
	bh = 1
	goto ae
O:
	ag = bb
	ah = L - 1
ag:
	co = Fn5652(m, s, c, b+4, b+8)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co < 0 {
		goto ah
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	if cr == ag&65535 {
		goto u
	}
	cs = Fn5653(m, l0, l1, s, base.I32_extend16_s(ag), b+60, l4, base.B2i32(ah == 0), l5)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if 0 <= cs {
		goto u
	}
	Fn5916(m, b+60)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if r != 0 {
		goto k
	}
	goto t
ai:
	bz = bj
	goto P
ah:
	Fn5916(m, b+60)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if r != 0 {
		goto k
	}
	goto t
u:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn5917(m, b+60, cv, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cy != 0 {
		goto aj
	}
ak:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	bk = 4
	bl = b + bk
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = *(*int32)(unsafe.Add(a, uint32(bl)))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bm = cB & bk
	if bm != 0 {
		goto al
	}
	if uint32(f) <= uint32(w) {
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = w
	al = cE + w*24 + 8
am:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cF != 0 {
		l = ak
		goto v
	}
	bo = ak + 1
	if f != bo {
		ak = bo
		al = al + 24
		goto am
	}
e:
	bs = 4
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(b+bs)))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bt = cK & bs
	if bt == 0 {
		goto an
	}
	bv = 3
	if uint32(p) <= uint32(q) {
		C = bv
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = q
	at = cN + q<<4 + 8
ao:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cO != 0 {
		y = as
		goto n
	}
	bw = as + 1
	if p != bw {
		as = bw
		at = at + 16
		goto ao
	}
	C = bv
h:
	by = C
ap:
	if by != 3 {
		ag = bj
		ah = ah - 1
		goto ag
	}
	goto ai
aj:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto ak
v:
	if uint32(f) <= uint32(l) {
		goto e
	}
	bp = f - 1
	if bm != 0 {
		goto aq
	}
	if l == bp {
		x = f
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = cH + l*24 + 32
	ap = l + 1
ar:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if cJ == 0 {
		goto as
	}
	x = ap
f:
	*(*int32)(unsafe.Add(a, uint32(bl))) = x
	goto e
al:
	if uint32(f) <= uint32(w) {
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = w
	aj = cC + w<<4 + 8
at:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cD != 0 {
		l = ai
		goto v
	}
	bn = ai + 1
	if f != bn {
		ai = bn
		aj = aj + 16
		goto at
	}
	goto e
au:
	am = cG + l<<4 + 24
	an = l + 1
av:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cI == 0 {
		goto aw
	}
	x = an
	goto f
aq:
	if l == bp {
		x = f
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	goto au
aw:
	bq = an + 1
	if bq != f {
		am = am + 16
		an = bq
		goto av
	}
	x = f
	goto f
as:
	br = ap + 1
	if br != f {
		ao = ao + 24
		ap = br
		goto ar
	}
	x = f
	goto f
n:
	cP = base.B2i32(uint32(p) <= uint32(y))
	if uint32(p) <= uint32(y) {
		goto ax
	}
	au = 2
ay:
	if bt != 0 {
		C = au
		goto h
	}
	if uint32(p) <= uint32(y) {
		C = au
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+y*24)+20))
	if cR != 0 {
		goto az
	}
	bx = 2
aA:
	C = bx
	goto h
an:
	if uint32(p) <= uint32(q) {
		y = q
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = q
	ar = cL + q*24 + 8
aB:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cM != 0 {
		y = aq
		goto n
	}
	bu = aq + 1
	if p != bu {
		aq = bu
		ar = ar + 24
		goto aB
	}
	by = 3
	goto ap
ax:
	au = 3
	goto ay
az:
	bx = 1
	goto aA
r:
	Fn5916(m, b+60)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if r == 0 {
		goto aC
	}
aD:
	D = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c2)+120)))
	if c3 != 1 {
		g = D
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c4 != 10 {
		goto aE
	}
	av = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	if bC&65280 == 0 {
		g = D
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = c8 + 1
	g = D
	goto b
aC:
	Fn11312(m, c)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto aD
aE:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	if bB&65280 == 0 {
		g = D
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c6 + 1
	g = D
	goto b
}
func Fn6141(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, ab, ac, ad, p, c, y, ae, af, z, ag, ah, ai, A, d int32
	var B, aj, C, D, E, q, r, F, ak, G, al, H, s, I, e, J int32
	var t, am, f, an, ao, u, ap, aq, ar, g, as, at, au, av, v, K int32
	var h, L, aw, ax, N, O, ay, i, az, aA, P, aB, aC, aD, aE, w int32
	var Q, j, R, aF, aG, S, T, aH, k, aI, aJ, U, aK, l, aL, aM int32
	var aN, aO, x, V, n, W, aP, aQ, X, Y, aR, o, aS, aT, Z, aU int32
	var aV, aW, aX, aY int32
	_, _, _, _ = au, aD, aN, aX
	aa = m.G0
	b = aa - 48
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	ac = Fn9560(m, ab, 9051863, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if c == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, _consts[45]))
	if c != ah {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[46]))
	A = *(*int32)(unsafe.Add(a, uint32(ai)+100))
	d = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if d != aj {
		goto c
	}
	C = 16
	D = B + C
	E = A + C
	if D == E {
		goto h
	}
	if d == 0 {
		goto d
	}
	q = D
	r = E
	F = d
i:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[47]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[47]))))
	if G == H {
		goto j
	}
	e = G - H
e:
	J = p - 24
	t = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if t == 0 {
		u = t
		goto f
	}
	if e != 0 {
		u = t
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(p-32)))
	f = Fn9816(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if f != 0 {
		goto k
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	u = ao
f:
	if u&255 != 0 {
		goto c
	}
	if e != 0 {
		goto c
	}
	ap = Fn9569(m, b+24, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = Fn9816(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, _consts[48]))
	au = Fn9569(m, l1, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(v-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(v-16))) = g
	*(*int32)(unsafe.Add(a, uint32(v-12))) = c
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = h
	L = 6
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aw&64 != 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ax + 1
	N = 262
m:
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+48)) = i
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if az&64 != 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aA + 1
	P = 262
o:
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = P
	Fn11796(m, b+24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
g:
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	if y != 0 {
		goto p
	}
q:
	z = 0
	Fn11869(m, z, 8491073, z)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
p:
	ae = *(*int32)(unsafe.Add(a, uint32(y)+16))
	af = *(*int32)(unsafe.Add(a, _consts[49]))
	if ae == af {
		goto b
	}
	goto q
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = Fn11251(m, c+44, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if l != 0 {
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[49]))
	aX = Fn10001(m, aW, 0, 8440494, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
h:
	e = 0
	goto e
d:
	e = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto e
j:
	s = 1
	I = F - s
	if I != 0 {
		q = q + s
		r = r + s
		F = I
		goto i
	}
	goto d
k:
	aC = *(*int32)(unsafe.Add(a, _consts[48]))
	aD = Fn9569(m, l1, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(w-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(w-16))) = f
	*(*int32)(unsafe.Add(a, uint32(w-12))) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = j
	R = 6
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aF&64 != 0 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aG + 1
	S = 262
t:
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = k
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aI&64 != 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ + 1
	U = 262
v:
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = U
	goto b
l:
	N = L
	goto m
n:
	P = L
	goto o
s:
	S = R
	goto t
u:
	U = R
	goto v
r:
	aM = *(*int32)(unsafe.Add(a, _consts[48]))
	aN = Fn9569(m, l1, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(x-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(x-16))) = l
	*(*int32)(unsafe.Add(a, uint32(x-12))) = c
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = n
	W = 6
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aP&64 != 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ + 1
	X = 262
x:
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(Y)+48)) = o
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aS&64 != 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
	Z = 262
z:
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = Z
	goto b
w:
	X = W
	goto x
y:
	Z = W
	goto z
}
func Fn6207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, n, I, ay, J, az, K, g, aA, L, N, O, P, aB, Q, c int32
	var R, aC, aD, S, aE, T, h, w, f, aF, U, aG, x, y, V, W int32
	var X, o, Y, p, Z, aa, aH, q, ab, aI, ac, i, aJ, ad, ae, af int32
	var aK, z, ag, aL, r, aM, j, aN, e, aO, ah, ai, aP, aQ, A, B int32
	var aR, aj, C, ak, s, t, aS, al, aT, aU, am, D, an, E, u, aV int32
	var k, aW, aX, aY, aZ, ao, a0, a1, a2, a3, ap, a4, a5, a6, b, a7 int32
	var aq, ar, as, a8, F, at, a9, ba, l, au, bb, bc, G, H, bd, av int32
	var be, d, bf, bg, bh, bi, aw, bj, v, bk, bl, bm, bn int32
	var bo, bp, bq int64
	_, _, _, _ = aP, aY, a1, bm
	ax = m.G0
	n = ax - 16
	m.G0 = n
	I = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ay != I {
		goto l
	}
	g = l0 + 48
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aA == 8 {
		goto m
	}
	L = 1
	N = 9
	O = g
	P = 18
n:
	Fn9525(m, N, L, 0, P, O)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	m.G0 = n + 16
	return
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(Q-16)))
	if c == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(T)+16))
	w = Q - 12
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if h != f {
		goto p
	}
	q = h
	ab = T
q:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI != q {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac < 16 {
		goto d
	}
	i = ac + ab
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aJ == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ad&65280 == 0 {
		r = i
		goto h
	}
	if ad&255 == 10 {
		goto r
	}
	z = i
s:
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	aL = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aL + 1
	r = z
h:
	bo = *(*int64)(unsafe.Add(a, uint32(r)))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(l1))) = bo
	goto b
l:
	J = 1
	Fn9524(m, J, J)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		K = 0
		L = K
		N = I
		O = 0
		P = K
		goto n
	}
a:
	return
o:
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	if R != 0 {
		goto t
	}
u:
	S = 0
	Fn11869(m, S, 8491073, S)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
t:
	aC = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aD = *(*int32)(unsafe.Add(a, _consts[49]))
	if aC == aD {
		goto b
	}
	goto u
v:
	bl = *(*int32)(unsafe.Add(a, _consts[49]))
	bm = Fn9980(m, bl, 8676049, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
p:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aF&1 != 0 {
		goto w
	}
	X = h
x:
	o = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(o == f)
	if o == f {
		p = Y
		goto e
	}
	if o != 0 {
		X = o
		goto x
	}
	p = Y
e:
	Z = p
y:
	if Z == 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	q = aH
	ab = aa
	goto q
w:
	U = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if U == 0 {
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+288))
	x = aG
	y = U - 1
A:
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	W = base.B2i32(V == f)
	if V == f {
		p = W
		goto e
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto A
	}
	p = W
	goto e
z:
	Z = 0
	goto y
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if q != aN {
		goto B
	}
	if j == 0 {
		goto f
	}
	k = j
i:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aW&16 != 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if ao == 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a0 != 0 {
		goto D
	}
f:
	a1 = 25636348
	a2 = *(*int32)(unsafe.Add(a, _consts[50]))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, _consts[50])) = a3
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	b = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ap, a4, 0, c+8, n)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = a2
	if b != n {
		goto E
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ba != 10 {
		d = b
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if au == 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au - 1
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	av = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if av&65280 == 0 {
		d = b
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = be + 1
	d = b
c:
	bq = *(*int64)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l1))) = bq
	goto b
r:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	af = ae + 8
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+17)))
	if aK == 0 {
		r = af
		goto h
	}
	z = af
	goto s
D:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = Fn11570(m, k, 0, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	v = 0
	Fn10032(m, bh, aw, bj, l1, v, v, v, v)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
B:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j != 0 {
		goto G
	}
H:
	ah = q + 88
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ai == 0 {
		goto I
	}
	A = ai
J:
	B = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(B+(aR|A)<<2)))
	if aj == -1 {
		goto K
	}
	C = aj + B
	ak = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ak == e {
		E = C
		goto j
	}
	s = C
	t = ak
L:
	aS = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aS != A {
		goto g
	}
	if t == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if al != aT {
		goto g
	}
	aU = Fn27942(m, t+16, e+16, al)
	a = m.M
	if aU == 0 {
		E = s
		goto j
	}
g:
	am = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if am == -1 {
		goto M
	}
	D = am + B
	an = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if an != e {
		s = D
		t = an
		goto L
	}
	E = D
j:
	u = E
k:
	if u == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	k = aV
	goto i
G:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aO&4 != 0 {
		k = j
		goto i
	}
	goto H
I:
	aP = Fn11765(m, e)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = aQ
	goto J
K:
	u = 0
	goto k
M:
	u = 0
	goto k
C:
	aX = *(*int32)(unsafe.Add(a, _consts[49]))
	aY = Fn9980(m, aX, 8549397, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
E:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq&65280 == 0 {
		d = b
		goto c
	}
	if aq&255 == 10 {
		goto N
	}
	F = b
O:
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	a9 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a9 + 1
	d = F
	goto c
N:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	as = ar + 8
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+17)))
	if a8 == 0 {
		d = as
		goto c
	}
	F = as
	goto O
F:
	bp = *(*int64)(unsafe.Add(a, uint32(l)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	Fn9481(m, l)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = b
	goto c
}
func Fn7261(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, P, b, l, Q, j, R, n, S, T, U, o, x, V, W, p int32
	var y, z, X, Y, q, Z, A, aa, ab, ac, ad, ae, B, af, ag, ah int32
	var ai, aj, C, ak, h, r, D, al, E, F, c, k, am, an, ao, d int32
	var s, G, H, ap, I, aq, J, K, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, L, aD, aE, aF, aG, e, aH, f, t, aI, u, aJ int32
	var N, aK, v, w, O int32
	var g int64
	_ = au
	i = 0
	P = m.G0
	b = P - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	if uint32(l-4) <= 4294967292 {
		goto j
	}
	n = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S != 7 {
		goto k
	}
	if l == 1 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U == 1 {
		goto l
	}
	x = l0 - -64
	V = Fn9627(m, x, b+24, b+4, b+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p != 0 {
		goto m
	}
	y = 9
n:
	if p != 0 {
		goto o
	}
	z = 13
p:
	Fn9525(m, y, 2, p, z, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
j:
	Fn9524(m, 1, 3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = 0
	Fn9525(m, 1, j, j, j, j)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto b
	}
a:
	return
k:
	Fn9525(m, 9, 1, 0, 6, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
f:
	if 3 <= uint32(B) {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if ah == 0 {
		goto r
	}
	ai = Fn11253(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C == 0 {
		h = i
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 80
	if ak == 1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	h = b + 96
g:
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	D = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if D == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)+16))
	E = 0
	F = D
	c = al
	k = i
t:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if am&4 != 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = an
	s = ao
	G = k
	H = c + 24
v:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ap == 0 {
		goto c
	}
	if C != 0 {
		goto w
	}
	aB = Fn11659(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto c
	}
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto x
	}
	aF = Fn11299(m, L, s, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = aF
y:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aH == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aI != 10 {
		goto z
	}
	if t != 1 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if N&65280 == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aK
	w = u
i:
	*(*int32)(unsafe.Add(a, uint32(w))) = v + 1
c:
	O = F - 1
	if O != 0 {
		E = d
		F = O
		c = H
		k = G
		goto t
	}
	goto b
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	B = ae
	goto f
e:
	Fn9622(m, b+4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l != 3 {
		goto d
	}
	q = l0 + 80
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Z == 4 {
		goto B
	}
	aa = Fn9548(m, q, b+76, 3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9525(m, 9, 3, ac, 0, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
l:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	goto e
m:
	y = 11
	goto n
o:
	z = 0
	goto p
B:
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	B = A
	goto f
q:
	Fn9533(m, 3, 9089551, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	h = b + 112
	goto g
u:
	d = E
	s = k
	G = k + 1
	H = c + 16
	goto v
w:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I != 0 {
		goto C
	}
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 96
	au = Fn10030(m, b+24, b+4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	if aw != 0 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	switch ax - 2 {
	case 0:
		goto c
	case 1:
		goto h
	default:
	}
	ay = Fn11659(m, b+80)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn11796(m, b+80)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if ay != 0 {
		goto h
	}
	goto c
C:
	if d == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aq&64 != 0 {
		goto G
	}
	J = 262
H:
	K = J
I:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	if I == 2 {
		goto E
	}
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	K = 4
	goto I
G:
	J = 6
	goto H
x:
	aD = Fn11284(m, L, d, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = aD
	goto y
z:
	v = t
	w = f
	goto i
A:
	v = t
	w = f
	goto i
}
func Fn7327(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, I, n, J, i, K, L, o, p, N, q, r, s, t, O, b int32
	var P, Q, R, u, S, v, T, w, d, j, x, e, U, V, W, X int32
	var f, Y, y, Z, g, h, z, A, aa, ab, B, ac, k, c, ad, ae int32
	var af, ag, ah, C, ai, D, aj, ak, al, am, E, an, ao, ap, aq, F int32
	var ar, G, as, at, au, av, H, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	l = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != 2 {
		goto j
	}
	i = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto k
	}
	o = 1
	p = Fn9542(m, i, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p != 0 {
		b = p
		goto g
	}
	q = i
	r = 9
	s = o
	t = 4
l:
	Fn9525(m, r, s, 0, t, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if 6 < uint32(P) {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, _consts[51]))
	u = Fn11323(m, R, b)
	a = m.M
	if u == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(S)+20))
	T = *(*int32)(unsafe.Add(a, _consts[52]))
	if v != 0 {
		goto o
	}
	w = T
p:
	d = w
q:
	if d == 0 {
		goto r
	}
	j = 6
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x&64 != 0 {
		goto s
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch e {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if x&128 == 0 {
		goto v
	}
	f = Fn9485(m, e&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	y = f + 16
	if e != 0 {
		goto w
	}
x:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(y+e))) = uint8(Z)
	g = 262
	h = f
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	z = g
y:
	A = l0 - -64
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 6 {
		goto z
	}
	B = Fn11646(m, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = B
	c = B
A:
	ad = *(*int32)(unsafe.Add(a, _consts[53]))
	if ad == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch ae - 9 {
	case 0:
		goto B
	default:
	case 6:
		goto C
	case 8:
		goto D
	case 9:
		goto E
	}
b:
	ao = Fn11408(m, b, k, 1, 16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == -1 {
		goto F
	}
G:
	if c == 0 {
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	H = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto e
	}
	Fn9438(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	return
j:
	n = 2
	Fn9524(m, n, n)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		q = l
		r = 1
		s = l
		t = 0
		goto l
	}
a:
	return
k:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	b = L
	goto g
m:
	Fn9532(m, 2, 8709318, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
n:
	d = 0
	goto q
o:
	w = v
	goto p
r:
	z = 2
	goto y
s:
	g = j
	h = d
	goto c
u:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	W = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[54])))
	g = j
	h = W
	goto c
t:
	U = *(*int32)(unsafe.Add(a, _consts[52]))
	g = j
	h = U
	goto c
v:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
	g = 262
	h = d
	goto c
w:
	base.MemoryCopy(m, y, d+16, e)
	goto x
z:
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	k = ab
	c = 0
	goto A
d:
	af = Fn8907(m, k+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ah == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ai - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9438(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
h:
	if c == 0 {
		goto f
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	E = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto f
	}
	Fn9438(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
C:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aG = *(*int64)(unsafe.Add(a, uint32(b+23)))
	if aF^7020094970018554218|(aG^7526748011686490977) != 0 {
		goto b
	}
	goto d
E:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aD = *(*int64)(unsafe.Add(a, uint32(b+24)))
	aE = int64(*(*uint16)(unsafe.Add(a, uint32(b+32))))
	if aC^7811882151316516982|(aD^8031153322870793262)|(aE^31090) != 0 {
		goto b
	}
	goto d
D:
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int64)(unsafe.Add(a, uint32(b+24)))
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(b+32))))
	if az^7091318034731000170|(aA^8386107326048919922)|(aB^104) == 0 {
		goto d
	}
	goto b
B:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(b+24))))
	if ax^7885636020961960298|(ay^101) == 0 {
		goto d
	}
	goto b
F:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aq == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ar - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9438(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto G
}
func Fn7457(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, az, b, u, D, aA, l, aB, E, F, aC, G, aD, n, H, I int32
	var aE, J, K, v, w, L, N, aF, O, aG, aH, f, x, P, Q, aI int32
	var R, aJ, aK, o, p, q, S, T, U, V, aL, g, e, W, X, aM int32
	var h, c, Y, r, aN, Z, y, i, z, j, A, aO, aP, B, aa, ab int32
	var ac, s, t, aQ, aR, aS, aT, aU, aV, ad, aW, aX, ae, af, aY, ag int32
	var ah, aZ, a0, a1, a2, a3, ai, a4, aj, ak, al, am, an, a5, a6, a7 int32
	var a8, a9, ba, bb, d, ao, ap, bc, aq, bd, ar, as, at, au, av, aw int32
	var be, bf, bg, bh, C, bi int32
	var ax, bj, bk, ay, bl, bm int64
	_, _ = a0, a9
	k = 0
	az = m.G0
	b = az - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-4) <= 4294967292 {
		goto k
	}
	l = l0 + 48
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aB != 6 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if G != 0 {
		n = G
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, 12))
	J = 0
	K = aD
m:
	v = 1
	if u == v {
		g = v
		e = v
		goto c
	}
	w = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L != 4 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF
	f = 0
g:
	if u != 3 {
		g = f
		e = 1
		goto c
	}
	x = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P != 4 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	g = f
	e = 0
c:
	if K == 0 {
		goto p
	}
	W = e & g
	if W != 0 {
		h = 0
		goto h
	}
	X = base.B2i32(g == 0)
	if X&e != 0 {
		goto q
	}
	if X|e == 0 {
		goto r
	}
	bj = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	h = b + 24
h:
	c = J + 16
	Y = 0
	r = Fn9259(m, c, Y, Y)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if r == 25491428 {
		goto s
	}
	if r == 0 {
		goto i
	}
t:
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	if ad == 0 {
		goto i
	}
	aW = m.T0[ad].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, c, 1, h, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto u
	}
	ae = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
b:
	m.G0 = b + 48
	return
w:
	g = f
	e = 0
	goto c
j:
	Fn9525(m, S, U, 0, V, T)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
k:
	D = 1
	Fn9524(m, D, 3)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		S = D
		T = k
		U = k
		V = k
		goto j
	}
a:
	return
d:
	S = 9
	T = o
	U = p
	V = q
	goto j
f:
	H = 16
	I = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = Fn27955(m, n+H)
	a = m.M
	if I == aE {
		J = n
		K = I
		goto m
	}
	o = l
	p = 1
	q = H
	goto d
l:
	E = 1
	F = Fn9542(m, l, E)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if F != 0 {
		n = F
		goto f
	}
	o = l
	p = E
	q = 16
	goto d
x:
	O = 2
	aG = Fn9548(m, w, b+44, O)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		o = w
		p = O
		q = N
		goto d
	}
	f = 0
	goto g
n:
	N = 1
	if L != N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	f = 1
	goto g
y:
	R = 3
	aJ = Fn9548(m, x, b+40, R)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto w
	}
	o = x
	p = R
	q = Q
	goto d
o:
	Q = 1
	if P != Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	g = f
	e = 1
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	ax = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	h = b + 24
	goto h
r:
	Fn9533(m, 2, 8608066, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
z:
	a2 = Fn12066(m, c, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto A
	}
B:
	bb = m.G0
	d = bb - 48
	m.G0 = d
	ao = Fn27732(m, c, d+44, 25709156, 25709160, 1)
	a = m.M
	ap = -1
	if ao == ap {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, _consts[55]))
	if h != 0 {
		goto D
	}
	aq = 0
E:
	bd = Fn27727(m, ao, bc, aq)
	a = m.M
	ar = bd
F:
	m.G0 = d + 48
	if ar == -1 {
		goto G
	}
	C = 0
	Fn7451(m, C, C, C)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	if W == 0 {
		goto H
	}
	ag = 0
	ah = Fn9264(m, c, 8989330, 8, ag, ag)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if ah != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if Z != 0 {
		goto J
	}
	ac = c
K:
	s = ac
	t = 0
e:
	aQ = Fn27806(m, t)
	a = m.M
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aS = Fn27806(m, aR)
	a = m.M
	if aQ-aS == 0 {
		goto t
	}
	aT = Fn8907(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	y = 9214073
	i = c
	z = 6
	j = Z
L:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if A == 0 {
		s = i
		t = j
		goto e
	}
	if z == 0 {
		s = i
		t = j
		goto e
	}
	if j != A {
		goto M
	}
N:
	B = 1
	aa = i + B
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ab != 0 {
		y = y + B
		i = aa
		z = z - B
		j = ab
		goto L
	}
	ac = aa
	goto K
M:
	aO = Fn27806(m, j)
	a = m.M
	aP = Fn27806(m, A)
	a = m.M
	if aO != aP {
		s = i
		t = j
		goto e
	}
	goto N
u:
	ae = 3
	goto v
H:
	af = 0
	Fn8924(m, af, 2, 8700833, af)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	a0 = Fn9230(m, ah, 3)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
A:
	ai = Fn27895(m, c, 8425703)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if ai == 0 {
		goto O
	}
	a9 = Fn27885(m, ai)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto B
O:
	aj = *(*int32)(unsafe.Add(a, _consts[57]))
	ak = *(*int32)(unsafe.Add(a, _consts[58]))
	if ak == 0 {
		goto P
	}
	am = ak
Q:
	if uint32(aj) <= 76 {
		goto R
	}
	an = 0
S:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[59]))))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)+20))
	a7 = Fn27816(m, a5+24457136, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn8924(m, 0, 2, 8567338, b+16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
P:
	al = 25709480
	*(*int32)(unsafe.Add(a, _consts[58])) = al
	am = al
	goto Q
R:
	an = aj
	goto S
C:
	*(*int32)(unsafe.Add(a, _consts[57])) = 44
	ar = ap
	goto F
D:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ay
	bl = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bm
	aq = d + 8
	goto E
G:
	as = *(*int32)(unsafe.Add(a, _consts[57]))
	at = *(*int32)(unsafe.Add(a, _consts[58]))
	if at == 0 {
		goto T
	}
	av = at
U:
	if uint32(as) <= 76 {
		goto V
	}
	aw = 0
W:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[59]))))
	bf = *(*int32)(unsafe.Add(a, uint32(av)+20))
	bg = Fn27816(m, be+24457136, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	Fn8924(m, 0, 2, 8575915, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
T:
	au = 25709480
	*(*int32)(unsafe.Add(a, _consts[58])) = au
	av = au
	goto U
V:
	aw = as
	goto W
}
func Fn7832(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, am, n, L, N, an, w, ao, ap, O, P, aq, b, x, ar, Q int32
	var R, as, S, T, U, V, W, X, at, Y, y, Z, aa, o, g, k int32
	var ab, ac, s, ad, au, ae, af, j, z, A, av, aw, t, ag, ax, ay int32
	var ah, ai, e, az, B, C, aA, aB, aC, aD, D, h, p, E, F, G int32
	var aj, i, u, H, I, v, J, c, d, f, l, aE, aF, aG, q, aH int32
	var ak, aI, r, aJ, al int32
	K = 0
	am = m.G0
	n = am - 256
	m.G0 = n
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(L-3) <= 4294967293 {
		goto l
	}
	w = l0 + 48
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ao == 6 {
		goto m
	}
	O = 1
	P = Fn9542(m, w, O)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if P == 0 {
		S = w
		T = O
		goto n
	}
	b = P
o:
	if L == 1 {
		goto e
	}
	x = l0 - -64
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ar == 6 {
		goto p
	}
	Q = 2
	R = Fn9542(m, x, Q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if R != 0 {
		y = R
		goto f
	}
	S = x
	T = Q
n:
	U = 9
	V = S
	W = T
	X = 4
q:
	Fn9525(m, U, W, 0, X, V)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
r:
	m.G0 = n + 256
	return
a:
	l = d - c
	if l == f {
		goto s
	}
	if c == d {
		goto t
	}
	q = Fn9485(m, l&-8+24)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	ak = q + 16
	if l != 0 {
		goto u
	}
v:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+l))) = uint8(aI)
	r = q
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aJ&64 != 0 {
		goto w
	}
	al = 262
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	goto r
d:
	c = v
	d = v
	f = J
	goto a
e:
	D = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = D + h
	if h == 0 {
		goto y
	}
	E = 0
z:
	F = E + D
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if 32 < uint32(G) {
		i = F
		goto g
	}
	if G&59 == 9 {
		goto h
	}
	switch G {
	case 0, 10, 11, 12, 32:
		goto h
	default:
		i = F
	}
g:
	if i == p {
		c = i
		d = p
		f = h
		goto a
	}
	u = p
A:
	H = u - 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if 32 < uint32(I) {
		c = i
		d = u
		f = h
		goto a
	}
	if I&59 == 9 {
		goto i
	}
	switch I {
	case 0, 10, 11, 12, 32:
		goto i
	default:
		c = i
		d = u
		f = h
		goto a
	}
f:
	Z = 16
	aa = y + Z
	o = b + Z
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = o + g
	ab = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ab == 1 {
		goto B
	}
	Fn7831(m, aa, ab, n)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if g == 0 {
		e = o
		goto j
	}
	t = o
	ag = g
C:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n+ax))))
	if ay == 0 {
		e = t
		goto j
	}
	ah = 1
	ai = ag - ah
	if ai != 0 {
		t = t + ah
		ag = ai
		goto C
	}
	e = k
j:
	if e == k {
		goto D
	}
	B = k
E:
	C = B - 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n+aA))))
	if aB == 0 {
		goto F
	}
	if C != e {
		B = C
		goto E
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = e
	d = e
	f = aC
	goto a
p:
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if Y == 0 {
		goto e
	}
	y = Y
	goto f
l:
	N = 1
	Fn9524(m, N, 2)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		U = N
		V = K
		W = K
		X = 0
		goto q
	}
b:
	return
m:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	b = ap
	goto o
B:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if g == 0 {
		j = o
		goto k
	}
	s = o
	ad = g
G:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if au != ac&255 {
		j = s
		goto k
	}
	ae = 1
	af = ad - ae
	if af != 0 {
		s = s + ae
		ad = af
		goto G
	}
	j = k
k:
	if j == k {
		v = j
		J = g
		goto d
	}
	z = k
H:
	A = z - 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if av != ac&255 {
		c = j
		d = z
		f = g
		goto a
	}
	if A != j {
		z = A
		goto H
	}
	v = j
	J = g
	goto d
D:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = e
	d = e
	f = az
	goto a
F:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = e
	d = B
	f = aD
	goto a
y:
	i = D
	goto g
I:
	c = p
	d = p
	f = h
	goto a
h:
	aj = E + 1
	if h != aj {
		E = aj
		goto z
	}
	goto I
J:
	v = i
	J = h
	goto d
i:
	if H != i {
		u = H
		goto A
	}
	goto J
s:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aE&64 != 0 {
		r = b
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 1
	r = b
	goto c
t:
	aG = *(*int32)(unsafe.Add(a, _consts[52]))
	r = aG
	goto c
u:
	base.MemoryCopy(m, ak, c, l)
	goto v
w:
	al = 6
	goto x
}
func Fn7847(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, y, z, ae, o, af, ag, A, B, ah, b, p, C, D, E, ai int32
	var F, G, H, I, J, K, L, aj, N, O, d, P, ak, Q, al, am int32
	var an, ao, e, R, S, ap, c, aq, f, q, r, T, s, ar, U, V int32
	var as, at, k, W, au, av, X, g, Y, aw, Z, ax, aa, t, u, h int32
	var ay, az, l, v, w, ab, i, j, aA, ac, aB, x, aC, aD, ad int32
	n = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(y-3) <= 4294967293 {
		goto j
	}
	o = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af == 6 {
		goto k
	}
	A = 1
	B = Fn9542(m, o, A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if B != 0 {
		b = B
		goto e
	}
	F = o
	G = A
	H = 4
l:
	I = 9
	J = H
	K = F
	L = G
m:
	Fn9525(m, I, L, 0, J, K)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
b:
	R = *(*int32)(unsafe.Add(a, _consts[60]))
	if R == 0 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, _consts[61]))
	aq = *(*int32)(unsafe.Add(a, _consts[62]))
	f = R + aq + 16
	if uint32(f) <= uint32(c) {
		goto o
	}
	q = e + 16
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = q + r
	if r != 0 {
		goto p
	}
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[63]))))
	if at == 0 {
		goto r
	}
	if uint32(c+1) < uint32(f) {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[60]))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Y&64 != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = aw - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto d
	}
	if Y&128 != 0 {
		goto u
	}
	Fn9438(m, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
v:
	if r != 0 {
		goto w
	}
f:
	return
g:
	d = *(*int32)(unsafe.Add(a, _consts[60]))
	if d == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P&64 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = ak - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto c
	}
	if P&128 != 0 {
		goto x
	}
	Fn9438(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if am&64 == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, _consts[60])) = b
	*(*int32)(unsafe.Add(a, _consts[61])) = b + 16
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[62])) = ao
	e = O
	goto b
A:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if N != 0 {
		O = N
		goto g
	}
	e = b
	goto b
j:
	z = 1
	Fn9524(m, z, 2)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		I = z
		J = n
		K = n
		L = n
		goto m
	}
a:
	return
e:
	if y == 1 {
		goto B
	}
	p = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 6 {
		goto A
	}
	if C == 1 {
		goto C
	}
	D = 2
	E = Fn9542(m, p, D)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if E != 0 {
		O = E
		goto g
	}
	F = p
	G = D
	H = 5
	goto l
k:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	b = ag
	goto e
B:
	e = b
	goto b
C:
	e = b
	goto b
x:
	Fn27978(m, d)
	a = m.M
	goto c
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 1
	goto z
n:
	S = 0
	Fn8924(m, S, 2, 8655732, S)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
p:
	s = q
D:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[63]))) = uint8(U)
	V = s + U
	if uint32(V) < uint32(T) {
		s = V
		goto D
	}
	goto q
h:
	u = t + 1
	if uint32(f) <= uint32(u) {
		v = u
		w = t
		goto i
	}
	h = u
E:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[63]))))
	if az == 0 {
		goto F
	}
	v = h
	w = h - 1
i:
	ab = aa + c
	i = v - ab
	j = Fn9485(m, i&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	ac = j + 16
	if i != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+i))) = uint8(aB)
	*(*int32)(unsafe.Add(a, _consts[61])) = w + 2
	goto v
r:
	aa = 0
	t = c
	goto h
s:
	k = 1
I:
	W = k + c
	au = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[63]))))
	if av == 0 {
		aa = k
		t = W
		goto h
	}
	X = k + 1
	if uint32(c+X) < uint32(f) {
		k = X
		goto I
	}
	goto t
u:
	Fn27978(m, g)
	a = m.M
	goto d
J:
	v = l
	w = l - 1
	goto i
F:
	l = h + 1
	if uint32(l) < uint32(f) {
		h = l
		goto E
	}
	goto J
G:
	base.MemoryCopy(m, ac, ab, i)
	goto H
w:
	x = q
K:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[63]))) = uint8(aD)
	ad = x + 1
	if uint32(ad) < uint32(T) {
		x = ad
		goto K
	}
	goto f
	goto f
}
func Fn7864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aG, b, y, aH, D, aI, aJ, aK, Z, aL, aa, ab, aM, aN, z, q int32
	var A, aO, E, aP, aQ, aR, ac, aS, ad, aT, aU, i, j, ae, af, aV int32
	var aW, F, ag, r, s, d, c, aX, aY, G, ah, ai, aj, aZ, ak, a0 int32
	var H, t, a1, I, J, K, al, am, an, L, ao, N, ap, O, a2, e int32
	var aq, f, P, g, ar, as, at, k, Q, B, a3, l, au, a4, a5, av int32
	var a6, aw, R, S, T, U, ax, a7, V, ay, W, h, u, a8, a9, az int32
	var aA, ba, bb, aB, n, X, C, o, v, bc, aC, bd, be, w, x, bf int32
	var aD, bg, p, aE, aF, bh, Y, bi int32
	aG = m.G0
	b = aG - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aH == 6 {
		z = l1
		q = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI
	if D&65280 != 0 {
		goto k
	}
	Z = D
l:
	if Z&255 == 6 {
		goto m
	}
	aa = b + 16
	ab = Fn9554(m, aa, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ab != 0 {
		z = aa
		q = ab
		goto e
	}
	Fn9530(m, 1, 4, b+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aE = b + 16
	aF = l2
n:
	Fn11796(m, aE)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Y = aF
o:
	if Y == b {
		goto p
	}
h:
	m.G0 = b + 32
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aO == 6 {
		i = l2
		j = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	if E&65280 != 0 {
		goto q
	}
	ac = E
r:
	if ac&255 == 6 {
		goto s
	}
	ad = Fn9554(m, b, 2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ad != 0 {
		i = b
		j = ad
		goto f
	}
	Fn9530(m, 2, 4, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	p = b
c:
	if z != b+16 {
		Y = p
		goto o
	}
	aE = z
	aF = p
	goto n
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	Z = aK
	goto l
m:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = b + 16
	q = aL
	goto e
a:
	return
f:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if ae == 3 {
		F = 1
		goto i
	}
	if ae != 2 {
		goto t
	}
	F = 0
i:
	ag = 16
	r = j + ag
	s = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d = q + ag
	c = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch c {
	case 0:
		C = d
		goto g
	case 1:
		goto u
	default:
	}
	if uint32(s) < uint32(c) {
		goto d
	}
	G = d + s
	if base.B2i32(1023 < uint32(s))&base.B2i32(9 <= uint32(c)) == 0 {
		goto v
	}
	O = 0
	a2 = m.G0
	e = a2 - 1024
	m.G0 = e
	aq = c - 1
	if uint32(G-d) <= uint32(aq) {
		goto w
	}
	f = c + 1
	P = -1024
x:
	g = e + P
	*(*int32)(unsafe.Add(a, uint32(g+1052))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1048))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1044))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1040))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1036))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1032))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1028))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1024))) = f
	ar = P + 32
	if ar != 0 {
		P = ar
		goto x
	}
	as = 3
	at = c & as
	if uint32(as) <= uint32(aq) {
		goto y
	}
	S = O
z:
	T = c - S
	U = r + S
	ax = at
A:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*int32)(unsafe.Add(a, uint32(e+a7<<2))) = T
	V = 1
	ay = ax - V
	if ay != 0 {
		T = T - V
		U = U + V
		ax = ay
		goto A
	}
B:
	W = G - c
	if uint32(W) < uint32(d) {
		goto C
	}
	h = d
D:
	u = 0
E:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(r+u))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(h+u))))
	if a8 != a9 {
		goto F
	}
	az = u + 1
	if c != az {
		u = az
		goto E
	}
	n = h
b:
	m.G0 = e + 1024
	X = n
G:
	if X != 0 {
		C = X
		goto g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	p = i
	goto c
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ac = aR
	goto r
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	i = b
	j = aS
	goto f
t:
	af = Fn9546(m, l3, 3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if af != 2 {
		goto H
	}
	Fn9530(m, 3, 2, l3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	p = i
	goto c
H:
	F = base.B2i32(af != 0)
	goto i
g:
	o = C - d
	if F != 0 {
		goto I
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)+12))
	w = be - o
	x = Fn9485(m, w&-8+24)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	aD = x + 16
	if w != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(w+aD))) = uint8(bg)
	p = i
	goto c
u:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	aY = Fn27941(m, d, aX, s)
	a = m.M
	X = aY
	goto G
v:
	if s-c < 0 {
		goto d
	}
	ah = c - 2
	ai = G - c
	aj = 1
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	ak = c - aj
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(r+ak))))
	H = d
L:
	t = Fn27941(m, H, aZ, ai+aj-H)
	a = m.M
	if t == 0 {
		goto d
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t+ak))))
	if a1 == a0 {
		goto M
	}
N:
	ap = t + 1
	if uint32(ap) <= uint32(ai) {
		H = ap
		goto L
	}
	goto d
M:
	I = 0
	if ah == I {
		N = I
		goto j
	}
	J = j + 17
	K = t + 1
	al = ah
O:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if am == an {
		goto P
	}
	N = am - an
j:
	if N == 0 {
		C = t
		goto g
	}
	goto N
P:
	L = 1
	ao = al - L
	if ao != 0 {
		J = J + L
		K = K + L
		al = ao
		goto O
	}
	N = I
	goto j
w:
	n = O
	goto b
y:
	k = c
	Q = O
Q:
	B = r + Q
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	l = 2
	*(*int32)(unsafe.Add(a, uint32(e+a3<<(uint(l)%32)))) = k
	au = 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(B+au))))
	*(*int32)(unsafe.Add(a, uint32(e+a4<<(uint(l)%32)))) = k - au
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(B+l))))
	*(*int32)(unsafe.Add(a, uint32(e+a5<<(uint(l)%32)))) = k - l
	av = 3
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(B+av))))
	*(*int32)(unsafe.Add(a, uint32(e+a6<<(uint(l)%32)))) = k - av
	aw = 4
	R = Q + aw
	if c&-4 != R {
		k = k - aw
		Q = R
		goto Q
	}
	if at == 0 {
		goto B
	}
	S = R
	goto z
C:
	n = 0
	goto b
R:
	n = aA
	goto b
F:
	if c == u {
		goto S
	}
	aA = 0
	if h == W {
		n = aA
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(h+c))))
	bb = *(*int32)(unsafe.Add(a, uint32(e+ba<<2)))
	aB = h + bb
	if uint32(aB) <= uint32(W) {
		h = aB
		goto D
	}
	goto R
S:
	n = h
	goto b
I:
	v = Fn9485(m, o&-8+24)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	aC = v + 16
	if o != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(o+aC))) = uint8(bd)
	p = i
	goto c
T:
	base.MemoryCopy(m, aC, d, o)
	goto U
J:
	base.MemoryCopy(m, aD, C, w)
	goto K
p:
	Fn11796(m, Y)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn7934(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, al, d, z, A, am, n, an, ao, B, C, ap, c, D, o, aq int32
	var E, F, ar, as, G, H, I, J, K, L, N, at, au, p, av, q int32
	var r, aw, ax, ay, az, aA, O, aB, b, aC, P, aD, aE, aF, s, aG int32
	var t, Q, u, v, aH, e, j, R, k, S, aI, g, aJ, T, aK, aL int32
	var U, aM, V, W, X, Y, Z, aa, ab, ac, ad, aN, ae, w, x, h int32
	var af, f, i, aO, ag, aP, aQ, ah, aR, ai, aj, ak, l, aS, aT int32
	y = 0
	al = m.G0
	d = al - 16
	m.G0 = d
	z = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A-3) <= 4294967293 {
		goto g
	}
	n = l0 + 48
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if an == 6 {
		goto h
	}
	B = 1
	C = Fn9542(m, n, B)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if C != 0 {
		c = C
		goto c
	}
	J = n
	K = 9
	L = B
	N = 4
i:
	Fn9525(m, K, L, 0, N, J)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(r) <= uint32(q) {
		goto j
	}
	O = 1
	aB = base.I32_div_u_s(r-O, q)
	b = Fn11257(m, aB+O)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	P = 1
	aD = Fn11261(m, b, P, P)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	s = c + 16
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = aG + t<<4
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(v) < uint32(u) {
		goto m
	}
	aH = base.I32_div_u_s(v, u)
	e = u
	j = Q
	R = t
	k = s
	S = aH
n:
	aI = *(*int32)(unsafe.Add(a, _consts[64]))
	if aI != 0 {
		goto b
	}
	if 2 <= uint32(e) {
		goto o
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	U = *(*int32)(unsafe.Add(a, uint32(aL<<2)+uint32(_consts[54])))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if aM&64 != 0 {
		goto p
	}
	V = 262
q:
	W = U
	X = V
r:
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	*(*int32)(unsafe.Add(a, uint32(j+8))) = X
	Y = 1
	Z = R + Y
	aa = j + 16
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = k + ab
	ad = S - Y
	if ad != 0 {
		e = ab
		j = aa
		R = Z
		k = ac
		S = ad
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = aN
	w = aa
	x = Z
	h = ac
s:
	af = ae + s
	if af != h {
		goto t
	}
	l = x
u:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT + (l - aS)
	goto b
e:
	if 0 < p {
		q = p
		goto d
	}
	Fn9533(m, 2, 9211844, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
v:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = au
	goto e
f:
	J = G
	K = H
	L = I
	N = 0
	goto i
g:
	Fn9524(m, 1, 2)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		G = y
		H = z
		I = y
		goto f
	}
a:
	return
c:
	D = 1
	if A == D {
		q = D
		goto d
	}
	o = l0 - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq == 4 {
		goto w
	}
	F = 2
	ar = Fn9548(m, o, d+12, F)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto v
	}
	G = o
	H = 9
	I = F
	goto f
h:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	c = ao
	goto c
w:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	p = E
	goto e
j:
	if r == 0 {
		goto x
	}
	aw = Fn11253(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ay&64 == 0 {
		goto y
	}
z:
	Fn9591(m, l1, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
y:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
	goto z
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
l:
	Fn9438(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
m:
	ae = v
	w = Q
	x = t
	h = s
	goto s
o:
	g = Fn9488(m, e, 1, 24)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	T = g + 16
	if e != 0 {
		goto A
	}
B:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(e+T))) = uint8(aK)
	W = g
	X = 262
	goto r
A:
	base.MemoryCopy(m, T, k, e)
	goto B
p:
	V = 6
	goto q
t:
	f = af - h
	if 2 <= uint32(f) {
		goto C
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ah = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[54])))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if aR&64 != 0 {
		goto D
	}
	ai = 262
E:
	aj = ah
	ak = ai
F:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	l = x + 1
	goto u
C:
	i = Fn9488(m, f, 1, 24)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	ag = i + 16
	if f != 0 {
		goto G
	}
H:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(f+ag))) = uint8(aP)
	aj = i
	ak = 262
	goto F
G:
	base.MemoryCopy(m, ag, h, f)
	goto H
D:
	ai = 6
	goto E
}
func Fn8401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, S, b, T, U, V, t, k, g, u, v, W, w, X, x, y int32
	var Y, l, z, Z, A, B, aa, ab, ac, n, C, D, ad, c, ae, E int32
	var F, af, ag, ah, e, G, o, H, ai, aj, I, p, J, ak, K, al int32
	var am, an, ao, d, ap, L, q, aq, N, ar, O, as, P, at, h, i int32
	var au, av, aw, ax, ay, r, az, aA, aB, aC, aD, aE, aF, s, aG, aH int32
	var aI, aJ, aK, Q, aL, R, aM, aN int32
	var j int64
	_, _, _, _, _ = ap, aq, ar, as, at
	f = 0
	S = m.G0
	b = S - 4160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = f
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 4148
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 4140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 4156
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 4144
	U = Fn9560(m, T, 8719114, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t != 8 {
		l = f
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = k - 16
	u = k - 12
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w != 0 {
		goto i
	}
j:
	x = k - 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		l = g
		goto d
	}
	Fn12826(m, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	l = g
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	if z == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if A != 0 {
		goto l
	}
	n = z
m:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	if D == C {
		goto c
	}
	if n < 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[70]))
	c = m.T0[ad].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	F = Fn12133(m, D, n, E)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	if F != 0 {
		e = c
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[ag].(func(*base.Module, int32))(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	e = 0
n:
	if e != 0 {
		goto o
	}
p:
	if l3 != 0 {
		goto q
	}
	R = 0
	Fn8924(m, R, 2, 8997521, R)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 4160
	return
a:
	return
g:
	Fn12594(m, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto h
i:
	Fn12751(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto j
k:
	Fn9538(m, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
r:
	Fn9533(m, 2, 8762204, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
l:
	B = Fn12180(m, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if B == 0 {
		goto r
	}
	Fn12184(m, B)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	n = ac
	goto m
o:
	G = b + 32
	o = *(*int32)(unsafe.Add(a, _consts[72]))
	if G == 0 {
		goto s
	}
	ai = Fn27955(m, o)
	a = m.M
	if 4096 < uint32(ai+1) {
		goto t
	}
	aj = Fn27949(m, G, o)
	a = m.M
	I = aj
u:
	p = I
e:
	if p != 0 {
		goto v
	}
	d = C
w:
	ap = 25695164
	L = *(*int32)(unsafe.Add(a, _consts[73]))
	q = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = q
	aq = 25695152
	N = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = q
	ar = 25695168
	O = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = q
	as = 25695172
	P = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = 0
	at = 25695160
	h = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = 1
	i = Fn12743(m, e, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	ax = Fn12772(m, i, d, av, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto f
	}
	if t != 8 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	s = l
y:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	if d != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[73])) = L
	*(*int32)(unsafe.Add(a, _consts[74])) = N
	*(*int32)(unsafe.Add(a, _consts[75])) = O
	*(*int32)(unsafe.Add(a, _consts[76])) = P
	*(*int32)(unsafe.Add(a, _consts[77])) = h
	if h == 0 {
		goto B
	}
C:
	goto b
s:
	H = Fn27951(m, o)
	a = m.M
	if H != 0 {
		I = H
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = 48
	p = 0
	goto e
t:
	*(*int32)(unsafe.Add(a, _consts[57])) = 68
	p = 0
	goto e
v:
	J = b + 32
	ak = Fn27955(m, J)
	a = m.M
	K = ak + J
	al = int32(*(*uint8)(unsafe.Add(a, uint32(K-1))))
	if al != 47 {
		goto D
	}
E:
	an = Fn12516(m, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = an
	goto w
D:
	am = 47
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(am)
	goto E
f:
	*(*int32)(unsafe.Add(a, _consts[73])) = L
	*(*int32)(unsafe.Add(a, _consts[74])) = N
	*(*int32)(unsafe.Add(a, _consts[75])) = O
	*(*int32)(unsafe.Add(a, _consts[76])) = P
	*(*int32)(unsafe.Add(a, _consts[77])) = h
	if h == 0 {
		goto F
	}
G:
	if d != 0 {
		goto H
	}
I:
	Fn12594(m, e)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto p
x:
	r = 0
	az = Fn9570(m, l1, l2, r, r, r)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(l1)))
		s = aF - 16
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[aB].(func(*base.Module, int32))(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn12594(m, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn12751(m, i)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
z:
	aG = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[aG].(func(*base.Module, int32))(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	goto C
F:
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	goto G
H:
	aI = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[aI].(func(*base.Module, int32))(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto I
q:
	Q = 0
	Fn11869(m, Q, 8997521, Q)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8485(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, c, D, E, F, G, H, I, b, J, r, K, L, p, u, N int32
	var O, P, v, Q, w, R, x, y, q, S, T, z, s, t, A, k int32
	var l, U, B, V, W, d, X, Y, Z, aa, e, ab, ac, ad, ae, f int32
	var af, ag, ah, ai, n, aj, ak, g, al, am, an, o, ao, ap, h, aq int32
	var ar, as, i, at, au, av, j int32
	var aw, ax, ay, az, aA int64
	_ = L
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	E = Fn9560(m, D, 8622652, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, _consts[79]))
	b = Fn11502(m, H, 8395290, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	r = 2
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K == 0 {
		j = r
		goto c
	}
	L = 25636440
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = 0
	N = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if N&4 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[81]))
	R = *(*int32)(unsafe.Add(a, _consts[82]))
	x = *(*int32)(unsafe.Add(a, uint32(w+(R|p)<<2)))
	if x == -1 {
		s = u
		goto d
	}
	y = x
i:
	q = y + w
	S = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if S != p {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if T != 0 {
		goto f
	}
	t = q
g:
	if t == 0 {
		j = r
		goto c
	}
	switch l2 - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = Fn27955(m, A)
	a = m.M
	l = Fn9485(m, k&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	B = l + 16
	if k != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(k+B))) = uint8(V)
b:
	j = 262
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
e:
	m.G0 = c + 16
	return
a:
	return
d:
	t = s
	goto g
h:
	O = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(p) < uint32(O) {
		goto o
	}
p:
	t = 0
	goto g
o:
	P = *(*int32)(unsafe.Add(a, _consts[81]))
	v = P + p<<4
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if Q != 0 {
		s = v
		goto d
	}
	goto p
q:
	s = u
	goto d
f:
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if z != -1 {
		y = z
		goto i
	}
	goto q
l:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	switch W {
	case 0:
		goto r
	case 1:
		goto s
	case 2, 3, 4, 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	case 8:
		goto w
	case 9:
		goto x
	case 10:
		goto y
	default:
		j = r
		goto c
	}
k:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(ax)
	j = 4
	goto c
j:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(aw)
	j = 4
	goto c
m:
	base.MemoryCopy(m, B, A, k)
	goto n
y:
	i = Fn9460(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+25)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	aA = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aA
	av = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(av)
	goto b
x:
	h = Fn9460(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+25)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	az = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = az
	as = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(as)
	goto b
w:
	o = Fn9460(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 7234316338219869540
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto b
v:
	g = Fn9460(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+25)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ay = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ay
	an = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(an)
	goto b
u:
	n = Fn9460(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+24)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 7234298806164024681
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	goto b
t:
	f = Fn9459(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ah = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(f)+19)) = ai
	goto b
s:
	e = Fn9459(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ad = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ad
	ae = int32(*(*uint16)(unsafe.Add(a, _consts[93])))
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(ae)
	goto b
r:
	d = Fn9459(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Z = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	aa = int32(*(*uint16)(unsafe.Add(a, _consts[95])))
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(aa)
	goto b
}
func Fn9429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, s, e, av, f, aw, ax, ay, t, E, az, u, c, g, aA, F int32
	var G, H, h, aB, I, v, w, J, aC, x, K, L, aD, N, O, aE int32
	var P, b, aF, y, aG, j, Q, aH, aI, aJ, aK, k, R, aL, S, aM int32
	var z, T, U, V, W, X, Y, aN, l, Z, aO, aP, aa, n, aQ, A int32
	var o, ab, B, ac, ad, aR, C, aS, aT, ae, af, aU, aV, p, ag, ah int32
	var ai, q, aj, ak, aW, aX, aY, al, d, aZ, a0, a1, am, a2, a3, a4 int32
	var an, r, a5, ao, a6, a7, i, ap, aq, ar, as, at, au, a8 int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = 5
	e = D + l2<<(uint(s)%32)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	f = D + l1<<(uint(s)%32)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	ax = av & (aw | 254)
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = (f - ay) >> (uint(s) % 32)
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 0 <= E {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1
	P = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if P != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	return
h:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = E
l:
	c = az + u*36
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != g {
		goto m
	}
	G = 24
n:
	H = *(*int32)(unsafe.Add(a, uint32(c+G)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == l2 {
		goto c
	}
	if l2 == g {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aB != l2 {
		x = 1
		goto d
	}
	I = 28
	if l1 == h {
		v = I
		w = 32
		goto e
	}
	if l1 != g {
		goto c
	}
	v = I
	w = 24
e:
	J = c + v
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(w+c))) = aC
	*(*int32)(unsafe.Add(a, uint32(J))) = -1
c:
	x = 0
d:
	if l1 == h {
		goto p
	}
	K = h
q:
	if l1 == g {
		goto r
	}
	L = g
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l1 == aD {
		goto t
	}
u:
	if x != 0 {
		goto v
	}
w:
	if 0 <= H {
		u = H
		goto l
	}
	goto i
m:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aA == t {
		goto x
	}
	F = 32
y:
	G = F
	goto n
x:
	F = 28
	goto y
o:
	if l1 != h {
		x = 0
		goto d
	}
	v = 24
	w = 32
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	K = l2
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	L = l2
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	goto u
v:
	if l2 == L {
		goto z
	}
	N = 28
A:
	if l2 == K {
		goto B
	}
	O = N
C:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c+O))) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	goto w
z:
	N = 24
	goto A
B:
	O = 32
	goto C
j:
	b = P
D:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aF < 0 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aI = *(*int32)(unsafe.Add(a, uint32(Q+aH*56)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z = aI
	T = Q
	U = aJ
F:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if z == 0 {
		p = V
		goto f
	}
	W = z
	X = T
	Y = V
G:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l = 0
	Z = W
H:
	aO = *(*int32)(unsafe.Add(a, uint32(l+aN)))
	if l2 == aO {
		goto I
	}
	aa = Z - 1
	if aa != 0 {
		l = l + 4
		Z = aa
		goto H
	}
	n = 0
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	A = 0
	o = A
	ab = A
	B = A
K:
	ac = o + aQ
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == l2 {
		goto a
	}
	if l1 != ad {
		ae = B
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = l2
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	C = aR + o
	if B&1 == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
a:
	ae = 1
L:
	af = ab + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aV = *(*int32)(unsafe.Add(a, uint32(X+aU*56)+20))
	if uint32(af) < uint32(aV) {
		o = o + 4
		ab = af
		B = ae
		goto K
	}
	p = Y
f:
	if l3 == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ah = 24
	ai = *(*int32)(unsafe.Add(a, uint32(ag+l2*ah)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aj = ag + q*ah
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ai&(ak^-1) == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | ak
	aW = m.G0
	m.G0 = aW - 32
	aX = m.G0
	if aX < 0 {
		goto N
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	al = *(*int32)(unsafe.Add(a, uint32(aY+q<<5)+20))
	if al != 0 {
		goto O
	}
P:
	a8 = m.G0
	m.G0 = a8 + 32
g:
	if p != 0 {
		b = p
		goto D
	}
	goto k
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	k = 0
	R = j
R:
	aL = *(*int32)(unsafe.Add(a, uint32(k+aK)))
	if aL == t {
		goto S
	}
	S = R - 1
	if S != 0 {
		k = k + 4
		R = S
		goto R
	}
	W = j
	X = y
	Y = 0
	goto G
E:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = *(*int32)(unsafe.Add(a, uint32(y+aG*56)+20))
	if j != 0 {
		goto Q
	}
	p = 0
	goto f
S:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z = j
	T = y
	U = aM + k
	goto F
I:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n = aP + l
	goto J
M:
	if n == 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
		*(*int32)(unsafe.Add(a, uint32(C))) = aT
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto a
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	d = al
T:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aZ < 0 {
		goto U
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	i = a3
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aq = 24
	ar = *(*int32)(unsafe.Add(a, uint32(ap+q*aq)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+44))
	at = ap + as*aq
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if ar&(au^-1) != 0 {
		goto V
	}
W:
	if i != 0 {
		d = i
		goto T
	}
	goto P
X:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	an = am
	r = 0
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(r+a4)))
	if a5 == q {
		goto Z
	}
	ao = an - 1
	if ao != 0 {
		an = ao
		r = r + 4
		goto Y
	}
	i = 0
	goto b
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	am = *(*int32)(unsafe.Add(a, uint32(a0+a1*56)+20))
	if am != 0 {
		goto X
	}
	i = 0
	goto b
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+r)))
	i = a7
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(at))) = ar | au
	Fn9430(m, l0, as)
	a = m.M
	goto W
}
func Fn9451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, s, d, t, N, u, v, c, i, j, e, w, x, O, y, z int32
	var A, P, k, B, Q, f, l, R, S, n, T, C, U, V, W, g int32
	var D, X, E, h, Y, F, Z, G, aa, H, ab, ac, b, I, ad, ae int32
	var af, J, ag, o, K, p, ah, q, ai, aj, r, ak, al, am, an int32
	var ao float64
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = L + l3
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = s
	d = l1 + 368
	if l3 == 1 {
		goto h
	}
	u = l2 & 31
	v = 5
	c = int32(uint32(l2) >> (uint(v) % 32))
	i = l2 + l3
	j = i - 1
	e = int32(uint32(j) >> (uint(v) % 32))
	if c != e {
		goto i
	}
	B = d + c<<2
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	f = -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Q & (f<<(uint(u)%32)&int32(uint32(f)>>(uint(j^f)%32)) ^ f)
	l = i
d:
	*(*int32)(unsafe.Add(a, uint32(l1+l2<<2)+432)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l == R {
		goto j
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l1 == S {
		goto b
	}
	if s != 511 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if l1 == T {
		goto l
	}
	Fn9435(m, 8903246)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	t = d + int32(uint32(l2)>>3)&536870908
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = N & base.I32_rotl(int32(-2), l2)
	l = l2 + 1
	goto d
i:
	w = c << 2
	x = d + w
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	y = -1
	*(*int32)(unsafe.Add(a, uint32(x))) = O & int32(int64(y<<(uint(u)%32))^int64(y))
	if c+1 == e {
		goto e
	}
	z = (e + (c ^ -1)) << 2
	if z == 0 {
		goto e
	}
	base.MemoryFill(m, l1+w+372, int32(0), z)
e:
	A = d + e<<2
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	k = -1
	*(*int32)(unsafe.Add(a, uint32(A))) = P & (int32(uint32(k)>>(uint(j^k)%32)) ^ k)
	l = i
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	goto k
m:
	Fn9435(m, 8903246)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn9435(m, 8903246)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(I))) = l1
	goto b
o:
	Fn27978(m, b)
	a = m.M
	goto f
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r != 0 {
		goto p
	}
	Fn27978(m, l1)
	a = m.M
	return
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(ae) < uint32(ad) {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = af ^ (b + 12)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = J ^ ag
	K = 8
	p = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(K)%32)) ^ base.I32_rotr(o, K)
	if p&2097151 != 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ah != p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = J ^ (l1 + 12)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[ai].(func(*base.Module, int32, int32, int32))(m, q, b, 2097152)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto f
q:
	Fn9435(m, 8903246)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if U != l1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = C
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = n
	W = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	g = W - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = g
	D = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	ao = *(*float64)(unsafe.Add(a, uint32(l0)+192))
	if base.F64_lt(base.F64_convert_i32_s(D+g), base.F64_add(ao, float64(0.1))) == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = D + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = Y ^ (l1 + 12) ^ (int32(uint32((h^base.I32_rotr(h, int32(16)))&-16711936)>>(uint(F)%32)) ^ base.I32_rotr(h, F))
	return
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = E + 1
	goto c
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = aa - 2097152
	H = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if H != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = g
	goto c
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = Z - 2097152
	G = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if G == 0 {
		goto t
	}
	b = G
	I = l0 + 176
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if g != X {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if E < 4 {
		goto w
	}
	goto s
v:
	b = H
	I = l0 + 176
	goto g
a:
	return
p:
	ak = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.T0[ak].(func(*base.Module, int32, int32, int32))(m, r, l1, 2097152)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return
}
func Fn9679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, r, d, J, K, y, j, L, z, N, O, A, e, ah, P, s int32
	var ai, t, k, Q, aj, ak, f, R, S, B, l, T, C, U, V, D int32
	var g, al, W, u, am, v, n, o, X, E, Y, Z, F, b, an, c int32
	var ao, h, aa, ab, G, p, ac, H, ad, ae, I, i, ap, af, w, aq int32
	var q, x int32
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if ag == 3 {
		goto f
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if Q != 4 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(f) < 4 {
		goto i
	}
	if 1 < uint32(base.I32_popcnt(f)) {
		goto j
	}
	R = f<<2 + 12
	S = f << 3
	B = S + 16
	l = *(*int32)(unsafe.Add(a, _consts[96]))
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(B) <= uint32(T-C) {
		goto k
	}
	U = S + 32
	V = T - l
	if uint32(V) < uint32(U) {
		goto l
	}
	D = V
m:
	g = Fn9485(m, D)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[96])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D + g
	W = g + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = W + B
	u = W
n:
	if R != 0 {
		goto o
	}
p:
	am = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = am
	n = u
b:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = v + 1
	*(*int32)(unsafe.Add(a, uint32(n+v<<2)+12)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[96]))
	X = *(*int32)(unsafe.Add(a, uint32(o)+4))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 24 <= uint32(X-E) {
		goto q
	}
	Y = 40
	Z = X - o
	if uint32(Z) <= uint32(Y) {
		goto r
	}
	F = Z
s:
	b = Fn9485(m, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[96])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + F
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	c = b + 16
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	ao = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	return c
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(d) < 4 {
		goto u
	}
	if 1 < uint32(base.I32_popcnt(d)) {
		goto v
	}
	J = d<<2 + 12
	K = d << 3
	y = K + 16
	j = *(*int32)(unsafe.Add(a, _consts[96]))
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(y) <= uint32(L-z) {
		goto w
	}
	N = K + 32
	O = L - j
	if uint32(O) < uint32(N) {
		goto x
	}
	A = O
y:
	e = Fn9485(m, A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, _consts[96])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A + e
	P = e + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = P + y
	s = P
z:
	if J != 0 {
		goto A
	}
B:
	ai = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = ai
	k = s
c:
	*(*int32)(unsafe.Add(a, uint32(k+t<<2)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	return l0
u:
	t = d
	k = r
	goto c
v:
	t = d
	k = r
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(j))) = z + y
	s = z
	goto z
x:
	A = N
	goto y
a:
	return 0
A:
	base.MemoryCopy(m, s, r, J)
	goto B
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) < 4 {
		q = l0
		x = h
		goto e
	}
	if 1 < uint32(base.I32_popcnt(h)) {
		q = l0
		x = h
		goto e
	}
	aa = h<<2 + 12
	ab = h << 3
	G = ab + 16
	p = *(*int32)(unsafe.Add(a, _consts[96]))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+4))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(G) <= uint32(ac-H) {
		goto C
	}
	ad = ab + 32
	ae = ac - p
	if uint32(ae) < uint32(ad) {
		goto D
	}
	I = ae
E:
	i = Fn9485(m, I)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[96])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I + i
	af = i + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = af + G
	w = af
F:
	if aa != 0 {
		goto G
	}
H:
	aq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	q = w
	x = aq
e:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = x + 1
	*(*int32)(unsafe.Add(a, uint32(q+x<<2)+12)) = l1
	return q
g:
	if Q != 549 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if ak != 4 {
		goto d
	}
	goto h
i:
	v = f
	n = l0
	goto b
j:
	v = f
	n = l0
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l))) = C + B
	u = C
	goto n
l:
	D = U
	goto m
o:
	base.MemoryCopy(m, u, l0, R)
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 24
	c = E
	goto t
r:
	F = Y
	goto s
C:
	*(*int32)(unsafe.Add(a, uint32(p))) = H + G
	w = H
	goto F
D:
	I = ad
	goto E
G:
	base.MemoryCopy(m, w, l0, aa)
	goto H
}
func Fn9719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, T, c, U, s, V, W, A, b, h, X, B, Y, Z, aa, ab int32
	var ac, i, C, j, ad, ae, f, k, g, l, D, E, af, n, F, G int32
	var ag, ah, ai, aj, ak, H, I, al, am, an, J, t, ao, ap, aq, u int32
	var v, K, ar, o, p, q, as, at, au, w, x, y, L, z, N, av int32
	var O, aw, ax, ay, az, aA, e, P, aB, Q, R, aC, aD, aE, S, aF int32
	var aG, aH, aI int32
	var r, aJ, aK int64
	_, _, _, _, _ = Z, ao, aA, aC, aG
	d = 0
	T = m.G0
	c = T - 176
	m.G0 = c
	if l4 != 0 {
		goto f
	}
	i = d
g:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if C == 0 {
		goto h
	}
	j = Fn9485(m, C<<4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if ae == 0 {
		goto i
	}
	f = l2
	k = d
	g = d
	l = j
	D = d
j:
	E = *(*int32)(unsafe.Add(a, uint32(f+48)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	af = *(*int32)(unsafe.Add(a, uint32(f+44)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	n = *(*int32)(unsafe.Add(a, uint32(f+40)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if E&65280 == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if F&15 != 8 {
		goto k
	}
	G = 0
l:
	if G == 0 {
		goto m
	}
	Fn11800(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ai == 11 {
		goto n
	}
o:
	H = f + 32
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		goto p
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aJ
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = aq
	u = k + 1
	v = g
q:
	K = D + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if uint32(K) < uint32(ar) {
		f = f + 24
		k = u
		g = v
		l = l + 16
		D = K
		goto j
	}
	o = u
	p = v
	q = j
d:
	as = Fn9570(m, l0, l1, o, q, p)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	w = o
	x = p
	y = q
	L = as
r:
	if w != 0 {
		goto s
	}
t:
	Fn9438(m, y)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if x != 0 {
		goto u
	}
v:
	if l4 == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, _consts[9])) = ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+26)))
	if az&4 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = i
b:
	m.G0 = c + 176
	return L
f:
	U = *(*int32)(unsafe.Add(a, _consts[99]))
	s = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(U-s) <= 239 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = s + 240
	A = d
	b = s
y:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = r
	X = 60
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(X)
	B = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = 25636344
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	base.MemoryFill(m, B, h, int32(156))
	ab = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac<<30&-2147483648 | 262144
	*(*int32)(unsafe.Add(a, _consts[9])) = b
	i = b
	goto g
x:
	V = Fn10053(m, 240)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		A = 262144
		b = V
		goto y
	}
a:
	return 0
z:
	Fn11796(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	w = k
	x = g
	y = j
	L = -1
	goto r
h:
	o = d
	p = d
	q = d
	goto d
i:
	o = d
	p = d
	q = j
	goto d
k:
	G = F & 128
	goto l
m:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	goto c
n:
	aj = Fn10028(m, c, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto z
	}
	goto o
p:
	if g == 0 {
		goto A
	}
	J = I
	t = g
B:
	ao = Fn11284(m, t, J, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	u = k
	v = t
	goto q
A:
	al = Fn11253(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	J = an
	t = al
	goto B
s:
	z = y
	N = w
C:
	Fn11796(m, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	O = N - 1
	if O != 0 {
		z = z + 16
		N = O
		goto C
	}
	goto t
u:
	Fn11314(m, x)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto v
w:
	aA = 25636336
	e = *(*int32)(unsafe.Add(a, _consts[100]))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[100])) = P
	aK = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, _consts[98])) = aK
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = aB - e
	if Q == 16384 {
		goto D
	}
	S = *(*int32)(unsafe.Add(a, _consts[101]))
	if 31 < uint32(S) {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, _consts[102]))
	if Q != aF {
		goto e
	}
	aG = 25637460
	aH = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aH
	*(*int32)(unsafe.Add(a, _consts[101])) = S + 1
	*(*int32)(unsafe.Add(a, _consts[103])) = e
	goto b
D:
	R = *(*int32)(unsafe.Add(a, _consts[104]))
	if uint32(R) <= 31 {
		goto E
	}
	Fn9438(m, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
E:
	aC = 25637468
	aD = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aD
	*(*int32)(unsafe.Add(a, _consts[104])) = R + 1
	*(*int32)(unsafe.Add(a, _consts[105])) = e
	goto b
e:
	Fn9438(m, e)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var R, S, T, b, U, v, c, w, V, W, l, X, Y, n, Z, o int32
	var aa, ab, e, x, y, ac, ad, z, h, ae, A, af, f, p, ag, ah int32
	var q, ai, aj, B, C, D, ak, i, g, E, r, F, G, s, d, al int32
	var H, j, I, am, an, ao, J, ap, K, t, aq, ar, as, L, at, au int32
	var av, aw, k, N, O, u, P, Q, ax int32
	_ = S
	R = *(*int32)(unsafe.Add(a, _consts[45]))
	S = Fn9569(m, l0, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l6
	U = *(*int32)(unsafe.Add(a, _consts[45]))
	if l4 != 0 {
		goto i
	}
	v = l2
j:
	if l2 != 0 {
		goto k
	}
	c = v
l:
	w = b + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if V == 2 {
		goto m
	}
	base.MemoryCopy(m, w, l1, int32(92))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao | 4194304
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 7390 {
		goto n
	}
	K = J
o:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 7390
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = K
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if aq&64 == 0 {
		goto p
	}
q:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if as != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l3
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = L
b:
	return
a:
	return
i:
	v = U
	goto j
k:
	c = l2
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = P
	if c == P {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q | 1
	if l4 == 0 {
		goto b
	}
	if Q&16 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l4
	ax = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ax + 1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if O == 0 {
		u = k
		goto e
	}
	base.MemoryFill(m, k, int32(0), O)
	u = k
	goto e
c:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	au = Fn9485(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k = au
	N = aw | 67108864
	goto g
m:
	base.MemoryCopy(m, w, l1, int32(156))
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W&-4194433 | 4194304
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if X&64 == 0 {
		goto r
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if n != 0 {
		goto t
	}
u:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if o&1 != 0 {
		goto v
	}
	e = o
w:
	if l5 == 0 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if z == 0 {
		goto y
	}
	if e != 0 {
		f = e
		goto d
	}
	h = Fn11278(m, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if A&1 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = h
	f = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
y:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p&1 != 0 {
		goto A
	}
	q = p
B:
	if q != 0 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B&4194304 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C != c {
		goto D
	}
	D = 0
E:
	if D != 0 {
		goto c
	}
	if c != C {
		goto F
	}
G:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	i = (ak + 7) & -8
	g = *(*int32)(unsafe.Add(a, _consts[107]))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(i) <= uint32(E-r) {
		goto H
	}
	F = i + 16
	G = E - g
	if uint32(G) < uint32(F) {
		goto I
	}
	s = G
J:
	d = Fn9485(m, s)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[107])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s + d
	H = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = H + i
	j = H
K:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if I&1 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = j
M:
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k = j
	N = an & -67108865
	goto g
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	goto s
t:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	goto u
v:
	aa = *(*int32)(unsafe.Add(a, _consts[106]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+o)))
	e = ab
	goto w
x:
	if e != 0 {
		y = e
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x != 0 {
		y = x
		goto h
	}
	f = 0
	goto d
h:
	ac = Fn11278(m, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = ac
	goto d
z:
	af = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(af+A))) = h
	f = h
	goto d
A:
	ag = *(*int32)(unsafe.Add(a, _consts[106]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+p)))
	q = ah
	goto B
C:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ai != c {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if aj&4 == 0 {
		u = q
		goto e
	}
	goto c
D:
	D = B & 128
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(g))) = r + i
	j = r
	goto K
I:
	s = F
	goto J
L:
	am = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(am+I))) = j
	goto M
n:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	K = ap
	goto o
p:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	goto q
}
func Fn9886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, B, V, W, l, C, d, c, p, f, q, r, X, Y, D, Z int32
	var E, b, F, aa, ab, G, g, h, s, H, I, J, t, ac, K, ad int32
	var ae, i, u, v, af, ag, L, ah, N, j, ai, aj, k, w, x, ak int32
	var al, O, am, P, e, an, ao, ap, aq, ar, Q, R, as, at, n, au int32
	var av, aw, y, z, S, ax, o, T, A int32
	var ay int64
	_ = U
	U = 25635584
	B = *(*int32)(unsafe.Add(a, _consts[108]))
	if B <= 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, _consts[109]))
	W = *(*int32)(unsafe.Add(a, _consts[110]))
	l = V + W*(B-1)
i:
	if l == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, _consts[109]))
	if uint32(l) < uint32(C) {
		A = l0
		goto b
	}
	d = l0
	c = l
k:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch p - 159 {
	case 0:
		goto l
	case 1, 2:
		goto m
	case 3:
		goto n
	default:
	}
	if p == 62 {
		A = d
		goto b
	}
m:
	if 2 <= d {
		goto o
	}
	return 1
h:
	l = 0
	goto i
j:
	return 1
b:
	return base.B2i32(A == 0)
p:
	A = o
	goto b
c:
	T = c - 12
	if uint32(C) <= uint32(T) {
		d = o
		c = T
		goto k
	}
	goto p
d:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	o = d
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	goto d
f:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if as != 6 {
		y = R
		goto g
	}
	at = *(*int32)(unsafe.Add(a, _consts[111]))
	n = m.T0[at].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if av&64 == 0 {
		y = n
		goto g
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(aw)
	y = n
g:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	z = Q + h<<4
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	S = h
	goto e
q:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+124))
	Q = ar
	goto f
o:
	if p != 0 {
		goto r
	}
s:
	o = d - 1
	goto c
l:
	i = *(*int32)(unsafe.Add(a, _consts[112]))
	u = *(*int32)(unsafe.Add(a, uint32(i)+64))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = u + 1
	v = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(u) < uint32(v) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = v << 2
	ag = *(*int32)(unsafe.Add(a, uint32(i)+68))
	L = Fn9486(m, ag, v*112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = L
	N = L
u:
	j = N + u*28
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 671
	ai = *(*int32)(unsafe.Add(a, _consts[97]))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ai
	o = d
	goto c
n:
	f = *(*int32)(unsafe.Add(a, _consts[112]))
	q = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = q + 1
	r = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(q) < uint32(r) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = r << 2
	Y = *(*int32)(unsafe.Add(a, uint32(f)+68))
	D = Fn9486(m, Y, r*112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = D
	E = D
w:
	b = E + q*28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33554594
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	aa = *(*int32)(unsafe.Add(a, _consts[97]))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	if l1 == F {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(G)
	if G == 1 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = ae
	goto e
v:
	X = *(*int32)(unsafe.Add(a, uint32(f)+68))
	E = X
	goto w
a:
	return 0
x:
	g = *(*int32)(unsafe.Add(a, _consts[112]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+116))
	*(*int32)(unsafe.Add(a, uint32(g)+116)) = h + 1
	s = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(h) < uint32(s) {
		goto q
	}
	H = s
	I = s << 4
y:
	J = I + 256
	t = H + 16
	if uint32(t) <= uint32(h) {
		H = t
		I = J
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = t
	ac = *(*int32)(unsafe.Add(a, uint32(g)+124))
	K = Fn9486(m, ac, J)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = K
	Q = K
	goto f
t:
	af = *(*int32)(unsafe.Add(a, uint32(i)+68))
	N = af
	goto u
r:
	k = *(*int32)(unsafe.Add(a, _consts[112]))
	w = *(*int32)(unsafe.Add(a, uint32(k)+64))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = w + 1
	x = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(w) < uint32(x) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = x << 2
	al = *(*int32)(unsafe.Add(a, uint32(k)+68))
	O = Fn9486(m, al, x*112)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = O
	P = O
A:
	e = P + w*28
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 8589934591
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+26)) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ao
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aq
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(ap)
	goto s
z:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+68))
	P = ak
	goto A
}
func Fn10296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, j, u, v, S, g, h, w, x, y, z, b, k, A, T, U int32
	var l, V, B, W, C, X, Y, Z, aa, d, ab, ac, ad, ae, n, af int32
	var D, ag, E, ah, ai, aj, F, ak, G, al, am, an, ao, o, ap, H int32
	var aq, I, ar, as, at, au, e, av, aw, ax, ay, az, J, aA, aB, c int32
	var f, aC, K, aD, aE, aF, aG, p, aH, i, aI, aJ, aK, q, aL, aM int32
	var r, L, aN, aO, s, aP, N, aQ, O, aR, aS, aT, aU, aV, t, aW int32
	var P, aX, Q, aY, aZ, a0 int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + R
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if u == 12 {
		goto l
	}
	g = j
	h = u
m:
	w = h & 255
	if w == 7 {
		goto n
	}
	if w == 10 {
		goto o
	}
	b = g
	k = h
p:
	A = k & 255
	if A != 8 {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10285(m, d, 0, l0+ac, l1, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if af == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ag - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	F = aj - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto b
	}
	Fn11591(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aW == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aX - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11795(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	return a0 + 56
l:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	g = v
	h = S
	goto m
c:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aP == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aT == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aU)+8)) = 1
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aC) < 2 {
		goto r
	}
	K = Fn11278(m, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aE&64 != 0 {
		p = K
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aF - 1
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	p = aG
i:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = Fn11300(m, p, l0+aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if i == 0 {
		goto s
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aM
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if L&65280 == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aN + 1
	goto b
n:
	c = g
	goto d
o:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		c = y
		goto d
	}
	b = y
	k = z
	goto p
t:
	if uint32(k&255) <= 2 {
		goto u
	}
	Fn10286(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
q:
	if A != 6 {
		goto t
	}
	Fn10295(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if V == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	C = W - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z&6 == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = 0
	goto b
a:
	return 0
u:
	if h&255 != 10 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if al == 0 {
		goto e
	}
	am = Fn10094(m, G)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ap == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aq - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if at&6 == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+au)+8)) = 0
	goto b
e:
	e = Fn11253(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if aw != 2 {
		c = b
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	J = az - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		c = b
		goto d
	}
	Fn11314(m, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
r:
	p = f
	goto i
s:
	Fn10086(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, l, t, u, Q, h, k, v, w, x, y, c, n, z, R, S int32
	var T, e, U, A, o, V, W, X, p, Y, Z, B, aa, C, ab, ac int32
	var ad, ae, af, f, ag, ah, ai, aj, ak, D, al, am, b, i, an, ao int32
	var ap, aq, ar, E, F, as, d, at, au, av, G, aw, H, ax, ay, I int32
	var az, j, aA, aB, aC, J, g, aD, aE, aF, K, aG, aH, q, aI, aJ int32
	var r, L, aK, aL, aM, aN, s, aO, N, aP, O, aQ, aR, aS int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + P
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if t == 12 {
		goto j
	}
	h = l
	k = t
k:
	v = k & 255
	if v == 7 {
		goto l
	}
	if v == 10 {
		goto m
	}
	c = h
	n = k
n:
	z = n & 255
	if z != 8 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + A
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch V {
	case 0:
		goto p
	default:
		p = o
	case 10:
		goto q
	}
g:
	Fn10285(m, e, 0, p, l1, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	B = Z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto b
	}
	Fn11591(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aO == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aP - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aS + 56
j:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	h = u
	k = Q
	goto k
c:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 1
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(an) < 2 {
		goto i
	}
	ao = Fn11278(m, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aq&64 != 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ar - 1
i:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	F = l0 + E
	as = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if as != 0 {
		j = F
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if at&64 != 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = au + 1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = av
s:
	Fn10097(m, G, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	H = 25636024
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ax&64 != 0 {
		j = H
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	I = ay - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		j = H
		goto e
	}
	Fn11314(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
l:
	b = h
	goto d
m:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	x = w + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if y == 7 {
		b = x
		goto d
	}
	c = x
	n = y
	goto n
t:
	if uint32(n&255) <= 2 {
		goto u
	}
	Fn10286(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
o:
	if z != 6 {
		goto t
	}
	Fn10295(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S&6 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	goto b
a:
	return 0
q:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	p = X + 8
	goto g
p:
	Fn10097(m, A, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = 25636024
	goto g
u:
	if k&255 != 10 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if ab == 0 {
		goto f
	}
	ac = Fn10094(m, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae&6 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 0
	goto b
f:
	f = Fn11253(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ah != 2 {
		b = c
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	D = ak - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		b = c
		goto d
	}
	Fn11314(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
e:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aB == 10 {
		goto v
	}
	J = j
w:
	g = Fn11300(m, aA, J)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aF != 0 {
		goto y
	}
z:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aH == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aJ
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if L&65280 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aK + 1
	goto b
r:
	G = E
	goto s
v:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	J = aC + 8
	goto w
x:
	Fn10086(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
y:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aG + 1
	goto z
}
func Fn10304(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, f, L, k, n, x, y, z, b, o, N, O, P, g, Q, R int32
	var S, T, U, A, V, B, W, X, Y, Z, aa, h, ab, ac, ad, ae int32
	var af, C, ag, ah, c, i, ai, D, aj, ak, al, am, q, an, d, ao int32
	var p, ap, aq, r, ar, as, at, au, av, E, aw, s, ax, e, t, ay int32
	var F, az, l, aA, u, aB, aC, v, G, aD, j, aE, H, aF, aG, aH int32
	var aI, aJ, aK, w, aL, I, aM, J, aN, aO, aP int32
	K = m.G0
	f = K - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + L
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if n == 7 {
		goto k
	}
	if n == 10 {
		goto l
	}
	b = k
	o = n
m:
	if o != 8 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10285(m, g, l0+R, S, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	A = U - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto b
	}
	Fn11591(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aL == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aM - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn11795(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return aP + 56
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
		goto o
	}
	D = Fn11278(m, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ak&64 != 0 {
		q = D
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = al - 1
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	q = am
g:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10291(m, q, l0+an, l0)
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
		goto h
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aq == 10 {
		goto p
	}
	s = d
q:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	e = s
h:
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if F&65280 == 0 {
		l = e
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = az + 1
	l = e
i:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aA == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + aC
	G = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	if G&65280 == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aD + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	H = aE - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H == 0 {
		goto r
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
k:
	c = k
	goto c
l:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		c = y
		goto c
	}
	b = y
	o = z
	goto m
s:
	if uint32(o) <= 2 {
		goto t
	}
	Fn10286(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
n:
	if o != 6 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10284(m, b, l0+N, O, l1, l0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	return 0
t:
	if n != 10 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if W == 0 {
		goto e
	}
	X = Fn10094(m, B)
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
	C = af - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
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
o:
	q = i
	goto g
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ar != 0 {
		goto u
	}
	E = r + 8
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if aw == 0 {
		e = E
		goto h
	}
	s = E
	goto q
u:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	au = Fn10099(m, d, p, 1, int32(uint32(at)>>31), f+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = au
	goto i
r:
	Fn11795(m, j)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, U, V, n, v, w, W, o, h, x, y, z, A, f, c, X int32
	var B, Y, Z, aa, ab, C, d, D, ac, ad, ae, b, af, ag, ah, ai int32
	var aj, E, ak, F, G, al, am, H, an, g, ao, i, ap, j, I, J int32
	var aq, ar, e, as, p, K, at, au, k, av, aw, ax, ay, l, az, q int32
	var aA, aB, r, L, aC, aD, aE, s, aF, N, aG, O, aH, aI, aJ, aK int32
	var t, aL, P, aM, Q, aN, aO, aP, aQ, aR, u, aS, R, aT, S, aU int32
	var aV, aW, aX int32
	_ = ax
	T = m.G0
	m.G0 = T - 32
	U = m.G0
	if U < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + V
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if v == 12 {
		goto l
	}
	o = v
	h = n
m:
	x = o & 255
	if x != 7 {
		goto n
	}
	f = h
o:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(X) < 2 {
		goto p
	}
	B = Fn11278(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		g = B
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa - 1
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	g = ab
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn10357(m, g, l0+ao, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if I&6 != 0 {
		goto q
	}
	switch I - 1 {
	case 0:
		goto r
	default:
		e = 0
	case 7:
		goto s
	}
d:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if as != 10 {
		k = i
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	K = p + 8
	at = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if at == 0 {
		k = K
		goto g
	}
	Fn10346(m, p, e, l1, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = K
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aB
	L = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if L&65280 == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + 1
h:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aD&6 == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aF == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aG - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aS == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aT - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11795(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = m.G0
	m.G0 = aX + 32
	return aW + 56
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	o = W
	h = w
	goto m
e:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aJ&6 == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aL == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aM - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11795(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aP == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aQ)+8)) = 1
	goto b
j:
	D = C & 255
	if D == 8 {
		goto u
	}
	if uint32(D) <= 2 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + F
	al = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if al != 0 {
		goto w
	}
	Fn10097(m, F, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	H = 25636024
x:
	Fn10354(m, d, H, l1, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
n:
	if x != 10 {
		C = o
		d = h
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = y + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if A != 7 {
		C = A
		d = z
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
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10353(m, ac, l0+ad, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
v:
	b = Fn11253(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if ag != 2 {
		g = b
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	E = aj - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		g = b
		goto c
	}
	Fn11314(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
w:
	H = G
	goto x
q:
	e = l0 + j
	goto d
s:
	J = l0 + j
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if aq != 0 {
		e = J
		goto d
	}
	Fn10097(m, j, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = 25636024
	goto d
r:
	e = j
	goto d
g:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[115])))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, k, k, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = k
	goto t
}
func Fn10556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, d, ai, e, aj, o, r, E, F, G, j, h, ak, H, al, am int32
	var an, ao, c, I, f, s, p, ap, t, u, i, J, v, K, w, L int32
	var x, N, O, P, y, aq, Q, z, R, S, q, ar, g, as, at, au int32
	var av, aw, ax, ay, az, k, aA, aB, aC, T, aD, aE, aF, l, aG, aH int32
	var aI, U, aJ, aK, aL, aM, V, A, aN, aO, W, B, X, Y, aP, Z int32
	var aa, aQ, aR, ab, aS, aT, aU, n, ac, aV, aW, aX, C, aY, ad, aZ int32
	var ae, a0, a1, a2 int32
	var b, af, D, ag float64
	_, _, _ = at, aG, aV
	ah = m.G0
	d = ah - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aj
	r = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if r != 7 {
		goto m
	}
	j = o
n:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ak) < 2 {
		goto o
	}
	H = Fn11278(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if am&64 != 0 {
		c = H
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = an - 1
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	c = ao
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if I != 6 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	s = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < s {
		l = f
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s <= 47 {
		goto q
	}
r:
	t = f + 16
	u = d + 12
	i = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	v = base.B2i32(J == 45)
	K = t + v
	w = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if base.B2i32(w == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		g = i
		goto c
	}
	L = p - v
	if 10 < L {
		g = i
		goto c
	}
	if base.B2i32(L == 10)&base.B2i32(51 <= w) != 0 {
		g = i
		goto c
	}
	x = w - 48
	*(*int32)(unsafe.Add(a, uint32(u))) = x
	if J == 45 {
		goto s
	}
	N = 1
t:
	if p != N {
		goto u
	}
	q = x
v:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ar == 45 {
		goto w
	}
	if q < 0 {
		g = i
		goto c
	}
x:
	g = 1
c:
	if g == 0 {
		l = f
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = Fn11311(m, c, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = l0 + aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if aY == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	Fn11795(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	return a2 + 28
i:
	aV = Fn11311(m, c, ac)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	ac = n
	goto i
j:
	if A == 0 {
		goto y
	}
	W = V
	B = A
z:
	X = B & 255
	if X != 8 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(W)))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+52))
	m.T0[aT].(func(*base.Module, int32, int32))(m, ab, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
m:
	if r != 10 {
		V = o
		A = r
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G != 7 {
		V = F
		A = G
		goto j
	}
	j = F
	goto n
o:
	c = h
	goto g
a:
	return 0
B:
	Fn10552(m, e)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
C:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	Fn11863(m, 2, 9241943, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	n = aL
	goto e
D:
	n = 1
	goto e
E:
	n = 0
	goto e
d:
	aG = Fn11308(m, c, l)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
F:
	aF = *(*int32)(unsafe.Add(a, _consts[52]))
	l = aF
	goto d
G:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aw&64 == 0 {
		goto H
	}
I:
	b = *(*float64)(unsafe.Add(a, uint32(e)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto J
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto K
	}
	k = base.I32_trunc_sat_f64_s(b)
k:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		goto f
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto f
	}
	if base.F64_eq(b, base.F64_convert_i32_s(k)) != 0 {
		goto f
	}
	Fn11643(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aB&64 != 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aC - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	Fn11314(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
L:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	n = av
	goto e
p:
	switch I - 1 {
	case 0:
		goto F
	case 1:
		goto E
	case 2:
		goto D
	case 3:
		goto L
	case 4:
		goto G
	default:
		goto B
	case 8:
		goto C
	}
q:
	if s != 45 {
		l = f
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ap-58)&255) < 246 {
		l = f
		goto d
	}
	goto r
s:
	N = 2
	goto t
u:
	O = v ^ -1 + p
	P = x
	y = K + 1
M:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Q = (aq - 48) & 255
	if 9 < uint32(Q) {
		g = i
		goto c
	}
	z = P*10 + Q
	*(*int32)(unsafe.Add(a, uint32(u))) = z
	R = 1
	S = O - R
	if S != 0 {
		O = S
		P = z
		y = y + R
		goto M
	}
	q = z
	goto v
w:
	if q-1 < 0 {
		g = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0 - q
	goto x
H:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
	goto I
J:
	Fn11644(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	k = 0
	goto k
K:
	Fn11644(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	af = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), af)), b)
	if base.F64_lt(D, float64(0)) != 0 {
		goto N
	}
	ag = D
O:
	k = base.I32_trunc_sat_f64_u(ag)
	goto k
N:
	ag = base.F64_add(base.F64_ceil(D), af)
	goto O
l:
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	if aE == 0 {
		ac = k
		goto i
	}
	goto b
y:
	Fn10091(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	W = 25636024
	B = aO
	goto z
A:
	if X == 6 {
		goto P
	}
	Z = B & 255
	if 3 <= uint32(Z) {
		goto Q
	}
	if Z != 2 {
		goto b
	}
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
P:
	Y = 0
	Fn11869(m, Y, 8508018, Y)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
Q:
	aa = 0
	Fn11869(m, aa, 8839765, aa)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, X, B, o, i, t, p, Y, C, k, Z, g, b, aa, D, E int32
	var f, ab, u, ac, ad, F, ae, l, c, af, G, ag, H, ah, ai, aj int32
	var ak, d, al, am, an, ao, I, ap, v, aq, ar, J, as, at, au, K int32
	var av, aw, ax, L, ay, az, aA, w, aB, q, aC, aD, N, aE, aF, O int32
	var x, aG, aH, P, aI, Q, aJ, R, aK, r, y, aL, j, S, z, aM int32
	var T, aN, U, V, W, A, aO, h, n, aP, e int32
	s = 0
	X = m.G0
	B = 16
	o = X - B
	m.G0 = o
	i = l0 + B
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == s {
		k = s
		goto c
	}
	p = t
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p+(i-1)))))
	if 58 != Y {
		goto k
	}
	k = i + p - 1
c:
	if uint32(k) <= uint32(i) {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k-1))))
	if Z != 58 {
		goto d
	}
	g = k + (i ^ -1)
	b = Fn9485(m, g&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	D = b + 16
	if g != 0 {
		goto l
	}
m:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(g+D))) = uint8(E)
	f = Fn10048(m, b, E, 512)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if f == 0 {
		goto n
	}
	l = t - g - 2
	c = Fn9485(m, l&-8+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	G = c + 16
	if l != 0 {
		goto o
	}
p:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l+G))) = uint8(ag)
	H = *(*int32)(unsafe.Add(a, uint32(f)+260))
	if H != 0 {
		goto q
	}
	aj = Fn11576(m, f, c, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = aj
r:
	if d == 0 {
		goto s
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if at&64 != 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	K = au - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto e
	}
	Fn9438(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aw&64 != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	L = ax - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto f
	}
	Fn9438(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
f:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&16 == 0 {
		goto t
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O != 2 {
		j = d
		S = O
		z = f
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if x&1 != 0 {
		goto v
	}
	P = x
w:
	if P != 0 {
		r = d
		y = f
		goto g
	}
	Fn10109(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	r = d
	y = f
g:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	j = r
	S = aL
	z = y
u:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+44))
	T = l1 + aM + 3
	if S&255 != 1 {
		goto x
	}
	W = T
y:
	A = W << 4
	aO = *(*int32)(unsafe.Add(a, _consts[99]))
	h = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(aO-h) < uint32(A) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = h + A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 33554432
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	e = h
b:
	m.G0 = o + 16
	return e
d:
	Q = Fn10107(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if Q != 0 {
		r = Q
		y = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = l0
	R = 0
	Fn11869(m, R, 9256277, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = R
	goto b
k:
	C = p - 1
	if C != 0 {
		p = C
		goto j
	}
	k = s
	goto c
a:
	return 0
l:
	base.MemoryCopy(m, D, i, g)
	goto m
n:
	u = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ac&64 != 0 {
		e = u
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	F = ad - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		e = u
		goto b
	}
	Fn9438(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = u
	goto b
o:
	base.MemoryCopy(m, G, g+i+2, l)
	goto p
q:
	ah = m.T0[H].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = ah
	goto r
s:
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	if al == 0 {
		goto A
	}
B:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if an&64 != 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	I = ao - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto h
	}
	Fn9438(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
h:
	v = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aq&64 != 0 {
		e = v
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	J = ar - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		e = v
		goto b
	}
	Fn9438(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = v
	goto b
A:
	Fn10083(m, f, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto B
t:
	Fn10084(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aB&4 == w {
		e = w
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aC&64 != 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	N = aD - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	if N != 0 {
		goto i
	}
	Fn9438(m, q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
i:
	Fn11569(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = w
	goto b
v:
	aG = *(*int32)(unsafe.Add(a, _consts[106]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+x)))
	P = aH
	goto w
x:
	aN = *(*int32)(unsafe.Add(a, uint32(j)+60))
	U = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(U) < uint32(l1) {
		goto C
	}
	V = l1
D:
	W = aN + T - V
	goto y
C:
	V = U
	goto D
z:
	n = Fn10053(m, A)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 33816576
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	e = n
	goto b
}
func Fn10985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, d, W, c, X, Y, Z, aa, ab, v, ac, ad, w, x, ae, af int32
	var ag, e, ah, y, ai, z, A, aj, ak, h, p, B, al, C, q, D int32
	var i, j, am, E, an, ao, F, r, G, s, k, b, ap, H, I, J int32
	var aq, ar, as, K, L, N, O, P, at, au, av, aw, t, ax, ay, az int32
	var aA, u, Q, aB, aC, aD, aE, aF, aG, aH, aI, l, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, R, g, n, aX, aY, o int32
	var S, T, U, aZ, a0, a1, a2, a3, a4, a5, a6, f int32
	V = m.G0
	d = V - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = Fn10044(m, 0, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = aa + ab
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if c == ac {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x != 6 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if ah&1 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if y == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, _consts[106]))
	z = *(*int32)(unsafe.Add(a, uint32(ai+y)))
	if z != 0 {
		goto o
	}
p:
	aj = Fn9563(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = aj
g:
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p+(B|al)<<2)))
	if C == -1 {
		goto q
	}
	q = C + p
	D = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if D == e {
		s = q
		goto h
	}
	i = q
	j = D
r:
	am = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if am != B {
		goto d
	}
	if j == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E != an {
		goto d
	}
	ao = Fn27942(m, j+16, e+16, E)
	a = m.M
	if ao == 0 {
		s = i
		goto h
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F == -1 {
		goto s
	}
	r = F + p
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if G != e {
		i = r
		j = G
		goto r
	}
	s = r
h:
	k = s
i:
	if k == 0 {
		goto t
	}
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	I = 1
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J&I != 0 {
		goto u
	}
	if J&4 != 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	as = Fn11567(m, ar, H)
	a = m.M
	K = as
w:
	L = K
x:
	if L == 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t&2 != 0 {
		goto z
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
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC == 2 {
		goto A
	}
B:
	Fn10077(m, b, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF == 2 {
		goto C
	}
D:
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	if aH != 0 {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = aI
j:
	if l&268435456 == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if aJ == 0 {
		goto c
	}
	if l&4096 != 0 {
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aK != 2 {
		goto c
	}
	aL = Fn9565(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != -1 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aN)+8)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aO
b:
	m.G0 = d + 48
	return f
a:
	return 0
l:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Y)+8)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Z
	goto b
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	Fn11869(m, 0, 9030561, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a5)+8)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = a6
	goto b
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = a2
	goto b
e:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + aY
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if S&65280 == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if T&15 != 8 {
		goto F
	}
	U = 0
G:
	if U == 0 {
		goto H
	}
	Fn11800(m, o)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
k:
	f = l1 + 28
	goto b
m:
	ad = *(*int32)(unsafe.Add(a, uint32(v+4)))
	g = ad
	goto e
n:
	Fn10063(m, x)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ag
	goto b
f:
	h = c + 132
	goto g
o:
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A != 0 {
		h = A
		goto g
	}
	goto p
q:
	k = 0
	goto i
s:
	k = 0
	goto i
u:
	K = I
	goto w
v:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = base.B2i32(aq == H)
	goto x
y:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N&4 != 0 {
		goto I
	}
	O = 8905830
J:
	if N&1 != 0 {
		goto K
	}
	P = O
L:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = P
	Fn11869(m, 0, 9030427, d+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aw
	goto b
I:
	O = 8788201
	goto J
K:
	P = 8968932
	goto L
z:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ax
	Fn11869(m, 0, 8401112, d+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+az)+8)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aA
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u | 16
	goto B
C:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG & -17
	goto D
c:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aP != 11 {
		goto M
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aR = Fn9564(m, b, e, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 0
		aU = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = aU
		goto b
	}
M:
	if Q != 0 {
		g = b
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = aV + aW
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	g = b
	goto e
F:
	U = T & 128
	goto G
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ + 1
	goto k
}
func Fn11296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, Q, R, S, T, e, U, V, W, X, Y, b, Z, aa, ab int32
	var ac, ad, ae, af, h, ag, ah, o, ai, aj, ak, c, al, am, an, ao int32
	var p, q, r, i, s, ap, t, aq, u, v, j, ar, as, w, at, au int32
	var av, x, y, z, f, aw, A, ax, ay, az, B, C, aA, aB, aC, aD int32
	var D, E, F, G, H, k, I, J, K, L, N, aE, aF, aG, aH, O int32
	var P, g int32
	var d int64
	_, _, _, _ = S, V, X, au
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l&4 != 0 {
		goto g
	}
	if l&8 != 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t+(aq|l1)<<2)))
	if u != -1 {
		goto i
	}
j:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(at) < uint32(ap) {
		goto b
	}
	au = Fn11287(m, l0, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = x * 24
	f = y + z
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = (aw | l1) << 2
	ax = *(*int32)(unsafe.Add(a, uint32(y+A)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ay+A))) = z
	az = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if az <= l1 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	O = aB
	P = aC
	g = f
m:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	return g
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = l1 << 4
	F = D + E
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(G) < uint32(l1) {
		goto n
	}
d:
	L = 1
	N = l1 + L
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aE + L
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aH
	O = aF
	P = aG
	g = F
	goto m
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(n) {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto c
	}
	if uint32(e) <= uint32(int32(uint32(l1)>>1)) {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(U) <= uint32(int32(uint32(e)>>1)) {
		goto e
	}
	V = Fn11259(m, l0, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+l1<<4)+8)))
	if R != 0 {
		goto p
	}
	S = Fn11266(m, l0, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
p:
	return 0
a:
	return 0
e:
	if uint32(e) <= uint32(n) {
		goto q
	}
r:
	X = Fn11266(m, l0, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e << 1
	goto r
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(b) {
		goto s
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ai&128 != 0 {
		goto t
	}
	if b == 8 {
		goto u
	}
	an = Fn9485(m, b<<5)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	p = an
v:
	q = 0
	r = q - b<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	i = b << 3
	s = p + i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	if i == q {
		goto b
	}
	base.MemoryFill(m, s+r<<2, int32(255), i)
	goto b
s:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Z&128 != 0 {
		goto w
	}
	if b == 8 {
		goto x
	}
	ae = Fn9485(m, b<<4|8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = ae
f:
	ag = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = h - ah<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(o-8))) = -1
	goto c
w:
	aa = Fn9436(m, b<<4|8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = aa
	goto f
x:
	ac = Fn9469(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = ac
	goto f
t:
	aj = Fn9436(m, b<<5)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = aj
	goto v
u:
	c = Fn9472(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	am = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(am)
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
	v = u
y:
	j = v + t
	ar = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ar != l1 {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if as == 0 {
		return 0
	}
z:
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if w != -1 {
		v = w
		goto y
	}
	goto j
k:
	B = l1 + 1
	if B < l1 {
		goto A
	}
	C = B
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
	goto l
A:
	C = 2147483647
	goto B
n:
	H = G << 4
	k = D + H + 8
	I = E - H
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	J = 16
	K = I - J
	if K != 0 {
		k = k + J
		I = K
		goto C
	}
	goto d
	goto d
}
func Fn11695(m *base.Module, l0 int32) {
	a := m.M
	var E, c, b, h, i, j, f, k, F, G, H, I, g, J, K, L int32
	var l, N, n, O, P, o, Q, p, R, q, S, T, U, e, V, W int32
	var X, Y, r, Z, s, aa, ab, ac, t, ad, ae, af, ag, ah, ai, aj int32
	var u, v, ak, al, am, an, ao, ap, w, aq, x, y, ar, as, at, au int32
	var av, z, A, aw, B, C, ax, ay, az, D, d, aA int32
	var aB, aC float64
	var aD, aE, aF int64
	E = m.G0
	c = E - 32
	m.G0 = c
	b = l0
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 8 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(v)+92))
	if ak != 0 {
		goto i
	}
	x = u
	y = v
j:
	ar = *(*int32)(unsafe.Add(a, uint32(y)+72))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, x, c+8, 19)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto e
	}
	Fn11796(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	aF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	goto d
a:
	m.G0 = c + 32
	return
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	goto a
l:
	base.Wasm_trap_unreachable()
	for {
	}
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
	d = D
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn11871(m, 8563473, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto a
e:
	goto m
h:
	switch h - 2 {
	case 0, 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5, 7:
		goto e
	case 6:
		goto l
	case 8:
		goto J
	default:
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11863(m, 2, 9065501, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	Fn11796(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	goto a
J:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	b = aj + 8
	goto d
F:
	aE = *(*int64)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11863(m, 2, 9065413, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	Fn11796(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	goto a
I:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k == 0 {
		goto K
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if I <= 57 {
		goto L
	}
	e = f
M:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if V&64 == 0 {
		goto N
	}
O:
	Fn11863(m, 8192, 8911995, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	if Y != 0 {
		goto P
	}
	Fn11796(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ac&64 != 0 {
		goto Q
	}
	t = 262
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	goto a
H:
	aB = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(aB, float64(-1))
	goto a
G:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = i - 1
	if j < i {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	goto a
K:
	Fn11863(m, 8192, 8968464, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	if G != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(b))) = -1
		goto a
	}
b:
	return
L:
	g = 0
	J = Fn11629(m, f+16, k, c+28, c+8, g, g, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	switch J - 4 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	e = U
	goto M
T:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if Q == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	q = R - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	aC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(aC, float64(-1))
	goto a
S:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if L == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	n = N - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o != -2147483648 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(b))) = o - 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	goto a
N:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
	goto O
P:
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if r&64 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	s = Z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto a
	}
	if r&128 != 0 {
		goto U
	}
	Fn9438(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
U:
	Fn27978(m, e)
	a = m.M
	goto a
Q:
	t = 6
	goto R
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+20))
	an = *(*int32)(unsafe.Add(a, uint32(am)+92))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, b, b, c+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(w)+20))
	x = w
	y = aq
	goto j
C:
	D = 8704188
	goto E
q:
	d = 8779819
	goto c
p:
	d = 8799752
	goto c
x:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	d = 8493834
	goto c
B:
	d = 8894789
	goto c
A:
	d = 8890053
	goto c
u:
	d = 8414624
	goto c
z:
	d = 8837936
	goto c
y:
	d = 8838188
	goto c
w:
	d = 8868385
	goto c
t:
	d = 8757634
	goto c
s:
	d = 8493975
	goto c
r:
	d = 8459706
	goto c
v:
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	d = az + 16
	goto c
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	C = aw
	goto o
}
func Fn11924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, W, d, c, X, y, h, Y, Z, i, aa, z, A, ab, B, C int32
	var ac, ad, ae, af, ag, ah, b, ai, D, u, aj, g, E, j, k, ak int32
	var F, al, G, am, o, H, I, an, J, ao, p, ap, aq, q, l, ar int32
	var as, at, au, av, aw, ax, ay, n, K, v, L, w, az, N, aA, O int32
	var aB, aC, aD, P, aE, Q, aF, R, S, r, aG, aH, T, x, s, U int32
	var aI, aJ, aK, aL, aM, aN, e int32
	var f, V int64
	_, _, _, _ = ah, ax, aJ, aM
	t = 0
	W = m.G0
	d = W - 48
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == X {
		goto i
	}
	O = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[116]))))
	if aB&4 != 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	R = *(*int32)(unsafe.Add(a, uint32(Q+(aF|l1)<<2)))
	if R == -1 {
		x = O
		goto c
	}
	S = R
k:
	r = S + Q
	aG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aG != l1 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aH != 0 {
		goto e
	}
	s = r
f:
	if s == 0 {
		e = t
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if l2&1 != 0 {
		goto l
	}
g:
	if l2&2 == 0 {
		e = t
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = t
b:
	m.G0 = d + 48
	return e
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	h = Fn9514(m, 1, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	i = Fn12008(m, Z, h, d+28)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if i < 0 {
		goto m
	}
	af = Fn8974(m, i, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto n
	}
	b = Fn9436(m, 376)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	D = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	Fn8970(m, h, D, d+32, u, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if g != 0 {
		goto o
	}
	p = Fn9436(m, 24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 45
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(aq)
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(p))) = 644245094401
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
d:
	q = b + 20
	l = 0
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*uint16)(unsafe.Add(a, uint32(q)+18)) = uint16(l)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(l)
	ar = 17
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(ar)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	Fn11252(m, b+108, l, 8679, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn11252(m, b+152, 0, 8679, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = -1
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+360)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 16
	Fn11919(m, 3, 8903443, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b
	ax = Fn11302(m, c+16444, i, d+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 1023 < n {
		goto h
	}
	K = c + 8
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = K + v<<2
	if v != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v + 1
h:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	if aA < n {
		goto r
	}
s:
	e = 0
	goto b
a:
	return 0
m:
	Fn27978(m, h)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[57]))
	if z == 6 {
		e = 0
		goto b
	}
	A = -1
	ab = *(*int32)(unsafe.Add(a, _consts[121]))
	if ab < 2 {
		e = A
		goto b
	}
	B = 0
	C = Fn8972(m, z, B, B)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	Fn11919(m, 2, 9233835, d+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9438(m, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = A
	goto b
n:
	Fn27978(m, h)
	a = m.M
	ah = Fn12021(m, i)
	a = m.M
	e = -1
	goto b
o:
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E&64 != 0 {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	k = Fn9436(m, j&-8+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 644245094401
	F = k + 16
	if j != 0 {
		goto u
	}
v:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(j+F))) = uint8(al)
	G = *(*int32)(unsafe.Add(a, uint32(d)+32))
	am = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o = G
	H = k
	I = am
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	if I&64 != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	J = an - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if J != 0 {
		goto d
	}
	Fn9438(m, o)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
t:
	o = g
	H = g
	I = E
	goto w
u:
	base.MemoryCopy(m, F, g+16, j)
	goto v
p:
	w = K
x:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if az == n {
		goto h
	}
	N = w + 4
	if uint32(N) < uint32(L) {
		w = N
		goto x
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120]))) = n
	goto s
c:
	s = x
	goto f
j:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	if uint32(l1) < uint32(aC) {
		goto y
	}
z:
	s = 0
	goto f
y:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	P = aD + l1<<4
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aE != 0 {
		x = P
		goto c
	}
	goto z
A:
	x = O
	goto c
e:
	T = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if T != -1 {
		S = T
		goto k
	}
	goto A
l:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn12359(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, ah, j, q, C, k, r, h, ai, s, t, D, E, e, F int32
	var l, aj, ak, b, i, G, u, H, al, am, I, an, J, K, L, N int32
	var v, O, w, ao, P, ap, Q, R, S, T, U, aq, ar, x, as, V int32
	var at, W, X, Y, Z, aa, au, av, aw, d, ab, ax, ac, n, y, ay int32
	var z, ad, o, ae, az, f, aA, af, aB, p, A, aC, ag, aD, B, aE int32
	var aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	_ = ai
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto e
	}
	if g != 0 {
		goto f
	}
	e = 0
g:
	if uint32(g) <= uint32(e) {
		b = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if F == 0 {
		b = e
		goto a
	}
	l = F + e*20
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if aj != c {
		b = e
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ak
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aH
	return
b:
	return
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(i) < uint32(g+1) {
		goto h
	}
	d = g
i:
	if uint32(d) <= uint32(b) {
		goto d
	}
	ab = 1
	if (d-b)&ab != 0 {
		goto j
	}
	z = d
k:
	if b+ab == d {
		goto d
	}
	ad = 20
	o = z*ad - ad
	ae = z
l:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	f = az + o
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f+36))) = aA
	aK = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f+28))) = aK
	af = 20
	aL = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f+af))) = aL
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	p = aB + o
	A = p - af
	aM = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aM
	aC = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aC
	aN = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(p))) = aN
	ag = ae - 2
	if uint32(b) < uint32(ag) {
		o = o - 40
		ae = ag
		goto l
	}
d:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	B = aD + b*20
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aE
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(B))) = aP
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aF + 1
	goto b
e:
	b = -1
	goto a
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = 1
	q = g
m:
	C = 1
	k = int32(uint32(q-j)>>(uint(C)%32)) + j
	r = k - C
	h = *(*int32)(unsafe.Add(a, uint32(ah+r*20)))
	ai = base.B2i32(uint32(h) < uint32(c))
	if c == h {
		goto n
	}
	if uint32(h) < uint32(c) {
		goto o
	}
	s = j
p:
	if uint32(c) < uint32(h) {
		goto q
	}
	t = q
r:
	if uint32(s) <= uint32(t) {
		j = s
		q = t
		goto m
	}
n:
	if uint32(h) < uint32(c) {
		goto s
	}
	D = r
t:
	if k != 0 {
		goto u
	}
	E = 0
v:
	e = E
	goto g
o:
	s = k + 1
	goto p
q:
	t = r
	goto r
s:
	D = k
	goto t
u:
	E = D
	goto v
h:
	if i <= 0 {
		goto w
	}
	if 107374182 < uint32(i) {
		goto x
	}
	G = 1
	u = int32(uint32(i+G)>>(uint(G)%32)) + i
y:
	H = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	am = *(*int32)(unsafe.Add(a, _consts[123]))
	I = m.T0[am].(func(*base.Module, int32, int32) int32)(m, al, u*20)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if I != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	J = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = J
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if L == K {
		goto A
	}
	Y = L
	Z = H
	aa = 500
B:
	au = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	Fn12202(m, Y, Z, au, 1, l0+384)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	return
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = I
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	d = aw
	goto i
A:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(x)+108))
	if as == -554844497 {
		goto C
	}
D:
	at = *(*int32)(unsafe.Add(a, uint32(x)+88))
	W = 0
	X = at
E:
	Y = W
	Z = X
	aa = 4
	goto B
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	N = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = N
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	O = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if O != 0 {
		goto F
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if ao == -554844497 {
		goto G
	}
H:
	ap = *(*int32)(unsafe.Add(a, uint32(w)+88))
	Q = 0
	R = ap
I:
	S = Q
	T = R
	U = 4
J:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	Fn12202(m, S, T, aq, 1, l0+384)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	return
w:
	u = 4
	goto y
c:
	return
F:
	S = O
	T = v
	U = 500
	goto J
G:
	P = *(*int32)(unsafe.Add(a, uint32(w)+124))
	if P != 0 {
		Q = P
		R = v
		goto I
	}
	goto H
C:
	V = *(*int32)(unsafe.Add(a, uint32(x)+124))
	if V != 0 {
		W = V
		X = H
		goto E
	}
	goto D
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ac = 20
	n = ax + d*ac
	y = n - ac
	ay = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ay
	aI = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(n))) = aJ
	z = d - 1
	goto k
}
func Fn12995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, b, e, j, s, X, Y, t, Z, u, aa, f, ab, v, ac, ad int32
	var ae, af, w, x, ag, ah, y, ai, z, aj, g, ak, A, al, am, an int32
	var i, B, C, k, l, D, E, n, F, G, o, ao, H, ap, aq, I int32
	var ar, J, as, h, at, K, au, av, aw, d, ax, L, ay, az, aA, aB int32
	var aC, aD, N, p, aE, O, P, Q, R, S, aF, q, T, U, V, aG int32
	var aH, aI, aJ, aK, r, aL, c int32
	W = m.G0
	b = W - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	j = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if j&4 != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+28))
	w = *(*int32)(unsafe.Add(a, uint32(af)+52))
	switch w - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	d = 0
	if l2 == d {
		c = d
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ax == 0 {
		c = d
		goto b
	}
	if w == 3 {
		goto g
	}
h:
	az = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if az == 0 {
		goto i
	}
	if l3 < 0 {
		goto j
	}
	q = l3
	T = e
	U = j
k:
	V = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if U&2 != 0 {
		goto l
	}
	aJ = Fn12635(m, V, l2, q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aJ
	aL = *(*int32)(unsafe.Add(a, uint32(r)+32))
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = aL | 2
	c = d
b:
	m.G0 = b + 16
	return c
d:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	Fn12939(m, b+4, l0, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = Fn12636(m, Y, 9266936)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = Fn12636(m, t, 9343065)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	f = 0
	Fn12930(m, l0, 2, 1848, f, f, u, f, f, f, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v != 0 {
		goto m
	}
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = ae
	goto b
a:
	return 0
m:
	ac = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[ac].(func(*base.Module, int32))(m, v)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto n
f:
	if l1 != 3 {
		goto c
	}
	i = 0
	if l2 == i {
		c = i
		goto b
	}
	if 0 <= l3 {
		goto o
	}
	o = l2
p:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch ao {
	case 0:
		c = i
		goto b
	default:
	case 9, 10, 13, 32:
		goto q
	}
c:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	Fn12939(m, b+12, l0, H)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = Fn12636(m, aq, 9258814)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	J = Fn12636(m, I, 9343065)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	h = 0
	Fn12930(m, l0, 2, 1843, h, h, J, h, h, h, h)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K != 0 {
		goto r
	}
s:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = aw
	goto b
e:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	Fn12939(m, b+8, l0, x)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = Fn12636(m, ah, 8391258)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	z = Fn12636(m, y, 9343065)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	g = 0
	Fn12930(m, l0, 2, 1841, g, g, z, g, g, g, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A != 0 {
		goto t
	}
u:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = an
	goto b
t:
	al = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[al].(func(*base.Module, int32))(m, A)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto u
o:
	if l3 == 0 {
		c = i
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if B == 0 {
		c = i
		goto b
	}
	C = 1
	k = l2 + C
	l = l3 - C
	D = B
v:
	E = D&255 - 9
	if 23 < uint32(E) {
		goto c
	}
	if int32(1)<<(uint(E)%32)&8388627 == 0 {
		goto c
	}
	n = 0
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if F == n {
		c = n
		goto b
	}
	G = 1
	if l != 0 {
		k = k + G
		l = l - G
		D = F
		goto v
	}
	c = n
	goto b
q:
	o = o + 1
	goto p
r:
	au = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[au].(func(*base.Module, int32))(m, K)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto s
g:
	L = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if L == 0 {
		c = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(L)+76))
	if ay == 0 {
		c = d
		goto b
	}
	goto h
i:
	switch l4 - 2 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = j & -7
	c = d
	goto b
x:
	if l3 != -1 {
		goto y
	}
	aC = Fn12622(m, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	N = aC
z:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = N
	aE = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = aE | 2
	c = d
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = j | 2
	c = d
	goto b
y:
	aA = Fn12621(m, l2, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	N = aA
	goto z
j:
	if l2 == 0 {
		goto A
	}
	O = Fn27955(m, l2)
	a = m.M
	P = 0
	if P < O {
		goto B
	}
	Q = P
C:
	R = Q
D:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aF = *(*int32)(unsafe.Add(a, uint32(S)+32))
	q = R
	T = S
	U = aF
	goto k
A:
	R = 0
	goto D
B:
	Q = O
	goto C
l:
	aG = Fn12634(m, V, l2, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = aG
	c = d
	goto b
}
func Fn13268(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, aj, ak, al, am, z, A, l, B, b, n, C, an, k, ao, ap int32
	var aq, ar, o, p, q, r, D, as, E, h, at, F, au, G, av, aw int32
	var H, ax, ay, az, aA, I, J, c, aB, K, L, N, O, s, aC, aD int32
	var t, aE, aF, u, P, Q, R, aG, S, T, U, v, i, V, aH, d int32
	var aI, W, aJ, X, aK, aL, Y, aM, aN, aO, aP, aQ, e, Z, aR, aa int32
	var aS, aT, ab, aU, aV, ac, w, j, ad, aW, f, aX, ae, aY, af, aZ int32
	var a0, ag, a1, a2, a3, a4, a5, g, ah, x, ai, a6 int32
	y = 0
	aj = m.G0
	m.G0 = aj - 32
	ak = m.G0
	if ak < y {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if al <= 0 {
		x = l0
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = am
	l = y
k:
	B = l << 2
	b = *(*int32)(unsafe.Add(a, uint32(A+B)))
	if base.B2i32(z <= 0) == 0 {
		goto l
	}
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J < c {
		goto n
	}
	if c <= 0 {
		goto o
	}
	if 9999999 < uint32(c) {
		goto h
	}
	K = 10000000
	L = 1
	N = int32(uint32(c+L) >> (uint(L) % 32))
	if uint32(K-N) < uint32(c) {
		goto p
	}
	O = N + c
q:
	s = O
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(a, _consts[123]))
	t = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, aC, s<<2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = aF
	P = t
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(P+u<<2))) = b
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(Q+B))) = 0
	R = l + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R < aG {
		A = Q
		l = R
		goto k
	}
	x = l0
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ai = x
t:
	a6 = m.G0
	m.G0 = a6 + 32
	return ai
j:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if S != 0 {
		goto u
	}
v:
	ab = 0
	aU = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[aU].(func(*base.Module, int32))(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac <= 0 {
		ai = ab
		goto t
	}
	w = ab
	j = ac
	ad = 0
w:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(aW+w)))
	if f == 0 {
		g = j
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aX != 18 {
		g = j
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae == 0 {
		g = j
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aY == 18 {
		g = j
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if af != 0 {
		goto x
	}
y:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ag != 0 {
		goto z
	}
i:
	a3 = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[a3].(func(*base.Module, int32))(m, f)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = a5
c:
	ah = ad + 1
	if ah < g {
		w = w + 4
		j = g
		ad = ah
		goto w
	}
	x = 0
	goto g
l:
	n = 0
	C = z
A:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(an+n)))
	if k == b {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ao != 18 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ap != 18 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq != ar {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == p {
		goto B
	}
	if o == 0 {
		goto C
	}
	if p == 0 {
		goto D
	}
	q = o
	r = p
E:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if D != as {
		goto F
	}
	E = 1
	if D != 0 {
		q = q + E
		r = r + E
		goto E
	}
	h = 1
e:
	if h == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if at != 18 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if au == 18 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G != 0 {
		goto G
	}
H:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H != 0 {
		goto I
	}
J:
	az = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[az].(func(*base.Module, int32))(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
d:
	I = C - 1
	if I != 0 {
		n = n + 4
		C = I
		goto A
	}
	goto m
B:
	h = 1
	goto e
C:
	h = 0
	goto e
D:
	h = 0
	goto e
F:
	h = 0
	goto e
G:
	av = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[av].(func(*base.Module, int32))(m, G)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		goto H
	}
a:
	return 0
I:
	ax = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[ax].(func(*base.Module, int32))(m, H)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto J
n:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = J
	P = aB
	goto s
o:
	s = 10
	goto r
p:
	O = K
	goto q
u:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < T {
		goto K
	}
	aa = S
L:
	aS = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[aS].(func(*base.Module, int32))(m, aa)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto v
K:
	U = 0
	v = U
	i = T
	V = U
M:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aH+v)))
	if d == 0 {
		e = i
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aI != 18 {
		e = i
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if W == 0 {
		e = i
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aJ == 18 {
		e = i
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X != 0 {
		goto N
	}
O:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Y != 0 {
		goto P
	}
Q:
	aO = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[aO].(func(*base.Module, int32))(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aQ
f:
	Z = V + 1
	if Z < e {
		v = v + 4
		i = e
		V = Z
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = aR
	goto L
N:
	aK = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[aK].(func(*base.Module, int32))(m, X)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto O
P:
	aM = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[aM].(func(*base.Module, int32))(m, Y)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto Q
x:
	aZ = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[aZ].(func(*base.Module, int32))(m, af)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto y
z:
	a1 = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[a1].(func(*base.Module, int32))(m, ag)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn13758(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, W, v, X, w, n, x, y, Y, b, z, i, e, Z, A, aa int32
	var B, ab, ac, C, ad, ae, g, af, D, ag, ah, E, q, ai, F, h int32
	var G, r, aj, H, j, I, ak, al, am, J, an, ao, ap, K, o, L int32
	var aq, N, O, P, ar, as, at, au, av, aw, ax, ay, az, c, f, k int32
	var aA, aB, s, t, aC, aD, aE, aF, aG, aH, Q, aI, R, p, aJ, aK int32
	var l, S, T, aL, aM, aN, U, d, u, aO int32
	V = m.G0
	m.G0 = V - 32
	W = m.G0
	if W < 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+984))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	if uint32(X) <= uint32(v) {
		d = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
	w = l0 + 60
	n = w + v*28
	x = n + 16
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if y != 0 {
		goto h
	}
	O = n
	P = x
i:
	Fn14959(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1910, 8552866)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = O
	f = -2
	k = P
c:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aA == 0 {
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aB&2 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	t = Fn15838(m, s, 8979225, 1943)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if t == 0 {
		goto j
	}
	if s != 0 {
		goto k
	}
l:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = t
d:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aI == 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+984))
	p = R + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+984)) = p
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	if p != aJ {
		d = f
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aK&16 == 0 {
		d = f
		goto b
	}
	if p != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+988)) = 0
	u = f
e:
	aO = m.G0
	m.G0 = aO + 32
	return u
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = d
	goto e
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = *(*int32)(unsafe.Add(a, uint32(au)+28))
	if av&8 != 0 {
		c = b
		f = 0
		k = e
		goto c
	}
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1904, 8552866)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn14961(m, 2, ay, 8804155, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = b
	f = -2
	k = e
	goto c
h:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b = n
	z = y
	i = Y
	e = x
p:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	A = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	if A != 0 {
		goto q
	}
	C = z
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn14242(m, C, ad+ae, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if g < 0 {
		goto o
	}
	D = 1
	if g != 0 {
		q = D
		goto f
	}
	if i == 0 {
		q = D
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	if ah&8 != 0 {
		goto s
	}
	E = -2
t:
	q = E
f:
	if g == i {
		goto u
	}
	if g == 0 {
		c = b
		f = q
		k = e
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + g
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao - g
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+984))
	K = ap
v:
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
	o = w + K*28
	L = o + 16
	aq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if N != 0 {
		b = o
		z = N
		i = aq
		e = L
		goto p
	}
	O = o
	P = L
	goto i
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if B != 1 {
		d = B
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = ac
	goto r
a:
	return 0
s:
	E = 0
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + i
	F = *(*int32)(unsafe.Add(a, uint32(l0)+984))
	h = F + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+984)) = h
	G = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	if uint32(h) < uint32(G) {
		K = h
		goto v
	}
	r = 1
	if h != G {
		d = r
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj&16 == 0 {
		d = r
		goto b
	}
	if h != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+988)) = 0
	d = r
	goto b
w:
	H = h
	j = l0 + F*28 + 60
y:
	I = j + 20
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if ak != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn15841(m, al, 8979225, 136)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	J = H - 1
	if J != 0 {
		H = J
		j = j - 28
		goto y
	}
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	goto A
j:
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1945, 8552866)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	u = -2
	goto e
k:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, t, aG+aH, s)
	goto l
m:
	l = R*28 + l0 + 60
	S = p
B:
	T = l + 20
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	if aL != 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn15841(m, aM, 8979225, 136)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	U = S - 1
	if U != 0 {
		l = l - 28
		S = U
		goto B
	}
	goto n
C:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	goto D
}
func Fn13885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, c, d, N, h, O, P, n, Q, e, v, o, w, R, S, f int32
	var T, U, p, V, x, W, X, i, Y, j, q, y, Z, aa, g, ab int32
	var ac, z, ad, A, k, ae, af, ag, B, ah, C, ai, aj, ak, al, D int32
	var am, an, ao, ap, aq, ar, as, E, at, F, G, r, au, av, l, aw int32
	var ax, s, ay, H, I, J, az, aA, K, aB, aC, aD, aE, t, aF, aG int32
	var aH, u, aI, b int32
	L = m.G0
	c = L - 16
	m.G0 = c
	d = 1
	if l3 != 0 {
		b = d
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if N != 0 {
		b = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(l0)+2096)) = v
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h - o
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + o
	if v != o {
		goto f
	}
	if 3 <= uint32(h) {
		goto g
	}
h:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8977694, 364, 8443771)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = 0
	Fn13931(m, l0, 50, 110, p, p)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = p
b:
	m.G0 = c + 16
	return b
e:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8977694, 351, 8443771)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = 0
	Fn13931(m, l0, 50, 110, n, n)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		b = n
		goto b
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+2096)) = -1
	b = d
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w - f
	x = e + 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + f
	W = *(*int32)(unsafe.Add(a, uint32(l0)+2112))
	Fn16460(m, W, 9059)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if f != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2112)) = 0
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(G) {
		goto l
	}
m:
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8977694, 419, 8443771)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	s = 0
	Fn13931(m, l0, 50, 110, s, s)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b = s
	goto b
g:
	w = h - 3
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	f = R | S<<8
	if uint32(f) <= uint32(w) {
		goto i
	}
	goto h
n:
	Fn14959(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14960(m, 8977694, 376, 8443771)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	u = 0
	Fn13931(m, l0, 80, 524303, u, u)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b = u
	goto b
j:
	i = Fn16444(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if i != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+2112)) = i
	if i == 0 {
		goto n
	}
	j = x
	q = f
q:
	if q == 1 {
		goto c
	}
	y = q - 2
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	g = Z | aa<<8
	if uint32(y) < uint32(g) {
		goto c
	}
	if g != 0 {
		goto r
	}
c:
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8977694, 390, 8443771)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = 0
	Fn13931(m, l0, 50, 110, z, z)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = 0
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 9329
	goto p
r:
	A = j + 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	k = Fn14112(m, 0, c+12, g, 23538776)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if k == 0 {
		goto s
	}
	C = A + g
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != ai {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+2112))
	ao = Fn16457(m, an, k)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto u
	}
	F = y - g
	if F != 0 {
		j = C
		q = F
		goto q
	}
	goto k
s:
	Fn14959(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14960(m, 8977694, 398, 8443771)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = 0
	Fn13931(m, l0, 50, 110, B, B)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	b = 0
	goto b
t:
	Fn16103(m, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8977694, 404, 8443771)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = 0
	Fn13931(m, l0, 50, 110, D, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	b = 0
	goto b
u:
	Fn16103(m, k)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14960(m, 8977694, 411, 8443771)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = 0
	Fn13931(m, l0, 80, 786691, E, E)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	b = 0
	goto b
v:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	I = r + 2
	J = I + l
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	if l == H {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	az = *(*int32)(unsafe.Add(a, uint32(l0)+2116))
	Fn16460(m, az, 9058)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	K = Fn14112(m, 0, c+8, l, 23564732)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2116)) = K
	if K != 0 {
		goto w
	}
d:
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8977694, 430, 8443771)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	t = 0
	Fn13931(m, l0, 50, 110, t, t)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b = t
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	l = au<<8 | av
	if G-2 == l {
		goto v
	}
	goto m
w:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aC == J {
		b = d
		goto b
	}
	goto d
	goto d
}
func Fn15098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, c, i, q, y, z, r, A, B, C, s, S, T, j, U, V int32
	var D, n, W, E, t, o, X, Y, F, Z, g, G, aa, h, ab, H int32
	var ac, I, ad, ae, J, af, ag, ah, u, p, K, L, ai, aj, ak, al int32
	var am, N, an, b, ao, v, ap, k, aq, l, ar, as, w, at, au, av int32
	var x, aw, ax, ay, az, O, aA, d, e, aB, aC, P, aD, f int32
	var aE, aF, Q, aG, aH int64
	R = m.G0
	c = R - 32
	m.G0 = c
	i = -1
	if l0 == 0 {
		e = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		e = i
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if y&16777216 == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if am == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	an = m.G0
	b = an - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	ao = *(*int32)(unsafe.Add(a, uint32(c+16)+4))
	v = Fn14155(m, ao, b+92)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if v < 0 {
		goto j
	}
	k = b + 32
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(k))) = 8699659
	l = b + 12
	ar = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(l))) = 8531404
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	aE = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aF
	w = b + 12
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(w))) = Q
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	aG = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	au = Fn15063(m, l0, b+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	x = au
k:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn15841(m, aw, 8986888, 1063)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.G0 = b + 96
	if x != -2 {
		d = x
		goto c
	}
e:
	Fn14959(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn14960(m, 8986888, 201, 8419964)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	O = 0
	Fn14961(m, 6, 107, O, O)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = -2
d:
	m.G0 = c + 32
	return f | f>>31
b:
	Fn14959(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14960(m, 8986888, 203, 8419964)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	P = 0
	Fn14961(m, 6, 122, P, P)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = e
	goto d
c:
	if 0 < d {
		f = d
		goto d
	}
	e = d
	goto b
i:
	z = y & 983047
	switch z - 65537 {
	case 0, 2:
		goto e
	case 1:
		f = 1
		goto d
	default:
	}
	switch z - 6 {
	case 0:
		goto l
	case 1:
		goto e
	default:
	}
	if l1 != 0 {
		goto m
	}
n:
	ak = Fn15099(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		e = 0
		goto b
	}
	f = 1
	goto d
l:
	r = 0
	if l1 == r {
		d = r
		goto c
	}
	if l2 == 0 {
		d = r
		goto c
	}
	A = c + 12
	B = 16
	C = c + B
	s = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S != B {
		o = s
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if T == 0 {
		o = s
		goto f
	}
	j = Fn14072(m, 23375704, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j == 0 {
		o = s
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	if A != 0 {
		goto o
	}
p:
	if C == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = 16
	if E < n {
		goto q
	}
	t = n
r:
	if t == 0 {
		goto h
	}
	base.MemoryCopy(m, C, W, t)
h:
	if n != -1 {
		g = n
		G = j
		goto s
	}
	o = j
f:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8988647, 203, 8459039)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 13, 109, F, F)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = -1
	G = o
s:
	Fn14126(m, G, 23375704)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if uint32(g-17) < 4294967280 {
		d = -1
		goto c
	}
	if g != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = g
	d = g
	goto c
a:
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(A))) = V
	goto p
q:
	t = E
	goto r
t:
	base.MemoryCopy(m, l2, c+16, g)
	goto u
m:
	h = Fn15099(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 16 < uint32(h) {
		e = i
		goto b
	}
	H = c + 16
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac == 4 {
		goto v
	}
w:
	Fn14959(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn14960(m, 8988647, 40, 8753959)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 13, 109, J, J)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	K = -1
x:
	if K != h {
		e = i
		goto b
	}
	L = 0
	ai = Fn15060(m, l0, L, L, c+16, -1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		e = i
		goto b
	}
	if h != 0 {
		f = h
		goto d
	}
	goto n
y:
	ag = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ah)))
	if H == 0 {
		goto g
	}
	if u < h {
		goto z
	}
	p = h
A:
	if p <= 0 {
		goto g
	}
	if p == 0 {
		goto g
	}
	base.MemoryCopy(m, H, ag, p)
g:
	K = u
	goto x
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I != 0 {
		goto y
	}
	goto w
z:
	p = u
	goto A
j:
	x = -1
	goto k
}
func Fn16650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, E, h, F, l, f, i, G, H, I, c, n, J, b, K, L int32
	var g, N, O, P, s, Q, R, S, T, U, V, W, X, Y, o, Z int32
	var aa, ab, ac, ad, e, ae, af, ag, ah, ai, aj, ak, al, d, t, u int32
	var p, am, an, ao, j, ap, aq, ar, as, at, v, au, av, aw, ax, ay int32
	var az, w, aA, aB, x, y, z, k, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, A, aQ, aR, B int32
	var q, C, D, aS int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K, N, Q, V, X, ac, ag, aj, ap, as, au, ay, aE, aI, aK, aQ
	r = 0
	E = m.G0
	h = E - 16
	m.G0 = h
	if l1 == r {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = F
g:
	if 0 < l {
		goto h
	}
i:
	m.G0 = h + 16
	return 1
f:
	l = -1
	goto g
h:
	f = r
j:
	i = 0
	if l1 == i {
		c = i
		goto b
	}
	if f < 0 {
		c = i
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G <= f {
		c = i
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H+f<<2)))
	c = I
b:
	n = 0
	J = m.G0
	b = J - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l3
	K = Fn14268(m, l2, 9157181, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 9355702
	g = l3 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	N = Fn14268(m, l2, 9297611, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != 0 {
		goto k
	}
	V = Fn14268(m, l2, 9248473, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	X = Fn14268(m, l2, 9297646, b+112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = l3 + 16
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn14228(m, l2, o, Z, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	ac = Fn14268(m, l2, 9297540, b+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(c)+24))
	e = Fn14086(m, 24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9355702
	as = Fn14268(m, l2, 9295533, b - -64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if v == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn14228(m, l2, o, aw, v)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	ay = Fn14268(m, l2, 9297576, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	w = 0
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA != 0 {
		k = w
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aB != 4 {
		k = w
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if x == 1 {
		goto p
	}
	y = 0
q:
	if x == 3 {
		goto r
	}
	z = y
s:
	k = z
d:
	if k == 0 {
		goto t
	}
	aG = Fn16070(m, k)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	aI = Fn14268(m, l2, 8580213, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aK = Fn14268(m, l2, 9298411, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Fn14228(m, l2, o, aM, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
v:
	m.G0 = b + 224
	if l1 == 0 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = aP
x:
	if f < A-1 {
		goto y
	}
e:
	B = f + 1
	if l != B {
		f = B
		goto j
	}
	goto i
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 9355702
	s = l3 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	Q = Fn14268(m, l2, 8558093, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn14228(m, l2, s, S, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto v
l:
	C = 86400000
	D = base.I64_div_u_s(q, C)
	af = base.I32_div_u_s(base.I32_wrap_i64(q-D*C), int32(1000))
	ag = Fn14518(m, e, 0, base.I32_wrap_i64(D), af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = base.I64_rem_u_s(q, int64(1000))
	*(*uint32)(unsafe.Add(a, uint32(b)+84)) = uint32(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = Fn14270(m, b+192, 20, 9006425, b+80)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = m.G0
	d = al - 16
	m.G0 = d
	t = b + 192
	u = Fn27955(m, t)
	a = m.M
	if 2147483646 < uint32(u) {
		j = n
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 24
	am = Fn14522(m, p, d)
	a = m.M
	if am == p {
		j = n
		goto c
	}
	if e != 0 {
		goto z
	}
A:
	j = 1
c:
	m.G0 = d + 16
	if j != 0 {
		goto B
	}
C:
	Fn14084(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto m
z:
	an = Fn14080(m, e, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		j = n
		goto c
	}
	goto A
B:
	ap = Fn14519(m, l2, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto C
n:
	au = Fn14268(m, l2, 8817096, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto o
p:
	y = 668
	goto q
r:
	z = 794
	goto s
t:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aE = Fn14268(m, l2, 9014756, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto u
w:
	A = -1
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = 9355080
	aQ = Fn14268(m, l2, 8580213, h)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn19969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, b, p, q, T, U, r, V, s, W, X, Y, t, u, Z, aa int32
	var ab, ac, h, ad, ae, af, ag, v, ah, w, x, ai, y, aj, ak, al int32
	var z, am, A, B, an, i, ao, C, e, ap, j, aq, ar, as, D, f int32
	var at, k, au, av, aw, o, E, g, ax, l, ay, az, aA, F, aB, G int32
	var H, aC, I, aD, aE, aF, aG, J, d, n, K, L, aH, aI, N, aJ int32
	var O, P, Q, R, c int32
	S = m.G0
	b = S - 48
	m.G0 = b
	if 2 <= uint32(l2) {
		goto h
	}
	u = 0
i:
	if u == l2 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[124]))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ab = base.I32_div_u_s(Z, aa)
	if l2 == ab+1 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+37)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+36)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h)+38)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+39)))
	if ad|ae|af|ag == 0 {
		goto j
	}
	v = Fn20208(m, l0, l2, b+47, b+40)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if v != 0 {
		c = v
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	switch w - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	z = Fn20173(m, l0, l2, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if z != 0 {
		c = z
		goto b
	}
	if l3 != 0 {
		goto m
	}
	A = l1
n:
	if l3 != 0 {
		goto o
	}
	B = 2
d:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = Fn20209(m, l0, b+28, b+36, A, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if i != 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if D == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(D)+72))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if at&32 != 0 {
		goto q
	}
	Fn19910(m, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(an) < uint32(o) {
		goto r
	}
	if uint32(l1) < uint32(o) {
		goto s
	}
	G = 0
t:
	if G != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	I = Fn20211(m, l0, H, w, aC, o, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn20210(m, H)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if I != 0 {
		c = I
		goto b
	}
c:
	if l3 != 0 {
		c = 0
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, _consts[124]))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = base.I32_div_u_s(aF, aG)
	d = l2
f:
	n = d - 1
	if J+2 == d {
		d = n
		goto f
	}
	if 2 <= uint32(n) {
		goto u
	}
	Q = 0
v:
	if Q == n {
		d = n
		goto f
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d - R
	c = 0
b:
	m.G0 = b + 48
	return c
h:
	p = 2
	q = l2 - p
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = base.I32_div_u_s(T, int32(5))
	r = 1
	V = base.I32_rem_u_s(q, U+r)
	s = q - V
	W = *(*int32)(unsafe.Add(a, _consts[124]))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Y = base.I32_div_u_s(W, X)
	if s+r == Y {
		goto w
	}
	t = p
x:
	u = t + s
	goto i
w:
	t = 3
	goto x
j:
	c = 101
	goto b
a:
	return 0
l:
	if l3 != 0 {
		goto c
	}
	y = Fn20209(m, l0, b+32, b+36, l2, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if y != 0 {
		c = y
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn20210(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 77284
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	x = 11
	Fn19851(m, x, 9005116, b+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = x
	goto b
m:
	A = 0
	goto n
o:
	B = 0
	goto d
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C == 0 {
		c = i
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(C)+72))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if ap&32 != 0 {
		goto y
	}
	Fn19910(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = i
	goto b
y:
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+144))
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(j)+128))
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = ar - 1
	c = i
	goto b
q:
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	au = *(*int32)(unsafe.Add(a, uint32(k)+144))
	*(*int32)(unsafe.Add(a, uint32(k)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = au
	av = *(*int32)(unsafe.Add(a, uint32(k)+128))
	*(*int32)(unsafe.Add(a, uint32(k)+128)) = av - 1
	goto e
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if E == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(E)+72))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if ax&32 != 0 {
		goto z
	}
	Fn19910(m, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 77336
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	F = 11
	Fn19851(m, F, 9005116, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = F
	goto b
z:
	l = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+144))
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+128))
	*(*int32)(unsafe.Add(a, uint32(l)+128)) = az - 1
	goto g
s:
	G = l3
	goto t
u:
	K = 3
	L = d - K
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aI = base.I32_div_u_s(aH, int32(5))
	N = 1
	aJ = base.I32_rem_u_s(L, aI+N)
	O = L - aJ
	if O+N == J {
		goto A
	}
	P = 2
B:
	Q = P + O
	goto v
A:
	P = K
	goto B
}
func Fn20121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, ar, as, b, o, E, at, au, av, aw, ax, ay, az, aA, bE, F int32
	var G, H, I, J, aB, aC, p, K, bF, aD, aE, aF, L, N, q, aG int32
	var h, aH, aI, aJ, r, aK, aL, O, aM, aN, P, aO, aP, aQ, aR, i int32
	var s, j, k, t, Q, aS, R, aT, aU, S, aV, T, U, V, W, aW int32
	var aX, aY, aZ, c, a0, u, v, X, bG, d, Y, bH, Z, a1, bI, a2 int32
	var a3, a4, aa, a5, ab, ac, bJ, a6, a7, a8, w, e, x, bK, y, a9 int32
	var ba, ad, ae, af, bb, bL, bc, z, bd, bM, ag, be, bf, bN, ah int32
	var ai, aj, l, A, ak, bg, B, bh, bO, bi, f, bj, bk, C, al, bl int64
	var am, bm, bn, an, ao, bo, bp, bq, br, bs, bt, bu, D, bv, bw, ap int64
	var bx, by, bz, bA, bB int64
	var bC, n, aq, bD float64
	g = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	as = ar - 48
	if 10 <= uint32(as) {
		goto k
	}
	aE = l0
	aF = as
l:
	L = aE
	N = aF
	q = g
b:
	aG = 1
	h = L + aG
	ai = base.I64_extend_i32_u(N)
m:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aI = aH - 48
	if 9 < uint32(aI) {
		goto n
	}
	r = h + 1
	aj = base.I64_extend_i32_u(aI) + ai*10
	if uint64(aj) < 1844674407370955160 {
		h = r
		ai = aj
		goto m
	}
	aK = 0
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 246 <= uint32((aL-58)&255) {
		goto o
	}
	aP = r
	aQ = aL
	aR = aK
p:
	i = aP
	s = aQ
	j = aR
	k = 9
	l = aj
	t = 0
	Q = q
c:
	if s&255 == 46 {
		goto q
	}
	if t == 0 {
		c = i
		a0 = s
		u = j
		v = k
		B = l
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	return 0
k:
	b = l0
	o = ar
r:
	switch o&255 - 43 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	aA = 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[125]))))
	if bE&aA != 0 {
		goto u
	}
	F = b
	G = o
	H = aA
	I = g
	J = 0
e:
	i = F
	s = G
	j = J
	k = g
	l = 0
	t = H
	Q = I
	goto c
v:
	aE = p
	aF = aD
	goto l
u:
	aB = b
w:
	aC = 1
	p = aB + aC
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[125]))))
	if bF&aC != 0 {
		aB = p
		goto w
	}
	aD = K - 48
	if 9 < uint32(aD) {
		b = p
		o = K
		goto r
	}
	goto v
s:
	aw = 1
	ax = b + aw
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	az = ay - 48
	if uint32(az) < 10 {
		goto x
	}
	F = ax
	G = ay
	H = aw
	I = g
	J = 0
	goto e
t:
	E = 1
	at = b + E
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	av = au - 48
	if !(uint32(av) < 10) {
		F = at
		G = au
		H = 1
		I = E
		J = 0
		goto e
	}
	L = at
	N = av
	q = E
	goto b
x:
	L = ax
	N = az
	q = g
	goto b
n:
	aJ = 0
	i = h
	s = aH
	j = aJ
	k = aG
	l = ai
	t = aJ
	Q = q
	goto c
o:
	O = h + 2
	aM = aK
y:
	aN = 1
	P = aM + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if 246 <= uint32((aO-58)&255) {
		O = O + aN
		aM = P
		goto y
	}
	aP = r + P
	aQ = aO
	aR = P
	goto p
d:
	if (a0|32)&255 != 101 {
		w = c
		e = u
		x = v
		goto f
	}
	X = 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch bG - 43 {
	case 0:
		goto z
	default:
		d = c + X
		Y = X
	case 2:
		goto A
	}
g:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Z = bH - 48
	if uint32(Z) <= 9 {
		goto B
	}
	w = d - 1
	e = u
	x = v
f:
	if B == 0 {
		goto C
	}
	bC = float64(0)
	bK = m.G0
	y = bK - 16
	m.G0 = y
	if e < -348 {
		n = bC
		goto a
	}
	if 347 < e {
		goto D
	}
	bh = base.I64_clz(B)
	a9 = base.I32_wrap_i64(bh)
	ba = e * 108853 >> 15
	ad = a9 - ba - 11
	if 1075 <= ad {
		goto E
	}
	ae = ad
F:
	bO = Fn19874(m, e, y+12)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bi = bO + base.I64_extend_i32_u(base.B2i32(af != 0))
	f = 32
	bj = int64(uint64(bi) >> (uint(f) % 64))
	bk = B << (uint(bh) % 64)
	C = 4294967295
	al = bk & C
	bl = bj * al
	am = int64(uint64(bk) >> (uint(f) % 64))
	bm = bi & C
	bn = bm * am
	an = bl&C + int64(uint64(bm*al)>>(uint(f)%64)) + bn&C
	ao = int64(uint64(bl)>>(uint(f)%64)) + bj*am + int64(uint64(bn)>>(uint(f)%64)) + int64(uint64(an)>>(uint(f)%64))
	bo = -1
	bp = base.I64_extend_i32_u(a9 - (ae + ba) - 3)
	if ao&(bo<<(uint(bp)%64)^bo) != 0 {
		goto G
	}
	if af != 0 {
		goto H
	}
	bb = 0
I:
	bq = base.I64_extend_i32_u(bb)
	br = 32
	bs = int64(uint64(int64(uint64(al*bq)>>(uint(br)%64))+bq*am) >> (uint(br) % 64))
	bt = ao - base.I64_extend_i32_u(base.B2i32(uint64(an&4294967295) < uint64(bs)))
	bu = base.I64_extend_i32_u(base.B2i32(1 < uint32(base.I32_wrap_i64(an)-base.I32_wrap_i64(bs))))
J:
	D = int64(uint64(bt) >> (uint(bp) % 64))
	bL = base.B2i32(36028797018963965 < uint64(D))
	bc = ae - bL
	if bc < -971 {
		n = math.Float64frombits(uint64(0x7ff0000000000000))
		goto a
	}
	bv = D | bu
	bw = 1
	if 36028797018963965 < uint64(D) {
		goto K
	}
	ap = bv
L:
	bx = 2
	by = 1
	bz = ap + int64(uint64(ap)>>(uint(bx)%64))&by + by
	bA = int64(uint64(bz) >> (uint(bx) % 64))
	if bz&18014398509481984 != 0 {
		goto M
	}
	bB = bA
N:
	n = base.F64_reinterpret_i64(bB)
a:
	m.G0 = y + 16
	z = x
	aq = n
O:
	if Q != 0 {
		goto P
	}
	bD = aq
Q:
	*(*float64)(unsafe.Add(a, uint32(l1))) = bD
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bd == 0 {
		ah = z
		goto h
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[125]))))
	if bM&1 != 0 {
		goto R
	}
i:
	ah = z | -16
h:
	return ah
j:
	c = aW
	a0 = aX
	u = aY
	v = aZ | 2
	B = bg
	goto d
q:
	aS = i + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 246 <= uint32((R-58)&255) {
		goto S
	}
	if t == 0 {
		aW = aS
		aX = R
		aY = j
		aZ = k
		bg = l
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	return 0
S:
	aT = aS
	aU = R
	S = j
	aV = k | 1
	A = l
T:
	if 1844674407370955159 < uint64(A) {
		goto U
	}
	T = S - 1
	U = aV
	ak = A*10 + base.I64_extend_i32_u(aU)&255 - 48
V:
	V = aT + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 246 <= uint32((W-58)&255) {
		aT = V
		aU = W
		S = T
		aV = U
		A = ak
		goto T
	}
	aW = V
	aX = W
	aY = T
	aZ = U
	bg = ak
	goto j
U:
	T = S
	U = 11
	ak = A
	goto V
z:
	d = c + 2
	Y = X
	goto g
A:
	d = c + 2
	Y = -1
	goto g
B:
	a1 = d + 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	a2 = bI - 48
	if uint32(a2) <= 9 {
		goto W
	}
	a7 = a1
	a8 = Z
X:
	w = a7
	e = a8*Y + u
	x = v | 2
	goto f
W:
	a3 = a1
	a4 = a2
	aa = Z
Y:
	a5 = 10000
	if a5 <= aa {
		goto Z
	}
	ab = a4 + aa*10
aa:
	ac = a3 + 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	a6 = bJ - 48
	if uint32(a6) < 10 {
		a3 = ac
		a4 = a6
		aa = ab
		goto Y
	}
	a7 = ac
	a8 = ab
	goto X
Z:
	ab = a5
	goto aa
C:
	z = x | 4
	aq = float64(0)
	goto O
D:
	n = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a
E:
	if 1129 < uint32(ad) {
		n = bC
		goto a
	}
	ae = 1074
	goto F
G:
	bt = ao
	bu = 1
	goto J
H:
	bb = af ^ -1
	goto I
K:
	ap = bv&bw | int64(uint64(D)>>(uint(bw)%64))
	goto L
M:
	bB = bA&4607182418800017407 | base.I64_extend_i32_u(1075-bc)<<52
	goto N
P:
	bD = base.F64_neg(aq)
	goto Q
R:
	ag = w + 1
ab:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bf = 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[125]))))
	if bN&bf != 0 {
		ag = ag + bf
		goto ab
	}
	if be == 0 {
		ah = z
		goto h
	}
	goto i
	goto i
}
func Fn20127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, C, b, n, c, i, D, E, F, G, o, H, p, I, J, K int32
	var L, N, q, O, P, g, d, Q, R, S, T, r, U, s, V, W int32
	var X, Y, Z, t, aa, ab, u, ac, h, ad, ae, af, ag, v, ah, w int32
	var ai, aj, ak, al, am, x, y, j, an, k, l, ao, z, ap, aq, ar int32
	var e int32
	var A, B int64
	f = l1
	C = m.G0
	b = C - 160
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if n <= f {
		e = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 <= uint32(n) {
		goto i
	}
j:
	if f == 0 {
		goto k
	}
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(f)
	e = 0
b:
	m.G0 = b + 160
	return e
c:
	ar = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar
	e = 2058
	goto b
d:
	aq = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq
	e = 2314
	goto b
i:
	i = *(*int32)(unsafe.Add(a, _consts[124]))
	if f != 1 {
		g = i
		d = c
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	A = base.I64_extend_i32_s(i + 2)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if D&3 == 1 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 96
	K = *(*int32)(unsafe.Add(a, _consts[126]))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, J, 8, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = L
n:
	if q != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[124]))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = O
	d = P
e:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_s(g)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if Q&3 == 1 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 96
	X = *(*int32)(unsafe.Add(a, _consts[126]))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, W, 8, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = Y
p:
	if t != 0 {
		goto c
	}
q:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(aa)
	goto j
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if E != 0 {
		g = i
		d = c
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 128
	G = *(*int32)(unsafe.Add(a, _consts[126]))
	o = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, F, 8, b - -64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if o < 0 {
		goto d
	}
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(p)
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I + p
	q = o
	goto n
a:
	return 0
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	if R != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(g + 2)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 128
	T = *(*int32)(unsafe.Add(a, _consts[126]))
	r = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, S, 8, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if r < 0 {
		goto c
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+29)) = uint8(s)
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V + s
	t = r
	goto p
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	if u != 0 {
		goto r
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if ac&3 == 1 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	ak = *(*int32)(unsafe.Add(a, _consts[126]))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, aj, 8, b+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	x = al
t:
	if x != 0 {
		goto f
	}
u:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(y)
	k = y
	l = 1
g:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z = ao - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	if z == 0 {
		goto v
	}
h:
	if l == 0 {
		e = k
		goto b
	}
	goto l
r:
	k = 0
	l = 1
	goto g
f:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(j)
	an = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = an
	k = 2058
	l = j
	goto g
s:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+29)))
	if ad != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	ae = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(ae + 2)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 128
	ag = *(*int32)(unsafe.Add(a, _consts[126]))
	v = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, af, 8, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if v < 0 {
		goto f
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+29)) = uint8(w)
	ai = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ai + w
	x = v
	goto t
v:
	Fn20128(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn20183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var l, R, b, n, o, x, S, y, z, T, h, U, A, V, p, q int32
	var i, W, X, B, Y, C, j, D, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, E, r, F, an, ao, ap, aq, ar, G, s int32
	var k, t, u, as, at, v, H, e, au, I, J, K, f, L, N, c int32
	var av, d, aw, ax, w, g, ay, az, aA, aB, aC, O, P, aD, Q int64
	_, _, _, _ = ad, af, ao, aq
	l = 0
	R = m.G0
	b = R - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n <= l {
		goto d
	}
	if l3+base.I64_extend_i32_s(l2) <= base.I64_extend_i32_u(n) {
		goto d
	}
	av = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = d
	S = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	w = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	U = *(*int32)(unsafe.Add(a, uint32(o)+24))
	A = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, o, y, l0, x&17334143, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if A != 0 {
		E = A
		goto e
	}
	if h != 0 {
		goto f
	}
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, l1, l2, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = al
b:
	m.G0 = b + 32
	return c
d:
	if 0 < l3 {
		goto h
	}
	if l3 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		goto c
	}
	if l2 != 0 {
		goto i
	}
j:
	c = l
	goto b
e:
	r = l0 + 24
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != 0 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	ay = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = x
	c = E
	goto b
a:
	return 0
f:
	p = z
	g = 0
	q = h
m:
	if w < g+base.I64_extend_i32_s(p) {
		goto n
	}
	i = p
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	B = m.T0[X].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, q+4, i, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if B != 0 {
		E = B
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C != 0 {
		p = i
		g = g + base.I64_extend_i32_s(i)
		q = C
		goto m
	}
	j = h
p:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, _consts[127]))
	if Z != 0 {
		goto q
	}
r:
	ah = *(*int32)(unsafe.Add(a, _consts[128]))
	m.T0[ah].(func(*base.Module, int32))(m, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if D != 0 {
		j = D
		goto p
	}
	goto g
n:
	i = base.I32_wrap_i64(w - g)
	goto o
q:
	aa = *(*int32)(unsafe.Add(a, _consts[129]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 25702016
	ae = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = ae - ab
	af = 25702052
	ag = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = ag - 1
	goto r
k:
	an = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto l
c:
	if l2 <= 0 {
		goto s
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	s = l1
	k = l2
	O = aC
t:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = base.I64_rem_s(O, base.I64_extend_i32_s(u))
	if P != 0 {
		goto u
	}
	as = Fn19861(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	v = 3082
	H = u + 4
	if H <= 0 {
		c = v
		goto b
	}
	if as != 0 {
		c = v
		goto b
	}
	e = Fn19863(m, base.I64_extend_i32_u(H))
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		c = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if t != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	I = e
x:
	J = base.I32_wrap_i64(P)
	K = u - J
	if k < K {
		goto y
	}
	f = K
z:
	if f != 0 {
		goto A
	}
B:
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	Q = aD + base.I64_extend_i32_s(f)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q
	L = 0
	N = k - f
	if L < N {
		s = s + f
		k = N
		O = Q
		goto t
	}
	c = L
	goto b
h:
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if l3 == aB {
		goto c
	}
	aq = Fn20184(m, l0, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
i:
	base.MemoryCopy(m, G+4, l1, l2)
	goto j
s:
	c = l
	goto b
u:
	I = t
	goto x
v:
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	goto w
y:
	f = k
	goto z
A:
	base.MemoryCopy(m, I+J+4, s, f)
	goto B
}
func Fn20980(m *base.Module, l0 int32) {
	a := m.M
	var c, n, o, p, f, q, r, g, z, A, B, C, D, E, F, G int32
	var H, I, J, h, s, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, b, i, t, j, at, u, d, v, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, e, w, x, y, aF, k int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, l, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = D, F, P, R, W, Z, ac, af, ai, al, ao, ar, ay, aA, aK, aM
	_, _, _, _, _, _ = aU, aW, a4, a6, be, bg
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if c != 0 {
		goto d
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = Fn19911(m, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Z = Fn19911(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ac = Fn19911(m, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	af = Fn19911(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ai = Fn19911(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	al = Fn19911(m, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ao = Fn19911(m, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ar = Fn19911(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto h
	}
i:
	ba = *(*int32)(unsafe.Add(a, _consts[127]))
	if ba != 0 {
		goto j
	}
k:
	bi = *(*int32)(unsafe.Add(a, _consts[128]))
	m.T0[bi].(func(*base.Module, int32))(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto c
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n - o
	if n <= o {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	goto e
l:
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < p {
		goto n
	}
o:
	K = *(*int32)(unsafe.Add(a, _consts[127]))
	if K != 0 {
		goto p
	}
q:
	T = *(*int32)(unsafe.Add(a, _consts[128]))
	m.T0[T].(func(*base.Module, int32))(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto m
n:
	f = c + 40
	q = 0
	r = p
r:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto s
	}
	h = r
t:
	s = q + 1
	if s < h {
		f = f + 12
		q = s
		r = h
		goto r
	}
	goto o
s:
	z = *(*int32)(unsafe.Add(a, _consts[127]))
	if z != 0 {
		goto u
	}
v:
	H = *(*int32)(unsafe.Add(a, _consts[128]))
	m.T0[H].(func(*base.Module, int32))(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = J
	goto t
u:
	A = *(*int32)(unsafe.Add(a, _consts[129]))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = 25702016
		E = *(*int32)(unsafe.Add(a, _consts[130]))
		*(*int32)(unsafe.Add(a, _consts[130])) = E - B
		F = 25702052
		G = *(*int32)(unsafe.Add(a, _consts[131]))
		*(*int32)(unsafe.Add(a, _consts[131])) = G - 1
		goto v
	}
a:
	return
p:
	L = *(*int32)(unsafe.Add(a, _consts[129]))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 25702016
	Q = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = Q - N
	R = 25702052
	S = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = S - 1
	goto q
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < i {
		goto w
	}
	x = i
x:
	y = x << 2
	if y != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if k != 0 {
		goto A
	}
B:
	aQ = *(*int32)(unsafe.Add(a, _consts[127]))
	if aQ != 0 {
		goto C
	}
D:
	aY = *(*int32)(unsafe.Add(a, _consts[128]))
	m.T0[aY].(func(*base.Module, int32))(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto g
w:
	t = i
	j = 0
E:
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(at+j<<2)))
	if u != 0 {
		goto F
	}
	e = t
G:
	w = j + 1
	if w < e {
		t = e
		j = w
		goto E
	}
	x = e
	goto x
F:
	d = u
H:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, _consts[127]))
	if au != 0 {
		goto I
	}
J:
	aC = *(*int32)(unsafe.Add(a, _consts[128]))
	m.T0[aC].(func(*base.Module, int32))(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if v != 0 {
		d = v
		goto H
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = aE
	goto G
I:
	av = *(*int32)(unsafe.Add(a, _consts[129]))
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 25702016
	az = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = az - aw
	aA = 25702052
	aB = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = aB - 1
	goto J
y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryFill(m, aF, int32(0), y)
	goto z
A:
	aG = *(*int32)(unsafe.Add(a, _consts[127]))
	if aG != 0 {
		goto K
	}
L:
	aO = *(*int32)(unsafe.Add(a, _consts[128]))
	m.T0[aO].(func(*base.Module, int32))(m, k)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto B
K:
	aH = *(*int32)(unsafe.Add(a, _consts[129]))
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 25702016
	aL = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = aL - aI
	aM = 25702052
	aN = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = aN - 1
	goto L
C:
	aR = *(*int32)(unsafe.Add(a, _consts[129]))
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 25702016
	aV = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = aV - aS
	aW = 25702052
	aX = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = aX - 1
	goto D
h:
	a0 = *(*int32)(unsafe.Add(a, _consts[127]))
	if a0 != 0 {
		goto M
	}
N:
	a8 = *(*int32)(unsafe.Add(a, _consts[128]))
	m.T0[a8].(func(*base.Module, int32))(m, l)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto i
M:
	a1 = *(*int32)(unsafe.Add(a, _consts[129]))
	a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 25702016
	a5 = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = a5 - a2
	a6 = 25702052
	a7 = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = a7 - 1
	goto N
j:
	bb = *(*int32)(unsafe.Add(a, _consts[129]))
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = 25702016
	bf = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = bf - bc
	bg = 25702052
	bh = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = bh - 1
	goto k
}
func Fn21005(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, ao, f, D, c, d, k, o, ap, aq, ar, as, t, at, O, P int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, u, E, Q, R, h, aE int32
	var aF, g, l, v, S, aG, aH, w, F, T, x, y, e, U, G, aI int32
	var aJ, aK, aL, aM, aN, V, aO, W, H, X, aP, Y, Z, aQ, aR, aa int32
	var aS, ab, aT, I, ac, aU, aV, aW, z, ad, aX, aY, aZ, J, a0, ae int32
	var af, a1, A, ag, a2, a3, a4, K, a5, ah, B, a6, a7, i, p, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, ai, C, n, aj, bj, L, ak, b, q, N, al, am, r, an, s int64
	_, _, _, _ = ay, aA, bc, be
	j = 0
	ao = m.G0
	f = ao - 112
	m.G0 = f
	if l0 == j {
		goto k
	}
	D = l0
	c = f + 16
	d = j
	k = 4
l:
	o = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if ap != 0 {
		g = c
		l = d
		v = k
		goto c
	}
	bi = *(*int64)(unsafe.Add(a, uint32(o)))
	if bi != l1 {
		g = c
		l = d
		v = k
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aq == 0 {
		g = c
		l = d
		v = k
		goto c
	}
	if d != k {
		goto m
	}
	ar = Fn19861(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto n
	}
	t = Fn19863(m, base.I64_extend_i32_u(d*48))
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if t == 0 {
		goto o
	}
	O = d * 24
	if O != 0 {
		goto p
	}
q:
	P = d << 1
	if c == f+16 {
		u = t
		E = P
		goto f
	}
	au = *(*int32)(unsafe.Add(a, _consts[127]))
	if au != 0 {
		goto r
	}
s:
	aC = *(*int32)(unsafe.Add(a, _consts[128]))
	m.T0[aC].(func(*base.Module, int32))(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	u = t
	E = P
f:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = u + d*24
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	aE = Fn21091(m, Q, R, h+8, h+16)
	a = m.M
	if aE != 0 {
		goto t
	}
u:
	g = u
	l = d + 1
	v = E
c:
	S = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if S != 0 {
		D = S
		c = g
		d = l
		k = v
		goto l
	}
	if l != 1 {
		w = g
		F = l
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aH
	i = g
	p = j
b:
	if f+16 != i {
		goto v
	}
w:
	m.G0 = f + 112
	return p
g:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	if F <= T {
		B = j
		goto h
	}
	x = 0
	y = j
	C = -1
d:
	e = w + 16
	U = F
	n = 9223372036854775807
x:
	G = e - 3
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aI != 0 {
		b = n
		goto e
	}
	aj = *(*int64)(unsafe.Add(a, uint32(e)))
	if C == aj {
		goto y
	}
	L = aj
z:
	if L < n {
		goto A
	}
	ak = n
B:
	b = ak
e:
	V = U - 1
	if V != 0 {
		e = e + 24
		U = V
		n = b
		goto x
	}
	if (x|base.B2i32(b == 9223372036854775807))&1 != 0 {
		B = y
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	W = aO + 15
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(H) < uint32(W) {
		goto C
	}
D:
	ab = f + 8
	N = *(*int64)(unsafe.Add(a, uint32(ab)))
	if N <= b {
		goto E
	}
F:
	ah = 0
	x = ah
	y = ah
	C = b
	goto d
k:
	w = f + 16
	F = j
	goto g
m:
	u = c
	E = k
	goto f
a:
	return 0
n:
	i = c
	p = 7
	goto b
o:
	i = c
	p = 7
	goto b
p:
	base.MemoryCopy(m, t, c, O)
	goto q
r:
	av = *(*int32)(unsafe.Add(a, _consts[129]))
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 25702016
	az = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = az - aw
	aA = 25702052
	aB = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = aB - 1
	goto s
t:
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(aF)
	goto u
h:
	if B != 0 {
		i = w
		p = B
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = a7
	i = w
	p = B
	goto b
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(e-16)))
	aK = *(*int32)(unsafe.Add(a, uint32(e-12)))
	aL = Fn21091(m, aJ, aK, e-8, e)
	a = m.M
	if aL != 0 {
		goto G
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aN != 0 {
		b = n
		goto e
	}
	bj = *(*int64)(unsafe.Add(a, uint32(e)))
	L = bj
	goto z
G:
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aM)
	b = n
	goto e
A:
	ak = L
	goto B
C:
	if H != 0 {
		goto H
	}
	X = 64
I:
	q = base.I64_extend_i32_s(X)
J:
	if uint64(q) < uint64(base.I64_extend_i32_u(W)) {
		q = q << 1
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = 7
	Z = 1
	aQ = Fn19861(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		x = Z
		y = Y
		C = b
		goto d
	}
	aa = Fn19865(m, aP, q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aa == 0 {
		x = Z
		y = Y
		C = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa
	*(*uint32)(unsafe.Add(a, uint32(l2)+8)) = uint32(q)
	goto D
H:
	X = H
	goto I
E:
	al = 9223372032559808512
	am = b & al
	if am == N&al {
		goto K
	}
	I = 1
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ac + I
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(ac+aU))) = uint8(I)
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = aV + aW
	r = b >> 32
	if uint64(r) <= 127 {
		goto L
	}
	if uint64(r) <= 16383 {
		goto M
	}
	aZ = Fn20280(m, z, r)
	a = m.M
	J = aZ
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = a0 + J
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ae
	af = ae
	an = am
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = a1 + af
	s = b - an + 2
	if uint64(s) <= 127 {
		goto O
	}
	if uint64(s) <= 16383 {
		goto P
	}
	a4 = Fn20280(m, A, s)
	a = m.M
	K = a4
j:
	*(*int64)(unsafe.Add(a, uint32(ab))) = b
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a5 + K
	goto F
K:
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = aT
	an = N
	goto N
L:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(r)
	J = I
	goto i
M:
	ad = base.I32_wrap_i64(r)
	aX = ad & 127
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(aX)
	aY = int32(uint32(ad)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aY)
	J = 2
	goto i
O:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(s)
	K = 1
	goto j
P:
	ag = base.I32_wrap_i64(s)
	a2 = ag & 127
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(a2)
	a3 = int32(uint32(ag)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(a3)
	K = 2
	goto j
v:
	a8 = *(*int32)(unsafe.Add(a, _consts[127]))
	if a8 != 0 {
		goto Q
	}
R:
	bg = *(*int32)(unsafe.Add(a, _consts[128]))
	m.T0[bg].(func(*base.Module, int32))(m, i)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto w
Q:
	a9 = *(*int32)(unsafe.Add(a, _consts[129]))
	ba = m.T0[a9].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 25702016
	bd = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = bd - ba
	be = 25702052
	bf = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = bf - 1
	goto R
}
func Fn21725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, e, an, ao, C, ap, aq, ar, as, D, at, au, av, aw, E, ax int32
	var ay, b, az, F, aA, aB, j, aC, k, aD, G, H, I, J, l, K int32
	var L, aE, u, N, aF, v, aG, aH, O, n, g, P, Q, aI, w, R int32
	var S, T, U, V, W, X, Y, d, aJ, o, aK, aL, aM, p, Z, x int32
	var aa, aN, aO, aP, aQ, ab, q, h, aR, aS, ac, r, aT, ad, ae, y int32
	var f, z, i, af, A, ag, ah, s, t, ai, aj, aU, ak, aV, al, aW int32
	var aX, aY, B, aZ, c int32
	am = m.G0
	e = am - 16
	m.G0 = e
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+155)))
	ao = an & 235
	*(*uint8)(unsafe.Add(a, uint32(l1)+155)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	C = l1 + 104
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if ap != 0 {
		goto k
	}
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = Fn21476(m, aw, 0, C, e+12, 3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if E != 0 {
		goto m
	}
	b = *(*int32)(unsafe.Add(a, uint32(C)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1018)))
	switch az - 2 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	I = 1
	J = b
p:
	l = I - 1
	K = 47
	L = Fn27947(m, J, K)
	a = m.M
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aE == K {
		goto q
	}
	u = 0
r:
	if u != 0 {
		I = l
		J = u + 1
		goto p
	}
	N = 0 - l
	if 999 < uint32(N) {
		goto s
	}
	if l != 0 {
		goto t
	}
	if b == 0 {
		goto c
	}
	d = b
d:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aJ == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = d
	p = d
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+155)))
	x = Z & -9
	*(*uint8)(unsafe.Add(a, uint32(l1)+155)) = uint8(x)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1018)))
	if aa != 2 {
		goto g
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aN != 47 {
		goto g
	}
	aO = Z | 8
	*(*uint8)(unsafe.Add(a, uint32(l1)+155)) = uint8(aO)
	c = 0
a:
	m.G0 = e + 16
	return c
k:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	ar = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[ar].(func(*base.Module, int32))(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+148)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = D
	at = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	au = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[au].(func(*base.Module, int32))(m, at)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		*(*int64)(unsafe.Add(a, uint32(l1)+100)) = 0
		goto l
	}
b:
	return 0
m:
	Fn21447(m, l0, 8517610, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	c = E
	goto a
c:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = o
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2078)))
	if aK&1 == o {
		p = o
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aL != 0 {
		p = o
		goto f
	}
	Fn21447(m, l0, 8823467, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	c = 3
	goto a
o:
	aB = Fn27955(m, b)
	a = m.M
	j = Fn27943(m, b, 47, aB+1)
	a = m.M
	if j == 0 {
		d = b
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, _consts[133]))
	k = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, 1, 8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = k
	if k == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+148)) = uint16(G)
	if j == b {
		goto v
	}
	H = j - b
w:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = H
	d = j + 1
	goto d
n:
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F == 0 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(F+b-1))))
	if aA != 47 {
		d = b
		goto d
	}
	goto c
u:
	c = 27
	goto a
v:
	H = G
	goto w
q:
	u = L
	goto r
s:
	c = 3
	goto a
t:
	aF = *(*int32)(unsafe.Add(a, _consts[133]))
	v = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, N, 8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = v
	if v == 0 {
		goto x
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+148)))
	O = l
	n = b
	g = aH
y:
	P = 47
	Q = Fn27947(m, n, P)
	a = m.M
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aI == P {
		goto z
	}
	w = 0
A:
	R = w - n
	if R == 0 {
		goto B
	}
	S = R
C:
	T = g + 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+148)) = uint16(T)
	U = v + g&65535<<3
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U))) = n - b
	V = T
D:
	W = 1
	X = w + W
	Y = O + W
	if Y != 0 {
		O = Y
		n = X
		g = V
		goto y
	}
	d = X
	goto d
x:
	c = 27
	goto a
z:
	w = Q
	goto A
B:
	if g&65535 != 0 {
		V = g
		goto D
	}
	S = 1
	goto C
g:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+440)))
	if aQ&8 == 0 {
		q = 9355702
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if ab != 0 {
		q = ab
		goto h
	}
	c = 0
	goto a
h:
	h = 0
	if aa != 2 {
		goto E
	}
	r = h
F:
	aT = Fn27955(m, q)
	a = m.M
	if aT != r {
		c = h
		goto a
	}
	if b == 0 {
		c = h
		goto a
	}
	if r == 0 {
		goto G
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ad == 0 {
		goto H
	}
	ae = 1
	y = b + ae
	f = q
	z = r - ae
	i = ad
I:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != af {
		s = f
		t = i
		goto e
	}
	if af == 0 {
		s = f
		t = i
		goto e
	}
	if z == 0 {
		s = f
		t = i
		goto e
	}
	A = 1
	ag = f + A
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ah != 0 {
		y = y + A
		f = ag
		z = z - A
		i = ah
		goto I
	}
	s = ag
	t = 0
e:
	ai = s
	aj = t
J:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	ak = aj - aU
K:
	if ak != 0 {
		c = h
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aV&8 == 0 {
		B = x
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if al != 0 {
		goto L
	}
j:
	Fn21450(m, l0, 8608699, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+155)))
	B = aY
i:
	aZ = B | 8
	*(*uint8)(unsafe.Add(a, uint32(l1)+155)) = uint8(aZ)
	c = h
	goto a
E:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p != 0 {
		goto M
	}
	ac = 0
N:
	r = aR - ac
	goto F
M:
	aS = Fn27955(m, p)
	a = m.M
	ac = aS
	goto N
G:
	ak = 0
	goto K
H:
	ai = q
	aj = 0
	goto J
L:
	aW = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if aW <= 0 {
		B = x
		goto i
	}
	goto j
	goto j
}
func Fn21747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, g, R, S, h, p, q, r, s, t, T, u int64
	var U, b, v, V, w, W, x, X, y, Y, Z, aa, ab, ac, ad, ae int32
	var i, z, A, c, e, j, af, B, C, D, E, ag, ah, ai, aj, F int32
	var k, f, ak, al, am, an, l, ao, ap, G, aq, ar, H, as, I, at int32
	var au, av, J, aw, K, ax, ay, az, aA, aB, L, aC, N, n, aD, O int32
	var aE, P, aF, Q, aG, aH, aI, aJ, aK, aL, d int32
	o = 0
	U = m.G0
	b = U - 4176
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if l3 != 0 {
		goto k
	}
	v = base.B2i32(g != o)
l:
	if v == 1 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if aC&2048 != 0 {
		goto n
	}
	N = 8569091
o:
	n = N
i:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	O = Fn21717(m, l0, l1, n, b - -64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if O != 0 {
		d = O
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if P == 35 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aF&8 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if Q != 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, _consts[134]))
	if aI <= 0 {
		goto b
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9053573
	aJ = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	Fn21459(m, l0, 9005384, b+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	aL = 35
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(aL)
r:
	d = 0
c:
	m.G0 = b + 4176
	return d
k:
	v = base.B2i32(o < g)
	goto l
m:
	if g < 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if ae == 0 {
		goto h
	}
	i = b + 80
	z = 0
	A = 16402
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(z)
	if l0 == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto f
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	if e == 0 {
		goto t
	}
	j = e << 1
u:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(j+(c+84)))))
	if A == af {
		goto f
	}
	B = j - 2
	if B != 0 {
		j = B
		goto u
	}
	if 14 < uint32(e) {
		goto f
	}
	C = e
v:
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(c+C<<(uint(D)%32))+86)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	E = e + D
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(E)
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(E)
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	R = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	ai = m.T0[ah].(func(*base.Module, int32, int64, int32) int32)(m, ag, R, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = b + 80
	k = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if k == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	if f == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak != 764702 {
		goto g
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	if uint32(al) < uint32(k) {
		goto g
	}
	am = k - 1
	*(*uint16)(unsafe.Add(a, uint32(f)+84)) = uint16(am)
g:
	switch ai {
	case 0:
		goto h
	default:
	case 2:
		goto w
	}
	Fn21447(m, l0, 8700604, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = 31
	goto c
s:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	w = Fn21717(m, l0, l1, 8569257, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if w != 0 {
		d = w
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if x == 27 {
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if X&8 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if y != 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, _consts[134]))
	if aa <= 0 {
		goto d
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9100836
	ab = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	Fn21459(m, l0, 9005384, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	ad = 27
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(ad)
	goto r
a:
	return 0
x:
	Y = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if Y <= 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[134]))
	if 0 < Z {
		goto y
	}
	goto d
h:
	H = 8569265
	t = *(*int64)(unsafe.Add(a, uint32(l0)+1888))
	if t <= 0 {
		n = H
		goto i
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	u = t - T
	*(*int64)(unsafe.Add(a, uint32(l0)+1888)) = u
	if 0 < u {
		n = H
		goto i
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if as&8 == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if I != 0 {
		goto z
	}
A:
	Fn21450(m, l0, 8935340, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
j:
	Fn21895(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if J == 0 {
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aw&8 == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if K != 0 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, _consts[134]))
	if az <= 0 {
		goto e
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9063818
	aA = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	Fn21459(m, l0, 9005384, b+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(L)
	d = L
	goto c
t:
	C = z
	goto v
w:
	S = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	h = 0
	p = S
D:
	q = p - h
	if q <= 4096 {
		goto E
	}
	l = 4096
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	G = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, b+80, 1, l, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if uint32(l) <= uint32(G-1) {
		goto G
	}
	r = h + base.I64_extend_i32_u(G)
	s = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if r < s {
		h = r
		p = s
		goto D
	}
	goto h
E:
	l = base.I32_wrap_i64(q)
	goto F
G:
	Fn21447(m, l0, 8997984, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = 31
	goto c
z:
	at = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if at <= 0 {
		goto j
	}
	goto A
B:
	ax = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ax <= 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, _consts[134]))
	if 0 < ay {
		goto C
	}
	goto e
n:
	N = 8569265
	goto o
p:
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aG <= 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, _consts[134]))
	if 0 < aH {
		goto q
	}
	goto b
	goto b
}
func Fn22344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, at, k, d, G, H, l, I, au, av, J, aw, ax, ay, az, aA int32
	var K, L, N, O, P, aB, aC, f, Q, q, g, r, n, s, R, aD int32
	var o, S, T, h, t, U, V, W, e, aE, u, v, X, Y, i, w int32
	var x, aF, Z, y, z, aa, ab, A, ac, B, c, b, ad, ae, af, ag int32
	var ah, C, ai, aG, aH, aI, aJ, aj, ak, aK, D, al, am, an, aL, p int32
	var ao, E, ap, aM, j, aq, aN, aO, aP, aQ, ar, as int32
	F = 0
	at = m.G0
	k = at - 16
	m.G0 = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if F < G {
		goto d
	}
	N = G
e:
	O = *(*int32)(unsafe.Add(a, uint32(d)+24))
	P = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if O < P {
		goto f
	}
	p = l0
	ao = N
	E = d
	ap = k
g:
	aM = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aM + 1
	j = *(*int32)(unsafe.Add(a, uint32(p)+344))
	if 2 <= ao {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)+248))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+240))
	if uint32(aN) < uint32(aO-1) {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aQ
a:
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = 0
	ar = ap
	as = 1
j:
	m.G0 = ar + 16
	return as
d:
	H = 0
	l = F
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0+l+248)))
	au = *(*int32)(unsafe.Add(a, uint32(I)+4))
	av = *(*int32)(unsafe.Add(a, uint32(d+72+au<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, av, J*aw, J, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+k))) = az
	K = H + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if K < L {
		H = K
		l = l + 4
		goto k
	}
	N = L
	goto e
b:
	return 0
f:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = l0
	Q = P
	q = aB
	g = d
	r = aC
	n = O
	s = k
	R = d + 32
	aD = l0 + 248
l:
	if uint32(r) < uint32(q) {
		goto m
	}
	D = Q
	al = q
n:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = am
	an = n + 1
	if an < D {
		Q = D
		q = al
		r = am
		n = an
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+244))
	p = f
	ao = aL
	E = g
	ap = s
	goto g
m:
	o = r
o:
	S = *(*int32)(unsafe.Add(a, uint32(f)+244))
	if 0 < S {
		goto p
	}
q:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+364))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI == 0 {
		goto r
	}
	aj = o + 1
	ak = *(*int32)(unsafe.Add(a, uint32(f)+264))
	if uint32(aj) < uint32(ak) {
		o = aj
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	D = aK
	al = ak
	goto n
p:
	T = 0
	h = T
	t = T
s:
	U = t << 2
	V = *(*int32)(unsafe.Add(a, uint32(aD+U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	if W <= 0 {
		C = h
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(V)+52))
	if e <= 0 {
		C = h
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(U+s)))
	u = 2
	v = 0
	X = 7
	Y = e & X
	i = h
	w = v
	x = R + h<<(uint(u)%32)
t:
	aF = *(*int32)(unsafe.Add(a, uint32(aE+n<<(uint(u)%32)+w<<2)))
	Z = aF + o*e<<(uint(X)%32)
	if Y != 0 {
		goto u
	}
	ac = Z
	B = i
v:
	if base.B2i32(uint32(e) < 8) == 0 {
		goto w
	}
x:
	ag = i + e
	ah = w + 1
	if ah != W {
		i = ag
		w = ah
		x = x + e<<(uint(u)%32)
		goto t
	}
	C = ag
c:
	ai = t + 1
	if ai != S {
		h = C
		t = ai
		goto s
	}
	goto q
u:
	y = x
	z = Z
	aa = 0
y:
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	ab = z + 128
	A = aa - 1
	if v-Y != A {
		y = y + 4
		z = ab
		aa = A
		goto y
	}
	ac = ab
	B = i - A
	goto v
w:
	c = g + B<<2
	b = ac
	ad = B + (v - e)
z:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = b + 896
	*(*int32)(unsafe.Add(a, uint32(c+56))) = b + 768
	*(*int32)(unsafe.Add(a, uint32(c+52))) = b + 640
	*(*int32)(unsafe.Add(a, uint32(c+48))) = b + 512
	*(*int32)(unsafe.Add(a, uint32(c+44))) = b + 384
	*(*int32)(unsafe.Add(a, uint32(c+40))) = b + 256
	*(*int32)(unsafe.Add(a, uint32(c+36))) = b + 128
	ae = c + 32
	*(*int32)(unsafe.Add(a, uint32(ae))) = b
	af = ad + 8
	if i != af {
		c = ae
		b = b + 1024
		ad = af
		goto z
	}
	goto x
r:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	ar = s
	as = 0
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 1
	goto a
i:
	aP = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aP
	goto a
}
func Fn22433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, aF, aG, aH, L, N, n, c, b, O, P, Q, d, R, S, h int32
	var aI, T, aJ, aK, U, aL, aM, V, aN, aO, W, aP, o, X, p, Y int32
	var aQ, Z, aR, aa, aS, ab, e, f, ac, q, i, ad, ae, af, r, ag int32
	var s, t, u, aT, v, aU, ah, ai, aV, aW, aX, aj, aY, w, x, y int32
	var z, A, B, j, C, D, E, ak, F, al, G, am, g, H, aZ, a0 int32
	var a1, I, a2, an, ao, ap, a3, a4, J, k, aq, ar, as, at, au, K int32
	var av, aw, a5, a6, ax, ay, a7, a8, a9, az, aA, aB, ba, aC, aD, bb int32
	var aE, bc int32
	l = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if aH != 0 {
		goto c
	}
	L = 3
d:
	N = aF << (uint(L) % 32)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if n < -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = N - c
	if b <= 0 {
		goto a
	}
	O = n + 2
	P = 3
	Q = O & P
	if uint32(P) <= uint32(n+1) {
		goto e
	}
	X = l
f:
	p = X<<2 + l2 - 4
	Y = Q
g:
	if b != 0 {
		goto h
	}
i:
	aa = Y - 1
	if aa != 0 {
		p = p + 4
		Y = aa
		goto g
	}
a:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aS <= 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	e = ab << 6
	f = 65536 - ab<<9
	ac = N - 2
	if ac != 0 {
		goto j
	}
	J = l3
	k = l2 - 4
	aq = 0
k:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	at = 4
	au = k + at
	K = *(*int32)(unsafe.Add(a, uint32(au)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aw = *(*int32)(unsafe.Add(a, uint32(k+8)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	ax = a5 + a6
	ay = ax + av
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	az = a7 + (a8 + a9)
	aA = 32768
	aB = 16
	ba = int32(uint32(f*av+(ay+ax+az)*e+aA) >> (uint(aB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(ba)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	aD = 1
	bb = int32(uint32(f*aC+(az<<(uint(aD)%32)+ay-aC)*e+aA) >> (uint(aB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(as)+1)) = uint8(bb)
	aE = aq + aD
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aE < bc {
		J = J + at
		k = au
		aq = aE
		goto k
	}
b:
	return
c:
	L = l
	goto d
e:
	d = l2 - 4
	R = l
l:
	S = 0
	h = base.B2i32(b == S)
	if h == S {
		goto m
	}
n:
	if h == 0 {
		goto o
	}
p:
	if h == 0 {
		goto q
	}
r:
	if h == 0 {
		goto s
	}
t:
	o = R + 4
	if O&-4 != o {
		d = d + 16
		R = o
		goto l
	}
	if Q == 0 {
		goto a
	}
	X = o
	goto f
m:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aI + c
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(T-1))))
	base.MemoryFill(m, T, aJ, b)
	goto n
o:
	aK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	U = aK + c
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(U-1))))
	base.MemoryFill(m, U, aL, b)
	goto p
q:
	aM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = aM + c
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(V-1))))
	base.MemoryFill(m, V, aN, b)
	goto r
s:
	aO = *(*int32)(unsafe.Add(a, uint32(d+12)))
	W = aO + c
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(W-1))))
	base.MemoryFill(m, W, aP, b)
	goto t
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = aQ + c
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(Z-1))))
	base.MemoryFill(m, Z, aR, b)
	goto i
j:
	q = 0
u:
	i = 2
	ad = q << (uint(i) % 32)
	ae = *(*int32)(unsafe.Add(a, uint32(l3+ad)))
	af = l2 + ad
	r = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = 1
	t = q + s
	u = *(*int32)(unsafe.Add(a, uint32(l2+t<<(uint(i)%32))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = *(*int32)(unsafe.Add(a, uint32(af-4)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ah = aT + aU
	ai = ah + ag
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	aj = aV + (aW + aX)
	aY = int32(uint32(f*ag+(ai+ah+aj)*e+32768) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aY)
	x = r + s
	z = ae + s
	B = v + i
	C = aj
	E = u + i
	F = ac
	G = ai
	w = x
	y = z
	A = B
	j = C
	D = E
	ak = F
	al = G
v:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	g = 1
	H = w + g
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	I = aZ + (a0 + a1)
	a2 = int32(uint32(f*am+(al+j-am+I)*e+32768) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(a2)
	an = y + g
	ao = ak - g
	if ao != 0 {
		x = H
		z = an
		B = A + g
		C = I
		E = D + g
		F = ao
		G = j
		w = x
		y = z
		A = B
		j = C
		D = E
		ak = F
		al = G
		goto v
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a3 = int32(uint32(f*ap+(I<<1+j-ap)*e+32768) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t < a4 {
		q = t
		goto u
	}
	goto b
	goto b
}
func Fn24114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, i, P, b, Q, R, j, g, S, k, T, v, w, U, l, V int32
	var W, h, X, Y, Z, n, x, aa, y, ab, ac, o, ad, p, z, q int32
	var d, A, ae, B, af, C, r, ag, s, D, E, ah, F, ai, aj, G int32
	var ak, H, e, al, I, J, am, c, an, ao, f, ap, aq, K, ar, as int32
	var L, at, au, av, N, aw, ax, ay, t, u, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL int32
	_, _, _ = V, X, aK
	O = m.G0
	i = O + -64
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23921020
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if P <= 0 {
		goto h
	}
i:
	m.G0 = i - -64
	return l0
h:
	b = Fn26640(m, i, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if j < 0 {
		goto j
	}
	g = j >> 5
k:
	if 2 <= g {
		goto l
	}
	if g == 0 {
		goto f
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
b:
	aK = Fn26647(m, b)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		goto i
	}
a:
	return 0
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if n < 0 {
		goto n
	}
	x = n >> 5
o:
	if x == 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n&2 != 0 {
		goto q
	}
	y = aa
r:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	switch ab - 35 {
	case 0, 13:
		goto s
	default:
	case 2:
		goto t
	case 27:
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
	goto b
j:
	g = R
	goto k
l:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if j&2 != 0 {
		goto v
	}
	k = S
w:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	v = 1
	w = g - v
	U = int32(*(*uint16)(unsafe.Add(a, uint32(k+w<<(uint(v)%32)))))
	if T != U {
		goto m
	}
	l = 0
	V = Fn26644(m, b, w, 1, l, l, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = 0
	X = Fn26644(m, b, h, 1, h, h, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto f
v:
	k = l3 + 6
	goto w
n:
	x = Z
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	goto b
s:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	I = *(*int32)(unsafe.Add(a, uint32(al)+168))
	if I == 0 {
		goto x
	}
	J = Fn25405(m, 116)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if J == 0 {
		goto y
	}
	c = Fn23045(m, J, 0, l4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ao {
		goto d
	}
	f = Fn25405(m, 2436)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if f == 0 {
		goto z
	}
	K = Fn23030(m, f, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l4)))
	if as <= 0 {
		goto A
	}
g:
	L = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if L != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = N
	if f == N {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	m.T0[ax].(func(*base.Module, int32))(m, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
D:
	aG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aG {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	goto b
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	o = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	if o < ad {
		e = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	if p == 0 {
		e = o
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	goto b
q:
	y = b + 6
	goto r
F:
	q = p + 4
	d = z
H:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if A&1 != 0 {
		goto I
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if B&1 != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = base.I32_extend16_s(A)
	if C < 0 {
		goto J
	}
	r = C >> 5
K:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = base.I32_extend16_s(B)
	if s < 0 {
		goto L
	}
	D = s >> 5
M:
	if r != D {
		goto e
	}
	E = d + 4
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s&2 != 0 {
		goto N
	}
	F = ah
O:
	ai = *(*int32)(unsafe.Add(a, uint32(E)+16))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if aj&2 != 0 {
		goto P
	}
	G = ai
Q:
	ak = Fn27942(m, G, F, r<<1)
	a = m.M
	if ak == 0 {
		e = d
		goto c
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H != 0 {
		q = q + 4
		d = H
		goto H
	}
	goto G
I:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if ae&1 == 0 {
		goto e
	}
	e = d
	goto c
J:
	r = af
	goto K
L:
	D = ag
	goto M
N:
	F = b + 6
	goto O
P:
	G = d + 10
	goto Q
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
d:
	goto D
A:
	t = *(*int32)(unsafe.Add(a, uint32(c)+112))
	u = *(*int32)(unsafe.Add(a, uint32(t)+744))
	if u == 0 {
		goto R
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	m.T0[aA].(func(*base.Module, int32))(m, u)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+744)) = K
	aC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aC {
		goto S
	}
T:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	Fn23803(m, b, aD+8, 1, l4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
S:
	Fn23046(m, c, l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto d
z:
	aq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aq {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto g
B:
	at = Fn23047(m, L)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn24872(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto C
R:
	*(*int32)(unsafe.Add(a, uint32(t)+744)) = K
	goto T
E:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.T0[aI].(func(*base.Module, int32))(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ao, bo, b, ap, bp, H, bq, aq, ar, as, at, y, I, aa, au, ab int32
	var g, J, K, br, av, aw, ax, ay, u, az, ac, ad, L, bs, ae, af int32
	var aA, ag, c, v, bt, l, bu, bv, bw, aB, aC, aD, bx, aE, N, O int32
	var e, f, aF, aG, aH, d, by, aI, aJ, k, bz, bA, bB, aK, aL, aM int32
	var bC, z, A, ah, aN, aO, P, aP, n, aQ, bD, aR, aS, aT, aU, B int32
	var aV, ai, C, bE, aW, aX, aY, aZ, o, bF, p, bG, bH, bI, a0, a1 int32
	var a2, bJ, D, a3, Q, R, a4, bK, q, h, S, a5, a6, a7, E, T int32
	var U, aj, V, ak, al, a8, w, W, X, Y, bL, a9, ba, bb, bc, x int32
	var bd, am, be, bf, bM, bg, F, r, bN, bh, bi, bj, s, bO, t, bP int32
	var bQ, bR, bk, bl, bm, bS, G, an, Z, bn, bT, i, j, bU, bV int32
	var bW, bX, bY int64
	_ = bU
	ao = 0
	bo = m.G0
	b = bo - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	bW = Fn26918(m, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	H = Fn26915(m, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	if H < 0 {
		i = 0
		j = ao
		goto a
	}
	aq = base.I32_wrap_i64(bW)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar&2130706432 != 16777216 {
		goto t
	}
	switch H - 8204 {
	case 0:
		goto u
	case 1:
		y = 255
		goto j
	default:
	}
	as = H - ar&2097151
	if 253 < uint32(as) {
		goto v
	}
	at = as
w:
	y = at
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	I = int32(uint32(y)>>23)&256 + y
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = aa + 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if 16 <= uint32(ab) {
		goto x
	}
	ad = ab
	L = au
y:
	if ad != 0 {
		goto z
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ae = bs
	af = L + 1
A:
	aA = ae + 1
	if 5 <= ae {
		goto B
	}
	aF = aA
	aG = af
C:
	aH = aF + 1
	d = aG
D:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if by == I {
		goto E
	}
	aO = d + 2
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(P) < 162 {
		n = aO
		goto k
	}
	if uint32(P) <= 215 {
		n = d + 3
		goto k
	}
	if uint32(P) <= 251 {
		n = d + 4
		goto k
	}
	aP = 1
	n = aO + int32(uint32(P)>>(uint(aP)%32))&aP + 3
k:
	aQ = aH - 1
	if 2 < aQ {
		aH = aQ
		d = n
		goto D
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bD == I {
		goto F
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = aT
G:
	B = aU
e:
	C = B
q:
	bX = Fn26918(m, l1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	aW = base.I32_wrap_i64(bX) - aq
	if C <= 1 {
		goto H
	}
	if l3 <= 0 {
		goto I
	}
	if l6 != 0 {
		goto J
	}
K:
	if l4 != 0 {
		goto L
	}
M:
	a3 = 1
	if l5 == 0 {
		Q = a3
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	Q = a3
r:
	if C == 2 {
		i = Q
		j = 1
		goto a
	}
	R = Q
N:
	if l2 <= aW {
		goto O
	}
	a4 = Fn26915(m, l1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	if a4 < 0 {
		goto P
	}
	q = 2
	h = R
	S = a4
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a5&2130706432 != 16777216 {
		goto R
	}
	switch S - 8204 {
	case 0:
		goto S
	case 1:
		E = 255
		goto l
	default:
	}
	a6 = S - a5&2097151
	if 253 < uint32(a6) {
		goto T
	}
	a7 = a6
U:
	E = a7
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T == 0 {
		goto V
	}
	U = T + 1
	aj = int32(uint32(E)>>23)&256 + E
	V = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= ak {
		goto W
	}
	if 16 <= uint32(V) {
		goto X
	}
	be = V
	bf = U
Y:
	bM = Fn25358(m, b, bf, be, aj)
	a = m.M
	r = bM
f:
	bY = Fn26918(m, l1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto c
	}
	bh = base.I32_wrap_i64(bY) - aq
	if 2 <= r {
		goto Z
	}
	if r == 0 {
		i = h
		j = q
		goto a
	}
	Z = h
aa:
	if l2 <= bh {
		i = Z
		j = q
		goto a
	}
	bn = Fn26915(m, l1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	if 0 <= bn {
		q = q + 1
		h = Z
		S = bn
		goto Q
	}
	i = Z
	j = q
a:
	if l7 != 0 {
		goto ab
	}
ac:
	bU = Fn23371(m, b)
	a = m.M
	bV = m.ExcPending
	if bV == 0 {
		m.G0 = b + 16
		return i
	}
c:
	return 0
t:
	y = H
	goto j
u:
	y = 254
	goto j
v:
	at = -1
	goto w
m:
	C = ai
	goto q
s:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	ai = aV
	goto m
x:
	g = ab
	J = au
	K = aa
ad:
	if uint32(g) <= 31 {
		goto ae
	}
	if g&1 != 0 {
		goto s
	}
	if uint32(g) < 162 {
		u = J
		goto n
	}
	if uint32(g) <= 215 {
		u = K + 2
		goto n
	}
	if uint32(g) <= 251 {
		u = K + 3
		goto n
	}
	ay = 1
	u = J + int32(uint32(g)>>(uint(ay)%32))&ay + 3
n:
	az = u + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 16 <= uint32(ac) {
		g = ac
		J = az
		K = u
		goto ad
	}
	ad = ac
	L = az
	goto y
ae:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if I != br {
		goto s
	}
	av = K + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g - 17
	aw = 1
	if g != 16 {
		ai = aw
		goto m
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if uint32(ax) < 32 {
		ai = aw
		goto m
	}
	C = ax&1 ^ 3
	goto q
z:
	ae = ad
	af = L
	goto A
B:
	ag = aA
	c = af
af:
	v = int32(uint32(ag) >> 1)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I < bt {
		goto ag
	}
	aE = c + 2
	N = ag - v
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(O) < 192 {
		e = N
		f = aE
		goto b
	}
	if uint32(O) <= 239 {
		e = N
		f = c + 3
		goto b
	}
	if uint32(O) <= 253 {
		e = N
		f = c + 4
		goto b
	}
	e = N
	f = aE + O&1 + 3
b:
	if 5 < e {
		ag = e
		c = f
		goto af
	}
	aF = e
	aG = f
	goto C
ag:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(l) < 192 {
		goto ah
	}
	if uint32(l) <= 239 {
		goto ai
	}
	if uint32(l) <= 253 {
		goto aj
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if l == 254 {
		e = v
		f = c + 5 + (aC<<8 | aD<<16 | aB)
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	e = v
	f = c + 6 + (bx | (aC<<16 | aD<<24 | aB<<8))
	goto b
ah:
	e = v
	f = c + 2 + l
	goto b
ai:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = v
	f = bu | l<<8 + c - 49149
	goto b
aj:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = v
	f = bv | (l<<16 | bw<<8) + c - 15728636
	goto b
E:
	aI = 1
	aJ = d + aI
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if k&aI != 0 {
		goto ak
	}
	if uint32(k) <= 161 {
		goto al
	}
	if uint32(k) <= 215 {
		goto am
	}
	if uint32(k) <= 251 {
		goto an
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if k == 252 {
		goto ao
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	z = bC | (aL<<16 | aM<<24 | aK<<8)
	A = d + 6
g:
	ah = z + A
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if uint32(aN) < 32 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	B = aN&1 ^ 3
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	B = 2
	goto e
al:
	z = int32(uint32(k)>>1) - 16
	A = d + 2
	goto g
am:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	z = bz + k<<7 - 20736
	A = d + 3
	goto g
an:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	z = bA | (k<<15 + bB<<8) - 7077888
	A = d + 4
	goto g
ao:
	z = aL<<8 | aM<<16 | aK
	A = d + 5
	goto g
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	B = 1
	goto e
F:
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if uint32(aS) < 32 {
		aU = aR
		goto G
	}
	B = aS&1 ^ 3
	goto e
H:
	aX = 0
	if C != 0 {
		R = aX
		goto N
	}
	i = aX
	j = 1
	goto a
I:
	Q = 0
	goto r
J:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = 1
	o = aY + aZ
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	p = int32(uint32(bF) >> (uint(aZ) % 32))
	if p <= 80 {
		goto aq
	}
	if uint32(p) <= 107 {
		goto ar
	}
	if uint32(p) <= 125 {
		goto as
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if p == 126 {
		goto at
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	D = bJ | (a1<<16 | a2<<24 | a0<<8)
h:
	*(*int32)(unsafe.Add(a, uint32(l6))) = D
	goto K
aq:
	D = p - 16
	goto h
ar:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	D = bG | p<<8 - 20736
	goto h
as:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	D = bH | (p<<16 | bI<<8) - 7077888
	goto h
at:
	D = a1<<8 | a2<<16 | a0
	goto h
L:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aW
	goto M
O:
	i = R
	j = 1
	goto a
P:
	i = R
	j = 1
	goto a
R:
	E = S
	goto l
S:
	E = 254
	goto l
T:
	a7 = -1
	goto U
V:
	r = 0
	goto f
d:
	r = F
	goto f
o:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	F = bg
	goto d
W:
	if V != aj {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	al = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak - al
	if ak != 0 {
		F = al
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if uint32(a8) < 32 {
		F = al
		goto d
	}
	r = a8&1 ^ 3
	goto f
X:
	w = V
	W = T
	X = U
au:
	Y = w & 255
	if uint32(Y) <= 31 {
		goto av
	}
	if w&1 != 0 {
		goto o
	}
	if uint32(Y) < 162 {
		x = X
		goto p
	}
	if uint32(Y) <= 215 {
		x = W + 2
		goto p
	}
	if uint32(Y) <= 251 {
		x = W + 3
		goto p
	}
	bc = 1
	x = X + int32(uint32(w)>>(uint(bc)%32))&bc + 3
p:
	bd = x + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 16 <= uint32(am) {
		w = am
		W = x
		X = bd
		goto au
	}
	be = am
	bf = bd
	goto Y
av:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aj != bL {
		goto o
	}
	a9 = W + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w - 17
	ba = 1
	if w&255 != 16 {
		F = ba
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32(bb) < 32 {
		F = ba
		goto d
	}
	r = bb&1 ^ 3
	goto f
Z:
	if h < l3 {
		goto aw
	}
	an = h
ax:
	if r != 2 {
		Z = an
		goto aa
	}
	i = an
	j = q
	goto a
aw:
	if l6 != 0 {
		goto ay
	}
az:
	if l4 != 0 {
		goto aA
	}
aB:
	if l5 != 0 {
		goto aC
	}
aD:
	an = h + 1
	goto ax
ay:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = 1
	s = bi + bj
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	t = int32(uint32(bO) >> (uint(bj) % 32))
	if t <= 80 {
		goto aE
	}
	if uint32(t) <= 107 {
		goto aF
	}
	if uint32(t) <= 125 {
		goto aG
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t == 126 {
		goto aH
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	G = bS | (bl<<16 | bm<<24 | bk<<8)
i:
	*(*int32)(unsafe.Add(a, uint32(l6+h<<2))) = G
	goto az
aE:
	G = t - 16
	goto i
aF:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	G = bP | t<<8 - 20736
	goto i
aG:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	G = bQ | (t<<16 | bR<<8) - 7077888
	goto i
aH:
	G = bl<<8 | bm<<16 | bk
	goto i
aA:
	*(*int32)(unsafe.Add(a, uint32(l4+h<<2))) = bh
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(l5+h<<2))) = q
	goto aD
ab:
	*(*int32)(unsafe.Add(a, uint32(l7))) = j
	goto ac
}
func Fn25954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, ae, b, af, C, u, ag, e, ah, ai, c, aj, ak, D, al, E int32
	var F, am, an, f, g, i, h, o, G, d, H, p, I, v, J, ao int32
	var K, L, ap, N, w, aq, O, ar, P, x, y, z, A, Q, R, S int32
	var q, T, as, at, U, j, k, l, au, av, aw, ax, ay, V, W, X int32
	var Y, Z, B, aa, n, r, az, ab, ac, aA, s, ad, aB int32
	_, _, _, _ = am, as, av, ax
	t = 0
	ae = m.G0
	b = ae - 16
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if t < af {
		goto c
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	u = base.I32_extend16_s(C)
	if C&17 != 0 {
		e = 0
		goto e
	}
	if u&2 != 0 {
		e = l1 + 6
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = ag
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(ai)
	c = l0 + 4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aj&1 != 0 {
		goto l
	}
m:
	D = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if E < D {
		goto n
	}
	F = E >> 5
o:
	am = Fn26644(m, c, D, F, b+8, 0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if u < 0 {
		goto p
	}
	f = u >> 5
q:
	if f <= 0 {
		goto r
	}
	g = 0
	i = t
	h = t
	o = -1
s:
	G = 1
	d = g + G
	H = g << (uint(G) % 32)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e+H))))
	if p == 39 {
		goto t
	}
	if i&255 != 0 {
		j = d
		k = p
		l = i
		goto b
	}
	if p != 123 {
		j = d
		k = p
		l = i
		goto b
	}
	if 0 < h {
		goto u
	}
	N = h
v:
	w = g + 2
	if f <= w {
		goto f
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(e+d<<1))))
	O = aq - 48
	if 9 < uint32(O&65535) {
		goto f
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(e+w<<1))))
	if ar == 125 {
		S = g
		q = O
		goto w
	}
f:
	if f <= d {
		goto g
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(e+d<<1))))
	if 8 < uint32((P-49)&65535) {
		goto g
	}
	if w == f {
		goto d
	}
	x = H + (e + 4)
	y = g
	z = P - 48
x:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if uint32((A-48)&65535) <= 9 {
		goto y
	}
	if A != 125 {
		goto d
	}
	S = y
	q = z
w:
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(q)
	T = 0
	as = Fn26628(m, c, b+10, T, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if o < q {
		goto z
	}
	U = o
A:
	B = S + 3
	aa = T
	n = N
	r = U
B:
	if B < f {
		g = B
		i = aa
		h = n
		o = r
		goto s
	}
	if n <= 0 {
		s = r
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if ab < 0 {
		goto C
	}
	ac = ab >> 5
D:
	Fn26682(m, c, n^-1+ac, (n+256)&65535)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	s = r
h:
	if s < l3 {
		goto E
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
c:
	m.G0 = b + 16
	return
l:
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ak)
	goto m
n:
	F = al
	goto o
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
F:
	Fn26682(m, c, 0, ad)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
p:
	f = ah
	goto q
r:
	s = -1
	goto h
j:
	B = X
	aa = Y
	n = Z
	r = o
	goto B
b:
	if h == 0 {
		goto G
	}
H:
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(k)
	ax = Fn26628(m, c, b+14, 0, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	V = h + 1
	if V != 65279 {
		goto I
	}
	W = 0
J:
	X = j
	Y = l
	Z = W
	goto j
K:
	j = g + 2
	k = v
	l = 1
	goto b
t:
	if f <= d {
		v = 39
		goto k
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e+d<<1))))
	if I != 39 {
		v = I
		goto k
	}
	j = g + 2
	k = 39
	l = i
	goto b
k:
	J = 0
	if i&255 != 0 {
		X = d
		Y = J
		Z = h
		goto j
	}
	switch v - 123 {
	case 0, 2:
		goto K
	default:
		j = d
		k = 39
		l = J
		goto b
	}
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if K < 0 {
		goto L
	}
	L = K >> 5
M:
	Fn26682(m, c, h^-1+L, (h+256)&65535)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = 0
	goto v
L:
	L = ao
	goto M
y:
	Q = z*10 + A - 48
	if 255 < uint32(Q) {
		goto d
	}
	R = y + 1
	if R != f-2 {
		x = x + 2
		y = R
		z = Q
		goto x
	}
	goto d
z:
	U = q
	goto A
G:
	au = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(au)
	av = Fn26628(m, c, b+12, 0, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto H
I:
	W = V
	goto J
C:
	ac = az
	goto D
E:
	ad = s + 1
	if l2 <= ad {
		goto F
	}
	goto i
	goto i
}
func Fn26186(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, ah, ai, aj, ak, v, c, al, am, i, j, an, b, k, w, x int32
	var ao, d, l, g, n, y, z, A, B, C, D, h, E, ap, F, o int32
	var G, H, I, J, e, K, p, aq, L, ar, as, at, q, N, O, P int32
	var Q, r, R, S, au, T, U, V, W, f, X, Y, Z, aa, ab, s int32
	var t, ac, ad, ae, af, u, av, aw, ax, ay int32
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ag {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[136]))
	if ah == 2 {
		goto e
	}
	ai = Fn26496(m, 25707152)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto e
	}
	Fn26125(m, 22, 17891)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = 0
	c = Fn26350(m, v, 24281948, 24281952, 17892, v, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < am {
		goto f
	}
	i = 0
	if c == i {
		b = i
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		b = i
		goto g
	}
	an = Fn26336(m, j)
	a = m.M
	b = an + j
g:
	k = -1
	if c == 0 {
		d = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w == 0 {
		d = k
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if x < 0 {
		d = k
		goto d
	}
	ao = Fn26336(m, w)
	a = m.M
	d = x - ao
d:
	if d < 5 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(l) < 8 {
		goto b
	}
	g = l + 1
	n = g << 2
	if d <= n {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[138])) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[139])) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[140])) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[141])) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, _consts[142])) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, _consts[143])) = D
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[144])) = h
	*(*int32)(unsafe.Add(a, _consts[145])) = c
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[146])) = E
	if l != 8 {
		goto h
	}
i:
	F = 2
	if uint32(g) <= uint32(F) {
		goto j
	}
	o = g
k:
	G = 1
	H = o - G
	I = 3
	J = H & I
	if uint32(o-2) < uint32(I) {
		P = n
		Q = G
		goto l
	}
	e = b + 16
	K = n
	p = 0
m:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	L = 4
	ar = *(*int32)(unsafe.Add(a, uint32(e-L)))
	as = *(*int32)(unsafe.Add(a, uint32(e-12)))
	at = *(*int32)(unsafe.Add(a, uint32(e-8)))
	q = (aq+(ar+(as+at)))<<1 + K
	N = p + L
	if H&-4 != N {
		e = e + 16
		K = q
		p = N
		goto m
	}
	if J == 0 {
		W = q
		goto n
	}
	P = q
	Q = p + 5
l:
	r = Q<<2 + b
	R = P
	S = J
o:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	T = 1
	U = au<<(uint(T)%32) + R
	V = S - T
	if V != 0 {
		r = r + 4
		R = U
		S = V
		goto o
	}
	W = U
n:
	if d < W {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = b + g<<2
	f = 1
	X = y + g<<(uint(f)%32)
	*(*int32)(unsafe.Add(a, _consts[148])) = b + X<<(uint(f)%32)
	Y = X + z
	*(*int32)(unsafe.Add(a, _consts[149])) = b + Y<<(uint(f)%32)
	Z = Y + A
	*(*int32)(unsafe.Add(a, _consts[150])) = b + Z<<(uint(f)%32)
	aa = Z + B
	*(*int32)(unsafe.Add(a, _consts[151])) = b + aa<<(uint(f)%32)
	ab = aa + C
	*(*int32)(unsafe.Add(a, _consts[152])) = b + ab<<(uint(f)%32)
	s = ab + D
	if h != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[153])) = 24281962
	ad = 1
	*(*int32)(unsafe.Add(a, _consts[154])) = b + s<<(uint(ad)%32) + h<<(uint(ad)%32)
	af = 0
r:
	u = 1
	*(*int32)(unsafe.Add(a, _consts[155])) = b + s<<(uint(u)%32) + h<<(uint(u)%32) + af<<(uint(u)%32)
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[137])) = aw
	Fn26497(m, 25707152)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	return base.B2i32(ay <= 0)
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	Fn26356(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto f
e:
	O = *(*int32)(unsafe.Add(a, _consts[137]))
	if O <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	goto c
a:
	return 0
h:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, _consts[156])) = ap
	goto i
j:
	o = F
	goto k
s:
	*(*int32)(unsafe.Add(a, _consts[153])) = t
	*(*int32)(unsafe.Add(a, _consts[154])) = t + h<<1
	if ac&65535 != 0 {
		goto t
	}
	ae = 0
u:
	af = ae
	goto r
p:
	t = b + s<<1
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if uint32(ac) < 2 {
		goto s
	}
	goto q
t:
	ae = E
	goto u
}
func Fn26587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, ax, ay, j, o, az, q, r, aA, s, I, d, J, K, L int32
	var f, N, aB, k, i, aC, O, P, aD, t, u, aE, v, Q, e, R int32
	var S, T, g, U, l, w, x, aF, V, aG, W, X, y, Y, z, aH int32
	var Z, aa, aI, ab, A, n, B, c, C, aJ, D, ac, aK, ad, ae, af int32
	var aL, aM, aN, E, aO, aP, ag, ah, aQ, aR, aS, aT, ai, aj, ak, aU int32
	var aV, p, aW, aX, aY, aZ, al, am, a0, a1, an, a2, a3, a4, a5, a6 int32
	var ao, a7, ap, F, a8, aq, a9, ar, as, G, ba, at, au, bb, av, H int32
	var bc, bd, be, bf, bg, bh, bi, h int32
	_, _, _, _, _, _, _ = aM, aX, a0, a5, bd, bf, bh
	aw = m.G0
	b = aw - 80
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ax {
		h = -1
		goto b
	}
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ay)
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if O < 0 {
		goto l
	}
	P = O >> 5
m:
	if P <= k {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if t < 0 {
		goto o
	}
	u = t >> 5
p:
	if uint32(u) <= uint32(k) {
		g = 65535
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t&2 != 0 {
		goto q
	}
	v = aE
r:
	Q = v + k<<1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if e&63488 != 55296 {
		g = e
		goto c
	}
	if e&1024 == 0 {
		goto s
	}
	if k <= 0 {
		g = e
		goto c
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(Q-2))))
	if T&64512 != 55296 {
		g = e
		goto c
	}
	g = e + T<<10 - 56613888
c:
	U = g
t:
	l = U
u:
	if uint32(l) < 65536 {
		goto v
	}
	w = 2
w:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
		y = l
		Y = w
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = aF + w
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	if W < 0 {
		goto x
	}
	X = W >> 5
y:
	if V != X {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	n = l
i:
	if n != 36 {
		c = n
		goto e
	}
	if l1&1 == 0 {
		c = n
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B != 0 {
		goto z
	}
	c = 36
e:
	if l1&4 != 0 {
		goto A
	}
B:
	if c != 92 {
		h = c
		goto b
	}
	if l1&2 == 0 {
		h = 92
		goto b
	}
	aK = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24307284
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ae == ad {
		goto C
	}
	af = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = Fn26684(m, b+16, af, af, ae, aL, 12)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
D:
	ao = Fn26657(m, b+16, b+12)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto E
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(G)+4))
	at = ba + ap
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = int32(*(*int16)(unsafe.Add(a, uint32(au)+4)))
	if av < 0 {
		goto F
	}
	H = av >> 5
G:
	if at <= H {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = H
f:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bc)
	if ao < 0 {
		goto H
	}
	bf = Fn26647(m, b+16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	h = ao
b:
	m.G0 = b + 80
	return h
I:
	bh = Fn26647(m, b+16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	h = 36
	goto b
C:
	an = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a5 = Fn26684(m, b+16, an, an, a2, a4, 12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto D
z:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if ag < 0 {
		goto J
	}
	ah = ag >> 5
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	m.T0[aR].(func(*base.Module, int32, int32, int32, int32, int32))(m, b+16, B, E, aO, ah)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if ai < 0 {
		goto L
	}
	aj = ai >> 5
M:
	if aj == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	p = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ak, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	if p == 0 {
		goto N
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if al < 0 {
		goto O
	}
	am = al >> 5
P:
	if am == 0 {
		goto Q
	}
R:
	a0 = Fn26647(m, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Z = aH + Y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(aa)+4)))
	if ab < 0 {
		goto S
	}
	A = ab >> 5
T:
	if Z <= A {
		n = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = A
	n = y
	goto i
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if q < 0 {
		goto U
	}
	r = q >> 5
V:
	if uint32(r) <= uint32(o) {
		f = 65535
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if q&2 != 0 {
		goto W
	}
	s = aA
X:
	I = s + o<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if d&63488 != 55296 {
		f = d
		goto d
	}
	if d&1024 == 0 {
		goto Y
	}
	if o <= 0 {
		f = d
		goto d
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(I-2))))
	if L&64512 != 55296 {
		f = d
		goto d
	}
	f = d + L<<10 - 56613888
d:
	N = f
Z:
	l = N
	goto u
U:
	r = az
	goto V
W:
	s = j + 6
	goto X
Y:
	J = o + 1
	if J == r {
		f = d
		goto d
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(s+J<<1))))
	if K&64512 != 56320 {
		f = d
		goto d
	}
	N = d<<10 + K - 56613888
	goto Z
l:
	P = aC
	goto m
n:
	y = -1
	Y = 2
	goto h
o:
	u = aD
	goto p
q:
	v = i + 6
	goto r
s:
	R = k + 1
	if R == u {
		g = e
		goto c
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(v+R<<1))))
	if S&64512 != 56320 {
		g = e
		goto c
	}
	U = e<<10 + S - 56613888
	goto t
v:
	w = 1
	goto w
x:
	X = aG
	goto y
S:
	A = aI
	goto T
A:
	C = 0
	if c < C {
		D = C
		goto j
	}
	if uint32(c) <= 255 {
		goto aa
	}
	if 27 < uint32(c-8206) {
		D = C
		goto j
	}
	D = base.B2i32(uint32(c-8232) < 4294967272)
j:
	ac = D
ab:
	if ac != 0 {
		goto g
	}
	goto B
aa:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))))
	ac = int32(uint32(aJ)>>2) & 1
	goto ab
a:
	return 0
J:
	ah = aP
	goto K
L:
	aj = aT
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65554
	aX = Fn26647(m, b+16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	h = -1
	goto b
O:
	am = aZ
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto R
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = a8 + ap
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aq
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(F)+4)))
	if ar < 0 {
		goto ac
	}
	as = ar >> 5
ad:
	if aq != as {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto f
ac:
	as = a9
	goto ad
F:
	H = bb
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65540
	bd = Fn26647(m, b+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	h = -1
	goto b
}
func Fn26936(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, aT, h, aU, p, k, ab, u, ac, v, ad, ae, af, i, l, ag int32
	var w, ah, x, ai, aj, ak, j, y, e, b, al, D, J, n, o, am int32
	var K, c, an, aV, ao, L, aW, ap, N, aX, aq, ar, as, aY, O, aZ int32
	var at, a0, au, f, P, Q, z, a1, av, a2, a3, r, aw, E, s, t int32
	var A, R, S, ax, ay, T, q, d, az, a4, aA, U, a5, aB, V, a6 int32
	var aC, aD, aE, a7, W, a8, aF, a9, aG, g, X, Y, aH, aI, ba, Z int32
	var aa, aJ, B, aK, aL, aM, aN, bb, F int32
	var G, aO, aP, H, aQ, aR, I, aS int64
	_ = bb
	C = 0
	aT = m.G0
	h = aT - 16
	m.G0 = h
	aU = *(*int32)(unsafe.Add(a, uint32(l5)))
	if C < aU {
		F = C
		goto g
	}
	if 0 <= l4 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	F = C
g:
	m.G0 = h + 16
	return F
j:
	G = int64(*(*int32)(unsafe.Add(a, uint32(l0)+88)))
	if l1 < G {
		goto n
	}
	aO = G
o:
	aP = 0
	if aP <= l1 {
		goto p
	}
	H = aP
q:
	if l2 < G {
		goto r
	}
	aQ = G
s:
	aR = 0
	if aR <= l2 {
		goto t
	}
	I = aR
u:
	if I < H {
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	k = base.I32_wrap_i64(H)
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if aS <= H {
		goto w
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(k+p))))
	if 0 <= ab {
		goto x
	}
	if uint32((ab+62)&255) < 51 {
		goto y
	}
	if k == 0 {
		goto z
	}
	u = k - 1
	ac = int32(*(*int8)(unsafe.Add(a, uint32(p+u))))
	if 0 <= ac {
		i = u
		goto c
	}
	if uint32((ac+62)&255) < 51 {
		i = u
		goto c
	}
	if u == 0 {
		i = u
		goto c
	}
	v = k - 2
	ad = int32(*(*int8)(unsafe.Add(a, uint32(p+v))))
	if 0 <= ad {
		i = v
		goto c
	}
	if v != 0 {
		goto A
	}
	ae = v
B:
	if uint32((ad+62)&255) < 51 {
		goto C
	}
	af = ae
D:
	i = af
c:
	l = base.I32_wrap_i64(I)
	if aS <= I {
		goto E
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l+p))))
	if 0 <= ag {
		goto F
	}
	if uint32((ag+62)&255) < 51 {
		goto G
	}
	if l == 0 {
		goto H
	}
	w = l - 1
	ah = int32(*(*int8)(unsafe.Add(a, uint32(p+w))))
	if 0 <= ah {
		j = w
		goto d
	}
	if uint32((ah+62)&255) < 51 {
		j = w
		goto d
	}
	if w == 0 {
		j = w
		goto d
	}
	x = l - 2
	ai = int32(*(*int8)(unsafe.Add(a, uint32(p+x))))
	if 0 <= ai {
		j = x
		goto d
	}
	if x != 0 {
		goto I
	}
	aj = x
J:
	if uint32((ai+62)&255) < 51 {
		goto K
	}
	ak = aj
L:
	j = ak
d:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	e = i + p
	b = j - i
	if b <= y {
		goto M
	}
	al = 0
	if l3 != 0 {
		goto N
	}
	D = al
O:
	if uint32(D) <= uint32(l3) {
		s = y
		t = al
		A = l3
		goto e
	}
	J = y
	n = l3
P:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(J+e))))
	am = base.I32_extend8_s(o)
	if 0 <= am {
		goto Q
	}
	K = h + 12
	c = *(*int32)(unsafe.Add(a, uint32(K)))
	if 244 < o {
		f = c
		goto a
	}
	if b == c {
		f = c
		goto a
	}
	if 240 <= o {
		goto R
	}
	if 224 <= o {
		goto S
	}
	if o < 194 {
		f = c
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+c))))
	au = (a0 ^ -128) & 255
	if 63 < uint32(au) {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = c + 1
	z = o<<6 + au - 12288
T:
	if uint32(z) <= 65535 {
		goto U
	}
	a1 = int32(uint32(z)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(a1)
	av = n + 2
	if uint32(D) <= uint32(av) {
		goto V
	}
	a3 = z&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(a3)
	r = n + 4
k:
	aw = 0
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if b <= E {
		s = E
		t = aw
		A = r
		goto e
	}
	if uint32(r) < uint32(D) {
		J = E
		n = r
		goto P
	}
	s = E
	t = aw
	A = r
e:
	if s < b {
		goto W
	}
	aJ = t
X:
	B = aJ + (A-l3)>>1
	if l5 == 0 {
		goto f
	}
	if B < 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < aK {
		goto f
	}
	if B < l4 {
		goto Y
	}
	if l4 == B {
		goto Z
	}
	aM = 15
aa:
	aN = aM
ab:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aN
f:
	bb = Fn26935(m, l0, base.I64_extend_i32_s(j), 1)
	a = m.M
	F = B
	goto g
l:
	if l3 != 0 {
		goto j
	}
	if l4 == 0 {
		goto j
	}
	goto m
n:
	aO = l1
	goto o
p:
	H = aO
	goto q
r:
	aQ = l2
	goto s
t:
	I = aQ
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8
	F = C
	goto g
w:
	i = k
	goto c
x:
	i = k
	goto c
y:
	i = k
	goto c
z:
	i = k
	goto c
A:
	ae = k - 3
	goto B
C:
	af = v
	goto D
E:
	j = l
	goto d
F:
	j = l
	goto d
G:
	j = l
	goto d
H:
	j = l
	goto d
I:
	aj = l - 3
	goto J
K:
	ak = x
	goto L
M:
	s = y
	t = 0
	A = l3
	goto e
N:
	D = l3 + l4<<1
	goto O
Q:
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(am)
	r = n + 2
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(K))) = Q
	z = P
	goto T
ac:
	P = 65533
	Q = f
	goto h
a:
	goto ac
R:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+c))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an)>>4))+uint32(_consts[158]))))
	ao = o & 7
	if int32(uint32(aV)>>(uint(ao)%32))&1 == 0 {
		f = c
		goto a
	}
	L = c + 1
	if b == L {
		goto ad
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e+L))))
	ap = aW ^ 128
	if 63 < uint32(ap) {
		f = L
		goto a
	}
	N = c + 2
	if b == N {
		f = b
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(N+e))))
	aq = (aX ^ -128) & 255
	if 63 < uint32(aq) {
		f = N
		goto a
	}
	P = ap<<6 | aq | (an<<12&258048 | ao<<18)
	Q = c + 3
	goto h
ad:
	f = b
	goto a
S:
	ar = o & 15
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e+c))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[159]))))
	if int32(uint32(aY)>>(uint(int32(uint32(as)>>5))%32))&1 == 0 {
		f = c
		goto a
	}
	O = c + 1
	if O == b {
		f = b
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(O+e))))
	at = (aZ ^ -128) & 255
	if 63 < uint32(at) {
		f = O
		goto a
	}
	P = as<<6&4032 | ar<<12 | at
	Q = c + 2
	goto h
U:
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(z)
	r = n + 2
	goto k
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = a2
	t = 1
	A = av
	goto e
W:
	R = s
	S = t
ae:
	ax = R + 1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ax
	ay = int32(*(*int8)(unsafe.Add(a, uint32(R+e))))
	if 0 <= ay {
		goto af
	}
	T = h + 12
	q = ay & 255
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	if 244 < q {
		g = d
		goto b
	}
	if b == d {
		g = d
		goto b
	}
	if 240 <= q {
		goto ag
	}
	if 224 <= q {
		goto ah
	}
	if q < 194 {
		g = d
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	aG = (a9 ^ -128) & 255
	if 63 < uint32(aG) {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = d + 1
	aH = q<<6 + aG - 12288
ai:
	if uint32(aH) < 65536 {
		goto aj
	}
	aI = 2
ak:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = aI + S
	aa = ba
al:
	if aa < b {
		R = aa
		S = Z
		goto ae
	}
	aJ = Z
	goto X
af:
	Z = S + 1
	aa = ax
	goto al
i:
	*(*int32)(unsafe.Add(a, uint32(T))) = Y
	aH = X
	goto ai
am:
	X = 65533
	Y = g
	goto i
b:
	goto am
ag:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>4))+uint32(_consts[158]))))
	aA = q & 7
	if int32(uint32(a4)>>(uint(aA)%32))&1 == 0 {
		g = d
		goto b
	}
	U = d + 1
	if b == U {
		goto an
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+U))))
	aB = a5 ^ 128
	if 63 < uint32(aB) {
		g = U
		goto b
	}
	V = d + 2
	if b == V {
		g = b
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(V+e))))
	aC = (a6 ^ -128) & 255
	if 63 < uint32(aC) {
		g = V
		goto b
	}
	X = aB<<6 | aC | (az<<12&258048 | aA<<18)
	Y = d + 3
	goto i
an:
	g = b
	goto b
ah:
	aD = q & 15
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[159]))))
	if int32(uint32(a7)>>(uint(int32(uint32(aE)>>5))%32))&1 == 0 {
		g = d
		goto b
	}
	W = d + 1
	if W == b {
		g = b
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(W+e))))
	aF = (a8 ^ -128) & 255
	if 63 < uint32(aF) {
		g = W
		goto b
	}
	X = aE<<6&4032 | aD<<12 | aF
	Y = d + 2
	goto i
aj:
	aI = 1
	goto ak
Y:
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+B<<1))) = uint16(aL)
	if aK == -124 {
		aN = aL
		goto ab
	}
	goto f
Z:
	aM = -124
	goto aa
}
func Fn26969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, aU, d, aV, B, Z, aa, ab, ac, C, o, ad, aW, ae, D, af int32
	var t, aX, E, ag, aY, ah, aZ, j, F, a0, G, ai, a1, u, H, aj int32
	var f, a2, I, J, a3, K, a4, L, k, ak, a5, al, am, e, h, g int32
	var N, v, w, O, P, a6, Q, an, a7, ao, a8, b, ap, a9, aq, ba int32
	var bb, bc, x, ar, as, at, l, au, R, S, av, aw, ax, ay, az, T int32
	var aA, aB, aC, aD, bd, aE, y, be, U, aF, bf, aG, bg, c, bh, aH int32
	var bi, bj, bk, p, q, r, aI, n, aJ, bl, bm, bn, bo, aK, bp, bq int32
	var V, aL, W, z, aM, X, br, A, aN, bs, aO, bt, aP, aQ, aR, aS int32
	var bu, Y, aT, bv, i int32
	s = 0
	aU = m.G0
	d = aU - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if B < s {
		goto p
	}
	Z = B >> 5
q:
	if Z <= 0 {
		i = l1
		goto a
	}
	aa = 6
	ab = l0 + aa
	ac = B
	C = s
	o = s
	ad = s
r:
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if ac&2 != 0 {
		goto s
	}
	ae = aW
t:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(ae+C))))
	switch D - 32 {
	case 0:
		goto u
	case 1, 2:
		goto v
	case 3:
		goto w
	default:
	}
	if D == 126 {
		goto g
	}
v:
	aE = -1
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l2 <= y {
		i = aE
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y + 1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if U < 0 {
		goto x
	}
	aF = U >> 5
y:
	if uint32(y) < uint32(aF) {
		goto z
	}
	c = 65535
A:
	if uint32(c) <= 55295 {
		goto B
	}
	if uint32(c) <= 65535 {
		goto C
	}
	if 1114111 < uint32(c) {
		p = 3596
		goto d
	}
	if 919551 < uint32(c) {
		p = 13540
		goto d
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[160]))))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bj<<1)+uint32(_consts[161]))))
	p = c&31 + bk<<2
d:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[161]))))
	if q&8 == 0 {
		goto D
	}
	r = int32(uint32(q)>>3) & 8190
	aI = r + 24075186
	n = int32(*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[162]))))
	if q&2 == 0 {
		goto h
	}
	if n&16 == 0 {
		goto h
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[163]))))
	if n&256 != 0 {
		goto E
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(aI+aJ<<1))))
	V = bl
F:
	if n&1024 != 0 {
		goto G
	}
	aL = V
H:
	W = aL + c
i:
	z = W
e:
	if D == z&65535 {
		aR = o
		goto j
	}
	i = aE
a:
	m.G0 = d + 16
	return i
p:
	Z = aV
	goto q
I:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = bv
	goto a
j:
	aS = ad + 1
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if Y < 0 {
		goto J
	}
	aT = Y >> 5
K:
	if aS < aT {
		ac = Y
		C = C + 2
		o = aR
		ad = aS
		goto r
	}
	goto I
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aP
	aR = aQ
	goto j
g:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	X = base.I32_extend16_s(aM)
	if aM&17 != 0 {
		A = 0
		goto l
	}
	if X&2 != 0 {
		A = l0 + 6
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = br
l:
	aN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X < 0 {
		goto L
	}
	aO = X >> 5
M:
	bt = Fn25707(m, A+aN<<1, aO-aN)
	a = m.M
	aP = (bt - A) >> 1
	aQ = o
	goto k
N:
	aP = aD
	aQ = o + 1
	goto k
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a1
	u = 0
	H = 10
	aj = d + 8
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	if l2 <= f {
		goto O
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if I < 0 {
		goto P
	}
	J = I >> 5
Q:
	if uint32(J) <= uint32(f) {
		goto R
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I&2 != 0 {
		goto S
	}
	K = a3
T:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(K+f<<1))))
	if a4 != 48 {
		goto U
	}
	L = 8
	k = f + 1
	if l2 <= k {
		goto V
	}
	if uint32(J) <= uint32(k) {
		goto W
	}
	ak = 1
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(K+k<<(uint(ak)%32)))))
	if a5|32 != 120 {
		e = k
		h = ak
		g = L
		goto b
	}
	al = 16
	am = f + 2
X:
	e = am
	h = 0
	g = al
b:
	if l2 < e {
		goto Y
	}
	N = l2
Z:
	if l2 <= e {
		ax = u
		ay = h
		goto aa
	}
	v = e
	w = u
	O = h
	P = e << 1
ab:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if Q < 0 {
		goto ac
	}
	an = Q >> 5
ad:
	if uint32(v) < uint32(an) {
		goto ae
	}
	b = 65535
af:
	ap = -1
	if 34 < uint32((g-2)&255) {
		l = ap
		goto c
	}
	if uint32(b) <= 55295 {
		goto ag
	}
	if uint32(b) <= 65535 {
		goto ah
	}
	if 1114111 < uint32(b) {
		x = 4756
		goto f
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[164]))))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+bb<<1)+uint32(_consts[165]))))
	x = b&31 + bc<<2
f:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[165]))))
	if 703 < uint32(ar) {
		goto m
	}
	as = int32(uint32(ar) >> 6)
	if as == 0 {
		goto m
	}
	l = as - 1
c:
	au = base.I32_extend8_s(l)
	if g <= au {
		goto ai
	}
	R = au
aj:
	if R < 0 {
		az = v
		T = w
		aA = O
		goto ak
	}
	S = R + w*g
	if S <= w {
		goto al
	}
	av = 1
	aw = v + av
	if N != aw {
		v = aw
		w = S
		O = O + av
		P = P + 2
		goto ab
	}
	ax = S
	ay = 1
aa:
	az = N
	T = ax
	aA = ay
ak:
	if aA == 0 {
		aB = T
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = az
	aC = T
am:
	*(*int32)(unsafe.Add(a, uint32(l4+o<<2))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aD != bd {
		goto N
	}
	i = -1
	goto a
u:
	af = -1
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l2 <= t {
		i = af
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if E < 0 {
		goto an
	}
	ag = E >> 5
ao:
	if uint32(t) < uint32(ag) {
		goto ap
	}
	j = 65535
aq:
	F = 0
	if j < F {
		G = F
		goto o
	}
	if uint32(j) <= 255 {
		goto ar
	}
	if 27 < uint32(j-8206) {
		G = F
		goto o
	}
	G = base.B2i32(uint32(j-8232) < 4294967272)
o:
	ai = G
as:
	if ai == 0 {
		i = af
		goto a
	}
	goto g
s:
	ae = l3 + aa
	goto t
an:
	ag = aX
	goto ao
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E&2 != 0 {
		goto at
	}
	ah = aY
au:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1+ah))))
	j = aZ
	goto aq
at:
	ah = ab
	goto au
ar:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[157]))))
	ai = int32(uint32(a0)>>2) & 1
	goto as
O:
	al = H
	am = f
	goto X
P:
	J = a2
	goto Q
R:
	e = f
	h = u
	g = H
	goto b
S:
	K = l0 + 6
	goto T
U:
	e = f
	h = u
	g = H
	goto b
V:
	e = k
	h = 1
	g = L
	goto b
W:
	e = k
	h = 1
	g = L
	goto b
Y:
	N = e
	goto Z
n:
	aC = aB
	goto am
al:
	aB = 0
	goto n
ac:
	an = a6
	goto ad
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q&2 != 0 {
		goto av
	}
	ao = a7
aw:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ao+P))))
	b = a8
	goto af
av:
	ao = l0 + 6
	goto aw
m:
	if uint32(b-97) <= 25 {
		l = b - 87
		goto c
	}
	if uint32(b-65) <= 25 {
		l = b - 55
		goto c
	}
	if uint32(b-65345) <= 25 {
		l = b - 55
		goto c
	}
	if 26 <= uint32(b-65313) {
		goto ax
	}
	at = b - 23
ay:
	l = at
	goto c
ag:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[165]))))
	x = b&31 + a9<<2
	goto f
ah:
	if uint32(b) < 56320 {
		goto az
	}
	aq = 0
aA:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+aq)+uint32(_consts[165]))))
	x = b&31 + ba<<2
	goto f
az:
	aq = 640
	goto aA
ax:
	at = -1
	goto ay
ai:
	R = ap
	goto aj
x:
	aF = be
	goto y
z:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U&2 != 0 {
		goto aB
	}
	aG = bf
aC:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1+aG))))
	c = bg
	goto A
aB:
	aG = ab
	goto aC
B:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[161]))))
	p = c&31 + bh<<2
	goto d
C:
	if uint32(c) < 56320 {
		goto aD
	}
	aH = 0
aE:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+aH)+uint32(_consts[161]))))
	p = c&31 + bi<<2
	goto d
aD:
	aH = 640
	goto aE
D:
	if q&2 == 0 {
		W = c
		goto i
	}
	z = c + base.I32_extend16_s(q)>>7
	goto e
E:
	aK = aI + aJ<<2
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+2)))
	V = bp<<16 | bq
	goto F
h:
	if n&1 == 0 {
		W = c
		goto i
	}
	if n&256 != 0 {
		bn = int32(*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[166]))))
		bo = int32(*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[167]))))
		z = bn<<16 | bo
		goto e
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[166]))))
	z = bm
	goto e
G:
	aL = 0 - V
	goto H
L:
	aO = bs
	goto M
J:
	aT = bu
	goto K
}
func Fn27159(m *base.Module, l0 int32) int32 {
	a := m.M
	var am, i, E, an, ao, q, o, F, G, ap, H, I, aq, J, r, ar int32
	var K, L, s, j, k, N, O, P, as, Q, at, R, c, au, S, av int32
	var T, d, aw, U, t, u, ax, ay, V, v, W, az, aA, w, aB, x int32
	var aC, y, X, aD, Y, aE, Z, aF, aG, z, aH, A, aI, aJ, aa, aK int32
	var g, h, aL, aM, ab, ac, B, l, n, ad, ae, af, aN, ag, aO, ah int32
	var e, aP, ai, aQ, aj, f, aR, ak, C, D, aS, aT, p, aU, aV, aW int32
	var al, aX, b int32
	am = m.G0
	i = am - 16
	m.G0 = i
	E = -1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if an == E {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if o < q {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+644)) = 0
	J = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 0
	r = J
t:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	if 8191 < ar-r {
		goto l
	}
	K = r - -8192
	L = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	if uint32(K) <= uint32(s) {
		t = L
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	k = K - j
	N = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if j < N {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+644)) = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 0
w:
	if uint32(k) <= uint32(s) {
		t = L
		goto f
	}
	R = s
x:
	c = R << 1
	if 0 < c {
		goto y
	}
z:
	if uint32(c) < uint32(k) {
		goto g
	}
	if c <= 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	S = Fn27980(m, au, c)
	a = m.M
	if S == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = S
	u = 0
m:
	if u == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if ax-ay < 100 {
		goto a
	}
l:
	V = 0
	v = 1
n:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	w = Fn27176(m, l0, W+az, aA-W)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if w < 0 {
		goto A
	}
	if w != 0 {
		goto B
	}
	X = 1
	if v&X == 0 {
		g = X
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+707)))
	if aD != 0 {
		goto C
	}
	Y = Fn27160(m, l0, 1, 0, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	switch Y {
	case 0:
		b = Y
		goto c
	case 1:
		goto o
	default:
	}
D:
	Fn27161(m, l0, 9215811, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
e:
	Fn27042(m, l0, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
a:
	b = -1
c:
	m.G0 = i + 16
	return b
q:
	Fn27161(m, l0, 8685019, 0)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		b = E
		goto c
	}
b:
	return 0
r:
	if o <= 0 {
		r = q
		goto t
	}
	F = q - o
	if F != 0 {
		goto E
	}
F:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	I = ap - H
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = I
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = aq - H
	J = I
	goto s
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	base.MemoryCopy(m, G, o+G, F)
	goto F
f:
	u = t
	goto m
u:
	if j <= 0 {
		goto w
	}
	O = N - j
	if O != 0 {
		goto G
	}
H:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = as - Q
	at = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = at - Q
	goto v
G:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	base.MemoryCopy(m, P, j+P, O)
	goto H
y:
	if uint32(c) < uint32(k) {
		R = c
		goto x
	}
	goto z
g:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	T = av
I:
	d = T - -8192
	if 0 < d {
		goto J
	}
K:
	if uint32(d) < uint32(k) {
		goto h
	}
	if d <= 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	U = Fn27980(m, aw, d)
	a = m.M
	if U == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = U
	u = 0
	goto m
J:
	if uint32(d) < uint32(k) {
		T = d
		goto I
	}
	goto K
h:
	Fn27193(m, l0+724, 9314277)
	a = m.M
	t = -1
	goto f
L:
	if x != 65536 {
		goto a
	}
	goto e
M:
	b = 0
	goto c
N:
	if A == 65536 {
		goto e
	}
	goto a
O:
	h = Fn27178(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if 0 < h {
		goto P
	}
	if h != 0 {
		goto Q
	}
	al = g
R:
	b = al
	goto c
d:
	goto O
S:
	aa = 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	if 8191 < aK-y {
		V = aa
		v = 0
		goto n
	}
	g = aa
	goto d
T:
	if v&1 == 0 {
		g = V
		goto d
	}
	b = 0
	goto c
A:
	x = *(*int32)(unsafe.Add(a, _consts[57]))
	if x == 27 {
		goto n
	}
	switch x - 6 {
	case 0:
		goto T
	case 1, 2, 3, 4, 5, 6, 8, 10, 11, 12, 13, 14, 15, 16, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 59, 60, 61, 62, 63, 64, 65, 66:
		goto a
	case 7, 9, 17, 32, 33, 34, 58, 67:
		goto e
	default:
		goto L
	}
B:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	y = aC + w
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = y
	if 32769 <= y {
		goto S
	}
	g = 1
	goto d
C:
	b = 0
	goto c
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	z = Fn27176(m, l0, Z+aF, aG-Z)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if 0 <= z {
		goto U
	}
	A = *(*int32)(unsafe.Add(a, _consts[57]))
	if A == 27 {
		goto o
	}
	switch A - 6 {
	case 0:
		goto M
	case 1, 2, 3, 4, 5, 6, 8, 10, 11, 12, 13, 14, 15, 16, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 59, 60, 61, 62, 63, 64, 65, 66:
		goto a
	case 7, 9, 17, 32, 33, 34, 58, 67:
		goto e
	default:
		goto N
	}
U:
	if z == 0 {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = aI + z
	g = 1
	goto d
P:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	ab = aM + h
	ac = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	if uint32(ab) <= uint32(B) {
		C = ac
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	n = ab - l
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if l < ad {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+644)) = 0
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 0
X:
	if uint32(n) <= uint32(B) {
		C = ac
		goto i
	}
	ah = B
Y:
	e = ah << 1
	if 0 < e {
		goto Z
	}
aa:
	if uint32(e) < uint32(n) {
		goto j
	}
	if e <= 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	ai = Fn27980(m, aP, e)
	a = m.M
	if ai == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = ai
	D = 0
p:
	if D != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	p = Fn27176(m, l0, aS+aT, h)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if p < 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = aV + p
	if h == p {
		b = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	Fn27161(m, l0, 8609253, i)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto a
i:
	D = C
	goto p
V:
	if l <= 0 {
		goto X
	}
	ae = ad - l
	if ae != 0 {
		goto ab
	}
ac:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = aN - ag
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = aO - ag
	goto W
ab:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	base.MemoryCopy(m, af, l+af, ae)
	goto ac
Z:
	if uint32(e) < uint32(n) {
		ah = e
		goto Y
	}
	goto aa
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	aj = aQ
ad:
	f = aj - -8192
	if 0 < f {
		goto ae
	}
af:
	if uint32(f) < uint32(n) {
		goto k
	}
	if f <= 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	ak = Fn27980(m, aR, f)
	a = m.M
	if ak == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = ak
	D = 0
	goto p
ae:
	if uint32(f) < uint32(n) {
		aj = f
		goto ad
	}
	goto af
k:
	Fn27193(m, l0+724, 9314277)
	a = m.M
	C = -1
	goto i
Q:
	al = -1
	goto R
}
func Fn27355(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var eS, b, cY, cZ, bA, bB, bC, eT, eU, eV, eW, c0, cq, cr, eX, c1 int32
	var e, bD, c2, aW, aX, aY, aZ, a0, a1, a2, f, c, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, cs, ct, cu, cv, cw, cx, cy, dc, dd, de, df int32
	var dg, dh, di, dj, cz, bE, dk, a3, a4, a5, a6, a7, a8, a9, g, d int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, cA, cB, cC, cD, cE, cF, cG int32
	var du, dv, dw, dx, dy, dz, dA, dB, cH, bF, bG, bH, eY, eZ, e0, e1 int32
	var dC, cI, cJ, e2, dD, e3, ba, aT, e4, bI, e5, e6, e7, dE, bJ, bK int32
	var bL, e8, e9, fa, fb, dF, cK, cL, fc, dG int32
	var cM, dH, dI, fd, bb, dJ, bc, dK, dL, dM, dN, cN, dO, dP, dQ, aH int64
	var dR, dS, dT, dU, dV, dW, dX, fe, ff, fg, fh, fi, fj, fk, fl, fm int64
	var fn, fo, aI, h, i, j, bM, cO, dY, fp, af, ag, k, l, n, cP int64
	var bd, G, fq, fr, dZ, ah, H, fs, ft, d0, ai, I, fu, fv, d1, aj int64
	var J, fw, fx, d2, K, ak, fy, fz, d3, L, al, fA, fB, d4, N, am int64
	var fC, fD, d5, O, an, fE, fF, d6, P, ao, fG, fH, d7, Q, ap, fI int64
	var fJ, d8, R, aq, fK, fL, d9, S, ar, fM, fN, ea, as, aJ, fO, fP int64
	var eb, aP, aU, fQ, fR, ec, be, bf, fS, fT, ed, ee, fU, ef, bN, o int64
	var p, q, bO, r, s, t, aK, bP, aQ, bQ, bg, bR, bS, bh, bT, bU int64
	var bi, bV, bW, bj, bX, bY, bk, bZ, b0, bl, bm, b1, cQ, bn, fV, b2 int64
	var fW, b3, fX, b4, fY, b5, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, gc, gd, ge, cR, eg, aL, eh, ei, ej, ek, el, em, en int64
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, aM, u, v, w, b6 int64
	var cS, eo, gr, at, au, x, y, z, cT, bo, T, gs, gt, ep, av, U int64
	var gu, gv, eq, aw, V, gw, gx, er, ax, W, gy, gz, es, X, ay, gA int64
	var gB, et, Y, az, gC, gD, eu, Z, aA, gE, gF, ev, aa, aB, gG, gH int64
	var ew, ab, aC, gI, gJ, ex, ac, aD, gK, gL, ey, ad, aE, gM, gN, ez int64
	var ae, aF, gO, gP, eA, aG, aN, gQ, gR, eB, aR, aV, gS, gT, eC, bp int64
	var bq, gU, gV, eD, eE, gW, eF, b7, A, B, C, b8, D, E, F, aO int64
	var b9, aS, ca, br, cb, cc, bs, cd, ce, bt, cf, cg, bu, ch, ci, bv int64
	var cj, ck, bw, bx, cl, cU, by, gX, cm, gY, cn, gZ, co, g0, cp, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, cV int64
	var bz, eG, eH, eI, cW, eJ, eK, eL, eM, eN, eO, cX, eP, eQ, eR int64
	eS = m.G0
	b = eS - 704
	m.G0 = b
	if l2 == 0 {
		goto a
	}
	cY = l0 + 72
	cM = *(*int64)(unsafe.Add(a, uint32(cY)))
	dH = 3
	dI = cM + l2<<(uint(dH)%64)
	*(*int64)(unsafe.Add(a, uint32(cY))) = dI
	cZ = l0 - -64
	fd = *(*int64)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(cZ))) = fd + base.I64_extend_i32_u(base.B2i32(uint64(dI) < uint64(cM))) + int64(uint64(l2)>>61)
	bb = int64(uint64(cM) >> (uint(dH) % 64))
	dJ = bb & 127
	bc = 128 - dJ
	if uint64(bc) <= uint64(l2) {
		goto c
	}
	eM = l2 & 3
	eN = 0
	if 4 <= uint64(l2) {
		goto d
	}
	eP = eN
e:
	dF = base.I32_wrap_i64(eP)
	cK = base.I32_wrap_i64(bb)&127 + dF + l0 + 80
	cL = l1 + dF
	eQ = eM
f:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(fc)
	dG = 1
	eR = eQ - 1
	if eR != 0 {
		cK = cK + dG
		cL = cL + dG
		eQ = eR
		goto f
	}
a:
	m.G0 = b + 704
	return
c:
	dK = 3
	dL = bc & dK
	dM = 0
	if uint64(dK) <= uint64(dJ^127) {
		goto g
	}
	dO = dM
h:
	c0 = base.I32_wrap_i64(dO)
	cq = base.I32_wrap_i64(bb)&127 + c0 + l0 + 80
	cr = l1 + c0
	dP = dL
i:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(eX)
	c1 = 1
	dQ = dP - 1
	if dQ != 0 {
		cq = cq + c1
		cr = cr + c1
		dP = dQ
		goto i
	}
j:
	e = b + 640
	bD = 0
k:
	aH = *(*int64)(unsafe.Add(a, uint32(l0+80+bD)))
	dR = 56
	dS = 65280
	dT = 40
	dU = 16711680
	dV = 24
	dW = 4278190080
	dX = 8
	*(*int64)(unsafe.Add(a, uint32(b+bD))) = aH<<(uint(dR)%64) | aH&dS<<(uint(dT)%64) | (aH&dU<<(uint(dV)%64) | aH&dW<<(uint(dX)%64)) | (int64(uint64(aH)>>(uint(dX)%64))&dW | int64(uint64(aH)>>(uint(dV)%64))&dU | (int64(uint64(aH)>>(uint(dT)%64))&dS | int64(uint64(aH)>>(uint(dR)%64))))
	c2 = bD + 8
	if c2 != 128 {
		bD = c2
		goto k
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e))) = fl
	aW = b + 680
	aX = b + 688
	aY = b + 672
	aZ = b + 696
	a0 = b + 664
	a1 = b + 648
	a2 = b + 656
	f = -512
l:
	fm = *(*int64)(unsafe.Add(a, uint32(aZ)))
	fn = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	c = b + f
	c3 = c + 512
	fo = *(*int64)(unsafe.Add(a, uint32(c3)))
	aI = *(*int64)(unsafe.Add(a, uint32(aY)))
	h = 50
	i = 46
	j = 23
	bM = *(*int64)(unsafe.Add(a, uint32(aW)))
	cO = *(*int64)(unsafe.Add(a, uint32(aX)))
	dY = fm + (fn + (fo + (base.I64_rotl(aI, h) ^ base.I64_rotl(aI, i) ^ base.I64_rotl(aI, j))) + (aI&(bM^cO) ^ cO))
	fp = *(*int64)(unsafe.Add(a, uint32(a0)))
	af = dY + fp
	*(*int64)(unsafe.Add(a, uint32(a0))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(e)))
	k = 36
	l = 30
	n = 25
	cP = *(*int64)(unsafe.Add(a, uint32(a2)))
	bd = *(*int64)(unsafe.Add(a, uint32(a1)))
	G = base.I64_rotl(ag, k) ^ base.I64_rotl(ag, l) ^ base.I64_rotl(ag, n) + dY + ((cP|bd)&ag | cP&bd)
	*(*int64)(unsafe.Add(a, uint32(aZ))) = G
	fq = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	c4 = c + 520
	fr = *(*int64)(unsafe.Add(a, uint32(c4)))
	dZ = fq + (fr + (cO + (bM ^ af&(bM^aI)) + (base.I64_rotl(af, h) ^ base.I64_rotl(af, i) ^ base.I64_rotl(af, j))))
	ah = cP + dZ
	*(*int64)(unsafe.Add(a, uint32(a2))) = ah
	H = G&(ag|bd) | ag&bd + dZ + (base.I64_rotl(G, k) ^ base.I64_rotl(G, l) ^ base.I64_rotl(G, n))
	*(*int64)(unsafe.Add(a, uint32(aX))) = H
	fs = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	c5 = c + 528
	ft = *(*int64)(unsafe.Add(a, uint32(c5)))
	d0 = fs + (bM + ft) + (aI ^ ah&(af^aI)) + (base.I64_rotl(ah, h) ^ base.I64_rotl(ah, i) ^ base.I64_rotl(ah, j))
	ai = bd + d0
	*(*int64)(unsafe.Add(a, uint32(a1))) = ai
	I = H&(ag|G) | ag&G + (base.I64_rotl(H, k) ^ base.I64_rotl(H, l) ^ base.I64_rotl(H, n)) + d0
	*(*int64)(unsafe.Add(a, uint32(aW))) = I
	fu = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	c6 = c + 536
	fv = *(*int64)(unsafe.Add(a, uint32(c6)))
	d1 = fu + (aI + fv) + (ai&(af^ah) ^ af) + (base.I64_rotl(ai, h) ^ base.I64_rotl(ai, i) ^ base.I64_rotl(ai, j))
	aj = ag + d1
	*(*int64)(unsafe.Add(a, uint32(e))) = aj
	J = I&(G|H) | G&H + (base.I64_rotl(I, k) ^ base.I64_rotl(I, l) ^ base.I64_rotl(I, n)) + d1
	*(*int64)(unsafe.Add(a, uint32(aY))) = J
	fw = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	c7 = c + 544
	fx = *(*int64)(unsafe.Add(a, uint32(c7)))
	d2 = fw + (fx + af) + (aj&(ah^ai) ^ ah) + (base.I64_rotl(aj, h) ^ base.I64_rotl(aj, i) ^ base.I64_rotl(aj, j))
	K = d2 + (J&(I|H) | I&H + (base.I64_rotl(J, k) ^ base.I64_rotl(J, l) ^ base.I64_rotl(J, n)))
	*(*int64)(unsafe.Add(a, uint32(a0))) = K
	ak = G + d2
	*(*int64)(unsafe.Add(a, uint32(aZ))) = ak
	fy = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	c8 = c + 552
	fz = *(*int64)(unsafe.Add(a, uint32(c8)))
	d3 = fy + (fz + ah) + (ak&(ai^aj) ^ ai) + (base.I64_rotl(ak, h) ^ base.I64_rotl(ak, i) ^ base.I64_rotl(ak, j))
	L = d3 + (K&(J|I) | J&I + (base.I64_rotl(K, k) ^ base.I64_rotl(K, l) ^ base.I64_rotl(K, n)))
	*(*int64)(unsafe.Add(a, uint32(a2))) = L
	al = d3 + H
	*(*int64)(unsafe.Add(a, uint32(aX))) = al
	fA = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	c9 = c + 560
	fB = *(*int64)(unsafe.Add(a, uint32(c9)))
	d4 = fA + (fB + ai) + (al&(aj^ak) ^ aj) + (base.I64_rotl(al, h) ^ base.I64_rotl(al, i) ^ base.I64_rotl(al, j))
	N = d4 + (L&(J|K) | J&K + (base.I64_rotl(L, k) ^ base.I64_rotl(L, l) ^ base.I64_rotl(L, n)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = N
	am = I + d4
	*(*int64)(unsafe.Add(a, uint32(aW))) = am
	fC = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	da = c + 568
	fD = *(*int64)(unsafe.Add(a, uint32(da)))
	d5 = fC + (fD + aj) + (am&(al^ak) ^ ak) + (base.I64_rotl(am, h) ^ base.I64_rotl(am, i) ^ base.I64_rotl(am, j))
	O = d5 + (N&(L|K) | L&K + (base.I64_rotl(N, k) ^ base.I64_rotl(N, l) ^ base.I64_rotl(N, n)))
	*(*int64)(unsafe.Add(a, uint32(e))) = O
	an = J + d5
	*(*int64)(unsafe.Add(a, uint32(aY))) = an
	fE = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	db = c + 576
	fF = *(*int64)(unsafe.Add(a, uint32(db)))
	d6 = fE + (fF + ak) + (an&(al^am) ^ al) + (base.I64_rotl(an, h) ^ base.I64_rotl(an, i) ^ base.I64_rotl(an, j))
	P = d6 + (O&(L|N) | L&N + (base.I64_rotl(O, k) ^ base.I64_rotl(O, l) ^ base.I64_rotl(O, n)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = P
	ao = K + d6
	*(*int64)(unsafe.Add(a, uint32(a0))) = ao
	fG = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	cs = c + 584
	fH = *(*int64)(unsafe.Add(a, uint32(cs)))
	d7 = fG + (fH + al) + (ao&(am^an) ^ am) + (base.I64_rotl(ao, h) ^ base.I64_rotl(ao, i) ^ base.I64_rotl(ao, j))
	Q = d7 + (P&(O|N) | O&N + (base.I64_rotl(P, k) ^ base.I64_rotl(P, l) ^ base.I64_rotl(P, n)))
	*(*int64)(unsafe.Add(a, uint32(aX))) = Q
	ap = L + d7
	*(*int64)(unsafe.Add(a, uint32(a2))) = ap
	fI = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	ct = c + 592
	fJ = *(*int64)(unsafe.Add(a, uint32(ct)))
	d8 = fI + (am + fJ) + (ap&(an^ao) ^ an) + (base.I64_rotl(ap, h) ^ base.I64_rotl(ap, i) ^ base.I64_rotl(ap, j))
	R = d8 + (Q&(P|O) | P&O + (base.I64_rotl(Q, k) ^ base.I64_rotl(Q, l) ^ base.I64_rotl(Q, n)))
	*(*int64)(unsafe.Add(a, uint32(aW))) = R
	aq = d8 + N
	*(*int64)(unsafe.Add(a, uint32(a1))) = aq
	fK = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	cu = c + 600
	fL = *(*int64)(unsafe.Add(a, uint32(cu)))
	d9 = fK + fL + an + (aq&(ap^ao) ^ ao) + (base.I64_rotl(aq, h) ^ base.I64_rotl(aq, i) ^ base.I64_rotl(aq, j))
	S = d9 + (R&(P|Q) | P&Q + (base.I64_rotl(R, k) ^ base.I64_rotl(R, l) ^ base.I64_rotl(R, n)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = S
	ar = O + d9
	*(*int64)(unsafe.Add(a, uint32(e))) = ar
	fM = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	cv = c + 608
	fN = *(*int64)(unsafe.Add(a, uint32(cv)))
	ea = fM + fN + ao + (ar&(ap^aq) ^ ap) + (base.I64_rotl(ar, h) ^ base.I64_rotl(ar, i) ^ base.I64_rotl(ar, j))
	as = ea + (S&(R|Q) | R&Q + (base.I64_rotl(S, k) ^ base.I64_rotl(S, l) ^ base.I64_rotl(S, n)))
	*(*int64)(unsafe.Add(a, uint32(a0))) = as
	aJ = P + ea
	*(*int64)(unsafe.Add(a, uint32(aZ))) = aJ
	fO = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	cw = c + 616
	fP = *(*int64)(unsafe.Add(a, uint32(cw)))
	eb = fO + fP + ap + (aJ&(ar^aq) ^ aq) + (base.I64_rotl(aJ, h) ^ base.I64_rotl(aJ, i) ^ base.I64_rotl(aJ, j))
	aP = eb + (as&(R|S) | R&S + (base.I64_rotl(as, k) ^ base.I64_rotl(as, l) ^ base.I64_rotl(as, n)))
	*(*int64)(unsafe.Add(a, uint32(a2))) = aP
	aU = Q + eb
	*(*int64)(unsafe.Add(a, uint32(aX))) = aU
	fQ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	cx = c + 624
	fR = *(*int64)(unsafe.Add(a, uint32(cx)))
	ec = fQ + fR + aq + (aU&(aJ^ar) ^ ar) + (base.I64_rotl(aU, h) ^ base.I64_rotl(aU, i) ^ base.I64_rotl(aU, j))
	be = ec + (aP&(S|as) | S&as + (base.I64_rotl(aP, k) ^ base.I64_rotl(aP, l) ^ base.I64_rotl(aP, n)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = be
	bf = R + ec
	*(*int64)(unsafe.Add(a, uint32(aW))) = bf
	fS = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	cy = c + 632
	fT = *(*int64)(unsafe.Add(a, uint32(cy)))
	ed = fS + fT + ar + (bf&(aJ^aU) ^ aJ) + (base.I64_rotl(bf, h) ^ base.I64_rotl(bf, i) ^ base.I64_rotl(bf, j))
	ee = ed + (be&(aP|as) | aP&as + (base.I64_rotl(be, k) ^ base.I64_rotl(be, l) ^ base.I64_rotl(be, n)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ee
	*(*int64)(unsafe.Add(a, uint32(aY))) = ed + S
	if f != 0 {
		goto m
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f0 + ee
	dc = l0 + 8
	f1 = *(*int64)(unsafe.Add(a, uint32(dc)))
	f2 = *(*int64)(unsafe.Add(a, uint32(b+648)))
	*(*int64)(unsafe.Add(a, uint32(dc))) = f1 + f2
	dd = l0 + 16
	f3 = *(*int64)(unsafe.Add(a, uint32(dd)))
	f4 = *(*int64)(unsafe.Add(a, uint32(b+656)))
	*(*int64)(unsafe.Add(a, uint32(dd))) = f3 + f4
	de = l0 + 24
	f5 = *(*int64)(unsafe.Add(a, uint32(de)))
	f6 = *(*int64)(unsafe.Add(a, uint32(b+664)))
	*(*int64)(unsafe.Add(a, uint32(de))) = f5 + f6
	df = l0 + 32
	f7 = *(*int64)(unsafe.Add(a, uint32(df)))
	f8 = *(*int64)(unsafe.Add(a, uint32(b+672)))
	*(*int64)(unsafe.Add(a, uint32(df))) = f7 + f8
	dg = l0 + 40
	f9 = *(*int64)(unsafe.Add(a, uint32(dg)))
	ga = *(*int64)(unsafe.Add(a, uint32(b+680)))
	*(*int64)(unsafe.Add(a, uint32(dg))) = f9 + ga
	dh = l0 + 48
	gb = *(*int64)(unsafe.Add(a, uint32(dh)))
	gc = *(*int64)(unsafe.Add(a, uint32(b+688)))
	*(*int64)(unsafe.Add(a, uint32(dh))) = gb + gc
	di = l0 + 56
	gd = *(*int64)(unsafe.Add(a, uint32(di)))
	ge = *(*int64)(unsafe.Add(a, uint32(b+696)))
	*(*int64)(unsafe.Add(a, uint32(di))) = gd + ge
	dj = l1 + base.I32_wrap_i64(bc)
	cR = l2 - bc
	if 128 <= uint64(cR) {
		goto n
	}
	cH = dj
	bz = cR
o:
	if bz == 0 {
		goto b
	}
	eG = bz & 3
	eH = 0
	if 4 <= uint64(bz) {
		goto p
	}
	eJ = eH
q:
	dC = base.I32_wrap_i64(eJ)
	cI = l0 + dC + 80
	cJ = cH + dC
	eK = eG
r:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(e2)
	dD = 1
	eL = eK - 1
	if eL != 0 {
		cI = cI + dD
		cJ = cJ + dD
		eK = eL
		goto r
	}
b:
	e3 = m.G0
	ba = e3 - 16
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = b
	aT = 0
s:
	e4 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(e4+aT))) = uint8(bI)
	e5 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*uint8)(unsafe.Add(a, uint32(e5+aT+1))) = uint8(bI)
	e6 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*uint8)(unsafe.Add(a, uint32(e6+aT+2))) = uint8(bI)
	e7 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*uint8)(unsafe.Add(a, uint32(e7+aT+3))) = uint8(bI)
	dE = aT + 4
	if 704 != dE {
		aT = dE
		goto s
	}
	goto a
g:
	bA = 0
	dN = dM
t:
	bB = bA + (l0 + base.I32_wrap_i64(bb)&127)
	bC = l1 + bA
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	*(*uint8)(unsafe.Add(a, uint32(bB+80))) = uint8(eT)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bC+1))))
	*(*uint8)(unsafe.Add(a, uint32(bB+81))) = uint8(eU)
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bC+2))))
	*(*uint8)(unsafe.Add(a, uint32(bB+82))) = uint8(eV)
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bC+3))))
	*(*uint8)(unsafe.Add(a, uint32(bB+83))) = uint8(eW)
	cN = dN + 4
	if bc&252 != cN {
		bA = bA + 4
		dN = cN
		goto t
	}
	if dL == 0 {
		goto j
	}
	dO = cN
	goto h
m:
	fU = *(*int64)(unsafe.Add(a, uint32(c3)))
	ef = *(*int64)(unsafe.Add(a, uint32(cs)))
	bN = *(*int64)(unsafe.Add(a, uint32(cx)))
	o = 45
	p = 3
	q = 6
	bO = *(*int64)(unsafe.Add(a, uint32(c4)))
	r = 63
	s = 56
	t = 7
	aK = fU + (ef + (base.I64_rotl(bN, o) ^ base.I64_rotl(bN, p) ^ int64(uint64(bN)>>(uint(q)%64)))) + (base.I64_rotl(bO, r) ^ base.I64_rotl(bO, s) ^ int64(uint64(bO)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+640))) = aK
	bP = *(*int64)(unsafe.Add(a, uint32(ct)))
	aQ = *(*int64)(unsafe.Add(a, uint32(cy)))
	bQ = *(*int64)(unsafe.Add(a, uint32(c5)))
	bg = bO + bP + (base.I64_rotl(aQ, o) ^ base.I64_rotl(aQ, p) ^ int64(uint64(aQ)>>(uint(q)%64))) + (base.I64_rotl(bQ, r) ^ base.I64_rotl(bQ, s) ^ int64(uint64(bQ)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+648))) = bg
	bR = *(*int64)(unsafe.Add(a, uint32(cu)))
	bS = *(*int64)(unsafe.Add(a, uint32(c6)))
	bh = bQ + (bR + (base.I64_rotl(aK, o) ^ base.I64_rotl(aK, p) ^ int64(uint64(aK)>>(uint(q)%64)))) + (base.I64_rotl(bS, r) ^ base.I64_rotl(bS, s) ^ int64(uint64(bS)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+656))) = bh
	bT = *(*int64)(unsafe.Add(a, uint32(cv)))
	bU = *(*int64)(unsafe.Add(a, uint32(c7)))
	bi = bS + (bT + (base.I64_rotl(bg, o) ^ base.I64_rotl(bg, p) ^ int64(uint64(bg)>>(uint(q)%64)))) + (base.I64_rotl(bU, r) ^ base.I64_rotl(bU, s) ^ int64(uint64(bU)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+664))) = bi
	bV = *(*int64)(unsafe.Add(a, uint32(cw)))
	bW = *(*int64)(unsafe.Add(a, uint32(c8)))
	bj = bU + (bV + (base.I64_rotl(bh, o) ^ base.I64_rotl(bh, p) ^ int64(uint64(bh)>>(uint(q)%64)))) + (base.I64_rotl(bW, r) ^ base.I64_rotl(bW, s) ^ int64(uint64(bW)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+672))) = bj
	bX = *(*int64)(unsafe.Add(a, uint32(cx)))
	bY = *(*int64)(unsafe.Add(a, uint32(c9)))
	bk = bW + (bX + (base.I64_rotl(bi, o) ^ base.I64_rotl(bi, p) ^ int64(uint64(bi)>>(uint(q)%64)))) + (base.I64_rotl(bY, r) ^ base.I64_rotl(bY, s) ^ int64(uint64(bY)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+680))) = bk
	bZ = *(*int64)(unsafe.Add(a, uint32(da)))
	b0 = *(*int64)(unsafe.Add(a, uint32(db)))
	bl = bZ + aK + (base.I64_rotl(bk, o) ^ base.I64_rotl(bk, p) ^ int64(uint64(bk)>>(uint(q)%64))) + (base.I64_rotl(b0, r) ^ base.I64_rotl(b0, s) ^ int64(uint64(b0)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+696))) = bl
	bm = bY + (aQ + (base.I64_rotl(bj, o) ^ base.I64_rotl(bj, p) ^ int64(uint64(bj)>>(uint(q)%64)))) + (base.I64_rotl(bZ, r) ^ base.I64_rotl(bZ, s) ^ int64(uint64(bZ)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+688))) = bm
	b1 = ef + (base.I64_rotl(bP, r) ^ base.I64_rotl(bP, s) ^ int64(uint64(bP)>>(uint(t)%64))) + bh + (base.I64_rotl(bl, o) ^ base.I64_rotl(bl, p) ^ int64(uint64(bl)>>(uint(q)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+712))) = b1
	cQ = *(*int64)(unsafe.Add(a, uint32(cs)))
	bn = bg + b0 + (base.I64_rotl(bm, o) ^ base.I64_rotl(bm, p) ^ int64(uint64(bm)>>(uint(q)%64))) + (base.I64_rotl(cQ, r) ^ base.I64_rotl(cQ, s) ^ int64(uint64(cQ)>>(uint(t)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+704))) = bn
	fV = *(*int64)(unsafe.Add(a, uint32(cu)))
	b2 = fV + (bj + (base.I64_rotl(bT, r) ^ base.I64_rotl(bT, s) ^ int64(uint64(bT)>>(uint(t)%64)))) + (base.I64_rotl(b1, o) ^ base.I64_rotl(b1, p) ^ int64(uint64(b1)>>(uint(q)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+728))) = b2
	fW = *(*int64)(unsafe.Add(a, uint32(ct)))
	b3 = fW + (bi + (base.I64_rotl(bR, r) ^ base.I64_rotl(bR, s) ^ int64(uint64(bR)>>(uint(t)%64)))) + (base.I64_rotl(bn, o) ^ base.I64_rotl(bn, p) ^ int64(uint64(bn)>>(uint(q)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+720))) = b3
	fX = *(*int64)(unsafe.Add(a, uint32(cv)))
	b4 = fX + (bk + (base.I64_rotl(bV, r) ^ base.I64_rotl(bV, s) ^ int64(uint64(bV)>>(uint(t)%64)))) + (base.I64_rotl(b3, o) ^ base.I64_rotl(b3, p) ^ int64(uint64(b3)>>(uint(q)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+736))) = b4
	fY = *(*int64)(unsafe.Add(a, uint32(cw)))
	b5 = fY + (bm + (base.I64_rotl(bX, r) ^ base.I64_rotl(bX, s) ^ int64(uint64(bX)>>(uint(t)%64)))) + (base.I64_rotl(b2, o) ^ base.I64_rotl(b2, p) ^ int64(uint64(b2)>>(uint(q)%64)))
	*(*int64)(unsafe.Add(a, uint32(c+744))) = b5
	*(*int64)(unsafe.Add(a, uint32(c+752))) = bN + (base.I64_rotl(aQ, r) ^ base.I64_rotl(aQ, s) ^ int64(uint64(aQ)>>(uint(t)%64))) + bl + (base.I64_rotl(b4, o) ^ base.I64_rotl(b4, p) ^ int64(uint64(b4)>>(uint(q)%64)))
	fZ = *(*int64)(unsafe.Add(a, uint32(cy)))
	*(*int64)(unsafe.Add(a, uint32(c+760))) = fZ + (bn + (base.I64_rotl(aK, r) ^ base.I64_rotl(aK, s) ^ int64(uint64(aK)>>(uint(t)%64)))) + (base.I64_rotl(b5, o) ^ base.I64_rotl(b5, p) ^ int64(uint64(b5)>>(uint(q)%64)))
	f = f + 128
	goto l
n:
	cz = dj
	eg = cR
u:
	bE = 0
v:
	aL = *(*int64)(unsafe.Add(a, uint32(cz+bE)))
	eh = 56
	ei = 65280
	ej = 40
	ek = 16711680
	el = 24
	em = 4278190080
	en = 8
	*(*int64)(unsafe.Add(a, uint32(b+bE))) = aL<<(uint(eh)%64) | aL&ei<<(uint(ej)%64) | (aL&ek<<(uint(el)%64) | aL&em<<(uint(en)%64)) | (int64(uint64(aL)>>(uint(en)%64))&em | int64(uint64(aL)>>(uint(el)%64))&ek | (int64(uint64(aL)>>(uint(ej)%64))&ei | int64(uint64(aL)>>(uint(eh)%64))))
	dk = bE + 8
	if dk != 128 {
		bE = dk
		goto v
	}
	gf = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gm
	a3 = b + 680
	a4 = b + 688
	a5 = b + 672
	a6 = b + 696
	a7 = b + 664
	a8 = b + 648
	a9 = b + 656
	g = -512
w:
	gn = *(*int64)(unsafe.Add(a, uint32(a6)))
	gp = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	d = b + g
	dl = d + 512
	gq = *(*int64)(unsafe.Add(a, uint32(dl)))
	aM = *(*int64)(unsafe.Add(a, uint32(a5)))
	u = 50
	v = 46
	w = 23
	b6 = *(*int64)(unsafe.Add(a, uint32(a3)))
	cS = *(*int64)(unsafe.Add(a, uint32(a4)))
	eo = gn + (gp + (gq + (base.I64_rotl(aM, u) ^ base.I64_rotl(aM, v) ^ base.I64_rotl(aM, w))) + (aM&(b6^cS) ^ cS))
	gr = *(*int64)(unsafe.Add(a, uint32(a7)))
	at = eo + gr
	*(*int64)(unsafe.Add(a, uint32(a7))) = at
	au = *(*int64)(unsafe.Add(a, uint32(e)))
	x = 36
	y = 30
	z = 25
	cT = *(*int64)(unsafe.Add(a, uint32(a9)))
	bo = *(*int64)(unsafe.Add(a, uint32(a8)))
	T = base.I64_rotl(au, x) ^ base.I64_rotl(au, y) ^ base.I64_rotl(au, z) + eo + ((cT|bo)&au | cT&bo)
	*(*int64)(unsafe.Add(a, uint32(a6))) = T
	gs = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	dm = d + 520
	gt = *(*int64)(unsafe.Add(a, uint32(dm)))
	ep = gs + (gt + (cS + (b6 ^ at&(b6^aM)) + (base.I64_rotl(at, u) ^ base.I64_rotl(at, v) ^ base.I64_rotl(at, w))))
	av = cT + ep
	*(*int64)(unsafe.Add(a, uint32(a9))) = av
	U = T&(au|bo) | au&bo + ep + (base.I64_rotl(T, x) ^ base.I64_rotl(T, y) ^ base.I64_rotl(T, z))
	*(*int64)(unsafe.Add(a, uint32(a4))) = U
	gu = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	dn = d + 528
	gv = *(*int64)(unsafe.Add(a, uint32(dn)))
	eq = gu + (b6 + gv) + (aM ^ av&(at^aM)) + (base.I64_rotl(av, u) ^ base.I64_rotl(av, v) ^ base.I64_rotl(av, w))
	aw = bo + eq
	*(*int64)(unsafe.Add(a, uint32(a8))) = aw
	V = U&(au|T) | au&T + (base.I64_rotl(U, x) ^ base.I64_rotl(U, y) ^ base.I64_rotl(U, z)) + eq
	*(*int64)(unsafe.Add(a, uint32(a3))) = V
	gw = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	do = d + 536
	gx = *(*int64)(unsafe.Add(a, uint32(do)))
	er = gw + (aM + gx) + (aw&(at^av) ^ at) + (base.I64_rotl(aw, u) ^ base.I64_rotl(aw, v) ^ base.I64_rotl(aw, w))
	ax = au + er
	*(*int64)(unsafe.Add(a, uint32(e))) = ax
	W = V&(T|U) | T&U + (base.I64_rotl(V, x) ^ base.I64_rotl(V, y) ^ base.I64_rotl(V, z)) + er
	*(*int64)(unsafe.Add(a, uint32(a5))) = W
	gy = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	dp = d + 544
	gz = *(*int64)(unsafe.Add(a, uint32(dp)))
	es = gy + (gz + at) + (ax&(av^aw) ^ av) + (base.I64_rotl(ax, u) ^ base.I64_rotl(ax, v) ^ base.I64_rotl(ax, w))
	X = es + (W&(V|U) | V&U + (base.I64_rotl(W, x) ^ base.I64_rotl(W, y) ^ base.I64_rotl(W, z)))
	*(*int64)(unsafe.Add(a, uint32(a7))) = X
	ay = T + es
	*(*int64)(unsafe.Add(a, uint32(a6))) = ay
	gA = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	dq = d + 552
	gB = *(*int64)(unsafe.Add(a, uint32(dq)))
	et = gA + (gB + av) + (ay&(aw^ax) ^ aw) + (base.I64_rotl(ay, u) ^ base.I64_rotl(ay, v) ^ base.I64_rotl(ay, w))
	Y = et + (X&(W|V) | W&V + (base.I64_rotl(X, x) ^ base.I64_rotl(X, y) ^ base.I64_rotl(X, z)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = Y
	az = et + U
	*(*int64)(unsafe.Add(a, uint32(a4))) = az
	gC = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	dr = d + 560
	gD = *(*int64)(unsafe.Add(a, uint32(dr)))
	eu = gC + (gD + aw) + (az&(ax^ay) ^ ax) + (base.I64_rotl(az, u) ^ base.I64_rotl(az, v) ^ base.I64_rotl(az, w))
	Z = eu + (Y&(W|X) | W&X + (base.I64_rotl(Y, x) ^ base.I64_rotl(Y, y) ^ base.I64_rotl(Y, z)))
	*(*int64)(unsafe.Add(a, uint32(a8))) = Z
	aA = V + eu
	*(*int64)(unsafe.Add(a, uint32(a3))) = aA
	gE = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	ds = d + 568
	gF = *(*int64)(unsafe.Add(a, uint32(ds)))
	ev = gE + (gF + ax) + (aA&(az^ay) ^ ay) + (base.I64_rotl(aA, u) ^ base.I64_rotl(aA, v) ^ base.I64_rotl(aA, w))
	aa = ev + (Z&(Y|X) | Y&X + (base.I64_rotl(Z, x) ^ base.I64_rotl(Z, y) ^ base.I64_rotl(Z, z)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aa
	aB = W + ev
	*(*int64)(unsafe.Add(a, uint32(a5))) = aB
	gG = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	dt = d + 576
	gH = *(*int64)(unsafe.Add(a, uint32(dt)))
	ew = gG + (gH + ay) + (aB&(az^aA) ^ az) + (base.I64_rotl(aB, u) ^ base.I64_rotl(aB, v) ^ base.I64_rotl(aB, w))
	ab = ew + (aa&(Y|Z) | Y&Z + (base.I64_rotl(aa, x) ^ base.I64_rotl(aa, y) ^ base.I64_rotl(aa, z)))
	*(*int64)(unsafe.Add(a, uint32(a6))) = ab
	aC = X + ew
	*(*int64)(unsafe.Add(a, uint32(a7))) = aC
	gI = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	cA = d + 584
	gJ = *(*int64)(unsafe.Add(a, uint32(cA)))
	ex = gI + (gJ + az) + (aC&(aA^aB) ^ aA) + (base.I64_rotl(aC, u) ^ base.I64_rotl(aC, v) ^ base.I64_rotl(aC, w))
	ac = ex + (ab&(aa|Z) | aa&Z + (base.I64_rotl(ab, x) ^ base.I64_rotl(ab, y) ^ base.I64_rotl(ab, z)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = ac
	aD = Y + ex
	*(*int64)(unsafe.Add(a, uint32(a9))) = aD
	gK = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	cB = d + 592
	gL = *(*int64)(unsafe.Add(a, uint32(cB)))
	ey = gK + (aA + gL) + (aD&(aB^aC) ^ aB) + (base.I64_rotl(aD, u) ^ base.I64_rotl(aD, v) ^ base.I64_rotl(aD, w))
	ad = ey + (ac&(ab|aa) | ab&aa + (base.I64_rotl(ac, x) ^ base.I64_rotl(ac, y) ^ base.I64_rotl(ac, z)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = ad
	aE = ey + Z
	*(*int64)(unsafe.Add(a, uint32(a8))) = aE
	gM = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	cC = d + 600
	gN = *(*int64)(unsafe.Add(a, uint32(cC)))
	ez = gM + gN + aB + (aE&(aD^aC) ^ aC) + (base.I64_rotl(aE, u) ^ base.I64_rotl(aE, v) ^ base.I64_rotl(aE, w))
	ae = ez + (ad&(ab|ac) | ab&ac + (base.I64_rotl(ad, x) ^ base.I64_rotl(ad, y) ^ base.I64_rotl(ad, z)))
	*(*int64)(unsafe.Add(a, uint32(a5))) = ae
	aF = aa + ez
	*(*int64)(unsafe.Add(a, uint32(e))) = aF
	gO = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	cD = d + 608
	gP = *(*int64)(unsafe.Add(a, uint32(cD)))
	eA = gO + gP + aC + (aF&(aD^aE) ^ aD) + (base.I64_rotl(aF, u) ^ base.I64_rotl(aF, v) ^ base.I64_rotl(aF, w))
	aG = eA + (ae&(ad|ac) | ad&ac + (base.I64_rotl(ae, x) ^ base.I64_rotl(ae, y) ^ base.I64_rotl(ae, z)))
	*(*int64)(unsafe.Add(a, uint32(a7))) = aG
	aN = ab + eA
	*(*int64)(unsafe.Add(a, uint32(a6))) = aN
	gQ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	cE = d + 616
	gR = *(*int64)(unsafe.Add(a, uint32(cE)))
	eB = gQ + gR + aD + (aN&(aF^aE) ^ aE) + (base.I64_rotl(aN, u) ^ base.I64_rotl(aN, v) ^ base.I64_rotl(aN, w))
	aR = eB + (aG&(ad|ae) | ad&ae + (base.I64_rotl(aG, x) ^ base.I64_rotl(aG, y) ^ base.I64_rotl(aG, z)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = aR
	aV = ac + eB
	*(*int64)(unsafe.Add(a, uint32(a4))) = aV
	gS = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	cF = d + 624
	gT = *(*int64)(unsafe.Add(a, uint32(cF)))
	eC = gS + gT + aE + (aV&(aN^aF) ^ aF) + (base.I64_rotl(aV, u) ^ base.I64_rotl(aV, v) ^ base.I64_rotl(aV, w))
	bp = eC + (aR&(ae|aG) | ae&aG + (base.I64_rotl(aR, x) ^ base.I64_rotl(aR, y) ^ base.I64_rotl(aR, z)))
	*(*int64)(unsafe.Add(a, uint32(a8))) = bp
	bq = ad + eC
	*(*int64)(unsafe.Add(a, uint32(a3))) = bq
	gU = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	cG = d + 632
	gV = *(*int64)(unsafe.Add(a, uint32(cG)))
	eD = gU + gV + aF + (bq&(aN^aV) ^ aN) + (base.I64_rotl(bq, u) ^ base.I64_rotl(bq, v) ^ base.I64_rotl(bq, w))
	eE = eD + (bp&(aR|aG) | aR&aG + (base.I64_rotl(bp, x) ^ base.I64_rotl(bp, y) ^ base.I64_rotl(bp, z)))
	*(*int64)(unsafe.Add(a, uint32(e))) = eE
	*(*int64)(unsafe.Add(a, uint32(a5))) = eD + ae
	if g != 0 {
		goto x
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g2 + eE
	du = l0 + 8
	g3 = *(*int64)(unsafe.Add(a, uint32(du)))
	g4 = *(*int64)(unsafe.Add(a, uint32(b+648)))
	*(*int64)(unsafe.Add(a, uint32(du))) = g3 + g4
	dv = l0 + 16
	g5 = *(*int64)(unsafe.Add(a, uint32(dv)))
	g6 = *(*int64)(unsafe.Add(a, uint32(b+656)))
	*(*int64)(unsafe.Add(a, uint32(dv))) = g5 + g6
	dw = l0 + 24
	g7 = *(*int64)(unsafe.Add(a, uint32(dw)))
	g8 = *(*int64)(unsafe.Add(a, uint32(b+664)))
	*(*int64)(unsafe.Add(a, uint32(dw))) = g7 + g8
	dx = l0 + 32
	g9 = *(*int64)(unsafe.Add(a, uint32(dx)))
	ha = *(*int64)(unsafe.Add(a, uint32(b+672)))
	*(*int64)(unsafe.Add(a, uint32(dx))) = g9 + ha
	dy = l0 + 40
	hb = *(*int64)(unsafe.Add(a, uint32(dy)))
	hc = *(*int64)(unsafe.Add(a, uint32(b+680)))
	*(*int64)(unsafe.Add(a, uint32(dy))) = hb + hc
	dz = l0 + 48
	hd = *(*int64)(unsafe.Add(a, uint32(dz)))
	he = *(*int64)(unsafe.Add(a, uint32(b+688)))
	*(*int64)(unsafe.Add(a, uint32(dz))) = hd + he
	dA = l0 + 56
	hf = *(*int64)(unsafe.Add(a, uint32(dA)))
	hg = *(*int64)(unsafe.Add(a, uint32(b+696)))
	*(*int64)(unsafe.Add(a, uint32(dA))) = hf + hg
	dB = cz + 128
	cV = eg - 128
	if 127 < uint64(cV) {
		cz = dB
		eg = cV
		goto u
	}
	cH = dB
	bz = cV
	goto o
x:
	gW = *(*int64)(unsafe.Add(a, uint32(dl)))
	eF = *(*int64)(unsafe.Add(a, uint32(cA)))
	b7 = *(*int64)(unsafe.Add(a, uint32(cF)))
	A = 45
	B = 3
	C = 6
	b8 = *(*int64)(unsafe.Add(a, uint32(dm)))
	D = 63
	E = 56
	F = 7
	aO = gW + (eF + (base.I64_rotl(b7, A) ^ base.I64_rotl(b7, B) ^ int64(uint64(b7)>>(uint(C)%64)))) + (base.I64_rotl(b8, D) ^ base.I64_rotl(b8, E) ^ int64(uint64(b8)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+640))) = aO
	b9 = *(*int64)(unsafe.Add(a, uint32(cB)))
	aS = *(*int64)(unsafe.Add(a, uint32(cG)))
	ca = *(*int64)(unsafe.Add(a, uint32(dn)))
	br = b8 + b9 + (base.I64_rotl(aS, A) ^ base.I64_rotl(aS, B) ^ int64(uint64(aS)>>(uint(C)%64))) + (base.I64_rotl(ca, D) ^ base.I64_rotl(ca, E) ^ int64(uint64(ca)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+648))) = br
	cb = *(*int64)(unsafe.Add(a, uint32(cC)))
	cc = *(*int64)(unsafe.Add(a, uint32(do)))
	bs = ca + (cb + (base.I64_rotl(aO, A) ^ base.I64_rotl(aO, B) ^ int64(uint64(aO)>>(uint(C)%64)))) + (base.I64_rotl(cc, D) ^ base.I64_rotl(cc, E) ^ int64(uint64(cc)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+656))) = bs
	cd = *(*int64)(unsafe.Add(a, uint32(cD)))
	ce = *(*int64)(unsafe.Add(a, uint32(dp)))
	bt = cc + (cd + (base.I64_rotl(br, A) ^ base.I64_rotl(br, B) ^ int64(uint64(br)>>(uint(C)%64)))) + (base.I64_rotl(ce, D) ^ base.I64_rotl(ce, E) ^ int64(uint64(ce)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+664))) = bt
	cf = *(*int64)(unsafe.Add(a, uint32(cE)))
	cg = *(*int64)(unsafe.Add(a, uint32(dq)))
	bu = ce + (cf + (base.I64_rotl(bs, A) ^ base.I64_rotl(bs, B) ^ int64(uint64(bs)>>(uint(C)%64)))) + (base.I64_rotl(cg, D) ^ base.I64_rotl(cg, E) ^ int64(uint64(cg)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+672))) = bu
	ch = *(*int64)(unsafe.Add(a, uint32(cF)))
	ci = *(*int64)(unsafe.Add(a, uint32(dr)))
	bv = cg + (ch + (base.I64_rotl(bt, A) ^ base.I64_rotl(bt, B) ^ int64(uint64(bt)>>(uint(C)%64)))) + (base.I64_rotl(ci, D) ^ base.I64_rotl(ci, E) ^ int64(uint64(ci)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+680))) = bv
	cj = *(*int64)(unsafe.Add(a, uint32(ds)))
	ck = *(*int64)(unsafe.Add(a, uint32(dt)))
	bw = cj + aO + (base.I64_rotl(bv, A) ^ base.I64_rotl(bv, B) ^ int64(uint64(bv)>>(uint(C)%64))) + (base.I64_rotl(ck, D) ^ base.I64_rotl(ck, E) ^ int64(uint64(ck)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+696))) = bw
	bx = ci + (aS + (base.I64_rotl(bu, A) ^ base.I64_rotl(bu, B) ^ int64(uint64(bu)>>(uint(C)%64)))) + (base.I64_rotl(cj, D) ^ base.I64_rotl(cj, E) ^ int64(uint64(cj)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+688))) = bx
	cl = eF + (base.I64_rotl(b9, D) ^ base.I64_rotl(b9, E) ^ int64(uint64(b9)>>(uint(F)%64))) + bs + (base.I64_rotl(bw, A) ^ base.I64_rotl(bw, B) ^ int64(uint64(bw)>>(uint(C)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+712))) = cl
	cU = *(*int64)(unsafe.Add(a, uint32(cA)))
	by = br + ck + (base.I64_rotl(bx, A) ^ base.I64_rotl(bx, B) ^ int64(uint64(bx)>>(uint(C)%64))) + (base.I64_rotl(cU, D) ^ base.I64_rotl(cU, E) ^ int64(uint64(cU)>>(uint(F)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+704))) = by
	gX = *(*int64)(unsafe.Add(a, uint32(cC)))
	cm = gX + (bu + (base.I64_rotl(cd, D) ^ base.I64_rotl(cd, E) ^ int64(uint64(cd)>>(uint(F)%64)))) + (base.I64_rotl(cl, A) ^ base.I64_rotl(cl, B) ^ int64(uint64(cl)>>(uint(C)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+728))) = cm
	gY = *(*int64)(unsafe.Add(a, uint32(cB)))
	cn = gY + (bt + (base.I64_rotl(cb, D) ^ base.I64_rotl(cb, E) ^ int64(uint64(cb)>>(uint(F)%64)))) + (base.I64_rotl(by, A) ^ base.I64_rotl(by, B) ^ int64(uint64(by)>>(uint(C)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+720))) = cn
	gZ = *(*int64)(unsafe.Add(a, uint32(cD)))
	co = gZ + (bv + (base.I64_rotl(cf, D) ^ base.I64_rotl(cf, E) ^ int64(uint64(cf)>>(uint(F)%64)))) + (base.I64_rotl(cn, A) ^ base.I64_rotl(cn, B) ^ int64(uint64(cn)>>(uint(C)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+736))) = co
	g0 = *(*int64)(unsafe.Add(a, uint32(cE)))
	cp = g0 + (bx + (base.I64_rotl(ch, D) ^ base.I64_rotl(ch, E) ^ int64(uint64(ch)>>(uint(F)%64)))) + (base.I64_rotl(cm, A) ^ base.I64_rotl(cm, B) ^ int64(uint64(cm)>>(uint(C)%64)))
	*(*int64)(unsafe.Add(a, uint32(d+744))) = cp
	*(*int64)(unsafe.Add(a, uint32(d+752))) = b7 + (base.I64_rotl(aS, D) ^ base.I64_rotl(aS, E) ^ int64(uint64(aS)>>(uint(F)%64))) + bw + (base.I64_rotl(co, A) ^ base.I64_rotl(co, B) ^ int64(uint64(co)>>(uint(C)%64)))
	g1 = *(*int64)(unsafe.Add(a, uint32(cG)))
	*(*int64)(unsafe.Add(a, uint32(d+760))) = g1 + (by + (base.I64_rotl(aO, D) ^ base.I64_rotl(aO, E) ^ int64(uint64(aO)>>(uint(F)%64)))) + (base.I64_rotl(cp, A) ^ base.I64_rotl(cp, B) ^ int64(uint64(cp)>>(uint(C)%64)))
	g = g + 128
	goto w
p:
	bF = 0
	eI = eH
y:
	bG = l0 + bF
	bH = bF + cH
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	*(*uint8)(unsafe.Add(a, uint32(bG+80))) = uint8(eY)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(bH+1))))
	*(*uint8)(unsafe.Add(a, uint32(bG+81))) = uint8(eZ)
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bH+2))))
	*(*uint8)(unsafe.Add(a, uint32(bG+82))) = uint8(e0)
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bH+3))))
	*(*uint8)(unsafe.Add(a, uint32(bG+83))) = uint8(e1)
	cW = eI + 4
	if bz&124 != cW {
		bF = bF + 4
		eI = cW
		goto y
	}
	if eG == 0 {
		goto b
	}
	eJ = cW
	goto q
d:
	bJ = 0
	eO = eN
z:
	bK = bJ + (l0 + base.I32_wrap_i64(bb)&127)
	bL = l1 + bJ
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*uint8)(unsafe.Add(a, uint32(bK+80))) = uint8(e8)
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bL+1))))
	*(*uint8)(unsafe.Add(a, uint32(bK+81))) = uint8(e9)
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bL+2))))
	*(*uint8)(unsafe.Add(a, uint32(bK+82))) = uint8(fa)
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(bL+3))))
	*(*uint8)(unsafe.Add(a, uint32(bK+83))) = uint8(fb)
	cX = eO + 4
	if l2&-4 != cX {
		bJ = bJ + 4
		eO = cX
		goto z
	}
	if eM == 0 {
		goto a
	}
	eP = cX
	goto e
}
func Fn27503(m *base.Module, l0 int32) {
	a := m.M
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var w, x, y, z, f, g, h, i, N, O, P, Q, R, S, T, U int32
	var V, b, j, c, A, d, W, k, B, X, e, C, l, n, o, D int32
	var p, E, Y, F, Z, G, q, r, H, aa, ab, I, s, t, J, ac int32
	var K, u, v, L, ad, ae, aK, af, aL, ag, aM, ah, aN, ai, aO, aj int32
	var aP, ak, aQ, al, aR, am, aS, an, aT, ao, aU, ap, aV, aq, aW, ar int32
	var aX, as, aY, at, aZ int32
	au = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	av = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	az = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = aD
	x = aI
	y = ax
	z = ay
	f = az
	g = aE
	h = aJ
	i = au
	N = aC
	O = aF
	P = aG
	Q = aH
	R = aB
	S = aw
	T = av
	U = aA
	V = -2
	for {
		b = 7
		j = base.I32_rotl(y+h, b) ^ O
		c = 9
		A = base.I32_rotl(j+h, c) ^ R
		d = 13
		W = base.I32_rotl(A+j, d) ^ y
		k = base.I32_rotl(z+i, b) ^ P
		B = base.I32_rotl(k+i, c) ^ N
		X = base.I32_rotl(B+k, d) ^ z
		e = 18
		C = base.I32_rotl(X+B, e) ^ i
		l = base.I32_rotl(w+f, b) ^ T
		n = W ^ base.I32_rotl(C+l, b)
		o = base.I32_rotl(x+g, b) ^ U
		D = base.I32_rotl(o+g, c) ^ S
		p = base.I32_rotl(n+C, c) ^ D
		E = base.I32_rotl(p+n, d) ^ l
		Y = base.I32_rotl(E+p, e) ^ C
		F = base.I32_rotl(l+f, c) ^ Q
		Z = base.I32_rotl(l+F, d) ^ w
		G = base.I32_rotl(Z+F, e) ^ f
		q = X ^ base.I32_rotl(G+o, b)
		r = base.I32_rotl(q+G, c) ^ A
		H = base.I32_rotl(r+q, d) ^ o
		aa = base.I32_rotl(H+r, e) ^ G
		ab = base.I32_rotl(o+D, d) ^ x
		I = base.I32_rotl(D+ab, e) ^ g
		s = Z ^ base.I32_rotl(I+j, b)
		t = B ^ base.I32_rotl(s+I, c)
		J = base.I32_rotl(t+s, d) ^ j
		ac = base.I32_rotl(J+t, e) ^ I
		K = base.I32_rotl(A+W, e) ^ h
		u = base.I32_rotl(k+K, b) ^ ab
		v = base.I32_rotl(u+K, c) ^ F
		L = base.I32_rotl(v+u, d) ^ k
		ad = base.I32_rotl(L+v, e) ^ K
		ae = V + 2
		if uint32(ae) < 6 {
			w = s
			x = u
			y = n
			z = q
			f = aa
			g = ac
			h = ad
			i = Y
			N = t
			O = J
			P = L
			Q = v
			R = r
			S = p
			T = E
			U = H
			V = ae
			continue
		}
		break
		break
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aK + ad
	af = l0 + 4
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + u
	ag = l0 + 8
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + v
	ah = l0 + 12
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + L
	ai = l0 + 16
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aO + J
	aj = l0 + 20
	aP = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aP + ac
	ak = l0 + 24
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ + s
	al = l0 + 28
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aR + t
	am = l0 + 32
	aS = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aS + r
	an = l0 + 36
	aT = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aT + H
	ao = l0 + 40
	aU = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aU + aa
	ap = l0 + 44
	aV = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aV + q
	aq = l0 + 48
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW + n
	ar = l0 + 52
	aX = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aX + p
	as = l0 + 56
	aY = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aY + E
	at = l0 + 60
	aZ = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aZ + Y
	return
}
func Fn27817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, o, p, Q, y, a4, z, R, A, B, a5, S, a6, T, g, q int32
	var U, h, r, V, C, a7, D, W, E, F, a8, X, a9, Y, i, s int32
	var Z, aa, ab, t, u, ac, G, ba, H, ad, I, J, bb, ae, bc, af int32
	var j, v, ag, k, f, c, K, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, b, w, l, L, aZ, bd, n, be, d, bf, bg, N, bh int32
	var a0, x, bi, a1, e, a2, bj, bk, bl, a3, O int32
	var bm int64
	_ = bk
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if P != 0 {
		k = l1
		f = P
		goto e
	}
	o = 9081751
	p = 0
	Fn27733(m)
	a = m.M
	Q = Fn27947(m, o, 61)
	a = m.M
	if o == Q {
		goto j
	}
	y = Q - o
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[184]))))
	if a4 != 0 {
		g = p
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[185]))
	if z == 0 {
		g = p
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if R == 0 {
		g = p
		goto b
	}
	A = R
	B = z + 4
k:
	a5 = Fn27958(m, o, A, y)
	a = m.M
	if a5 == 0 {
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if T != 0 {
		A = T
		B = B + 4
		goto k
	}
	g = p
b:
	q = g
n:
	if q != 0 {
		goto o
	}
p:
	h = l0*12 + 24599584
	r = 0
	Fn27733(m)
	a = m.M
	V = Fn27947(m, h, 61)
	a = m.M
	if h == V {
		goto q
	}
	C = V - h
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+C))))
	if a7 != 0 {
		i = r
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[185]))
	if D == 0 {
		i = r
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if W == 0 {
		i = r
		goto c
	}
	E = W
	F = D + 4
r:
	a8 = Fn27958(m, h, E, C)
	a = m.M
	if a8 == 0 {
		goto s
	}
t:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if Y != 0 {
		E = Y
		F = F + 4
		goto r
	}
	i = r
c:
	s = i
u:
	if s != 0 {
		goto v
	}
w:
	aa = 67
	ab = 9163748
	t = 9097726
	u = 0
	Fn27733(m)
	a = m.M
	ac = Fn27947(m, t, 61)
	a = m.M
	if t == ac {
		goto x
	}
	G = ac - t
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[186]))))
	if ba != 0 {
		j = u
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[185]))
	if H == 0 {
		j = u
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if ad == 0 {
		j = u
		goto d
	}
	I = ad
	J = H + 4
y:
	bb = Fn27958(m, t, I, G)
	a = m.M
	if bb == 0 {
		goto z
	}
A:
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if af != 0 {
		I = af
		J = J + 4
		goto y
	}
	j = u
d:
	v = j
B:
	if v == 0 {
		c = ab
		K = aa
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ag == 0 {
		c = ab
		K = aa
		goto g
	}
	k = v
	f = ag
e:
	if f == 47 {
		w = k
		l = 0
		L = f
		goto C
	}
	c = k
	K = f
g:
	ah = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ai == 0 {
		b = ah
		goto a
	}
	if ai == 47 {
		b = ah
		goto a
	}
	aj = 2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ak == 0 {
		b = aj
		goto a
	}
	if ak == 47 {
		b = aj
		goto a
	}
	al = 3
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if am == 0 {
		b = al
		goto a
	}
	if am == 47 {
		b = al
		goto a
	}
	an = 4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ao == 0 {
		b = an
		goto a
	}
	if ao == 47 {
		b = an
		goto a
	}
	ap = 5
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aq == 0 {
		b = ap
		goto a
	}
	if aq == 47 {
		b = ap
		goto a
	}
	ar = 6
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if as == 0 {
		b = ar
		goto a
	}
	if as == 47 {
		b = ar
		goto a
	}
	at = 7
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if au == 0 {
		b = at
		goto a
	}
	if au == 47 {
		b = at
		goto a
	}
	av = 8
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aw == 0 {
		b = av
		goto a
	}
	if aw == 47 {
		b = av
		goto a
	}
	ax = 9
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ay == 0 {
		b = ax
		goto a
	}
	if ay == 47 {
		b = ax
		goto a
	}
	az = 10
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aA == 0 {
		b = az
		goto a
	}
	if aA == 47 {
		b = az
		goto a
	}
	aB = 11
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if aC == 0 {
		b = aB
		goto a
	}
	if aC == 47 {
		b = aB
		goto a
	}
	aD = 12
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aE == 0 {
		b = aD
		goto a
	}
	if aE == 47 {
		b = aD
		goto a
	}
	aF = 13
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if aG == 0 {
		b = aF
		goto a
	}
	if aG == 47 {
		b = aF
		goto a
	}
	aH = 14
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if aI == 0 {
		b = aH
		goto a
	}
	if aI == 47 {
		b = aH
		goto a
	}
	aJ = 15
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if aK == 0 {
		b = aJ
		goto a
	}
	if aK == 47 {
		b = aJ
		goto a
	}
	aL = 16
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aM == 0 {
		b = aL
		goto a
	}
	if aM == 47 {
		b = aL
		goto a
	}
	aN = 17
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if aO == 0 {
		b = aN
		goto a
	}
	if aO == 47 {
		b = aN
		goto a
	}
	aP = 18
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if aQ == 0 {
		b = aP
		goto a
	}
	if aQ == 47 {
		b = aP
		goto a
	}
	aR = 19
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if aS == 0 {
		b = aR
		goto a
	}
	if aS == 47 {
		b = aR
		goto a
	}
	aT = 20
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if aU == 0 {
		b = aT
		goto a
	}
	if aU == 47 {
		b = aT
		goto a
	}
	aV = 21
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if aW == 0 {
		b = aV
		goto a
	}
	if aW == 47 {
		b = aV
		goto a
	}
	aX = 22
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if aY == 0 {
		b = aX
		goto a
	}
	if aY == 47 {
		b = aX
		goto a
	}
	b = 23
a:
	w = c
	l = b
	L = K
C:
	aZ = 9163748
	if L == 46 {
		n = aZ
		goto h
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(w+l))))
	if bd != 0 {
		n = aZ
		goto h
	}
	if L != 67 {
		d = w
		goto D
	}
	n = w
h:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if be == 0 {
		N = n
		goto i
	}
	d = n
D:
	bf = Fn27948(m, d, 9163748)
	a = m.M
	if bf == 0 {
		N = d
		goto i
	}
	bg = Fn27948(m, d, 9012803)
	a = m.M
	if bg != 0 {
		goto E
	}
	N = d
i:
	if l0 == 0 {
		goto F
	}
G:
	return 0
j:
	q = 0
	goto n
H:
	g = S + 1
	goto b
l:
	S = A + y
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if a6 == 61 {
		goto H
	}
	goto m
o:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if U != 0 {
		k = q
		f = U
		goto e
	}
	goto p
q:
	s = 0
	goto u
I:
	i = X + 1
	goto c
s:
	X = E + C
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if a9 == 61 {
		goto I
	}
	goto t
v:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Z != 0 {
		k = s
		f = Z
		goto e
	}
	goto w
x:
	v = 0
	goto B
J:
	j = ae + 1
	goto d
z:
	ae = I + G
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bc == 61 {
		goto J
	}
	goto A
f:
	return O
E:
	a0 = *(*int32)(unsafe.Add(a, _consts[187]))
	if a0 != 0 {
		goto K
	}
L:
	e = Fn27977(m, 36)
	a = m.M
	if e != 0 {
		goto M
	}
N:
	if l0|e != 0 {
		goto O
	}
	a3 = 24459492
P:
	O = a3
	goto f
F:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if bh == 46 {
		O = 24459492
		goto f
	}
	goto G
K:
	x = a0
Q:
	bi = Fn27948(m, d, x+8)
	a = m.M
	if bi == 0 {
		O = x
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if a1 != 0 {
		x = a1
		goto Q
	}
	goto L
M:
	bm = *(*int64)(unsafe.Add(a, _consts[188]))
	*(*int64)(unsafe.Add(a, uint32(e))) = bm
	a2 = e + 8
	if l != 0 {
		goto R
	}
S:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(l+a2))) = uint8(bj)
	bk = 25709740
	bl = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bl
	*(*int32)(unsafe.Add(a, _consts[187])) = e
	goto N
R:
	base.MemoryCopy(m, a2, d, l)
	goto S
O:
	a3 = e
	goto P
}
func Fn27933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var U, at, c, j, s, V, au, g, av, aw, W, ax, X, ay, az, aA int32
	var aB, t, Y, E, Z, F, k, G, u, aa, ab, ac, ad, d, h, e int32
	var v, l, i, ae, aC, f, aD, aE, aF, af, aG, aH, aI, aJ, w, ag int32
	var ah, ai, H, n, I, J, x, aj, K, ak, L, N, O, o, p, q int32
	var P, y, Q, al, z, am, an, b, ao, A, aK, r, R, ap, aq, S int32
	var T, B, ar, aL, as, C, D, aM int32
	U = 0
	at = m.G0
	c = at - 496
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == U)&base.B2i32(s == 1) != 0 {
		goto e
	}
	V = l6 + l4<<2
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	g = l0 - au
	av = Fn13413(m, g, l0, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		goto e
	}
	W = 0 - l1
	if l5 != 0 {
		goto f
	}
	if l4 < 2 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(V-8)))
	X = l0 + W
	ay = Fn13413(m, X, g, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if 0 <= ay {
		goto b
	}
	aA = Fn13413(m, X-ax, g, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if 0 <= aA {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	t = base.I32_ctz(s - 1)
	if t != 0 {
		goto l
	}
	Y = base.I32_ctz(j)
	if Y == 0 {
		goto m
	}
	E = Y + 32
n:
	F = E
	k = E - 32
	G = j
	u = U
g:
	aa = l4 + F
	ab = int32(uint32(u) >> (uint(k) % 32))
	ac = 0
	ad = int32(int64(u<<(uint(32-k)%32)) | int64(int32(uint32(G)>>(uint(k)%32))))
	if base.B2i32(ab == ac)&base.B2i32(ad == 1) == ac {
		goto o
	}
	P = aa
	y = 2
	Q = g
p:
	al = c + y<<2
	*(*int32)(unsafe.Add(a, uint32(al))) = c + 240
	if l1 == 0 {
		C = P
		D = Q
		goto c
	}
	z = l1
q:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = 256
	if uint32(an) <= uint32(z) {
		goto r
	}
	b = z
s:
	ao = 0
	A = base.B2i32(b == ao)
	if A == ao {
		goto t
	}
u:
	r = c
	R = am
	ap = y & -2
v:
	aq = r + 4
	S = *(*int32)(unsafe.Add(a, uint32(aq)))
	if A == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = b + R
	T = r + 8
	B = *(*int32)(unsafe.Add(a, uint32(T)))
	if A == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(aq))) = b + S
	ar = ap - 2
	if ar != 0 {
		r = T
		R = B
		ap = ar
		goto v
	}
	if y&1 != 0 {
		goto A
	}
B:
	as = z - b
	if as != 0 {
		z = as
		goto q
	}
	C = P
	D = Q
c:
	Fn27932(m, D, l1, l2, C, l6)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
C:
	m.G0 = c + 496
	return
m:
	Z = 0
	F = Z
	k = Z
	G = s
	u = j
	goto g
b:
	C = l4
	D = l0
	goto c
e:
	if l5 != 0 {
		goto C
	}
	goto b
a:
	return
l:
	if 31 < uint32(t) {
		E = 32
		goto n
	}
	F = t
	k = t
	G = s
	u = j
	goto g
o:
	d = aa
	h = ab
	e = g
	v = c | 8
	l = ad
	i = 2
h:
	ae = l6 + d<<2
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	f = e - aC
	aD = Fn13413(m, f, l0, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD <= 0 {
		goto D
	}
	if d < 2 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ae-8)))
	af = e + W
	aG = Fn13413(m, af, f, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if 0 <= aG {
		goto E
	}
	aI = Fn13413(m, af-aF, f, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI < 0 {
		goto i
	}
	o = d
	p = i
	q = e
d:
	if uint32(p) < 2 {
		C = o
		D = q
		goto c
	}
	P = o
	y = p
	Q = q
	goto p
D:
	o = d
	p = i
	q = e
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	w = base.I32_ctz(l - 1)
	if w == 0 {
		goto F
	}
	ai = 32
	if uint32(ai) <= uint32(w) {
		H = ai
		goto j
	}
	n = w
	I = l
	J = w
	x = h
k:
	aj = 1
	K = i + aj
	ak = v + 4
	L = d + J
	N = int32(uint32(x) >> (uint(n) % 32))
	O = int32(int64(int32(uint32(I)>>(uint(n)%32))) | int64(x<<(uint(32-n)%32)))
	if O != aj {
		d = L
		h = N
		e = f
		v = ak
		l = O
		i = K
		goto h
	}
	if N != 0 {
		d = L
		h = N
		e = f
		v = ak
		l = O
		i = K
		goto h
	}
	o = L
	p = K
	q = f
	goto d
E:
	o = d
	p = i
	q = e
	goto d
j:
	n = H - 32
	I = h
	J = H
	x = 0
	goto k
F:
	ag = base.I32_ctz(h)
	if ag == 0 {
		ah = 0
		n = ah
		I = l
		J = ah
		x = h
		goto k
	}
	H = ag + 32
	goto j
r:
	b = an
	goto s
t:
	aK = *(*int32)(unsafe.Add(a, uint32(al)))
	base.MemoryCopy(m, aK, am, b)
	goto u
w:
	base.MemoryCopy(m, R, S, b)
	goto x
y:
	base.MemoryCopy(m, S, B, b)
	goto z
A:
	if A == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(T))) = b + B
	goto B
G:
	aL = *(*int32)(unsafe.Add(a, uint32(r+12)))
	base.MemoryCopy(m, B, aL, b)
	goto H
}
