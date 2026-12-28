//go:build !arm64 && !amd64

package p124

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p123"
	"unsafe"
)

func Fn266(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, J, h, s, K, t, L, j, N, O, u, v, P, w, x, y int32
	var z, Q, k, R, l, S, T, A, e, i, U, b, V, W, B, X int32
	var Y, d, Z, aa, ab, n, f, ac, g, C, ad, D, ae, E, af, ag int32
	var ah, F, ai, aj, ak, al, c, o, am, an, ao, p, ap, q, aq, ar int32
	var as, at, G int32
	var au, av, aw, ax, ay, az, H, aA, aB, I int64
	_, _ = ak, an
	r = 0
	J = m.G0
	h = J - 16
	m.G0 = h
	s = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != s {
		goto i
	}
	j = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto j
	}
	u = 1
	v = Fn9542(m, j, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if v != 0 {
		k = v
		goto e
	}
	w = j
	x = 9
	y = u
	z = 4
k:
	Fn9525(m, x, y, 0, z, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	return
e:
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = k + 16
	S = Fn27955(m, l)
	a = m.M
	if R != S {
		goto l
	}
	A = 12
	e = h + A
	i = 0
	U = m.G0
	b = U - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	V = Fn27955(m, l)
	a = m.M
	Fn345(m, l, V, b+28, b+24, b+20, b+16, b+A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if X <= 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	g = i
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C != 0 {
		goto o
	}
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D != 0 {
		goto q
	}
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if E != 0 {
		goto s
	}
t:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn329(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.G0 = b + 32
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F != 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = Fn9569(m, l1, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = c - 16
	aA = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aB
	Fn27978(m, g)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(o)))
	if 2147483648 <= uint64(I) {
		goto v
	}
	p = 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	*(*uint32)(unsafe.Add(a, uint32(c)+32)) = uint32(I)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	q = -4
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ap & q
	aq = *(*int32)(unsafe.Add(a, uint32(c-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ar & q
	as = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = as & q
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c-p))))
	if at != 0 {
		goto w
	}
	G = 2
x:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = G
	goto b
i:
	t = 1
	Fn9524(m, t, t)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		w = r
		x = s
		y = r
		z = 0
		goto k
	}
a:
	return
j:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	k = O
	goto e
l:
	Fn258(m, 17)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
y:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d == 0 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Z != 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aa != 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ab == -1 {
		goto A
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = 14
c:
	g = 0
	goto f
m:
	Y = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if Y <= 0 {
		goto y
	}
	goto n
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = 15
	goto c
A:
	au = *(*int64)(unsafe.Add(a, uint32(d)))
	if 0 < au {
		goto h
	}
	av = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if 0 < av {
		goto h
	}
	aw = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if aw <= 0 {
		goto B
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = 16
	goto c
B:
	n = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(16)))
	f = Fn27977(m, n)
	a = m.M
	if f == 0 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f-4))))
	if ac&3 == 0 {
		goto d
	}
	if n == 0 {
		goto d
	}
	base.MemoryFill(m, f, int32(0), n)
d:
	ax = *(*int64)(unsafe.Add(a, uint32(d)+40))
	ay = *(*int64)(unsafe.Add(a, uint32(d)+32))
	az = *(*int64)(unsafe.Add(a, uint32(d)+24))
	H = ax + (ay*60 + az*3600)
	if !(uint64(H) <= 9223372035) {
		*(*int32)(unsafe.Add(a, uint32(e))) = 10
		Fn27978(m, f)
		a = m.M
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	g = f
	goto f
o:
	Fn320(m, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto p
q:
	Fn320(m, D)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto r
s:
	Fn324(m, E)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto t
u:
	Fn258(m, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
v:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = Fn9980(m, am, 9230319, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
w:
	G = 3
	goto x
}
func Fn455(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, ae, f, q, af, c, z, r, b, j, ag, A, ah, s, t, B int32
	var C, D, k, E, l, F, ai, aj, G, ak, H, al, I, am, an, ao int32
	var J, n, g, u, ap, aq, K, ar, as, L, N, O, P, at, Q, h int32
	var au, av, v, R, S, aw, ax, T, o, w, ay, U, V, az, p, W int32
	var X, x, aA, y, aB, Y, d, aC, aD, Z, aE, aF, aG, aH, aI, aa int32
	var aJ, aK, aL, aM, ab, aN, aO, aP, i, ac, ad, aQ, aR, aS int32
	e = 0
	ae = m.G0
	f = ae - 16
	m.G0 = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-5) <= 4294967292 {
		goto m
	}
	c = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 8 {
		goto n
	}
	G = z
o:
	if G&255 == 6 {
		goto p
	}
	H = Fn9542(m, c, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if H != 0 {
		J = H
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	if I == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Fn9525(m, 5, 1, an+16, 0, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
g:
	Q = 0
	if q == 2 {
		o = Q
		goto d
	}
	h = l0 + 80
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if au != 7 {
		goto r
	}
	if q != 4 {
		o = h
		goto d
	}
	v = l0 + 96
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if R != 6 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if T != 0 {
		w = T
		goto h
	}
	o = h
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	p = Q
	W = o
	X = l1 + 8
t:
	x = Fn521(m, W, 3)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if x != 0 {
		goto u
	}
v:
	if p == 0 {
		goto b
	}
	Fn16460(m, p, 219)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
i:
	P = 0
	Fn9525(m, O, N, P, P, L)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
m:
	Fn9524(m, 2, 4)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		L = e
		N = e
		O = 1
		goto i
	}
a:
	return
c:
	u = l0 - -64
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ap == 4 {
		goto w
	}
	K = 2
	ar = Fn9548(m, u, f+12, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto g
	}
	L = u
	N = K
	O = 9
	goto i
f:
	n = 0
	g = J
	goto c
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if b == 0 {
		n = r
		g = e
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if j == b {
		n = r
		g = e
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ag&1 != 0 {
		goto x
	}
	D = j
y:
	k = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(k == b)
	if k == b {
		l = E
		goto e
	}
	if k != 0 {
		D = k
		goto y
	}
	l = E
e:
	F = l
z:
	if F != 0 {
		goto A
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	G = aj
	goto o
x:
	A = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if A == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+288))
	s = ah
	t = A - 1
C:
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	C = base.B2i32(B == b)
	if B == b {
		l = C
		goto e
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto C
	}
	l = C
	goto e
B:
	F = 0
	goto z
A:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	n = ai
	g = e
	goto c
p:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	J = ak
	goto f
q:
	Fn9525(m, 9, 1, 0, 34, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
w:
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aq
	goto g
h:
	ay = *(*int32)(unsafe.Add(a, uint32(w)+12))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	V = Fn519(m, w+16, ay, U)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	p = V
	W = h
	X = l1 + 8
	goto t
r:
	Fn9525(m, 9, 3, 0, 6, h)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
s:
	if R == 1 {
		o = h
		goto d
	}
	S = Fn9542(m, v, 4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if S != 0 {
		w = S
		goto h
	}
	Fn9525(m, 9, 4, 0, 5, v)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
u:
	y = Fn516(m, n, g, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = Fn16924(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if d == 0 {
		goto D
	}
	aF = Fn16926(m, d, x, y, p)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto E
	}
	if Y < 0 {
		goto k
	}
	aK = Fn16921(m, d, Y)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto k
	}
	Fn441(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
k:
	ab = Fn16911(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if ab < 0 {
		goto F
	}
G:
	Fn16925(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	i = ab
l:
	if 2 <= uint32(i) {
		goto H
	}
	if i != 0 {
		goto I
	}
	ac = 2
J:
	ad = ac
K:
	*(*int32)(unsafe.Add(a, uint32(X))) = ad
	if g == 0 {
		goto j
	}
	Fn17028(m, y)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	Fn16858(m, x)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto v
D:
	Fn441(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Z = 0
	Fn8924(m, Z, 2, 8804466, Z)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	i = 0
	goto l
E:
	Fn16925(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn441(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aa = 0
	Fn8924(m, aa, 2, 8924134, aa)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	i = 0
	goto l
F:
	Fn441(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ad = 4
	goto K
I:
	ac = 3
	goto J
}
func Fn534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var d, x, b, y, z, n, A, o, B, C, D, c, E, F, G, H int32
	var I, p, J, K, q, h, L, i, N, O, r, P, Q, R, S, T int32
	var e, U, V, W, X, Y, s, Z, aa, t, ab, ac, ad, ae, u, af int32
	var f, g, ag, ah, ai, v, aj, j, ak, al, am, an, ao, ap, aq, w int32
	var k, ar, as, at, au, av, l, aw int32
	_ = au
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(d)
	if l0 == d {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = x
k:
	if l12 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l7)))
	if y != 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if z != 0 {
		goto d
	}
	n = 0
	Fn8924(m, n, 2, 8933757, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	o = 0
	B = Fn15060(m, l1, l0, o, o, l12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto f
	}
	D = m.G0
	c = D - 32
	m.G0 = c
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if E == 1 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(l7)))
	if K == b {
		e = d
		goto c
	}
	q = 1
	h = Fn9493(m, q, b+q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l7)))
	if i == 0 {
		goto m
	}
	if uint32(i) < uint32(b) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	Fn8924(m, 0, 2, 8752594, c+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l6))) = h
	*(*int32)(unsafe.Add(a, uint32(l7))) = b
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l8))) = uint8(T)
	e = d
c:
	m.G0 = c + 32
	if e == -1 {
		l = -1
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if U == 0 {
		goto q
	}
r:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	X = Fn15074(m, l1, W, l10, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 < X {
		goto g
	}
	s = 0
	Fn8924(m, s, 2, 8923609, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return -1
j:
	b = 0
	goto k
a:
	return 0
f:
	Fn441(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	return -1
l:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l7)))
	H = Fn15074(m, l1, F, G, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 < H {
		e = d
		goto c
	}
	p = 0
	Fn8924(m, p, 2, 8925970, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = -1
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l6))) = h
	*(*int32)(unsafe.Add(a, uint32(l7))) = b
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l8))) = uint8(N)
	e = d
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	Fn8924(m, 0, 2, 9206445, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l7)))
	if r != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l6))) = h
	*(*int32)(unsafe.Add(a, uint32(l7))) = b
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l8))) = uint8(Q)
	e = d
	goto c
s:
	P = *(*int32)(unsafe.Add(a, uint32(l6)))
	base.MemoryCopy(m, h, P, r)
	goto t
o:
	S = *(*int32)(unsafe.Add(a, uint32(l6)))
	base.MemoryCopy(m, h, S, b)
	goto p
e:
	return l
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	if g < f {
		goto u
	}
	if g <= f {
		goto h
	}
	an = Fn15072(m, l1, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto h
	}
	Fn441(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
h:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = aq
v:
	k = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l6)))
	as = Fn15060(m, l1, k, w, ar, l12)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto f
	}
	if l11&2 == 0 {
		l = k
		goto e
	}
	au = Fn15073(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = k
	goto e
g:
	if l9 == 0 {
		goto b
	}
	if l10 <= 0 {
		goto b
	}
	if l12 != 0 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aa == 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ad = Fn15074(m, l1, ac, l10, l9)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 < ad {
		goto b
	}
	u = 0
	Fn8924(m, u, 2, 8923913, u)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return -1
q:
	if l12 == 0 {
		goto g
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if V != 1 {
		goto b
	}
	goto r
w:
	t = 0
	Fn8924(m, t, 2, 9125119, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
u:
	if l11&4 == 0 {
		goto i
	}
	ag = Fn15072(m, l1, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto i
	}
	Fn441(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	v = 0
	Fn8924(m, v, 2, 8696129, v)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return -1
i:
	j = Fn9485(m, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if f != 0 {
		goto x
	}
y:
	if g != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(am)
	w = j
	goto v
x:
	base.MemoryFill(m, j, int32(0), f)
	goto y
z:
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	base.MemoryCopy(m, j, al, g)
	goto A
}
func Fn719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, p, z, A, B, C, q, g, D, r, E, F, s, G, t int32
	var H, h, I, u, e, k, l, J, K, i, n, c, L, v, N, w int32
	var x, O, j, P, y, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, f, ad, ae, af, ag, ah, ai, aj, o, ak, al, am, an, ao int32
	var ap int32
	_, _ = W, Y
	d = m.G0
	b = d + -64
	m.G0 = b
	p = 8675452
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -12
	B = Fn9560(m, z, 8625714, d+-48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = q - 72
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if D == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s-72))))
	if G == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = 68
	e = *(*int32)(unsafe.Add(a, uint32(s-u)))
	k = q - u
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == l {
		goto i
	}
	if h != 0 {
		goto j
	}
	i = 0
k:
	n = i + 53
	c = Fn19863(m, base.I64_extend_i32_u(n))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	if n != 0 {
		goto m
	}
n:
	w = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	if i != 0 {
		goto o
	}
p:
	x = Fn19931(m, e, e, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = Fn19931(m, e, l, I)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	if j == y {
		goto d
	}
	if x == 0 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if Q == 0 {
		goto q
	}
	Fn19930(m, e, 1, 8796960, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	if S != 0 {
		goto r
	}
s:
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[aa].(func(*base.Module, int32))(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = 0
c:
	if f != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = Fn20103(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = ai
t:
	switch o {
	case 0:
		goto u
	default:
	case 5:
		goto v
	case 6:
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	an = Fn19928(m, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	Fn692(m, g, o, 8575818, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b - -64
	return
a:
	return
g:
	r = 0
	Fn11869(m, r, 8915167, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	t = 0
	Fn11869(m, t, 8915167, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
w:
	Fn692(m, g, 6, 8929309, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
v:
	Fn692(m, g, 5, 8394557, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
i:
	Fn19930(m, e, 1, 8488123, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = 0
	goto c
j:
	K = Fn27955(m, h)
	a = m.M
	i = K & 1073741823
	goto k
l:
	v = 7
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = v
	Fn19925(m, e, v)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = 0
	goto c
m:
	base.MemoryFill(m, c, int32(0), n)
	goto n
o:
	base.MemoryCopy(m, w, h, i)
	goto p
q:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ac + 1
	f = c
	goto c
r:
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 25702016
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = X - U
	Y = 25702052
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = Z - 1
	goto s
e:
	ad = Fn19937(m, f, -1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto e
	}
	af = Fn19971(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	o = af
	goto t
}
func Fn824(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, ad, b, w, x, k, i, ae, y, af, r, s, z, A, B, l int32
	var C, n, D, ag, ah, E, ai, aj, F, ak, al, e, f, G, H, o int32
	var j, am, I, an, t, u, J, K, L, p, N, q, O, ao, ap, P int32
	var aq, ar, Q, as, at, g, h, au, av, aw, ax, ay, R, S, T, az int32
	var aA, aB, aC, U, aD, aE, aF, V, W, X, aG, aH, aI, aJ, v, aK int32
	var aL, Y, Z, aa, ab, ac, aM, d, aN, aO, aP, aQ int32
	c = 0
	ad = m.G0
	b = ad - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if w == 8 {
		goto i
	}
	E = w
j:
	switch E&255 - 1 {
	case 0:
		goto k
	default:
	case 3:
		goto l
	case 5:
		goto m
	}
	F = 1
	ak = Fn9548(m, l0, b+28, F)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		d = F
		goto b
	}
	e = 0
	f = c
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if G == 8 {
		goto n
	}
	P = G
o:
	switch P&255 - 1 {
	case 0:
		goto p
	default:
	case 3:
		goto q
	case 5:
		goto r
	}
	Q = 1
	as = Fn9548(m, l1, b+24, Q)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		d = Q
		goto b
	}
	g = 0
	h = c
d:
	if e != 0 {
		goto s
	}
	if f != 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = Fn887(m, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	R = 0
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
v:
	if g != 0 {
		goto w
	}
	if h == 0 {
		goto x
	}
	V = 1
	W = 16
	X = h + W
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = Fn905(m, b+W, X, X+aG, 0, b+8, V)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		d = V
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = aJ
g:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aK|v < 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if uint32(ab) < uint32(aa) {
		goto z
	}
	ac = ab
A:
	aM = Fn876(m, Y, Z, ac, 1)
	a = m.M
	d = aM
b:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aN != 8 {
		goto B
	}
C:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aP != 8 {
		goto D
	}
h:
	m.G0 = b + 32
	return d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = 1
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 0
	f = aj
	goto c
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	e = 0
	f = c
	goto c
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(x)+16))
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	if k == i {
		e = x
		f = c
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if ae&1 != 0 {
		goto E
	}
	B = k
F:
	l = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(l == i)
	if l == i {
		n = C
		goto e
	}
	if l != 0 {
		B = l
		goto F
	}
	n = C
e:
	D = n
G:
	if D != 0 {
		goto H
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	E = ah
	goto j
E:
	y = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if y == 0 {
		goto I
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)+288))
	r = af
	s = y - 1
J:
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	A = base.B2i32(z == i)
	if z == i {
		n = A
		goto e
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto J
	}
	n = A
	goto e
I:
	D = 0
	goto G
H:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ag
	f = c
	goto c
a:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = 1
	goto b
r:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 0
	h = ar
	goto d
q:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	g = 0
	h = c
	goto d
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(H)+16))
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	if o == j {
		g = H
		h = c
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if am&1 != 0 {
		goto K
	}
	L = o
L:
	p = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(p == j)
	if p == j {
		q = N
		goto f
	}
	if p != 0 {
		L = p
		goto L
	}
	q = N
f:
	O = q
M:
	if O != 0 {
		goto N
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	P = ap
	goto o
K:
	I = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if I == 0 {
		goto O
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+288))
	t = an
	u = I - 1
P:
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	K = base.B2i32(J == j)
	if J == j {
		q = K
		goto f
	}
	if u != 0 {
		t = t + 4
		u = u - 1
		goto P
	}
	q = K
	goto f
O:
	O = 0
	goto M
N:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = ao
	h = c
	goto d
t:
	S = 1
	T = f + 16
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = Fn905(m, b+20, T, T+az, 0, b+12, S)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		d = S
		goto b
	}
	goto v
s:
	au = *(*int32)(unsafe.Add(a, uint32(e-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int32)(unsafe.Add(a, uint32(e-12)))
	R = av
	goto u
w:
	aC = *(*int32)(unsafe.Add(a, uint32(g-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	U = *(*int32)(unsafe.Add(a, uint32(g-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	v = U
	goto g
x:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aE = Fn887(m, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	v = 0
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn11873(m, 8958152, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = 1
	goto b
z:
	ac = aa
	goto A
B:
	Fn890(m, b+20)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto C
D:
	Fn890(m, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, G, H, I, f, b, q, g, J, i, K, c, r, s, L, t int32
	var u, e, N, O, P, v, l, Q, w, R, S, T, x, U, h, V int32
	var W, X, y, n, j, Y, z, A, Z, aa, ab, ac, ad, ae, B, d int32
	var af, C, k, ag, ah, D, o, E, F, ai int32
	p = 0
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < p {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = p
j:
	b = *(*int32)(unsafe.Add(a, uint32(I)))
	q = l2 - f
	if q < 0 {
		goto k
	}
	g = q
l:
	J = m.G0
	i = J - 16
	m.G0 = i
	K = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if K != 4 {
		goto m
	}
	k = 0
n:
	m.G0 = i + 16
	if k <= 0 {
		goto o
	}
	o = k + f
	if uint32(o) < uint32(l2) {
		f = o
		goto j
	}
	E = o
p:
	F = E
q:
	ai = m.G0
	m.G0 = ai + 32
	return F
i:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g = 2147483647
	goto l
m:
	c = i + 12
	if c != 0 {
		goto r
	}
s:
	if b == 0 {
		goto c
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = r
	if l1 == r {
		goto c
	}
	if 0 <= g {
		goto t
	}
c:
	if c != 0 {
		goto u
	}
v:
	s = 0
	if b == s {
		B = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = -2
	d = 0
a:
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if af&-5 != 0 {
		goto w
	}
	C = d
x:
	k = C
	goto n
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto s
d:
	d = B
	goto a
t:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))))
	if L != 0 {
		goto y
	}
	if g == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = g
	u = b + 4
A:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if N < 0 {
		goto B
	}
	P = Fn27882(m, e)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if P == 0 {
		l = v
		goto e
	}
	Fn27883(m, e)
	a = m.M
	l = v
e:
	if int32(uint32(l)>>5)&1 != 0 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if Q != 0 {
		goto f
	}
	w = Fn27892(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if w == -1 {
		goto f
	}
	Fn27921(m, w, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	x = Fn27905(m, u, 1, 5000, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if V < 0 {
		goto D
	}
	X = Fn27882(m, h)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if X == 0 {
		n = y
		goto g
	}
	Fn27883(m, h)
	a = m.M
	n = y
g:
	if int32(uint32(n)>>5)&1 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = u
f:
	j = Fn12126(m, b+5012)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if j&-5 != 0 {
		goto F
	}
	switch j {
	case 0:
		goto G
	default:
	case 4:
		goto H
	}
h:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if ae != 0 {
		goto A
	}
I:
	if c != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 0
	d = g
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2
	goto v
y:
	if c != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = -1
	d = 0
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto M
z:
	if c != 0 {
		goto N
	}
O:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = t
	d = t
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto O
B:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	l = O
	goto e
C:
	if c != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = -6
	d = 0
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = -6
	goto Q
b:
	return 0
D:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	n = W
	goto g
E:
	if c != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = -6
	d = 0
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = -6
	goto S
F:
	if c != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = j
	d = 0
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	goto U
H:
	if c != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 4
	ad = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	B = g - ad
	goto d
G:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = Fn27892(m, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if A != -1 {
		goto X
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if ab != 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if ac == 0 {
		goto I
	}
	if c != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = -7
	d = 0
	goto a
X:
	Fn27921(m, A, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = -7
	goto Z
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	goto W
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto K
w:
	C = -1
	goto x
o:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	ah = ag | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(ah)
	if 0 <= k {
		E = f
		goto p
	}
	if f != 0 {
		goto aa
	}
	D = -1
ab:
	F = D
	goto q
aa:
	D = f
	goto ab
}
func Fn1155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var O, d, P, Q, n, v, h, R, S, T, U, V, W, w, X, x int32
	var Y, c, Z, aa, ab, i, ac, y, o, ad, ae, af, ag, ah, p, j int32
	var ai, q, aj, ak, al, am, an, z, b, ao, r, A, ap, aq, B, s int32
	var C, ar, as, at, D, au, av, aw, ax, t, u, E, F, G, e, ay int32
	var f, H, I, J, az, K, L, aA, aB, g, aC, aD, N, aE, aF, aG int32
	var k, aH, l int32
	_, _ = az, aA
	O = m.G0
	d = O - 4112
	m.G0 = d
	if l0 != 0 {
		goto i
	}
	n = 0
j:
	if n != 0 {
		goto k
	}
l:
	h = 9908232
m:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if l1 == 1 {
		goto n
	}
	if l3 < 0 {
		goto d
	}
	j = Fn12356(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	q = Fn12348(m, j, l2, l3, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if q != 0 {
		goto o
	}
p:
	Fn12355(m, j)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	z = 0
q:
	b = z
r:
	if b == 0 {
		goto s
	}
	if l5 != 0 {
		goto t
	}
u:
	if l1 == 1 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	if d == 0 {
		goto v
	}
	ap = Fn27955(m, r)
	a = m.M
	if 4096 < uint32(ap+1) {
		goto w
	}
	aq = Fn27949(m, d, r)
	a = m.M
	B = aq
x:
	s = B
f:
	if s == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if C != 0 {
		goto y
	}
z:
	at = Fn27955(m, d)
	a = m.M
	D = at + d
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D-1))))
	if au != 47 {
		goto A
	}
B:
	aw = Fn12516(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aw
e:
	t = l4 | R
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 707
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 708
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u != 0 {
		goto C
	}
D:
	E = l4 | (U<<3|V<<4|S<<1)&254
	if T != 0 {
		goto E
	}
	F = E | 256
F:
	G = t & 1
	e = F | G
	if b == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ay != 0 {
		goto G
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e & f
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e & 133921791
	H = int32(uint32(e) >> (uint(f) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H & f
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = int32(uint32(e)>>7) & f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = int32(uint32(e)>>4) & f
	I = 8
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = H&6 | int32(uint32(e)>>24)&I
	J = e ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = int32(uint32(J)>>12) & f
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = int32(uint32(J)>>(uint(I)%32)) & f
g:
	if G != 0 {
		goto H
	}
	L = 0
I:
	aA = Fn12302(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if (base.B2i32(aC != 0)|t)&1 != 0 {
		goto J
	}
	Fn12417(m, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	k = -1
b:
	Fn12355(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	l = k
c:
	m.G0 = d + 4112
	return l
i:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P-12)))
	n = Q
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if v != 0 {
		h = v
		goto m
	}
	goto l
n:
	W = Fn27955(m, l2)
	a = m.M
	if W != l3 {
		goto K
	}
	x = Fn1154(m, l2, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if x == 0 {
		goto L
	}
	c = Fn12356(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if c == 0 {
		p = 0
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aa != 0 {
		goto M
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	ac = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = ac & 8087648
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = i
	y = 1
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = y
N:
	o = Fn12345(m, c, x, 0, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if o != 0 {
		goto O
	}
P:
	Fn12355(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	p = 0
h:
	b = p
	goto r
K:
	w = 0
	Fn9533(m, 1, 8540414, w)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		l = w
		goto c
	}
a:
	return 0
L:
	l = 0
	goto c
M:
	if c == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = ab&6889572 | 0
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 0
Q:
	goto N
O:
	ae = Fn12245(m, c, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 0 <= ae {
		p = c
		goto h
	}
	Fn12343(m, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto P
o:
	ak = Fn12245(m, j, q)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if 0 <= ak {
		z = j
		goto q
	}
	Fn12343(m, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto p
s:
	l = 0
	goto c
t:
	Fn12339(m, b, l5)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto u
v:
	A = Fn27951(m, r)
	a = m.M
	if A != 0 {
		B = A
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 48
	s = 0
	goto f
w:
	*(*int32)(unsafe.Add(a, _consts[18])) = 68
	s = 0
	goto f
y:
	ar = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[ar].(func(*base.Module, int32))(m, C)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto z
A:
	av = 47
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(av)
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(u)+84)) = 707
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 708
	goto D
E:
	F = E
	goto F
G:
	Fn12687(m, b, e)
	a = m.M
	goto g
H:
	az = 25636284
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = K | 2
	L = K
	goto I
J:
	if t&1 != 0 {
		goto R
	}
S:
	if g == 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if aD != 0 {
		k = g
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if N == 0 {
		k = g
		goto b
	}
	aE = Fn12622(m, N)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = aE
	k = g
	goto b
R:
	*(*int32)(unsafe.Add(a, _consts[20])) = L
	goto S
T:
	k = 0
	goto b
}
func Fn1631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, e, p, X, y, d, q, c, r, l, n, z, A, B, Y, C int32
	var D, Z, b, aa, E, f, g, ab, F, ac, ad, G, s, ae, h, i int32
	var af, H, ag, ah, ai, I, J, K, aj, ak, L, al, N, O, P, t int32
	var am, o, an, ao, ap, aq, u, v, Q, ar, w, as, at, au, av, aw int32
	var R, S, ax, x, ay, j, k, az, T, aA, aB, aC, aD, U, V int32
	var aE float64
	_ = av
	W = m.G0
	e = W - 32
	m.G0 = e
	if l1 != 0 {
		goto f
	}
	V = 0
g:
	m.G0 = e + 32
	return V
f:
	p = Fn9488(m, l1, 16, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = p + l1<<4
	q = y
	r = y - 16
	d = q
	c = r
h:
	l = 0
	if l0 == l {
		b = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n <= 0 {
		b = l
		goto c
	}
	z = 1
	A = n - z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != z {
		goto i
	}
	C = l
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	D = B + A<<2
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	b = Z
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aa - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	}
	x = Fn13171(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = Fn27955(m, x)
	a = m.M
	k = Fn9485(m, j&-8+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	T = k + 16
	if j != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(j+T))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 262
	aB = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[aB].(func(*base.Module, int32))(m, x)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	Fn13165(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	U = c - 16
	if uint32(p) <= uint32(U) {
		q = c
		r = U
		d = q
		c = r
		goto h
	}
	V = p
	goto g
a:
	return 0
k:
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
m:
	aE = *(*float64)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(c))) = aE
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 5
	goto b
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != 0 {
		goto s
	}
	G = 2
t:
	*(*int32)(unsafe.Add(a, uint32(d-8))) = G
	goto b
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = Fn27955(m, E)
	a = m.M
	g = Fn9485(m, f&-8+24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	F = g + 16
	if f != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(f+F))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 262
	goto b
i:
	Y = *(*int32)(unsafe.Add(a, uint32(B+n<<2-8)))
	C = Y
	goto j
u:
	base.MemoryCopy(m, F, E, f)
	goto v
s:
	G = 3
	goto t
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if I == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J <= 0 {
		goto d
	}
	K = Fn11256(m, J)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 775
	Fn11262(m, K)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if al <= 0 {
		goto b
	}
	N = 0
	O = L
	P = N
	t = N
w:
	am = *(*int32)(unsafe.Add(a, uint32(O)+8))
	o = *(*int32)(unsafe.Add(a, uint32(am+t)))
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if an == 18 {
		goto x
	}
	Fn1655(m, o, e+16, l3, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
y:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = Fn11301(m, au, e+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	R = P + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if R < ax {
		O = S
		P = R
		t = t + 4
		goto w
	}
	goto b
q:
	s = Fn13171(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = Fn27955(m, s)
	a = m.M
	i = Fn9485(m, h&-8+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	H = i + 16
	if h != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(h+H))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 262
	ah = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[ah].(func(*base.Module, int32))(m, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
z:
	base.MemoryCopy(m, H, s, h)
	goto A
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23159960
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 7
	goto b
x:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn1655(m, ao, e, l3, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	u = aq - 16
	v = 0
	if u == v {
		w = v
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if Q == 0 {
		w = v
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	w = ar
e:
	Fn1554(m, w, o, e+16, u)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto y
o:
	base.MemoryCopy(m, T, x, j)
	goto p
}
func Fn1651(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, u, Q, v, R, g, S, h, T, w, x, U, y, i, V int32
	var W, X, c, j, Y, z, A, Z, B, k, aa, ab, ac, e, C, ad int32
	var ae, n, D, E, af, ag, ah, ai, F, aj, o, ak, f, G, l, al int32
	var p, q, am, r, H, an, I, ao, d, ap, aq, J, ar, s, as, t int32
	var at, au, av, aw, K, ax, L, N, ay int32
	var az, aA, aB, aC, O int64
	_ = au
	P = m.G0
	b = P - 80
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if Q != 3 {
		goto i
	}
	h = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T != 6 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if y != 0 {
		i = y
		goto c
	}
	c = 0
k:
	j = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y != 6 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B != 0 {
		k = B
		goto d
	}
	e = 0
m:
	C = l0 + 80
	ad = Fn9627(m, C, b+32, b+12, b+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ag != 20 {
		goto e
	}
	az = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int64)(unsafe.Add(a, uint32(c+24)))
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(c+32))))
	if az^8083731784194618472|(aA^8660268587445809256)|(aB^1752457584) != 0 {
		goto e
	}
	Fn9622(m, b+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn9533(m, 1, 9065058, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
i:
	v = 3
	Fn9524(m, v, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto b
	}
a:
	return
f:
	Fn9525(m, 9, N, 0, 16, L)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
c:
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	W = Fn27955(m, i+16)
	a = m.M
	if V == W {
		c = i
		goto k
	}
	Fn9525(m, 9, 1, 0, 16, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
j:
	w = 1
	x = Fn9542(m, h, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if x != 0 {
		i = x
		goto c
	}
	L = h
	N = w
	goto f
d:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ab = Fn27955(m, k+16)
	a = m.M
	if aa == ab {
		e = k
		goto m
	}
	Fn9525(m, 9, 2, 0, 16, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
l:
	z = 2
	A = Fn9542(m, j, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if A == 0 {
		L = j
		N = z
		goto f
	}
	k = A
	goto d
n:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto o
	}
	D = 9
p:
	if n != 0 {
		goto q
	}
	E = 12
r:
	Fn9525(m, D, 3, n, E, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
o:
	D = 2
	goto p
q:
	E = 0
	goto r
e:
	F = 16
	aj = *(*int32)(unsafe.Add(a, uint32(u-F)))
	o = b + 12
	ak = m.G0
	f = ak - F
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G == 0 {
		goto g
	}
	l = e + 16
	al = Fn27955(m, l)
	a = m.M
	if al != G {
		goto g
	}
	if l == 0 {
		goto s
	}
	p = 1
	q = Fn12257(m, l, -1, p)
	a = m.M
	if q == 0 {
		r = p
		goto h
	}
	if l == q {
		r = p
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = base.B2i32(am&255 != 0)
h:
	H = r
t:
	if H == 0 {
		goto u
	}
g:
	Fn9533(m, 2, 8826132, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	K = -1
v:
	m.G0 = f + 16
	if K == 0 {
		goto b
	}
	Fn9622(m, b+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
u:
	I = Fn1629(m, u-40, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = Fn9459(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	aC = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aC
	O = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(d))) = O
	if base.I32_wrap_i64(O) == 25637016 {
		goto w
	}
x:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto y
	}
z:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if t != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	au = Fn11285(m, I, e, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn1652(m, aj, c, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = 2
	K = 0
	goto v
s:
	H = -1
	goto t
w:
	J = Fn9469(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.MemoryCopy(m, J, int32(25637016), int32(156))
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	goto x
y:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
	goto z
A:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
	goto B
}
func Fn2216(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, x, c, j, g, y, q, k, e, z, h, af, ag, ah, A, ai int32
	var B, r, aj, C, D, s, ak, E, F, G, t, H, I, J, K, L int32
	var N, O, i, P, b, l, Q, n, o, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, f, p, d, u, v, w int32
	var ad int64
	ae = m.G0
	x = 16
	c = ae - x
	m.G0 = c
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l1 + x
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = z & 15
	switch h - 1 {
	case 0, 1, 2, 3:
		goto d
	case 4, 5, 6, 7:
		goto e
	case 8, 9, 10, 11:
		goto f
	case 12, 13, 14:
		goto g
	default:
		H = y
		I = q
		J = k
		K = g
	}
h:
	L = j ^ J
	N = j ^ I
	O = j ^ K
	i = L + N + O + (H ^ j)
	P = i + N
	b = 16
	l = -2048144789
	Q = (int32(uint32(P)>>(uint(b)%32)) ^ P) * l
	n = 13
	o = -1028477387
	R = (int32(uint32(Q)>>(uint(n)%32)) ^ Q) * o
	S = int32(uint32(R)>>(uint(b)%32)) ^ R
	T = (int32(uint32(i)>>(uint(b)%32)) ^ i) * l
	U = (int32(uint32(T)>>(uint(n)%32)) ^ T) * o
	V = L + i
	W = (int32(uint32(V)>>(uint(b)%32)) ^ V) * l
	X = (int32(uint32(W)>>(uint(n)%32)) ^ W) * o
	Y = int32(uint32(X)>>(uint(b)%32)) ^ X
	Z = i + O
	aa = (int32(uint32(Z)>>(uint(b)%32)) ^ Z) * l
	ab = (int32(uint32(aa)>>(uint(n)%32)) ^ aa) * o
	ac = int32(uint32(ab)>>(uint(b)%32)) ^ ab
	f = S + (int32(uint32(U)>>(uint(b)%32)) ^ U) + Y + ac
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + ac
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y + f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f + S
	p = -16711936
	d = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((f^base.I32_rotr(f, b))&p)>>(uint(d)%32)) ^ base.I32_rotr(f, d)
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32((u^base.I32_rotr(u, b))&p)>>(uint(d)%32)) ^ base.I32_rotr(u, d)
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32((v^base.I32_rotr(v, b))&p)>>(uint(d)%32)) ^ base.I32_rotr(v, d)
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((w^base.I32_rotr(w, b))&p)>>(uint(d)%32)) ^ base.I32_rotr(w, d)
	m.G0 = c + b
	return
a:
	H = y ^ (t*-888307712|int32(uint32(t*597399067)>>17))*-1425107063
	I = E
	J = F
	K = G
	goto h
b:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	E = q ^ (s*-1752629248|int32(uint32(s*-1425107063)>>16))*951274213
	F = C
	G = D
	t = ak
	goto a
c:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = k ^ (r*-1781923840|int32(uint32(r*951274213)>>15))*-1578923117
	D = B
	s = aj
	goto b
g:
	A = int32(uint32(z) >> (uint(128-h<<3) % 32))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = (int32(uint32(A*-1578923117)>>14)|A*776732672)*597399067 ^ g
	r = ai
	goto c
f:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = g
	r = int32(uint32(ah) >> (uint(96-h<<3) % 32))
	goto c
e:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = k
	D = g
	s = int32(uint32(ag) >> (uint(64-h<<3) % 32))
	goto b
d:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	E = q
	F = k
	G = g
	t = int32(uint32(af) >> (uint(32-h<<3) % 32))
	goto a
}
func Fn2242(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, r, f, d, s, e, t, u, h, v, w, i, g, x, j int32
	var y, z, n, A, k, B, o, F, l, p, q, C, D, G, H, I int32
	var b, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap int32
	E = m.G0
	c = E - 16
	m.G0 = c
	r = 56
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = int32(uint32(f)>>3) & 63
	if uint32(d) < uint32(r) {
		s = r
	} else {
		s = 120
	}
	e = s - d
	t = e << 3
	u = t + f
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = u
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = h + int32(uint32(e)>>29) + base.B2i32(uint32(u) < uint32(t))
	v = 16
	w = -16711936
	i = 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((f^base.I32_rotr(f, v))&w)>>(uint(i)%32)) ^ base.I32_rotr(f, i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((h^base.I32_rotr(h, v))&w)>>(uint(i)%32)) ^ base.I32_rotr(h, i)
	g = 64 - d
	if uint32(g) <= uint32(e) {
		x = l1 + 40
		if g != 0 {
			base.MemoryCopy(m, x+d, int32(20766656), g)
		} else {
		}
		Fn2239(m, l1, x)
		a = m.M
		if uint32(d^127) < uint32(e) {
			j = g
			for {
				Fn2239(m, l1, j+20766656)
				a = m.M
				y = j - -64
				if uint32(j+127) < uint32(e) {
					j = y
					continue
				}
				break
				break
			}
			z = y
		} else {
			z = g
		}
		n = z
		A = 0
	} else {
		n = 0
		A = d
	}
	k = l1 + 40
	B = e - n
	if B != 0 {
		base.MemoryCopy(m, A+k, n+20766656, B)
	} else {
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = o - -64
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = F + base.B2i32(4294967231 < uint32(o))
	l = int32(uint32(o)>>3) & 63
	if 56 <= uint32(l) {
		p = 64 - l
		if p != 0 {
			base.MemoryCopy(m, l+k, c+8, p)
		} else {
		}
		Fn2239(m, l1, k)
		a = m.M
		q = p
		C = 0
	} else {
		q = 0
		C = l
	}
	D = 8 - q
	if D != 0 {
		base.MemoryCopy(m, C+k, c+8+q, D)
	} else {
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 8
	J = int32(uint32(I) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(L)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = int32(uint32(O) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = int32(uint32(T) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(W)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = int32(uint32(Y) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = int32(uint32(ad) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = int32(uint32(ai) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(al)
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = int32(uint32(an) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ap)
	base.MemoryFill(m, l1, int32(0), int32(104))
	m.G0 = c + 16
	return
}
func Fn2246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, e, A, f, B, g, h, C, j, D, E, w, F, k, G, l int32
	var x, H, y, I, n, d, J, o, K, L, i, N, O int32
	var b, P, Q, p, q, r, s, t, u, v, c, z, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae int64
	R = m.G0
	e = R - 16
	m.G0 = e
	A = 112
	b = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	f = int32(uint32(base.I32_wrap_i64(b))>>3) & 127
	if uint32(f) < uint32(A) {
		B = A
	} else {
		B = 240
	}
	g = B - f
	P = base.I64_extend_i32_u(g) << 3
	Q = P + b
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = Q
	p = 56
	q = 65280
	r = 40
	s = 16711680
	t = 24
	u = 4278190080
	v = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b<<(uint(p)%64) | b&q<<(uint(r)%64) | (b&s<<(uint(t)%64) | b&u<<(uint(v)%64)) | (int64(uint64(b)>>(uint(v)%64))&u | int64(uint64(b)>>(uint(t)%64))&s | (int64(uint64(b)>>(uint(r)%64))&q | int64(uint64(b)>>(uint(p)%64))))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(e))) = c<<(uint(p)%64) | c&q<<(uint(r)%64) | (c&s<<(uint(t)%64) | c&u<<(uint(v)%64)) | (int64(uint64(c)>>(uint(v)%64))&u | int64(uint64(c)>>(uint(t)%64))&s | (int64(uint64(c)>>(uint(r)%64))&q | int64(uint64(c)>>(uint(p)%64))))
	if uint64(Q) < uint64(P) {
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = c + 1
	} else {
	}
	h = 128 - f
	if uint32(h) <= uint32(g) {
		C = l1 + 80
		if h != 0 {
			base.MemoryCopy(m, C+f, int32(20766656), h)
		} else {
		}
		Fn2245(m, l1, C)
		a = m.M
		if uint32(f^255) < uint32(g) {
			j = h
			for {
				Fn2245(m, l1, j+20766656)
				a = m.M
				D = j + 128
				if uint32(j+255) < uint32(g) {
					j = D
					continue
				}
				break
				break
			}
			E = D
		} else {
			E = h
		}
		w = E
		F = 0
	} else {
		w = 0
		F = f
	}
	k = l1 + 80
	G = g - w
	if G != 0 {
		base.MemoryCopy(m, F+k, w+20766656, G)
	} else {
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = z + 128
	l = int32(uint32(base.I32_wrap_i64(z))>>3) & 127
	if 18446744073709551488 <= uint64(z) {
		S = *(*int64)(unsafe.Add(a, uint32(l1)+72))
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = S + 1
	} else {
	}
	if 112 <= uint32(l) {
		x = 128 - l
		if x != 0 {
			base.MemoryCopy(m, l+k, e, x)
		} else {
		}
		Fn2245(m, l1, k)
		a = m.M
		H = 0
		y = x
	} else {
		H = l
		y = 0
	}
	I = 16 - y
	if I != 0 {
		base.MemoryCopy(m, H+k, y+e, I)
	} else {
	}
	n = -48
	for {
		d = l0 + n
		J = 48
		o = l1 + n
		K = 55
		T = int64(*(*uint8)(unsafe.Add(a, uint32(o+K))))
		*(*uint8)(unsafe.Add(a, uint32(d+J))) = uint8(T)
		L = 54
		U = int64(*(*uint16)(unsafe.Add(a, uint32(o+L))))
		*(*uint8)(unsafe.Add(a, uint32(d+49))) = uint8(U)
		i = o + J
		V = *(*int64)(unsafe.Add(a, uint32(i)))
		W = int64(uint64(V) >> 40)
		*(*uint8)(unsafe.Add(a, uint32(d+50))) = uint8(W)
		N = 52
		X = int64(*(*uint32)(unsafe.Add(a, uint32(o+N))))
		*(*uint8)(unsafe.Add(a, uint32(d+51))) = uint8(X)
		Y = *(*int64)(unsafe.Add(a, uint32(i)))
		Z = int64(uint64(Y) >> 24)
		*(*uint8)(unsafe.Add(a, uint32(d+N))) = uint8(Z)
		aa = *(*int64)(unsafe.Add(a, uint32(i)))
		ab = int64(uint64(aa) >> 16)
		*(*uint8)(unsafe.Add(a, uint32(d+53))) = uint8(ab)
		ac = *(*int64)(unsafe.Add(a, uint32(i)))
		ad = int64(uint64(ac) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(d+L))) = uint8(ad)
		ae = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*uint8)(unsafe.Add(a, uint32(d+K))) = uint8(ae)
		O = n + 8
		if O != 0 {
			n = O
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(208))
	m.G0 = e + 16
	return
}
func Fn2250(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, e, A, f, B, g, h, C, j, D, E, w, F, k, G, l int32
	var x, H, y, I, n, d, J, o, K, L, i, N, O int32
	var b, P, Q, p, q, r, s, t, u, v, c, z, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae int64
	R = m.G0
	e = R - 16
	m.G0 = e
	A = 112
	b = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	f = int32(uint32(base.I32_wrap_i64(b))>>3) & 127
	if uint32(f) < uint32(A) {
		B = A
	} else {
		B = 240
	}
	g = B - f
	P = base.I64_extend_i32_u(g) << 3
	Q = P + b
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = Q
	p = 56
	q = 65280
	r = 40
	s = 16711680
	t = 24
	u = 4278190080
	v = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b<<(uint(p)%64) | b&q<<(uint(r)%64) | (b&s<<(uint(t)%64) | b&u<<(uint(v)%64)) | (int64(uint64(b)>>(uint(v)%64))&u | int64(uint64(b)>>(uint(t)%64))&s | (int64(uint64(b)>>(uint(r)%64))&q | int64(uint64(b)>>(uint(p)%64))))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(e))) = c<<(uint(p)%64) | c&q<<(uint(r)%64) | (c&s<<(uint(t)%64) | c&u<<(uint(v)%64)) | (int64(uint64(c)>>(uint(v)%64))&u | int64(uint64(c)>>(uint(t)%64))&s | (int64(uint64(c)>>(uint(r)%64))&q | int64(uint64(c)>>(uint(p)%64))))
	if uint64(Q) < uint64(P) {
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = c + 1
	} else {
	}
	h = 128 - f
	if uint32(h) <= uint32(g) {
		C = l1 + 80
		if h != 0 {
			base.MemoryCopy(m, C+f, int32(20766656), h)
		} else {
		}
		Fn2245(m, l1, C)
		a = m.M
		if uint32(f^255) < uint32(g) {
			j = h
			for {
				Fn2245(m, l1, j+20766656)
				a = m.M
				D = j + 128
				if uint32(j+255) < uint32(g) {
					j = D
					continue
				}
				break
				break
			}
			E = D
		} else {
			E = h
		}
		w = E
		F = 0
	} else {
		w = 0
		F = f
	}
	k = l1 + 80
	G = g - w
	if G != 0 {
		base.MemoryCopy(m, F+k, w+20766656, G)
	} else {
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = z + 128
	l = int32(uint32(base.I32_wrap_i64(z))>>3) & 127
	if 18446744073709551488 <= uint64(z) {
		S = *(*int64)(unsafe.Add(a, uint32(l1)+72))
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = S + 1
	} else {
	}
	if 112 <= uint32(l) {
		x = 128 - l
		if x != 0 {
			base.MemoryCopy(m, l+k, e, x)
		} else {
		}
		Fn2245(m, l1, k)
		a = m.M
		H = 0
		y = x
	} else {
		H = l
		y = 0
	}
	I = 16 - y
	if I != 0 {
		base.MemoryCopy(m, H+k, y+e, I)
	} else {
	}
	n = -64
	for {
		d = l0 + n
		J = -64
		o = l1 + n
		K = 71
		T = int64(*(*uint8)(unsafe.Add(a, uint32(o+K))))
		*(*uint8)(unsafe.Add(a, uint32(d-J))) = uint8(T)
		L = 70
		U = int64(*(*uint16)(unsafe.Add(a, uint32(o+L))))
		*(*uint8)(unsafe.Add(a, uint32(d+65))) = uint8(U)
		i = o - J
		V = *(*int64)(unsafe.Add(a, uint32(i)))
		W = int64(uint64(V) >> 40)
		*(*uint8)(unsafe.Add(a, uint32(d+66))) = uint8(W)
		N = 68
		X = int64(*(*uint32)(unsafe.Add(a, uint32(o+N))))
		*(*uint8)(unsafe.Add(a, uint32(d+67))) = uint8(X)
		Y = *(*int64)(unsafe.Add(a, uint32(i)))
		Z = int64(uint64(Y) >> 24)
		*(*uint8)(unsafe.Add(a, uint32(d+N))) = uint8(Z)
		aa = *(*int64)(unsafe.Add(a, uint32(i)))
		ab = int64(uint64(aa) >> 16)
		*(*uint8)(unsafe.Add(a, uint32(d+69))) = uint8(ab)
		ac = *(*int64)(unsafe.Add(a, uint32(i)))
		ad = int64(uint64(ac) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(d+L))) = uint8(ad)
		ae = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*uint8)(unsafe.Add(a, uint32(d+K))) = uint8(ae)
		O = n + 8
		if O != 0 {
			n = O
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(208))
	m.G0 = e + 16
	return
}
func Fn2314(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, T, b, U, V, W, X, Y, h, d, Z, aa, c, ab, e, f int32
	var ac, i, ad, ae, af, ag, ah, v, l, w, x, j, y, g, ai, z int32
	var aj, n, ak, al, A, am, an, ao, B, ap, aq, ar, C, as, at, r int32
	var D, s, E, au, F, av, aw, G, H, ax, I, ay, az, aA, aB, o int32
	var aC, J, aD, aE, aF, aG, K, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var L, aQ, aR, aS, t, aT, aU, aV, N, aW, aX, k, aY, O, P, p int32
	var q, Q, aZ, a0, u, a1, a2, R, a3, a4 int32
	S = 0
	T = m.G0
	b = T - 32
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(S)
	V = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	W = Fn9560(m, U, 8989365, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(Y)))
	d = h - 12
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z == 0 {
		goto d
	}
	c = h - 16
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	f = Fn9485(m, e&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	i = f + 16
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.T0[af].(func(*base.Module, int32, int32))(m, i, ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h-8))))
	if ah&1 != 0 {
		goto e
	}
f:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(e+i))) = uint8(aS)
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+48))
	if aU != 0 {
		goto g
	}
	N = t
h:
	Fn9438(m, N)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if aX == 1 {
		goto i
	}
	k = Fn9488(m, e, 2, 24)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	O = e << 1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	P = k + 16
	if e != 0 {
		goto j
	}
c:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(O+P))) = uint8(a3)
	Fn9438(m, f)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
b:
	m.G0 = b + 32
	return
a:
	return
d:
	Fn9532(m, 1, 8435162, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if l != 0 {
		goto k
	}
	I = v
l:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.T0[az].(func(*base.Module, int32, int32))(m, ay, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	o = h - 4
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(J)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(J)+8))
	m.T0[aE].(func(*base.Module, int32, int32, int32))(m, aB, aC, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(K)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.T0[aI].(func(*base.Module, int32, int32, int32))(m, aG, i, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	m.T0[aM].(func(*base.Module, int32, int32))(m, i, aK)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(aP)+36))
	if L != 0 {
		goto m
	}
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn9438(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto f
k:
	w = l & 3
	x = 4
	j = h - x
	y = 0
	if uint32(x) <= uint32(l) {
		goto o
	}
	D = y
p:
	s = D
	E = w
q:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	F = au + s
	av = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aw = av ^ 106
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aw)
	G = 1
	H = E - G
	if H != 0 {
		s = s + G
		E = H
		goto q
	}
r:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	I = ax
	goto l
o:
	g = y
s:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	z = ai + g
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	n = 106
	ak = aj ^ n
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	A = al + g + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	an = am ^ n
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	B = ao + g + 2
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aq = ap ^ n
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	C = ar + g + 3
	as = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	at = as ^ n
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(at)
	r = g + 4
	if l&-4 != r {
		g = r
		goto s
	}
	if w == 0 {
		goto r
	}
	D = r
	goto p
m:
	base.MemoryFill(m, aO, int32(0), L)
	goto n
g:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(t-1))))
	N = t - aV
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
j:
	p = P
	q = i
	Q = e
t:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aZ)>>4))+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(a0)
	u = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1&15)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(p+u))) = uint8(a2)
	R = Q - u
	if R != 0 {
		p = p + 2
		q = q + u
		Q = R
		goto t
	}
	goto c
	goto c
}
func Fn3007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, Q, p, g, c, q, h, F, l, R, S, T, U, x, y, G int32
	var i, j, V, W, X, Y, H, I, f, b, d, k, e, J, n, K int32
	var r, z, L, s, t, A, B, C, Z, aa, u, D, E, N, O, v int32
	var P, ab, w int32
	o = 0
	Q = m.G0
	p = Q - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l2
	g = l1
	c = l1
	q = o
	h = l2
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if F != 37 {
		goto k
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(l) <= 82 {
		goto l
	}
	if l != 83 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	x = h + 4
	y = U + (c - g)
e:
	G = c + 2
	g = G
	c = G
	q = q + y
	h = x
	goto d
b:
	m.G0 = p + 16
	return w
c:
	if i == -1 {
		w = o
		goto b
	}
	j = Fn2946(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if j == 0 {
		w = o
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = Fn2990(m, j, W, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	if X == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l2
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	f = i + I
	b = I
	d = l1
	k = l2
	e = l1
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if J != 37 {
		goto o
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(n) <= 82 {
		goto p
	}
	if n != 83 {
		goto q
	}
	t = d - e
	if uint32(f-b) < uint32(t) {
		goto a
	}
	if t != 0 {
		goto r
	}
s:
	A = b + t
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(f-A) < uint32(C) {
		goto a
	}
	if C != 0 {
		goto t
	}
u:
	aa = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = k + 4
	E = A + aa
h:
	N = d + 2
	b = E
	d = N
	k = D
	e = N
	goto g
v:
	i = c - g + q
	goto c
w:
	i = -1
	goto c
k:
	if F == 0 {
		goto v
	}
	c = c + 1
	goto d
i:
	goto w
x:
	x = h
	y = c - g + 1
	goto e
l:
	if l == 37 {
		goto x
	}
	if l != 0 {
		goto i
	}
	i = c - g + q + 1
	goto c
m:
	if l != 115 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = Fn27955(m, R)
	a = m.M
	x = h + 4
	y = S + (c - g)
	goto e
f:
	return 0
n:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H - 1
y:
	w = o
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	w = j
	goto b
j:
	if v != 0 {
		goto z
	}
A:
	P = b + v
	if 0 < f-P {
		goto B
	}
C:
	goto a
D:
	O = d - e
	if uint32(f-b) < uint32(O) {
		goto a
	}
	v = O
	goto j
o:
	if J == 0 {
		goto D
	}
	d = d + 1
	goto g
E:
	u = d - e + 1
	if uint32(f-b) < uint32(u) {
		goto a
	}
	if u != 0 {
		goto F
	}
G:
	D = k
	E = b + u
	goto h
p:
	if n == 37 {
		goto E
	}
	if n != 0 {
		goto a
	}
	K = d - e + 1
	if uint32(K) <= uint32(f-b) {
		v = K
		goto j
	}
	goto a
q:
	if n != 115 {
		goto a
	}
	r = d - e
	if uint32(f-b) < uint32(r) {
		goto a
	}
	if r != 0 {
		goto H
	}
I:
	z = b + r
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	s = Fn27955(m, L)
	a = m.M
	if uint32(f-z) < uint32(s) {
		goto a
	}
	if s != 0 {
		goto J
	}
K:
	D = k + 4
	E = s + z
	goto h
H:
	base.MemoryCopy(m, b, e, r)
	goto I
J:
	base.MemoryCopy(m, z, L, s)
	goto K
r:
	base.MemoryCopy(m, b, e, t)
	goto s
t:
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	base.MemoryCopy(m, A, Z, C)
	goto u
F:
	base.MemoryCopy(m, b, e, u)
	goto G
z:
	base.MemoryCopy(m, b, e, v)
	goto A
B:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ab)
	goto C
}
func Fn3611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, ah, b, z, A, ai, B, g, C, D, E, aj, ak, F, G, H int32
	var I, al, am, d, an, ao, e, ap, aq, c, ar, as, at, au, av, aw int32
	var f, ax, J, K, L, i, j, N, ay, O, az, P, k, Q, l, n int32
	var R, S, T, o, p, U, aA, V, aB, W, q, X, r, Y, aC, s int32
	var t, Z, aa, u, v, ab, aD, ac, aE, ad, w, ae, x, af, aF, ag int32
	var h, aG int32
	y = 0
	ah = m.G0
	b = ah - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(z) {
		goto k
	}
	if z == 0 {
		goto c
	}
	g = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C != 6 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	f = D
m:
	if f == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if J != 4 {
		s = f
		t = J
		goto d
	}
	K = f + 16
	L = 8817096
	if K == L {
		goto o
	}
	i = K
	j = L
	N = 4
p:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[24]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[24]))))
	if O == P {
		goto q
	}
	l = O - P
e:
	if l == 0 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R != 4 {
		s = n
		t = R
		goto d
	}
	S = n + 16
	T = 8750993
	if S == T {
		goto s
	}
	o = S
	p = T
	U = 4
t:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[24]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[24]))))
	if V == W {
		goto u
	}
	r = V - W
f:
	if r == 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	s = Y
	t = aC
d:
	if t != 6 {
		goto g
	}
	Z = s + 16
	aa = 8392822
	if Z == aa {
		goto w
	}
	u = Z
	v = aa
	ab = 6
x:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[24]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[24]))))
	if ac == ad {
		goto y
	}
	x = ac - ad
h:
	if x != 0 {
		goto g
	}
	af = 3
	*(*int32)(unsafe.Add(a, _consts[25])) = af
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = af
a:
	m.G0 = b + 16
	return
v:
	*(*int32)(unsafe.Add(a, _consts[25])) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
i:
	if base.B2i32(h&2095104 != 55296)&base.B2i32(uint32(h) <= 1114111) == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = h
	*(*int32)(unsafe.Add(a, _consts[25])) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	h = ag
	goto i
B:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = aw
	goto m
c:
	am = *(*int32)(unsafe.Add(a, _consts[25]))
	switch am {
	case 0:
		goto C
	default:
	case 2:
		goto D
	case 3:
		goto E
	}
	av = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	goto a
j:
	Fn9525(m, F, H, 0, I, G)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
k:
	A = 1
	Fn9524(m, 0, A)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		B = 0
		F = A
		G = B
		H = y
		I = B
		goto j
	}
b:
	return
F:
	E = 1
	aj = Fn9555(m, g, b+12, b+8, E)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto B
	}
	F = 9
	G = g
	H = E
	I = 29
	goto j
l:
	switch C - 1 {
	case 0:
		goto c
	default:
		goto F
	case 3:
		goto A
	}
E:
	c = Fn9459(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	at = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at
	au = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(au)
	goto a
D:
	e = Fn9459(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1735290732
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto a
C:
	d = Fn9459(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1701736302
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto a
n:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = ax
	goto i
o:
	l = 0
	goto e
G:
	l = 0
	goto e
q:
	k = 1
	Q = N - k
	if Q != 0 {
		i = i + k
		j = j + k
		N = Q
		goto p
	}
	goto G
r:
	*(*int32)(unsafe.Add(a, _consts[25])) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
s:
	r = 0
	goto f
H:
	r = 0
	goto f
u:
	q = 1
	X = U - q
	if X != 0 {
		o = o + q
		p = p + q
		U = X
		goto t
	}
	goto H
g:
	Fn9533(m, 1, 8457272, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
w:
	x = 0
	goto h
I:
	x = 0
	goto h
y:
	w = 1
	ae = ab - w
	if ae != 0 {
		u = u + w
		v = v + w
		ab = ae
		goto x
	}
	goto I
z:
	Fn9533(m, 1, 8457247, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, C, b, l, D, E, F, n, G, H, c, g, I, o, J, K int32
	var L, N, h, i, p, j, e, O, P, q, Q, R, S, r, T, U int32
	var V, s, W, X, d, Y, t, Z, aa, ab, u, ac, ad, ae, af, v int32
	var ag, ah, ai, w, aj, ak, al, am, x, an, ao, ap, aq, f, y, z int32
	var ar, as, at, A, au, B, av, aw int32
	_, _, _, _, _, _, _, _, _ = J, Q, T, W, Z, ac, ag, aj, an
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
	E = Fn9560(m, D, 9287377, b)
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
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if L == 1 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	switch h {
	case 0:
		i = g
		goto d
	case 1:
		goto g
	case 2, 3:
		e = h
		goto h
	default:
	}
	if h != 9021976 {
		goto i
	}
	i = g
d:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(i)+228)))
	if p&64 != 0 {
		goto j
	}
	if p&32 == 0 {
		goto k
	}
	j = 3
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	e = j
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	if O == 0 {
		goto m
	}
n:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+168))
	f = aq & 15728640
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y)+228)))
	ar = z | 128
	*(*uint16)(unsafe.Add(a, uint32(y)+228)) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = Fn4746(m, as, e, at, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(B)+228)))
	aw = av&65407 | z&128
	*(*uint16)(unsafe.Add(a, uint32(B)+228)) = uint16(aw)
	if A != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
b:
	m.G0 = b + 48
	return
a:
	return
e:
	I = *(*int32)(unsafe.Add(a, _consts[29]))
	o = 0
	J = Fn10001(m, I, o, 8490495, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d <= 8191 {
		goto p
	}
	if d == 8192 {
		goto q
	}
	if d == 9021976 {
		goto n
	}
r:
	ab = *(*int32)(unsafe.Add(a, _consts[29]))
	u = 0
	ac = Fn10001(m, ab, u, 9189839, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
i:
	V = *(*int32)(unsafe.Add(a, _consts[29]))
	s = 0
	W = Fn10001(m, V, s, 9064710, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
g:
	S = *(*int32)(unsafe.Add(a, _consts[30]))
	r = 0
	T = Fn10001(m, S, r, 9064783, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
k:
	P = *(*int32)(unsafe.Add(a, _consts[30]))
	q = 0
	Q = Fn10001(m, P, q, 9064783, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	i = N
	goto d
j:
	j = 2
	goto l
q:
	if e == 3 {
		goto s
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if al != 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, _consts[29]))
	x = 0
	an = Fn10001(m, am, x, 8727595, x)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
u:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if ae != 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, _consts[29]))
	v = 0
	ag = Fn10001(m, af, v, 8727453, v)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
p:
	if d == 0 {
		f = d
		goto c
	}
	if d != 4096 {
		goto r
	}
	if e != 3 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, _consts[29]))
	t = 0
	Z = Fn10001(m, Y, t, 8667029, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
v:
	f = 1048576
	goto c
s:
	ai = *(*int32)(unsafe.Add(a, _consts[29]))
	w = 0
	aj = Fn10001(m, ai, w, 8667125, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
t:
	f = 2097152
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
}
func Fn5037(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, d, L, N, b, O, P, Q, R, S, T, U, c, V, W, X int32
	var t, Y, Z, aa, u, ab, ac, v, w, e, i, ad, x, ae, y, af int32
	var ag, ah, n, z, ai, aj, ak, al, A, am, an, ao, j, ap, B, C int32
	var o, f, p, h, D, q, E, F, k, l, G, H, aq, ar, as, r int32
	var at, au, g, av, aw, I, ax, s, ay, J, az int32
	_, _ = P, an
	K = m.G0
	d = K - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L == 8 {
		goto f
	}
g:
	O = *(*int32)(unsafe.Add(a, _consts[33]))
	P = Fn9980(m, O, 8413189, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	return
i:
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	W = Fn9560(m, V, 9286871, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != -1 {
		goto j
	}
	w = -1
k:
	m.G0 = c + 32
	if w == -1 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if ad&2 != 0 {
		goto m
	}
	ai = Fn5446(m, b, i, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 <= ai {
		goto d
	}
	Fn9438(m, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	R = Fn5545(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 0 <= R {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto h
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(N-8)))
	if b != 0 {
		goto n
	}
	goto g
a:
	return
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if t != 0 {
		goto o
	}
	u = 0
	ab = Fn5471(m, b, u, d, 9096233, 9355702, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = ab
p:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = v
	w = 0
	goto k
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	Z = Fn5471(m, b, 0, d, 9096233, 8580241, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = Z
	goto p
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, i)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if A == 0 {
		goto q
	}
	if A&2 != 0 {
		goto e
	}
	j = Fn5458(m, b, d+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if j != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x != 0 {
		goto t
	}
u:
	Fn11741(m, b+136, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+140))
	n = ah
	z = ag
v:
	if e != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e + n
	goto d
t:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+144))
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(e) < uint32(ae-y) {
		n = y
		z = x
		goto v
	}
	goto u
w:
	base.MemoryCopy(m, n+z, i, e)
	goto x
q:
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = Fn5465(m, l0, l1, b, 0, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
e:
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = Fn5549(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(r))) = 3825
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(au)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if av != 10 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if J&65280 == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	goto b
r:
	B = 9121617
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if C == 0 {
		goto z
	}
	o = j + 1
	f = B
	p = 6
	h = C
A:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != D {
		k = f
		l = h
		goto c
	}
	if D == 0 {
		k = f
		l = h
		goto c
	}
	if p == 0 {
		k = f
		l = h
		goto c
	}
	q = 1
	E = f + q
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if F != 0 {
		o = o + q
		f = E
		p = p - q
		h = F
		goto A
	}
	k = E
	l = 0
c:
	G = k
	H = l
B:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	Fn9438(m, j)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if H-aq == 0 {
		goto e
	}
	goto s
z:
	G = B
	H = 0
	goto B
y:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if I&65280 == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
	goto b
}
func Fn5199(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, c, x, y, z, i, A, B, j, C, D, b, E, F, G, H int32
	var I, J, K, k, l, L, N, n, o, O, p, P, Q, R, f, q int32
	var r, g, S, s, T, U, V, W, X, d, Y, Z, aa, ab, ac, t int32
	var ad, ae, af, ag, e, ah, ai, u, aj, h, ak, v, al int32
	var am, an int64
	_ = F
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	z = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	if y == 8 {
		goto e
	}
	i = 0
f:
	A = Fn9561(m, x, i, 8701677, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if C == 8 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, _consts[33]))
	F = Fn9980(m, E, 8413189, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 32
	return
e:
	i = l0 + 16
	goto f
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	switch K - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	t = 0
	Fn8924(m, t, 2, 8726281, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	H = Fn5545(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 <= H {
		goto k
	}
	Fn5012(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto j
h:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	b = *(*int32)(unsafe.Add(a, uint32(D-8)))
	if b != 0 {
		goto n
	}
	goto i
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ah != 10 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if v&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
	goto b
p:
	Fn9438(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	ag = af | 1
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(ag)
	goto c
l:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if n&1 != 0 {
		goto c
	}
	if n&2 != 0 {
		goto q
	}
	W = Fn5446(m, b, 9350462, 15)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 0 {
		goto r
	}
	d = Fn5458(m, b, c+28)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d == 0 {
		goto s
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z != 43 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aa != 79 {
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ab == 75 {
		goto p
	}
d:
	Fn9438(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if k&1 != 0 {
		goto t
	}
	if k != 0 {
		goto c
	}
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(N)
	goto c
t:
	l = 0
	Fn8924(m, l, 1, 9288257, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	o = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if o != 0 {
		goto u
	}
v:
	Fn11741(m, b+136, 15)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	R = *(*int32)(unsafe.Add(a, uint32(b)+140))
	f = R
	q = Q
w:
	r = f + q
	am = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(r)+7)) = am
	an = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(r))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f + 15
	g = Fn5549(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	V = U | 1
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(V)
	goto c
u:
	O = *(*int32)(unsafe.Add(a, uint32(b)+144))
	p = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 15 < uint32(O-p) {
		f = p
		q = o
		goto w
	}
	goto v
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if u&65280 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
	goto b
}
func Fn5330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, c, b, L, l, N, O, P, Q, i, r, R, S, s, T, U int32
	var V, t, W, u, v, e, X, Y, w, Z, x, aa, y, ab, z, ac int32
	var ad, ae, af, n, A, ag, ah, f, B, j, ai, aj, C, ak, D, o int32
	var E, al, am, an, k, F, ao, ap, aq, p, G, ar, as, g, H, at int32
	var au, I, av, aw, ax, ay, J, K, az, aA, aB, aC, aD, aE, d int32
	var q int64
	h = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -12
	l = -1
	N = Fn9560(m, L, 9004405, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		d = l
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	i = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if i == 0 {
		d = l
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if S == i {
		goto f
	}
	s = 0
	Fn8924(m, s, 2, 9287910, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = l
b:
	m.G0 = b - -64
	return d
a:
	return 0
f:
	U = Fn27955(m, l2)
	a = m.M
	switch U - 6 {
	case 0:
		goto i
	case 1, 2, 4, 6, 9:
		goto j
	case 3:
		v = 34
		goto g
	case 5:
		goto k
	case 7, 10:
		goto l
	case 8:
		goto m
	default:
	}
	e = 2
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5322(m, c+-32, X, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	x = i + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa != 0 {
		goto n
	}
	y = w
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ab != 0 {
		goto p
	}
	z = 0
q:
	ac = Fn27955(m, l2)
	a = m.M
	Fn5440(m, c+-48, Z+(y+x+z), l2, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn5476(m, c+-48, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(af)))
	A = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if A != 0 {
		goto r
	}
s:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == 0 {
		goto e
	}
	Fn5441(m, c+-48, 9038223, 7)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p = *(*int32)(unsafe.Add(a, uint32(aq)))
	G = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if G == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	as = *(*int32)(unsafe.Add(a, uint32(p)+16))
	g = as
	H = G
t:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	switch at {
	case 0:
		goto h
	default:
		I = g
	case 10:
		goto u
	}
v:
	av = Fn5331(m, c+-48, I)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != -1 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = -1
	goto b
g:
	e = v
	goto c
k:
	W = Fn27956(m, l2, 9106707, 11)
	a = m.M
	if W != 0 {
		goto w
	}
	u = 31
x:
	v = u
	goto g
j:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	e = 16
	goto c
l:
	e = 18
	goto c
i:
	V = Fn27956(m, l2, 9114367, 6)
	a = m.M
	if V != 0 {
		goto y
	}
	t = 30
z:
	e = t
	goto c
y:
	t = 66
	goto z
w:
	u = 16
	goto x
n:
	y = x
	goto o
p:
	z = 2
	goto q
r:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+16))
	f = ah
	B = A
	j = w
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	switch ai {
	case 0:
		k = j
		goto d
	default:
		C = f
	case 10:
		goto B
	}
C:
	Fn5482(m, c+-48, C, l1, l5)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if l5 == 0 {
		k = j
		goto d
	}
	D = j & 65535
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	if D == 0 {
		k = o
		goto d
	}
	if D == o&65535 {
		k = o
		goto d
	}
	E = 0
	Fn8924(m, E, 2, 8454684, E)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = -1
	goto b
d:
	F = B - 1
	if F != 0 {
		f = f + (ag<<1&8 ^ 24)
		B = F
		j = k
		goto A
	}
	goto s
B:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	C = aj + 8
	goto C
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if K != 0 {
		goto D
	}
E:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if aB&1 != 0 {
		goto F
	}
G:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aE
	d = 0
	goto b
h:
	J = H - 1
	if J != 0 {
		g = g + (ar<<1&8 ^ 24)
		H = J
		goto t
	}
	goto e
u:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	I = au + 8
	goto v
D:
	Fn5441(m, c+-48, 9104894, 9)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn5479(m, c+-48, K)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto E
F:
	Fn5441(m, c+-48, 9049380, 10)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = -559038242
	goto G
}
func Fn5369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, aF, b, aG, n, h, f, aH, o, aI, aJ, O, P, aK, Q, p int32
	var aL, aM, R, S, aN, T, q, aO, aP, U, V, aQ, c, r, aR, aS int32
	var W, X, aT, d, s, Y, aU, aV, Z, aa, ab, t, u, ac, aW, ad int32
	var aX, ae, v, af, w, aY, ag, ah, ai, x, y, aj, aZ, ak, a0, al int32
	var z, am, A, an, a1, ao, ap, aq, B, C, ar, a2, as, a3, at, D int32
	var au, E, a4, av, aw, ax, F, G, ay, a5, az, a6, aA, H, aB, I int32
	var aC, a7, a8, a9, ba, aD, bb, bc, bd, aE, be, bf, bg, bh, bi, bj int32
	var bk, bl, J, K, i, j, k, l, bm, g int32
	var bn, L, N float64
	e = 0
	aF = m.G0
	b = aF - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(e)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if uint32(n-97) < 26 {
		goto o
	}
	h = n
p:
	if h == 66 {
		goto q
	}
	f = 4
r:
	if aG != f {
		goto s
	}
	o = l0 + 48
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aI == 6 {
		goto t
	}
	O = 1
	P = Fn9542(m, o, O)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if P == 0 {
		J = o
		K = O
		goto c
	}
	Q = P
u:
	p = l0 - -64
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aL == 6 {
		goto v
	}
	R = 2
	S = Fn9542(m, p, R)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if S == 0 {
		J = p
		K = R
		goto c
	}
	T = S
w:
	q = l0 + 80
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aO == 6 {
		goto x
	}
	U = 3
	V = Fn9542(m, q, U)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if V == 0 {
		J = q
		K = U
		goto c
	}
	c = V
y:
	r = l0 + 96
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aR == 6 {
		goto z
	}
	W = 4
	X = Fn9542(m, r, W)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if X != 0 {
		d = X
		goto f
	}
	i = r
	j = 4
	k = W
	l = 9
d:
	Fn9525(m, l, j, 0, k, i)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = b + 32
	return g
o:
	h = n & 95
	goto p
q:
	f = 5
	goto r
s:
	Fn9524(m, f, f)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		i = e
		j = e
		k = e
		l = 1
		goto d
	}
a:
	return 0
c:
	i = J
	j = K
	k = 4
	l = 9
	goto d
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = aJ
	goto u
v:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	T = aM
	goto w
x:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	c = aP
	goto y
f:
	if h != 66 {
		N = float64(0)
		goto e
	}
	s = l0 + 112
	Y = 5
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aU == Y {
		goto A
	}
	L = Fn9551(m, s, 5)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if base.F64_eq(L, L) != 0 {
		N = L
		goto e
	}
	i = s
	j = Y
	k = 20
	l = 9
	goto d
z:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	d = aS
	goto f
e:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z == 4 {
		goto B
	}
	ag = Z
C:
	if ag == 5 {
		goto D
	}
E:
	an = 0
	Fn8924(m, an, 2, 9268105, an)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	g = -1
	goto b
A:
	bn = *(*float64)(unsafe.Add(a, uint32(s)))
	N = bn
	goto e
g:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ao == 4 {
		goto F
	}
	av = ao
G:
	if av == 5 {
		goto H
	}
I:
	aC = 0
	Fn8924(m, aC, 2, 9268062, aC)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	g = -1
	goto b
B:
	aa = c + 16
	ab = 9027155
	if aa == ab {
		goto J
	}
	t = aa
	u = ab
	ac = 4
K:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[24]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[24]))))
	if ad == ae {
		goto L
	}
	w = ad - ae
h:
	if w == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = aY
	goto C
J:
	w = 0
	goto h
M:
	w = 0
	goto h
L:
	v = 1
	af = ac - v
	if af != 0 {
		t = t + v
		u = u + v
		ac = af
		goto K
	}
	goto M
D:
	ah = c + 16
	ai = 9027046
	if ah == ai {
		goto N
	}
	x = ah
	y = ai
	aj = 5
O:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[24]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[24]))))
	if ak == al {
		goto P
	}
	A = ak - al
i:
	if A == 0 {
		goto g
	}
	goto E
N:
	A = 0
	goto i
Q:
	A = 0
	goto i
P:
	z = 1
	am = aj - z
	if am != 0 {
		x = x + z
		y = y + z
		aj = am
		goto O
	}
	goto Q
j:
	a8 = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b+16, f, l2, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn5481(m, b+16, Q, l1, l5)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if l5 != 0 {
		goto R
	}
	aD = 0
S:
	Fn5481(m, b+16, T, l1, aD)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if l5 == 0 {
		goto k
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	if bc == bd {
		goto k
	}
	aE = 0
	Fn8924(m, aE, 2, 9286576, aE)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	g = -1
	goto b
F:
	ap = d + 16
	aq = 9027155
	if ap == aq {
		goto T
	}
	B = ap
	C = aq
	ar = 4
U:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[24]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[24]))))
	if as == at {
		goto V
	}
	E = as - at
l:
	if E == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = a4
	goto G
T:
	E = 0
	goto l
W:
	E = 0
	goto l
V:
	D = 1
	au = ar - D
	if au != 0 {
		B = B + D
		C = C + D
		ar = au
		goto U
	}
	goto W
H:
	aw = d + 16
	ax = 9027046
	if aw == ax {
		goto X
	}
	F = aw
	G = ax
	ay = 5
Y:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[24]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[24]))))
	if az == aA {
		goto Z
	}
	I = az - aA
m:
	if I == 0 {
		goto j
	}
	goto I
X:
	I = 0
	goto m
aa:
	I = 0
	goto m
Z:
	H = 1
	aB = ay - H
	if aB != 0 {
		F = F + H
		G = G + H
		ay = aB
		goto Y
	}
	goto aa
R:
	aD = b + 14
	goto S
k:
	Fn5479(m, b+16, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn5479(m, b+16, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if h == 66 {
		goto ab
	}
n:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bl
	g = 0
	goto b
ab:
	Fn5475(m, b+16, N)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn5399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, as, b, E, at, q, au, av, F, G, aw, H, r, ax, ay, I int32
	var J, az, K, L, N, O, l, P, aA, Q, R, e, h, f, aB, aC int32
	var g, S, T, aD, j, U, V, W, s, t, X, aE, Y, aF, Z, u int32
	var aa, v, aG, aH, aI, aJ, aK, ab, ac, ad, w, x, ae, aL, af, aM int32
	var ag, y, ah, z, aN, aO, c, d, ai, aj, ak, al, am, aP, n, k int32
	var o, an, aQ, aR, ao, aS, aT, aU, ap, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, aq, ar, A, B, C, D, a3, p int32
	i = 0
	as = m.G0
	b = as - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E&-2 != 2 {
		goto l
	}
	q = l0 + 48
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if au == 6 {
		goto m
	}
	F = 1
	G = Fn9542(m, q, F)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if G == 0 {
		aq = q
		ar = F
		goto f
	}
	H = G
n:
	r = l0 - -64
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ax == 6 {
		goto o
	}
	I = 2
	J = Fn9542(m, r, I)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if J == 0 {
		aq = r
		ar = I
		goto f
	}
	K = J
p:
	if E == 2 {
		goto c
	}
	L = l0 + 80
	N = 7
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if O != N {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	if l == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if P != 0 {
		goto r
	}
c:
	n = base.B2i32(l4 != 0)
	k = -1
	o = i
g:
	if 0 <= k {
		goto s
	}
	an = 2
t:
	Fn5440(m, b+16, o&1|an, 9008345, 4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn5481(m, b+16, H, l1, l4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if n != 0 {
		goto u
	}
	ao = 0
v:
	Fn5481(m, b+16, K, l1, ao)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if n == 0 {
		goto h
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if aT == aU {
		goto h
	}
	ap = 0
	Fn8924(m, ap, 2, 9286614, ap)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	p = -1
d:
	m.G0 = b + 32
	return p
e:
	Fn9525(m, D, C, 0, B, A)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	p = -1
	goto d
l:
	Fn9524(m, 2, 3)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		A = i
		B = 0
		C = i
		D = 1
		goto e
	}
a:
	return 0
f:
	A = aq
	B = 4
	C = ar
	D = 9
	goto e
m:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	H = av
	goto n
o:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	K = ay
	goto p
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Q = 0
	R = P
	e = aA
	h = -1
	f = i
w:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aB&4 != 0 {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g = aC
	S = e + 24
y:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if T == 0 {
		c = h
		d = f
		goto b
	}
	if g == 0 {
		c = h
		d = f
		goto b
	}
	if T == 10 {
		goto z
	}
	j = e
A:
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if U == 2 {
		goto B
	}
	ab = U
C:
	if ab != 7 {
		c = h
		d = f
		goto b
	}
	ac = g + 16
	ad = 8874730
	if ac == ad {
		goto D
	}
	w = ac
	x = ad
	ae = 7
E:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[24]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[24]))))
	if af == ag {
		goto F
	}
	z = af - ag
i:
	if z != 0 {
		c = h
		d = f
		goto b
	}
	aN = Fn11659(m, j)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = h
	d = aN
b:
	ai = R - 1
	if ai != 0 {
		Q = g
		R = ai
		e = S
		h = c
		f = d
		goto w
	}
	aj = 0
	ak = base.B2i32(l4 != aj)
	if l4 == aj {
		n = ak
		k = c
		o = d
		goto g
	}
	al = -1
	if c == al {
		n = ak
		k = c
		o = d
		goto g
	}
	am = 0
	Fn8924(m, am, 2, 8852908, am)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	p = al
	goto d
q:
	if O == 1 {
		goto c
	}
	A = L
	B = N
	C = 3
	D = 9
	goto e
x:
	g = Q
	S = e + 16
	goto y
z:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	j = aD + 8
	goto A
B:
	V = g + 16
	W = 8992615
	if V == W {
		goto G
	}
	s = V
	t = W
	X = 2
H:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[24]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[24]))))
	if Y == Z {
		goto I
	}
	v = Y - Z
j:
	if v == 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ab = aK
	goto C
G:
	v = 0
	goto j
K:
	v = 0
	goto j
I:
	u = 1
	aa = X - u
	if aa != 0 {
		s = s + u
		t = t + u
		X = aa
		goto H
	}
	goto K
J:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aG == 4 {
		goto L
	}
	aI = Fn11633(m, j, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = aI
	d = f
	goto b
L:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	c = aH
	d = f
	goto b
D:
	z = 0
	goto i
M:
	z = 0
	goto i
F:
	y = 1
	ah = ae - y
	if ah != 0 {
		w = w + y
		x = x + y
		ae = ah
		goto E
	}
	goto M
s:
	an = 4
	goto t
u:
	ao = b + 14
	goto v
h:
	if 0 <= k {
		goto N
	}
O:
	if o&1 != 0 {
		goto P
	}
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a2
	p = 0
	goto d
N:
	Fn5441(m, b+16, 9130689, 2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn5476(m, b+16, k)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto O
P:
	Fn5441(m, b+16, 9116945, 7)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn5524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, b, E, F, G, o, i, H, I, J, K, j, k, e, L int32
	var N, p, O, P, q, r, s, g, l, Q, R, h, S, T, U, t int32
	var V, W, X, Y, Z, aa, ab, u, ac, v, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, w, ao, ap, aq, ar, as, d, at, x, au, y int32
	var av, aw, ax, z, ay, A, az, aA, B, aB, n int32
	var C, D, aC int64
	_, _ = aj, ap
	f = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if l2 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	j = l1
	k = f
	e = 0
h:
	L = Fn11253(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	if 0 < j {
		goto i
	}
j:
	if l2 != 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = as
	aC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aC
l:
	n = 0
c:
	m.G0 = b - -64
	return n
b:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if at == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	y = au - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11795(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
d:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if ax == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ay - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn11795(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	B = -1
	if d == 0 {
		n = B
		goto c
	}
	Fn9438(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	n = B
	goto c
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	j = K
	k = o
	e = i
	goto h
g:
	E = Fn5451(m, l0, c+-36, c+-60)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 0 {
		d = f
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if G != 36 {
		d = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = Fn5452(m, l0, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i == 0 {
		d = f
		goto b
	}
	I = Fn5456(m, l0, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 <= I {
		goto m
	}
	d = i
	goto b
a:
	return 0
i:
	p = j
n:
	O = Fn5451(m, l0, c+-20, c+-32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch q - 36 {
	case 0, 6:
		goto o
	default:
		d = e
		goto b
	}
p:
	goto j
o:
	r = base.B2i32(q != 36)
	s = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if base.B2i32(r == s)&base.B2i32(g <= s) != 0 {
		d = e
		goto b
	}
	if r == 0 {
		goto q
	}
	if g != 2 {
		d = e
		goto b
	}
	h = Fn5458(m, l0, c+-28)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if h == 0 {
		d = e
		goto b
	}
	T = Fn5456(m, l0, c+-24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		goto r
	}
s:
	Fn9438(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = e
	goto b
f:
	Fn9438(m, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = p - 1
	if v != 0 {
		p = v
		goto n
	}
	goto p
q:
	l = Fn5452(m, l0, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l == 0 {
		d = e
		goto b
	}
	Fn9593(m, c+-56, l, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = l
	goto f
t:
	W = Fn11253(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	Fn5457(m, l0, c+-16, t, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn5506(m, c+-16, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9579(m, c+-56, h, aa, c+-16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = h
	goto f
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t&1 == 0 {
		goto t
	}
	goto s
k:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	if l1 == 3 {
		goto u
	}
	al = Fn11253(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l3))) = al
	Fn9593(m, l3, e, k)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	w = c + -56
v:
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	ap = Fn11300(m, ao, w)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn9438(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto l
u:
	ad = Fn5467(m, l0, c+-16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		d = e
		goto b
	}
	af = Fn11253(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l3))) = af
	Fn9593(m, l3, e, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = Fn11300(m, ai, c+-56)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = c + -16
	goto v
}
func Fn5873(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, e, x, y, z, d, A, B, C, g, D, k, E, l, F int32
	var G, i, H, I, n, J, o, K, p, L, N, q, O, P, Q, R int32
	var S, T, U, V, W, r, X, Y, Z, h, c, aa, ab, ac, ad, s int32
	var ae, af, ag, ah, t, ai, f, aj, ak, u, al, j, am, v, an int32
	_ = R
	w = m.G0
	b = w - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	y = Fn9560(m, x, 9286823, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto d
	}
	d = e - 83312
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A)+120)))
	*(*uint16)(unsafe.Add(a, uint32(e-83304))) = uint16(base.B2i32(B != 1))
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = Fn5837(m, d, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g < 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if k != 0 {
		goto f
	}
	i = 0
	H = Fn5471(m, i, i, b+40, 9096233, 9355702, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = H
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o = 43
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if K != 0 {
		goto h
	}
	p = o
i:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L)+120)))
	if N == 1 {
		goto j
	}
	q = p
k:
	O = Fn5909(m, d, g, J, n, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9438(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X)+120)))
	if Y != 1 {
		goto m
	}
	h = e - 17756
	c = Fn9459(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if r != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if ah == 0 {
		goto o
	}
	t = e - 17752
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(t))) = c
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if v&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = an + 1
b:
	m.G0 = b + 48
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	l = 0
	F = Fn5471(m, l, l, b+40, 9096233, 8580241, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = F
	goto g
h:
	p = 36
	goto i
j:
	q = o
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, _consts[37]))
	R = Fn9980(m, Q, 8850971, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9438(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
	Fn5929(m, l0, l1, d, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4220
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if ad != 0 {
		s = e - 17752
		ae = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(ae)+12)) = c
		*(*int32)(unsafe.Add(a, uint32(s))) = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(e-17752))) = c
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(e-17752))) = c
	goto c
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if u&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn6524(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, G, H, I, J, p, K, L int32
	var N, n, d, O, j, P, Q, q, r, s, R, c, S, T, U, t int32
	var V, h, e, W, k, X, Y, Z, u, aa, ab, ac, ad, ae, af, ag int32
	var ah, i, f, ai, l, aj, ak, al, v, am, an, ao, ap, aq, w, ar int32
	var x, g, o int64
	_, _, _, _ = L, S, ac, ap
	y = m.G0
	b = y - 80
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	A = Fn9560(m, z, 8509542, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if E != 8 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if H != 32 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(p+41) <= 16 {
		goto f
	}
	n = p + 16
	d = Fn9485(m, n&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	x = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if uint64(g) < 4294967280 {
		goto g
	}
	Fn27482(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 80
	return
a:
	return
c:
	C = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn6476(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	F = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn9536(m, F, 3, 8749536, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
e:
	I = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn9536(m, I, 4, 8747196, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
f:
	K = *(*int32)(unsafe.Add(a, _consts[39]))
	L = Fn9980(m, K, 8424405, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
h:
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if base.B2i32(uint64(o) <= uint64(base.I64_extend_i32_u(n)))&base.B2i32(18446744069414584345 < uint64(o-4294967271)) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	w = base.I32_wrap_i64(o)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(w+j))) = uint8(ar)
	goto b
g:
	s = b + 56
	R = m.G0
	c = R - 336
	m.G0 = c
	S = Fn27448(m, c+16, 64, q, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn27387(m, c+80, c+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 16
	V = m.G0
	h = V - t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c + t
	e = 0
j:
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(W+e))) = uint8(k)
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(X+e+1))) = uint8(k)
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(Y+e+2))) = uint8(k)
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(Z+e+3))) = uint8(k)
	u = e + 4
	if 64 != u {
		e = u
		goto j
	}
	Fn27388(m, c+80, Q, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	Fn27388(m, c+80, c+8, 8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn27449(m, j, P, g, q, 1, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn27388(m, c+80, j, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	Fn27388(m, c+80, c+8, 8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn27389(m, c+80, j+base.I32_wrap_i64(g))
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = m.G0
	i = ah - 16
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c + 80
	f = 0
k:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+f))) = uint8(l)
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(aj+f+1))) = uint8(l)
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(ak+f+2))) = uint8(l)
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(al+f+3))) = uint8(l)
	v = f + 4
	if 256 != v {
		f = v
		goto k
	}
	m.G0 = c + 336
	if s != 0 {
		goto l
	}
m:
	goto h
l:
	*(*int64)(unsafe.Add(a, uint32(s))) = g + 16
	goto m
i:
	Fn9438(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[39]))
	ap = Fn9980(m, ao, 8424405, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7389(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, bd, b, ab, ac, be, v, bf, ad, ae, bg, af, w, ag, bh, bi int32
	var H, I, J, K, bj, ah, ai, aj, bk, bl, x, bm, q, bn, bo, bp int32
	var L, ak, al, bq, br, y, bs, r, bt, bu, bv, z, am, c, an, ao int32
	var ap, aq, ar, as, j, at, g, A, au, av, B, aw, ax, bw, N, ay int32
	var az, aA, aB, k, O, h, C, aC, aD, D, l, bx, by, aE, aF, bz int32
	var bA, aG, bB, bC, aH, s, aI, P, f, n, o, aJ, E, aK, bD, aL int32
	var aM, bE, bF, t, Q, aN, u, F, aO, R, S, T, aP, bG, U, aQ int32
	var aR, aS, V, W, aT, d, e, aU, bH, aV, bI, aW, bJ, aX, bK, aY int32
	var bL, aZ, bM, a0, bN, a1, bO, X, a2, a3, a4, Y, Z, a5, a6, a7 int32
	var a8, i, a9, ba, aa, bP, bb, bQ, G, bR, bS, bc int32
	p = 0
	bd = m.G0
	b = bd - 66560
	m.G0 = b
	ab = 1024
	base.MemoryFill(m, b+ab, p, int32(65536))
	base.MemoryFill(m, b, p, ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac&-2 != 2 {
		goto n
	}
	v = l0 + 48
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bf != 6 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if af != 0 {
		w = af
		goto f
	}
	ah = 0
p:
	ai = l0 - -64
	aj = Fn11253(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bl == 10 {
		goto q
	}
	q = ai
r:
	Fn11797(m, q)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	L = q
s:
	if ac == 2 {
		z = 0
		goto g
	}
	ak = l0 + 80
	al = Fn11253(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if br == 10 {
		goto t
	}
	r = ak
u:
	Fn11797(m, r)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	z = r
g:
	am = Fn12071(m, ah+16, 15, b+1024)
	a = m.M
	if am < 0 {
		goto v
	}
	c = b + 1024 + am
	an = b + 1036
	ao = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	ap = 65535
	aq = ao & ap
	ar = 8
	as = (aq<<(uint(ar)%32) | int32(uint32(aq)>>(uint(ar)%32))) & ap
	if as != 0 {
		goto w
	}
	N = an
	ay = ao
x:
	az = int32(uint32(ay) >> 16)
	aA = 8
	aB = (az<<(uint(aA)%32) | int32(uint32(az)>>(uint(aA)%32))) & 65535
	if aB == 0 {
		goto d
	}
	if uint32(c) <= uint32(N) {
		goto d
	}
	k = N
	O = aB
y:
	if uint32(c) <= uint32(k) {
		goto h
	}
	h = k
z:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C == 0 {
		goto A
	}
	if 192 <= uint32(C) {
		goto B
	}
	if c-h <= C {
		goto h
	}
	aD = h + C + 1
	if uint32(aD) < uint32(c) {
		h = aD
		goto z
	}
h:
	D = -1
i:
	if D < 0 {
		goto C
	}
	l = k + D
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aE = 8
	aF = l + aE
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if (bx|by<<8)&65535 != 15 {
		goto D
	}
	aG = l + 10
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	aH = b + 1024
	s = l + 12
	aI = -1
	if c == s {
		i = aI
		goto c
	}
	P = c - aH
	if P <= 0 {
		i = aI
		goto c
	}
	f = s
	n = b
	o = -1
	aJ = 0
E:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 64 <= uint32(E) {
		goto F
	}
	if E == 0 {
		goto G
	}
	if n != b {
		goto H
	}
	t = b
	Q = E
I:
	aN = -1
	u = Q & 255
	F = f + 1
	if c-F <= u {
		i = aN
		goto c
	}
	if b+254-t <= u {
		i = aN
		goto c
	}
	aO = Q & 255
	if aO == 0 {
		Y = F
		Z = t
		goto j
	}
	R = u & 7
	if R != 0 {
		goto J
	}
	V = F
	W = t
	aT = u
K:
	if uint32(aO) < 8 {
		Y = V
		Z = W
		goto j
	}
	d = V
	e = W
	aU = aT
L:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bH)
	aV = 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d+aV))))
	*(*uint8)(unsafe.Add(a, uint32(e+aV))) = uint8(bI)
	aW = 2
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+aW))))
	*(*uint8)(unsafe.Add(a, uint32(e+aW))) = uint8(bJ)
	aX = 3
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+aX))))
	*(*uint8)(unsafe.Add(a, uint32(e+aX))) = uint8(bK)
	aY = 4
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d+aY))))
	*(*uint8)(unsafe.Add(a, uint32(e+aY))) = uint8(bL)
	aZ = 5
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(e+aZ))) = uint8(bM)
	a0 = 6
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+a0))))
	*(*uint8)(unsafe.Add(a, uint32(e+a0))) = uint8(bN)
	a1 = 7
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d+a1))))
	*(*uint8)(unsafe.Add(a, uint32(e+a1))) = uint8(bO)
	X = 8
	a2 = e + X
	a3 = d + X
	a4 = aU - X
	if a4 != 0 {
		d = a3
		e = a2
		aU = a4
		goto L
	}
	Y = a3
	Z = a2
j:
	a5 = Y
	a6 = Z
	a7 = o
M:
	a8 = aJ + 2
	if a8 < P {
		f = a5
		n = a6
		o = a7
		aJ = a8
		goto E
	}
	i = -1
c:
	aa = i
N:
	if aa < 0 {
		goto O
	}
	Fn9592(m, L, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bb = s + aa
	if z == 0 {
		G = bb
		goto k
	}
	Fn9586(m, z, (bB|bC<<8)&65535)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	G = bb
k:
	if uint32(O) < 2 {
		goto d
	}
	if uint32(G) < uint32(c) {
		k = G
		O = O - 1
		goto y
	}
d:
	bR = *(*int32)(unsafe.Add(a, uint32(L)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+24))
	if bS != 0 {
		goto P
	}
	bc = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bc
b:
	m.G0 = b + 66560
	return
e:
	Fn9525(m, K, I, 0, J, H)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
n:
	Fn9524(m, 2, 3)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		H = p
		I = p
		J = p
		K = 1
		goto e
	}
a:
	return
f:
	ag = 16
	bh = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bi = Fn27955(m, w+ag)
	a = m.M
	if bh == bi {
		ah = w
		goto p
	}
	H = v
	I = 1
	J = ag
	K = 9
	goto e
o:
	ad = 1
	ae = Fn9542(m, v, ad)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if ae != 0 {
		w = ae
		goto f
	}
	H = v
	I = ad
	J = 16
	K = 9
	goto e
R:
	bo = Fn9640(m, x, aj)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == -1 {
		goto b
	}
	L = x + 8
	goto s
q:
	x = *(*int32)(unsafe.Add(a, uint32(ai)))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if bm != 0 {
		goto R
	}
	q = x + 8
	goto r
S:
	bu = Fn9640(m, y, al)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == -1 {
		goto b
	}
	z = y + 8
	goto g
t:
	y = *(*int32)(unsafe.Add(a, uint32(ak)))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if bs != 0 {
		goto S
	}
	r = y + 8
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	j = an
	at = as
T:
	if uint32(c) <= uint32(j) {
		goto l
	}
	g = j
U:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A == 0 {
		goto V
	}
	if 192 <= uint32(A) {
		goto W
	}
	if c-g <= A {
		goto l
	}
	av = g + A + 1
	if uint32(av) < uint32(c) {
		g = av
		goto U
	}
l:
	B = -1
m:
	if B < 0 {
		goto X
	}
	aw = j + B + 4
	ax = at - 1
	if ax != 0 {
		j = aw
		at = ax
		goto T
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	N = aw
	ay = bw
	goto x
V:
	B = g - j + 1
	goto m
W:
	if uint32(c) <= uint32(g+1) {
		goto Y
	}
	au = g - j + 2
Z:
	B = au
	goto m
Y:
	au = -1
	goto Z
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	D = h - k + 1
	goto i
B:
	if uint32(c) <= uint32(h+1) {
		goto aa
	}
	aC = h - k + 2
ab:
	D = aC
	goto i
aa:
	aC = -1
	goto ab
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
D:
	G = l + (bz | bA<<(uint(aE)%32)) + 10
	goto k
G:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(a9)
	if o < a9 {
		goto ac
	}
	ba = o
ad:
	aa = ba
	goto N
F:
	aK = -1
	if f+1 == c {
		i = aK
		goto c
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aL = bD | E&63<<8
	if P <= aL {
		i = aK
		goto c
	}
	if o < 0 {
		goto ae
	}
	aM = o
af:
	a5 = aH + aL
	a6 = n
	a7 = aM
	goto M
ae:
	aM = f - s + 2
	goto af
H:
	bE = 46
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bE)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	t = n + 1
	Q = bF
	goto I
J:
	S = F
	T = t
	aP = R
ag:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bG)
	U = 1
	aQ = T + U
	aR = S + U
	aS = aP - U
	if aS != 0 {
		S = aR
		T = aQ
		aP = aS
		goto ag
	}
	V = aR
	W = aQ
	aT = u - R
	goto K
ac:
	ba = f - s + 1
	goto ad
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
P:
	bc = 3
	goto Q
}
func Fn7784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, Q, b, i, R, s, S, T, k, U, V, W, X, t, u, v int32
	var w, x, Y, y, Z, l, aa, ab, ac, ad, z, A, B, ae, n, C int32
	var D, af, E, ag, ah, o, p, q, ai, aj, F, ak, al, G, H, I int32
	var J, c, d, e, f, am, g, K, r, an, ao, ap, aq, L, N, ar int32
	var j, O, as, at, au, av, aw, ax, ay, az, aA, P, aB int32
	h = 0
	Q = m.G0
	b = Q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-6) <= 4294967291 {
		goto m
	}
	s = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 9 {
		goto n
	}
o:
	t = 1
	u = *(*int32)(unsafe.Add(a, _consts[38]))
	if u != 0 {
		goto p
	}
	v = 9
q:
	if u != 0 {
		goto r
	}
	w = 14
s:
	c = s
	d = v
	e = w
	f = t
b:
	Fn9525(m, d, f, 0, e, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
e:
	Fn9208(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if r != 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, _consts[40]))
	if L != 0 {
		j = L
		goto f
	}
	N = Fn9266(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = N
	j = N
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O <= 0 {
		goto g
	}
	as = Fn9248(m, y, O, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if 0 <= as {
		goto g
	}
	Fn9209(m, j)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	Fn8924(m, 0, 2, 8700697, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	r = K
	goto e
c:
	if o == 0 {
		r = g
		goto e
	}
	K = g
	goto h
m:
	Fn9524(m, 2, 5)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		c = h
		d = 1
		e = h
		f = h
		goto b
	}
a:
	return
i:
	x = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y == 9 {
		goto u
	}
v:
	z = *(*int32)(unsafe.Add(a, _consts[38]))
	if z != 0 {
		goto w
	}
	A = 9
x:
	if z != 0 {
		goto y
	}
	B = 14
z:
	c = x
	d = A
	e = B
	f = 2
	goto b
n:
	T = *(*int32)(unsafe.Add(a, _consts[41]))
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if T == U {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, _consts[42]))
	W = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if V == W {
		goto i
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto o
p:
	v = t
	goto q
r:
	w = 0
	goto s
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if i == 2 {
		goto A
	}
	n = l0 + 80
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if C != 4 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	o = 0
k:
	p = 0
	if uint32(i) < 4 {
		g = p
		goto c
	}
	q = l0 + 96
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ai == 4 {
		goto C
	}
	F = 4
	ak = Fn9548(m, q, b+8, F)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto l
	}
	c = q
	d = 9
	e = 0
	f = F
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Z = *(*int32)(unsafe.Add(a, _consts[41]))
	l = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Z == aa {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, _consts[42]))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ab == ac {
		goto j
	}
	Fn9532(m, 2, 8868169, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto v
w:
	A = 1
	goto x
y:
	B = 0
	goto z
A:
	K = 0
	goto h
D:
	E = 3
	ag = Fn9548(m, n, b+12, E)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto E
	}
	o = 0
	goto k
B:
	D = 1
	if C != D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	o = 1
	goto k
E:
	c = n
	d = 9
	e = D
	f = E
	goto b
l:
	G = 5
	if i != G {
		g = p
		goto c
	}
	H = l0 + 112
	I = 9
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if J == I {
		goto F
	}
	if J == 1 {
		g = p
		goto c
	}
	c = H
	d = I
	e = 15
	f = G
	goto b
C:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	goto l
F:
	g = H
	goto c
t:
	ao = *(*int32)(unsafe.Add(a, _consts[43]))
	ap = Fn11503(m, r, 8435288, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	j = ap
	goto f
g:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = Fn9253(m, y, ae, ax, b+4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto G
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	P = 4
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	Fn9209(m, j)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
G:
	P = 2
	goto H
}
func Fn7816(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, T, b, k, U, r, V, W, l, X, Y, Z, aa, s, t, u int32
	var v, c, w, x, y, z, ab, d, n, A, B, ac, C, ad, ae, o int32
	var D, E, F, af, p, ag, ah, ai, aj, ak, G, H, I, e, f, g int32
	var h, al, am, j, an, ao, J, K, L, N, O, ap, aq, P, ar, as int32
	var at, q, au, av, Q, R, S, aw, ax, ay, az, aA, aB int32
	i = 0
	T = m.G0
	b = T - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-5) <= 4294967292 {
		goto m
	}
	r = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 9 {
		goto n
	}
o:
	s = 1
	t = *(*int32)(unsafe.Add(a, _consts[38]))
	if t != 0 {
		goto p
	}
	u = 9
q:
	if t != 0 {
		goto r
	}
	v = 14
s:
	e = u
	f = r
	g = s
	h = v
c:
	Fn9525(m, e, g, 0, h, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	az = Fn9278(m, c, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn9211(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	switch az + 1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
f:
	aw = Fn9277(m, c, R, S)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if 0 <= aw {
		goto d
	}
	Fn9211(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if K == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if L == 0 {
		goto h
	}
	N = 8702339
	O = 8878793
	ap = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aq = Fn27955(m, N)
	a = m.M
	P = Fn11250(m, ap, N, aq)
	a = m.M
	if P == 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	as = Fn27955(m, O)
	a = m.M
	at = Fn11250(m, ar, O, as)
	a = m.M
	q = at
w:
	if q != 0 {
		goto x
	}
h:
	Fn9211(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn9533(m, 3, 8644907, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
e:
	Fn9208(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	if o != 0 {
		J = j
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = ao
	S = j
	goto f
y:
	Fn9208(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if d != 0 {
		J = 0
		goto g
	}
	goto d
m:
	Fn9524(m, 2, 4)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		e = 1
		f = i
		g = i
		h = i
		goto c
	}
a:
	return
i:
	c = *(*int32)(unsafe.Add(a, uint32(l)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 3 {
		d = 1
		goto j
	}
	x = 2
	if w != x {
		goto z
	}
	d = 0
j:
	if k == 2 {
		goto y
	}
	n = l0 + 80
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if A != 4 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	o = 0
k:
	D = 0
	if k != 4 {
		j = D
		goto e
	}
	E = l0 + 96
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if F != 9 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, _consts[41]))
	p = *(*int32)(unsafe.Add(a, uint32(E)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if af != ag {
		goto C
	}
D:
	aj = *(*int32)(unsafe.Add(a, uint32(p)+16))
	j = aj
	goto e
n:
	W = *(*int32)(unsafe.Add(a, _consts[41]))
	l = *(*int32)(unsafe.Add(a, uint32(r)))
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if W == X {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[42]))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Y == Z {
		goto i
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
p:
	u = s
	goto q
r:
	v = 0
	goto s
z:
	y = l0 - -64
	z = Fn9545(m, y, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if z != 2 {
		d = base.B2i32(z != 0)
		goto j
	}
	e = 9
	f = y
	g = 2
	h = x
	goto c
E:
	C = 3
	ad = Fn9548(m, n, b+12, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto F
	}
	o = 0
	goto k
A:
	B = 1
	if A != B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	o = 1
	goto k
F:
	e = 9
	f = n
	g = C
	h = B
	goto c
l:
	G = *(*int32)(unsafe.Add(a, _consts[38]))
	if G != 0 {
		goto G
	}
	H = 9
H:
	if G != 0 {
		goto I
	}
	I = 15
J:
	e = H
	f = E
	g = 4
	h = I
	goto c
B:
	if F != 1 {
		goto l
	}
	j = D
	goto e
K:
	Fn9532(m, 4, 8868169, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto l
C:
	ah = *(*int32)(unsafe.Add(a, _consts[42]))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ah != ai {
		goto K
	}
	goto D
G:
	H = 1
	goto H
I:
	I = 0
	goto J
x:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	R = Q
	S = J
	goto f
v:
	q = 0
	goto w
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn7878(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, ae, f, k, z, af, l, ag, ah, A, B, ai, h, C, D, n int32
	var aj, ak, E, al, am, o, an, ao, F, G, ap, p, aq, b, i, d int32
	var ar, c, g, as, H, q, r, at, I, s, J, e, au, K, L, t int32
	var N, O, u, v, P, Q, w, j, R, x, S, T, av, aw, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ax int32
	y = 0
	ae = m.G0
	f = ae - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 76
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-4) <= 4294967292 {
		goto f
	}
	l = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag == 6 {
		goto g
	}
	A = 1
	B = Fn9542(m, l, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if B == 0 {
		V = l
		W = A
		goto d
	}
	h = B
h:
	C = 2
	D = 9350794
	if k == 1 {
		b = C
		i = D
		goto c
	}
	n = l0 - -64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aj == 4 {
		goto i
	}
	E = 2
	al = Fn9548(m, n, f+12, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto e
	}
	X = 9
	Y = n
	Z = E
j:
	aa = X
	ab = Y
	ac = Z
	ad = 0
k:
	Fn9525(m, aa, ac, 0, ad, ab)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
f:
	z = 1
	Fn9524(m, z, 3)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		X = z
		Y = y
		Z = y
		goto j
	}
a:
	return
d:
	aa = 9
	ab = V
	ac = W
	ad = 4
	goto k
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	h = ah
	goto h
c:
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d <= 0 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(c) < uint32(d) {
		goto m
	}
	I = base.I32_div_u_s(c, d)
	s = d * I
	J = I + base.B2i32(c != s)
	e = Fn9499(m, J, b, c&-8+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J*b + c
	L = 16
	t = h + L
	N = e + L
	O = c - d
	if K <= O {
		goto n
	}
	j = N
	R = t
o:
	if c != s {
		goto p
	}
	T = j
q:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aw&64 != 0 {
		goto r
	}
	U = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	goto b
e:
	if k != 3 {
		b = C
		i = D
		goto c
	}
	o = l0 + 80
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if an == 6 {
		goto t
	}
	F = 3
	G = Fn9542(m, o, F)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if G == 0 {
		V = o
		W = F
		goto d
	}
	p = G
u:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b = aq
	i = p + 16
	goto c
i:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ak
	goto e
t:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	p = ao
	goto u
l:
	Fn9533(m, 2, 9211844, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
m:
	g = Fn9499(m, c, 1, b&-8+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	H = c + b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	q = g + 16
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if r != 0 {
		goto v
	}
w:
	if b != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(q+H))) = uint8(at)
	goto b
v:
	base.MemoryCopy(m, q, h+16, r)
	goto w
x:
	base.MemoryCopy(m, q+r, i, b)
	goto y
n:
	u = N
	v = t
z:
	if d != 0 {
		goto A
	}
B:
	P = d + u
	if b != 0 {
		goto C
	}
D:
	Q = P + b
	w = d + v
	if uint32(w) < uint32(t+O+1) {
		u = Q
		v = w
		goto z
	}
	j = Q
	R = w
	goto o
A:
	base.MemoryCopy(m, u, v, d)
	goto B
C:
	base.MemoryCopy(m, P, i, b)
	goto D
p:
	x = c - s
	if x != 0 {
		goto E
	}
F:
	S = x + j
	if b != 0 {
		goto G
	}
H:
	T = S + b
	goto q
E:
	base.MemoryCopy(m, j, R, x)
	goto F
G:
	base.MemoryCopy(m, S, i, b)
	goto H
r:
	U = 6
	goto s
}
func Fn7910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var e, I, c, J, K, L, N, O, P, Q, R, S, p, T, n, q int32
	var h, r, b, U, V, W, s, i, t, u, v, w, X, o, x, Y int32
	var Z, aa, d, ab, j, ac, ad, ae, y, af, f, z, A, ag, ah, ai int32
	var aj, k, B, ak, al, l, g, am, an, ao, C, ap, D, aq, ar, E int32
	var as, F, at, au, G, av, H, aw, ax int32
	_, _ = ag, ai
	e = 0
	I = m.G0
	c = I - 16
	m.G0 = c
	if l2 == e {
		goto f
	}
	if l3 == 0 {
		goto f
	}
	Fn9532(m, 2, 8756841, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
f:
	if l1 == 0 {
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if K&64 != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
g:
	if l3 == 0 {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if N&64 != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = O + 1
h:
	if l5 != 0 {
		goto l
	}
	ak = Fn7912(m, l2, l1, l4, l3, l6, l0, l8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = ak
i:
	if l7 == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l7)))
	am = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if am != 0 {
		goto m
	}
	Fn11797(m, g+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
j:
	if l1 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if C&64 != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = ap - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	if D == 0 {
		goto n
	}
	if C&-1008 != 0 {
		goto c
	}
	Fn11207(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	if l3 == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if E&64 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)))
	F = as - 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	if F == 0 {
		goto o
	}
	if E&-1008 != 0 {
		goto d
	}
	Fn11207(m, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	if l5 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if G&64 != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l5)))
	H = av - 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = H
	if H == 0 {
		goto p
	}
	if G&-1008 != 0 {
		goto b
	}
	Fn11207(m, l5)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		goto b
	}
a:
	return
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if P&64 == 0 {
		goto q
	}
r:
	R = Fn11253(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	p = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	if p == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	n = e
	q = e
	h = e
	r = p
	b = T
t:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if U&4 != 0 {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = W
	i = V
	t = h
	u = b + 24
v:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch v {
	case 0:
		k = n
		goto k
	default:
		o = b
		x = v
	case 10:
		goto w
	}
x:
	if x&255 == 6 {
		goto y
	}
	d = Fn11646(m, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = Fn7912(m, l2, l1, l4, l3, d, c, l8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if d == 0 {
		f = j
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ad&64 != 0 {
		f = j
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	y = ae - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		f = j
		goto e
	}
	Fn9438(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = j
e:
	z = f + n
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto z
	}
	ai = Fn11299(m, A, s, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = z
k:
	B = r - 1
	if B != 0 {
		n = k
		q = i
		h = t
		r = B
		b = u
		goto t
	}
	l = k
	goto i
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = Q + 1
	goto r
s:
	l = e
	goto i
u:
	s = h
	i = q
	t = h + 1
	u = b + 16
	goto v
w:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	o = w + 8
	x = X
	goto x
y:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = Fn7912(m, l2, l1, l4, l3, Y, c, l8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = Z
	goto e
z:
	ag = Fn11284(m, A, i, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = z
	goto k
m:
	Fn9634(m, g, l)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto j
n:
	Fn11795(m, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
o:
	Fn11795(m, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
p:
	Fn11795(m, l5)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, i, t, T, U, V, W, u, c, k, v, X, Y, Z, aa, w int32
	var d, l, x, ab, ac, ad, ae, y, e, n, z, af, ag, ah, ai, A int32
	var f, o, B, C, aj, ak, al, D, am, an, E, F, G, ao, j, ap int32
	var H, aq, ar, as, at, I, au, g, b, J, av, aw, ax, K, h, L int32
	var p, ay, az, aA, aB, aC, q, N, aD, aE, O, aF, P, Q, R, aG int32
	var S, aH, aI, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i&1 != 0 {
		c = i
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		c = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(T) <= uint32(t) {
		c = i
		goto b
	}
	U = Fn8227(m, l0, l0, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = W | 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	c = u
b:
	if c&2 != 0 {
		d = c
		goto c
	}
	k = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if v == 0 {
		d = c
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(X) <= uint32(v) {
		d = c
		goto c
	}
	Y = Fn8227(m, k, k, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = aa | 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	d = w
c:
	if d&16 != 0 {
		e = d
		goto d
	}
	l = l0 + 56
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if x == 0 {
		e = d
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(ab) <= uint32(x) {
		e = d
		goto d
	}
	ac = Fn8227(m, l, l, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = ae | 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	e = y
d:
	if e&32 != 0 {
		f = e
		goto e
	}
	n = l0 - -64
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z == 0 {
		f = e
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(af) <= uint32(z) {
		f = e
		goto e
	}
	ag = Fn8227(m, n, n, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = ai | 32
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	f = A
e:
	if f&4 != 0 {
		g = f
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o != 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		g = f
		goto f
	}
	j = l0 + 16
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap&4 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(aq) <= uint32(H) {
		goto g
	}
	ar = Fn8227(m, j, j, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		I = 0
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at | 4
g:
	I = 1
q:
	if I == 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = au
f:
	if g&8 == 0 {
		goto s
	}
t:
	Q = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if R == 0 {
		r = Q
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(aG) <= uint32(R) {
		r = Q
		goto i
	}
	S = l0 + 40
	aH = Fn8227(m, S, S, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	r = base.B2i32(aH != 0)
i:
	return r
a:
	return 0
l:
	return 0
m:
	return 0
n:
	return 0
o:
	return 0
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(o) < uint32(B) {
		goto u
	}
	E = f
	F = o
	G = B
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	g = E
	goto f
u:
	C = l0 + 32
	aj = Fn8227(m, C, C, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		al = *(*int32)(unsafe.Add(a, uint32(l1)))
		D = al | 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = D
		am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		E = D
		F = an
		G = am
		goto v
	}
	return 0
r:
	return 0
s:
	if s != 0 {
		goto w
	}
	P = g
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = P | 8
	goto t
w:
	b = s
y:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(av) <= uint32(J) {
		goto h
	}
	aw = Fn8227(m, b, b, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b != K {
		goto z
	}
j:
	q = b
A:
	N = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.T0[aD].(func(*base.Module, int32, int32))(m, l2, q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if N != 0 {
		q = N
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	return 0
B:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = aF
	goto x
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != 0 {
		b = O
		goto y
	}
	goto B
z:
	h = K
C:
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if p == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(ay) <= uint32(p) {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.T0[az].(func(*base.Module, int32, int32))(m, l2, p)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
k:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.T0[aB].(func(*base.Module, int32, int32))(m, l2, h)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if L != b {
		h = L
		goto C
	}
	goto j
	goto j
}
func Fn8334(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, N, O, P, c, h, Q, r, s, R, d, t, S int32
	var T, i, U, e, V, W, X, j, u, Y, Z, k, aa, f, ab, ac int32
	var ad, v, ae, l, n, af, w, ag, ah, x, ai, o, p, aj, y, ak int32
	var g, z, A, al, B, am, an, C, ao, ap, q, aq, D, E, ar, as int32
	var F, G, H, at, au, av, aw, I int32
	J = m.G0
	b = J - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	N = Fn9560(m, K, 8389266, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(P)))
	h = c - 10
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Q == 1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if d == 0 {
		goto c
	}
	t = Fn11253(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T == 10 {
		goto g
	}
	e = d
h:
	Fn11797(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = t
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	u = Fn11253(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Z == 10 {
		goto i
	}
	f = j
j:
	Fn11797(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = u
k:
	v = c + -64
	Fn11796(m, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c-56))) = w
	*(*int32)(unsafe.Add(a, uint32(c-60))) = af
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	if w&65280 != 0 {
		goto l
	}
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ah == 0 {
		goto d
	}
	x = c - 48
	Fn11796(m, x)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c-40))) = y
	*(*int32)(unsafe.Add(a, uint32(c-44))) = aj
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	if y&65280 == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
d:
	g = c - 280
	*(*int32)(unsafe.Add(a, uint32(c-32))) = 0
	z = c - 16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		goto n
	}
o:
	B = 4
	am = Fn9493(m, 255, B)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = 6516
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 6515
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = 6517
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	q = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+360))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c-9))))
	if D != 0 {
		goto p
	}
	E = 0
q:
	*(*int32)(unsafe.Add(a, uint32(q)+360)) = aq&-524289 | E
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = *(*int32)(unsafe.Add(a, uint32(q)+296))
	if D != 0 {
		goto r
	}
	G = 100000000
s:
	if F == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = G
e:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(H)
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = Fn8347(m, at, as, ar, H)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	I = B
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
b:
	m.G0 = b + 48
	return
a:
	return
f:
	r = 2
	s = 0
	Fn8924(m, s, r, 8403587, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	I = r
	goto t
u:
	W = Fn9640(m, i, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto b
	}
	goto c
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if U != 0 {
		goto u
	}
	e = i + 8
	goto h
v:
	ac = Fn9640(m, k, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto b
	}
	goto k
i:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aa != 0 {
		goto v
	}
	f = k + 8
	goto j
l:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	goto m
n:
	Fn9438(m, A)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto o
p:
	E = 524288
	goto q
r:
	G = 0
	goto s
	goto e
}
func Fn9200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, am, b, C, D, r, e, s, f, t, an, ao, u, E, F, G int32
	var l, n, ap, aq, ar, H, o, as, at, au, I, J, K, L, N, O int32
	var av, aw, ax, ay, v, az, aA, aB, aC, aD, P, Q, aE, p, R, w int32
	var S, aF, T, U, V, aG, W, g, x, X, y, z, q, aH, aI, Y int32
	var h, i, aJ, aK, aL, j, Z, aa, ab, ac, ad, A, B, ae, d, aM int32
	var aN, aO, af, ag, aP, ah, ai, aj, ak, al, aQ, aR, aS, c int32
	k = 0
	am = m.G0
	b = am - 4528
	m.G0 = b
	C = 9214072
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D != 0 {
		goto h
	}
	G = C
i:
	l = G
	n = 0
d:
	ap = Fn27806(m, n)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ar = Fn27806(m, aq)
	a = m.M
	if ap-ar != 0 {
		goto j
	}
	H = 7
k:
	o = l1 + H
	if l3&1 == 0 {
		goto l
	}
	v = 0
	az = Fn8903(m, o, b+432, v, v, v)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == 0 {
		goto m
	}
	aC = Fn8907(m, b+432)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC != 0 {
		c = k
		goto a
	}
	P = Fn27955(m, o)
	a = m.M
	Q = b + 432
	aE = Fn27955(m, Q)
	a = m.M
	p = Fn27941(m, Q, 47, P)
	a = m.M
	if p != 0 {
		goto n
	}
	R = 0
o:
	if R != 0 {
		j = p
		goto c
	}
	if p != 0 {
		goto p
	}
	w = 0
q:
	S = w + (b + 432)
r:
	aF = Fn27955(m, S)
	a = m.M
	T = Fn27943(m, S, 47, aF+1)
	a = m.M
	if T == 0 {
		goto s
	}
	g = T
t:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(x)
	if uint32(g) <= uint32(b+432) {
		h = g
		i = x
		goto e
	}
	X = g - (b + 432)
	y = g
	z = x
u:
	q = y - 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aH != 47 {
		h = y
		i = z
		goto e
	}
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aI)
	Y = z + 1
	if X != Y {
		y = q
		z = Y
		goto u
	}
	h = q
	i = X
e:
	aJ = Fn12064(m, b+432, b+288)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if aJ != 0 {
		goto r
	}
	aL = 47
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aL)
	if i == 0 {
		goto v
	}
	if i != 0 {
		goto w
	}
x:
	j = h + i
c:
	Z = Fn27746(m, b+432, l2)
	a = m.M
	if Z < 0 {
		goto y
	}
z:
	ab = b + 432
	ac = ab + aE
	if j != 0 {
		goto A
	}
	ad = ab
B:
	A = ad
	B = int32(uint32(Z) >> 31)
f:
	ae = A + 1
	if ac != ae {
		goto C
	}
D:
	ag = 1
	if B&ag == 0 {
		c = ag
		goto a
	}
	if l3&8 == 0 {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, _consts[18]))
	al = aP
F:
	aQ = Fn8972(m, al, b+32, 256)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	Fn9215(m, l0, l4, l3, 2, 1, 26, 8580213, b+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	c = 0
a:
	m.G0 = b + 4528
	return c
h:
	r = l1 + 1
	e = C
	s = 6
	f = D
G:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t == 0 {
		l = e
		n = f
		goto d
	}
	if s == 0 {
		l = e
		n = f
		goto d
	}
	if f != t {
		goto H
	}
I:
	u = 1
	E = e + u
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if F != 0 {
		r = r + u
		e = E
		s = s - u
		f = F
		goto G
	}
	G = E
	goto i
H:
	an = Fn27806(m, f)
	a = m.M
	ao = Fn27806(m, t)
	a = m.M
	if an != ao {
		l = e
		n = f
		goto d
	}
	goto I
j:
	H = k
	goto k
l:
	as = Fn8907(m, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		c = k
		goto a
	}
	au = Fn27746(m, o, l2)
	a = m.M
	if 0 <= au {
		c = 1
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[18]))
	K = *(*int32)(unsafe.Add(a, _consts[45]))
	if K == I {
		goto J
	}
	N = K
K:
	if uint32(J) <= 76 {
		goto L
	}
	O = 0
M:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[46]))))
	aw = *(*int32)(unsafe.Add(a, uint32(N)+20))
	ax = Fn27816(m, av+24457136, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	Fn9215(m, l0, l4, l3, 2, 1, 26, 8580213, b)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		c = I
		goto a
	}
b:
	return 0
J:
	L = 25709480
	*(*int32)(unsafe.Add(a, _consts[45])) = L
	N = L
	goto K
L:
	O = J
	goto M
m:
	Fn9215(m, l0, l4, l3, 2, 1, 19, 8738285, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	c = k
	goto a
n:
	R = base.B2i32(P == 1)
	goto o
p:
	w = p - b - 431
	goto q
s:
	U = 0
	if w == 1 {
		j = U
		goto c
	}
	V = b + 432
	aG = Fn27955(m, V)
	a = m.M
	W = Fn27943(m, V, 47, aG+1)
	a = m.M
	if W == 0 {
		j = U
		goto c
	}
	g = W
	goto t
v:
	j = h
	goto c
w:
	base.MemoryFill(m, h+1, int32(47), i)
	goto x
g:
	if l3&8 != 0 {
		al = ak
		goto F
	}
	c = 0
	goto a
y:
	aa = *(*int32)(unsafe.Add(a, _consts[18]))
	if aa != 20 {
		ak = aa
		goto g
	}
	goto z
A:
	ad = j
	goto B
N:
	ak = aj
	goto g
O:
	ah = Fn27746(m, b+432, l2)
	a = m.M
	ai = int32(uint32(ah) >> 31)
	if 0 <= ah {
		A = d
		B = ai
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, _consts[18]))
	if aj == 20 {
		A = d
		B = ai
		goto f
	}
	goto N
C:
	d = ae
P:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aM == 0 {
		goto Q
	}
R:
	af = d + 1
	if af != ac {
		d = af
		goto P
	}
	goto D
Q:
	aN = 47
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aO != 0 {
		goto O
	}
	goto R
E:
	c = 0
	goto a
}
func Fn10095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, O, g, h, y, P, z, Q, R, r, S, A, T, B, U, V int32
	var C, W, D, X, Y, o, Z, aa, s, ab, E, ac, F, ad, ae, af int32
	var ag, ah, p, ai, t, aj, ak, al, u, am, an, ao, ap, d, v, G int32
	var j, H, aq, ar, as, at, au, i, av, q, aw, ax, ay, I, az, e int32
	var k, aA, w, aB, J, aC, K, aD, aE, f, l, n, x, aF, L, aG int32
	var aH, aI, N, aJ, aK, b int32
	c = 0
	O = m.G0
	g = O - 16
	m.G0 = g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+26)))
	if y != 1 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h&255 != 1 {
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = *(*int32)(unsafe.Add(a, uint32(C)+16))
	o = Fn10048(m, X, Y, 512)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if o == 0 {
		goto o
	}
	if h&255 == 1 {
		u = o
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	*(*int32)(unsafe.Add(a, uint32(af+l1))) = o
	d = o
g:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	if G&6 != 0 {
		goto h
	}
	if G != 1 {
		goto h
	}
	j = v
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if H != 6 {
		goto q
	}
i:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	at = Fn11578(m, d, as, l2, g+12)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	e = at
c:
	k = 0
	if h&6 == k {
		f = e
		l = d
		n = k
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	w = l4 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aB == 0 {
		f = e
		l = d
		n = k
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aC - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		f = e
		l = d
		n = k
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn11795(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	f = e
	l = d
	n = k
d:
	x = 0
	if f == x {
		b = x
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aF != 0 {
		goto r
	}
	switch l2 - 3 {
	case 0, 2:
		b = x
		goto a
	default:
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	if n == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(L)+20))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if aH&2 != 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	N = aI + l1
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(N))) = l
	aJ = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ+l1+8))) = aK
j:
	b = f
a:
	m.G0 = g + 16
	return b
f:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = Fn11578(m, u, an, l2, g+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	f = ao
	l = u
	n = 1
	goto d
k:
	if h&255 != 1 {
		d = p
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	t = ai + l1
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if aj != p {
		u = p
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t+4)))
	al = *(*int32)(unsafe.Add(a, uint32(t+8)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	b = ak
	goto a
s:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l4+ag)))
	p = ah
	goto k
l:
	if y != 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = Fn10044(m, 0, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if z != 0 {
		p = z
		goto k
	}
	if h&6 == 0 {
		b = c
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	r = l4 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if S == 0 {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	B = T - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		b = c
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11795(m, U)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		b = c
		goto a
	}
b:
	return 0
m:
	W = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	D = *(*int32)(unsafe.Add(a, uint32(W+l1)))
	if D != 0 {
		d = D
		goto g
	}
	goto n
o:
	if h&6 == 0 {
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	s = l4 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ab == 0 {
		b = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ac - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		b = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	b = c
	goto a
e:
	i = Fn11646(m, j)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	q = Fn11578(m, d, i, l2, g+12)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if i == 0 {
		e = q
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ax&64 != 0 {
		e = q
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	I = ay - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		e = q
		goto c
	}
	Fn9438(m, i)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	e = q
	goto c
h:
	j = l4 + v
	goto p
q:
	if h&255 != 8 {
		goto e
	}
	if H != 0 {
		goto e
	}
	Fn10097(m, v, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ar != 6 {
		goto e
	}
	goto i
	goto i
}
func Fn10374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, G, c, H, u, v, I, J, f, h, i, w, x, K, L, b int32
	var y, z, N, A, l, O, P, Q, R, n, S, T, U, o, d, V int32
	var W, j, X, Y, Z, aa, p, B, ab, ac, e, q, ad, ae, af, ag int32
	var ah, ai, g, aj, r, ak, al, s, C, am, an, ao, ap, D, aq, ar int32
	var as, t, at, E, au, F, av, aw, ax int32
	_ = ah
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	I = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if I == k {
		goto i
	}
	f = v
j:
	h = l0 + H
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if w&6 != 0 {
		goto k
	}
	switch w - 1 {
	case 0:
		goto l
	default:
		b = k
	case 7:
		goto m
	}
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if y != 8 {
		goto n
	}
	A = h
o:
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if O != 6 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	o = P
	d = 0
q:
	V = *(*int32)(unsafe.Add(a, uint32(l)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+36))
	j = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, o, 2, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if j != 0 {
		goto r
	}
	Fn10366(m, l, o, c, b, l1, l0)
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
	D = ap - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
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
	t = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if at == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	F = au - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11795(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return ax + 56
i:
	Fn10097(m, u, l0)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		f = 25636024
		goto j
	}
a:
	return 0
k:
	b = l0 + i
	goto d
m:
	x = l0 + i
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if K != 0 {
		b = x
		goto d
	}
	Fn10097(m, i, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = 25636024
	goto d
l:
	b = i
	goto d
p:
	n = Fn11641(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if n != 0 {
		o = n
		d = n
		goto q
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T&6 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 0
	goto b
f:
	Fn10314(m, h, f, l1, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
s:
	Fn10091(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
n:
	switch y {
	case 0:
		goto s
	default:
		goto f
	case 10:
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if N != 8 {
		goto f
	}
	A = z + 8
	goto o
r:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch Y - 10 {
	case 0:
		goto t
	default:
		e = j
	case 5:
		goto u
	}
v:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if ad&33554431 == 0 {
		goto g
	}
	Fn10365(m, q, e, b, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = e
h:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + al
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if C&65280 == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = am + 1
	goto c
t:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	B = p + 8
	ab = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ab == 0 {
		e = B
		goto v
	}
	Fn10346(m, p, b, l1, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = B
	goto h
u:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = 1
	goto c
g:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[47])))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, e, e, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = e
	goto h
}
func Fn10544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, f, ab, ac, s, ad, b, i, ae, d, af, ag, A, ah, ai int32
	var t, u, aj, B, v, C, q, r, ak, D, al, am, E, w, F, x int32
	var y, z, an, ao, G, ap, aq, H, ar, I, as, at, au, c, j, av int32
	var aw, ax, ay, J, az, aA, K, aB, aC, L, N, aD, aE, aF, aG, O int32
	var aH, k, aI, aJ, aK, P, Q, R, aL, aM, S, aN, T, U, aO, aP int32
	var g, l, aQ, aR, aS, V, aT, aU, W, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, X, a3, a4, Y, a5, a6, a7, a8, a9, e, ba, bb, Z, bc, n int32
	var o, p int64
	_, _, _, _ = ag, ah, aV, aZ
	h = 0
	aa = m.G0
	f = aa - 48
	m.G0 = f
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ab == 6 {
		goto j
	}
	s = Fn11641(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if s == 0 {
		n = h
		goto d
	}
	b = s
	i = s
k:
	switch base.I32_ctz(l1) - 1 {
	case 0, 2:
		goto l
	case 1, 3:
		goto m
	default:
	}
	Y = Fn11876(m, 8865997)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[48]))
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, b, Y, 2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn9438(m, Y)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = a7
b:
	if i == 0 {
		n = e
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ba&64 != 0 {
		n = e
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = bb - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		n = e
		goto d
	}
	Fn9438(m, i)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	n = e
d:
	m.G0 = f + 48
	return n
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = ac
	i = h
	goto k
a:
	return 0
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = b + 16
	aN = Fn27955(m, S)
	a = m.M
	if aM != aN {
		goto n
	}
	aP = m.G0
	g = aP - 48
	m.G0 = g
	l = g + 8
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l))) = p
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aQ&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = b
	aS = *(*int32)(unsafe.Add(a, _consts[49]))
	V = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, g+8, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if V == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aU == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if W != 0 {
		goto q
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aX&64 == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = b
	aZ = Fn11297(m, 25636236, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if a1&64 != 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	X = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
c:
	Fn11761(m, g+8)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.G0 = g + 48
	e = V
	goto b
m:
	ae = *(*int32)(unsafe.Add(a, _consts[50]))
	d = m.T0[ae].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d != 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, _consts[38]))
	if ap != 0 {
		e = h
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = b + 16
	ar = Fn27955(m, H)
	a = m.M
	if aq != ar {
		goto u
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if at&64 != 0 {
		c = b
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
	c = b
g:
	j = f + 8
	o = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(j))) = o
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&64 == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c
	ax = Fn11756(m, f+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, _consts[38]))
	if aG != 0 {
		k = h
		goto e
	}
	if l1 == 4 {
		goto y
	}
	O = 2
z:
	Fn11856(m, O, b+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	k = h
e:
	Fn11761(m, f+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aJ&64 != 0 {
		e = k
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	P = aK - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		e = k
		goto b
	}
	Q = c
	R = k
A:
	Fn9438(m, Q)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = R
	goto b
t:
	ag = 25636236
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A == 0 {
		goto B
	}
	t = A
C:
	u = *(*int32)(unsafe.Add(a, _consts[51]))
	aj = *(*int32)(unsafe.Add(a, _consts[52]))
	B = *(*int32)(unsafe.Add(a, uint32(u+(aj|t)<<2)))
	if B == -1 {
		goto D
	}
	v = B + u
	C = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if C == d {
		x = v
		goto h
	}
	q = v
	r = C
E:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ak != t {
		goto f
	}
	if r == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D != al {
		goto f
	}
	am = Fn27942(m, r+16, d+16, D)
	a = m.M
	if am == 0 {
		x = q
		goto h
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if E == -1 {
		goto F
	}
	w = E + u
	F = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if F != d {
		q = w
		r = F
		goto E
	}
	x = w
h:
	y = x
i:
	if y == 0 {
		c = d
		goto g
	}
	z = -1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if an&64 != 0 {
		e = z
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	G = ao - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G == 0 {
		Q = d
		R = z
		goto A
	}
	e = z
	goto b
B:
	ah = Fn11765(m, d)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = ai
	goto C
D:
	y = 0
	goto i
F:
	y = 0
	goto i
u:
	if l1 == 4 {
		goto G
	}
	I = 2
H:
	Fn11856(m, I, H)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = h
	goto b
G:
	I = 1
	goto H
v:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
	goto w
x:
	J = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if J != 0 {
		goto I
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if az&64 == 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	K = c
L:
	aB = Fn11297(m, 25636236, K)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto M
	}
	L = 8
	if l1 == 4 {
		goto N
	}
	N = L
O:
	aD = *(*int32)(unsafe.Add(a, _consts[49]))
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, f+L, N)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	k = aE
	goto e
I:
	K = J
	goto L
J:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
	goto K
M:
	k = -1
	goto e
N:
	N = 2
	goto O
y:
	O = 1
	goto z
n:
	T = 2
	if l1 == T {
		goto P
	}
	U = T
Q:
	Fn11856(m, U, S)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = 0
	goto b
P:
	U = 1
	goto Q
o:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR + 1
	goto p
q:
	aV = Fn11297(m, 25636236, W)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
r:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 1
	goto s
}
func Fn10659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, ai, aj, q, G, H, ak, I, e, al, am, an, f, ao, g, ap int32
	var aq, j, ar, c, J, as, at, k, l, au, av, r, aw, K, s, t int32
	var u, L, N, O, v, P, w, ax, x, y, Q, ay, R, z, S, n int32
	var o, az, T, aA, aB, U, A, V, B, h, aC, aD, aE, W, X, aF int32
	var aG, aH, aI, aJ, aK, b, aL, aM, aN, i, Y, aO, aP, d, Z, aa int32
	var ab, aQ, C, ac, aR, p, aS, ad, aT, D, E, aU, ae, aV, aW, F int32
	var aX, af, aY, ag, aZ, a0, a1, a2 int32
	var a3, a4 int64
	ah = m.G0
	m.G0 = ah - 32
	ai = m.G0
	if ai < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aj
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if G != 8 {
		goto o
	}
	I = q
p:
	e = *(*int32)(unsafe.Add(a, uint32(I)))
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = am + an
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if al != ao {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= g {
		W = g
		goto g
	}
	if 0 < g {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(ar)))
	if g != -1 {
		goto r
	}
	x = j
s:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = *(*int32)(unsafe.Add(a, uint32(y+(Q|ay)<<2)))
	if R == -1 {
		goto t
	}
	z = R + y
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if S == c {
		B = z
		goto h
	}
	n = z
	o = S
u:
	az = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if az != Q {
		goto e
	}
	if o == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != aA {
		goto e
	}
	aB = Fn27942(m, o+16, c+16, T)
	a = m.M
	if aB == 0 {
		B = n
		goto h
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if U == -1 {
		goto v
	}
	A = U + y
	V = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if V != c {
		n = A
		o = V
		goto u
	}
	B = A
h:
	h = B
i:
	if h == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aD - h - 2
	d = h
c:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z&65280 == 0 {
		p = d
		goto j
	}
	if Z&255 == 10 {
		goto w
	}
	C = d
x:
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
	p = C
j:
	a4 = *(*int64)(unsafe.Add(a, uint32(p)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + aS
	aT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(ad))) = a4
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = l0 + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if aX == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	aY = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = aY - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag != 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	Fn11795(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto f
	}
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = m.G0
	m.G0 = a2 + 32
	return a1 + 28
n:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(i))) = Y - 1
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if ae&65280 == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aV + 1
	goto b
a:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	b = m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, aH, 3, f, l0+aI)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != l0+aM {
		d = b
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aN != 10 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if Y != 1 {
		goto y
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	Fn9481(m, i)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto f
	}
	goto b
g:
	X = W + e
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if aF != 0 {
		d = X
		goto c
	}
	goto a
l:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aE)+8)) = 1
	goto b
o:
	if G != 10 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if ak != 8 {
		goto l
	}
	I = H + 8
	goto p
q:
	if g&2 == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	W = aq
	goto g
r:
	J = -2 - g
	as = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(as*24) <= uint32(J) {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = at + J
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l == c {
		d = k
		goto c
	}
	if l == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+16))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au != av {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != aw {
		goto d
	}
	K = 16
	s = 0
	if r == s {
		w = s
		goto m
	}
	t = l + K
	u = c + K
	L = r
z:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N == O {
		goto A
	}
	w = N - O
m:
	if w == 0 {
		d = k
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = -1
	ax = *(*int32)(unsafe.Add(a, uint32(e)+24))
	x = ax
	goto s
A:
	v = 1
	P = L - v
	if P != 0 {
		t = t + v
		u = u + v
		L = P
		goto z
	}
	w = s
	goto m
t:
	h = 0
	goto i
v:
	h = 0
	goto i
f:
	return 0
w:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = aa + 8
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	if aQ == 0 {
		p = ab
		goto j
	}
	C = ab
	goto x
}
func Fn10782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, Y, Z, aa, b, ab, ac, e, ad, w, ae, x, af, ag, ah, ai int32
	var y, aj, ak, o, al, z, am, A, an, ao, ap, B, C, aq, ar, as int32
	var at, c, au, av, aw, ax, p, ay, D, az, E, aA, aB, aC, aD, q int32
	var aE, aF, F, aG, aH, r, aI, G, aJ, H, aK, aL, aM, aN, I, J int32
	var j, aO, K, aP, s, t, L, N, O, k, P, l, Q, aQ, aR, aS int32
	var aT, R, S, aU, aV, g, f, n, aW, T, aX, aY, U, V, W, u int32
	var aZ, v, a0, a1, d, X, a2, h, a3 int32
	i = 0
	Y = m.G0
	m.G0 = Y - 32
	Z = m.G0
	if Z < i {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = Fn10044(m, 0, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + ac
	if b == 0 {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ai != 6 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if C != 0 {
		goto m
	}
	as = Fn11576(m, b, B, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = as
n:
	if c == 0 {
		goto o
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aD != 2 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q&1 != 0 {
		goto p
	}
	F = q
q:
	if F != 0 {
		goto e
	}
	Fn10109(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
e:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aI == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11795(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
f:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aM&16 == 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = 1
	if uint32(R) < uint32(aT&15-R) {
		g = b
		f = i
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aU != 8 {
		g = S
		f = i
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(S)+16))
	g = aV
	f = i
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	T = n + aW + 3
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aX != 1 {
		goto s
	}
	W = T
t:
	u = W << 4
	aZ = *(*int32)(unsafe.Add(a, _consts[53]))
	v = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(aZ-v) < uint32(u) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = v + u
	d = v
	X = f
v:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a2
	h = l1 + 28
c:
	a3 = m.G0
	m.G0 = a3 + 32
	return h
j:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
k:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ad == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ae - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = ah
	goto c
l:
	y = 0
	Fn11869(m, y, 8757181, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if al == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	A = am - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = ap
	goto c
m:
	aq = m.T0[C].(func(*base.Module, int32, int32) int32)(m, b, B)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = aq
	goto n
o:
	au = *(*int32)(unsafe.Add(a, _consts[38]))
	if au == 0 {
		goto w
	}
x:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ay == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	E = az - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11795(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
i:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = aC
	goto c
w:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn10083(m, b, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto x
p:
	aE = *(*int32)(unsafe.Add(a, _consts[55]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+q)))
	F = aF
	goto q
r:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aN != 8 {
		goto y
	}
	I = 776
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if b == j {
		goto z
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aO&1 != 0 {
		goto A
	}
	O = j
B:
	k = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = base.B2i32(k == b)
	if k == b {
		l = P
		goto d
	}
	if k != 0 {
		O = k
		goto B
	}
	l = P
d:
	Q = l
C:
	if Q != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = aQ
		f = I
		goto b
	}
y:
	Fn10084(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = aS
	goto c
z:
	g = J
	f = I
	goto b
A:
	K = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if K == 0 {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+288))
	s = aP
	t = K - 1
E:
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = base.B2i32(L == b)
	if L == b {
		l = N
		goto d
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto E
	}
	l = N
	goto d
D:
	Q = 0
	goto C
s:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(U) < uint32(n) {
		goto F
	}
	V = n
G:
	W = aY + T - V
	goto t
F:
	V = U
	goto G
u:
	a0 = Fn10053(m, u)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = a0
	X = f | 262144
	goto v
}
func Fn10903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, d, b, n, h, i, e, o, H, I, J, K, p, L, N, q int32
	var O, P, Q, r, R, s, S, T, t, u, v, U, V, W, X, w int32
	var Y, Z, x, aa, ab, ac, y, ad, ae, z, af, ag, ah, A, B, ai int32
	var g, C, D, aj, ak, al, j, am, an, f, ao, E, ap, aq, ar, as int32
	var at, c, F, au, av, aw, ax, k, ay, az, aA, aB, aC, l int32
	_, _, _ = J, Y, ab
	if l2 != -1 {
		goto g
	}
h:
	au = *(*int32)(unsafe.Add(a, _consts[56]))
	if au == -1 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, _consts[57]))
	if l0 != av {
		goto c
	}
	Fn11604(m, l0, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	Fn10113(m, l0, l3, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ay&1 != 0 {
		goto i
	}
	if k != 0 {
		goto j
	}
k:
	aB = Fn10483(m, l0, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = aB
d:
	return l
g:
	G = *(*int32)(unsafe.Add(a, _consts[38]))
	d = l2<<4 | 8
	b = G
	n = l2 + 1
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)+100))
	e = i + d
	o = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if uint32(o) <= uint32(l3) {
		goto e
	}
	if b == 0 {
		goto e
	}
	Fn10113(m, l0, l3, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+i-4)))
	J = 25491588
	K = *(*int32)(unsafe.Add(a, _consts[58]))
	p = K - 1
	*(*int32)(unsafe.Add(a, _consts[58])) = p
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+68))
	if p == 0 {
		goto m
	}
n:
	q = I*28 + N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if O != 1 {
		l = q
		goto d
	}
	P = Fn10119(m, l0, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return P
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(l3) < uint32(r) {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(A) < uint32(l3) {
		c = b
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(B+A*28)+4))
	g = l0 + ai
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if C == -1 {
		goto f
	}
	D = B + C*28
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+26)))
	if aj&6 == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)+8))
	Fn11796(m, l0+ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		c = b
		goto b
	}
	if b != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = j
	c = j
b:
	F = n - 1
	if F != 0 {
		d = d - 16
		b = c
		n = F
		goto l
	}
	goto h
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, _consts[58])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
o:
	if b != 0 {
		goto q
	}
	t = e
	u = h
	v = r
r:
	U = *(*int32)(unsafe.Add(a, uint32(u)+68))
	V = *(*int32)(unsafe.Add(a, uint32(e+4)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V*28)+4))
	Fn10113(m, l0, l3, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = l0 + W
	Y = 25636704
	Z = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	x = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = x
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = -1
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	ab = 25491588
	ac = *(*int32)(unsafe.Add(a, _consts[58]))
	y = ac - 1
	*(*int32)(unsafe.Add(a, _consts[58])) = y
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	if y == x {
		goto s
	}
t:
	z = aa*28 + ae
	af = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if af != 1 {
		l = z
		goto d
	}
	ag = Fn10119(m, l0, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return ag
q:
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if R == 25638008 {
		c = b
		goto b
	}
	s = d + i
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = s
	u = T
	v = S
	goto r
s:
	*(*int32)(unsafe.Add(a, _consts[58])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto t
p:
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(am == 25638008) == 0 {
		goto u
	}
v:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	E = ao - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E == 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aq&-1008 != 0 {
		c = b
		goto b
	}
	Fn11207(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = b
	goto b
x:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn9972(m, b, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = b
	goto b
u:
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(an == 25638340) == 0 {
		goto x
	}
	goto v
w:
	Fn11591(m, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = b
	goto b
i:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[60])) = az
	Fn11220(m, k, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return 1
j:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	goto k
}
func Fn11308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, as, e, L, at, N, r, O, s, au, k, t, u, i, v, P int32
	var w, f, x, Q, y, av, z, aw, A, B, C, R, S, T, D, U int32
	var E, V, l, F, G, d, H, b, n, W, ax, X, ay, Y, az, aA int32
	var aB, aC, Z, aa, j, aD, aE, I, J, aF, o, c, ab, ac, aG, ad int32
	var g, K, ae, af, aH, aI, ag, ah, ai, h, aJ, aj, ak, al, aK, am int32
	var an, ao, ap, aL, aM, aN, aO, aq, aP, aQ, ar, p int32
	q = 0
	as = m.G0
	e = as - 16
	m.G0 = e
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == q {
		goto i
	}
	r = L
j:
	O = -1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(s+(au|r)<<2)))
	if k == O {
		p = O
		goto c
	}
	t = k + s
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if l1 == u {
		d = u
		H = k
		b = t
		n = q
		goto e
	}
	v = u
	w = k
	x = t
	y = q
	i = v
	P = w
	f = x
	Q = y
k:
	if i == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if av != r {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z != aw {
		goto a
	}
	A = 0
	if z == A {
		E = A
		goto f
	}
	B = i + 16
	C = l1 + 16
	R = z
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if S == T {
		goto m
	}
	E = S - T
f:
	if E != 0 {
		goto a
	}
	d = i
	H = P
	b = f
	n = Q
e:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if W&64 != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	X = ax - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto d
	}
	if W&128 != 0 {
		goto n
	}
	Fn9438(m, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n != 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(az+(aA|aB)<<2))) = Y
p:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aC - Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = aa - Z
	aD = base.I32_div_u_s(H, int32(24))
	if j != aD {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	if j == 0 {
		c = j
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = j
	J = aE + aa*24 - 40
q:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aF != 0 {
		c = I
		goto h
	}
	o = I - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	if o != 0 {
		I = o
		J = J - 24
		goto q
	}
	c = o
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(ab) < uint32(c) {
		goto r
	}
	ac = c
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ac
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aG == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[61]))
	if ad == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[62]))
	K = 12
	ae = ad * K
	af = ae - K
	aH = base.I32_div_u_s(af, K)
	if aH&1 == 0 {
		goto t
	}
	ai = g
u:
	if uint32(af) < 12 {
		goto b
	}
	h = ai
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == aJ {
		goto w
	}
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if l0 == aK {
		goto y
	}
z:
	ap = h + 24
	if ap != g+ae {
		h = ap
		goto v
	}
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aL != 0 {
		goto A
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	p = ar
c:
	m.G0 = e + 16
	return p
i:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = Fn11766(m, l1+16, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	r = N
	goto j
B:
	d = G
	H = l
	b = F
	n = f
	goto e
a:
	V = -1
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == V {
		p = V
		goto c
	}
	F = l + s
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if G != l1 {
		v = G
		w = l
		x = F
		y = f
		i = v
		P = w
		f = x
		Q = y
		goto k
	}
	goto B
m:
	D = 1
	U = R - D
	if U != 0 {
		B = B + D
		C = C + D
		R = U
		goto l
	}
	E = A
	goto f
n:
	Fn27978(m, d)
	a = m.M
	goto d
g:
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Y
	goto p
r:
	ac = ab
	goto s
t:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if l0 == aI {
		goto C
	}
D:
	ai = g + 12
	goto u
C:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(ag) < uint32(c) {
		goto E
	}
	ah = c
F:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ah
	goto D
E:
	ah = ag
	goto F
w:
	aj = h + 4
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(ak) < uint32(c) {
		goto G
	}
	al = c
H:
	*(*int32)(unsafe.Add(a, uint32(aj))) = al
	goto x
G:
	al = ak
	goto H
y:
	am = h + 16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(an) < uint32(c) {
		goto I
	}
	ao = c
J:
	*(*int32)(unsafe.Add(a, uint32(am))) = ao
	goto z
I:
	ao = an
	goto J
A:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aP].(func(*base.Module, int32))(m, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto g
	}
	p = aq
	goto c
}
func Fn11479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, r, s, t, g, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, e, c, H, h, I, J, i, K, j, L, N, k, O int32
	var P, Q, d, R, S, T, U, V, l, W, X, Y, f, n, Z, aa int32
	var ab, o int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, p, al, am, an, ao, ap int64
	_, _, _, _, _, _, _ = u, v, w, y, z, B, O
	q = m.G0
	b = q - 160
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if s&64 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	g = 262
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	ac = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	u = 25640724
	af = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ag
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	*(*int64)(unsafe.Add(a, _consts[69])) = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = 4
	ah = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	v = 25640760
	ai = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	*(*int64)(unsafe.Add(a, _consts[73])) = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = 8
	w = 25640756
	x = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = 25640748
	aj = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aj
	z = 25640740
	ak = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ak
	A = 0
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(A)
	p = 0
	*(*int64)(unsafe.Add(a, _consts[75])) = p
	*(*int64)(unsafe.Add(a, _consts[76])) = p
	B = 25635604
	al = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
	C = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	am = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	F = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = base.I64_rotl(al, int64(32))
	G = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = G
	e = Fn27955(m, l1)
	a = m.M
	c = Fn9485(m, e&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	if e != 0 {
		goto f
	}
g:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(I)
	Fn11478(m, b+8, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i&64 != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	j = K - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto h
	}
	Fn9438(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	if uint32(l2) <= 2 {
		goto i
	}
j:
	k = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = k
	O = 25635629
	P = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	Q = 1
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(Q)
	d = Fn9477(m, 32768)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 16
	S = Fn11463(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto k
	}
	l = k
l:
	W = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn9684(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[86]))
	f = Y
m:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn9438(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if n != 0 {
		f = n
		goto m
	}
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(P)
	Fn11468(m, b+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn11796(m, b+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = l
n:
	m.G0 = b + 160
	return o
c:
	o = 0
	goto n
d:
	g = 6
	goto e
a:
	return 0
f:
	base.MemoryCopy(m, h, l1, e)
	goto g
h:
	Fn27978(m, c)
	a = m.M
	goto b
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[88]))))
	*(*int32)(unsafe.Add(a, _consts[79])) = N
	goto j
k:
	U = Fn11477(m, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = U
	goto l
}
func Fn11559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, b, d, g, j, k, l, E, h, n, F, e, G, H, I, o int32
	var J, K, p, L, q, N, r, O, P, Q, R, s, c, t, u, S int32
	var T, v, w, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var x, ah, y, ai, aj, z, ak, al, am, an, ao, A, ap, aq, ar, as int32
	var at, B, au, av, aw, ax, ay, f int32
	var i, az, C float64
	D = m.G0
	b = D - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(d)+248))
	if g != 0 {
		goto i
	}
	Fn11561(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
j:
	f = 0
d:
	m.G0 = b + 32
	return f
c:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = at - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	if B == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if av&-1008 != 0 {
		goto e
	}
	Fn11207(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	Fn11796(m, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn11796(m, l3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	f = 25636024
	goto d
i:
	if l1 != 0 {
		goto l
	}
	o = 1
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if l2 == 3 {
		goto n
	}
	x = d
o:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	y = 0
	Fn10032(m, ah, l0, x, l3, 1, b+16, y, y)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = aj - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	if z == 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if al&-1008 != 0 {
		goto f
	}
	Fn11207(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	Fn11796(m, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if ao != 0 {
		f = l3
		goto d
	}
	A = 0
	ap = *(*int32)(unsafe.Add(a, _consts[38]))
	if ap != 0 {
		f = A
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	Fn11869(m, 0, 8413760, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = A
	goto d
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j&65280 == 0 {
		e = l1
		goto g
	}
	if j&255 == 10 {
		goto q
	}
	h = l1
r:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
	e = h
g:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = I
	goto m
q:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = k + 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if E == 0 {
		e = l
		goto g
	}
	h = l
	goto r
n:
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = 0
	Fn10032(m, K, l0, d, l3, 1, b+16, p, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if q != 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = N - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if r == 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if P&-1008 != 0 {
		goto h
	}
	Fn11207(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	Fn11796(m, b+16)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto j
	}
a:
	return 0
u:
	s = q
	c = l3
v:
	t = s & 255
	if base.B2i32(t != 10) == 0 {
		goto w
	}
	switch t - 3 {
	case 0:
		goto b
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	default:
		goto c
	}
s:
	goto u
t:
	Fn11591(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
w:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	s = S
	c = u + 8
	goto v
b:
	Fn11796(m, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = ag
	goto o
x:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae == 0 {
		goto c
	}
	goto b
A:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	if ad != 0 {
		goto b
	}
	goto c
C:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ab == 0 {
		goto c
	}
	goto b
B:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+72))
	if X == 3283 {
		goto b
	}
	Y = Fn11660(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	goto b
z:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if 1 < uint32(w) {
		goto b
	}
	if w == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if U == 48 {
		goto c
	}
	goto b
y:
	i = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(i, i) != 0 {
		goto D
	}
	C = i
E:
	if base.F64_eq(C, float64(0)) != 0 {
		goto c
	}
	goto b
D:
	Fn11636(m, 18)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(c)))
	C = az
	goto E
p:
	Fn11591(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
k:
	Fn11591(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn11641(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, I, b, d, t, J, K, L, N, O, P, g, Q, u, v, k int32
	var o, w, x, R, p, S, T, l, y, q, z, A, U, r, h, f int32
	var V, B, W, C, D, E, X, Y, i, e, Z, F, aa, ab, ac, G int32
	var ad, ae, af, ag, H, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var j, as, at, c int32
	var s float64
	_ = X
	n = 0
	I = m.G0
	b = I - 1120
	m.G0 = b
	d = l0
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t != 10 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	d = ar + 8
	goto c
a:
	m.G0 = b + 1120
	return c
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if as&64 != 0 {
		c = j
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = at + 1
	c = j
	goto a
d:
	switch t - 3 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto e
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	default:
	}
	J = *(*int32)(unsafe.Add(a, _consts[91]))
	c = J
	goto a
j:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(H)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, H, b+32, 6)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, _consts[38]))
	if am != 0 {
		c = n
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	Fn11869(m, 0, 8755514, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	c = n
	goto a
i:
	Fn11863(m, 2, 8667987, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[38]))
	if ae != 0 {
		c = n
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[92]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+208))
	c = ag
	goto a
h:
	s = *(*float64)(unsafe.Add(a, uint32(d)))
	C = 1
	D = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(D) <= uint32(C) {
		goto m
	}
	E = D
n:
	X = Fn11793(m, s, E, 46, 69, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	i = Fn27955(m, b+32)
	a = m.M
	e = Fn9485(m, i&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	F = e + 16
	if i != 0 {
		goto o
	}
p:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(i+F))) = uint8(aa)
	if base.F64_ne(s, s) != 0 {
		goto q
	}
	G = 534
r:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	c = e
	goto a
g:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(g) <= 9 {
		goto s
	}
	u = b + 43
	if g < 0 {
		goto t
	}
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(T)
	l = g
	y = u
u:
	q = y - 1
	z = 10
	A = base.I32_div_u_s(l, z)
	U = l - A*z | 48
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(U)
	if 9 < uint32(l) {
		l = A
		y = q
		goto u
	}
	r = q
v:
	h = u - r
	f = Fn9485(m, h&-8+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	B = f + 16
	if h != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 534
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(h+B))) = uint8(W)
	c = f
	goto a
k:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = Fn11845(m, 0, 8952946, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = O
	goto a
f:
	K = *(*int32)(unsafe.Add(a, _consts[89]))
	c = K
	goto a
b:
	return 0
s:
	Q = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[90])))
	c = Q
	goto a
t:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(v)
	k = v - g
	o = b + 42
y:
	w = 10
	x = base.I32_div_u_s(k, w)
	R = k - x*w | 48
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(R)
	p = o - 1
	if 9 < uint32(k) {
		k = x
		o = p
		goto y
	}
	S = 45
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(S)
	r = p
	goto v
w:
	base.MemoryCopy(m, B, r, h)
	goto x
m:
	E = C
	goto n
o:
	base.MemoryCopy(m, F, b+32, i)
	goto p
q:
	Fn11636(m, 6)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = ac | 512
	goto r
l:
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = al
	goto a
}
func Fn11646(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, b, d, s, I, J, K, L, N, O, g, P, t, u, k, n int32
	var v, w, Q, o, R, S, l, x, p, y, z, T, q, h, f, U int32
	var A, V, B, C, D, W, X, i, e, Y, E, Z, aa, ab, F, ac int32
	var ad, ae, G, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, j int32
	var ar, as, c int32
	var r float64
	_ = W
	H = m.G0
	b = H - 1120
	m.G0 = b
	d = l0
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s != 10 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	d = aq + 8
	goto d
a:
	m.G0 = b + 1120
	return c
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ar&64 != 0 {
		c = j
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = as + 1
	c = j
	goto a
e:
	switch s - 3 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto f
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	default:
	}
	I = *(*int32)(unsafe.Add(a, _consts[91]))
	c = I
	goto a
k:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(G)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+72))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, G, b+32, 6)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, _consts[38]))
	if ak == 0 {
		goto n
	}
c:
	ap = *(*int32)(unsafe.Add(a, _consts[91]))
	c = ap
	goto a
j:
	Fn11863(m, 2, 8667987, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[92]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+208))
	c = ae
	goto a
i:
	r = *(*float64)(unsafe.Add(a, uint32(d)))
	B = 1
	C = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(C) <= uint32(B) {
		goto o
	}
	D = C
p:
	W = Fn11793(m, r, D, 46, 69, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	i = Fn27955(m, b+32)
	a = m.M
	e = Fn9485(m, i&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	E = e + 16
	if i != 0 {
		goto q
	}
r:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(i+E))) = uint8(Z)
	if base.F64_ne(r, r) != 0 {
		goto s
	}
	F = 534
t:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	c = e
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(g) <= 9 {
		goto u
	}
	t = b + 43
	if g < 0 {
		goto v
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(S)
	l = g
	x = t
w:
	p = x - 1
	y = 10
	z = base.I32_div_u_s(l, y)
	T = l - z*y | 48
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(T)
	if 9 < uint32(l) {
		l = z
		x = p
		goto w
	}
	q = p
x:
	h = t - q
	f = Fn9485(m, h&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	A = f + 16
	if h != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 534
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(h+A))) = uint8(V)
	c = f
	goto a
l:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = Fn11845(m, 0, 8952946, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	c = N
	goto a
g:
	J = *(*int32)(unsafe.Add(a, _consts[89]))
	c = J
	goto a
b:
	return 0
u:
	P = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[90])))
	c = P
	goto a
v:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(u)
	k = u - g
	n = b + 42
A:
	v = 10
	w = base.I32_div_u_s(k, v)
	Q = k - w*v | 48
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Q)
	o = n - 1
	if 9 < uint32(k) {
		k = w
		n = o
		goto A
	}
	R = 45
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(R)
	q = o
	goto x
y:
	base.MemoryCopy(m, A, q, h)
	goto z
o:
	D = B
	goto p
q:
	base.MemoryCopy(m, E, b+32, i)
	goto r
s:
	Fn11636(m, 6)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = ab | 512
	goto t
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b+32)))
	c = aj
	goto a
n:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	Fn11869(m, 0, 8755514, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn13143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, g, c, I, l, J, K, i, L, n, N, d, O, P, Q, h int32
	var R, S, e, T, U, o, V, W, f, X, Y, Z, aa, ab, ac, ad int32
	var ae, p, af, ag, q, ah, j, ai, aj, ak, r, s, al, am, t, an int32
	var ao, u, v, ap, aq, w, ar, as, x, at, y, au, av, aw, ax, ay int32
	var z, A, az, aA, B, aB, aC, aD, k, C, aE, D, E, aF, aG, F int32
	var aH, aI, G, aJ, b int32
	_, _, _, _ = O, T, X, ac
	H = m.G0
	g = H - 48
	m.G0 = g
	c = -1
	if l0 == 0 {
		b = c
		goto b
	}
	if l1 == 0 {
		b = c
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if I == 0 {
		b = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	i = K
f:
	if i == 0 {
		goto c
	}
	if i == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	n = L
h:
	if n == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 9349064
	d = 0
	O = Fn12213(m, d, d, d, N, d, 25, 1, 3, d, d, d, d, d, 8580213, g+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = c
b:
	m.G0 = g + 48
	return b
c:
	Q = *(*int32)(unsafe.Add(a, _consts[94]))
	h = m.T0[Q].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	o = Fn12622(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	if o == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 7
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = Fn12526(m, ab, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn12618(m, ae, 9294725)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if p < 0 {
		b = c
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = Fn12618(m, ag, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if q < 0 {
		b = c
		goto b
	}
	j = q + p
	if l2 != 0 {
		goto k
	}
	if l3 == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 0 {
		goto m
	}
	z = 9298503
n:
	A = Fn12586(m, ax, 1, z)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if A < 0 {
		b = c
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = Fn12618(m, aA, 9294046)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if B < 0 {
		b = c
		goto b
	}
	C = j + A + B
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = l0 + 28
	E = Fn12586(m, aE, 1, D)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if E < 0 {
		b = c
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = Fn12618(m, aG, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if F < 0 {
		b = c
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = Fn12586(m, aI, 1, D)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if G < 0 {
		b = c
		goto b
	}
	b = C + E + F + G
	goto b
e:
	i = 0
	goto f
g:
	n = 0
	goto h
a:
	return 0
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g))) = 9348171
	e = 0
	T = Fn12213(m, e, e, e, S, e, 25, 2, 3, e, e, e, e, e, 8580213, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = c
	goto b
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 9348171
	f = 0
	X = Fn12213(m, f, f, f, W, f, 25, 2, 3, f, f, f, f, f, 8580213, g+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[Z].(func(*base.Module, int32))(m, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = c
	goto b
d:
	if k < 0 {
		b = c
		goto b
	}
	C = j + s + t + v + w + x + k
	goto o
p:
	aC = Fn12586(m, y, 1, 9298503)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	k = aC
	goto d
k:
	if l3 == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak != 0 {
		goto r
	}
	r = 9298503
s:
	s = Fn12586(m, aj, 1, r)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if s < 0 {
		b = c
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = Fn12618(m, am, 9294960)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if t < 0 {
		b = c
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = l0 + 28
	v = Fn12586(m, ao, 1, u)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if v < 0 {
		b = c
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = Fn12618(m, aq, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if w < 0 {
		b = c
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = Fn12586(m, as, 1, u)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if x < 0 {
		b = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == 0 {
		goto p
	}
	av = Fn12618(m, y, 9298428)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = av
	goto d
q:
	Fn13122(m, l0, 1, 9349276)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	b = c
	goto b
r:
	r = 9355080
	goto s
l:
	b = j
	goto b
m:
	z = 9355080
	goto n
}
func Fn13159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var dd, s, bI, de, aD, df, g, dg, f, J, P, hc, hd, bJ, bK, he int32
	var hf, dh, aE, hg, di, dj, bL, hh, bM, dk, hi, hj, dl, dm, aU, aV int32
	var aW, o, aX, ag, aY, aZ, hk, dn, aF, hl, do, dp, bN, hm, bO, dq int32
	var hn, aG, Q, at, bP, dr, ds, a0, ho, dt, du, bQ, dv, bR, B, hp int32
	var hq, bS, bT, hr, hs, t, u, ht, hu, a1, dw, a2, dx, dy, dz, C int32
	var dA, dB, a3, dC, dD, dE, dF, ah, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, bU, dP, dQ, hv, hw, hx, hy, hz, hA, hB, dR, dS, bV, au, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, bW, d2, d3, hC, hD, hE, hF, hG int32
	var hH, hI, d4, d5, bX, R, S, bY, bZ, hJ, hK, hL, hM, b0, b1, hN int32
	var hO, d6, b2, ai, b, a4, d7, a5, d8, k, h, K, T, hP, hQ, b3 int32
	var b4, hR, hS, d9, aH, hT, ea, eb, b5, hU, b6, ec, hV, hW, ed, ee int32
	var a6, a7, a8, p, a9, aj, ba, bb, hX, ef, aI, hY, eg, eh, b7, hZ int32
	var b8, ei, h0, aJ, U, av, b9, ej, ek, bc, h1, el, em, ca, en, cb int32
	var D, h2, h3, cc, cd, h4, h5, v, w, h6, h7, bd, eo, be, ep, eq int32
	var er, E, es, et, bf, eu, ev, ew, ex, ak, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, ce, eH, eI, h8, h9, ia, ib, ic, id, ie, eJ, eK, cf int32
	var aw, eL, eM, eN, eO, eP, eQ, eR, eS, eT, cg, eU, eV, ig, ih, ii int32
	var ij, ik, il, im, eW, eX, ch, V, W, ci, cj, in, io, ip, iq, ck int32
	var cl, ir, is, eY, cm, al, c, bg, cn, l, i, L, X, it, iu, co int32
	var cp, iv, iw, eZ, aK, ix, e0, e1, cq, iy, cr, e2, iz, iA, e3, e4 int32
	var bh, bi, bj, q, bk, am, bl, bm, iB, e5, aL, iC, e6, e7, cs, iD int32
	var ct, e8, iE, aM, Y, ax, cu, e9, fa, bn, iF, fb, fc, cv, fd, cw int32
	var F, iG, iH, cx, cy, iI, iJ, x, y, iK, iL, bo, fe, bp, ff, fg int32
	var fh, G, fi, fj, bq, fk, fl, fm, fn, an, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, cz, fx, fy, iM, iN, iO, iP, iQ, iR, iS, fz, fA, cA int32
	var ay, fB, fC, fD, fE, fF, fG, fH, fI, fJ, cB, fK, fL, iT, iU, iV int32
	var iW, iX, iY, iZ, fM, fN, cC, Z, aa, cD, cE, i0, i1, i2, i3, cF int32
	var cG, i4, i5, fO, cH, ao, d, fP, br, cI, n, j, N, ab, i6, i7 int32
	var cJ, cK, i8, i9, fQ, aN, ja, fR, fS, cL, jb, cM, fT, jc, jd, fU int32
	var fV, bs, bt, bu, r, bv, ap, bw, bx, je, fW, aO, jf, fX, fY, cN int32
	var jg, cO, fZ, jh, aP, ac, az, cP, f0, f1, by, ji, f2, f3, cQ, f4 int32
	var cR, H, jj, jk, cS, cT, jl, jm, z, A, jn, jo, bz, f5, bA, f6 int32
	var f7, f8, I, f9, ga, bB, gb, gc, gd, ge, aq, gf, gg, gh, gi, gj int32
	var gk, gl, gm, gn, cU, gp, gq, jp, jq, jr, js, jt, ju, jv, gr, gs int32
	var cV, aA, gt, gu, gv, gw, gx, gy, gz, gA, gB, cW, gC, gD, jw, jx int32
	var jy, jz, jA, jB, jC, gE, gF, cX, ad, ae, cY, cZ, jD, jE, jF, jG int32
	var c0, c1, jH, jI, gG, c2, ar, e, gH, as, c3, bC, bD, c4, gI, jJ int32
	var jK, gJ, gK, gL, aQ, O, aR, aB, gM, bE, c5, c6, aS, gN, gO, aT int32
	var gP, gQ, jL, gR, gS, c7, af, c8, jM, gT, gU, gV, gW, c9, gX, gY int32
	var bF, aC, bG, bH, jN, da, gZ, g0, jO, db, g1, jP, g2, jQ, jR, jS int32
	var g3, g4, g5, jT, jU, g6, g7, jV, jW, jX, g8, dc, g9, ha, hb int32
	dd = 1
	s = *(*int32)(unsafe.Add(a, uint32(l6)))
	bI = l1 - s
	if bI == dd {
		O = dd
		goto u
	}
	de = l1 - 2
	if uint32(de) <= uint32(s) {
		goto ao
	}
	a4 = l1 - 1
	d7 = 2
	a5 = s + d7
	d8 = l0 + s<<(uint(d7)%32)
	k = *(*int32)(unsafe.Add(a, uint32(d8)))
	h = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	K = 0
	if k == K {
		goto ap
	}
	if h == 0 {
		goto aq
	}
	if k == h {
		goto ar
	}
	T = 1
	hP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	switch hP - T {
	case 0:
		goto as
	case 1:
		goto at
	case 2, 3, 6, 7:
		goto au
	default:
		p = k
		a9 = K
		aj = K
		ba = T
	case 17:
		al = T
		goto e
	}
E:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 18 < uint32(bb) {
		aJ = K
		goto q
	}
	if int32(1)<<(uint(bb)%32)&408 == 0 {
		goto av
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if ef != 0 {
		goto aw
	}
	eh = h
ax:
	b7 = *(*int32)(unsafe.Add(a, uint32(eh)+20))
	if b7 == 0 {
		aJ = h
		goto q
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if hZ != 1 {
		aJ = h
		goto q
	}
	b8 = b7
	ei = 2
ay:
	h0 = *(*int32)(unsafe.Add(a, uint32(b8)+40))
	if 0 <= h0 {
		aJ = h
		goto q
	}
	U = b8
	av = ei
	b9 = h
R:
	if U == p {
		goto az
	}
	if aj < 2 {
		goto F
	}
	if av != 3 {
		goto F
	}
	em = p
aA:
	ca = *(*int32)(unsafe.Add(a, uint32(em)+20))
	if ca == 0 {
		goto F
	}
	if ca != U {
		em = ca
		goto aA
	}
	c = 1
a:
	if c == -2 {
		goto S
	}
	if 0 <= c {
		goto S
	}
	if a5 == a4 {
		as = a5
		goto T
	}
	bg = s<<2 + l0 + 8
	cn = s
aB:
	l = *(*int32)(unsafe.Add(a, uint32(bg-4)))
	i = *(*int32)(unsafe.Add(a, uint32(bg)))
	L = 0
	if l == L {
		goto aC
	}
	if i == 0 {
		goto aD
	}
	if l == i {
		goto aE
	}
	X = 1
	it = *(*int32)(unsafe.Add(a, uint32(l)+4))
	switch it - X {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2, 3, 6, 7:
		goto aH
	default:
		q = l
		bk = L
		am = L
		bl = X
	case 17:
		ao = X
		goto f
	}
G:
	bm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 18 < uint32(bm) {
		aM = L
		goto r
	}
	if int32(1)<<(uint(bm)%32)&408 == 0 {
		goto aI
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if e5 != 0 {
		goto aJ
	}
	e7 = i
aK:
	cs = *(*int32)(unsafe.Add(a, uint32(e7)+20))
	if cs == 0 {
		aM = i
		goto r
	}
	iD = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if iD != 1 {
		aM = i
		goto r
	}
	ct = cs
	e8 = 2
aL:
	iE = *(*int32)(unsafe.Add(a, uint32(ct)+40))
	if 0 <= iE {
		aM = i
		goto r
	}
	Y = ct
	ax = e8
	cu = i
U:
	if Y == q {
		goto aM
	}
	if am < 2 {
		goto H
	}
	if ax != 3 {
		goto H
	}
	fc = q
aN:
	cv = *(*int32)(unsafe.Add(a, uint32(fc)+20))
	if cv == 0 {
		goto H
	}
	if cv != Y {
		fc = cv
		goto aN
	}
	d = 1
b:
	if d == -2 {
		goto V
	}
	if 0 <= d {
		goto V
	}
	fP = cn + 1
	if l1-3 != fP {
		bg = bg + 4
		cn = fP
		goto aB
	}
	as = a4
T:
	if uint32(as-1) <= uint32(s) {
		aQ = as
		goto v
	}
	c3 = 2
	bC = l0 + s<<(uint(c3)%32)
	bD = as<<(uint(c3)%32) + l0 - 4
	c4 = as - c3
	gI = s
aO:
	jJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	jK = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = jK
	*(*int32)(unsafe.Add(a, uint32(bD))) = jJ
	gJ = 4
	gK = 1
	gL = gI + gK
	if uint32(gL) < uint32(c4) {
		bC = bC + gJ
		bD = bD - gJ
		c4 = c4 - gK
		gI = gL
		goto aO
	}
	aQ = as
v:
	O = aQ - s
u:
	if uint32(l3) < uint32(bI) {
		goto aP
	}
	aR = bI
aQ:
	if uint32(aR) <= uint32(O) {
		goto aR
	}
	aB = l0 + s<<2
	if uint32(O) < uint32(aR) {
		goto aS
	}
aT:
	jO = *(*int32)(unsafe.Add(a, uint32(l6)))
	db = aR
	g1 = jO
aU:
	jP = *(*int32)(unsafe.Add(a, uint32(l5)))
	g2 = 3
	*(*int32)(unsafe.Add(a, uint32(l4+jP<<(uint(g2)%32)))) = g1
	jQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4+jQ<<(uint(g2)%32))+4)) = db
	jR = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = jR + 1
	jS = *(*int32)(unsafe.Add(a, uint32(l6)))
	g3 = jS + db
	*(*int32)(unsafe.Add(a, uint32(l6))) = g3
	if l1 == g3 {
		goto aV
	}
	hb = 1
aW:
	return hb
ao:
	aD = 2
	df = l0 + de<<(uint(aD)%32)
	g = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = l0 + l1<<(uint(aD)%32) - 4
	f = *(*int32)(unsafe.Add(a, uint32(dg)))
	J = 0
	if g == J {
		goto aX
	}
	if f == 0 {
		goto aY
	}
	if g == f {
		goto aZ
	}
	P = 1
	hc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch hc - P {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2, 3, 6, 7:
		goto a2
	default:
		o = g
		aX = J
		ag = J
		aY = P
	case 17:
		ai = P
		goto g
	}
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 18 < uint32(aZ) {
		aG = J
		goto s
	}
	if int32(1)<<(uint(aZ)%32)&408 == 0 {
		goto a3
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if dn != 0 {
		goto a4
	}
	dp = f
a5:
	bN = *(*int32)(unsafe.Add(a, uint32(dp)+20))
	if bN == 0 {
		aG = f
		goto s
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if hm != 1 {
		aG = f
		goto s
	}
	bO = bN
	dq = 2
a6:
	hn = *(*int32)(unsafe.Add(a, uint32(bO)+40))
	if 0 <= hn {
		aG = f
		goto s
	}
	Q = bO
	at = dq
	bP = f
W:
	if Q == o {
		goto a7
	}
	if ag < 2 {
		goto J
	}
	if at != 3 {
		goto J
	}
	du = o
a8:
	bQ = *(*int32)(unsafe.Add(a, uint32(du)+20))
	if bQ == 0 {
		goto J
	}
	if bQ != Q {
		du = bQ
		goto a8
	}
	b = 1
c:
	if b == -2 {
		O = aD
		goto u
	}
	if 0 <= b {
		O = aD
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = g
	*(*int32)(unsafe.Add(a, uint32(df))) = f
	O = aD
	goto u
aX:
	b = -2
	goto c
aY:
	b = -2
	goto c
aZ:
	b = 0
	goto c
g:
	b = ai
	goto c
h:
	ht = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if ht == u {
		goto a9
	}
	hu = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if hu == u {
		goto ba
	}
	a1 = 0
	dw = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if dw != 0 {
		goto bb
	}
	C = a1
	dA = t
bc:
	dB = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if dB != 0 {
		goto bd
	}
	dF = u
	ah = a1
be:
	if dF != dA {
		goto bf
	}
	if ah <= C {
		bV = u
		au = ah
		goto X
	}
	dG = (ah - C) & 7
	if dG == 0 {
		goto bg
	}
	dH = ah
	dI = u
	dJ = dG
bh:
	dK = 1
	dL = dH - dK
	dM = *(*int32)(unsafe.Add(a, uint32(dI)+20))
	dN = dJ - dK
	if dN != 0 {
		dH = dL
		dI = dM
		dJ = dN
		goto bh
	}
	dO = dL
	bU = dM
bi:
	if 4294967288 < uint32(C-ah) {
		bV = bU
		au = C
		goto X
	}
	dP = dO
	dQ = bU
bj:
	hv = *(*int32)(unsafe.Add(a, uint32(dQ)+20))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+20))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+20))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+20))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+20))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(hB)+20))
	dS = dP - 8
	if C < dS {
		dP = dS
		dQ = dR
		goto bj
	}
	bV = dR
	au = C
X:
	if C <= au {
		bX = t
		goto Y
	}
	dT = (C - au) & 7
	if dT == 0 {
		goto bk
	}
	dU = C
	dV = t
	dW = dT
bl:
	dX = 1
	dY = dU - dX
	dZ = *(*int32)(unsafe.Add(a, uint32(dV)+20))
	d0 = dW - dX
	if d0 != 0 {
		dU = dY
		dV = dZ
		dW = d0
		goto bl
	}
	d1 = dY
	bW = dZ
bm:
	if 4294967288 < uint32(au-C) {
		bX = bW
		goto Y
	}
	d2 = d1
	d3 = bW
bn:
	hC = *(*int32)(unsafe.Add(a, uint32(d3)+20))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+20))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+20))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+20))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+20))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(hI)+20))
	d5 = d2 - 8
	if au < d5 {
		d2 = d5
		d3 = d4
		goto bn
	}
	bX = d4
Y:
	R = bX
	S = bV
bo:
	bY = *(*int32)(unsafe.Add(a, uint32(S)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if bY == bZ {
		goto bp
	}
	if bY == 0 {
		goto bq
	}
	if bZ != 0 {
		R = bZ
		S = bY
		goto bo
	}
	b = -2
	goto c
K:
	t = f
	u = g
	goto h
w:
	o = aU
	aX = g
	ag = aV
	aY = aW
	goto I
Z:
	aU = dl
	aV = dm
	aW = 0
	goto w
a1:
	hj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dl = hj
	dm = 1
	goto Z
a2:
	dh = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if dh != 0 {
		goto br
	}
	dj = g
bs:
	bL = *(*int32)(unsafe.Add(a, uint32(dj)+20))
	if bL == 0 {
		goto bt
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if hh != 1 {
		goto bu
	}
	bM = bL
	dk = 2
bv:
	hi = *(*int32)(unsafe.Add(a, uint32(bM)+40))
	if hi < 0 {
		dl = bM
		dm = dk
		goto Z
	}
	aU = g
	aV = 0
	aW = P
	goto w
a0:
	hd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if hd != 1 {
		goto bw
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 0 <= bJ {
		goto K
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if 0 <= bK {
		goto K
	}
	he = *(*int32)(unsafe.Add(a, uint32(g)+32))
	hf = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if he != hf {
		goto K
	}
	if bK < bJ {
		goto bx
	}
	if bK <= bJ {
		goto by
	}
	b = -1
	goto c
bw:
	o = g
	aX = J
	ag = J
	aY = P
	goto I
bx:
	b = 1
	goto c
by:
	o = g
	aX = J
	ag = J
	aY = P
	goto I
br:
	aE = dh
bz:
	hg = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if hg == 1 {
		bM = aE
		dk = 3
		goto bv
	}
	di = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	if di != 0 {
		aE = di
		goto bz
	}
	dj = aE
	goto bs
bt:
	aU = g
	aV = J
	aW = P
	goto w
bu:
	aU = g
	aV = J
	aW = P
	goto w
x:
	hp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if hp != 1 {
		t = B
		u = o
		goto h
	}
	hq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if hq != 1 {
		t = B
		u = o
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if 0 <= bS {
		t = B
		u = o
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if 0 <= bT {
		t = B
		u = o
		goto h
	}
	hr = *(*int32)(unsafe.Add(a, uint32(o)+32))
	hs = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if hr != hs {
		t = B
		u = o
		goto h
	}
	if bT < bS {
		goto bA
	}
	if bT <= bS {
		t = B
		u = o
		goto h
	}
	b = -1
	goto c
s:
	if aY != 0 {
		B = f
		goto x
	}
	Q = f
	at = 0
	bP = aG
	goto W
a3:
	if aZ == 2 {
		hk = *(*int32)(unsafe.Add(a, uint32(f)+20))
		Q = hk
		at = 1
		bP = f
		goto W
	}
	if aZ != 18 {
		aG = J
		goto s
	}
	b = 1
	goto c
a4:
	aF = dn
bB:
	hl = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if hl == 1 {
		bO = aF
		dq = 3
		goto a6
	}
	do = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	if do != 0 {
		aF = do
		goto bB
	}
	dp = aF
	goto a5
a7:
	if at == ag {
		goto bC
	}
	if ag < at {
		goto bD
	}
	dt = -1
bE:
	b = dt
	goto c
bC:
	dr = bP
bF:
	ds = -1
	a0 = *(*int32)(unsafe.Add(a, uint32(dr)+28))
	if a0 == 0 {
		ai = ds
		goto g
	}
	if a0 == aX {
		goto bG
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if ho != 1 {
		dr = a0
		goto bF
	}
	ai = ds
	goto g
bG:
	b = 1
	goto c
bD:
	dt = 1
	goto bE
J:
	if ag != 3 {
		B = Q
		goto x
	}
	if at < 2 {
		B = Q
		goto x
	}
	dv = Q
bH:
	bR = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	if bR == 0 {
		B = Q
		goto x
	}
	if bR != o {
		dv = bR
		goto bH
	}
	ai = -1
	goto g
bA:
	b = 1
	goto c
a9:
	b = 1
	goto c
ba:
	b = -1
	goto c
bb:
	a2 = dw
	dx = a1
bI:
	if a2 == u {
		ai = 1
		goto g
	}
	dy = dx + 1
	dz = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if dz != 0 {
		a2 = dz
		dx = dy
		goto bI
	}
	C = dy
	dA = a2
	goto bc
bd:
	a3 = dB
	dC = a1
bJ:
	if t == a3 {
		goto bK
	}
	dD = dC + 1
	dE = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if dE != 0 {
		a3 = dE
		dC = dD
		goto bJ
	}
	dF = a3
	ah = dD
	goto be
bK:
	b = -1
	goto c
bf:
	b = -2
	goto c
bg:
	dO = ah
	bU = u
	goto bi
bk:
	d1 = C
	bW = t
	goto bm
bp:
	hJ = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if S == hJ {
		ai = 1
		goto g
	}
	hK = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if hK == S {
		goto bL
	}
	hL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if hL != 1 {
		goto m
	}
	hM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if hM != 1 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+40))
	if 0 <= b0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+40))
	if 0 <= b1 {
		goto m
	}
	hN = *(*int32)(unsafe.Add(a, uint32(S)+32))
	hO = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if hN != hO {
		goto m
	}
	if b1 < b0 {
		goto bM
	}
	if b1 <= b0 {
		goto m
	}
	b = -1
	goto c
bq:
	b = -2
	goto c
bL:
	b = -1
	goto c
m:
	d6 = S
bN:
	b2 = *(*int32)(unsafe.Add(a, uint32(d6)+24))
	if b2 == 0 {
		goto bO
	}
	if R != b2 {
		d6 = b2
		goto bN
	}
	ai = 1
	goto g
bM:
	b = 1
	goto c
bO:
	b = -1
	goto c
V:
	as = cn + 2
	goto T
S:
	if a5 == a4 {
		aQ = a5
		goto v
	}
	br = s<<2 + l0 + 8
	cI = s
bP:
	n = *(*int32)(unsafe.Add(a, uint32(br-4)))
	j = *(*int32)(unsafe.Add(a, uint32(br)))
	N = 0
	if n == N {
		goto bQ
	}
	if j == 0 {
		goto bR
	}
	if n == j {
		goto bS
	}
	ab = 1
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	switch i6 - ab {
	case 0:
		goto bT
	case 1:
		goto bU
	case 2, 3, 6, 7:
		goto bV
	default:
		r = n
		bv = N
		ap = N
		bw = ab
	case 17:
		ar = ab
		goto i
	}
L:
	bx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 18 < uint32(bx) {
		aP = N
		goto t
	}
	if int32(1)<<(uint(bx)%32)&408 == 0 {
		goto bW
	}
	fW = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if fW != 0 {
		goto bX
	}
	fY = j
bY:
	cN = *(*int32)(unsafe.Add(a, uint32(fY)+20))
	if cN == 0 {
		aP = j
		goto t
	}
	jg = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if jg != 1 {
		aP = j
		goto t
	}
	cO = cN
	fZ = 2
bZ:
	jh = *(*int32)(unsafe.Add(a, uint32(cO)+40))
	if 0 <= jh {
		aP = j
		goto t
	}
	ac = cO
	az = fZ
	cP = j
aa:
	if ac == r {
		goto b0
	}
	if ap < 2 {
		goto M
	}
	if az != 3 {
		goto M
	}
	f3 = r
b1:
	cQ = *(*int32)(unsafe.Add(a, uint32(f3)+20))
	if cQ == 0 {
		goto M
	}
	if cQ != ac {
		f3 = cQ
		goto b1
	}
	e = 1
d:
	if base.B2i32(e != -2)&base.B2i32(e < 0) != 0 {
		goto b2
	}
	gH = cI + 1
	if l1-3 != gH {
		br = br + 4
		cI = gH
		goto bP
	}
	aQ = a4
	goto v
ap:
	c = -2
	goto a
aq:
	c = -2
	goto a
ar:
	c = 0
	goto a
e:
	c = al
	goto a
j:
	h6 = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if h6 == w {
		goto b3
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if h7 == w {
		goto b4
	}
	bd = 0
	eo = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if eo != 0 {
		goto b5
	}
	E = bd
	es = v
b6:
	et = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if et != 0 {
		goto b7
	}
	ex = w
	ak = bd
b8:
	if ex != es {
		goto b9
	}
	if ak <= E {
		cf = w
		aw = ak
		goto ab
	}
	ey = (ak - E) & 7
	if ey == 0 {
		goto ca
	}
	ez = ak
	eA = w
	eB = ey
cb:
	eC = 1
	eD = ez - eC
	eE = *(*int32)(unsafe.Add(a, uint32(eA)+20))
	eF = eB - eC
	if eF != 0 {
		ez = eD
		eA = eE
		eB = eF
		goto cb
	}
	eG = eD
	ce = eE
cc:
	if 4294967288 < uint32(E-ak) {
		cf = ce
		aw = E
		goto ab
	}
	eH = eG
	eI = ce
cd:
	h8 = *(*int32)(unsafe.Add(a, uint32(eI)+20))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+20))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+20))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+20))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+20))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+20))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(ie)+20))
	eK = eH - 8
	if E < eK {
		eH = eK
		eI = eJ
		goto cd
	}
	cf = eJ
	aw = E
ab:
	if E <= aw {
		ch = v
		goto ac
	}
	eL = (E - aw) & 7
	if eL == 0 {
		goto ce
	}
	eM = E
	eN = v
	eO = eL
cf:
	eP = 1
	eQ = eM - eP
	eR = *(*int32)(unsafe.Add(a, uint32(eN)+20))
	eS = eO - eP
	if eS != 0 {
		eM = eQ
		eN = eR
		eO = eS
		goto cf
	}
	eT = eQ
	cg = eR
cg:
	if 4294967288 < uint32(aw-E) {
		ch = cg
		goto ac
	}
	eU = eT
	eV = cg
ch:
	ig = *(*int32)(unsafe.Add(a, uint32(eV)+20))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+20))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+20))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+20))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+20))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+20))
	im = *(*int32)(unsafe.Add(a, uint32(il)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(im)+20))
	eX = eU - 8
	if aw < eX {
		eU = eX
		eV = eW
		goto ch
	}
	ch = eW
ac:
	V = ch
	W = cf
ci:
	ci = *(*int32)(unsafe.Add(a, uint32(W)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if ci == cj {
		goto cj
	}
	if ci == 0 {
		goto ck
	}
	if cj != 0 {
		V = cj
		W = ci
		goto ci
	}
	c = -2
	goto a
N:
	v = h
	w = k
	goto j
y:
	p = a6
	a9 = k
	aj = a7
	ba = a8
	goto E
ad:
	a6 = ed
	a7 = ee
	a8 = 0
	goto y
at:
	hW = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ed = hW
	ee = 1
	goto ad
au:
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if d9 != 0 {
		goto cl
	}
	eb = k
cm:
	b5 = *(*int32)(unsafe.Add(a, uint32(eb)+20))
	if b5 == 0 {
		goto cn
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if hU != 1 {
		goto co
	}
	b6 = b5
	ec = 2
cp:
	hV = *(*int32)(unsafe.Add(a, uint32(b6)+40))
	if hV < 0 {
		ed = b6
		ee = ec
		goto ad
	}
	a6 = k
	a7 = 0
	a8 = T
	goto y
as:
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if hQ != 1 {
		goto cq
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if 0 <= b3 {
		goto N
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if 0 <= b4 {
		goto N
	}
	hR = *(*int32)(unsafe.Add(a, uint32(k)+32))
	hS = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if hR != hS {
		goto N
	}
	if b4 < b3 {
		goto cr
	}
	if b4 <= b3 {
		goto cs
	}
	c = -1
	goto a
cq:
	p = k
	a9 = K
	aj = K
	ba = T
	goto E
cr:
	c = 1
	goto a
cs:
	p = k
	a9 = K
	aj = K
	ba = T
	goto E
cl:
	aH = d9
ct:
	hT = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if hT == 1 {
		b6 = aH
		ec = 3
		goto cp
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	if ea != 0 {
		aH = ea
		goto ct
	}
	eb = aH
	goto cm
cn:
	a6 = k
	a7 = K
	a8 = T
	goto y
co:
	a6 = k
	a7 = K
	a8 = T
	goto y
z:
	h2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if h2 != 1 {
		v = D
		w = p
		goto j
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if h3 != 1 {
		v = D
		w = p
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if 0 <= cc {
		v = D
		w = p
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(D)+40))
	if 0 <= cd {
		v = D
		w = p
		goto j
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	h5 = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if h4 != h5 {
		v = D
		w = p
		goto j
	}
	if cd < cc {
		goto cu
	}
	if cd <= cc {
		v = D
		w = p
		goto j
	}
	c = -1
	goto a
q:
	if ba != 0 {
		D = h
		goto z
	}
	U = h
	av = 0
	b9 = aJ
	goto R
av:
	if bb == 2 {
		hX = *(*int32)(unsafe.Add(a, uint32(h)+20))
		U = hX
		av = 1
		b9 = h
		goto R
	}
	if bb != 18 {
		aJ = K
		goto q
	}
	c = 1
	goto a
aw:
	aI = ef
cv:
	hY = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if hY == 1 {
		b8 = aI
		ei = 3
		goto ay
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	if eg != 0 {
		aI = eg
		goto cv
	}
	eh = aI
	goto ax
az:
	if av == aj {
		goto cw
	}
	if aj < av {
		goto cx
	}
	el = -1
cy:
	c = el
	goto a
cw:
	ej = b9
cz:
	ek = -1
	bc = *(*int32)(unsafe.Add(a, uint32(ej)+28))
	if bc == 0 {
		al = ek
		goto e
	}
	if bc == a9 {
		goto cA
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if h1 != 1 {
		ej = bc
		goto cz
	}
	al = ek
	goto e
cA:
	c = 1
	goto a
cx:
	el = 1
	goto cy
F:
	if aj != 3 {
		D = U
		goto z
	}
	if av < 2 {
		D = U
		goto z
	}
	en = U
cB:
	cb = *(*int32)(unsafe.Add(a, uint32(en)+20))
	if cb == 0 {
		D = U
		goto z
	}
	if cb != p {
		en = cb
		goto cB
	}
	al = -1
	goto e
cu:
	c = 1
	goto a
b3:
	c = 1
	goto a
b4:
	c = -1
	goto a
b5:
	be = eo
	ep = bd
cC:
	if be == w {
		al = 1
		goto e
	}
	eq = ep + 1
	er = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if er != 0 {
		be = er
		ep = eq
		goto cC
	}
	E = eq
	es = be
	goto b6
b7:
	bf = et
	eu = bd
cD:
	if v == bf {
		goto cE
	}
	ev = eu + 1
	ew = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if ew != 0 {
		bf = ew
		eu = ev
		goto cD
	}
	ex = bf
	ak = ev
	goto b8
cE:
	c = -1
	goto a
b9:
	c = -2
	goto a
ca:
	eG = ak
	ce = w
	goto cc
ce:
	eT = E
	cg = v
	goto cg
cj:
	in = *(*int32)(unsafe.Add(a, uint32(V)+28))
	if W == in {
		al = 1
		goto e
	}
	io = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if io == W {
		goto cF
	}
	ip = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if ip != 1 {
		goto n
	}
	iq = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if iq != 1 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)+40))
	if 0 <= ck {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if 0 <= cl {
		goto n
	}
	ir = *(*int32)(unsafe.Add(a, uint32(W)+32))
	is = *(*int32)(unsafe.Add(a, uint32(V)+32))
	if ir != is {
		goto n
	}
	if cl < ck {
		goto cG
	}
	if cl <= ck {
		goto n
	}
	c = -1
	goto a
ck:
	c = -2
	goto a
cF:
	c = -1
	goto a
n:
	eY = W
cH:
	cm = *(*int32)(unsafe.Add(a, uint32(eY)+24))
	if cm == 0 {
		goto cI
	}
	if V != cm {
		eY = cm
		goto cH
	}
	al = 1
	goto e
cG:
	c = 1
	goto a
cI:
	c = -1
	goto a
aC:
	d = -2
	goto b
aD:
	d = -2
	goto b
aE:
	d = 0
	goto b
f:
	d = ao
	goto b
k:
	iK = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if iK == y {
		goto cJ
	}
	iL = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if iL == y {
		goto cK
	}
	bo = 0
	fe = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if fe != 0 {
		goto cL
	}
	G = bo
	fi = x
cM:
	fj = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if fj != 0 {
		goto cN
	}
	fn = y
	an = bo
cO:
	if fn != fi {
		goto cP
	}
	if an <= G {
		cA = y
		ay = an
		goto ae
	}
	fo = (an - G) & 7
	if fo == 0 {
		goto cQ
	}
	fp = an
	fq = y
	fr = fo
cR:
	fs = 1
	ft = fp - fs
	fu = *(*int32)(unsafe.Add(a, uint32(fq)+20))
	fv = fr - fs
	if fv != 0 {
		fp = ft
		fq = fu
		fr = fv
		goto cR
	}
	fw = ft
	cz = fu
cS:
	if 4294967288 < uint32(G-an) {
		cA = cz
		ay = G
		goto ae
	}
	fx = fw
	fy = cz
cT:
	iM = *(*int32)(unsafe.Add(a, uint32(fy)+20))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+20))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+20))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+20))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+20))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+20))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(iS)+20))
	fA = fx - 8
	if G < fA {
		fx = fA
		fy = fz
		goto cT
	}
	cA = fz
	ay = G
ae:
	if G <= ay {
		cC = x
		goto af
	}
	fB = (G - ay) & 7
	if fB == 0 {
		goto cU
	}
	fC = G
	fD = x
	fE = fB
cV:
	fF = 1
	fG = fC - fF
	fH = *(*int32)(unsafe.Add(a, uint32(fD)+20))
	fI = fE - fF
	if fI != 0 {
		fC = fG
		fD = fH
		fE = fI
		goto cV
	}
	fJ = fG
	cB = fH
cW:
	if 4294967288 < uint32(ay-G) {
		cC = cB
		goto af
	}
	fK = fJ
	fL = cB
cX:
	iT = *(*int32)(unsafe.Add(a, uint32(fL)+20))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+20))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+20))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+20))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+20))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+20))
	fM = *(*int32)(unsafe.Add(a, uint32(iZ)+20))
	fN = fK - 8
	if ay < fN {
		fK = fN
		fL = fM
		goto cX
	}
	cC = fM
af:
	Z = cC
	aa = cA
cY:
	cD = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if cD == cE {
		goto cZ
	}
	if cD == 0 {
		goto c0
	}
	if cE != 0 {
		Z = cE
		aa = cD
		goto cY
	}
	d = -2
	goto b
O:
	x = i
	y = l
	goto k
A:
	q = bh
	bk = l
	am = bi
	bl = bj
	goto G
ag:
	bh = e3
	bi = e4
	bj = 0
	goto A
aG:
	iA = *(*int32)(unsafe.Add(a, uint32(l)+20))
	e3 = iA
	e4 = 1
	goto ag
aH:
	eZ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if eZ != 0 {
		goto c1
	}
	e1 = l
c2:
	cq = *(*int32)(unsafe.Add(a, uint32(e1)+20))
	if cq == 0 {
		goto c3
	}
	iy = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if iy != 1 {
		goto c4
	}
	cr = cq
	e2 = 2
c5:
	iz = *(*int32)(unsafe.Add(a, uint32(cr)+40))
	if iz < 0 {
		e3 = cr
		e4 = e2
		goto ag
	}
	bh = l
	bi = 0
	bj = X
	goto A
aF:
	iu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if iu != 1 {
		goto c6
	}
	co = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if 0 <= co {
		goto O
	}
	cp = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if 0 <= cp {
		goto O
	}
	iv = *(*int32)(unsafe.Add(a, uint32(l)+32))
	iw = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if iv != iw {
		goto O
	}
	if cp < co {
		goto c7
	}
	if cp <= co {
		goto c8
	}
	d = -1
	goto b
c6:
	q = l
	bk = L
	am = L
	bl = X
	goto G
c7:
	d = 1
	goto b
c8:
	q = l
	bk = L
	am = L
	bl = X
	goto G
c1:
	aK = eZ
c9:
	ix = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if ix == 1 {
		cr = aK
		e2 = 3
		goto c5
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	if e0 != 0 {
		aK = e0
		goto c9
	}
	e1 = aK
	goto c2
c3:
	bh = l
	bi = L
	bj = X
	goto A
c4:
	bh = l
	bi = L
	bj = X
	goto A
B:
	iG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if iG != 1 {
		x = F
		y = q
		goto k
	}
	iH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if iH != 1 {
		x = F
		y = q
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if 0 <= cx {
		x = F
		y = q
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(F)+40))
	if 0 <= cy {
		x = F
		y = q
		goto k
	}
	iI = *(*int32)(unsafe.Add(a, uint32(q)+32))
	iJ = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if iI != iJ {
		x = F
		y = q
		goto k
	}
	if cy < cx {
		goto da
	}
	if cy <= cx {
		x = F
		y = q
		goto k
	}
	d = -1
	goto b
r:
	if bl != 0 {
		F = i
		goto B
	}
	Y = i
	ax = 0
	cu = aM
	goto U
aI:
	if bm == 2 {
		iB = *(*int32)(unsafe.Add(a, uint32(i)+20))
		Y = iB
		ax = 1
		cu = i
		goto U
	}
	if bm != 18 {
		aM = L
		goto r
	}
	d = 1
	goto b
aJ:
	aL = e5
db:
	iC = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if iC == 1 {
		ct = aL
		e8 = 3
		goto aL
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)+28))
	if e6 != 0 {
		aL = e6
		goto db
	}
	e7 = aL
	goto aK
aM:
	if ax == am {
		goto dc
	}
	if am < ax {
		goto dd
	}
	fb = -1
de:
	d = fb
	goto b
dc:
	e9 = cu
df:
	fa = -1
	bn = *(*int32)(unsafe.Add(a, uint32(e9)+28))
	if bn == 0 {
		ao = fa
		goto f
	}
	if bn == bk {
		goto dg
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if iF != 1 {
		e9 = bn
		goto df
	}
	ao = fa
	goto f
dg:
	d = 1
	goto b
dd:
	fb = 1
	goto de
H:
	if am != 3 {
		F = Y
		goto B
	}
	if ax < 2 {
		F = Y
		goto B
	}
	fd = Y
dh:
	cw = *(*int32)(unsafe.Add(a, uint32(fd)+20))
	if cw == 0 {
		F = Y
		goto B
	}
	if cw != q {
		fd = cw
		goto dh
	}
	ao = -1
	goto f
da:
	d = 1
	goto b
cJ:
	d = 1
	goto b
cK:
	d = -1
	goto b
cL:
	bp = fe
	ff = bo
di:
	if bp == y {
		ao = 1
		goto f
	}
	fg = ff + 1
	fh = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	if fh != 0 {
		bp = fh
		ff = fg
		goto di
	}
	G = fg
	fi = bp
	goto cM
cN:
	bq = fj
	fk = bo
dj:
	if x == bq {
		goto dk
	}
	fl = fk + 1
	fm = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	if fm != 0 {
		bq = fm
		fk = fl
		goto dj
	}
	fn = bq
	an = fl
	goto cO
dk:
	d = -1
	goto b
cP:
	d = -2
	goto b
cQ:
	fw = an
	cz = y
	goto cS
cU:
	fJ = G
	cB = x
	goto cW
cZ:
	i0 = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	if aa == i0 {
		ao = 1
		goto f
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if i1 == aa {
		goto dl
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if i2 != 1 {
		goto o
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if i3 != 1 {
		goto o
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if 0 <= cF {
		goto o
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if 0 <= cG {
		goto o
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	i5 = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if i4 != i5 {
		goto o
	}
	if cG < cF {
		goto dm
	}
	if cG <= cF {
		goto o
	}
	d = -1
	goto b
c0:
	d = -2
	goto b
dl:
	d = -1
	goto b
o:
	fO = aa
dn:
	cH = *(*int32)(unsafe.Add(a, uint32(fO)+24))
	if cH == 0 {
		goto do
	}
	if Z != cH {
		fO = cH
		goto dn
	}
	ao = 1
	goto f
dm:
	d = 1
	goto b
do:
	d = -1
	goto b
b2:
	aQ = cI + 2
	goto v
bQ:
	e = -2
	goto d
bR:
	e = -2
	goto d
bS:
	e = 0
	goto d
i:
	e = ar
	goto d
l:
	jn = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if jn == A {
		goto dp
	}
	jo = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if jo == A {
		goto dq
	}
	bz = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if f5 != 0 {
		goto dr
	}
	I = bz
	f9 = z
ds:
	ga = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ga != 0 {
		goto dt
	}
	ge = A
	aq = bz
du:
	if ge != f9 {
		goto dv
	}
	if aq <= I {
		cV = A
		aA = aq
		goto ah
	}
	gf = (aq - I) & 7
	if gf == 0 {
		goto dw
	}
	gg = aq
	gh = A
	gi = gf
dx:
	gj = 1
	gk = gg - gj
	gl = *(*int32)(unsafe.Add(a, uint32(gh)+20))
	gm = gi - gj
	if gm != 0 {
		gg = gk
		gh = gl
		gi = gm
		goto dx
	}
	gn = gk
	cU = gl
dy:
	if 4294967288 < uint32(I-aq) {
		cV = cU
		aA = I
		goto ah
	}
	gp = gn
	gq = cU
dz:
	jp = *(*int32)(unsafe.Add(a, uint32(gq)+20))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+20))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+20))
	js = *(*int32)(unsafe.Add(a, uint32(jr)+20))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+20))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+20))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+20))
	gr = *(*int32)(unsafe.Add(a, uint32(jv)+20))
	gs = gp - 8
	if I < gs {
		gp = gs
		gq = gr
		goto dz
	}
	cV = gr
	aA = I
ah:
	if I <= aA {
		cX = z
		goto ai
	}
	gt = (I - aA) & 7
	if gt == 0 {
		goto dA
	}
	gu = I
	gv = z
	gw = gt
dB:
	gx = 1
	gy = gu - gx
	gz = *(*int32)(unsafe.Add(a, uint32(gv)+20))
	gA = gw - gx
	if gA != 0 {
		gu = gy
		gv = gz
		gw = gA
		goto dB
	}
	gB = gy
	cW = gz
dC:
	if 4294967288 < uint32(aA-I) {
		cX = cW
		goto ai
	}
	gC = gB
	gD = cW
dD:
	jw = *(*int32)(unsafe.Add(a, uint32(gD)+20))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+20))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+20))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+20))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+20))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+20))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+20))
	gE = *(*int32)(unsafe.Add(a, uint32(jC)+20))
	gF = gC - 8
	if aA < gF {
		gC = gF
		gD = gE
		goto dD
	}
	cX = gE
ai:
	ad = cX
	ae = cV
dE:
	cY = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if cY == cZ {
		goto dF
	}
	if cY == 0 {
		goto dG
	}
	if cZ != 0 {
		ad = cZ
		ae = cY
		goto dE
	}
	e = -2
	goto d
P:
	z = j
	A = n
	goto l
C:
	r = bs
	bv = n
	ap = bt
	bw = bu
	goto L
aj:
	bs = fU
	bt = fV
	bu = 0
	goto C
bU:
	jd = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fU = jd
	fV = 1
	goto aj
bV:
	fQ = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if fQ != 0 {
		goto dH
	}
	fS = n
dI:
	cL = *(*int32)(unsafe.Add(a, uint32(fS)+20))
	if cL == 0 {
		goto dJ
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if jb != 1 {
		goto dK
	}
	cM = cL
	fT = 2
dL:
	jc = *(*int32)(unsafe.Add(a, uint32(cM)+40))
	if jc < 0 {
		fU = cM
		fV = fT
		goto aj
	}
	bs = n
	bt = 0
	bu = ab
	goto C
bT:
	i7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if i7 != 1 {
		goto dM
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if 0 <= cJ {
		goto P
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if 0 <= cK {
		goto P
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if i8 != i9 {
		goto P
	}
	if cK < cJ {
		goto dN
	}
	if cK <= cJ {
		goto dO
	}
	e = -1
	goto d
dM:
	r = n
	bv = N
	ap = N
	bw = ab
	goto L
dN:
	e = 1
	goto d
dO:
	r = n
	bv = N
	ap = N
	bw = ab
	goto L
dH:
	aN = fQ
dP:
	ja = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if ja == 1 {
		cM = aN
		fT = 3
		goto dL
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	if fR != 0 {
		aN = fR
		goto dP
	}
	fS = aN
	goto dI
dJ:
	bs = n
	bt = N
	bu = ab
	goto C
dK:
	bs = n
	bt = N
	bu = ab
	goto C
D:
	jj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if jj != 1 {
		z = H
		A = r
		goto l
	}
	jk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if jk != 1 {
		z = H
		A = r
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(r)+40))
	if 0 <= cS {
		z = H
		A = r
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(H)+40))
	if 0 <= cT {
		z = H
		A = r
		goto l
	}
	jl = *(*int32)(unsafe.Add(a, uint32(r)+32))
	jm = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if jl != jm {
		z = H
		A = r
		goto l
	}
	if cT < cS {
		goto dQ
	}
	if cT <= cS {
		z = H
		A = r
		goto l
	}
	e = -1
	goto d
t:
	if bw != 0 {
		H = j
		goto D
	}
	ac = j
	az = 0
	cP = aP
	goto aa
bW:
	if bx == 2 {
		je = *(*int32)(unsafe.Add(a, uint32(j)+20))
		ac = je
		az = 1
		cP = j
		goto aa
	}
	if bx != 18 {
		aP = N
		goto t
	}
	e = 1
	goto d
bX:
	aO = fW
dR:
	jf = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if jf == 1 {
		cO = aO
		fZ = 3
		goto bZ
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	if fX != 0 {
		aO = fX
		goto dR
	}
	fY = aO
	goto bY
b0:
	if az == ap {
		goto dS
	}
	if ap < az {
		goto dT
	}
	f2 = -1
dU:
	e = f2
	goto d
dS:
	f0 = cP
dV:
	f1 = -1
	by = *(*int32)(unsafe.Add(a, uint32(f0)+28))
	if by == 0 {
		ar = f1
		goto i
	}
	if by == bv {
		goto dW
	}
	ji = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if ji != 1 {
		f0 = by
		goto dV
	}
	ar = f1
	goto i
dW:
	e = 1
	goto d
dT:
	f2 = 1
	goto dU
M:
	if ap != 3 {
		H = ac
		goto D
	}
	if az < 2 {
		H = ac
		goto D
	}
	f4 = ac
dX:
	cR = *(*int32)(unsafe.Add(a, uint32(f4)+20))
	if cR == 0 {
		H = ac
		goto D
	}
	if cR != r {
		f4 = cR
		goto dX
	}
	ar = -1
	goto i
dQ:
	e = 1
	goto d
dp:
	e = 1
	goto d
dq:
	e = -1
	goto d
dr:
	bA = f5
	f6 = bz
dY:
	if bA == A {
		ar = 1
		goto i
	}
	f7 = f6 + 1
	f8 = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if f8 != 0 {
		bA = f8
		f6 = f7
		goto dY
	}
	I = f7
	f9 = bA
	goto ds
dt:
	bB = ga
	gb = bz
dZ:
	if z == bB {
		goto d0
	}
	gc = gb + 1
	gd = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if gd != 0 {
		bB = gd
		gb = gc
		goto dZ
	}
	ge = bB
	aq = gc
	goto du
d0:
	e = -1
	goto d
dv:
	e = -2
	goto d
dw:
	gn = aq
	cU = A
	goto dy
dA:
	gB = I
	cW = z
	goto dC
dF:
	jD = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	if ae == jD {
		ar = 1
		goto i
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if jE == ae {
		goto d1
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if jF != 1 {
		goto p
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if jG != 1 {
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	if 0 <= c0 {
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	if 0 <= c1 {
		goto p
	}
	jH = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	jI = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	if jH != jI {
		goto p
	}
	if c1 < c0 {
		goto d2
	}
	if c1 <= c0 {
		goto p
	}
	e = -1
	goto d
dG:
	e = -2
	goto d
d1:
	e = -1
	goto d
p:
	gG = ae
d3:
	c2 = *(*int32)(unsafe.Add(a, uint32(gG)+24))
	if c2 == 0 {
		goto d4
	}
	if ad != c2 {
		gG = c2
		goto d3
	}
	ar = 1
	goto i
d2:
	e = 1
	goto d
d4:
	e = -1
	goto d
aP:
	aR = l3
	goto aQ
aR:
	db = O
	g1 = s
	goto aU
aS:
	gM = 2
	bE = O
	c5 = O - gM
	c6 = O<<(uint(gM)%32) + aB - 4
d5:
	aS = bE - 1
	gN = 2
	gO = *(*int32)(unsafe.Add(a, uint32(aB+aS<<(uint(gN)%32))))
	aT = *(*int32)(unsafe.Add(a, uint32(aB+bE<<(uint(gN)%32))))
	gP = Fn13157(m, gO, aT)
	a = m.M
	if gP == -2 {
		goto ak
	}
	if 0 <= gP {
		goto ak
	}
	gQ = 0
	jL = *(*int32)(unsafe.Add(a, uint32(aB)))
	gR = Fn13157(m, aT, jL)
	a = m.M
	if gR == -2 {
		aC = gQ
		goto Q
	}
	if 0 < gR {
		aC = gQ
		goto Q
	}
	gS = Fn13157(m, aT, gO)
	a = m.M
	if gS == -2 {
		goto al
	}
	if 0 <= gS {
		goto al
	}
	aC = aS
Q:
	bG = c6
	bH = c5
d6:
	jN = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG+4))) = jN
	if bH == -1 {
		da = aC
		goto am
	}
	if uint32(aC) <= uint32(bH) {
		bG = bG - 4
		bH = bH - 1
		goto d6
	}
	da = aC
am:
	*(*int32)(unsafe.Add(a, uint32(aB+da<<2))) = aT
ak:
	gZ = 1
	g0 = bE + gZ
	if g0 != aR {
		bE = g0
		c5 = c5 + gZ
		c6 = c6 + 4
		goto d5
	}
	goto aT
al:
	c7 = 0
	af = int32(uint32(aS) >> 1)
	c8 = aS
d7:
	jM = *(*int32)(unsafe.Add(a, uint32(aB+af<<2)))
	gT = Fn13157(m, aT, jM)
	a = m.M
	gU = 0
	if base.B2i32(gT != -2)&base.B2i32(gT <= gU) == gU {
		goto d8
	}
	gW = c8 - af
	if uint32(gW) <= 1 {
		goto d9
	}
	c9 = af
	gX = c8
	gY = gW
ea:
	c7 = c9
	af = int32(uint32(gY)>>1) + c9
	c8 = gX
	goto d7
an:
	if uint32(aS) < uint32(bF) {
		da = bF
		goto am
	}
	aC = bF
	goto Q
d9:
	bF = af + 1
	goto an
d8:
	gV = af - c7
	if 2 <= uint32(gV) {
		c9 = c7
		gX = af
		gY = gV
		goto ea
	}
	bF = af
	goto an
aV:
	g4 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 2 <= uint32(g4) {
		goto eb
	}
ec:
	g9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if g9 == 0 {
		goto ed
	}
	Fn27978(m, g9)
	a = m.M
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ha
	hb = ha
	goto aW
eb:
	g5 = g4
ee:
	Fn13160(m, l0, l4, g5, l2)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto ef
	}
	jU = *(*int32)(unsafe.Add(a, uint32(l5)))
	g6 = l4 + jU<<3
	g7 = g6 - 12
	jV = *(*int32)(unsafe.Add(a, uint32(g7)))
	jW = *(*int32)(unsafe.Add(a, uint32(g6-4)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = jV + jW
	jX = *(*int32)(unsafe.Add(a, uint32(l5)))
	g8 = 1
	dc = jX - g8
	*(*int32)(unsafe.Add(a, uint32(l5))) = dc
	if uint32(g8) < uint32(dc) {
		g5 = dc
		goto ee
	}
	goto ec
ef:
	return 0
ed:
	return 0
}
func Fn13197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, H, I, g, J, h, x, K, p, L, N, i, q, y, r, s int32
	var O, z, t, P, j, Q, R, S, T, U, V, A, u, B, k, W int32
	var C, v, X, l, Y, Z, aa, ab, ac, D, E, ad, w, F, ae, f int32
	var af, ag, n, ah, ai, aj, c, ak, G, al int32
	var am, an, ao, d, ap, aq, ar, as, o, e float64
	b = 0
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch H - 1 {
	case 0, 8:
		goto h
	default:
		G = b
	}
i:
	Fn13165(m, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return G
h:
	I = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch I - 1 {
	case 0, 8:
		goto j
	default:
		c = b
	}
b:
	Fn13165(m, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	G = c
	goto i
j:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if g == 0 {
		c = b
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J <= 0 {
		c = b
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if h == 0 {
		c = b
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x <= 0 {
		c = b
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[94]))
	p = m.T0[K].(func(*base.Module, int32) int32)(m, x<<3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if p != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+132))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+128))
	Fn12202(m, ah, 0, ai, 12, n+136)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		c = b
		goto b
	}
a:
	return 0
k:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if N <= 0 {
		f = b
		goto d
	}
	i = 0
	q = base.B2i32(l2 != i)
	y = base.B2i32(l1 == i)
	r = i
	s = b
m:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, uint32(O+s<<2)))
	if z == 0 {
		goto n
	}
	t = Fn12456(m, z)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if t == 0 {
		goto o
	}
	ao = Fn13170(m, t)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[T].(func(*base.Module, int32))(m, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = ao
f:
	if base.F64_ne(d, d) != 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if V <= 0 {
		w = 1
		goto e
	}
	A = 0
	u = A
	B = A
	k = p
q:
	if r != 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = *(*int32)(unsafe.Add(a, uint32(W+u)))
	if C == 0 {
		goto s
	}
	v = Fn12456(m, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if v == 0 {
		goto t
	}
	as = Fn13170(m, v)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[ab].(func(*base.Module, int32))(m, v)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = as
g:
	*(*float64)(unsafe.Add(a, uint32(k))) = o
	e = o
u:
	if base.F64_ne(e, e) != 0 {
		goto c
	}
	if q&base.B2i32(l1 != i) != 0 {
		goto v
	}
	if y|q == 0 {
		goto w
	}
	if y&q == 0 {
		goto x
	}
	if base.F64_lt(e, d) == 0 {
		goto c
	}
	f = 1
d:
	af = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[af].(func(*base.Module, int32))(m, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = f
	goto b
y:
	f = 0
	goto d
n:
	am = *(*float64)(unsafe.Add(a, _consts[95]))
	d = am
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto z
	}
A:
	an = *(*float64)(unsafe.Add(a, _consts[95]))
	d = an
	goto f
z:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+132))
	R = *(*int32)(unsafe.Add(a, uint32(j)+128))
	Fn12202(m, Q, 0, R, 12, j+136)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto A
e:
	F = s + 1
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if F < ae {
		r = w
		s = F
		goto m
	}
	goto y
p:
	w = r
	goto e
B:
	w = D
	goto e
r:
	ap = *(*float64)(unsafe.Add(a, uint32(k)))
	e = ap
	goto u
s:
	aq = *(*float64)(unsafe.Add(a, _consts[95]))
	o = aq
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != 0 {
		goto C
	}
D:
	ar = *(*float64)(unsafe.Add(a, _consts[95]))
	o = ar
	goto g
C:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+132))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+128))
	Fn12202(m, Y, 0, Z, 12, l+136)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto D
c:
	D = 1
	E = B + D
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if E < ad {
		u = u + 4
		B = E
		k = k + 8
		goto q
	}
	goto B
v:
	if base.F64_gt(e, d) == 0 {
		goto c
	}
	f = 1
	goto d
w:
	if base.F64_ge(e, d) == 0 {
		goto c
	}
	f = 1
	goto d
x:
	if l1|l2 != 0 {
		goto c
	}
	if base.F64_le(e, d) == 0 {
		goto c
	}
	f = 1
	goto d
l:
	c = b
	goto b
}
func Fn14059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, T, b, e, w, j, U, k, x, V, W, X, Y, f, y, z int32
	var l, Z, aa, n, ab, o, A, B, C, ac, ad, ae, af, D, E, F int32
	var ag, i, ah, g, ai, aj, ak, p, G, H, al, am, an, ao, I, ap int32
	var aq, J, K, L, q, r, h, ar, as, s, N, t, at, O, u, P int32
	var au, av, aw, ax, ay, az, aA, aB, c, Q, R, S, d int32
	_ = aj
	v = 0
	T = m.G0
	b = T - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(v)
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l1&64 != 0 {
		goto g
	}
	f = v
h:
	if l1&128 == 0 {
		goto i
	}
j:
	l = -1
	Z = Fn14058(m, l0, 9272416, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		c = l
		goto c
	}
	if l1&512 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	i = Fn14155(m, b+20, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if i <= 0 {
		c = l
		goto c
	}
	g = Fn15838(m, i, 8973425, 281)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if g == 0 {
		c = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	aj = Fn14155(m, b+20, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if l0 == 0 {
		goto l
	}
	p = 0
m:
	G = b + 30
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p+g))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H&15)+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>4))+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(am)
	an = Fn14058(m, l0, b+30, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto n
	}
	I = p + 1
	if I != i {
		p = I
		goto m
	}
l:
	Fn15841(m, g, 8973425, 286)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = i << 1
	if J < 0 {
		goto d
	}
	c = J | 1
c:
	Q = -1
	if uint32(f^2147483647) < uint32(c) {
		goto o
	}
	R = c + f
p:
	if c < 0 {
		goto q
	}
	S = R
r:
	d = S
b:
	m.G0 = b + 32
	return d
g:
	w = -1
	if e&-9 == 258 {
		goto s
	}
	j = e
t:
	if uint32(j) <= 30 {
		goto u
	}
	k = 9234736
v:
	x = Fn27955(m, k)
	a = m.M
	V = Fn14058(m, l0, k, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		d = w
		goto b
	}
	X = Fn14058(m, l0, 9158226, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		d = w
		goto b
	}
	f = x + 1
	goto h
s:
	j = e & 10
	goto t
u:
	U = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[97])))
	k = U
	goto v
a:
	return 0
d:
	c = -1
	goto c
e:
	h = -1
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l1&16 != 0 {
		goto w
	}
	s = r
x:
	N = l1 & 1039
	t = Fn14060(m, ar, as, s, N, b+15, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if t < 0 {
		d = h
		goto b
	}
	if 2147483645-f < t {
		d = h
		goto b
	}
	O = t + f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if u != 0 {
		goto y
	}
	P = O
z:
	if l0 == 0 {
		goto f
	}
	if u != 0 {
		goto A
	}
B:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = Fn14060(m, aw, ax, s, N, 0, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay < 0 {
		d = h
		goto b
	}
	if u == 0 {
		goto f
	}
	aA = Fn14058(m, l0, 9286291, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		d = h
		goto b
	}
f:
	d = P
	goto b
C:
	K = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[98]))))
	if e == 12 {
		goto D
	}
	L = K | 8
E:
	q = L
	r = K
	goto e
i:
	y = 9
	z = 1
	if l1&32 != 0 {
		q = y
		r = z
		goto e
	}
	if uint32(e-1) <= 29 {
		goto F
	}
G:
	if l1&256 == 0 {
		q = y
		r = z
		goto e
	}
	goto j
F:
	if int32(1)<<(uint(e)%32)&706998271 == 0 {
		goto C
	}
	goto G
k:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l0 != 0 {
		goto H
	}
I:
	F = n << 1
	if F < 0 {
		goto d
	}
	c = F | 1
	goto c
H:
	if n != 0 {
		goto J
	}
	c = 1
	goto c
K:
	o = ab
	A = n
L:
	B = b + 20
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C&15)+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>4))+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ad)
	ae = Fn14058(m, l0, b+20, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto d
	}
	D = 1
	E = A - D
	if E != 0 {
		o = o + D
		A = E
		goto L
	}
	goto I
J:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	goto K
n:
	Fn15841(m, g, 8973425, 286)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
D:
	L = 1
	goto E
w:
	s = q
	goto x
y:
	P = O + 2
	goto z
A:
	au = Fn14058(m, l0, 9286291, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		d = h
		goto b
	}
	goto B
o:
	R = Q
	goto p
q:
	S = Q
	goto r
}
func Fn14400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, f, bU, bV, bW, bX, t, as, Q, d, R, bY, u, v, at int32
	var au, bZ, av, b0, aw, b1, S, T, w, U, b2, ax, b3, V, g, ay int32
	var az, b4, aA, e, h, aB, x, aC, aD, aE, aF, aG, aH, aI, aJ, y int32
	var l, z, n, aK, aL, aM, aN, o, A, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, b5, b6, b7, B, b8, C, W, i, j, k, a0 int32
	var X, a1, a2, a3, a4, D, a5, Y, a6, Z, a7, aa, a8, ab, a9, ac int32
	var ba, ad, ae, bb, bc, bd, E, F, G, H, p, I, be, bf, bg, af int32
	var bh, bi, bj, ag, bk, J, K, L, ah, bl, bm, bn, bo, ai, bp, bq int32
	var br, bs, bt, aj, bu, ak, bv, bw, N, al, bx, q, r, by, b9, ca int32
	var bz, bA, bB, cb, bC, cc, bD, am, bE, bF, bG, cd, bH, ce, s int32
	var bI, O, bJ, cf, cg, bK, ch, ci, P, bL, cj, ck, bM, cl, cm, bN int64
	var an, ao, ap, cn, co, bO, aq, bP, cp, cq, bQ, cr, bR, cs, bS, bT int64
	var ar int64
	c = 0
	b = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if b == c {
		goto e
	}
	f = b << 1
	bU = Fn14345(m, l1, f)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	if bU == 0 {
		s = c
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bW ^ bX
	t = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 < b {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	aZ = c
g:
	b5 = Fn14345(m, l0, b)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	if b5 == 0 {
		s = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b7
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = b8 + b<<2
	W = 0
	if b <= W {
		goto h
	}
	if 4 <= uint32(b) {
		goto i
	}
	F = B
	G = C
	H = t
	p = b
	I = W
j:
	if p&1 != 0 {
		goto k
	}
	bh = F
	bi = G
	bj = H
	ag = I
	bk = p
l:
	if p == 1 {
		ak = ag
		goto c
	}
	J = bh
	K = bi
	L = bj
	ah = ag
	bl = bk
m:
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	bn = bm - ah
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bn - bo
	ai = 4
	bp = *(*int32)(unsafe.Add(a, uint32(K+ai)))
	bq = base.B2i32(uint32(bn) < uint32(bo)) + base.B2i32(uint32(bm) < uint32(ah))
	br = bp - bq
	bs = *(*int32)(unsafe.Add(a, uint32(L+ai)))
	*(*int32)(unsafe.Add(a, uint32(J+ai))) = br - bs
	bt = base.B2i32(uint32(br) < uint32(bs)) + base.B2i32(uint32(bp) < uint32(bq))
	aj = 8
	bu = bl - 2
	if bu != 0 {
		J = J + aj
		K = K + aj
		L = L + aj
		ah = bt
		bl = bu
		goto m
	}
	ak = bt
c:
	bv = ak
n:
	bw = 1
	if b <= 0 {
		s = bw
		goto a
	}
	N = aZ - bv
	al = N ^ -1
	bx = 0
	if b != 1 {
		goto o
	}
	bE = bx
p:
	bF = bE << 2
	bG = B + bF
	cd = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = bF + C
	ce = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = cd&al | ce&N
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
q:
	s = 1
a:
	return s
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto q
b:
	return 0
f:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 4 <= uint32(f) {
		goto r
	}
	T = c
s:
	w = Q + T<<2
	U = c
t:
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = b2 & ((T - as + U) >> 31)
	ax = U + 1
	if ax != 2 {
		w = w + 4
		U = ax
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	V = 0
	g = Q
	ay = b
v:
	az = g + b<<2
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = b4 * b3
	bI = 0
	if b <= 0 {
		goto w
	}
	if 4 <= uint32(b) {
		goto x
	}
	l = g
	z = t
	n = b
	ao = bI
y:
	ap = base.I64_extend_i32_u(aA)
	if n&1 != 0 {
		goto z
	}
	aL = l
	aM = z
	aq = ao
	aN = n
A:
	if n == 1 {
		ar = aq
		goto d
	}
	o = aL
	A = aM
	bP = aq
	aO = aN
B:
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bQ = bP + cp + cq*ap
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(bQ)
	aP = 4
	aQ = o + aP
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(aQ))))
	bR = 32
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(A+aP))))
	bS = cr + int64(uint64(bQ)>>(uint(bR)%64)) + cs*ap
	*(*uint32)(unsafe.Add(a, uint32(aQ))) = uint32(bS)
	bT = int64(uint64(bS) >> (uint(bR) % 64))
	aR = 8
	aS = aO - 2
	if aS != 0 {
		o = o + aR
		A = A + aR
		bP = bT
		aO = aS
		goto B
	}
	ar = bT
d:
	aT = base.I32_wrap_i64(ar)
C:
	aU = aT + V
	aV = *(*int32)(unsafe.Add(a, uint32(az)))
	aW = aU + aV
	*(*int32)(unsafe.Add(a, uint32(az))) = aW
	aX = (base.B2i32(aU != 0) | V) & base.B2i32(uint32(aW) <= uint32(aV))
	aY = ay - 1
	if aY != 0 {
		V = aX
		g = g + 4
		ay = aY
		goto v
	}
	aZ = aX
	goto g
r:
	d = Q
	R = c
D:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	u = R + (0 - as)
	v = 31
	*(*int32)(unsafe.Add(a, uint32(d))) = bY & (u >> (uint(v) % 32))
	at = 4
	au = d + at
	bZ = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bZ & ((u + 1) >> (uint(v) % 32))
	av = d + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = b0 & ((u + 2) >> (uint(v) % 32))
	aw = d + 12
	b1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = b1 & ((u + 3) >> (uint(v) % 32))
	S = R + at
	if f&2147483644 != S {
		d = d + 16
		R = S
		goto D
	}
	if f&2 == 0 {
		goto u
	}
	T = S
	goto s
w:
	aT = 0
	goto C
x:
	O = base.I64_extend_i32_u(aA)
	e = g
	h = t
	aB = b
	bJ = bI
E:
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	bK = bJ + cf + cg*O
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(bK)
	x = 4
	aC = e + x
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(aC))))
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(h+x))))
	P = 32
	bL = ch + ci*O + int64(uint64(bK)>>(uint(P)%64))
	*(*uint32)(unsafe.Add(a, uint32(aC))) = uint32(bL)
	aD = 8
	aE = e + aD
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(aE))))
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(h+aD))))
	bM = cj + ck*O + int64(uint64(bL)>>(uint(P)%64))
	*(*uint32)(unsafe.Add(a, uint32(aE))) = uint32(bM)
	aF = 12
	aG = e + aF
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(aG))))
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(h+aF))))
	bN = cl + cm*O + int64(uint64(bM)>>(uint(P)%64))
	*(*uint32)(unsafe.Add(a, uint32(aG))) = uint32(bN)
	an = int64(uint64(bN) >> (uint(P) % 64))
	aH = 16
	aI = e + aH
	aJ = h + aH
	y = aB - x
	if uint32(x) <= uint32(y) {
		e = aI
		h = aJ
		aB = y
		bJ = an
		goto E
	}
	if y == 0 {
		ar = an
		goto d
	}
	l = aI
	z = aJ
	n = y
	ao = an
	goto y
z:
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	co = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	bO = ao + cn + co*ap
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(bO)
	aK = 4
	aL = l + aK
	aM = z + aK
	aq = int64(uint64(bO) >> 32)
	aN = n - 1
	goto A
h:
	bv = 0
	goto n
i:
	i = B
	j = C
	k = t
	a0 = b
	X = W
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = a1 - X
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a2 - a3
	if uint32(a1) < uint32(X) {
		goto G
	}
	a4 = 0
H:
	D = 4
	a5 = *(*int32)(unsafe.Add(a, uint32(j+D)))
	Y = a4 - base.B2i32(uint32(a2) < uint32(a3)) + a5
	a6 = *(*int32)(unsafe.Add(a, uint32(k+D)))
	*(*int32)(unsafe.Add(a, uint32(i+4))) = Y - a6
	Z = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(j+Z)))
	aa = a7 - base.B2i32(uint32(Y) < uint32(a6)) - base.B2i32(uint32(a5) < uint32(Y))
	a8 = *(*int32)(unsafe.Add(a, uint32(k+Z)))
	*(*int32)(unsafe.Add(a, uint32(i+Z))) = aa - a8
	ab = 12
	a9 = *(*int32)(unsafe.Add(a, uint32(j+ab)))
	ac = a9 - base.B2i32(uint32(aa) < uint32(a8)) - base.B2i32(uint32(a7) < uint32(aa))
	ba = *(*int32)(unsafe.Add(a, uint32(k+ab)))
	*(*int32)(unsafe.Add(a, uint32(i+ab))) = ac - ba
	ad = base.B2i32(uint32(ac) < uint32(ba)) + base.B2i32(uint32(a9) < uint32(ac))
	ae = 16
	bb = i + ae
	bc = k + ae
	bd = j + ae
	E = a0 - D
	if uint32(D) <= uint32(E) {
		i = bb
		j = bd
		k = bc
		a0 = E
		X = ad
		goto F
	}
	if E == 0 {
		ak = ad
		goto c
	}
	F = bb
	G = bd
	H = bc
	p = E
	I = ad
	goto j
G:
	a4 = -1
	goto H
k:
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	bf = be - I
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bf - bg
	af = 4
	bh = F + af
	bi = G + af
	bj = H + af
	ag = base.B2i32(uint32(bf) < uint32(bg)) + base.B2i32(uint32(be) < uint32(I))
	bk = p - 1
	goto l
o:
	q = C
	r = B
	by = bx
I:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b9&al | ca&N
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = bz
	bA = 4
	bB = r + bA
	cb = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = q + bA
	cc = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = cb&al | cc&N
	*(*int32)(unsafe.Add(a, uint32(bC))) = bz
	bD = 8
	am = by + 2
	if b&2147483646 != am {
		q = q + bD
		r = r + bD
		by = am
		goto I
	}
	if b&1 == 0 {
		s = bw
		goto a
	}
	bE = am
	goto p
}
func Fn14534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, G, b, j, H, I, q, J, K, L, N, c, r, O, s, k int32
	var t, P, u, Q, R, S, T, v, U, V, W, X, w, Y, x, y int32
	var Z, z, l, aa, ab, n, ac, ad, e, f, ae, af, o, ag, ah, ai int32
	var aj, ak, al, am, A, an, ao, ap, aq, ar, B, C, D, g, as, at int32
	var au, av, aw, E, ax, ay, az, h, i, aA, aB, aC, aD, aE, aF, aG int32
	var p int32
	var aH, aI, F, aJ, aK int64
	_ = aD
	d = 0
	G = m.G0
	b = G - 176
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if 65 <= uint32(j) {
		goto h
	}
	if l5 < 0 {
		p = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l6)+28))
	L = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	N = m.G0
	c = N - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	r = Fn14121(m, c+4, b+92, 23348476)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.G0 = c + 16
	if r <= 0 {
		goto d
	}
	s = b + 172
	k = b + 168
	t = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	if s != 0 {
		goto i
	}
j:
	if k == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+168))
	switch R + 1 {
	case 0, 6:
		goto l
	default:
	}
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8981880, 198, 8415928)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 46, 199, v, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	Fn15436(m, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn15841(m, ax, 8981880, 245)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15431(m, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	h = 0
	i = d
b:
	Fn15841(m, i, 8981880, 303)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15844(m, b+16, 64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l6)+40))
	aD = Fn15056(m, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	Fn15645(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+36)) = 0
	p = h
c:
	m.G0 = b + 176
	return p
h:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8981880, 270, 8607116)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 46, 118, q, q)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		p = d
		goto c
	}
a:
	return 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(k))) = -1
	goto e
m:
	n = Fn15430(m, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15436(m, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	e = b + 96
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8410788
	f = b + 16
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = 8636211
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	aH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aI
	o = b + 16
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	F = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(o))) = F
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ag
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	ah = Fn15432(m, n, b+16, j, b+96)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn15841(m, aj, 8981880, 245)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15431(m, n)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ah <= 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l6)+40))
	A = 0
	an = Fn15060(m, am, A, b+16, A, l7)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l6)+40))
	aq = Fn15064(m, ap, 0, b+12, l4, l5)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto g
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(l5) < uint32(C) {
		goto o
	}
	D = l5
p:
	g = Fn15838(m, D, 8981880, 292)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if g != 0 {
		goto q
	}
	E = B
r:
	h = E
	i = 0
	goto b
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+172))
	W = Fn16076(m, b+16, 50, V, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l6)+44))
	if w == 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Y
t:
	y = *(*int32)(unsafe.Add(a, uint32(l6)+44))
	if y == 0 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = Z
v:
	l = Fn15434(m, x, b+16, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if l != 0 {
		goto m
	}
	goto f
s:
	x = 0
	goto t
u:
	z = 0
	goto v
n:
	h = 0
	i = d
	goto b
o:
	D = C
	goto p
q:
	at = *(*int32)(unsafe.Add(a, uint32(l6)+40))
	au = Fn15064(m, at, g, b+12, l4, l5)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		h = B
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
	E = 1
	goto r
}
func Fn14588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, z, A, B, C, D, E, F, G, H, I, J, b, n, K, o int32
	var L, N, O, h, P, p, Q, R, S, T, U, V, W, i, X, Y int32
	var Z, aa, e, q, ab, ac, ad, g, ae, af, ag, ah, ai, aj, ak, j int32
	var al, am, an, ao, ap, aq, ar, f, k, as, at, au, r, av, aw, ax int32
	var ay, l, az, c, s, t, aA, aB, u, aC, aD, aE, v, aF, aG, aH int32
	var w, aI, x int32
	var y, aJ, aK int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = Fn15612(m, d, 9132865)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
e:
	D = Fn14590(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return base.B2i32(0 < D)
f:
	F = Fn15612(m, d, 9132780)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto g
	}
h:
	J = m.G0
	b = J - 224
	m.G0 = b
	switch l1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8987595, 287, 8676586)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 46, 125, l, l)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = l
b:
	m.G0 = b + 224
	return base.B2i32(0 < c)
a:
	return 0
d:
	B = Fn15612(m, d, 9127648)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto f
	}
	goto e
k:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s != 0 {
		goto l
	}
m:
	aA = Fn14590(m, l0, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	return base.B2i32(0 < aA)
g:
	H = Fn15612(m, d, 9038709)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto k
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 80
	q = b + 216
	if q != 0 {
		goto n
	}
o:
	if e == 0 {
		goto c
	}
	ac = Fn16396(m, e, b+220)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac <= 0 {
		goto p
	}
	g = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+220))
	switch ae - 1 {
	case 0:
		goto c
	default:
		c = g
		goto b
	case 5:
		goto q
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	K = *(*int32)(unsafe.Add(a, uint32(n)+64))
	o = b + 32
	if o != 0 {
		goto r
	}
s:
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	h = Fn16077(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if h == 912 {
		goto t
	}
	T = Fn15612(m, K, 9038709)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto u
	}
	if h == 6 {
		c = 1
		goto b
	}
	Y = Fn16086(m, h, 0, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = base.B2i32(Y != 0) & base.B2i32(aa == 6)
	goto b
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	goto s
t:
	p = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = Fn16317(m, p, n, Q, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = base.B2i32(0 < R)
	goto b
u:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8987595, 264, 8404364)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 4, 144, i, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = i
	goto b
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	goto o
q:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ak == 0 {
		goto v
	}
	f = b + 32
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 128
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = 8893003
	k = b + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	y = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(k))) = y
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aK
	at = Fn15652(m, e, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at <= 0 {
		c = g
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if r == 0 {
		c = g
		goto b
	}
	av = Fn14170(m, b+216, b+76, r)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = base.B2i32(av != 0)
	goto b
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ag = Fn16067(m, 6)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn14173(m, af, ag, 5, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = ai
	goto b
p:
	c = 0
	goto b
v:
	j = Fn16316(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if j == 0 {
		c = g
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+216))
	an = Fn16067(m, 912)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn14173(m, am, an, 16, j)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		c = 1
		goto b
	}
	Fn14084(m, j)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = 0
	goto b
w:
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, 5, l1, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if u == -2 {
		goto x
	}
	if u <= 0 {
		goto y
	}
	x = 1
z:
	return x
l:
	t = *(*int32)(unsafe.Add(a, uint32(s)+92))
	if t != 0 {
		goto w
	}
	goto m
x:
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8985513, 284, 8702933)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 46, 125, v, v)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return 0
y:
	Fn14959(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14960(m, 8985513, 288, 8702933)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 46, 111, w, w)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	x = 0
	goto z
}
func Fn14996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, al, n, b, am, o, P, Q, R, c, an, S, T, U, ao, w int32
	var p, q, V, x, W, ap, j, X, y, z, k, g, f, aq, A, Y int32
	var r, ar, as, at, B, C, au, av, aw, ax, ay, Z, l, D, az, s int32
	var aa, aA, aB, aC, E, ab, ac, ad, ae, aD, af, F, G, H, ag, I int32
	var aE, ah, J, aF, aG, aH, ai, aI, aj, K, t, L, N, d, aJ, O int32
	var u, v, h, aK, ak, aL, aM, aN, aO, e int32
	i = 0
	al = m.G0
	n = al - 16
	m.G0 = n
	if l1 == i {
		e = i
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l0 == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	o = am
j:
	if b == 0 {
		e = i
		goto a
	}
	if o == 0 {
		e = i
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P <= 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = P - Q
	if R < l2 {
		goto l
	}
	c = l2
m:
	if c != 0 {
		goto n
	}
o:
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = an + c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	T = l2 - c
	U = l1 + c
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao != S {
		w = U
		p = T
		q = c
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	w = U
	p = T
	q = c
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = 0
	if V == x {
		j = x
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 0 {
		j = x
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(W)+4))
	j = ap
f:
	if j == 0 {
		e = i
		goto a
	}
	if p <= 0 {
		goto p
	}
	if j != 1 {
		goto q
	}
	X = 0
r:
	y = b + 32
	z = b + 320
	k = w
	g = p
	f = q
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq <= 0 {
		h = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if A == Y {
		goto t
	}
	B = Y - A
	if 0 < B {
		l = B
		D = A
		goto g
	}
	C = B
u:
	au = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if au&8 == 0 {
		goto v
	}
	if f != 0 {
		goto w
	}
	Z = C
x:
	h = Z
b:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aK & -16
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aL = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aM | aN&15
	if h != 0 {
		e = h
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = aO
a:
	m.G0 = n + 16
	return e
i:
	o = 0
	goto j
k:
	w = l1
	p = l2
	q = 0
	goto e
l:
	c = R
	goto m
n:
	base.MemoryCopy(m, l1, b+Q+32, c)
	goto o
p:
	h = q
	goto b
q:
	X = j
	goto r
y:
	h = v
	goto b
d:
	if 0 < u {
		k = O
		g = u
		f = v
		goto s
	}
	goto y
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
	O = ac
	u = ab
	v = ad
	goto d
h:
	if L < t {
		goto A
	}
	d = t
B:
	if d <= 0 {
		h = N
		goto b
	}
	if d != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	O = K + d
	u = t - d
	v = d + N
	goto d
g:
	if 257 <= uint32(g) {
		goto E
	}
	F = k
	G = g
	H = l
	ag = D
	I = f
F:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = 256
	if uint32(ah) <= uint32(H) {
		goto G
	}
	J = H
H:
	aF = Fn15064(m, aE, y, b, ag, J)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	if aF == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI + J
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj == 0 {
		O = F
		u = G
		v = I
		goto d
	}
	K = F
	t = G
	L = aj
	N = I
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	r = Fn14239(m, o, z, 8192)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	if r <= 0 {
		C = r
		goto u
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as + r
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = r
	D = at
	goto g
c:
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aw = Fn15067(m, av, y, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	K = k
	t = g
	L = ay
	N = f
	goto h
w:
	Z = f
	goto x
E:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = g - X
	if l < s {
		goto J
	}
	aa = s
K:
	aA = Fn15064(m, az, k, n+12, D, aa)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	if aA == 0 {
		goto L
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ab = g - E
	ac = k + E
	ad = E + f
	ae = l - s
	if ae <= 0 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	af = aD + s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	F = ac
	G = ab
	H = ae
	ag = af
	I = ad
	goto F
J:
	aa = l
	goto K
L:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aC & -16
	e = 0
	goto a
G:
	J = ah
	goto H
I:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aH & -16
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	e = ai
	goto a
A:
	d = L
	goto B
C:
	base.MemoryCopy(m, K, y, d)
	goto D
}
func Fn15341(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, H, d, I, e, J, f, K, g, L, h, N, i, O, j int32
	var P, k, Q, l, R, n, S, o, T, p, U, q, V, r, W, s int32
	var X, t, Y, u, Z, v, aa, w, ab, x, ac, y, ad, z, ae, A int32
	var af, B, ag, C, ah, D, ai, E, aj, F, ak, al, G int32
	b = 0 - l2
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b&(c^H) ^ c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (d^I)&b ^ d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (e^J)&b ^ e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (f^K)&b ^ f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (g^L)&b ^ g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (h^N)&b ^ h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (i^O)&b ^ i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (j^P)&b ^ j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (k^Q)&b ^ k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (l^R)&b ^ l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (n^S)&b ^ n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (o^T)&b ^ o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (p^U)&b ^ p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (q^V)&b ^ q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (r^W)&b ^ r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (s^X)&b ^ s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (t^Y)&b ^ t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (u^Z)&b ^ u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (v^aa)&b ^ v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (w^ab)&b ^ w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (x^ac)&b ^ x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (y^ad)&b ^ y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (z^ae)&b ^ z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (A^af)&b ^ A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (B^ag)&b ^ B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (C^ah)&b ^ C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (D^ai)&b ^ D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (E^aj)&b ^ E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (F^ak)&b ^ F
	al = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (al^G)&b ^ G
	return
}
func Fn15779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, Y, c, B, Z, aa, ab, C, b, ac, D, ad, E, o, ae, af int32
	var ag, p, F, d, G, q, f, g, e, ah, H, ai, aj, ak, h, al int32
	var I, am, J, K, L, r, an, s, t, u, N, O, P, v, Q, w int32
	var R, i, ao, S, x, ap, aq, ar, as, T, at, U, au, av, aw, y int32
	var ax, j int32
	var k, ay, l, n, az, aA, V, W, aB, X, z int64
	A = 0
	Y = m.G0
	c = Y - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B == A {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 1 {
		goto k
	}
	C = 24
l:
	b = Fn15838(m, C, 8985144, 695)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if b == 0 {
		goto m
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == D {
		goto e
	}
	E = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if o == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, E, ae, o)
e:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = m.T0[af].(func(*base.Module, int32) int64)(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = A
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ay = *(*int64)(unsafe.Add(a, uint32(d)+8))
	l = ay & k
	G = -1
	n = l
o:
	q = 0
	f = G
p:
	g = base.I32_wrap_i64(n)<<6 | 8 + q<<4
	e = q
q:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	H = ah + g
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ai == 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	h = ak
s:
	if h == 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	I = al + g - 8
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if am == 0 {
		goto u
	}
	V = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(c))) = V
	W = V
v:
	if k != W {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if K == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if L == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(J)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if r != an {
		goto b
	}
	s = 0
	if r == s {
		w = s
		goto g
	}
	t = K
	u = L
	N = r
w:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if O == P {
		goto x
	}
	w = O - P
g:
	if w != 0 {
		goto f
	}
b:
	y = 0
h:
	Fn15841(m, b, 8985144, 715)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	j = y
c:
	m.G0 = c + 16
	return j
j:
	j = 0
	goto c
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = ab + 24
	goto l
a:
	return 0
m:
	j = -1
	goto c
y:
	U = -1
	if p == 5 {
		y = U
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = Fn15781(m, l0, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		p = p + 1
		goto n
	}
	y = U
	goto h
d:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	S = base.I32_wrap_i64(z)
	x = ao + S<<6 + i<<4
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ap == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = k
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = as
i:
	T = 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = at + T
	j = T
	goto c
A:
	if f == -1 {
		goto y
	}
	i = f
	z = l
	goto d
B:
	if F != 0 {
		goto C
	}
D:
	goto A
f:
	R = e + 1
	if R != 4 {
		g = g + 16
		e = R
		goto q
	}
	goto B
E:
	if base.B2i32(e == 3) == 0 {
		q = e + 1
		f = e
		goto p
	}
	i = 3
	z = l
	goto d
r:
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	h = aj
	goto s
t:
	if F == 0 {
		goto E
	}
	i = e
	z = n
	goto d
u:
	az = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(c))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)))
	W = aA
	goto v
x:
	v = 1
	Q = N - v
	if Q != 0 {
		t = t + v
		u = u + v
		N = Q
		goto w
	}
	w = s
	goto g
C:
	aB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	X = aB & (n + 1)
	if X != l {
		G = f
		n = X
		goto o
	}
	goto D
z:
	*(*int64)(unsafe.Add(a, uint32(x))) = k
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aq+S<<6+i<<4+8))) = ar
	goto i
	goto i
}
func Fn16419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, g, C, D, n, E, o, F, c, G, H, I, p, J, b, K int32
	var L, N, q, O, P, Q, r, h, i, j, k, R, S, T, U, s int32
	var V, t, W, X, Y, Z, aa, u, ab, ac, ad, ae, af, v, ag, ah int32
	var ai, aj, ak, w, al, x, l, am, an, ao, ap, y, aq, ar, as, at int32
	var au, z, av, aw, ax, A, ay, d, e, az, aA, B int32
	f = m.G0
	g = f + -64
	m.G0 = g
	if l6 != l2<<3 {
		goto d
	}
	o = 8
	F = l6<<(uint(o)%32) | int32(uint32(l6)>>(uint(o)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+60)) = uint16(F)
	c = Fn15715(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	b = Fn15034(m, l0, 9167585, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8988772, 316, 8768264)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 4, 786691, q, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
g:
	d = 0
	e = -1
b:
	Fn15716(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15012(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	B = e
h:
	m.G0 = g - -64
	return B
d:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8988772, 294, 8768264)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 4, 786691, n, n)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		B = -1
		goto h
	}
a:
	return 0
f:
	P = Fn15711(m, c, l5, 32, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 0 < P {
		goto i
	}
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8988772, 321, 8768264)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 4, 786691, A, A)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = b
	e = -1
	goto b
e:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8988772, 303, 8768264)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 4, 786691, p, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
i:
	r = 0
	h = r
	i = r
	j = l2
j:
	k = 0
	R = Fn15711(m, c, k, k, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R <= 0 {
		goto k
	}
	t = 8
	W = h<<(uint(t)%32) | int32(uint32(h&65280)>>(uint(t)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+62)) = uint16(W)
	X = Fn15712(m, c, f+-2, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		goto l
	}
	ac = Fn15712(m, c, l3, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac <= 0 {
		goto m
	}
	ah = Fn15712(m, c, f+-4, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah <= 0 {
		goto n
	}
	x = 32
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	l = i + x
	if uint32(l2) < uint32(l) {
		goto o
	}
	ar = Fn15713(m, c, l1+i, f+-52)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if 0 < ar {
		goto c
	}
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8988772, 361, 8768264)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 4, 786691, z, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = b
	e = -1
	goto b
p:
	d = b
	e = 0
	goto b
k:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8988772, 327, 8768264)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 4, 786691, s, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = b
	e = -1
	goto b
l:
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8988772, 335, 8768264)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 4, 786691, u, u)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = b
	e = -1
	goto b
m:
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8988772, 339, 8768264)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 4, 786691, v, v)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = b
	e = -1
	goto b
n:
	Fn14959(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn14960(m, 8988772, 343, 8768264)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 4, 786691, w, w)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = b
	e = -1
	goto b
c:
	if uint32(l) < uint32(l2) {
		h = h + 1
		i = l
		j = j - 32
		goto j
	}
	goto p
o:
	am = Fn15713(m, c, f+-48, f+-52)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am <= 0 {
		goto q
	}
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, l1+i, f+-48, j)
	goto c
q:
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8988772, 355, 8768264)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 4, 786691, y, y)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = b
	e = -1
	goto b
}
func Fn16866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, K, b, c, n, L, N, O, u, v, P, Q, R, S, T, w int32
	var x, U, y, V, W, o, X, Y, z, Z, aa, p, q, r, A, ab int32
	var s, ac, ad, ae, B, C, af, ag, ah, ai, aj, D, E, ak, F, al int32
	var am, G, an, t, ao, ap, j, e, d, aq, ar, H, h, k, as, at int32
	var au, i, av, aw, ax, ay, az, I, aA, J, g, f int32
	l = 0
	K = m.G0
	b = K - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == l {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+80))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if base.B2i32(O == 1) == 0 {
		f = l
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 8
	Z = Fn16456(m, z, b+232, b+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = z
	q = Z
i:
	if q < 0 {
		goto d
	}
	if p != 0 {
		j = q
		e = p
		goto j
	}
d:
	r = 0
	A = Fn16861(m, l0, 1, l1, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if A <= 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if base.B2i32(ae == 1) == 0 {
		f = r
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B != 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = an
m:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 8
	ao = Fn16456(m, t, b+232, b+4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = ao
	e = t
j:
	d = Fn16444(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
o:
	if j < 0 {
		g = d
		goto c
	}
	if d == 0 {
		g = d
		goto c
	}
	if e == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	H = ar
q:
	if H <= j {
		g = d
		goto c
	}
	h = j
r:
	k = 0
	if e == k {
		i = k
		goto e
	}
	if h < 0 {
		i = k
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as <= h {
		i = k
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at+h<<2)))
	i = au
e:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if av != 1 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ax = Fn16830(m, d, aw, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto f
	}
	Fn16528(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = b + 240
	return f
g:
	n = Fn16444(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n != 0 {
		goto s
	}
t:
	f = n
	goto b
a:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 10685
	goto t
c:
	f = g
	goto b
h:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if v != 0 {
		goto u
	}
v:
	Q = Fn16986(m, l1, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = S
	x = T
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 34359738376
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 20
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	y = Fn15783(m, w, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = y
	if y == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+232)))
	o = *(*int32)(unsafe.Add(a, uint32(W)))
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 8
	X = Fn16456(m, o, b+232, b+4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = o
	q = X
	goto i
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if P == 0 {
		w = u
		x = v
		goto w
	}
	goto v
k:
	if A < 0 {
		f = r
		goto b
	}
	s = Fn16444(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if s != 0 {
		goto x
	}
y:
	f = s
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 10685
	goto y
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C != 0 {
		goto z
	}
A:
	ag = Fn16986(m, l1, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = ai
	E = aj
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 34359738376
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 20
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	F = Fn15783(m, D, b+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = F
	if F != 0 {
		goto D
	}
B:
	g = 0
	goto c
D:
	am = *(*int32)(unsafe.Add(a, uint32(b+232)))
	G = *(*int32)(unsafe.Add(a, uint32(am)))
	if G != 0 {
		t = G
		goto m
	}
	g = 0
	goto c
z:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if af == 0 {
		D = B
		E = C
		goto C
	}
	goto A
n:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10685
	goto o
p:
	H = -1
	goto q
E:
	g = d
	goto c
f:
	I = h + 1
	if e == 0 {
		goto F
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	J = aA
G:
	if I < J {
		h = I
		goto r
	}
	goto E
F:
	J = -1
	goto G
}
func Fn17505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aK, b, g, h, i, j, v, I, J, aL, K, aM, k, w, x, L int32
	var N, O, P, y, l, n, c, d, f, Q, aN, R, S, T, aO, U int32
	var V, W, aP, X, Y, Z, aQ, aa, ab, ac, ad, aR, ae, af, ag, ah int32
	var aS, ai, aj, ak, aT, al, am, an, ao, o, p, z, ap, aq, A, ar int32
	var B, q, aU, aV, as, at, au, C, av, r, D, E, F, G, e, aW int32
	var H, aX, s, aw, aY, ax, ay, aZ, az, aA, aB, aC, a0, aD, aE, a1 int32
	var aF, aG, a2, aH, aI, aJ, t, u int32
	aK = m.G0
	b = aK - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 != 0 {
		goto o
	}
	if 8 <= l2 {
		goto p
	}
	C = l0
	av = l1
	r = l2
	D = h
	E = g
q:
	if r == 0 {
		aI = D
		aJ = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	Fn17501(m, b+8, l3, 0)
	a = m.M
	e = av + r
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = aW ^ E
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = aX ^ D
	switch r - 1 {
	case 0:
		aH = e
		goto c
	case 1:
		aF = e
		goto d
	case 2:
		aD = e
		goto e
	case 3:
		aB = e
		goto f
	case 4:
		az = e
		goto g
	case 5:
		ax = e
		goto h
	case 6:
		goto r
	default:
		t = G
		u = F
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l4))) = u
	m.G0 = b + 16
	return
b:
	t = aJ
	u = aI
	goto a
o:
	if 8 <= l2 {
		goto s
	}
	P = l0
	y = l1
	l = l2
	n = h
	c = g
t:
	if l == 0 {
		aI = n
		aJ = c
		goto b
	}
	d = P + l
	f = 0
	switch l - 1 {
	case 0:
		ai = d
		aj = f
		ak = c
		goto i
	case 1:
		ae = d
		af = f
		ag = c
		goto j
	case 2:
		aa = d
		ab = f
		ac = c
		goto k
	case 3:
		X = d
		Y = c
		goto l
	case 4:
		U = d
		V = f
		goto m
	case 5:
		R = d
		S = f
		goto n
	case 6:
		goto u
	default:
		al = n
		am = c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	Fn17501(m, b+8, l3, 1)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ao
	t = ao
	u = an
	goto a
s:
	i = l0
	j = l1
	v = l2
	I = h
	J = g
w:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL ^ I
	K = 4
	aM = *(*int32)(unsafe.Add(a, uint32(i+K)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM ^ J
	k = 8
	Fn17501(m, b+k, l3, 1)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(j+K))) = x
	L = i + k
	N = j + k
	O = v - k
	if 15 < uint32(v) {
		i = L
		j = N
		v = O
		I = w
		J = x
		goto w
	}
	P = L
	y = N
	l = O
	n = w
	c = x
	goto t
i:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ai-1))))
	al = aj | aT ^ n
	am = ak
	goto v
j:
	ah = ae - 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = ah
	aj = aS<<8 | af
	ak = ag
	goto i
k:
	ad = aa - 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ae = ad
	af = aR<<16 | ab
	ag = ac
	goto j
l:
	Z = X - 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aa = Z
	ab = aQ << 24
	ac = Y
	goto k
m:
	W = U - 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	X = W
	Y = V | aP ^ c
	goto l
n:
	T = R - 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = T
	V = aO<<8 | S
	goto m
u:
	Q = d - 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	R = Q
	S = aN << 16
	goto n
p:
	o = l0
	p = l1
	z = l2
	ap = h
	aq = g
x:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	ar = 4
	B = *(*int32)(unsafe.Add(a, uint32(o+ar)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	q = 8
	Fn17501(m, b+q, l3, 0)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(p+ar))) = aq ^ aU
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = ap ^ aV
	as = o + q
	at = p + q
	au = z - q
	if 15 < uint32(z) {
		o = as
		p = at
		z = au
		ap = A
		aq = B
		goto x
	}
	C = as
	av = at
	r = au
	D = A
	E = B
	goto q
c:
	*(*uint8)(unsafe.Add(a, uint32(aH-1))) = uint8(s)
	t = G
	u = F
	goto a
d:
	aG = aF - 1
	a2 = int32(uint32(s) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(a2)
	aH = aG
	goto c
e:
	aE = aD - 1
	a1 = int32(uint32(s) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(a1)
	aF = aE
	goto d
f:
	aC = aB - 1
	a0 = int32(uint32(s) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(a0)
	aD = aC
	goto e
g:
	aA = az - 1
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(H)
	aB = aA
	goto f
h:
	ay = ax - 1
	aZ = int32(uint32(H) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(aZ)
	az = ay
	goto g
r:
	aw = e - 1
	aY = int32(uint32(H) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(aY)
	ax = aw
	goto h
}
func Fn18542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, o, b, j, f, d, c, p, q, r, s, t, u, v, w, x int32
	var y, k, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, e, l, n, W, X, g int32
	var h int64
	i = 0
	o = m.G0
	b = o - 144
	m.G0 = b
	if l0 == i {
		g = i
		goto c
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	if l1 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto d
	}
	f = l1
	d = j
	c = i
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch p - 100 {
	case 0:
		goto f
	default:
		e = c
	case 5:
		goto g
	case 7:
		goto h
	case 9:
		goto i
	case 12:
		goto j
	case 15:
		goto k
	}
b:
	l = f + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		f = l
		d = n
		c = e
		goto e
	}
d:
	W = Fn18546(m, l0, b+88)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = W
c:
	m.G0 = b + 144
	return g
k:
	R = Fn27948(m, 8473149, d+1)
	a = m.M
	if R != 0 {
		e = c
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	e = c
	goto b
j:
	L = Fn27948(m, 8549525, d+1)
	a = m.M
	if L != 0 {
		e = c
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	e = c
	goto b
i:
	G = Fn27948(m, 8867296, d+1)
	a = m.M
	if G != 0 {
		e = c
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	e = c
	goto b
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if z != 101 {
		e = c
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if A != 121 {
		e = c
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if B != 0 {
		e = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	e = c
	goto b
g:
	v = Fn27948(m, 8639589, d+1)
	a = m.M
	if v != 0 {
		e = c
		goto b
	}
	if 5 <= c {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+120+c<<2))) = f
	k = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	e = k
	goto b
f:
	q = Fn27948(m, 8445567, d+1)
	a = m.M
	if q != 0 {
		e = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
		e = c
		goto b
	}
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8966589, 60, 8611833)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		g = 0
		goto c
	}
a:
	return 0
p:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8966589, 71, 8611833)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn14961(m, 57, 126, 8546408, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	goto c
o:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8966589, 105, 8611833)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn14961(m, 57, 252, 8908320, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	goto c
n:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8966589, 118, 8611833)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Fn14961(m, 57, 252, 8908320, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	goto c
m:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8966589, 129, 8611833)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Fn14961(m, 57, 252, 8908320, b - -64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = 0
	goto c
l:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8966589, 140, 8611833)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	Fn14961(m, 57, 252, 8908320, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	goto c
}
func Fn19079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, Y, y, K, d, f, e, g, o, p, h, i, q, r, Z, aa int32
	var L, ab, N, O, P, ac, C, ad, z, ae, af, ag, s, t, j, k int32
	var u, v, l, n, Q, R, w, x, A, D, B, S, ah, T, E, ai int32
	var aj, U, ak, V, al, am, F, an, G, ao, ap, aq, ar, as, at, W int32
	var au, av, aw, ax, H, ay, I, az, aA, J, aB, aC, aD, aE, X, aF int32
	var aG, aH, c int32
	b = 0
	Y = m.G0
	y = Y - 16
	m.G0 = y
	if l0 == b {
		goto i
	}
	if l1 == 0 {
		w = b
		x = b
		A = b
		D = b
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K == 0 {
		w = b
		x = b
		A = b
		D = b
		goto f
	}
	d = l1
	f = b
	e = K
	g = b
	o = b
	p = b
	h = b
	i = b
	q = b
	r = b
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch Z - 99 {
	case 0:
		goto k
	default:
		s = f
		t = g
		j = o
		k = p
		u = h
		v = i
		l = q
		n = r
	case 6:
		goto l
	case 8:
		goto m
	case 13:
		goto n
	}
c:
	Q = d + 20
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 0 {
		d = Q
		f = s
		e = R
		g = t
		o = j
		p = k
		h = u
		i = v
		q = l
		r = n
		goto j
	}
	w = j
	x = k
	A = l
	D = n
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = ah
q:
	if A != 0 {
		goto r
	}
s:
	if x != 0 {
		goto t
	}
u:
	if w != 0 {
		goto v
	}
g:
	c = 1
b:
	m.G0 = y + 16
	return c
i:
	c = 0
	goto b
d:
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8963810, z, 8612175)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	Fn14961(m, 57, 252, 8908320, y)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = 0
	goto b
w:
	if h == 0 {
		s = f
		t = g
		j = o
		k = p
		u = d
		v = i
		l = q
		n = d
		goto c
	}
	z = 172
	goto d
e:
	s = f
	t = g
	j = o
	k = p
	u = h
	v = i
	l = q
	n = r
	goto c
n:
	ad = Fn27948(m, 8549525, e+1)
	a = m.M
	if ad == 0 {
		goto w
	}
	goto e
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if O != 101 {
		goto x
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if P != 121 {
		goto y
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	C = ac
h:
	if C != 0 {
		goto e
	}
	if i == 0 {
		s = f
		t = g
		j = o
		k = d
		u = h
		v = d
		l = q
		n = r
		goto c
	}
	z = 161
	goto d
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if L != 118 {
		goto z
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	N = ab
A:
	if N != 0 {
		goto e
	}
	if g == 0 {
		s = f
		t = d
		j = d
		k = p
		u = h
		v = i
		l = q
		n = r
		goto c
	}
	z = 150
	goto d
k:
	aa = Fn27948(m, 8607484, e+1)
	a = m.M
	if aa != 0 {
		goto e
	}
	if f == 0 {
		s = d
		t = g
		j = o
		k = p
		u = h
		v = i
		l = d
		n = r
		goto c
	}
	z = 139
	goto d
z:
	N = 118 - L
	goto A
x:
	C = 101 - O
	goto h
y:
	C = 121 - P
	goto h
a:
	return 0
o:
	c = 0
	goto b
p:
	T = 0
	goto q
r:
	E = l0 + 8
	ai = Fn17070(m, E, A, D, T)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if U == 0 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(U)+16))
	V = ak & 983047
D:
	if V != 6 {
		goto E
	}
	G = 0
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	ap = Fn15070(m, B, ao, G, G)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		c = G
		goto b
	}
	goto s
B:
	c = 0
	goto b
C:
	V = 0
	goto D
E:
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8974107, 240, 8529781)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 57, 125, F, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = F
	goto b
t:
	ar = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ar != 5 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)+8))
	at = *(*int32)(unsafe.Add(a, uint32(x)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = Fn15107(m, W)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if at != au {
		goto G
	}
	I = 0
	az = Fn15070(m, W, I, as, I)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		c = I
		goto b
	}
	goto u
F:
	c = 0
	goto b
G:
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8974107, 113, 8405528)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 57, 105, H, H)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = H
	goto b
v:
	J = 0
	aB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aB != 5 {
		c = J
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aD = Fn15074(m, B, 9, aC, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD <= 0 {
		c = J
		goto b
	}
	X = 0
	aF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aG = Fn15070(m, B, X, X, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		c = J
		goto b
	}
	goto g
	goto g
}
func Fn19167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, s, e, t, U, i, v, j, k, w, V, l, W, X, x int32
	var Y, Z, aa, y, ab, ac, ad, z, ae, af, ag, A, B, ah, ai, aj int32
	var ak, n, f, C, D, E, c, F, al, o, p, q, G, am, r, an int32
	var ao, H, ap, aq, ar, I, as, at, au, J, av, aw, ax, K, L, ay int32
	var az, aA, aB, N, O, u, P, g, aC, aD, h int32
	var Q, R, aE, aF, S, T, aG, aH int64
	d = m.G0
	b = d + -64
	m.G0 = b
	if l1 == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if s == 0 {
		n = l1
		f = l2
		goto c
	}
	e = 16 - s
	if uint32(l2) < uint32(e) {
		n = l1
		f = l2
		goto c
	}
	t = l0 + 76
	if e != 0 {
		goto e
	}
f:
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+76))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if U != 16 {
		goto g
	}
	i = 32
h:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 16
	v = l0 + 96
	j = 0
i:
	k = l0 + j
	w = k + 96
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	l = b + j
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	X = V ^ W
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(X)
	x = k + 97
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	aa = Y ^ Z
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aa)
	y = k + 98
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	ad = ab ^ ac
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ad)
	z = k + 99
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ag)
	A = j + 4
	if i != A {
		j = A
		goto i
	}
	B = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = Fn15064(m, ah, v, d+-4, v, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	if ai == 0 {
		h = B
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak != i {
		h = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	n = l1 + e
	f = l2 - e
c:
	if 16 <= uint32(f) {
		goto j
	}
	P = n
	g = f
k:
	if g == 0 {
		goto b
	}
	if g != 0 {
		goto l
	}
m:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aD + g
b:
	h = 1
a:
	m.G0 = b - -64
	return h
e:
	base.MemoryCopy(m, s+t, l1, e)
	goto f
g:
	aE = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	i = 48
	goto h
d:
	return 0
j:
	C = l0 + 96
	D = d + -32
	E = d + -48
	c = n
	F = f
n:
	S = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(E))) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if al != 16 {
		goto o
	}
	o = 32
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 16
	p = 0
q:
	q = l0 + p
	G = q + 96
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	r = b + p
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ao = am ^ an
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ao)
	H = q + 97
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	ar = ap ^ aq
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ar)
	I = q + 98
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	au = as ^ at
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(au)
	J = q + 99
	av = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	ax = av ^ aw
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ax)
	K = p + 4
	if o != K {
		p = K
		goto q
	}
	L = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = Fn15064(m, ay, C, d+-4, C, o)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	if az == 0 {
		h = L
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB != o {
		h = L
		goto a
	}
	N = 16
	O = c + N
	u = F - N
	if 15 < uint32(u) {
		c = O
		F = u
		goto n
	}
	P = O
	g = u
	goto k
o:
	aG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(D))) = aH
	o = 48
	goto p
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	base.MemoryCopy(m, l0+aC+76, P, g)
	goto m
}
func Fn19540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, af, b, j, k, c, h, f, l, A, ag, g, B, n, ah, ai int32
	var C, o, p, i, q, D, r, E, F, G, aj, H, I, s, J, t int32
	var K, L, N, O, u, v, P, ak, Q, al, R, S, am, an, ao, ap int32
	var aq, T, w, U, x, V, y, z, ar, W, as, at, au, av, X, Y int32
	var aw, ax, ay, az, Z, aa, ab, aA, ac, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, e, aL, aM, aN, ad, ae int32
	d = 0
	af = m.G0
	b = af - 1344
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+144))
	c = *(*int32)(unsafe.Add(a, uint32(k)+12))
	h = *(*int32)(unsafe.Add(a, uint32(k)+32))
	f = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	l = *(*int32)(unsafe.Add(a, uint32(j)+152))
	A = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+20))
	g = *(*int32)(unsafe.Add(a, uint32(j)+148))
	B = *(*int32)(unsafe.Add(a, uint32(g)+24))
	n = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ah = Fn15874(m, b+44, b+80, 1120)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto d
	}
	ae = d
e:
	m.G0 = b + 1344
	return ae
a:
	return 0
d:
	if h != 0 {
		goto f
	}
g:
	ab = b + 76
	if ab == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+44)+12))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA
	ac = 1
i:
	if ac == 0 {
		e = d
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+40))
	m.T0[aB].(func(*base.Module, int32, int32))(m, b, l4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.T0[aD].(func(*base.Module, int32, int32))(m, b, 4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.T0[aF].(func(*base.Module, int32, int32))(m, b, l4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l3, b, b+80, aH, l5, 32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = aJ
b:
	aL = Fn15880(m, b+44)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn15844(m, b+80, c*h)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aL != 0 {
		goto j
	}
	ad = 0
k:
	ae = ad
	goto e
f:
	C = -1
	o = l2
	p = d
	i = 0
	q = b + 1200
	D = d
l:
	if uint32(i) < uint32(f) {
		goto m
	}
	J = o
	t = p
	K = i
n:
	L = K - f
	*(*int32)(unsafe.Add(a, uint32(q))) = int32(uint32(t)>>(uint(L)%32)) & int32(int64(C<<(uint(f)%32))^int64(C))
	N = D + 1
	if N != h {
		o = J
		p = t
		i = L
		q = q + 4
		D = N
		goto l
	}
	O = 0
	u = O
	v = O
o:
	P = *(*int32)(unsafe.Add(a, uint32(b+1200+v<<2)))
	m.T0[B].(func(*base.Module, int32, int32))(m, l4, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Q = P + u
	m.T0[n].(func(*base.Module, int32, int32))(m, l4, Q)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(R) < uint32(c) {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R - c
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + c
	am = Fn15867(m, b+44, c, b+72)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = d
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = m.T0[ag].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l3, l4, S, c, ao, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		e = d
		goto b
	}
	if f != 0 {
		goto p
	}
q:
	aa = v + 1
	if aa != h {
		u = int32(int64(u) + int64(int32(1)<<(uint(f)%32)))
		v = aa
		goto o
	}
	goto g
m:
	r = o
	E = p
	F = i
r:
	G = r + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	H = 8
	I = aj | E<<(uint(H)%32)
	s = F + H
	if uint32(s) < uint32(f) {
		r = G
		E = I
		F = s
		goto r
	}
	J = G
	t = I
	K = s
	goto n
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	w = Q
	U = 0
	x = P
s:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(V) < uint32(c) {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V - c
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + c
	z = U + 1
	m.T0[B].(func(*base.Module, int32, int32))(m, l4, z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if x&1 == 0 {
		goto t
	}
	X = 1
	Y = int32(uint32(w-X) >> (uint(X) % 32))
	m.T0[n].(func(*base.Module, int32, int32))(m, l4, Y)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l3, l4, y, ax, T, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		Z = Y
		goto c
	}
	e = d
	goto b
c:
	if z != f {
		w = Z
		U = z
		x = int32(uint32(x) >> 1)
		goto s
	}
	goto q
t:
	W = int32(uint32(w) >> 1)
	m.T0[n].(func(*base.Module, int32, int32))(m, l4, W)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	au = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l3, l4, at, y, T, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		Z = W
		goto c
	}
	e = d
	goto b
h:
	ac = 0
	goto i
j:
	ad = e
	goto k
}
func Fn19717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cY, b, D, E, F, G, aq, aT, aU, cZ, c0, H, aV, aW, aX, d int32
	var w, ar, I, e, aY, as, c1, c2, J, K, aZ, a0, f, c3, c4, a1 int32
	var o, a2, x, a3, L, a4, a5, at, a6, N, O, c5, a7, c6, a8, c7 int32
	var a9, c8, ba, bb, au, av, aw, bc, bd, be, bf, ax, P, Q, c, g int32
	var y, bg, c9, bh, bi, bj, da, bk, bl, bm, db, bn, bo, bp, dc, bq int32
	var br, bs, bt, dd, bu, bv, bw, bx, de, by, bz, bA, df, bB, bC, R int32
	var bD, bE, bF, h, z, ay, S, i, bG, az, dg, dh, T, U, bH, bI int32
	var j, di, dj, bJ, p, bK, A, bL, V, bM, bN, aA, bO, W, X, dk int32
	var bP, dl, bQ, dm, bR, dn, bS, bT, bU, bV, Y, Z, aB, bW, bX, aC int32
	var aD, aa, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, k, ab, B int32
	var q, aE, b9, do, dp, r, dq, s, ac, ad, ca, cb, dr, aF, aG, cc int32
	var cd, ce, cf, aH, cg, ae, af, ds, dt, ch, du, ci, dv, cj, dw, dx int32
	var aI, ck, cl, cm, aJ, cn, ag, aK, aL, aM, aN, ah, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, l, ai, C, t, aO, cz, dy, dz, u int32
	var dA, v, aj, ak, cA, cB, dB, aP, aQ, cC, cD, cE, cF, aR, cG, al int32
	var am, dC, dD, cH, dE, cI, dF, cJ, n, dG, aS, dH, an, cK, dI, cL int32
	var cM, dJ, cN, cO, cP, cQ, dK, cR, cS, dL, cT, cU, dM, cV, cW, cX int32
	var ao, ap int32
	cY = m.G0
	b = cY - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 != 0 {
		goto q
	}
	if 8 <= l2 {
		goto r
	}
	aJ = l0
	cn = l1
	ag = l2
	aK = E
	aL = D
s:
	if ag == 0 {
		cW = aK
		cX = aL
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	ah = b + 8
	co = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cp = 16
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	cr = cq
	cs = co
	ct = int32(uint32(cq) >> (uint(cp) % 32))
	cu = l3 + 252
	cv = int32(uint32(co) >> (uint(cp) % 32))
	cw = 3
	cx = 5
t:
	cy = 65535
	l = cr & cy
	ai = cs & cy
	C = ct
	t = cu
	aO = cv
	cz = cx
u:
	dy = *(*int32)(unsafe.Add(a, uint32(t-8)))
	dz = *(*int32)(unsafe.Add(a, uint32(t)))
	u = aO<<11 | int32(uint32(aO)>>5) - (dz + ((l^C)&ai ^ l))
	dA = *(*int32)(unsafe.Add(a, uint32(t-4)))
	v = ai<<13 | int32(uint32(ai)>>3) - (dA + (u ^ (l^u)&C))
	aj = C<<14 | int32(uint32(C)>>2) - (dy + ((u^v)&l ^ v))
	ak = 65535
	cA = aj & ak
	cB = 1
	dB = *(*int32)(unsafe.Add(a, uint32(t-12)))
	aP = u & ak
	aQ = l<<15 | int32(uint32(l)>>(uint(cB)%32)) - (dB + (aj&(aP^-1) | u&v))
	cC = aQ & ak
	cD = v & ak
	cE = t - 16
	cF = cz - cB
	if cF != 0 {
		l = cC
		ai = cD
		C = cA
		t = cE
		aO = aP
		cz = cF
		goto u
	}
	aR = cw - 1
	if aR != 0 {
		goto v
	}
	cJ = 16
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = cD | aP<<(uint(cJ)%32)
	*(*int32)(unsafe.Add(a, uint32(ah))) = cC | cA<<(uint(cJ)%32)
	n = cn + ag
	dG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aS = dG ^ aL
	dH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = dH ^ aK
	switch ag - 1 {
	case 0:
		cV = n
		goto c
	case 1:
		cT = n
		goto d
	case 2:
		cR = n
		goto e
	case 3:
		cP = n
		goto f
	case 4:
		cN = n
		goto g
	case 5:
		cL = n
		goto h
	case 6:
		goto w
	default:
		ao = aN
		ap = aM
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(l4))) = ap
	m.G0 = b + 16
	return
b:
	ao = cX
	ap = cW
	goto a
q:
	if 8 <= l2 {
		goto x
	}
	bf = l0
	ax = l1
	P = l2
	Q = E
	c = D
y:
	if P == 0 {
		cW = Q
		cX = c
		goto b
	}
	g = bf + P
	y = 0
	switch P - 1 {
	case 0:
		by = g
		bz = y
		bA = c
		goto i
	case 1:
		bu = g
		bv = y
		bw = c
		goto j
	case 2:
		bq = g
		br = y
		bs = c
		goto k
	case 3:
		bn = g
		bo = c
		goto l
	case 4:
		bk = g
		bl = y
		goto m
	case 5:
		bh = g
		bi = y
		goto n
	case 6:
		goto z
	default:
		bB = Q
		bC = c
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	R = b + 8
	bD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bE = 16
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	h = int32(uint32(bD) >> (uint(bE) % 32))
	z = bD
	ay = bF
	S = int32(uint32(bF) >> (uint(bE) % 32))
	i = l3
	bG = 3
	az = 5
o:
	dg = *(*int32)(unsafe.Add(a, uint32(i+12)))
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	T = -1
	U = 65535
	bH = (dh + (S&(h^T) + ay + h&z)) & U
	bI = 1
	j = bH<<(uint(bI)%32) | int32(uint32(bH)>>15)
	di = *(*int32)(unsafe.Add(a, uint32(i+8)))
	dj = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bJ = (dj + S + z&(j^T) + h&j) & U
	p = bJ<<2 | int32(uint32(bJ)>>14)
	bK = (di + z + h&(p^T) + j&p) & U
	A = bK<<3 | int32(uint32(bK)>>13)
	bL = (dg + h + j&(A^T) + A&p) & U
	V = bL<<5 | int32(uint32(bL)>>11)
	bM = i + 16
	bN = az - bI
	if bN != 0 {
		h = V
		z = A
		ay = j
		S = p
		i = bM
		az = bN
		goto o
	}
	aA = bG - 1
	if aA != 0 {
		goto B
	}
	bS = 65535
	bT = 16
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = A&bS | V<<(uint(bT)%32)
	*(*int32)(unsafe.Add(a, uint32(R))) = j&bS | p<<(uint(bT)%32)
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bV
	ao = bV
	ap = bU
	goto a
x:
	F = l0
	G = l1
	aq = l2
	aT = E
	aU = D
C:
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cZ ^ aT
	c0 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c0 ^ aU
	H = b + 8
	aV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aW = 16
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	d = int32(uint32(aV) >> (uint(aW) % 32))
	w = aV
	ar = aX
	I = int32(uint32(aX) >> (uint(aW) % 32))
	e = l3
	aY = 3
	as = 5
p:
	c1 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	J = -1
	K = 65535
	aZ = (c2 + (I&(d^J) + ar + d&w)) & K
	a0 = 1
	f = aZ<<(uint(a0)%32) | int32(uint32(aZ)>>15)
	c3 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	c4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	a1 = (c4 + I + w&(f^J) + d&f) & K
	o = a1<<2 | int32(uint32(a1)>>14)
	a2 = (c3 + w + d&(o^J) + f&o) & K
	x = a2<<3 | int32(uint32(a2)>>13)
	a3 = (c1 + d + f&(x^J) + x&o) & K
	L = a3<<5 | int32(uint32(a3)>>11)
	a4 = e + 16
	a5 = as - a0
	if a5 != 0 {
		d = L
		w = x
		ar = f
		I = o
		e = a4
		as = a5
		goto p
	}
	at = aY - 1
	if at != 0 {
		goto D
	}
	ba = 65535
	bb = 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = x&ba | L<<(uint(bb)%32)
	*(*int32)(unsafe.Add(a, uint32(H))) = f&ba | o<<(uint(bb)%32)
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = au
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(G+4))) = av
	aw = 8
	bc = F + aw
	bd = G + aw
	be = aq - aw
	if 15 < uint32(aq) {
		F = bc
		G = bd
		aq = be
		aT = au
		aU = av
		goto C
	}
	bf = bc
	ax = bd
	P = be
	Q = au
	c = av
	goto y
D:
	if at == 2 {
		goto E
	}
	a6 = 5
F:
	N = 63
	O = 2
	c5 = *(*int32)(unsafe.Add(a, uint32(l3+L&N<<(uint(O)%32))))
	a7 = c5 + f
	c6 = *(*int32)(unsafe.Add(a, uint32(l3+a7&N<<(uint(O)%32))))
	a8 = c6 + o
	c7 = *(*int32)(unsafe.Add(a, uint32(l3+a8&N<<(uint(O)%32))))
	a9 = c7 + x
	c8 = *(*int32)(unsafe.Add(a, uint32(l3+a9&N<<(uint(O)%32))))
	d = c8 + L
	w = a9
	ar = a7
	I = a8
	e = a4
	aY = at
	as = a6
	goto p
E:
	a6 = 6
	goto F
i:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(by-1))))
	bB = bz | df ^ Q
	bC = bA
	goto A
j:
	bx = bu - 1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	by = bx
	bz = de<<8 | bv
	bA = bw
	goto i
k:
	bt = bq - 1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	bu = bt
	bv = dd<<16 | br
	bw = bs
	goto j
l:
	bp = bn - 1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	bq = bp
	br = dc << 24
	bs = bo
	goto k
m:
	bm = bk - 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	bn = bm
	bo = bl | db ^ c
	goto l
n:
	bj = bh - 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	bk = bj
	bl = da<<8 | bi
	goto m
z:
	bg = g - 1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	bh = bg
	bi = c9 << 16
	goto n
B:
	if aA == 2 {
		goto G
	}
	bO = 5
H:
	W = 63
	X = 2
	dk = *(*int32)(unsafe.Add(a, uint32(l3+V&W<<(uint(X)%32))))
	bP = dk + j
	dl = *(*int32)(unsafe.Add(a, uint32(l3+bP&W<<(uint(X)%32))))
	bQ = dl + p
	dm = *(*int32)(unsafe.Add(a, uint32(l3+bQ&W<<(uint(X)%32))))
	bR = dm + A
	dn = *(*int32)(unsafe.Add(a, uint32(l3+bR&W<<(uint(X)%32))))
	h = dn + V
	z = bR
	ay = bP
	S = bQ
	i = bM
	bG = aA
	az = bO
	goto o
G:
	bO = 6
	goto H
r:
	Y = l0
	Z = l1
	aB = l2
	bW = E
	bX = D
I:
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	aa = b + 8
	bY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bZ = 16
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b1 = b0
	b2 = bY
	b3 = int32(uint32(b0) >> (uint(bZ) % 32))
	b4 = l3 + 252
	b5 = int32(uint32(bY) >> (uint(bZ) % 32))
	b6 = 3
	b7 = 5
J:
	b8 = 65535
	k = b1 & b8
	ab = b2 & b8
	B = b3
	q = b4
	aE = b5
	b9 = b7
K:
	do = *(*int32)(unsafe.Add(a, uint32(q-8)))
	dp = *(*int32)(unsafe.Add(a, uint32(q)))
	r = aE<<11 | int32(uint32(aE)>>5) - (dp + ((k^B)&ab ^ k))
	dq = *(*int32)(unsafe.Add(a, uint32(q-4)))
	s = ab<<13 | int32(uint32(ab)>>3) - (dq + (r ^ (k^r)&B))
	ac = B<<14 | int32(uint32(B)>>2) - (do + ((r^s)&k ^ s))
	ad = 65535
	ca = ac & ad
	cb = 1
	dr = *(*int32)(unsafe.Add(a, uint32(q-12)))
	aF = r & ad
	aG = k<<15 | int32(uint32(k)>>(uint(cb)%32)) - (dr + (ac&(aF^-1) | r&s))
	cc = aG & ad
	cd = s & ad
	ce = q - 16
	cf = b9 - cb
	if cf != 0 {
		k = cc
		ab = cd
		B = ca
		q = ce
		aE = aF
		b9 = cf
		goto K
	}
	aH = b6 - 1
	if aH != 0 {
		goto L
	}
	cj = 16
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cd | aF<<(uint(cj)%32)
	*(*int32)(unsafe.Add(a, uint32(aa))) = cc | ca<<(uint(cj)%32)
	dw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = bX ^ dw
	dx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bW ^ dx
	aI = 8
	ck = Y + aI
	cl = Z + aI
	cm = aB - aI
	if 15 < uint32(aB) {
		Y = ck
		Z = cl
		aB = cm
		bW = aC
		bX = aD
		goto I
	}
	aJ = ck
	cn = cl
	ag = cm
	aK = aC
	aL = aD
	goto s
L:
	if aH == 2 {
		goto M
	}
	cg = 5
N:
	ae = 63
	af = 2
	ds = *(*int32)(unsafe.Add(a, uint32(l3+ac&ae<<(uint(af)%32))))
	dt = *(*int32)(unsafe.Add(a, uint32(l3+aG&ae<<(uint(af)%32))))
	ch = 65535
	du = *(*int32)(unsafe.Add(a, uint32(l3+s&ae<<(uint(af)%32))))
	ci = r - du
	dv = *(*int32)(unsafe.Add(a, uint32(l3+ci&ae<<(uint(af)%32))))
	b1 = aG - dv
	b2 = s - ds
	b3 = (ac - dt) & ch
	b4 = ce
	b5 = ci & ch
	b6 = aH
	b7 = cg
	goto J
M:
	cg = 6
	goto N
v:
	if aR == 2 {
		goto O
	}
	cG = 5
P:
	al = 63
	am = 2
	dC = *(*int32)(unsafe.Add(a, uint32(l3+aj&al<<(uint(am)%32))))
	dD = *(*int32)(unsafe.Add(a, uint32(l3+aQ&al<<(uint(am)%32))))
	cH = 65535
	dE = *(*int32)(unsafe.Add(a, uint32(l3+v&al<<(uint(am)%32))))
	cI = u - dE
	dF = *(*int32)(unsafe.Add(a, uint32(l3+cI&al<<(uint(am)%32))))
	cr = aQ - dF
	cs = v - dC
	ct = (aj - dD) & cH
	cu = cE
	cv = cI & cH
	cw = aR
	cx = cG
	goto t
O:
	cG = 6
	goto P
c:
	*(*uint8)(unsafe.Add(a, uint32(cV-1))) = uint8(an)
	ao = aN
	ap = aM
	goto a
d:
	cU = cT - 1
	dM = int32(uint32(an) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(dM)
	cV = cU
	goto c
e:
	cS = cR - 1
	dL = int32(uint32(an) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(dL)
	cT = cS
	goto d
f:
	cQ = cP - 1
	dK = int32(uint32(an) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(dK)
	cR = cQ
	goto e
g:
	cO = cN - 1
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(aS)
	cP = cO
	goto f
h:
	cM = cL - 1
	dJ = int32(uint32(aS) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(dJ)
	cN = cM
	goto g
w:
	cK = n - 1
	dI = int32(uint32(aS) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(dI)
	cL = cK
	goto h
}
func Fn19721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, o, b, p, A, q, B, c, C, h, i, j, aq, D, ar int32
	var E, as, F, at, r, s, t, u, G, au, v, H, I, J, K, e int32
	var L, N, O, av, P, Q, R, aw, w, S, k, T, U, V, ax, ay int32
	var W, X, f, x, Y, az, y, Z, aA, aa, ab, ac, ad, l, ae, af int32
	var ag, ah, aB, ai, aj, aC, ak, al, n, z, am, aD, an, aE, ao, ap int32
	g = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	b = l0 + 128
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
	p = 1024
	if uint32(p) <= uint32(o) {
		goto c
	}
	A = o
d:
	if o <= 0 {
		goto e
	}
	q = A
f:
	B = 128
	if B <= d {
		goto g
	}
	c = d
h:
	if 0 < d {
		goto i
	}
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+c-1))))
	if d != 127 {
		goto k
	}
	T = I
	U = g
	V = c
l:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+U))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32((ax+T)&255)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(V+b))) = uint8(ay)
a:
	W = 128
	X = 7
	f = int32(uint32(q+X) >> 3)
	x = W - f
	Y = b + x
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(az&int32(base.Ui32(int32(255))>>(uint((0-q)&X)%32)))+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(y)
	if f == W {
		goto b
	}
	if x&1 != 0 {
		goto m
	}
	ab = x
	ac = y
n:
	if f == 127 {
		goto b
	}
	ad = b - 2
	l = ab
	ae = ac
o:
	af = l + ad
	ag = 1
	ah = ad + f + l
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ah+ag))))
	ai = 255
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aB^ae&ai)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(af+ag))) = uint8(aj)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32((aj^aC)&ai)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ak)
	al = l - 2
	if al != 0 {
		l = al
		ae = ak
		goto o
	}
b:
	n = l0 + 380
	z = 131
p:
	am = b + z
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(am-5))))
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	an = 4
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(am-7))))
	*(*int32)(unsafe.Add(a, uint32(n-an))) = aE
	ao = z - an
	if 3 < ao {
		n = n - 8
		z = ao
		goto p
	}
	return 1
c:
	A = p
	goto d
e:
	q = p
	goto f
g:
	c = B
	goto h
i:
	C = c & 3
	if 4 <= d {
		goto q
	}
	s = g
r:
	t = l1 + s
	u = b + s
	G = C
s:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(au)
	v = 1
	H = G - v
	if H != 0 {
		t = t + v
		u = u + v
		G = H
		goto s
	}
t:
	if 127 < uint32(d) {
		goto a
	}
	goto j
q:
	h = g
u:
	i = b + h
	j = l1 + h
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aq)
	D = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j+D))))
	*(*uint8)(unsafe.Add(a, uint32(i+D))) = uint8(ar)
	E = 2
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j+E))))
	*(*uint8)(unsafe.Add(a, uint32(i+E))) = uint8(as)
	F = 3
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j+F))))
	*(*uint8)(unsafe.Add(a, uint32(i+F))) = uint8(at)
	r = h + 4
	if c&252 != r {
		h = r
		goto u
	}
	if C == 0 {
		goto t
	}
	s = r
	goto r
k:
	J = 128 - c
	K = 0
	e = b
	L = I
	N = K
v:
	O = e + c
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	P = 255
	Q = int32(*(*uint8)(unsafe.Add(a, uint32((av+L)&P)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(Q)
	R = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e+R))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32((Q+aw)&P)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(O+R))) = uint8(w)
	S = 2
	k = N - S
	if K-J&-2 != k {
		e = e + S
		L = w
		N = k
		goto v
	}
	if J&1 == 0 {
		goto a
	}
	T = w
	U = 0 - k
	V = c - k
	goto l
m:
	Z = 127 - f
	ap = 255
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ap))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(aA^y&ap)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(b+Z))) = uint8(aa)
	ab = Z
	ac = aa
	goto n
}
func Fn19761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, v, w, x, y, ae, af, ag, o, z, A, B, p, c, d, b int32
	var e, C, D, q, N, ah, ai, aj, ak, r, O, P, al, am, an, E int32
	var ao, ap, F, aq, ar, G, as, at, s, Q, R, S, H, h, i, T int32
	var au, av, aw, U, ax, ay, V, az, aA, W, aB, aC, I, X, Y, J int32
	var t, u, f, g, aD, aE, aF, aG, Z, j, aa, l, ab, ac, aH, ad int32
	var aI, aJ, K, aK, aL, aM, L, n int32
	k = *(*int32)(unsafe.Add(a, uint32(l5)))
	if k < 0 {
		goto f
	}
	if k == 0 {
		goto g
	}
	if l2 == 0 {
		goto h
	}
	v = l0
	w = l1
	x = l2
	y = k
i:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l4+y))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ag)
	o = 1
	z = x - o
	A = w + o
	B = v + o
	p = (y + o) & 15
	if p == 0 {
		c = B
		d = A
		b = p
		e = z
		goto c
	}
	if x != 1 {
		v = B
		w = A
		x = z
		y = p
		goto i
	}
	c = B
	d = A
	b = p
	e = z
c:
	if (d|l4|c)&3 != 0 {
		goto j
	}
	if uint32(e) < 16 {
		t = c
		u = d
		f = b
		g = e
		goto e
	}
	m.T0[l6].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	if 15 < uint32(b) {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l4+b)))
	an = *(*int32)(unsafe.Add(a, uint32(c+b)))
	*(*int32)(unsafe.Add(a, uint32(d+b))) = am ^ an
	if 11 < uint32(b) {
		goto a
	}
	E = b + 4
	ao = *(*int32)(unsafe.Add(a, uint32(E+l4)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+E)))
	*(*int32)(unsafe.Add(a, uint32(d+E))) = ao ^ ap
	if 7 < uint32(b) {
		goto a
	}
	F = b | 8
	aq = *(*int32)(unsafe.Add(a, uint32(F+l4)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+F)))
	*(*int32)(unsafe.Add(a, uint32(d+F))) = aq ^ ar
	if 3 < uint32(b) {
		goto a
	}
	G = b + 12
	as = *(*int32)(unsafe.Add(a, uint32(l4+G)))
	at = *(*int32)(unsafe.Add(a, uint32(c+G)))
	*(*int32)(unsafe.Add(a, uint32(d+G))) = as ^ at
a:
	s = 16
	Q = c + s
	R = d + s
	S = 0
	H = e - s
	if uint32(H) < uint32(s) {
		t = Q
		u = R
		f = S
		g = H
		goto e
	}
	h = Q
	i = R
	T = H
k:
	m.T0[l6].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l4)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i))) = av ^ aw
	U = 4
	ax = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(h+U)))
	*(*int32)(unsafe.Add(a, uint32(i+U))) = ax ^ ay
	V = 8
	az = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(h+V)))
	*(*int32)(unsafe.Add(a, uint32(i+V))) = az ^ aA
	W = 12
	aB = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(h+W)))
	*(*int32)(unsafe.Add(a, uint32(i+W))) = aB ^ aC
	I = 16
	X = h + I
	Y = i + I
	J = T - I
	if 15 < uint32(J) {
		h = X
		i = Y
		T = J
		goto k
	}
	t = X
	u = Y
	f = S
	g = J
e:
	if g == 0 {
		n = f
		goto b
	}
	m.T0[l6].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	if g&1 != 0 {
		goto l
	}
	j = f
	aa = g
m:
	if g == 1 {
		n = j
		goto b
	}
	l = 0
n:
	ab = l + (u + j)
	ac = l + (l4 + j)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ad = l + (t + j)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aJ = aH ^ aI
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aJ)
	K = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ac+K))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ad+K))))
	aM = aK ^ aL
	*(*uint8)(unsafe.Add(a, uint32(ab+K))) = uint8(aM)
	L = l + 2
	if aa != L {
		l = L
		goto n
	}
	n = L + j
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = n
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = -1
	return
g:
	c = l0
	d = l1
	b = k
	e = l2
	goto c
h:
	c = l0
	d = l1
	b = k
	e = l2
	goto c
j:
	if e == 0 {
		n = b
		goto b
	}
	C = c
	D = d
	q = b
	N = e
o:
	if q == 0 {
		goto p
	}
q:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l4+q))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ak = ai ^ aj
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ak)
	r = 1
	O = (q + r) & 15
	P = N - r
	if P != 0 {
		C = C + r
		D = D + r
		q = O
		N = P
		goto o
	}
	n = O
	goto b
p:
	m.T0[l6].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto q
	}
d:
	return
l:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l4+f))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t+f))))
	aG = aE ^ aF
	*(*uint8)(unsafe.Add(a, uint32(u+f))) = uint8(aG)
	Z = 1
	j = f + Z
	aa = g - Z
	goto m
}
func Fn20079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, A, j, c, B, g, C, D, E, F, n, G, o, H, p, q int32
	var h, I, r, k, s, d, t, b, J, K, L, N, O, u, P, v int32
	var Q, w, x, i, R, y, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, f, aj, ak, al, z, am, an, e int32
	_, _ = ad, af
	l = 0
	if l2 == l {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	j = 0
h:
	c = Fn19863(m, base.I64_extend_i32_u(j+25))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	k = c + 24
	s = j + 1
	if s != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	d = c
	t = k
l:
	b = Fn20100(m, l0+388, t, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b == 0 {
		e = d
		goto b
	}
	if b == d {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f != 0 {
		goto n
	}
o:
	Fn19979(m, l0, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = d
b:
	return e
f:
	d = l
	t = l1
	goto l
g:
	A = Fn27955(m, l1)
	a = m.M
	j = A & 1073741823
	goto h
a:
	return 0
i:
	g = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if C != 0 {
		e = g
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if D != 0 {
		e = g
		goto b
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < F {
		goto p
	}
q:
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(n)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = G + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if o == n {
		e = g
		goto b
	}
	Fn19917(m, o, 8397341, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 7
	q = *(*int32)(unsafe.Add(a, uint32(p)+168))
	if q == 0 {
		e = g
		goto b
	}
	h = q
r:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 7
	I = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = I + 1
	r = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if r != 0 {
		h = r
		goto r
	}
	e = g
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto q
j:
	base.MemoryCopy(m, k, l1, s)
	goto k
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K != 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L != 0 {
		goto c
	}
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < O {
		goto s
	}
t:
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(u)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = P + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if v == u {
		goto c
	}
	Fn19917(m, v, 8397341, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 7
	x = *(*int32)(unsafe.Add(a, uint32(w)+168))
	if x == 0 {
		goto c
	}
	i = x
u:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 7
	R = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = R + 1
	y = *(*int32)(unsafe.Add(a, uint32(i)+168))
	if y != 0 {
		i = y
		goto u
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(S) <= uint32(d) {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(T) <= uint32(d) {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(d) < uint32(V) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto t
d:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if X != 0 {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	if Z != 0 {
		goto x
	}
y:
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[ah].(func(*base.Module, int32))(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return 0
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	return 0
w:
	Fn19856(m, l0, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
x:
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 25702016
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = ae - ab
	af = 25702052
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = ag - 1
	goto y
n:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aj | 16384
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if ak == 0 {
		goto z
	}
e:
	Fn19853(m, l0, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto o
z:
	al = *(*int32)(unsafe.Add(a, uint32(f)+24))
	z = al - 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z
	if z != 0 {
		goto A
	}
	goto e
	goto e
}
func Fn20166(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, l, n, o, p, q, r, e, b, s, t, u, v, w, x int32
	var y, z, c, A, B, C, D, h, W, X, Y, Z, E, aa, i, ab int32
	var ac int32
	var F, G, H, I, J, K, L, N, ad, f, g, O, P, Q, R, S int64
	var T, U, V, ae, d, af int64
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	F = base.I64_extend_i32_u(j) & 255
	if 0 <= j {
		b = l1
		g = F
	} else {
		k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
		G = base.I64_extend_i32_u(k&127) | F<<7&16256
		if 0 <= k {
			f = G
			e = l1 + 1
		} else {
			l = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
			H = base.I64_extend_i32_u(l&127) | G<<7
			if 0 <= l {
				f = H
				e = l1 + 2
			} else {
				n = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
				I = base.I64_extend_i32_u(n&127) | H<<7
				if 0 <= n {
					f = I
					e = l1 + 3
				} else {
					o = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
					J = base.I64_extend_i32_u(o&127) | I<<7
					if 0 <= o {
						f = J
						e = l1 + 4
					} else {
						p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
						K = base.I64_extend_i32_u(p&127) | J<<7
						if 0 <= p {
							f = K
							e = l1 + 5
						} else {
							q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
							L = base.I64_extend_i32_u(q&127) | K<<7
							if 0 <= q {
								f = L
								e = l1 + 6
							} else {
								r = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
								N = base.I64_extend_i32_u(r&127) | L<<7
								if 0 <= r {
									f = N
									e = l1 + 7
								} else {
									ad = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
									f = ad&127 | N<<7
									e = l1 + 8
								}
							}
						}
					}
				}
			}
		}
		b = e
		g = f & 4294967295
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	O = base.I64_extend_i32_u(s) & 255
	if 0 <= s {
		d = O
		c = b + 1
	} else {
		t = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
		P = base.I64_extend_i32_u(t)&255 ^ O<<7
		if t < 0 {
			u = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
			Q = base.I64_extend_i32_u(u)&255 ^ P<<7
			if u < 0 {
				v = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
				R = base.I64_extend_i32_u(v)&255 ^ Q<<7 ^ 270548992
				if 0 <= v {
					d = R
					c = b + 4
				} else {
					w = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
					S = base.I64_extend_i32_u(w)&255 ^ R<<7 ^ 16384
					if 0 <= w {
						d = S
						c = b + 5
					} else {
						x = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
						T = base.I64_extend_i32_u(x)&255 ^ S<<7 ^ 16384
						if 0 <= x {
							d = T
							c = b + 6
						} else {
							y = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
							U = base.I64_extend_i32_u(y)&255 ^ T<<7 ^ 16384
							if 0 <= y {
								d = U
								c = b + 7
							} else {
								z = int32(*(*int8)(unsafe.Add(a, uint32(b)+8)))
								V = base.I64_extend_i32_u(z)&255 ^ U<<7 ^ 16384
								if 0 <= z {
									d = V
									c = b + 8
								} else {
									ae = int64(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
									d = ae | V<<8 ^ 32768
									c = b + 9
								}
							}
						}
					}
				}
			} else {
				d = Q ^ 2113536
				c = b + 3
			}
		} else {
			d = P & 16383
			c = b + 2
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = d
	A = base.I32_wrap_i64(g)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = A
	B = c + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = B
	af = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint64(g) <= uint64(af) {
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(g)
		C = B - l1 + A
		if C&65532 != 0 {
			D = C
		} else {
			D = 4
		}
		*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(D)
		return
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+40))
	Z = base.I32_rem_u_s(W-h, Y-4)
	E = h + Z
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if aa < E {
		i = h
	} else {
		i = E
	}
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(i)
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ac = ab + i - l1 + 4
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(ac)
	return
}
func Fn20450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, H, I, J, K, u, L, N, O, g, P, Q, R, S, T int32
	var o, U, V, W, p, X, Y, Z, aa, h, q, r, ab, ac, ad, ae int32
	var s, af, ag, ah, b, e, v, i, d, ai, w, t, aj, j, k, l int32
	var x, y, ak, z, A, B, al, C, am, an, n int32
	var D, E, F, G int64
	_ = V
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == f {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = q<<2 + 8
	ab = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(ab) <= uint32(l1) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(ac) <= uint32(l1) {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(l1) < uint32(ad) {
		goto b
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+310)))
	if uint32(ae) < uint32(r) {
		goto b
	}
	b = l1
	e = q
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	if l2 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = Fn19876(m, c, base.I64_extend_i32_u(i)+1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	if i != 0 {
		goto j
	}
k:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(i+d))) = uint8(w)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[100]))))
	if w <= aj {
		goto g
	}
	if t == 91 {
		goto l
	}
	j = t
m:
	k = 1
	l = d
n:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k+d))))
	if j == x {
		goto o
	}
	z = k
	A = x
p:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(A)
	B = 1
	k = z + B
	l = l + B
	goto n
d:
	return n
q:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	b = h
	e = f
	goto c
h:
	if c != 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	if J != 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, _consts[101]))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = Z
t:
	if h != 0 {
		goto q
	}
	return 0
r:
	H = Fn19876(m, c, 8)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		h = H
		goto t
	}
a:
	return 0
s:
	K = *(*int32)(unsafe.Add(a, _consts[102]))
	u = m.T0[K].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(N) <= 7 {
		goto u
	}
v:
	D = *(*int64)(unsafe.Add(a, _consts[104]))
	if D <= 0 {
		goto f
	}
	E = base.I64_extend_i32_s(u)
	F = int64(*(*uint32)(unsafe.Add(a, _consts[7])))
	if D-E <= F {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = 0
f:
	O = *(*int32)(unsafe.Add(a, _consts[101]))
	g = m.T0[O].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if g == 0 {
		n = f
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	o = R + T
	*(*int32)(unsafe.Add(a, _consts[7])) = o
	U = *(*int32)(unsafe.Add(a, _consts[106]))
	if uint32(U) < uint32(o) {
		goto x
	}
y:
	V = 25702052
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	p = W + 1
	*(*int32)(unsafe.Add(a, _consts[8])) = p
	X = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(X) < uint32(p) {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	b = g
	e = f
	goto c
u:
	*(*int32)(unsafe.Add(a, _consts[103])) = 8
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[105])) = 1
	G = *(*int64)(unsafe.Add(a, _consts[108]))
	if G == 0 {
		goto f
	}
	if F < G-E {
		goto f
	}
	n = f
	goto d
x:
	*(*int32)(unsafe.Add(a, _consts[106])) = o
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[107])) = p
	goto A
b:
	s = Fn19877(m, c, l1, base.I64_extend_i32_u(r))
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if s != 0 {
		goto B
	}
	Fn19858(m, c, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return 0
i:
	if 129 <= uint32(r) {
		goto b
	}
	b = l1
	e = q
	goto c
B:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	b = s
	e = ag
	goto c
g:
	C = 2
	*(*int32)(unsafe.Add(a, uint32(b+e<<(uint(C)%32)+4))) = d
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(am) < uint32(C) {
		n = b
		goto d
	}
	Fn20439(m, l0, d, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = b
	goto d
C:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(al)
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+e<<2+4))) = 0
	return b
j:
	base.MemoryCopy(m, d, v, i)
	goto k
l:
	j = 93
	goto m
o:
	y = k + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+y))))
	if j != ak {
		goto C
	}
	z = y
	A = j
	goto p
}
func Fn20460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, B, C, q, h, D, r, E, i, j, e, k, s, F, G int32
	var H, l, I, t, J, K, n, L, N, O, u, P, Q, v, R, w int32
	var x, f, o, y, S, T, g, p, z, U, V, W, X, Y, Z, aa int32
	var ab, b, A, ac int32
	c = 0
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if d != 2 {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if B&1 == 0 {
		goto h
	}
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(C)
d:
	b = 2
a:
	return b
i:
	ac = 171
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A | w
	return 1
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch q - 142 {
	case 0, 34, 37:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 29, 31, 32, 33, 35, 36:
		b = c
		goto a
	case 15:
		goto o
	case 26, 27, 28:
		goto e
	case 30:
		goto p
	default:
	}
	switch q - 60 {
	case 0:
		goto q
	default:
		b = c
		goto a
	case 12:
	}
b:
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(ab)
	goto d
e:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if Y&32 != 0 {
		goto r
	}
	if d != 3 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Z == aa {
		b = c
		goto a
	}
	goto b
o:
	switch d - 4 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		b = c
		goto a
	}
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w&67110912 != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = 0
u:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+x))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[109]))))
	if o == y {
		goto v
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[110]))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[110]))))
	if S == T {
		goto j
	}
	g = 0
w:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g+x))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[111]))))
	if p == z {
		goto x
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[110]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[110]))))
	if U != V {
		goto e
	}
y:
	g = g + 1
	goto w
p:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(h&1048576 == 0)&base.B2i32(uint32(d) <= 3) != 0 {
		goto k
	}
	if h&16777216 != 0 {
		goto k
	}
	if d != 5 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h | 1073741824
	return 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == 0 {
		R = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(R)
		goto d
	}
	r = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if E&1 != 0 {
		l = r
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i == 0 {
		l = r
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j <= 0 {
		goto c
	}
	e = j
	k = i + 8
z:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if s != 0 {
		goto A
	}
	if e < 2 {
		goto c
	}
B:
	e = e - 1
	k = k + 16
	goto z
l:
	return v
m:
	v = 2
	goto l
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+84)))
	n = Fn20098(m, t, J, l, K, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto n
	}
	if n == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if N != 0 {
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if O&40 == 0 {
		goto g
	}
	u = 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if P&u == 0 {
		v = u
		goto l
	}
g:
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(Q)
	goto m
c:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if H == 0 {
		goto m
	}
	l = j
	goto f
A:
	F = Fn20461(m, l0, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto n
	}
	if F != 0 {
		goto c
	}
	if 1 < e {
		goto B
	}
	goto c
n:
	return 0
j:
	f = f + 1
	goto u
v:
	if o != 0 {
		goto j
	}
	A = 268435456
	goto i
x:
	if p != 0 {
		goto y
	}
	A = 536870912
	goto i
s:
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(X)
	goto d
t:
	W = 122
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(W)
	return 0
r:
	if d == 2 {
		goto b
	}
	b = c
	goto a
}
func Fn20786(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, K, L, c, N, O, d, A, P, B, Q, e, R, C, S, f int64
	var T, q, g, r, U, V, D, k, W, X, Y, Z, E, h, s, aa int32
	var ab, F, l, ac, ad, ae, af, t, ag, ah, ai, aj, b, ak, i, u int32
	var al, am, G, n, an, ao, ap, aq, j, v, ar, as, H, o, at, au int32
	var av, aw, I, J, ax int32
	var w, x, y, z float64
	_, _, _, _ = Z, af, aq, aw
	p = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(T)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if r&36 != 0 {
		goto f
	}
	if r&8 != 0 {
		goto g
	}
	if r&18 == 0 {
		c = p
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if U == 0 {
		c = p
		goto a
	}
	V = m.G0
	D = 16
	k = V - D
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	Z = Fn20042(m, W, k+8, X, Y)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(k)+8))
	m.G0 = k + D
	c = L
a:
	E = base.I32_wrap_i64(c)
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if s&36 != 0 {
		goto h
	}
	if s&8 != 0 {
		goto i
	}
	if s&18 == 0 {
		d = p
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aa == 0 {
		d = p
		goto b
	}
	ab = m.G0
	F = 16
	l = ab - F
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	af = Fn20042(m, ac, l+8, ad, ae)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(l)+8))
	m.G0 = l + F
	d = O
b:
	t = E<<3 + 48
	A = base.I64_extend_i32_u(t)
	if q != 0 {
		goto j
	}
	ai = Fn19863(m, A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	b = ai
k:
	if b == 0 {
		goto l
	}
	if t != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	if u&36 != 0 {
		goto o
	}
	if u&8 != 0 {
		goto p
	}
	B = 0
	if u&18 == 0 {
		e = B
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if al == 0 {
		e = B
		goto c
	}
	am = m.G0
	G = 16
	n = am - G
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	aq = Fn20042(m, an, n+8, ao, ap)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(n)+8))
	m.G0 = n + G
	e = Q
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if v&36 != 0 {
		goto q
	}
	if v&8 != 0 {
		goto r
	}
	C = 0
	if v&18 == 0 {
		f = C
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ar == 0 {
		f = C
		goto d
	}
	as = m.G0
	H = 16
	o = as - H
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	aw = Fn20042(m, at, o+8, au, av)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + H
	f = S
d:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = base.I32_wrap_i64(d)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(f)
	J = 48
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + J
	Fn19995(m, l0, b, J, I, 14144)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	return
f:
	K = *(*int64)(unsafe.Add(a, uint32(g)))
	c = K
	goto a
g:
	w = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(w, float64(-9.223372036854775e+18)) != 0 {
		goto s
	}
	if base.F64_gt(w, float64(9.223372036854775e+18)) != 0 {
		goto t
	}
	c = base.I64_trunc_sat_f64_s(w)
	goto a
s:
	c = int64(-9223372036854775807 - 1)
	goto a
t:
	c = 9223372036854775807
	goto a
h:
	N = *(*int64)(unsafe.Add(a, uint32(h)))
	d = N
	goto b
i:
	x = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(x, float64(-9.223372036854775e+18)) != 0 {
		goto u
	}
	if base.F64_gt(x, float64(9.223372036854775e+18)) != 0 {
		goto v
	}
	d = base.I64_trunc_sat_f64_s(x)
	goto b
u:
	d = int64(-9223372036854775807 - 1)
	goto b
v:
	d = 9223372036854775807
	goto b
j:
	ag = Fn19876(m, q, A)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		b = ag
		goto k
	}
e:
	return
l:
	Fn19997(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	return
m:
	base.MemoryFill(m, b, int32(0), t)
	goto n
o:
	P = *(*int64)(unsafe.Add(a, uint32(i)))
	e = P
	goto c
p:
	y = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(y, float64(-9.223372036854775e+18)) != 0 {
		goto w
	}
	if base.F64_gt(y, float64(9.223372036854775e+18)) != 0 {
		goto x
	}
	e = base.I64_trunc_sat_f64_s(y)
	goto c
w:
	e = int64(-9223372036854775807 - 1)
	goto c
x:
	e = 9223372036854775807
	goto c
q:
	R = *(*int64)(unsafe.Add(a, uint32(j)))
	f = R
	goto d
r:
	z = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(z, float64(-9.223372036854775e+18)) != 0 {
		goto y
	}
	if base.F64_gt(z, float64(9.223372036854775e+18)) != 0 {
		goto z
	}
	f = base.I64_trunc_sat_f64_s(z)
	goto d
y:
	f = int64(-9223372036854775807 - 1)
	goto d
z:
	f = 9223372036854775807
	goto d
}
func Fn21127(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var aF, k, aG, d, L, q, aH, e, N, aI, O, aJ, aK, aL, aM, aN int32
	var aO, P, r, aP, aQ, aR, s, aS, aT, Q, R, S, aU, b, aV, aW int32
	var c, f, A, T, U, V, B, W, l, X, t, Y, C, Z, aa, D int32
	var u, ab, ac, ad, ae, af, ag, aX, ah, g, h, i, E, ai, aj, ak int32
	var F, al, n, am, v, an, G, ao, ap, H, w, aq, ar, as, at, au int32
	var aY, av, aZ, x, I, a0, aw, a1, a2, a3, J, a4, a5, ax, ay, a6 int32
	var a7, a8, a9, ba, j, K, bb, y, az, aA, aB, bc, bd, z, aC, be int32
	var bf int32
	var o, bg, bh, aD, p, bi, bj, bk, aE int64
	aF = m.G0
	k = aF - 16
	m.G0 = k
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aG == 0 {
		goto h
	}
i:
	m.G0 = k + 16
	return
h:
	d = l0 + 44
	o = 0
j:
	L = base.I32_wrap_i64(o)
	q = L << 5
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	e = q + aH
	N = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(aI)+120))
	if O <= N {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a8 != 0 {
		goto l
	}
	y = e
	az = 1
m:
	if o == 0 {
		goto n
	}
	aA = y - 32
o:
	bk = int64(*(*int32)(unsafe.Add(a, uint32(aA))))
	aB = y + 16
	Fn21056(m, d, aB, base.I64_extend_i32_u(base.B2i32(O <= N)))
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn21056(m, d, aB, bk)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	z = y
	aC = az
	aE = l2
p:
	Fn21056(m, d, z+16, aE)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 1
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if bf|aC == 0 {
		o = o + 1
		goto j
	}
	goto i
d:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
	y = j
	az = K
	goto m
e:
	bj = int64(*(*int32)(unsafe.Add(a, uint32(b))))
	Fn21056(m, d, x, bj)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn21056(m, d, x, aD)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	j = b
	goto d
l:
	bi = *(*int64)(unsafe.Add(a, uint32(e)+8))
	z = e
	aC = 1
	aE = l2 - bi
	goto p
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto e
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(aK)
	bg = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn21055(m, l0, bg+(o<<31+bh<<37)+68719476736, aL, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aO == 0 {
		goto q
	}
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	j = aT + q
	goto d
a:
	return
g:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aV != 0 {
		j = b
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = aW + 1
	f = k + 8
	A = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= A {
		goto s
	}
	T = 255
	U = A & T
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	B = V & T
	if 0 <= V {
		goto t
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	l = (W&127 | U<<14) & 2080895
	if 0 <= W {
		goto u
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	t = (B<<14 | X&127) & 2080895
	if 0 <= X {
		goto v
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = Y | l<<14
	Z = base.I32_extend8_s(Y)
	if 0 <= Z {
		goto w
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	D = aa&255 | t<<14
	u = t | l<<7
	if 0 <= aa {
		goto x
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	ac = ab&255 | C<<14
	if 0 <= ab {
		goto y
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	af = ae&255 | D<<14
	ag = ac & 2080895
	if 0 <= ae {
		goto z
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ah = 15
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(af<<8&532709120|(aX|ag<<(uint(ah)%32))) | base.I64_extend_i32_u(int32(uint32(Z)>>3)&ah|u<<4)<<32
	g = 9
b:
	h = g + c
	i = k + 8
	E = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 0 <= E {
		goto A
	}
	ai = 255
	aj = E & ai
	ak = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	F = ak & ai
	if 0 <= ak {
		goto B
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	n = (al&127 | aj<<14) & 2080895
	if 0 <= al {
		goto C
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	v = (F<<14 | am&127) & 2080895
	if 0 <= am {
		goto D
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	G = an | n<<14
	ao = base.I32_extend8_s(an)
	if 0 <= ao {
		goto E
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	H = ap&255 | v<<14
	w = v | n<<7
	if 0 <= ap {
		goto F
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	ar = aq&255 | G<<14
	if 0 <= aq {
		goto G
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	at = as&255 | H<<14
	au = ar & 2080895
	if 0 <= as {
		goto H
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	av = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(at<<8&532709120|(aY|au<<(uint(av)%32))) | base.I64_extend_i32_u(int32(uint32(ao)>>3)&av|w<<4)<<32
c:
	aD = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	x = b + 48
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 9 <= uint32(I) {
		goto I
	}
	if I != 0 {
		goto J
	}
	aw = 64
K:
	p = base.I64_extend_i32_u(aw)
L:
	if uint64(p) < 9 {
		p = p << 1
		goto L
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	a2 = Fn19861(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto f
	}
	J = Fn19865(m, a1, p)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if J == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(p)
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ax = J
	ay = a5
M:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+ay))) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7 + 1
	goto e
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	R = (r - Q) << 5
	if R != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = s
	S = s + q
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU != 0 {
		j = S
		goto d
	}
	b = S
	goto g
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	r = L + 2
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if r < aP {
		goto Q
	}
	aQ = Fn19861(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto r
Q:
	b = P + q
	goto g
R:
	s = Fn19865(m, P, base.I64_extend_i32_u(r<<5))
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if s != 0 {
		goto N
	}
	goto S
O:
	base.MemoryFill(m, s+Q<<5, int32(0), R)
	goto P
s:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(A) & 255
	g = 1
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(U<<7&16256 | B)
	g = 2
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(l | B<<7&16256)
	g = 3
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(t | l<<7)
	g = 4
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(C|t<<7) | base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
	g = 5
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(D|C<<7&266354560) | base.I64_extend_i32_u(int32(uint32(u)>>18))<<32
	g = 6
	goto b
y:
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(ac&-266354561|D<<(uint(ad)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(u)>>11))<<32
	g = ad
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(af&-266354561|ag<<7) | base.I64_extend_i32_u(int32(uint32(u)>>4))<<32
	g = 8
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(E) & 255
	goto c
B:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aj<<7&16256 | F)
	goto c
C:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(n | F<<7&16256)
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(v | n<<7)
	goto c
E:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(G|v<<7) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	goto c
F:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(H|G<<7&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	goto c
G:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(ar&-266354561|H<<7&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>11))<<32
	goto c
H:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(at&-266354561|au<<7) | base.I64_extend_i32_u(int32(uint32(w)>>4))<<32
	goto c
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	ax = a0
	ay = 0
	goto M
J:
	aw = I
	goto K
n:
	aA = l1 + 4
	goto o
}
func Fn21665(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, h, b, aE, S, T, aF, U, c, d, aG, n, aH, aI, aJ, o int32
	var aK, aL, aM, aN, V, aO, aP, aQ, aR, aS, aT, W, t, X, Y, aU int32
	var aV, Z, k, aW, aa, aX, aY, aZ, a0, a1, a2, a3, a4, ab, a5, a6 int32
	var a7, a8, a9, ba, ac, bb, bc, bd, ad, be, bf, bg, ae, bh, bi, bj int32
	var bk, bl, e int32
	var bm, bn, af, bo, bp, bq, ag, br, u, v, bs, bt, w, ah, ai, bu int64
	var x, aj, y, p, z, ak, al, A, B, am, bv, C, bw, an, bx, q int64
	var ao, by, i, ap, bz, bA, bB, aq, bC, D, E, bD, bE, F, ar, as int64
	var bF, G, at, H, r, I, au, av, J, K, aw, bG, L, bH, ax, bI int64
	var s, ay, bJ, j, N, bK, O, bL, bM, az, bN, aA, bO, f, P, bP int64
	var bQ, aB, bR, aC, bS, g, aD, Q, R int64
	l = m.G0
	h = l + -64
	m.G0 = h
	b = l0 + 1216
	bm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bm <= 0 {
		goto p
	}
	S = 1
q:
	if S&1 == 0 {
		goto r
	}
s:
	c = l0 + 1112
	d = l0 + 1056
	Fn22133(m, d)
	a = m.M
	af = 0
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aG&1 != 0 {
		i = af
		goto e
	}
	bo = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if bo == 0 {
		i = af
		goto e
	}
	n = l0 + 1168
	bp = *(*int64)(unsafe.Add(a, uint32(c)+56))
	bq = *(*int64)(unsafe.Add(a, uint32(d)))
	if bp == bq {
		goto t
	}
u:
	ag = Fn22135(m, d, n)
	a = m.M
	if ag < 0 {
		goto i
	}
	br = *(*int64)(unsafe.Add(a, uint32(c)+48))
	u = br + ag
	v = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if u < v {
		goto i
	}
	bs = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bt
	w = base.I64_div_s(u, v)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = u - w*v
	ah = 9223372036854775807
	ai = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bu = base.I64_div_s(ah, w)
	if bu < ai {
		goto v
	}
	x = ai * w
w:
	aj = *(*int64)(unsafe.Add(a, uint32(c)+40))
	y = x + aj
	if base.B2i32(aj < 0)^base.B2i32(y < x) != 0 {
		goto x
	}
	p = y
y:
	z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if p < z {
		goto z
	}
	ak = z
A:
	if z == 0 {
		goto B
	}
	al = ak
C:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = al
i:
	A = 0
	B = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if A < B {
		i = A
		goto e
	}
	am = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bv = *(*int64)(unsafe.Add(a, uint32(c)+48))
	C = am - bv
	if 0 <= B {
		q = C
		goto n
	}
	bw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	an = base.I64_div_s(B*-100, bw)
	if an == 0 {
		q = C
		goto n
	}
	bx = base.I64_div_s(an*am, int64(100))
	q = bx + C
n:
	ao = Fn22135(m, d, n)
	a = m.M
	if q <= ao {
		i = A
		goto e
	}
	by = base.I64_div_u_s(q-ao+999, int64(1000))
	i = by
e:
	ap = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if aJ&1 != 0 {
		j = ap
		goto f
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bz == 0 {
		j = ap
		goto f
	}
	o = l0 + 1272
	bA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bB = *(*int64)(unsafe.Add(a, uint32(d)))
	if bA == bB {
		goto D
	}
E:
	aq = Fn22135(m, d, o)
	a = m.M
	if aq < 0 {
		goto j
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	D = bC + aq
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if D < E {
		goto j
	}
	bD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bE
	F = base.I64_div_s(D, E)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D - F*E
	ar = 9223372036854775807
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bF = base.I64_div_s(ar, F)
	if bF < as {
		goto F
	}
	G = as * F
G:
	at = *(*int64)(unsafe.Add(a, uint32(b)+40))
	H = G + at
	if base.B2i32(at < 0)^base.B2i32(H < G) != 0 {
		goto H
	}
	r = H
I:
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if r < I {
		goto J
	}
	au = I
K:
	if I == 0 {
		goto L
	}
	av = au
M:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
j:
	J = 0
	K = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if J < K {
		j = J
		goto f
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	L = aw - bG
	if 0 <= K {
		s = L
		goto o
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ax = base.I64_div_s(K*-100, bH)
	if ax == 0 {
		s = L
		goto o
	}
	bI = base.I64_div_s(ax*aw, int64(100))
	s = bI + L
o:
	ay = Fn22135(m, d, o)
	a = m.M
	if s <= ay {
		j = J
		goto f
	}
	bJ = base.I64_div_u_s(s-ay+999, int64(1000))
	j = bJ
f:
	if i|j != 0 {
		goto N
	}
	O = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if a1&1 != 0 {
		f = O
		goto k
	}
	bL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if bL == 0 {
		f = O
		goto k
	}
	bM = Fn22135(m, d, l0+1168)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bN = *(*int64)(unsafe.Add(a, uint32(c)+48))
	aA = bM + bN
	if az <= aA {
		f = O
		goto k
	}
	bO = base.I64_div_u_s(az-aA+999, int64(1000))
	f = bO
k:
	P = 0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if a2&1 != 0 {
		g = P
		goto l
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bP == 0 {
		g = P
		goto l
	}
	bQ = Fn22135(m, d, l0+1272)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aC = bQ + bR
	if aB <= aC {
		g = P
		goto l
	}
	bS = base.I64_div_u_s(aB-aC+999, int64(1000))
	g = bS
l:
	if f|g == 0 {
		goto c
	}
	if g < f {
		goto O
	}
	aD = g
P:
	if f < g {
		goto Q
	}
	Q = g
R:
	if Q == 0 {
		goto S
	}
	R = Q
T:
	Fn21655(m, l0, 7, R, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if a4&8 == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ab != 0 {
		goto U
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[112]))
	if a7 <= 0 {
		goto c
	}
V:
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = R
	Fn21455(m, l0, 8528827, l+-16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
c:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a9 == 11 {
		e = 0
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ba&8 == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ac != 0 {
		goto W
	}
	bd = *(*int32)(unsafe.Add(a, _consts[112]))
	if bd <= 0 {
		goto g
	}
X:
	ad = 0
	Fn21455(m, l0, 8780089, ad)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bf == 11 {
		e = ad
		goto b
	}
g:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bg&8 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ae != 0 {
		goto Y
	}
	bj = *(*int32)(unsafe.Add(a, _consts[112]))
	if bj <= 0 {
		goto d
	}
Z:
	bk = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bk
	Fn21455(m, l0, 9005389, l+-32)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 11
	e = 0
b:
	m.G0 = h - -64
	return e
p:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	S = aE
	goto q
r:
	T = l0 + 1112
	bn = *(*int64)(unsafe.Add(a, uint32(T)+16))
	if bn <= 0 {
		goto aa
	}
	U = 1
ab:
	if U&1 == 0 {
		goto c
	}
	goto s
aa:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(T)+72)))
	U = aF
	goto ab
t:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aH == aI {
		goto i
	}
	goto u
v:
	x = ah
	goto w
x:
	p = y>>63 ^ int64(-9223372036854775807-1)
	goto y
z:
	ak = p
	goto A
B:
	al = p
	goto C
D:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK == aL {
		goto j
	}
	goto E
F:
	G = ar
	goto G
H:
	r = H>>63 ^ int64(-9223372036854775807-1)
	goto I
J:
	au = r
	goto K
L:
	av = r
	goto M
N:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aM != 12 {
		goto ac
	}
ad:
	if j < i {
		goto ae
	}
	N = j
af:
	Fn21655(m, l0, 7, N, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if W == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == -1 {
		goto m
	}
	X = W + 48
	Y = int32(uint32(t) >> 6)
	aU = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if uint32(Y) < uint32(aU) {
		goto ag
	}
m:
	k = 81
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aW&8 == 0 {
		e = k
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aa != 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[112]))
	if aZ <= 0 {
		e = k
		goto b
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(h))) = N
	Fn21455(m, l0, 8528864, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	e = k
	goto b
ac:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aN&8 == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if V != 0 {
		goto aj
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[112]))
	if aQ <= 0 {
		goto h
	}
ak:
	aR = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aR
	Fn21455(m, l0, 9005389, l+-48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 12
	goto ad
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aO <= 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, _consts[112]))
	if 0 < aP {
		goto ak
	}
	goto h
a:
	return 0
ae:
	N = i
	goto af
ag:
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = aV + Y<<3
	bK = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = bK & base.I64_rotl(int64(-2), base.I64_extend_i32_u(t))
	goto m
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aX <= 0 {
		e = k
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, _consts[112]))
	if 0 < aY {
		goto ai
	}
	e = k
	goto b
O:
	aD = f
	goto P
Q:
	Q = f
	goto R
S:
	R = aD
	goto T
U:
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if a5 <= 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[112]))
	if 0 < a6 {
		goto V
	}
	goto c
W:
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if bb <= 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, _consts[112]))
	if 0 < bc {
		goto X
	}
	goto g
Y:
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bh <= 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, _consts[112]))
	if 0 < bi {
		goto Z
	}
	goto d
	goto d
}
func Fn22041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, b, r, f, P, x, j, l, h, Q, n, R, c, S, y, z int32
	var o, T, U, V, A, B, C, W, X, D, p, Y, Z, aa, E, F int32
	var G, ab, ac, H, ad, ae, af, s, d, I, ag, t, J, ah, ai, aj int32
	var ak, al, am, an, ao, u, ap, aq, ar, as, K, L, v, at, w, au int32
	var av, g, q, aw, ax, N, k, ay, az, aA, e, aB, aC, i int32
	_, _, _ = ai, ak, am
	O = m.G0
	b = O - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(r)+32))
	Fn14946(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+120)) = 0
	x = 2147483647
	if uint32(x) <= uint32(l3) {
		goto l
	}
	j = l3
m:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l == 0 {
		goto n
	}
	if l == j {
		goto o
	}
	if j < l {
		i = 43
		goto d
	}
	h = l
g:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = Fn13495(m, Q, l2, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 < n {
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if c != 0 {
		goto q
	}
	d = base.B2i32(n <= 0)
b:
	switch d {
	case 0:
		e = 9108404
		goto c
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8:
		goto y
	case 9:
		goto z
	case 10:
		goto A
	case 11:
		goto B
	default:
	}
	e = 8640600
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aB = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	Fn21447(m, l1, 8955719, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
h:
	i = 55
d:
	m.G0 = b + 336
	return i
a:
	return 0
l:
	j = x
	goto m
n:
	h = j
	goto g
o:
	h = j
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	i = 0
	goto d
B:
	e = 9130692
	goto c
A:
	e = 9129979
	goto c
z:
	e = 9126308
	goto c
y:
	e = 9021962
	goto c
x:
	e = 9028727
	goto c
w:
	e = 9068301
	goto c
u:
	e = 9063375
	goto c
r:
	u = Fn14949(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(aq)
	ar = Fn15802(m, 6)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 9078291
	K = 256
	L = b + 80
	v = Fn21616(m, L, K, 8561871, b - -64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if uint32(v) <= 253 {
		goto C
	}
	g = L
	q = K
D:
	Fn14955(m, u, g, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ax == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	Fn21447(m, l1, 8571596, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto h
v:
	I = 81
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ag == I {
		goto G
	}
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	J = Fn14949(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if J != 0 {
		goto H
	}
	if t != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9081977
	am = Fn21616(m, b+80, 256, 8580213, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 80
	Fn21447(m, l1, 8955719, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	i = 81
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+120)) = 1
	i = 81
	goto d
q:
	if 0 < n {
		s = 0
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S != 0 {
		goto J
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+124))
	switch y - 1 {
	case 0:
		s = y
		goto e
	case 1:
		goto f
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if z == 3 {
		goto K
	}
	D = z
L:
	if D == 2 {
		goto M
	}
N:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+52))
	H = ac - 4
	if uint32(H) < 5 {
		goto O
	}
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if ad&2 == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if ae != 0 {
		goto f
	}
	d = 6
	goto b
e:
	d = s
	goto b
J:
	d = 1
	goto b
O:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[115]))))
	s = af
	goto e
f:
	d = 5
	goto b
K:
	o = *(*int32)(unsafe.Add(a, uint32(c)+40))
	T = Fn14235(m, o, 1)
	a = m.M
	if T != 0 {
		goto P
	}
	U = Fn14235(m, o, 2)
	a = m.M
	if U != 0 {
		goto Q
	}
	V = Fn14235(m, o, 4)
	a = m.M
	if V != 0 {
		goto R
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+52))
	D = X
	goto L
P:
	d = 2
	goto b
Q:
	d = 3
	goto b
R:
	A = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if A == 3 {
		goto S
	}
	B = 5
T:
	if A == 2 {
		goto U
	}
	C = B
V:
	d = C
	goto b
S:
	B = 8
	goto T
U:
	C = 7
	goto V
M:
	p = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Y = Fn14235(m, p, 2)
	a = m.M
	if Y != 0 {
		goto W
	}
	Z = Fn14235(m, p, 1)
	a = m.M
	if Z != 0 {
		goto X
	}
	aa = Fn14235(m, p, 4)
	a = m.M
	if aa != 0 {
		goto Y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != 0 {
		goto j
	}
	goto N
W:
	d = 3
	goto b
X:
	d = 2
	goto b
Y:
	E = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if E == 3 {
		goto Z
	}
	F = 5
aa:
	if E == 2 {
		goto ab
	}
	G = F
ac:
	d = G
	goto b
Z:
	F = 8
	goto aa
ab:
	G = 7
	goto ac
G:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	i = I
	goto d
H:
	ai = Fn22016(m, J, b+80, 256)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto i
I:
	ak = Fn22116(m, t, b+80, 256)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto i
C:
	w = b + 80 + v
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(au)
	av = 8250
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(av)
	g = w + 2
	q = 254 - v
	goto D
E:
	if u != 0 {
		goto ad
	}
	N = 8589463
ae:
	if u != 0 {
		goto af
	}
	k = 8
ag:
	if uint32(k) < uint32(q) {
		goto ah
	}
	if q != 0 {
		goto ai
	}
k:
	goto F
ad:
	N = 8589576
	goto ae
af:
	k = 13
	goto ag
ah:
	if k != 0 {
		goto aj
	}
ak:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(g+k))) = uint8(ay)
	goto k
aj:
	base.MemoryCopy(m, g, N, k)
	goto ak
ai:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(az)
	goto k
}
func Fn22220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, N, b, v, O, P, w, x, Q, R, S, g, T, s, U, V int32
	var k, W, c, X, y, z, Y, A, Z, aa, B, ab, ac, C, l, ad int32
	var D, i, ae, E, F, n, af, o, p, ag, G, t, q, r, ah, H int32
	var u, j, I, ai, aj, ak, J, h, K, al, am, L, an, ao, ap, d int32
	var aq, ar, as, at, e int32
	_, _, _ = O, Q, ar
	f = 0
	N = m.G0
	b = N - 32
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	switch v {
	case 0:
		goto d
	case 1:
		goto l
	default:
	}
	w = 1
	x = v - w
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = x
	if x != w {
		goto d
	}
	Q = Fn22194(m, l0, l2, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn22175(m, l0, 8842927)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = f
c:
	m.G0 = b + 32
	return e
d:
	g = l2 + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(T) < uint32(g) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if s != 0 {
		goto m
	}
n:
	k = Fn22183(m, l0, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	if g != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = k
	c = k
q:
	Fn22187(m, l0, c, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l2 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	z = 768
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if Y&32 != 0 {
		goto r
	}
	A = base.B2i32(y&2048 == 0)
s:
	if A == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	aa = Fn13275(m, Z, c, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = aa
f:
	B = 0
	ab = Fn22194(m, l0, B, B)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		e = f
		goto c
	}
	C = 8876631
	if l2 == 0 {
		d = C
		goto b
	}
	l = 0
t:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+c))))
	if ad == 0 {
		i = l
		goto u
	}
	D = l + 1
	if l2 != D {
		l = D
		goto t
	}
	i = l2
u:
	if uint32(i-80) < 4294967217 {
		d = C
		goto b
	}
	if uint32(l2) < uint32(i+5) {
		goto v
	}
	E = 8636123
	F = i + c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	switch n {
	case 0:
		goto g
	case 1:
		goto w
	default:
		d = E
	}
b:
	Fn22175(m, l0, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = f
	goto c
l:
	O = Fn22194(m, l0, l2, 0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		e = f
		goto c
	}
a:
	return 0
e:
	ar = Fn22194(m, l0, l2, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn22175(m, l0, 8397341)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = f
	goto c
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(g) <= uint32(U) {
		c = s
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	Fn22180(m, l0, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
o:
	base.MemoryFill(m, k, int32(0), g)
	goto p
r:
	A = base.B2i32(y&z != z)
	goto s
x:
	e = 3
	goto c
v:
	Fn22175(m, l0, 8908894)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = f
	goto c
g:
	o = i + 3
	if uint32(l2) <= uint32(o) {
		t = o
		goto h
	}
	p = o
y:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p+c))))
	if ag == 0 {
		t = p
		goto h
	}
	G = p + 1
	if l2 != G {
		p = G
		goto y
	}
	t = l2
h:
	q = t + 1
	if uint32(l2) <= uint32(q) {
		u = q
		goto i
	}
	r = q
z:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r+c))))
	if ah == 0 {
		u = r
		goto i
	}
	H = r + 1
	if l2 != H {
		r = H
		goto z
	}
	u = l2
i:
	j = u + 1
	if n != 0 {
		goto j
	}
	if uint32(l2) < uint32(j) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2 - j
	h = c
k:
	K = j + h
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(K+al))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if n != 0 {
		goto A
	}
	L = 1
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	ao = Fn22238(m, l0, l1, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto x
	}
	d = 8397341
	goto b
w:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	if af != 0 {
		d = E
		goto b
	}
	goto g
j:
	I = 8908894
	if n == 0 {
		d = I
		goto b
	}
	if uint32(l2) <= uint32(j) {
		d = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	ai = Fn22221(m, l0, l2, j, b+28)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 1 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if J != 0 {
		d = J
		goto b
	}
	h = c
	goto k
C:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	h = ak
	goto k
A:
	L = 2
	goto B
}
func Fn22405(m *base.Module, l0 int32) {
	a := m.M
	var X, n, l, c, o, p, q, r, s, t, Y, u, Z, aa, ab, ac int32
	var v, ad, ae, h, w, af, ag, ah, x, ai, y, aj, f, d, b, g int32
	var i, e, ak, z, A, al, B, C, am, D, an, ao, E, F, G, H int32
	var I, J, K, L, j, k, N, O, P, Q, R, S, ap, T, U, aq int32
	var V, W int32
	X = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	n = *(*int32)(unsafe.Add(a, uint32(X)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if l == 1 {
		goto c
	}
	if uint32(l-5) <= 4294967291 {
		goto d
	}
e:
	v = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if n != 0 {
		goto f
	}
	h = 3
g:
	w = ae << (uint(h) % 32)
	af = base.I32_div_s(int32(int64(ad)+int64(w))-1, w)
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	x = ah << (uint(h) % 32)
	ai = base.I32_div_s(int32(int64(ag)+int64(x))-1, x)
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if aj <= y {
		goto a
	}
	f = l0 + 276
	d = v
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0+248+d<<2)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g << (uint(h) % 32)
	e = g * i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = base.I32_rem_u_s(ak, g)
	if z != 0 {
		goto i
	}
	A = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	B = base.I32_rem_u_s(al, i)
	if B != 0 {
		goto k
	}
	C = i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	am = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if 11 <= am+e {
		goto m
	}
n:
	if e <= 0 {
		goto b
	}
	E = e & 3
	if E != 0 {
		goto o
	}
	J = e
p:
	if uint32(e) < 4 {
		goto b
	}
	K = J + 4
q:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = L + j
	k = 2
	*(*int32)(unsafe.Add(a, uint32(f+L<<(uint(k)%32)))) = d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = N + j
	*(*int32)(unsafe.Add(a, uint32(f+N<<(uint(k)%32)))) = d
	O = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = O + j
	*(*int32)(unsafe.Add(a, uint32(f+O<<(uint(k)%32)))) = d
	P = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = P + j
	*(*int32)(unsafe.Add(a, uint32(f+P<<(uint(k)%32)))) = d
	Q = 4
	R = K - Q
	if Q < R {
		K = R
		goto q
	}
b:
	S = d + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if S < ap {
		d = S
		goto h
	}
a:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if 0 < T {
		goto r
	}
s:
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o
	if n != 0 {
		goto t
	}
	p = 8
u:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 4294967297
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = base.I32_rem_u_s(q, r)
	if s != 0 {
		goto v
	}
	t = r
w:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = 1
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = 0
	goto a
t:
	p = o
	goto u
v:
	t = s
	goto w
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = 26
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = 4
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.T0[ab].(func(*base.Module, int32))(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto e
	}
x:
	return
f:
	h = v
	goto g
i:
	A = z
	goto j
k:
	C = B
	goto l
m:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 13
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	m.T0[an].(func(*base.Module, int32))(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto x
	}
	goto n
o:
	F = E
y:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = G + H
	*(*int32)(unsafe.Add(a, uint32(f+G<<2))) = d
	I = F - H
	if I != 0 {
		F = I
		goto y
	}
	J = e & -4
	goto p
r:
	U = 65535
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	V = aq * T
	if U <= V {
		goto z
	}
	W = V
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = W
	goto s
z:
	W = U
	goto A
}
func Fn22473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, d, e, f, g, h, al, am, an, ao, r, s, t, u, v, w int32
	var x, y, i, z, ap, A, L, aq, ar, N, as, at, O, au, av, aw int32
	var ax, ay, j, B, C, D, E, k, P, l, n, o, F, Q, G, az int32
	var c, R, aA, aB, S, aC, H, aD, p, T, aE, aF, U, V, aG, aH int32
	var q, I, aI, W, aJ, aK, aL, aM, X, aN, aO, aP, aQ, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, aR, ah, ai, aS, aT, aj, aU, J, aV, ak int32
	var aW, aX, aY, aZ, a0, K int32
	if 0 < l4 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		d = *(*int32)(unsafe.Add(a, uint32(l0)+456))
		e = *(*int32)(unsafe.Add(a, uint32(d)+32))
		f = *(*int32)(unsafe.Add(a, uint32(d)+28))
		g = *(*int32)(unsafe.Add(a, uint32(d)+24))
		h = *(*int32)(unsafe.Add(a, uint32(d)+20))
		al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		an = *(*int32)(unsafe.Add(a, uint32(l1)))
		ao = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		r = l2
		s = l3
		t = l4
		u = ao
		for {
			v = r << 2
			w = *(*int32)(unsafe.Add(a, uint32(al+v)))
			x = *(*int32)(unsafe.Add(a, uint32(v+am)))
			y = *(*int32)(unsafe.Add(a, uint32(v+an)))
			i = *(*int32)(unsafe.Add(a, uint32(s)))
			if i&3 != 0 {
				z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
				ap = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
				A = 2
				L = ap << (uint(A) % 32)
				aq = *(*int32)(unsafe.Add(a, uint32(f+L)))
				ar = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
				N = ar << (uint(A) % 32)
				as = *(*int32)(unsafe.Add(a, uint32(e+N)))
				at = int32(*(*uint8)(unsafe.Add(a, uint32(z+(b+(aq+as)>>16)))))
				O = 3
				au = *(*int32)(unsafe.Add(a, uint32(h+L)))
				av = int32(*(*uint8)(unsafe.Add(a, uint32(b+au+z))))
				aw = *(*int32)(unsafe.Add(a, uint32(N+g)))
				ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+aw+z))))
				ay = at<<(uint(O)%32)&2016 | av<<8&63488 | int32(uint32(ax)>>(uint(O)%32))
				*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ay)
				j = 1
				B = w + j
				C = x + j
				D = y + j
				E = i + A
				k = u - j
			} else {
				B = w
				C = x
				D = y
				E = i
				k = u
			}
			P = int32(uint32(k) >> 1)
			if P != 0 {
				l = B
				n = C
				o = D
				F = E
				Q = P
				for {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
					az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
					c = 2
					R = az << (uint(c) % 32)
					aA = *(*int32)(unsafe.Add(a, uint32(f+R)))
					aB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
					S = aB << (uint(c) % 32)
					aC = *(*int32)(unsafe.Add(a, uint32(e+S)))
					H = 16
					aD = int32(*(*uint8)(unsafe.Add(a, uint32(G+(b+(aA+aC)>>(uint(H)%32))))))
					p = 3
					T = 2016
					aE = *(*int32)(unsafe.Add(a, uint32(R+h)))
					aF = int32(*(*uint8)(unsafe.Add(a, uint32(b+aE+G))))
					U = 8
					V = 63488
					aG = *(*int32)(unsafe.Add(a, uint32(g+S)))
					aH = int32(*(*uint8)(unsafe.Add(a, uint32(b+aG+G))))
					q = 1
					I = int32(*(*uint8)(unsafe.Add(a, uint32(o+q))))
					aI = int32(*(*uint8)(unsafe.Add(a, uint32(l+q))))
					W = aI << (uint(c) % 32)
					aJ = *(*int32)(unsafe.Add(a, uint32(h+W)))
					aK = int32(*(*uint8)(unsafe.Add(a, uint32(I+(b+aJ)))))
					aL = *(*int32)(unsafe.Add(a, uint32(W+f)))
					aM = int32(*(*uint8)(unsafe.Add(a, uint32(n+q))))
					X = aM << (uint(c) % 32)
					aN = *(*int32)(unsafe.Add(a, uint32(e+X)))
					aO = int32(*(*uint8)(unsafe.Add(a, uint32(b+(aL+aN)>>(uint(H)%32)+I))))
					aP = *(*int32)(unsafe.Add(a, uint32(X+g)))
					aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+aP+I))))
					*(*int32)(unsafe.Add(a, uint32(F))) = aD<<(uint(p)%32)&T | aF<<(uint(U)%32)&V | int32(uint32(aH)>>(uint(p)%32)) | (aK<<(uint(U)%32)&V|aO<<(uint(p)%32)&T|int32(uint32(aQ)>>(uint(p)%32)))<<(uint(H)%32)
					Y = l + c
					Z = n + c
					aa = o + c
					ab = F + 4
					ac = Q - q
					if ac != 0 {
						l = Y
						n = Z
						o = aa
						F = ab
						Q = ac
						continue
					}
					break
					break
				}
				ad = Y
				ae = Z
				af = aa
				ag = ab
			} else {
				ad = B
				ae = C
				af = D
				ag = E
			}
			if k&1 != 0 {
				aR = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
				ah = 2
				ai = aR << (uint(ah) % 32)
				aS = *(*int32)(unsafe.Add(a, uint32(f+ai)))
				aT = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
				aj = aT << (uint(ah) % 32)
				aU = *(*int32)(unsafe.Add(a, uint32(e+aj)))
				J = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
				aV = int32(*(*uint8)(unsafe.Add(a, uint32(b+(aS+aU)>>16+J))))
				ak = 3
				aW = *(*int32)(unsafe.Add(a, uint32(ai+h)))
				aX = int32(*(*uint8)(unsafe.Add(a, uint32(b+aW+J))))
				aY = *(*int32)(unsafe.Add(a, uint32(aj+g)))
				aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+aY+J))))
				a0 = aV<<(uint(ak)%32)&2016 | aX<<8&63488 | int32(uint32(aZ)>>(uint(ak)%32))
				*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(a0)
			} else {
			}
			K = 1
			if uint32(K) < uint32(t) {
				r = r + K
				s = s + 4
				t = t - K
				u = k
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, aa, i, ab, ac, ad, j, ae, af, ag, w, ah, ai, aj, b, ak int32
	var al, am, x, y, c, l, z, n, an, ao, ap, aq, A, ar, B, f int32
	var o, d, C, p, q, r, s, D, t, E, u, F, G, H, I, k int32
	var J, K, L, N, as, O, v, at, au, av, P, aw, ax, ay, az, Q int32
	var aA, R, S, T, aB, U, aC, aD, aE, aF, V, aG, aH, aI, W, aJ int32
	var aK, e, X, aL, aM, aN, Y, aO, Z, g int32
	h = 0
	aa = m.G0
	i = aa - 16
	m.G0 = i
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < ab {
		g = h
		goto c
	}
	if 24 <= uint32(l1) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	j = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+56))
	w = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if j == w {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	b = m.T0[aj].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	am = al | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(am)
	x = b + 100
	y = b + l1<<2 + 4
	l = j
	n = j
	c = l
	z = n
g:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if an&8 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if A == 127 {
		goto j
	}
	v = A
k:
	at = v + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(x+l1))) = uint8(v)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	av = au & 244
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(av)
	P = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if P < aw {
		e = P
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+124))
	m.T0[ay].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Q = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q < aA {
		e = Q
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if R&20 == 4 {
		goto l
	}
	S = -12
m:
	T = S & R
	aB = T | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(aB)
	U = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U < aC {
		e = U
		goto b
	}
	if T&2 == 0 {
		goto n
	}
o:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	e = aK
b:
	if e == c {
		goto p
	}
	X = z
q:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.T0[aM].(func(*base.Module, int32))(m, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Y = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aO <= Y {
		goto r
	}
	Z = Y
s:
	g = Z
c:
	m.G0 = i + 16
	return g
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	g = h
	goto c
a:
	return 0
e:
	g = j
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	g = h
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+128))
	m.T0[ap].(func(*base.Module, int32, int32))(m, b, i+12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto i
j:
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(ar)
	B = 0
t:
	f = int32(*(*int8)(unsafe.Add(a, uint32(b)+124)))
	o = 127
	d = 0
	C = -1
u:
	p = b + d
	q = int32(*(*int8)(unsafe.Add(a, uint32(p+102))))
	r = int32(*(*int8)(unsafe.Add(a, uint32(p+101))))
	s = int32(*(*int8)(unsafe.Add(a, uint32(p+100))))
	D = base.B2i32(f < s) & base.B2i32(s < o)
	if D != 0 {
		goto v
	}
	t = o
w:
	E = base.B2i32(f < r) & base.B2i32(r < t)
	if E != 0 {
		goto x
	}
	u = t
y:
	F = base.B2i32(f < q) & base.B2i32(q < u)
	if F != 0 {
		goto z
	}
	G = u
A:
	if D != 0 {
		goto B
	}
	H = C
C:
	if E != 0 {
		goto D
	}
	I = H
E:
	if F != 0 {
		goto F
	}
	k = I
G:
	J = d + 3
	if J != 24 {
		o = G
		d = J
		C = k
		goto u
	}
	if k < 0 {
		O = f
		goto H
	}
	K = 1
	L = f + K
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(k+x))) = uint8(L)
	N = B + K
	if N != 24 {
		B = N
		goto t
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	O = as
H:
	v = O + 1
	goto k
v:
	t = s
	goto w
x:
	u = r
	goto y
z:
	G = q
	goto A
B:
	H = d
	goto C
D:
	I = d + 1
	goto E
F:
	k = d + 2
	goto G
l:
	S = -10
	goto m
n:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+128))
	m.T0[aE].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	V = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V < aG {
		e = V
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	aI = aH | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(aI)
	W = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if W < aJ {
		e = W
		goto b
	}
	goto o
p:
	if w < c {
		l = c - 1
		n = c
		c = l
		z = n
		goto g
	}
	X = c
	goto q
r:
	Z = X
	goto s
}
func Fn23512(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, p, b, z, q, A, h, B, ai, C, r, s, c, D, i int32
	var E, aj, F, ak, j, al, am, G, H, I, an, J, K, f, t, u int32
	var k, L, N, g, l, O, P, Q, R, ao, ap, S, T, aq, ar, U int32
	var v, V, W, w, X, Y, Z, aa, ab, ac, as, at, ad, ae, x, n int32
	var au, af, y, o, av, ag, ah, aw int32
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if e < d {
		goto e
	}
	J = e
	K = d
f:
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if f <= 0 {
		goto a
	}
	t = base.I32_extend16_s(K)
	u = base.I32_extend16_s(J)
	k = 0
	if f != 1 {
		goto g
	}
	X = k
	Y = k
h:
	Z = 2
	aa = Y << (uint(Z) % 32)
	ab = 4
	ac = aa + (l0 + (u-t)<<(uint(Z)%32) + ab)
	as = *(*int32)(unsafe.Add(a, uint32(ac)))
	at = *(*int32)(unsafe.Add(a, uint32(l1+ab+aa)))
	ad = as - (X + at)
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad & 268435455
	ae = ad
i:
	if 0 <= ae {
		goto a
	}
	x = 2
	n = u<<(uint(x)%32) + f<<(uint(x)%32) - t<<(uint(x)%32) + l0 + 4
j:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	af = au - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = af & 268435455
	if af < 0 {
		n = n + 4
		goto j
	}
a:
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if 0 < y {
		goto k
	}
	if y != 0 {
		goto b
	}
c:
	aw = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aw)
b:
	return
l:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = d - e
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	z = p + b
	if 128 < z {
		goto l
	}
	if b <= 0 {
		goto d
	}
	if b&3 == 0 {
		goto m
	}
	q = 2
	A = b & 3
	h = l0 + b<<(uint(q)%32)
	B = A
n:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h+(d<<(uint(q)%32)-e<<(uint(q)%32))))) = ai
	C = B - 1
	if C != 0 {
		h = h - 4
		B = C
		goto n
	}
	r = b - A
o:
	if uint32(b) < 4 {
		goto d
	}
	s = 2
	c = r<<(uint(s)%32) + l0 - 12
	D = r + 4
p:
	i = c + (d<<(uint(s)%32) - e<<(uint(s)%32))
	E = 12
	aj = *(*int32)(unsafe.Add(a, uint32(c+E)))
	*(*int32)(unsafe.Add(a, uint32(i+E))) = aj
	F = 8
	ak = *(*int32)(unsafe.Add(a, uint32(c+F)))
	*(*int32)(unsafe.Add(a, uint32(i+F))) = ak
	j = 4
	al = *(*int32)(unsafe.Add(a, uint32(c+j)))
	*(*int32)(unsafe.Add(a, uint32(i+j))) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	G = D - j
	if j < G {
		c = c - 16
		D = G
		goto p
	}
d:
	H = p << 2
	if H != 0 {
		goto q
	}
r:
	I = d - p
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(I)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(z)
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	J = an
	K = I
	goto f
m:
	r = b
	goto o
q:
	base.MemoryFill(m, l0+4, int32(0), H)
	goto r
g:
	L = 2
	N = 8
	g = u<<(uint(L)%32) - t<<(uint(L)%32) + l0 + N
	l = l1 + N
	O = k
	P = k
s:
	Q = 4
	R = g - Q
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	ap = *(*int32)(unsafe.Add(a, uint32(l-Q)))
	S = ao - (O + ap)
	T = 268435455
	*(*int32)(unsafe.Add(a, uint32(R))) = S & T
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	U = 31
	v = aq - (ar + int32(uint32(S)>>(uint(U)%32)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v & T
	V = int32(uint32(v) >> (uint(U) % 32))
	W = 8
	w = P + 2
	if f&32766 != w {
		g = g + W
		l = l + W
		O = V
		P = w
		goto s
	}
	if f&1 == 0 {
		ae = v
		goto i
	}
	X = V
	Y = w
	goto h
k:
	o = y
t:
	av = *(*int32)(unsafe.Add(a, uint32(l0+o&65535<<2)))
	if av != 0 {
		goto b
	}
	ag = 1
	ah = o - ag
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ah)
	if ag < base.I32_extend16_s(o) {
		o = ah
		goto t
	}
	goto c
	goto c
}
func Fn23628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, an, b, B, ao, ap, aq, ar, C, n, as, at, D, au, av, aw int32
	var ax, E, F, k, G, ay, g, H, o, az, aA, aB, aC, I, J, aD int32
	var aE, p, K, h, L, aF, d, q, r, aG, i, aH, N, O, aI, P int32
	var Q, aJ, aK, s, R, S, t, aL, l, T, c, aM, aN, u, U, aO int32
	var V, aP, v, w, W, x, X, Y, aQ, aR, aS, aT, aU, y, Z, aa int32
	var aV, ab, ac, aW, aX, aY, aZ, ad, a0, ae, a1, a2, af, ag, a3, e int32
	var a4 int32
	var ah, ai, aj, ak, al, am, z, A, a5, j, a6, a7, a8, a9, ba int64
	_, _ = aJ, aY
	f = 0
	an = m.G0
	b = an - 80
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	m.T0[ap].(func(*base.Module, int32, int32, int32, int32))(m, B, l1, l2, l3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ar <= 0 {
		goto g
	}
h:
	m.G0 = b + 80
	return
a:
	return
g:
	C = l2 + 96
	n = l0 + 124
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if as == 0 {
		goto i
	}
	D = Fn23832(m, C, l1, l0+124, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if av == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = aw + ax - 1
k:
	F = D
	k = E - D
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = m.G0
	g = ay + -64
	m.G0 = g
	if k < 0 {
		c = f
		goto d
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(n)+697)))
	if k < H {
		goto m
	}
	o = H
n:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto e
	}
	ah = 0
	I = 17
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	p = aD + aE
	K = J + p - 1
	if I <= K {
		goto o
	}
	h = K
p:
	if 0 <= h {
		goto q
	}
	z = ah
r:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aH&1 != 0 {
		goto s
	}
	A = z
t:
	if 1 < uint64(A) {
		goto e
	}
	if base.I32_wrap_i64(A) == 1 {
		goto u
	}
	N = 28
v:
	O = *(*int32)(unsafe.Add(a, uint32(N+n+o<<5)))
	if O != 0 {
		c = O
		goto d
	}
e:
	if G != 0 {
		goto w
	}
	s = 5
x:
	R = 5
	S = n + o<<(uint(R)%32)
	t = *(*int32)(unsafe.Add(a, uint32(S+4+s<<2)))
	if s == R {
		l = t
		goto f
	}
	if t != 0 {
		l = t
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(S+24)))
	l = aL
f:
	if l != 23909614 {
		goto y
	}
	T = 0
z:
	c = T
d:
	m.G0 = g - -64
	if c == 0 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1236)))
	if aM != 0 {
		goto A
	}
	aT = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24307284
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aU != 0 {
		goto B
	}
	ab = f
C:
	ac = l0 + 824
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	Fn26687(m, b+8, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn23800(m, b+8, ac, l3)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn26647(m, b+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+1232))
	a0 = 44
	*(*uint8)(unsafe.Add(a, uint32(ad)+20)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ac
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+1232))
	a1 = Fn23561(m, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+256)) = 8
	*(*int32)(unsafe.Add(a, uint32(ae)+252)) = a1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+1232))
	if af != 0 {
		goto D
	}
	ag = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = ag
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = a3 + (0 - F)
	e = b + 8
	j = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(e))) = j
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(a4)
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+37))
	*(*int64)(unsafe.Add(a, uint32(l2)+125)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+96)) = ba
	goto h
i:
	Fn23833(m, C, l1, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = f
	k = 0
	goto l
j:
	E = 0
	goto k
m:
	o = k
	goto n
o:
	h = I
	goto p
q:
	L = 2
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	d = h - p
	aj = ah
	q = h<<(uint(L)%32) - p<<(uint(L)%32)
	ak = base.I64_extend_i32_u(h) + 1
F:
	if aF&1 != 0 {
		goto G
	}
	if 15 < uint32(d) {
		i = 0
		goto c
	}
	i = base.I32_wrap_i64(int64(uint64(ai)>>(uint(base.I64_extend_i32_u(q))%64))) & 15
c:
	al = base.I64_extend8_s(base.I64_extend_i32_u(i)) + aj*10
	am = ak - 1
	if 0 < am {
		d = d - 1
		aj = al
		q = q - 4
		ak = am
		goto F
	}
	z = al
	goto r
G:
	r = 0
	if d < r {
		i = r
		goto c
	}
	if J <= d {
		i = r
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(ai)))))
	i = aG
	goto c
s:
	A = 0 - z
	goto t
u:
	N = 32
	goto v
w:
	Fn24254(m, g, G, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	P = Fn24664(m, g)
	a = m.M
	if P < 0 {
		goto H
	}
	Q = P
I:
	aJ = Fn26647(m, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	s = Q
	goto x
H:
	Q = 5
	goto I
y:
	T = l
	goto z
A:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aN <= 0 {
		goto b
	}
	u = 0
	U = f
J:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = aO + u
	aP = *(*int32)(unsafe.Add(a, uint32(V+4)))
	v = c
	w = aP
K:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if x == 0 {
		goto L
	}
	X = 2
	if W == x {
		v = v + X
		w = w + X
		goto K
	}
L:
	if x-W != 0 {
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn23776(m, aR, l2, l1, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
M:
	Y = U + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if Y < aQ {
		u = u + 8
		U = Y
		goto J
	}
	goto b
B:
	y = c + 2
	Z = f
N:
	aa = Z + 1
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if aV != 0 {
		y = y + 2
		Z = aa
		goto N
	}
	ab = aa
	goto C
D:
	ag = af + 4
	goto E
}
func Fn24043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, P, b, Q, r, s, n, R, t, u, v, S, T, U, w, V int32
	var W, x, y, z, A, e, X, c, Y, Z, B, aa, ab, ac, f, d int32
	var C, D, g, ad, E, F, G, H, h, i, I, j, ae, J, k, af int32
	var K, o, L, ag, ah, ai, aj, ak, al, N, am, an, ao, ap, aq, ar int32
	var as, at, au, p, av, aw, l int32
	var O, ax, ay, az, aA, aB int64
	q = 0
	P = m.G0
	b = P - 112
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < Q {
		l = q
		goto b
	}
	r = b + 16
	s = 96
	base.MemoryFill(m, r, int32(0), s)
	n = Fn25546(m, l0, 8520986, r, s, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = 0
	if base.B2i32(t <= u)&base.B2i32(t != -124) == u {
		goto l
	}
	if n <= 0 {
		goto e
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b+16+n))) = uint8(S)
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if O == 32770348699510116 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(b)+19))
	if T^1769234798|(U^6649449) == 0 {
		goto c
	}
	if O == 28538298379954534 {
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	if ax^8028075806769115764|(ay^7102830) != 0 {
		goto f
	}
c:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch V {
	case 0:
		z = 9355702
		goto g
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 112
	return l
a:
	return 0
d:
	l = 0
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -128
	p = Fn25405(m, 84)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if p != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto d
f:
	at = Fn24044(m, b+16, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = at
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32770348699510116
	goto c
l:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	goto e
h:
	e = Fn26784(m, w, A, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = Fn26792(m, e, 23919493, 0, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z == 7 {
		goto i
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	aa = Fn26785(m, c, b+16, b+12, b+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac == 7 {
		goto i
	}
	f = aa
q:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = d - 1
	if uint32(C) <= 94 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+19))
	if ai^1769234798|(aj^6649449) != 0 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 32770348699510116
u:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	am = Fn26785(m, c, b+16, b+12, b+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao != 7 {
		f = am
		goto q
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	if c != 0 {
		goto v
	}
w:
	if e == 0 {
		goto d
	}
	Fn26767(m, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
g:
	A = z
	goto h
m:
	z = l0 + 19
	goto g
n:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if x != 0 {
		goto x
	}
	y = 9355702
y:
	A = y
	goto h
x:
	y = x
	goto y
j:
	if c != 0 {
		goto z
	}
A:
	if e != 0 {
		goto B
	}
C:
	if 95 <= uint32(C) {
		goto o
	}
	goto f
r:
	D = b + 16
	if d <= 0 {
		goto k
	}
	if d&1 != 0 {
		goto D
	}
	F = f
	G = D
	H = d
E:
	if d == 1 {
		goto k
	}
	h = F
	i = G
	I = H + 2
F:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(j) <= 127 {
		goto G
	}
H:
	J = 0
I:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(J)
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if uint32(k) <= 127 {
		goto J
	}
K:
	K = 0
L:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(K)
	o = 2
	L = I - o
	if o < L {
		h = h + 4
		i = i + o
		I = L
		goto F
	}
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+(b+16)))) = uint8(ah)
	goto j
D:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(g) <= 127 {
		goto M
	}
N:
	E = 0
O:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(E)
	F = f + 2
	G = b + 17
	H = d - 1
	goto E
M:
	ad = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[116])))
	if int32(uint32(ad)>>(uint(g)%32))&1 != 0 {
		E = g
		goto O
	}
	goto N
G:
	ae = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[116])))
	if int32(uint32(ae)>>(uint(j)%32))&1 != 0 {
		J = j
		goto I
	}
	goto H
J:
	af = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[116])))
	if int32(uint32(af)>>(uint(k)%32))&1 != 0 {
		K = k
		goto L
	}
	goto K
P:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	if aA^8028075806769115764|(aB^7102830) != 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(b)+19)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	goto u
s:
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if az != 28538298379954534 {
		goto P
	}
	goto t
v:
	Fn26767(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto w
z:
	Fn26767(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto A
B:
	Fn26767(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto C
p:
	Fn24041(m, p)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = p
	goto b
}
func Fn24410(m *base.Module, l0 int32) {
	a := m.M
	var al, b, am, c, an, s, ao, l, G, H, ap, d, aq, t, ar, n int32
	var I, J, as, e, at, u, au, o, K, L, av, v, N, f, j, O int32
	var aw, p, P, ax, w, ay, x, Q, R, az, S, aA, aB, T, aC, U int32
	var y, aD, h, g, aE, V, aF, W, z, aG, A, X, Y, aH, Z, aI int32
	var aJ, aa, aK, ab, B, aL, q, k, aM, ac, aN, ad, C, aO, D, ae int32
	var af, aP, ag, aQ, aR, ah, aS, aT, E, ai, F, aj, aU, aV, r, ak int32
	var aW, i, aX, aY, aZ, a0, a1, a2 int32
	_, _, _ = aX, aZ, a1
	al = m.G0
	b = al - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if am != 0 {
		goto g
	}
h:
	m.G0 = b + 224
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 23933194
	c = b + 160
	an = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	s = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if s == 0 {
		goto i
	}
	l = Fn26892(m, s)
	a = m.M
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if l <= 1023 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	H = G | -32
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 1
l:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 23933234
	d = b + 92
	aq = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	t = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if t == 0 {
		goto m
	}
	n = Fn26892(m, t)
	a = m.M
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if n <= 1023 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	J = I | -32
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n + 1
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23933266
	e = b + 24
	at = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	u = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if u == 0 {
		goto q
	}
	o = Fn26892(m, u)
	a = m.M
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if o <= 1023 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	L = K | -32
s:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o + 1
t:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if N != 0 {
		goto u
	}
	F = v
v:
	aj = *(*int32)(unsafe.Add(a, uint32(F-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aj
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+121)))
	if aU != 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = F - 8
w:
	if r+4 == aV {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+121)))
	if aW == 0 {
		r = r - 4
		goto w
	}
	i = ak
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = i
d:
	aX = Fn26647(m, e)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	aZ = Fn26647(m, d)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	a1 = Fn26647(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	goto h
i:
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ao)
	goto l
j:
	H = G&31 | l<<5
	goto k
m:
	ar = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ar)
	goto p
n:
	J = I&31 | n<<5
	goto o
q:
	au = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(au)
	goto t
r:
	L = K&31 | o<<5
	goto s
u:
	f = N
	j = v
x:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if O&1 != 0 {
		goto y
	}
	p = base.I32_extend16_s(O)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if P&1 != 0 {
		h = p
		g = f
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if p < 0 {
		goto z
	}
	w = p >> 5
A:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = base.I32_extend16_s(P)
	if x < 0 {
		goto B
	}
	Q = x >> 5
C:
	if w != Q {
		h = p
		g = f
		goto e
	}
	R = f + 4
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x&2 != 0 {
		goto D
	}
	S = az
E:
	aA = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	if aB&2 != 0 {
		goto F
	}
	T = aA
G:
	aC = Fn27942(m, T, S, w<<1)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if aC == 0 {
		i = U
		goto a
	}
	y = U
H:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(y)+8)))
	h = aD
	g = y
e:
	if h&1 != 0 {
		goto I
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if V&1 != 0 {
		q = h
		k = g
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = base.I32_extend16_s(h)
	if W < 0 {
		goto J
	}
	z = W >> 5
K:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = base.I32_extend16_s(V)
	if A < 0 {
		goto L
	}
	X = A >> 5
M:
	if z != X {
		q = h
		k = g
		goto f
	}
	Y = g + 4
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if A&2 != 0 {
		goto N
	}
	Z = aH
O:
	aI = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	if aJ&2 != 0 {
		goto P
	}
	aa = aI
Q:
	aK = Fn27942(m, aa, Z, z<<1)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if aK == 0 {
		i = ab
		goto a
	}
	B = ab
R:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(B)+8)))
	q = aL
	k = B
f:
	if q&1 != 0 {
		goto S
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ac&1 != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ad = base.I32_extend16_s(q)
	if ad < 0 {
		goto T
	}
	C = ad >> 5
U:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = base.I32_extend16_s(ac)
	if D < 0 {
		goto V
	}
	ae = D >> 5
W:
	if C != ae {
		goto b
	}
	af = k + 4
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if D&2 != 0 {
		goto X
	}
	ag = aP
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(af)+16))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	if aR&2 != 0 {
		goto Z
	}
	ah = aQ
aa:
	aS = Fn27942(m, ah, ag, C<<1)
	a = m.M
	if base.B2i32(aS == 0) == 0 {
		goto b
	}
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	i = aT
	goto a
ac:
	F = E
	goto v
y:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aw&1 == 0 {
		y = f
		goto H
	}
	i = f
	goto a
z:
	w = ax
	goto A
B:
	Q = ay
	goto C
D:
	S = b + 166
	goto E
F:
	T = f + 10
	goto G
I:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aE&1 == 0 {
		B = g
		goto R
	}
	i = g
	goto a
J:
	z = aF
	goto K
L:
	X = aG
	goto M
N:
	Z = b + 98
	goto O
P:
	aa = g + 10
	goto Q
b:
	E = j + 4
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if ai != 0 {
		f = ai
		j = E
		goto x
	}
	goto ac
S:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aM&1 != 0 {
		goto ab
	}
	goto b
T:
	C = aN
	goto U
V:
	ae = aO
	goto W
X:
	ag = b + 30
	goto Y
Z:
	ah = k + 10
	goto aa
c:
	return
}
func Fn24741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, l, P, Q, R, o, e, p, q, c, r, s, f, t, u, v int32
	var w, x, h, i, S, T, U, b, y, z, A, d, B, V, j, W int32
	var X, C, Y, Z, D, g, n, aa, ab, ac, k, ad, E, ae, af, ag int32
	var ah, ai, aj, ak, al, F, am, an, ao, G, ap, aq, ar, as, at, au int32
	var H, av, aw, ax, I, ay, az, aA, aB, aC, aD, J, aE, K, aF, L int32
	var N, aG, aH int32
	_, _, _, _, _, _, _, _, _, _, _ = S, ae, ah, ak, an, aq, at, aw, az, aC, aG
	O = m.G0
	l = O - 16
	m.G0 = l
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < P {
		goto f
	}
	if uint32(l1-86400000) <= 4122167296 {
		goto g
	}
	o = l1 >> 31
	e = l1 ^ o - o
	p = 3600000
	q = base.I32_div_u_s(e, p)
	c = e - q*p
	r = 60000
	s = base.I32_div_u_s(c, r)
	f = c - s*r
	t = base.I32_div_u_s(f&65535, int32(1000))
	if 0 <= l1 {
		goto h
	}
	if 999 < uint32(f) {
		h = 820
		goto c
	}
	if uint32(c) < 60000 {
		goto i
	}
	w = 816
j:
	if l2 != 0 {
		goto k
	}
	x = 816
l:
	h = x
c:
	i = *(*int32)(unsafe.Add(a, uint32(h+l0)))
	S = Fn26641(m, l3, l0+680, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 0 < U {
		goto m
	}
n:
	K = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	L = int32(*(*int16)(unsafe.Add(a, uint32(l0)+748)))
	if L < K {
		goto o
	}
	N = L >> 5
p:
	aG = Fn26686(m, l3, l0+744, K, N)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
d:
	m.G0 = l + 16
	return l3
f:
	Fn26629(m, l3)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto d
	}
a:
	return 0
g:
	Fn26629(m, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto d
h:
	if 999 < uint32(f) {
		h = 812
		goto c
	}
	if uint32(c) < 60000 {
		goto q
	}
	u = 808
r:
	if l2 != 0 {
		goto s
	}
	v = 808
t:
	h = v
	goto c
q:
	u = 824
	goto r
s:
	v = u
	goto t
i:
	w = 828
	goto j
k:
	x = w
	goto l
m:
	b = l0 + 572
	y = base.I32_div_u_s(e, int32(36000000))
	if l2 != 0 {
		goto u
	}
	z = 0
v:
	if uint32(e) < 36000000 {
		goto w
	}
	A = y
x:
	d = 2
	B = 600000
	V = base.I32_div_u_s(c, B)
	j = 10
	W = base.I32_rem_u_s(t, j)
	X = base.I32_div_u_s(t, j)
	C = 255
	Y = base.I32_rem_u_s(q&C, j)
	Z = base.I32_rem_u_s(s&C, j)
	D = 0
	g = D
y:
	n = 0
	if g < n {
		k = n
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aa <= g {
		k = n
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+g<<2)))
	k = ac
e:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	switch ad {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	case 4:
		goto C
	}
b:
	J = g + 1
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if J < aE {
		g = J
		goto y
	}
	goto n
u:
	z = y
	goto v
w:
	A = z
	goto x
C:
	if base.B2i32(9999 < uint32(f)) == 0 {
		goto D
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+X<<(uint(d)%32))))
	az = Fn26658(m, l3, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
E:
	aB = *(*int32)(unsafe.Add(a, uint32(b+W<<(uint(d)%32))))
	aC = Fn26658(m, l3, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
B:
	if base.B2i32(599999 < uint32(c)) == 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+V<<(uint(d)%32))))
	aq = Fn26658(m, l3, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
G:
	as = *(*int32)(unsafe.Add(a, uint32(b+Z<<(uint(d)%32))))
	at = Fn26658(m, l3, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
A:
	if base.B2i32(l2 == D)|base.B2i32(35999999 < uint32(e)) != 0 {
		goto H
	}
I:
	aj = *(*int32)(unsafe.Add(a, uint32(b+Y<<(uint(d)%32))))
	ak = Fn26658(m, l3, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
z:
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ae = Fn26628(m, l3, E, 0, -1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	goto b
H:
	ag = *(*int32)(unsafe.Add(a, uint32(b+A<<(uint(d)%32))))
	ah = Fn26658(m, l3, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto I
F:
	F = base.B2i32(uint32(c) < uint32(B))
J:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	an = Fn26658(m, l3, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	G = F - 1
	if G != 0 {
		F = G
		goto J
	}
	goto G
D:
	H = base.B2i32(uint32(f) < 10000)
K:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = Fn26658(m, l3, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	I = H - 1
	if I != 0 {
		H = I
		goto K
	}
	goto E
o:
	N = aF
	goto p
}
func Fn24773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, T, b, U, V, W, X, Y, t, Z, u, v, aa, w, k, l int32
	var ab, x, f, n, y, ac, g, ad, o, h, p, z, A, B, i, ae int32
	var C, af, D, E, ag, ah, F, ai, aj, ak, al, G, am, H, an, I int32
	var q, ao, r, J, ap, K, aq, ar, L, as, N, at, au, av, aw, ax int32
	var ay, O, az, aA, aB, aC, aD, aE, aF, P, aG, aH, aI, aJ, aK, aL int32
	var Q, aM, aN, aO, c, aP, aQ, e, aR, aS, aT, aU, aV, aW, j, aX int32
	var aY, R, aZ, d, a0, a1, a2, a3, a4, a5, S int32
	var a6 int64
	_, _, _, _, _, _, _, _, _, _ = ak, av, ax, aB, aE, aI, aK, a0, a2, a4
	s = l3
	T = m.G0
	b = T - 208
	m.G0 = b
	U = Fn24714(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = U
	W = Fn25330(m, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = W
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	t = Fn26376(m, Y, b+196)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	S = t
f:
	m.G0 = b + 208
	return S
a:
	return 0
e:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(u)
	v = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	Fn25325(m, l1, b+68, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+72)))
	if 32 <= uint32(w) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+44))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, O, l1, b+132)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	if 31 < uint32(aD) {
		goto d
	}
	aE = Fn26641(m, b+132, l1, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
d:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	aM = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	Fn25957(m, l0+120, b+132, l4, b, b - -64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 0 < aO {
		d = Q
		goto b
	}
	c = Fn24818(m, l0+192, b, b - -64)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 0 < aQ {
		d = c
		goto b
	}
	e = Fn25405(m, 12)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(e))) = a6
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+204)))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn26378(m, aT, e, c, b - -64)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 0 < aV {
		goto h
	}
	j = Fn25405(m, 8)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aY
	if s != 0 {
		goto i
	}
	R = 4
j:
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	Fn24817(m, l0+200, c, j, b - -64)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = c
b:
	a0 = Fn26647(m, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn26647(m, b+68)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn26647(m, b+132)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	S = d
	goto f
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+44))
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, P, l1, b+132)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn26647(m, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto d
g:
	k = b + 68
	l = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	x = base.I32_extend16_s(w)
	if x < l {
		goto k
	}
	f = x >> 5
l:
	n = b - -64
	y = 4
	ac = m.G0
	g = ac - 16
	m.G0 = g
	if n == 0 {
		D = 0
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if o < 0 {
		goto n
	}
	h = o >> 5
o:
	if l < h {
		goto p
	}
	p = h
q:
	z = h - p
	if f < z {
		goto r
	}
	A = z
s:
	B = 0
	if B <= f {
		goto t
	}
	i = B
u:
	if i <= y {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	af = Fn26907(m, n, y, i, g+12)
	a = m.M
	D = af
m:
	m.G0 = g + 16
	E = b - -64
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(D+E))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ah)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, l2, E, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if G&1 != 0 {
		goto x
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if H&1 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = base.I32_extend16_s(G)
	if I < 0 {
		goto y
	}
	q = I >> 5
z:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = base.I32_extend16_s(H)
	if r < 0 {
		goto A
	}
	J = r >> 5
B:
	if q != J {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r&2 != 0 {
		goto C
	}
	K = ap
D:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ar&2 != 0 {
		goto E
	}
	L = aq
F:
	as = Fn27942(m, L, K, q<<1)
	a = m.M
	if base.B2i32(as == 0) == 0 {
		goto c
	}
G:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+44))
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, N, b - -64, b+132)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26647(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
k:
	f = ab
	goto l
n:
	h = ad
	goto o
p:
	p = l
	goto q
r:
	A = f
	goto s
t:
	i = A
	goto u
v:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if o&2 != 0 {
		goto H
	}
	C = ae
I:
	Fn26399(m, p<<1+C, n, i)
	a = m.M
	goto w
H:
	C = b + 74
	goto I
x:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if am&1 != 0 {
		goto G
	}
	goto c
y:
	q = an
	goto z
A:
	J = ao
	goto B
C:
	K = b + 6
	goto D
E:
	L = l1 + 6
	goto F
h:
	Fn25407(m, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = c
	goto b
i:
	R = 2
	goto j
}
func Fn25283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var as, d, w, x, c, e, G, H, I, l, J, p, K, L, at, au int32
	var y, n, av, aw, ax, ay, az, aA, N, q, z, O, aB, aC, aD, aE int32
	var aF, aG, P, Q, R, A, B, S, g, r, s, aH, aI, b, aJ, T int32
	var aK, U, aL, aM, aN, t, V, W, X, h, Y, C, Z, aa, ab, ac int32
	var i, D, f, ad, ae, u, E, af, aO, aP, aQ, aR, aS, aT, ag, ah int32
	var ai, F, aU, aV, aj, ak, al, aW, aX, aY, aZ, am, a0, a1, an, a2 int32
	var ao, ap, aq, j, a3, a4, a5, a6, ar, v, o, k, a7, a8 int32
	_ = a0
	as = m.G0
	d = as + -64
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if x <= w {
		o = w
		k = x
		goto d
	}
	c = w
	e = x
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if H == 65535 {
		j = e
		goto e
	}
	I = c + 1
	l = G
	J = H
	p = 0
l:
	K = p + 5
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l+8))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l+6))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l+4))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l+2))))
	n = J & 65535
	if n == 0 {
		A = c
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+36))
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az+K<<1))))
	if ax != aA {
		goto b
	}
	if n == 1 {
		A = I
		goto g
	}
	N = 1
	q = I
	z = p<<(uint(N)%32) + 12
	O = n - N
m:
	if e <= q {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+36))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l1, q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF+z))))
	if aD != aG {
		goto b
	}
	P = 1
	Q = q + P
	R = O - P
	if R != 0 {
		q = Q
		z = z + 2
		O = R
		goto m
	}
	A = Q
g:
	B = base.I32_extend8_s(au)
	S = 0
	g = A
	r = S
	s = S
o:
	if e <= g {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+40))
	b = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	T = -1
	if 34 < uint32((B-2)&255) {
		h = T
		goto c
	}
	if uint32(b) <= 55295 {
		goto q
	}
	if uint32(b) <= 65535 {
		goto r
	}
	if 1114111 < uint32(b) {
		t = 4756
		goto f
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[119]))))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aM<<1)+uint32(_consts[120]))))
	t = b&31 + aN<<2
f:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[120]))))
	if 703 < uint32(V) {
		goto h
	}
	W = int32(uint32(V) >> 6)
	if W == 0 {
		goto h
	}
	h = W - 1
c:
	Y = base.I32_extend8_s(h)
	if B <= Y {
		goto s
	}
	C = Y
t:
	if C < 0 {
		i = g
		D = r
		f = s
		goto i
	}
	Z = C + B*s
	if uint32(b) < 65536 {
		goto u
	}
	aa = 2
v:
	ab = aa + g
	ac = r + 1
	if L != ac {
		g = ab
		r = ac
		s = Z
		goto o
	}
	i = ab
	D = L
	f = Z
i:
	if uint32(D) < uint32(at) {
		goto b
	}
	if y == 0 {
		F = i
		goto j
	}
	ad = 1
	if e < i {
		goto w
	}
	ae = e
x:
	u = i
	E = p<<(uint(ad)%32) + n<<(uint(ad)%32) + 10
	af = y
y:
	if u != ae {
		goto z
	}
	if l3 == 0 {
		goto b
	}
	o = c
	k = e
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = o
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = k
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a8 + (k - a7)
	m.G0 = d - -64
	return
A:
	o = v
	k = j
	goto d
e:
	if c < j {
		goto B
	}
	v = c
C:
	if v < j {
		c = v
		e = j
		goto k
	}
	goto A
D:
	j = e
	goto e
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ao = n + K + y
	ap = a2 + ao<<1
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if aq != 65535 {
		l = ap
		J = aq
		p = ao
		goto l
	}
	goto D
a:
	return
n:
	if l3 == 0 {
		goto b
	}
	o = c
	k = e
	goto d
p:
	if l3 == 0 {
		i = g
		D = r
		f = s
		goto i
	}
	o = c
	k = e
	goto d
h:
	if uint32(b-97) <= 25 {
		h = b - 87
		goto c
	}
	if uint32(b-65) <= 25 {
		h = b - 55
		goto c
	}
	if uint32(b-65345) <= 25 {
		h = b - 55
		goto c
	}
	if 26 <= uint32(b-65313) {
		goto E
	}
	X = b - 23
F:
	h = X
	goto c
q:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[120]))))
	t = b&31 + aK<<2
	goto f
r:
	if uint32(b) < 56320 {
		goto G
	}
	U = 0
H:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+U)+uint32(_consts[120]))))
	t = b&31 + aL<<2
	goto f
G:
	U = 640
	goto H
E:
	X = -1
	goto F
s:
	C = T
	goto t
u:
	aa = 1
	goto v
j:
	aU = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	if uint32(f) <= 65535 {
		goto I
	}
	if 1114111 < uint32(f) {
		goto J
	}
	aV = int32(uint32(f)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aV)
	aj = f&1023 | -9216
	ak = 8
	al = 66
K:
	*(*uint16)(unsafe.Add(a, uint32(d+ak))) = uint16(aj)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(al)
J:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	m.T0[aX].(func(*base.Module, int32, int32, int32, int32))(m, l1, c, F, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	a0 = Fn26647(m, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if am < 0 {
		goto L
	}
	an = am >> 5
M:
	j = c + e - F + an
	goto e
w:
	ae = i
	goto x
z:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+36))
	aQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, l1, u)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS+E))))
	if aQ != aT {
		goto b
	}
	ag = 1
	ah = u + ag
	ai = af - ag
	if ai != 0 {
		u = ah
		E = E + 2
		af = ai
		goto y
	}
	F = ah
	goto j
I:
	aj = f
	ak = 6
	al = 34
	goto K
L:
	an = aZ
	goto M
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+40))
	a5 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if uint32(a5) < 65536 {
		goto N
	}
	ar = 2
O:
	v = ar + c
	goto C
N:
	ar = 1
	goto O
}
func Fn25360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aT, ab, ac, aU, ad, ae, aV, y, j, n, d, af, ag, z, A, F int32
	var G, ah, aW, s, ai, H, I, aj, ak, J, al, K, am, L, N, B int32
	var an, aX, O, P, ao, ap, aq, Q, R, S, T, U, t, q, e, u int32
	var v, g, aY, V, W, ar, X, b, r, aZ, o, a0, a1, a2, as, at int32
	var au, a3, av, C, D, f, h, aw, ax, ay, c, a4, az, aA, k, a5 int32
	var a6, a7, aB, aC, aD, a8, w, x, Y, aE, aF, E, aG, p, aH, a9 int32
	var aI, aJ, aK, aL, l, aM, ba, aN, aO, bb, bc, aP, aQ, Z, aa, aR int32
	var aS, i int32
	if l2 < 0 {
		goto k
	}
	if l2 != 0 {
		goto h
	}
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ab == 0 {
		goto m
	}
	ac = 1
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= aU {
		i = ac
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if uint32(ad) < 32 {
		i = ac
		goto a
	}
	return ad&1 ^ 3
a:
	return i
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ae == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = l1
	j = l2
	n = ae
	d = aV
o:
	if 0 <= j {
		goto p
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if J == 0 {
		Z = n
		aa = d
		goto i
	}
	al = -1
	if al <= d {
		goto q
	}
	K = d
r:
	am = y + 1
	if d < 0 {
		goto s
	}
	L = am
	N = d + 1
	B = n
	an = J
t:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if an != aX {
		goto c
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if O == 0 {
		goto u
	}
	P = 1
	ao = B + P
	ap = L + P
	aq = N - P
	if 0 < aq {
		L = ap
		N = aq
		B = ao
		an = O
		goto t
	}
	Q = ap
	R = j
	S = ao
	T = O
	U = K
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U
	t = Q
	q = R
	e = S
	u = T
d:
	v = e + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(g) <= 15 {
		goto v
	}
	if uint32(g) <= 31 {
		goto w
	}
	if g&1 != 0 {
		goto c
	}
	if uint32(g) < 162 {
		e = v
		goto d
	}
	if uint32(g) <= 215 {
		goto x
	}
	if uint32(g) <= 251 {
		goto y
	}
	aP = 1
	e = v + int32(uint32(g)>>(uint(aP)%32))&aP + 3
	goto d
k:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aT == 0 {
		goto l
	}
	goto h
m:
	return 0
n:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	aR = 1
	if 0 <= aa {
		i = aR
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32(aS) < 32 {
		i = aR
		goto a
	}
	return aS&1 ^ 3
u:
	Z = B + 1
	aa = N - 2
	goto i
z:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aQ
	i = aQ
	goto a
c:
	goto z
A:
	Q = z + 1
	R = 0 - G
	S = A
	T = ah
	U = ag
	goto j
p:
	if j != 0 {
		goto B
	}
	H = n
	I = d
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I
	aj = 1
	if 0 <= I {
		i = aj
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32(ak) < 32 {
		i = aj
		goto a
	}
	return ak&1 ^ 3
B:
	af = -1
	if af <= d {
		goto D
	}
	ag = d
E:
	z = y
	A = n
	F = d
	G = 1 - j
F:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if F < 0 {
		goto A
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ah != aW {
		goto c
	}
	s = 1
	ai = G + s
	if ai != s {
		z = z + s
		A = A + s
		F = F - s
		G = ai
		goto F
	}
	H = j + n
	I = d - j
	goto C
D:
	ag = af
	goto E
q:
	K = al
	goto r
s:
	Q = am
	R = j
	S = n
	T = J
	U = K
	goto j
v:
	if g != 0 {
		goto G
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	V = aY
	W = e + 2
H:
	ar = V + 1
	if 5 <= V {
		goto I
	}
	aw = ar
	ax = W
J:
	ay = aw + 1
	c = ax
K:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a4 == u {
		goto L
	}
	aF = c + 2
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(E) < 162 {
		p = aF
		goto g
	}
	if uint32(E) <= 215 {
		p = c + 3
		goto g
	}
	if uint32(E) <= 251 {
		p = c + 4
		goto g
	}
	aG = 1
	p = aF + int32(uint32(E)>>(uint(aG)%32))&aG + 3
g:
	aH = ay - 1
	if 2 < aH {
		ay = aH
		c = p
		goto K
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a9 == u {
		goto M
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = aK
N:
	l = aL
e:
	if l == 0 {
		goto O
	}
	if q < 0 {
		goto P
	}
	if q == 0 {
		i = l
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aN = q - 1
	aO = ba
Q:
	if l == 2 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = t + 1
	q = aN
	e = bb
	u = base.I32_extend8_s(aO)
	goto d
G:
	V = g
	W = v
	goto H
I:
	X = ar
	b = W
R:
	r = int32(uint32(X) >> 1)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if u < aZ {
		goto S
	}
	av = b + 2
	C = X - r
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(D) < 192 {
		f = C
		h = av
		goto b
	}
	if uint32(D) <= 239 {
		f = C
		h = b + 3
		goto b
	}
	if uint32(D) <= 253 {
		f = C
		h = b + 4
		goto b
	}
	f = C
	h = av + D&1 + 3
b:
	if 5 < f {
		X = f
		b = h
		goto R
	}
	aw = f
	ax = h
	goto J
S:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(o) < 192 {
		goto T
	}
	if uint32(o) <= 239 {
		goto U
	}
	if uint32(o) <= 253 {
		goto V
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if o == 254 {
		f = r
		h = b + 5 + (at<<8 | au<<16 | as)
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	f = r
	h = b + 6 + (a3 | (at<<16 | au<<24 | as<<8))
	goto b
T:
	f = r
	h = b + 2 + o
	goto b
U:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	f = r
	h = a0 | o<<8 + b - 49149
	goto b
V:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	f = r
	h = a1 | (o<<16 | a2<<8) + b - 15728636
	goto b
L:
	az = 1
	aA = c + az
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if k&az != 0 {
		goto W
	}
	if uint32(k) <= 161 {
		goto X
	}
	if uint32(k) <= 215 {
		goto Y
	}
	if uint32(k) <= 251 {
		goto Z
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if k == 252 {
		goto aa
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	w = a8 | (aC<<16 | aD<<24 | aB<<8)
	x = c + 6
f:
	Y = w + x
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if uint32(aE) < 32 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	l = aE&1 ^ 3
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	l = 2
	goto e
X:
	w = int32(uint32(k)>>1) - 16
	x = c + 2
	goto f
Y:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	w = a5 + k<<7 - 20736
	x = c + 3
	goto f
Z:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	w = a6 | (k<<15 + a7<<8) - 7077888
	x = c + 4
	goto f
aa:
	w = aC<<8 | aD<<16 | aB
	x = c + 5
	goto f
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	l = 1
	goto e
M:
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if uint32(aJ) < 32 {
		aL = aI
		goto N
	}
	l = aJ&1 ^ 3
	goto e
O:
	return 0
P:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aM == 0 {
		i = l
		goto a
	}
	aN = q
	aO = aM
	goto Q
w:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if u != bc {
		goto c
	}
	y = t
	j = q
	n = e + 2
	d = g - 17
	goto o
x:
	e = e + 2
	goto d
y:
	e = e + 3
	goto d
}
func Fn26275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, ao, q, F, ap, r, G, h, H, I, b, c, aq, J, s, ar int32
	var K, as, L, at, N, au, av, aw, ax, j, k, O, t, d, e, P int32
	var Q, R, u, S, T, U, V, v, l, w, x, W, n, X, o, Y int32
	var i, y, z, Z, ay, aa, A, ab, ac, ad, B, C, ae, af, ag, ah int32
	var ai, aj, D, f, g, ak, al, am, an, E int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = ao - q
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = (ap - r) >> 1
	if G < F {
		goto d
	}
	h = F
e:
	if h < 8 {
		goto f
	}
	H = int32(uint32(h) >> 3)
	I = H + 1
	b = q
	c = r
g:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aq)
	J = 2
	s = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	*(*uint16)(unsafe.Add(a, uint32(c+J))) = uint16(ar)
	K = 4
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+J))))
	*(*uint16)(unsafe.Add(a, uint32(c+K))) = uint16(as)
	L = 6
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	*(*uint16)(unsafe.Add(a, uint32(c+L))) = uint16(at)
	N = 8
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b+K))))
	*(*uint16)(unsafe.Add(a, uint32(c+N))) = uint16(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint16)(unsafe.Add(a, uint32(c+10))) = uint16(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b+L))))
	*(*uint16)(unsafe.Add(a, uint32(c+12))) = uint16(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	*(*uint16)(unsafe.Add(a, uint32(c+14))) = uint16(ax)
	j = b + N
	k = c + 16
	O = I - s
	if uint32(s) < uint32(O) {
		I = O
		b = j
		c = k
		goto g
	}
	t = h & 7
	if p == 0 {
		goto h
	}
	d = 0
	e = p
	P = H + 1
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d + 7
	*(*int32)(unsafe.Add(a, uint32(e+24))) = d + 6
	*(*int32)(unsafe.Add(a, uint32(e+20))) = d + 5
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d + Q
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d + 3
	R = 8
	*(*int32)(unsafe.Add(a, uint32(e+R))) = d + 2
	u = 1
	*(*int32)(unsafe.Add(a, uint32(e+Q))) = d + u
	S = d + R
	T = e + 32
	U = P - u
	if uint32(u) < uint32(U) {
		d = S
		e = T
		P = U
		goto i
	}
	V = S
	v = j
	l = T
	w = k
	x = t
j:
	if 0 < x {
		n = V
		X = v
		o = l
		Y = w
		i = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	if l != 0 {
		E = l
		goto a
	}
c:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	h = G
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = E
	goto c
b:
	y = X
	z = Y
	Z = i + 1
l:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(ay)
	aa = z + 2
	A = 1
	ab = y + A
	ac = Z - A
	if uint32(A) < uint32(ac) {
		y = ab
		z = aa
		Z = ac
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	if o == 0 {
		goto c
	}
	ad = i & 7
	if ad == 0 {
		goto m
	}
	B = n
	C = o
	ae = ad
n:
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	af = C + 4
	ag = 1
	ah = B + ag
	ai = ae - ag
	if ai != 0 {
		B = ah
		C = af
		ae = ai
		goto n
	}
	aj = ah
	D = af
o:
	if uint32(i) < 8 {
		E = D
		goto a
	}
	f = aj
	g = D
p:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g+28))) = f + 7
	*(*int32)(unsafe.Add(a, uint32(g+24))) = f + 6
	*(*int32)(unsafe.Add(a, uint32(g+20))) = f + 5
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(g+16))) = f + ak
	*(*int32)(unsafe.Add(a, uint32(g+12))) = f + 3
	al = 8
	*(*int32)(unsafe.Add(a, uint32(g+al))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(g+ak))) = f + 1
	am = g + 32
	an = f + al
	if an != n+i {
		f = an
		g = am
		goto p
	}
	E = am
	goto a
h:
	W = 0
	if t == W {
		goto k
	}
	n = W
	X = j
	o = 0
	Y = k
	i = t
	goto b
f:
	V = 0
	v = q
	l = p
	w = r
	x = h
	goto j
m:
	aj = n
	D = o
	goto o
}
func Fn26327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, S, T, f, g, h, j, b, v, w, e, U, ar, as, V, n int32
	var x, o, W, at, au, y, av, X, Y, z, p, c, A, q, r, Z int32
	var aw, ax, B, ay, aa, ab, s, C, D, ac, az, aA, aB, t, ad, i int32
	var ae, E, F, af, k, G, d, aC, aD, ag, H, I, J, ah, ai, aj int32
	var K, ak, L, al, am, N, aE, an, O, P, aF, aG, ao, u, ap, aq int32
	var Q, R int32
	_, _ = av, ay
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = l
	if l3 <= l {
		goto a
	}
	S = 0
	if S < l3 {
		goto g
	}
	T = S
h:
	f = l
	g = l1 - 1
	h = l
i:
	if g < f {
		goto a
	}
	j = h << 1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l2+j))))
	v = f
	w = g
j:
	e = base.I32_div_s(v+w, int32(2))
	U = l0 + e<<4
	ar = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if ar <= h {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(as+j))))
	if uint32(V) < uint32(b) {
		goto d
	}
	if uint32(b) < uint32(V) {
		goto k
	}
	if f < e {
		goto l
	}
	c = f
m:
	if e < g {
		goto n
	}
	D = g
o:
	if c == -1 {
		goto a
	}
	ac = 4
	az = *(*int32)(unsafe.Add(a, uint32(l0+c<<(uint(ac)%32))+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l0+D<<(uint(ac)%32))+4))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA+j))))
	t = D - base.B2i32(uint32(b) < uint32(aB))
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = h + 1
	if i < ad {
		goto p
	}
	ae = i
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ae
	if az != i {
		goto r
	}
	E = c
s:
	if E != -1 {
		goto t
	}
u:
	if 9 < t-c {
		goto v
	}
	if t < c {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	af = F << 1
	k = c
w:
	G = l0 + k<<4
	d = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if l3 < d {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l5)))
	if d <= aC {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ag = d << 1
	H = 0
	if ag == H {
		L = H
		goto e
	}
	I = aD
	J = l2
	ah = ag
x:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ai == aj {
		goto y
	}
	L = ai - aj
e:
	if L != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < al {
		goto z
	}
	am = d
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = am
	*(*int32)(unsafe.Add(a, uint32(l6))) = k
	*(*int32)(unsafe.Add(a, uint32(l5))) = d
c:
	if t != k {
		k = k + 1
		goto w
	}
a:
	return
g:
	T = l3
	goto h
f:
	if Q <= R {
		v = Q
		w = R
		goto j
	}
	goto a
d:
	Q = e + 1
	R = w
	goto f
k:
	Q = v
	R = e - 1
	goto f
l:
	n = e
	x = f
B:
	o = base.I32_div_s(n+x, int32(2))
	W = l0 + o<<4
	at = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if at <= h {
		goto C
	}
	au = *(*int32)(unsafe.Add(a, uint32(W)+4))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(au+j))))
	av = base.B2i32(uint32(y) < uint32(b))
	if uint32(y) < uint32(b) {
		goto D
	}
	X = o
E:
	if uint32(y) < uint32(b) {
		goto F
	}
	Y = x
G:
	z = X
	p = Y
H:
	if p < z {
		n = z
		x = p
		goto B
	}
	c = p
	goto m
C:
	z = n
	p = o + 1
	goto H
D:
	X = n
	goto E
F:
	Y = o + 1
	goto G
n:
	A = e
	q = g
I:
	r = base.I32_div_s(A+q, int32(2))
	Z = l0 + r<<4
	aw = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if aw < h {
		goto J
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(ax+j))))
	ay = base.B2i32(uint32(b) < uint32(B))
	if uint32(b) < uint32(B) {
		goto K
	}
	aa = q
L:
	if uint32(b) < uint32(B) {
		goto M
	}
	ab = r + 1
N:
	s = aa
	C = ab
O:
	if C < s {
		A = C
		q = s
		goto I
	}
	D = s
	goto o
J:
	s = q
	C = r + 1
	goto O
K:
	aa = r
	goto L
M:
	ab = A
	goto N
p:
	ae = ad
	goto q
r:
	E = -1
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l5))) = i
	*(*int32)(unsafe.Add(a, uint32(l6))) = E
	goto u
v:
	if i == T {
		goto a
	}
	f = c
	g = t
	h = i
	goto i
b:
	if d < l3 {
		goto P
	}
	N = l3
Q:
	if N <= F {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	an = F
	O = aE + af
	P = l2 + af
R:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if aF != aG {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l4)))
	u = an + 1
	if u < ao {
		goto S
	}
	ap = u
T:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ap
	aq = 2
	if u != N {
		an = u
		O = O + aq
		P = P + aq
		goto R
	}
	goto c
y:
	K = 1
	ak = ah - K
	if ak != 0 {
		I = I + K
		J = J + K
		ah = ak
		goto x
	}
	L = H
	goto e
z:
	am = al
	goto A
P:
	N = d
	goto Q
S:
	ap = ao
	goto T
}
func Fn27478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, ap, Q, R, aq, f, g, d, o, C, c, w, p, h, q, S int32
	var T, U, x, V, W, ar, X, Y, Z, aa, y, D, as, E, F, G int32
	var i, r, j, s, t, e, ab, H, ac, ad, I, ae, af, z, ag, u int32
	var J, K, ah, at, ai, L, aj, k, ak, A, al, am, au, an, ao, B int32
	var N, O, l, n, v, P int32
	_ = ap
	b = 0
	if l7&-7 == 1 {
		goto j
	}
	Fn27482(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if l6 != 0 {
		goto l
	}
	if l3 == l {
		P = n
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 28
	P = -1
e:
	if l5 != 0 {
		goto m
	}
n:
	return P
f:
	I = -1
	if ab != 0 {
		l = e
		n = I
		v = b
		goto a
	}
	ae = -1
	if ad&int32(int64(ae<<(uint(H)%32))^int64(ae)) != 0 {
		l = e
		n = I
		v = b
		goto a
	}
	if l7&2 != 0 {
		k = e
		goto c
	}
	af = int32(uint32(H) >> 1)
	if af == 0 {
		k = e
		goto c
	}
	if uint32(l3) < uint32(e) {
		goto o
	}
	z = l3
p:
	ag = 68
	if uint32(l3) <= uint32(e) {
		goto q
	}
	u = e
	J = af
r:
	K = int32(*(*int8)(unsafe.Add(a, uint32(l2+u))))
	if K == 61 {
		goto s
	}
	if l4 != 0 {
		goto t
	}
u:
	N = u
	O = 28
g:
	*(*int32)(unsafe.Add(a, _consts[18])) = O
	l = N
	n = I
	v = b
	goto a
v:
	f = b
	g = b
	d = b
	o = b
	C = b
h:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l2+f))))
	w = 1
	p = -1
	h = 8
	q = 255
	S = c - 65
	T = int32(uint32(Q^c+w^p)>>(uint(h)%32))&63 | int32(uint32(c^R+w^p)>>(uint(h)%32))&62 | (c+185)&int32(uint32((c-123)&(c+65439^p))>>(uint(h)%32))&q | (c+4)&int32(uint32((c-58)&(c+65488^p))>>(uint(h)%32))&q | int32(uint32((c-91)&(S^p))>>(uint(h)%32))&S&q
	U = int32(uint32((T-w)&(c^65470+w))>>(uint(h)%32))&q | T
	if U == q {
		goto w
	}
	y = U + o<<6
	if uint32(g) < 2 {
		goto x
	}
	D = g - 2
	if uint32(l1) <= uint32(d) {
		goto y
	}
	as = int32(uint32(y) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(as)
	E = D
	F = d + 1
z:
	G = f + 1
	if uint32(G) < uint32(l3) {
		goto A
	}
	i = f + 1
	r = 0
	j = E
	s = F
	t = y
b:
	if uint32(j) <= 4 {
		e = i
		ab = r
		H = j
		ac = s
		ad = t
		goto f
	}
	l = i
	n = -1
	v = b
	goto a
j:
	if l3 == 0 {
		goto B
	}
	ap = base.B2i32(uint32(l7) < 4)
	if uint32(l7) < 4 {
		goto C
	}
	Q = 16288
D:
	if uint32(l7) < 4 {
		goto E
	}
	R = 16338
F:
	goto v
B:
	e = b
	ab = b
	H = b
	ac = b
	ad = b
	goto f
C:
	Q = 16336
	goto D
E:
	R = 16340
	goto F
k:
	return 0
w:
	x = 0
	if l4 == x {
		goto G
	}
	V = base.I32_extend8_s(c)
	W = Fn27947(m, l4, V)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ar == V&255 {
		goto H
	}
	X = 0
I:
	if X == 0 {
		i = f
		r = x
		j = g
		s = d
		t = o
		goto b
	}
	Y = f + 1
	if uint32(Y) < uint32(l3) {
		f = Y
		goto h
	}
	Z = C + 1
	if uint32(Z) < uint32(l3) {
		goto J
	}
	aa = Z
K:
	i = aa
	r = x
	j = g
	s = d
	t = o
	goto b
G:
	i = C
	r = x
	j = g
	s = d
	t = o
	goto b
H:
	X = W
	goto I
J:
	aa = l3
	goto K
x:
	E = g + 6
	F = d
	goto z
y:
	*(*int32)(unsafe.Add(a, _consts[18])) = 68
	i = f
	r = 1
	j = D
	s = d
	t = y
	goto b
A:
	f = G
	g = E
	d = F
	o = y
	C = G
	goto h
c:
	ak = 0
	if l4 == ak {
		B = k
		goto d
	}
	if uint32(l3) <= uint32(k) {
		B = k
		goto d
	}
	A = k
L:
	al = int32(*(*int8)(unsafe.Add(a, uint32(l2+A))))
	am = Fn27947(m, l4, al)
	a = m.M
	au = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if au == al&255 {
		goto M
	}
	an = 0
N:
	if an == 0 {
		B = A
		goto d
	}
	ao = A + 1
	if l3 != ao {
		A = ao
		goto L
	}
	B = l3
d:
	l = B
	n = ak
	v = ac
	goto a
o:
	z = e
	goto p
q:
	N = z
	O = ag
	goto g
O:
	k = u + 1
	goto c
P:
	N = z
	O = ag
	goto g
i:
	if L == 0 {
		goto O
	}
	aj = u + 1
	if z != aj {
		u = aj
		J = L
		goto r
	}
	goto P
s:
	L = J - 1
	goto i
t:
	ah = Fn27947(m, l4, K)
	a = m.M
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if at == K&255 {
		goto Q
	}
	ai = 0
R:
	if ai != 0 {
		L = J
		goto i
	}
	goto u
Q:
	ai = ah
	goto R
M:
	an = am
	goto N
l:
	*(*int32)(unsafe.Add(a, uint32(l6))) = l2 + l
	P = n
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l5))) = v
	goto n
}
func Fn27556(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, d, a3, q, a4, l, a5, a6, a7, ai, a8, aj, n, a9, ak, al int32
	var am, an, ao, ba, bb, bc, ap, c, b, bd, aq, ar, be, as, r, bf int32
	var s, bg, bh, bi, bj, K, at, au, bk, t, bl, bm, bn, bo, bp, bq int32
	var L, av, aw, ax, ay, az, br, bs, e, aA, aB, aC, N, O, u, aD int32
	var P, aE, Q, R, v, aF, S, aG, w, T, x, aH, U, aI, V, aJ int32
	var g, h, i, o, bt, W, y, z, X, aK, Y, aL, aM, Z, A, B int32
	var aa, aN, aO, aP, ab, C, ac, aQ, ad, aR, aS, ae, j, k, aT, aU int32
	var aV, aW, aX, aY, bu, bv, bw, D, E, F, af, aZ, bx, ag, G, ah int32
	var H, I, a0, J, by, a1, a2, bz, bA, f int32
	_, _, _, _, _ = a6, bh, bn, bw, bz
	p = m.G0
	d = p + -64
	m.G0 = d
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn27978(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 <= q {
		goto o
	}
p:
	l = Fn27977(m, 128)
	a = m.M
	if l == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = q
	a6 = Fn27917(m, l, 128, 8954591, p+-16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto d
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+127)) = uint8(ai)
	a8 = Fn27955(m, l)
	a = m.M
	ag = l
	G = a8
	ah = ai
	H = 1
	I = l
f:
	if G != -1 {
		goto r
	}
s:
	Fn27978(m, I)
	a = m.M
	by = *(*int32)(unsafe.Add(a, _consts[121]))
	f = by
a:
	m.G0 = d - -64
	return f
t:
	aj = q << 3
	n = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[122])))
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[123])))
	switch a9 - 1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
		f = n
		goto a
	}
o:
	a4 = *(*int32)(unsafe.Add(a, _consts[124]))
	if q < a4 {
		goto t
	}
	goto p
q:
	a5 = *(*int32)(unsafe.Add(a, _consts[121]))
	f = a5
	goto a
d:
	return 0
g:
	af = Fn27955(m, E)
	a = m.M
	if n == 0 {
		goto x
	}
	aZ = Fn27955(m, n)
	a = m.M
	if uint32(-3-aZ) < uint32(af) {
		goto y
	}
	ag = E
	G = af + aZ + 2
	ah = n
	H = 0
	I = F
	goto f
e:
	E = D
	F = D
	goto g
z:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, _consts[45]))
	if aw == 0 {
		goto A
	}
	ay = aw
B:
	if uint32(av) <= 76 {
		goto C
	}
	az = 0
D:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[46]))))
	bs = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	e = Fn27816(m, br+24457136, bs)
	a = m.M
	if (b^e)&3 != 0 {
		goto E
	}
	aA = 0
	aB = base.B2i32(c != aA)
	if e&3 == aA {
		goto F
	}
	if c == 0 {
		goto G
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aC)
	if aC == 0 {
		goto H
	}
	N = 1
	O = b + N
	u = c - N
	aD = 0
	P = e + N
	if P&3 == aD {
		goto h
	}
	if u == 0 {
		goto h
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aE)
	if aE == 0 {
		j = u
		k = O
		goto b
	}
	Q = 2
	R = b + Q
	v = c - Q
	aF = 0
	S = e + Q
	if S&3 == aF {
		goto i
	}
	if v == 0 {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aG)
	if aG == 0 {
		j = v
		k = R
		goto b
	}
	w = 3
	T = b + w
	x = c - w
	aH = 0
	U = e + w
	if U&w == aH {
		goto j
	}
	if x == 0 {
		goto j
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aI)
	if aI == 0 {
		j = x
		k = T
		goto b
	}
	V = 4
	aJ = c - V
	g = aJ
	h = b + V
	i = e + V
	o = base.B2i32(aJ != 0)
c:
	if o == 0 {
		ae = h
		goto k
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bt == 0 {
		goto I
	}
	if uint32(g) < 4 {
		A = g
		B = h
		aa = i
		goto l
	}
	W = g
	y = h
	z = i
J:
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	aK = -2139062144
	if (16843008-X|X)&aK != aK {
		aN = W
		aO = y
		aP = z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	Y = 4
	aL = y + Y
	aM = z + Y
	Z = W - Y
	if 3 < uint32(Z) {
		W = Z
		y = aL
		z = aM
		goto J
	}
	A = Z
	B = aL
	aa = aM
l:
	if A == 0 {
		ae = B
		goto k
	}
	aN = A
	aO = B
	aP = aa
K:
	ab = aN
	C = aO
	ac = aP
L:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aQ)
	if aQ == 0 {
		goto M
	}
	ad = 1
	aR = C + ad
	aS = ab - ad
	if aS != 0 {
		ab = aS
		C = aR
		ac = ac + ad
		goto L
	}
	ae = aR
k:
	j = 0
	k = ae
b:
	if j != 0 {
		goto N
	}
O:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(b+ap))) = uint8(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, _consts[45]))
	if aV == aT {
		goto P
	}
	aX = aV
Q:
	if uint32(aU) <= 76 {
		goto R
	}
	aY = 0
S:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<1)+uint32(_consts[46]))))
	bv = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	bw = Fn27816(m, bu+24457136, bv)
	a = m.M
	D = b
	goto e
m:
	if L != 0 {
		E = L
		F = 0
		goto g
	}
	f = n
	goto a
w:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = as & 255
	if r == 0 {
		f = n
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[125]))
	if bf <= r {
		goto T
	}
	K = r << 3
	at = 8388607
	au = int32(uint32(as)>>8) & at
	if au == at {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[126])))
	if bk != 1 {
		goto n
	}
	t = Fn27977(m, 128)
	a = m.M
	if t == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = au
	bm = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bm
	bn = Fn27917(m, t, 128, 8576812, p+-48)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto d
	}
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+127)) = uint8(bp)
	D = t
	goto e
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aq-3) < 4294967287 {
		goto V
	}
	ar = 2 - aq
W:
	be = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[128])))
	L = be
	goto m
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, _consts[45]))
	if al == 0 {
		goto X
	}
	an = al
Y:
	if uint32(ak) <= 76 {
		goto Z
	}
	ao = 0
aa:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[46]))))
	bb = *(*int32)(unsafe.Add(a, uint32(an)+20))
	bc = Fn27816(m, ba+24457136, bb)
	a = m.M
	ap = Fn27955(m, bc)
	a = m.M
	c = ap + 1
	b = Fn27977(m, c)
	a = m.M
	if b != 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, _consts[121]))
	f = bd
	goto a
X:
	am = 25709480
	*(*int32)(unsafe.Add(a, _consts[45])) = am
	an = am
	goto Y
Z:
	ao = ak
	goto aa
V:
	ar = 9
	goto W
T:
	s = Fn27977(m, 128)
	a = m.M
	if s == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	bh = Fn27917(m, s, 128, 8431535, p+-32)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto d
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+127)) = uint8(bj)
	D = s
	goto e
ab:
	bg = *(*int32)(unsafe.Add(a, _consts[121]))
	f = bg
	goto a
n:
	bq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[127])))
	L = bq
	goto m
U:
	bl = *(*int32)(unsafe.Add(a, _consts[121]))
	f = bl
	goto a
A:
	ax = 25709480
	*(*int32)(unsafe.Add(a, _consts[45])) = ax
	ay = ax
	goto B
C:
	az = av
	goto D
E:
	A = c
	B = b
	aa = e
	goto l
F:
	g = c
	h = b
	i = e
	o = aB
	goto c
G:
	g = c
	h = b
	i = e
	o = aB
	goto c
H:
	j = c
	k = b
	goto b
h:
	g = u
	h = O
	i = P
	o = base.B2i32(u != aD)
	goto c
i:
	g = v
	h = R
	i = S
	o = base.B2i32(v != aF)
	goto c
j:
	g = x
	h = T
	i = U
	o = base.B2i32(x != aH)
	goto c
I:
	j = g
	k = h
	goto b
M:
	j = ab
	k = C
	goto b
N:
	base.MemoryFill(m, k, int32(0), j)
	goto O
P:
	aW = 25709480
	*(*int32)(unsafe.Add(a, _consts[45])) = aW
	aX = aW
	goto Q
R:
	aY = aU
	goto S
x:
	ag = E
	G = af
	ah = 0
	H = 1
	I = F
	goto f
y:
	Fn27978(m, F)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, _consts[121]))
	f = bx
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	if H != 0 {
		goto ad
	}
	a1 = 9297678
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a1
	if H != 0 {
		goto af
	}
	a2 = ah
ag:
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	bz = Fn27917(m, J, a0, 8558870, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	Fn27978(m, I)
	a = m.M
	f = J
	goto a
r:
	a0 = G + 1
	J = Fn27977(m, a0)
	a = m.M
	if J != 0 {
		goto ac
	}
	goto s
ad:
	a1 = 9355702
	goto ae
af:
	a2 = 9355702
	goto ag
}
func Fn27606(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var z, ag, f, b, q, r, A, g, B, C, ah, D, E, s, F, G int32
	var H, ai, I, J, t, K, aj, u, ak, al, am, an, h, v, L, N int32
	var O, ao, w, ap, aq, ar, as, at, P, au, av, d int32
	var Q, c, R, S, i, aw, T, U, j, ax, ay, az, V, W, x, k int64
	var aA, X, Y, aB, Z, l, n, aa, aC, ab, ac, y, o, aD, ad, ae int64
	var aE, aF, e, p, af int64
	z = 0
	Q = 0
	ag = m.G0
	f = ag - 16
	m.G0 = f
	b = Fn27977(m, 72)
	a = m.M
	if b == z {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	q = b + 4
	if l1 == c {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
	g = b + 16
	R = 16
	B = 0
	if l1 != 0 {
		goto g
	}
h:
	s = 1
b:
	if s != 0 {
		goto i
	}
j:
	if l2 != 0 {
		goto k
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if K == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = 0
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	W = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if uint64(W) < uint64(V) {
		goto n
	}
	x = W
o:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	k = x
p:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(k) < uint64(aA) {
		goto q
	}
r:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn27978(m, am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, an)
	a = m.M
s:
	Fn27978(m, b)
	a = m.M
	d = 0
a:
	m.G0 = f + 16
	return d
e:
	d = 0
	goto a
f:
	r = Fn27977(m, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		*(*int64)(unsafe.Add(a, uint32(r))) = 0
		d = b
		goto a
	}
	Fn27978(m, b)
	a = m.M
	A = 0
	if l2 != 0 {
		goto t
	}
u:
	d = A
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l2))) = 14
	goto u
v:
	h = l0
	Z = l1
	l = Q
	n = Q
	v = z
w:
	L = h + 8
	aa = *(*int64)(unsafe.Add(a, uint32(L)))
	if aa != 0 {
		goto x
	}
	e = l
	p = n
y:
	af = Z - 1
	if af != 0 {
		h = h + 16
		Z = af
		l = e
		n = p
		v = v + 8
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(av+base.I32_wrap_i64(e)<<3))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	d = b
	goto a
g:
	S = *(*int64)(unsafe.Add(a, uint32(g)))
	i = S + l1
	if uint64(S) <= uint64(i) {
		goto z
	}
A:
	C = 0
	Fn27552(m, B, 14, C)
	a = m.M
	s = C
	goto b
B:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	D = Fn27980(m, ah, base.I32_wrap_i64(R*i))
	a = m.M
	if D == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	goto h
z:
	aw = base.I64_div_u_s(int64(4294967295), R)
	if uint64(i) <= uint64(aw) {
		goto B
	}
	goto A
C:
	E = 0
	Fn27552(m, B, 14, E)
	a = m.M
	s = E
	goto b
i:
	F = f + 8
	T = 8
	G = 0
	if l1 != 0 {
		goto D
	}
E:
	t = 1
c:
	if t != 0 {
		goto v
	}
	ay = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ay - l1
	goto j
D:
	U = *(*int64)(unsafe.Add(a, uint32(F)))
	j = U + l1
	if uint64(U) <= uint64(j) {
		goto F
	}
G:
	H = 0
	Fn27552(m, G, 14, H)
	a = m.M
	t = H
	goto c
H:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	I = Fn27980(m, ai, base.I32_wrap_i64(T*j))
	a = m.M
	if I == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	goto E
F:
	ax = base.I64_div_u_s(int64(4294967295), T)
	if uint64(j) <= uint64(ax) {
		goto H
	}
	goto G
I:
	J = 0
	Fn27552(m, G, 14, J)
	a = m.M
	t = J
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 14
	goto l
m:
	az = *(*int64)(unsafe.Add(a, uint32(b)+24))
	k = az
	goto p
n:
	x = V
	goto o
q:
	u = base.I32_wrap_i64(k) << 4
	X = k
J:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+u)))
	Fn27978(m, al)
	a = m.M
	Y = X + 1
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(Y) < uint64(aB) {
		u = u + 16
		X = Y
		goto J
	}
	goto r
x:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if N != 0 {
		at = *(*int32)(unsafe.Add(a, uint32(b)))
		P = at + base.I32_wrap_i64(l)<<4
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = aa
		au = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int64)(unsafe.Add(a, uint32(au+v))) = n
		*(*int32)(unsafe.Add(a, uint32(P))) = N
		aF = *(*int64)(unsafe.Add(a, uint32(L)))
		e = l + 1
		p = aF + n
		goto y
	}
	if l2 != 0 {
		goto K
	}
L:
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(ao)+32)) = 0
	ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if uint64(ac) < uint64(ab) {
		goto N
	}
	y = ac
O:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	o = y
P:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(o) < uint64(aD) {
		goto Q
	}
d:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn27978(m, ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, as)
	a = m.M
	goto s
K:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 18
	goto L
M:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	o = aC
	goto P
N:
	y = ab
	goto O
Q:
	w = base.I32_wrap_i64(o) << 4
	ad = o
R:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+w)))
	Fn27978(m, aq)
	a = m.M
	ae = ad + 1
	aE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ae) < uint64(aE) {
		w = w + 16
		ad = ae
		goto R
	}
	goto d
	goto d
}
func Fn27664(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var az, k, r, N, O, P, Q, R, S, s, aA, t, b, T, U, aB int32
	var aC, u, aD, v, V, W, aE, aF, w, x, aG, aH, aI, X, aJ, aK int32
	var d, aL, y, z, Y, A, aM, aN, e, aO, B, C, Z, D, aP, aQ int32
	var aR, aa, aS, aT, aU, c, ab, E, F, ac, ad, g, f, ae, af, ag int32
	var aV, ah, ai, aW, aX, aY, l int32
	var aZ, i, aj, ak, al, G, j, am, an, a0, n, a1, H, ao, ap, a2 int64
	var aq, o, a3, a4, I, ar, as, a5, p, J, h, at, q, a6, au, av int64
	var aw, a7, a8, a9, ba, bb, bc, bd, K, be, ax, ay, L int64
	az = m.G0
	k = az - 16
	m.G0 = k
	r = -1
	N = 18
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(aZ) <= uint64(l1) {
		t = N
		goto d
	}
	O = base.I32_wrap_i64(l1)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Q = l2 & 8
	if Q == 0 {
		goto h
	}
i:
	S = P + O<<4
	s = *(*int32)(unsafe.Add(a, uint32(S)))
	if s == 0 {
		t = N
		goto d
	}
	if Q != 0 {
		b = s
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(S)+12)))
	if aA&1 == 0 {
		b = s
		goto b
	}
	t = 23
d:
	Fn27552(m, l0+8, t, 0)
	a = m.M
	b = 0
b:
	if b == 0 {
		l = r
		goto c
	}
	T = l0 + 8
	U = Fn27541(m, l0, l1, l2, T)
	a = m.M
	if U == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(U)+48))
	aC = Fn27671(m, aB, 0, l2, T)
	a = m.M
	u = aC
k:
	if u == 0 {
		l = r
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	v = aD + base.I32_wrap_i64(l1)<<4
	V = l2 & 8
	if V != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if W == 0 {
		goto e
	}
	aE = Fn27656(m, W, l3)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto l
	}
	if aE < 0 {
		goto m
	}
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	aj = i & 64
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 4294967294 <= uint32(x) {
		goto n
	}
	if aj != 0 {
		goto o
	}
	al = i
p:
	*(*uint16)(unsafe.Add(a, uint32(l3)+52)) = uint16(x)
	G = al | 64
q:
	*(*int64)(unsafe.Add(a, uint32(l3))) = G
	j = G
r:
	am = 68
	if j&am != am {
		n = j
		goto f
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+52)))
	if aI != 0 {
		n = j
		goto f
	}
	an = j | 8
	*(*int64)(unsafe.Add(a, uint32(l3))) = an
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = a0
	n = an
f:
	X = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if X == 0 {
		h = n
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aJ&32 == 0 {
		h = n
		goto a
	}
	aK = m.G0
	d = aK - 48
	m.G0 = d
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if aL == 1 {
		goto s
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y & 31
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = int32(uint32(z) >> 11)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = int32(uint32(y)>>9) + 80
	Y = 5
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(z)>>(uint(Y)%32)) & 63
	A = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z << (uint(A) % 32) & 62
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = int32(uint32(y)>>(uint(Y)%32))&15 - A
	ao = Fn27788(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = ao
t:
	m.G0 = d + 48
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ap
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	J = a2 | 16
u:
	*(*int64)(unsafe.Add(a, uint32(l3))) = J
	h = J
a:
	if V != 0 {
		L = h
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aT&8 == 0 {
		L = h
		goto g
	}
	at = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	if at == 0 {
		goto v
	}
	ax = h
	ay = at
w:
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ay
	aY = 8
	*(*uint16)(unsafe.Add(a, uint32(l3)+52)) = uint16(aY)
	L = ax&4294967207 | 80
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(l3))) = L | 3
	l = 0
c:
	m.G0 = k + 16
	return l
h:
	R = *(*int32)(unsafe.Add(a, uint32(P+O<<4)+4))
	if R != 0 {
		b = R
		goto b
	}
	goto i
j:
	u = 0
	goto k
e:
	aq = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = o
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = aq
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = o
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+48)) = aM
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = a3
	aN = m.G0
	e = aN - 48
	m.G0 = e
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if aO == 1 {
		goto x
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = I
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B & 31
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32(C) >> 11)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = int32(uint32(B)>>9) + 80
	Z = 5
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(C)>>(uint(Z)%32)) & 63
	D = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = C << (uint(D) % 32) & 62
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = int32(uint32(B)>>(uint(Z)%32))&15 - D
	ar = Fn27788(m, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	as = ar
y:
	m.G0 = e + 48
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = as
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = a5
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint16)(unsafe.Add(a, uint32(l3)+52)) = uint16(aP)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+84)))
	*(*uint16)(unsafe.Add(a, uint32(l3)+54)) = uint16(aQ)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	p = base.I64_extend_i32_u(aR<<5|220) & 252
	*(*int64)(unsafe.Add(a, uint32(l3))) = p
	aa = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aa == 0 {
		h = p
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aS&1 == 0 {
		h = p
		goto a
	}
	J = p & 244
	goto u
l:
	return 0
m:
	w = l0 + 8
	if w != 0 {
		goto z
	}
A:
	l = r
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = 15
	goto A
n:
	if aj != 0 {
		goto B
	}
C:
	G = i & 4294967223
	goto q
B:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+52)))
	if aG != 0 {
		j = i
		goto r
	}
	goto C
o:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+52)))
	if x == aH {
		goto D
	}
	ak = i & 4294967287
E:
	al = ak
	goto p
D:
	ak = i
	goto E
s:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	ap = a1
	goto t
x:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	as = a4
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 563657728
	aU = m.G0
	c = aU - 48
	m.G0 = c
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	ab = k + 12
	E = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E & 31
	F = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32(F) >> 11)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = int32(uint32(E)>>9) + 80
	ac = 5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(F)>>(uint(ac)%32)) & 63
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F << (uint(ad) % 32) & 62
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(E)>>(uint(ac)%32))&15 - ad
	g = m.G0
	f = g + -64
	m.G0 = f
	a6 = Fn27787(m, c)
	a = m.M
	ae = g + -16
	af = g + -12
	ag = g + -8
	Fn27785(m, ae, af, g+-52, ag)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if ai != aW {
		goto F
	}
	au = q
G:
	if 0 <= ai {
		goto H
	}
	av = 0
I:
	aw = a6 - (av + base.I64_extend_i32_s(ah))
	Fn27785(m, ae, af, g+-52, ag)
	a = m.M
	a7 = int64(*(*int32)(unsafe.Add(a, uint32(f)+52)))
	aX = Fn27782(m, aw+a7, g+-48)
	a = m.M
	if 0 <= aX {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 61
	K = -1
K:
	m.G0 = f - -64
	m.G0 = c + 48
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = K
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	ax = be
	ay = K
	goto w
F:
	au = base.I64_extend_i32_s(aV - ah)
	goto G
H:
	av = au
	goto I
J:
	a8 = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bd
	K = aw
	goto K
}
func Fn27756(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, l, b, c, h, i, e, j, f, n, k, g int32
	d = *(*int32)(unsafe.Add(a, _consts[129]))
	if d != 0 {
		goto c
	}
	f = l1
d:
	if f == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[130]))
	k = d << 2
	g = Fn27980(m, n, k+4)
	a = m.M
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = g
	*(*int32)(unsafe.Add(a, _consts[129])) = d + 1
	*(*int32)(unsafe.Add(a, uint32(g+k))) = f
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[130]))
	b = l1
	c = l
	h = d
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if l0 == i {
		goto f
	}
	if i != 0 {
		e = b
		goto b
	}
	if b == 0 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	e = 0
b:
	j = h - 1
	if j != 0 {
		b = e
		c = c + 4
		h = j
		goto e
	}
	f = e
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn27978(m, l0)
	a = m.M
	return
}
